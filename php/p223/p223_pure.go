//go:build !arm64 && !amd64

package p223
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p222"
"math"
"unsafe"
)
func Fn188(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var u,h,c,W,X,v,d,w,Y,Z,o,b,aa,p,x,y int32
var ab,ac,ad,ae,af,ag,q int32
var e,i,j,k,z,l,A,B,C float64
var n,D,E,f,r,F,G,H,I,J,s,K,L,N,g,ah int64
var ai,O,aj,t,ak,al,P,Q,R,S,T,U,V,am int64
u=0
h=m.G0
c=h+ -64
m.G0=c
e=base.F64_trunc(l1)
if base.F64_ne(e,e)!=0{goto b
}
if base.F64_ge(e,float64(9.223372036854776e+18))!=0{goto b
}
if base.F64_lt(e,float64(-9.223372036854776e+18))==0{goto f
}
b: *_f64(a,uint32(h+-48))=l1
*_i64(a,uint32(c))=int64(-9223372036854775807-1)
*_i64(a,uint32(c)+8)=9223372036854775807
W= *(*int32)(unsafe.Add(a,_consts[0]))
Fn11514(m,W,1,8758128,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=u
c:m.G0=c- -64
return q
f:n=base.I64_trunc_sat_f64_s(e)
i=base.F64_mul(base.F64_copysign(base.F64_sub(l1,e),l1),float64(1e+06))
D=base.I64_reinterpret_f64(i)
v=base.I32_wrap_i64(int64(uint64(D)>>52))&2047
if uint32(v)<=1074{goto g
}
B=i
h:C=B
i:d=base.I32_trunc_sat_f64_s(C)
w=d>>31
if d^w-w==1000000{goto j
}
if 0<=d{o=d
f=n
goto d
}
if n==int64(-9223372036854775807-1){goto k
}
o=d+1000000
f=n-1
d:b=Fn368(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+216)=1
*_i32(a,uint32(l0))=b
p=0
*_i32(a,uint32(b)+212)=p
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=f
*_i32(a,uint32(b)+68)=p
*_i32(a,uint32(b)+56)=p
r=86400
F=base.I64_div_s(f,r)
G=f-F*r
H=G>>63
I=H&r+G
x=base.I32_wrap_i64(I)
y=60
ab=base.I32_rem_u_s(x,y)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(ab)
ac=base.I32_div_u_s(x,int32(3600))
J=base.I64_extend_i32_u(ac)
*_i64(a,uint32(b)+24)=J
ad=base.I32_div_s(base.I32_wrap_i64(J*4294963696+I),y)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(ad)
s=F+H
K=s+719468
if s< -719468{goto l
}
L=K
m:N=base.I64_div_s(L,int64(146097))
g=N*-146097+K
ah=base.I64_div_u_s(g,int64(36524))
ai=base.I64_div_u_s(g,int64(146096))
O=1460
aj=base.I64_div_u_s(g,O)
t=g+ah-(ai+aj)
ak=base.I64_div_u_s(t,O)
al=base.I64_div_u_s(t,int64(36500))
P=base.I64_div_u_s(t,int64(365))
Q=g-ak+al+P*-365
R=Q*5+2
if uint64(R)<1530{goto n
}
S= -9
o:T=153
U=base.I64_div_u_s(R,T)
V=S+U
*_i64(a,uint32(b)+8)=V
am=base.I64_div_u_s(U*T+2,int64(5))
*_i64(a,uint32(b)+16)=Q-am+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(V<3))+(P+N*400)
ae= *_i32(a,uint32(l0))
Fn387(m,ae,0)
a=m.M
af=m.ExcPending
if af==0{ag= *_i32(a,uint32(l0))
*_i64(a,uint32(ag)+48)=base.I64_extend_i32_s(o)
q=1
goto c
}
a:return 0
g:if uint32(v)<=1021{goto p
}
j=base.F64_abs(i)
k=base.F64_sub(base.F64_add(base.F64_add(j,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),j)
if base.F64_gt(k,float64(0.5))!=0{goto q
}
z=base.F64_add(j,k)
if base.F64_le(k,float64(-0.5))==0{l=z
goto e
}
l=base.F64_add(z,float64(1))
e:if D<0{goto r
}
A=l
s:B=A
goto h
p:C=base.F64_mul(i,float64(0))
goto i
q:l=base.F64_add(base.F64_add(j,k),float64(-1))
goto e
r:A=base.F64_neg(l)
goto s
j:if d<=0{goto t
}
E=1
u:o=0
f=E+n
goto d
t:E= -1
goto u
k: *_f64(a,uint32(h+-16))=l1
*_i64(a,uint32(c)+32)=int64(-9223372036854775807-1)
*_i64(a,uint32(c)+40)=9223372036854775807
Y= *(*int32)(unsafe.Add(a,_consts[0]))
Fn11514(m,Y,1,8758128,h+-32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=u
goto c
l:L=s+573372
goto m
n:S=3
goto o
}
func Fn617(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,c,C,b,i,f,D,e,E,F,d,j,k,l,n,G int32
var H,o,I,J,K,g,L,p,N,O,P,Q,R,q,S,T int32
var U,V,W,r,X int32
var s,t,u,h,v,w,Y,Z int64
var x,aa,y,z,A float32
_=E
B=m.G0
c=B-48
m.G0=c
if l1&16==0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[1]))
b=Fn18785(m,l0+24,C)
a=m.M
i= *_i32(a,uint32(b)+4)
f=c+32
D=m.G0
e=D-16
m.G0=e
if f!=0{goto d
}
e:m.G0=e+16
h= *_i64(a,uint32(c)+32)
d= *_i32(a,uint32(i)+76)
v= *_i64(a,uint32(d))
if v==0{goto f
}
*_i64(a,uint32(d))=h
x=float32(0)
aa= *_f32(a,uint32(d)+24)
w= *_i64(a,uint32(d)+8)
Y= *_i64(a,uint32(d)+16)
Z=base.I64_div_s(w,Y)
y=base.F32_sub(aa,base.F32_convert_i64_s((h-v)*Z))
if base.F32_lt(y,x)!=0{goto g
}
z=y
h:A=base.F32_add(z,float32(1))
*_f32(a,uint32(d)+24)=A
if base.F32_gt(A,base.F32_convert_i64_s(w))==0{goto a
}
*_i32(a,uint32(d)+28)=1
j= *_i32(a,uint32(b)+116)
if j==0{goto c
}
k= *_i32(a,uint32(j)+20)
if k==0{goto c
}
l=8785150
n=8811358
G= *_i32(a,uint32(k)+8)
H=Fn37997(m,l)
a=m.M
o=Fn13251(m,G,l,H)
a=m.M
if o==0{goto i
}
I= *_i32(a,uint32(o))
J=Fn37997(m,n)
a=m.M
K=Fn13251(m,I,n,J)
a=m.M
g=K
j:if g==0{goto c
}
L=int32(*_u16(a,uint32(b)+80))
p=16
N=L|p
*_u16(a,uint32(b)+80)=uint16(N)
O= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=O|128
*_i32(a,uint32(c)+24)=265
P= *_i32(a,uint32(b)+104)
*_i32(a,uint32(c)+16)=P
Q=Fn12020(m,0,g,c,1,c+p)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q== -1{goto k
}
l:T= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=T^128
U=int32(*_u8(a,uint32(c)+8))
if U==3{goto m
}
n:Fn13803(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
a:m.G0=c+48
return
d: *_i64(a,uint32(e)+8)=0
E=Fn37745(m,0,1000,e+8)
a=m.M
s= *_i64(a,uint32(e)+8)
t=1000000000
u=base.I64_div_u_s(s,t)
*_i64(a,uint32(f))=u
F=base.I32_div_u_s(base.I32_wrap_i64(s-u*t),int32(1000))
*_i64(a,uint32(f)+8)=base.I64_extend_i32_u(F)
goto e
f: *_i64(a,uint32(d))=h
goto a
g:z=x
goto h
c:r=0
Fn11193(m,b,r,2,1,60,8671310,r)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
i:g=0
goto j
b:return
k:q=0
Fn11193(m,b,q,2,1,78,8811994,q)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto l
m:V= *_i32(a,uint32(i)+76)
*_i32(a,uint32(V)+28)=0
goto n
}
func Fn1072(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,l,n,A,o,p,B,C,c,D,E,F,G,q,r int32
var s,t,H,d,I,u,J,K,e,f,g,h,L,N,i,O int32
var P,v int32
var w,Q,j,k,x,y int64
z=m.G0
b=z-16
m.G0=b
*_i64(a,uint32(b)+8)=1024
l= *_i32(a,uint32(l0)+28)
if uint32(l-3)<=4294967293{goto g
}
p=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==9{goto h
}
i:q=1
r= *(*int32)(unsafe.Add(a,_consts[2]))
if r!=0{goto j
}
s=9
k:if r!=0{goto l
}
t=14
m:e=q
f=s
g=p
h=t
c:Fn11503(m,f,e,0,h,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+16
return
d:x=4026531840
if uint64(x)<=uint64(k){goto n
}
y=k
o:i=Fn11212(m,H,base.I32_wrap_i64(y))
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if i==0{goto p
}
*_i32(a,uint32(l1))=i
P= *_i32(a,uint32(i)+4)
if P&64!=0{goto q
}
v=262
r: *_i32(a,uint32(l1)+8)=v
goto b
e:if 0<=j{k=j
goto d
}
Fn11511(m,2,9434711,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
s:Q= *_i64(a,uint32(b)+8)
j=Q
goto e
g:n=1
Fn11502(m,n,2)
a=m.M
A=m.ExcPending
if A==0{o=0
e=o
f=n
g=0
h=o
goto c
}
a:return
f:H= *_i32(a,uint32(c)+20)
if l==1{goto t
}
d=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto u
}
u=2
J=Fn11526(m,d,b+8,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto s
}
e=u
f=9
g=d
h=0
goto c
h:C= *(*int32)(unsafe.Add(a,_consts[3]))
c= *_i32(a,uint32(p))
D= *_i32(a,uint32(c)+16)
if C==D{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[4]))
F= *_i32(a,uint32(c)+16)
if E==F{goto f
}
Fn11510(m,1,8987137,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto i
j:s=q
goto k
l:t=0
goto m
t:k=1024
goto d
u:w= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=w
j=w
goto e
n:y=x
goto o
p: *_i32(a,uint32(l1)+8)=2
goto b
q:v=6
goto r
}
func Fn1165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,s,c,t,j,u,v,w,x,d,y,k,z,A,B int32
var l,C,e,f,D,E,F,n,G,H,I,J,o,K,p,h int32
var L,i,N,g int32
var q int64
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0))
if s!=0{goto e
}
f:l=1
C=int32(*_u8(a,uint32(l1)+8))
if C==l{g=l
goto b
}
e=0
*_i32(a,uint32(b)+12)=e
f=Fn11607(m,l1,e,e,e,l0,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{goto g
}
J= *_i32(a,uint32(l0))
if J==28090144{goto h
}
i:h= *_i32(a,uint32(l0)+12)
if h!=0{goto j
}
k:i= *_i32(a,uint32(l0)+16)
if i==0{g=f
goto b
}
N= *_i32(a,uint32(i))
*_i32(a,uint32(i))=N+1
g=f
b:m.G0=b+16
return g
e:c= *_i32(a,uint32(l0)+12)
if c==0{goto c
}
t= *_i32(a,uint32(c))
j=t-1
*_i32(a,uint32(c))=j
if j==0{goto l
}
v= *_i32(a,uint32(c)+4)
if v&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:Fn11603(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
if d==0{goto d
}
y= *_i32(a,uint32(d))
k=y-1
*_i32(a,uint32(d))=k
if k==0{goto m
}
A= *_i32(a,uint32(d)+4)
if A&-1008!=0{goto d
}
Fn13207(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d: *_i32(a,uint32(l0)+16)=0
q=0
*_i64(a,uint32(l0)+8)=q
*_i64(a,uint32(l0))=q
goto f
l:Fn13596(m,c)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return 0
m:Fn13596(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
g:E= *(*int32)(unsafe.Add(a,_consts[2]))
if E==0{goto n
}
o:H= *_i32(a,uint32(b)+12)
Fn11415(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=f
goto b
n: *_i32(a,uint32(b))=l3
F= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=F
if l2!=0{goto p
}
n=3
q:Fn11510(m,n,8633774,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto o
p:n=2
goto q
h:o=Fn11446(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p= *_i32(a,uint32(l0))
base.MemoryCopy(m,o,p,int32(156))
*_i32(a,uint32(p)+8)=0
*_i32(a,uint32(l0))=o
goto i
j:L= *_i32(a,uint32(h))
*_i32(a,uint32(h))=L+1
goto k
}
func Fn1174(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,H,q,I,d,J,e,b,K,L,f,N,r,O,j,k int32
var s,t,u,g,v,h,w,P,l,Q,R,S,x,T,U,n int32
var y,V,W,c,z,i,A,X,Y,B,o,C,D,Z,aa,E int32
var ab,ac,F int32
var ad,G int64
p=0
H= *_i32(a,uint32(l0)+28)
if H!=2{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[5]))
K=int32(*_u8(a,uint32(l0)+56))
if K==8{goto f
}
l=b
g:if l==0{goto h
}
R= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,R+20,0,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
e:q=2
Fn11502(m,q,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
J=m.ExcPending
if J==0{return
}
a:return
b:x=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T!=7{goto i
}
n= *_i32(a,uint32(x))
y= *_i32(a,uint32(n)+20)
if y!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=3
return
f:if b==0{goto b
}
L= *_i32(a,uint32(e))
f= *_i32(a,uint32(L)+16)
if f==b{goto b
}
N=int32(*_u8(a,uint32(b)+16))
if N&1!=0{goto l
}
u=f
m:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==b)
if g==b{h=v
goto c
}
if g!=0{u=g
goto m
}
h=v
c:w=h
n:if w!=0{goto b
}
P= *(*int32)(unsafe.Add(a,_consts[5]))
l=P
goto g
l:r= *_i32(a,uint32(f)+312)
if r==0{goto o
}
O= *_i32(a,uint32(f)+328)
j=O
k=r-1
p:s= *_i32(a,uint32(j))
t=base.B2i32(s==b)
if s==b{h=t
goto c
}
if k!=0{j=j+4
k=k-1
goto p
}
h=t
goto c
o:w=0
goto n
h:Fn11503(m,9,1,0,18,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
i:Fn11503(m,9,2,0,6,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
j:V= *_i32(a,uint32(e))
W= *_i32(a,uint32(n)+16)
c=W
z=y
i=p
A=p
q:X=int32(*_u8(a,uint32(n)+8))
if X&4!=0{goto r
}
Y= *_i32(a,uint32(c)+24)
ad= *_i64(a,uint32(c)+16)
B=i
o=Y
G=ad
C=c+32
s:D=int32(*_u8(a,uint32(c)+8))
if D==0{goto d
}
if o!=0{goto t
}
if D==10{goto u
}
E=c
v:ab=Fn1164(m,V-504,G,E,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!= -1{goto d
}
*_i32(a,uint32(l1)+8)=2
return
r:B=i+1
o=A
G=base.I64_extend_i32_u(i)
C=c+16
goto s
d:F=z-1
if F!=0{c=C
z=F
i=B
A=o
goto q
}
goto k
t:Fn11511(m,2,8714461,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
u:aa= *_i32(a,uint32(c))
E=aa+8
goto v
}
func Fn1499(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,y,e,k,z,l,A,g,B,C,n,o,D,p,q,r int32
var s,E,t,u,h,v,F,G,H,w,f,I,b,i,J,d int32
var K,L,N,O,x,c,P,Q,R,S int32
j=0
y=m.G0
e=y-16
m.G0=e
k=1
z= *_i32(a,uint32(l0)+28)
if z!=k{goto f
}
g=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto g
}
n=1
o=Fn11520(m,g,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if o!=0{t=o
goto c
}
p=g
q=9
r=n
s=4
h:Fn11503(m,q,r,0,s,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d:m.G0=e+16
return
c:u= *_i32(a,uint32(l0)+16)
h=u-16
v= *_i32(a,uint32(h))
if v==0{goto i
}
w= *_i32(a,uint32(v))
f=0
I=m.G0
b=I-208
m.G0=b
i=Fn1708(m,b+40,b+16,t,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w==0{c=f
goto b
}
if i==0{c=f
goto b
}
d=w
j: *_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=d
K=Fn1892(m,b+16,d,i,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
switch K{case 0,19:goto k
default:}
Fn11511(m,1,8639750,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=f
b:Fn3831(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn1890(m,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn3807(m,b+40)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c!=0{goto l
}
e:m.G0=b+208
goto d
f:l=1
Fn11502(m,l,l)
a=m.M
A=m.ExcPending
if A==0{p=j
q=k
r=j
s=0
goto h
}
a:return
g:C= *_i32(a,uint32(g))
t=C
goto c
i:F= *_i32(a,uint32(u)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(e))=G
Fn13876(m,0,9202913,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
m:c=f
goto b
k:O=int32(*_u8(a,uint32(b)+12))
if O==1{goto n
}
x= *_i32(a,uint32(d)+20)
if x!=0{d=x
goto j
}
goto m
n:c=d
goto b
l:Fn1735(m,c,l1,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
goto e
}
func Fn2220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,b,f,o,p,q,g,r,s,t,d,e,u,v,h,c int32
var i,w,j,x,y,z,A,B,k,C int32
var l,D float64
_=z
n=m.G0
b=n-16
m.G0=b
if uint32(l2)<=1{goto d
}
p=int32(*_u16(a,uint32(l1)))
if p!=18761{goto e
}
*_i32(a,uint32(l0)+92)=0
if uint32(l2)<8{goto c
}
u=int32(*_u16(a,uint32(l1)+2))
v= *_i32(a,uint32(l1)+4)
h=u
c=v
f:if base.B2i32(h==42)&base.B2i32(7<uint32(c))==0{goto g
}
if uint32(l2)<uint32(c){goto h
}
y= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=y|8
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+12)=l1+l2
z=Fn2228(m,l0,l1+c,b+4,l3,3,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
l= *_f64(a,uint32(l0)+72)
if base.F64_eq(l,float64(0))!=0{goto a
}
D= *_f64(a,uint32(l0)+56)
B= *_i32(a,uint32(l0)+80)
*_f32(a,uint32(l0)+64)=base.F32_demote_f64(base.F64_div(base.F64_mul(D,base.F64_convert_i32_u(B)),l))
a:m.G0=b+16
return
d:f=0
Fn2213(m,f,l0,2,8664394,f)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return
c:k=0
Fn2213(m,k,l0,2,9545679,k)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
e:q=int32(*_u16(a,uint32(l1)))
if q!=19789{goto i
}
*_i32(a,uint32(l0)+92)=1
if uint32(l2)<=7{goto c
}
s=int32(*_u8(a,uint32(l1)+3))
t=int32(*_u8(a,uint32(l1)+2))
d=8
e= *_i32(a,uint32(l1)+4)
h=s|t<<(uint(d)%32)
c=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(e,d)
goto f
i:g=0
Fn2213(m,g,l0,2,8664424,g)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
g:i=0
Fn2213(m,i,l0,2,9545679,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
h:j=0
Fn2213(m,j,l0,2,8471677,j)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
goto a
}
func Fn2315(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,g,h,e,c,i,j,f,k int64
var l,n,o,p,q int32
a= *(*int64)(unsafe.Add(b,uint32(l1)+24))
l=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if l&8!=0{goto f
}
if a!=0{goto g
}
h:q=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+9)))
if q&64==0{goto c
}
i:k= *(*int64)(unsafe.Add(b,uint32(l0)))
*(*int64)(unsafe.Add(b,uint32(l0)))=k^ -1
c:return 0
f:if a!=0{goto j
}
k:o=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+9)))
if o&64!=0{goto i
}
goto c
j:d= *(*int64)(unsafe.Add(b,uint32(l0)))
n=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+9)))
switch n&7-1{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
default:}
e=a&d
a: *(*int64)(unsafe.Add(b,uint32(l0)))=e
goto k
r:h=base.I64_rem_u_s(d,a)
e=h
goto a
q:g=base.I64_div_u_s(d,a)
e=g
goto a
p:e=a*d
goto a
o:e=d-a
goto a
n:e=a+d
goto a
m:e=a^d
goto a
l:e=a|d
goto a
g:c= *(*int64)(unsafe.Add(b,uint32(l0)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+9)))
switch p&7-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
default:}
f=a&c
b: *(*int64)(unsafe.Add(b,uint32(l0)))=f
goto h
y:if a!= -1{goto d
}
if c!=int64(-9223372036854775807-1){goto d
}
return-1
x:if a!= -1{goto e
}
if c!=int64(-9223372036854775807-1){goto e
}
return-1
w:f=a*c
goto b
v:f=c-a
goto b
u:f=a+c
goto b
t:f=a^c
goto b
s:f=a|c
goto b
e:i=base.I64_div_s(c,a)
f=i
goto b
d:j=base.I64_rem_s(c,a)
f=j
goto b
}
func Fn2350(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var l,A,s,b,e,B,n,t,C,u,o,D,c,E,f,F int32
var g,p,h,q,v,w,G,i,x,H,j,r,k,y,z,I int32
var d,J,K int32
l=0
A=m.G0
s=1024
b=A-s
m.G0=b
base.MemoryFill(m,b,l,s)
e= -94
b:B=int32(*_u8(a,uint32(e)+uint32(_consts[6])))
n=2
t=1
*_i32(a,uint32(b+B<<(uint(n)%32)))=t
C=int32(*_u8(a,uint32(e)+uint32(_consts[7])))
*_i32(a,uint32(b+C<<(uint(n)%32)))=t
u=e+n
if u!=0{e=u
goto b
}
o= *_i32(a,uint32(l0))
D= *_i32(a,uint32(o)+16)
c=Fn11462(m,(D+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
f=0
F= *_i32(a,uint32(l0))
g= *_i32(a,uint32(F)+16)
if g==f{d=f
goto a
}
p=c+20
if g!=1{goto d
}
k=f
y=l
e:z=int32(*_u8(a,uint32(o+20+y)))
I= *_i32(a,uint32(b+z<<2))
if I==0{d=k
goto a
}
*_u8(a,uint32(k+p))=uint8(z)
d=k+1
a: *_i32(a,uint32(c)+16)=d
J=0
*_u8(a,uint32(d+c)+20)=uint8(J)
Fn13803(m,l0)
a=m.M
K=m.ExcPending
if K==0{*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=c
m.G0=b+1024
return 0
}
c:return 0
d:h=f
q=l
f:v=q+o
w=int32(*_u8(a,uint32(v+20)))
G= *_i32(a,uint32(b+w<<2))
if G!=0{goto g
}
i=h
h:x=int32(*_u8(a,uint32(v+21)))
H= *_i32(a,uint32(b+x<<2))
if H!=0{goto i
}
j=i
j:r=q+2
if g&-2!=r{h=j
q=r
goto f
}
if g&1==0{d=j
goto a
}
k=j
y=r
goto e
g: *_u8(a,uint32(h+p))=uint8(w)
i=h+1
goto h
i: *_u8(a,uint32(i+p))=uint8(x)
j=i+1
goto j
}
func Fn2696(m*base.Module,l0 int32){a:=m.M
var o,d,G,H,p,g,h,e,i,q,I,J,r,b,s,t int32
var K,L,N,O,u,v,P,j,w,x,Q,R,y,k,f,z int32
var c,A,l,S,B,T,U,V,W,X,Y,Z,C,D,aa,n int32
var E,F,ab int32
o=0
d= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+uint32(_consts[8]))
if G!=0{if d<2{}else{H= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0)+uint32(_consts[9]))
g=d
h=H
e=o
for{if 0<h{i=2
q=p+(e^-1)<<(uint(i)%32)
I= *_i32(a,uint32(q+g<<(uint(i)%32)))
J= *_i32(a,uint32(p+e<<(uint(i)%32)))
r=0
b=r
s=r
for{t=b+J
K= *_i32(a,uint32(t))
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(q+L<<2))
O= *_i32(a,uint32(N+b))
*_i32(a,uint32(t))=O
*_i32(a,uint32(b+I))=K
u=s+1
v= *_i32(a,uint32(l0)+4)
if u<v{b=b+4
s=u
continue
}
break
break
}
P= *_i32(a,uint32(l0)+8)
j=P
w=v
}else{j=g
w=h
}
x=e+1
Q=base.I32_div_s(j,int32(2))
if x<Q{g=j
h=w
e=x
continue
}
break
break
}
}
}else{if d<2{}else{R= *_i32(a,uint32(l0)+4)
y=d
k=R
f=o
for{if 0<k{z=(f^ -1)<<2
c=0
for{A= *_i32(a,uint32(l0))
l=2
S= *_i32(a,uint32(A+f<<(uint(l)%32)))
B=S+c
T=int32(*_u8(a,uint32(B)))
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(A+U<<(uint(l)%32)+z))
W=int32(*_u8(a,uint32(V+c)))
*_u8(a,uint32(B))=uint8(W)
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(X+Y<<(uint(l)%32)+z))
*_u8(a,uint32(Z+c))=uint8(T)
C=c+1
D= *_i32(a,uint32(l0)+4)
if C<D{c=C
continue
}
break
break
}
aa= *_i32(a,uint32(l0)+8)
n=aa
E=D
}else{n=y
E=k
}
F=f+1
ab=base.I32_div_s(n,int32(2))
if F<ab{y=n
k=E
f=F
continue
}
break
break
}
}
}
return
}
func Fn2712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,t,u,v,w,x,y,b,z,i,A,B,j,d,f,k int32
var C,l,n,g,D,E,F,o,p,G,q,H,I,r,h,e int32
var s int64
c=0
t=Fn2686(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{e=c
goto b
}
v=Fn2686(m,4,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{e=c
goto b
}
x=Fn2686(m,4,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{e=c
goto b
}
b=Fn11474(m,7300)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{e=c
goto b
}
base.MemoryFill(m,b,int32(0),int32(7300))
i=Fn11474(m,l1<<2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[9]))=i
if i==0{goto c
}
s=0
*_i64(a,uint32(b)+uint32(_consts[10]))=s
j=0
*_i32(a,uint32(b)+uint32(_consts[11]))=j
*_i64(a,uint32(b)+uint32(_consts[12]))=s
if j<l1{goto d
}
e:h=1
*_i32(a,uint32(b)+uint32(_consts[8]))=h
*_i32(a,uint32(b)+uint32(_consts[13]))= -1
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
*_i64(a,uint32(b)+uint32(_consts[14]))=1
*_i64(a,uint32(b)+uint32(_consts[15]))=412316860512
*_i64(a,uint32(b)+uint32(_consts[16]))=0
*_i32(a,uint32(b)+uint32(_consts[17]))=0
*_i64(a,uint32(b)+uint32(_consts[18]))=4294967296
*_i64(a,uint32(b)+uint32(_consts[19]))=3
*_i32(a,uint32(b)+uint32(_consts[20]))=l1-h
*_i32(a,uint32(b)+uint32(_consts[21]))=l0-h
e=b
b:return e
a:return 0
c:Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
d:d=0
f=c
f:k=Fn11475(m,l0,4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l= *_i32(a,uint32(b)+uint32(_consts[9]))
*_i32(a,uint32(l+d))=k
if k==0{goto g
}
r=f+1
if l1!=r{d=d+4
f=r
goto f
}
goto e
g:if d!=0{goto h
}
q=l
i:Fn11415(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
h:n=f+1
g=d-4
j:D= *_i32(a,uint32(b)+uint32(_consts[9]))
E= *_i32(a,uint32(D+g))
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=1
p=n-o
if o<p{n=p
g=g-4
goto j
}
G= *_i32(a,uint32(b)+uint32(_consts[9]))
q=G
goto i
}
func Fn3218(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,F,G,H,I,J,q,K,c,L,d,b,N,O,e,P int32
var r,Q,k,l,s,t,u,f,v,g,w,R,n,S,T,U int32
var h,o,x,V,y,W,X,Y,i,j,z,A,Z,B,aa,C int32
var ab,D,ac,E,ad,ae,af,ag int32
p=0
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
m.G0=H-32
Fn3096(m,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+28)
if J!=2{goto g
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[22]))
N=int32(*_u8(a,uint32(l0)+56))
if N==8{goto h
}
n=b
i:if n==0{goto j
}
T= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,T+20,0,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:ag=m.G0
m.G0=ag+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:q=2
Fn11502(m,q,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
c:h=l0- -64
o=0
x=int32(*_u8(a,uint32(l0)+72))
if x!=8{goto k
}
Y= *_i32(a,uint32(h))
i=Y
j=p
d:z= *_i32(a,uint32(d))
A=z-32
Fn3096(m,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
B=z-24
aa= *_i32(a,uint32(B))
if aa==0{goto l
}
D=Fn3284(m,i,j,A,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if D==0{goto m
}
E= *_i32(a,uint32(B))
ad= *_i32(a,uint32(E))
ae= *_i32(a,uint32(ad)+92)
m.T0[ae].(func(*base.Module,int32,int32))(m,E,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
h:if b==0{goto c
}
O= *_i32(a,uint32(d))
e= *_i32(a,uint32(O)+16)
if e==b{goto c
}
P=int32(*_u8(a,uint32(b)+16))
if P&1!=0{goto n
}
u=e
o:f= *_i32(a,uint32(u)+8)
v=base.B2i32(f==b)
if f==b{g=v
goto e
}
if f!=0{u=f
goto o
}
g=v
e:w=g
p:if w!=0{goto c
}
R= *(*int32)(unsafe.Add(a,_consts[22]))
n=R
goto i
n:r= *_i32(a,uint32(e)+312)
if r==0{goto q
}
Q= *_i32(a,uint32(e)+328)
k=Q
l=r-1
r:s= *_i32(a,uint32(k))
t=base.B2i32(s==b)
if s==b{g=t
goto e
}
if l!=0{k=k+4
l=l-1
goto r
}
g=t
goto e
q:w=0
goto p
j:Fn11503(m,9,1,0,18,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
k:switch x-1{case 0:i=o
j=p
goto d
default:case 5:goto s
}
y=Fn11520(m,h,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if y!=0{i=o
j=y
goto d
}
Fn11503(m,9,2,0,35,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
s:V= *_i32(a,uint32(h))
i=o
j=V
goto d
l:C=0
Fn13876(m,C,8656298,C)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
m: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3301(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,t,b,u,j,v,k,w,f,x,y,l,n,z,o,p int32
var q,r,A,g,B,h,C,D,E,F,c,G,H,I,J,d int32
var K,s,L,i,N,O int32
_=N
e=0
t=m.G0
b=t-80
m.G0=b
Fn3096(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=1
v= *_i32(a,uint32(l0)+28)
if v!=j{goto d
}
f=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==6{goto e
}
l=1
n=Fn11520(m,f,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n!=0{g=n
goto b
}
o=f
p=l
q=9
r=4
f:Fn11503(m,q,p,0,r,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g:m.G0=b+80
return
a:return
b:B= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+72)=0
h=2
*_u16(a,uint32(b)+12)=uint16(h)
*_i32(a,uint32(b)+8)=26254004
C=Fn3115(m,b+8,g+20,B,b+72)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto h
}
c=Fn33579(m,b+8,b+77,3,b+72)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[23]))=H
I= *_i32(a,uint32(b)+72)
if 0<I{goto i
}
d=Fn11462(m,(c+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto j
}
k: *_i32(a,uint32(l1))=d
L=0
*_u8(a,uint32(c+s))=uint8(L)
i=262
c: *_i32(a,uint32(l1)+8)=i
N=Fn35521(m,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto g
d:k=1
Fn11502(m,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
o=e
p=e
q=j
r=0
goto f
e:y= *_i32(a,uint32(f))
g=y
goto b
h:E= *_i32(a,uint32(b)+72)
Fn3101(m,E,9383050)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=h
goto c
i:Fn3097(m,0,8745654)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i=h
goto c
j:base.MemoryCopy(m,s,b+77,c)
goto k
}
func Fn3454(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,C,b,D,j,E,k,F,f,G,l,H,I,n,o,p int32
var q,J,K,g,r,L,s,t,N,O,h,P,Q,R,S,u int32
var T,U,v,w,x,i,c,d,V,y,W,z,X,Y int32
var A,Z,B int64
_=X
e=0
C=m.G0
b=C-48
m.G0=b
Fn3096(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=1
E= *_i32(a,uint32(l0)+28)
if E!=j{goto g
}
f=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==4{goto h
}
l=1
H=Fn11526(m,f,b+40,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto i
}
n=f
o=l
p=9
j:q=0
Fn11503(m,p,o,q,q,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+48
return
a:return
c:if 2<=uint64(B){goto k
}
g= *_i32(a,uint32(l0)+16)
r=g-40
Fn3096(m,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s= *_i32(a,uint32(g-32))
if s==0{goto l
}
O= *_i32(a,uint32(b)+40)
h=g-36
Fn34216(m,b+4,s,O,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[23]))=Q
R= *_i32(a,uint32(h))
if 0<R{goto m
}
u=b+4
T=int32(*_u8(a,uint32(u)+4))
switch T{case 0:x=9844351
goto d
case 1:goto n
case 2:goto o
default:}
base.Wasm_trap_unreachable()
for{}
i:Z= *_i64(a,uint32(b)+40)
B=Z
goto c
g:k=1
Fn11502(m,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=e
o=e
p=j
goto j
h:A= *_i64(a,uint32(f))
*_i64(a,uint32(b)+40)=A
B=A
goto c
k:Fn11511(m,1,9304236,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
l:t=0
Fn13876(m,t,8641601,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=z
X=Fn34397(m,b+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
m:Fn3104(m,r,9059163)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
z=2
goto e
f:c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
y=d+20
if c!=0{goto p
}
q: *_i32(a,uint32(l1))=d
W=0
*_u8(a,uint32(c+y))=uint8(W)
z=262
goto e
d:i=x
goto f
n:x=b+23
goto d
o:U= *_i32(a,uint32(u)+28)
v= *_i32(a,uint32(U)+4)
if v!=0{goto r
}
w=9844351
s:i=w
goto f
r:w=v
goto s
p:base.MemoryCopy(m,y,i,c)
goto q
}
func Fn3876(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,b,h,n,o,f,p,i,q,r,e,s,g,t,u,v int32
var w,j,k,l,a int32
d= *(*int32)(unsafe.Add(c,uint32(l0)))
b=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
if uint32(b)<=223{goto d
}
if uint32(b)<=239{goto e
}
e=2097151
if 244<uint32(b){a=e
goto a
}
s=d+3
if uint32(l1)<=uint32(s){a=e
goto a
}
g=int32(*(*int8)(unsafe.Add(c,uint32(d)+1)))
switch b-240{case 0:goto f
default:case 4:goto g
}
if-65<g{a=e
goto a
}
b:t=int32(*(*int8)(unsafe.Add(c,uint32(d)+2)))
if-65<t{a=e
goto a
}
u=int32(*(*int8)(unsafe.Add(c,uint32(s))))
if-65<u{a=e
goto a
}
v=6
w=63
j=u
k=4
l=(b<<(uint(v)%32)&448|g&w)<<12|t&w<<(uint(v)%32)
c: *(*int32)(unsafe.Add(c,uint32(l0)))=k+d
a=l|j&63
a:return a
d:h=2097151
if uint32(b)<194{a=h
goto a
}
n=d+1
if uint32(l1)<=uint32(n){a=h
goto a
}
o=int32(*(*int8)(unsafe.Add(c,uint32(n))))
if-65<o{a=h
goto a
}
j=o
k=2
l=b<<6&1984
goto c
e:f=2097151
p=d+2
if uint32(l1)<=uint32(p){a=f
goto a
}
i=int32(*(*int8)(unsafe.Add(c,uint32(d)+1)))
if b==224{goto h
}
if-65<i{a=f
goto a
}
i:q=int32(*(*int8)(unsafe.Add(c,uint32(p))))
if-65<q{a=f
goto a
}
r=6
j=q
k=3
l=(b<<(uint(r)%32)&960|i&63)<<(uint(r)%32)
goto c
h:if 224<=uint32((i- -64)&255){goto i
}
a=f
goto a
g:if g<= -113{goto b
}
a=e
goto a
f:if 208<=uint32((g- -64)&255){goto b
}
a=e
goto a
}
func Fn4343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,x,j,y,e,z,c,A,B,k,C,D,f,l,n,g int32
var T,U,E,F,G,V,d,W,X,H,I,o,p,b,q,Y int32
var r,J,Z,K,L,aa,s,t,ab,N,u,O,ac,P,ad,h int32
var Q,R,ae,v,af,S,ag,i int32
w=0
if l3!=0{i=l3
goto b
}
x=l0+l1<<2
if l1!=0{goto g
}
k=w
h:C= *_i32(a,uint32(l2)+uint32(_consts[24]))
D= *_i32(a,uint32(l2)+uint32(_consts[25]))
if uint32(C)<uint32(D+k+2){goto i
}
I=D
j:if l1!=0{goto k
}
v=I
l: *_i32(a,uint32(l2)+uint32(_consts[25]))=v+1
af=46
*_u8(a,uint32(v))=uint8(af)
S=0
ag= *_i32(a,uint32(l2)+uint32(_consts[25]))
*_u8(a,uint32(ag))=uint8(S)
i=S
b:return i
g:j=l0
y=w
m:e= *_i32(a,uint32(j))
if uint32(e)<128{c=1
goto c
}
if uint32(e)<2048{c=2
goto c
}
if uint32(e)<65536{c=3
goto c
}
if uint32(e)<1114112{goto n
}
z=0
o:c=z
c:if c==0{goto p
}
A=c+y
B=j+4
if uint32(B)<uint32(x){j=B
y=A
goto m
}
k=A
goto h
n:z=4
goto o
p:return 12
i:f=2
l= *_i32(a,uint32(l2)+uint32(_consts[26]))
n=k+(C-l)<<(uint(f)%32)+f
if l2==l{goto q
}
G=Fn4328(m,l,n)
a=m.M
V=m.ExcPending
if V!=0{goto e
}
if G==0{i=f
goto b
}
d=G
f: *_i32(a,uint32(l2)+uint32(_consts[24]))=d+n
W= *_i32(a,uint32(l2)+uint32(_consts[26]))
*_i32(a,uint32(l2)+uint32(_consts[26]))=d
X= *_i32(a,uint32(l2)+uint32(_consts[25]))
H=d+(X-W)
*_i32(a,uint32(l2)+uint32(_consts[25]))=H
I=H
goto j
q:g=Fn4327(m,n)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
if g==0{i=f
goto b
}
U= *_i32(a,uint32(l2)+uint32(_consts[25]))
E= *_i32(a,uint32(l2)+uint32(_consts[26]))
F=U-E
if F==0{d=g
goto f
}
base.MemoryCopy(m,g,E,F)
d=g
goto f
e:return 0
k:o=l0
r:p= *_i32(a,uint32(l2)+uint32(_consts[24]))
b= *_i32(a,uint32(o))
if uint32(b)<=127{goto s
}
if uint32(b)<=2047{goto t
}
if uint32(b)<=65535{goto u
}
if 1114111<uint32(b){goto a
}
s= *_i32(a,uint32(l2)+uint32(_consts[25]))
if uint32(p)<uint32(s+4){goto a
}
t=1
*_i32(a,uint32(l2)+uint32(_consts[25]))=s+t
ab=int32(uint32(b)>>18)|240
*_u8(a,uint32(s))=uint8(ab)
N= *_i32(a,uint32(l2)+uint32(_consts[25]))
*_i32(a,uint32(l2)+uint32(_consts[25]))=N+t
u=63
O=128
ac=int32(uint32(b)>>12)&u|O
*_u8(a,uint32(N))=uint8(ac)
P= *_i32(a,uint32(l2)+uint32(_consts[25]))
*_i32(a,uint32(l2)+uint32(_consts[25]))=P+t
ad=int32(uint32(b)>>6)&u|O
*_u8(a,uint32(P))=uint8(ad)
h=b&u| -128
d:Q= *_i32(a,uint32(l2)+uint32(_consts[25]))
*_i32(a,uint32(l2)+uint32(_consts[25]))=Q+1
*_u8(a,uint32(Q))=uint8(h)
a:R=o+4
if uint32(R)<uint32(x){o=R
goto r
}
ae= *_i32(a,uint32(l2)+uint32(_consts[25]))
v=ae
goto l
s:h=b
goto d
t:q= *_i32(a,uint32(l2)+uint32(_consts[25]))
if uint32(p)<uint32(q+2){goto a
}
*_i32(a,uint32(l2)+uint32(_consts[25]))=q+1
Y=int32(uint32(b)>>6)|192
*_u8(a,uint32(q))=uint8(Y)
h=b&63| -128
goto d
u:r= *_i32(a,uint32(l2)+uint32(_consts[25]))
if uint32(p)<uint32(r+3){goto a
}
J=1
*_i32(a,uint32(l2)+uint32(_consts[25]))=r+J
Z=int32(uint32(b)>>12)|224
*_u8(a,uint32(r))=uint8(Z)
K= *_i32(a,uint32(l2)+uint32(_consts[25]))
*_i32(a,uint32(l2)+uint32(_consts[25]))=K+J
L=63
aa=int32(uint32(b)>>6)&L|128
*_u8(a,uint32(K))=uint8(aa)
h=b&L| -128
goto d
goto a
}
func Fn4358(m*base.Module,l0 int32)int32{e:=m.M
var b,c,d,a int32
b=0
if uint32(l0-160)<=2096991{goto c
}
c=255
d=int32(*(*uint8)(unsafe.Add(e,uint32(l0&c)+uint32(_consts[27]))))
a=base.B2i32(d!=c)
a:return a
c:if 1114111<uint32(l0){a=b
goto a
}
if l0&2095104==55296{a=b
goto a
}
if uint32(l0-64976)<32{a=b
goto a
}
if l0<=589821{goto d
}
if l0<=851965{goto e
}
if l0<=983037{goto f
}
if uint32(l0-983038)<2{a=b
goto a
}
if uint32(l0-1048574)<2{a=b
goto a
}
if uint32(l0-1114110)<2{a=b
goto a
}
b:return 1
d:if l0<=327677{goto g
}
if l0<=458749{goto h
}
if uint32(l0-458750)<2{a=b
goto a
}
if 2<=uint32(l0-524286){goto b
}
a=b
goto a
g:if l0<=196605{goto i
}
if uint32(l0-196606)<2{a=b
goto a
}
if 2<=uint32(l0-262142){goto b
}
a=b
goto a
i:if uint32(l0-65534)<2{a=b
goto a
}
if 2<=uint32(l0-131070){goto b
}
a=b
goto a
h:if uint32(l0-327678)<2{a=b
goto a
}
if 2<=uint32(l0-393214){goto b
}
a=b
goto a
e:if l0<=720893{goto j
}
if uint32(l0-720894)<2{a=b
goto a
}
if 2<=uint32(l0-786430){goto b
}
a=b
goto a
j:if uint32(l0-589822)<2{a=b
goto a
}
if 2<=uint32(l0-655358){goto b
}
a=b
goto a
f:if uint32(l0-851966)<2{a=b
goto a
}
if 2<=uint32(l0-917502){goto b
}
a=b
goto a
}
func Fn4374(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,p,b,q,f,r,g,h,i,s,t,u,v,w,x,y int32
var z,A,j,B,C,c,D,k,E,F,G,H,I,l,J,n int32
var K,L,d int32
var N,o,O,P,Q,R,S int64
_,_=t,x
e=0
p=m.G0
b=p-48
m.G0=b
*_u8(a,uint32(b)+3)=uint8(e)
q=int32(*_u8(a,uint32(l0)+64))
if q!=0{d=e
goto b
}
if l1!=0{goto d
}
f=0
e:N= *_i64(a,uint32(l0)+12)
o=0
*_i64(a,uint32(l0)+12)=o
O= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l0)+20)=o
r= *_i32(a,uint32(l0)+28)
g=0
*_i32(a,uint32(l0)+28)=g
*_i32(a,uint32(b)+40)=r
*_i64(a,uint32(b)+32)=O
*_i64(a,uint32(b)+24)=N
if l1!=0{goto f
}
h=b+3
g:i=Fn4355(m,28081424,l0,g,h,f,12,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=28081420{goto c
}
t=28081432
u= *(*int32)(unsafe.Add(a,_consts[28]))
v=Fn3784(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[28]))=v
x=28081436
y= *(*int32)(unsafe.Add(a,_consts[29]))
z=Fn4337(m,y,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[29]))=z
j= *(*int32)(unsafe.Add(a,_consts[30]))
if j==0{goto c
}
B=Fn4330(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=B
c:c=l0+12
if i!=0{goto h
}
H= *_i32(a,uint32(c))
if H==0{goto i
}
l=0
J= *_i32(a,uint32(b)+24)
n=1
if uint32(n)<uint32(J-n){d=l
goto b
}
K= *_i32(a,uint32(l0)+84)
Fn3790(m,b+24|4,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=l
b:m.G0=b+48
return d
d:f=l2
goto e
f:h=l1
goto g
a:return 0
h:D= *_i32(a,uint32(c))
k=1
if uint32(D-k)<=uint32(k){goto j
}
k:G= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+16)=G
P= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+8)=P
Q= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c))=Q
d=i
goto b
j:E= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+16,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto k
i:I= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+16)=I
R= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+8)=R
S= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c))=S
d=0
goto b
}
func Fn4396(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,w,e,k,x,l,y,g,f,z,A,n,B,o,b,p int32
var c,C,D,h,E,F,G,H,I,i,d,J,q,r,s,t int32
var u,K int32
var v int64
_=G
j= *(*int32)(unsafe.Add(a,_consts[31]))
if j!=0{goto e
}
f:v=0
*(*int64)(unsafe.Add(a,_consts[32]))=v
*(*int64)(unsafe.Add(a,_consts[33]))=v
*(*int32)(unsafe.Add(a,_consts[34]))=0
e= *(*int32)(unsafe.Add(a,_consts[35]))
if e!=0{goto g
}
h:g=0
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(g)
*(*uint16)(unsafe.Add(a,_consts[37]))=uint16(g)
*(*int32)(unsafe.Add(a,_consts[38]))=g
*(*uint8)(unsafe.Add(a,_consts[39]))=uint8(g)
f= *(*int32)(unsafe.Add(a,_consts[40]))
if f!=0{goto i
}
j:o= *(*int32)(unsafe.Add(a,_consts[41]))
b= *_i32(a,uint32(o))
*_i32(a,uint32(o)+4)=b
if b==27953200{goto k
}
if b==27952760{goto l
}
if b==27952848{goto m
}
if b==27952936{goto n
}
if b==27953024{goto o
}
if b==27953112{goto p
}
if b==27953744{goto q
}
if b==27955872{goto r
}
if b==27955784{goto s
}
if b==27955608{goto t
}
if b==27955696{goto u
}
if b==27955960{goto v
}
if b==27954288{goto w
}
if b==27954376{goto x
}
if b==27954464{goto y
}
if b==27954552{goto z
}
if b==27954640{goto A
}
if b==27954728{goto B
}
if b==27954816{goto C
}
if b==27954904{goto D
}
if b==27954992{goto E
}
if b==27955080{goto F
}
if b==27955168{goto G
}
if b==27955256{goto H
}
if b==27955344{goto I
}
if b==27955432{goto J
}
if b==27955520{goto K
}
if b==27952672{goto L
}
p=0
M:c=p
a:C=Fn37997(m,c)
a=m.M
D=Fn4760(m,c,C)
a=m.M
h= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(h)+8)=D
E=int32(*_u8(a,uint32(h)+80))
if E!=0{goto N
}
i=h
O: *_i64(a,uint32(i)+92)=0
d= *_i32(a,uint32(i)+100)
if d!=0{goto P
}
u=i
Q:Fn13313(m,u+16)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
return 0
e:Fn11415(m,j)
a=m.M
w=m.ExcPending
if w==0{*(*int64)(unsafe.Add(a,_consts[31]))=0
goto f
}
b:return 0
g:k= *_i32(a,uint32(e)+4)
if k&64!=0{goto c
}
x= *_i32(a,uint32(e))
l=x-1
*_i32(a,uint32(e))=l
if l!=0{goto c
}
if k&128!=0{goto R
}
Fn11415(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[35]))=0
goto h
R:Fn38023(m,e)
a=m.M
goto c
i:z=int32(*_u8(a,uint32(f)+4))
if z&64!=0{goto d
}
A= *_i32(a,uint32(f))
n=A-1
*_i32(a,uint32(f))=n
if n!=0{goto d
}
Fn13315(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d: *(*int32)(unsafe.Add(a,_consts[40]))=0
goto j
k:c=22570104
goto a
l:c=22570148
goto a
m:c=22570160
goto a
n:c=22570177
goto a
o:c=22570187
goto a
p:c=22570210
goto a
q:c=22570228
goto a
r:c=22570277
goto a
s:c=22570314
goto a
t:c=22570350
goto a
u:c=22570371
goto a
v:c=22570392
goto a
w:c=22570413
goto a
x:c=22570435
goto a
y:c=22570457
goto a
z:c=22570479
goto a
A:c=22570501
goto a
B:c=22570523
goto a
C:c=22570545
goto a
D:c=22570567
goto a
E:c=22570589
goto a
F:c=22570611
goto a
G:c=22570635
goto a
H:c=22570659
goto a
I:c=22570683
goto a
J:c=22570707
goto a
K:c=22570731
goto a
L:p=22570755
goto M
N:Fn13803(m,h+72)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G=27983556
H= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(H)+80)=0
I= *(*int32)(unsafe.Add(a,_consts[41]))
i=I
goto O
P:if d==0{goto S
}
J= *_i32(a,uint32(d))
if 0<J{goto T
}
U:s= *_i32(a,uint32(d)+16)
if s!=0{goto V
}
W:Fn38023(m,d)
a=m.M
S:t= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(t)+100)=0
u=t
goto Q
T:q= *_i32(a,uint32(d)+8)
if q!=0{goto X
}
Y:r= *_i32(a,uint32(d)+12)
if r!=0{goto Z
}
aa: *_i32(a,uint32(d))=0
goto U
X:Fn38023(m,q)
a=m.M
goto Y
Z:Fn38023(m,r)
a=m.M
goto aa
V:Fn36221(m,s)
a=m.M
*_i32(a,uint32(d)+16)=0
goto W
}
func Fn4445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,P,b,z,i,j,k,A,Q,l,R,d,n,o,p,B int32
var e,S,T,U,V,C,W,X,D,Y,E,Z,F,G,f,aa int32
var H,q,r,I,J,s,t,u,K,L,v,w,N,ab,x,g int32
var O,ac,ad,ae,af,y int32
var h,ag,ah int64
c=0
P=m.G0
b=P-544
m.G0=b
*_i32(a,uint32(b)+540)=l0+20
z= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b)+8)=c
if z!=0{goto h
}
x=c
g=c
O=c
i:if x|g==0{goto j
}
ae=Fn4430(m,l0,g,O-(x+g),l5)
a=m.M
af=m.ExcPending
if af!=0{goto d
}
y=ae
e:m.G0=b+544
return y
h:i=l4
j=c
k=c
A=c
k:Q= *_i32(a,uint32(l5)+32)
l=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+540,b+12,b+16,128,b+8)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
if l!=0{goto l
}
L=i
v=j
w=k
m:N=A+l
ab= *_i32(a,uint32(b)+12)
if ab!=0{i=L
j=v
k=w
A=N
goto k
}
x=v
g=w
O=N
goto i
d:return 0
l:d=i
n=j
o=k
p=b+16
B=l
n:e= *_i32(a,uint32(p))
if l1==0{goto o
}
h=base.I64_extend_i32_u(e)
C=0
W=int32(*_u8(a,uint32(l1)+8))
if W&4!=0{goto p
}
E= *_i32(a,uint32(l1)+16)
Z= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(E+(Z|base.I32_wrap_i64(h))<<2))
if F== -1{q=C
goto c
}
G=F
q:f=G+E
ah= *_i64(a,uint32(f)+16)
if ah!=h{goto f
}
aa= *_i32(a,uint32(f)+24)
if aa!=0{goto f
}
r=f
g:if r==0{goto a
}
b:I=1
s=d
t=n+int32(uint32(d)>>(uint(I)%32))
u=o+d&I
r:K=B-1
if K!=0{d=s
n=t
o=u
p=p+4
B=K
goto n
}
L=s
v=t
w=u
goto m
a:if d&2!=0{goto s
}
J=n
t:s=d& -2
t=J
u=o
goto r
o:if l3==0{goto a
}
S= *_i32(a,uint32(l2))
if e==S{goto b
}
if l3==1{goto a
}
T= *_i32(a,uint32(l2)+4)
if e==T{goto b
}
if l3==2{goto a
}
U= *_i32(a,uint32(l2)+8)
if e==U{goto b
}
if l3==3{goto a
}
V= *_i32(a,uint32(l2)+12)
if e==V{goto b
}
goto a
c:r=q
goto g
p:ag=int64(*_u32(a,uint32(l1)+20))
if uint64(h)<uint64(ag){goto u
}
v:r=0
goto g
u:X= *_i32(a,uint32(l1)+16)
D=X+base.I32_wrap_i64(h)<<4
Y=int32(*_u8(a,uint32(D)+8))
if Y!=0{q=D
goto c
}
goto v
w:q=C
goto c
f:H= *_i32(a,uint32(f)+12)
if H!= -1{G=H
goto q
}
goto w
s:J=0
goto t
j:ac=int32(*_u8(a,uint32(l0)+4))
if ac&64!=0{y=l0
goto e
}
ad= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ad+1
y=l0
goto e
}
func Fn4499(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,d,F,G,H,e,I,c,t,b,f,g,J,u,K,L int32
var p,k,N,h,q,v,r,i,j,s,O,P,w,x,y,l int32
var n,Q,R,S,T,z,U,A,B,V,C,W,o,X,D int32
E=m.G0
d=E-32
m.G0=d
*_i32(a,uint32(d)+28)=0
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+20)=d+24
*_i32(a,uint32(d)+16)=d+28
G=Fn11538(m,F,9599903,d+16)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G== -1{goto c
}
e= *_i32(a,uint32(d)+28)
if e==0{goto h
}
L=int32(*_u8(a,uint32(e)))
if L==0{o=e
goto d
}
p=22570104
k=22569872
i:N=int32(*_u8(a,uint32(p)))
if N!=0{goto j
}
k:A= *_i32(a,uint32(k)+8)
if A!=0{p=A
k=k+8
goto i
}
o=e
d: *_i32(a,uint32(d))=o
Fn11511(m,1,8760058,d)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c:m.G0=d+32
return
b:return
h:I= *(*int32)(unsafe.Add(a,_consts[41]))
c= *_i32(a,uint32(I)+4)
if c==27953200{goto l
}
if c==27952760{goto m
}
if c==27952848{goto n
}
if c==27952936{goto o
}
if c==27953024{goto p
}
if c==27953112{goto q
}
if c==27953744{goto r
}
if c==27955872{goto s
}
if c==27955784{goto t
}
if c==27955608{goto u
}
if c==27955696{goto v
}
if c==27955960{goto w
}
if c==27954288{goto x
}
if c==27954376{goto y
}
if c==27954464{goto z
}
if c==27954552{goto A
}
if c==27954640{goto B
}
if c==27954728{goto C
}
if c==27954816{goto D
}
if c==27954904{goto E
}
if c==27954992{goto F
}
if c==27955080{goto G
}
if c==27955168{goto H
}
if c==27955256{goto I
}
if c==27955344{goto J
}
if c==27955432{goto K
}
if c==27955520{goto L
}
if c==27952672{goto M
}
t=0
N:b=t
a:f=Fn37997(m,b)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
u=g+20
if f!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
K=0
*_u8(a,uint32(f+u))=uint8(K)
goto c
l:b=22570104
goto a
m:b=22570148
goto a
n:b=22570160
goto a
o:b=22570177
goto a
p:b=22570187
goto a
q:b=22570210
goto a
r:b=22570228
goto a
s:b=22570277
goto a
t:b=22570314
goto a
u:b=22570350
goto a
v:b=22570371
goto a
w:b=22570392
goto a
x:b=22570413
goto a
y:b=22570435
goto a
z:b=22570457
goto a
A:b=22570479
goto a
B:b=22570501
goto a
C:b=22570523
goto a
D:b=22570545
goto a
E:b=22570567
goto a
F:b=22570589
goto a
G:b=22570611
goto a
H:b=22570635
goto a
I:b=22570659
goto a
J:b=22570683
goto a
K:b=22570707
goto a
L:b=22570731
goto a
M:t=22570755
goto N
O:base.MemoryCopy(m,u,b,f)
goto P
Q:D= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(D)+8)=C
*_i32(a,uint32(D)+4)=B
*_i32(a,uint32(l1)+8)=3
goto c
R:B= *_i32(a,uint32(k)+4)
if B==0{o=e
goto d
}
V=Fn37997(m,e)
a=m.M
C=Fn4760(m,e,V)
a=m.M
if C!=0{goto Q
}
W= *_i32(a,uint32(d)+28)
o=W
goto d
j:h=p
S:q=0
v=int32(*_u8(a,uint32(h)))
if v==q{l=e
n=q
goto e
}
r=h+1
i=e
j=v
T:s=int32(*_u8(a,uint32(i)))
if s==0{goto U
}
if j==s{goto f
}
O=Fn37838(m,j)
a=m.M
P=Fn37838(m,s)
a=m.M
if O==P{goto f
}
l=i
n=j
e:Q=Fn37838(m,n)
a=m.M
R=int32(*_u8(a,uint32(l)))
S=Fn37838(m,R)
a=m.M
if Q-S==0{goto R
}
T=Fn37997(m,h)
a=m.M
z=T+h+1
U=int32(*_u8(a,uint32(z)))
if U!=0{h=z
goto S
}
goto k
g:l=x
n=q
goto e
U:l=i
n=j
goto e
f:w=1
x=i+w
y=int32(*_u8(a,uint32(r)))
if y!=0{r=r+w
i=x
j=y
goto T
}
goto g
goto g
}
func Fn4527(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,c,n,f,g,o,p,q,r,s,t,u,v,w int32
var h,d,e,x,y,z,A,B,C,D,E,F,G,i,H,I int32
var J,K,L,N,O,P,Q,R,b,S int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
c= *_i32(a,uint32(l1)+28)
switch c&255{case 0:goto e
case 1:goto f
default:}
f=c& -256
*_i32(a,uint32(l1)+28)=f
if 18433<=uint32(c&65280){goto g
}
h=f
h: *_i32(a,uint32(l1)+28)=h+1024
d= -1
e= *_i32(a,uint32(l1)+32)
x=int32(*_u8(a,uint32(int32(uint32(e)>>18)&63)+uint32(_consts[42])))
y= *_i32(a,uint32(l1)+24)
z= *_i32(a,uint32(l1)+16)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,x,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{b=d
goto b
}
C=int32(*_u8(a,uint32(int32(uint32(e)>>12)&63)+uint32(_consts[42])))
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,C,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{b=d
goto b
}
i=e|l0&255
H=int32(*_u8(a,uint32(int32(uint32(i)>>6)&63)+uint32(_consts[42])))
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+16)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,H,I)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{b=d
goto b
}
N=int32(*_u8(a,uint32(i&63)+uint32(_consts[42])))
O= *_i32(a,uint32(l1)+24)
P= *_i32(a,uint32(l1)+16)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,N,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{b=d
goto b
}
c:b=0
b:S=m.G0
m.G0=S+32
return b
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l1)+28)=c+1
n= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=n|l0<<8&65280
goto c
e: *_i32(a,uint32(l1)+28)=c|1
*_i32(a,uint32(l1)+32)=l0<<16&16711680
goto c
g:g= -1
o= *_i32(a,uint32(l1)+24)
p= *_i32(a,uint32(l1)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,13,o)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{b=g
goto b
}
s= *_i32(a,uint32(l1)+24)
t= *_i32(a,uint32(l1)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,10,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{b=g
goto b
}
w= *_i32(a,uint32(l1)+28)
h=w& -65281
goto h
a:return 0
}
func Fn4529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,l,n,g,h,i,o,p,q,r,b,s,t,u,d int32
var v,e,w,x,y,z,A,B,C,D,E,F,G,H,c,j int32
var I int32
f=0
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
g=l0-9
if int32(1)<<(uint(g)%32)&8388627!=0{goto f
}
h=0
g:if h!=0{c=f
goto a
}
if l0==61{c=f
goto a
}
i=l0-65
if uint32(i)<26{b=i
goto b
}
if uint32(l0-97)<=25{goto h
}
if uint32(l0-48)<=9{goto i
}
switch l0-43{case 0:b=62
goto b
default:case 4:goto j
}
o= *_i32(a,uint32(l1)+24)
p= *_i32(a,uint32(l1)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,-1,o)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
j=q>>31
k:I=m.G0
m.G0=I+32
return j
e:base.Wasm_trap_unreachable()
for{}
a:j=c
goto k
f:h=base.B2i32(uint32(g)<=23)
goto g
b:s= *_i32(a,uint32(l1)+28)
switch s{case 0:goto l
case 1:goto m
case 2:goto n
default:}
*_i32(a,uint32(l1)+28)=0
d= -1
v= *_i32(a,uint32(l1)+32)
e=v|b
w= *_i32(a,uint32(l1)+24)
x= *_i32(a,uint32(l1)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,int32(uint32(e)>>16)&255,w)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y<0{c=d
goto a
}
A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l1)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,int32(uint32(e)>>8)&255,A)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C<0{c=d
goto a
}
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+16)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,e&255,E)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if G<0{c=d
goto a
}
d:c=0
goto a
h:b=l0-71
goto b
i:b=l0+4
goto b
j:b=63
goto b
c:return 0
n: *_i32(a,uint32(l1)+28)=3
u= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=u|b<<6
goto d
m: *_i32(a,uint32(l1)+28)=2
t= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=t|b<<12
goto d
l: *_i32(a,uint32(l1)+28)=1
*_i32(a,uint32(l1)+32)=b<<18
goto d
}
func Fn4532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,e,l,b,f,g,c,h,i,j int32
if uint32(l0-9400)<=270{goto a
}
if uint32(l0-9964)<=375{goto b
}
j=0
c:return j
a:switch l0-9408{case 0:goto d
case 1:goto e
default:}
if uint32(l0-9541)<=5{goto f
}
if l0==9660{goto g
}
*_i32(a,uint32(l1))=0
b=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[45])))
if 57344<uint32(b){goto h
}
f=b
i:if 61440<uint32(b){goto j
}
g=f
k:return g
e: *_i32(a,uint32(l1))=127479
return 127482
d: *_i32(a,uint32(l1))=127466
return 127480
f:d=l0<<1
k=int32(*_i8(a,uint32(d)+uint32(_consts[43])))
e=127397
*_i32(a,uint32(l1))=k+e
l=int32(*_i8(a,uint32(d)+uint32(_consts[44])))
return l+e
g: *_i32(a,uint32(l1))=35
return 8419
h:f=b|983040
goto i
j:g=b|65536
goto k
b:if l0==10064{goto l
}
if uint32(l0-10150)<=8{goto m
}
if l0!=10288{goto n
}
*_i32(a,uint32(l1))=48
return 8419
l: *_i32(a,uint32(l1))=127471
return 127477
m: *_i32(a,uint32(l1))=l0-10101
return 8419
o: *_i32(a,uint32(l1))=0
c=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[46])))
if 57344<uint32(c){goto p
}
h=c
q:if 61440<uint32(c){goto r
}
i=h
s:j=i
goto c
n:if l0!=10231{goto o
}
*_i32(a,uint32(l1))=127482
return 127480
p:h=c|983040
goto q
r:i=c|65536
goto s
}
func Fn5135(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,c,o,d,p,q,g,r,h,e,s,t,u,i,v,j int32
var f,b,k,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T int32
var U,l,V,W int64
_,_,_,_,_,_,_,_,_,_,_=p,x,z,B,D,F,H,J,L,O,Q
n=m.G0
c=n-16
m.G0=c
U= *(*int64)(unsafe.Add(a,_consts[47]))
if U<base.I64_extend_i32_s(l0){goto c
}
o=m.G0
d=o-16
m.G0=d
*_i64(a,uint32(d)+8)=0
l=1000000000
p=Fn37745(m,0,l,d+8)
a=m.M
V= *_i64(a,uint32(d)+8)
W=base.I64_div_u_s(V,l)
m.G0=d+16
*_i64(a,uint32(c)+8)=W
q=Fn37817(m,c+8,28255244)
a=m.M
g=Fn37809(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
*_u8(a,uint32(g)+24)=uint8(h)
e= *(*int32)(unsafe.Add(a,_consts[48]))
if e==h{goto d
}
s=int32(*_u8(a,uint32(e)))
if s==0{goto d
}
t=Fn37990(m,e,8636954)
a=m.M
if t!=0{goto e
}
d:u= *(*int32)(unsafe.Add(a,_consts[49]))
b=u
k=1
f:w=Fn14000(m)
a=m.M
*_i32(a,uint32(c)+4)=w
*_i32(a,uint32(c))=g
x=Fn37939(m,b,9614735,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
switch l0{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
default:}
b:J=Fn38011(m,b,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn37942(m,10,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn37926(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if k!=0{goto c
}
Q=Fn37923(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:switch l0{case 0:goto l
case 1:goto m
default:}
m.G0=c+16
return
a:return
e:i=Fn37934(m,e,9154951)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[49]))
if i!=0{goto n
}
f=j
o:b=f
k=base.B2i32(f==j)
goto f
n:f=i
goto o
k:H=Fn37951(m,9605983,6,1,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
j:F=Fn37951(m,9606758,8,1,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:D=Fn37951(m,9606120,8,1,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:B=Fn37951(m,9604802,6,1,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g:z=Fn37951(m,9604796,12,1,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
l:Fn37793(m,-2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:Fn13860(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn5307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,D,E,i,j,F,G,d,k,H,I,J,l,n,K int32
var o,p,L,N,O,q,b,P,r,Q,s,t,u,v,R,S int32
var w,x,g,y,z,A,B,T,U,V,W,C,e int32
var h int64
f=m.G0
c=f+ -64
m.G0=c
if l3!=0{goto d
}
D= *_i32(a,uint32(l0)+24)
if D!=0{goto d
}
Fn11516(m,l2)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
e=0
c:m.G0=c- -64
return e
d:i=0
*(*int32)(unsafe.Add(a,_consts[50]))=i
base.MemoryFill(m,l1,i,int32(128))
j= *_i32(a,uint32(l0)+20)
if j!=0{goto f
}
g:e=1
goto c
b:return 0
f:F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+16)
d=G
k=j
h:H=int32(*_u8(a,uint32(d+8)))
if H==0{goto e
}
h=Fn13638(m,d,f+-1)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J=int32(*_u8(a,uint32(c)+63))
if J==1{goto i
}
r=int32(*(*uint16)(unsafe.Add(a,_consts[51])))
if base.B2i32(h<base.I64_extend_i32_u(r))&base.B2i32(0<h)==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[50]))=0
s=base.I32_wrap_i64(h)
if uint32(s-1025)<=4294966271{goto k
}
t=1
u=s-t
v=l1+int32(uint32(u)>>3)
R=int32(*_u8(a,uint32(v)))
S=int32(int64(R)|int64(t<<(uint(u&7)%32)))
*_u8(a,uint32(v))=uint8(S)
w=0
l:if w==0{goto e
}
x=0
g= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[52]))=g
y= *(*int32)(unsafe.Add(a,_consts[53]))
if y==x{goto m
}
A=y
n:if uint32(g)<=76{goto o
}
B=0
p:T=int32(*_u16(a,uint32(B<<1)+uint32(_consts[54])))
U= *_i32(a,uint32(A)+20)
V=Fn37851(m,T+26781896,U)
a=m.M
*_i32(a,uint32(c)+16)=V
Fn10898(m,0,2,8635152,f+-48)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
e=x
goto c
e:C=k-1
if C!=0{d=d+(32-F<<2&16)
k=C
goto h
}
goto g
i:l=int32(*_u8(a,uint32(d)+8))
if l==10{goto q
}
o=d
p=l
r:switch p&255-2{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
case 8,9,13,15:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 14:goto E
case 16:goto F
case 17:goto G
default:q=8793884
}
H:b=q
a: *_i32(a,uint32(c))=b
Fn11510(m,l2,8752724,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
e=0
goto c
F:q=8787396
goto H
t:b=8879606
goto a
s:b=8905609
goto a
A:base.Wasm_trap_unreachable()
for{}
G:b=8524527
goto a
E:b=9023364
goto a
D:b=9017202
goto a
x:b=8423666
goto a
C:b=8952703
goto a
B:b=8952984
goto a
z:b=8987399
goto a
w:b=8850815
goto a
v:b=8524692
goto a
u:b=8482294
goto a
y:L= *_i32(a,uint32(o))
N= *_i32(a,uint32(L)+16)
O= *_i32(a,uint32(N)+4)
b=O+20
goto a
q:n= *_i32(a,uint32(d))
K=int32(*_u8(a,uint32(n)+16))
o=n+8
p=K
goto r
j: *_i32(a,uint32(c)+32)=r-1
Fn11511(m,l2,9101586,f+-32)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
e=0
goto c
k: *(*int32)(unsafe.Add(a,_consts[50]))=28
w= -1
goto l
m:z=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=z
A=z
goto n
o:B=g
goto p
}
func Fn5358(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,t,d,h,u,i,v,w,b,e,x,y,j,k,z,l int32
var n,o,p,A,f,B,C,D,E,F,q,c,G,r,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U int32
var s int64
g=0
t=m.G0
d=t-16
m.G0=d
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto f
}
w= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(w-8))
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==6{goto g
}
j=1
k=Fn11520(m,e,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k!=0{f=k
goto c
}
l=9
n=e
o=j
p=4
h:Fn11503(m,l,o,0,p,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=d+16
return
c:B= *_i32(a,uint32(f)+16)
if B==0{goto i
}
D=int32(*(*uint16)(unsafe.Add(a,_consts[55])))
*_u16(a,uint32(b)+36)=uint16(D)
E= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+32)=E
F= *_i32(a,uint32(b)+88)
if F!=0{goto j
}
k:K= *_i32(a,uint32(b)+60)
if K==0{goto l
}
Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+8)
s=m.T0[R].(func(*base.Module,int32,int32)int64)(m,b,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s== -1{goto m
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=s
goto b
f:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{l=h
n=g
o=g
p=0
goto h
}
a:return
g:y= *_i32(a,uint32(e))
f=y
goto c
i:Fn11516(m,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:q=0
*_i32(a,uint32(b)+88)=q
c= *_i32(a,uint32(b)+92)
G= *_i32(a,uint32(c))
r=G-1
*_i32(a,uint32(c))=r
if r==q{goto n
}
I= *_i32(a,uint32(c)+4)
if I&-1008!=0{goto d
}
Fn13207(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d: *_i32(a,uint32(b)+92)=0
goto k
n:Fn13596(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
l:L= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(L)+16)
O= *_i32(a,uint32(N)+4)
*_i32(a,uint32(d))=O+20
Fn13876(m,0,9022203,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
m:T=Fn37990(m,b+32,9432357)
a=m.M
if T!=0{goto o
}
e: *_i32(a,uint32(l1)+8)=2
goto b
o:Fn5343(m,b,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
goto e
}
func Fn5600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,c,A,o,B,C,d,b,p,q,r,D,s,g,e int32
var E,F,t,G,h,u,i,v,f,H,w,I,x,J,j,y int32
var z,k int32
l=0
n= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1))=n
c=Fn11465(m,4,n,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o= *_i32(a,uint32(l0)+20)
if o==0{k=c
goto d
}
B= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(l0)+16)
d=C
b=l
p=o
f:q=int32(*_u8(a,uint32(d+8)))
switch q{case 0:y=b
goto e
default:s=q
g=d
case 10:goto g
}
h:switch s&255-1{case 0:j=0
goto c
default:case 5:goto i
}
t=Fn13649(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if t!=0{goto j
}
if b!=0{goto k
}
l:Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
d:return k
a:return 0
m:k=c
goto d
e:z=p-1
if z!=0{d=d+(32-B<<2&16)
b=y
p=z
goto f
}
goto m
g:r= *_i32(a,uint32(d))
D=int32(*_u8(a,uint32(r)+16))
s=D
g=r+8
goto h
c: *_i32(a,uint32(c+b<<2))=j
y=b+1
goto e
i:e= *_i32(a,uint32(g))
E=int32(*_u8(a,uint32(e)+4))
if E&64==0{goto n
}
o:j=e+20
goto c
n:F= *_i32(a,uint32(e))
*_i32(a,uint32(e))=F+1
goto o
j:j=t+20
goto c
k:h=c
u=b
p:i= *_i32(a,uint32(h))
if i==0{goto b
}
v= *_i32(a,uint32(i-16))
if v&64!=0{goto b
}
f=i-20
H= *_i32(a,uint32(f))
w=H-1
*_i32(a,uint32(f))=w
if w!=0{goto b
}
if v&128!=0{goto q
}
Fn11415(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:x=u-1
if x!=0{h=h+4
u=x
goto p
}
goto l
q:Fn38023(m,f)
a=m.M
goto b
}
func Fn5776(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,d,k,l,c,e,n,o,p,q,r,s,f int32
var t,u,v,w,g,x,y,z,A,B,C,D,E,F,G int32
_=o
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(d)+20)
l= *_i32(a,uint32(k))
c=d-l
e= *_i32(a,uint32(c))
if e==0{goto d
}
q= *_i32(a,uint32(e)+236)
if q!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
d:n= *(*int32)(unsafe.Add(a,_consts[57]))
o=Fn11991(m,n,0,8520894,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
f= *_i32(a,uint32(c))
t= *_i32(a,uint32(f)+236)
u= *_i32(a,uint32(f)+232)
Fn11556(m,l1,8830266,4,t,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c))
g= *_i32(a,uint32(w)+228)
switch g-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
default:case 15:goto j
case 16:goto k
case 17:goto l
}
*_i32(a,uint32(b))=g
E=Fn13852(m,0,9514614,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn11554(m,l1,8916188,9,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
l:Fn11555(m,l1,8916188,9,9409421)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
k:Fn11555(m,l1,8916188,9,9377628)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:Fn11555(m,l1,8916188,9,9256246)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:Fn11555(m,l1,8916188,9,9409776)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:Fn11555(m,l1,8916188,9,9380586)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:Fn11555(m,l1,8916188,9,9425641)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:Fn11555(m,l1,8916188,9,9385462)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn5949(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,x,b,y,h,z,e,A,i,B,C,j,k,l,n,D int32
var d,E,F,G,H,I,o,p,J,q,r,K,L,N,s,c int32
var O,P,t,Q,f,u int32
var R,v,S,w int64
g=0
x=m.G0
b=x-48
m.G0=b
*_i64(a,uint32(b)+32)=0
y= *_i32(a,uint32(l0)+28)
if y!=2{goto h
}
e=l0- -64
A=int32(*_u8(a,uint32(l0)+72))
if A==4{goto i
}
i=2
B=Fn11526(m,e,b+40,i)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto d
}
j=e
k=i
l=9
j:n=0
Fn11503(m,l,k,n,n,j)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:m.G0=b+48
return
d:d=l0+48
E=int32(*_u8(a,uint32(l0)+56))
switch E-4{case 0:goto k
default:case 5:goto l
}
H=Fn11526(m,d,b+32,1)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto e
}
o=int32(*_u8(a,uint32(d)+8))
if o==10{goto m
}
q=d
r=o
n:switch r&255-2{case 0:goto o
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
default:s=8793884
}
D:c=s
a: *_i32(a,uint32(b)+16)=c
Fn11510(m,1,8757037,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto c
h:h=2
Fn11502(m,h,h)
a=m.M
z=m.ExcPending
if z==0{j=g
k=g
l=1
goto j
}
b:return
i:R= *_i64(a,uint32(e))
*_i64(a,uint32(b)+40)=R
goto d
f:if 2147483648<=uint64(w){goto E
}
t= *_i32(a,uint32(b)+40)
if 21<=uint32(t){goto F
}
Q=int32(*_i16(a,uint32(t<<1)+uint32(_consts[58])))
f=Q
G:if 0<=f{goto g
}
u= *(*int32)(unsafe.Add(a,_consts[50]))
if u==0{goto g
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[59]))=u
goto c
e:S= *_i64(a,uint32(b)+32)
w=S
goto f
k:v= *_i64(a,uint32(d))
*_i64(a,uint32(b)+32)=v
w=v
goto f
l:F=Fn5931(m,d,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!= -1{goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
B:s=8787396
goto D
p:c=8879606
goto a
o:c=8905609
goto a
w:base.Wasm_trap_unreachable()
for{}
C:c=8524527
goto a
A:c=9023364
goto a
z:c=9017202
goto a
t:c=8423666
goto a
y:c=8952703
goto a
x:c=8952984
goto a
v:c=8987399
goto a
s:c=8850815
goto a
r:c=8524692
goto a
q:c=8482294
goto a
u:K= *_i32(a,uint32(q))
L= *_i32(a,uint32(K)+16)
N= *_i32(a,uint32(L)+4)
c=N+20
goto a
m:p= *_i32(a,uint32(d))
J=int32(*_u8(a,uint32(p)+16))
q=p+8
r=J
goto n
E: *_i32(a,uint32(b))=2147483647
Fn10898(m,0,2,9102127,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[59]))=8
goto c
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f)
goto c
F: *(*int32)(unsafe.Add(a,_consts[50]))=28
f= -1
goto G
}
func Fn6399(m*base.Module,l0 int32)int32{a:=m.M
var u,d,b,v,w,x,j,y,z,f,k,l,n,A,c,o int32
var h,p,B,g,C,D,q,i,E,F,G,H,e,I,J,K int32
var L,N,r,O,s,P,Q,R,t int32
var S,T int64
_,_=G,J
u=m.G0
d=u-16
m.G0=d
b=Fn11440(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+24)
Fn13253(m,b,w,501,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
if j!=0{goto e
}
f:P= *_i32(a,uint32(b)+24)
if P==0{goto g
}
t=b
h:m.G0=d+16
return t
a:return 0
e:y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(l0)+16)
f=z
k=j
i:l=int32(*_u8(a,uint32(f+8)))
switch l{case 0:goto b
default:c=f
o=l
case 10:goto j
}
k:switch o&255-4{case 0:i=c
goto c
default:case 2:goto l
}
b:s=k-1
if s!=0{f=f+(32-y<<2&16)
k=s
goto i
}
goto f
j:n= *_i32(a,uint32(f))
A=int32(*_u8(a,uint32(n)+16))
c=n+8
o=A
goto k
m:e=Fn13655(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn13298(m,b,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if e==0{goto b
}
L=int32(*_u8(a,uint32(e)+4))
if L&64!=0{goto b
}
N= *_i32(a,uint32(e))
r=N-1
*_i32(a,uint32(e))=r
if r!=0{goto b
}
Fn11415(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
d:F= *_i32(a,uint32(c))
G=Fn13298(m,b,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
c:T= *_i64(a,uint32(i))
Fn13296(m,b,T)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:h= *_i32(a,uint32(c))
p= *_i32(a,uint32(h)+16)
if p==0{goto b
}
B=int32(*_i8(a,uint32(h)+20))
if 58<=B{goto d
}
g=0
C=Fn13637(m,h+20,p,d+8,g,g,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==4{goto n
}
q=int32(*_u8(a,uint32(c)+8))
if q==6{goto d
}
if q!=4{goto m
}
i=c
goto c
n:S= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d))=S
i=d
goto c
g:Fn13313(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11459(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
t=0
goto h
}
func Fn6425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,aa,b,ab,w,ac,f,ad,ae,x,y,af,c,g,ag,ah int32
var z,A,ai,B,C,D,E,F,G,aj,H,ak,I,d,J,h int32
var i,K,al,L,am,N,j,O,k,an,P,l,n,Q,ao,R int32
var ap,S,o,T,p,aq,U,q,r,V,ar,W,as,X,s,Y int32
var t,Z,at,u,au,av,aw,ax,ay,v int32
e=0
aa=m.G0
b=aa-16
m.G0=b
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=0
ab= *_i32(a,uint32(l0)+28)
if ab!=2{goto j
}
f=l0+48
ad=int32(*_u8(a,uint32(l0)+56))
if ad==6{goto k
}
x=1
y=Fn11520(m,f,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if y==0{B=f
C=x
goto l
}
c=y
m:g=l0- -64
ag=int32(*_u8(a,uint32(l0)+72))
if ag==6{goto n
}
z=2
A=Fn11520(m,g,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if A!=0{H=A
goto d
}
B=g
C=z
l:D=B
E=4
F=C
G=9
o:Fn11503(m,G,F,0,E,D)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
v= -1
e:m.G0=b+16
return v
d:ak= *_i32(a,uint32(c)+16)
if ak!=8{goto b
}
I= -559038242
d=c+20
J=9187519
if d==J{goto p
}
h=d
i=J
K=8
q:al=int32(*_u8(a,uint32(h)))
L=int32(*_u8(a,uint32(al)+uint32(_consts[60])))
am=int32(*_u8(a,uint32(i)))
N=int32(*_u8(a,uint32(am)+uint32(_consts[60])))
if L==N{goto r
}
k=L-N
f:if k==0{u=I
goto c
}
an= *_i32(a,uint32(c)+16)
if an!=8{goto b
}
P=9299194
if d==P{goto s
}
l=d
n=P
Q=8
t:ao=int32(*_u8(a,uint32(l)))
R=int32(*_u8(a,uint32(ao)+uint32(_consts[60])))
ap=int32(*_u8(a,uint32(n)))
S=int32(*_u8(a,uint32(ap)+uint32(_consts[60])))
if R==S{goto u
}
p=R-S
g:if p==0{u=I
goto c
}
aq= *_i32(a,uint32(c)+16)
if aq!=8{goto b
}
U=9282246
if d==U{goto v
}
q=d
r=U
V=8
w:ar=int32(*_u8(a,uint32(q)))
W=int32(*_u8(a,uint32(ar)+uint32(_consts[60])))
as=int32(*_u8(a,uint32(r)))
X=int32(*_u8(a,uint32(as)+uint32(_consts[60])))
if W==X{goto x
}
t=W-X
h:if t==0{u= -559038241
goto c
}
b:Z=0
Fn10898(m,Z,2,9197227,Z)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
v= -1
goto e
j:w=2
Fn11502(m,w,w)
a=m.M
ac=m.ExcPending
if ac==0{D=e
E=e
F=e
G=1
goto o
}
a:return 0
k:ae= *_i32(a,uint32(f))
c=ae
goto m
n:ah= *_i32(a,uint32(g))
H=ah
goto d
c: *_i32(a,uint32(l5))=u
Fn6483(m,b,2,9197299,6)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn6524(m,b,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn6526(m,b,H,l1,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=ax
ay= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=ay
v=0
goto e
p:k=0
goto f
y:k=0
goto f
r:j=1
O=K-j
if O!=0{h=h+j
i=i+j
K=O
goto q
}
goto y
s:p=0
goto g
z:p=0
goto g
u:o=1
T=Q-o
if T!=0{l=l+o
n=n+o
Q=T
goto t
}
goto z
v:t=0
goto h
i:t=0
goto h
x:s=1
Y=V-s
if Y!=0{q=q+s
r=r+s
V=Y
goto w
}
goto i
goto i
}
func Fn6563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,b,e,k,l,n,d,o,i,p,f,q,r,s,t,g int32
var u,v,w,x,y,z,A,B,C,D,E,h,F,G,H,I int32
var J,K,L,N,O,c int32
var P,Q,R int64
_,_,_,_=x,F,H,N
j=m.G0
b=j-32
m.G0=b
if l4!= -559038242{goto c
}
f=Fn6501(m,l2,b+28)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto d
}
r= *_i32(a,uint32(b)+28)
Fn6502(m,l2,f,r,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11415(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
e:u=int32(*_u16(a,uint32(l2)+148))
if u==0{goto f
}
w= *_i32(a,uint32(l3))
x=Fn13302(m,w,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=g
b:m.G0=b+32
return c
g:z=Fn6499(m,l2,b+28)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{goto h
}
D=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=D
h=0
Q=int64(*_i32(a,uint32(b)+28))
F=Fn6554(m,l2,Q,h,b+8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn6561(m,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u16(a,uint32(l2)+148))
if J==0{goto i
}
L= *_i32(a,uint32(l3))
N=Fn13302(m,L,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=h
goto b
c:if l4!=0{goto g
}
e=Fn6501(m,l2,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{goto j
}
d=0
k:o=int32(*_u16(a,uint32(l2)+148))
if o==0{goto l
}
Fn11567(m,l3,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m:c=d-1
goto b
a:return 0
j:l=int32(*_u8(a,uint32(e)))
Fn11415(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=base.B2i32(l==43)
goto k
l:if d!=0{goto n
}
i=2
o: *_i32(a,uint32(l1)+8)=i
goto m
n:i=3
goto o
d: *_i32(a,uint32(b)+16)=2
g= -1
goto e
f:v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=v
P= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=P
c=g
goto b
h:B=int32(*_u16(a,uint32(l2)+148))
if B==0{goto p
}
Fn11567(m,l3,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= -1
goto b
p: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
i:K= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=K
R= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=R
c=h
goto b
}
func Fn7031(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,C,g,D,E,e,F,k,h,l,n,o,c,G,H int32
var I,J,p,K,q,r,i,f,L,N,O,s,P,t,u,v int32
var w,d,Q,R,S,T,x,U,j,y,z,A,V,W int32
var X,Y int64
_,_,_,_=D,H,N,R
B=m.G0
b=B-16
m.G0=b
*_i64(a,uint32(b)+8)=0
Fn13751(m,l0,l1,4,5288,5289)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=15
D=Fn13743(m,b+8,g,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=15
k=e+F
X= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(k)+20)=X
Y= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(k)+27)=Y
if l1!=0{goto b
}
z=g
A=e
c:V=0
*_u8(a,uint32(z+A)+20)=uint8(V)
W= *_i32(a,uint32(b)+8)
m.G0=b+16
return W
a:return 0
b:h=l0
l=l1
n=g
o=e
d:c=n+1
G= *_i32(a,uint32(b)+12)
if uint32(G)<=uint32(c){goto e
}
p=o
f:K=91
*_u8(a,uint32(c+p+19))=uint8(K)
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(q)+16)=c
r= *_i32(a,uint32(h))
i= *_i32(a,uint32(r)+16)
f=i+c
L= *_i32(a,uint32(b)+12)
if uint32(L)<=uint32(f){goto g
}
t=c
u=q
h:if i!=0{goto i
}
j:w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(w)+16)=f
d=f+1
Q= *_i32(a,uint32(b)+12)
if uint32(Q)<=uint32(d){goto k
}
x=w
l:U=93
*_u8(a,uint32(d+x+19))=uint8(U)
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j)+16)=d
y=l-1
if y!=0{h=h+4
l=y
n=d
o=j
goto d
}
z=d
A=j
goto c
e:H=Fn13743(m,b+8,c,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+8)
p=J
goto f
g:N=Fn13743(m,b+8,f,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s= *_i32(a,uint32(b)+8)
P= *_i32(a,uint32(s)+16)
t=P
u=s
goto h
i:v=20
base.MemoryCopy(m,t+u+v,r+v,i)
goto j
k:R=Fn13743(m,b+8,d,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+8)
x=T
goto l
}
func Fn7268(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,h,i,v,w,j,x,b,y,k,l,z,A,f int32
var n,B,C,D,c,E,g,o,F,G,d,e,H,p,q,r int32
var I,J,K,L,N,O int32
_=N
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(u-16))
if h==0{goto f
}
b= *_i32(a,uint32(h))
if b==0{goto g
}
k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+4)
if l&16!=0{goto h
}
if l&512!=0{goto b
}
C= *_i32(a,uint32(k)+32)
D= *_i32(a,uint32(b))
c=C+(D-32)&-16
i:if c==0{goto b
}
E=int32(*_u8(a,uint32(c)+8))
g=c
o=E
j:switch o&255{case 0:goto b
default:d=g
case 10:goto k
}
l:e= *_i32(a,uint32(d))
H= *_i32(a,uint32(d)+4)
p= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1)+4)=H
*_i32(a,uint32(l1))=e
if p&65280==0{goto c
}
q= *_i32(a,uint32(e)+4)
if q&15!=8{goto m
}
r=0
n:if r==0{goto o
}
Fn13807(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=int32(*_u8(a,uint32(l1)+8))
if K!=11{goto d
}
L= *_i32(a,uint32(b)+20)
N=Fn12019(m,l1,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d:return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
f:i= *(*int32)(unsafe.Add(a,_consts[2]))
if i!=0{goto p
}
q:j=0
Fn13876(m,j,8521472,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
p:v= *_i32(a,uint32(i)+16)
w= *(*int32)(unsafe.Add(a,_consts[63]))
if v==w{goto d
}
goto q
g:Fn13870(m,8192,8533244,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
k:G= *_i32(a,uint32(g))
d=G+8
goto l
b:Fn13870(m,8192,8533244,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
h:z= *_i32(a,uint32(k)+36)
A= *_i32(a,uint32(b))
f=z+A<<4
n=int32(*_u8(a,uint32(f)+8))
if n!=12{g=f
o=n
goto j
}
B= *_i32(a,uint32(f))
c=B
goto i
m:r=q&128
goto n
o:I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I+1
goto c
}
func Fn7382(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,j,k,l,e,n,o,p,q,b,r,s,t,d int32
var u,v,w,x,y,f,z,A,B,g,C int32
var D,E,F,G,H int64
_=v
h=m.G0
c=h-32
m.G0=c
i=1
*_u8(a,uint32(c)+23)=uint8(i)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+24
*_i32(a,uint32(c)+4)=c+23
k=Fn11538(m,j,9600723,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
e=int32(*_u8(a,uint32(c)+23))
if e!=0{goto c
}
n= *(*int32)(unsafe.Add(a,_consts[65]))
if n!=2{goto c
}
Fn7367(m,2,8875792)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
D= *(*int64)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
b:m.G0=c+32
return
a:return
c:if e!=0{goto d
}
p=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if p&1==0{goto d
}
Fn7365(m,8485486)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:E= *(*int64)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=E
if e!=0{goto b
}
b=Fn11439(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+16)=20
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
s=0
*_u8(a,uint32(b)+40)=uint8(s)
F= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+20)=F
G= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(b)+28)=G
t= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(b)+36)=t
H= *_i64(a,uint32(c)+24)
d=Fn13647(m,H)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn13409(m,b,d,1,16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto e
}
y= *_i32(a,uint32(b))
f=y-1
*_i32(a,uint32(b))=f
if f!=0{goto e
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e:A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{goto b
}
B= *_i32(a,uint32(d))
g=B-1
*_i32(a,uint32(d))=g
if g!=0{goto b
}
Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn7537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var I,q,r,J,s,t,K,L,u,c,e,v,f,N,g,O int32
var P,w,Q,h,x,y,z,b,R,S,T,U,A,V,B,W int32
var i,j,X,d,k,C,l,Y,D,n,Z,aa,E,ab,o,F int32
var p,G,H,ac int32
_,_,_=O,S,Z
if l1!=0{goto c
}
i=Fn37997(m,l2)
a=m.M
j= *_i32(a,uint32(l3))
if j==0{goto d
}
X= *_i32(a,uint32(j)+16)
d=i
k=X
C=j
e:l=d+k
Y= *_i32(a,uint32(l3)+4)
if uint32(l)<uint32(Y){o=d
F=k
p=l
G=C
goto f
}
D=d
n=l
g:Z=Fn13743(m,l3,n,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
E= *_i32(a,uint32(l3))
ab= *_i32(a,uint32(E)+16)
o=D
F=ab
p=n
G=E
f:if o!=0{goto h
}
i:H= *_i32(a,uint32(l3))
*_i32(a,uint32(H)+16)=p
ac=0
*_u8(a,uint32(H+p)+20)=uint8(ac)
return
c:I= *(*int32)(unsafe.Add(a,_consts[70]))
switch I-1{case 0:goto j
case 1:q=8856155
r=9437421
goto b
default:t=l1
}
k:K=Fn7534(m,l0,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
u= *_i32(a,uint32(K)+12)
c=Fn37997(m,u)
a=m.M
e= *_i32(a,uint32(l3))
if e!=0{goto l
}
g=c
m:O=Fn13743(m,l3,g,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
w= *_i32(a,uint32(l3))
Q= *_i32(a,uint32(w)+16)
h=g
x=w
y=Q
n:if c!=0{goto o
}
p:z= *_i32(a,uint32(l3))
*_i32(a,uint32(z)+16)=h
b=h+1
R= *_i32(a,uint32(l3)+4)
if uint32(R)<=uint32(b){goto q
}
A=z
r:V=58
*_u8(a,uint32(A+b+19))=uint8(V)
B= *_i32(a,uint32(l3))
*_i32(a,uint32(B)+16)=b
W=Fn37997(m,l2)
a=m.M
d=W
k=b
C=B
goto e
b:J=Fn37990(m,l1,r)
a=m.M
if J!=0{goto s
}
s=q
t:t=s
goto k
j:q=9437421
r=8856155
goto b
s:s=l1
goto t
a:return
l:v= *_i32(a,uint32(e)+16)
f=v+c
N= *_i32(a,uint32(l3)+4)
if uint32(f)<uint32(N){h=f
x=e
y=v
goto n
}
g=f
goto m
o:base.MemoryCopy(m,x+y+20,u,c)
goto p
q:S=Fn13743(m,l3,b,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l3))
A=U
goto r
d:D=i
n=i
goto g
h:base.MemoryCopy(m,F+G+20,l2,o)
goto i
}
func Fn7716(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,s,b,t,u,v,w,c,l,x,y,z,g,n,A,B int32
var o,C,D,E,h,F,G,H,e,p,I,i,f,j,J,K int32
var k,q,L,r,N int32
d=0
s=m.G0
b=s-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=d
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b)+8)=b+24
u=Fn11538(m,t,9511176,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(w-8))
if c==0{goto c
}
*_i32(a,uint32(c)+56)=1
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+12)=y
z= *_i32(a,uint32(c)+20)
if z!=0{goto d
}
e: *_i32(a,uint32(c)+24)=2
h= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+20)=h
if h==0{goto b
}
F=Fn11465(m,h,16,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+16)=F
H= *_i32(a,uint32(c)+20)
if H==0{goto b
}
e=4
p=d
f:I= *_i32(a,uint32(b)+20)
i=I+e
f=4
j= *_i32(a,uint32(i-f))
J= *_i32(a,uint32(i))
K= *_i32(a,uint32(c)+16)
k=K+e
q= *_i32(a,uint32(i+f))
*_i32(a,uint32(k+f))=q
*_i32(a,uint32(k))=J
*_i32(a,uint32(k-f))=j
if q&65280!=0{goto g
}
h:r=p+1
N= *_i32(a,uint32(c)+20)
if uint32(r)<uint32(N){e=e+16
p=r
goto f
}
b:m.G0=b+32
return
a:return
c:l=0
Fn13876(m,l,8520821,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
d:g=0
n=d
i:A= *_i32(a,uint32(c)+16)
Fn13803(m,A+g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o=n+1
C= *_i32(a,uint32(c)+20)
if uint32(o)<uint32(C){g=g+16
n=o
goto i
}
D= *_i32(a,uint32(c)+16)
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
g:L= *_i32(a,uint32(j))
*_i32(a,uint32(j))=L+1
goto h
}
func Fn7898(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,d,t,u int32
var v,e,c,w,f,x,y,z,A,B,C,D,E,F,G int32
var H int64
_,_=u,D
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+32
*_i32(a,uint32(b+16))=b+44
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+40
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
q= *_i32(a,uint32(b)+32)
if q!=64{goto e
}
d= *_i32(a,uint32(b)+28)
if uint32(d+41)<=16{goto f
}
e= *_i32(a,uint32(b)+44)
c=Fn11462(m,(d+44)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=d+16
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
x= *_i32(a,uint32(b)+40)
H=int64(*_u32(a,uint32(b)+28))
y= *_i32(a,uint32(b)+36)
z=Fn36890(m,f,x,H,y,e+32,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto g
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
F= *_i32(a,uint32(b)+28)
G=0
*_u8(a,uint32(f+F+16))=uint8(G)
b:m.G0=b+48
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,o,2,8840071,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,r,3,8839414,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:t= *(*int32)(unsafe.Add(a,_consts[71]))
u=Fn11970(m,t,8435638,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[71]))
D=Fn11970(m,C,8647430,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn8009(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,c,q,r,s,t,u,v,w,x,y,b,z,A int32
var B,C,D,f,i,j,e,g,E,F,h,k,G,H,I,d int32
var l,J int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
r=Fn11538(m,q,8635180,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
v= *_i32(a,uint32(c)+8)
if v!=3584{goto g
}
y= *_i32(a,uint32(c)+12)
b= *(*int32)(unsafe.Add(a,_consts[72]))
z= *_i32(a,uint32(b))
if z!=0{goto h
}
D= *_i32(a,uint32(b)+8)
f=D+2560
*_i32(a,uint32(b)+8)=f
i= *_i32(a,uint32(b)+12)
if uint32(f)<uint32(i){goto i
}
j=f
j: *_i32(a,uint32(b)+12)=j
e= *_i32(a,uint32(b)+132)
if e!=0{goto k
}
G=Fn11424(m,b,28)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=G
b:l=2400
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
base.MemoryCopy(m,d+20,y,l)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(d)+2420)=uint8(J)
c:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
g:w= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,w,1,8839614,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
h:A= *_i32(a,uint32(b)+216)
B=m.T0[A].(func(*base.Module,int32)int32)(m,2560)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=B
goto b
i:j=i
goto j
l:Fn11412(m,9034478)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:g= *_i32(a,uint32(e))
if g!=0{goto m
}
d: *_i32(a,uint32(b)+132)=g
d=e
goto b
m:E= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(e)+2556)
h=E^(F^(e+2556))
k=8
if g!=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(h,k){goto l
}
goto d
goto d
}
func Fn8148(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,h,e,i,w,x,j,y,f,k,z,g,A int32
var B,l,C,D,E,c,F,G,n,o,p,q,r,H,I,J int32
var K,L,N,d,O,s,P int32
_=K
t=m.G0
b=t-8208
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=0{goto d
}
h= *_i32(a,uint32(l0)+16)
e=h-4152
i= *_i32(a,uint32(e))
if i!=0{f=i
goto c
}
w=Fn8125(m,h-4168)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
j= *_i32(a,uint32(e))
if j!=0{f=j
goto c
}
Fn13880(m,8395469,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+8208
return
d:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
c:k=f+20
z=int32(*_u8(a,uint32(f)+20))
if z!=47{goto e
}
E=Fn37772(m,k,b+4112,4095)
a=m.M
c=E
f:if c== -1{goto g
}
N=0
*_u8(a,uint32(b+4112+c))=uint8(N)
d=Fn11462(m,(c+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
P=0
*_u8(a,uint32(c+s))=uint8(P)
goto b
e:g=0
A=Fn10877(m,k,b+16,g,g,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{D=Fn37772(m,b+16,b+4112,4095)
a=m.M
c=D
goto f
}
l=0
Fn10898(m,l,2,8400506,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:F= *(*int32)(unsafe.Add(a,_consts[73]))
G= *_i32(a,uint32(e))
n= *(*int32)(unsafe.Add(a,_consts[50]))
o= *(*int32)(unsafe.Add(a,_consts[53]))
if o==0{goto j
}
q=o
k:if uint32(n)<=76{goto l
}
r=0
m:H=int32(*_u16(a,uint32(r<<1)+uint32(_consts[54])))
I= *_i32(a,uint32(q)+20)
J=Fn37851(m,H+26781896,I)
a=m.M
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b))=G
K=Fn11991(m,F,0,8623698,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:p=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=p
q=p
goto k
l:r=n
goto m
h:base.MemoryCopy(m,s,b+4112,c)
goto i
}
func Fn8259(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,d,y,z,A,B,h,j,C,k,l,f,D,g,n,i int32
var o,p,q,r,s,b,c,t int32
var e,E,u,v,w int64
x=m.G0
d=x-16
m.G0=d
*_i64(a,uint32(d)+8)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+8
z=Fn11538(m,y,8784403,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z== -1{goto a
}
e= *_i64(a,uint32(d)+8)
if e<0{goto c
}
h= *_i32(a,uint32(l0)+16)
j=h-24
C= *_i32(a,uint32(j))
if C!=0{goto a
}
k=h-16
E= *_i64(a,uint32(k))
if 0<=E{goto a
}
*_i64(a,uint32(k))= -1
l=h-32
u=0
*_i64(a,uint32(l))=u
if e==u{goto a
}
v=4026531840
if uint64(v)<=uint64(e){goto d
}
w=e
e:f=Fn11476(m,base.I32_wrap_i64(w),16,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(j))=f
if f==0{goto a
}
*_i64(a,uint32(l))=e
g=base.I32_wrap_i64(e)
if g==0{goto a
}
n=g&7
if n!=0{goto f
}
s=f
g:if uint32((g-1)&268435455)<7{goto a
}
b=s
h:c=1
*_i32(a,uint32(b+120))=c
*_i32(a,uint32(b+104))=c
*_i32(a,uint32(b+88))=c
*_i32(a,uint32(b+72))=c
*_i32(a,uint32(b+56))=c
*_i32(a,uint32(b+40))=c
*_i32(a,uint32(b+24))=c
*_i32(a,uint32(b+8))=c
t=b+128
if t!=f+g<<4{b=t
goto h
}
a:m.G0=d+16
return
b:return
c:Fn11511(m,1,9434711,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto a
d:w=v
goto e
f:i=f
o=n
i:p=1
*_i32(a,uint32(i+8))=p
q=i+16
r=o-p
if r!=0{i=q
o=r
goto i
}
s=q
goto g
}
func Fn8450(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,d,g,x,h,c,i int64
var y,z,A,j,B,k,C,l,e,D,E,F,G,H,n,o int32
var p,q,r,s,I,t,J,u,K,b,L,N,O,v,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
f=0
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
j=1
B= *_i32(a,uint32(l0)+28)
if B!=j{goto e
}
e=l0+48
D=int32(*_u8(a,uint32(e)+8))
switch D-7{case 0:n=1
goto f
case 1:goto g
default:}
n=0
f:o=n
h:if o!=0{goto i
}
p=10
q=9
r=e
s=1
j:Fn11503(m,q,s,0,p,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k:ac=m.G0
m.G0=ac+32
return
d:base.Wasm_trap_unreachable()
for{}
i:t= *_i32(a,uint32(l0)+48)
J=int32(*_u8(a,uint32(l0)+56))
if J==7{goto l
}
u= *_i32(a,uint32(t)+16)
K= *_i32(a,uint32(u)+296)
b=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,u,e,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[2]))
if N==0{goto m
}
if b==0{goto c
}
c=f
b:Fn13460(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[2]))
if ab!=0{goto c
}
i=c
n: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
c:goto k
e:k=1
Fn11502(m,k,k)
a=m.M
C=m.ExcPending
if C==0{l=0
p=l
q=j
r=0
s=l
goto j
}
a:return
g:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+16)
G= *(*int32)(unsafe.Add(a,_consts[74]))
H=Fn13699(m,F,G)
a=m.M
o=H
goto h
l:w=int64(*_u32(a,uint32(t)+24))
i=w
goto n
m: *_i64(a,uint32(b)+72)=0
O= *_i32(a,uint32(b)+64)
v= *_i32(a,uint32(O)+20)
if v!=0{goto o
}
p:d=f
q:R= *_i32(a,uint32(b)+64)
S= *_i32(a,uint32(R)+4)
T=m.T0[S].(func(*base.Module,int32)int32)(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto r
}
V= *(*int32)(unsafe.Add(a,_consts[2]))
if V!=0{goto s
}
g=9223372036854775807
if d==g{c=g
goto b
}
x= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=x+1
W= *_i32(a,uint32(b)+64)
X= *_i32(a,uint32(W)+16)
m.T0[X].(func(*base.Module,int32))(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=d+1
Z= *(*int32)(unsafe.Add(a,_consts[2]))
if Z==0{d=h
goto q
}
c=h
goto b
o:m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[2]))
if Q!=0{c=f
goto b
}
goto p
r:c=d
goto b
s:c=d
goto b
}
func Fn8476(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,d,w,X,x,Y,y,z,Z,A,B,C,D,aa,ab,c int32
var ac,ad,ae,b,l,af,E,n,F,e,f,G,ag,ah,H,o int32
var I,p,g,J,ai,aj,K,ak,L,al,N,O,h,am,P,q int32
var i,an,ao,r,ap,aq,Q,ar,as,at,au,s,t,R,S,T int32
var av,u,U,aw,j,ax int32
var V,ay,az,v,aA,k,aB,aC,aD int64
_,_=at,ay
W=m.G0
d=W-16
m.G0=d
w=1
X= *_i32(a,uint32(l0)+28)
if X!=w{goto m
}
z=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==8{goto n
}
A=1
B=z
C=9
D=18
o:Fn11503(m,C,A,0,D,B)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=d+16
return
n:ab= *_i32(a,uint32(l0)+16)
c=ab-88
ac= *_i32(a,uint32(z))
ad=Fn8471(m,d,c,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto p
}
b= *_i32(a,uint32(d)+8)
if b!=0{goto q
}
k= *_i64(a,uint32(d))
J=0
ai=int32(*_u8(a,uint32(c)+8))
if ai&4!=0{goto r
}
L= *_i32(a,uint32(c)+16)
al= *_i32(a,uint32(c)+12)
N= *_i32(a,uint32(L+(al|base.I32_wrap_i64(k))<<2))
if N== -1{q=J
goto c
}
O=N
s:h=O+L
aC= *_i64(a,uint32(h)+16)
if aC!=k{goto e
}
am= *_i32(a,uint32(h)+24)
if am!=0{goto e
}
i=h
f:if i==0{goto g
}
an= *_i32(a,uint32(i))
s=an
t:t=s+8
R= *_i32(a,uint32(s)+16)
if R&65280==0{j=t
goto h
}
if R&255==10{goto u
}
u=t
v:U= *_i32(a,uint32(u))
aw= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aw+1
j=u
h:aD= *_i64(a,uint32(j))
ax= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l1)+8)=ax
*_i64(a,uint32(l1))=aD
goto b
m:x=1
Fn11502(m,x,x)
a=m.M
Y=m.ExcPending
if Y==0{y=0
A=y
B=0
C=w
D=y
goto o
}
a:return
p: *_i32(a,uint32(l1)+8)=1
goto b
g:as= *(*int32)(unsafe.Add(a,_consts[75]))
at=Fn11991(m,as,0,9002047,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
i:ap=int32(*_u8(a,uint32(b)+4))
if ap&64!=0{goto j
}
aq= *_i32(a,uint32(b))
Q=aq-1
*_i32(a,uint32(b))=Q
if Q!=0{goto j
}
Fn11415(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j:if r!=0{s=r
goto t
}
goto g
w:ao= *_i32(a,uint32(g))
r=ao
goto i
q:V= *_i64(a,uint32(b)+8)
if V==0{goto x
}
v=V
y:l= *_i32(a,uint32(c)+16)
af= *_i32(a,uint32(c)+12)
E= *_i32(a,uint32(l+(af|base.I32_wrap_i64(v))<<2))
if E== -1{goto z
}
n=E+l
F= *_i32(a,uint32(n)+24)
if F==b{p=n
goto k
}
e=n
f=F
A:aA= *_i64(a,uint32(e)+16)
if aA!=v{goto d
}
if f==0{goto d
}
G= *_i32(a,uint32(f)+16)
ag= *_i32(a,uint32(b)+16)
if G!=ag{goto d
}
ah=Fn37983(m,f+20,b+20,G)
a=m.M
if ah==0{p=e
goto k
}
d:H= *_i32(a,uint32(e)+12)
if H== -1{goto B
}
o=H+l
I= *_i32(a,uint32(o)+24)
if I!=b{e=o
f=I
goto A
}
p=o
k:g=p
l:if g!=0{goto w
}
r=0
goto i
x:ay=Fn13772(m,b)
a=m.M
az= *_i64(a,uint32(b)+8)
v=az
goto y
z:g=0
goto l
B:g=0
goto l
c:i=q
goto f
r:aB=int64(*_u32(a,uint32(c)+20))
if uint64(k)<uint64(aB){goto C
}
D:i=0
goto f
C:aj= *_i32(a,uint32(c)+16)
K=aj+base.I32_wrap_i64(k)<<4
ak=int32(*_u8(a,uint32(K)+8))
if ak!=0{q=K
goto c
}
goto D
E:q=J
goto c
e:P= *_i32(a,uint32(h)+12)
if P!= -1{O=P
goto s
}
goto E
u:S= *_i32(a,uint32(t))
T=S+8
av=int32(*_u8(a,uint32(S)+17))
if av==0{j=T
goto h
}
u=T
goto v
}
func Fn8494(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,c,u,v,h,w,x,e,y,z,i int32
var A,j,B,C,d,k,D,f,E,F,g,G,H,l,I,n int32
var J,K,L,N,o,O,P int32
_=L
p=m.G0
q=m.G4
if p-q<65536{goto b
}
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(c)+20)
v= *_i32(a,uint32(u)+56)
h=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(h)+24)
e=Fn13257(m,x+1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13322(m,e,h,1836)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=i
j= *_i32(a,uint32(c-68))
if j!=0{goto d
}
e:O= *(*int32)(unsafe.Add(a,_consts[76]))
Fn8291(m,O,8965781,7,e,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
f:m.G0=b+48
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto f
}
a:return
d:B= *_i32(a,uint32(c-80))
C= *_i32(a,uint32(c-72))
d=C
k=j
g:D=int32(*_u8(a,uint32(d+8)))
if D!=0{goto h
}
i:o=k-1
if o!=0{d=d+(32-B<<2&16)
k=o
goto g
}
goto e
h:f= *_i32(a,uint32(d))
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=E
g= *_i32(a,uint32(f))
G= *_i32(a,uint32(g))
*_i32(a,uint32(g))=G+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=g
Fn11557(m,b+32,8813558,3,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=f+8
I=int32(*_u8(a,uint32(f)+17))
if I!=0{goto j
}
k:Fn11557(m,b+32,8865299,3,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn13301(m,i,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
j:n= *_i32(a,uint32(l))
J= *_i32(a,uint32(n))
*_i32(a,uint32(n))=J+1
goto k
}
func Fn8790(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,B,j,C,e,D,k,l,E,n,F,d,o int32
var G,p,q,r,H,s,f,I,J,K,L,t,g,u,N,v int32
var O,P,Q,R,w,x,y,z,A,S int32
h=0
c=m.G0
b=c+ -64
m.G0=b
i=1
B= *_i32(a,uint32(l0)+28)
if B!=i{goto g
}
e=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D!=6{goto h
}
n= *_i32(a,uint32(e))
if n!=0{d=n
goto c
}
F= *_i32(a,16)
q=0
r=F
i:if 256<=uint32(r){goto j
}
s=q+20
f=Fn14058(m,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f==0{goto k
}
J=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
L= *_i32(a,uint32(f)+16)
t= *_i32(a,uint32(L))
if t==0{goto b
}
g=4
u=t
l:N= *_i32(a,uint32(u))
*_i32(a,uint32(b)+60)=N
v=Fn14060(m,1,c+-4,c+-32,16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if v==0{goto m
}
Fn11571(m,l1,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:R= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(R+g))
if w!=0{g=g+4
u=w
goto l
}
b:m.G0=b- -64
return
e:Fn11503(m,z,A,0,x,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
g:j=1
Fn11502(m,j,j)
a=m.M
C=m.ExcPending
if C==0{x=0
y=h
z=i
A=h
goto e
}
a:return
f:x=16
y=e
z=9
A=p
goto e
c:o= *_i32(a,uint32(d)+16)
G=Fn37997(m,d+20)
a=m.M
if o==G{q=d
r=o
goto i
}
p=1
goto f
h:k=1
l=Fn11520(m,e,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l==0{p=k
goto f
}
d=l
goto c
j: *_i32(a,uint32(b))=255
Fn10898(m,0,2,8553896,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k: *_i32(a,uint32(l1)+8)=2
goto b
m: *_i32(a,uint32(b)+16)=s
Fn10898(m,0,2,8619183,c+-48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
goto d
}
func Fn8812(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,D,c,E,k,F,d,G,l,n,H,o,e,I,J,p int32
var f,K,q,r,L,N,j,s,t,O,g,h,u,v,w,x int32
var P,y,b,Q,R,S,z,T,U,A,V,B,W,X,C,Y int32
_=U
i=0
D=m.G0
c=D-16
m.G0=c
E= *_i32(a,uint32(l0)+28)
if E!=2{goto e
}
d=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G!=6{goto f
}
o= *_i32(a,uint32(d))
if o!=0{e=o
goto d
}
p=0
g:f=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K!=6{goto h
}
N= *_i32(a,uint32(f))
j=N
i:s= *_i32(a,uint32(j)+16)
t=j+20
O=Fn37997(m,t)
a=m.M
if s==O{goto j
}
g=f
h=2
b:u=g
v=16
w=h
x=9
k:Fn11503(m,x,w,0,v,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:m.G0=c+16
return
j:y=0
b=Fn9274(m,t,s,y,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+16)
if 64<=uint32(R){goto l
}
m: *_i32(a,uint32(l1)+8)=2
z=Fn11023(m,p+20,b+20,c+12,5)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<=z{goto n
}
o:W=int32(*_u8(a,uint32(b)+4))
if W&64!=0{goto c
}
X= *_i32(a,uint32(b))
C=X-1
*_i32(a,uint32(b))=C
if C!=0{goto c
}
Fn11415(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
e:k=2
Fn11502(m,k,k)
a=m.M
F=m.ExcPending
if F==0{u=i
v=i
w=i
x=1
goto k
}
a:return
d:I= *_i32(a,uint32(e)+16)
J=Fn37997(m,e+20)
a=m.M
if I==J{p=e
goto g
}
g=d
h=1
goto b
f:l=1
n=Fn11520(m,d,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n==0{g=d
h=l
goto b
}
e=n
goto d
h:q=2
r=Fn11520(m,f,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r!=0{j=r
goto i
}
g=f
h=q
goto b
l:S=0
*_u8(a,uint32(b)+83)=uint8(S)
goto m
n:U=Fn14042(m,z)
a=m.M
A= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=A
V= *_i32(a,uint32(A)+4)
if V&64!=0{goto p
}
B=262
q: *_i32(a,uint32(l1)+8)=B
goto o
p:B=6
goto q
}
func Fn9029(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,c,q,r,s,t,u,v int32
var w,x,d,y,z,A,B,C,D,E,F,e,G,H,I,J int32
var K,L,N,O,f,P,Q,R,S,T,U,V,W,g,X,Y int32
var Z,aa,ab int32
_,_,_,_,_=t,B,J,S,aa
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
n=Fn11102(m,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
f:v=Fn11102(m,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
h:D=Fn11102(m,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
j:L=Fn11102(m,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto k
}
b:U=Fn11102(m,4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[77]))
g=Fn11959(m,W,8794476)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Y+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=g
Z= *_i32(a,uint32(l1))
aa=Fn13301(m,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:m.G0=b+16
return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[77]))
c=Fn11959(m,p,8794479)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=r+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=c
s= *_i32(a,uint32(l1))
t=Fn13301(m,s,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto f
g:x= *(*int32)(unsafe.Add(a,_consts[77]))
d=Fn11959(m,x,8794366)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=z+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=d
A= *_i32(a,uint32(l1))
B=Fn13301(m,A,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto h
i:F= *(*int32)(unsafe.Add(a,_consts[77]))
e=Fn11959(m,F,8885858)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(e))
*_i32(a,uint32(e))=H+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=e
I= *_i32(a,uint32(l1))
J=Fn13301(m,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto j
k:O= *(*int32)(unsafe.Add(a,_consts[77]))
f=Fn11959(m,O,8533843)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Q+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=f
R= *_i32(a,uint32(l1))
S=Fn13301(m,R,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
goto b
}
func Fn9212(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,F,e,G,H,i,I,j,s,t,J,b,u,f,v,K int32
var L,w,g,x,y,N,h,O,P,z,Q,R,S,k,A,l int32
var T,B,U,V,W,X,c,Y,d,n,Z,o,aa,C,ab,p int32
var q,D,ac int32
var ad,E int64
r=0
F=m.G0
e=F-16
m.G0=e
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+24)
i=Fn13257(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
j= *_i32(a,uint32(l0))
s= *_i32(a,uint32(j)+20)
if s!=0{goto d
}
e:Fn13803(m,l0)
a=m.M
ac=m.ExcPending
if ac==0{*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=i
m.G0=e+16
return
}
b:return
d:t=l1+4
J= *_i32(a,uint32(j)+16)
b=J
u=s
f=r
v=r
f:K=int32(*_u8(a,uint32(j)+8))
if K&4!=0{goto g
}
L= *_i32(a,uint32(b)+24)
ad= *_i64(a,uint32(b)+16)
w=f
E=ad
g=L
x=b+32
h:y=int32(*_u8(a,uint32(b)+8))
if y==0{goto a
}
if y==10{goto i
}
h=b
j:O= *(*int32)(unsafe.Add(a,_consts[3]))
P= *(*int32)(unsafe.Add(a,_consts[4]))
z=Fn13506(m,h,8783558,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if z==0{goto a
}
R=Fn11115(m,z,536870915,e+12,1)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=0{goto a
}
k= *_i32(a,uint32(e)+12)
if k== -1{goto a
}
if 1023<k{goto a
}
A= *_i32(a,uint32(l1))
if A==0{goto a
}
l=t
k:T= *_i32(a,uint32(l))
if k!=T{goto l
}
if g==0{goto m
}
W=Fn13286(m,i,g,h)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c=W
n:Y=int32(*_u8(a,uint32(c)+9))
if Y==0{goto a
}
d= *_i32(a,uint32(c))
n= *_i32(a,uint32(d))
Z=int32(*_u8(a,uint32(c)+8))
if Z!=10{goto o
}
if n!=1{goto p
}
o= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(d)+12)
C= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+8)=C
*_i32(a,uint32(c)+4)=aa
*_i32(a,uint32(c))=o
if C&65280==0{goto a
}
ab= *_i32(a,uint32(o))
p=ab
q=o
c: *_i32(a,uint32(q))=p+1
a:D=u-1
if D!=0{b=x
u=D
f=w
v=g
goto f
}
goto e
g:w=f+1
E=base.I64_extend_i32_u(f)
g=v
x=b+16
goto h
i:N= *_i32(a,uint32(b))
h=N+8
goto j
l:B=l+4
if uint32(B)<uint32(t+A<<2){l=B
goto k
}
goto a
m:U=Fn13303(m,i,E,h)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
c=U
goto n
o:p=n
q=d
goto c
p:p=n
q=d
goto c
}
func Fn9406(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,F,r,G,s,i,H,I,t,u,J,v,w,x,y,K int32
var e,z,c,L,j,A,k,b,d,l,n,N,f,g,B,C int32
var O,h,o,D,E,p,P int32
q=1
F= *_i32(a,uint32(l0)+28)
if F!=q{goto e
}
i=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto f
}
t=1
u=Fn11520(m,i,t)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if u!=0{e=u
goto c
}
v=t
w=9
x=i
y=4
g:Fn11503(m,w,v,0,y,x)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
return
c:z= *_i32(a,uint32(e)+16)
c=Fn11462(m,(z+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(c)+16)=z
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
j=c+20
A= *_i32(a,uint32(e)+16)
if A!=0{goto h
}
p=j
i:P=0
*_u8(a,uint32(p))=uint8(P)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i32(a,uint32(c)+16)=p-j
return
e:r=1
Fn11502(m,r,r)
a=m.M
G=m.ExcPending
if G==0{s=0
v=s
w=q
x=0
y=s
goto g
}
b:return
f:I= *_i32(a,uint32(i))
e=I
goto c
h:k=A
b=e+20
d=j
j:l=k-1
n=int32(*_u8(a,uint32(b)))
if n==43{goto k
}
if uint32(l)<2{goto a
}
if n!=37{goto a
}
f=int32(*_u8(a,uint32(b)+1))
if base.B2i32(uint32(f-48)<10)|base.B2i32(uint32(f|32-97)<6)==0{goto a
}
g=int32(*_u8(a,uint32(b)+2))
if base.B2i32(uint32(g-48)<10)|base.B2i32(uint32(g|32-97)<6)==0{goto a
}
B=6
C=9
O=int32(uint32(g)>>(uint(B)%32))*C+(g&15|(int32(uint32(f)>>(uint(B)%32))*C+f)<<4)
*_u8(a,uint32(d))=uint8(O)
h=k-3
o=b+2
d:D=1
E=d+D
if h!=0{k=h
b=o+D
d=E
goto j
}
p=E
goto i
k:N=32
*_u8(a,uint32(d))=uint8(N)
h=l
o=b
goto d
a: *_u8(a,uint32(d))=uint8(n)
h=l
o=b
goto d
}
func Fn9526(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,r,E,o,F,G,s,t,H,u,h,v,I,w,x int32
var J,K,c,d,p,q,y,z,A,L,B,C,e,f,g,N int32
var O,P,D,Q,R,S,T,U,V,W,i,j,k,l,X int32
_=O
b=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto g
}
o=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto h
}
s=1
t=Fn11520(m,o,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t!=0{u=t
goto e
}
i=9
j=4
k=o
l=s
c:Fn11503(m,i,l,0,j,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
g:r=1
Fn11502(m,r,3)
a=m.M
E=m.ExcPending
if E==0{i=r
j=0
k=b
l=b
goto c
}
a:return
e:if n==1{e=0
f=b
g=b
goto b
}
h=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v!=6{goto i
}
K= *_i32(a,uint32(h))
c=b
d=K
d:p=0
if n!=3{e=p
f=c
g=d
goto b
}
q=l0+80
y=int32(*_u8(a,uint32(l0)+88))
if y!=6{goto j
}
B= *_i32(a,uint32(q))
if B==0{e=p
f=c
g=d
goto b
}
C=B
k:e=C+20
f=c
g=d
b:N= *(*int32)(unsafe.Add(a,_consts[78]))
O=Fn11547(m,l1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
D= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(D-4))
R= *_i32(a,uint32(Q))
S=Fn9527(m,R,g,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto l
}
f:Fn13803(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
m:return
h:G= *_i32(a,uint32(o))
u=G
goto e
i:switch v-1{case 0:c=b
d=b
goto d
default:case 6:goto n
}
w=2
x=Fn11520(m,h,w)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if x!=0{c=b
d=x
goto d
}
i=9
j=27
k=h
l=w
goto c
n:I= *_i32(a,uint32(h))
c=I
d=b
goto d
j:if y==1{e=p
f=c
g=d
goto b
}
z=3
A=Fn11520(m,q,z)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if A!=0{C=A
goto k
}
i=9
j=5
k=q
l=z
goto c
l:U=Fn9528(m,D-16,u,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto m
}
goto f
goto f
}
func Fn9928(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,b,ac,c,g,o,p,ad,ae,E,j,af,F,G,q,r int32
var ag,ah,ai,aj,ak,al,d,am,s,t,H,an,ao,I,k,ap int32
var J,K,u,v,aq,ar,L,as,at,e,h,w,x,au,av,N int32
var l,aw,O,P,y,z,ax,ay,az,aA,aB,aC,Q,aD,aE,R int32
var S,T,U,V,aF,aG,aH,aI,W,aJ,aK,f,i,A,B,aL int32
var aM,X,n,aN,Y,Z,C,D,aO,aP,aQ,aR,aS,aT,aa int32
var aU,aV int64
ab=m.G0
b=ab-224
m.G0=b
ac= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(b)+96)=ac
aU= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(b)+88)=aU
aV= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(b)+80)=aV
if l1!=0{goto k
}
f=b+80
i=Fn37997(m,l2)
a=m.M
A= *_i32(a,uint32(f)+4)
if A==0{goto c
}
B= *_i32(a,uint32(f))
if B==0{goto c
}
if uint32(A-1)<uint32(i+B){goto c
}
aL= *_i32(a,uint32(f)+8)
C=aL
D=B
g:if i!=0{goto l
}
m:aO= *_i32(a,uint32(f)+8)
aP= *_i32(a,uint32(f))
aQ=0
*_u8(a,uint32(aO+aP+i))=uint8(aQ)
aR= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aR+i
aS= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b))=aS
Fn9927(m,l0,1,9250337,9478205,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aa= *_i32(a,uint32(b+80)+8)
if aa!=0{goto n
}
b:m.G0=b+224
return
k:c=b+80
g=Fn37997(m,l1)
a=m.M
o= *_i32(a,uint32(c)+4)
if o==0{goto d
}
p= *_i32(a,uint32(c))
if p==0{goto d
}
if uint32(o-1)<uint32(g+p){goto d
}
ad= *_i32(a,uint32(c)+8)
q=ad
r=p
h:if g!=0{goto o
}
p:ag= *_i32(a,uint32(c)+8)
ah= *_i32(a,uint32(c))
ai=0
*_u8(a,uint32(ag+ah+g))=uint8(ai)
aj= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aj+g
ak=Fn37997(m,l1)
a=m.M
al=int32(*_u8(a,uint32(ak+l1-1)))
if al!=47{goto q
}
r:e=b+80
h=Fn37997(m,l2)
a=m.M
w= *_i32(a,uint32(e)+4)
if w==0{goto e
}
x= *_i32(a,uint32(e))
if x==0{goto e
}
if uint32(w-1)<uint32(h+x){goto e
}
au= *_i32(a,uint32(e)+8)
y=au
z=x
i:if h!=0{goto s
}
t:ax= *_i32(a,uint32(e)+8)
ay= *_i32(a,uint32(e))
az=0
*_u8(a,uint32(ax+ay+h))=uint8(az)
aA= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aA+h
aB= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+64)=aB
Fn9927(m,l0,1,9250337,9478205,b- -64)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Q= *_i32(a,uint32(b+80)+8)
if Q!=0{goto u
}
v:aD=Fn14104(m,l1,b+80)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto w
}
W= *_i32(a,uint32(b)+104)
if W&61440!=16384{goto x
}
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+36)=W&511
Fn9927(m,l0,3,9253576,9457310,b+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
d:ae= *_i32(a,uint32(c)+8)
E=g+1024
j=Fn38025(m,ae,o+E)
a=m.M
*_i32(a,uint32(c)+8)=j
af= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=af+E
F= *_i32(a,uint32(c))
if F!=0{q=j
r=F
goto h
}
G=0
*_u8(a,uint32(j))=uint8(G)
q=j
r=G
goto h
o:base.MemoryCopy(m,q+r,l1,g)
goto p
q:d=b+80
am=47
s= *_i32(a,uint32(d)+4)
if s==0{goto f
}
t= *_i32(a,uint32(d))
if t==0{goto f
}
H=1
if uint32(s-H)<uint32(t+H){goto f
}
an= *_i32(a,uint32(d)+8)
u=an
v=t
j: *_u8(a,uint32(u+v))=uint8(am)
aq= *_i32(a,uint32(d)+8)
ar= *_i32(a,uint32(d))
L=1
as=0
*_u8(a,uint32(aq+ar+L))=uint8(as)
at= *_i32(a,uint32(d))
*_i32(a,uint32(d))=at+L
goto r
f:ao= *_i32(a,uint32(d)+8)
I=1025
k=Fn38025(m,ao,s+I)
a=m.M
*_i32(a,uint32(d)+8)=k
ap= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=ap+I
J= *_i32(a,uint32(d))
if J!=0{u=k
v=J
goto j
}
K=0
*_u8(a,uint32(k))=uint8(K)
u=k
v=K
goto j
e:av= *_i32(a,uint32(e)+8)
N=h+1024
l=Fn38025(m,av,w+N)
a=m.M
*_i32(a,uint32(e)+8)=l
aw= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aw+N
O= *_i32(a,uint32(e))
if O!=0{y=l
z=O
goto i
}
P=0
*_u8(a,uint32(l))=uint8(P)
y=l
z=P
goto i
s:base.MemoryCopy(m,y+z,l2,h)
goto t
a:return
u:Fn38023(m,Q)
a=m.M
goto v
w:R= *(*int32)(unsafe.Add(a,_consts[50]))
S= *(*int32)(unsafe.Add(a,_consts[53]))
if S==0{goto y
}
U=S
z:if uint32(R)<=76{goto A
}
V=0
B:aF=int32(*_u16(a,uint32(V<<1)+uint32(_consts[54])))
aG= *_i32(a,uint32(U)+20)
aH=Fn37851(m,aF+26781896,aG)
a=m.M
*_i32(a,uint32(b)+20)=aH
*_i32(a,uint32(b)+16)=l1
Fn9927(m,l0,3,9197586,8623275,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
y:T=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=T
U=T
goto z
A:V=R
goto B
x: *_i32(a,uint32(b)+48)=l1
Fn9927(m,l0,3,9229325,9441110,b+48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
c:aM= *_i32(a,uint32(f)+8)
X=i+1024
n=Fn38025(m,aM,A+X)
a=m.M
*_i32(a,uint32(f)+8)=n
aN= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aN+X
Y= *_i32(a,uint32(f))
if Y!=0{C=n
D=Y
goto g
}
Z=0
*_u8(a,uint32(n))=uint8(Z)
C=n
D=Z
goto g
l:base.MemoryCopy(m,C+D,l2,i)
goto m
n:Fn38023(m,aa)
a=m.M
goto b
}
func Fn9933(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,G,H,I,l,n,J,b,K,o,p,L,q,c,N,O int32
var r,s,d,P,t,u,Q,v,e,R,S,f,w,x,g,T int32
var U,V,W,y,X,Y,Z,aa,ab,z,A,B,h,i,j,C int32
var D,E,F,ac,ad int32
k=0
G=m.G0
H=m.G4
if G-H<65536{goto g
}
I=m.G0
m.G0=I-32
l= *_i32(a,uint32(l0)+28)
if uint32(l-3)<=4294967293{goto h
}
b=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K!=6{goto i
}
q= *_i32(a,uint32(b))
if q!=0{c=q
goto c
}
r=0
j:s=0
if l==1{f=s
goto b
}
d=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P!=6{goto k
}
v= *_i32(a,uint32(d))
if v==0{f=s
goto b
}
e=v
l:R= *_i32(a,uint32(e)+16)
S=Fn37997(m,e+20)
a=m.M
if R==S{f=e
goto b
}
h=2
i=d
j=9
d:C=j
D=h
E=i
F=16
m:Fn11503(m,C,D,0,F,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n:ad=m.G0
m.G0=ad+32
return
g:base.Wasm_trap_unreachable()
for{}
h:n=1
Fn11502(m,n,2)
a=m.M
J=m.ExcPending
if J==0{C=n
D=k
E=k
F=0
goto m
}
a:return
e:h=A
i=B
j=9
goto d
c:N= *_i32(a,uint32(c)+16)
O=Fn37997(m,c+20)
a=m.M
if N==O{r=c
goto j
}
h=1
i=b
j=9
goto d
i:o=1
p=Fn11520(m,b,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if p!=0{c=p
goto c
}
A=o
B=b
goto e
b:w=20
x=r+w
if f!=0{goto o
}
g=8835653
p:T=Fn10000(m,x,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto q
}
y=0
r:if y!=0{goto s
}
z=2
t: *_i32(a,uint32(l1)+8)=z
goto n
k:t=2
u=Fn11520(m,d,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u==0{A=t
B=d
goto e
}
e=u
goto l
o:g=f+w
goto p
q:V=Fn10001(m,x,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y=V
goto r
s:X=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if X!=1{goto f
}
Y=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if Y&1==0{goto f
}
Z= *(*int32)(unsafe.Add(a,_consts[84]))
aa= *_i32(a,uint32(Z)+24)
m.T0[aa].(func(*base.Module,int32))(m,28082012)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:z=3
goto t
}
func Fn10025(m*base.Module,l0 int32)int32{a:=m.M
var B,ae,d,b,l,af,C,n,o,p,D,E,F,q,G,r int32
var ag,H,ah,I,ai,i,e,s,J,t,aj,K,L,N,ak,al int32
var am,an,ao,ap,u,j,O,v,aq,P,w,h,Q,ar,as,at int32
var R,au,av,aw,S,x,c,ax,ay,az,T,U,f,V,W,y int32
var aA,X,aB,Y,Z,g,aa,ab,z,aC,ac,aD,aE,aF,aG,A int32
var k,aH,aI,ad int32
_=aF
B=0
ae=m.G0
d=ae-16
m.G0=d
*_i32(a,uint32(d)+12)=B
b= *(*int32)(unsafe.Add(a,_consts[85]))
if b==B{goto b
}
if l0!=b{goto g
}
h:ag= *(*int32)(unsafe.Add(a,_consts[86]))
ad=ag
i:m.G0=d+16
return ad
b:i= *(*int32)(unsafe.Add(a,_consts[87]))
e=l0+20
s= *_i32(a,uint32(l0)+16)
if e!=0{goto j
}
an= *_i32(a,uint32(i))
ao= *_i32(a,uint32(i)+12)
ap=base.I32_rem_u_s(int32(-1237862857),ao)
u=0
j=0
O=an+ap<<2
k:v=0
aq= *_i32(a,uint32(O))
P= *_i32(a,uint32(aq))
if P==v{x=v
goto c
}
w=P
l:h= *_i32(a,uint32(w))
Q= *_i32(a,uint32(h)+12)
if e==0{goto m
}
if Q==1{goto a
}
as= *_i32(a,uint32(h)+8)
if u!=as{goto a
}
at=int32(*_u8(a,uint32(j)))
R= *_i32(a,uint32(h)+4)
au=int32(*_u8(a,uint32(R)))
if at!=au{goto a
}
av=Fn37983(m,j,R,u)
a=m.M
if av!=0{goto a
}
n:aw= *_i32(a,uint32(h))
*_i32(a,uint32(d+12))=aw
x=1
c:if x==0{goto o
}
p:A= *_i32(a,uint32(d)+12)
k= *_i32(a,uint32(A))
aH=int32(*_u8(a,uint32(k)+4))
if aH&64==0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[86]))=A
*(*int32)(unsafe.Add(a,_consts[85]))=k
ad=A
goto i
d:H= *_i32(a,uint32(b)+4)
if H&64!=0{goto b
}
ah= *_i32(a,uint32(b))
I=ah-1
*_i32(a,uint32(b))=I
if I!=0{goto b
}
if H&128!=0{goto s
}
Fn11415(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto e
}
goto b
g:l= *_i32(a,uint32(b)+16)
af= *_i32(a,uint32(l0)+16)
if l!=af{goto d
}
C=20
n=0
if l==n{r=n
goto f
}
o=b+C
p=l0+C
D=l
t:E=int32(*_u8(a,uint32(o)))
F=int32(*_u8(a,uint32(p)))
if E==F{goto u
}
r=E-F
f:if r!=0{goto d
}
goto h
u:q=1
G=D-q
if G!=0{o=o+q
p=p+q
D=G
goto t
}
r=n
goto f
s:Fn38023(m,b)
a=m.M
goto b
e:return 0
j:if s==0{goto v
}
J=5381
t=e
w:aj=int32(*_i8(a,uint32(t)))
K=aj^J*33
L=t+1
if uint32(L)<uint32(e+s){J=K
t=L
goto w
}
N=K
x:ak= *_i32(a,uint32(i))
al= *_i32(a,uint32(i)+12)
am=base.I32_rem_u_s(N,al)
u=s
j=e
O=ak+am<<2
goto k
v:N=5381
goto x
y:x=v
goto c
a:S= *_i32(a,uint32(w)+8)
if S!=0{w=S
goto l
}
goto y
m:if Q==0{goto a
}
ar= *_i32(a,uint32(h)+4)
if ar==j{goto n
}
goto a
o:c=Fn38022(m,24)
a=m.M
ax=int32(*_u8(a,uint32(l0)+4))
if ax&64==0{goto z
}
A: *_i32(a,uint32(c))=l0
az=Fn38024(m,1,12)
a=m.M
*_i32(a,uint32(c)+4)=az
T=128
U=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+16)=U
*_i32(a,uint32(f)+8)=U
*_i32(a,uint32(f)+4)=7687
*_i32(a,uint32(f)+12)=T
V=Fn38022(m,512)
a=m.M
*_i32(a,uint32(f))=V
W=T
y=V
B:aA=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(y))=aA
X=W-1
if X!=0{W=X
y=y+4
goto B
}
*_i32(a,uint32(c)+8)=f
aB=Fn38024(m,1,12)
a=m.M
*_i32(a,uint32(c)+12)=aB
Y=128
Z=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+16)=Z
*_i32(a,uint32(g)+8)=Z
*_i32(a,uint32(g)+4)=7688
*_i32(a,uint32(g)+12)=Y
aa=Fn38022(m,512)
a=m.M
*_i32(a,uint32(g))=aa
ab=Y
z=aa
C:aC=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(z))=aC
ac=ab-1
if ac!=0{ab=ac
z=z+4
goto C
}
*_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(d)+12)=c
aD= *(*int32)(unsafe.Add(a,_consts[87]))
aE= *_i32(a,uint32(l0)+16)
aF=Fn9887(m,aD,e,aE,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto e
}
goto p
z:ay= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ay+1
goto A
q:aI= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aI+1
goto r
}
func Fn10416(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,A,c,B,C,D,E,n,F,G,o,H,I,J,h,K int32
var L,i,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,e,ac,b,ad,p,j,ae,f,q,r,s,af,ag,k,t int32
var u,v,w,x,y,z,g int32
var ah,ai,d int64
_,_=I,Y
l=0
A=m.G0
c=A-32
m.G0=c
B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=B
D=Fn10417(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto c
}
h:n= *_i32(a,uint32(l0)+248)
switch n-1{case 0:goto i
case 1:e=l
goto f
default:h=n
}
j:if h!=3{goto k
}
O=Fn13254(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+320)=775
*_i32(a,uint32(l0)+312)=O
Fn10418(m,l0,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,l0+312)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn10417(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto g
}
U= *_i32(a,uint32(l0)+248)
if U==4{goto g
}
Fn13803(m,c+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+24)=0
c:e=1
f:ac= *_i32(a,uint32(l0)+304)
if ac!=0{goto l
}
m:if e!=0{goto n
}
o:m.G0=c+32
return
a:return
i:F=Fn10417(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto c
}
o= *_i32(a,uint32(l0)+248)
if o!=2{h=o
goto j
}
*_i32(a,uint32(c)+24)=1
H= *_i32(a,uint32(l2))
I=Fn13301(m,H,c+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
ah= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=ah+1
e=l
goto f
k:K= *_i32(a,uint32(l0)+116)
L= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(c))=h
i=1
*_i32(a,uint32(c)+8)=L+i
*_i32(a,uint32(c)+4)=K+i
Fn10898(m,0,2,9531112,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=i
goto f
g:W=int32(*_u8(a,uint32(c)+24))
if W==0{goto c
}
X= *_i32(a,uint32(l2))
Y=Fn13301(m,X,c+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
ai= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=ai+1
aa=Fn10417(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
goto c
l:b=l0+248
ad= *_i32(a,uint32(b))
switch ad-3{case 0:goto p
default:case 2:goto q
case 3:goto r
case 4:goto s
case 6:goto t
}
b:d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
goto m
d:Fn38023(m,g)
a=m.M
goto b
e:z= *_i32(a,uint32(b)+8)
if z==0{goto b
}
g=z
goto d
t:y= *_i32(a,uint32(b)+4)
if y==0{goto e
}
Fn38023(m,y)
a=m.M
goto e
s:x= *_i32(a,uint32(b)+4)
if x==0{goto e
}
Fn38023(m,x)
a=m.M
goto e
r:u= *_i32(a,uint32(b)+4)
if u!=0{goto u
}
v:v= *_i32(a,uint32(b)+8)
if v!=0{goto w
}
x:w= *_i32(a,uint32(b)+12)
if w!=0{g=w
goto d
}
goto b
q:t= *_i32(a,uint32(b)+4)
if t!=0{g=t
goto d
}
goto b
p:p= *_i32(a,uint32(b)+4)
if p!=0{goto y
}
z:j= *_i32(a,uint32(b)+8)
ae= *_i32(a,uint32(b)+12)
if j!=ae{goto A
}
k=j
B:if k!=0{g=k
goto d
}
goto b
y:Fn38023(m,p)
a=m.M
goto z
A:f=j
C:q= *_i32(a,uint32(f))
if q!=0{goto D
}
E:r= *_i32(a,uint32(f+4))
if r!=0{goto F
}
G:s=f+8
af= *_i32(a,uint32(b)+12)
if s!=af{f=s
goto C
}
ag= *_i32(a,uint32(b)+8)
k=ag
goto B
D:Fn38023(m,q)
a=m.M
goto E
F:Fn38023(m,r)
a=m.M
goto G
u:Fn38023(m,u)
a=m.M
goto v
w:Fn38023(m,v)
a=m.M
goto x
n: *_i32(a,uint32(l2)+8)=0
goto o
}
func Fn10572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,t,c,b,u,v,w,e,g,x,y,z,A,h,B int32
var C,D,E,i,F,G,H,I,J,K,L,j,N,O,P,d int32
var Q,k,R,S,T,U,V,W,X,l,Y,Z,aa,ab,n,ac int32
var o,p,q,ad,f int32
_,_=D,W
r=l3
s=m.G0
t=m.G4
if s-t<65536{goto f
}
c=m.G0
b=c+ -64
m.G0=b
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(u)+12)
m.T0[v].(func(*base.Module,int32))(m,c+-52)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_u8(a,uint32(b)+52)=uint8(r)
*_i32(a,uint32(b)+48)= -1073741824
*_i32(a,uint32(b)+44)=l1
e=0
if l1&2048==e{d=e
goto b
}
if l2&2048==0{goto c
}
if l1&1073741824!=0{goto g
}
g=int32(uint32(l1)>>5)&2
h: *_i32(a,uint32(b)+8)=g
x= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(x)+4)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,l0,c+-52)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto c
}
h= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(h))
C= *_i32(a,uint32(B)+96)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,h,21,c+-56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(i))
G= *_i32(a,uint32(F)+104)
H=m.T0[G].(func(*base.Module,int32)int32)(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=1{d=e
goto b
}
J= *_i32(a,uint32(l0)+704)
K= *_i32(a,uint32(J)+4)
m.T0[K].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j= *_i32(a,uint32(l0)+136)
N= *_i32(a,uint32(j)+556)
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32,int32,int32,int32))(m,j,2002,9431854,9256395)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=1
b:Q= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(Q)+8)
if k!=0{p=k
q=d
goto d
}
f=d
e:m.G0=b- -64
return f
f:base.Wasm_trap_unreachable()
for{}
a:return 0
d:m.T0[p].(func(*base.Module,int32))(m,c+-52)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=q
goto e
c:R= *_i32(a,uint32(l0)+704)
S= *_i32(a,uint32(R)+4)
m.T0[S].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+864)
V= *_i32(a,uint32(U)+180)
W=m.T0[V].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l= *_i32(a,uint32(l0)+136)
Y= *(*int32)(unsafe.Add(a,_consts[88]))
Z= *_i32(a,uint32(l)+556)
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32,int32,int32,int32))(m,l,2006,9431854,Y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=1
ac= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(ac)+8)
if o==0{f=n
goto e
}
p=o
q=n
goto d
g:g=1
goto h
}
func Fn10625(m*base.Module,l0 int32)int32{a:=m.M
var e,l,n,o,c,p,q,r,s,d,t,u,f,v,w,b int32
var g,h,i,x,y,z,A,B,C,D,E,F,G,H,j,I int32
var J,K,L,N,O,P,Q,R,S,T,U,k,V int32
var W,X,Y int64
e=0
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+80)
r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=l0+700
t= *_i32(a,uint32(l0)+704)
u= *_i32(a,uint32(t))
f=m.T0[u].(func(*base.Module,int32)int32)(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto b
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
b= *(*int32)(unsafe.Add(a,_consts[90]))
g=0
h=w&base.B2i32(b!=g)
if h==g{goto c
}
i= *_i32(a,uint32(b))
if i!=55{goto f
}
y=int32(*_u8(a,uint32(l0)+868))
if y!=1{goto c
}
g:X= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+456)=X-1
c:switch f-1{case 0:goto h
case 1,2,3,4:goto i
case 5:goto d
default:}
j:k=e
k:V=m.G0
m.G0=V+32
return k
e:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Q= *_i32(a,uint32(l0)+788)
R= *_i32(a,uint32(l0)+136)
S= *_i32(a,uint32(c))
T= *_i32(a,uint32(S)+68)
m.T0[T].(func(*base.Module,int32,int32,int32))(m,c,Q,R)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto j
b:N= *_i32(a,uint32(l0)+704)
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32,int32))(m,d,6)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
f:W= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+448)=W-1
if i==56{goto c
}
x=int32(*_u8(a,uint32(l0)+868))
if x&1!=0{goto g
}
goto c
i:if h==0{goto b
}
L= *_i32(a,uint32(b))
if L==60{goto b
}
Y= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+488)=Y+1
goto b
h:if r==0{goto l
}
z= *_i32(a,uint32(l0)+860)
A= *_i32(a,uint32(z)+28)
B=m.T0[A].(func(*base.Module,int32)int32)(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+788)
E= *_i32(a,uint32(l0)+136)
F= *_i32(a,uint32(c))
G= *_i32(a,uint32(F)+68)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,c,D,E)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=B
m:I= *_i32(a,uint32(l0)+704)
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32,int32))(m,d,6)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=j
goto k
l:j=e
goto m
}
func Fn10737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,v,w,x,d,b,j,y,k,z,A,B,f,l,C,D int32
var E,F,G,n,H,I,J,o,p,K,g,L,q,N,r,O int32
var e,P,s,t,Q,u,R,S,T,c,h,U int32
var V int64
i=l3
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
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
y= *_i32(a,uint32(b)+24)
if y==0{goto e
}
f= *_i32(a,uint32(b)+88)
l= *_i32(a,uint32(f)+556)
C= *_i32(a,uint32(b)+36)
if uint32(C)<=uint32(l1){goto f
}
F= *_i32(a,uint32(l))
m.T0[F].(func(*base.Module,int32))(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n= *_i32(a,uint32(j)+136)
H= *_i32(a,uint32(n)+556)
I= *_i32(a,uint32(H))
m.T0[I].(func(*base.Module,int32))(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o= *_i32(a,uint32(b)+36)
if o!=0{goto g
}
h:c=0
b:h=c
c:U=m.G0
m.G0=U+32
return h
d:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(b)+88)
z= *_i32(a,uint32(k)+556)
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32,int32,int32,int32))(m,k,2030,9431854,9052991)
a=m.M
B=m.ExcPending
if B==0{h=1
goto c
}
a:return 0
f:D= *_i32(a,uint32(l)+4)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,f,2034,9431854,8679360)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=1
goto c
g:p= *_i32(a,uint32(b)+44)
if p==0{goto i
}
q=p
j:N=int32(*_u8(a,uint32(l2)+9))
if N!=0{goto k
}
l:e=l1*24
Fn13803(m,q+e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s= *_i32(a,uint32(b)+44)
if i==251{goto m
}
n:V= *_i64(a,uint32(l2))
u=s+e
R= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(u)+8)=R
*_i64(a,uint32(u))=V
S=1
*_u8(a,uint32(b)+40)=uint8(S)
T= *_i32(a,uint32(b)+44)
*_u8(a,uint32(T+e)+16)=uint8(i)
goto h
i:K= *(*int32)(unsafe.Add(a,_consts[91]))
g=m.T0[K].(func(*base.Module,int32,int32)int32)(m,o,24)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+44)=g
if g==0{c=d
goto b
}
q=g
goto j
k:r= *_i32(a,uint32(l2))
O= *_i32(a,uint32(r))
*_i32(a,uint32(r))=O+1
goto l
m:t=s+e
Q= *_i32(a,uint32(t)+20)
*_i32(a,uint32(t)+20)=Q& -2
goto n
}
func Fn10886(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,d,h,e,i,j,b,s,L,N,t,f,g,k int32
var u,l,v,w,x,y,z,A,B,C,D,E,n,F,o,G int32
var H,I,J,O,K,c int32
p=0
if l0==p{goto c
}
q= -4
r=q-l0
d=p
h=l0+3
e=l0+4
i=q
j=r
d:b=l0+d
s=int32(*_u8(a,uint32(b)))
if s!=58{goto e
}
L=int32(*_u8(a,uint32(b+1)))
if L!=47{goto a
}
N=int32(*_u8(a,uint32(b+2)))
if N!=47{goto a
}
t=b+3
f=h
g=0
f:k=b+g
u=int32(*_u8(a,uint32(k+3)))
if u==0{goto b
}
if u==64{goto g
}
K=1
f=f+K
g=g+K
goto f
c:return 9844351
a:c=1
d=d+c
h=h+c
e=e+c
i=i-c
j=j-c
goto d
b:return l0
e:if s==0{goto b
}
goto a
g:if 4<=uint32(g+3){goto h
}
D=64
E=t
i:n=k+4
F=D
o=E
j: *_u8(a,uint32(o))=uint8(F)
G=1
H=o+G
I=int32(*_u8(a,uint32(n)))
if I!=0{n=n+G
F=I
o=H
goto j
}
J=H
k:O=0
*_u8(a,uint32(J))=uint8(O)
goto b
h:if uint32(f)<uint32(e){goto l
}
l=f
m:v=l+r-d
if 2<=uint32(v){goto n
}
w=v
o:x=w+1
if x!=0{goto p
}
q:y=2
z=l+j
if uint32(y)<=uint32(z){goto r
}
A=z
s:B=l0+A-i
C=int32(*_u8(a,uint32(k+3)))
if C==0{J=B
goto k
}
D=C
E=B
goto i
l:l=e
goto m
n:w=2
goto o
p:base.MemoryFill(m,t,int32(46),x)
goto q
r:A=y
goto s
}
func Fn10985(m*base.Module)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,_consts[92]))
if a!=0{b=a+20
}else{b=0
}
return b
}
func Fn11070(m*base.Module){a:=m.M
var l,n,o,d,p,q,r,s,e,c,t,u,v,f,w,g int32
var x,h,y,i,z,b,A,B,j,C,k,D,E int32
var F int64
_,_=u,D
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
d=o-16384
m.G0=d
Fn13518(m,28087216)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[93]))
if q!=0{goto f
}
g:r= *(*int32)(unsafe.Add(a,_consts[94]))
if r==0{goto b
}
s=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if s&1!=0{goto b
}
h:e= *(*int32)(unsafe.Add(a,_consts[96]))
if e==0{goto b
}
c=m.T0[e].(func(*base.Module,int32,int32)int32)(m,d,16384)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=0{goto i
}
j:v=1
*(*uint8)(unsafe.Add(a,_consts[95]))=uint8(v)
b:f= *(*int32)(unsafe.Add(a,_consts[97]))
if f!=0{goto k
}
l:g= *(*int32)(unsafe.Add(a,_consts[98]))
if g!=0{goto m
}
n:h= *(*int32)(unsafe.Add(a,_consts[99]))
if h!=0{goto o
}
p:i= *(*int32)(unsafe.Add(a,_consts[100]))
if i!=0{goto q
}
r:b= *(*int32)(unsafe.Add(a,_consts[101]))
if b!=0{goto s
}
t:k= *(*int32)(unsafe.Add(a,_consts[102]))
if k!=0{goto u
}
c:m.G0=d+16384
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f: *(*int32)(unsafe.Add(a,_consts[93]))=0
goto g
v:if c==16384{goto h
}
goto b
i:u=28087264
F= *(*int64)(unsafe.Add(a,_consts[103]))
*(*int64)(unsafe.Add(a,_consts[103]))=F+base.I64_extend_i32_u(c)
if 16383<uint32(c){goto v
}
goto j
k:Fn11415(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=0
goto l
m:Fn11415(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[98]))=0
goto n
o:Fn11415(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[99]))=0
goto p
q:Fn11415(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[100]))=0
goto r
s:A=int32(*_u8(a,uint32(b)+4))
if A&64!=0{goto d
}
B= *_i32(a,uint32(b))
j=B-1
*_i32(a,uint32(b))=j
if j!=0{goto d
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[101]))=0
goto t
u:D=m.T0[k].(func(*base.Module)int32)(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
goto c
}
func Fn11250(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,z,f,s,g,A,t,c,b,d,n,B,C,D,E,o int32
var F,G,p,h,i,j,H,u,I,k,J,K,L,N,O,v int32
var q,r,w,P,Q,x,y,R,e int32
_,_,_=D,J,L
l=0
z=m.G0
f=z-4112
m.G0=f
s= -1
if l1==l{e=s
goto b
}
g=Fn11239(m,l0,8,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{e=s
goto b
}
t=0
c=t
b=t
d=l
n=l
d:B=Fn11211(m,g,f+15,4097)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=4097{goto e
}
if c==b{goto f
}
p=c
h=d
g:i=Fn37997(m,f+15)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
u=j+20
if i!=0{goto h
}
i:I=0
*_u8(a,uint32(i+u))=uint8(I)
*_i32(a,uint32(h+n))=j
k=b+1
if 10<=uint32(p){goto j
}
c:J=Fn11207(m,g,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k==1{y=h
goto k
}
v=k-1
q=h
l:r=q
w=v
m:P= *_i32(a,uint32(r))
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
x=w-1
if x!=0{r=r+4
w=x
goto m
}
y=q
k:Fn11415(m,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e= -1
b:m.G0=f+4112
return e
a:return 0
e:L=Fn11207(m,g,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1))=d
if l3==0{e=b
goto b
}
if b==0{e=b
goto b
}
Fn37972(m,d,b,4,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=b
goto b
f:if c!=0{goto n
}
o=10
o:F=Fn11467(m,d,o,4,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=o
h=F
goto g
n:if!(c<0){o=c<<1
goto o
}
D=Fn11207(m,g,3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
v=c
q=d
goto l
h:base.MemoryCopy(m,u,f+15,i)
goto i
j:if k!=0{c=p
b=k
d=h
n=n+4
goto d
}
goto c
goto c
}
func Fn11503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var E,F,G,H,I,J,K,L,f,N,j,k,O,l,n,P int32
var Q,R,o,b,S,T,g,U,p,q,V,r,s,W,X,Y int32
var t,c,Z,aa,h,ab,u,v,ac,w,x,ad,ae,af,y,d int32
var ag,ah,i,ai,z,A,aj,B,C,ak,al,am,D,e,an,ao int32
var ap,aq int32
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
m.G0=G-32
switch l0-2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
default:}
e:aq=m.G0
m.G0=aq+32
return
g:base.Wasm_trap_unreachable()
for{}
p:Fn11509(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto f
}
goto e
o:Fn11508(m,l1,l3,l4)
a=m.M
ao=m.ExcPending
if ao!=0{goto f
}
goto e
n:ah=m.G0
i=ah-16
m.G0=i
ai= *(*int32)(unsafe.Add(a,_consts[2]))
if ai==0{goto r
}
s:m.G0=i+16
goto e
m:aa=m.G0
h=aa-16
m.G0=h
ab= *(*int32)(unsafe.Add(a,_consts[2]))
if ab==0{goto t
}
u:m.G0=h+16
goto e
l:T=m.G0
g=T-16
m.G0=g
U= *(*int32)(unsafe.Add(a,_consts[2]))
if U==0{goto v
}
w:m.G0=g+16
goto e
k:L=m.G0
f=L-16
m.G0=f
N= *(*int32)(unsafe.Add(a,_consts[2]))
if N==0{goto x
}
y:m.G0=f+16
goto e
j:Fn11507(m,l1,l2,l4)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
goto e
i:Fn11506(m,l1,l2,l4)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
goto e
q:Fn11505(m,l1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto f
}
goto e
h:Fn11504(m,l1,l2)
a=m.M
H=m.ExcPending
if H==0{goto e
}
f:return
x:j=int32(*_u8(a,uint32(l4)+8))
if j==10{goto z
}
l=l4
n=j
A:switch n&255-2{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
case 7:goto I
case 8,9,13,15:goto J
case 10:goto K
case 11:goto L
case 12:goto M
case 14:goto N
case 16:goto O
case 17:goto P
default:o=8793884
}
Q:b=o
a: *_i32(a,uint32(f)+4)=b
*_i32(a,uint32(f))=l2
Fn11510(m,l1,8756239,f)
a=m.M
S=m.ExcPending
if S!=0{goto f
}
goto y
O:o=8787396
goto Q
C:b=8879606
goto a
B:b=8905609
goto a
J:base.Wasm_trap_unreachable()
for{}
P:b=8524527
goto a
N:b=9023364
goto a
M:b=9017202
goto a
G:b=8423666
goto a
L:b=8952703
goto a
K:b=8952984
goto a
I:b=8987399
goto a
F:b=8850815
goto a
E:b=8524692
goto a
D:b=8482294
goto a
H:P= *_i32(a,uint32(l))
Q= *_i32(a,uint32(P)+16)
R= *_i32(a,uint32(Q)+4)
b=R+20
goto a
z:k= *_i32(a,uint32(l4))
O=int32(*_u8(a,uint32(k)+16))
l=k+8
n=O
goto A
v:p=int32(*_u8(a,uint32(l4)+8))
if p==10{goto R
}
r=l4
s=p
S:switch s&255-2{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
case 4:goto X
case 5:goto Y
case 6:goto Z
case 7:goto aa
case 8,9,13,15:goto ab
case 10:goto ac
case 11:goto ad
case 12:goto ae
case 14:goto af
case 16:goto ag
case 17:goto ah
default:t=8793884
}
ai:c=t
b: *_i32(a,uint32(g)+4)=c
*_i32(a,uint32(g))=l2
Fn11510(m,l1,8756050,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto f
}
goto w
ag:t=8787396
goto ai
U:c=8879606
goto b
T:c=8905609
goto b
ab:base.Wasm_trap_unreachable()
for{}
ah:c=8524527
goto b
af:c=9023364
goto b
ae:c=9017202
goto b
Y:c=8423666
goto b
ad:c=8952703
goto b
ac:c=8952984
goto b
aa:c=8987399
goto b
X:c=8850815
goto b
W:c=8524692
goto b
V:c=8482294
goto b
Z:W= *_i32(a,uint32(r))
X= *_i32(a,uint32(W)+16)
Y= *_i32(a,uint32(X)+4)
c=Y+20
goto b
R:q= *_i32(a,uint32(l4))
V=int32(*_u8(a,uint32(q)+16))
r=q+8
s=V
goto S
t:u=int32(*_u8(a,uint32(l4)+8))
if u==10{goto aj
}
w=l4
x=u
ak:switch x&255-2{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
case 4:goto ap
case 5:goto aq
case 6:goto ar
case 7:goto as
case 8,9,13,15:goto at
case 10:goto au
case 11:goto av
case 12:goto aw
case 14:goto ax
case 16:goto ay
case 17:goto az
default:y=8793884
}
aA:d=y
c: *_i32(a,uint32(h)+4)=d
*_i32(a,uint32(h))=l2
Fn11510(m,l1,8752072,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto f
}
goto u
ay:y=8787396
goto aA
am:d=8879606
goto c
al:d=8905609
goto c
at:base.Wasm_trap_unreachable()
for{}
az:d=8524527
goto c
ax:d=9023364
goto c
aw:d=9017202
goto c
aq:d=8423666
goto c
av:d=8952703
goto c
au:d=8952984
goto c
as:d=8987399
goto c
ap:d=8850815
goto c
ao:d=8524692
goto c
an:d=8482294
goto c
ar:ad= *_i32(a,uint32(w))
ae= *_i32(a,uint32(ad)+16)
af= *_i32(a,uint32(ae)+4)
d=af+20
goto c
aj:v= *_i32(a,uint32(l4))
ac=int32(*_u8(a,uint32(v)+16))
w=v+8
x=ac
goto ak
r:z=int32(*_u8(a,uint32(l4)+8))
if z==10{goto aB
}
B=l4
C=z
aC:switch C&255-2{case 0:goto aD
case 1:goto aE
case 2:goto aF
case 3:goto aG
case 4:goto aH
case 5:goto aI
case 6:goto aJ
case 7:goto aK
case 8,9,13,15:goto aL
case 10:goto aM
case 11:goto aN
case 12:goto aO
case 14:goto aP
case 16:goto aQ
case 17:goto aR
default:D=8793884
}
aS:e=D
d: *_i32(a,uint32(i)+4)=e
*_i32(a,uint32(i))=l2
Fn11510(m,l1,8755845,i)
a=m.M
an=m.ExcPending
if an!=0{goto f
}
goto s
aQ:D=8787396
goto aS
aE:e=8879606
goto d
aD:e=8905609
goto d
aL:base.Wasm_trap_unreachable()
for{}
aR:e=8524527
goto d
aP:e=9023364
goto d
aO:e=9017202
goto d
aI:e=8423666
goto d
aN:e=8952703
goto d
aM:e=8952984
goto d
aK:e=8987399
goto d
aH:e=8850815
goto d
aG:e=8524692
goto d
aF:e=8482294
goto d
aJ:ak= *_i32(a,uint32(B))
al= *_i32(a,uint32(ak)+16)
am= *_i32(a,uint32(al)+4)
e=am+20
goto d
aB:A= *_i32(a,uint32(l4))
aj=int32(*_u8(a,uint32(A)+16))
B=A+8
C=aj
goto aC
}
func Fn11685(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,K,b,L,N,d,O,e,P,Q,R,p,f,S,q,g int32
var T,h,U,V,r,W,s,t,u,v,X,w,x,y,Y,z int32
var A,i,c,j,k,B,l,Z,C,n,D,aa,ab,E,ac,o int32
var F,G,H,I,ad,ae int32
var af int64
_,_,_=P,U,aa
J=int32(*_u16(a,uint32(l1)))
if J!=64{goto b
}
K=int32(*_u8(a,uint32(l1)+16))
if K!=6{goto b
}
b= *_i32(a,uint32(l0))
L=int32(*_u16(a,uint32(l1)+2))
switch L{case 0:goto d
default:case 2:goto e
}
z= *_i32(a,uint32(l1)+8)
A=z+20
i= *_i32(a,uint32(z)+16)
if b==0{C=i
n=i
D=A
goto f
}
c=i
j=b
k=A
g:B= *_i32(a,uint32(j)+16)
l=B+c
Z= *_i32(a,uint32(l0)+4)
if uint32(l)<uint32(Z){o=c
F=j
G=l
H=B
I=k
goto h
}
C=c
n=l
D=k
f:aa=Fn13743(m,l0,n,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
E= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(E)+16)
o=C
F=E
G=n
H=ac
I=D
h:if o!=0{goto i
}
j:ad= *_i32(a,uint32(l0))
*_i32(a,uint32(ad)+16)=G
return
b:Fn11674(m,l0,l1,0,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
c:x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+16)=w
y= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(y)+16)
c=Y
j=x
k=y+20
goto g
e:if b==0{goto k
}
q= *_i32(a,uint32(b)+16)
g=q+10
T= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(T){s=b
t=g
u=q
goto l
}
h=g
m:U=Fn13743(m,l0,h,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r= *_i32(a,uint32(l0))
W= *_i32(a,uint32(r)+16)
s=r
t=h
u=W
l:v=s+u
X=int32(*(*uint16)(unsafe.Add(a,_consts[104])))
*_u16(a,uint32(v)+28)=uint16(X)
af= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(v)+20)=af
w=t
goto c
d:if b==0{goto n
}
N= *_i32(a,uint32(b)+16)
d=N+1
O= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(O){p=b
f=d
goto o
}
e=d
p:P=Fn13743(m,l0,e,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0))
p=R
f=e
o:S=92
*_u8(a,uint32(p+f+19))=uint8(S)
w=f
goto c
n:e=1
goto p
a:return
k:h=10
goto m
i:base.MemoryCopy(m,F+H+20,I,o)
goto j
}
func Fn11709(m*base.Module,l0 int32){a:=m.M
var b,v,f,i,w,j,x,g,k,y,l,z,c,n,A,o int32
var B,p,C,d,q,e,r,D,s,E,F,h,G,t,H,u int32
var I,J int32
b= *_i32(a,uint32(l0))
v= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b))
i= *_i32(a,uint32(f)+4)
if i&64!=0{goto d
}
w= *_i32(a,uint32(f))
j=w-1
*_i32(a,uint32(f))=j
if j!=0{goto d
}
if i&128!=0{goto g
}
Fn11415(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d:g= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(g)+4)
if k&64!=0{goto e
}
y= *_i32(a,uint32(g))
l=y-1
*_i32(a,uint32(g))=l
if l!=0{goto e
}
if k&128!=0{goto h
}
Fn11415(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e:c= *_i32(a,uint32(b)+8)
if c==0{goto b
}
n= *_i32(a,uint32(c)+4)
if n&64!=0{goto b
}
A= *_i32(a,uint32(c))
o=A-1
*_i32(a,uint32(c))=o
if o!=0{goto b
}
if n&128!=0{goto i
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:p=v&1
C= *_i32(a,uint32(b)+24)
if C!=0{goto j
}
k:if p!=0{goto l
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
g:Fn38023(m,f)
a=m.M
goto d
a:return
h:Fn38023(m,g)
a=m.M
goto e
i:Fn38023(m,c)
a=m.M
goto b
j:d=b+40
q=0
m:e= *_i32(a,uint32(d-8))
if e==0{goto c
}
r= *_i32(a,uint32(e)+4)
if r&64!=0{goto c
}
D= *_i32(a,uint32(e))
s=D-1
*_i32(a,uint32(e))=s
if s!=0{goto c
}
if r&128!=0{goto n
}
Fn11415(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:if p!=0{goto o
}
Fn13803(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p:u=q+1
I= *_i32(a,uint32(b)+24)
if uint32(u)<uint32(I){d=d+24
q=u
goto m
}
goto k
n:Fn38023(m,e)
a=m.M
goto c
o:F=int32(*_u8(a,uint32(d)+9))
if F==0{goto f
}
h= *_i32(a,uint32(d))
G= *_i32(a,uint32(h))
t=G-1
*_i32(a,uint32(h))=t
if t!=0{goto f
}
Fn38023(m,h)
a=m.M
f:goto p
l:Fn38023(m,b)
a=m.M
return
}
func Fn11777(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,v,w,x,y,z,A,f,B,g,h int32
var C,d,i,D,c,E,F,G,j,H,k,I,l,J,e,K int32
var n,o,L,p,N,O,P,Q,R,S int32
_=R
q=m.G0
b=q-48
m.G0=b
r=1
*_u8(a,uint32(b)+15)=uint8(r)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
t=Fn11538(m,s,9136266,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto e
}
f:m.G0=b+48
return
a:return
e:v= *_i32(a,uint32(l0)+28)
if v==1{goto g
}
h:x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=x
z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=z
f=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
g= *(*int32)(unsafe.Add(a,_consts[106]))
h= *_i32(a,uint32(g)+20)
if h!=0{goto i
}
p=f
j:Fn13292(m,p,8802553,8,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1))
P= *(*int32)(unsafe.Add(a,_consts[107]))
Q= *_i32(a,uint32(P)+140)
R=Fn13285(m,O,Q,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
g:Fn13870(m,8192,9432836,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:C= *_i32(a,uint32(g)+16)
d=C
i=h<<5
k:D=int32(*_u8(a,uint32(d+8)))
if D==0{goto b
}
c= *_i32(a,uint32(d+24))
if c==0{goto b
}
E=int32(*_u8(a,uint32(c)+20))
if E==0{goto b
}
F= *_i32(a,uint32(d))
G=int32(*_u8(a,uint32(F)))
switch G-1{case 0:goto l
case 1:goto m
default:}
b:n=32
o=i-n
if o!=0{d=d+n
i=o
goto k
}
L= *_i32(a,uint32(l1))
p=L
goto j
c:Fn11570(m,e,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
d:J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
e=l
goto c
m:k=b+16
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{e=k
goto c
}
l=k
goto d
l:j=b+32
H=int32(*_u8(a,uint32(c)+4))
if H&64==0{l=j
goto d
}
e=j
goto c
}
func Fn11904(m*base.Module,l0 int32)int32{a:=m.M
var B,b,c,f,n,o,p,g,C,q,D,E,r,F,h,G int32
var H,i,s,t,I,J,d,e,j,u,v,w,k,K,x,L int32
var N,y,O,z,P,Q,l,A int32
B= *_i32(a,uint32(l0)+4)
b= *(*int32)(unsafe.Add(a,_consts[108]))
c= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+116)=c+1
f= *(*int32)(unsafe.Add(a,_consts[109]))
if uint32(f)<=uint32(c){goto b
}
E= *_i32(a,uint32(b)+124)
r=E
c:F= *(*int32)(unsafe.Add(a,_consts[110]))
h=m.T0[F].(func(*base.Module,int32)int32)(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(h)+4)
i=r+c<<4
*_i32(a,uint32(i)+12)=0
*_i32(a,uint32(i))=h
if(H|B)&64!=0{goto d
}
s=262
e: *_i32(a,uint32(i)+8)=s
t=Fn13712(m,h,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(t)+4)
d= *(*int32)(unsafe.Add(a,_consts[108]))
e= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=e+1
j= *(*int32)(unsafe.Add(a,_consts[109]))
if uint32(j)<=uint32(e){goto f
}
N= *_i32(a,uint32(d)+124)
y=N
g:O= *(*int32)(unsafe.Add(a,_consts[110]))
z=m.T0[O].(func(*base.Module,int32)int32)(m,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(z)+4)
l=y+e<<4
*_i32(a,uint32(l)+12)=0
*_i32(a,uint32(l))=z
if(Q|J)&64!=0{goto h
}
A=262
i: *_i32(a,uint32(l)+8)=A
return c
b:n=f
o=f<<4
j:p=o+256
g=n+16
if uint32(g)<=uint32(c){n=g
o=p
goto j
}
*(*int32)(unsafe.Add(a,_consts[109]))=g
C= *_i32(a,uint32(b)+124)
q=Fn11463(m,C,p)
a=m.M
D=m.ExcPending
if D==0{*_i32(a,uint32(b)+124)=q
r=q
goto c
}
a:return 0
d:s=6
goto e
f:u=j
v=j<<4
k:w=v+256
k=u+16
if uint32(k)<=uint32(e){u=k
v=w
goto k
}
*(*int32)(unsafe.Add(a,_consts[109]))=k
K= *_i32(a,uint32(d)+124)
x=Fn11463(m,K,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+124)=x
y=x
goto g
h:A=6
goto i
}
func Fn12188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,f,g,b,h,s,i,j,k,t,u,v,w,x,y,z int32
var A,B,C,l,D,c,E,F,d,G,n,H,o,I,J,K int32
var p int32
var L,N int64
var e,O,q float64
r= *_i32(a,uint32(l1)+4)
f=l0+r
g= *_i32(a,uint32(f)+8)
if g==3{l=2
goto d
}
if uint32(g)<4{l=3
goto d
}
*_i32(a,uint32(l0))=l1
b=f
h:h=int32(*_u8(a,uint32(b)+8))
if h!=10{goto i
}
A= *_i32(a,uint32(b))
b=A+8
goto h
e:return p+28
c:E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=c
F= *_i32(a,uint32(l1)+4)
d=l0+F
G=int32(*_u8(a,uint32(d)+9))
if G==0{goto f
}
n= *_i32(a,uint32(d))
H= *_i32(a,uint32(n))
o=H-1
*_i32(a,uint32(n))=o
if o!=0{goto f
}
I= *_i32(a,uint32(d))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto g
}
f:K= *_i32(a,uint32(l0))
p=K
goto e
b:c=3
goto c
d:D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=l
p=l1
goto e
a:c=2
goto c
j:B= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+24)
if C==0{goto b
}
goto a
i:switch h-3{case 0:goto a
case 1:goto k
case 2:goto l
case 3:goto m
case 4:case 5:goto n
case 6:goto o
default:goto b
}
goto j
o:z= *_i32(a,uint32(b))
N= *_i64(a,uint32(z)+8)
if N==0{goto b
}
goto a
n:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+20)
w= *_i32(a,uint32(v)+72)
if w==3658{goto a
}
x=Fn13669(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto g
}
if x==0{goto b
}
goto a
m:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
if 1<uint32(j){goto a
}
k=3
if j==0{c=k
goto c
}
t=int32(*_u8(a,uint32(i)+20))
if t!=48{goto a
}
c=k
goto c
l:e= *_f64(a,uint32(b))
if base.F64_ne(e,e)!=0{goto p
}
q=e
q:if base.F64_eq(q,float64(0))!=0{goto b
}
goto a
k:L= *_i64(a,uint32(b))
if L!=0{goto a
}
goto b
p:Fn13644(m,18)
a=m.M
s=m.ExcPending
if s==0{O= *_f64(a,uint32(b))
q=O
goto q
}
g:return 0
}
func Fn12210(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,b,p,q,r,A,d,e,B,C,g,D,s,h,i int32
var j,t,u,v,k,w,l,E,F,f,G,x,H,y,I,J int32
var K,L,N,O int32
var P,Q,R,S int64
var T,U,V,W,n,o float64
c= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
b=l0+z
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto j
}
Q= *_i64(a,uint32(b))
R= *_i64(a,uint32(c))
if Q!=R{goto b
}
f:O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=3
return l1+28
a:L=Fn12209(m,l0,l1,b,c)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
return L
b:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=2
return l1+28
k:A=int32(*_u8(a,uint32(c)+8))
if A!=6{goto a
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto l
}
m:g= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if g!=D{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto g
}
i=d+s
j=e+s
t=g
n:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto o
}
l=u-v
g:f=base.B2i32(l==0)
d:G=int32(*_u8(a,uint32(b)+9))
if G==0{goto h
}
x= *_i32(a,uint32(b))
H= *_i32(a,uint32(x))
y=H-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
I= *_i32(a,uint32(b))
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
h:if f!=0{goto f
}
goto b
e:if base.F64_eq(o,n)!=0{goto f
}
goto b
p:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto q
}
V= *_f64(a,uint32(b))
W= *_f64(a,uint32(c))
n=V
o=W
goto e
i:switch p-5{case 0:goto p
case 1:goto k
default:goto a
}
j:if q!=5{goto a
}
P= *_i64(a,uint32(b))
T= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(P)
o=T
goto e
q:if r!=4{goto a
}
U= *_f64(a,uint32(b))
S= *_i64(a,uint32(c))
n=U
o=base.F64_convert_i64_s(S)
goto e
r:E=Fn13716(m,d,e)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
f=E
goto d
l:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto r
}
goto m
o:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto n
}
l=h
goto g
c:return 0
}
func Fn12219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,p,q,r,B,d,e,C,D,g,E,s,h int32
var i,j,t,u,v,k,w,l,F,G,f,H,x,I,y,J int32
var K,L,N,O,P int32
var Q,R,S,T int64
var U,V,W,X,n,o float64
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto i
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto j
}
R= *_i64(a,uint32(c))
S= *_i64(a,uint32(b))
if R!=S{goto b
}
f:P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+P)+8)=3
return l1+28
a:N=Fn12209(m,l0,l1,c,b)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
return N
b:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=2
return l1+28
k:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto a
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto l
}
m:g= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if g!=E{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto g
}
i=d+s
j=e+s
t=g
n:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto o
}
l=u-v
g:f=base.B2i32(l==0)
d:H=int32(*_u8(a,uint32(b)+9))
if H==0{goto h
}
x= *_i32(a,uint32(b))
I= *_i32(a,uint32(x))
y=I-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
J= *_i32(a,uint32(b))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
h:if f!=0{goto f
}
goto b
e:if base.F64_eq(o,n)!=0{goto f
}
goto b
p:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto q
}
W= *_f64(a,uint32(c))
X= *_f64(a,uint32(b))
n=W
o=X
goto e
i:switch p-5{case 0:goto p
case 1:goto k
default:goto a
}
j:if q!=5{goto a
}
Q= *_i64(a,uint32(c))
U= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(Q)
o=U
goto e
q:if r!=4{goto a
}
V= *_f64(a,uint32(c))
T= *_i64(a,uint32(b))
n=V
o=base.F64_convert_i64_s(T)
goto e
r:F=Fn13716(m,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
f=F
goto d
l:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto r
}
goto m
o:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto n
}
l=h
goto g
c:return 0
}
func Fn12227(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,b,p,q,r,A,d,e,B,C,g,D,s,h,i int32
var j,t,u,v,k,w,l,E,F,f,G,x,H,y,I,J int32
var K,L,N,O int32
var P,Q,R,S int64
var T,U,V,W,n,o float64
c= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
b=l0+z
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto j
}
Q= *_i64(a,uint32(b))
R= *_i64(a,uint32(c))
if Q==R{goto b
}
f:O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=3
return l1+28
a:L=Fn12226(m,l0,l1,b,c)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
return L
b:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=2
return l1+28
k:A=int32(*_u8(a,uint32(c)+8))
if A!=6{goto a
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto l
}
m:g= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if g!=D{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto g
}
i=d+s
j=e+s
t=g
n:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto o
}
l=u-v
g:f=base.B2i32(l==0)
d:G=int32(*_u8(a,uint32(b)+9))
if G==0{goto h
}
x= *_i32(a,uint32(b))
H= *_i32(a,uint32(x))
y=H-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
I= *_i32(a,uint32(b))
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
h:if f==0{goto f
}
goto b
e:if base.F64_ne(o,n)!=0{goto f
}
goto b
p:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto q
}
V= *_f64(a,uint32(b))
W= *_f64(a,uint32(c))
n=V
o=W
goto e
i:switch p-5{case 0:goto p
case 1:goto k
default:goto a
}
j:if q!=5{goto a
}
P= *_i64(a,uint32(b))
T= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(P)
o=T
goto e
q:if r!=4{goto a
}
U= *_f64(a,uint32(b))
S= *_i64(a,uint32(c))
n=U
o=base.F64_convert_i64_s(S)
goto e
r:E=Fn13716(m,d,e)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
f=E
goto d
l:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto r
}
goto m
o:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto n
}
l=h
goto g
c:return 0
}
func Fn12236(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,p,q,r,B,d,e,C,D,g,E,s,h int32
var i,j,t,u,v,k,w,l,F,G,f,H,x,I,y,J int32
var K,L,N,O,P int32
var Q,R,S,T int64
var U,V,W,X,n,o float64
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto i
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto j
}
R= *_i64(a,uint32(c))
S= *_i64(a,uint32(b))
if R==S{goto b
}
f:P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+P)+8)=3
return l1+28
a:N=Fn12226(m,l0,l1,c,b)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
return N
b:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=2
return l1+28
k:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto a
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto l
}
m:g= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if g!=E{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto g
}
i=d+s
j=e+s
t=g
n:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto o
}
l=u-v
g:f=base.B2i32(l==0)
d:H=int32(*_u8(a,uint32(b)+9))
if H==0{goto h
}
x= *_i32(a,uint32(b))
I= *_i32(a,uint32(x))
y=I-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
J= *_i32(a,uint32(b))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
h:if f==0{goto f
}
goto b
e:if base.F64_ne(o,n)!=0{goto f
}
goto b
p:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto q
}
W= *_f64(a,uint32(c))
X= *_f64(a,uint32(b))
n=W
o=X
goto e
i:switch p-5{case 0:goto p
case 1:goto k
default:goto a
}
j:if q!=5{goto a
}
Q= *_i64(a,uint32(c))
U= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(Q)
o=U
goto e
q:if r!=4{goto a
}
V= *_f64(a,uint32(c))
T= *_i64(a,uint32(b))
n=V
o=base.F64_convert_i64_s(T)
goto e
r:F=Fn13716(m,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
f=F
goto d
l:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto r
}
goto m
o:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto n
}
l=h
goto g
c:return 0
}
func Fn12447(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,s,g,h,b,i,t,j,k,l,u,v,w,x,y,z int32
var A,B,C,D,n,E,c,F,G,d,H,o,I,p,J,K int32
var L,q int32
var N,O int64
var e,P,r float64
f=3
s= *_i32(a,uint32(l1)+4)
g=l0+s
h= *_i32(a,uint32(g)+8)
if h==f{n=f
goto d
}
if uint32(h)<4{n=2
goto d
}
*_i32(a,uint32(l0))=l1
b=g
h:i=int32(*_u8(a,uint32(b)+8))
if i!=10{goto i
}
B= *_i32(a,uint32(b))
b=B+8
goto h
e:return q+28
c:F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+8)=c
G= *_i32(a,uint32(l1)+4)
d=l0+G
H=int32(*_u8(a,uint32(d)+9))
if H==0{goto f
}
o= *_i32(a,uint32(d))
I= *_i32(a,uint32(o))
p=I-1
*_i32(a,uint32(o))=p
if p!=0{goto f
}
J= *_i32(a,uint32(d))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto g
}
f:L= *_i32(a,uint32(l0))
q=L
goto e
b:c=2
goto c
d:E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=n
q=l1
goto e
a:c=3
goto c
j:C= *_i32(a,uint32(b))
D= *_i32(a,uint32(C)+24)
if D==0{goto b
}
goto a
i:switch i-3{case 0:goto a
case 1:goto k
case 2:goto l
case 3:goto m
case 4:case 5:goto n
case 6:goto o
default:goto b
}
goto j
o:A= *_i32(a,uint32(b))
O= *_i64(a,uint32(A)+8)
if O==0{goto b
}
goto a
n:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+20)
x= *_i32(a,uint32(w)+72)
if x==3658{goto a
}
y=Fn13669(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto g
}
if y==0{goto b
}
goto a
m:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
if 1<uint32(k){goto a
}
l=2
if k==0{c=l
goto c
}
u=int32(*_u8(a,uint32(j)+20))
if u!=48{goto a
}
c=l
goto c
l:e= *_f64(a,uint32(b))
if base.F64_ne(e,e)!=0{goto p
}
r=e
q:if base.F64_eq(r,float64(0))!=0{goto b
}
goto a
k:N= *_i64(a,uint32(b))
if N!=0{goto a
}
goto b
p:Fn13644(m,18)
a=m.M
t=m.ExcPending
if t==0{P= *_f64(a,uint32(b))
r=P
goto q
}
g:return 0
}
func Fn12838(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,b,af,h,v,e,ag,j,k,g,ah,ai,w,aj,ak,x int32
var o,y,al,z,A,B,C,f,D,E,l,F,G,H,I,p int32
var J,K,L,N,q,O,P,Q,i,R,S,T,am,an,n,U int32
var V,r,s,W,X,Y,Z,aa,c,ab,d,ac,ad,t,ao,ap int32
var ae,aq int32
var ar,as,at int64
u=0
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=af
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+32)=l0
h= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(h)+68)
*_i32(a,uint32(b))=v
*_i32(a,uint32(b)+4)=u
e= *_i32(a,uint32(b)+28)
ag= *_i32(a,uint32(h)+20)
if uint32(ag)<uint32(e){goto d
}
an=int32(*_u8(a,uint32(h)+5))
if an&1!=0{goto a
}
*_i32(a,uint32(b))=v+e*28
a:n= *_i32(a,uint32(h)+60)
if uint32(n)<=uint32(e){goto b
}
U=b+e<<4+48
V=n-e
r=V&7
if r!=0{goto e
}
Z=U
aa=V
f:if 4294967288<uint32(e-n){goto b
}
c=Z
ab=aa
g:d=0
*_i32(a,uint32(c+120))=d
*_i32(a,uint32(c+104))=d
*_i32(a,uint32(c+88))=d
*_i32(a,uint32(c+72))=d
*_i32(a,uint32(c+56))=d
*_i32(a,uint32(c+40))=d
*_i32(a,uint32(c+24))=d
ac=8
*_i32(a,uint32(c+ac))=d
ad=ab-ac
if ad!=0{c=c+128
ab=ad
goto g
}
b:t= *_i32(a,uint32(h)+36)
if t&1!=0{goto h
}
ae=t
i: *(*int32)(unsafe.Add(a,_consts[111]))=b
*_i32(a,uint32(b)+40)=ae
aq= *_i32(a,uint32(b))
return aq|1
d:j= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(k)+20)
ah=int32(*_u8(a,uint32(k)+5))
if ah&1==0{goto j
}
k:w=j<<4
aj= *_i32(a,uint32(k)+44)
ak= *_i32(a,uint32(k)+60)
x=aj+ak
if g==x{goto l
}
A=b+w
B=(x-g)<<4
if g+1==j{goto m
}
C=j-g
f=A
D=0
E=C& -2
n:l=f+B
F=40
G=f+F
H= *_i32(a,uint32(G))
*_i32(a,uint32(l+F))=H
I=0
*_i32(a,uint32(G))=I
p=32
ar= *_i64(a,uint32(f+p))
*_i64(a,uint32(l+p))=ar
J=24
K=f+J
L= *_i32(a,uint32(K))
*_i32(a,uint32(l+J))=L
N=16
as= *_i64(a,uint32(f+N))
*_i64(a,uint32(l+N))=as
*_i32(a,uint32(K))=I
q=L|(D|H)
O=f-p
P=E-2
if P!=0{f=O
D=q
E=P
goto n
}
if C&1==0{T=q
goto o
}
Q=q
i=O+32
p:R=B+i
S= *_i32(a,uint32(i)+8)
*_i32(a,uint32(R)+8)=S
at= *_i64(a,uint32(i))
*_i64(a,uint32(R))=at
*_i32(a,uint32(i)+8)=0
T=Q|S
o:if T&65280==0{goto c
}
q:am= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=am|524288
c:goto a
j:ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+g*28
goto k
l:o=b+w+41
y=g-j
r:al=int32(*_u8(a,uint32(o)))
if al!=0{goto q
}
z=y+1
if z!=0{o=o-16
y=z
goto r
}
goto c
m:Q=0
i=A+32
goto p
e:s=U
W=r
s: *_i32(a,uint32(s+8))=0
X=s+16
Y=W-1
if Y!=0{s=X
W=Y
goto s
}
Z=X
aa=n-e-r
goto f
h:ao= *(*int32)(unsafe.Add(a,_consts[112]))
ap= *_i32(a,uint32(ao+t))
ae=ap
goto i
}
func Fn12849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,b,e,s,f,t,u,g,v,w,x,c,h,y int32
var z,d,A,B,C,D,i,E,F,k,G,H,I,J,l,K int32
var L,j,N,n,O,o,P,Q,R int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
e= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l1)+8)
f=l0+s
t=int32(*_u8(a,uint32(f)+8))
if t==6{goto g
}
g=Fn13649(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{c=g
h=g
goto d
}
w=int32(*_u8(a,uint32(l1)+27))
if w&6==0{goto b
}
x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+x)+8)=0
b:L= *_i32(a,uint32(l1)+8)
j=l0+L
N=int32(*_u8(a,uint32(j)+9))
if N==0{goto e
}
n= *_i32(a,uint32(j))
O= *_i32(a,uint32(n))
o=O-1
*_i32(a,uint32(n))=o
if o!=0{goto e
}
P= *_i32(a,uint32(j))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:R= *_i32(a,uint32(l0))
m.G0=b+16
return R+28
f:base.Wasm_trap_unreachable()
for{}
d:y= *_i32(a,uint32(e)+20)
z= *_i32(a,uint32(y)+36)
d=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,h,2,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d!=0{goto h
}
Fn12845(m,e,h,b,l1,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:if c==0{goto b
}
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{goto b
}
J= *_i32(a,uint32(c))
l=J-1
*_i32(a,uint32(c))=l
if l!=0{goto b
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:u= *_i32(a,uint32(f))
c=0
h=u
goto d
a:return 0
h:B=int32(*_u8(a,uint32(d)+8))
if B==15{goto i
}
i= *_i32(a,uint32(b)+8)
if i==0{goto j
}
F= *_i32(a,uint32(i)+28)
if F&33554431!=0{goto k
}
k=0
l:Fn12419(m,d,k,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
i:C=int32(*_u8(a,uint32(l1)+27))
if C==0{goto c
}
D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=1
goto c
j:Fn12419(m,d,0,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
k:k=i
goto l
}
func Fn12916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,r,s,t,u,v,w,x,c,i,y,j,d,k,z int32
var l,e,A,f,g,B,h,C,D,n,E,F,o int32
var p,G int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
q=int32(*_u8(a,uint32(b)+204))
if q&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13803(m,b+72)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+12)
w=int32(*_u8(a,uint32(v)+5))
if w&16!=0{goto e
}
d= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(d))
z= *_i32(a,uint32(d)+4)
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+64)=l
*_i32(a,uint32(b)+60)=z
*_i32(a,uint32(b)+56)=k
if l&65280==0{goto b
}
e=k
f:A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
b:f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(f))
B= *_i32(a,uint32(f)+4)
h= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+80)=h
*_i32(a,uint32(b)+76)=B
*_i32(a,uint32(b)+72)=g
if h&65280!=0{goto g
}
n=h
h:if n&255!=4{goto c
}
p= *_i64(a,uint32(b)+72)
G= *_i64(a,uint32(b)+112)
if p<=G{goto c
}
*_i64(a,uint32(b)+112)=p
c:E=int32(*_u8(a,uint32(l1)+27))
if E!=0{goto i
}
*_i32(a,uint32(b)+104)=0
j: *_i32(a,uint32(l0))=l1
return 1
d:r=Fn12917(m,l0,l1)
a=m.M
s=m.ExcPending
if s==0{return r
}
a:return 0
e:Fn13870(m,8,8990232,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(c))
y= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=j
*_i32(a,uint32(b)+60)=y
*_i32(a,uint32(b)+56)=i
if j&65280!=0{e=i
goto f
}
goto b
g:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
D=int32(*_u8(a,uint32(b)+80))
n=D
goto h
i:F= *_i32(a,uint32(l1)+12)
o=l0+F
*_i32(a,uint32(b)+104)=o
*_i32(a,uint32(o)+8)=1
goto j
}
func Fn12984(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,s,b,t,f,g,u,j,v,c,k,l,w,x,d,y int32
var z,n,A,h,B,o,C,p,D,E,e,F,G,q,H,I int32
var r,J int32
var K,L,N int64
i= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+12)
b=i+s
t= *_i32(a,uint32(l1)+4)
f=l0+t
g=int32(*_u8(a,uint32(f)+8))
u= *_i32(a,uint32(i)+24)
if u<0{goto c
}
e= *_i32(a,uint32(f))
if g&255==10{goto d
}
N= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+4)=N
*_i32(a,uint32(b))=e
a:return l1+28
c:if g&255==12{goto e
}
c=f
k=g
f:if k&255==10{goto g
}
d=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i64(a,uint32(d))=111669149698
K= *_i64(a,uint32(c))
z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=z
*_i64(a,uint32(d)+8)=K
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
n=d
h: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=n
A= *_i32(a,uint32(l1)+4)
h=l0+A
B=int32(*_u8(a,uint32(h)+9))
if B==0{goto a
}
o= *_i32(a,uint32(h))
C= *_i32(a,uint32(o))
p=C-1
*_i32(a,uint32(o))=p
if p!=0{goto a
}
D= *_i32(a,uint32(h))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
e:j= *_i32(a,uint32(f))
v=int32(*_u8(a,uint32(j)+8))
c=j
k=v
goto f
g:l= *_i32(a,uint32(c))
w= *_i32(a,uint32(l))
*_i32(a,uint32(l))=w+1
x= *_i32(a,uint32(c))
n=x
goto h
b:return 0
d:L= *_i64(a,uint32(e)+8)
F= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=F
*_i64(a,uint32(b))=L
G= *_i32(a,uint32(e))
q=G-1
*_i32(a,uint32(e))=q
if q==0{goto i
}
I=int32(*_u8(a,uint32(b)+9))
if I==0{goto a
}
r= *_i32(a,uint32(b))
J= *_i32(a,uint32(r))
*_i32(a,uint32(r))=J+1
goto a
i:Fn11458(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
goto a
}
func Fn13191(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,c,g,h,l,n,i,o,p,q,r,s,t,e,u int32
var v,w,x,f,y,z,A,j,B,C,D,E,F int32
var d,G int64
k=m.G0
b=k-32
m.G0=b
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+156)=g
if g!=0{goto c
}
h=0
d: *_i32(a,uint32(c)+148)=h
l=int32(*_u8(a,uint32(l0)+27))
if l&8!=0{goto e
}
i=0
f: *_i32(a,uint32(c)+164)=i
o= *(*int32)(unsafe.Add(a,_consts[113]))
if o!=0{goto g
}
r= *_i32(a,uint32(c)+72)
if r!=0{goto h
}
e=c+52
u= *(*int32)(unsafe.Add(a,_consts[115]))
v= *(*int32)(unsafe.Add(a,_consts[116]))
w=Fn13185(m,e,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
*_i32(a,uint32(c)+112)=e
f= *(*int32)(unsafe.Add(a,_consts[117]))
if f!=0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[117]))=c
z= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(c)+108)=z
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b)+24)=d
*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+16)=1
Fn13187(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=int32(*_u8(a,uint32(b)+24))
if j&2!=0{goto k
}
*(*int32)(unsafe.Add(a,_consts[117]))=f
if j&1!=0{goto l
}
if l1!=0{goto m
}
Fn13803(m,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+32
return
c:h=l0+48
goto d
e:n= *_i32(a,uint32(l0)+44)
i=n
goto f
k: *(*int32)(unsafe.Add(a,_consts[117]))=0
Fn13860(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:p= *(*int32)(unsafe.Add(a,_consts[114]))
Fn13876(m,p,8448998,0)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
h:s= *(*int32)(unsafe.Add(a,_consts[114]))
Fn13876(m,s,9034022,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
i:y= *(*int32)(unsafe.Add(a,_consts[111]))
*_i32(a,uint32(f)+188)=y
goto j
l:B= *_i32(a,uint32(b)+8)
Fn11965(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
m:D= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=D
G= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=G
goto b
}
func Fn13495(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,f,h,o,c,p,d,q,r,i,s,t,u,v,j int32
var w,x,b,y,z,k,A,B,C,l,D,E,F,n,G,H int32
var I,J int64
e= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(e)+24)
if g!=0{goto f
}
g:b= *_i32(a,uint32(l0)+24)
if l2!=0{goto h
}
if b==0{goto b
}
E=int32(*_u8(a,uint32(b)+4))
if E&64!=0{goto e
}
F= *_i32(a,uint32(b))
n=F-1
*_i32(a,uint32(b))=n
if n!=0{goto e
}
Fn13315(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e: *_i32(a,uint32(l0)+24)=0
b:H= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=H| -2147483648
return
f:if 0<g{goto i
}
j:Fn11415(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
i:f=0
h=0
k:o= *_i32(a,uint32(e)+224)
c= *_i32(a,uint32(o+f))
if c==0{goto c
}
p= *_i32(a,uint32(c))
d=l0+32+(p-32)&-16
Fn13599(m,l0,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c))
i=l1+(r-32)&-16
I= *_i64(a,uint32(i)+8)
*_i64(a,uint32(d)+8)=I
J= *_i64(a,uint32(i))
*_i64(a,uint32(d))=J
s=int32(*_u8(a,uint32(d)+8))
if s!=10{goto c
}
t= *_i32(a,uint32(c)+28)
if t&33554431==0{goto c
}
u= *_i32(a,uint32(d))
Fn12096(m,u+24,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:j=h+1
w= *_i32(a,uint32(e)+24)
if j<w{f=f+4
h=j
goto k
}
goto j
a:return
h:if l2!=b{goto l
}
B=int32(*_u8(a,uint32(l2)+4))
if B&64!=0{goto b
}
C= *_i32(a,uint32(l2))
l=C-1
*_i32(a,uint32(l2))=l
if l!=0{goto b
}
Fn13315(m,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
l:if b==0{goto d
}
y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{goto d
}
z= *_i32(a,uint32(b))
k=z-1
*_i32(a,uint32(b))=k
if k!=0{goto d
}
Fn13315(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d: *_i32(a,uint32(l0)+24)=l2
goto b
}
func Fn13794(m*base.Module,l0 int32,l1 int32)float64{f:=m.M
var u,h,v,i,j,a,C,k,c,D,l,d,E,n,e,F int32
var o,p,w,b,x,G,y,z,H,g,q,r,A,I,B,s int32
var t int32
_,_,_,_=C,D,E,F
u=0
h=l0+20
v= *(*int32)(unsafe.Add(f,uint32(l0)+16))
i=h+v<<2
j=i-4
a= *(*int32)(unsafe.Add(f,uint32(j)))
C=base.B2i32(uint32(a)<65536)
if uint32(a)<65536{k=16
}else{k=u
}
if uint32(a)<65536{c=a<<16
}else{c=a
}
D=base.B2i32(uint32(c)<16777216)
if uint32(c)<16777216{l=k|8
}else{l=k
}
if uint32(c)<16777216{d=c<<8
}else{d=c
}
E=base.B2i32(uint32(d)<268435456)
if uint32(d)<268435456{n=l|4
}else{n=l
}
if uint32(d)<268435456{e=d<<4
}else{e=d
}
F=base.B2i32(uint32(e)<1073741824)
if uint32(e)<1073741824{o=n|2
}else{o=n
}
if uint32(e)<1073741824{p=e<<2
}else{p=e
}
if uint32(p)<1073741824{w=32
}else{w=o+1
}
if p<0{b=o
}else{b=w
}
*(*int32)(unsafe.Add(f,uint32(l1)))=32-b
if uint32(b)<=10{x=11-b
if uint32(h)<uint32(j){G= *(*int32)(unsafe.Add(f,uint32(i-8)))
y=G
}else{y=0
}
s=int32(int64(a<<(uint(b+21)%32))|int64(int32(uint32(y)>>(uint(x)%32))))
t=int32(uint32(a)>>(uint(x)%32))
}else{if 2<=v{z=i-8
H= *(*int32)(unsafe.Add(f,uint32(z)))
g=H
q=z
}else{g=u
q=j
}
r=b-11
if r==0{s=g
t=a
}else{A=43-b
if uint32(h)<uint32(q){I= *(*int32)(unsafe.Add(f,uint32(q-4)))
B=I
}else{B=0
}
s=int32(int64(g<<(uint(r)%32))|int64(int32(uint32(B)>>(uint(A)%32))))
t=int32(int64(a<<(uint(r)%32))|int64(int32(uint32(g)>>(uint(A)%32))))
}
}
return base.F64_reinterpret_i64(base.I64_extend_i32_u(s)|base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn13875(m*base.Module){a:=m.M
var h,q,g,i,r,b,d,j,s,k,t,e,l,u,n,v int32
var c,w,x,y,z,A,f,B,o,C,D,p,E,F,G int32
h=0
q= *(*int32)(unsafe.Add(a,_consts[119]))
if q!=0{goto e
}
f:return
e:g=h
i=h
g:r= *(*int32)(unsafe.Add(a,_consts[120]))
b= *_i32(a,uint32(r+g))
d= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(d)+4)
if j&64!=0{goto b
}
s= *_i32(a,uint32(d))
k=s-1
*_i32(a,uint32(d))=k
if k!=0{goto b
}
if j&128!=0{goto h
}
Fn11415(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:e= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(e)+4)
if l&64!=0{goto c
}
u= *_i32(a,uint32(e))
n=u-1
*_i32(a,uint32(e))=n
if n!=0{goto c
}
if l&128!=0{goto i
}
Fn11415(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:c= *(*int32)(unsafe.Add(a,_consts[72]))
w= *_i32(a,uint32(c))
if w!=0{goto j
}
z= *_i32(a,uint32(b&-2097152))
if c==z{goto k
}
Fn11412(m,9034478)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:F= *(*int32)(unsafe.Add(a,_consts[120]))
Fn11415(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[120]))=0
*(*int64)(unsafe.Add(a,_consts[119]))=0
goto f
h:Fn38023(m,d)
a=m.M
goto b
a:return
i:Fn38023(m,e)
a=m.M
goto c
d:p=i+1
E= *(*int32)(unsafe.Add(a,_consts[119]))
if uint32(p)<uint32(E){g=g+4
i=p
goto g
}
goto l
j:x= *_i32(a,uint32(c)+220)
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
m:Fn11412(m,9530259)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=A-16
f= *_i32(a,uint32(c)+24)
if b==f{goto m
}
*_i32(a,uint32(b))=f
B= *_i32(a,uint32(c)+16)
o=8
*_i32(a,uint32(b)+12)=B^(b+12^(int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(f,o)))
*_i32(a,uint32(c)+24)=b
goto d
}
func Fn13886(m*base.Module,l0 int32){a:=m.M
var s,W,t,u,v,c,w,x,y,e,f,z,X,A,Y,B int32
var g,C,h,Z,aa,b,D,E,ab,F,G,H,i,j,I,ac int32
var J,ad,K,k,L,l,ae,af,ag,d,n,o,N,O,p,ah int32
var P,ai,aj,q,Q,r,R,S,T,U,ak,V,al int32
s= *_i32(a,uint32(l0)+4)
if s&96!=64{goto a
}
if s&256!=0{goto f
}
g:t= *_i32(a,uint32(l0)+16)
u= *(*int32)(unsafe.Add(a,_consts[107]))
v= *_i32(a,uint32(u)+260)
c= *_i32(a,uint32(v)+16)
if t==c{goto h
}
b=t
D=u
i:E= *_i32(a,uint32(D)+264)
ab= *_i32(a,uint32(E)+16)
if ab==b{goto j
}
k:ae= *(*int32)(unsafe.Add(a,_consts[121]))
af= *(*int32)(unsafe.Add(a,_consts[122]))
ag= *(*int32)(unsafe.Add(a,_consts[123]))
d=ag
n=ae
o=af
l:N= *(*int32)(unsafe.Add(a,_consts[124]))
if uint32(o)<=uint32(d){goto m
}
q=d
Q=N
r=n
R=o
n:S=2
T=Q+r<<(uint(S)%32)+q<<(uint(S)%32)
*_i32(a,uint32(T))=0
U=q+1
*(*int32)(unsafe.Add(a,_consts[123]))=U
ak= *(*int32)(unsafe.Add(a,_consts[112]))
V=T-ak
if uint32(V)<3{d=U
n=r
o=R
goto l
}
*_i32(a,uint32(l0))=V
al= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=al|32
a:return
f:W=int32(*(*uint8)(unsafe.Add(a,_consts[125])))
if W&1!=0{goto a
}
goto g
h:w=20
x=l0+w
y=v+w
if x==y{goto o
}
if c==0{goto b
}
e=x
f=y
z=c
p:X=int32(*_u8(a,uint32(e)))
A=int32(*_u8(a,uint32(X)+uint32(_consts[60])))
Y=int32(*_u8(a,uint32(f)))
B=int32(*_u8(a,uint32(Y)+uint32(_consts[60])))
if A==B{goto q
}
h=A-B
c:if h==0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[107]))
aa= *_i32(a,uint32(l0)+16)
b=aa
D=Z
goto i
o:h=0
goto c
b:h=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto c
q:g=1
C=z-g
if C!=0{e=e+g
f=f+g
z=C
goto p
}
goto b
j:F=20
G=l0+F
H=E+F
if G==H{goto r
}
if b==0{goto d
}
i=G
j=H
I=b
s:ac=int32(*_u8(a,uint32(i)))
J=int32(*_u8(a,uint32(ac)+uint32(_consts[60])))
ad=int32(*_u8(a,uint32(j)))
K=int32(*_u8(a,uint32(ad)+uint32(_consts[60])))
if J==K{goto t
}
l=J-K
e:if l==0{goto a
}
goto k
r:l=0
goto e
d:l=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto e
t:k=1
L=I-k
if L!=0{i=i+k
j=j+k
I=L
goto s
}
goto d
m:O=d&-4096+4096
*(*int32)(unsafe.Add(a,_consts[122]))=O
p=Fn11469(m,N,(O+n)<<2)
a=m.M
ah=m.ExcPending
if ah==0{*(*int32)(unsafe.Add(a,_consts[124]))=p
P= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[112]))=p+P<<2-1
ai= *(*int32)(unsafe.Add(a,_consts[122]))
aj= *(*int32)(unsafe.Add(a,_consts[123]))
q=aj
Q=p
r=P
R=ai
goto n
}
return
}
func Fn14029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,b,h,z,n,o,p,A,i,c,B,C,j,D,E,q int32
var g,r,F,s,t,k,e,f,u,v,w,x,l,G,H,I int32
var d int32
_=G
y=m.G0
b=y-16
m.G0=b
h= -1
if l0<0{goto f
}
z= *(*int32)(unsafe.Add(a,_consts[126]))
if z<=l0{goto g
}
n= *(*int32)(unsafe.Add(a,_consts[127]))
if n==0{goto h
}
o=n+l0*20
p= *_i32(a,uint32(o))
if 0<=p{i=p
goto d
}
A=int32(*_u8(a,uint32(o)+8))
if A!=1{i=l0
goto d
}
*(*int32)(unsafe.Add(a,_consts[50]))=8
i= -1
d:c=i
c:if c<0{d=h
goto a
}
B= *(*int32)(unsafe.Add(a,_consts[128]))
if B<=c{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[129]))
j=C+c*12
D=int32(*_u8(a,uint32(j)))
if D!=1{goto e
}
E=int32(*_u8(a,uint32(j)+2))
if E!=1{goto i
}
e: *(*int32)(unsafe.Add(a,_consts[50]))=57
d=h
a:m.G0=b+16
return d
f:c=l0
goto c
g:c=l0
goto c
h:c=l0
goto c
i:if l4!=0{goto j
}
q=0
k:if q==0{goto l
}
if l1!=2147483647{e=l1
f=l2
goto b
}
g=1
switch l2-39{case 0:goto m
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26:e=g
f=l2
goto b
case 27:goto n
case 28:goto o
default:}
if l2!=3{e=g
f=l2
goto b
}
m:if l2==3{goto p
}
r=4
q:F= *_i32(a,uint32(j+r))
*_i32(a,uint32(b)+12)=F
s= *_i32(a,uint32(l4))
if 5<=uint32(s){goto r
}
k=s
s:if k!=0{goto t
}
u:d=0
goto a
j:q=l3
goto k
l: *(*int32)(unsafe.Add(a,_consts[50]))=21
d=h
goto a
b:u=0
*_i32(a,uint32(b)+8)=u
v=2147483647
w= *_i32(a,uint32(l4))
if uint32(v)<=uint32(w){goto v
}
x=w
w:l=m.Gophper.Sock_getopt(m,c,e,f,l3,x,b+8)
a=m.M
if l!=0{goto x
}
I= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l4))=I
d=u
goto a
n:e=g
f=20
goto b
o:e=g
f=21
goto b
p:r=8
goto q
r:t=4
*_i32(a,uint32(l4))=t
k=t
goto s
t:base.MemoryCopy(m,l3,b+12,k)
goto u
v:x=v
goto w
x:if l==27{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[50]))=l
d= -1
goto a
y:G=Fn14117(m)
a=m.M
H=m.ExcPending
if H==0{goto z
}
return 0
}
func Fn14036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,v,b,h,w,i,j,k,l,n,x,d,y,o,p,q int32
var z,e,c,A,B,r,C,D,f,E,F,G,H,I,J,s int32
var t int32
var u,K,L int64
_,_=E,I
g=0
v=m.G0
b=v-544
m.G0=b
if l5==g{goto h
}
h=Fn14019(m,l5,l6,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h<0{goto i
}
i=h
j=b
j:k=1
l=2147483647
if uint32(l)<=uint32(l3){goto k
}
n=l3
d:x=int32(*_u8(a,uint32(l0)+1))
d=m.Gophper.Sock_send(m,l1,l2,n,l4<<7&256|(l4<<(uint(k)%32)&2|(int32(uint32(l4)>>4)&k|l4&-20))|x<<6&64,j,i)
a=m.M
if d!= -27{goto l
}
u=0
*_i64(a,uint32(b)+528)=u
*_i64(a,uint32(b)+520)=u
if l1<0{goto m
}
y= *(*int32)(unsafe.Add(a,_consts[126]))
if y<=l1{goto n
}
o= *(*int32)(unsafe.Add(a,_consts[127]))
if o==0{goto o
}
p=o+l1*20
q= *_i32(a,uint32(p))
if 0<=q{e=q
goto e
}
z=int32(*_u8(a,uint32(p)+8))
if z!=1{e=l1
goto e
}
*(*int32)(unsafe.Add(a,_consts[50]))=8
e= -1
e:c=e
c:if c<0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[128]))
if A<=c{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[129]))
r=B+c*12
C=int32(*_u8(a,uint32(r)))
if C!=1{goto f
}
D=int32(*_u8(a,uint32(r)+2))
if D!=1{goto p
}
f: *(*int32)(unsafe.Add(a,_consts[50]))=57
b:I=Fn14117(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s=27
q: *(*int32)(unsafe.Add(a,_consts[50]))=s
i:t= -1
r:m.G0=b+544
return t
h:i=0
j=g
goto j
a:return 0
k:n=l
goto d
l:if 0<=d{t=d
goto r
}
s=0-d
goto q
m:c=l1
goto c
n:c=l1
goto c
o:c=l1
goto c
p: *_i32(a,uint32(b)+540)=0
f=m.Gophper.Sock_getopt(m,c,int32(1),int32(21),b+520,int32(16),b+540)
a=m.M
if f!=0{goto s
}
K= *_i64(a,uint32(b)+520)
L= *_i64(a,uint32(b)+528)
if K|L!=0{goto b
}
G=Fn14117(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto d
}
goto b
s:if f==27{goto t
}
g: *(*int32)(unsafe.Add(a,_consts[50]))=f
goto b
t:E=Fn14117(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto g
goto g
}
func Fn14233(m*base.Module,l0 int32)int32{a:=m.M
var k,R,g,A,S,l,T,U,d,f,n,e,V,B,C,W int32
var o,b,X,Y,c,p,Z,aa,q,r,D,ab,E,F,G,s int32
var t,ac,u,H,h,v,w,I,ad,ae,af,J,K,ag,x,L int32
var y,z,N,O,i,P,ah,ai,aj,ak,Q int32
var j int64
_,_,_=W,X,aj
k=0
R=m.G0
g=R-4096
m.G0=g
A=Fn14234(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=Fn14064(m,A,67108864,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[50]))
Fn38023(m,A)
a=m.M
if l<0{Q=U
goto d
}
d=k
f=k
n=k
e:e=Fn14034(m,l,g,4096)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if e<=0{goto g
}
x=e+f
L=x+1
if uint32(n)<uint32(L){goto h
}
i=d
P=n
i:if e!=0{goto j
}
k:ah=0
*_u8(a,uint32(x+i))=uint8(ah)
d=i
f=x
n=P
goto e
a:return 0
d:m.G0=g+4096
return Q
l:ai= *(*int32)(unsafe.Add(a,_consts[49]))
aj=Fn37951(m,9722571,24,1,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:B= *(*int32)(unsafe.Add(a,_consts[50]))
if B==27{goto m
}
C=0
n:if C!=0{goto e
}
W=Fn14042(m,l)
a=m.M
if e!=0{goto o
}
o=0
p:if o!=0{goto b
}
if d==0{goto b
}
if f==0{goto b
}
b=d
q:X=9843598
Y=m.G0
c=Y-32
m.G0=c
p=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
if p!=0{goto r
}
s:aa=Fn37989(m,b,base.I32_extend8_s(p))
a=m.M
h=aa
c:m.G0=c+32
v=h-b
w=v+b
I=w+1
if v==0{goto t
}
ae=int32(*_u8(a,uint32(w-1)))
if ae!=13{goto u
}
J=v-1
K=0
*_u8(a,uint32(b+J))=uint8(K)
if J==K{goto f
}
v:Fn14232(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f:if uint32(I)<uint32(d+f){b=I
goto q
}
b:Fn38023(m,d)
a=m.M
Q=o
goto d
m:C=e
goto n
o:o=B
goto p
w:j=0
*_i64(a,uint32(c)+24)=j
*_i64(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
q=9843599
r=p
x:D=c+int32(uint32(r)>>3)&28
ab= *_i32(a,uint32(D))
E=1
*_i32(a,uint32(D))=int32(int64(ab)|int64(E<<(uint(r)%32)))
F=int32(*_u8(a,uint32(q)))
if F!=0{q=q+E
r=F
goto x
}
G=int32(*_u8(a,uint32(b)))
if G==0{h=b
goto c
}
s=b
t=G
y:ac= *_i32(a,uint32(c+int32(uint32(t)>>3)&28))
if int32(uint32(ac)>>(uint(t)%32))&1!=0{h=s
goto c
}
u=s+1
H=int32(*_u8(a,uint32(u)))
if H!=0{s=u
t=H
goto y
}
h=u
goto c
r:Z=int32(*(*uint8)(unsafe.Add(a,_consts[131])))
if Z!=0{goto w
}
goto s
t:ad=0
*_u8(a,uint32(b))=uint8(ad)
goto f
u:af=0
*_u8(a,uint32(w))=uint8(af)
goto v
h:y=1
z=L<<(uint(y)%32)
if uint32(z)<=uint32(y){goto z
}
N=z
A:O=Fn38025(m,d,N)
a=m.M
if O==0{goto l
}
i=O
P=z
goto i
z:N=y
goto A
j:base.MemoryCopy(m,i+f,g,e)
goto k
}
func Fn14299(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aj,h,ak,b,al,am,n,an,ao,o,p,q,ap,A,r,B int32
var aq,ar,C,D,as,s,at,E,au,av,F,G,H,aw,ax,ay int32
var az,t,aA,aB,aC,aD,aE,I,i,aF,aG,aH,e,J,j,c int32
var K,k,l,L,N,aI,O,P,Q,aJ,R,u,v,S,w,aK int32
var d,aL,T,g,U,V,x,W,X,Y,Z,aa,ab,ac,y,z int32
var f,ad,ae,af,ag,ah,ai,aM int32
aj=m.G0
h=aj-32
m.G0=h
Fn14300(m,h,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b=Fn11492(m,1,92)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+32)
n=Fn11492(m,am+1,20)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(h)+8)
o=0
p=ao
q=n
d:Fn11585(m,q,p,base.B2i32(o==0),1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
A=o+1
r= *_i32(a,uint32(l0)+32)
if uint32(A)<=uint32(r){o=A
p=p+16
q=q+20
goto d
}
if r==0{goto e
}
D=1
*_u8(a,uint32(b))=uint8(D)
as= *_i32(a,uint32(l0)+36)
s=4
at= *_i32(a,uint32(as+r<<(uint(s)%32)-s))
E=at&s
au= *_i32(a,uint32(l0)+8)
av=int32(*_u8(a,uint32(au)))
if av!=0{goto f
}
F=D
g:G=E<<12|F|256
H=E<<29>>31
h: *_i32(a,uint32(b)+4)=G
aw=Fn37997(m,l2)
a=m.M
ax= *(*int32)(unsafe.Add(a,_consts[132]))
ay=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,l2,aw,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+8)=ay
t= *_i32(a,uint32(l0)+12)
aA=int32(*_u8(a,uint32(t)))
if aA!=0{goto i
}
I=0
j: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+40)=I
*_i32(a,uint32(b)+56)=10101
i=n+20
*_i32(a,uint32(b)+28)=i
aF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=aF
aG= *(*int32)(unsafe.Add(a,_consts[133]))
*_i32(a,uint32(b)+60)=aG
aH= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+20)=aH+H
e=0
*_u8(a,uint32(b)+3)=uint8(e)
*_u16(a,uint32(b)+1)=uint16(e)
if i==e{goto b
}
J=12
j= *_i32(a,uint32(b)+20)
if uint32(J)<=uint32(j){goto k
}
c=j
l:if j==0{d=e
goto c
}
K= *_i32(a,uint32(b))
if j!=1{goto m
}
S=K
w=e
n:aK= *_i32(a,uint32(i+w*20)+8)
*_i32(a,uint32(b))=int32(int64(int32(uint32(aK)>>19)&192<<(uint(w<<1+2)%32))|int64(S))
d=c
c:aL=int32(*_u8(a,uint32(b)+5))
if aL&64==0{goto b
}
T= *_i32(a,uint32(i+d*20)+8)
if T&100663296==0{goto b
}
if 11<uint32(d){goto b
}
g=int32(uint32(T)>>19)&192
U= *_i32(a,uint32(b))
V=(0-c)&3
if V!=0{goto o
}
y=d
z=U
p:if 3<=uint32(c-9){goto q
}
ai=z
r: *_i32(a,uint32(b))=ai
b:Fn14303(m,b,l0)
a=m.M
aM=m.ExcPending
if aM==0{m.G0=h+32
return b
}
a:return 0
e:B=1
*_u8(a,uint32(b))=uint8(B)
aq= *_i32(a,uint32(l0)+8)
ar=int32(*_u8(a,uint32(aq)))
if ar!=0{goto s
}
C=B
t:G=C
H=0
goto h
s:C=8193
goto t
f:F=8193
goto g
i:aB=Fn37997(m,t)
a=m.M
aC= *(*int32)(unsafe.Add(a,_consts[132]))
aD=m.T0[aC].(func(*base.Module,int32,int32,int32)int32)(m,t,aB,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
I=aD
goto j
k:c=J
goto l
m:k=n+48
l=2
L=K
N=e
u:aI= *_i32(a,uint32(k-20))
O=19
P=192
Q=int32(int64(int32(uint32(aI)>>(uint(O)%32))&P<<(uint(l)%32))|int64(L))
*_i32(a,uint32(b))=Q
aJ= *_i32(a,uint32(k))
R=2
u=int32(int64(int32(uint32(aJ)>>(uint(O)%32))&P<<(uint(l+R)%32))|int64(Q))
*_i32(a,uint32(b))=u
v=N+R
if c&14!=v{k=k+40
l=l+4
L=u
N=v
goto u
}
if c&1==0{d=c
goto c
}
S=u
w=v
goto n
o:x=d<<1+2
W=d
X=U
Y=V
v:Z=1
aa=W+Z
ab=int32(int64(X)|int64(g<<(uint(x)%32)))
ac=Y-Z
if ac!=0{x=x+2
W=aa
X=ab
Y=ac
goto v
}
y=aa
z=ab
goto p
q:f=y<<1+8
ad=z
ae=y-12
w:af=4
ag=int32(int64(int32(int64(int32(int64(int32(int64(ad)|int64(g<<(uint(f-6)%32))))|int64(g<<(uint(f-af)%32))))|int64(g<<(uint(f-2)%32))))|int64(g<<(uint(f)%32)))
ah=ae+af
if ah!=0{f=f+8
ad=ag
ae=ah
goto w
}
ai=ag
goto r
}
func Fn14600(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,P,b,p,Q,q,r,R,s,t,S,T,e,U,u,v int32
var c,f,V,w,W,x,j,X,d,Y,g,k,y,h,l,z int32
var Z,aa,ab,A,B,C,D,n,E,ac,o,ad,ae,F,G,af int32
var ag,H,I,J,K,L,ah,ai,aj,N int32
var O int64
i=0
P=m.G0
b=P-16
m.G0=b
p= *_i32(a,uint32(l0)+916)
if uint32(p)<=127{goto f
}
q=i
g:if q==0{goto d
}
h:r= *_i32(a,uint32(l0)+916)
if uint32(r)<=127{goto i
}
s=0
j:if s!=0{goto d
}
t= *_i32(a,uint32(l0)+920)
if t!=0{goto k
}
e= -1
l: *_i32(a,uint32(l0)+916)=e
if uint32(e)<=127{goto m
}
u=0
n:if u!=0{goto h
}
d:v= *_i32(a,uint32(l0)+916)
O=0
*_i64(a,uint32(b)+8)=O
*_i64(a,uint32(b))=O
if v== -1{goto a
}
c=v
f=i
o:if uint32(c)<=127{goto p
}
w=0
q:if w!=0{goto a
}
switch c-10{case 0,3:goto a
default:}
*_u8(a,uint32(f+b))=uint8(c)
W= *_i32(a,uint32(l0)+916)
if W== -1{goto a
}
x= *_i32(a,uint32(l0)+920)
if x==0{goto r
}
j=Fn14467(m,x)
a=m.M
X=m.ExcPending
if X!=0{goto e
}
*_i32(a,uint32(l0)+916)=j
if j== -1{goto a
}
if uint32(f)<15{c=j
f=f+1
goto o
}
a:d= *_i32(a,uint32(l1)+24)
if d==0{goto b
}
Y= *_i32(a,uint32(d))
if Y==0{goto b
}
g=i
k=d+12
s:y= *_i32(a,uint32(d+g*48)+8)
if y==0{goto c
}
h=y
l=k
t:z=int32(*_i8(a,uint32(b)))
Z=Fn14713(m,z)
a=m.M
aa=int32(*_i8(a,uint32(h)))
ab=Fn14713(m,aa)
a=m.M
if Z==ab{goto u
}
F=b
G=h
v:af=int32(*_i8(a,uint32(F)))
ag=int32(*_i8(a,uint32(G)))
if ag<af{goto w
}
H= -1
x:I=H
y:if I!=0{goto z
}
*_i32(a,uint32(l2))=g
N=1
A:m.G0=b+16
return N
f:Q= *_i32(a,uint32(p<<2)+uint32(_consts[134]))
q=int32(uint32(Q)>>3)&1
goto g
i:R= *_i32(a,uint32(r<<2)+uint32(_consts[134]))
s=int32(uint32(R)>>4)&1
goto j
k:S=Fn14467(m,t)
a=m.M
T=m.ExcPending
if T==0{e=S
goto l
}
e:return 0
m:U= *_i32(a,uint32(e<<2)+uint32(_consts[134]))
u=int32(uint32(U)>>3)&1
goto n
p:V= *_i32(a,uint32(c<<2)+uint32(_consts[134]))
w=int32(uint32(V)>>3)&1
goto q
r: *_i32(a,uint32(l0)+916)= -1
goto a
b:ai= *_i32(a,uint32(l1)+8)
Fn14612(m,l0,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
N=0
goto A
c:K=48
L=g+1
ah= *_i32(a,uint32(d+L*K))
if ah!=0{g=L
k=k+K
goto s
}
goto b
u:A=b
B=h
C=z
B:if C&255==0{goto C
}
D=1
n=A+D
E=int32(*_i8(a,uint32(n)))
ac=Fn14713(m,E)
a=m.M
o=B+D
ad=int32(*_i8(a,uint32(o)))
ae=Fn14713(m,ad)
a=m.M
if ac==ae{A=n
B=o
C=E
goto B
}
F=n
G=o
goto v
C:I=0
goto y
w:H=1
goto x
z:J= *_i32(a,uint32(l))
if J!=0{h=J
l=l+4
goto t
}
goto c
goto c
}
func Fn14828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,aC,g,c,aD,I,J,K,L,aE,N,aF,aG,aH,x,h int32
var O,aI,aJ,P,aK,aL,Q,i,y,aM,d,R,j,S,k,z int32
var T,l,U,V,W,A,X,Y,n,o,Z,e,p,aa,ab,ac int32
var q,ad,ae,af,ag,B,C int32
var D,ah,ai,aj,ak,r,s,b,t,aN,al,E,aO,am,F,an int64
var aP,ao,ap,u,aq,ar,aQ,as,at,G,aR,v,aS,H,au,aT int64
var av,aU,aw,ax,ay,w,az,aA,aV,aB,aW int64
f=Fn14819(m,l0,l1,l2,l3,l4,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto e
}
if 4294967176<uint32(f){goto f
}
g=l2-f
c=l1+f
aD= *_i32(a,uint32(l0))
switch aD{case 0:C= -60
goto a
case 1:goto g
default:case 3:i=c
y=g
goto b
}
if uint32(g)<3{goto h
}
aK=0
*_u8(a,uint32(c)+2)=uint8(aK)
aL=1
*_u16(a,uint32(c))=uint16(aL)
Q=3
i=c+Q
y=g-Q
b:aM= *_i32(a,uint32(l0)+224)
if aM!=0{goto i
}
ag=i
j: *_i32(a,uint32(l0))=0
B=ag-c
if 4294967176<uint32(B){C=B
goto a
}
aB= *_i64(a,uint32(l0)+608)
if aB==0{goto c
}
aW= *_i64(a,uint32(l0)+616)
if aB==aW+1{goto c
}
return-72
e:return 0
f:return f
a:return C
g:if uint32(g)<18{goto k
}
I=0
J= *_i32(a,uint32(l0)+220)
if J!=0{goto l
}
K=I
m:L=0
aE= *_i32(a,uint32(l0)+224)
if L<aE{goto n
}
N=L
o:aF=K|N
aG=int32(*_u8(a,uint32(l0)+192))
aH= *_i32(a,uint32(l0)+188)
if aH==0{goto p
}
x=I
q:h=x+c
if J!=0{goto r
}
O=aG<<3-80
s: *_u8(a,uint32(h)+1)=uint8(O)
*_u8(a,uint32(h))=uint8(aF)
*_i32(a,uint32(l0))=2
aI=1
*_u16(a,uint32(h)+2)=uint16(aI)
aJ=0
*_u8(a,uint32(h)+4)=uint8(aJ)
P=5
i=h+P
y=g-x-P
goto b
k:return-70
l:K=32
goto m
n:N=4
goto o
p: *_i32(a,uint32(c))= -47205080
x=4
goto q
r:O=0
goto s
h:return-70
i:if uint32(y)<4{goto t
}
d=l0+632
D= *_i64(a,uint32(d))
if 32<=uint64(D){goto u
}
aN= *_i64(a,uint32(d)+24)
al=aN+2870177450012600261
v:R=l0+672
E=al+D
j=base.I32_wrap_i64(D)&31
if 8<=uint32(j){goto w
}
at=E
X=R
Y=j
x:G=at
n=X
o=Y
y:if uint32(o)<4{goto z
}
Z=4
aR=int64(*_u32(a,uint32(n)))
v=base.I64_rotl(aR*-7046029288634856825^G,int64(23))*-4417276706812531889+1609587929392839161
e=o-Z
p=n+Z
A:if e==0{w=v
goto d
}
if e&1==0{goto B
}
aa=1
aS=int64(*_u8(a,uint32(p)))
H=base.I64_rotl(aS*2870177450012600261^v,int64(11))* -7046029288634856825
ab=p+aa
ac=e-aa
C:if e==1{w=H
goto d
}
au=H
q=ab
ad=ac
D:aT=int64(*_u8(a,uint32(q+1)))
av=2870177450012600261
aU=int64(*_u8(a,uint32(q)))
aw=11
ax= -7046029288634856825
ay=base.I64_rotl(aT*av^base.I64_rotl(aU*av^au,aw)*ax,aw)*ax
ae=2
af=ad-ae
if af!=0{au=ay
q=q+ae
ad=af
goto D
}
w=ay
d:az=(int64(uint64(w)>>33)^w)* -4417276706812531889
aA=(int64(uint64(az)>>29)^az)*1609587929392839161
aV=int64(uint64(aA)>>32)^aA
*_u32(a,uint32(i))=uint32(aV)
ag=i+4
goto j
t:return-70
u:ah= *_i64(a,uint32(d)+16)
ai= *_i64(a,uint32(d)+8)
aj= *_i64(a,uint32(d)+24)
ak= *_i64(a,uint32(d)+32)
r= -4417276706812531889
s=31
b= -7046029288634856825
t=8796714831421723037
al=((((base.I64_rotl(ah,int64(7))+base.I64_rotl(ai,int64(1))+base.I64_rotl(aj,int64(12))+base.I64_rotl(ak,int64(18))^base.I64_rotl(ai*r,s)*b)*b-t^base.I64_rotl(ah*r,s)*b)*b-t^base.I64_rotl(aj*r,s)*b)*b-t^base.I64_rotl(ak*r,s)*b)*b-t
goto v
w:S=8
k=j-S
if k&S==0{goto E
}
F=E
z=R
T=j
F:if uint32(k)<8{G=F
n=z
o=k
goto y
}
an=F
l=z
U=T
G:aP= *_i64(a,uint32(l))
ao= -4417276706812531889
ap=31
u= -7046029288634856825
aq=27
ar=8796714831421723037
aQ= *_i64(a,uint32(l+8))
as=base.I64_rotl(base.I64_rotl(base.I64_rotl(aP*ao,ap)*u^an,aq)*u-ar^base.I64_rotl(aQ*ao,ap)*u,aq)*u-ar
V=16
W=l+V
A=U-V
if 7<uint32(A){an=as
l=W
U=A
goto G
}
at=as
X=W
Y=A
goto x
E:aO= *_i64(a,uint32(d)+40)
am= -7046029288634856825
F=base.I64_rotl(base.I64_rotl(aO*-4417276706812531889,int64(31))*am^E,int64(27))*am-8796714831421723037
z=l0+680
T=k
goto F
z:v=G
e=o
p=n
goto A
B:H=v
ab=p
ac=e
goto C
c:C=B+f
goto a
}
func Fn15248(m*base.Module,l0 int32){a:=m.M
var s,h,b,n,d,e,i,f,o,t,u,v,w,x,y,c int32
var z,A,B,C,D,E,j,g,F,p,G,H,I,J,K,L int32
var q,k,r,l,N,O,P int32
_,_,_=w,C,O
s= *_i32(a,uint32(l0)+212)
if 1<s{goto a
}
h=0
e:b= *_i32(a,uint32(l0)+36)
n= *_i32(a,uint32(b)+16)
d=n
e=h
i=n
g:f=int32(*_u8(a,uint32(d)))
if f==32{goto c
}
if 2<=uint32((f-9)&255){goto h
}
if f!=10{goto c
}
o=1
*_i32(a,uint32(b)+32)=o
t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=t+o
i:q=e+1
if q<e{goto j
}
k=q
k:r=1
l=d+r
N=int32(*_u8(a,uint32(l)))
if N!=0{d=l
e=k
i=i+r
goto g
}
*_i32(a,uint32(b)+16)=l
O=Fn15280(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
h=k
goto e
a:return
c:L= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=L+1
goto i
l: *_i32(a,uint32(b)+16)=d
if e<5{c=b
goto d
}
u=int32(*_u8(a,uint32(b)+52))
if u&64!=0{c=b
goto d
}
v= *_i32(a,uint32(b)+20)
if 249<v-i{c=b
goto d
}
w=Fn15280(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(l0)+36)
c=y
d:z=int32(*_u8(a,uint32(c)+52))
if z&64!=0{j=c
goto f
}
A= *_i32(a,uint32(c)+20)
B= *_i32(a,uint32(c)+16)
if 249<A-B{j=c
goto f
}
C=Fn15280(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l0)+36)
j=E
f:g= *_i32(a,uint32(j)+16)
F=int32(*_u8(a,uint32(g)))
if F!=60{goto a
}
p=int32(*_u8(a,uint32(g)+1))
if p!=33{goto m
}
H=int32(*_u8(a,uint32(g)+2))
if H!=45{goto a
}
I=int32(*_u8(a,uint32(g)+3))
if I!=45{goto a
}
Fn15220(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
n:K= *_i32(a,uint32(l0)+212)
if K<2{h=0
goto e
}
goto a
h:if f!=13{goto l
}
goto c
b:return
m:if p!=63{goto a
}
Fn15221(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto n
j:k=2147483647
goto k
}
func Fn15429(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,k,l,y,z,b,A,n,B,o,C,D,E,F,G,H int32
var I,p,J,c,q,r,s,g,t,h,K,u,v,i,w,L int32
var j,N,O,x,d,P int32
var e int64
f=0
if l0==f{goto i
}
if l1==0{d=f
goto b
}
if l2<=0{d=f
goto b
}
k= *_i32(a,uint32(l0)+4)
if 11<uint32(k){d=f
goto b
}
l=int32(1)<<(uint(k)%32)
if l&408==0{goto j
}
I= *_i32(a,uint32(l0)+40)
p=Fn15591(m,I,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p==0{goto k
}
c= *_i32(a,uint32(l0)+40)
if c==0{goto c
}
if c==l0+44{goto c
}
q= *_i32(a,uint32(l0)+32)
if q==0{j=c
goto d
}
r= *_i32(a,uint32(q)+80)
if r==0{j=c
goto d
}
s= -1
if c==0{i=s
goto e
}
g=r
l:if g==0{i=s
goto e
}
t= *_i32(a,uint32(g)+16)
if t!=0{goto m
}
f:v= *_i32(a,uint32(g)+20)
if v!=0{g=v
goto l
}
i=0
e:w=i
n:if w!=0{goto c
}
L= *_i32(a,uint32(l0)+40)
j=L
d:N= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[N].(func(*base.Module,int32))(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:x=0
*_i32(a,uint32(l0)+44)=x
*_i32(a,uint32(l0)+40)=p
d=x
b:return d
i:return 1
g:Fn15359(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return-1
j:if l&2054==0{d=f
goto b
}
y= *_i32(a,uint32(l0)+32)
z= *(*int32)(unsafe.Add(a,_consts[136]))
b=m.T0[z].(func(*base.Module,int32)int32)(m,60)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{d= -1
goto b
}
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
n=Fn15577(m,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+40)=n
if n==0{goto g
}
o=0
C= *(*int32)(unsafe.Add(a,_consts[137]))
if C==o{goto h
}
D= *(*int32)(unsafe.Add(a,_consts[138]))
if D==0{goto h
}
E= *(*int32)(unsafe.Add(a,_consts[138]))
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h: *_i32(a,uint32(b)+32)=y
G=Fn15399(m,l0,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto g
}
d=o
goto b
a:return 0
k:return-1
m:h=t
o:if uint32(c)<uint32(h+20){goto p
}
K= *_i32(a,uint32(h)+4)
if!(uint32(K)<uint32(c)){w=1
goto n
}
p:u= *_i32(a,uint32(h))
if u!=0{h=u
goto o
}
goto f
goto f
}
func Fn15530(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,U,b,B,j,V,C,c,k,f,W,X,D,l,q,r int32
var E,Y,F,g,G,H,Z,e,aa,ab,ac,s,t,u,I,ad int32
var J,h,ae,af,ag,K,ah,v,L,w,x,N,ai,O,n,y int32
var P,z,A,Q,aj,R,o,S,ak,T,p,al,am,d int32
_,_=W,al
i=0
U=m.G0
b=U-96
m.G0=b
if l1==i{d=i
goto a
}
if l1==0{goto g
}
B= *_i32(a,uint32(l1)+12)
if B==0{goto g
}
j=B
j:V= *_i32(a,uint32(j)+4)
if V==1{goto k
}
C= *_i32(a,uint32(j)+24)
if C!=0{j=C
goto j
}
g:c=0
l:if c!=0{goto m
}
n:f=0
*_i32(a,uint32(b))=f
W=Fn15486(m,l0,f,525,2,f,f,f,f,9726636,b)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
d=i
a:m.G0=b+96
return d
o:D= *_i32(a,uint32(l1)+44)
if D==0{goto p
}
l= *_i32(a,uint32(D)+8)
if l==0{goto q
}
if l==k{goto r
}
if l==0{goto s
}
if k==0{goto t
}
q=l
r=k
u:E=int32(*_u8(a,uint32(q)))
Y=int32(*_u8(a,uint32(r)))
if E!=Y{goto v
}
F=1
if E!=0{q=q+F
r=r+F
goto u
}
g=1
c:if g!=0{goto w
}
G= *_i32(a,uint32(c)+36)
if G==0{goto h
}
H= *_i32(a,uint32(G)+12)
if H==0{goto h
}
Z= *_i32(a,uint32(c)+8)
e=Fn15346(m,Z,H,b+32,50)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if e==0{goto x
}
ac= *_i32(a,uint32(l1)+44)
s= *_i32(a,uint32(ac)+8)
if s==e{goto y
}
if s==0{goto z
}
if e==0{goto A
}
t=s
u=e
B:I=int32(*_u8(a,uint32(t)))
ad=int32(*_u8(a,uint32(u)))
if I!=ad{goto C
}
J=1
if I!=0{t=t+J
u=u+J
goto B
}
h=1
d:if e==b+32{goto i
}
ae= *_i32(a,uint32(c)+8)
if e==ae{goto i
}
af= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[af].(func(*base.Module,int32))(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
i:K=1
if h==K{d=K
goto a
}
h:ah= *_i32(a,uint32(l1)+44)
v= *_i32(a,uint32(ah)+8)
L=9259183
if v==L{goto D
}
if v==0{goto E
}
w=v
x=L
F:N=int32(*_u8(a,uint32(w)))
ai=int32(*_u8(a,uint32(x)))
if N!=ai{goto G
}
O=1
if N!=0{w=w+O
x=x+O
goto F
}
n=1
e:if n!=0{goto H
}
I:S= *_i32(a,uint32(c)+8)
ak= *_i32(a,uint32(l1)+44)
T= *_i32(a,uint32(ak)+8)
p=0
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+20)=T
*_i32(a,uint32(b)+16)=S
al=Fn15486(m,l0,c,531,2,S,T,p,p,9827391,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
d=p
goto a
k:c=j
goto l
m:k= *_i32(a,uint32(c)+8)
if k!=0{goto o
}
goto n
b:return 0
p:d=1
goto a
q:d=1
goto a
r:g=1
goto c
s:g=0
goto c
t:g=0
goto c
v:g=0
goto c
w:d=1
goto a
x:Fn15483(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
d=i
goto a
y:h=1
goto d
z:h=0
goto d
A:h=0
goto d
C:h=0
goto d
D:n=1
goto e
E:n=0
goto e
G:n=0
goto e
H:y= *_i32(a,uint32(c)+8)
P=8792282
if y==P{goto J
}
if y==0{goto K
}
z=y
A=P
L:Q=int32(*_u8(a,uint32(z)))
aj=int32(*_u8(a,uint32(A)))
if Q!=aj{goto M
}
R=1
if Q!=0{z=z+R
A=A+R
goto L
}
o=1
f:if o!=0{d=1
goto a
}
goto I
J:o=1
goto f
K:o=0
goto f
M:o=0
goto f
}
func Fn15879(m*base.Module,l0 int32){a:=m.M
var c,j,y,z,d,k,A,B,l,b,n,o,C,p,D,e int32
var q,E,F,f,r,G,H,I,J,g,s,K,L,N,O,t int32
var h,u,P,Q,v,i,w,R,S,x,T,U,V int32
if l0!=0{goto e
}
f:return
e:c= *_i32(a,uint32(l0)+24)
if c==0{goto b
}
j= *_i32(a,uint32(c))
y= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j==0{goto b
}
d=j
g:k= *_i32(a,uint32(d))
A= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[A].(func(*base.Module,int32))(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k!=0{d=k
goto g
}
b:l= *_i32(a,uint32(l0)+68)
if l!=0{goto h
}
i:g= *_i32(a,uint32(l0)+116)
if g!=0{goto j
}
k:t= *_i32(a,uint32(l0)+92)
if t!=0{goto l
}
m:v= *_i32(a,uint32(l0)+96)
if v!=0{goto n
}
o:x= *_i32(a,uint32(l0)+108)
if x!=0{goto p
}
c:U= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V==0{goto f
}
a:return
h:b=l
q:n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+32)
if o!=0{goto r
}
s:p= *_i32(a,uint32(b)+36)
if p!=0{goto t
}
u:e= *_i32(a,uint32(b)+16)
if e==0{goto d
}
q= *_i32(a,uint32(e))
E= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[E].(func(*base.Module,int32))(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q==0{goto d
}
f=q
v:r= *_i32(a,uint32(f))
G= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[G].(func(*base.Module,int32))(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{f=r
goto v
}
d:I= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n!=0{b=n
goto q
}
goto i
r:Fn16058(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto s
t:Fn15766(m,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto u
j:s= *_i32(a,uint32(g))
if s!=0{goto w
}
x:N= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[N].(func(*base.Module,int32))(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto k
w:K= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[K].(func(*base.Module,int32))(m,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto x
l:h=t
y:u= *_i32(a,uint32(h))
P= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[P].(func(*base.Module,int32))(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u!=0{h=u
goto y
}
goto m
n:i=v
z:w= *_i32(a,uint32(i))
R= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[R].(func(*base.Module,int32))(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if w!=0{i=w
goto z
}
goto o
p:Fn15766(m,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
goto c
}
func Fn16204(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,A,B,C,b,k,D,l,E,F,n,G,g,o,p,H int32
var I,d,J,K,L,q,h,r,s,t,N,i,u,v,O,j int32
var w,x,P,Q,R,S,y,z,c,e,T int32
f=0
A=m.G0
B=m.G4
if A-B<65536{goto d
}
C=m.G0
m.G0=C-32
if l0==0{c=f
goto a
}
b= *_i32(a,uint32(l0)+12)
if b==0{c=f
goto a
}
k= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(k)+4)
if D!=1{c=f
goto a
}
if l1==0{goto e
}
j= *_i32(a,uint32(b)+120)
w= *_i32(a,uint32(b)+124)
if 0<w{goto f
}
if j!=0{goto g
}
y=b
h:z=0
*_i32(a,uint32(y)+120)=z
c=z
a:e=c
b:T=m.G0
m.G0=T+32
return e
d:base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(b)+120)
if l!=0{goto i
}
g=b
o=k
j:p=0
*_i32(a,uint32(g)+124)=p
H=Fn15431(m,o,g+120)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if H<0{goto k
}
q=24107632
h= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(h)+120)
if r==0{c=q
goto a
}
s= *_i32(a,uint32(h)+124)
t=r+s<<2
N= *_i32(a,uint32(t))
if N==0{c=q
goto a
}
i=t+4
u=s
l:v=u+1
O= *_i32(a,uint32(i))
if O!=0{i=i+4
u=v
goto l
}
*_i32(a,uint32(h)+124)=v
e=24107632
goto b
i:E= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[E].(func(*base.Module,int32))(m,l)
a=m.M
F=m.ExcPending
if F==0{n= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(n)+4)
g=n
o=G
goto j
}
c:return 0
k: *_i32(a,uint32(l0)+8)=15
d= *_i32(a,uint32(l0)+12)
if d==0{c=p
goto a
}
J= *_i32(a,uint32(d)+132)
K= *_i32(a,uint32(d)+128)
Fn15147(m,J,0,K,12,d+136)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
e=0
goto b
f:x=w-1
*_i32(a,uint32(b)+124)=x
P= *_i32(a,uint32(j+x<<2))
e=P
goto b
g:Q= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[Q].(func(*base.Module,int32))(m,j)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S= *_i32(a,uint32(l0)+12)
y=S
goto h
}
func Fn16208(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,c,o,p,q,h,i,e,d,r,s,t,u,b int32
var v,w,g,x,y,z,A,B int32
var j float64
var f int64
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
c=n-48
m.G0=c
if l0==0{goto b
}
if l1!=0{goto f
}
p= *_i32(a,uint32(l0)+20)
if p<0{goto g
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+68)
if 0<=i{goto h
}
*_i32(a,uint32(c)+16)=8871018
Fn16140(m,l0,13,9742251,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=c+48
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+32)=8536904
Fn16140(m,l0,12,9742251,c+32)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
g: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
h:j=base.F64_convert_i32_u(i)
e= *_i32(a,uint32(h)+200)
if e==0{goto c
}
d= *_i32(a,uint32(e)+4)
if d==0{goto c
}
*_f64(a,uint32(d)+16)=j
*_i32(a,uint32(d))=3
r= *_i32(a,uint32(d)+24)
*_i32(a,uint32(e)+4)=r
*_i32(a,uint32(d)+24)=0
s= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=s-1
Fn16145(m,l0,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
c:u= *(*int32)(unsafe.Add(a,_consts[136]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto i
}
*_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g!=0{goto j
}
d:Fn16145(m,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
i:f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
*_f64(a,uint32(b)+16)=j
*_i32(a,uint32(b))=3
Fn16145(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:x= *_i32(a,uint32(g)+132)
y= *_i32(a,uint32(g)+128)
Fn15147(m,x,0,y,12,g+136)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
goto d
}
func Fn16209(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,c,o,p,q,h,i,e,d,r,s,t,u,b int32
var v,w,g,x,y,z,A,B int32
var j float64
var f int64
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
c=n-48
m.G0=c
if l0==0{goto b
}
if l1!=0{goto f
}
p= *_i32(a,uint32(l0)+20)
if p<0{goto g
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+72)
if 0<=i{goto h
}
*_i32(a,uint32(c)+16)=8717336
Fn16140(m,l0,14,9742251,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=c+48
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+32)=8536904
Fn16140(m,l0,12,9742251,c+32)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
g: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
h:j=base.F64_convert_i32_u(i)
e= *_i32(a,uint32(h)+200)
if e==0{goto c
}
d= *_i32(a,uint32(e)+4)
if d==0{goto c
}
*_f64(a,uint32(d)+16)=j
*_i32(a,uint32(d))=3
r= *_i32(a,uint32(d)+24)
*_i32(a,uint32(e)+4)=r
*_i32(a,uint32(d)+24)=0
s= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=s-1
Fn16145(m,l0,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
c:u= *(*int32)(unsafe.Add(a,_consts[136]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto i
}
*_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g!=0{goto j
}
d:Fn16145(m,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
i:f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
*_f64(a,uint32(b)+16)=j
*_i32(a,uint32(b))=3
Fn16145(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:x= *_i32(a,uint32(g)+132)
y= *_i32(a,uint32(g)+128)
Fn15147(m,x,0,y,12,g+136)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
goto d
}
func Fn16698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,j,t,b,u,v,w,x,y,z,d,k,l,A int32
var B,C,D,n,E,F,G,e,o,H,g,f,p,h,I,J int32
var K,L,N,O,c,i,P int32
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
j=int32(*_u8(a,uint32(l1)))
t= *_i32(a,uint32(l0)+2604)
if t!=0{goto g
}
h:b=1
u=Fn18870(m,l2,base.I64_extend_i32_u(j)&255,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto i
}
z= *_i32(a,uint32(l3)+8)
d=z+1
*_i32(a,uint32(l3)+8)=d
k= *_i32(a,uint32(l0)+2500)
if uint32(k)<=uint32(d){c=b
goto b
}
l= *_i32(a,uint32(l0)+2676)
if l!=0{goto j
}
n= *_i32(a,uint32(l0)+2512)
if n==0{goto k
}
l:F=int32(*_u8(a,uint32(l1)))
switch F-21{case 0,1:goto m
case 2:e=n
goto c
default:c=b
}
b:i=c
d:P=m.G0
m.G0=P+32
return i
f:base.Wasm_trap_unreachable()
for{}
g:if j&255!=21{c=1
goto b
}
goto h
a:return 0
i:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9129127,340,8859022)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
goto d
e:if f==0{c=b
goto b
}
p=k-d
if uint32(f)<uint32(p){goto n
}
h=p
o:I=Fn18871(m,l2,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto p
}
O= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=O+h
c=b
goto b
j:A= *_i32(a,uint32(l0)+2660)
B=int32(*_u8(a,uint32(l1)))
C=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,A,B,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=C
goto e
k:E= *_i32(a,uint32(l0)+2516)
if E==0{c=b
goto b
}
goto l
c:if e==0{c=b
goto b
}
o=e-1
if e&o==0{goto q
}
H=base.I32_rem_u_s(d,e)
g=H
r:if g==0{c=b
goto b
}
f=e-g
goto e
m:G= *_i32(a,uint32(l0)+2516)
e=G
goto c
q:g=o&d
goto r
n:h=f
goto o
p:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9129127,403,8859022)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=0
goto d
}
func Fn17289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,g,t,X,Y,u,Z,aa,h,v,ab,ac,w,ad,ae,x int64
var n,o,p,af,ag,y,q,z,ah,ai,A,aj,B,ak,C,D int64
var r int64
var b,c,E,i,F,G,H,I,J,K,L,N,j,d,k,e int32
var O,P,Q,R,f,l,S,T,U,V,W int32
s=0
if l2<=0{goto b
}
if 4<=uint32(l2){goto c
}
d=l0
k=l1
e=l2
o=s
d:p=base.I64_extend_i32_u(l3)
if e&1!=0{goto e
}
P=d
Q=k
q=o
R=e
f:if e==1{r=q
goto a
}
f=P
l=Q
z=q
S=R
g:ah=int64(*_u32(a,uint32(f)))
ai=int64(*_u32(a,uint32(l)))
A=z+ah+ai*p
*_u32(a,uint32(f))=uint32(A)
T=4
U=f+T
aj=int64(*_u32(a,uint32(U)))
B=32
ak=int64(*_u32(a,uint32(l+T)))
C=aj+int64(uint64(A)>>(uint(B)%64))+ak*p
*_u32(a,uint32(U))=uint32(C)
D=int64(uint64(C)>>(uint(B)%64))
V=8
W=S-2
if W!=0{f=f+V
l=l+V
z=D
S=W
goto g
}
r=D
a:return base.I32_wrap_i64(r)
b:return 0
c:g=base.I64_extend_i32_u(l3)
b=l0
c=l1
E=l2
t=s
h:X=int64(*_u32(a,uint32(b)))
Y=int64(*_u32(a,uint32(c)))
u=t+X+Y*g
*_u32(a,uint32(b))=uint32(u)
i=4
F=b+i
Z=int64(*_u32(a,uint32(F)))
aa=int64(*_u32(a,uint32(c+i)))
h=32
v=Z+aa*g+int64(uint64(u)>>(uint(h)%64))
*_u32(a,uint32(F))=uint32(v)
G=8
H=b+G
ab=int64(*_u32(a,uint32(H)))
ac=int64(*_u32(a,uint32(c+G)))
w=ab+ac*g+int64(uint64(v)>>(uint(h)%64))
*_u32(a,uint32(H))=uint32(w)
I=12
J=b+I
ad=int64(*_u32(a,uint32(J)))
ae=int64(*_u32(a,uint32(c+I)))
x=ad+ae*g+int64(uint64(w)>>(uint(h)%64))
*_u32(a,uint32(J))=uint32(x)
n=int64(uint64(x)>>(uint(h)%64))
K=16
L=b+K
N=c+K
j=E-i
if uint32(i)<=uint32(j){b=L
c=N
E=j
t=n
goto h
}
if j==0{r=n
goto a
}
d=L
k=N
e=j
o=n
goto d
e:af=int64(*_u32(a,uint32(d)))
ag=int64(*_u32(a,uint32(k)))
y=o+af+ag*p
*_u32(a,uint32(d))=uint32(y)
O=4
P=d+O
Q=k+O
q=int64(uint64(y)>>32)
R=e-1
goto f
}
func Fn17495(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,r,s,e,t,f,g,u,h,i,j,c,v,k int32
var l,w,x,y,z,A,B,C,D,d int32
var E,n,F,G,o,H int64
p=m.G0
b=p-176
m.G0=b
q=Fn17490(m,b+128,l1)
a=m.M
if q==0{goto d
}
t= *_i32(a,uint32(l1)+4)
if t!=24{goto a
}
f= *_i32(a,uint32(l1))
if f<16{goto a
}
g= *_i32(a,uint32(l1)+8)
u=int32(*_u8(a,uint32(g)+14))
if u!=46{goto a
}
h=15
i=f-h
j=g+h
c=0
e:v=int32(*_i8(a,uint32(c+j)))
if base.B2i32(uint32(v-48)<10)==0{goto f
}
k=c+1
if i!=k{c=k
goto e
}
l=i
g: *_i32(a,uint32(b+116))=l
*_i32(a,uint32(b+120))=j
w= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b+124))=w+1900
E= *_i64(a,uint32(b)+136)
n=32
*_i64(a,uint32(b)+100)=base.I64_rotl(E,n)
F= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+108)=base.I64_rotl(F,n)
x= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+96)=x<<2+24146832
y=Fn17237(m,l0,9190670,b+96)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=base.B2i32(0<y)
c:m.G0=b+176
return d
d:r=Fn17210(m,l0,8884296,14)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto h
}
e=0
i:d=e
goto c
b:return 0
h:e= -1
goto i
a:A= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b+52))=A+1900
G= *_i64(a,uint32(b)+136)
o=32
*_i64(a,uint32(b)+36)=base.I64_rotl(G,o)
H= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+44)=base.I64_rotl(H,o)
B= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+32)=B<<2+24146832
C=Fn17237(m,l0,9190704,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d=base.B2i32(0<C)
goto c
f:if c==0{goto a
}
l=c
goto g
}
func Fn17933(m*base.Module)int32{a:=m.M
var i,b,w,j,x,k,c,g,l,n,o,y,p,z,h,q int32
var d,r,A,B,s,C,D,t,u,e,E,v,f int32
i=0
b=Fn17915(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{f=i
goto b
}
j= *_i32(a,uint32(b)+576)
x= *_i32(a,uint32(b)+580)
if j==x{f=i
goto b
}
k=j
c:c=k<<2
g=b- -64+c
l= *_i32(a,uint32(g))
if l==0{goto d
}
v=1
*_i32(a,uint32(g))=l-v
f=v
b:return f
a:return 0
d:n=c+(b+192)
o=c+(b+320)
y=int32(*_u8(a,uint32(o)))
if y&1!=0{goto e
}
h=0
*_i32(a,uint32(n))=h
*_i32(a,uint32(c+(b+256)))=h
q=h
f: *_i32(a,uint32(o))=q
g:d=0
*_i32(a,uint32(g))=d
*_i32(a,uint32(c+b))=d
*_i32(a,uint32(c+(b+128)))=d
*_i32(a,uint32(c+(b+448)))= -1
r=c+(b+384)
A= *_i32(a,uint32(r))
Fn18829(m,A,8835466,109)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(r))=0
s=c+(b+512)
C= *_i32(a,uint32(s))
Fn18829(m,C,8835466,111)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
t=0
*_i32(a,uint32(s))=t
u= *_i32(a,uint32(b)+576)
if u<=t{goto h
}
e=u-1
i: *_i32(a,uint32(b)+576)=e
E= *_i32(a,uint32(b)+580)
if E!=e{k=e
goto c
}
f=d
goto b
e:p= *_i32(a,uint32(n))
if p==0{goto g
}
z=0
*_u8(a,uint32(p))=uint8(z)
q=1
goto f
h:e=15
goto i
}
func Fn18273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,c,p,q,r,s,g,t,h,e,u,f,v,w,x int32
var i,y,z,A,B,j,C,D,E,F,G,H,k,I,J,K int32
var l,n,L,N,d int32
var O,P,Q,R,S,T,U int64
o=m.G0
b=o-80
m.G0=b
c= *_i32(a,uint32(l1)+12)
O= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=O
P= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+32)=P
Q= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+40)=Q
R= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+48)=R
S= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+56)=S
T= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+64)=T
U= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+72)=U
*_i32(a,uint32(b)+20)=0
p=Fn18269(m,b+16,b+12,b+24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
h=1
e=b+24
u= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=u|h
f=Fn17700(m,e,b+20)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f<=0{goto d
}
A=Fn19055(m,408)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(b)+12)
D= *_i32(a,uint32(b)+20)
E=Fn17072(m,l0,A,j,C,D,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{d=h
goto b
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9128758,192,8973035)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=0
Fn17930(m,16,524301,k,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+20)
Fn18831(m,J,f,9128758,193)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=j
e:n=0
if l!=16{d=n
goto b
}
L= *_i32(a,uint32(b)+12)
Fn17052(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=n
b:m.G0=b+80
return d
a:return 0
c:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128758,171,8973035)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,16,142,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=0
goto b
d:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9128758,186,8973035)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,16,524304,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+16)
l=z
goto e
}
func Fn18484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var u,b,g,v,h,w,n,o,p,i,x,j,y,z,c,d int32
var q,A,f,B,e,r,C,s,D,k,E,F,G,H,l int32
var I,J,K,L,N,O,t,P,Q int64
u=m.G0
b=u-144
m.G0=b
*_i32(a,uint32(b)+140)=l4
g=Fn18080(m,l5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
if l0!=0{goto c
}
o=h
p=9844351
d:i=Fn18405(m,l8,9405296,l9)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i==0{l=h
goto b
}
j=Fn18401(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18407(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j==0{l=h
goto b
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=o
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8547355
d=b+12
if l2|l3!=0{goto e
}
q=9844351
f: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l3
*_i32(a,uint32(d)+8)=q
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8498039
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=A
I= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=I
J= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=J
f=b+12
*_i64(a,uint32(f)+12)= -4294967292
*_i32(a,uint32(f)+8)=b+140
*_i32(a,uint32(f)+4)=1
*_i32(a,uint32(f))=8658652
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=B
K= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=K
L= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=L
e=b+12
r=0
if g==r{s=r
goto g
}
C=Fn37997(m,g)
a=m.M
s=C
g: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=s
*_i32(a,uint32(e)+8)=g
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8464842
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=D
N= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=N
O= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=O
k=b+12
*_i32(a,uint32(k)+16)=0
t=0
*_i64(a,uint32(k)+8)=t
*_i64(a,uint32(k))=t
E= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=E
P= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=P
Q= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=Q
F=Fn18403(m,j,l7,l6,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18402(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=base.B2i32(F==1)
b:m.G0=b+144
return l
a:return 0
c:if l1!= -1{goto h
}
w=Fn37997(m,l0)
a=m.M
n=w
i:o=n
p=l0
goto d
h:n=l1
goto i
e:q=l2
goto f
}
func Fn18494(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,c,g,b,h,i,Q,s,t,R,S,T,u,v,U,w int32
var V,x,d,j,W,k,X,y,z,Y,A,Z,B,aa,e,l int32
var ab,n,ac,C,D,ad,E,ae,F,G,H,I,af,J,K,f int32
var o,ag,p,ah,L,N,ai,O,P,q int32
r=0
c=r
g=r
f:b=l1+c
h= *_i32(a,uint32(b+4))
i= -1
Q=base.B2i32(h==i)
s= *_i32(a,uint32(b+8))
if Q==base.B2i32(s!=i){goto a
}
t= *_i32(a,uint32(b+12))
if t!= -1{goto g
}
h:if h==i{goto c
}
S= *_i32(a,uint32(l0)+4)
if S==h{goto c
}
T= *_i32(a,uint32(l0)+8)
if T!=s{goto a
}
c:u=l1+g*40
v= *_i32(a,uint32(l0)+16)
if v!=0{goto i
}
w= *_i32(a,uint32(l0)+20)
if w!=0{goto j
}
H= *_i32(a,uint32(l0)+28)
if H==0{goto k
}
I= *_i32(a,uint32(b))
if I!=0{goto l
}
d:J=l1+c
K= *_i32(a,uint32(J+28))
if K==0{goto m
}
f=H
o=K
n:ag=int32(*_i8(a,uint32(f)))
p=Fn18778(m,ag)
a=m.M
ah=int32(*_i8(a,uint32(o)))
L=Fn18778(m,ah)
a=m.M
if p!=L{O=L
goto o
}
N=1
ai=int32(*_u8(a,uint32(f)))
if ai!=0{f=f+N
o=o+N
goto n
}
O=p
o:if p-O==0{q=u
goto b
}
a:P=c+40
if l2*40!=P{c=P
g=g+1
goto f
}
return 0
b:return q
m:q=J
goto b
g:R= *_i32(a,uint32(l0)+12)
if R&t==0{goto a
}
goto h
i:U= *_i32(a,uint32(b+16))
if v!=U{goto a
}
q=u
goto b
j:V= *_i32(a,uint32(b))
switch V{case 0,2:default:goto a
}
x= *_i32(a,uint32(b+20))
if x==0{goto e
}
d=w
j=x
p:W=int32(*_i8(a,uint32(d)))
k=Fn18778(m,W)
a=m.M
X=int32(*_i8(a,uint32(j)))
y=Fn18778(m,X)
a=m.M
if k!=y{A=y
goto q
}
z=1
Y=int32(*_u8(a,uint32(d)))
if Y!=0{d=d+z
j=j+z
goto p
}
A=k
q:if k-A!=0{goto e
}
Z= *_i32(a,uint32(l0)+20)
F=0
G=Z
r: *_i32(a,uint32(l0)+24)=F
*_i32(a,uint32(l0)+20)=G
return b
e:B= *_i32(a,uint32(l1+c+24))
if B==0{goto a
}
aa= *_i32(a,uint32(l0)+24)
e=aa
l=B
s:ab=int32(*_i8(a,uint32(e)))
n=Fn18778(m,ab)
a=m.M
ac=int32(*_i8(a,uint32(l)))
C=Fn18778(m,ac)
a=m.M
if n!=C{E=C
goto t
}
D=1
ad=int32(*_u8(a,uint32(e)))
if ad!=0{e=e+D
l=l+D
goto s
}
E=n
t:if n-E!=0{goto a
}
ae= *_i32(a,uint32(l0)+24)
F=ae
G=0
goto r
k:return 0
l:af= *_i32(a,uint32(l0))
if af!=I{goto a
}
goto d
goto d
}
func Fn18760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,d,q,r,H,I,J,K,L,e,f,g,N,s,O,P int32
var Q,b,t,R,u,S,v,w,h,T,i,j,k,x,y,z int32
var l,A,n,o,c int32
var B,U,C,p,V,W,D,E,X,F int64
G=m.G0
d=G-16
m.G0=d
q=l0+36
r= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(l0)+8)
B=m.T0[H].(func(*base.Module,int32)int64)(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
J= *_i32(a,uint32(l0)+24)
if J==0{goto e
}
L= *_i32(a,uint32(q))
e=L
f:U= *_i64(a,uint32(e)+8)
C=B&U
p=C
g:f=base.I32_wrap_i64(p)<<6
g=3
h:N= *_i32(a,uint32(e))
s=N+f+8
O= *_i32(a,uint32(l0)+24)
if O==0{goto i
}
Q= *_i32(a,uint32(s))
b=Q
j:if b==0{goto k
}
R= *_i32(a,uint32(e))
u=R+f
S= *_i32(a,uint32(l0)+24)
if S==0{goto l
}
D= *_i64(a,uint32(u))
*_i64(a,uint32(d)+8)=D
E=D
m:if E==B{goto n
}
o:if g!=0{goto b
}
o=0
if r==o{c=o
goto a
}
X= *_i64(a,uint32(e)+8)
F=X&(p+1)
if F!=C{p=F
goto g
}
c=o
a:m.G0=d+16
return c
d:return 0
e:K= *_i32(a,uint32(q))
e=K
goto f
b:f=f+16
g=g-1
goto h
i:P= *_i32(a,uint32(s))
b=P
goto j
k:t=0
if r!=0{c=t
goto a
}
if g==0{c=t
goto a
}
goto b
l:V= *_i64(a,uint32(u))
*_i64(a,uint32(d+8))=V
W= *_i64(a,uint32(d)+8)
E=W
goto m
n:v= *_i32(a,uint32(b)+16)
if v==0{c=b
goto a
}
w= *_i32(a,uint32(l1)+8)
if w==0{c=b
goto a
}
h= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(l1))
if h!=T{c=b
goto a
}
i=0
if h==i{n=i
goto c
}
j=v
k=w
x=h
p:y=int32(*_u8(a,uint32(j)))
z=int32(*_u8(a,uint32(k)))
if y==z{goto q
}
n=y-z
c:if n==0{c=b
goto a
}
goto o
q:l=1
A=x-l
if A!=0{j=j+l
k=k+l
x=A
goto p
}
n=i
goto c
}
func Fn19119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,q,b,h,r,s,t,u,v,e,w,x,f,y,g int32
var z,i,A,B,c,C,D,E,F,G,H,j,k,I,J,K int32
var L,N,l,O,n,P,Q,R,d int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-1104
m.G0=b
h= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+1100)=h
r= *_i32(a,uint32(l0))
if r==0{goto e
}
if l3==0{goto f
}
u=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,1024,0,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=u
g:if e<0{goto h
}
g=0
z= *_i32(a,uint32(l0))
i=l0+4
A=Fn19113(m,z,24267732,i,b,e,b+1024)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=g
goto b
}
c=Fn18029(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{d=g
goto b
}
D= *_i32(a,uint32(l0))
E=Fn18042(m,c,D,b+1024,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto c
}
G=Fn18037(m,c,l1,b+1100,l1,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto c
}
j= *_i32(a,uint32(b)+1100)
*_i32(a,uint32(l2))=j
k=Fn18040(m,c,j+l1,b+1100)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{goto c
}
J= *_i32(a,uint32(l2))
K= *_i32(a,uint32(b)+1100)
*_i32(a,uint32(l2))=J+K
n=k
i:Fn18030(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18832(m,b,1024)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18832(m,b+1024,64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=n
b:m.G0=b+1104
return d
d:base.Wasm_trap_unreachable()
for{}
e:d=1
goto b
f:s=Fn19114(m,b,1024,0,l4)
a=m.M
t=m.ExcPending
if t==0{e=s
goto g
}
a:return 0
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9133923,467,8677548)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=0
Fn17930(m,9,104,f,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=f
goto b
c:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133923,494,8677548)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,9,101,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=g
goto i
}
func Fn19242(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,t,c,d,u,v,w,x,y,z,A,B,C,D,h int32
var i,E,j,k,F,G,H,I,l,f,n,J,o,p,e int32
var g,q,K,r int64
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l0))
c=t-1
g=0
d:d=c+1
u=int32(*_i8(a,uint32(d)))
if base.B2i32(uint32(u-48)<10)==0{goto e
}
q=int64(*_i8(a,uint32(d)))
K=base.I64_div_u_s(-9223372036854775761-q,int64(10))
if K<g{goto f
}
r=g*10+q-48
D=int32(*_i8(a,uint32(c+2)))
if uint32(D-48)<10{c=d
g=r
goto d
}
h=c+2
i=int32(*_i8(a,uint32(h)))
if uint32(i)<=127{goto g
}
j=0
h:if j!=0{goto b
}
k=int32(*_u8(a,uint32(h)))
if k==0{goto b
}
if k==44{goto b
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9131281,116,8679238)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=H
Fn17930(m,55,105,8607280,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=0
c:m.G0=b+48
return e
e:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131281,103,8679238)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=x
Fn17930(m,55,105,8607280,b)
a=m.M
y=m.ExcPending
if y==0{e=0
goto c
}
a:return 0
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9131281,109,8679238)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=B
Fn17930(m,55,108,8529449,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
goto c
b:l=d
i:f=l+1
n=int32(*_i8(a,uint32(f)))
if uint32(n)<=127{goto j
}
o=0
k:if o!=0{l=f
goto i
}
*_i32(a,uint32(l0))=f
p=1
*_i32(a,uint32(l1)+4)=p
*_i64(a,uint32(l1)+16)=r
e=p
goto c
g:E=int32(*_u16(a,uint32(i<<1)+uint32(_consts[139])))
j=base.B2i32(8&E!=0)
goto h
j:J=int32(*_u16(a,uint32(n<<1)+uint32(_consts[139])))
o=base.B2i32(8&J!=0)
goto k
}
func Fn19327(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,b,f,n,o,p,q,d,r,h,s,t,u,v,w,x int32
var y,z,A,B,C,e,i,D,g,E,F,j,G,H,I,J int32
var K,c int32
var k,L,N int64
l=m.G0
b=l-224
m.G0=b
*_i32(a,uint32(b)+216)=l4
*_i32(a,uint32(b)+220)=l3
f= *_i32(a,uint32(l0)+12)
n=Fn19387(m,f,b+212)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<=0{goto f
}
p= *_i32(a,uint32(b)+212)
if p!=6{goto g
}
q= *_i32(a,uint32(f)+16)
if q==0{goto h
}
e=b+32
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=128
*_i32(a,uint32(e)+8)=b+80
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=9021160
i=b+12
*_i32(a,uint32(i)+16)=0
k=0
*_i64(a,uint32(i)+8)=k
*_i64(a,uint32(i))=k
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=D
L= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=L
N= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=N
g=0
E=Fn18630(m,f,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<=0{c=g
goto b
}
j= *_i32(a,uint32(b)+48)
if j==0{c=g
goto b
}
if l3!=0{goto i
}
j:if l4!=0{goto k
}
c:c=3
b:m.G0=b+224
return c
a:return 0
f:c=0
goto b
g:c=2
goto b
d:Fn17052(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=0
goto b
h:d=Fn19307(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{c=0
goto b
}
if l4==0{goto e
}
h=Fn17050(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h==0{goto d
}
t=Fn19055(m,912)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn17141(m,l4,t,16,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto e
}
Fn17052(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17052(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
goto b
e:z=Fn19055(m,912)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn17141(m,l3,z,16,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto d
}
c=3
goto b
i: *_i32(a,uint32(b)+12)=b+80
G=Fn17138(m,b+220,b+12,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{c=g
goto b
}
goto j
k: *_i32(a,uint32(b)+12)=b+80
I=Fn17138(m,b+216,b+12,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{c=g
goto b
}
goto c
goto c
}
func Fn19917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,D,E,F,k,G,l,H,I,n,g,J,c,K,L,N int32
var o,O,p,P,Q,q,r,s,R,h,t,d,u,S,e,v int32
var w,T,U,x,V,y,i,W,X,j,Y,z,A,f,Z,B int32
var aa,C int32
if l1!=0{goto f
}
h=l2
g:if h!=0{d=h
goto b
}
t=0
z=t
A=t
h:f= *_i32(a,uint32(l0)+20)
if l1==0{goto c
}
Z= *_i32(a,uint32(f)+24)
if Z!=0{goto c
}
*_i32(a,uint32(f)+24)=l1
c:B=1
aa= *_i32(a,uint32(f)+28)
if aa|(A^B)!=0{C=B
goto d
}
*_i32(a,uint32(f)+28)=z
return 1
d:return C
b:u=1
S=m.G0
e=S-32
m.G0=e
v=d-u
if uint32(v)<8{i=v
goto e
}
w= *(*int32)(unsafe.Add(a,_consts[140]))
if w==0{i= -1
goto e
}
*_i32(a,uint32(e)+8)=d
Fn19455(m,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[140]))
x=Fn19446(m,U,e+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x<0{goto i
}
y=x+8
j:i=y
e:m.G0=e+32
if i!= -1{z=d
A=u
goto h
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9118514,2900,8498328)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=0
Fn17930(m,11,120,j,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
C=j
goto d
f:b=Fn19718(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b== -1{goto k
}
l=0
if l<=b{goto l
}
n=l
m:g=n
n:J= *_i32(a,uint32(g)+4)
if J==0{goto o
}
s=g
p:if l2!=0{d=l2
goto b
}
R= *_i32(a,uint32(s)+4)
h=R
goto g
a:return 0
k:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9118514,2881,8498328)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=0
Fn17930(m,11,121,k,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
l:if!(uint32(b)<=9){H= *(*int32)(unsafe.Add(a,_consts[141]))
I=Fn19453(m,H,b-10)
a=m.M
n=I
goto m
}
g=b*28+27911664
goto n
o:c=Fn19718(m,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c== -1{goto q
}
p=0
if p<=c{goto r
}
q=p
s:r=q
t:s=r
goto p
q:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118514,2888,8498328)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=0
Fn17930(m,11,121,o,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
r:if!(uint32(c)<=9){P= *(*int32)(unsafe.Add(a,_consts[141]))
Q=Fn19453(m,P,c-10)
a=m.M
q=Q
goto s
}
r=c*28+27911664
goto t
i:y= -1
goto j
}
func Fn20659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,A,b,n,B,C,o,p,e,f,g,h,D,E,F,G int32
var H,I,q,d,c,r,J,K,s,i,L,N,t,u,v,O int32
var w,j,x,y,z,k int32
var P,Q,R,S int64
l=0
A=m.G0
b=A-224
m.G0=b
P= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=P
Q= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=Q
R= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=R
S= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=S
n= *_i32(a,uint32(l3)+4)
if n==l{goto f
}
B= *_i32(a,uint32(l3))
C= *_i32(a,uint32(l3)+8)
o=C
p=n
e=B
f=l
g:if o==0{goto h
}
g=e
h=0
i: *_u8(a,uint32(b)+32)=uint8(h)
*_u8(a,uint32(b)+33)=uint8(f)
D=Fn17987(m,l0,l1,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=1{goto b
}
F=Fn17992(m,l0,b,34)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=1{goto b
}
H=Fn17997(m,l0,b+48,168)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=1{goto b
}
q=0
d=q
c=q
c:r=b+48+d
J=int32(*_u8(a,uint32(r)+2))
K=int32(*_u16(a,uint32(r)))
s=J&127<<16|K
*_i32(a,uint32(g+c<<2))=s
if uint32(s)<=8380416{goto j
}
i=c
k:if uint32(d)<165{d=d+3
c=i
goto c
}
L=Fn17997(m,l0,b+48,168)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{d=0
c=i
goto c
}
b:k=0
d:m.G0=b+224
return k
f:k=1
goto d
l:k=y
goto d
e:y=1
z=f+y
if uint32(z)<uint32(j){o=w
p=j
e=x
f=z
goto g
}
goto l
h:w=0
j=p
x=e
goto e
m:O= *_i32(a,uint32(l3)+4)
w=v
j=O
x=t
goto e
n:t=g+1024
u=h+1
v= *_i32(a,uint32(l3)+8)
if uint32(u)<uint32(v){g=t
h=u
goto i
}
goto m
a:return 0
j:if 254<c{goto n
}
i=c+1
goto k
}
func Fn20903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,g,j,k,f,l,n,e,o,p,q,r,s,t,u int32
var v,w,x,y,z,h,A,i,B,C,D,E,F,G,H,I int32
var J,c int32
d=m.G0
b=d+ -64
m.G0=b
if l1!=0{goto d
}
g=0
e:if g==0{goto f
}
n= *_i32(a,uint32(l1)+144)
e= *_i32(a,uint32(n))
o= *_i32(a,uint32(l1)+128)
if o==0{goto g
}
if l2&1!=0{goto h
}
if l2&2==0{goto c
}
*_i32(a,uint32(b)+16)=e
y=Fn17237(m,l0,9791334,d+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<y{goto c
}
c=0
b:m.G0=b- -64
return c
d:g=l0
goto e
f:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118904,492,8450500)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
l=m.ExcPending
if l==0{c=f
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9118904,498,8450500)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,128,8954125,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
goto b
c:F= *_i32(a,uint32(l1)+128)
G= *_i32(a,uint32(l1)+144)
H= *_i32(a,uint32(G)+12)
I=Fn18104(m,l0,9362091,F,H<<1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=base.B2i32(I!=0)
goto b
i:h=0
A= *_i32(a,uint32(l1)+140)
if A!=0{goto j
}
i=h
k:B= *_i32(a,uint32(l1)+144)
C= *_i32(a,uint32(B)+12)
D=Fn18104(m,l0,9360579,i,C<<2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{c=h
goto b
}
goto c
h:s= *_i32(a,uint32(l1)+140)
if s==0{goto l
}
*_i32(a,uint32(b)+48)=e
w=Fn17237(m,l0,9791314,d+-16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<w{goto i
}
c=0
goto b
l:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9118904,505,8450500)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+32)=e
Fn17930(m,57,128,8954125,d+-32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
goto b
j:i=l1
goto k
}
func Fn21563(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,A,j,s,c,b,h,i,k,l,B,C,t,u,D,p int32
var v,E,F,G,n,o,d,e,w,x,q,y,H,I,J,K int32
var r,z,L,N,O,P,f int32
g=0
A=m.G0
j=A-16
m.G0=j
if l0==g{goto e
}
if l1==0{goto c
}
s= *_i32(a,uint32(l1))
if s==0{goto c
}
c=l1
b=s
h=g
i=g
k=g
l=g
j:B=int32(*_u8(a,uint32(b)))
switch B-100{case 0:goto k
default:n=h
o=i
d=k
e=l
case 9:goto l
}
d:w=c+20
x= *_i32(a,uint32(w))
if x!=0{c=w
b=x
h=n
i=o
k=d
l=e
goto j
}
if e!=0{goto m
}
f:if d==0{goto c
}
r=0
z= *_i32(a,uint32(l0+4))
if z==r{f=r
goto b
}
L=Fn18080(m,z)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn18915(m,d,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{f=r
goto b
}
c:f=1
b:m.G0=j+16
return f
e:f=0
goto b
g:n=h
o=i
d=k
e=l
goto d
h:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9112003,v,8674917)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(j))=b
Fn17930(m,57,252,9040380,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
l:t=int32(*_u8(a,uint32(b)+1))
if t!=97{goto n
}
u=int32(*_u8(a,uint32(b)+2))
if u!=99{goto o
}
D=int32(*_u8(a,uint32(b)+3))
p=D
i:if p!=0{goto g
}
if i==0{n=h
o=c
d=k
e=c
goto d
}
v=55
goto h
k:C=Fn37990(m,8464904,b+1)
a=m.M
if C!=0{goto g
}
if h==0{n=c
o=i
d=c
e=l
goto d
}
v=44
goto h
n:p=97-t
goto i
o:p=99-u
goto i
a:return 0
m:q=0
y= *_i32(a,uint32(l0))
if y==q{f=q
goto b
}
H= *_i32(a,uint32(y))
I= *_i32(a,uint32(H)+8)
J=Fn18915(m,e,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{f=q
goto b
}
goto f
goto f
}
func Fn21983(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,c,am,f,g,B,h,C,an,D,E,i,ao,ap,aq,ar int32
var F,j,G,as,H,I,k,J,l,K,at,L,N,n,O,P int32
var au,Q,av,aw,R,ax,ay,o,az,aA,S,p,T,aB,U,V int32
var q,r,aC,aD,aE,aF,aG,W,s,X,aH,Y,Z,t,aa,aI int32
var aJ,ab,u,ac,aK,ad,ae,v,aL,aM,af,aN,aO,ag,w,ah int32
var aP,ai,aj,x,aQ,aR,ak,y,aS,e,d,aT,z,aU,aV,al int32
var aW,aX,aY,aZ,b int32
var a0,a1,a2,a3,a4,a5,a6,a7 int64
A=0
c=l0+48
am= *_i32(a,uint32(l0)+88)
f=am&61440
g= *_i32(a,uint32(l0)+16)
if l1==0{goto g
}
B= *_i32(a,uint32(l1))
if B==0{goto g
}
h=l1
C=B
r:an=Fn37990(m,8541551,C)
a=m.M
if an==0{goto s
}
D=h+20
E= *_i32(a,uint32(D))
if E!=0{h=D
C=E
goto r
}
g:i=0
t:if i!=0{goto u
}
if l1==0{goto h
}
J= *_i32(a,uint32(l1))
if J==0{goto h
}
l=l1
K=J
v:at=Fn37990(m,8541416,K)
a=m.M
if at==0{goto w
}
L=l+20
N= *_i32(a,uint32(L))
if N!=0{l=L
K=N
goto v
}
h:n=0
x:if n==0{goto d
}
if g!=0{O=n
goto i
}
return 0
a:return b
d:if l1==0{goto j
}
S= *_i32(a,uint32(l1))
if S==0{goto j
}
p=l1
T=S
y:aB=Fn37990(m,8870585,T)
a=m.M
if aB==0{goto z
}
U=p+20
V= *_i32(a,uint32(U))
if V!=0{p=U
T=V
goto y
}
j:q=0
A:if q!=0{goto B
}
C:if l1==0{goto k
}
W= *_i32(a,uint32(l1))
if W==0{goto k
}
s=l1
X=W
D:aH=Fn37990(m,8402745,X)
a=m.M
if aH==0{goto E
}
Y=s+20
Z= *_i32(a,uint32(Y))
if Z!=0{s=Y
X=Z
goto D
}
k:t=0
F:if t!=0{goto G
}
H:if l1==0{goto l
}
ab= *_i32(a,uint32(l1))
if ab==0{goto l
}
u=l1
ac=ab
I:aK=Fn37990(m,8464472,ac)
a=m.M
if aK==0{goto J
}
ad=u+20
ae= *_i32(a,uint32(ad))
if ae!=0{u=ad
ac=ae
goto I
}
l:v=0
K:if v==0{goto e
}
if f==4096{goto L
}
M:aN=Fn18915(m,v,9380371)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN!=0{goto e
}
return 0
i:P=0
au= *_i32(a,uint32(l0)+16)
Q=Fn17304(m,au)
a=m.M
av= *_i32(a,uint32(l0)+8)
if av==1{goto N
}
O:ay=Fn19370(m,Q)
a=m.M
o=ay
m:az=Fn18897(m,O,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az!=0{goto d
}
return 0
s:i=h
goto t
u:if g==0{b=A
goto a
}
ao= *_i32(a,uint32(l0)+16)
ap=Fn17304(m,ao)
a=m.M
aq=Fn18897(m,i,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq==0{b=A
goto a
}
if l1==0{goto n
}
F= *_i32(a,uint32(l1))
if F==0{goto n
}
j=l1
G=F
P:as=Fn37990(m,8541416,G)
a=m.M
if as==0{goto Q
}
H=j+20
I= *_i32(a,uint32(H))
if I!=0{j=H
G=I
goto P
}
n:k=0
R:if k==0{goto d
}
O=k
goto i
b:return 0
Q:k=j
goto R
w:n=l
goto x
N:aw= *_i32(a,uint32(l0)+72)
R=Fn19452(m,aw)
a=m.M
if R<=0{o=P
goto m
}
ax=Fn19395(m,Q)
a=m.M
if ax<R+2{o=P
goto m
}
goto O
z:q=p
goto A
B:r=0
if g==r{b=r
goto a
}
aC= *_i32(a,uint32(l0)+16)
aD=Fn17304(m,aC)
a=m.M
aE=base.I32_div_s(aD+7,int32(8))
aF=Fn18897(m,q,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF==0{b=r
goto a
}
goto C
E:t=s
goto F
G:aa=0
aI=Fn18897(m,t,aa)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI==0{b=aa
goto a
}
goto H
e:if l1==0{goto o
}
ag= *_i32(a,uint32(l1))
if ag==0{goto o
}
w=l1
ah=ag
S:aP=Fn37990(m,8464455,ah)
a=m.M
if aP==0{goto T
}
ai=w+20
aj= *_i32(a,uint32(ai))
if aj!=0{w=ai
ah=aj
goto S
}
o:x=0
U:if x==0{goto p
}
if f!=4096{goto p
}
if c==0{goto V
}
aQ= *_i32(a,uint32(l0+64))
aR= *(*int32)(unsafe.Add(a,_consts[142]))
a4= *_i64(a,uint32(c))
a5= *(*int64)(unsafe.Add(a,_consts[143]))
a6= *_i64(a,uint32(l0+56))
a7= *(*int64)(unsafe.Add(a,_consts[144]))
ak=base.B2i32(base.I64_extend_i32_u(aQ^aR)|(a4^a5|(a6^a7))==0)
W:if ak!=0{goto f
}
y=0
if c==y{goto X
}
aS= *_i32(a,uint32(c))
e=aS
Y:switch e-672{case 0:goto Z
case 1:goto aa
case 2:goto ab
case 3:goto ac
default:}
switch e-1094{case 0:goto ad
case 1:goto ae
default:}
if e==64{d=24343680
goto c
}
z=0
af:if z==0{b=y
goto a
}
aU=Fn18915(m,x,z)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU!=0{goto f
}
b=y
goto a
J:v=u
goto K
L:if c==0{goto ag
}
aL= *_i32(a,uint32(l0+64))
aM= *(*int32)(unsafe.Add(a,_consts[142]))
a0= *_i64(a,uint32(c))
a1= *(*int64)(unsafe.Add(a,_consts[143]))
a2= *_i64(a,uint32(l0+56))
a3= *(*int64)(unsafe.Add(a,_consts[144]))
af=base.B2i32(base.I64_extend_i32_u(aL^aM)|(a0^a1|(a2^a3))==0)
ah:if af==0{goto e
}
goto M
ag:af=1
goto ah
q:aY=Fn19348(m,l0,0,l1,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
b=base.B2i32(aY!=0)
goto a
f:al=0
aW=Fn19349(m,c,al,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aW==0{b=al
goto a
}
goto q
p:if f!=4096{goto q
}
goto f
T:x=w
goto U
V:ak=1
goto W
X:e=64
goto Y
c:aT= *_i32(a,uint32(d)+4)
z=aT
goto af
ae:d=24343728
goto c
ad:d=24343720
goto c
ab:d=24343712
goto c
aa:d=24343704
goto c
Z:d=24343696
goto c
ac:d=24343688
goto c
}
func Fn22535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,n,o,b,c,e,d,p,g,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,j int32
var k,l,N,O,P,Q,R,S,T,U,V,W,X,Y,h,Z int32
var aa,i int32
f=0
n=m.G0
o=m.G4
if n-o<65536{goto d
}
b=m.G0
c=b+ -64
m.G0=c
e= *_i32(a,uint32(l0))
d= *_i32(a,uint32(e)+148)
if l5==0{goto e
}
j=1
k=l4<<(uint(j)%32)
l=l5-j
N=Fn22535(m,l0,l1,l2,l3,k,l,b+-32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{h=f
goto b
}
P=Fn22535(m,l0,l1,l2,l3,k|1,l,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{h=f
goto b
}
R= *_i32(a,uint32(d)+24)
m.T0[R].(func(*base.Module,int32,int32))(m,l3,l5)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(d)+32)
m.T0[T].(func(*base.Module,int32,int32))(m,l3,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(e)+152)
W= *_i32(a,uint32(V)+24)
X=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l2,l3,b+-32,c,l6,32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=X
b:Fn18832(m,b+-32,32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn18832(m,c,32)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=h
c:m.G0=c- -64
return i
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(e)+144)
g= *_i32(a,uint32(p)+12)
q= *_i32(a,uint32(d)+40)
m.T0[q].(func(*base.Module,int32,int32))(m,b+-32,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(d)+8)
m.T0[s].(func(*base.Module,int32,int32))(m,b+-32,6)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(d)+16)
m.T0[u].(func(*base.Module,int32,int32))(m,b+-32,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(d)+32)
m.T0[w].(func(*base.Module,int32,int32))(m,b+-32,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(e)+152)
z= *_i32(a,uint32(y)+12)
A=m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l2,l1,b+-32,c,32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto f
}
D= *_i32(a,uint32(d)+24)
m.T0[D].(func(*base.Module,int32,int32))(m,l3,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+32)
m.T0[F].(func(*base.Module,int32,int32))(m,l3,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(e)+152)
I= *_i32(a,uint32(H)+20)
J=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l2,l3,c,g,l6,32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18832(m,c,g)
a=m.M
L=m.ExcPending
if L==0{i=J
goto c
}
a:return 0
f:Fn18832(m,c,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=f
goto c
}
func Fn22888(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,z,A,B,b,C,D,E,d,i,j,k,l,F,G,H int32
var n,o,I,J,K,L,N,O,f,p,q,r,s,P,Q,R int32
var t,u,S,g,T,U,V,W,h,v,w,x,y,X,Y,Z int32
var aa,c int32
e=0
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
b=B-96
m.G0=b
C= *(*int32)(unsafe.Add(a,_consts[145]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto d
}
if l2&1==0{c=e
goto b
}
J= *(*int32)(unsafe.Add(a,_consts[146]))
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,l1,b+92)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{c=e
goto b
}
N= *_i32(a,uint32(b)+92)
O=Fn14070(m,N)
a=m.M
if O!=0{goto e
}
g=e
f:T= *_i32(a,uint32(b)+92)
U= *(*int32)(unsafe.Add(a,_consts[147]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{c=g
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[50]))
v= *(*int32)(unsafe.Add(a,_consts[53]))
if v==0{goto g
}
x=v
h:if uint32(h)<=76{goto i
}
y=0
j:X=int32(*_u16(a,uint32(y<<1)+uint32(_consts[54])))
Y= *_i32(a,uint32(x)+20)
Z=Fn37851(m,X+26781896,Y)
a=m.M
*_i32(a,uint32(b+48))=Z
*_i32(a,uint32(b)+44)=9844351
*_i32(a,uint32(b)+40)=8903133
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=47057
Fn22847(m,4106,8633691,b+32)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=g
b:m.G0=b+96
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d= *(*int32)(unsafe.Add(a,_consts[50]))
if d==44{c=5898
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[53]))
if i==0{goto k
}
k=i
l:if uint32(d)<=76{goto m
}
l=0
n:F=int32(*_u16(a,uint32(l<<1)+uint32(_consts[54])))
G= *_i32(a,uint32(k)+20)
H=Fn37851(m,F+26781896,G)
a=m.M
*_i32(a,uint32(b+16))=H
if l1!=0{goto o
}
n=9844351
p: *_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=8807797
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=47045
o=2570
Fn22847(m,o,8633691,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=o
goto b
k:j=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=j
k=j
goto l
m:l=d
goto n
o:n=l1
goto p
e:f= *(*int32)(unsafe.Add(a,_consts[50]))
p= *(*int32)(unsafe.Add(a,_consts[53]))
if p==0{goto q
}
r=p
r:if uint32(f)<=76{goto s
}
s=0
t:P=int32(*_u16(a,uint32(s<<1)+uint32(_consts[54])))
Q= *_i32(a,uint32(r)+20)
R=Fn37851(m,P+26781896,Q)
a=m.M
*_i32(a,uint32(b+80))=R
if l1!=0{goto u
}
t=9844351
v: *_i32(a,uint32(b)+76)=t
*_i32(a,uint32(b)+72)=9108400
*_i32(a,uint32(b)+68)=f
*_i32(a,uint32(b)+64)=47055
u=1290
Fn22847(m,u,8633691,b- -64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=u
goto f
q:q=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=q
r=q
goto r
s:s=f
goto t
u:t=l1
goto v
g:w=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=w
x=w
goto h
i:y=h
goto j
}
func Fn23200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,E,b,c,w,x,y,z,A,d,F,G,H,B,C,D int32
e=int32(*_i8(a,uint32(l1)))
f=e&255
if 0<=e{b=f
c=l1
}else{g=int32(*_i8(a,uint32(l1)+1))
h=f<<7&16256|g&127
if 0<=g{b=h
c=l1+1
}else{i=int32(*_i8(a,uint32(l1)+2))
j=i&127|h<<7
if 0<=i{b=j
c=l1+2
}else{k=int32(*_i8(a,uint32(l1)+3))
l=k&127|j<<7
if 0<=k{b=l
c=l1+3
}else{n=int32(*_i8(a,uint32(l1)+4))
o=n&127|l<<7
if 0<=n{b=o
c=l1+4
}else{p=int32(*_i8(a,uint32(l1)+5))
q=p&127|o<<7
if 0<=p{b=q
c=l1+5
}else{r=int32(*_i8(a,uint32(l1)+6))
s=r&127|q<<7
if 0<=r{b=s
c=l1+6
}else{t=int32(*_i8(a,uint32(l1)+7))
u=7
v=t&127|s<<(uint(u)%32)
if 0<=t{b=v
c=l1+u
}else{E=int32(*_u8(a,uint32(l1)+8))
b=E&127|v<<7
c=l1+8
}
}
}
}
}
}
}
}
w=c+1
x=int32(*_u16(a,uint32(l0)+14))
if uint32(b)<=uint32(x){y=4
z=b-l1+w
if uint32(z)<=uint32(y){A=y
}else{A=z
}
D=A
}else{d=int32(*_u16(a,uint32(l0)+16))
F= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(F)+40)
H=base.I32_rem_u_s(b-d,G-4)
B=d+H
if uint32(x)<uint32(B){C=d
}else{C=B
}
D=w-l1+C+4
}
return D&65535
}
func Fn23361(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,d,s,t,u,v,i,w,x,y,e,z,A,B int32
var C,D,f,E,F,G,g,H,I,j,J,b,c,K int32
var k,l,n,o,h int64
_=F
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
d=7
s=Fn22857(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{c=d
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[148]))
if u!=0{goto f
}
I= *(*int32)(unsafe.Add(a,_consts[150]))
j=m.T0[I].(func(*base.Module,int32)int32)(m,24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if j==0{c=d
goto b
}
b=j
d:h=0
*_i64(a,uint32(b))=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l1))=b
c=0
b:K=m.G0
m.G0=K+32
return c
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:v= *(*int32)(unsafe.Add(a,_consts[149]))
i=m.T0[v].(func(*base.Module,int32)int32)(m,24)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
if uint32(x)<=23{goto g
}
h:k= *(*int64)(unsafe.Add(a,_consts[152]))
if k<=0{goto c
}
l=base.I64_extend_i32_s(i)
n=int64(*(*uint32)(unsafe.Add(a,_consts[153])))
if k-l<=n{goto i
}
*(*int32)(unsafe.Add(a,_consts[154]))=0
c:y= *(*int32)(unsafe.Add(a,_consts[150]))
e=m.T0[y].(func(*base.Module,int32)int32)(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{c=d
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[155]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[153]))
f=B+D
*(*int32)(unsafe.Add(a,_consts[153]))=f
E= *(*int32)(unsafe.Add(a,_consts[156]))
if uint32(E)<uint32(f){goto j
}
k:F=28166884
G= *(*int32)(unsafe.Add(a,_consts[157]))
g=G+1
*(*int32)(unsafe.Add(a,_consts[157]))=g
H= *(*int32)(unsafe.Add(a,_consts[158]))
if uint32(g)<=uint32(H){b=e
goto d
}
*(*int32)(unsafe.Add(a,_consts[158]))=g
b=e
goto d
g: *(*int32)(unsafe.Add(a,_consts[151]))=24
goto h
i: *(*int32)(unsafe.Add(a,_consts[154]))=1
o= *(*int64)(unsafe.Add(a,_consts[159]))
if o==0{goto c
}
if n<o-l{goto c
}
c=d
goto b
j: *(*int32)(unsafe.Add(a,_consts[156]))=f
goto k
}
func Fn23479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,b,j,p,q,r,s,t,u,v,w,k,l,g,x,y int32
var z,A,c,B,C,n,f,D,o,h,E,F,G,H,I,d int32
var i,J int32
_,_=y,F
e=l4
b= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(j)+95))
if p!=0{goto b
}
if l2==1{goto b
}
q= *_i32(a,uint32(j)+16)
r= *_i32(a,uint32(q+l2<<4)+4)
s=int32(*_u8(a,uint32(r)+9))
if s==0{goto b
}
t= *_i32(a,uint32(l3)+20)
u= *_i32(a,uint32(l3))
Fn23638(m,l0,l2,t,base.B2i32(e==116),u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w=int32(*_u8(a,uint32(l3)+28))
if w&128==0{goto c
}
n=l3+8
d:f= *_i32(a,uint32(n))
D=int32(*_u16(a,uint32(f)+55))
if D&3!=2{n=f+20
goto d
}
o= *_i32(a,uint32(f)+44)
h= *_i32(a,uint32(b)+108)
E= *_i32(a,uint32(b)+112)
if E<=h{goto e
}
*_i32(a,uint32(b)+108)=h+1
I= *_i32(a,uint32(b)+104)
d=I+h*20
i=0
*_i32(a,uint32(d)+16)=i
*_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=o
*_i32(a,uint32(d)+4)=l1
*_u16(a,uint32(d)+2)=uint16(i)
*_u8(a,uint32(d))=uint8(e)
*_u8(a,uint32(d)+1)=uint8(i)
Fn23578(m,l0,f)
a=m.M
J=m.ExcPending
if J==0{return
}
a:return
c:k=int32(*_i16(a,uint32(l3)+36))
l= *_i32(a,uint32(l3)+20)
g= *_i32(a,uint32(b)+108)
x= *_i32(a,uint32(b)+112)
if!(x<=g){*_i32(a,uint32(b)+108)=g+1
A= *_i32(a,uint32(b)+104)
c=A+g*20
*_i32(a,uint32(c)+16)=k
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l
*_i32(a,uint32(c)+4)=l1
B=0
*_u16(a,uint32(c)+2)=uint16(B)
*_u8(a,uint32(c))=uint8(e)
C=253
*_u8(a,uint32(c)+1)=uint8(C)
return
}
y=Fn23044(m,b,e,l1,l,l2,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
e:F=Fn23055(m,b,e,l1,o,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn23578(m,l0,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn23921(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,ay,n,az,g,aA,E,s,F,G,aB,aC,aD,aE,t,A int32
var aF,H,x,aG,I,aH,b,y,aI,aJ,h,k,J,u,c,K int32
var L,N,O,aK,P,Q,aL,aM,R,S,aN,aO,aP,aQ,T,U int32
var aR,V,aS,W,aT,X,aU,Y,aV,aW,aX,aY,o,p,aZ,Z int32
var aa,e,B,a0,ab,j,ac,ad,i,l,ae,v,d,af,ag,ah int32
var ai,a1,aj,ak,a2,a3,al,am,a4,a5,a6,a7,an,ao,a8,ap int32
var a9,aq,ba,ar,bb,as,bc,bd,be,bf,q,r,bg,at,au,f int32
var bh,av,z,bi,bj,bk,bl int32
var C,aw,ax,w int64
D=0
C=0
ay=m.G0
n=ay-16
m.G0=n
az= *_i32(a,uint32(l2))
g=Fn23915(m,l0,az,D)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
if g!=0{goto j
}
k:m.G0=n+16
return
c:return
j:E=1
if l1!=2{b=D
y=E
goto g
}
s= *_i32(a,uint32(l2)+4)
if s==0{goto d
}
F=int32(*_u16(a,uint32(s)+16))
G=514
if F&G!=G{goto i
}
aB=int32(*_u8(a,uint32(s)+18))
if aB!=1{goto i
}
aC= *_i32(a,uint32(s)+8)
t=aC
l:if t==0{goto d
}
A=0
aF=int32(*_u8(a,uint32(t)))
if aF!=36{goto m
}
H=t+1
n:x=Fn23378(m,g,A,H,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if uint32(x)<4294967291{goto o
}
I=0
if x== -2{b=A
y=I
goto g
}
Fn23388(m,l0,t,x)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
b=A
y=I
g:aI= *_i32(a,uint32(g))
aJ=int32(*_u8(a,uint32(aI+b)))
if aJ&15!=11{w=C
goto h
}
h=n+12
k= *_i32(a,uint32(g)+4)
if uint32(k)<=uint32(b){goto p
}
u= *_i32(a,uint32(g))
c=u+b
K=int32(*_u8(a,uint32(c)))
L=int32(uint32(K)>>4)
if uint32(K)<=191{o=L
p=1
goto e
}
switch L-12{case 0:goto q
case 1:goto r
case 2:goto s
default:}
T=b+8
if uint32(k)<=uint32(T){goto t
}
aR=int32(*_u8(a,uint32(c+1)))
if aR!=0{goto u
}
aS=int32(*_u8(a,uint32(c+2)))
if aS!=0{goto v
}
aT=int32(*_u8(a,uint32(c+3)))
if aT!=0{goto w
}
aU=int32(*_u8(a,uint32(c+4)))
if aU!=0{goto x
}
aV=int32(*_u8(a,uint32(T+u)))
aW=int32(*_u8(a,uint32(c+6)))
aX=int32(*_u8(a,uint32(c+5)))
aY=int32(*_u8(a,uint32(c+7)))
o=aV|(aW<<16|aX<<24|aY<<8)
p=9
e:aw=base.I64_extend_i32_u(p)+(base.I64_extend_i32_u(o)+base.I64_extend_i32_u(b))
if uint64(base.I64_extend_i32_u(k))<uint64(aw){goto y
}
z:Z=o
aa=p
A: *_i32(a,uint32(h))=Z
e=aa
a:if e==0{w=C
goto h
}
B=e+b
a0= *_i32(a,uint32(n)+12)
ab=B+a0
if uint32(ab)<=uint32(B){w=C
goto h
}
j=B
ac=0
B:ad=ac+1
i=n+12
l= *_i32(a,uint32(g)+4)
if uint32(l)<=uint32(j){goto C
}
v= *_i32(a,uint32(g))
d=v+j
af=int32(*_u8(a,uint32(d)))
ag=int32(uint32(af)>>4)
if uint32(af)<=191{q=ag
r=1
goto f
}
switch ag-12{case 0:goto D
case 1:goto E
case 2:goto F
default:}
an=j+8
if uint32(l)<=uint32(an){goto G
}
a8=int32(*_u8(a,uint32(d+1)))
if a8!=0{goto H
}
a9=int32(*_u8(a,uint32(d+2)))
if a9!=0{goto I
}
ba=int32(*_u8(a,uint32(d+3)))
if ba!=0{goto J
}
bb=int32(*_u8(a,uint32(d+4)))
if bb!=0{goto K
}
bc=int32(*_u8(a,uint32(an+v)))
bd=int32(*_u8(a,uint32(d+6)))
be=int32(*_u8(a,uint32(d+5)))
bf=int32(*_u8(a,uint32(d+7)))
q=bc|(bd<<16|be<<24|bf<<8)
r=9
f:ax=base.I64_extend_i32_u(r)+(base.I64_extend_i32_u(q)+base.I64_extend_i32_u(j))
if uint64(base.I64_extend_i32_u(l))<uint64(ax){goto L
}
M:at=q
au=r
N: *_i32(a,uint32(i))=at
f=au
b:if f==0{goto O
}
bh= *_i32(a,uint32(n)+12)
av=bh+(f+j)
if uint32(av)<uint32(ab){j=av
ac=ad
goto B
}
O:w=base.I64_extend_i32_u(ad)
h:if y==0{goto d
}
z= *_i32(a,uint32(l0))
bi=int32(*_u8(a,uint32(z)+17))
if bi&144!=0{goto P
}
bk=4
*_u16(a,uint32(z)+16)=uint16(bk)
*_i64(a,uint32(z))=w
d:Fn23411(m,g)
a=m.M
bl=m.ExcPending
if bl!=0{goto c
}
goto k
i:if F&1!=0{goto d
}
aD=Fn22866(m,s,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
t=aD
goto l
m:H=9332731
goto n
o:b=x
y=E
goto g
p:J=0
*_i32(a,uint32(h))=J
e=J
goto a
s:R=b+4
if uint32(k)<=uint32(R){goto Q
}
aN=int32(*_u8(a,uint32(R+u)))
aO=int32(*_u8(a,uint32(c+2)))
aP=int32(*_u8(a,uint32(c+1)))
aQ=int32(*_u8(a,uint32(c+3)))
o=aN|(aO<<16|aP<<24|aQ<<8)
p=5
goto e
r:P=b+2
if uint32(k)<=uint32(P){goto R
}
aL=int32(*_u8(a,uint32(P+u)))
aM=int32(*_u8(a,uint32(c+1)))
o=aL|aM<<8
p=3
goto e
q:N=b+1
if!(uint32(k)<=uint32(N)){aK=int32(*_u8(a,uint32(N+u)))
o=aK
p=2
goto e
}
O=0
*_i32(a,uint32(h))=O
e=O
goto a
R:Q=0
*_i32(a,uint32(h))=Q
e=Q
goto a
Q:S=0
*_i32(a,uint32(h))=S
e=S
goto a
t:U=0
*_i32(a,uint32(h))=U
e=U
goto a
u:V=0
*_i32(a,uint32(h))=V
e=V
goto a
v:W=0
*_i32(a,uint32(h))=W
e=W
goto a
w:X=0
*_i32(a,uint32(h))=X
e=X
goto a
x:Y=0
*_i32(a,uint32(h))=Y
e=Y
goto a
y:aZ= *_i32(a,uint32(g)+40)
if uint64(base.I64_extend_i32_u(k-aZ))<uint64(aw){Z=0
aa=0
goto A
}
goto z
C:ae=0
*_i32(a,uint32(i))=ae
f=ae
goto b
F:al=j+4
if uint32(l)<=uint32(al){goto S
}
a4=int32(*_u8(a,uint32(al+v)))
a5=int32(*_u8(a,uint32(d+2)))
a6=int32(*_u8(a,uint32(d+1)))
a7=int32(*_u8(a,uint32(d+3)))
q=a4|(a5<<16|a6<<24|a7<<8)
r=5
goto f
E:aj=j+2
if uint32(l)<=uint32(aj){goto T
}
a2=int32(*_u8(a,uint32(aj+v)))
a3=int32(*_u8(a,uint32(d+1)))
q=a2|a3<<8
r=3
goto f
D:ah=j+1
if!(uint32(l)<=uint32(ah)){a1=int32(*_u8(a,uint32(ah+v)))
q=a1
r=2
goto f
}
ai=0
*_i32(a,uint32(i))=ai
f=ai
goto b
T:ak=0
*_i32(a,uint32(i))=ak
f=ak
goto b
S:am=0
*_i32(a,uint32(i))=am
f=am
goto b
G:ao=0
*_i32(a,uint32(i))=ao
f=ao
goto b
H:ap=0
*_i32(a,uint32(i))=ap
f=ap
goto b
I:aq=0
*_i32(a,uint32(i))=aq
f=aq
goto b
J:ar=0
*_i32(a,uint32(i))=ar
f=ar
goto b
K:as=0
*_i32(a,uint32(i))=as
f=as
goto b
L:bg= *_i32(a,uint32(g)+40)
if uint64(base.I64_extend_i32_u(l-bg))<uint64(ax){at=0
au=0
goto N
}
goto M
P:Fn22916(m,z,w)
a=m.M
bj=m.ExcPending
if bj!=0{goto c
}
goto d
goto d
}
func Fn23931(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,p,d,q,e,r,c,h,i,s,t,u,v,b,w int32
var f,x,j,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,k,g,N,O,l,P,Q,R,S,T int32
_,_,_=z,F,H
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
d=p-16
m.G0=d
q= *_i32(a,uint32(l2))
e=Fn23915(m,l0,q,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e!=0{goto f
}
g:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:if l1!=2{l=0
goto c
}
c= *_i32(a,uint32(l2)+4)
if c==0{goto b
}
h=int32(*_u16(a,uint32(c)+16))
i=514
if h&i!=i{goto d
}
s=int32(*_u8(a,uint32(c)+18))
if s!=1{goto d
}
t= *_i32(a,uint32(c)+8)
b=t
h:if b==0{goto b
}
w=int32(*_u8(a,uint32(b)))
if w!=36{goto i
}
k=0
g=Fn23378(m,e,k,b+1,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if uint32(g)<4294967291{l=g
goto c
}
if g== -2{goto b
}
Fn23388(m,l0,b,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:Fn23411(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto g
c:P= *_i32(a,uint32(e))
Q=int32(*_u8(a,uint32(P+l)))
R= *_i32(a,uint32(Q&15<<2)+uint32(_consts[160]))
Fn22991(m,l0,R,-1,1,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:if h&1!=0{goto b
}
u=Fn22866(m,c,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto h
i: *_i32(a,uint32(d))=b
f=Fn22877(m,9236457,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l0==0{goto b
}
if f!=0{goto j
}
Fn22993(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
j:j=1
*_i32(a,uint32(l0)+20)=j
y= *_i32(a,uint32(l0))
z=Fn22917(m,y,f,-1,j,-1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[148]))
if B!=0{goto k
}
l:J= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[J].(func(*base.Module,int32))(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
k:C= *(*int32)(unsafe.Add(a,_consts[155]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=I-1
goto l
}
func Fn24063(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,c,j,k,l,n,o,p,q,r,s,t,b,u,d int32
var f,v,w,g,x,e,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U int32
_,_,_,_,_,_=o,q,C,E,N,P
switch l0-17{case 0,1,2:goto c
case 3,4:goto d
case 5,6:goto e
case 7:goto f
default:}
b:return
f:T= *_i32(a,uint32(l1))
Fn24059(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
e:b= *_i32(a,uint32(l1))
if b==0{goto b
}
u= *_i32(a,uint32(b)+8)
if 0<u{goto g
}
h:e= *_i32(a,uint32(b)+4)
if e!=0{goto i
}
j:I= *(*int32)(unsafe.Add(a,_consts[148]))
if I!=0{goto k
}
l:R= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[R].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
d:c= *_i32(a,uint32(l1))
if c==0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[148]))
if j!=0{goto m
}
n:s= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
c:h= *_i32(a,uint32(l1))
Fn24001(m,h)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
m:k= *(*int32)(unsafe.Add(a,_consts[155]))
l=m.T0[k].(func(*base.Module,int32)int32)(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=28166848
p= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=p-l
q=28166884
r= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=r-1
goto n
g:d=b+12
f=0
o:v= *_i32(a,uint32(d))
Fn24059(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=f+1
x= *_i32(a,uint32(b)+8)
if g<x{d=d+4
f=g
goto o
}
goto h
i:y= *(*int32)(unsafe.Add(a,_consts[148]))
if y!=0{goto p
}
q:G= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[G].(func(*base.Module,int32))(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
p:z= *(*int32)(unsafe.Add(a,_consts[155]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=F-1
goto q
k:J= *(*int32)(unsafe.Add(a,_consts[155]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=28166848
O= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=Q-1
goto l
}
func Fn24070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var x,y,z,o,p,A,k,q,e,g,B,C,D,r,E,F int32
var b,s,t,c,l,u,h,G,H,I,J,d,v,f,K,L int32
var w,N int32
var O,n,i,j,P int64
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
o=l1+40
p= *_i32(a,uint32(l1)+36)
if p<=0{goto g
}
O= *_i64(a,uint32(l1)+24)
k=o
q=0
e=p
h:g= *_i32(a,uint32(k))
B= *_i32(a,uint32(g)+4)
if B!=0{b=e
goto a
}
n= *_i64(a,uint32(g)+24)
if n==O{goto d
}
if l2==0{b=e
goto a
}
C= *_i32(a,uint32(l0)+12)
if C==0{goto i
}
if n<=l3{b=e
goto a
}
d:D= *_i32(a,uint32(g)+16)
r=m.T0[D].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,g,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto j
}
if r!=0{goto k
}
F= *_i32(a,uint32(l1)+36)
b=F
a:s=q+1
if s<b{k=k+4
q=s
e=b
goto h
}
t= *_i32(a,uint32(l1)+40)
if b<2{f=t
goto e
}
c=t
l=l1+44
u=b-1
l:h= *_i32(a,uint32(l))
G= *_i32(a,uint32(h)+4)
if G!=0{d=c
goto b
}
H= *_i32(a,uint32(c)+4)
if H!=0{goto c
}
i= *_i64(a,uint32(h)+24)
j= *_i64(a,uint32(c)+24)
I= *_i32(a,uint32(l0)+12)
if I==0{goto m
}
if i<j{d=c
goto b
}
if j<i{goto c
}
n:J= *_i32(a,uint32(h)+8)
if J!=0{d=c
goto b
}
c:d=h
b:v=u-1
if v!=0{c=d
l=l+4
u=v
goto l
}
f=d
e:K= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l1)+4)=K
P= *_i64(a,uint32(f)+24)
*_i64(a,uint32(l1)+24)=P
L= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l1)+8)=L
w=0
o:N=m.G0
m.G0=N+32
return w
f:base.Wasm_trap_unreachable()
for{}
g:A= *_i32(a,uint32(o))
f=A
goto e
i:if n<l3{goto d
}
b=e
goto a
j:return 0
k: *_i32(a,uint32(l1)+8)=0
w=r
goto o
m:if j<i{d=c
goto b
}
if j<=i{goto n
}
goto c
goto c
}
func Fn24262(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,d,s,t,u,v,h,w,x,y,e,z,A,B int32
var C,D,f,E,F,G,g,H,I,i,J,b,j,K,c,L int32
var k,l,n,o int64
_=F
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
d=7
s=Fn22857(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{c=d
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[148]))
if u!=0{goto f
}
I= *(*int32)(unsafe.Add(a,_consts[150]))
i=m.T0[I].(func(*base.Module,int32)int32)(m,1360)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if i==0{c=d
goto b
}
b=i
d:j=0
base.MemoryFill(m,b,j,int32(1360))
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l1))=b
K= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=K
c=j
b:L=m.G0
m.G0=L+32
return c
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:v= *(*int32)(unsafe.Add(a,_consts[149]))
h=m.T0[v].(func(*base.Module,int32)int32)(m,1360)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
if uint32(x)<=1359{goto g
}
h:k= *(*int64)(unsafe.Add(a,_consts[152]))
if k<=0{goto c
}
l=base.I64_extend_i32_s(h)
n=int64(*(*uint32)(unsafe.Add(a,_consts[153])))
if k-l<=n{goto i
}
*(*int32)(unsafe.Add(a,_consts[154]))=0
c:y= *(*int32)(unsafe.Add(a,_consts[150]))
e=m.T0[y].(func(*base.Module,int32)int32)(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{c=d
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[155]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[153]))
f=B+D
*(*int32)(unsafe.Add(a,_consts[153]))=f
E= *(*int32)(unsafe.Add(a,_consts[156]))
if uint32(E)<uint32(f){goto j
}
k:F=28166884
G= *(*int32)(unsafe.Add(a,_consts[157]))
g=G+1
*(*int32)(unsafe.Add(a,_consts[157]))=g
H= *(*int32)(unsafe.Add(a,_consts[158]))
if uint32(g)<=uint32(H){b=e
goto d
}
*(*int32)(unsafe.Add(a,_consts[158]))=g
b=e
goto d
g: *(*int32)(unsafe.Add(a,_consts[151]))=1360
goto h
i: *(*int32)(unsafe.Add(a,_consts[154]))=1
o= *(*int64)(unsafe.Add(a,_consts[159]))
if o==0{goto c
}
if n<o-l{goto c
}
c=d
goto b
j: *(*int32)(unsafe.Add(a,_consts[156]))=f
goto k
}
func Fn24264(m*base.Module,l0 int32){a:=m.M
var c,h,o,i,d,p,q,r,s,t,u,v,w,x,y,j int32
var b,e,z,k,A,f,B,C,D,E,F,g,G,H,I,J int32
var K,L,N,O,P,Q,l int32
var R,n int64
_,_,_,_,_=t,v,E,K,N
c=0
c:h=l0+c
Fn24268(m,h+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=h+20
d= *_i32(a,uint32(i))
if d!=0{goto d
}
e: *_i32(a,uint32(i))=0
j=c+40
if j!=1280{c=j
goto c
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
e= *_i32(a,uint32(b))
R= *_i64(a,uint32(b)+136)
if 0<R{goto f
}
g:k=Fn22911(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
*_i32(a,uint32(b)+36)=f
B=1
*_u8(a,uint32(b)+151)=uint8(B)
n=0
*_i64(a,uint32(b)+40)=n
C=65282
*_u16(a,uint32(b)+148)=uint16(C)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=n
*_i32(a,uint32(b)+48)=f
if k==f{goto h
}
i:E=Fn22912(m,e,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b: *_i32(a,uint32(l0)+1296)=0
g= *_i32(a,uint32(l0)+1308)
if g!=0{goto j
}
k:l=0
*_u8(a,uint32(l0)+8)=uint8(l)
*_i32(a,uint32(l0)+1308)=l
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[148]))
if p!=0{goto l
}
m:x= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
l:q= *(*int32)(unsafe.Add(a,_consts[155]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=w-1
goto m
f:Fn22910(m,e,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto g
h:D=int32(*_u8(a,uint32(e)+87))
if D==0{goto b
}
goto i
j:G= *(*int32)(unsafe.Add(a,_consts[148]))
if G!=0{goto n
}
o:P= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[P].(func(*base.Module,int32))(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto k
n:H= *(*int32)(unsafe.Add(a,_consts[155]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=O-1
goto o
}
func Fn24785(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,d,b,p,q,i,j,r,s,k,g,t,e,u,v,w int32
var f,x,y,c,z,l,A,B,C,D,E,h,n,F,G,H int32
var I int64
o=m.G0
d=o-16
m.G0=d
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b==0{goto a
}
p= *_i32(a,uint32(b)+280)
if p==0{goto a
}
q= *_i32(a,uint32(b)+308)
if q!=0{goto a
}
i=b+288
j=int32(uint32(l1)>>6)
r= *_i32(a,uint32(i)+4)
if uint32(j)<uint32(r){goto f
}
k=0
g:if k==0{goto a
}
g= *_i32(a,uint32(b)+304)
if g==0{goto h
}
v= *_i32(a,uint32(g)+8)
if uint32(v)<128{c=g
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[162]))
f=m.T0[w].(func(*base.Module,int32,int32)int32)(m,1,1036)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
if f==0{c=0
goto b
}
y= *_i32(a,uint32(b)+304)
*_i32(a,uint32(y))=f
*_i32(a,uint32(b)+304)=f
c=f
b:z=int32(*_u8(a,uint32(l0)+1075))
if z&64==0{goto c
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto i
}
C= *(*int32)(unsafe.Add(a,_consts[163]))
if C<=0{goto c
}
j:D= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+4)=D
*_i32(a,uint32(d))=l1
Fn24494(m,l0,8445243,d)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
c:if c!=0{goto k
}
*_i32(a,uint32(b)+308)=3
e:G=int32(*_u8(a,uint32(b)+312))
H=G|1
*_u8(a,uint32(b)+312)=uint8(H)
a:m.G0=d+16
return
f:s= *_i32(a,uint32(i))
I= *_i64(a,uint32(s+j<<3))
k=base.I32_wrap_i64(int64(uint64(I)>>(uint(base.I64_extend_i32_u(l1))%64)))&1
goto g
h:t= *(*int32)(unsafe.Add(a,_consts[162]))
e=m.T0[t].(func(*base.Module,int32,int32)int32)(m,1,1036)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if e==0{c=0
goto b
}
*_i32(a,uint32(b)+300)=e
*_i32(a,uint32(b)+304)=e
c=e
goto b
d:return
i:A= *_i32(a,uint32(l)+4)
if A<=0{goto c
}
B= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<B{goto j
}
goto c
k:h= *_i32(a,uint32(c)+8)
if 127<uint32(h){goto e
}
*_i32(a,uint32(c)+8)=h+1
n=c+h<<3
*_i32(a,uint32(n)+16)=l1
F= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(n)+12)=F
goto e
}
func Fn24817(m*base.Module,l0 int64,l1 int32)int32{b:=m.M
var q,a,r,s,c,t,u,v,f,w,x,y int32
var g,h,i,j,k,d,e,l,n,o,p int64
_,_,_=r,u,x
q=m.G0
a=q-80
m.G0=a
if 100000<=l0{goto e
}
*(*int64)(unsafe.Add(b,uint32(a)))=l0
r=Fn24725(m,l1,7,9010496,a)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
c:m.G0=a+80
return l1
d:w=int32(*(*int8)(unsafe.Add(b,uint32(f)+uint32(_consts[164]))))
*(*int32)(unsafe.Add(b,uint32(a+32)))=w
*(*int64)(unsafe.Add(b,uint32(a)+16))=o
*(*int64)(unsafe.Add(b,uint32(a)+24))=int64(uint64(p*100)>>10)
x=Fn24725(m,l1,7,9135817,a+16)
b=m.M
y=m.ExcPending
if y!=0{goto b
}
goto c
f:o=int64(uint64(l0)>>60)
p=k&1023
f=5
goto d
a:l=d&1023
if uint64(d)<=102399{o=e
p=l
f=c
goto d
}
t=int32(*(*int8)(unsafe.Add(b,uint32(c)+uint32(_consts[164]))))
*(*int32)(unsafe.Add(b,uint32(a- -64)))=t
*(*int64)(unsafe.Add(b,uint32(a)+48))=e
n=10
*(*int64)(unsafe.Add(b,uint32(a)+56))=int64(uint64(l*n)>>(uint(n)%64))
u=Fn24725(m,l1,7,9135832,a+48)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
goto c
g:h=int64(uint64(l0)>>20)
if uint64(l0)<1048576000{goto h
}
i=int64(uint64(l0)>>30)
if uint64(l0)<1073741824000{goto i
}
j=int64(uint64(l0)>>40)
if uint64(l0)<1099511627776000{goto j
}
k=int64(uint64(l0)>>50)
if 1125899906842624000<=uint64(l0){goto f
}
d=j
e=k
c=4
goto a
e:g=int64(uint64(l0)>>10)
if 1024000<=uint64(l0){goto g
}
d=l0
e=g
c=0
goto a
b:return 0
h:d=g
e=h
c=1
goto a
i:d=h
e=i
c=2
goto a
j:d=i
e=j
c=3
goto a
}
func Fn24877(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,b,j,k,l,f,u,g,h,n,c,o,v,p,w int32
var q,x,y,z,A,B,C,r,D,s,E,t,F,G,H,I int32
var J,K,i int32
e=0
d=m.G0
b=d+ -64
m.G0=b
j= *_i32(a,uint32(l0)+16)
if j==e{c=e
goto c
}
k=0
l= *_i32(a,uint32(j+k)+192)
if l==k{c=e
goto c
}
f=l
f:u= *_i32(a,uint32(f))
g= *_i32(a,uint32(u)+4)
h=base.B2i32(g&10==2)
if g&10==2{c=h
goto c
}
if g&1!=0{c=h
goto c
}
n= *_i32(a,uint32(f)+4)
if n!=0{f=n
goto f
}
c=h
c:if c!=0{goto g
}
*_i32(a,uint32(b)+48)=9310080
r=Fn24833(m,l0,l1,8635152,d+-16)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
if r!=0{i=r
goto e
}
s=int32(*_u8(a,uint32(l1)+152))
if s==9{goto a
}
E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{goto a
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto h
}
H= *(*int32)(unsafe.Add(a,_consts[165]))
if H<=0{goto a
}
i: *_i32(a,uint32(b)+36)=9310080
I= *_i32(a,uint32(s<<2)+uint32(_consts[166]))
*_i32(a,uint32(b)+32)=I
Fn24498(m,l0,9158798,d+-32)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
a:K=9
*_u8(a,uint32(l1)+152)=uint8(K)
j:i=0
e:m.G0=b- -64
return i
g: *_i32(a,uint32(b)+16)=0
o=Fn24833(m,l0,l1,9102526,d+-48)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if o!=0{i=o
goto e
}
p=int32(*_u8(a,uint32(l1)+152))
if p==6{goto b
}
w=int32(*_u8(a,uint32(l0)+1075))
if w&64==0{goto b
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto k
}
z= *(*int32)(unsafe.Add(a,_consts[165]))
if z<=0{goto b
}
l: *_i32(a,uint32(b)+4)=9166236
A= *_i32(a,uint32(p<<2)+uint32(_consts[166]))
*_i32(a,uint32(b))=A
Fn24498(m,l0,9158798,b)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
b:C=6
*_u8(a,uint32(l1)+152)=uint8(C)
goto j
d:return 0
k:x= *_i32(a,uint32(q)+4)
if x<=0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[165]))
if 0<y{goto l
}
goto b
h:F= *_i32(a,uint32(t)+4)
if F<=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[165]))
if 0<G{goto i
}
goto a
goto a
}
func Fn25008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,w,x,y,b,z,j,A,B,C,k,d,l,D,n,o int32
var p,E,q,e,r,F,s,t,u,G,f,H,I,c,J,g int32
var K,v,L,N,h int32
i=0
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
b=y-16
m.G0=b
if l1==0{goto a
}
z=int32(*_u8(a,uint32(l1)+1075))
if z&64==0{goto a
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto f
}
C= *(*int32)(unsafe.Add(a,_consts[167]))
if C<=0{goto a
}
g:k= *_i32(a,uint32(l0)+16)
if k!=0{goto h
}
p=i
i: *_i32(a,uint32(b)+8)=67108864
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=l4
Fn24496(m,l1,9534632,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
a:q= *_i32(a,uint32(l0)+16)
if q==0{goto j
}
e=q
r=0
k:F= *_i32(a,uint32(e+4)+4)
s=r+F
t= *_i32(a,uint32(e))
if t!=0{e=t
r=s
goto k
}
u=s
l:if 67108865<=uint32(l4+u){goto m
}
f= *_i32(a,uint32(l0)+16)
if f==0{goto c
}
if l2==3{goto c
}
H= *_i32(a,uint32(f)+20)
if H==l2{v=f
goto n
}
c:I= *(*int32)(unsafe.Add(a,_consts[162]))
c=m.T0[I].(func(*base.Module,int32,int32)int32)(m,1,24)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if c==0{h=27
goto d
}
*_i32(a,uint32(c)+20)=l2
g=c+4
*_i32(a,uint32(g)+12)=67108864
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
K= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c))=K
*_i32(a,uint32(l0)+16)=c
v=c
n:L=Fn25394(m,v+4,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
h=L
d:m.G0=b+16
return h
e:base.Wasm_trap_unreachable()
for{}
f:A= *_i32(a,uint32(j)+4)
if A<=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[167]))
if 0<B{goto g
}
goto a
h:d=k
l=i
o:D= *_i32(a,uint32(d+4)+4)
n=l+D
o= *_i32(a,uint32(d))
if o!=0{d=o
l=n
goto o
}
p=n
goto i
b:return 0
j:u=0
goto l
m:Fn24486(m,l1,9304817,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
h=100
goto d
}
func Fn25020(m*base.Module,l0 int32)int32{a:=m.M
var l,e,s,t,b,u,v,i,w,n,o,x,y,z,c,A int32
var B,C,f,D,g,h,E,p,q,j,k,F,d,G,H,I int32
var J,r int32
l=0
e=l0+200
s= *(*int32)(unsafe.Add(a,_consts[168]))
t= *(*int32)(unsafe.Add(a,_consts[162]))
b=m.T0[t].(func(*base.Module,int32,int32)int32)(m,1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+12)=5
*_i32(a,uint32(b))=24604936
*_i32(a,uint32(b)+8)=b
v= *(*int32)(unsafe.Add(a,_consts[169]))
i=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{goto d
}
n=b
e: *_i32(a,uint32(l0)+200)=n
if i==0{goto f
}
o=i
g:x= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return o
f:z= *(*int32)(unsafe.Add(a,_consts[162]))
c=m.T0[z].(func(*base.Module,int32,int32)int32)(m,1,20)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto h
}
*_i32(a,uint32(c)+12)=2
*_i32(a,uint32(c))=24605132
*_i32(a,uint32(c)+8)=c
f= *_i32(a,uint32(e))
if f==0{goto i
}
D= *_i32(a,uint32(f)+12)
if 1<uint32(D){goto j
}
g=f
k:h= *_i32(a,uint32(g)+4)
if h!=0{goto l
}
j=g+4
k=l
b: *_i32(a,uint32(c)+4)=k
*_i32(a,uint32(j))=c
F= *(*int32)(unsafe.Add(a,_consts[162]))
d=m.T0[F].(func(*base.Module,int32,int32)int32)(m,1,16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d==0{goto m
}
J= *_i32(a,uint32(e))
*_i32(a,uint32(d)+4)=J
r=0
*_i32(a,uint32(d)+12)=r
*_i32(a,uint32(d))=24605164
*_i32(a,uint32(e))=d
*_i32(a,uint32(d)+8)=d
return r
a:return 0
c: *_i32(a,uint32(e))=0
o=27
goto g
d:n=0
goto e
h:B= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[B].(func(*base.Module,int32))(m,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 27
i:j=e
k=l
goto b
j:p=f
q=e
n:j=q
k=p
goto b
o:p=h
q=g+4
goto n
l:E= *_i32(a,uint32(h)+12)
if uint32(E)<=1{g=h
goto k
}
goto o
m:H= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[H].(func(*base.Module,int32))(m,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 27
}
func Fn25087(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,c,o,p,q,r,e,f,s,g,t,u,v,w int32
var x,h,i,y,z,j,A,k,B,C,D,E,F,G,H,d int32
l=m.G0
b=l-32
m.G0=b
n=int32(*_u8(a,uint32(l1)+116))
if n&16!=0{goto e
}
f:if l0==0{goto b
}
f= *_i32(a,uint32(l1)+108)
if f==0{goto b
}
s=int32(*_u8(a,uint32(l0)+1075))
if s&64==0{goto b
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto g
}
v= *(*int32)(unsafe.Add(a,_consts[171]))
if v<=0{goto b
}
h: *_i32(a,uint32(b)+4)=9237888
w= *_i32(a,uint32(f<<2)+uint32(_consts[172]))
*_i32(a,uint32(b))=w
Fn24499(m,l0,8614281,b)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
b:h=0
*_i32(a,uint32(l1)+108)=h
d=h
d:m.G0=b+32
return d
i:i=Fn24885(m,c,l0,0,b+28)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if i!=0{d=i
goto d
}
z= *_i32(a,uint32(b)+28)
if z==1{goto j
}
G=Fn24889(m,c,l0)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
d=G
goto d
e:c=l1+88
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o)+28)
if p!=0{goto k
}
q=int32(*_u16(a,uint32(c)+12))
r=int32(*_u16(a,uint32(c)+14))
e=int32(uint32(q&r&32)>>5)
l:if e!=0{goto i
}
goto f
k:e=1
goto l
g:t= *_i32(a,uint32(g)+4)
if t<=0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[171]))
if 0<u{goto h
}
goto b
c:return 0
j:if l0==0{goto a
}
j= *_i32(a,uint32(l1)+108)
if j==6{goto a
}
A=int32(*_u8(a,uint32(l0)+1075))
if A&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto m
}
D= *(*int32)(unsafe.Add(a,_consts[171]))
if D<=0{goto a
}
n: *_i32(a,uint32(b)+20)=9272815
E= *_i32(a,uint32(j<<2)+uint32(_consts[172]))
*_i32(a,uint32(b)+16)=E
Fn24499(m,l0,8614281,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
a: *_i32(a,uint32(l1)+108)=6
d=0
goto d
m:B= *_i32(a,uint32(k)+4)
if B<=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[171]))
if 0<C{goto n
}
goto a
goto a
}
func Fn25478(m*base.Module,l0 int32){a:=m.M
var c,b,i,l,n,o,p,q,r,s,t,u,v,w,f,g int32
var x,d,j,y,h,k int32
var e int64
c=l0+1332
b=l0+368
i=int32(*_u8(a,uint32(l0)+376))
switch i{case 0,2,3,6,8:goto a
case 1:goto d
case 4:goto e
case 5:goto f
case 7:goto g
default:}
s=int32(*_u8(a,uint32(l0+int32(uint32(i)>>3))+1626))
if int32(uint32(s)>>(uint(i&7)%32))&1!=0{goto a
}
switch i-10{case 0:goto h
default:case 2:goto i
}
a:e=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(l0)+492)=2
f=l0+428
g=l0+496
*_i32(a,uint32(f)+16)=g
*_i32(a,uint32(f)+4)=g
*_i32(a,uint32(f)+12)=g
*_i32(a,uint32(f)+8)=g
*_i32(a,uint32(f))=g
*_i32(a,uint32(f)+4)=l0+528
x= *_i32(a,uint32(l0)+444)
*_i32(a,uint32(l0)+444)=x+9
d=l0+448
if d==0{goto c
}
j= *_i32(a,uint32(d))
if j==24610599{goto c
}
Fn25566(m,c,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(d))=0
c:h=24610599
*_i32(a,uint32(d)+16)=h
*_i32(a,uint32(d)+12)=h
*_i32(a,uint32(d)+8)=h
*_i32(a,uint32(d)+4)=h
*_i32(a,uint32(d))=h
k=0
*_i32(a,uint32(l0)+488)=k
*_i64(a,uint32(l0)+480)=0
*_i32(a,uint32(l0)+468)=k
return
g:Fn25450(m,b,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
f:Fn25449(m,b,c)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
e:Fn25449(m,b,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0)+424)
Fn25566(m,c,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i64(a,uint32(l0)+472)=0
*_i32(a,uint32(l0)+424)=0
goto a
d:Fn25447(m,b,c)
a=m.M
l=m.ExcPending
if l==0{goto a
}
b:return
i:v=int32(*_u8(a,uint32(l0)+1616))
if v&2==0{goto a
}
Fn25454(m,b,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
h:t=int32(*_u8(a,uint32(l0)+1616))
if t&1==0{goto a
}
Fn25453(m,b,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
goto a
}
func Fn25920(m*base.Module,l0 int32){a:=m.M
var w,i,x,y,j,k,z,e,A,B,c,b,f,C,l,n int32
var D,g,E,o,F,p,q,d,r,s,G,H,h,t,u,v int32
var I int32
w= *_i32(a,uint32(l0)+384)
i=w+1
*_i32(a,uint32(l0)+384)=i
x= *_i32(a,uint32(l0)+368)
if uint32(i)<uint32(x){goto a
}
y=int32(*_u8(a,uint32(l0)+436))
if y==0{goto b
}
j=0
*_i32(a,uint32(l0)+384)=j
k=int32(*_u8(a,uint32(l0)+437))
z=int32(*_u8(a,uint32(l0)+224))
if z&2==j{goto d
}
d=k+1
c: *_u8(a,uint32(l0)+437)=uint8(d)
if 6<uint32(d&255){goto b
}
r= *_i32(a,uint32(l0)+392)
if r==0{goto a
}
s= *_i32(a,uint32(l0)+360)
G=int32(*_u8(a,uint32(l0)+441))
H=int32(*_u8(a,uint32(l0)+444))
h=G*H
if 8<=uint32(h){goto e
}
t=int32(uint32(h*s+7)>>3)
f:u=t+1
if u!=0{base.MemoryFill(m,r,int32(0),u)
return
}
a:return
b:v=0
Fn25911(m,l0,v,v,4)
a=m.M
I=m.ExcPending
if I!=0{goto g
}
goto a
h:c=e
i:b=c&255
f=int32(*_u8(a,uint32(b)+uint32(_consts[173])))
C=int32(*_u8(a,uint32(b)+uint32(_consts[174])))
l= -1
n=A+f+(C^l)
D=base.I32_div_u_s(n,f)
g=int32(*_u8(a,uint32(b)+uint32(_consts[175])))
E=int32(*_u8(a,uint32(b)+uint32(_consts[176])))
o=B+g+(E^l)
F=base.I32_div_u_s(o,g)
if base.B2i32(uint32(g)<=uint32(o))&base.B2i32(uint32(f)<=uint32(n))!=0{q=c
goto j
}
p=c+1
if uint32(b)<=5{c=p
goto i
}
q=p
j: *_i32(a,uint32(l0)+368)=D
*_i32(a,uint32(l0)+372)=F
d=q
goto c
d:e=k+1
if 6<uint32(e&255){d=e
goto c
}
A= *_i32(a,uint32(l0)+364)
B= *_i32(a,uint32(l0)+360)
goto h
e:t=s*int32(uint32(h)>>3)
goto f
g:return
}
func Fn26198(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,e,A,ag,B,b,c,k,ah,ai,f,aj,C,D,ak,E int32
var al,l,n,o,am,F,G,g,H,an,I,J,p,d,K,L int32
var j,h,N,i,ao,ap,O,aq,ar,q,P,Q,R,S,as,T int32
var at,au,av,aw,r,U,ax,s,V,W,t,u,ay,az,v,X int32
var Y,Z,aa,aA,ab,aB,aC,aD,aE,w,ac,aF,x,ad,ae,y int32
var z int32
af=m.G0
e=af-16
m.G0=e
A= *_i32(a,uint32(l1)+uint32(_consts[177]))
ag=int32(*_u8(a,uint32(A)+77))
if ag!=0{goto b
}
B=3
c:b=int32(*_u8(a,uint32(A)+76))
c=0
d:if c!=B{goto e
}
m.G0=e+16
return
b:B=1
goto c
e:k=0
if c!=0{goto f
}
f=k
g:aj= *_i32(a,uint32(l1)+64)
if base.B2i32(c!=k)==0{goto h
}
D= *_i32(a,uint32(l1)+uint32(_consts[177]))
ak= *_i32(a,uint32(D)+100)
E=0
al= *_i32(a,uint32(D)+96)
l=base.B2i32(ak!=E)
n=base.B2i32(al!=E)
i:o=1
*_i32(a,uint32(e+12))=(aj+int32(uint32(int32(1)<<(uint(n)%32))>>(uint(o)%32)))>>(uint(n)%32)
am= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(e+8))=(am+int32(uint32(o<<(uint(l)%32))>>(uint(o)%32)))>>(uint(l)%32)
F=6-f
G=int32(base.Ui32(int32(8))>>(uint(f)%32))
g=l1+c*44
H=g+13880
an= *_i32(a,uint32(l1)+52)
I=1
J=(an+int32(uint32(I<<(uint(f)%32))>>(uint(I)%32)))>>(uint(f)%32)
p= *_i32(a,uint32(e)+8)
d=k
a:K=d<<(uint(F)%32)-G
L=0
if L<K{goto j
}
j=L
k:if j<p{goto l
}
c=c+1
goto d
f:ah= *_i32(a,uint32(l1)+uint32(_consts[177]))
ai= *_i32(a,uint32(ah)+100)
f=base.B2i32(ai!=0)
goto g
h:C=0
l=C
n=C
goto i
j:j=K
goto k
l:h=d+1
N=h<<(uint(F)%32)-G
if N<p{goto m
}
i=p
n:if l2==0{goto o
}
if d==0{goto p
}
q:if i<J{d=h
goto a
}
ay= *_i32(a,uint32(g)+uint32(_consts[178]))
az= *_i32(a,uint32(g)+uint32(_consts[179]))
v=az<<(uint(b)%32)
X=1
Y=2
Z= *_i32(a,uint32(l0+c<<(uint(Y)%32)+40))
if b!=0{goto r
}
aa=Z
s:aA=base.B2i32(0<c)
ab=l0+aA<<2
aB= *_i32(a,uint32(ab)+32)
aC= *_i32(a,uint32(ab)+16)
if 0<c{goto t
}
w=0
u:ac= *_i32(a,uint32(l1)+64)
aF= *_i32(a,uint32(l1)+48)
if aF==ac{goto v
}
x=(ac+w)>>(uint(w)%32)
w:ad=x<<(uint(b)%32)
ae=d*v<<(uint(X)%32)+int32(int64(ay)+int64(int32(4)<<(uint(b)%32)))
y=ae
z=Y
x:if z!=0{goto y
}
Fn26206(m,ae,x,v,b)
a=m.M
d=h
goto a
m:i=N
goto n
o:if d!=0{goto z
}
A:if J<=i{d=h
goto a
}
Fn26199(m,l0,l1,c,i,d,b,0,H)
a=m.M
ap=m.ExcPending
if ap!=0{goto B
}
d=h
goto a
z:Fn26199(m,l0,l1,c,j-2,d,b,1,H)
a=m.M
ao=m.ExcPending
if ao==0{goto A
}
B:return
p:O=0
aq= *_i32(a,uint32(g)+uint32(_consts[180]))
ar= *_i32(a,uint32(g)+uint32(_consts[179]))
q=ar<<(uint(b)%32)
P=1
Q=2
R= *_i32(a,uint32(l0+c<<(uint(Q)%32)+40))
if b!=0{goto C
}
S=R
D:as=base.B2i32(0<c)
T=l0+as<<2
at= *_i32(a,uint32(T)+32)
au= *_i32(a,uint32(T)+16)
if 0<c{goto E
}
r=O
F:U= *_i32(a,uint32(l1)+64)
ax= *_i32(a,uint32(l1)+48)
if ax==U{goto G
}
s=(U+r)>>(uint(r)%32)
H:V=s<<(uint(b)%32)
W=O*q<<(uint(P)%32)+int32(int64(aq)+int64(int32(4)<<(uint(b)%32)))
t=W
u=Q
I:if u!=0{goto J
}
Fn26206(m,W,s,q,b)
a=m.M
goto q
C:S=R<<(uint(P)%32)
goto D
E:av= *_i32(a,uint32(l1)+uint32(_consts[177]))
aw= *_i32(a,uint32(av)+96)
r=base.B2i32(aw!=0)
goto F
G:s=au
goto H
J:if V!=0{goto K
}
L:t=int32(int64(t)+int64(q))
u=u-1
goto I
K:base.MemoryCopy(m,t,at<<(uint(b)%32)*j+S,V)
goto L
r:aa=Z<<(uint(X)%32)
goto s
t:aD= *_i32(a,uint32(l1)+uint32(_consts[177]))
aE= *_i32(a,uint32(aD)+96)
w=base.B2i32(aE!=0)
goto u
v:x=aC
goto w
y:if ad!=0{goto M
}
N:y=int32(int64(y)+int64(v))
z=z-1
goto x
M:base.MemoryCopy(m,y,aB<<(uint(b)%32)*(i-1)+aa,ad)
goto N
}
func Fn26811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,b,l,e,n,o,p,q,r,s,f,t,u,v,w,x int32
var y,z,A,B,C,D,g,E,c,F,G,H,h,I,X,J int32
var K,L,N,i,O,Y,P,Q,R,S,j,T,Z,U,V,k int32
var W,aa int32
d= -128
b=127
l=int32(*_u8(a,uint32(l4)))
e=128
n=base.I32_extend8_s(l^e)
o=int32(*_u8(a,uint32(l2)))
p=base.I32_extend8_s(o^e)
q=int32(*_u8(a,uint32(l5)))
r=base.I32_extend8_s(q^e)
s=p-r
if b<=s{f=b
}else{f=s
}
if f<= -128{t=d
}else{t=f
}
u=int32(*_u8(a,uint32(l3)))
v=o-u
w=31
x=v>>(uint(w)%32)
y=q-l
z=y>>(uint(w)%32)
A=base.B2i32(uint32(v^x-x)<=uint32(l1))&base.B2i32(uint32(y^z-z)<=uint32(l1))
if A!=0{B=0
}else{B=t
}
C=base.I32_extend8_s(u^128)
D=B+(n-C)*3
if D<= -128{g=d
}else{g=D
}
if 127<=g{E=b
}else{E=g
}
c=l0&E
if 123<=c{F=123
}else{F=c
}
G=base.I32_extend8_s(F+4)>>3
H=n-G
if 127<=H{h=b
}else{h=H
}
if h<= -128{I=d
}else{I=h
}
X=I^128
*_u8(a,uint32(l4))=uint8(X)
J=124
if J<=c{K=J
}else{K=c
}
L=3
N=C+base.I32_extend8_s(K+L)>>(uint(L)%32)
if 127<=N{i=127
}else{i=N
}
if i<= -128{O= -128
}else{O=i
}
Y=O^128
*_u8(a,uint32(l3))=uint8(Y)
P=1
if A!=0{Q=int32(uint32(G+P)>>(uint(P)%32))
}else{Q=0
}
R=base.I32_extend8_s(Q)
S=r-R
if 127<=S{j=127
}else{j=S
}
if j<= -128{T= -128
}else{T=j
}
Z=T^128
*_u8(a,uint32(l5))=uint8(Z)
U=127
V=R+p
if U<=V{k=U
}else{k=V
}
if k<= -128{W= -128
}else{W=k
}
aa=W^128
*_u8(a,uint32(l2))=uint8(aa)
return
}
func Fn27482(m*base.Module,l0 int32)int32{a:=m.M
var w,Q,x,c,y,b,R,z,d,A,B,C,h,i,S,j int32
var e,D,k,f,l,g,T,E,n,F,G,H,I,J,o,U int32
var V,W,X,K,Y,Z,p,aa int32
var ab,L,N,q,r,s,t,u,v,O,P int64
w=0
Q=m.G0
x=16
c=Q-x
m.G0=c
y= -1
b=l0+x
R= *_i32(a,uint32(b)+28)
if R==w{goto b
}
J=w
c:o=J
d:if o==0{p=y
goto a
}
U= *_i32(a,uint32(c)+12)
V= *_i32(a,uint32(l0)+8)
if uint32(V)<uint32(U){p=y
goto a
}
W=int32(*_i16(a,uint32(b)+26))
X= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(c)+12)
if K!=0{goto e
}
f:Z= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0))=Z
p=W+X<<3+10
a:aa= *_i32(a,uint32(b))
Fn38023(m,aa)
a=m.M
m.G0=c+16
return p
b:ab= *_i64(a,uint32(b)+16)
z= *_i32(a,uint32(b))
d=int32(*_i16(a,uint32(b)+26))
A=(d+17)>>3
B=0
if B<A{goto g
}
C=B
h:h= *_i32(a,uint32(b)+8)
i=C+h
S= *_i32(a,uint32(b)+4)
if uint32(S)<uint32(i){goto i
}
e=z
j:if-9<=d{goto k
}
I=h
l: *_i32(a,uint32(c+12))=I
J=e
goto c
g:C=A
goto h
i:j=Fn38025(m,z,i)
a=m.M
if j!=0{*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=j
e=j
goto j
}
*_i32(a,uint32(b)+28)= -1
o=0
goto d
k:L= -1
N=base.I64_extend_i32_u(d+16)
k=d+18
l=h
r=(ab+16383)&-32768|16384
t=N
v=L<<(uint(N)%64)^L
D=k
f=l
q=r
s=t
u=v
m:O=int64(uint64(q)>>(uint(s)%64))
*_u8(a,uint32(f+e))=uint8(O)
if O&256!=0{goto n
}
o:P=8
F=f+1
G=8
H=D-G
if G<H{k=H
l=F
r=q&u
t=s-P
v=int64(uint64(u)>>(uint(P)%64))
D=k
f=l
q=r
s=t
u=v
goto m
}
I=F
goto l
n:g=e+(f-1)
p:T=int32(*_u8(a,uint32(g)))
E=1
n=T+E
*_u8(a,uint32(g))=uint8(n)
if n&255!=n{g=g-E
goto p
}
goto o
e:Y= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,Y,o,K)
goto f
}
func Fn29128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,u,v,w,x,y,z,j,e,f,A,c,g int32
var B,k,l,b,d,n,h,o,p,i,C int32
q= *_i32(a,uint32(l1)+196)
if uint32(q-1)<2{goto a
}
r= *_i32(a,uint32(l0)+uint32(_consts[184]))
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l1)+876))
if s!=0{goto a
}
t=int32(*_u8(a,uint32(l1)+946))
if t!=0{goto a
}
u=int32(*_u8(a,uint32(l1)+1096))
if u!=0{goto a
}
v=int32(*_u8(a,uint32(l1)+302))
if v!=0{goto a
}
w=int32(*_u8(a,uint32(l1)+252))
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+1080)
if x!=2{goto a
}
y= *_i32(a,uint32(l1)+1032)
if y<2{goto a
}
z=int32(*_u8(a,uint32(l1)+1098))
if z!=0{return 1
}
a:j= *_i32(a,uint32(l0)+208)
if j<2{goto b
}
e=j-1
f=l0+4
c:if e==0{goto d
}
p= *_i32(a,uint32(f))
i= *_i32(a,uint32(p)+uint32(_consts[181]))
if i!=0{goto e
}
f:e=e-1
f=f+4
goto c
b:return 0
d:A= *_i32(a,uint32(l0)+228)
c=int32(*_u8(a,uint32(A)+uint32(_consts[182])))
g=l0+c<<2
B= *_i32(a,uint32(l0)+uint32(_consts[183]))
k=B-c
l=0
if l<k{goto g
}
b=l
h:d=b<<2
n=0
h=base.B2i32(d==n)
if h==n{goto i
}
j:if b!=0{goto k
}
l:if h==0{goto m
}
n:o=b<<5
if o!=0{goto o
}
p:if h==0{goto q
}
r: *_i32(a,uint32(l0)+208)=1
return 0
g:b=k
goto h
i:base.MemoryFill(m,g+12524,int32(0),d)
goto j
k:base.MemoryFill(m,l0+c+13524,int32(0),b)
goto l
m:base.MemoryFill(m,g+6524,int32(0),d)
goto n
o:base.MemoryFill(m,l0+c<<5+14024,int32(255),o)
goto p
q:base.MemoryFill(m,g+22024,int32(255),d)
goto r
e: *_i32(a,uint32(p)+uint32(_consts[181]))=0
C= *_i32(a,uint32(i))
*_i32(a,uint32(i))=C-1
goto f
}
func Fn29139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,e,s,t,f,u,v,g,h,i,j,N,k,O,P int32
var Q,w,x,y,z,A,B,C,D,l,n,o,p,R,E,S int32
var F,G,q,H,d,T,U,V,I,W,J,K,L,X,Y int32
var r int64
b=0
c= *_i32(a,uint32(l0)+uint32(_consts[185]))
e= *_i32(a,uint32(l0)+uint32(_consts[186]))
s= *_i32(a,uint32(l0)+uint32(_consts[187]))
if b<s{goto e
}
t=b
f:f= *_i32(a,uint32(l0)+uint32(_consts[188]))
u=0
if u<f{goto g
}
v=u
h:g=21276
h=b
i:if h!=t{goto j
}
r=0
*_i64(a,uint32(l0)+uint32(_consts[187]))=r
Q= *_i32(a,uint32(l0)+uint32(_consts[189]))
Fn26114(m,Q)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[190]))=r
*_i64(a,uint32(l0)+uint32(_consts[189]))=r
w=0
if w<e{goto k
}
x=w
l:y=0
if y<c{goto m
}
z=y
n:A=2
if l2<=A{goto o
}
B=l2
p:C=21244
D=B*C-C
l=21276
n=b
q:if n!=x{goto r
}
*_i32(a,uint32(l0)+uint32(_consts[187]))=e
*_i32(a,uint32(l0)+uint32(_consts[188]))=c
V= *_i32(a,uint32(l0)+uint32(_consts[191]))
I=1
W= *_i32(a,uint32(l0)+uint32(_consts[192]))
J= *_i32(a,uint32(W)+36)
K=(int32(int64(V)+int64(I<<(uint(J)%32)))-I)>>(uint(J)%32)
L=Fn26111(m,8,K<<2)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[189]))=L
if L==0{goto s
}
b: *_i32(a,uint32(l0)+uint32(_consts[193]))=K
*_i32(a,uint32(l0)+uint32(_consts[190]))=l1
*_i32(a,uint32(l0)+uint32(_consts[194]))=l2-1
return
e:t=s
goto f
g:v=f
goto h
j:i=v
j=g
t:if i==0{g=g+f*23792
h=h+1
goto i
}
N= *_i32(a,uint32(l0)+uint32(_consts[195]))
k=N+j
Fn29123(m,k+2484)
a=m.M
O=int32(*_u8(a,uint32(l0)+uint32(_consts[196])))
if O!=0{goto u
}
v:i=i-1
j=j+23792
goto t
u:P= *_i32(a,uint32(k))
Fn26114(m,P)
a=m.M
*_i32(a,uint32(k))=0
goto v
k:x=e
goto l
m:z=c
goto n
o:B=A
goto p
r:o=z
p=l
w:if o==0{l=l+c*23792
n=n+1
goto q
}
R= *_i32(a,uint32(l0)+uint32(_consts[195]))
E=R+p
Fn29142(m,E+2484,l0+243744,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if l3==0{goto c
}
F=0
G=19
if uint64(2147418112-base.I64_extend_i32_u(G))<uint64(base.I64_extend_i32_u(D)){d=F
goto d
}
q=Fn38022(m,D+G)
a=m.M
if q==0{d=F
goto d
}
H=(q+19)& -16
*_i32(a,uint32(H-4))=q
d=H
d: *_i32(a,uint32(E))=d
if d!=0{goto c
}
T= *_i32(a,uint32(l0)+uint32(_consts[197]))
Fn26098(m,T,2,8425398,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:o=o-1
p=p+23792
goto w
a:return
s:X= *_i32(a,uint32(l0)+uint32(_consts[197]))
Fn26098(m,X,2,8926708,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
goto b
}
func Fn29265(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,b,t,c,i,f,j,k,l,n,o,d,e,g int32
var h,u,p,v,w int32
var x int64
q=0
*_i32(a,uint32(l0)+3172)=l1
*_i64(a,uint32(l0)+1360)=0
if q<l2{r=256
}else{r=1024
}
s=m.G0
b=s+ -64
t=s+ -28
i=r
j=10
l=q
o=l0+1364
c=i
f=j
k=l
n=o
for{if c!=0{x=0
*_i64(a,uint32(t))=x
*_i64(a,uint32(t)+8)=x
*_u16(a,uint32(b)+32)=uint16(c)
*_u16(a,uint32(b)+30)=uint16(c)
*_u16(a,uint32(b)+26)=uint16(c)
*_u16(a,uint32(b)+24)=uint16(c)
*_u16(a,uint32(b)+18)=uint16(c)
d=0
*_u16(a,uint32(b)+16)=uint16(d)
*_i32(a,uint32(b)+10)=d
*_u16(a,uint32(b)+8)=uint16(c)
*_u16(a,uint32(b)+6)=uint16(d)
*_i32(a,uint32(b))=d
e=d-c
*_u16(a,uint32(b)+34)=uint16(e)
*_u16(a,uint32(b)+28)=uint16(e)
*_u16(a,uint32(b)+22)=uint16(e)
*_u16(a,uint32(b)+20)=uint16(e)
*_u16(a,uint32(b)+14)=uint16(e)
*_u16(a,uint32(b)+4)=uint16(e)
g=n
h=d
for{if base.B2i32(h==36)==0{u=4
p= *_i32(a,uint32(b+h))
*_i32(a,uint32(g-u))=p
*_i32(a,uint32(g))=l1*base.I32_extend16_s(p)+p>>16
g=g+8
h=h+u
continue
}
break
break
}
v=f<<2
*_i32(a,uint32(l0+3084+v))=c
*_i32(a,uint32(v+(l0+2996)))=8
w=1
i=int32(uint32(c)>>(uint(base.B2i32(l2==0)|base.B2i32(f<9))%32))
j=f-w
l=k+w
o=n-136
c=i
f=j
k=l
n=o
continue
}
break
break
}
*_i32(a,uint32(l0)+2992)=k
return
}
func Fn29290(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aJ,aK,aL,c,d,b,w,aa,x,y,aM,ab,aN,aO,aP,ac int32
var aQ,f,g,z,h,i,ad,r,aR,aS,A,B,ae,af,ag,k int32
var ah,C,s,t,D,E,ai,aj,ak,l,u,al,aT,aU,aV,F int32
var am,an,ao,n,ap,G,H,I,J,o,K,aW,aX,L,aY,aZ int32
var a0,a1,aq,ar,as,at,au,av,aw,ax,N,O,P,Q,R,e int32
var ay,a2,a3,a4,S,az,aA,aB,T,U,V,W,j,a5,a6,X int32
var a7,a8,a9,ba,bb,bc,bd,v,be,p,aC,bf,bg,aD,bh,Y int32
var aE,aF,aG,bi,bj,Z,aH,aI,bk,q int32
var bl int64
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto d
}
aL=m.G0
c=aL-32784
m.G0=c
d= *_i32(a,uint32(l2)+44)
b= *_i32(a,uint32(l2)+40)
w= *_i32(a,uint32(l2))
aa= *_i32(a,uint32(l2)+12)
x= *_i32(a,uint32(aa))
y= *_i32(a,uint32(l2)+8)
aM= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+12)=aM
ab=c+12
aN= *_i32(a,uint32(y))
aO= *_i32(a,uint32(y)+16)
aP=int32(*_i16(a,uint32(ab)))
ac=3
aQ=int32(*_i16(a,uint32(ab)+2))
f=aN+aO*(aP>>(uint(ac)%32))+aQ>>(uint(ac)%32)
g= *_i32(a,uint32(y)+16)
z= *_i32(a,uint32(aa)+16)
h= *_i32(a,uint32(l2)+16)
if h!=0{goto e
}
bb= *_i32(a,uint32(w)+12)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,g,x,z,l4)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
v=bc
c: *_i32(a,uint32(l5))=v
be=m.G0
p=be-16
m.G0=p
aC=int32(*_u8(a,uint32(l3)+8))
if aC==4{q=0
goto a
}
bl=int64(*_i32(a,uint32(l3)+24))
bf= *_i32(a,uint32(l3)+12)
bg=int32(*_u16(a,uint32(l1)+2))
aD= *_i32(a,uint32(l3))
bh=int32(*_u16(a,uint32(aD)+2))
Y=bg-bh
*_u16(a,uint32(p)+14)=uint16(Y)
aE=15
aF=base.I32_extend16_s(Y)>>(uint(aE)%32)
aG=Y^aF-aF
bi=int32(*_u16(a,uint32(l1)))
bj=int32(*_u16(a,uint32(aD)))
Z=bi-bj
*_u16(a,uint32(p)+12)=uint16(Z)
aH=base.I32_extend16_s(Z)>>(uint(aE)%32)
aI=Z^aH-aH
switch aC{case 0:goto f
case 1:goto g
default:q=0
case 3:goto h
}
a:m.G0=p+16
m.G0=c+32784
return q+v
d:base.Wasm_trap_unreachable()
for{}
e:i= *_i32(a,uint32(l2)+28)
ad= *_i32(a,uint32(l2)+24)
r= *_i32(a,uint32(l2)+20)
aR= *_i32(a,uint32(l0)+uint32(_consts[24]))
aS=int32(*_u8(a,uint32(aR)+140))
if aS&8!=0{goto i
}
if r!=0{goto j
}
S=0
if S<d{goto k
}
az=S
l:aA=0
if aA<b{goto m
}
aB=aA
n:T=c+16
U=h
V=f
W=S
o:if base.B2i32(W==az)==0{goto p
}
q:a8= *_i32(a,uint32(w)+12)
a9=m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c+16,b,x,z,l4)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
v=a9
goto c
i:A=int32(uint32(c+16)>>1)
if r!=0{goto r
}
F=0
if F<d{goto s
}
am=F
t:an=0
if an<b{goto u
}
ao=an
v:n=1
ap=b<<(uint(n)%32)
G=f<<(uint(n)%32)
H=h<<(uint(n)%32)
I=A<<(uint(n)%32)
J=F
w:if base.B2i32(J==am)==0{goto x
}
y:aZ= *_i32(a,uint32(w)+12)
a0=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,A,b,x,z,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
v=a0
goto c
r:B=0
if B<d{goto z
}
ae=B
A:af=0
if af<b{goto B
}
ag=af
C:k=1
ah=b<<(uint(k)%32)
C=r
s=f<<(uint(k)%32)
t=h<<(uint(k)%32)
D=B
E=A<<(uint(k)%32)
D:if base.B2i32(D==ae)==0{goto E
}
goto y
z:ae=d
goto A
B:ag=b
goto C
E:if i!=0{goto F
}
ai=t
G:if i!=0{goto H
}
aj=s
I:ak=0
l=ak
u=ak
J:if base.B2i32(u==ag)==0{goto K
}
C=C+ad
s=g<<(uint(k)%32)+s
t=t+ah
D=D+1
E=E+ah
goto D
F:ai=s
goto G
H:aj=t
goto I
K:al=int32(*_u8(a,uint32(u+C)))
aT=int32(*_u16(a,uint32(aj+l)))
aU=int32(*_u16(a,uint32(l+ai)))
aV=int32(uint32(al*aT+aU*(64-al)+32)>>6)
*_u16(a,uint32(l+E))=uint16(aV)
l=l+2
u=u+1
goto J
s:am=d
goto t
u:ao=b
goto v
x:o=0
K=ao
L:if K==0{G=G+g<<(uint(n)%32)
H=H+ap
I=I+ap
J=J+1
goto w
}
aW=int32(*_u16(a,uint32(o+H)))
aX=int32(*_u16(a,uint32(G+o)))
L=1
aY=int32(uint32(aW+aX+L)>>(uint(L)%32))
*_u16(a,uint32(o+I))=uint16(aY)
o=o+2
K=K-L
goto L
b:return 0
j:if i!=0{goto M
}
aq=b
N:if i!=0{goto O
}
ar=g
P:if i!=0{goto Q
}
as=h
R:if i!=0{goto S
}
at=f
T:au=0
if au<d{goto U
}
av=au
V:aw=0
if aw<b{goto W
}
ax=aw
X:N=c+16
O=at
P=r
Q=as
R=0
Y:if base.B2i32(av==R)==0{goto Z
}
goto q
M:aq=g
goto N
O:ar=b
goto P
Q:as=f
goto R
S:at=h
goto T
U:av=d
goto V
W:ax=b
goto X
Z:e=0
aa:if base.B2i32(ax==e)!=0{N=N+b
O=O+ar
P=P+ad
Q=Q+aq
R=R+1
goto Y
}
ay=int32(*_u8(a,uint32(P+e)))
a2=int32(*_u8(a,uint32(O+e)))
a3=int32(*_u8(a,uint32(e+Q)))
a4=int32(uint32(ay*a2+a3*(64-ay)+32)>>6)
*_u8(a,uint32(N+e))=uint8(a4)
e=e+1
goto aa
k:az=d
goto l
m:aB=b
goto n
p:j=0
ab:if base.B2i32(j==aB)!=0{T=T+b
U=U+b
V=V+g
W=W+1
goto o
}
a5=int32(*_u8(a,uint32(U+j)))
a6=int32(*_u8(a,uint32(j+V)))
X=1
a7=int32(uint32(a5+a6+X)>>(uint(X)%32))
*_u8(a,uint32(T+j))=uint8(a7)
j=j+X
goto ab
h:q=(base.I32_extend16_s(aG)+base.I32_extend16_s(aI))>>3
goto a
g:q=(base.I32_extend16_s(aG)+base.I32_extend16_s(aI))>>2
goto a
f:bk=Fn29264(m,p+12,bf,l3+16)
a=m.M
q=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(bk)*bl- -8192)>>14))
goto a
}
func Fn29368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,aj,ak,al,am,g,f,x,y,an,z,A,B,C,ao,D int32
var E,ap,aq,ar,F,as,at,au,G,av,aw,H,ax,ay,n,o int32
var I,p,q,J,K,az,aA,aB,aC,L,aD,aE,r,s,N,t int32
var u,O,P,Q,R,S,T,U,V,b,W,aF,aG,h,d,i int32
var e,aH,aI,aJ,aK,j,v,X,Y,aL,Z,aM,aN,aO,w,aP int32
var aQ,aa,ab,ac,ad,ae,af,ag,ah,ai,aR,aS,k,l,aT,aU int32
c=l1
aj=m.G0
ak=m.G4
if aj-ak<65536{goto e
}
al=m.G0
m.G0=al-32
am= *_i32(a,uint32(l0)+4048)
g= *_i32(a,uint32(am))
f=int32(*_u8(a,uint32(g)))
x=int32(*_u8(a,uint32(f)+uint32(_consts[198])))
y= *_i32(a,uint32(l0)+4092)
if y<0{goto f
}
z=x
g:A=z>>2
B=int32(*_u8(a,uint32(f)+uint32(_consts[199])))
C= *_i32(a,uint32(l0)+4084)
if C<0{goto h
}
D=B
i:E=D>>2
ap=int32(*_u8(a,uint32(f)+uint32(_consts[200])))
aq=int32(*_u8(a,uint32(f)+uint32(_consts[201])))
ar=int32(*_u8(a,uint32(f)+uint32(_consts[202])))
if A<=l2{goto a
}
if E<=l3{goto a
}
F=int32(int64(l2>>(uint(ap)%32)<<(uint(aq)%32))+int64(l3>>(uint(ar)%32)))+g+134
as=int32(*_u8(a,uint32(F)))
if as==c{goto j
}
if c==1{goto k
}
P=c<<2
Q= *_i32(a,uint32(P)+uint32(_consts[203]))
R=E-l3
if Q<R{goto l
}
S=R
m:T= *_i32(a,uint32(P)+uint32(_consts[204]))
U=A-l2
if T<U{goto n
}
V=U
o:b=int32(*_u8(a,uint32(c)+uint32(_consts[205])))
W=b<<2
aF= *_i32(a,uint32(W)+uint32(_consts[204]))
aG= *_i32(a,uint32(W)+uint32(_consts[203]))
h=0
p:if V<=h{goto a
}
d=l2+h
i=0
q:if S<=i{goto r
}
e=l3+i
aH=m.G0
aI=m.G4
if aH-aI<65536{goto s
}
aJ=m.G0
m.G0=aJ-32
aK= *_i32(a,uint32(l0)+4048)
j= *_i32(a,uint32(aK))
v=int32(*_u8(a,uint32(j)))
X=Fn29389(m,l0,v)
a=m.M
Y=Fn29390(m,l0,v)
a=m.M
aL=Fn29391(m,v,d,e)
a=m.M
if X<=d{goto b
}
if Y<=e{goto b
}
Z=aL+j+134
aM=int32(*_u8(a,uint32(Z)))
if aM==b{goto t
}
if b==1{goto u
}
aa=b<<2
ab= *_i32(a,uint32(aa)+uint32(_consts[203]))
ac=Y-e
if ab<ac{goto v
}
ad=ac
w:ae= *_i32(a,uint32(aa)+uint32(_consts[204]))
af=X-d
if ae<af{goto x
}
ag=af
y:ah=int32(*_u8(a,uint32(b)+uint32(_consts[205])))
ai=ah<<2
aR= *_i32(a,uint32(ai)+uint32(_consts[204]))
aS= *_i32(a,uint32(ai)+uint32(_consts[203]))
k=0
z:if ag<=k{goto b
}
l=0
A:if ad<=l{goto B
}
Fn29368(m,l0,ah,d+k,e+l)
a=m.M
l=l+aS
goto A
e:base.Wasm_trap_unreachable()
for{}
c:aU=m.G0
m.G0=aU+32
return
f:an= *_i32(a,uint32(l0)+24)
z=y>>(uint(an+3)%32)+x
goto g
h:ao= *_i32(a,uint32(l0)+20)
D=C>>(uint(ao+3)%32)+B
goto i
a:goto c
j: *_u8(a,uint32(g)+133)=uint8(c)
at= *_i32(a,uint32(l0)+uint32(_consts[206]))
au= *_i32(a,uint32(l0)+uint32(_consts[207]))
G=c<<2
av= *_i32(a,uint32(G)+uint32(_consts[208]))
aw= *_i32(a,uint32(G)+uint32(_consts[209]))
H=int32(*_u8(a,uint32(c)+uint32(_consts[210])))
ax=int32(*_u8(a,uint32(H)+uint32(_consts[211])))
ay=int32(*_u8(a,uint32(H)+uint32(_consts[212])))
n=au+l2
o=ay
C:if o!=0{goto D
}
p=at+l3
q=ax
E:if q!=0{goto F
}
goto c
D: *_u8(a,uint32(n))=uint8(av)
I=1
n=n+I
o=o-I
goto C
F: *_u8(a,uint32(p))=uint8(aw)
J=1
p=p+J
q=q-J
goto E
k:K=0
*_u8(a,uint32(F))=uint8(K)
*_u8(a,uint32(g)+133)=uint8(K)
az= *_i32(a,uint32(l0)+uint32(_consts[206]))
aA= *_i32(a,uint32(l0)+uint32(_consts[207]))
aB= *(*int32)(unsafe.Add(a,_consts[208]))
aC= *(*int32)(unsafe.Add(a,_consts[209]))
L=int32(*(*uint8)(unsafe.Add(a,_consts[213])))
aD=int32(*_u8(a,uint32(L)+uint32(_consts[211])))
aE=int32(*_u8(a,uint32(L)+uint32(_consts[212])))
r=aA+l2
s=aE
G:if s!=0{goto H
}
t=az+l3
u=aD
I:if u!=0{goto J
}
goto a
H: *_u8(a,uint32(r))=uint8(aB)
N=1
r=r+N
s=s-N
goto G
J: *_u8(a,uint32(t))=uint8(aC)
O=1
t=t+O
u=u-O
goto I
l:S=Q
goto m
n:V=T
goto o
r:h=h+aF
goto p
K:i=i+aG
goto q
s:base.Wasm_trap_unreachable()
for{}
d:aT=m.G0
m.G0=aT+32
goto K
b:goto d
t: *_u8(a,uint32(j)+133)=uint8(b)
aN= *_i32(a,uint32(l0)+uint32(_consts[206]))
aO= *_i32(a,uint32(l0)+uint32(_consts[207]))
Fn29392(m,aN+e,aO+d,b,b)
a=m.M
goto d
u:w=0
*_u8(a,uint32(Z))=uint8(w)
*_u8(a,uint32(j)+133)=uint8(w)
aP= *_i32(a,uint32(l0)+uint32(_consts[206]))
aQ= *_i32(a,uint32(l0)+uint32(_consts[207]))
Fn29392(m,aP+e,aQ+d,w,1)
a=m.M
goto b
v:ad=ab
goto w
x:ag=ae
goto y
B:k=k+aR
goto z
}
func Fn29464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var e,G,s,c,t,j,u,v,w,x,f,k,y,g,l,n int32
var H,z,o,p,I,h,q,r,A int32
var b,i,B,d,C,D,J,E,F int64
_=H
e=0
G=m.G0
s=512
c=G-s
m.G0=c
base.MemoryFill(m,c,e,s)
t= *_i32(a,uint32(l4<<2)+uint32(_consts[214]))
if e<t{j=t
}else{j=e
}
u=0
if u<l3{v=l3
}else{v=u
}
w=0
if w<l1{x=l1
}else{x=w
}
f=e
k=l2
for{if f==v{break
}
o=x
p=l0
d=int64(-9223372036854775807-1)
for{if o!=0{I= *_i32(a,uint32(p))
C= *_i64(a,uint32(l2+f<<9+I<<3))
if uint64(C)<uint64(d){D=C
}else{D=d
}
o=o-1
p=p+4
d=D
continue
}
break
break
}
h=c
q=j
r=k
for{if q!=0{J= *_i64(a,uint32(h))
E= *_i64(a,uint32(r))
if uint64(E)<uint64(d){F=E
}else{F=d
}
*_i64(a,uint32(h))=J+F
A=8
h=h+A
q=q-1
r=r+A
continue
}
break
break
}
f=f+1
k=k+512
continue
break
}
y=0
g=y
l=c
b=int64(-9223372036854775807-1)
n=y
for{if g==j{break
}
i= *_i64(a,uint32(l))
H=base.B2i32(uint64(i)<uint64(b))
if uint64(i)<uint64(b){z=g
}else{z=n
}
if uint64(i)<uint64(b){B=i
}else{B=b
}
g=g+1
l=l+8
b=B
n=z
continue
break
}
*_i32(a,uint32(l0+l1<<2))=n
m.G0=c+512
return b
}
func Fn29923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,q,b,r,s,f,t,J,K,g,L,N,h,c,u int32
var O,P,Q,v,d,i,w,x,y,z,A,R,e,j,B,k int32
var C,S,D,T,U,V,E,F,l,G,W,n,H,I int32
o=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(l4))=uint8(o)
if l1<2{goto a
}
if l1!=2{goto b
}
c=0
c:u=1
O=int32(*_u8(a,uint32(l0+u+c)))
P=int32(*_u8(a,uint32(l0+c)))
Q=O-P
*_u8(a,uint32(l4+u+c))=uint8(Q)
a:if 2<=l2{goto d
}
e:return
b:p=1
q=l1-p
b=0
f:r=l4+b
s=1
f=l0+b
t=int32(*_u8(a,uint32(f+s)))
J=int32(*_u8(a,uint32(f)))
K=t-J
*_u8(a,uint32(r+s))=uint8(K)
g=2
L=int32(*_u8(a,uint32(f+g)))
N=L-t
*_u8(a,uint32(r+g))=uint8(N)
h=b+g
if q&-2!=h{b=h
goto f
}
if q&p==0{goto a
}
c=h
goto c
d:v=1
d=l0
i=l4
w=o
x=v
g:y=l3+i
z=d+l3
A=int32(*_u8(a,uint32(z)))
R=A-w
*_u8(a,uint32(y))=uint8(R)
if base.B2i32(l1<2)==0{goto h
}
i:I=x+1
if I!=l2{d=z
i=y
w=A
x=I
goto g
}
goto e
h:e=l3
j=0
B=l1-v
j:k=1
C=d+e
S=int32(*_u8(a,uint32(C+k)))
D=d+j
T=int32(*_u8(a,uint32(D+k)))
U=int32(*_u8(a,uint32(C)))
V=int32(*_u8(a,uint32(D)))
E=T+U-V
F=0
if F<E{goto k
}
l=F
l:if 255<=l{goto m
}
G=l
n:W=S-G
*_u8(a,uint32(i+e+k))=uint8(W)
n=1
H=B-n
if H!=0{e=e+n
j=j+n
B=H
goto j
}
goto i
k:l=E
goto l
m:G=255
goto n
}
func Fn29953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){e:=m.M
var q,S,g,c,r,h,i,f,s,d,a,t,u,b,v,j int32
var w,x,y,k,z,A,B,C,D,E,F,G,H,l,I,J int32
var K,L,N,n,o,O,p,P,Q,R int32
if 0<l2{q=4
S= *(*int32)(unsafe.Add(e,uint32(l3-q)))
g=l0
c=S
r=l2
h=l3
i=l1-q
for{f= *(*int32)(unsafe.Add(e,uint32(i)))
s=i+4
d= *(*int32)(unsafe.Add(e,uint32(s)))
a=255
t=f&a
u=c&a-t
b=31
v=u>>(uint(b)%32)
j=24
w=int32(uint32(f)>>(uint(j)%32))
x=int32(uint32(c)>>(uint(j)%32))-w
y=x>>(uint(b)%32)
k=8
z=int32(uint32(f)>>(uint(k)%32))&a
A=int32(uint32(c)>>(uint(k)%32))&a-z
B=A>>(uint(b)%32)
C=d&a-t
D=C>>(uint(b)%32)
E=int32(uint32(d)>>(uint(j)%32))-w
F=E>>(uint(b)%32)
G=int32(uint32(d)>>(uint(k)%32))&a-z
H=G>>(uint(b)%32)
l=16
I=int32(uint32(f)>>(uint(l)%32))&a
J=int32(uint32(d)>>(uint(l)%32))&a-I
K=J>>(uint(b)%32)
L=int32(uint32(c)>>(uint(l)%32))&a-I
N=L>>(uint(b)%32)
if u^v-v+(x^y-y)+(A^B-B)-(C^D-D+(E^F-F)+(G^H-H)+(J^K-K))+(L^N-N)<=0{n=d
}else{n=c
}
o= -16711936
O= *(*int32)(unsafe.Add(e,uint32(g)))
p=16711935
P=(n&o+O&o)&o|(n&p+O&p)&p
*(*int32)(unsafe.Add(e,uint32(h)))=P
Q=4
R=r-1
if R!=0{g=g+Q
c=P
r=R
h=h+Q
i=s
continue
}
break
break
}
}else{}
return
}
func Fn30157(m*base.Module,l0 int32){a:=m.M
var n,o,p,q,d,r,D,b,s,f,t,g,e,u,E,c int32
var h,F,G,v,H,w,x,I,J,K,y,i,L,z,j,A int32
var k,N,O int32
var B,l,P,C int64
n= *_i32(a,uint32(l0)+12)
o=8
*_i32(a,uint32(l0)+12)=n-o
p= *_i32(a,uint32(l0)+4)
q=n+o
d=p>>(uint(q)%32)
*_i32(a,uint32(l0)+4)=p-d<<(uint(q)%32)
r=255
if d&r==r{O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=O+1
return
}
D= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+20)
B=base.I64_extend_i32_u(D+1)+base.I64_extend_i32_u(b)
if 4294967296<=uint64(B){goto d
}
s= *_i32(a,uint32(l0)+24)
f=base.I32_wrap_i64(B)
if uint32(s)<uint32(f){goto e
}
f:v=d&256
if v==0{goto a
}
if b==0{goto a
}
H= *_i32(a,uint32(l0)+16)
w=1
x=H+b-w
I=int32(*_u8(a,uint32(x)))
J=I+w
*_u8(a,uint32(x))=uint8(J)
a:K= *_i32(a,uint32(l0)+8)
if 0<K{goto g
}
k=b
h:N= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(N+k))=uint8(d)
*_i32(a,uint32(l0)+20)=k+1
return
d: *_i32(a,uint32(l0)+28)=1
return
e:l=1
t=s<<1
if uint32(f)<uint32(t){goto i
}
g=f
j:if uint32(g)<=1024{goto k
}
e=g
l:u=0
P=base.I64_div_u_s(int64(2147418112),l)
C=base.I64_extend_i32_u(e)
if 4294967295<uint64(l*C){c=u
goto b
}
if uint64(P)<uint64(C){c=u
goto b
}
E=Fn38022(m,e*base.I32_wrap_i64(l))
a=m.M
c=E
b:if c==0{goto m
}
h= *_i32(a,uint32(l0)+20)
if h==0{goto c
}
if h==0{goto c
}
F= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,c,F,h)
c:G= *_i32(a,uint32(l0)+16)
Fn38023(m,G)
a=m.M
*_i32(a,uint32(l0)+24)=e
*_i32(a,uint32(l0)+16)=c
goto f
i:g=t
goto j
k:e=1024
goto l
m: *_i32(a,uint32(l0)+28)=1
return
g:if v!=0{goto n
}
y= -1
o:i=b
p:L= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(L+i))=uint8(y)
z= *_i32(a,uint32(l0)+8)
j=1
*_i32(a,uint32(l0)+8)=z-j
A=i+j
if j<z{i=A
goto p
}
k=A
goto h
n:y=0
goto o
}
func Fn30412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,t,f,g,h,G,u,v,i,b,j,w,e,k,x,y int32
var l,z,n,o,A,p,B,C,q,c,D,r,s,E,F int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
t=d&3
f=l2
g=l3
h=l4
b:G= *_i32(a,uint32(l1))
u= *_i32(a,uint32(G+f<<2))
v= *_i32(a,uint32(g))
i=0
if base.B2i32(uint32(d)<4)==i{goto c
}
B=v
C=i
d:q=C+u
c=B
D=t
e:r=1
s=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(c+r))=uint8(s)
*_u8(a,uint32(c+2))=uint8(s)
*_u8(a,uint32(c))=uint8(s)
E=D-r
if E!=0{q=q+r
c=c+3
D=E
goto e
}
f:F=1
if 2<=h{f=f+F
g=g+4
h=h-F
goto b
}
a:return
c:b=v
j=i
g:w=1
e=j+u
k=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b+w))=uint8(k)
x=2
*_u8(a,uint32(b+x))=uint8(k)
*_u8(a,uint32(b))=uint8(k)
y=4
l=int32(*_u8(a,uint32(e+w)))
*_u8(a,uint32(b+y))=uint8(l)
*_u8(a,uint32(b+5))=uint8(l)
z=3
*_u8(a,uint32(b+z))=uint8(l)
n=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+7))=uint8(n)
*_u8(a,uint32(b+8))=uint8(n)
*_u8(a,uint32(b+6))=uint8(n)
o=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+11))=uint8(o)
*_u8(a,uint32(b+9))=uint8(o)
A=b+12
p=j+y
if d&-4!=p{b=A
j=p
goto g
}
if t==0{goto f
}
B=A
C=p
goto d
}
func Fn30414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,t,f,g,h,G,u,v,i,b,j,w,e,k,x,l int32
var y,z,n,o,A,p,B,C,q,c,D,r,s,E,F int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
t=d&3
f=l2
g=l3
h=l4
b:G= *_i32(a,uint32(l1))
u= *_i32(a,uint32(G+f<<2))
v= *_i32(a,uint32(g))
i=0
if base.B2i32(uint32(d)<4)==i{goto c
}
B=v
C=i
d:q=C+u
c=B
D=t
e:r=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(c+2))=uint8(r)
s=1
*_u8(a,uint32(c+s))=uint8(r)
*_u8(a,uint32(c))=uint8(r)
E=D-s
if E!=0{q=q+s
c=c+3
D=E
goto e
}
f:F=1
if 2<=h{f=f+F
g=g+4
h=h-F
goto b
}
a:return
c:b=v
j=i
g:w=2
e=j+u
k=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b+w))=uint8(k)
x=1
*_u8(a,uint32(b+x))=uint8(k)
*_u8(a,uint32(b))=uint8(k)
l=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+5))=uint8(l)
y=4
*_u8(a,uint32(b+y))=uint8(l)
z=3
*_u8(a,uint32(b+z))=uint8(l)
n=int32(*_u8(a,uint32(e+w)))
*_u8(a,uint32(b+8))=uint8(n)
*_u8(a,uint32(b+7))=uint8(n)
*_u8(a,uint32(b+6))=uint8(n)
o=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+11))=uint8(o)
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+9))=uint8(o)
A=b+12
p=j+y
if d&-4!=p{b=A
j=p
goto g
}
if t==0{goto f
}
B=A
C=p
goto d
}
func Fn30498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,b,Q,k,c,y,l,R,S,T,U,z,V,W,n int32
var A,B,C,D,E,F,o,X,Y,Z,aa,G,ab,ac,H,p int32
var I,q,r,s,t,u,J,K,L,N,v,d,w,x,ad,ae int32
var O,af,ag,ah,P,e,f,g,h int32
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(b)+416)
if Q!=0{v=l1
d=l2
w=j
x=i
goto c
}
if 24<l2{goto d
}
k=l1
c=l2
y=j
l=i
e:if l==0{goto f
}
n=y
A=l
g:B=1
C=n+B
D=A-B
E=int32(*_u8(a,uint32(n)))
if E==255{goto h
}
t=C
u=D
J=E
i:K=8
L=J|k<<(uint(K)%32)
N=c+K
if c<17{k=L
c=N
y=t
l=u
goto e
}
e=L
f=N
g=t
h=u
a: *_i32(a,uint32(l0)+12)=f
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=h
*_i32(a,uint32(l0))=g
return 1
c:if l3<=d{goto j
}
ad= *_i32(a,uint32(b)+444)
ae= *_i32(a,uint32(ad)+16)
if ae==0{goto k
}
l:P=25
e=v<<(uint(P-d)%32)
f=P
g=w
h=x
goto a
d:e=l1
f=l2
g=j
h=i
goto a
f:R= *_i32(a,uint32(b)+24)
S= *_i32(a,uint32(R)+12)
T=m.T0[S].(func(*base.Module,int32)int32)(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{goto m
}
z= *_i32(a,uint32(b)+24)
V= *_i32(a,uint32(z)+4)
W= *_i32(a,uint32(z))
n=W
A=V
goto g
b:return 0
m:return 0
h:F=C
o=D
n:if o!=0{goto o
}
X= *_i32(a,uint32(b)+24)
Y= *_i32(a,uint32(X)+12)
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{goto p
}
G= *_i32(a,uint32(b)+24)
ab= *_i32(a,uint32(G)+4)
ac= *_i32(a,uint32(G))
H=ab
p=ac
q:I=1
q=p+I
r=H-I
s=int32(*_u8(a,uint32(p)))
if s==255{F=q
o=r
goto n
}
if s!=0{goto r
}
t=q
u=r
J=255
goto i
o:H=o
p=F
goto q
p:return 0
r: *_i32(a,uint32(b)+416)=s
v=k
d=c
w=q
x=r
goto c
j:e=v
f=d
g=w
h=x
goto a
k:O= *_i32(a,uint32(b))
*_i32(a,uint32(O)+20)=117
af= *_i32(a,uint32(O)+4)
m.T0[af].(func(*base.Module,int32,int32))(m,b,-1)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(b)+444)
*_i32(a,uint32(ah)+16)=1
goto l
}
func Fn30757(m*base.Module,l0 int32){a:=m.M
var y,z,A,h,d,b,B,C,e,i,j,k,D,E,l,F int32
var n,o,p,G,H,q,I,c,r,s,J,t,K,L,u,N int32
var f,v,g,O,P,Q,R,w,x,S,T,U int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
m.G0=A-32
h= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(h)+96)
b= *_i32(a,uint32(d)+8)
B= *_i32(a,uint32(d)+12)
C=int32(*_u8(a,uint32(h)+10))
if C&1!=0{goto d
}
e:q= *_i32(a,uint32(B)+68)
if q!=0{goto f
}
g:c= *_i32(a,uint32(l0)+156)
if c==0{goto h
}
r= *_i32(a,uint32(c)+4)
if r&1!=0{goto i
}
*_i32(a,uint32(l0)+88)=0
g=c
j:O= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(O)+1))
if P&2==0{goto k
}
x=g
l:S= *_i32(a,uint32(b)+8)
m.T0[S].(func(*base.Module,int32,int32))(m,b,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+156)=0
m:U=m.G0
m.G0=U+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e= *_i32(a,uint32(l0)+156)
if e==0{goto b
}
i= *_i32(a,uint32(e)+4)
if i&2==0{goto b
}
j= *_i32(a,uint32(l0)+152)
k= *_i32(a,uint32(j))
if k!=0{goto n
}
n=e
o=i
o: *_i32(a,uint32(j))=0
*_i32(a,uint32(n)+4)=o& -3
b:p= *_i32(a,uint32(l0)+152)
if p!=0{goto p
}
q: *_i32(a,uint32(l0)+152)=0
goto e
n:D= *_i32(a,uint32(b)+8)
m.T0[D].(func(*base.Module,int32,int32))(m,b,k)
a=m.M
E=m.ExcPending
if E==0{l= *_i32(a,uint32(l0)+156)
F= *_i32(a,uint32(l)+4)
n=l
o=F
goto o
}
a:return
p:G= *_i32(a,uint32(b)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,b,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto q
f:m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto g
h: *_i32(a,uint32(l0)+88)=0
goto m
i:s= *_i32(a,uint32(l0)+88)
if s!=0{goto r
}
f=c
v=r
s: *_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(f)+4)=v& -2
g=f
goto j
r:J= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(J)+100)
K= *_i32(a,uint32(t)+8)
m.T0[K].(func(*base.Module,int32,int32))(m,t,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
u= *_i32(a,uint32(l0)+156)
N= *_i32(a,uint32(u)+4)
f=u
v=N
goto s
k:Q= *_i32(a,uint32(g))
Fn30731(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(w))=0
x=w
goto l
}
func Fn30910(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,p,q,G,H,e,I,r,s,J,t,b,K,u,v,f int32
var w,g,h,L,j,N,x,O,y,P,k,z,A,l,n,B int32
var Q,C,D,E,c,o,F,d int32
i=0
p= *_i32(a,uint32(l0)+784)
if p==i{goto d
}
e=p
e:I= *_i32(a,uint32(e)+4)
if I==0{goto f
}
g:t= *_i32(a,uint32(e))
if uint32(l1)<uint32(t){goto h
}
b=t
i:K=int32(*_u8(a,uint32(l0)+781))
if K!=0{goto j
}
if b==0{goto k
}
E=b<<2
if E==0{c=b
goto a
}
base.MemoryFill(m,l2,int32(0),E)
c=b
a:o=0
if uint32(l1)<=uint32(c){d=o
goto b
}
F=(l1-c)<<2
if F==0{d=o
goto b
}
base.MemoryFill(m,l2+c<<2,int32(0),F)
d=o
b:return d
d:q=Fn30911(m,l0,0)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if q!=0{d=q
goto b
}
H= *_i32(a,uint32(l0)+784)
e=H
goto e
c:return 0
f:r=0
s=Fn30909(m,l0,r,r,1)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if s!=0{d=s
goto b
}
goto g
h:b=l1
goto i
j:if b==0{goto l
}
u=b&3
v= *_i32(a,uint32(e)+8)
if 4<=uint32(b){goto m
}
z=i
n:A=z<<2
l=v+A
n=l2+A
B=u
o:Q= *_i32(a,uint32(l))
*_i32(a,uint32(n))=Q
C=4
D=B-1
if D!=0{l=l+C
n=n+C
B=D
goto o
}
c=b
goto a
l:c=0
goto a
m:f=0
w=i
p:g=f+l2
h=f+v
L= *_i32(a,uint32(h))
*_i32(a,uint32(g))=L
j=4
N= *_i32(a,uint32(h+j))
*_i32(a,uint32(g+j))=N
x=8
O= *_i32(a,uint32(h+x))
*_i32(a,uint32(g+x))=O
y=12
P= *_i32(a,uint32(h+y))
*_i32(a,uint32(g+y))=P
k=w+j
if b&-4!=k{f=f+16
w=k
goto p
}
if u==0{c=b
goto a
}
z=k
goto n
k:c=0
goto a
}
func Fn31040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,d,g,l,p,q,r,s,t,u,h,e,f,i,n int32
var v,w,x,y,z,A,B,C,j,k,D,E,F,G,c int32
o=m.G0
b=o-16
m.G0=b
d=7
g= *_i32(a,uint32(l0)+8)
if g&8==0{c=d
goto a
}
l=l3&16
if l==0{goto e
}
s=int32(*_u8(a,uint32(l0)+305))
if s==0{c=d
goto a
}
t= *_i32(a,uint32(l0)+4)
if t&2147418112|g&32768==0{goto b
}
u=int32(*_u8(a,uint32(l0)+788))
if u&16==0{c=d
goto a
}
b:if l2==0{goto f
}
h=int32(uint32(l)>>4)
e=0
if l2==1{k=e
goto c
}
f=l4
i=e
g:n=l1+i
v= *_i32(a,uint32(l0)+580)
w= *_i32(a,uint32(v)+168)
m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,h,n,b+12,b+14)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
y=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(f))=y
z= *_i32(a,uint32(l0)+580)
A= *_i32(a,uint32(z)+168)
m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,h,n+1,b+12,b+14)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
C=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(f+4))=C
j=i+2
if l2&-2!=j{f=f+8
i=j
goto g
}
if l2&1!=0{k=j
goto c
}
c=e
a:m.G0=b+16
return c
e:p=int32(*_u16(a,uint32(l0)+250))
if p==0{c=d
goto a
}
q= *_i32(a,uint32(l0)+4)
if q&2147418112|g&32768==0{goto b
}
r=int32(*_u8(a,uint32(l0)+788))
if r&2!=0{goto b
}
c=d
goto a
f:c=0
goto a
c:D= *_i32(a,uint32(l0)+580)
E= *_i32(a,uint32(D)+168)
m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,h,l1+k,b+12,b+14)
a=m.M
F=m.ExcPending
if F==0{G=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(l4+k<<2))=G
c=e
goto a
}
d:return 0
}
func Fn31217(m*base.Module,l0 int32){a:=m.M
var X,E,n,F,o,Y,Z,c,G,j,g,H,I,aa,f,p int32
var q,r,s,J,t,k,ab,ac,K,L,u,d,ad,v,e,w int32
var ae,l,b,af,ag,h,N,O,x,ah,P,ai,Q,R,y,aj int32
var ak,i,z,S,al,am,T,A,U,V,B,C,D,W int32
X= *_i32(a,uint32(l0)+32)
E=X+1
n= *_i32(a,uint32(l0)+48)
if uint32(n)<uint32(E){goto f
}
F=n
g:o= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(o)+524)
Z= *_i32(a,uint32(o)+528)
c=F
G=n
h:j= *_i32(a,uint32(l0)+52)
if uint32(j)<uint32(c){d=c
goto a
}
g= *_i32(a,uint32(l0)+56)
H= *_i32(a,uint32(l0)+60)
if H==0{goto i
}
J=H+(c-G)<<1
if uint32(Y+Z)<uint32(J){d=c
goto a
}
t=c
k=J
j:ab=int32(*_u8(a,uint32(k+1)))
ac=int32(*_u8(a,uint32(k)))
K=ab|ac<<8
if K!=0{goto k
}
l:u=t+1
if uint32(u)<=uint32(j){t=u
k=k+2
goto j
}
d=u
a:ad= *_i32(a,uint32(l0)+44)
v=ad+1
e= *_i32(a,uint32(l0)+40)
if uint32(v)<uint32(e){goto m
}
n:V= -1
o:if 0<=V{goto p
}
B= -1
C=0
c: *_i32(a,uint32(l0)+36)=C
*_i32(a,uint32(l0)+32)=B
return
f:F=E
goto g
p:D= *_i32(a,uint32(l0)+48)
if uint32(D)<uint32(d){goto q
}
W=D
r:c=W
G=D
goto h
i:I=g+j
aa= *_i32(a,uint32(o)+16)
f=c
s:p=f+g
q=p&65535
if uint32(aa)<=uint32(q){goto t
}
if q!=0{B=f
C=q
goto c
}
r=f
d:s=r+1
if uint32(s)<=uint32(j){f=s
goto s
}
d=s
goto a
t:if p<0{goto u
}
v:if 65535<p{d=f
goto a
}
if 65535<I{r=65536-g
goto d
}
d=f
goto a
u:if 0<=I{r=0-g
goto d
}
goto v
k:L=(K+g)&65535
if L!=0{B=t
C=L
goto c
}
goto l
m:w=1
ae= *_i32(a,uint32(l0)+16)
l=v
b=ae+v<<(uint(w)%32)
w:af=int32(*_u8(a,uint32(b+15)))
ag=int32(*_u8(a,uint32(b+14)))
h=8
N=af|ag<<(uint(h)%32)
*_i32(a,uint32(l0)+52)=N
O=b+e<<(uint(w)%32)
x=16
ah=int32(*_u8(a,uint32(O+x)))
P=17
ai=int32(*_u8(a,uint32(O+P)))
Q=ah<<(uint(h)%32)|ai
*_i32(a,uint32(l0)+48)=Q
R=int32(*_u16(a,uint32(b+e<<2+x)))
*_i32(a,uint32(l0)+56)=base.I32_extend16_s(R<<(uint(h)%32)|int32(uint32(R)>>(uint(h)%32)))
y=b+e*6
aj=int32(*_u8(a,uint32(y+x)))
ak=int32(*_u8(a,uint32(y+P)))
i=aj<<(uint(h)%32)|ak
if uint32(l)<uint32(e-w){goto b
}
if Q!=65535{goto b
}
if N!=65535{goto b
}
z=0
if i==z{A=z
goto e
}
S= *_i32(a,uint32(l0))
al= *_i32(a,uint32(S)+524)
am= *_i32(a,uint32(S)+528)
if uint32(i+y+18)<=uint32(al+am){goto b
}
*_i32(a,uint32(l0)+56)=1
A=z
e: *_i32(a,uint32(l0)+44)=l
*_i32(a,uint32(l0)+60)=A
V=0
goto o
x:U=l+1
if e!=U{l=U
b=b+2
goto w
}
goto n
b:if i==65535{goto x
}
if i!=0{goto y
}
T=0
z:A=T
goto e
y:T=b+e*6+i+16
goto z
q:W=d
goto r
}
func Fn31285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,b,j,u,d,v,w,k,x,e,f,y,z,l int32
var g,A,n,o,p,h,B,C,D,E,q,F,G,H,I,J int32
var c int32
var i int64
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
b=t-16
m.G0=b
j=0
*_i32(a,uint32(l0)+300)=j
u= *_i32(a,uint32(l0)+556)
d=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1296128080,l1,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+12)=d
if d&255==142{goto e
}
e=d
f:if e!=0{c=e
goto b
}
f=l0+268
if d==0{goto g
}
h=Fn30831(m,l1,25741264,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+12)=h
if h!=0{c=h
goto b
}
C=int32(*_u16(a,uint32(l0)+272))
*_i32(a,uint32(l0)+300)=C
h:D=0
*_u16(a,uint32(l0)+298)=uint16(D)
i=0
*_i64(a,uint32(l0)+290)=i
*_i64(a,uint32(l0)+282)=i
*_i64(a,uint32(l0)+274)=i
E= *_i32(a,uint32(l0)+268)
if E<65536{goto c
}
q=Fn30831(m,l1,25741280,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{c=q
goto b
}
G=int32(*_u16(a,uint32(l0)+288))
if uint32(G)<=63{goto i
}
j:I=int32(*_u16(a,uint32(l0)+284))
if uint32(I)<65532{goto c
}
J=65531
*_u16(a,uint32(l0)+284)=uint16(J)
c:c=0
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:w= *_i32(a,uint32(l0)+556)
k=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1835104368,l1,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+12)=k
e=k
goto f
g:y=Fn30806(m,l1,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(f))=y
l= *_i32(a,uint32(b)+12)
if l!=0{c=l
goto b
}
g=Fn30829(m,l1,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= *_i32(a,uint32(b)+12)
if n!=0{c=n
goto b
}
*_i32(a,uint32(l0)+300)=g
o=65535
if uint32(o)<=uint32(g){goto k
}
p=g
l: *_u16(a,uint32(l0)+272)=uint16(p)
goto h
k:p=o
goto l
i:H=64
*_u16(a,uint32(l0)+288)=uint16(H)
goto j
}
func Fn31312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,f,d,q,y,g,h,i,e,z,A,r,j,k,l,s int32
var t,n,B,C,D,u,E,F,G,b,H,I,v,J,K,o int32
var w,L,N,O,P,x,c int32
p= *_i32(a,uint32(l4)+8)
if p==0{goto d
}
F= *_i32(a,uint32(l4)+4)
G= *_i32(a,uint32(l4))
if uint32(F)<uint32(G){b=p
goto b
}
e:c=0
a:return c
b: *_i32(a,uint32(l4)+8)=b+2
H=int32(*_u8(a,uint32(b)+1))
I=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l4)+8)=b+4
v=8
*_i32(a,uint32(l2))=H|I<<(uint(v)%32)
J=int32(*_u8(a,uint32(b)+3))
K=int32(*_u8(a,uint32(b)+2))
o=J|K<<(uint(v)%32)
*_i32(a,uint32(l3))=o
w=0
L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(l0)+16)
if uint32(N)<=uint32(L){c=w
goto a
}
if o!=65535{goto f
}
c:P= *_i32(a,uint32(l4)+4)
x=1
*_i32(a,uint32(l4)+4)=P+x
return x
d:f=0
d= *_i32(a,uint32(l0)+928)
if d==f{c=f
goto a
}
q=int32(*_u16(a,uint32(d)+2))
if q==0{c=f
goto a
}
y= *_i32(a,uint32(d)+8)
g=f
h=q
g:i=int32(uint32(h-g)>>1)+g
e=y+i*6
z=int32(*_u8(a,uint32(e)))
A=int32(*_u8(a,uint32(e)+1))
r=z<<8|A
if uint32(r)<uint32(l1){goto h
}
if uint32(r)<=uint32(l1){goto i
}
j=g
k=i
j:if uint32(j)<uint32(k){g=j
h=k
goto g
}
goto e
i:l=0
s=int32(*_u16(a,uint32(e)+4))
t=8
n=(s<<(uint(t)%32)|int32(uint32(s)>>(uint(t)%32)))&65535
if n==l{c=l
goto a
}
B=int32(*_u16(a,uint32(d)+4))
C=int32(*_u8(a,uint32(e)+3))
D=int32(*_u8(a,uint32(e)+2))
u=C|D<<8
if uint32(B)<uint32(u+n){c=l
goto a
}
*_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=n
E= *_i32(a,uint32(d)+12)
b=E+u<<2
goto b
h:j=i+1
k=h
goto j
f:O=int32(*_u16(a,uint32(l0)+712))
if uint32(O)<=uint32(o){c=w
goto a
}
goto c
goto c
}
func Fn31325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,w,x,y,b,l,z,n,A,o,p,B,c,C,D,d int32
var q,e,E,j,f,k,r,s,t,u,F,g,h,G,H,I int32
var v int32
i=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-16
m.G0=b
l= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(b)+4)=0
z= *_i32(a,uint32(l0)+556)
n=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1398163232,l1,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+12)=n
if n!=0{h=i
goto b
}
o= *_i32(a,uint32(b)+8)
if uint32(o)<24{g=i
goto c
}
p=Fn30818(m,l1,o,b+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+12)=p
if p!=0{h=i
goto b
}
c=Fn30728(m,l,16,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
if D!=0{h=c
goto b
}
d= *_i32(a,uint32(b)+4)
q=int32(*_u16(a,uint32(d)))
e=8
E=q<<(uint(e)%32)|int32(uint32(q)>>(uint(e)%32))
*_u16(a,uint32(c))=uint16(E)
j= *_i32(a,uint32(d)+2)
f=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(j,e)
if uint32(f)<10{g=c
goto c
}
k= *_i32(a,uint32(b)+8)
if uint32(k-14)<uint32(f){g=c
goto c
}
r=f+d
*_i32(a,uint32(c)+4)=r
s=int32(*_u16(a,uint32(r)))
t=8
u=s<<(uint(t)%32)|int32(uint32(s)>>(uint(t)%32))
*_u16(a,uint32(c)+2)=uint16(u)
if uint32(k)<uint32(f+u&65535*12+2){g=c
goto c
}
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(l0)+932)=c
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F|65536
v=0
e:m.G0=b+16
return v
d:base.Wasm_trap_unreachable()
for{}
a:return 0
b:Fn30820(m,l1,b+4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn30730(m,l,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+932)=0
I= *_i32(a,uint32(b)+12)
v=I
goto e
c: *_i32(a,uint32(b)+12)=8
h=g
goto b
}
func Fn31328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,v,w,x,e,y,z,i,A,B,c,j,k,l,C,n int32
var D,o,E,F,G,f,g,H,I,J,p,b,K,h,V,W int32
var X,Y,q,L,r,N,O,P,s,t,Q,R,Z,S,T,U int32
var u int32
d=0
v=l1& -4
if v==d{goto b
}
w=l1-4
x=int32(uint32(w)>>2)
if x==0{goto c
}
e=l0
y=d
z=(x+1)&2147483646
d:i= *_i32(a,uint32(e+4))
A=16
B= -16711936
c=8
j= *_i32(a,uint32(e))
k=int32(uint32((i^base.I32_rotr(i,A))&B)>>(uint(c)%32))^base.I32_rotr(i,c)+(int32(uint32((j^base.I32_rotr(j,A))&B)>>(uint(c)%32))^base.I32_rotr(j,c)+y)
l=e+c
C=z-2
if C!=0{e=l
y=k
z=C
goto d
}
if w&4!=0{F=l
G=k
goto e
}
n=l
D=k
f:o= *_i32(a,uint32(n))
E=8
F=n+4
G=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(o,E)+D
e:f=F
g=G
H=l1& -4
g:if uint32(l1)<=uint32(H){u=g
goto a
}
I=l1&3
J=24
if uint32(v-l1)<=4294967292{goto h
}
N=f
O=J
P=g
i:s=N
t=O
Q=P
R=I
j:Z=int32(*_u8(a,uint32(s)))
S=int32(int64(Z<<(uint(t)%32))+int64(Q))
T=1
U=R-T
if U!=0{s=s+T
t=t-8
Q=S
R=U
goto j
}
u=S
a:return u
b:f=l0
g=d
H=0
goto g
c:n=l0
D=d
goto f
h:p=0
b=J
K=g
k:h=f+p
V=int32(*_u8(a,uint32(h+3)))
W=int32(*_u8(a,uint32(h)))
X=int32(*_u8(a,uint32(h+1)))
Y=int32(*_u8(a,uint32(h+2)))
q=int32(int64(V<<(uint(b-24)%32))+int64(int32(int64(int32(int64(int32(int64(W<<(uint(b)%32))+int64(K)))+int64(X<<(uint(b-8)%32))))+int64(Y<<(uint(b-16)%32)))))
L=b-32
r=p+4
if r!=0{p=r
b=L
K=q
goto k
}
if I==0{u=q
goto a
}
N=f+r
O=L
P=q
goto i
}
func Fn31924(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var w,b,n,x,y,z,A,i,o,c,B,d,k,j,C,p int32
var D,E,F,G,q,H,I,J,e,f,r,g,K,s,L,N int32
var O,P,Q int32
var t,h int64
var u,l,v float64
_,_,_=B,N,P
w=m.G0
b=w-400
m.G0=b
n= *_i32(a,uint32(l0)+112)
if n==0{goto f
}
y= *_i32(a,uint32(l3)+4)
if y!= -1{goto a
}
if base.F64_ne(l1,l1)!=0{goto a
}
z=int32(*_u8(a,uint32(n)+uint32(_consts[215])))
if z&1==0{goto a
}
t=base.I64_reinterpret_f64(l1)
if 9218868437227405312<uint64(t&9223372036854775807){l=math.Float64frombits(uint64(0x7ff8000000000000))
goto d
}
u=math.Float64frombits(uint64(0x7ff0000000000000))
if base.F64_eq(base.F64_abs(l1),u)!=0{l=u
goto d
}
if t<0{goto g
}
l=base.F64_floor(l1)
d:v=l
h:if base.F64_gt(l1,float64(2.147483647e+09))!=0{goto a
}
if base.F64_le(l1,float64(-2.147483648e+09))!=0{goto a
}
if base.F64_ne(l1,v)!=0{goto a
}
Fn31925(m,l0,base.I32_trunc_sat_f64_s(l1),base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)),l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
e:m.G0=b+400
return l2
f:Fn35503(m,l2)
a=m.M
x=m.ExcPending
if x==0{goto e
}
b:return 0
a:i=0
*_i32(a,uint32(b)+380)=i
o=8
c=b+o
*_i32(a,uint32(c))=25842336
B=Fn32068(m,b+12)
a=m.M
*_i32(a,uint32(c)+280)=i
*_u8(a,uint32(c)+148)=uint8(i)
*_i32(a,uint32(c)+144)=o
*_i32(a,uint32(c)+140)=b+160
*_u8(a,uint32(c)+136)=uint8(i)
*_i32(a,uint32(c))=25858020
d=b+296
h=0
*_i64(a,uint32(d)+8)=h
k=0
*_u8(a,uint32(d)+4)=uint8(k)
*_u16(a,uint32(d)+16)=uint16(k)
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+48)=h
*_u16(a,uint32(d)+56)=uint16(k)
*_i32(a,uint32(d))=25855028
j=b+360
C=17
*_u8(a,uint32(j)+10)=uint8(C)
p=0
*_u16(a,uint32(j)+8)=uint16(p)
*_i32(a,uint32(j)+4)=p
*_i32(a,uint32(j))=25849780
*_i32(a,uint32(c)+364)=9844351
Fn32429(m,d,l1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l0)+112)
Fn32450(m,E+752,c,b+380)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(b)+380)
if 0<G{goto c
}
q=int32(*_i16(a,uint32(l2)+4))
H= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(l3)+8)=0
I=Fn32094(m,c,l3,b+380)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if q<0{goto i
}
e=q>>5
j:if e==0{goto c
}
if I==0{goto c
}
f=b+384
r=0
*_u16(a,uint32(f)+12)=uint16(r)
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f))=25842484
*_i32(a,uint32(f)+4)=r
if e==0{goto c
}
g= *_i32(a,uint32(f)+8)
K= *_i32(a,uint32(g)+4)
if K== -1{goto c
}
s= *_i32(a,uint32(g)+8)
if s== -1{goto c
}
*_i32(a,uint32(g)+8)=e+s
L= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=L+e
c: *_i32(a,uint32(b)+388)=l2
*_i32(a,uint32(b)+384)=26254056
N=Fn32091(m,c,b+384,b+380)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=Fn32623(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto e
g:v=base.F64_ceil(l1)
goto h
i:e=H
goto j
}
func Fn32080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,b,x,h,y,z,A,B,k,C,l,D,E,F,d int32
var i,n,o,e,f,G,p,q,r,H,s,t,I,J,u,K int32
var v,L,w,j int32
c=0
g= *_i32(a,uint32(l3))
if c<g{j=c
goto a
}
if l0==l2{goto e
}
b= *_i32(a,uint32(l2)+128)
if b==0{j=c
goto a
}
if l1!=0{goto b
}
x= *_i32(a,uint32(l0)+124)
h=x-b
if h<0{goto b
}
*_i32(a,uint32(l0)+124)=h
y= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=y+b
d=h
i=g
c:if 0<i{goto d
}
if b<=0{goto d
}
n=84
o=4
e=0
f=c
f:G= *_i32(a,uint32(l0)+4)
p=int32(*_u8(a,uint32(l0)))
if p!=0{goto g
}
q=l0+o
h:r= *_i32(a,uint32(l2)+124)
H= *_i32(a,uint32(l2)+4)
s=int32(*_u8(a,uint32(l2)))
if s!=0{goto i
}
t=l2+o
j:I=int32(*_u16(a,uint32(r<<1+t+e)))
*_u16(a,uint32(q+d<<1+e))=uint16(I)
J= *_i32(a,uint32(l0)+84)
if p!=0{goto k
}
u=l0+n
l:K= *_i32(a,uint32(l2)+84)
if s!=0{goto m
}
v=l2+n
n:L=int32(*_u8(a,uint32(r+v+f)))
*_u8(a,uint32(u+d+f))=uint8(L)
w=f+1
if b!=w{e=e+2
f=w
goto f
}
d:j=b
a:return j
e: *_i32(a,uint32(l3))=1
return 0
b:z= *_i32(a,uint32(l0)+128)
if l1!=z{goto o
}
A= *_i32(a,uint32(l0)+8)
B=int32(*_u8(a,uint32(l0)))
if B!=0{goto p
}
k=40
q:C= *_i32(a,uint32(l0)+124)
l=C+l1
if!(k-l<b){*_i32(a,uint32(l0)+128)=l1+b
d=l
i=g
goto c
}
o:D=Fn32076(m,l0,l1,b,l3)
a=m.M
E=m.ExcPending
if E!=0{goto r
}
F= *_i32(a,uint32(l3))
d=D
i=F
goto c
p:k=A
goto q
r:return 0
g:q=G
goto h
i:t=H
goto j
k:u=J
goto l
m:v=K
goto n
}
func Fn32329(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,aG,aH,s,V,t,aI,p,W,aJ,u,v,b,aK,aL,aM int32
var w,X,x,aN,y,k,aO,z,A,Y,Z,aa,ab,ac,B,C int32
var e,ad,ae,aP,D,E,af,ag,f,q,F,c,ah,ai,aj,G int32
var ak,g,al,h,am,aQ,aR,an,aS,H,I,aT,J,K,aU,l int32
var ao,L,ap,aV,N,r,aq,ar,O,as,at,au,i,aW,av,P int32
var aX,n,aY,Q,R,aw,ax,S,ay,T,az,aA,aB,aC,aD,o int32
var aE,aZ,aF,U,a0,a1,a2,j int32
_=aP
d=0
aG= *_i32(a,uint32(l2))
if d<aG{j=d
goto a
}
aH= *_i32(a,uint32(l0)+244)
if aH==0{j=d
goto a
}
s=0
V=int32(*_u16(a,uint32(l1)+4))
t=base.I32_extend16_s(V)
if V&17!=0{p=s
goto f
}
if t&2!=0{p=l1+6
goto f
}
aI= *_i32(a,uint32(l1)+16)
p=aI
f:W= -2
aJ= *_i32(a,uint32(l1)+8)
if t<0{goto m
}
u=t>>5
n:if u<=0{x=s
goto g
}
v=p
o:b=int32(*_u16(a,uint32(v)))
if uint32(b)<=255{goto p
}
if uint32(b)<8206{goto h
}
if uint32(b)<=12336{goto q
}
if 264<uint32((b+706)&65535){goto h
}
w=base.B2i32(uint32((b+443)&65535)<65275)
i:if w!=0{x=s
goto g
}
h:X=v+2
if uint32(X)<uint32(p+u<<1){v=X
goto o
}
x=1
g:if x==0{f=W
goto b
}
aN= *_i32(a,uint32(l1)+8)
y=int32(*_i16(a,uint32(l1)+4))
if y<0{goto r
}
k=y>>5
s:if k<=0{f=W
goto b
}
aO= *_i32(a,uint32(l1)+16)
if y&2!=0{goto t
}
z=aO
u:A=int32(*_u16(a,uint32(z)))
if A==48{goto v
}
if 8<uint32((A-49)&65535){f= -1
goto b
}
aa=A-48
if k==1{f=aa
goto b
}
ab=aa
ac=0
w:B=k-1
C=z+2
e=ab
ad=ac
x:if B==0{goto y
}
ae=int32(*_u16(a,uint32(C)))
if 9<uint32((ae-48)&65535){goto z
}
aP=base.B2i32(214748363<e)
if 214748363<e{goto A
}
D=e*10+ae-48
B:if 214748363<e{goto C
}
E=ad
D:af=B-1
if af!=0{B=af
C=C+2
e=D
ad=E
goto x
}
if E&255!=0{goto E
}
ag=D
F:f=ag
b:q=f
j:if q< -1{goto G
}
F=l0+120
c=d
d:ah= *_i32(a,uint32(l0)+188)
if c!=0{goto H
}
G=0
I:ak=G
g=ah+G<<4
J:al=1
h=ak+al
am=g+16
aQ= *_i32(a,uint32(am))
switch aQ-al{case 0:goto e
default:ak=h
g=am
goto J
case 4:goto K
}
G: *_i32(a,uint32(l2))=1
return 0
a:return j
m:u=aJ
goto n
p:aK=int32(*_u8(a,uint32(b)+uint32(_consts[216])))
w=aK&1
goto i
q:aL=int32(*_u8(a,uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[217])))
aM= *_i32(a,uint32(aL<<2)+uint32(_consts[218]))
w=int32(uint32(aM)>>(uint(b)%32))&1
goto i
r:k=aN
goto s
t:z=l1+6
goto u
v:Y=1
Z=0
if k!=Y{ab=Z
ac=Y
goto w
}
f=Z
goto b
y:q= -1
goto j
z:q= -1
goto j
A:D=e
goto B
C:E=1
goto D
E:ag= -2
goto F
e:j=0
goto a
L:aF= *_i32(a,uint32(l0)+244)
if aF==0{j=d
goto a
}
U=Fn35250(m,aF,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto k
}
if U==0{goto e
}
a1=Fn15043(m,U,25842296,25852404,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto k
}
if a1==0{j=U
goto a
}
goto e
H:ai= *_i32(a,uint32(ah+c<<4)+12)
if c<ai{goto M
}
aj=c
N:G=aj
goto I
M:aj=ai
goto N
K:if h-1< -1{j=d
goto a
}
aR= *_i32(a,uint32(g+32))
if aR==8{goto O
}
aZ=int32(*_i16(a,uint32(g+42)))
if q!=aZ{c=h
goto d
}
l:goto L
O:an=int32(*_u16(a,uint32(l1)+4))
if an&1!=0{goto P
}
H= *_i32(a,uint32(g+36))
I=int32(*_u16(a,uint32(g+40)))
aT= *_i32(a,uint32(l1)+16)
J=base.I32_extend16_s(an)
if J&2!=0{goto Q
}
K=aT
R:aU= *_i32(a,uint32(l1)+8)
if J<0{goto S
}
l=J>>5
T:ao=0
if ao<l{goto U
}
L=ao
V:ap=int32(*_u16(a,uint32(F)+4))
if ap&1!=0{o=255
goto c
}
aV= *_i32(a,uint32(F)+8)
N=base.I32_extend16_s(ap)
if N<0{goto W
}
r=N>>5
X:if H<r{goto Y
}
aq=r
Z:ar=0
if ar<=H{goto aa
}
O=ar
ab:as=r-O
if I<as{goto ac
}
at=as
ad:au=0
if au<=I{goto ae
}
i=au
af:if K==0{goto ag
}
aW= *_i32(a,uint32(F)+16)
av=l&(l>>31)<<1
P=K+av
if L<0{goto ah
}
n=L
ai:aY=base.B2i32(i<n)
Q=base.B2i32(n<i)-aY
if i<n{goto aj
}
R=n
ak:if R<=0{o=Q
goto c
}
if N&2!=0{goto al
}
aw=aW
am:ax=O<<1+aw
if ax==P{o=Q
goto c
}
S=ax
ay=R+1
T=P
an:az=int32(*_u16(a,uint32(S)))
aA=int32(*_u16(a,uint32(T)))
if az==aA{goto ao
}
o=int32(uint32(az-aA)>>15)|1
c:aE=base.I32_extend8_s(o)
ap:if aE!=0{c=h
goto d
}
goto l
P:aS=int32(*_u8(a,uint32(l0)+124))
if(aS^-1)&1!=0{c=h
goto d
}
goto l
Q:K=l1+6
goto R
S:l=aU
goto T
U:L=l
goto V
W:r=aV
goto X
Y:aq=H
goto Z
aa:O=aq
goto ab
ac:at=I
goto ad
ae:i=at
goto af
ag:aE=base.I32_extend8_s(base.B2i32(i!=0))
goto ap
ah:aX=Fn35766(m,P+av)
a=m.M
n=aX
goto ai
aj:R=i
goto ak
al:aw=l0+126
goto am
ao:aB=2
aC=1
aD=ay-aC
if aC<aD{S=S+aB
ay=aD
T=T+aB
goto an
}
o=Q
goto c
k:return 0
}
func Fn32678(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,e,d,r,j,k,s,f,g,t,h,l,b,n,o,p int32
var c,i,u,v,w,x,y,z,A,B,C,D,E,F int32
q= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(l1))=q
d:e= *_i32(a,uint32(l0)+396)
d= *_i32(a,uint32(l0)+392)
r= *_i32(a,uint32(d)+8)
j=int32(*_i16(a,uint32(d)+4))
if j<0{goto e
}
k=j>>5
f:if e==k{goto c
}
s= *_i32(a,uint32(d)+8)
f=int32(*_i16(a,uint32(d)+4))
if f<0{goto g
}
g=f>>5
h:if uint32(g)<=uint32(e){c=65535
goto a
}
t= *_i32(a,uint32(d)+16)
if f&2!=0{goto i
}
h=t
j:l=h+e<<1
b=int32(*_u16(a,uint32(l)))
if b&63488!=55296{c=b
goto a
}
if b&1024==0{goto k
}
if e<=0{c=b
goto a
}
p=int32(*_u16(a,uint32(l-2)))
if p&64512!=55296{c=b
goto a
}
c=b+p<<10-56613888
a:i=c
l:switch i+1{case 0,36,43,45,47,49,50,51,52,53,54,55,56,57,58,60,65:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,37,39,40,41,42,48,59,61,62,63,64,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164:goto b
case 38:goto m
case 44:goto n
case 46:goto o
case 165:goto p
default:}
if i!=8240{goto b
}
w= *_i32(a,uint32(l0)+400)
x=1
*_u8(a,uint32(w)+129)=uint8(x)
b:Fn32679(m,l0,l2)
a=m.M
E= *_i32(a,uint32(l2))
if E<=0{goto d
}
q:return
r:F= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(l1)+4)=F
goto q
c:goto r
e:k=r
goto f
n:C= *_i32(a,uint32(l0)+400)
D=1
*_u8(a,uint32(C)+133)=uint8(D)
goto b
o:A= *_i32(a,uint32(l0)+400)
B=1
*_u8(a,uint32(A)+132)=uint8(B)
goto b
p:y= *_i32(a,uint32(l0)+400)
z=1
*_u8(a,uint32(y)+130)=uint8(z)
goto b
m:u= *_i32(a,uint32(l0)+400)
v=1
*_u8(a,uint32(u)+128)=uint8(v)
goto b
g:g=s
goto h
i:h=d+6
goto j
k:n=e+1
if n==g{c=b
goto a
}
o=int32(*_u16(a,uint32(h+n<<1)))
if o&64512!=56320{c=b
goto a
}
i=b<<10+o-56613888
goto l
}
func Fn32741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bS,c,bT,bU,t,bV,bW,bX,bY,bZ,F,b0,G,b1,d,l int32
var b,i,H,aj,I,J,ak,b2,K,al,am,an,ao,ap,aq,e int32
var f,ar,b3,as,b4,at,b5,au,b6,av,b7,aw,b8,ax,b9,ay int32
var ca,u,az,cb,cc,cd,ce,aA,v,w,aB,aC,aD,L,aE,cf int32
var N,aF,cg,ch,j,aG,aH,ci,aI,aJ,cj,aK,aL,ck,aM,aN int32
var cl,aO,x,aP,aQ,aR,aS,aT,aU,O,aV,cm,aW,P,aX,aY int32
var aZ,a0,n,Q,a1,o,p,R,a2,a3,a4,k,a5,a6,a7,S int32
var a8,T,U,cn,a9,ba,bb,bc,bd,be,y,g,h,bf,co,bg int32
var cp,bh,cq,bi,cr,bj,cs,bk,ct,bl,cu,z,cv,bm,bn,cw int32
var V,cx,bo,W,cy,A,bp,bq,br,cz,bs,cA,cB,X,Y,Z int32
var bt,bu,aa,cC,ab,bv,bw,cD,cE,cF,cG,bx,cH,q,by,bz int32
var B,cI,cJ,cK,cL,ac,r,ad,C,bA,bB,bC,D,cM,ae,cN int32
var bD,bE,cO,bF,bG,bH,cP,cQ,E,bI,bJ,bK,bL,cR,bM,af int32
var bN,bO,ag,s,bP,ah,cS,bQ,cT,cU,cV,cW,cX,ai int32
var cY,bR,cZ int64
bS=m.G0
c=bS-32
m.G0=c
bT= *_i32(a,uint32(l1)+8)
bU= *_i32(a,uint32(l1))
t=bT-bU+1
bV=int32(*_u8(a,uint32(l0)+9))
if bV!=0{goto e
}
bW= *_i32(a,uint32(l0))
if bW!=1{goto e
}
bX=int32(*_u8(a,uint32(l0)+8))
if bX&112!=0{goto e
}
bY= *_i32(a,uint32(l0)+4)
if t<=bY{goto a
}
*_i32(a,uint32(l0)+4)=t
bZ= *_i32(a,uint32(l3))
ai=bZ|1024
g: *_i32(a,uint32(l3))=ai
a:m.G0=c+32
return
e:F= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=F|4096
b0= *_i32(a,uint32(l0)+4)
G=t-b0
if G<=0{goto l
}
cY= *_i64(a,uint32(l1))
*_i64(a,uint32(c))=cY
bR= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+8)=bR
b1= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+24)=b1
cZ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+16)=cZ
d= *_i32(a,uint32(l0))
l=d-G
*_i32(a,uint32(c))=l
*_i32(a,uint32(c)+8)=base.I32_wrap_i64(bR)-G
b=l0+9
i=d-l
if i<=0{goto m
}
cd= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cd+i
ce= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=ce|2048
aA=1
v= *_i32(a,uint32(l2))
if v<=aA{goto n
}
*_i32(a,uint32(l2))=1
if l<0{goto c
}
w=aA
o:if i==1{n=b
Q=w
a1=0
goto p
}
aB=d+(l^ -1)
aC=3
aD=aB&aC
if uint32(aC)<=uint32(i-2){goto q
}
aS=b
aT=w
r:aU=aD
O=aS
aV=aT
s:cm=int32(*_u8(a,uint32(O)))
if cm!=0{goto t
}
P=aV
u:aX=1
aY=aU-aX
if aY!=0{aU=aY
O=O+aX
aV=P
goto s
}
aZ=P
v:a0=i-1
n=b+a0
Q=aZ
a1=a0
p:o=int32(*_u8(a,uint32(n)))
p=i-a1
R=p-1
if R==0{goto w
}
bn=R<<2
cw= *_i32(a,uint32(bn)+uint32(_consts[219]))
V=int32(uint32(cw*int32(uint32(o)>>(uint(R)%32)))>>17)
cx= *_i32(a,uint32(bn)+uint32(_consts[220]))
if V*cx!=o{goto x
}
bo=Q
y:W=int32(uint32(V*6554)>>16)
cy=int32(*_u8(a,uint32(W*-10+V)+uint32(_consts[221])))
*_i32(a,uint32(l2))=bo+cy
A= *_i32(a,uint32(c))
if A<=0{goto h
}
*_u8(a,uint32(l0)+9)=uint8(W)
*_i32(a,uint32(l0))=A
bp=1-p
if A-bp<=0{goto b
}
bq=1
br=2
cz= *_i32(a,uint32(bp<<(uint(br)%32))+uint32(_consts[220]))
bs=p<<(uint(br)%32)
cA= *_i32(a,uint32(bs)+uint32(_consts[220]))
cB= *_i32(a,uint32(bs)+uint32(_consts[219]))
X=n+bq
Y=l0+9
Z=A-bq
bt=W
z:bu=int32(*_u8(a,uint32(X)))
aa=int32(uint32(int32(uint32(bu)>>(uint(p)%32))*cB)>>17)
cC=(bu-aa*cA)*cz+bt
*_u8(a,uint32(Y))=uint8(cC)
if Z<=0{goto b
}
ab=1
bv=Y+ab
*_u8(a,uint32(bv))=uint8(aa)
bw=Z-ab
if 0<p+bw{X=X+ab
Y=bv
Z=bw
bt=aa
goto z
}
b:cE= *_i32(a,uint32(l2))
if cE==0{goto d
}
cF= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=cF|32
d:cG= *_i32(a,uint32(l2))
Fn32742(m,l0,c,cG,l3)
a=m.M
bx= *_i32(a,uint32(l3))
if bx&32!=0{goto A
}
B:cH= *_i32(a,uint32(l0)+4)
if t<cH{goto C
}
D:cU=int32(*_u8(a,uint32(b)))
if cU!=0{goto a
}
cV= *_i32(a,uint32(l0))
if cV!=1{goto a
}
cW=int32(*_u8(a,uint32(l0)+8))
if cW&112!=0{goto a
}
cX= *_i32(a,uint32(l3))
ai=cX|1024
goto g
l:if F&32==0{goto a
}
ai=F|12288
goto g
m:H=l0+9
if b!=H{goto E
}
F:cb= *_i32(a,uint32(l2))
if cb==0{goto d
}
cc= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=cc|2080
goto d
E:if d<=0{goto i
}
aj=d&7
if aj==0{goto G
}
I=b
J=H
ak=aj
H:b2=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(J))=uint8(b2)
K=1
al=I+K
am=J+K
an=ak-K
if an!=0{I=al
J=am
ak=an
goto H
}
ao=al
ap=am
aq=d& -8
I:if uint32(d)<8{goto i
}
e=ao
f=ap
ar=aq+8
J:b3=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(f))=uint8(b3)
as=1
b4=int32(*_u8(a,uint32(e+as)))
*_u8(a,uint32(f+as))=uint8(b4)
at=2
b5=int32(*_u8(a,uint32(e+at)))
*_u8(a,uint32(f+at))=uint8(b5)
au=3
b6=int32(*_u8(a,uint32(e+au)))
*_u8(a,uint32(f+au))=uint8(b6)
av=4
b7=int32(*_u8(a,uint32(e+av)))
*_u8(a,uint32(f+av))=uint8(b7)
aw=5
b8=int32(*_u8(a,uint32(e+aw)))
*_u8(a,uint32(f+aw))=uint8(b8)
ax=6
b9=int32(*_u8(a,uint32(e+ax)))
*_u8(a,uint32(f+ax))=uint8(b9)
ay=7
ca=int32(*_u8(a,uint32(e+ay)))
*_u8(a,uint32(f+ay))=uint8(ca)
u=8
az=ar-u
if u<az{e=e+u
f=f+u
ar=az
goto J
}
i: *_i32(a,uint32(l0))=d
goto F
G:ao=b
ap=H
aq=d
goto I
q:j=b
aG=w
aH=aB& -4
K:ci=int32(*_u8(a,uint32(j)))
if ci!=0{goto L
}
aJ=aG
M:cj=int32(*_u8(a,uint32(j+1)))
if cj!=0{goto N
}
aL=aJ
O:ck=int32(*_u8(a,uint32(j+2)))
if ck!=0{goto P
}
aN=aL
Q:cl=int32(*_u8(a,uint32(j+3)))
if cl!=0{goto R
}
x=aN
S:aP=4
aQ=j+aP
aR=aH-aP
if aR!=0{j=aQ
aG=x
aH=aR
goto K
}
if aD==0{aZ=x
goto v
}
aS=aQ
aT=x
goto r
j: *_i32(a,uint32(l0))=1
ch=0
*_u8(a,uint32(l0)+9)=uint8(ch)
goto d
c:cg= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=cg|32
goto j
T:if v==1{goto c
}
if 0<d{goto U
}
V:if v==0{goto j
}
goto c
n:if l<0{goto T
}
w=v
goto o
U:L=b
aE=d+1
W:cf=int32(*_u8(a,uint32(L)))
if cf!=0{goto X
}
N=1
aF=aE-N
if N<aF{L=L+N
aE=aF
goto W
}
goto V
X: *_i32(a,uint32(l2))=1
goto c
L:aI=1
*_i32(a,uint32(l2))=aI
aJ=aI
goto M
N:aK=1
*_i32(a,uint32(l2))=aK
aL=aK
goto O
P:aM=1
*_i32(a,uint32(l2))=aM
aN=aM
goto Q
R:aO=1
*_i32(a,uint32(l2))=aO
x=aO
goto S
t:aW=1
*_i32(a,uint32(l2))=aW
P=aW
goto u
h: *_i32(a,uint32(l0))=1
cD=0
*_u8(a,uint32(l0)+9)=uint8(cD)
goto b
w:if 5<=uint32(o){goto Y
}
if o==0{goto Z
}
a4=3
aa: *_i32(a,uint32(l2))=a4
Z:k= *_i32(a,uint32(c))
if k<=0{goto h
}
*_i32(a,uint32(l0))=k
a5=l0+9
a6=k&7
if a6==0{goto ab
}
a7=n
S=a5
a8=a6
ac:T=1
U=a7+T
cn=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(S))=uint8(cn)
a9=S+T
ba=a8-T
if ba!=0{a7=U
S=a9
a8=ba
goto ac
}
bb=U
bc=a9
bd=k& -8
ad:if uint32(k)<8{goto b
}
be=bd+8
y=0
ae:g=bc+y
h=bb+y
bf=1
co=int32(*_u8(a,uint32(h+bf)))
*_u8(a,uint32(g))=uint8(co)
bg=2
cp=int32(*_u8(a,uint32(h+bg)))
*_u8(a,uint32(g+bf))=uint8(cp)
bh=3
cq=int32(*_u8(a,uint32(h+bh)))
*_u8(a,uint32(g+bg))=uint8(cq)
bi=4
cr=int32(*_u8(a,uint32(h+bi)))
*_u8(a,uint32(g+bh))=uint8(cr)
bj=5
cs=int32(*_u8(a,uint32(h+bj)))
*_u8(a,uint32(g+bi))=uint8(cs)
bk=6
ct=int32(*_u8(a,uint32(h+bk)))
*_u8(a,uint32(g+bj))=uint8(ct)
bl=7
cu=int32(*_u8(a,uint32(h+bl)))
*_u8(a,uint32(g+bk))=uint8(cu)
z=8
cv=int32(*_u8(a,uint32(h+z)))
*_u8(a,uint32(g+bl))=uint8(cv)
bm=be-z
if z<bm{be=bm
y=y+z
goto ae
}
goto b
Y:a2=5
if o!=a2{goto af
}
a3=Q+a2
ag:a4=a3
goto aa
af:a3=7
goto ag
ab:bb=n
bc=a5
bd=k
goto ad
x:bo=1
goto y
A: *_i32(a,uint32(l3))=bx|8192
goto B
C:q= *_i32(a,uint32(l0))
by=1
bz=0
B=q+by
if B<=1{goto ah
}
if q<=49{goto ai
}
ac=q
aj:r=int32(*(*uint8)(unsafe.Add(a,_consts[222])))
ad=1
C=b+ac-ad
bA=r+C
bB=by-r
bC=bB+ad
if bC==ad{goto ak
}
if uint32(B)<=49{goto al
}
bD=B
am:if ac==0{goto an
}
bE=2
cO= *_i32(a,uint32(bC<<(uint(bE)%32))+uint32(_consts[220]))
bF=0
bG=bF-bB
bH=bG<<(uint(bE)%32)
cP= *_i32(a,uint32(bH)+uint32(_consts[220]))
cQ= *_i32(a,uint32(bH)+uint32(_consts[219]))
E=C
bI=bF
ao:bJ=int32(*_u8(a,uint32(E)))
bK=int32(uint32(int32(uint32(bJ)>>(uint(bG)%32))*cQ)>>17)
bL=E+r
if uint32(bL)<=uint32(b+bD-1){goto ap
}
aq:bM=(bJ-bK*cP)*cO
af=E-1
if uint32(b)<=uint32(af){E=af
bI=bM
goto ao
}
bN=af
bO=bM
ar:ag=bO
s=bN+r
k:if uint32(s)<uint32(b){goto f
}
*_u8(a,uint32(s))=uint8(ag)
bP=s-1
if uint32(bP)<uint32(b){goto f
}
ah=bP
as:cS=0
*_u8(a,uint32(ah))=uint8(cS)
bQ=ah-1
if uint32(b)<=uint32(bQ){ah=bQ
goto as
}
f: *_i32(a,uint32(l0))=B
cT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cT-1
goto D
ah:cI=int32(*_u8(a,uint32(b)))
cJ=int32(*(*uint8)(unsafe.Add(a,_consts[223])))
cK=cI*cJ
*_u8(a,uint32(b))=uint8(cK)
goto f
ai:cL=int32(*_u8(a,uint32(q)+uint32(_consts[224])))
ac=cL
goto aj
ak:if uint32(C)<uint32(b){ag=bz
s=bA
goto k
}
D=C
at:cM=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(D+r))=uint8(cM)
ae=D-1
if uint32(b)<=uint32(ae){D=ae
goto at
}
bN=ae
bO=bz
goto ar
al:cN=int32(*_u8(a,uint32(q)+uint32(_consts[222])))
bD=cN
goto am
an:ag=0
s=bA
goto k
ap:cR=bK+bI
*_u8(a,uint32(bL))=uint8(cR)
goto aq
}
func Fn32943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,A,B,C,D,E,p,F,G,H,I,J,q,b,K,i int32
var e,c,r,s,L,f,t,N,O,P,j,k,u,v,l,w int32
var x,Q,y,z,d,n,R,S,T,U,g,o,V int32
h=0
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
D= *_i32(a,uint32(l1))
if 0<D{g=h
goto b
}
E= *_i32(a,uint32(l0)+148)
if E==2{goto d
}
p=l0+148
F=Fn35370(m,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto d
}
Fn32940(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+152)=I
Fn35371(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g:b=0
K= *_i32(a,uint32(l1))
if b<K{g=b
goto b
}
i= *_i32(a,uint32(l0)+136)
if i==0{d=b
goto c
}
e=int32(*_i16(a,uint32(l0)+140))
if e<=0{d=b
goto c
}
if 4<=uint32(e){goto h
}
u=b
v=h
i:l=i+v<<2
w=u
x=e&3
j:Q= *_i32(a,uint32(l))
y=w+base.B2i32(Q!=0)
z=x-1
if z!=0{l=l+4
w=y
x=z
goto j
}
d=y
c:n= *_i32(a,uint32(l0)+100)
if n==0{g=d
goto b
}
R= *_i32(a,uint32(n))
S= *_i32(a,uint32(R)+36)
T=m.T0[S].(func(*base.Module,int32)int32)(m,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto k
}
g=d+1
b:o=g
e:V=m.G0
m.G0=V+32
return o
f:base.Wasm_trap_unreachable()
for{}
d:q= *_i32(a,uint32(l0)+152)
if q<=0{goto g
}
*_i32(a,uint32(l1))=q
o=0
goto e
a:return 0
h:c=i
r=b
s=h
l:L= *_i32(a,uint32(c))
f=0
t=4
N= *_i32(a,uint32(c+t))
O= *_i32(a,uint32(c+8))
P= *_i32(a,uint32(c+12))
j=r+base.B2i32(L!=f)+base.B2i32(N!=f)+base.B2i32(O!=f)+base.B2i32(P!=f)
k=s+t
if e&32764!=k{c=c+16
r=j
s=k
goto l
}
if e&3==0{d=j
goto c
}
u=j
v=k
goto i
k:o=d+2
goto e
}
func Fn33255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,s,d,e,f,g,l,h,n,i,o,t,p,u,v,w int32
var c int32
var b,q,r,j int64
k=0
s= *_i32(a,uint32(l3))
if k<s{c=k
goto a
}
d= *_i32(a,uint32(l0)+448)
if d!=0{goto d
}
e: *_i32(a,uint32(l0)+448)=1
q=0
*_i64(a,uint32(l0)+200)=q
r=q
i=0
f:o=Fn33256(m,l0,base.I32_wrap_i64(int64(uint64(r)>>32)),l3)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if l1<=0{c=o
goto a
}
p=Fn33259(m,l0,o,int32(uint32(i)>>16),1,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if l1==1{c=p
goto a
}
v=Fn33259(m,l0,p,i&16191,2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return v
a:return c
g:j=b-4629700417037541376
c=base.I32_wrap_i64(int64(uint64(j)>>43))&1040384|base.I32_wrap_i64(int64(uint64(j)>>42))&8128|int32(uint32(base.I32_wrap_i64(j))>>24)&63
goto a
d:e=d<<3+l0+192
f=d-1
h:b= *_i64(a,uint32(e))
g=base.I32_wrap_i64(b)
if uint32(g-1174405120)<=3221225471{goto i
}
if int32(uint32(g)>>8)&3<=l1{goto g
}
j: *_i32(a,uint32(l0)+448)=f
n=f-1
if n!= -1{e=e-8
f=n
goto h
}
goto e
i:if 72057594037927935<uint64(b){h=0
goto c
}
if b&4278190080!=0{h=1
goto c
}
if b==0{goto k
}
l=2
l:h=l
c:if l1<h{goto j
}
if b&-72057594037927936!= -144115188075855872{r=b
i=g
goto f
}
*_i32(a,uint32(l2))=9029048
*_i32(a,uint32(l3))=16
return 0
k:l=15
goto l
b:return 0
}
func Fn33326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,k,B,u,C,D,E,F,G,v,H,I,J,K int32
var L,d,e,l,N,b,n,O,P,Q,i,o,R,S,T,p int32
var U,V,w,W,f,g,q,X,c,r,Y,Z,aa,j,s,ab int32
var ac,ad,t,ae,af,x,ag,h,ah int32
y=m.G0
z=m.G4
if y-z<65536{goto j
}
A=m.G0
m.G0=A-32
k=1
if l0==l1{h=k
goto b
}
B= *_i32(a,uint32(l0))
u=4
C= *_i32(a,uint32(B-u))
D= *_i32(a,uint32(C)+4)
E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(E-u))
G= *_i32(a,uint32(F)+4)
if D!=G{goto a
}
v= *_i32(a,uint32(l0)+68)
H= *_i32(a,uint32(l1)+68)
I= *_i32(a,uint32(v))
J= *_i32(a,uint32(I)+20)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,v,H)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K!=0{goto a
}
d= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l1)+72)
if d|e==0{goto d
}
if d==0{goto a
}
if e==0{goto a
}
l= *_i32(a,uint32(d)+4)
N= *_i32(a,uint32(e)+4)
if l!=N{goto a
}
if l<=0{goto d
}
b=0
k:n=0
if b<n{i=n
goto e
}
O= *_i32(a,uint32(d)+4)
if O<=b{i=n
goto e
}
P= *_i32(a,uint32(d)+12)
Q= *_i32(a,uint32(P+b<<2))
i=Q
e:o=0
if b<o{p=o
goto f
}
R= *_i32(a,uint32(e)+4)
if R<=b{p=o
goto f
}
S= *_i32(a,uint32(e)+12)
T= *_i32(a,uint32(S+b<<2))
p=T
f:U= *_i32(a,uint32(i))
V= *_i32(a,uint32(U)+20)
w=m.T0[V].(func(*base.Module,int32,int32)int32)(m,i,p)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
if w==0{goto l
}
m:if w!=0{goto a
}
d:f= *_i32(a,uint32(l0)+76)
g= *_i32(a,uint32(l1)+76)
if f|g==0{h=k
goto b
}
if f==0{goto a
}
if g==0{goto a
}
q= *_i32(a,uint32(f)+4)
X= *_i32(a,uint32(g)+4)
if q!=X{goto a
}
if q<=0{h=k
goto b
}
c=0
n:r=0
if c<r{j=r
goto g
}
Y= *_i32(a,uint32(f)+4)
if Y<=c{j=r
goto g
}
Z= *_i32(a,uint32(f)+12)
aa= *_i32(a,uint32(Z+c<<2))
j=aa
g:s=0
if c<s{t=s
goto h
}
ab= *_i32(a,uint32(g)+4)
if ab<=c{t=s
goto h
}
ac= *_i32(a,uint32(g)+12)
ad= *_i32(a,uint32(ac+c<<2))
t=ad
h:ae= *_i32(a,uint32(j))
af= *_i32(a,uint32(ae)+20)
x=m.T0[af].(func(*base.Module,int32,int32)int32)(m,j,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
if x==0{goto o
}
i:if x==0{h=1
goto b
}
a:h=0
b:ah=m.G0
m.G0=ah+32
return h
j:base.Wasm_trap_unreachable()
for{}
c:return 0
l:if b!=l-1{b=b+1
goto k
}
goto m
o:if c!=q-1{c=c+1
goto n
}
goto i
goto i
}
func Fn33842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,I,d,J,t,p,u,K,e,c,q,L,j,N,O,P int32
var Q,R,f,k,v,S,r,T,s,w,U,x,b,V,g,W int32
var X,Y,l,y,n,Z,aa,z,A,B,C,ab,ac,D,E,F int32
var G,ad,ae,af,ag,ah,ai,aj,ak,H,al,am,o int32
var h int64
_,_,_=X,ah,al
i=0
I=m.G0
d=I-192
m.G0=d
if l4==i{o=i
goto b
}
J= *_i32(a,uint32(l4))
if 0<J{o=i
goto b
}
if-2<l1{goto l
}
t=0
m:if t==0{goto n
}
if l1== -1{goto o
}
e=l1
p: *_i32(a,uint32(d)+52)=l0
c=d+56
q=base.B2i32(l1== -1)
L=8
*_u16(a,uint32(c)+4)=uint16(L)
*_i32(a,uint32(c))=26254004
j= *_i32(a,uint32(d+52))
if j==0{goto q
}
if e< -1{goto c
}
if base.B2i32(q==0)&base.B2i32(e== -1)!=0{goto c
}
if q==0{goto d
}
if e== -1{goto d
}
O=int32(*_u16(a,uint32(j+e<<1)))
if O!=0{goto c
}
f=e
k=8
e:if f<=1023{goto r
}
*_i32(a,uint32(c)+8)=f
v=k| -32
s: *_i32(a,uint32(c)+16)=j
*_u16(a,uint32(c)+4)=uint16(v)
*_i32(a,uint32(c)+12)=f+base.B2i32(q!=0)
f:S= *_i32(a,uint32(d)+52)
*_i32(a,uint32(d)+12)=S
r=Fn34278(m,284)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if r!=0{goto t
}
H=7
u: *_i32(a,uint32(l4))=H
g:al=Fn35521(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
o=r
b:m.G0=d+192
return o
l:t=l0
goto m
n: *_i32(a,uint32(l4))=1
o=i
goto b
o:p=0
v:u=p+2
K=int32(*_u16(a,uint32(l0+p)))
if K!=0{p=u
goto v
}
e=(u-2)>>1
goto p
q:N=2
*_u16(a,uint32(c)+4)=uint16(N)
goto f
d:if e!= -1{f=e
k=8
goto e
}
Q=Fn35766(m,j)
a=m.M
R=int32(*_u16(a,uint32(c)+4))
f=Q
k=R
goto e
c:P=1
*_u16(a,uint32(c)+4)=uint16(P)
*_i64(a,uint32(c)+12)=0
goto f
r:v=k&31|f<<5
goto s
a:return 0
t:s=0
w=Fn34401(m,d+16,l2,s,s,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l3!=0{goto w
}
x=d+120
x:b=Fn32060(m,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b))=25852304
g=Fn34402(m,b+76,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn34472(m,b+112,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=0
*_i64(a,uint32(b)+225)=h
*_i64(a,uint32(b)+220)=h
*_i64(a,uint32(b)+212)=h
*_i64(a,uint32(b)+236)=h
*_i64(a,uint32(b)+244)=h
l=b+252
y=0
*_i32(a,uint32(l)+12)=y
*_i32(a,uint32(l)+8)=y
*_i32(a,uint32(l)+4)=b
*_i32(a,uint32(l))=25852656
n=b+268
*_i32(a,uint32(n)+12)=1
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(n)+4)=b
*_i32(a,uint32(n))=25852656
Z=int32(*_u8(a,uint32(g)+4))
switch Z{case 0:B=9844351
goto h
case 1:goto y
case 2:goto z
default:}
base.Wasm_trap_unreachable()
for{}
w:x=l3
goto x
i:ab=int32(*_u8(a,uint32(g)+4))
switch ab{case 0:F=9844351
goto j
case 1:goto A
case 2:goto B
default:}
base.Wasm_trap_unreachable()
for{}
h:C=B
goto i
y:B=g+19
goto h
z:aa= *_i32(a,uint32(g)+28)
z= *_i32(a,uint32(aa)+4)
if z!=0{goto C
}
A=9844351
D:C=A
goto i
C:A=z
goto D
k:Fn32067(m,b,C,G)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(ae)+44)
m.T0[af].(func(*base.Module,int32,int32,int32,int32))(m,b,c,x,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn34397(m,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l4))
if 0<aj{goto g
}
ak=int32(*_u8(a,uint32(b)+232))
if ak==0{goto g
}
H=65804
goto u
j:G=F
goto k
A:F=g+19
goto j
B:ac= *_i32(a,uint32(g)+28)
D= *_i32(a,uint32(ac)+4)
if D!=0{goto E
}
E=9844351
F:G=E
goto k
E:E=D
goto F
}
func Fn34187(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,d,g,i,j,b,c,k,e,f,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_,_,_,_=r,t,v,x
h=m.G0
d=h-16
m.G0=d
g= *_i32(a,uint32(l2))
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d)+8)=g
*_i32(a,uint32(d)+12)=0
i= *(*int32)(unsafe.Add(a,_consts[225]))
j=m.G0
b=j-272
m.G0=b
c=Fn34278(m,84)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(c)+72)=0
e=2
*_u16(a,uint32(c)+8)=uint16(e)
*_i32(a,uint32(c)+76)=l1
*_i32(a,uint32(c))=7
f=26254004
*_i32(a,uint32(c)+4)=f
l= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+80)=l
*_u16(a,uint32(b)+212)=uint16(e)
*_i32(a,uint32(b)+208)=f
*_u16(a,uint32(b)+148)=uint16(e)
*_i32(a,uint32(b)+144)=f
*_u16(a,uint32(b)+84)=uint16(e)
*_i32(a,uint32(b)+80)=f
Fn33969(m,l0,b+208,b+144,b+80,b+79)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=2
*_u16(a,uint32(b)+16)=uint16(o)
*_i32(a,uint32(b)+12)=26254004
Fn33970(m,b+208,b+144,b+80,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn34092(m,i,b+12,b+208,b+144,b+80,c,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,b+80)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,b+144)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,b+208)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:m.G0=b+272
m.G0=d+16
return
a:return
b: *_i32(a,uint32(d+12))=7
goto c
}
func Fn34270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,f,h,q,r,b,g,e,i,s,j,t,u,c,k int32
var v,w,x,y,l,z,A,B,C,D,E,F,G,H,n,I int32
var J,d int32
_=v
o=m.G0
p=m.G4
if o-p<65536{goto e
}
f=m.G0
h=f+ -64
m.G0=h
q= *_i32(a,uint32(l3))
if 0<q{d=l0
goto a
}
if-1<=l2{goto f
}
g: *_i32(a,uint32(l3))=1
d=l0
a:m.G0=h- -64
return d
e:base.Wasm_trap_unreachable()
for{}
d:if l2<0{goto h
}
b=l2
i:if b<=0{d=l0
goto a
}
g= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+52)
i=g+e
if i==l1{goto j
}
if uint32(l1)<uint32(g){goto c
}
if uint32(i)<=uint32(l1){goto c
}
u= *_i32(a,uint32(l0)+4)
if b<u-e{goto c
}
c=f+ -56
k=0
*_i32(a,uint32(c)+52)=k
*_i32(a,uint32(c)+4)=40
*_u16(a,uint32(c)+8)=uint16(k)
*_i32(a,uint32(c))=f+ -47
v=Fn34270(m,c,l1,b,l3)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(c))
y= *_i32(a,uint32(c)+52)
l=Fn34270(m,l0,x,y,l3)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=int32(*_u8(a,uint32(c)+8))
if A==0{d=l
goto a
}
B= *_i32(a,uint32(c))
Fn34280(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=l
goto a
f:if l1!=0{goto d
}
if l2==0{goto d
}
goto g
h:r=Fn37997(m,l1)
a=m.M
b=r
goto i
j:s= *_i32(a,uint32(l0)+4)
if!(s-e<=b){j=b+e
*_i32(a,uint32(l0)+52)=j
t=0
*_u8(a,uint32(j+g))=uint8(t)
d=l0
goto a
}
*_i32(a,uint32(l3))=5
d=l0
goto a
c:D=Fn34269(m,l0,b+e+1,0,l3)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{d=l0
goto a
}
if b!=0{goto k
}
l:H= *_i32(a,uint32(l0)+52)
n=H+b
*_i32(a,uint32(l0)+52)=n
I= *_i32(a,uint32(l0))
J=0
*_u8(a,uint32(I+n))=uint8(J)
d=l0
goto a
b:return 0
k:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+52)
base.MemoryCopy(m,F+G,l1,b)
goto l
}
func Fn35547(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,t,b,u,k,c,e,l,v,w,n,x,o,y,p,z int32
var f,d,A,g,B,q,C,r,D,h,E,i,s,F,G,H int32
var I,J,K,L,N int32
j=0
t=m.G0
b=t-1040
m.G0=b
u= *_i32(a,uint32(l0)+8)
k=int32(*_i16(a,uint32(l0)+4))
if k<j{goto e
}
c=k>>5
f:if c==0{goto a
}
e=1024
*_i32(a,uint32(b)+12)=e
if e<=c{goto g
}
l=c
h:v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+12)
n=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,l,c*3,b+16,1024,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
o=0
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=o
y= *_i32(a,uint32(b)+12)
p=int32(*_u16(a,uint32(l0)+4))
if p&17!=0{f=j
goto c
}
if p&2!=0{goto i
}
z= *_i32(a,uint32(l0)+16)
f=z
c:Fn35786(m,n,y,b+8,f,c,65533,b+4)
a=m.M
d= *_i32(a,uint32(b)+4)
if d==15{goto j
}
i=n
s=d
k:if s<=0{goto l
}
if d!=15{goto a
}
m:Fn34280(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
a:m.G0=b+1040
return
e:c=u
goto f
g:l=e
goto h
b:return
i:f=l0+6
goto c
j:A= *_i32(a,uint32(b)+8)
g=Fn34278(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if g==0{goto a
}
q=0
*_i32(a,uint32(b)+4)=q
C= *_i32(a,uint32(b)+8)
r=int32(*_u16(a,uint32(l0)+4))
if r&17!=0{h=q
goto d
}
if r&2!=0{h=l0+6
goto d
}
D= *_i32(a,uint32(l0)+16)
h=D
d:Fn35786(m,g,C,b+8,h,c,65533,b+4)
a=m.M
E= *_i32(a,uint32(b)+4)
i=g
s=E
goto k
l:F= *_i32(a,uint32(b)+8)
G= *_i32(a,uint32(l1))
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32,int32))(m,l1,i,F)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(J)+16)
m.T0[K].(func(*base.Module,int32))(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if d==15{goto m
}
goto a
goto a
}
func Fn35564(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,F,G,H,g,c,q,d,h,i,r,I,j,s,t int32
var e,f,u,v,k,w,x,y,z,A,l,J,K,L,B,C int32
var b,D,E,n int32
if l1<2{goto a
}
o= -1
p=0
F=Fn35509(m,l0,o,o,1,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if F==0{goto a
}
H= *_i32(a,uint32(l0)+8)
g=int32(*_i16(a,uint32(l0)+4))
if g<0{goto d
}
c=g>>5
e:q=0
if c<=q{goto f
}
d=q
g:h=c-d
if h<l1{goto h
}
i=l1
i:r=l0+6
I= *_i32(a,uint32(l0)+16)
if g&2!=0{goto j
}
j=I
k:s=1
t=d<<(uint(s)%32)
e=t+j
f=j+(t+i<<(uint(s)%32))-4
u=0
l:v=int32(*_u16(a,uint32(e)))
k=2
w=f+k
x=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(e))=uint16(x)
*_u16(a,uint32(w))=uint16(v)
y=64512
z=55296
A=u|base.B2i32(v&y==z)|base.B2i32(x&y==z)
l=e+k
if uint32(l)<uint32(f){e=l
f=f-k
u=A
goto l
}
J=int32(*_u16(a,uint32(l)))
if A|base.B2i32(J&64512==55296)==0{goto a
}
K= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+4))
if L&2!=0{goto m
}
B=K
n:C=d<<1+B
b=C
o:D=int32(*_u16(a,uint32(b)))
if D&64512!=56320{goto b
}
E=int32(*_u16(a,uint32(b)+2))
if E&64512!=55296{goto b
}
*_u16(a,uint32(b)+2)=uint16(D)
*_u16(a,uint32(b))=uint16(E)
n=b+4
p:if uint32(n)<uint32(C+i<<1-2){b=n
goto o
}
a:return
c:return
d:c=H
goto e
f:d=c
goto g
h:if h<2{goto a
}
i=h
goto i
j:j=r
goto k
m:B=r
goto n
b:n=b+2
goto p
}
func Fn36137(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,q,b,ac,r,K,i,ad,c,ae,e,d,j,L int32
var N,O,P,af,h,ag,Q,ah,ai,s,R,aj,k,S,ak,al int32
var l,n,f,T,t,U,u,V,W,v,am,w,an,ao,ap,aq int32
var ar,x,y,X,o,Y,z,p,Z,A,as,B,C,aa,D,E int32
var F,g,at,G int32
var au,av,aw,ax,ay,az,ab int64
H=0
*_i32(a,uint32(l0))=H
I= -6
J= *_i32(a,uint32(l1))
if 8<uint32(J){G=I
goto d
}
if int32(1)<<(uint(J)%32)&455==0{G=I
goto d
}
q=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,q)
a=m.M
if b==0{goto e
}
ac=int32(*_u8(a,uint32(b-4)))
if ac&3==0{goto e
}
if q==0{goto e
}
base.MemoryFill(m,b,int32(0),q)
e:if b==0{goto k
}
au= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+48)=au
av= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=av
aw= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=aw
ax= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=ax
ay= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=ay
az= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=az
ab= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ab
switch base.I32_wrap_i64(ab){case 0:goto l
case 1:goto m
default:}
c: *_i32(a,uint32(l0))=b
return 0
d:return G
k:return-5
f:an=m.G0
ao=m.G4
if an-ao<65536{goto n
}
ap=m.G0
m.G0=ap-32
if b==0{goto a
}
aq= *_i32(a,uint32(b))
switch aq{case 0:goto o
case 1:goto p
default:case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7,8:goto u
}
a:at=m.G0
m.G0=at+32
Fn38023(m,b)
a=m.M
G=w
goto d
m:n= *_i32(a,uint32(l1)+48)
if n==0{goto c
}
f=Fn38022(m,12)
a=m.M
*_i32(a,uint32(b)+48)=f
T= -5
if f==0{w=T
goto f
}
t= *_i32(a,uint32(n)+8)
if t<=0{goto v
}
u=Fn38022(m,t)
a=m.M
*_i32(a,uint32(f))=u
if u!=0{V=t
W=u
goto h
}
Fn38023(m,f)
a=m.M
*_i32(a,uint32(b)+48)=0
w=T
goto f
l:r=0
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+48)=r
K=b+24
*_i32(a,uint32(b)+16)=K
*_i32(a,uint32(b)+12)=K
i= *_i32(a,uint32(l1)+12)
ad= *_i32(a,uint32(l1)+16)
c=ad-i
if r<c{goto w
}
x:l=0
i:if l==0{goto c
}
w=l
goto f
w:ae= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b)+12)
d=ae-e
j=d+c
L= *_i32(a,uint32(b)+48)
N=0
if base.B2i32(j<24)&base.B2i32(L<=N)==N{goto y
}
R=e+d
if c!=0{goto z
}
A:aj=0
*_u8(a,uint32(c+R))=uint8(aj)
j:al= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=al+d+c
goto x
g:S=k+d
if c!=0{goto B
}
C:ak=0
*_u8(a,uint32(c+S))=uint8(ak)
*_i32(a,uint32(b)+48)=O
*_i32(a,uint32(b)+12)=k
goto j
y:O=j+16
if O<=L{goto D
}
if b+24==e{goto E
}
Q=j+17
if e!=0{goto F
}
ai=Fn38022(m,Q)
a=m.M
s=ai
G:if s!=0{k=s
goto g
}
l= -5
goto i
D:P=e+d
if c!=0{goto H
}
I:af=0
*_u8(a,uint32(c+P))=uint8(af)
goto j
H:base.MemoryCopy(m,P,i,c)
goto I
E:h=Fn38022(m,j+17)
a=m.M
if h==0{goto J
}
if d<=0{k=h
goto g
}
if d!=0{goto K
}
L:ag=0
*_u8(a,uint32(h+d))=uint8(ag)
k=h
goto g
J:l= -5
goto i
K:base.MemoryCopy(m,h,e,d)
goto L
F:ah=Fn38025(m,e,Q)
a=m.M
s=ah
goto G
z:base.MemoryCopy(m,R,i,c)
goto A
B:base.MemoryCopy(m,S,i,c)
goto C
h: *_i32(a,uint32(f)+8)=V
v= *_i32(a,uint32(n)+4)
*_i32(a,uint32(f)+4)=v
if v==0{goto c
}
am= *_i32(a,uint32(n))
base.MemoryCopy(m,W,am,v)
goto c
v:U=0
*_i32(a,uint32(f))=U
V=U
W=H
goto h
n:base.Wasm_trap_unreachable()
for{}
b:Fn38023(m,g)
a=m.M
goto a
t:E= *_i32(a,uint32(b)+12)
if E!=0{goto M
}
N:F= *_i32(a,uint32(b)+32)
if F==0{goto a
}
Fn36136(m,F)
a=m.M
g=F
goto b
r:D= *_i32(a,uint32(b)+12)
if D==0{goto a
}
Fn36136(m,D)
a=m.M
g=D
goto b
q:aa= *_i32(a,uint32(b)+40)
if aa==0{goto a
}
g=aa
goto b
s:A= *_i32(a,uint32(b)+12)
if A!=0{goto O
}
P:as= *_i32(a,uint32(b)+16)
if as!=3{goto a
}
B= *_i32(a,uint32(b)+20)
if B!=0{goto Q
}
R:C= *_i32(a,uint32(b)+24)
if C==0{goto a
}
Fn36136(m,C)
a=m.M
g=C
goto b
p:p= *_i32(a,uint32(b)+48)
if p==0{goto a
}
Z= *_i32(a,uint32(p))
if Z==0{g=p
goto b
}
Fn38023(m,Z)
a=m.M
g=p
goto b
u:y= *_i32(a,uint32(b)+12)
if y!=0{goto S
}
T:X= *_i32(a,uint32(b)+16)
if X==0{goto a
}
o=X
U:Y= *_i32(a,uint32(o)+16)
z= *_i32(a,uint32(o)+12)
if z!=0{goto V
}
W:Fn38023(m,o)
a=m.M
if Y!=0{o=Y
goto U
}
goto a
o:ar= *_i32(a,uint32(b)+48)
if ar==0{goto a
}
x= *_i32(a,uint32(b)+12)
if x==0{goto a
}
if x!=b+24{g=x
goto b
}
goto a
S:Fn36136(m,y)
a=m.M
Fn38023(m,y)
a=m.M
goto T
V:Fn36136(m,z)
a=m.M
Fn38023(m,z)
a=m.M
goto W
O:Fn36136(m,A)
a=m.M
Fn38023(m,A)
a=m.M
goto P
Q:Fn36136(m,B)
a=m.M
Fn38023(m,B)
a=m.M
goto R
M:Fn36136(m,E)
a=m.M
Fn38023(m,E)
a=m.M
goto N
}
func Fn36796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,z,A,b,c,d,B,h,i,j,k,l,C,n,o,p int32
var D,E,q,r,e,F,f,s,G,H,I,t,J,u,v,g int32
var w,K,L,x int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
b=A-16
m.G0=b
c=l0-44032
if uint32(c)<=11171{goto f
}
*_i32(a,uint32(b)+12)=l0
e=Fn37970(m,b+12,26633248,6843,8,23389)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e==0{goto b
}
f=int32(*_u8(a,uint32(e)+5))
s=f&31
if s==0{goto b
}
if l1!=0{goto c
}
if f&32==0{goto c
}
b:G= *_i32(a,uint32(l2))
H= *_i32(a,uint32(l3))
*_i32(a,uint32(G+H<<2))=l0
g:I= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=I+1
d:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
c:t=int32(*_u16(a,uint32(e)+6))
if f&64!=0{goto h
}
u=t<<2+26688000
v=s
i:g=u
w=v
j:K= *_i32(a,uint32(g))
Fn36796(m,K,l1,l2,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x=w-1
if x!=0{g=g+4
w=x
goto j
}
goto d
f:d= *_i32(a,uint32(l2))
B= *_i32(a,uint32(l3))
h=2
i=65535
j=c&i
k=588
l=base.I32_div_u_s(j,k)
*_i32(a,uint32(d+B<<(uint(h)%32)))=l|4352
C= *_i32(a,uint32(l3))
n=1
o=C+n
*_i32(a,uint32(l3))=o
p=28
D=base.I32_div_u_s((c-l*k)&i,p)
*_i32(a,uint32(d+o<<(uint(h)%32)))=D+4449
E= *_i32(a,uint32(l3))
q=E+n
*_i32(a,uint32(l3))=q
r=base.I32_rem_u_s(j,p)
if r==0{goto d
}
*_i32(a,uint32(d+q<<2))=r+4519
goto g
a:return
h:J=28253536
*(*int32)(unsafe.Add(a,_consts[226]))=t
u=J
v=1
goto i
}
func Fn36887(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,c,j,f,L,k,N,O,q,r,P,Q,R,s,t,S int32
var T,U,u,v,V,W,X,w,x,b,l,g,Y,n,Z,aa int32
var y,z,ab,ac,ad,A,B,ae,af,ag,C,D,ah,ai,aj,E int32
var F,ak,h,d,al,o,am,an,ao,G,ap,i,e,aq,p,ar int32
var as,at,H,au int32
var I,av,aw,ax,ay,az,aA,aB,aC,J,aD,aE,aF,aG,aH,aI int64
var aJ,aK int64
K=m.G0
c=K-192
m.G0=c
if l1!=0{I=0
*_i64(a,uint32(l0+72))=I
*_i64(a,uint32(l0- -64))=I
av= *(*int64)(unsafe.Add(a,_consts[227]))
*_i64(a,uint32(l0))=av
aw= *(*int64)(unsafe.Add(a,_consts[228]))
*_i64(a,uint32(l0)+8)=aw
ax= *(*int64)(unsafe.Add(a,_consts[229]))
*_i64(a,uint32(l0)+16)=ax
ay= *(*int64)(unsafe.Add(a,_consts[230]))
*_i64(a,uint32(l0)+24)=ay
az= *(*int64)(unsafe.Add(a,_consts[231]))
*_i64(a,uint32(l0)+32)=az
aA= *(*int64)(unsafe.Add(a,_consts[232]))
*_i64(a,uint32(l0)+40)=aA
aB= *(*int64)(unsafe.Add(a,_consts[233]))
*_i64(a,uint32(l0)+48)=aB
aC= *(*int64)(unsafe.Add(a,_consts[234]))
*_i64(a,uint32(l0)+56)=aC
base.MemoryFill(m,c- -64,int32(54),int32(128))
j=0
for{f=c- -64+j
L=int32(*_u8(a,uint32(f)))
k=l1+j
N=int32(*_u8(a,uint32(k)))
O=L^N
*_u8(a,uint32(f))=uint8(O)
q=1
r=f+q
P=int32(*_u8(a,uint32(r)))
Q=int32(*_u8(a,uint32(k+q)))
R=P^Q
*_u8(a,uint32(r))=uint8(R)
s=2
t=f+s
S=int32(*_u8(a,uint32(t)))
T=int32(*_u8(a,uint32(k+s)))
U=S^T
*_u8(a,uint32(t))=uint8(U)
u=3
v=f+u
V=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(k+u)))
X=V^W
*_u8(a,uint32(v))=uint8(X)
w=j+4
if w!=32{j=w
continue
}
break
break
}
x= -64
Fn36909(m,l0,c-x,128)
a=m.M
b=l0+208
J=0
*_i64(a,uint32(l0+280))=J
*_i64(a,uint32(b-x))=J
aD= *(*int64)(unsafe.Add(a,_consts[227]))
*_i64(a,uint32(b))=aD
aE= *(*int64)(unsafe.Add(a,_consts[228]))
*_i64(a,uint32(b)+8)=aE
aF= *(*int64)(unsafe.Add(a,_consts[229]))
*_i64(a,uint32(b)+16)=aF
aG= *(*int64)(unsafe.Add(a,_consts[230]))
*_i64(a,uint32(b)+24)=aG
aH= *(*int64)(unsafe.Add(a,_consts[231]))
*_i64(a,uint32(b)+32)=aH
aI= *(*int64)(unsafe.Add(a,_consts[232]))
*_i64(a,uint32(b)+40)=aI
aJ= *(*int64)(unsafe.Add(a,_consts[233]))
*_i64(a,uint32(b)+48)=aJ
aK= *(*int64)(unsafe.Add(a,_consts[234]))
*_i64(a,uint32(b)+56)=aK
base.MemoryFill(m,c- -64,int32(92),int32(128))
l=0
for{g=c- -64+l
Y=int32(*_u8(a,uint32(g)))
n=l1+l
Z=int32(*_u8(a,uint32(n)))
aa=Y^Z
*_u8(a,uint32(g))=uint8(aa)
y=1
z=g+y
ab=int32(*_u8(a,uint32(z)))
ac=int32(*_u8(a,uint32(n+y)))
ad=ab^ac
*_u8(a,uint32(z))=uint8(ad)
A=2
B=g+A
ae=int32(*_u8(a,uint32(B)))
af=int32(*_u8(a,uint32(n+A)))
ag=ae^af
*_u8(a,uint32(B))=uint8(ag)
C=3
D=g+C
ah=int32(*_u8(a,uint32(D)))
ai=int32(*_u8(a,uint32(n+C)))
aj=ah^ai
*_u8(a,uint32(D))=uint8(aj)
E=l+4
if E!=32{l=E
continue
}
break
break
}
F=c- -64
Fn36909(m,b,F,128)
a=m.M
ak=m.G0
h=ak-16
*_i32(a,uint32(h)+12)=F
d=0
for{al= *_i32(a,uint32(h)+12)
o=0
*_u8(a,uint32(al+d))=uint8(o)
am= *_i32(a,uint32(h)+12)
*_u8(a,uint32(am+d+1))=uint8(o)
an= *_i32(a,uint32(h)+12)
*_u8(a,uint32(an+d+2))=uint8(o)
ao= *_i32(a,uint32(h)+12)
*_u8(a,uint32(ao+d+3))=uint8(o)
G=d+4
if 128!=G{d=G
continue
}
break
break
}
ap=m.G0
i=ap-16
*_i32(a,uint32(i)+12)=c
e=0
for{aq= *_i32(a,uint32(i)+12)
p=0
*_u8(a,uint32(aq+e))=uint8(p)
ar= *_i32(a,uint32(i)+12)
*_u8(a,uint32(ar+e+1))=uint8(p)
as= *_i32(a,uint32(i)+12)
*_u8(a,uint32(as+e+2))=uint8(p)
at= *_i32(a,uint32(i)+12)
*_u8(a,uint32(at+e+3))=uint8(p)
H=e+4
if 64!=H{e=H
continue
}
break
break
}
m.G0=c+192
return
}
Fn37036(m)
a=m.M
au=m.ExcPending
if au!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn37163(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,aN,o,aO,i,h,O,P,Q,R,S,T,q,U,V,r int32
var W,X,s,Y,Z,aa,ab,t,u,v,w,ac,ad,x,ae,af int32
var ag,e,ah,y,ai,aP,aQ,aR,aS,aT,aU,aj,z,A,ak,aV int32
var f,aW,al,aX,d,n,am,an,ao,ap,aq,ar,B,as,at,C int32
var au,av,D,aw,ax,ay,az,E,F,G,H,aA,aB,I,aC,aD int32
var aE,g,aF,J,aG,aY,aZ,a0,a1,a2,a3,aH,K,L,aI,a4 int32
var b,a5,aJ,a6,aK,a7,a8,p,a9,j,ba,k,bb,aL,bc,bd int32
var be,bf,N,bg,bh,aM,bi,bj,bk,bl,c int32
l=0
aN=m.G0
o=aN-16
m.G0=o
if l0==l{c=l
goto a
}
if l1==0{c=l
goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[235]))
if aO==0{c=l
goto a
}
i= *_i32(a,uint32(l0)+172)
if i!=0{goto l
}
m:d=0
n= *(*int32)(unsafe.Add(a,_consts[235]))
if n==d{b=d
goto c
}
if l1==0{b=d
goto c
}
am= *_i32(a,uint32(n)+4)
if am==0{b=d
goto c
}
an= *_i32(a,uint32(n)+16)
ao=base.I32_rotl(an,int32(15))
ap=an^15104
aq=int32(*_u8(a,uint32(l1)))
if aq!=0{goto n
}
D=ap
aw=ao
o:ax= *_i32(a,uint32(n))
ay=D*81
az=7
E=5
F=base.I32_rotl(ay+base.I32_rotl(aw+D*9,az)*E,az)*E
G=F^ay+base.I32_rotl(F,int32(14))
H=G^F+base.I32_rotl(G,int32(26))
aA=H^G+base.I32_rotl(H,E)
aB=aA^H+base.I32_rotl(aA,int32(24))
I=am-1
aC=aB&I
aD=ax+aC*20
aE= *_i32(a,uint32(aD))
if aE==0{b=d
goto c
}
g=aD
aF=aE
J=0
p:if aF!=aB|-2147483648{goto e
}
aG= *_i32(a,uint32(g)+4)
aY= *_i32(a,uint32(n)+12)
if aY==0{goto f
}
if l1!=aG{goto f
}
aZ= *_i32(a,uint32(g)+8)
if aZ!=0{goto f
}
a0= *_i32(a,uint32(g)+12)
if a0==0{goto i
}
f:a1=Fn37990(m,aG,l1)
a=m.M
if a1!=0{goto e
}
a2= *_i32(a,uint32(g)+8)
if a2!=0{goto e
}
a3= *_i32(a,uint32(g)+12)
if a3==0{goto i
}
e:aH=J+(aC+1)
if aH&I!=0{goto q
}
K=ax
r:L= *_i32(a,uint32(K))
if L==0{b=d
goto c
}
aI=J+1
if uint32(aI)<=uint32((aH-L)&I){g=K
aF=L
J=aI
goto p
}
b=d
c:if b==0{c=d
goto a
}
a5= *_i32(a,uint32(l0)+172)
if a5==0{goto s
}
t:aK= *_i32(a,uint32(b)+8)
if aK!=0{goto u
}
p=l
v:a9= *(*int32)(unsafe.Add(a,_consts[136]))
j=m.T0[a9].(func(*base.Module,int32)int32)(m,8)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if j==0{goto w
}
*_i32(a,uint32(j)+4)=p
*_i32(a,uint32(j))=b
bd= *_i32(a,uint32(l0)+172)
be=Fn15172(m,bd,l1,j)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be<0{goto x
}
bl= *_i32(a,uint32(j)+4)
c=bl
a:m.G0=o+16
return c
l:h=0
if i==h{f=h
goto d
}
if l1==0{f=h
goto d
}
O= *_i32(a,uint32(i)+4)
if O==0{f=h
goto d
}
P= *_i32(a,uint32(i)+16)
Q=base.I32_rotl(P,int32(15))
R=P^15104
S=int32(*_u8(a,uint32(l1)))
if S!=0{goto y
}
s=R
Y=Q
z:Z= *_i32(a,uint32(i))
aa=s*81
ab=7
t=5
u=base.I32_rotl(aa+base.I32_rotl(Y+s*9,ab)*t,ab)*t
v=u^aa+base.I32_rotl(u,int32(14))
w=v^u+base.I32_rotl(v,int32(26))
ac=w^v+base.I32_rotl(w,t)
ad=ac^w+base.I32_rotl(ac,int32(24))
x=O-1
ae=ad&x
af=Z+ae*20
ag= *_i32(a,uint32(af))
if ag==0{f=h
goto d
}
e=af
ah=ag
y=0
A:if ah!=ad|-2147483648{goto g
}
ai= *_i32(a,uint32(e)+4)
aP= *_i32(a,uint32(i)+12)
if aP==0{goto h
}
if l1!=ai{goto h
}
aQ= *_i32(a,uint32(e)+8)
if aQ!=0{goto h
}
aR= *_i32(a,uint32(e)+12)
if aR==0{goto j
}
h:aS=Fn37990(m,ai,l1)
a=m.M
if aS!=0{goto g
}
aT= *_i32(a,uint32(e)+8)
if aT!=0{goto g
}
aU= *_i32(a,uint32(e)+12)
if aU==0{goto j
}
g:aj=y+(ae+1)
if aj&x!=0{goto B
}
z=Z
C:A= *_i32(a,uint32(z))
if A==0{f=h
goto d
}
ak=y+1
if uint32(ak)<=uint32((aj-A)&x){e=z
ah=A
y=ak
goto A
}
f=h
d:if f!=0{goto D
}
al=0
aX= *(*int32)(unsafe.Add(a,_consts[235]))
if aX==al{c=al
goto a
}
goto m
y:T=S
q=l1+1
U=R
V=Q
E:r=(U+T&255)*9
W=base.I32_rotl(r+V,int32(7))*5
X=int32(*_u8(a,uint32(q)))
if X!=0{T=X
q=q+1
U=r
V=W
goto E
}
s=r
Y=W
goto z
F:aV= *_i32(a,uint32(e)+16)
f=aV
goto d
j:goto F
B:z=e+20
goto C
D:aW= *_i32(a,uint32(f)+4)
c=aW
goto a
n:ar=aq
B=l1+1
as=ap
at=ao
G:C=(as+ar&255)*9
au=base.I32_rotl(C+at,int32(7))*5
av=int32(*_u8(a,uint32(B)))
if av!=0{ar=av
B=B+1
as=C
at=au
goto G
}
D=C
aw=au
goto o
H:a4= *_i32(a,uint32(g)+16)
b=a4
goto c
i:goto H
q:K=g+20
goto r
s:aJ=Fn15163(m,10)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
*_i32(a,uint32(l0)+172)=aJ
if aJ==0{c=d
goto a
}
goto t
b:return 0
u:a7=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
p=a7
goto v
w:k=0
Fn37099(m,k,k,k,9768776,k)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
aL= *_i32(a,uint32(b)+12)
if aL==0{c=k
goto a
}
m.T0[aL].(func(*base.Module,int32,int32,int32))(m,l0,l1,p)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
c=k
goto a
x: *_i32(a,uint32(o))=l1
N=0
Fn37099(m,N,l0,N,9822659,o)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
bh= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=bh+1
aM= *_i32(a,uint32(b)+12)
if aM!=0{goto I
}
k:bj= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[bj].(func(*base.Module,int32))(m,j)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
c=N
goto a
I:m.T0[aM].(func(*base.Module,int32,int32,int32))(m,l0,l1,p)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
goto k
goto k
}
func Fn37261(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,u,d,v,k,w,g,b,x,y,c,z,A,B,C,D int32
var E,F,G,H,I,h,l,J,K,L,n,o,N,p,q,O int32
var P,Q,R,S,r,T,U,V,W,X,Y int32
var i,e,f,s,t float64
_,_=G,R
j=0
if l1!=1{goto f
}
d= *_i32(a,uint32(l0)+16)
if d==0{g=j
goto c
}
v= *_i32(a,uint32(d)+8)
if v==0{g=j
goto c
}
k=0
*_i32(a,uint32(d)+8)=k
w= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=k
g=w
c:b=Fn16153(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
if y!=0{goto d
}
c=Fn16156(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto b
}
A= *_i32(a,uint32(b))
if A==0{goto b
}
B= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(B))
i=Fn16178(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if base.F64_ne(i,i)!=0{goto b
}
E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(E))
G=Fn16161(m,c,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b))
if I<2{goto b
}
h=4
e=i
l=1
g:J= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(J+h))
f=Fn16178(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if base.F64_ne(f,f)!=0{goto h
}
if base.F64_gt(e,f)==0{goto i
}
t=e
j:r=l+1
T= *_i32(a,uint32(b))
if r<T{h=h+4
e=t
l=r
goto g
}
b:Fn16157(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if g!=0{goto k
}
e:W=Fn16165(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn16145(m,l0,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:return
f:Fn16139(m,l0,12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
return
a:return
h:n= *_i32(a,uint32(c))
if n<=0{goto b
}
o=n<<2
if o!=0{goto l
}
m: *_i32(a,uint32(c))=0
goto b
l:N= *_i32(a,uint32(c)+8)
base.MemoryFill(m,N,int32(0),o)
goto m
i:if base.F64_lt(e,f)!=0{goto n
}
s=e
o:P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(P+h))
R=Fn16161(m,c,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=s
goto j
n:p= *_i32(a,uint32(c))
if 0<p{goto p
}
q:s=f
goto o
p:q=p<<2
if q!=0{goto r
}
s: *_i32(a,uint32(c))=0
goto q
r:O= *_i32(a,uint32(c)+8)
base.MemoryFill(m,O,int32(0),q)
goto s
k:Fn15364(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto e
goto e
}
func Fn37262(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,u,d,v,k,w,g,b,x,y,c,z,A,B,C,D int32
var E,F,G,H,I,h,l,J,K,L,n,o,N,p,q,O int32
var P,Q,R,S,r,T,U,V,W,X,Y int32
var i,e,f,s,t float64
_,_=G,R
j=0
if l1!=1{goto f
}
d= *_i32(a,uint32(l0)+16)
if d==0{g=j
goto c
}
v= *_i32(a,uint32(d)+8)
if v==0{g=j
goto c
}
k=0
*_i32(a,uint32(d)+8)=k
w= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=k
g=w
c:b=Fn16153(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
if y!=0{goto d
}
c=Fn16156(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto b
}
A= *_i32(a,uint32(b))
if A==0{goto b
}
B= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(B))
i=Fn16178(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if base.F64_ne(i,i)!=0{goto b
}
E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(E))
G=Fn16161(m,c,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b))
if I<2{goto b
}
h=4
e=i
l=1
g:J= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(J+h))
f=Fn16178(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if base.F64_ne(f,f)!=0{goto h
}
if base.F64_lt(e,f)==0{goto i
}
t=e
j:r=l+1
T= *_i32(a,uint32(b))
if r<T{h=h+4
e=t
l=r
goto g
}
b:Fn16157(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if g!=0{goto k
}
e:W=Fn16165(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn16145(m,l0,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:return
f:Fn16139(m,l0,12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
return
a:return
h:n= *_i32(a,uint32(c))
if n<=0{goto b
}
o=n<<2
if o!=0{goto l
}
m: *_i32(a,uint32(c))=0
goto b
l:N= *_i32(a,uint32(c)+8)
base.MemoryFill(m,N,int32(0),o)
goto m
i:if base.F64_gt(e,f)!=0{goto n
}
s=e
o:P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(P+h))
R=Fn16161(m,c,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=s
goto j
n:p= *_i32(a,uint32(c))
if 0<p{goto p
}
q:s=f
goto o
p:q=p<<2
if q!=0{goto r
}
s: *_i32(a,uint32(c))=0
goto q
r:O= *_i32(a,uint32(c)+8)
base.MemoryFill(m,O,int32(0),q)
goto s
k:Fn15364(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto e
goto e
}
func Fn37304(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,F,G,H,I,k,J,K,r,L,N,O,P,d,Q,c int32
var R,S,b,T,U,V,W,h,x,s,t,l,i,y,u,v int32
var n,z,w,o,p,e,X,Y,j,Z,aa,ab,ac,ad,ae,A int32
var B,af,ag,f,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var C int64
var as,at,q,D,E float64
g=0
F=m.G0
G=m.G4
if F-G<65536{goto j
}
H=m.G0
m.G0=H-32
if l1!=2{goto k
}
k=Fn16150(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+8)
if K!=0{goto b
}
r=Fn16150(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+8)
if N!=0{goto l
}
if k==0{f=g
goto d
}
if r==0{f=g
goto d
}
d=Fn37329(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d==0{f=g
goto d
}
c=Fn37329(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto m
}
S= *(*int32)(unsafe.Add(a,_consts[136]))
b=m.T0[S].(func(*base.Module,int32)int32)(m,16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto n
}
C=0
*_i64(a,uint32(b)+8)=C
*_i64(a,uint32(b))=C
h= *_i32(a,uint32(d))
if 0<h{goto o
}
s= *_i32(a,uint32(c))
if h==0{t=s
goto e
}
if-2147483648-h<s{t=s
goto e
}
e=0
c:if e!=0{goto p
}
X= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[X].(func(*base.Module,int32))(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j=g
i:Z= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[Z].(func(*base.Module,int32))(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[ab].(func(*base.Module,int32))(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if j==0{f=0
goto d
}
ad=Fn37334(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A=j
B=ad
q:af= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[af].(func(*base.Module,int32))(m,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=B
d:ah= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[ah].(func(*base.Module,int32))(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[aj].(func(*base.Module,int32))(m,r)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if f==0{goto r
}
ao=Fn16176(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn16145(m,l0,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:ar=m.G0
m.G0=ar+32
return
j:base.Wasm_trap_unreachable()
for{}
k:Fn16139(m,l0,12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
l:O= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[O].(func(*base.Module,int32))(m,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
m:A=d
B=0
goto q
n:U= *(*int32)(unsafe.Add(a,_consts[236]))
V= *(*int32)(unsafe.Add(a,_consts[237]))
m.T0[V].(func(*base.Module,int32,int32,int32))(m,U,9722426,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
j=g
goto i
e:l=h+t
*_i32(a,uint32(b))=l
i= *_i32(a,uint32(d)+4)
if 0<i{goto s
}
u= *_i32(a,uint32(c)+4)
if i==0{v=u
goto f
}
if-2147483648-i<u{v=u
goto f
}
e=0
goto c
o:x= *_i32(a,uint32(c))
if x<=h^2147483647{t=x
goto e
}
e=0
goto c
f:n=i+v
*_i32(a,uint32(b)+4)=n
as= *_f64(a,uint32(d)+8)
at= *_f64(a,uint32(c)+8)
q=base.F64_add(as,at)
*_f64(a,uint32(b)+8)=q
if base.F64_ge(q,float64(86400))!=0{goto t
}
w=n
E=q
u:o=0
if o<=w{goto v
}
if 0<l{p=o
goto g
}
h:p=1
g:e=p
goto c
s:y= *_i32(a,uint32(c)+4)
if y<=i^2147483647{v=y
goto f
}
e=0
goto c
t:if n!=2147483647{z=n+1
*_i32(a,uint32(b)+4)=z
D=base.F64_add(q,float64(-86400))
*_f64(a,uint32(b)+8)=D
w=z
E=D
goto u
}
e=0
goto c
v:if w==0{goto w
}
if 0<=l{goto h
}
p=o
goto g
w:if base.F64_gt(E,float64(0))==0{goto h
}
if 0<=l{goto h
}
p=o
goto g
p:j=b
goto i
r:al=Fn16175(m,9844351)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn16145(m,l0,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
goto b
}
func Fn37324(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,j,c,t,u,v,k,w,d,x,l,y int32
var z,A,B,C,D,E,F,G,f,g,h,n,H,I,J,K int32
var L,N,e,i,O,P,Q,R,S,T,o,U,V int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
b=r-32
m.G0=b
if 2<=uint32(l1){goto f
}
j=1
if l1==j{goto g
}
h:k=Fn37335(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k==0{goto i
}
f=0
g=j
h=k
j:n=Fn37332(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[I].(func(*base.Module,int32))(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n==0{e=f
i=g
goto c
}
K=Fn16176(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn16145(m,l0,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if g==0{o=f
goto d
}
b:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn16139(m,l0,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
d:U= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[U].(func(*base.Module,int32))(m,o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+16)=e
O= *(*int32)(unsafe.Add(a,_consts[238]))
P= *(*int32)(unsafe.Add(a,_consts[239]))
m.T0[P].(func(*base.Module,int32,int32,int32))(m,O,9735551,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn16175(m,9844351)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn16145(m,l0,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if i!=0{goto b
}
o=e
goto d
i: *_i32(a,uint32(b))=0
B= *(*int32)(unsafe.Add(a,_consts[238]))
C= *(*int32)(unsafe.Add(a,_consts[239]))
m.T0[C].(func(*base.Module,int32,int32,int32))(m,B,9735551,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn16175(m,9844351)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn16145(m,l0,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k:d=Fn37328(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto l
}
l=0
y= *_i32(a,uint32(d))
switch y-1{case 0,14:f=c
g=l
h=d
goto j
default:}
z= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[z].(func(*base.Module,int32))(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=c
i=l
goto c
g:c=Fn16150(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
if u!=0{goto m
}
if c!=0{goto k
}
goto h
m:Fn16139(m,l0,11)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
l:e=c
i=0
goto c
}
func Fn37982(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var u,N,v,g,w,x,h,O,y,i,z,A,j,P,q,k int32
var B,C,l,Q,D,E,a,b,c,R,n,r,S,F,G,H int32
var I,s,t,o,e,f,p,J,T,K,L int32
u=0
if l0&3==u{goto c
}
if l2==0{goto c
}
N=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if N==l1&255{goto f
}
v=1
g=l2-v
w=0
x=base.B2i32(g!=w)
h=l0+v
if h&3==w{a=h
b=g
c=x
goto a
}
if g==0{a=h
b=g
c=x
goto a
}
O=int32(*(*uint8)(unsafe.Add(d,uint32(h))))
if O==l1&255{e=h
f=g
goto b
}
y=2
i=l2-y
z=0
A=base.B2i32(i!=z)
j=l0+y
if j&3==z{a=j
b=i
c=A
goto a
}
if i==0{a=j
b=i
c=A
goto a
}
P=int32(*(*uint8)(unsafe.Add(d,uint32(j))))
if P==l1&255{e=j
f=i
goto b
}
q=3
k=l2-q
B=0
C=base.B2i32(k!=B)
l=l0+q
if l&q==B{a=l
b=k
c=C
goto a
}
if k==0{a=l
b=k
c=C
goto a
}
Q=int32(*(*uint8)(unsafe.Add(d,uint32(l))))
if Q==l1&255{e=l
f=k
goto b
}
D=4
E=l2-D
a=l0+D
b=E
c=base.B2i32(E!=0)
a:if c==0{goto d
}
R=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
if R==l1&255{t=a
o=b
goto e
}
if uint32(b)<4{t=a
o=b
goto e
}
n=a
r=b
g:S= *(*int32)(unsafe.Add(d,uint32(n)))
F=S^l1&255*16843009
G= -2139062144
if(16843008-F|F)&G!=G{e=n
f=r
goto b
}
H=4
I=n+H
s=r-H
if 3<uint32(s){n=I
r=s
goto g
}
t=I
o=s
e:if o==0{goto d
}
e=t
f=o
b:p=e
J=f
h:T=int32(*(*uint8)(unsafe.Add(d,uint32(p))))
if l1&255==T{goto i
}
K=1
L=J-K
if L!=0{p=p+K
J=L
goto h
}
d:return 0
c:a=l0
b=l2
c=base.B2i32(l2!=u)
goto a
f:e=l0
f=l2
goto b
i:return p
}
func Fn37985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,v,w,i,j,x,y,k,l,z,n,o,p,A,B,c int32
var b,e,C,q,D,E,F,G,r,f,H,d,s,g,t,I int32
var J,u,K,h int32
if(l0^l1)&3!=0{goto d
}
if l1&3==0{c=l0
b=l1
goto a
}
v=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0))=uint8(v)
if v==0{goto e
}
w=1
i=l0+w
j=l1+w
if j&3==0{goto f
}
x=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(x)
if x==0{h=i
goto b
}
y=2
k=l0+y
l=l1+y
if l&3==0{goto g
}
z=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(k))=uint8(z)
if z==0{h=k
goto b
}
n=3
o=l0+n
p=l1+n
if p&n==0{goto h
}
A=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(A)
if A==0{h=o
goto b
}
B=4
c=l0+B
b=l1+B
a:e= *_i32(a,uint32(b))
C= -2139062144
if(16843008-e|e)&C!=C{d=c
s=b
g=e
goto c
}
q=c
D=b
E=e
i: *_i32(a,uint32(q))=E
F=4
G=q+F
r=D+F
f= *_i32(a,uint32(r))
H= -2139062144
if(16843008-f|f)&H==H{q=G
D=r
E=f
goto i
}
d=G
s=r
g=f
c: *_u8(a,uint32(d))=uint8(g)
if g&255==0{goto j
}
t=s+1
I=d
k:J=1
u=I+J
K=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(u))=uint8(K)
if K!=0{t=t+J
I=u
goto k
}
h=u
b:return h
d:L=int32(*_u8(a,uint32(l1)))
d=l0
s=l1
g=L
goto c
e:return l0
f:c=i
b=j
goto a
g:c=k
b=l
goto a
h:c=o
b=p
goto a
j:return d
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
