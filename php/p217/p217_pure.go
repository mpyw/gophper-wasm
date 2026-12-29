//go:build !arm64 && !amd64

package p217
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p216"
"math"
"unsafe"
)
func Fn234(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,x,b,f,y,g,z,n,A,B,h,C,o,D,E,i int32
var F,p,G,H,j,I,q,J,K,d,e,r,s,t,u,L int32
var N,k,O,v,c,P,Q,R,S int32
var w,T,U,V,W,X,Y,Z,aa int64
l=0
x=m.G0
b=x-32
m.G0=b
w=0
*_i64(a,uint32(b)+8)=w
*_i64(a,uint32(b))=w
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto e
}
g=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==4{goto f
}
n=1
A=Fn11526(m,g,b+24,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=g
e=n
goto c
}
g:h=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto h
}
o=2
D=Fn11526(m,h,b+16,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{d=h
e=o
goto c
}
i:if f==2{goto b
}
i=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F==4{goto j
}
p=3
G=Fn11526(m,i,b+8,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{d=i
e=p
goto c
}
k:if f!=4{goto b
}
j=l0+96
I=int32(*_u8(a,uint32(l0)+104))
if I==4{goto l
}
q=4
J=Fn11526(m,j,b,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto b
}
d=j
e=q
c:r=d
s=e
t=9
m:u=0
Fn11503(m,t,s,u,u,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n:m.G0=b+32
return
b:N= *_i32(a,uint32(l0)+16)
k=Fn132(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
v=k-8
c= *_i32(a,uint32(v))
if c==0{goto o
}
X= *_i64(a,uint32(b))
*_i64(a,uint32(c)+48)=X
Y= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+40)=Y
Z= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+32)=Z
aa= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=aa
Fn387(m,c,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(v))
Fn390(m,S)
a=m.M
d: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=k
goto n
e:Fn11502(m,2,4)
a=m.M
y=m.ExcPending
if y==0{r=l
s=l
t=1
goto m
}
a:return
f:T= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=T
goto g
h:U= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=U
goto i
j:V= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=V
goto k
l:W= *_i64(a,uint32(j))
*_i64(a,uint32(b))=W
goto b
o:P= *_i32(a,uint32(k)+16)
Fn195(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
goto d
}
func Fn252(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,n,d,e,E,o,F,c,G,H,k,p,q int32
var r,s,t,u,I,v,w,x,J,K,y,f,g,L,z,N int32
var l int32
var h,i,j,A int64
_=H
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+4)
switch C-1{case 0:goto c
case 1:goto d
case 2:goto e
default:}
f:m.G0=b+16
return
b: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
goto f
d:y= *_i32(a,uint32(l0)+16)
f=Fn37997(m,y)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
z=g+20
if f!=0{goto g
}
h:N=0
*_u8(a,uint32(f+z))=uint8(N)
l=g
goto b
c:h= *_i64(a,uint32(l0)+8)
c=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=94489280513
j=base.I64_rem_s(h,int64(60))
H=base.B2i32(j==i)
if j==i{goto i
}
k=10
j: *_i32(a,uint32(c)+16)=k-1
p=base.I32_wrap_i64(j)
q=31
r=p>>(uint(q)%32)
*_i32(a,uint32(b)+12)=p^r-r
A=base.I64_div_s(h,int64(3600))
s=base.I32_wrap_i64(A)
t=s>>(uint(q)%32)
*_i32(a,uint32(b)+4)=s^t-t
if h<0{goto k
}
u=43
l: *_i32(a,uint32(b))=u
I=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(h-A*3600)),int32(60))
v=base.I32_extend16_s(I)
w=v>>31
*_i32(a,uint32(b)+8)=v^w-w
if j==i{goto m
}
x=9091460
n:J=Fn11088(m,c+20,k,x,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(c)+16)=J
l=c
goto b
e:D= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(D))
d=Fn37997(m,n)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto o
}
p:F=0
*_u8(a,uint32(d+o))=uint8(F)
l=e
goto b
a:return
o:base.MemoryCopy(m,o,n,d)
goto p
i:k=7
goto j
k:u=45
goto l
m:x=9091448
goto n
g:base.MemoryCopy(m,z,y,f)
goto h
}
func Fn253(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,i,v,j,w,x,k,l,n,o,y,z,d,f,g,A int32
var B,h,C,D,E,F,p,G,q,H,r,s,c,I,J,b int32
var t,K,L,N,O,u int32
var P,Q,R,S int64
e=0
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
d= *_i32(a,uint32(l0)+48)
f=Fn13251(m,d,8916319,13)
a=m.M
if f==0{goto a
}
g=Fn13251(m,d,8926112,8)
a=m.M
if g==0{goto a
}
A=int32(*_u8(a,uint32(f)+8))
if A!=4{goto a
}
P= *_i64(a,uint32(f))
if uint64(P-4)<18446744073709551613{goto a
}
B=int32(*_u8(a,uint32(g)+8))
if B!=6{goto a
}
h= *_i32(a,uint32(g))
C= *_i32(a,uint32(h)+16)
D=Fn37997(m,h+20)
a=m.M
if C!=D{goto a
}
E=Fn247(m,z-24,h,0)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if E!=0{goto h
}
a:p=0
Fn13876(m,p,8521981,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
return
e:j=1
Fn11502(m,j,j)
a=m.M
w=m.ExcPending
if w==0{k=i
l=e
n=e
o=0
goto g
}
c:return
h:q= *_i32(a,uint32(d)+20)
if q!=0{goto i
}
j:return
i:H= *_i32(a,uint32(d)+16)
r=e
s=q
c=H
k:I=int32(*_u8(a,uint32(d)+8))
if I&4!=0{goto l
}
J= *_i32(a,uint32(c)+24)
b=J
t=c+32
m:if b==0{goto b
}
K=int32(*_u8(a,uint32(c)+8))
switch K{case 0,10:goto b
default:}
L= *_i32(a,uint32(b)+16)
switch L-8{case 0:goto n
default:case 5:goto o
}
d:N= *_i32(a,uint32(l0)+16)
Fn208(m,N,b,c)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
b:u=s-1
if u!=0{r=b
s=u
c=t
goto k
}
goto j
l:b=r
t=c+16
goto m
n:S= *_i64(a,uint32(b)+20)
if S==7308901816747256180{goto b
}
goto d
o:Q= *_i64(a,uint32(b)+20)
R= *_i64(a,uint32(b+25))
if Q^7308901816747256180|(R^7309475735945965167)!=0{goto d
}
goto b
goto b
}
func Fn558(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,j,t,e,u,v,h,c,w,x,y,z int32
var A,B,k,C,D,E,F,d,G,l,n,f,H,I,J,o int32
var g,K,L,N int32
var i int64
_=E
p=m.G0
b=p-32
m.G0=b
*_i32(a,uint32(b)+20)=0
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
r=Fn11538(m,q,8391123,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
i= *_i64(a,uint32(b)+24)
j=0
t=m.G0
e=t-16
m.G0=e
if i<=0{goto e
}
if 2147483648<=uint64(i){goto f
}
h=base.I32_wrap_i64(i)
c=Fn11462(m,(h+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
x=Fn19284(m,c+20,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if 0<x{d=c
goto c
}
Fn492(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(c)+4))
if A&64!=0{goto d
}
B= *_i32(a,uint32(c))
k=B-1
*_i32(a,uint32(c))=k
if k!=0{goto d
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:D= *(*int32)(unsafe.Add(a,_consts[0]))
E=Fn11970(m,D,8992806,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
c:m.G0=e+16
if d!=0{goto g
}
o= *_i32(a,uint32(b)+20)
if o==0{goto b
}
g= *_i32(a,uint32(o))
K= *_i32(a,uint32(g)+24)
if K!=0{goto h
}
Fn13804(m,g+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(g)+16)=2
b:m.G0=b+32
return
a:return
e:Fn11511(m,1,9435437,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=j
goto c
f: *_i32(a,uint32(e))=2147483647
Fn11511(m,1,9098301,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=j
goto c
g:G= *_i32(a,uint32(b)+24)
l=0
*_u8(a,uint32(d+G+20))=uint8(l)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
n= *_i32(a,uint32(b)+20)
if n==l{goto b
}
f= *_i32(a,uint32(n))
H= *_i32(a,uint32(f)+24)
if H!=0{goto i
}
Fn13804(m,f+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(f)+16)=3
goto b
i:Fn11615(m,f,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
h:Fn11615(m,g,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,b,d int32
c=0
e= *(*int32)(unsafe.Add(a,_consts[1]))
if e==c{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[2]))
if f==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[3]))
if g==0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[4]))
if h==0{goto e
}
i= *(*int32)(unsafe.Add(a,_consts[5]))
if i==0{goto f
}
j= *(*int32)(unsafe.Add(a,_consts[6]))
if j==0{goto g
}
k= *(*int32)(unsafe.Add(a,_consts[7]))
if k==0{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[8]))
if l==0{goto i
}
n= *(*int32)(unsafe.Add(a,_consts[9]))
if n==0{goto j
}
o= *(*int32)(unsafe.Add(a,_consts[10]))
if o==0{goto k
}
p= *(*int32)(unsafe.Add(a,_consts[11]))
if p==0{goto l
}
q= *(*int32)(unsafe.Add(a,_consts[12]))
if q==0{goto m
}
r= *(*int32)(unsafe.Add(a,_consts[13]))
if r==0{goto n
}
s= *(*int32)(unsafe.Add(a,_consts[14]))
if s==0{goto o
}
t= *(*int32)(unsafe.Add(a,_consts[15]))
if t==0{goto p
}
u= *(*int32)(unsafe.Add(a,_consts[16]))
if u!=0{d=c
goto q
}
*(*int32)(unsafe.Add(a,_consts[17]))=l3
*(*int32)(unsafe.Add(a,_consts[18]))=l2
*(*int32)(unsafe.Add(a,_consts[19]))=l1
*(*int32)(unsafe.Add(a,_consts[16]))=l0
r:d=1
q:return d
a: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
goto r
b:b=27969728
goto a
c:b=27969744
goto a
d:b=27969760
goto a
e:b=27969776
goto a
f:b=27969792
goto a
g:b=27969808
goto a
h:b=27969824
goto a
i:b=27969840
goto a
j:b=27969856
goto a
k:b=27969872
goto a
l:b=27969888
goto a
m:b=27969904
goto a
n:b=27969920
goto a
o:b=27969936
goto a
p:b=27969952
goto a
}
func Fn1261(m*base.Module,l0 int32){a:=m.M
var w,b,d,g,h,e,n,i,x,j,y,z,o,A,k,p int32
var q,r,f,B,C,D,E,s,F,t,u,G,H,l,I,J int32
var K,L,c,N,O,v,P,Q,R,S int32
_,_=y,C
w=m.G0
b=w-48
m.G0=b
*_i64(a,uint32(b)+40)=0
d=0
g=9139580
h=10398180
c:e=Fn37997(m,g)
a=m.M
if d!=0{goto d
}
j=e
e:y=Fn13743(m,b+40,j,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o= *_i32(a,uint32(b)+40)
A= *_i32(a,uint32(o)+16)
k=j
p=o
q=A
f:if e!=0{goto g
}
h:r= *_i32(a,uint32(b)+40)
*_i32(a,uint32(r)+16)=k
f=k+1
B= *_i32(a,uint32(b)+44)
if uint32(B)<=uint32(f){goto i
}
s=r
j:F=32
*_u8(a,uint32(s+f+19))=uint8(F)
t= *_i32(a,uint32(b)+40)
*_i32(a,uint32(t)+16)=f
u= *_i32(a,uint32(h))
if u!=0{d=t
g=u
h=h+52
goto c
}
Fn9005(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+36)=9066992
*_i32(a,uint32(b)+32)=8467066
Fn9007(m,2,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l= *_i32(a,uint32(b)+40)
if l!=0{goto k
}
*_i32(a,uint32(b)+4)=8926596
*_i32(a,uint32(b))=8554906
Fn9007(m,2,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l:Fn9008(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn11006(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=b+48
return
d:n= *_i32(a,uint32(d)+16)
i=n+e
x= *_i32(a,uint32(b)+44)
if uint32(i)<uint32(x){k=i
p=d
q=n
goto f
}
j=i
goto e
a:return
g:base.MemoryCopy(m,p+q+20,g,e)
goto h
i:C=Fn13743(m,b+40,f,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+40)
s=E
goto j
k:I= *_i32(a,uint32(l)+16)
J=0
*_u8(a,uint32(l+I)+20)=uint8(J)
*_i32(a,uint32(b)+16)=8554906
K= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+20)=K+20
Fn9007(m,2,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= *_i32(a,uint32(b)+40)
if c!=0{goto m
}
n: *_i32(a,uint32(b)+44)=0
goto l
m:N=int32(*_u8(a,uint32(c)+4))
if N&64!=0{goto b
}
O= *_i32(a,uint32(c))
v=O-1
*_i32(a,uint32(c))=v
if v!=0{goto b
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b: *_i32(a,uint32(b)+40)=0
goto n
}
func Fn1271(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,J,r,K,e,L,f,s,N,t,O,P,Q,u int32
var v,k,g,b,R,l,h,S,w,T,n,o,x,y,z,i int32
var A,j,B,U,p,d,C,V,W,q,X,Y,Z,c,aa,ab int32
var ac,ad,ae,D,af,ag,E,ah,ai,aj,ak,al,F,am int32
G=m.G0
H=m.G4
if G-H<65536{goto f
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+28)
if J!=2{goto g
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s!=6{goto h
}
Q= *_i32(a,uint32(f))
u=Q
i:v=u
k=0
j:g=l0- -64
b= *(*int32)(unsafe.Add(a,_consts[20]))
R=int32(*_u8(a,uint32(l0)+72))
if R==8{goto k
}
q=b
l:if q==0{goto m
}
Y= *_i32(a,uint32(q)+4)
Fn11503(m,3,2,Y+20,0,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:am=m.G0
m.G0=am+32
return
f:base.Wasm_trap_unreachable()
for{}
g:r=2
Fn11502(m,r,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
h:if s==7{goto n
}
t=Fn11520(m,f,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if t!=0{u=t
goto i
}
Fn11503(m,9,1,0,26,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
n:N= *_i32(a,uint32(f))
v=0
k=N
goto j
o:if k!=0{goto p
}
ai= *_i32(a,uint32(d)+44)
aj= *_i32(a,uint32(ai)+24)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,d,v)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto q
}
F=3
r: *_i32(a,uint32(l1)+8)=F
c:goto b
k:l= *_i32(a,uint32(g))
if b==0{p=l
goto e
}
h= *_i32(a,uint32(l)+16)
if h==b{p=l
goto e
}
S=int32(*_u8(a,uint32(b)+16))
if S&1!=0{goto s
}
z=h
t:i= *_i32(a,uint32(z)+8)
A=base.B2i32(i==b)
if i==b{j=A
goto d
}
if i!=0{z=i
goto t
}
j=A
d:B=j
u:if B==0{goto v
}
U= *_i32(a,uint32(g))
p=U
e:d= *_i32(a,uint32(p-8))
if d!=0{goto o
}
C=0
Fn13876(m,C,9049024,C)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
v:W= *(*int32)(unsafe.Add(a,_consts[20]))
q=W
goto l
s:w= *_i32(a,uint32(h)+312)
if w==0{goto w
}
T= *_i32(a,uint32(h)+328)
n=T
o=w-1
x:x= *_i32(a,uint32(n))
y=base.B2i32(x==b)
if x==b{j=y
goto d
}
if o!=0{n=n+4
o=o-1
goto x
}
j=y
goto d
w:B=0
goto u
m:Fn11503(m,9,2,0,18,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
p:c=Fn1272(m,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c==0{goto c
}
ab= *_i32(a,uint32(d)+44)
ac= *_i32(a,uint32(ab)+24)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,d,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto y
}
D=3
z: *_i32(a,uint32(l1)+8)=D
af=int32(*_u8(a,uint32(c)+4))
if af&64!=0{goto c
}
ag= *_i32(a,uint32(c))
E=ag-1
*_i32(a,uint32(c))=E
if E!=0{goto c
}
Fn11415(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
y:D=2
goto z
q:F=2
goto r
}
func Fn1610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,A,ad,b,ae,af,B,C,l,D,ag,E,F,G,i,ah int32
var H,n,o,I,ai,J,K,d,p,c,L,q,r,s,N,aj int32
var O,e,ak,j,P,al,am,an,ao,ap,aq,ar,as,at,Q,R int32
var S,au,av,T,f,t,u,v,U,aw,V,g,ax,w,x,y int32
var z,W,ay,X,h,Y,az,aA,Z,aa,aB,aC,ab,aD,ac int32
k=0
if l0==k{b=k
goto g
}
A= *_i32(a,uint32(l0))
if A==0{b=k
goto g
}
ad= *_i32(a,uint32(A))
b=ad
g:if b==0{goto p
}
af= *_i32(a,uint32(b)+4)
switch af-1{case 0:C=b
goto h
case 1:goto q
default:}
d:return 0
p:Fn1428(m,11,1)
a=m.M
ae=m.ExcPending
if ae==0{return-1
}
e:return 0
i:L= *_i32(a,uint32(b)+36)
if L==0{goto d
}
q= *_i32(a,uint32(L)+12)
if q==c{goto r
}
if q==0{goto s
}
if c==0{goto t
}
r=q
s=c
u:N=int32(*_u8(a,uint32(r)))
aj=int32(*_u8(a,uint32(s)))
if N!=aj{goto v
}
O=1
if N!=0{r=r+O
s=s+O
goto u
}
e=1
a:if e!=0{goto d
}
ak= *_i32(a,uint32(b)+36)
j= *_i32(a,uint32(ak)+8)
if j==0{goto f
}
P= *_i32(a,uint32(K)+16)
if P!=3{goto j
}
al=int32(*_u16(a,uint32(d)))
am=int32(*_u8(a,uint32(d+2)))
if al^28024|(am^108)!=0{goto j
}
an=Fn37990(m,j,8994066)
a=m.M
if an!=0{goto f
}
j:ao= *_i32(a,uint32(b)+4)
if ao!=2{goto k
}
if P!=5{goto l
}
ap= *_i32(a,uint32(d))
aq=int32(*_u8(a,uint32(d+4)))
if ap^1852599672|(aq^115)!=0{goto l
}
ar=Fn37990(m,j,9437078)
a=m.M
if ar!=0{goto f
}
l:as= *_i32(a,uint32(b)+8)
at=Fn37990(m,as,8565601)
a=m.M
if at!=0{goto k
}
f:Q= *_i32(a,uint32(l0)+4)
if Q!=0{goto w
}
x:S=10401464
y:au=int32(*_u8(a,uint32(S)+9))
Fn1428(m,14,au)
a=m.M
av=m.ExcPending
if av!=0{goto e
}
return-1
z:F= *_i32(a,uint32(b)+32)
if F==0{goto m
}
G= *_i32(a,uint32(F)+12)
if G==0{goto m
}
i=G
A:ah= *_i32(a,uint32(i)+4)
if ah==1{goto B
}
H= *_i32(a,uint32(i)+24)
if H!=0{i=H
goto A
}
m:n=0
C:if n==0{goto D
}
o= *_i32(a,uint32(l1))
I=o+20
ai=int32(*_u8(a,uint32(o)+20))
if ai!=0{goto E
}
J=0
F:K=o
d=I
p=n
c=J
goto i
h:l= *_i32(a,uint32(l1))
D=l+20
ag=int32(*_u8(a,uint32(l)+20))
if ag!=0{goto G
}
E=0
H:K=l
d=D
p=C
c=E
goto i
q:B= *_i32(a,uint32(b)+20)
if B==0{goto z
}
C=B
goto h
G:E=D
goto H
B:n=i
goto C
D:return 0
E:J=I
goto F
r:e=1
goto a
s:e=0
goto a
t:e=0
goto a
v:e=0
goto a
k:T= *_i32(a,uint32(p)+48)
if T!=0{goto I
}
Z=j
J:aa=Fn15353(m,p,Z,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
if aa!=0{ab=aa
goto n
}
Fn1428(m,14,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto e
}
return-1
w:R= *_i32(a,uint32(Q)+4)
if R!=0{S=R
goto y
}
goto x
n:if b==0{goto o
}
aD= *_i32(a,uint32(b)+4)
ac=1
if uint32(ac)<uint32(aD-ac){goto o
}
*_i32(a,uint32(b)+36)=ab
o:goto d
I:f=T
K:t= *_i32(a,uint32(f)+12)
if c==t{goto L
}
if c==0{goto M
}
if t==0{goto N
}
u=c
v=t
O:U=int32(*_u8(a,uint32(u)))
aw=int32(*_u8(a,uint32(v)))
if U!=aw{goto P
}
V=1
if U!=0{u=u+V
v=v+V
goto O
}
g=1
b:if g!=0{goto Q
}
R:Y= *_i32(a,uint32(f))
if Y!=0{f=Y
goto K
}
az= *_i32(a,uint32(b)+36)
aA= *_i32(a,uint32(az)+8)
Z=aA
goto J
L:g=1
goto b
M:g=0
goto b
N:g=0
goto b
P:g=0
goto b
Q:ax= *_i32(a,uint32(b)+36)
w= *_i32(a,uint32(ax)+8)
x= *_i32(a,uint32(f)+8)
if w==x{goto S
}
if w==0{goto T
}
if x==0{goto U
}
y=w
z=x
V:W=int32(*_u8(a,uint32(y)))
ay=int32(*_u8(a,uint32(z)))
if W!=ay{goto W
}
X=1
if W!=0{y=y+X
z=z+X
goto V
}
h=1
c:if h!=0{ab=f
goto n
}
goto R
S:h=1
goto c
T:h=0
goto c
U:h=0
goto c
W:h=0
goto c
}
func Fn1636(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,c,I,p,J,d,K,e,q,l,r,b,f,L,s,N int32
var n,o,t,u,v,g,w,h,x,O,i,y,P,Q,R,S int32
var z,A,B,T,U,V,C,D,W,X,Y,j,k,E,F,Z int32
var aa,ab,G int32
H=m.G0
c=H-32
m.G0=c
I= *_i32(a,uint32(l0)+28)
if I!=1{goto e
}
e=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==8{goto f
}
z=q
g:if z&255!=1{goto h
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=c+32
return
e:p=1
Fn11502(m,p,p)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
K=m.ExcPending
if K==0{goto a
}
b:return
i:C= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(C-16))
if D==0{goto j
}
j= *_i32(a,uint32(D))
k= *_i32(a,uint32(y))
if j==k{goto k
}
if k!=0{goto l
}
E=0
m:if E==0{goto n
}
Z=Fn1637(m,j,k,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[21]))
if ab!=0{goto a
}
if Z!=0{goto o
}
G=2
p: *_i32(a,uint32(l1)+8)=G
goto a
f:l= *_i32(a,uint32(e))
if l2&1!=0{goto q
}
r=27972584
r:b= *_i32(a,uint32(r))
if b==0{i=l
goto d
}
f= *_i32(a,uint32(l)+16)
if f==b{i=l
goto d
}
L=int32(*_u8(a,uint32(b)+16))
if L&1!=0{goto s
}
v=f
t:g= *_i32(a,uint32(v)+8)
w=base.B2i32(g==b)
if g==b{h=w
goto c
}
if g!=0{v=g
goto t
}
h=w
c:x=h
u:if x==0{goto v
}
O= *_i32(a,uint32(e))
i=O
d:y= *_i32(a,uint32(i-16))
if y!=0{goto i
}
P= *_i32(a,uint32(i)+16)
Q= *_i32(a,uint32(P)+4)
*_i32(a,uint32(c))=Q
Fn13876(m,0,9202913,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto a
v:S=int32(*_u8(a,uint32(l0)+56))
z=S
goto g
q:r=27972648
goto r
s:s= *_i32(a,uint32(f)+312)
if s==0{goto w
}
N= *_i32(a,uint32(f)+328)
n=N
o=s-1
x:t= *_i32(a,uint32(n))
u=base.B2i32(t==b)
if t==b{h=u
goto c
}
if o!=0{n=n+4
o=o-1
goto x
}
h=u
goto c
w:x=0
goto u
h:if l2&1!=0{goto y
}
A=27972584
z:B= *_i32(a,uint32(A))
if B==0{goto A
}
U= *_i32(a,uint32(B)+4)
Fn11503(m,4,1,U+20,0,e)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto a
y:A=27972648
goto z
A:Fn11503(m,9,1,0,19,e)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto a
j:W= *_i32(a,uint32(C)+16)
X= *_i32(a,uint32(W)+4)
*_i32(a,uint32(c)+16)=X
Fn13876(m,0,9202913,c+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
k: *_i32(a,uint32(l1)+8)=3
goto a
l:E=j
goto m
n:if j|k!=0{goto B
}
F=3
C: *_i32(a,uint32(l1)+8)=F
goto a
B:F=2
goto C
o:G=3
goto p
}
func Fn2139(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,aj,ak,al,am,an,ao,b,ap,c,p,q,D,E,F,aq int32
var r,G,H,g,h,I,ar,J,K,L,as,at,s,N,au,t int32
var u,d,e,O,P,Q,R,S,T,av,aw,U,v,k,V,l int32
var w,ax,ay,W,az,X,aA,aB,j,x,aC,aD,Y,aE,y,Z int32
var aa,aF,z,n,A,ab,f,i,o,ac,ad,aG,aH,aI,ae,aJ int32
var aK,af,B,C,ag,ah int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int64
var a1,a2,a3,a4 int64
ai= *_i32(a,uint32(l0)+28)
if ai!=0{goto b
}
ak= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(ak-8))
Fn1973(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
an= *_i32(a,uint32(l0)+16)
ao= *_i32(a,uint32(an-8))
b= *_i32(a,uint32(ao))
ap=m.G0
c=ap-32
m.G0=c
p= *_i32(a,uint32(b))
q= *_i32(a,uint32(b)+12)
D= *_i32(a,uint32(b)+8)
if q!=D{goto d
}
t=q
u=p
e:if 2<=uint32(t){goto f
}
g:R=0
S= *_i32(a,uint32(b)+16)
T=S<<2
if T!=0{goto h
}
i:aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=aw
U= *_i32(a,uint32(b)+12)
if U==0{goto j
}
v=S-1
k= *_i32(a,uint32(b))
V= *_i32(a,uint32(b)+8)
if V==U{goto k
}
aB=int32(*_u8(a,uint32(k)+8))
if aB==0{goto l
}
j=k
x=R
m:aC= *_i32(a,uint32(b)+4)
aD= *_i32(a,uint32(j+12))
Y=aC+aD&v<<2
aE= *_i32(a,uint32(Y))
*_i32(a,uint32(j+28))=aE
*_i32(a,uint32(Y))=x
y=x+1
Z= *_i32(a,uint32(b)+8)
if uint32(Z)<=uint32(y){goto a
}
aa=j+32
aF=int32(*_u8(a,uint32(j+40)))
if aF!=0{j=aa
x=y
goto m
}
z=aa
n=y
A=Z
n:ab=n+1
if uint32(ab)<uint32(A){goto o
}
ah=n
p: *_i32(a,uint32(b)+8)=ah
a:m.G0=c+32
return
b:Fn11501(m)
a=m.M
aj=m.ExcPending
if aj==0{return
}
c:return
d:E=5
F=D<<(uint(E)%32)
aq= *_i32(a,uint32(b)+20)
r=aq<<(uint(E)%32)
if F!=r+32{goto q
}
s=q
N=p
r: *_i32(a,uint32(b)+8)=s
au= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=au
t=s
u=N
goto e
q:G=32
H=p+r
g=H
h=H+G
I=F-r-G
s:ar=int32(*_u8(a,uint32(h+8)))
if ar!=0{goto t
}
J=g
u:K=32
L=I-K
if L!=0{g=J
h=h+K
I=L
goto s
}
as= *_i32(a,uint32(b))
at= *_i32(a,uint32(b)+12)
s=at
N=as
goto r
t:if g!=h{goto v
}
w:J=g+32
goto u
v:aL= *_i64(a,uint32(h)+24)
*_i64(a,uint32(g)+24)=aL
aM= *_i64(a,uint32(h)+16)
*_i64(a,uint32(g)+16)=aM
aN= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=aN
aO= *_i64(a,uint32(h))
*_i64(a,uint32(g))=aO
goto w
f:d=u+t<<5-32
e=u
x:aP= *_i64(a,uint32(e)+24)
*_i64(a,uint32(c)+24)=aP
aQ= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c)+16)=aQ
aR= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+8)=aR
aS= *_i64(a,uint32(e))
*_i64(a,uint32(c))=aS
aT= *_i64(a,uint32(d)+24)
*_i64(a,uint32(e)+24)=aT
aU= *_i64(a,uint32(d)+16)
*_i64(a,uint32(e)+16)=aU
aV= *_i64(a,uint32(d)+8)
*_i64(a,uint32(e)+8)=aV
aW= *_i64(a,uint32(d))
*_i64(a,uint32(e))=aW
aX= *_i64(a,uint32(c)+24)
*_i64(a,uint32(d)+24)=aX
aY= *_i64(a,uint32(c)+16)
*_i64(a,uint32(d)+16)=aY
aZ= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=aZ
a0= *_i64(a,uint32(c))
*_i64(a,uint32(d))=a0
O=32
P=e+O
Q=d-O
if uint32(P)<uint32(Q){d=Q
e=P
goto x
}
goto g
h:av= *_i32(a,uint32(b)+4)
base.MemoryFill(m,av,int32(255),T)
goto i
j: *_i32(a,uint32(b)+8)=0
goto a
k:l=k+28
w=0
y:ax= *_i32(a,uint32(b)+4)
ay= *_i32(a,uint32(l-16))
W=ax+ay&v<<2
az= *_i32(a,uint32(W))
*_i32(a,uint32(l))=az
*_i32(a,uint32(W))=w
X=w+1
aA= *_i32(a,uint32(b)+8)
if uint32(X)<uint32(aA){l=l+32
w=X
goto y
}
goto a
l:z=k
n=R
A=V
goto n
o:f=z
i=z+32
o=n
ac=A
ad=ab
z:aG=int32(*_u8(a,uint32(i+8)))
if aG!=0{goto A
}
af=f
B=o
C=ac
B:ag=ad+1
if uint32(ag)<uint32(C){f=af
i=i+32
o=B
ac=C
ad=ag
goto z
}
ah=B
goto p
A:a1= *_i64(a,uint32(i)+8)
*_i64(a,uint32(f)+8)=a1
a2= *_i64(a,uint32(i)+24)
*_i64(a,uint32(f)+24)=a2
a3= *_i64(a,uint32(i)+16)
*_i64(a,uint32(f)+16)=a3
a4= *_i64(a,uint32(i))
*_i64(a,uint32(f))=a4
aH= *_i32(a,uint32(b)+4)
aI= *_i32(a,uint32(f)+12)
ae=aH+aI&v<<2
aJ= *_i32(a,uint32(ae))
*_i32(a,uint32(f)+28)=aJ
*_i32(a,uint32(ae))=o
aK= *_i32(a,uint32(b)+8)
af=f+32
B=o+1
C=aK
goto B
}
func Fn2764(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,A,l,B,h,C,D,n,o,E,i,j,F,G,p,q int32
var H,r,s,t,u,v,w,I,b,x,J,K,L,N,y,O int32
var e,P,Q,k,f,c,d,R,z,S,T,U int32
g=0
A= *_i32(a,uint32(l0)+28)
if A!=2{goto c
}
h=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto d
}
n=1
o=Fn11520(m,h,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if o==0{r=h
s=n
goto e
}
i=o
f:j=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==6{goto g
}
p=2
q=Fn11520(m,j,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q!=0{b=q
goto b
}
r=j
s=p
e:t=r
u=4
v=s
w=9
h:Fn11503(m,w,v,0,u,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
b:x= *_i32(a,uint32(i)+16)
if 1025<=uint32(x){goto i
}
if x==0{goto j
}
L= *_i32(a,uint32(b)+16)
if 4097<=uint32(L){goto k
}
y=20
O= *(*int32)(unsafe.Add(a,_consts[22]))
e=b+y
if e!=0{goto l
}
k=0
m: *(*int32)(unsafe.Add(a,_consts[22]))=O
if k!=0{goto n
}
f=e
o:if e!=f{goto p
}
*_i32(a,uint32(l1))=b
T=int32(*_u8(a,uint32(b)+4))
if T&64!=0{goto q
}
U= *_i32(a,uint32(b))
*_i32(a,uint32(b))=U+1
*_i32(a,uint32(l1)+8)=262
return
c:l=2
Fn11502(m,l,l)
a=m.M
B=m.ExcPending
if B==0{t=g
u=g
v=g
w=1
goto h
}
a:return
d:D= *_i32(a,uint32(h))
i=D
goto f
g:G= *_i32(a,uint32(j))
b=G
goto b
i:Fn11511(m,1,8841766,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
j:Fn11516(m,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
k:Fn11511(m,2,8841766,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
l:P=Fn14224(m,i+y,e,0,0,5)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=P
goto m
n:f=k
goto o
p:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
z=d+20
if c!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S=0
*_u8(a,uint32(c+z))=uint8(S)
return
r:base.MemoryCopy(m,z,f,c)
goto s
q: *_i32(a,uint32(l1)+8)=6
return
}
func Fn2794(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,c,r,s,K,k,e,L,N,O,t,u,P,v,w,Q int32
var R,S,x,b,T,l,U,y,V,W,f,g,h,z,X,Y int32
var i,n,A,j,o,B,Z,p,aa,C,ab,D,E,F,d,ac int32
var G,ad,H,I,ae,af int32
var ag,q int64
var ah float64
J=m.G0
c=J-32
m.G0=c
*_i64(a,uint32(c)+24)=10
r= *_i32(a,uint32(l0)+28)
if uint32(r-3)<=4294967293{goto g
}
k=1
e=l0+48
L=Fn2785(m,e,c+20,k,0)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{goto h
}
if r==1{goto c
}
l=l0- -64
U=int32(*_u8(a,uint32(l0)+72))
if U==4{goto i
}
y=2
V=Fn11526(m,l,c+24,y)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=0{goto c
}
f=y
g=l
h=9
d:z=0
Fn11503(m,h,f,z,z,g)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
e:m.G0=c+32
return
c:q= *_i64(a,uint32(c)+24)
if base.B2i32(3<=uint64(q+1))&base.B2i32(18446744073709551516<uint64(q-63))==0{goto j
}
i= *_i32(a,uint32(c)+20)
n=base.I32_wrap_i64(q)
A=n>>31
j=n^A-A
o=Fn31602(m,i)
a=m.M
if o==0{goto k
}
if j&(j-1)==0{goto l
}
ah=Fn37884(m,base.F64_convert_i32_s(j))
a=m.M
p=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(o),ah),float64(1e-06)))+1
f:aa= *_i32(a,uint32(i))
if aa==0{goto m
}
C=1
ab= *_i32(a,uint32(i)+8)
if ab==C{goto n
}
D=C
o:E=D
p:F=p+int32(uint32(E)>>31)
d=Fn11462(m,(F+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(d)+16)=F
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
G=d+20
Fn14169(m,G,n,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
H= *_i32(a,uint32(d)+16)
I=G+H
ae=int32(*_u8(a,uint32(I-1)))
if ae==0{goto q
}
af=0
*_u8(a,uint32(I))=uint8(af)
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
goto e
g:s=1
Fn11502(m,s,2)
a=m.M
K=m.ExcPending
if K==0{f=0
g=0
h=s
goto d
}
b:return
h:O= *(*int32)(unsafe.Add(a,_consts[21]))
if O!=0{goto s
}
t=int32(*_u8(a,uint32(e)+8))
if t==10{goto t
}
v=e
w=t
u:switch w&255-2{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 7:goto C
case 8,9,13,15:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 14:goto H
case 16:goto I
case 17:goto J
default:x=8793884
}
K:b=x
a: *_i32(a,uint32(c)+16)=b
Fn11510(m,1,8752155,c+16)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
f=1
g=e
h=k
goto d
s:f=1
g=e
h=k
goto d
I:x=8787396
goto K
w:b=8879606
goto a
v:b=8905609
goto a
D:base.Wasm_trap_unreachable()
for{}
J:b=8524527
goto a
H:b=9023364
goto a
G:b=9017202
goto a
A:b=8423666
goto a
F:b=8952703
goto a
E:b=8952984
goto a
C:b=8987399
goto a
z:b=8850815
goto a
y:b=8524692
goto a
x:b=8482294
goto a
B:Q= *_i32(a,uint32(v))
R= *_i32(a,uint32(Q)+16)
S= *_i32(a,uint32(R)+4)
b=S+20
goto a
t:u= *_i32(a,uint32(e))
P=int32(*_u8(a,uint32(u)+16))
v=u+8
w=P
goto u
i:ag= *_i64(a,uint32(l))
*_i64(a,uint32(c)+24)=ag
goto c
j: *_i32(a,uint32(c))=62
Fn11511(m,2,9381710,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto e
k:p=1
goto f
l:B=base.I32_ctz(j)
Z=base.I32_div_u_s(B+o-1,B)
p=Z
goto f
m:E=0
goto p
n:D= -1
goto o
q: *_i32(a,uint32(d)+16)=H-1
goto r
}
func Fn3084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,u,v,S int64
var T,c,w,x,d,b,y,h,z,i,A,B,j,k,U,l int32
var n,o,C,D,E,p,F,q,V,G,r,H,e,W,I,J int32
var K,L,N,X,O,f,g,Y,Z,P,Q,s,aa,ab,ac,R int32
var ad,ae int32
t= *_i64(a,uint32(l2)+8)
if t==0{goto c
}
v=t
d:c= *_i32(a,uint32(l1)+8)
w=1
x=base.I32_wrap_i64(v)
if uint32(x)<=uint32(w){goto e
}
d=x
f:b= *_i32(a,uint32(l1))
y=d&b
h=c+y*12
z= *_i32(a,uint32(h)+4)
if z!=0{goto g
}
e=h
h: *_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=l2
W= *_i32(a,uint32(l1)+4)
I=W+1
*_i32(a,uint32(l1)+4)=I
if uint32(int32(uint32(b*3)>>2))<uint32(I){goto i
}
j:R=0
*_i32(a,uint32(l0))=R
ad=int32(*_u8(a,uint32(l2)+4))
if ad&64==R{goto k
}
l:return
c:T= *_i32(a,uint32(l2)+16)
u=Fn13773(m,l2+20,T)
a=m.M
*_i64(a,uint32(l2)+8)=u
v=u
goto d
e:d=w
goto f
g:i=h
A=z
B=y
m:if A!=d{goto a
}
j= *_i32(a,uint32(i))
if l2!=j{goto n
}
o: *_i32(a,uint32(l0))=1
V= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+4)=V
return
p:e=r
goto h
a:G=(B+1)&b
r=c+G*12
H= *_i32(a,uint32(r)+4)
if H!=0{i=r
A=H
B=G
goto m
}
goto p
n:k= *_i32(a,uint32(j)+16)
U= *_i32(a,uint32(l2)+16)
if k!=U{goto a
}
l=0
if k==l{q=l
goto b
}
n=j+20
o=l2+20
C=k
q:D=int32(*_u8(a,uint32(n)))
E=int32(*_u8(a,uint32(o)))
if D==E{goto r
}
q=D-E
b:if q!=0{goto a
}
goto o
r:p=1
F=C-p
if F!=0{n=n+p
o=o+p
C=F
goto q
}
q=l
goto b
i:J=1
K=b+J
L=K<<(uint(J)%32)
N=Fn11470(m,L,12)
a=m.M
X=m.ExcPending
if X!=0{goto s
}
O=L-1
*_i32(a,uint32(l1))=O
*_i32(a,uint32(l1)+8)=N
if K!=0{goto t
}
u:Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac==0{goto j
}
s:return
t:f=0
v:g=c+f*12
Y= *_i32(a,uint32(g))
if Y!=0{goto w
}
x:if f!=b{f=f+1
goto v
}
goto u
w:Z= *_i32(a,uint32(g)+4)
P=Z
y:Q=P&O
s=N+Q*12
aa= *_i32(a,uint32(s)+4)
if aa!=0{P=Q+1
goto y
}
ab= *_i32(a,uint32(g)+8)
*_i32(a,uint32(s)+8)=ab
S= *_i64(a,uint32(g))
*_i64(a,uint32(s))=S
goto x
k:ae= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=ae+1
goto l
}
func Fn3175(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var t,b,u,v,o,l,j,w,x,f,y,z,A,e,B,C int32
var D,n,p,E,k,F,G,H,I,c,J,K,L,N,O,P int32
var Q,R,q,d,S,T,U,g,V,W,X,h,i,Y,r,Z int32
var s int32
var aa,ab int64
t=m.G0
b=t-160
m.G0=b
if uint64(l2)<=2{goto d
}
e:m.G0=b+160
return
d:u= *_i32(a,uint32(l1))
v=127
*_u8(a,uint32(b)+31)=uint8(v)
o=0
*_i32(a,uint32(b)+24)=o
l=u-56
j= *_i32(a,uint32(l))
if j==o{goto f
}
n=b+31
p=b+24
E= *_i32(a,uint32(p))
if E<=0{goto g
}
c:c= *_i32(a,uint32(b)+24)
if 0<c{goto h
}
i:g= *_i32(a,uint32(l3))
V= *_i32(a,uint32(g)+24)
if V!=0{goto j
}
Fn13804(m,g+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(g)+16)=4
ab=int64(*_i32(a,uint32(b)+24))
*_i64(a,uint32(g)+8)=ab
k:h=int32(*_i8(a,uint32(b)+31))
i=Fn11462(m,(h+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
r=i+20
if h!=0{goto l
}
m:Z=0
*_u8(a,uint32(h+r))=uint8(Z)
s=i
n: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=s
goto e
f:Fn3176(m,l,27,8505469,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=26
*_u8(a,uint32(b)+32)=uint8(x)
f= *_i32(a,uint32(l3))
y= *_i32(a,uint32(f)+24)
if y!=0{goto o
}
Fn13804(m,f+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(f)+16)=4
*_i64(a,uint32(f)+8)=27
p:e=Fn11436(m)
a=m.M
B=m.ExcPending
if B==0{*_i32(a,uint32(e)+16)=1
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=0
*_u8(a,uint32(e)+21)=uint8(C)
D=int32(*_u8(a,uint32(b)+32))
*_u8(a,uint32(e)+20)=uint8(D)
s=e
goto n
}
a:return
o:Fn11616(m,f,27)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto p
g:k=int32(*_i8(a,uint32(j)+61))
if k<=0{goto q
}
G=int32(*_i8(a,uint32(n)))
if G<k{goto r
}
if k!=0{goto s
}
t:I=int32(*_u8(a,uint32(j)+61))
*_u8(a,uint32(n))=uint8(I)
goto c
q:F=0
*_u8(a,uint32(n))=uint8(F)
goto c
r: *_i32(a,uint32(p))=8
goto c
s:H= *_i32(a,uint32(j)+20)
base.MemoryCopy(m,b+32,H,k)
goto t
h:if uint32(c)<=31{goto u
}
if uint32(c+128)<=8{goto v
}
if uint32(c-65536)<=34{goto w
}
if uint32(c-65792)<=32{goto x
}
if uint32(c-66048)<=13{goto y
}
if uint32(c-66304)<=21{goto z
}
if uint32(c-66560)<=8{goto A
}
if c&-2==66816{goto B
}
q=9160398
C:d=q
b: *_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=base.I64_extend_i32_u(c)
Fn3176(m,l,c,8628445,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=1
*_u8(a,uint32(b)+31)=uint8(T)
U=26
*_u16(a,uint32(b)+32)=uint16(U)
goto i
u:J= *_i32(a,uint32(c<<2)+uint32(_consts[23]))
d=J
goto b
v:K= *_i32(a,uint32(c<<2)+uint32(_consts[24]))
d=K
goto b
w:L= *_i32(a,uint32(c<<2)+uint32(_consts[25]))
d=L
goto b
x:N= *_i32(a,uint32(c<<2)+uint32(_consts[26]))
d=N
goto b
y:O= *_i32(a,uint32(c<<2)+uint32(_consts[27]))
d=O
goto b
z:P= *_i32(a,uint32(c<<2)+uint32(_consts[28]))
d=P
goto b
A:Q= *_i32(a,uint32(c<<2)+uint32(_consts[29]))
d=Q
goto b
B:R= *_i32(a,uint32(c<<2)+uint32(_consts[30]))
q=R
goto C
j:aa=int64(*_i32(a,uint32(b)+24))
Fn11616(m,g,aa)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto k
l:base.MemoryCopy(m,r,b+32,h)
goto m
}
func Fn3230(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var o,b,e,p,q,r,s,t,u,v,w,x,d,y,z,A int32
var B,f,C,g,D,h,i,j,E,k,F,c int32
var l,n int64
_,_=q,z
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=0
if l2!=0{goto f
}
if l0!=0{goto g
}
l=l1+16
if 17<uint64(l){goto c
}
switch base.I32_wrap_i64(l)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
case 15:goto h
default:}
d=Fn34278(m,256)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d!=0{goto i
}
j:if l1!= -16{f=d
goto d
}
Fn32119(m,d,math.Float64frombits(uint64(0xfff0000000000000)),b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=d
d:C=1
*_u8(a,uint32(l7))=uint8(C)
*_i32(a,uint32(l5))=f
*_i64(a,uint32(l6))=l1
k:g= -1
n=l1+16
if 17<uint64(n){c=g
goto b
}
if int64(1)<<(uint(n)%64)&196609==0{c=g
goto b
}
D= *_i32(a,uint32(l5))
h=D
l:i= *_i32(a,uint32(b)+12)
if h!=0{goto e
}
if 0<i{goto e
}
*_i32(a,uint32(b)+12)=7
m:Fn3102(m,l4,1,8684441)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c= -1
b:m.G0=b+16
return c
e:if 0<i{goto m
}
c=0
goto b
g:j= *_i32(a,uint32(l0-8))
*_i32(a,uint32(l5))=j
if j==0{goto n
}
*_i64(a,uint32(l6))= -1
k=0
*_u8(a,uint32(l7))=uint8(k)
c=k
goto b
f:e=Fn34278(m,256)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e!=0{goto o
}
p:s=1
*_u8(a,uint32(l7))=uint8(s)
*_i32(a,uint32(l5))=e
*_i64(a,uint32(l6))=1
h=e
goto l
a:return 0
o:q=Fn32112(m,e,l3,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto p
h:u=Fn33573(m,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn31670(m,u,l3,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto d
c:Fn3102(m,l4,1,8520945)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto k
i:z=Fn32112(m,d,l3,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto j
n:Fn3102(m,l4,1,8521178)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= -1
goto b
}
func Fn3233(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,C,c,D,k,l,E,h,F,G,n,o,H,p,q,r int32
var s,I,d,t,i,J,K,u,L,N,O,e,P,Q,v,w int32
var R,x,y,S,T,U,z,b,V,W,A,B,X,f,Y,Z int32
var aa int32
var j,ab,ac int64
g=0
C=m.G0
c=C-16
m.G0=c
Fn3096(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto f
}
h=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto g
}
n=1
o=Fn11520(m,h,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if o!=0{d=o
goto d
}
p=9
q=4
r=h
s=n
h:Fn11503(m,p,s,0,q,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:m.G0=c+16
return
a:return
d:t= *_i32(a,uint32(l0)+16)
i=t-32
Fn3096(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(t-24))
if K==0{goto i
}
if k==1{goto j
}
e=l0- -64
j=Fn13638(m,e,c+11)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(c)+11))
if Q==1{goto k
}
if uint64(j-2147483648)<=18446744069414584319{goto l
}
A=base.I32_wrap_i64(j)
*_i32(a,uint32(c)+12)=A
B= *_i32(a,uint32(d)+16)
if j== -1{goto e
}
if uint32(A)<=uint32(B){goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
f:l=1
Fn11502(m,l,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=l
q=g
r=g
s=g
goto h
g:G= *_i32(a,uint32(h))
d=G
goto d
i:u=0
Fn13876(m,u,8656298,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
j:N= *_i32(a,uint32(d)+16)
Fn3232(m,i,d+20,N,0,1,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
k:v=int32(*_u8(a,uint32(e)+8))
if v==10{goto m
}
x=e
y=v
n:switch y&255-2{case 0:goto o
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
default:z=8793884
}
D:b=z
b: *_i32(a,uint32(c))=b
Fn11510(m,2,8753489,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
B:z=8787396
goto D
p:b=8879606
goto b
o:b=8905609
goto b
w:base.Wasm_trap_unreachable()
for{}
C:b=8524527
goto b
A:b=9023364
goto b
z:b=9017202
goto b
t:b=8423666
goto b
y:b=8952703
goto b
x:b=8952984
goto b
v:b=8987399
goto b
s:b=8850815
goto b
r:b=8524692
goto b
q:b=8482294
goto b
u:S= *_i32(a,uint32(x))
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(T)+4)
b=U+20
goto b
m:w= *_i32(a,uint32(e))
R=int32(*_u8(a,uint32(w)+16))
x=w+8
y=R
goto n
l: *(*int32)(unsafe.Add(a,_consts[31]))=1
Fn3097(m,0,9474557)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
e:Fn3232(m,i,d+20,B,c+12,1,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f= *_i32(a,uint32(e))
Y= *_i32(a,uint32(f)+24)
if Y!=0{goto E
}
Fn13804(m,f+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(f)+16)=4
ac=int64(*_i32(a,uint32(c)+12))
*_i64(a,uint32(f)+8)=ac
goto c
E:ab=int64(*_i32(a,uint32(c)+12))
Fn11616(m,f,ab)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
goto c
}
func Fn3336(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,c,p,q,r,d,s,t,e,u,v int32
var f,w,x,g,y,h,i,z,A,B,C,D int32
var E,F,G int64
j=m.G0
b=j-96
m.G0=b
Fn3096(m,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b- -64))=b+72
o= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+52)=o
if n==8{goto c
}
c=0
d: *_i32(a,uint32(b)+68)=c
*_i32(a,uint32(b)+60)=b+80
*_i32(a,uint32(b)+56)=b+88
*_i32(a,uint32(b)+48)=b+68
p=Fn11539(m,l,c,8794554,b+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
E= *_i64(a,uint32(b)+88)
if uint64(E-2147483648)<=18446744069414584319{goto e
}
F= *_i64(a,uint32(b)+80)
if uint64(F-2147483648)<=18446744069414584319{goto f
}
G= *_i64(a,uint32(b)+72)
if uint64(G-2147483648)<=18446744069414584319{goto g
}
x= *_i32(a,uint32(b)+68)
g= *_i32(a,uint32(x))
Fn3096(m,g-16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h= *_i32(a,uint32(g-8))
if h==0{goto h
}
A= *_i32(a,uint32(b)+88)
B= *_i32(a,uint32(b)+80)
C= *_i32(a,uint32(b)+72)
Fn31689(m,h,A,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+96
return
a:return
c:c=l0+16
goto d
e:r=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if r==8{goto i
}
d=2
j:Fn11511(m,d,9101494,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
i:d=1
goto j
f:t=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+16)=9223372034707292160
if t==8{goto k
}
e=3
l:Fn11511(m,e,9101494,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
k:e=2
goto l
g:v=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+32)=9223372034707292160
if v==8{goto m
}
f=4
n:Fn11511(m,f,9101494,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
m:f=3
goto n
h:i=0
Fn13876(m,i,8684739,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn3541(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,b,q,D,d,E,e,c,F,k,f,G,r,H,l,n int32
var s,t,u,g,v,h,w,I,o,i,x,J,p,K,L,N int32
var O,P,y,z,A,B,Q,R,S,T,j,U,V,W int32
var X,Y int64
_=V
C=m.G0
b=C-16
m.G0=b
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b))=0
q= *_i32(a,uint32(l0)+28)
if q&-2!=2{goto g
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[33]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto h
}
p=c
i:if p!=0{goto j
}
Fn11503(m,9,1,0,18,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+16
return
g:Fn11502(m,2,3)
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
c:U= *_i32(a,uint32(b)+12)
Y= *_i64(a,uint32(b))
V=Fn3540(m,o,U,Y,l1,j,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
k:j=0
goto c
j:S= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,S+20,0,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
d:y=1
if q==2{j=y
goto c
}
z=int32(*_u8(a,uint32(l0)+88))
if z==3{j=y
goto c
}
if z==2{goto k
}
A=l0+80
B=Fn11523(m,A,3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if B==2{goto l
}
j=base.B2i32(B!=0)
goto c
m:P= *_i32(a,uint32(i))
*_i32(a,uint32(b)+12)=P
goto d
n:L=Fn11533(m,i,b+12,b,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto d
}
Fn11503(m,9,2,0,28,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
h:k= *_i32(a,uint32(e))
if c==0{o=k
goto f
}
f= *_i32(a,uint32(k)+16)
if f==c{o=k
goto f
}
G=int32(*_u8(a,uint32(c)+16))
if G&1!=0{goto o
}
u=f
p:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==c)
if g==c{h=v
goto e
}
if g!=0{u=g
goto p
}
h=v
e:w=h
q:if w==0{goto r
}
I= *_i32(a,uint32(e))
o=I
f:i=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x==6{goto m
}
if x!=4{goto n
}
*_i32(a,uint32(b)+12)=0
X= *_i64(a,uint32(i))
*_i64(a,uint32(b))=X
goto d
r:J= *(*int32)(unsafe.Add(a,_consts[33]))
p=J
goto i
o:r= *_i32(a,uint32(f)+312)
if r==0{goto s
}
H= *_i32(a,uint32(f)+328)
l=H
n=r-1
t:s= *_i32(a,uint32(l))
t=base.B2i32(s==c)
if s==c{h=t
goto e
}
if n!=0{l=l+4
n=n-1
goto t
}
h=t
goto e
s:w=0
goto q
l:Fn11503(m,9,3,0,2,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn3718(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,t,u,v,w,f,h,x,y,e,i,z int32
var A,j,c,B,C,D,E,F,G,H,k,g,l,I,d,n int32
var o,J int32
_=G
p=m.G0
b=p-32
m.G0=b
q= *_i32(a,uint32(l0)+28)
r= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=r
s= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+12)=s
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
t=Fn11538(m,q,9241041,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto b
}
v= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(v))
f= *_i32(a,uint32(w-24))
if f==0{goto c
}
y= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(y))
i= *_i32(a,uint32(e-24))
if f!=0{goto d
}
Fn37790(m,9260851,9123493,44,8989121)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+32
return
a:return
c:h=0
Fn13876(m,h,9048938,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
e:if c==0{goto f
}
F= *(*int32)(unsafe.Add(a,_consts[35]))
G=Fn11547(m,l1,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=16
g= *_i32(a,uint32(e-k))
l=12
I= *_i32(a,uint32(e-l))
d= *_i32(a,uint32(l1))
n=8
o= *_i32(a,uint32(e-n))
*_i32(a,uint32(d-n))=o
*_i32(a,uint32(d-l))=I
*_i32(a,uint32(d-k))=g
if o&65280!=0{goto g
}
h: *_i32(a,uint32(d-24))=c
*_i32(a,uint32(d-20))=0
goto b
i:Fn37790(m,9260760,9123493,46,8989121)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn37790(m,9560263,9123493,45,8989121)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:z= *_i32(a,uint32(f))
A=int32(*_u16(a,uint32(z)+48))
if A!=2{goto j
}
if i==0{goto i
}
j=i
k:c= *_i32(a,uint32(j)+12)
if c!=0{goto l
}
m:goto e
l:B= *_i32(a,uint32(c)+4)
if B!=115{j=c
goto k
}
goto m
f: *_i32(a,uint32(l1)+8)=2
goto b
g:J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto h
}
func Fn4183(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,g,i,s,t,j,u,v,w,k,x,y,b,z int32
var A,B,C,D,E,l,F,G,H,n,I,J,c,K,L,N int32
var O,P,h,o,d,Q int32
var e,f int64
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
if l1!=l2{goto d
}
o=l1
e:d=o
a:Q=m.G0
m.G0=Q+32
return d
c:base.Wasm_trap_unreachable()
for{}
d:g=l1
f:i=int32(*_u8(a,uint32(g)))
if i!=0{goto g
}
C=int32(*_u8(a,uint32(l0)+128))
if C==1{goto h
}
O= *_i32(a,uint32(l0)+44)
Fn3912(m,O,g,45)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
i:h=g+1
if h!=l2{g=h
goto f
}
o=h
goto e
g:if i!=62{goto i
}
*_i32(a,uint32(l0))=3087
s=int32(*_u8(a,uint32(l0)+120))
if s&16==0{goto j
}
k:j= *_i32(a,uint32(l0)+32)
u=int32(*_u8(a,uint32(j)+44))
if u&1!=0{goto l
}
k=j
m:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
b=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,k,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto n
}
e=0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
B= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=B
d=g+1
goto a
j:Fn4163(m,l0)
a=m.M
t=m.ExcPending
if t==0{goto k
}
b:return 0
l:Fn4164(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l0)+32)
k=w
goto m
n:A= *_i32(a,uint32(l0)+124)
if A==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto a
}
d=l2
goto a
h:D=int32(*_u8(a,uint32(l0)+120))
if D&16==0{goto o
}
p:l= *_i32(a,uint32(l0)+32)
F=int32(*_u8(a,uint32(l)+44))
if F&1!=0{goto q
}
n=l
r:I= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(l0)+8)
c=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,l0,n,I)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto s
}
f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
N= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=N
d=l2
goto a
o:Fn4163(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto p
q:Fn4164(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l0)+32)
n=H
goto r
s:L= *_i32(a,uint32(l0)+124)
if L==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto a
}
d=l2
goto a
}
func Fn4230(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,k,l,n,o,p,c,q,r,f,g,d,s,e int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,h int32
if l1==l2{goto b
}
b=l1
c:i=int32(*_u8(a,uint32(b)))
switch i{case 0:goto d
default:case 9,10,12,13,32:goto e
case 47,62:goto f
case 61:goto g
}
h:x=int32(*_u8(a,uint32(l0)+120))
if x&16==0{goto i
}
j:z= *_i32(a,uint32(l0)+32)
A= *_i32(a,uint32(l0)+40)
B=Fn4150(m,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto k
}
*_i32(a,uint32(l0))=3158
D= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=D
E= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(E)+28)
*_i32(a,uint32(F))=b
return b
b:return l1
l: *_i32(a,uint32(l0)+124)=2
return l2
m:return l2
e:h=b+1
if h!=l2{b=h
goto c
}
goto m
d:w=int32(*_u8(a,uint32(l0)+128))
if w!=1{goto h
}
*_i32(a,uint32(l0))=3159
return b
f: *_i32(a,uint32(l0))=3159
return b
g:j=int32(*_u8(a,uint32(l0)+120))
if j&16==0{goto n
}
o:l= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(l0)+40)
o=Fn4150(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto p
}
c= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=c
q= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(q)+28)
*_i32(a,uint32(r))=b
f= *_i32(a,uint32(l0)+72)
if uint32(f)<uint32(c+1){goto q
}
e=c
r:t=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e))=uint8(t)
*_i32(a,uint32(l0)+68)=e+1
u= *_i32(a,uint32(l0)+44)
Fn3912(m,u,b,44)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0))=3158
return b+1
n:Fn4163(m,l0)
a=m.M
k=m.ExcPending
if k==0{goto o
}
a:return 0
p: *_i32(a,uint32(l0)+124)=2
return l2
q:g=f-c+4097
d=Fn4328(m,c,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+64)=d
if d==0{goto l
}
*_i32(a,uint32(l0)+68)=d
*_i32(a,uint32(l0)+72)=d+g
e=d
goto r
i:Fn4163(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto j
k: *_i32(a,uint32(l0)+124)=2
return l2
}
func Fn4363(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,v,j,c,f,k,w,l,n,x,y,o,z,A,B int32
var C,p,D,E,g,h,d,i,q,F,r,s,G,H,t,I int32
var J,K,L,u,N int32
var O,P,Q,R int64
_,_=A,J
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if e==0{g=b
goto b
}
if b==0{goto d
}
if 2<uint32(e){g=b
goto b
}
if uint32(b)<=2{goto e
}
Fn3790(m,l1+4,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0))
g=E
b: *_i32(a,uint32(l1))=g
h= *_i32(a,uint32(l0))
switch h{case 0,5:goto c
default:}
if uint32(h)<=2{goto f
}
if h==4{goto g
}
N= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=N
c:return 0
d:if uint32(e)<=2{goto h
}
i:j=0
*_i32(a,uint32(l1))=j
return j
h:Fn3790(m,l1+4,l2)
a=m.M
v=m.ExcPending
if v==0{goto i
}
a:return 0
e: *_i32(a,uint32(l1))=b
c=l1+4
f= *_i32(a,uint32(l0)+4)
if f==0{goto j
}
k= *_i32(a,uint32(c))
if k!=0{goto k
}
o=f
l:z= *_i32(a,uint32(l0)+8)
A=Fn3789(m,c,l2,o,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c))
if C!=0{goto m
}
p=2
n:return p
j:O= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(c))=O
return 0
k:w= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l0)+8)
if uint32(l)<=uint32(w){goto o
}
Fn3790(m,c,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+4)
o=y
goto l
o:n=l+1
if n!=0{goto p
}
q:return 0
p:base.MemoryCopy(m,k,f,n)
goto q
m:p=0
goto n
f:d=l1+4
i= *_i32(a,uint32(l0)+4)
if i==0{goto r
}
q= *_i32(a,uint32(d))
if q!=0{goto s
}
t=i
t:I= *_i32(a,uint32(l0)+8)
J=Fn3789(m,d,l2,t,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(d))
if L!=0{goto u
}
u=2
v:return u
r:P= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(d))=P
return 0
s:F= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(l0)+8)
if uint32(r)<=uint32(F){goto w
}
Fn3790(m,d,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+4)
t=H
goto t
w:s=r+1
if s==0{goto c
}
base.MemoryCopy(m,q,i,s)
return 0
u:u=0
goto v
g:Q= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(l1)+12)=Q
R= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l1)+4)=R
return 0
}
func Fn4406(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,h,i,j,A,d,k,l,n,B,o,p,C,q,r int32
var s,t,D,E,e,c,F,u,G,H,f,v,I,J,K,w int32
var L,N,g,O,P,Q,x,R,S,T,y,U,V int32
z=m.G0
b=z-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if 2<=uint32(h){goto h
}
if h==0{goto d
}
d=l0+48
k=0
l=int32(*_u8(a,uint32(l0)+56))
if l==6{goto i
}
n=0
switch l-1{case 0:e=n
c=k
goto c
default:case 6:goto j
}
o=1
p=Fn11520(m,d,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p!=0{g=p
goto e
}
q=9
r=o
s=d
t=27
k:Fn11503(m,q,r,0,t,s)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
f:x= *_i32(a,uint32(b)+8)
if x==0{goto l
}
y= *(*int32)(unsafe.Add(a,_consts[36]))
if y!=0{goto m
}
g: *(*int32)(unsafe.Add(a,_consts[37]))=x
V= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[36]))=V
*_i32(a,uint32(l1)+8)=3
goto b
e:O= *_i32(a,uint32(g)+16)
P=Fn4408(m,g+20,O,b+12,b+8,0,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
goto f
n:if c==0{g=e
goto e
}
L=Fn4407(m,c,b+12,b+8,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!= -1{goto f
}
goto b
d:F= *(*int32)(unsafe.Add(a,_consts[36]))
u= *(*int32)(unsafe.Add(a,_consts[37]))
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
if u==0{goto b
}
f=F
v=u
o:I= *_i32(a,uint32(f))
J= *_i32(a,uint32(I)+4)
Fn11571(m,l1,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w=v-1
if w!=0{f=f+4
v=w
goto o
}
goto b
c:if e|c!=0{goto n
}
goto d
i:E= *_i32(a,uint32(d))
e=E
c=k
goto c
h:i=1
j=0
Fn11502(m,j,i)
a=m.M
A=m.ExcPending
if A==0{q=i
r=j
s=0
t=0
goto k
}
a:return
j:B= *_i32(a,uint32(d))
e=n
c=B
goto c
l:R= *_i32(a,uint32(b)+12)
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn11511(m,1,8856889,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
m:Fn11415(m,y)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto g
goto g
}
func Fn4938(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,r,s,f,t,u,v,d,e,w,x,y int32
var z,A,B,C,c,g,D,E,F,h,G,H,I,J,K,L int32
var N,i,O,P,Q,R,S,j,T,U,V,W,X,k,Y,Z int32
var aa,ab,ac,l,ad,ae,af,ag,ah int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
b=p-80
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+75
if r==8{goto e
}
f=0
f:t=Fn11539(m,q,f,9140414,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(v))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
z= *_i32(a,uint32(e)+8)
if uint32(z)<=1{goto h
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
if g==0{goto i
}
h= *_i32(a,uint32(g))
G=int32(*_u8(a,uint32(b)+75))
H= *_i32(a,uint32(h)+864)
I= *_i32(a,uint32(H)+192)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,h,G)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto j
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
d:base.Wasm_trap_unreachable()
for{}
e:f=l0+16
goto f
a:return
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:D= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
j:L=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if L&1==0{goto c
}
N= *_i32(a,uint32(c))
i= *_i32(a,uint32(N))
O= *_i32(a,uint32(i)+864)
P= *_i32(a,uint32(O)+68)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto c
}
S= *_i32(a,uint32(c))
j= *_i32(a,uint32(S))
T= *_i32(a,uint32(j)+864)
U= *_i32(a,uint32(T)+76)
V=m.T0[U].(func(*base.Module,int32)int32)(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(c))
k= *_i32(a,uint32(X))
Y= *_i32(a,uint32(k)+864)
Z= *_i32(a,uint32(Y)+68)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c))
l= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(l)+864)
ae= *_i32(a,uint32(ad)+72)
af=m.T0[ae].(func(*base.Module,int32)int32)(m,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn5089(m,V,aa,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var y,e,i,b,f,d,j,z,A,g,B,l,n,C,D,k int32
var o,p,E,h,F,q,r,s,t,c int32
var u,G,v,H,w,I,x,J int64
y=m.G0
e=y-32
if l1==0{goto c
}
i=l0+l1<<5
b=l0
f=l0+32
d:d= *_i32(a,uint32(b))
j= *_i32(a,uint32(d)+8)
if j==0{goto a
}
z=int32(*_u8(a,uint32(d)+16))
if z&8==0{goto a
}
A=int32(*_u8(a,uint32(j)))
if A!=2{goto a
}
g=f
f:if uint32(i)<=uint32(g){goto a
}
B= *_i32(a,uint32(g))
l=g+32
if j!=B{g=l
goto f
}
c=l-32
g:u= *_i64(a,uint32(b)+24)
G= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=G
v= *_i64(a,uint32(b)+16)
H= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=H
w= *_i64(a,uint32(b)+8)
I= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=I
x= *_i64(a,uint32(b))
J= *_i64(a,uint32(c))
*_i64(a,uint32(b))=J
*_i64(a,uint32(c)+24)=u
*_i64(a,uint32(c)+16)=v
*_i64(a,uint32(c)+8)=w
*_i64(a,uint32(c))=x
*_i64(a,uint32(e)+24)=u
*_i64(a,uint32(e)+16)=v
*_i64(a,uint32(e)+8)=w
*_i64(a,uint32(e))=x
goto d
c:return
a:n= *_i32(a,uint32(d)+312)
if n==0{goto b
}
C=int32(*_u8(a,uint32(d)+16))
if C&8==0{goto b
}
D= *_i32(a,uint32(d)+328)
k=0
h:o=2
p= *_i32(a,uint32(D+k<<(uint(o)%32)))
E=int32(*_u8(a,uint32(p)))
if E!=o{goto e
}
h=f
i:if uint32(i)<=uint32(h){goto e
}
F= *_i32(a,uint32(h))
q=h+32
if p!=F{h=q
goto i
}
c=q-32
goto g
b:s=32
t=b+s
if uint32(t)<uint32(i){b=t
f=f+s
goto d
}
goto c
e:r=k+1
if r!=n{k=r
goto h
}
goto b
goto b
}
func Fn5314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var az,aA,aB,c,aC,d,aD,b,R,aE,aF,aG,s,aH,S,t int32
var T,h,i,U,aI,aJ,V,u,W,v,w,aK,x,aL,X,y int32
var Y,j,k,Z,aM,aN,aa,z,ab,A,B,ac,ad,ae,af,ag int32
var C,f,D,g,ah,E,ai,aj,l,n,ak,al,aO,am,an,F int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,e,G,aZ,ao,H,ap int32
var o,p,aq,a0,a1,ar,I,as,J,K,a2,at,au,a3,a4,a5 int32
var a6,a7,a8,q,L,N,a9,r,ba,bb,bc int32
var av,bd,be,O,bf,aw,bg,bh,P,bi,ax,ay,bj,bk,Q,bl int64
_,_,_,_,_,_,_,_,_=aG,aK,aS,aU,aW,aY,bd,bg,bj
az=m.G0
aA=m.G4
if az-aA<65536{goto p
}
aB=m.G0
c=aB-16
m.G0=c
aC= *(*int32)(unsafe.Add(a,_consts[40]))
d=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if d==0{goto b
}
b= *_i32(a,uint32(d)+104)
if b==0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[41]))
if R==0{goto c
}
aE= *_i32(a,uint32(b)+16)
aF= *_i32(a,uint32(R)+16)
if uint32(aE)<uint32(aF){goto b
}
aG=27990720
av= *_i64(a,uint32(b)+8)
if av==0{goto q
}
O=av
r:s= *(*int32)(unsafe.Add(a,_consts[42]))
aH= *(*int32)(unsafe.Add(a,_consts[43]))
S= *_i32(a,uint32(s+(aH|base.I32_wrap_i64(O))<<2))
if S== -1{goto s
}
t=S+s
T= *_i32(a,uint32(t)+24)
if T==b{v=t
goto h
}
h=t
i=T
t:bf= *_i64(a,uint32(h)+16)
if bf!=O{goto d
}
if i==0{goto d
}
U= *_i32(a,uint32(i)+16)
aI= *_i32(a,uint32(b)+16)
if U!=aI{goto d
}
aJ=Fn37983(m,i+20,b+20,U)
a=m.M
if aJ==0{v=h
goto h
}
d:V= *_i32(a,uint32(h)+12)
if V== -1{goto u
}
u=V+s
W= *_i32(a,uint32(u)+24)
if W!=b{h=u
i=W
goto t
}
v=u
h:w=v
i:if w!=0{goto c
}
aK=27990664
aw= *_i64(a,uint32(b)+8)
if aw==0{goto v
}
P=aw
w:x= *(*int32)(unsafe.Add(a,_consts[44]))
aL= *(*int32)(unsafe.Add(a,_consts[45]))
X= *_i32(a,uint32(x+(aL|base.I32_wrap_i64(P))<<2))
if X== -1{goto x
}
y=X+x
Y= *_i32(a,uint32(y)+24)
if Y==b{A=y
goto j
}
j=y
k=Y
y:bi= *_i64(a,uint32(j)+16)
if bi!=P{goto e
}
if k==0{goto e
}
Z= *_i32(a,uint32(k)+16)
aM= *_i32(a,uint32(b)+16)
if Z!=aM{goto e
}
aN=Fn37983(m,k+20,b+20,Z)
a=m.M
if aN==0{A=j
goto j
}
e:aa= *_i32(a,uint32(j)+12)
if aa== -1{goto z
}
z=aa+x
ab= *_i32(a,uint32(z)+24)
if ab!=b{j=z
k=ab
goto y
}
A=z
j:B=A
k:if B!=0{goto b
}
ac=20
ad= *(*int32)(unsafe.Add(a,_consts[41]))
ae=ad+ac
af= *_i32(a,uint32(ad)+16)
if af==0{goto A
}
ag=int32(*_u8(a,uint32(b+ac)))
if ag==0{goto B
}
C=b+21
f=ae
D=af-1
g=ag
C:ah=int32(*_u8(a,uint32(f)))
if g!=ah{l=f
n=g
goto f
}
if ah==0{l=f
n=g
goto f
}
if D==0{l=f
n=g
goto f
}
E=1
ai=f+E
aj=int32(*_u8(a,uint32(C)))
if aj!=0{C=C+E
f=ai
D=D-E
g=aj
goto C
}
l=ai
n=0
f:ak=l
al=n
D:aO=int32(*_u8(a,uint32(ak)))
am=al-aO
E:if am==0{goto F
}
aU=Fn13298(m,27990664,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
b:m.G0=c+16
return d
p:base.Wasm_trap_unreachable()
for{}
a:return 0
c:aY=27990608
e= *_i32(a,uint32(d)+104)
ay= *_i64(a,uint32(e)+8)
if ay==0{goto G
}
Q=ay
H:G= *(*int32)(unsafe.Add(a,_consts[46]))
aZ= *(*int32)(unsafe.Add(a,_consts[47]))
ao= *_i32(a,uint32(G+(aZ|base.I32_wrap_i64(Q))<<2))
if ao== -1{goto I
}
H=ao+G
ap= *_i32(a,uint32(H)+24)
if ap==e{J=H
goto l
}
o=H
p=ap
J:bl= *_i64(a,uint32(o)+16)
if bl!=Q{goto g
}
if p==0{goto g
}
aq= *_i32(a,uint32(p)+16)
a0= *_i32(a,uint32(e)+16)
if aq!=a0{goto g
}
a1=Fn37983(m,p+20,e+20,aq)
a=m.M
if a1==0{J=o
goto l
}
g:ar= *_i32(a,uint32(o)+12)
if ar== -1{goto K
}
I=ar+G
as= *_i32(a,uint32(I)+24)
if as!=e{o=I
p=as
goto J
}
J=I
l:K=J
m:if K!=0{goto b
}
a2= *_i32(a,uint32(d)+104)
*_i32(a,uint32(c)+8)=13
at=0
*_i32(a,uint32(c))=at
au=Fn13284(m,27990608,a2,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if au!=0{goto L
}
L=at
M:N= *_i32(a,uint32(d)+84)
if N!=0{goto N
}
O:r= *_i32(a,uint32(d)+76)
if r==0{goto n
}
ba=int32(*_u8(a,uint32(r)+4))
if ba&64!=0{goto n
}
bb= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bb+1
n:bc= *_i32(a,uint32(L)+4)
*_i32(a,uint32(L)+4)=bc& -67108865
goto b
q:bd=Fn13772(m,b)
a=m.M
be= *_i64(a,uint32(b)+8)
O=be
goto r
s:w=0
goto i
u:w=0
goto i
v:bg=Fn13772(m,b)
a=m.M
bh= *_i64(a,uint32(b)+8)
P=bh
goto w
x:B=0
goto k
z:B=0
goto k
o:aW=Fn13298(m,27990720,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
A:am=0
goto E
B:ak=ae
al=0
goto D
F:an= *(*int32)(unsafe.Add(a,_consts[48]))
if an==0{goto o
}
F=0
*_i32(a,uint32(c)+8)=F
ax=0
Fn697(m,an,b,c,F,F,ax,ax)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn13668(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto o
}
aS=Fn13298(m,27990664,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
G:bj=Fn13772(m,e)
a=m.M
bk= *_i64(a,uint32(e)+8)
Q=bk
goto H
I:K=0
goto m
K:K=0
goto m
L:a4=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if a4&128!=0{goto P
}
a7=Fn11446(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
q=a7
Q: *_i32(a,uint32(au))=q
base.MemoryCopy(m,q,d,int32(156))
L=q
goto M
P:a5=Fn11413(m,156)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
q=a5
goto Q
N:a9= *_i32(a,uint32(N))
*_i32(a,uint32(N))=a9+1
goto O
}
func Fn5397(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,b,i,v,j,w,e,x,k,y,z,l,n,o,p int32
var A,c,f,q,B,C,D,d,r,E,F,s,G,g,H,I int32
var J,K,L,N,O,P,Q,t,R,S int32
var T,U,V,W int64
h=0
u=m.G0
b=u-16
m.G0=b
i=1
v= *_i32(a,uint32(l0)+28)
if v!=i{goto d
}
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto e
}
k=1
y=Fn11526(m,e,b+8,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
l=e
n=k
o=9
f:p=0
Fn11503(m,o,n,p,p,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+16
return
c:c= *_i32(a,uint32(l0)+16)
f=c-32
q= *_i32(a,uint32(f))
if q==0{goto g
}
d=c-96
r= *_i32(a,uint32(d))
E= *_i32(a,uint32(r)+28)
if E==0{goto h
}
g=c-88
H=int32(*(*uint16)(unsafe.Add(a,_consts[50])))
*_u16(a,uint32(g)+4)=uint16(H)
I= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(g))=I
V= *_i64(a,uint32(b)+8)
J= *_i32(a,uint32(r)+28)
K=m.T0[J].(func(*base.Module,int32,int64,int32)int32)(m,d,V,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
switch K+1{case 0:goto i
case 1:goto j
default:goto b
}
d:j=1
Fn11502(m,j,j)
a=m.M
w=m.ExcPending
if w==0{l=h
n=h
o=i
goto f
}
a:return
e:T= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=T
goto c
g:B= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b))=C+20
Fn13876(m,0,9022203,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:U= *_i64(a,uint32(b)+8)
if U==20{goto k
}
Fn5342(m,q,d,9424061,8584570)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:F=int32(*_u16(a,uint32(c-82)))
if F&12!=0{goto l
}
s=3
m: *_i32(a,uint32(l1)+8)=s
goto b
l:s=2
goto m
j:W= *_i64(a,uint32(b)+8)
if W==20{goto n
}
R= *_i32(a,uint32(f))
Fn5342(m,R,d,9424061,8887154)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:N=Fn37990(m,g,9432357)
a=m.M
if N!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
o:O= *_i32(a,uint32(f))
Fn5343(m,O,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto p
n:Q=int32(*_u16(a,uint32(c-82)))
if Q&12!=0{goto q
}
t=3
r: *_i32(a,uint32(l1)+8)=t
goto b
q:t=2
goto r
}
func Fn5529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,h,e,i,b,d,j,k,l,n,f,o,p,q,r,s int32
var g,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
c= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(c))
e=Fn23098(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c)+12)=e
if l1!=0{goto e
}
b=l0+32
f:if e!=0{goto g
}
u=int32(*(*uint16)(unsafe.Add(a,_consts[50])))
*_u16(a,uint32(b)+4)=uint16(u)
v= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b))=v
return
a:return
e:b=l1+8
goto f
b:I= *_i32(a,uint32(l0))
if I==0{goto h
}
c:return
i:G=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(b)+4)=uint16(G)
H= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b))=H
goto b
j:E=int32(*(*uint16)(unsafe.Add(a,_consts[54])))
*_u16(a,uint32(b)+4)=uint16(E)
F= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b))=F
goto b
k:C=int32(*(*uint16)(unsafe.Add(a,_consts[56])))
*_u16(a,uint32(b)+4)=uint16(C)
D= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b))=D
goto b
l:A=int32(*(*uint16)(unsafe.Add(a,_consts[58])))
*_u16(a,uint32(b)+4)=uint16(A)
B= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b))=B
goto b
m:y=int32(*(*uint16)(unsafe.Add(a,_consts[60])))
*_u16(a,uint32(b)+4)=uint16(y)
z= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(b))=z
goto b
n:w=int32(*(*uint16)(unsafe.Add(a,_consts[62])))
*_u16(a,uint32(b)+4)=uint16(w)
x= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(b))=x
goto b
g:d= *_i32(a,uint32(c)+16)
if d==0{goto d
}
j=int32(*_u8(a,uint32(l0)+16))
if j&1!=0{goto o
}
Fn11415(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:l=int32(*_u8(a,uint32(l0)+16))
n= *_i32(a,uint32(c))
f=Fn22924(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if l&1!=0{goto p
}
r=Fn11471(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
q: *_i32(a,uint32(c)+16)=g
t= *_i32(a,uint32(c)+12)
switch t-9{case 0:goto m
default:goto i
case 3:goto n
case 9:goto k
case 10:goto j
case 13:goto l
}
o:Fn38023(m,d)
a=m.M
goto d
p:p=Fn11493(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto q
h:J= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(c)+16)
Fn5340(m,J,K,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
goto c
}
func Fn5765(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,E,F,G,p,H,I,e,i,J,K,L,q,N,O int32
var P,Q,R,S,r,T,U,V,W,s,t,c,j,X,u,k int32
var v,f,g,w,Y,Z,x,l,y,n,h,z,A,aa,ab,ac int32
var ad,ae,B,af,ag,ah,ai,aj,C,ak,al,am,an,ao int32
var D,ap,aq,o,ar int64
_,_,_,_,_,_,_=K,P,V,ac,ai,al,ap
d=m.G0
b=d+ -64
m.G0=b
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=d+ -4
F=Fn11538(m,E,9240643,d+-16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto b
}
p= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(p)+20)
I= *_i32(a,uint32(H))
e=p-I
i= *_i32(a,uint32(e))
if i==0{goto h
}
q=int32(*_u16(a,uint32(i)+268))
N=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if N!=1{goto d
}
if q&128!=0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[65]))
P=Fn11991(m,O,0,8407940,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b- -64
return
a:return
h:J= *(*int32)(unsafe.Add(a,_consts[66]))
K=Fn11991(m,J,0,8520894,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
d:if q&256==0{s=i
goto e
}
R=Fn5895(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
r= *_i32(a,uint32(e))
if R!= -1{s=r
goto e
}
T= *_i32(a,uint32(r))
*_i32(a,uint32(b)+32)=T
U= *(*int32)(unsafe.Add(a,_consts[67]))
V=Fn11991(m,U,0,8889906,d+-32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
e:t=s+40
c= *_i32(a,uint32(b)+60)
D= *_i64(a,uint32(c)+8)
if D==0{goto i
}
o=D
j:j= *_i32(a,uint32(t)+16)
X= *_i32(a,uint32(t)+12)
u= *_i32(a,uint32(j+(X|base.I32_wrap_i64(o))<<2))
if u== -1{goto k
}
k=u+j
v= *_i32(a,uint32(k)+24)
if v==c{n=k
goto f
}
f=k
g=v
l:ar= *_i64(a,uint32(f)+16)
if ar!=o{goto c
}
if g==0{goto c
}
w= *_i32(a,uint32(g)+16)
Y= *_i32(a,uint32(c)+16)
if w!=Y{goto c
}
Z=Fn37983(m,g+20,c+20,w)
a=m.M
if Z==0{n=f
goto f
}
c:x= *_i32(a,uint32(f)+12)
if x== -1{goto m
}
l=x+j
y= *_i32(a,uint32(l)+24)
if y!=c{f=l
g=y
goto l
}
n=l
f:h=n
g:if h!=0{goto n
}
aa= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=aa
ab= *(*int32)(unsafe.Add(a,_consts[66]))
ac=Fn11991(m,ab,0,9036288,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
o:ae=A|6
*_u16(a,uint32(z)+122)=uint16(ae)
B= *_i32(a,uint32(e))
af=int32(*_u16(a,uint32(B)+268))
ag=af|2
*_u16(a,uint32(B)+268)=uint16(ag)
ah= *_i32(a,uint32(e))
ai=Fn5833(m,ah,d+-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
C= *_i32(a,uint32(b)+56)
if C!=0{goto p
}
*_i32(a,uint32(l1)+8)=3
goto b
i:ap=Fn13772(m,c)
a=m.M
aq= *_i64(a,uint32(c)+8)
o=aq
goto j
k:h=0
goto g
m:h=0
goto g
n:z= *_i32(a,uint32(h))
A=int32(*_u16(a,uint32(z)+122))
if A&4==0{goto o
}
*_i32(a,uint32(l1)+8)=3
goto b
p: *_i32(a,uint32(b)+16)=C
ak= *(*int32)(unsafe.Add(a,_consts[67]))
al=Fn11991(m,ak,0,8635152,d+-48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+56)
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
goto b
}
func Fn5986(m*base.Module,l0 int32,l1 int64,l2 int64)int64{a:=m.M
var g,A,B,C,c,D,f,o,E,b,p,q,r,s,h,F int32
var G,H,e,I,t,i,J,u,j,v,w,k,K,L,N,l int32
var O,x,y,P,Q,R,d int32
var n,S,T,U,V,W,z int64
g=0
A=m.G0
B=m.G4
if A-B<65536{goto d
}
C=m.G0
c=C-16
m.G0=c
n=l2-l1
if 4294967296<=uint64(n){goto e
}
U= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+8)=U
f=base.I32_wrap_i64(n)
o=0
E=m.G0
b=E-32
m.G0=b
p=c+8
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(p))
s=o
h=o
f:F= *_i32(a,uint32(r)+4)
m.T0[F].(func(*base.Module,int32,int32))(m,b+16,q)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *(*int32)(unsafe.Add(a,_consts[21]))
if H!=0{d=g
goto a
}
V= *_i64(a,uint32(b)+16)
e=int32(int64(base.I32_wrap_i64(V)<<(uint(h<<3)%32))|int64(s))
I= *_i32(a,uint32(b)+24)
t=I+h
if uint32(t)<4{s=e
h=t
goto f
}
if f== -1{goto g
}
i=f+1
if i&f==0{goto h
}
J=base.I32_rem_u_s(int32(-1),i)
u= -2-J
if uint32(e)<=uint32(u){y=e
goto c
}
j=1
i:v=0
w=v
k=v
j:K= *_i32(a,uint32(r)+4)
m.T0[K].(func(*base.Module,int32,int32))(m,b+16,q)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[21]))
if N!=0{d=g
goto a
}
W= *_i64(a,uint32(b)+16)
l=int32(int64(base.I32_wrap_i64(W)<<(uint(k<<3)%32))|int64(w))
O= *_i32(a,uint32(b)+24)
x=O+k
if uint32(x)<4{w=l
k=x
goto j
}
if uint32(l)<=uint32(u){y=l
goto c
}
if j!=50{j=j+1
goto i
}
*_i32(a,uint32(b))=50
Q= *(*int32)(unsafe.Add(a,_consts[68]))
Fn13876(m,Q,8534374,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d=g
a:m.G0=b+32
z=l1+base.I64_extend_i32_u(d)
k:m.G0=c+16
return z
d:base.Wasm_trap_unreachable()
for{}
e:S= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=S
T=Fn5982(m,c,n)
a=m.M
D=m.ExcPending
if D==0{z=T+l1
goto k
}
b:return 0
g:d=e
goto a
h:d=e&f
goto a
c:P=base.I32_rem_u_s(y,i)
d=P
goto a
}
func Fn6435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,z,b,A,n,B,g,C,D,o,p,E,q,r,F,h int32
var i,j,k,G,d,s,t,H,I,J,K,L,N,u,O,P int32
var e,v,w,c,Q,R,S,T,x,U,V,W,y,X,Y,l int32
var Z int64
f=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+8)=f
*_i64(a,uint32(b))=0
A= *_i32(a,uint32(l0)+28)
if A!=2{goto f
}
g=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto g
}
o=1
p=Fn11520(m,g,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{q=p
goto c
}
h=g
i=4
j=o
k=9
d:Fn11503(m,k,j,0,i,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l= -1
e:m.G0=b+16
return l
h:d= *_i32(a,uint32(r))
s= *_i32(a,uint32(d)+24)
if s==0{goto i
}
I=Fn37997(m,l2)
a=m.M
Fn6483(m,b,s+3,l2,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn6526(m,b,q,l1,l5)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn6484(m,b,9221794,6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Z=int64(*_u32(a,uint32(d)+24))
Fn6521(m,b,Z)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u= *_i32(a,uint32(d)+20)
if u!=0{goto j
}
k:X= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=X
Y= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=Y
l=0
goto e
f:n=2
Fn11502(m,n,n)
a=m.M
B=m.ExcPending
if B==0{h=f
i=f
j=f
k=1
goto d
}
a:return 0
c:r=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==7{goto h
}
h=r
i=6
j=2
k=9
goto d
g:D= *_i32(a,uint32(g))
q=D
goto c
i:t=0
Fn10898(m,t,2,9014891,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l= -1
goto e
j:O= *_i32(a,uint32(d)+8)
P= *_i32(a,uint32(d)+16)
e=P
v=u
l:w=int32(*_u8(a,uint32(e+8)))
if w!=6{goto m
}
V= *_i32(a,uint32(e))
Fn6524(m,b,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:y=v-1
if y!=0{e=e+(32-O<<2&16)
v=y
goto l
}
goto k
m:if w==0{goto b
}
c=Fn13655(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn6524(m,b,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto b
}
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{goto b
}
T= *_i32(a,uint32(c))
x=T-1
*_i32(a,uint32(c))=x
if x!=0{goto b
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn6451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,r,i,s,t,u,g,j,v,w,x,y,z,A,B int32
var k,C,D,l,e,n,E,F,f,G,H,d,I,J,o,K int32
var p,L,q,N,O,h int32
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=0
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -36
*_i32(a,uint32(b)+12)=c+ -32
*_i32(a,uint32(b)+8)=c+ -24
*_i32(a,uint32(b)+4)=c+ -28
*_i32(a,uint32(b))=c+ -20
i= -1
s=Fn11538(m,r,9149115,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{h=i
goto c
}
u= *_i32(a,uint32(b)+28)
g= *_i32(a,uint32(u))
j= *_i32(a,uint32(g)+24)
if j<=0{h=i
goto c
}
Fn6483(m,c+-16,j+2,9268879,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+44)
x= *_i32(a,uint32(b)+36)
Fn6525(m,c+-16,w,x,l1,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+40)
A= *_i32(a,uint32(b)+32)
Fn6484(m,c+-16,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k= *_i32(a,uint32(g)+20)
if k!=0{goto e
}
f:N= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l2))=N
O= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l3))=O
h=0
c:m.G0=b- -64
return h
a:return 0
e:C= *_i32(a,uint32(g)+8)
D= *_i32(a,uint32(g)+16)
l=k
e=D
g:n=int32(*_u8(a,uint32(e+8)))
if n!=6{goto h
}
f= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{d=f
goto d
}
H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
d=f
d:I= *_i32(a,uint32(d)+16)
Fn6484(m,c+-16,d+20,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o= *_i32(a,uint32(d)+4)
if o&64!=0{goto b
}
K= *_i32(a,uint32(d))
p=K-1
*_i32(a,uint32(d))=p
if p!=0{goto b
}
if o&128!=0{goto i
}
Fn11415(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:q=l-1
if q!=0{l=q
e=e+(32-C<<2&16)
goto g
}
goto f
h:if n==0{goto b
}
E=Fn13655(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=E
goto d
i:Fn38023(m,d)
a=m.M
goto b
}
func Fn6501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,G,b,H,I,c,p,g,f,q,J,r,K,h,L,s int32
var N,O,j,i,k,t,u,v,P,w,x,y,z,A,l,B int32
var C,D,E,Q,F,n,o,R,S,T,U,V,W,X,Y,d int32
_=X
e=0
G=m.G0
b=G-4112
m.G0=b
*_i32(a,uint32(l1))=e
H=Fn6487(m,l0,b+16,4095,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<0{d=e
goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{d=e
goto b
}
p=int32(*_u8(a,uint32(b)+16))
switch p-36{case 0:goto h
default:case 6:goto i
case 7,22:goto d
case 9:goto j
}
k: *_i32(a,uint32(b))=base.I32_extend8_s(p)
W= *(*int32)(unsafe.Add(a,_consts[69]))
X=Fn11991(m,W,0,9758099,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=e
b:m.G0=b+4112
return d
a:return 0
e: *_i32(a,uint32(l1))=c
U=Fn11472(m,b+16,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=U
goto b
d:if uint32(c)<2{goto k
}
goto e
i:if uint32(c)<3{goto d
}
T=int32(*_u16(a,uint32(b)+17))
if T!=12589{goto e
}
d=e
goto b
h:j=b+16|1
f:i=j+1
k=int32(*_i8(a,uint32(j)))
t=k&255
if t==32{j=i
goto f
}
if 4294967290<uint32(k-14){j=i
goto f
}
u=1
switch t-43{case 0:v=u
goto g
default:case 2:goto l
}
w=i-1
x=k
y=u
m:z=0
A=x-48
if uint32(A)<=9{goto n
}
n=z
o:if y!=0{goto p
}
o=n
q: *_i32(a,uint32(l1))=o
R=Fn6495(m,l0,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=R
goto b
j:g=c-1
f= *_i32(a,uint32(l0)+176)
if f!=0{goto r
}
s:if 0<g{goto t
}
u:Fn6512(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=e
goto b
r:q= *_i32(a,uint32(f)+4)
if q&64!=0{goto c
}
J= *_i32(a,uint32(f))
r=J-1
*_i32(a,uint32(f))=r
if r!=0{goto c
}
if q&128!=0{goto v
}
Fn11415(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c: *_i32(a,uint32(l0)+176)=0
goto s
v:Fn38023(m,f)
a=m.M
goto c
t:h=Fn11462(m,(c+27)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
s=h+20
if g!=0{goto w
}
x: *_i32(a,uint32(l0)+176)=h
N=0
*_u8(a,uint32(g+s))=uint8(N)
goto u
w:base.MemoryCopy(m,s,b+16|1,g)
goto x
g:P=int32(*_i8(a,uint32(i)))
w=i
x=P
y=v
goto m
l:v=0
goto g
n:l=w+1
B=A
C=z
y:D=10
E=C*D-B
Q=int32(*_i8(a,uint32(l)))
F=Q-48
if uint32(F)<uint32(D){l=l+1
B=F
C=E
goto y
}
n=E
goto o
p:o=0-n
goto q
}
func Fn6687(m*base.Module,l0 int32,l1 int32,l2 float64,l3 float64,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var o,b,e,p,q,r,s,t,u,v,w,x,y,z,A,B int32
var i,C,D,f,j,E,F,h,G,k,H,I,c,J,K,L int32
var N,O,P,g,d,l,Q,n,R,S,T int32
var U int64
_=s
o=m.G0
b=o-16
m.G0=b
e=Fn7030(m,l2,l3,l1,b+12,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto g
}
if l5==0{goto c
}
u= *_i32(a,uint32(l5)+16)
if u==0{goto c
}
v=int32(*_u8(a,uint32(l5)+4))
if v&64==0{goto h
}
i:x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+16)=l5
c:if l6==0{goto d
}
y= *_i32(a,uint32(l6)+16)
if y==0{goto d
}
z=int32(*_u8(a,uint32(l6)+4))
if z&64==0{goto j
}
k:B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+20)=l6
d:i= *_i32(a,uint32(l0))
if l7!=0{goto l
}
f=i
m: *_f64(a,uint32(f)+32)=l3
*_f64(a,uint32(f)+24)=l2
j=0
*_u8(a,uint32(f)+92)=uint8(base.B2i32(l4!=j))
*_i64(a,uint32(l0)+8)=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(l2,l3),float64(1000)))
U=Fn13411(m,8534623,26)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if U!=1{c=j
goto e
}
F= *_i32(a,uint32(b)+12)
h=Fn7031(m,e,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=Fn7034(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k==0{c=h
goto e
}
Fn6969(m,l0,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=h
f:if g==0{goto b
}
d=g
n:l= *_i32(a,uint32(d)+4)
if l&64!=0{goto b
}
Q= *_i32(a,uint32(d))
n=Q-1
*_i32(a,uint32(d))=n
if n!=0{goto b
}
if l&128!=0{goto o
}
Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:S= *_i32(a,uint32(b)+12)
Fn7029(m,e,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
p:m.G0=b+16
return
a:return
g:q= *(*int32)(unsafe.Add(a,_consts[70]))
r= *_i32(a,uint32(b)+8)
s=Fn11970(m,q,r,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto p
h:w= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=w+1
goto i
j:A= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=A+1
goto k
l:Fn6588(m,i,l7)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0))
f=D
goto m
e:J= *_i32(a,uint32(b)+12)
Fn6970(m,l0,e,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn6971(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{g=c
goto f
}
if L!=0{g=c
goto f
}
O= *_i32(a,uint32(l0)+uint32(_consts[71]))
Fn7035(m,c,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=c
goto n
o:Fn38023(m,d)
a=m.M
goto b
}
func Fn6948(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,e,l,n,o,d,p,q,r,f,s,t,u,g,v int32
var w,x,y,z,h,A,B,C,D,E,F,G,H,I,J,c int32
var K,L,N,i,O,j,P,Q,R int32
_=D
k=m.G0
b=k-48
m.G0=b
e= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b+36
*_i32(a,uint32(b)+16)=b+44
n=Fn11538(m,l,8527592,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto d
}
d=e-83320
p= *_i32(a,uint32(d))
q=int32(*_u16(a,uint32(p)+148))
*_u16(a,uint32(e-83304))=uint16(base.B2i32(q!=1))
r= *_i32(a,uint32(b)+44)
f=Fn6884(m,d,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f<0{goto e
}
t= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b))=t
u= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+4)=u
g=0
v=Fn6514(m,g,g,b+40,9241605,8635180,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+40)
y= *_i32(a,uint32(d))
z=int32(*_u16(a,uint32(y)+148))
if z==1{goto f
}
h=36
g:A=Fn6956(m,d,f,x,v,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{goto h
}
H= *_i32(a,uint32(d))
I=int32(*_u16(a,uint32(H)+148))
if I!=1{goto i
}
c=Fn11436(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_u16(a,uint32(c)+4)=uint16(f)
*_i32(a,uint32(c))=4977
L= *_i32(a,uint32(d))
N=int32(*_u8(a,uint32(L)+200))
*_u8(a,uint32(c)+16)=uint8(N)
i=e-17756
O= *_i32(a,uint32(i))
if O==0{goto j
}
j=e-17752
P= *_i32(a,uint32(j))
*_i32(a,uint32(P)+12)=c
*_i32(a,uint32(j))=c
c:Q= *_i32(a,uint32(b)+40)
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+48
return
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f:h=43
goto g
h:C= *(*int32)(unsafe.Add(a,_consts[70]))
D=Fn11970(m,C,8968569,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+40)
Fn11415(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:Fn6976(m,l0,l1,d,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
j: *_i32(a,uint32(i))=c
*_i32(a,uint32(e-17752))=c
goto c
}
func Fn7176(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,c,u,v,h,j,k,w,x,l,y,z,A,n,B,i int32
var C,D,b,d,E,F,G,e,H,I,f,J,o,p,q,r int32
var K,L,N,g,O,s int32
t=m.G0
c=t-16
m.G0=c
*_i64(a,uint32(c)+8)=0
u= *_i32(a,uint32(l0)+28)
if u!=0{goto e
}
h= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(h-16))
if j==0{goto f
}
z=int32(*_u8(a,uint32(h-24)))
if z!=0{goto g
}
n=0
h:Fn7177(m,c+8,j,n,9844351)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i= *_i32(a,uint32(c)+8)
if i!=0{goto i
}
N= *(*int32)(unsafe.Add(a,_consts[73]))
g=N
b: *_i32(a,uint32(l1))=g
O= *_i32(a,uint32(g)+4)
if O&64!=0{goto j
}
s=262
k: *_i32(a,uint32(l1)+8)=s
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto c
}
a:return
f:k= *(*int32)(unsafe.Add(a,_consts[21]))
if k!=0{goto l
}
m:l=0
Fn13876(m,l,8521472,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
l:w= *_i32(a,uint32(k)+16)
x= *(*int32)(unsafe.Add(a,_consts[72]))
if w==x{goto c
}
goto m
g:A= *_i32(a,uint32(h-32))
n=A
goto h
i:C= *_i32(a,uint32(i)+16)
D=0
*_u8(a,uint32(i+C)+20)=uint8(D)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(c)+12)
if uint32(E)<=uint32(d){goto n
}
F=int32(*_u8(a,uint32(b)+4))
if F&64!=0{goto d
}
G= *_i32(a,uint32(b))
if G!=1{goto d
}
e=Fn11467(m,b,1,d,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
I= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=I& -513
*_i32(a,uint32(c)+12)=d
g=e
goto b
n:g=b
goto b
d:f=Fn11462(m,(d+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
o= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(o){goto o
}
p=o
p:q=p+1
if q!=0{goto q
}
r:K=int32(*_u8(a,uint32(b)+4))
if K&64==0{goto s
}
t: *_i32(a,uint32(c)+12)=d
g=f
goto b
o:p=d
goto p
q:r=20
base.MemoryCopy(m,f+r,b+r,q)
goto r
s:L= *_i32(a,uint32(b))
*_i32(a,uint32(b))=L-1
goto t
j:s=6
goto k
}
func Fn7427(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,D,p,E,F,G,f,q,r,s,H,j,k,t,u int32
var I,g,h,v,w,J,K,L,x,y,N,O,P,z,Q,i int32
var l,n,c,R,d,e,S,A,B,T,U,V,o int32
var W,X int64
_=U
C=m.G0
b=C-16
m.G0=b
D= *_i32(a,uint32(l1)+16)
if D==0{goto e
}
f=l1+20
f:q=384
r=59
s=Fn37989(m,f,r)
a=m.M
H=int32(*_u8(a,uint32(s)))
if H==r{goto g
}
j=0
h:if j==0{goto i
}
k=j+1
t=59
u=Fn37989(m,k,t)
a=m.M
I=int32(*_u8(a,uint32(u)))
if I==t{goto j
}
g=0
k:if g!=0{goto l
}
h=k
v=b+4
m: *_i32(a,uint32(v)+4)=h
w=0
*(*int32)(unsafe.Add(a,_consts[22]))=w
W=Fn37979(m,f,w,10)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[22]))
if K==68{goto n
}
x=base.I32_wrap_i64(W)
if g==0{i=h
l=q
n=x
goto b
}
y=0
*(*int32)(unsafe.Add(a,_consts[22]))=y
N= *_i32(a,uint32(b)+8)
X=Fn37979(m,N,y,8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[22]))
if P!=68{goto o
}
p:Fn13870(m,2,9018110,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q:o= -1
c:m.G0=b+16
return o
e:p=Fn11022(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn10881(m,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{f=p
goto f
}
o= -1
goto c
a:return 0
b:c=Fn11470(m,1,24)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+16)=l
*_i32(a,uint32(c)+8)=n
*_i32(a,uint32(c)+20)= -1
d=Fn37997(m,i)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
A=e+20
if d!=0{goto r
}
s: *_i32(a,uint32(c)+4)=e
B=0
*_u8(a,uint32(d+A))=uint8(B)
T= *_i32(a,uint32(l0))
if T!=0{goto t
}
d: *_i32(a,uint32(l0))=c
o=B
goto c
g:j=s
goto h
i:i=f
l=q
n=0
goto b
j:g=u
goto k
l: *_i32(a,uint32(b)+8)=k
h=g+1
v=b+8
goto m
n:Fn13870(m,2,9018058,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto q
o:z=base.I32_wrap_i64(X)
if uint32(z)<4096{i=h
l=z
n=x
goto b
}
goto p
r:base.MemoryCopy(m,A,i,d)
goto s
t:U=Fn7428(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
goto d
}
func Fn7470(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,g,o,B,p,h,C,i,D,E,b,c,F,q int32
var G,r,j,k,s,H,t,l,I,n,J,K,d,e,L,u int32
var N,v,w,f,O,P,x,Q int32
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
m.G0=A-32
g= *_i32(a,uint32(l0)+36)
if g==0{goto b
}
o= *_i32(a,uint32(g)+8)
B= *_i32(a,uint32(l2))
p= *_i32(a,uint32(g)+12)
if p!=0{goto g
}
h=9844351
h:C=Fn37997(m,h)
a=m.M
i=Fn13295(m,B,h,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(i)+8))
if E!=1{goto b
}
b=Fn37997(m,o)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
q=c+20
if b!=0{goto i
}
j:G=0
*_u8(a,uint32(b+q))=uint8(G)
*_i32(a,uint32(i)+8)=262
*_i32(a,uint32(i))=c
b:r= *_i32(a,uint32(l0)+44)
if r!=0{goto k
}
l:if l1==0{goto c
}
w= *_i32(a,uint32(l0)+12)
if w==0{goto c
}
f=w
m:O= *_i32(a,uint32(f)+4)
if O==1{goto n
}
d:x= *_i32(a,uint32(f)+24)
if x!=0{f=x
goto m
}
c:Q=m.G0
m.G0=Q+32
return
f:base.Wasm_trap_unreachable()
for{}
g:h=p
goto h
a:return
i:base.MemoryCopy(m,q,o,b)
goto j
k:j=r
o:k= *_i32(a,uint32(j)+36)
if k==0{goto e
}
s= *_i32(a,uint32(k)+8)
H= *_i32(a,uint32(l2))
t= *_i32(a,uint32(k)+12)
if t!=0{goto p
}
l=9844351
q:I=Fn37997(m,l)
a=m.M
n=Fn13295(m,H,l,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(n)+8))
if K!=1{goto e
}
d=Fn37997(m,s)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
u=e+20
if d!=0{goto r
}
s:N=0
*_u8(a,uint32(d+u))=uint8(N)
*_i32(a,uint32(n)+8)=262
*_i32(a,uint32(n))=e
e:v= *_i32(a,uint32(j)+24)
if v!=0{j=v
goto o
}
goto l
p:l=t
goto q
r:base.MemoryCopy(m,u,s,d)
goto s
n:Fn7470(m,f,1,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
goto d
}
func Fn7579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,G,H,p,I,J,q,K,r,L,s,t,g,N,u,j int32
var h,O,P,v,k,w,Q,d,x,y,z,R,S,l,A,T int32
var e,U,V,W,f,B,C,D,X,Y,Z,aa,ab,ac,ad,ae int32
var c,af,b,ag,ah,ai,E,aj,ak,n,F int32
var i,al,am int64
_=H
o=0
G=int32(*_u8(a,uint32(l1)+8))
switch G-7{case 0:goto h
case 1:goto i
default:}
j:ad=Fn13655(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=ad
d:af= *_i32(a,uint32(c)+16)
b=Fn15385(m,c+20,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(c)+4))
if ah&64!=0{goto e
}
ai= *_i32(a,uint32(c))
E=ai-1
*_i32(a,uint32(c))=E
if E!=0{goto e
}
Fn11415(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e: *_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+8)=24056021
*_i32(a,uint32(b)+24)=0
ak= *_i32(a,uint32(l3)+32)
*_i32(a,uint32(b)+32)=ak
n= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(b)+28)=n
if n!=0{goto k
}
*_i32(a,uint32(l3)+12)=b
l: *_i32(a,uint32(l3)+16)=b
F=b
m:return F
i:C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(C)+16)
X=int32(*_u8(a,uint32(D)+19))
if X&16==0{goto j
}
Y= *_i32(a,uint32(D)+348)
if Y==0{goto n
}
ab=Fn13655(m,C+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=ab
goto d
h:H=27997584
i=147
p=0
I=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if I&4!=0{goto o
}
r= *(*int32)(unsafe.Add(a,_consts[75]))
L= *(*int32)(unsafe.Add(a,_consts[76]))
s= *_i32(a,uint32(r+(L|base.I32_wrap_i64(i))<<2))
if s== -1{j=p
goto b
}
t=s
p:g=t+r
am= *_i64(a,uint32(g)+16)
if am!=i{goto f
}
N= *_i32(a,uint32(g)+24)
if N!=0{goto f
}
h=g
g:if h!=0{goto q
}
Fn13870(m,1,8857045,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=o
r:k= *_i32(a,uint32(l1))
w= *_i32(a,uint32(k)+20)
if w==0{goto s
}
Q= *_i32(a,uint32(k)+16)
d=Q
x=0
y=w
z=o
t:R=int32(*_u8(a,uint32(k)+8))
if R&4!=0{goto u
}
S= *_i32(a,uint32(d)+24)
l=S
A=d+32
v:T=int32(*_u8(a,uint32(d)+8))
if T==0{f=x
goto c
}
e=Fn7531(m,v,d,l2,l3,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if e==0{goto w
}
V= *_i32(a,uint32(e)+8)
if V==24056021{f=e
goto c
}
Fn15424(m,e,l+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=e
c:B=y-1
if B!=0{d=A
x=f
y=B
z=l
goto t
}
F=f
goto m
b:h=j
goto g
o:al=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
if uint64(i)<uint64(al){goto x
}
y:h=0
goto g
x:J= *(*int32)(unsafe.Add(a,_consts[75]))
q=J+base.I32_wrap_i64(i)<<4
K=int32(*_u8(a,uint32(q)+8))
if K!=0{j=q
goto b
}
goto y
z:j=p
goto b
f:u= *_i32(a,uint32(g)+12)
if u!= -1{t=u
goto p
}
goto z
q:O= *_i32(a,uint32(h))
v=O
goto r
a:return 0
s:return 0
u:l=z
A=d+16
goto v
w:f=0
goto c
n:Fn13880(m,8726849,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[73]))
c=aa
goto d
k: *_i32(a,uint32(n)+24)=b
goto l
}
func Fn7657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,C,D,c,e,E,F,o,G,d,p,H,g,f,b,I int32
var h,J,i,j,k,K,l,n,q,L,r,s,N,t,O,u int32
var v,P,w,x,Q,R,S,T,U,V,W,y,z int32
var X,Y,A int64
_,_=T,V
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
c=D-16
m.G0=c
e=Fn38022(m,56)
a=m.M
E= *_i32(a,uint32(l0)+24)
Fn13253(m,e,E,5800,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i32(a,uint32(l0)+20)
if o!=0{goto g
}
h:m.G0=c+16
return e
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:G= *_i32(a,uint32(l0)+16)
d=G
p=o<<5
i:H=int32(*_u8(a,uint32(d+8)))
if H==0{goto b
}
g= *_i32(a,uint32(d+24))
f= *_i32(a,uint32(d))
b=Fn38022(m,28)
a=m.M
I= *_i32(a,uint32(f)+24)
*_i32(a,uint32(b)+24)=I
X= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+16)=X
Y= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=Y
A= *_i64(a,uint32(f))
*_i64(a,uint32(b))=A
h=base.I32_wrap_i64(A)
if h!=0{goto j
}
k:k= *_i32(a,uint32(b)+4)
if k!=0{goto l
}
m:q= *_i32(a,uint32(b)+20)
if q==0{goto c
}
L= *_i32(a,uint32(q)+16)
if L==0{goto c
}
r=b+20
s=Fn13251(m,l1,r,4)
a=m.M
if s!=0{goto n
}
t=0
o: *_i32(a,uint32(r))=t
c:O= *_i32(a,uint32(b)+16)
if O!=0{goto p
}
q:x= *_i32(a,uint32(b)+24)
if x!=0{goto r
}
s:if g!=0{goto t
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
V=Fn13301(m,e,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:y=32
z=p-y
if z!=0{d=d+y
p=z
goto i
}
goto h
j:J=Fn37997(m,h)
a=m.M
i=J+1
j=Fn38022(m,i)
a=m.M
if j==0{goto d
}
if i==0{goto d
}
base.MemoryCopy(m,j,h,i)
d: *_i32(a,uint32(b))=j
goto k
l:K=Fn37997(m,k)
a=m.M
l=K+1
n=Fn38022(m,l)
a=m.M
if n==0{goto e
}
if l==0{goto e
}
base.MemoryCopy(m,n,k,l)
e: *_i32(a,uint32(b)+4)=n
goto m
n:N= *_i32(a,uint32(s))
t=N
goto o
p:u=b+16
v=Fn13251(m,l1,u,4)
a=m.M
if v!=0{goto u
}
w=0
v: *_i32(a,uint32(u))=w
goto q
u:P= *_i32(a,uint32(v))
w=P
goto v
r:Q=Fn7657(m,x,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+24)=Q
goto s
t:S= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
T=Fn13291(m,e,g+20,S,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn7901(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,b,Y,Z,aa,ab,ac,ad,ae,af,p,x,f,ag,y,q int32
var z,c,A,ah,ai,d,r,g,aj,B,C,k,s,D,h,t int32
var E,ak,al,F,am,G,e,u,i,an,H,I,l,v,J,j int32
var w,K,ao,ap,L,aq,N,ar,as,O,at,au,P,av,aw,ax int32
var Q,n,R,S,ay,T,o,U,V,az,W int64
_,_=ah,ar
X=m.G0
b=X-32
m.G0=b
Y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
Z=Fn11538(m,Y,8549570,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z== -1{goto c
}
ad= *_i32(a,uint32(b)+16)
if ad!=64{goto d
}
p= *_i32(a,uint32(b)+20)
if uint32(p)<=47{goto e
}
x= *_i32(a,uint32(b)+24)
f=Fn11462(m,(p-20)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(f)+16)=p-48
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f+20
q= *_i32(a,uint32(b)+28)
Q=int64(*_u32(a,uint32(b)+20))
z=m.G0
c=(z-448)& -64
m.G0=c
if 48<=uint64(Q){goto f
}
P= -1
g:m.G0=z
if P!=0{goto h
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
aw= *_i32(a,uint32(b)+20)
ax=0
*_u8(a,uint32(y+aw-48))=uint8(ax)
b:m.G0=b+32
return
a:return
c:ab= *(*int32)(unsafe.Add(a,_consts[21]))
Fn7880(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
d:ae= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11514(m,ae,2,8839414,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f:A=0
ah=Fn36905(m,c- -64,A,A,24)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=c- -64
r=d+96
g=d+352
aj= *_i32(a,uint32(g))
B=d- -64
C=d+72
k=q
n=32
s=aj
i:D=r+s
h=256-s
R=base.I64_extend_i32_u(h)
if uint64(n)<=uint64(R){goto j
}
if h!=0{goto k
}
l:al= *_i32(a,uint32(g))
*_i32(a,uint32(g))=al+h
S= *_i64(a,uint32(B))
*_i64(a,uint32(B))=S+128
ay= *_i64(a,uint32(C))
*_i64(a,uint32(C))=ay+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(S)))
Fn36902(m,d,r)
a=m.M
F=128
base.MemoryCopy(m,r,d+224,F)
am= *_i32(a,uint32(g))
G=am-F
*_i32(a,uint32(g))=G
T=n-R
if T!=0{k=k+h
n=T
s=G
goto i
}
m:e=c- -64
u=e+96
i=e+352
an= *_i32(a,uint32(i))
H=e- -64
I=e+72
l=x+32
o=32
v=an
n:J=u+v
j=256-v
U=base.I64_extend_i32_u(j)
if uint64(o)<=uint64(U){goto o
}
if j!=0{goto p
}
q:ap= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ap+j
V= *_i64(a,uint32(H))
*_i64(a,uint32(H))=V+128
az= *_i64(a,uint32(I))
*_i64(a,uint32(I))=az+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(V)))
Fn36902(m,e,u)
a=m.M
L=128
base.MemoryCopy(m,u,e+224,L)
aq= *_i32(a,uint32(i))
N=aq-L
*_i32(a,uint32(i))=N
W=o-U
if W!=0{l=l+j
o=W
v=N
goto n
}
r:ar=Fn36907(m,c- -64,c+32,24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
O=32
at=Fn36891(m,y,q+O,Q-32,c+O,q,x)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
P=at
goto g
j:t=base.I32_wrap_i64(n)
if t!=0{goto s
}
t:E=d+352
ak= *_i32(a,uint32(E))
*_i32(a,uint32(E))=ak+t
goto m
s:base.MemoryCopy(m,D,k,t)
goto t
k:base.MemoryCopy(m,D,k,h)
goto l
o:w=base.I32_wrap_i64(o)
if w!=0{goto u
}
v:K=e+352
ao= *_i32(a,uint32(K))
*_i32(a,uint32(K))=ao+w
goto r
u:base.MemoryCopy(m,J,l,w)
goto v
p:base.MemoryCopy(m,J,l,j)
goto q
h:Fn11415(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7923(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,H,I,J,K,L,N,O,P,Q,k,R,S,c,e int32
var l,T,U,V,q,n,r,s,W,X,t,u,v,w,Y,d int32
var h,Z,aa,x,ab,ac,y,ad,ae,af,z,ag,ah,ai,A,aj int32
var B,C,ak,f,g,al,i,am,an,ao,o,p,D,ap,aq,E int32
var F,j int32
var ar int64
G=m.G0
b=G-32
m.G0=b
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
I=Fn11538(m,H,8549570,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto e
}
N= *_i32(a,uint32(b)+16)
if N==0{goto f
}
g:P= *_i32(a,uint32(b)+20)
if P!=101{goto h
}
k= *_i32(a,uint32(b)+28)
R= *_i32(a,uint32(b)+24)
ar=int64(*_u32(a,uint32(b)+16))
S=m.G0
c=S-128
m.G0=c
e=0
i:l=e+k
T=int32(*_u8(a,uint32(l)))
if T==0{n=e
goto b
}
U=int32(*_u8(a,uint32(l+1)))
if U==0{goto j
}
V=int32(*_u8(a,uint32(l+2)))
if V==0{goto k
}
q=e+3
if q!=102{e=q
goto i
}
j= -1
c:m.G0=c+128
if j==0{goto l
}
*_i32(a,uint32(l1)+8)=2
d:m.G0=b+32
return
a:return
e:K= *(*int32)(unsafe.Add(a,_consts[21]))
Fn7880(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
f:Fn13870(m,2,8998563,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto g
h:Fn13870(m,2,8998818,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
b:r= -1
if n!=101{j=r
goto c
}
*_i64(a,uint32(c+4))=0
*_i32(a,uint32(c+12))=0
s=c+16
base.MemoryFill(m,s,int32(0),int32(102))
W=Fn37049(m,c+4,R,base.I32_wrap_i64(ar),k,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=c+4
u= *_i32(a,uint32(t))
if u!=0{goto m
}
n: *_i64(a,uint32(t))=0
*_i32(a,uint32(c+12))=0
if W==0{j=r
goto c
}
v=16
w=0
Y=m.G0
d=Y-v
*_i32(a,uint32(d)+12)=c+v
*_i32(a,uint32(d)+8)=k
*_u8(a,uint32(d)+7)=uint8(w)
h=w
o:Z=int32(*_u8(a,uint32(d)+7))
aa= *_i32(a,uint32(d)+8)
x=aa+h
ab=int32(*_u8(a,uint32(x)))
ac= *_i32(a,uint32(d)+12)
y=ac+h
ad=int32(*_u8(a,uint32(y)))
ae=Z|(ab^ad)
*_u8(a,uint32(d)+7)=uint8(ae)
af=int32(*_u8(a,uint32(d)+7))
z=1
ag=int32(*_u8(a,uint32(x+z)))
ah=int32(*_u8(a,uint32(y+z)))
ai=af|(ag^ah)
*_u8(a,uint32(d)+7)=uint8(ai)
A=h+2
if 102!=A{h=A
goto o
}
aj=int32(*_u8(a,uint32(d)+7))
B=1
C=16
ak=m.G0
f=ak-C
*_i32(a,uint32(f)+12)=c+C
g=0
p:al= *_i32(a,uint32(f)+12)
i=0
*_u8(a,uint32(al+g))=uint8(i)
am= *_i32(a,uint32(f)+12)
*_u8(a,uint32(am+g+1))=uint8(i)
an= *_i32(a,uint32(f)+12)
*_u8(a,uint32(an+g+2))=uint8(i)
ao= *_i32(a,uint32(f)+12)
*_u8(a,uint32(ao+g+3))=uint8(i)
o=g+4
if 100!=o{g=o
goto p
}
p=o
D=2
q:ap= *_i32(a,uint32(f)+12)
aq=0
*_u8(a,uint32(ap+p))=uint8(aq)
E=1
F=D-E
if F!=0{p=p+E
D=F
goto q
}
j=int32(uint32(aj-B)>>31)-B
goto c
k:n=e+2
goto b
j:n=e+1
goto b
m:Fn38023(m,u)
a=m.M
goto n
l: *_i32(a,uint32(l1)+8)=3
goto d
}
func Fn7967(m*base.Module,l0 int32,l1 int32){a:=m.M
var b0,q,b1,b2,b3,b4,b5,b6,b7,b8,u,b9,T,U,ca,d int32
var cb,ar,V,as,ag,cc,at,cd,au,W,av,ce,cf,aw,ax,ay int32
var c,cg,az,aA,aB,X,t,aC,ah,aD,r,aE,ai,aF,Y,aG int32
var aH,aI,aJ,aj,ak,aK,aL,aM,aN,aO,aP,aQ,aR,al,am,aS int32
var aT,aU,ch int32
var s,ci,cj,ck,cl,cm,cn,co,cp,v,h,cq,cr,o,an,aV int64
var e,aW,b,w,cs,x,f,y,i,ct,p,cu,z,A,j,cv int64
var cw,B,k,cx,Z,C,l,cy,cz,L,D,n,aX,aY,g,cA int64
var cB,aZ,a0,a1,a2,a3,a4,cC,cD,N,a5,a6,a7,a8,E,cE int64
var cF,a9,ba,bb,bc,F,bd,be,bf,bg,cG,cH,bh,bi,bj,bk int64
var G,H,bl,bm,bn,bo,cI,cJ,cK,bp,bq,I,br,bs,bt,bu int64
var bv,bw,J,cL,cM,cN,bx,by,bz,bA,cO,cP,bB,bC,bD,bE int64
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,ao,K,aa,cQ,O int64
var bQ,cR,cS,bR,ap,cT,ab,cU,bS,bT,cV,P,bU,cW,cX,bV int64
var bW,cY,Q,cZ,bX,c0,bY,c1,ac,c2,c3,R,c4,c5,c6,ad int64
var c7,c8,ae,c9,da,S,db,dc,dd,af,de,df,bZ,aq,dg,dh int64
var di,dj,dk,dl,dm,dn int64
b0=m.G0
q=b0-16
m.G0=q
b1= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(q)+4)=q+8
*_i32(a,uint32(q))=q+12
b2=Fn11538(m,b1,8635180,q)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2== -1{goto c
}
b6= *_i32(a,uint32(q)+8)
if b6!=32{goto d
}
u=Fn11440(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(u)+16)=32
s=0
*_i64(a,uint32(u)+8)=s
*_i64(a,uint32(u))=94489280513
T=u+20
U= *_i32(a,uint32(q)+12)
ca=m.G0
d=ca-128
m.G0=d
*_i64(a,uint32(d)+64)=s
*_i64(a,uint32(d)+72)=s
*_i64(a,uint32(d)+80)=s
*_i64(a,uint32(d)+88)=s
cb=1
*_u8(a,uint32(d)+64)=uint8(cb)
*_i64(a,uint32(d)+32)=s
*_i64(a,uint32(d)+40)=s
*_i64(a,uint32(d)+48)=s
*_i64(a,uint32(d)+56)=s
ci= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(d)+96)=ci
cj= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(d)+104)=cj
ck= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(d)+112)=ck
cl= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(d)+120)=cl
cm= *_i64(a,uint32(U)+24)
*_i64(a,uint32(d)+24)=cm
cn= *_i64(a,uint32(U)+16)
*_i64(a,uint32(d)+16)=cn
co= *_i64(a,uint32(U)+8)
*_i64(a,uint32(d)+8)=co
cp= *_i64(a,uint32(U))
*_i64(a,uint32(d))=cp
ar=0
V=ar
as=ar
e:ag=d- -64+V
cc=int32(*_u8(a,uint32(ag)))
at=d+V
cd=int32(*_u8(a,uint32(at)))
au=cc-(as+cd)
*_u8(a,uint32(ag))=uint8(au)
W=1
av=ag+W
ce=int32(*_u8(a,uint32(av)))
cf=int32(*_u8(a,uint32(at+W)))
aw=8
ax=ce-(cf+int32(uint32(au)>>(uint(aw)%32))&W)
*_u8(a,uint32(av))=uint8(ax)
ay=V+2
if ay!=64{V=ay
as=int32(uint32(ax)>>(uint(aw)%32))&W
goto e
}
c=d- -64
cg= *_i32(a,uint32(c+60))
az=3
v=base.I64_extend_i32_u(int32(uint32(cg)>>(uint(az)%32)))
h= -683901
cq=int64(*_u16(a,uint32(c+42)))
aA=c+44
cr=int64(*_u8(a,uint32(aA)))
o=16
an=2031616
aV=v*h+(cq|cr<<(uint(o)%64)&an)
e= -1048576
aW=aV-e
b=21
aB= *_i32(a,uint32(aA))
X=5
t=2097151
w=aW>>(uint(b)%64)+base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&t)
aC=c+49
cs=int64(*_u32(a,uint32(aC)))
x=7
f=2097151
y=int64(uint64(cs)>>(uint(x)%64))&f
i= -997805
ah=c+23
aD= *_i32(a,uint32(ah))
r=24
aE=c+27
ct=int64(*_u8(a,uint32(aE)))
p=8
ai=c+28
cu=int64(*_u8(a,uint32(ai)))
z=2
aF= *_i32(a,uint32(c+52))
Y=4
A=base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32))&t)
j=654183
cv=int64(*_u8(a,uint32(c+48)))
cw=int64(*_u8(a,uint32(aC)))
B=int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cv<<(uint(p)%64)|cw<<(uint(o)%64))>>(uint(z)%64))&f
k=136657
aG=c+57
cx=int64(*_u32(a,uint32(aG)))
Z=6
C=int64(uint64(cx)>>(uint(Z)%64))&f
l=666643
cy=int64(*_u8(a,uint32(c+56)))
cz=int64(*_u8(a,uint32(aG)))
L=1
D=int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cy<<(uint(p)%64)|cz<<(uint(o)%64))>>(uint(L)%64))&f
n=470296
aX=y*i+int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|ct<<(uint(p)%64)|cu<<(uint(o)%64))>>(uint(z)%64))&f+A*j+B*k+C*l+D*n
aY=aX-e
g= -2097152
aH=c+21
cA=int64(*_u16(a,uint32(aH)))
cB=int64(*_u8(a,uint32(ah)))
aZ=y*n+(cA|cB<<(uint(o)%64)&an)+A*l+B*j
a0=aZ-e
a1=base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&t)+y*j+A*n+B*i+D*l+int64(uint64(a0)>>(uint(b)%64))
a2=a1-e
a3=w*h+aX-aY&g+a2>>(uint(b)%64)
a4=a3-e
aI=c+36
aJ= *_i32(a,uint32(aI))
cC=int64(*_u8(a,uint32(c+40)))
cD=int64(*_u8(a,uint32(c+41)))
N=3
aj=6
a5=base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&t)+v*i+C*k+D*h
a6=a5-e
a7=v*k+int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cC<<(uint(p)%64)|cD<<(uint(o)%64))>>(uint(N)%64))+C*h+a6>>(uint(b)%64)
a8=a7-e
E=aV-aW&g+a8>>(uint(b)%64)
ak=c+15
aK= *_i32(a,uint32(ak))
aL=c+19
cE=int64(*_u8(a,uint32(aL)))
aM=c+20
cF=int64(*_u8(a,uint32(aM)))
a9=base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&t)+B*l
ba=a9-e
bb=y*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cE<<(uint(p)%64)|cF<<(uint(o)%64))>>(uint(N)%64))+B*n+int64(uint64(ba)>>(uint(b)%64))
bc=bb-e
F=a7-a8&g
bd=aZ-a0&17592183947264+int64(uint64(bc)>>(uint(b)%64))+w*i+E*k+F*h
be=bd-e
bf=a1+w*k-a2&g+E*h+be>>(uint(b)%64)
bg=bf-e
aN=c+31
aO= *_i32(a,uint32(aN))
cG=int64(*_u8(a,uint32(c+35)))
cH=int64(*_u8(a,uint32(aI)))
bh=base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&t)+y*h+A*k+v*n+C*j+D*i
bi=bh-e
bj=A*h+int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cG<<(uint(p)%64)|cH<<(uint(o)%64))>>(uint(L)%64))&f+v*j+C*i+D*k+bi>>(uint(b)%64)
bk=bj-e
G=a5-a6&g+bk>>(uint(b)%64)
H=bj-bk&g
bl=a9-ba&8796090925056+w*n+E*j+F*i+G*k+H*h
bm=bl-e
bn=bb-bc&9223372036852678656+w*j+E*i+F*k+G*h+bm>>(uint(b)%64)
bo=bn-e
aP=c+10
aQ= *_i32(a,uint32(aP))
aR=c+14
cI=int64(*_u8(a,uint32(aR)))
cJ=int64(*_u8(a,uint32(ak)))
cK=int64(*_u32(a,uint32(ai)))
bp=y*k+int64(uint64(cK)>>(uint(x)%64))&f+A*i+B*h+v*l+C*n+D*j+aY>>(uint(b)%64)
bq=bp-e
I=bh-bi&g+bq>>(uint(b)%64)
br=base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&t)+E*l+F*n+G*j+H*i+I*k
bs=br-e
bt=w*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cI<<(uint(p)%64)|cJ<<(uint(o)%64))>>(uint(L)%64))&f+E*n+F*j+G*i+H*k+I*h+bs>>(uint(b)%64)
bu=bt-e
bv=bp-bq&g+a4>>(uint(b)%64)
bw=bv-e
J=bw>>(uint(b)%64)
al=c+7
cL=int64(*_u32(a,uint32(al)))
am=c+2
aS= *_i32(a,uint32(am))
aT=c+aj
cM=int64(*_u8(a,uint32(aT)))
cN=int64(*_u8(a,uint32(al)))
bx=G*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cM<<(uint(p)%64)|cN<<(uint(o)%64))>>(uint(z)%64))&f+H*n+I*j
by=bx-e
bz=F*l+int64(uint64(cL)>>(uint(x)%64))&f+G*n+H*j+I*i+by>>(uint(b)%64)
bA=bz-e
cO=int64(*_u16(a,uint32(c)))
cP=int64(*_u8(a,uint32(am)))
bB=I*l+(cO|cP<<(uint(o)%64)&an)
bC=bB-e
bD=base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&t)+H*l+I*n+bC>>(uint(b)%64)
bE=bD-e
bF=bB-bC&g+J*l
bG=J*n+bD-bE&g+bF>>(uint(b)%64)
bH=J*j+bx-by&g+bE>>(uint(b)%64)+bG>>(uint(b)%64)
bI=bz+J*i-bA&g+bH>>(uint(b)%64)
bJ=J*k+br-bs&g+bA>>(uint(b)%64)+bI>>(uint(b)%64)
bK=bt+J*h-bu&g+bJ>>(uint(b)%64)
bL=bl-bm&g+bu>>(uint(b)%64)+bK>>(uint(b)%64)
bM=bn-bo&g+bL>>(uint(b)%64)
bN=bd-be&g+bo>>(uint(b)%64)+bM>>(uint(b)%64)
bO=bf-bg&g+bN>>(uint(b)%64)
bP=a3-a4&g+bg>>(uint(b)%64)+bO>>(uint(b)%64)
ao=bP>>(uint(b)%64)+(bv-bw&g)
K=ao>>(uint(b)%64)
aa=K*l+bF&f
*_u8(a,uint32(c))=uint8(aa)
aU=1
cQ=int64(uint64(aa)>>(uint(p)%64))
*_u8(a,uint32(c+aU))=uint8(cQ)
O=K*n+bG&f+aa>>(uint(b)%64)
bQ=11
cR=int64(uint64(O)>>(uint(bQ)%64))
*_u8(a,uint32(c+Y))=uint8(cR)
cS=int64(uint64(O)>>(uint(N)%64))
*_u8(a,uint32(c+az))=uint8(cS)
bR=31
ap=5
cT=int64(uint64(aa)>>(uint(o)%64))&bR|O<<(uint(ap)%64)
*_u8(a,uint32(am))=uint8(cT)
ab=K*j+bH&f+O>>(uint(b)%64)
cU=int64(uint64(ab)>>(uint(Z)%64))
*_u8(a,uint32(aT))=uint8(cU)
bS=1572864
bT=19
cV=ab<<(uint(z)%64)|int64(uint64(O&bS)>>(uint(bT)%64))
*_u8(a,uint32(c+X))=uint8(cV)
P=K*i+bI&f+ab>>(uint(b)%64)
bU=9
cW=int64(uint64(P)>>(uint(bU)%64))
*_u8(a,uint32(c+9))=uint8(cW)
cX=int64(uint64(P)>>(uint(L)%64))
*_u8(a,uint32(c+8))=uint8(cX)
bV=2080768
bW=14
cY=P<<(uint(x)%64)|int64(uint64(ab&bV)>>(uint(bW)%64))
*_u8(a,uint32(al))=uint8(cY)
Q=K*k+bJ&f+P>>(uint(b)%64)
cZ=int64(uint64(Q)>>12)
*_u8(a,uint32(c+12))=uint8(cZ)
bX=4
c0=int64(uint64(Q)>>(uint(bX)%64))
*_u8(a,uint32(c+11))=uint8(c0)
bY=17
c1=Q<<(uint(bX)%64)|int64(uint64(P&1966080)>>(uint(bY)%64))
*_u8(a,uint32(aP))=uint8(c1)
ac=K*h+bK&f+Q>>(uint(b)%64)
c2=int64(uint64(ac)>>(uint(x)%64))
*_u8(a,uint32(aR))=uint8(c2)
c3=ac<<(uint(L)%64)|int64(uint64(Q&1048576)>>20)
*_u8(a,uint32(c+13))=uint8(c3)
R=bL&f+ac>>(uint(b)%64)
c4=int64(uint64(R)>>10)
*_u8(a,uint32(c+17))=uint8(c4)
c5=int64(uint64(R)>>(uint(z)%64))
*_u8(a,uint32(c+16))=uint8(c5)
c6=R<<(uint(Z)%64)|int64(uint64(ac&2064384)>>15)
*_u8(a,uint32(ak))=uint8(c6)
ad=bM&f+R>>(uint(b)%64)
c7=int64(uint64(ad)>>13)
*_u8(a,uint32(aM))=uint8(c7)
c8=int64(uint64(ad)>>(uint(ap)%64))
*_u8(a,uint32(aL))=uint8(c8)
ae=bN&f+ad>>(uint(b)%64)
*_u8(a,uint32(aH))=uint8(ae)
c9=ad<<(uint(N)%64)|int64(uint64(R&1835008)>>18)
*_u8(a,uint32(c+18))=uint8(c9)
da=int64(uint64(ae)>>(uint(p)%64))
*_u8(a,uint32(c+22))=uint8(da)
S=bO&f+ae>>(uint(b)%64)
db=int64(uint64(S)>>(uint(bQ)%64))
*_u8(a,uint32(c+25))=uint8(db)
dc=int64(uint64(S)>>(uint(N)%64))
*_u8(a,uint32(c+r))=uint8(dc)
dd=int64(uint64(ae)>>(uint(o)%64))&bR|S<<(uint(ap)%64)
*_u8(a,uint32(ah))=uint8(dd)
af=bP&f+S>>(uint(b)%64)
de=int64(uint64(af)>>(uint(Z)%64))
*_u8(a,uint32(aE))=uint8(de)
df=af<<(uint(z)%64)|int64(uint64(S&bS)>>(uint(bT)%64))
*_u8(a,uint32(c+26))=uint8(df)
bZ=af>>(uint(b)%64)
aq=bZ+ao&f
dg=int64(uint64(aq)>>(uint(bY)%64))
*_u8(a,uint32(aN))=uint8(dg)
dh=int64(uint64(aq)>>(uint(bU)%64))
*_u8(a,uint32(c+30))=uint8(dh)
di=aq<<(uint(x)%64)|int64(uint64(af&bV)>>(uint(bW)%64))
*_u8(a,uint32(ai))=uint8(di)
dj=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao))>>(uint(aU)%32)))
*_u8(a,uint32(c+29))=uint8(dj)
dk= *_i64(a,uint32(d)+88)
*_i64(a,uint32(T)+24)=dk
dl= *_i64(a,uint32(d)+80)
*_i64(a,uint32(T)+16)=dl
dm= *_i64(a,uint32(d)+72)
*_i64(a,uint32(T)+8)=dm
dn= *_i64(a,uint32(d)+64)
*_i64(a,uint32(T))=dn
m.G0=d+128
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
ch=0
*_u8(a,uint32(u)+52)=uint8(ch)
b:m.G0=q+16
return
a:return
c:b4= *(*int32)(unsafe.Add(a,_consts[21]))
Fn7880(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
d:b7= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11514(m,b7,1,8839874,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
goto b
}
func Fn8198(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,J,b,l,n,o,K,c,L,N,p,q,O,d,e,r int32
var f,s,t,u,P,Q,v,w,x,y,z,A,B,R,C,g int32
var h,D,E,i,F,S,G,T int32
var U,j,H,I int64
k=0
J=m.G0
b=J-16
m.G0=b
l= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto i
}
c=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto j
}
p=1
q=Fn11520(m,c,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q!=0{d=q
goto d
}
v=p
w=c
x=4
k:y=9
z=v
A=w
B=x
l:Fn11503(m,y,z,0,B,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+16
return
m:G=Fn11217(m,E,d+20,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if G<0{goto n
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(G)
goto b
e:F=0
Fn13876(m,F,9022530,F)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
g:if i!=0{goto m
}
goto f
h:j= *_i64(a,uint32(b)+8)
if j<0{goto f
}
H=base.I64_extend_i32_u(r)
if uint64(j)<uint64(H){goto o
}
I=H
p:E=D
i=base.I32_wrap_i64(I)
goto g
c:h= *_i32(a,uint32(l-4128))
if h==0{goto e
}
if g!=0{E=h
i=r
goto g
}
D=h
goto h
q:C= *_i32(a,uint32(l-4128))
if C!=0{D=C
goto h
}
goto e
i:o=1
Fn11502(m,o,2)
a=m.M
K=m.ExcPending
if K==0{y=o
z=k
A=k
B=0
goto l
}
a:return
d:e=1
r= *_i32(a,uint32(d)+16)
if n==e{g=e
goto c
}
f=l0- -64
s=int32(*_u8(a,uint32(l0)+72))
if s!=4{goto r
}
U= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=U
g=0
goto c
j:N= *_i32(a,uint32(c))
d=N
goto d
s:u=2
P=Fn11526(m,f,b+8,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto q
}
v=u
w=f
x=t
goto k
r:t=1
if s!=t{goto s
}
*_i64(a,uint32(b)+8)=0
g=e
goto c
o:I=j
goto p
n: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn8734(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,B,h,C,i,e,D,j,k,E,l,d,F,G,n,o int32
var H,p,I,q,J,r,c,K,L,f,b,N,O,P,Q,R int32
var S,s,T,t,U,V,u,W,v,X,Y,Z,w,aa,x,y int32
var z,A,ab int32
var ac int64
g=1
B= *_i32(a,uint32(l0)+28)
if B!=g{goto i
}
e=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D!=6{goto j
}
l= *_i32(a,uint32(e))
if l!=0{d=l
goto b
}
o=0
k:H= *(*int32)(unsafe.Add(a,_consts[83]))
p=Fn13251(m,H,8827380,12)
a=m.M
if p==0{goto l
}
I= *_i32(a,uint32(p))
q= *_i32(a,uint32(20+I))
J= *(*int32)(unsafe.Add(a,_consts[73]))
if q!=0{goto m
}
r=J
n:c=r
o:if c==0{f=2
goto c
}
*_i32(a,uint32(l1))=c
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{f=6
goto c
}
L= *_i32(a,uint32(c))
*_i32(a,uint32(c))=L+1
f=262
c: *_i32(a,uint32(l1)+8)=f
b=Fn11438(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+16)=12
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
O=0
*_u8(a,uint32(b)+32)=uint8(O)
ac= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+20)=ac
P= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+28)=P
Q=Fn13409(m,b,o,1,16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+4)
s=S&64
if Q== -1{goto p
}
if s!=0{goto d
}
Z= *_i32(a,uint32(b))
w=Z-1
*_i32(a,uint32(b))=w
if w!=0{goto d
}
Fn11415(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d:return
e:Fn11503(m,z,x,0,y,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
i:h=1
Fn11502(m,h,h)
a=m.M
C=m.ExcPending
if C==0{i=0
x=i
y=i
z=g
A=0
goto e
}
a:return
f:x=n
y=16
z=9
A=e
goto e
b:F= *_i32(a,uint32(d)+16)
G=Fn37997(m,d+20)
a=m.M
if F==G{o=d
goto k
}
n=1
goto f
j:j=1
k=Fn11520(m,e,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k==0{n=j
goto f
}
d=k
goto b
l:c=0
goto o
m:r=q
goto n
p:if s!=0{goto g
}
T= *_i32(a,uint32(b))
t=T-1
*_i32(a,uint32(b))=t
if t!=0{goto g
}
Fn11415(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g:V=int32(*_u8(a,uint32(l1)+9))
if V==0{goto h
}
u= *_i32(a,uint32(l1))
W= *_i32(a,uint32(u))
v=W-1
*_i32(a,uint32(u))=v
if v!=0{goto h
}
X= *_i32(a,uint32(l1))
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
return
}
func Fn8769(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,b,x,g,y,d,z,A,h,i,B,j,e,C,D int32
var k,l,E,n,o,p,q,r,s,F,t,u,v,G,H,I int32
var J,K,L,N,O,P,Q,R,S int32
var c,T,U,V,W,X,Y,Z,aa int64
f=0
w=m.G0
b=w-48
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x!=2{goto d
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
h=1
i=Fn11520(m,d,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i==0{n=d
o=h
goto f
}
j=i
g:e=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==6{goto h
}
k=2
l=Fn11520(m,e,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{t=l
goto b
}
n=e
o=k
f:p=9
q=n
r=o
s=4
i:Fn11503(m,p,r,0,s,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:m.G0=b+48
return
b:c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
u=20
v=Fn14102(m,j+u,t+u,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v==0{goto j
}
H=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=H
T=int64(*_i32(a,uint32(b)))
Fn11550(m,l1,9116005,6,T)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
U=int64(*_i32(a,uint32(b)+4))
Fn11550(m,l1,8747107,6,U)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
V=int64(*_i32(a,uint32(b)+8))
Fn11550(m,l1,8635301,7,V)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
W=int64(*_i32(a,uint32(b)+12))
Fn11550(m,l1,8424457,7,W)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
X=int64(*_i32(a,uint32(b)+16))
Fn11550(m,l1,8711991,6,X)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Y=int64(*_i32(a,uint32(b)+20))
Fn11550(m,l1,8683834,7,Y)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Z=int64(*_i32(a,uint32(b)+24))
Fn11550(m,l1,8424339,7,Z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
aa=int64(*_i32(a,uint32(b)+28))
Fn11550(m,l1,8424331,7,aa)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn11555(m,l1,9047363,8,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
d:g=2
Fn11502(m,g,g)
a=m.M
y=m.ExcPending
if y==0{p=1
q=f
r=f
s=0
goto i
}
a:return
e:A= *_i32(a,uint32(d))
j=A
goto g
h:D= *_i32(a,uint32(e))
t=D
goto b
j: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn9009(m*base.Module,l0 int32)int32{b:=m.M
var h,a,i,j,k,c,d,e,l,f,n,g int32
h=m.G0
a=h-1568
m.G0=a
i=Fn14096(m,a+32)
b=m.M
if i== -1{goto c
}
switch l0-109{case 0:goto d
case 1:goto e
default:case 5:goto f
case 6:c=a+32
goto a
case 9:goto g
}
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+1056
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+800
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+544
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+288
*(*int32)(unsafe.Add(b,uint32(a)))=a+32
j=Fn13852(m,0,8612395,a)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
g=j
h:m.G0=a+1568
return g
a:d=Fn37997(m,c)
b=m.M
e=Fn11462(m,(d+28)&-8)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)+16))=d
*(*int64)(unsafe.Add(b,uint32(e)+8))=0
*(*int64)(unsafe.Add(b,uint32(e)))=94489280513
f=e+20
if d!=0{goto i
}
j:n=0
*(*uint8)(unsafe.Add(b,uint32(d+f)))=uint8(n)
g=e
goto h
c:c=9407438
goto a
f:c=a+544
goto a
d:c=a+1056
goto a
g:c=a+800
goto a
e:c=a+288
goto a
b:return 0
i:base.MemoryCopy(m,f,c,d)
goto j
}
func Fn9142(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,n,o,p,q,r,K,L,N,O,s,t,u,P int64
var Q int64
var R,b,v,w,S,x,y,z,A,B,C,T,D,E,F,G int32
var U,H,f,V,c,W,X,I,g,Y,d,Z,aa,ab,ac,h int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,J,i,ap,e int32
var aq,ar int32
_,_,_=W,Z,aq
j=0
R=m.G0
b=R-32
m.G0=b
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
v= *_i32(a,uint32(l0)+28)
if 2<=uint32(v){goto f
}
if v==0{goto c
}
y=int32(*_u8(a,uint32(l0)+56))
if y==3{goto g
}
z=2
if y==z{goto c
}
A=1
B=l0+48
C=Fn11523(m,B,A)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if C!=2{goto h
}
D=B
E=9
F=A
G=z
i:Fn11503(m,E,F,0,G,D)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=b+32
return
d: *_i32(a,uint32(l1)+8)=5
P= *_i64(a,uint32(b)+24)
Q= *_i64(a,uint32(b)+16)
*_f64(a,uint32(l1))=base.F64_add(base.F64_div(base.F64_convert_i64_s(P),float64(1e+06)),base.F64_convert_i64_s(Q))
goto b
g:J=16
i=b+J
ap=m.G0
e=ap-J
m.G0=e
if i!=0{goto j
}
k:m.G0=e+16
goto d
e:if l2!=0{goto l
}
N= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=N
O= *_i64(a,uint32(b)+24)
*_f64(a,uint32(b))=base.F64_div(base.F64_convert_i64_s(O),float64(1e+06))
an=Fn13852(m,0,9012574,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=an
goto b
c:I=16
g=b+I
Y=m.G0
d=Y-I
m.G0=d
if g!=0{goto m
}
n:m.G0=d+16
goto e
h:H=16
f=b+H
V=m.G0
c=V-H
m.G0=c
if f!=0{goto o
}
p:m.G0=c+16
if C==0{goto e
}
goto d
f:w=1
Fn11502(m,0,w)
a=m.M
S=m.ExcPending
if S==0{x=0
D=x
E=w
F=x
G=0
goto i
}
a:return
o: *_i64(a,uint32(c)+8)=0
W=Fn37745(m,0,1000,c+8)
a=m.M
k= *_i64(a,uint32(c)+8)
l=1000000000
n=base.I64_div_u_s(k,l)
*_i64(a,uint32(f))=n
X=base.I32_div_u_s(base.I32_wrap_i64(k-n*l),int32(1000))
*_i64(a,uint32(f)+8)=base.I64_extend_i32_u(X)
goto p
m: *_i64(a,uint32(d)+8)=0
Z=Fn37745(m,0,1000,d+8)
a=m.M
o= *_i64(a,uint32(d)+8)
p=1000000000
q=base.I64_div_u_s(o,p)
*_i64(a,uint32(g))=q
aa=base.I32_div_u_s(base.I32_wrap_i64(o-q*p),int32(1000))
*_i64(a,uint32(g)+8)=base.I64_extend_i32_u(aa)
goto n
l:r= *_i64(a,uint32(b)+16)
ab=Fn166(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=Fn359(m,r,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn13254(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ae
Fn11550(m,l1,9116008,3,r)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
K= *_i64(a,uint32(b)+24)
Fn11550(m,l1,9115936,4,K)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(h))
aj=base.I32_div_s(ai,int32(-60))
Fn11550(m,l1,8461319,11,base.I64_extend_i32_s(aj))
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
L=int64(*_u32(a,uint32(h)+8))
Fn11550(m,l1,8929431,7,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn377(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
j: *_i64(a,uint32(e)+8)=0
aq=Fn37745(m,0,1000,e+8)
a=m.M
s= *_i64(a,uint32(e)+8)
t=1000000000
u=base.I64_div_u_s(s,t)
*_i64(a,uint32(i))=u
ar=base.I32_div_u_s(base.I32_wrap_i64(s-u*t),int32(1000))
*_i64(a,uint32(i)+8)=base.I64_extend_i32_u(ar)
goto k
}
func Fn9232(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,B,b,l,C,n,D,E,c,F,G,H,I,o,p,q int32
var r,d,s,J,t,K,L,e,N,u,O,P,Q,R,S,v int32
var T,w,x,f,g,h,i,U int32
var V,y,W,j,z,A,X,Y int64
k=0
B=m.G0
b=B-32
m.G0=b
*_i64(a,uint32(b)+16)=0
l= *_i32(a,uint32(l0)+28)
if l&-2!=2{goto e
}
n=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==9{goto f
}
g:o=1
p= *(*int32)(unsafe.Add(a,_consts[21]))
if p!=0{goto h
}
q=9
i:if p!=0{goto j
}
r=14
k:f=q
g=n
h=o
i=r
b:Fn11503(m,f,h,0,i,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l:m.G0=b+32
return
e:Fn11502(m,2,3)
a=m.M
C=m.ExcPending
if C==0{f=1
g=k
h=k
i=0
goto b
}
a:return
c:d=l0- -64
s= *_i32(a,uint32(c)+20)
J=int32(*_u8(a,uint32(l0)+72))
if J==4{goto m
}
t=2
K=Fn11526(m,d,b+24,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{w=d
x=t
goto d
}
n:if l!=2{goto o
}
*_i64(a,uint32(b)+8)=0
Y= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=Y
p:Fn11185(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11214(m,s,4,0,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto q
}
v=3
r: *_i32(a,uint32(l1)+8)=v
Fn11188(m,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto l
f:E= *(*int32)(unsafe.Add(a,_consts[86]))
c= *_i32(a,uint32(n))
F= *_i32(a,uint32(c)+16)
if E==F{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[87]))
H= *_i32(a,uint32(c)+16)
if G==H{goto c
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
d:f=9
g=w
h=x
i=0
goto b
m:V= *_i64(a,uint32(d))
*_i64(a,uint32(b)+24)=V
goto n
o:e=l0+80
N=int32(*_u8(a,uint32(l0)+88))
if N==4{goto s
}
u=3
O=Fn11526(m,e,b+16,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{w=e
x=u
goto d
}
W= *_i64(a,uint32(b)+16)
j=W
t:z=1000000
A=base.I64_div_s(j,z)
X= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=A+X
*_i64(a,uint32(b)+8)=j-A*z
goto p
s:y= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=y
j=y
goto t
q:v=2
goto r
}
func Fn9408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,g,k,d,c,q,r,s,h,l,t,n,u,v,i int32
var w,e,x,y,j,f,z,o,A,B int32
b=Fn11465(m,3,l1,24)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+16)=l1*3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=b+20
if l1!=0{goto e
}
v=0
*_u8(a,uint32(g))=uint8(v)
i=0
f:w= *_i32(a,uint32(b))
if w!=1{j=i
goto c
}
e=Fn11467(m,b,1,i,24)
a=m.M
x=m.ExcPending
if x==0{*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=i
y= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=y& -513
return e
}
b:return 0
c:f=Fn11462(m,(j+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
o=j+1
if o!=0{goto g
}
h:A=int32(*_u8(a,uint32(b)+4))
if A&64==0{goto i
}
j:return f
e:k=l0
d=g
k:c=int32(*_u8(a,uint32(k)))
if uint32((c-58)&255)<7{goto a
}
if base.B2i32(uint32(c)<48)&base.B2i32(uint32((c-47)&255)<254)!=0{goto a
}
if c!=95{goto l
}
m:if uint32(c)<123{goto d
}
if c==126{goto d
}
a:q=37
*_u8(a,uint32(d))=uint8(q)
r=int32(*_u8(a,uint32(c&15)+uint32(_consts[88])))
*_u8(a,uint32(d)+2)=uint8(r)
s=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[88])))
*_u8(a,uint32(d)+1)=uint8(s)
h=d+3
n:l=k+1
if uint32(l)<uint32(l0+l1){k=l
d=h
goto k
}
t=0
*_u8(a,uint32(h))=uint8(t)
n=h-g
u= *_i32(a,uint32(b)+4)
if u&64!=0{j=n
goto c
}
i=n
goto f
d: *_u8(a,uint32(d))=uint8(c)
h=d+1
goto n
l:if uint32((c-91)&255)<6{goto a
}
goto m
g:base.MemoryCopy(m,f+20,g,o)
goto h
i:B= *_i32(a,uint32(b))
*_i32(a,uint32(b))=B-1
goto j
}
func Fn9409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,x,d,g,e,h,y,o,i,z,A,p,B,f,q,r int32
var s,j,k,c,b,C,t,D,E,F,l,u,G,v,w,H int32
_=z
n=0
x=m.G0
d=x-16
m.G0=d
g= *_i32(a,uint32(l0))
if g==n{goto g
}
if 1431655766<=uint32(l2){goto b
}
e= *_i32(a,uint32(g)+16)
h=e+l2*3
y= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(y){f=g
q=e
r=h
s=e
goto h
}
o=e
i=h
i:z=Fn13743(m,l0,i,0)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
p= *_i32(a,uint32(l0))
B= *_i32(a,uint32(p)+16)
f=p
q=B
r=i
s=o
h: *_i32(a,uint32(f)+16)=r
j=f+q+20
if l2!=0{goto j
}
v=j
w=f
k: *_i32(a,uint32(w)+16)=s-j+v
m.G0=d+16
return
b: *_i32(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=3
Fn13872(m,1,9513995,d)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
g:if 1431655765<uint32(l2){goto b
}
o=n
i=l2*3
goto i
c:return
j:k=l1
c=j
l:b=int32(*_u8(a,uint32(k)))
if l3!=0{goto d
}
if b!=32{goto d
}
C=43
*_u8(a,uint32(c))=uint8(C)
m:l=c+1
n:u=k+1
if uint32(u)<uint32(l1+l2){k=u
c=l
goto l
}
G= *_i32(a,uint32(l0))
v=l
w=G
goto k
d:if uint32((b-58)&255)<7{goto a
}
if base.B2i32(uint32(b)<48)&base.B2i32(uint32((b-47)&255)<254)!=0{goto a
}
if b!=95{goto o
}
e:t=b&255
if uint32(t)<123{goto f
}
if l3&base.B2i32(t==126)!=0{goto f
}
a:D=37
*_u8(a,uint32(c))=uint8(D)
E=int32(*_u8(a,uint32(b&15)+uint32(_consts[88])))
*_u8(a,uint32(c)+2)=uint8(E)
F=int32(*_u8(a,uint32(int32(uint32(b)>>4))+uint32(_consts[88])))
*_u8(a,uint32(c)+1)=uint8(F)
l=c+3
goto n
f: *_u8(a,uint32(c))=uint8(b)
goto m
o:if uint32((b-91)&255)<6{goto a
}
goto e
goto e
}
func Fn10619(m*base.Module,l0 int32){a:=m.M
var B,C,D,b,j,k,E,F,l,d,n,G,H,o,c,I int32
var p,e,q,J,K,L,N,r,f,O,P,Q,R,s,g,t int32
var S,T,u,h,v,U,V,w,i,x,W,X,Y,Z,aa,y int32
var z,A,ab,ac,ad,ae int32
B=m.G0
C=m.G4
if B-C<65536{goto b
}
D=m.G0
m.G0=D-32
b=int32(*_u8(a,uint32(l0)+868))
j= *_i32(a,uint32(l0)+724)
k= *_i32(a,uint32(j)+44)
if k!=0{goto c
}
d=j
d:n= *_i32(a,uint32(d)+20)
if n!=0{goto e
}
c=d
f:I= *_i32(a,uint32(c)+4)
if I!=0{goto g
}
g=c
h:t= *_i32(a,uint32(g)+12)
if t!=0{goto i
}
h=g
j:v= *_i32(a,uint32(h)+16)
if v!=0{goto k
}
i=h
l:x= *_i32(a,uint32(i)+24)
if x!=0{goto m
}
z=i
n:A= *_i32(a,uint32(z)+56)
if A!=0{goto o
}
p:ae=m.G0
m.G0=ae+32
return
b:base.Wasm_trap_unreachable()
for{}
c:E= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[E].(func(*base.Module,int32,int32))(m,k,b&1)
a=m.M
F=m.ExcPending
if F==0{l= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(l)+44)=0
d=l
goto d
}
a:return
e:G= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[G].(func(*base.Module,int32,int32))(m,n,b&1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(o)+20)=0
c=o
goto f
g:p=c
e=0
q=0
q:J= *_i32(a,uint32(p)+8)
K= *_i32(a,uint32(J+e))
L= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[L].(func(*base.Module,int32,int32))(m,K,b&1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r=q+1
f= *_i32(a,uint32(l0)+724)
O= *_i32(a,uint32(f)+4)
if uint32(r)<uint32(O){p=f
e=e+4
q=r
goto q
}
P= *_i32(a,uint32(f)+8)
Q= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[Q].(func(*base.Module,int32,int32))(m,P,b&1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(s)+8)=0
g=s
goto h
i:S= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[S].(func(*base.Module,int32,int32))(m,t,b&1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(u)+12)=0
h=u
goto j
k:U= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[U].(func(*base.Module,int32,int32))(m,v,b&1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(w)+16)=0
i=w
goto l
m:Fn13313(m,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+724)
Y= *_i32(a,uint32(X)+24)
Z= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[Z].(func(*base.Module,int32,int32))(m,Y,b&1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
y= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(y)+24)=0
z=y
goto n
o:ab= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[ab].(func(*base.Module,int32,int32))(m,A,b&1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(ad)+56)=0
goto p
}
func Fn10636(m*base.Module,l0 int32)int32{a:=m.M
var h,t,u,v,i,w,x,j,k,y,l,p,c,z,d,A int32
var B,C,D,E,F,e,q,f,G,g,H,I,J,K,n,L int32
var N,O,P,Q,R,S,T,U,o,r,V,b,s,W int32
var X,Y,Z,aa int64
_=O
h=0
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
i= *_i32(a,uint32(l0)+724)
w= *_i32(a,uint32(i)+8)
if w==0{b=h
goto a
}
x= *_i32(a,uint32(i)+4)
if x==0{b=h
goto a
}
j=i
k=h
h:y= *_i32(a,uint32(j)+8)
l= *_i32(a,uint32(y+k<<2))
if l!=0{goto i
}
o=j
j:r=k+1
V= *_i32(a,uint32(o)+4)
if uint32(r)<uint32(V){j=o
k=r
goto h
}
b=0
a:s=b
k:W=m.G0
m.G0=W+32
return s
g:base.Wasm_trap_unreachable()
for{}
i:p=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if p!=1{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[91]))
if c==0{goto c
}
z= *_i32(a,uint32(c))
if z==130{goto c
}
X= *_i64(a,uint32(c)+1048)
*_i64(a,uint32(c)+1048)=X+1
c:if p==0{goto d
}
d= *_i32(a,uint32(l0)+788)
if d==0{goto d
}
A= *_i32(a,uint32(d))
if A==130{goto d
}
Y= *_i64(a,uint32(d)+1048)
*_i64(a,uint32(d)+1048)=Y+1
d:B=Fn37997(m,l)
a=m.M
C= *_i32(a,uint32(l0)+864)
D= *_i32(a,uint32(C)+12)
E=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,l0,l,B)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E!=0{goto l
}
m:I= *_i32(a,uint32(l0)+708)
if I!=1{goto f
}
J= *_i32(a,uint32(l0)+864)
K= *_i32(a,uint32(J)+24)
n=m.T0[K].(func(*base.Module,int32)int32)(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if n==0{goto f
}
N= *_i32(a,uint32(n)+108)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,n,1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
f:Q= *_i32(a,uint32(l0)+864)
R= *_i32(a,uint32(Q)+32)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S!=1{goto m
}
U= *_i32(a,uint32(l0)+724)
o=U
goto j
b:return 0
l:e=1
q=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if q!=e{goto e
}
f= *(*int32)(unsafe.Add(a,_consts[91]))
if f==0{goto e
}
G= *_i32(a,uint32(f))
if G==131{goto e
}
Z= *_i64(a,uint32(f)+1056)
*_i64(a,uint32(f)+1056)=Z+1
e:if q==0{b=e
goto a
}
g= *_i32(a,uint32(l0)+788)
if g==0{b=e
goto a
}
H= *_i32(a,uint32(g))
if H==131{b=e
goto a
}
aa= *_i64(a,uint32(g)+1056)
*_i64(a,uint32(g)+1056)=aa+1
s=1
goto k
}
func Fn10854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,e,o,h,y,z,A,b,B,C,D,f,p,q,i,E int32
var F,r,j,G,H,s,I,J,k,t,l,u,c,d,v,n int32
var K,w,L,N,O,g int32
x=m.G0
e=x-16
m.G0=e
o=1
h= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0)+788)
A= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(h))
B= *_i32(a,uint32(h)+4)
C=Fn10846(m,l1,h,y,z,A,l0+700,b,B,5)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{g=o
goto c
}
f= *_i32(a,uint32(l1))
if f==0{n=1011
goto d
}
p=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(p)
if f==1{n=1016
goto d
}
q=255
if p&q==q{goto e
}
if 5<=uint32(f){goto f
}
n=1032
d: *_i32(a,uint32(e))=n
Fn10898(m,0,2,9514357,e)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
w=0
Fn10898(m,w,2,9038157,w)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
g=o
c:m.G0=e+16
return g
b:return 0
f:N=int32(*_u16(a,uint32(b)+1))
*_u16(a,uint32(l1)+14)=uint16(N)
O=int32(*_u16(a,uint32(b)+3))
*_u16(a,uint32(l1)+16)=uint16(O)
g=0
goto c
e: *_i32(a,uint32(l1)+540)=2000
i=0
E= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l1)+531)=E
F=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
*_u8(a,uint32(l1)+535)=uint8(F)
r=l1+18
j=f-1
if uint32(j)<3{d=i
goto a
}
G=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+540)=G
H=int32(*_u8(a,uint32(b)+3))
if H!=35{goto g
}
if uint32(j)<8{d=i
goto a
}
s=l1+531
I=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(s)+4)=uint8(I)
J= *_i32(a,uint32(b)+4)
*_i32(a,uint32(s))=J
k=b+9
h:t=0
l=b+1-k+j
if l==t{d=t
goto a
}
u=512
if u<=l{goto i
}
c=l
j:if c==0{d=c
goto a
}
base.MemoryCopy(m,r,k,c)
d=c
a:v=0
*_u8(a,uint32(l1)+536)=uint8(v)
*_u8(a,uint32(d+r))=uint8(v)
g=i
goto c
g:k=b+3
goto h
i:c=u
goto j
}
func Fn11065(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,c,s,g,t,u,v,w,d,x,h int32
var y,z,A,B,C,D,i,E,F,j,e,G,f,H int32
var k,I,l int64
_=F
n=m.G0
b=n-80
m.G0=b
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+32
p=Fn11538(m,o,9286865,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!= -1{goto e
}
f:m.G0=b+80
return
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[92]))
if r!=0{goto g
}
h:B=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if B==1{goto i
}
D= *_i32(a,uint32(b)+28)
*(*int32)(unsafe.Add(a,_consts[95]))=D
I= *_i64(a,uint32(b)+20)
*(*int64)(unsafe.Add(a,_consts[96]))=I
l= *_i64(a,uint32(b)+12)
*(*int64)(unsafe.Add(a,_consts[92]))=l
if base.I32_wrap_i64(l)==28090144{goto j
}
k:e= *(*int32)(unsafe.Add(a,_consts[93]))
if e!=0{goto l
}
m:f= *(*int32)(unsafe.Add(a,_consts[95]))
if f==0{goto d
}
H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
d: *_i32(a,uint32(l1)+8)=3
goto f
g:c= *(*int32)(unsafe.Add(a,_consts[93]))
if c==0{goto b
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g==0{goto n
}
u= *_i32(a,uint32(c)+4)
if u&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:Fn11603(m,28087512)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[95]))
if d==0{goto c
}
x= *_i32(a,uint32(d))
h=x-1
*_i32(a,uint32(d))=h
if h==0{goto o
}
z= *_i32(a,uint32(d)+4)
if z&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[95]))=0
k=0
*(*int64)(unsafe.Add(a,_consts[96]))=k
*(*int64)(unsafe.Add(a,_consts[92]))=k
goto h
n:Fn13596(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
o:Fn13596(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
i:Fn11603(m,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
j:i=Fn11446(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28087512
j= *(*int32)(unsafe.Add(a,_consts[92]))
base.MemoryCopy(m,i,j,int32(156))
*_i32(a,uint32(j)+8)=0
*(*int32)(unsafe.Add(a,_consts[92]))=i
goto k
l:G= *_i32(a,uint32(e))
*_i32(a,uint32(e))=G+1
goto m
}
func Fn11280(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,b,g,o,p,d,e,q,h,r,i,c,s,t,u,v int32
var w,x,y,z,A,j,B,C,D,E,F,G,k,f,H,l int32
n=m.G0
b=n-96
m.G0=b
g= *_i32(a,uint32(l0)+4)
Fn11274(m,g,l4,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+24))
if p==0{goto d
}
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if d!=0{goto e
}
f:r=0
*_u8(a,uint32(d+h))=uint8(r)
i=4
*_i32(a,uint32(b)+72)=i
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(l3)
*_i32(a,uint32(b)+56)=i
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l2)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
c=Fn11437(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
t=0
*_u8(a,uint32(c)+25)=uint8(t)
u= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(c)+20)=u
v=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
*_u8(a,uint32(c)+24)=uint8(v)
w= *_i32(a,uint32(b)+16)
x=Fn12025(m,w,c,b+80,3,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(c)+4))
if z&64!=0{goto b
}
A= *_i32(a,uint32(c))
j=A-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:Fn13803(m,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13803(m,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if x== -1{goto g
}
k=int32(*_u8(a,uint32(b)+88))
if k&254!=2{f=0
goto c
}
f=base.B2i32(k==3)
c:Fn13803(m,b+80)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=f
h:m.G0=b+96
return l
a:return 0
d:l=0
goto h
e:base.MemoryCopy(m,h,l1,d)
goto f
g:E= *_i32(a,uint32(g)+12)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b))=F+20
Fn11192(m,l0,l4,8,2,1,39,9602236,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
goto c
}
func Fn11816(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,W,d,b,h,i,X,C,f,D,n,c,j,o,Y,p int32
var q,E,Z,F,aa,G,r,H,s,I,k,ab,ac,J,t,u int32
var K,ad,L,ae,N,v,O,w,af,e,ag,P,x,y,Q,ah int32
var R,ai,S,z,T,A,aj,B,U,V,ak,al,g,am,an int32
l=0
W=m.G0
d=W-32
m.G0=d
b=l0+20
h= *_i32(a,uint32(l0)+16)
if h==l{f=l
goto c
}
i=h
i:X=int32(*_u8(a,uint32(i+(b-1))))
if 92!=X{goto j
}
f=b+i-1
c:D=f+1
if f!=0{goto k
}
n=b
l:if f!=0{goto m
}
c=h
n:j=23688488
o=8787396
o:Y= *_i32(a,uint32(j-4))
if Y==c{goto p
}
q:I= *_i32(a,uint32(j))
if I!=0{j=j+8
o=I
goto o
}
k= *_i32(a,uint32(l0)+16)
switch k{case 0:goto a
case 1:goto r
default:}
ac=int32(*_u16(a,uint32(k+b-2)))
if ac==24412{g=9395851
goto b
}
if k==3{goto s
}
e=k
t:if 4<=uint32(e){goto u
}
if e==2{goto v
}
B=e
w:if uint32(B)<3{goto a
}
U=B
x:V=U+b-3
ak=int32(*_u16(a,uint32(V)))
al=int32(*_u8(a,uint32(V+2)))
if ak^26972|(al^115)!=0{goto a
}
y:g=9383590
b: *_i32(a,uint32(d)+16)=l1
Fn13870(m,8192,g,d+16)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
a:m.G0=d+32
return
j:C=i-1
if C!=0{i=C
goto i
}
f=l
goto c
k:n=D
goto l
m:c=h+b-D
goto n
z: *_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=l0
Fn13872(m,64,9026043,d)
a=m.M
an=m.ExcPending
if an!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
p:if n==o{goto A
}
if c==0{goto e
}
p=n
q=o
E=c
B:Z=int32(*_u8(a,uint32(p)))
F=int32(*_u8(a,uint32(Z)+uint32(_consts[99])))
aa=int32(*_u8(a,uint32(q)))
G=int32(*_u8(a,uint32(aa)+uint32(_consts[99])))
if F==G{goto C
}
s=F-G
f:if s==0{goto z
}
goto q
A:s=0
goto f
e:s=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto f
C:r=1
H=E-r
if H!=0{p=p+r
q=q+r
E=H
goto B
}
goto e
r:ab=int32(*_u8(a,uint32(b)))
if ab!=95{goto a
}
g=9395851
goto b
s:J=8511091
if b==J{goto D
}
t=b
u=J
K=3
E:ad=int32(*_u8(a,uint32(t)))
L=int32(*_u8(a,uint32(ad)+uint32(_consts[99])))
ae=int32(*_u8(a,uint32(u)))
N=int32(*_u8(a,uint32(ae)+uint32(_consts[99])))
if L==N{goto F
}
w=L-N
g:if w==0{g=9383548
goto b
}
af= *_i32(a,uint32(l0)+16)
e=af
goto t
D:w=0
goto g
G:w=0
goto g
F:v=1
O=K-v
if O!=0{t=t+v
u=u+v
K=O
goto E
}
goto G
u:ag= *_i32(a,uint32(e+b-4))
if ag!=1952803932{U=e
goto x
}
g=9383548
goto b
v:P=8574602
if b==P{goto H
}
x=b
y=P
Q=2
I:ah=int32(*_u8(a,uint32(x)))
R=int32(*_u8(a,uint32(ah)+uint32(_consts[99])))
ai=int32(*_u8(a,uint32(y)))
S=int32(*_u8(a,uint32(ai)+uint32(_consts[99])))
if R==S{goto J
}
A=R-S
h:if A==0{goto y
}
aj= *_i32(a,uint32(l0)+16)
B=aj
goto w
H:A=0
goto h
K:A=0
goto h
J:z=1
T=Q-z
if T!=0{x=x+z
y=y+z
Q=T
goto I
}
goto K
d:return
}
func Fn11965(m*base.Module,l0 int32){a:=m.M
var r,s,t,c,u,v,e,w,x,y,z,A,f,g,B,C int32
var h,i,j,D,k,b,l,E,n,F,o,d,G,p,H,q int32
var I,J,K,L,N,O,P int32
_,_=I,K
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
if l0!=0{goto f
}
h= *(*int32)(unsafe.Add(a,_consts[100]))
if h==0{goto g
}
i=h
h:j= *(*int32)(unsafe.Add(a,_consts[101]))
if j!=0{goto i
}
b=i
j:l= *_i32(a,uint32(b)+12)
if l==0{goto a
}
E=int32(*_u8(a,uint32(l)))
if E==1{goto a
}
n= *_i32(a,uint32(b))
F=int32(*_u8(a,uint32(n)+24))
if F==149{goto a
}
*(*int32)(unsafe.Add(a,_consts[102]))=n
*_i32(a,uint32(b))=28089832
a:P=m.G0
m.G0=P+32
return
e:base.Wasm_trap_unreachable()
for{}
k:Fn13872(m,16,8932773,0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:G=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if G==0{goto c
}
p= *_i32(a,uint32(d)+16)
if p==28091176{goto c
}
if p==28091552{goto c
}
Fn13881(m)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[21]))
if q==0{goto a
}
I=Fn11966(m,q,1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
g:o= *(*int32)(unsafe.Add(a,_consts[21]))
if o==0{goto k
}
d=o
goto d
f:c= *(*int32)(unsafe.Add(a,_consts[21]))
if c!=0{goto l
}
Fn11962(m,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[21]))=l0
f= *(*int32)(unsafe.Add(a,_consts[100]))
if f!=0{i=f
goto h
}
g= *_i32(a,uint32(l0)+16)
B= *(*int32)(unsafe.Add(a,_consts[104]))
if g==B{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[105]))
if g!=C{d=l0
goto d
}
goto a
l:u= *_i32(a,uint32(c)+16)
if u==28091176{goto m
}
Fn11962(m,l0,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[21]))=l0
goto a
m:v= *_i32(a,uint32(l0))
e=v-1
*_i32(a,uint32(l0))=e
if e==0{goto n
}
x= *_i32(a,uint32(l0)+4)
if x&-1008!=0{goto a
}
Fn13207(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
n:Fn13596(m,l0)
a=m.M
w=m.ExcPending
if w==0{goto a
}
b:return
i:m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[100]))
if k==0{goto a
}
b=k
goto j
c:K=Fn11966(m,d,1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
Fn13860(m)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12198(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,w,j,x,y,z,A,d,b,e,B,k,C,l int32
var D,E,F,f,G,n,H,o,I,J,K,L,p,N,q,O int32
var P,r,s,Q,R,S,t,u,T,v,U,V,g int32
_,_=O,R
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
h=l0+c
i=int32(*_u8(a,uint32(h)+8))
w= *_i32(a,uint32(l1)+8)
j=l0+w
x=int32(*_u8(a,uint32(j)+8))
if i!=x{goto g
}
if uint32(i)<4{goto h
}
y=Fn13691(m,h,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l1)+4)
d=A
b=y
b:e=l0+d
B=int32(*_u8(a,uint32(e)+9))
if B==0{goto c
}
k= *_i32(a,uint32(e))
C= *_i32(a,uint32(k))
l=C-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
D= *_i32(a,uint32(e))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:F= *_i32(a,uint32(l1)+8)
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
if J!=0{goto a
}
d:K= *(*int32)(unsafe.Add(a,_consts[21]))
if K!=0{goto i
}
p=int32(*_u8(a,uint32(l1)+27))
if p!=18{goto j
}
if b!=0{goto k
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[106]))
r=P-1
*(*int32)(unsafe.Add(a,_consts[106]))=r
s= *_i32(a,uint32(l1)+36)
if r==0{goto l
}
m:Q=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if Q==1{v=s
goto e
}
g=s
f:return g
g:d=c
b=0
goto b
h:d=c
b=1
goto b
a:return 0
i:L= *_i32(a,uint32(l0))
return L
e:U=Fn12112(m,l0,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=U
goto f
n:if b==0{goto o
}
R=27830836
S= *(*int32)(unsafe.Add(a,_consts[106]))
t=S-1
*(*int32)(unsafe.Add(a,_consts[106]))=t
u= *_i32(a,uint32(l1)+36)
if t==0{goto p
}
q:T=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if T!=1{g=u
goto f
}
v=u
goto e
j:if p==34{goto n
}
N= *_i32(a,uint32(l1)+12)
if b!=0{goto r
}
q=2
s: *_i32(a,uint32(l0+N)+8)=q
return l1+28
r:q=3
goto s
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
o:return l1+56
p: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn12204(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,w,j,x,y,z,A,d,b,e,B,k,C,l int32
var D,E,F,f,G,n,H,o,I,J,K,L,p,N,q,O int32
var P,r,s,Q,R,S,t,u,T,v,U,V,g int32
_,_=O,R
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
h=l0+c
i=int32(*_u8(a,uint32(h)+8))
w= *_i32(a,uint32(l1)+8)
j=l0+w
x=int32(*_u8(a,uint32(j)+8))
if i!=x{goto g
}
if uint32(i)<4{goto h
}
y=Fn13691(m,h,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l1)+4)
d=A
b=y^1
b:e=l0+d
B=int32(*_u8(a,uint32(e)+9))
if B==0{goto c
}
k= *_i32(a,uint32(e))
C= *_i32(a,uint32(k))
l=C-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
D= *_i32(a,uint32(e))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:F= *_i32(a,uint32(l1)+8)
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
if J!=0{goto a
}
d:K= *(*int32)(unsafe.Add(a,_consts[21]))
if K!=0{goto i
}
p=int32(*_u8(a,uint32(l1)+27))
if p!=18{goto j
}
if b!=0{goto k
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[106]))
r=P-1
*(*int32)(unsafe.Add(a,_consts[106]))=r
s= *_i32(a,uint32(l1)+36)
if r==0{goto l
}
m:Q=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if Q==1{v=s
goto e
}
g=s
f:return g
g:d=c
b=1
goto b
h:d=c
b=0
goto b
a:return 0
i:L= *_i32(a,uint32(l0))
return L
e:U=Fn12112(m,l0,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=U
goto f
n:if b==0{goto o
}
R=27830836
S= *(*int32)(unsafe.Add(a,_consts[106]))
t=S-1
*(*int32)(unsafe.Add(a,_consts[106]))=t
u= *_i32(a,uint32(l1)+36)
if t==0{goto p
}
q:T=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if T!=1{g=u
goto f
}
v=u
goto e
j:if p==34{goto n
}
N= *_i32(a,uint32(l1)+12)
if b!=0{goto r
}
q=2
s: *_i32(a,uint32(l0+N)+8)=q
return l1+28
r:q=3
goto s
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
o:return l1+56
p: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn12211(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,p,q,r,D,d,e,E,F,g,G,s,h,i int32
var j,t,u,v,k,w,l,H,I,f,J,x,K,y,L,N int32
var O,P,Q,R,z,A,S,T,U,B int32
var V,W,X,Y int64
var Z,aa,ab,ac,n,o float64
_=Q
c= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
b=l0+C
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto k
}
W= *_i64(a,uint32(b))
X= *_i64(a,uint32(c))
if W!=X{goto c
}
f:return l1+56
g:return B
c:Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[106]))
z=R-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:S=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if S!=1{B=A
goto g
}
T=Fn12112(m,l0,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return T
b:O=Fn12209(m,l0,l1,b,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=O
goto g
n:D=int32(*_u8(a,uint32(c)+8))
if D!=6{goto b
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(b)+9))
if J==0{goto i
}
x= *_i32(a,uint32(b))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
L= *_i32(a,uint32(b))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i:if f!=0{goto f
}
goto c
e:if base.F64_eq(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto t
}
ab= *_f64(a,uint32(b))
ac= *_f64(a,uint32(c))
n=ab
o=ac
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
V= *_i64(a,uint32(b))
Z= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(V)
o=Z
goto e
t:if r!=4{goto b
}
aa= *_f64(a,uint32(b))
Y= *_i64(a,uint32(c))
n=aa
o=base.F64_convert_i64_s(Y)
goto e
u:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
goto d
o:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12212(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,p,q,r,D,d,e,E,F,g,G,s,h,i int32
var j,t,u,v,k,w,l,H,I,f,J,x,K,y,L,N int32
var O,P,Q,R,z,A,S,T,U,B int32
var V,W,X,Y int64
var Z,aa,ab,ac,n,o float64
_=Q
c= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
b=l0+C
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto k
}
W= *_i64(a,uint32(b))
X= *_i64(a,uint32(c))
if W!=X{goto c
}
f:Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[106]))
z=R-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:S=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if S!=1{B=A
goto g
}
T=Fn12112(m,l0,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return T
g:return B
b:O=Fn12209(m,l0,l1,b,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=O
goto g
c:return l1+56
n:D=int32(*_u8(a,uint32(c)+8))
if D!=6{goto b
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(b)+9))
if J==0{goto i
}
x= *_i32(a,uint32(b))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
L= *_i32(a,uint32(b))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i:if f!=0{goto f
}
goto c
e:if base.F64_eq(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto t
}
ab= *_f64(a,uint32(b))
ac= *_f64(a,uint32(c))
n=ab
o=ac
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
V= *_i64(a,uint32(b))
Z= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(V)
o=Z
goto e
t:if r!=4{goto b
}
aa= *_f64(a,uint32(b))
Y= *_i64(a,uint32(c))
n=aa
o=base.F64_convert_i64_s(Y)
goto e
u:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
goto d
o:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12213(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,C,c,p,q,r,D,d,e,E,F,g,G,s,h int32
var i,j,t,u,v,k,w,l,H,I,f,J,x,K,y,L int32
var N,O,z,P,A,Q,R,S,T,U,V int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
B= *_i32(a,uint32(l1)+8)
b=l0+B
C= *_i32(a,uint32(l1)+4)
c=l0+C
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X!=Y{goto c
}
f:V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=3
return l1+28
a:T=Fn12209(m,l0,l1,c,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
return T
c:S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=2
return l1+28
l:D=int32(*_u8(a,uint32(b)+8))
if D!=6{goto a
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto m
}
n:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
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
o:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto p
}
l=u-v
g:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(c)+9))
if J==0{goto h
}
x= *_i32(a,uint32(c))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
L= *_i32(a,uint32(c))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
h:O=int32(*_u8(a,uint32(b)+9))
if O==0{goto i
}
z= *_i32(a,uint32(b))
P= *_i32(a,uint32(z))
A=P-1
*_i32(a,uint32(z))=A
if A!=0{goto i
}
Q= *_i32(a,uint32(b))
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
i:if f!=0{goto f
}
goto c
e:if base.F64_eq(o,n)!=0{goto f
}
goto c
q:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto r
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto q
case 1:goto l
default:goto a
}
k:if q!=5{goto a
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
r:if r!=4{goto a
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
s:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
f=H
goto d
m:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto s
}
goto n
p:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto o
}
l=h
goto g
b:return 0
}
func Fn12221(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,c,p,q,r,E,d,e,F,G,g,H,s,h int32
var i,j,t,u,v,k,w,l,I,J,f,K,x,L,y,N int32
var O,P,Q,R,S,z,A,T,U,V,B int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
_=R
C= *_i32(a,uint32(l1)+8)
b=l0+C
D= *_i32(a,uint32(l1)+4)
c=l0+D
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X!=Y{goto c
}
f:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[106]))
z=S-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:T=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if T!=1{B=A
goto g
}
U=Fn12112(m,l0,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return U
g:return B
b:P=Fn12209(m,l0,l1,c,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
B=P
goto g
c:return l1+56
n:E=int32(*_u8(a,uint32(b)+8))
if E!=6{goto b
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
F=int32(*_i8(a,uint32(d)+20))
if F<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(e)+16)
if g!=H{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:K=int32(*_u8(a,uint32(b)+9))
if K==0{goto i
}
x= *_i32(a,uint32(b))
L= *_i32(a,uint32(x))
y=L-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i:if f!=0{goto f
}
goto c
e:if base.F64_eq(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto t
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
t:if r!=4{goto b
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
u:I=Fn13716(m,d,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I
goto d
o:G=int32(*_i8(a,uint32(e)+20))
if G<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12228(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,p,q,r,D,d,e,E,F,g,G,s,h,i int32
var j,t,u,v,k,w,l,H,I,f,J,x,K,y,L,N int32
var O,P,Q,R,z,A,S,T,U,B int32
var V,W,X,Y int64
var Z,aa,ab,ac,n,o float64
_=Q
c= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
b=l0+C
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto k
}
W= *_i64(a,uint32(b))
X= *_i64(a,uint32(c))
if W==X{goto c
}
f:return l1+56
g:return B
c:Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[106]))
z=R-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:S=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if S!=1{B=A
goto g
}
T=Fn12112(m,l0,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return T
b:O=Fn12226(m,l0,l1,b,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=O
goto g
n:D=int32(*_u8(a,uint32(c)+8))
if D!=6{goto b
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(b)+9))
if J==0{goto i
}
x= *_i32(a,uint32(b))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
L= *_i32(a,uint32(b))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i:if f==0{goto f
}
goto c
e:if base.F64_ne(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto t
}
ab= *_f64(a,uint32(b))
ac= *_f64(a,uint32(c))
n=ab
o=ac
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
V= *_i64(a,uint32(b))
Z= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(V)
o=Z
goto e
t:if r!=4{goto b
}
aa= *_f64(a,uint32(b))
Y= *_i64(a,uint32(c))
n=aa
o=base.F64_convert_i64_s(Y)
goto e
u:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
goto d
o:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12229(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,p,q,r,D,d,e,E,F,g,G,s,h,i int32
var j,t,u,v,k,w,l,H,I,f,J,x,K,y,L,N int32
var O,P,Q,R,z,A,S,T,U,B int32
var V,W,X,Y int64
var Z,aa,ab,ac,n,o float64
_=Q
c= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
b=l0+C
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto k
}
W= *_i64(a,uint32(b))
X= *_i64(a,uint32(c))
if W==X{goto c
}
f:Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[106]))
z=R-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:S=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if S!=1{B=A
goto g
}
T=Fn12112(m,l0,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return T
g:return B
b:O=Fn12226(m,l0,l1,b,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=O
goto g
c:return l1+56
n:D=int32(*_u8(a,uint32(c)+8))
if D!=6{goto b
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(c))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(b)+9))
if J==0{goto i
}
x= *_i32(a,uint32(b))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
L= *_i32(a,uint32(b))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i:if f==0{goto f
}
goto c
e:if base.F64_ne(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(c)+8))
if r!=5{goto t
}
ab= *_f64(a,uint32(b))
ac= *_f64(a,uint32(c))
n=ab
o=ac
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
V= *_i64(a,uint32(b))
Z= *_f64(a,uint32(c))
n=base.F64_convert_i64_s(V)
o=Z
goto e
t:if r!=4{goto b
}
aa= *_f64(a,uint32(b))
Y= *_i64(a,uint32(c))
n=aa
o=base.F64_convert_i64_s(Y)
goto e
u:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
goto d
o:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12230(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,C,c,p,q,r,D,d,e,E,F,g,G,s,h int32
var i,j,t,u,v,k,w,l,H,I,f,J,x,K,y,L int32
var N,O,z,P,A,Q,R,S,T,U,V int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
B= *_i32(a,uint32(l1)+8)
b=l0+B
C= *_i32(a,uint32(l1)+4)
c=l0+C
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X==Y{goto c
}
f:V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=3
return l1+28
a:T=Fn12226(m,l0,l1,c,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
return T
c:S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=2
return l1+28
l:D=int32(*_u8(a,uint32(b)+8))
if D!=6{goto a
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
E=int32(*_i8(a,uint32(d)+20))
if E<=57{goto m
}
n:g= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(e)+16)
if g!=G{f=0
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
o:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto p
}
l=u-v
g:f=base.B2i32(l==0)
d:J=int32(*_u8(a,uint32(c)+9))
if J==0{goto h
}
x= *_i32(a,uint32(c))
K= *_i32(a,uint32(x))
y=K-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
L= *_i32(a,uint32(c))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
h:O=int32(*_u8(a,uint32(b)+9))
if O==0{goto i
}
z= *_i32(a,uint32(b))
P= *_i32(a,uint32(z))
A=P-1
*_i32(a,uint32(z))=A
if A!=0{goto i
}
Q= *_i32(a,uint32(b))
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
i:if f==0{goto f
}
goto c
e:if base.F64_ne(o,n)!=0{goto f
}
goto c
q:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto r
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto q
case 1:goto l
default:goto a
}
k:if q!=5{goto a
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
r:if r!=4{goto a
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
s:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
f=H
goto d
m:F=int32(*_i8(a,uint32(e)+20))
if F<58{goto s
}
goto n
p:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto o
}
l=h
goto g
b:return 0
}
func Fn12238(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,c,p,q,r,E,d,e,F,G,g,H,s,h int32
var i,j,t,u,v,k,w,l,I,J,f,K,x,L,y,N int32
var O,P,Q,R,S,z,A,T,U,V,B int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
_=R
C= *_i32(a,uint32(l1)+8)
b=l0+C
D= *_i32(a,uint32(l1)+4)
c=l0+D
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X==Y{goto c
}
f:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[106]))
z=S-1
*(*int32)(unsafe.Add(a,_consts[106]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:T=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if T!=1{B=A
goto g
}
U=Fn12112(m,l0,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return U
g:return B
b:P=Fn12226(m,l0,l1,c,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
B=P
goto g
c:return l1+56
n:E=int32(*_u8(a,uint32(b)+8))
if E!=6{goto b
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
F=int32(*_i8(a,uint32(d)+20))
if F<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(e)+16)
if g!=H{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:K=int32(*_u8(a,uint32(b)+9))
if K==0{goto i
}
x= *_i32(a,uint32(b))
L= *_i32(a,uint32(x))
y=L-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i:if f==0{goto f
}
goto c
e:if base.F64_ne(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto t
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
t:if r!=4{goto b
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
u:I=Fn13716(m,d,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I
goto d
o:G=int32(*_i8(a,uint32(e)+20))
if G<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12265(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,d,x,h,y,z,b,g,p,A,B,i,C,D,E,F int32
var G,q,H,j,I,c,k,J,r,K,f,l,L,N,n,s int32
var O,e,P,t,Q,R,S,T,o,U,u,V,v,W,X,Y int32
w=m.G0
d=w-16
m.G0=d
*_i32(a,uint32(l0))=l1
x= *_i32(a,uint32(l1)+4)
h=l0+x
y=int32(*_u8(a,uint32(h)+8))
if y==12{goto f
}
b=h
g:g= *_i32(a,uint32(l1)+8)
p=0
*_i32(a,uint32(d)+12)=p
A=int32(*_u8(a,uint32(b)+9))
if A==p{c=b
goto c
}
B=int32(*_u8(a,uint32(b)+8))
if B==10{goto h
}
j=b
i:I= *_i32(a,uint32(j))
*_i32(a,uint32(d)+12)=I
c=j
c:k= *_i32(a,uint32(g))
J= *_i32(a,uint32(g)+4)
r= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(c)+4)=J
*_i32(a,uint32(c))=k
if r&65280==0{f=c
goto d
}
K= *_i32(a,uint32(k))
*_i32(a,uint32(k))=K+1
f=c
d:l= *_i32(a,uint32(f))
L= *_i32(a,uint32(f)+4)
N= *_i32(a,uint32(l1)+12)
n=l0+N
s= *_i32(a,uint32(f)+8)
*_i32(a,uint32(n)+8)=s
*_i32(a,uint32(n)+4)=L
*_i32(a,uint32(n))=l
if s&65280!=0{goto j
}
k:e= *_i32(a,uint32(d)+12)
if e==0{goto a
}
P= *_i32(a,uint32(e))
t=P-1
*_i32(a,uint32(e))=t
if t==0{goto l
}
R= *_i32(a,uint32(e)+4)
if R&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
a:T= *_i32(a,uint32(l1)+4)
o=l0+T
U=int32(*_u8(a,uint32(o)+9))
if U==0{goto e
}
u= *_i32(a,uint32(o))
V= *_i32(a,uint32(u))
v=V-1
*_i32(a,uint32(u))=v
if v!=0{goto e
}
W= *_i32(a,uint32(o))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
e:Y= *_i32(a,uint32(l0))
m.G0=d+16
return Y+28
f:z= *_i32(a,uint32(h))
b=z
goto g
h:i= *_i32(a,uint32(b))
C= *_i32(a,uint32(i)+24)
if C!=0{goto m
}
q=i+8
H=int32(*_u8(a,uint32(i)+17))
if H==0{c=q
goto c
}
j=q
goto i
m:D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D)+4)
F=Fn12092(m,b,g,1,int32(uint32(E)>>31),d+12)
a=m.M
G=m.ExcPending
if G==0{f=F
goto d
}
b:return 0
j:O= *_i32(a,uint32(l))
*_i32(a,uint32(l))=O+1
goto k
l:Fn13802(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
goto a
}
func Fn12423(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,q,r,h,i,s,b,j,t,k,l,u,v,w,x int32
var y,z,A,B,C,D,E,c,F,G,H,I,n,J,o,K int32
var L,d int32
var e,N,p float64
var O,P int64
_,_=q,H
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(f)+8)
if g==3{goto g
}
if uint32(g)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=f
i:j=int32(*_u8(a,uint32(b)+8))
if j!=10{goto j
}
B= *_i32(a,uint32(b))
b=B+8
goto i
g:return l1+28
c:return d
d:K=Fn12112(m,l0,o)
a=m.M
L=m.ExcPending
if L!=0{goto e
}
d=K
goto c
h:q=27830836
r= *(*int32)(unsafe.Add(a,_consts[106]))
h=r-1
*(*int32)(unsafe.Add(a,_consts[106]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto k
}
l:s=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if s==1{o=i
goto d
}
d=i
goto c
k: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
f:F= *(*int32)(unsafe.Add(a,_consts[21]))
if F!=0{goto m
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[106]))
n=I-1
*(*int32)(unsafe.Add(a,_consts[106]))=n
if n==0{goto n
}
o:J=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if J!=1{d=c
goto c
}
o=c
goto d
a:c=l1+28
goto f
b:E= *_i32(a,uint32(l1)+8)
c=E
goto f
p:P= *_i64(a,uint32(b))
if P!=0{goto a
}
goto b
q:C= *_i32(a,uint32(b))
D= *_i32(a,uint32(C)+24)
if D==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto p
case 2:goto r
case 3:goto s
case 4:case 5:goto t
case 6:goto u
default:goto b
}
goto q
u:A= *_i32(a,uint32(b))
O= *_i64(a,uint32(A)+8)
if O!=0{goto a
}
goto b
t:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+20)
x= *_i32(a,uint32(w)+72)
if x==3658{goto a
}
y=Fn13669(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
if y!=0{goto a
}
goto b
s:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
u=int32(*_u8(a,uint32(k)+20))
if u!=48{goto a
}
goto b
r:e= *_f64(a,uint32(b))
if base.F64_ne(e,e)!=0{goto v
}
p=e
w:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
v:Fn13644(m,18)
a=m.M
t=m.ExcPending
if t==0{N= *_f64(a,uint32(b))
p=N
goto w
}
e:return 0
m:G= *_i32(a,uint32(l0))
return G
n: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn12426(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,q,r,h,i,s,b,j,t,k,l,u,v,w,x int32
var y,z,A,B,C,D,E,c,F,G,H,I,n,J,o,K int32
var L,d int32
var e,N,p float64
var O,P int64
_,_=q,H
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(f)+8)
if g==3{goto g
}
if uint32(g)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=f
i:j=int32(*_u8(a,uint32(b)+8))
if j!=10{goto j
}
B= *_i32(a,uint32(b))
b=B+8
goto i
c:return d
d:K=Fn12112(m,l0,o)
a=m.M
L=m.ExcPending
if L!=0{goto e
}
d=K
goto c
g:q=27830836
r= *(*int32)(unsafe.Add(a,_consts[106]))
h=r-1
*(*int32)(unsafe.Add(a,_consts[106]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto k
}
l:s=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if s==1{o=i
goto d
}
d=i
goto c
k: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
h:return l1+28
f:F= *(*int32)(unsafe.Add(a,_consts[21]))
if F!=0{goto m
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[106]))
n=I-1
*(*int32)(unsafe.Add(a,_consts[106]))=n
if n==0{goto n
}
o:J=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if J!=1{d=c
goto c
}
o=c
goto d
a:E= *_i32(a,uint32(l1)+8)
c=E
goto f
b:c=l1+28
goto f
p:P= *_i64(a,uint32(b))
if P!=0{goto a
}
goto b
q:C= *_i32(a,uint32(b))
D= *_i32(a,uint32(C)+24)
if D==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto p
case 2:goto r
case 3:goto s
case 4:case 5:goto t
case 6:goto u
default:goto b
}
goto q
u:A= *_i32(a,uint32(b))
O= *_i64(a,uint32(A)+8)
if O!=0{goto a
}
goto b
t:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+20)
x= *_i32(a,uint32(w)+72)
if x==3658{goto a
}
y=Fn13669(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
if y!=0{goto a
}
goto b
s:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
u=int32(*_u8(a,uint32(k)+20))
if u!=48{goto a
}
goto b
r:e= *_f64(a,uint32(b))
if base.F64_ne(e,e)!=0{goto v
}
p=e
w:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
v:Fn13644(m,18)
a=m.M
t=m.ExcPending
if t==0{N= *_f64(a,uint32(b))
p=N
goto w
}
e:return 0
m:G= *_i32(a,uint32(l0))
return G
n: *(*int32)(unsafe.Add(a,_consts[106]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn12521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,e,v,f,h,w,k,x,c,l,n,y,g,z,A,B int32
var i,C,o,D,p,E,F,d,G,q,H,I,j,J,r,K int32
var b,L,N,O,P,Q,R,s,S,t,T,U,V int32
var W,X int64
u=m.G0
e=u-16
m.G0=e
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
f=l0+v
h=int32(*_u8(a,uint32(f)+8))
w=int32(*_u8(a,uint32(l1)+16))
if w&1!=0{goto d
}
if h&255!=10{b=f
goto a
}
d= *_i32(a,uint32(f))
G= *_i32(a,uint32(d))
q=G-1
*_i32(a,uint32(d))=q
if q==0{goto e
}
j=d+8
J=int32(*_u8(a,uint32(d)+17))
if J==0{b=j
goto a
}
r= *_i32(a,uint32(j))
K= *_i32(a,uint32(r))
*_i32(a,uint32(r))=K+1
b=j
a:L= *_i32(a,uint32(l1)+12)
N= *_i32(a,uint32(l0+L))
O=Fn13301(m,N,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto c
}
Fn12079(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R=int32(*_u8(a,uint32(b)+9))
if R==0{goto c
}
s= *_i32(a,uint32(b))
S= *_i32(a,uint32(s))
t=S-1
*_i32(a,uint32(s))=t
if t!=0{goto c
}
T= *_i32(a,uint32(b))
Fn13802(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c:V= *_i32(a,uint32(l0))
m.G0=e+16
return V+28
d:if h&255==12{goto f
}
c=f
l=h
g:if l&255==10{goto h
}
g=Fn11437(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(g))=111669149698
W= *_i64(a,uint32(c))
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g)+24)=0
*_i32(a,uint32(g)+16)=A
*_i64(a,uint32(g)+8)=W
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=g
i:B= *_i32(a,uint32(l1)+4)
i=l0+B
C=int32(*_u8(a,uint32(i)+9))
if C==0{b=c
goto a
}
o= *_i32(a,uint32(i))
D= *_i32(a,uint32(o))
p=D-1
*_i32(a,uint32(o))=p
if p!=0{b=c
goto a
}
E= *_i32(a,uint32(i))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=c
goto a
f:k= *_i32(a,uint32(f))
x=int32(*_u8(a,uint32(k)+8))
c=k
l=x
goto g
h:n= *_i32(a,uint32(c))
y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=y+1
goto i
b:return 0
e:X= *_i64(a,uint32(d)+8)
H= *_i32(a,uint32(d)+16)
*_i32(a,uint32(e)+8)=H
*_i64(a,uint32(e))=X
Fn11458(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=e
goto a
}
func Fn12711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,c,k,l,n,v,w,h,o,x,f,y,p,z int32
var d,i,b,A,B,j,C,D,E,e,F,G,g,H,I,J int32
var K,L,q,N,O,r,P,Q int32
var R int64
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
c=u-16
m.G0=c
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+8)
l=l0+k
n=int32(*_u8(a,uint32(l)+8))
if n==0{goto e
}
h=l
o=n
f:x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
f= *_i32(a,uint32(l0)+16)
if o&255==6{goto g
}
p=Fn13655(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=p
i=p
h:b=l0+x
A= *_i32(a,uint32(f)+20)
B= *_i32(a,uint32(A)+36)
j=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,5,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto i
}
L=int32(*_u8(a,uint32(j)+8))
switch L{case 0:goto j
default:q=j
case 15:goto k
}
l: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=q
a:if d==0{goto c
}
N=int32(*_u8(a,uint32(d)+4))
if N&64!=0{goto c
}
O= *_i32(a,uint32(d))
r=O-1
*_i32(a,uint32(d))=r
if r!=0{goto c
}
Fn11415(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:Q= *_i32(a,uint32(l0))
m.G0=c+16
return Q+28
d:base.Wasm_trap_unreachable()
for{}
e:Fn12090(m,k,l0)
a=m.M
v=m.ExcPending
if v==0{w=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
h=28089048
o=w
goto f
}
b:return 0
g:y= *_i32(a,uint32(h))
d=0
i=y
goto h
i:D= *_i32(a,uint32(f)+20)
E= *_i32(a,uint32(D)+20)
e=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,5,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if b==e{goto m
}
K= *(*int32)(unsafe.Add(a,_consts[21]))
if K==0{q=e
goto l
}
*_i32(a,uint32(b)+8)=15
goto a
m:G=int32(*_u8(a,uint32(e)+8))
if G!=10{goto a
}
g= *_i32(a,uint32(e))
H= *_i32(a,uint32(g))
if H!=1{goto a
}
R= *_i64(a,uint32(g)+8)
I= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=I
*_i64(a,uint32(e))=R
Fn11458(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
j: *_i32(a,uint32(b)+8)=1
goto a
k: *_i32(a,uint32(b)+8)=15
goto a
}
func Fn12855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,b,r,s,t,c,u,v,w,i,x,y,z,A,j,k int32
var l,B,f,n,C,d,g,o,D,h,e,E,F,G,H,I int32
var J,K,L,N,p,O,P,Q,R,S int32
_=K
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=r+1
s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(s)+20)
c=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,0,l2,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[21]))
if v!=0{goto f
}
j= *_i32(a,uint32(c)+8)
if j&65280==0{d=c
goto c
}
if j&255==10{goto g
}
f=c
h:n= *_i32(a,uint32(f))
C= *_i32(a,uint32(n))
*_i32(a,uint32(n))=C+1
d=f
c:g= *_i32(a,uint32(d)+8)
o= *_i32(a,uint32(d)+4)
D= *_i32(a,uint32(l3)+12)
h=l4+D
e= *_i32(a,uint32(d))
*_i32(a,uint32(h))=e
*_i32(a,uint32(h)+4)=o
*_i32(a,uint32(h)+8)=g
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=e
if g&65280!=0{goto i
}
j:F=int32(*_u8(a,uint32(l3)+24))
if F&1==0{goto k
}
Fn13704(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l:I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(I)+24)
K=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0))
p=N-1
*_i32(a,uint32(l0))=p
if p==0{goto m
}
P= *_i32(a,uint32(l0)+4)
if P&-1008!=0{goto b
}
Fn13207(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:Fn13803(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c!=b+16{goto d
}
Fn13803(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:m.G0=b+32
return
a:return
f:w= *_i32(a,uint32(l0))
i=w-1
*_i32(a,uint32(l0))=i
if i==0{goto n
}
y= *_i32(a,uint32(l0)+4)
if y&-1008!=0{goto e
}
Fn13207(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e:A= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l4+A)+8)=0
goto d
n:Fn13596(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
g:k= *_i32(a,uint32(c))
l=k+8
B=int32(*_u8(a,uint32(k)+17))
if B==0{d=l
goto c
}
f=l
goto h
i:E= *_i32(a,uint32(e))
*_i32(a,uint32(e))=E+1
goto j
k:Fn13702(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto l
m:Fn13596(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn12863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,k,w,e,l,n,x,y,d,o,p,z,q int32
var g,A,B,C,D,h,E,F,c,i,G,H,f,I,J,K int32
var j,L,N,r,O,P,Q,R,s,S,T int32
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(l0))=l1
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
w= *_i32(a,uint32(l1)+4)
e=l0+w
l= *_i32(a,uint32(l1)+8)
n=l0+l
x=int32(*_u8(a,uint32(n)+8))
if x==k{goto f
}
d=n
g:o=int32(*_u8(a,uint32(e)+8))
if o!=8{goto h
}
q=e
i:g= *_i32(a,uint32(q))
A=int32(*_u8(a,uint32(d)+8))
if A!=6{goto j
}
B= *_i32(a,uint32(d))
c=0
i=B
k:G= *_i32(a,uint32(g)+20)
H= *_i32(a,uint32(G)+36)
f=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,i,2,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f!=0{goto l
}
Fn12855(m,g,i,b,l1,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:if c==0{goto b
}
Q=int32(*_u8(a,uint32(c)+4))
if Q&64!=0{goto b
}
R= *_i32(a,uint32(c))
s=R-1
*_i32(a,uint32(c))=s
if s!=0{goto b
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:T= *_i32(a,uint32(l0))
m.G0=b+16
return T+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,l,l0)
a=m.M
y=m.ExcPending
if y==0{d=28089048
goto g
}
a:return 0
j:h=Fn13649(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{c=h
i=h
goto k
}
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+8)=0
goto b
d:Fn12307(m,e,d,l1,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m:Fn12084(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
h:switch o{case 0:goto m
default:goto d
case 10:}
p= *_i32(a,uint32(e))
z=int32(*_u8(a,uint32(p)+16))
if z!=8{goto d
}
q=p+8
goto i
l:J=int32(*_u8(a,uint32(f)+8))
if J==15{goto n
}
j= *_i32(a,uint32(b)+8)
if j==0{goto o
}
N= *_i32(a,uint32(j)+28)
if N&33554431!=0{goto p
}
r=0
q:Fn12421(m,f,r,l1,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
n:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=1
goto c
o:Fn12421(m,f,0,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
p:r=j
goto q
}
func Fn13193(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,h,n,o,p,c,q,r,s,t,u,i,f,v,w int32
var j,x,g,y,z,k,A,B,C,D,E,d,F,G int32
var e,H int64
l=m.G0
b=l-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
if uint32(h)<=1{goto d
}
Fn11502(m,0,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+32
return
e: *(*int32)(unsafe.Add(a,_consts[111]))=0
Fn13860(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:n= *(*int32)(unsafe.Add(a,_consts[109]))
if n!=0{goto f
}
c= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(c)+72)
if q==2{goto g
}
h:s= *(*int32)(unsafe.Add(a,_consts[110]))
Fn13876(m,s,9073284,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:o= *(*int32)(unsafe.Add(a,_consts[110]))
Fn13876(m,o,8448998,0)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
i:u= *_i32(a,uint32(c)+192)
i= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(u)+32)=i
f= *(*int32)(unsafe.Add(a,_consts[111]))
if f!=0{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[111]))=c
v= *(*int32)(unsafe.Add(a,_consts[112]))
*_i32(a,uint32(c)+108)=v
e=0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+24)=e
w= *_i32(a,uint32(c)+112)
*_i32(a,uint32(b))=w
if h!=0{goto l
}
*_i32(a,uint32(b)+16)=1
c:Fn13187(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=int32(*_u8(a,uint32(b)+24))
if k&2!=0{goto e
}
*(*int32)(unsafe.Add(a,_consts[111]))=f
if k&1!=0{goto m
}
if l1!=0{goto n
}
Fn13803(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:r= *_i32(a,uint32(c)+108)
if r==0{goto i
}
goto h
j: *_i32(a,uint32(f)+188)=i
goto k
l:j= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+16)=j
x= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+12)=x
g= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+8)=g
if j&65280==0{goto c
}
y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
goto c
m:A= *_i32(a,uint32(b)+8)
Fn11965(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
n:C= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=C
H= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=H
goto b
}
func Fn13363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var B,b,i,j,C,q,k,r,f,g,s,D,E,t,l,u int32
var n,c,o,v,F,G,H,I,J,K,L,N,p,O,h,P int32
var Q,d,w,x,R,e,S,T,U,V,W,X,y,Y,Z,aa int32
var ab,ac,ad int32
var z,ae,af,ag,A int64
_=ac
B=m.G0
b=B-16
m.G0=b
i=l2+48
j= *_i32(a,uint32(i)+16)
C= *_i32(a,uint32(i)+12)
z= *_i64(a,uint32(l0)+8)
q= *_i32(a,uint32(j+(C|base.I32_wrap_i64(z))<<2))
if q== -1{goto g
}
k=q+j
r= *_i32(a,uint32(k)+24)
if r==l0{n=k
goto e
}
f=k
g=r
h:ae= *_i64(a,uint32(f)+16)
if ae!=z{goto a
}
if g==0{goto a
}
s= *_i32(a,uint32(g)+16)
D= *_i32(a,uint32(l0)+16)
if s!=D{goto a
}
E=Fn37983(m,g+20,l0+20,s)
a=m.M
if E==0{n=f
goto e
}
a:t= *_i32(a,uint32(f)+12)
if t== -1{goto i
}
l=t+j
u= *_i32(a,uint32(l)+24)
if u!=l0{f=l
g=u
goto h
}
n=l
e:c=n
f:if c!=0{goto j
}
if l3==0{goto k
}
l:J= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=J|16
m:K=int32(*_u8(a,uint32(l1)))
if K==1{goto n
}
p= *_i32(a,uint32(l1)+84)
if p!=0{goto o
}
p:h= *_i32(a,uint32(l1)+8)
if h==0{d=l1
goto b
}
P=int32(*_u8(a,uint32(h)+4))
if P&64!=0{d=l1
goto b
}
Q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Q+1
d=l1
b:if l3==0{goto q
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=d
ac=Fn13285(m,i,l0,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
d:m.G0=b+16
return
g:c=0
goto f
i:c=0
goto f
j:o= *_i32(a,uint32(c))
if l1==o{goto r
}
v=0
s:if v!=0{goto d
}
F= *_i32(a,uint32(o)+12)
G= *_i32(a,uint32(l1)+12)
Fn13367(m,o,F,l1,G,l2,c,l4)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
goto d
r:v=l3
goto s
c:return
k:I=int32(*_u8(a,uint32(l1)+4))
if I&64==0{goto m
}
goto l
n:L=Fn13368(m,l1,l2)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
d=L
goto b
o:O= *_i32(a,uint32(p))
*_i32(a,uint32(p))=O+1
goto p
q:w= *_i32(a,uint32(l2)+68)
*_i32(a,uint32(l2)+68)=w+1
x=w<<5
R= *_i32(a,uint32(l2)+64)
e=x+R
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=d
S=int32(*_u8(a,uint32(l0)+4))
if S&64!=0{goto t
}
T= *_i32(a,uint32(l2)+56)
*_i32(a,uint32(l2)+56)=T& -17
U=int32(*_u8(a,uint32(l0)+4))
if U&64==0{goto u
}
v:af= *_i64(a,uint32(l0)+8)
if af==0{W= *_i32(a,uint32(l0)+16)
ag=Fn13773(m,l0+20,W)
a=m.M
*_i64(a,uint32(l0)+8)=ag
}
t: *_i32(a,uint32(e)+24)=l0
A= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+16)=A
X= *_i32(a,uint32(l2)+60)
y=(X|base.I32_wrap_i64(A))<<2
Y= *_i32(a,uint32(l2)+64)
Z= *_i32(a,uint32(y+Y))
*_i32(a,uint32(e)+12)=Z
aa= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(aa+y))=x
ab= *_i32(a,uint32(l2)+72)
*_i32(a,uint32(l2)+72)=ab+1
goto d
u:V= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=V+1
goto v
}
func Fn13482(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,e,A,c,B,C int32
var D,E,F,G,H,I,J,K,L,f,N,O,P,Q,R int64
_,_,_,_,_,_=i,j,k,n,o,q
d=0
g=m.G0
b=g-176
m.G0=b
Fn13761(m,b,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
D= *(*int64)(unsafe.Add(a,_consts[113]))
*_i64(a,uint32(b)+40)=D
E= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(b)+48)=E
F= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(b)+56)=F
i=28094044
G= *(*int64)(unsafe.Add(a,_consts[116]))
*_i64(a,uint32(b)+68)=G
H= *(*int64)(unsafe.Add(a,_consts[117]))
*_i64(a,uint32(b)+76)=H
*(*int32)(unsafe.Add(a,_consts[118]))=0
*(*int64)(unsafe.Add(a,_consts[119]))=0
*(*int32)(unsafe.Add(a,_consts[116]))=4
I= *(*int64)(unsafe.Add(a,_consts[120]))
*_i64(a,uint32(b)+112)=I
j=28094080
J= *(*int64)(unsafe.Add(a,_consts[121]))
*_i64(a,uint32(b)+104)=J
*(*int32)(unsafe.Add(a,_consts[122]))=0
*(*int64)(unsafe.Add(a,_consts[123]))=0
*(*int32)(unsafe.Add(a,_consts[121]))=8
k=28094076
l= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(b)+100)=l
n=28094068
K= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(b)+92)=K
o=28094060
L= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(b)+84)=L
p=0
*(*uint8)(unsafe.Add(a,_consts[124]))=uint8(p)
f=0
*(*int64)(unsafe.Add(a,_consts[125]))=f
*(*int64)(unsafe.Add(a,_consts[126]))=f
q=28088588
N= *(*int64)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=0
r= *(*int32)(unsafe.Add(a,_consts[128]))
*_i32(a,uint32(b)+120)=r
s= *(*int32)(unsafe.Add(a,_consts[129]))
*_i32(a,uint32(b)+64)=s
t= *(*int32)(unsafe.Add(a,_consts[130]))
*_i32(a,uint32(b)+132)=t
O= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(b)+136)=O
P= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(b)+144)=P
Q= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(b)+152)=Q
R= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(b)+160)=R
u= *(*int32)(unsafe.Add(a,_consts[135]))
*_i32(a,uint32(b)+168)=u
*_i64(a,uint32(b)+124)=base.I64_rotl(N,int64(32))
v= *(*int32)(unsafe.Add(a,_consts[136]))
*_i32(a,uint32(b)+172)=v
w=Fn13476(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
Fn13347(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[137]))
if e==0{c=d
goto b
}
Fn11415(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[137]))=0
c=d
b:Fn13768(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13469(m,b+40)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+176
return c
}
a:return 0
c:Fn13863(m,3,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -1
goto b
}
func Fn13780(m*base.Module,l0 int32)int32{a:=m.M
var aj,h,l,C,o,b,D,E,F,G,p,c,H,q,r,s int32
var t,u,I,J,ak,K,L,v,i,w,al,x,y,z,N,O int32
var P,A,Q,B,R,S,am,T,an,j,f,ao,U,V,ap,g int32
var W,aq,ar,k int32
var X,Y,Z,as,at,au,av,aw,ax,ay,az,e,aa,d,aA,ab int64
var aB,ac,aC,ad,aD,ae,aE,af,aF,ag,aG,ah,ai,n,aH int64
_=aq
aj=m.G0
h=aj-16
m.G0=h
l= *_i32(a,uint32(l0)+4)
if l&64!=0{goto k
}
X= *_i64(a,uint32(l0)+8)
if X==0{goto l
}
n=X
m:J= *(*int32)(unsafe.Add(a,_consts[138]))
ak= *(*int32)(unsafe.Add(a,_consts[139]))
K= *_i32(a,uint32(J+(ak|base.I32_wrap_i64(n))<<2))
if K!= -1{goto n
}
o:S= *_i32(a,uint32(l0))
if 2<=uint32(S){goto p
}
g=l0
W=l
q: *_i32(a,uint32(g))=1
*_i32(a,uint32(g)+4)=W|320
*_i32(a,uint32(h)+8)=6
*_i32(a,uint32(h))=g
aq=Fn13285(m,28094528,g,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
k=g
a:m.G0=h+16
return k
k:k=l0
goto a
l:C=l0+20
o= *_i32(a,uint32(l0)+16)
Y=5381
if 8<=uint32(o){goto r
}
c=C
H=o
d=Y
s:switch H-1{case 0:I=c
ag=d
goto c
case 1:u=c
af=d
goto d
case 2:t=c
ae=d
goto e
case 3:s=c
ad=d
goto f
case 4:r=c
ac=d
goto g
case 5:q=c
ab=d
goto h
case 6:goto t
default:ah=d
}
u:ai=ah|int64(-9223372036854775807-1)
*_i64(a,uint32(l0)+8)=ai
n=ai
goto m
r:b=C
D=o
Z=Y
v:E=7
as=int64(*_i8(a,uint32(b+E)))
at=int64(*_i8(a,uint32(b+6)))
au=int64(*_i8(a,uint32(b+5)))
av=int64(*_i8(a,uint32(b+4)))
aw=int64(*_i8(a,uint32(b+3)))
ax=int64(*_i8(a,uint32(b+2)))
ay=int64(*_i8(a,uint32(b+1)))
az=int64(*_i8(a,uint32(b)))
e=33
aa=as+(at+(au+(av+(aw+(ax+(ay+(az+Z*e)*e)*e)*e)*e)*e)*e)*e
F=8
G=b+F
p=D-F
if uint32(E)<uint32(p){b=G
D=p
Z=aa
goto v
}
c=G
H=p
d=aa
goto s
c:aG=int64(*_i8(a,uint32(I)))
ah=aG+ag*33
goto u
d:aF=int64(*_i8(a,uint32(u)))
I=u+1
ag=aF+af*33
goto c
e:aE=int64(*_i8(a,uint32(t)))
u=t+1
af=aE+ae*33
goto d
f:aD=int64(*_i8(a,uint32(s)))
t=s+1
ae=aD+ad*33
goto e
g:aC=int64(*_i8(a,uint32(r)))
s=r+1
ad=aC+ac*33
goto f
h:aB=int64(*_i8(a,uint32(q)))
r=q+1
ac=aB+ab*33
goto g
t:aA=int64(*_i8(a,uint32(c)))
q=c+1
ab=aA+d*33
goto h
p: *_i32(a,uint32(l0))=S-1
j= *_i32(a,uint32(l0)+16)
f=Fn11413(m,(j+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i32(a,uint32(f)+16)=j
*_i32(a,uint32(f))=1
U=f+20
if j!=0{goto w
}
x: *_i64(a,uint32(f)+8)=n
V=l&512|150
*_i32(a,uint32(f)+4)=V
ap=0
*_u8(a,uint32(j+U))=uint8(ap)
g=f
W=V
goto q
y:am= *_i32(a,uint32(l0))
T=am-1
*_i32(a,uint32(l0))=T
if T!=0{k=i
goto a
}
if l&128!=0{goto z
}
Fn11415(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
k=i
goto a
n:L=K
A:v=L+J
aH= *_i64(a,uint32(v)+16)
if aH!=n{goto i
}
i= *_i32(a,uint32(v)+24)
w= *_i32(a,uint32(i)+16)
al= *_i32(a,uint32(l0)+16)
if w!=al{goto i
}
x=0
if w==x{B=x
goto j
}
y=i+20
z=l0+20
N=w
B:O=int32(*_u8(a,uint32(y)))
P=int32(*_u8(a,uint32(z)))
if O==P{goto C
}
B=O-P
j:if B==0{goto y
}
i:R= *_i32(a,uint32(v)+12)
if R!= -1{L=R
goto A
}
goto o
C:A=1
Q=N-A
if Q!=0{y=y+A
z=z+A
N=Q
goto B
}
B=x
goto j
z:Fn38023(m,l0)
a=m.M
k=i
goto a
b:return 0
w:base.MemoryCopy(m,U,l0+20,j)
goto x
}
func Fn14032(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var s,b,h,i,j,t,c,u,k,l,n,v,f,d,w,x int32
var o,y,z,g,A,B,C,D,E,F,p,G,H,q,e int32
var r,I,J int64
_,_=A,E
s=m.G0
b=s-560
m.G0=b
*_i32(a,uint32(b)+12)=0
h=1
i=2147483647
if uint32(i)<=uint32(l3){goto i
}
j=l3
f:t=int32(*_u8(a,uint32(l0)+1))
c=m.Gophper.Sock_recv(m,l1,l2,j,l4<<7&256|(l4<<(uint(h)%32)&2|(int32(uint32(l4)>>4)&h|l4&-20))|t<<6&64,b+16,int32(511),b+12)
a=m.M
if c!= -27{goto j
}
r=0
*_i64(a,uint32(b)+544)=r
*_i64(a,uint32(b)+536)=r
if l1<0{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[140]))
if u<=l1{goto l
}
k= *(*int32)(unsafe.Add(a,_consts[141]))
if k==0{goto m
}
l=k+l1*20
n= *_i32(a,uint32(l))
if 0<=n{f=n
goto g
}
v=int32(*_u8(a,uint32(l)+8))
if v!=1{f=l1
goto g
}
*(*int32)(unsafe.Add(a,_consts[22]))=8
f= -1
g:d=f
b:if d<0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[142]))
if w<=d{goto h
}
x= *(*int32)(unsafe.Add(a,_consts[143]))
o=x+d*12
y=int32(*_u8(a,uint32(o)))
if y!=1{goto h
}
z=int32(*_u8(a,uint32(o)+2))
if z!=1{goto n
}
h: *(*int32)(unsafe.Add(a,_consts[22]))=57
a:E=Fn14117(m)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
q=27
o: *(*int32)(unsafe.Add(a,_consts[22]))=q
e= -1
d:m.G0=b+560
return e
i:j=i
goto f
j:if l6==0{goto e
}
if l5==0{goto e
}
if c<0{goto e
}
p= *_i32(a,uint32(b)+12)
if p==0{goto p
}
G= *_i32(a,uint32(l0)+4)
Fn14027(m,b+16,p,G,l5,l6)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
e=c
goto d
k:d=l1
goto b
l:d=l1
goto b
m:d=l1
goto b
n: *_i32(a,uint32(b)+556)=0
g=m.Gophper.Sock_getopt(m,d,int32(1),int32(20),b+536,int32(16),b+556)
a=m.M
if g!=0{goto q
}
I= *_i64(a,uint32(b)+536)
J= *_i64(a,uint32(b)+544)
if I|J!=0{goto a
}
C=Fn14117(m)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C!=0{goto f
}
goto a
q:if g==27{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[22]))=g
goto a
r:A=Fn14117(m)
a=m.M
B=m.ExcPending
if B==0{goto s
}
c:return 0
e:if 0<=c{e=c
goto d
}
q=0-c
goto o
p: *_i32(a,uint32(l6))=0
e=c
goto d
}
func Fn14420(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,g,h,i,d,j,k,l,z,b,A,B,n,o int32
var e,p,c,q,C,D,E,f,r,s,t,u,v,F,G,H int32
var I int32
var J,K,L,N int64
w= *_i32(a,uint32(l0)+84)
if w!=0{goto c
}
x=Fn14412(m,l0,1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{return 0
}
c:g= *_i32(a,uint32(l0)+76)
h=int32(*_u8(a,uint32(g)))
if 246<=uint32((h-58)&255){goto d
}
*_i32(a,uint32(l0)+28)=8874847
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8679483
L= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+32)=L
H= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+40)=H
N= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+16)=N
I= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+24)=I
return 0
b:return 0
d:i=l0+112
d=g
j=0
k=h
l=9
e:z= *_i32(a,uint32(l0)+112)
b=1
*_i32(a,uint32(l0)+112)=z+b
A= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=A+b
B= *_i32(a,uint32(l0)+84)
n=B-b
*_i32(a,uint32(l0)+84)=n
o=int32(*_i8(a,uint32(d)))
if 0<=o{c=b
goto a
}
e=o&255
if e&224==192{c=2
goto a
}
if e&240==224{c=3
goto a
}
if e&248==240{goto f
}
p=0
g:c=p
a:q=d+c
*_i32(a,uint32(l0)+76)=q
if n==0{goto h
}
f=q
i:r=10
s=48
t=j*r+k-s
u=int32(*_u8(a,uint32(f)))
if uint32(r)<=uint32((u-s)&255){goto j
}
v=l-1
if v!=0{d=f
j=t
k=u
l=v
goto e
}
*_i32(a,uint32(l0)+28)=8874847
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8679447
J= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+32)=J
F= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+40)=F
K= *_i64(a,uint32(i))
*_i64(a,uint32(l0)+16)=K
G= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+24)=G
return 0
f:p=4
goto g
h:C=Fn14412(m,l0,1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{E= *_i32(a,uint32(l0)+76)
f=E
goto i
}
return 0
j: *_i32(a,uint32(l2))=t
return 1
}
func Fn14523(m*base.Module,l0 int32)int32{a:=m.M
var R,cz,b,S,g,T,i,U,V,e,W,j,cA,X,cB,k int32
var cC,h,Y,l,Z,f,n,aa,ab,ac,o,ad,p,cD,ae,af int32
var d,ag,ah,cE,cF,cG,ai,aj,ak,al,q,am,cH,r,cI,cJ int32
var an,ao,cK,cL,ap,aq,ar,as,cM,cN,cO,at,au,av,aw,s int32
var ax,cP,t,cQ,cR,ay,az,cS,cT,aA,aB,aC,aD,cU,cV,cW int32
var aE,aF,aG,aH,u,aI,cX,v,cY,cZ,aJ,aK,c0,c1,aL,aM int32
var aN,aO,c2,c3,c4,aP,aQ,aR,aS,w,aT,c5,x,c6,c7,aU int32
var aV,c8,c9,aW,aX,aY,aZ,da,db,dc,a0,a1,a2,a3,y,a4 int32
var dd,z,de,df,a5,a6,dg,dh,a7,a8,a9,ba,di,dj,dk,bb int32
var bc,bd,be,A,bf,dl,B,dm,dn,bg,bh,do,dp,bi,bj,bk int32
var bl,dq,dr,ds,bm,bn,bo,bp,C,bq,dt,D,du,dv,br,bs int32
var dw,dx,bt,bu,bv,bw,dy,dz,dA,bx,by,bz,bA,E,bB,dB int32
var F,dC,dD,bC,bD,dE,dF,bE,bF,bG,bH,dG,dH,dI,bI,bJ int32
var bK,bL,G,bM,dJ,H,dK,dL,bN,bO,dM,dN,bP,bQ,bR,bS int32
var dO,dP,dQ,bT,bU,bV,bW,I,bX,dR,J,dS,dT,bY,bZ,dU int32
var dV,b0,b1,b2,b3,dW,dX,dY,b4,b5,b6,b7,K,b8,dZ,L int32
var d0,d1,b9,ca,d2,d3,cb,cc,cd,ce,d4,d5,d6,cf,cg,ch int32
var ci,N,cj,d7,O,d8,d9,ck,cl,ea,eb,cm,cn,co,cp,ec int32
var ed,ee,cq,cr,cs,ct,P,cu,ef,Q,eg,eh,cv,cw,ei,ej int32
var cx,cy,c int32
R=0
cz=m.G0
b=cz-32
m.G0=b
S=int32(*_u8(a,uint32(l0)))
if S==R{goto c
}
g=S
T=R
i=l0+1
h:switch T-1{case 0:goto i
case 1:goto j
default:}
e=base.B2i32(g&255==58)
d:if e!=3{goto k
}
l:switch e{case 0,3:goto c
default:c=0
}
a:m.G0=b+32
return c
c:j=0
if l0==j{k=j
goto e
}
cA=int32(*_u8(a,uint32(l0)))
if cA==0{k=j
goto e
}
X=1
cB=Fn37997(m,l0+X)
a=m.M
k=cB+X
e:cC=0
*_u8(a,uint32(b))=uint8(cC)
h=k
m:Y=int32(*_u8(a,uint32(l0-1+h)))
switch Y-46{case 0:goto n
case 1:goto b
default:}
if Y==92{goto b
}
ae=1
af=h-ae
if ae<af{h=af
goto m
}
b:d=1
ag=8836561
ah=int32(*_i8(a,uint32(b)))
cE=Fn14713(m,ah)
a=m.M
cF=int32(*(*int8)(unsafe.Add(a,_consts[144])))
cG=Fn14713(m,cF)
a=m.M
if cE==cG{goto o
}
an=b
ao=ag
p:cK=int32(*_i8(a,uint32(an)))
cL=int32(*_i8(a,uint32(ao)))
if cL<cK{goto q
}
ap= -1
r:aq=ap
s:if aq==0{c=d
goto a
}
ar=8866644
as=int32(*_i8(a,uint32(b)))
cM=Fn14713(m,as)
a=m.M
cN=int32(*(*int8)(unsafe.Add(a,_consts[145])))
cO=Fn14713(m,cN)
a=m.M
if cM==cO{goto t
}
ay=b
az=ar
u:cS=int32(*_i8(a,uint32(ay)))
cT=int32(*_i8(a,uint32(az)))
if cT<cS{goto v
}
aA= -1
w:aB=aA
x:if aB==0{c=d
goto a
}
aC=8866542
aD=int32(*_i8(a,uint32(b)))
cU=Fn14713(m,aD)
a=m.M
cV=int32(*(*int8)(unsafe.Add(a,_consts[146])))
cW=Fn14713(m,cV)
a=m.M
if cU==cW{goto y
}
aJ=b
aK=aC
z:c0=int32(*_i8(a,uint32(aJ)))
c1=int32(*_i8(a,uint32(aK)))
if c1<c0{goto A
}
aL= -1
B:aM=aL
C:if aM==0{c=d
goto a
}
aN=8517631
aO=int32(*_i8(a,uint32(b)))
c2=Fn14713(m,aO)
a=m.M
c3=int32(*(*int8)(unsafe.Add(a,_consts[147])))
c4=Fn14713(m,c3)
a=m.M
if c2==c4{goto D
}
aU=b
aV=aN
E:c8=int32(*_i8(a,uint32(aU)))
c9=int32(*_i8(a,uint32(aV)))
if c9<c8{goto F
}
aW= -1
G:aX=aW
H:if aX==0{c=d
goto a
}
aY=9113958
aZ=int32(*_i8(a,uint32(b)))
da=Fn14713(m,aZ)
a=m.M
db=int32(*(*int8)(unsafe.Add(a,_consts[148])))
dc=Fn14713(m,db)
a=m.M
if da==dc{goto I
}
a5=b
a6=aY
J:dg=int32(*_i8(a,uint32(a5)))
dh=int32(*_i8(a,uint32(a6)))
if dh<dg{goto K
}
a7= -1
L:a8=a7
M:if a8==0{c=d
goto a
}
a9=8867184
ba=int32(*_i8(a,uint32(b)))
di=Fn14713(m,ba)
a=m.M
dj=int32(*(*int8)(unsafe.Add(a,_consts[149])))
dk=Fn14713(m,dj)
a=m.M
if di==dk{goto N
}
bg=b
bh=a9
O:do=int32(*_i8(a,uint32(bg)))
dp=int32(*_i8(a,uint32(bh)))
if dp<do{goto P
}
bi= -1
Q:bj=bi
R:if bj==0{c=d
goto a
}
bk=9138835
bl=int32(*_i8(a,uint32(b)))
dq=Fn14713(m,bl)
a=m.M
dr=int32(*(*int8)(unsafe.Add(a,_consts[150])))
ds=Fn14713(m,dr)
a=m.M
if dq==ds{goto S
}
br=b
bs=bk
T:dw=int32(*_i8(a,uint32(br)))
dx=int32(*_i8(a,uint32(bs)))
if dx<dw{goto U
}
bt= -1
V:bu=bt
W:if bu==0{c=d
goto a
}
bv=9153638
bw=int32(*_i8(a,uint32(b)))
dy=Fn14713(m,bw)
a=m.M
dz=int32(*(*int8)(unsafe.Add(a,_consts[151])))
dA=Fn14713(m,dz)
a=m.M
if dy==dA{goto X
}
bC=b
bD=bv
Y:dE=int32(*_i8(a,uint32(bC)))
dF=int32(*_i8(a,uint32(bD)))
if dF<dE{goto Z
}
bE= -1
aa:bF=bE
ab:if bF==0{c=d
goto a
}
bG=8431104
bH=int32(*_i8(a,uint32(b)))
dG=Fn14713(m,bH)
a=m.M
dH=int32(*(*int8)(unsafe.Add(a,_consts[152])))
dI=Fn14713(m,dH)
a=m.M
if dG==dI{goto ac
}
bN=b
bO=bG
ad:dM=int32(*_i8(a,uint32(bN)))
dN=int32(*_i8(a,uint32(bO)))
if dN<dM{goto ae
}
bP= -1
af:bQ=bP
ag:if bQ==0{c=d
goto a
}
bR=8837055
bS=int32(*_i8(a,uint32(b)))
dO=Fn14713(m,bS)
a=m.M
dP=int32(*(*int8)(unsafe.Add(a,_consts[153])))
dQ=Fn14713(m,dP)
a=m.M
if dO==dQ{goto ah
}
bY=b
bZ=bR
ai:dU=int32(*_i8(a,uint32(bY)))
dV=int32(*_i8(a,uint32(bZ)))
if dV<dU{goto aj
}
b0= -1
ak:b1=b0
al:if b1==0{c=d
goto a
}
b2=8861516
b3=int32(*_i8(a,uint32(b)))
dW=Fn14713(m,b3)
a=m.M
dX=int32(*(*int8)(unsafe.Add(a,_consts[154])))
dY=Fn14713(m,dX)
a=m.M
if dW==dY{goto am
}
b9=b
ca=b2
an:d2=int32(*_i8(a,uint32(b9)))
d3=int32(*_i8(a,uint32(ca)))
if d3<d2{goto ao
}
cb= -1
ap:cc=cb
aq:if cc==0{c=d
goto a
}
cd=8867004
ce=int32(*_i8(a,uint32(b)))
d4=Fn14713(m,ce)
a=m.M
d5=int32(*(*int8)(unsafe.Add(a,_consts[155])))
d6=Fn14713(m,d5)
a=m.M
if d4==d6{goto ar
}
ck=b
cl=cd
as:ea=int32(*_i8(a,uint32(ck)))
eb=int32(*_i8(a,uint32(cl)))
if eb<ea{goto at
}
cm= -1
au:cn=cm
av:if cn==0{c=d
goto a
}
co=8691154
cp=int32(*_i8(a,uint32(b)))
ec=Fn14713(m,cp)
a=m.M
ed=int32(*(*int8)(unsafe.Add(a,_consts[156])))
ee=Fn14713(m,ed)
a=m.M
if ec==ee{goto aw
}
cv=b
cw=co
ax:ei=int32(*_i8(a,uint32(cv)))
ej=int32(*_i8(a,uint32(cw)))
if ej<ei{goto ay
}
cx= -1
az:cy=cx
aA:c=base.B2i32(cy==0)
goto a
j:if g&255==47{goto aB
}
V=3
aC:e=V
goto d
i:if g&255==47{goto aD
}
U=1
aE:e=U
goto d
aD:U=2
goto aE
aB:V=1
goto aC
k:W=int32(*_u8(a,uint32(i)))
if W&255!=0{g=W
T=e
i=i+1
goto h
}
goto l
n:l=l0+h-1
if b==0{goto f
}
if l==0{goto f
}
Z=int32(*_u8(a,uint32(l)))
if Z==0{p=b
goto g
}
f=b
n=l+1
aa=Z
ab=19
aF: *_u8(a,uint32(f))=uint8(aa)
ac=int32(*_u8(a,uint32(n)))
if ac==0{goto aG
}
o=1
ad=ab-o
if ad!=0{f=f+o
n=n+o
aa=ac
ab=ad
goto aF
}
p=f+1
g:cD=0
*_u8(a,uint32(p))=uint8(cD)
f:goto b
aG:p=f+1
goto g
o:ai=b
aj=ag
ak=ah
aH:if ak&255==0{goto aI
}
al=1
q=ai+al
am=int32(*_i8(a,uint32(q)))
cH=Fn14713(m,am)
a=m.M
r=aj+al
cI=int32(*_i8(a,uint32(r)))
cJ=Fn14713(m,cI)
a=m.M
if cH==cJ{ai=q
aj=r
ak=am
goto aH
}
an=q
ao=r
goto p
aI:aq=0
goto s
q:ap=1
goto r
t:at=b
au=ar
av=as
aJ:if av&255==0{goto aK
}
aw=1
s=at+aw
ax=int32(*_i8(a,uint32(s)))
cP=Fn14713(m,ax)
a=m.M
t=au+aw
cQ=int32(*_i8(a,uint32(t)))
cR=Fn14713(m,cQ)
a=m.M
if cP==cR{at=s
au=t
av=ax
goto aJ
}
ay=s
az=t
goto u
aK:aB=0
goto x
v:aA=1
goto w
y:aE=b
aF=aC
aG=aD
aL:if aG&255==0{goto aM
}
aH=1
u=aE+aH
aI=int32(*_i8(a,uint32(u)))
cX=Fn14713(m,aI)
a=m.M
v=aF+aH
cY=int32(*_i8(a,uint32(v)))
cZ=Fn14713(m,cY)
a=m.M
if cX==cZ{aE=u
aF=v
aG=aI
goto aL
}
aJ=u
aK=v
goto z
aM:aM=0
goto C
A:aL=1
goto B
D:aP=b
aQ=aN
aR=aO
aN:if aR&255==0{goto aO
}
aS=1
w=aP+aS
aT=int32(*_i8(a,uint32(w)))
c5=Fn14713(m,aT)
a=m.M
x=aQ+aS
c6=int32(*_i8(a,uint32(x)))
c7=Fn14713(m,c6)
a=m.M
if c5==c7{aP=w
aQ=x
aR=aT
goto aN
}
aU=w
aV=x
goto E
aO:aX=0
goto H
F:aW=1
goto G
I:a0=b
a1=aY
a2=aZ
aP:if a2&255==0{goto aQ
}
a3=1
y=a0+a3
a4=int32(*_i8(a,uint32(y)))
dd=Fn14713(m,a4)
a=m.M
z=a1+a3
de=int32(*_i8(a,uint32(z)))
df=Fn14713(m,de)
a=m.M
if dd==df{a0=y
a1=z
a2=a4
goto aP
}
a5=y
a6=z
goto J
aQ:a8=0
goto M
K:a7=1
goto L
N:bb=b
bc=a9
bd=ba
aR:if bd&255==0{goto aS
}
be=1
A=bb+be
bf=int32(*_i8(a,uint32(A)))
dl=Fn14713(m,bf)
a=m.M
B=bc+be
dm=int32(*_i8(a,uint32(B)))
dn=Fn14713(m,dm)
a=m.M
if dl==dn{bb=A
bc=B
bd=bf
goto aR
}
bg=A
bh=B
goto O
aS:bj=0
goto R
P:bi=1
goto Q
S:bm=b
bn=bk
bo=bl
aT:if bo&255==0{goto aU
}
bp=1
C=bm+bp
bq=int32(*_i8(a,uint32(C)))
dt=Fn14713(m,bq)
a=m.M
D=bn+bp
du=int32(*_i8(a,uint32(D)))
dv=Fn14713(m,du)
a=m.M
if dt==dv{bm=C
bn=D
bo=bq
goto aT
}
br=C
bs=D
goto T
aU:bu=0
goto W
U:bt=1
goto V
X:bx=b
by=bv
bz=bw
aV:if bz&255==0{goto aW
}
bA=1
E=bx+bA
bB=int32(*_i8(a,uint32(E)))
dB=Fn14713(m,bB)
a=m.M
F=by+bA
dC=int32(*_i8(a,uint32(F)))
dD=Fn14713(m,dC)
a=m.M
if dB==dD{bx=E
by=F
bz=bB
goto aV
}
bC=E
bD=F
goto Y
aW:bF=0
goto ab
Z:bE=1
goto aa
ac:bI=b
bJ=bG
bK=bH
aX:if bK&255==0{goto aY
}
bL=1
G=bI+bL
bM=int32(*_i8(a,uint32(G)))
dJ=Fn14713(m,bM)
a=m.M
H=bJ+bL
dK=int32(*_i8(a,uint32(H)))
dL=Fn14713(m,dK)
a=m.M
if dJ==dL{bI=G
bJ=H
bK=bM
goto aX
}
bN=G
bO=H
goto ad
aY:bQ=0
goto ag
ae:bP=1
goto af
ah:bT=b
bU=bR
bV=bS
aZ:if bV&255==0{goto a0
}
bW=1
I=bT+bW
bX=int32(*_i8(a,uint32(I)))
dR=Fn14713(m,bX)
a=m.M
J=bU+bW
dS=int32(*_i8(a,uint32(J)))
dT=Fn14713(m,dS)
a=m.M
if dR==dT{bT=I
bU=J
bV=bX
goto aZ
}
bY=I
bZ=J
goto ai
a0:b1=0
goto al
aj:b0=1
goto ak
am:b4=b
b5=b2
b6=b3
a1:if b6&255==0{goto a2
}
b7=1
K=b4+b7
b8=int32(*_i8(a,uint32(K)))
dZ=Fn14713(m,b8)
a=m.M
L=b5+b7
d0=int32(*_i8(a,uint32(L)))
d1=Fn14713(m,d0)
a=m.M
if dZ==d1{b4=K
b5=L
b6=b8
goto a1
}
b9=K
ca=L
goto an
a2:cc=0
goto aq
ao:cb=1
goto ap
ar:cf=b
cg=cd
ch=ce
a3:if ch&255==0{goto a4
}
ci=1
N=cf+ci
cj=int32(*_i8(a,uint32(N)))
d7=Fn14713(m,cj)
a=m.M
O=cg+ci
d8=int32(*_i8(a,uint32(O)))
d9=Fn14713(m,d8)
a=m.M
if d7==d9{cf=N
cg=O
ch=cj
goto a3
}
ck=N
cl=O
goto as
a4:cn=0
goto av
at:cm=1
goto au
aw:cq=b
cr=co
cs=cp
a5:if cs&255==0{goto a6
}
ct=1
P=cq+ct
cu=int32(*_i8(a,uint32(P)))
ef=Fn14713(m,cu)
a=m.M
Q=cr+ct
eg=int32(*_i8(a,uint32(Q)))
eh=Fn14713(m,eg)
a=m.M
if ef==eh{cq=P
cr=Q
cs=cu
goto a5
}
cv=P
cw=Q
goto ax
a6:cy=0
goto aA
ay:cx=1
goto az
}
func Fn15076(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,h,b,n,c,d,o,D,E,e,p,q,r,i int32
var s,t,j,u,F,v,G,w,H,k,I,x,y,J,z,K int32
var L,N,l,f,g,O int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+4)
n=h-b
c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+8)
if uint32(l1)<=uint32(n+c-d){goto f
}
e= *_i32(a,uint32(l0)+16)
if uint32(e-d)<uint32(l1){goto g
}
if uint32(l1)<uint32(c){goto h
}
i=l1+d
s=100
if uint32(e-s)<uint32(i){goto i
}
t=i+s
j:j=t
k:u=j+1
if b==h{goto l
}
H= *(*int32)(unsafe.Add(a,_consts[157]))
k=m.T0[H].(func(*base.Module,int32)int32)(m,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{goto m
}
y= *_i32(a,uint32(l0))
if y==0{goto d
}
J= *_i32(a,uint32(l0)+8)
z=J+1
if z==0{goto d
}
base.MemoryCopy(m,k,y,z)
d:K= *_i32(a,uint32(l0)+4)
L= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[L].(func(*base.Module,int32))(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=k
n: *_i32(a,uint32(l0)+12)=j
*_i32(a,uint32(l0))=l
*_i32(a,uint32(l0)+4)=l
o:f=0
b:g=f
c:O=m.G0
m.G0=O+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:o=d+1
if o!=0{goto p
}
q:D= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=D
E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=E+n
goto o
p:base.MemoryCopy(m,b,h,o)
goto q
g:p= *_i32(a,uint32(l0)+20)
if p&3!=0{f= -1
goto b
}
*_i32(a,uint32(l0)+20)=p|2
g= -1
goto c
h:q=1
if uint32(int32(uint32(e)>>(uint(q)%32)))<uint32(c){goto r
}
r=c<<(uint(q)%32)
s:j=r
goto k
r:r=e
goto s
i:t=i
goto j
l:F= *(*int32)(unsafe.Add(a,_consts[159]))
v=m.T0[F].(func(*base.Module,int32,int32)int32)(m,b,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v!=0{l=v
goto n
}
w= *_i32(a,uint32(l0)+20)
if w&3!=0{f= -1
goto b
}
*_i32(a,uint32(l0)+20)=w|1
g= -1
goto c
a:return 0
m:x= *_i32(a,uint32(l0)+20)
if x&3!=0{f= -1
goto b
}
*_i32(a,uint32(l0)+20)=x|1
g= -1
goto c
}
func Fn15420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,p,q,r,j,k,c,s,t,u,b,v,l,w,x,y int32
var z,A,g,B,C,D,n,E,h,o,F,G,H,I,J,f int32
var K,i,L int32
var d int64
e=0
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l1!=0{goto g
}
if l2==0{f=e
goto b
}
k=e
h:c=Fn15396(m,l0,l2,k,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto i
}
I=Fn15373(m,l0,l1,l2,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I
b:i=f
c:L=m.G0
m.G0=L+32
return i
f:base.Wasm_trap_unreachable()
for{}
j:Fn15359(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
goto c
g:if l2==0{f=e
goto b
}
j= *_i32(a,uint32(l1)+8)
if j!=0{k=j
goto h
}
f=e
goto b
a:return 0
i:if l3!=0{goto k
}
g=e
l:B= *_i32(a,uint32(c)+48)
if B!=0{goto m
}
n:n= *_i32(a,uint32(c)+12)
if n!=0{goto o
}
p: *_i32(a,uint32(c)+36)=l1
*_i64(a,uint32(c)+12)=0
if l3==0{goto d
}
*_i32(a,uint32(c)+12)=g
if g==0{goto d
}
h=g
q: *_i32(a,uint32(h)+20)=c
o= *_i32(a,uint32(h)+24)
if o!=0{h=o
goto q
}
*_i32(a,uint32(c)+16)=h
d:F= *_i32(a,uint32(c)+40)
if F!=2{goto r
}
G=Fn15502(m,c,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<0{f=0
goto b
}
i=c
goto c
k:t= *_i32(a,uint32(l0)+32)
u= *(*int32)(unsafe.Add(a,_consts[157]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,60)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{f=e
goto b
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
l=Fn15578(m,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+40)=l
if l==0{goto j
}
x= *(*int32)(unsafe.Add(a,_consts[160]))
if x==0{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[161]))
if y==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e: *_i32(a,uint32(b)+32)=t
g=b
goto l
m:C= *_i32(a,uint32(l0)+32)
Fn15509(m,C,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+40)=2
goto n
o:Fn15364(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto p
r:i=c
goto c
}
func Fn15465(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,q,E,F,j,r,d,b,k,e,G,y,l,z,s,t int32
var n,H,o,I,A,u,f,g,v,B,C,J,K,h,i,p int32
var D,c,L,w,N int32
x=0
if l0==x{goto h
}
q=int32(*_u8(a,uint32(l0)))
if q!=0{goto i
}
j:return
h:return
i:if q==47{goto k
}
j=l0
r=q
l:if r&255==0{c=j
goto a
}
d=j
b=j
k=r
e=x
c:switch k&255-46{case 0:goto m
case 1:goto n
default:}
d:u=e+1
o:f=d
g=b+1
v=k
p:B=v&255
if B!=0{goto q
}
h=f
i=g-1
p=u
b:D=int32(*_u8(a,uint32(i)))
if D!=0{d=h
b=i
k=D
e=p
goto c
}
c=h
a:if l1==0{w=c
goto e
}
if uint32(l0)<uint32(c){w=c
goto e
}
L=46
*_u8(a,uint32(c))=uint8(L)
w=c+1
e:N=0
*_u8(a,uint32(w))=uint8(N)
goto j
k:E=47
*_u8(a,uint32(l0))=uint8(E)
F=int32(*_u8(a,uint32(l0)+1))
j=l0+1
r=F
goto l
m:y=int32(*_u8(a,uint32(b)+1))
switch y-46{case 0:goto r
case 1:A=2
goto f
default:}
if y==0{c=d
goto a
}
goto d
n:G=int32(*_u8(a,uint32(b)+1))
b=b+1
k=G
goto c
f:h=d
i=b+A
p=e
goto b
r:l=int32(*_u8(a,uint32(b)+2))
if l!=0{goto s
}
z=0
t:if z!=0{goto d
}
if 0<e{goto u
}
I=int32(*_u8(a,uint32(d)))
if I!=47{u=e
goto o
}
if l==0{c=d
goto a
}
A=3
goto f
s:z=base.B2i32(l!=47)
goto t
u:s=d-1
if uint32(s)<=uint32(l0){o=s
goto g
}
t=s
v:n=t-1
H=int32(*_u8(a,uint32(n)))
if H==47{o=t
goto g
}
if uint32(l0)<uint32(n){t=n
goto v
}
o=n
g:if l==0{c=o
goto a
}
h=o
i=b+3
p=e-1
goto b
w:K=47
*_u8(a,uint32(f))=uint8(K)
h=f+1
i=g
p=u
goto b
q:if B==47{goto w
}
*_u8(a,uint32(f))=uint8(v)
C=1
J=int32(*_u8(a,uint32(g)))
f=f+C
g=g+C
v=J
goto p
}
func Fn15593(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,k,s,t,e,C,D,u,E,i,F,l,G,f,H int32
var I,J,K,L,N,d,g,v,w,x,O,P,Q,n,R,y int32
var S,z,j,h,A,o,p,T,q,r,c int32
_=F
B=m.G0
b=B-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
k=1
if l0==0{c=k
goto b
}
s=0
*_i32(a,uint32(l0))=s
if l1==s{c=k
goto b
}
t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=t
e=Fn37964(m,b+11,1,l1,t)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e<=0{goto f
}
i=64000
F=base.B2i32(uint32(e)<uint32(i))
if uint32(e)<uint32(i){goto g
}
l=i
h:G= *(*int32)(unsafe.Add(a,_consts[157]))
f=m.T0[G].(func(*base.Module,int32)int32)(m,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if f==0{goto i
}
I= *_i32(a,uint32(b)+12)
J=Fn37964(m,f,l,l1,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<=J{goto j
}
L= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[L].(func(*base.Module,int32))(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=k
b:m.G0=b+16
return c
c: *_i32(a,uint32(l0))=r
c=q
goto b
d:h=z
k:A=int32(*_i8(a,uint32(h+j-1)))
if 0<=A{goto l
}
o=h-1
if uint32(h)<2{p=o
goto e
}
if uint32(A)<4294967232{h=o
goto k
}
p=o
e:T=0
*_u8(a,uint32(p+j))=uint8(T)
q=1
r=j
goto c
j:if uint32(e)<uint32(i){q=0
r=f
goto c
}
z=63999
j=f
goto d
m:d=32
g=u
n:v= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=v
w=d-1
x=Fn37964(m,g,d,l1,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if base.B2i32(0<=x)&base.B2i32(x<w)!=0{q=0
r=g
goto c
}
if 64000<=d{z=w
j=g
goto d
}
P= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[P].(func(*base.Module,int32))(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if 32000<d{goto o
}
n=d<<1
p:R= *(*int32)(unsafe.Add(a,_consts[157]))
y=m.T0[R].(func(*base.Module,int32)int32)(m,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if y!=0{d=n
g=y
goto n
}
c= -1
goto b
a:return 0
f:D= *(*int32)(unsafe.Add(a,_consts[157]))
u=m.T0[D].(func(*base.Module,int32)int32)(m,32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if u!=0{goto m
}
c= -1
goto b
g:l=e+1
goto h
i:c= -1
goto b
o:n=64000
goto p
l:p=h
goto e
}
func Fn16005(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,as,b,g,at,N,d,O,r,P,s,t,Q,au,R,h int32
var u,S,v,w,T,av,U,i,x,V,y,z,W,aw,X,j int32
var A,Y,B,C,Z,ax,aa,k,ay,ab,ac,e,az,D,ad,E int32
var F,ae,aA,af,l,ag,aB,aC,aD,aE,c,aF,G,ah,H,I int32
var ai,aG,aj,n,aH,J,ak,K,L,al,aI,am,o,aJ,aK,an int32
var p,ao,aL,aM,ap,aq,aN,ar,aO,aP,q int32
_,_=aB,aL
f=0
as=m.G0
b=as-16
m.G0=b
if l2==f{q=f
goto c
}
g=Fn16014(m,l0,l1,21,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if g==0{q=f
goto c
}
N= *_i32(a,uint32(l2)+44)
if N==0{goto d
}
d=N
n:O= *_i32(a,uint32(d)+36)
if O==0{goto o
}
A= *_i32(a,uint32(O)+8)
Y=9151943
if A==Y{goto p
}
if A==0{goto q
}
B=A
C=Y
r:Z=int32(*_u8(a,uint32(B)))
ax=int32(*_u8(a,uint32(C)))
if Z!=ax{goto s
}
aa=1
if Z!=0{B=B+aa
C=C+aa
goto r
}
k=1
e:if k==0{goto b
}
t:Fn15917(m,l0,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:ab= *_i32(a,uint32(d)+24)
if ab!=0{d=ab
goto n
}
ac= *_i32(a,uint32(l2)+44)
if ac==0{goto d
}
e=ac
u:az= *_i32(a,uint32(e)+36)
if az==0{goto v
}
w:ag= *_i32(a,uint32(e)+24)
if ag!=0{e=ag
goto u
}
d:aD=Fn16015(m,l0,g,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{q=f
goto c
}
c= *_i32(a,uint32(l2)+12)
if c==0{goto f
}
aF= *_i32(a,uint32(c)+36)
if aF==0{p=c
goto g
}
G= *_i32(a,uint32(c)+8)
ah=8727185
if G==ah{goto x
}
if G==0{goto y
}
H=G
I=ah
z:ai=int32(*_u8(a,uint32(H)))
aG=int32(*_u8(a,uint32(I)))
if ai!=aG{goto A
}
aj=1
if ai!=0{H=H+aj
I=I+aj
goto z
}
n=1
h:if n==0{p=c
goto g
}
aH= *_i32(a,uint32(c)+36)
J= *_i32(a,uint32(aH)+8)
ak=9151943
if J==ak{goto B
}
if J==0{goto C
}
K=J
L=ak
D:al=int32(*_u8(a,uint32(K)))
aI=int32(*_u8(a,uint32(L)))
if al!=aI{goto E
}
am=1
if al!=0{K=K+am
L=L+am
goto D
}
o=1
i:if o==0{p=c
goto g
}
aJ=Fn15916(m,l0,c,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(g)+8)=aJ
an= *_i32(a,uint32(c)+24)
if an==0{goto f
}
p=an
g:ao=0
*_i32(a,uint32(b)+12)=ao
aL=Fn15902(m,b+12,ao,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ap=9543348
*_i32(a,uint32(b)+4)=ap
aq= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=aq
Fn15910(m,l0,p,3033,2,aq,ap,0,9801735,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
ar= *_i32(a,uint32(b)+12)
if ar==0{goto f
}
aO= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[aO].(func(*base.Module,int32))(m,ar)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f:q=g
c:m.G0=b+16
return q
a:return 0
o:r= *_i32(a,uint32(d)+8)
P=9021539
if r==P{goto F
}
if r==0{goto G
}
s=r
t=P
H:Q=int32(*_u8(a,uint32(s)))
au=int32(*_u8(a,uint32(t)))
if Q!=au{goto I
}
R=1
if Q!=0{s=s+R
t=t+R
goto H
}
h=1
j:if h!=0{goto b
}
u= *_i32(a,uint32(d)+8)
S=8994363
if u==S{goto J
}
if u==0{goto K
}
v=u
w=S
L:T=int32(*_u8(a,uint32(v)))
av=int32(*_u8(a,uint32(w)))
if T!=av{goto M
}
U=1
if T!=0{v=v+U
w=w+U
goto L
}
i=1
k:if i!=0{goto b
}
x= *_i32(a,uint32(d)+8)
V=8536055
if x==V{goto N
}
if x==0{goto O
}
y=x
z=V
P:W=int32(*_u8(a,uint32(y)))
aw=int32(*_u8(a,uint32(z)))
if W!=aw{goto Q
}
X=1
if W!=0{y=y+X
z=z+X
goto P
}
j=1
l:if j==0{goto t
}
goto b
F:h=1
goto j
G:h=0
goto j
I:h=0
goto j
J:i=1
goto k
K:i=0
goto k
M:i=0
goto k
N:j=1
goto l
O:j=0
goto l
Q:j=0
goto l
p:k=1
goto e
q:k=0
goto e
s:k=0
goto e
R:aB=Fn15912(m,l0,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
v:D= *_i32(a,uint32(e)+8)
ad=9021539
if D==ad{goto S
}
if D==0{goto T
}
E=D
F=ad
U:ae=int32(*_u8(a,uint32(E)))
aA=int32(*_u8(a,uint32(F)))
if ae!=aA{goto V
}
af=1
if ae!=0{E=E+af
F=F+af
goto U
}
l=1
m:if l!=0{goto R
}
goto w
S:l=1
goto m
T:l=0
goto m
V:l=0
goto m
x:n=1
goto h
y:n=0
goto h
A:n=0
goto h
B:o=1
goto i
C:o=0
goto i
E:o=0
goto i
}
func Fn16260(m*base.Module,l0 int32)int32{a:=m.M
var A,c,l,s,n,f,B,b,C,D,e,g,h,i,E,F int32
var G,t,H,o,I,u,J,K,v,L,w,N,p,d,x,O int32
var P,Q,j,R,y,q,S,k,T,U,V,z,W,X,r int32
A=m.G0
c=A-48
m.G0=c
l= *_i32(a,uint32(l0))
s=int32(*_u8(a,uint32(l)))
switch s-34{case 0:n=s
goto f
default:case 5:goto m
}
*_i32(a,uint32(c))=8801637
Fn16140(m,l0,3,9742251,c)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
g:r=0
h:m.G0=c+48
return r
f:f=l+1
*_i32(a,uint32(l0))=f
B=int32(*_u8(a,uint32(l)+1))
if B!=n{goto n
}
y=f
o:q=Fn15577(m,f,y-f)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
if q!=0{goto i
}
*_i32(a,uint32(l0)+8)=15
k= *_i32(a,uint32(l0)+12)
if k==0{goto i
}
T= *_i32(a,uint32(k)+132)
U= *_i32(a,uint32(k)+128)
Fn15147(m,T,0,U,12,k+136)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
i:z= *_i32(a,uint32(l0))
W=int32(*_u8(a,uint32(z)))
if W==0{r=q
goto h
}
*_i32(a,uint32(l0))=z+1
r=q
goto h
m:n=39
goto f
n:b=f
p: *_i32(a,uint32(c)+44)=4
C=int32(*_u8(a,uint32(b)))
if C==0{goto q
}
e=c+44
if b==0{goto j
}
if e==0{goto j
}
g=int32(*_i8(a,uint32(b)))
h=g&255
i= *_i32(a,uint32(e))
if 0<=g{goto r
}
if i<2{goto a
}
E=int32(*_i8(a,uint32(b)+1))
if-65<E{goto a
}
if uint32(g)<=4294967263{goto s
}
if i==2{goto a
}
G=int32(*_i8(a,uint32(b)+2))
if-65<G{goto a
}
if uint32(g)<=4294967279{goto t
}
if uint32(i)<4{goto a
}
J=int32(*_i8(a,uint32(b)+3))
if-65<J{goto a
}
*_i32(a,uint32(e))=4
K=int32(*_u8(a,uint32(b)+1))
v=h<<18&1835008|K&63<<12
if uint32(v-1114112)<4293918720{goto a
}
L=int32(*_u8(a,uint32(b)+3))
w=63
N=int32(*_u8(a,uint32(b)+2))
d=L&w|N&w<<6|v
d:if d<0{goto k
}
if uint32(d)<=255{goto u
}
if uint32(d)<55296{goto b
}
if uint32(d-57344)<8190{goto b
}
if uint32(d-65536)<1048576{goto b
}
k: *_i32(a,uint32(c)+32)=8962137
Fn16140(m,l0,21,9742251,c+32)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
goto g
v:y=j
goto o
q: *_i32(a,uint32(c)+16)=8801654
Fn16140(m,l0,2,9742251,c+16)
a=m.M
D=m.ExcPending
if D==0{goto g
}
c:return 0
b:P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(c)+44)
j=P+Q
*_i32(a,uint32(l0))=j
R=int32(*_u8(a,uint32(j)))
if n!=R{b=j
goto p
}
goto v
e:d=p
goto d
l:p= -1
goto e
a: *_i32(a,uint32(e))=0
goto l
j:if e==0{goto l
}
goto a
r:if i<=0{goto a
}
*_i32(a,uint32(e))=1
d=h
goto d
s:if uint32(g)<4294967234{goto a
}
*_i32(a,uint32(e))=2
F=int32(*_u8(a,uint32(b)+1))
d=h<<6&1984|F&63
goto d
t: *_i32(a,uint32(e))=3
t=h<<12&61440
H=int32(*_u8(a,uint32(b)+1))
o=t|H&63<<6
if uint32(o)<2048{goto a
}
I=int32(*_u8(a,uint32(b)+2))
u=o|I&63
if uint32(o)<55296{p=u
goto e
}
if uint32(t)<57344{goto a
}
p=u
goto e
u:if int32(1)<<(uint(d)%32)&9728!=0{goto w
}
x=0
x:if x!=0{goto b
}
if uint32(d)<=31{goto k
}
goto b
w:x=base.B2i32(uint32(d)<=13)
goto x
}
func Fn16285(m*base.Module,l0 int32)int32{a:=m.M
var k,E,F,G,b,H,I,c,l,J,K,L,N,O,n,P int32
var o,p,Q,R,d,S,q,T,U,V,f,g,r,s,W,h int32
var X,Y,i,Z,aa,t,ab,ac,ad,ae,af,ag,e int32
var ah,ai,u,v,w,aj,x,y,z,A,B,j,C,D int64
_=ab
k=0
E=m.G0
F=m.G4
if E-F<65536{goto e
}
G=m.G0
b=G-16
m.G0=b
H= *_i32(a,uint32(l0)+940)
ah= *_i64(a,uint32(H)+360)
if ah==0{e=k
goto b
}
ai=Fn19039(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c= *_i32(a,uint32(l0)+940)
u= *_i64(a,uint32(c)+360)
v=u-ai
if uint64(v)<=uint64(u){goto f
}
w=0
g:if 15000000<uint64(w){e=k
goto b
}
l= *_i32(a,uint32(c)+376)
if l!=0{goto h
}
n=60000000
P= *_i32(a,uint32(c)+368)
o=P<<1
if uint32(n)<=uint32(o){goto i
}
p=o
j: *_i32(a,uint32(c)+368)=p
k:Q=Fn16286(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{goto l
}
d= *_i32(a,uint32(l0)+940)
aj= *_i64(a,uint32(d)+360)
if aj!=0{goto m
}
q= *_i32(a,uint32(d)+376)
if q!=0{goto n
}
f=d
g=1000000
o: *_i32(a,uint32(f)+368)=g
r=f
s=g
p:x=Fn19039(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y=x+base.I64_extend_i32_u(s)*1000
if uint64(y)<uint64(x){goto q
}
z=y
r: *_i64(a,uint32(r)+360)=z
h=0
if l0==h{i=h
goto c
}
X= *_i32(a,uint32(l0))
if X!=0{i=h
goto c
}
Y= *_i32(a,uint32(l0)+40)
i=Y
c:Z= *_i32(a,uint32(l0)+940)
A= *_i64(a,uint32(Z)+360)
B=A+999
if uint64(B)<uint64(A){goto s
}
j=B
t:C=1000000000
D=base.I64_div_u_s(j,C)
*_i64(a,uint32(b))=D
aa=base.I32_div_u_s(base.I32_wrap_i64(j-D*C),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(aa)
t=0
ab=Fn17205(m,i,45,t,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+96)
if ad==3{goto u
}
d:af=Fn16933(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=af
b:m.G0=b+16
return e
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:w=v
goto g
h:J= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(c)+368)
L=m.T0[l].(func(*base.Module,int32,int32)int32)(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(O)+368)=L
goto k
i:p=n
goto j
l:e= -1
goto b
m:S= *_i32(a,uint32(d)+368)
r=d
s=S
goto p
n:T=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+940)
f=V
g=T
goto o
q:z= -1
goto r
s:j= -1
goto t
u:ae= *_i32(a,uint32(l0)+100)
if ae!=0{e=t
goto b
}
goto d
goto d
}
func Fn16453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,c,d,r,h,s,t,u,v,i,w,x,y,z int32
var A,e,B,C,D,E,F,G,H,I,J,K,L,N,O,P int32
var f,Q,R,S,g,T,j,k,l,n,b int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
c=q-32
m.G0=c
d= -1
if l0==0{b=d
goto b
}
r= *_i32(a,uint32(l0))
if r!=0{b=d
goto b
}
h= *_i32(a,uint32(l0)+96)
s=base.B2i32(h==1)
*_i32(a,uint32(l0)+124)=s
if h==1{b=d
goto b
}
t= *_i32(a,uint32(l0)+56)
if t==0{goto e
}
x=int32(*_u8(a,uint32(l0)+72))
if x&2!=0{goto f
}
y= *_i32(a,uint32(l0)+168)
switch y-1{case 0,7:goto g
default:}
C=Fn16903(m,l0,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{b=d
goto b
}
E=int32(*_u8(a,uint32(l0)+2017))
if E&1==0{goto c
}
F=Fn17176(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto c
}
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+20)=l2
*_i32(a,uint32(c)+16)=l1
*_i32(a,uint32(c)+12)=l0
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H)+48)
*_i32(a,uint32(c)+28)=I
J=Fn16450(m,l0,c+12,10598)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+uint32(_consts[162]))
*_i32(a,uint32(l3))=L
Fn16455(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=J
b:m.G0=c+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133944,2429,8802430)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,20,276,i,i)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0)+124)=1
b=d
goto b
}
a:return 0
f: *_i32(a,uint32(l0)+52)=1
b=0
goto b
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9133944,2441,8802430)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=0
Fn17930(m,20,786689,e,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+124)=1
b=e
goto b
c:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O)+48)
f=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+96)
if R!=1{b=f
goto b
}
S= *_i32(a,uint32(l0)+124)
if S!=0{b=f
goto b
}
g=Fn17920(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if g!=0{goto h
}
n=2
i: *_i32(a,uint32(l0)+124)=n
b=f
goto b
h:j=2
if g&-8388608==16777216{goto j
}
k=1
k:if g<0{goto l
}
l=k
m:n=l
goto i
j:k=j
goto k
l:l=j
goto m
}
func Fn16564(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,e,g,l,p,h,f,i,j,n,d,o int32
var k,q,r,s int64
b= *_i32(a,uint32(l1)+796)
if b==0{goto b
}
c= *_i32(a,uint32(l1)+792)
if c==0{goto b
}
e=l0+32
g=l0+36
if g==b{goto c
}
if c==e{goto d
}
*_i32(a,uint32(b)+792)=c
p= *_i32(a,uint32(l1)+792)
*_i32(a,uint32(p)+796)=b
a: *_i32(a,uint32(l1)+796)=0
*_i64(a,uint32(l1)+788)=0
b:h=l0+32
f= *_i32(a,uint32(l0)+32)
if f==0{goto e
}
k= *_i64(a,uint32(l1)+704)
q= *_i64(a,uint32(f)+704)
if uint64(q)<=uint64(k){goto f
}
i=l0+36
j= *_i32(a,uint32(l0)+36)
r= *_i64(a,uint32(j)+704)
if uint64(k)<uint64(r){goto g
}
n=f
h:d= *_i32(a,uint32(n)+796)
if d==i{goto i
}
s= *_i64(a,uint32(d)+704)
if uint64(k)<uint64(s){n=d
goto h
}
*_i32(a,uint32(l1)+796)=d
o= *_i32(a,uint32(d)+792)
*_i32(a,uint32(l1)+792)=o
*_i32(a,uint32(o)+796)=l1
*_i32(a,uint32(d)+792)=l1
i: *_i32(a,uint32(l1)+788)=l0
return
c:if c!=e{*_i32(a,uint32(c)+796)=g
*_i32(a,uint32(g))=c
goto a
}
l=0
*_i32(a,uint32(g))=l
*_i32(a,uint32(e))=l
goto a
d: *_i32(a,uint32(b)+792)=e
*_i32(a,uint32(e))=b
goto a
e: *_i32(a,uint32(l0)+36)=l1
*_i32(a,uint32(l0)+32)=l1
*_i32(a,uint32(l1)+792)=h
*_i32(a,uint32(l1)+796)=l0+36
*_i32(a,uint32(l1)+788)=l0
return
f: *_i32(a,uint32(f)+792)=l1
*_i32(a,uint32(l1)+796)=f
*_i32(a,uint32(h))=l1
*_i32(a,uint32(l1)+792)=h
*_i32(a,uint32(l1)+788)=l0
return
g: *_i32(a,uint32(j)+796)=l1
*_i32(a,uint32(l1)+792)=j
*_i32(a,uint32(i))=l1
*_i32(a,uint32(l1)+796)=i
*_i32(a,uint32(l1)+788)=l0
return
}
func Fn16632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,c,p,d,j,l,e,f,b,q,r,s,t,u,v int32
var w,x,g,y,n,o,z,A,B,C,D,k int32
h=0
if l2&1!=0{k=h
goto c
}
i=int32(uint32(l2)>>1)
c=Fn18720(m,i,2,9134275,4059)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{k=h
goto c
}
if l2!=0{goto d
}
e:if l3!=0{goto f
}
B= *_i32(a,uint32(l0)+36)
Fn18829(m,B,9134275,4084)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+40)=i
*_i32(a,uint32(l0)+36)=c
return 1
c:return k
a:return 0
g:Fn18829(m,c,9134275,4092)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
goto c
d:d=l1
j=c
l=h
h:e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d))
b=0
i:q= *_i32(a,uint32(b)+uint32(_consts[163]))
if f==q{goto j
}
k:s= *_i32(a,uint32(b)+uint32(_consts[164]))
if f==s{goto l
}
m:u= *_i32(a,uint32(b)+uint32(_consts[165]))
if f==u{goto n
}
o:if b==1680{goto g
}
w= *_i32(a,uint32(b)+uint32(_consts[166]))
if f==w{goto p
}
q:b=b+240
goto i
b:y=int32(*_u16(a,uint32(g)+8))
*_u16(a,uint32(j))=uint16(y)
n=2
o=l+n
if uint32(o)<uint32(l2){d=d+8
j=j+n
l=o
goto h
}
goto e
r:g=b+24120160
goto b
s:g=b+24120220
goto b
t:g=b+24120280
goto b
u:g=b+24120340
goto b
j:r= *_i32(a,uint32(b)+uint32(_consts[167]))
if r==e{goto r
}
goto k
l:t= *_i32(a,uint32(b)+uint32(_consts[168]))
if t==e{goto s
}
goto m
n:v= *_i32(a,uint32(b)+uint32(_consts[169]))
if v==e{goto t
}
goto o
p:x= *_i32(a,uint32(b)+uint32(_consts[170]))
if x==e{goto u
}
goto q
f:z= *_i32(a,uint32(l0)+44)
Fn18829(m,z,9134275,4080)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+48)=i
*_i32(a,uint32(l0)+44)=c
return 1
}
func Fn16825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,y,z,h,i,A,B,j,k,C,l,n,D,E,o int32
var F,G,H,p,I,J,q,r,s,b,K,t,L,N,u,O int32
var d,g,P,Q,R,e,S,v,T,w,U,V,x,W int32
f= *_i32(a,uint32(l1)+8)
if uint32(f)<2{goto b
}
c= *_i32(a,uint32(l1))
y=int32(*_u8(a,uint32(c)+1))
z=int32(*_u8(a,uint32(c)))
h=2
i=f-h
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1))=c+h
if y|z<<8!=h{goto b
}
if uint32(i)<2{goto b
}
A=int32(*_u8(a,uint32(c)+3))
B=int32(*_u8(a,uint32(c)+2))
j=4
k=f-j
*_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1))=c+j
if k==0{goto b
}
C=int32(*_u8(a,uint32(c)+4))
l=5
n=f-l
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1))=c+l
if n==0{goto g
}
b:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121362,2053,8688829)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
Fn16899(m,l0,50,353,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
g:if C&255!=0{goto h
}
if l0==0{goto c
}
J= *_i32(a,uint32(l0))
if J!=0{goto c
}
q= *_i32(a,uint32(l0)+2600)
if q!=0{b=q
goto e
}
r= *_i32(a,uint32(l0)+4)
if r==0{goto c
}
s= *_i32(a,uint32(r)+596)
if s!=0{b=s
goto e
}
c:b=0
e:if b!=0{goto i
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9121362,2066,8688829)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u=0
Fn16899(m,l0,50,359,u,u)
a=m.M
O=m.ExcPending
if O==0{return 0
}
a:return 0
h:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9121362,2059,8688829)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=0
Fn16899(m,l0,47,352,p,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121362,2084,8688829)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
x=0
Fn16899(m,l0,50,353,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 0
j:d=0
k:g=0
if b==g{e=g
goto d
}
if d<0{e=g
goto d
}
P= *_i32(a,uint32(b))
if P<=d{e=g
goto d
}
Q= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(Q+d<<2))
e=R
d:S= *_i32(a,uint32(e)+4)
if B<<8|A!=S{goto l
}
*_i32(a,uint32(l0)+2604)=e
return 1
i:if b==0{goto m
}
K= *_i32(a,uint32(b))
t=K
n:if t<=0{goto f
}
goto j
m:t= -1
goto n
l:v=d+1
if b==0{goto o
}
T= *_i32(a,uint32(b))
w=T
p:if v<w{d=v
goto k
}
goto f
o:w= -1
goto p
}
func Fn16924(m*base.Module,l0 int32)int32{a:=m.M
var s,c,d,k,l,n,t,u,v,o,w,p,x,y,e,z int32
var A,B,C,f,D,E,F,G,g,H,q,I,J,r,K,L int32
var N,O,P,Q,h,R,i,S,T,j,U,b int32
s=m.G0
c=s-16
m.G0=c
d=1
k= *_i32(a,uint32(l0)+608)
l= *_i32(a,uint32(k)+20)
if l&171==0{b=d
goto b
}
n= *_i32(a,uint32(k)+16)
t=Fn16945(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+4)
o=Fn16385(m,t,c+12,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if o!=0{goto f
}
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121391,4410,8775735)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=0
Fn16899(m,l0,40,221,e,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=e
b:m.G0=c+16
return b
h:if n&65==0{goto c
}
A= *_i32(a,uint32(c)+12)
if A==0{goto c
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9121391,4416,8775735)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=0
Fn16899(m,l0,40,169,f,f)
a=m.M
D=m.ExcPending
if D==0{b=f
goto b
}
a:return 0
f:p= *_i32(a,uint32(o)+4)
if p&l!=0{goto h
}
goto g
c:if n&2==0{goto d
}
E= *_i32(a,uint32(l0)+932)
if E!=0{goto d
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9121391,4421,8775735)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=0
Fn16899(m,l0,80,786691,g,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=g
goto b
d:if p&8==0{b=d
goto b
}
q= *_i32(a,uint32(l0)+1896)
I= *_i32(a,uint32(q)+668)
if I!=0{b=d
goto b
}
J= *_i32(a,uint32(q)+672)
r=1
K= *_i32(a,uint32(l0)+608)
L=int32(*_u8(a,uint32(K)+20))
if L&8==0{i=r
goto e
}
N=Fn19725(m,J)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N&128!=0{i=r
goto e
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133944,4898,8859919)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=0
Fn17930(m,20,318,h,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=h
e:if i!=0{b=d
goto b
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121391,4432,8775735)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=0
Fn16899(m,l0,40,304,j,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=j
goto b
}
func Fn17177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,Z,aa,ab,t,u,q,v,j,o,c,p,r,w,x int32
var ac,ad,y,ae,z,A,k,B,C,D,E,af,ag,h,ah,F int32
var ai,aj,ak,G,al,H,I,J,K,L,N,l,e,f,O,am int32
var i,an,P,ao,ap,aq,Q,R,S,T,U,s,V,W,n,X int32
var Y,ar,as,g int32
d=0
if l1==d{g=d
goto a
}
if l2<=0{g=d
goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{g=d
goto a
}
Z= *_i32(a,uint32(l0)+44)
if Z==0{g=d
goto a
}
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aa& -16
ab= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(b)+24)
q=t+u
v=ab-q
if v<l2{goto c
}
W=l1
n=l2
X=d
Y=q
d:if n!=0{goto e
}
f:as= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=as+n
return n+X
a:return g
c:j=l1
o=l2
c=v
p=d
r=u
w=q
x=t
g:if r!=0{goto h
}
K=j
L=o
N=p
i: *_i32(a,uint32(b)+28)=0
l=K
e=L
f=N
j:O= *_i32(a,uint32(b)+4)
if O<=e{goto k
}
T= *_i32(a,uint32(b)+28)
U= *_i32(a,uint32(b)+24)
s=T+U
V=O-s
if V<e{j=l
o=e
c=V
p=f
r=U
w=s
x=T
goto g
}
W=l
n=e
X=f
Y=s
goto d
h:if 0<c{goto l
}
z=j
A=o
k=p
B=r
C=x
m:D=B
E=C
n:af= *_i32(a,uint32(l0)+44)
ag= *_i32(a,uint32(b)+20)
h=Fn17210(m,af,ag+E,D)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if h<=0{goto o
}
al= *_i32(a,uint32(b)+28)
H=al+h
*_i32(a,uint32(b)+28)=H
I= *_i32(a,uint32(b)+24)
J=I-h
*_i32(a,uint32(b)+24)=J
if h!=I{D=J
E=H
goto n
}
K=z
L=A
N=k
goto i
l:if c!=0{goto p
}
q:ad= *_i32(a,uint32(b)+24)
y=ad+c
*_i32(a,uint32(b)+24)=y
ae= *_i32(a,uint32(b)+28)
z=j+c
A=o-c
k=c+p
B=y
C=ae
goto m
p:ac= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,ac+w,j,c)
goto q
b:return 0
o:F= *_i32(a,uint32(l0)+44)
ai= *_i32(a,uint32(F)+32)
*_i32(a,uint32(l0)+32)=ai
aj= *_i32(a,uint32(l0)+28)
ak= *_i32(a,uint32(F)+28)
*_i32(a,uint32(l0)+28)=aj|ak&15
if 0<=h{g=k
goto a
}
if 0<k{goto r
}
G=h
s:return G
r:G=k
goto s
k:am= *_i32(a,uint32(l0)+44)
i=Fn17210(m,am,l,e)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if i<=0{goto t
}
R=i+f
S=e-i
if S!=0{l=l+i
e=S
f=R
goto j
}
g=R
goto a
t:P= *_i32(a,uint32(l0)+44)
ao= *_i32(a,uint32(P)+32)
*_i32(a,uint32(l0)+32)=ao
ap= *_i32(a,uint32(l0)+28)
aq= *_i32(a,uint32(P)+28)
*_i32(a,uint32(l0)+28)=ap|aq&15
if 0<=i{g=f
goto a
}
if 0<f{goto u
}
Q=i
v:return Q
u:Q=f
goto v
e:ar= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,ar+Y,W,n)
goto f
}
func Fn17349(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,bc,bd,Z,be,bf,bg,aa,u,ab,v,w,ac,x int32
var c,d,e,ad,y,ae,af,ag,ah,k,ai,z,aj,A,ak,B int32
var al,C,am,D,an,E,F,ao,ap,aq,l,n,o,p,j,q int32
var ar,as,at,G,au,av,aw,H,ax,r,s,t,I,ay,az,aA int32
var aB,J,aC,aD,aE,aF,aG,K,aH,L,N,aI,aJ,O,P,Q int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,R,aW,S,f int32
var g,aX,aY,aZ,a0,a1,a2,a3,a4,T,a5,a6,U,a7,a8,a9 int32
var ba,V,W,X,bh,bb,Y int32
h= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l2)+4)
i=h-b
if i<0{goto e
}
bf=Fn17313(m,l0,h)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{goto f
}
aa=0
if h==aa{Y=aa
goto b
}
u= *_i32(a,uint32(l0))
ab=b<<2
v=u+ab
w= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(l2))
x=0
if b<=x{goto g
}
if 4<=uint32(b){goto h
}
n=u
o=w
p=ac
j=b
q=x
i:if j&1!=0{goto j
}
au=n
av=o
aw=p
H=q
ax=j
k:if j==1{L=H
goto c
}
r=au
s=av
t=aw
I=H
ay=ax
l:az= *_i32(a,uint32(s))
aA=az-I
aB= *_i32(a,uint32(t))
*_i32(a,uint32(r))=aA-aB
J=4
aC= *_i32(a,uint32(s+J))
aD=base.B2i32(uint32(aA)<uint32(aB))+base.B2i32(uint32(az)<uint32(I))
aE=aC-aD
aF= *_i32(a,uint32(t+J))
*_i32(a,uint32(r+J))=aE-aF
aG=base.B2i32(uint32(aE)<uint32(aF))+base.B2i32(uint32(aC)<uint32(aD))
K=8
aH=ay-2
if aH!=0{r=r+K
s=s+K
t=t+K
I=aG
ay=aH
goto l
}
L=aG
c:N=L
m:if i==0{V=v
goto d
}
aI=w+ab
aJ=i&3
if aJ!=0{goto n
}
aU=N
aV=aI
R=v
aW=i
o:if 4294967292<uint32(b-h){V=R
goto d
}
S=aU
f=aV
g=R
aX=aW
p:aY= *_i32(a,uint32(f))
*_i32(a,uint32(g))=aY-S
aZ=4
a0= *_i32(a,uint32(f+aZ))
a1=0
a2=base.B2i32(aY==a1)&S
*_i32(a,uint32(g+aZ))=a0-a2
a3=8
a4= *_i32(a,uint32(f+a3))
if a0!=0{goto q
}
T=a2
r: *_i32(a,uint32(g+a3))=a4-T
a5=12
a6= *_i32(a,uint32(f+a5))
if a4!=0{goto s
}
U=T
t: *_i32(a,uint32(g+a5))=a6-U
if a6!=0{goto u
}
a7=U
v:a8=16
a9=g+a8
ba=aX-4
if ba!=0{S=a7
f=f+a8
g=a9
aX=ba
goto p
}
V=a9
d:W=V-4
X=h
w:bh= *_i32(a,uint32(W))
if bh!=0{Y=X
goto b
}
bb=X-1
if bb!=0{W=W-4
X=bb
goto w
}
Y=0
b: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+4)=Y
return 1
e:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9132833,142,9136560)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Z=0
Fn17930(m,3,100,Z,Z)
a=m.M
be=m.ExcPending
if be==0{return 0
}
a:return 0
f:return 0
g:N=0
goto m
h:c=u
d=w
e=ac
ad=b
y=x
x:ae= *_i32(a,uint32(d))
af=ae-y
ag= *_i32(a,uint32(e))
*_i32(a,uint32(c))=af-ag
if uint32(ae)<uint32(y){goto y
}
ah=0
z:k=4
ai= *_i32(a,uint32(d+k))
z=ah-base.B2i32(uint32(af)<uint32(ag))+ai
aj= *_i32(a,uint32(e+k))
*_i32(a,uint32(c+4))=z-aj
A=8
ak= *_i32(a,uint32(d+A))
B=ak-base.B2i32(uint32(z)<uint32(aj))-base.B2i32(uint32(ai)<uint32(z))
al= *_i32(a,uint32(e+A))
*_i32(a,uint32(c+A))=B-al
C=12
am= *_i32(a,uint32(d+C))
D=am-base.B2i32(uint32(B)<uint32(al))-base.B2i32(uint32(ak)<uint32(B))
an= *_i32(a,uint32(e+C))
*_i32(a,uint32(c+C))=D-an
E=base.B2i32(uint32(D)<uint32(an))+base.B2i32(uint32(am)<uint32(D))
F=16
ao=c+F
ap=e+F
aq=d+F
l=ad-k
if uint32(k)<=uint32(l){c=ao
d=aq
e=ap
ad=l
y=E
goto x
}
if l==0{L=E
goto c
}
n=ao
o=aq
p=ap
j=l
q=E
goto i
y:ah= -1
goto z
j:ar= *_i32(a,uint32(o))
as=ar-q
at= *_i32(a,uint32(p))
*_i32(a,uint32(n))=as-at
G=4
au=n+G
av=o+G
aw=p+G
H=base.B2i32(uint32(as)<uint32(at))+base.B2i32(uint32(ar)<uint32(q))
ax=j-1
goto k
n:O=N
P=aI
Q=v
aK=aJ
aL=i
A:aM= *_i32(a,uint32(P))
*_i32(a,uint32(Q))=aM-O
aN=4
aO=Q+aN
aP=P+aN
aQ=1
aR=aL-aQ
aS=base.B2i32(aM==0)&O
aT=aK-aQ
if aT!=0{O=aS
P=aP
Q=aO
aK=aT
aL=aR
goto A
}
aU=aS
aV=aP
R=aO
aW=aR
goto o
q:T=a1
goto r
s:U=0
goto t
u:a7=0
goto v
}
func Fn17598(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,b,O,P,y,f,l,Q,R,S,g,n,c,T,d,z int32
var o,p,U,A,q,B,V,C,r,h,D,E,W,F,G,e int32
var s,H,X,I,i,Y,Z,t,u,v,aa,ab,ac,J,K,ad int32
var L,j,k,ae,af,w,ag,x int32
N= *_i32(a,uint32(l0)+12)
b=Fn17591(m,l1,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b==0{goto f
}
if b==0{goto g
}
P= *_i32(a,uint32(b))
y=P
h:if y<=0{x=1
goto d
}
f=0
i:l=0
if b==l{g=l
goto c
}
if f<0{g=l
goto c
}
Q= *_i32(a,uint32(b))
if Q<=f{g=l
goto c
}
R= *_i32(a,uint32(b)+4)
S= *_i32(a,uint32(R+f<<2))
g=S
c:n= *_i32(a,uint32(g)+4)
c= *_i32(a,uint32(g)+8)
T=Fn37997(m,c)
a=m.M
d=Fn37984(m,c,44,T+1)
a=m.M
if d==0{goto j
}
z=d+1
if d==c{goto k
}
o=171
p=38
U=int32(*_u8(a,uint32(z)))
if U==0{j=o
k=p
goto b
}
A=d
l:q=A+1
B=int32(*_i8(a,uint32(q)))
if uint32(B)<=127{goto m
}
C=0
n:if C!=0{A=q
goto l
}
r=d-c
h=c
o:D=1
E=int32(*_i8(a,uint32(h)))
if uint32(E)<=127{goto p
}
F=0
q:if F!=0{r=r-D
h=h+D
goto o
}
G=d
e=r
r:s=G-1
H=int32(*_i8(a,uint32(s)))
if uint32(H)<=127{goto s
}
I=0
t:if I!=0{goto u
}
i=Fn18826(m,e+1,9132623,90)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if i==0{j=o
k=p
goto b
}
if e!=0{goto v
}
w:Z=0
*_u8(a,uint32(i+e))=uint8(Z)
t=q
u=i
v=i
e:aa=Fn19068(m,t,n,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn18829(m,v,9132623,99)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if aa!=0{goto x
}
j=171
k=38
b:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9132623,k,8499680)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
w=0
Fn17930(m,13,j,w,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
x=w
d:return x
a:return 0
f:j=172
k=32
goto b
g:y= -1
goto h
j:t=c
u=n
v=0
goto e
k:t=z
u=n
v=0
goto e
m:V=int32(*_u16(a,uint32(B<<1)+uint32(_consts[171])))
C=base.B2i32(8&V!=0)
goto n
p:W=int32(*_u16(a,uint32(E<<1)+uint32(_consts[171])))
F=base.B2i32(8&W!=0)
goto q
s:X=int32(*_u16(a,uint32(H<<1)+uint32(_consts[171])))
I=base.B2i32(8&X!=0)
goto t
u:if h!=s{G=s
e=e-1
goto r
}
j=o
k=p
goto b
v:base.MemoryCopy(m,i,h,e)
goto w
x:J=1
K=f+J
if b==0{goto y
}
ad= *_i32(a,uint32(b))
L=ad
z:if L<=K{x=J
goto d
}
f=K
goto i
y:L= -1
goto z
}
func Fn17831(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,K,L,N,j,O,p,P,Q,R,x,S,y,c,e,T int32
var h,U,k,V,l,W,i,X,Y,Z,z,aa,A,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,B,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,b,f,g,C,aC,D,q int32
var aD,n,E,o,r,s,F,G,aE,aF,t,u,v,H,aG,aH int32
var w,aI,aJ,I,J,aK,aL int32
d=0
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
m.G0=N-32
j= *_i32(a,uint32(l0)+40)
if l1!=0{c=l1
e=d
goto c
}
O= *_i32(a,uint32(l0)+104)
p=Fn17281(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if p!=0{c=p
e=p
goto c
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9127565,261,8494948)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=0
Fn17930(m,16,524291,x,x)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
y=0
b=y
f=d
g=y
b:if b!=0{goto i
}
d:Fn17285(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=m.G0
m.G0=aL+32
return f
h:base.Wasm_trap_unreachable()
for{}
c:Fn17286(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=Fn17288(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k=Fn17288(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=Fn17288(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=Fn17288(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn17288(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{b=c
f=d
g=e
goto b
}
z= *_i32(a,uint32(l0)+68)
aa= *_i32(a,uint32(l0))
A= *_i32(a,uint32(aa)+148)
if A!=0{goto j
}
ai=Fn17312(m,h,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{b=c
f=d
g=e
goto b
}
ak= *_i32(a,uint32(l0)+72)
al=Fn17312(m,k,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{b=c
f=d
g=e
goto b
}
k:an= *_i32(a,uint32(h)+4)
B= *_i32(a,uint32(k)+4)
ao=base.B2i32(B==0)
if an==0{goto l
}
if B==0{goto e
}
ap=Fn17360(m,l,h,j,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{b=c
f=d
g=e
goto b
}
ar=Fn17359(m,i,l,h,j,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{b=c
f=d
g=e
goto b
}
at=Fn17387(m,l,i,2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{b=c
f=d
g=e
goto b
}
av=Fn17360(m,i,k,j,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{b=c
f=d
g=e
goto b
}
ax=Fn17399(m,i,27)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{b=c
f=d
g=e
goto b
}
az=Fn17353(m,h,l,i,j,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{b=c
f=d
g=e
goto b
}
aB= *_i32(a,uint32(h)+4)
if aB==0{b=c
f=d
g=e
goto b
}
e:b=c
f=1
g=e
goto b
a:return 0
j:ab=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,h,z,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{b=c
f=d
g=e
goto b
}
ad= *_i32(a,uint32(l0)+72)
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+148)
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,k,ad,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto k
}
b=c
f=d
g=e
goto b
l:if ao==0{goto e
}
b=c
f=d
g=e
goto b
i:C= *_i32(a,uint32(b)+36)
if C!=0{goto m
}
aC= *_i32(a,uint32(b)+24)
D=aC-1
*_i32(a,uint32(b)+24)=D
q= *_i32(a,uint32(b)+32)
aD= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(aD+D<<2))
if uint32(q)<=uint32(n){goto f
}
E= *_i32(a,uint32(b)+12)
o=q-n
*_i32(a,uint32(b)+12)=E-o
r=1
s=(E-r)&15
if o&r==0{t=o
u=s
goto g
}
F=1
G=o-F
if s!=0{t=G
u=s-F
goto g
}
aE= *_i32(a,uint32(b)+4)
aF= *_i32(a,uint32(aE)+320)
*_i32(a,uint32(b)+4)=aF
t=G
u=15
g:if q==n+r{goto f
}
v=u
H=t
n:if v==0{goto o
}
w=v-1
p:if w!=0{goto q
}
aI= *_i32(a,uint32(b)+4)
aJ= *_i32(a,uint32(aI)+320)
*_i32(a,uint32(b)+4)=aJ
I=15
r:J=H-2
if J!=0{v=I
H=J
goto n
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=n
goto d
m: *_i32(a,uint32(b)+36)=C-1
goto d
o:aG= *_i32(a,uint32(b)+4)
aH= *_i32(a,uint32(aG)+320)
*_i32(a,uint32(b)+4)=aH
w=15
goto p
q:I=w-1
goto r
}
func Fn18308(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,b int32
var S,T,U,V,W int64
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0))=c+d
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+4)=e+f
g= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+8)=g+h
i= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+12)=i+j
k= *_i32(a,uint32(l1)+16)
l= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+16)=k+l
n= *_i32(a,uint32(l1)+20)
o= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+20)=n+o
p= *_i32(a,uint32(l1)+24)
q= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+24)=p+q
r= *_i32(a,uint32(l1)+28)
s= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+28)=r+s
t= *_i32(a,uint32(l1)+32)
u= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+32)=t+u
v= *_i32(a,uint32(l1)+36)
w= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+36)=v+w
x= *_i32(a,uint32(l1)+40)
y= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+40)=x-y
z= *_i32(a,uint32(l1)+44)
A= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+44)=z-A
B= *_i32(a,uint32(l1)+48)
C= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+48)=B-C
D= *_i32(a,uint32(l1)+52)
E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+52)=D-E
F= *_i32(a,uint32(l1)+56)
G= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+56)=F-G
H= *_i32(a,uint32(l1)+60)
I= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+60)=H-I
J= *_i32(a,uint32(l1)+64)
K= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+64)=J-K
L= *_i32(a,uint32(l1)+68)
N= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+68)=L-N
O= *_i32(a,uint32(l1)+72)
P= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+72)=O-P
Q= *_i32(a,uint32(l1)+76)
R= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+76)=Q-R
S= *_i64(a,uint32(l1)+80)
T= *_i64(a,uint32(l1)+88)
U= *_i64(a,uint32(l1)+96)
V= *_i64(a,uint32(l1)+104)
W= *_i64(a,uint32(l1)+112)
*_i64(a,uint32(l0)+112)=W
*_i64(a,uint32(l0)+104)=V
*_i64(a,uint32(l0)+96)=U
*_i64(a,uint32(l0)+88)=T
*_i64(a,uint32(l0)+80)=S
b=120
Fn18302(m,l0+b,l1+b,24213184)
a=m.M
return
}
func Fn18743(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,b,e,f,i,j,c,p,k,q,y,z,A,d int32
var g,B,C,D,E,F,r,G,H,I,J,K,l,L,N,O int32
var s,P,t,Q,R,S,n,T,U,V,W,u,X,o,h int32
_=V
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
b=x-16
m.G0=b
e=1
f= *_i32(a,uint32(l1)+4)
if uint32(f)<=uint32(e){goto h
}
i=f
i:if f!=0{goto j
}
j=22
k:if j<i{h=e
goto b
}
c=i
p=e
l:k=0
*_i32(a,uint32(b)+8)=k
q= *_i32(a,uint32(l0)+80)
if q==k{d=k
goto m
}
y= *_i32(a,uint32(l0)+108)
z=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,y,c,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
m:g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+12)=0
B= *_i32(a,uint32(l1)+28)
C= *_i32(a,uint32(l1)+12)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,g,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto n
}
r= *_i32(a,uint32(l1)+8)
if r==0{goto o
}
G= *_i32(a,uint32(l1)+28)
H=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,g,G,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto c
}
J= *_i32(a,uint32(b)+12)
if J!=0{goto d
}
n=1
e: *_i32(a,uint32(b)+12)=n
p:T= *_i32(a,uint32(l1)+28)
U= *_i32(a,uint32(l1)+20)
V=m.T0[U].(func(*base.Module,int32)int32)(m,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
u= *_i32(a,uint32(b)+12)
Fn18981(m,l0,c,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u<0{goto q
}
if u!=0{goto r
}
o=0
s:if c!=j{c=c+1
p=o
goto l
}
h=o
b:m.G0=b+16
return h
g:base.Wasm_trap_unreachable()
for{}
h:i=e
goto i
j:j=f
goto k
a:return 0
n:Fn18981(m,l0,c,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
goto b
c:n= -1
goto e
d:if d==0{goto f
}
K= *_i32(a,uint32(d))
if K==0{goto f
}
l=d
t:L= *_i32(a,uint32(l1)+28)
N= *_i32(a,uint32(l1)+16)
m.T0[N].(func(*base.Module,int32,int32,int32,int32))(m,l0,l,g,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=l+16
P= *_i32(a,uint32(s))
if P!=0{l=s
goto t
}
f:t= *_i32(a,uint32(l1)+24)
if t==0{n=1
goto e
}
Q= *_i32(a,uint32(l1)+28)
R=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,g,Q,b+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto p
}
goto c
o: *_i32(a,uint32(b)+12)=1
goto d
q:h=0
goto b
r:o=p
goto s
}
func Fn18784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,I,h,o,J,K,L,x,N,y,O,z,A,B,P,b int32
var Q,C,R,p,g,q,r,i,S,T,U,j,D,f,E,k int32
var d,F,V,s,t,W,G,u,l,X,Y,Z,n,v,w,aa int32
var ab,ac,ad,H,ae,e int32
c=0
I=m.G0
h=I-48
m.G0=h
o=Fn18740(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if o==0{e=c
goto b
}
if 18<=uint32(l1){goto h
}
y= *_i32(a,uint32(o))
if y==0{e=c
goto b
}
O= *_i32(a,uint32(y))
if base.B2i32(O==1)==0{e=c
goto b
}
z=0
*_i32(a,uint32(l3)+4)=z
*_i32(a,uint32(l3))=l0
A=o+l1<<2
B= *_i32(a,uint32(A)+4)
if B==z{goto i
}
P= *_i32(a,uint32(B))
b=P
j:Q=base.B2i32(b<=0)
if b<=0{f=c
goto e
}
if 10<=uint32(b){goto k
}
p=h
l:g=0
q=p
m:r= *_i32(a,uint32(A+4))
i=0
if r==i{j=i
goto c
}
if g<0{j=i
goto c
}
S= *_i32(a,uint32(r))
if S<=g{j=i
goto c
}
T= *_i32(a,uint32(r)+4)
U= *_i32(a,uint32(T+g<<2))
j=U
c: *_i32(a,uint32(q))=j
D=g+1
if b!=D{g=D
q=q+4
goto m
}
f=p
e:if Q|f==0{e=c
goto b
}
E=1
if 0<b{goto n
}
o:if f==h{e=E
goto b
}
Fn18829(m,f,9134398,259)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=E
b:m.G0=h+48
return e
a:return 0
h:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9134398,37,8809639)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x=0
Fn17930(m,15,524550,x,x)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=c
goto b
i:b= -1
goto j
k:C=Fn18720(m,b,4,9134398,242)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if C==0{f=c
goto e
}
p=C
goto l
n:k=f
d=0
p:F= *_i32(a,uint32(k))
if F==0{goto f
}
V= *_i32(a,uint32(F)+12)
if V==0{goto f
}
s=0
t= *_i32(a,uint32(l3)+4)
if t==s{v=s
goto g
}
if t==0{goto q
}
W= *_i32(a,uint32(t))
G=W
r:if G<=d{v=s
goto g
}
u= *_i32(a,uint32(l3)+4)
l=0
if u==l{n=l
goto d
}
if d<0{n=l
goto d
}
X= *_i32(a,uint32(u))
if X<=d{n=l
goto d
}
Y= *_i32(a,uint32(u)+4)
Z= *_i32(a,uint32(Y+d<<2))
n=Z
d:v=n
g:w= *_i32(a,uint32(k))
aa= *_i32(a,uint32(w))
ab= *_i32(a,uint32(w)+4)
ac= *_i32(a,uint32(w)+12)
m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l2,v,l3,d,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:H=d+1
if b!=H{k=k+4
d=H
goto p
}
goto o
q:G= -1
goto r
}
func Fn19517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,d,i,j,b,q,r,s,k,l,t,u,v,g,w,x int32
var h,y,f,z,A,B,C,D,E,F,e,G,n,H,I,J int32
var K,L,N,O,o,P,Q,c int32
p=m.G0
d=p-16
m.G0=d
switch l1-3{case 0:goto d
case 1:goto e
default:c=0
}
b:m.G0=d+16
return c
e: *_i32(a,uint32(d)+12)=l6
*_i32(a,uint32(d)+8)=l5
*_i32(a,uint32(d)+4)=l2
o=0
P=Fn19519(m,l0,d+4,o,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
goto b
d:i=1
if l2==0{c=i
goto b
}
j= *_i32(a,uint32(l0)+12)
b=Fn18827(m,12,9131357,138)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto f
}
r=Fn18840(m,l2,9131357,145)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b))=r
if l6==0{goto g
}
u=Fn18840(m,l6,9131357,148)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=u
g=Fn19457(m,l2,l5,l6)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if g==0{f=0
goto c
}
x= *_i32(a,uint32(b)+8)
if x==0{f=g
goto c
}
h=g
h:y= *_i32(a,uint32(b))
if y!=0{goto i
}
f=h
c:Fn19464(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b))
Fn18829(m,A,9131357,118)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+8)
Fn18829(m,C,9131357,119)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9131357,120)
a=m.M
E=m.ExcPending
if E==0{c=0
goto b
}
a:return 0
f:c=0
goto b
i:Fn19464(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j==0{goto j
}
n=j
k:H=Fn19448(m,n,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<H{c=i
goto b
}
l:J= *_i32(a,uint32(b))
Fn18829(m,J,9131357,118)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+8)
Fn18829(m,L,9131357,119)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn18829(m,b,9131357,120)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=0
goto b
g:k=0
l=Fn19457(m,l2,l5,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l!=0{h=l
goto h
}
f=k
goto c
j:e=Fn19435(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e!=0{goto m
}
n:if e==0{goto l
}
*_i32(a,uint32(l0)+12)=e
n=e
goto k
m: *_i32(a,uint32(e)+24)=11966
goto n
}
func Fn19571(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,C,r,D,E,s,c,t,g,F,u,G,H,k,l,I int32
var J,R,K,S,T,d,U,V,v,W,X,Y,Z,L,aa,ab int32
var ac,ad,b,n,ae,af,N,ag,O,w,o,ah,ai,aj,p,ak int32
var h,q,al,e,am,P,x,y,z,A,an,ao,Q,ap,i,j int32
var aq,ar,B int32
f=0
C= *_i32(a,uint32(l2)+8)
if C==f{goto g
}
r= *_i32(a,uint32(l2)+4)
D=8934155
E=int32(*_u8(a,uint32(r)))
if E==0{goto h
}
s=r+1
c=D
t=7
g=E
i:F=int32(*_u8(a,uint32(c)))
if g!=F{k=c
l=g
goto c
}
if F==0{k=c
l=g
goto c
}
if t==0{k=c
l=g
goto c
}
u=1
G=c+u
H=int32(*_u8(a,uint32(s)))
if H!=0{s=s+u
c=G
t=t-u
g=H
goto i
}
k=G
l=0
c:I=k
J=l
j:R=int32(*_u8(a,uint32(I)))
if J-R==0{goto k
}
T=Fn37990(m,r,8934300)
a=m.M
if T!=0{B=f
goto d
}
d=Fn17099(m,24362904)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if d==0{B= -1
goto d
}
V= *_i32(a,uint32(l2)+8)
v=Fn19531(m,l1,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if v==0{goto l
}
ab=Fn19802(m,d,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn19532(m,l1,v)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b= *_i32(a,uint32(d))
n=0
*_i32(a,uint32(d))=n
Fn19982(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ab==0{i=n
j=b
goto b
}
if b==0{goto m
}
af= *_i32(a,uint32(b))
N=af
n:if N<=0{i=n
j=b
goto b
}
if b==0{goto o
}
ag= *_i32(a,uint32(b))
O=ag
p:w=O-1
o=0
if b==o{p=o
goto e
}
if w<0{p=o
goto e
}
ah= *_i32(a,uint32(b))
if ah<=w{p=o
goto e
}
ai= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(ai+w<<2))
p=aj
e:ak= *_i32(a,uint32(p)+8)
if ak!=0{goto q
}
h=0
q=b
r:al= *_i32(a,uint32(l0))
if al!=0{goto s
}
e=Fn17099(m,24350660)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0))=e
if e==0{goto t
}
if h!=0{goto u
}
*_i32(a,uint32(e)+4)=q
P=1
*_i32(a,uint32(e))=P
return P
d:return B
b:Fn19451(m,i,301)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn19451(m,j,12010)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
B= -1
goto d
f:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9132534,y,8935339)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Q=0
Fn17930(m,34,A,Q,Q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=x
j=z
goto b
g:x=0
y=74
z=f
A=124
goto f
q:x=n
y=108
z=b
A=161
goto f
h:I=D
J=0
goto j
k:K=Fn19573(m,l1,C)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if K!=0{h=K
q=f
goto r
}
i=0
j=f
goto b
a:return 0
l:Fn19982(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9132534,92,8935339)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
L=0
Fn17930(m,34,150,L,L)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return-1
m:N= -1
goto n
o:O= -1
goto p
s:x=h
y=115
z=q
A=160
goto f
t:i=h
j=q
goto b
u: *_i32(a,uint32(e)+4)=h
*_i32(a,uint32(e))=0
return 1
}
func Fn19887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,q,b,r,s,t,u,v,h,c,w,x,y,i,z,j int32
var A,B,C,D,k,E,l,d,F,n,G,H,I,J,o,K int32
var L,p,N,O,e,f,P,Q int32
g= *_i32(a,uint32(l3)+4)
if g!=0{goto i
}
j:b=Fn18827(m,12,9132048,70)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
if l0==0{goto c
}
s= *_i32(a,uint32(l1)+4)
t=Fn19065(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==746{goto k
}
h= *_i32(a,uint32(l0)+4)
if h!=0{j=h
goto e
}
c=Fn19438(m,12231)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c!=0{goto l
}
m: *_i32(a,uint32(l0)+4)=c
if c!=0{j=c
goto e
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9132048,85,8968310)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn17930(m,34,524299,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:Fn18829(m,b,9132048,129)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:return 0
i:q= *_i32(a,uint32(l3))
if uint32(g)<=uint32(q){goto d
}
goto j
a:return 0
c:if l4==0{goto f
}
l= *_i32(a,uint32(l3)+16)
if l!=0{n=l
goto g
}
d=Fn19435(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d!=0{goto n
}
o: *_i32(a,uint32(l3)+16)=d
if d!=0{n=d
goto g
}
o=99
p:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9132048,o,8968310)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p=0
Fn17930(m,34,524303,p,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l0==0{goto b
}
O= *_i32(a,uint32(l0)+8)
if b==O{goto q
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto h
}
f= *_i32(a,uint32(e))
if f==0{goto h
}
*_i32(a,uint32(e))=f-1
P= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(P!=0)|base.B2i32(f<3)
h:goto b
k:v= *_i32(a,uint32(l0)+8)
if v!=0{goto b
}
*_i32(a,uint32(l0)+8)=b
goto c
e:A=Fn19448(m,j,b)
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
Fn17929(m,9132048,89,8968310)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn17930(m,34,524303,k,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l: *_i32(a,uint32(c)+20)=12232
goto m
f:I= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=I+1
if l2==0{goto r
}
J= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=J+1
return b
g:G=Fn19448(m,n,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto f
}
o=103
goto p
n: *_i32(a,uint32(d)+24)=12233
goto o
r:return b
q: *_i32(a,uint32(l0)+8)=0
goto b
}
func Fn19898(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,N,O,P,c,Q,v,R,S,T,w,b,U,V,W,x int32
var X,Y,e,Z,aa,ab,y,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var k,l,n,z,A,B,o,C,p,al,am,an,ao,D,ap,aq int32
var ar,q,r,s,E,F,G,t,H,u,g,as,f,h,at,au int32
var av,i,aw,I,ax,J,K,ay,L,d int32
_=S
j=0
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
c=P-128
m.G0=c
if l1==0{goto h
}
R= *_i32(a,uint32(l1))
S=Fn19064(m,c- -64,50,R,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
w=0
b=Fn18003(m,w,c- -64,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if b==0{goto i
}
e=Fn18082(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if e<=0{goto j
}
ae= *_i32(a,uint32(l1)+8)
if ae!=e{g=j
goto c
}
af= *_i32(a,uint32(l1)+24)
if af!=e{g=j
goto c
}
ag= *_i32(a,uint32(l0)+40)
ah=Fn19957(m,ag,b,c,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto k
}
ak= *_i32(a,uint32(l1)+16)
k=0
if e==k{p=k
goto e
}
l=c
n=ak
z=e
l:A=int32(*_u8(a,uint32(l)))
B=int32(*_u8(a,uint32(n)))
if A==B{goto m
}
p=A-B
e:if p!=0{g=j
goto c
}
al=Fn19955(m,l0,b,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto n
}
ar= *_i32(a,uint32(l1)+32)
q=0
if e==q{u=q
goto f
}
r=c
s=ar
E=e
o:F=int32(*_u8(a,uint32(r)))
G=int32(*_u8(a,uint32(s)))
if F==G{goto p
}
u=F-G
f:g=base.B2i32(u==0)
c:Fn17981(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=g
b:m.G0=c+128
return d
g:base.Wasm_trap_unreachable()
for{}
q:f=0
r:h=0
if l2==h{i=h
goto d
}
if f<0{i=h
goto d
}
at= *_i32(a,uint32(l2))
if at<=f{i=h
goto d
}
au= *_i32(a,uint32(l2)+4)
av= *_i32(a,uint32(au+f<<2))
i=av
d:aw= *_i32(a,uint32(i))
I=Fn19898(m,l0,aw,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if I<=0{d=I
goto b
}
J=1
K=f+J
if l2==0{goto s
}
ay= *_i32(a,uint32(l2))
L=ay
t:if K<L{f=K
goto r
}
d=J
goto b
h:if l2==0{goto u
}
Q= *_i32(a,uint32(l2))
v=Q
v:if v<=0{d=1
goto b
}
goto q
u:v= -1
goto v
a:return 0
i:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9118491,319,9017014)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
x=0
Fn17930(m,39,119,x,x)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17981(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d= -1
goto b
j:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9118491,325,9017014)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
y=0
Fn17930(m,39,107,y,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17981(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d= -1
goto b
k:Fn17981(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d= -1
goto b
m:o=1
C=z-o
if C!=0{l=l+o
n=n+o
z=C
goto l
}
p=k
goto e
n:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9118491,340,9017014)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
D=0
Fn17930(m,39,102,D,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17981(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d= -1
goto b
p:t=1
H=E-t
if H!=0{r=r+t
s=s+t
E=H
goto o
}
u=q
goto f
s:L= -1
goto t
}
func Fn20654(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,N,b,O,i,j,r,s,c,P,k,d,t,u,v,w int32
var e,l,f,x,g,h,y,z,A,n,B,C,D,E,F,o int32
var G,H,I,p,J,K,L int32
q=0
N=m.G0
b=N-16
O= *_i32(a,uint32(l1)+8)
i=O
j=q
a:if uint32(i)<10{L=q
goto b
}
r=10
s=i-r
*_i32(a,uint32(l1)+8)=s
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=c+r
P=int32(*_u16(a,uint32(c)+8))
k= *_i32(a,uint32(c)+4)
d=524288
t= *_i32(a,uint32(c))
u=1048575
v=t&u
w=d-v
e=31
l=w>>(uint(e)%32)
*_i32(a,uint32(b)+12)=l
f= -1
x=l^f
*_i32(a,uint32(b)+12)=x
g=l0+j
h=8904705
*_i32(a,uint32(g))=x&w|l&(h-v)
y=12
z=k<<(uint(y)%32)&1044480|int32(uint32(t)>>20)
A=d-z
n=A>>(uint(e)%32)
*_i32(a,uint32(b)+12)=n
B=n^f
*_i32(a,uint32(b)+12)=B
C=4
*_i32(a,uint32(g+C))=B&A|n&(h-z)
D=8
E=int32(uint32(k)>>(uint(D)%32))&u
F=d-E
o=F>>(uint(e)%32)
*_i32(a,uint32(b)+12)=o
G=o^f
*_i32(a,uint32(b)+12)=G
*_i32(a,uint32(g+D))=G&F|o&(h-E)
H=P<<(uint(C)%32)|int32(uint32(k)>>28)
I=d-H
p=I>>(uint(e)%32)
*_i32(a,uint32(b)+12)=p
J=p^f
*_i32(a,uint32(b)+12)=J
*_i32(a,uint32(g+y))=J&I|p&(h-H)
K=j+16
if K!=1024{i=s
j=K
goto a
}
L=1
b:return L
}
func Fn21881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,s,b,t,u,v,h,w,x,y,z,A,d,B,i,j int32
var C,D,E,F,G,H,I,k,e,c,l,J,K,n,L,o int32
var p,q,N,O,P,Q,R,S,T,U,V,r,W,X,f int32
var Y int64
g=0
if l0==g{f=g
goto b
}
s= *_i32(a,uint32(l0))
b=Fn18827(m,32,9121663,68)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b))=s
*_i32(a,uint32(b)+4)=1
x=int32(*_u8(a,uint32(l0)+4))
if x&3!=0{goto e
}
f:f=b
b:return f
a:return 0
d:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9121663,491,8765025)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,57,524345,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
e:y= *_i32(a,uint32(l0)+8)
if y==0{goto g
}
k=16
e=b+k
c=l0+k
l= *_i32(a,uint32(c)+4)
if l!=0{goto h
}
n=0
i: *_i32(a,uint32(e)+4)=n
L= *_i32(a,uint32(c))
*_i32(a,uint32(e))=L
o=1
j:if o==0{goto k
}
Fn20064(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=Y
*_i64(a,uint32(l0)+8)=0
goto f
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9121663,500,8765025)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
Fn17930(m,57,158,d,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i= *_i32(a,uint32(b)+4)
j=1
*_i32(a,uint32(b)+4)=i-j
if j<i{f=d
goto b
}
C= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(b)+12)
Fn18836(m,C,D,9121663,93)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+24)
Fn18829(m,F,9121663,94)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn20064(m,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18829(m,b,9121663,97)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
h:J=Fn18033(m,l)
a=m.M
if J!=0{K= *_i32(a,uint32(c)+4)
n=K
goto i
}
o=0
goto j
k:p= *_i32(a,uint32(b)+4)
q=1
*_i32(a,uint32(b)+4)=p-q
if p<=q{goto l
}
c:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121663,513,8765025)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=0
Fn17930(m,57,786691,r,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 0
l:N= *_i32(a,uint32(b)+8)
O= *_i32(a,uint32(b)+12)
Fn18836(m,N,O,9121663,93)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+24)
Fn18829(m,Q,9121663,94)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn20064(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn18829(m,b,9121663,97)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
goto c
}
func Fn22235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,x,l,o,p,j,g,d,e,h,y,z,A,B,C,D int32
var E,q,F,G,H,i,b,c,r,s,I,J,t,K,L,N int32
var u,n,v,O,P,Q,R,S,w,f int32
k=0
x=m.G0
l=x-16
m.G0=l
if l0==k{f=k
goto a
}
o=1
if l1==0{f=o
goto a
}
p= *_i32(a,uint32(l1))
if p==0{f=o
goto a
}
j=l1
g=p
d=0
e=k
h=k
f:y=int32(*_u8(a,uint32(g)))
switch y-110{case 0:goto g
default:i=d
b=e
c=h
case 5:goto h
}
b:r=j+20
s= *_i32(a,uint32(r))
if s!=0{j=r
g=s
d=i
e=b
h=c
goto f
}
if b==0{goto d
}
I=Fn18900(m,b,l0+20)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if I!=0{goto d
}
f=0
a:m.G0=l+16
return f
e:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
Fn17929(m,9111571,q,8673272)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
*_i32(a,uint32(l))=g
Fn17930(m,57,252,9040380,l)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
f=0
goto a
h:A=int32(*_u8(a,uint32(g)+1))
if A!=105{i=d
b=e
c=h
goto b
}
B=int32(*_u8(a,uint32(g)+2))
if B!=103{i=d
b=e
c=h
goto b
}
C=int32(*_u8(a,uint32(g)+3))
if C!=110{i=d
b=e
c=h
goto b
}
D=int32(*_u8(a,uint32(g)+4))
if D!=97{i=d
b=e
c=h
goto b
}
E=Fn37990(m,8910183,g+5)
a=m.M
if E!=0{i=d
b=e
c=h
goto b
}
if d==0{i=j
b=e
c=j
goto b
}
q=368
goto e
g:z=Fn37990(m,8916750,g+1)
a=m.M
if z!=0{i=d
b=e
c=h
goto b
}
if e==0{i=d
b=j
c=h
goto b
}
q=328
goto e
c:return 0
d:t=1
K= *_i32(a,uint32(l0)+12)
if K!=32768{f=t
goto a
}
if c==0{f=t
goto a
}
L= *_i32(a,uint32(l0)+344)
Fn18829(m,L,9130168,952)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
*_i64(a,uint32(l0)+344)=0
u=0
n=l0+344
v=l0+348
O=Fn18914(m,c,n,u,v)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
if O==0{f=u
goto a
}
Q= *_i32(a,uint32(v))
if Q!=0{f=1
goto a
}
R= *_i32(a,uint32(n))
Fn18829(m,R,9130168,960)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
w=0
*_i32(a,uint32(n))=w
f=w
goto a
}
func Fn22606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var t,b,u,e,v,h,i,c,w,x,y,z,A,j,B,C int32
var D,E,F,G,H,I,J,K,L,k,N,O,P,Q,l,R int32
var n,f,o,d,S,T,U,V,p,W,g,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,q,am,r,an,ao,s int32
_,_,_,_,_,_,_,_,_=C,H,J,P,X,aa,af,ah,aj
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0))
e=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= -1
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=h
i=0
if e==i{g=i
goto d
}
c=Fn17400(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c!=0{goto g
}
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9128357,176,8983500)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,9,524295,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=c
d:X=Fn17198(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17401(m,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s=0
i:m.G0=b+32
return s
a:return 0
e:am= *_i32(a,uint32(b)+16)
if am!=0{goto j
}
r=9328761
k:an=Fn22603(m,l0,2,9137785,r,q,l3,l4)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=an
goto i
f:Fn17401(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
q=0
goto e
b:aj=Fn17198(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto f
l:aa=Fn17932(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c)+4)
ad=Fn17207(m,e,ac+16,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn17933(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn17198(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d!=ad{goto f
}
q=c
goto e
m:C=Fn17932(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(c)+4)
F=Fn17207(m,e,E,16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn17933(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if F!=16{goto b
}
J=Fn17932(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+28)=L
k=16
N=Fn21044(m,b+28,k,b+20,b+24,b+k,b+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn17933(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if N<=0{goto b
}
l= *_i32(a,uint32(b)+24)
R= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(b)+12)
f=int32(uint32(l+7)>>3)
if R!=0{goto n
}
if n!=0{goto o
}
o=4
d=int32(uint32(l+15)>>(uint(o)%32))*5+f<<1+o
c:if 102400<uint32(d){goto b
}
S=Fn17402(m,c,d+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto l
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9128357,201,8983500)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
p=0
Fn17930(m,9,524295,p,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=c
goto d
g:x=Fn17402(m,c,16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto m
}
goto h
n:if n==0{d=f<<1- -64
goto c
}
d=f*3+44
goto c
o:d=f+4
goto c
j:r=9328846
goto k
}
func Fn22861(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var n,o,p,q,r,s,t,u,v,w,x,y,z,A,B,C int32
var f,D,g,E,c,F,G,H,i,I,d,J,K,L,N,O int32
var P,h,Q,R,S,T,e,b,U int32
var j,V,k,l int64
_,_,_=w,y,O
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
if l0==0{goto f
}
if l1==0{goto g
}
if 2147483391<uint64(l1){e=0
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[173]))
f=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=base.I32_wrap_i64(l1)
E= *(*int32)(unsafe.Add(a,_consts[174]))
c=m.T0[E].(func(*base.Module,int32)int32)(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f==c{goto h
}
G= *(*int32)(unsafe.Add(a,_consts[172]))
if G!=0{goto i
}
R= *(*int32)(unsafe.Add(a,_consts[175]))
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=S
c:b=e
b:U=m.G0
m.G0=U+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:q=Fn22859(m,l1)
a=m.M
r=m.ExcPending
if r==0{b=q
goto b
}
a:return 0
g:s= *(*int32)(unsafe.Add(a,_consts[172]))
if s!=0{goto j
}
k:A= *(*int32)(unsafe.Add(a,_consts[176]))
m.T0[A].(func(*base.Module,int32))(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=0
goto b
j:t= *(*int32)(unsafe.Add(a,_consts[173]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=z-1
goto k
h:b=l0
goto b
i:H= *(*int32)(unsafe.Add(a,_consts[179]))
if uint32(H)<uint32(g){goto l
}
m:i=c-f
if i<=0{goto d
}
j=int64(*(*uint32)(unsafe.Add(a,_consts[177])))
V= *(*int64)(unsafe.Add(a,_consts[180]))
k=base.I64_extend_i32_u(i)
if j<V-k{goto d
}
l= *(*int64)(unsafe.Add(a,_consts[181]))
if l<=0{goto d
}
if l-k<=j{e=0
goto c
}
d:I= *(*int32)(unsafe.Add(a,_consts[175]))
d=m.T0[I].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d==0{e=0
goto c
}
K= *(*int32)(unsafe.Add(a,_consts[173]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[177]))
h=P+(L-f)
*(*int32)(unsafe.Add(a,_consts[177]))=h
Q= *(*int32)(unsafe.Add(a,_consts[182]))
if uint32(h)<=uint32(Q){goto n
}
*(*int32)(unsafe.Add(a,_consts[182]))=h
b=d
goto b
l: *(*int32)(unsafe.Add(a,_consts[179]))=g
goto m
n:b=d
goto b
}
func Fn23021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,e,b,c,i,j,r,s,t,k,u,l,v,w,x,y int32
var z,h,A,B,f,C,D,E,F,n,o,G,p,q,H,I int32
var d int32
g=0
e=m.G0
b=e+ -64
m.G0=b
if l0!=0{goto c
}
i=8491420
d:j=21
Fn22847(m,j,i,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=95345
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=j
b:m.G0=b- -64
return d
e:t=int32(*_u8(a,uint32(l0)+151))
if t!=1{goto f
}
z=int32(*_i16(a,uint32(l0)+16))
if uint32(z)<=uint32(l1){goto g
}
B= *_i32(a,uint32(l0)+100)
f=B+l1*40
C=int32(*_u8(a,uint32(f)+17))
if C&144==0{goto h
}
i:Fn22978(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0))
n=F
j:o=0
*_i32(a,uint32(n)+64)=o
G=1
*_u16(a,uint32(f)+16)=uint16(G)
p= *_i32(a,uint32(l0)+220)
if p==o{d=g
goto b
}
if 30<uint32(l1){goto k
}
q=int32(1)<<(uint(l1)%32)
l:if p&q==0{d=g
goto b
}
H=int32(*_u16(a,uint32(l0)+152))
I=H&65532|1
*_u16(a,uint32(l0)+152)=uint16(I)
d=g
goto b
c:c= *_i32(a,uint32(l0))
if c!=0{goto e
}
i=8491375
goto d
a:return 0
f: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=95349
*_i32(a,uint32(b)+48)=8900726
k=21
Fn22847(m,k,9158234,e+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=21
*_i32(a,uint32(c)+64)=l
Fn22921(m,c,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+32)=w
Fn22847(m,21,9158811,e+-32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=95353
*_i32(a,uint32(b)+16)=8900726
Fn22847(m,21,9158234,e+-48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=k
goto b
g:h=25
*_i32(a,uint32(c)+64)=h
Fn22921(m,c,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=h
goto b
h:D= *_i32(a,uint32(f)+24)
if D==0{n=c
goto j
}
goto i
k:q= -2147483648
goto l
}
func Fn23198(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,b,d,i,j,k,l,n,o,p,q,f,r,s,t int32
var u,v,w,x,y,g,z,c int32
e=0
h=m.G0
b=h-32
m.G0=b
d= *_i32(a,uint32(l0)+52)
i=int32(*_u8(a,uint32(d)+21))
*_u8(a,uint32(l0)+11)=uint8(i)
if 10<=uint32(l1){goto c
}
s=0
*_u8(a,uint32(l0)+8)=uint8(s)
t=4
*_u8(a,uint32(l0)+10)=uint8(t)
switch l1-2{case 0:goto d
default:case 3:goto e
}
*_i32(a,uint32(l0)+80)=15606
*_i32(a,uint32(l0)+76)=15608
y=0
*_u16(a,uint32(l0)+1)=uint16(y)
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=75306
*_i32(a,uint32(b)+16)=8713303
g=11
Fn22847(m,g,9158234,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=g
a:m.G0=b+32
return c
c:j=1
*_u8(a,uint32(l0)+8)=uint8(j)
k=0
*_u8(a,uint32(l0)+10)=uint8(k)
switch l1-10{case 0:goto f
default:case 3:goto g
}
*_i32(a,uint32(l0)+80)=15606
*_i32(a,uint32(l0)+76)=15607
q=0
*_u16(a,uint32(l0)+1)=uint16(q)
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=75282
*_i32(a,uint32(b))=8713303
f=11
Fn22847(m,f,9158234,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c=f
goto a
f: *_i32(a,uint32(l0)+80)=15606
*_i32(a,uint32(l0)+76)=15607
o=0
*_u16(a,uint32(l0)+1)=uint16(o)
p= *_i32(a,uint32(d)+26)
*_i32(a,uint32(l0)+14)=p
c=e
goto a
g: *_i32(a,uint32(l0)+80)=15571
*_i32(a,uint32(l0)+76)=15572
l=257
*_u16(a,uint32(l0)+1)=uint16(l)
n= *_i32(a,uint32(d)+30)
*_i32(a,uint32(l0)+14)=n
c=e
goto a
b:return 0
e: *_i32(a,uint32(l0)+80)=15609
*_i32(a,uint32(l0)+76)=15610
w=1
*_u16(a,uint32(l0)+1)=uint16(w)
x= *_i32(a,uint32(d)+30)
*_i32(a,uint32(l0)+14)=x
c=e
goto a
d: *_i32(a,uint32(l0)+80)=15606
*_i32(a,uint32(l0)+76)=15608
u=0
*_u16(a,uint32(l0)+1)=uint16(u)
v= *_i32(a,uint32(d)+26)
*_i32(a,uint32(l0)+14)=v
c=e
goto a
}
func Fn23437(m*base.Module,l0 int32){a:=m.M
var g,b,k,l,n,c,o,p,q,r,s,t,u,v,w,x int32
var y,h,z,A,B,C,D,d,E,F,G,H,I,J,K,L int32
var i,e,P,j,f,N,Q,R,O int32
g=0
if l0==g{goto a
}
b= *_i32(a,uint32(l0))
if b<2{goto a
}
k=b-1
l=3
n=k&l
if uint32(l)<=uint32(b-2){goto b
}
C=g
D=b
c:d=D*48+l0-76
E=C
F=n
d:G=48
H=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(d+G))=uint8(H)
I=E|H
J=F-1
if J!=0{d=d-G
E=I
F=J
goto d
}
K=I
e:L=0
*_u8(a,uint32(l0)+20)=uint8(L)
if K&16==L{goto a
}
i=b*48+l0-28
e=b-2
f:P=int32(*_u8(a,uint32(i)))
if P&16==0{goto g
}
j=e
h:f=j*48+l0+20
N=j+1
i:Q=int32(*_u8(a,uint32(f)))
R=Q|64
*_u8(a,uint32(f))=uint8(R)
O=N-1
if 0<O{f=f-48
N=O
goto i
}
a:return
b:c=b*48+l0-220
o=g
p=b
q=k& -4
j:r=192
s=c+144
t=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(c+r))=uint8(t)
u=c+96
v=int32(*_u8(a,uint32(u)))
w=c+48
x=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(u))=uint8(x)
*_u8(a,uint32(s))=uint8(v)
y=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(w))=uint8(y)
h=y|(x|(v|(o|t)))
z=4
A=p-z
B=q-z
if B!=0{c=c-r
o=h
p=A
q=B
goto j
}
if n==0{K=h
goto e
}
C=h
D=A
goto c
g:if 3<=e+2{i=i-48
e=e-1
goto f
}
j= -1
goto h
}
func Fn23567(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,j,w,g,r,h,x,e,k,l,s,c,y,z,A,B int32
var t,C,D,n,o,E,f,F,b,G,H,I,p,J,i,u int32
var K,L,v int32
var d int64
q= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1)+40)
if j!=0{goto d
}
g=0
e:r=1
h=Fn23568(m,q,g+r,r)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h==0{goto c
}
if g<=0{goto c
}
e=j+16
k=h+20
l=0
f:s=e-8
c= *_i32(a,uint32(s))
y=int32(*_u8(a,uint32(c)+5))
if y&2!=0{goto g
}
B=int32(*_u16(a,uint32(e+4)))
t=Fn23569(m,l0,l1,B-1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if t==0{goto h
}
n=t
i:o= *_i32(a,uint32(n))
if o==0{goto j
}
E=Fn37997(m,o)
a=m.M
f=E&1073741823
if f==0{goto k
}
F= *_i32(a,uint32(l0))
b=Fn22872(m,F,base.I64_extend_i32_u(f+53))
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{goto l
}
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
H=65535
*_u16(a,uint32(b)+34)=uint16(H)
I=114
*_u8(a,uint32(b))=uint8(I)
p=b+52
*_i32(a,uint32(b)+8)=p
if f!=0{goto m
}
n: *_i32(a,uint32(b)+24)=1
J=0
*_u8(a,uint32(f+p))=uint8(J)
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=8704
i=b
b: *_i32(a,uint32(s))=i
u=n
o: *_i32(a,uint32(k))=u
K= *_i32(a,uint32(h)+16)
L=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(K+l))=uint8(L)
v=l+1
if g!=v{e=e+16
k=k+4
l=v
goto f
}
c:return h
d:w= *_i32(a,uint32(j))
g=w
goto e
a:return 0
g:z=Fn23081(m,l0,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
u=z
goto o
h:D= *_i32(a,uint32(q)+8)
n=D
goto i
j:i=c
goto b
k:i=c
goto b
l:i=c
goto b
m:base.MemoryCopy(m,p,o,f)
goto n
}
func Fn23568(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,h,d,w,x,y,z,k,A,l,B,n,o,e,C,p int32
var i,c,D,E,q,f,F,G,H,I,r,J,s,K,t,u int32
var g,L,v,b int32
j=l1
h=j+l2
if 65536<=h{goto c
}
i=h*5
c=Fn22872(m,l0,base.I64_extend_i32_u(i+20))
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if c!=0{goto d
}
f=0
F=int32(*_u8(a,uint32(l0)+87))
if F!=0{b=f
goto a
}
G=int32(*_u8(a,uint32(l0)+88))
if G!=0{b=f
goto a
}
H=1
*_u8(a,uint32(l0)+87)=uint8(H)
I= *_i32(a,uint32(l0)+200)
if 0<I{goto e
}
f:r=0
*_u16(a,uint32(l0)+308)=uint16(r)
J= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=J+1
s= *_i32(a,uint32(l0)+268)
if s==r{b=f
goto a
}
Fn22913(m,s,8402340,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
t= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(t)+12)=7
u= *_i32(a,uint32(t)+168)
if u==0{b=f
goto a
}
g=u
g: *_i32(a,uint32(g)+12)=7
L= *_i32(a,uint32(g)+40)
*_i32(a,uint32(g)+40)=L+1
v= *_i32(a,uint32(g)+168)
if v!=0{g=v
goto g
}
b=f
a:return b
c:d=0
w=int32(*_u8(a,uint32(l0)+87))
if w!=0{b=d
goto a
}
x=int32(*_u8(a,uint32(l0)+88))
if x!=0{b=d
goto a
}
y=1
*_u8(a,uint32(l0)+87)=uint8(y)
z= *_i32(a,uint32(l0)+200)
if 0<z{goto h
}
i:k=0
*_u16(a,uint32(l0)+308)=uint16(k)
A= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=A+1
l= *_i32(a,uint32(l0)+268)
if l==k{b=d
goto a
}
Fn22913(m,l,8402340,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
n= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(n)+12)=7
o= *_i32(a,uint32(n)+168)
if o==0{b=d
goto a
}
e=o
j: *_i32(a,uint32(e)+12)=7
C= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=C+1
p= *_i32(a,uint32(e)+168)
if p!=0{e=p
goto j
}
b=d
goto a
h: *_i32(a,uint32(l0)+296)=1
goto i
b:return 0
d: *_u16(a,uint32(c)+8)=uint16(h)
*_u16(a,uint32(c)+6)=uint16(j)
*_i32(a,uint32(c)+12)=l0
*_i32(a,uint32(c))=1
E=int32(*_u8(a,uint32(l0)+84))
*_u8(a,uint32(c)+4)=uint8(E)
q=c+20
*_i32(a,uint32(c)+16)=q+h<<2
if i==0{b=c
goto a
}
base.MemoryFill(m,q,int32(0),i)
return c
e: *_i32(a,uint32(l0)+296)=1
goto f
}
func Fn23893(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,u,v,w,x,d,y,z,A,b,i,B,C,p,e,D int32
var E,F,G,g,j,H,I,q,J,K,r,L,N,O int32
var P,Q,R,f,s,S,t int64
var k,T,U,c,l,h,n float64
_,_=G,N
o= *_i32(a,uint32(l0)+8)
u=int32(*_i16(a,uint32(o)+16))
if 0<=u{goto i
}
x= *_i32(a,uint32(o)+8)
d=x
j:if d==0{goto d
}
y= *_i32(a,uint32(l2)+4)
z=Fn23035(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
switch z-1{case 0:goto k
case 1:goto l
default:}
b:r=1
*_i32(a,uint32(l0)+20)=r
L= *_i32(a,uint32(l0))
N=Fn22917(m,L,8668670,-1,r,-1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d:return
i:v=Fn23012(m,l0,16)
a=m.M
w=m.ExcPending
if w==0{d=v
goto j
}
a:return
e:S= *_i64(a,uint32(d))
t=S+1
*_i64(a,uint32(d))=t
if s!=t{goto d
}
I= *_i32(a,uint32(l2))
q=Fn22988(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d)+8)=q
if q!=0{goto d
}
Fn22993(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
c:if f<=0{goto b
}
s=f
goto e
l:g= *_i32(a,uint32(l2)+4)
j=int32(*_u16(a,uint32(g)+16))
if j&8!=0{goto m
}
if j&36!=0{goto n
}
if j&18==0{goto o
}
U=Fn22865(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=U
f:if base.F64_lt(c,float64(-9.223372036854775e+18))!=0{h=c
n=float64(-9.223372036854776e+18)
goto g
}
if base.F64_gt(c,float64(9.223372036854775e+18))==0{l=c
goto h
}
h=c
n=float64(9.223372036854776e+18)
g:if base.F64_ne(h,n)!=0{goto b
}
f=base.I64_trunc_sat_f64_s(h)
goto c
k:b= *_i32(a,uint32(l2)+4)
i=int32(*_u16(a,uint32(b)+16))
if i&36!=0{goto p
}
if i&8!=0{goto q
}
if i&18==0{goto b
}
B= *_i32(a,uint32(b)+8)
if B==0{goto b
}
C=m.G0
p=16
e=C-p
m.G0=e
*_i64(a,uint32(e)+8)=0
D= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(b)+12)
F=int32(*_u8(a,uint32(b)+18))
G=Fn23037(m,D,e+8,E,F)
a=m.M
Q= *_i64(a,uint32(e)+8)
m.G0=e+p
f=Q
goto c
p:P= *_i64(a,uint32(b))
f=P
goto c
q:k= *_f64(a,uint32(b))
if base.F64_lt(k,float64(-9.223372036854775e+18))!=0{goto b
}
if base.F64_gt(k,float64(9.223372036854775e+18))!=0{s=9223372036854775807
goto e
}
f=base.I64_trunc_sat_f64_s(k)
goto c
h:h=l
n=base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(l))
goto g
m:T= *_f64(a,uint32(g))
c=T
goto f
n:R= *_i64(a,uint32(g))
c=base.F64_convert_i64_s(R)
goto f
o:l=float64(0)
goto h
}
func Fn24261(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,v,l,e,f,g,h,i,w,x,y,b,c,d,p,q int32
var z,r,j,A,n,B,s,C,t,D,E,F,u,G,H,k int32
var I,J,K,L,N,O int32
o= *_i32(a,uint32(l1))
if o<=0{goto c
}
v= *_i32(a,uint32(l1)+4)
l= -1
e=0
f=v
g=l
h=l
i=l
e:w=int32(*_u8(a,uint32(f+4)))
if w!=2{b=g
c=h
d=i
goto b
}
x=int32(*_u8(a,uint32(f+5)))
if x==0{goto f
}
y= *_i32(a,uint32(f))
switch y{case 0:goto g
default:b=g
c=h
d=i
case 10:goto h
case 11:goto i
}
b:p=e+1
if o!=p{e=p
f=f+12
g=b
h=c
i=d
goto e
}
q=0
if q<=d{goto j
}
n=q
k:if 0<=c{goto l
}
t=n
m:if b<0{goto c
}
D= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(D+b<<3))=t+1
E= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=E|4
c: *_i64(a,uint32(l1)+40)=4607182418800017408
F= *_i32(a,uint32(l1)+8)
switch F-1{case 0:goto n
case 1:goto o
default:}
a:O= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+56)=O|2
return 0
f:return 19
i:b=e
c=h
d=i
goto b
h:b=g
c=h
d=e
goto b
g:b=g
c=e
d=i
goto b
j:z= *_i32(a,uint32(l1)+16)
r=z+d<<3
j=1
*_u8(a,uint32(r)+4)=uint8(j)
*_i32(a,uint32(r))=j
A= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=A|j
n=j
goto k
l:B= *_i32(a,uint32(l1)+16)
s=n+1
*_i32(a,uint32(B+c<<3))=s
C= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=C|2
t=s
goto m
d: *_i32(a,uint32(l1)+32)=1
N= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=N|8
goto a
o:k= *_i32(a,uint32(l1)+12)
I= *_i32(a,uint32(k))
if I!=0{goto a
}
J=int32(*_u8(a,uint32(k)+4))
if J!=0{goto a
}
K= *_i32(a,uint32(k)+8)
if K!=1{goto a
}
L=int32(*_u8(a,uint32(k)+12))
if L!=0{goto a
}
goto d
n:u= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(u))
if G!=0{goto a
}
H=int32(*_u8(a,uint32(u)+4))
if H==0{goto d
}
goto a
goto a
}
func Fn24418(m*base.Module,l0 int32,l1 int32){a:=m.M
var ar,b,as,at,I,au,av,aw,ax,ay,J,az,g,aA,aB,aC int32
var aD,K,c,L,N,O,h,i,P,j,k,l,Q,R,n,S int32
var aE,T,d,U,V,W,o,p,X,q,r,s,Y,Z,t,aa int32
var u,aF,aG,ab,e,ac,ad,ae,v,w,af,x,y,z,ag,ah int32
var A,ai,aH,aj,f,ak,al,am,B,C,an,D,E,F,ao,ap int32
var G,aq,aI,aJ,H,aK,aL,aM int32
ar=m.G0
b=ar-32
m.G0=b
if l0==0{goto d
}
if l1==0{goto d
}
as=int32(*_u8(a,uint32(l0)+68))
if as&2==0{goto d
}
at=int32(*_u8(a,uint32(l1)+1075))
if at&64==0{goto c
}
I= *_i32(a,uint32(l1)+2064)
if I!=0{goto k
}
aw= *(*int32)(unsafe.Add(a,_consts[183]))
if aw<=0{goto c
}
l:ax= *_i32(a,uint32(l0)+64)
ay= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+4)=ay
if ax!=0{goto m
}
J=9844351
n: *_i32(a,uint32(b))=J
Fn24494(m,l1,8563117,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c:g= *_i32(a,uint32(l0)+64)
if g==0{goto e
}
aA=int32(*_u8(a,uint32(g)+4))
if aA&32==0{goto e
}
Fn24446(m,g,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:aC=int32(*_u8(a,uint32(l0)+68))
aD=aC|1
*_u8(a,uint32(l0)+68)=uint8(aD)
K=b+20
*_i64(a,uint32(K)+4)=0
*_i32(a,uint32(K))=l0
c=b+20
L= *_i32(a,uint32(c))
N= *_i32(a,uint32(L))
if N==0{goto f
}
O= *_i32(a,uint32(c)+8)
if O!=0{goto o
}
p:i= *_i32(a,uint32(c)+4)
P= *_i32(a,uint32(L)+16)
if uint32(P)<=uint32(i){goto f
}
j=N+i<<2
k=i
q:l= *_i32(a,uint32(j))
if l!=0{goto r
}
Q=k+1
if P!=Q{j=j+4
k=Q
goto q
}
f:R=0
s:n=R
t:if n==0{goto b
}
S=n
u:aE= *_i32(a,uint32(S)+4)
T= *_i32(a,uint32(aE))
if T==0{goto v
}
aa= *_i32(a,uint32(T)+4)
if aa==0{goto b
}
u=aa
w:Fn24419(m,l0,u)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn24420(m,l0,l1,u,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
ab=b+20
*_i64(a,uint32(ab)+4)=0
*_i32(a,uint32(ab))=l0
e=b+20
ac= *_i32(a,uint32(e))
ad= *_i32(a,uint32(ac))
if ad==0{goto g
}
ae= *_i32(a,uint32(e)+8)
if ae!=0{goto x
}
y:w= *_i32(a,uint32(e)+4)
af= *_i32(a,uint32(ac)+16)
if uint32(af)<=uint32(w){goto g
}
x=ad+w<<2
y=w
z:z= *_i32(a,uint32(x))
if z!=0{goto A
}
ag=y+1
if af!=ag{x=x+4
y=ag
goto z
}
g:ah=0
B:A=ah
C:if A==0{goto b
}
ai=A
D:aH= *_i32(a,uint32(ai)+4)
aj= *_i32(a,uint32(aH))
if aj==0{goto E
}
aq= *_i32(a,uint32(aj)+4)
if aq!=0{u=aq
goto w
}
b:aI=int32(*_u8(a,uint32(l0)+68))
aJ=aI&254
*_u8(a,uint32(l0)+68)=uint8(aJ)
H= *_i32(a,uint32(l0)+64)
if H==0{goto h
}
aK=int32(*_u8(a,uint32(H)+4))
if aK&32==0{goto h
}
Fn24448(m,H,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h:Fn24536(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d:m.G0=b+32
return
k:au= *_i32(a,uint32(I)+4)
if au<=0{goto c
}
av= *(*int32)(unsafe.Add(a,_consts[183]))
if 0<av{goto l
}
goto c
m:J=9607398
goto n
a:return
o:h= *_i32(a,uint32(O))
*_i32(a,uint32(c)+8)=h
if h!=0{R=h
goto s
}
goto p
r: *_i32(a,uint32(c)+8)=l
*_i32(a,uint32(c)+4)=k+1
n=l
goto t
v:d=b+20
U= *_i32(a,uint32(d))
V= *_i32(a,uint32(U))
if V==0{goto i
}
W= *_i32(a,uint32(d)+8)
if W!=0{goto F
}
G:p= *_i32(a,uint32(d)+4)
X= *_i32(a,uint32(U)+16)
if uint32(X)<=uint32(p){goto i
}
q=V+p<<2
r=p
H:s= *_i32(a,uint32(q))
if s!=0{goto I
}
Y=r+1
if X!=Y{q=q+4
r=Y
goto H
}
i:Z=0
J:t=Z
K:if t!=0{S=t
goto u
}
goto b
F:o= *_i32(a,uint32(W))
*_i32(a,uint32(d)+8)=o
if o!=0{Z=o
goto J
}
goto G
I: *_i32(a,uint32(d)+8)=s
*_i32(a,uint32(d)+4)=r+1
t=s
goto K
x:v= *_i32(a,uint32(ae))
*_i32(a,uint32(e)+8)=v
if v!=0{ah=v
goto B
}
goto y
A: *_i32(a,uint32(e)+8)=z
*_i32(a,uint32(e)+4)=y+1
A=z
goto C
E:f=b+20
ak= *_i32(a,uint32(f))
al= *_i32(a,uint32(ak))
if al==0{goto j
}
am= *_i32(a,uint32(f)+8)
if am!=0{goto L
}
M:C= *_i32(a,uint32(f)+4)
an= *_i32(a,uint32(ak)+16)
if uint32(an)<=uint32(C){goto j
}
D=al+C<<2
E=C
N:F= *_i32(a,uint32(D))
if F!=0{goto O
}
ao=E+1
if an!=ao{D=D+4
E=ao
goto N
}
j:ap=0
P:G=ap
Q:if G!=0{ai=G
goto D
}
goto b
L:B= *_i32(a,uint32(am))
*_i32(a,uint32(f)+8)=B
if B!=0{ap=B
goto P
}
goto M
O: *_i32(a,uint32(f)+8)=F
*_i32(a,uint32(f)+4)=E+1
G=F
goto Q
}
func Fn25024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,s,t,D,E,e,F,G,o,H,u,I,J,b,K int32
var L,p,N,v,f,w,O,g,h,P,x,y,q,r,Q,d int32
var z,A,R,i,j,S,k,l,B,C,T,U int32
n=0
c=l0+200
s= *_i32(a,uint32(l0)+200)
if s==n{goto g
}
e=s
h:F= *_i32(a,uint32(l1))
G=int32(*_u8(a,uint32(F)+8))
if G&1==0{d=e
goto c
}
if e!=0{goto i
}
j:I= *(*int32)(unsafe.Add(a,_consts[184]))
J= *(*int32)(unsafe.Add(a,_consts[185]))
b=m.T0[J].(func(*base.Module,int32,int32)int32)(m,1,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b==0{goto k
}
*_i32(a,uint32(b)+12)=3
*_i32(a,uint32(b))=24604968
*_i32(a,uint32(b)+8)=b
L= *(*int32)(unsafe.Add(a,_consts[186]))
p=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p!=0{C=p
goto d
}
if p!=0{goto l
}
v=b
m:f= *_i32(a,uint32(c))
if f==0{goto n
}
w= *_i32(a,uint32(b)+12)
O= *_i32(a,uint32(f)+12)
if uint32(w)<=uint32(O){goto o
}
g=f
p:h= *_i32(a,uint32(g)+4)
if h!=0{goto q
}
q=g+4
r=n
e: *_i32(a,uint32(b)+4)=r
*_i32(a,uint32(q))=v
Q= *_i32(a,uint32(c))
d=Q
c:z=0
if d==z{goto r
}
A= *_i32(a,uint32(l1)+12)
R= *_i32(a,uint32(d)+12)
if uint32(A)<=uint32(R){k=d
l=c
goto b
}
i=d
s:j= *_i32(a,uint32(i)+4)
if j!=0{goto t
}
k=0
l=i+4
b: *_i32(a,uint32(l1)+4)=k
*_i32(a,uint32(l))=l1
B=z
u:return B
d:T= *(*int32)(unsafe.Add(a,_consts[187]))
m.T0[T].(func(*base.Module,int32))(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return C
g:t=Fn25020(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if t!=0{B=t
goto u
}
E= *_i32(a,uint32(c))
e=E
goto h
a:return 0
i:o=e
v:H= *_i32(a,uint32(o))
if H==24604968{d=e
goto c
}
u= *_i32(a,uint32(o)+4)
if u!=0{o=u
goto v
}
goto j
k:C=27
goto d
l:v=0
goto m
n:q=c
r=n
goto e
o:x=f
y=c
w:q=y
r=x
goto e
x:x=h
y=g+4
goto w
q:P= *_i32(a,uint32(h)+12)
if uint32(P)<uint32(w){g=h
goto p
}
goto x
r:k=0
l=c
goto b
f:k=j
l=i+4
goto b
t:S= *_i32(a,uint32(j)+12)
if uint32(S)<uint32(A){i=j
goto s
}
goto f
goto f
}
func Fn25122(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,e,c,f,s,b,t,u,v,j,k,g,h,w int32
var x,l,y,z,A,n,B,C,D,E,F,G,i,H,I,o int32
var J,K,L,N,O,P,Q,R,S,T,U,V,d int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
e=r-272
m.G0=e
c= *_i32(a,uint32(l0)+16)
f=27
s= *(*int32)(unsafe.Add(a,_consts[185]))
b=m.T0[s].(func(*base.Module,int32,int32)int32)(m,1,336)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{d=f
goto b
}
u=Fn25190(m,c,8746177,b,16444)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{d=f
goto b
}
j=512
k=int32(*_u16(a,uint32(l0)+1056))
if k!=0{goto e
}
g=j
f:if uint32(g)<=512{goto g
}
h=g
h:w= *_i32(a,uint32(b)+256)
if w==0{goto i
}
j:z= *_i32(a,uint32(b)+260)
if z==0{goto k
}
l:if c==0{goto c
}
switch int32(1){case 0:goto m
case 1:goto n
case 2:goto o
default:}
c: *_i32(a,uint32(b)+280)=l0
G= *_i32(a,uint32(c)+216)
*_i32(a,uint32(b)+284)=G
*_i32(a,uint32(b)+264)=0
*_i32(a,uint32(b)+272)= -100
*_i32(a,uint32(b)+324)=512
*_i32(a,uint32(b)+328)=g
i=Fn24335(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto p
}
I= *_i32(a,uint32(i))
*_u16(a,uint32(b))=uint16(I)
o=Fn25128(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if o!=0{d=o
goto b
}
K=int32(*_u8(a,uint32(c)+441))
if K&16==0{goto q
}
r:R=1
*_u8(a,uint32(l1))=uint8(R)
d=0
b:m.G0=e+272
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:g=k
goto f
g:h=j
goto h
i:x= *(*int32)(unsafe.Add(a,_consts[185]))
l=m.T0[x].(func(*base.Module,int32,int32)int32)(m,1,h+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+256)=l
if l==0{d=f
goto b
}
goto j
k:A= *(*int32)(unsafe.Add(a,_consts[185]))
n=m.T0[A].(func(*base.Module,int32,int32)int32)(m,1,h+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+260)=n
if n==0{d=f
goto b
}
goto l
o:E=Fn24323(m,c)
a=m.M
if E!=0{goto c
}
F= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=F|4
goto c
n:D= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=D|4
goto c
m:C= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=C& -5
goto c
p:d=2
goto b
s:S= *(*int32)(unsafe.Add(a,_consts[22]))
T=Fn25408(m,S,e+16,256)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e))=T
Fn24486(m,l0,8620705,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=7
goto b
q:L= *_i32(a,uint32(b)+284)
N= *_i32(a,uint32(i)+12)
O=Fn14020(m,L,b,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto s
}
Q= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=Q|4096
goto r
}
func Fn25721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,t,c,u,g,f,b,v,d,w,x,k,l,y,n,z int32
var A,o,B,p,C,D,q,E,F,e,h,i,r,G,H,I int32
var J,K,L,N,s,O,P,Q,R int32
j=0
t= *_i32(a,uint32(l0)+4)
c=m.T0[t].(func(*base.Module,int32,int32)int32)(m,int32(uint32(l4)>>2)*3+1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1))=c
if c!=0{goto e
}
O=int32(*_u8(a,uint32(l0)+376))
if O&1!=0{goto f
}
c: *_i32(a,uint32(l0)+368)=8857967
*_i64(a,uint32(l0)+372)=4294967290
return-6
a:return 0
e:if l4==0{s=j
goto d
}
g=l3
f=0
b=j
g:v=int32(*_u8(a,uint32(g)))
d=int32(*_i16(a,uint32(v<<1)+uint32(_consts[188])))
if 0<=d{goto h
}
h=f
i=b
i:r=g+1
if uint32(r)<uint32(l3+l4){g=r
f=h
b=i
goto g
}
if h&-2147483645!=1{s=i
goto d
}
G= *_i32(a,uint32(l1))
H= *_i32(a,uint32(l0)+12)
m.T0[H].(func(*base.Module,int32,int32))(m,G,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1))=0
J=int32(*_u8(a,uint32(l0)+376))
if J&1!=0{goto j
}
k: *_i32(a,uint32(l0)+368)=9393119
*_i64(a,uint32(l0)+372)=4294967262
return-34
d: *_i32(a,uint32(l2))=s
return 0
h:w=base.I32_rem_s(f,int32(4))
switch w{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
default:e=b
}
b:h=f+1
i=e
goto i
o:q=b+c
E=int32(*_u8(a,uint32(q)))
F=E|d
*_u8(a,uint32(q))=uint8(F)
e=b+1
goto b
n:o=b+1
B=d<<6
*_u8(a,uint32(c+o))=uint8(B)
p=b+c
C=int32(*_u8(a,uint32(p)))
D=C|int32(uint32(d)>>2)
*_u8(a,uint32(p))=uint8(D)
e=o
goto b
m:k=b+1
l=4
y=d<<(uint(l)%32)
*_u8(a,uint32(c+k))=uint8(y)
n=b+c
z=int32(*_u8(a,uint32(n)))
A=z|int32(uint32(d)>>(uint(l)%32))
*_u8(a,uint32(n))=uint8(A)
e=k
goto b
l:x=d<<2
*_u8(a,uint32(b+c))=uint8(x)
e=b
goto b
j:K= *_i32(a,uint32(l0)+368)
L= *_i32(a,uint32(l0)+12)
m.T0[L].(func(*base.Module,int32,int32))(m,K,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
f:P= *_i32(a,uint32(l0)+368)
Q= *_i32(a,uint32(l0)+12)
m.T0[Q].(func(*base.Module,int32,int32))(m,P,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
goto c
}
func Fn26148(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,d,t,u,e,N,v,o,w,f,g,h,O,x,y,p int32
var P,z,q,b,A,r,s,B,C,i,j,c,k,Q,R,l int32
var D,E,F,G,H,I,J,K,L int32
n= -1
*_i32(a,uint32(l3)+16)=n
d= *_i32(a,uint32(l0)+36)
t=int32(int64(n<<(uint(d)%32))^int64(n))
u=(l1+t)>>(uint(d)%32)
e=(l2+t)>>(uint(d)%32)
N= *_i32(a,uint32(l3)+20)
if N!=0{goto b
}
b= *_i32(a,uint32(l3))
A= -1
c:r=A+1
if int32(1)<<(uint(r)%32)<b{A=r
goto c
}
*_i32(a,uint32(l3)+24)=r
s=0
if s<b{goto d
}
B=s
e:C=1
i=s
j=C
c=65536
k=l3- -64
f:if base.B2i32(B==i)==0{goto g
}
G=1
H= *_i32(a,uint32(l3)+56)
if H!=0{goto h
}
I=0
i:J=base.I32_div_s(e*u>>(uint(I)%32),j)
if J<=1{goto j
}
K=J
k: *_i32(a,uint32(l3)+12)=K
if b<2{goto a
}
L=c<<(uint(d)%32)
l: *_i32(a,uint32(l3)+16)=L
a:return
b:v=1
o= *_i32(a,uint32(l3)+24)
w=(int32(int64(e)+int64(v<<(uint(o)%32)))-v)>>(uint(o)%32)
f=0
g=l3+60
h=0
m:if base.B2i32(e<=f)==0{goto n
}
*_i32(a,uint32(l3))=h
*_i32(a,uint32(g))=e
O= *_i32(a,uint32(l3)+56)
x=O-o
y=0
if y<x{goto o
}
p=y
p: *_i32(a,uint32(l3)+44)=p
P= *_i32(a,uint32(l0)+36)
z=w<<(uint(P)%32)
if z<l2{goto q
}
q=l2
r: *_i32(a,uint32(l3)+32)=q
*_i32(a,uint32(l3)+12)=u>>(uint(p)%32)
if 1<uint32(h){L=q
goto l
}
goto a
n: *_i32(a,uint32(g))=f
f=f+w
g=g+4
h=h+1
goto m
o:p=x
goto p
q:q=z
goto r
d:B=b
goto e
g:Q= *_i32(a,uint32(k))
R= *_i32(a,uint32(k-4))
l=Q-R
if l<j{goto s
}
D=l
t:if c<l{goto u
}
E=l
v:if i<b-C{goto w
}
F=c
x:i=i+1
j=D
c=F
k=k+4
goto f
s:D=j
goto t
u:E=c
goto v
w:F=E
goto x
h:I=H+G
goto i
j:K=G
goto k
}
func Fn26915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,y,b,z,c,l,A,g,B,n,o,k,C,D,p,E int32
var F,G,H,I,J,q,K,L,N,O,P,Q,R,S,T,U int32
var V,h,i,W,r,s,X,Y,t,Z,d,u,aa,j,ab,v int32
var ac,ad,e int32
var w,x int64
_,_=L,U
f=0
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=f
if l2!=0{goto g
}
n=f
h:o=0
*_i32(a,uint32(b)+16)=o
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l0+l1
*_i32(a,uint32(b))=l0+n
if l3==o{i=8
goto d
}
k=7
C= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(b))
p=C-D
if p<=0{h=k
goto c
}
*_i32(a,uint32(l3))=1
E=Fn26909(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{h=k
goto c
}
G=Fn26910(m,b,4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_u8(a,uint32(l3)+4)=uint8(G)
I=Fn26909(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l3)+12)=I
q=Fn26909(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l3)+8)=q
if l2|q==0{i=5
goto d
}
L=Fn26909(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l3)+12)
if O!=0{goto i
}
*_i64(a,uint32(l3)+16)=0
j:h=0
c:i=h
d:if i!=0{e=i
goto b
}
W= *_i32(a,uint32(l3)+8)
if W==0{goto k
}
X= *_i32(a,uint32(b)+28)
Y= *_i32(a,uint32(l3))
t=X+Y
Z=m.G0
d=Z-16
m.G0=d
*_i64(a,uint32(d)+8)=0
u=7
aa=Fn26907(m,t+l0,l1-t,d+8,b+24)
a=m.M
if aa!=0{j=u
goto e
}
x= *_i64(a,uint32(d)+8)
if 4294967295<uint64(x){j=u
goto e
}
*_u32(a,uint32(l4))=uint32(x)
j=0
e:m.G0=d+16
if j!=0{e=j
goto b
}
ab= *_i32(a,uint32(b)+24)
v=ab
l:ac= *_i32(a,uint32(l3))
ad= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l5))=v+(ac+ad)
e=0
b:m.G0=b+32
return e
g:z=m.G0
c=z-16
m.G0=c
*_i64(a,uint32(c)+8)=0
l=7
A=Fn26907(m,l0,l1,c+8,b+28)
a=m.M
if A!=0{g=l
goto f
}
w= *_i64(a,uint32(c)+8)
if 4294967295<uint64(w){g=l
goto f
}
*_u32(a,uint32(b+20))=uint32(w)
g=0
f:m.G0=c+16
if g!=0{e=g
goto b
}
B= *_i32(a,uint32(b)+28)
n=B
goto h
a:return 0
i:if p==1{h=k
goto c
}
P= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=P+1
Q=Fn26910(m,b,3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l3)+16)=Q
S=Fn26910(m,b,2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l3)+20)=S
U=Fn26910(m,b,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto j
k:r= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(l3))
if uint32(r)<uint32(s){e=7
goto b
}
*_i32(a,uint32(l4))=r-s
v=0
goto l
}
func Fn29150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,N,c,s,t,u,v,w,x,y,z,j,O,P,A,b int32
var k,l,n,B,C,Q,d,R,D,g,E,S,T,U,F,V int32
var W,o,X,h,i,G,Y,Z,aa,ab,ac,e,p,ad,ae,af int32
var ag,ah,H,I,q,J,K,ai,r,aj,ak,al,am,L int32
var an int64
f=0
N=m.G0
c=N-16
m.G0=c
s=l0+12
t=l0+224
u= -1
v=f
w=f
x=f
y=f
z=f
f:if u!=1{goto g
}
b=v
k=x
l=y
n=z
B=w
h:if B!=0{goto i
}
*_i32(a,uint32(l0)+220)=1
Q=int32(*_i8(a,uint32(b+l)+uint32(_consts[189])))
d=Q
a: *_i32(a,uint32(c)+12)= -1
R=int32(*_u8(a,uint32(b)+uint32(_consts[190])))
if R==0{goto j
}
k: *_i32(a,uint32(l0)+220)=0
L=1
l:m.G0=c+16
return L
g:j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+uint32(_consts[191]))=s
O= *_i32(a,uint32(l0)+400)
P= *_i32(a,uint32(l0))
A=c+8
if A!=0{*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=A
b=P
k=j
l=O
n=j+157368
B=0
goto h
}
base.Wasm_trap_unreachable()
for{}
i:C=0
*_i32(a,uint32(l0)+220)=C
L=C
goto l
m:ak= *_i32(a,uint32(b)+uint32(_consts[192]))
if ak==0{d=e
goto a
}
al=int32(*_u8(a,uint32(b+p*36)+uint32(_consts[193])))
if 1<uint32(al){d=e
goto a
}
am=1
*_u8(a,uint32(e+(b+589640)))=uint8(am)
d=e
goto a
j:D=0
g=b+d
E=int32(*_i8(a,uint32(g)+uint32(_consts[194])))
S= *_i32(a,uint32(b+d<<2)+uint32(_consts[195]))
if S<=E{o=D
goto b
}
T=int32(*_u8(a,uint32(g)+uint32(_consts[196])))
if T!=0{o=D
goto b
}
U=int32(*_i8(a,uint32(b+d*56+E<<3)+uint32(_consts[197])))
*_i32(a,uint32(c+12))=U
F=1
V=int32(*_u8(a,uint32(g)+uint32(_consts[194])))
W=V+F
*_u8(a,uint32(g)+uint32(_consts[194]))=uint8(W)
o=F
b:if o!=0{e=d
goto c
}
X= *_i32(a,uint32(b)+uint32(_consts[192]))
if X!=0{e=d
goto c
}
h=base.B2i32(d==0)
i=b+h
G=int32(*_i8(a,uint32(i)+uint32(_consts[194])))
Y= *_i32(a,uint32(b+h<<2)+uint32(_consts[195]))
if Y<=G{goto d
}
Z=int32(*_u8(a,uint32(i)+uint32(_consts[196])))
if Z!=0{goto d
}
aa=int32(*_i8(a,uint32(b+h*56+G<<3)+uint32(_consts[197])))
*_i32(a,uint32(c+12))=aa
ab=int32(*_u8(a,uint32(i)+uint32(_consts[194])))
ac=ab+1
*_u8(a,uint32(i)+uint32(_consts[194]))=uint8(ac)
d:e=h
c:p= *_i32(a,uint32(c)+12)
if p== -1{goto k
}
ad= *_i32(a,uint32(k)+uint32(_consts[198]))
ae= *_i32(a,uint32(b)+uint32(_consts[199]))
af= *_i32(a,uint32(b)+uint32(_consts[200]))
Fn29206(m,b,s,b+383164,p,n,ad,ae,af)
a=m.M
ag=m.ExcPending
if ag==0{goto m
}
ah=int32(m.ExcTag)
an=int64(m.ExcVals[0])
m.ExcPending=0
if ah==0{goto n
}
m.ExcPending=1
o:return 0
n:H=int32(an)
m.G0=c
I= *_i32(a,uint32(H+4))
q= *_i32(a,uint32(H))
J=c+8
K= *_i32(a,uint32(q)+4)
if K==0{goto e
}
if J==0{goto e
}
ai= *_i32(a,uint32(q))
if ai==J{goto p
}
r=0
q:if r==0{goto r
}
u=r
v=b
w=I
x=k
y=l
z=n
goto f
e:base.Wasm_trap_unreachable()
for{}
p:r=K
goto q
r:Fn14365(m,q,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto o
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var z,b,A,B,C,e,j,k,l,D,E,n,o,F,p,q int32
var G,H,I,J,c,f,r,i,s,t,K,u,L,g,d,h int32
var N,O,v,w,x,P,y int32
z=m.G0
b=z-32
m.G0=b
A=int32(*_u8(a,uint32(l1)+4053))
if A!=1{goto a
}
*_i32(a,uint32(b)+20)=l5
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+28)=0
B= *_i32(a,uint32(l1)+4092)
*_i32(a,uint32(b)+24)=B
C=int32(*_u8(a,uint32(l1)+uint32(_consts[201])))
e= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+4)=l0
j=C+e
k= *_i32(a,uint32(l0)+480)
if j<k{goto c
}
l=k
d:D= *_i32(a,uint32(l0)+uint32(_consts[202]))
E=int32(*_u8(a,uint32(D)+77))
if E!=0{goto e
}
n=3
f:o= *_i32(a,uint32(l1)+4048)
F= *_i32(a,uint32(l1)+8)
p=2
q=o-e*F<<(uint(p)%32)-4
G= *_i32(a,uint32(o))
H=int32(*_u8(a,uint32(G)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[203])))
J= *_i32(a,uint32(I<<(uint(p)%32))+uint32(_consts[204]))
c=e
f=0
g:if l<=c{goto a
}
if J<=f{goto a
}
r= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(q+r*c<<2))
s=int32(*_u8(a,uint32(i)))
t=int32(1)<<(uint(s)%32)
if t&3083263==0{g=c
d=i
h=16
goto b
}
if t&131077==0{goto h
}
u=2
L= *_i32(a,uint32(q+r*(c|1)<<(uint(u)%32)))
g=c& -2
d=L
h=u
b:N=int32(*_u8(a,uint32(d)+155))
if N&128==0{goto i
}
j:v=int32(*_u8(a,uint32(l1)+uint32(_consts[201])))
w=h&255
if uint32(v)<uint32(w){goto k
}
x=w
l:Fn29658(m,l1,g-e,0,x,1,d,b+4,n)
a=m.M
P=m.ExcPending
if P!=0{goto m
}
y=f+1
n:c=g+h&255
f=y
goto g
a:m.G0=b+32
return
c:l=j
goto d
e:n=1
goto f
h:K=int32(*_u8(a,uint32(s)+uint32(_consts[205])))
g=c
d=i
h=K
goto b
i:O=int32(*_i8(a,uint32(d)+16))
if O<=0{y=f
goto n
}
goto j
k:x=v
goto l
m:return
}
func Fn29905(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b int64
c=int32(*_u8(a,uint32(l0-17)))
d=int32(*_u8(a,uint32(l0-18)))
e=int32(*_u8(a,uint32(l0-19)))
f=int32(*_u8(a,uint32(l0-20)))
g=int32(*_u8(a,uint32(l0-21)))
h=int32(*_u8(a,uint32(l0-22)))
i=int32(*_u8(a,uint32(l0-23)))
j=int32(*_u8(a,uint32(l0-24)))
k=int32(*_u8(a,uint32(l0-25)))
l=int32(*_u8(a,uint32(l0-26)))
n=int32(*_u8(a,uint32(l0-27)))
o=int32(*_u8(a,uint32(l0-28)))
p=int32(*_u8(a,uint32(l0-29)))
q=int32(*_u8(a,uint32(l0-30)))
r=int32(*_u8(a,uint32(l0-32)))
s=int32(*_u8(a,uint32(l0-31)))
b=base.I64_extend_i32_u(int32(uint32((c+(d+(e+(f+(g+(h+(i+(j+(k+(l+(n+(o+(p+(q+(r+s))))))))))))))+8)&65520)>>4))*72340172838076673
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+104)=b
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+136)=b
*_i64(a,uint32(l0)+160)=b
*_i64(a,uint32(l0)+168)=b
*_i64(a,uint32(l0)+192)=b
*_i64(a,uint32(l0)+200)=b
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+232)=b
*_i64(a,uint32(l0)+264)=b
*_i64(a,uint32(l0)+256)=b
*_i64(a,uint32(l0)+296)=b
*_i64(a,uint32(l0)+288)=b
*_i64(a,uint32(l0)+328)=b
*_i64(a,uint32(l0)+320)=b
*_i64(a,uint32(l0)+360)=b
*_i64(a,uint32(l0)+352)=b
*_i64(a,uint32(l0)+392)=b
*_i64(a,uint32(l0)+384)=b
*_i64(a,uint32(l0)+424)=b
*_i64(a,uint32(l0)+416)=b
*_i64(a,uint32(l0)+456)=b
*_i64(a,uint32(l0)+448)=b
*_i64(a,uint32(l0)+488)=b
*_i64(a,uint32(l0)+480)=b
return
}
func Fn30305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,S,d,r,s,e,t,u,l,n,o,p,c,v,w int32
var x,y,z,A,f,b,B,C,g,D,E,h,F,G,H,I int32
var i,J,K,L,N,O,P,T,Q,q,U,R,V,W,X int32
j=int32(*_u8(a,uint32(l2)))
k=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=j-k
S= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{}else{r=d&3
if r!=0{s=l4
e=0
t=j
u=k
for{l=s+4
n=1
o=int32(*_u8(a,uint32(l3+e+n)))
p=int32(*_u8(a,uint32(l2+e+n)))
*_i32(a,uint32(l))=u-(t+o)+p
c=e+n
if r!=c{s=l
e=c
t=p
u=o
continue
}
break
break
}
v=l2+c
w=l3+c
x=l
y=p
z=o
A=d-c
}else{v=l2
w=l3
x=l4
y=j
z=k
A=d
}
if uint32(l5-2)<3{}else{f=0
b=x+16
B=y
C=z
for{g=w+f
D=1
E=int32(*_u8(a,uint32(g+D)))
h=v+f
F=int32(*_u8(a,uint32(h+D)))
*_i32(a,uint32(b-12))=C-(B+E)+F
G=2
H=int32(*_u8(a,uint32(g+G)))
I=int32(*_u8(a,uint32(h+G)))
*_i32(a,uint32(b-8))=E-(F+H)+I
i=4
J=3
K=int32(*_u8(a,uint32(g+J)))
L=int32(*_u8(a,uint32(h+J)))
*_i32(a,uint32(b-i))=H-(I+K)+L
N=int32(*_u8(a,uint32(h+i)))
O=int32(*_u8(a,uint32(g+i)))
*_i32(a,uint32(b))=N+(K-(L+O))
P=f+i
if A!=P{f=P
b=b+16
B=N
C=O
continue
}
break
break
}
}
}
T= *_i32(a,uint32(l0)+200)
if T==0{}else{Q=S+l1<<2
q=Q+52
U= *_i32(a,uint32(q))
R=U-1
*_i32(a,uint32(q))=R
if R!=0{}else{V= *_i32(a,uint32(l0)+200)
W= *_i32(a,uint32(l0)+264)
X=base.I32_div_u_s(V,W)
*_i32(a,uint32(q))=X
*_i32(a,uint32(Q+12))=19163
}
}
return
}
func Fn30319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,O,P,c,r,s,d,t,u,n,Q,o,p,v,w,e int32
var x,y,z,A,B,f,b,C,D,g,E,F,h,R,i,j int32
var k,G,S,H,I,T,J,U,K,V,L,q,W,N,X,Y int32
var Z int32
l=int32(*_i16(a,uint32(l2)))
O=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=l-O
P= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{r=c&3
if r!=0{s=l4
d=0
t=l
u=c
for{n=2
Q=int32(*_i16(a,uint32(l3+d+n)))
o=s+4
p=int32(*_i16(a,uint32(l2+d+n)))
v=1
*_i32(a,uint32(o))=p-(t+Q)>>(uint(v)%32)
w=u-v
e=d+n
if r<<1!=e{s=o
d=e
t=p
u=w
continue
}
break
break
}
x=l2+e
y=l3+e
z=o
A=p
B=w
}else{x=l2
y=l3
z=l4
A=l
B=c
}
if uint32(l5-2)<3{}else{f=0
b=z+16
C=A
D=B
for{g=x+f
E=2
F=int32(*_i16(a,uint32(g+E)))
h=y+f
R=int32(*_i16(a,uint32(h+E)))
i=1
*_i32(a,uint32(b-12))=F-(C+R)>>(uint(i)%32)
j=8
k=4
G=int32(*_i16(a,uint32(g+k)))
S=int32(*_i16(a,uint32(h+k)))
*_i32(a,uint32(b-j))=G-(F+S)>>(uint(i)%32)
H=6
I=int32(*_i16(a,uint32(g+H)))
T=int32(*_i16(a,uint32(h+H)))
*_i32(a,uint32(b-k))=I-(G+T)>>(uint(i)%32)
J=int32(*_i16(a,uint32(g+j)))
U=int32(*_i16(a,uint32(h+j)))
*_i32(a,uint32(b))=J-(I+U)>>(uint(i)%32)
K=D-k
if K!=0{f=f+j
b=b+16
C=J
D=K
continue
}
break
break
}
}
}
V= *_i32(a,uint32(l0)+200)
if V==0{}else{L=P+l1<<2
q=L+52
W= *_i32(a,uint32(q))
N=W-1
*_i32(a,uint32(q))=N
if N!=0{}else{X= *_i32(a,uint32(l0)+200)
Y= *_i32(a,uint32(l0)+264)
Z=base.I32_div_u_s(X,Y)
*_i32(a,uint32(q))=Z
*_i32(a,uint32(L+12))=19174
}
}
return
}
func Fn30329(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,O,P,c,r,s,d,t,u,n,Q,o,p,v,w,e int32
var x,y,z,A,B,f,b,C,D,g,E,F,h,R,i,j int32
var k,G,S,H,I,T,J,U,K,V,L,q,W,N,X,Y int32
var Z int32
l=int32(*_u16(a,uint32(l2)))
O=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=l-O
P= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{r=c&3
if r!=0{s=l4
d=0
t=l
u=c
for{n=2
Q=int32(*_u16(a,uint32(l3+d+n)))
o=s+4
p=int32(*_u16(a,uint32(l2+d+n)))
v=1
*_i32(a,uint32(o))=p-int32(uint32(t+Q)>>(uint(v)%32))
w=u-v
e=d+n
if r<<1!=e{s=o
d=e
t=p
u=w
continue
}
break
break
}
x=l2+e
y=l3+e
z=o
A=p
B=w
}else{x=l2
y=l3
z=l4
A=l
B=c
}
if uint32(l5-2)<3{}else{f=0
b=z+16
C=A
D=B
for{g=x+f
E=2
F=int32(*_u16(a,uint32(g+E)))
h=y+f
R=int32(*_u16(a,uint32(h+E)))
i=1
*_i32(a,uint32(b-12))=F-int32(uint32(C+R)>>(uint(i)%32))
j=8
k=4
G=int32(*_u16(a,uint32(g+k)))
S=int32(*_u16(a,uint32(h+k)))
*_i32(a,uint32(b-j))=G-int32(uint32(F+S)>>(uint(i)%32))
H=6
I=int32(*_u16(a,uint32(g+H)))
T=int32(*_u16(a,uint32(h+H)))
*_i32(a,uint32(b-k))=I-int32(uint32(G+T)>>(uint(i)%32))
J=int32(*_u16(a,uint32(g+j)))
U=int32(*_u16(a,uint32(h+j)))
*_i32(a,uint32(b))=J-int32(uint32(I+U)>>(uint(i)%32))
K=D-k
if K!=0{f=f+j
b=b+16
C=J
D=K
continue
}
break
break
}
}
}
V= *_i32(a,uint32(l0)+200)
if V==0{}else{L=P+l1<<2
q=L+52
W= *_i32(a,uint32(q))
N=W-1
*_i32(a,uint32(q))=N
if N!=0{}else{X= *_i32(a,uint32(l0)+200)
Y= *_i32(a,uint32(l0)+264)
Z=base.I32_div_u_s(X,Y)
*_i32(a,uint32(q))=Z
*_i32(a,uint32(L+12))=19185
}
}
return
}
func Fn30452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,P,Q,R,S,j,k,l,c,n,o,d,p,T,q,A int32
var U,r,s,e,B,f,t,g,C,h,V,u,i,D,v,E int32
var W,w,F,G,H,I,J,K,L,x,N,X,y,O,Y,z int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
P= *_i32(a,uint32(l0)+140)
Q= *_i32(a,uint32(P&3<<2)+uint32(_consts[206]))
R= *_i32(a,uint32(l1))
S= *_i32(a,uint32(l0)+112)
j=l2
k=l3
l=l4
c=Q
n=S
for{o= *_i32(a,uint32(R+j<<2))
d= *_i32(a,uint32(k))
if d&3!=0{p=1
T=int32(*_i16(a,uint32(o)))
q=int32(*_i16(a,uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32))))
A=3
U=q<<(uint(A)%32)&2016|int32(uint32(q)>>(uint(A)%32))|q<<8&63488
*_u16(a,uint32(d))=uint16(U)
r=o+2
s=d+4
e=n-p
}else{r=o
s=d
e=n
}
B=int32(uint32(e)>>1)
if B!=0{f=r
t=s
g=c
C=B
for{h=1
V=int32(*_i16(a,uint32(f)))
u=int32(*_i16(a,uint32(b+g&255<<(uint(h)%32)+V<<(uint(h)%32))))
i=3
D=2016
v=8
E=63488
W=int32(*_i16(a,uint32(f+2)))
w=int32(*_i16(a,uint32(b+int32(uint32(g)>>7)&510+W<<(uint(h)%32))))
F=16
*_i32(a,uint32(t))=u<<(uint(i)%32)&D|int32(uint32(u)>>(uint(i)%32))|u<<(uint(v)%32)&E|(w<<(uint(i)%32)&D|int32(uint32(w)>>(uint(i)%32))|w<<(uint(v)%32)&E)<<(uint(F)%32)
G=f+4
H=t+v
I=base.I32_rotl(g,F)
J=C-h
if J!=0{f=G
t=H
g=I
C=J
continue
}
break
break
}
K=G
L=H
x=I
}else{K=r
L=s
x=c
}
if e&1!=0{N=1
X=int32(*_i16(a,uint32(K)))
y=int32(*_i16(a,uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32))))
O=3
Y=y<<(uint(O)%32)&2016|int32(uint32(y)>>(uint(O)%32))|y<<8&63488
*_u16(a,uint32(L))=uint16(Y)
}else{}
z=1
if uint32(z)<uint32(l){j=j+z
k=k+4
l=l-z
c=x
n=e
continue
}
break
break
}
}else{}
return
}
func Fn30474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,P,Q,R,S,j,k,l,c,n,o,d,p,T,q,A int32
var U,r,s,e,B,f,t,g,C,V,h,u,i,D,v,E int32
var F,W,w,G,H,I,J,K,L,x,N,X,y,O,Y,z int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
P= *_i32(a,uint32(l0)+140)
Q= *_i32(a,uint32(P&3<<2)+uint32(_consts[207]))
R= *_i32(a,uint32(l1))
S= *_i32(a,uint32(l0)+112)
j=l2
k=l3
l=l4
c=Q
n=S
for{o= *_i32(a,uint32(R+j<<2))
d= *_i32(a,uint32(k))
if d&3!=0{p=1
T=int32(*_u16(a,uint32(o)))
q=int32(*_u16(a,uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32))))
A=3
U=q<<(uint(A)%32)&2016|int32(uint32(q)>>(uint(A)%32))|q<<8&63488
*_u16(a,uint32(d))=uint16(U)
r=o+2
s=d+4
e=n-p
}else{r=o
s=d
e=n
}
B=int32(uint32(e)>>1)
if B!=0{f=r
t=s
g=c
C=B
for{V=int32(*_u16(a,uint32(f+2)))
h=1
u=int32(*_u16(a,uint32(b+int32(uint32(g)>>7)&510+V<<(uint(h)%32))))
i=3
D=2016
v=8
E=63488
F=16
W=int32(*_u16(a,uint32(f)))
w=int32(*_u16(a,uint32(b+g&255<<(uint(h)%32)+W<<(uint(h)%32))))
*_i32(a,uint32(t))=(u<<(uint(i)%32)&D|int32(uint32(u)>>(uint(i)%32))|u<<(uint(v)%32)&E)<<(uint(F)%32)|(w<<(uint(i)%32)&D|int32(uint32(w)>>(uint(i)%32))|w<<(uint(v)%32)&E)
G=f+4
H=t+v
I=base.I32_rotl(g,F)
J=C-h
if J!=0{f=G
t=H
g=I
C=J
continue
}
break
break
}
K=G
L=H
x=I
}else{K=r
L=s
x=c
}
if e&1!=0{N=1
X=int32(*_u16(a,uint32(K)))
y=int32(*_u16(a,uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32))))
O=3
Y=y<<(uint(O)%32)&2016|int32(uint32(y)>>(uint(O)%32))|y<<8&63488
*_u16(a,uint32(L))=uint16(Y)
}else{}
z=1
if uint32(z)<uint32(l){j=j+z
k=k+4
l=l-z
c=x
n=e
continue
}
break
break
}
}else{}
return
}
func Fn31480(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,e,i,b,l,k,r,s,t,u,v,w,n,x,y,j int32
var d,z,A,B,o,c,C,p,D,f int32
var g,E,F,G,h,H,I,J,K int64
q=m.G0
e=q-16
m.G0=e
i= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l2)+4)
l= *_i32(a,uint32(b))
k= *_i32(a,uint32(l0))
if l!=k{goto b
}
r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(l0)+4)
if r!=s{goto b
}
t= *_i32(a,uint32(l1))
n=t
e:if n==l{goto f
}
g:j=0
*_i32(a,uint32(e)+8)=j
if i==j{f=j
goto a
}
d=Fn30775(m,i,40,e+8)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
A= *_i32(a,uint32(e)+8)
if A!=0{f=j
goto a
}
g=0
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
*_i32(a,uint32(d)+32)=1
E= *_i64(a,uint32(b))
*_i64(a,uint32(d))=E
F= *_i64(a,uint32(l1))
*_i64(a,uint32(d)+8)=F
B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+36)=B
*_i32(a,uint32(b)+8)=d
G= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=G
h:f=0
a:m.G0=e+16
return f
d:o=0
*_i32(a,uint32(e)+12)=o
if i==o{goto i
}
c=Fn30775(m,i,40,e+12)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
p= *_i32(a,uint32(e)+12)
if p!=0{f=p
goto a
}
h=0
*_i64(a,uint32(c)+32)=h
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
*_i32(a,uint32(c)+32)=2
H= *_i64(a,uint32(b))
*_i64(a,uint32(c))=H
I= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+16)=I
J= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+8)=J
D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+36)=D
*_i32(a,uint32(b)+8)=c
K= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=K
goto h
b:u= *_i32(a,uint32(l1))
if k!=u{goto d
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l1)+4)
if v!=w{goto d
}
n=k
goto e
f:x= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(l1)+4)
if x==y{f=0
goto a
}
goto g
c:return 0
i:f=6
goto a
}
func Fn31533(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,w,x,y,i,z,j,A,f,B,C,D,k,E,l,F int32
var c,G,H,I,J,n,o,K,p,L,N,O,P,Q,d,R int32
var g,S,T,U,q,r,V,s,W,X,Y,Z,aa,e,ab,ac int32
var t,u,ad,v,ae,af,ag,h,ah,ai int32
b= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(b)+44))
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l1)+4)
i=Fn31566(m,b,x,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if i==0{goto a
}
j= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(j))
if A==0{*_i32(a,uint32(j))=i
return
}
c:return
a:f= *_i32(a,uint32(b)+12)
B=int32(*_u16(a,uint32(f)+22))
C=int32(*_u16(a,uint32(f)+58))
D= *_i32(a,uint32(f)+4)
if uint32(B+C+3)<=uint32(D){goto d
}
k=Fn30733(m,f,3,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if k==0{goto d
}
l= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(l))
if F!=0{goto c
}
*_i32(a,uint32(l))=k
return
b:return
d:c= *_i32(a,uint32(b)+20)
G=int32(*_u8(a,uint32(b)+45))
if G==0{goto f
}
J= *_i32(a,uint32(c)+4)
n=int32(*_u16(a,uint32(c)+2))
o=J+n<<3
K= *_i32(a,uint32(l1)+12)
p=10
*_i32(a,uint32(o)+4)=K>>(uint(p)%32)
L= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(o))=L>>(uint(p)%32)
N= *_i32(a,uint32(c)+8)
O=2
*_u8(a,uint32(n+N))=uint8(O)
P=int32(*_u16(a,uint32(c)+2))
Q=P+1
*_u16(a,uint32(c)+2)=uint16(Q)
d= *_i32(a,uint32(b)+20)
R=int32(*_u8(a,uint32(b)+45))
if R!=0{goto g
}
g=d
h:S=int32(*_u16(a,uint32(g)+2))
T=S+1
*_u16(a,uint32(g)+2)=uint16(T)
h=g
e:ah=int32(*_u16(a,uint32(h)+2))
ai=ah+1
*_u16(a,uint32(h)+2)=uint16(ai)
goto c
g:U= *_i32(a,uint32(d)+4)
q=int32(*_u16(a,uint32(d)+2))
r=U+q<<3
V= *_i32(a,uint32(l1)+20)
s=10
*_i32(a,uint32(r)+4)=V>>(uint(s)%32)
W= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(r))=W>>(uint(s)%32)
X= *_i32(a,uint32(d)+8)
Y=2
*_u8(a,uint32(q+X))=uint8(Y)
Z=int32(*_u16(a,uint32(d)+2))
aa=Z+1
*_u16(a,uint32(d)+2)=uint16(aa)
e= *_i32(a,uint32(b)+20)
ab=int32(*_u8(a,uint32(b)+45))
if ab==0{h=e
goto e
}
ac= *_i32(a,uint32(e)+4)
t=int32(*_u16(a,uint32(e)+2))
u=ac+t<<3
ad= *_i32(a,uint32(l1)+28)
v=10
*_i32(a,uint32(u)+4)=ad>>(uint(v)%32)
ae= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(u))=ae>>(uint(v)%32)
af= *_i32(a,uint32(e)+8)
ag=1
*_u8(a,uint32(t+af))=uint8(ag)
h=e
goto e
f:H=int32(*_u16(a,uint32(c)+2))
I=H+1
*_u16(a,uint32(c)+2)=uint16(I)
g=c
goto h
}
func Fn31654(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,x,n,y,o,z,p,A,c,b,B,i,C,f int32
var q,r,e,D,E,F,G,j,H,g,I,J,K,L,N,d int32
var O,P,Q,R,S,T,k,l,U,V,W,X,s,h,Y,Z int32
var t,aa int32
_,_,_=E,L,S
u= *_i32(a,uint32(l0))
if 0<u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[209]))
if v==2{goto d
}
w=Fn35370(m,28246920)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto d
}
n= *_i32(a,uint32(l0))
if 0<n{h=n
goto c
}
Fn33793(m,14,20357)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=Fn34278(m,192)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if o==0{goto e
}
A=m.G0
c=A-80
m.G0=c
*_i32(a,uint32(c)+12)=25833192
b=c+16
B=8
*_u16(a,uint32(b)+4)=uint16(B)
*_i32(a,uint32(b))=26254004
i= *_i32(a,uint32(c+12))
if i==0{goto f
}
f=Fn35766(m,i)
a=m.M
q=int32(*_u16(a,uint32(b)+4))
if f<=1023{goto g
}
*_i32(a,uint32(b)+8)=f
r=q| -32
h: *_i32(a,uint32(b)+16)=i
*_u16(a,uint32(b)+4)=uint16(r)
*_i32(a,uint32(b)+12)=f+1
i:e=Fn34791(m,o,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn35521(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=G
*_i32(a,uint32(e))=25833056
*_i32(a,uint32(c)+16)=0
j=Fn34278(m,136)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j!=0{goto j
}
k:J= *_i32(a,uint32(e))
K= *_i32(a,uint32(J)+36)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,e,j,c+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
m.G0=c+80
*(*int32)(unsafe.Add(a,_consts[208]))=e
d=Fn34278(m,72)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d!=0{goto l
}
m:Q= *_i32(a,uint32(e))
R= *_i32(a,uint32(Q)+36)
S=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,e,d,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k= *_i32(a,uint32(l0))
if k<=0{h=k
goto c
}
l= *(*int32)(unsafe.Add(a,_consts[208]))
if l!=0{goto n
}
s=k
o: *(*int32)(unsafe.Add(a,_consts[208]))=0
h=s
c: *(*int32)(unsafe.Add(a,_consts[210]))=h
Fn35371(m,28246920)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[208]))
return Z
b:aa= *(*int32)(unsafe.Add(a,_consts[208]))
return aa
d:t= *(*int32)(unsafe.Add(a,_consts[210]))
if t<=0{goto b
}
*_i32(a,uint32(l0))=t
goto b
a:return 0
e:p=7
*_i32(a,uint32(l0))=p
*(*int32)(unsafe.Add(a,_consts[208]))=0
h=p
goto c
f:C=2
*_u16(a,uint32(b)+4)=uint16(C)
goto i
g:r=q&31|f<<5
goto h
j:g=Fn34783(m,j,0)
a=m.M
I=2
*_u16(a,uint32(g)+76)=uint16(I)
*_i32(a,uint32(g)+72)=26254004
*_i32(a,uint32(g))=25988368
*_i32(a,uint32(g))=25832964
goto k
l: *_i32(a,uint32(d)+68)=1
P=2
*_u16(a,uint32(d)+8)=uint16(P)
*_i32(a,uint32(d)+4)=26254004
*_i32(a,uint32(d))=25987932
*_i32(a,uint32(d))=25832876
goto m
n:U= *_i32(a,uint32(l))
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32))(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0))
s=X
goto o
}
func Fn32190(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,T,b,U,V,f,W,g,t,u,v,w,X,Y,h,i int32
var x,y,z int32
var Z,j,c,aa,ab,A,B,k,l,C,D,n,d,ac,ad,E float64
var F,o,G,H,p,e,ae,af,I,J,q,K,L float64
var N,O,P,r,Q,ag,R,ah,S int64
s=0
T=m.G0
b=T+ -64
m.G0=b
U= *_i32(a,uint32(l1))
if U<=s{goto c
}
z=s
d:m.G0=b- -64
return z
c:Fn33793(m,8,20766)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=Fn31756(m,28247184,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g= *_i32(a,uint32(l1))
if f!=0{h=f
i=g
goto b
}
if 0<g{h=f
i=g
goto b
}
Z= *(*float64)(unsafe.Add(a,_consts[211]))
j=base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(Z,base.F64_convert_i32_s(l0))),float64(8.64e+07)),float64(-4.25215872e+13))
N=0
*_i64(a,uint32(b)+40)=N
*_f64(a,uint32(b))=j
*_i64(a,uint32(b)+48)=N
t=0
*_u8(a,uint32(b)+56)=uint8(t)
*_u8(a,uint32(b)+56)=uint8(t)
c=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=c
*_f64(a,uint32(b)+24)=c
*_f64(a,uint32(b)+16)=c
*_f64(a,uint32(b)+8)=c
Fn31754(m,b)
a=m.M
aa= *_f64(a,uint32(b)+32)
ab= *_f64(a,uint32(b)+16)
A=base.F64_sub(aa,ab)
B=float64(180)
k= *(*float64)(unsafe.Add(a,_consts[212]))
l=base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(A,float64(6.283185307179586))),float64(-6.283185307179586)),A),B),k)
if base.F64_gt(l,B)!=0{goto e
}
C=l
f:if base.F64_ge(C,float64(0))!=0{goto g
}
H=j
h:p=base.F64_add(H,float64(8.64e+07))
P=0
*_i64(a,uint32(b)+40)=P
*_f64(a,uint32(b))=p
*_i64(a,uint32(b)+48)=P
v=0
*_u8(a,uint32(b)+56)=uint8(v)
*_u8(a,uint32(b)+56)=uint8(v)
e=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=e
*_f64(a,uint32(b)+24)=e
*_f64(a,uint32(b)+16)=e
*_f64(a,uint32(b)+8)=e
Fn31754(m,b)
a=m.M
ae= *_f64(a,uint32(b)+32)
af= *_f64(a,uint32(b)+16)
I=base.F64_sub(ae,af)
J=float64(180)
q=base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(I,float64(6.283185307179586))),float64(-6.283185307179586)),I),J),k)
if base.F64_gt(q,J)!=0{goto i
}
K=q
j:if base.F64_lt(K,float64(0))!=0{H=p
goto h
}
L=p
k:r=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_trunc(L),float64(4.25215872e+13)))
Q=86400000
if 0<=r{goto l
}
R=1
ah=base.I64_div_s(r+R,Q)
S=ah-R
m:w=base.I32_wrap_i64(S)+1
Fn31757(m,28247184,l0,w,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l1))
h=w
i=Y
b:x=0
if i<=x{goto n
}
y=x
o:z=y
goto d
a:return 0
e:C=base.F64_add(l,float64(-360))
goto f
g:D=j
p:n=base.F64_add(D,float64(-8.64e+07))
O=0
*_i64(a,uint32(b)+40)=O
*_f64(a,uint32(b))=n
*_i64(a,uint32(b)+48)=O
u=0
*_u8(a,uint32(b)+56)=uint8(u)
*_u8(a,uint32(b)+56)=uint8(u)
d=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=d
*_f64(a,uint32(b)+24)=d
*_f64(a,uint32(b)+16)=d
*_f64(a,uint32(b)+8)=d
Fn31754(m,b)
a=m.M
ac= *_f64(a,uint32(b)+32)
ad= *_f64(a,uint32(b)+16)
E=base.F64_sub(ac,ad)
F=float64(180)
o=base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(E,float64(6.283185307179586))),float64(-6.283185307179586)),E),F),k)
if base.F64_gt(o,F)!=0{goto q
}
G=o
r:if base.F64_ge(G,float64(0))!=0{D=n
goto p
}
L=n
goto k
q:G=base.F64_add(o,float64(-360))
goto r
i:K=base.F64_add(q,float64(-360))
goto j
l:ag=base.I64_div_s(r,Q)
S=ag
goto m
n:y=h
goto o
}
func Fn32325(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,F,G,H,b,o,I,p,J,q,c,f,r,s,t,g int32
var h,u,K,v,d,w,i,L,N,x,O,j,P,y,z,Q int32
var A,R,B,C,e,k,D,E,S,T,U,V,l int32
n=0
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
b=H-16
m.G0=b
if l1==0{goto a
}
if l2<0{goto a
}
o= *_i32(a,uint32(l0)+244)
if o!=0{goto e
}
f:p= *_i32(a,uint32(l0)+248)
if p!=0{goto g
}
h:q=0
*_i32(a,uint32(b)+12)=q
if l2==q{goto a
}
c=n
f=n
i:r= *_i32(a,uint32(l0)+188)
if c!=0{goto j
}
g=0
k:h=r+g<<4+16
u=g
l:K= *_i32(a,uint32(h))
v=1
d=u+v
switch K-v{case 0:goto a
default:h=h+16
u=d
goto l
case 4:goto m
}
d:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+16
return
e:Fn35260(m,o)
a=m.M
I=m.ExcPending
if I==0{goto f
}
b:return
g:Fn35260(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto h
n:if B<=0{goto a
}
e=l0+112
k=0
*_i32(a,uint32(e)+92)=k
*_i32(a,uint32(e)+80)=k
*_i32(a,uint32(e)+95)=k
D=int32(*_u16(a,uint32(e)+12))
if D&1!=0{goto o
}
E=D&30
p: *_u16(a,uint32(e)+12)=uint16(E)
S= *_i32(a,uint32(l0)+244)
Fn35245(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(l0)+244)=0
U= *_i32(a,uint32(l0)+248)
Fn35245(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
l=0
*_u8(a,uint32(l0)+232)=uint8(l)
*_i32(a,uint32(l0)+224)=l
*_i32(a,uint32(l0)+248)=l
goto a
j:s= *_i32(a,uint32(r+c<<4)+12)
if c<s{goto q
}
t=c
r:g=t
goto k
q:t=s
goto r
m:if d-1<= -2{goto a
}
w=0
i= *_i32(a,uint32(l1+f<<2))
if i==w{j=w
goto c
}
L= *_i32(a,uint32(i))
N= *_i32(a,uint32(L)+16)
x=m.T0[N].(func(*base.Module,int32)int32)(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if x!=0{j=x
goto c
}
*_i32(a,uint32(b)+12)=7
j=0
c:Fn32321(m,l0,d,j,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
y= *_i32(a,uint32(l0)+248)
if y==0{goto s
}
A=y
t:Fn35257(m,A,d,1,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
B= *_i32(a,uint32(b)+12)
C=f+1
if base.B2i32(B<=0)&base.B2i32(C<l2)!=0{c=d
f=C
goto i
}
goto n
s:z=Fn35240(m,20423,20424,0,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(l0)+248)=z
A=z
goto t
o:E=2
goto p
}
func Fn32358(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,y,z,A,b,d,c,i,l,n,B,j,k,C,o,D int32
var E,p,q,F,r,s,G,H,t,u,g,I,J,K,L,v int32
var w,N,O,x,h,f int32
var P,Q int64
_=N
e=0
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
b=A-96
m.G0=b
d=e
c=e
i=e
l=e
n=e
e:if d!=0{goto f
}
F= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(l0)+4))
if r<0{goto g
}
s=r>>5
h:if s<=0{f=c
goto b
}
a: *_i32(a,uint32(b)+84)=n
*_i32(a,uint32(b)+80)=d
*_i32(a,uint32(b)+92)=l
*_i32(a,uint32(b)+88)=i
P= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b))=P
Q= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=Q
Fn32357(m,b+16,b,l0,l2)
a=m.M
G= *_i32(a,uint32(l2))
if 0<G{f=c
goto b
}
H= *_i32(a,uint32(b)+24)
t= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(b)+28)
if g== -15{goto i
}
if g<0{goto j
}
if uint32(t)<65536{goto k
}
x=2
l:h=x+c
c:if 0<=u{d=u
c=h
i=H
l=g
n=t
goto e
}
f=h
b:m.G0=b+96
return f
d:base.Wasm_trap_unreachable()
for{}
f:switch i{case 0:default:goto a
case 2:goto m
}
E= *_i32(a,uint32(l0)+8)
p=int32(*_i16(a,uint32(l0)+4))
if p<0{goto n
}
q=p>>5
o:if d<q{goto a
}
f=c
goto b
m:B= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<0{goto p
}
k=j>>5
q:if uint32(k)<=uint32(d){goto a
}
if d!=k-1{goto a
}
C= *_i32(a,uint32(l0)+16)
if j&2!=0{goto r
}
o=C
s:D=int32(*_u16(a,uint32(d<<1+o)))
if D!=39{goto a
}
f=c
goto b
p:k=B
goto q
r:o=l0+6
goto s
n:q=E
goto o
g:s=F
goto h
i:h=c+1
goto c
j:I= *_i32(a,uint32(l1))
J= *_i32(a,uint32(I)+8)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,b+16,l1,g)
a=m.M
K=m.ExcPending
if K!=0{goto t
}
L= *_i32(a,uint32(b)+24)
v=int32(*_i16(a,uint32(b)+20))
if v<0{goto u
}
w=v>>5
v:N=Fn35521(m,b+16)
a=m.M
O=m.ExcPending
if O==0{h=w+c
goto c
}
t:return 0
u:w=L
goto v
k:x=1
goto l
}
func Fn32446(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,b,r,s,t,c,u,v,w,d,x,y,z,e int32
var A,B,C,f,D,E,F,g,G,H,I,h,J,K,L,i int32
var N,O,P,j,Q,R,S,k,T,U,V,l,W,X,Y,n int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
_,_,_=af,ah,ak
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+460)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+456)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+452)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+448)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l0)+444)
if f!=0{goto l
}
m:g= *_i32(a,uint32(l0)+440)
if g!=0{goto n
}
o:h= *_i32(a,uint32(l0)+436)
if h!=0{goto p
}
q:i= *_i32(a,uint32(l0)+432)
if i!=0{goto r
}
s:j= *_i32(a,uint32(l0)+428)
if j!=0{goto t
}
u:k= *_i32(a,uint32(l0)+424)
if k!=0{goto v
}
w:l= *_i32(a,uint32(l0)+420)
if l!=0{goto x
}
y:n= *_i32(a,uint32(l0)+416)
if n!=0{goto z
}
A: *_i32(a,uint32(l0)+8)=25855404
ac=int32(*_u8(a,uint32(l0)+368))
if ac!=0{goto B
}
b:af=Fn32298(m,l0+344)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+248)=25857368
ah=Fn35521(m,l0+252)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+228)=25857888
Fn32607(m,l0+232)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn35521(m,l0+36)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=m.G0
m.G0=am+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t==0{goto e
}
a:return 0
f:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto g
h:x= *_i32(a,uint32(d))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto i
j:A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto k
l:D= *_i32(a,uint32(f))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto m
n:G= *_i32(a,uint32(g))
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32))(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto o
p:J= *_i32(a,uint32(h))
K= *_i32(a,uint32(J)+4)
m.T0[K].(func(*base.Module,int32))(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto q
r:N= *_i32(a,uint32(i))
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32))(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto s
t:Q= *_i32(a,uint32(j))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto u
v:T= *_i32(a,uint32(k))
U= *_i32(a,uint32(T)+4)
m.T0[U].(func(*base.Module,int32))(m,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto w
x:W= *_i32(a,uint32(l))
X= *_i32(a,uint32(W)+4)
m.T0[X].(func(*base.Module,int32))(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto y
z:Z= *_i32(a,uint32(n))
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32))(m,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto A
B:ad= *_i32(a,uint32(l0)+360)
Fn34280(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
goto b
}
func Fn33000(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var E,b,F,G,H,I,J,j,d,K,k,h,l,n,L,N int32
var o,O,P,Q,R,p,S,q,r,s,t,e,T,U,V,W int32
var X,Y,u,Z,aa,ab,ac,ad,ae,i,af,v,w,ag,ah,ai int32
var aj int32
var c,x,f,y,ak,al float64
var z,A,g,B,C,D int64
_,_,_,_,_=O,aa,ac,ag,ai
E=m.G0
b=E-160
m.G0=b
F= *_i32(a,uint32(l5))
if 0<F{goto b
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+36)
c=m.T0[H].(func(*base.Module,int32,float64)float64)(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn34592(m,c)
a=m.M
if J!=0{goto f
}
x=float64(-1.8014398509481984e+16)
if base.F64_lt(c,x)!=0{f=x
goto c
}
if base.F64_gt(c,float64(1.8014398509481984e+16))==0{f=c
goto c
}
f=float64(1.8014398509481984e+16)
c:j=base.F64_lt(f,float64(0))
if j!=0{goto g
}
y=f
h:z=base.I64_trunc_sat_f64_s(base.F64_floor(y))
if j!=0{goto i
}
A=z
j:g=A
k:d= *_i32(a,uint32(l0)+8)
if d==0{e=l3
goto d
}
K=int32(*_u8(a,uint32(l0)+32))
if K==0{e=l3
goto d
}
k= *_i32(a,uint32(l2)+8)
h=int32(*_i16(a,uint32(l2)+4))
l=h>>5
if h<0{goto l
}
n=l
m:ak= *_f64(a,uint32(l0)+16)
B=g*10
if base.F64_gt(ak,base.F64_convert_i64_s(B))!=0{goto n
}
q=h
r=l
s=k
o:if q<0{goto p
}
t=r
q:e=l3-n+t
d:if base.F64_ne(c,base.F64_convert_i64_s(g))!=0{goto e
}
if d==0{goto e
}
T= *_i32(a,uint32(l0)+4)
Fn32966(m,d,g,l2,T+e,l4,l5)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=b+160
return
a:return
f:g=0
goto k
g:y=base.F64_neg(f)
goto h
i:A=0-z
goto j
l:n=k
goto m
n:C=B
r:L= *_i32(a,uint32(l0)+4)
N=32
*_u16(a,uint32(b))=uint16(N)
o=0
O=Fn35518(m,l2,l3+L,o,b,o,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+4)
Fn32966(m,d,0,l2,Q+l3,l4,l5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
al= *_f64(a,uint32(l0)+16)
D=C*10
if base.F64_gt(al,base.F64_convert_i64_s(D))!=0{C=D
goto r
}
p=int32(*_i16(a,uint32(l2)+4))
S= *_i32(a,uint32(l2)+8)
q=p
r=p>>5
s=S
goto o
p:t=s
goto q
e:if d!=0{goto s
}
X=2
*_u16(a,uint32(b)+100)=uint16(X)
*_i32(a,uint32(b)+96)=26254004
Y= *_i32(a,uint32(l0)+12)
u=Fn32038(m,b,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn32064(m,Y,u,b+96,l5)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn32044(m,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+4)
i=0
af= *_i32(a,uint32(b)+104)
v=int32(*_i16(a,uint32(b)+100))
if v<i{goto t
}
w=v>>5
u:ag=Fn35558(m,l2,ae+e,i,b+96,i,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35521(m,b+96)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
s:V= *_i32(a,uint32(l0)+4)
Fn32969(m,d,c,l2,V+e,l4,l5)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
t:w=af
goto u
}
func Fn33354(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,K,L,N,O,P,Q,b,e,f,g,R,r,S,T,s int32
var t,i,U,V,u,v,j,W,X,w,x,y,z,k,Y,A int32
var l,B,C,Z,aa,D,c,ab,ac,ad,ae,n,E,o,af,ag int32
var F,G,ah,p,ai,H,q,I,d,aj,ak,al,am,an,ao,ap int32
var aq,ar,h,as,at,au,av,aw,ax int32
_,_=Z,ac
J=m.G0
K=m.G4
if J-K<65536{goto n
}
L=m.G0
m.G0=L-32
N= *_i32(a,uint32(l2))
if N<=0{goto o
}
i:O= *_i32(a,uint32(l2))
if 0<O{goto a
}
if 1<uint32(l1-259){goto d
}
P=int32(*_u8(a,uint32(l0)+277))
if P!=0{goto d
}
Q=m.G0
b=Q-48
m.G0=b
e=l0+232
f=0
g=Fn34401(m,b+12,f,f,f,f)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
r=9844351
S=int32(*_u8(a,uint32(g)+4))
switch S{case 0:i=r
goto e
case 1:goto p
case 2:goto q
default:}
r:base.Wasm_trap_unreachable()
for{}
n:base.Wasm_trap_unreachable()
for{}
s:ax=m.G0
m.G0=ax+32
return
o:if l1&-256!=256{*_i32(a,uint32(l2))=1
goto i
}
*_i32(a,uint32(l0)+88)=l1
goto i
a:goto s
d:ap= *_i32(a,uint32(l0)+280)
if ap!=0{goto a
}
switch l1-258{case 0:goto f
case 1:goto t
case 2:goto u
default:goto a
}
b:return
v:if base.B2i32(W==0)==0{goto w
}
C=0
x:Z=Fn34397(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
D=0
*_i32(a,uint32(b)+12)=D
c=Fn35658(m,D,C,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
ac=Fn35660(m,c,8876555,c,b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(b)+12)
if ae<=0{goto y
}
if c==0{goto j
}
c:Fn35641(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
j:m.G0=b+48
ao=1
*_u8(a,uint32(l0)+277)=uint8(ao)
goto d
g:W=Fn37990(m,i,j)
a=m.M
goto v
z:j=l0+251
goto g
e:U=int32(*_u8(a,uint32(e)+4))
switch U{case 0:j=r
goto g
case 1:goto z
case 2:goto A
default:goto r
}
p:i=g+19
goto e
q:T= *_i32(a,uint32(g)+28)
s= *_i32(a,uint32(T)+4)
if s!=0{goto B
}
t=9844351
C:i=t
goto e
B:t=s
goto C
A:V= *_i32(a,uint32(e)+28)
u= *_i32(a,uint32(V)+4)
if u!=0{goto D
}
v=9844351
E:j=v
goto g
D:v=u
goto E
w:X=int32(*_u8(a,uint32(e)+4))
switch X{case 0:l=9844351
goto h
case 1:goto F
case 2:goto G
default:}
base.Wasm_trap_unreachable()
for{}
k:C=B
goto x
h:B=l
goto k
F:l=l0+251
goto h
G:w= *_i32(a,uint32(e)+28)
x= *_i32(a,uint32(w)+8)
if x!=0{l=x
goto h
}
y=9844351
z= *_i32(a,uint32(w)+4)
if z!=0{goto H
}
k=y
I:Y=int32(*_u8(a,uint32(k)))
if Y==64{goto J
}
A=k
K:B=A
goto k
H:k=z
goto I
J:A=y
goto K
y:if c==0{goto j
}
n=0
*_i32(a,uint32(b)+8)=n
E=b+8
o=b+12
if o!=0{goto L
}
M:d=0
l:aj= *_i32(a,uint32(b)+12)
if 0<aj{goto c
}
if d==0{goto c
}
ak= *_i32(a,uint32(b)+8)
if ak<2{goto c
}
al= *_i32(a,uint32(d))
*_u8(a,uint32(l0)+278)=uint8(al)
am= *_i32(a,uint32(d)+4)
*_u8(a,uint32(l0)+279)=uint8(am)
goto c
L:af= *_i32(a,uint32(o))
if 0<af{d=n
goto l
}
if c!=0{goto N
}
I=1
O: *_i32(a,uint32(o))=I
goto M
N:ag= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(c)+88)
if F&-268435456== -536870912{goto P
}
H=0
q=n
Q:if E!=0{goto R
}
S:if q!=0{d=q
goto l
}
I=17
goto O
P:G=F&268435455
if G!=0{goto T
}
p=26272376
U:ai= *_i32(a,uint32(p))
H=ai
q=p+4
goto Q
T:ah= *_i32(a,uint32(ag+20)+4)
p=ah+G<<2
goto U
R: *_i32(a,uint32(E))=H
goto S
f: *_i32(a,uint32(l2))=0
h=Fn34212(m,l0+232,l2)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(l0)+280)=h
at= *_i32(a,uint32(l2))
if at<=0{goto a
}
if h!=0{goto V
}
m: *_i32(a,uint32(l0)+280)=0
goto a
u:ar=int32(*_u8(a,uint32(l0)+279))
if ar==0{goto a
}
goto f
t:aq=int32(*_u8(a,uint32(l0)+278))
if aq!=0{goto f
}
goto a
V:au= *_i32(a,uint32(h))
av= *_i32(a,uint32(au)+4)
m.T0[av].(func(*base.Module,int32))(m,h)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto m
goto m
}
func Fn33389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,G,b,H,d,I,J,K,g,L,N,r,O,s,t,P int32
var Q,u,R,v,w,S,T,U,V,x,c,W,h,i,X,y int32
var e,Y,f,j,Z,n,o,z,k,A,aa,B,ab,C,p,ac int32
var l,ad,D,E int32
var F int64
_,_=P,U
q=0
G=m.G0
b=G-48
m.G0=b
*_i64(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=4294967295
H=2
*_u16(a,uint32(l0)+36)=uint16(H)
*_i32(a,uint32(l0))=25881312
*_i32(a,uint32(l0)+32)=26254004
*_i32(a,uint32(b)+44)=q
d=Fn34574(m,l1,l2,l3,q,b+44)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+44)
if 0<J{goto b
}
if l3!=d{goto g
}
h: *_i32(a,uint32(l0)+24)=l2
E=d
i: *_i32(a,uint32(l0)+28)=E
b:m.G0=b+48
return l0
a:return 0
c:g=l0+32
L=int32(*_u8(a,uint32(g)+4))
if L&1!=0{goto j
}
k:r=0
O= *_i32(a,uint32(l0)+40)
s=int32(*_i16(a,uint32(l0)+36))
if s<r{goto l
}
t=s>>5
m:P=Fn35518(m,g,r,t,l2,0,(d-l2)>>1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
F=0
*_i64(a,uint32(b)+16)=F
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b)+24)=F
u=0
*_u8(a,uint32(b)+32)=uint8(u)
R= *_i32(a,uint32(l0)+40)
v=int32(*_i16(a,uint32(l0)+36))
if v<u{goto n
}
w=v>>5
o:S=Fn34544(m,b+8,w,b+44)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto p
}
q:x= *_i32(a,uint32(b)+16)
if x!=0{goto r
}
s:B=0
ab= *_i32(a,uint32(b)+44)
if B<ab{goto b
}
C=int32(*_u16(a,uint32(l0)+36))
p=base.I32_extend16_s(C)
if C&17!=0{l=B
goto d
}
if p&2!=0{goto t
}
ac= *_i32(a,uint32(l0)+48)
l=ac
d: *_i32(a,uint32(l0)+24)=l
ad= *_i32(a,uint32(l0)+40)
if p<0{goto u
}
D=p>>5
v:E=l+D<<1
goto i
g:if l3!=0{goto c
}
K=int32(*_u16(a,uint32(d)))
if K!=0{goto c
}
goto h
j:N=2
*_u16(a,uint32(g)+4)=uint16(N)
goto k
l:t=O
goto m
n:w=R
goto o
p:U=Fn34574(m,l1,d,l3,b+8,b+44)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto q
r:c= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(b)+24)
h=(W-x)>>1
if h< -1{goto e
}
i=int32(*_u16(a,uint32(c)+4))
if i&16==0{goto e
}
X= *_i32(a,uint32(c)+12)
y=i&2
if y!=0{goto w
}
e=X
x:if h== -1{goto y
}
if h<e{goto z
}
z=e
A:k=z
B:if k<=1023{goto C
}
*_i32(a,uint32(c)+8)=k
A=i| -32
D:aa=A&65519
*_u16(a,uint32(c)+4)=uint16(aa)
e:goto s
w:e=29
goto x
y:Y= *_i32(a,uint32(c)+16)
if y!=0{goto E
}
f=Y
F:if e<=0{o=f
goto f
}
j=f
G:Z=int32(*_u16(a,uint32(j)))
if Z==0{o=j
goto f
}
n=j+2
if uint32(n)<uint32(f+e<<1){j=n
goto G
}
o=n
f:k=(o-f)>>1
goto B
E:f=c+6
goto F
z:z=h
goto A
C:A=i&31|k<<5
goto D
t:l=l0+38
goto d
u:D=ad
goto v
}
func Fn33863(m*base.Module,l0 int32,l1 float64)float64{a:=m.M
var k,l,t,u,n,o,v,f,g,c,p,h,i,w int32
var x,y,q,r,s,z,A,b,d,B,C,D,E,F,G,H float64
var I,j,e float64
k=0
l= *_i32(a,uint32(l0)+144)
if l==k{goto c
}
u=Fn37990(m,l,8469608)
a=m.M
if u!=0{b=l1
goto b
}
if base.F64_lt(l1,float64(0))!=0{goto d
}
q=l1
e:r=base.F64_add(q,float64(0.5))
if base.F64_gt(r,float64(17))!=0{goto f
}
s=r
g:n=base.I32_trunc_sat_f64_s(s)<<3
z= *_f64(a,uint32(n)+uint32(_consts[213]))
A= *_f64(a,uint32(n)+uint32(_consts[214]))
b=base.F64_mul(base.F64_add(z,A),float64(0.5))
b:o= *_i32(a,uint32(l0)+148)
if o!=0{goto h
}
D= *_f64(a,uint32(l0)+160)
E= *_f64(a,uint32(l0)+152)
return base.F64_div(base.F64_mul(b,D),E)
a:return e
i:F= *_f64(a,uint32(l0)+168)
G= *_f64(a,uint32(l0)+152)
H= *_f64(a,uint32(l0)+160)
I= *_f64(a,uint32(l0)+176)
j=base.F64_sub(base.F64_mul(base.F64_add(l1,F),base.F64_div(G,H)),I)
w=int32(*_u8(a,uint32(l0)+184))
if w!=1{e=j
goto a
}
if base.F64_eq(j,float64(0))!=0{goto j
}
e=base.F64_div(float64(1),j)
goto a
c:t= *_i32(a,uint32(l0)+148)
if t==0{goto i
}
x= *_f64(a,uint32(l0)+152)
y= *_f64(a,uint32(l0)+160)
b=base.F64_div(base.F64_mul(l1,x),y)
goto b
d:q=base.F64_neg(l1)
goto e
f:s=float64(17)
goto g
h:v=Fn37990(m,o,8469608)
a=m.M
if v!=0{e=b
goto a
}
if base.F64_lt(b,float64(0))!=0{goto k
}
d=b
l:if base.F64_ge(d,float64(55.8))!=0{e=float64(17)
goto a
}
f=18
g=k
m:c=int32(uint32(f+g)>>1)
B= *_f64(a,uint32(c<<3)+uint32(_consts[213]))
if base.F64_lt(d,B)==0{goto n
}
h=c
i=g
o:if i<h{f=h
g=i
goto m
}
p:return base.F64_convert_i32_u(c)
k:d=base.F64_neg(b)
goto l
n:p=c+1
C= *_f64(a,uint32(p<<3)+uint32(_consts[213]))
if base.F64_gt(d,C)==0{goto p
}
h=f
i=p
goto o
j:return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn33879(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,F,G,H,I,J,r,s,i,b,j,K,k,t,L,u int32
var N,l,O,P,Q,R,S,n,o,T,p,v,c,w,x,y int32
var d,z,U,V,A,e,f,B,W,X,Y,Z,aa,ab,C,ac int32
var ad,g,ae,q,h,D,af,ag,ah,ai,aj int32
var ak int64
_=ak
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
m.G0=G-32
H= *_i32(a,uint32(l2))
if H<=0{goto g
}
h:aj=m.G0
m.G0=aj+32
return
f:base.Wasm_trap_unreachable()
for{}
g:I= *_i32(a,uint32(l2))
if 0<I{goto d
}
if l1<=0{goto i
}
J= *_i32(a,uint32(l0)+32)
r=int32(*_i16(a,uint32(l0)+28))
if r<0{goto j
}
s=r>>5
k:if s<=l1{goto l
}
i=l0+24
b=l1
j=l1<<1
m:K= *_i32(a,uint32(l0)+32)
k=int32(*_i16(a,uint32(l0)+28))
if k<0{goto n
}
t=k>>5
o:if uint32(b)<uint32(t){goto p
}
l=65535
q:O= *_i32(a,uint32(l0)+8)
P=Fn33407(m,O,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=b
goto e
}
if l&64512==55296{goto r
}
s:A=b-1
if A!=0{b=A
j=j-2
goto m
}
e=0
e:if l1<=e{goto t
}
f=e
u:B= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(B))
X= *_i32(a,uint32(W)+16)
m.T0[X].(func(*base.Module,int32,int32))(m,B,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v:Z= *_i32(a,uint32(l0)+4)
ak=Fn33062(m,Z,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l2))
if 0<ab{goto d
}
C= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(C))
ad= *_i32(a,uint32(ac)+20)
g=m.T0[ad].(func(*base.Module,int32)int32)(m,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if g==f{goto v
}
if l1<g{goto w
}
q=g
x:if g<l1{f=q
goto u
}
h=q
c:D= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(D))
ag= *_i32(a,uint32(af)+16)
m.T0[ag].(func(*base.Module,int32,int32))(m,D,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=1
*_u8(a,uint32(l0)+16)=uint8(ai)
*_i32(a,uint32(l0)+12)=0
d:goto h
i:h=l1
goto c
j:s=J
goto k
l:h=l1
goto c
n:t=K
goto o
p:L= *_i32(a,uint32(l0)+40)
if k&2!=0{goto y
}
u=L
z:N=int32(*_u16(a,uint32(u+j)))
l=N
goto q
y:u=l0+30
goto z
a:return
r:R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(i)+8)
n=int32(*_i16(a,uint32(i)+4))
if n<0{goto A
}
o=n>>5
B:if uint32(o)<=uint32(b){d=65535
goto b
}
T= *_i32(a,uint32(i)+16)
if n&2!=0{goto C
}
p=T
D:v=p+b<<1
c=int32(*_u16(a,uint32(v)))
if c&63488!=55296{d=c
goto b
}
if c&1024==0{goto E
}
if b<=0{d=c
goto b
}
y=int32(*_u16(a,uint32(v-2)))
if y&64512!=55296{d=c
goto b
}
d=c+y<<10-56613888
b:z=d
F:U=Fn33407(m,R,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{e=b
goto e
}
goto s
A:o=S
goto B
C:p=l0+30
goto D
E:w=b+1
if w==o{d=c
goto b
}
x=int32(*_u16(a,uint32(p+w<<1)))
if x&64512!=56320{d=c
goto b
}
z=c<<10+x-56613888
goto F
t:h=l1
goto c
w:q=f
goto x
}
func Fn33891(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,G,b,H,s,t,k,u,I,J,c,h,K,l,L,N int32
var O,P,e,n,v,Q,R,S,T,U,V,W,w,X,d,i int32
var Y,o,Z,aa,ab,ac,f,p,x,ad,ae,af,ag,ah,ai,aj int32
var ak,y,al,z,am,A,q,an,r,B,C,ao,D,ap,aq,E int32
var ar,g,as,at,au,av,F int32
_,_,_,_,_,_=S,U,af,ah,as,au
j=0
G=m.G0
b=G-224
m.G0=b
H= *_i32(a,uint32(l0)+3136)
if H==15{goto g
}
F=1
h:m.G0=b+224
return F
g:s=0
*_i32(a,uint32(b)+220)=s
t=2
*_u16(a,uint32(b)+160)=uint16(t)
k=26254004
*_i32(a,uint32(b)+156)=k
*_u16(a,uint32(b)+96)=uint16(t)
*_i32(a,uint32(b)+92)=k
u= *_i32(a,uint32(l0)+3116)
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I))
*_i32(a,uint32(b)+24)=J+l1<<1
c=b+28
h=l2-l1
K=8
*_u16(a,uint32(c)+4)=uint16(K)
*_i32(a,uint32(c))=k
l= *_i32(a,uint32(b+24))
if l==s{goto i
}
if h< -1{goto c
}
if 1&base.B2i32(h== -1)!=0{goto c
}
if h!= -1{e=h
n=8
goto j
}
O=Fn35766(m,l)
a=m.M
P=int32(*_u16(a,uint32(c)+4))
e=O
n=P
j:if e<=1023{goto k
}
*_i32(a,uint32(c)+8)=e
v=n| -32
l: *_i32(a,uint32(c)+16)=l
*_u16(a,uint32(c)+4)=uint16(v)
*_i32(a,uint32(c)+12)=e+0
d:Q= *_i32(a,uint32(u))
R= *_i32(a,uint32(Q)+12)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,u,c,b+156,b+220)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn35521(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=W
w= *_i32(a,uint32(l0)+3116)
X= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+20)=X
d=b+28
i= *_i32(a,uint32(l0)+12)
Y=8
*_u16(a,uint32(d)+4)=uint16(Y)
*_i32(a,uint32(d))=26254004
o= *_i32(a,uint32(b+20))
if o==0{goto m
}
if i< -1{goto e
}
if 1&base.B2i32(i== -1)!=0{goto e
}
if i!= -1{f=i
p=8
goto n
}
ab=Fn35766(m,o)
a=m.M
ac=int32(*_u16(a,uint32(d)+4))
f=ab
p=ac
n:if f<=1023{goto o
}
*_i32(a,uint32(d)+8)=f
x=p| -32
p: *_i32(a,uint32(d)+16)=o
*_u16(a,uint32(d)+4)=uint16(x)
*_i32(a,uint32(d)+12)=f+0
f:ad= *_i32(a,uint32(w))
ae= *_i32(a,uint32(ad)+12)
af=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,d,b+92,b+220)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn35521(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=aj
ak= *_i32(a,uint32(b)+220)
if 0<ak{g=j
goto b
}
y=int32(*_u16(a,uint32(b)+160))
if y&1!=0{goto q
}
z=int32(*_u16(a,uint32(b)+96))
if z&1!=0{g=j
goto b
}
am= *_i32(a,uint32(b)+164)
A=base.I32_extend16_s(y)
if A<0{goto r
}
q=A>>5
s:an= *_i32(a,uint32(b)+100)
r=base.I32_extend16_s(z)
if r<0{goto t
}
B=r>>5
u:if q!=B{g=j
goto b
}
C=b+156
ao= *_i32(a,uint32(b)+108)
if r&2!=0{goto v
}
D=ao
w:ap= *_i32(a,uint32(C)+16)
aq=int32(*_u16(a,uint32(C)+4))
if aq&2!=0{goto x
}
E=ap
y:ar=Fn37983(m,E,D,q<<1)
a=m.M
g=base.B2i32(base.B2i32(ar==0)!=0)
b:as=Fn35521(m,b+92)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35521(m,b+156)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
F=g&1
goto h
i:L=2
*_u16(a,uint32(c)+4)=uint16(L)
goto d
c:N=1
*_u16(a,uint32(c)+4)=uint16(N)
*_i64(a,uint32(c)+12)=0
goto d
k:v=n&31|e<<5
goto l
a:return 0
m:Z=2
*_u16(a,uint32(d)+4)=uint16(Z)
goto f
e:aa=1
*_u16(a,uint32(d)+4)=uint16(aa)
*_i64(a,uint32(d)+12)=0
goto f
o:x=p&31|f<<5
goto p
q:al=int32(*_u16(a,uint32(b)+96))
g=al
goto b
r:q=am
goto s
t:B=an
goto u
v:D=b+98
goto w
x:E=b+162
goto y
}
func Fn33973(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,N,u,O,v,w,P,Q,R,x,g,c,h,S,T,U int32
var i,V,y,z,d,A,B,e,C,j,b,W,D,X,E,Y int32
var F,Z,G,k,l,n,f,o,H,I,p,q,J,aa,K,r int32
var L,s int32
t=0
N=m.G0
u=N-80
m.G0=u
O= *_i32(a,uint32(l2))
if t<O{goto a
}
v= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+80)=v
w=Fn34278(m,v<<2)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
*_i32(a,uint32(l0)+76)=w
if w==0{goto e
}
Q= *_i32(a,uint32(l2))
if 0<Q{goto a
}
R= *_i32(a,uint32(l0)+76)
if R==0{goto a
}
x= *_i32(a,uint32(l0)+80)
if 0<x{goto f
}
d=x
g:if d<=0{goto h
}
A=d&3
B= *_i32(a,uint32(l0)+76)
e=0
if 4<=uint32(d){goto i
}
H=e
I=e
j:p=I
q=B+H<<2
J=A
k:aa= *_i32(a,uint32(q))
K= *_i32(a,uint32(aa)+72)
if p<K{goto l
}
r=p
m:L=J-1
if L!=0{p=r
q=q+4
J=L
goto k
}
s=r
b: *_i32(a,uint32(l0)+72)=s
a:m.G0=u+80
return
d:return
e: *_i32(a,uint32(l2))=7
goto a
f:g=0
c=t
n:h=0
if c<h{i=h
goto c
}
S= *_i32(a,uint32(l1)+4)
if S<=c{i=h
goto c
}
T= *_i32(a,uint32(l1)+12)
U= *_i32(a,uint32(T+c<<2))
i=U
c:V= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(V+g))=i
y=c+1
z= *_i32(a,uint32(l0)+80)
if y<z{g=g+4
c=y
goto n
}
d=z
goto g
h:s=0
goto b
i:C=e
j=e
b=B
o:W= *_i32(a,uint32(b+12))
D= *_i32(a,uint32(W)+72)
X= *_i32(a,uint32(b+8))
E= *_i32(a,uint32(X)+72)
Y= *_i32(a,uint32(b+4))
F= *_i32(a,uint32(Y)+72)
Z= *_i32(a,uint32(b))
G= *_i32(a,uint32(Z)+72)
if j<G{goto p
}
k=j
q:if k<F{goto r
}
l=k
s:if l<E{goto t
}
n=l
u:if n<D{goto v
}
f=n
w:o=C+4
if d&2147483644!=o{C=o
j=f
b=b+16
goto o
}
if A==0{s=f
goto b
}
H=o
I=f
goto j
p:k=G
goto q
r:l=F
goto s
t:n=E
goto u
v:f=D
goto w
l:r=K
goto m
}
func Fn34465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,q,b,g,i,j,r,k,l,s,n,t,c,o,u,p int32
var v,w,e,x,y,z,A,B,C,D,E,F,G,f,H,I int32
var J,K,L,h,N,O,P,Q,R int32
_,_=C,K
d=0
q=m.G0
b=q-80
m.G0=b
*_i32(a,uint32(l0)+12)=d
*_i32(a,uint32(l0)+8)=l4
*_i64(a,uint32(l0))=0
g=int32(*_i8(a,uint32(l4)))
if uint32((g-48)&255)<=9{goto d
}
l=g-65
if 25<uint32(l){c=d
goto a
}
s=int32(*_i8(a,uint32(l4)+1))
n=s-65
if 25<uint32(n){c=d
goto a
}
t=int32(*_u8(a,uint32(l4)+2))
if t!=0{c=d
goto a
}
c=l*26+n+1001
a:o=0
*_i32(a,uint32(l0)+24)=o
*_i32(a,uint32(l0)+20)=l5
*_i32(a,uint32(l0)+16)=c
u= *_i32(a,uint32(l6))
if o<u{goto c
}
p=0
*_i32(a,uint32(b)+76)=p
*_i32(a,uint32(b)+28)=40
*_u16(a,uint32(b)+32)=uint16(p)
*_i32(a,uint32(b)+24)=b+33
v=Fn34273(m,b+24,l1,l6)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
e=b+16
*_i32(a,uint32(e))=l2
if l2==0{goto e
}
x=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(e)+4)=x
f:y= *_i32(a,uint32(e))
z= *_i32(a,uint32(e)+4)
A=Fn34270(m,v,y,z,l6)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C=Fn34273(m,A,0,l6)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(b)+76)
F=Fn34273(m,b+24,l1,l6)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
f=b+8
*_i32(a,uint32(f))=l3
if l3==0{goto g
}
H=Fn37997(m,l3)
a=m.M
*_i32(a,uint32(f)+4)=H
h:I= *_i32(a,uint32(f))
J= *_i32(a,uint32(f)+4)
K=Fn34270(m,F,I,J,l6)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
h=Fn34266(m,b+24,l6)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(l0)+12)=h
O= *_i32(a,uint32(l6))
if O<=0{goto i
}
j:P=int32(*_u8(a,uint32(b)+32))
if P==0{goto c
}
Q= *_i32(a,uint32(b)+24)
Fn34280(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c:m.G0=b+80
return
d:i=int32(*_i8(a,uint32(l4)+1))
if uint32((i-58)&255)<246{c=d
goto a
}
j=int32(*_i8(a,uint32(l4)+2))
if uint32((j-58)&255)<246{c=d
goto a
}
r=int32(*_u8(a,uint32(l4)+3))
if r!=0{c=d
goto a
}
k=10
c=(g*k+i)*k+j-5327
goto a
b:return
e: *_i32(a,uint32(e)+4)=0
goto f
g: *_i32(a,uint32(f)+4)=0
goto h
i: *_i32(a,uint32(l0))=h
*_i32(a,uint32(l0)+4)=h+E
goto j
}
func Fn34933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,q,r,i,s,t,u,c,v,j,k,l,n,o,w,p int32
var d,e,b,f,g int32
h=0
if l3==h{goto e
}
q= *_i32(a,uint32(l3))
if 0<q{g=h
goto a
}
if 0<=l2{goto f
}
g: *_i32(a,uint32(l3))=1
return 0
e:return 0
a:return g
d:if uint32(l0)<=55295{goto h
}
if uint32(l0)<=65535{goto i
}
if 1114111<uint32(l0){c=6052
goto b
}
t=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[215])))
u=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+t<<1)+uint32(_consts[216])))
c=l0&31+u<<2
b:v=int32(*_u16(a,uint32(c<<1)+uint32(_consts[216])))
j= *_i32(a,uint32(v<<2)+uint32(_consts[217]))
k=1023
l=j&k
n=j&4095
if uint32(n)<=uint32(k){goto j
}
o=l<<1
if 3072<=uint32(n){goto k
}
p=o+26080496
l:d=p
e=l1
b=1
m:f=int32(*_i16(a,uint32(d)))
if b-1<l2{goto n
}
if 0<=f{goto c
}
*_i32(a,uint32(l3))=15
g=b
goto a
f:if l1!=0{goto d
}
if l2==0{goto d
}
goto g
h:r=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[216])))
c=l0&31+r<<2
goto b
i:if uint32(l0)<56320{goto o
}
i=0
p:s=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[216])))
c=l0&31+s<<2
goto b
o:i=640
goto p
j:if l2!=0{*_i32(a,uint32(l1))=l
return 1
}
*_i32(a,uint32(l3))=15
return 1
k:w=int32(*_u16(a,uint32(o)+uint32(_consts[218])))
p=w<<1+26080496
goto l
c:d=d+2
e=e+4
b=b+1
goto m
n: *_i32(a,uint32(e))=f&32767
if f<0{g=b
goto a
}
goto c
goto c
}
func Fn35301(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,u,i,j,k,v,f,l,e,n,w,x,o,p,y int32
var q,c,r,g,z,h,s,A,B,t,C,D,E int32
_=w
d=m.G0
b=d+ -64
m.G0=b
u= *_i32(a,uint32(l2))
if 0<u{goto e
}
j=0
*_i32(a,uint32(b)+60)=j
*_i32(a,uint32(b)+12)=40
*_u16(a,uint32(b)+16)=uint16(j)
*_i32(a,uint32(b)+8)=d+ -47
k= *_i32(a,uint32(l1)+4)
if k!=0{goto f
}
g:q=0
*_i32(a,uint32(l0)+52)=q
*_i32(a,uint32(l0)+4)=40
*_i32(a,uint32(l2))=1
*_u16(a,uint32(l0)+8)=uint16(q)
*_i32(a,uint32(l0))=l0+9
a:C=int32(*_u8(a,uint32(b)+16))
if C==0{goto b
}
D= *_i32(a,uint32(b)+8)
Fn34280(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
b:m.G0=b- -64
return
e:i=0
*_i32(a,uint32(l0)+52)=i
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(i)
*_i32(a,uint32(l0))=l0+9
goto b
h:t=0
*_i32(a,uint32(l0)+52)=t
*_i32(a,uint32(l0)+4)=40
*_i32(a,uint32(l2))=1
*_u16(a,uint32(l0)+8)=uint16(t)
*_i32(a,uint32(l0))=l0+9
goto a
i:c=d+ -56
r= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=r
g= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+4)=g
z=int32(*_u8(a,uint32(c)+8))
*_u8(a,uint32(l0)+8)=uint8(z)
h=d+ -47
if h==r{goto j
}
A=0
*_u8(a,uint32(c)+8)=uint8(A)
*_i32(a,uint32(c)+4)=40
*_i32(a,uint32(c))=h
d:B= *_i32(a,uint32(c)+52)
*_i32(a,uint32(l0)+52)=B
*_i32(a,uint32(c)+52)=0
goto a
f:v= *_i32(a,uint32(l1))
f=v
l=k
k:e=int32(*_i8(a,uint32(f)))
if base.B2i32(base.B2i32(uint32((e&223-65)&255)<26)==0)&base.B2i32(10<=uint32((e-48)&255))!=0{goto h
}
if uint32((e-65)&255)<26{goto l
}
n=e
m:w=Fn34273(m,d+-56,n,l2)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
o=1
p=l-o
if p!=0{f=f+o
l=p
goto k
}
y= *_i32(a,uint32(b)+60)
if y!=0{goto i
}
goto g
l:n=e|32
goto m
c:return
j:s=l0+9
*_i32(a,uint32(l0))=s
if g==0{goto d
}
base.MemoryCopy(m,s,h,g)
goto d
}
func Fn35358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,s,g,t,h,b,i,c,u,J,j,k,v,w,K,l int32
var x,L,y,z,A,N,d,B,C,n,e,o,p,D,O,P int32
var E,F,G,q,H,I,f int32
r= *_i32(a,uint32(l0)+20)
s=l2-r
g=s|s>>31
t=l3-r
if g<t{goto c
}
d:return
c:h= *_i32(a,uint32(l0))
b=g+1
i=g<<2+l1+8
e:c= *_i32(a,uint32(l0)+20)
u=l1+b<<2
J= *_i32(a,uint32(u))
j=b+1
k=i
v=J
w=j
f:K= *_i32(a,uint32(k))
l=K+v*37
x=w+1
if x<c+b{k=k+4
v=l
w=x
goto f
}
L= *_i32(a,uint32(l0)+12)
y=l<<(uint(L)%32)
z= *_i32(a,uint32(l0)+8)
A=1
N=base.I32_rem_u_s(l,z-A)
d=N+A
B= *_i32(a,uint32(h+d<<2))
if B==0{goto g
}
C= *_i32(a,uint32(l0)+16)
n=B
e=d
h:if n&(C^-1)!=y{goto a
}
if 0<c{goto i
}
if c==0{f=e
goto b
}
a:q=base.I32_rem_s(e+d,z)
H= *_i32(a,uint32(h+q<<2))
if H!=0{n=H
e=q
goto h
}
I=q
j:f=I^ -1
b:if f<0{goto k
}
l:if b<t{b=j
i=i+4
goto e
}
goto d
g:I=d
goto j
i:o=l1+n&C<<2-4
p=u
D=c+1
m:O= *_i32(a,uint32(o))
P= *_i32(a,uint32(p))
if O!=P{goto a
}
E=4
F=1
G=D-F
if F<G{o=o+E
p=p+E
D=G
goto m
}
f=e
goto b
k: *_i32(a,uint32(h+(f^-1)<<2))=int32(int64(j)|int64(y))
goto l
}
func Fn35359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,s,b,t,u,i,c,j,d,v,w,L,e,k,x,y int32
var N,l,z,O,A,B,C,P,f,D,E,n,g,o,p,F int32
var Q,R,G,H,I,q,J,K,h int32
r= *_i32(a,uint32(l0)+20)
s=l3-r+1
if s<l2{goto c
}
b=s
d:t=l4-r
if b<=t{goto e
}
f:return
c:b=l2
goto d
e:u=1
i= *_i32(a,uint32(l0))
c=b
j=b<<(uint(u)%32)+l1+2
g:d= *_i32(a,uint32(l0)+20)
v=1
w=l1+c<<(uint(v)%32)
L=int32(*_u16(a,uint32(w)))
e=c+v
k=j
x=L
y=e
h:N=int32(*_u16(a,uint32(k)))
l=N+x*37
z=y+1
if z<d+c{k=k+2
x=l
y=z
goto h
}
O= *_i32(a,uint32(l0)+12)
A=l<<(uint(O)%32)
B= *_i32(a,uint32(l0)+8)
C=1
P=base.I32_rem_u_s(l,B-C)
f=P+C
D= *_i32(a,uint32(i+f<<2))
if D==0{goto i
}
E= *_i32(a,uint32(l0)+16)
n=D
g=f
j:if n&(E^-1)!=A{goto a
}
if 0<d{goto k
}
if d==0{h=g
goto b
}
a:q=base.I32_rem_s(g+f,B)
J= *_i32(a,uint32(i+q<<2))
if J!=0{n=J
g=q
goto j
}
K=q
l:h=K^ -1
b:if h<0{goto m
}
n:if e!=t+u{c=e
j=j+2
goto g
}
goto f
i:K=f
goto l
k:o=l1+n&E<<1-2
p=w
F=d+1
o:Q=int32(*_u16(a,uint32(o)))
R=int32(*_u16(a,uint32(p)))
if Q!=R{goto a
}
G=2
H=1
I=F-H
if H<I{o=o+G
p=p+G
F=I
goto o
}
h=g
goto b
m: *_i32(a,uint32(i+(h^-1)<<2))=int32(int64(e)|int64(A))
goto n
}
func Fn35800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,j,k,l,d,r,s,g,t,n,u,v,f,w,x,y int32
var o,z,A,b,B,h,C,p,i,e int32
var c int64
q= *_i32(a,uint32(l2))
if 0<q{e=l0
goto a
}
if l0==0{goto e
}
s= *_i32(a,uint32(l0))
if s!=878368812{goto f
}
g= *_i32(a,uint32(l0)+4)
if g&4==0{f=g
goto d
}
t= *_i32(a,uint32(l0)+52)
n= *_i32(a,uint32(t)+48)
if n==0{f=g
goto d
}
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+4)
f=v
d: *_i32(a,uint32(l0)+4)=f& -5
w= *_i32(a,uint32(l0)+24)
if l1<=w{b=l0
goto c
}
if f&2!=0{goto g
}
h:o=Fn34278(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+56)=o
if o==0{goto i
}
*_i32(a,uint32(l0)+24)=l1
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=A|2
b=l0
c:B= *_i32(a,uint32(l2))
if 0<B{e=b
goto a
}
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+28)=c
h=0
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+44)=c
*_i64(a,uint32(b)+60)=c
*_i64(a,uint32(b)+68)=c
*_i64(a,uint32(b)+76)=c
*_i64(a,uint32(b)+84)=c
*_i64(a,uint32(b)+92)=c
*_i64(a,uint32(b)+100)=c
*_i32(a,uint32(b)+108)=h
C= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=C|4
p= *_i32(a,uint32(b)+56)
if p==h{e=b
goto a
}
i= *_i32(a,uint32(b)+24)
if i<=0{e=b
goto a
}
if i==0{e=b
goto a
}
base.MemoryFill(m,p,int32(0),i)
e=b
a:return e
e:j=0
if j<l1{goto j
}
k=j
k:l=k+112
d=Fn34278(m,l)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if d!=0{goto l
}
*_i32(a,uint32(l2))=7
return 0
j:k=l1
goto k
b:return 0
l:base.MemoryCopy(m,d,int32(26274944),int32(112))
*_i32(a,uint32(d)+4)=1
if l<=0{b=d
goto c
}
*_i32(a,uint32(d)+24)=l1
*_i32(a,uint32(d)+56)=d+112
b=d
goto c
f: *_i32(a,uint32(l2))=1
return l0
g:x= *_i32(a,uint32(l0)+56)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+24)=0
goto h
i: *_i32(a,uint32(l2))=7
return l0
}
func Fn36004(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aK,eT,ay,t,eU,bA,bB,h,v,bC,aL,b,ab,bD,bE,eV int32
var eW,eX,aM,bF,bG,bH,bI,bJ,bK,w,aN,bL,bM,eY,eZ,bN int32
var e0,aO,bO,bP,bQ,bR,bS,bT,az,bU,bV,bW,bX,e1,bY,aP int32
var e2,ac,x,aQ,bZ,b0,b1,b2,e3,b3,aR,e4,ad,y,aA,b4 int32
var i,b5,e5,aS,e6,e7,e8,e9,fa,fb,b6,aT,aB,aU,b7,b8 int32
var j,z,b9,aV,c,ae,ca,cb,fc,fd,fe,aW,cc,cd,ce,cf int32
var cg,ch,A,aX,ci,cj,ff,fg,ck,fh,aY,cl,cm,cn,co,cp int32
var cq,aC,cr,cs,ct,cu,fi,cv,aZ,fj,af,B,a0,cw,cx,cy int32
var cz,fk,cA,a1,fl,ag,C,aD,cB,ah,fm,cC,fn,ai,fo,u int32
var cD,cE,p,D,cF,aj,a2,d,ak,fp,cG,cH,fq,fr,fs,a3 int32
var cI,cJ,cK,cL,cM,cN,E,a4,cO,cP,ft,fu,cQ,fv,a5,cR int32
var cS,cT,cU,cV,cW,aE,cX,cY,cZ,c0,fw,c1,a6,fx,al,F int32
var c2,c3,c4,c5,fy,c6,a7,fz,G,H,c7,a8,r,fA,c8,c9 int32
var da,k,I,db,a9,e,am,dc,dd,fB,fC,fD,ba,de,df,dg int32
var dh,di,dj,J,bb,dk,dl,fE,fF,dm,fG,bc,dn,do,dp,dq int32
var dr,ds,aF,dt,du,dv,dw,fH,dx,bd,fI,an,K,be,dy,dz int32
var dA,dB,fJ,dC,bf,fK,L,N,dD,ao,bg,n,dE,bh,fL,fM int32
var fN,fO,fP,dF,O,fQ,ap,dG,bi,aG,dH,dI,fR,dJ,bj,fS int32
var fT,dK,dL,dM,fU,fV,dN,aq,P,dO,dP,q,Q,dQ,ar,bk int32
var f,as,fW,dR,dS,fX,fY,fZ,bl,dT,dU,dV,dW,dX,dY,R int32
var bm,dZ,d0,f0,f1,d1,f2,bn,d2,d3,d4,d5,d6,d7,aH,d8 int32
var d9,ea,eb,f3,ec,bo,f4,at,S,ed,ee,ef,eg,f5,eh,bp int32
var f6,T,U,ei,bq,s,f7,ej,ek,el,l,V,em,br,g,au int32
var en,eo,f8,f9,ga,bs,ep,eq,er,es,et,eu,W,bt,ev,ew int32
var gb,gc,ex,gd,bu,ey,ez,eA,eB,eC,eD,aI,eE,eF,eG,eH int32
var ge,eI,bv,gf,av,X,bw,eJ,eK,eL,eM,gg,eN,bx,gh,Y int32
var Z,eO,aw,by,o,eP,bz,gi,gj,gk,gl,gm,eQ,aa,gn,ax int32
var eR,eS,gp,aJ int32
aK=0
eT=m.G0
ay=eT-16
m.G0=ay
t=Fn36095(m,l0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if t==0{aJ=aK
goto v
}
bA=int32(*_u8(a,uint32(t)))
if bA!=0{goto aa
}
ab:aA=0
F:if aA==0{goto ac
}
b4=8
i=aA
ad:b5=b4+4
e5=int32(*_i8(a,uint32(i)))
if 0<=e5{goto ae
}
aS=i+1
e6=int32(*_i8(a,uint32(i)))
if 0<=e6{aT=aS
goto G
}
e7=int32(*_i8(a,uint32(aS)))
if-65<e7{aT=aS
goto G
}
e8=int32(*_i8(a,uint32(i)+2))
if-65<e8{aB=i+2
goto w
}
e9=int32(*_i8(a,uint32(i)+3))
if-65<e9{aB=i+3
goto w
}
fa=int32(*_i8(a,uint32(i)+4))
if-65<fa{aB=i+4
goto w
}
fb=int32(*_i8(a,uint32(i)+5))
if fb< -64{goto af
}
b6=i+5
ag:aT=b6
G:aB=aT
w:aU=aB
ah:b7=int32(*_u8(a,uint32(aU)))
if b7!=0{goto ai
}
aj:aD=0
H:if aD!=0{b4=b5
i=aD
goto ad
}
cB=b5
ak:ah=Fn36085(m,cB,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if ah==0{goto al
}
ai=ay+12
if ai==0{goto am
}
if t==0{goto an
}
u=t
ao:cD=int32(*_u8(a,uint32(u)))
if cD!=0{goto ap
}
c7=u
aq:a8=c7-u
I:r=a8+u
fA=int32(*_u8(a,uint32(r)))
if fA==0{goto ar
}
c9=int32(*_u8(a,uint32(r)))
if c9!=0{goto as
}
dD=r
at:ao=r
bg=dD-r
J:n=bg+ao
dE=int32(*_i8(a,uint32(n)))
if dE==0{goto au
}
bh=n+1
if 0<=dE{O=bh
goto b
}
fL=int32(*_i8(a,uint32(bh)))
if-65<fL{O=bh
goto b
}
fM=int32(*_i8(a,uint32(n)+2))
if-65<fM{goto av
}
fN=int32(*_i8(a,uint32(n)+3))
if-65<fN{goto aw
}
fO=int32(*_i8(a,uint32(n)+4))
if-65<fO{goto ax
}
fP=int32(*_i8(a,uint32(n)+5))
if fP< -64{goto ay
}
dF=n+5
az:O=dF
b:fQ=0
*_u8(a,uint32(n))=uint8(fQ)
*_i32(a,uint32(ai))=O
ap=ao
x:if ap!=0{goto aA
}
eR=aK
aB:eS=0
*_i32(a,uint32(ah+eR<<2))=eS
Fn36083(m,t,eS)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
aJ=ah
v:m.G0=ay+16
return aJ
a:return 0
aa:bB=int32(*_u8(a,uint32(l1)))
h=t
v=bA
aC:if bB!=0{goto aD
}
aE:aQ=h+1
if base.I32_extend8_s(v)<0{goto aF
}
aR=aQ
aG:e4=int32(*_u8(a,uint32(aR)))
ad=aR
y=e4
d:if y&255!=0{h=ad
v=y
goto aC
}
goto ab
aD:bC=h+1
aL=v&127
b=l1
ab=bB
aH:if 0<=base.I32_extend8_s(v){w=aL
goto e
}
bD=int32(*_i8(a,uint32(aL)+uint32(_consts[219])))
bE=(aL-126)&255
if 226<=uint32(bE){goto aI
}
if 196<=uint32(bE){goto K
}
w= -2147483648
e:aN=ab&127
if base.I32_extend8_s(ab)<0{goto aJ
}
if aN==w{goto aK
}
aP=b+1
aL:e2=int32(*_u8(a,uint32(aP)))
ac=aP
x=e2
f:if x&255!=0{b=ac
ab=x
goto aH
}
goto aE
K:eX=int32(*_u8(a,uint32(bD)+uint32(_consts[220])))
aM=bC
bF=bD-1
bG=v&eX
aM:bH=int32(*_u8(a,uint32(aM)))
if bH&192!=128{goto aN
}
bI=bH&63|bG<<6
bJ=1
bK=bF-bJ
if bK!=0{aM=aM+bJ
bF=bK
bG=bI
goto aM
}
w=bI
goto e
aI:eV=int32(*_u8(a,uint32(bC)))
eW=int32(*_u8(a,uint32(v&31)+uint32(_consts[221])))
if eV&eW!=0{goto K
}
w= -2147483648
goto e
aN:w= -2147483648
goto e
aO:bU=int32(*_i8(a,uint32(b)+1))
if-65<bU{goto aP
}
bV=int32(*_i8(a,uint32(b)+2))
if-65<bV{goto aQ
}
bW=int32(*_i8(a,uint32(b)+3))
if-65<bW{goto aR
}
bX=int32(*_i8(a,uint32(b)+4))
if-65<bX{goto aS
}
e1=int32(*_i8(a,uint32(b)+5))
if e1< -64{goto aT
}
bY=b+5
aU:aP=bY
goto aL
aJ:bL=int32(*_i8(a,uint32(aN)+uint32(_consts[219])))
bM=(aN-126)&255
if 226<=uint32(bM){goto aV
}
if 196<=uint32(bM){goto L
}
az= -2147483648
y:if az!=w{goto aO
}
aA=h
goto F
L:bN=1
e0=int32(*_u8(a,uint32(bL)+uint32(_consts[220])))
aO=b+bN
bO=ab&e0
bP=bL-bN
aW:bQ=int32(*_u8(a,uint32(aO)))
if bQ&192!=128{goto aX
}
bR=bQ&63|bO<<6
bS=1
bT=bP-bS
if bT!=0{aO=aO+bS
bO=bR
bP=bT
goto aW
}
az=bR
goto y
aV:eY=int32(*_u8(a,uint32(b)+1))
eZ=int32(*_u8(a,uint32(ab&31)+uint32(_consts[221])))
if eY&eZ!=0{goto L
}
az= -2147483648
goto y
aX:az= -2147483648
goto y
aK:aA=h
goto F
aP:ac=b+1
x=bU
goto f
aQ:ac=b+2
x=bV
goto f
aR:ac=b+3
x=bW
goto f
aS:ac=b+4
x=bX
goto f
aT:bY=b+6
goto aU
aF:bZ=int32(*_i8(a,uint32(aQ)))
if-65<bZ{ad=aQ
y=bZ
goto d
}
b0=int32(*_i8(a,uint32(h)+2))
if-65<b0{goto aY
}
b1=int32(*_i8(a,uint32(h)+3))
if-65<b1{goto aZ
}
b2=int32(*_i8(a,uint32(h)+4))
if-65<b2{goto a0
}
e3=int32(*_i8(a,uint32(h)+5))
if e3< -64{goto a1
}
b3=h+5
a2:aR=b3
goto aG
aY:ad=h+2
y=b0
goto d
aZ:ad=h+3
y=b1
goto d
a0:ad=h+4
y=b2
goto d
a1:b3=h+6
goto a2
ac:cB=8
goto ak
ae:aU=i+1
goto ah
af:b6=i+6
goto ag
ai:b8=int32(*_u8(a,uint32(l1)))
j=aU
z=b7
a3:if b8!=0{goto a4
}
a5:a0=j+1
if base.I32_extend8_s(z)<0{goto a6
}
a1=a0
a7:fl=int32(*_u8(a,uint32(a1)))
ag=a1
C=fl
g:if C&255!=0{j=ag
z=C
goto a3
}
goto aj
a4:b9=j+1
aV=z&127
c=l1
ae=b8
a8:if 0<=base.I32_extend8_s(z){A=aV
goto h
}
ca=int32(*_i8(a,uint32(aV)+uint32(_consts[219])))
cb=(aV-126)&255
if 226<=uint32(cb){goto a9
}
if 196<=uint32(cb){goto M
}
A= -2147483648
h:aX=ae&127
if base.I32_extend8_s(ae)<0{goto ba
}
if aX==A{goto bb
}
aZ=c+1
bc:fj=int32(*_u8(a,uint32(aZ)))
af=aZ
B=fj
i:if B&255!=0{c=af
ae=B
goto a8
}
goto a5
M:fe=int32(*_u8(a,uint32(ca)+uint32(_consts[220])))
aW=b9
cc=ca-1
cd=z&fe
bd:ce=int32(*_u8(a,uint32(aW)))
if ce&192!=128{goto be
}
cf=ce&63|cd<<6
cg=1
ch=cc-cg
if ch!=0{aW=aW+cg
cc=ch
cd=cf
goto bd
}
A=cf
goto h
a9:fc=int32(*_u8(a,uint32(b9)))
fd=int32(*_u8(a,uint32(z&31)+uint32(_consts[221])))
if fc&fd!=0{goto M
}
A= -2147483648
goto h
be:A= -2147483648
goto h
bf:cr=int32(*_i8(a,uint32(c)+1))
if-65<cr{goto bg
}
cs=int32(*_i8(a,uint32(c)+2))
if-65<cs{goto bh
}
ct=int32(*_i8(a,uint32(c)+3))
if-65<ct{goto bi
}
cu=int32(*_i8(a,uint32(c)+4))
if-65<cu{goto bj
}
fi=int32(*_i8(a,uint32(c)+5))
if fi< -64{goto bk
}
cv=c+5
bl:aZ=cv
goto bc
ba:ci=int32(*_i8(a,uint32(aX)+uint32(_consts[219])))
cj=(aX-126)&255
if 226<=uint32(cj){goto bm
}
if 196<=uint32(cj){goto N
}
aC= -2147483648
z:if aC!=A{goto bf
}
aD=j
goto H
N:ck=1
fh=int32(*_u8(a,uint32(ci)+uint32(_consts[220])))
aY=c+ck
cl=ae&fh
cm=ci-ck
bn:cn=int32(*_u8(a,uint32(aY)))
if cn&192!=128{goto bo
}
co=cn&63|cl<<6
cp=1
cq=cm-cp
if cq!=0{aY=aY+cp
cl=co
cm=cq
goto bn
}
aC=co
goto z
bm:ff=int32(*_u8(a,uint32(c)+1))
fg=int32(*_u8(a,uint32(ae&31)+uint32(_consts[221])))
if ff&fg!=0{goto N
}
aC= -2147483648
goto z
bo:aC= -2147483648
goto z
bb:aD=j
goto H
bg:af=c+1
B=cr
goto i
bh:af=c+2
B=cs
goto i
bi:af=c+3
B=ct
goto i
bj:af=c+4
B=cu
goto i
bk:cv=c+6
goto bl
a6:cw=int32(*_i8(a,uint32(a0)))
if-65<cw{ag=a0
C=cw
goto g
}
cx=int32(*_i8(a,uint32(j)+2))
if-65<cx{goto bp
}
cy=int32(*_i8(a,uint32(j)+3))
if-65<cy{goto bq
}
cz=int32(*_i8(a,uint32(j)+4))
if-65<cz{goto br
}
fk=int32(*_i8(a,uint32(j)+5))
if fk< -64{goto bs
}
cA=j+5
bt:a1=cA
goto a7
bp:ag=j+2
C=cx
goto g
bq:ag=j+3
C=cy
goto g
br:ag=j+4
C=cz
goto g
bs:cA=j+6
goto bt
al:cC=0
Fn36083(m,t,cC)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
aJ=cC
goto v
am:ap=0
goto x
an:fo= *_i32(a,uint32(ai))
u=fo
goto ao
ap:cE=int32(*_u8(a,uint32(l1)))
p=u
D=cD
bu:cF=0
if cE==cF{a8=cF
goto I
}
aj=p+1
a2=D&127
d=l1
ak=cE
bv:fp=base.B2i32(0<=base.I32_extend8_s(D))
if 0<=base.I32_extend8_s(D){E=a2
goto j
}
cG=int32(*_i8(a,uint32(a2)+uint32(_consts[219])))
cH=(a2-126)&255
if 226<=uint32(cH){goto bw
}
if 196<=uint32(cH){goto O
}
E= -2147483648
j:a4=ak&127
if base.I32_extend8_s(ak)<0{goto bx
}
if a4==E{goto P
}
a6=d+1
by:fx=int32(*_u8(a,uint32(a6)))
al=a6
F=fx
k:if F&255!=0{d=al
ak=F
goto bv
}
a8=p-u
goto I
bz:c7=G
goto aq
P:if fp==0{goto bA
}
a7=aj
bB:fz=int32(*_u8(a,uint32(a7)))
G=a7
H=fz
l:if H&255!=0{p=G
D=H
goto bu
}
goto bz
O:fs=int32(*_u8(a,uint32(cG)+uint32(_consts[220])))
a3=aj
cI=cG-1
cJ=D&fs
bC:cK=int32(*_u8(a,uint32(a3)))
if cK&192!=128{goto bD
}
cL=cK&63|cJ<<6
cM=1
cN=cI-cM
if cN!=0{a3=a3+cM
cI=cN
cJ=cL
goto bC
}
E=cL
goto j
bw:fq=int32(*_u8(a,uint32(aj)))
fr=int32(*_u8(a,uint32(D&31)+uint32(_consts[221])))
if fq&fr!=0{goto O
}
E= -2147483648
goto j
bD:E= -2147483648
goto j
bE:cY=int32(*_i8(a,uint32(d)+2))
if-65<cY{goto bF
}
cZ=int32(*_i8(a,uint32(d)+3))
if-65<cZ{goto bG
}
c0=int32(*_i8(a,uint32(d)+4))
if-65<c0{goto bH
}
fw=int32(*_i8(a,uint32(d)+5))
if fw< -64{goto bI
}
c1=d+5
bJ:a6=c1
goto by
bx:cO=int32(*_i8(a,uint32(a4)+uint32(_consts[219])))
cP=(a4-126)&255
if 226<=uint32(cP){goto bK
}
if 196<=uint32(cP){goto Q
}
aE= -2147483648
A:if aE==E{goto P
}
cX=int32(*_i8(a,uint32(d)+1))
if cX<= -65{goto bE
}
al=d+1
F=cX
goto k
Q:cQ=1
fv=int32(*_u8(a,uint32(cO)+uint32(_consts[220])))
a5=d+cQ
cR=ak&fv
cS=cO-cQ
bL:cT=int32(*_u8(a,uint32(a5)))
if cT&192!=128{goto bM
}
cU=cT&63|cR<<6
cV=1
cW=cS-cV
if cW!=0{a5=a5+cV
cR=cU
cS=cW
goto bL
}
aE=cU
goto A
bK:ft=int32(*_u8(a,uint32(d)+1))
fu=int32(*_u8(a,uint32(ak&31)+uint32(_consts[221])))
if ft&fu!=0{goto Q
}
aE= -2147483648
goto A
bM:aE= -2147483648
goto A
bF:al=d+2
F=cY
goto k
bG:al=d+3
F=cZ
goto k
bH:al=d+4
F=c0
goto k
bI:c1=d+6
goto bJ
bA:c2=int32(*_i8(a,uint32(aj)))
if-65<c2{G=aj
H=c2
goto l
}
c3=int32(*_i8(a,uint32(p)+2))
if-65<c3{goto bN
}
c4=int32(*_i8(a,uint32(p)+3))
if-65<c4{goto bO
}
c5=int32(*_i8(a,uint32(p)+4))
if-65<c5{goto bP
}
fy=int32(*_i8(a,uint32(p)+5))
if fy< -64{goto bQ
}
c6=p+5
bR:a7=c6
goto bB
bN:G=p+2
H=c3
goto l
bO:G=p+3
H=c4
goto l
bP:G=p+4
H=c5
goto l
bQ:c6=p+6
goto bR
ar:c8=0
*_i32(a,uint32(ai))=c8
ap=c8
goto x
as:da=int32(*_u8(a,uint32(l1)))
k=r
I=c9
bS:if da!=0{goto bT
}
bU:be=k+1
if base.I32_extend8_s(I)<0{goto bV
}
bf=be
bW:fK=int32(*_u8(a,uint32(bf)))
L=bf
N=fK
m:if N&255!=0{k=L
I=N
goto bS
}
dD=L
goto at
bT:db=k+1
a9=I&127
e=l1
am=da
bX:if 0<=base.I32_extend8_s(I){J=a9
goto n
}
dc=int32(*_i8(a,uint32(a9)+uint32(_consts[219])))
dd=(a9-126)&255
if 226<=uint32(dd){goto bY
}
if 196<=uint32(dd){goto R
}
J= -2147483648
n:bb=am&127
if base.I32_extend8_s(am)<0{goto bZ
}
if bb==J{ao=r
bg=k-r
goto J
}
bd=e+1
b0:fI=int32(*_u8(a,uint32(bd)))
an=bd
K=fI
o:if K&255!=0{e=an
am=K
goto bX
}
goto bU
R:fD=int32(*_u8(a,uint32(dc)+uint32(_consts[220])))
ba=db
de=dc-1
df=I&fD
b1:dg=int32(*_u8(a,uint32(ba)))
if dg&192!=128{goto b2
}
dh=dg&63|df<<6
di=1
dj=de-di
if dj!=0{ba=ba+di
de=dj
df=dh
goto b1
}
J=dh
goto n
bY:fB=int32(*_u8(a,uint32(db)))
fC=int32(*_u8(a,uint32(I&31)+uint32(_consts[221])))
if fB&fC!=0{goto R
}
J= -2147483648
goto n
b2:J= -2147483648
goto n
b3:dt=int32(*_i8(a,uint32(e)+1))
if-65<dt{goto b4
}
du=int32(*_i8(a,uint32(e)+2))
if-65<du{goto b5
}
dv=int32(*_i8(a,uint32(e)+3))
if-65<dv{goto b6
}
dw=int32(*_i8(a,uint32(e)+4))
if-65<dw{goto b7
}
fH=int32(*_i8(a,uint32(e)+5))
if fH< -64{goto b8
}
dx=e+5
b9:bd=dx
goto b0
bZ:dk=int32(*_i8(a,uint32(bb)+uint32(_consts[219])))
dl=(bb-126)&255
if 226<=uint32(dl){goto ca
}
if 196<=uint32(dl){goto S
}
aF= -2147483648
B:if aF!=J{goto b3
}
ao=r
bg=k-r
goto J
S:dm=1
fG=int32(*_u8(a,uint32(dk)+uint32(_consts[220])))
bc=e+dm
dn=am&fG
do=dk-dm
cb:dp=int32(*_u8(a,uint32(bc)))
if dp&192!=128{goto cc
}
dq=dp&63|dn<<6
dr=1
ds=do-dr
if ds!=0{bc=bc+dr
dn=dq
do=ds
goto cb
}
aF=dq
goto B
ca:fE=int32(*_u8(a,uint32(e)+1))
fF=int32(*_u8(a,uint32(am&31)+uint32(_consts[221])))
if fE&fF!=0{goto S
}
aF= -2147483648
goto B
cc:aF= -2147483648
goto B
b4:an=e+1
K=dt
goto o
b5:an=e+2
K=du
goto o
b6:an=e+3
K=dv
goto o
b7:an=e+4
K=dw
goto o
b8:dx=e+6
goto b9
bV:dy=int32(*_i8(a,uint32(be)))
if-65<dy{L=be
N=dy
goto m
}
dz=int32(*_i8(a,uint32(k)+2))
if-65<dz{goto cd
}
dA=int32(*_i8(a,uint32(k)+3))
if-65<dA{goto ce
}
dB=int32(*_i8(a,uint32(k)+4))
if-65<dB{goto cf
}
fJ=int32(*_i8(a,uint32(k)+5))
if fJ< -64{goto cg
}
dC=k+5
ch:bf=dC
goto bW
cd:L=k+2
N=dz
goto m
ce:L=k+3
N=dA
goto m
cf:L=k+4
N=dB
goto m
cg:dC=k+6
goto ch
au: *_i32(a,uint32(ai))=n
ap=ao
goto x
av:O=n+2
goto b
aw:O=n+3
goto b
ax:O=n+4
goto b
ay:dF=n+6
goto az
aA:dG=ap
bi=ah-4
aG=aK
ci:dH=bi+4
dI=Fn36095(m,dG)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
*_i32(a,uint32(dH))=dI
if dI==0{goto cj
}
dN=aG+1
aq=ay+12
if aq==0{goto ck
}
P= *_i32(a,uint32(aq))
dO=int32(*_u8(a,uint32(P)))
if dO!=0{goto cl
}
ei=P
cm:bq=ei-P
T:s=bq+P
f7=int32(*_u8(a,uint32(s)))
if f7==0{goto cn
}
ek=int32(*_u8(a,uint32(s)))
if ek!=0{goto co
}
eO=s
cp:aw=s
by=eO-s
U:o=by+aw
eP=int32(*_i8(a,uint32(o)))
if eP==0{goto cq
}
bz=o+1
if 0<=eP{aa=bz
goto c
}
gi=int32(*_i8(a,uint32(bz)))
if-65<gi{aa=bz
goto c
}
gj=int32(*_i8(a,uint32(o)+2))
if-65<gj{goto cr
}
gk=int32(*_i8(a,uint32(o)+3))
if-65<gk{goto cs
}
gl=int32(*_i8(a,uint32(o)+4))
if-65<gl{goto ct
}
gm=int32(*_i8(a,uint32(o)+5))
if gm< -64{goto cu
}
eQ=o+5
cv:aa=eQ
c:gn=0
*_u8(a,uint32(o))=uint8(gn)
*_i32(a,uint32(aq))=aa
ax=aw
C:if ax!=0{dG=ax
bi=dH
aG=dN
goto ci
}
eR=dN
goto aB
cj:if aG!=0{goto cw
}
cx:dM=0
Fn36083(m,ah,dM)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
Fn36083(m,t,0)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
aJ=dM
goto v
cw:dJ=aG+1
bj=bi
cy:fS= *_i32(a,uint32(bj))
Fn36083(m,fS,0)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
dK=1
dL=dJ-dK
if dK<dL{dJ=dL
bj=bj-4
goto cy
}
goto cx
ck:ax=0
goto C
cl:dP=int32(*_u8(a,uint32(l1)))
q=P
Q=dO
cz:dQ=0
if dP==dQ{bq=dQ
goto T
}
ar=q+1
bk=Q&127
f=l1
as=dP
cA:fW=base.B2i32(0<=base.I32_extend8_s(Q))
if 0<=base.I32_extend8_s(Q){R=bk
goto p
}
dR=int32(*_i8(a,uint32(bk)+uint32(_consts[219])))
dS=(bk-126)&255
if 226<=uint32(dS){goto cB
}
if 196<=uint32(dS){goto V
}
R= -2147483648
p:bm=as&127
if base.I32_extend8_s(as)<0{goto cC
}
if bm==R{goto W
}
bo=f+1
cD:f4=int32(*_u8(a,uint32(bo)))
at=bo
S=f4
q:if S&255!=0{f=at
as=S
goto cA
}
bq=q-P
goto T
cE:ei=T
goto cm
W:if fW==0{goto cF
}
bp=ar
cG:f6=int32(*_u8(a,uint32(bp)))
T=bp
U=f6
r:if U&255!=0{q=T
Q=U
goto cz
}
goto cE
V:fZ=int32(*_u8(a,uint32(dR)+uint32(_consts[220])))
bl=ar
dT=dR-1
dU=Q&fZ
cH:dV=int32(*_u8(a,uint32(bl)))
if dV&192!=128{goto cI
}
dW=dV&63|dU<<6
dX=1
dY=dT-dX
if dY!=0{bl=bl+dX
dT=dY
dU=dW
goto cH
}
R=dW
goto p
cB:fX=int32(*_u8(a,uint32(ar)))
fY=int32(*_u8(a,uint32(Q&31)+uint32(_consts[221])))
if fX&fY!=0{goto V
}
R= -2147483648
goto p
cI:R= -2147483648
goto p
cJ:d9=int32(*_i8(a,uint32(f)+2))
if-65<d9{goto cK
}
ea=int32(*_i8(a,uint32(f)+3))
if-65<ea{goto cL
}
eb=int32(*_i8(a,uint32(f)+4))
if-65<eb{goto cM
}
f3=int32(*_i8(a,uint32(f)+5))
if f3< -64{goto cN
}
ec=f+5
cO:bo=ec
goto cD
cC:dZ=int32(*_i8(a,uint32(bm)+uint32(_consts[219])))
d0=(bm-126)&255
if 226<=uint32(d0){goto cP
}
if 196<=uint32(d0){goto X
}
aH= -2147483648
D:if aH==R{goto W
}
d8=int32(*_i8(a,uint32(f)+1))
if d8<= -65{goto cJ
}
at=f+1
S=d8
goto q
X:d1=1
f2=int32(*_u8(a,uint32(dZ)+uint32(_consts[220])))
bn=f+d1
d2=as&f2
d3=dZ-d1
cQ:d4=int32(*_u8(a,uint32(bn)))
if d4&192!=128{goto cR
}
d5=d4&63|d2<<6
d6=1
d7=d3-d6
if d7!=0{bn=bn+d6
d2=d5
d3=d7
goto cQ
}
aH=d5
goto D
cP:f0=int32(*_u8(a,uint32(f)+1))
f1=int32(*_u8(a,uint32(as&31)+uint32(_consts[221])))
if f0&f1!=0{goto X
}
aH= -2147483648
goto D
cR:aH= -2147483648
goto D
cK:at=f+2
S=d9
goto q
cL:at=f+3
S=ea
goto q
cM:at=f+4
S=eb
goto q
cN:ec=f+6
goto cO
cF:ed=int32(*_i8(a,uint32(ar)))
if-65<ed{T=ar
U=ed
goto r
}
ee=int32(*_i8(a,uint32(q)+2))
if-65<ee{goto cS
}
ef=int32(*_i8(a,uint32(q)+3))
if-65<ef{goto cT
}
eg=int32(*_i8(a,uint32(q)+4))
if-65<eg{goto cU
}
f5=int32(*_i8(a,uint32(q)+5))
if f5< -64{goto cV
}
eh=q+5
cW:bp=eh
goto cG
cS:T=q+2
U=ee
goto r
cT:T=q+3
U=ef
goto r
cU:T=q+4
U=eg
goto r
cV:eh=q+6
goto cW
cn:ej=0
*_i32(a,uint32(aq))=ej
ax=ej
goto C
co:el=int32(*_u8(a,uint32(l1)))
l=s
V=ek
cX:if el!=0{goto cY
}
cZ:bw=l+1
if base.I32_extend8_s(V)<0{goto c0
}
bx=bw
c1:gh=int32(*_u8(a,uint32(bx)))
Y=bx
Z=gh
s:if Z&255!=0{l=Y
V=Z
goto cX
}
eO=Y
goto cp
cY:em=l+1
br=V&127
g=l1
au=el
c2:if 0<=base.I32_extend8_s(V){W=br
goto t
}
en=int32(*_i8(a,uint32(br)+uint32(_consts[219])))
eo=(br-126)&255
if 226<=uint32(eo){goto c3
}
if 196<=uint32(eo){goto Y
}
W= -2147483648
t:bt=au&127
if base.I32_extend8_s(au)<0{goto c4
}
if bt==W{aw=s
by=l-s
goto U
}
bv=g+1
c5:gf=int32(*_u8(a,uint32(bv)))
av=bv
X=gf
u:if X&255!=0{g=av
au=X
goto c2
}
goto cZ
Y:ga=int32(*_u8(a,uint32(en)+uint32(_consts[220])))
bs=em
ep=en-1
eq=V&ga
c6:er=int32(*_u8(a,uint32(bs)))
if er&192!=128{goto c7
}
es=er&63|eq<<6
et=1
eu=ep-et
if eu!=0{bs=bs+et
ep=eu
eq=es
goto c6
}
W=es
goto t
c3:f8=int32(*_u8(a,uint32(em)))
f9=int32(*_u8(a,uint32(V&31)+uint32(_consts[221])))
if f8&f9!=0{goto Y
}
W= -2147483648
goto t
c7:W= -2147483648
goto t
c8:eE=int32(*_i8(a,uint32(g)+1))
if-65<eE{goto c9
}
eF=int32(*_i8(a,uint32(g)+2))
if-65<eF{goto da
}
eG=int32(*_i8(a,uint32(g)+3))
if-65<eG{goto db
}
eH=int32(*_i8(a,uint32(g)+4))
if-65<eH{goto dc
}
ge=int32(*_i8(a,uint32(g)+5))
if ge< -64{goto dd
}
eI=g+5
de:bv=eI
goto c5
c4:ev=int32(*_i8(a,uint32(bt)+uint32(_consts[219])))
ew=(bt-126)&255
if 226<=uint32(ew){goto df
}
if 196<=uint32(ew){goto Z
}
aI= -2147483648
E:if aI!=W{goto c8
}
aw=s
by=l-s
goto U
Z:ex=1
gd=int32(*_u8(a,uint32(ev)+uint32(_consts[220])))
bu=g+ex
ey=au&gd
ez=ev-ex
dg:eA=int32(*_u8(a,uint32(bu)))
if eA&192!=128{goto dh
}
eB=eA&63|ey<<6
eC=1
eD=ez-eC
if eD!=0{bu=bu+eC
ey=eB
ez=eD
goto dg
}
aI=eB
goto E
df:gb=int32(*_u8(a,uint32(g)+1))
gc=int32(*_u8(a,uint32(au&31)+uint32(_consts[221])))
if gb&gc!=0{goto Z
}
aI= -2147483648
goto E
dh:aI= -2147483648
goto E
c9:av=g+1
X=eE
goto u
da:av=g+2
X=eF
goto u
db:av=g+3
X=eG
goto u
dc:av=g+4
X=eH
goto u
dd:eI=g+6
goto de
c0:eJ=int32(*_i8(a,uint32(bw)))
if-65<eJ{Y=bw
Z=eJ
goto s
}
eK=int32(*_i8(a,uint32(l)+2))
if-65<eK{goto di
}
eL=int32(*_i8(a,uint32(l)+3))
if-65<eL{goto dj
}
eM=int32(*_i8(a,uint32(l)+4))
if-65<eM{goto dk
}
gg=int32(*_i8(a,uint32(l)+5))
if gg< -64{goto dl
}
eN=l+5
dm:bx=eN
goto c1
di:Y=l+2
Z=eK
goto s
dj:Y=l+3
Z=eL
goto s
dk:Y=l+4
Z=eM
goto s
dl:eN=l+6
goto dm
cq: *_i32(a,uint32(aq))=o
ax=aw
goto C
cr:aa=o+2
goto c
cs:aa=o+3
goto c
ct:aa=o+4
goto c
cu:eQ=o+6
goto cv
}
func Fn36193(m*base.Module,l0 int32,l1 int32){a:=m.M
var aG,aH,aI,c,g,aJ,V,r,aK,aL,aM,aN,d,h,aO,W int32
var s,aP,X,aQ,aR,aS,aT,t,aU,aV,u,Y,Z,aa,v,ab int32
var w,aW,n,aX,aY,ac,aZ,a0,x,a1,a2,ad,a3,a4,a5,a6 int32
var a7,l,k,b,a8,ae,y,a9,af,ag,z,ah,A,ba,B,bb int32
var bc,ai,bd,be,bf,aj,ak,bg,bh,bi,bj,C,al,am,bk,bl int32
var bm,bn,bo,bp,bq,D,br,bs,E,bt,bu,bv,e,i,bw,an int32
var F,bx,ao,by,bz,bA,bB,G,bC,bD,H,ap,aq,ar,I,as int32
var J,bE,o,bF,bG,at,bH,bI,K,bJ,bK,au,bL,bM,bN,f int32
var j,bO,av,L,bP,aw,bQ,bR,bS,bT,N,bU,bV,O,ax,ay int32
var az,P,aA,Q,bW,p,bX,bY,aB,bZ,b0,R,b1,b2,aC,aD int32
var S,aE,T,b3,q,b4,b5,aF,b6,b7,U,b8,b9 int32
aG=m.G0
aH=m.G4
if aG-aH<65536{goto v
}
aI=m.G0
m.G0=aI-32
c=l0
g=l1
f:aJ= *_i32(a,uint32(c))
switch aJ-4{case 0:goto w
case 1:goto x
case 2:goto y
case 3:V=g
goto p
case 4:goto z
case 5:goto A
default:}
a:b9=m.G0
m.G0=b9+32
return
v:base.Wasm_trap_unreachable()
for{}
k:b8= *_i32(a,uint32(c)+12)
c=b8
g=U
goto f
y:aF= *_i32(a,uint32(c)+16)
if base.I32_popcnt(aF)!=1{goto a
}
switch base.I32_ctz(aF){case 0,2:goto B
case 1,3:goto C
default:goto a
}
w:aD=g|4
S= *_i32(a,uint32(c)+20)
if 1<S{goto D
}
aE=g
E:if S== -1{goto F
}
T=aE
G:b3= *_i32(a,uint32(c)+16)
if b3==S{goto H
}
q=T|8
I:if uint32(q)<256{U=q
goto k
}
b4= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=b4|134217728
b5= *_i32(a,uint32(c)+12)
c=b5
g=q
goto f
x:bp= *_i32(a,uint32(c)+16)
switch bp{case 0:goto J
case 1,2:U=g
goto k
case 3:goto K
default:goto a
}
A:if 256<=uint32(g){goto L
}
M:if g&4!=0{goto N
}
O:a5=m.G0
a6=m.G4
if a5-a6<65536{goto P
}
a7=m.G0
m.G0=a7-32
l=c
k=g
j:b=l
q:a8= *_i32(a,uint32(b))
switch a8-4{case 0:goto Q
case 1:goto R
case 2:goto S
case 3:ae=k
goto r
case 4:goto T
case 5:goto U
default:}
b:bo=m.G0
m.G0=bo+32
goto a
p:r=c
V:aK= *_i32(a,uint32(r)+12)
aL=m.G0
aM=m.G4
if aL-aM<65536{goto W
}
aN=m.G0
m.G0=aN-32
d=aK
h=V
g:aO= *_i32(a,uint32(d))
switch aO-4{case 0:goto X
case 1:goto Y
case 2:goto Z
case 3:W=h
goto s
case 4:goto aa
case 5:goto ab
default:}
c:a2=m.G0
m.G0=a2+32
ad= *_i32(a,uint32(r)+16)
if ad!=0{r=ad
goto V
}
goto a
z:V=g|1
goto p
W:base.Wasm_trap_unreachable()
for{}
l:a1= *_i32(a,uint32(d)+12)
d=a1
h=x
goto g
Z:ac= *_i32(a,uint32(d)+16)
if base.I32_popcnt(ac)!=1{goto c
}
switch base.I32_ctz(ac){case 0,2:goto ac
case 1,3:goto ad
default:goto c
}
X:aa=h|4
v= *_i32(a,uint32(d)+20)
if 1<v{goto ae
}
ab=h
af:if v== -1{goto ag
}
w=ab
ah:aW= *_i32(a,uint32(d)+16)
if aW==v{goto ai
}
n=w|8
aj:if uint32(n)<256{x=n
goto l
}
aX= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aX|134217728
aY= *_i32(a,uint32(d)+12)
d=aY
h=n
goto g
Y:aS= *_i32(a,uint32(d)+16)
switch aS{case 0:goto ak
case 1,2:x=h
goto l
case 3:goto al
default:goto c
}
ab:if 256<=uint32(h){goto am
}
an:if h&4!=0{goto ao
}
ap:Fn36209(m,d,h)
a=m.M
goto c
s:s=d
aq:aP= *_i32(a,uint32(s)+12)
Fn36193(m,aP,W)
a=m.M
X= *_i32(a,uint32(s)+16)
if X!=0{s=X
goto aq
}
goto c
aa:W=h|1
goto s
am:aQ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aQ|134217728
goto an
ao:aR= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aR|1024
goto ap
al:aV= *_i32(a,uint32(d)+12)
u=h|1
Fn36193(m,aV,u)
a=m.M
Y= *_i32(a,uint32(d)+20)
if Y!=0{goto ar
}
as:Z= *_i32(a,uint32(d)+24)
if Z!=0{d=Z
h=u
goto g
}
goto c
ak:aT= *_i32(a,uint32(d)+28)
if 1<aT{goto at
}
t=h
au:aU= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+32)=t|aU
x=t
goto l
at:t=h|32
goto au
ar:Fn36193(m,Y,u)
a=m.M
goto as
ae:ab=aa
goto af
ag:w=aa
goto ah
ai:n=w
goto aj
ac:a0= *_i32(a,uint32(d)+12)
d=a0
h=h|256
goto g
ad:aZ= *_i32(a,uint32(d)+12)
d=aZ
h=h|258
goto g
L:a3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a3|134217728
goto M
N:a4= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a4|1024
goto O
P:base.Wasm_trap_unreachable()
for{}
m:bn= *_i32(a,uint32(b)+12)
b=bn
goto q
U:if 256<=uint32(k){goto av
}
aw:if k&4==0{goto m
}
bl= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bl|1024
bm= *_i32(a,uint32(b)+12)
b=bm
goto q
R:bf= *_i32(a,uint32(b)+16)
switch bf{case 0:goto ax
default:goto m
case 3:goto ay
}
S:ai= *_i32(a,uint32(b)+16)
if base.I32_popcnt(ai)!=1{goto b
}
switch base.I32_ctz(ai){case 0,2:goto az
case 1,3:goto aA
default:goto b
}
Q:ag=k|4
z= *_i32(a,uint32(b)+20)
if 1<z{goto aB
}
ah=k
aC:if z== -1{goto aD
}
A=ah
aE:ba= *_i32(a,uint32(b)+16)
if ba==z{goto aF
}
B=A|8
aG:if 256<=uint32(B){goto aH
}
aI:bc= *_i32(a,uint32(b)+12)
l=bc
k=B
goto j
r:y=b
aJ:a9= *_i32(a,uint32(y)+12)
Fn36209(m,a9,ae)
a=m.M
af= *_i32(a,uint32(y)+16)
if af!=0{y=af
goto aJ
}
goto b
T:ae=k|1
goto r
aB:ah=ag
goto aC
aD:A=ag
goto aE
aF:B=A
goto aG
aH:bb= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bb|134217728
goto aI
az:be= *_i32(a,uint32(b)+12)
l=be
k=k|256
goto j
aA:bd= *_i32(a,uint32(b)+12)
l=bd
k=k|258
goto j
ay:bj= *_i32(a,uint32(b)+12)
C=k|1
Fn36209(m,bj,C)
a=m.M
al= *_i32(a,uint32(b)+20)
if al!=0{goto aK
}
aL:am= *_i32(a,uint32(b)+24)
if am!=0{l=am
k=C
goto j
}
goto b
ax:aj= *_i32(a,uint32(b)+4)
if aj&8==0{*_i32(a,uint32(b)+4)=aj|8
bg= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=bg|k
bh= *_i32(a,uint32(b)+12)
Fn36209(m,bh,k)
a=m.M
bi= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bi& -9
goto b
}
ak= *_i32(a,uint32(b)+32)
if k&(ak^-1)==0{goto b
}
*_i32(a,uint32(b)+32)=k|ak
goto m
aK:Fn36209(m,al,C)
a=m.M
goto aL
av:bk= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bk|134217728
goto aw
K:bs= *_i32(a,uint32(c)+12)
E=g|1
bt=m.G0
bu=m.G4
if bt-bu<65536{goto aM
}
bv=m.G0
m.G0=bv-32
e=bs
i=E
h:bw= *_i32(a,uint32(e))
switch bw-4{case 0:goto aN
case 1:goto aO
case 2:goto aP
case 3:an=i
goto t
case 4:goto aQ
case 5:goto aR
default:}
d:bK=m.G0
m.G0=bK+32
au= *_i32(a,uint32(c)+20)
if au!=0{goto aS
}
aT:aC= *_i32(a,uint32(c)+24)
if aC!=0{c=aC
g=E
goto f
}
goto a
J:bq= *_i32(a,uint32(c)+28)
if 1<bq{goto aU
}
D=g
aV:br= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=D|br
U=D
goto k
aU:D=g|32
goto aV
aM:base.Wasm_trap_unreachable()
for{}
n:bJ= *_i32(a,uint32(e)+12)
e=bJ
i=K
goto h
aP:at= *_i32(a,uint32(e)+16)
if base.I32_popcnt(at)!=1{goto d
}
switch base.I32_ctz(at){case 0,2:goto aW
case 1,3:goto aX
default:goto d
}
aN:ar=i|4
I= *_i32(a,uint32(e)+20)
if 1<I{goto aY
}
as=i
aZ:if I== -1{goto a0
}
J=as
a1:bE= *_i32(a,uint32(e)+16)
if bE==I{goto a2
}
o=J|8
a3:if uint32(o)<256{K=o
goto n
}
bF= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bF|134217728
bG= *_i32(a,uint32(e)+12)
e=bG
i=o
goto h
aO:bA= *_i32(a,uint32(e)+16)
switch bA{case 0:goto a4
case 1,2:K=i
goto n
case 3:goto a5
default:goto d
}
aR:if 256<=uint32(i){goto a6
}
a7:if i&4!=0{goto a8
}
a9:Fn36209(m,e,i)
a=m.M
goto d
t:F=e
ba:bx= *_i32(a,uint32(F)+12)
Fn36193(m,bx,an)
a=m.M
ao= *_i32(a,uint32(F)+16)
if ao!=0{F=ao
goto ba
}
goto d
aQ:an=i|1
goto t
a6:by= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=by|134217728
goto a7
a8:bz= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bz|1024
goto a9
a5:bD= *_i32(a,uint32(e)+12)
H=i|1
Fn36193(m,bD,H)
a=m.M
ap= *_i32(a,uint32(e)+20)
if ap!=0{goto bb
}
bc:aq= *_i32(a,uint32(e)+24)
if aq!=0{e=aq
i=H
goto h
}
goto d
a4:bB= *_i32(a,uint32(e)+28)
if 1<bB{goto bd
}
G=i
be:bC= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=G|bC
K=G
goto n
bd:G=i|32
goto be
bb:Fn36193(m,ap,H)
a=m.M
goto bc
aY:as=ar
goto aZ
a0:J=ar
goto a1
a2:o=J
goto a3
aW:bI= *_i32(a,uint32(e)+12)
e=bI
i=i|256
goto h
aX:bH= *_i32(a,uint32(e)+12)
e=bH
i=i|258
goto h
aS:bL=m.G0
bM=m.G4
if bL-bM<65536{goto bf
}
bN=m.G0
m.G0=bN-32
f=au
j=E
i:bO= *_i32(a,uint32(f))
switch bO-4{case 0:goto bg
case 1:goto bh
case 2:goto bi
case 3:av=j
goto u
case 4:goto bj
case 5:goto bk
default:}
e:b2=m.G0
m.G0=b2+32
goto aT
bf:base.Wasm_trap_unreachable()
for{}
o:b1= *_i32(a,uint32(f)+12)
f=b1
j=R
goto i
bi:aB= *_i32(a,uint32(f)+16)
if base.I32_popcnt(aB)!=1{goto e
}
switch base.I32_ctz(aB){case 0,2:goto bl
case 1,3:goto bm
default:goto e
}
bg:az=j|4
P= *_i32(a,uint32(f)+20)
if 1<P{goto bn
}
aA=j
bo:if P== -1{goto bp
}
Q=aA
bq:bW= *_i32(a,uint32(f)+16)
if bW==P{goto br
}
p=Q|8
bs:if uint32(p)<256{R=p
goto o
}
bX= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bX|134217728
bY= *_i32(a,uint32(f)+12)
f=bY
j=p
goto i
bh:bS= *_i32(a,uint32(f)+16)
switch bS{case 0:goto bt
case 1,2:R=j
goto o
case 3:goto bu
default:goto e
}
bk:if 256<=uint32(j){goto bv
}
bw:if j&4!=0{goto bx
}
by:Fn36209(m,f,j)
a=m.M
goto e
u:L=f
bz:bP= *_i32(a,uint32(L)+12)
Fn36193(m,bP,av)
a=m.M
aw= *_i32(a,uint32(L)+16)
if aw!=0{L=aw
goto bz
}
goto e
bj:av=j|1
goto u
bv:bQ= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bQ|134217728
goto bw
bx:bR= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bR|1024
goto by
bu:bV= *_i32(a,uint32(f)+12)
O=j|1
Fn36193(m,bV,O)
a=m.M
ax= *_i32(a,uint32(f)+20)
if ax!=0{goto bA
}
bB:ay= *_i32(a,uint32(f)+24)
if ay!=0{f=ay
j=O
goto i
}
goto e
bt:bT= *_i32(a,uint32(f)+28)
if 1<bT{goto bC
}
N=j
bD:bU= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=N|bU
R=N
goto o
bC:N=j|32
goto bD
bA:Fn36193(m,ax,O)
a=m.M
goto bB
bn:aA=az
goto bo
bp:Q=az
goto bq
br:p=Q
goto bs
bl:b0= *_i32(a,uint32(f)+12)
f=b0
j=j|256
goto i
bm:bZ= *_i32(a,uint32(f)+12)
f=bZ
j=j|258
goto i
D:aE=aD
goto E
F:T=aD
goto G
H:q=T
goto I
B:b7= *_i32(a,uint32(c)+12)
c=b7
g=g|256
goto f
C:b6= *_i32(a,uint32(c)+12)
c=b6
g=g|258
goto f
}
func Fn36229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,p,w,q,g,b,d,r,e,x,c,y,h,z,i,f int32
var A,j,k,s,B,C,l,n,o,t,D,u,E int32
v= *_i32(a,uint32(l5)+16)
p=v<<2
w= *_i32(a,uint32(l3))
q= *_i32(a,uint32(l2))
g=w-q
b=p+g
d=base.I32_div_s(g,int32(20))
r=d*40+p
e=d<<1
x= *_i32(a,uint32(l4))
c= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l0))
if y!=0{goto e
}
f= *_i32(a,uint32(l5)+24)
if f==0{k=e
goto b
}
if uint32(e)<=uint32(f){k=e
goto b
}
if d!=f{k=f
goto b
}
*_i32(a,uint32(l5)+4)=d
A= *_i32(a,uint32(l0))
if A!=0{goto f
}
*_i32(a,uint32(l5))=c
return-15
c:D= *_i32(a,uint32(l5)+16)
u=o+D<<2
*_i32(a,uint32(l2))=u
*_i32(a,uint32(l4))=u+(x-q)
*_i32(a,uint32(l1))=o
E= *_i32(a,uint32(l2))
*_i32(a,uint32(l3))=E+t*20
return 0
a:return-5
d: *_i32(a,uint32(l5))=c
goto a
e:h=Fn38022(m,r)
a=m.M
if h==0{goto g
}
if b!=0{goto h
}
i: *_i32(a,uint32(l0))=0
o=h
t=e
goto c
g: *_i32(a,uint32(l5)+4)=d
z= *_i32(a,uint32(l0))
if z==0{goto d
}
i=Fn38022(m,b)
a=m.M
*_i32(a,uint32(l5))=i
if i==0{goto a
}
if b==0{goto a
}
base.MemoryCopy(m,i,c,b)
return-5
h:base.MemoryCopy(m,h,c,b)
goto i
b:s=Fn38025(m,c,r)
a=m.M
if s!=0{o=s
t=k
goto c
}
*_i32(a,uint32(l5)+4)=d
B= *_i32(a,uint32(l0))
if B==0{goto d
}
C= *_i32(a,uint32(l5)+16)
l=C<<2+g
n=Fn38022(m,l)
a=m.M
*_i32(a,uint32(l5))=n
if n==0{goto a
}
if l==0{goto a
}
base.MemoryCopy(m,n,c,l)
return-5
f:j=Fn38022(m,b)
a=m.M
*_i32(a,uint32(l5))=j
if j==0{goto a
}
if b!=0{goto j
}
k:return-15
j:base.MemoryCopy(m,j,c,b)
goto k
}
func Fn37299(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,aK,aL,aM,aN,aO,c,b,aP,d,aQ,T,U,g,i,V int32
var W,r,aR,X,Y,aS,Z,aT,j,C,aa,ab,ac,k,e,ad int32
var ae,h,l,af,ag,s,aU,ah,ai,aV,aj,aW,n,D,ak,al int32
var am,o,f,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,an,E,F,ao,bi,ap,t,bj int32
var bk,bl,bm,aq,G,H,ar,bn,as,u,at,bo,bp,bq,br,au int32
var I,J,v,w,K,L,x,bs,av,aw,p,ax,ay,az,aA,aB int32
var N,bt,bu,O,P,y,z,Q,R,A,bv,aC,aD,q,aE,aF int32
var aG,aH,aI,S,bw,bx,by,bz,B,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ int32
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto p
}
aL=m.G0
m.G0=aL-32
if uint32(l1-4)<=4294967293{goto q
}
if l1==3{goto r
}
c=0
s:b=Fn16150(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d=Fn16150(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
T=0
if d==T{goto t
}
U=int32(*_u8(a,uint32(d)))
if U==0{goto u
}
g=d
i=U
V=T
v:W=g+1
if 0<=base.I32_extend8_s(i){j=W
goto e
}
r= -1
aR=int32(*_i8(a,uint32(W)))
if-65<aR{k=r
goto b
}
X=g+2
Y=224
if i&Y!=Y{j=X
goto e
}
aS=int32(*_i8(a,uint32(X)))
if-65<aS{k=r
goto b
}
Z=240
if i&Z==Z{goto w
}
j=g+3
e:C=V+1
aa=int32(*_u8(a,uint32(j)))
if aa!=0{g=j
i=aa
V=C
goto v
}
ab=0
if ab<C{goto x
}
ac=ab
y:k=ac
b:e=k
l:ad=0
if b==ad{goto z
}
ae=int32(*_u8(a,uint32(b)))
if ae==0{goto A
}
h=b
l=ae
af=ad
B:ag=h+1
if 0<=base.I32_extend8_s(l){n=ag
goto f
}
s= -1
aU=int32(*_i8(a,uint32(ag)))
if-65<aU{o=s
goto c
}
ah=h+2
ai=224
if l&ai!=ai{n=ah
goto f
}
aV=int32(*_i8(a,uint32(ah)))
if-65<aV{o=s
goto c
}
aj=240
if l&aj==aj{goto C
}
n=h+3
f:D=af+1
ak=int32(*_u8(a,uint32(n)))
if ak!=0{h=n
l=ak
af=D
goto B
}
al=0
if al<D{goto D
}
am=al
E:o=am
c:f=o
m:if e|f<0{goto F
}
if e==f{goto G
}
if uint32(f)<uint32(e){goto H
}
an=8504015
if c==an{goto I
}
if c==0{goto J
}
E=c
F=an
K:ao=int32(*_u8(a,uint32(E)))
bi=int32(*_u8(a,uint32(F)))
if ao!=bi{goto L
}
ap=1
if ao!=0{E=E+ap
F=F+ap
goto K
}
t=1
g:if t!=0{goto M
}
aq=8657867
if c==aq{goto N
}
if c==0{goto O
}
G=c
H=aq
P:ar=int32(*_u8(a,uint32(G)))
bn=int32(*_u8(a,uint32(H)))
if ar!=bn{goto Q
}
as=1
if ar!=0{G=G+as
H=H+as
goto P
}
u=1
h:if u!=0{goto R
}
O=0
if b==O{S=O
goto n
}
if e<=0{S=O
goto n
}
P=e
y=b
S:z=int32(*_u8(a,uint32(y)))
if z==0{aF=y
goto T
}
Q=y+1
if 0<=base.I32_extend8_s(z){q=Q
goto i
}
if z&64==0{q=Q
goto i
}
R=z
A=Q
U:bv=int32(*_u8(a,uint32(A)))
if bv==0{q=A
goto i
}
aC=1
aD=A+aC
if R&32!=0{R=R<<(uint(aC)%32)
A=aD
goto U
}
q=aD
i:aE=1
if aE<P{P=P-aE
y=q
goto S
}
aF=q
T:aG=aF-b
aH=0
if aH<aG{goto V
}
aI=aH
W:S=aI
n:bw=Fn15578(m,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn15592(m,bw,b+S)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
B=by
j:bA=Fn16176(m,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn16145(m,l0,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[bD].(func(*base.Module,int32))(m,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[bF].(func(*base.Module,int32))(m,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[bH].(func(*base.Module,int32))(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d:bJ=m.G0
m.G0=bJ+32
return
p:base.Wasm_trap_unreachable()
for{}
q:Fn16139(m,l0,12)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto d
a:return
r:aN=Fn16150(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=aN
goto s
t:e= -1
goto l
u:e=0
goto l
w:if i&248!=240{k=r
goto b
}
aT=int32(*_i8(a,uint32(g)+3))
if-65<aT{k=r
goto b
}
j=g+4
goto e
x:ac=C
goto y
z:f= -1
goto m
A:f=0
goto m
C:if l&248!=240{o=s
goto c
}
aW=int32(*_i8(a,uint32(h)+3))
if-65<aW{o=s
goto c
}
n=h+4
goto f
D:am=D
goto E
F:aX= *(*int32)(unsafe.Add(a,_consts[222]))
aY= *(*int32)(unsafe.Add(a,_consts[223]))
m.T0[aY].(func(*base.Module,int32,int32,int32))(m,aX,9793055,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn16175(m,9844351)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn16145(m,l0,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[a3].(func(*base.Module,int32))(m,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[a5].(func(*base.Module,int32))(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[a7].(func(*base.Module,int32))(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto d
G:a9=Fn16176(m,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn16145(m,l0,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[bc].(func(*base.Module,int32))(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[be].(func(*base.Module,int32))(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto d
H:bg=Fn15598(m,d,f)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
B=bg
goto j
I:t=1
goto g
J:t=0
goto g
L:t=0
goto g
M:bj=Fn15598(m,b,f-e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn15592(m,bj,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
B=bl
goto j
N:u=1
goto h
O:u=0
goto h
Q:u=0
goto h
R:at=base.I32_div_s(f-e,int32(2))
bo=Fn15598(m,b,at)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn15592(m,bo,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au=e+at
I=0
if b==I{N=I
goto o
}
if au<=0{N=I
goto o
}
J=au
v=b
X:w=int32(*_u8(a,uint32(v)))
if w==0{ay=v
goto Y
}
K=v+1
if 0<=base.I32_extend8_s(w){p=K
goto k
}
if w&64==0{p=K
goto k
}
L=w
x=K
Z:bs=int32(*_u8(a,uint32(x)))
if bs==0{p=x
goto k
}
av=1
aw=x+av
if L&32!=0{L=L<<(uint(av)%32)
x=aw
goto Z
}
p=aw
k:ax=1
if ax<J{J=J-ax
v=p
goto X
}
ay=p
Y:az=ay-b
aA=0
if aA<az{goto aa
}
aB=aA
ab:N=aB
o:bt=Fn15592(m,bq,N+b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
B=bt
goto j
aa:aB=az
goto ab
V:aI=aG
goto W
}
func Fn37466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,t,u,f,j,k,c,l,g,h,v,b,n,w,x int32
var y,o,z,p,A,B,i,q,C,D,E,F,G,H,r,d int32
var I int32
e=l3
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
if l1==0{goto f
}
j=26754544
if 4294967293<uint32(l2){c=j
goto a
}
if l2&65535==8{c=j
goto a
}
k=l2&65535
switch k-12{case 0:c=26754556
goto a
case 1:goto d
case 2:goto g
default:}
switch k-93{case 0:goto h
default:case 2:goto i
}
d:h=l0+8
if h!=0{goto j
}
k:d=0
b:I=m.G0
m.G0=I+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:f=l0+8
if f!=0{goto l
}
m:d=0
goto b
l: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=18
goto m
n:v= *_i32(a,uint32(l0)+4)
b=Fn38022(m,8240)
a=m.M
if b!=0{goto o
}
p:i=l0+8
if i!=0{goto q
}
r:d=0
goto b
a:if e!=0{goto s
}
l=8
t:g= *_i32(a,uint32(c+l))
if g!=0{goto n
}
goto d
h:c=26754592
goto a
i:c=26754580
goto a
g:c=26754568
goto a
s:l=4
goto t
j: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=16
goto k
u:q=Fn37486(m,l0,l1,23636,b)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if q!=0{goto v
}
D= *_i32(a,uint32(b)+uint32(_consts[225]))
E= *_i32(a,uint32(b)+uint32(_consts[224]))
F= *_i32(a,uint32(E)+8)
m.T0[F].(func(*base.Module,int32))(m,D)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H= *_i32(a,uint32(b)+8)
Fn38023(m,H)
a=m.M
*_i32(a,uint32(b)+8)=0
Fn38023(m,b)
a=m.M
r=0
w:d=r
goto b
o: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+uint32(_consts[224]))=g
*_i32(a,uint32(b)+20)=l2
*_u8(a,uint32(b)+16)=uint8(e)
n=0
*_u8(a,uint32(b)+15)=uint8(n)
*_u16(a,uint32(b)+12)=uint16(n)
w=base.B2i32(4294967293<uint32(l2))
x=e&w
*_u8(a,uint32(b)+14)=uint8(x)
y=int32(uint32(v)>>2)&1
*_u8(a,uint32(b)+17)=uint8(y)
if 4294967293<uint32(l2){goto x
}
o=l2
y:z= *_i32(a,uint32(g)+4)
p=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,o&65535,l4,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
*_i32(a,uint32(b)+uint32(_consts[225]))=p
if p!=0{goto u
}
B= *_i32(a,uint32(b)+8)
Fn38023(m,B)
a=m.M
*_i32(a,uint32(b)+8)=0
Fn38023(m,b)
a=m.M
goto p
x:o=8
goto y
c:return 0
q: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=14
goto r
v:r=q
goto w
}
func Fn37894(m*base.Module,l0 float64,l1 float64,l2 int32)float64{var i,j,x,k,l int32
var e,n int64
var o,b,f,d,p,a,g,c,q,r,s,t,u,h,v,w float64
i=0
e=base.I64_reinterpret_f64(l0)
j=base.B2i32(uint64(e&9223372002495037440)<4604249089280835585)
if j==i{x=base.B2i32(0<=e)
if 0<=e{o=l1
}else{o=base.F64_neg(l1)
}
b=base.F64_add(base.F64_sub(float64(0.7853981633974483),base.F64_abs(l0)),base.F64_sub(float64(3.061616997868383e-17),o))
f=float64(0)
k=x
}else{b=l0
f=l1
k=i
}
d=base.F64_mul(b,b)
p=base.F64_mul(b,d)
a=base.F64_mul(d,d)
g=base.F64_add(base.F64_mul(p,float64(0.3333333333333341)),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(-1.8558637485527546e-05)),float64(7.817944429395571e-05))),float64(0.0005880412408202641))),float64(0.0035920791075913124))),float64(0.021869488294859542))),float64(0.13333333333320124)),base.F64_mul(d,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(2.590730518636337e-05)),float64(7.140724913826082e-05))),float64(0.0002464631348184699))),float64(0.0014562094543252903))),float64(0.0088632398235993))),float64(0.05396825397622605))))),f)),f))
c=base.F64_add(b,g)
if j==0{l=1
q=base.F64_convert_i32_s(l-l2<<(uint(l)%32))
r=base.F64_add(b,base.F64_sub(g,base.F64_div(base.F64_mul(c,c),base.F64_add(c,q))))
s=base.F64_sub(q,base.F64_add(r,r))
if k!=0{t=s
}else{t=base.F64_neg(s)
}
return t
}
if l2!=0{u=base.F64_div(float64(-1),c)
n= -4294967296
h=base.F64_reinterpret_i64(base.I64_reinterpret_f64(u)&n)
v=base.F64_reinterpret_i64(base.I64_reinterpret_f64(c)&n)
w=base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(h,base.F64_sub(g,base.F64_sub(v,b))),base.F64_add(base.F64_mul(h,v),float64(1)))),h)
}else{w=c
}
return w
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
