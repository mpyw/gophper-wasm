//go:build !arm64 && !amd64

package p232
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p231"
"math"
"unsafe"
)
func Fn193(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,n,D,i,E,o,F,G,t,H,I,p,g,h,c,u int32
var b,J,j,K,v,L,q,r,w,x,y,k,z,l,A,N int32
var B,C,O,P,Q,d,e,f,R,S,T int32
_=S
s=0
n= *_i32(a,uint32(l0)+28)
if 3<=uint32(n){goto e
}
if n==0{goto f
}
o=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto g
}
t=Fn11520(m,o,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t!=0{p=t
goto d
}
Fn11503(m,9,1,0,4,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
e:Fn11502(m,0,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
b:R= *_i32(a,uint32(l0)+16)
S=Fn187(m,R-8,e,f,0,d,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
f:d=0
e=s
f=s
goto b
d:g=p+20
h= *_i32(a,uint32(p)+16)
if n!=2{goto h
}
c=l0- -64
u=int32(*_u8(a,uint32(l0)+72))
if u==8{goto i
}
B=u
j:if B&255==1{d=0
e=g
f=h
goto b
}
C= *(*int32)(unsafe.Add(a,_consts[0]))
if C==0{goto k
}
P= *_i32(a,uint32(C)+4)
Fn11503(m,4,2,P+20,0,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
g:G= *_i32(a,uint32(o))
p=G
goto d
h:d=0
e=g
f=h
goto b
i:b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{goto l
}
J= *_i32(a,uint32(c))
j= *_i32(a,uint32(J)+16)
if b==j{goto m
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto n
}
y=j
o:k= *_i32(a,uint32(y)+8)
z=base.B2i32(k==b)
if k==b{l=z
goto c
}
if k!=0{y=k
goto o
}
l=z
c:A=l
p:if A!=0{goto q
}
N=int32(*_u8(a,uint32(l0)+72))
B=N
goto j
l:d=c
e=g
f=h
goto b
m:d=c
e=g
f=h
goto b
n:v= *_i32(a,uint32(j)+312)
if v==0{goto r
}
L= *_i32(a,uint32(j)+328)
q=L
r=v-1
s:w= *_i32(a,uint32(q))
x=base.B2i32(w==b)
if w==b{l=x
goto c
}
if r!=0{q=q+4
r=r-1
goto s
}
l=x
goto c
r:A=0
goto p
q:d=c
e=g
f=h
goto b
k:Fn11503(m,9,2,0,19,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
}
func Fn236(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,t,b,u,k,v,d,w,l,x,y,e,z,n,A,B int32
var f,C,o,D,E,g,h,p,q,r,s,F,G,i,H,c int32
var I,J,K int32
var L,N,O,P,Q,R int64
j=0
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=3{goto e
}
d=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto f
}
l=1
x=Fn11526(m,d,b+24,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{g=d
h=l
goto b
}
g:e=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto h
}
n=2
A=Fn11526(m,e,b+16,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{g=e
h=n
goto b
}
i:f=l0+80
C=int32(*_u8(a,uint32(l0)+88))
if C==4{goto j
}
o=3
D=Fn11526(m,f,b+8,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto c
}
g=f
h=o
b:p=g
q=h
r=9
k:s=0
Fn11503(m,r,q,s,s,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l:m.G0=b+32
return
c:G= *_i32(a,uint32(l0)+16)
i=Fn132(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c= *_i32(a,uint32(i-8))
if c==0{goto m
}
P= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+16)=P
Q= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=Q
R= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c))=R
Fn387(m,c,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=i
goto l
e:k=3
Fn11502(m,k,k)
a=m.M
v=m.ExcPending
if v==0{p=j
q=j
r=1
goto k
}
a:return
f:L= *_i64(a,uint32(d))
*_i64(a,uint32(b)+24)=L
goto g
h:N= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=N
goto i
j:O= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=O
goto c
m:I= *_i32(a,uint32(i)+16)
Fn195(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
goto d
}
func Fn292(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
var k,l,n,o,p,q,r,s int64
c=0
d= *_i32(a,uint32(l0)+16)
switch d-3{case 0:goto b
default:b=c
case 2:goto c
case 4:goto d
case 5:goto e
case 8:goto f
case 13:goto g
case 15:goto h
}
a:return b
g:r= *_i64(a,uint32(l0)+20)
s= *_i64(a,uint32(l0+28))
b=base.B2i32(r^6874010861743337065|(s^7310575178854198885)==0)
goto a
h:o= *_i64(a,uint32(l0)+20)
p= *_i64(a,uint32(l0+28))
q=int64(*_u16(a,uint32(l0+36)))
return base.B2i32(o^6874010861743337065|(p^7017839073089909875)|(q^25972)==0)
f:l= *_i64(a,uint32(l0)+20)
n= *_i64(a,uint32(l0+23))
if l^7954890152741135730|(n^8315161612809040501)!=0{b=c
goto a
}
return 1
e:k= *_i64(a,uint32(l0)+20)
if k!=7809653462537629289{b=c
goto a
}
return 1
b:i=int32(*_u16(a,uint32(l0)+20))
j=int32(*_u8(a,uint32(l0+22)))
if i^28261|(j^100)!=0{b=c
goto a
}
return 1
d:g= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0+23))
if g^1920103779|(h^1953391986)!=0{b=c
goto a
}
return 1
c:e= *_i32(a,uint32(l0)+20)
f=int32(*_u8(a,uint32(l0+24)))
if e^1918989427|(f^116)!=0{b=c
goto a
}
return 1
}
func Fn306(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,c,h,u,i,v,j,k,w,l,n,o,p,x,b,y int32
var z,A,B,C,q,d,g,r,D,e,E,F,G,H,I,J int32
var K,L,N,O int32
var f,s,P int64
_,_=G,N
t=m.G0
c=t-16
m.G0=c
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto e
}
k=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==7{goto f
}
l=k
n=9
o=6
p=1
g:Fn11503(m,n,p,0,o,l)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c:m.G0=c+16
return
f:b= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(k))
Fn11546(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[1]))
if A!=0{goto a
}
B=int32(*_u8(a,uint32(b)+40))
if B==0{goto a
}
C=int32(*_u8(a,uint32(b)+56))
if C==0{goto a
}
q=int32(*_u8(a,uint32(b)+72))
if q==0{goto a
}
f= *_i64(a,uint32(b)+32)
if f<0{goto a
}
s= *_i64(a,uint32(b)+48)
if 999999999<uint64(s){goto a
}
d=b-16
g=base.I32_wrap_i64(s)
if 9223372035<uint64(f){goto h
}
if 999999999<uint32(g){goto i
}
*_i32(a,uint32(d)+8)=g
*_i64(a,uint32(d))=f
r=0
D=(base.B2i32(g!=r)|base.B2i32(f!=0))&base.B2i32(q==3)
*_u8(a,uint32(d)+12)=uint8(D)
e=r
d:if e!=0{goto j
}
P= *_i64(a,uint32(d))
if 9223372036<=uint64(P){goto k
}
I=int32(*_u8(a,uint32(b-4)))
J=int32(*_u8(a,uint32(b)+72))
if I==base.B2i32(J==3){goto c
}
a:K= *_i32(a,uint32(b)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(c))=L+20
N=Fn11991(m,0,0,8520525,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto c
e:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{j=0
l=j
n=h
o=0
p=j
goto g
}
b:return
h:e=10
goto d
i:e=11
goto d
j:Fn307(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
k:F= *(*int32)(unsafe.Add(a,_consts[2]))
G=Fn11970(m,F,9517320,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
goto a
}
func Fn389(m*base.Module,l0 int32,l1 int64){a:=m.M
var c,g,h,z,A,B int32
var d,i,j,k,l,n,e,o,p,q,b,C,D,r,E,f int64
var F,G,s,t,u,v,w,x,y,H int64
c=0
*_i32(a,uint32(l0)+212)=c
*_i64(a,uint32(l0)+204)=4294967297
*_i64(a,uint32(l0)+176)=l1
*_i32(a,uint32(l0)+68)=c
*_i32(a,uint32(l0)+56)=c
d=86400
i=base.I64_div_s(l1,d)
j=l1-i*d
k=j>>63
l=k&d+j
g=base.I32_wrap_i64(l)
h=60
z=base.I32_rem_u_s(g,h)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(z)
A=base.I32_div_u_s(g,int32(3600))
n=base.I64_extend_i32_u(A)
*_i64(a,uint32(l0)+24)=n
B=base.I32_div_s(base.I32_wrap_i64(n*4294963696+l),h)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(B)
e=i+k
o=e+719468
if e< -719468{p=e+573372
}else{p=o
}
q=base.I64_div_s(p,int64(146097))
b=q*-146097+o
C=base.I64_div_u_s(b,int64(36524))
D=base.I64_div_u_s(b,int64(146096))
r=1460
E=base.I64_div_u_s(b,r)
f=b+C-(D+E)
F=base.I64_div_u_s(f,r)
G=base.I64_div_u_s(f,int64(36500))
s=base.I64_div_u_s(f,int64(365))
t=b-F+G+s*-365
u=t*5+2
if uint64(u)<1530{v=3
}else{v= -9
}
w=153
x=base.I64_div_u_s(u,w)
y=v+x
*_i64(a,uint32(l0)+8)=y
H=base.I64_div_u_s(x*w+2,int64(5))
*_i64(a,uint32(l0)+16)=t-H+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(y<3))+(s+q*400)
return
}
func Fn400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,V,b,q,W,X,Y,r,Z,aa,ab,ac,ad,ae,af,e int32
var s,t,u,v,f,ag,c,j,ah,ai,aj,w,d,k,ak,al int32
var am,x,y int32
var z,A,B,C,an,l,D,ao,ap,g,E,F,n,aq,ar,as int64
var o,G,at,au,h,H,I,p,av,aw,J,K,ax,ay int64
var L,N,O,P,Q,R,az,aA,S,T,U float64
_=ag
i=0
V=m.G0
b=V-16
m.G0=b
q= *_i32(a,uint32(l0)+216)
W= *_i32(a,uint32(l1)+216)
if q!=W{e=i
goto a
}
switch q-1{case 0,1:goto b
case 2:goto c
default:e=i
}
a:s=e
d:if s!=0{goto e
}
ax= *_i64(a,uint32(l0)+176)
ay= *_i64(a,uint32(l1)+176)
S=base.F64_abs(base.F64_div(base.F64_convert_i64_s(ax-ay),float64(86400)))
T=float64(2.147483647e+09)
if base.F64_le(S,T)!=0{goto f
}
U=T
g:y=base.I32_trunc_sat_f64_s(U)
h:m.G0=b+16
return y
c:ab= *_i32(a,uint32(l0)+64)
ac= *_i32(a,uint32(ab))
ad= *_i32(a,uint32(l1)+64)
ae= *_i32(a,uint32(ad))
af=Fn37990(m,ac,ae)
a=m.M
if af!=0{e=i
goto a
}
e=1
goto a
b:X= *_i32(a,uint32(l0)+56)
Y= *_i32(a,uint32(l0)+68)
r=3600
Z= *_i32(a,uint32(l1)+56)
aa= *_i32(a,uint32(l1)+68)
s=base.B2i32(X+Y*r==Z+aa*r)
goto d
e:z= *_i64(a,uint32(l0)+176)
A= *_i64(a,uint32(l1)+176)
if z==A{goto i
}
if z<A{goto j
}
u=1
k:v=u
l:f=v
m:ag=base.B2i32(f<0)
if f<0{goto n
}
c=l1
o:j= *_i32(a,uint32(c)+24)
ah= *_i32(a,uint32(c)+32)
ai= *_i32(a,uint32(c)+40)
aj= *_i32(a,uint32(c)+48)
w=b+8
L=base.F64_div(base.F64_convert_i32_s(aj),float64(3.6e+09))
N=base.F64_div(base.F64_convert_i32_s(ai),float64(3600))
O=base.F64_div(base.F64_convert_i32_s(ah),float64(60))
if 0<=j{goto p
}
*_f64(a,uint32(w))=base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(j),O),N),L)
q:if f<0{goto r
}
d=l0
s:k= *_i32(a,uint32(d)+24)
ak= *_i32(a,uint32(d)+32)
al= *_i32(a,uint32(d)+40)
am= *_i32(a,uint32(d)+48)
P=base.F64_div(base.F64_convert_i32_s(am),float64(3.6e+09))
Q=base.F64_div(base.F64_convert_i32_s(al),float64(3600))
R=base.F64_div(base.F64_convert_i32_s(ak),float64(60))
if 0<=k{goto t
}
*_f64(a,uint32(b))=base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(k),R),Q),P)
u:an= *_i64(a,uint32(l0)+16)
l= *_i64(a,uint32(l0)+8)
if 2<l{goto v
}
D=9
w:ao=base.I64_div_s((D+l)*153+2,int64(5))
ap= *_i64(a,uint32(l0))
g=ap-base.I64_extend_i32_u(base.B2i32(l<3))
if g<0{goto x
}
E=g
y:F=base.I64_div_s(E,int64(400))
n=F*-400+g
aq=base.I64_div_s(n,int64(4))
ar=base.I64_div_s(n,int64(-100))
as= *_i64(a,uint32(l1)+16)
o= *_i64(a,uint32(l1)+8)
if 2<o{goto z
}
G=9
A:at=base.I64_div_s((G+o)*153+2,int64(5))
au= *_i64(a,uint32(l1))
h=au-base.I64_extend_i32_u(base.B2i32(o<3))
if h<0{goto B
}
H=h
C:I=base.I64_div_s(H,int64(400))
p=I*-400+h
av=base.I64_div_s(p,int64(4))
aw=base.I64_div_s(p,int64(-100))
J=an+ao+F*146097+aq+n*365+ar-719469-(as+at+I*146097+av+p*365+aw-719469)
K=J>>63
x=base.I32_wrap_i64(J^K-K)
az= *_f64(a,uint32(b))
aA= *_f64(a,uint32(b)+8)
y=x-base.B2i32(0<x)&base.F64_lt(az,aA)
goto h
i:B= *_i64(a,uint32(l0)+48)
C= *_i64(a,uint32(l1)+48)
if B==C{v=0
goto l
}
if B<C{goto D
}
t=1
E:f=t
goto m
D:t= -1
goto E
j:u= -1
goto k
n:c=l0
goto o
p: *_f64(a,uint32(w))=base.F64_add(base.F64_add(base.F64_add(O,base.F64_convert_i32_u(j)),N),L)
goto q
r:d=l1
goto s
t: *_f64(a,uint32(b))=base.F64_add(base.F64_add(base.F64_add(R,base.F64_convert_i32_u(k)),Q),P)
goto u
v:D= -3
goto w
x:E=g-399
goto y
z:G= -3
goto A
B:H=h-399
goto C
f:U=S
goto g
}
func Fn431(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,x,h,i,j,k,l,y,n,o,p,q,z,A,r int32
var B,C,s,d,t,u,D,E,F,G,e,H,b,I,v,c int32
var w int32
f= *_i32(a,uint32(l0)+28)
if 2<=uint32(f){goto f
}
if f==0{goto c
}
i=int32(*_u8(a,uint32(l0)+56))
if i==3{goto g
}
switch i-1{case 0:goto c
case 1:goto h
default:}
j=1
k=l0+48
l=Fn11523(m,k,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l!=2{goto i
}
n=k
o=9
p=j
q=3
j:Fn11503(m,o,p,0,q,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:if c!=0{goto k
}
w=2
l: *_i32(a,uint32(l1)+8)=w
return
d: *(*int32)(unsafe.Add(a,_consts[3]))=0
*(*int32)(unsafe.Add(a,_consts[4]))=179
H= *(*int32)(unsafe.Add(a,_consts[5]))
if H!=0{c=e
goto b
}
b=Fn11437(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=b
v=0
*_u8(a,uint32(b)+20)=uint8(v)
*_i32(a,uint32(b)+16)=180
*_i32(a,uint32(b)+12)=52
*_i32(a,uint32(b)+8)=v
*_i64(a,uint32(b))=0
c=e
goto b
g:G= *(*int32)(unsafe.Add(a,_consts[4]))
e=base.B2i32(G==179)
goto d
e:t=0
*(*int32)(unsafe.Add(a,_consts[3]))=t
*(*int32)(unsafe.Add(a,_consts[4]))=t
u= *(*int32)(unsafe.Add(a,_consts[5]))
if u==0{c=d
goto b
}
Fn13518(m,u)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[5]))
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=0
c=d
goto b
i:C= *(*int32)(unsafe.Add(a,_consts[4]))
s=base.B2i32(C==179)
if l!=0{e=s
goto d
}
d=s
goto e
h:B= *(*int32)(unsafe.Add(a,_consts[4]))
d=base.B2i32(B==179)
goto e
c:A= *(*int32)(unsafe.Add(a,_consts[4]))
if A==179{goto m
}
r=2
n: *_i32(a,uint32(l1)+8)=r
return
f:g=1
Fn11502(m,0,g)
a=m.M
x=m.ExcPending
if x==0{h=0
n=h
o=g
p=h
q=0
goto j
}
a:return
m:r=3
goto n
k:w=3
goto l
}
func Fn698(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,h,q,P,d,b,Q,f,R,S,T,U,V,r,W,s int32
var X,t,Y,u,Z,v,w,aa,ab,ac,ad,ae,af,x,i,e int32
var c,ag,g,ah,ai,aj,ak,al,y,am,z,an,A,ao,B,ap int32
var C,D,aq,ar,as,at,au,av,E,j,k,aw,F,ax,G,ay int32
var az,H,o,aA,aB,I,l,n,aC,J,aD,aE,aF,K,L,p int32
var N int32
O=m.G0
h=O-16
m.G0=h
q= *_i32(a,uint32(l1)+4)
if q==0{goto f
}
N=q
g:m.G0=h+16
return N
f:P= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(l1))
b=h+8
if b!=0{goto h
}
i=4
c:e= *_i32(a,uint32(l1))
c=h+12
if c!=0{goto i
}
j=4
d:k=0
aw=base.B2i32(i<k)
if base.B2i32(aw==k)&base.B2i32(k<=j)==k{goto j
}
G=Fn11470(m,P+1,4)
a=m.M
ay=m.ExcPending
if ay!=0{goto e
}
az= *_i32(a,uint32(h)+8)
H=l0
o=az
k:aA=int32(*_u8(a,uint32(o)))
aB=int32(*_u8(a,uint32(o)+1))
I=o+2
l=Fn37997(m,I)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
aC=m.ExcPending
if aC!=0{goto e
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
J=n+20
if l!=0{goto l
}
m: *_i32(a,uint32(G+aA<<10+aB<<2))=n
aD=0
*_u8(a,uint32(l+J))=uint8(aD)
aE= *_i32(a,uint32(h)+8)
aF= *_i32(a,uint32(h)+12)
K=aE+aF
*_i32(a,uint32(h)+8)=K
L=H-1
if L!=0{H=L
o=K
goto k
}
p=G
n: *_i32(a,uint32(l1)+4)=p
N=p
goto g
h:if d==0{goto o
}
Q= *_i32(a,uint32(d)+56)
if Q!=1346589253{goto p
}
f= *_i32(a,uint32(d)+72)
if f&1==0{goto q
}
switch int32(19){case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8:goto z
case 9:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 13:goto E
case 14:goto F
case 15:goto G
case 16:goto H
case 17:goto I
case 18:goto J
case 19:goto K
case 20:goto L
case 21:goto M
case 22:goto N
case 23:goto O
case 24:goto P
case 25:goto Q
case 26:goto R
default:x= -34
}
S:i=x
goto c
o:i= -51
goto c
p:i= -31
goto c
q:i= -32
goto c
a:x=0
goto S
N:af= *_i32(a,uint32(d)+52)
*_i32(a,uint32(b))=af
goto a
L:ae=int32(*_u16(a,uint32(d)+98))
*_i32(a,uint32(b))=ae
goto a
K: *_i32(a,uint32(b))=d+112
goto a
I:ad=int32(*_u16(a,uint32(d)+110))
*_i32(a,uint32(b))=ad
goto a
J:ac=int32(*_u16(a,uint32(d)+108))
*_i32(a,uint32(b))=ac
goto a
H:ab=int32(*_u16(a,uint32(d)+102))
*_i32(a,uint32(b))=ab
goto a
G:aa=int32(*_u16(a,uint32(d)+100))
*_i32(a,uint32(b))=aa
goto a
F:w= *_i32(a,uint32(d)+80)
*_i32(a,uint32(b))=w
if w!= -1{goto a
}
i= -55
goto c
E: *_i32(a,uint32(b))=int32(uint32(f)>>13)&1
goto a
C:if f&128!=0{goto T
}
v=0
U: *_i32(a,uint32(b))=v
goto a
D: *_i32(a,uint32(b))=int32(uint32(f)>>7)&1
goto a
B: *_i32(a,uint32(b))=0
goto a
A: *_i32(a,uint32(b))=int32(uint32(f)>>10)&1
goto a
Q:u= *_i32(a,uint32(d)+76)
*_i32(a,uint32(b))=u
if u!= -1{goto a
}
i= -55
goto c
z: *_i32(a,uint32(b))=int32(uint32(f)>>11)&1
goto a
O: *_i32(a,uint32(b))=int32(uint32(f)>>22)&1
goto a
P:Y=int32(*_u16(a,uint32(d)+104))
*_i32(a,uint32(b))=Y<<3+88
goto a
y: *_i32(a,uint32(b))=(d+20)&(f<<25>>31)
goto a
w:if f&16!=0{goto V
}
t=0
W: *_i32(a,uint32(b))=t
goto a
x:if f&16!=0{goto X
}
s=int32(uint32(f)>>8)&2
Y: *_i32(a,uint32(b))=s
goto a
R:W= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b))=W
goto a
M:r= *_i32(a,uint32(d)+84)
*_i32(a,uint32(b))=r
if r!= -1{goto a
}
i= -55
goto c
v:V=int32(*_u16(a,uint32(d)+104))
*_i32(a,uint32(b))=V
goto a
u:U=int32(*_u16(a,uint32(d)+96))
*_i32(a,uint32(b))=U
goto a
t:T=int32(*_u16(a,uint32(d)+106))
*_i32(a,uint32(b))=T
goto a
s:S= *_i32(a,uint32(d)+60)
*_i32(a,uint32(b))=S
goto a
r:R= *_i32(a,uint32(d)+64)
*_i32(a,uint32(b))=R
goto a
X:s=1
goto Y
V:X= *_i32(a,uint32(d)+88)
t=X
goto W
T:Z= *_i32(a,uint32(d)+92)
v=Z
goto U
i:if e==0{goto Z
}
ag= *_i32(a,uint32(e)+56)
if ag!=1346589253{goto aa
}
g= *_i32(a,uint32(e)+72)
if g&1==0{goto ab
}
switch int32(18){case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
case 4:goto ag
case 5:goto ah
case 6:goto ai
case 7:goto aj
case 8:goto ak
case 9:goto al
case 10:goto am
case 11:goto an
case 12:goto ao
case 13:goto ap
case 14:goto aq
case 15:goto ar
case 16:goto as
case 17:goto at
case 18:goto au
case 19:goto av
case 20:goto aw
case 21:goto ax
case 22:goto ay
case 23:goto az
case 24:goto aA
case 25:goto aB
case 26:goto aC
default:E= -34
}
aD:j=E
goto d
Z:j= -51
goto d
aa:j= -31
goto d
ab:j= -32
goto d
b:E=0
goto aD
ay:av= *_i32(a,uint32(e)+52)
*_i32(a,uint32(c))=av
goto b
aw:au=int32(*_u16(a,uint32(e)+98))
*_i32(a,uint32(c))=au
goto b
av: *_i32(a,uint32(c))=e+112
goto b
at:at=int32(*_u16(a,uint32(e)+110))
*_i32(a,uint32(c))=at
goto b
au:as=int32(*_u16(a,uint32(e)+108))
*_i32(a,uint32(c))=as
goto b
as:ar=int32(*_u16(a,uint32(e)+102))
*_i32(a,uint32(c))=ar
goto b
ar:aq=int32(*_u16(a,uint32(e)+100))
*_i32(a,uint32(c))=aq
goto b
aq:D= *_i32(a,uint32(e)+80)
*_i32(a,uint32(c))=D
if D!= -1{goto b
}
j= -55
goto d
ap: *_i32(a,uint32(c))=int32(uint32(g)>>13)&1
goto b
an:if g&128!=0{goto aE
}
C=0
aF: *_i32(a,uint32(c))=C
goto b
ao: *_i32(a,uint32(c))=int32(uint32(g)>>7)&1
goto b
am: *_i32(a,uint32(c))=0
goto b
al: *_i32(a,uint32(c))=int32(uint32(g)>>10)&1
goto b
aB:B= *_i32(a,uint32(e)+76)
*_i32(a,uint32(c))=B
if B!= -1{goto b
}
j= -55
goto d
ak: *_i32(a,uint32(c))=int32(uint32(g)>>11)&1
goto b
az: *_i32(a,uint32(c))=int32(uint32(g)>>22)&1
goto b
aA:ao=int32(*_u16(a,uint32(e)+104))
*_i32(a,uint32(c))=ao<<3+88
goto b
aj: *_i32(a,uint32(c))=(e+20)&(g<<25>>31)
goto b
ah:if g&16!=0{goto aG
}
A=0
aH: *_i32(a,uint32(c))=A
goto b
ai:if g&16!=0{goto aI
}
z=int32(uint32(g)>>8)&2
aJ: *_i32(a,uint32(c))=z
goto b
aC:am= *_i32(a,uint32(e)+68)
*_i32(a,uint32(c))=am
goto b
ax:y= *_i32(a,uint32(e)+84)
*_i32(a,uint32(c))=y
if y!= -1{goto b
}
j= -55
goto d
ag:al=int32(*_u16(a,uint32(e)+104))
*_i32(a,uint32(c))=al
goto b
af:ak=int32(*_u16(a,uint32(e)+96))
*_i32(a,uint32(c))=ak
goto b
ae:aj=int32(*_u16(a,uint32(e)+106))
*_i32(a,uint32(c))=aj
goto b
ad:ai= *_i32(a,uint32(e)+60)
*_i32(a,uint32(c))=ai
goto b
ac:ah= *_i32(a,uint32(e)+64)
*_i32(a,uint32(c))=ah
goto b
aI:z=1
goto aJ
aG:an= *_i32(a,uint32(e)+88)
A=an
goto aH
aE:ap= *_i32(a,uint32(e)+92)
C=ap
goto aF
j:if i<k{goto aK
}
F=j
aL: *_i32(a,uint32(h))=F
Fn10898(m,0,2,9097867,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto e
}
p=0
goto n
aK:F=i
goto aL
e:return 0
l:base.MemoryCopy(m,J,I,l)
goto m
}
func Fn1095(m*base.Module,l0 int32,l1 int32){b:=m.M
var g,a,h,i,j,k,l,n,o,p int32
var c,d,e,f,q int64
g=m.G0
a=g-96
m.G0=a
h= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+60))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+56))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+52))=a+80
*(*int32)(unsafe.Add(b,uint32(a)+48))=a+88
i=Fn11538(m,h,8794549,a+48)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{goto a
}
c= *(*int64)(unsafe.Add(b,uint32(a)+88))
if 4<=uint64(c){goto c
}
d= *(*int64)(unsafe.Add(b,uint32(a)+80))
if uint64(d-2147483647)<=18446744071562067969{goto d
}
e= *(*int64)(unsafe.Add(b,uint32(a)+72))
if uint64(e-2147483648)<=18446744069414584319{goto e
}
f= *(*int64)(unsafe.Add(b,uint32(a)+64))
if 2147483647<=f{goto f
}
p= *(*int32)(unsafe.Add(b,uint32(base.I32_wrap_i64(c)<<5)+uint32(_consts[6])))
q=m.T0[p].(func(*base.Module,int64,int64,int64)int64)(m,f,d,e)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l1)+8))=4
*(*int64)(unsafe.Add(b,uint32(l1)))=q
a:m.G0=a+96
return
b:return
c:Fn11511(m,1,9314091,0)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
d: *(*int32)(unsafe.Add(b,uint32(a)))=2147483646
Fn11511(m,2,9101694,a)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
e: *(*int64)(unsafe.Add(b,uint32(a)+16))=9223372034707292160
Fn11511(m,3,9101494,a+16)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
f: *(*int32)(unsafe.Add(b,uint32(a)+32))=2147483646
Fn11511(m,4,9099411,a+32)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
goto a
}
func Fn1166(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var d,b,e,i,q,f,r,c,s,t,g,u,v,h,w,x int32
var j,y,k,z,A,B,C,D,l,E,n,F,o int32
var p int64
d=m.G0
b=d+ -64
m.G0=b
e= *_i32(a,uint32(l0)+40)
if e==0{goto c
}
i=1
*_u8(a,uint32(l0)+456)=uint8(i)
q= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=q+i
f=4
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+24)=776
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l2)
*_i32(a,uint32(b)+16)=l0+504
r=int32(*_u8(a,uint32(e)+6))
if r&f==0{h=e
goto b
}
c=Fn11446(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+40)
base.MemoryCopy(m,c,t,int32(156))
g= *_i32(a,uint32(c)+8)
u=int32(*_u8(a,uint32(g)+4))
if u&64!=0{h=c
goto b
}
v= *_i32(a,uint32(g))
*_i32(a,uint32(g))=v+1
h=c
b:w= *_i32(a,uint32(l0)+52)
x= *_i32(a,uint32(l0)+48)
j=0
Fn12023(m,h,w,x,b,3,d+-48,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=0
*_u8(a,uint32(l0)+456)=uint8(k)
z=int32(*_u8(a,uint32(b)+8))
if z==k{goto d
}
Fn1136(m,l0,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(b)+8))
if B==4{goto e
}
Fn13878(m,9268026,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f:l=2
g:Fn13803(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=l
h:Fn13803(m,d+-48)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=n
i:m.G0=b- -64
return o
c:o=2
goto i
a:return 0
d:n=2
goto h
e:p= *_i64(a,uint32(b))
if uint64(p)<=2{goto j
}
Fn13880(m,9268026,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto f
j:l=base.I32_wrap_i64(p)
goto g
}
func Fn1474(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,s,t,u,e,h,v,w,x,y,z,A,d,B,C int32
var i,j,k,D,E,f,l,F,n,G,H,o,p,q,I,g int32
var r int32
c=m.G0
b=c+ -64
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-32))=c+ -17
*_i32(a,uint32(b)+28)=c+ -8
*_i32(a,uint32(b)+24)=c+ -16
*_i32(a,uint32(b)+20)=c+ -4
*_i32(a,uint32(b)+16)=c+ -12
t=Fn11538(m,s,9137321,c+-48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
e= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(e-16))
if h==0{goto d
}
y= *_i32(a,uint32(h))
z= *_i32(a,uint32(b)+48)
A= *_i32(a,uint32(b)+52)
d=Fn15437(m,y,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d!=0{goto e
}
f:i= *_i32(a,uint32(e-12))
if i!=0{goto g
}
h:k=10401464
i:D=int32(*_u8(a,uint32(k)+9))
Fn1428(m,8,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:v= *_i32(a,uint32(e)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9202913,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
j:f= *_i32(a,uint32(e-12))
l= *_i32(a,uint32(d)+40)
F=int32(*_u8(a,uint32(b)+47))
if F==1{goto k
}
if l!=2{goto c
}
G= *_i32(a,uint32(d)+32)
Fn15509(m,G,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
l: *_i32(a,uint32(d)+40)=o
c:if f==0{goto b
}
p= *_i32(a,uint32(f)+8)
q=2
I=int32(*_u8(a,uint32(f)+24))
if I==q{goto m
}
g=3
n:if uint32(g)<uint32(p){goto o
}
r=g
p: *_i32(a,uint32(f)+8)=r
goto b
e:C= *_i32(a,uint32(d)+4)
if C!=16{goto j
}
goto f
g:j= *_i32(a,uint32(i)+4)
if j!=0{k=j
goto i
}
goto h
k:n=2
if l!=n{o=n
goto l
}
goto c
m:g=q
goto n
o:r=p
goto p
}
func Fn1589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,n,j,d,c,u,k,l,o,p,v,q,w,x,y int32
var e,z,r,A,g,h,s,i,B,C,t int32
f= *_i32(a,uint32(l0)+8)
b=Fn37997(m,f)
a=m.M
n= *_i32(a,uint32(l0)+36)
if n==0{goto a
}
j= *_i32(a,uint32(n)+12)
if j==0{goto a
}
d=Fn37997(m,j)
a=m.M
c=Fn11465(m,1,b,(d+29)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
k=b+1
l=d+k
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=c+20
if d!=0{goto e
}
f:p=d+o
v=58
*_u8(a,uint32(p))=uint8(v)
if k==0{goto g
}
base.MemoryCopy(m,p+1,f,k)
g=c
h=l
c:if l1!=0{goto h
}
i:return g
a:if b==1{goto j
}
e=Fn11462(m,(b+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(e)+16)=b
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
r=e+20
if b!=0{goto k
}
l:A=0
*_u8(a,uint32(b+r))=uint8(A)
g=e
h=b
goto c
b:return 0
e:base.MemoryCopy(m,o,j,d)
goto f
g:g=c
h=l
goto c
j:q=int32(*_u8(a,uint32(f)))
if l1==0{y= *_i32(a,uint32(q<<2)+uint32(_consts[8]))
return y
}
w=int32(*_u8(a,uint32(q)+uint32(_consts[7])))
x= *_i32(a,uint32(w<<2)+uint32(_consts[8]))
return x
k:base.MemoryCopy(m,r,f,b)
goto l
h:s=g+20
if h!=0{goto m
}
d:goto i
m:i=s
n:B=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[7])))
*_u8(a,uint32(i))=uint8(C)
t=i+1
if uint32(t)<uint32(s+h){i=t
goto n
}
goto d
goto d
}
func Fn2289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,b,l,n,o,d,p,q,h,i,r,s,t,u,v int32
var w,f,x,j,y,z,A,B,g,C,D,E,e int32
c=0
if l0==c{goto e
}
k=m.G0
b=k-320
m.G0=b
base.MemoryFill(m,b+176,int32(0),int32(144))
l=Fn2276(m,l0,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{e=c
goto b
}
o= *_i32(a,uint32(l0)+224)
d=Fn11462(m,o+129)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{e=c
goto b
}
q=m.G0
h=192
i=q-h
m.G0=i
m.G0=i+h
*(*int32)(unsafe.Add(a,_consts[9]))=0
r=Fn11219(m,l1,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if 0<=r{goto c
}
t=int32(*_u8(a,uint32(l0)+41))
if t&2==0{goto c
}
*_i32(a,uint32(b)+16)=0
u= *(*int32)(unsafe.Add(a,_consts[9]))
Fn2270(m,l0,u,9561927,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=c
d:Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g==0{e=c
goto b
}
D=Fn2277(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=D
b:m.G0=b+320
return e
e:return 0
a:return 0
c:base.MemoryCopy(m,b+176,b+32,int32(144))
w= *_i32(a,uint32(l0)+224)
f=Fn11211(m,l1,d,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f<0{goto f
}
base.MemoryFill(m,f+d,int32(0),int32(129))
A=Fn2275(m,l0,l1,b+176,d,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=base.B2i32(A!= -1)
goto d
f:j=0
*_i32(a,uint32(b))=j
y= *(*int32)(unsafe.Add(a,_consts[9]))
Fn2270(m,l0,y,9562737,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=j
goto d
}
func Fn2698(m*base.Module,l0 int32){a:=m.M
var d,e,ak,al,B,o,p,f,q,C,am,an,D,b,E,F int32
var ao,ap,aq,ar,G,H,as,r,I,J,at,au,K,s,g,L int32
var c,N,t,av,O,aw,ax,ay,az,aA,aB,aC,P,Q,aD,u int32
var R,S,aE,h,aF,aG,aH,T,i,v,U,V,j,k,W,aI int32
var aJ,X,Y,Z,aa,aK,w,ab,ac,aL,ad,l,x,aM,ae,n int32
var y,af,aN,aO,z,ag,ah,aP,A,ai,aj int32
d=0
e= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+uint32(_consts[10]))
if ak!=0{if e<2{}else{al= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l0)+uint32(_consts[11]))
o=e
p=al
f=d
for{if 0<p{q=2
C=B+(f^-1)<<(uint(q)%32)
am= *_i32(a,uint32(C+o<<(uint(q)%32)))
an= *_i32(a,uint32(B+f<<(uint(q)%32)))
D=0
b=D
E=D
for{F=b+an
ao= *_i32(a,uint32(F))
ap= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(C+ap<<2))
ar= *_i32(a,uint32(aq+b))
*_i32(a,uint32(F))=ar
*_i32(a,uint32(b+am))=ao
G=E+1
H= *_i32(a,uint32(l0)+4)
if G<H{b=b+4
E=G
continue
}
break
break
}
as= *_i32(a,uint32(l0)+8)
r=as
I=H
}else{r=o
I=p
}
J=f+1
at=base.I32_div_s(r,int32(2))
if J<at{o=r
p=I
f=J
continue
}
break
break
}
}
}else{if e<2{}else{au= *_i32(a,uint32(l0)+4)
K=e
s=au
g=d
for{if 0<s{L=(g^ -1)<<2
c=0
for{N= *_i32(a,uint32(l0))
t=2
av= *_i32(a,uint32(N+g<<(uint(t)%32)))
O=av+c
aw=int32(*_u8(a,uint32(O)))
ax= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(N+ax<<(uint(t)%32)+L))
az=int32(*_u8(a,uint32(ay+c)))
*_u8(a,uint32(O))=uint8(az)
aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(l0)+8)
aC= *_i32(a,uint32(aA+aB<<(uint(t)%32)+L))
*_u8(a,uint32(aC+c))=uint8(aw)
P=c+1
Q= *_i32(a,uint32(l0)+4)
if P<Q{c=P
continue
}
break
break
}
aD= *_i32(a,uint32(l0)+8)
u=aD
R=Q
}else{u=K
R=s
}
S=g+1
aE=base.I32_div_s(u,int32(2))
if S<aE{K=u
s=R
g=S
continue
}
break
break
}
}
}
h= *_i32(a,uint32(l0)+8)
aF= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aF!=0{if h<=0{}else{aG= *_i32(a,uint32(l0)+4)
aH= *_i32(a,uint32(l0)+uint32(_consts[11]))
T=h
i=aG
v=d
for{if 2<=i{U=2
V= *_i32(a,uint32(aH+v<<(uint(U)%32)))
j=V
k=V+i<<(uint(U)%32)-4
W=0
for{aI= *_i32(a,uint32(j))
aJ= *_i32(a,uint32(k))
*_i32(a,uint32(j))=aJ
*_i32(a,uint32(k))=aI
X=4
Y=1
Z=W+Y
aa= *_i32(a,uint32(l0)+4)
if Z<aa>>(uint(Y)%32){j=j+X
k=k-X
W=Z
continue
}
break
break
}
aK= *_i32(a,uint32(l0)+8)
w=aK
ab=aa
}else{w=T
ab=i
}
ac=v+1
if ac<w{T=w
i=ab
v=ac
continue
}
break
break
}
}
}else{if h<=0{}else{aL= *_i32(a,uint32(l0)+4)
ad=h
l=aL
x=d
for{if 2<=l{aM= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(aM+x<<2))
n=ae+l-1
y=0
for{af=y+ae
aN=int32(*_u8(a,uint32(af)))
aO=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(af))=uint8(aO)
*_u8(a,uint32(n))=uint8(aN)
z=1
ag=y+z
ah= *_i32(a,uint32(l0)+4)
if ag<ah>>(uint(z)%32){n=n-z
y=ag
continue
}
break
break
}
aP= *_i32(a,uint32(l0)+8)
A=aP
ai=ah
}else{A=ad
ai=l
}
aj=x+1
if aj<A{ad=A
l=ai
x=aj
continue
}
break
break
}
}
}
return
}
func Fn3006(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,F,e,G,H,n,o,I,p,f,J,K,q,r,L int32
var g,N,s,t,u,v,w,O,c,x,y,P,Q,h,i,R int32
var z,A,j,k,l,B,C,D,E,S int32
b=0
d= *_i32(a,uint32(l0)+28)
if uint32(d-5)<=4294967292{goto g
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto h
}
n=1
o=Fn11520(m,e,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o==0{z=e
A=n
goto c
}
p=o
i:f=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==6{goto j
}
q=2
r=Fn11520(m,f,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r==0{z=f
A=q
goto c
}
g=r
k:N= *_i32(a,uint32(g)+16)
if d==2{goto l
}
s=int32(*_u8(a,uint32(l0)+88))
if s==3{c=1
goto d
}
t=2
if s!=t{goto m
}
c=0
d:x=4
if d!=x{h=c
i=b
goto e
}
y=l0+96
P=int32(*_u8(a,uint32(l0)+104))
if P!=7{goto n
}
Q= *_i32(a,uint32(y))
h=c
i=Q
e:Fn3005(m,l1,p,g+20,N,h,1,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
f:Fn11503(m,E,D,0,C,B)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
g:Fn11502(m,2,4)
a=m.M
F=m.ExcPending
if F==0{B=b
C=b
D=b
E=1
goto f
}
a:return
b:B=j
C=k
D=l
E=9
goto f
c:j=z
k=4
l=A
goto b
h:H= *_i32(a,uint32(e))
p=H
goto i
j:K= *_i32(a,uint32(f))
g=K
goto k
l:h=b
i=b
goto e
m:u=3
v=l0+80
w=Fn11523(m,v,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if w==2{j=v
k=t
l=u
goto b
}
c=base.B2i32(w!=0)
goto d
n:j=y
k=6
l=x
goto b
}
func Fn3216(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,f,r,s,t,u,g,v,w,x,c,h,y int32
var d,i,z,j,A,B,C,D,E,F,e,k,G,H,I,J int32
var K,l,n,L,N int32
_,_=E,L
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-80
m.G0=b
f=0
*_i32(a,uint32(b)+76)=f
Fn3096(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+76
if t==8{goto d
}
g=0
e:v=Fn11539(m,s,g,9242667,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(x))
h=c-32
Fn3096(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d= *_i32(a,uint32(c-24))
if d==0{goto f
}
*_i32(a,uint32(b)+12)=26254004
j=2
*_u16(a,uint32(b)+16)=uint16(j)
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+88)
C=m.T0[B].(func(*base.Module,int32)int32)(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn35527(m,b+12,C+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=c-28
k=Fn3116(m,b+12,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[13]))=H
I= *_i32(a,uint32(e))
if 0<I{goto g
}
*_i32(a,uint32(l1))=k
K=int32(*_u8(a,uint32(k)+4))
if K&64!=0{goto h
}
l=262
i:n=l
j: *_i32(a,uint32(l1)+8)=n
L=Fn35521(m,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l0+16
goto e
f:i=0
Fn13876(m,i,8656298,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:Fn3104(m,h,9370682)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=j
goto j
h:l=6
goto i
}
func Fn3326(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,q,b,f,g,r,s,t,u,h,v,w,x,i,y,z int32
var c,j,A,k,l,B,n,o,C,d,D,E,p,F,G,H int32
var I,J int32
var K int64
e=0
q=m.G0
b=q-32
m.G0=b
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=e
Fn3096(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1)+28)
t=int32(*_u8(a,uint32(l1)+24))
u= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if t==8{goto c
}
h=0
d:v=Fn11539(m,s,h,8805101,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
K= *_i64(a,uint32(b)+24)
if 24<=uint64(K){goto e
}
z= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(z))
j=c-16
Fn3096(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k= *_i32(a,uint32(c-8))
if k==0{goto f
}
n=1
o=k+f>>(uint(n)%32)
C= *_i32(a,uint32(b)+24)
d=c-12
if f&n!=0{goto g
}
p=g
h:F=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,o,C,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[13]))=H
I= *_i32(a,uint32(d))
if 0<I{goto i
}
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(F)
b:m.G0=b+32
return
a:return
c:h=l1+16
goto d
e:x=int32(*_u8(a,uint32(l1)+24))
if x==8{goto j
}
i=2
k:Fn11511(m,i,9015892,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:i=1
goto k
f:l=0
Fn13876(m,l,8684739,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:D= *_i32(a,uint32(o))
E= *_i32(a,uint32(D+g))
p=E
goto h
i:Fn3104(m,j,9059163)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
}
func Fn3586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,h,c,p,i,f,q,r,s,t,u,j,v,k,w int32
var x,l,y,g,n,o,z,A,d int32
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+56)=1
h=4
*_i32(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(l2)
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=base.I64_extend_i32_s(l1)
c=Fn11462(m,(l4+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=l4
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if l4!=0{goto c
}
d:f=0
*_u8(a,uint32(l4+i))=uint8(f)
*_i32(a,uint32(l0)+36)=3
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(l0)+24)=e+ -16
*_i32(a,uint32(l0)+28)=b
q=Fn12021(m,l0,l0+48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto e
}
Fn13803(m,e+-16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+41))
if x==0{goto f
}
l= *_i32(a,uint32(b)+32)
y= *_i32(a,uint32(l))
g=1
n=y-g
*_i32(a,uint32(l))=n
if n!=0{d=g
goto b
}
o=g
g:z= *_i32(a,uint32(b)+32)
Fn11415(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=o
b:m.G0=b- -64
return d
a:return 0
c:base.MemoryCopy(m,i,l3,l4)
goto d
e: *(*int32)(unsafe.Add(a,_consts[13]))=5
Fn3097(m,0,9061831)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13803(m,e+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+41))
if u==0{d=f
goto b
}
j= *_i32(a,uint32(b)+32)
v= *_i32(a,uint32(j))
k=v-1
*_i32(a,uint32(j))=k
if k==0{o=f
goto g
}
d=f
goto b
f:d=1
goto b
}
func Fn3655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int64)int32{a:=m.M
var p,H,c,b,I,J,g,i,K,f,j,q,r,d,s,L int32
var h,N,O,P,t,u,v,w,x,k,Q,y,z,e,R,S int32
var T,U,A,V,B,W,C int32
var X,Y,Z,aa,ab,l,D,n,E,F,G,o,ac,ad,ae,af int64
_=T
p=0
H=m.G0
c=H-160
m.G0=c
b=c+32
base.MemoryFill(m,b,p,int32(128))
*_i32(a,uint32(b)+64)=base.I32_wrap_i64(l3)
*_i32(a,uint32(b))=l1
*_i64(a,uint32(b)+32)=1
*_i32(a,uint32(b)+60)=p
*_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+8)=l1+l2
*_i32(a,uint32(b)+88)=base.I32_wrap_i64(l4)
*_i32(a,uint32(b)+84)=1
*_i32(a,uint32(b)+80)=l0
X= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(b)+92)=X
Y= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(b)+100)=Y
Z= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(b)+108)=Z
aa= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(b)+116)=aa
I=Fn3639(m,c+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto d
}
C=0
e:m.G0=c+160
return C
a:return 0
d:g=c+32
i=c+8
K= *_i32(a,uint32(g)+68)
*_i32(a,uint32(i))=K
ab= *_i64(a,uint32(g)+32)
*_i64(a,uint32(i)+8)=ab
l=1
f= *_i32(a,uint32(g)+28)
j= *_i32(a,uint32(g)+4)
if uint32(j)<=uint32(f){o=l
goto c
}
q=j-f
r=q&3
if uint32(f-j)<=4294967292{goto f
}
w=f
E=l
g:x=r
k=w
F=E
h:Q=int32(*_i8(a,uint32(k)))
G=F+base.I64_extend_i32_u(base.B2i32(-65<Q))
y=1
z=x-y
if z!=0{x=z
k=k+y
F=G
goto h
}
o=G
c: *_i64(a,uint32(i)+16)=o
if l3&4194304==0{goto i
}
e=Fn3656(m,c+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[19]))
af=int64(*_u32(a,uint32(c)+8))
T=Fn11970(m,S,e+20,af)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
A= *_i32(a,uint32(e)+4)
if A&64!=0{goto b
}
V= *_i32(a,uint32(e))
B=V-1
*_i32(a,uint32(e))=B
if B!=0{goto b
}
if A&128!=0{goto j
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b: *_i32(a,uint32(l0)+8)=1
C= -1
goto e
f:d=f
D=l
s=q& -4
k:L=int32(*_i8(a,uint32(d+3)))
h= -65
N=int32(*_i8(a,uint32(d+2)))
O=int32(*_i8(a,uint32(d+1)))
P=int32(*_i8(a,uint32(d)))
n=base.I64_extend_i32_u(base.B2i32(h<L))+(base.I64_extend_i32_u(base.B2i32(h<N))+(base.I64_extend_i32_u(base.B2i32(h<O))+(D+base.I64_extend_i32_u(base.B2i32(h<P)))))
t=4
u=d+t
v=s-t
if v!=0{d=u
D=n
s=v
goto k
}
if r==0{o=n
goto c
}
w=u
E=n
goto g
i:ac= *_i64(a,uint32(c)+24)
*(*int64)(unsafe.Add(a,_consts[20]))=ac
ad= *_i64(a,uint32(c)+16)
*(*int64)(unsafe.Add(a,_consts[21]))=ad
ae= *_i64(a,uint32(c)+8)
*(*int64)(unsafe.Add(a,_consts[22]))=ae
goto b
j:Fn38023(m,e)
a=m.M
goto b
}
func Fn3917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,p,q,r,c,s,k,d,t,f,u,g,v,w,e int32
var x,h,y,z,A,B,i,C,D,E,F,G,j,l,H,n int32
var I,J,K,L,N,O int32
_,_=J,N
o= *_i32(a,uint32(l0)+84)
b=Fn3780(m,o,76)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto c
}
q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=q
*_i32(a,uint32(b)+44)=2
r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=r
c= *_i32(a,uint32(l1)+56)
s= *_i32(a,uint32(l1)+16)
if l0==s{h=c
goto d
}
if c!=37{goto f
}
k=0
g:if 36<uint32(c){goto h
}
d=c*40+21376448
i:if d==0{goto b
}
t= *_i32(a,uint32(d)+28)
if uint32(t)<37{h=c
goto d
}
f= *_i32(a,uint32(d)+20)
if 17<=uint32(f){goto j
}
g=d
k:if f==0{goto b
}
if g==0{goto b
}
v= *_i32(a,uint32(l0)+96)
w= *(*int32)(unsafe.Add(a,_consts[23]))
e=Fn3771(m,v,w,g,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(e)+28)=e
h=e
d: *_i32(a,uint32(b)+56)=h
y=Fn3940(m,b,l1,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
A= *_i32(a,uint32(l1)+60)
if A==0{goto l
}
B= *_i32(a,uint32(l0)+84)
i=Fn3780(m,B,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+60)=i
if i==0{goto b
}
D= *_i32(a,uint32(l1)+60)
E= *_i32(a,uint32(l0)+88)
F=Fn3795(m,i,D,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto b
}
return b
c:return 0
a:return 0
b:j= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(b)+16)
Fn3941(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j==0{goto c
}
n= *_i32(a,uint32(j))
if n!=0{goto m
}
e:L= *_i32(a,uint32(l)+84)
N=Fn3782(m,L,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
f:k=c
goto g
h:d=k
goto i
j:u= *_i32(a,uint32(d))
g=u
goto k
l:return b
m:I= *_i32(a,uint32(l)+88)
J=Fn3782(m,I,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
goto e
}
func Fn4210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,j,d,e,k,b,r,f,s,l,n,g,h,o,c,t int32
var i,u,p,v int32
q=int32(*_u8(a,uint32(l1)))
switch q-45{case 0:goto b
default:case 15:goto c
case 17:goto d
}
*_i32(a,uint32(l0))=3138
return l1
e: *_i32(a,uint32(l0)+124)=2
return l2
f: *_i32(a,uint32(l0)+124)=2
return l2
d: *_i32(a,uint32(l0))=3130
return l1
c:n= *_i32(a,uint32(l0)+72)
g= *_i32(a,uint32(l0)+68)
if uint32(n)<uint32(g+1){goto g
}
i=g
h:u=60
*_u8(a,uint32(i))=uint8(u)
p=1
*_i32(a,uint32(l0)+68)=i+p
*_i32(a,uint32(l0))=3137
v= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(v)+4)=l1
return l1+p
b:j= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(l0)+68)
if uint32(j)<uint32(d+1){goto i
}
f=d
j:s=45
*_u8(a,uint32(f))=uint8(s)
l=1
*_i32(a,uint32(l0)+68)=f+l
return l1+l
i:e= *_i32(a,uint32(l0)+64)
k=j-e+4097
b=Fn4328(m,e,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto f
}
*_i32(a,uint32(l0)+72)=b+k
f=b+(d-e)
goto j
a:return 0
g:h= *_i32(a,uint32(l0)+64)
o=n-h+4097
c=Fn4328(m,h,o)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+o
i=c+(g-h)
goto h
}
func Fn4553(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,e,f,c,g,h,i,p,j,q,d,k,l,n int32
if uint32(l0-10153)<=184{goto a
}
if uint32(l0-10529)<=171{goto b
}
if uint32(l0-10905)<=156{goto c
}
n=0
d:return n
a:if base.B2i32(l0!=10263)&base.B2i32(9<uint32(l0-10275))==0{goto e
}
*_i32(a,uint32(l1))=0
b=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[24])))
if 57344<uint32(b){goto f
}
e=b
g:if 61440<uint32(b){goto h
}
f=e
i:return f
e:o=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[24])))
*_i32(a,uint32(l1))=o
return 8419
f:e=b|983040
goto g
h:f=b|65536
goto i
b: *_i32(a,uint32(l1))=0
c=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[25])))
if 57344<uint32(c){goto j
}
g=c
k:if 61440<uint32(c){goto l
}
h=g
m:return h
j:g=c|983040
goto k
l:h=c|65536
goto m
c:if uint32(l0-11010)<=9{goto n
}
*_i32(a,uint32(l1))=0
d=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[28])))
if 57344<uint32(d){goto o
}
k=d
p:if 61440<uint32(d){goto q
}
l=k
r:n=l
goto d
n:i=l0<<1
p=int32(*_i8(a,uint32(i)+uint32(_consts[26])))
j=127397
*_i32(a,uint32(l1))=p+j
q=int32(*_i8(a,uint32(i)+uint32(_consts[27])))
return q+j
o:k=d|983040
goto p
q:l=d|65536
goto r
}
func Fn4752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,e,j,k,l,n,o,p,q,r,g,s,t,u int32
var v,w,x,h,i,y,z,A,B,C,D,E,F,G,H,I int32
var J,b,K int32
c= *_i32(a,uint32(l1)+48)
d= *_i32(a,uint32(l1)+44)
if d!=1{goto c
}
if c==63{goto c
}
*_i32(a,uint32(l1)+48)=63
d:H= *_i32(a,uint32(l1)+8)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
b=I
a: *_i32(a,uint32(l1)+48)=c
*_i32(a,uint32(l1)+44)=d
K= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l1)+52)=K+1
return b
c: *_i32(a,uint32(l1)+44)=0
switch d-1{case 0:goto d
case 1:case 2:goto e
default:b=0
goto a
}
h= *_i32(a,uint32(l1)+8)
if l0!= -1{goto f
}
F=m.T0[h].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=F
goto a
e:f= *_i32(a,uint32(l1)+8)
if l0!= -1{goto g
}
w=m.T0[f].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=w
goto a
g:e= -1
j=m.T0[f].(func(*base.Module,int32,int32)int32)(m,38,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j<0{b=e
goto a
}
l= *_i32(a,uint32(l1)+8)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,35,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n<0{b=e
goto a
}
p= *_i32(a,uint32(l1)+8)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,120,l1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{b=e
goto a
}
g=Fn4753(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if g<0{b=g
goto a
}
t= *_i32(a,uint32(l1)+8)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,59,l1)
a=m.M
v=m.ExcPending
if v==0{b=u>>31
goto a
}
b:return 0
f:i= -1
y=m.T0[h].(func(*base.Module,int32,int32)int32)(m,85,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y<0{b=i
goto a
}
A= *_i32(a,uint32(l1)+8)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,43,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B<0{b=i
goto a
}
D=Fn4753(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
b=D
goto a
}
func Fn4957(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,g,s,t,u,h,d,v,c,w int32
var x,y,i,z,e,A,B,C,D,E,F,G,H,j,I,J int32
var K int32
var f,k int64
_=G
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+44
if q==8{goto e
}
g=0
f:s=Fn11539(m,p,g,9242667,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+44)
h= *_i32(a,uint32(u))
d= *_i32(a,uint32(h-8))
if d==0{goto g
}
v= *_i32(a,uint32(d)+8)
if uint32(v)<2{goto h
}
c= *_i32(a,uint32(d))
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
y= *_i32(a,uint32(c)+60)
i=m.T0[y].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i==0{goto b
}
e=0
f=0
i:A= *_i32(a,uint32(c)+84)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,c,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn11549(m,b+24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn4956(m,b+24,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1))
G=Fn13303(m,F,f,b+24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=f+1
if base.I64_extend_i32_u(i)!=k{e=e+1
f=k
goto i
}
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
c:I= *_i32(a,uint32(h)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b))=J
Fn13876(m,0,j,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:j=9048228
goto c
h:j=9022407
goto c
}
func Fn4991(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,k,l,n,g,o,p,q,e,f,r,s,t,u,v int32
var w,x,y,h,z,A,B,i,C,D,j int32
var d int64
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[30]))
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
e= *_i32(a,uint32(q))
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
u= *_i32(a,uint32(f)+8)
if uint32(u)<=1{goto f
}
y= *_i32(a,uint32(f))
h= *_i32(a,uint32(y))
z= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(z)+88)
d=m.T0[A].(func(*base.Module,int32)int64)(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d== -1{goto g
}
if uint64(d)<=9223372036854775806{goto h
}
*_i64(a,uint32(b)+32)=d
i=Fn13852(m,0,8442292,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=i
D= *_i32(a,uint32(i)+4)
if D&64!=0{goto i
}
j=262
j: *_i32(a,uint32(l1)+8)=j
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:r= *_i32(a,uint32(e)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *_i32(a,uint32(e)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
goto b
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
goto b
i:j=6
goto j
}
func Fn5003(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,c,b,n,o,p,f,q,r,s,d,e,t,u,v int32
var w,x,y,z,A,g,B,C,D,h,E,F,G,H,i,I int32
var j int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+52)=p
*_i32(a,uint32(b)+48)=c+ -4
if o==8{goto d
}
f=0
e:q=Fn11539(m,n,f,9242667,c+-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(s))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
w= *_i32(a,uint32(e)+8)
if uint32(w)<=1{goto g
}
A= *_i32(a,uint32(e))
g= *_i32(a,uint32(A))
if g==0{goto h
}
h= *_i32(a,uint32(g))
E= *_i32(a,uint32(h)+864)
F= *_i32(a,uint32(E)+96)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,h,c+-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto i
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:t= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9048228,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:x= *_i32(a,uint32(d)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+16)=y
Fn13876(m,0,9022407,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h:B= *_i32(a,uint32(d)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+32)=C
Fn13876(m,0,9022407,c+-32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:i= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1))=i
I= *_i32(a,uint32(i)+4)
if I&64!=0{goto j
}
j=262
k: *_i32(a,uint32(l1)+8)=j
goto b
j:j=6
goto k
}
func Fn5008(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,o,p,q,g,r,s,t,e,f,u,v,w int32
var x,y,z,A,B,h,C,D,i,E,c,d,F,j,G int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=b+44
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,9242667,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+44)
e= *_i32(a,uint32(t))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
x= *_i32(a,uint32(f)+8)
if x==0{goto g
}
B= *_i32(a,uint32(f))
h= *_i32(a,uint32(B))
C= *_i32(a,uint32(h)+4)
D= *_i32(a,uint32(C)+112)
i=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
G=0
*_u8(a,uint32(c+j))=uint8(G)
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:u= *_i32(a,uint32(e)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(e)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:base.MemoryCopy(m,j,i,c)
goto i
}
func Fn5013(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,o,p,q,g,r,s,t,e,f,u,v,w int32
var x,y,z,A,B,h,C,D,i,E,c,d,F,j,G int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=b+44
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,9242667,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+44)
e= *_i32(a,uint32(t))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
B= *_i32(a,uint32(f))
h= *_i32(a,uint32(B))
C= *_i32(a,uint32(h)+4)
D= *_i32(a,uint32(C)+116)
i=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
G=0
*_u8(a,uint32(c+j))=uint8(G)
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:u= *_i32(a,uint32(e)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(e)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:base.MemoryCopy(m,j,i,c)
goto i
}
func Fn5065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,c,f,h,i,u,v,w,x,j,k,y,l,n int32
var z,A,B,o,C,D,g,E,d,e,F,p,q,b int32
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
e:i= -1
if l2!=0{b=i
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
b=i
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
l= *_i32(a,uint32(h))
if l==0{goto h
}
o= *_i32(a,uint32(l))
C= *_i32(a,uint32(o)+864)
D= *_i32(a,uint32(C)+108)
g=m.T0[D].(func(*base.Module,int32)int32)(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if g!=0{goto i
}
*_i32(a,uint32(l1)+8)=1
b=0
goto a
d:h= *_i32(a,uint32(f))
if h!=0{goto f
}
goto e
b:return 0
g:j= -1
if l2!=0{b=j
goto a
}
k=0
Fn13876(m,k,8505515,k)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=j
goto a
h:n= -1
if l2!=0{b=n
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
b=n
goto a
i:d=Fn37997(m,g)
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
if d!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
q=0
*_u8(a,uint32(d+p))=uint8(q)
b=q
goto a
j:base.MemoryCopy(m,p,g,d)
goto k
}
func Fn5356(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,r,c,s,g,t,u,b,e,v,h,w,x,y,z,A int32
var i,d,B,j,C,D,E,F,G,H,I,J,k,K,L,l int32
var n,o,p,q,N int32
var O,P int64
f=0
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+28)
if s!=2{goto e
}
u= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(u-8))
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
if w==0{n=e
o=9
p=h
goto b
}
g:y=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(b)+36)=uint16(y)
z= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+32)=z
A= *_i32(a,uint32(b)+88)
if A!=0{goto h
}
i:F= *_i32(a,uint32(b)+60)
if F==0{goto j
}
k=2
P= *_i64(a,uint32(c)+8)
K=Fn5345(m,b,P,l0- -64,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto k
}
l=k
l: *_i32(a,uint32(l1)+8)=l
c:m.G0=c+16
return
b:q=0
Fn11503(m,o,p,q,q,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
e:g=2
Fn11502(m,g,g)
a=m.M
t=m.ExcPending
if t==0{n=f
o=1
p=f
goto b
}
a:return
f:O= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=O
goto g
h:i=0
*_i32(a,uint32(b)+88)=i
d= *_i32(a,uint32(b)+92)
B= *_i32(a,uint32(d))
j=B-1
*_i32(a,uint32(d))=j
if j==i{goto m
}
D= *_i32(a,uint32(d)+4)
if D&-1008!=0{goto d
}
Fn13207(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d: *_i32(a,uint32(b)+92)=0
goto i
m:Fn13596(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
j:G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(G)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(c))=I+20
Fn13876(m,0,9022203,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
k:l=3
goto l
}
func Fn5360(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,f,p,q,h,g,r,s,t,u,i,j,b,c,v,k int32
var w,x,l,d,e,y,n,z int32
o=m.G0
f=o-16
m.G0=f
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
h= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(h-8))
r= *_i32(a,uint32(g)+60)
if r==0{goto d
}
i= *_i32(a,uint32(g)+88)
if i!=0{goto e
}
x=int32(*_u8(a,uint32(g)+32))
if x==0{goto f
}
l=g+32
d=Fn37997(m,l)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
z=0
*_u8(a,uint32(d+n))=uint8(z)
a:m.G0=f+16
return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return
d:s= *_i32(a,uint32(h)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(f))=t+20
Fn13876(m,0,9022203,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
e:j=i+8
b=Fn37997(m,j)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
w=0
*_u8(a,uint32(b+k))=uint8(w)
goto a
i:base.MemoryCopy(m,k,j,b)
goto j
f: *_i32(a,uint32(l1)+8)=1
goto a
g:base.MemoryCopy(m,n,l,d)
goto h
}
func Fn5476(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,n,o,f,b,p,q,r,s,t,u,v,g,d,w int32
var h,x,y,z,A,B,i,C,j,D,E,k,e,F,G,H int32
l=m.G0
c=l-32
m.G0=c
n= *_i32(a,uint32(l0)+28)
if n!=0{goto e
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-8))
p= *_i32(a,uint32(b)+60)
if p==0{goto f
}
t=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(b)+36)=uint16(t)
u= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+32)=u
v= *_i32(a,uint32(b)+88)
if v!=0{goto g
}
h:A= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(A))
i=Fn36693(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=0{goto i
}
e=0
Fn5482(m,b,e,7,e,e,9124182,1144)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn37990(m,b+32,9432357)
a=m.M
if G!=0{goto j
}
c: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+32
return
e:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
f:q= *_i32(a,uint32(f)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(c))=r+20
Fn13876(m,0,9022203,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:g=0
*_i32(a,uint32(b)+88)=g
d= *_i32(a,uint32(b)+92)
w= *_i32(a,uint32(d))
h=w-1
*_i32(a,uint32(d))=h
if h==g{goto k
}
y= *_i32(a,uint32(d)+4)
if y&-1008!=0{goto d
}
Fn13207(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d: *_i32(a,uint32(b)+92)=0
goto h
k:Fn13596(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
i: *_i64(a,uint32(c)+16)=base.I64_extend_i32_u(i)
j=Fn13852(m,0,8442292,c+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1))=j
E= *_i32(a,uint32(j)+4)
if E&64!=0{goto l
}
k=262
m: *_i32(a,uint32(l1)+8)=k
goto b
l:k=6
goto m
j:Fn5343(m,b,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
goto c
}
func Fn6472(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,c,d,s,g,h,t,u int32
var v,e,f,w,i,x int32
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,8635180,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto c
}
o= *_i32(a,uint32(l2)+136)
if o!=0{goto d
}
v= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(b)+8)
f=Fn11462(m,(e+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
i=f+20
if e!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
x=0
*_u8(a,uint32(e+i))=uint8(x)
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:p=Fn6516(m,l2,b+12,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(b)+8)
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
h=0
*_u8(a,uint32(c+g))=uint8(h)
if p==h{goto b
}
t= *_i32(a,uint32(b)+12)
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:base.MemoryCopy(m,g,r,c)
goto h
e:base.MemoryCopy(m,i,v,e)
goto f
}
func Fn6594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,n,o,p,q,r,s,t,u,f,v,w,c,g,h int32
var x,d,y,z,A,B,C,i,j,k,D,E,F,G,e int32
var H int64
_=F
l=m.G0
b=l-48
m.G0=b
n=Fn6499(m,l2,b+44)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<=n{goto c
}
d:Fn13313(m,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11459(m,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u16(a,uint32(l2)+148))
if t==0{goto e
}
Fn11567(m,l3,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e= -1
b:m.G0=b+48
return e
f:f= *_i32(a,uint32(l4)+20)
if f!=0{goto g
}
h: *_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=l4
D=int32(*_u16(a,uint32(l2)+148))
if D==0{goto i
}
E= *_i32(a,uint32(l3))
F=Fn13302(m,E,b+24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j:e=0
goto b
a:return 0
c:p= *_i32(a,uint32(l4)+24)
q= *_i32(a,uint32(b)+44)
if p==q{goto f
}
goto d
e: *_i32(a,uint32(l1)+8)=2
e= -1
goto b
g:v= *_i32(a,uint32(l4)+8)
w= *_i32(a,uint32(l4)+16)
c=w
g=f
k:h=c+8
x=int32(*_u8(a,uint32(h)))
if x!=0{goto l
}
m:k=g-1
if k!=0{c=c+(32-v<<2&16)
g=k
goto k
}
goto h
l:d=Fn6501(m,l2,b+40)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d!=0{goto n
}
i=2
*_i32(a,uint32(b)+16)=i
j=i
o:H= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=H
*_i32(a,uint32(h))=j
goto m
n:z= *_i32(a,uint32(b)+40)
Fn6502(m,l2,d,z,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11415(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+16)
j=C
goto o
i: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l4
goto j
}
func Fn6955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,c,f,h,g,b,q,r,s,t,u,v,i,w int32
var x,j,y,k,z,A,B,C,l,e int32
var d int64
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
c=p-1040
m.G0=c
if l1!=0{goto e
}
f:e=0
c:m.G0=c+1040
return e
d:base.Wasm_trap_unreachable()
for{}
e:f= -1
h=l1
g=l2
g:b=Fn11470(m,1,40)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(g))=b
r=Fn6494(m,l0,b,c+1024)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<0{e=f
goto c
}
d= *_i64(a,uint32(c)+1024)
*_i64(a,uint32(b)+8)=d
t= *_i32(a,uint32(b))
switch t-36{case 0:goto h
default:e=f
goto c
case 6:goto i
case 7,9:goto j
case 22:goto k
}
l:goto f
a:return 0
b:l=h-1
if l!=0{h=l
g=g+4
goto g
}
goto l
k: *_u32(a,uint32(b)+4)=uint32(d)
goto b
i: *_i64(a,uint32(b)+24)=d
if d<=0{goto b
}
k=Fn11470(m,base.I32_wrap_i64(d),4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+32)=k
A= *_i32(a,uint32(b)+24)
B=Fn6955(m,l0,A,k,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto b
}
e=f
goto c
h:if d<0{goto b
}
j=Fn6495(m,l0,base.I32_wrap_i64(d))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+16)=j
if j!=0{goto b
}
e=f
goto c
j:u=Fn6487(m,l0,c,1024,c+1036)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{e=f
goto c
}
i= *_i32(a,uint32(c)+1036)
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(i)
if l3==0{goto b
}
w=Fn11472(m,c,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=w
goto b
}
func Fn7010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,k,l,d,f,n,o,p,q,r,s,g,t,h,u int32
var v,w,x,y,z,A,c,B,e,C,i,D,E,F,G,H int32
var I int64
_=G
j=m.G0
b=j-16
m.G0=b
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(l2)+uint32(_consts[34]))
f= *_i32(a,uint32(l2))
n= *_i32(a,uint32(f)+112)
*_i32(a,uint32(d)+112)=n
o= *_i32(a,uint32(f)+120)
*_i32(a,uint32(d)+120)=o
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=k
p= *_i32(a,uint32(l2)+uint32(_consts[35]))
q=Fn6565(m,d,p,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto d
}
z= *_i32(a,uint32(l2))
A=int32(*_u16(a,uint32(z)+148))
if A!=1{goto e
}
F= *_i32(a,uint32(l2)+uint32(_consts[36]))
G=Fn13301(m,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
a:return
d:s=int32(*_u8(a,uint32(b)+9))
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
if v!=0{goto a
}
c:w= *_i32(a,uint32(l2))
x=int32(*_u16(a,uint32(w)+148))
if x!=1{goto f
}
Fn11567(m,l2+81960,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
e:c= *_i32(a,uint32(b))
B=int32(*_u8(a,uint32(b)+8))
if B!=10{goto g
}
e= *_i32(a,uint32(c)+8)
C= *_i32(a,uint32(c)+12)
i= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=C
*_i32(a,uint32(l1))=e
if i&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
g:I= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=I
*_i32(a,uint32(l1))=c
goto b
h:D= *_i32(a,uint32(e))
*_i32(a,uint32(e))=D+1
goto i
}
func Fn7013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,c,r,d,s,e,t int32
var u,v,w,x,y,f,z,g,A,B,C,D,E int32
var F,G,H int64
_=w
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+8)=2
i= *_i32(a,uint32(l2)+uint32(_consts[37]))
if i!=42{goto b
}
F= *_i64(a,uint32(l2)+uint32(_consts[35]))
if F<0{goto b
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=j
l= *_i32(a,uint32(l2)+uint32(_consts[34]))
G= *_i64(a,uint32(l2)+uint32(_consts[35]))
n=Fn6574(m,l,b,G)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
y=int32(*_u8(a,uint32(b)+9))
if y==0{goto b
}
f= *_i32(a,uint32(b))
z= *_i32(a,uint32(f))
g=z-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
A= *_i32(a,uint32(b))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C= *_i32(a,uint32(l2))
D=int32(*_u16(a,uint32(C)+148))
if D!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:m.G0=b+16
return
a:return
d:p= *_i32(a,uint32(l2))
q=int32(*_u16(a,uint32(p)+148))
if q!=1{goto f
}
v= *_i32(a,uint32(l2)+uint32(_consts[36]))
w=Fn13301(m,v,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
f:c= *_i32(a,uint32(b))
r=int32(*_u8(a,uint32(b)+8))
if r!=10{goto g
}
d= *_i32(a,uint32(c)+8)
s= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=s
*_i32(a,uint32(l1))=d
if e&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
g:H= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=H
*_i32(a,uint32(l1))=c
goto c
h:t= *_i32(a,uint32(d))
*_i32(a,uint32(d))=t+1
goto i
e: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn7405(m*base.Module){a:=m.M
var e,l,b,f,n,o,c,p,g,q,h,r,s,t,u,i int32
var v,w,x,d,y,z,j,A,k,B,C int32
var D,E,F,G int64
_=B
e=0
l=m.G0
b=l-1264
m.G0=b
base.MemoryFill(m,b+560,e,int32(144))
f= *(*int32)(unsafe.Add(a,_consts[38]))
if f==e{goto b
}
n=Fn14104(m,f,b+560)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
D= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+39)=D
E= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+32)=E
c=b+704
F= *_i64(a,uint32(b+648))
p=Fn37813(m,F,c)
a=m.M
if p<0{goto c
}
*_i32(a,uint32(c)+40)=26783640
*_i64(a,uint32(c)+32)=0
g=c
d:if g==0{goto e
}
h=b+32|15
r= *_i32(a,uint32(b)+712)
*_i32(a,uint32(b+16))=r
G= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b+20))=base.I64_rotl(G,int64(32))
s= *_i32(a,uint32(b)+716)
*_i32(a,uint32(b)+4)=s
t= *_i32(a,uint32(b)+724)
*_i32(a,uint32(b)+12)=t+1900
u= *_i32(a,uint32(b)+728)
i=2
v= *_i32(a,uint32(u<<(uint(i)%32))+uint32(_consts[41]))
*_i32(a,uint32(b))=v
w= *_i32(a,uint32(b)+720)
x= *_i32(a,uint32(w<<(uint(i)%32))+uint32(_consts[42]))
*_i32(a,uint32(b)+8)=x
d=Fn11086(m,b+752,512,9190636,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d!=0{goto f
}
g:z=0
*_u8(a,uint32(h+d))=uint8(z)
h:j=b+32
A=Fn37997(m,j)
a=m.M
k=1
B=Fn11072(m,j,A,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+1264
return
a:return
c: *(*int32)(unsafe.Add(a,_consts[9]))=61
g=0
goto d
e:q=0
*_u8(a,uint32(b)+47)=uint8(q)
goto h
f:base.MemoryCopy(m,h,b+752,d)
goto g
}
func Fn7410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,h,c,s,i,t,u,v,w,x,y,d,z,j,A,B int32
var k,l,C,e,n,o,p,D,f,q,g,E,F,G,H,b int32
r=m.G0
h=16
c=r-h
m.G0=c
if l5!=h{goto d
}
s=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if s&1==0{goto d
}
i=0
Fn13876(m,i,8767830,i)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b= -1
a:m.G0=c+16
return b
d:u= *(*int32)(unsafe.Add(a,_consts[43]))
if u==2{goto f
}
if l5==8{goto e
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if w&1==0{goto e
}
Fn7365(m,8485191)
a=m.M
x=m.ExcPending
if x==0{b= -1
goto a
}
b:return 0
f:Fn7367(m,2,8875545)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b= -1
goto a
e:y= *_i32(a,uint32(l1)+16)
d=l1+20
z=Fn37997(m,d)
a=m.M
if y!=z{goto g
}
switch l5-16{case 0,16:goto h
default:}
c: *_i32(a,uint32(l2+l3))=l1
b=0
goto a
g:j= -1
if l5==8{b=j
goto a
}
A= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=A
Fn10898(m,0,2,8582612,c)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=j
goto a
h:k=59
l=Fn37989(m,d,k)
a=m.M
C=int32(*_u8(a,uint32(l)))
if C==k{goto i
}
e=0
j:if e!=0{goto k
}
g=d
l:E= *(*int32)(unsafe.Add(a,_consts[46]))
if E==0{goto c
}
F=int32(*_u8(a,uint32(g)))
if F==0{goto c
}
G=Fn10881(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{b= -1
goto a
}
goto c
i:e=l
goto j
k:n=e+1
o=59
p=Fn37989(m,n,o)
a=m.M
D=int32(*_u8(a,uint32(p)))
if D==o{goto m
}
f=0
n:if f!=0{goto o
}
q=n
p:g=q
goto l
m:f=p
goto n
o:q=f+1
goto p
}
func Fn7597(m*base.Module,l0 int32)int32{a:=m.M
var u,b,v,w,k,x,f,y,z,A,e,g,l,h,B,i int32
var C,D,n,E,o,p,q,r,F,s,c,j,G,H,t,I int32
var d int32
_=C
u=m.G0
b=u-8208
m.G0=b
*_i64(a,uint32(b)+uint32(_consts[47]))=0
d:v=Fn11221(m,l0,b,8192,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto e
}
s= *_i32(a,uint32(b)+uint32(_consts[47]))
if s!=0{c=s
goto c
}
f:d=0
a:m.G0=b+8208
return d
c:j=0
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{d=j
goto a
}
H= *_i32(a,uint32(c))
t=H-1
*_i32(a,uint32(c))=t
if t!=0{d=j
goto a
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I==0{d=j
goto a
}
b:return 0
e:k=int32(*_u8(a,uint32(b)))
if k!=10{goto g
}
h:f= *_i32(a,uint32(b)+uint32(_consts[47]))
if f==0{goto f
}
y= *_i32(a,uint32(f)+16)
z=0
*_u8(a,uint32(f+y)+20)=uint8(z)
A= *_i32(a,uint32(b)+uint32(_consts[47]))
d=A
goto a
i:e=Fn37997(m,b)
a=m.M
g= *_i32(a,uint32(b)+uint32(_consts[47]))
if g!=0{goto j
}
i=e
k:C=Fn13743(m,b+8200,i,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
n= *_i32(a,uint32(b)+uint32(_consts[47]))
E= *_i32(a,uint32(n)+16)
o=i
p=n
q=E
l:if e!=0{goto m
}
n:r= *_i32(a,uint32(b)+uint32(_consts[47]))
*_i32(a,uint32(r)+16)=o
F= *(*int32)(unsafe.Add(a,_consts[48]))
if F==0{goto d
}
c=r
goto c
g:x=int32(*_u8(a,uint32(b)+1))
if base.B2i32(k==13)&base.B2i32(x==10)==0{goto i
}
goto h
j:l= *_i32(a,uint32(g)+16)
h=l+e
B= *_i32(a,uint32(b)+uint32(_consts[49]))
if uint32(h)<uint32(B){o=h
p=g
q=l
goto l
}
i=h
goto k
m:base.MemoryCopy(m,p+q+20,b,e)
goto n
}
func Fn7724(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,b,g,h,d,J,t,K,o,p,u,v,w,i,x,j int32
var y,k,e,L,z,N,q,r,A,B,C,l,D,n,E,O int32
var P,Q,R,s,S,T,f,U,V,W,X,c,F,Y,Z,aa int32
var ab,G,ac,H,ad,ae,af int32
I=m.G0
b=I-32
m.G0=b
*_i32(a,uint32(b)+24)=776
g= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+16)=g
h= *_i32(a,uint32(g)+16)
d= *(*int32)(unsafe.Add(a,_consts[50]))
if h==d{goto a
}
J=int32(*_u8(a,uint32(d)+16))
if J&1!=0{goto f
}
w=h
g:i= *_i32(a,uint32(w)+8)
x=base.B2i32(i==d)
if i==d{j=x
goto c
}
if i!=0{w=i
goto g
}
j=x
c:y=j
h:if y!=0{goto a
}
k= *_i32(a,uint32(g)+16)
e= *(*int32)(unsafe.Add(a,_consts[51]))
if k!=e{goto i
}
j:O= *_i32(a,uint32(l0)+80)
if O!=0{goto k
}
H=0
ad= *(*int32)(unsafe.Add(a,_consts[52]))
Fn7728(m,b+16,l2,8654770,8650182,H,H,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
a:Fn7725(m,l1,b+16,0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
l:m.G0=b+32
return
f:t= *_i32(a,uint32(h)+312)
if t==0{goto m
}
K= *_i32(a,uint32(h)+328)
o=K
p=t-1
n:u= *_i32(a,uint32(o))
v=base.B2i32(u==d)
if u==d{j=v
goto c
}
if p!=0{o=o+4
p=p-1
goto n
}
j=v
goto c
m:y=0
goto h
i:L=int32(*_u8(a,uint32(e)+16))
if L&1!=0{goto o
}
C=k
p:l= *_i32(a,uint32(C)+8)
D=base.B2i32(l==e)
if l==e{n=D
goto d
}
if l!=0{C=l
goto p
}
n=D
d:E=n
q:if E==0{goto l
}
goto j
o:z= *_i32(a,uint32(k)+312)
if z==0{goto r
}
N= *_i32(a,uint32(k)+328)
q=N
r=z-1
s:A= *_i32(a,uint32(q))
B=base.B2i32(A==e)
if A==e{n=B
goto d
}
if r!=0{q=q+4
r=r-1
goto s
}
n=B
goto d
r:E=0
goto q
k:P= *(*int32)(unsafe.Add(a,_consts[51]))
Q= *(*int32)(unsafe.Add(a,_consts[53]))
R= *_i32(a,uint32(Q)+112)
s=Fn11639(m,P,g,R,0,b)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T=int32(*_u8(a,uint32(s)+8))
if T==6{goto t
}
W=Fn13655(m,s)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c=W
e:F=0
Y= *(*int32)(unsafe.Add(a,_consts[52]))
Fn7728(m,b+16,l2,8654770,c+20,F,F,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto a
}
ab= *_i32(a,uint32(c))
G=ab-1
*_i32(a,uint32(c))=G
if G!=0{goto a
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac==0{goto a
}
b:return
t:f= *_i32(a,uint32(s))
U=int32(*_u8(a,uint32(f)+4))
if U&64!=0{c=f
goto e
}
V= *_i32(a,uint32(f))
*_i32(a,uint32(f))=V+1
c=f
goto e
}
func Fn7743(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,j,E,n,e,c,F,o,G,k,l,p,q int32
var r,f,s,g,t,H,u,v,I,J,h,w,K,L,i,x int32
var N,O,P,y,Q,R,d,S,T,z,U,A int32
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=0{goto e
}
j= *_i32(a,uint32(l0)+16)
E=int32(*_u8(a,uint32(j)+136))
if E!=8{goto a
}
n= *_i32(a,uint32(j)+128)
e= *_i32(a,uint32(n)+16)
c= *(*int32)(unsafe.Add(a,_consts[54]))
if e!=c{goto f
}
u=n
g:v= *_i32(a,uint32(u-8))
if v==0{goto a
}
*_i64(a,uint32(b)+8)=0
I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
h= *_i32(a,uint32(v)+56)
if h==0{goto a
}
w= *_i32(a,uint32(h)+20)
if w==0{goto a
}
K= *_i32(a,uint32(h)+8)
L= *_i32(a,uint32(h)+16)
i=L
x=w
h:N=int32(*_u8(a,uint32(i+8)))
if N!=0{goto i
}
j:A=x-1
if A!=0{i=i+(32-K<<2&16)
x=A
goto h
}
a:m.G0=b+16
return
e:Fn11501(m)
a=m.M
D=m.ExcPending
if D==0{goto a
}
b:return
f:F=int32(*_u8(a,uint32(c)+16))
if F&1!=0{goto k
}
r=e
l:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==c)
if f==c{g=s
goto c
}
if f!=0{r=f
goto l
}
g=s
c:t=g
m:if t==0{goto a
}
H= *_i32(a,uint32(j)+128)
u=H
goto g
k:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
G= *_i32(a,uint32(e)+328)
k=G
l=o-1
o:p= *_i32(a,uint32(k))
q=base.B2i32(p==c)
if p==c{g=q
goto c
}
if l!=0{k=k+4
l=l-1
goto o
}
g=q
goto c
n:t=0
goto m
i:O= *_i32(a,uint32(i))
Fn7744(m,O,b+8,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
y= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(y)+16)
Fn11572(m,l1,y+20,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d= *_i32(a,uint32(b)+8)
if d!=0{goto p
}
q: *_i32(a,uint32(b)+12)=0
goto j
p:S=int32(*_u8(a,uint32(d)+4))
if S&64!=0{goto d
}
T= *_i32(a,uint32(d))
z=T-1
*_i32(a,uint32(d))=z
if z!=0{goto d
}
Fn11415(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d: *_i32(a,uint32(b)+8)=0
goto q
}
func Fn7799(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,f,t,g,u,h,i,j,v,k,l,n,o,w,x int32
var y,d,z,A,B,C,D,E,F,c,p,G,H,I,e,J int32
var q,K,r,L,N int32
_,_=D,L
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto c
}
i=l0+48
j=9
v=int32(*_u8(a,uint32(l0)+56))
if v==j{goto d
}
k=14
l=i
n=j
o=1
e:Fn11503(m,n,o,0,k,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
d:x= *(*int32)(unsafe.Add(a,_consts[55]))
y= *(*int32)(unsafe.Add(a,_consts[56]))
d=Fn13506(m,i,8783558,x,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{goto b
}
A=Fn11115(m,d,2,b+12,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto f
}
C= *(*int32)(unsafe.Add(a,_consts[57]))
D=Fn11547(m,l1,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(l1))
p=c-32
G=Fn7798(m,F,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto g
}
e= *_i32(a,uint32(l0)+48)
J= *_i32(a,uint32(l0)+52)
q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(c-8))=q
*_i32(a,uint32(c-12))=J
*_i32(a,uint32(c-16))=e
if q&65280!=0{goto h
}
i:r=0
L=Fn11214(m,d,2,r,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
c:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{h=0
k=h
l=0
n=f
o=h
goto e
}
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
g: *_i32(a,uint32(p))= -1
Fn13803(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
goto i
}
func Fn8261(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,f,e,x,y,g,z,A,B,h,C,D,i,E,F int32
var G,k,H,l,I,n,b,o,J,p,q,K,L,c,j,d int32
var N,O,P,Q,R,r,S,s int32
var T,t,u,U int64
_,_=E,P
v= *_i32(a,uint32(l0)+28)
if v!=0{goto d
}
f= *_i32(a,uint32(l0)+16)
e=Fn13540(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(e)+24)
g=f-32
z= *_i32(a,uint32(g))
A=Fn13257(m,y+z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
T= *_i64(a,uint32(g))
if 0<T{goto e
}
f:l= *_i32(a,uint32(e)+20)
if l!=0{goto g
}
h:return
d:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h=0
t=0
i:C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(f-24))
i=D+h
E=Fn13301(m,C,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(i+9)))
if G!=0{goto j
}
k:u=t+1
U= *_i64(a,uint32(g))
if u<U{h=h+16
t=u
goto i
}
goto f
j:k= *_i32(a,uint32(i))
H= *_i32(a,uint32(k))
*_i32(a,uint32(k))=H+1
goto k
g:I= *_i32(a,uint32(e)+16)
n=l
b=I
o=0
l:J=int32(*_u8(a,uint32(e)+8))
if J&4!=0{goto m
}
p=b+32
q= *_i32(a,uint32(b)+24)
K=int32(*_u8(a,uint32(b)+8))
if K!=12{c=b
j=p
d=q
goto c
}
L= *_i32(a,uint32(b))
c=L
j=p
d=q
c:N=int32(*_u8(a,uint32(c)+8))
if N==0{goto b
}
if d==0{goto b
}
O= *_i32(a,uint32(l1))
P=Fn13285(m,O,d,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(c)+9))
if R==0{goto b
}
r= *_i32(a,uint32(c))
S= *_i32(a,uint32(r))
*_i32(a,uint32(r))=S+1
b:s=n-1
if s!=0{n=s
b=j
o=d
goto l
}
goto h
m:c=b
j=b+16
d=o
goto c
}
func Fn8422(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,o,p,q,f,r,j,s,t,g,u,v,w,x,y int32
var z,A,B int32
var b,d,k,l,e,C,D,h,i int64
_,_=v,y
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+8
p=Fn11538(m,o,8805266,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
f= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(f-56))
if r== -1{goto f
}
b= *_i64(a,uint32(c)+8)
d=1
k=b&d
l=2
if uint64(l)<=uint64(int64(uint64(b)>>(uint(d)%64))&d+k+int64(uint64(b)>>(uint(l)%64))&d+int64(uint64(b)>>3)&d){goto g
}
g=f-48
e= *_i64(a,uint32(g))
if base.I32_wrap_i64(k)!=0{goto c
}
if base.I32_wrap_i64(e)&1==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[58]))
v=Fn11970(m,u,8950105,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=c+16
return
a:return
f:j=0
Fn13876(m,j,9057933,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:Fn11511(m,1,9232062,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
c:if b&8!=0{goto d
}
if e&8==0{goto d
}
x= *(*int32)(unsafe.Add(a,_consts[58]))
y=Fn11970(m,x,8950055,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
d:if b&256==0{h=b
i=e
goto e
}
if e&256!=0{h=b
i=e
goto e
}
A= *_i32(a,uint32(f-16))
Fn13316(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i64(a,uint32(g))
D=int64(*_u16(a,uint32(c)+8))
h=D
i=C
e: *_i64(a,uint32(g))=h&65535|i&-65536
goto b
}
func Fn8461(m*base.Module,l0 int32)int32{a:=m.M
var U,V,b,W,X,e,Y,Z,aa,f,ab,ac,ad,g,ae,af int32
var ag,h,ah,ai,aj,s,p,ak,t,k,q,al,u,am,an,v int32
var l,w,ao,i,j,x,ap,r,y,z,aq,A,ar,B,C,D int32
var n,E,o,F,G,H,I,J,K,c,d,L,N,O,P,Q int32
var R,S,T int32
var as,at,au,av,aw,ax,ay,az,aA,aB int64
U= *_i32(a,uint32(l0)+24)
V= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(U-int32(uint32(V^-1)>>30)&1)<<4+136)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(88))
X= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+56)=X
e=Fn11436(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=0
*_u8(a,uint32(e)+22)=uint8(Z)
aa=8316
*_u16(a,uint32(e)+20)=uint16(aa)
*_i32(a,uint32(e)+16)=2
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(b)+60)=e
f=Fn11436(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=0
*_u8(a,uint32(f)+22)=uint8(ac)
ad=8224
*_u16(a,uint32(f)+20)=uint16(ad)
*_i32(a,uint32(f)+16)=2
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(b)+64)=f
g=Fn11436(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=0
*_u8(a,uint32(g)+22)=uint8(af)
ag=11644
*_u16(a,uint32(g)+20)=uint16(ag)
*_i32(a,uint32(g)+16)=2
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
*_i32(a,uint32(b)+68)=g
h=Fn11436(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=0
*_u8(a,uint32(h)+22)=uint8(ai)
aj=11612
*_u16(a,uint32(h)+20)=uint16(aj)
*_i32(a,uint32(h)+16)=2
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
*_i32(a,uint32(b)+72)=h
s= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+80)=s
*_i32(a,uint32(b)+76)=s
p=b+88
Fn13598(m,p,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
t=0
*_i32(a,uint32(p)+24)=t
k= *_i32(a,uint32(l0)+24)
if k==t{goto b
}
q=b+120
al=int32(*_u8(a,uint32(l0)+19))
if al&2==0{goto c
}
u= *_i32(a,uint32(l0)+216)
if u==0{goto c
}
am= *(*int32)(unsafe.Add(a,_consts[60]))
an= *_i32(a,uint32(am+u))
v=an
d:l= *_i32(a,uint32(v))
w=l+k<<4
ao=int32(*_u8(a,uint32(l0)))
if ao!=1{goto e
}
D=k&3
if D!=0{goto f
}
J=q
K=l
g:if uint32((k-1)&268435455)<3{goto b
}
c=J
d=K
h:au= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=au
av= *_i64(a,uint32(d))
*_i64(a,uint32(c))=av
L=24
aw= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=aw
N=16
ax= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=ax
O=40
ay= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=ay
P=32
az= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=az
Q=48
aA= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=aA
R=56
aB= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=aB
S= -64
T=d-S
if T!=w{c=c-S
d=T
goto h
}
b:return p
a:return 0
c:v=l0+32
goto d
e:i=q
j=l
i:x=4
ap= *_i32(a,uint32(j+x))
r= *_i32(a,uint32(j))
y=8
z= *_i32(a,uint32(j+y))
*_i32(a,uint32(i+y))=z
*_i32(a,uint32(i+x))=ap
*_i32(a,uint32(i))=r
if z&65280!=0{goto j
}
k:A=12
ar= *_i32(a,uint32(j+A))
*_i32(a,uint32(i+A))=ar
B=16
C=j+B
if C!=w{i=i+B
j=C
goto i
}
goto b
j:aq= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aq+1
goto k
f:n=q
E=D
o=l
l:as= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=as
at= *_i64(a,uint32(o))
*_i64(a,uint32(n))=at
F=16
G=n+F
H=o+F
I=E-1
if I!=0{n=G
E=I
o=H
goto l
}
J=G
K=H
goto g
}
func Fn8683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,l,n,o,f,p,q,r,g,h,b,i,s,t,c,d int32
var u,e,j int32
k= *(*int32)(unsafe.Add(a,_consts[61]))
if k!=0{goto f
}
h= *(*int32)(unsafe.Add(a,_consts[63]))
if h!=0{goto g
}
h:if l1==0{goto c
}
b= *_i32(a,uint32(l1)+16)
if b==0{goto c
}
switch l5-2{case 0,6:c=b
goto d
case 1,2,3,4,5:goto i
default:}
if l5==64{c=b
goto d
}
i:i=0
Fn10898(m,i,8192,9043599,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+16)
c=t
d:d=Fn11413(m,c+1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[63]))=d
e= *_i32(a,uint32(l1)+16)
if e!=0{goto j
}
k:j=0
*_u8(a,uint32(e+d))=uint8(j)
return j
b:return 0
f:l=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if l!=0{goto l
}
m:if l1==0{goto b
}
o= *_i32(a,uint32(l1)+16)
if o==0{goto b
}
switch l5-2{case 0,6:goto e
case 1,2,3,4,5:goto n
default:}
if l5==64{goto e
}
n:f=0
Fn10898(m,f,8192,9043599,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e: *(*int32)(unsafe.Add(a,_consts[64]))=l1
q=int32(*_u8(a,uint32(l1)+4))
if q&64!=0{goto o
}
r= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=r+1
g=262
p: *(*int32)(unsafe.Add(a,_consts[62]))=g
return 0
l:Fn13803(m,28000416)
a=m.M
n=m.ExcPending
if n==0{*(*int32)(unsafe.Add(a,_consts[62]))=0
goto m
}
a:return 0
o:g=6
goto p
g:Fn38023(m,h)
a=m.M
goto h
c: *(*int32)(unsafe.Add(a,_consts[63]))=0
goto b
j:base.MemoryCopy(m,d,l1+20,e)
goto k
}
func Fn8691(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,c int32
var b,e,f int64
d=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(d)
b=0
*(*int64)(unsafe.Add(a,_consts[66]))=b
base.MemoryFill(m,int32(28000524),d,int32(260))
*(*int32)(unsafe.Add(a,_consts[67]))=d
*(*int64)(unsafe.Add(a,_consts[68]))=b
*(*int64)(unsafe.Add(a,_consts[69]))=b
*(*int64)(unsafe.Add(a,_consts[70]))=b
*(*int64)(unsafe.Add(a,_consts[71]))=b
*(*int64)(unsafe.Add(a,_consts[72]))=b
*(*int64)(unsafe.Add(a,_consts[73]))=b
*(*int64)(unsafe.Add(a,_consts[74]))=b
*(*int64)(unsafe.Add(a,_consts[75]))=b
*(*int64)(unsafe.Add(a,_consts[76]))=b
*(*int64)(unsafe.Add(a,_consts[77]))=b
*(*int32)(unsafe.Add(a,_consts[78]))=d
e= -1
*(*int64)(unsafe.Add(a,_consts[79]))=e
*(*int64)(unsafe.Add(a,_consts[80]))=e
*(*int64)(unsafe.Add(a,_consts[81]))=e
*(*int64)(unsafe.Add(a,_consts[82]))=e
Fn13253(m,28000456,1,6647,d)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
c=0
*(*int32)(unsafe.Add(a,_consts[83]))=c
f=0
*(*int64)(unsafe.Add(a,_consts[84]))=f
*(*int32)(unsafe.Add(a,_consts[85]))=c
*(*int64)(unsafe.Add(a,_consts[86]))=f
*(*int32)(unsafe.Add(a,_consts[87]))=c
*(*int64)(unsafe.Add(a,_consts[88]))=f
*(*int32)(unsafe.Add(a,_consts[89]))=c
*(*int32)(unsafe.Add(a,_consts[90]))=c
*(*int64)(unsafe.Add(a,_consts[91]))=f
*(*int32)(unsafe.Add(a,_consts[92]))=c
return c
}
func Fn9145(m*base.Module,l0 int32)int32{a:=m.M
var e,i,b,u,j,k,v,w,x,c,y,l,n,z,A,B int32
var o,C,D,p,d,E,q,f,r,F,G,s,t,H,g,I int32
var J,K,h int32
e=0
if l0==e{h=e
goto b
}
i=int32(*_u16(a,uint32(l0)))
switch i-1{case 0:goto e
case 1:goto f
default:p=i
}
g:switch p&65535-1{case 0:goto c
case 1:goto c
default:h=e
}
b:return h
d:Fn11415(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u16(a,uint32(l0)))
p=D
goto g
e:c=Fn11438(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=16
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
z=Fn14060(m,1,l0+4,n,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{o=c
goto d
}
B=Fn37997(m,n)
a=m.M
*_i32(a,uint32(c)+16)=B
return c
f:b=Fn11442(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=46
*_i32(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
k=b+20
v=Fn14060(m,2,l0+8,k,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{o=b
goto d
}
x=Fn37997(m,k)
a=m.M
*_i32(a,uint32(b)+16)=x
return b
a:return 0
c:d=Fn11450(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=255
*_i32(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
r=0
F=Fn14056(m,l0,f,q,r,r,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto h
}
Fn11415(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=0
goto b
h:s=37
t=Fn37989(m,f,s)
a=m.M
H=int32(*_u8(a,uint32(t)))
if H==s{goto i
}
g=0
j:if g!=0{goto k
}
l:J=Fn37997(m,f)
a=m.M
*_i32(a,uint32(d)+16)=J
return d
i:g=t
goto j
k:I=0
*_u8(a,uint32(g))=uint8(I)
goto l
}
func Fn9378(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,k,e,E,l int64
var n,F,o,G,p,q,H,r,s,t,u,I,b,v,J,h int32
var K,i,w,L,x,y,z,N,c,A,O,B,P,C,D,j int32
f=0
n=1
F= *_i32(a,uint32(l0)+28)
if F!=n{goto c
}
q=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==7{goto d
}
r=6
s=q
t=9
u=1
e:Fn11503(m,t,u,0,r,s)
a=m.M
I=m.ExcPending
if I!=0{goto f
}
return
d:b= *_i32(a,uint32(q))
v= *_i32(a,uint32(b)+24)
if v==0{goto a
}
J=int32(*_u8(a,uint32(b)+8))
if J&4!=0{goto g
}
z= *_i32(a,uint32(b)+20)
if z==0{goto a
}
N= *_i32(a,uint32(b)+16)
c=N+24
A=z<<5
e=f
h:O=int32(*_u8(a,uint32(c-16)))
if O!=0{goto i
}
l=e
j:C=32
D=A-C
if D!=0{c=c+C
A=D
e=l
goto h
}
a:j=3
b: *_i32(a,uint32(l1)+8)=j
return
c:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{p=0
r=p
s=0
t=n
u=p
goto e
}
f:return
k: *_i32(a,uint32(l1)+8)=2
return
g:h= *_i32(a,uint32(b)+20)
if h==v{goto a
}
if h==0{goto a
}
K= *_i32(a,uint32(b)+16)
i=K+8
w=h<<4
g=f
d=f
l:L=int32(*_u8(a,uint32(i)))
if L!=0{goto m
}
k=d
n:x=16
y=w-x
if y!=0{i=i+x
w=y
g=g+1
d=k
goto l
}
goto a
m:if g!=d{goto k
}
k=d+1
goto n
i:B=2
P= *_i32(a,uint32(c))
if P!=0{j=B
goto b
}
E= *_i64(a,uint32(c-8))
if E!=e{j=B
goto b
}
l=e+1
goto j
}
func Fn9383(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,d,k,A,l,n,o,p,q,r,B,s,t,g,C int32
var D,h,e,u,f,E,F,i,v,G,c,H,I,J,K,w int32
var L,x,j,y int32
z=m.G0
b=z-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if uint32(d-4)<=4294967292{goto e
}
l=l0+48
n=1
if d==n{u=0
goto d
}
o=int32(*_u8(a,uint32(l0)+72))
if o==3{h=d
e=n
goto b
}
p=2
if o==p{goto f
}
q=l0- -64
r=Fn11523(m,q,2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if r!=2{goto g
}
s=9
t=q
g=p
h:Fn11503(m,s,g,0,g,t)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i:m.G0=b+16
return
c:if j!=0{goto j
}
y=2
k: *_i32(a,uint32(l1)+8)=y
goto i
l:i=0
v=Fn11607(m,l,i,e,b+12,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c= *_i32(a,uint32(l0)+80)
H= *_i32(a,uint32(c)+24)
if H!=0{goto m
}
Fn13804(m,c+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+8)=w
L= *_i32(a,uint32(w)+4)
if L&64!=0{goto n
}
x=262
o: *_i32(a,uint32(c)+16)=x
j=v
goto c
d:f=0
E=Fn11607(m,l,f,u,f,f,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=E
goto c
b:if 3<=uint32(h){goto l
}
u=e
goto d
f:h=d
e=0
goto b
g:D= *_i32(a,uint32(l0)+28)
h=D
e=base.B2i32(r!=0)
goto b
e:k=1
Fn11502(m,k,3)
a=m.M
A=m.ExcPending
if A==0{s=k
t=0
g=0
goto h
}
a:return
m:I= *_i32(a,uint32(b)+12)
Fn11619(m,c,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=v
goto c
n:x=6
goto o
j:y=3
goto k
}
func Fn9499(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,c,f,g,x,h,i,j,y,z int32
var A,B,C,d,D,E,k,l,n,o,p,F,G,H,q,I int32
var e int32
r=m.G0
b=r-128
m.G0=b
s= *_i32(a,uint32(l0)+28)
t= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+68)=t
*_i32(a,uint32(b)+64)=b+124
u=Fn11538(m,s,9242667,b- -64)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!= -1{goto c
}
d:m.G0=b+128
return
a:return
c:w= *_i32(a,uint32(b)+124)
c= *_i32(a,uint32(w))
f=c-16
g=c-12
x= *_i32(a,uint32(g))
h=b+72
*_i32(a,uint32(b)+120)=h
*_i32(a,uint32(b)+60)=h
*_i32(a,uint32(b)+48)=b+60
i=2
j=0
y=Fn14144(m,x,j,i,b+48)
a=m.M
if y<j{goto e
}
B= *_i32(a,uint32(g))
C= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+44)=C
*_i32(a,uint32(b)+32)=b+44
d=0
D=Fn14144(m,B,d,d,b+32)
a=m.M
if D<d{goto f
}
*_i32(a,uint32(c-8))= -1
e=3
b: *_i32(a,uint32(l1)+8)=e
goto d
e:z= *_i32(a,uint32(f))
*_i32(a,uint32(b))=z
Fn10898(m,0,2,8457773,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=i
goto b
f:E= *_i32(a,uint32(f))
k= *(*int32)(unsafe.Add(a,_consts[9]))
l= *(*int32)(unsafe.Add(a,_consts[94]))
if l==0{goto g
}
o=l
h:if uint32(k)<=76{goto i
}
p=0
j:F=int32(*_u16(a,uint32(p<<1)+uint32(_consts[95])))
G= *_i32(a,uint32(o)+20)
H=Fn37851(m,F+26781896,G)
a=m.M
*_i32(a,uint32(b)+20)=H
*_i32(a,uint32(b)+16)=E
q=2
Fn10898(m,0,q,8621117,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=q
goto b
g:n=28255024
*(*int32)(unsafe.Add(a,_consts[94]))=n
o=n
goto h
i:p=k
goto j
}
func Fn9691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,i,p,q,d,r,s,t,u,v,w,x,y,j,e,f int32
var g,h,b,c,z,k,l,A,n int32
if l1!=0{goto f
}
e=l0
g:f= *_i32(a,uint32(e)+8)
if f==0{goto b
}
g= *_i32(a,uint32(e)+12)
if g==0{goto b
}
h=Fn37982(m,f,58,g-f)
a=m.M
if h==0{goto c
}
b=g+(h^ -1)
if b<=0{goto c
}
c=Fn11462(m,(b+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
l=0
*_u8(a,uint32(b+k))=uint8(l)
return l
d:return n
f:o=int32(*_u8(a,uint32(l0)+172))
if o==0{goto j
}
k:y= *_i32(a,uint32(l0)+168)
if y!=0{goto l
}
j=0
m:e=l0+j
goto g
j:i=l0+168
Fn9766(m,l0,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+168)
if q==0{goto e
}
d=l0+84
r=Fn9752(m,d,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{n= -1
goto d
}
t= *_i32(a,uint32(i))
u=Fn9770(m,d,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto e
}
Fn9780(m,d,23633176)
a=m.M
w=m.ExcPending
if w==0{base.MemoryFill(m,d,int32(0),int32(84))
return-1
}
a:return 0
e:x=1
*_u8(a,uint32(l0)+172)=uint8(x)
goto k
l:j=84
goto m
b: *_i32(a,uint32(l2)+8)=1
n=0
goto d
c: *_i32(a,uint32(l2)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(l2))=A
return 0
h:base.MemoryCopy(m,k,h+1,b)
goto i
}
func Fn10211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,w,b,x,i,y,z,j,k,l,n,c,o,A,B,C int32
var D,p,d,E,q,r,F,G,H,s,t,I,u,J,K,e int32
var f,g int32
var v int64
h=0
w=m.G0
b=w-32
m.G0=b
x= *(*int32)(unsafe.Add(a,_consts[96]))
if x!=0{g=h
goto b
}
v= *(*int64)(unsafe.Add(a,_consts[97]))
i=base.I32_wrap_i64(v)
if 5<=uint64(v){goto e
}
z= *_i32(a,uint32(i<<2)+uint32(_consts[98]))
j=z
f:if l2&16!=0{goto g
}
k=j
h:if l2&32!=0{goto i
}
l=k
j:if l2&2!=0{goto k
}
n=l
l:if l2&4!=0{goto m
}
c=n
n:o= *_i32(a,uint32(c))
if o==0{goto c
}
A= *_i32(a,uint32(c)+4)
if A==0{goto c
}
B= *_i32(a,uint32(c)+16)
if B!=0{p=o
goto o
}
c: *_i32(a,uint32(b))=l2
Fn9927(m,5,0,9228902,8664087,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c))
p=D
o: *(*int32)(unsafe.Add(a,_consts[99]))=c
d=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[96]))=d
if d==0{g=h
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[99]))
r= *_i32(a,uint32(q)+8)
if r!=0{goto p
}
s=q
t=d
q:I= *_i32(a,uint32(s)+16)
u=m.T0[I].(func(*base.Module,int32)int32)(m,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn37997(m,u)
a=m.M
e=K+1
f=Fn38022(m,e)
a=m.M
if f==0{goto d
}
if e==0{goto d
}
base.MemoryCopy(m,f,u,e)
d:g=f
b:m.G0=b+32
return g
e: *_i32(a,uint32(b)+16)=i
Fn13870(m,8,8525511,b+16)
a=m.M
y=m.ExcPending
if y==0{j=27828096
goto f
}
a:return 0
g:k=27827976
goto h
i:l=27828016
goto j
k:n=27827936
goto l
m:c=27828056
goto n
p:m.T0[r].(func(*base.Module,int32))(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[99]))
H= *(*int32)(unsafe.Add(a,_consts[96]))
s=G
t=H
goto q
}
func Fn10360(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,v,w,x,j,y,z,A,B,e,k,C,g,l,n int32
var h,D,i,o,p,E,f,q,r,F,s,G,t,H,d,u int32
c=m.G0
b=c+ -64
m.G0=b
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(b)+20)=x
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -12
if w==8{goto e
}
j=0
f:y=Fn11539(m,v,j,8549569,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto c
}
A= *_i32(a,uint32(b)+44)
B= *_i32(a,uint32(A))
e= *_i32(a,uint32(B-8))
if e==0{goto g
}
g= *_i32(a,uint32(b)+60)
if g==0{goto h
}
l=1
n=0
h=Fn15204(m,g,-1,n)
a=m.M
if h==n{i=l
goto d
}
if g==h{i=l
goto d
}
D=int32(*_u8(a,uint32(h)))
i=base.B2i32(D&255!=0)
d:o=i
i:p= *_i32(a,uint32(b)+60)
if o!=0{goto j
}
f= -1
q= *_i32(a,uint32(b)+56)
if q==0{d=f
goto b
}
r=Fn16108(m,e,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if r== -1{d=f
goto b
}
s=Fn16099(m,e,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if s== -1{d=f
goto b
}
t=Fn16094(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t== -1{d=f
goto b
}
d=s+r+t
b:if d== -1{goto k
}
u=3
l: *_i32(a,uint32(l1)+8)=u
c:m.G0=b- -64
return
e:j=l0+16
goto f
a:return
g:k=0
Fn13876(m,k,8520852,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
h:o= -1
goto i
j: *_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=8937192
Fn11511(m,2,8759905,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
k:u=2
goto l
}
func Fn10363(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,v,w,x,j,y,z,A,B,e,k,C,g,l,n int32
var h,D,i,o,p,E,f,q,r,F,s,G,t,H,d,u int32
c=m.G0
b=c+ -64
m.G0=b
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(b)+20)=x
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -12
if w==8{goto e
}
j=0
f:y=Fn11539(m,v,j,8549569,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto c
}
A= *_i32(a,uint32(b)+44)
B= *_i32(a,uint32(A))
e= *_i32(a,uint32(B-8))
if e==0{goto g
}
g= *_i32(a,uint32(b)+60)
if g==0{goto h
}
l=1
n=0
h=Fn15204(m,g,-1,n)
a=m.M
if h==n{i=l
goto d
}
if g==h{i=l
goto d
}
D=int32(*_u8(a,uint32(h)))
i=base.B2i32(D&255!=0)
d:o=i
i:p= *_i32(a,uint32(b)+60)
if o!=0{goto j
}
f= -1
q= *_i32(a,uint32(b)+56)
if q==0{d=f
goto b
}
r=Fn16109(m,e,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if r== -1{d=f
goto b
}
s=Fn16099(m,e,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if s== -1{d=f
goto b
}
t=Fn16095(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t== -1{d=f
goto b
}
d=s+r+t
b:if d== -1{goto k
}
u=3
l: *_i32(a,uint32(l1)+8)=u
c:m.G0=b- -64
return
e:j=l0+16
goto f
a:return
g:k=0
Fn13876(m,k,8520852,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
h:o= -1
goto i
j: *_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=8937192
Fn11511(m,2,8759905,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
k:u=2
goto l
}
func Fn10484(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,d,k,e,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
var B,C,D,E,F,G int64
f=m.G0
b=f-96
m.G0=b
*_i64(a,uint32(b)+88)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+88
*_i32(a,uint32(b))=b+20
h=Fn11538(m,g,8784385,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:m.G0=b+96
return
a:return
e:e= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(e)+16)
if l==0{goto f
}
o= *_i32(a,uint32(b)+88)
p=Fn37509(m,d,e+20,o,b+24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto g
}
r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
t= *_i32(a,uint32(b)+32)
Fn11555(m,l1,8939413,4,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
B= *_i64(a,uint32(b)+40)
Fn11550(m,l1,8428798,5,B)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
C=int64(*_u32(a,uint32(b)+72))
Fn11550(m,l1,9107309,3,C)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
D= *_i64(a,uint32(b)+48)
Fn11550(m,l1,8872313,4,D)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
E= *_i64(a,uint32(b)+64)
Fn11550(m,l1,8929620,5,E)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
F= *_i64(a,uint32(b)+56)
Fn11550(m,l1,8870102,9,F)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
G=int64(*_u16(a,uint32(b)+76))
Fn11550(m,l1,9000763,11,G)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f:Fn11516(m,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn10730(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,f,b,z,e,A,j,B,k,C,D,E,g,l int32
var F,G,c,n,o,h,p,q,H,r,I,J,K,i,s,L int32
var t,N,O,P,u,Q,R,S,v,d,T int32
_=C
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
f=1
if l0==0{d=f
goto a
}
b= *_i32(a,uint32(l0))
if b==0{d=f
goto a
}
z= *_i32(a,uint32(b))
if z==0{d=f
goto a
}
e=0
A= *_i32(a,uint32(b)+28)
if A==e{d=e
goto a
}
j= *_i32(a,uint32(b)+24)
if j==3{goto e
}
g=j
f:if 4<=uint32(g){goto g
}
v=g
h:if uint32(v)<2{d=e
goto a
}
*_i32(a,uint32(b)+24)=1
d=e
a:T=m.G0
m.G0=T+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:B= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(B)+12)
*_i32(a,uint32(b)+656)=k
C=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
D=m.ExcPending
if D==0{E= *_i32(a,uint32(b)+24)
g=E
goto f
}
b:return 0
g:l= *_i32(a,uint32(b)+28)
F= *_i32(a,uint32(l)+64)
m.T0[F].(func(*base.Module,int32))(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto c
}
n= *_i32(a,uint32(c)+48)
if n==0{goto c
}
o= *_i32(a,uint32(c)+32)
if o!=0{goto i
}
t=n
j:N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(N)+140)
m.T0[O].(func(*base.Module,int32,int32))(m,l0,t)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(c)+48)=0
c:u= *_i32(a,uint32(b)+28)
Q= *_i32(a,uint32(u)+104)
m.T0[Q].(func(*base.Module,int32))(m,u)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S= *_i32(a,uint32(b)+24)
v=S
goto h
i:h=0
p=o
q=0
k:H= *_i32(a,uint32(c)+48)
r=H+h
I=int32(*_u8(a,uint32(r+16)))
if I==1{goto l
}
i=p
m:s=q+1
if uint32(s)<uint32(i){h=h+24
p=i
q=s
goto k
}
L= *_i32(a,uint32(c)+48)
t=L
goto j
l:Fn13803(m,r)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(c)+32)
i=K
goto m
}
func Fn10975(m*base.Module,l0 int32)int32{a:=m.M
var U,V,W,y,e,f,X,Y,Z,aa,ab,ac,b,o,ad,z int32
var p,A,g,h,B,ae,af,C,q,D,r,i,E,ag,ah,ai int32
var aj,ak,c,s,al,F,t,G,j,k,H,am,an,I,u,J int32
var v,l,K,L,ao,n,N,ap,O,aq,ar,as,at,P,Q,au int32
var av,R,d int32
var S,aw,ax,w,ay,T,az,aA,x,aB int64
_,_,_,_=ac,ak,aw,az
U=m.G0
V=m.G4
if U-V<65536{goto l
}
W=m.G0
y=16
e=W-y
m.G0=e
*_i32(a,uint32(e)+12)=l0
f= -1
X=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if X&y==0{d=f
goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[102]))
if Y==0{goto e
}
Z= *(*int32)(unsafe.Add(a,_consts[103]))
if Z==0{goto e
}
Fn10956(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
Fn10898(m,8786758,1,8554785,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
d=f
a:m.G0=e+16
return d
l:base.Wasm_trap_unreachable()
for{}
e:if l0==0{d=f
goto a
}
ac=28086712
b= *_i32(a,uint32(l0))
S= *_i64(a,uint32(b)+8)
if S==0{goto m
}
w=S
n:o= *(*int32)(unsafe.Add(a,_consts[104]))
ad= *(*int32)(unsafe.Add(a,_consts[105]))
z= *_i32(a,uint32(o+(ad|base.I32_wrap_i64(w))<<2))
if z== -1{goto o
}
p=z+o
A= *_i32(a,uint32(p)+24)
if A==b{r=p
goto f
}
g=p
h=A
p:ay= *_i64(a,uint32(g)+16)
if ay!=w{goto c
}
if h==0{goto c
}
B= *_i32(a,uint32(h)+16)
ae= *_i32(a,uint32(b)+16)
if B!=ae{goto c
}
af=Fn37983(m,h+20,b+20,B)
a=m.M
if af==0{r=g
goto f
}
c:C= *_i32(a,uint32(g)+12)
if C== -1{goto q
}
q=C+o
D= *_i32(a,uint32(q)+24)
if D!=b{g=q
h=D
goto p
}
r=q
f:i=r
g:if i!=0{goto r
}
s:ak=28086768
c= *_i32(a,uint32(l0))
T= *_i64(a,uint32(c)+8)
if T==0{goto t
}
x=T
u:s= *(*int32)(unsafe.Add(a,_consts[106]))
al= *(*int32)(unsafe.Add(a,_consts[107]))
F= *_i32(a,uint32(s+(al|base.I32_wrap_i64(x))<<2))
if F== -1{goto v
}
t=F+s
G= *_i32(a,uint32(t)+24)
if G==c{v=t
goto h
}
j=t
k=G
w:aB= *_i64(a,uint32(j)+16)
if aB!=x{goto d
}
if k==0{goto d
}
H= *_i32(a,uint32(k)+16)
am= *_i32(a,uint32(c)+16)
if H!=am{goto d
}
an=Fn37983(m,k+20,c+20,H)
a=m.M
if an==0{v=j
goto h
}
d:I= *_i32(a,uint32(j)+12)
if I== -1{goto x
}
u=I+s
J= *_i32(a,uint32(u)+24)
if J!=c{j=u
k=J
goto w
}
v=u
h:l=v
i:if l==0{goto j
}
K= *_i32(a,uint32(l))
L= *_i32(a,uint32(K)+20)
if L==0{goto j
}
ao= *_i32(a,uint32(K)+16)
n=ao
N=L<<4
y:ap=int32(*_u8(a,uint32(n+8)))
if ap!=0{goto z
}
k:P=16
Q=N-P
if Q!=0{n=n+P
N=Q
goto y
}
j:au=Fn13753(m,28086616,e+12)
a=m.M
av=m.ExcPending
if av==0{R= *_i32(a,uint32(e)+12)
*_i32(a,uint32(R)+8)=au
*(*int32)(unsafe.Add(a,_consts[102]))=R
d=0
goto a
}
b:return 0
m:aw=Fn13772(m,b)
a=m.M
ax= *_i64(a,uint32(b)+8)
w=ax
goto n
o:i=0
goto g
q:i=0
goto g
r:E= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(E)+16)
ah= *_i32(a,uint32(i))
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,E+20,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!=0{d=f
goto a
}
goto s
t:az=Fn13772(m,c)
a=m.M
aA= *_i64(a,uint32(c)+8)
x=aA
goto u
v:l=0
goto i
x:l=0
goto i
z:O= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(O)+16)
ar= *_i32(a,uint32(n))
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,O+20,aq)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as!=0{d=f
goto a
}
goto k
goto k
}
func Fn11126(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,c,l,f,g,n,h,y,o,b,z,p,A,i int32
var B,C,j,D,E,F,G,d,q,H,r,s,I,J,K,t int32
var L,e,u,N,k int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
c=x-16
m.G0=c
l= *(*int32)(unsafe.Add(a,_consts[90]))
if l!=0{goto e
}
f=28087776
f:g=Fn37997(m,l0)
a=m.M
n=Fn13251(m,f,l0,g)
a=m.M
if n==0{goto g
}
J= *_i32(a,uint32(n))
K= *_i32(a,uint32(J))
t=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if t!=0{k=t
goto c
}
h:e=9585992
b: *_i32(a,uint32(c))=l0
u=0
Fn10898(m,u,2,e,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=u
c:m.G0=c+16
return k
d:base.Wasm_trap_unreachable()
for{}
e:f=l
goto f
g:h=9586031
y=Fn37997(m,l0)
a=m.M
o=Fn37984(m,l0,46,y+1)
a=m.M
if o==0{e=h
goto b
}
b=Fn11465(m,1,g,3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=g+1
if p!=0{goto i
}
j:if b==0{goto k
}
i=b+(o-l0)
l:B=42
*_u16(a,uint32(i)+1)=uint16(B)
C=Fn37997(m,b)
a=m.M
j=Fn13251(m,f,b,C)
a=m.M
if j!=0{goto m
}
d=0
n:q=0
*_u8(a,uint32(i))=uint8(q)
H=Fn37997(m,b)
a=m.M
r=Fn37984(m,b,46,H+1)
a=m.M
if d!=0{goto o
}
s=r
p:if s!=0{i=r
goto l
}
Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d!=0{k=d
goto c
}
if j==0{e=h
goto b
}
goto h
a:return 0
i:base.MemoryCopy(m,b,l0,p)
goto j
k:Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=h
goto b
m:D= *_i32(a,uint32(j))
E= *_i32(a,uint32(D))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=F
goto n
o:s=q
goto p
}
func Fn11208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,P,Q,b,i,u,e,R,j,v,w,g,n,f,o,h int32
var p,S,x,T,U,y,V,z,A,c,W,X,Y,Z,q,B int32
var r,C,k,D,E,aa,F,G,H,d,s,I,t,J,l,K int32
var L,ab,ac int32
var N int64
O=m.G0
P=m.G4
if O-P<65536{goto g
}
Q=m.G0
b=Q-32
m.G0=b
*_i32(a,uint32(b)+28)=0
N=0
*_i64(a,uint32(b)+16)=N
*_i64(a,uint32(b)+8)=N
if l1!=0{goto h
}
i:w= *_i32(a,uint32(l0)+32)
if w==0{goto j
}
n=w
o=b+16
p=b+8
g=n
f=o
h=p
k:S= *_i32(a,uint32(l0)+32)
if g==S{goto l
}
x=0
m:T= *_i32(a,uint32(g))
U= *_i32(a,uint32(T))
y=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,g,f,h,x,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if y!=2{goto n
}
*_i64(a,uint32(f))=0
z= *_i32(a,uint32(g)+24)
if z!=0{n=z
o=h
p=f
g=n
f=o
h=p
goto k
}
A= *_i32(a,uint32(h))
if A==0{goto b
}
c=A
o:W= *_i32(a,uint32(c)+12)
X= *_i32(a,uint32(c)+16)
Y=Fn11216(m,l0,W,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{goto p
}
q:q= *_i32(a,uint32(c)+4)
if q!=0{goto r
}
r= *_i32(a,uint32(c))
C= *_i32(a,uint32(c)+8)
if C==0{k=r
goto d
}
*_i32(a,uint32(C))=r
k=r
d:if k==0{goto s
}
E=k
t: *_i32(a,uint32(E)+4)=q
u: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
Fn11124(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
F= *_i32(a,uint32(h))
if F!=0{c=F
goto o
}
b:ac= *_i32(a,uint32(b)+28)
m.G0=b+32
return ac
g:base.Wasm_trap_unreachable()
for{}
h:i=b+16
u=0
e=Fn11121(m,l0,l1,l2,u,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j= *_i32(a,uint32(i)+4)
if e!=j{goto v
}
w:goto i
a:return 0
v: *_i32(a,uint32(e))=0
*_i32(a,uint32(e)+4)=j
if j!=0{goto x
}
v=i
y: *_i32(a,uint32(v))=e
*_i32(a,uint32(e)+8)=i
*_i32(a,uint32(i)+4)=e
goto w
x:v=j
goto y
c:d= *_i32(a,uint32(H))
if d==0{goto b
}
s= *_i32(a,uint32(d)+4)
if s!=0{goto z
}
t= *_i32(a,uint32(d))
J= *_i32(a,uint32(d)+8)
if J==0{l=t
goto e
}
*_i32(a,uint32(J))=t
l=t
e:if l==0{goto A
}
L=l
B: *_i32(a,uint32(L)+4)=s
C: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
Fn11124(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
f: *_i32(a,uint32(b)+28)= -1
H=G
goto c
j:G=b+16
goto f
l:x=b+28
goto m
n:switch y{case 0:G=f
goto f
case 1:H=f
goto c
default:goto b
}
p: *_i32(a,uint32(b)+28)= -1
goto q
r:B= *_i32(a,uint32(c))
*_i32(a,uint32(q))=B
k=B
goto d
s:D= *_i32(a,uint32(c)+8)
if D==0{goto u
}
E=D
goto t
z:I= *_i32(a,uint32(d))
*_i32(a,uint32(s))=I
l=I
goto e
A:K= *_i32(a,uint32(d)+8)
if K==0{goto C
}
L=K
goto B
}
func Fn11401(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,w,i,j,d,b,x,k,e,y,z,l,n,A,B,o int32
var f,C,D,p,q,E,r,g,F,G,s,t,H,h,I,J int32
var u,v,K int32
c= *_i32(a,uint32(l0)+36)
w= *_i32(a,uint32(l0)+40)
i=w+l2<<5
j= *_i32(a,uint32(i)+12)
if l1!=j{goto b
}
h=c+l1*36
I= *_i32(a,uint32(h))
if l2!=I{goto c
}
v=24
d:K= *_i32(a,uint32(h+v))
*_i32(a,uint32(i)+12)=K
return
b:d=j
a:b=c+d*36
x= *_i32(a,uint32(b)+8)
if l2==x{goto e
}
B= *_i32(a,uint32(b))
if l2==B{goto f
}
r= *_i32(a,uint32(b)+28)
if r!=l1{d=r
goto a
}
g=c+l1*36
F= *_i32(a,uint32(g))
if l2!=F{goto g
}
t=24
h:H= *_i32(a,uint32(g+t))
*_i32(a,uint32(b)+28)=H
return
e:k= *_i32(a,uint32(b)+32)
if k!=l1{d=k
goto a
}
e=c+l1*36
y= *_i32(a,uint32(e))
if l2!=y{goto i
}
n=24
j:A= *_i32(a,uint32(e+n))
*_i32(a,uint32(b)+32)=A
return
i:z= *_i32(a,uint32(e)+4)
if z==l2{goto k
}
l=32
l:n=l
goto j
k:l=28
goto l
f:o= *_i32(a,uint32(b)+24)
if o!=l1{d=o
goto a
}
f=c+l1*36
C= *_i32(a,uint32(f))
if l2!=C{goto m
}
q=24
n:E= *_i32(a,uint32(f+q))
*_i32(a,uint32(b)+24)=E
return
m:D= *_i32(a,uint32(f)+4)
if D==l2{goto o
}
p=32
p:q=p
goto n
o:p=28
goto p
g:G= *_i32(a,uint32(g)+4)
if G==l2{goto q
}
s=32
r:t=s
goto h
q:s=28
goto r
c:J= *_i32(a,uint32(h)+4)
if J==l2{goto s
}
u=32
t:v=u
goto d
s:u=28
goto t
}
func Fn11487(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,u,v,w,x,y,z,d,e,f,k,l,A,g,n int32
var o,h,i,B,C,p,D,j,q,E,r,F,s,t int32
c=0
b= *(*int32)(unsafe.Add(a,_consts[108]))
u= *_i32(a,uint32(b))
if u!=0{goto d
}
d=c
e=c
f=c
k=c
l=c
e: *_i32(a,uint32(b))=0
A=int32(*_u8(a,uint32(b)+241))
if A==1{goto f
}
g:Fn11417(m,b,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l0==0{goto h
}
i:return
d:v= *_i32(a,uint32(b)+232)
w= *_i32(a,uint32(b)+228)
x= *_i32(a,uint32(b)+224)
y= *_i32(a,uint32(b)+216)
z= *_i32(a,uint32(b)+220)
d=z
e=x
f=y
k=w
l=v
goto e
f:g=c
j:n=g<<2
o= *_i32(a,uint32(b+20+n))
if o==0{goto b
}
h=o
k:i= *_i32(a,uint32(h))
if i==0{goto b
}
B= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(n)+uint32(_consts[109]))
p=h+C-4
D= *_i32(a,uint32(p))
j=B^D^p
q=8
if int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(j,q)==i{h=i
goto k
}
Fn11412(m,9034478)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:goto g
b:r=g+1
if r!=30{g=r
goto j
}
goto l
a:return
h:if e!=0{goto c
}
if d!=0{goto c
}
s=0
if f==s{t=s
goto m
}
c: *_i32(a,uint32(b)+232)=l
*_i32(a,uint32(b)+228)=k
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+220)=d
*_i32(a,uint32(b)+216)=f
t=1
m: *_i32(a,uint32(b))=t
goto i
}
func Fn11727(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,h,i,c,j,f,d,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F int32
var g,G,H,I,J,K,L,N,O,P,Q,R,S,T,U,V int64
var W,X int64
_=o
e=m.G0
b=e+ -64
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
c=e+ -56
g=0
j=m.G0
f=16
d=j-f
m.G0=d
k=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
*_u8(a,uint32(c))=uint8(k)
l=int32(*(*uint16)(unsafe.Add(a,_consts[111])))
*_u16(a,uint32(c)+1)=uint16(l)
G= *(*int64)(unsafe.Add(a,_consts[112]))
*_i64(a,uint32(c)+4)=G
n= *(*int32)(unsafe.Add(a,_consts[113]))
*_i32(a,uint32(c)+12)=n
H= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(c)+16)=H
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
o=Fn37733(m,26781864,d)
a=m.M
I=int64(*_i32(a,uint32(d)+8))
J= *_i64(a,uint32(d))
K= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(c)+32)=K
L= *(*int64)(unsafe.Add(a,_consts[116]))
*_i64(a,uint32(c)+40)=L
N= *(*int64)(unsafe.Add(a,_consts[117]))
*_i64(a,uint32(c)+48)=N
O= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(c)+24)=I+J*1000000000-O
m.G0=d+f
p=Fn13257(m,16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
r=int32(*_u8(a,uint32(b)+8))
Fn11552(m,l1,8852701,7,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(b)+9))
Fn11552(m,l1,9037322,9,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(b)+10))
Fn11552(m,l1,8794164,4,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
P=int64(*_i32(a,uint32(b)+12))
Fn11550(m,l1,8560748,4,P)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Q=int64(*_i32(a,uint32(b)+16))
Fn11550(m,l1,9039270,9,Q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
R=int64(*_i32(a,uint32(b)+20))
Fn11550(m,l1,9010310,9,R)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
S=int64(*_i32(a,uint32(b)+24))
Fn11550(m,l1,8870058,11,S)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
T=int64(*_i32(a,uint32(b)+28))
Fn11550(m,l1,8534607,5,T)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
U= *_i64(a,uint32(b)+32)
Fn11553(m,l1,8930248,16,base.F64_div(base.F64_convert_i64_u(U),float64(1e+09)))
a=m.M
C=m.ExcPending
if C!=0{goto a
}
V= *_i64(a,uint32(b)+40)
Fn11553(m,l1,8930134,14,base.F64_div(base.F64_convert_i64_u(V),float64(1e+09)))
a=m.M
D=m.ExcPending
if D!=0{goto a
}
W= *_i64(a,uint32(b)+48)
Fn11553(m,l1,8930118,15,base.F64_div(base.F64_convert_i64_u(W),float64(1e+09)))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
X= *_i64(a,uint32(b)+56)
Fn11553(m,l1,8930369,9,base.F64_div(base.F64_convert_i64_u(X),float64(1e+09)))
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:m.G0=b- -64
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn11739(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,v,w,x,y,f,g,z,h,d,i,b,A,B int32
var e,j,k,C,D,c,l,E,F,G,H,n,o,I,J,p int32
var K,q,L int32
var N,r int64
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+24)
x=Fn13257(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=x
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+20)
if g!=0{goto d
}
e:L=m.G0
m.G0=L+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:z= *_i32(a,uint32(f)+16)
h=0
d=0
i=g
b=z
f:A=int32(*_u8(a,uint32(f)+8))
if A&4!=0{goto g
}
B= *_i32(a,uint32(b)+24)
N= *_i64(a,uint32(b)+16)
e=B
j=d
r=N
k=b+32
h:C=int32(*_u8(a,uint32(b)+8))
switch C{case 0:goto a
default:c=b
case 10:goto i
}
j:l= *_i32(a,uint32(l0))
if e!=0{goto k
}
G=Fn13300(m,l,r,c)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
n=G
l:o=int32(*_u8(a,uint32(c)+9))
I=int32(*_u8(a,uint32(c)+8))
if I==7{goto m
}
if o&255==0{goto a
}
p= *_i32(a,uint32(c))
K= *_i32(a,uint32(p))
*_i32(a,uint32(p))=K+1
a:q=i-1
if q!=0{h=e
d=j
i=q
b=k
goto f
}
goto e
g:e=h
j=d+1
r=base.I64_extend_i32_u(d)
k=b+16
goto h
i:D= *_i32(a,uint32(b))
c=D+8
goto j
k:E=Fn13285(m,l,e,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
n=E
goto l
m:if o&255==0{goto a
}
Fn11739(m,n,c)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
goto a
}
func Fn11831(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,T,e,B,C,U,c,V,D,W,X,E,Y,Z,l,F int32
var d,n,aa,G,o,H,g,h,I,ab,ac,J,p,K,q,r int32
var ad,ae,af,ag,ah,ai,aj,i,ak,al,am,an,b,s,t,ao int32
var L,u,N,j,k,O,ap,aq,P,v,Q,w,x,ar,as,at int32
var au,av,aw,f int32
var R,ax,ay,y,az,S,aA,aB,z,aC int64
_,_,_,_=at,av,ax,aA
A=0
T=m.G0
e=T-16
m.G0=e
B= *_i32(a,uint32(l1))
C= *(*int32)(unsafe.Add(a,_consts[119]))
U= *(*int32)(unsafe.Add(a,_consts[120]))
c= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(c)+17))
D=base.B2i32(U&32768==A)&int32(uint32(V)>>2)
if D==A{goto k
}
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=c
E=Fn13284(m,C,B,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if E==0{l=0
goto e
}
Z= *_i32(a,uint32(E))
l=Z
e:if l==0{goto l
}
af=int32(*_u8(a,uint32(c)+16))
if af&8!=0{goto m
}
aj= *_i32(a,uint32(l1))
i=Fn13379(m,c,l2,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if i!=0{goto n
}
b= *_i32(a,uint32(l1))
s= *(*int32)(unsafe.Add(a,_consts[119]))
if D==0{goto o
}
av=Fn13309(m,s,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:f=0
b:m.G0=e+16
return f
k:W=Fn13306(m,C,l0,B)
a=m.M
X=m.ExcPending
if X==0{l=W
goto e
}
a:return 0
l:F= *(*int32)(unsafe.Add(a,_consts[119]))
d= *_i32(a,uint32(l1))
R= *_i64(a,uint32(d)+8)
if R==0{goto p
}
y=R
q:n= *_i32(a,uint32(F)+16)
aa= *_i32(a,uint32(F)+12)
G= *_i32(a,uint32(n+(aa|base.I32_wrap_i64(y))<<2))
if G== -1{goto r
}
o=G+n
H= *_i32(a,uint32(o)+24)
if H==d{q=o
goto g
}
g=o
h=H
s:az= *_i64(a,uint32(g)+16)
if az!=y{goto c
}
if h==0{goto c
}
I= *_i32(a,uint32(h)+16)
ab= *_i32(a,uint32(d)+16)
if I!=ab{goto c
}
ac=Fn37983(m,h+20,d+20,I)
a=m.M
if ac==0{q=g
goto g
}
c:J= *_i32(a,uint32(g)+12)
if J== -1{goto t
}
p=J+n
K= *_i32(a,uint32(p)+24)
if K!=d{g=p
h=K
goto s
}
q=p
g:r=q
h:ad= *_i32(a,uint32(r))
Fn11518(m,64,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto f
p:ax=Fn13772(m,d)
a=m.M
ay= *_i64(a,uint32(d)+8)
y=ay
goto q
r:r=0
goto h
t:r=0
goto h
m:ag=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if ag!=1{f=c
goto b
}
ah= *_i32(a,uint32(l1))
Fn13612(m,c,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=c
goto b
n:al=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if al!=1{f=i
goto b
}
am= *_i32(a,uint32(l1))
Fn13612(m,i,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f=i
goto b
o:S= *_i64(a,uint32(b)+8)
if S==0{goto u
}
z=S
v:t= *_i32(a,uint32(s)+16)
ao= *_i32(a,uint32(s)+12)
L= *_i32(a,uint32(t+(ao|base.I32_wrap_i64(z))<<2))
if L== -1{goto w
}
u=L+t
N= *_i32(a,uint32(u)+24)
if N==b{w=u
goto i
}
j=u
k=N
x:aC= *_i64(a,uint32(j)+16)
if aC!=z{goto d
}
if k==0{goto d
}
O= *_i32(a,uint32(k)+16)
ap= *_i32(a,uint32(b)+16)
if O!=ap{goto d
}
aq=Fn37983(m,k+20,b+20,O)
a=m.M
if aq==0{w=j
goto i
}
d:P= *_i32(a,uint32(j)+12)
if P== -1{goto y
}
v=P+t
Q= *_i32(a,uint32(v)+24)
if Q!=b{j=v
k=Q
goto x
}
w=v
i:x=w
j:ar= *(*int32)(unsafe.Add(a,_consts[119]))
as= *_i32(a,uint32(l1)+16)
at=Fn13306(m,ar,x,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto f
u:aA=Fn13772(m,b)
a=m.M
aB= *_i64(a,uint32(b)+8)
z=aB
goto v
w:x=0
goto j
y:x=0
goto j
}
func Fn12129(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,c,E,b,F,d,o,p,q,G,r,H,s,I,t,J int32
var K,j int32
var L,N,f,u,g,e,v,w,h,x,y,z,A,B,k,i int64
var C int64
var O,P,Q,R,l,n float64
_=I
D=m.G0
c=D-16
m.G0=c
E= *_i32(a,uint32(l1)+8)
b=l0+E
F= *_i32(a,uint32(l1)+4)
d=l0+F
o= *_i32(a,uint32(d)+8)
if o!=4{goto d
}
p= *_i32(a,uint32(b)+8)
if p==4{goto e
}
if p!=5{goto a
}
L= *_i64(a,uint32(d))
O= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(L)
n=O
b:G= *_i32(a,uint32(l1)+12)
r=l0+G
*_i32(a,uint32(r)+8)=5
*_f64(a,uint32(r))=base.F64_mul(l,n)
j=l1+28
c:m.G0=c+16
return j
a:J=Fn12127(m,l0,l1,d,b)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
j=J
goto c
e:f= *_i64(a,uint32(d))
u=63
g= *_i64(a,uint32(b))
e=32
v=int64(uint64(g)>>(uint(e)%64))
w=int64(uint64(f)>>(uint(e)%64))
h=4294967295
x=g&h
y=f&h
z=x*y
A=int64(uint64(z)>>(uint(e)%64))+x*w
B=y*v+A&h
*_i64(a,uint32(c)+8)=f*(g>>(uint(u)%64))+f>>(uint(u)%64)*g+v*w+int64(uint64(A)>>(uint(e)%64))+int64(uint64(B)>>(uint(e)%64))
*_i64(a,uint32(c))=z&h|B<<(uint(e)%64)
H= *_i32(a,uint32(l1)+12)
s=l0+H
k= *_i64(a,uint32(c)+8)
i= *_i64(a,uint32(c))
I=base.B2i32(k!=i>>63)
if k!=i>>63{goto g
}
t=4
h: *_i32(a,uint32(s)+8)=t
if k!=i>>63{goto i
}
C=i
j: *_i64(a,uint32(s))=C
j=l1+28
goto c
k:q= *_i32(a,uint32(b)+8)
if q!=5{goto l
}
Q= *_f64(a,uint32(d))
R= *_f64(a,uint32(b))
l=Q
n=R
goto b
d:if o==5{goto k
}
goto a
l:if q!=4{goto a
}
P= *_f64(a,uint32(d))
N= *_i64(a,uint32(b))
l=P
n=base.F64_convert_i64_s(N)
goto b
g:t=5
goto h
i:C=base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_s(f),base.F64_convert_i64_s(g)))
goto j
f:return 0
}
func Fn12216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,w,c,o,p,q,x,d,e,y,z,f,A,r,g,h int32
var i,s,t,u,j,v,k,B,C,D,E,F,G int32
var H,I,J,K int64
var L,N,O,P,l,n float64
b= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(l1)+4)
c=l0+w
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto g
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto h
}
I= *_i64(a,uint32(c))
J= *_i64(a,uint32(b))
if I!=J{goto a
}
b:G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=3
return l1+28
c:E=Fn12209(m,l0,l1,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto e
}
return E
a:D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=2
return l1+28
i:x=int32(*_u8(a,uint32(b)+8))
if x!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
y=int32(*_i8(a,uint32(d)+20))
if y<=57{goto j
}
k:f= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(e)+16)
if f!=A{goto a
}
r=20
g=0
if f==g{k=g
goto f
}
h=d+r
i=e+r
s=f
l:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto m
}
k=t-u
f:if k==0{goto b
}
goto a
d:if base.F64_eq(n,l)!=0{goto b
}
goto a
n:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto o
}
O= *_f64(a,uint32(c))
P= *_f64(a,uint32(b))
l=O
n=P
goto d
g:switch o-5{case 0:goto n
case 1:goto i
default:goto c
}
h:if p!=5{goto c
}
H= *_i64(a,uint32(c))
L= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(H)
n=L
goto d
o:if q!=4{goto c
}
N= *_f64(a,uint32(c))
K= *_i64(a,uint32(b))
l=N
n=base.F64_convert_i64_s(K)
goto d
p:B=Fn13716(m,d,e)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if B!=0{goto b
}
goto a
j:z=int32(*_i8(a,uint32(e)+20))
if z<58{goto p
}
goto k
m:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto l
}
k=g
goto f
e:return 0
}
func Fn12233(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,w,c,o,p,q,x,d,e,y,z,f,A,r,g,h int32
var i,s,t,u,j,v,k,B,C,D,E,F,G int32
var H,I,J,K int64
var L,N,O,P,l,n float64
b= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(l1)+4)
c=l0+w
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto g
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto h
}
I= *_i64(a,uint32(c))
J= *_i64(a,uint32(b))
if I==J{goto a
}
b:G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=3
return l1+28
c:E=Fn12226(m,l0,l1,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto e
}
return E
a:D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=2
return l1+28
i:x=int32(*_u8(a,uint32(b)+8))
if x!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
y=int32(*_i8(a,uint32(d)+20))
if y<=57{goto j
}
k:f= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(e)+16)
if f!=A{goto b
}
r=20
g=0
if f==g{k=g
goto f
}
h=d+r
i=e+r
s=f
l:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto m
}
k=t-u
f:if k!=0{goto b
}
goto a
d:if base.F64_ne(n,l)!=0{goto b
}
goto a
n:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto o
}
O= *_f64(a,uint32(c))
P= *_f64(a,uint32(b))
l=O
n=P
goto d
g:switch o-5{case 0:goto n
case 1:goto i
default:goto c
}
h:if p!=5{goto c
}
H= *_i64(a,uint32(c))
L= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(H)
n=L
goto d
o:if q!=4{goto c
}
N= *_f64(a,uint32(c))
K= *_i64(a,uint32(b))
l=N
n=base.F64_convert_i64_s(K)
goto d
p:B=Fn13716(m,d,e)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if B==0{goto b
}
goto a
j:z=int32(*_i8(a,uint32(e)+20))
if z<58{goto p
}
goto k
m:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto l
}
k=g
goto f
e:return 0
}
func Fn12343(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,i,j,b,t,e,k,u,v,w,c,x,y int32
var z,A,d,B,f,C,D,g,l,E,F,h,G,n,H,o int32
var I,J,K,L int32
_=z
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+8)
i=l0+s
j= *_i32(a,uint32(l1)+4)
b=l0+j
t=int32(*_u8(a,uint32(b)+8))
switch t{case 0:goto f
default:c=b
case 10:goto g
}
b:x= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(x<<2)+uint32(_consts[122]))
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,c,c,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=c
h:B=int32(*_u8(a,uint32(l1)+27))
if B==0{goto c
}
f= *_i32(a,uint32(d))
C= *_i32(a,uint32(d)+4)
D= *_i32(a,uint32(l1)+12)
g=l0+D
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=l
*_i32(a,uint32(g)+4)=C
*_i32(a,uint32(g))=f
if l&65280==0{goto c
}
E= *_i32(a,uint32(f))
*_i32(a,uint32(f))=E+1
c:F= *_i32(a,uint32(l1)+8)
h=l0+F
G=int32(*_u8(a,uint32(h)+9))
if G==0{goto d
}
n= *_i32(a,uint32(h))
H= *_i32(a,uint32(n))
o=H-1
*_i32(a,uint32(n))=o
if o!=0{goto d
}
I= *_i32(a,uint32(h))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:K= *_i32(a,uint32(l0))
L=m.G0
m.G0=L+32
return K+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,j,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+8)=1
c=b
goto b
g:e= *_i32(a,uint32(b))
k=e+8
u= *_i32(a,uint32(e)+24)
if u==0{c=k
goto b
}
Fn12339(m,e,i,l1,l0)
a=m.M
v=m.ExcPending
if v==0{d=k
goto h
}
a:return 0
}
func Fn12469(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,G,H,s,t,I,d,j,J,u,k,v,f,g,w,K int32
var L,x,l,y,n,h,N,O,e,P,o,Q,R,z,S,T int32
var U,c,i,V,A,W,X,B,C,D,p,Y,q,Z,aa,b int32
var E,ab int32
var F,ac int64
r=0
G= *_i32(a,uint32(l0)+40)
H= *_i32(a,uint32(l1)+12)
s= *_i32(a,uint32(G+H))
if s==r{goto f
}
c=s
g:i= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(c)+44)
A=i+V+3
W=int32(*_u8(a,uint32(c)))
if W!=1{goto h
}
D=A
i:p=D<<4
Y= *(*int32)(unsafe.Add(a,_consts[123]))
q= *(*int32)(unsafe.Add(a,_consts[124]))
if uint32(Y-q)<uint32(p){goto j
}
*(*int32)(unsafe.Add(a,_consts[124]))=q+p
b=q
E=r
k: *_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=E
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=c
ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(b)+32)=ab
return l1+28
f:t= *(*int32)(unsafe.Add(a,_consts[125]))
I= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(I)+16)
j= *_i32(a,uint32(t)+16)
J= *_i32(a,uint32(t)+12)
F= *_i64(a,uint32(d)+8)
u= *_i32(a,uint32(j+(J|base.I32_wrap_i64(F))<<2))
if u== -1{goto l
}
k=u+j
v= *_i32(a,uint32(k)+24)
if v==d{n=k
goto b
}
f=k
g=v
m:ac= *_i64(a,uint32(f)+16)
if ac!=F{goto a
}
if g==0{goto a
}
w= *_i32(a,uint32(g)+16)
K= *_i32(a,uint32(d)+16)
if w!=K{goto a
}
L=Fn37983(m,g+20,d+20,w)
a=m.M
if L==0{n=f
goto b
}
a:x= *_i32(a,uint32(f)+12)
if x== -1{goto n
}
l=x+j
y= *_i32(a,uint32(l)+24)
if y!=d{f=l
g=y
goto m
}
n=l
b:h=n
c:if h==0{goto o
}
e= *_i32(a,uint32(h))
P=int32(*_u8(a,uint32(e)))
if P!=2{goto d
}
o= *_i32(a,uint32(e)+36)
if o&1!=0{goto p
}
z=o
q:if z!=0{goto d
}
Fn12102(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
d:T= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(T+U))=e
c=e
goto g
l:h=0
goto c
n:h=0
goto c
o:N=Fn12470(m,l0,l1)
a=m.M
O=m.ExcPending
if O==0{return N
}
e:return 0
p:Q= *(*int32)(unsafe.Add(a,_consts[60]))
R= *_i32(a,uint32(Q+o))
z=R
goto q
h:X= *_i32(a,uint32(c)+60)
B= *_i32(a,uint32(c)+20)
if uint32(B)<uint32(i){goto r
}
C=i
s:D=X+A-C
goto i
r:C=B
goto s
j: *_i32(a,uint32(l0))=l1
Z=Fn12045(m,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto e
}
b=Z
E=262144
goto k
}
func Fn12530(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,f,o,i,p,d,q,r,s,t,g,j,u,e,v int32
var k,w,c,x,y,z,A,B,C,l,D,n,E,F,G int32
var H int64
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
b=l0+h
f=int32(*_u8(a,uint32(b)+8))
o=int32(*_u8(a,uint32(l1)+16))
if o&1!=0{goto d
}
if f==0{goto e
}
g=b
j=f
f:if j&255==10{goto g
}
e=g
h:v=int32(*_u8(a,uint32(e)+9))
if v==0{c=e
goto b
}
k= *_i32(a,uint32(e))
w= *_i32(a,uint32(k))
*_i32(a,uint32(k))=w+1
c=e
b:x= *_i32(a,uint32(l1)+12)
y= *_i32(a,uint32(l0+x))
z=Fn13301(m,y,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
Fn12079(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto c
}
l= *_i32(a,uint32(c))
D= *_i32(a,uint32(l))
n=D-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0))
return G+28
d:switch f{case 0:goto i
default:case 10:goto j
}
k:d=Fn11437(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
H= *_i64(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(d)+16)=r
*_i64(a,uint32(d)+8)=H
c=b
goto b
i: *_i32(a,uint32(b)+8)=1
goto k
j:i= *_i32(a,uint32(b))
p= *_i32(a,uint32(i))
*_i32(a,uint32(i))=p+1
c=b
goto b
a:return 0
e:Fn12090(m,h,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
g=28089048
j=t
goto f
g:u= *_i32(a,uint32(g))
e=u+8
goto h
}
func Fn12553(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,v,e,w,x,c,h,i,y,z,d,j,k,A int32
var l,B,C,f,D,b,n,o,E,F,G,H,I,p,J,K int32
var g,L,q,N,r,O,P,Q,R int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
e=l0+v
w=int32(*_u8(a,uint32(e)+8))
if w==12{goto e
}
c=e
f:h= *_i32(a,uint32(l1)+8)
i=l0+h
y=int32(*_u8(a,uint32(i)+8))
if y==0{goto g
}
d=i
h:j=int32(*_u8(a,uint32(c)+8))
if j!=8{goto i
}
l=c
j:B=int32(*_u8(a,uint32(d)+8))
if B==6{goto k
}
f=Fn13649(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if f==0{goto a
}
b=f
n=f
l:o= *_i32(a,uint32(l))
E= *_i32(a,uint32(o)+20)
F= *_i32(a,uint32(E)+44)
m.T0[F].(func(*base.Module,int32,int32,int32))(m,o,n,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if b==0{goto a
}
H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{goto a
}
I= *_i32(a,uint32(b))
p=I-1
*_i32(a,uint32(b))=p
if p!=0{goto a
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
a:K= *_i32(a,uint32(l1)+4)
g=l0+K
L=int32(*_u8(a,uint32(g)+9))
if L==0{goto c
}
q= *_i32(a,uint32(g))
N= *_i32(a,uint32(q))
r=N-1
*_i32(a,uint32(q))=r
if r!=0{goto c
}
O= *_i32(a,uint32(g))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:Q= *_i32(a,uint32(l0))
R=m.G0
m.G0=R+32
return Q+28
d:base.Wasm_trap_unreachable()
for{}
e:x= *_i32(a,uint32(e))
c=x
goto f
g:Fn12090(m,h,l0)
a=m.M
z=m.ExcPending
if z==0{d=28089048
goto h
}
b:return 0
i:if j!=10{goto a
}
k= *_i32(a,uint32(c))
A=int32(*_u8(a,uint32(k)+16))
if A!=8{goto a
}
l=k+8
goto j
k:C= *_i32(a,uint32(d))
b=0
n=C
goto l
}
func Fn12783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,y,z,b,k,f,h,l,A,d,i,n,j,B int32
var C,e,D,E,F,o,p,G,q,H,I,J,K,L,c,r int32
var N int32
var O,P,g,s,t,u int64
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
y=int32(*_u8(a,uint32(l1)+8))
if y==0{goto e
}
b=l1
f:k=int32(*_u8(a,uint32(l0)+8))
if k!=8{goto g
}
q= *_i32(a,uint32(l0))
H= *_i32(a,uint32(q)+20)
I= *_i32(a,uint32(H)+48)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,q,b,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c=base.B2i32(J!=0)
a:r=c
h:N=m.G0
m.G0=N+32
return r
d:base.Wasm_trap_unreachable()
for{}
e:Fn12086(m,l2)
a=m.M
z=m.ExcPending
if z==0{b=28089048
goto f
}
b:return 0
c:L= *_i32(a,uint32(l0))
s=int64(*_u32(a,uint32(L)+16))
if g<0{goto i
}
u=g
j:if uint64(u)<uint64(s){c=1
goto a
}
k:r=0
goto h
g:f=0
if k!=6{c=f
goto a
}
h=int32(*_u8(a,uint32(b)+8))
if h!=4{goto l
}
p=b
m:O= *_i64(a,uint32(p))
g=O
goto c
n:P=Fn13641(m,d,1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
g=P
goto c
l:if h==10{goto o
}
d=b
i=h
p:n=i&255
if 6<=uint32(n){goto q
}
o=i
r:if o&255!=4{goto n
}
p=d
goto m
o:l= *_i32(a,uint32(b))
A=int32(*_u8(a,uint32(l)+16))
d=l+8
i=A
goto p
q:if n!=6{c=f
goto a
}
j= *_i32(a,uint32(d))
B=int32(*_i8(a,uint32(j)+20))
if 57<B{c=f
goto a
}
C= *_i32(a,uint32(j)+16)
e=0
D=Fn13637(m,j+20,C,e,e,e,e,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=4{c=f
goto a
}
F=int32(*_u8(a,uint32(d)+8))
o=F
goto r
i:t=g+s
if t<0{goto k
}
u=t
goto j
}
func Fn12910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,d,B,e,g,j,C,c,k,l,n,D,o,p,E,F int32
var G,q,b,H,I,r,J,h,K,s,L,t,N,O,P,u int32
var Q,v,R,S,f,T,U,w,V,i,W,x,X,y,Y,Z int32
var aa,z int32
A=m.G0
d=A-16
m.G0=d
*_i32(a,uint32(l0))=l1
B= *_i32(a,uint32(l1)+4)
e=l0+B
g=int32(*_u8(a,uint32(e)+8))
if g==8{u=e
goto c
}
if g==10{goto f
}
c=e
k=g
g:if k&255==8{u=c
goto c
}
l=int32(*_u8(a,uint32(c)+8))
if l==10{goto h
}
o=c
p=l
i:switch p&255-2{case 0:goto j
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
default:q=8793884
}
y:b=q
a: *_i32(a,uint32(d))=b
Fn13878(m,8615657,d)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l1)+12)
r=0
*_i32(a,uint32(l0+I)+8)=r
J= *_i32(a,uint32(l1)+4)
h=l0+J
K=int32(*_u8(a,uint32(h)+9))
if K==r{goto d
}
s= *_i32(a,uint32(h))
L= *_i32(a,uint32(s))
t=L-1
*_i32(a,uint32(s))=t
if t!=0{goto d
}
N= *_i32(a,uint32(h))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
d:P= *_i32(a,uint32(l0))
z=P
z:m.G0=d+16
return z
c:Q= *_i32(a,uint32(l1)+12)
v=l0+Q
R= *_i32(a,uint32(u))
S= *_i32(a,uint32(R)+16)
f= *_i32(a,uint32(S)+4)
*_i32(a,uint32(v))=f
T=int32(*_u8(a,uint32(f)+4))
if T&64!=0{goto A
}
U= *_i32(a,uint32(f))
*_i32(a,uint32(f))=U+1
w=262
B: *_i32(a,uint32(v)+8)=w
V= *_i32(a,uint32(l1)+4)
i=l0+V
W=int32(*_u8(a,uint32(i)+9))
if W==0{goto e
}
x= *_i32(a,uint32(i))
X= *_i32(a,uint32(x))
y=X-1
*_i32(a,uint32(x))=y
if y!=0{goto e
}
Y= *_i32(a,uint32(i))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
e:aa= *_i32(a,uint32(l0))
z=aa+28
goto z
f:j= *_i32(a,uint32(e))
C=int32(*_u8(a,uint32(j)+16))
c=j+8
k=C
goto g
w:q=8787396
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
p:E= *_i32(a,uint32(o))
F= *_i32(a,uint32(E)+16)
G= *_i32(a,uint32(F)+4)
b=G+20
goto a
h:n= *_i32(a,uint32(c))
D=int32(*_u8(a,uint32(n)+16))
o=n+8
p=D
goto i
b:return 0
A:w=6
goto B
}
func Fn13170(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var p,b,c,q,g,r,h,s,t,u,v,w,i,x,j,y int32
var z,A,B,k,C,l,D int32
var E,e,f,n,o,d int64
_,_=t,y
p=m.G0
b=p-48
m.G0=b
E= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+32)=E
c=Fn11835(m,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(r)+4)
s=int32(*_u8(a,uint32(l1)+24))
if s&1==0{goto d
}
y=Fn11837(m,g,b+44,b+40,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+16)=h
A= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+24)=c
Fn13878(m,8883029,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=int64(-9223372036854775807-1)
k= *_i32(a,uint32(c)+4)
if k&64!=0{d=f
goto b
}
C= *_i32(a,uint32(c))
l=C-1
*_i32(a,uint32(c))=l
if l!=0{d=f
goto b
}
if k&128!=0{o=f
goto c
}
n=f
e:Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=n
b:m.G0=b+48
return d
a:return 0
c:Fn38023(m,c)
a=m.M
d=o
goto b
d:t=Fn11837(m,g,b+44,b+40,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b))=h
v= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b)+8)=c
Fn13878(m,8882869,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=9223372036854775807
i= *_i32(a,uint32(c)+4)
if i&64!=0{d=e
goto b
}
x= *_i32(a,uint32(c))
j=x-1
*_i32(a,uint32(c))=j
if j!=0{d=e
goto b
}
if i&128==0{n=e
goto e
}
o=e
goto c
}
func Fn13359(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,Q,R,f,S,r,s,T,t,u,e,v,U,V,w,b int32
var d,W,x,y,z,h,i,A,X,B,Y,C,j,D,k,l int32
var Z,aa,E,c,ab,F,G,H,n,o,I,ac,J,ad,K,p int32
var L,q,N,ae,g,af,ag,O int32
var ah int64
_=af
P=m.G0
Q=m.G4
if P-Q<65536{goto i
}
R=m.G0
f=R-16
m.G0=f
S=int32(*_u8(a,uint32(l1)+6))
if S&64!=0{goto j
}
t=l1
u=l1+8
k:e=t
l:v= *_i32(a,uint32(e+4))
if v&4194304!=0{goto m
}
if v&16777216==0{goto d
}
V= *(*int32)(unsafe.Add(a,_consts[53]))
w= *_i32(a,uint32(V)+264)
b= *_i32(a,uint32(w)+16)
d= *_i32(a,uint32(e))
W= *_i32(a,uint32(d)+16)
if b!=W{goto a
}
x=20
y=d+x
z=w+x
if y==z{goto n
}
if b==0{goto e
}
h=y
i=z
A=b
o:X=int32(*_u8(a,uint32(h)))
B=int32(*_u8(a,uint32(X)+uint32(_consts[127])))
Y=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(Y)+uint32(_consts[127])))
if B==C{goto p
}
k=B-C
f:if k!=0{goto a
}
l= *_i32(a,uint32(l0)+8)
if l==0{goto a
}
Z=int32(*_u8(a,uint32(l0)+18))
if Z&2!=0{N=l
goto g
}
g=l
b:af=Fn13355(m,l0,g,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto q
}
d:O=e+8
if uint32(O)<uint32(u){e=O
goto l
}
m.G0=f+16
return
i:base.Wasm_trap_unreachable()
for{}
j:r= *_i32(a,uint32(l1))
s=r+4
T= *_i32(a,uint32(r))
t=s
u=s+T<<3
goto k
m:ah= *_i64(a,uint32(e))
*_i64(a,uint32(f)+8)=ah
Fn13359(m,l0,f+8)
a=m.M
U=m.ExcPending
if U==0{goto d
}
q:return
g:ae= *_i32(a,uint32(N)+4)
g=ae
goto b
a:aa= *(*int32)(unsafe.Add(a,_consts[53]))
E= *_i32(a,uint32(aa)+260)
c= *_i32(a,uint32(E)+16)
ab= *_i32(a,uint32(d)+16)
if c!=ab{g=d
goto b
}
F=20
G=d+F
H=E+F
if G==H{goto r
}
if c==0{goto c
}
n=G
o=H
I=c
s:ac=int32(*_u8(a,uint32(n)))
J=int32(*_u8(a,uint32(ac)+uint32(_consts[127])))
ad=int32(*_u8(a,uint32(o)))
K=int32(*_u8(a,uint32(ad)+uint32(_consts[127])))
if J==K{goto t
}
q=J-K
h:if q!=0{g=d
goto b
}
N=l0
goto g
n:k=0
goto f
e:k=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto f
p:j=1
D=A-j
if D!=0{h=h+j
i=i+j
A=D
goto o
}
goto e
r:q=0
goto h
c:q=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto h
t:p=1
L=I-p
if L!=0{n=n+p
o=o+p
I=L
goto s
}
goto c
goto c
}
func Fn13385(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,d,r,s,t,u,c,v,w,x,f,g,y,R,z,S int32
var A,h,B,i,T,U,b,C,D,V,E,F,G,j,k,H int32
var W,I,X,J,l,K,n,Y,L,e,Z,N,aa,ab,O,o int32
var ac,p,ad,q,ae,af,P,ag,ah int32
_=ag
Q=m.G0
d=Q-16
m.G0=d
r= *(*int32)(unsafe.Add(a,_consts[128]))
if r==0{goto a
}
if l0==r{goto a
}
s= *_i32(a,uint32(l1)+16)
t= *(*int32)(unsafe.Add(a,_consts[53]))
u= *_i32(a,uint32(t)+260)
c= *_i32(a,uint32(u)+16)
if s==c{goto g
}
b=s
C=t
h:D= *_i32(a,uint32(C)+264)
V= *_i32(a,uint32(D)+16)
if V==b{goto i
}
j:Y=int32(*_u8(a,uint32(l0)))
if Y==1{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[128]))
e= *_i32(a,uint32(L)+220)
Z= *_i32(a,uint32(l0)+16)
N=136
if Z&N!=N{goto k
}
if e==0{goto l
}
P=e
m: *_i32(a,uint32(d)+8)=13
*_i32(a,uint32(d))=l0
ag=Fn13284(m,P,l1,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
a:m.G0=d+16
return
g:v=20
w=l1+v
x=u+v
if w==x{goto n
}
if c==0{goto c
}
f=w
g=x
y=c
o:R=int32(*_u8(a,uint32(f)))
z=int32(*_u8(a,uint32(R)+uint32(_consts[127])))
S=int32(*_u8(a,uint32(g)))
A=int32(*_u8(a,uint32(S)+uint32(_consts[127])))
if z==A{goto p
}
i=z-A
d:if i==0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[53]))
U= *_i32(a,uint32(l1)+16)
b=U
C=T
goto h
n:i=0
goto d
c:i=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto d
p:h=1
B=y-h
if B!=0{f=f+h
g=g+h
y=B
goto o
}
goto c
i:E=20
F=l1+E
G=D+E
if F==G{goto q
}
if b==0{goto e
}
j=F
k=G
H=b
r:W=int32(*_u8(a,uint32(j)))
I=int32(*_u8(a,uint32(W)+uint32(_consts[127])))
X=int32(*_u8(a,uint32(k)))
J=int32(*_u8(a,uint32(X)+uint32(_consts[127])))
if I==J{goto s
}
n=I-J
f:if n==0{goto a
}
goto j
q:n=0
goto f
e:n=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto f
s:l=1
K=H-l
if K!=0{j=j+l
k=k+l
H=K
goto r
}
goto e
k:if e!=0{goto t
}
o=L
u: *(*int32)(unsafe.Add(a,_consts[128]))=0
ac= *_i32(a,uint32(o)+16)
*_i32(a,uint32(o)+16)=ac& -8388609
goto a
t:Fn13313(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
Fn11459(m,e)
a=m.M
ab=m.ExcPending
if ab==0{O= *(*int32)(unsafe.Add(a,_consts[128]))
*_i32(a,uint32(O)+220)=0
o=O
goto u
}
b:return
l:p=Fn11440(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
q=0
Fn13253(m,p,q,q,q)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[128]))
*_i32(a,uint32(af)+220)=p
P=p
goto m
}
func Fn13506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,l,e,n,o,O,P,aO,aP,aQ,Q,aR,R,S,T int32
var U,p,V,aS,W,f,aT,q,r,s,X,Y,aU,aV,aW,Z int32
var aX,t,aa,ab,ac,ad,aY,u,ae,aZ,a0,v,g,w,x,af int32
var ag,a1,a2,a3,ah,a4,ai,aj,ak,al,y,am,a5,an,h,a6 int32
var z,A,B,ao,ap,a7,a8,a9,aq,ba,C,ar,as,at,au,bb int32
var D,av,bc,k,aw,bd,be,E,i,F,G,ax,ay,bf,bg,bh int32
var az,bi,aA,aB,aC,aD,H,aE,bj,aF,j,bk,I,J,K,aG int32
var aH,bl,bm,bn,aI,bo,L,aJ,aK,aL,aM,bp,N,aN,bq,c int32
d=m.G0
b=d+ -64
m.G0=b
if l0==0{goto p
}
a0=int32(*_u8(a,uint32(l0)+8))
if a0!=9{goto q
}
k= *_i32(a,uint32(l0))
if k==0{goto f
}
aw= *_i32(a,uint32(k)+16)
if aw==l2{goto r
}
if l3!=aw{goto f
}
be= *_i32(a,uint32(k)+20)
c=be
a:m.G0=b- -64
return c
p:l=0
if l1==l{c=l
goto a
}
e=d+ -4
n= *(*int32)(unsafe.Add(a,_consts[61]))
if n==0{goto s
}
o= *_i32(a,uint32(n)+12)
O=int32(*_u8(a,uint32(o)))
if O!=1{goto t
}
U=o
u:p= *_i32(a,uint32(U)+12)
if e!=0{goto v
}
w:if p==0{goto x
}
aS= *_i32(a,uint32(p)+4)
f=aS+20
b:aT= *_i32(a,uint32(b)+60)
q=0
r= *(*int32)(unsafe.Add(a,_consts[61]))
if r==q{u=q
goto g
}
s= *_i32(a,uint32(r)+12)
X=int32(*_u8(a,uint32(s)))
if X==1{ad=s
goto h
}
Y= *_i32(a,uint32(r))
aU=int32(*_u8(a,uint32(Y)+24))
if aU&252==204{goto y
}
t=s
aa=X
z:switch aa-1{case 0:ad=t
goto h
case 1:goto A
default:u=q
}
g:ae=u
B: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+4)=aT
*_i32(a,uint32(b))=f
Fn13878(m,9068165,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto e
}
c=l
goto a
i:W=9844351
*_i32(a,uint32(e))=W
f=W
goto b
s:if e!=0{goto i
}
f=9844351
goto b
C:if e!=0{goto i
}
f=9844351
goto b
t:P= *_i32(a,uint32(n))
aO=int32(*_u8(a,uint32(P)+24))
if aO&252==204{goto D
}
R=o
S=O
E:T=1
if uint32(T)<uint32((S-T)&255){goto C
}
U=R
goto u
D:aP= *(*int32)(unsafe.Add(a,_consts[129]))
aQ= *_i32(a,uint32(P)+16)
Q= *_i32(a,uint32(aP+aQ<<2))
aR=int32(*_u8(a,uint32(Q)))
R=Q
S=aR
goto E
v:if p!=0{goto F
}
V=9844351
G: *_i32(a,uint32(e))=V
goto w
F:V=9362338
goto G
x:f=9844351
goto b
h:aY= *_i32(a,uint32(ad)+8)
u=aY+20
goto g
A:ab= *_i32(a,uint32(t)+8)
if ab!=0{goto H
}
ac=8749315
I:ae=ac
goto B
y:aV= *(*int32)(unsafe.Add(a,_consts[129]))
aW= *_i32(a,uint32(Y)+16)
Z= *_i32(a,uint32(aV+aW<<2))
aX=int32(*_u8(a,uint32(Z)))
t=Z
aa=aX
goto z
H:ac=ab+20
goto I
e:return 0
q:v=0
if l1==v{c=v
goto a
}
g=d+ -4
w= *(*int32)(unsafe.Add(a,_consts[61]))
if w==0{goto J
}
x= *_i32(a,uint32(w)+12)
af=int32(*_u8(a,uint32(x)))
if af!=1{goto K
}
al=x
L:y= *_i32(a,uint32(al)+12)
if g!=0{goto M
}
N:if y==0{goto O
}
a5= *_i32(a,uint32(y)+4)
h=a5+20
c:a6= *_i32(a,uint32(b)+60)
z=0
A= *(*int32)(unsafe.Add(a,_consts[61]))
if A==z{D=z
goto j
}
B= *_i32(a,uint32(A)+12)
ao=int32(*_u8(a,uint32(B)))
if ao==1{au=B
goto k
}
ap= *_i32(a,uint32(A))
a7=int32(*_u8(a,uint32(ap)+24))
if a7&252==204{goto P
}
C=B
ar=ao
Q:switch ar-1{case 0:au=C
goto k
case 1:goto R
default:D=z
}
j:av=D
S: *_i32(a,uint32(b)+44)=l1
*_i32(a,uint32(b)+40)=av
*_i32(a,uint32(b)+36)=a6
*_i32(a,uint32(b)+32)=h
Fn13878(m,8987027,d+-32)
a=m.M
bc=m.ExcPending
if bc!=0{goto e
}
c=v
goto a
l:an=9844351
*_i32(a,uint32(g))=an
h=an
goto c
J:if g!=0{goto l
}
h=9844351
goto c
T:if g!=0{goto l
}
h=9844351
goto c
K:ag= *_i32(a,uint32(w))
a1=int32(*_u8(a,uint32(ag)+24))
if a1&252==204{goto U
}
ai=x
aj=af
V:ak=1
if uint32(ak)<uint32((aj-ak)&255){goto T
}
al=ai
goto L
U:a2= *(*int32)(unsafe.Add(a,_consts[129]))
a3= *_i32(a,uint32(ag)+16)
ah= *_i32(a,uint32(a2+a3<<2))
a4=int32(*_u8(a,uint32(ah)))
ai=ah
aj=a4
goto V
M:if y!=0{goto W
}
am=9844351
X: *_i32(a,uint32(g))=am
goto N
W:am=9362338
goto X
O:h=9844351
goto c
k:bb= *_i32(a,uint32(au)+8)
D=bb+20
goto j
R:as= *_i32(a,uint32(C)+8)
if as!=0{goto Y
}
at=8749315
Z:av=at
goto S
P:a8= *(*int32)(unsafe.Add(a,_consts[129]))
a9= *_i32(a,uint32(ap)+16)
aq= *_i32(a,uint32(a8+a9<<2))
ba=int32(*_u8(a,uint32(aq)))
C=aq
ar=ba
goto Q
Y:at=as+20
goto Z
f:E=0
if l1==E{c=E
goto a
}
i=d+ -4
F= *(*int32)(unsafe.Add(a,_consts[61]))
if F==0{goto aa
}
G= *_i32(a,uint32(F)+12)
ax=int32(*_u8(a,uint32(G)))
if ax!=1{goto ab
}
aD=G
ac:H= *_i32(a,uint32(aD)+12)
if i!=0{goto ad
}
ae:if H==0{goto af
}
bj= *_i32(a,uint32(H)+4)
j=bj+20
d:bk= *_i32(a,uint32(b)+60)
I=0
J= *(*int32)(unsafe.Add(a,_consts[61]))
if J==I{N=I
goto m
}
K= *_i32(a,uint32(J)+12)
aG=int32(*_u8(a,uint32(K)))
if aG==1{aM=K
goto n
}
aH= *_i32(a,uint32(J))
bl=int32(*_u8(a,uint32(aH)+24))
if bl&252==204{goto ag
}
L=K
aJ=aG
ah:switch aJ-1{case 0:aM=L
goto n
case 1:goto ai
default:N=I
}
m:aN=N
aj: *_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=aN
*_i32(a,uint32(b)+20)=bk
*_i32(a,uint32(b)+16)=j
Fn13878(m,8987082,d+-48)
a=m.M
bq=m.ExcPending
if bq!=0{goto e
}
c=E
goto a
r:bd= *_i32(a,uint32(k)+20)
c=bd
goto a
o:aF=9844351
*_i32(a,uint32(i))=aF
j=aF
goto d
aa:if i!=0{goto o
}
j=9844351
goto d
ak:if i!=0{goto o
}
j=9844351
goto d
ab:ay= *_i32(a,uint32(F))
bf=int32(*_u8(a,uint32(ay)+24))
if bf&252==204{goto al
}
aA=G
aB=ax
am:aC=1
if uint32(aC)<uint32((aB-aC)&255){goto ak
}
aD=aA
goto ac
al:bg= *(*int32)(unsafe.Add(a,_consts[129]))
bh= *_i32(a,uint32(ay)+16)
az= *_i32(a,uint32(bg+bh<<2))
bi=int32(*_u8(a,uint32(az)))
aA=az
aB=bi
goto am
ad:if H!=0{goto an
}
aE=9844351
ao: *_i32(a,uint32(i))=aE
goto ae
an:aE=9362338
goto ao
af:j=9844351
goto d
n:bp= *_i32(a,uint32(aM)+8)
N=bp+20
goto m
ai:aK= *_i32(a,uint32(L)+8)
if aK!=0{goto ap
}
aL=8749315
aq:aN=aL
goto aj
ag:bm= *(*int32)(unsafe.Add(a,_consts[129]))
bn= *_i32(a,uint32(aH)+16)
aI= *_i32(a,uint32(bm+bn<<2))
bo=int32(*_u8(a,uint32(aI)))
L=aI
aJ=bo
goto ah
ap:aL=aK+20
goto aq
}
func Fn13596(m*base.Module,l0 int32){a:=m.M
var o,p,q,b,r,f,s,t,u,v,g,w,h,x,c,d int32
var y,z,A,B,i,C,D,j,e,E,F,G,H,I,k,J int32
var l,K,L,N,O,n,P int32
_,_,_=F,H,L
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+4)
if b&15==1{goto b
}
if b&256!=0{goto c
}
*_i32(a,uint32(l0)+4)=b|256
r= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(r)+8)
if f==1284{goto e
}
f: *_i32(a,uint32(l0))=1
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
g=v-1
*_i32(a,uint32(l0))=g
h=g
g:if h!=0{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[130]))
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(x+c<<2))=l0|1
d= *_i32(a,uint32(l0)+4)
if d&512==0{goto h
}
i=d
i:C= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(C))
if 1024<=uint32(i){goto j
}
k:Fn11415(m,l0-D)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28089760
N= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=c
O= *(*int32)(unsafe.Add(a,_consts[130]))
n=1
*_i32(a,uint32(O+c<<2))=N<<(uint(n)%32)|n
b:P=m.G0
m.G0=P+32
return
d:base.Wasm_trap_unreachable()
for{}
c:w= *_i32(a,uint32(l0))
h=w
goto g
e:s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+232)
if t==0{goto c
}
goto f
a:return
h: *_i32(a,uint32(l0)+4)=d|512
*_i32(a,uint32(l0))=1
y= *_i32(a,uint32(l0)+20)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+4)
i=B
goto i
j:j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=j&1023
e=int32(uint32(j)>>10)&1048575
E= *(*int32)(unsafe.Add(a,_consts[132]))
if 524288<=uint32(E){goto l
}
F=28093216
G= *(*int32)(unsafe.Add(a,_consts[133]))
*(*int32)(unsafe.Add(a,_consts[133]))=e
H=28093232
I= *(*int32)(unsafe.Add(a,_consts[134]))
k=1
*(*int32)(unsafe.Add(a,_consts[134]))=I-k
J= *(*int32)(unsafe.Add(a,_consts[135]))
l=2
*_i32(a,uint32(J+e<<(uint(l)%32)))=G<<(uint(l)%32)|k
m:goto k
l:Fn13210(m,l0,e)
a=m.M
goto m
}
func Fn13690(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,c,j,k,d,e,l,n,f,o,p,q,r,s int32
var t,u,v,w,x,y,g int32
var z int64
h=m.G0
b=h-16
m.G0=b
i=int32(*_u8(a,uint32(l0)+8))
switch i-1{case 0,1:goto d
case 2:goto e
default:g=l0
case 5:goto f
case 7:goto g
case 8:goto h
}
i:m.G0=b+16
return g
a:g=l1
goto i
g: *_i32(a,uint32(l1)+8)=0
f= *_i32(a,uint32(l0))
o= *_i32(a,uint32(f)+20)
p= *_i32(a,uint32(o)+72)
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,19)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto j
}
k:x= *(*int32)(unsafe.Add(a,_consts[1]))
if x==0{goto l
}
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
goto a
h:n= *_i32(a,uint32(l0))
z= *_i64(a,uint32(n)+8)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=z
goto a
f:c= *_i32(a,uint32(l0))
j=int32(*_i8(a,uint32(c)+20))
if j<58{goto m
}
n: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
goto a
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
m:k= *_i32(a,uint32(c)+16)
d=0
e=Fn13637(m,c+20,k,l1,l1,1,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(l1)+8)=e
if e!=0{goto a
}
goto n
b:return 0
j:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+16)
u= *_i32(a,uint32(t)+4)
v= *(*int32)(unsafe.Add(a,_consts[136]))
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=u
Fn13870(m,2,8614725,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto k
l:y=int32(*_u8(a,uint32(l1)+8))
if y&254==4{goto a
}
goto c
goto c
}
func Fn13731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,z,g,A,l,B,c,b,C,D,E,h,n,o,F int32
var G,p,H,I,i,J,d,q,K,j,e,r,s,k,t,u int32
var f,L,N,v,w,O int32
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
m.G0=z-32
g= *_i32(a,uint32(l1))
A= *_i32(a,uint32(g)+12)
if uint32(A)<1073741824{c=g
goto b
}
l=Fn13494(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l!=0{c=l
goto b
}
w=0
e:O=m.G0
m.G0=O+32
return w
d:base.Wasm_trap_unreachable()
for{}
b:b=Fn11446(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13459(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(c))
h=1
*_i32(a,uint32(c))=E+h
n=0
*_u8(a,uint32(b)+80)=uint8(base.B2i32(l2!=n))
*_i32(a,uint32(b)+64)=23770228
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
o=Fn13730(m,c,h,h,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=o
G= *_i32(a,uint32(o)+24)
*_u8(a,uint32(b)+81)=uint8(base.B2i32(G==0))
p= *_i32(a,uint32(b)+48)
H= *_i32(a,uint32(p)+20)
I= *_i32(a,uint32(H)+56)
i=m.T0[I].(func(*base.Module,int32)int32)(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=0
*_u8(a,uint32(b)+104)=uint8(d)
q= *_i32(a,uint32(i)+20)
if q==d{f=d
goto c
}
K= *_i32(a,uint32(i)+16)
j=K+8
e=d
r=q<<5
f:s=int32(*_u8(a,uint32(j)))
if s!=0{goto g
}
k=e
h:t=32
u=r-t
if u!=0{j=j+t
e=k
r=u
goto f
}
f=k
c: *_i32(a,uint32(b)+108)=f
L=Fn13275(m,i,f)
a=m.M
N=m.ExcPending
if N==0{v=0
*_i32(a,uint32(b)+144)=v
*_i32(a,uint32(b)+128)=v
*_i32(a,uint32(b)+112)=L
w=b
goto e
}
a:return 0
g:if s!=12{f=e
goto c
}
k=e+1
goto h
}
func Fn13961(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,i,j,k,u,v,w,b,c,l,n,o,x,y,z int32
var e,h,p,q,r,A,B,C,s,D,t,f int32
_=D
g=0
if uint32(l1)<uint32(l2){goto b
}
c:f=1
a:return f
b:d=l1
d:i=int32(*_i8(a,uint32(d)))
j=i&255
if 0<=i{goto e
}
k=d+4
if uint32(l2)<=uint32(k){goto f
}
u=int32(*_u8(a,uint32(d)+3))
v=int32(*_u8(a,uint32(d)+1))
w=int32(*_u8(a,uint32(d)+2))
b=u|(j<<24&2130706432|v<<16|w<<8)
c=k
g:if uint32(l2)<=uint32(c){f=g
goto a
}
l=int32(*_i8(a,uint32(c)))
n=l&255
if 0<=l{goto h
}
o=c+4
if uint32(l2)<=uint32(o){f=g
goto a
}
x=int32(*_u8(a,uint32(c)+3))
y=int32(*_u8(a,uint32(c)+1))
z=int32(*_u8(a,uint32(c)+2))
e=o
h=x|(n<<24&2130706432|y<<16|z<<8)
i:p=b+h
if uint32(l2-e)<uint32(p){f=g
goto a
}
if 3<=uint32(b){goto j
}
s=b
k:D=Fn13962(m,l0+8268,s,e,b,b+e,h)
a=m.M
t=e+p
if uint32(t)<uint32(l2){d=t
goto d
}
goto c
e:b=j
c=d+1
goto g
f:return 0
h:e=c+1
h=n
goto i
j:q=e+b
r=2
A=int32(*_u8(a,uint32(q-r)))
B=int32(*_u8(a,uint32(q-1)))
C=int32(*_u8(a,uint32(e)+3))
s=b+A<<4+(B+C)<<(uint(r)%32)
goto k
}
func Fn14008(m*base.Module,l0 int32)int32{a:=m.M
var w,c,n,b,j,x,y,o,z,d,A,p,B,C,D,e int32
var E,q,F,G,H,f,I,r,J,K,L,g,N,s,O,P int32
var Q,h,R,t,S,T,U,i,V,u,W,X,k,Y,Z,v int32
var l int32
w=m.G0
c=w-16
m.G0=c
n=Fn37997(m,l0)
a=m.M
if uint32(n)<6{goto a
}
b=l0+n
j=b-6
x= *_i32(a,uint32(j))
y=int32(*_u16(a,uint32(j+4)))
if x^1482184792|(y^22616)!=0{goto a
}
o=100
c:z=m.G0
d=z-16
m.G0=d
d:A=Fn37754(m,d+12,4)
a=m.M
if A!=0{goto e
}
p= *_i32(a,uint32(d)+12)
if uint32(p)<4{goto d
}
m.G0=d+16
B=base.I32_rem_u_s(p,int32(62))
C=int32(*_u8(a,uint32(B)+uint32(_consts[137])))
*_u8(a,uint32(j))=uint8(C)
D=m.G0
e=D-16
m.G0=e
f:E=Fn37754(m,e+12,4)
a=m.M
if E!=0{goto g
}
q= *_i32(a,uint32(e)+12)
if uint32(q)<4{goto f
}
m.G0=e+16
F=base.I32_rem_u_s(q,int32(62))
G=int32(*_u8(a,uint32(F)+uint32(_consts[137])))
*_u8(a,uint32(b-5))=uint8(G)
H=m.G0
f=H-16
m.G0=f
h:I=Fn37754(m,f+12,4)
a=m.M
if I!=0{goto i
}
r= *_i32(a,uint32(f)+12)
if uint32(r)<4{goto h
}
m.G0=f+16
J=base.I32_rem_u_s(r,int32(62))
K=int32(*_u8(a,uint32(J)+uint32(_consts[137])))
*_u8(a,uint32(b-4))=uint8(K)
L=m.G0
g=L-16
m.G0=g
j:N=Fn37754(m,g+12,4)
a=m.M
if N!=0{goto k
}
s= *_i32(a,uint32(g)+12)
if uint32(s)<4{goto j
}
m.G0=g+16
O=base.I32_rem_u_s(s,int32(62))
P=int32(*_u8(a,uint32(O)+uint32(_consts[137])))
*_u8(a,uint32(b-3))=uint8(P)
Q=m.G0
h=Q-16
m.G0=h
l:R=Fn37754(m,h+12,4)
a=m.M
if R!=0{goto m
}
t= *_i32(a,uint32(h)+12)
if uint32(t)<4{goto l
}
m.G0=h+16
S=base.I32_rem_u_s(t,int32(62))
T=int32(*_u8(a,uint32(S)+uint32(_consts[137])))
*_u8(a,uint32(b-2))=uint8(T)
U=m.G0
i=U-16
m.G0=i
n:V=Fn37754(m,i+12,4)
a=m.M
if V!=0{goto o
}
u= *_i32(a,uint32(i)+12)
if uint32(u)<4{goto n
}
m.G0=i+16
W=base.I32_rem_u_s(u,int32(62))
X=int32(*_u8(a,uint32(W)+uint32(_consts[137])))
*_u8(a,uint32(b-1))=uint8(X)
*_i32(a,uint32(c))=384
k=Fn14064(m,l0,335564800,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto p
}
if 0<=k{l=k
goto b
}
Z= *(*int32)(unsafe.Add(a,_consts[9]))
if Z!=20{l=k
goto b
}
v=o-1
if v!=0{o=v
goto c
}
*(*int32)(unsafe.Add(a,_consts[9]))=20
q:l= -1
b:m.G0=c+16
return l
a: *(*int32)(unsafe.Add(a,_consts[9]))=28
goto q
e:base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
o:base.Wasm_trap_unreachable()
for{}
p:return 0
}
func Fn14262(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var f,d,g,a,h,i,b,e,j,k,l,n,o int32
if l1==0{goto c
}
f=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
d=base.I32_extend8_s(f)
if 0<=d{goto d
}
g=d+62
if uint32(g&255)<30{a=2
goto b
}
if d&-16== -32{a=3
goto b
}
if uint32((d+11)&255)<251{goto e
}
a=4
b:if l1==1{goto f
}
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if h&192!=128{goto g
}
i=int32(base.Ui32(int32(127))>>(uint(a)%32))&f
b=h&63|i<<6
switch a-3{case 0:goto h
case 1:goto i
default:}
a:if 30<=uint32(g&255){goto j
}
o=b
k: *(*int32)(unsafe.Add(c,uint32(l2)))=o
return a
c:return 0
d: *(*int32)(unsafe.Add(c,uint32(l2)))=f
return 1
e:return 0
f:return-1
g:return 0
h:if uint32(b)<32{goto l
}
if 13<uint32(i){goto a
}
if uint32(b)<=863{goto a
}
return 0
i:if 4294967040<=uint32(b-272){goto a
}
return 0
l:return 0
j:e=2
j=b
m:if l1==e{goto n
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(l0+e))))
if k&192!=128{goto o
}
l=k&63|j<<6
n=e+1
if a!=n{e=n
j=l
goto m
}
o=l
goto k
n:return-1
o:return 0
}
func Fn14277(m*base.Module,l0 int32){a:=m.M
var X,c,s,A,t,i,j,B,C,D,d,E,F,Y,u,G int32
var h,l,H,v,I,J,k,K,n,L,o,w,x,Z,f,aa int32
var N,ab,g,b,ac,O,P,ad,ae,af,ag,ah,Q,ai,aj,ak int32
var al,am,an,ao,e,p,ap,aq,q,R,S,ar,as,y,z,at int32
var r,T,U,au,V,W int32
_,_,_,_,_,_,_,_=ae,ag,ai,ak,aq,ar,at,au
X=m.G0
c=X-16
m.G0=c
s= *(*int32)(unsafe.Add(a,_consts[138]))
if 0<l0{goto f
}
g:h=s
l=l0
e:if 0<=l{b=h
goto b
}
if h<=0{b=h
goto b
}
H=h
v=l
h:I= *(*int32)(unsafe.Add(a,_consts[139]))
J= *(*int32)(unsafe.Add(a,_consts[140]))
k=H
i:if k<=0{g=k
goto c
}
K=3
n=k-1
if uint32(K)<=uint32(n){goto j
}
L=n
k:o=n
w=0
l:x=w+1
Z=Fn14262(m,o+J,w+(I+1-k),c+12)
a=m.M
if x==Z{f=o
goto m
}
if x!=L+1{o=o-1
w=x
goto l
}
f=n
m:aa=Fn14262(m,f+J,I-f,c+12)
a=m.M
if aa<=0{g=f
goto c
}
N= *_i32(a,uint32(c)+12)
if N<128{g=f
goto c
}
ab=Fn37843(m,N)
a=m.M
if ab==0{k=f
goto i
}
g=f
c:if-2<v{b=g
goto b
}
if 0<g{H=g
v=v+1
goto h
}
b=g
b:m.G0=c+16
ac= *(*int32)(unsafe.Add(a,_consts[138]))
if b==ac{goto n
}
am=int32(*(*uint8)(unsafe.Add(a,_consts[141])))
if am==1{goto o
}
Fn14256(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[138]))
if b<e{goto p
}
p=e
q:ap= *(*int32)(unsafe.Add(a,_consts[139]))
aq=base.B2i32(e<b)
if e<b{goto r
}
q=e
s:R=ap-q+1
if R!=0{goto t
}
u:ar=28158652
as= *(*int32)(unsafe.Add(a,_consts[139]))
if e<b{goto v
}
y=e-b
w:z=as-y
*(*int32)(unsafe.Add(a,_consts[139]))=z
at=28158648
r= *(*int32)(unsafe.Add(a,_consts[138]))
if r<p{goto x
}
T=p
y:if r<q{goto z
}
U=r-y
A: *(*int32)(unsafe.Add(a,_consts[138]))=U
au=28158656
V= *(*int32)(unsafe.Add(a,_consts[142]))
if V<z{goto B
}
W=z
C: *(*int32)(unsafe.Add(a,_consts[142]))=W
return
D:t=l0
i=s
j=A
E:B= *(*int32)(unsafe.Add(a,_consts[140]))
C=Fn14262(m,B+i,j-i,c+8)
a=m.M
if C<=0{goto F
}
D=C
G:d=D+i
H:if j<=d{goto d
}
E=Fn14262(m,d+B,j-d,c+8)
a=m.M
if E<=0{goto d
}
F= *_i32(a,uint32(c)+8)
if F<128{goto d
}
Y=Fn37843(m,F)
a=m.M
if Y==0{d=d+E
goto H
}
d:u=t-1
if t<2{h=d
l=u
goto e
}
G= *(*int32)(unsafe.Add(a,_consts[139]))
if d<G{t=u
i=d
j=G
goto E
}
h=d
l=u
goto e
f:A= *(*int32)(unsafe.Add(a,_consts[139]))
if s<A{goto D
}
goto g
F: *_i32(a,uint32(c)+8)= -1
D=base.B2i32(i!=j)
goto G
j:L=K
goto k
n:O= *(*int32)(unsafe.Add(a,_consts[143]))
P= *(*int32)(unsafe.Add(a,_consts[144]))
if P!=0{goto I
}
J:ag=Fn37926(m,O)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[145]))
ai=Fn37942(m,7,Q)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn37926(m,Q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return
I:ad= *(*int32)(unsafe.Add(a,_consts[146]))
ae=Fn37951(m,ad,1,P,O)
a=m.M
af=m.ExcPending
if af==0{*(*int32)(unsafe.Add(a,_consts[144]))=0
goto J
}
a:return
o:Fn14269(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return
p:p=b
goto q
r:q=b
goto s
t:S= *(*int32)(unsafe.Add(a,_consts[140]))
base.MemoryCopy(m,S+p,q+S,R)
goto u
v:y=b-e
goto w
x:T=r
goto y
z:U=T
goto A
B:W=V
goto C
}
func Fn14279(m*base.Module,l0 int32){a:=m.M
var n,f,g,o,h,d,p,i,j,q,r,s,t,u,e,b int32
var k,l,c,v,w,x,y,z,A,B,C int32
_,_=y,B
Fn14252(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[147]))=l0
*(*int32)(unsafe.Add(a,_consts[148]))=6
f=0
*(*int32)(unsafe.Add(a,_consts[149]))=f
*(*uint8)(unsafe.Add(a,_consts[150]))=uint8(f)
g= *(*int32)(unsafe.Add(a,_consts[151]))
o= *(*int32)(unsafe.Add(a,_consts[152]))
if o!=0{goto b
}
h=2
*(*int32)(unsafe.Add(a,_consts[152]))=h
d=Fn38025(m,g,h)
a=m.M
if d==0{goto c
}
*(*int32)(unsafe.Add(a,_consts[151]))=d
p= *(*int32)(unsafe.Add(a,_consts[149]))
i=d
j=p
d:q=0
*_u8(a,uint32(i+j))=uint8(q)
r= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[154]))=r
s= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[155]))=s
t= *(*int32)(unsafe.Add(a,_consts[156]))
Fn38023(m,t)
a=m.M
u= *(*int32)(unsafe.Add(a,_consts[140]))
e=1
b= *(*int32)(unsafe.Add(a,_consts[139]))
k=b+e
if uint32(k)<=uint32(e){goto e
}
l=k
f:c=Fn38022(m,l)
a=m.M
if c==0{goto g
}
if b!=0{goto h
}
i: *(*int32)(unsafe.Add(a,_consts[156]))=c
v=0
*_u8(a,uint32(b+c))=uint8(v)
w= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[157]))=w
return
a:return
g:A= *(*int32)(unsafe.Add(a,_consts[145]))
B=Fn37951(m,9722571,24,1,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:x= *(*int32)(unsafe.Add(a,_consts[145]))
y=Fn37951(m,9722571,24,1,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:i=g
j=0
goto d
e:l=e
goto f
h:base.MemoryCopy(m,c,u,b)
goto i
}
func Fn14556(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,r,b,s,t,u,v,w,x,y,z,A,n,B,C,D int32
var E,F,g,h,c,o,f,G,i,d,H,I,J,j,K,L int32
var k,e,N,O,P,Q,R,S,p,T,q,U int32
l=Fn14735(m,l0,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l!=0{goto i
}
j:q=0
Fn14607(m,l0,l1,q,602,q)
a=m.M
U=m.ExcPending
if U==0{return
}
a:return
i:b=l
k:s= *_i32(a,uint32(b)+28)
t= *_i32(a,uint32(l1)+28)
if s!=t{goto e
}
u= *_i32(a,uint32(b)+44)
switch u-5{case 0:goto l
case 1:goto m
default:}
e:if b==0{goto n
}
A= *_i32(a,uint32(b)+44)
n=base.B2i32(A==4)
o:if n!=0{goto p
}
h= *_i32(a,uint32(b)+44)
if 13<uint32(h){goto d
}
if int32(1)<<(uint(h)%32)&7948==0{goto q
}
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=i
if i==0{goto f
}
*_i32(a,uint32(i)+8)=b
g: *_i32(a,uint32(l1)+16)=b
r:e=1
c:if e!=0{goto b
}
N= *_i32(a,uint32(b)+28)
if N==0{goto s
}
Fn14607(m,l0,l1,b,601,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(R)+12)=1
Fn14541(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
b:p=Fn14735(m,l0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if p!=0{b=p
goto k
}
goto j
m:Fn14716(m,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
Fn14541(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
l:v= *_i32(a,uint32(l0)+108)
if v==0{goto e
}
Fn14607(m,l0,l1,b,562,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+44)=6
x= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(x)+12)=1
goto b
n:n=0
goto o
p:B= *_i32(a,uint32(l1)+12)
if B==0{goto t
}
u:D= *_i32(a,uint32(b)+36)
E= *_i32(a,uint32(b)+40)
if uint32(E)<=uint32(D){goto v
}
*_i32(a,uint32(b))=l1
g= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=g
if g!=0{goto w
}
*_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=b
goto b
t:Fn14543(m,l0,l1,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto u
v:Fn14716(m,l0,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
w: *_i32(a,uint32(g)+8)=b
*_i32(a,uint32(l1)+16)=b
goto b
h: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(c)+12)=b
goto r
x: *_i32(a,uint32(c)+16)=b
goto h
f: *_i32(a,uint32(l1)+12)=b
goto g
d:d=0
H= *_i32(a,uint32(b)+28)
if H==d{e=d
goto c
}
I=Fn14580(m,b)
a=m.M
if I==0{e=d
goto c
}
J=Fn14583(m,b)
a=m.M
if J==0{e=d
goto c
}
j= *_i32(a,uint32(b)+28)
if j!=0{goto y
}
z:L=int32(*_u8(a,uint32(j)+9))
if L&224==0{e=d
goto c
}
*_i32(a,uint32(b))=l1
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=k
if k==0{goto f
}
*_i32(a,uint32(k)+8)=b
goto g
q:if h!=13{goto d
}
c=l1
A:if c==0{goto d
}
o= *_i32(a,uint32(c))
if o!=0{c=o
goto A
}
f= *_i32(a,uint32(c)+12)
if f==0{goto x
}
G= *_i32(a,uint32(f)+44)
if G==13{goto d
}
*_i32(a,uint32(f)+4)=b
goto h
y:K= *_i32(a,uint32(j))
if K!=0{e=d
goto c
}
goto z
s:Fn14607(m,l0,l1,b,565,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
goto b
}
func Fn14576(m*base.Module,l0 int32){a:=m.M
var p,b,f,d,q,r,g,s,t,u,N,v,w,x,c,h int32
var i,j,y,z,k,A,B,l,n,C,D,o,E,F,G,H int32
var I,e,J,O,P,Q,K,R,S,T,U,L,V,W,X int32
p= *_i32(a,uint32(l0)+928)
if p!=0{goto c
}
d:return
c:b=p
e:f= *_i32(a,uint32(b)+28)
d= *_i32(a,uint32(b)+4)
q=int32(*_u8(a,uint32(d)))
if q!=0{goto f
}
v=0
g:w=l0+932+v<<2
x= *_i32(a,uint32(w))
if x==0{goto a
}
h=x
j=0
c=h
i=j
h:y= *_i32(a,uint32(c))
if y==0{goto a
}
z= *_i32(a,uint32(y)+4)
k=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(z)))
if k==A{goto i
}
F=k
G=A
j:if base.I32_extend8_s(G)<base.I32_extend8_s(F){goto k
}
H= -1
l:I=H
m:e= *_i32(a,uint32(c)+4)
if I==0{goto n
}
if e!=0{h=e
j=c
c=h
i=j
goto h
}
a:K= *_i32(a,uint32(l0)+uint32(_consts[158]))
R= *_i32(a,uint32(b)+4)
S= *_i32(a,uint32(K))
T= *_i32(a,uint32(S)+8)
m.T0[T].(func(*base.Module,int32,int32))(m,K,R)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
L= *_i32(a,uint32(l0)+uint32(_consts[158]))
V= *_i32(a,uint32(L))
W= *_i32(a,uint32(V)+8)
m.T0[W].(func(*base.Module,int32,int32))(m,L,b)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(l0)+928)=f
if f!=0{b=f
goto e
}
goto d
f:r=q
g=d+1
s=0
o:t=base.I32_extend8_s(r)+s*31
u=int32(*_u8(a,uint32(g)))
if u!=0{r=u
g=g+1
s=t
goto o
}
N=base.I32_rem_u_s(t,int32(178))
v=N
goto g
i:B=1
l=d+B
n=z+B
C=k
p:if C==0{goto q
}
D=int32(*_u8(a,uint32(n)))
o=int32(*_u8(a,uint32(l)))
E=1
if o==D{l=l+E
n=n+E
C=o
goto p
}
F=o
G=D
goto j
q:I=0
goto m
k:H=1
goto l
n:if i!=0{goto r
}
*_i32(a,uint32(w))=e
s:J= *_i32(a,uint32(l0)+uint32(_consts[158]))
O= *_i32(a,uint32(J))
P= *_i32(a,uint32(O)+8)
m.T0[P].(func(*base.Module,int32,int32))(m,J,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
r: *_i32(a,uint32(i)+4)=e
goto s
b:return
}
func Fn15025(m*base.Module,l0 int32)int32{a:=m.M
var q,e,r,s,t,u,v,w,x,f,y,z,A,B,g,h int32
var i,b,j,C,k,D,E,F,c,G,H,I,l,J,K,L int32
var N,O,P,n,Q,R,S,T,o,p,d int32
var U int64
_,_=t,L
if l0==0{goto e
}
q= *_i32(a,uint32(l0)+16)
if q==7247{goto f
}
j= -2
if l0==0{d=j
goto b
}
C= *_i32(a,uint32(l0)+16)
if C!=31153{d=j
goto b
}
k=0
U= *_i64(a,uint32(l0)+96)
if U==0{c=k
goto c
}
D=Fn15036(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!= -1{c=k
goto c
}
F= *_i32(a,uint32(l0)+104)
c=F
c:G=Fn15037(m,l0,4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto g
}
l=c
h:J= *_i32(a,uint32(l0)+28)
if J!=0{goto i
}
j:n=0
Fn15027(m,l0,n,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+24)
Fn38023(m,R)
a=m.M
S= *_i32(a,uint32(l0)+20)
T=Fn14042(m,S)
a=m.M
Fn38023(m,l0)
a=m.M
o= -1
if T==o{goto k
}
p=l
l:d=p
b:return d
e:return-2
f:e= -2
if l0==0{b=e
goto d
}
r= *_i32(a,uint32(l0)+16)
if r!=7247{b=e
goto d
}
s= *_i32(a,uint32(l0)+28)
if s!=0{goto m
}
n:x= *_i32(a,uint32(l0)+104)
f=0
Fn15027(m,l0,f,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+24)
Fn38023(m,z)
a=m.M
A= *_i32(a,uint32(l0)+20)
B=Fn14042(m,A)
a=m.M
Fn38023(m,l0)
a=m.M
g= -5
if x==g{goto o
}
h=0
p:if B!=0{goto q
}
i=h
r:b=i
d:return b
m:t=Fn15010(m,l0+112)
a=m.M
u=m.ExcPending
if u==0{v= *_i32(a,uint32(l0)+40)
Fn38023(m,v)
a=m.M
w= *_i32(a,uint32(l0)+36)
Fn38023(m,w)
a=m.M
goto n
}
a:return 0
o:h=g
goto p
q:i= -1
goto r
g:I= *_i32(a,uint32(l0)+104)
l=I
goto h
i:K= *_i32(a,uint32(l0)+44)
if K==0{goto s
}
t:P= *_i32(a,uint32(l0)+36)
Fn38023(m,P)
a=m.M
goto j
s:L=Fn14995(m,l0+112)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+40)
Fn38023(m,O)
a=m.M
goto t
k:p=o
goto l
}
func Fn15030(m*base.Module,l0 int32)int32{a:=m.M
var f,d,o,p,q,r,s,t,u,c,v,g,w,h,x,y int32
var e,i,j,k,z,b,A,l,B,n int32
f= *_i32(a,uint32(l0)+128)
d=0
d:o= *_i32(a,uint32(l0)+116)
if o!=0{goto c
}
p=Fn15032(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p== -1{goto e
}
s= *_i32(a,uint32(l0)+116)
if s!=0{goto c
}
t= *_i32(a,uint32(l0)+56)
if t!=0{b=d
goto a
}
Fn15027(m,l0,-5,8946018)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=d
a:A= *_i32(a,uint32(l0)+128)
l=f-A
*_i32(a,uint32(l0))=l
B= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l0)+4)=B-l
if b==1{goto f
}
if b!=0{goto g
}
n=0
h:return n
c:c=Fn15008(m,l0+112,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g= *_i32(a,uint32(l0)+128)
if uint32(g)<uint32(f){goto i
}
j:switch c+4{case 0:goto k
case 1:goto l
case 2,6:goto m
default:}
if g==0{b=c
goto a
}
if c!=1{d=c
goto d
}
b=c
goto a
b:return 0
e:r= *_i32(a,uint32(l0)+104)
b=r
goto a
i: *_i32(a,uint32(l0)+48)=0
goto j
l:y= *_i32(a,uint32(l0)+48)
if y==1{goto n
}
i= -3
j= *_i32(a,uint32(l0)+136)
if j!=0{goto o
}
k=8649223
p:Fn15027(m,l0,i,k)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=i
goto a
k:h= -4
Fn15027(m,l0,h,8402340)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=h
goto a
m:Fn15027(m,l0,-2,8474299)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=c
goto a
n: *_i32(a,uint32(l0)+72)=1
e=0
*_i32(a,uint32(l0)+116)=e
*_i32(a,uint32(l0)+52)=e
b=e
goto a
o:k=j
goto p
f: *_i64(a,uint32(l0)+48)=0
return 0
g:n= -1
goto h
}
func Fn15181(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,j,c,k,B,l,n,d,C,o,b,p,D,q,r,s int32
var t,E,F,u,v,w,x,f,g,G,h,e,H,I,y,J int32
var z,A,K int32
i=0
if l0==i{goto b
}
if l1==0{goto b
}
j= *_i32(a,uint32(l0)+4)
if j==0{goto b
}
c= *_i32(a,uint32(l0))
k=c+j*20
B= *_i32(a,uint32(c))
if B==0{goto e
}
l=c
f:n=l+20
if uint32(n)<uint32(k){goto g
}
d=c
h:C= *_i32(a,uint32(d))
if C!=0{l=d
goto f
}
o=d
i:b=o
p=i
j:D= *_i32(a,uint32(b))
if D==0{goto a
}
q= *_i32(a,uint32(b)+16)
if q==0{goto a
}
r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(b)+8)
t= *_i32(a,uint32(b)+12)
m.T0[l1].(func(*base.Module,int32,int32,int32,int32,int32))(m,q,l2,r,s,t)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
F= *_i32(a,uint32(b))
if F==0{goto a
}
u=s
v=t
w=r
k:x= *_i32(a,uint32(b)+16)
if x==0{goto a
}
f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b)+4)
if w!=g{goto l
}
h= *_i32(a,uint32(b)+12)
if f!=u{goto m
}
if h==v{goto a
}
e=h
d:m.T0[l1].(func(*base.Module,int32,int32,int32,int32,int32))(m,x,l2,g,f,e)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
I= *_i32(a,uint32(b))
if I!=0{u=f
v=e
w=g
goto k
}
a:y=b+20
if uint32(k)<=uint32(y){goto n
}
z=y
o:A=p+1
K= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(K){b=z
p=A
goto j
}
b:return
e:o=c
goto i
g:d=n
goto h
c:return
l:G= *_i32(a,uint32(b)+12)
e=G
goto d
m:e=h
goto d
n:J= *_i32(a,uint32(l0))
z=J
goto o
}
func Fn15210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var l,f,d,c,h,e,g,n,o,i,j,p,q,r,k,s int32
var a int32
l=m.G0
f=l-16
m.G0=f
d=int32(*(*int8)(unsafe.Add(b,uint32(l1)+1)))
if-65<d{goto b
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if uint32(c)<=223{goto d
}
h=int32(*(*int8)(unsafe.Add(b,uint32(l1)+2)))
if-65<h{goto b
}
if uint32(c)<=239{goto e
}
o=int32(*(*int8)(unsafe.Add(b,uint32(l1)+3)))
if-65<o{goto b
}
if c==240{goto f
}
i=4
if uint32(c)<244{a=i
goto a
}
if c!=244{goto b
}
if uint32(d)<4294967184{a=i
goto a
}
b:j=0
p= *(*int32)(unsafe.Add(b,uint32(l0)+36))
q=int32(*(*uint8)(unsafe.Add(b,uint32(p)+52)))
if q&32!=0{a=j
goto a
}
Fn15274(m,l0,81)
b=m.M
r=m.ExcPending
if r!=0{goto c
}
k= *(*int32)(unsafe.Add(b,uint32(l0)+36))
s= *(*int32)(unsafe.Add(b,uint32(k)+52))
*(*int32)(unsafe.Add(b,uint32(k)+52))=s|32
a=j
a:m.G0=f+16
return a
d:if uint32(c)<194{goto b
}
a=2
goto a
e:e=3
switch c-224{case 0:goto g
default:a=e
goto a
case 13:goto h
case 15:}
if d!= -65{a=e
goto a
}
if uint32(h)<4294967230{a=e
goto a
}
*(*int32)(unsafe.Add(b,uint32(f)))=l2
g=0
Fn15275(m,l0,1,9,3,g,g,g,g,8635152,f)
b=m.M
n=m.ExcPending
if n!=0{goto c
}
a=e
goto a
h:if 4294967199<uint32(d){goto b
}
a=e
goto a
g:if uint32(d)<4294967200{goto b
}
a=e
goto a
c:return 0
f:if uint32(d)<4294967184{goto b
}
a=4
goto a
}
func Fn15289(m*base.Module,l0 int32,l1 int32){c:=m.M
var s,t,d,u,v,e,w,x,y,j,a,k,l,n,o,p int32
var h,z,A,f,B,C,q,i,r,b,g,D int32
if l0==0{goto i
}
s= *(*int32)(unsafe.Add(c,uint32(l0)+36))
t=m.G0
d=t-32
m.G0=d
if l1==0{goto d
}
u= *(*int32)(unsafe.Add(c,uint32(l0)+512))
v= *(*int32)(unsafe.Add(c,uint32(l0)+516))
e=Fn15122(m,l1,1,u,v,d+28)
c=m.M
w=m.ExcPending
if w!=0{goto c
}
if e!=0{goto j
}
A= *(*int32)(unsafe.Add(c,uint32(d)+28))
f=Fn15287(m,s,A)
c=m.M
B=m.ExcPending
if B!=0{goto c
}
switch f-1524{case 0:goto k
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto e
case 19:i=2
goto f
default:}
if f==0{goto d
}
if f!=1500{goto e
}
k:C= *(*int32)(unsafe.Add(c,uint32(l0)+104))
if C!=0{goto l
}
q=1
m:i=q
f:switch f-1{case 0:goto n
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto o
case 3:goto p
case 4:goto q
case 5:r=8883099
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
switch f-1500{case 0:goto az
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
o:r=8965022
r:b=r
a:g=0
*(*int32)(unsafe.Add(c,uint32(d)+20))=g
*(*int32)(unsafe.Add(c,uint32(d)+16))=b
Fn15275(m,l0,8,f,i,g,g,g,g,9742251,d+16)
c=m.M
D=m.ExcPending
if D!=0{goto c
}
d:m.G0=d+32
return
i:return
c:return
j:x=base.B2i32(e!=32)
if x==0{goto bu
}
switch e-1{case 0:goto bv
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto bw
case 3:goto bx
case 4:goto by
case 5:j=8883099
goto bz
case 6:goto bA
case 7:goto bB
case 8:goto bC
case 17:goto bD
case 18:goto bE
case 19:goto bF
case 20:goto bG
case 22:goto bH
case 23:goto bI
case 24:goto bJ
case 31:goto bK
case 32:goto bL
case 33:goto bM
case 35,36:goto bN
case 37:goto bO
case 38:goto bP
case 42:goto bQ
case 43:goto bR
case 45:goto bS
case 47:goto bT
case 48:goto bU
case 49:goto bV
case 50:goto bW
case 51:goto bX
case 53:goto bY
case 54:goto bZ
case 55:goto b0
case 56:goto b1
case 58:goto b2
case 59:goto b3
case 60:goto b4
case 61:goto b5
case 63:goto b6
case 66:goto b7
case 68:goto b8
case 69:goto b9
case 70:goto ca
case 72:goto cb
case 73:goto cc
case 74:goto cd
case 77:goto ce
case 78:goto cf
case 79:goto cg
case 80:goto ch
case 81:goto ci
case 82:goto cj
case 83:goto ck
case 84:goto cl
case 85:goto cm
case 87:goto cn
case 88:goto co
case 91:goto cp
case 94:goto cq
case 95:goto cr
case 109:goto cs
case 113:goto ct
case 114:goto h
case 115:goto cu
case 116:goto cv
case 117:goto cw
default:}
switch e-1500{case 0:goto cx
case 1:goto cy
case 2:goto cz
case 3:goto cA
case 4:goto cB
case 5:goto cC
case 6:goto cD
case 7:goto cE
case 8:goto cF
case 9:goto cG
case 10:goto cH
case 11:goto cI
case 12:goto cJ
case 13:goto cK
case 14:goto cL
case 15:goto h
case 16:goto cM
case 17:goto cN
case 18:goto cO
case 19:goto cP
case 20:goto cQ
case 21:goto cR
case 22:goto cS
case 23:goto cT
case 24:goto cU
case 25:goto cV
case 26:goto cW
case 27:goto cX
case 28:goto cY
case 29:goto cZ
case 30:goto c0
case 31:goto c1
case 32:goto c2
case 33:goto c3
case 34:goto c4
case 35:goto c5
case 36:goto c6
case 37:goto c7
case 38:goto c8
case 39:goto c9
case 40:goto da
case 41:goto db
case 42:goto dc
case 43:goto dd
case 44:goto de
case 45:goto df
case 46:goto dg
case 47:goto dh
case 48:goto di
case 49:goto dj
case 50:goto dk
case 51:goto dl
case 52:goto dm
case 53:goto dn
case 54:goto do
case 55:goto dp
case 56:goto dq
case 57:goto dr
default:}
bw:j=8965022
bz:a=j
b:k= *(*int32)(unsafe.Add(c,uint32(l0)+32))
*(*int32)(unsafe.Add(c,uint32(d)+4))=l1
*(*int32)(unsafe.Add(c,uint32(d)))=a
if k!=0{goto ds
}
l=1
dt:n=3
if k!=0{goto du
}
o=n
dv:if e!=32{goto dw
}
p=o
dx:h=0
Fn15275(m,l0,l,e,p,l1,h,h,h,9740193,d)
c=m.M
z=m.ExcPending
if z!=0{goto c
}
goto d
bu:Fn15189(m,l0,32,9740642,l1,0)
c=m.M
y=m.ExcPending
if y!=0{goto c
}
goto d
dr:a=8787806
goto b
dq:a=8409473
goto b
dp:a=8901728
goto b
do:a=8901802
goto b
dn:a=8806164
goto b
dm:a=9045684
goto b
dl:a=9039155
goto b
dk:a=8512433
goto b
dj:a=8647886
goto b
di:a=8794115
goto b
dh:a=8452425
goto b
dg:a=8647964
goto b
df:a=8647644
goto b
de:a=8645848
goto b
dd:a=8396465
goto b
dc:a=8807967
goto b
db:a=8453898
goto b
da:a=8546509
goto b
c9:a=8808976
goto b
c8:a=8778283
goto b
c7:a=8959337
goto b
c6:a=8925436
goto b
c5:a=9027454
goto b
c4:a=8545182
goto b
c3:a=8730351
goto b
c2:a=9032687
goto b
c1:a=8394202
goto b
c0:a=8400999
goto b
cZ:a=9035292
goto b
cY:a=8992767
goto b
cX:a=8994910
goto b
cW:a=8954023
goto b
cV:a=8645244
goto b
cU:a=8400506
goto b
cT:a=8992791
goto b
cS:a=8778210
goto b
cR:a=8842196
goto b
cQ:a=8825046
goto b
cP:a=8572677
goto b
cO:a=8592207
goto b
cN:a=8401125
goto b
cM:a=8644837
goto b
cL:a=8796114
goto b
cK:a=8544986
goto b
cJ:a=8959873
goto b
cI:a=8545393
goto b
cH:a=8533453
goto b
cG:a=8646801
goto b
cF:a=9074315
goto b
cE:a=8586881
goto b
cD:a=9065352
goto b
cC:a=8398486
goto b
cB:a=8965354
goto b
cA:a=8638062
goto b
cz:a=8953029
goto b
cy:a=9067831
goto b
cx:a=8649245
goto b
bC:a=8661031
goto b
bK:a=8857146
goto b
cv:a=8396496
goto b
cu:a=8597662
goto b
h:a=8487519
goto b
ct:a=9074777
goto b
ch:a=8856671
goto b
cs:a=8842295
goto b
cr:a=8741849
goto b
cm:a=8807405
goto b
cl:a=9076110
goto b
by:a=8488001
goto b
bx:a=8394469
goto b
ce:a=9572346
goto b
cf:a=8938641
goto b
bL:a=9599145
goto b
bM:a=9581444
goto b
cd:a=9576886
goto b
cc:a=9002826
goto b
b4:a=9039574
goto b
bH:a=9577189
goto b
ci:a=8926623
goto b
b1:a=9038780
goto b
b0:a=9051539
goto b
b2:a=9048598
goto b
cq:a=9038396
goto b
b3:a=8507841
goto b
cw:a=8507981
goto b
cj:a=9038705
goto b
cb:a=9576873
goto b
bG:a=8507920
goto b
bZ:a=9038859
goto b
bY:a=9038897
goto b
b8:a=9038742
goto b
bX:a=9038819
goto b
bW:a=8730860
goto b
b7:a=8730820
goto b
bV:a=8730778
goto b
cp:a=9023870
goto b
ck:a=9051353
goto b
bU:a=8731552
goto b
bT:a=8913724
goto b
b6:a=8939402
goto b
bS:a=8937370
goto b
cg:a=9525911
goto b
ca:a=8845089
goto b
b9:a=8845402
goto b
b5:a=8482982
goto b
bR:a=9038962
goto b
bQ:a=9038932
goto b
bO:a=8580054
goto b
bP:a=9039038
goto b
cn:a=8507878
goto b
bN:a=9039009
goto b
co:a=8690002
goto b
bJ:a=9577214
goto b
bI:a=8938179
goto b
bF:a=8836639
goto b
bE:a=8836601
goto b
bD:a=8487946
goto b
bv:a=8647430
goto b
bB:a=8884539
goto b
bA:a=8883134
goto b
ds:l=5
goto dt
du:o=2
goto dv
dw:p=n
goto dx
e:i=3
goto f
l:q=2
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
func Fn15492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,b,t,u,d,e,v,f,g,w,h,i,x int32
var y,z,A,B,j,C,D,k,E,F,l,G,H,I,n,o int32
var J int32
var c int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *(*int32)(unsafe.Add(a,_consts[159]))
b=m.T0[s].(func(*base.Module,int32)int32)(m,56)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b!=0{goto e
}
n=0
f:o=n
g:J=m.G0
m.G0=J+32
return o
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=15
u= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+36)=u
d= *_i32(a,uint32(l0)+8)
if d!=0{goto h
}
i:f= *_i32(a,uint32(l0)+48)
if f!=0{goto j
}
k:h= *_i32(a,uint32(l0)+40)
if h!=0{goto l
}
m: *_i32(a,uint32(b)+44)=0
o=b
goto g
b:Fn15401(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+32)
A= *_i32(a,uint32(b)+40)
Fn15488(m,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j= *_i32(a,uint32(b)+8)
if j!=0{goto n
}
o:k= *_i32(a,uint32(b)+48)
if k!=0{goto p
}
q:l= *_i32(a,uint32(b)+52)
if l!=0{goto r
}
c:H= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=0
goto f
h:e=Fn15578(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{goto b
}
goto i
j:g=Fn15578(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+48)=g
if g==0{goto b
}
goto k
l:i=Fn15489(m,0,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+40)=i
if i==0{goto b
}
goto m
n:C= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[C].(func(*base.Module,int32))(m,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto o
p:E= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[E].(func(*base.Module,int32))(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto q
r:Fn15766(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
goto c
}
func Fn15496(m*base.Module,l0 int32){a:=m.M
var q,L,c,N,r,d,s,O,P,Q,R,S,b,t,e,u int32
var f,T,v,w,n,x,U,V,W,g,y,h,z,i,X,A int32
var B,o,C,Y,Z,aa,j,D,k,E,l,ab,F,G,p,H int32
var ac,ad,ae,af,ag,I,ah,ai,J,aj,ak,K,al,am,an,ao int32
if l0!=0{goto i
}
j:return
i:q= *_i32(a,uint32(l0)+32)
if q!=0{goto k
}
c=0
l:Fn15401(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r= *_i32(a,uint32(l0)+52)
if r!=0{goto m
}
n:b= *_i32(a,uint32(l0)+60)
if c!=0{goto o
}
if b!=0{goto p
}
q:I= *_i32(a,uint32(l0)+8)
if I!=0{goto r
}
s:J= *_i32(a,uint32(l0)+56)
if J==0{goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[aj].(func(*base.Module,int32))(m,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:K= *_i32(a,uint32(l0)+48)
if K!=0{goto t
}
c:an= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[an].(func(*base.Module,int32))(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto j
k:L= *_i32(a,uint32(q)+80)
c=L
goto l
a:return
m:d=r
u:s= *_i32(a,uint32(d))
O= *_i32(a,uint32(d)+4)
P= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[P].(func(*base.Module,int32))(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[R].(func(*base.Module,int32))(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s!=0{d=s
goto u
}
goto n
o:if b==0{goto d
}
t= -1
if b==0{n=t
goto e
}
e=c
v:if e==0{n=t
goto e
}
u= *_i32(a,uint32(e)+16)
if u!=0{goto w
}
x:w= *_i32(a,uint32(e)+20)
if w!=0{e=w
goto v
}
n=0
e:x=n
y:if x!=0{goto d
}
U= *_i32(a,uint32(l0)+60)
V= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:g= *_i32(a,uint32(l0)+8)
if g==0{goto f
}
y= -1
if g==0{o=y
goto g
}
h=c
z:if h==0{o=y
goto g
}
z= *_i32(a,uint32(h)+16)
if z!=0{goto A
}
B:B= *_i32(a,uint32(h)+20)
if B!=0{h=B
goto z
}
o=0
g:C=o
C:if C!=0{goto f
}
Y= *_i32(a,uint32(l0)+8)
Z= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[Z].(func(*base.Module,int32))(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f:j= *_i32(a,uint32(l0)+56)
if j==0{goto b
}
D= -1
if j==0{p=D
goto h
}
k=c
D:if k==0{p=D
goto h
}
E= *_i32(a,uint32(k)+16)
if E!=0{goto E
}
F:G= *_i32(a,uint32(k)+20)
if G!=0{k=G
goto D
}
p=0
h:H=p
G:if H!=0{goto b
}
ac= *_i32(a,uint32(l0)+56)
ad= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[ad].(func(*base.Module,int32))(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
w:f=u
H:if uint32(b)<uint32(f+20){goto I
}
T= *_i32(a,uint32(f)+4)
if!(uint32(T)<uint32(b)){x=1
goto y
}
I:v= *_i32(a,uint32(f))
if v!=0{f=v
goto H
}
goto x
A:i=z
J:if uint32(g)<uint32(i+20){goto K
}
X= *_i32(a,uint32(i)+4)
if!(uint32(X)<uint32(g)){C=1
goto C
}
K:A= *_i32(a,uint32(i))
if A!=0{i=A
goto J
}
goto B
E:l=E
L:if uint32(j)<uint32(l+20){goto M
}
ab= *_i32(a,uint32(l)+4)
if!(uint32(ab)<uint32(j)){H=1
goto G
}
M:F= *_i32(a,uint32(l))
if F!=0{l=F
goto L
}
goto F
p:af= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[af].(func(*base.Module,int32))(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto q
r:ah= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[ah].(func(*base.Module,int32))(m,I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto s
t:al= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[al].(func(*base.Module,int32))(m,K)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
goto c
}
func Fn15601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,n,u,f,o,p,q,F,v,w,g,x,h,r,i,j int32
var s,k,t,G,y,z,d,A,B,C,D,E,e,H,l,I int32
var J,b int32
a=0
if l0==a{b=a
goto a
}
if l1|l2<0{b=a
goto a
}
if 0<l1{goto d
}
h=l0
e:if l2<0{b=a
goto a
}
if l2!=0{goto f
}
e=0
g:H= *(*int32)(unsafe.Add(c,_consts[159]))
l=m.T0[H].(func(*base.Module,int32)int32)(m,e+1)
c=m.M
I=m.ExcPending
if I!=0{goto h
}
if l==0{b=a
goto a
}
if e!=0{goto i
}
j:J=0
*(*uint8)(unsafe.Add(c,uint32(e+l)))=uint8(J)
b=l
a:return b
d:n=l0
u=a
k:f=int32(*(*uint8)(unsafe.Add(c,uint32(n))))
if f==0{b=a
goto a
}
o=n+1
if 0<=base.I32_extend8_s(f){g=o
goto c
}
if f&64==0{g=o
goto c
}
p=o
q=f
l:F=int32(*(*uint8)(unsafe.Add(c,uint32(p))))
if F==0{b=a
goto a
}
v=1
w=p+v
if q&32!=0{p=w
q=q<<(uint(v)%32)
goto l
}
g=w
c:x=u+1
if x!=l1{n=g
u=x
goto k
}
h=g
goto e
f:r=l2
i=h
m:j=int32(*(*uint8)(unsafe.Add(c,uint32(i))))
if j==0{B=i
goto n
}
s=i+1
if 0<=base.I32_extend8_s(j){d=s
goto b
}
if j&64==0{d=s
goto b
}
k=s
t=j
o:G=int32(*(*uint8)(unsafe.Add(c,uint32(k))))
if G==0{d=k
goto b
}
y=1
z=k+y
if t&32!=0{k=z
t=t<<(uint(y)%32)
goto o
}
d=z
b:A=1
if A<r{r=r-A
i=d
goto m
}
B=d
n:C=B-h
D=0
if D<C{goto p
}
E=D
q:e=E
goto g
p:E=C
goto q
h:return 0
i:base.MemoryCopy(m,l,h,e)
goto j
}
func Fn15619(m*base.Module,l0 int32)int32{a:=m.M
var k,l,g,n,h,o,p,q,r,s,t,d,e,u,i,z int32
var b,c,f,v,w,A,B,j,x,y,C int32
if l0==0{goto d
}
k=int32(*_u8(a,uint32(l0)))
if k==0{goto a
}
l=1
g=l0+l
n=k
h=l
e:o=0
p=n&255
q=p-9
if 23<uint32(q){goto f
}
r=1
if r<<(uint(q)%32)&8388627==0{d=r
e=o
goto b
}
s=base.B2i32(h==0)&base.B2i32(p==32)
if s!=0{goto g
}
t=h
h:d=s
e=t
b:if d!=0{goto i
}
j:if d==0{goto a
}
if e!=0{goto a
}
return 0
d:return 0
a:i=Fn15578(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
b=l0
c=i
f=0
c:v=int32(*_u8(a,uint32(b)))
switch v{case 0:goto l
default:case 9,10,13,32:goto m
}
if f!=0{goto n
}
j=c
x=v
o: *_u8(a,uint32(j))=uint8(x)
y=1
b=b+y
c=j+y
f=0
goto c
f:d=1
e=o
goto b
g:t=1
goto h
i:u=int32(*_u8(a,uint32(g)))
if u&255!=0{g=g+1
n=u
h=e
goto e
}
goto j
k:return 0
l:C=0
*_u8(a,uint32(c))=uint8(C)
return i
m:if c!=i{goto p
}
w=f
q:b=b+1
f=w
goto c
p:w=1
goto q
n:A=32
*_u8(a,uint32(c))=uint8(A)
B=int32(*_u8(a,uint32(b)))
j=c+1
x=B
goto o
}
func Fn15754(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,r,h,d,b,s,i,t,u,f,j,v,e,c,k int32
var g,l,n,w,x,y,z,A,B,C,o,D,E int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
h= *_i32(a,uint32(l0)+56)
d= *_i32(a,uint32(h+l1<<2))
if d==0{goto a
}
b= *_i32(a,uint32(h+l2<<2))
if b==0{goto a
}
s= *_i32(a,uint32(b)+4)
if uint32(s-1)<2{goto a
}
i=2
*_i32(a,uint32(b)+4)=i
t= *_i32(a,uint32(b))
if t==i{goto e
}
f:u= *_i32(a,uint32(b)+24)
if u<=0{goto a
}
f=12
j=0
g:v= *_i32(a,uint32(b)+28)
e=v+f
c= *_i32(a,uint32(e-8))
if c<0{goto b
}
k= *_i32(a,uint32(e-4))
if k<0{goto h
}
g=k
i:l= *_i32(a,uint32(e-12))
if l==0{goto j
}
A= *_i32(a,uint32(l0)+56)
B= *_i32(a,uint32(A+c<<2))
Fn15753(m,l0,d,l,B,g,-1)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
b:o=j+1
D= *_i32(a,uint32(b)+24)
if o<D{f=f+20
j=o
goto g
}
a:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(d))=2
goto f
h:g=l3
goto i
j:if l1==c{goto b
}
n= *_i32(a,uint32(e))
if 0<=n{goto k
}
Fn15754(m,l0,l1,c,g)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto b
k:w= *_i32(a,uint32(l0)+56)
x= *_i32(a,uint32(w+c<<2))
Fn15753(m,l0,d,0,x,-1,n)
a=m.M
y=m.ExcPending
if y==0{goto b
}
c:return
}
func Fn16023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,p,I,v,w,J,K,x,y,L,z,d,N,O,A int32
var e,f,P,Q,B,k,l,C,R,q,S,T,g,r,U,V int32
var h,s,t,D,W,E,i,F,X,G,H,Y,Z,aa,n,ab int32
var u,ac,o,j int32
b=l0
c=l1
j:if b==0{goto k
}
p=0
if b==p{goto l
}
I= *_i32(a,uint32(b))
v=I
m:w=Fn16054(m,v)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if c==0{goto n
}
K= *_i32(a,uint32(c))
x=K
o:y=Fn16054(m,x)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
z=0
if w==z{e=z
goto d
}
d=w
p:N= *_i32(a,uint32(d)+88)
if N==46{e=d
goto d
}
O=int32(*_u8(a,uint32(d)+49))
if O&64!=0{e=d
goto d
}
A= *_i32(a,uint32(d)+64)
if A!=0{d=A
goto p
}
e=0
d:if y==0{k=p
goto e
}
f=y
q:P= *_i32(a,uint32(f)+88)
if P==46{goto r
}
Q=int32(*_u8(a,uint32(f)+49))
if Q&64!=0{goto s
}
B= *_i32(a,uint32(f)+64)
if B!=0{f=B
goto q
}
k=p
e:l=0
if k!=e{j=l
goto a
}
C= *_i32(a,uint32(e)+88)
if C!=1{goto t
}
u:q=0
if b==q{g=q
goto f
}
S= *_i32(a,uint32(b))
switch S-1{case 0,1,15,16,17,19,21,22,23,25,28,45:goto v
default:g=q
}
f:r=0
if c==r{h=r
goto g
}
U= *_i32(a,uint32(c))
switch U-1{case 0,1,15,16,17,19,21,22,23,25,28,45:goto w
default:h=r
}
g:if g==h{goto x
}
if g==0{goto y
}
if h==0{goto z
}
s=g
t=h
A:D=int32(*_u8(a,uint32(s)))
W=int32(*_u8(a,uint32(t)))
if D!=W{goto B
}
E=1
if D!=0{s=s+E
t=t+E
goto A
}
i=1
b:if i==0{j=l
goto a
}
C:if b==0{goto D
}
ab= *_i32(a,uint32(b)+4)
u=ab
E:if c==0{goto F
}
ac= *_i32(a,uint32(c)+4)
o=ac
G:if u!=0{goto H
}
j=base.B2i32(o==0)
a:return j
k:return 0
l:v=0
goto m
c:return 0
n:x=0
goto o
r:k=f
goto e
s:k=f
goto e
h:F= -2
if b==0{n=F
goto i
}
if c==0{n=F
goto i
}
X= *_i32(a,uint32(b))
G=0
H=1
Y= *_i32(a,uint32(c))
Z=Fn16073(m,X,b,G,H,Y,c,G,H)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
n=Z
i:if n==0{goto C
}
if n!= -2{j=l
goto a
}
return-1
t:if C!=46{goto h
}
R= *_i32(a,uint32(e))
if R!=1{goto h
}
goto u
v:T= *_i32(a,uint32(b)+8)
g=T
goto f
w:V= *_i32(a,uint32(c)+8)
h=V
goto g
x:i=1
goto b
y:i=0
goto b
z:i=0
goto b
B:i=0
goto b
D:u=0
goto E
F:o=0
goto G
H:if o!=0{b=u
c=o
goto j
}
j=l
goto a
}
func Fn16142(m*base.Module,l0 int32){a:=m.M
var r,s,t,u,b,h,i,e,f,j,v,c,w,k,x,l int32
var y,z,n,A,B,C,D,E,d,o,F,p,G,H,q,g int32
var I,J,K,L,N int32
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
m.G0=t-32
if l0!=0{goto g
}
h:N=m.G0
m.G0=N+32
return
f:base.Wasm_trap_unreachable()
for{}
g:u= *_i32(a,uint32(l0))
switch u-1{case 0,8:goto i
default:case 3:goto j
}
c:K= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto h
d:I= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[I].(func(*base.Module,int32))(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
j:q= *_i32(a,uint32(l0)+24)
if q==0{goto c
}
g=q
goto d
i:b= *_i32(a,uint32(l0)+4)
if b==0{goto c
}
h= *_i32(a,uint32(b)+8)
if h==0{g=b
goto d
}
i= *_i32(a,uint32(b))
if 0<i{goto k
}
p=h
l:G= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[G].(func(*base.Module,int32))(m,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=b
goto d
k:e=i
f=0
j=0
m:v= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(v+f))
if c==0{d=e
goto b
}
w= *_i32(a,uint32(c)+4)
if w!=18{d=e
goto b
}
k= *_i32(a,uint32(c))
if k==0{d=e
goto b
}
x= *_i32(a,uint32(k)+4)
if x==18{d=e
goto b
}
l= *_i32(a,uint32(c)+8)
if l!=0{goto n
}
o:n= *_i32(a,uint32(c)+12)
if n!=0{goto p
}
e:C= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b))
d=E
b:o=j+1
if o<d{e=d
f=f+4
j=o
goto m
}
F= *_i32(a,uint32(b)+8)
p=F
goto l
n:y= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[y].(func(*base.Module,int32))(m,l)
a=m.M
z=m.ExcPending
if z==0{goto o
}
a:return
p:A= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[A].(func(*base.Module,int32))(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
goto e
}
func Fn16241(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,j,F,q,G,H,d,I,J,K,L,N,O,k int32
var P,Q,e,r,s,R,b,S,T,U,l,V,t,W,X,f int32
var Y,Z,aa,ab,ac,ad,n,ae,af,g,u,v,ag,w,ah,ai int32
var aj,x,ak,c,al,am,an,o,ao,y,ap,aq,h,ar,as,at int32
var au,av,aw,p,ax,ay,i,z,A,az,B,aA,aB,aC,aD,aE int32
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
m.G0=E-32
j= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(l1))
switch F-10{case 0:goto h
case 1:goto d
default:}
a:e= *_i32(a,uint32(l0)+12)
if e!=0{goto i
}
j:s= *_i32(a,uint32(l1)+4)
if s!= -1{goto k
}
l:x= *_i32(a,uint32(l1)+8)
if x!= -1{goto m
}
n:if e==0{goto d
}
aD= *_i32(a,uint32(e)+212)
*_i32(a,uint32(e)+212)=aD-1
d:aE=m.G0
m.G0=aE+32
return
g:base.Wasm_trap_unreachable()
for{}
h:q= *_i32(a,uint32(l1)+4)
if q== -1{goto a
}
G= *_i32(a,uint32(l1)+8)
if G!= -1{goto a
}
H= *_i32(a,uint32(j)+8)
d=H+q*40
I= *_i32(a,uint32(d))
if I!=10{goto a
}
J= *_i32(a,uint32(d)+12)
if J!=6{goto a
}
K= *_i32(a,uint32(d)+8)
if K!= -1{goto a
}
L= *_i32(a,uint32(d)+16)
if L!=1{goto a
}
N= *_i32(a,uint32(d)+20)
if N!=0{goto a
}
O= *_i32(a,uint32(l1)+12)
k=O-4
if 9<uint32(k){goto a
}
if int32(base.Ui32(int32(519))>>(uint(k)%32))&1==0{goto a
}
P=int32(*_u8(a,uint32(k)+uint32(_consts[161])))
*_i32(a,uint32(l1)+12)=P
Q= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l1)+4)=Q
goto a
i:r= *_i32(a,uint32(e)+212)
if 4999<r{goto d
}
*_i32(a,uint32(e)+212)=r+1
goto j
k:R= *_i32(a,uint32(j)+8)
b=R+s*40
S=m.G0
T=m.G4
if S-T<65536{goto o
}
U=m.G0
m.G0=U-32
l= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(b))
switch V-10{case 0:goto p
case 1:goto e
default:}
b:g= *_i32(a,uint32(l0)+12)
if g!=0{goto q
}
r:v= *_i32(a,uint32(b)+4)
if v!= -1{goto s
}
t:w= *_i32(a,uint32(b)+8)
if w!= -1{goto u
}
v:if g==0{goto e
}
ai= *_i32(a,uint32(g)+212)
*_i32(a,uint32(g)+212)=ai-1
e:aj=m.G0
m.G0=aj+32
goto l
o:base.Wasm_trap_unreachable()
for{}
p:t= *_i32(a,uint32(b)+4)
if t== -1{goto b
}
W= *_i32(a,uint32(b)+8)
if W!= -1{goto b
}
X= *_i32(a,uint32(l)+8)
f=X+t*40
Y= *_i32(a,uint32(f))
if Y!=10{goto b
}
Z= *_i32(a,uint32(f)+12)
if Z!=6{goto b
}
aa= *_i32(a,uint32(f)+8)
if aa!= -1{goto b
}
ab= *_i32(a,uint32(f)+16)
if ab!=1{goto b
}
ac= *_i32(a,uint32(f)+20)
if ac!=0{goto b
}
ad= *_i32(a,uint32(b)+12)
n=ad-4
if 9<uint32(n){goto b
}
if int32(base.Ui32(int32(519))>>(uint(n)%32))&1==0{goto b
}
ae=int32(*_u8(a,uint32(n)+uint32(_consts[161])))
*_i32(a,uint32(b)+12)=ae
af= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+4)=af
goto b
q:u= *_i32(a,uint32(g)+212)
if 4999<u{goto e
}
*_i32(a,uint32(g)+212)=u+1
goto r
s:ag= *_i32(a,uint32(l)+8)
Fn16241(m,l0,ag+v*40)
a=m.M
goto t
u:ah= *_i32(a,uint32(l)+8)
Fn16241(m,l0,ah+w*40)
a=m.M
goto v
m:ak= *_i32(a,uint32(j)+8)
c=ak+x*40
al=m.G0
am=m.G4
if al-am<65536{goto w
}
an=m.G0
m.G0=an-32
o= *_i32(a,uint32(l0)+32)
ao= *_i32(a,uint32(c))
switch ao-10{case 0:goto x
case 1:goto f
default:}
c:i= *_i32(a,uint32(l0)+12)
if i!=0{goto y
}
z:A= *_i32(a,uint32(c)+4)
if A!= -1{goto A
}
B:B= *_i32(a,uint32(c)+8)
if B!= -1{goto C
}
D:if i==0{goto f
}
aB= *_i32(a,uint32(i)+212)
*_i32(a,uint32(i)+212)=aB-1
f:aC=m.G0
m.G0=aC+32
goto n
w:base.Wasm_trap_unreachable()
for{}
x:y= *_i32(a,uint32(c)+4)
if y== -1{goto c
}
ap= *_i32(a,uint32(c)+8)
if ap!= -1{goto c
}
aq= *_i32(a,uint32(o)+8)
h=aq+y*40
ar= *_i32(a,uint32(h))
if ar!=10{goto c
}
as= *_i32(a,uint32(h)+12)
if as!=6{goto c
}
at= *_i32(a,uint32(h)+8)
if at!= -1{goto c
}
au= *_i32(a,uint32(h)+16)
if au!=1{goto c
}
av= *_i32(a,uint32(h)+20)
if av!=0{goto c
}
aw= *_i32(a,uint32(c)+12)
p=aw-4
if 9<uint32(p){goto c
}
if int32(base.Ui32(int32(519))>>(uint(p)%32))&1==0{goto c
}
ax=int32(*_u8(a,uint32(p)+uint32(_consts[161])))
*_i32(a,uint32(c)+12)=ax
ay= *_i32(a,uint32(h)+4)
*_i32(a,uint32(c)+4)=ay
goto c
y:z= *_i32(a,uint32(i)+212)
if 4999<z{goto f
}
*_i32(a,uint32(i)+212)=z+1
goto z
A:az= *_i32(a,uint32(o)+8)
Fn16241(m,l0,az+A*40)
a=m.M
goto B
C:aA= *_i32(a,uint32(o)+8)
Fn16241(m,l0,aA+B*40)
a=m.M
goto D
}
func Fn16536(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,r,b,f,s,k,l,n,e,t,u,v,w,x,g,y int32
var z,A,B,C,D,E,F,G,H,I,J,K,L,o,N,h int32
var O,i,p,P,j,Q,c,R,S,T,U,q int32
_,_,_,_=z,I,K,T
d=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=d
f= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+12)
if f|s!=0{goto e
}
q=1
f:m.G0=b+16
return q
e:k=l0+12
if f!=0{goto g
}
l=k
h:n= *_i32(a,uint32(l))
e=Fn17197(m,24127332)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if e==0{c=d
goto b
}
u=Fn17205(m,e,108,3,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{c=d
goto b
}
w= *_i32(a,uint32(n))
x= *_i32(a,uint32(n)+672)
g=Fn17903(m,b+12,9254522,0,9276512,4,w,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g==0{c=d
goto b
}
z=Fn17932(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i:B=Fn17863(m,g,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto c
}
D= *_i32(a,uint32(b)+12)
if D!=0{goto c
}
E=Fn17216(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto i
}
c:Fn17890(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+12)
if H==0{goto j
}
K=Fn17933(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o= *_i32(a,uint32(k))
if o==0{i=d
goto d
}
N= *_i32(a,uint32(b)+12)
h=Fn16510(m,o,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if h<=0{i=h
goto d
}
*_i32(a,uint32(b)+12)=0
i=h
d:p= *_i32(a,uint32(l0)+16)
if p==0{c=i
goto b
}
P= *_i32(a,uint32(b)+12)
j=Fn16509(m,p,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if j<=0{c=j
goto b
}
*_i32(a,uint32(b)+12)=0
c=j
b:R= *_i32(a,uint32(b)+12)
Fn18570(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn17198(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q=base.B2i32(0<c)
goto f
g:l=f+4
goto h
a:return 0
j:I=Fn17935(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=d
goto b
}
func Fn16596(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,d,g,h,q,e,i,r,j,k,s,t,l,b,u,v int32
var w,x,y,n,c,z,f,A,B,o int32
p=m.G0
d=p-16
m.G0=d
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+980)
if h==0{goto b
}
q= *_i32(a,uint32(g)+976)
e=q+12
i=h
d:r=int32(*_u16(a,uint32(e+4)))
if l1!=r{goto e
}
k=8
s=l1<<(uint(k)%32)|int32(uint32(l1)>>(uint(k)%32))
*_u16(a,uint32(d)+14)=uint16(s)
t= *_i32(a,uint32(e))
l=0
if l1==l{f=l
goto c
}
b=0
f:u=int32(*_u16(a,uint32(b)+uint32(_consts[162])))
if u==l1{goto g
}
v=int32(*_u16(a,uint32(b)+uint32(_consts[163])))
if v==l1{goto h
}
w=int32(*_u16(a,uint32(b)+uint32(_consts[164])))
if w==l1{goto i
}
x=int32(*_u16(a,uint32(b)+uint32(_consts[165])))
if x==l1{goto j
}
y=int32(*_u16(a,uint32(b)+uint32(_consts[166])))
if y==l1{goto k
}
n=b+40
if n!=360{b=n
goto f
}
f=0
c:A=Fn16383(m,l0,l2,t,f,d+14)
a=m.M
B=m.ExcPending
if B!=0{goto l
}
o=A
m:m.G0=d+16
return o
b:o=0
goto m
e:j=i-1
if j!=0{e=e+40
i=j
goto d
}
goto b
a:z= *_i32(a,uint32(c))
f=z
goto c
h:c=b+24119720
goto a
i:c=b+24119728
goto a
j:c=b+24119736
goto a
k:c=b+24119744
goto a
g:c=b+24119712
goto a
l:return 0
}
func Fn16708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,b,h,i,j,e,k,l,n,o,p,q,r,s,c int32
var t,u,f,v,w,x,y,z,A,B,C,D int32
d= *_i32(a,uint32(l0)+2436)
g= *_i32(a,uint32(l0)+2432)
if uint32(d)<uint32(g){goto d
}
e:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9125522,1119,8999384)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn16699(m,l0,80,317)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return-2
f:e= *_i32(a,uint32(b)+8)
if uint32(e)<uint32(l2){goto g
}
o=int32(*_u8(a,uint32(l0)+48))
if o&2!=0{goto h
}
c=e
i: *_i32(a,uint32(b)+8)=c-l2
t= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=t+l2
if c!=l2{goto b
}
u= *_i32(a,uint32(l0)+2436)
f=u+1
*_i32(a,uint32(l0)+2436)=f
v= *_i32(a,uint32(l0)+2432)
if v!=f{goto b
}
w=int32(*_u8(a,uint32(l0)+56))
if w&16==0{goto b
}
x= *_i32(a,uint32(l0)+1008)
if x!=0{goto b
}
y=int32(*_u8(a,uint32(l0)+48))
if y&2!=0{goto j
}
c:C= *_i32(a,uint32(l0)+992)
Fn18829(m,C,9125522,284)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i64(a,uint32(l0)+2444)=0
*_i32(a,uint32(l0)+992)=0
b:return 1
d:b=l0+d*44+1020
if l1==b{goto f
}
goto e
a:return 0
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9125522,1125,8999384)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return-2
h:p= *_i32(a,uint32(b)+20)
q= *_i32(a,uint32(b)+16)
Fn18832(m,p+q,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+8)
c=s
goto i
j:z= *_i32(a,uint32(l0)+992)
A= *_i32(a,uint32(l0)+1000)
Fn18832(m,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn17037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,g,q,r,h,s,t,c,i,j,k,u,v,w,l int32
var x,y,d,n,z,A,B,o,C,D,e,f int32
p=m.G0
b=p-16
m.G0=b
if l2!=0{goto f
}
g=0
g:if g==0{goto h
}
if l1==6{goto i
}
n=Fn17050(m,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n==0{f=0
goto b
}
*_i32(a,uint32(b)+12)=l0
A= *_i32(a,uint32(l0))
switch A-1{case 0,4:e=l0
goto c
default:}
B= *_i32(a,uint32(l0)+4)
if B==0{e=l0
goto c
}
o=0
Fn17097(m,b+12,o,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
e=D
c: *_i32(a,uint32(e)+4)=n
*_i32(a,uint32(e))=l1
j:f=1
b:m.G0=b+16
return f
f:g=base.B2i32(l1!=1)
goto g
h: *_i32(a,uint32(b)+4)=l0
q= *_i32(a,uint32(l0))
switch q-1{case 0,4:c=l0
goto d
default:}
r= *_i32(a,uint32(l0)+4)
if r==0{c=l0
goto d
}
h=0
Fn17097(m,b+4,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+4)
c=t
d: *_i32(a,uint32(c))=l1
if l2!=0{goto k
}
i=0
l:if l1==1{goto m
}
j=l2
n: *_i32(a,uint32(c)+4)=j
f=1
goto b
a:return 0
k:i=255
goto l
m:j=i
goto n
i:k=Fn19072(m,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if k==0{f=0
goto b
}
*_i32(a,uint32(b)+8)=l0
v= *_i32(a,uint32(l0))
switch v-1{case 0,4:d=l0
goto e
default:}
w= *_i32(a,uint32(l0)+4)
if w==0{d=l0
goto e
}
l=0
Fn17097(m,b+8,l,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
d=y
e: *_i32(a,uint32(d)+4)=k
*_i32(a,uint32(d))=6
goto j
}
func Fn17259(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,d,s,b,t,u,v,e,w,x,f,y,c,g int32
var h,z,i,j,k,l,A,B,C,D,E,F,G,n,o int32
var H,I int64
p=int32(*_u8(a,uint32(l0)+29))
if p&2!=0{goto c
}
b= *_i32(a,uint32(l0)+40)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=t& -16
if l2<=0{goto d
}
if l1==0{goto e
}
x= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(l0)+20)
if y==0{goto b
}
c= *_i32(a,uint32(l0)+40)
if c==0{goto b
}
g= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(c))
i= *_i32(a,uint32(z)+4)
if h==i{goto b
}
j= *_i32(a,uint32(g))
if j!=0{goto f
}
g:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(c)+4)
A= *_i32(a,uint32(l))
*_i32(a,uint32(k))=A
B= *_i32(a,uint32(k)+4)
*_i32(a,uint32(l)+4)=B
b:C= *_i32(a,uint32(b))
D=Fn17403(m,C,l2+f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto h
}
if l2!=0{goto i
}
j:n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
H= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=H
I= *_i64(a,uint32(o))
*_i64(a,uint32(n))=I
return l2
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9126314,222,8889791)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
Fn17930(m,32,126,d,d)
a=m.M
s=m.ExcPending
if s==0{return-1
}
a:return 0
d:return 0
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9126314,229,8889791)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
Fn17930(m,32,786690,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return-1
f:base.MemoryCopy(m,i,h,j)
goto g
h:return-1
i:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+4)
base.MemoryCopy(m,G+f,l1,l2)
goto j
}
func Fn17507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,o,b,p,h,q,r,s,t,c,u,v,w,x,y,z int32
var i,j,d,A,B,C,D,E,F,G,H,f,k,l,I,J int32
var K,n,L,N,O,P,Q,g int32
_=N
e=0
o=m.G0
b=o-80
m.G0=b
p= *_i32(a,uint32(l4)+24)
h=Fn18078(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=h
if l3<0{g=e
goto c
}
if 64<uint32(h){g=e
goto c
}
r= *_i32(a,uint32(l4)+20)
s=Fn18400(m,r,b+16,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto d
}
c=0
u= *_i32(a,uint32(l4)+24)
v=Fn18031(m,u,c,b+16,c,l5)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{f=c
goto b
}
x= *_i32(a,uint32(l4)+24)
y=Fn18035(m,x,0,b+8,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{f=c
goto b
}
i= *_i32(a,uint32(b)+8)
if uint32(l3)<uint32(i){goto f
}
j=l3
g:d=Fn18826(m,j,9128476,235)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto d
}
B= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(l4)+24)
D=Fn18035(m,C,d,b+8,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{k=B
l=d
goto e
}
*_i32(a,uint32(l0))=d
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=F
G= *_i32(a,uint32(b)+12)
Fn18832(m,b+16,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=1
h:L= *_i32(a,uint32(l4)+24)
N=Fn18027(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l4)+20)
Fn18622(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l4)+20)=0
g=n
c:m.G0=b+80
return g
a:return 0
e:I= *_i32(a,uint32(b)+12)
Fn18832(m,b+16,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn18831(m,l,k,9128476,248)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=e
goto h
b:k=0
l=f
goto e
d:f=0
goto b
f:j=i
goto g
}
func Fn17703(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,n,o,g,p,q,r,d,b,s,t,u,h,v,c,e int32
var w,i,x,y,z,A,B,C,D,j,E,F,G,k,H,l int32
if l0!=0{goto e
}
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9135555,1163,8418962)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,16,786690,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
g:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+24)
d=0
b=Fn17793(m,q,f,r,d,d,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b<0{goto h
}
if l1==0{goto b
}
if b==0{goto b
}
c= *_i32(a,uint32(l1))
if c!=0{i=c
goto c
}
e=Fn18826(m,b,9135555,1179)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=e
if e!=0{i=e
goto c
}
return 0
e:f= *_i32(a,uint32(l0)+12)
if f!=0{goto g
}
goto f
a:return 0
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9135555,1171,8418962)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,16,524550,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
d:return l
b:l=b
goto d
c:x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+24)
A=Fn17793(m,x,y,z,i,b,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto i
}
if c==0{goto b
}
H= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=H+b
goto b
i:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9135555,1185,8418962)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=0
Fn17930(m,16,524304,j,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{l=0
goto d
}
F= *_i32(a,uint32(l1))
Fn18829(m,F,9135555,1187)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=0
*_i32(a,uint32(l1))=k
return k
}
func Fn17733(m*base.Module,l0 int32)int32{a:=m.M
var b,g,D,h,E,F,u,v,G,c,o,i,H,I,J,w int32
var K,d,p,L,N,O,x,y,P,j,z,Q,R,A,S,B int32
var e,f,k,l,n,T,U,C,V,W,q,r,s,t,X,Y int32
var Z,aa int32
_=V
b=0
g= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+44)
h=Fn17283(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h==0{k=b
l=b
n=b
goto c
}
F= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+16)
if u==0{goto g
}
c=u
h:o= *_i32(a,uint32(g)+8)
if o==0{goto d
}
if F&4!=0{goto i
}
w=Fn17311(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if w==0{goto d
}
d=w
e:p=0
L=Fn17649(m,c,d,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{e=p
f=d
goto b
}
O= *_i32(a,uint32(c)+4)
if O==0{goto e
}
x= *_i32(a,uint32(l0)+12)
if x==0{goto j
}
j=x
k:z=0
Q=Fn17781(m,g,j,c,z,z,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto l
}
*_i32(a,uint32(l0)+12)=j
*_i32(a,uint32(l0)+16)=c
A=1
S= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=S+A
q=p
r=d
s=A
t=b
f:Fn17756(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17305(m,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17285(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17307(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return s
c:T= *_i32(a,uint32(l0)+16)
Fn17314(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
C= *_i32(a,uint32(l0)+12)
if C==0{q=k
r=l
s=b
t=n
goto f
}
V=Fn17773(m,g,C)
a=m.M
W=m.ExcPending
if W==0{q=k
r=l
s=b
t=n
goto f
}
a:return 0
g:v=Fn17309(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v==0{k=b
l=b
n=b
goto c
}
c=v
goto h
b:k=e
l=f
n=c
goto c
d:B=0
e=B
f=B
goto b
i:i=Fn17308(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto d
}
I=Fn17351(m,i,o,24142280)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{d=i
goto e
}
e=0
f=i
goto b
j:y=Fn17759(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if y==0{e=p
f=d
goto b
}
j=y
goto k
l:e=j
f=d
goto b
}
func Fn18021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,aY,n,A,q,aZ,B,K,aj,a0,ak,al,am,k,C,a1 int32
var a2,L,i,r,N,O,an,ao,ap,aq,a3,a4,D,a5,a6,P int32
var Q,a7,a8,a9,ar,b,f,s,as,ba,at,bb,bc,R,bd,S int32
var T,be,bf,bg,au,av,aw,ax,bh,bi,bj,E,bk,U,V,bl int32
var bm,bn,ay,d,g,bo,az,aA,F,t,W,aB,G,u,v,bp int32
var aC,aD,aE,l,H,bq,br,aF,X,j,w,Y,Z,aG,aH,aI int32
var aJ,bs,bt,I,bu,bv,aa,ab,bw,bx,by,aK,x,y,aL,aM int32
var aN,bz,c,z,o,aO,aP,bA,bB,ac,bC,ad,ae,bD,bE,bF int32
var aQ,aR,aS,aT,bG,bH,bI,J,bJ,af,ag,bK,bL,bM,aU,e int32
var h,bN,ah,aV,aW,aX,ai int32
p=0
aY=m.G0
n=aY-16
m.G0=n
*_i32(a,uint32(l2))=p
if l4<=p{ai=p
}else{A= *_i32(a,uint32(l0))
q=48-A
if l4<q{if l4!=0{base.MemoryCopy(m,l0+A+4,l3,l4)
}else{}
aZ= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aZ+l4
ai=1
}else{if A==0{F=l1
t=l3
W=l4
aB=p
}else{B=l0+4
if q!=0{base.MemoryCopy(m,A+B,l3,q)
}else{}
K=0
*_i32(a,uint32(n)+12)=K
aj=48
if l0==K{k=24173120
C=24172864
}else{a0= *_i32(a,uint32(l0)+88)
ak=a0&2
if ak!=0{al=24172608
}else{al=24173120
}
if ak!=0{am=24172352
}else{am=24172864
}
k=al
C=am
}
a1= *_i32(a,uint32(n+12))
a2=base.I32_div_s(a1,int32(4))
L=a2*3
i=l1
r=0
N=K
for{O=B+r
an=int32(*_u8(a,uint32(O+1)))
ao=2
ap=int32(*_u8(a,uint32(O+ao)))
aq=int32(*_u8(a,uint32(O)))
a3=int32(*_u8(a,uint32(C+aq)))
*_u8(a,uint32(i))=uint8(a3)
a4=int32(*_u8(a,uint32(k+ap)))
*_u8(a,uint32(i)+3)=uint8(a4)
D=4
a5=int32(*_u8(a,uint32(k+aq<<(uint(D)%32)&48+int32(uint32(an)>>(uint(D)%32)))))
*_u8(a,uint32(i)+1)=uint8(a5)
a6=int32(*_u8(a,uint32(k+an<<(uint(ao)%32)&60+int32(uint32(ap)>>6))))
*_u8(a,uint32(i)+2)=uint8(a6)
P=N+D
Q=i+D
if l0==0{b=Q
f=P
}else{a7=base.I32_rem_s(r+(L+3),int32(48))
if a7!=0{b=Q
f=P
}else{a8=int32(*_u8(a,uint32(l0)+88))
if a8&1!=0{b=Q
f=P
}else{a9=10
*_u8(a,uint32(i)+4)=uint8(a9)
ar=5
b=i+ar
f=N+ar
}
}
}
s=r+3
if r+5<aj{i=b
r=s
N=f
continue
}
break
break
}
as=45
ba=base.I32_rem_u_s(as,int32(3))
switch s^ -1+aj{case 0:at=int32(*_u8(a,uint32(B+s)))
bb=15677
*_u16(a,uint32(b)+2)=uint16(bb)
bc=int32(*_u8(a,uint32(at+C)))
*_u8(a,uint32(b))=uint8(bc)
R=4
bd=int32(*_u8(a,uint32(k+at<<(uint(R)%32)&48)))
*_u8(a,uint32(b)+1)=uint8(bd)
S=f+R
T=b+R
if l0==0{d=S
g=T
}else{be=base.I32_rem_s(s+L+1,int32(48))
if be!=0{d=S
g=T
}else{bf=int32(*_u8(a,uint32(l0)+88))
if bf&1!=0{d=S
g=T
}else{bg=10
*_u8(a,uint32(b)+4)=uint8(bg)
au=5
d=f+au
g=b+au
}
}
}
case 1:av=B+s
aw=int32(*_u8(a,uint32(av)+1))
ax=int32(*_u8(a,uint32(av)))
bh=61
*_u8(a,uint32(b)+3)=uint8(bh)
bi=int32(*_u8(a,uint32(ax+C)))
*_u8(a,uint32(b))=uint8(bi)
bj=int32(*_u8(a,uint32(k+aw<<2&60)))
*_u8(a,uint32(b)+2)=uint8(bj)
E=4
bk=int32(*_u8(a,uint32(k+ax<<(uint(E)%32)&48+int32(uint32(aw)>>(uint(E)%32)))))
*_u8(a,uint32(b)+1)=uint8(bk)
U=f+E
V=b+E
if l0==0{d=U
g=V
}else{bl=base.I32_rem_s(as-ba+5+L,int32(48))
if bl!=0{d=U
g=V
}else{bm=int32(*_u8(a,uint32(l0)+88))
if bm&1!=0{d=U
g=V
}else{bn=10
*_u8(a,uint32(b)+4)=uint8(bn)
ay=5
d=f+ay
g=b+ay
}
}
}
default:d=f
g=b
}
bo=0
*_u8(a,uint32(g))=uint8(bo)
az=0
*_i32(a,uint32(l0))=az
aA=l1+d
*_u8(a,uint32(aA))=uint8(az)
F=aA
t=l3+q
W=l4-q
aB=d
}
G=0
*_i32(a,uint32(n)+8)=G
u=base.I32_rem_s(W,int32(48))
v=W-u
if l0==G{l=24173120
H=24172864
}else{bp= *_i32(a,uint32(l0)+88)
aC=bp&2
if aC!=0{aD=24172608
}else{aD=24173120
}
if aC!=0{aE=24172352
}else{aE=24172864
}
l=aD
H=aE
}
bq= *_i32(a,uint32(n+8))
br=base.I32_div_s(bq,int32(4))
aF=3
X=br*aF
if v<aF{c=F
z=0
o=G
aO=2
}else{j=F
w=0
Y=G
for{Z=t+w
aG=int32(*_u8(a,uint32(Z+1)))
aH=2
aI=int32(*_u8(a,uint32(Z+aH)))
aJ=int32(*_u8(a,uint32(Z)))
bs=int32(*_u8(a,uint32(H+aJ)))
*_u8(a,uint32(j))=uint8(bs)
bt=int32(*_u8(a,uint32(l+aI)))
*_u8(a,uint32(j)+3)=uint8(bt)
I=4
bu=int32(*_u8(a,uint32(l+aJ<<(uint(I)%32)&48+int32(uint32(aG)>>(uint(I)%32)))))
*_u8(a,uint32(j)+1)=uint8(bu)
bv=int32(*_u8(a,uint32(l+aG<<(uint(aH)%32)&60+int32(uint32(aI)>>6))))
*_u8(a,uint32(j)+2)=uint8(bv)
aa=Y+I
ab=j+I
if l0==0{x=ab
y=aa
}else{bw=base.I32_rem_s(w+(X+3),int32(48))
if bw!=0{x=ab
y=aa
}else{bx=int32(*_u8(a,uint32(l0)+88))
if bx&1!=0{x=ab
y=aa
}else{by=10
*_u8(a,uint32(j)+4)=uint8(by)
aK=5
x=j+aK
y=Y+aK
}
}
}
aL=w+3
if w+5<v{j=x
w=aL
Y=y
continue
}
break
break
}
aM=3
aN=v-aM
bz=base.I32_rem_u_s(aN,aM)
c=x
z=aL
o=y
aO=aN-bz+5
}
switch z^ -1+v{case 0:aP=int32(*_u8(a,uint32(t+z)))
bA=15677
*_u16(a,uint32(c)+2)=uint16(bA)
bB=int32(*_u8(a,uint32(aP+H)))
*_u8(a,uint32(c))=uint8(bB)
ac=4
bC=int32(*_u8(a,uint32(l+aP<<(uint(ac)%32)&48)))
*_u8(a,uint32(c)+1)=uint8(bC)
ad=o+ac
ae=c+ac
if l0==0{e=ad
h=ae
}else{bD=base.I32_rem_s(z+X+1,int32(48))
if bD!=0{e=ad
h=ae
}else{bE=int32(*_u8(a,uint32(l0)+88))
if bE&1!=0{e=ad
h=ae
}else{bF=10
*_u8(a,uint32(c)+4)=uint8(bF)
aQ=5
e=o+aQ
h=c+aQ
}
}
}
case 1:aR=t+z
aS=int32(*_u8(a,uint32(aR)+1))
aT=int32(*_u8(a,uint32(aR)))
bG=61
*_u8(a,uint32(c)+3)=uint8(bG)
bH=int32(*_u8(a,uint32(aT+H)))
*_u8(a,uint32(c))=uint8(bH)
bI=int32(*_u8(a,uint32(l+aS<<2&60)))
*_u8(a,uint32(c)+2)=uint8(bI)
J=4
bJ=int32(*_u8(a,uint32(l+aT<<(uint(J)%32)&48+int32(uint32(aS)>>(uint(J)%32)))))
*_u8(a,uint32(c)+1)=uint8(bJ)
af=o+J
ag=c+J
if l0==0{e=af
h=ag
}else{bK=base.I32_rem_s(aO+X,int32(48))
if bK!=0{e=af
h=ag
}else{bL=int32(*_u8(a,uint32(l0)+88))
if bL&1!=0{e=af
h=ag
}else{bM=10
*_u8(a,uint32(c)+4)=uint8(bM)
aU=5
e=o+aU
h=c+aU
}
}
}
default:e=o
h=c
}
bN=0
*_u8(a,uint32(h))=uint8(bN)
ah=0
*_u8(a,uint32(F+e))=uint8(ah)
aV=e+aB
if ah<=aV{if u==0{}else{if u==0{}else{base.MemoryCopy(m,l0+4,t+v,u)
}
}
*_i32(a,uint32(l0))=u
aW=1
aX=aV
}else{aW=ah
aX=p
}
*_i32(a,uint32(l2))=aX
ai=aW
}
}
m.G0=n+16
return ai
}
func Fn18043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,w,x,d,b,y,z,A,B,l,C,D,E,g,F,n int32
var o,G,p,H,I,J,e,q,j,r,K,s,t,u,L,N int32
var k,O,h,v,P,Q,R,S,T,U,c int32
var f int64
i=0
w=m.G0
x=m.G4
if w-x<65536{goto e
}
d=m.G0
b=d+ -64
m.G0=b
f=0
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+36)
if z==0{goto f
}
D=Fn18078(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==l1{c=1
goto b
}
g= *_i32(a,uint32(l0))
if g==0{e=i
goto c
}
F= *_i32(a,uint32(g)+112)
if F==0{e=i
goto c
}
n=0
o= *_i32(a,uint32(g)+36)
if o==n{goto g
}
G= *_i32(a,uint32(o)+108)
p=G
h:H= *_i32(a,uint32(g)+112)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,n,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
c:if e==0{goto d
}
q= *_i32(a,uint32(e))
if q==0{goto d
}
j=e
r=q
i:K=Fn37990(m,8762350,r)
a=m.M
if K==0{goto j
}
s=j+20
t= *_i32(a,uint32(s))
if t!=0{j=s
r=t
goto i
}
d:u=0
k:if u==0{goto l
}
h=d+ -48
*_i64(a,uint32(h)+12)= -4294967292
*_i32(a,uint32(h)+8)=d+ -52
*_i32(a,uint32(h)+4)=2
*_i32(a,uint32(h))=8762350
v=0
P=Fn18897(m,d+-48,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{c=v
goto b
}
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(l0)+144)
T=Fn18394(m,R,S,d+-48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<=0{c=v
goto b
}
*_i32(a,uint32(l0)+84)=l1
c=1
b:m.G0=b- -64
return c
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133085,880,8823629)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=0
Fn17930(m,6,122,l,l)
a=m.M
C=m.ExcPending
if C==0{c=i
goto b
}
a:return 0
g:p=0
goto h
j:u=j
goto k
l:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133085,891,8823629)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=0
Fn17930(m,6,130,k,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=k
goto b
}
func Fn18266(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var f,o,a,h,c,i,p,q,g,r,s,j,k,d,t,u int32
var v,w,l,x,y,n,z,A,e int32
f=0
o=m.G0
a=o-176
m.G0=a
if f<l4{goto e
}
g=f
f: *(*int32)(unsafe.Add(b,uint32(a)+16))=l1
r=Fn17237(m,l0,8635152,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<=0{e=f
goto b
}
if l3==0{goto c
}
j=g+4
k=1
d=0
g:if d&15!=0{goto d
}
t=10
*(*uint8)(unsafe.Add(b,uint32(a)+32))=uint8(t)
if j!=0{goto h
}
i:u=Fn17210(m,l0,a+32,g+5)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
if 0<u{goto d
}
e=0
b:m.G0=a+176
return e
e:h=128
if uint32(h)<=uint32(l4){goto j
}
c=l4
k:if c!=0{goto l
}
m:p=Fn17210(m,l0,a+32,c)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{e=f
goto b
}
g=c
goto f
j:c=h
goto k
l:i=32
base.MemoryFill(m,a+i,i,c)
goto m
a:return 0
c:z=Fn17210(m,l0,9843598,1)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
e=base.B2i32(0<z)
goto b
n:e=0
goto b
d:w=int32(*(*uint8)(unsafe.Add(b,uint32(l2+d))))
if d==l3-k{goto o
}
l=9362624
p: *(*int32)(unsafe.Add(b,uint32(a)+4))=l
*(*int32)(unsafe.Add(b,uint32(a)))=w
x=Fn17237(m,l0,8605389,a)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
if 0<x{goto q
}
goto n
h:base.MemoryFill(m,a+32|k,int32(32),j)
goto i
o:l=9844351
goto p
q:n=d+1
if l3==n{goto c
}
d=n
goto g
}
func Fn18387(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,r,b,k,s,t,u,v,w,g,x,l,d,y,h,n int32
var z,i,A,o,p,B,f,C,D,j,E,F,q,G,H,I int32
var J,e int32
c=0
r=m.G0
b=r-80
m.G0=b
*_i32(a,uint32(b)+76)=c
*_i32(a,uint32(b)+68)=c
*_i32(a,uint32(b)+60)=c
if l0==c{e=c
goto b
}
k=b+60
if k!=0{goto e
}
f:u= *_i32(a,uint32(b)+60)
v=Fn19064(m,b,50,u,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{e=c
goto b
}
g=Fn17070(m,l0,b+68)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g<=0{e=c
goto b
}
l= *_i32(a,uint32(b)+68)
if l==0{e=c
goto b
}
*_i32(a,uint32(b)+64)=g
*_i32(a,uint32(b)+72)=l
d=Fn17903(m,b+76,9234060,8704223,b,135,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto g
}
h=0
if d==h{i=h
goto c
}
n= *_i32(a,uint32(d)+12)
if n==0{i=h
goto c
}
z=Fn19452(m,n)
a=m.M
i=z
c:if i==0{goto h
}
f=d
i:C=Fn17866(m,f,b+72,b- -64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{q=f
goto j
}
j=f
d:E=Fn18386(m,l0,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+76)=E
q=j
j:G= *_i32(a,uint32(b)+68)
Fn18831(m,G,g,9118696,112)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17890(m,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+76)
e=J
b:m.G0=b+80
return e
e:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s))
*_i32(a,uint32(k))=t
goto f
a:return 0
g:j=0
goto d
h:Fn17890(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=0
p=Fn17903(m,b+76,9234060,8704223,o,135,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p==0{j=o
goto d
}
f=p
goto i
}
func Fn18427(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,u,c,l,e,i,g,f,v,n,h,w,x,y,z,A int32
var B,C,D,E,o,F,p,q,r,j,G,s,t,k,H,I int32
var J,K,L,d int32
b=0
u=m.G0
c=u-16
m.G0=c
if l1==b{d=b
goto b
}
l= *_i32(a,uint32(l1)+52)
if l==0{d=b
goto b
}
e= *_i32(a,uint32(l0)+52)
i= *_i32(a,uint32(l1)+48)
g= *_i32(a,uint32(l0)+48)
if g!=0{goto e
}
f=i
f:v= *_i32(a,uint32(f)+132)
if e!=0{goto g
}
n=v
h:if n!=0{goto i
}
h=f
j:w= *_i32(a,uint32(i)+12)
x=Fn18436(m,h,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto k
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133552,490,8405975)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
Fn17930(m,6,101,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=b
b:m.G0=c+16
return d
c:H= *_i32(a,uint32(l0)+48)
if H!=0{goto d
}
I=Fn18562(m,l0,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto d
}
Fn18439(m,k,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=b
goto b
i:j=Fn18446(m,f,l,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if j==0{d=b
goto b
}
s=j
t=j
k=f
goto c
e:if g!=i{h=g
goto j
}
f=g
goto f
g:n=0
goto h
l:p= *_i32(a,uint32(c)+8)
if e!=0{goto m
}
q=p
n:if e!=0{goto o
}
r=p
p:s=r
t=q
k=h
goto c
a:return 0
k: *_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c)+8)=e
z= *_i32(a,uint32(l1)+48)
A= *_i32(a,uint32(l1)+52)
B=Fn18445(m,z,A,l2,11284,c+4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto l
}
d=b
goto b
m:q=0
goto n
o:r=e
goto p
d: *_i32(a,uint32(l0)+52)=s
Fn18418(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=1
goto b
}
func Fn18604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,n,b,o,p,q,f,r,s,t,h,u,v,w,j,x int32
var y,z,A,B,c,C,k,D,E,F,l,G,H,I,J,K int32
var L,d,e,N,i int32
g=0
n=m.G0
b=n-80
m.G0=b
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(l2))=g
o= *_i32(a,uint32(l0)+8)
if o&512!=0{goto e
}
f=Fn17984(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{goto f
}
v=Fn17999(m,f,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
j=l0
h:x=Fn17994(m,j,b+16,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17985(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if x!=0{goto c
}
i=0
d:m.G0=b+80
return i
b:Fn18622(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=e
goto d
c:A=Fn18600(m,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+8)=A
c=Fn18623(m,l4,l3,l5)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto i
}
D=Fn18648(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{goto j
}
if l0==0{goto k
}
F= *_i32(a,uint32(l0))
l=F
l:G=Fn18638(m,c,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto m
}
I= *_i32(a,uint32(b)+12)
J=Fn18650(m,c,l1,b+8,b+16,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{goto n
}
L= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=L
d=c
e=1
goto b
e:p=Fn17994(m,l0,b+16,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
d=0
e=g
goto b
a:return 0
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9125855,36,8430235)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,6,524294,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=h
goto d
g:j=f
goto h
i:k=0
d=k
e=k
goto b
j:d=c
e=0
goto b
k:l=0
goto l
m:d=c
e=0
goto b
n:d=c
e=0
goto b
}
func Fn18754(m*base.Module,l0 int32){a:=m.M
var o,p,q,i,b,j,k,c,r,s,t,u,v,g,d,w int32
var x,y,z,A,h,e,B,C,D,E,F,l,f,G,H,I int32
var J,n,K,L,N,O int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
i= *_i32(a,uint32(l0)+8)
if i!= -1{goto d
}
e:K= *_i32(a,uint32(l0)+4)
Fn18829(m,K,9131873,306)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18829(m,l0,9131873,307)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=m.G0
m.G0=O+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=64
j=i+1
f:k= *_i32(a,uint32(l0))
c= *_i32(a,uint32(k+b-56))
if c!=0{goto g
}
g=k
h:d= *_i32(a,uint32(g+b-40))
if d!=0{goto i
}
h=g
j:e= *_i32(a,uint32(h+b-24))
if e!=0{goto k
}
l=h
l:f= *_i32(a,uint32(l+b-8))
if f!=0{goto m
}
b:n=j-1
if n!=0{b=b- -64
j=n
goto f
}
goto e
g:r= *_i32(a,uint32(c)+20)
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18829(m,c,9131873,715)
a=m.M
u=m.ExcPending
if u==0{v= *_i32(a,uint32(l0))
g=v
goto h
}
a:return
i:w= *_i32(a,uint32(d)+20)
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18829(m,d,9131873,715)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0))
h=A
goto j
k:B= *_i32(a,uint32(e)+20)
C= *_i32(a,uint32(B)+4)
m.T0[C].(func(*base.Module,int32))(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,e,9131873,715)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0))
l=F
goto l
m:G= *_i32(a,uint32(f)+20)
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32))(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18829(m,f,9131873,715)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn18965(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,d,c,r,s,t,g,u,v,w,x,y,z,A,j,B int32
var k,C,D,l,E,n,F,G,H,e,I,h,f,J,K,L int32
var b,N,o,p,O,P,Q,R,i int32
_=x
q=m.G0
d=q-128
m.G0=d
c=Fn18739(m,l0,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto h
}
base.MemoryFill(m,d+12,int32(0),int32(116))
if l2!=0{goto d
}
v=Fn18738(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto d
}
x=Fn18804(m,64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d: *_i32(a,uint32(d)+32)=l1
z= *_i32(a,uint32(c)+16)
A= *_i32(a,uint32(z))
if base.B2i32(A==1)==0{goto b
}
j= *_i32(a,uint32(c)+4)
if j==0{goto i
}
B= *_i32(a,uint32(j)+8)
k=B
j:if k!=0{goto e
}
C= *_i32(a,uint32(c)+16)
D= *_i32(a,uint32(C))
if base.B2i32(D==1)==0{goto b
}
l= *_i32(a,uint32(c)+4)
if l==0{goto k
}
E= *_i32(a,uint32(l)+8)
n=E
l:if n!=0{goto e
}
F= *_i32(a,uint32(c)+4)
Fn19455(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e:H= *_i32(a,uint32(c)+4)
e=Fn19446(m,H,d+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e== -1{goto b
}
h= *_i32(a,uint32(c)+4)
f=0
if h==f{b=f
goto c
}
if e<0{b=f
goto c
}
J= *_i32(a,uint32(h))
if J<=e{b=f
goto c
}
K= *_i32(a,uint32(h)+4)
L= *_i32(a,uint32(K+e<<2))
b=L
c:if b==0{goto b
}
N= *_i32(a,uint32(b)+8)
o=1
p=N+o
*_i32(a,uint32(b)+8)=p
O=int32(*_u8(a,uint32(b)+104))
if O&o==0{goto f
}
P=Fn18952(m,b,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto f
}
Fn18963(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:i=0
g:m.G0=d+128
return i
a:return 0
h:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,15,786691,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=g
goto g
i:k=1
goto j
k:n=1
goto l
f:if p!=0{i=b
goto g
}
goto b
goto b
}
func Fn19114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,f,t,k,l,d,u,e,v,c,w,n,o,g,p int32
var h,x,y,z,A,B,C,D,i,E,q,F,G,r,H,I int32
var s int32
if l3!=0{goto c
}
if l2!=0{goto d
}
f=0
e:t=28164128
k=int32(*(*uint8)(unsafe.Add(a,_consts[167])))
if k!=0{goto f
}
l=0
g:if k!=0{goto h
}
d=9361711
i:u=m.G0
e=u-1024
m.G0=e
v=int32(*(*uint8)(unsafe.Add(a,_consts[167])))
c=Fn19486(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto j
}
n= -1
if v!=0{goto k
}
o=d
l:if d!=0{goto m
}
g=o
n:p=1023
if p<=l1{goto o
}
h=l1
p:x=Fn19489(m,c,g,0,l0,f,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{i=n
goto b
}
if l2!=0{goto q
}
r:B=Fn19492(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18832(m,e,1024)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=B
b:Fn19488(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=i
s:m.G0=e+1024
if q!=0{goto t
}
I=Fn37997(m,l0)
a=m.M
s=I
u:return s
c:j=Fn37997(m,l3)
a=m.M
if j<l1{goto v
}
b=l1
w:if b==0{s=b
goto u
}
base.MemoryCopy(m,l0,l3,b)
return b
v:b=j
goto w
d:f=4
goto e
f:l=t
goto g
h:d=l
goto i
a:return 0
j:q= -1
goto s
k:o=28164128
goto l
m:g=d
goto n
o:h=p
goto p
q:z=Fn19491(m,c,g,0,e,f,h,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{i=n
goto b
}
goto r
t:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133923,64,8811525)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=0
Fn17930(m,9,109,r,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l1!=0{goto x
}
y:return-1
x:base.MemoryFill(m,l0,int32(0),l1)
goto y
}
func Fn19483(m*base.Module,l0 int32,l1 int32){b:=m.M
var l,a,e,n,f,o,c,p,g,q,r,s,h,d,i,t int32
var u,v,w,x,j,y,z,A,k,B,C,D int32
_,_=q,y
l=m.G0
a=l-4160
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[168])))=0
b:e=Fn17919(m,a+4152,a+4140,a+4144,a+4148,a+4136)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto c
}
d:m.G0=a+4160
return
a:return
c:f=0
base.MemoryFill(m,a+32,f,int32(4096))
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[169]))))
if o&2==f{goto e
}
f:c=Fn18850(m,a+4156,4,0)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto g
}
g=9338874
h: *(*int32)(unsafe.Add(b,uint32(a)+16))=g
q=Fn17239(m,a+32,4096,9361090,a+16)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[170])))
h=a+32
d=Fn37997(m,h)
b=m.M
i=d+h
Fn17922(m,e,s,i,4096-d)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn37997(m,i)
b=m.M
v= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[171])))
*(*int32)(unsafe.Add(b,uint32(a)))=v
w= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[172])))
*(*int32)(unsafe.Add(b,uint32(a)+4))=w
x= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[173])))
*(*int32)(unsafe.Add(b,uint32(a)+8))=x
j=u+d
y=Fn17239(m,j+(a+32),4096-j,9733587,a)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,c,9125309,41)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
k=a+32
B=Fn37997(m,k)
b=m.M
C=m.T0[l0].(func(*base.Module,int32,int32,int32)int32)(m,k,B,l1)
b=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{goto b
}
goto d
e: *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[173])))=9844351
goto f
g:g=c
goto h
}
func Fn19563(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,c,d,p,q,j,e,f,r,s,t,b,g,u,v,w int32
var x,y,z,A,B,k,C,l,D,E,n,F,G,H,I,J int32
var K,L,i,N,h int32
o=m.G0
c=o-16
m.G0=c
d=Fn17099(m,24350152)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d!=0{goto g
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9123126,66,9206584)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=0
Fn17930(m,34,524301,i,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=i
b:m.G0=c+16
return h
a:return 0
g:if l2==0{goto h
}
q= *_i32(a,uint32(l2))
j=q
i:if j<=0{h=d
goto b
}
e=0
j:f=0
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
c:g= *_i32(a,uint32(b)+4)
u=int32(*_u8(a,uint32(g)))
if u!=67{goto d
}
v=int32(*_u8(a,uint32(g)+1))
if v!=65{goto d
}
w=int32(*_u8(a,uint32(g)+2))
if w!=0{goto d
}
x=Fn19788(m,b,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto e
}
f:Fn17094(m,d,24350152)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
goto b
h:j= -1
goto i
k:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123126,78,9206584)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
Fn17930(m,34,106,n,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+12)=H
*_i32(a,uint32(c)+8)=9358681
*_i32(a,uint32(c)+4)=G
*_i32(a,uint32(c))=9358730
Fn17926(m,4,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto f
e:k=e+1
if l2==0{goto l
}
C= *_i32(a,uint32(l2))
l=C
m:if k<l{e=k
goto j
}
h=d
goto b
d:z=Fn37990(m,g,8762867)
a=m.M
if z!=0{goto k
}
A=Fn19789(m,b,d+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto f
}
goto e
l:l= -1
goto m
}
func Fn19757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,s,t,u,v,w,j,x,y,k,z,l,c,d,g int32
var A,B,C,e,D,h,E,F,G,H,I,J,K,n,o,p int32
var L,q,i int32
var r int64
_,_,_,_=v,x,F,J
f=m.G0
b=f+ -64
m.G0=b
s= *_i32(a,uint32(l1))
t=Fn16997(m,f+-8,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto d
}
e: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
v=Fn17237(m,l2,9342765,f+-48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f:k= *_i32(a,uint32(l1)+4)
if k==0{goto g
}
z= *_i32(a,uint32(k))
l=z
h:if l<=0{i=1
goto c
}
c=0
i:d=0
g= *_i32(a,uint32(l1)+4)
if g==d{e=d
goto b
}
if c<0{e=d
goto b
}
A= *_i32(a,uint32(g))
if A<=c{e=d
goto b
}
B= *_i32(a,uint32(g)+4)
C= *_i32(a,uint32(B+c<<2))
e=C
b:D= *_i32(a,uint32(e))
h=Fn19785(m,d,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h==0{goto j
}
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
F=Fn17237(m,l2,9612899,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18829(m,h,9122411,84)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(e)+4)
J=Fn19520(m,l2,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=1
o=c+n
p= *_i32(a,uint32(l1)+4)
if p==0{goto k
}
L= *_i32(a,uint32(p))
q=L
l:if o<q{c=o
goto i
}
i=n
c:m.G0=b- -64
return i
m: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
j=base.I32_wrap_i64(r)
*_i32(a,uint32(b)+44)=j
*_i32(a,uint32(b)+40)=j+1
x=Fn17237(m,l2,9539547,f+-32)
a=m.M
y=m.ExcPending
if y==0{goto f
}
a:return 0
d:r= *_i64(a,uint32(b)+56)
if 18446744069414584320<uint64(r-2147483647){goto m
}
goto e
g:l= -1
goto h
j:i=0
goto c
k:q= -1
goto l
}
func Fn20073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,j,b,k,l,n,o,g,p,e,q,r,s,t,u,h int32
var v,w,x,y,z,A,B,C,f,i,D,E,F,G,H,I int32
var J,c int32
d=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+4)=l6
*_i32(a,uint32(b))=d
if l1==d{goto c
}
if l5!=0{goto c
}
k=Fn18929(m,l1,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto c
}
c=0
b:m.G0=b+16
return c
c:if l4==0{goto d
}
n=Fn18929(m,l4,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
c=0
goto b
a:return 0
d:g= *_i32(a,uint32(b)+12)
if g!=0{goto g
}
x= *_i32(a,uint32(l0))
if x==0{c=1
goto b
}
h:if l2==0{goto e
}
y=Fn18929(m,l2,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto e
}
c=0
goto b
g:p= *_i32(a,uint32(b))
e=Fn18468(m,l7,g,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0))
Fn18459(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e!=0{goto i
}
h=0
j: *_i32(a,uint32(l0))=h
Fn18470(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0))
if w==0{c=0
goto b
}
goto h
i:t=Fn18458(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=t
goto j
e:if l3==0{f=l6
goto f
}
if l6!=0{f=l6
goto f
}
A=Fn18929(m,l3,b+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto k
}
C= *_i32(a,uint32(b)+4)
f=C
f:i=0
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(b))
G=Fn20072(m,D,E,f,F,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto l
}
I= *_i32(a,uint32(l0))
Fn18459(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0))=0
c=i
goto b
k:c=0
goto b
l:c=1
goto b
}
func Fn20462(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,F,b,e,q,f,j,r,k,G,d,s,t,u,H,I int32
var J,K,g,l,L,n,N,v,w,O,x,P,h,o,Q,p int32
var R,y,z,S,A,B,T,U,V,C,D,W,X,E,Y,c int32
i=0
F=m.G0
b=F-16
m.G0=b
if l0==i{goto c
}
e=1
if l1==0{c=e
goto b
}
q= *_i32(a,uint32(l1))
if q==0{c=e
goto b
}
f=l1
j=q
r=i
k=i
e:G=Fn37990(m,8999766,j)
a=m.M
if G!=0{goto f
}
if k!=0{goto g
}
d=f
s=f
h:t=f+20
u= *_i32(a,uint32(t))
if u!=0{f=t
j=u
r=d
k=s
goto e
}
if d==0{c=e
goto b
}
*_i32(a,uint32(b)+12)=0
H= *_i32(a,uint32(d)+4)
if H!=4{goto c
}
I=Fn18929(m,d,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto i
}
K= *_i32(a,uint32(b)+12)
g=K
l=9325985
j:L=int32(*_i8(a,uint32(g)))
n=Fn18778(m,L)
a=m.M
N=int32(*_i8(a,uint32(l)))
v=Fn18778(m,N)
a=m.M
if n!=v{x=v
goto k
}
w=1
O=int32(*_u8(a,uint32(g)))
if O!=0{g=g+w
l=l+w
goto j
}
x=n
k:if n-x!=0{goto l
}
B=0
m: *_i32(a,uint32(l0)+384)=B
c=e
b:m.G0=b+16
return c
c:c=0
goto b
d:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9122646,D,8567687)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
E=0
Fn17930(m,57,C,E,E)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
g:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9110081,38,8672524)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b))=j
Fn17930(m,57,252,9040380,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=0
goto b
f:d=r
s=k
goto h
a:return 0
i:C=103
D=220
goto d
l:P= *_i32(a,uint32(b)+12)
h=P
o=9306199
n:Q=int32(*_i8(a,uint32(h)))
p=Fn18778(m,Q)
a=m.M
R=int32(*_i8(a,uint32(o)))
y=Fn18778(m,R)
a=m.M
if p!=y{A=y
goto o
}
z=1
S=int32(*_u8(a,uint32(h)))
if S!=0{h=h+z
o=o+z
goto n
}
A=p
o:if p-A==0{B=1
goto m
}
C=104
D=228
goto d
}
func Fn20663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,w,b,x,y,z,A,B,C,l,e,n,g,o,D,E int32
var h,p,q,i,r,F,f,s,t,j,u,v,c,G int32
var H,k int64
d=0
w=m.G0
b=w-144
m.G0=b
x=Fn17987(m,l3,l4,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=1{c=d
goto a
}
z=Fn17992(m,l3,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=1{c=d
goto a
}
B=Fn17997(m,l3,b,136)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=1{c=d
goto a
}
H= *_i64(a,uint32(b))
base.MemoryFill(m,l0,int32(0),int32(1024))
l=256-l5
if 255<uint32(l){c=1
goto a
}
e=l
n=8
k=H
c:g=n
d:if g==136{goto e
}
h=g
f:p=h+1
q=int32(*_u8(a,uint32(h+b)))
if uint32(e)<uint32(q){g=p
goto d
}
i=2
r=l0+q<<(uint(i)%32)
F= *_i32(a,uint32(r))
*_i32(a,uint32(l0+e<<(uint(i)%32)))=F
f=1
s=base.I32_wrap_i64(k)<<(uint(f)%32)&i
t=f-s
j=t>>31
*_i32(a,uint32(b)+140)=j
u=j^ -1
*_i32(a,uint32(b)+140)=u
*_i32(a,uint32(r))=u&t|j&(s^8380418)
v=e+f
if v!=256{e=v
n=p
k=int64(uint64(k)>>1)
goto c
}
c=f
a:Fn18832(m,b,136)
a=m.M
G=m.ExcPending
if G==0{m.G0=b+144
return c
}
b:return 0
e:o=0
D=Fn17997(m,l3,b,136)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{c=o
goto a
}
h=o
goto f
}
func Fn21487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,o,p,q,b,r,h,s,t,u,i,v,j,k,w,x int32
var y,g,e,z,A,B,l,n,C,D,E,F,c int32
var f int64
d=0
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-48
m.G0=b
f=0
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
if l3==0{c=d
goto b
}
if l4==0{c=d
goto b
}
r= *_i32(a,uint32(l0)+16)
switch r{case 0:goto e
case 1:goto f
default:c=d
}
b:m.G0=b+48
return c
d:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(b)+44)=g
e=Fn18826(m,g,9129421,604)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{c=d
goto b
}
A=Fn21485(m,l0,e,b+44,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(b)+44)
if l4==l{goto g
}
n=0
h:if n==0{goto i
}
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=8581150
D=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,l2,2,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18831(m,e,l4,9129421,618)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=D
goto b
f:y= *_i32(a,uint32(l0)+32)
g=y
goto c
e:h= *_i32(a,uint32(l0)+4)
if h!=0{goto j
}
k:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9129421,446,8877483)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,57,128,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=d
goto b
l:j=0
k= *_i32(a,uint32(h)+8)
if k==j{g=j
goto c
}
w=Fn17770(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=int32(uint32(w+7)>>3)
goto c
j:s= *_i32(a,uint32(l0)+8)
if s!=0{goto l
}
goto k
a:return 0
g:n=A
goto h
i:Fn18831(m,e,l,9129421,609)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=d
goto b
}
func Fn21679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32)int32{a:=m.M
var k,l,n,o,p,q,r,s,t,u,v,w,x,y,g,z int32
var A,B,C,D,E,F,G,b,h,i,j,c,H,I,J,K int32
var d,e,L,N,O,P,Q,R,S,T,f int32
if l1!=0{goto g
}
n=Fn18866(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{return 0
}
h:p=Fn21668(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto i
}
if l13==0{goto c
}
r=Fn21664(m,l0,3,l13,l14)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto c
}
return 0
g:k=Fn18863(m,l0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto h
}
return 0
a:return 0
i:return 0
c:if l11==0{goto j
}
t=Fn21664(m,l0,2,l11,l12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{return 0
}
j:if l15==0{goto k
}
v=Fn21665(m,l0,2,l15)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{return 0
}
k:if l9==0{goto l
}
x=Fn21664(m,l0,1,l9,l10)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{return 0
}
l:if l7!=0{goto m
}
n:if l5==0{goto d
}
B=Fn21663(m,l0,-1,l5,l6)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto d
}
return 0
b:return f
m:g=0
z=Fn21664(m,l0,g,l7,l8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{f=g
goto b
}
goto n
d:D=Fn21668(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto o
}
F=Fn21665(m,l0,-1,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto p
}
if l16==0{goto e
}
b=0
h= *_i32(a,uint32(l0)+4)
if h==b{goto q
}
c=h
r:H=int32(*_u8(a,uint32(l0)+24))
if H&1!=0{goto s
}
K= *_i32(a,uint32(l0)+8)
d=c+K
f:e=d
t: *_i32(a,uint32(l16))=e
if e!=0{goto e
}
return 0
o:return 0
p:return 0
e:L=Fn21663(m,l0,-1,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto u
}
O=Fn21669(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto v
}
Q=Fn21669(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{f=0
goto b
}
S=Fn18868(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=base.B2i32(S!=0)
goto b
q:i= *_i32(a,uint32(l0))
if i==0{d=b
goto f
}
j= *_i32(a,uint32(i)+4)
if j==0{d=b
goto f
}
c=j
goto r
s:I= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(l0)+8)
e=c+I-J
goto t
u:return 0
v:return 0
}
func Fn21956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,h,i,e,j,k,l,n,o,p,q,f,r int32
var s,t,u,v,w,x,y,z,A,B,C int32
b=Fn18843(m,l0,28,9121716,744)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e:return 0
a:return 0
d: *_i64(a,uint32(b)+16)=0
c= *_i32(a,uint32(l0)+4)
if c==0{goto b
}
d=Fn18840(m,c,9121716,750)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{goto b
}
Fn18829(m,b,9121716,751)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:e= *_i32(a,uint32(l0)+16)
if e==0{goto f
}
switch l1&3{case 0:goto g
default:case 3:goto h
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121716,776,8688316)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17930(m,57,250,9031260,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *_i32(a,uint32(b)+4)
Fn18829(m,w,9121716,80)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+16)
Fn18570(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+20)
Fn18570(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,b,9121716,83)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
f:j= *_i32(a,uint32(l0)+20)
if j==0{goto i
}
k= *_i32(a,uint32(b)+4)
Fn18829(m,k,9121716,760)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,b,9121716,761)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
i:return b
h:o=Fn18599(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=o
q= *_i32(a,uint32(l0)+20)
f=Fn18599(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+20)=f
if f==0{goto c
}
s= *_i32(a,uint32(b)+16)
if s==0{goto c
}
return b
g: *_i32(a,uint32(b)+24)=0
return b
}
func Fn22089(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,r,h,k,i,f,d,e,s,t,u,l,v,w,x,b int32
var c,n,o,y,z,A,B,C,p,D,E,q,F,G,g int32
j=0
r=m.G0
h=r-16
m.G0=h
if l0==j{goto g
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
i=l1
f=k
d=j
e=j
h:s=int32(*_u8(a,uint32(f)))
switch s-98{case 0:goto i
default:b=d
c=e
case 17:goto j
}
c:n=i+20
o= *_i32(a,uint32(n))
if o!=0{i=n
f=o
d=b
e=c
goto h
}
if c==0{goto e
}
y= *_i32(a,uint32(l0)+4)
z=Fn18692(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn18902(m,c,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto e
}
g=0
d:m.G0=h+16
return g
g:g=0
goto d
b:g=1
goto d
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9109098,l,8675178)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(h))=f
Fn17930(m,57,252,9040380,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
goto d
j:u=Fn37990(m,8873217,f+1)
a=m.M
if u!=0{b=d
c=e
goto c
}
if e==0{b=d
c=i
goto c
}
l=74
goto f
i:t=Fn37990(m,8870662,f+1)
a=m.M
if t!=0{b=d
c=e
goto c
}
if d==0{b=i
c=e
goto c
}
l=50
goto f
a:return 0
e:if b==0{goto b
}
p= *_i32(a,uint32(l0+8))
if p!=0{goto k
}
q=0
l:F=Fn18897(m,b,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{g=0
goto d
}
goto b
k:D=Fn18081(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=D
goto l
}
func Fn22822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,Z,b,A,B,C,aa,ab,ac,D,c,ad,ae,k,e int32
var l,af,n,ag,E,F,ah,G,f,o,ai,p,aj,H,I,ak int32
var J,g,q,al,r,am,K,L,an,N,ao,ap,s,h,t,aq int32
var u,ar,O,P,as,Q,i,v,at,w,au,R,S,av,T,j int32
var x,aw,y,ax,U,V,ay,W,d int32
var z int64
X=m.G0
Y=m.G4
if X-Y<65536{goto d
}
Z=m.G0
b=Z-48
m.G0=b
A=0
*_i32(a,uint32(b)+44)=A
z=0
*_i64(a,uint32(b)+32)=z
*_i64(a,uint32(b)+24)=z
*_i64(a,uint32(b)+16)=z
if l0==A{goto a
}
B= *_i32(a,uint32(l0))
if B==0{goto a
}
C= *_i32(a,uint32(l0)+12)
if C==0{goto a
}
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+4)=6
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+8)=b+44
aa=m.T0[C].(func(*base.Module,int32,int32)int32)(m,B,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
if aa==0{goto a
}
if b==0{goto f
}
ac= *_i32(a,uint32(b)+16)
D=base.B2i32(ac!= -1)
g:if D==0{goto a
}
c= *_i32(a,uint32(b)+44)
if c==0{goto a
}
ad=int32(*_u8(a,uint32(c)))
if ad!=49{goto c
}
ae=int32(*_u8(a,uint32(c)+1))
if ae!=0{goto c
}
d=1
b:m.G0=b+48
return d
d:base.Wasm_trap_unreachable()
for{}
a:d=1
goto b
e:return 0
f:D=0
goto g
c:k=1
e=c
l=8578816
h:af=int32(*_i8(a,uint32(e)))
n=Fn18778(m,af)
a=m.M
ag=int32(*_i8(a,uint32(l)))
E=Fn18778(m,ag)
a=m.M
if n!=E{G=E
goto i
}
F=1
ah=int32(*_u8(a,uint32(e)))
if ah!=0{e=e+F
l=l+F
goto h
}
G=n
i:if n-G==0{d=k
goto b
}
f=c
o=8879606
j:ai=int32(*_i8(a,uint32(f)))
p=Fn18778(m,ai)
a=m.M
aj=int32(*_i8(a,uint32(o)))
H=Fn18778(m,aj)
a=m.M
if p!=H{J=H
goto k
}
I=1
ak=int32(*_u8(a,uint32(f)))
if ak!=0{f=f+I
o=o+I
goto j
}
J=p
k:if p-J==0{d=k
goto b
}
g=c
q=8746113
l:al=int32(*_i8(a,uint32(g)))
r=Fn18778(m,al)
a=m.M
am=int32(*_i8(a,uint32(q)))
K=Fn18778(m,am)
a=m.M
if r!=K{N=K
goto m
}
L=1
an=int32(*_u8(a,uint32(g)))
if an!=0{g=g+L
q=q+L
goto l
}
N=r
m:if r-N==0{d=k
goto b
}
ao=int32(*_u8(a,uint32(c)))
if ao!=48{goto n
}
ap=int32(*_u8(a,uint32(c)+1))
if ap==0{d=0
goto b
}
n:s=0
h=c
t=8699616
o:aq=int32(*_i8(a,uint32(h)))
u=Fn18778(m,aq)
a=m.M
ar=int32(*_i8(a,uint32(t)))
O=Fn18778(m,ar)
a=m.M
if u!=O{Q=O
goto p
}
P=1
as=int32(*_u8(a,uint32(h)))
if as!=0{h=h+P
t=t+P
goto o
}
Q=u
p:if u-Q==0{d=s
goto b
}
i=c
v=8905609
q:at=int32(*_i8(a,uint32(i)))
w=Fn18778(m,at)
a=m.M
au=int32(*_i8(a,uint32(v)))
R=Fn18778(m,au)
a=m.M
if w!=R{T=R
goto r
}
S=1
av=int32(*_u8(a,uint32(i)))
if av!=0{i=i+S
v=v+S
goto q
}
T=w
r:if w-T==0{d=s
goto b
}
j=c
x=8866974
s:aw=int32(*_i8(a,uint32(j)))
y=Fn18778(m,aw)
a=m.M
ax=int32(*_i8(a,uint32(x)))
U=Fn18778(m,ax)
a=m.M
if y!=U{W=U
goto t
}
V=1
ay=int32(*_u8(a,uint32(j)))
if ay!=0{j=j+V
x=x+V
goto s
}
W=y
t:if y-W==0{d=s
goto b
}
goto a
goto a
}
func Fn22842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,c,i,j,w,x,k,y,l,n,z,A,B,e,o int32
var p,q,f,g,d,r,C,D,s,E,t,u,v,F,G,H int32
if 1073741824<=uint32(l3){goto c
}
f=l1
g=l2
d=l3
d:if d!=0{goto e
}
f:return 1
c:h=l0+32
b=l1
c=l2
i=l3
g:j= *_i32(a,uint32(l0)+52)
if j!=0{goto h
}
l= *_i32(a,uint32(l0)+48)
n= *_i32(a,uint32(l0)+116)
z=int32(*_u8(a,uint32(l0)+80))
if z&2!=0{goto i
}
Fn20207(m,c,b,1073741824,n,h,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:e=1073741824
o=b+e
p=c+e
q=i-e
if i<e{b=o
c=p
i=q
goto g
}
f=o
g=p
d=q
goto d
h:w= *_i32(a,uint32(l0)+116)
x=int32(*_u8(a,uint32(l0)+80))
k=1
m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,c,b,1073741824,w,h,int32(uint32(x)>>(uint(k)%32))&k)
a=m.M
y=m.ExcPending
if y==0{goto b
}
a:return 0
i:Fn20206(m,c,b,1073741824,n,h,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
e:r= *_i32(a,uint32(l0)+52)
if r!=0{goto j
}
t=l0+32
u= *_i32(a,uint32(l0)+48)
v= *_i32(a,uint32(l0)+116)
F=int32(*_u8(a,uint32(l0)+80))
if F&2!=0{goto k
}
Fn20207(m,g,f,d,v,t,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto f
j:C= *_i32(a,uint32(l0)+116)
D=int32(*_u8(a,uint32(l0)+80))
s=1
m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,g,f,d,C,l0+32,int32(uint32(D)>>(uint(s)%32))&s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 1
k:Fn20206(m,g,f,d,v,t,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 1
}
func Fn22929(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,n,o,p,d,q,e,r,s,t,u,v,f,w,x int32
var y,z,A,g,B,h,C,i,j,c,D,k int32
l=m.G0
b=l-112
m.G0=b
n=256
*_u16(a,uint32(b)+28)=uint16(n)
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+16)=70
*_i32(a,uint32(b)+8)=l0
o= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d= *_i32(a,uint32(b)+12)
if d==0{goto c
}
q= *_i32(a,uint32(b)+24)
e=0
*_u8(a,uint32(d+q))=uint8(e)
r= *_i32(a,uint32(b)+20)
if r==e{goto c
}
s=int32(*_u8(a,uint32(b)+29))
if s&4!=0{goto c
}
t=Fn22875(m,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=t
d:w=int32(*_u8(a,uint32(b)+28))
if w!=7{goto a
}
x=int32(*_u8(a,uint32(l0)+87))
if x!=0{goto a
}
y=int32(*_u8(a,uint32(l0)+88))
if y!=0{goto a
}
z=1
*_u8(a,uint32(l0)+87)=uint8(z)
A= *_i32(a,uint32(l0)+200)
if 0<A{goto e
}
f:g=0
*_u16(a,uint32(l0)+308)=uint16(g)
B= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=B+1
h= *_i32(a,uint32(l0)+268)
if h==g{goto a
}
Fn22913(m,h,8402340,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
i= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(i)+12)=7
j= *_i32(a,uint32(i)+168)
if j==0{goto a
}
c=j
g: *_i32(a,uint32(c)+12)=7
D= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=D+1
k= *_i32(a,uint32(c)+168)
if k!=0{c=k
goto g
}
a:m.G0=b+112
return f
b:return 0
c:v= *_i32(a,uint32(b)+12)
f=v
goto d
e: *_i32(a,uint32(l0)+296)=1
goto f
}
func Fn23086(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,j,c,g,d,e,k,h,l,n,o,i,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
_,_,_=l,B,D
b= *_i32(a,uint32(l0)+408)
if b!=0{goto e
}
f:return
e:f=0
*_i32(a,uint32(l0)+408)=f
j= *_i32(a,uint32(l0)+384)
if f<j{goto g
}
h:q= *_i32(a,uint32(l0)+356)
if uint32(q)<=uint32(b){goto c
}
r= *_i32(a,uint32(l0)+348)
if uint32(r)<=uint32(b){goto i
}
t= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(t){goto c
}
u= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=u
*_i32(a,uint32(l0)+336)=b
b: *_i32(a,uint32(l0)+384)=0
goto f
g:c=b
g=0
j:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+8)
if e==0{goto d
}
k= *_i32(a,uint32(e))
h= *_i32(a,uint32(k+l1))
if h==0{goto d
}
l=m.T0[h].(func(*base.Module,int32)int32)(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d: *_i32(a,uint32(d)+20)=0
Fn22950(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=g+1
p= *_i32(a,uint32(l0)+384)
if i<p{c=c+4
g=i
goto j
}
goto h
a:return
c:v= *_i32(a,uint32(l0)+528)
if v!=0{goto k
}
x= *(*int32)(unsafe.Add(a,_consts[174]))
if x!=0{goto l
}
m:F= *(*int32)(unsafe.Add(a,_consts[175]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:s= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=s
*_i32(a,uint32(l0)+344)=b
goto b
k:Fn22852(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
l:y= *(*int32)(unsafe.Add(a,_consts[176]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=E-1
goto m
}
func Fn23228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,c,b,i,e,g,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,d,h int32
_,_=y,A
f= *_i32(a,uint32(l1))
if f!=0{goto g
}
h:return
g:c=l1
b=f
i:if l2<0{goto d
}
i= *_i32(a,uint32(b))
if i!=l2{goto b
}
e= *_i32(a,uint32(b)+4)
if e<0{goto b
}
if 31<uint32(e){goto d
}
if int32(uint32(l3)>>(uint(e)%32))&1!=0{goto b
}
d:g= *_i32(a,uint32(b)+12)
if g!=0{goto j
}
k:l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c))=l
if l0==0{goto e
}
n= *_i32(a,uint32(l0)+356)
if uint32(n)<=uint32(b){goto f
}
o= *_i32(a,uint32(l0)+348)
if uint32(o)<=uint32(b){goto l
}
q= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(q){goto f
}
r= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=r
*_i32(a,uint32(l0)+336)=b
d=c
a:h= *_i32(a,uint32(d))
if h!=0{c=d
b=h
goto i
}
goto h
b:d=b+16
goto a
j:j= *_i32(a,uint32(b)+8)
m.T0[g].(func(*base.Module,int32))(m,j)
a=m.M
k=m.ExcPending
if k==0{goto k
}
c:return
e:u= *(*int32)(unsafe.Add(a,_consts[174]))
if u!=0{goto m
}
n:C= *(*int32)(unsafe.Add(a,_consts[175]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
d=c
goto a
f:s= *_i32(a,uint32(l0)+528)
if s==0{goto e
}
Fn22852(m,l0,b)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
d=c
goto a
l:p= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+344)=b
d=c
goto a
m:v= *(*int32)(unsafe.Add(a,_consts[176]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=B-1
goto n
}
func Fn23247(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,i,j,d,k,l,e,n,o,p,f,q,g,r,s,t int32
var u,v,w,x int32
var c float64
var h int64
_=t
if 67<=l1{goto d
}
if l1!=66{goto a
}
d=int32(*_u16(a,uint32(l0)+16))
if d&2!=0{goto b
}
if d&44==0{goto b
}
k= *_i32(a,uint32(l0)+24)
if 32<=k{goto e
}
n=Fn22914(m,l0,32,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if n!=0{goto f
}
p= *_i32(a,uint32(l0)+8)
f=p
g:Fn23240(m,f,l0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
g=1
*_u8(a,uint32(l0)+18)=uint8(g)
r=int32(*_u16(a,uint32(l0)+16))
s=r&64977|514
*_u16(a,uint32(l0)+16)=uint16(s)
if l2==g{goto b
}
t=Fn22994(m,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
b:w=int32(*_u16(a,uint32(l0)+16))
x=w&65491
*_u16(a,uint32(l0)+16)=uint16(x)
a:return
d:b=int32(*_u16(a,uint32(l0)+16))
if b&4!=0{goto a
}
if b&40==0{goto h
}
if 69<uint32(l1){goto a
}
if b&32==0{goto i
}
j:j=b&62016|4
*_u16(a,uint32(l0)+16)=uint16(j)
return
h:if b&2==0{goto a
}
Fn23038(m,l0,1)
a=m.M
i=m.ExcPending
if i==0{return
}
c:return
i:c= *_f64(a,uint32(l0))
if base.F64_gt(base.F64_abs(c),float64(9.223372036854775e+18))!=0{goto a
}
if base.F64_ne(c,base.F64_trunc(c))!=0{goto a
}
h=base.I64_trunc_sat_f64_s(c)
if 18446744073709551613<uint64(h+9223372036854775807){goto a
}
*_i64(a,uint32(l0))=h
goto j
f:v=0
*_u8(a,uint32(l0)+18)=uint8(v)
goto b
e:l=d&45
*_u16(a,uint32(l0)+16)=uint16(l)
e= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=e
f=e
goto g
}
func Fn23297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,c,o,h,p,i,q,j,r,g,b,s,t,u,k,l int32
var v,d,w,e,x,y,z,f int32
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0)+48)
if uint32(o)<uint32(l1){goto d
}
i= *_i32(a,uint32(l0))
q= *_i32(a,uint32(i)+220)
j=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l1,c+12,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if j!=0{goto e
}
g= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(g)+8)
s=int32(*_u8(a,uint32(b)))
if s!=0{goto c
}
t= *_i32(a,uint32(b)+4)
if t!=l1{goto f
}
g:l=Fn23221(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l==0{goto c
}
d= *_i32(a,uint32(b)+72)
w=int32(*_u8(a,uint32(d)+28))
if w&32!=0{goto h
}
Fn22906(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i: *_i32(a,uint32(l2))=0
f=l
b:m.G0=c+16
return f
d: *_i32(a,uint32(l2))=0
*_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=75617
*_i32(a,uint32(c))=8713303
h=11
Fn22847(m,h,9158234,c)
a=m.M
p=m.ExcPending
if p==0{f=h
goto b
}
a:return 0
e: *_i32(a,uint32(l2))=0
f=j
goto b
c: *_i32(a,uint32(l2))=b
f=0
goto b
f: *_i32(a,uint32(b)+72)=g
*_i32(a,uint32(b)+52)=l0
*_i32(a,uint32(b)+4)=l1
u= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+56)=u
if l1==1{goto j
}
k=0
k: *_u8(a,uint32(b)+9)=uint8(k)
goto g
j:k=100
goto k
h:e= *_i32(a,uint32(d)+20)
x= *_i32(a,uint32(e)+144)
*_i32(a,uint32(e)+144)=d
*_i32(a,uint32(d)+16)=x
y= *_i32(a,uint32(e)+128)
*_i32(a,uint32(e)+128)=y-1
goto i
}
func Fn23359(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,c,t,h,u,i,d,b,j,v,w,k,l,n,o int32
var p,e,q,r,x,f int32
g=0
s=m.G0
c=s-16
*_i64(a,uint32(l1)+40)=4607182418800017408
t=int32(*_u8(a,uint32(l0)+20))
if t==g{f=g
goto a
}
*_i64(a,uint32(c)+8)=0
h= *_i32(a,uint32(l1))
if 0<h{goto c
}
d: *_i64(a,uint32(l1)+48)=2147483647
*_i64(a,uint32(l1)+40)=4746794007244308480
return 0
a:return f
e: *_i64(a,uint32(l1)+48)=20
*_i64(a,uint32(l1)+40)=4626322717216342016
n= *_i32(a,uint32(l1)+16)
o=n+l<<3
p=1
*_u8(a,uint32(o-4))=uint8(p)
*_i32(a,uint32(o-8))=p
e=0
q= *_i32(a,uint32(c)+12)
if q==e{f=e
goto a
}
r=n+q<<3
x=1
*_u8(a,uint32(r-4))=uint8(x)
*_i32(a,uint32(r-8))=2
f=e
goto a
c:u= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l0)+21))
d=0
b=u
f:j= *_i32(a,uint32(b))
if j<i{goto b
}
v=int32(*_u8(a,uint32(b+4)))
if v!=2{goto b
}
w=int32(*_u8(a,uint32(b+5)))
if w==0{goto g
}
*_i32(a,uint32(c+8+(j-i)<<2))=d+1
b:k=d+1
if h!=k{d=k
b=b+12
goto f
}
l= *_i32(a,uint32(c)+8)
if l!=0{goto e
}
goto d
g:return 19
}
func Fn23572(m*base.Module,l0 int32)int32{a:=m.M
var b,j,c,k,g,d,h,e,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,i,C,f,D,E int32
b=l0
a:j=int32(*_u8(a,uint32(b)))
c=j
g:switch c-139{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto b
case 29:goto i
case 31:goto j
case 33:goto k
case 38:goto c
case 39:goto l
default:}
if c==36{goto m
}
b:A=int32(*_u16(a,uint32(b)+5))
if A&1056!=0{goto n
}
if c==176{goto o
}
d:C=int32(*_u8(a,uint32(b)+1))
f=C
e:return base.I32_extend8_s(f)
m:D= *_i32(a,uint32(b)+8)
E=Fn23415(m,D,0)
a=m.M
return base.I32_extend8_s(E)
c:y= *_i32(a,uint32(b)+20)
z= *_i32(a,uint32(y+8))
b=z
goto a
k:x=int32(*_u8(a,uint32(b)+1))
if x!=88{goto b
}
goto c
l:s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(s)+20)
u= *_i32(a,uint32(t)+20)
v=int32(*_i16(a,uint32(b)+32))
w= *_i32(a,uint32(u+v<<4+8))
b=w
goto a
h:p= *_i32(a,uint32(b)+20)
q= *_i32(a,uint32(p)+20)
r= *_i32(a,uint32(q+8))
b=r
goto a
f:h=68
e=int32(*_i16(a,uint32(b)+32))
if e<0{f=h
goto e
}
l=int32(*_i16(a,uint32(d)+34))
if l<=e{f=h
goto e
}
n= *_i32(a,uint32(d)+4)
o=int32(*_u8(a,uint32(n+e*12)+5))
return base.I32_extend8_s(o)
j:g= *_i32(a,uint32(b)+44)
if g==0{goto b
}
d=g
goto f
i:k= *_i32(a,uint32(b)+44)
d=k
goto f
n:B= *_i32(a,uint32(b+12))
b=B
goto a
o:i=int32(*_u8(a,uint32(b)+2))
if i!=176{c=i
goto g
}
goto d
goto d
}
func Fn23578(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,d,b,k,e,l,n,o,f,c,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,g int32
var I,J int32
_,_=A,C
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
d= *_i32(a,uint32(l0)+8)
b=Fn23559(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if b==0{goto a
}
e= *_i32(a,uint32(d))
l=int32(*_u8(a,uint32(e)+87))
if l!=0{goto d
}
G= *_i32(a,uint32(d)+104)
H= *_i32(a,uint32(d)+108)
g=G+H*20
*_i32(a,uint32(g-4))=b
I=247
*_u8(a,uint32(g-19))=uint8(I)
a:J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:n= *_i32(a,uint32(e)+528)
if n!=0{goto a
}
o= *_i32(a,uint32(b))
f=o-1
*_i32(a,uint32(b))=f
if f!=0{goto a
}
c= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(c)+356)
if uint32(p)<=uint32(b){goto e
}
q= *_i32(a,uint32(c)+348)
if uint32(q)<=uint32(b){goto f
}
s= *_i32(a,uint32(c)+352)
if!(uint32(b)<uint32(s)){t= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=t
*_i32(a,uint32(c)+336)=b
goto a
}
e:u= *_i32(a,uint32(c)+528)
if u!=0{goto g
}
w= *(*int32)(unsafe.Add(a,_consts[174]))
if w!=0{goto h
}
i:E= *(*int32)(unsafe.Add(a,_consts[175]))
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
f:r= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=r
*_i32(a,uint32(c)+344)=b
goto a
g:Fn22852(m,c,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
h:x= *(*int32)(unsafe.Add(a,_consts[176]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=D-1
goto i
}
func Fn24064(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,g,p,q,d,r,s,b,t,j,e,c,u,v,k int32
var l,n,h,w,x,y,z,A,B,C,D,E,F,i int32
_,_=A,C
f=0
o= *_i32(a,uint32(l0))
g= *_i32(a,uint32(o)+16)
p=base.I32_div_s(g+3,int32(2))
q= *_i32(a,uint32(l0)+8)
if q!=0{goto c
}
d=p<<3
r=Fn22857(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
f:if d==0{goto c
}
*_i32(a,uint32(l0)+8)=7
c:if l1!=0{h=f
goto b
}
i=f
d:return i
b:w= *(*int32)(unsafe.Add(a,_consts[174]))
if w!=0{goto g
}
h:E= *(*int32)(unsafe.Add(a,_consts[175]))
m.T0[E].(func(*base.Module,int32))(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=h
goto d
i:if d!=0{goto j
}
k:if g<=0{goto l
}
j=4
e=0
c=f
m:u= *_i32(a,uint32(l1))
if c<u{goto n
}
o:k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k+1
*_i32(a,uint32(b+j+k<<2))=e
l=c
p:n=e+1
if g!=n{e=n
c=l
goto m
}
h=b
goto b
a:return 0
e:b=Fn22859(m,base.I64_extend_i32_u(d))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b!=0{goto i
}
goto f
j:base.MemoryFill(m,b,int32(0),d)
goto k
l:if l1!=0{h=b
goto b
}
i=b
goto d
q:l=c+1
goto p
n:v= *_i32(a,uint32(l1+j+c<<2))
if e==v{goto q
}
goto o
g:x= *(*int32)(unsafe.Add(a,_consts[176]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=D-1
goto h
}
func Fn24123(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,d,y,z,A,B,C,D,l,n,o,E,F,p,q int32
var r,f,b,g,s,G,c,e,t,u,H,h,v,i,w int32
var I,x,J,K int64
j= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l1)+12)
I=int64(*_i32(a,uint32(k)+8))
x= *_i64(a,uint32(l1)+24)
d= *_i32(a,uint32(l1)+96)
if x+base.I64_extend_i32_s(d)<=I{goto b
}
c: *_i32(a,uint32(l0)+36)=0
A= *_i32(a,uint32(l0)+44)
Fn24141(m,j,l1,A,l0+32)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
J= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0))=J
C= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=C
D= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+12)=D
return
e:K= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0))=K
l= *_i32(a,uint32(l0)+32)
if d<=0{i=l
goto a
}
n= *_i32(a,uint32(l0)+44)
o=n+4
E= *_i32(a,uint32(n))
F= *_i32(a,uint32(k))
p=F+base.I32_wrap_i64(x)
q=o
r=0
f=p
b=l
g=0
f:s=f+1
G=int32(*_u8(a,uint32(f)))
c=r+G-2
e=q
g:t= *_i32(a,uint32(e))
if t<c{goto h
}
if c==t{goto i
}
h=b
v=g
j:if uint32(s)<uint32(p+d){q=e
r=c
f=s
b=h
g=v
goto f
}
i=h
a:w= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=w
*_i32(a,uint32(l0)+12)=i-w
return
b:y= *_i32(a,uint32(j))
z= *_i32(a,uint32(y)+16)
if d<=z{goto e
}
goto c
d:return
h:u=e+4
if u!=o+E<<2{e=u
goto g
}
i=b
goto a
i:H=c-g+2
*_u8(a,uint32(b))=uint8(H)
h=b+1
v=c
goto j
}
func Fn24206(m*base.Module,l0 int32)int32{a:=m.M
var g,B,C,D,q,r,h,E,b,d,F,i,j,k,l,s int32
var t,u,n,v,e,w,o,G,x,H,y,I,J,p,K,L int32
var z,A,N,f int32
var c int64
g= *_i32(a,uint32(l0)+16)
B=int32(*_u8(a,uint32(g)+16))
if B!=0{goto e
}
C= *_i32(a,uint32(g)+72)
D=int32(*_u16(a,uint32(C)+4))
q=g+D*104
r= *_i32(a,uint32(q)+152)
if r!=0{goto f
}
h=0
g:E= *_i32(a,uint32(q)+156)
b=E-1
d= *_i32(a,uint32(l0)+24)
if d<0{goto a
}
F= *_i32(a,uint32(l0)+28)
if b<d{goto h
}
i=d
i:j=0
if i==j{e=j
goto c
}
k=F
l=h
s=i
j:t=int32(*_u8(a,uint32(k)))
u=int32(*_u8(a,uint32(l)))
if t==u{goto k
}
e=t-u
c:if 0<=e{goto l
}
m: *_i32(a,uint32(l0)+12)=1
a:w=0
*_i32(a,uint32(l0)+60)=w
if b==w{f=0
goto b
}
o= *_i32(a,uint32(l0)+64)
if uint32(b)<=uint32(o){goto n
}
if o!=0{goto o
}
x=64
p:c=base.I64_extend_i32_s(x)
q:if uint64(c)<uint64(base.I64_extend_i32_u(b)){c=c<<1
goto q
}
H= *_i32(a,uint32(l0)+56)
y=7
I=Fn22857(m)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
if I!=0{f=y
goto b
}
p=Fn22861(m,H,c)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
if p==0{f=y
goto b
}
*_i32(a,uint32(l0)+56)=p
*_u32(a,uint32(l0)+64)=uint32(c)
L= *_i32(a,uint32(l0)+60)
z=p
A=L
r:if b!=0{goto s
}
t:N= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=N+b
u:f=0
b:return f
e: *_i32(a,uint32(l0)+12)=1
goto u
f:h=r+1
goto g
h:i=b
goto i
k:n=1
v=s-n
if v!=0{k=k+n
l=l+n
s=v
goto j
}
e=j
goto c
l:if e!=0{goto a
}
if b<=d{goto a
}
goto m
n:G= *_i32(a,uint32(l0)+56)
z=G
A=0
goto r
o:x=o
goto p
d:return 0
s:base.MemoryCopy(m,z+A,h,b)
goto t
}
func Fn24359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,b,q,r,g,s,t,h,i,u,v,w,j,x int32
var y,k,z,e,A,B,C,D,c,E int32
var F,G,f,d,l int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
b= *_i32(a,uint32(l0)+8)
switch l2-2{case 0:goto d
case 1:goto e
default:case 6:goto f
case 8:goto g
case 12:goto h
case 14:goto i
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto j
}
A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A)+52)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l1,l2,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto k
}
c=C
a:E=m.G0
m.G0=E+32
return c
c:base.Wasm_trap_unreachable()
for{}
i:y= *_i32(a,uint32(l0))
if y==27920672{goto l
}
k=l0+17
m:z=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(l3))=z&1
c=0
goto a
f:x= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=base.B2i32(x==2)
base.MemoryCopy(m,l4,b+164,int32(98))
c=0
goto a
d:t=int32(*_u8(a,uint32(b)+317))
if t&1!=0{goto n
}
j= -1
o: *_i32(a,uint32(l3))=j
c=0
goto a
g:g=0
s=int32(*_u8(a,uint32(l0)+17))
*_i32(a,uint32(l4))=(b+16)&(g-s&1)
c=g
goto a
h:r=int32(*_u8(a,uint32(b)+316))
*_i32(a,uint32(l3))=r
c=0
goto a
e:q= *_i32(a,uint32(b)+160)
*_i32(a,uint32(l4))=q
c=0
goto a
n:h=b+296
i=b+264
F= *_i64(a,uint32(h))
G= *_i64(a,uint32(i))
f=F-G
if 9223372036854774<f{goto p
}
if f< -9223372036854774{goto q
}
u= *_i32(a,uint32(h)+8)
v= *_i32(a,uint32(i)+8)
w=base.I32_div_s(u-v,int32(1000))
d=base.I64_extend_i32_s(w)+f*1000
b:if 2147483647<=d{goto r
}
l=d
s:j=base.I32_wrap_i64(l)
goto o
p:d=9223372036854775807
goto b
q:d=int64(-9223372036854775807-1)
goto b
r:l=2147483647
goto s
l:k=b+317
goto m
j:c=48
goto a
k:return 0
}
func Fn24372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,t,e,u,v,l,h,d,i,w,x,y,z,g,n int32
var o,f,p,j,c,A,q,B,C,D,E,k,F,G,H,I int32
var b int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
e=t-16
m.G0=e
if l2!=2{goto d
}
u=int32(*_u8(a,uint32(l0)+17))
if u&1!=0{goto d
}
v= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(v)+8)
if l==0{goto f
}
h=l
d= -1
g:i= *_i32(a,uint32(h)+160)
if i==0{f=d
goto b
}
w= *_i32(a,uint32(i))
x= *_i32(a,uint32(w)+52)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l1,2,e+12,0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y!=0{f=d
goto b
}
g= *_i32(a,uint32(e)+12)
if g<0{f=d
goto b
}
if g<d{goto h
}
n=d
i:if d<0{goto j
}
o=n
k:f=o
b:p= *_i32(a,uint32(h))
if p!=0{h=p
d=f
goto g
}
j=f
l: *_i32(a,uint32(l3))=j
c=0
if l1==c{b=c
goto a
}
A=int32(*_u8(a,uint32(l1)+1075))
if A&64==0{b=c
goto a
}
q= *_i32(a,uint32(l1)+2064)
if q!=0{goto m
}
if l0==0{b=c
goto a
}
n:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+8)
if D<=0{b=c
goto a
}
*_i32(a,uint32(e))=j
Fn24491(m,l1,l0,8567459,e)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
b=c
a:m.G0=e+16
return b
e:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(l0)+4)
if k==0{goto o
}
F= *_i32(a,uint32(k))
G= *_i32(a,uint32(F)+52)
H=m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k,l1,l2,l3,l4)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
b=H
goto a
f:j= -1
goto l
c:return 0
h:n=g
goto i
j:o=g
goto k
m:if l0==0{b=c
goto a
}
B= *_i32(a,uint32(q)+4)
if 0<B{goto n
}
b=c
goto a
o:b=48
goto a
}
func Fn24511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,r,s,d,t,c,n,b,e,o,p,g,q,h,u,v int32
var w,x,i,j,f,y,k,z,A int32
var B,C,D int64
l=0
r= *_i32(a,uint32(l0)+4)
s= *(*int32)(unsafe.Add(a,_consts[179]))
d=m.T0[s].(func(*base.Module,int32,int32)int32)(m,1,r*20)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1))=0
if d!=0{goto c
}
d:return d
b:return 0
c:c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
n= *_i32(a,uint32(l0))
if c!=1{goto e
}
j=l
f:f=d+j*20
y=0
*_u8(a,uint32(f)+16)=uint8(y)
k= *_i32(a,uint32(n+j<<2))
z= *_i32(a,uint32(k))
*_i32(a,uint32(f))=z
D= *_i64(a,uint32(k)+4)
*_i64(a,uint32(f)+4)=D
A= *_i32(a,uint32(k)+12)
*_i32(a,uint32(f)+12)=A
a: *_i32(a,uint32(l1))=c
goto d
e:b=d
e=n
o=l
g:p=4
g= *_i32(a,uint32(e+p))
B= *_i64(a,uint32(g)+4)
*_i64(a,uint32(b+24))=B
q=0
*_u8(a,uint32(b+16))=uint8(q)
h= *_i32(a,uint32(e))
u= *_i32(a,uint32(h))
*_i32(a,uint32(b))=u
C= *_i64(a,uint32(h)+4)
*_i64(a,uint32(b+p))=C
v= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b+12))=v
w= *_i32(a,uint32(g))
*_i32(a,uint32(b+20))=w
*_u8(a,uint32(b+36))=uint8(q)
x= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b+32))=x
i=o+2
if c&-2!=i{b=b+40
e=e+8
o=i
goto g
}
if c&1==0{goto a
}
j=i
goto f
}
func Fn24557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,q,c,k,i,r,s,t,u,l,v,b,d,e,j int32
var w,x,n,y,z,f,g,A,B,h int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
c=q-16
m.G0=c
if l2&1!=0{goto f
}
k=0
g:if k==0{goto h
}
*_i32(a,uint32(l1)+uint32(_consts[180]))=l4
*_i32(a,uint32(l1)+uint32(_consts[181]))=l3
l=3
v= *_i32(a,uint32(l1)+16)
if v==l{goto i
}
A=Fn24558(m,l0,l1,l2,2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=A
b:m.G0=c+16
return h
e:base.Wasm_trap_unreachable()
for{}
f:k=l4
goto g
h:i= *_i32(a,uint32(l1)+4)
if i==0{goto j
}
r= *_i32(a,uint32(i))
s= *_i32(a,uint32(r)+16)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,l2,l3,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=t
goto b
j:h=23
goto b
a:return 0
i:b= *_i32(a,uint32(l1)+uint32(_consts[182]))
if uint32(l4)<uint32(b){goto k
}
d=b
l: *_i32(a,uint32(l1)+uint32(_consts[180]))=l4-d
*_i32(a,uint32(l1)+uint32(_consts[182]))=b-d
*_i32(a,uint32(l1)+uint32(_consts[181]))=d+l3
if uint32(l4)<uint32(b){f=0
g=l
goto c
}
e=0
if uint32(b)<uint32(l4){goto m
}
j=e
n:w=Fn15010(m,l1+16408)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if uint32(b)<uint32(l4){f=j
g=e
goto c
}
if w==0{f=j
g=e
goto c
}
n= *_i32(a,uint32(l1)+uint32(_consts[183]))
if n!=0{goto o
}
Fn24486(m,l0,9472877,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d:f=61
g=e
c: *_i32(a,uint32(l1)+16)=g
h=f
goto b
k:d=l4
goto l
m:j=23
goto n
o: *_i32(a,uint32(c))=n
Fn24486(m,l0,8626078,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
goto d
}
func Fn24566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,b,h,e,q,r,s,t,i,j,d,u,v,f int32
var w,x,y,k,g,z,A,l,B,C,D,E,c int32
var F int64
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-32
m.G0=b
if l2&1!=0{goto f
}
h=0
g:if h==0{goto h
}
*_i32(a,uint32(b)+24)=l4
*_i32(a,uint32(b)+20)=l3
i=0
*_i32(a,uint32(b)+28)=i
j=l1+20
d=i
c:if d<64{goto i
}
u=Fn24802(m,l0)
a=m.M
F=Fn24396(m,l0,u)
a=m.M
if 0<=F{f=0
goto d
}
Fn24486(m,l0,9077375,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=28
a:m.G0=b+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:h=l4
goto g
h:e= *_i32(a,uint32(l1)+4)
if e==0{goto j
}
q= *_i32(a,uint32(e))
r= *_i32(a,uint32(q)+16)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,l2,l3,l4)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=s
goto a
j:c=23
goto a
b:return 0
k:c=0
goto a
d: *_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b)+12)=16384
w= *_i32(a,uint32(l1)+16)
x=Fn14981(m,w,b+8,b+20)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if 4294967176<uint32(x){goto l
}
k= *_i32(a,uint32(b)+16)
if k!=0{goto m
}
n:C= *_i32(a,uint32(b)+28)
if C!=l4{d=f
goto c
}
D= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(b)+12)
if uint32(E)<=uint32(D){d=f
goto c
}
goto k
i:f=d+1
goto d
l:c=61
goto a
m:g= *_i32(a,uint32(l1)+4)
if g==0{goto o
}
z= *_i32(a,uint32(g))
A= *_i32(a,uint32(z)+16)
l=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,l2,j,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if l!=0{c=l
goto a
}
goto n
o:c=23
goto a
}
func Fn24830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,C,D,E,e,f,l,F,G,H,I,J,g,K,L,N int32
var O,P,Q,n,o,p,q,r,R,S,b,s,T,U,V,W int32
var X,Y,t,u,c,Z int32
var v,w,aa,ab,h,i,j,k,x,d,y,z,A int64
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(E)+216)
v= *_i64(a,uint32(l0)+976)
if v==0{goto g
}
w=v
h:f=l0+1096
Fn25425(m,f)
a=m.M
l=l1+16
aa= *_i64(a,uint32(f))
ab= *_i64(a,uint32(l))
h=aa-ab
if 9223372036854774<h{goto i
}
if h< -9223372036854774{goto j
}
F= *_i32(a,uint32(f)+8)
G= *_i32(a,uint32(l)+8)
H=base.I32_div_s(F-G,int32(1000))
i=base.I64_extend_i32_s(H)+h*1000
d:j=w-i
I=Fn24802(m,l0)
a=m.M
k=Fn24396(m,l0,I)
a=m.M
if j<k{goto k
}
x=k
l:if k==0{goto m
}
d=x
n:if d<=0{goto o
}
g=1
K=Fn24329(m,l0,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{b=g
goto b
}
N= *_i32(a,uint32(l1)+64)
if N!=0{b=g
goto b
}
O= *_i32(a,uint32(l1)+8)
if O!=0{goto p
}
P=Fn24329(m,l0,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{b=g
goto b
}
n= *_i32(a,uint32(l1)+8)
if n!=0{goto q
}
o= -1
r:if n!=0{goto s
}
p=e
t:q=o
r=p
u:y=1000
if uint64(y)<=uint64(d){goto v
}
z=d
w:if l2!=0{goto x
}
A=0
y:R=Fn24986(m,r,q,A)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=R
b:if l2!=0{goto z
}
A:switch b+1{case 0:goto B
case 1:goto C
default:}
V= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l1)+72)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,l0,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=X
c:Z=m.G0
m.G0=Z+32
return c
f:base.Wasm_trap_unreachable()
for{}
g:w=60000
goto h
i:i=9223372036854775807
goto d
j:i=int64(-9223372036854775807-1)
goto d
k:x=j
goto l
m:d=j
goto n
o:Fn24486(m,l0,8453388,0)
a=m.M
J=m.ExcPending
if J==0{c=28
goto c
}
a:return 0
p:q=e
r= -1
goto u
q:o=e
goto r
s:p= -1
goto t
v:z=y
goto w
x:A=z
goto y
e:c=u
goto c
z:s=Fn24819(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if s!=0{u=s
goto e
}
goto A
C:if l3!=0{goto D
}
t=0
E:u=t
goto e
B:Fn24486(m,l0,8647078,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=27
goto c
D:t=28
goto E
}
func Fn24962(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,c,C,D,E,F,G,o,H,I,d int32
var J,K,L,p,N,O,P,Q,g,R,S,e,T,h,i,U int64
var V,j,q,r,W,k,s,l,f,n,t,u,v,w,x,y int64
_=F
z=m.G0
b=z-16
m.G0=b
A=int32(*_u8(a,uint32(l0)+72))
if A&1!=0{goto b
}
J= *_i64(a,uint32(l0)+16)
if J==0{goto b
}
B=m.G0
c=B-32
m.G0=c
C=Fn37733(m,26781864,c+16)
a=m.M
if C==0{goto d
}
F=Fn37732(m,c)
a=m.M
L= *_i64(a,uint32(c))
G= *_i32(a,uint32(c)+8)
p=L
o=G
e: *_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=p
m.G0=c+32
N= *_i64(a,uint32(l0)+56)
O= *_i64(a,uint32(b))
if N==O{goto f
}
g:d=l0+56
P= *_i64(a,uint32(b))
Q= *_i64(a,uint32(d))
g=P-Q
if 9223372036853<g{goto h
}
if g< -9223372036853{goto i
}
R=int64(*_i32(a,uint32(b)+8))
S=int64(*_i32(a,uint32(d)+8))
e=R+g*1000000-S
c:if e<0{goto a
}
T= *_i64(a,uint32(l0)+48)
h=T+e
i= *_i64(a,uint32(l0)+32)
if h<i{goto a
}
U= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=U
V= *_i64(a,uint32(b))
*_i64(a,uint32(d))=V
j=base.I64_div_s(h,i)
*_i64(a,uint32(l0)+48)=h-j*i
q=9223372036854775807
r= *_i64(a,uint32(l0)+16)
W=base.I64_div_s(q,j)
if W<r{goto j
}
k=r*j
k:s= *_i64(a,uint32(l0)+40)
l=k+s
if base.B2i32(s<0)^base.B2i32(l<k)!=0{goto l
}
f=l
m:n= *_i64(a,uint32(l0)+24)
if f<n{goto n
}
t=n
o:if n==0{goto p
}
u=t
q: *_i64(a,uint32(l0)+40)=u
a:v=int64(-9223372036854775807-1)
w= *_i64(a,uint32(l0)+40)
x=base.I64_extend_i32_u(l1)
if w<=x|v{goto r
}
y=w-x
s: *_i64(a,uint32(l0)+40)=y
b:m.G0=b+16
return
d:K= *_i64(a,uint32(c)+16)
D= *_i32(a,uint32(c)+24)
E=base.I32_div_s(D,int32(1000))
p=K
o=E
goto e
f:H= *_i32(a,uint32(l0)+64)
I= *_i32(a,uint32(b)+8)
if H==I{goto a
}
goto g
h:e=9223372036854775807
goto c
i:e=int64(-9223372036854775807-1)
goto c
j:k=q
goto k
l:f=l>>63^int64(-9223372036854775807-1)
goto m
n:t=f
goto o
p:u=f
goto q
r:y=v
goto s
}
func Fn25139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var f,g,h,c,b,i,j,d,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,e,E,F,G,H int32
var I,J int32
f=l1
g=l2
h=m.G0
c=h-16
m.G0=c
b= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(b)+457)=uint8(f)
*_u8(a,uint32(b)+456)=uint8(g)
*_i64(a,uint32(l0)+120)=l3
i= *_i32(a,uint32(b)+36)
j= *_i32(a,uint32(i)+4)
d= *_i32(a,uint32(j)+52)
k=int32(*_u8(a,uint32(l0)+279))
l=k&231
*_u8(a,uint32(l0)+279)=uint8(l)
n=int32(*_u16(a,uint32(l0)+277))
o=n&65534|base.B2i32(d!=0)
*_u16(a,uint32(l0)+277)=uint16(o)
if l3<=0{goto b
}
if d!=0{goto b
}
if 0<=l3{goto d
}
*_i64(a,uint32(l0)+1232)=0
r=int32(*_u8(a,uint32(l0)+1564))
s=r& -5
*_u8(a,uint32(l0)+1564)=uint8(s)
b:t= *_i32(a,uint32(b)+36)
u= *_i32(a,uint32(t)+4)
v= *_i32(a,uint32(u)+52)
if v==0{goto e
}
f:x=int32(*_u8(a,uint32(b)+456))
if x!=255{goto g
}
h:A=int32(*_u8(a,uint32(b)+457))
if A==255{goto c
}
B=int32(*_u8(a,uint32(l0)+199))
C=B|2
*_u8(a,uint32(l0)+199)=uint8(C)
c:D=int32(*_u8(a,uint32(l0)+1075))
if D&64==0{goto a
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto i
}
G= *(*int32)(unsafe.Add(a,_consts[184]))
if G<=0{goto a
}
j:H=int32(*_i8(a,uint32(b)+456))
I=int32(*_i8(a,uint32(b)+457))
*_i32(a,uint32(c)+4)=I
*_i32(a,uint32(c))=H
Fn24494(m,l0,9092164,c)
a=m.M
J=m.ExcPending
if J!=0{goto k
}
a:m.G0=c+16
return
d: *_i64(a,uint32(l0)+1232)=l3
p=int32(*_u8(a,uint32(l0)+1564))
q=p|4
*_u8(a,uint32(l0)+1564)=uint8(q)
goto b
e:w=int32(*_u8(a,uint32(l0)+279))
if w&1!=0{goto c
}
goto f
g:y=int32(*_u8(a,uint32(l0)+199))
z=y|1
*_u8(a,uint32(l0)+199)=uint8(z)
goto h
i:E= *_i32(a,uint32(e)+4)
if E<=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[184]))
if 0<F{goto j
}
goto a
k:return
}
func Fn25321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,d,b,c,l,n,o,p,f,g,q,h,r,s,i,t int32
var u,v,w,x,j,y,z,A,e,B,C int32
var D,E,F int64
k=m.G0
d=k-16
m.G0=d
b= *_i32(a,uint32(l0)+8)
switch l2-256{case 0:goto c
default:case 3:goto d
}
a:m.G0=d+16
return 0
b:if e!=0{goto a
}
B= *_i32(a,uint32(l0)+12)
C=30
*_u8(a,uint32(B)+460)=uint8(C)
goto a
e:e=104-f
goto b
d:u=int32(*_u8(a,uint32(l0)+17))
if u&1==0{goto a
}
v=int32(*_u8(a,uint32(b)+124))
if v&8!=0{goto a
}
w= *_i32(a,uint32(l0))
if w!=27921692{goto a
}
D= *_i64(a,uint32(b)+48)
if D==0{goto f
}
g:j=b+48
E= *_i64(a,uint32(j)+8)
*_i64(a,uint32(d)+8)=E
F= *_i64(a,uint32(j))
*_i64(a,uint32(d))=F
Fn24811(m,l1,6,d)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
z=int32(*_u8(a,uint32(b)+124))
A=z|8
*_u8(a,uint32(b)+124)=uint8(A)
goto a
c:c= *_i32(a,uint32(b)+64)
if c==0{goto a
}
l=int32(*_u8(a,uint32(l0)+16))
if l!=0{goto a
}
n=Fn37990(m,9425313,c)
a=m.M
if n==0{goto i
}
f=int32(*_u8(a,uint32(c)))
if f!=104{goto e
}
g=int32(*_u8(a,uint32(c)+1))
if g!=50{goto j
}
q=int32(*_u8(a,uint32(c)+2))
h=0-q
k:if h==0{goto l
}
i=int32(*_u8(a,uint32(c)+1))
if i!=51{goto m
}
t=int32(*_u8(a,uint32(c)+2))
e=0-t
goto b
i:o= *_i32(a,uint32(l0)+12)
p=11
*_u8(a,uint32(o)+460)=uint8(p)
goto a
j:h=50-g
goto k
l:r= *_i32(a,uint32(l0)+12)
s=20
*_u8(a,uint32(r)+460)=uint8(s)
goto a
m:e=51-i
goto b
f:x= *_i32(a,uint32(b)+56)
if x==0{goto a
}
goto g
h:return 0
}
func Fn25394(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,k,f,d,b,w,x,y,g,c,l,n,o,p int32
var e,q,z,h,A,B,C,D,i,E,r,s,j,F int32
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
m.G0=v-32
k= *_i32(a,uint32(l0)+4)
f=k+l2
d=f+1
b= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(d){goto d
}
g= *_i32(a,uint32(l0)+8)
if g!=0{goto e
}
n=32
if uint32(d)<=uint32(n){goto f
}
o=d
g:if uint32(b)<32{goto h
}
p=o
i:e=p
j:q= *_i32(a,uint32(l0))
if e!=g{goto k
}
i=q
l:if l2!=0{goto m
}
r=i
n: *_i32(a,uint32(l0)+4)=f
s=0
*_u8(a,uint32(r+f))=uint8(s)
j=s
a:F=m.G0
m.G0=F+32
return j
c:base.Wasm_trap_unreachable()
for{}
d:w= *_i32(a,uint32(l0))
x= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
j=100
goto a
}
b:return 0
e:c=g
o:if uint32(c)<uint32(d){c=c<<1
goto o
}
if uint32(c)<uint32(b){goto p
}
l=b
q:e=l
goto j
p:l=c
goto q
f:o=n
goto g
h:p=b
goto i
k:z= *(*int32)(unsafe.Add(a,_consts[186]))
h=m.T0[z].(func(*base.Module,int32,int32)int32)(m,q,e)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if h!=0{*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0))=h
i=h
goto l
}
B= *_i32(a,uint32(l0))
C= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[C].(func(*base.Module,int32))(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
j=27
goto a
m:if l2!=0{goto r
}
s:E= *_i32(a,uint32(l0))
r=E
goto n
r:base.MemoryCopy(m,i+k,l1,l2)
goto s
}
func Fn25681(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,s,c,ad,G,H,ae,j,af,b,ag,ah,I,J,o,t int32
var g,ai,aj,K,d,L,u,v,w,ak,N,O,x,h,y,k int32
var P,z,Q,R,p,q,S,T,al,U,V,W,A,X,B,Y int32
var C,D,l,e,am,an,Z,aa,r,E,i,ao,ap,ab,n,ac int32
var f int32
F= *_i32(a,uint32(l0)+40)
if F!=0{goto l
}
B= -1
Y= *(*int32)(unsafe.Add(a,_consts[187]))
if Y==0{f=B
goto c
}
C=Y
D=27921924
m:l= *_i32(a,uint32(C))
if l==0{f=B
goto c
}
e=Fn37997(m,l)
a=m.M
if l1==0{goto a
}
if l==0{goto a
}
if uint32(l2)<=uint32(e-1){goto a
}
am=Fn38000(m,l1,l,e)
a=m.M
if am!=0{goto h
}
if l2==e{goto n
}
an=int32(*_u8(a,uint32(l1+e)))
if an!=44{goto h
}
n=l1
d:if n==0{goto o
}
*_i32(a,uint32(l0)+12)=C
f=0
c:return f
l:s=0
c=F
f:if c==0{goto p
}
ad=int32(*_u8(a,uint32(c)))
if ad==0{goto q
}
G=44
H=Fn37989(m,c,G)
a=m.M
ae=int32(*_u8(a,uint32(H)))
if ae==G{goto r
}
j=0
s:if j!=0{goto t
}
af=Fn37997(m,c)
a=m.M
b=af
u:if l1==0{goto b
}
if c==0{goto b
}
if uint32(l2)<=uint32(b-1){goto b
}
ag=Fn38000(m,l1,c,b)
a=m.M
if ag!=0{goto i
}
if l2==b{goto v
}
ah=int32(*_u8(a,uint32(l1+b)))
if ah!=44{goto i
}
d=l1
e:if d!=0{goto w
}
if j!=0{goto x
}
X=0
y:if d==0{c=X
goto f
}
f=s
goto c
p:return-1
q:return-1
r:j=H
goto s
t:b=j-c
goto u
b:d=0
goto e
i:I=Fn37982(m,l1,44,l2)
a=m.M
if I==0{goto b
}
J=l1+l2
o=I
z:if o==J{goto b
}
t=J-o
if uint32(l2)<uint32(t){goto b
}
if uint32(t)<=uint32(b){goto b
}
g=o+1
ai=Fn38000(m,g,c,b)
a=m.M
if ai!=0{goto j
}
if l2==g+(b-l1){goto A
}
aj=int32(*_u8(a,uint32(b+g)))
if aj!=44{goto j
}
d=g
goto e
v:d=l1
goto e
j:K=Fn37982(m,g,44,t-1)
a=m.M
if K!=0{o=K
goto z
}
goto b
A:d=g
goto e
w:L= *(*int32)(unsafe.Add(a,_consts[187]))
if L==0{f= -1
goto c
}
u=L
v=27921924
B:w= *_i32(a,uint32(u))
ak=Fn37997(m,w)
a=m.M
if ak==b{goto C
}
D:V= *_i32(a,uint32(v))
if V!=0{u=V
v=v+4
goto B
}
W= -1
if d==0{s=W
goto f
}
f=W
goto c
E: *_i32(a,uint32(l0)+12)=u
A=0
if d==A{s=A
goto f
}
f=A
goto c
C:if b==0{goto F
}
N=int32(*_u8(a,uint32(w)))
if N==0{goto G
}
O=1
x=w+O
h=c
y=b-O
k=N
H:P=int32(*_u8(a,uint32(h)))
if k!=P{p=h
q=k
goto g
}
if P==0{p=h
q=k
goto g
}
if y==0{p=h
q=k
goto g
}
z=1
Q=h+z
R=int32(*_u8(a,uint32(x)))
if R!=0{x=x+z
h=Q
y=y-z
k=R
goto H
}
p=Q
q=0
g:S=p
T=q
I:al=int32(*_u8(a,uint32(S)))
U=T-al
J:if U==0{goto E
}
goto D
F:U=0
goto J
G:S=c
T=0
goto I
x:X=j+1
goto y
a:n=0
goto d
h:Z=Fn37982(m,l1,44,l2)
a=m.M
if Z==0{goto a
}
aa=l1+l2
r=Z
K:if r==aa{goto a
}
E=aa-r
if uint32(l2)<uint32(E){goto a
}
if uint32(E)<=uint32(e){goto a
}
i=r+1
ao=Fn38000(m,i,l,e)
a=m.M
if ao!=0{goto k
}
if l2==i+(e-l1){goto L
}
ap=int32(*_u8(a,uint32(e+i)))
if ap!=44{goto k
}
n=i
goto d
n:n=l1
goto d
k:ab=Fn37982(m,i,44,E-1)
a=m.M
if ab!=0{r=ab
goto K
}
goto a
L:n=i
goto d
o:ac= *_i32(a,uint32(D))
if ac==0{f=B
goto c
}
C=ac
D=D+4
goto m
}
func Fn25695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,c,r,s,t,d,u,e,v,w,f,g,x,y int32
var z,A,h,i,j,B,b,C,D,k,E,F,G,H,I,l int32
var J,K,L,N,n int32
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l1))
if r==0{goto f
}
g:z= *_i32(a,uint32(l1)+196)
A= *_i32(a,uint32(l1)+192)
h=512
i=0
j=Fn25690(m,l0,z,A,h,h,c+12,30,31,i,i,l1+24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j!= -37{k=j
goto c
}
n= -37
h:m.G0=c+16
return n
e:base.Wasm_trap_unreachable()
for{}
c:E= *_i32(a,uint32(l1))
if E!=0{goto i
}
j:L= *_i32(a,uint32(l1)+24)
if L!=0{goto k
}
d:n=k
goto h
b:C=Fn25714(m,l0,-6,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=C
goto c
f:s=Fn17308(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+192)=s
d=Fn17308(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+196)=d
e=9468179
if d==0{b=e
goto b
}
v=Fn17316(m,d,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=e
goto b
}
f=9455810
g= *_i32(a,uint32(l1)+192)
if g==0{b=f
goto b
}
x=Fn25633(m,g,512,24639136)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{b=f
goto b
}
*_i32(a,uint32(l1))=2
goto g
a:return 0
i:F= *_i32(a,uint32(l1)+192)
Fn17305(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
H= *_i32(a,uint32(l1)+196)
Fn17305(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
l= *_i32(a,uint32(l1)+456)
if l!=0{goto l
}
m: *_i32(a,uint32(l1))=0
goto j
l:J= *_i32(a,uint32(l0)+12)
m.T0[J].(func(*base.Module,int32,int32))(m,l,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto m
k:Fn25691(m,l0,l1+24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
goto d
}
func Fn25696(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,c,q,r,s,d,t,e,u,v,f,g,w,x int32
var y,z,h,i,A,b,B,C,j,D,E,F,G,H,k,I int32
var J,K,L,l int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l1))
if q==0{goto f
}
g:y= *_i32(a,uint32(l1)+196)
z= *_i32(a,uint32(l1)+192)
h=0
i=Fn25690(m,l0,y,z,1024,512,c+12,30,31,h,h,l1+24)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!= -37{j=i
goto c
}
l= -37
h:m.G0=c+16
return l
e:base.Wasm_trap_unreachable()
for{}
c:D= *_i32(a,uint32(l1))
if D!=0{goto i
}
j:K= *_i32(a,uint32(l1)+24)
if K!=0{goto k
}
d:l=j
goto h
b:B=Fn25714(m,l0,-6,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
goto c
f:r=Fn17308(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+192)=r
d=Fn17308(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+196)=d
e=9468179
if d==0{b=e
goto b
}
u=Fn17316(m,d,2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=e
goto b
}
f=9455810
g= *_i32(a,uint32(l1)+192)
if g==0{b=f
goto b
}
w=Fn25633(m,g,1024,24639648)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{b=f
goto b
}
*_i32(a,uint32(l1))=2
goto g
a:return 0
i:E= *_i32(a,uint32(l1)+192)
Fn17305(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
G= *_i32(a,uint32(l1)+196)
Fn17305(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
k= *_i32(a,uint32(l1)+456)
if k!=0{goto l
}
m: *_i32(a,uint32(l1))=0
goto j
l:I= *_i32(a,uint32(l0)+12)
m.T0[I].(func(*base.Module,int32,int32))(m,k,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto m
k:Fn25691(m,l0,l1+24)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn25698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,o,p,q,r,c,s,d,t,u,e,f,v,w,x int32
var y,g,h,z,b,A,B,i,C,D,E,F,G,j,H,I int32
var J,K,k,L int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l1))
if p==0{goto f
}
g:x= *_i32(a,uint32(l1)+196)
y= *_i32(a,uint32(l1)+192)
g=0
h=Fn25690(m,l0,x,y,256,l2,l3,30,31,g,g,l1+24)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h!= -37{i=h
goto c
}
k= -37
h:L=m.G0
m.G0=L+32
return k
e:base.Wasm_trap_unreachable()
for{}
c:C= *_i32(a,uint32(l1))
if C!=0{goto i
}
j:J= *_i32(a,uint32(l1)+24)
if J!=0{goto k
}
d:k=i
goto h
b:A=Fn25714(m,l0,-6,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=A
goto c
f:q=Fn17308(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+192)=q
c=Fn17308(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+196)=c
d=9468179
if c==0{b=d
goto b
}
t=Fn17316(m,c,2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{b=d
goto b
}
e=9455810
f= *_i32(a,uint32(l1)+192)
if f==0{b=e
goto b
}
v=Fn25633(m,f,256,24640672)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{b=e
goto b
}
*_i32(a,uint32(l1))=2
goto g
a:return 0
i:D= *_i32(a,uint32(l1)+192)
Fn17305(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
F= *_i32(a,uint32(l1)+196)
Fn17305(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
j= *_i32(a,uint32(l1)+456)
if j!=0{goto l
}
m: *_i32(a,uint32(l1))=0
goto j
l:H= *_i32(a,uint32(l0)+12)
m.T0[H].(func(*base.Module,int32,int32))(m,j,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto m
k:Fn25691(m,l0,l1+24)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
goto d
}
func Fn25700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,c,q,r,s,d,t,e,u,v,f,g,w,x int32
var y,z,h,i,A,b,B,C,j,D,E,F,G,H,k,I int32
var J,K,L,l int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l1))
if q==0{goto f
}
g:y= *_i32(a,uint32(l1)+196)
z= *_i32(a,uint32(l1)+192)
h=0
i=Fn25690(m,l0,y,z,128,1,c+12,30,31,h,h,l1+24)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!= -37{j=i
goto c
}
l= -37
h:m.G0=c+16
return l
e:base.Wasm_trap_unreachable()
for{}
c:D= *_i32(a,uint32(l1))
if D!=0{goto i
}
j:K= *_i32(a,uint32(l1)+24)
if K!=0{goto k
}
d:l=j
goto h
b:B=Fn25714(m,l0,-6,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
goto c
f:r=Fn17308(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+192)=r
d=Fn17308(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+196)=d
e=9468179
if d==0{b=e
goto b
}
u=Fn17316(m,d,2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=e
goto b
}
f=9455810
g= *_i32(a,uint32(l1)+192)
if g==0{b=f
goto b
}
w=Fn25633(m,g,128,24640928)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{b=f
goto b
}
*_i32(a,uint32(l1))=2
goto g
a:return 0
i:E= *_i32(a,uint32(l1)+192)
Fn17305(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
G= *_i32(a,uint32(l1)+196)
Fn17305(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
k= *_i32(a,uint32(l1)+456)
if k!=0{goto l
}
m: *_i32(a,uint32(l1))=0
goto j
l:I= *_i32(a,uint32(l0)+12)
m.T0[I].(func(*base.Module,int32,int32))(m,k,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto m
k:Fn25691(m,l0,l1+24)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn26085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,A,b,l,B,n,C,D,E,o,F,c,p,G,q,H int32
var I,J,h,r,d,K,L,s,N,i,O,t,P,Q,u,R int32
var S,T,v,e,U,V,w,j,W,x,y,X,f,z,Y,k int32
g=0
A=m.G0
b=A-32
m.G0=b
l= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l)+40)
if B==g{goto b
}
n=0
C=Fn26101(m,l+44,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto c
}
h:T= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+4)
e=v+44
if e==0{goto i
}
U= *_i32(a,uint32(e)+8)
V=Fn26091(m,U)
a=m.M
w=V
j:j=0
if e==j{f=j
goto d
}
W= *_i32(a,uint32(e)+8)
if W==0{f=j
goto d
}
x= *_i32(a,uint32(e)+24)
if x!=0{goto k
}
y=v+56
l:X= *_i32(a,uint32(y))
f=X
d: *_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=9259642
if f!=0{goto m
}
z=8797191
n: *_i32(a,uint32(b)+8)=z
Fn25952(m,T,8623177,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=g
e:m.G0=b+32
return k
b:k=1
goto e
a:return 0
c: *_i32(a,uint32(b)+28)=0
E= *_i32(a,uint32(l0)+4)
o=Fn26102(m,E+44,b+28)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o==0{goto b
}
c=o
p=0
o:G= *_i32(a,uint32(c))
if G!=0{i=p
goto f
}
q=1
H= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(c)+12)
J= *_i32(a,uint32(c)+28)
h=Fn26029(m,l1)
a=m.M
if h==0{goto p
}
r=Fn25956(m,h,H,I)
a=m.M
if r!=0{goto q
}
*_i32(a,uint32(h)+8)=J&q
d=0
g:if d==0{i=q
goto f
}
K= *_i32(a,uint32(l0)+8)
if 34<uint32(d){goto r
}
L= *_i32(a,uint32(d<<2)+uint32(_consts[188]))
s=L
s: *_i32(a,uint32(b)+16)=s
Fn25952(m,K,8629818,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=g
goto e
t:if i==0{goto b
}
Q= *_i32(a,uint32(l0)+4)
u=0
R=Fn26101(m,Q+44,u,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto c
}
goto h
f:O= *_i32(a,uint32(l0)+4)
t=Fn26102(m,O+44,b+28)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if t!=0{c=t
p=i
goto o
}
goto t
p:d=26
goto g
q:Fn26030(m,l1)
a=m.M
d=r
goto g
r:s=8650082
goto s
i:w=8659884
goto j
k:y=x
goto l
m:z=f
goto n
}
func Fn26799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var w,x,y,i,d,z,j,k,l,A,B,n,b,e,o,h int32
var p,q,C,r,D,f,c,g,E,F,s,t,u,G,v int32
w=int32(*_u8(a,uint32(l1)+4053))
if w!=1{goto a
}
x= *_i32(a,uint32(l0)+uint32(_consts[189]))
y=int32(*_u8(a,uint32(x)+77))
if y!=0{goto c
}
i=3
d:d= *_i32(a,uint32(l1))
z=int32(*_u8(a,uint32(l1)+uint32(_consts[190])))
j=d+z
k= *_i32(a,uint32(l0)+480)
if j<k{goto e
}
l=k
f:A= *_i32(a,uint32(l1)+4048)
B= *_i32(a,uint32(l1)+8)
n=A-d*B<<2-4
b=d
e=0
g:if l<=b{goto a
}
if l2<=e{goto a
}
o= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(n+o*b<<2))
p=int32(*_u8(a,uint32(h)))
q=int32(1)<<(uint(p)%32)
if q&3083263==0{f=b
c=h
g=16
goto b
}
if q&131077==0{goto h
}
r=2
D= *_i32(a,uint32(n+o*(b|1)<<(uint(r)%32)))
f=b& -2
c=D
g=r
b:E=int32(*_u8(a,uint32(c)+155))
if E&128==0{goto i
}
j:s=int32(*_u8(a,uint32(l1)+uint32(_consts[190])))
t=g&255
if uint32(s)<uint32(t){goto k
}
u=t
l:m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,f-d,0,u,1,c,l4,i)
a=m.M
G=m.ExcPending
if G!=0{goto m
}
v=e+1
n:b=f+g&255
e=v
goto g
a:return
c:i=1
goto d
e:l=j
goto f
h:C=int32(*_u8(a,uint32(p)+uint32(_consts[191])))
f=b
c=h
g=C
goto b
i:F=int32(*_i8(a,uint32(c)+16))
if F<=0{v=e
goto n
}
goto j
k:u=s
goto l
m:return
}
func Fn26858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,b,ax,ay,q,r,s,t,o,u,k,v,c,w,d,x int32
var l,y,p,z,A,B,C,e,D,E,F,G,f,H,I,J int32
var K,L,N,O,P,Q,R,S,T,az,g,U,h,V,W,X int32
var Y,Z,aa,ab,ac,ad,ae,af,aA,ag,aB,ah,aC,ai,aD,aj int32
var aE,ak,aF,i,al,j,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw int32
n=4
b=l0-14
for{if n!=0{ax=int32(*_u8(a,uint32(l3)))
ay=int32(*_u8(a,uint32(l2)))
q=b+6
r=int32(*_u16(a,uint32(q)))
s=8
t=b+s
o=int32(*_u16(a,uint32(t)))
u=b+10
k=int32(*_u16(a,uint32(u)))
v=b+12
c=int32(*_u16(a,uint32(v)))
w=b+14
d=int32(*_u16(a,uint32(w)))
x=b+16
l=int32(*_u16(a,uint32(x)))
y=b+18
p=int32(*_u16(a,uint32(y)))
z=b+20
A=int32(*_u16(a,uint32(z)))
B=l5-s
C=k-l
e=31
D=C>>(uint(e)%32)
E=1
F=c-d
G=F>>(uint(e)%32)
f=base.I32_extend16_s(ax<<(uint(B)%32))
H=A-p
I=H>>(uint(e)%32)
J=p-l
K=J>>(uint(e)%32)
L=l-d
N=L>>(uint(e)%32)
O=k-c
P=O>>(uint(e)%32)
Q=r-o
R=Q>>(uint(e)%32)
S=o-k
T=S>>(uint(e)%32)
az=int32(*_u8(a,uint32(l4)))
g=int32(65536)<<(uint(l5-8)%32)>>16
U=A-d
h=31
V=U>>(uint(h)%32)
W=r-c
X=W>>(uint(h)%32)
Y=p-d
Z=Y>>(uint(h)%32)
aa=o-c
ab=aa>>(uint(h)%32)
ac=k-c
ad=ac>>(uint(h)%32)
ae=l-d
af=ae>>(uint(h)%32)
aA=int32(*_u16(a,uint32(b)))
ag=b+2
aB=int32(*_u16(a,uint32(ag)))
ah=b+4
aC=int32(*_u16(a,uint32(ah)))
ai=b+22
aD=int32(*_u16(a,uint32(ai)))
aj=b+24
aE=int32(*_u16(a,uint32(aj)))
ak=b+26
aF=int32(*_u16(a,uint32(ak)))
i=int32(65536)<<(uint(l5-8)%32)>>16
al=aF-d
j=31
am=al>>(uint(j)%32)
an=aA-c
ao=an>>(uint(j)%32)
ap=aE-d
aq=ap>>(uint(j)%32)
ar=aB-c
as=ar>>(uint(j)%32)
at=aC-c
au=at>>(uint(j)%32)
av=aD-d
aw=av>>(uint(j)%32)
Fn26856(m,0-base.B2i32(int32(uint32(C^D-D)>>(uint(E)%32))+(F^G-G)<<(uint(E)%32)<=base.I32_extend16_s(ay<<(uint(B)%32)))&(base.B2i32(H^I-I<=f)&(base.B2i32(J^K-K<=f)&(base.B2i32(L^N-N<=f)&(base.B2i32(O^P-P<=f)&(base.B2i32(Q^R-R<=f)&base.B2i32(S^T-T<=f)))))),az,0-base.B2i32(U^V-V<=g)&(base.B2i32(W^X-X<=g)&(base.B2i32(Y^Z-Z<=g)&(base.B2i32(aa^ab-ab<=g)&(base.B2i32(ac^ad-ad<=g)&base.B2i32(ae^af-af<=g))))),0-base.B2i32(al^am-am<=i)&(base.B2i32(an^ao-ao<=i)&(base.B2i32(ap^aq-aq<=i)&(base.B2i32(ar^as-as<=i)&(base.B2i32(at^au-au<=i)&base.B2i32(av^aw-aw<=i))))),b,ag,ah,q,t,u,v,w,x,y,z,ai,aj,ak,l5)
a=m.M
n=n-1
b=b+l1<<1
continue
}
break
break
}
return
}
func Fn27095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var d,s,t,u,v,j,k,w,l,e,n,a,c,f,x,A int32
var y,o,B,C,D,E,F,G,H,z,g,p,q,I,h,i int32
var r int32
d=0
s= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[192])))
if d<s{goto e
}
t=d
f:u= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[193])))
v=0
if v<u{goto g
}
j=v
h:k=l0+334644
w=l1
l=l3
e=d
n=d
i:if n!=t{goto j
}
return
e:t=s
goto f
g:j=u
goto h
j:a=w
c=0
f=l
k:if c==j{goto l
}
x=c+e
if x<l4{r=a
goto b
}
if l5<x{r=a
goto b
}
if uint32(l2)<=uint32(a){goto m
}
n:y=l2-a
if c+(e+(0-l5))==0{h=a
i=y
goto c
}
o= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[194])))
if uint32(y)<=uint32(o-1){goto o
}
p:switch o-1{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
default:z= -1
}
u:g=z
a:p=g+1
q=a+o
if uint32(p)<=uint32(l2-q){h=q
i=p
goto c
}
Fn26098(m,k,7,8871881,0)
b=m.M
I=m.ExcPending
if I!=0{goto d
}
h=q
i=p
c: *(*int32)(unsafe.Add(b,uint32(f)))=h
*(*int32)(unsafe.Add(b,uint32(f+4)))=i
r=h+i
b:a=r
c=c+1
f=f+8
goto k
l:w=a
l=l+512
e=e+j
n=n+1
goto i
m:Fn26098(m,k,7,9479332,0)
b=m.M
A=m.ExcPending
if A==0{goto n
}
d:return
o:Fn26098(m,k,7,8871919,0)
b=m.M
B=m.ExcPending
if B!=0{goto d
}
goto p
t:H= *(*int32)(unsafe.Add(b,uint32(a)))
z=H
goto u
s:E=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
F=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
G=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
g=E|(F<<8|G<<16)
goto a
r:D=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
g=D
goto a
q:C=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
g=C
goto a
}
func Fn28602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{t:=m.M
var u,v,w,g,b,c,d,e,f,x,y,a,H,z,p,q int32
var A,n,I,o,r,J,B,C,K,D,E,h,i,j,k,l int32
var F,G,s int32
_,_,_=I,J,K
u=0
v=2147483647
w= -1
g=u
b=w
c=w
d=v
e=v
f=u
d:if g==8{goto e
}
y=l0+g<<3
a= *(*int32)(unsafe.Add(t,uint32(y)+4))
if a== -1{h=b
i=c
j=d
k=e
l=f
goto a
}
if l5-3<a{h=b
i=c
j=d
k=e
l=f
goto a
}
H= *(*int32)(unsafe.Add(t,uint32(y)))
if l4!=0{goto f
}
g:if H==1{goto h
}
K=base.B2i32(a<d)
if a<d{goto i
}
D=d
j:if a<d{goto k
}
E=c
l:h=b
i=E
j=D
k=e
l=f
a:g=g+1
b=h
c=i
d=j
e=k
f=l
goto d
b:return s
m:if 0<=b{s=b
goto b
}
F= -1
if c!=F{goto n
}
G=b
o:s=G
goto b
e:if 2<f{goto p
}
x=0
q:if x!=0{s=b
goto b
}
if c<0{goto m
}
return c
p:x=l1
goto q
f:z=0
p=z
q=z
r:A=q+4
if A==36{r=p
goto c
}
n= *(*int32)(unsafe.Add(t,uint32(q+(l2+l3<<5+13768))))
I=base.B2i32(a!=n)
if a!=n{goto s
}
o=1
t:if n== -1{r=o
goto c
}
if a!=n{p=o
q=A
goto r
}
r=o
c:if r!=0{h=b
i=c
j=d
k=e
l=f
goto a
}
goto g
s:o=p
goto t
h:J=base.B2i32(a<e)
if a<e{goto u
}
B=e
v:if a<e{goto w
}
C=b
x:h=C
i=c
j=d
k=B
l=f+1
goto a
u:B=a
goto v
w:C=g
goto x
i:D=a
goto j
k:E=g
goto l
n:G=F
goto o
}
func Fn29301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var e,x,b,y,h,i,z,A,j,B,C,c,D,E,F,f int32
var G,H,I,J,k,K,L,N,l,O,P,n,Q,R,S,T int32
var U,o,V,p,W,X,Y,Z,q,r,aa,s,ab,t,u,v int32
var ac,ad,ae,w,d,af,ag,ah,ai,g int32
e=0
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=y
h=b+4
i=int32(*_i16(a,uint32(h)+2))
z= *_i32(a,uint32(l2))
if i<z{c=e
goto a
}
A= *_i32(a,uint32(l2)+4)
if A<i{c=e
goto a
}
j=int32(*_i16(a,uint32(h)))
B= *_i32(a,uint32(l2)+8)
if j<B{c=e
goto a
}
C= *_i32(a,uint32(l2)+12)
c=base.B2i32(j<=C)
a:if c==0{goto c
}
D= *_i32(a,uint32(l3)+36)
E= *_i32(a,uint32(l3)+32)
F= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l3)+8)
G= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=G
H= *_i32(a,uint32(f))
I= *_i32(a,uint32(f)+16)
J=int32(*_i16(a,uint32(b)))
k=3
K=int32(*_i16(a,uint32(b)+2))
L= *_i32(a,uint32(f)+16)
N=int32(*_u16(a,uint32(l0)+2))
l=7
O=int32(*_u16(a,uint32(l0)))
P= *_i32(a,uint32(F)+52)
n=m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,H+I*(J>>(uint(k)%32))+K>>(uint(k)%32),L,N&l,O&l,E,D,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
R=int32(*_u8(a,uint32(l4)+8))
S= *_i32(a,uint32(l4)+24)
T= *_i32(a,uint32(l4)+12)
U=int32(*_u16(a,uint32(l0)))
o= *_i32(a,uint32(l4))
V=int32(*_u16(a,uint32(o)))
p=3
W=(U-V)<<(uint(p)%32)
*_u16(a,uint32(b)+12)=uint16(W)
X=int32(*_u16(a,uint32(l0)+2))
Y=int32(*_u16(a,uint32(o)+2))
Z=(X-Y)<<(uint(p)%32)
*_u16(a,uint32(b)+14)=uint16(Z)
if R!=0{goto e
}
q=b+12
r=l4+16
aa= *_i32(a,uint32(r))
s=int32(*_i16(a,uint32(q)))
ab= *_i32(a,uint32(aa+s<<2))
if s!=0{goto f
}
t=0
g:u=int32(*_i16(a,uint32(q)+2))
v=2
ac= *_i32(a,uint32(T+t+base.B2i32(u!=0)<<(uint(v)%32)))
ad= *_i32(a,uint32(r)+4)
ae= *_i32(a,uint32(ad+u<<(uint(v)%32)))
w=((ab+ac+ae)*S+4096)>>13
h:d=w+n
af= *_i32(a,uint32(l5))
if uint32(af)<=uint32(d){g=d
goto b
}
*_i32(a,uint32(l5))=d
ag= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=ag
*_i32(a,uint32(l7))=n
ah= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l6))=ah
ai= *_i32(a,uint32(l8))
*_i32(a,uint32(l8))=ai|1
g=d
b:m.G0=b+16
return g
c:g=2147483647
goto b
d:return 0
e:w=0
goto h
f:t=8
goto g
}
func Fn29522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{z:=m.M
var d,g,h,e,i,y,j,b,k,l,n,o,p,q,r int32
var s,t,f,u float64
var v,c,a,w,x int64
switch l0-8{case 0:d=25073424
goto a
default:j=65535
case 2:goto d
case 4:goto e
}
f:b=base.I32_extend16_s(j)
k=b*b
if l1==0{f=base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_s(b),float64(0.0015)),float64(3.3)),base.F64_convert_i32_u(k))
goto c
}
s=base.F64_convert_i32_u(k)
t=base.F64_convert_i32_s(b)
if l1&254==2{f=base.F64_mul(base.F64_add(base.F64_mul(t,float64(0.0015)),float64(3.25)),s)
goto c
}
f=base.F64_mul(base.F64_add(base.F64_mul(t,float64(0.0015)),float64(3.2)),s)
c:v=base.I64_trunc_sat_f64_s(f)
if l3&-2==10{goto g
}
c=v
h:switch l0-8{case 0:a=c
goto b
default:r= -1
case 2:goto i
case 4:goto j
}
k:return r
a:g=l2+0
h=0
if h<g{goto l
}
e=h
m:if 255<=e{goto n
}
i=e
o:y=int32(*(*uint16)(unsafe.Add(z,uint32(d+i<<1))))
j=y
goto f
e:d=25074448
goto a
d:d=25073936
goto a
l:e=g
goto m
n:i=255
goto o
g:if l4!=1{goto p
}
u=float64(32)
q:c=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(u,base.F64_convert_i64_s(v)),float64(0.0078125)))
goto h
p:l=72
n=base.I32_div_s((255-l2)*3,int32(4))
if uint32(l)<=uint32(n){goto r
}
o=n
s:if 256<l2{goto t
}
p=o|128
u:u=base.F64_convert_i32_u(p)
goto q
r:o=l
goto s
t:p=128
goto u
b:w=2147483647
if w<=a{goto v
}
x=a
w:if a<=0{goto x
}
q=base.I32_wrap_i64(x)
y:r=q
goto k
j:a=(c+128)>>8
goto b
i:a=(c+8)>>4
goto b
v:x=w
goto w
x:q=1
goto y
}
func Fn29733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var be,d,bf,i,bg,y,bh,e,bi,bj,bk,j,bl,z,A,bm int32
var B,bn,C,bo,bp,D,f,b,c,g,bq,E,br,bs,bt,bu int32
var F,bv,G,H,I,bw,J,K,bx,L,N,O,by,bz,P,k int32
var Q,R,S,T,bA,bB,U,V,bC,W,bD,bE,X,Y,Z,bF int32
var bG,aa,ab,bH,ac,l,bI,bJ,ad,ae,af,n,bK,bL,ag,ah int32
var bM,ai,bN,bO,bP,bQ,aj,ak,al,bR,bS,bT,bU,am,an,bV int32
var ao,o,bW,bX,ap,aq,ar,p,bY,bZ,as,at,b0,au,q,av int32
var b1,aw,ax,ay,r,az,b2,aA,aB,aC,aD,aE,aF,aG,aH,b3 int32
var aI,aJ,aK,s,aL,aM,aN,t,b4,b5,aO,aP,aQ,u,aR,v int32
var b6,b7,aS,aT,b8,b9,w,aU,aV,ca,aW,aX,aY,aZ,x,a0 int32
var cb,a1,a2,a3,a4,a5,a6,a7,a8,a9,cc,h,cd,ce,cf,ba int32
var cg,ch,ci int32
var bb,bc,bd int64
be=m.G0
d=be-80
m.G0=d
bf= *_i32(a,uint32(l0)+uint32(_consts[195]))
i= *_i32(a,uint32(bf))
bg=int32(*_u8(a,uint32(l2)+uint32(_consts[196])))
y=int32(1)<<(uint(bg-4)%32)
if y!=0{goto c
}
d:e=int32(*_u8(a,uint32(l2)+uint32(_consts[198])))
*_u8(a,uint32(i)+149)=uint8(e)
bb=base.I64_extend_i32_u(e)*72340172838076673
*_i64(a,uint32(i)+141)=bb
*_i64(a,uint32(i)+133)=bb
bi=1
*_u8(a,uint32(l1)+32)=uint8(bi)
bj= *_i32(a,uint32(l0)+uint32(_consts[199]))
bk=int32(*_u8(a,uint32(bj)+140))
if bk&8!=0{goto e
}
bc=l3
f:bd=bc<<4
*_i64(a,uint32(l1)+8)=bd
*_i64(a,uint32(l1)+24)=bd
A=l0+240
bm= *_i32(a,uint32(A)+76)
B=int32(*_u8(a,uint32(l2)+uint32(_consts[201])))
if B!=0{goto g
}
h:C=int32(*_u8(a,uint32(l2)+uint32(_consts[202])))
if C!=0{goto i
}
j:bo=int32(*_u8(a,uint32(e)+uint32(_consts[203])))
bp=int32(*_u8(a,uint32(e)+uint32(_consts[204])))
D=1
f=0
b=d+48
c=d+16
g=d+8
switch e{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:}
aI=1
aJ=e<<2
aK= *_i32(a,uint32(aJ)+uint32(_consts[208]))
if aK<=aI{goto o
}
s=aK
p:aL= *_i32(a,uint32(aJ)+uint32(_consts[209]))
aM=0
aN=aM
t=aM
q:b4=int32(*_u8(a,uint32(b+t)))
b5=int32(*_i8(a,uint32(int32(uint32(b4)>>3))+uint32(_consts[205])))
aO=aN+b5
aP=t+1
if s!=aP{aN=aO
t=aP
goto q
}
aQ=1
if aL<=aQ{goto r
}
u=aL
s:aR=aO
v=0
t:b6=int32(*_u8(a,uint32(c+v)))
b7=int32(*_i8(a,uint32(int32(uint32(b6)>>3))+uint32(_consts[205])))
aS=aR+b7
aT=v+1
if u!=aT{aR=aS
v=aT
goto t
}
b8=int32(*_i8(a,uint32(aS)+uint32(_consts[206])))
*_i32(a,uint32(g)+4)=b8
b9=int32(*_u8(a,uint32(e)+uint32(_consts[210])))
if l2==b9{goto a
}
w=b
aU=0
aV=s
u:ca=int32(*_u8(a,uint32(w)))
aW=aU|ca
aX=1
aY=aV-aX
if aY!=0{w=w+aX
aU=aW
aV=aY
goto u
}
aZ=0
x=c
a0=u
v:cb=int32(*_u8(a,uint32(x)))
a1=aZ|cb
a2=1
a3=a0-a2
if a3!=0{aZ=a1
x=x+a2
a0=a3
goto v
}
a4=4
a5=aW&7
if uint32(a4)<=uint32(a5){goto w
}
a6=a5
x:a7=4
a8=a1&7
if uint32(a7)<=uint32(a8){goto y
}
a9=a8
z:cc=int32(*_u8(a,uint32(a6*5+a9)+uint32(_consts[207])))
h=cc
b: *_i32(a,uint32(g))=h
cd= *_i32(a,uint32(d)+8)
ce= *_i32(a,uint32(l0+int32(uint32(bo+bp+D)>>(uint(D)%32))*7552+cd<<3)+uint32(_consts[211]))
cf=int32(*_u8(a,uint32(l2)+uint32(_consts[212])))
ba=e<<2
cg= *_i32(a,uint32(ba)+uint32(_consts[213]))
ch=int32(*_u8(a,uint32(l2)+uint32(_consts[214])))
ci= *_i32(a,uint32(ba)+uint32(_consts[215]))
*_i32(a,uint32(l1))=ce*int32(uint32(cf)>>(uint(cg)%32))*int32(uint32(ch)>>(uint(ci)%32))
m.G0=d+80
return
c:bh= *_i32(a,uint32(l0)+uint32(_consts[197]))
base.MemoryFill(m,bh,int32(0),y)
goto d
e:j=1
bl= *_i32(a,uint32(l0)+uint32(_consts[200]))
z=bl<<(uint(j)%32)-16
bc=(l3+base.I64_extend_i32_u(int32(uint32(j<<(uint(z)%32))>>(uint(j)%32))))>>(uint(base.I64_extend_i32_u(z))%64)
goto f
g:bn= *_i32(a,uint32(A)+72)
base.MemoryCopy(m,d+48,bn,B)
goto h
i:base.MemoryCopy(m,d+16,bm,C)
goto j
a:h=0
goto b
n:ao=f
o=f
A:bW=int32(*_u8(a,uint32(b+o)))
bX=int32(*_i8(a,uint32(int32(uint32(bW)>>3))+uint32(_consts[205])))
ap=ao+bX
aq=o+1
if aq!=8{ao=ap
o=aq
goto A
}
ar=ap
p=0
B:bY=int32(*_u8(a,uint32(c+p)))
bZ=int32(*_i8(a,uint32(int32(uint32(bY)>>3))+uint32(_consts[205])))
as=ar+bZ
at=p+1
if at!=8{ar=as
p=at
goto B
}
b0=int32(*_i8(a,uint32(as)+uint32(_consts[206])))
*_i32(a,uint32(g)+4)=b0
if l2==9{goto a
}
au=0
q=au
av=au
C:b1=int32(*_u8(a,uint32(b+q)))
aw=av|b1
ax=q+1
if ax!=8{q=ax
av=aw
goto C
}
ay=0
r=ay
az=ay
D:b2=int32(*_u8(a,uint32(r+c)))
aA=az|b2
aB=r+1
if aB!=8{r=aB
az=aA
goto D
}
aC=4
aD=aw&7
if uint32(aC)<=uint32(aD){goto E
}
aE=aD
F:aF=4
aG=aA&7
if uint32(aF)<=uint32(aG){goto G
}
aH=aG
H:b3=int32(*_u8(a,uint32(aE*5+aH)+uint32(_consts[207])))
h=b3
goto b
m:ac=f
l=f
I:bI=int32(*_u8(a,uint32(b+l)))
bJ=int32(*_i8(a,uint32(int32(uint32(bI)>>3))+uint32(_consts[205])))
ad=ac+bJ
ae=l+1
if ae!=4{ac=ad
l=ae
goto I
}
af=ad
n=0
J:bK=int32(*_u8(a,uint32(c+n)))
bL=int32(*_i8(a,uint32(int32(uint32(bK)>>3))+uint32(_consts[205])))
ag=af+bL
ah=n+1
if ah!=4{af=ag
n=ah
goto J
}
bM=int32(*_i8(a,uint32(ag)+uint32(_consts[206])))
*_i32(a,uint32(g)+4)=bM
if l2==6{goto a
}
ai=4
bN=int32(*_u8(a,uint32(b)+3))
bO=int32(*_u8(a,uint32(b)+2))
bP=int32(*_u8(a,uint32(b)+1))
bQ=int32(*_u8(a,uint32(b)))
aj=(bN|(bO|(bP|bQ)))&7
if uint32(ai)<=uint32(aj){goto K
}
ak=aj
L:al=4
bR=int32(*_u8(a,uint32(c)+3))
bS=int32(*_u8(a,uint32(c)+2))
bT=int32(*_u8(a,uint32(c)+1))
bU=int32(*_u8(a,uint32(c)))
am=(bR|(bS|(bT|bU)))&7
if uint32(al)<=uint32(am){goto M
}
an=am
N:bV=int32(*_u8(a,uint32(ak*5+an)+uint32(_consts[207])))
h=bV
goto b
l:L=f
N=1
O=f
O:by=int32(*_u8(a,uint32(b+O)))
bz=int32(*_i8(a,uint32(int32(uint32(by)>>3))+uint32(_consts[205])))
P=L+bz
k=1
Q=0
if N&k!=0{L=P
N=Q
O=k
goto O
}
R=P
S=Q
T=k
P:bA=int32(*_u8(a,uint32(c+S)))
bB=int32(*_i8(a,uint32(int32(uint32(bA)>>3))+uint32(_consts[205])))
U=R+bB
V=1
if T&V!=0{R=U
S=V
T=0
goto P
}
bC=int32(*_i8(a,uint32(U)+uint32(_consts[206])))
*_i32(a,uint32(g)+4)=bC
if l2==3{goto a
}
W=4
bD=int32(*_u8(a,uint32(b)+1))
bE=int32(*_u8(a,uint32(b)))
X=(bD|bE)&7
if uint32(W)<=uint32(X){goto Q
}
Y=X
R:Z=4
bF=int32(*_u8(a,uint32(c)+1))
bG=int32(*_u8(a,uint32(c)))
aa=(bF|bG)&7
if uint32(Z)<=uint32(aa){goto S
}
ab=aa
T:bH=int32(*_u8(a,uint32(Y*5+ab)+uint32(_consts[207])))
h=bH
goto b
k:bq=int32(*_u8(a,uint32(b)))
E=3
br=int32(*_i8(a,uint32(int32(uint32(bq)>>(uint(E)%32)))+uint32(_consts[205])))
bs=int32(*_u8(a,uint32(c)))
bt=int32(*_i8(a,uint32(int32(uint32(bs)>>(uint(E)%32)))+uint32(_consts[205])))
bu=int32(*_i8(a,uint32(br+bt)+uint32(_consts[206])))
*_i32(a,uint32(g)+4)=bu
if l2==0{goto a
}
F=4
bv=int32(*_u8(a,uint32(b)))
G=bv&7
if uint32(F)<=uint32(G){goto U
}
H=G
V:I=4
bw=int32(*_u8(a,uint32(c)))
J=bw&7
if uint32(I)<=uint32(J){goto W
}
K=J
X:bx=int32(*_u8(a,uint32(H*5+K)+uint32(_consts[207])))
h=bx
goto b
U:H=F
goto V
W:K=I
goto X
Q:Y=W
goto R
S:ab=Z
goto T
K:ak=ai
goto L
M:an=al
goto N
E:aE=aC
goto F
G:aH=aF
goto H
o:s=aI
goto p
r:u=aQ
goto s
w:a6=a4
goto x
y:a9=a7
goto z
}
func Fn29866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,q,c,d,e,r,h,b,i,s,f,t,u,v,w,x int32
var j,k,l,y,n,z,o,A,B,C,D,E,g,F,G,H int32
p=0
if p<l3{goto b
}
H=1
c:return H
b:q=l2&3
c=l0
d=l4
e=255
r=p
d:if l2<=0{g=e
goto a
}
h=0
if base.B2i32(uint32(l2)<4)==h{goto e
}
l=h
y=e
f:n=d+l
z=q
o=c+l<<2
A=y
g:B=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(B)
C=1
D=A&B
E=z-C
if E!=0{n=n+C
z=E
o=o+4
A=D
goto g
}
g=D
a:F=r+1
if F!=l3{c=c+l1
d=d+l5
e=g
r=F
goto d
}
G=255
H=base.B2i32(g&G==G)
goto c
e:b=c
i=h
s=e
h:f=d+i
t=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(f))=uint8(t)
u=4
v=int32(*_u8(a,uint32(b+u)))
*_u8(a,uint32(f+1))=uint8(v)
w=int32(*_u8(a,uint32(b+8)))
*_u8(a,uint32(f+2))=uint8(w)
x=int32(*_u8(a,uint32(b+12)))
*_u8(a,uint32(f+3))=uint8(x)
j=x&(w&(v&(s&t)))
k=i+u
if l2&2147483644!=k{b=b+16
i=k
s=j
goto h
}
if q==0{g=j
goto a
}
l=k
y=j
goto f
}
func Fn29952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var u,H,f,a,v,g,h,w,c,d,e,i,x,y,j,k int32
var z,l,n,o,A,p,q,r,B,C,s,D,t,E,F,G int32
if 0<l2{u=4
H= *(*int32)(unsafe.Add(b,uint32(l3-u)))
f=l0
a=H
v=l2
g=l3
h=l1-u
for{w=h+4
c= *(*int32)(unsafe.Add(b,uint32(w)))
d=24
e= *(*int32)(unsafe.Add(b,uint32(h)))
i=int32(uint32(c)>>(uint(d)%32))+int32(uint32(a)>>(uint(d)%32))-int32(uint32(e)>>(uint(d)%32))
if uint32(i)<256{x=i
}else{x=int32(uint32(i^-1)>>(uint(d)%32))
}
y=24
j=255
k=c&j+a&j-e&j
if uint32(k)<256{z=k
}else{z=int32(uint32(k^-1)>>(uint(y)%32))
}
l=16
n=255
o=int32(uint32(c)>>(uint(l)%32))&n+int32(uint32(a)>>(uint(l)%32))&n-int32(uint32(e)>>(uint(l)%32))&n
if uint32(o)<256{A=o
}else{A=int32(uint32(o^-1)>>24)
}
p=8
q=255
r=int32(uint32(c)>>(uint(p)%32))&q+int32(uint32(a)>>(uint(p)%32))&q-int32(uint32(e)>>(uint(p)%32))&q
if uint32(r)<256{B=r
}else{B=int32(uint32(r^-1)>>24)
}
C=x<<(uint(y)%32)+z+A<<16+B<<8
s= -16711936
D= *(*int32)(unsafe.Add(b,uint32(f)))
t=16711935
E=(C&s+D&s)&s|(C&t+D&t)&t
*(*int32)(unsafe.Add(b,uint32(g)))=E
F=4
G=v-1
if G!=0{f=f+F
a=E
v=G
g=g+F
h=w
continue
}
break
break
}
}else{}
return
}
func Fn30076(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var l,g,h,i,d,e,j,v,w,n,o,x,y,z,A,b int32
var c,p,B,C,D,E int32
var k,F,G,q,r,H,I,J,K,s,f,L,N,t,O,P int64
var u int64
l=0
k=0
g=l
h=l
i=l
c:d= *_i32(a,uint32(l1+i))
e= *_i32(a,uint32(l0+i))
if e!=0{goto d
}
if d==0{f=k
b=g
c=h
goto b
}
if uint32(d)<=255{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[216]))
K=m.T0[z].(func(*base.Module,int32)int64)(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
s=K
f:f=k+s
b=d+g
c=h
b:p=i+4
if p!=1024{k=f
g=b
h=c
i=p
goto c
}
if uint32(c)<=255{goto g
}
B= *(*int32)(unsafe.Add(a,_consts[216]))
N=m.T0[B].(func(*base.Module,int32)int64)(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
t=N
h:if uint32(b)<=255{goto i
}
D= *(*int32)(unsafe.Add(a,_consts[216]))
P=m.T0[D].(func(*base.Module,int32)int64)(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
u=P
j:return u+(t-f)
d:j=d+e
if uint32(e)<=255{goto k
}
v= *(*int32)(unsafe.Add(a,_consts[216]))
G=m.T0[v].(func(*base.Module,int32)int64)(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
q=G
l:n=h+e
o=j+g
r=k+q
if uint32(j)<=255{goto m
}
x= *(*int32)(unsafe.Add(a,_consts[216]))
I=m.T0[x].(func(*base.Module,int32)int64)(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=I+r
b=o
c=n
goto b
k:F= *_i64(a,uint32(e<<3)+uint32(_consts[217]))
q=F
goto l
a:return 0
m:H= *_i64(a,uint32(j<<3)+uint32(_consts[217]))
f=r+H
b=o
c=n
goto b
e:J= *_i64(a,uint32(d<<3)+uint32(_consts[217]))
s=J
goto f
g:L= *_i64(a,uint32(c<<3)+uint32(_consts[217]))
t=L
goto h
i:O= *_i64(a,uint32(b<<3)+uint32(_consts[217]))
u=O
goto j
}
func Fn30171(m*base.Module,l0 int32)int32{a:=m.M
var i,c,d,j,x,k,l,e,n,o,f,p,y,b,z,A int32
var B,C,q,D,r,s,E,g,t,u,F int32
var v,h,G,w int64
i= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+8)
d=i-c
j= *_i32(a,uint32(l0)+4)
v=base.I64_extend_i32_u(d)+base.I64_extend_i32_u((j+7)>>3)
if 4294967296<=uint64(v){goto d
}
k= *_i32(a,uint32(l0)+16)
l=k-c
e=base.I32_wrap_i64(v)
if base.B2i32(c!=k)&base.B2i32(uint32(e)<=uint32(l))!=0{goto e
}
h=1
n=int32(uint32(l*3)>>1)
if uint32(e)<uint32(n){goto f
}
o=e
g:f=o&-1024+1024
p=0
G=base.I64_div_u_s(int64(2147418112),h)
w=base.I64_extend_i32_u(f)
if 4294967295<uint64(h*w){b=p
goto a
}
if uint64(G)<uint64(w){b=p
goto a
}
y=Fn38022(m,f*base.I32_wrap_i64(h))
a=m.M
b=y
a:if b==0{goto h
}
if c==i{goto b
}
if d==0{goto b
}
A= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,A,d)
b:B= *_i32(a,uint32(l0)+8)
Fn38023(m,B)
a=m.M
*_i32(a,uint32(l0)+16)=b+f
*_i32(a,uint32(l0)+12)=b+d
*_i32(a,uint32(l0)+8)=b
C= *_i32(a,uint32(l0)+4)
q=C
i:if 0<q{goto j
}
c: *_i32(a,uint32(l0)+4)=0
F= *_i32(a,uint32(l0)+8)
return F
d: *_i32(a,uint32(l0)+20)=1
x= *_i32(a,uint32(l0)+8)
return x
e:q=j
goto i
f:o=n
goto g
h: *_i32(a,uint32(l0)+20)=1
z= *_i32(a,uint32(l0)+8)
return z
j:D= *_i32(a,uint32(l0))
r=D
k:s= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=s+1
*_u8(a,uint32(s))=uint8(r)
E= *_i32(a,uint32(l0))
g=8
t=int32(uint32(E)>>(uint(g)%32))
*_i32(a,uint32(l0))=t
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=u-g
if g<u{r=t
goto k
}
goto c
goto c
}
func Fn30239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,C,n,c,o,p,f,g,h,q,r,i,b,e,s,D int32
var t,E,u,v,F,w,G,j,x,y,k,l,z,H,A,B int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
C= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l0)+36)
c=n<<1
o=3
p=d&o
f=l1
g=l3
h=l4
b:q= *_i32(a,uint32(C+g<<2))
r= *_i32(a,uint32(f))
i=0
if base.B2i32(uint32(d)<4)==i{goto c
}
x=r
y=i
d:k=q+y<<1
l=x
z=p
e:H=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(k))=uint16(H)
A=z-1
if A!=0{k=k+2
l=c+l
z=A
goto e
}
f:B=1
if 2<=h{f=f+4
g=g+B
h=h-B
goto b
}
a:return
c:b=q
e=r
s=i
g:D=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(b))=uint16(D)
t=c+e
E=int32(*_u16(a,uint32(t)))
*_u16(a,uint32(b+2))=uint16(E)
u=4
v=c+t
F=int32(*_u16(a,uint32(v)))
*_u16(a,uint32(b+u))=uint16(F)
w=c+v
G=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(b+6))=uint16(G)
j=s+u
if d&-4!=j{b=b+8
e=c+w
s=j
goto g
}
if p==0{goto f
}
x=n<<(uint(o)%32)+e
y=j
goto d
}
func Fn30284(m*base.Module,l0 int32){a:=m.M
var g,w,b,h,x,d,i,j,y,z,e,k,A,l,n,o int32
var B,p,C,D,f,q,E,r,s,t,F,u,G,H,v,I int32
var c int64
g=0
w=m.G0
b=w-32
m.G0=b
h= *_i32(a,uint32(l0)+364)
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
x= *_i32(a,uint32(l0)+244)
if g<x{goto b
}
c:m.G0=b+32
return
b:d=l0+248
i=g
d:j= *_i32(a,uint32(d))
y= *_i32(a,uint32(j)+24)
z= *_i32(a,uint32(j)+20)
e=z<<2
k=e+(b+16)
A= *_i32(a,uint32(k))
if A==0{goto e
}
f:f=y<<2
q=b+f
E= *_i32(a,uint32(q))
if E==0{goto g
}
h:v=i+1
I= *_i32(a,uint32(l0)+244)
if v<I{d=d+4
i=v
goto d
}
goto c
e:l=e+(l0+88)
n= *_i32(a,uint32(l))
if n==0{goto i
}
p=n
j:C= *_i32(a,uint32(e+(h+84)))
Fn30280(m,l0,p,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(k))=1
goto f
i:o=Fn30354(m,l0)
a=m.M
B=m.ExcPending
if B==0{*_i32(a,uint32(l))=o
p=o
goto j
}
a:return
g:r=f+(l0+104)
s= *_i32(a,uint32(r))
if s==0{goto k
}
u=s
l:G= *_i32(a,uint32(f+(h+100)))
Fn30280(m,l0,u,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(q))=1
goto h
k:t=Fn30354(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(r))=t
u=t
goto l
}
func Fn30302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,H,I,c,n,o,p,q,r,s,f,g,h,i,t,u int32
var v,w,x,y,b,z,j,d,A,B,k,C,D,E,J,F int32
var l,K,G,L,N,O int32
e=int32(*_u8(a,uint32(l2)))
H=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=e-H
I= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{n=c&3
if n!=0{o=l2
p=c
q=l4
r=n
s=e
for{f=q+4
g=1
h=o+g
i=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(f))=i-s
t=p-g
u=r-g
if u!=0{o=h
p=t
q=f
r=u
s=i
continue
}
break
break
}
v=h
w=t
x=f
y=i
}else{v=l2
w=c
x=l4
y=e
}
if uint32(l5-2)<3{}else{b=x+16
z=y
j=0
for{d=v+j
A=int32(*_u8(a,uint32(d+1)))
*_i32(a,uint32(b-12))=A-z
B=int32(*_u8(a,uint32(d+2)))
*_i32(a,uint32(b-8))=B-A
k=4
C=int32(*_u8(a,uint32(d+3)))
*_i32(a,uint32(b-k))=C-B
D=int32(*_u8(a,uint32(d+k)))
*_i32(a,uint32(b))=D-C
E=j+k
if w!=E{b=b+16
z=D
j=E
continue
}
break
break
}
}
}
J= *_i32(a,uint32(l0)+200)
if J==0{}else{F=I+l1<<2
l=F+52
K= *_i32(a,uint32(l))
G=K-1
*_i32(a,uint32(l))=G
if G!=0{}else{L= *_i32(a,uint32(l0)+200)
N= *_i32(a,uint32(l0)+264)
O=base.I32_div_u_s(L,N)
*_i32(a,uint32(l))=O
*_i32(a,uint32(F+12))=19163
}
}
return
}
func Fn30485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,z,e,p,q,b,f,A,B,r,c,s,t,u,v,w int32
var d,g,h,i,C,j,D,k,n,E,F,o,G,H,l,I int32
var J,x int32
y= *_i32(a,uint32(l2))
z= *_i32(a,uint32(l3))
*_i32(a,uint32(l4))=(y+z)&65535
e=l5-1
if e==0{}else{p=e&3
if p!=0{q=e
b=0
for{f=4
A= *_i32(a,uint32(l2+b+f))
B= *_i32(a,uint32(l3+b+f))
*_i32(a,uint32(l4+b+f))=(A+B)&65535
r=q-1
c=b+f
if p<<2!=c{q=r
b=c
continue
}
break
break
}
s=r
t=l2+c
u=l3+c
v=l4+c
}else{s=e
t=l2
u=l3
v=l4
}
if uint32(l5-2)<3{}else{w=s
d=0
for{g=v+d
h=4
i=t+d
C= *_i32(a,uint32(i+h))
j=u+d
D= *_i32(a,uint32(j+h))
k=65535
*_i32(a,uint32(g+h))=(C+D)&k
n=8
E= *_i32(a,uint32(i+n))
F= *_i32(a,uint32(j+n))
*_i32(a,uint32(g+n))=(E+F)&k
o=12
G= *_i32(a,uint32(i+o))
H= *_i32(a,uint32(j+o))
*_i32(a,uint32(g+o))=(G+H)&k
l=16
I= *_i32(a,uint32(i+l))
J= *_i32(a,uint32(j+l))
*_i32(a,uint32(g+l))=(I+J)&k
x=w-h
if x!=0{w=x
d=d+l
continue
}
break
break
}
}
}
return
}
func Fn30776(m*base.Module,l0 int32){a:=m.M
var p,q,r,b,g,h,c,d,s,i,e,f,t,u,v,j int32
var k,w,x,l,y,n,z,o,A,B,C,D,E int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto f
}
g= *_i32(a,uint32(b)+96)
if g==0{goto a
}
h= *_i32(a,uint32(b)+108)
if h==0{goto a
}
c= *_i32(a,uint32(g)+8)
d=h
g:s= *_i32(a,uint32(d)+8)
if l0!=s{goto h
}
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d))
if f!=0{goto i
}
*_i32(a,uint32(b)+108)=e
j:if e!=0{goto k
}
*_i32(a,uint32(b)+112)=f
l:t= *_i32(a,uint32(c)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,c,d)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(b)+88)
if v!=l0{goto c
}
j=0
*_i32(a,uint32(b)+88)=j
k= *_i32(a,uint32(b)+108)
if k==j{goto c
}
w= *_i32(a,uint32(k)+8)
*_i32(a,uint32(b)+88)=w
c:x= *_i32(a,uint32(g)+12)
l= *_i32(a,uint32(x)+60)
if l!=0{goto m
}
n:n= *_i32(a,uint32(l0)+8)
if n!=0{goto o
}
p:o= *_i32(a,uint32(l0)+40)
if o!=0{goto q
}
d: *_i32(a,uint32(l0)+40)=0
C= *_i32(a,uint32(c)+8)
m.T0[C].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
a:E=m.G0
m.G0=E+32
return
e:base.Wasm_trap_unreachable()
for{}
f:goto a
h:i= *_i32(a,uint32(d)+4)
if i!=0{d=i
goto g
}
goto a
i: *_i32(a,uint32(f)+4)=e
goto j
k: *_i32(a,uint32(e))=f
goto l
b:return
m:m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto n
o:m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto p
q:A= *_i32(a,uint32(c)+8)
m.T0[A].(func(*base.Module,int32,int32))(m,c,o)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto d
goto d
}
func Fn30882(m*base.Module,l0 int32)int32{a:=m.M
var t,u,v,w,b,c,x,f,i,g,y,h,z,A,j,d int32
var B,k,l,C,n,o,D,p,q,E,r,F,s,e,G int32
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
m.G0=v-32
w= *_i32(a,uint32(l0)+156)
b= *_i32(a,uint32(w))
c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
x= *_i32(a,uint32(b)+40)
if x!=0{goto b
}
f=c<<1
if f<0{e=6
goto a
}
if f!=0{goto d
}
j=c
d=0
e:B=1
*_u8(a,uint32(b)+16)=uint8(B)
*_i32(a,uint32(b)+40)=d
k=d+j<<3
*_i32(a,uint32(b)+44)=k
l= *_i32(a,uint32(b)+24)
if l!=0{goto f
}
n=0
g: *_i32(a,uint32(b)+60)=n
o= *_i32(a,uint32(b)+28)
if o!=0{goto h
}
p=0
i: *_i32(a,uint32(b)+64)=p
q= *_i32(a,uint32(b)+32)
if q!=0{goto j
}
r=0
k: *_i32(a,uint32(b)+68)=r
F=int32(*_u16(a,uint32(b)+22))
s=F<<3
*_i32(a,uint32(b)+80)=k+s
*_i32(a,uint32(b)+76)=s+d
b:e=0
a:G=m.G0
m.G0=G+32
return e
c:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+40)=0
e=64
goto a
d:if 268435455<uint32(f){e=10
goto a
}
i= *_i32(a,uint32(b))
g=c<<4
y= *_i32(a,uint32(i)+4)
h=m.T0[y].(func(*base.Module,int32,int32)int32)(m,i,g)
a=m.M
z=m.ExcPending
if z!=0{goto m
}
if h==0{goto l
}
if g!=0{goto n
}
o:A= *_i32(a,uint32(b)+4)
j=A
d=h
goto e
m:return 0
n:base.MemoryFill(m,h,int32(0),g)
goto o
f:C=int32(*_u16(a,uint32(b)+22))
n=l+C<<3
goto g
h:D=int32(*_u16(a,uint32(b)+22))
p=o+D
goto i
j:E=int32(*_u16(a,uint32(b)+20))
r=q+E<<1
goto k
}
func Fn30948(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,c,C,i,D,E,F,G,j,H,k,l,n,I,J,K int32
var o,L,N,O,p,b,P,d,e,g,Q,h,q,R int32
var r,s,S,t,u,v,w,T,x,y,f,z,A,U int64
B=m.G0
c=B-16
m.G0=c
C= *_i32(a,uint32(l0)+308)
if C!=3{goto a
}
i= *_i32(a,uint32(l0)+348)
D= *_i32(a,uint32(l0)+340)
if i==D{goto a
}
E= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0)+344)
G= *_i32(a,uint32(l0)+336)
j=Fn30786(m,E,4,F,G,i,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l0)+348)=j
k= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=k
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l0)+344)=l
n=l<<2
if n!=0{goto d
}
e:J= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+340)=J
a:K= *_i32(a,uint32(l0)+16)
if K==0{goto f
}
g:m.G0=c+16
return
c:return
d:I= *_i32(a,uint32(l0)+340)
base.MemoryCopy(m,j,I,n)
goto e
f:o= *_i32(a,uint32(l0)+220)
if o==0{goto h
}
e=o
i:g=0
y=base.I64_extend_i32_s(e)
Q=base.B2i32(e<g)
if e<g{goto j
}
f=y
k:if f==0{goto l
}
z=base.I64_extend_i32_s(l2)
if l2<0{goto m
}
A=z
n:U=base.I64_div_u_s(A<<16+int64(uint64(f)>>1),f)
h=base.I32_wrap_i64(U)
o:if base.B2i32(l2<0)^Q!=0{goto p
}
q=h
q:R= *_i32(a,uint32(l0)+340)
*_i32(a,uint32(R+l1<<2))=q
goto g
h:r=int64(*_i16(a,uint32(l0)+250))
if r==0{goto r
}
s=int64(*_i16(a,uint32(l0)+248))
if s==0{goto s
}
S=int64(*_i32(a,uint32(l0)+212))
t=S*s
u=63
v= -8192
w=14
T=int64(*_i32(a,uint32(l0)+216))
x=T*r
O=m.G0
p=16
b=O-p
m.G0=b
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(x+x>>(uint(u)%64)-v)>>(uint(w)%64)))
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(int64(uint64(t+t>>(uint(u)%64)-v)>>(uint(w)%64)))
P=Fn30833(m,b+8)
a=m.M
m.G0=b+p
d=P
b: *_i32(a,uint32(l0)+220)=d
e=d
goto i
r:L= *_i32(a,uint32(l0)+212)
d=L
goto b
s:N= *_i32(a,uint32(l0)+216)
d=N
goto b
j:f=0-y
goto k
l:h=2147483647
goto o
m:A=0-z
goto n
p:q=g-h
goto q
}
func Fn31005(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,aA,aB,b,aC,aD,aE,e,S,c,w,aF,x,T,y,z int32
var aG,A,U,B,C,aH,D,V,E,F,aI,G,W,H,I,aJ int32
var J,X,K,L,aK,N,Y,aL,O,Z,aM,d,P,f,g,aa int32
var h,ab,i,ac,j,ad,Q,k,l,n,o,p,ae,af,ag,ah int32
var ai,R,aN,aO int32
var aj,q,aP,ak,r,al,am,aQ,an,s,ao,ap,aR,aq,t,ar int64
var as,aS,at,u,au,av,aT,aw,v,ax,ay,aU,aV int64
az=m.G0
aA=m.G4
if az-aA<65536{base.Wasm_trap_unreachable()
for{}
}else{aB=m.G0
b=aB-32
m.G0=b
aC= *_i32(a,uint32(l1)+52)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,6,b,3)
a=m.M
aE=m.ExcPending
if aE!=0{return
}
if aD<=5{*_i32(a,uint32(l1)+12)=3
}else{e= *_i32(a,uint32(b)+12)
if e==0{*_i32(a,uint32(l1)+12)=3
}else{S=e>>31
c=e^S-S
if c!=65536{w=0
aj=base.I64_extend_i32_s(c)
aF=base.B2i32(c<w)
if c<w{q=0-aj
}else{q=aj
}
if q==0{x=2147483647
}else{aP=base.I64_div_u_s(base.I64_extend_i32_s(int32(1000))<<16+int64(uint64(q)>>1),q)
x=base.I32_wrap_i64(aP)
}
if 0^aF!=0{T=w-x
}else{T=x
}
*_u16(a,uint32(l0)+68)=uint16(T)
y= *_i32(a,uint32(b))
z=0
ak=base.I64_extend_i32_s(c)
aG=base.B2i32(c<z)
if c<z{r=0-ak
}else{r=ak
}
if r==0{A=2147483647
}else{al=base.I64_extend_i32_s(y)
if y<0{am=0-al
}else{am=al
}
aQ=base.I64_div_u_s(am<<16+int64(uint64(r)>>1),r)
A=base.I32_wrap_i64(aQ)
}
if base.B2i32(y<0)^aG!=0{U=z-A
}else{U=A
}
*_i32(a,uint32(b))=U
B= *_i32(a,uint32(b)+4)
C=0
an=base.I64_extend_i32_s(c)
aH=base.B2i32(c<C)
if c<C{s=0-an
}else{s=an
}
if s==0{D=2147483647
}else{ao=base.I64_extend_i32_s(B)
if B<0{ap=0-ao
}else{ap=ao
}
aR=base.I64_div_u_s(ap<<16+int64(uint64(s)>>1),s)
D=base.I32_wrap_i64(aR)
}
if base.B2i32(B<0)^aH!=0{V=C-D
}else{V=D
}
*_i32(a,uint32(b)+4)=V
E= *_i32(a,uint32(b)+8)
F=0
aq=base.I64_extend_i32_s(c)
aI=base.B2i32(c<F)
if c<F{t=0-aq
}else{t=aq
}
if t==0{G=2147483647
}else{ar=base.I64_extend_i32_s(E)
if E<0{as=0-ar
}else{as=ar
}
aS=base.I64_div_u_s(as<<16+int64(uint64(t)>>1),t)
G=base.I32_wrap_i64(aS)
}
if base.B2i32(E<0)^aI!=0{W=F-G
}else{W=G
}
*_i32(a,uint32(b)+8)=W
H= *_i32(a,uint32(b)+16)
I=0
at=base.I64_extend_i32_s(c)
aJ=base.B2i32(c<I)
if c<I{u=0-at
}else{u=at
}
if u==0{J=2147483647
}else{au=base.I64_extend_i32_s(H)
if H<0{av=0-au
}else{av=au
}
aT=base.I64_div_u_s(av<<16+int64(uint64(u)>>1),u)
J=base.I32_wrap_i64(aT)
}
if base.B2i32(H<0)^aJ!=0{X=I-J
}else{X=J
}
*_i32(a,uint32(b)+16)=X
K= *_i32(a,uint32(b)+20)
L=0
aw=base.I64_extend_i32_s(c)
aK=base.B2i32(c<L)
if c<L{v=0-aw
}else{v=aw
}
if v==0{N=2147483647
}else{ax=base.I64_extend_i32_s(K)
if K<0{ay=0-ax
}else{ay=ax
}
aU=base.I64_div_u_s(ay<<16+int64(uint64(v)>>1),v)
N=base.I32_wrap_i64(aU)
}
if base.B2i32(K<0)^aK!=0{Y=L-N
}else{Y=N
}
*_i32(a,uint32(b)+20)=Y
aL= *_i32(a,uint32(b)+12)
if aL<0{O= -65536
}else{O=65536
}
*_i32(a,uint32(b)+12)=O
Z=O
}else{Z=e
}
aM= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+440)=aM
*_i32(a,uint32(l0)+452)=Z
aV= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l0)+444)=base.I64_rotl(aV,int64(32))
d=l0+440
P=0
if d==P{R=P
}else{f= *_i32(a,uint32(d)+4)
g=31
aa=f>>(uint(g)%32)
h= *_i32(a,uint32(d))
ab=h>>(uint(g)%32)
i= *_i32(a,uint32(d)+8)
ac=i>>(uint(g)%32)
j= *_i32(a,uint32(d)+12)
ad=j>>(uint(g)%32)
Q=f^aa-aa|(h^ab-ab)|(i^ac-ac)|(j^ad-ad)
if Q<=0{R=P
}else{if 32768<=uint32(Q){k=17-base.I32_clz(Q)
l=j>>(uint(k)%32)
n=h>>(uint(k)%32)
o=i>>(uint(k)%32)
p=f>>(uint(k)%32)
}else{l=j
n=h
o=i
p=f
}
ae=0
af=o*p
ag=l*n
ah=ag-af
if ah<ae{ai=ae-(af+ag)
}else{ai=ah
}
R=base.B2i32(uint32(int32(uint32(o*o+l*l+p*p+n*n)>>5))<uint32(ai))
}
}
if R==0{*_i32(a,uint32(l1)+12)=3
}else{aN=int32(*_i16(a,uint32(b)+18))
*_i32(a,uint32(l0)+456)=aN
aO=int32(*_i16(a,uint32(b)+22))
*_i32(a,uint32(l0)+460)=aO
}
}
}
m.G0=b+32
return
}
}
func Fn31074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,u,b,e,h,i,v,w,x,j,k,y,z,A,d int32
var l,n,g,f,o,B,C,D,p,E,F,G,c,q,H,r int32
var I int32
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0)+760)
if b==0{goto c
}
e= *_i32(a,uint32(b)+1500)
if e==65535{r=6
goto f
}
if l1!=0{goto g
}
h:if l2!=0{goto i
}
j:if l3==0{goto c
}
H= *_i32(a,uint32(b)+1508)
*_i32(a,uint32(l3))=H
c:r=0
f:I=m.G0
m.G0=I+32
return r
e:base.Wasm_trap_unreachable()
for{}
g:h= *_i32(a,uint32(b)+3092)
if h==0{goto k
}
l=h
l: *_i32(a,uint32(l1))=l
goto h
k:if 391<=uint32(e){goto m
}
j=0
k= *_i32(a,uint32(b)+3080)
if k==j{d=j
goto b
}
y= *_i32(a,uint32(k)+20)
z=m.T0[y].(func(*base.Module,int32)int32)(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
d=z
b: *_i32(a,uint32(b)+3092)=d
l=d
goto l
m:i=e-391
v= *_i32(a,uint32(b)+1356)
if uint32(v)<=uint32(i){d=0
goto b
}
w= *_i32(a,uint32(b)+1360)
x= *_i32(a,uint32(w+i<<2))
d=x
goto b
d:return 0
i:n= *_i32(a,uint32(b)+3096)
if n==0{goto n
}
q=n
o: *_i32(a,uint32(l2))=q
goto j
n:g=0
f= *_i32(a,uint32(b)+1504)
if f==65535{c=g
goto a
}
if 391<=uint32(f){goto p
}
p= *_i32(a,uint32(b)+3080)
if p==0{c=g
goto a
}
E= *_i32(a,uint32(p)+20)
F=m.T0[E].(func(*base.Module,int32)int32)(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
c=F
a: *_i32(a,uint32(b)+3096)=c
q=c
goto o
p:o=f-391
B= *_i32(a,uint32(b)+1356)
if uint32(B)<=uint32(o){c=g
goto a
}
C= *_i32(a,uint32(b)+1360)
D= *_i32(a,uint32(C+o<<2))
c=D
goto a
}
func Fn31187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,r,s,t,u,j,b,v,w,x,k,l,y,z,A,n int32
var o,B,C,D,E,F,d,G,H,c,I,p,g,f,q,h int32
var J,i,K,L,N,O int32
e= *_i32(a,uint32(l1))
if e==0{return 35
}
r= *_i32(a,uint32(e)+16)
if uint32(r)<=uint32(l2){return 6
}
s= *_i32(a,uint32(e)+140)
t= *_i32(a,uint32(s)+52)
if l2==0{u= *_i32(a,uint32(e)+148)
j=u
}else{j=l2-1
}
b=t+j*36
v= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+84)=v
w=int32(*_u16(a,uint32(b)+12))
*_i32(a,uint32(l0)+80)=w
x=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(l0)+76)=x
k=int32(*_i16(a,uint32(b)+20))
l=int32(*_i16(a,uint32(b)+16))
y=int32(*_u16(a,uint32(b)+10))
z= *_i32(a,uint32(b)+24)
Fn30754(m,l0,z)
a=m.M
A=m.ExcPending
if A!=0{return 0
}
n= *_i32(a,uint32(e)+140)
o=int32(*_u16(a,uint32(n)+92))
if base.I32_popcnt(o)!=1{}else{switch base.I32_ctz(o){case 0:B=1
*_u8(a,uint32(l0)+94)=uint8(B)
case 1:C=3
*_u8(a,uint32(l0)+94)=uint8(C)
case 2:D=4
*_u8(a,uint32(l0)+94)=uint8(D)
case 3:E=256
*_u16(a,uint32(l0)+92)=uint16(E)
F=2
*_u8(a,uint32(l0)+94)=uint8(F)
default:}
}
*_i32(a,uint32(l0)+104)=k
*_i32(a,uint32(l0)+100)=l
*_i32(a,uint32(l0)+72)=1651078259
d=6
*_i32(a,uint32(l0)+40)=y<<(uint(d)%32)
*_i32(a,uint32(l0)+36)=k<<(uint(d)%32)
*_i32(a,uint32(l0)+32)=l<<(uint(d)%32)
G= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+24)=G<<(uint(d)%32)
H= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+28)=H<<(uint(d)%32)
c=l0+24
I=int32(*_u16(a,uint32(n)+6))
p=I<<(uint(d)%32)
g= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+12)
if f<g{q=g
}else{q=f
}
if f<0{h=q
}else{h=g-f
}
if p==0{J=base.I32_div_s(h*12,int32(10))
i=J
}else{i=p
}
*_i32(a,uint32(c)+28)=i
K=base.I32_div_s(i-h,int32(2))
*_i32(a,uint32(c)+24)=K
L= *_i32(a,uint32(c)+8)
N= *_i32(a,uint32(c)+16)
O=base.I32_div_s(N,int32(-2))
*_i32(a,uint32(c)+20)=L+O
return 0
}
func Fn31276(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var t,a,u,v,g,e,f,w,x,h,i,j,y,z,k,l int32
var n,A,B,o,p,q,C,D,r,s,d,c int32
t=m.G0
a=t-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
u=Fn30827(m,l0,a+12)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g!=0{c=g
goto a
}
e=base.I32_extend8_s(u)
if e== -128{goto d
}
f=e&127
if 0<=e{d=f
goto c
}
w=Fn30827(m,l0,a+12)
b=m.M
x=m.ExcPending
if x!=0{goto b
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
if h!=0{c=h
goto a
}
i=base.I32_extend8_s(w)
j=i&127|f<<7
if 0<=i{d=j
goto c
}
y=Fn30827(m,l0,a+12)
b=m.M
z=m.ExcPending
if z!=0{goto b
}
k= *(*int32)(unsafe.Add(b,uint32(a)+12))
if k!=0{c=k
goto a
}
l=base.I32_extend8_s(y)
n=l&127|j<<7
if 0<=l{d=n
goto c
}
A=Fn30827(m,l0,a+12)
b=m.M
B=m.ExcPending
if B!=0{goto b
}
o= *(*int32)(unsafe.Add(b,uint32(a)+12))
if o!=0{c=o
goto a
}
p=base.I32_extend8_s(A)
q=p&127|n<<7
if 0<=p{d=q
goto c
}
C=Fn30827(m,l0,a+12)
b=m.M
D=m.ExcPending
if D!=0{goto b
}
r= *(*int32)(unsafe.Add(b,uint32(a)+12))
if r!=0{c=r
goto a
}
if 15<uint32(f){goto e
}
s=base.I32_extend8_s(C)
if s<0{c=8
goto a
}
d=s&127|q<<7
c: *(*int32)(unsafe.Add(b,uint32(l1)))=d
c=0
a:m.G0=a+16
return c
b:return 0
d:c=8
goto a
e:c=8
goto a
}
func Fn31335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,e,q,i,j,k,c,r,s,t,u,v,w,l,f,d int32
var x,y,z,A,n,B,C,b,o,D,E,F,G,p,H,I int32
var g int32
h=3
e=l1+2
if uint32(l2)<uint32(e){g=h
goto a
}
q=int32(*_u8(a,uint32(l1)))
i=q<<8
j=int32(*_u8(a,uint32(l1)+1))
k=i|j
if uint32(l2)<uint32(e+k<<2){g=h
goto a
}
c= *_i32(a,uint32(l0)+12)
r=int32(*_u8(a,uint32(c)+14))
s=int32(*_u16(a,uint32(c)+12))
t=int32(*_u16(a,uint32(c)+10))
u=int32(*_u8(a,uint32(c)+8))
v=int32(*_u16(a,uint32(c)+6))
w=int32(*_u16(a,uint32(c)+4))
if k==0{goto b
}
l=1
f=i+j-l
d=e
c:x=int32(*_u8(a,uint32(d+1)))
y=int32(*_u8(a,uint32(d)))
z=int32(*_i8(a,uint32(d+2)))
A=int32(*_i8(a,uint32(d+3)))
n=Fn31295(m,l0,x|y<<8,l3+z,l4+A,l5+l,0)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
if n!=0{goto e
}
if f!=0{f=f-1
d=d+4
goto c
}
e:C= *_i32(a,uint32(l0)+12)
b=C
o=n
f: *_u16(a,uint32(b)+14)=uint16(r)
*_u16(a,uint32(b)+8)=uint16(u)
D=base.I32_extend8_s(s)
*_u16(a,uint32(b)+12)=uint16(D)
E=base.I32_extend8_s(t)
*_u16(a,uint32(b)+10)=uint16(E)
F=base.I32_extend8_s(v)
*_u16(a,uint32(b)+6)=uint16(F)
G=base.I32_extend8_s(w)
*_u16(a,uint32(b)+4)=uint16(G)
p= *_i32(a,uint32(l0)+8)
H=int32(*_u8(a,uint32(p)+4))
*_u16(a,uint32(b)+2)=uint16(H)
I=int32(*_u8(a,uint32(p)))
*_u16(a,uint32(b))=uint16(I)
g=o
a:return g
b:b=c
o=0
goto f
d:return 0
}
func Fn31455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,y,c,q,z,b,d,A,B,e,r,h,C,D,i,s int32
var E,f,j,t,k,u,l,F,v,w,x,G,n,o,p int32
g= *_i32(a,uint32(l0)+68)
if g!=0{goto c
}
d:c= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+68)=c
q=c+28
*_i32(a,uint32(l0)+32)=q
z= *_i32(a,uint32(l0)+28)
if uint32(z)<=uint32(q){goto e
}
*_i32(a,uint32(c)+12)=0
b=c
f:d=int32(*_u8(a,uint32(l0)+40))
*_u16(a,uint32(b)+20)=uint16(d)
if l1==1{goto g
}
D= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+48)
s= *_i32(a,uint32(l0)+4)
if D<=i&(s-1){goto h
}
i:f=i&(0-s)
j=i
a:t= *_i32(a,uint32(l0)+56)
if f<t{goto j
}
k=t
k:u= *_i32(a,uint32(l0)+52)
if u<k{goto l
}
l=u
m:F= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=l>>(uint(F)%32)
v=0
w=80
if l!=j{n=l1
o=w
p=v
goto b
}
x= *_i32(a,uint32(l0)+32)
G= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(x))=G
*_i32(a,uint32(l0)+32)=x+4
n=l1
o=w
p=v
b: *_i32(a,uint32(l0+o))=n
return p
c:y= *_i32(a,uint32(g)+12)
if y==0{b=g
goto f
}
goto d
e:n=98
o=36
p=1
goto b
g:A=d|8
*_u16(a,uint32(b)+20)=uint16(A)
B= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(l0)+4)
h=(e+r-1)&(0-r)
if h-e<B{f=h
j=e
goto a
}
C=d|40
*_u16(a,uint32(b)+20)=uint16(C)
f=h
j=e
goto a
h:E=d|16
*_u16(a,uint32(b)+20)=uint16(E)
goto i
j:k=f
goto k
l:l=k
goto m
}
func Fn31502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,S,f,p,q,g,u,D,E,r,v,h,c,d,F,T int32
var U,s,V,w,W,G,H,e,b,I,x,J,X,l,Y,y int32
var n,K,z,i,Z,L,N,o,O,aa,P,Q,j,k,ab,t int32
var R,A,B int32
C=0
S=m.G0
f=S-16
m.G0=f
p= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=p
if uint32(l1)<=uint32(p){A=p
B=C
goto d
}
q=p
g=C
h:u=0
D=int32(*_u8(a,uint32(q)))
switch D-37{case 0:goto i
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22:j=u
k=g
goto b
case 3:goto j
case 23:goto k
default:}
switch D-123{case 0:goto l
default:j=u
k=g
case 2:goto m
}
b:ab= *_i32(a,uint32(f)+12)
t=ab+1
*_i32(a,uint32(f)+12)=t
if base.B2i32(j==0)&base.B2i32(uint32(t)<uint32(l1))!=0{q=t
g=k
goto h
}
if k!=0{goto n
}
R=j
o:A=t
B=R
d: *_i32(a,uint32(l0))=A
m.G0=f+16
return B
e:j=0
k=Q
goto b
i:o=q+1
O=37
p:switch O&255-10{case 0,3:goto q
default:}
if l1!=o{goto r
}
P=l1
s: *_i32(a,uint32(f)+12)=P
Q=g
goto e
k:J=f+12
X=m.G0
l=X-16
m.G0=l
Y= *_i32(a,uint32(J))
y=Y+1
*_i32(a,uint32(l)+12)=y
if uint32(l1)<=uint32(y){i=y
goto c
}
t:Fn31500(m,l+12,l1)
a=m.M
n= *_i32(a,uint32(l)+12)
if uint32(l1)<=uint32(n){i=n
goto c
}
K=int32(*_u8(a,uint32(n)))
if uint32((K-48)&255)<=9{goto f
}
switch K-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto f
default:i=n
}
c:if uint32(i)<uint32(l1){goto u
}
v:L=i+1
N=0
w: *_i32(a,uint32(J))=L
m.G0=l+16
j=N
k=g
goto b
j:r=f+12
v= *_i32(a,uint32(r))
if uint32(v)<uint32(l1){goto x
}
I=v
y: *_i32(a,uint32(r))=I
x=3
g:j=x
k=g
goto b
m:E=g-1
if E!=0{j=u
k=E
goto b
}
A=q+1
B=0
goto d
l:Q=g+1
goto e
x:h=v
c=0
z:d=h+1
F=int32(*_u8(a,uint32(h)))
switch F-40{case 0:goto A
case 1:goto B
default:}
if F!=92{e=c
b=d
goto a
}
if l1==d{goto C
}
T=int32(*_u8(a,uint32(d)))
switch T-40{case 0,1,52,58,62,70,74,76:goto D
default:}
if uint32(l1)<=uint32(d){e=c
b=d
goto a
}
U=int32(*_u8(a,uint32(d)))
if U&248!=48{e=c
b=d
goto a
}
s=h+2
if uint32(l1)<=uint32(s){goto E
}
V=int32(*_u8(a,uint32(s)))
if V&248!=48{e=c
b=s
goto a
}
w=h+3
if uint32(l1)<=uint32(w){goto F
}
W=int32(*_u8(a,uint32(h)+3))
if W&248==48{goto G
}
G=w
H:e=c
b=G
a:if uint32(b)<uint32(l1){h=b
c=e
goto z
}
I=b
goto y
D:e=c
b=h+2
goto a
B:H=c-1
if H!=0{e=H
b=d
goto a
}
*_i32(a,uint32(r))=d
x=0
goto g
A:e=c+1
b=d
goto a
C: *_i32(a,uint32(r))=d
x=3
goto g
E:e=c
b=s
goto a
F:e=c
b=w
goto a
G:G=h+4
goto H
I:i=z
goto c
f:z=n+1
*_i32(a,uint32(l)+12)=z
if uint32(z)<uint32(l1){goto t
}
goto I
u:Z=int32(*_u8(a,uint32(i)))
if Z!=62{L=i
N=3
goto w
}
goto v
q:P=o-1
goto s
r:aa=int32(*_u8(a,uint32(o)))
o=o+1
O=aa
goto p
n:R=3
goto o
}
func Fn31635(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,L,o,N,O,b,P,p,q,Q,r,s,t,e,u int32
var f,v,w,x,g,y,h,i,z,A,B,C,D,E,F,R int32
var S,j,G,H,T,c,U,k,l,V,I,J,K int32
n=0
d= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l1)+4)
if L<d{goto d
}
b=d
e:P= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b
p= *_i32(a,uint32(l1)+12)
if 0<b{goto f
}
j=b
g:G=P-j
if G<=0{goto a
}
H=G<<2
if H==0{goto a
}
base.MemoryFill(m,p+j<<2,int32(0),H)
a:T= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=T
c= *_i32(a,uint32(l1))
if 0<c{goto h
}
if c!=0{goto b
}
c: *_i32(a,uint32(l1)+8)=0
b:K=0
i:return K
d:o=Fn31607(m,l1,d)
a=m.M
N=m.ExcPending
if N!=0{goto j
}
if o!=0{K=o
goto i
}
O= *_i32(a,uint32(l0))
b=O
goto e
j:return 0
f:q=b<<2
Q= *_i32(a,uint32(l0)+12)
r=q+Q
s=q+p
if b!=1{goto k
}
C=r
D=n
E=s
l:F=4
R= *_i32(a,uint32(C-F))
*_i32(a,uint32(E-F))=D<<27|int32(uint32(R)>>1)
m:S= *_i32(a,uint32(l1))
j=S
goto g
k:t=b&2147483646
e=r
u=n
f=s
n:v=4
w=27
x= *_i32(a,uint32(e-v))
g=1
*_i32(a,uint32(f-v))=u<<(uint(w)%32)|int32(uint32(x)>>(uint(g)%32))
y=8
h=f-y
i=e-y
z= *_i32(a,uint32(i))
*_i32(a,uint32(h))=x<<(uint(w)%32)&134217728|int32(uint32(z)>>(uint(g)%32))
A=z&g
B=t-2
if B!=0{t=B
e=i
u=A
f=h
goto n
}
if b&1==0{goto m
}
C=i
D=A
E=h
goto l
h:U= *_i32(a,uint32(l1)+12)
k=U+c<<2-4
l=c+1
o:V= *_i32(a,uint32(k))
if V!=0{goto b
}
*_i32(a,uint32(l1))=l-2
I=1
J=l-I
if I<J{k=k-4
l=J
goto o
}
goto c
goto c
}
func Fn31740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,x,y,c,h,z,i,A,e,B,C,D,E,F,d,G int32
var H,I,J,K,b,j,g,L,N,O,P,k,Q,l,n,R int32
var S,T,U,V,W,X,o,p,q,r,Y,Z,aa,f,ab,s int32
var ac,t,u,ad,ae,af,ag,ah,ai,v int32
_,_,_,_,_,_,_=E,J,R,T,ad,af,ah
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
c=y-112
m.G0=c
h=0
z= *_i32(a,uint32(l3))
if z<=h{goto g
}
v=h
h:m.G0=c+112
return v
f:base.Wasm_trap_unreachable()
for{}
g:i=Fn15043(m,l1,25987672,25987892,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=Fn34399(m,c+76)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(i))
D= *_i32(a,uint32(C)+48)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,i,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=Fn34278(m,64)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d==0{goto i
}
H=2
*_u16(a,uint32(d)+4)=uint16(H)
*_i32(a,uint32(d))=26254004
I=64
*_u16(a,uint32(c)+12)=uint16(I)
J=Fn35502(m,d,c+12,0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(c)+8)=25833302
b=c+12
j=8
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(c+j))
if g==0{goto j
}
N=int32(*_u16(a,uint32(g+18)))
if N!=0{goto k
}
P=296
*_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(P)
*_i32(a,uint32(b)+12)=10
b:k=0
Q= *_i32(a,uint32(b)+8)
l=int32(*_i16(a,uint32(b)+4))
if l<k{goto l
}
n=l>>5
m:R=Fn35560(m,d,b,k,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+4)=V
W=int32(*_u8(a,uint32(e)+4))
switch W{case 0:q=9844351
goto c
case 1:goto n
case 2:goto o
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
d:ah=Fn34397(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
v=d
goto h
i: *_i32(a,uint32(l3))=7
goto d
j:L=2
*_u16(a,uint32(b)+4)=uint16(L)
goto b
k:O=1
*_u16(a,uint32(b)+4)=uint16(O)
*_i64(a,uint32(b)+12)=0
goto b
l:n=Q
goto m
e:Y=Fn31655(m,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(Y<<2)+uint32(_consts[218]))
f=Fn35512(m,c+12,aa,-1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
s=0
ac= *_i32(a,uint32(f)+8)
t=int32(*_i16(a,uint32(f)+4))
if t<s{goto p
}
u=t>>5
q:ad=Fn35560(m,d,f,s,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
c:r=q
goto e
n:q=e+19
goto c
o:X= *_i32(a,uint32(e)+28)
o= *_i32(a,uint32(X)+4)
if o!=0{goto r
}
p=9844351
s:r=p
goto e
r:p=o
goto s
p:u=ac
goto q
}
func Fn31783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,k,b,l,n,o,p,q,d,r,s,e,f,g,h int32
var t,u,v,w,x,y,z,A,B,C,D int32
var E,c float64
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+232)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,b+4,l0,l4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l4))
if 0<p{goto a
}
E= *(*float64)(unsafe.Add(a,_consts[219]))
c=base.F64_add(base.F64_mul(E,base.F64_add(base.F64_convert_i32_s(l3),float64(-0.5))),base.F64_convert_i32_s(l1))
if base.F64_lt(c,float64(-2.147483648e+09))|base.F64_gt(c,float64(2.147483647e+09))!=0{goto d
}
q= *_i32(a,uint32(b)+4)
d=Fn31771(m,q,base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c)),1,l4)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(l4))
if 0<s{goto a
}
e=d+2440587
*_i32(a,uint32(b))=e
if 0^base.B2i32(e<d)==0{goto e
}
f: *_i32(a,uint32(l4))=1
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d: *_i32(a,uint32(l4))=1
goto a
g:h= *_i32(a,uint32(b))
if 30<=l2{goto h
}
Fn31688(m,l0,20,h)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
e:f= *_i32(a,uint32(b))
g=f+l2
*_i32(a,uint32(b))=g
if base.B2i32(l2<0)^base.B2i32(g<f)==0{goto g
}
goto f
h:Fn31688(m,l0,20,h-1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn31687(m,l0,l4)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l4))
if 0<v{goto a
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+88)
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,l4)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y<l2{goto a
}
A= *_i32(a,uint32(l4))
if 0<A{goto a
}
B= *_i32(a,uint32(b))
Fn31688(m,l0,20,B)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
goto a
}
func Fn31795(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,k,l,e,n,o,p,b,q,g,h,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,i,J int32
var K,f,L,N,O,P,Q,d int32
var R int64
c=0
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
e=l-16
m.G0=e
n= *_i32(a,uint32(l2))
if 0<n{d=c
goto b
}
if l1==5{goto e
}
P=Fn31733(m,l0,l1,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=P
b:m.G0=e+16
return d
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l2))=7
d=c
goto b
e:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+12)
b=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
h= *_i32(a,uint32(l2))
if base.B2i32(b==g)&base.B2i32(h<=g)!=0{goto f
}
if h<=0{goto g
}
if b==0{d=c
goto b
}
f=c
c:L= *_i32(a,uint32(b))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O==0{d=f
goto b
}
a:return 0
g:r=int32(*_u8(a,uint32(b)+140))
s=r&239|16
*_u8(a,uint32(b)+140)=uint8(s)
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+148)
m.T0[u].(func(*base.Module,int32,int32,int32,int32))(m,b,5,0,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn31686(m,b,19,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn31686(m,b,2,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn31686(m,b,22,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+232)
m.T0[D].(func(*base.Module,int32,int32,int32))(m,e+4,l0,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l2))
if 0<F{f=c
goto c
}
R=Fn31770(m,l0,w,y,base.B2i32(A!=0),l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l2))
if 0<H{f=c
goto c
}
I= *_i32(a,uint32(e)+4)
i=base.I32_wrap_i64(R)
J=Fn31771(m,I,base.F64_convert_i32_s(i-2440562),1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=J-i+2440587
goto c
}
func Fn31808(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,w,x,b,y,z,A,B,j,k,l,c,f,n,C,o int32
var D,g,E,d,p,F,h,G,H,I,J,K,L,N,O,q int32
var P,r,e,s,t,u,i,Q int32
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+228)
A=m.T0[z].(func(*base.Module,int32)int32)(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+12)=l1
j=0
k=j-A
l=l1+k
*_i32(a,uint32(b+12))=l
if base.B2i32(k<j)^base.B2i32(l<l1)!=0{goto d
}
c= *_i32(a,uint32(b)+12)
f=1461
n=b+8
if 0<=c{goto e
}
o=1
D=base.I32_div_s(c+o,f)
g=D-o
f:if n!=0{goto g
}
h:E= *_i32(a,uint32(l2))
if 0<E{goto b
}
d= *_i32(a,uint32(b)+8)
p=base.I32_div_s(d,int32(365))
F=base.I32_div_s(d,int32(-1460))
h=p+g<<2+F
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+232)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+236)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=1
*_u8(a,uint32(l0)+119)=uint8(q)
*_i32(a,uint32(l0)+80)=h
*_u8(a,uint32(l0)+100)=uint8(q)
*_i32(a,uint32(l0)+4)=I
*_i32(a,uint32(l0)+8)=N
P=257
*_u16(a,uint32(l0)+101)=uint16(P)
r=365
if d==1460{goto i
}
e=d-p*r
j:s=30
t=base.I32_div_s(base.I32_extend16_s(e),s)
u=base.I32_extend16_s(t)
*_i32(a,uint32(l0)+12)=u
i=1
*_u8(a,uint32(l0)+123)=uint8(i)
*_i32(a,uint32(l0)+96)=u
Q=257
*_u16(a,uint32(l0)+105)=uint16(Q)
*_i32(a,uint32(l0)+28)=e+i
*_i32(a,uint32(l0)+24)=base.I32_extend16_s(e-t*s+i)
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(l2))=1
goto b
e:C=base.I32_div_s(c,f)
g=C
goto f
g: *_i32(a,uint32(n))=c-f*g
goto h
i:e=r
goto j
}
func Fn33288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,y,z,e,A,f,B,C,D,n,E,F,h,g,o,G int32
var b,i,j,H,d,I,J,K,L,N,O,P,Q,R,S,T int32
var U,V,c,W,X,k,Y,p,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao int32
var q,r,s,t,u,v,l,w int64
var ap float64
_,_,_,_,_=L,U,ag,ai,an
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
e=z-160
m.G0=e
A= *_i32(a,uint32(l4))
if A<=0{goto g
}
h:m.G0=e+160
return l2
f:base.Wasm_trap_unreachable()
for{}
g:f=Fn32395(m,e+96,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn32432(m,f,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
Fn32412(m,f,0,4,l4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn32432(m,f,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto j
}
c=Fn32779(m,l0+128,1,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c!=0{goto d
}
X= *_i32(a,uint32(l4))
if 0<X{goto d
}
*_i32(a,uint32(l4))=7
b:an=Fn32393(m,f)
a=m.M
ao=m.ExcPending
if ao==0{goto h
}
a:return 0
i:q=0
n= *_i32(a,uint32(l1)+12)
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(l1)+44)
h=E+F
g=n+h-1
if 0<=g{goto k
}
l=q
l:I=int32(*_u8(a,uint32(l1)+16))
if I&1!=0{goto m
}
w=l
n:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+60)
L=m.T0[K].(func(*base.Module,int32,int64,int32,int32,int32)int32)(m,l0,w,l2,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
k:o=2
r= *_i64(a,uint32(l1)+48)
G=int32(*_u8(a,uint32(l1)+56))
b=g-h
s=q
i=g<<(uint(o)%32)-h<<(uint(o)%32)
t=base.I64_extend_i32_u(g)+1
o:if G&1!=0{goto p
}
if 15<uint32(b){d=0
goto c
}
d=base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u(i))%64)))&15
c:u=base.I64_extend8_s(base.I64_extend_i32_u(d))+s*10
v=t-1
if 0<v{b=b-1
s=u
i=i-4
t=v
goto o
}
l=u
goto l
p:j=0
if b<j{d=j
goto c
}
if n<=b{d=j
goto c
}
H=int32(*_u8(a,uint32(b+base.I32_wrap_i64(r))))
d=H
goto c
m:w=0-l
goto n
j:ap=Fn32416(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+36)
U=m.T0[T].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,l0,ap,l2,l3,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
d:if c==0{goto b
}
k=Fn32037(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=Fn34278(m,64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if p==0{goto q
}
ab=Fn32395(m,p,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn32058(m,k,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(ae)+20)
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,k,l2,l3,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e:ai=Fn32044(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(c))
al= *_i32(a,uint32(ak)+4)
m.T0[al].(func(*base.Module,int32))(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
q:aa= *_i32(a,uint32(l4))
if 0<aa{goto e
}
*_i32(a,uint32(l4))=7
goto e
}
func Fn33315(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,f,k,l,n,e,g,o,p,b,q,r,s,h,i,t int32
var u,c,v,w,d,x,y,z,A,B,C,D,E,F,G,H int32
j= *_i32(a,uint32(l2))
if 0<j{goto b
}
if l1==0{goto e
}
f=Fn15043(m,l1,25887760,25887840,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{goto e
}
l= *_i32(a,uint32(f)+84)
n= *(*int32)(unsafe.Add(a,_consts[220]))
if l!=n{goto e
}
e= *_i32(a,uint32(l0)+76)
if e==0{goto f
}
s= *_i32(a,uint32(e)+4)
if s<2{d=e
goto c
}
*_i32(a,uint32(l2))=27
d:F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32))(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g:return
b:if l1==0{goto g
}
goto d
h:C= *_i32(a,uint32(c))
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
c:Fn35879(m,d,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=0
*_u8(a,uint32(l0)+84)=uint8(y)
return
e:h= *_i32(a,uint32(l0)+72)
if h!=0{d=h
goto c
}
i=Fn34278(m,24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i==0{goto j
}
c=Fn35873(m,i,20621,0,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l2))
if 0<w{goto h
}
*_i32(a,uint32(l0)+72)=c
d=c
goto c
a:return
f:g=Fn34278(m,24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g==0{goto k
}
b=Fn35873(m,g,20621,0,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l2))
if 0<r{goto i
}
*_i32(a,uint32(l0)+76)=b
d=b
goto c
k:p= *_i32(a,uint32(l2))
if 0<p{goto d
}
*_i32(a,uint32(l2))=7
goto d
j:u= *_i32(a,uint32(l2))
if 0<u{goto b
}
*_i32(a,uint32(l2))=7
goto b
}
func Fn33705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,q,c,r,s,t,d,u,v,k,l,w,x,y,n,o int32
var h,f,z,i,A,B,j,C,D,b,E,F,G,p,H,I int32
var J,g int32
var K,L,N int64
_,_=A,I
e=0
q=m.G0
c=q+ -64
m.G0=c
r= *_i32(a,uint32(l3))
if e<r{g=e
goto b
}
s= *_i32(a,uint32(l1))
if s==0{goto d
}
j=e
e:C=Fn33584(m,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=Fn34278(m,32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto f
}
F=0
*_u8(a,uint32(b)+28)=uint8(F)
K= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=K
L= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=L
N= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=N
G= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=G
if j!=0{goto g
}
p=0
h: *_u8(a,uint32(b)+29)=uint8(p)
Fn35252(m,l0,C,b,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=b
b:m.G0=c- -64
return g
f: *_i32(a,uint32(l3))=7
g=0
goto b
i: *_i32(a,uint32(l3))=7
I=Fn35521(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=0
goto b
d:t=2
*_u16(a,uint32(c)+4)=uint16(t)
*_i32(a,uint32(c))=26254004
d=Fn33717(m,l2,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(d)+8)
k=int32(*_i16(a,uint32(c)+4))
if k<0{goto j
}
l=k>>5
k:if l<=0{i=e
goto c
}
w=Fn35554(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d)+8)
n=int32(*_i16(a,uint32(c)+4))
if n<0{goto l
}
o=n>>5
m:h=o<<1+2
f=Fn34278(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f==0{goto i
}
if h==0{i=f
goto c
}
base.MemoryCopy(m,f,w,h)
i=f
c:A=Fn35521(m,d)
a=m.M
B=m.ExcPending
if B==0{j=i
goto e
}
a:return 0
j:l=v
goto k
l:o=y
goto m
g: *_i32(a,uint32(b))=j
p=1
goto h
}
func Fn33818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,t,b,l,u,v,w,x,g,y,z,h,A,B,C int32
var D,E,F,G,H,i,n,I,e,c,J,d,K,j,L,f int32
var N,o,p,O,q,P,Q,k int32
_,_,_=D,G,P
r=m.G0
s=m.G4
if r-s<65536{goto h
}
t=m.G0
b=t-80
m.G0=b
l= -1
u= *_i32(a,uint32(l3))
if 0<u{k=l
goto c
}
if l1==0{goto i
}
if 0<=l2{goto j
}
k: *_i32(a,uint32(l3))=1
k=l
c:m.G0=b+80
return k
h:base.Wasm_trap_unreachable()
for{}
d:if l0==0{goto e
}
g=Fn15043(m,l0,25837900,25884568,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{goto l
}
h=Fn15043(m,l0,25837900,25880552,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h==0{goto e
}
B= *_i32(a,uint32(h))
C= *_i32(a,uint32(B)+116)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,h,b+16,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m: *_i32(a,uint32(b)+12)=l1
i=b+16
n=b+12
I= *_i32(a,uint32(i)+8)
e=int32(*_i16(a,uint32(i)+4))
if e<0{goto n
}
c=e>>5
o:J= *_i32(a,uint32(l3))
if J<=0{goto p
}
o=c
q:p=o
r:O= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=O
q=p
s:P=Fn35521(m,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=q
goto c
j:w=2
*_u16(a,uint32(b)+20)=uint16(w)
*_i32(a,uint32(b)+16)=26254004
Fn35555(m,b+16,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
i:if l2!=0{goto k
}
v=2
*_u16(a,uint32(b)+20)=uint16(v)
*_i32(a,uint32(b)+16)=26254004
goto d
a:return 0
t:F= *_i32(a,uint32(z)+120)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,g,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto m
e: *_i32(a,uint32(l3))=1
q= -1
goto s
l:z= *_i32(a,uint32(g))
goto t
n:c=I
goto o
p:if l2<0{goto f
}
if e&1!=0{goto f
}
d= *_i32(a,uint32(n))
if l2==0{goto g
}
if d!=0{goto g
}
f: *_i32(a,uint32(l3))=1
p=c
goto r
g:if c<=0{f=d
goto b
}
if l2<c{f=d
goto b
}
K= *_i32(a,uint32(i)+16)
if e&2!=0{goto u
}
j=K
v:if j==d{f=d
goto b
}
Fn35776(m,d,j,c)
a=m.M
L= *_i32(a,uint32(n))
f=L
b:N=Fn35780(m,f,l2,c,l3)
a=m.M
o=N
goto q
u:j=b+22
goto v
}
func Fn34056(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,b,t,c,u,v,w,f,x,y,z,A,g,B int32
var C,d,D,h,E,i,j,F,G,H,I,k,J,K,l,L int32
var N,O,e,P,n,Q,o,p,R,S,T,U,V,W int32
_,_,_,_,_,_=z,F,H,R,T,V
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s-80
m.G0=b
t=2
*_u16(a,uint32(b)+16)=uint16(t)
*_i32(a,uint32(b)+12)=26254004
c=int32(*_i16(a,uint32(l1)+4))
if c&1!=0{goto d
}
w= *_i32(a,uint32(l1)+8)
if c<0{goto e
}
f=c>>5
f:if f==0{goto b
}
x=c&30
*_u16(a,uint32(l1)+4)=uint16(x)
b:y=38
*_u16(a,uint32(b)+78)=uint16(y)
z=Fn35502(m,l1,b+78,0,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(g))
C= *_i32(a,uint32(B)+52)
d=m.T0[C].(func(*base.Module,int32)int32)(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=0
E= *_i32(a,uint32(d)+8)
i=int32(*_i16(a,uint32(d)+4))
if i<h{goto g
}
j=i>>5
h:F=Fn35560(m,l1,d,h,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35502(m,l1,25890920,0,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+8)=25890920
k= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(k))
K= *_i32(a,uint32(J)+20)
l=m.T0[K].(func(*base.Module,int32)int32)(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l))
O= *_i32(a,uint32(N)+12)
e=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,l,b+12,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=0
Q= *_i32(a,uint32(e)+8)
o=int32(*_i16(a,uint32(e)+4))
if o<n{goto i
}
p=o>>5
j:R=Fn35560(m,l1,e,n,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35502(m,l1,25890926,0,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+4)=25890926
V=Fn35521(m,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m.G0=b+80
return l1
c:base.Wasm_trap_unreachable()
for{}
d:u=int32(*_u8(a,uint32(l1)+4))
if u&1!=0{goto k
}
l:goto b
k:v=2
*_u16(a,uint32(l1)+4)=uint16(v)
goto l
e:f=w
goto f
a:return 0
g:j=E
goto h
i:p=Q
goto j
}
func Fn34584(m*base.Module,l0 int32,l1 int32)int32{t:=m.M
var g,h,i,e,j,a,n,b,f,k,l,c,o,d,p,q int32
var r,s int32
g=l0
h=l1
e:i=g
e=256
f:j=int32(*(*uint8)(unsafe.Add(t,uint32(i))))
a=base.I32_extend8_s(j)
switch j-32{case 0,13:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12:goto g
default:}
if j==95{goto a
}
g:if 4<uint32((a-9)&255){goto h
}
a:i=i+1
e=e+256
goto f
i:return s
h:if a!=0{goto j
}
b=e
k:f=256
k=h
l:l=int32(*(*uint8)(unsafe.Add(t,uint32(k))))
c=base.I32_extend8_s(l)
switch l-32{case 0,13:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12:goto m
default:}
if l==95{goto b
}
m:if 4<uint32((c-9)&255){goto n
}
b:f=f+256
k=k+1
goto l
j:if uint32((a-65)&255)<26{goto o
}
n=a
p:b=n&255+e
goto k
o:n=a|32
goto p
n:if c!=0{goto q
}
d=f
r:if(d|b)&255==0{goto s
}
if d!=b{goto t
}
c:r=8
g=g+b>>(uint(r)%32)
h=h+d>>(uint(r)%32)
goto e
q:if uint32((c-65)&255)<26{goto u
}
o=c
v:d=o&255+f
goto r
u:o=c|32
goto v
d:goto i
s:s=0
goto d
t:p=255
q=b&p-d&p
if q!=0{s=q
goto d
}
goto c
goto c
}
func Fn34650(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,i,j,k,l,n,o,g,p,q,e,r,s,t,u,v int32
var w,c,x,y,z,h,b,A,f,B,C,D,E,F,G,H int32
var I int32
d=0
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
m.G0=k-32
if l1!=0{goto d
}
l= *_i32(a,uint32(l2))
if 0<l{goto d
}
*_i32(a,uint32(l2))=7
d:Fn35368(m,28250248)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+4)
if o!=0{goto b
}
g=Fn34278(m,24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g==0{goto g
}
e=Fn35729(m,g,20621,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l2))
if s<=0{goto h
}
t= *_i32(a,uint32(e))
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32))(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w= *(*int32)(unsafe.Add(a,_consts[221]))
Fn37808(m,w)
a=m.M
c=Fn34278(m,8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c!=0{goto i
}
z= *_i32(a,uint32(l2))
if 0<z{b=l1
goto c
}
h=l1
j: *_i32(a,uint32(l2))=7
b=h
c:Fn35368(m,28250312)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(f)+16)
if B!=0{goto k
}
Fn35878(m,f,c,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l:E= *(*int32)(unsafe.Add(a,_consts[222]))
Fn37808(m,E)
a=m.M
if b!=0{goto m
}
e:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:q= *_i32(a,uint32(l2))
if 0<q{goto b
}
*_i32(a,uint32(l2))=7
goto b
h: *_i32(a,uint32(l0)+4)=e
goto b
i: *_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=25985388
if l1!=0{b=d
goto c
}
y= *_i32(a,uint32(l2))
if y<=0{h=d
goto j
}
b=d
goto c
k:Fn35879(m,f,c,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto l
m:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
goto e
}
func Fn34697(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,p,q,c,r,s,t int32
var d,u,e,v,w,x,y,z,A,B,C,D int32
var E int64
_,_=x,z
f=m.G0
b=f-80
m.G0=b
g= *_i32(a,uint32(l2))
if 0<g{goto a
}
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1))
if h==45472{goto c
}
d: *_i32(a,uint32(l2))=3
a:m.G0=b+80
return
e:j=0
*_u8(a,uint32(l0)+100)=uint8(j)
k= *_i32(a,uint32(l1)+20)
if k!=0{goto f
}
g:n= *_i32(a,uint32(l1)+28)
if n!=0{goto h
}
i:p= *_i32(a,uint32(l1)+32)
q= *_i32(a,uint32(l1)+36)
c=Fn35189(m,0,-1,l1+p,q,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0)+24)=c
s= *_i32(a,uint32(l2))
if 0<s{goto a
}
t=int32(*_i8(a,uint32(c)+23))
if t&-3!=0{goto j
}
d= *_i32(a,uint32(l0))
u= *_i32(a,uint32(d)+40)
e=l1+u
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(b)+8)=e
v= *_i32(a,uint32(d)+44)
*_i32(a,uint32(b)+12)=v
E= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=E
Fn35523(m,b+16,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=Fn35529(m,l0+36,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z=Fn35521(m,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(B)+48)
D= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+28)=1
*_i32(a,uint32(l0)+20)=int32(uint32(D)>>2)
*_i32(a,uint32(l0)+16)=l1+C
goto a
c:i=int32(*_u8(a,uint32(l1)+4))
if i==6{goto e
}
goto d
f:l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+4)=l1+l
goto g
h:o= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+8)=l1+o
goto i
b:return
j: *_i32(a,uint32(l2))=3
goto a
}
func Fn35017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,u,c,v,w,f,b,x,g,h,y,z,i,A,j,B int32
var k,C,l,D,n,E,o,F,p,G,q,H,r,I,s,J int32
var t,K,d int32
e=0
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l3))
if e<v{d=e
goto b
}
w= *_i32(a,uint32(l2))
if w==0{goto d
}
f=l1+520
b= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,f,b,int32(104))
x=1
*_u8(a,uint32(l1)+34)=uint8(x)
*_i32(a,uint32(l1)+8)=f
g= *_i32(a,uint32(b)+40)
if g!=0{goto e
}
f:j= *_i32(a,uint32(b))
if j!=0{goto g
}
h:k= *_i32(a,uint32(b)+4)
if k!=0{goto i
}
j:l= *_i32(a,uint32(b)+8)
if l!=0{goto k
}
l:n= *_i32(a,uint32(b)+12)
if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+16)
if o!=0{goto o
}
p:p= *_i32(a,uint32(b)+20)
if p!=0{goto q
}
r:q= *_i32(a,uint32(b)+24)
if q!=0{goto s
}
t:r= *_i32(a,uint32(b)+28)
if r!=0{goto u
}
v:s= *_i32(a,uint32(b)+32)
if s!=0{goto w
}
x:t= *_i32(a,uint32(b)+36)
if t!=0{goto y
}
c:d=l1
b:m.G0=c+16
return d
d: *_i32(a,uint32(l2))=624
d=e
goto b
e:h=260
*_i32(a,uint32(c)+12)=h
y=Fn35001(m,g,l1+h,c+12,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+560)=y
i=0
A= *_i32(a,uint32(l3))
if i<A{d=i
goto b
}
goto f
a:return 0
g:Fn35032(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto h
i:Fn35032(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto j
k:Fn35032(m,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto l
m:Fn35032(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto n
o:Fn35032(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto p
q:Fn35032(m,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto r
s:Fn35032(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto t
u:Fn35032(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto v
w:Fn35032(m,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto x
y:Fn35032(m,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
goto c
}
func Fn35174(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,c,b,h,p,i,q,r,s,t,u,d,e,v,w,x int32
var y,g,z,A,B,f,C,D,j,k,l,n,E,F,G int32
o=m.G0
c=o-16
m.G0=c
b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b)+24)
p=int32(*_u8(a,uint32(b)+66))
if p==0{goto a
}
i=b+66
q= *_i32(a,uint32(h)+224)
if q!=0{goto e
}
s=int32(*_u16(a,uint32(b)+112))
if 256<=uint32(s){goto a
}
d=i
e=1
b:v=0
*_u8(a,uint32(b)+67)=uint8(v)
w=int32(*_u8(a,uint32(h)+200))
if w==12{goto f
}
l=e
n=d
g:E= *_i32(a,uint32(l2))
if E<=0{goto h
}
c:m.G0=c+16
return
a:t= *_i32(a,uint32(b)+20)
u=int32(*_i8(a,uint32(b)+61))
d=t
e=u
goto b
e:r=int32(*_u8(a,uint32(b)+67))
if r==0{goto a
}
d=i
e=1
goto b
i: *_i32(a,uint32(l2))=1
goto c
f:switch e-1{case 0:goto j
case 1:goto k
default:goto i
}
d:k=c+12
l=j-k
n=k
goto g
k:A= *_i32(a,uint32(b)+52)
if uint32(A)<=1{goto l
}
f=c+12
m:C=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(f))=uint8(C)
D=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(f)+1)=uint8(D)
j=f+2
goto d
j:x= *_i32(a,uint32(b)+52)
if x==2{goto n
}
g=c+12
o:z=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(g))=uint8(z)
j=g+1
goto d
n: *_i32(a,uint32(b)+52)=1
y=15
*_u8(a,uint32(c)+12)=uint8(y)
g=c+13
goto o
l: *_i32(a,uint32(b)+52)=2
B=14
*_u8(a,uint32(c)+12)=uint8(B)
f=c+13
goto m
h:F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(l0)+20)
Fn35042(m,F,n,l,l0+16,G,l0+24,l1,l2)
a=m.M
goto c
}
func Fn35222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var i,o,p,q,b,c,r,j,s,k,l,t,u,v,d,w int32
var x,y,z,e,A,B,C,D,g,E,h,n,F,f,G,H int32
var I,J,K,L,N,O,P int32
var Q int64
i=0
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
b=q-224
m.G0=b
c=Fn35215(m,b,l1,l0,l3,l2,0,l9)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=Fn35216(m,c,l9)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j==0{f=i
goto b
}
k=j
l=i
g:t=Fn35349(m,b+196,k,l9)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto h
}
h=l
i:n=Fn35216(m,c,l9)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n!=0{k=n
l=h
goto g
}
f=h
b:G=int32(*_u8(a,uint32(c)+144))
if G!=0{goto j
}
k:J=int32(*_u8(a,uint32(c)+88))
if J!=0{goto l
}
m:N=int32(*_u8(a,uint32(c)+32))
if N!=0{goto n
}
d:m.G0=b+224
return f
f:base.Wasm_trap_unreachable()
for{}
a:return 0
h:v= *_i32(a,uint32(l9))
if 0<v{goto e
}
d= *_i32(a,uint32(b)+200)
w=int32(*_u8(a,uint32(d)+2))
if w!=218{goto c
}
x=int32(*_u8(a,uint32(d)+3))
if x!=39{goto c
}
if l6!=0{goto o
}
p:e=Fn35229(m,l9)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l9))
if!(0<B){*_i32(a,uint32(e)+4)=d
C= *_i32(a,uint32(b)+212)
*_i32(a,uint32(e)+16)=C
Q= *_i64(a,uint32(b)+216)
*_i64(a,uint32(e)+20)=Q
f=e
goto b
}
e:Fn35230(m,b+196)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=0
E= *_i32(a,uint32(l9))
if g<E{f=g
goto b
}
*_i32(a,uint32(l8))=3
h=g
goto i
c: *_i32(a,uint32(l8))=3
goto e
o:y=m.T0[l6].(func(*base.Module,int32,int32,int32,int32)int32)(m,l7,l4,l5,d+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto c
}
goto p
j:H= *_i32(a,uint32(c)+136)
Fn34280(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto k
l:K= *_i32(a,uint32(c)+80)
Fn34280(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:O= *_i32(a,uint32(c)+24)
Fn34280(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
goto d
}
func Fn35498(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var f,g,w,x,k,e,c,l,y,n,o,z,p,i,A,q int32
var r,s,j,h,t,B,u,a,b,C,D,v int32
f=int32(*(*int8)(unsafe.Add(d,uint32(l1))))
g=f&255
if 0<=f{goto c
}
e=1
c=65533
if l2==e{a=e
b=c
goto a
}
if 4294967264<=uint32(f){goto d
}
if uint32(f)<4294967234{a=e
b=c
goto a
}
h=e
t=g&31
e:B=int32(*(*uint8)(unsafe.Add(d,uint32(l1+h))))
u=(B^ -128)&255
if 63<uint32(u){a=h
b=c
goto a
}
a=h+1
b=t<<6|u
a:C=Fn35425(m,l0,b)
d=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto f
}
v=0-a
g:return v
c:w=Fn35425(m,l0,g)
d=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{goto h
}
k= -1
i:return k
b:return 0
h:k=1
goto i
d:if uint32(f)<=4294967279{goto j
}
if 4294967284<uint32(f){a=e
b=c
goto a
}
o=int32(*(*uint8)(unsafe.Add(d,uint32(l1)+1)))
z=int32(*(*int8)(unsafe.Add(d,uint32(int32(uint32(o)>>4))+uint32(_consts[224]))))
p=g-240
if int32(uint32(z)>>(uint(p)%32))&1==0{a=e
b=c
goto a
}
i=2
if l2==i{a=i
b=c
goto a
}
A=int32(*(*uint8)(unsafe.Add(d,uint32(l1)+2)))
q=A^ -128
if 63<uint32(q&255){a=i
b=c
goto a
}
r=q
s=o&63|p<<6
j=3
k:if j==l2{goto l
}
h=j
t=r&255|s<<6
goto e
j:l=g&15
y=int32(*(*uint8)(unsafe.Add(d,uint32(l)+uint32(_consts[223]))))
n=int32(*(*uint8)(unsafe.Add(d,uint32(l1)+1)))
if int32(uint32(y)>>(uint(int32(uint32(n)>>5))%32))&1==0{a=e
b=c
goto a
}
r=n&63
s=l
j=2
goto k
l:a=l2
b=c
goto a
f:v=a
goto g
}
func Fn35746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,u,f,v,l,i,n,w,g,o,x,j,y,z,d,k int32
var c,A,B,p,C,b,q,r,s,t,h int32
e=0
u=m.G0
f=u-608
m.G0=f
v= *_i32(a,uint32(l6))
if e<v{h=e
goto e
}
if l2<0{goto f
}
l=0
if base.B2i32(l1==l)&base.B2i32(l2!=l)!=0{goto f
}
if l3==0{goto f
}
if-2<l4{goto i
}
f: *_i32(a,uint32(l6))=1
h=e
e:m.G0=f+608
return h
i:if l4== -1{goto j
}
g=l4
k:if l1==0{goto g
}
if base.B2i32(uint32(l3)<uint32(l1+l2<<1))&base.B2i32(uint32(l1)<=uint32(l3))==0{goto l
}
m:if uint32(l2)<301{d=f
goto h
}
o=Fn34278(m,l2<<1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if o!=0{d=o
goto h
}
*_i32(a,uint32(l6))=7
h=e
goto e
j:i=0
n:n=i+2
w=int32(*_u16(a,uint32(l3+i)))
if w!=0{i=n
goto n
}
g=(n-2)>>1
goto k
c:if l6==0{goto d
}
if b<0{goto d
}
q= *_i32(a,uint32(l6))
if 0<q{goto d
}
if b<l2{goto o
}
if l2==b{goto p
}
s=15
q:t=s
r: *_i32(a,uint32(l6))=t
d:h=b
goto e
h:k=0
c=m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,k,k,d,l2,l3,g,k,l6)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if l1==d{b=c
goto c
}
if l2<c{goto a
}
if c<=0{goto a
}
B= *_i32(a,uint32(l6))
if 0<B{goto a
}
if c<=0{goto a
}
p=c<<1
if p==0{goto a
}
base.MemoryCopy(m,l1,d,p)
a:if d==f{b=c
goto c
}
Fn34280(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
b=c
goto c
g:j=0
y=m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,j,j,l1,l2,l3,g,j,l6)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=y
goto c
l:if uint32(l1)<uint32(l3){goto g
}
if uint32(l3+g<<1)<=uint32(l1){goto g
}
goto m
b:return 0
o:r=0
*_u16(a,uint32(l1+b<<1))=uint16(r)
if q== -124{t=r
goto r
}
goto d
p:s= -124
goto q
}
func Fn35752(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,F,G,H,I,J,r,K,L,b,N,O,P,Q,s,h int32
var i,t,R,u,j,v,w,S,x,T,y,U,V,z,A,k int32
var B,l,c,W,d,C,X,n,e,o,D,f,Y,E,Z,aa int32
var g,p,ab int32
_,_=N,Z
q=0
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
m.G0=H-32
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+28)
r=m.T0[J].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if r==0{g=q
goto b
}
L= *_i32(a,uint32(l2))
if 0<L{g=q
goto b
}
b=l0+4
N=Fn35527(m,b,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l2))
if 0<P{goto f
}
Q= *_i32(a,uint32(l0)+12)
s=int32(*_i16(a,uint32(l0)+8))
if s<0{goto g
}
h=s>>5
h:i= *_i32(a,uint32(l0)+104)
if i<=h{goto i
}
j:if l1!=0{goto k
}
l:k=0
B=2147483647
l= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l0)+104)
W=m.G0
d=W-16
m.G0=d
if c<k{goto c
}
if c!=0{goto m
}
C=1
n:if C==0{goto c
}
X= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<0{goto o
}
e=n>>5
p:if k<e{goto q
}
o=e
r:D=e-o
if B<D{goto s
}
f=D
t:if f<=c{goto u
}
v: *_i32(a,uint32(d)+12)=0
Z=Fn35781(m,l,c,f,d+12)
a=m.M
c:m.G0=d+16
aa= *_i32(a,uint32(l0)+100)
g=aa
b:p=g
d:ab=m.G0
m.G0=ab+32
return p
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:p=0
goto d
g:h=Q
goto h
i:t=h+1
R=base.I32_div_s(i,int32(2))
u=R+i
if u<t{goto w
}
j=u
x:v= *_i32(a,uint32(l0)+100)
w=l0+68
if v!=w{goto y
}
z:x=Fn34278(m,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+100)=x
if x==0{goto A
}
*_i32(a,uint32(l0)+104)=j
y=0
U= *_i32(a,uint32(l2))
if y<U{g=y
goto b
}
goto j
w:j=t
goto x
y:Fn34280(m,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto z
A: *_i32(a,uint32(l0)+104)=32
*_i32(a,uint32(l0)+100)=w
*_i32(a,uint32(l2))=7
p=0
goto d
k:V= *_i32(a,uint32(l0)+12)
z=int32(*_i16(a,uint32(l0)+8))
if z<0{goto B
}
A=z>>5
C: *_i32(a,uint32(l1))=A
goto l
B:A=V
goto C
m:C=l
goto n
o:e=X
goto p
q:o=k
goto r
s:f=B
goto t
u:Y= *_i32(a,uint32(b)+16)
if n&2!=0{goto D
}
E=Y
E:Fn35272(m,o<<1+E,l,f)
a=m.M
goto v
D:E=l0+10
goto E
}
func Fn36008(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,l,n,o,f,p,g,q,r,s,t,u,v,w,x int32
var y,z,A,h,B,C,i,D,E,d,F,e,j,G,H,c int32
_,_,_=n,p,r
k=m.G0
b=k-80
m.G0=b
base.MemoryCopy(m,b+4,l0+176,int32(76))
l= *_i32(a,uint32(l0)+164)
if l!=0{goto d
}
n=28252964
o= *(*int32)(unsafe.Add(a,_consts[225]))
f=1
*(*int32)(unsafe.Add(a,_consts[225]))=o+f
p=27933624
g= *(*int32)(unsafe.Add(a,_consts[226]))
*(*int32)(unsafe.Add(a,_consts[226]))=g+f
if g==0{goto e
}
f:if l1==0{goto a
}
t= *_i32(a,uint32(b)+4)
if t!=0{goto a
}
u= *_i32(a,uint32(b)+8)
if u!=0{goto a
}
v= *_i32(a,uint32(b)+16)
if v!=0{goto a
}
w= *_i32(a,uint32(b)+20)
if w!=0{goto a
}
x= *_i32(a,uint32(b)+52)
if x!=0{goto a
}
y= *_i32(a,uint32(b)+60)
if y!=0{goto a
}
z= *_i32(a,uint32(b)+68)
if z!=0{goto a
}
c= -12
b:m.G0=b+80
return c
d:c=0
goto b
e:q= *(*int32)(unsafe.Add(a,_consts[227]))
r=m.T0[q].(func(*base.Module)int32)(m)
a=m.M
s=m.ExcPending
if s==0{goto f
}
c:return 0
a:A= *(*int32)(unsafe.Add(a,_consts[228]))
h=m.T0[A].(func(*base.Module,int32)int32)(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
*_i32(a,uint32(l0)+164)=h
if h==0{goto g
}
E= *(*int32)(unsafe.Add(a,_consts[229]))
d=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+4,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if 0<=d{c=d
goto b
}
e=d
h:j= *_i32(a,uint32(l0)+164)
if j==0{c=e
goto b
}
G= *(*int32)(unsafe.Add(a,_consts[230]))
m.T0[G].(func(*base.Module,int32))(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l0)+164)=0
c=e
goto b
g:C= *(*int32)(unsafe.Add(a,_consts[231]))
if C==0{goto i
}
i= -1
Fn36001(m,i,9794270,0)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
e=i
goto h
i:c= -1
goto b
}
func Fn36138(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,q,d,c,f,i,j,k,l,r,e,s,n,t,u,h int32
var o,v,g,p,w,x int32
b=l2-l1
if 0<b{goto c
}
d:return 0
c:q= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+12)
c=q-d
f=c+b
i= *_i32(a,uint32(l0)+48)
j=0
if base.B2i32(f<24)&base.B2i32(i<=j)==j{goto e
}
o=d+c
if b!=0{goto f
}
g:v=0
*_u8(a,uint32(b+o))=uint8(v)
b:x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=x+c+b
goto d
a:p=g+c
if b!=0{goto h
}
i:w=0
*_u8(a,uint32(b+p))=uint8(w)
*_i32(a,uint32(l0)+48)=k
*_i32(a,uint32(l0)+12)=g
goto b
e:k=f+16
if k<=i{goto j
}
if l0+24==d{goto k
}
n=f+17
if d!=0{goto l
}
u=Fn38022(m,n)
a=m.M
h=u
m:if h!=0{g=h
goto a
}
return-5
j:l=d+c
if b!=0{goto n
}
o:r=0
*_u8(a,uint32(b+l))=uint8(r)
goto b
n:base.MemoryCopy(m,l,l1,b)
goto o
k:e=Fn38022(m,f+17)
a=m.M
if e==0{goto p
}
if c<=0{g=e
goto a
}
if c!=0{goto q
}
r:s=0
*_u8(a,uint32(e+c))=uint8(s)
g=e
goto a
p:return-5
q:base.MemoryCopy(m,e,d,c)
goto r
l:t=Fn38025(m,d,n)
a=m.M
h=t
goto m
f:base.MemoryCopy(m,o,l1,b)
goto g
h:base.MemoryCopy(m,p,l1,b)
goto i
}
func Fn36179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,f,d,l,e,n,o,p,q,h,i,g,r,s,t int32
var u,v,j,w,c int32
_=u
k=m.G0
b=k-32
m.G0=b
f= -228
if uint32(l3)<=uint32(l2){c=f
goto a
}
d=l2
e:l= *_i32(a,uint32(l0)+20)
e=m.T0[l].(func(*base.Module,int32,int32)int32)(m,d,l3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if uint32(e&-33-65)<26{goto d
}
if base.B2i32(e!=95)&base.B2i32(9<uint32(e-48))!=0{c=f
goto a
}
if l2!=d{goto d
}
if uint32(e)<58{c=f
goto a
}
d:o= *_i32(a,uint32(l0))
p=m.T0[o].(func(*base.Module,int32)int32)(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
h=p+d
if uint32(h)<uint32(l3){d=h
goto e
}
i=0
*_i32(a,uint32(b)+12)=i
g= *(*int32)(unsafe.Add(a,_consts[232]))
if g==i{goto f
}
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l0
r=Fn36271(m,g,b+16,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if l0==27952672{goto c
}
if r!=0{goto c
}
t=int32(*_u8(a,uint32(l0)+76))
if t&1==0{goto c
}
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=27952672
u=Fn36271(m,g,b+16,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c:j= *_i32(a,uint32(b)+12)
if j==0{goto g
}
w= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l4))=w
c=0
a:m.G0=b+32
return c
b:return 0
f:c= -229
goto a
g:c= -229
goto a
}
func Fn37297(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,ae,af,ag,c,ah,z,A,f,h,B,C,q,ai,D,E int32
var aj,F,ak,i,u,G,H,I,j,v,J,w,x,al,K,L int32
var N,O,P,am,an,ao,ap,aq,ar,as,d,at,Q,R,g,k int32
var S,T,r,au,U,V,av,W,aw,l,y,X,Y,Z,n,s int32
var ax,ay,az,aA,aB,aC,aD,aE,o,aF,aa,e,p,aG,aH,aI int32
var aJ,aK,aL,t,ab,ac,b,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY int32
ad=m.G0
ae=m.G4
if ad-ae<65536{goto k
}
af=m.G0
m.G0=af-32
if uint32(l1-3)<=4294967293{goto l
}
if 2<=uint32(l1){goto m
}
n:d=Fn16150(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Q=0
if d==Q{goto o
}
R=int32(*_u8(a,uint32(d)))
if R==0{goto p
}
g=d
k=R
S=Q
q:T=g+1
if 0<=base.I32_extend8_s(k){l=T
goto f
}
r= -1
au=int32(*_i8(a,uint32(T)))
if-65<au{n=r
goto d
}
U=g+2
V=224
if k&V!=V{l=U
goto f
}
av=int32(*_i8(a,uint32(U)))
if-65<av{n=r
goto d
}
W=240
if k&W==W{goto r
}
l=g+3
f:y=S+1
X=int32(*_u8(a,uint32(l)))
if X!=0{g=l
k=X
S=y
goto q
}
Y=0
if Y<y{goto s
}
Z=Y
t:n=Z
d:s=n
i:if s<=0{goto u
}
o=Fn15458(m,d,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if o==0{goto v
}
aa=int32(*_u8(a,uint32(o)))
if aa==0{goto w
}
e=o
p=aa
x:if 0<=base.I32_extend8_s(p){t=1
goto g
}
if p&224==192{goto y
}
if p&240==224{goto z
}
if p&248!=240{goto A
}
aJ=int32(*_i8(a,uint32(e)+1))
if-65<aJ{goto B
}
aK=int32(*_i8(a,uint32(e)+2))
if-65<aK{goto C
}
aL=int32(*_i8(a,uint32(e)+3))
if-65<aL{goto D
}
t=4
g:ab=t+e
ac=int32(*_u8(a,uint32(ab)))
if ac!=0{e=ab
p=ac
goto x
}
b=1
b:if b==0{goto E
}
aT=Fn16176(m,o)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn16145(m,l0,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if d==0{goto c
}
aW= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[aW].(func(*base.Module,int32))(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c:aY=m.G0
m.G0=aY+32
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn16139(m,l0,12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
m:c=Fn16150(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
z=0
if c==z{goto F
}
A=int32(*_u8(a,uint32(c)))
if A==0{goto G
}
f=c
h=A
B=z
H:C=f+1
if 0<=base.I32_extend8_s(h){i=C
goto h
}
q= -1
ai=int32(*_i8(a,uint32(C)))
if-65<ai{j=q
goto e
}
D=f+2
E=224
if h&E!=E{i=D
goto h
}
aj=int32(*_i8(a,uint32(D)))
if-65<aj{j=q
goto e
}
F=240
if h&F==F{goto I
}
i=f+3
h:u=B+1
G=int32(*_u8(a,uint32(i)))
if G!=0{f=i
h=G
B=u
goto H
}
H=0
if H<u{goto J
}
I=H
K:j=I
e:v=j
j:if v==5{goto L
}
M:am=Fn16175(m,9844351)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn16145(m,l0,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[ap].(func(*base.Module,int32))(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
N:ar= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[ar].(func(*base.Module,int32))(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto n
F:v= -1
goto j
G:v=0
goto j
I:if h&248!=240{j=q
goto e
}
ak=int32(*_i8(a,uint32(f)+3))
if-65<ak{j=q
goto e
}
i=f+4
goto h
J:I=u
goto K
L:J=9370927
if J!=c{goto O
}
P:O=0
Q:P=O
R:if P==0{goto N
}
goto M
O:if c==0{goto S
}
w=J
x=c
T:al=int32(*_u8(a,uint32(w)))
K=int32(*_u8(a,uint32(x)))
L=al-K
if L!=0{O=L
goto Q
}
N=1
if K!=0{w=w+N
x=x+N
goto T
}
goto P
S:P=1
goto R
o:s= -1
goto i
p:s=0
goto i
r:if k&248!=240{n=r
goto d
}
aw=int32(*_i8(a,uint32(g)+3))
if-65<aw{n=r
goto d
}
l=g+4
goto f
s:Z=y
goto t
u:if s<0{goto U
}
V:aA=Fn16175(m,9844351)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn16145(m,l0,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[aD].(func(*base.Module,int32))(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
U:ax= *(*int32)(unsafe.Add(a,_consts[233]))
ay= *(*int32)(unsafe.Add(a,_consts[234]))
m.T0[ay].(func(*base.Module,int32,int32,int32))(m,ax,9793135,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto V
v:b=0
goto b
w:b=1
goto b
y:aG=int32(*_i8(a,uint32(e)+1))
if!(-64<=aG){t=2
goto g
}
b=0
goto b
z:aH=int32(*_i8(a,uint32(e)+1))
if-65<aH{goto W
}
aI=int32(*_i8(a,uint32(e)+2))
if-64<=aI{goto X
}
t=3
goto g
W:b=0
goto b
X:b=0
goto b
A:b=0
goto b
B:b=0
goto b
C:b=0
goto b
D:b=0
goto b
E:aM=Fn16175(m,9844351)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn16145(m,l0,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[aP].(func(*base.Module,int32))(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[aR].(func(*base.Module,int32))(m,o)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto c
goto c
}
func Fn37316(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,h,b,u,v,w,c,x,i,j,y,d,k int32
var l,e,z,f,n,A,B,C,D,E,F,G,o,p,H,I int32
var J,K,g,L,N int32
q=m.G0
r=m.G4
if q-r<65536{goto i
}
s=m.G0
m.G0=s-32
if 2<=uint32(l1){goto j
}
h=1
if l1!=h{goto c
}
b=Fn16150(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+8)
if v!=0{goto k
}
if b==0{goto c
}
c=Fn37328(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto d
}
i= *_i32(a,uint32(c))
if 15<uint32(i){goto e
}
if int32(1)<<(uint(i)%32)&53504==0{goto e
}
d=c
k=0
l=b
l:e= *_i32(a,uint32(d)+4)
if e&3!=0{f=0
goto f
}
z=base.I32_rem_s(e,int32(25))
if z!=0{f=1
goto f
}
f=base.B2i32(e&12==0)
f:n=Fn16174(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[B].(func(*base.Module,int32))(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k==0{o=n
p=l
goto g
}
g=n
h:Fn16145(m,l0,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:N=m.G0
m.G0=N+32
return
i:base.Wasm_trap_unreachable()
for{}
j:Fn16139(m,l0,12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
m:J=Fn16173(m,math.Float64frombits(uint64(0x7ff8000000000000)))
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=J
goto h
g:H= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[H].(func(*base.Module,int32))(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=o
goto h
d:F=Fn16173(m,math.Float64frombits(uint64(0x7ff8000000000000)))
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=F
p=b
goto g
e:D= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
c:j=Fn37335(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j==0{goto m
}
d=j
k=h
l=0
goto l
k:Fn16139(m,l0,11)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
}
func Fn37333(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,o,i,j,d,c,p,k,l,e,q,n,f,g int32
var t,u,h,r,s float64
b= *_i32(a,uint32(l1))
if 0<b{goto e
}
i= *_i32(a,uint32(l2))
if b==0{j=i
goto a
}
if-2147483648-b<i{j=i
goto a
}
return 0
a:d=b+j
*_i32(a,uint32(l0))=d
c= *_i32(a,uint32(l1)+4)
if 0<c{goto f
}
k= *_i32(a,uint32(l2)+4)
if c==0{l=k
goto b
}
if-2147483648-c<k{l=k
goto b
}
return 0
e:o= *_i32(a,uint32(l2))
if o<=b^2147483647{j=o
goto a
}
return 0
b:e=c+l
*_i32(a,uint32(l0)+4)=e
t= *_f64(a,uint32(l1)+8)
u= *_f64(a,uint32(l2)+8)
h=base.F64_add(t,u)
*_f64(a,uint32(l0)+8)=h
if base.F64_ge(h,float64(86400))!=0{goto g
}
n=e
s=h
h:f=0
if f<=n{goto i
}
if 0<d{g=f
goto c
}
d:g=1
c:return g
f:p= *_i32(a,uint32(l2)+4)
if p<=c^2147483647{l=p
goto b
}
return 0
g:if e!=2147483647{q=e+1
*_i32(a,uint32(l0)+4)=q
r=base.F64_add(h,float64(-86400))
*_f64(a,uint32(l0)+8)=r
n=q
s=r
goto h
}
return 0
i:if n==0{goto j
}
if 0<=d{goto d
}
g=f
goto c
j:if base.F64_gt(s,float64(0))==0{goto d
}
if 0<=d{goto d
}
g=f
goto c
}
func Fn37710(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,s,i,b,t,c,u,v,j,w,g,k,l,x int32
var y,n,z,A,f,B,C,D,d,E,h,F,o,G int32
var e int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s=int32(*_u8(a,uint32(l0)+4))
if s==1{goto e
}
B= *_i32(a,uint32(l0)+16)
C=Fn14974(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
d=C
f:E=base.B2i32(4294967176<uint32(d))
if 4294967176<uint32(d){goto g
}
h:G=m.G0
m.G0=G+32
return base.B2i32(E==0)
d:base.Wasm_trap_unreachable()
for{}
e:i=0
b= *_i32(a,uint32(l0)+20)
if b==i{f=i
goto b
}
t= *_i32(a,uint32(b)+736)
if t!=0{f= -64
goto b
}
c=b+556
u= *_i32(a,uint32(b)+556)
if uint32(u)<=uint32(b){goto i
}
j=1
j:Fn14812(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g= *_i32(a,uint32(b)+556)
e=0
*_i64(a,uint32(c))=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
k=0
*_i32(a,uint32(c)+40)=k
if g==k{goto c
}
l= *_i32(a,uint32(b)+724)
if l!=0{goto k
}
Fn38023(m,g)
a=m.M
c:if j!=0{goto l
}
m:f=0
b: *_i32(a,uint32(l0)+20)=0
d=f
goto f
i:v= *_i32(a,uint32(b)+560)
j=base.B2i32(uint32(v)<=uint32(b))
goto j
a:return 0
k:x= *_i32(a,uint32(b)+728)
m.T0[l].(func(*base.Module,int32,int32))(m,x,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
l:n= *_i32(a,uint32(b)+724)
if n==0{Fn38023(m,b)
a=m.M
goto m
}
z= *_i32(a,uint32(b)+728)
m.T0[n].(func(*base.Module,int32,int32))(m,z,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
goto b
g:h= *_i32(a,uint32(l0))
if uint32(d)<=64{goto n
}
o=20
o:if h!=0{goto p
}
q:goto h
n:F=int32(*_u8(a,uint32(d)+uint32(_consts[235])))
o=F
goto o
p: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=o
goto q
}
func Fn37943(m*base.Module,l0 int32,l1 int32)int32{var a,c,d,b int32
a=Fn37997(m,l0)
c=Fn37951(m,l0,1,a,l1)
d=m.ExcPending
if d!=0{return 0
}
if c!=a{b= -1
}else{b=0
}
return b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
