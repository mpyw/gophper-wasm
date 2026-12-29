//go:build !arm64 && !amd64

package p247
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p246"
"math"
"unsafe"
)
func Fn293(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,t,h,u,v,g,w,x,y,i,z,j,A int32
var k,l,e,B,C,b,n,D,f,E,F,G,H,I,J,K int32
var c,d,L,N,o,O int32
var P,Q,R,S,T,U,V,W int64
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+28)
if s!=0{goto g
}
h= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(h)+20)
v= *_i32(a,uint32(u)+56)
g=m.T0[v].(func(*base.Module,int32)int32)(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
x=Fn288(m,h-32,g)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x==0{goto h
}
j= *_i32(a,uint32(g)+20)
if j!=0{goto i
}
d:O=m.G0
m.G0=O+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto d
}
c:return
h:i=0
Fn13876(m,i,8522407,i)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto d
i:A= *_i32(a,uint32(g)+16)
k=0
l=j
e=A
j:B=int32(*_u8(a,uint32(g)+8))
if B&4!=0{goto k
}
C= *_i32(a,uint32(e)+24)
b=C
n=e+32
l:if b==0{goto e
}
D=int32(*_u8(a,uint32(e)+8))
switch D{case 0,10:goto e
default:}
f=0
E= *_i32(a,uint32(b)+16)
switch E-3{case 0:goto m
default:c=f
case 2:goto n
case 4:goto o
case 5:goto p
case 8:goto q
case 13:goto r
case 15:goto s
}
a:d=c
b:if d!=0{goto e
}
L= *_i32(a,uint32(l0)+16)
Fn208(m,L,b,e)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
e:o=l-1
if o!=0{k=b
l=o
e=n
goto j
}
goto d
k:b=k
n=e+16
goto l
r:V= *_i64(a,uint32(b)+20)
W= *_i64(a,uint32(b+28))
c=base.B2i32(V^6874010861743337065|(W^7310575178854198885)==0)
goto a
s:S= *_i64(a,uint32(b)+20)
T= *_i64(a,uint32(b+28))
U=int64(*_u16(a,uint32(b+36)))
d=base.B2i32(S^6874010861743337065|(T^7017839073089909875)|(U^25972)==0)
goto b
q:Q= *_i64(a,uint32(b)+20)
R= *_i64(a,uint32(b+23))
if Q^7954890152741135730|(R^8315161612809040501)!=0{c=f
goto a
}
d=1
goto b
p:P= *_i64(a,uint32(b)+20)
if P!=7809653462537629289{c=f
goto a
}
d=1
goto b
m:J=int32(*_u16(a,uint32(b)+20))
K=int32(*_u8(a,uint32(b+22)))
if J^28261|(K^100)!=0{c=f
goto a
}
d=1
goto b
o:H= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(b+23))
if H^1920103779|(I^1953391986)!=0{c=f
goto a
}
d=1
goto b
n:F= *_i32(a,uint32(b)+20)
G=int32(*_u8(a,uint32(b+24)))
if F^1918989427|(G^116)!=0{c=f
goto a
}
d=1
goto b
}
func Fn313(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,e,p,f,q,d,r,s,t,g,u,h,i,j,k int32
var l,v,w,x,y,z int32
var n,A,c int64
_=x
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
d=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
s=Fn11526(m,d,b+8,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{h=9
goto e
}
A= *_i64(a,uint32(b)+8)
c=A
f:if 0<=c{goto g
}
g=1
Fn11511(m,g,9434711,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=g
e:i=d
j=h
k=1
h:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
g:if 307445734561825861<=uint64(c){goto i
}
Fn309(m,l1,c*60,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=0
j=e
k=0
goto h
}
a:return
d:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
c=n
goto f
i:w= *(*int32)(unsafe.Add(a,_consts[0]))
x=Fn11970(m,w,9517320,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn314(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,e,p,f,q,d,r,s,t,g,u,h,i,j,k int32
var l,v,w,x,y,z int32
var n,A,c int64
_=x
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
d=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
s=Fn11526(m,d,b+8,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{h=9
goto e
}
A= *_i64(a,uint32(b)+8)
c=A
f:if 0<=c{goto g
}
g=1
Fn11511(m,g,9434711,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=g
e:i=d
j=h
k=1
h:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
g:if 5124095576030432<=uint64(c){goto i
}
Fn309(m,l1,c*3600,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=0
j=e
k=0
goto h
}
a:return
d:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
c=n
goto f
i:w= *(*int32)(unsafe.Add(a,_consts[0]))
x=Fn11970(m,w,9517320,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn388(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32){b:=m.M
var e,f,c,g,h,i,a,u,j,v,w,d,k,x,y,l int64
var n,o,p,q,r,z,s,t,A int64
e=86400
f=base.I64_div_s(l0,e)
c=(l0-f*e)>>63+f
g=c+719468
if c< -719468{h=c+573372
}else{h=g
}
i=base.I64_div_s(h,int64(146097))
a=i*-146097+g
u=base.I64_div_u_s(a,int64(36524))
j=1460
v=base.I64_div_u_s(a,j)
w=base.I64_div_u_s(a,int64(146096))
d=u+a-(v+w)
k=base.I64_div_u_s(d,int64(365))
*(*int64)(unsafe.Add(b,uint32(l1)))=k+i*400
x=base.I64_div_u_s(d,j)
y=base.I64_div_u_s(d,int64(36500))
l=a-x+y+k*-365
n=5
o=2
p=l*n+o
q=153
r=base.I64_div_u_s(p,q)
z=base.I64_div_u_s(r*q+o,n)
*(*int64)(unsafe.Add(b,uint32(l3)))=l-z+1
if uint64(p)<1530{s=3
}else{s= -9
}
t=s+r
*(*int64)(unsafe.Add(b,uint32(l2)))=t
A= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(l1)))=A+base.I64_extend_i32_u(base.B2i32(t<3))
return
}
func Fn407(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,f,q,g,r,b,s,t,u,d,v,w,h,x int32
var y,z,i,j,A,e,k,B,C,D,c,l,E int32
_=C
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
f=0
if l0==f{c=f
goto c
}
q=Fn38006(m,l0,9432372)
a=m.M
if q!=0{goto e
}
b=Fn15461(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto b
}
t= *_i32(a,uint32(b))
if t==0{goto f
}
d=Fn15458(m,l0,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn15450(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto b
}
h=Fn450(m,d,9136329,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h!=0{e=h
goto g
}
b:i=0
j=Fn450(m,l0,9136329,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j==0{c=i
goto c
}
e=j
g:k=Fn15561(m,177,176,e,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k!=0{c=k
goto c
}
C=Fn11207(m,e,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
c:l=c
h:E=m.G0
m.G0=E+32
return l
d:base.Wasm_trap_unreachable()
for{}
e:g=0
Fn10898(m,g,2,8583696,g)
a=m.M
r=m.ExcPending
if r==0{l=0
goto h
}
a:return 0
f:Fn15450(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn669(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,h,i,e,j,t,f,k,l,n,o,p,b,q,r int32
var s,g,u int32
if 100<=l0{goto d
}
if 0<=l0{goto e
}
d=0-l0
c=10253616
f:if d<=0{goto g
}
h=c
i=d
h:e=h
j=i+1
i:t=Fn37997(m,e)
a=m.M
f=t+e+1
k=int32(*_u8(a,uint32(f)))
if k!=0{goto j
}
return
a:u=0
*_u8(a,uint32(l1+g))=uint8(u)
return
b:b=1
q=p
k: *_u8(a,uint32(l1+b-1))=uint8(q)
r=int32(*_u8(a,uint32(o+b)))
if r==0{goto c
}
s=b+1
if s!=128{b=s
q=r
goto k
}
g=127
goto a
g:n=int32(*_u8(a,uint32(c)))
if n!=0{o=c
p=n
goto b
}
g=0
goto a
d:d=l0-100
c=10249072
goto f
e:h=10256133
i=1
goto h
j:l=j-1
if 2<=l{e=f
j=l
goto i
}
o=f
p=k
goto b
c:g=b
goto a
goto c
}
func Fn1121(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,A,B,f,C,D,i,k,E,g,F int32
var G,H,l,n,o,I int32
var p,J,K,q,r,s,L,h,e,j,c,t,u,d int64
_=C
v=m.G0
b=v-80
m.G0=b
*_i64(a,uint32(b)+64)=0
w=1
*_u8(a,uint32(b)+63)=uint8(w)
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+63
*_i32(a,uint32(b))=b- -64
y=Fn11538(m,x,9600723,b)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y== -1{goto b
}
A=int32(*_u8(a,uint32(b)+63))
if A==1{goto f
}
q= *_i64(a,uint32(b)+64)
if 0<=q{r=q
goto d
}
Fn11511(m,1,9434711,0)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b:m.G0=b+80
return
c:return
d: *_i64(a,uint32(b)+72)=r
i=b+12
s= *_i64(a,uint32(b+72))
if 18310926899920143615<=uint64(s-67908586878892801){goto g
}
h: *(*int32)(unsafe.Add(a,_consts[2]))=61
g=0
i:if g==0{goto j
}
F= *_i32(a,uint32(g)+20)
h=base.I64_extend_i32_s(F+1900)
G= *_i32(a,uint32(g)+16)
e=base.I64_extend_i32_s(G+1)
j=int64(*_i32(a,uint32(g)+12))
c=0
if h==c{d=c
goto a
}
if uint64(h-2147478848)<18446744071562068054{d=c
goto a
}
if uint64(e-13)<18446744073709551604{d=c
goto a
}
if uint64(j-32)<18446744073709551585{d=c
goto a
}
if h!= -4714{goto e
}
if uint64(e)<11{d=c
goto a
}
if e!=11{goto e
}
if uint64(j)<25{d=c
goto a
}
e:if h<0{goto k
}
t=4800
l:H=base.B2i32(uint64(e)<3)
l=base.I32_wrap_i64(t+h-base.I64_extend_i32_u(H))
n=100
o=base.I32_div_u_s(l,n)
if uint64(e)<3{goto m
}
u=65533
n:I=base.I32_div_u_s((base.I32_wrap_i64(u+e)*153+2)&65535,int32(5))
d=j+base.I64_extend_i32_u(int32(uint32((l-o*n)*1461)>>2))+int64(uint64(base.I64_extend_i32_u(o)*146097)>>2)+base.I64_extend_i32_u(I)-32045
a: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
goto b
f:B=m.G0
f=B-16
m.G0=f
*_i64(a,uint32(f)+8)=0
p=1000000000
C=Fn37745(m,0,p,f+8)
a=m.M
J= *_i64(a,uint32(f)+8)
K=base.I64_div_u_s(J,p)
m.G0=f+16
r=K
goto d
g:k=0
Fn37816(m,b+44,b+48,k,b+52)
a=m.M
L=int64(*_i32(a,uint32(i)+36))
E=Fn37813(m,s+L,i)
a=m.M
if k<=E{g=i
goto i
}
goto h
j: *_i32(a,uint32(l1)+8)=2
goto b
k:t=4801
goto l
m:u=9
goto n
}
func Fn1337(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,d,f,o,b,p,q,g,c,h,r,s,t,i int32
var u,v,w,x,j,y,z,A,B,e,C int32
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
m.G0=n-32
d=0
if l0==d{b=d
goto c
}
f= *_i32(a,uint32(l0))
if f==0{b=d
goto c
}
o= *_i32(a,uint32(f))
b=o
c:if b==0{goto g
}
q=int32(*_u8(a,uint32(l1)+8))
if q==1{goto h
}
g=l1
i:c= *_i32(a,uint32(g))
h= *_i32(a,uint32(l0)+4)
if h==0{goto a
}
r=int32(*_u8(a,uint32(h)+24))
if r!=2{goto a
}
s= *_i32(a,uint32(c)+16)
if s==3{goto j
}
k:Fn13880(m,8742514,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
e= -1
d:C=m.G0
m.G0=C+32
return e
f:base.Wasm_trap_unreachable()
for{}
g:Fn1428(m,11,1)
a=m.M
p=m.ExcPending
if p==0{e= -1
goto d
}
b:return 0
h:g=28094516
goto i
a:j= *_i32(a,uint32(b)+56)
if j!=0{goto l
}
e:A=Fn15578(m,c+20)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(b)+56)=A
e=0
goto d
j:t=int32(*_u16(a,uint32(c)+20))
i=c+22
u=int32(*_u8(a,uint32(i)))
if t^11825|(u^48)==0{goto a
}
v=int32(*_u16(a,uint32(c)+20))
w=int32(*_u8(a,uint32(i)))
if v^11825|(w^49)==0{goto a
}
goto k
l:y= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[y].(func(*base.Module,int32))(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto e
goto e
}
func Fn1358(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,s,b,e,t,f,u,c,v,w,g,h,x,i,j,k int32
var l,y,n,o,p,q,z,A,B,C,r,D,E,F int32
d=0
s=m.G0
b=s-16
m.G0=b
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto d
}
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto e
}
g=1
h=Fn11520(m,c,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h!=0{n=h
goto c
}
i=c
j=9
k=g
l=4
f:Fn11503(m,j,k,0,l,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:o= *_i32(a,uint32(l0)+16)
p=o-16
q= *_i32(a,uint32(p))
if q==0{goto g
}
C= *_i32(a,uint32(q))
r=Fn15368(m,C,n+20)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if r==0{goto h
}
Fn1735(m,r,l1,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
d:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{i=d
j=e
k=d
l=0
goto f
}
a:return
e:w= *_i32(a,uint32(c))
n=w
goto c
g:z= *_i32(a,uint32(o)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b))=A
Fn13876(m,0,9202913,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:Fn1428(m,11,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn1787(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,q,r,s,i,f,t,u,j,v,g,k,l,n,d int32
var e,c,w,x,o,y,p int32
_=t
h=0
b=Fn15415(m,l1,l2,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto b
}
p=h
c:return p
a:return 0
b:r= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+36)=r
s= *_i32(a,uint32(l1)+4)
if s!=1{goto d
}
i= *_i32(a,uint32(l1)+48)
if i==0{goto e
}
f=i
f:t=Fn1577(m,l0,b,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j= *_i32(a,uint32(f))
if j!=0{f=j
goto f
}
v= *_i32(a,uint32(b)+44)
g=v
g:k= *_i32(a,uint32(g)+24)
if k!=0{g=k
goto g
}
l=g
h:n= *_i32(a,uint32(l1)+44)
if n==0{goto i
}
d=l
e=n
j:c=Fn15415(m,e,l2,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto k
}
if d==0{goto l
}
*_i32(a,uint32(d)+24)=c
*_i32(a,uint32(c)+28)=d
m: *_i32(a,uint32(c)+20)=b
x= *_i32(a,uint32(e)+36)
*_i32(a,uint32(c)+36)=x
o= *_i32(a,uint32(e)+24)
if o!=0{d=c
e=o
goto j
}
return b
d:return b
e:l=0
goto h
i:return b
k:Fn15359(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
p=0
goto c
l: *_i32(a,uint32(b)+44)=c
goto m
}
func Fn1947(m*base.Module,l0 int32){a:=m.M
var k,l,x,y,z,ab,n,A,B,c,d,C,ac,D,E,F int32
var ad,ae,G,o,af,H,I,ag,J,K,L,ah,ai,N,p,g int32
var O,h,q,aj,ak,P,al,Q,am,an,f,r,ao,ap,R,aq int32
var s,S,T,ar,t,i,u,U,b,e,j,V,W,as,at,au int32
var X,av,aw,Y,v,w,Z,aa int32
var ax,ay,az,aA,aB,aC,aD,aE int64
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
if l!=x{goto b
}
H=k
I=l
c:Fn37972(m,H,I,32,1255)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
J=0
K= *_i32(a,uint32(l0)+16)
L=K<<2
if L!=0{goto e
}
f:ai= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=ai
N= *_i32(a,uint32(l0)+12)
if N==0{goto g
}
p=K-1
g= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l0)+8)
if O==N{goto h
}
an=int32(*_u8(a,uint32(g)+8))
if an==0{goto i
}
f=g
r=J
j:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(f+12))
R=ao+ap&p<<2
aq= *_i32(a,uint32(R))
*_i32(a,uint32(f+28))=aq
*_i32(a,uint32(R))=r
s=r+1
S= *_i32(a,uint32(l0)+8)
if uint32(S)<=uint32(s){goto a
}
T=f+32
ar=int32(*_u8(a,uint32(f+40)))
if ar!=0{f=T
r=s
goto j
}
t=T
i=s
u=S
k:U=i+1
if uint32(U)<uint32(u){goto l
}
aa=i
m: *_i32(a,uint32(l0)+8)=aa
a:return
b:y=5
z=x<<(uint(y)%32)
ab= *_i32(a,uint32(l0)+20)
n=ab<<(uint(y)%32)
if z!=n+32{goto n
}
G=k
o=l
o: *_i32(a,uint32(l0)+8)=o
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=af
H=G
I=o
goto c
n:A=32
B=k+n
c=B
d=B+A
C=z-n-A
p:ac=int32(*_u8(a,uint32(d+8)))
if ac!=0{goto q
}
D=c
r:E=32
F=C-E
if F!=0{c=D
d=d+E
C=F
goto p
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+12)
G=ad
o=ae
goto o
q:if c!=d{goto s
}
t:D=c+32
goto r
s:ax= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=ax
ay= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=ay
az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aA
goto t
d:return
e:ah= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,ah,int32(255),L)
goto f
g: *_i32(a,uint32(l0)+8)=0
goto a
h:h=g+28
q=0
u:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(h-16))
P=aj+ak&p<<2
al= *_i32(a,uint32(P))
*_i32(a,uint32(h))=al
*_i32(a,uint32(P))=q
Q=q+1
am= *_i32(a,uint32(l0)+8)
if uint32(Q)<uint32(am){h=h+32
q=Q
goto u
}
goto a
i:t=g
i=J
u=O
goto k
l:b=t
e=t+32
j=i
V=u
W=U
v:as=int32(*_u8(a,uint32(e+8)))
if as!=0{goto w
}
Y=b
v=j
w=V
x:Z=W+1
if uint32(Z)<uint32(w){b=Y
e=e+32
j=v
V=w
W=Z
goto v
}
aa=v
goto m
w:aB= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=aC
aD= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=aD
aE= *_i64(a,uint32(e))
*_i64(a,uint32(b))=aE
at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(b)+12)
X=at+au&p<<2
av= *_i32(a,uint32(X))
*_i32(a,uint32(b)+28)=av
*_i32(a,uint32(X))=j
aw= *_i32(a,uint32(l0)+8)
Y=b+32
v=j+1
w=aw
goto x
}
func Fn1948(m*base.Module,l0 int32){a:=m.M
var k,l,x,y,z,ab,n,A,B,c,d,C,ac,D,E,F int32
var ad,ae,G,o,af,H,I,ag,J,K,L,ah,ai,N,p,g int32
var O,h,q,aj,ak,P,al,Q,am,an,f,r,ao,ap,R,aq int32
var s,S,T,ar,t,i,u,U,b,e,j,V,W,as,at,au int32
var X,av,aw,Y,v,w,Z,aa int32
var ax,ay,az,aA,aB,aC,aD,aE int64
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
if l!=x{goto b
}
H=k
I=l
c:Fn37972(m,H,I,32,1256)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
J=0
K= *_i32(a,uint32(l0)+16)
L=K<<2
if L!=0{goto e
}
f:ai= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=ai
N= *_i32(a,uint32(l0)+12)
if N==0{goto g
}
p=K-1
g= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l0)+8)
if O==N{goto h
}
an=int32(*_u8(a,uint32(g)+8))
if an==0{goto i
}
f=g
r=J
j:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(f+12))
R=ao+ap&p<<2
aq= *_i32(a,uint32(R))
*_i32(a,uint32(f+28))=aq
*_i32(a,uint32(R))=r
s=r+1
S= *_i32(a,uint32(l0)+8)
if uint32(S)<=uint32(s){goto a
}
T=f+32
ar=int32(*_u8(a,uint32(f+40)))
if ar!=0{f=T
r=s
goto j
}
t=T
i=s
u=S
k:U=i+1
if uint32(U)<uint32(u){goto l
}
aa=i
m: *_i32(a,uint32(l0)+8)=aa
a:return
b:y=5
z=x<<(uint(y)%32)
ab= *_i32(a,uint32(l0)+20)
n=ab<<(uint(y)%32)
if z!=n+32{goto n
}
G=k
o=l
o: *_i32(a,uint32(l0)+8)=o
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=af
H=G
I=o
goto c
n:A=32
B=k+n
c=B
d=B+A
C=z-n-A
p:ac=int32(*_u8(a,uint32(d+8)))
if ac!=0{goto q
}
D=c
r:E=32
F=C-E
if F!=0{c=D
d=d+E
C=F
goto p
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+12)
G=ad
o=ae
goto o
q:if c!=d{goto s
}
t:D=c+32
goto r
s:ax= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=ax
ay= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=ay
az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aA
goto t
d:return
e:ah= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,ah,int32(255),L)
goto f
g: *_i32(a,uint32(l0)+8)=0
goto a
h:h=g+28
q=0
u:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(h-16))
P=aj+ak&p<<2
al= *_i32(a,uint32(P))
*_i32(a,uint32(h))=al
*_i32(a,uint32(P))=q
Q=q+1
am= *_i32(a,uint32(l0)+8)
if uint32(Q)<uint32(am){h=h+32
q=Q
goto u
}
goto a
i:t=g
i=J
u=O
goto k
l:b=t
e=t+32
j=i
V=u
W=U
v:as=int32(*_u8(a,uint32(e+8)))
if as!=0{goto w
}
Y=b
v=j
w=V
x:Z=W+1
if uint32(Z)<uint32(w){b=Y
e=e+32
j=v
V=w
W=Z
goto v
}
aa=v
goto m
w:aB= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=aC
aD= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=aD
aE= *_i64(a,uint32(e))
*_i64(a,uint32(b))=aE
at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(b)+12)
X=at+au&p<<2
av= *_i32(a,uint32(X))
*_i32(a,uint32(b)+28)=av
*_i32(a,uint32(X))=j
aw= *_i32(a,uint32(l0)+8)
Y=b+32
v=j+1
w=aw
goto x
}
func Fn1950(m*base.Module,l0 int32){a:=m.M
var k,l,x,y,z,ab,n,A,B,c,d,C,ac,D,E,F int32
var ad,ae,G,o,af,H,I,ag,J,K,L,ah,ai,N,p,g int32
var O,h,q,aj,ak,P,al,Q,am,an,f,r,ao,ap,R,aq int32
var s,S,T,ar,t,i,u,U,b,e,j,V,W,as,at,au int32
var X,av,aw,Y,v,w,Z,aa int32
var ax,ay,az,aA,aB,aC,aD,aE int64
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
if l!=x{goto b
}
H=k
I=l
c:Fn37972(m,H,I,32,1257)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
J=0
K= *_i32(a,uint32(l0)+16)
L=K<<2
if L!=0{goto e
}
f:ai= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=ai
N= *_i32(a,uint32(l0)+12)
if N==0{goto g
}
p=K-1
g= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l0)+8)
if O==N{goto h
}
an=int32(*_u8(a,uint32(g)+8))
if an==0{goto i
}
f=g
r=J
j:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(f+12))
R=ao+ap&p<<2
aq= *_i32(a,uint32(R))
*_i32(a,uint32(f+28))=aq
*_i32(a,uint32(R))=r
s=r+1
S= *_i32(a,uint32(l0)+8)
if uint32(S)<=uint32(s){goto a
}
T=f+32
ar=int32(*_u8(a,uint32(f+40)))
if ar!=0{f=T
r=s
goto j
}
t=T
i=s
u=S
k:U=i+1
if uint32(U)<uint32(u){goto l
}
aa=i
m: *_i32(a,uint32(l0)+8)=aa
a:return
b:y=5
z=x<<(uint(y)%32)
ab= *_i32(a,uint32(l0)+20)
n=ab<<(uint(y)%32)
if z!=n+32{goto n
}
G=k
o=l
o: *_i32(a,uint32(l0)+8)=o
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=af
H=G
I=o
goto c
n:A=32
B=k+n
c=B
d=B+A
C=z-n-A
p:ac=int32(*_u8(a,uint32(d+8)))
if ac!=0{goto q
}
D=c
r:E=32
F=C-E
if F!=0{c=D
d=d+E
C=F
goto p
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+12)
G=ad
o=ae
goto o
q:if c!=d{goto s
}
t:D=c+32
goto r
s:ax= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=ax
ay= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=ay
az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aA
goto t
d:return
e:ah= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,ah,int32(255),L)
goto f
g: *_i32(a,uint32(l0)+8)=0
goto a
h:h=g+28
q=0
u:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(h-16))
P=aj+ak&p<<2
al= *_i32(a,uint32(P))
*_i32(a,uint32(h))=al
*_i32(a,uint32(P))=q
Q=q+1
am= *_i32(a,uint32(l0)+8)
if uint32(Q)<uint32(am){h=h+32
q=Q
goto u
}
goto a
i:t=g
i=J
u=O
goto k
l:b=t
e=t+32
j=i
V=u
W=U
v:as=int32(*_u8(a,uint32(e+8)))
if as!=0{goto w
}
Y=b
v=j
w=V
x:Z=W+1
if uint32(Z)<uint32(w){b=Y
e=e+32
j=v
V=w
W=Z
goto v
}
aa=v
goto m
w:aB= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=aC
aD= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=aD
aE= *_i64(a,uint32(e))
*_i64(a,uint32(b))=aE
at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(b)+12)
X=at+au&p<<2
av= *_i32(a,uint32(X))
*_i32(a,uint32(b)+28)=av
*_i32(a,uint32(X))=j
aw= *_i32(a,uint32(l0)+8)
Y=b+32
v=j+1
w=aw
goto x
}
func Fn1952(m*base.Module,l0 int32){a:=m.M
var k,l,x,y,z,ab,n,A,B,c,d,C,ac,D,E,F int32
var ad,ae,G,o,af,H,I,ag,J,K,L,ah,ai,N,p,g int32
var O,h,q,aj,ak,P,al,Q,am,an,f,r,ao,ap,R,aq int32
var s,S,T,ar,t,i,u,U,b,e,j,V,W,as,at,au int32
var X,av,aw,Y,v,w,Z,aa int32
var ax,ay,az,aA,aB,aC,aD,aE int64
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
if l!=x{goto b
}
H=k
I=l
c:Fn37972(m,H,I,32,1258)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
J=0
K= *_i32(a,uint32(l0)+16)
L=K<<2
if L!=0{goto e
}
f:ai= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=ai
N= *_i32(a,uint32(l0)+12)
if N==0{goto g
}
p=K-1
g= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l0)+8)
if O==N{goto h
}
an=int32(*_u8(a,uint32(g)+8))
if an==0{goto i
}
f=g
r=J
j:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(f+12))
R=ao+ap&p<<2
aq= *_i32(a,uint32(R))
*_i32(a,uint32(f+28))=aq
*_i32(a,uint32(R))=r
s=r+1
S= *_i32(a,uint32(l0)+8)
if uint32(S)<=uint32(s){goto a
}
T=f+32
ar=int32(*_u8(a,uint32(f+40)))
if ar!=0{f=T
r=s
goto j
}
t=T
i=s
u=S
k:U=i+1
if uint32(U)<uint32(u){goto l
}
aa=i
m: *_i32(a,uint32(l0)+8)=aa
a:return
b:y=5
z=x<<(uint(y)%32)
ab= *_i32(a,uint32(l0)+20)
n=ab<<(uint(y)%32)
if z!=n+32{goto n
}
G=k
o=l
o: *_i32(a,uint32(l0)+8)=o
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=af
H=G
I=o
goto c
n:A=32
B=k+n
c=B
d=B+A
C=z-n-A
p:ac=int32(*_u8(a,uint32(d+8)))
if ac!=0{goto q
}
D=c
r:E=32
F=C-E
if F!=0{c=D
d=d+E
C=F
goto p
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+12)
G=ad
o=ae
goto o
q:if c!=d{goto s
}
t:D=c+32
goto r
s:ax= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=ax
ay= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=ay
az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aA
goto t
d:return
e:ah= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,ah,int32(255),L)
goto f
g: *_i32(a,uint32(l0)+8)=0
goto a
h:h=g+28
q=0
u:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(h-16))
P=aj+ak&p<<2
al= *_i32(a,uint32(P))
*_i32(a,uint32(h))=al
*_i32(a,uint32(P))=q
Q=q+1
am= *_i32(a,uint32(l0)+8)
if uint32(Q)<uint32(am){h=h+32
q=Q
goto u
}
goto a
i:t=g
i=J
u=O
goto k
l:b=t
e=t+32
j=i
V=u
W=U
v:as=int32(*_u8(a,uint32(e+8)))
if as!=0{goto w
}
Y=b
v=j
w=V
x:Z=W+1
if uint32(Z)<uint32(w){b=Y
e=e+32
j=v
V=w
W=Z
goto v
}
aa=v
goto m
w:aB= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=aC
aD= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=aD
aE= *_i64(a,uint32(e))
*_i64(a,uint32(b))=aE
at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(b)+12)
X=at+au&p<<2
av= *_i32(a,uint32(X))
*_i32(a,uint32(b)+28)=av
*_i32(a,uint32(X))=j
aw= *_i32(a,uint32(l0)+8)
Y=b+32
v=j+1
w=aw
goto x
}
func Fn2067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,k,e,f,l,n,o,g,b,p,q,c,r,s int32
var d int32
var t int64
if l1==0{goto c
}
j=int32(*_u8(a,uint32(l1)+8))
if j==10{goto d
}
e=l1
e:f= *_i32(a,uint32(l0-8))
if l2==3{goto f
}
g:g=0
b=Fn1977(m,f,e,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{d=g
goto b
}
switch l2{case 0,3:d=b
goto b
default:}
q=int32(*_u8(a,uint32(b)+8))
if q!=10{goto h
}
i:d=b
b:return d
c:h= *(*int32)(unsafe.Add(a,_consts[3]))
Fn1920(m,h,9029376,0)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
d:k= *_i32(a,uint32(l1))
e=k+8
goto e
f:l= *_i32(a,uint32(f))
n=Fn1945(m,l,e,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{d=28089048
goto b
}
goto g
h:c=Fn11437(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(c))=111669149697
t= *_i64(a,uint32(b))
s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+16)=s
*_i64(a,uint32(c)+8)=t
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
goto i
}
func Fn2115(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,c,V,W,X,Y,Z,aa,ab,ac,ad,v,ae,b,w,l int32
var x,y,z,A,B,e,af,ag,ah,ai,aj,ak,al,C,D,am int32
var an,E,n,h,F,i,o,ao,ap,G,aq,H,ar,as,g,p int32
var at,au,I,av,q,J,K,aw,r,j,s,L,d,f,k,N int32
var O,ax,ay,az,P,aA,aB,Q,t,u,R,S int32
var T,aC,aD,aE,aF,aG int64
U=m.G0
c=U-32
m.G0=c
*_i64(a,uint32(c)+24)=0
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+16)=c+24
W=Fn11538(m,V,8805266,c+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto b
}
T= *_i64(a,uint32(c)+24)
if T<0{goto d
}
aa= *_i32(a,uint32(l0)+16)
ab= *_i32(a,uint32(aa-8))
Fn1973(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+16)
v=8
ae= *_i32(a,uint32(ad-v))
b= *_i32(a,uint32(ae))
aC= *_i64(a,uint32(c)+24)
w=base.I32_wrap_i64(aC)
if uint32(v)<=uint32(w){goto e
}
e=8
f:af= *_i32(a,uint32(b)+16)
if uint32(af)<uint32(e){goto g
}
b:m.G0=c+32
return
a:return
d: *_u32(a,uint32(c))=uint32(T)
Y= *(*int32)(unsafe.Add(a,_consts[4]))
Fn1920(m,Y,8758513,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
e:l=1
x=w-l
y=int32(uint32(x)>>(uint(l)%32))|x
z=int32(uint32(y)>>2)|y
A=int32(uint32(z)>>4)|z
B=int32(uint32(A)>>8)|A
e=int32(uint32(B)>>16)|B+l
goto f
g:ag= *_i32(a,uint32(b))
ah=Fn11463(m,ag,e<<5)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(b))=ah
aj= *_i32(a,uint32(b)+4)
ak=Fn11463(m,aj,e<<2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+4)=ak
C=0
D=e<<2
if D!=0{goto h
}
i:an= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=an
E= *_i32(a,uint32(b)+12)
if E==0{goto j
}
n=e-1
h= *_i32(a,uint32(b))
F= *_i32(a,uint32(b)+8)
if F==E{goto k
}
as=int32(*_u8(a,uint32(h)+8))
if as==0{goto l
}
g=h
p=C
m:at= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(g+12))
I=at+au&n<<2
av= *_i32(a,uint32(I))
*_i32(a,uint32(g+28))=av
*_i32(a,uint32(I))=p
q=p+1
J= *_i32(a,uint32(b)+8)
if uint32(J)<=uint32(q){goto c
}
K=g+32
aw=int32(*_u8(a,uint32(g+40)))
if aw!=0{g=K
p=q
goto m
}
r=K
j=q
s=J
n:L=j+1
if uint32(L)<uint32(s){goto o
}
S=j
p: *_i32(a,uint32(b)+8)=S
c:goto b
h:am= *_i32(a,uint32(b)+4)
base.MemoryFill(m,am,int32(255),D)
goto i
j: *_i32(a,uint32(b)+8)=0
goto c
k:i=h+28
o=0
q:ao= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(i-16))
G=ao+ap&n<<2
aq= *_i32(a,uint32(G))
*_i32(a,uint32(i))=aq
*_i32(a,uint32(G))=o
H=o+1
ar= *_i32(a,uint32(b)+8)
if uint32(H)<uint32(ar){i=i+32
o=H
goto q
}
goto c
l:r=h
j=C
s=F
goto n
o:d=r
f=r+32
k=j
N=s
O=L
r:ax=int32(*_u8(a,uint32(f+8)))
if ax!=0{goto s
}
Q=d
t=k
u=N
t:R=O+1
if uint32(R)<uint32(u){d=Q
f=f+32
k=t
N=u
O=R
goto r
}
S=t
goto p
s:aD= *_i64(a,uint32(f)+8)
*_i64(a,uint32(d)+8)=aD
aE= *_i64(a,uint32(f)+24)
*_i64(a,uint32(d)+24)=aE
aF= *_i64(a,uint32(f)+16)
*_i64(a,uint32(d)+16)=aF
aG= *_i64(a,uint32(f))
*_i64(a,uint32(d))=aG
ay= *_i32(a,uint32(b)+4)
az= *_i32(a,uint32(d)+12)
P=ay+az&n<<2
aA= *_i32(a,uint32(P))
*_i32(a,uint32(d)+28)=aA
*_i32(a,uint32(P))=k
aB= *_i32(a,uint32(b)+8)
Q=d+32
t=k+1
u=aB
goto t
}
func Fn2176(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,H,I,J,K,L,l,p,N,O,P,Q,c int32
var q,R,d,r,S,T,s,U,t,V,u,v,f,W,w,n int32
var g,e,x,X,Y,y,Z,z,aa,A,B,h,ab,C,o,i int32
var ac,D int32
var j,ad,ae,k,af,ag int64
E=m.G0
b=E-16
m.G0=b
*_i32(a,uint32(b)+12)=0
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
G=Fn11538(m,F,8391991,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto e
}
I= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(I-8))
Fn1973(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(L))
p= *_i32(a,uint32(l)+20)
if p==0{goto e
}
N= *_i32(a,uint32(l)+8)
O= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(O-8))
Q= *_i32(a,uint32(l)+16)
c=Q
q=p
k:R=int32(*_u8(a,uint32(c+8)))
if R==0{goto b
}
d= *_i32(a,uint32(c))
j=0
r=0
S=int32(*_u8(a,uint32(d)+8))
if S&4!=0{goto l
}
t= *_i32(a,uint32(d)+16)
V= *_i32(a,uint32(d)+12)
u= *_i32(a,uint32(t+(V|base.I32_wrap_i64(j))<<2))
if u== -1{n=r
goto c
}
v=u
m:f=v+t
ae= *_i64(a,uint32(f)+16)
if ae!=j{goto f
}
W= *_i32(a,uint32(f)+24)
if W!=0{goto f
}
g=f
g:e= *_i32(a,uint32(c))
k=1
x=0
X=int32(*_u8(a,uint32(e)+8))
if X&4!=0{goto n
}
z= *_i32(a,uint32(e)+16)
aa= *_i32(a,uint32(e)+12)
A= *_i32(a,uint32(z+(aa|base.I32_wrap_i64(k))<<2))
if A== -1{o=x
goto d
}
B=A
o:h=B+z
ag= *_i64(a,uint32(h)+16)
if ag!=k{goto h
}
ab= *_i32(a,uint32(h)+24)
if ab!=0{goto h
}
i=h
i:if g==0{goto b
}
if i==0{goto b
}
Fn1976(m,P,g,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:D=q-1
if D!=0{c=c+(32-N<<2&16)
q=D
goto k
}
e:m.G0=b+16
return
a:return
c:g=n
goto g
l:ad=int64(*_u32(a,uint32(d)+20))
if uint64(j)<uint64(ad){goto p
}
q:g=0
goto g
p:T= *_i32(a,uint32(d)+16)
s=T+base.I32_wrap_i64(j)<<4
U=int32(*_u8(a,uint32(s)+8))
if U!=0{n=s
goto c
}
goto q
r:n=r
goto c
f:w= *_i32(a,uint32(f)+12)
if w!= -1{v=w
goto m
}
goto r
d:i=o
goto i
n:af=int64(*_u32(a,uint32(e)+20))
if uint64(k)<uint64(af){goto s
}
t:i=0
goto i
s:Y= *_i32(a,uint32(e)+16)
y=Y+base.I32_wrap_i64(k)<<4
Z=int32(*_u8(a,uint32(y)+8))
if Z!=0{o=y
goto d
}
goto t
j:o=x
goto d
h:C= *_i32(a,uint32(h)+12)
if C!= -1{B=C
goto o
}
goto j
goto j
}
func Fn2280(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,c,a,f,k,l,n,g,o,p,i,q,r,s,d,j int32
var e,t int32
if l3==0{e=l1
goto a
}
h=l1+512
c=l2
a=l1
c:f=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if f==0{e=a
goto a
}
if 95<=uint32((f-32)&255){goto d
}
b: *(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
d=a+1
e:if uint32(h-1)<=uint32(d){e=d
goto a
}
j=c+1
if uint32(j)<uint32(l2+l3){c=j
a=d
goto c
}
e=d
a:t=0
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(t)
return l1
f:if uint32(h-4)<=uint32(a){e=a
goto a
}
l=92
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(l)
n=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
g=48
o=int32(uint32(n)>>6)|g
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(o)
p=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
i=7
q=int32(uint32(p)>>3)&i|g
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(q)
r=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
s=r&i|g
*(*uint8)(unsafe.Add(b,uint32(a)+3))=uint8(s)
d=a+4
goto e
d:k= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if k&256==0{goto f
}
goto b
goto b
}
func Fn2366(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var y,b,d,z,A,e,f,g,n,o,B,C,D,p,E,h int32
var q,r,s,t,F,i,u,G,H,v,I,c,J,K,j,L int32
var N,k,w,O,P,x,Q,R,S,T,l int32
var U int64
y=m.G0
b=y-48
m.G0=b
if l2!=0{goto f
}
g:e=0
f= *(*int32)(unsafe.Add(a,_consts[5]))
if f==e{i=e
goto b
}
g= *_i32(a,uint32(f)+12)
n=int32(*_u8(a,uint32(g)))
if n==1{t=g
goto c
}
o= *_i32(a,uint32(f))
B=int32(*_u8(a,uint32(o)+24))
if B&252==204{goto h
}
h=g
q=n
i:switch q-1{case 0:t=h
goto c
case 1:goto j
default:i=e
}
b:u=i
k: *_i32(a,uint32(b))=u
Fn13878(m,8812320,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13803(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=1
d: *_i32(a,uint32(l0)+8)=l
m.G0=b+48
return 0
l:v= *_i32(a,uint32(b)+12)
I=int32(*_u8(a,uint32(v)+6))
if I&4==0{k=v
goto e
}
c=Fn11446(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,c,K,int32(156))
j= *_i32(a,uint32(c)+8)
L=int32(*_u8(a,uint32(j)+4))
if L&64!=0{k=c
goto e
}
N= *_i32(a,uint32(j))
*_i32(a,uint32(j))=N+1
k=c
e:w=1
O= *_i32(a,uint32(b)+24)
P= *_i32(a,uint32(b)+20)
x=0
Fn12023(m,k,O,P,b+32,w,l0,x,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(b)+40))
if S==0{l=w
goto d
}
U= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0))=U
T= *_i32(a,uint32(b)+40)
l=T
goto d
f:d=0
z=Fn11607(m,l2,d,2,d,b+12,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto l
}
goto g
a:return 0
c:F= *_i32(a,uint32(t)+8)
i=F+20
goto b
j:r= *_i32(a,uint32(h)+8)
if r!=0{goto m
}
s=8749315
n:u=s
goto k
h:C= *(*int32)(unsafe.Add(a,_consts[6]))
D= *_i32(a,uint32(o)+16)
p= *_i32(a,uint32(C+D<<2))
E=int32(*_u8(a,uint32(p)))
h=p
q=E
goto i
m:s=r+20
goto n
}
func Fn2714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,v,i,a,e,f,c,g,w,x,j,y,k,z,l,A int32
var n,o,p,q,r,s,h,t,u int32
d=0
v= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[7])))
if v==d{i= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if 0<i{a=l0+6200
e=1
f= -1
c=d
g=d
for{w= *(*int32)(unsafe.Add(b,uint32(a-3112)))
if w==0{x= *(*int32)(unsafe.Add(b,uint32(a-5160)))
j=x-l2
y= *(*int32)(unsafe.Add(b,uint32(a-6184)))
k=y-l1
z= *(*int32)(unsafe.Add(b,uint32(a-4136)))
l=z-l3
A= *(*int32)(unsafe.Add(b,uint32(a)))
n=A-l4
o=j*j+k*k+l*l+n*n
p=e|base.B2i32(o<c)
if p!=0{q=o
}else{q=c
}
if p!=0{r=g
}else{r=f
}
s=0
h=r
t=q
}else{s=e
h=f
t=c
}
u=g+1
if i!=u{a=a+4
e=s
f=h
c=t
g=u
continue
}
break
break
}
return h
}
return-1
}
return l2<<8+l1<<16+l3+l4<<24
}
func Fn2849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cn,co,d,e,o,A,g,p,aF,cp,f,aG,h,q,aH,cq int32
var r,B,C,aI,aJ,D,aK,aL,aM,E,aN,aO,F,s,aP,aQ int32
var aR,aS,G,H,I,J,aT,aU,cr,aV,aW,aX,t,cs,K,aY int32
var aZ,a0,L,a1,a2,a3,N,a4,a5,a6,O,a7,a8,a9,ba,bb int32
var P,Q,R,S,bc,ct,bd,T,be,c,cu,b,bf,i,u,bg int32
var cv,v,U,V,bh,bi,W,bj,bk,bl,X,bm,bn,Y,w,bo int32
var bp,bq,br,Z,aa,ab,ac,bs,bt,cw,bu,bv,bw,x,cx,ad int32
var bx,by,bz,ae,bA,bB,bC,af,bD,bE,bF,ag,bG,bH,bI,bJ int32
var bK,ah,ai,aj,ak,bL,cy,bM,bN,j,k,cz,al,bO,bP,bQ int32
var am,bR,bS,bT,an,bU,bV,bW,ao,bX,bY,bZ,b0,b1,ap,aq int32
var ar,as,b2,cA,b3,y,l,at,b4,n,au,b5,cB,av,b6,b7 int32
var b8,aw,b9,ca,cb,ax,cc,cd,ay,az,ce,cf,cg,ch,aA,aB int32
var aC,aD,ci,cC,cj,cD,ck,cl,cm,aE,z int32
cn= *_i32(a,uint32(l0)+208)
if cn!=0{goto d
}
if l2!=0{goto e
}
f:return 0
d:return 1
e:co= *_i32(a,uint32(l0)+200)
d=int32(uint32(co)>>3)
e=l1
o=0
g:A=l2-o
g= *_i32(a,uint32(l0)+204)
if g!=0{goto b
}
if uint32(A)<uint32(d){goto b
}
p=e
aF=0-o
h:cp=m.G0
f=cp-16
m.G0=f
aG=int32(uint32(d)>>3)
if 0<=aG-1{goto i
}
j: *_i64(a,uint32(f)+8)=0
aW=d& -8
aX=d&7
if aX!=0{goto k
}
l:t=l0+aW
cs= *_i32(a,uint32(t))
K= *_i32(a,uint32(f)+12)
aY=1
aZ=572662306
a0=3
L=(int32(uint32(K)>>(uint(aY)%32))^K)&aZ*a0^K
a1=2
a2=202116108
a3=5
N=(int32(uint32(L)>>(uint(a1)%32))^L)&a2*a3^L
a4=4
a5=15728880
a6=17
O=(int32(uint32(N)>>(uint(a4)%32))^N)&a5*a6^N
a7=8
a8=65280
a9=257
ba=(int32(uint32(O)>>(uint(a7)%32))^O)&a8*a9^O
bb=16
P= *_i32(a,uint32(f)+8)
Q=(int32(uint32(P)>>(uint(aY)%32))^P)&aZ*a0^P
R=(int32(uint32(Q)>>(uint(a1)%32))^Q)&a2*a3^Q
S=(int32(uint32(R)>>(uint(a4)%32))^R)&a5*a6^R
bc=(int32(uint32(S)>>(uint(a7)%32))^S)&a8*a9^S
*_i32(a,uint32(t))=cs^(ba<<(uint(bb)%32)|bc&65535)
ct= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=ct^(ba&-65536|int32(uint32(bc)>>(uint(bb)%32)))
m.G0=f+16
Fn2847(m,l0)
a=m.M
bd=p+d
T=aF-d
if uint32(d)<=uint32(l2+T){p=bd
aF=T
goto h
}
aE=bd
z=0-T
c:if uint32(z)<uint32(l2){e=aE
o=z
goto g
}
goto f
b:be=d-g
if uint32(A)<uint32(be){goto m
}
c=be
n:cu=m.G0
b=cu-16
m.G0=b
if g==0{goto o
}
if c==0{goto a
}
*_i64(a,uint32(b)+8)=0
bM=g&7
bN=8-bM
if uint32(bN)<uint32(c){goto p
}
j=c
q:if j!=0{goto r
}
s:k=l0+g&-8
cz= *_i32(a,uint32(k))
al= *_i32(a,uint32(b)+12)
bO=1
bP=572662306
bQ=3
am=(int32(uint32(al)>>(uint(bO)%32))^al)&bP*bQ^al
bR=2
bS=202116108
bT=5
an=(int32(uint32(am)>>(uint(bR)%32))^am)&bS*bT^am
bU=4
bV=15728880
bW=17
ao=(int32(uint32(an)>>(uint(bU)%32))^an)&bV*bW^an
bX=8
bY=65280
bZ=257
b0=(int32(uint32(ao)>>(uint(bX)%32))^ao)&bY*bZ^ao
b1=16
ap= *_i32(a,uint32(b)+8)
aq=(int32(uint32(ap)>>(uint(bO)%32))^ap)&bP*bQ^ap
ar=(int32(uint32(aq)>>(uint(bR)%32))^aq)&bS*bT^aq
as=(int32(uint32(ar)>>(uint(bU)%32))^ar)&bV*bW^ar
b2=(int32(uint32(as)>>(uint(bX)%32))^as)&bY*bZ^as
*_i32(a,uint32(k))=cz^(b0<<(uint(b1)%32)|b2&65535)
cA= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=cA^(b0&-65536|int32(uint32(b2)>>(uint(b1)%32)))
b3=c-j
if b3==0{goto a
}
y=b3
l=k+12
at=e+j
t: *_i64(a,uint32(b)+8)=0
b4=8
if uint32(b4)<=uint32(y){goto u
}
n=y
v:if n!=0{goto w
}
x:au=4
b5=l-au
cB= *_i32(a,uint32(b5))
av= *_i32(a,uint32(b)+12)
b6=1
b7=572662306
b8=3
aw=(int32(uint32(av)>>(uint(b6)%32))^av)&b7*b8^av
b9=2
ca=202116108
cb=5
ax=(int32(uint32(aw)>>(uint(b9)%32))^aw)&ca*cb^aw
cc=15728880
cd=17
ay=(int32(uint32(ax)>>(uint(au)%32))^ax)&cc*cd^ax
az=8
ce=65280
cf=257
cg=(int32(uint32(ay)>>(uint(az)%32))^ay)&ce*cf^ay
ch=16
aA= *_i32(a,uint32(b)+8)
aB=(int32(uint32(aA)>>(uint(b6)%32))^aA)&b7*b8^aA
aC=(int32(uint32(aB)>>(uint(b9)%32))^aB)&ca*cb^aB
aD=(int32(uint32(aC)>>(uint(au)%32))^aC)&cc*cd^aC
ci=(int32(uint32(aD)>>(uint(az)%32))^aD)&ce*cf^aD
*_i32(a,uint32(b5))=cB^(cg<<(uint(ch)%32)|ci&65535)
cC= *_i32(a,uint32(l))
*_i32(a,uint32(l))=cC^(cg&-65536|int32(uint32(ci)>>(uint(ch)%32)))
cj=y-n
if cj!=0{y=cj
l=l+az
at=n+at
goto t
}
a:m.G0=b+16
cD= *_i32(a,uint32(l0)+204)
ck=cD+c
*_i32(a,uint32(l0)+204)=ck
cl=e+c
cm=o+c
if d!=ck{aE=cl
z=cm
goto c
}
Fn2847(m,l0)
a=m.M
*_i32(a,uint32(l0)+204)=0
aE=cl
z=cm
goto c
i:h=l0
q=p
aH=aG
y:cq= *_i32(a,uint32(h))
r=4
B= *_i32(a,uint32(q+r))
C=1
aI=572662306
aJ=3
D=(int32(uint32(B)>>(uint(C)%32))^B)&aI*aJ^B
aK=2
aL=202116108
aM=5
E=(int32(uint32(D)>>(uint(aK)%32))^D)&aL*aM^D
aN=15728880
aO=17
F=(int32(uint32(E)>>(uint(r)%32))^E)&aN*aO^E
s=8
aP=65280
aQ=257
aR=(int32(uint32(F)>>(uint(s)%32))^F)&aP*aQ^F
aS=16
G= *_i32(a,uint32(q))
H=(int32(uint32(G)>>(uint(C)%32))^G)&aI*aJ^G
I=(int32(uint32(H)>>(uint(aK)%32))^H)&aL*aM^H
J=(int32(uint32(I)>>(uint(r)%32))^I)&aN*aO^I
aT=(int32(uint32(J)>>(uint(s)%32))^J)&aP*aQ^J
*_i32(a,uint32(h))=cq^(aR<<(uint(aS)%32)|aT&65535)
aU=h+r
cr= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=cr^(aR&-65536|int32(uint32(aT)>>(uint(aS)%32)))
aV=aH-C
if aV!=0{h=h+s
q=q+s
aH=aV
goto y
}
goto j
k:base.MemoryCopy(m,f+8,p+aW,aX)
goto l
m:c=A
goto n
o:bf=int32(uint32(c)>>3)
if 0<=bf-1{goto z
}
A: *_i64(a,uint32(b)+8)=0
bv=c& -8
bw=c&7
if bw!=0{goto B
}
C:x=l0+bv
cx= *_i32(a,uint32(x))
ad= *_i32(a,uint32(b)+12)
bx=1
by=572662306
bz=3
ae=(int32(uint32(ad)>>(uint(bx)%32))^ad)&by*bz^ad
bA=2
bB=202116108
bC=5
af=(int32(uint32(ae)>>(uint(bA)%32))^ae)&bB*bC^ae
bD=4
bE=15728880
bF=17
ag=(int32(uint32(af)>>(uint(bD)%32))^af)&bE*bF^af
bG=8
bH=65280
bI=257
bJ=(int32(uint32(ag)>>(uint(bG)%32))^ag)&bH*bI^ag
bK=16
ah= *_i32(a,uint32(b)+8)
ai=(int32(uint32(ah)>>(uint(bx)%32))^ah)&by*bz^ah
aj=(int32(uint32(ai)>>(uint(bA)%32))^ai)&bB*bC^ai
ak=(int32(uint32(aj)>>(uint(bD)%32))^aj)&bE*bF^aj
bL=(int32(uint32(ak)>>(uint(bG)%32))^ak)&bH*bI^ak
*_i32(a,uint32(x))=cx^(bJ<<(uint(bK)%32)|bL&65535)
cy= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=cy^(bJ&-65536|int32(uint32(bL)>>(uint(bK)%32)))
goto a
z:i=l0
u=e
bg=bf
D:cv= *_i32(a,uint32(i))
v=4
U= *_i32(a,uint32(u+v))
V=1
bh=572662306
bi=3
W=(int32(uint32(U)>>(uint(V)%32))^U)&bh*bi^U
bj=2
bk=202116108
bl=5
X=(int32(uint32(W)>>(uint(bj)%32))^W)&bk*bl^W
bm=15728880
bn=17
Y=(int32(uint32(X)>>(uint(v)%32))^X)&bm*bn^X
w=8
bo=65280
bp=257
bq=(int32(uint32(Y)>>(uint(w)%32))^Y)&bo*bp^Y
br=16
Z= *_i32(a,uint32(u))
aa=(int32(uint32(Z)>>(uint(V)%32))^Z)&bh*bi^Z
ab=(int32(uint32(aa)>>(uint(bj)%32))^aa)&bk*bl^aa
ac=(int32(uint32(ab)>>(uint(v)%32))^ab)&bm*bn^ab
bs=(int32(uint32(ac)>>(uint(w)%32))^ac)&bo*bp^ac
*_i32(a,uint32(i))=cv^(bq<<(uint(br)%32)|bs&65535)
bt=i+v
cw= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=cw^(bq&-65536|int32(uint32(bs)>>(uint(br)%32)))
bu=bg-V
if bu!=0{i=i+w
u=u+w
bg=bu
goto D
}
goto A
B:base.MemoryCopy(m,b+8,e+bv,bw)
goto C
p:j=bN
goto q
r:base.MemoryCopy(m,b+8|bM,e,j)
goto s
u:n=b4
goto v
w:base.MemoryCopy(m,b+8,at,n)
goto x
}
func Fn2899(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,l,n,g,b,A,c,o,d,B,p,C,q,D,r int32
var h,i,s,t,j,u,v,E,w,x,y,z,k int32
e=0
f= *_i32(a,uint32(l0))
if l2==e{k=f
goto a
}
l=l2&3
if 4<=uint32(l2){goto b
}
s=f
t=e
c:j=l1+t
u=s
v=l
d:E=int32(*_u8(a,uint32(j)))
w=(u+E)*1025
x=int32(uint32(w)>>6)^w
y=1
z=v-y
if z!=0{j=j+y
u=x
v=z
goto d
}
k=x
a: *_i32(a,uint32(l0))=k
return
b:n=f
g=e
e:b=l1+g
A=int32(*_u8(a,uint32(b)))
c=1025
o=(n+A)*c
d=6
B=int32(*_u8(a,uint32(b+1)))
p=(int32(uint32(o)>>(uint(d)%32))^o+B)*c
C=int32(*_u8(a,uint32(b+2)))
q=(int32(uint32(p)>>(uint(d)%32))^p+C)*c
D=int32(*_u8(a,uint32(b+3)))
r=(int32(uint32(q)>>(uint(d)%32))^q+D)*c
h=int32(uint32(r)>>(uint(d)%32))^r
i=g+4
if l2&-4!=i{n=h
g=i
goto e
}
if l==0{k=h
goto a
}
s=h
t=i
goto c
}
func Fn2906(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,c,y,aW,z,A,B,aX,aY,C,aZ,a0,D,a1,a2,E int32
var a3,a4,F,a5,a6,G,a7,a8,H,a9,ba,I,bb,bc,J,bd int32
var be,K,bf,bg,L,bh,bi,N,bj,bk,O,bl,bm,P,bn,bo int32
var Q,bp,bq,R,br,bs,S,n,o,p,T,q,e,bt,bu,U int32
var V,r,bv,bw,W,X,bx,by,Y,Z,aa,ab,bz,f,ac,ad int32
var ae,bA,af,bB,ag,bC,ah,ai,bD,bE,bF,aj,ak,bG,bH,g int32
var h,b,al,am,bI,bJ,an,bK,bL,ao,bM,bN,ap,bO,bP,aq int32
var bQ,bR,ar,bS,bT,as,bU,bV,at,bW,bX,au,bY,bZ,av,b0 int32
var b1,aw,b2,b3,ax,b4,b5,ay,b6,b7,az,b8,b9,aA,ca,cb int32
var aB,cc,cd,aC,s,t,u,aD,v,i,ce,cf,aE,aF,w,cg int32
var ch,aG,aH,ci,cj,aI,aJ,aK,aL,ck,j,aM,aN,aO,cl,aP int32
var cm,aQ,cn,aR,aS,co,cp,cq,aT,aU,aV,k,l,x int32
d=int32(*_u8(a,uint32(l0)+80))
if d!=0{goto b
}
g=l1
c:h=l1+l2
if uint32(g+16)<=uint32(h){goto d
}
k=g
e:if uint32(h)<=uint32(k){goto f
}
l=h-k
if l==0{x=l
goto a
}
base.MemoryCopy(m,l0- -64,k,l)
x=l
a: *_u8(a,uint32(l0)+80)=uint8(x)
f:return
b:c=l0- -64
y=c+d
if uint32(l2+d)<=15{goto g
}
z=16-d
if z!=0{goto h
}
i:A=0
B=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(l0)+16)=uint8(B)
aX=int32(*_u8(a,uint32(l0)))
aY=B^aX
*_u8(a,uint32(l0)+32)=uint8(aY)
C=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(l0)+17)=uint8(C)
aZ=int32(*_u8(a,uint32(l0)+1))
a0=C^aZ
*_u8(a,uint32(l0)+33)=uint8(a0)
D=int32(*_u8(a,uint32(c)+2))
*_u8(a,uint32(l0)+18)=uint8(D)
a1=int32(*_u8(a,uint32(l0)+2))
a2=D^a1
*_u8(a,uint32(l0)+34)=uint8(a2)
E=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(l0)+19)=uint8(E)
a3=int32(*_u8(a,uint32(l0)+3))
a4=E^a3
*_u8(a,uint32(l0)+35)=uint8(a4)
F=int32(*_u8(a,uint32(c)+4))
*_u8(a,uint32(l0)+20)=uint8(F)
a5=int32(*_u8(a,uint32(l0)+4))
a6=F^a5
*_u8(a,uint32(l0)+36)=uint8(a6)
G=int32(*_u8(a,uint32(c)+5))
*_u8(a,uint32(l0)+21)=uint8(G)
a7=int32(*_u8(a,uint32(l0)+5))
a8=G^a7
*_u8(a,uint32(l0)+37)=uint8(a8)
H=int32(*_u8(a,uint32(c)+6))
*_u8(a,uint32(l0)+22)=uint8(H)
a9=int32(*_u8(a,uint32(l0)+6))
ba=H^a9
*_u8(a,uint32(l0)+38)=uint8(ba)
I=int32(*_u8(a,uint32(c)+7))
*_u8(a,uint32(l0)+23)=uint8(I)
bb=int32(*_u8(a,uint32(l0)+7))
bc=I^bb
*_u8(a,uint32(l0)+39)=uint8(bc)
J=int32(*_u8(a,uint32(c)+8))
*_u8(a,uint32(l0)+24)=uint8(J)
bd=int32(*_u8(a,uint32(l0)+8))
be=J^bd
*_u8(a,uint32(l0)+40)=uint8(be)
K=int32(*_u8(a,uint32(c)+9))
*_u8(a,uint32(l0)+25)=uint8(K)
bf=int32(*_u8(a,uint32(l0)+9))
bg=K^bf
*_u8(a,uint32(l0)+41)=uint8(bg)
L=int32(*_u8(a,uint32(c)+10))
*_u8(a,uint32(l0)+26)=uint8(L)
bh=int32(*_u8(a,uint32(l0)+10))
bi=L^bh
*_u8(a,uint32(l0)+42)=uint8(bi)
N=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(l0)+27)=uint8(N)
bj=int32(*_u8(a,uint32(l0)+11))
bk=N^bj
*_u8(a,uint32(l0)+43)=uint8(bk)
O=int32(*_u8(a,uint32(c)+12))
*_u8(a,uint32(l0)+28)=uint8(O)
bl=int32(*_u8(a,uint32(l0)+12))
bm=O^bl
*_u8(a,uint32(l0)+44)=uint8(bm)
P=int32(*_u8(a,uint32(c)+13))
*_u8(a,uint32(l0)+29)=uint8(P)
bn=int32(*_u8(a,uint32(l0)+13))
bo=P^bn
*_u8(a,uint32(l0)+45)=uint8(bo)
Q=int32(*_u8(a,uint32(c)+14))
*_u8(a,uint32(l0)+30)=uint8(Q)
bp=int32(*_u8(a,uint32(l0)+14))
bq=Q^bp
*_u8(a,uint32(l0)+46)=uint8(bq)
R=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(l0)+31)=uint8(R)
br=int32(*_u8(a,uint32(l0)+15))
bs=R^br
*_u8(a,uint32(l0)+47)=uint8(bs)
n=A
p=A
S=n
o=p
j:T=S&255
q=0
k:e=l0+q
bt=int32(*_u8(a,uint32(T)+uint32(_consts[8])))
bu=int32(*_u8(a,uint32(e)))
U=bt^bu
*_u8(a,uint32(e))=uint8(U)
V=e+1
r=255
bv=int32(*_u8(a,uint32(U&r)+uint32(_consts[8])))
bw=int32(*_u8(a,uint32(V)))
W=bv^bw
*_u8(a,uint32(V))=uint8(W)
X=e+2
bx=int32(*_u8(a,uint32(W&r)+uint32(_consts[8])))
by=int32(*_u8(a,uint32(X)))
Y=bx^by
*_u8(a,uint32(X))=uint8(Y)
Z=Y&r
aa=q+3
if aa!=48{T=Z
q=aa
goto k
}
ab=o+1
if ab!=18{n=Z+o
p=ab
S=n
o=p
goto j
}
bz=int32(*_u8(a,uint32(l0)+63))
f=0
ac=bz
l:ad=l0+f
ae=ad+48
bA=int32(*_u8(a,uint32(ae)))
af=c+f
bB=int32(*_u8(a,uint32(af)))
ag=255
bC=int32(*_u8(a,uint32(bB^ac&ag)+uint32(_consts[8])))
ah=bA^bC
*_u8(a,uint32(ae))=uint8(ah)
ai=ad+49
bD=int32(*_u8(a,uint32(ai)))
bE=int32(*_u8(a,uint32(af+1)))
bF=int32(*_u8(a,uint32((bE^ah)&ag)+uint32(_consts[8])))
aj=bD^bF
*_u8(a,uint32(ai))=uint8(aj)
ak=f+2
if ak!=16{f=ak
ac=aj
goto l
}
bG=int32(*_u8(a,uint32(l0)+80))
bH=0
*_u8(a,uint32(l0)+80)=uint8(bH)
g=l1-bG+16
goto c
g:if l2!=0{goto m
}
n:aW=int32(*_u8(a,uint32(l0)+80))
x=aW+l2
goto a
m:base.MemoryCopy(m,y,l1,l2)
goto n
h:base.MemoryCopy(m,y,l1,z)
goto i
d:b=g
o:al=0
am=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0)+16)=uint8(am)
bI=int32(*_u8(a,uint32(l0)))
bJ=am^bI
*_u8(a,uint32(l0)+32)=uint8(bJ)
an=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(l0)+17)=uint8(an)
bK=int32(*_u8(a,uint32(l0)+1))
bL=an^bK
*_u8(a,uint32(l0)+33)=uint8(bL)
ao=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(l0)+18)=uint8(ao)
bM=int32(*_u8(a,uint32(l0)+2))
bN=ao^bM
*_u8(a,uint32(l0)+34)=uint8(bN)
ap=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(l0)+19)=uint8(ap)
bO=int32(*_u8(a,uint32(l0)+3))
bP=ap^bO
*_u8(a,uint32(l0)+35)=uint8(bP)
aq=int32(*_u8(a,uint32(b)+4))
*_u8(a,uint32(l0)+20)=uint8(aq)
bQ=int32(*_u8(a,uint32(l0)+4))
bR=aq^bQ
*_u8(a,uint32(l0)+36)=uint8(bR)
ar=int32(*_u8(a,uint32(b)+5))
*_u8(a,uint32(l0)+21)=uint8(ar)
bS=int32(*_u8(a,uint32(l0)+5))
bT=ar^bS
*_u8(a,uint32(l0)+37)=uint8(bT)
as=int32(*_u8(a,uint32(b)+6))
*_u8(a,uint32(l0)+22)=uint8(as)
bU=int32(*_u8(a,uint32(l0)+6))
bV=as^bU
*_u8(a,uint32(l0)+38)=uint8(bV)
at=int32(*_u8(a,uint32(b)+7))
*_u8(a,uint32(l0)+23)=uint8(at)
bW=int32(*_u8(a,uint32(l0)+7))
bX=at^bW
*_u8(a,uint32(l0)+39)=uint8(bX)
au=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(l0)+24)=uint8(au)
bY=int32(*_u8(a,uint32(l0)+8))
bZ=au^bY
*_u8(a,uint32(l0)+40)=uint8(bZ)
av=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(l0)+25)=uint8(av)
b0=int32(*_u8(a,uint32(l0)+9))
b1=av^b0
*_u8(a,uint32(l0)+41)=uint8(b1)
aw=int32(*_u8(a,uint32(b)+10))
*_u8(a,uint32(l0)+26)=uint8(aw)
b2=int32(*_u8(a,uint32(l0)+10))
b3=aw^b2
*_u8(a,uint32(l0)+42)=uint8(b3)
ax=int32(*_u8(a,uint32(b)+11))
*_u8(a,uint32(l0)+27)=uint8(ax)
b4=int32(*_u8(a,uint32(l0)+11))
b5=ax^b4
*_u8(a,uint32(l0)+43)=uint8(b5)
ay=int32(*_u8(a,uint32(b)+12))
*_u8(a,uint32(l0)+28)=uint8(ay)
b6=int32(*_u8(a,uint32(l0)+12))
b7=ay^b6
*_u8(a,uint32(l0)+44)=uint8(b7)
az=int32(*_u8(a,uint32(b)+13))
*_u8(a,uint32(l0)+29)=uint8(az)
b8=int32(*_u8(a,uint32(l0)+13))
b9=az^b8
*_u8(a,uint32(l0)+45)=uint8(b9)
aA=int32(*_u8(a,uint32(b)+14))
*_u8(a,uint32(l0)+30)=uint8(aA)
ca=int32(*_u8(a,uint32(l0)+14))
cb=aA^ca
*_u8(a,uint32(l0)+46)=uint8(cb)
aB=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(l0)+31)=uint8(aB)
cc=int32(*_u8(a,uint32(l0)+15))
cd=aB^cc
*_u8(a,uint32(l0)+47)=uint8(cd)
s=al
u=al
aC=s
t=u
p:aD=aC&255
v=0
q:i=l0+v
ce=int32(*_u8(a,uint32(aD)+uint32(_consts[8])))
cf=int32(*_u8(a,uint32(i)))
aE=ce^cf
*_u8(a,uint32(i))=uint8(aE)
aF=i+1
w=255
cg=int32(*_u8(a,uint32(aE&w)+uint32(_consts[8])))
ch=int32(*_u8(a,uint32(aF)))
aG=cg^ch
*_u8(a,uint32(aF))=uint8(aG)
aH=i+2
ci=int32(*_u8(a,uint32(aG&w)+uint32(_consts[8])))
cj=int32(*_u8(a,uint32(aH)))
aI=ci^cj
*_u8(a,uint32(aH))=uint8(aI)
aJ=aI&w
aK=v+3
if aK!=48{aD=aJ
v=aK
goto q
}
aL=t+1
if aL!=18{s=aJ+t
u=aL
aC=s
t=u
goto p
}
ck=int32(*_u8(a,uint32(l0)+63))
j=0
aM=ck
r:aN=l0+j
aO=aN+48
cl=int32(*_u8(a,uint32(aO)))
aP=b+j
cm=int32(*_u8(a,uint32(aP)))
aQ=255
cn=int32(*_u8(a,uint32(cm^aM&aQ)+uint32(_consts[8])))
aR=cl^cn
*_u8(a,uint32(aO))=uint8(aR)
aS=aN+49
co=int32(*_u8(a,uint32(aS)))
cp=int32(*_u8(a,uint32(aP+1)))
cq=int32(*_u8(a,uint32((cp^aR)&aQ)+uint32(_consts[8])))
aT=co^cq
*_u8(a,uint32(aS))=uint8(aT)
aU=j+2
if aU!=16{j=aU
aM=aT
goto r
}
aV=b+16
if uint32(b+32)<=uint32(h){b=aV
goto o
}
k=aV
goto e
}
func Fn3152(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,p,q,r,f,s,d,g,t,u,v,b,w,x int32
var h,i,j,y,e,k,z,c,A,B int32
var C int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
Fn3096(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
f= *_i32(a,uint32(l0)+16)
Fn3096(m,f-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= *_i32(a,uint32(f-8))
if d==0{goto f
}
u= *_i32(a,uint32(d)+64)
v= *_i32(a,uint32(u)+8)
b=m.T0[v].(func(*base.Module,int32)int32)(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto b
}
x=int32(*_u8(a,uint32(b)+8))
if x==0{goto b
}
h= *_i32(a,uint32(b)+8)
if h&65280==0{c=b
goto c
}
if h&255==10{goto g
}
e=b
h:k= *_i32(a,uint32(e))
z= *_i32(a,uint32(k))
*_i32(a,uint32(k))=z+1
c=e
c:C= *_i64(a,uint32(c))
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=A
*_i64(a,uint32(l1))=C
b:B=m.G0
m.G0=B+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:g=0
Fn13876(m,g,8641336,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:i= *_i32(a,uint32(b))
j=i+8
y=int32(*_u8(a,uint32(i)+17))
if y==0{c=j
goto c
}
e=j
goto h
}
func Fn3358(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,b,n,o,p,q,f,r,s,t,g,u,v,h,w int32
var c,i,x,j,y,z,d,k int32
var A int64
e=0
l=m.G0
b=l-32
m.G0=b
*_i32(a,uint32(b)+20)=e
Fn3096(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if p==8{goto d
}
f=0
e:r=Fn11539(m,o,f,8805101,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
A= *_i64(a,uint32(b)+24)
if 24<=uint64(A){goto f
}
v= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(v))
Fn3096(m,h-16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= *_i32(a,uint32(h-8))
if c==0{goto g
}
j= *_i32(a,uint32(b)+24)
if 23<uint32(j){d=0
goto c
}
y=int32(*_u8(a,uint32(c)+140))
if y&8!=0{d=1
goto c
}
z=int32(*_u8(a,uint32(c+j)+100))
d=base.B2i32(z!=0)
c:if d!=0{goto h
}
k=2
i: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+32
return
a:return
d:f=l0+16
goto e
f:t=int32(*_u8(a,uint32(l0)+24))
if t==8{goto j
}
g=2
k:Fn11511(m,g,9015892,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
j:g=1
goto k
g:i=0
Fn13876(m,i,8684739,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:k=3
goto i
}
func Fn3360(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,b,l,n,o,p,f,q,r,s,g,t,u,h,v int32
var c,i,w,d,j,x,y,z int32
var A int64
e=0
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+20)=e
Fn3096(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if o==8{goto d
}
f=0
e:q=Fn11539(m,n,f,8805101,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
A= *_i64(a,uint32(b)+24)
if uint64(A-8)<=18446744073709551608{goto f
}
u= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(u))
Fn3096(m,h-16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(h-8))
if c==0{goto g
}
d= *_i32(a,uint32(b)+24)
if 6<uint32(d-1){goto c
}
j=int32(*_u16(a,uint32(c)+141))
if d==int32(uint32(j)>>3)&15{goto c
}
x=j&65415|d<<3
*_u16(a,uint32(c)+141)=uint16(x)
y=int32(*_u8(a,uint32(c)+140))
z=y&253
*_u8(a,uint32(c)+140)=uint8(z)
c: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
d:f=l0+16
goto e
f:s=int32(*_u8(a,uint32(l0)+24))
if s==8{goto h
}
g=2
i:Fn11511(m,g,8808827,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
h:g=1
goto i
g:i=0
Fn13876(m,i,8684739,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn3362(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,n,b,o,p,q,r,g,s,t,u,h,v,w,i,x int32
var c,j,y,d,k,l,e,z,A,B int32
var C int64
f=0
n=m.G0
b=n-32
m.G0=b
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if q==8{goto c
}
g=0
d:s=Fn11539(m,p,g,8805101,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
C= *_i64(a,uint32(b)+24)
if uint64(C-8)<=18446744073709551608{goto e
}
w= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(w))
Fn3096(m,i-16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= *_i32(a,uint32(i-8))
if c==0{goto f
}
d=int32(*_u8(a,uint32(b)+24))
k=7
if uint32(k)<=uint32(d){goto g
}
l=d
h:if d!=0{goto i
}
e=1
j:z=int32(*_u8(a,uint32(c)+143))
if e!=z{goto k
}
l: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:g=l0+16
goto d
e:u=int32(*_u8(a,uint32(l0)+24))
if u==8{goto m
}
h=2
n:Fn11511(m,h,9374125,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
m:h=1
goto n
f:j=0
Fn13876(m,j,8684739,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:l=k
goto h
i:e=l
goto j
k: *_u8(a,uint32(c)+143)=uint8(e)
A=int32(*_u8(a,uint32(c)+140))
B=A&253
*_u8(a,uint32(c)+140)=uint8(B)
goto l
}
func Fn3566(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,t,g,u,h,v,f,w,i,x,y,j,k,l int32
var n,z,o,A,p,q,B,C,D,c,d,E int32
var F,r int64
e=0
s=m.G0
b=s-16
m.G0=b
Fn3096(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=1
u= *_i32(a,uint32(l0)+28)
if u!=g{goto d
}
f=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
i=1
x=Fn11526(m,f,b+8,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto c
}
j=f
k=i
l=9
f:n=0
Fn11503(m,l,k,n,n,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c:o= *_i32(a,uint32(l0)+16)
Fn3096(m,o-16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p= *_i32(a,uint32(o-8))
if p==0{goto g
}
r= *_i64(a,uint32(b)+8)
if 6<=uint64(base.I64_rotl(r,int64(36))-1){goto h
}
D=m.G0
c=D-16
m.G0=c
*_i32(a,uint32(c)+12)=0
d=Fn33911(m,p,c+12)
a=m.M
if d!=0{goto i
}
j:m.G0=c+16
goto b
d:h=1
Fn11502(m,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=e
k=e
l=g
goto f
e:F= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=F
goto c
g:q=0
Fn13876(m,q,8664634,q)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:Fn11511(m,1,9288690,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i: *_i32(a,uint32(d)+24)=base.I32_wrap_i64(r)
E= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=E|16
goto j
}
func Fn3572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,u,d int64
var v,b,h,w,i,x,j,c,k,l,n,y,z,o,p,q int32
var r,A,s,B,e,C,D,t int32
f=0
v=m.G0
b=v-16
m.G0=b
*_i64(a,uint32(b))=f
h=1
w= *_i32(a,uint32(l0)+28)
if w!=h{goto c
}
c=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k==6{goto d
}
if k==4{goto e
}
n=1
y=Fn11533(m,c,b+12,b,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto f
}
o=n
p=c
q=9
r=28
g:Fn11503(m,q,o,0,r,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
t= -1
h:m.G0=b+16
return t
b:C=Fn3575(m,l1,e,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
t=C
goto h
f:u= *_i64(a,uint32(b))
B= *_i32(a,uint32(b)+12)
e=B
d=u
goto b
d:s= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=s
e=s
d=f
goto b
c:i=1
Fn11502(m,i,i)
a=m.M
x=m.ExcPending
if x==0{j=0
o=j
p=0
q=h
r=j
goto g
}
a:return 0
e:l=0
*_i32(a,uint32(b)+12)=l
g= *_i64(a,uint32(c))
*_i64(a,uint32(b))=g
e=l
d=g
goto b
}
func Fn3590(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,u,f,v,d,w,g,x,y,e,z,A,h int32
var i,B,j,k,l,n,o,p,q,C,r,D,E,F int32
var G int64
c=0
s=m.G0
b=s-16
m.G0=b
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+28)
if u!=2{goto d
}
d=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
g=1
x=Fn11526(m,d,b+8,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto b
}
j=d
k=g
l=0
f:n=l
o=j
p=k
q=9
g:Fn11503(m,q,p,0,n,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h:m.G0=b+16
return
a:return
c:D= *_i32(a,uint32(b)+8)
E=Fn34588(m,D,r+20)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(E)
goto h
d:f=2
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n=0
o=c
p=c
q=1
goto g
b:e=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==6{goto i
}
h=2
i=Fn11520(m,e,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i!=0{r=i
goto c
}
j=e
k=h
l=4
goto f
e:G= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=G
goto b
i:A= *_i32(a,uint32(e))
r=A
goto c
}
func Fn3846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,d,b,B,C,D,E,g,f,o,e,p,q,F,G,r int32
var l,s,H,h,t,i,u,I,v,J,w,K,c,L,N,O int32
var j,n,k,P,Q,R,S,x,y,T,U,z,V int32
_,_=D,N
A=m.G0
d=A-32
m.G0=d
b= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l1)+56)
if B==27{goto e
}
f:g= *_i32(a,uint32(b)+4)
if g==0{goto a
}
if l2==g{goto a
}
f= *_i32(a,uint32(g)+24)
o=511
e= *_i32(a,uint32(l2)+24)
p=261632
q=133955584
F= *_i32(a,uint32(l2)+8)
if F==0{l=f&o+e&o|(f&p+e&p|(f&q+e&q|e&-134217728))
goto b
}
G= *_i32(a,uint32(b)+12)
if G==1{l=e|f
goto b
}
if uint32(e)<uint32(f){goto g
}
r=e
h:l=r
b: *_i32(a,uint32(l2)+24)=l
a:s= *_i32(a,uint32(b))
if s!=0{goto i
}
j: *_i32(a,uint32(b)+4)=l2
h=l2
k:t= *_i32(a,uint32(h)+16)
if t!=0{h=t
goto k
}
*_i32(a,uint32(b))=h
i= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+8)=i
if i!=0{goto l
}
w=0
m: *_i32(a,uint32(b)+16)=w
*_i32(a,uint32(b)+12)=1
if g!=0{goto n
}
K= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(K)+4)
L= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(d)+4)=c+8
*_i32(a,uint32(d))=21374448
N=Fn3805(m,L,9557548,d)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
j= *_i32(a,uint32(c)+44)
n= *_i32(a,uint32(c)+40)
if n!=0{goto o
}
p:if j!=0{goto q
}
r:k= *_i32(a,uint32(c)+48)
P= *_i32(a,uint32(k))
if c==P{goto s
}
t:R= *_i32(a,uint32(k)+4)
if c==R{goto u
}
v:Fn3827(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
x= *_i32(a,uint32(l0)+20)
y=x-52
T= *_i32(a,uint32(l0)+12)
if uint32(y)<=uint32(T){goto d
}
U= *_i32(a,uint32(l0)+16)
if uint32(U)<=uint32(y){goto d
}
z=1
*_u8(a,uint32(x-z))=uint8(z)
d:V=1
*_u8(a,uint32(b)+25)=uint8(V)
n:m.G0=d+32
return 0
e:C= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(d)+16)=21374448
D=Fn3805(m,C,8720978,d+16)
a=m.M
E=m.ExcPending
if E==0{goto f
}
c:return 0
g:r=f
goto h
i:H= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(H)+28)=s
goto j
l:u= *_i32(a,uint32(i)+24)
I= *_i32(a,uint32(i))
if I==7{goto w
}
v=u*36+21374400
x:J= *_i32(a,uint32(v)+16)
w=J
goto m
w:v=u*36+21373696
goto x
o: *_i32(a,uint32(n)+44)=j
goto p
q: *_i32(a,uint32(j)+40)=n
goto r
s:Q= *_i32(a,uint32(c)+40)
*_i32(a,uint32(k))=Q
goto t
u: *_i32(a,uint32(k)+4)=j
goto v
}
func Fn3857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,n,i,o,j,k,b,p,q,g,e,h,r,l int32
var s,t,u,v,w,x int32
c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(c)+4)
d= *_i32(a,uint32(f)+24)
n= *_i32(a,uint32(c)+8)
if n!=0{goto b
}
k=d&133955584+262144|d&-133955585
c: *_i32(a,uint32(f)+24)=k
d:b=Fn3826(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(g)+4)
if e!=0{goto f
}
*_i32(a,uint32(g))=b
l=g
g: *_i32(a,uint32(l)+4)=b
*_i32(a,uint32(b))=3
s= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=s
t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(t)+4)
v=Fn3909(m,l1,b+8,u)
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
b:if d&133955584!=0{goto d
}
i=262144
o= *_i32(a,uint32(c)+12)
if o!=1{goto h
}
j=d|i
i:k=j
goto c
h:j=i
goto i
a:return 0
e:q=0
*_u8(a,uint32(l0)+160)=uint8(q)
*_i32(a,uint32(l0)+164)=2
return 1
f:h= *_i32(a,uint32(e)+40)
if h!=0{goto j
}
k: *_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(e)+40)=b
r= *_i32(a,uint32(c)+4)
l=r
goto g
j: *_i32(a,uint32(h)+44)=b
goto k
}
func Fn4305(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,d,F,b,q,r,e,f,s,t,u,v,g,G,w,h int32
var H,I,x,y,z,A,B,J,K,C,L,N,D,c,i,O int32
var j,k,P,l,n,Q,o,E,R int32
_=I
p= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(p)+8)
if d==0{goto b
}
F= *_i32(a,uint32(p))
b=F+d<<2-4
q=d
g:r= *_i32(a,uint32(b))
e= *_i32(a,uint32(r)+12)
f= *_i32(a,uint32(r)+4)
s= *_i32(a,uint32(l1)+40)
if f!=s{goto c
}
if e!=2{goto c
}
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+8)
if u==0{goto a
}
v=u
g=t
h:G= *_i32(a,uint32(g))
w= *_i32(a,uint32(G+v<<2-4))
h= *_i32(a,uint32(w)+4)
switch h-113{case 0,29,30,32,41,42,43,44:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto a
default:}
switch h-44{case 0,9:goto d
default:}
a:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(A)+8)
if B!=0{goto i
}
C=0
j:if C!=z{goto k
}
D=z
l:c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c)+8)
if i!=0{goto m
}
e:return
b:return
n:Fn4265(m,l0,l1,1)
a=m.M
R=m.ExcPending
if R!=0{goto o
}
goto b
c:n=2
if 197<uint32(f){o=n
goto f
}
if 7<uint32(e){o=n
goto f
}
Q= *_i32(a,uint32(f<<5+27810752+e<<2))
o=base.B2i32(Q&n!=0)
f:if o&1==0{goto p
}
goto n
d:if s==h{goto q
}
r:I=Fn3750(m,g)
a=m.M
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(x)+8)
if y!=0{v=y
g=x
goto h
}
goto a
q:H= *_i32(a,uint32(w)+12)
if H==2{goto a
}
goto r
i:J= *_i32(a,uint32(A))
K= *_i32(a,uint32(J+B<<2-4))
C=K
goto j
k:Fn4265(m,l0,l1,22)
a=m.M
L=m.ExcPending
if L==0{N= *_i32(a,uint32(b))
D=N
goto l
}
o:return
m:O= *_i32(a,uint32(c))
j=O+i<<2-4
k=i
s:P= *_i32(a,uint32(j))
if D!=P{goto t
}
*_i32(a,uint32(c)+8)=k-1
goto e
u: *_i32(a,uint32(c)+8)=l
goto e
t:l=k-1
if l!=0{j=j-4
k=l
goto s
}
goto u
p:E=q-1
if E==0{goto b
}
b=b-4
q=E
goto g
}
func Fn4690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var o,p,d,k,q,l,r,g,n,t,u,e,s,h,c,a int32
var i,f,j int32
o=0
p=base.B2i32(l3!=o)
d= *(*int32)(unsafe.Add(b,uint32(l0)))
k= *(*int32)(unsafe.Add(b,uint32(l1)))
q=k& -2
l=d+q
if q==o{goto c
}
if l3==0{c=d
a=l2
i=p
goto a
}
r=l2+l3<<2
g=d
n=l2
d:t=int32(*(*uint8)(unsafe.Add(b,uint32(g+1))))
u=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
*(*int32)(unsafe.Add(b,uint32(n)))=t|u<<8
e=n+4
s=base.B2i32(uint32(e)<uint32(r))
h=g+2
if uint32(l)<=uint32(h){c=h
a=e
i=s
goto a
}
if uint32(e)<uint32(r){g=h
n=e
goto d
}
c=h
a=e
i=s
a:if c!=l{f=c
j=a
goto b
}
if k&1==0{f=c
j=a
goto b
}
if i==0{f=c
j=a
goto b
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
f=l+1
j=a+4
b: *(*int32)(unsafe.Add(b,uint32(l0)))=f
*(*int32)(unsafe.Add(b,uint32(l1)))=d+k-f
return(j-l2)>>2
c:c=d
a=l2
i=p
goto a
}
func Fn4703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,e,b,l,i,f,j,n,g,c,d,o,k,p,q,r int32
var s int32
h=l3-(l0+l1)
if uint32(l2)<uint32(h){goto a
}
e=h
b:if 2<=uint32(e){goto c
}
d:l= *(*int32)(unsafe.Add(a,_consts[10]))
return l
e:i=b+e&-2
if uint32(l3)<uint32(i){goto f
}
f=i
g:j=f-2
n=int32(*_u8(a,uint32(j)))
if n&252==216{goto h
}
g=f
i:c=g-b
if 2<=uint32(c){goto j
}
if g==b{goto k
}
r=int32(*_u8(a,uint32(b)))
s= *_i32(a,uint32(r<<2)+uint32(_consts[11]))
return s
a:e=l2
goto b
c:b=l0+l1&-2
if 1<l3-b{goto e
}
goto d
f:f=l3
goto g
h:g=j
goto i
j:d=Fn11465(m,c,1,24)
a=m.M
o=m.ExcPending
if o!=0{goto l
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto m
}
n:p=0
*_u8(a,uint32(k+c))=uint8(p)
return d
l:return 0
m:base.MemoryCopy(m,k,b,c)
goto n
k:q= *(*int32)(unsafe.Add(a,_consts[10]))
return q
}
func Fn4705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,e,b,l,h,f,n,i,j,c,d,o,k,p,q,r int32
var s int32
g=l3-(l0+l1)
if uint32(l2)<uint32(g){goto a
}
e=g
b:if 2<=uint32(e){goto c
}
d:l= *(*int32)(unsafe.Add(a,_consts[10]))
return l
e:h=b+e&-2
if uint32(l3)<uint32(h){goto f
}
f=h
g:n=int32(*_u8(a,uint32(f-1)))
if n&252==216{goto h
}
i=0
i:j=f+i
c=j-b
if 2<=uint32(c){goto j
}
if j==b{goto k
}
r=int32(*_u8(a,uint32(b)))
s= *_i32(a,uint32(r<<2)+uint32(_consts[11]))
return s
a:e=l2
goto b
c:b=l0+l1&-2
if 1<l3-b{goto e
}
goto d
f:f=l3
goto g
h:i= -2
goto i
j:d=Fn11465(m,c,1,24)
a=m.M
o=m.ExcPending
if o!=0{goto l
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto m
}
n:p=0
*_u8(a,uint32(k+c))=uint8(p)
return d
l:return 0
m:base.MemoryCopy(m,k,b,c)
goto n
k:q= *(*int32)(unsafe.Add(a,_consts[10]))
return q
}
func Fn5583(m*base.Module,l0 int32)int32{a:=m.M
var c,h,l,n,i,f,e,o,g,j,b,d,p,k,q int32
c=Fn37997(m,l0)
a=m.M
if 3<=uint32(c){goto c
}
i=2
if c!=i{b=c
goto a
}
f=i
b:e=f
d:o=int32(*_u8(a,uint32(e+(l0-1))))
switch o-10{case 0,3:goto e
default:}
b=e
a:d=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if b!=0{goto g
}
h:q=0
*_u8(a,uint32(b+k))=uint8(q)
return d
c:h=l0+c
l=int32(*_u8(a,uint32(h-2)))
switch l-10{case 0,3:default:f=c
goto b
}
n=int32(*_u8(a,uint32(h-1)))
f=c-base.B2i32(n==46)
goto b
e:g=1
j=e-g
if uint32(g)<uint32(j){e=j
goto d
}
b=g
goto a
f:return 0
g:base.MemoryCopy(m,k,l0,b)
goto h
}
func Fn5584(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,n,x,c,y,d,b,z,h,e,A,o,B,i,j,p int32
var q,r,f,s,g,t,C,k,u,v,D,E,l,F,G,H int32
var I,J int32
w= *_i32(a,uint32(l0)+28)
if w!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
z=int32(*_u8(a,uint32(l0)+56))
if z==8{goto e
}
l=b
f:if l==0{goto g
}
G= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,G+20,0,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
y=m.ExcPending
if y==0{return
}
a:return
h:I=Fn36597(m,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(I)
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto i
}
r=e
j:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto j
}
g=s
b:t=g
k:if t==0{goto l
}
C= *_i32(a,uint32(d))
k=C
c:u= *_i32(a,uint32(k-16))
if u!=0{goto h
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
l:E= *(*int32)(unsafe.Add(a,_consts[12]))
l=E
goto f
i:o= *_i32(a,uint32(e)+312)
if o==0{goto m
}
B= *_i32(a,uint32(e)+328)
i=B
j=o-1
n:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto n
}
g=q
goto b
m:t=0
goto k
g:Fn11503(m,9,1,0,18,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
}
func Fn5630(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,h,e,B,o,C,i,j,p int32
var q,r,f,s,g,t,D,k,u,v,w,E,F,l,G,H int32
var I,J int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[13]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
H= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,H+20,0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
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
h:Fn36628(m,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(u))=0
*_i32(a,uint32(l1)+8)=3
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto i
}
r=e
j:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto j
}
g=s
b:t=g
k:if t==0{goto l
}
D= *_i32(a,uint32(d))
k=D
c:u=k-12
v= *_i32(a,uint32(u))
if v!=0{goto h
}
w=0
Fn13876(m,w,9048848,w)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
l:F= *(*int32)(unsafe.Add(a,_consts[13]))
l=F
goto f
i:o= *_i32(a,uint32(e)+312)
if o==0{goto m
}
C= *_i32(a,uint32(e)+328)
i=C
j=o-1
n:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto n
}
g=q
goto b
m:t=0
goto k
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
}
func Fn5648(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,o,y,c,z,d,b,A,h,e,B,p,C,i,j,q int32
var r,s,f,t,g,u,D,k,l,v,E,F,n,G,H,I int32
var J,w int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[13]))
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
h:if l==0{goto i
}
J= *_i32(a,uint32(l)+156)
w=J
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto k
}
s=e
l:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto b
}
if f!=0{s=f
goto l
}
g=t
b:u=g
m:if u==0{goto n
}
D= *_i32(a,uint32(d))
k=D
c:l= *_i32(a,uint32(k-12))
if l!=0{goto h
}
v=0
Fn13876(m,v,9048848,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
n:F= *(*int32)(unsafe.Add(a,_consts[13]))
n=F
goto f
k:p= *_i32(a,uint32(e)+312)
if p==0{goto o
}
C= *_i32(a,uint32(e)+328)
i=C
j=p-1
p:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if j!=0{i=i+4
j=j-1
goto p
}
g=r
goto b
o:u=0
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i:w=0
goto j
}
func Fn5655(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,f,n,c,d,b,o,p,q,e,r,s,t,u,v int32
var w,g,x,y,h,z,i,j int32
k=int32(*_u8(a,uint32(l1)+8))
if k==6{goto c
}
f=Fn13649(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{j= -1
goto d
}
c=f
d=f
e:b= *_i32(a,uint32(c)+16)
if b!=0{goto f
}
g:p=Fn36659(m,l0,c+20,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
h:if d==0{goto b
}
x=int32(*_u8(a,uint32(d)+4))
if x&64!=0{goto b
}
y= *_i32(a,uint32(d))
h=y-1
*_i32(a,uint32(d))=h
if h!=0{goto b
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:if g!=1{goto i
}
i=0
j:j=i
d:return j
c:l= *_i32(a,uint32(l1))
c=l
d=0
goto e
a:return 0
k:e=Fn11465(m,b,1,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto l
}
m:s=10
*_u16(a,uint32(b+e))=uint16(s)
t= *_i32(a,uint32(c)+16)
u=Fn36659(m,l0,e,t+1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=u
goto h
f:o=int32(*_u8(a,uint32(c+b)+19))
if o!=10{goto k
}
goto g
l:base.MemoryCopy(m,e,c+20,b)
goto m
i:i= -1
goto j
}
func Fn5664(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,o,y,c,z,d,b,A,h,e,B,p,C,i,j,q int32
var r,s,f,t,g,u,D,k,l,v,E,F,n,G,H,I int32
var J,w int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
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
h:if l==0{goto i
}
J= *_i32(a,uint32(l)+256)
w=J
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto k
}
s=e
l:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto b
}
if f!=0{s=f
goto l
}
g=t
b:u=g
m:if u==0{goto n
}
D= *_i32(a,uint32(d))
k=D
c:l= *_i32(a,uint32(k-16))
if l!=0{goto h
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
n:F= *(*int32)(unsafe.Add(a,_consts[12]))
n=F
goto f
k:p= *_i32(a,uint32(e)+312)
if p==0{goto o
}
C= *_i32(a,uint32(e)+328)
i=C
j=p-1
p:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if j!=0{i=i+4
j=j-1
goto p
}
g=r
goto b
o:u=0
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i:w=1
goto j
}
func Fn5665(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,p,z,d,A,e,b,B,j,f,C,q,D,k,l,r int32
var s,t,g,u,h,v,E,n,c,w,F,G,o,H,I,J int32
var x,K,L,N,i int32
y= *_i32(a,uint32(l0)+28)
if y!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto f
}
o=b
g:if o==0{goto h
}
I= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,I+20,0,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
e:p=1
Fn11502(m,p,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
i:x=4
if c==0{i=x
goto b
}
K= *_i32(a,uint32(c)+256)
if K!=0{i=x
goto b
}
L= *_i32(a,uint32(c)+260)
if L!=0{i=1
goto b
}
N= *_i32(a,uint32(c)+264)
i=N
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(i)
return
f:j= *_i32(a,uint32(e))
if b==0{n=j
goto d
}
f= *_i32(a,uint32(j)+16)
if f==b{n=j
goto d
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
t=f
k:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==b)
if g==b{h=u
goto c
}
if g!=0{t=g
goto k
}
h=u
c:v=h
l:if v==0{goto m
}
E= *_i32(a,uint32(e))
n=E
d:c= *_i32(a,uint32(n-16))
if c!=0{goto i
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
m:G= *(*int32)(unsafe.Add(a,_consts[12]))
o=G
goto g
j:q= *_i32(a,uint32(f)+312)
if q==0{goto n
}
D= *_i32(a,uint32(f)+328)
k=D
l=q-1
o:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{h=s
goto c
}
if l!=0{k=k+4
l=l-1
goto o
}
h=s
goto c
n:v=0
goto l
h:Fn11503(m,9,1,0,18,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn5677(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,q,z,c,A,d,b,B,i,e,C,r,D,j,k,s int32
var t,u,f,v,g,w,E,l,h,x,F,G,n,H,I,J int32
var o,K,L,p int32
y= *_i32(a,uint32(l0)+28)
if y!=1{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto f
}
n=b
g:if n==0{goto h
}
I= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
e:q=1
Fn11502(m,q,q)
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
i:o=0
if h==o{p=o
goto c
}
K= *_i32(a,uint32(h)+256)
if K!=0{p=o
goto c
}
L= *_i32(a,uint32(h)+728)
p=L
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
return
f:i= *_i32(a,uint32(d))
if b==0{l=i
goto d
}
e= *_i32(a,uint32(i)+16)
if e==b{l=i
goto d
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
u=e
k:f= *_i32(a,uint32(u)+8)
v=base.B2i32(f==b)
if f==b{g=v
goto b
}
if f!=0{u=f
goto k
}
g=v
b:w=g
l:if w==0{goto m
}
E= *_i32(a,uint32(d))
l=E
d:h= *_i32(a,uint32(l-16))
if h!=0{goto i
}
x=0
Fn13876(m,x,9048978,x)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
m:G= *(*int32)(unsafe.Add(a,_consts[12]))
n=G
goto g
j:r= *_i32(a,uint32(e)+312)
if r==0{goto n
}
D= *_i32(a,uint32(e)+328)
j=D
k=r-1
o:s= *_i32(a,uint32(j))
t=base.B2i32(s==b)
if s==b{g=t
goto b
}
if k!=0{j=j+4
k=k-1
goto o
}
g=t
goto b
n:w=0
goto l
h:Fn11503(m,9,1,0,18,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn5772(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,d,k,l,e,c,n,o,p,f,q,r,s int32
var t,u,v,w,x,g,y,z,A,B,C int32
_,_,_,_=o,s,w,z
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
d= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(d)+20)
l= *_i32(a,uint32(k))
e=d-l
c= *_i32(a,uint32(e))
if c==0{goto e
}
f=int32(*_u16(a,uint32(c)+268))
q=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if q!=1{goto c
}
if f&128!=0{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[16]))
s=Fn11991(m,r,0,8407940,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:n= *(*int32)(unsafe.Add(a,_consts[14]))
o=Fn11991(m,n,0,8520894,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:u=f&65519
*_u16(a,uint32(c)+268)=uint16(u)
v= *_i32(a,uint32(e))
w=Fn5833(m,v,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
*_i32(a,uint32(b))=g
y= *(*int32)(unsafe.Add(a,_consts[17]))
z=Fn11991(m,y,0,8635152,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn5874(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,b,k,l,n,o,p,q,r,s,t,u,v,w,c int32
var f,g,h,x,y,z,i int32
var A,B,C,D,e int64
_=l
j=m.G0
d=j-16
m.G0=d
b= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(b)+4)
A= *_i64(a,uint32(b)+16)
B= *_i64(a,uint32(b)+8)
l=Fn11225(m,k,A+B,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+4)
p=Fn11217(m,o,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=l2{goto b
}
w= *_i32(a,uint32(b)+4)
C= *_i64(a,uint32(w)+120)
D= *_i64(a,uint32(b)+16)
e=C-D
*_i64(a,uint32(b)+8)=e
c= *_i32(a,uint32(b)+24)
f= *_i32(a,uint32(c))
if base.I64_extend_i32_u(f)<e{goto c
}
h=f
d: *_i32(a,uint32(c)+8)=h
x= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+20)=x
y=int32(*_u16(a,uint32(c)+122))
z=y|2
*_u16(a,uint32(c)+122)=uint16(z)
i=l2
e:m.G0=d+16
return i
a:return 0
b:r= *_i32(a,uint32(b)+24)
s= *_i32(a,uint32(r)+48)
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t))
*_i32(a,uint32(d)+8)=u
*_i32(a,uint32(d)+4)=s
*_i32(a,uint32(d))=l2
Fn11193(m,l0,0,2,1,4,9596065,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i= -1
goto e
c:g=base.I32_wrap_i64(e)
*_i32(a,uint32(c))=g
h=g
goto d
}
func Fn6390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var c,g,d int64
var h,a,i,j,k,e,l,n,o,p,q,r,s,t,f int32
c=0
h=m.G0
a=h-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+32))=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
i= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+16
j=Fn11538(m,i,8784306,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
f= -1
c:m.G0=a+48
return f
a:return 0
b:g= *(*int64)(unsafe.Add(b,uint32(a)+16))
if 0<g{goto d
}
e=1
e:l=Fn37997(m,l2)
b=m.M
Fn6483(m,a+24,e,l2,l)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(b,uint32(a)+44))
p= *(*int32)(unsafe.Add(b,uint32(a)+40))
Fn6525(m,a+24,o,p,l1,l5)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
d= *(*int64)(unsafe.Add(b,uint32(a)+16))
if 0<d{goto f
}
g:s= *(*int32)(unsafe.Add(b,uint32(a)+24))
*(*int32)(unsafe.Add(b,uint32(l3)))=s
t= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(l4)))=t
f=0
goto c
d:e=2
goto e
f:Fn6521(m,a+24,d)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l6)))= -559038242
goto g
}
func Fn6394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,i,j,k,d,e,l,n,o,p,f,g int32
var h int64
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=1
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+36)=c+ -8
*_i32(a,uint32(b)+40)=c+ -16
j=Fn11538(m,i,8784306,c+-32)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
g= -1
c:m.G0=b- -64
return g
a:return 0
b:d= *_i32(a,uint32(b)+56)
e= *_i32(a,uint32(b)+60)
h= *_i64(a,uint32(b)+48)
if h==1{goto d
}
*_i64(a,uint32(b)+24)=h
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=e
o=Fn6514(m,l1,l4,l2,9172840,8796892,c+-48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=o
e: *_i32(a,uint32(l3))=f
g=0
goto c
d: *_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=e
l=Fn6514(m,l1,l4,l2,9235030,8813435,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=l
goto e
}
func Fn6395(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,i,j,k,d,e,l,n,o,p,f,g int32
var h int64
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=1
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+36)=c+ -8
*_i32(a,uint32(b)+40)=c+ -16
j=Fn11538(m,i,8784306,c+-32)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
g= -1
c:m.G0=b- -64
return g
a:return 0
b:d= *_i32(a,uint32(b)+56)
e= *_i32(a,uint32(b)+60)
h= *_i64(a,uint32(b)+48)
if h==1{goto d
}
*_i64(a,uint32(b)+24)=h
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=e
o=Fn6514(m,l1,l4,l2,9172847,8796892,c+-48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=o
e: *_i32(a,uint32(l3))=f
g=0
goto c
d: *_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=e
l=Fn6514(m,l1,l4,l2,9235035,8813435,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=l
goto e
}
func Fn6475(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,k,e,l,n,o,p,c,d,q,f,g,r int32
var s int32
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
e= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(e)+16)
n=Fn6518(m,l2,b+4,b+8,e+20,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(b)+8)
d=Fn11462(m,(c+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
g=0
*_u8(a,uint32(c+f))=uint8(g)
if n==g{goto b
}
r= *_i32(a,uint32(b)+4)
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:base.MemoryCopy(m,f,p,c)
goto e
}
func Fn6498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,k,l,n,o,p,q,r,s int32
var d int32
var t int64
_=r
e=m.G0
b=e-32
m.G0=b
f=Fn6499(m,l1,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{goto c
}
c= *_i32(a,uint32(b)+28)
if c<=0{goto d
}
j=Fn13257(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=j
Fn6500(m,l1,b+8,c,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn6551(m,b+8,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e:o=int32(*_u16(a,uint32(l1)+148))
if o==0{goto f
}
q= *_i32(a,uint32(l2))
r=Fn13302(m,q,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g:d=0
b:m.G0=b+32
return d
a:return 0
c:h=int32(*_u16(a,uint32(l1)+148))
if h==0{goto h
}
Fn11567(m,l2,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= -1
goto b
h: *_i32(a,uint32(l0)+8)=2
d= -1
goto b
d: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
goto e
f:p= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+8)=p
t= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0))=t
goto g
}
func Fn6505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,f,b,B,C,D,E,k,d,c,g,l,n,o,F,p int32
var q,r,s,h,t,G,u,H,I,v,J,K,L,N,w,O int32
var P,e int32
var x,y,z,i,j int64
A=m.G0
f=A-16
m.G0=f
if l4!= -559038242{goto f
}
K=int32(*_u8(a,uint32(l2)+186))
L=Fn6506(m,l1,l2,0,K,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
b:m.G0=f+16
return e
g:w=1
O=Fn6498(m,l1,l2,l3,w,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=O
goto b
f:if l4!=0{goto g
}
b=Fn6501(m,l2,f+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b!=0{goto h
}
i:D=int32(*_u16(a,uint32(l2)+148))
if D==0{goto j
}
Fn11567(m,l3,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k:k= -1
if b!=0{v=k
goto c
}
e=k
goto b
c:Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=v
goto b
l:x=0
d=b+1
d:c=d+1
g=int32(*_i8(a,uint32(d)))
l=g&255
if l==32{d=c
goto d
}
if 4294967290<uint32(g-14){d=c
goto d
}
n=1
switch l-43{case 0:o=n
goto e
default:case 2:goto m
}
p=c-1
q=g
r=n
n:s=q-48
if uint32(s)<=9{goto o
}
i=x
p:if r!=0{goto q
}
j=i
r:H=int32(*_u16(a,uint32(l2)+148))
if H==0{goto s
}
Fn11565(m,l3,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t:v=0
goto c
a:return 0
h:C=int32(*_u8(a,uint32(b)))
if C==58{goto l
}
goto i
j: *_i32(a,uint32(l1)+8)=2
goto k
e:F=int32(*_i8(a,uint32(c)))
p=c
q=F
r=o
goto n
m:o=0
goto e
o:h=p+1
t=s
y=x
u:z=y*10-base.I64_extend_i32_u(t)
G=int32(*_i8(a,uint32(h)))
u=G-48
if uint32(u)<10{h=h+1
t=u
y=z
goto u
}
i=z
goto p
q:j=0-i
goto r
s: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
goto t
}
func Fn6542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,b,d,j,k,l,c,n,h,o,e,p,q,r,s,f int32
var t,u,v,w,x,g int32
var y int64
_=w
i=m.G0
b=i-32
m.G0=b
if l4==0{goto c
}
e=Fn6501(m,l2,b+28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto d
}
q= *_i32(a,uint32(b)+28)
Fn6502(m,l2,e,q,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11415(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
e:t=int32(*_u16(a,uint32(l2)+148))
if t==0{goto f
}
v= *_i32(a,uint32(l3))
w=Fn13302(m,v,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=f
b:m.G0=b+32
return g
c:d=Fn6501(m,l2,b+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto g
}
c=0
h:n=int32(*_u16(a,uint32(l2)+148))
if n==0{goto i
}
Fn11567(m,l3,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
j:g=c-1
goto b
a:return 0
g:k=int32(*_u8(a,uint32(d)))
Fn11415(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=base.B2i32(k==43)
goto h
i:if c!=0{goto k
}
h=2
l: *_i32(a,uint32(l1)+8)=h
goto j
k:h=3
goto l
d: *_i32(a,uint32(b)+16)=2
f= -1
goto e
f:u= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=u
y= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=y
g=f
goto b
}
func Fn6582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,i,j,k,l,c,n,o,d,p,e,q,r,f int32
var s,t,u,v,w int32
var x,y int64
_=v
g=m.G0
b=g-32
m.G0=b
h=Fn6494(m,l1,b+28,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
j= *_i32(a,uint32(b)+28)
if j!=42{goto b
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=k
x= *_i64(a,uint32(b))
c=m.T0[l3].(func(*base.Module,int32,int32,int64)int32)(m,l1,b+8,x)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!= -1{f=c
goto d
}
o=int32(*_u8(a,uint32(b)+17))
if o==0{goto c
}
d= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto c
}
q= *_i32(a,uint32(b)+8)
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c: *_i32(a,uint32(b)+16)=2
e:f= -1
d:s=int32(*_u16(a,uint32(l1)+148))
if s==0{goto f
}
u= *_i32(a,uint32(l2))
v=Fn13302(m,u,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:m.G0=b+32
return f
b: *_i32(a,uint32(b)+16)=2
goto e
a:return 0
f:t= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+8)=t
y= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0))=y
goto g
}
func Fn6890(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9289713,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,43)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6979(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6891(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9289711,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,43)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6979(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6895(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9288005,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,58)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6993(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6896(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9285059,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,43)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6979(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6897(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9289686,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,58)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6993(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6916(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9301970,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,42)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn7000(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6917(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9299296,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,42)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn7000(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6918(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,e,l,d,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_=t
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
c=g-83320
k= *_i32(a,uint32(b)+8)
e=Fn6884(m,c,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<0{goto d
}
d=0
n=Fn6514(m,d,d,b+12,9170604,9844351,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn6956(m,c,e,p,n,36)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
Fn6976(m,l0,l1,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn11970(m,s,8968751,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,o,c,d,p,e,q,r int32
var s,t,u int32
f= *_i32(a,uint32(l2)+uint32(_consts[19]))
if f==36{goto b
}
c:j= *_i32(a,uint32(l2))
k=int32(*_u16(a,uint32(j)+148))
if k!=1{goto d
}
Fn11567(m,l2+81960,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
e:n= *_i32(a,uint32(l2))
o=int32(*_u16(a,uint32(n)+148))
if o!=1{goto f
}
s= *_i32(a,uint32(l2)+uint32(_consts[21]))
Fn11572(m,l2+81960,b,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:g= *_i32(a,uint32(l2)+uint32(_consts[20]))
h= *_i32(a,uint32(l2)+uint32(_consts[21]))
b=Fn6495(m,g,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto e
}
goto c
a:return
d: *_i32(a,uint32(l1)+8)=2
return
f:c= *_i32(a,uint32(l2)+uint32(_consts[21]))
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
q=0
*_u8(a,uint32(c+e))=uint8(q)
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
g:base.MemoryCopy(m,e,b,c)
goto h
}
func Fn7082(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,d,e,n,o,f,p,q,g,h,b,c,r,i int32
var s int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l-16))
if d==0{goto c
}
q=int32(*_u8(a,uint32(d)))
if q!=1{goto d
}
g= *_i32(a,uint32(d)+60)
if g!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
f:return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
c:e= *(*int32)(unsafe.Add(a,_consts[22]))
if e!=0{goto g
}
h:f=0
Fn13876(m,f,8521472,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
g:n= *_i32(a,uint32(e)+16)
o= *(*int32)(unsafe.Add(a,_consts[23]))
if n==o{goto f
}
goto h
d: *_i32(a,uint32(l1)+8)=2
return
e:h= *_i32(a,uint32(g)+20)
b=Fn37997(m,h)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if b!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
s=0
*_u8(a,uint32(b+i))=uint8(s)
return
i:base.MemoryCopy(m,i,h,b)
goto j
}
func Fn7097(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,e,f,o,p,g,q,r,b,s,h,t,u,v int32
var d,i,c,w,x,j int32
_=u
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-16))
if e==0{goto d
}
r= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(r)+12)
if b==0{goto a
}
s= *_i32(a,uint32(b)+16)
if s&268435456!=0{goto e
}
h=27996664
f:t= *_i32(a,uint32(h))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-16))=b
*_i32(a,uint32(d-12))=b
i= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(i)+32)=c
w=int32(*_u8(a,uint32(c)+4))
if w&64!=0{goto g
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(c))=x+1
j=262
h: *_i32(a,uint32(i)+40)=j
a:return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
b:return
d:f= *(*int32)(unsafe.Add(a,_consts[22]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
i:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[23]))
if o==p{goto a
}
goto j
e:h=27996660
goto f
g:j=6
goto h
}
func Fn7222(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,e,l,n,f,o,p,q,r,s,d,g,t int32
var u,c,v,w,x,h,y int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto d
}
p= *_i32(a,uint32(b)+312)
if p==0{goto e
}
q=Fn13254(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=q
s= *_i32(a,uint32(b)+312)
if s==0{goto b
}
d=0
g=0
f:t= *_i32(a,uint32(b)+328)
u= *_i32(a,uint32(t+d))
c= *_i32(a,uint32(u)+4)
v=int32(*_u8(a,uint32(c)+4))
if v&64==0{goto g
}
h:Fn11570(m,l1,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=g+1
y= *_i32(a,uint32(b)+312)
if uint32(h)<uint32(y){d=d+4
g=h
goto f
}
b:return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
d:e= *(*int32)(unsafe.Add(a,_consts[22]))
if e!=0{goto i
}
j:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
i:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[23]))
if l==n{goto b
}
goto j
e: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
g:w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+1
goto h
}
func Fn7224(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,e,l,n,f,o,p,q,r,s,d,g,t int32
var c,u,v,w,h,x int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto d
}
p= *_i32(a,uint32(b)+316)
if p==0{goto e
}
q=Fn13254(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=q
s= *_i32(a,uint32(b)+316)
if s==0{goto b
}
d=0
g=0
f:t= *_i32(a,uint32(b)+332)
c= *_i32(a,uint32(t+d))
u=int32(*_u8(a,uint32(c)+4))
if u&64==0{goto g
}
h:Fn11570(m,l1,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=g+1
x= *_i32(a,uint32(b)+316)
if uint32(h)<uint32(x){d=d+8
g=h
goto f
}
b:return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
d:e= *(*int32)(unsafe.Add(a,_consts[22]))
if e!=0{goto i
}
j:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
i:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[23]))
if l==n{goto b
}
goto j
e: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
g:v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
goto h
}
func Fn7318(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,e,n,o,f,p,q,r,s,t,u,d,c int32
var v,g,h,i,w,x int32
_=s
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-16))
if b==0{goto d
}
q=int32(*_u8(a,uint32(b)+8))
if q==11{goto e
}
f:d= *_i32(a,uint32(b))
c= *_i32(a,uint32(d)+48)
v= *_i32(a,uint32(d)+52)
g= *_i32(a,uint32(d)+56)
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1)+4)=v
*_i32(a,uint32(l1))=c
if g&65280==0{goto a
}
h= *_i32(a,uint32(c)+4)
if h&15!=8{goto g
}
i=0
h:if i==0{goto i
}
Fn13807(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
b:return
d:e= *(*int32)(unsafe.Add(a,_consts[22]))
if e!=0{goto j
}
k:f=0
Fn13876(m,f,8521472,f)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return
j:n= *_i32(a,uint32(e)+16)
o= *(*int32)(unsafe.Add(a,_consts[23]))
if n==o{goto a
}
goto k
e:r= *_i32(a,uint32(b)+24)
s=Fn12019(m,b,r)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[22]))
if u!=0{goto a
}
goto f
g:i=h&128
goto h
i:w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+1
return
}
func Fn7339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var S,c,T,y,f,U,z,g,A,d,e,B,V,W,C,h int32
var D,i,j,E,k,b,X,F,l,n,o,G,H,I,p,J int32
var q,r,Y,K,s,t,u,L,N,O,v,P,w,Z,aa,ab int32
var ac,ad,ae,af,Q int32
var R,ag,ah,x,ai int64
_,_=ac,ag
S=m.G0
c=S-16
m.G0=c
T= *_i32(a,uint32(l0)+16)
y=T+104
R= *_i64(a,uint32(l1)+8)
if R==0{goto i
}
x=R
j:f= *_i32(a,uint32(y)+16)
U= *_i32(a,uint32(y)+12)
z= *_i32(a,uint32(f+(U|base.I32_wrap_i64(x))<<2))
if z== -1{goto k
}
g=z+f
A= *_i32(a,uint32(g)+24)
if A==l1{i=g
goto d
}
d=g
e=A
l:ai= *_i64(a,uint32(d)+16)
if ai!=x{goto a
}
if e==0{goto a
}
B= *_i32(a,uint32(e)+16)
V= *_i32(a,uint32(l1)+16)
if B!=V{goto a
}
W=Fn37983(m,e+20,l1+20,B)
a=m.M
if W==0{i=d
goto d
}
a:C= *_i32(a,uint32(d)+12)
if C== -1{goto m
}
h=C+f
D= *_i32(a,uint32(h)+24)
if D!=l1{d=h
e=D
goto l
}
i=h
d:j=i
e:if j==0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[24]))
k= *_i32(a,uint32(E)+196)
if l1==k{goto c
}
b= *_i32(a,uint32(l1)+16)
X= *_i32(a,uint32(k)+16)
if b==X{goto n
}
o:r= *_i32(a,uint32(E)+12)
if l1==r{goto c
}
Y= *_i32(a,uint32(r)+16)
if b!=Y{goto b
}
K=20
s=0
if b==s{w=s
goto f
}
t=l1+K
u=r+K
L=b
p:N=int32(*_u8(a,uint32(t)))
O=int32(*_u8(a,uint32(u)))
if N==O{goto q
}
w=N-O
f:if w!=0{goto b
}
c:Z= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(c))=aa
*_i32(a,uint32(c)+4)=l1
ab= *(*int32)(unsafe.Add(a,_consts[23]))
ac=Fn11991(m,ab,0,9199578,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto g
}
Q=28089048
r:m.G0=c+16
return Q
b:ae=Fn13558(m,l0,l1,l2,l3)
a=m.M
af=m.ExcPending
if af!=0{goto g
}
Q=ae
goto r
i:ag=Fn13772(m,l1)
a=m.M
ah= *_i64(a,uint32(l1)+8)
x=ah
goto j
k:j=0
goto e
m:j=0
goto e
n:F=20
l=0
if b==l{q=l
goto h
}
n=l1+F
o=k+F
G=b
s:H=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(o)))
if H==I{goto t
}
q=H-I
h:if q==0{goto c
}
goto o
t:p=1
J=G-p
if J!=0{n=n+p
o=o+p
G=J
goto s
}
q=l
goto h
q:v=1
P=L-v
if P!=0{t=t+v
u=u+v
L=P
goto p
}
w=s
goto f
g:return 0
}
func Fn7418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,d,c,h,e,i,j,k,l,n,o,p,f,q,r,b int32
g=m.G0
d=16
c=g-d
m.G0=c
if l5!=d{goto c
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if h&1==0{goto c
}
e=0
Fn13876(m,e,8767830,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
b= -1
a:m.G0=c+16
return b
c:j= *(*int32)(unsafe.Add(a,_consts[25]))
if j==2{goto f
}
if l5==8{goto d
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if l&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
n=m.ExcPending
if n==0{b= -1
goto a
}
b:return 0
f:Fn7367(m,2,8875545)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b= -1
goto a
d:if l1==0{goto e
}
o= *_i32(a,uint32(l1)+16)
p=Fn37997(m,l1+20)
a=m.M
if o==p{goto e
}
f= -1
if l5==8{b=f
goto a
}
q= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=q
Fn10898(m,0,2,8582612,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=f
goto a
e: *_i32(a,uint32(l2+l3))=l1
b=0
goto a
}
func Fn7444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,d,i,c,j,e,k,l,n,o,p,q,r int32
var s,t int32
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+16)=l1
g=int32(*_u8(a,uint32(l1)+4))
if g&64!=0{goto c
}
h= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h+1
d=262
d: *_i32(a,uint32(b)+24)=d
i=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if i==1{goto e
}
e=1
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(e)
k=Fn12020(m,0,27997112,b,e,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto f
}
o=int32(*_u8(a,uint32(b)+8))
if o!=0{goto b
}
*_i32(a,uint32(b)+8)=1
b:p=0
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(p)
g:Fn13803(m,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn7440(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=b+32
return r
c:d=6
goto d
e:c=0
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
j=m.ExcPending
if j==0{goto g
}
a:return 0
f:Fn13803(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
}
func Fn7462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,f,d,g,c,h,i,j,k,l,n,o,p,q,r,e int32
var s int32
var t int64
_=k
b=Fn11462(m,(l2+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if l2!=0{goto d
}
e:g=0
*_u8(a,uint32(l2+d))=uint8(g)
c=Fn13290(m,l0,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(c)+8))
switch i-1{case 0:goto f
default:case 6:goto g
}
n=Fn13259(m,c,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=n
b:q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto c
}
r= *_i32(a,uint32(b))
e=r-1
*_i32(a,uint32(b))=e
if e!=0{goto c
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:return
a:return
d:base.MemoryCopy(m,d,l1,l2)
goto e
f:t= *_i64(a,uint32(l3))
p= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(c)+8)=p
*_i64(a,uint32(c))=t
goto b
g:j= *_i32(a,uint32(c))
k=Fn13302(m,j,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn7602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,s,b,h,i,j,k,t,u,d,l,n,c,v,w,x int32
var y,z,A,o,p,e,q,r,B,f,C int32
var D int64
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
n=i
c=j
e:if n==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[29]))=c
w=int32(*_u8(a,uint32(l0+8)))
if w!=0{goto g
}
h:Fn15366(m,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13860(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:k=0
*_i32(a,uint32(l0)+8)=k
t=28089328
u= *(*int32)(unsafe.Add(a,_consts[29]))
d=b+16
*(*int32)(unsafe.Add(a,_consts[29]))=d
l=b+12
if l!=0{*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=l
n=k
c=u
goto e
}
base.Wasm_trap_unreachable()
for{}
a:A=int32(m.ExcTag)
D=int64(m.ExcVals[0])
m.ExcPending=0
if A==0{goto i
}
m.ExcPending=1
j:return
f:Fn7547(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[29]))=c
m.G0=b+192
return
g:Fn13803(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto h
i:o=int32(D)
m.G0=b
p= *_i32(a,uint32(o+4))
e= *_i32(a,uint32(o))
q=b+12
r= *_i32(a,uint32(e)+4)
if r==0{goto b
}
if q==0{goto b
}
B= *_i32(a,uint32(e))
if B==q{goto k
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
C=m.ExcPending
if C!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
}
func Fn7701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,i,e,j,k,l,n,o,f,p,q,d,r,s int32
var g,t int32
c=27823328
d:b= *_i32(a,uint32(c-20))
if b==0{goto b
}
h=int32(*_u8(a,uint32(b)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(b))
e=i-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
Fn38023(m,b)
a=m.M
b:j= *_i32(a,uint32(c))
if j!=999999{c=c+32
goto d
}
k= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[31]))=k
Fn13313(m,27997528)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13313(m,27997584)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13313(m,27997640)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[32]))
if f!=0{goto e
}
f:d= *(*int32)(unsafe.Add(a,_consts[33]))
r=int32(*_u8(a,uint32(d)+4))
if r&64!=0{goto c
}
s= *_i32(a,uint32(d))
g=s-1
*_i32(a,uint32(d))=g
if g!=0{goto c
}
Fn38023(m,d)
a=m.M
c:Fn13408(m,l1,l0)
a=m.M
t=m.ExcPending
if t==0{return 0
}
a:return 0
e:Fn13313(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[32]))
Fn38023(m,q)
a=m.M
goto f
}
func Fn7828(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,c,g,h,i,j,k,l,n,o,p,q,d,r,s int32
var t,u,v,w,e int32
_=k
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+12)=0
c=13
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+16)=b+12
g=Fn13291(m,l2,8681544,c,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
Fn7822(m,l0,l1,23386112,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn13311(m,l2,8681544,13)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l2)+56)
if n!=0{goto b
}
o= *_i32(a,uint32(l1)+12)
if o!=0{goto b
}
*_i32(a,uint32(l1)+12)=1
p=Fn11434(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+16)=p
d=l2+100
Fn13516(m,d,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=s
t=Fn11454(m,8192)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=t
Fn13516(m,d,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(e)+4)=8192
*_i32(a,uint32(e))=w
b:m.G0=b+32
return
a:return
c:Fn7818(m,l2,8835775,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn7860(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,l,n,o,g,p,c,h,i,e,q,r,s,t,j int32
var u,d,v int32
var f int64
k=m.G0
b=k-32
m.G0=b
l=int32(*_u8(a,uint32(l0)+8))
switch l-4{case 0:goto c
default:case 2:goto d
}
g=Fn13655(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c=g
h=g
e:i=h+20
e=Fn14050(m,i)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if e==0{goto f
}
g:if c==0{d=e
goto a
}
s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{d=e
goto a
}
t= *_i32(a,uint32(c))
j=t-1
*_i32(a,uint32(c))=j
if j!=0{d=e
goto a
}
Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=e
a:v= *_i32(a,uint32(l2)+56)
if v==0{goto h
}
i:m.G0=b+32
return
d:o= *_i32(a,uint32(l0))
c=0
h=o
goto e
c:f= *_i64(a,uint32(l0))
if!(4294967296<=uint64(f)){d=base.I32_wrap_i64(f)
goto a
}
*_i64(a,uint32(b)+24)=f
*_i32(a,uint32(b)+16)= -1
Fn7818(m,l2,9011934,b+16)
a=m.M
n=m.ExcPending
if n==0{d=0
goto a
}
b:return
f: *_i32(a,uint32(b))=i
Fn7818(m,l2,9005242,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto g
h: *_i32(a,uint32(l1))=d
goto i
}
func Fn8003(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,d,c,o,p int32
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
if k!=1248{goto d
}
d= *_i32(a,uint32(b)+12)
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
q= *_i64(a,uint32(d))
*_i64(a,uint32(c)+20)=q
r= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+28)=r
s= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+36)=s
t= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+44)=t
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[34]))
Fn11514(m,l,1,8839564,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn8126(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,f,b,c,j,g,k,l,n,e,o,p int32
var q int64
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
q= *_i64(a,uint32(d-4144))
if q&3840==256{goto c
}
l=Fn8125(m,d-4168)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:f=d-4100
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
k=0
*_u8(a,uint32(b+g))=uint8(k)
return
f:base.MemoryCopy(m,g,f,b)
goto g
d:e= *_i32(a,uint32(d-4152))
*_i32(a,uint32(l1))=e
o=int32(*_u8(a,uint32(e)+4))
if o&64==0{p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
*_i32(a,uint32(l1)+8)=262
goto e
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn8282(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,d,f,k,g,l,h,n,o,p,q,r,s,t,u int32
var i,v,w,x,c int32
var y,z,e,A int64
j=m.G0
b=j-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
f= *(*int32)(unsafe.Add(a,_consts[35]))
if d==f{goto c
}
k= *_i32(a,uint32(d)+288)
g= *_i32(a,uint32(k)+4)
l= *_i32(a,uint32(g)+12)
if f==l{goto c
}
h=0
Fn12023(m,g,l0,d,b,1,l1,h,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn13668(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13803(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=o
b:m.G0=b+16
return c
c:r=int32(*_u8(a,uint32(l1)+8))
if r==4{goto e
}
z=Fn8268(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[22]))
if t==0{e=z
goto d
}
c=0
goto b
a:return 0
d:A= *_i64(a,uint32(l0-32))
if uint64(A)<=uint64(e){goto f
}
u= *_i32(a,uint32(l0-24))
i=u+base.I32_wrap_i64(e)<<4
if l2!=0{goto g
}
x=int32(*_u8(a,uint32(i)+8))
c=base.B2i32(x!=1)
goto b
e:y= *_i64(a,uint32(l1))
e=y
goto d
f:c=0
goto b
g:v=Fn13668(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
}
func Fn8353(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,r,e,f,g,s,t,h,u,v,b,w,i int32
var j,k,x,d,l,y,c,z,A int32
var B int64
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-88))
if f==0{goto f
}
t= *_i32(a,uint32(e-84))
h= *_i32(a,uint32(f+t*40))
u= *_i32(a,uint32(h)+64)
v= *_i32(a,uint32(u)+8)
b=m.T0[v].(func(*base.Module,int32)int32)(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if b!=0{goto g
}
a:A=m.G0
m.G0=A+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto a
}
b:return
f:g=0
Fn13876(m,g,9057933,g)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
g:i= *_i32(a,uint32(b)+8)
if i&65280==0{c=b
goto c
}
if i&255==10{goto h
}
d=b
i:l= *_i32(a,uint32(d))
y= *_i32(a,uint32(l))
*_i32(a,uint32(l))=y+1
c=d
c:B= *_i64(a,uint32(c))
z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=z
*_i64(a,uint32(l1))=B
goto a
h:j= *_i32(a,uint32(b))
k=j+8
x=int32(*_u8(a,uint32(j)+17))
if x==0{c=k
goto c
}
d=k
goto i
}
func Fn8500(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,c,t,K,L,N,O,d,P,u,Q,v,R,S,w,T int32
var x,U,y,z,f,V,A,j,k,W,X,b,l,Y,B,n int32
var C,g,h,D,Z,aa,E,o,F,p,q,r,ab,ac,G,ad int32
var e,H int32
var i,ae,af,I,ag,ah,s,ai int64
_=ag
J=m.G0
c=J-32
m.G0=c
t= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0)+28)
L= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(c)+4)=L
*_i32(a,uint32(c))=c+12
N=Fn11538(m,K,9242667,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!= -1{goto i
}
j:m.G0=c+32
return
b:return
i:d=t-88
P= *_i32(a,uint32(c)+12)
u= *_i32(a,uint32(P))
Q= *_i32(a,uint32(t-8))
if Q==0{goto k
}
W=Fn8471(m,c+16,d,u)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W== -1{goto l
}
b= *_i32(a,uint32(c)+24)
I= *_i64(a,uint32(b)+8)
if I==0{goto m
}
s=I
n:l= *_i32(a,uint32(d)+16)
Y= *_i32(a,uint32(d)+12)
B= *_i32(a,uint32(l+(Y|base.I32_wrap_i64(s))<<2))
if B== -1{goto o
}
n=B+l
C= *_i32(a,uint32(n)+24)
if C==b{p=n
goto e
}
g=n
h=C
p:ai= *_i64(a,uint32(g)+16)
if ai!=s{goto c
}
if h==0{goto c
}
D= *_i32(a,uint32(h)+16)
Z= *_i32(a,uint32(b)+16)
if D!=Z{goto c
}
aa=Fn37983(m,h+20,b+20,D)
a=m.M
if aa==0{p=g
goto e
}
c:E= *_i32(a,uint32(g)+12)
if E== -1{goto q
}
o=E+l
F= *_i32(a,uint32(o)+24)
if F!=b{g=o
h=F
goto p
}
p=o
e:q=p
f:r=base.B2i32(q!=0)
ab=int32(*_u8(a,uint32(b)+4))
if ab&64!=0{e=r
goto a
}
ac= *_i32(a,uint32(b))
G=ac-1
*_i32(a,uint32(b))=G
if G!=0{e=r
goto a
}
Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
e=r
a:if e!=0{goto r
}
H=2
s: *_i32(a,uint32(l1)+8)=H
goto j
k:i=int64(*_u32(a,uint32(u)+8))
v=0
R=int32(*_u8(a,uint32(d)+8))
if R&4!=0{goto t
}
x= *_i32(a,uint32(d)+16)
U= *_i32(a,uint32(d)+12)
y= *_i32(a,uint32(x+(U|base.I32_wrap_i64(i))<<2))
if y== -1{j=v
goto d
}
z=y
u:f=z+x
af= *_i64(a,uint32(f)+16)
if af!=i{goto g
}
V= *_i32(a,uint32(f)+24)
if V!=0{goto g
}
k=f
h:e=base.B2i32(k!=0)
goto a
d:k=j
goto h
t:ae=int64(*_u32(a,uint32(d)+20))
if uint64(i)<uint64(ae){goto v
}
w:k=0
goto h
v:S= *_i32(a,uint32(d)+16)
w=S+base.I32_wrap_i64(i)<<4
T=int32(*_u8(a,uint32(w)+8))
if T!=0{j=w
goto d
}
goto w
x:j=v
goto d
g:A= *_i32(a,uint32(f)+12)
if A!= -1{z=A
goto u
}
goto x
l:e=1
goto a
m:ag=Fn13772(m,b)
a=m.M
ah= *_i64(a,uint32(b)+8)
s=ah
goto n
o:q=0
goto f
q:q=0
goto f
r:H=3
goto s
}
func Fn8553(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,c,d,f,q,r,s,g,t,h,i,u,v,e,j int32
var k,l,n int32
var o,w,x int64
p=m.G0
b=p-32
m.G0=b
c= *_i32(a,uint32(l1)+24)
d= *_i32(a,uint32(l0)+24)
if d==0{goto d
}
if c==0{goto e
}
q=Fn13687(m,d,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
b:m.G0=b+32
j=0-e
if j!=0{goto f
}
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l1)+12)
n=base.B2i32(uint32(l)<uint32(k))-base.B2i32(uint32(k)<uint32(l))
g:return n
c: *_i32(a,uint32(b)+8)=i
u=Fn13685(m,b+16,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=u
goto b
e: *_i32(a,uint32(b)+16)=d
t= *_i32(a,uint32(d)+4)
x= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b))=x
if t&64!=0{goto h
}
h=262
i: *_i32(a,uint32(b)+24)=h
i=4
goto c
j: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=o
*_i32(a,uint32(b))=c
s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{goto k
}
g=262
l:i=g
goto c
d:o= *_i64(a,uint32(l0)+16)
if c!=0{goto j
}
w= *_i64(a,uint32(l1)+16)
if w<o{goto m
}
f= -1
n:e=f
goto b
m:f=1
goto n
a:return 0
k:g=6
goto l
h:h=6
goto i
f:n=j
goto g
}
func Fn8561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,c,d,g,p,q,r,h,s,i,j,t,u,e,k int32
var l,f int32
var n,v,w int64
o=m.G0
b=o-32
m.G0=b
c= *_i32(a,uint32(l1)+24)
d= *_i32(a,uint32(l0)+24)
if d==0{goto d
}
if c==0{goto e
}
p=Fn13687(m,d,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=p
f:if e!=0{f=e
goto b
}
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l1)+12)
f=base.B2i32(uint32(l)<uint32(k))-base.B2i32(uint32(k)<uint32(l))
b:m.G0=b+32
return f
c: *_i32(a,uint32(b)+8)=j
t=Fn13685(m,b+16,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
goto f
e: *_i32(a,uint32(b)+16)=d
s= *_i32(a,uint32(d)+4)
w= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b))=w
if s&64!=0{goto g
}
i=262
h: *_i32(a,uint32(b)+24)=i
j=4
goto c
i: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=n
*_i32(a,uint32(b))=c
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto j
}
h=262
k:j=h
goto c
d:n= *_i64(a,uint32(l0)+16)
if c!=0{goto i
}
v= *_i64(a,uint32(l1)+16)
if v<n{goto l
}
g= -1
m:f=g
goto b
l:g=1
goto m
a:return 0
j:h=6
goto k
g:i=6
goto h
}
func Fn8690(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,i,j,k,l,n,o,d,p,q,r int32
var s,t,u,v,w,x,y int32
_=p
b= *(*int32)(unsafe.Add(a,_consts[37]))
if b!=0{goto b
}
c:c= *(*int32)(unsafe.Add(a,_consts[38]))
if c!=0{goto d
}
e:Fn13313(m,28001344)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13313(m,28001496)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11233(m,8693501)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11233(m,8688729)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11233(m,8688881)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn8758(m,28005680,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[39]))
if d!=0{goto f
}
g:p=Fn801(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11120(m,9401142)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11120(m,8661837)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11120(m,8653703)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11120(m,9511198)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11120(m,9057044)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11120(m,8807162)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13313(m,28010648)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13313(m,28010096)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:Fn13313(m,b)
a=m.M
e=m.ExcPending
if e==0{f= *(*int32)(unsafe.Add(a,_consts[37]))
Fn38023(m,f)
a=m.M
goto c
}
a:return 0
d:Fn13313(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[38]))
Fn38023(m,h)
a=m.M
goto e
f:Fn38023(m,d)
a=m.M
*(*int32)(unsafe.Add(a,_consts[39]))=0
goto g
}
func Fn8698(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,cp,x,av,cq,aw,cr,U,cs,ax,ay,ct,cu,y,az,j int32
var cv,aA,aB,aC,aD,aE,cw,c,d,cx,h,aF,V,aG,cy,aH int32
var z,o,aI,cz,W,aJ,aK,aL,A,cA,aM,aN,X,aO,cB,aP int32
var B,p,aQ,cC,Y,aR,aS,aT,C,cD,aU,aV,Z,aW,cE,aX int32
var D,q,aY,cF,aa,aZ,a0,a1,E,cG,a2,a3,ab,a4,cH,a5 int32
var F,r,a6,cI,ac,a7,a8,a9,cJ,ba,cK,bb,g,i,ad,k int32
var bc,bd,be,bf,ae,bg,bh,bi,af,bj,bk,bl,bm,bn,bo,bp int32
var bq,br,bs,bt,bu,bv,bw,bx,G,H,ag,I,ah,by,bz,cL int32
var ai,bA,bB,s,J,K,aj,bC,ak,bD,bE,bF,bG,bH,l,L int32
var bI,e,cM,bJ,cN,bK,cO,bL,cP,bM,cQ,bN,cR,bO,cS,bP int32
var cT,cU,bQ,bR,bS,f,bT,al,bU,cV,bV,N,t,bW,cW,am int32
var bX,bY,bZ,O,cX,b0,b1,an,b2,cY,b3,P,u,b4,cZ,ao int32
var b5,b6,b7,Q,c0,b8,b9,ap,ca,c1,cb,R,v,cc,c2,aq int32
var cd,ce,cf,S,c3,cg,ch,ar,ci,c4,cj,T,w,ck,c5,as int32
var cl,cm,cn,c6,b,n,at,co int32
_,_,_,_,_,_,_,_=cz,cC,cF,cI,cW,cZ,c2,c5
au=0
cp=m.G0
x=cp-16
m.G0=x
av=1
cq= *_i32(a,uint32(l0)+28)
if cq!=av{goto k
}
U=l0+48
cs=int32(*_u8(a,uint32(l0)+56))
if cs!=6{goto l
}
cu= *_i32(a,uint32(U))
y=cu
m:az= *_i32(a,uint32(y)+16)
j=y+20
cv=Fn37997(m,j)
a=m.M
if az==cv{goto n
}
aA=1
o:aB=9
aC=U
aD=aA
aE=16
p:Fn11503(m,aB,aD,0,aE,aC)
a=m.M
cw=m.ExcPending
if cw!=0{goto e
}
f:m.G0=x+16
return
n:if az!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto f
k:aw=1
Fn11502(m,aw,aw)
a=m.M
cr=m.ExcPending
if cr==0{aB=av
aC=au
aD=au
aE=0
goto p
}
e:return
l:ax=1
ay=Fn11520(m,U,ax)
a=m.M
ct=m.ExcPending
if ct!=0{goto e
}
if ay!=0{y=ay
goto m
}
aA=ax
goto o
s:at= *_i32(a,uint32(x)+12)
*_i32(a,uint32(l1)+8)=4
co=8
*_i64(a,uint32(l1))=base.I64_extend_i32_u(int32(uint32((at^base.I32_rotr(at,int32(16)))&-16711936)>>(uint(co)%32))^base.I32_rotr(at,co))
goto f
q:c=x+12
d=0
cx=m.G0
h=cx-16
switch d{case 0:goto t
case 1:goto u
default:}
*(*int32)(unsafe.Add(a,_consts[2]))=5
n= -1
b:if n==1{goto s
}
goto r
a:n=b
goto b
u:ba=int32(*_u8(a,uint32(j)))
if ba==58{goto v
}
bb=j
w:g=0
i=bb
ad=ba
k= -1
x:bc=0
if base.B2i32(ad&255==58)&base.B2i32(k<bc)==bc{goto y
}
af=1
bj=0
*_u16(a,uint32(h|g&7<<(uint(af)%32)))=uint16(bj)
bk=i+af
bl=int32(*_u8(a,uint32(i)+1))
if bl==bj{goto z
}
if g!=7{bQ=bl
bR=bk
bS=g
goto g
}
A:n=0
goto b
t:aF=int32(*_i8(a,uint32(j)))
V=aF-48
if 9<uint32(V){b=d
goto a
}
aG=int32(*_i8(a,uint32(j)+1))
if 9<uint32(aG-48){goto B
}
if aF==48{b=d
goto a
}
cy=int32(*_i8(a,uint32(j)+2))
aH=48
z=cy-aH
o=10
aI=V*o+aG-aH
cz=base.B2i32(uint32(z)<uint32(o))
if uint32(z)<uint32(o){goto C
}
W=aI
D:if 255<uint32(W){b=d
goto a
}
if uint32(z)<uint32(o){goto E
}
aJ=2
F:aK=W
aL=aJ
G: *_u8(a,uint32(c))=uint8(aK)
A=j+aL
cA=int32(*_u8(a,uint32(A)))
if cA!=46{b=d
goto a
}
aM=A+1
aN=int32(*_i8(a,uint32(aM)))
X=aN-48
if 9<uint32(X){b=d
goto a
}
aO=int32(*_i8(a,uint32(A)+2))
if 9<uint32(aO-48){goto H
}
if aN==48{b=d
goto a
}
cB=int32(*_i8(a,uint32(A)+3))
aP=48
B=cB-aP
p=10
aQ=X*p+aO-aP
cC=base.B2i32(uint32(B)<uint32(p))
if uint32(B)<uint32(p){goto I
}
Y=aQ
J:if 255<uint32(Y){b=d
goto a
}
if uint32(B)<uint32(p){goto K
}
aR=2
L:aS=Y
aT=aR
M: *_u8(a,uint32(c)+1)=uint8(aS)
C=aT+aM
cD=int32(*_u8(a,uint32(C)))
if cD!=46{b=d
goto a
}
aU=C+1
aV=int32(*_i8(a,uint32(aU)))
Z=aV-48
if 9<uint32(Z){b=d
goto a
}
aW=int32(*_i8(a,uint32(C)+2))
if 9<uint32(aW-48){goto N
}
if aV==48{b=d
goto a
}
cE=int32(*_i8(a,uint32(C)+3))
aX=48
D=cE-aX
q=10
aY=Z*q+aW-aX
cF=base.B2i32(uint32(D)<uint32(q))
if uint32(D)<uint32(q){goto O
}
aa=aY
P:if 255<uint32(aa){b=d
goto a
}
if uint32(D)<uint32(q){goto Q
}
aZ=2
R:a0=aa
a1=aZ
S: *_u8(a,uint32(c)+2)=uint8(a0)
E=a1+aU
cG=int32(*_u8(a,uint32(E)))
if cG!=46{b=d
goto a
}
a2=E+1
a3=int32(*_i8(a,uint32(a2)))
ab=a3-48
if 9<uint32(ab){b=d
goto a
}
a4=int32(*_i8(a,uint32(E)+2))
if uint32(a4-48)<=9{goto T
}
a8=ab
a9=1
U: *_u8(a,uint32(c)+3)=uint8(a8)
cJ=int32(*_u8(a,uint32(a2+a9)))
n=base.B2i32(cJ==0)
goto b
B:aK=V
aL=1
goto G
C:W=z+aI*o
goto D
E:aJ=3
goto F
H:aS=X
aT=1
goto M
I:Y=B+aQ*p
goto J
K:aR=3
goto L
N:a0=Z
a1=1
goto S
O:aa=D+aY*q
goto P
Q:aZ=3
goto R
T:if a3==48{b=d
goto a
}
cH=int32(*_i8(a,uint32(E)+3))
a5=48
F=cH-a5
r=10
a6=ab*r+a4-a5
cI=base.B2i32(uint32(F)<uint32(r))
if uint32(F)<uint32(r){goto V
}
ac=a6
W:if 255<uint32(ac){b=d
goto a
}
if uint32(F)<uint32(r){goto X
}
a7=2
Y:a8=ac
a9=a7
goto U
V:ac=F+a6*r
goto W
X:a7=3
goto Y
v:cK=int32(*_u8(a,uint32(j)+1))
if cK==58{bb=y+21
goto w
}
n=0
goto b
Z:f=0
bT=int32(*_i8(a,uint32(l)))
al=bT-48
if 9<uint32(al){b=f
goto a
}
bU=int32(*_i8(a,uint32(l)+1))
if 9<uint32(bU-48){goto aa
}
if bT==48{b=f
goto a
}
cV=int32(*_i8(a,uint32(l)+2))
bV=48
N=cV-bV
t=10
bW=al*t+bU-bV
cW=base.B2i32(uint32(N)<uint32(t))
if uint32(N)<uint32(t){goto ab
}
am=bW
ac:if 255<uint32(am){b=f
goto a
}
if uint32(N)<uint32(t){goto ad
}
bX=2
ae:bY=am
bZ=bX
af: *_u8(a,uint32(c)+12)=uint8(bY)
O=l+bZ
cX=int32(*_u8(a,uint32(O)))
if cX!=46{b=f
goto a
}
b0=O+1
b1=int32(*_i8(a,uint32(b0)))
an=b1-48
if 9<uint32(an){b=f
goto a
}
b2=int32(*_i8(a,uint32(O)+2))
if 9<uint32(b2-48){goto ag
}
if b1==48{b=f
goto a
}
cY=int32(*_i8(a,uint32(O)+3))
b3=48
P=cY-b3
u=10
b4=an*u+b2-b3
cZ=base.B2i32(uint32(P)<uint32(u))
if uint32(P)<uint32(u){goto ah
}
ao=b4
ai:if 255<uint32(ao){b=f
goto a
}
if uint32(P)<uint32(u){goto aj
}
b5=2
ak:b6=ao
b7=b5
al: *_u8(a,uint32(c)+13)=uint8(b6)
Q=b7+b0
c0=int32(*_u8(a,uint32(Q)))
if c0!=46{b=f
goto a
}
b8=Q+1
b9=int32(*_i8(a,uint32(b8)))
ap=b9-48
if 9<uint32(ap){b=f
goto a
}
ca=int32(*_i8(a,uint32(Q)+2))
if 9<uint32(ca-48){goto am
}
if b9==48{b=f
goto a
}
c1=int32(*_i8(a,uint32(Q)+3))
cb=48
R=c1-cb
v=10
cc=ap*v+ca-cb
c2=base.B2i32(uint32(R)<uint32(v))
if uint32(R)<uint32(v){goto an
}
aq=cc
ao:if 255<uint32(aq){b=f
goto a
}
if uint32(R)<uint32(v){goto ap
}
cd=2
aq:ce=aq
cf=cd
ar: *_u8(a,uint32(c)+14)=uint8(ce)
S=cf+b8
c3=int32(*_u8(a,uint32(S)))
if c3!=46{b=f
goto a
}
cg=S+1
ch=int32(*_i8(a,uint32(cg)))
ar=ch-48
if 9<uint32(ar){b=f
goto a
}
ci=int32(*_i8(a,uint32(S)+2))
if uint32(ci-48)<=9{goto as
}
cm=ar
cn=1
at: *_u8(a,uint32(c)+15)=uint8(cm)
c6=int32(*_u8(a,uint32(cg+cn)))
b=base.B2i32(c6==0)
goto a
g:g=g+1
i=bR
ad=bQ
k=bS
goto x
au:cU=int32(*_u8(a,uint32(ag)+1))
bQ=cU
bR=ag+1
bS=k
goto g
c:bI=int32(*_u16(a,uint32(h)))
e=8
cM=bI<<(uint(e)%32)|int32(uint32(bI)>>(uint(e)%32))
*_u16(a,uint32(c))=uint16(cM)
bJ=int32(*_u16(a,uint32(h)+2))
cN=bJ<<(uint(e)%32)|int32(uint32(bJ)>>(uint(e)%32))
*_u16(a,uint32(c)+2)=uint16(cN)
bK=int32(*_u16(a,uint32(h)+4))
cO=bK<<(uint(e)%32)|int32(uint32(bK)>>(uint(e)%32))
*_u16(a,uint32(c)+4)=uint16(cO)
bL=int32(*_u16(a,uint32(h)+6))
cP=bL<<(uint(e)%32)|int32(uint32(bL)>>(uint(e)%32))
*_u16(a,uint32(c)+6)=uint16(cP)
bM=int32(*_u16(a,uint32(h)+8))
cQ=bM<<(uint(e)%32)|int32(uint32(bM)>>(uint(e)%32))
*_u16(a,uint32(c)+8)=uint16(cQ)
bN=int32(*_u16(a,uint32(h)+10))
cR=bN<<(uint(e)%32)|int32(uint32(bN)>>(uint(e)%32))
*_u16(a,uint32(c)+10)=uint16(cR)
bO=int32(*_u16(a,uint32(h)+12))
cS=bO<<(uint(e)%32)|int32(uint32(bO)>>(uint(e)%32))
*_u16(a,uint32(c)+12)=uint16(cS)
bP=int32(*_u16(a,uint32(h)+14))
cT=bP<<(uint(e)%32)|int32(uint32(bP)>>(uint(e)%32))
*_u16(a,uint32(c)+14)=uint16(cT)
if L==0{goto Z
}
n=1
goto b
h:bC=1
ak=h+aj<<(uint(bC)%32)
bD=(s-aj)<<(uint(bC)%32)+2
if bD!=0{goto av
}
aw:if 6<s{l=J
L=K
goto c
}
bE=1
bF=7-s
if bF<=bE{goto ax
}
bG=bF
ay:bH=bG<<1
if bH==0{l=J
L=K
goto c
}
base.MemoryFill(m,ak,int32(0),bH)
l=J
L=K
goto c
d: *_u16(a,uint32(h|g&7<<1))=uint16(G)
ag=i+H
I=int32(*_u8(a,uint32(ag)))
if I==0{goto az
}
ah=0
if g==7{b=ah
goto a
}
if I==58{goto au
}
if I!=46{b=ah
goto a
}
if base.B2i32(k<0)&base.B2i32(uint32(g)<=5)!=0{b=ah
goto a
}
by=1
bz=g+by
cL=0
*_u16(a,uint32(h|bz&7<<(uint(by)%32)))=uint16(cL)
ai=bz
i:bA=0
bB=base.B2i32(I==bA)
if k<bA{l=i
L=bB
goto c
}
s=ai
J=i
K=bB
aj=k
goto h
j:bn=4
bo=bm+ae<<(uint(bn)%32)
bp=int32(*_i8(a,uint32(i)+2))
bq=bp-48
if 10<=uint32(bq){goto aA
}
bs=bq
aB:bt=bo<<(uint(bn)%32)+bs
bu=int32(*_i8(a,uint32(i)+3))
bv=bu-48
if 10<=uint32(bv){goto aC
}
bx=bv
aD:G=bt<<4+bx
H=4
goto d
aE:bm=bi-87
goto j
y:bd=base.I32_extend8_s(ad)
be=bd-48
if 10<=uint32(be){goto aF
}
ae=be
aG:bg=int32(*_i8(a,uint32(i)+1))
bh=bg-48
if uint32(bh)<10{bm=bh
goto j
}
bi=bg|32
if uint32(bi-97)<=5{goto aE
}
G=ae
H=1
goto d
aF:bf=bd|32
if 5<uint32(bf-97){goto A
}
ae=bf-87
goto aG
z:s=g
J=bk
K=af
aj=g
goto h
aH:G=bt
H=3
goto d
aI:G=bo
H=2
goto d
aA:br=bp|32
if 5<uint32(br-97){goto aI
}
bs=br-87
goto aB
aC:bw=bu|32
if 5<uint32(bw-97){goto aH
}
bx=bw-87
goto aD
az:if 0<=k{ai=g
goto i
}
if g==7{ai=g
goto i
}
n=0
goto b
av:base.MemoryCopy(m,ak-s<<1+14,ak,bD)
goto aw
ax:bG=bE
goto ay
aa:bY=al
bZ=1
goto af
ab:am=N+bW*t
goto ac
ad:bX=3
goto ae
ag:b6=an
b7=1
goto al
ah:ao=P+b4*u
goto ai
aj:b5=3
goto ak
am:ce=ap
cf=1
goto ar
an:aq=R+cc*v
goto ao
ap:cd=3
goto aq
as:if ch==48{b=f
goto a
}
c4=int32(*_i8(a,uint32(S)+3))
cj=48
T=c4-cj
w=10
ck=ar*w+ci-cj
c5=base.B2i32(uint32(T)<uint32(w))
if uint32(T)<uint32(w){goto aJ
}
as=ck
aK:if 255<uint32(as){b=f
goto a
}
if uint32(T)<uint32(w){goto aL
}
cl=2
aM:cm=as
cn=cl
goto at
aJ:as=T+ck*w
goto aK
aL:cl=3
goto aM
}
func Fn8723(m*base.Module,l0 int32){a:=m.M
var b,k,e,f,l,n,g,o,p,q,c,r,h,s,t,u int32
var v,d,w,i,x,y,z,A int32
var j int64
b= *_i32(a,uint32(l0))
k= *_i32(a,uint32(b)+24)
if k!=0{goto d
}
e:p= *_i32(a,uint32(b)+20)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
r= *_i32(a,uint32(c))
h=r-1
*_i32(a,uint32(c))=h
if h==0{goto f
}
t= *_i32(a,uint32(c)+4)
if t&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:Fn11603(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
w= *_i32(a,uint32(d))
i=w-1
*_i32(a,uint32(d))=i
if i==0{goto g
}
y= *_i32(a,uint32(d)+4)
if y&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
d:e=0
f=0
h:l= *_i32(a,uint32(b)+20)
Fn13803(m,l+e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=f+1
o= *_i32(a,uint32(b)+24)
if uint32(g)<uint32(o){e=e+16
f=g
goto h
}
goto e
a:return
f:Fn13596(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
g:Fn13596(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn8940(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,w,b,h,i,x,j,e,k,l,n,o,y,p,q,f int32
var z,c,d,r,A,B,s,t,u,v,C int32
_=A
g=0
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=0
h= *_i32(a,uint32(l0)+28)
if 2<=uint32(h){goto e
}
if h==0{goto f
}
e=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k!=6{goto g
}
p= *_i32(a,uint32(e))
if p!=0{f=p
goto c
}
q=0
c=q
d=q
a: *_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=c
if c!=0{goto h
}
r=4
i:A=Fn11073(m,r,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
j:m.G0=b+16
return
d:Fn11503(m,s,v,0,t,u)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto j
e:i=1
Fn11502(m,0,i)
a=m.M
x=m.ExcPending
if x==0{s=i
t=0
u=g
v=g
goto d
}
b:return
f:j=0
c=j
d=j
goto a
c:z= *_i32(a,uint32(f)+16)
c=f+20
d=z
goto a
g:l=0
n=1
if k==n{c=l
d=l
goto a
}
o=Fn11520(m,e,1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if o!=0{f=o
goto c
}
s=9
t=5
u=e
v=n
goto d
h:r=2
goto i
}
func Fn9124(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,n,o,d,b,p,q,f,r int32
var h,s,e,g,i int64
j=m.G0
c=j-16
m.G0=c
k=int32(*_u8(a,uint32(l1)+8))
if k==4{goto b
}
l=Fn11527(m,l1,c+8,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto c
}
s= *_i64(a,uint32(c)+8)
e=s
d:if e==0{goto e
}
d=int32(uint32(67-base.I32_wrap_i64(base.I64_clz(e)))>>2)
f:b=Fn11462(m,(d+28)&56)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
q=0
*_u8(a,uint32(d+b)+20)=uint8(q)
f=d+19
g=e
g:r=int32(*_u8(a,uint32(base.I32_wrap_i64(g)&15)+uint32(_consts[40])))
*_u8(a,uint32(f+b))=uint8(r)
i=int64(uint64(g)>>4)
if i!=0{f=f-1
g=i
goto g
}
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=b
h:m.G0=c+16
return
b:h= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+8)=h
e=h
goto d
a:return
c:Fn11508(m,1,0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
e:d=1
goto f
}
func Fn9159(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,k,l,n,o,f,p,g,q,d,r,s,b int32
var h,i,t,u,e int64
c=1
j= *_i32(a,uint32(l0)+16)
if j!=60{b=c
goto a
}
k=int32(*_u8(a,uint32(l0)+20))
if k!=36{b=c
goto a
}
l=int32(*_u8(a,uint32(l0)+21))
if l!=50{b=c
goto a
}
n=int32(*_u8(a,uint32(l0)+22))
if n!=121{b=c
goto a
}
o=int32(*_u8(a,uint32(l0)+23))
if o!=36{b=c
goto a
}
f=int32(*_u8(a,uint32(l0)+24))
if 9<uint32((f-48)&255){b=c
goto a
}
p=int32(*_u8(a,uint32(l0)+25))
g=p-48
if 9<uint32(g&255){b=c
goto a
}
q=int32(*_u8(a,uint32(l0)+26))
if q!=36{b=c
goto a
}
h=base.I64_extend_i32_u(g)&255+base.I64_extend_i32_u(f*10+32)&254
if 27<uint64(h-4){b=c
goto a
}
i=12
if l1==0{e=i
goto b
}
d=Fn13251(m,l1,8455750,4)
a=m.M
if d==0{e=i
goto b
}
r=int32(*_u8(a,uint32(d)+8))
if r==4{goto c
}
u=Fn13641(m,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
e=u
b:b=base.B2i32(e!=h)
a:return b
c:t= *_i64(a,uint32(d))
e=t
goto b
d:return 0
}
func Fn9491(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,d,c,n,e,f int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
j= *(*int32)(unsafe.Add(a,_consts[41]))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,8912925,13,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=k
c=Fn11597(m,b+8,d,536879136)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[42]))=c
*_i32(a,uint32(c)+292)=7357
e=28080636
*_i32(a,uint32(c)+280)=e
base.MemoryCopy(m,e,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[43]))=7358
*(*int32)(unsafe.Add(a,_consts[44]))=7359
*(*int32)(unsafe.Add(a,_consts[45]))=16
*(*int32)(unsafe.Add(a,_consts[46]))=207
f=0
*(*int32)(unsafe.Add(a,_consts[47]))=f
m.G0=b+384
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn9543(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,f,b,l,n,o,g,p,q,r,s,h,t,i,u,d int32
var v,w,j,e,x,y,c int32
k=m.G0
f=16
b=k-f
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto d
}
g=0
e:p=Fn11539(m,l,g,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if p!=0{goto a
}
r= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(r))
h= *_i32(a,uint32(s-4))
t=int32(*_u8(a,uint32(h)+16))
if t==0{goto f
}
d=0
v= *_i32(a,uint32(h))
w= *_i32(a,uint32(v)+68)
j= *_i32(a,uint32(w)+40)
if base.I32_popcnt(j)!=1{c=d
goto b
}
e=base.I32_ctz(j)
if 18<uint32(e){c=d
goto b
}
if int32(base.Ui32(int32(401407))>>(uint(e)%32))&1==0{c=d
goto b
}
x= *_i32(a,uint32(e<<2)+uint32(_consts[49]))
y= *_i32(a,uint32(x)+8)
c=y
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
a:m.G0=b+16
return
d:g=l0+f
goto e
c:return
f:i=0
Fn13876(m,i,9022616,i)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
goto a
goto a
}
func Fn9959(m*base.Module)int64{a:=m.M
var w,b,x,y,d,z,h,i,j,A,B,c,C,D int32
var k,l,n,E,F,e,G,H,o,p,f,I,J,q,r,s int64
var K,L,t,N,u,g,v int64
_,_=A,C
w=m.G0
b=w-16
m.G0=b
x= *(*int32)(unsafe.Add(a,_consts[50]))
if x!=0{y=m.G0
d=y-16
m.G0=d
z= *(*int32)(unsafe.Add(a,_consts[51]))
h=Fn37745(m,z,1,d+8)
a=m.M
if h!=0{*(*int32)(unsafe.Add(a,_consts[2]))=h
j= -1
}else{i=0
*_i32(a,uint32(b)+12)=i
k= *_i64(a,uint32(d)+8)
l=1000000000
n=base.I64_div_u_s(k,l)
*_i64(a,uint32(b))=n
E=k-n*l
*_u32(a,uint32(b)+8)=uint32(E)
j=i
}
m.G0=d+16
A=28081792
F= *(*int64)(unsafe.Add(a,_consts[52]))
e=F+10
G=int64(*_i32(a,uint32(b)+8))
H= *_i64(a,uint32(b))
o=G+H*1000000000
if uint64(e)<uint64(o){p=o
}else{p=e
}
if j!=0{f=e
}else{f=p
}
*(*int64)(unsafe.Add(a,_consts[52]))=f
I= *(*int64)(unsafe.Add(a,_consts[53]))
J= *(*int64)(unsafe.Add(a,_consts[54]))
v=I+f-J
}else{B=m.G0
c=B-16
m.G0=c
if b!=0{*_i64(a,uint32(c)+8)=0
C=Fn37745(m,0,1000,c+8)
a=m.M
q= *_i64(a,uint32(c)+8)
r=1000000000
s=base.I64_div_u_s(q,r)
*_i64(a,uint32(b))=s
D=base.I32_div_u_s(base.I32_wrap_i64(q-s*r),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(D)
}else{}
m.G0=c+16
K= *_i64(a,uint32(b)+8)
L= *_i64(a,uint32(b))
t=K*1000+L*1000000000
N= *(*int64)(unsafe.Add(a,_consts[55]))
u=N+10
if uint64(u)<uint64(t){g=t
}else{g=u
}
*(*int64)(unsafe.Add(a,_consts[55]))=g
v=g
}
m.G0=b+16
return v
}
func Fn10011(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,h,c,ag,E,e,n,F,o,ah,G,H,I,ai,aj,ak int32
var al,am,an,p,i,J,q,ao,K,r,f,L,ap,aq,ar,N int32
var as,at,au,O,s,P,av,g,b,Q,R,t,aw,S,ax,d int32
var u,v,ay,az,T,j,aA,U,V,w,x,aB,aC,aD,aE,k int32
var y,z,aF,aG,W,l,aH,X,Y,A,B,aI,aJ,aK,aL,aM int32
var Z,aa,aN,C,D,ab,aO,ac,ad,aP,ae,aQ,aR,aS,aT int32
_=aS
af=m.G0
h=af-16
m.G0=h
c= *_i32(a,uint32(l1))
*_i32(a,uint32(h)+12)=0
ag=int32(*_u8(a,uint32(l2)+12))
if ag!=0{goto d
}
E= *_i32(a,uint32(c)+8)
e= *_i32(a,uint32(E)+8)
n= *_i32(a,uint32(E))
if e!=0{goto i
}
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(l0)+12)
an=base.I32_rem_u_s(int32(-1237862857),am)
p=0
i=0
J=al+an<<2
j:q=0
ao= *_i32(a,uint32(J))
K= *_i32(a,uint32(ao))
if K==q{s=q
goto e
}
r=K
k:f= *_i32(a,uint32(r))
L= *_i32(a,uint32(f)+12)
if e==0{goto l
}
if L==1{goto a
}
aq= *_i32(a,uint32(f)+8)
if p!=aq{goto a
}
ar=int32(*_u8(a,uint32(i)))
N= *_i32(a,uint32(f)+4)
as=int32(*_u8(a,uint32(N)))
if ar!=as{goto a
}
at=Fn37983(m,i,N,p)
a=m.M
if at!=0{goto a
}
m:au= *_i32(a,uint32(f))
*_i32(a,uint32(h+12))=au
s=1
e:if s!=0{goto n
}
aP= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aP+1
ae= *_i32(a,uint32(c)+8)
aQ= *_i32(a,uint32(ae)+8)
aR= *_i32(a,uint32(ae))
aS=Fn9887(m,l0,aQ,aR,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto o
}
d:m.G0=h+16
return
i:if n==0{goto p
}
F=5381
o=e
q:ah=int32(*_i8(a,uint32(o)))
G=ah^F*33
H=o+1
if uint32(H)<uint32(e+n){F=G
o=H
goto q
}
I=G
r:ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(l0)+12)
ak=base.I32_rem_u_s(I,aj)
p=n
i=e
J=ai+ak<<2
goto j
p:I=5381
goto r
s:s=q
goto e
a:O= *_i32(a,uint32(r)+8)
if O!=0{r=O
goto k
}
goto s
l:if L==0{goto a
}
ap= *_i32(a,uint32(f)+4)
if ap==i{goto m
}
goto a
n:P=9581404
av=0
g=Fn37997(m,P)
a=m.M
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(av)
Q=1
*_i32(a,uint32(b)+12)=Q
R=g+Q
*_i32(a,uint32(b)+4)=R
*_i32(a,uint32(b))=g
t=Fn38022(m,R)
a=m.M
*_i32(a,uint32(b)+8)=t
if g!=0{goto t
}
u:aw=0
*_u8(a,uint32(g+t))=uint8(aw)
S= *_i32(a,uint32(c)+8)
ax= *_i32(a,uint32(S)+8)
d= *_i32(a,uint32(S))
u= *_i32(a,uint32(b)+4)
if u==0{goto b
}
v= *_i32(a,uint32(b))
if v==0{goto b
}
if uint32(u-1)<uint32(d+v){goto b
}
ay= *_i32(a,uint32(b)+8)
w=ay
x=v
f:if d!=0{goto v
}
w:aB= *_i32(a,uint32(b)+8)
aC= *_i32(a,uint32(b))
aD=0
*_u8(a,uint32(aB+aC+d))=uint8(aD)
aE= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aE+d
k=1
y= *_i32(a,uint32(b)+4)
if y==0{goto c
}
z= *_i32(a,uint32(b))
if z==0{goto c
}
if uint32(y-1)<uint32(k+z){goto c
}
aF= *_i32(a,uint32(b)+8)
A=aF
B=z
g:base.MemoryCopy(m,A+B,int32(9582284),k)
aI= *_i32(a,uint32(b)+8)
aJ= *_i32(a,uint32(b))
aK=0
*_u8(a,uint32(aI+aJ+k))=uint8(aK)
aL= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aL+k
*_i32(a,uint32(l2))=17
aM= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l2)+4)=aM
Z= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(l2)+8)
if aa!=0{goto x
}
y:aN=Fn37997(m,Z)
a=m.M
C=aN+1
D=Fn38022(m,C)
a=m.M
if D==0{goto h
}
if C==0{goto h
}
base.MemoryCopy(m,D,Z,C)
h:ab=1
*_u8(a,uint32(l2)+12)=uint8(ab)
*_i32(a,uint32(l2)+8)=D
aO= *_i32(a,uint32(b)+12)
ac=aO-ab
*_i32(a,uint32(b)+12)=ac
if ac==0{goto z
}
A:goto d
t:base.MemoryCopy(m,t,P,g)
goto u
b:az= *_i32(a,uint32(b)+8)
T=d+1024
j=Fn38025(m,az,u+T)
a=m.M
*_i32(a,uint32(b)+8)=j
aA= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aA+T
U= *_i32(a,uint32(b))
if U!=0{w=j
x=U
goto f
}
V=0
*_u8(a,uint32(j))=uint8(V)
w=j
x=V
goto f
v:base.MemoryCopy(m,w+x,ax,d)
goto w
c:aG= *_i32(a,uint32(b)+8)
W=1025
l=Fn38025(m,aG,y+W)
a=m.M
*_i32(a,uint32(b)+8)=l
aH= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aH+W
X= *_i32(a,uint32(b))
if X!=0{A=l
B=X
goto g
}
Y=0
*_u8(a,uint32(l))=uint8(Y)
A=l
B=Y
goto g
x:Fn38023(m,aa)
a=m.M
goto y
z:ad= *_i32(a,uint32(b)+8)
if ad!=0{goto B
}
C:Fn38023(m,b)
a=m.M
goto A
B:Fn38023(m,ad)
a=m.M
goto C
o:return
}
func Fn10153(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var G,d,h,r,s,t,e,u,b,i,j,H,I,v,f,J int32
var w,x,k,l,K,L,N,O,P,Q,y,R,S,z,A,c int32
var n,o,T,U,B,g,V,C,D,p,q,W,X,Y,Z int32
var aa,E,F,ab int64
G=m.G0
d=G-16
m.G0=d
if l1==0{goto g
}
*_i32(a,uint32(d))=l2
Q=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if Q!=0{goto h
}
y=9844351
i: *_i32(a,uint32(d)+4)=y
Fn9948(m,l0,9790515,d)
a=m.M
R=m.ExcPending
if R!=0{goto j
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if S==0{goto d
}
z=23640224
k:A= *_i32(a,uint32(z))
c=Fn37997(m,A)
a=m.M
n= *_i32(a,uint32(l0)+4)
if n==0{goto a
}
o= *_i32(a,uint32(l0))
if o==0{goto a
}
if uint32(n-1)<uint32(c+o){goto a
}
T= *_i32(a,uint32(l0)+8)
p=T
q=o
e:if c!=0{goto l
}
m:W= *_i32(a,uint32(l0)+8)
X= *_i32(a,uint32(l0))
Y=0
*_u8(a,uint32(W+X+c))=uint8(Y)
Z= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=Z+c
d:m.G0=d+16
return
g:aa= *(*int64)(unsafe.Add(a,_consts[56]))
E=1
F=aa-E
if uint64(F)<=uint64(E){goto n
}
o:e=23640368
b:u= *_i32(a,uint32(e))
b=Fn37997(m,u)
a=m.M
i= *_i32(a,uint32(l0)+4)
if i==0{goto c
}
j= *_i32(a,uint32(l0))
if j==0{goto c
}
if uint32(i-1)<uint32(b+j){goto c
}
H= *_i32(a,uint32(l0)+8)
k=H
l=j
f:if b!=0{goto p
}
q:K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(l0))
N=0
*_u8(a,uint32(K+L+b))=uint8(N)
O= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=O+b
P=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if P!=1{goto d
}
z=e+40
goto k
n:h=23640272
if base.I32_wrap_i64(F)==1{e=h
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[57]))
if r== -1{goto r
}
t=r
s:if t!=0{e=h
goto b
}
ab= *(*int64)(unsafe.Add(a,_consts[56]))
if ab==2{e=h
goto b
}
goto o
r:s=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[57]))=s
t=s
goto s
c:I= *_i32(a,uint32(l0)+8)
v=b+1024
f=Fn38025(m,I,i+v)
a=m.M
*_i32(a,uint32(l0)+8)=f
J= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=J+v
w= *_i32(a,uint32(l0))
if w!=0{k=f
l=w
goto f
}
x=0
*_u8(a,uint32(f))=uint8(x)
k=f
l=x
goto f
p:base.MemoryCopy(m,k+l,u,b)
goto q
h:y=8783619
goto i
j:return
a:U= *_i32(a,uint32(l0)+8)
B=c+1024
g=Fn38025(m,U,n+B)
a=m.M
*_i32(a,uint32(l0)+8)=g
V= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=V+B
C= *_i32(a,uint32(l0))
if C!=0{p=g
q=C
goto e
}
D=0
*_u8(a,uint32(g))=uint8(D)
p=g
q=D
goto e
l:base.MemoryCopy(m,p+q,A,c)
goto m
}
func Fn10203(m*base.Module,l0 int32){a:=m.M
var g,h,c,b,i,d,j,k,l,n,o,p,q,r,s,e int32
var t,u,v,w,x int32
var f,y int64
g=m.G0
h=m.G4
if g-h<65536{goto b
}
c=m.G0
b=c+ -64
m.G0=b
f=Fn9959(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
y= *(*int64)(unsafe.Add(a,_consts[59]))
*_f64(a,uint32(b)+48)=base.F64_div(base.F64_convert_i64_u(f-y),float64(1e+09))
d=Fn9949(m,9608831,c+-16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=d
Fn9881(m,k,8635152,c+-32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn38023(m,d)
a=m.M
n= *_i32(a,uint32(l0))
o= *(*int32)(unsafe.Add(a,_consts[60]))
p= *_i32(a,uint32(o+8))
*_i32(a,uint32(b)+16)=p
Fn9881(m,n,8438779,c+-48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0))
Fn9881(m,r,9843598,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=Fn9960(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=e
Fn9881(m,u,9836926,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn38023(m,e)
a=m.M
w= *_i32(a,uint32(l0))
Fn9882(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b- -64
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10282(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,b,K,L,j,N,v,k,w,d,e,x,O,P,y,l int32
var z,n,f,A,B,Q,o,R,C,p,D,g,h,E,S,T int32
var F,q,G,r,i,U,V,W,s,X,Y,Z,aa,ab,ac,ad int32
var c int32
var H,ae,af,t,ag,I,ah,ai,u,aj int64
_,_,_,_=L,Q,ae,ah
J=m.G0
b=J-16
m.G0=b
if l3!=0{goto k
}
Q=28085400
I= *_i64(a,uint32(l1)+8)
if I==0{goto l
}
u=I
m:o= *(*int32)(unsafe.Add(a,_consts[61]))
R= *(*int32)(unsafe.Add(a,_consts[62]))
C= *_i32(a,uint32(o+(R|base.I32_wrap_i64(u))<<2))
if C== -1{goto n
}
p=C+o
D= *_i32(a,uint32(p)+24)
if D==l1{r=p
goto f
}
g=p
h=D
o:aj= *_i64(a,uint32(g)+16)
if aj!=u{goto c
}
if h==0{goto c
}
E= *_i32(a,uint32(h)+16)
S= *_i32(a,uint32(l1)+16)
if E!=S{goto c
}
T=Fn37983(m,h+20,l1+20,E)
a=m.M
if T==0{r=g
goto f
}
c:F= *_i32(a,uint32(g)+12)
if F== -1{goto p
}
q=F+o
G= *_i32(a,uint32(q)+24)
if G!=l1{g=q
h=G
goto o
}
r=q
f:i=r
g:if i!=0{goto q
}
h:U=Fn13588(m,l0,l1,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=U
b:m.G0=b+16
return c
d:if l2==2{c=1
goto b
}
X=Fn10325(m,l0-16,s,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto r
}
if l2==1{goto s
}
ac=int32(*_u8(a,uint32(b)+8))
Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=base.B2i32(ac!=1)
goto b
q:W= *_i32(a,uint32(i))
s=W
goto d
k:K= *_i32(a,uint32(l3))
if K!=28085400{goto t
}
B= *_i32(a,uint32(l3)+4)
if B==0{goto h
}
s=B
goto d
t:L=28085400
H= *_i64(a,uint32(l1)+8)
if H==0{goto u
}
t=H
v:j= *(*int32)(unsafe.Add(a,_consts[61]))
N= *(*int32)(unsafe.Add(a,_consts[62]))
v= *_i32(a,uint32(j+(N|base.I32_wrap_i64(t))<<2))
if v== -1{goto w
}
k=v+j
w= *_i32(a,uint32(k)+24)
if w==l1{n=k
goto i
}
d=k
e=w
x:ag= *_i64(a,uint32(d)+16)
if ag!=t{goto e
}
if e==0{goto e
}
x= *_i32(a,uint32(e)+16)
O= *_i32(a,uint32(l1)+16)
if x!=O{goto e
}
P=Fn37983(m,e+20,l1+20,x)
a=m.M
if P==0{n=d
goto i
}
e:y= *_i32(a,uint32(d)+12)
if y== -1{goto y
}
l=y+j
z= *_i32(a,uint32(l)+24)
if z!=l1{d=l
e=z
goto x
}
n=l
i:f=n
j:if f==0{goto h
}
A= *_i32(a,uint32(f))
*_i32(a,uint32(l3)+4)=A
*_i32(a,uint32(l3))=28085400
s=A
goto d
u:ae=Fn13772(m,l1)
a=m.M
af= *_i64(a,uint32(l1)+8)
t=af
goto v
w:f=0
goto j
y:f=0
goto j
l:ah=Fn13772(m,l1)
a=m.M
ai= *_i64(a,uint32(l1)+8)
u=ai
goto m
n:i=0
goto g
p:i=0
goto g
a:return 0
r:c=0
goto b
s:Z=Fn13668(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13803(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=Z
goto b
}
func Fn10380(m*base.Module,l0 int32){a:=m.M
var l,d,e,f,n,o,p,q,c,r,s,g,h,t,u,v int32
var w,i,x,y,b,j,z,k,A int32
_,_=t,x
Fn13600(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=l0-56
e=l0-52
f= *_i32(a,uint32(e))
if f!=0{goto c
}
d:Fn1857(m,l0-24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(d))
if c!=0{goto e
}
f:g=l0-12
h= *_i32(a,uint32(g))
if h!=0{goto g
}
h:i= *_i32(a,uint32(l0-40))
if i!=0{goto i
}
j:b= *_i32(a,uint32(l0-8))
if b==0{goto b
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto b
}
z= *_i32(a,uint32(b))
k=z-1
*_i32(a,uint32(b))=k
if k!=0{goto b
}
if j&128!=0{goto k
}
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:return
a:return
c:Fn13313(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(e))
Fn11459(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto d
e:r= *_i32(a,uint32(c)+168)
if r!=0{goto l
}
m:Fn37085(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d))=0
goto f
l: *_i32(a,uint32(c)+168)=0
goto m
g:t=Fn446(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(g))
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:x=Fn416(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto j
k:Fn38023(m,b)
a=m.M
return
}
func Fn10384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,j,c,k,d int32
var l,n,o,p int64
e=m.G0
b=e-16
m.G0=b
switch l2{case 0,3:goto a
default:}
f= *_i32(a,uint32(l1)+16)
switch f-15{case 0:goto d
case 1:goto e
default:}
a:g=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
d=g
f:m.G0=b+16
return d
c:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i)+4)
c=20
*_i32(a,uint32(b)+4)=l1+c
*_i32(a,uint32(b))=j+c
Fn13876(m,0,9024041,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=28089048
goto f
e:o= *_i64(a,uint32(l1)+20)
p= *_i64(a,uint32(l1+28))
if o^7813865635464110445|(p^7526764457484448865)==0{goto c
}
goto a
d:l= *_i64(a,uint32(l1)+20)
n= *_i64(a,uint32(l1+27))
if l^7813865635464110445|(n^8318818485403935084)!=0{goto a
}
goto c
b:return 0
}
func Fn10535(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,i,j,e,q,r,s,t,c,u,d,f,g,k,l int32
var n,o,p int32
var v,w int64
b=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if b!=0{goto b
}
h=0
c:if l0!=0{goto d
}
i=0
e:j=l0+i
if b!=0{goto f
}
e=l1
g:if l2!=0{goto h
}
s=Fn11463(m,j,e)
a=m.M
t=m.ExcPending
if t!=0{goto i
}
c=s
j:if b==0{goto a
}
*_i32(a,uint32(c))=l1
u=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if u!=1{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[65]))
if d==0{goto a
}
if l2!=0{goto k
}
f=70
l:if l2!=0{goto m
}
g=69
n:k= *_i32(a,uint32(d))
if g!=k{goto o
}
p:if k==f{goto a
}
n=d+f<<3
w= *_i64(a,uint32(n)+8)
*_i64(a,uint32(n)+8)=w+base.I64_extend_i32_u(l1)
a:if b!=0{goto q
}
o=0
r:if c!=0{goto s
}
p=0
t:return c+p
b:h= -8
goto c
d:i=h
goto e
f:e=l1+8
goto g
h:q=Fn11469(m,j,e)
a=m.M
r=m.ExcPending
if r==0{c=q
goto j
}
i:return 0
k:f=78
goto l
m:g=77
goto n
o:l=d+g<<3
v= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l)+8)=v+1
goto p
q:o=8
goto r
s:p=o
goto t
}
func Fn10587(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,f,g,o,p,q,r,s,t,u,v,c,w,h int32
var i,d,x,e,y,b,z int32
var j,A,B,C int64
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
f=1
g=0
o= *_i32(a,uint32(l0)+864)
p= *_i32(a,uint32(o)+16)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q!=0{b=f
goto a
}
s= *_i32(a,uint32(l0)+864)
t= *_i32(a,uint32(s)+20)
u=m.T0[t].(func(*base.Module,int32)int32)(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if u!=0{b=f
goto a
}
c=0
w= *_i32(a,uint32(l0)+708)
if w!=0{b=c
goto a
}
h= *_i32(a,uint32(l0)+88)
j= *_i64(a,uint32(h)+8)
if j==0{b=c
goto a
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if i!=1{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[65]))
if d==0{goto b
}
x= *_i32(a,uint32(d))
if x==43{goto b
}
A= *_i64(a,uint32(d)+352)
*_i64(a,uint32(d)+352)=A+j
b:if i==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+788)
if e==0{b=c
goto a
}
y= *_i32(a,uint32(e))
if y==43{b=c
goto a
}
B= *_i64(a,uint32(e)+352)
C= *_i64(a,uint32(h)+8)
*_i64(a,uint32(e)+352)=B+C
b=c
a:z=m.G0
m.G0=z+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,p,d,q,r,s int32
var t,u,v,w,x,y,e int32
var z,A,B,C int64
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+136)
j= *_i32(a,uint32(l0)+788)
k=int32(*_u8(a,uint32(l0)+868))
c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+64)
z= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=z
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,b+24,k,j,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
e=1
d:m.G0=b+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:d= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+788)
r= *_i32(a,uint32(l0)+136)
s= *_i32(a,uint32(d)+8)
t= *_i32(a,uint32(s)+36)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,d,q,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+860)
w= *_i32(a,uint32(v)+72)
A= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+16)=A
B= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+8)=B
C= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=C
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b+16,b+8,b,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
goto d
}
func Fn10722(m*base.Module,l0 int32)int32{a:=m.M
var j,b,c,d,k,l,n,g,o,p,h,q,f,r,s,t int32
var u,v,w,x,y,z,i,A,B,e int32
_=v
j=m.G0
b=j-544
m.G0=b
if l0!=0{goto c
}
d:e=1
b:m.G0=b+544
return e
e:d= *_i32(a,uint32(c))
if d==0{goto f
}
k= *_i32(a,uint32(d)+8)
l= *_i32(a,uint32(k)+32)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=1
o= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(o))
h=m.T0[p].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h==1{goto g
}
*_i32(a,uint32(c)+24)=1
i= *_i32(a,uint32(c)+52)
A=int32(*_u16(a,uint32(b)+16))
*_i32(a,uint32(i)+4)=A
B=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(i))=B
e=h
goto b
c:c= *_i32(a,uint32(l0))
if c!=0{goto e
}
goto d
f:e=1
goto b
a:return 0
g:f= *_i32(a,uint32(c)+28)
if f==0{e=g
goto b
}
r= *_i32(a,uint32(f)+112)
m.T0[r].(func(*base.Module,int32))(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(d)+864)
u= *_i32(a,uint32(t)+168)
v=m.T0[u].(func(*base.Module,int32)int32)(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c)+700)
y= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.MemoryFill(m,c,int32(0),int32(712))
e=g
goto b
}
func Fn10760(m*base.Module,l0 int32){a:=m.M
var n,o,p,b,f,g,c,h,i,q,j,r,s,t,d,k int32
var u,l,v,w,x,e,y,z,A,B,C,D int32
_=z
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
f= *_i32(a,uint32(b)+48)
if f!=0{goto d
}
e:e= *_i32(a,uint32(b)+28)
if e!=0{goto f
}
g:B= *_i32(a,uint32(b)+88)
Fn13518(m,B+524)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:D=m.G0
m.G0=D+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b)+32)
if g!=0{goto h
}
l=f
i:v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v)+140)
m.T0[w].(func(*base.Module,int32,int32))(m,l0,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+48)=0
goto e
h:c=0
h=g
i=0
j:q= *_i32(a,uint32(b)+48)
j=q+c
r=int32(*_u8(a,uint32(j+16)))
if r==1{goto k
}
d=h
l:k=i+1
if uint32(k)<uint32(d){c=c+24
h=d
i=k
goto j
}
u= *_i32(a,uint32(b)+48)
l=u
goto i
k:Fn13803(m,j)
a=m.M
s=m.ExcPending
if s==0{t= *_i32(a,uint32(b)+32)
d=t
goto l
}
a:return
f:y= *_i32(a,uint32(e)+108)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,e,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto g
}
func Fn10817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,p,q,r,s,h,b,e,f,t,i,j,c,g int32
var k,d,u,v,w int32
var x,y int64
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+80)
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
h=0
if l2==h{c=h
g=0
goto d
}
b=l2
e=l1
f:f=Fn11211(m,r,e,b)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if f<=0{c=b
g=1
goto d
}
i=b-f
if i!=0{b=i
e=e+f
goto f
}
j=0
c=j
g=j
d:k=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if k!=1{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[65]))
if d==0{goto a
}
u= *_i32(a,uint32(d))
if u==1{goto a
}
x= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+16)=x+base.I64_extend_i32_u(l2-c)
a:if l3==0{goto b
}
if k==0{goto b
}
v= *_i32(a,uint32(l3))
if v==1{goto b
}
y= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(l3)+16)=y+base.I64_extend_i32_u(l2-c)
b:w=m.G0
m.G0=w+32
return g
e:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,r,d,s,c int32
var t,u,e,v,w int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
b=h-32
m.G0=b
switch l1-4{case 0:goto e
case 1:goto f
default:}
p= *_i32(a,uint32(l5)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,l5,2027,9431854,8514066)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
d=1
Fn10898(m,0,d,8721341,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=d
b:if l2!=0{goto c
}
t= *_i32(a,uint32(l5)+520)
if t!=2027{goto c
}
u=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+4)=u
e=2
v= *_i32(a,uint32(l3<<(uint(e)%32))+uint32(_consts[67]))
*_i32(a,uint32(b))=v
Fn10898(m,0,e,9094393,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:m.G0=b+32
return c
d:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l0)+84)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,l5,l6)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto b
e:i= *_i32(a,uint32(l0)+80)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l5,l6,l4,l7)
a=m.M
k=m.ExcPending
if k==0{c=j
goto b
}
a:return 0
}
func Fn10978(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,c,d,l,n,o,p,e,q,r,s,f,g int32
var t,h int32
var u int64
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
b=k-16
m.G0=b
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
h= -1
c:m.G0=b+16
return h
a:base.Wasm_trap_unreachable()
for{}
b:d=0
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l1))
m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32))(m,l,n,b+12,b+8,o)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto e
}
s= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+20)=s
u= *_i64(a,uint32(l1)+8)
*_i32(a,uint32(l1)+12)=0
*_i64(a,uint32(l1)+24)=u
*_i64(a,uint32(l1)+4)=0
f= *_i32(a,uint32(l1)+16)
g= -2
*_i32(a,uint32(l1)+16)=f&g
t= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=t&g|f&1
f:h=0
goto c
d:return 0
e: *_i32(a,uint32(l1)+20)=e
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+28)=q
r= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=r|1
goto f
}
func Fn11043(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,b,c,d,q,e,f,g,r,h,i,s,t,u int32
var j,v,k,w,x,y,z,A,B,l,C,D int32
_=A
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
b= *(*int32)(unsafe.Add(a,_consts[68]))
if b==0{goto b
}
c=71
d=Fn37989(m,b,c)
a=m.M
q=int32(*_u8(a,uint32(d)))
if q==c{goto e
}
e=0
f:if e==0{goto g
}
h:i=0
s= *(*int32)(unsafe.Add(a,_consts[72]))
m.T0[s].(func(*base.Module,int32,int32,int32))(m,1,i,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i:A=Fn13286(m,28089216,l0,28086376)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[71]))
C= *_i32(a,uint32(l))
*_i32(a,uint32(l))=C+1
D=m.G0
m.G0=D+32
return 0
d:base.Wasm_trap_unreachable()
for{}
b:u=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if u==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[71]))
v= *_i32(a,uint32(j))
k=v-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[71]))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[70]))=775
*(*int32)(unsafe.Add(a,_consts[71]))=y
goto i
e:e=d
goto f
g:f=103
g=Fn37989(m,b,f)
a=m.M
r=int32(*_u8(a,uint32(g)))
if r==f{goto j
}
h=0
k:if h==0{goto b
}
goto h
j:h=g
goto k
a:return 0
}
func Fn11045(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,b,c,d,q,e,f,g,r,h,i,s,t,u int32
var j,v,k,w,x,y,z,A,B,l,C,D int32
_=A
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
b= *(*int32)(unsafe.Add(a,_consts[68]))
if b==0{goto b
}
c=67
d=Fn37989(m,b,c)
a=m.M
q=int32(*_u8(a,uint32(d)))
if q==c{goto e
}
e=0
f:if e==0{goto g
}
h:i=0
s= *(*int32)(unsafe.Add(a,_consts[72]))
m.T0[s].(func(*base.Module,int32,int32,int32))(m,2,i,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i:A=Fn13286(m,28089216,l0,28086392)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[75]))
C= *_i32(a,uint32(l))
*_i32(a,uint32(l))=C+1
D=m.G0
m.G0=D+32
return 0
d:base.Wasm_trap_unreachable()
for{}
b:u=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if u==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[75]))
v= *_i32(a,uint32(j))
k=v-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[75]))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=775
*(*int32)(unsafe.Add(a,_consts[75]))=y
goto i
e:e=d
goto f
g:f=99
g=Fn37989(m,b,f)
a=m.M
r=int32(*_u8(a,uint32(g)))
if r==f{goto j
}
h=0
k:if h==0{goto b
}
goto h
j:h=g
goto k
a:return 0
}
func Fn11341(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_,_,_=h,k,o,r
c=m.G0
b=c+ -64
m.G0=b
switch l1-4{case 0:goto d
default:case 4:goto e
}
if l1&6!=2{goto c
}
*_i32(a,uint32(b))=l2
n= *(*int32)(unsafe.Add(a,_consts[76]))
o=Fn37939(m,n,9091927,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b- -64
return
c: *_i32(a,uint32(b)+16)=l2
q= *(*int32)(unsafe.Add(a,_consts[76]))
r=Fn37939(m,q,9091867,c+-48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d: *_i32(a,uint32(b)+48)=l2
j= *(*int32)(unsafe.Add(a,_consts[76]))
k=Fn37939(m,j,9091871,c+-16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e:d= *_i32(a,uint32(l0)+60)
if uint32(d)<=uint32(l2){goto c
}
e= *_i32(a,uint32(l0)+80)
f= *_i32(a,uint32(e+l2<<2))
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+36)=f+20
g= *(*int32)(unsafe.Add(a,_consts[76]))
h=Fn37939(m,g,9522066,c+-32)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
}
func Fn11467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,j,c int32
var d int64
e=m.G0
b=e-16
m.G0=b
d=base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
if 4294967296<=uint64(d){goto a
}
i=Fn11463(m,l0,base.I32_wrap_i64(d))
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c=i
c:m.G0=b+16
return c
a:f= *(*int32)(unsafe.Add(a,_consts[60]))
g=int32(*_u8(a,uint32(f)+172))
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b)+8)=l3
Fn11410(m,g,9513995,b)
a=m.M
h=m.ExcPending
if h==0{c=0
goto c
}
b:return 0
}
func Fn11517(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,c,f,j,g,d,k,h,e,l int32
var n int64
i=m.G0
b=i-32
m.G0=b
c= *_i32(a,uint32(l2)+16)
f=c&2
j=int32(*_u8(a,uint32(l2)))
if j==1{goto d
}
n= *_i64(a,uint32(l2)+360)
*_i32(a,uint32(b)+20)=l1
*_i64(a,uint32(b)+24)=n
if f!=0{e=8502413
goto a
}
if c&1!=0{e=8995714
goto a
}
if c&268435456!=0{goto e
}
h=8549002
f:e=h
a: *_i32(a,uint32(b)+16)=e
Fn13870(m,l0,9534512,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
g:m.G0=b+32
return
d: *_i32(a,uint32(b)+4)=l1
if f!=0{d=8502413
goto c
}
if c&1!=0{d=8995714
goto c
}
if c&268435456!=0{goto h
}
g=8549002
i:d=g
c: *_i32(a,uint32(b))=d
Fn13870(m,l0,9201695,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto g
h:g=8769402
goto i
b:return
e:h=8769402
goto f
}
func Fn11556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var y,b,d,z,n,A,o,g,B,h,e,p,i,q,r,s int32
var j,C,t,u,v,D,c,E,F,G,H int32
var w,k,x,l,f,I int64
_,_=E,G
y=m.G0
b=y-32
m.G0=b
d=Fn11462(m,(l4+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(d)+16)=l4
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if l4!=0{goto d
}
e:A=0
*_u8(a,uint32(l4+n))=uint8(A)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=d
o= *_i32(a,uint32(l0))
g=int32(*_i8(a,uint32(l1)))
if 57<g{goto b
}
if g<=47{goto f
}
g:h=b+24
e=0
p=int32(*_u8(a,uint32(l1)))
i=base.B2i32(p==45)
q=l1+i
w=int64(*_i8(a,uint32(q)))
if base.B2i32(1<uint32(l2))&base.B2i32(w==48)!=0{c=e
goto a
}
if 19<l2-i{c=e
goto a
}
k=w-48
*_i64(a,uint32(h))=k
if p==45{goto h
}
r=1
i:if l2!=r{goto j
}
f=k
k:D=int32(*_u8(a,uint32(l1)))
if D==45{goto l
}
if f<0{c=e
goto a
}
m:c=1
a:if c==0{goto b
}
I= *_i64(a,uint32(b)+24)
E=Fn13303(m,o,I,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
n:m.G0=b+32
return
c:return
d:base.MemoryCopy(m,n,l3,l4)
goto e
b:G=Fn13293(m,o,l1,l2,b+8)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
goto n
f:if g!=45{goto b
}
B=int32(*_u8(a,uint32(l1)+1))
if uint32((B-58)&255)<246{goto b
}
goto g
h:r=2
goto i
j:s=i^ -1+l2
x=k
j=q+1
o:C=int32(*_u8(a,uint32(j)))
t=C-48
if 9<uint32(t&255){c=e
goto a
}
l=x*10+base.I64_extend_i32_u(t)&255
*_i64(a,uint32(h))=l
u=1
v=s-u
if v!=0{s=v
x=l
j=j+u
goto o
}
f=l
goto k
l:if f-1<0{c=e
goto a
}
*_i64(a,uint32(h))=0-f
goto m
}
func Fn11627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,c,j,k,l,n,d,o,e,p,b,q,r,f,s,g int32
var t int32
var h int64
_=q
i=m.G0
c=i-16
m.G0=c
j=int32(*_u8(a,uint32(l0)))
if j==1{goto c
}
d=Fn11462(m,(l2+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=l2
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if l2!=0{goto d
}
e:p=0
*_u8(a,uint32(l2+e))=uint8(p)
b=d
f:h=0
*_i64(a,uint32(c))=h
*_i64(a,uint32(c)+8)=h
q=Fn11625(m,l0,b,l3,1,0,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
s= *_i32(a,uint32(b))
g=s-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto g
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=c+16
return
c:k= *(*int32)(unsafe.Add(a,_consts[41]))
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,1)
a=m.M
n=m.ExcPending
if n==0{b=l
goto f
}
a:return
d:base.MemoryCopy(m,e,l1,l2)
goto e
g:Fn38023(m,b)
a=m.M
goto b
}
func Fn11661(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,g,e,h,i,f,c,p,b,q,r,j,k,l,n int32
var s int32
o=l0
d= *(*int32)(unsafe.Add(a,_consts[77]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 32<=uint32(g-e){goto a
}
h=48
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:c=Fn11462(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[77]))=c
*_i32(a,uint32(c)+4)=c+f
*_i32(a,uint32(c))=c+48
b=c+16
e: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=1
q=0
*_u16(a,uint32(b)+2)=uint16(q)
*_u16(a,uint32(b))=uint16(o)
if l1!=0{goto f
}
s= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(b)+4)=s
return b
a: *_i32(a,uint32(d))=e+32
b=e
goto e
b:f=h
goto c
d:return 0
f:r=int32(*_u16(a,uint32(l1)))
if r&65534==64{goto g
}
j=4
h:k= *_i32(a,uint32(l1+j))
l= *(*int32)(unsafe.Add(a,_consts[78]))
if uint32(k)<uint32(l){goto i
}
n=l
j: *_i32(a,uint32(b)+4)=n
return b
g:j=20
goto h
i:n=k
goto j
}
func Fn11688(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,n,b,o,c,p,d,q,r,s,e,k,t,u,v,f int32
var w,g,x,h,y,z,A,i,l,B,C int32
_,_=q,y
j=int32(*_u16(a,uint32(l1)))
if base.B2i32(j!=256)&base.B2i32(j!=64)==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto c
}
o= *_i32(a,uint32(b)+16)
c=o+1
p= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(p){e=c
k=b
goto d
}
d=c
e:q=Fn13743(m,l0,d,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
e=d
k=s
d:t=40
*_u8(a,uint32(e+k+19))=uint8(t)
u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+16)=e
Fn11674(m,l0,l1,0,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f= *_i32(a,uint32(l0))
if f==0{goto f
}
w= *_i32(a,uint32(f)+16)
g=w+1
x= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(x){i=g
l=f
goto g
}
h=g
h:y=Fn13743(m,l0,h,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0))
i=h
l=A
g:B=41
*_u8(a,uint32(i+l+19))=uint8(B)
C= *_i32(a,uint32(l0))
*_i32(a,uint32(C)+16)=i
return
b:Fn11685(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
c:d=1
goto e
f:h=1
goto h
}
func Fn11702(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,s,b,h,i,t,d,e,j,k,u,l,n,o,p,v int32
var q,f,w,r,c,x,y,z,A,B int32
g=0
s=m.G0
b=s-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if 2<=uint32(h){goto d
}
if h==0{c=1
goto a
}
d=l0+48
e=int32(*_u8(a,uint32(l0)+56))
if e==6{goto e
}
j=1
if e==j{c=e
goto a
}
k=Fn11520(m,d,1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if k!=0{f=k
goto c
}
l=9
n=d
o=j
p=5
f:Fn11503(m,l,o,0,p,n)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g:m.G0=b+16
return
a: *_i32(a,uint32(b)+8)=c
x= *(*int32)(unsafe.Add(a,_consts[79]))
y= *_i32(a,uint32(l0)+16)
z= *(*int32)(unsafe.Add(a,_consts[24]))
A= *_i32(a,uint32(z)+112)
Fn11630(m,x,y,A,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto g
c: *_i32(a,uint32(b))=f
w=int32(*_u8(a,uint32(f)+4))
if w&64!=0{goto h
}
r=262
i:c=r
goto a
e:q= *_i32(a,uint32(d))
if q==0{c=1
goto a
}
f=q
goto c
d:i=1
Fn11502(m,0,i)
a=m.M
t=m.ExcPending
if t==0{l=i
n=g
o=g
p=0
goto f
}
b:return
h:r=6
goto i
}
func Fn11785(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,n,o,p,q,c,r,s,t,u int32
var v,d,w,e,x,y int32
var f int64
_=u
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
k=Fn11538(m,j,8792742,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!= -1{goto d
}
e:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:n= *_i32(a,uint32(b)+40)
o= *_i32(a,uint32(b)+32)
Fn11786(m,b+16,1,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+16)
c=Fn11985(m,q,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c)+16)
t= *(*int32)(unsafe.Add(a,_consts[80]))
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,c+20,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto b
}
w= *_i32(a,uint32(c))
e=w-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
if d&128!=0{goto f
}
Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:Fn13803(m,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
f:Fn38023(m,c)
a=m.M
goto b
}
func Fn11807(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,d,v,w,e,x,y,z,A,c,B,C,D,E,F int32
var G,H,I,J,K,f,g,h,L,o,i,j,k,p,q,r int32
var l,s,n,b int32
t=int32(*_u8(a,uint32(l0)+8))
if t!=8{goto b
}
u=int32(*_u8(a,uint32(l1)+8))
if u!=8{goto b
}
d= *_i32(a,uint32(l0))
v= *_i32(a,uint32(d)+20)
w= *_i32(a,uint32(v)+96)
e= *_i32(a,uint32(l1))
x= *_i32(a,uint32(e)+20)
y= *_i32(a,uint32(x)+96)
if w==y{goto d
}
b:z=Fn13586(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto e
}
return z
d:c=1
B=int32(*_u8(a,uint32(d)+54))
if B&128==0{b=c
goto a
}
C=int32(*_u8(a,uint32(e)+54))
if C&128==0{b=c
goto a
}
D= *_i32(a,uint32(d)+204)
E= *_i32(a,uint32(e)+204)
if D!=E{b=c
goto a
}
F= *_i32(a,uint32(d)+208)
G= *_i32(a,uint32(e)+208)
if F!=G{b=c
goto a
}
H=int32(*_u8(a,uint32(d)+48))
I=int32(*_u8(a,uint32(e)+48))
if H!=I{b=c
goto a
}
J= *_i32(a,uint32(d)+60)
K= *_i32(a,uint32(e)+60)
if J!=K{b=c
goto a
}
f= *_i32(a,uint32(d)+56)
g= *_i32(a,uint32(e)+56)
if f!=g{goto f
}
g:b=0
a:return b
e:return 0
f:h= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(g)+16)
if h!=L{b=c
goto a
}
o=20
i=0
if h==i{n=i
goto c
}
j=f+o
k=g+o
p=h
h:q=int32(*_u8(a,uint32(j)))
r=int32(*_u8(a,uint32(k)))
if q==r{goto i
}
n=q-r
c:if n!=0{b=c
goto a
}
goto g
i:l=1
s=p-l
if s!=0{j=j+l
k=k+l
p=s
goto h
}
n=i
goto c
}
func Fn11866(m*base.Module,l0 int32){a:=m.M
var h,w,x,y,z,b,A,i,j,k,f,l,B,C,D,c int32
var g,n,E,o,F,G,H,e,p,q,I,r,J,s,d,K int32
var t,L,u,N,O,P,Q,v,R,S,T int32
h=int32(*_u16(a,uint32(l0)))
if h!=64{goto d
}
x=int32(*_u8(a,uint32(l0)+16))
if x!=6{goto e
}
y= *_i32(a,uint32(l0)+8)
z=int32(*_u16(a,uint32(l0)+2))
b=Fn11865(m,y,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i= *_i32(a,uint32(b)+16)
j= *(*int32)(unsafe.Add(a,_consts[24]))
k= *_i32(a,uint32(j)+260)
f= *_i32(a,uint32(k)+16)
if i==f{goto f
}
c=i
g=j
g:n= *_i32(a,uint32(g)+264)
E= *_i32(a,uint32(n)+16)
if E==c{goto h
}
e=c
p=g
i:q= *_i32(a,uint32(p)+84)
I= *_i32(a,uint32(q)+16)
if I!=e{goto j
}
r=20
J=Fn13678(m,b+r,e,q+r,e)
a=m.M
if J!=0{goto k
}
s=3
l:d=s
b:if d==3{goto m
}
K=int32(*_u8(a,uint32(l0)+17))
if K==0{goto c
}
t= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(t))
u=L-1
*_i32(a,uint32(t))=u
if u!=0{goto c
}
N= *_i32(a,uint32(l0)+8)
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c: *_i32(a,uint32(l0)+8)=b
P= *_i32(a,uint32(b)+4)
Q=d<<2
*_u16(a,uint32(l0)+2)=uint16(Q)
if P&64!=0{goto n
}
v=262
o: *_i32(a,uint32(l0)+16)=v
return
m:Fn13872(m,64,8539177,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn13872(m,64,8937478,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:Fn13872(m,64,8737751,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if h==71{goto p
}
Fn13872(m,64,8737850,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
f:l=20
B=Fn13678(m,b+l,f,k+l,f)
a=m.M
if B!=0{C= *(*int32)(unsafe.Add(a,_consts[24]))
D= *_i32(a,uint32(b)+16)
c=D
g=C
goto g
}
d=1
goto b
h:o=20
F=Fn13678(m,b+o,c,n+o,c)
a=m.M
if F!=0{G= *(*int32)(unsafe.Add(a,_consts[24]))
H= *_i32(a,uint32(b)+16)
e=H
p=G
goto i
}
d=2
goto b
j:d=0
goto b
k:s=0
goto l
n:v=6
goto o
}
func Fn11872(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,i,j,k,f,p,l,q,r,n,o,s,t,d int32
var u,v,w,g,h int32
var x int64
b= *(*int32)(unsafe.Add(a,_consts[81]))
c= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+116)=c+1
e= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(e)<=uint32(c){goto b
}
r= *_i32(a,uint32(b)+124)
n=r
c:o= *_i32(a,uint32(l0))
s=int32(*_u8(a,uint32(l0)+8))
if s!=6{g=o
goto a
}
t= *(*int32)(unsafe.Add(a,_consts[83]))
d=m.T0[t].(func(*base.Module,int32)int32)(m,o)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
*_i32(a,uint32(l0))=d
v=int32(*_u8(a,uint32(d)+4))
if v&64==0{g=d
goto a
}
w=0
*_u8(a,uint32(l0)+9)=uint8(w)
g=d
a:x= *_i64(a,uint32(l0)+4)
h=n+c<<4
*_i32(a,uint32(h)+12)=0
*_i64(a,uint32(h)+4)=x
*_i32(a,uint32(h))=g
return c
b:i=e
j=e<<4
e:k=j+256
f=i+16
if uint32(f)<=uint32(c){i=f
j=k
goto e
}
*(*int32)(unsafe.Add(a,_consts[82]))=f
p= *_i32(a,uint32(b)+124)
l=Fn11463(m,p,k)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(b)+124)=l
n=l
goto c
}
d:return 0
}
func Fn11980(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,h,B,C,l,c,b,D,n,E,i,j,o,p,q,d int32
var r,e,s,t,F,G,u,v,H,I,f,J,w,x,y,K int32
var k,z,L,g,N int32
var O int64
A=m.G0
h=A-16
m.G0=h
B= *_i32(a,uint32(l0)+28)
if B!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[84]))
if c!=b{goto d
}
u=b
v=l
e:H= *(*int32)(unsafe.Add(a,_consts[24]))
I= *_i32(a,uint32(H)+108)
f=Fn11639(m,u,v,I,0,h)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
w= *_i32(a,uint32(f)+8)
if w&65280==0{g=f
goto b
}
if w&255==10{goto g
}
k=f
h:z= *_i32(a,uint32(k))
L= *_i32(a,uint32(z))
*_i32(a,uint32(z))=L+1
g=k
b:O= *_i64(a,uint32(g))
N= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=N
*_i64(a,uint32(l1))=O
i:m.G0=h+16
return
c:Fn11501(m)
a=m.M
C=m.ExcPending
if C==0{goto i
}
f:return
d:D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto j
}
q=c
k:d= *_i32(a,uint32(q)+8)
r=base.B2i32(d==b)
if d==b{e=r
goto a
}
if d!=0{q=d
goto k
}
e=r
a:s=e
l:if s&1!=0{goto m
}
t=28091152
n:F= *_i32(a,uint32(t))
G= *_i32(a,uint32(l0)+16)
u=F
v=G
goto e
j:n= *_i32(a,uint32(c)+312)
if n==0{goto o
}
E= *_i32(a,uint32(c)+328)
i=E
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{e=p
goto a
}
if j!=0{i=i+4
j=j-1
goto p
}
e=p
goto a
o:s=0
goto l
m:t=28091028
goto n
g:x= *_i32(a,uint32(f))
y=x+8
K=int32(*_u8(a,uint32(x)+17))
if K==0{g=y
goto b
}
k=y
goto h
}
func Fn11981(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,h,B,C,l,c,b,D,n,E,i,j,o,p,q,d int32
var r,e,s,t,F,G,u,v,H,I,f,J,w,x,y,K int32
var k,z,L,g,N int32
var O int64
A=m.G0
h=A-16
m.G0=h
B= *_i32(a,uint32(l0)+28)
if B!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[84]))
if c!=b{goto d
}
u=b
v=l
e:H= *(*int32)(unsafe.Add(a,_consts[24]))
I= *_i32(a,uint32(H)+124)
f=Fn11639(m,u,v,I,0,h)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
w= *_i32(a,uint32(f)+8)
if w&65280==0{g=f
goto b
}
if w&255==10{goto g
}
k=f
h:z= *_i32(a,uint32(k))
L= *_i32(a,uint32(z))
*_i32(a,uint32(z))=L+1
g=k
b:O= *_i64(a,uint32(g))
N= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=N
*_i64(a,uint32(l1))=O
i:m.G0=h+16
return
c:Fn11501(m)
a=m.M
C=m.ExcPending
if C==0{goto i
}
f:return
d:D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto j
}
q=c
k:d= *_i32(a,uint32(q)+8)
r=base.B2i32(d==b)
if d==b{e=r
goto a
}
if d!=0{q=d
goto k
}
e=r
a:s=e
l:if s&1!=0{goto m
}
t=28091152
n:F= *_i32(a,uint32(t))
G= *_i32(a,uint32(l0)+16)
u=F
v=G
goto e
j:n= *_i32(a,uint32(c)+312)
if n==0{goto o
}
E= *_i32(a,uint32(c)+328)
i=E
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{e=p
goto a
}
if j!=0{i=i+4
j=j-1
goto p
}
e=p
goto a
o:s=0
goto l
m:t=28091028
goto n
g:x= *_i32(a,uint32(f))
y=x+8
K=int32(*_u8(a,uint32(x)+17))
if K==0{g=y
goto b
}
k=y
goto h
}
func Fn11982(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,h,B,C,l,c,b,D,n,E,i,j,o,p,q,d int32
var r,e,s,t,F,G,u,v,H,I,f,J,w,x,y,K int32
var k,z,L,g,N int32
var O int64
A=m.G0
h=A-16
m.G0=h
B= *_i32(a,uint32(l0)+28)
if B!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[84]))
if c!=b{goto d
}
u=b
v=l
e:H= *(*int32)(unsafe.Add(a,_consts[24]))
I= *_i32(a,uint32(H)+116)
f=Fn11639(m,u,v,I,0,h)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
w= *_i32(a,uint32(f)+8)
if w&65280==0{g=f
goto b
}
if w&255==10{goto g
}
k=f
h:z= *_i32(a,uint32(k))
L= *_i32(a,uint32(z))
*_i32(a,uint32(z))=L+1
g=k
b:O= *_i64(a,uint32(g))
N= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=N
*_i64(a,uint32(l1))=O
i:m.G0=h+16
return
c:Fn11501(m)
a=m.M
C=m.ExcPending
if C==0{goto i
}
f:return
d:D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto j
}
q=c
k:d= *_i32(a,uint32(q)+8)
r=base.B2i32(d==b)
if d==b{e=r
goto a
}
if d!=0{q=d
goto k
}
e=r
a:s=e
l:if s&1!=0{goto m
}
t=28091152
n:F= *_i32(a,uint32(t))
G= *_i32(a,uint32(l0)+16)
u=F
v=G
goto e
j:n= *_i32(a,uint32(c)+312)
if n==0{goto o
}
E= *_i32(a,uint32(c)+328)
i=E
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{e=p
goto a
}
if j!=0{i=i+4
j=j-1
goto p
}
e=p
goto a
o:s=0
goto l
m:t=28091028
goto n
g:x= *_i32(a,uint32(f))
y=x+8
K=int32(*_u8(a,uint32(x)+17))
if K==0{g=y
goto b
}
k=y
goto h
}
func Fn11987(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,h,B,C,l,c,b,D,n,E,i,j,o,p,q,d int32
var r,e,s,t,F,G,u,v,H,I,f,J,w,x,y,K int32
var k,z,L,g,N int32
var O int64
A=m.G0
h=A-16
m.G0=h
B= *_i32(a,uint32(l0)+28)
if B!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[84]))
if c!=b{goto d
}
u=b
v=l
e:H= *(*int32)(unsafe.Add(a,_consts[24]))
I= *_i32(a,uint32(H)+104)
f=Fn11639(m,u,v,I,1,h)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
w= *_i32(a,uint32(f)+8)
if w&65280==0{g=f
goto b
}
if w&255==10{goto g
}
k=f
h:z= *_i32(a,uint32(k))
L= *_i32(a,uint32(z))
*_i32(a,uint32(z))=L+1
g=k
b:O= *_i64(a,uint32(g))
N= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=N
*_i64(a,uint32(l1))=O
i:m.G0=h+16
return
c:Fn11501(m)
a=m.M
C=m.ExcPending
if C==0{goto i
}
f:return
d:D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto j
}
q=c
k:d= *_i32(a,uint32(q)+8)
r=base.B2i32(d==b)
if d==b{e=r
goto a
}
if d!=0{q=d
goto k
}
e=r
a:s=e
l:if s&1!=0{goto m
}
t=28091152
n:F= *_i32(a,uint32(t))
G= *_i32(a,uint32(l0)+16)
u=F
v=G
goto e
j:n= *_i32(a,uint32(c)+312)
if n==0{goto o
}
E= *_i32(a,uint32(c)+328)
i=E
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{e=p
goto a
}
if j!=0{i=i+4
j=j-1
goto p
}
e=p
goto a
o:s=0
goto l
m:t=28091028
goto n
g:x= *_i32(a,uint32(f))
y=x+8
K=int32(*_u8(a,uint32(x)+17))
if K==0{g=y
goto b
}
k=y
goto h
}
func Fn11989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,f,g,c,j,k,l,d,e,n,o,h,p int32
var q,r int64
i=m.G0
b=i-16
m.G0=b
f=l1
d:g= *_i32(a,uint32(f)+8)
if g!=0{f=g
goto d
}
c= *_i32(a,uint32(f)+4)
j= *_i32(a,uint32(c)+16)
switch j-5{case 0:goto e
default:case 4:goto f
}
b:d= *_i32(a,uint32(l1)+16)
if d&2!=0{goto g
}
if d&1!=0{goto h
}
if d&268435456!=0{goto i
}
e=8549520
a:n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=e
if d&268435456!=0{goto j
}
h=9080329
k:Fn13872(m,1,h,b)
a=m.M
p=m.ExcPending
if p!=0{goto l
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+16
return 0
f:q= *_i64(a,uint32(c)+20)
r=int64(*_u8(a,uint32(c+28)))
if q^8028075836850796613|(r^110)==0{goto c
}
goto b
e:k= *_i32(a,uint32(c)+20)
l=int32(*_u8(a,uint32(c+24)))
if k^1869771333|(l^114)!=0{goto b
}
goto c
g:e=8502995
goto a
h:e=8996001
goto a
i:e=8771524
goto a
j:h=9204371
goto k
l:return 0
}
func Fn12244(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,c,f,g,h,j,k,l,n int32
var o,p,q,r int64
var s,t,u,v,d,e float64
i= *_i32(a,uint32(l1)+8)
b=l0+i
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
p= *_i64(a,uint32(c))
q= *_i64(a,uint32(b))
if q<=p{goto c
}
f:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=3
return l1+28
a:l=Fn12243(m,l0,l1,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return l
c:j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=2
return l1+28
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
u= *_f64(a,uint32(c))
v= *_f64(a,uint32(b))
d=u
e=v
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
o= *_i64(a,uint32(c))
s= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(o)
e=s
goto b
i:if h!=4{goto a
}
t= *_f64(a,uint32(c))
r= *_i64(a,uint32(b))
d=t
e=base.F64_convert_i64_s(r)
goto b
g:return 0
}
func Fn12247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,f,g,h,j,k,l,n int32
var o,p,q,r int64
var s,t,u,v,d,e float64
b= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+4)
c=l0+i
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
p= *_i64(a,uint32(c))
q= *_i64(a,uint32(b))
if q<=p{goto c
}
f:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=3
return l1+28
a:l=Fn12243(m,l0,l1,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return l
c:j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=2
return l1+28
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
u= *_f64(a,uint32(c))
v= *_f64(a,uint32(b))
d=u
e=v
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
o= *_i64(a,uint32(c))
s= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(o)
e=s
goto b
i:if h!=4{goto a
}
t= *_f64(a,uint32(c))
r= *_i64(a,uint32(b))
d=t
e=base.F64_convert_i64_s(r)
goto b
g:return 0
}
func Fn12250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,c,f,g,h,k,l,n,o int32
var p,q,r,s int64
var t,u,v,w,d,e float64
i= *_i32(a,uint32(l1)+8)
b=l0+i
j= *_i32(a,uint32(l1)+4)
c=l0+j
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
q= *_i64(a,uint32(c))
r= *_i64(a,uint32(b))
if r<=q{goto c
}
f:l= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+l)+8)=3
return l1+28
a:n=Fn12243(m,l0,l1,c,b)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
return n
c:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=2
return l1+28
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
v= *_f64(a,uint32(c))
w= *_f64(a,uint32(b))
d=v
e=w
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
p= *_i64(a,uint32(c))
t= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(p)
e=t
goto b
i:if h!=4{goto a
}
u= *_f64(a,uint32(c))
s= *_i64(a,uint32(b))
d=u
e=base.F64_convert_i64_s(s)
goto b
g:return 0
}
func Fn12255(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,c,f,g,h,j,k,l,n int32
var o,p,q,r int64
var s,t,u,v,d,e float64
i= *_i32(a,uint32(l1)+8)
b=l0+i
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
p= *_i64(a,uint32(c))
q= *_i64(a,uint32(b))
if q<p{goto c
}
f:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=3
return l1+28
a:l=Fn12254(m,l0,l1,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return l
c:j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=2
return l1+28
b:if base.F64_ge(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
u= *_f64(a,uint32(c))
v= *_f64(a,uint32(b))
d=u
e=v
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
o= *_i64(a,uint32(c))
s= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(o)
e=s
goto b
i:if h!=4{goto a
}
t= *_f64(a,uint32(c))
r= *_i64(a,uint32(b))
d=t
e=base.F64_convert_i64_s(r)
goto b
g:return 0
}
func Fn12258(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,f,g,h,j,k,l,n int32
var o,p,q,r int64
var s,t,u,v,d,e float64
b= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+4)
c=l0+i
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
p= *_i64(a,uint32(c))
q= *_i64(a,uint32(b))
if q<p{goto c
}
f:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=3
return l1+28
a:l=Fn12254(m,l0,l1,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
return l
c:j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=2
return l1+28
b:if base.F64_ge(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
u= *_f64(a,uint32(c))
v= *_f64(a,uint32(b))
d=u
e=v
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
o= *_i64(a,uint32(c))
s= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(o)
e=s
goto b
i:if h!=4{goto a
}
t= *_f64(a,uint32(c))
r= *_i64(a,uint32(b))
d=t
e=base.F64_convert_i64_s(r)
goto b
g:return 0
}
func Fn12261(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,c,f,g,h,k,l,n,o int32
var p,q,r,s int64
var t,u,v,w,d,e float64
i= *_i32(a,uint32(l1)+8)
b=l0+i
j= *_i32(a,uint32(l1)+4)
c=l0+j
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
q= *_i64(a,uint32(c))
r= *_i64(a,uint32(b))
if r<q{goto c
}
f:l= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+l)+8)=3
return l1+28
a:n=Fn12254(m,l0,l1,c,b)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
return n
c:k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+k)+8)=2
return l1+28
b:if base.F64_ge(e,d)!=0{goto f
}
goto c
h:h= *_i32(a,uint32(b)+8)
if h!=5{goto i
}
v= *_f64(a,uint32(c))
w= *_f64(a,uint32(b))
d=v
e=w
goto b
d:if f==5{goto h
}
goto a
e:if g!=5{goto a
}
p= *_i64(a,uint32(c))
t= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(p)
e=t
goto b
i:if h!=4{goto a
}
u= *_f64(a,uint32(c))
s= *_i64(a,uint32(b))
d=u
e=base.F64_convert_i64_s(s)
goto b
g:return 0
}
func Fn12272(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,k,b,l,n,f,o,p,q,r,h,s,e,t,d int32
var u,i,v,w,x,g,y,z int32
var A,B int64
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
c=l0+j
k= *_i32(a,uint32(l1)+4)
b=l0+k
l=int32(*_u8(a,uint32(b)+9))
if l==0{g=b
goto b
}
n=int32(*_u8(a,uint32(b)+8))
if n==10{goto d
}
e=b
e:t= *_i32(a,uint32(c))
A= *_i64(a,uint32(c)+4)
*_i64(a,uint32(e)+4)=A
d= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t
u= *_i32(a,uint32(d))
i=u-1
*_i32(a,uint32(d))=i
if i==0{goto f
}
w= *_i32(a,uint32(d)+4)
if w&-1008!=0{goto a
}
Fn13207(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
a:z= *_i32(a,uint32(l0))
return z+28
b:B= *_i64(a,uint32(c))
y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g)+8)=y
*_i64(a,uint32(g))=B
goto a
d:f= *_i32(a,uint32(b))
o= *_i32(a,uint32(f)+24)
if o!=0{goto g
}
h=f+8
s=int32(*_u8(a,uint32(f)+17))
if s==0{g=h
goto b
}
e=h
goto e
g:p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+4)
Fn12093(m,b,c,2,int32(uint32(q)>>31))
a=m.M
r=m.ExcPending
if r==0{goto a
}
c:return 0
f:Fn13802(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
goto a
goto a
}
func Fn12384(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,r,f,g,h,s,t,i,u,c,v,w,j,x int32
var y,d,z,k,A,l,B,C,D,e,E,n,F,o,G,H int32
var I int32
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+4)
b=l0+p
q=int32(*_u8(a,uint32(b)+8))
if q==12{goto d
}
f=b
e:g= *_i32(a,uint32(l1)+8)
h=l0+g
s=int32(*_u8(a,uint32(h)+8))
if s!=0{goto f
}
Fn12090(m,g,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=28089048
g:u= *_i32(a,uint32(l1)+32)
c=l0+u
v=int32(*_u8(a,uint32(c)+8))
if v==12{goto h
}
j=c
i:Fn12382(m,f,i,j,l1,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1)+4)
d=l0+y
z=int32(*_u8(a,uint32(d)+9))
if z==0{goto b
}
k= *_i32(a,uint32(d))
A= *_i32(a,uint32(k))
l=A-1
*_i32(a,uint32(k))=l
if l!=0{goto b
}
B= *_i32(a,uint32(d))
Fn13802(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:D= *_i32(a,uint32(l1)+32)
e=l0+D
E=int32(*_u8(a,uint32(e)+9))
if E==0{goto c
}
n= *_i32(a,uint32(e))
F= *_i32(a,uint32(n))
o=F-1
*_i32(a,uint32(n))=o
if o!=0{goto c
}
G= *_i32(a,uint32(e))
Fn13802(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:I= *_i32(a,uint32(l0))
return I+56
d:r= *_i32(a,uint32(b))
f=r
goto e
f:i=h
goto g
a:return 0
h:w= *_i32(a,uint32(c))
j=w
goto i
}
func Fn12875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,d,j,f,k,l,c,n,o,e,p,g int32
var q int64
h= *_i32(a,uint32(l1)+4)
b=l0+h
i=int32(*_u8(a,uint32(b)+8))
switch i{case 0:goto b
default:case 10:goto c
}
c=Fn11437(m)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
q= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=q
e=c
a:p= *_i32(a,uint32(l1)+12)
g=l0+p
*_i32(a,uint32(g)+8)=778
*_i32(a,uint32(g))=e
return l1+28
c:f= *_i32(a,uint32(b))
k= *_i32(a,uint32(f))
*_i32(a,uint32(f))=k+1
l= *_i32(a,uint32(b))
e=l
goto a
b:d=Fn11437(m)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(d)+24)=0
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=d
*_i32(a,uint32(d)+16)=1
e=d
goto a
}
d:return 0
}
func Fn12876(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,e,j,c,k,l,n,o,f,p,d,q,r int32
var s,t,u,v,w,x int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+128)
i= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(h+i<<2))
e= *_i32(a,uint32(l1)+4)
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(e))
l= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
n=Fn13284(m,l,k,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
v= *_i32(a,uint32(e))
Fn11830(m,v,b,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:x= *_i32(a,uint32(l0))
return x+28
a:return 0
d:f= *_i32(a,uint32(b)+84)
if f!=0{goto f
}
g:d= *_i32(a,uint32(b)+8)
if d==0{goto b
}
q=int32(*_u8(a,uint32(d)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(d))
*_i32(a,uint32(d))=r+1
b:s=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if s==1{goto h
}
c:m.G0=c+16
goto e
f:p= *_i32(a,uint32(f))
*_i32(a,uint32(f))=p+1
goto g
h:t= *_i32(a,uint32(e))
Fn13611(m,b,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn12997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,d,s,c,t,u,f,v,w,e,x,y,j,k,z,l int32
var n,A,B,C,o,b,D,E,g,h,F,i,G,p,H,q int32
var I,J,K int32
r=m.G0
d=r-16
m.G0=d
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+4)
c=l0+s
t=int32(*_u8(a,uint32(c)+8))
if t==8{goto e
}
j=int32(*_u8(a,uint32(c)+8))
if j==10{goto f
}
l=c
n=j
g:switch n&255-2{case 0:goto h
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
default:o=8793884
}
w:b=o
a: *_i32(a,uint32(d))=b
Fn13878(m,8753820,d)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l1)+12)
g=l0+E
h=0
c: *_i32(a,uint32(g)+8)=h
F= *_i32(a,uint32(l1)+4)
i=l0+F
G=int32(*_u8(a,uint32(i)+9))
if G==0{goto d
}
p= *_i32(a,uint32(i))
H= *_i32(a,uint32(p))
q=H-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
I= *_i32(a,uint32(i))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d:K= *_i32(a,uint32(l0))
m.G0=d+16
return K+28
e:u= *_i32(a,uint32(l1)+12)
f=l0+u
v= *_i32(a,uint32(c))
w= *_i32(a,uint32(v)+16)
e= *_i32(a,uint32(w)+4)
*_i32(a,uint32(f))=e
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{g=f
h=6
goto c
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
g=f
h=262
goto c
u:o=8787396
goto w
i:b=8879606
goto a
h:b=8905609
goto a
p:base.Wasm_trap_unreachable()
for{}
v:b=8524527
goto a
t:b=9023364
goto a
s:b=9017202
goto a
m:b=8423666
goto a
r:b=8952703
goto a
q:b=8952984
goto a
o:b=8987399
goto a
l:b=8850815
goto a
k:b=8524692
goto a
j:b=8482294
goto a
n:A= *_i32(a,uint32(l))
B= *_i32(a,uint32(A)+16)
C= *_i32(a,uint32(B)+4)
b=C+20
goto a
f:k= *_i32(a,uint32(c))
z=int32(*_u8(a,uint32(k)+16))
l=k+8
n=z
goto g
b:return 0
}
func Fn13175(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_,_,_,_,_=h,k,o,r,u
d=m.G0
b=d-112
m.G0=b
c=b+8
base.MemoryCopy(m,c,l0,int32(104))
*_i32(a,uint32(b))=1
*_i32(a,uint32(b)+104)=0
*_i32(a,uint32(b)+4)=c
Fn13524(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13516(m,28093036,b+8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+64)
if g!=0{goto b
}
c:j= *_i32(a,uint32(b)+68)
if j!=0{goto d
}
e:n= *_i32(a,uint32(b)+48)
if n!=0{goto f
}
g:q= *_i32(a,uint32(b)+80)
if q!=0{goto h
}
i:t= *_i32(a,uint32(b)+84)
if t!=0{goto j
}
k:m.G0=b+112
return
a:return
b:h=28093024
i= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=i|1
goto c
d:k=28093024
l= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=l|2
goto e
f:o=28093024
p= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=p|4
goto g
h:r=28093024
s= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=s|8
goto i
j:u=28093024
v= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=v|16
goto k
}
func Fn13423(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,d,e,c,l,n,o,p,q,r,s int32
var t,f,u,v,w,x,y int32
_,_,_,_=o,s,v,x
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i-16
m.G0=b
if l1!=1{goto c
}
j=int32(*_u8(a,uint32(l0)+38))
if j!=1{goto c
}
k= *_i32(a,uint32(l0)+24)
e=k
e:c=e+20
l=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if l==1{goto f
}
q=Fn37997(m,c)
a=m.M
r= *(*int32)(unsafe.Add(a,_consts[80]))
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,c,q)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
g:f= *(*int32)(unsafe.Add(a,_consts[80]))
u=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if u==1{goto h
}
x=m.T0[f].(func(*base.Module,int32,int32)int32)(m,8882296,8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
c:d= *_i32(a,uint32(l0)+20)
if d==0{goto g
}
e=d
goto e
f: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=c
n= *(*int32)(unsafe.Add(a,_consts[89]))
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,9338493,b)
a=m.M
p=m.ExcPending
if p==0{goto a
}
b:return
h:v=m.T0[f].(func(*base.Module,int32,int32)int32)(m,9339023,15)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn13440(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,d,j,k,e,l,n,o,b,p,q,r,f,s,t,u int32
var c,v,w,g,x,h int32
var y,z int64
i=int32(*_u8(a,uint32(l0)+96))
if i==0{goto a
}
d=28090392
j= *(*int32)(unsafe.Add(a,_consts[90]))
*(*int32)(unsafe.Add(a,_consts[91]))=j
k=int32(*_u8(a,uint32(l0)+57))
if k!=0{goto b
}
c:r=int32(*_u8(a,uint32(l0)+97))
if r!=0{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(l1))=g
x= *(*int32)(unsafe.Add(a,_consts[91]))
h=(x-g)>>4
f: *_i32(a,uint32(l2))=h
return 0
a: *_i32(a,uint32(l1))=l0+48
h=1
goto f
b:e= *(*int32)(unsafe.Add(a,_consts[91]))
l= *(*int32)(unsafe.Add(a,_consts[92]))
if e==l{goto g
}
b=e
h:y= *_i64(a,uint32(l0)+48)
p= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+8)=p
*_i64(a,uint32(b))=y
q= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=q+16
goto c
g:Fn13218(m,d)
a=m.M
n=m.ExcPending
if n==0{o= *(*int32)(unsafe.Add(a,_consts[91]))
b=o
goto h
}
i:return 0
d:f= *(*int32)(unsafe.Add(a,_consts[91]))
s= *(*int32)(unsafe.Add(a,_consts[92]))
if f==s{goto j
}
c=f
k:z= *_i64(a,uint32(l0)+88)
v= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(c)+8)=v
*_i64(a,uint32(c))=z
w= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=w+16
goto e
j:Fn13218(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto i
}
u= *(*int32)(unsafe.Add(a,_consts[91]))
c=u
goto k
}
func Fn13520(m*base.Module,l0 int32){a:=m.M
var f,g,q,h,i,j,k,c,l,r,s,t,u,b,d,n int32
var e,o,v,p,w int32
f=0
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=f
g=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
*_u8(a,uint32(l0)+20)=uint8(g)
q= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(l0)+16)=q
h= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(l0)+12)=h
i= *(*int32)(unsafe.Add(a,_consts[96]))
if i==f{goto a
}
j=h
k=g
c=i
b:l=j+11
if k&255!=0{goto c
}
t=Fn11462(m,l)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
b=t
e: *_i32(a,uint32(b))=0
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=d
if d!=0{goto f
}
n=l0
g: *_i32(a,uint32(n))=b
*_i32(a,uint32(l0)+4)=b
e= *_i32(a,uint32(l0)+12)
if e!=0{goto h
}
i:v= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=v+1
p= *_i32(a,uint32(c))
if p!=0{w=int32(*_u8(a,uint32(l0)+20))
j=e
k=w
c=p
goto b
}
a:return
c:r=Fn11413(m,l)
a=m.M
s=m.ExcPending
if s==0{b=r
goto e
}
d:return
f:n=d
goto g
h:o=8
base.MemoryCopy(m,b+o,c+o,e)
goto i
}
func Fn13842(m*base.Module,l0 int32)int32{a:=m.M
var f,s,t,b,u,k,v,l,w,x,n,y,o,c,z,A int32
var B,C,e,g,D,h,E,p,F,i,j,q,r int32
var d int64
f= *(*int32)(unsafe.Add(a,_consts[97]))
s= *_i32(a,uint32(f)+24)
t= *_i32(a,uint32(f)+16)
b=Fn11462(m,(s-int32(uint32(t^-1)>>30)&1)<<4+104)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
k=b+56
Fn13598(m,k,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
Fn13253(m,b,l,501,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13322(m,b,l0-56,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n= *_i32(a,uint32(b)+20)
if n!=0{goto d
}
e:return k
a:return 0
d:y= *_i32(a,uint32(b)+16)
o=n<<5
c=y
f:z=int32(*_u8(a,uint32(c+8)))
if z!=0{goto g
}
h:q=32
r=o-q
if r!=0{o=r
c=c+q
goto f
}
goto e
g:A= *_i32(a,uint32(c+16))
Fn13816(m,A<<3,b|1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto b
}
e= *_i32(a,uint32(c))
g= *_i32(a,uint32(e))
D=int32(*_u8(a,uint32(c)+8))
if D!=10{goto i
}
if g!=1{goto j
}
h= *_i32(a,uint32(e)+8)
E= *_i32(a,uint32(e)+12)
p= *_i32(a,uint32(e)+16)
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+4)=E
*_i32(a,uint32(c))=h
if p&65280==0{goto b
}
F= *_i32(a,uint32(h))
i=F
j=h
c: *_i32(a,uint32(j))=i+1
b:goto h
i:i=g
j=e
goto c
j:i=g
j=e
goto c
}
func Fn14025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,g,h,i,o,d,b,p,q,r,s,c,e,j,k,l int32
var t,u,f,v,w int32
if l0<0{goto e
}
n= *(*int32)(unsafe.Add(a,_consts[98]))
if n<=l0{goto f
}
g= *(*int32)(unsafe.Add(a,_consts[99]))
if g==0{goto g
}
h=g+l0*20
i= *_i32(a,uint32(h))
if 0<=i{d=i
goto b
}
o=int32(*_u8(a,uint32(h)+8))
if o!=1{d=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[2]))=8
d= -1
b:b=d
a:if b<0{goto h
}
p= *(*int32)(unsafe.Add(a,_consts[100]))
if b<p{goto i
}
j:s=m.G0
c=s-16
m.G0=c
e= -1
*_i32(a,uint32(c)+12)=e
if l3&-24577!=0{goto k
}
j=12
k=Fn37755(m,b,int32(uint32(l3)>>(uint(j)%32))&4,c+j)
a=m.M
if k!=0{goto l
}
if l1==0{goto c
}
if l2==0{goto c
}
l= *_i32(a,uint32(l2))
if l!=0{goto m
}
n: *_i32(a,uint32(l2))=16
t=0
*_u16(a,uint32(l1))=uint16(t)
c:u= *_i32(a,uint32(c)+12)
f=u
d:m.G0=c+16
return f
e:b=l0
goto a
f:b=l0
goto a
g:b=l0
goto a
h:return-1
o:v=Fn14023(m,b,l1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto p
}
return v
i:q= *(*int32)(unsafe.Add(a,_consts[101]))
r=int32(*_u8(a,uint32(q+b*12)))
if r!=0{goto o
}
goto j
k: *(*int32)(unsafe.Add(a,_consts[2]))=28
f=e
goto d
l: *(*int32)(unsafe.Add(a,_consts[2]))=k
f=e
goto d
m:base.MemoryFill(m,l1,int32(0),l)
goto n
p:return 0
}
func Fn14165(m*base.Module,l0 int32)float64{b:=m.M
var l,n,o,H,p,q,h,r,a,f,s,I,t,c,i,j int32
var k,u,J,v,w,x,y,d int32
var z,A,B,C int64
var g,D,E,e,F,G float64
l= *(*int32)(unsafe.Add(b,uint32(l0)))
if l==0{goto b
}
n=l-1
o=n*28
H= *(*int32)(unsafe.Add(b,uint32(l0)+12))
p= *(*int32)(unsafe.Add(b,uint32(H+n<<2)))
if p!=0{goto c
}
q=o
d:h=q
e:if h<=53{goto f
}
r=h
g:a=r-53
f=base.I32_div_u_s(a,int32(28))
s= *(*int32)(unsafe.Add(b,uint32(l0)))
if f<s{goto h
}
g=float64(0)
i:J= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if 1024<=a{goto j
}
if-1023<a{e=g
d=a
goto a
}
E=base.F64_mul(g,float64(2.004168360008973e-292))
if 4294965304<uint32(a){goto k
}
x= -2960
if uint32(a)<=uint32(x){goto l
}
y=a
m:e=base.F64_mul(E,float64(2.004168360008973e-292))
d=y+1938
a:F=base.F64_mul(e,base.F64_reinterpret_i64(base.I64_extend_i32_u(d+1023)<<52))
if J==1{goto n
}
G=F
o:return G
b:h=0
goto e
c:q=o-base.I32_clz(p)+32
goto d
f:r=53
goto g
h:I= *(*int32)(unsafe.Add(b,uint32(l0)+12))
t=a-f*28
c=0-t
z=0
i=f+1
j=I+f<<2
k=t
p:A=int64(*(*uint32)(unsafe.Add(b,uint32(j))))
if c<0{goto q
}
B=A<<(uint(base.I64_extend_i32_u(c))%64)
r:C=z|B
if c<=35{goto s
}
t:g=base.F64_convert_i64_u(C&9007199254740991)
goto i
q:B=int64(uint64(A)>>(uint(base.I64_extend_i32_u(k))%64))
goto r
s:u=28
if i<s{c=c+u
z=C
i=i+1
j=j+4
k=k-u
goto p
}
goto t
j:D=base.F64_mul(g,float64(8.98846567431158e+307))
if uint32(a)<2047{goto u
}
v=3069
if uint32(v)<=uint32(a){goto v
}
w=a
w:e=base.F64_mul(D,float64(8.98846567431158e+307))
d=w-2046
goto a
u:e=D
d=a-1023
goto a
v:w=v
goto w
k:e=E
d=a+969
goto a
l:y=x
goto m
n:G=base.F64_neg(F)
goto o
}
func Fn14436(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,f,g,c,h,d,i,b,n,o,p,e,q,j,k,r int32
var s,t int32
if l1==0{goto a
}
if l2==0{goto a
}
l= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0))
if f==0{goto c
}
c=f
d:h=l2+l+1
d= *_i32(a,uint32(l0)+12)
if uint32(h)<=uint32(d){goto b
}
if d!=0{goto e
}
i=256
f:b=i
g:if uint32(b)<uint32(h){b=b<<1
goto g
}
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
e=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,c,n,b)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
if e==0{goto b
}
j= *_i32(a,uint32(l0)+12)
k=b-j
if k!=0{goto i
}
j: *_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+4)=e
b:if l2!=0{goto k
}
l:t= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=t+l2
a:return
c:g=27832196
*_i32(a,uint32(l0))=g
c=g
goto d
e:i=d
goto f
h:return
i:base.MemoryFill(m,e+j,int32(0),k)
goto j
k:r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,r+s,l1,l2)
goto l
}
func Fn14730(m*base.Module,l0 int32)int32{a:=m.M
var f,c,g,t,h,i,b,j,k,l,n,d,o,u,p,q int32
var e,r,v,s int32
if l0==0{goto a
}
f= *_i32(a,uint32(l0)+12)
if f==0{goto a
}
c=f
c:g= *_i32(a,uint32(c)+28)
if g!=0{goto d
}
e:h= *_i32(a,uint32(c)+8)
if h!=0{c=h
goto c
}
a:return 0
f:i= *_i32(a,uint32(c)+12)
if i==0{goto a
}
b=i
g:j= *_i32(a,uint32(b)+28)
if j!=0{goto h
}
i:l= *_i32(a,uint32(b)+8)
if l!=0{b=l
goto g
}
goto a
d:t= *_i32(a,uint32(g))
if t==48{goto f
}
goto e
j:n= *_i32(a,uint32(b)+12)
if n==0{goto a
}
d=n
k:o= *_i32(a,uint32(d)+28)
if o!=0{goto l
}
m:p= *_i32(a,uint32(d)+8)
if p!=0{d=p
goto k
}
goto a
h:k= *_i32(a,uint32(j))
if k==16{goto n
}
if k==39{goto j
}
goto i
n:return b
o:q= *_i32(a,uint32(d)+12)
if q==0{goto a
}
e=q
p:r= *_i32(a,uint32(e)+28)
if r==0{goto b
}
v= *_i32(a,uint32(r))
if v!=16{goto b
}
return e
l:u= *_i32(a,uint32(o))
if u==72{goto o
}
goto m
b:s= *_i32(a,uint32(e)+8)
if s!=0{e=s
goto p
}
goto a
goto a
}
func Fn14792(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,k,b,l,n,c,o,f,p,g,h,i,d,j,q int32
e=int32(*_u16(a,uint32(l2)))
k= *_i32(a,uint32(l1)+4)
b=e+k
*_i32(a,uint32(l1)+4)=b
l= *_i32(a,uint32(e<<2)+uint32(_consts[102]))
n= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=l&int32(uint32(n)>>(uint(0-b)%32))
if 33<=uint32(b){*_i32(a,uint32(l1)+8)=24029360
}else{c= *_i32(a,uint32(l1)+8)
o= *_i32(a,uint32(l1)+16)
if uint32(o)<=uint32(c){*_i32(a,uint32(l1)+4)=b&7
f=c-int32(uint32(b)>>3)
*_i32(a,uint32(l1)+8)=f
p= *_i32(a,uint32(f))
*_i32(a,uint32(l1))=p
}else{g= *_i32(a,uint32(l1)+12)
if c==g{}else{h=int32(uint32(b)>>3)
i=c-g
if uint32(h)<uint32(i){d=h
}else{d=i
}
*_i32(a,uint32(l1)+4)=b-d<<3
j=c-d
*_i32(a,uint32(l1)+8)=j
q= *_i32(a,uint32(j))
*_i32(a,uint32(l1))=q
}
}
}
*_i32(a,uint32(l0)+4)=l2+4
return
}
func Fn15071(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,b,h,i,j,k,l,e,n,o,p,q,r,s,f int32
var d int32
c=0
if l0==c{d=c
goto b
}
if l1== -1{d=c
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,24)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{d=c
goto b
}
if l2!=0{goto c
}
*_i32(a,uint32(b)+20)=0
l= *(*int32)(unsafe.Add(a,_consts[103]))
e=m.T0[l].(func(*base.Module,int32)int32)(m,l1+1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto d
}
if l1!=0{goto e
}
f:q= *_i32(a,uint32(b)+4)
r=0
*_u8(a,uint32(q+l1))=uint8(r)
s= *_i32(a,uint32(b)+4)
f=s
g: *_i32(a,uint32(b)+16)= -2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=f
d=b
b:return d
a:return 0
c:i=int32(*_u8(a,uint32(l0+l1)))
if i==0{*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+20)=4
f=l0
goto g
}
j= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
d:o= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:base.MemoryCopy(m,e,l0,l1)
goto f
}
func Fn15130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,i,s,j,e,a,f,t,k,u,g,h,l,n,o,p int32
var q,r,c int32
d= -1
if l4==0{c=d
goto a
}
if l2==0{c=d
goto a
}
if l1==0{c=d
goto a
}
if l3==0{c=d
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l4)))
if 0<i{goto c
}
l=l3
n=l1
d:o=n-l1
p=l
q=o
r=o
e: *(*int32)(unsafe.Add(b,uint32(l2)))=q
*(*int32)(unsafe.Add(b,uint32(l4)))=p-l3
c=r
a:return c
b:p=e
q=a-l1
r= -3
goto e
c:s= *(*int32)(unsafe.Add(b,uint32(l2)))
j=l1+s
e=l3
a=l1
f:f=int32(*(*int8)(unsafe.Add(b,uint32(e))))
if 0<=f{goto g
}
if j-a<2{goto b
}
t=f&191
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(t)
k=192
u=int32(uint32(f&k)>>6)|k
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(u)
g=a+2
h:h=e+1
if uint32(h)<uint32(l3+i){e=h
a=g
goto f
}
l=h
n=g
goto d
g:if uint32(j)<=uint32(a){goto b
}
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
g=a+1
goto h
}
func Fn15148(m*base.Module){a:=m.M
var h,c,i,j,d,k,l,e,n,o,f,p,q,g,r,s int32
var b int64
h= *(*int32)(unsafe.Add(a,_consts[104]))
if h!=0{goto c
}
d:return
c:c= *(*int32)(unsafe.Add(a,_consts[105]))
if c!=0{goto e
}
f:d= *(*int32)(unsafe.Add(a,_consts[106]))
if d!=0{goto g
}
h:e= *(*int32)(unsafe.Add(a,_consts[107]))
if e!=0{goto i
}
j:f= *(*int32)(unsafe.Add(a,_consts[108]))
if f!=0{goto k
}
l:g= *(*int32)(unsafe.Add(a,_consts[109]))
if g!=0{goto m
}
b: *(*int32)(unsafe.Add(a,_consts[110]))=0
b=0
*(*int64)(unsafe.Add(a,_consts[111]))=b
*(*int64)(unsafe.Add(a,_consts[109]))=b
*(*int64)(unsafe.Add(a,_consts[107]))=b
*(*int64)(unsafe.Add(a,_consts[106]))=b
*(*int64)(unsafe.Add(a,_consts[105]))=b
*(*int64)(unsafe.Add(a,_consts[112]))=b
goto d
e:i= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j==0{goto f
}
a:return
g:k= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto h
i:n= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[n].(func(*base.Module,int32))(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto j
k:p= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto l
m:r= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[r].(func(*base.Module,int32))(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn15149(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,c,l,n,d,o,p,e,q,r,f,s,t int32
var g,u,v,w int32
var b int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
k= *_i32(a,uint32(l0)+4)
if k==0{goto b
}
c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+16)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+24)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+28)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+32)
if g!=0{goto m
}
c: *_i32(a,uint32(l0)+48)=0
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
b:w=m.G0
m.G0=w+32
return
d:base.Wasm_trap_unreachable()
for{}
e:l= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n==0{goto f
}
a:return
g:o= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto h
i:q= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[q].(func(*base.Module,int32))(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto j
k:s= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[s].(func(*base.Module,int32))(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto l
m:u= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[u].(func(*base.Module,int32))(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn15267(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,n,o,f,p,q,g,c,h,r,i,j,k,s,t int32
var u,l,v,e int32
d=0
if l1<d{e=d
goto b
}
b=Fn15305(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{e=d
goto b
}
o= *_i32(a,uint32(b)+32)
if o!=0{goto d
}
c=1
*_i32(a,uint32(b)+288)=l2&c
h=int32(uint32(l2)>>(uint(c)%32))
*_i32(a,uint32(b)+16)=h&c
*_i32(a,uint32(b)+268)=int32(uint32(l2)>>7)&c
*_i32(a,uint32(b)+104)=int32(uint32(l2)>>4)&c
r= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+360)=r&8087648|l2&133921791
i=8
*_i32(a,uint32(b)+276)=h&6|int32(uint32(l2)>>24)&i
j=l2^ -1
*_i32(a,uint32(b)+364)=int32(uint32(j)>>12)&c
*_i32(a,uint32(b)+208)=int32(uint32(j)>>(uint(i)%32))&c
e:k=Fn15297(m,b,l0,l1,2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k!=0{goto f
}
l=0
g:Fn15304(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=l
b:return e
a:return 0
d:if b==0{goto h
}
*_i32(a,uint32(b)+288)=1
f=l2&256
*_i32(a,uint32(b)+208)=base.B2i32(int32(uint32(f)>>8)==0)
p= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+360)=p&6889572|l2&74000869
if f!=0{goto i
}
j:if l2&524288==0{goto c
}
g= *_i32(a,uint32(b)+296)
if g==0{goto c
}
Fn15099(m,g,0)
a=m.M
c: *_i32(a,uint32(b)+364)=0
h:goto e
i:q= *_i32(a,uint32(b))
*_i32(a,uint32(q)+72)=10349
goto j
f:t=Fn15264(m,b,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=t
goto g
}
func Fn15321(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,Q,g,R,c,S,T,U,V,W,X,d,e,b,Y,Z int32
var p,q,r,s,aa,t,u,v,ab,l,ac,w,x,y,ad,z int32
var A,B,ae,i,h,C,D,E,F,af,G,H,I,ag,j,k int32
var ah,ai,J,K,L,aj,N,O,P,ak,n,f int32
o=0
Q=m.G0
g=Q-16
m.G0=g
if l0==o{goto q
}
R= *_i32(a,uint32(l0)+216)
if R==0{goto r
}
s:b= *_i32(a,uint32(l0)+8)
if b==0{goto h
}
Y= *_i32(a,uint32(b)+40)
if Y!=1{goto h
}
Z= *_i32(a,uint32(l0)+216)
if Z==2{goto t
}
if b==0{goto c
}
w= *_i32(a,uint32(b)+44)
if w==0{goto i
}
x= *_i32(a,uint32(w)+48)
if x==0{goto i
}
y=Fn15177(m,x,l1)
a=m.M
if y!=0{i=y
goto j
}
i:ad= *_i32(a,uint32(b)+40)
if ad==1{goto c
}
z= *_i32(a,uint32(b)+48)
if z==0{goto c
}
A= *_i32(a,uint32(z)+48)
if A==0{goto c
}
B=Fn15177(m,A,l1)
a=m.M
if B!=0{i=B
goto j
}
c:ae=Fn15111(m,l1)
a=m.M
i=ae
j:if i!=0{f=i
goto b
}
h= *_i32(a,uint32(l0)+8)
C=0
*_i32(a,uint32(h)+40)=C
if h==C{goto d
}
D= *_i32(a,uint32(h)+44)
if D==0{goto k
}
E= *_i32(a,uint32(D)+48)
if E==0{goto k
}
F=Fn15177(m,E,l1)
a=m.M
if F!=0{j=F
goto l
}
k:af= *_i32(a,uint32(h)+40)
if af==1{goto d
}
G= *_i32(a,uint32(h)+48)
if G==0{goto d
}
H= *_i32(a,uint32(G)+48)
if H==0{goto d
}
I=Fn15177(m,H,l1)
a=m.M
if I!=0{j=I
goto l
}
d:ag=Fn15111(m,l1)
a=m.M
j=ag
l:if j!=0{goto u
}
v:ai= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ai)+40)=1
f=j
b:m.G0=g+16
return f
q:f=o
goto b
r:c=0
if l1==c{d=c
goto a
}
S=int32(*_u8(a,uint32(l1)))
switch S-97{case 0:goto w
default:d=c
case 6:goto x
case 11:goto y
case 16:goto z
}
a:e=d
e:if e!=0{f=e
goto b
}
goto s
z:X=Fn15581(m,l1,8475647)
a=m.M
if X==0{d=c
goto a
}
d=27898944
goto a
w:V=Fn15581(m,l1,8691746)
a=m.M
if V!=0{goto A
}
W=Fn15581(m,l1,8560205)
a=m.M
if W==0{d=c
goto a
}
e=27898864
goto e
x:U=Fn15581(m,l1,8504964)
a=m.M
if U==0{d=c
goto a
}
e=27898704
goto e
y:T=Fn15581(m,l1,8498095)
a=m.M
if T==0{d=c
goto a
}
e=27898624
goto e
A:e=27898784
goto e
h:if b==0{goto f
}
J= *_i32(a,uint32(b)+44)
if J==0{goto m
}
K= *_i32(a,uint32(J)+48)
if K==0{goto m
}
L=Fn15177(m,K,l1)
a=m.M
if L!=0{n=L
goto n
}
m:aj= *_i32(a,uint32(b)+40)
if aj==1{goto f
}
N= *_i32(a,uint32(b)+48)
if N==0{goto f
}
O= *_i32(a,uint32(N)+48)
if O==0{goto f
}
P=Fn15177(m,O,l1)
a=m.M
if P!=0{n=P
goto n
}
f:ak=Fn15111(m,l1)
a=m.M
n=ak
n:f=n
goto b
t:p=0
*_i32(a,uint32(b)+40)=p
if b==p{goto g
}
q= *_i32(a,uint32(b)+44)
if q==0{goto o
}
r= *_i32(a,uint32(q)+48)
if r==0{goto o
}
s=Fn15177(m,r,l1)
a=m.M
if s!=0{l=s
goto p
}
o:aa= *_i32(a,uint32(b)+40)
if aa==1{goto g
}
t= *_i32(a,uint32(b)+48)
if t==0{goto g
}
u= *_i32(a,uint32(t)+48)
if u==0{goto g
}
v=Fn15177(m,u,l1)
a=m.M
if v!=0{l=v
goto p
}
g:ab=Fn15111(m,l1)
a=m.M
l=ab
p:ac= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ac)+40)=1
f=l
goto b
u:k=0
*_i32(a,uint32(g)+4)=k
*_i32(a,uint32(g))=l1
Fn15275(m,l0,1,103,3,l1,k,k,k,9727845,g)
a=m.M
ah=m.ExcPending
if ah==0{goto v
}
return 0
}
func Fn15386(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,b,l,d,e,n,o,p,q,r,s,f,g int32
var t int32
var c int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,60)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto e
}
f=0
f:g=f
g:t=m.G0
m.G0=t+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
d=0
*_i32(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
if l1==d{goto b
}
e=Fn15577(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+40)=e
if e!=0{goto b
}
Fn15359(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
goto g
b:p= *(*int32)(unsafe.Add(a,_consts[113]))
if p==0{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[114]))
if q==0{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c: *_i32(a,uint32(b)+32)=l0
f=b
goto f
}
func Fn15388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,k,l,n,o,b,p,f,g,q,r,s,h,i,t,u int32
var j,d,v int32
var c int64
e=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[o].(func(*base.Module,int32)int32)(m,60)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto e
}
j=e
f:d=j
b:v=m.G0
m.G0=v+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
f=0
*_i32(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=4
if l1==f{goto c
}
g=Fn15577(m,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+40)=g
if g!=0{goto c
}
h=e
i=27899024
g:t= *_i32(a,uint32(i))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=h
goto f
c:r= *(*int32)(unsafe.Add(a,_consts[113]))
if r==0{goto h
}
s= *(*int32)(unsafe.Add(a,_consts[114]))
if s==0{goto i
}
h=b
i=28160044
goto g
h:d=b
goto b
i:d=b
goto b
}
func Fn15441(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,j,b,p,e,f,g,k,q,l,d,n,c,r,s,t int32
var u,v,w,x,h,i,y int32
if l0==0{goto a
}
if l1==0{goto a
}
o= *_i32(a,uint32(l0)+4)
if o!=1{goto a
}
j= *_i32(a,uint32(l0)+44)
if j==0{goto a
}
b=j
d:p= *_i32(a,uint32(b)+36)
if p==0{goto e
}
f:n= *_i32(a,uint32(b)+24)
if n!=0{b=n
goto d
}
a:return
g:c= *_i32(a,uint32(b)+20)
if c!=0{goto h
}
i:h= *_i32(a,uint32(b)+28)
i= *_i32(a,uint32(b)+24)
if i!=0{goto j
}
k:if h!=0{goto l
}
m: *_i64(a,uint32(b)+24)=0
Fn15363(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto n
}
goto a
e:e= *_i32(a,uint32(b)+8)
if e==l1{goto o
}
if e==0{goto p
}
if l1==0{goto q
}
f=e
g=l1
r:k=int32(*_u8(a,uint32(f)))
q=int32(*_u8(a,uint32(g)))
if k!=q{goto s
}
l=1
if k!=0{f=f+l
g=g+l
goto r
}
d=1
b:if d!=0{goto g
}
goto f
o:d=1
goto b
p:d=0
goto b
q:d=0
goto b
s:d=0
goto b
h:r= *_i32(a,uint32(b)+4)
if r==2{goto t
}
u= *_i32(a,uint32(c)+12)
if b==u{goto u
}
v:w= *_i32(a,uint32(c)+16)
if w!=b{goto c
}
x= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+16)=x
c: *_i32(a,uint32(b)+20)=0
goto i
t:s= *_i32(a,uint32(c)+44)
if s!=b{goto c
}
t= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+44)=t
goto c
u:v= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+12)=v
goto v
j: *_i32(a,uint32(i)+28)=h
goto k
l: *_i32(a,uint32(h)+24)=i
goto m
n:return
}
func Fn15454(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,n,d,C,o,p,e,g,D,h,q,r,s,t,u int32
var v,c,i,E,j,w,x,y,z,F,G,H,f,A,I,J int32
var K,L,N,k,l int32
B=m.G0
b=B-16
m.G0=b
n= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=n
j:d= *_i32(a,uint32(b)+12)
C=int32(*_u8(a,uint32(d)))
if C==47{goto k
}
if l0==0{goto e
}
z= *_i32(a,uint32(l0)+24)
if z!=0{goto l
}
f=n
m:if f!=d{goto n
}
*_i32(a,uint32(l0)+24)=0
e: *_i32(a,uint32(l1))=d
l=0
f:m.G0=b+16
return l
k:o=1
*_i32(a,uint32(b)+12)=d+o
p=b+12
e= *_i32(a,uint32(p))
g=int32(*_u8(a,uint32(e)))
D=Fn15456(m,l0,e)
a=m.M
if D!=0{goto a
}
h=g-33
if 31<uint32(h){goto b
}
if int32(1)<<(uint(h)%32)&-1778380823!=0{goto a
}
if h!=4{goto b
}
q=int32(*_u8(a,uint32(e)+1))
if uint32((q-48)&255)<10{goto g
}
switch q&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto g
default:}
b:y=0
o:if y==0{goto j
}
l=o
goto f
a:s=0
if g==s{goto b
}
t=e
u=g
p:if u==37{goto q
}
v=1
r:c=t+v
i=int32(*_u8(a,uint32(c)))
E=Fn15456(m,l0,c)
a=m.M
if E!=0{goto c
}
j=i-33
if 31<uint32(j){goto d
}
if int32(1)<<(uint(j)%32)&-1778380823!=0{goto c
}
if j!=4{goto d
}
w=int32(*_u8(a,uint32(c)+1))
if uint32((w-48)&255)<10{goto h
}
switch w&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto h
default:}
d: *_i32(a,uint32(p))=c
y=0
goto o
g:r=int32(*_u8(a,uint32(e)+2))
if uint32((r-48)&255)<10{goto a
}
switch r&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto a
default:goto b
}
q:v=3
goto r
c:if s!=i{t=c
u=i
goto p
}
goto d
h:x=int32(*_u8(a,uint32(c)+2))
if uint32((x-48)&255)<10{goto c
}
switch x&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto c
default:goto d
}
l:F= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[F].(func(*base.Module,int32))(m,z)
a=m.M
G=m.ExcPending
if G==0{H= *_i32(a,uint32(l1))
f=H
goto m
}
i:return 0
n:A=d-f
I=int32(*_u8(a,uint32(l0)+36))
if I&2!=0{goto s
}
L=Fn15458(m,f,A)
a=m.M
N=m.ExcPending
if N!=0{goto i
}
k=L
t: *_i32(a,uint32(l0)+24)=k
if k!=0{goto e
}
l= -1
goto f
s:J=Fn15577(m,f,A)
a=m.M
K=m.ExcPending
if K!=0{goto i
}
k=J
goto t
}
func Fn15727(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,f,p,q,i,r,j,s,d,t,k,l,u,n int32
var v,o,w,e,x,b int32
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
f=g
e:p= *_i32(a,uint32(f)+4)
switch p-1{case 0,1:goto f
default:b=c
case 17:goto g
}
a:return b
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
b=0
goto a
f:k= *_i32(a,uint32(f)+36)
if k==0{b=c
goto a
}
l= *_i32(a,uint32(k)+8)
if l==0{b=c
goto a
}
u= *_i32(a,uint32(l0)+88)
n=Fn15102(m,u,l,-1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if n!=0{b=n
goto a
}
o= *_i32(a,uint32(l0)+20)
if o!=0{goto h
}
e=0
Fn15147(m,e,e,e,1,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
g:q= *_i32(a,uint32(l0)+88)
i=Fn15102(m,q,9437078,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if i!=0{b=i
goto a
}
j= *_i32(a,uint32(l0)+20)
if j!=0{goto i
}
d=0
Fn15147(m,d,d,d,1,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto c
d:f=h
goto e
b:return 0
i:Fn15273(m,j)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto c
h:Fn15273(m,o)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
goto c
}
func Fn15728(m*base.Module,l0 int32)int32{a:=m.M
var f,l,n,o,b,g,p,q,h,r,c,s,i,t,j,u int32
var k,v,d,w,x,y,z,e int32
f=0
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-16
m.G0=b
if l0==0{e=f
goto b
}
g= *_i32(a,uint32(l0)+64)
if g==0{e=f
goto b
}
p=Fn15425(m,0,g,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<0{goto e
}
f:i= *_i32(a,uint32(b)+12)
if i==0{e=f
goto b
}
t= *_i32(a,uint32(l0)+88)
j=Fn15102(m,t,i,-1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j==0{goto g
}
h:x= *_i32(a,uint32(b)+12)
y= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=j
b:m.G0=b+16
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:h= *_i32(a,uint32(l0)+20)
if h!=0{goto i
}
c=0
Fn15147(m,c,c,c,1,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto f
i:Fn15273(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto j
g:k= *_i32(a,uint32(l0)+20)
if k!=0{goto k
}
d=0
Fn15147(m,d,d,d,1,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto h
k:Fn15273(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn16014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,b,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w int32
var c int64
d=0
if l0==d{goto b
}
if l1==0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[e].(func(*base.Module,int32)int32)(m,44)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto c
}
c=0
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+12)=l3
l= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(l)+16)
o=Fn15932(m,n+48,10,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto d
}
*_i32(a,uint32(l0)+16)=2
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=q+1
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+4)
Fn15147(m,r,s,t,16,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:return d
a:return 0
c: *_i32(a,uint32(l0)+16)=2
g= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=g+1
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
Fn15147(m,h,i,j,16,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
d:return b
}
func Fn16031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var c,k,b,l,n,o,d,p,q,r,e,s,f,t,u,v int32
var g,h,w,i,x,j,y,z,A,B,C int32
_=l
c=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
l=Fn15902(m,b+8,l3,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
d=Fn15592(m,o,9716809)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=d
q=Fn15902(m,b+12,l4,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=Fn15592(m,d,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+8)=e
f= *_i32(a,uint32(b)+12)
if f!=0{goto b
}
g=e
c:h=Fn15592(m,g,9614983)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+8)=h
i=Fn15592(m,h,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+8)=i
j=Fn15592(m,i,9822789)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=j
Fn15894(m,l0,2,l1,l2,0,j,l6,l7,l8,l9)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+8)
B= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[B].(func(*base.Module,int32))(m,A)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+16
return
}
a:return
b:t= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+12)=0
v= *_i32(a,uint32(b)+8)
g=v
goto c
}
func Fn16122(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,d,b,e,j,k,l,f,n,o,p,q,g,r int32
var s,t,u,v,w int32
_,_,_,_,_=k,n,p,s,v
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+124)
if i!=0{goto b
}
if l1!=0{goto e
}
u= *_i32(a,uint32(l0))
v=Fn37951(m,9542285,6,1,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=c+16
return
e:d=0
f:b=int32(*_u8(a,uint32(l1+d)))
if b==32{goto d
}
if b==0{goto b
}
e=base.I32_extend8_s(b)
if uint32((e-9)&255)<2{goto d
}
if e!=13{goto g
}
d:j= *_i32(a,uint32(l0))
k=Fn37942(m,32,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:g=d+1
if g!=40{d=g
goto f
}
r= *_i32(a,uint32(l0))
s=Fn37951(m,9490605,3,1,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:f= *_i32(a,uint32(l0))
if e<0{goto h
}
p=Fn37942(m,b,f)
a=m.M
q=m.ExcPending
if q==0{goto c
}
a:return
h: *_i32(a,uint32(c))=b
n=Fn37939(m,f,9176603,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn16157(m*base.Module,l0 int32){a:=m.M
var f,g,d,e,h,o,b,p,i,q,j,r,s,k,t,u int32
var v,w,x,c,l,y,n,z,A,B,C int32
if l0!=0{goto d
}
e:return
d:f= *_i32(a,uint32(l0)+8)
if f!=0{goto f
}
g:B= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
f:g= *_i32(a,uint32(l0))
if 0<g{goto h
}
n=f
i:z= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[z].(func(*base.Module,int32))(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto g
h:d=g
e=0
h=0
j:o= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(o+e))
if b==0{c=d
goto b
}
p= *_i32(a,uint32(b)+4)
if p!=18{c=d
goto b
}
i= *_i32(a,uint32(b))
if i==0{c=d
goto b
}
q= *_i32(a,uint32(i)+4)
if q==18{c=d
goto b
}
j= *_i32(a,uint32(b)+8)
if j!=0{goto k
}
l:k= *_i32(a,uint32(b)+12)
if k!=0{goto m
}
c:v= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
c=x
b:l=h+1
if l<c{d=c
e=e+4
h=l
goto j
}
y= *_i32(a,uint32(l0)+8)
n=y
goto i
k:r= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[r].(func(*base.Module,int32))(m,j)
a=m.M
s=m.ExcPending
if s==0{goto l
}
a:return
m:t= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[t].(func(*base.Module,int32))(m,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn16158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,y,o,z,p,h,q,f,A,g,B,r,s,C,i,j int32
var k,l,t,D,u,d,E,e,v,n,w,F,x,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
y= *_i32(a,uint32(l1)+4)
if y!=18{goto d
}
p= *_i32(a,uint32(l0))
if p<=0{c=b
goto a
}
h=b
q=b
f=p
e:A= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(A+h))
B= *_i32(a,uint32(g)+4)
if B!=18{e=f
goto c
}
r=1
if l1==g{c=r
goto a
}
s= *_i32(a,uint32(l1))
if s==0{e=f
goto c
}
C= *_i32(a,uint32(g))
if C!=s{e=f
goto c
}
i= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(g)+12)
if i==j{goto f
}
if i==0{goto g
}
if j==0{goto h
}
k=i
l=j
i:t=int32(*_u8(a,uint32(k)))
D=int32(*_u8(a,uint32(l)))
if t!=D{goto j
}
u=1
if t!=0{k=k+u
l=l+u
goto i
}
d=1
b:if d!=0{c=r
goto a
}
E= *_i32(a,uint32(l0))
e=E
c:v=q+1
if v<e{h=h+4
q=v
f=e
goto e
}
return 0
a:return c
k:n=z
w=o
l:F= *_i32(a,uint32(n))
if l1!=F{goto m
}
c=1
goto a
d:o= *_i32(a,uint32(l0))
if o<=0{c=b
goto a
}
z= *_i32(a,uint32(l0)+8)
goto k
f:d=1
goto b
g:d=0
goto b
h:d=0
goto b
j:d=0
goto b
m:x=w-1
if x!=0{n=n+4
w=x
goto l
}
c=b
goto a
}
func Fn16171(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,f,d,i,j,k,l,g,n,o,e,p,q,r,s int32
var t,u,v,w,x,y,z,A,b int32
c= -1
if l0==0{b=c
goto b
}
if l1==0{b=c
goto b
}
h=int32(*_u8(a,uint32(l1)))
if h==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+88)
if f!=0{g=f
goto c
}
d=Fn15163(m,10)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+88)=d
if d!=0{g=d
goto c
}
j= *_i32(a,uint32(l0)+132)
k= *_i32(a,uint32(l0)+128)
Fn15147(m,j,0,k,12,l0+136)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
b:return b
c:if l2==0{goto d
}
e=Fn15578(m,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto e
}
t= *_i32(a,uint32(l0)+88)
u=Fn15175(m,t,l1,e,10348)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if 0<=u{b=0
goto b
}
w= *_i32(a,uint32(l0)+132)
x= *_i32(a,uint32(l0)+128)
Fn15147(m,w,0,x,12,l0+136)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[z].(func(*base.Module,int32))(m,e)
a=m.M
A=m.ExcPending
if A==0{b= -1
goto b
}
a:return 0
d:n=Fn15185(m,g,l1,10348)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
e:q= *_i32(a,uint32(l0)+132)
r= *_i32(a,uint32(l0)+128)
Fn15147(m,q,0,r,12,l0+136)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return-1
}
func Fn16248(m*base.Module,l0 int32){a:=m.M
var t,e,g,u,k,v,f,w,x,y,z,h,A,l,B,n int32
var C,b,D,E,F,i,G,o,H,I,c,J,K,L,N,O int32
var P,j,Q,R,d,p,q,S,r,T,U,V,s,W,X int32
_=W
t=m.G0
e=t-16
m.G0=e
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto b
}
u= *_i32(a,uint32(g)+140)
if u!=0{goto b
}
k= *_i32(a,uint32(g)+212)
Fn16240(m,l0,1)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
f= *_i32(a,uint32(l0)+12)
if f!=0{goto f
}
g:w= *_i32(a,uint32(l0)+8)
if w!=0{goto b
}
x= *_i32(a,uint32(l0))
y=int32(*_u8(a,uint32(x)))
if y!=0{goto h
}
h= *_i32(a,uint32(l0)+32)
A= *_i32(a,uint32(h))
if A<2{goto d
}
l= *_i32(a,uint32(h)+12)
if l<0{goto d
}
if f!=0{goto i
}
n=k
j:C= *_i32(a,uint32(h)+8)
b=C+l*40
D=m.G0
E=m.G4
if D-E<65536{goto k
}
F=m.G0
m.G0=F-32
i= *_i32(a,uint32(l0)+32)
G= *_i32(a,uint32(b))
switch G-10{case 0:goto l
case 1:goto e
default:}
a:d= *_i32(a,uint32(l0)+12)
if d!=0{goto m
}
n:q= *_i32(a,uint32(b)+4)
if q!= -1{goto o
}
p:r= *_i32(a,uint32(b)+8)
if r!= -1{goto q
}
r:if d==0{goto e
}
U= *_i32(a,uint32(d)+212)
*_i32(a,uint32(d)+212)=U-1
e:V=m.G0
m.G0=V+32
s= *_i32(a,uint32(l0)+12)
if s==0{goto d
}
*_i32(a,uint32(s)+212)=n
d:W=Fn16246(m,l0,0)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
b:m.G0=e+16
return
c:return
f: *_i32(a,uint32(f)+212)=k
goto g
h: *_i32(a,uint32(e))=8738576
Fn16140(m,l0,7,9742251,e)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto b
i:B= *_i32(a,uint32(f)+212)
n=B
goto j
k:base.Wasm_trap_unreachable()
for{}
l:o= *_i32(a,uint32(b)+4)
if o== -1{goto a
}
H= *_i32(a,uint32(b)+8)
if H!= -1{goto a
}
I= *_i32(a,uint32(i)+8)
c=I+o*40
J= *_i32(a,uint32(c))
if J!=10{goto a
}
K= *_i32(a,uint32(c)+12)
if K!=6{goto a
}
L= *_i32(a,uint32(c)+8)
if L!= -1{goto a
}
N= *_i32(a,uint32(c)+16)
if N!=1{goto a
}
O= *_i32(a,uint32(c)+20)
if O!=0{goto a
}
P= *_i32(a,uint32(b)+12)
j=P-4
if 9<uint32(j){goto a
}
if int32(base.Ui32(int32(519))>>(uint(j)%32))&1==0{goto a
}
Q=int32(*_u8(a,uint32(j)+uint32(_consts[115])))
*_i32(a,uint32(b)+12)=Q
R= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=R
goto a
m:p= *_i32(a,uint32(d)+212)
if 4999<p{goto e
}
*_i32(a,uint32(d)+212)=p+1
goto n
o:S= *_i32(a,uint32(i)+8)
Fn16241(m,l0,S+q*40)
a=m.M
goto p
q:T= *_i32(a,uint32(i)+8)
Fn16241(m,l0,T+r*40)
a=m.M
goto r
}
func Fn16348(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,i,f,j,k,l,g,n,o,p,b,q,h,r int32
var s,t,u,v,w,x,y int32
_,_=s,x
c=l1
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(d)+116)
i=int32(*_u8(a,uint32(e)+40))
if i&8!=0{goto b
}
f= *_i32(a,uint32(d))
if f<772{goto b
}
if f!=65536{goto c
}
b:j= *_i32(a,uint32(l0)+168)
if uint32(j-1)<4{goto c
}
k= *_i32(a,uint32(l0)+1856)
if k!=1{goto g
}
c:switch l2-109{case 0,7:g=l2
goto h
default:}
l=Fn16584(m,l2)
a=m.M
g=l
h:b=g
i:if b<0{goto a
}
if b!=0{goto j
}
d:if c!=2{goto e
}
h= *_i32(a,uint32(l0)+1896)
if h==0{goto e
}
r= *_i32(a,uint32(l0)+2596)
s=Fn16565(m,r,h)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
e: *_u8(a,uint32(l0)+317)=uint8(b)
*_u8(a,uint32(l0)+316)=uint8(c)
*_i32(a,uint32(l0)+312)=1
u= *_i32(a,uint32(l0+2708)+52)
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+80)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto f
}
a:return
g:n= *_i32(a,uint32(e)+32)
o=m.T0[n].(func(*base.Module,int32)int32)(m,l2)
a=m.M
p=m.ExcPending
if p==0{b=o
goto i
}
f:return
j:q= *_i32(a,uint32(l0)+72)
if q&1!=0{goto a
}
goto d
goto d
}
func Fn16525(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,n,o,p,q,g,h,d,r,s,t,u,b,e,v,w int32
var x,i,y,z,j,A,B,k,C,l,c int32
f= *_i32(a,uint32(l0)+12)
if f==0{goto c
}
n=Fn16546(m,f,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+216)
g=n
h=q
d:d= *_i32(a,uint32(l0)+16)
if d!=0{goto e
}
b=g
e=h
f:if b<=0{c=b
goto a
}
if e==0{c=b
goto a
}
v=int32(*_u8(a,uint32(l0)))
if v&64==0{c=b
goto a
}
w= *_i32(a,uint32(e))
x= *_i32(a,uint32(e)+20)
i=base.I32_div_s(w-x,int32(20))
y= *_i32(a,uint32(l0)+28)
if uint32(y)<=uint32(i){goto g
}
z= *_i32(a,uint32(l0)+24)
j=z+i<<2
A= *_i32(a,uint32(j))
Fn18829(m,A,9130459,464)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
k=Fn18840(m,l1,9130459,465)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(j))=k
if k!=0{goto h
}
l=0
i:c=l
a:return base.B2i32(0<c)
c:g=1
h=0
goto d
b:return 0
e:r= *_i32(a,uint32(d))
if r!=0{goto j
}
s=Fn16547(m,0,d,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(d)+1784)
b=s
e=u
goto f
j:c=0
goto a
g:c=0
goto a
h:l=b
goto i
}
func Fn16689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,h,i,j,k,d,e,l,n,o,p,q,r,f,s,t int32
var u,v,w,c,g,x,y int32
b=0
h= *_i32(a,uint32(l0)+2472)
if h==b{c=b
goto b
}
i=int32(*_u8(a,uint32(l1)))
if i!=23{c=b
goto b
}
*_i64(a,uint32(l3)+8)=0
j=23
*_u8(a,uint32(l3))=uint8(j)
k= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l3)+4)=k
d= *_i32(a,uint32(l5))
e=d&7^3
*_i32(a,uint32(l5)+12)=e
l= *_i32(a,uint32(l5)+8)
n=Fn18862(m,l4,d,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
f=1
*_i32(a,uint32(l6))=f
s=Fn18855(m,l4,e,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{c=f
goto b
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9129159,600,8542250)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
b:g=c*28
x=Fn16720(m,l0,l1,l2,0,l4+g,l5+g,l6)
a=m.M
y=m.ExcPending
if y==0{return x
}
a:return 0
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9129159,595,8542250)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
}
func Fn17197(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,k,c,d,l,n,e,o,p,q,r,f,s int32
var t,u,v,g,w int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
b=Fn18827(m,80,9133859,83)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto f
}
g:g=0
h:w=m.G0
m.G0=w+32
return g
e:base.Wasm_trap_unreachable()
for{}
b:g=b
goto h
c: *_i32(a,uint32(b)+20)=1
goto b
i:v= *_i32(a,uint32(l0)+36)
if v!=0{goto b
}
goto c
a:return 0
f:c=1
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=0
d=b+72
l=Fn18786(m,12,b,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto j
}
d:Fn18829(m,b,9133859,110)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto g
j:e= *_i32(a,uint32(l0)+36)
if e==0{goto c
}
o=m.T0[e].(func(*base.Module,int32)int32)(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto i
}
Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133859,99,8429295)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,32,786693,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18789(m,12,b,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
goto d
}
func Fn17441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,d,j,k,l,n,o,p,e,q,r,s,f,t,u int32
var v,c,g,w,x,y,z,h,A int32
switch l0-1{case 0:goto c
case 1:goto d
default:case 4:goto e
}
b:return 1
c:h= *_i32(a,uint32(l1))
A= *_i32(a,uint32(h))
*_i32(a,uint32(h)+8)=A
goto b
e:c= *_i32(a,uint32(l1))
g= *_i32(a,uint32(c))
*_i32(a,uint32(c)+8)=g
if g!=4{goto b
}
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(w))
y=Fn19065(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=1500{goto b
}
*_i32(a,uint32(c)+8)=5
return 1
d:b= *_i32(a,uint32(l1))
i= *_i32(a,uint32(b)+8)
switch i{case 0:goto f
default:goto b
case 2:goto g
case 3:}
f= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(f)+16)
u= *_i32(a,uint32(f)+20)
Fn18831(m,t,u,9135452,250)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 1
g:e= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(e)+16)
r= *_i32(a,uint32(e)+20)
Fn18831(m,q,r,9135452,247)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 1
f:d= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(d)+20)
Fn18570(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(d)+16)
Fn20024(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(d)+24)
Fn18622(m,o)
a=m.M
p=m.ExcPending
if p==0{return 1
}
a:return 0
}
func Fn17706(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,h,o,b,i,j,p,k,l,n,q,r,e,f,s int32
var t,u,v,w,x,y,z,A,d int32
c=0
if l2<c{d=c
goto b
}
if l0!=0{goto f
}
g:h=Fn18827(m,8,9135555,1204)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h==0{d=c
goto b
}
b=h
h:i= *_i32(a,uint32(b))
if i==0{goto i
}
k=i
j:l= *_i32(a,uint32(b)+4)
if l==0{goto k
}
e=k
f=l
l:if e==0{goto c
}
if f==0{goto c
}
s=Fn18727(m,e,f,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto m
}
c:if l0!=0{goto n
}
d:v= *_i32(a,uint32(b))
Fn17305(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+4)
Fn17305(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18829(m,b,9135555,1215)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
b:return d
f:g= *_i32(a,uint32(l0))
if g!=0{b=g
goto h
}
goto g
a:return 0
i:j=Fn17308(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b))=j
k=j
goto j
k:n=Fn17308(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=n
r= *_i32(a,uint32(b))
e=r
f=n
goto l
m:if l0==0{goto e
}
A= *_i32(a,uint32(l0))
if A!=0{goto e
}
*_i32(a,uint32(l0))=b
e:d=b
goto b
n:u= *_i32(a,uint32(l0))
if u!=0{d=c
goto b
}
goto d
goto d
}
func Fn17774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,e,f,g,h,p,i,j,q,r,s,t,b,c int32
var u,v,k,w,d,x int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+64)
if f==0{goto f
}
g=101
h=898
p= *_i32(a,uint32(l1))
if e!=p{b=g
c=h
goto b
}
i= *_i32(a,uint32(l0)+16)
if i==0{goto c
}
j= *_i32(a,uint32(l1)+4)
if j==0{goto c
}
if i!=j{b=g
c=h
goto b
}
c:q=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto g
}
s=Fn17775(m,l0,l1,l4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if 0<s{goto h
}
b=107
c=905
b:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9134136,c,8586043)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,16,b,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
d:x=m.G0
m.G0=x+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:b=786689
c=894
goto b
a:return 0
g:d=0
goto d
h:d=1
goto d
}
func Fn17821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var fD,a3,fE,b,ca,fF,fG,a4,fH,c,cb,T,U,fI,fJ,s int32
var t,h,a5,cc,a6,cd,C,D,ce,cf,a7,cg,ch,a8,ci,cj int32
var ck,cl,cm,V,fK,cn,a9,co,ba,cp,bb,cq,cr,cs,ct,cu int32
var W,cv,fL,X,cw,cx,bc,bd,Y,cy,cz,fM,Z,cA,cB,fN int32
var aa,cC,cD,cE,cF,E,cG,fO,ab,cH,be,bf,ac,cI,cJ,fP int32
var ad,cK,cL,fQ,ae,cM,cN,cO,n,cP,fR,bg,fS,d,cQ,af int32
var ag,fT,fU,u,v,i,bh,cR,bi,cS,F,G,cT,cU,bj,cV int32
var cW,bk,cX,cY,cZ,c0,c1,ah,fV,c2,bl,c3,bm,c4,bn,c5 int32
var c6,c7,c8,c9,ai,da,fW,aj,db,dc,bo,bp,ak,dd,de,fX int32
var al,df,dg,fY,am,dh,di,dj,dk,H,dl,fZ,an,dm,bq,br int32
var ao,dn,do,f0,ap,dp,dq,f1,aq,dr,ds,dt,o,du,f2,bs int32
var f3,e,dv,ar,as,f4,f5,w,x,j,bt,dw,bu,dx,I,J int32
var dy,dz,bv,dA,dB,bw,dC,dD,dE,dF,dG,at,f6,dH,bx,dI int32
var by,dJ,bz,dK,dL,dM,dN,dO,au,dP,f7,av,dQ,dR,bA,bB int32
var aw,dS,dT,f8,ax,dU,dV,f9,ay,dW,dX,dY,dZ,K,d0,ga int32
var az,d1,bC,bD,aA,d2,d3,gb,aB,d4,d5,gc,aC,d6,d7,d8 int32
var p,d9,gd,bE,ge,f,ea,aD,aE,gf,gg,y,z,k,bF,eb int32
var bG,ec,L,N,ed,ee,bH,ef,eg,bI,eh,ei,ej,ek,el,aF int32
var gh,em,bJ,en,bK,eo,bL,ep,eq,er,es,et,aG,eu,gi,aH int32
var ev,ew,bM,bN,aI,ex,ey,gj,aJ,ez,eA,gk,aK,eB,eC,eD int32
var eE,O,eF,gl,aL,eG,bO,bP,aM,eH,eI,gm,aN,eJ,eK,gn int32
var aO,eL,eM,eN,q,eO,gp,bQ,gq,g,eP,aP,aQ,gr,gs,A int32
var B,l,bR,eQ,bS,eR,P,Q,eS,eT,bT,eU,eV,bU,eW,eX int32
var eY,eZ,e0,aR,gt,e1,bV,e2,bW,e3,bX,e4,e5,e6,e7,e8 int32
var aS,e9,gu,aT,fa,fb,bY,bZ,aU,fc,fd,gv,aV,fe,ff,gw int32
var aW,fg,fh,fi,fj,R,fk,gx,aX,fl,b0,b1,aY,fm,fn,gy int32
var aZ,fo,fp,gz,a0,fq,fr,fs,r,ft,S,gA,gB,gC,gD,b2 int32
var gE,fu,fv,gF,fw,b3,gG,a1,fx,a2,b4,b5,fy,fz,gH,gI int32
var b6,b7,b8,fA,gJ,gK,b9,gL,gM,fB,fC,gN int32
if l4!=0{b=l4
ca=0
goto h
}
fD= *_i32(a,uint32(l0)+104)
a3=Fn17281(m,fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if a3!=0{b=a3
ca=a3
goto h
}
return 0
h:Fn17286(m,b)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG=24165648
a4=0
fH=m.G0
c=fH-16
if l1!=0{goto q
}
cb=a4
r:if cb==0{goto s
}
T= *_i32(a,uint32(l1))
U= *(*int32)(unsafe.Add(a,_consts[116]))
fI=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if fI&4==0{goto t
}
u:s= *(*int32)(unsafe.Add(a,_consts[118]))
t= *_i32(a,uint32(l1)+4)
if s<t{goto v
}
h=t
w:if h<=0{W=a4
goto x
}
a5=U
cc=a4
a6=T
cd=h
y:C= *_i32(a,uint32(a5))
D= *_i32(a,uint32(a6))
ce=C^D
cf=31
a7=(C-D^D|ce^C)>>(uint(cf)%32)
*_i32(a,uint32(c)+12)=a7
cg= -1
ch=a7^cg
*_i32(a,uint32(c)+12)=ch
a8=(D^(C^(D-C)|ce))>>(uint(cf)%32)
*_i32(a,uint32(c)+12)=a8
ci=a8^cg
*_i32(a,uint32(c)+12)=ci
cj=1
ck=ci&(a7|cc&ch)|a8&cj
cl=4
cm=cd-cj
if cm!=0{a5=a5+cl
cc=ck
a6=a6+cl
cd=cm
goto y
}
W=ck
x:if s<=t{E=W
goto i
}
cv=s-h
if cv&1!=0{goto z
}
bc=W
bd=h
A:if cv==1{E=bc
goto i
}
Y=U+bd<<2
cy=s-bd
cz=bc
B:fM= *_i32(a,uint32(Y))
if fM!=0{goto C
}
Z= -1
D: *_i32(a,uint32(c)+12)=Z
cA= -1
cB=Z^cA
*_i32(a,uint32(c)+12)=cB
fN= *_i32(a,uint32(Y+4))
if fN!=0{goto E
}
aa=cA
F: *_i32(a,uint32(c)+12)=aa
cC=aa^ -1
*_i32(a,uint32(c)+12)=cC
cD=1
cE=cC&cD|aa&(cB&cD|cz&Z)
cF=cy-2
if cF!=0{Y=Y+8
cy=cF
cz=cE
goto B
}
E=cE
i:if t<=s{n=E
goto b
}
cG=t-h
if cG&1!=0{goto G
}
be=E
bf=h
H:if cG==1{n=be
goto b
}
ac=T+bf<<2
cI=t-bf
cJ=be
I:fP= *_i32(a,uint32(ac))
if fP!=0{goto J
}
ad= -1
K: *_i32(a,uint32(c)+12)=ad
cK= -1
cL=ad^cK
*_i32(a,uint32(c)+12)=cL
fQ= *_i32(a,uint32(ac+4))
if fQ!=0{goto L
}
ae=cK
M: *_i32(a,uint32(c)+12)=ae
cM=ae^ -1
*_i32(a,uint32(c)+12)=cM
cN=cM|ae&(cL|cJ&ad)
cO=cI-2
if cO!=0{ac=ac+8
cI=cO
cJ=cN
goto I
}
n=cN
b:cP=n
N:if cP==0{S=11137
goto g
}
fR=24165668
bg=0
fS=m.G0
d=fS-16
if l1!=0{goto O
}
cQ=bg
P:if cQ==0{goto Q
}
af= *_i32(a,uint32(l1))
ag= *(*int32)(unsafe.Add(a,_consts[119]))
fT=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if fT&4==0{goto R
}
S:u= *(*int32)(unsafe.Add(a,_consts[121]))
v= *_i32(a,uint32(l1)+4)
if u<v{goto T
}
i=v
U:if i<=0{ai=bg
goto V
}
bh=ag
cR=bg
bi=af
cS=i
W:F= *_i32(a,uint32(bh))
G= *_i32(a,uint32(bi))
cT=F^G
cU=31
bj=(F-G^G|cT^F)>>(uint(cU)%32)
*_i32(a,uint32(d)+12)=bj
cV= -1
cW=bj^cV
*_i32(a,uint32(d)+12)=cW
bk=(G^(F^(G-F)|cT))>>(uint(cU)%32)
*_i32(a,uint32(d)+12)=bk
cX=bk^cV
*_i32(a,uint32(d)+12)=cX
cY=1
cZ=cX&(bj|cR&cW)|bk&cY
c0=4
c1=cS-cY
if c1!=0{bh=bh+c0
cR=cZ
bi=bi+c0
cS=c1
goto W
}
ai=cZ
V:if u<=v{H=ai
goto j
}
da=u-i
if da&1!=0{goto X
}
bo=ai
bp=i
Y:if da==1{H=bo
goto j
}
ak=ag+bp<<2
dd=u-bp
de=bo
Z:fX= *_i32(a,uint32(ak))
if fX!=0{goto aa
}
al= -1
ab: *_i32(a,uint32(d)+12)=al
df= -1
dg=al^df
*_i32(a,uint32(d)+12)=dg
fY= *_i32(a,uint32(ak+4))
if fY!=0{goto ac
}
am=df
ad: *_i32(a,uint32(d)+12)=am
dh=am^ -1
*_i32(a,uint32(d)+12)=dh
di=1
dj=dh&di|am&(dg&di|de&al)
dk=dd-2
if dk!=0{ak=ak+8
dd=dk
de=dj
goto Z
}
H=dj
j:if v<=u{o=H
goto c
}
dl=v-i
if dl&1!=0{goto ae
}
bq=H
br=i
af:if dl==1{o=bq
goto c
}
ao=af+br<<2
dn=v-br
do=bq
ag:f0= *_i32(a,uint32(ao))
if f0!=0{goto ah
}
ap= -1
ai: *_i32(a,uint32(d)+12)=ap
dp= -1
dq=ap^dp
*_i32(a,uint32(d)+12)=dq
f1= *_i32(a,uint32(ao+4))
if f1!=0{goto aj
}
aq=dp
ak: *_i32(a,uint32(d)+12)=aq
dr=aq^ -1
*_i32(a,uint32(d)+12)=dr
ds=dr|aq&(dq|do&ap)
dt=dn-2
if dt!=0{ao=ao+8
dn=dt
do=ds
goto ag
}
o=ds
c:du=o
al:if du==0{S=11138
goto g
}
f2=24165688
bs=0
f3=m.G0
e=f3-16
if l1!=0{goto am
}
dv=bs
an:if dv==0{goto ao
}
ar= *_i32(a,uint32(l1))
as= *(*int32)(unsafe.Add(a,_consts[122]))
f4=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if f4&4==0{goto ap
}
aq:w= *(*int32)(unsafe.Add(a,_consts[124]))
x= *_i32(a,uint32(l1)+4)
if w<x{goto ar
}
j=x
as:if j<=0{au=bs
goto at
}
bt=as
dw=bs
bu=ar
dx=j
au:I= *_i32(a,uint32(bt))
J= *_i32(a,uint32(bu))
dy=I^J
dz=31
bv=(I-J^J|dy^I)>>(uint(dz)%32)
*_i32(a,uint32(e)+12)=bv
dA= -1
dB=bv^dA
*_i32(a,uint32(e)+12)=dB
bw=(J^(I^(J-I)|dy))>>(uint(dz)%32)
*_i32(a,uint32(e)+12)=bw
dC=bw^dA
*_i32(a,uint32(e)+12)=dC
dD=1
dE=dC&(bv|dw&dB)|bw&dD
dF=4
dG=dx-dD
if dG!=0{bt=bt+dF
dw=dE
bu=bu+dF
dx=dG
goto au
}
au=dE
at:if w<=x{K=au
goto k
}
dP=w-j
if dP&1!=0{goto av
}
bA=au
bB=j
aw:if dP==1{K=bA
goto k
}
aw=as+bB<<2
dS=w-bB
dT=bA
ax:f8= *_i32(a,uint32(aw))
if f8!=0{goto ay
}
ax= -1
az: *_i32(a,uint32(e)+12)=ax
dU= -1
dV=ax^dU
*_i32(a,uint32(e)+12)=dV
f9= *_i32(a,uint32(aw+4))
if f9!=0{goto aA
}
ay=dU
aB: *_i32(a,uint32(e)+12)=ay
dW=ay^ -1
*_i32(a,uint32(e)+12)=dW
dX=1
dY=dW&dX|ay&(dV&dX|dT&ax)
dZ=dS-2
if dZ!=0{aw=aw+8
dS=dZ
dT=dY
goto ax
}
K=dY
k:if x<=w{p=K
goto d
}
d0=x-j
if d0&1!=0{goto aC
}
bC=K
bD=j
aD:if d0==1{p=bC
goto d
}
aA=ar+bD<<2
d2=x-bD
d3=bC
aE:gb= *_i32(a,uint32(aA))
if gb!=0{goto aF
}
aB= -1
aG: *_i32(a,uint32(e)+12)=aB
d4= -1
d5=aB^d4
*_i32(a,uint32(e)+12)=d5
gc= *_i32(a,uint32(aA+4))
if gc!=0{goto aH
}
aC=d4
aI: *_i32(a,uint32(e)+12)=aC
d6=aC^ -1
*_i32(a,uint32(e)+12)=d6
d7=d6|aC&(d5|d3&aB)
d8=d2-2
if d8!=0{aA=aA+8
d2=d8
d3=d7
goto aE
}
p=d7
d:d9=p
aJ:if d9==0{S=11139
goto g
}
gd=24165708
bE=0
ge=m.G0
f=ge-16
if l1!=0{goto aK
}
ea=bE
aL:if ea==0{goto aM
}
aD= *_i32(a,uint32(l1))
aE= *(*int32)(unsafe.Add(a,_consts[125]))
gf=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
if gf&4==0{goto aN
}
aO:y= *(*int32)(unsafe.Add(a,_consts[127]))
z= *_i32(a,uint32(l1)+4)
if y<z{goto aP
}
k=z
aQ:if k<=0{aG=bE
goto aR
}
bF=aE
eb=bE
bG=aD
ec=k
aS:L= *_i32(a,uint32(bF))
N= *_i32(a,uint32(bG))
ed=L^N
ee=31
bH=(L-N^N|ed^L)>>(uint(ee)%32)
*_i32(a,uint32(f)+12)=bH
ef= -1
eg=bH^ef
*_i32(a,uint32(f)+12)=eg
bI=(N^(L^(N-L)|ed))>>(uint(ee)%32)
*_i32(a,uint32(f)+12)=bI
eh=bI^ef
*_i32(a,uint32(f)+12)=eh
ei=1
ej=eh&(bH|eb&eg)|bI&ei
ek=4
el=ec-ei
if el!=0{bF=bF+ek
eb=ej
bG=bG+ek
ec=el
goto aS
}
aG=ej
aR:if y<=z{O=aG
goto l
}
eu=y-k
if eu&1!=0{goto aT
}
bM=aG
bN=k
aU:if eu==1{O=bM
goto l
}
aI=aE+bN<<2
ex=y-bN
ey=bM
aV:gj= *_i32(a,uint32(aI))
if gj!=0{goto aW
}
aJ= -1
aX: *_i32(a,uint32(f)+12)=aJ
ez= -1
eA=aJ^ez
*_i32(a,uint32(f)+12)=eA
gk= *_i32(a,uint32(aI+4))
if gk!=0{goto aY
}
aK=ez
aZ: *_i32(a,uint32(f)+12)=aK
eB=aK^ -1
*_i32(a,uint32(f)+12)=eB
eC=1
eD=eB&eC|aK&(eA&eC|ey&aJ)
eE=ex-2
if eE!=0{aI=aI+8
ex=eE
ey=eD
goto aV
}
O=eD
l:if z<=y{q=O
goto e
}
eF=z-k
if eF&1!=0{goto a0
}
bO=O
bP=k
a1:if eF==1{q=bO
goto e
}
aM=aD+bP<<2
eH=z-bP
eI=bO
a2:gm= *_i32(a,uint32(aM))
if gm!=0{goto a3
}
aN= -1
a4: *_i32(a,uint32(f)+12)=aN
eJ= -1
eK=aN^eJ
*_i32(a,uint32(f)+12)=eK
gn= *_i32(a,uint32(aM+4))
if gn!=0{goto a5
}
aO=eJ
a6: *_i32(a,uint32(f)+12)=aO
eL=aO^ -1
*_i32(a,uint32(f)+12)=eL
eM=eL|aO&(eK|eI&aN)
eN=eH-2
if eN!=0{aM=aM+8
eH=eN
eI=eM
goto a2
}
q=eM
e:eO=q
a7:if eO==0{S=11140
goto g
}
gp=24165728
bQ=0
gq=m.G0
g=gq-16
if l1!=0{goto a8
}
eP=bQ
a9:if eP==0{goto ba
}
aP= *_i32(a,uint32(l1))
aQ= *(*int32)(unsafe.Add(a,_consts[128]))
gr=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
if gr&4==0{goto bb
}
bc:A= *(*int32)(unsafe.Add(a,_consts[130]))
B= *_i32(a,uint32(l1)+4)
if A<B{goto bd
}
l=B
be:if l<=0{aS=bQ
goto bf
}
bR=aQ
eQ=bQ
bS=aP
eR=l
bg:P= *_i32(a,uint32(bR))
Q= *_i32(a,uint32(bS))
eS=P^Q
eT=31
bT=(P-Q^Q|eS^P)>>(uint(eT)%32)
*_i32(a,uint32(g)+12)=bT
eU= -1
eV=bT^eU
*_i32(a,uint32(g)+12)=eV
bU=(Q^(P^(Q-P)|eS))>>(uint(eT)%32)
*_i32(a,uint32(g)+12)=bU
eW=bU^eU
*_i32(a,uint32(g)+12)=eW
eX=1
eY=eW&(bT|eQ&eV)|bU&eX
eZ=4
e0=eR-eX
if e0!=0{bR=bR+eZ
eQ=eY
bS=bS+eZ
eR=e0
goto bg
}
aS=eY
bf:if A<=B{R=aS
goto m
}
e9=A-l
if e9&1!=0{goto bh
}
bY=aS
bZ=l
bi:if e9==1{R=bY
goto m
}
aU=aQ+bZ<<2
fc=A-bZ
fd=bY
bj:gv= *_i32(a,uint32(aU))
if gv!=0{goto bk
}
aV= -1
bl: *_i32(a,uint32(g)+12)=aV
fe= -1
ff=aV^fe
*_i32(a,uint32(g)+12)=ff
gw= *_i32(a,uint32(aU+4))
if gw!=0{goto bm
}
aW=fe
bn: *_i32(a,uint32(g)+12)=aW
fg=aW^ -1
*_i32(a,uint32(g)+12)=fg
fh=1
fi=fg&fh|aW&(ff&fh|fd&aV)
fj=fc-2
if fj!=0{aU=aU+8
fc=fj
fd=fi
goto bj
}
R=fi
m:if B<=A{r=R
goto f
}
fk=B-l
if fk&1!=0{goto bo
}
b0=R
b1=l
bp:if fk==1{r=b0
goto f
}
aY=aP+b1<<2
fm=B-b1
fn=b0
bq:gy= *_i32(a,uint32(aY))
if gy!=0{goto br
}
aZ= -1
bs: *_i32(a,uint32(g)+12)=aZ
fo= -1
fp=aZ^fo
*_i32(a,uint32(g)+12)=fp
gz= *_i32(a,uint32(aY+4))
if gz!=0{goto bt
}
a0=fo
bu: *_i32(a,uint32(g)+12)=a0
fq=a0^ -1
*_i32(a,uint32(g)+12)=fq
fr=fq|a0&(fp|fn&aZ)
fs=fm-2
if fs!=0{aY=aY+8
fm=fs
fn=fr
goto bq
}
r=fr
f:ft=r
bv:if ft!=0{goto bw
}
S=11141
g: *_i32(a,uint32(l0)+88)=S
gA=Fn17828(m,l0,l1,l2,l3,b)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
fu=gA
bx:if b!=0{goto by
}
n:Fn17285(m,ca)
a=m.M
gN=m.ExcPending
if gN==0{return fu
}
a:return 0
bw:Fn17928(m)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
Fn17929(m,9120988,116,8873487)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
b2=0
Fn17930(m,16,135,b2,b2)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
fu=b2
goto bx
q:cb=fG
goto r
s:cP=base.B2i32(l1==0)-0
goto N
bz:V= *(*int32)(unsafe.Add(a,_consts[118]))
fK= *_i32(a,uint32(l1)+4)
cn=V-fK
if cn!=0{n=cn
goto b
}
a9=0
if V<=a9{n=a9
goto b
}
co=V<<2-4
ba=co+T
cp=V+1
bb=U+co
bA:cq= *_i32(a,uint32(bb))
cr= *_i32(a,uint32(ba))
if cq==cr{goto bB
}
if uint32(cr)<uint32(cq){goto bC
}
cu= -1
bD:n=cu
goto b
t:fJ=int32(*_u8(a,uint32(l1)+16))
if fJ&4==0{goto bz
}
goto u
v:h=s
goto w
bB:cs=4
ct=cp-1
if 2<=ct{ba=ba-cs
cp=ct
bb=bb-cs
goto bA
}
n=a9
goto b
bC:cu=1
goto bD
z:fL= *_i32(a,uint32(U+h<<2))
if fL!=0{goto bE
}
X= -1
bF: *_i32(a,uint32(c)+12)=X
cw=X^ -1
*_i32(a,uint32(c)+12)=cw
cx=1
bc=cw&cx|X&W
bd=h+cx
goto A
bE:X=0
goto bF
C:Z=0
goto D
E:aa=0
goto F
G:fO= *_i32(a,uint32(T+h<<2))
if fO!=0{goto bG
}
ab= -1
bH: *_i32(a,uint32(c)+12)=ab
cH=ab^ -1
*_i32(a,uint32(c)+12)=cH
be=cH|ab&E
bf=h+1
goto H
bG:ab=0
goto bH
J:ad=0
goto K
L:ae=0
goto M
O:cQ=fR
goto P
Q:du=base.B2i32(l1==0)-0
goto al
bI:ah= *(*int32)(unsafe.Add(a,_consts[121]))
fV= *_i32(a,uint32(l1)+4)
c2=ah-fV
if c2!=0{o=c2
goto c
}
bl=0
if ah<=bl{o=bl
goto c
}
c3=ah<<2-4
bm=c3+af
c4=ah+1
bn=ag+c3
bJ:c5= *_i32(a,uint32(bn))
c6= *_i32(a,uint32(bm))
if c5==c6{goto bK
}
if uint32(c6)<uint32(c5){goto bL
}
c9= -1
bM:o=c9
goto c
R:fU=int32(*_u8(a,uint32(l1)+16))
if fU&4==0{goto bI
}
goto S
T:i=u
goto U
bK:c7=4
c8=c4-1
if 2<=c8{bm=bm-c7
c4=c8
bn=bn-c7
goto bJ
}
o=bl
goto c
bL:c9=1
goto bM
X:fW= *_i32(a,uint32(ag+i<<2))
if fW!=0{goto bN
}
aj= -1
bO: *_i32(a,uint32(d)+12)=aj
db=aj^ -1
*_i32(a,uint32(d)+12)=db
dc=1
bo=db&dc|aj&ai
bp=i+dc
goto Y
bN:aj=0
goto bO
aa:al=0
goto ab
ac:am=0
goto ad
ae:fZ= *_i32(a,uint32(af+i<<2))
if fZ!=0{goto bP
}
an= -1
bQ: *_i32(a,uint32(d)+12)=an
dm=an^ -1
*_i32(a,uint32(d)+12)=dm
bq=dm|an&H
br=i+1
goto af
bP:an=0
goto bQ
ah:ap=0
goto ai
aj:aq=0
goto ak
am:dv=f2
goto an
ao:d9=base.B2i32(l1==0)-0
goto aJ
bR:at= *(*int32)(unsafe.Add(a,_consts[124]))
f6= *_i32(a,uint32(l1)+4)
dH=at-f6
if dH!=0{p=dH
goto d
}
bx=0
if at<=bx{p=bx
goto d
}
dI=at<<2-4
by=dI+ar
dJ=at+1
bz=as+dI
bS:dK= *_i32(a,uint32(bz))
dL= *_i32(a,uint32(by))
if dK==dL{goto bT
}
if uint32(dL)<uint32(dK){goto bU
}
dO= -1
bV:p=dO
goto d
ap:f5=int32(*_u8(a,uint32(l1)+16))
if f5&4==0{goto bR
}
goto aq
ar:j=w
goto as
bT:dM=4
dN=dJ-1
if 2<=dN{by=by-dM
dJ=dN
bz=bz-dM
goto bS
}
p=bx
goto d
bU:dO=1
goto bV
av:f7= *_i32(a,uint32(as+j<<2))
if f7!=0{goto bW
}
av= -1
bX: *_i32(a,uint32(e)+12)=av
dQ=av^ -1
*_i32(a,uint32(e)+12)=dQ
dR=1
bA=dQ&dR|av&au
bB=j+dR
goto aw
bW:av=0
goto bX
ay:ax=0
goto az
aA:ay=0
goto aB
aC:ga= *_i32(a,uint32(ar+j<<2))
if ga!=0{goto bY
}
az= -1
bZ: *_i32(a,uint32(e)+12)=az
d1=az^ -1
*_i32(a,uint32(e)+12)=d1
bC=d1|az&K
bD=j+1
goto aD
bY:az=0
goto bZ
aF:aB=0
goto aG
aH:aC=0
goto aI
aK:ea=gd
goto aL
aM:eO=base.B2i32(l1==0)-0
goto a7
b0:aF= *(*int32)(unsafe.Add(a,_consts[127]))
gh= *_i32(a,uint32(l1)+4)
em=aF-gh
if em!=0{q=em
goto e
}
bJ=0
if aF<=bJ{q=bJ
goto e
}
en=aF<<2-4
bK=en+aD
eo=aF+1
bL=aE+en
b1:ep= *_i32(a,uint32(bL))
eq= *_i32(a,uint32(bK))
if ep==eq{goto b2
}
if uint32(eq)<uint32(ep){goto b3
}
et= -1
b4:q=et
goto e
aN:gg=int32(*_u8(a,uint32(l1)+16))
if gg&4==0{goto b0
}
goto aO
aP:k=y
goto aQ
b2:er=4
es=eo-1
if 2<=es{bK=bK-er
eo=es
bL=bL-er
goto b1
}
q=bJ
goto e
b3:et=1
goto b4
aT:gi= *_i32(a,uint32(aE+k<<2))
if gi!=0{goto b5
}
aH= -1
b6: *_i32(a,uint32(f)+12)=aH
ev=aH^ -1
*_i32(a,uint32(f)+12)=ev
ew=1
bM=ev&ew|aH&aG
bN=k+ew
goto aU
b5:aH=0
goto b6
aW:aJ=0
goto aX
aY:aK=0
goto aZ
a0:gl= *_i32(a,uint32(aD+k<<2))
if gl!=0{goto b7
}
aL= -1
b8: *_i32(a,uint32(f)+12)=aL
eG=aL^ -1
*_i32(a,uint32(f)+12)=eG
bO=eG|aL&O
bP=k+1
goto a1
b7:aL=0
goto b8
a3:aN=0
goto a4
a5:aO=0
goto a6
a8:eP=gp
goto a9
ba:ft=base.B2i32(l1==0)-0
goto bv
b9:aR= *(*int32)(unsafe.Add(a,_consts[130]))
gt= *_i32(a,uint32(l1)+4)
e1=aR-gt
if e1!=0{r=e1
goto f
}
bV=0
if aR<=bV{r=bV
goto f
}
e2=aR<<2-4
bW=e2+aP
e3=aR+1
bX=aQ+e2
ca:e4= *_i32(a,uint32(bX))
e5= *_i32(a,uint32(bW))
if e4==e5{goto cb
}
if uint32(e5)<uint32(e4){goto cc
}
e8= -1
cd:r=e8
goto f
bb:gs=int32(*_u8(a,uint32(l1)+16))
if gs&4==0{goto b9
}
goto bc
bd:l=A
goto be
cb:e6=4
e7=e3-1
if 2<=e7{bW=bW-e6
e3=e7
bX=bX-e6
goto ca
}
r=bV
goto f
cc:e8=1
goto cd
bh:gu= *_i32(a,uint32(aQ+l<<2))
if gu!=0{goto ce
}
aT= -1
cf: *_i32(a,uint32(g)+12)=aT
fa=aT^ -1
*_i32(a,uint32(g)+12)=fa
fb=1
bY=fa&fb|aT&aS
bZ=l+fb
goto bi
ce:aT=0
goto cf
bk:aV=0
goto bl
bm:aW=0
goto bn
bo:gx= *_i32(a,uint32(aP+l<<2))
if gx!=0{goto cg
}
aX= -1
ch: *_i32(a,uint32(g)+12)=aX
fl=aX^ -1
*_i32(a,uint32(g)+12)=fl
b0=fl|aX&R
b1=l+1
goto bp
cg:aX=0
goto ch
br:aZ=0
goto bs
bt:a0=0
goto bu
by:fv= *_i32(a,uint32(b)+36)
if fv!=0{goto ci
}
gF= *_i32(a,uint32(b)+24)
fw=gF-1
*_i32(a,uint32(b)+24)=fw
b3= *_i32(a,uint32(b)+32)
gG= *_i32(a,uint32(b)+20)
a1= *_i32(a,uint32(gG+fw<<2))
if uint32(b3)<=uint32(a1){goto o
}
fx= *_i32(a,uint32(b)+12)
a2=b3-a1
*_i32(a,uint32(b)+12)=fx-a2
b4=1
b5=(fx-b4)&15
if a2&b4==0{b6=a2
b7=b5
goto p
}
fy=1
fz=a2-fy
if b5!=0{b6=fz
b7=b5-fy
goto p
}
gH= *_i32(a,uint32(b)+4)
gI= *_i32(a,uint32(gH)+320)
*_i32(a,uint32(b)+4)=gI
b6=fz
b7=15
p:if b3==a1+b4{goto o
}
b8=b7
fA=b6
cj:if b8==0{goto ck
}
b9=b8-1
cl:if b9!=0{goto cm
}
gL= *_i32(a,uint32(b)+4)
gM= *_i32(a,uint32(gL)+320)
*_i32(a,uint32(b)+4)=gM
fB=15
cn:fC=fA-2
if fC!=0{b8=fB
fA=fC
goto cj
}
o: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a1
goto n
ci: *_i32(a,uint32(b)+36)=fv-1
goto n
ck:gJ= *_i32(a,uint32(b)+4)
gK= *_i32(a,uint32(gJ)+320)
*_i32(a,uint32(b)+4)=gK
b9=15
goto cl
cm:fB=b9-1
goto cn
}
func Fn17909(m*base.Module,l0 int32){a:=m.M
var d,b,e,i,j,k,c,f,l,n,g,o,p,h,q int32
if l0!=0{goto b
}
c:return
b:d= -64
d:b=l0+d
e=b+384
i=int32(*_u8(a,uint32(e)))
if i&1!=0{goto e
}
f:c=0
*_i32(a,uint32(b+256))=c
*_i32(a,uint32(e))=c
*_i32(a,uint32(b+320))=c
*_i32(a,uint32(b+128))=c
*_i32(a,uint32(b+512))= -1
*_i32(a,uint32(b+192))=c
*_i32(a,uint32(b- -64))=c
f=b+448
l= *_i32(a,uint32(f))
Fn18829(m,l,8835466,109)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(f))=0
g=b+576
o= *_i32(a,uint32(g))
Fn18829(m,o,8835466,111)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(g))=0
h=d+4
if h!=0{d=h
goto d
}
Fn18829(m,l0,9123943,207)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
e:j= *_i32(a,uint32(b+256))
Fn18829(m,j,8835466,42)
a=m.M
k=m.ExcPending
if k==0{goto f
}
a:return
}
func Fn18062(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,s,d,h,t,u,i,v,e,j,k,w,f,x,l,n int32
var y,g,o,z,p,A,q,B,C,D,E,r,c int32
b=0
s=m.G0
d=s-16
m.G0=d
*_i32(a,uint32(d)+12)=b
h= *_i32(a,uint32(l2)+8)
if h==b{goto c
}
g=h
d:if 8388607<uint32(g){c=b
goto a
}
o= *_i32(a,uint32(l2)+4)
if uint32(o-256)<4294967041{c=b
goto a
}
if l0==0{goto e
}
q=l0
f:B= *_i32(a,uint32(l2)+16)
C=Fn19229(m,q,g<<8+o,B,l1,d+12)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(d)+12)
if C!=0{goto g
}
r=0
h:c=r
a:m.G0=d+16
return c
c:t= *_i32(a,uint32(l2)+12)
if t==0{c=b
goto a
}
u= *_i32(a,uint32(l2))
i=Fn18764(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
e= *_i32(a,uint32(l2)+12)
j=58
k=Fn37989(m,e,j)
a=m.M
w=int32(*_u8(a,uint32(k)))
if w==j{goto i
}
f=0
j:if f==0{goto k
}
l=f-e
l:if i==0{c=b
goto a
}
n=Fn18769(m,i,e,l)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if n==0{c=b
goto a
}
g=n
goto d
b:return 0
i:f=k
goto j
k:x=Fn37997(m,e)
a=m.M
l=x
goto l
e:z= *_i32(a,uint32(l2))
p=Fn18739(m,z,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if p==0{c=b
goto a
}
q=p
goto f
g:r=E
goto h
}
func Fn18073(m*base.Module,l0 int32)int32{d:=m.M
var g,a,e,b,f,j,k,h,l,i,c int32
g=0
if l0==g{b=g
goto a
}
a= *(*int32)(unsafe.Add(d,uint32(l0)))
if a<=649{goto j
}
switch a-650{case 0,3:goto c
case 1,4:goto d
case 2,5:goto e
case 6,7:goto f
case 8,9:goto g
default:b=a
}
a:f=Fn19055(m,b)
d=m.M
j=m.ExcPending
if j!=0{goto h
}
if f==0{goto k
}
k= *(*int32)(unsafe.Add(d,uint32(f)+16))
h=k
l:Fn17014(m,f)
d=m.M
l=m.ExcPending
if l!=0{goto h
}
if h!=0{goto m
}
i=0
n:c=i
b:return c
g:return 61
o:if a==166{c=e
goto b
}
b=a
goto a
f:return 30
e:return 429
d:return 425
c:return 421
i:return 5
j:e=37
if a<=96{goto p
}
switch a-421{case 0:goto c
case 1,2,3,5,6,7:b=a
goto a
case 4:goto d
case 8:goto e
default:}
switch a-97{case 0:goto i
case 1:c=e
goto b
default:goto o
}
p:switch a-30{case 0:goto f
case 1,2,3,4,5,6:b=a
goto a
case 7:c=e
goto b
default:}
if a==5{goto i
}
if a!=61{b=a
goto a
}
goto g
h:return 0
k:h=0
goto l
m:i=b
goto n
}
func Fn18098(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,b,d,j,e,k,l,n,o,p,q,r,h,s,t int32
var u,f int32
var g int64
c=0
i=m.G0
b=i-48
m.G0=b
*_i32(a,uint32(b)+44)=c
g=0
*_i64(a,uint32(b)+36)=g
*_i64(a,uint32(b)+28)=g
*_i64(a,uint32(b)+20)=g
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l0
if l0==c{goto b
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto b
}
if d==0{goto e
}
j= *_i32(a,uint32(d))
e=j
f: *_i32(a,uint32(b)+16)=e
if e!=0{goto g
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133638,79,8700812)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17930(m,59,101,9333968,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=c
c:m.G0=b+48
return f
g:o= *_i32(a,uint32(l0)+20)
if o!=0{goto h
}
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133638,87,8700812)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn17930(m,59,786693,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=c
goto c
e:e= -1
goto f
a:return 0
i:t=Fn18099(m,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=base.B2i32(0<t)
goto c
h:p= *_i32(a,uint32(l0)+16)
if p!=0{goto i
}
goto d
goto d
}
func Fn18140(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ai,f,h,b,aj,F,c,i,j,k,ak,G,al,l,g,H int32
var I,J,n,K,L,o,p,N,O,q,r,P,s,t,Q,u int32
var v,R,S,T,U,V,W,X,Y,am,w,Z,aa,x,ab,y int32
var z,ac,A,B,ad,C,D,ae,af,E,an,ao,ap,aq,d,e int32
var ar,as,ag,at,au,ah int32
ai=m.G0
f=ai-16
m.G0=f
h=106
if l2<0{goto d
}
b=Fn17317(m,l1,l2,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if b==0{goto e
}
F=0
Fn18670(m,l0+8,f+12,F,F)
a=m.M
c= *_i32(a,uint32(f)+12)
if c==0{goto f
}
i=0
j= *_i32(a,uint32(c)+4)
k=j-1
ak=int32(*_u8(a,uint32(c)+16))
if ak&4!=0{goto g
}
if j==0{goto h
}
am= *_i32(a,uint32(c))
w= *_i32(a,uint32(am+k<<2))
Z=0
aa=16
x=int32(uint32(w)>>(uint(aa)%32))
if x!=0{goto i
}
ab=Z
j:if x!=0{goto k
}
y=w
l:z=int32(uint32(y)>>8)
if z!=0{goto m
}
ac=0
n:if z!=0{goto o
}
A=y
p:B=int32(uint32(A)>>4)
if B!=0{goto q
}
ad=0
r:if B!=0{goto s
}
C=A
t:D=int32(uint32(C)>>2)
if D!=0{goto u
}
ae=0
v:if D!=0{goto w
}
af=C
x:E=k<<5|base.B2i32(w!=Z)|ab|ac|ad|ae+base.B2i32(1<uint32(af))
c:if uint32(E+14)<15{goto y
}
an=Fn18136(m,l0,b,f+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto z
}
ap=Fn18156(m,l0,b,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==1{ah=1
goto A
}
d=b
e=h
b:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9118804,413,8414164)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ag=0
Fn17930(m,5,e,ag,ag)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17307(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
ah=0
A:m.G0=f+16
return ah
d:d=0
e=h
goto b
a:return 0
e:d=0
e=h
goto b
f:d=b
e=107
goto b
g:G= *_i32(a,uint32(c)+8)
if 0<G{goto B
}
X=i
C:if j!=0{goto D
}
Y=0
E:E=Y
goto c
B:al= *_i32(a,uint32(c))
l=al
g=k
H=i
I=G
J=i
F:if g!=0{goto G
}
n= -1
H:K=0
L=16
o= *_i32(a,uint32(l))
p=int32(uint32(o)>>(uint(L)%32))
if p!=0{goto I
}
N=K
J:O=0
if p!=0{goto K
}
q=o
L:r=int32(uint32(q)>>8)
if r!=0{goto M
}
P=O
N:if r!=0{goto O
}
s=q
P:t=int32(uint32(s)>>4)
if t!=0{goto Q
}
Q=0
R:if t!=0{goto S
}
u=s
T:v=int32(uint32(u)>>2)
if v!=0{goto U
}
R=0
V:if v!=0{goto W
}
S=u
X:if g!=0{goto Y
}
T=N|base.B2i32(o!=O)|P|Q|R+base.B2i32(1<uint32(S))
Z:U=(n^-1)&32+H+T
V=1
W=I-V
if W!=0{l=l+4
g=g-V
H=U
I=W
J=n
goto F
}
X=U
goto C
G:n=J
goto H
I:N=L
goto J
K:q=p
goto L
M:P=8
goto N
O:s=r
goto P
Q:Q=4
goto R
S:u=t
goto T
U:R=2
goto V
W:S=v
goto X
Y:T=K
goto Z
D:Y=X
goto E
h:E=0
goto c
i:ab=aa
goto j
k:y=x
goto l
m:ac=8
goto n
o:A=z
goto p
q:ad=4
goto r
s:C=B
goto t
u:ae=2
goto v
w:af=D
goto x
y:d=b
e=107
goto b
z:d=b
e=102
goto b
}
func Fn18184(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,k,l,c,n,o,p,d,e,q,f,g,r,s int32
var h,t,u,v int32
i= *_i32(a,uint32(l0)+100)
if i!=27910664{goto d
}
j= *_i32(a,uint32(l0)+96)
b=Fn18146(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto d
}
l= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+64)=l
if l1&4!=0{goto f
}
s= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+76)=s
if l1&3!=0{goto b
}
c:h=88
t=Fn18787(m,6,b+h,l0+h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
return b
d:return 0
a:return 0
b:Fn18147(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
f:c=8
n=Fn18677(m,b+c,l0+c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+76)=p
if l1&2==0{goto e
}
d= *_i32(a,uint32(l0)+68)
if d==0{goto e
}
e=Fn17311(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+68)=e
if e==0{goto b
}
e:if l1&1==0{goto c
}
f= *_i32(a,uint32(l0)+72)
if f==0{goto c
}
g=Fn17311(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+72)=g
if g==0{goto b
}
goto c
goto c
}
func Fn18347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,h,c,e,i,j,k,f,l,n,o,p,q,r,s,t int32
var u,g,v,w,d int32
b=0
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+8)=b
if l0==b{d=b
goto a
}
if l1|l2==0{d=b
goto a
}
if l2==0{goto c
}
if l3==0{goto c
}
e=l0+68
i= *_i32(a,uint32(l0)+72)
j=Fn18914(m,l2,e,i,c+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{d=b
goto a
}
f= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(l0)+72)
if f==l{goto c
}
n= *_i32(a,uint32(e))
Fn18836(m,n,f,9132372,79)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(e))=0
d=b
a:m.G0=c+16
return d
c: *_i32(a,uint32(c)+4)=l0+9
if l1!=0{goto d
}
t=Fn18346(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{d=b
goto a
}
e:g=1
v=int32(*_u8(a,uint32(l0)+8))
w=v|g
*_u8(a,uint32(l0)+8)=uint8(w)
d=g
goto a
b:return 0
d:p=Fn18914(m,l1,c+4,57,c+8)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{d=b
goto a
}
r= *_i32(a,uint32(c)+8)
s= *_i32(a,uint32(l0)+72)
if r==s{goto e
}
d=b
goto a
}
func Fn18401(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,b,n,o,d,p,e,c,q,r,s,t,f,u int32
var v,w,x,y,g,z,A,h,i,B int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
if l0!=0{goto d
}
h=0
e:i=h
f:B=m.G0
m.G0=B+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:b=Fn18827(m,8,9134067,31)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto g
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9134067,35,8436536)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
Fn17930(m,6,524294,g,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h:Fn18829(m,b,9134067,38)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
goto f
b: *_i32(a,uint32(b))=l0
h=b
goto e
a:return 0
g:o= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0))
if d==0{goto i
}
p= *_i32(a,uint32(d)+108)
e=p
j:c=m.T0[o].(func(*base.Module,int32)int32)(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{goto k
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9134067,35,8436536)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,6,524294,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+28)
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:e=0
goto j
k:r= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=r+1
goto b
goto b
}
func Fn18886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,f,g,d,h,b,i,e,j,k,l,n,o int32
c=0
if l0==c{goto b
}
if l1==0{goto b
}
if l2!=0{goto c
}
if l3==0{goto c
}
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9132556,369,8846956)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,15,786690,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
c:b=Fn18827(m,40,9132556,55)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=l1
e=int32(uint32(l3+7)>>3)
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+16)=e
j= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=j+e
k= *_i32(a,uint32(l0)+8)
l=Fn19448(m,k,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{goto e
}
*_i32(a,uint32(b)+24)=l2
return 1
a:return 0
d:return 0
e:Fn18829(m,b,9132556,68)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
}
func Fn18905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,k,c,l,d,e,b,n,f,g,o,p,h,q int32
i=int32(*_i8(a,uint32(l2+l3-1)))
if i<0{goto d
}
if uint32(l3)<uint32(l1){goto e
}
if l1==l3{goto b
}
e=l3-l1
b=l1+l2
f:n=int32(*_u8(a,uint32(b)))
if n==0{goto g
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn17930(m,15,126,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123201,185,9056767)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,15,125,c,c)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
c:return 1
e:d=l1-l3
if d!=0{goto h
}
i:if l3==0{goto c
}
base.MemoryCopy(m,l0,l2,l3)
return 1
h:base.MemoryFill(m,l0+l3,int32(0),d)
goto i
b:if l1==0{goto c
}
base.MemoryCopy(m,l0,l2,l1)
goto c
g:f=1
g=e-f
if g!=0{e=g
b=b+f
goto f
}
goto b
goto b
}
func Fn19193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,k,b,e,l,h,n,i,c,o,p,q,r,j,s,t int32
var f,u,v,w,x,y,z,A,B,C,D,d int32
g=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=g
e= *_i32(a,uint32(l2)+20)
if e==g{goto c
}
l= *_i32(a,uint32(e))
h=l
d:if e==0{goto e
}
n= *_i32(a,uint32(e)+4)
i=n
f:c=Fn18623(m,h,l3,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto g
}
p=Fn17954(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{goto h
}
j= *_i32(a,uint32(l2)+12)
s= *_i32(a,uint32(j)+8)
t= *_i32(a,uint32(j))
f=Fn17956(m,c,b+12,b+8,l4,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<f{goto i
}
Fn18622(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f!=0{d=f
goto b
}
C= *_i32(a,uint32(b)+12)
Fn18829(m,C,9122206,214)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
b:m.G0=b+16
return d
c:h=0
goto d
e:i=0
goto f
a:return 0
g:d= -1
goto b
h:Fn18622(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= -1
goto b
i:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
Fn18831(m,v,w,9122206,207)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=y
z= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=z
Fn18622(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=1
goto b
}
func Fn19225(m*base.Module,l0 int64,l1 int32,l2 int32){a:=m.M
var x,y,z,l,A,g,h,i,j,b,e,B,C,D,c,E int32
var F,d,f,G,n,o,p,q,r,H,I,J,K,L,k,s int32
var t,u,v,N,w,O,P,Q,R,S,T int32
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
m.G0=z-32
l= *_i32(a,uint32(l1)+4)
if l==0{goto f
}
A= *_i32(a,uint32(l))
g=A
g:if g<=0{goto d
}
h=g+1
i=0
h:j= *_i32(a,uint32(l1)+4)
b=h-2
e=0
if j==e{c=e
goto b
}
if b<0{c=e
goto b
}
B= *_i32(a,uint32(j))
if B<=b{c=e
goto b
}
C= *_i32(a,uint32(j)+4)
D= *_i32(a,uint32(C+b<<2))
c=D
b:E= *_i32(a,uint32(c))
F= *_i32(a,uint32(l2)+4)
if E==F{goto i
}
k=i
j:s=1
t=h-s
if uint32(s)<uint32(t){h=t
i=k
goto h
}
if k<=0{goto d
}
u= *_i32(a,uint32(l2))
v= *_i32(a,uint32(l1)+8)
if v==0{goto k
}
N= *_i32(a,uint32(v)+52)
w=N
l:O= *_i32(a,uint32(u)+8)
*_i32(a,uint32(u)+8)=O-w
P= *_i32(a,uint32(l1)+8)
Fn18717(m,P,11825)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1)+8)
Fn18713(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:T=m.G0
m.G0=T+32
return
e:base.Wasm_trap_unreachable()
for{}
f:g= -1
goto g
i:d= *_i32(a,uint32(l1)+4)
if d==0{goto c
}
if b<0{goto c
}
f= *_i32(a,uint32(d))
if f<=b{goto c
}
G= *_i32(a,uint32(d)+4)
n=G+b<<2
if f-1!=b{goto m
}
q=f
r=b
n: *_i32(a,uint32(d))=r
H= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(H!=0)|base.B2i32(q<3)
c:I= *_i32(a,uint32(c)+8)
J= *_i32(a,uint32(c)+16)
m.T0[J].(func(*base.Module,int32))(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,c,9118368,224)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
k=i+1
goto j
m:o=(f+(b^ -1))<<2
if o!=0{goto o
}
p:p= *_i32(a,uint32(d))
q=p
r=p-1
goto n
o:base.MemoryCopy(m,n,n+4,o)
goto p
a:return
k:w=0
goto l
}
func Fn19302(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,o,c,p,q,d,g,f,h,r,s,i,j,a int32
var k,t,l,u,n int64
e=0
o=m.G0
c=o-16
m.G0=c
switch l1{case 0:goto c
case 1:a=e
goto a
default:}
p=Fn19282(m,l0,c+12,4,0)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
if p<=0{goto d
}
k=base.I64_extend_i32_u(l1)
t=int64(*(*uint32)(unsafe.Add(b,uint32(c)+12)))
l=k*t
d=base.I32_wrap_i64(int64(uint64(l)>>32))
g=base.I32_wrap_i64(l)
if uint32(g)<=uint32(0-l1){a=d
goto a
}
f=g
h=10
e:r=Fn19282(m,l0,c+12,4,0)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<=0{goto f
}
u=int64(*(*uint32)(unsafe.Add(b,uint32(c)+12)))
n=u*k
i=f+base.I32_wrap_i64(int64(uint64(n)>>32))
if uint32(i)<uint32(f){goto g
}
if i!= -1{a=d
goto a
}
j=h-1
if j!=0{f=base.I32_wrap_i64(n)
h=j
goto e
}
a=d
a:m.G0=c+16
return a
c: *(*int32)(unsafe.Add(b,uint32(l2)))=0
a=e
goto a
b:return 0
d: *(*int32)(unsafe.Add(b,uint32(l2)))=1
a=e
goto a
f: *(*int32)(unsafe.Add(b,uint32(l2)))=1
a=0
goto a
g:a=d+1
goto a
}
func Fn19520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,t,b,h,l,u,d,i,n,c,o,p,q,j,r,v int32
var w,x,k,e,s,y,z,f int32
g=0
t=m.G0
b=t-80
m.G0=b
if l1==g{goto b
}
h=1
l= *_i32(a,uint32(l1))
if l<=0{f=h
goto a
}
u= *_i32(a,uint32(l1)+8)
d=g
i=g
n=l
e:c=int32(*_i8(a,uint32(i+u)))
if c==127{j=46
goto c
}
if 31<c{j=c
goto c
}
o=10
if c==o{goto f
}
p=46
g:if c==13{goto h
}
q=p
i:j=q
c: *_u8(a,uint32(d+b))=uint8(j)
r=d+1
if d<79{goto j
}
v=Fn17210(m,l0,b,r)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
if v<=0{goto b
}
x= *_i32(a,uint32(l1))
k=x
e=0
k:s=i+1
if s<k{d=e
i=s
n=k
goto e
}
if e<=0{f=h
goto a
}
y=Fn17210(m,l0,b,e)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
if 0<y{f=h
goto a
}
b:f=0
a:m.G0=b+80
return f
f:p=o
goto g
h:q=13
goto i
j:k=n
e=r
goto k
d:return 0
}
func Fn19729(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,j,g,k,d,h,e,i,l,f,n,o,b int32
a= *(*int32)(unsafe.Add(c,uint32(l1)+132))
if a&4==0{goto d
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+140)))
if j&17==0{return 0
}
d:if l2!=0{goto e
}
if a&8==0{goto b
}
l=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+144)))
if l&64!=0{goto b
}
return 0
a:return b
e:g=a&2
if g==0{goto f
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if k&4==0{return 0
}
f:d=1
if a&d!=0{goto g
}
h=8256
if a&h==h{b=d
goto a
}
if g!=0{b=d
goto a
}
e=0
if a&8==e{b=e
goto a
}
i= *(*int32)(unsafe.Add(c,uint32(l1)+144))
if i&7==0{b=e
goto a
}
return int32(uint32(i)>>2)&1
g:return int32(uint32(a)>>4)&1
b:if a&2!=0{goto h
}
c:b=1
goto a
h:f=0
n=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if n&168==f{b=f
goto a
}
o=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if o&32==0{b=f
goto a
}
goto c
goto c
}
func Fn19731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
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
if s&32!=0{d=e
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
func Fn20063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,v,w,d,h,x,i,y,l,n,z,o,e,c,A,B int32
var C,D,E,F,p,f,g,j,G,k,H,q,r,I,s,J int32
var K,L,N,O,P,Q,R,b,t,S int32
u=m.G0
v=m.G4
if u-v<65536{goto c
}
w=m.G0
m.G0=w-32
d=l1
h=9237189
d:x=int32(*_i8(a,uint32(d)))
i=Fn18778(m,x)
a=m.M
y=int32(*_i8(a,uint32(h)))
l=Fn18778(m,y)
a=m.M
if i!=l{o=l
goto e
}
n=1
z=int32(*_u8(a,uint32(d)))
if z!=0{d=d+n
h=h+n
goto d
}
o=i
e:if i-o==0{goto f
}
f=0
g=l1
j=9283068
g:G=int32(*_i8(a,uint32(g)))
k=Fn18778(m,G)
a=m.M
H=int32(*_i8(a,uint32(j)))
q=Fn18778(m,H)
a=m.M
if k!=q{s=q
goto h
}
r=1
I=int32(*_u8(a,uint32(g)))
if I!=0{g=g+r
j=j+r
goto g
}
s=k
h:if k-s!=0{b=f
goto a
}
J=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,24389104,l3)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{b=f
goto a
}
L=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,24389304,l3)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{b=f
goto a
}
O=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,24389504,l3)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O==0{b=f
goto a
}
Q=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,24389704,l3)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
b=base.B2i32(Q!=0)
a:t=b
i:S=m.G0
m.G0=S+32
return t
c:base.Wasm_trap_unreachable()
for{}
f:e=0
c=e
j:A=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,c+24381856,l3)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A==0{b=e
goto a
}
C=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,c+24382076,l3)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==0{b=e
goto a
}
E=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,c+24382296,l3)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{b=e
goto a
}
p=c+660
if p!=5940{c=p
goto j
}
t=1
goto i
b:return 0
}
func Fn20506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aA,f,aB,d,n,o,p,G,aC,q,b,aD,H,I,J,K int32
var L,N,O,P,Q,R,S,T,r,s,U,g,t,V,W,X int32
var Y,u,v,w,aE,aF,aG,h,Z,aa,i,ab,ac,ad,ae,af int32
var j,e,ag,aH,x,c,aI,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,y,z,au,k,A,av,aw,ax,ay,B,C,D int32
var aJ,aK,aL,l,E,az,F,aM int32
aA=m.G0
f=aA-16
m.G0=f
aB= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=aB
if 1073741824<=uint32(l3){d=l0+32
n=l1
o=l2
p=l3
for{G=f+12
aC=m.G0
q=16
b=aC-q
m.G0=b
aD= *_i32(a,uint32(G))
H=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(b)+15)=uint8(H)
I=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(b)+14)=uint8(I)
J=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(b)+13)=uint8(J)
K=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(b)+12)=uint8(K)
L=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(b)+11)=uint8(L)
N=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(b)+10)=uint8(N)
O=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(b)+9)=uint8(O)
P=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b)+8)=uint8(P)
Q=8
R=24
S=K|J<<(uint(Q)%32)|I<<(uint(q)%32)|H<<(uint(R)%32)
*_i32(a,uint32(b)+4)=S
T=P|O<<(uint(Q)%32)|N<<(uint(q)%32)|L<<(uint(R)%32)
*_i32(a,uint32(b))=T
r=o
s=n
U=1073741824
g=aD&7
t=0
V=S
W=T
for{if g==0{Fn20499(m,b,l0+128,l0+256,l0+384)
a=m.M
X= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=X
Y= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=Y
u=t+1
v=X
w=Y
}else{u=t
v=V
w=W
}
aE=int32(*_u8(a,uint32(b+8+g)))
aF=int32(*_u8(a,uint32(r)))
aG=aE^aF
*_u8(a,uint32(s))=uint8(aG)
h=1
Z=(g+h)&7
aa=U-h
if aa!=0{r=r+h
s=s+h
U=aa
g=Z
t=u
V=v
W=w
continue
}
break
break
}
if u==0{}else{*_i32(a,uint32(d)+4)=v
*_i32(a,uint32(d))=w
}
*_i32(a,uint32(G))=Z
m.G0=b+16
i=1073741824
ab=n+i
ac=o+i
ad=p-i
if p<i{n=ab
o=ac
p=ad
continue
}
break
break
}
ae=ab
af=ac
j=ad
}else{ae=l1
af=l2
j=l3
}
if j!=0{e=l0+32
ag=f+12
aH=m.G0
x=16
c=aH-x
m.G0=c
aI= *_i32(a,uint32(ag))
ah=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+15)=uint8(ah)
ai=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(c)+14)=uint8(ai)
aj=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(c)+13)=uint8(aj)
ak=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(c)+12)=uint8(ak)
al=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(c)+11)=uint8(al)
am=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+10)=uint8(am)
an=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(c)+9)=uint8(an)
ao=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(c)+8)=uint8(ao)
ap=8
aq=24
ar=ak|aj<<(uint(ap)%32)|ai<<(uint(x)%32)|ah<<(uint(aq)%32)
*_i32(a,uint32(c)+4)=ar
as=ao|an<<(uint(ap)%32)|am<<(uint(x)%32)|al<<(uint(aq)%32)
*_i32(a,uint32(c))=as
at=aI&7
if j==0{F=at
}else{y=af
z=ae
au=j
k=at
A=0
av=ar
aw=as
for{if k==0{Fn20499(m,c,l0+128,l0+256,l0+384)
a=m.M
ax= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=ax
ay= *_i32(a,uint32(c))
*_i32(a,uint32(c)+8)=ay
B=A+1
C=ax
D=ay
}else{B=A
C=av
D=aw
}
aJ=int32(*_u8(a,uint32(c+8+k)))
aK=int32(*_u8(a,uint32(y)))
aL=aJ^aK
*_u8(a,uint32(z))=uint8(aL)
l=1
E=(k+l)&7
az=au-l
if az!=0{y=y+l
z=z+l
au=az
k=E
A=B
av=C
aw=D
continue
}
break
break
}
if B==0{F=E
}else{*_i32(a,uint32(e)+4)=C
*_i32(a,uint32(e))=D
F=E
}
}
*_i32(a,uint32(ag))=F
m.G0=c+16
}else{}
aM= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+108)=aM
m.G0=f+16
return 1
}
func Fn20508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,l,b,n,f,d,h,o,g,i,p,c,q,j,r,s int32
var t,k int32
e=0
l=m.G0
b=l-16
m.G0=b
*_u8(a,uint32(b)+14)=uint8(e)
n=int32(*_i8(a,uint32(l0)+80))
if n<e{f=l3
}else{f=l3<<3
}
if f!=0{d=e
for{h=int32(uint32(d)>>3)
o=int32(*_u8(a,uint32(l2+h)))
g=d&7
i=128
p=o<<(uint(g)%32)&i
*_u8(a,uint32(b)+15)=uint8(p)
c=1
q=int32(*_u8(a,uint32(l0)+80))
Fn20505(m,b+15,b+14,c,c,l0+128,l0+256,l0+384,l0+32,int32(uint32(q)>>(uint(c)%32))&c)
a=m.M
j=l1+h
r=int32(*_u8(a,uint32(j)))
s=int32(*_u8(a,uint32(b)+14))
t=r&(int32(-129)>>(uint(g)%32))|int32(uint32(s&i)>>(uint(g)%32))
*_u8(a,uint32(j))=uint8(t)
k=d+c
if f!=k{d=k
continue
}
break
break
}
}else{}
m.G0=b+16
return 1
}
func Fn20611(m*base.Module,l0 int32)int32{a:=m.M
var f,b,j,c,k,l,n,d,o,e,p,q,r,s,g,h int32
var t,i,u,v,w,x,y int32
f=0
b=Fn18826(m,556,9119859,234)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto d
}
i=f
e:return i
b:Fn18829(m,0,9119859,225)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17981(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+8)
Fn17985(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18831(m,b,556,9119859,228)
a=m.M
y=m.ExcPending
if y==0{return 0
}
a:return 0
d:base.MemoryCopy(m,b,l0,int32(556))
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
c= *_i32(a,uint32(l0)+12)
if c!=0{goto f
}
d=f
g: *_i32(a,uint32(b)+12)=d
o= *_i32(a,uint32(l0)+8)
if o!=0{goto h
}
i:g= *_i32(a,uint32(l0)+4)
if g!=0{goto j
}
c:i=b
goto e
f:k= *_i32(a,uint32(c)+16)
if k==0{goto k
}
l:n= *_i32(a,uint32(l0)+12)
d=n
goto g
k:l= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=l+1
goto l
h:e=Fn17984(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{goto b
}
q= *_i32(a,uint32(l0)+8)
r=Fn17999(m,e,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
goto i
j:h=Fn18840(m,g,9119859,254)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=h
if h==0{goto b
}
goto c
goto c
}
func Fn20662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,l,b,n,o,p,q,r,s,c,g,i,t,u,f,v int32
var w,h,j,k,x,y,d,z int32
e=0
l=m.G0
b=l-144
m.G0=b
n=Fn17987(m,l0,l1,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=1{d=e
goto b
}
p=Fn17992(m,l0,l3,66)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=1{d=e
goto b
}
r=Fn17997(m,l0,b,136)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=1{d=e
goto b
}
c=0
g=e
c:i=int32(*_u8(a,uint32(g+b)))
t=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,i&15,l4+c<<2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto d
}
f=c
e:v=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,int32(uint32(i)>>4),l4+f<<2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto f
}
h=f
g:j=g+1
if j!=136{c=h
g=j
goto c
}
k=0
x=Fn17997(m,l0,b,136)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{c=h
g=k
goto c
}
d=k
b:Fn18832(m,b,136)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+144
return d
}
a:return 0
d:if!(254<c){f=c+1
goto e
}
d=1
goto b
f:if!(254<f){h=f+1
goto g
}
d=1
goto b
}
func Fn20670(m*base.Module,l0 int32){a:=m.M
var c,d,g,h,i,j,k,l,n,o,e,p,q,r,f,s int32
var b int64
c= *_i32(a,uint32(l0)+184)
if c!=0{goto c
}
d:j= *_i32(a,uint32(l0)+160)
Fn18829(m,j,8835436,53)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(l0)+160)=0
Fn18832(m,l0+112,32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+144)
Fn18829(m,n,9118877,167)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
e= *_i32(a,uint32(l0)+148)
if e!=0{goto e
}
f: *_i32(a,uint32(l0)+148)=0
f= *_i32(a,uint32(l0)+152)
if f!=0{goto g
}
b: *_i32(a,uint32(l0)+152)=0
return
c:d= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(d)+28)
h= *_i32(a,uint32(d)+24)
Fn18836(m,c,g<<10+h<<11,8835436,60)
a=m.M
i=m.ExcPending
if i==0{b=0
*_i64(a,uint32(l0)+184)=b
*_i64(a,uint32(l0)+176)=b
*_i64(a,uint32(l0)+168)=b
goto d
}
a:return
e:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+48)
Fn18836(m,e,q,9118877,170)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto f
g:Fn18836(m,f,32,9118877,173)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn20687(m*base.Module,l0 int32)int32{a:=m.M
var e,b,k,c,l,n,f,g,o,d,p,q,r,s,h,i int32
var t,j,u,v,w,x,y int32
e=0
b=Fn18826(m,360,9119672,92)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto d
}
j=e
e:return j
b:Fn18829(m,0,9119672,83)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17981(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+8)
Fn17985(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18831(m,b,360,9119672,86)
a=m.M
y=m.ExcPending
if y==0{return 0
}
a:return 0
d:base.MemoryCopy(m,b,l0,int32(360))
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
c= *_i32(a,uint32(l0)+12)
if c!=0{goto f
}
g=e
g:o= *_i32(a,uint32(l0)+8)
if o!=0{goto h
}
i:h= *_i32(a,uint32(l0)+4)
if h!=0{goto j
}
c:j=b
goto e
f:l= *_i32(a,uint32(c)+16)
if l==0{goto k
}
l:f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=f
g=f
goto g
k:n= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=n+1
goto l
h:d=Fn17984(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto b
}
q= *_i32(a,uint32(l0)+8)
r=Fn17999(m,d,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
goto i
j:i=Fn18840(m,h,9119672,112)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=i
if i==0{goto b
}
goto c
goto c
}
func Fn20700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,i,d,f,e,g,j,k,l,n,o,p,h int32
var q int64
if 20<=uint32(l3){goto a
}
h=0
b:return h
a:b=l0+28
c= *_i32(a,uint32(l0)+92)
i=128
*_u8(a,uint32(b+c))=uint8(i)
d=c+1
if uint32(d)<57{goto c
}
f=63-c
if f!=0{goto d
}
e:Fn20698(m,l0,b,1)
a=m.M
e=0
f:g=56-e
if g!=0{goto g
}
h:q= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l0)+84)=q
Fn20698(m,l0,b,1)
a=m.M
*_i32(a,uint32(l0)+92)=0
Fn18832(m,b,64)
a=m.M
j=m.ExcPending
if j!=0{goto i
}
k= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=k
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=l
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=n
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=o
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=p
*_i32(a,uint32(l2))=20
h=1
goto b
c:e=d
goto f
d:base.MemoryFill(m,b+d,int32(0),f)
goto e
g:base.MemoryFill(m,e+b,int32(0),g)
goto h
i:return 0
}
func Fn20756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
var e,f,g,h,i,j,k,l,n,o int64
if l1==0{goto d
}
if l2==0{goto b
}
b= *_i32(a,uint32(l2))
if 224<=uint32(b){goto b
}
return 0
c:return 1
a: *_i32(a,uint32(l2))=224
goto c
d:if l2!=0{goto a
}
return 0
b: *_i64(a,uint32(l1))=3564091342038583379
c= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(l1)+8)=c
d= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l1)+12)=d
e= *_i64(a,uint32(l0))
*_i64(a,uint32(l1)+16)=e
f= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+24)=f
g= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+32)=g
h= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1)+40)=h
i= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+48)=i
j= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+56)=j
k= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+64)=k
l= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+72)=l
n= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l1)+80)=n
o= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l1)+88)=o
base.MemoryCopy(m,l1+96,l0+80,int32(128))
if l2==0{goto c
}
goto a
goto a
}
func Fn21093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var h,i,j,k,l,e,n,o,p,f,q,b,r,s,t,u int32
var v,c,w,x,y,z,g,A,d,B int32
_=w
h=m.G0
i=m.G4
if h-i<65536{goto f
}
j=m.G0
m.G0=j-32
if l2==0{goto g
}
if l6==0{goto b
}
if l5!=0{goto h
}
i:f=0
q= *_i32(a,uint32(l0))
b=Fn20062(m,q,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{c=f
goto c
}
if l7!=0{goto j
}
d:u=m.T0[l6].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,l2,l3,l4,l9,l10,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
c:w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=c
e:B=m.G0
m.G0=B+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,786690,e,e)
a=m.M
n=m.ExcPending
if n==0{d=0
goto e
}
a:return 0
b:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
goto e
h:o=m.T0[l5].(func(*base.Module,int32,int32)int32)(m,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
goto i
j:s=Fn18940(m,l0+16,l7,l8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{c=f
goto c
}
goto d
goto d
}
func Fn21322(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,c,D,E,F,G,H,I,J,i,d,K,j,v,k,L int32
var e,w,l,n,o,x,b,f,g,y,z,p,q,A,N,h int32
var r,O,P,Q,R,S,T,U,B int32
var s,t,u,V,W,X,Y int64
C=m.G0
c=C-32
m.G0=c
D= *_i32(a,uint32(l0)+32)
if D==0{goto e
}
J= *_i32(a,uint32(l0))
i= *_i32(a,uint32(J)+12)
d=Fn18826(m,i,9123640,421)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1))=d
if d==0{goto b
}
j=0
v= *_i32(a,uint32(l0)+32)
if v==j{r=j
goto c
}
k= *_i32(a,uint32(l0))
L= *_i32(a,uint32(k)+12)
if i!=L{r=j
goto c
}
e= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(k)+40)
if 0<w{goto f
}
g:N= *_i32(a,uint32(k)+24)
h=d+N
V= *_i64(a,uint32(e)+24)
*_i64(a,uint32(h)+24)=V
W= *_i64(a,uint32(e)+16)
*_i64(a,uint32(h)+16)=W
X= *_i64(a,uint32(e)+8)
*_i64(a,uint32(h)+8)=X
Y= *_i64(a,uint32(e))
*_i64(a,uint32(h))=Y
r=1
c:if r!=0{B=i
goto h
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9123640,424,8413107)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q))
*_i32(a,uint32(c)+16)=R
Fn17930(m,59,786691,8416601,c+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l1))
Fn18829(m,T,9123640,427)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:B=0
h:m.G0=c+32
return B
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9123640,413,8413107)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G))
*_i32(a,uint32(c))=H
Fn17930(m,57,220,8954404,c)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return 0
f:l=v
n=w
o=d
i:x=0
b=x
s=0
f=o
g=x
j:y=b+12
t=int64(*_u16(a,uint32(l+g)))
if b<=51{goto k
}
*_i64(a,uint32(f))=t<<(uint(base.I64_extend_i32_u(b))%64)|s
z=f+8
if y==64{goto l
}
u=int64(uint64(t)>>(uint(base.I64_extend_i32_u(64-b))%64))
p=z
q=b-52
d:if uint32(g)<510{b=q
s=u
f=p
g=g+2
goto j
}
A=1
if A<n{l=l+512
n=n-A
o=o+384
goto i
}
goto g
k:u=t<<(uint(base.I64_extend_i32_u(b))%64)|s
p=f
q=y
goto d
l:u=0
p=z
q=0
goto d
}
func Fn21752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,p,d,i,e,j,g,h,q,b,k,l,n,o,r,s int32
var t,u,v,w,x,y,c int32
f=0
p=m.G0
d=p-16
m.G0=d
if l0==f{goto d
}
if l1==0{goto c
}
i= *_i32(a,uint32(l1))
if i==0{goto c
}
e=l1
j=f
g=i
h=f
e:q=Fn37990(m,8414207,g)
a=m.M
if q!=0{goto f
}
if h!=0{goto g
}
b=e
k=e
h:l=e+20
n= *_i32(a,uint32(l))
if n!=0{e=l
j=b
g=n
h=k
goto e
}
if b==0{goto c
}
o=0
r= *_i32(a,uint32(b)+4)
if r!=5{c=o
goto a
}
s= *_i32(a,uint32(b)+8)
t= *_i32(a,uint32(b)+12)
u=Fn18140(m,l0,s,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{c=o
goto a
}
c:c=1
a:m.G0=d+16
return c
d:c=0
goto a
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
Fn17929(m,9109830,353,8675992)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(d))=g
Fn17930(m,57,252,9040380,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=0
goto a
f:b=j
k=h
goto h
b:return 0
}
func Fn22093(m*base.Module,l0 int32)int32{a:=m.M
var o,b,p,q,r,s,t,f,g,c,h,u,v,i,w,j int32
var x,y,z,A,B,C,D,E,F,d,e,G,k,l,n int32
o= *_i32(a,uint32(l0))
b=Fn22094(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto b
}
n=0
c:return n
a:return 0
b:q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(l0)+4)
s=Fn18000(m,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto d
}
e:x= *_i32(a,uint32(b)+4)
Fn17985(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn20067(m,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+20)
Fn18832(m,b+32,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+24)
Fn18832(m,b+704,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9119955,155)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
f:F= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=F
d= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=d
e= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=e
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=G
if d!=0{goto g
}
h:if e!=0{goto i
}
j:n=b
goto c
d:f=8
g=b+f
c=l0+f
h= *_i32(a,uint32(c)+4)
if h!=0{goto k
}
i=0
l: *_i32(a,uint32(g)+4)=i
w= *_i32(a,uint32(c))
*_i32(a,uint32(g))=w
j=1
m:if j!=0{goto f
}
goto e
k:u=Fn17989(m,h)
a=m.M
if u!=0{v= *_i32(a,uint32(c)+4)
i=v
goto l
}
j=0
goto m
g:k=32
base.MemoryCopy(m,b+k,l0+k,d)
goto h
i:l=704
base.MemoryCopy(m,b+l,l0+l,e)
goto j
}
func Fn22400(m*base.Module,l0 int32)int32{a:=m.M
var e,b,o,f,p,g,c,q,h,d,r,s,i,j,k,t int32
var l,n,u,v,w,x,y,z int32
e=0
b=Fn18827(m,16,9129874,212)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto e
}
l=e
f:return l
b:Fn18829(m,n,9129874,198)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
Fn18459(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+8)
Fn21866(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18829(m,b,9129874,201)
a=m.M
z=m.ExcPending
if z==0{return 0
}
a:return 0
e:f=0
*_i32(a,uint32(b)+12)=f
*_i64(a,uint32(b)+4)=0
p= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=p
g= *_i32(a,uint32(l0)+4)
if g==f{h=e
goto c
}
c=Fn18840(m,g,9129874,221)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{h=c
goto c
}
n=0
goto b
c:d= *_i32(a,uint32(l0)+8)
if d!=0{goto g
}
i=0
h: *_i32(a,uint32(b)+8)=i
j= *_i32(a,uint32(l0)+12)
if j!=0{goto i
}
d:l=b
goto f
g:r= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=r+1
s= *_i32(a,uint32(l0)+8)
i=s
goto h
i:k=Fn18460(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=k
if k==0{n=h
goto b
}
goto d
goto d
}
func Fn22436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,d,h,i,e,j,k,l,n,f,o,p,g,q,r,s int32
var t,u,v,w,x,c int32
b=0
if l0==b{c=b
goto b
}
d=int32(*_u8(a,uint32(l0)+16))
if d&32==0{goto c
}
k= *_i32(a,uint32(l0)+12)
if k==16384{goto d
}
w=Fn22438(m,l0,l1,l2,l3,l4,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
b:return c
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9129927,903,8750520)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=0
Fn17930(m,57,239,e,e)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
d:if l1==0{goto e
}
f= *_i32(a,uint32(l0)+24)
if f==0{c=b
goto b
}
if d&8==0{goto f
}
r=d&223
*_u8(a,uint32(l0)+16)=uint8(r)
s=Fn17992(m,f,l4,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{c=b
goto b
}
u=Fn22437(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
e:l=Fn22437(m,l0,0,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9129927,847,8895945)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,57,240,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
}
func Fn22610(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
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
return
}
func Fn22669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,t,c,h,d,e,f,b,u,i,j,k,l,n,o int32
var g,v,p,w,q,x int32
r=m.G0
s=m.G4
if r-s<65536{goto a
}
t=m.G0
m.G0=t-32
c=l0+128
h= *_i32(a,uint32(l0)+256)
if h==0{goto b
}
m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32))(m,l2,l1,l3,c,l0+32)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
q=1
d:x=m.G0
m.G0=x+32
return q
a:base.Wasm_trap_unreachable()
for{}
b:if 1073741824<=uint32(l3){goto e
}
n=l1
o=l2
g=l3
f:if g!=0{goto g
}
h:q=1
goto d
e:d=l1
e=l2
f=l3
i:b=1073741824
u=int32(*_u8(a,uint32(l0)+80))
i=1
Fn20501(m,e,d,b,c,l0+32,int32(uint32(u)>>(uint(i)%32))&i)
a=m.M
j=d+b
k=e+b
l=f-b
if f<b{d=j
e=k
f=l
goto i
}
n=j
o=k
g=l
goto f
g:v=int32(*_u8(a,uint32(l0)+80))
p=1
Fn20501(m,o,n,g,c,l0+32,int32(uint32(v)>>(uint(p)%32))&p)
a=m.M
goto h
c:return 0
}
func Fn22966(m*base.Module,l0 int32){a:=m.M
var c,i,d,j,k,l,n,e,o,p,q,f,g,r,s,t int32
var u,v,b,w,h int32
c=int32(*_u8(a,uint32(l0)+17))
if c==6{goto d
}
if uint32(c)<2{goto c
}
i= *_i32(a,uint32(l0)+232)
if i!=0{goto e
}
o=base.B2i32(c==2)
if o==0{goto f
}
g:f=0
g=Fn22959(m,l0,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==2{b=g
goto b
}
s=int32(*_u8(a,uint32(l0)+15))
if s!=0{b=g
goto b
}
*_i32(a,uint32(l0)+220)=15573
t=6
*_u8(a,uint32(l0)+17)=uint8(t)
*_i32(a,uint32(l0)+44)=4
return
d:return
c:return
b:switch b&255-10{case 0,3:goto h
default:goto c
}
e:d=Fn23191(m,l0,2,-1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u8(a,uint32(l0)+20))
l=Fn22959(m,l0,k,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto i
}
e=l
j:b=e
goto b
a:return
i:e=d
goto j
k:u=Fn23172(m,l0,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto b
f:p= *_i32(a,uint32(l0)+68)
q= *_i32(a,uint32(p))
if q!=0{goto k
}
goto g
h:w=6
*_u8(a,uint32(l0)+17)=uint8(w)
*_i32(a,uint32(l0)+44)=b
if b!=0{goto l
}
h=15574
m: *_i32(a,uint32(l0)+220)=h
goto c
l:h=15573
goto m
}
func Fn23126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{c:=m.M
var h,i,j,e,b,k,l,a,n,f,o,d,p int32
var g int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
e=l1
b=l2
g=l3
e:k= *(*int32)(unsafe.Add(c,uint32(l0)+12))
f:l= *(*int32)(unsafe.Add(c,_consts[131]))
a=m.T0[l].(func(*base.Module,int32,int32,int32,int64)int32)(m,k,e,b&131071,g)
c=m.M
n=m.ExcPending
if n!=0{goto g
}
f= *(*int32)(unsafe.Add(c,_consts[2]))
o=base.B2i32(0<=a)
if 0<=a{goto h
}
if f==27{goto f
}
h:if o==0{goto i
}
if b<=a{goto b
}
if a==0{goto b
}
e=e+a
b=b-a
g=g+base.I64_extend_i32_u(a)
goto e
d:base.Wasm_trap_unreachable()
for{}
a:p=m.G0
m.G0=p+32
return d
c: *(*int32)(unsafe.Add(c,uint32(l0)+20))=0
d=13
goto a
j:if f==51{goto c
}
d=778
goto a
k:if a<b{goto c
}
d=0
goto a
g:return 0
i: *(*int32)(unsafe.Add(c,uint32(l0)+20))=f
if a<b{goto j
}
d=0
goto a
b:goto k
}
func Fn23423(m*base.Module,l0 int32){a:=m.M
var f,g,b,d,h,k,l,c,e,i,n,o,j,p int32
f= *_i32(a,uint32(l0)+4)
if f&67110912!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
b=0
d:d=int32(*_u8(a,uint32(b+g)))
h=int32(*_u8(a,uint32(b)+uint32(_consts[132])))
if d==h{goto e
}
k=int32(*_u8(a,uint32(d)+uint32(_consts[133])))
l=int32(*_u8(a,uint32(h)+uint32(_consts[133])))
if k==l{goto b
}
c=0
f:e=int32(*_u8(a,uint32(c+g)))
i=int32(*_u8(a,uint32(c)+uint32(_consts[134])))
if e==i{goto g
}
n=int32(*_u8(a,uint32(e)+uint32(_consts[133])))
o=int32(*_u8(a,uint32(i)+uint32(_consts[133])))
if n!=o{goto a
}
h:c=c+1
goto f
a:return
i:p=171
*_u8(a,uint32(l0))=uint8(p)
*_i32(a,uint32(l0)+4)=j|f
goto a
c:goto i
b:b=b+1
goto d
e:if d!=0{goto b
}
j=268435456
goto c
g:if e!=0{goto h
}
j=536870912
goto c
}
func Fn23456(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,b,n,o,p,q,r,d int32
var c int64
_,_=i,k
if l1!=0{goto c
}
d=l2
d:return d
c:if l2==0{goto e
}
e= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l1)+4)
if(e|f)&536870923!=536870912{goto b
}
g=int32(*_u8(a,uint32(l0)+220))
if 1<uint32(g){goto b
}
h= *_i32(a,uint32(l0))
i=Fn23516(m,l0,15642,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn23516(m,l0,15642,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn22872(m,h,52)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto f
}
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+24)=c
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
o=65535
*_u16(a,uint32(b)+34)=uint16(o)
p=156
*_u8(a,uint32(b))=uint8(p)
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+4)=545261568
return b
e:return l1
b:q=Fn23421(m,l0,44,l1,l2)
a=m.M
r=m.ExcPending
if r==0{d=q
goto d
}
a:return 0
f:return 0
}
func Fn23484(m*base.Module,l0 int32){a:=m.M
var h,d,f,i,j,k,l,n,g,o,b,e,p,q,r,s int32
var c,t,u,v,w,x,y int32
_=q
h= *_i32(a,uint32(l0)+48)
d=h+1
*_i32(a,uint32(l0)+48)=d
f= *_i32(a,uint32(l0)+8)
if f==0{goto e
}
b=f
f:e= *_i32(a,uint32(b)+108)
p= *_i32(a,uint32(b)+112)
if p<=e{goto g
}
*_i32(a,uint32(b)+108)=e+1
s= *_i32(a,uint32(b)+104)
c=s+e*20
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)= -1
*_i32(a,uint32(c)+8)=d
*_i64(a,uint32(c))=4
a:t= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=t|1
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+16)
w= *_i32(a,uint32(v)+4)
x=int32(*_u8(a,uint32(w)+9))
if x==0{goto b
}
y= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+160)=y|1
b:return
e:i= *_i32(a,uint32(l0)+120)
if i!=0{goto c
}
j= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(j)+80))
if k&8!=0{goto c
}
l=int32(*_u16(a,uint32(l0)+27))
n=l|128
*_u16(a,uint32(l0)+27)=uint16(n)
c:g=Fn23043(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if g==0{goto b
}
b=g
goto f
d:return
g:q=Fn23055(m,b,4,0,d,-1)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
goto a
goto a
}
func Fn23585(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,h,e,i,j,k,b,l,f,n,o,p,q,c,r,s int32
var t,u,v,w int32
var g int64
_,_,_=i,o,v
d= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(l0)+112)
if h<=d{goto c
}
*_i32(a,uint32(l0)+108)=d+1
k= *_i32(a,uint32(l0)+104)
b=k+d*20
g=0
*_i64(a,uint32(b)+1)=g
l=85
*_u8(a,uint32(b))=uint8(l)
*_i64(a,uint32(b)+9)=g
*_i32(a,uint32(b)+16)=0
d:f= *_i32(a,uint32(l0)+108)
n= *_i32(a,uint32(l0)+112)
if n<=f{goto e
}
*_i32(a,uint32(l0)+108)=f+1
q= *_i32(a,uint32(l0)+104)
c=q+f*20
*_i32(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=1
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=86
f:Fn23607(m,l0,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(s)+87))
if t==0{goto g
}
b:return
c:e=0
i=Fn23055(m,l0,85,e,e,e)
a=m.M
j=m.ExcPending
if j==0{goto d
}
a:return
e:o=Fn23055(m,l0,86,l1,1,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto f
g:u= *_i32(a,uint32(l0)+116)
v=Fn22992(m,u,l2,-1,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn23612(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,f,k,c,d,t,l,u,v,g,h,i,n,w,x,o int32
var p,e,q,r,y,z,A,b,s int32
_=y
j=0
f= *_i32(a,uint32(l0))
k= *_i32(a,uint32(f)+20)
if j<k{goto c
}
d:return
c:c=j
d=k
e:t= *_i32(a,uint32(f)+16)
l=t+c<<4
u= *_i32(a,uint32(l)+4)
if u==0{b=d
goto a
}
if l1==0{goto b
}
v= *_i32(a,uint32(l))
g=v
h=l1
f:i=int32(*_u8(a,uint32(h)))
n=int32(*_u8(a,uint32(g)))
if i==n{goto g
}
w=int32(*_u8(a,uint32(i)+uint32(_consts[133])))
x=int32(*_u8(a,uint32(n)+uint32(_consts[133])))
if w!=x{b=d
goto a
}
h:o=1
g=g+o
h=h+o
goto f
a:s=c+1
if s<b{c=s
d=b
goto e
}
goto d
b:p= *_i32(a,uint32(l0)+120)
if p!=0{goto i
}
e=l0
j:q= *_i32(a,uint32(e)+92)
r=int32(1)<<(uint(c)%32)
if q&r!=0{b=d
goto a
}
*_i32(a,uint32(e)+92)=int32(int64(q)|int64(r))
if c!=1{b=d
goto a
}
y=Fn22931(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
A= *_i32(a,uint32(f)+20)
b=A
goto a
g:if i!=0{goto h
}
goto b
i:e=p
goto j
k:return
}
func Fn23796(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,l,n,g,o,p,q,h,r,b,c,d,i,s,t,u int32
var e,j,v,k,w int32
var x,y int64
f= *_i32(a,uint32(l2))
x=int64(*_u16(a,uint32(f)+16))
if int64(1)<<(uint(x)%64)&-6148914691236517206!=0{goto a
}
if 2<=l1{goto c
}
k=f
d:Fn23002(m,l0,k)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
a:return
c:l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l)+8)
if n!=0{goto e
}
g=0
f:o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(o)+104)
q= *_i32(a,uint32(l0)+16)
h=4
r= *_i32(a,uint32(p+q*20-h))
b=0
c=l2+h
d=1
g:i= *_i32(a,uint32(c))
y=int64(*_u16(a,uint32(i)+16))
if int64(1)<<(uint(y)%64)&-6148914691236517206!=0{goto a
}
s= *_i32(a,uint32(l2+b<<2))
t=Fn23249(m,s,i,r)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t^g<0{goto h
}
e=d
i:j=d+1
if l1!=j{b=e
c=c+4
d=j
goto g
}
v= *_i32(a,uint32(l2+e<<2))
k=v
goto d
e:g= -1
goto f
b:return
h:e=b
goto i
}
func Fn24333(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,q,b,j,d,k,c,f,r,s,t,l,g,n,e,u int32
var v,w,x,y,h,o,z,A,B,p int32
i=0
q=m.G0
b=q-16
m.G0=b
j= -1
*_i32(a,uint32(b)+12)=j
d= *_i32(a,uint32(l0)+16)
if d==i{goto c
}
k= *_i32(a,uint32(d)+192)
if k==0{h=d
goto a
}
c=k
f=i
d:r=int32(*_u8(a,uint32(c)+17))
if r&1==0{goto e
}
e=f
f:if e==0{h=d
goto a
}
u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+52)
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l0,11,b+12,l1)
a=m.M
x=m.ExcPending
if x!=0{goto g
}
if w==0{goto h
}
y= *_i32(a,uint32(l0)+16)
h=y
a:o= *_i32(a,uint32(h)+12)
z= *_i32(a,uint32(o)+4)
*_i32(a,uint32(l1))=z
A=int32(*_u16(a,uint32(o)+20))
*_i32(a,uint32(b)+12)=A
h:if l2==0{goto b
}
B= *_i32(a,uint32(b)+12)
p=B
i: *_i32(a,uint32(l2))=p
b:m.G0=b+16
return
c: *_i32(a,uint32(l1))=9844351
if l2!=0{p=j
goto i
}
goto b
e:s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+4)
l=9
if t&l==l{goto j
}
g=f
k:n= *_i32(a,uint32(c)+4)
if n!=0{c=n
f=g
goto d
}
e=g
goto f
j:g=c
goto k
g:return
}
func Fn24385(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,e,o,p,q,r,f,c,g,h,s,t int32
var u,d,i,v,w,x,y int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
b= *_i32(a,uint32(l0)+8)
if l1==0{goto a
}
n=int32(*_u8(a,uint32(l1)+1075))
if n&64==0{goto a
}
e= *_i32(a,uint32(l1)+2064)
if e!=0{goto d
}
e:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+8)
if q<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
a:if b!=0{goto f
}
g:y=m.G0
m.G0=y+32
return
c:base.Wasm_trap_unreachable()
for{}
d:o= *_i32(a,uint32(e)+4)
if o<=0{goto a
}
goto e
b:return
f:f= *_i32(a,uint32(b)+88)
if f!=0{goto h
}
i:Fn24796(m,b+4)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto g
h:c=b+36
g=0
h=f
j:s= *_i32(a,uint32(c))
if s!=0{goto k
}
d=h
l:i=g+1
if uint32(i)<uint32(d){c=c+28
g=i
h=d
goto j
}
goto i
k:Fn24299(m,c,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=0
u= *_i32(a,uint32(b)+88)
d=u
goto l
}
func Fn24437(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,c,l,v,e,n,w,f,o,p,x,g,q,y,h int32
var r,s,z,i,t,A,j,B,C,d,u int32
k=0
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0))
l= *_i32(a,uint32(c)+40)
if l!=0{v=Fn37997(m,l)
a=m.M
e=v
}else{e=k
}
n= *_i32(a,uint32(b)+40)
if n!=0{w=Fn37997(m,n)
a=m.M
f=w
}else{f=k
}
if f!=e{d=base.B2i32(uint32(e)<uint32(f))
}else{o=0
p= *_i32(a,uint32(c)+44)
if p!=0{x=Fn37997(m,p)
a=m.M
g=x
}else{g=o
}
q= *_i32(a,uint32(b)+44)
if q!=0{y=Fn37997(m,q)
a=m.M
h=y
}else{h=o
}
if h!=g{d=base.B2i32(uint32(g)<uint32(h))
}else{r=0
s= *_i32(a,uint32(c)+32)
if s!=0{z=Fn37997(m,s)
a=m.M
i=z
}else{i=r
}
t= *_i32(a,uint32(b)+32)
if t!=0{A=Fn37997(m,t)
a=m.M
j=A
}else{j=r
}
if j!=i{d=base.B2i32(uint32(i)<uint32(j))
}else{B= *_i32(a,uint32(b)+56)
C= *_i32(a,uint32(c)+56)
d=base.B2i32(uint32(C)<uint32(B))
}
}
}
if d!=0{u=1
}else{u= -1
}
return u
}
func Fn24530(m*base.Module,l0 int32){a:=m.M
var c,f,g,h,i,j,k,l,n,o,p,d,q,r,s int32
var b,e int64
c=0
base.MemoryFill(m,l0+1360,c,int32(104))
*_i32(a,uint32(l0)+2340)=c
b=0
*_i64(a,uint32(l0)+2332)=b
*_i64(a,uint32(l0)+2288)= -1
*_i64(a,uint32(l0)+2296)=b
*_i64(a,uint32(l0)+2304)=b
*_i64(a,uint32(l0)+2348)=b
*_i64(a,uint32(l0)+2356)=b
*_i32(a,uint32(l0)+2364)=c
f=int32(*_u8(a,uint32(l0)+1564))
g=f&223
*_u8(a,uint32(l0)+1564)=uint8(g)
h=int32(*_u8(a,uint32(l0)+2369))
i=h&254
*_u8(a,uint32(l0)+2369)=uint8(i)
j= *_i32(a,uint32(l0)+2312)
k= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+2312)=0
n= *_i32(a,uint32(l0)+2316)
o= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
base.MemoryFill(m,l0+2176,d,int32(98))
e=0
*_i64(a,uint32(l0)+2316)=e
*_i32(a,uint32(l0)+2344)=d
*_i64(a,uint32(l0)+2324)=e
q=int32(*_u8(a,uint32(l0)+2369))
r=q&253
*_u8(a,uint32(l0)+2369)=uint8(r)
Fn25308(m,l0)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
}
func Fn24534(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,e,k,l,n,o,c,b,f,p,q,r,s,t int32
var u,d,g,v,w,x,y,z,A,B int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
e= *_i32(a,uint32(l0))
if e==0{goto b
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+4)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=e+n<<2
e:b= *_i32(a,uint32(c))
if b==0{goto b
}
f=b+16
p= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(l0)+8)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,p,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{c=b
goto e
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(c))=t
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=u-1
d= *_i32(a,uint32(b)+4)
if d!=0{goto f
}
g:z= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B=m.G0
m.G0=B+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
f:g= *_i32(a,uint32(b)+8)
if g!=0{goto h
}
x= *_i32(a,uint32(l0)+12)
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c: *_i32(a,uint32(b)+4)=0
goto g
h:v= *_i32(a,uint32(b)+12)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,f,v,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn24681(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,c,k,f,d,l,n,o,p,g,q,r,s int32
var e int64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
if l0!=0{goto c
}
d:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:f= *_i32(a,uint32(l0)+4)
if f!=0{goto g
}
h:q= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
e:c=0
*_i32(a,uint32(b)+28)=c
e=0
*_i64(a,uint32(b)+20)=e
*_i32(a,uint32(b)+100)=c
*_i64(a,uint32(b)+92)=e
*_i64(a,uint32(b)+64)=e
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+360)=1
*_i32(a,uint32(b)+72)=c
*_i32(a,uint32(l0))=c
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=k& -5
*_i32(a,uint32(b)+32)=b
goto f
g:d=f
i:l= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+4)=l
Fn24679(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
if g!=0{d=g
goto i
}
goto h
a:return
}
func Fn24702(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,c,k,f,d,l,n,o,p,g,q,r,s int32
var e int64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
if l0!=0{goto c
}
d:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:f= *_i32(a,uint32(l0)+4)
if f!=0{goto g
}
h:q= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
e:e=0
*_i64(a,uint32(b)+20)=e
c=0
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+100)=c
*_i64(a,uint32(b)+92)=e
*_i64(a,uint32(b)+64)=e
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+360)=1
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+72)=c
*_i32(a,uint32(l0))=c
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=k& -5
*_i32(a,uint32(b)+32)=b
goto f
g:d=f
i:l= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+4)=l
Fn24679(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
if g!=0{d=g
goto i
}
goto h
a:return
}
func Fn24709(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,g,n,c,o,p,d,h,i,e,f,q,j,r,s int32
var t,u,k,v int32
l=m.G0
b=l-16
m.G0=b
if l2!=0{goto e
}
f:c=24601308
c: *_i32(a,uint32(b)+12)=8000000
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
o=Fn25394(m,b,9844351,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
d=l1
g:h=int32(*_u8(a,uint32(d)))
if h==0{goto d
}
i= *_i32(a,uint32(c))
if i==0{goto b
}
e=i
f=c+4
h:q=int32(*_u8(a,uint32(e)))
if h!=q{goto i
}
r=Fn25395(m,b,e+1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
k=r
j:if k==0{d=d+1
goto g
}
d:v= *_i32(a,uint32(b))
m.G0=b+16
return v
e:g=24601328
if l0==0{c=g
goto c
}
n=int32(*_u8(a,uint32(l0)+1072))
if n&8==0{c=g
goto c
}
goto f
a:return 0
b:t=Fn25394(m,b,d,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=t
goto j
i:j= *_i32(a,uint32(f))
if j!=0{e=j
f=f+4
goto h
}
goto b
goto b
}
func Fn24907(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,c,F,x,y,d,G,h,i,q,z,H,b,r,j int32
var s,t,u,A,I,J,K,B,v,w,k,C,l,n,o,L int32
var N,O,D,p,E,P,e int32
f=l0+2
g=l0+l1
c=Fn37997(m,l2)
a=m.M
if uint32(l1)<3{b=f
goto d
}
F=int32(*_u8(a,uint32(f)))
if 9<uint32((F-48)&255){b=f
goto d
}
x=3
y=l0+x
if l1==x{i=y
q=f
goto e
}
d=y
h:G=int32(*_u8(a,uint32(d)))
if uint32((G-48)&255)<10{goto i
}
i=d
q=d-1
e:z=0
if i==g{e=z
goto a
}
H=int32(*_u8(a,uint32(i)))
if H!=32{e=z
goto a
}
b=q+2
d:r=b+c
if uint32(g)<uint32(r){goto f
}
if b==0{goto g
}
if l2==0{goto g
}
j=int32(*_u8(a,uint32(b)))
if c==0{goto j
}
if j==0{goto k
}
s=b+1
t=l2
u=c
A=j
l:I=int32(*_u8(a,uint32(A)+uint32(_consts[136])))
J=int32(*_u8(a,uint32(t)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[136])))
if I!=K{goto m
}
B=1
v=t+B
w=u-B
k=int32(*_u8(a,uint32(s)))
if k==0{l=v
n=k
o=w
goto b
}
C=1
if u!=C{s=s+C
t=v
u=w
A=k
goto l
}
l=v
n=k
o=w
b:if o==0{goto n
}
L=int32(*_u8(a,uint32(n)+uint32(_consts[136])))
N=int32(*_u8(a,uint32(l)))
O=int32(*_u8(a,uint32(N)+uint32(_consts[136])))
p=base.B2i32(L==O)
c:if p==0{goto f
}
E=1
P=int32(*_u8(a,uint32(r)))
if P==32{e=E
goto a
}
if r+2==g{e=E
goto a
}
f:e=0
a:return e
o:i=h
q=h-1
goto e
i:h=d+1
if uint32(h)<uint32(g){d=h
goto h
}
goto o
g:D=0
p=base.B2i32(b|l2==D)&base.B2i32(c!=D)
goto c
j:l=l2
n=j
o=c
goto b
k:l=l2
n=j
o=c
goto b
m:p=0
goto c
n:p=1
goto c
}
func Fn24934(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,c,j,k,d,l,n,o,p,b,q,r,s,t int32
var u,v,w,x,y,z,e,f,A int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
c=Fn24524(m,l0,8398684)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if c==0{goto e
}
if l1!=0{goto f
}
g:u= *_i32(a,uint32(c)+4)
v= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[v].(func(*base.Module,int32))(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
*_i32(a,uint32(c)+4)=0
x= *_i32(a,uint32(c)+8)
y= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
e=0
*_i32(a,uint32(c))=e
*_i32(a,uint32(c)+8)=e
f=l1
h:A=m.G0
m.G0=A+32
return f
d:base.Wasm_trap_unreachable()
for{}
c:return 0
e:f=0
goto h
f:if l0==0{goto a
}
k=int32(*_u8(a,uint32(l0)+1075))
if k&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto i
}
o= *(*int32)(unsafe.Add(a,_consts[137]))
if o<=0{goto a
}
j:Fn24494(m,l0,8530220,0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
a:b= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
switch int32(1){case 0:goto k
case 1:goto l
case 2:goto m
default:}
b:goto g
i:l= *_i32(a,uint32(d)+4)
if l<=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[137]))
if 0<n{goto j
}
goto a
m:s=Fn24323(m,b)
a=m.M
if s!=0{goto b
}
t= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=t|4
goto b
l:r= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=r|4
goto b
k:q= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=q& -5
goto b
}
func Fn25069(m*base.Module,l0 int32)int32{a:=m.M
var i,e,b,p,q,f,r,s,c,t,j,g,k,h,l,u int32
var v,d,n,w,x,y,z,A,o int32
i=0
if l0==i{goto b
}
e=l0
b=i
c:p= *_i32(a,uint32(e))
q= *(*int32)(unsafe.Add(a,_consts[138]))
f=m.T0[q].(func(*base.Module,int32)int32)(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{goto d
}
s= *(*int32)(unsafe.Add(a,_consts[139]))
c=m.T0[s].(func(*base.Module,int32)int32)(m,8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=0{goto e
}
u= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[u].(func(*base.Module,int32))(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d:if b==0{goto f
}
d=b
g:n= *_i32(a,uint32(d)+4)
w= *_i32(a,uint32(d))
x= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d))=0
z= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[z].(func(*base.Module,int32))(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{d=n
goto g
}
o=0
h:return o
b:return 0
a:return 0
e: *_i32(a,uint32(c))=f
j=0
*_i32(a,uint32(c)+4)=j
if b==j{goto i
}
g=b
j:k= *_i32(a,uint32(g)+4)
if k!=0{g=k
goto j
}
*_i32(a,uint32(g)+4)=c
h=b
k:l= *_i32(a,uint32(e)+4)
if l!=0{e=l
b=h
goto c
}
o=h
goto h
i:h=c
goto k
f:return 0
}
func Fn25186(m*base.Module,l0 int32)int32{a:=m.M
var O,b,c,o,p,q,P,r,s,t,Q,R,e,u,v,S int32
var f,g,w,T,x,h,y,U,V,W,X,Y,Z,aa,d,z int32
var A,B,ab,C,D,E,ac,ad,i,F,G,ae,j,k,H,af int32
var I,l,J,ag,ah,n,ai,aj,K int32
var L,N int64
O=m.G0
b=O-16
m.G0=b
L= *_i64(a,uint32(l0)+480)
*_i64(a,uint32(l0)+1920)=L
if L==0{goto d
}
e:U=int32(*_u8(a,uint32(l0)+2165))
if U&4!=0{goto f
}
g:N= *_i64(a,uint32(l0)+1920)
if N!=0{goto h
}
aa= *(*int32)(unsafe.Add(a,_consts[138]))
d=l0+804
z=40
A=0
B= *_i32(a,uint32(d))
ab=int32(*_u8(a,uint32(d)+62))
C=int32(*_u8(a,uint32(ab)+uint32(_consts[140])))
D=C&z
E= *_i32(a,uint32(B+D<<2))
if E==A{goto i
}
ac= *_i32(a,uint32(d)+4)
ad= *_i32(a,uint32(d)+8)
i=D
F=E
G=A
j:ae=int32(*_u8(a,uint32(i+ac)))
if ae==z{l=F
goto a
}
j=0
k=(i+1)&C
H= *_i32(a,uint32(B+k<<2))
if H==j{l=j
goto a
}
af=int32(*_u8(a,uint32(k+ad)))
I=G+1
if uint32(I&255)<=uint32(af){i=k
F=H
G=I
goto j
}
l=j
a:J=l
k:ag=m.T0[aa].(func(*base.Module,int32)int32)(m,J)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
n=ag
l: *_i32(a,uint32(l0)+1916)=n
if n==0{K=27
goto m
}
ai= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=ai|1536
n:K=0
m:m.G0=b+16
return K
o:aj= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=aj& -513
goto n
d:c=l0+804
o=40
p=0
q= *_i32(a,uint32(c))
P=int32(*_u8(a,uint32(c)+62))
r=int32(*_u8(a,uint32(P)+uint32(_consts[140])))
s=r&o
t= *_i32(a,uint32(q+s<<2))
if t==p{goto p
}
Q= *_i32(a,uint32(c)+4)
R= *_i32(a,uint32(c)+8)
e=s
u=t
v=p
q:S=int32(*_u8(a,uint32(e+Q)))
if S==o{h=u
goto c
}
f=0
g=(e+1)&r
w= *_i32(a,uint32(q+g<<2))
if w==f{h=f
goto c
}
T=int32(*_u8(a,uint32(g+R)))
x=v+1
if uint32(x&255)<=uint32(T){e=g
u=w
v=x
goto q
}
h=f
c:y=h
r:if y==0{goto o
}
goto e
p:y=0
goto r
f:V= *_i32(a,uint32(l0)+1916)
W= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[W].(func(*base.Module,int32))(m,V)
a=m.M
X=m.ExcPending
if X==0{goto g
}
b:return 0
h: *_i64(a,uint32(b))=N
Y=Fn24729(m,9510225,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
n=Y
goto l
i:J=0
goto k
}
func Fn25333(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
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
y= *(*int32)(unsafe.Add(a,_consts[141]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[142]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[142]))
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
b: *(*int32)(unsafe.Add(a,_consts[141]))=e
H= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[141]))
K= *_i32(a,uint32(J)+36)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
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
f:G= *(*int32)(unsafe.Add(a,_consts[142]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[136])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[136])))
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
func Fn25334(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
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
y= *(*int32)(unsafe.Add(a,_consts[141]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[142]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[142]))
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
b: *(*int32)(unsafe.Add(a,_consts[141]))=e
H= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[141]))
K= *_i32(a,uint32(J)+44)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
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
f:G= *(*int32)(unsafe.Add(a,_consts[142]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[136])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[136])))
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
func Fn25335(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,v,w,x,y,z,b,A,c,l,f,d,n,g,h,o int32
var B,C,D,p,q,r,s,E,i,t,u,F,G,e,H,I int32
var J,K,L,N,j,O int32
k=0
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
y= *(*int32)(unsafe.Add(a,_consts[141]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[142]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[142]))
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
b: *(*int32)(unsafe.Add(a,_consts[141]))=e
H= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[141]))
K= *_i32(a,uint32(J)+48)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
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
f:G= *(*int32)(unsafe.Add(a,_consts[142]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[136])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[136])))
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
func Fn25553(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,i,e,j,a,k,l,t,u,v,w,x,y,z,A,f int32
var g,n,o,c,p,q,B,C,r,s,h int32
d=0
i=12
e=l1*i+i
if l1==d{h=e
goto a
}
j=l1&3
if 4<=uint32(l1){goto b
}
n=e
o=d
c:c=o*20+l0+12
p=n
q=j
d:B= *(*int32)(unsafe.Add(b,uint32(c)))
C= *(*int32)(unsafe.Add(b,uint32(c-4)))
r=B+(C+p)
s=q-1
if s!=0{c=c+20
p=r
q=s
goto d
}
h=r
a:return h
b:a=l0
k=e
l=d
e:t= *(*int32)(unsafe.Add(b,uint32(a+72)))
u= *(*int32)(unsafe.Add(b,uint32(a+68)))
v= *(*int32)(unsafe.Add(b,uint32(a+52)))
w= *(*int32)(unsafe.Add(b,uint32(a+48)))
x= *(*int32)(unsafe.Add(b,uint32(a+32)))
y= *(*int32)(unsafe.Add(b,uint32(a+28)))
z= *(*int32)(unsafe.Add(b,uint32(a+12)))
A= *(*int32)(unsafe.Add(b,uint32(a+8)))
f=t+(u+(v+(w+(x+(y+(z+(A+k)))))))
g=l+4
if l1&-4!=g{a=a+80
k=f
l=g
goto e
}
if j==0{h=f
goto a
}
n=f
o=g
goto c
}
func Fn25887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,c,g,h,i,b,j,q,k,l,e,n,o,f,p int32
d=l4
c=l5
g=l6
h=l7
i=l8
if l0==0{goto a
}
if l1==0{goto a
}
*_u8(a,uint32(l1)+28)=uint8(g)
*_u8(a,uint32(l1)+27)=uint8(i)
*_u8(a,uint32(l1)+26)=uint8(h)
*_u8(a,uint32(l1)+25)=uint8(c)
*_u8(a,uint32(l1)+24)=uint8(d)
*_i32(a,uint32(l1)+4)=l3
*_i32(a,uint32(l1))=l2
b=255
j=c&b
Fn25797(m,l0,l2,l3,d&b,j,g&b,h&b,i&b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if j==3{goto c
}
k=c&2
l=k|1
*_u8(a,uint32(l1)+29)=uint8(l)
if c&4==0{n=l
goto d
}
e=k+2
e: *_u8(a,uint32(l1)+29)=uint8(e)
n=e
d:o=n*d
*_u8(a,uint32(l1)+30)=uint8(o)
f=o&255
if 8<=uint32(f){goto f
}
p=int32(uint32(l2*f+7)>>3)
g: *_i32(a,uint32(l1)+12)=p
a:return
b:return
c:e=1
goto e
f:p=int32(uint32(f)>>3)*l2
goto g
}
func Fn25945(m*base.Module,l0 int32)int32{a:=m.M
var k,c,e,f,d,l,n,o,g,q,h,i,r,p,s,j int32
var b int32
k= *_i32(a,uint32(l0)+44)
if k!=0{goto c
}
d: *_i64(a,uint32(l0)+44)=0
c=24
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{b=c
goto a
}
d= *_i32(a,uint32(l0)+12)
switch d-6{case 0:h=2
goto e
case 1:g=1
goto b
default:}
if d&-2==8{goto f
}
l=3
if d==l{goto g
}
n=4
h:if d!=0{goto i
}
o=3
j:g=o
b:q= *_i32(a,uint32(l0)+8)
h=g<<(uint(base.B2i32(8<uint32(q)))%32)
e:if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(h)*base.I64_extend_i32_u(e))>>32))!=0{b=c
goto a
}
i=e*h
r=base.I32_div_u_s(int32(2147483647),i)
if uint32(r)<uint32(f){b=c
goto a
}
p=i*f
if p==0{goto k
}
s=Fn38022(m,p)
a=m.M
j=s
l: *_i32(a,uint32(l0)+44)=j
if j==0{goto m
}
*_i32(a,uint32(l0)+48)=i
b=0
a:return b
c:Fn38023(m,k)
a=m.M
goto d
f:g=2
goto b
g:n=l
goto h
i:o=n
goto j
k:j=0
goto l
m:return 26
}
func Fn25969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,n,g,o,b,h,p,i,j,q,r,k,l,s int32
var t,u,v,c int32
d=0
e=9
f= *_i32(a,uint32(l1)+8)
if f==d{c=e
goto b
}
n= *_i32(a,uint32(l1))
if l2==1{goto c
}
g=24779699
d:o= *_i32(a,uint32(d+g))
b=n
h=f
e:p= *_i32(a,uint32(b))
if o!=p{goto f
}
j=12
q=int32(*_u8(a,uint32(b+j)))
if q!=0{goto g
}
r=int32(*_u8(a,uint32(b+11)))
if r!=0{goto h
}
k=8
i:l=k
j: *_i32(a,uint32(l0)+8)=l
s=int32(*_u8(a,uint32(b+13)))
if s!=0{goto k
}
t=int32(*_u8(a,uint32(b+14)))
if t!=0{goto l
}
*_i32(a,uint32(l0)+12)=1
a:v=int32(*_u8(a,uint32(b+16)))
*_i32(a,uint32(l0)+20)=v
c=0
b:return c
c:g=9324513
goto d
f:i=h-1
if i!=0{b=b+72
h=i
goto e
}
c=e
goto b
g:l=j
goto j
h:k=10
goto i
k: *_i32(a,uint32(l0)+12)=4
goto a
l:u=int32(*_u8(a,uint32(b+15)))
if u==0{*_i32(a,uint32(l0)+12)=2
goto a
}
*_i32(a,uint32(l0)+12)=3
goto a
}
func Fn26009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,j,k,c,q,g,h,l,r,n,o,d,i,e,s int32
var t,u,v,f int32
p=m.G0
b=p-16
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+4)
c= *_i32(a,uint32(l0)+4)
if k==c{goto b
}
q= *_i32(a,uint32(j))
g=q+c
h=g
l=k-c
c:r=int32(*_u8(a,uint32(h)))
if r!=0{goto d
}
d=1
i=Fn37997(m,g)
a=m.M
*_i32(a,uint32(l0)+4)=c+i+d
if l1==0{f=d
goto a
}
if l2==0{f=d
goto a
}
if uint32(i)<uint32(l2){goto e
}
e=l2-1
f:if e!=0{goto g
}
h:s=0
*_u8(a,uint32(l1+e))=uint8(s)
f=d
a:m.G0=b+16
return f
b:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b))=u
Fn25952(m,t,8850179,b)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
f=0
goto a
d:n=1
o=l-n
if o!=0{h=h+n
l=o
goto c
}
goto b
e:e=i
goto f
g:base.MemoryCopy(m,l1,g,e)
goto h
i:return 0
}
func Fn26080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,E,F,q,h,G,s,H,I,J,r,t,u,b,c int32
var v,d,i,j,K,L,k,N,e,O,l,n,f,P,Q,R int32
var S,T,U,w,V,W,X,Y,Z,aa,ab,ac,ad,ae,x,y int32
var z,g,af,A,B,ag,C,ah,D,ai,aj,ak,al int32
o=1
p=l0+l1<<(uint(o)%32)
E=int32(*_u16(a,uint32(p)))
F=int32(*_u16(a,uint32(l0)))
q=3
h=2
G=int32(uint32(E+F*q+h)>>(uint(h)%32))
*_u16(a,uint32(l2))=uint16(G)
s=l2+l3<<(uint(o)%32)
H=int32(*_u16(a,uint32(l0)))
I=int32(*_u16(a,uint32(p)))
J=int32(uint32(H+I*q+h)>>(uint(h)%32))
*_u16(a,uint32(s))=uint16(J)
r=l4-o
if q<=l4{t=r& -2>>1
if 0<t{u=1
b=l0
c=l2+2
v=t
for{d=b+l1<<(uint(u)%32)
i=2
j=d+i
K=int32(*_u16(a,uint32(j)))
L=int32(*_u16(a,uint32(b)))
k=9
N=int32(*_u16(a,uint32(d)))
e=b+i
O=int32(*_u16(a,uint32(e)))
l=3
n=8
f=4
P=int32(uint32(K+L*k+(N+O)*l+n)>>(uint(f)%32))
*_u16(a,uint32(c))=uint16(P)
Q=int32(*_u16(a,uint32(d)))
R=int32(*_u16(a,uint32(e)))
S=int32(*_u16(a,uint32(j)))
T=int32(*_u16(a,uint32(b)))
U=int32(uint32(Q+R*k+(S+T)*l+n)>>(uint(f)%32))
*_u16(a,uint32(c+i))=uint16(U)
w=c+l3<<(uint(u)%32)
V=int32(*_u16(a,uint32(e)))
W=int32(*_u16(a,uint32(d)))
X=int32(*_u16(a,uint32(j)))
Y=int32(*_u16(a,uint32(b)))
Z=int32(uint32(V+W*k+(X+Y)*l+n)>>(uint(f)%32))
*_u16(a,uint32(w))=uint16(Z)
aa=int32(*_u16(a,uint32(b)))
ab=int32(*_u16(a,uint32(j)))
ac=int32(*_u16(a,uint32(d)))
ad=int32(*_u16(a,uint32(e)))
ae=int32(uint32(aa+ab*k+(ac+ad)*l+n)>>(uint(f)%32))
*_u16(a,uint32(w+i))=uint16(ae)
x=v-1
if x!=0{b=e
c=c+f
v=x
continue
}
break
break
}
}else{}
}else{}
y=1
z=r<<(uint(y)%32)
g=2
af=base.I32_div_s(r,g)
A=af<<(uint(y)%32)
B=p+A
ag=int32(*_u16(a,uint32(B)))
C=l0+A
ah=int32(*_u16(a,uint32(C)))
D=3
ai=int32(uint32(ag+ah*D+g)>>(uint(g)%32))
*_u16(a,uint32(l2+z))=uint16(ai)
aj=int32(*_u16(a,uint32(C)))
ak=int32(*_u16(a,uint32(B)))
al=int32(uint32(aj+ak*D+g)>>(uint(g)%32))
*_u16(a,uint32(z+s))=uint16(al)
return
}
func Fn26776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var c,a,b,d,e,f,g,h,i,j,k,l,n,o int32
c=l2>>31
a=l2^c-c
b=l0+l1
if l3==0{if b<=8{return base.B2i32(55<uint32(a))
}
if uint32(b)<=12{return base.B2i32(39<uint32(a))
}
if uint32(b)<=16{return base.B2i32(39<uint32(a))
}
if uint32(b)<=24{if 15<uint32(a){d=2
}else{d=base.B2i32(7<uint32(a))
}
if 31<uint32(a){e=3
}else{e=d
}
return e
}
if uint32(b)<=32{f=3
if uint32(f)<uint32(a){g=2
}else{g=base.B2i32(l2!=0)
}
if 31<uint32(a){h=f
}else{h=g
}
return h
}
if l2!=0{i=3
}else{i=0
}
return i
}
if b<=8{if 63<uint32(a){j=2
}else{j=base.B2i32(39<uint32(a))
}
return j
}
if uint32(b)<=16{if 47<uint32(a){k=2
}else{k=base.B2i32(19<uint32(a))
}
return k
}
if uint32(b)<=24{l=3
if uint32(l)<uint32(a){n=l
}else{n=0
}
return n
}
if l2!=0{o=3
}else{o=0
}
return o
}
func Fn26892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,b,e,j,k,f,l,n,g,c int32
*_i32(a,uint32(l0)+16)=l2
d=Fn26111(m,8,l4*4684)
a=m.M
*_i32(a,uint32(l0)+20)=d
if d==0{goto c
}
d: *_i32(a,uint32(l0)+24)=l4
b=0
e:if b==12{goto f
}
f=Fn26111(m,8,l2<<2)
a=m.M
*_i32(a,uint32(l0+b))=f
if f==0{goto g
}
h:b=b+4
goto e
c:h= *_i32(a,uint32(l1)+44)
Fn26098(m,h,2,9141895,0)
a=m.M
i=m.ExcPending
if i==0{goto d
}
b:return
a: *_i32(a,uint32(l0)+12)=c
return
i:if uint32(l3)<1281{c=2
goto a
}
if uint32(l3)<4097{goto j
}
g=8
k:c=g
goto a
f:e=Fn26111(m,8,l2*96)
a=m.M
*_i32(a,uint32(l0)+28)=e
if e==0{goto l
}
m:if 640<=l3{goto i
}
c=1
goto a
l:j= *_i32(a,uint32(l1)+44)
Fn26098(m,j,2,8885820,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto m
g:l= *_i32(a,uint32(l1)+44)
Fn26098(m,l,2,9159493,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto h
j:g=4
goto k
}
func Fn26979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var v,w,i,x,y,z,A,B,C,D,j,E,d,k,F,G int32
var l,H,b,n,g,c,o,h,p,e,q,r,I,s,f,t int32
var u,J int32
v=int32(*_u8(a,uint32(l1)+32))
switch v{case 0:goto e
case 1:goto f
default:}
A= *_i32(a,uint32(l1)+20)
B= *_i32(a,uint32(l1)+16)
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(l1))
j=2
E=int32(*_u8(a,uint32(l3)+uint32(_consts[143])))
d=1
k=l4<<(uint(j)%32)+int32(uint32(E)>>(uint(d)%32))-d
F= *_i32(a,uint32(l1)+8)
G=int32(*_u8(a,uint32(l3)+uint32(_consts[144])))
l=l5<<(uint(j)%32)+int32(uint32(G)>>(uint(d)%32))-d
H= *_i32(a,uint32(l1)+12)
b=D+k*(F-65536)+l*H
if l2!=0{goto g
}
if b<0{goto h
}
n=int32(uint32(b- -8192)>>14)
i:g=n<<1
b: *_u16(a,uint32(l0)+2)=uint16(g)
c=C+k*B+(A-65536)*l
if l2!=0{goto j
}
if c<0{goto k
}
o=int32(uint32(c- -8192)>>14)
l:h=o<<1
c: *_u16(a,uint32(l0))=uint16(h)
if l6==0{goto a
}
m:p=int32(*_i16(a,uint32(l0)))
e=base.I32_rem_s(p,int32(8))
if e==0{goto d
}
q=p-e
*_u16(a,uint32(l0))=uint16(q)
if 65526<uint32((e-5)&65535){goto d
}
if 0<e{goto n
}
r= -8
o:I=q+r
*_u16(a,uint32(l0))=uint16(I)
d:s=int32(*_i16(a,uint32(l0)+2))
f=base.I32_rem_s(s,int32(8))
if f==0{goto a
}
t=s-f
*_u16(a,uint32(l0)+2)=uint16(t)
if 65526<uint32((f-5)&65535){goto a
}
if 0<f{goto p
}
u= -8
q:J=t+u
*_u16(a,uint32(l0)+2)=uint16(J)
a:return
f:w= *_i32(a,uint32(l1))
i=13
x=int32(uint32(w)>>(uint(i)%32))
*_u16(a,uint32(l0))=uint16(x)
y= *_i32(a,uint32(l1)+4)
z=int32(uint32(y)>>(uint(i)%32))
*_u16(a,uint32(l0)+2)=uint16(z)
if l6!=0{goto m
}
goto a
e: *_i32(a,uint32(l0))=0
return
g:if!(b<0){g=int32(uint32(b+4096)>>13)
goto b
}
g=0-int32(uint32(4096-b)>>13)
goto b
h:n=0-int32(uint32(8192-b)>>14)
goto i
j:if!(c<0){h=int32(uint32(c+4096)>>13)
goto c
}
h=0-int32(uint32(4096-c)>>13)
goto c
k:o=0-int32(uint32(8192-c)>>14)
goto l
n:r=8
goto o
p:u=8
goto q
}
func Fn27177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var v,w,i,x,y,z,A,B,C,D,j,E,d,k,F,G int32
var l,H,b,n,g,c,o,h,p,e,q,r,I,s,f,t int32
var u,J int32
v=int32(*_u8(a,uint32(l1)+32))
switch v{case 0:goto e
case 1:goto f
default:}
A= *_i32(a,uint32(l1)+20)
B= *_i32(a,uint32(l1)+16)
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(l1))
j=2
E=int32(*_u8(a,uint32(l3)+uint32(_consts[145])))
d=1
k=l4<<(uint(j)%32)+int32(uint32(E)>>(uint(d)%32))-d
F= *_i32(a,uint32(l1)+8)
G=int32(*_u8(a,uint32(l3)+uint32(_consts[146])))
l=l5<<(uint(j)%32)+int32(uint32(G)>>(uint(d)%32))-d
H= *_i32(a,uint32(l1)+12)
b=D+k*(F-65536)+l*H
if l2!=0{goto g
}
if b<0{goto h
}
n=int32(uint32(b- -8192)>>14)
i:g=n<<1
b: *_u16(a,uint32(l0)+2)=uint16(g)
c=C+k*B+(A-65536)*l
if l2!=0{goto j
}
if c<0{goto k
}
o=int32(uint32(c- -8192)>>14)
l:h=o<<1
c: *_u16(a,uint32(l0))=uint16(h)
if l6==0{goto a
}
m:p=int32(*_i16(a,uint32(l0)))
e=base.I32_rem_s(p,int32(8))
if e==0{goto d
}
q=p-e
*_u16(a,uint32(l0))=uint16(q)
if 65526<uint32((e-5)&65535){goto d
}
if 0<e{goto n
}
r= -8
o:I=q+r
*_u16(a,uint32(l0))=uint16(I)
d:s=int32(*_i16(a,uint32(l0)+2))
f=base.I32_rem_s(s,int32(8))
if f==0{goto a
}
t=s-f
*_u16(a,uint32(l0)+2)=uint16(t)
if 65526<uint32((f-5)&65535){goto a
}
if 0<f{goto p
}
u= -8
q:J=t+u
*_u16(a,uint32(l0)+2)=uint16(J)
a:return
f:w= *_i32(a,uint32(l1))
i=13
x=int32(uint32(w)>>(uint(i)%32))
*_u16(a,uint32(l0))=uint16(x)
y= *_i32(a,uint32(l1)+4)
z=int32(uint32(y)>>(uint(i)%32))
*_u16(a,uint32(l0)+2)=uint16(z)
if l6!=0{goto m
}
goto a
e: *_i32(a,uint32(l0))=0
return
g:if!(b<0){g=int32(uint32(b+4096)>>13)
goto b
}
g=0-int32(uint32(4096-b)>>13)
goto b
h:n=0-int32(uint32(8192-b)>>14)
goto i
j:if!(c<0){h=int32(uint32(c+4096)>>13)
goto c
}
h=0-int32(uint32(4096-c)>>13)
goto c
k:o=0-int32(uint32(8192-c)>>14)
goto l
n:r=8
goto o
p:u=8
goto q
}
func Fn27440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,bE,bF,bG,L,b,ad,c,d,bH,bI,bJ,bK,aV,bL,e int32
var bM,bN,ae,aW,aX,N,aY,O,aZ,bO,bP,bQ,bR,P,f,af int32
var g,h,bS,bT,bU,bV,a0,bW,i,bX,bY,ag,a1,a2,ah,a3 int32
var Q,bZ,a4,b0,b1,b2,b3,R,j,ai,k,l,b4,b5,b6,b7 int32
var a5,b8,n,b9,ca,aj,a6,a7,ak,a8,S,T,a9,cb,cc,cd int32
var ce,U,o,al,p,q,cf,cg,ch,ci,ba,cj,r,ck,cl,am int32
var bb,bc,an,bd,V,cm,be,cn,co,cp,cq,W,s,ao,t,u int32
var cr,cs,ct,cu,bf,cv,v,cw,cx,ap,bg,bh,aq,bi,bj int32
var ar,X,as,at,w,x,y,bk,bl,bm,bn,au,av,aw,ax,Y float64
var ay,az,z,A,B,bo,bp,bq,br,aA,aB,aC,aD,Z,aE,aF float64
var C,D,E,bs,bt,bu,bv,aG,aH,aI,aJ,aa,aK,aL,F,G float64
var H,bw,bx,by,bz,aM,aN,aO,aP,ab,aQ,aR,I,J,K,bA float64
var bB,bC,bD,aS,aT,aU float64
var cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM int64
ac=int32(*_u8(a,uint32(l1)+uint32(_consts[147])))
bE=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
bF= *_i32(a,uint32(l0)+uint32(_consts[149]))
bG=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
L=int32(*_u8(a,uint32(bG)+uint32(_consts[147])))
ar=float64(1)
b=l2
X=ar
as=ar
ad=0
at=ar
for{if b<l2+bE{c=l3
w=X
x=as
d=ad
y=at
for{if l3+ac<=c{break
}
bH= *_i32(a,uint32(l0)+uint32(_consts[151]))
if bH<=b{au=w
av=x
ae=d
aw=y
}else{bI= *_i32(a,uint32(l0)+uint32(_consts[152]))
if bI<=c{au=w
av=x
ae=d
aw=y
}else{bJ= *_i32(a,uint32(l0)+uint32(_consts[153]))
bK=base.I32_div_s(b,L)
aV=56
bL=base.I32_div_s(c,L)
e=bJ+bK*bF*aV+bL*aV
bM=int32(*_i16(a,uint32(e)+26))
bk=base.F64_convert_i32_s(bM)
cy= *_i64(a,uint32(e)+8)
bl=base.F64_sqrt(base.F64_convert_i64_s(cy))
cz= *_i64(a,uint32(e)+16)
bN=int32(*_i16(a,uint32(e)+24))
bm=base.F64_convert_i32_s(bN)
cA= *_i64(a,uint32(e)+32)
bn=base.F64_convert_i64_s(cA)
au=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(bn),base.F64_sqrt(bm)),float64(0.1)),w)
av=base.F64_add(base.F64_mul(base.F64_mul(bl,bn),bk),x)
ae=d+1
aw=base.F64_add(y,base.F64_abs(base.F64_sub(base.F64_mul(bk,bl),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(cz)),bm))))
}
}
c=c+L
w=au
x=av
d=ae
y=aw
continue
break
}
b=b+L
X=w
as=x
ad=d
at=y
continue
}
break
break
}
aW=1
aX=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(as,X),base.F64_add(at,X)),base.F64_convert_i32_s(ad)))
if aX<=aW{N=aW
}else{N=aX
}
aY=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
O=int32(uint32(aY)>>1)
if O<=l2{aZ=l2-O
bO=int32(*_u8(a,uint32(l1)+uint32(_consts[147])))
bP=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
bQ= *_i32(a,uint32(l0)+uint32(_consts[149]))
bR=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
P=int32(*_u8(a,uint32(bR)+uint32(_consts[147])))
ax=float64(1)
f=aZ
Y=ax
ay=ax
af=0
az=ax
for{if f<aZ+bP{g=l3
z=Y
A=ay
h=af
B=az
for{if l3+bO<=g{break
}
bS= *_i32(a,uint32(l0)+uint32(_consts[151]))
if bS<=f{aA=z
aB=A
ag=h
aC=B
}else{bT= *_i32(a,uint32(l0)+uint32(_consts[152]))
if bT<=g{aA=z
aB=A
ag=h
aC=B
}else{bU= *_i32(a,uint32(l0)+uint32(_consts[153]))
bV=base.I32_div_s(f,P)
a0=56
bW=base.I32_div_s(g,P)
i=bU+bV*bQ*a0+bW*a0
bX=int32(*_i16(a,uint32(i)+26))
bo=base.F64_convert_i32_s(bX)
cB= *_i64(a,uint32(i)+8)
bp=base.F64_sqrt(base.F64_convert_i64_s(cB))
cC= *_i64(a,uint32(i)+16)
bY=int32(*_i16(a,uint32(i)+24))
bq=base.F64_convert_i32_s(bY)
cD= *_i64(a,uint32(i)+32)
br=base.F64_convert_i64_s(cD)
aA=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(br),base.F64_sqrt(bq)),float64(0.1)),z)
aB=base.F64_add(base.F64_mul(base.F64_mul(bp,br),bo),A)
ag=h+1
aC=base.F64_add(B,base.F64_abs(base.F64_sub(base.F64_mul(bo,bp),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(cC)),bq))))
}
}
g=g+P
z=aA
A=aB
h=ag
B=aC
continue
break
}
f=f+P
Y=z
ay=A
af=h
az=B
continue
}
break
break
}
a1=1
a2=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(ay,Y),base.F64_add(az,Y)),base.F64_convert_i32_s(af)))
if a2<=a1{ah=a1
}else{ah=a2
}
if uint32(N)<uint32(ah){a3=N
}else{a3=ah
}
Q=a3
}else{Q=N
}
bZ= *_i32(a,uint32(l0)+uint32(_consts[151]))
if l2<=bZ-(O+aY){a4=l2+O
b0=int32(*_u8(a,uint32(l1)+uint32(_consts[147])))
b1=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
b2= *_i32(a,uint32(l0)+uint32(_consts[149]))
b3=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
R=int32(*_u8(a,uint32(b3)+uint32(_consts[147])))
aD=float64(1)
j=a4
Z=aD
aE=aD
ai=0
aF=aD
for{if j<a4+b1{k=l3
C=Z
D=aE
l=ai
E=aF
for{if l3+b0<=k{break
}
b4= *_i32(a,uint32(l0)+uint32(_consts[151]))
if b4<=j{aG=C
aH=D
aj=l
aI=E
}else{b5= *_i32(a,uint32(l0)+uint32(_consts[152]))
if b5<=k{aG=C
aH=D
aj=l
aI=E
}else{b6= *_i32(a,uint32(l0)+uint32(_consts[153]))
b7=base.I32_div_s(j,R)
a5=56
b8=base.I32_div_s(k,R)
n=b6+b7*b2*a5+b8*a5
b9=int32(*_i16(a,uint32(n)+26))
bs=base.F64_convert_i32_s(b9)
cE= *_i64(a,uint32(n)+8)
bt=base.F64_sqrt(base.F64_convert_i64_s(cE))
cF= *_i64(a,uint32(n)+16)
ca=int32(*_i16(a,uint32(n)+24))
bu=base.F64_convert_i32_s(ca)
cG= *_i64(a,uint32(n)+32)
bv=base.F64_convert_i64_s(cG)
aG=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(bv),base.F64_sqrt(bu)),float64(0.1)),C)
aH=base.F64_add(base.F64_mul(base.F64_mul(bt,bv),bs),D)
aj=l+1
aI=base.F64_add(E,base.F64_abs(base.F64_sub(base.F64_mul(bs,bt),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(cF)),bu))))
}
}
k=k+R
C=aG
D=aH
l=aj
E=aI
continue
break
}
j=j+R
Z=C
aE=D
ai=l
aF=E
continue
}
break
break
}
a6=1
a7=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(aE,Z),base.F64_add(aF,Z)),base.F64_convert_i32_s(ai)))
if a7<=a6{ak=a6
}else{ak=a7
}
if uint32(Q)<uint32(ak){a8=Q
}else{a8=ak
}
S=a8
}else{S=Q
}
T=int32(uint32(ac)>>1)
if T<=l3{a9=l3-T
cb=int32(*_u8(a,uint32(l1)+uint32(_consts[147])))
cc=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
cd= *_i32(a,uint32(l0)+uint32(_consts[149]))
ce=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
U=int32(*_u8(a,uint32(ce)+uint32(_consts[147])))
aJ=float64(1)
o=l2
aa=aJ
aK=aJ
al=0
aL=aJ
for{if o<l2+cc{p=a9
F=aa
G=aK
q=al
H=aL
for{if a9+cb<=p{break
}
cf= *_i32(a,uint32(l0)+uint32(_consts[151]))
if cf<=o{aM=F
aN=G
am=q
aO=H
}else{cg= *_i32(a,uint32(l0)+uint32(_consts[152]))
if cg<=p{aM=F
aN=G
am=q
aO=H
}else{ch= *_i32(a,uint32(l0)+uint32(_consts[153]))
ci=base.I32_div_s(o,U)
ba=56
cj=base.I32_div_s(p,U)
r=ch+ci*cd*ba+cj*ba
ck=int32(*_i16(a,uint32(r)+26))
bw=base.F64_convert_i32_s(ck)
cH= *_i64(a,uint32(r)+8)
bx=base.F64_sqrt(base.F64_convert_i64_s(cH))
cI= *_i64(a,uint32(r)+16)
cl=int32(*_i16(a,uint32(r)+24))
by=base.F64_convert_i32_s(cl)
cJ= *_i64(a,uint32(r)+32)
bz=base.F64_convert_i64_s(cJ)
aM=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(bz),base.F64_sqrt(by)),float64(0.1)),F)
aN=base.F64_add(base.F64_mul(base.F64_mul(bx,bz),bw),G)
am=q+1
aO=base.F64_add(H,base.F64_abs(base.F64_sub(base.F64_mul(bw,bx),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(cI)),by))))
}
}
p=p+U
F=aM
G=aN
q=am
H=aO
continue
break
}
o=o+U
aa=F
aK=G
al=q
aL=H
continue
}
break
break
}
bb=1
bc=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(aK,aa),base.F64_add(aL,aa)),base.F64_convert_i32_s(al)))
if bc<=bb{an=bb
}else{an=bc
}
if uint32(S)<uint32(an){bd=S
}else{bd=an
}
V=bd
}else{V=S
}
cm= *_i32(a,uint32(l0)+uint32(_consts[152]))
if l3<=cm-(T+ac){be=l3+T
cn=int32(*_u8(a,uint32(l1)+uint32(_consts[147])))
co=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
cp= *_i32(a,uint32(l0)+uint32(_consts[149]))
cq=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
W=int32(*_u8(a,uint32(cq)+uint32(_consts[147])))
aP=float64(1)
s=l2
ab=aP
aQ=aP
ao=0
aR=aP
for{if s<l2+co{t=be
I=ab
J=aQ
u=ao
K=aR
for{if be+cn<=t{break
}
cr= *_i32(a,uint32(l0)+uint32(_consts[151]))
if cr<=s{aS=I
aT=J
ap=u
aU=K
}else{cs= *_i32(a,uint32(l0)+uint32(_consts[152]))
if cs<=t{aS=I
aT=J
ap=u
aU=K
}else{ct= *_i32(a,uint32(l0)+uint32(_consts[153]))
cu=base.I32_div_s(s,W)
bf=56
cv=base.I32_div_s(t,W)
v=ct+cu*cp*bf+cv*bf
cw=int32(*_i16(a,uint32(v)+26))
bA=base.F64_convert_i32_s(cw)
cK= *_i64(a,uint32(v)+8)
bB=base.F64_sqrt(base.F64_convert_i64_s(cK))
cL= *_i64(a,uint32(v)+16)
cx=int32(*_i16(a,uint32(v)+24))
bC=base.F64_convert_i32_s(cx)
cM= *_i64(a,uint32(v)+32)
bD=base.F64_convert_i64_s(cM)
aS=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(bD),base.F64_sqrt(bC)),float64(0.1)),I)
aT=base.F64_add(base.F64_mul(base.F64_mul(bB,bD),bA),J)
ap=u+1
aU=base.F64_add(K,base.F64_abs(base.F64_sub(base.F64_mul(bA,bB),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(cL)),bC))))
}
}
t=t+W
I=aS
J=aT
u=ap
K=aU
continue
break
}
s=s+W
ab=I
aQ=J
ao=u
aR=K
continue
}
break
break
}
bg=1
bh=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(aQ,ab),base.F64_add(aR,ab)),base.F64_convert_i32_s(ao)))
if bh<=bg{aq=bg
}else{aq=bh
}
if uint32(V)<uint32(aq){bi=V
}else{bi=aq
}
bj=bi
}else{bj=V
}
return bj
}
func Fn27454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var h,i,j,X,Y,Z,b,aa,a0,a1,s,ab,ac,ad,ae,t int32
var u,k,g,v,af,a2,ag,c,ah,ai,aj,w,ak,x,y,al int32
var z,a3,a4,l,n,A,B,C,am,d,an,ao,ap,aq,ar,a5 int32
var a6,a7,a8,a9,D,as,ba,bb,bc,at,au,E,av,F,G,aw int32
var bd,be,o,p,H,I,J,ax,e,ay,az,aA,aB,aC,bf,bg int32
var bh,aD,K,L,aE,N,O,aF,bi,bj,q,r,P,Q,R,aG int32
var f,aH,aI,aJ,aK int32
var bk,S,aL,bl,aM,T,aN,aO,bm,aP,U,aQ,aR,aS,bn,aT int64
var V,aU,aV,aW,bo,aX,W,aY,aZ int64
h= *_i32(a,uint32(l7)+8)
if h==0{goto a
}
i= *_i32(a,uint32(l7)+12)
if i==0{goto a
}
j= *_i32(a,uint32(l2)+48)
X= *_i32(a,uint32(l2)+44)
Y= *_i32(a,uint32(l2)+68)
Z= *_i32(a,uint32(l6))
b= *_i32(a,uint32(l7))
aa=0
a0=int32(*_u16(a,uint32(j)+2))
a1=int32(*_u16(a,uint32(j)))
s=l1<<2
ab=base.B2i32(s==aa)
if ab==aa{goto b
}
c:if ab==0{goto d
}
e:if h|i!=0{goto f
}
x=0
y=l1<<2
al=base.B2i32(y==x)
if al==x{goto g
}
h:if al==0{goto i
}
j:z=1
a3=int32(*_u16(a,uint32(j)+2))
a4=int32(*_u16(a,uint32(j)))
l=x
k:n=l
A=Z+l<<1
l:if n<l1{goto m
}
ar=l
n: *_u16(a,uint32(l5))=uint16(ar)
return
a:a5= *_i32(a,uint32(l7))
switch a5{case 0:goto o
case 1:goto p
case 2:goto q
default:}
r:return
b:base.MemoryFill(m,l3,int32(0),s)
goto c
d:base.MemoryFill(m,l4,int32(0),s)
goto e
f:ac=1
ad=0
if ad<l1{goto s
}
ae=ad
t:t= -1
u=Z
k=0
u:if k!=ae{goto v
}
ar=t+1
goto n
s:ae=l1
goto t
v:g=int32(*_i16(a,uint32(u)))
v=g<<2
if h!=0{goto w
}
S=32
x:af= *_i32(a,uint32(l0+v))
if i!=0{goto y
}
ag=32
z:c=af>>31
aL=base.I64_extend_i32_s(af^c-c)
ah=base.B2i32(g!=0)<<1
ai=int32(*_i16(a,uint32(Y+ah)))
if base.I64_extend_i32_s(ai<<(uint(4-b)%32))<=S*aL{goto A
}
B:ak=t
C:t=ak
u=u+2
k=k+1
goto u
w:bk=int64(*_u8(a,uint32(g+h)))
S=bk
goto x
y:a2=int32(*_u8(a,uint32(g+i)))
ag=a2
goto z
A:bl=int64(*_i16(a,uint32(X+ah)))
if g!=0{goto D
}
aj=a1
E:aM=base.I64_extend_i32_s((ac<<(uint(b)%32)>>(uint(ac)%32)+base.I32_extend16_s(aj))>>(uint(b)%32))+aL
if aM<= -32768{goto F
}
T=aM
G:if 32767<=T{goto H
}
aN=T
I:w=base.I32_wrap_i64(bl*(S*aN)>>(uint(base.I64_extend_i32_u(21-b))%64))
*_i32(a,uint32(l3+v))=c^w-c
*_i32(a,uint32(l4+v))=(ag*ai+16)>>5*w>>(uint(b)%32)^c-c
if w!=0{ak=k
goto C
}
goto B
D:aj=a0
goto E
F:T= -32768
goto G
H:aN=32767
goto I
g:base.MemoryFill(m,l3,int32(0),y)
goto h
i:base.MemoryFill(m,l4,int32(0),y)
goto j
m:B=int32(*_u16(a,uint32(A)))
C=base.I32_extend16_s(B)<<2
am= *_i32(a,uint32(l0+C))
d=am>>31
aO=base.I64_extend_i32_s(am^d-d)
an=base.B2i32(B!=0)<<1
ao=int32(*_i16(a,uint32(Y+an)))
if aO<<(uint(base.I64_extend_i32_u(b+z))%64)<base.I64_extend_i32_s(ao){goto J
}
bm=int64(*_i16(a,uint32(X+an)))
if B!=0{goto K
}
ap=a4
L:aP=aO+base.I64_extend_i32_s((z<<(uint(b)%32)>>(uint(z)%32)+base.I32_extend16_s(ap))>>(uint(b)%32))
if aP<= -32768{goto M
}
U=aP
N:if 32767<=U{goto O
}
aQ=U
P:aR=bm*aQ>>(uint(base.I64_extend_i32_u(16-b))%64)
if aR!=0{aq=base.I32_wrap_i64(aR)
*_i32(a,uint32(l3+C))=d^aq-d
*_i32(a,uint32(l4+C))=ao*aq>>(uint(b)%32)^d-d
l=n+1
goto k
}
J:n=n+1
A=A+2
goto l
K:ap=a3
goto L
M:U= -32768
goto N
O:aQ=32767
goto P
q:aC= *_i32(a,uint32(l2)+48)
bf= *_i32(a,uint32(l2)+44)
bg= *_i32(a,uint32(l2)+68)
bh= *_i32(a,uint32(l6))
aD=0
K=2
L=l1<<(uint(K)%32)
aE=base.B2i32(L==aD)
if aE==aD{goto Q
}
R:if aE==0{goto S
}
T:N=0
O=l1<<2
aF=base.B2i32(O==N)
if aF==N{goto U
}
V:if aF==0{goto W
}
X:bi=int32(*_u16(a,uint32(aC)+2))
bj=int32(*_u16(a,uint32(aC)))
q=N
Y:r=q
P=bh+q<<1
Z:if r<l1{goto aa
}
*_u16(a,uint32(l5))=uint16(q)
goto r
p:as= *_i32(a,uint32(l2)+48)
ba= *_i32(a,uint32(l2)+44)
bb= *_i32(a,uint32(l2)+68)
bc= *_i32(a,uint32(l6))
at=0
au=1
E=l1<<2
av=base.B2i32(E==at)
if av==at{goto ab
}
ac:if av==0{goto ad
}
ae:F=0
G=l1<<2
aw=base.B2i32(G==F)
if aw==F{goto af
}
ag:if aw==0{goto ah
}
ai:bd=int32(*_u16(a,uint32(as)+2))
be=int32(*_u16(a,uint32(as)))
o=F
aj:p=o
H=bc+o<<1
ak:if p<l1{goto al
}
*_u16(a,uint32(l5))=uint16(o)
return
o:a6= *_i32(a,uint32(l2)+48)
a7= *_i32(a,uint32(l2)+44)
a8= *_i32(a,uint32(l2)+68)
a9= *_i32(a,uint32(l6))
D=0
Fn27452(m,l0,l1,a6,a7,l3,l4,a8,l5,a9,D,D,D)
a=m.M
return
ab:base.MemoryFill(m,l3,int32(0),E)
goto ac
ad:base.MemoryFill(m,l4,int32(0),E)
goto ae
af:base.MemoryFill(m,l3,int32(0),G)
goto ag
ah:base.MemoryFill(m,l4,int32(0),G)
goto ai
al:I=int32(*_u16(a,uint32(H)))
J=base.I32_extend16_s(I)<<2
ax= *_i32(a,uint32(l0+J))
e=ax>>31
aS=base.I64_extend_i32_s(ax^e-e)
ay=base.B2i32(I!=0)<<1
az=int32(*_i16(a,uint32(bb+ay)))
if aS<<(uint(base.I64_extend_i32_u(int32(2)))%64)<base.I64_extend_i32_s(az){goto am
}
bn=int64(*_i16(a,uint32(ba+ay)))
if I!=0{goto an
}
aA=be
ao:aT=aS+base.I64_extend_i32_s((1+base.I32_extend16_s(aA))>>(uint(au)%32))
if aT<= -32768{goto ap
}
V=aT
aq:if 32767<=V{goto ar
}
aU=V
as:aV=bn*aU>>(uint(base.I64_extend_i32_u(int32(15)))%64)
if aV!=0{aB=base.I32_wrap_i64(aV)
*_i32(a,uint32(l3+J))=e^aB-e
*_i32(a,uint32(l4+J))=az*aB>>(uint(au)%32)^e-e
o=p+1
goto aj
}
am:p=p+1
H=H+2
goto ak
an:aA=bd
goto ao
ap:V= -32768
goto aq
ar:aU=32767
goto as
Q:base.MemoryFill(m,l3,int32(0),L)
goto R
S:base.MemoryFill(m,l4,int32(0),L)
goto T
U:base.MemoryFill(m,l3,int32(0),O)
goto V
W:base.MemoryFill(m,l4,int32(0),O)
goto X
aa:Q=int32(*_u16(a,uint32(P)))
R=base.I32_extend16_s(Q)<<2
aG= *_i32(a,uint32(l0+R))
f=aG>>31
aW=base.I64_extend_i32_s(aG^f-f)
aH=base.B2i32(Q!=0)<<1
aI=int32(*_i16(a,uint32(bg+aH)))
if aW<<(uint(base.I64_extend_i32_u(int32(3)))%64)<base.I64_extend_i32_s(aI){goto at
}
bo=int64(*_i16(a,uint32(bf+aH)))
if Q!=0{goto au
}
aJ=bj
av:aX=aW+base.I64_extend_i32_s((2+base.I32_extend16_s(aJ))>>(uint(K)%32))
if aX<= -32768{goto aw
}
W=aX
ax:if 32767<=W{goto ay
}
aY=W
az:aZ=bo*aY>>(uint(base.I64_extend_i32_u(int32(14)))%64)
if aZ!=0{aK=base.I32_wrap_i64(aZ)
*_i32(a,uint32(l3+R))=f^aK-f
*_i32(a,uint32(l4+R))=aI*aK>>(uint(K)%32)^f-f
q=r+1
goto Y
}
at:r=r+1
P=P+2
goto Z
au:aJ=bi
goto av
aw:W= -32768
goto ax
ay:aY=32767
goto az
}
func Fn29124(m*base.Module,l0 int32){a:=m.M
var c,k,l,d,n,o,e,f,g,h,s,i,b,t,u,p int32
var v,q,w int32
var j,r int64
c=0
k= *_i32(a,uint32(l0)+uint32(_consts[154]))
if c<k{l=k
}else{l=c
}
d= *_i32(a,uint32(l0)+uint32(_consts[155]))
n=0
if n<d{o=d
}else{o=n
}
e=21276
f=c
for{if f!=l{g=o
h=e
for{if g!=0{s= *_i32(a,uint32(l0)+uint32(_consts[156]))
i=s+h
b=i+2484
if b!=0{t= *_i32(a,uint32(b))
Fn26114(m,t)
a=m.M
j=0
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
}else{}
u=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if u!=0{p= *_i32(a,uint32(i))
if p!=0{v= *_i32(a,uint32(p-4))
Fn38023(m,v)
a=m.M
}else{}
*_i32(a,uint32(i))=0
}else{}
g=g-1
h=h+23792
continue
}
break
break
}
e=e+d*23792
f=f+1
continue
}
break
break
}
*_i64(a,uint32(l0)+uint32(_consts[154]))=0
q= *_i32(a,uint32(l0)+uint32(_consts[158]))
if q!=0{w= *_i32(a,uint32(q-4))
Fn38023(m,w)
a=m.M
}else{}
r=0
*_i64(a,uint32(l0)+uint32(_consts[159]))=r
*_i64(a,uint32(l0)+uint32(_consts[158]))=r
return
}
func Fn29176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,o,t,c,d,e,u,v,p,w,f,g,h,x,y,i int32
var q,r,s,j,k,l,n,z int32
b=l2*l3
o=4
if b!=0{goto c
}
d:c=b*o
d=Fn26112(m,c)
a=m.M
if d==0{goto a
}
if c!=0{goto e
}
f:e=d
g: *_i32(a,uint32(l1)+4)=e
if e==0{goto h
}
i:p=128
if b!=0{goto j
}
k:f=b*p
g=Fn26112(m,f)
a=m.M
if g==0{goto b
}
if f!=0{goto l
}
m:h=g
n: *_i32(a,uint32(l1))=h
if h==0{goto o
}
p:i=0
if i<l2{goto q
}
q=i
r:r=0
if r<l3{goto s
}
s=r
t:j=i
k=68
u:if q==j{goto v
}
l=k
n=s
w:if n!=0{goto x
}
j=j+1
k=k+l3<<7
goto u
a:e=0
goto g
c:t=base.I32_div_u_s(int32(2147418101),b)
if uint32(t)<uint32(o){goto a
}
goto d
e:base.MemoryFill(m,d,int32(0),c)
goto f
h:u= *_i32(a,uint32(l0)+44)
Fn26098(m,u,2,8458829,0)
a=m.M
v=m.ExcPending
if v==0{goto i
}
y:return
b:h=0
goto n
j:w=base.I32_div_u_s(int32(2147418101),b)
if uint32(w)<uint32(p){goto b
}
goto k
l:base.MemoryFill(m,g,int32(0),f)
goto m
o:x= *_i32(a,uint32(l0)+44)
Fn26098(m,x,2,8543069,0)
a=m.M
y=m.ExcPending
if y!=0{goto y
}
goto p
q:q=l2
goto r
s:s=l3
goto t
v:return
x:z= *_i32(a,uint32(l1))
*_i32(a,uint32(z+l))= -1
l=l+128
n=n-1
goto w
}
func Fn29190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,f,b,d,g,p int32
var e,q,r,h,i,s,t,j,u,v,w,x,k,l,n,o float64
c=0
*_i64(a,uint32(l3)+8)=0
*_i32(a,uint32(l3))=c
if c<l2{f=l2
}else{f=c
}
b=l1
d=c
e=float64(0)
for{if f!=d{q= *_f64(a,uint32(l0))
r= *_f64(a,uint32(l0)+16)
h= *_f64(a,uint32(b))
i= *_f64(a,uint32(b+8))
s= *_f64(a,uint32(l0)+24)
t= *_f64(a,uint32(b+16))
j=base.F64_sub(base.F64_add(q,base.F64_add(base.F64_mul(r,h),base.F64_mul(i,s))),t)
u= *_f64(a,uint32(l0)+8)
v= *_f64(a,uint32(l0)+32)
w= *_f64(a,uint32(l0)+40)
x= *_f64(a,uint32(b+24))
k=base.F64_sub(base.F64_add(u,base.F64_add(base.F64_mul(v,h),base.F64_mul(i,w))),x)
l=base.F64_add(base.F64_mul(j,j),base.F64_mul(k,k))
if base.F64_lt(l,float64(1.5625))!=0{g= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=g+1
n=base.F64_add(l,e)
*_f64(a,uint32(l3)+8)=n
p= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(p+g<<2))=d
o=n
}else{o=e
}
b=b+32
d=d+1
e=o
continue
}
break
break
}
return
}
func Fn29257(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,k,b,l,n,o,p,q,r,c,s,t int32
var u,v,w,d,x,y,z,A,B,C,e,D int32
f= *_i32(a,uint32(l0))
g= -1024
h=int32(*_i16(a,uint32(l1)+2))
i=(h+7)>>3
if i<=g{j=g
}else{j=i
}
k=j-1023
if k<f{b=f
}else{b=k
}
*_i32(a,uint32(l0))=b
l= *_i32(a,uint32(l0)+8)
n= -1024
o=int32(*_i16(a,uint32(l1)))
p=(o+7)>>3
if p<=n{q=n
}else{q=p
}
r=q-1023
if r<l{c=l
}else{c=r
}
*_i32(a,uint32(l0)+8)=c
s= *_i32(a,uint32(l0)+4)
t=1024
u=h>>3
if t<=u{v=t
}else{v=u
}
w=v+1023
if s<w{d=s
}else{d=w
}
if d<b{x=b
}else{x=d
}
*_i32(a,uint32(l0)+4)=x
y= *_i32(a,uint32(l0)+12)
z=1024
A=o>>3
if z<=A{B=z
}else{B=A
}
C=B+1023
if y<C{e=y
}else{e=C
}
if e<c{D=c
}else{D=e
}
*_i32(a,uint32(l0)+12)=D
return
}
func Fn29280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,b,f,u,v,g,w,d,h,i,j,x,y,e,k,l int32
var n,o,z,p,A,q,r,s,B,C,D,c int32
var E int64
t=m.G0
b=t-16
m.G0=b
f=int32(*_u8(a,uint32(l1)+8))
if f==4{c=0
}else{E=int64(*_i32(a,uint32(l1)+24))
u= *_i32(a,uint32(l1)+12)
v=int32(*_u16(a,uint32(l0)+2))
g= *_i32(a,uint32(l1))
w=int32(*_u16(a,uint32(g)+2))
d=v-w
*_u16(a,uint32(b)+14)=uint16(d)
h=15
i=base.I32_extend16_s(d)>>(uint(h)%32)
j=d^i-i
x=int32(*_u16(a,uint32(l0)))
y=int32(*_u16(a,uint32(g)))
e=x-y
*_u16(a,uint32(b)+12)=uint16(e)
k=base.I32_extend16_s(e)>>(uint(h)%32)
l=e^k-k
switch f{case 0:n=b+12
o=l1+16
z= *_i32(a,uint32(o))
p=int32(*_i16(a,uint32(n)))
A= *_i32(a,uint32(z+p<<2))
if p!=0{q=8
}else{q=0
}
r=int32(*_i16(a,uint32(n)+2))
s=2
B= *_i32(a,uint32(u+q+base.B2i32(r!=0)<<(uint(s)%32)))
C= *_i32(a,uint32(o)+4)
D= *_i32(a,uint32(C+r<<(uint(s)%32)))
c=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(A+B+D)*E- -8192)>>14))
case 1:c=(base.I32_extend16_s(j)+base.I32_extend16_s(l))>>2
default:c=0
case 3:c=(base.I32_extend16_s(j)+base.I32_extend16_s(l))>>3
}
}
m.G0=b+16
return c
}
func Fn29345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,b,i,c,d,j,k,f,l,g,n,o,p int32
var q int64
e=0
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l1)+uint32(_consts[160]))
c= *_i32(a,uint32(i))
*_i32(a,uint32(b)+4)=e
d=c+68
j=int32(*_u8(a,uint32(c)+75))
if j!=0{goto b
}
f=e
c: *_i32(a,uint32(d))=f
if l4==24{goto d
}
if 3<uint32((l4-19)&255){goto a
}
g=int32(base.Ui32(int32(19398656))>>(uint(l4)%32))&1
Fn29346(m,l0,l1,l2,d,l3,b+8,b+4,g)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
o= *_i32(a,uint32(b+8+int32(base.Ui32(int32(77594624))>>(uint(l4)%32))&4))
*_i32(a,uint32(c+g<<2)+8)=o
a:p= *_i32(a,uint32(b)+4)
m.G0=b+16
return p
b:k= *_i32(a,uint32(l1)+uint32(_consts[161]))
f=k
goto c
d:Fn29346(m,l0,l1,l2,d,l3,b+8,b+4,2)
a=m.M
l=m.ExcPending
if l==0{q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=q
goto a
}
e:return 0
}
func Fn29385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var v,e,w,b,d,i,j,x,k,l,c,y,z,n,A,o int32
var B,C,p,D int32
var q,r,E,F,f,s,G,t,H,I,g,J,K,u,L,N int64
var h,O int64
v=m.G0
e=v-80
m.G0=e
w= *_i32(a,uint32(l2)+uint32(_consts[162]))
b=l4+120
d=e+40
i= *_i32(a,uint32(l5))
if i==2147483647{goto a
}
j= *_i32(a,uint32(b))
if j==2147483647{goto a
}
q= *_i64(a,uint32(l5)+8)
if q==9223372036854775807{goto a
}
r= *_i64(a,uint32(b)+8)
if r==9223372036854775807{goto a
}
E= *_i64(a,uint32(l5)+16)
if E==9223372036854775807{goto a
}
F= *_i64(a,uint32(b)+16)
if F!=9223372036854775807{goto e
}
a:x=0
*_u8(a,uint32(d)+32)=uint8(x)
f=9223372036854775807
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=2147483647
f:l=40
base.MemoryCopy(m,e,e+l,l)
c=l4+80
Fn29355(m,l0,l1,l2,l7,l8,c,l10,l9,l3,e)
a=m.M
y=m.ExcPending
if y!=0{goto g
}
z= *_i32(a,uint32(l2)+uint32(_consts[162]))
n= *_i32(a,uint32(c))
if n==2147483647{goto b
}
t= *_i64(a,uint32(c)+8)
if t==9223372036854775807{goto b
}
H= *_i64(a,uint32(c)+16)
if H==9223372036854775807{goto b
}
I=Fn29388(m,z,n,t)
a=m.M
*_i64(a,uint32(c)+16)=I
h:o= *_i32(a,uint32(l4)+80)
if o==2147483647{goto i
}
B= *_i32(a,uint32(l4)+120)
*_i32(a,uint32(l4)+120)=B+o
J= *_i64(a,uint32(l4)+128)
K= *_i64(a,uint32(l4)+88)
*_i64(a,uint32(l4)+128)=J+K
C= *_i32(a,uint32(l2)+uint32(_consts[162]))
p= *_i32(a,uint32(b))
if p==2147483647{goto c
}
u= *_i64(a,uint32(b)+8)
if u==9223372036854775807{goto c
}
L= *_i64(a,uint32(b)+16)
if L==9223372036854775807{goto c
}
N=Fn29388(m,C,p,u)
a=m.M
*_i64(a,uint32(b)+16)=N
d:O= *_i64(a,uint32(l4)+96)
*_i64(a,uint32(l4+base.B2i32(l10!=1)<<4+l6<<3)+224)=O
m.G0=e+80
return
e:s=q-r
*_i64(a,uint32(d)+8)=s
k=i-j
*_i32(a,uint32(d))=k
G=Fn29388(m,w,k,s)
a=m.M
*_i64(a,uint32(d)+16)=G
goto f
g:return
b:A=0
*_u8(a,uint32(c)+32)=uint8(A)
g=9223372036854775807
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=2147483647
goto h
i: *_i64(a,uint32(l4)+136)=9223372036854775807
goto d
c:D=0
*_u8(a,uint32(b)+32)=uint8(D)
h=9223372036854775807
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=2147483647
goto d
}
func Fn29455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,y,d,z,A,h,B,i,j,k,l,C,n,o,p,D float64
var E,F,G,H,I,J,K,L,q,N,O,r,s,P,Q,e float64
var b,t,f,R,u,v,S,T,w,g,x float64
var U int32
c= *_f64(a,uint32(l0)+64)
y= *_f64(a,uint32(l0)+160)
d=base.F64_mul(c,y)
*_f64(a,uint32(l4)+72)=d
z= *_f64(a,uint32(l4)+80)
*_f64(a,uint32(l4)+80)=base.F64_add(d,z)
A= *_f64(a,uint32(l4)+88)
*_f64(a,uint32(l4)+88)=base.F64_add(base.F64_abs(d),A)
if base.F64_gt(c,float64(0.05))!=0{h= *_f64(a,uint32(l0)+136)
B= *_f64(a,uint32(l0)+128)
i=base.F64_div(base.F64_abs(h),base.F64_add(base.F64_abs(B),float64(1e-06)))
j=base.F64_mul(base.F64_convert_i32_s(l5),h)
if base.F64_gt(j,i)!=0{k=i
}else{k=j
}
l= *_f64(a,uint32(l0)+120)
C= *_f64(a,uint32(l0)+112)
n=base.F64_div(base.F64_abs(l),base.F64_add(base.F64_abs(C),float64(1e-06)))
o=base.F64_mul(base.F64_convert_i32_s(l6),l)
if base.F64_lt(n,o)!=0{p=n
}else{p=o
}
D= *_f64(a,uint32(l4)+32)
*_f64(a,uint32(l4)+32)=base.F64_add(base.F64_mul(c,k),base.F64_add(base.F64_mul(c,p),D))
}else{}
E= *_f64(a,uint32(l0)+40)
F= *_f64(a,uint32(l4)+96)
*_f64(a,uint32(l4)+96)=base.F64_add(E,F)
G= *_f64(a,uint32(l0)+72)
H= *_f64(a,uint32(l4)+104)
*_f64(a,uint32(l4)+104)=base.F64_add(G,H)
I= *_f64(a,uint32(l0)+168)
J= *_f64(a,uint32(l4)+112)
*_f64(a,uint32(l4)+112)=base.F64_add(I,J)
K= *_f64(a,uint32(l0)+24)
L= *_f64(a,uint32(l4)+120)
*_f64(a,uint32(l4)+120)=base.F64_add(K,L)
q= *_f64(a,uint32(l0)+192)
if base.F64_gt(base.F64_abs(q),float64(1e-06))!=0{U= *_i32(a,uint32(l4)+136)
*_i32(a,uint32(l4)+136)=U+1
N= *_f64(a,uint32(l4)+128)
*_f64(a,uint32(l4)+128)=base.F64_add(q,N)
}else{}
if l1!=0{}else{O= *_f64(a,uint32(l4)+56)
*_f64(a,uint32(l4)+64)=O
r=Fn29425(m,l0)
a=m.M
s=float64(1)
P= *_f64(a,uint32(l0)+56)
Q= *_f64(a,uint32(l0)+64)
e=base.F64_mul(base.F64_sub(P,Q),float64(0.5))
if base.F64_gt(e,s)!=0{b=s
}else{if base.F64_lt(e,float64(0))==0{b=e
}else{b=float64(0)
}
}
t=base.F64_add(base.F64_mul(base.F64_sub(float64(1),r),b),r)
if base.F64_gt(b,t)!=0{f=b
}else{f=t
}
*_f64(a,uint32(l4)+56)=f
R= *_f64(a,uint32(l4)+40)
*_f64(a,uint32(l4)+40)=base.F64_mul(f,R)
if l2+l3<3{}else{u= *_f64(a,uint32(l4)+48)
v=Fn29425(m,l0)
a=m.M
S= *_f64(a,uint32(l0)+56)
T= *_f64(a,uint32(l0)+64)
w=base.F64_sub(S,T)
if base.F64_lt(v,w)!=0{g=v
}else{g=w
}
if base.F64_lt(u,g)!=0{x=u
}else{x=g
}
*_f64(a,uint32(l4)+48)=x
}
}
return
}
func Fn29514(m*base.Module,l0 int32)int32{a:=m.M
var E,F,h,l,n,o,p,i,q,r,s int32
var t,G,c,u,H,b,I,v,w,j,x,y int64
var k,d,e,f,z,g,A,B,C,D float64
E= *_i32(a,uint32(l0)+uint32(_consts[163]))
if E==0{goto c
}
k= *_f64(a,uint32(l0)+uint32(_consts[166]))
d=base.F64_add(base.F64_add(k,k),float64(-16))
u=base.I64_reinterpret_f64(d)
o=base.I32_wrap_i64(int64(uint64(u)>>52))&2047
if uint32(o)<=1074{goto d
}
B=d
e:C=B
f:p=base.I32_trunc_sat_f64_s(C)
if p<=32{goto g
}
i=p
h:H=int64(*_i32(a,uint32(l0)+uint32(_consts[167])))
D=base.F64_mul(k,float64(0.5))
q= *_i32(a,uint32(l0)+uint32(_consts[168]))
if base.F64_gt(D,base.F64_convert_i32_s(q))!=0{goto i
}
r=i
j:b=H*base.I64_extend_i32_s(r+16)>>4
a:s= *_i32(a,uint32(l0)+uint32(_consts[169]))
if s!=0{goto k
}
j=b
l:x=int64(*_i32(a,uint32(l0)+uint32(_consts[170])))
if j<x{goto m
}
y=x
n:return base.I32_wrap_i64(y)
c:F= *_i32(a,uint32(l0))
t= *_i64(a,uint32(F)+uint32(_consts[164]))
if t<=4294967295{goto o
}
c=2147483647
p:h= *_i32(a,uint32(l0)+uint32(_consts[165]))
if h<2{b=c
goto a
}
if 536870910<c{b=c
goto a
}
l=3
if uint32(l)<=uint32(h){goto q
}
n=h
r:b=c<<(uint(base.I64_extend_i32_u(n-1))%64)
goto a
o:G=base.I64_div_s(t,int64(2))
c=base.I64_extend32_s(G)
goto p
q:n=l
goto r
d:if uint32(o)<=1021{goto s
}
e=base.F64_abs(d)
f=base.F64_sub(base.F64_add(base.F64_add(e,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),e)
if base.F64_gt(f,float64(0.5))!=0{goto t
}
z=base.F64_add(e,f)
if base.F64_le(f,float64(-0.5))==0{g=z
goto b
}
g=base.F64_add(z,float64(1))
b:if u<0{goto u
}
A=g
v:B=A
goto e
s:C=base.F64_mul(d,float64(0))
goto f
t:g=base.F64_add(base.F64_add(e,f),float64(-1))
goto b
u:A=base.F64_neg(g)
goto v
g:i=32
goto h
i:r=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(i*q),D))
goto j
k:I=int64(*_i32(a,uint32(l0)+uint32(_consts[167])))
v=base.I64_div_s(I*base.I64_extend_i32_u(s),int64(100))
if b<v{goto w
}
w=v
x:j=w
goto l
w:w=b
goto x
m:y=j
goto n
}
func Fn29533(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,f,g,h,i int64
var j,k,l,n,o,b,s,c,d,p,t,u,q,v,w,r int32
if l0==0{r=0
i=0
}else{e=245727
f=base.I64_extend_i32_u(l2)
g=base.I64_div_u_s(f*f<<(uint(base.I64_extend_i32_u(l1+10))%64)+l0>>1,l0)
if uint64(e)<=uint64(g){h=e
}else{h=g
}
j=base.I32_wrap_i64(h)
k=2
l=int32(uint32(j)>>(uint(k)%32))+8
n=base.I32_clz(l)
o=28-n
b=o<<5|int32(uint32(l)>>(uint(o)%32))&7<<(uint(k)%32)
s= *_i32(a,uint32(b)+uint32(_consts[171]))
c=10
d=(j-s)<<(uint(c)%32)>>(uint(30-n)%32)
p=1024-d
t= *_i32(a,uint32(b)+uint32(_consts[172]))
u= *_i32(a,uint32(b)+uint32(_consts[173]))
q=1
v= *_i32(a,uint32(b)+uint32(_consts[174]))
w= *_i32(a,uint32(b)+uint32(_consts[175]))
r=int32(int64((p*t+d*u)>>(uint(c)%32)<<(uint(l1)%32))+int64(q))>>(uint(q)%32)
i=(l0*base.I64_extend_i32_s((p*v+d*w)>>(uint(c)%32))+512)>>10
}
*_i64(a,uint32(l4))=i
*_i32(a,uint32(l3))=r
return
}
func Fn29550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var H,b,I,J,k,f,K,L,c,d,e,l,n,o,p,N int32
var q,r,g,s,t,h,u,v,w,O,x,y,i,z,A,B int32
var C,D,P,Q,R,S,T,U,V,W,X,Y,Z,E,aa,ab int32
var F int32
var ac,G,j,ad int64
H=m.G0
b=H-16
m.G0=b
I= *_i32(a,uint32(l0)+uint32(_consts[176]))
J=int32(*_u8(a,uint32(I)+63))
if J!=0{goto b
}
k=384628
c:f= *_i32(a,uint32(l0+k))
if f!=0{goto d
}
F=1
e:m.G0=b+16
return F
b:k=384636
goto c
d:K= *_i32(a,uint32(l2)+24)
L= *_i32(a,uint32(l2)+20)
c=int32(*_u8(a,uint32(K+(l3<<2+24791040+L<<1))))
d=int32(*_u8(a,uint32(c)+uint32(_consts[177])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[178])))
l=b+12
n=b+8
o= *_i32(a,uint32(l1)+uint32(_consts[179]))
if 0<=o{goto f
}
N=int32(*_u8(a,uint32(c)+uint32(_consts[178])))
q=1
r= *_i32(a,uint32(l1+248))
g=N-(q<<(uint(r)%32)>>(uint(q)%32)-o)>>(uint(r)%32)
if uint32(g)<uint32(e){goto g
}
s=e
h:t=0
if t<=g{goto i
}
h=t
j:u= *_i32(a,uint32(l1)+uint32(_consts[180]))
if 0<=u{C=d
D=h
goto k
}
v=h
w=u
l:O=int32(*_u8(a,uint32(c)+uint32(_consts[177])))
x=1
y= *_i32(a,uint32(l1+244))
i=O-(x<<(uint(y)%32)>>(uint(x)%32)-w)>>(uint(y)%32)
if uint32(i)<uint32(d){goto m
}
z=d
n:A=0
if A<=i{goto o
}
B=A
p:C=B
D=v
k: *_i32(a,uint32(l))=C
*_i32(a,uint32(n))=D
q:P= *_i32(a,uint32(l1)+24)
Q= *_i32(a,uint32(l1)+40)
R= *_i32(a,uint32(l2)+28)
S= *_i32(a,uint32(l2)+44)
T= *_i32(a,uint32(b)+8)
U= *_i32(a,uint32(b)+12)
V=Fn29554(m,l0,l1,P,Q,R,S,c,e,d,T,U)
a=m.M
W=m.ExcPending
if W!=0{goto r
}
ac=int64(*_i32(a,uint32(l1)+uint32(_consts[162])))
G=4
X= *_i32(a,uint32(l1)+uint32(_consts[181]))
Y=int32(*_u8(a,uint32(l3)+uint32(_consts[182])))
if l4<=base.I64_extend_i32_u(X<<(uint(Y+7)%32)){j=G
goto a
}
Z= *_i32(a,uint32(l1)+uint32(_consts[183]))
E=f<<2
aa= *_i32(a,uint32(E)+uint32(_consts[184]))
if Z<aa{j=G
goto a
}
ab= *_i32(a,uint32(E)+uint32(_consts[185]))
j=base.I64_extend_i32_s(ab<<2)
a:ad=int64(*_i32(a,uint32(f<<2)+uint32(_consts[186])))
F=base.B2i32(l4==9223372036854775807)|base.B2i32(base.I64_extend_i32_u(V)<<11+(ac*base.I64_extend_i32_s(l5)+256)>>9<=ad*(l4*j)>>6)
goto e
f:p= *_i32(a,uint32(l1)+uint32(_consts[180]))
if p<0{v=e
w=p
goto l
}
*_i32(a,uint32(n))=e
*_i32(a,uint32(l))=d
goto q
g:s=g
goto h
i:h=s
goto j
m:z=i
goto n
o:B=z
goto p
r:return 0
}
func Fn29621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var e,f,v,g,h,b,i,j,c,k,l,n,w,o,p,d int32
var q,r,s,t,u int32
e= *_i32(a,uint32(l0)+uint32(_consts[179]))
if 0<=e{goto d
}
if l5!=0{goto e
}
a: *_i32(a,uint32(l7))=l4
*_i32(a,uint32(l6))=l3
return
b: *_i32(a,uint32(l6))=t
*_i32(a,uint32(l7))=u
return
c:w=int32(*_u8(a,uint32(l2)+uint32(_consts[187])))
o=1
p= *_i32(a,uint32(l0+l1*1336+244))
d=w-(o<<(uint(p)%32)>>(uint(o)%32)-n)>>(uint(p)%32)
if d<l3{goto f
}
q=l3
g:r=0
if r<=d{goto h
}
s=r
i:t=s
u=l
goto b
e:v=int32(*_u8(a,uint32(l2)+uint32(_consts[188])))
g=1
h= *_i32(a,uint32(l0+l1*1336+248))
b=v-(g<<(uint(h)%32)>>(uint(g)%32)-e)>>(uint(h)%32)
if b<l4{goto j
}
i=l4
k:j=0
if j<=b{goto l
}
c=j
m:k= *_i32(a,uint32(l0)+uint32(_consts[180]))
if 0<=k{t=l3
u=c
goto b
}
l=c
n=k
goto c
d:if l5==0{goto a
}
f= *_i32(a,uint32(l0)+uint32(_consts[180]))
if 0<=f{goto a
}
l=l4
n=f
goto c
j:i=b
goto k
l:c=i
goto m
f:q=d
goto g
h:s=q
goto i
}
func Fn29680(m*base.Module,l0 int32){a:=m.M
var G,H,I,o,p,b,J,K,q,r,L,s,n int32
var t,c,d,e,f,u,g,v,w,h,x,y,i,j,k,z float64
var l,A,B,C float64
var D,E,N,F int64
G= *_i32(a,uint32(l0)+uint32(_consts[189]))
H= *_i32(a,uint32(l0)+uint32(_consts[165]))
I= *_i32(a,uint32(l0)+uint32(_consts[190]))
o=13568
p= *_i32(a,uint32(l0)+uint32(_consts[191]))
b=G+H*I*o+p*o
J= *_i32(a,uint32(l0)+uint32(_consts[170]))
*_i32(a,uint32(b)+532)=J
t= *_f64(a,uint32(l0)+uint32(_consts[166]))
K= *_i32(a,uint32(b)+uint32(_consts[192]))
c=base.F64_div(t,base.F64_convert_i32_s(K))
*_f64(a,uint32(b)+uint32(_consts[193]))=c
D= *_i64(a,uint32(b)+uint32(_consts[194]))
d=base.F64_div(base.F64_convert_i64_s(D),c)
E=base.I64_reinterpret_f64(d)
q=base.I32_wrap_i64(int64(uint64(E)>>52))&2047
if uint32(q)<=1074{goto d
}
w=d
e:h=w
f:if base.F64_ge(h,float64(2.147483647e+09))!=0{goto g
}
x=h
h:r=base.I32_trunc_sat_f64_s(x)
*_i32(a,uint32(b)+524)=r
if p==0{n=r
goto a
}
L= *_i32(a,uint32(b-96))
y=base.F64_div(t,base.F64_convert_i32_s(L))
if base.F64_lt(y,c)!=0{goto i
}
n=base.I32_trunc_sat_f64_s(h)
a: *_i32(a,uint32(b)+uint32(_consts[195]))=n
return
d:if uint32(q)<=1021{goto j
}
e=base.F64_abs(d)
f=base.F64_sub(base.F64_add(base.F64_add(e,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),e)
if base.F64_gt(f,float64(0.5))!=0{goto k
}
u=base.F64_add(e,f)
if base.F64_le(f,float64(-0.5))==0{g=u
goto b
}
g=base.F64_add(u,float64(1))
b:if E<0{goto l
}
v=g
m:w=v
goto e
j:h=base.F64_mul(d,float64(0))
goto f
k:g=base.F64_add(base.F64_add(e,f),float64(-1))
goto b
l:v=base.F64_neg(g)
goto m
g:x=float64(2.147483647e+09)
goto h
i:N= *_i64(a,uint32(b-88))
i=base.F64_div(base.F64_convert_i64_s(D-N),base.F64_sub(c,y))
F=base.I64_reinterpret_f64(i)
s=base.I32_wrap_i64(int64(uint64(F)>>52))&2047
if uint32(s)<=1074{goto n
}
B=i
o:C=B
p:n=base.I32_trunc_sat_f64_s(C)
goto a
n:if uint32(s)<=1021{goto q
}
j=base.F64_abs(i)
k=base.F64_sub(base.F64_add(base.F64_add(j,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),j)
if base.F64_gt(k,float64(0.5))!=0{goto r
}
z=base.F64_add(j,k)
if base.F64_le(k,float64(-0.5))==0{l=z
goto c
}
l=base.F64_add(z,float64(1))
c:if F<0{goto s
}
A=l
t:B=A
goto o
q:C=base.F64_mul(i,float64(0))
goto p
r:l=base.F64_add(base.F64_add(j,k),float64(-1))
goto c
s:A=base.F64_neg(l)
goto t
}
func Fn30153(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,n,e,o,f,p,g,q,h,r,i,s,j,t,b int64
var k,l int32
c=0
*_i64(a,uint32(l0)+20)=c
*_i64(a,uint32(l0))=c
*_i32(a,uint32(l0)+12)=l2
if l2==0{b=c
}else{d=int64(*_u8(a,uint32(l1)))
if l2==1{b=d
}else{n=int64(*_u8(a,uint32(l1)+1))
e=n<<8|d
if l2==2{b=e
}else{o=int64(*_u8(a,uint32(l1)+2))
f=o<<16|e
if l2==3{b=f
}else{p=int64(*_u8(a,uint32(l1)+3))
g=p<<24|f
if l2==4{b=g
}else{q=int64(*_u8(a,uint32(l1)+4))
h=q<<32|g
if l2==5{b=h
}else{r=int64(*_u8(a,uint32(l1)+5))
i=r<<40|h
if l2==6{b=i
}else{s=int64(*_u8(a,uint32(l1)+6))
j=s<<48|i
if l2==7{b=j
}else{t=int64(*_u8(a,uint32(l1)+7))
b=t<<56|j
}
}
}
}
}
}
}
}
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=l1
k=8
if uint32(k)<=uint32(l2){l=k
}else{l=l2
}
*_i32(a,uint32(l0)+16)=l
return
}
func Fn30688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,v,w,c,i,x,y,b,d,j,z,k,l,e,A int32
var n,B,o,C,p,q,r,D,s,f,E,t,u int32
g=0
if l3<=g{}else{h= *_i32(a,uint32(l0)+112)
if h==0{}else{v= *_i32(a,uint32(l0)+460)
w= *_i32(a,uint32(v)+28)
c=g
for{i=c<<2
x= *_i32(a,uint32(l2+i))
y= *_i32(a,uint32(l1+i))
b=y
d=x
j=h
for{z=int32(*_u8(a,uint32(b)))
k=3
l=int32(uint32(z)>>(uint(k)%32))
e=2
A= *_i32(a,uint32(w+l<<(uint(e)%32)))
n=1
B=int32(*_u8(a,uint32(b+n)))
o=int32(uint32(B)>>(uint(e)%32))
C=int32(*_u8(a,uint32(b+e)))
p=int32(uint32(C)>>(uint(k)%32))
q=A+o<<6+p<<(uint(n)%32)
r=int32(*_u16(a,uint32(q)))
if r!=0{s=r
}else{Fn30693(m,l0,l,o,p)
a=m.M
D=int32(*_u8(a,uint32(q)))
s=D
}
f=1
E=s-f
*_u8(a,uint32(d))=uint8(E)
t=j-f
if t!=0{b=b+3
d=d+f
j=t
continue
}
break
break
}
u=c+1
if u!=l3{c=u
continue
}
break
break
}
}
}
return
}
func Fn30695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,u,v,c,g,w,x,b,d,h,y,i,j,k,z int32
var l,A,n,o,p,B,q,r,C,s,t int32
e=0
if l3<=e{}else{f= *_i32(a,uint32(l0)+112)
if f==0{}else{u= *_i32(a,uint32(l0)+460)
v= *_i32(a,uint32(u)+28)
c=e
for{g=c<<2
w= *_i32(a,uint32(l2+g))
x= *_i32(a,uint32(l1+g))
b=x
d=w
h=f
for{y=int32(*_i16(a,uint32(b)))
i=7
j=y>>(uint(i)%32)
k=2
z= *_i32(a,uint32(v+j<<(uint(k)%32)))
l=int32(*_i16(a,uint32(b+k)))
A=int32(*_i16(a,uint32(b+4)))
n=A>>(uint(i)%32)
o=z+l&-64+n<<1
p=int32(*_u16(a,uint32(o)))
if p!=0{q=p
}else{Fn30700(m,l0,j,l>>6,n)
a=m.M
B=int32(*_u16(a,uint32(o)))
q=B
}
r=1
C=q-r
*_u16(a,uint32(d))=uint16(C)
s=h-r
if s!=0{b=b+6
d=d+2
h=s
continue
}
break
break
}
t=c+1
if t!=l3{c=t
continue
}
break
break
}
}
}
return
}
func Fn31224(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,e,j,k,c,l,n,f,o,p,g,q,r,h,s int32
var t,u,v,d int32
b=0
i= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(i)+uint32(_consts[196]))
j=8
k=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(e,j)
if k==b{d=b
goto a
}
c=i+8219
l=k
b:n=c-11
f= *_i32(a,uint32(n))
o=8
p=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(f,o)
if uint32(l1)<uint32(p){d=b
goto a
}
g= *_i32(a,uint32(n+4))
q=8
if uint32(int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(g,q))<uint32(l1){goto c
}
h= *_i32(a,uint32(c-3))
s=8
t=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(h,s)
u=l1-p
if uint32(t)<=uint32(u^-1){goto d
}
v=0
e:d=v
a:return d
c:r=l-1
if r==0{d=b
goto a
}
c=c+12
l=r
goto b
d:v=t+u
goto e
}
func Fn31229(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,f,g,l,b,c,n,h,o,p,d,e,u,v,q int32
var i,r,s,t int32
j= *_i32(a,uint32(l1))
if j== -1{goto a
}
k=j+1
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+12)
l=8
b=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(g,l)
if uint32(b)<uint32(k){goto b
}
c=b
c:n=c-b
h= *_i32(a,uint32(f)+16)
o=8
p=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(h,o)
if uint32(n)<uint32(p){goto d
}
r=c
e:s=r
t=0
f: *_i32(a,uint32(l1))=s
return t
a:return 0
b:c=k
goto c
d:d=f+n<<1+20
e=c
g:u=int32(*_u8(a,uint32(d+1)))
v=int32(*_u8(a,uint32(d)))
q=u|v<<8
if q!=0{s=e
t=q
goto f
}
if e== -1{goto h
}
i=e+1
if uint32(0-b+i)<uint32(p){d=d+2
e=i
goto g
}
r=i
goto e
h:return 0
}
func Fn31230(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,n,o,d,i,j,b,e,p,f,g,q,r,k,c,s int32
var t,u,v,l int32
h=l0+20
n= *_i32(a,uint32(l1)+168)
if uint32(n)<uint32(h){goto e
}
f:d= *_i32(a,uint32(l0)+16)
i=16
j= -16711936
b=8
e=int32(uint32((d^base.I32_rotr(d,i))&j)>>(uint(b)%32))^base.I32_rotr(d,b)
p= *_i32(a,uint32(l1)+168)
f= *_i32(a,uint32(l0)+4)
g=int32(uint32((base.I32_rotr(f,i)^f)&j)>>(uint(b)%32))^base.I32_rotr(f,b)
if uint32(g)<20{goto a
}
if uint32(p-l0)<uint32(g){goto a
}
if uint32(e)<=uint32(int32(uint32(g-20)>>1)){goto g
}
a:Fn30746(m,l1,8)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g:r= *_i32(a,uint32(l1)+172)
if r==0{goto c
}
if e==0{goto c
}
k=e
c=h
h:s= *_i32(a,uint32(l1)+180)
t=int32(*_u8(a,uint32(c+1)))
u=int32(*_u8(a,uint32(c)))
if uint32(s)<=uint32(t|u<<8){goto i
}
d:l=k-1
if l!=0{k=l
c=c+2
goto h
}
c:return 0
e:Fn30746(m,l1,8)
a=m.M
o=m.ExcPending
if o==0{goto f
}
b:return 0
i:Fn30746(m,l1,16)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto d
goto d
}
func Fn31286(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,o,e,p,b,f,q,g,r,s,h,t,u,i int32
var v,w,x,y,c,d,z int32
var j int64
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+556)
e=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1330851634,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e!=0{c=e
goto b
}
b=l0+388
f=Fn30831(m,l1,25741344,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!=0{c=f
goto b
}
g=0
*_i32(a,uint32(l0)+484)=g
j=0
*_i64(a,uint32(l0)+476)=j
*_i64(a,uint32(l0)+468)=j
r=65535
*_u16(a,uint32(l0)+488)=uint16(r)
s=int32(*_u16(a,uint32(l0)+388))
if s==g{goto e
}
h=Fn30831(m,l1,25741520,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{c=h
goto b
}
u=int32(*_u16(a,uint32(b)))
if uint32(u)<2{goto f
}
i=Fn30831(m,l1,25741536,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{c=i
goto b
}
w=int32(*_u16(a,uint32(b)))
if uint32(w)<5{c=0
goto b
}
x=Fn30831(m,l1,25741568,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
b:d=c
c:z=m.G0
m.G0=z+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:d=0
goto c
f:d=0
goto c
}
func Fn31704(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var e,i,f,j,b,k,l,n,o,p,q,r,s,g,c,t int32
var u,v,w,x,y,z,A,d int32
var h int64
var B float64
_,_=x,z
e=0
i=m.G0
f=i-32
m.G0=f
j= *_i32(a,uint32(l3))
if e<j{d=e
goto b
}
b= *_i32(a,uint32(l0)+136)
if b==0{goto d
}
k=Fn15043(m,b,25885348,25866540,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto c
}
n=Fn15043(m,b,25885348,25882064,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto c
}
p=Fn15043(m,b,25885348,25880176,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
r=Fn15043(m,b,25885348,25894624,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto d
}
c:g=1
c=f+8
h=0
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c)+16)=h
*_i32(a,uint32(c))=25887940
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+60)
v=m.T0[u].(func(*base.Module,int32,float64,int32,int32)int32)(m,b,l1,g,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto e
}
B= *_f64(a,uint32(c)+8)
*_f64(a,uint32(l2))=B
z=Fn33785(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=g
b:m.G0=f+32
return d
d: *_i32(a,uint32(l3))=16
d=e
goto b
a:return 0
e: *_i32(a,uint32(l3))=5
x=Fn33785(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=0
goto b
}
func Fn31879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,i,j,c,d,k,l,b,n,o,p,q,r,s,t int32
var u,v,w,x,y,f,z,A,B,g int32
_,_=q,s
e=0
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
c=j+ -64
m.G0=c
d=Fn31985(m,l0+12,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l2))
if 0<l{goto c
}
b=Fn34278(m,80)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto e
}
o= *_i32(a,uint32(l2))
if 0<o{goto c
}
*_i32(a,uint32(l2))=7
c:if d!=0{f=e
goto b
}
g=e
f:m.G0=c- -64
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
b:z= *_i32(a,uint32(d))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=f
goto f
e:Fn32002(m,c,d,l0+48,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25837508
q=Fn35514(m,b+16,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35521(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l2))
if u<=0{goto g
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=e
goto b
g:v= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=v+1
f=b
goto b
}
func Fn31902(m*base.Module,l0 int32)int32{a:=m.M
var D,E,F,b,c,n,o,p,q,r,G,s,d,h,H,t int32
var e,u,i,I,J,K,v,w,x,y,z,L,A,f,j,N int32
var B,g,C,O,P,k,Q,R,S,l,T,U,V int32
D=m.G0
E=m.G4
if D-E<65536{goto e
}
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(l0))=25838504
c= *_i32(a,uint32(l0)+4)
if c!=0{goto f
}
g: *_i32(a,uint32(l0)+4)=0
k= *_i32(a,uint32(l0)+8)
if k!=0{goto h
}
i:l= *_i32(a,uint32(l0)+12)
if l!=0{goto j
}
b: *_i64(a,uint32(l0)+8)=0
m.G0=b+16
return l0
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+12)= -1
n= *_i32(a,uint32(c))
o=b+12
p= *_i32(a,uint32(o))
q=p+1
r= *_i32(a,uint32(n)+28)
if r<=q{goto k
}
G= *_i32(a,uint32(n))
s=12
d=G+p*s+s
h=q
l:H= *_i32(a,uint32(d))
if 0<=H{goto m
}
t=h+1
if t<r{d=d+12
h=t
goto l
}
e=0
c:if e!=0{goto n
}
o:C= *_i32(a,uint32(c))
if C!=0{goto p
}
q:Fn33742(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto g
k:e=0
goto c
m: *_i32(a,uint32(o))=h
e=d
goto c
n:u=e
r:i= *_i32(a,uint32(u)+4)
if i!=0{goto s
}
t:v= *_i32(a,uint32(c))
w=b+12
x= *_i32(a,uint32(w))
y=x+1
z= *_i32(a,uint32(v)+28)
if z<=y{goto u
}
L= *_i32(a,uint32(v))
A=12
f=L+x*A+A
j=y
v:N= *_i32(a,uint32(f))
if 0<=N{goto w
}
B=j+1
if B<z{f=f+12
j=B
goto v
}
g=0
d:if g!=0{u=g
goto r
}
goto o
s:I= *_i32(a,uint32(i))
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32))(m,i)
a=m.M
K=m.ExcPending
if K==0{goto t
}
a:return 0
u:g=0
goto d
w: *_i32(a,uint32(w))=j
g=f
goto d
p:Fn35245(m,C)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto q
h:Q= *_i32(a,uint32(k))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto i
j:T= *_i32(a,uint32(l))
U= *_i32(a,uint32(T)+4)
m.T0[U].(func(*base.Module,int32))(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
goto b
}
func Fn32246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,c,t,u,v,h,w,x,i,y,z,f,A,j,k int32
var B,l,n,C,D,g,o,p,E,F,G,d,q,r,H,b int32
e=0
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l1))
if e<t{b=e
goto a
}
u=int32(*_i8(a,uint32(l0+101)))
v=int32(*_i8(a,uint32(l0+119)))
if v<u{goto d
}
h=19
e:if h!=19{goto c
}
w=int32(*_i8(a,uint32(l0+100)))
x=int32(*_i8(a,uint32(l0+119)))
if x<w{goto f
}
i=19
g:if i!=19{goto c
}
y=int32(*_i8(a,uint32(l0)+119))
if y<=0{goto h
}
z= *_i32(a,uint32(l0)+80)
b=z
a:m.G0=c+16
return b
c:f= *(*int32)(unsafe.Add(a,_consts[197]))
A=int32(*_i8(a,uint32(l0)+100))
if A<=0{goto i
}
j=l0+4
j:k= *_i32(a,uint32(j))
B= *_i32(a,uint32(l1))
if B<=0{goto k
}
l:p=2147483647
m:E= *_i32(a,uint32(l1))
if 0<E{b=e
goto a
}
F=int32(*_i8(a,uint32(l0)+101))
if 0<F{goto n
}
d=1
o: *_i32(a,uint32(c)+12)=d
q=p-1
r=d+q
*_i32(a,uint32(c+12))=r
if base.B2i32(q<0)^base.B2i32(r<d)!=0{goto p
}
H= *_i32(a,uint32(c)+12)
b=H
goto a
d:h=1
goto e
f:i=0
goto g
h:b=1970
goto a
i:j=28247200
goto j
k:l= *_i32(a,uint32(f)+8)
if k<l{goto b
}
n=k-l
C= *_i32(a,uint32(f)+4)
if C<=n{goto b
}
D= *_i32(a,uint32(f))
g= *_i32(a,uint32(D+n<<2))
if g==0{goto b
}
if g== -2147483391{goto q
}
o=g>>16
r:p=o
goto m
b: *_i32(a,uint32(l1))=1
goto l
q:o= -1
goto r
n:G= *_i32(a,uint32(l0)+8)
d=G
goto o
p: *_i32(a,uint32(l1))=1
b=0
goto a
}
func Fn32250(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,b,y,z,i,e,A,B,c,C,D,E,F,G int32
var H,j,k,I,l,n,J,K,d,o,p,L,N,O,g,P int32
var q,r,Q,R,h,s,t,u,f int32
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
b=x-16
m.G0=b
if l1!=1{goto g
}
i=0
e=Fn31686(m,l0,i,l2)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
B= *_i32(a,uint32(l2))
if 0<B{f=i
goto a
}
c= *(*int32)(unsafe.Add(a,_consts[197]))
C= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(c)+4)
if C+D-1==e{goto h
}
*_i64(a,uint32(b))=0
j=0
*_i32(a,uint32(b)+8)=j
k=e+1
I= *_i32(a,uint32(l2))
if I<=j{goto i
}
e:L= *_i32(a,uint32(b)+8)
N= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(b))
g= *(*int32)(unsafe.Add(a,_consts[197]))
P= *_i32(a,uint32(l2))
if P<=0{goto j
}
k:t=2147483647
l:u=1
f=O-t+(base.B2i32(N!=u)|base.B2i32(L!=u))
a:m.G0=b+16
return f
f:base.Wasm_trap_unreachable()
for{}
g:y=Fn32131(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z==0{f=y
goto a
}
d:return 0
h:E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+152)
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,3)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
f=G
goto a
i:l= *_i32(a,uint32(c)+8)
if k<l{goto b
}
n=k-l
J= *_i32(a,uint32(c)+4)
if J<=n{goto b
}
K= *_i32(a,uint32(c))
d= *_i32(a,uint32(K+n<<2))
if d==0{goto b
}
o=255
*_i32(a,uint32(b)+8)=d&o
*_i32(a,uint32(b)+4)=int32(uint32(d)>>8)&o
if d== -2147483391{goto m
}
p=d>>16
n: *_i32(a,uint32(b))=p
goto e
b: *_i32(a,uint32(l2))=1
goto e
m:p= -1
goto n
j:q= *_i32(a,uint32(g)+8)
if e<q{goto c
}
r=e-q
Q= *_i32(a,uint32(g)+4)
if Q<=r{goto c
}
R= *_i32(a,uint32(g))
h= *_i32(a,uint32(R+r<<2))
if h==0{goto c
}
if h== -2147483391{goto o
}
s=h>>16
p:t=s
goto l
c: *_i32(a,uint32(l2))=1
goto k
o:s= -1
goto p
}
func Fn32354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,F,o,p,h,q,e,G,j,k,H,l,r,b,s,t int32
var u,d,c,v,w,I,x,y,z,i,g,A,B,J,C,D int32
var E,n int32
f=0
F= *_i32(a,uint32(l0)+8)
o=int32(*_i16(a,uint32(l0)+4))
if o<f{goto e
}
p=o>>5
f:if p<=0{n=f
goto b
}
h=f
q=f
e=f
g:G= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<0{goto h
}
k=j>>5
i:if uint32(k)<=uint32(e){d=65535
goto a
}
H= *_i32(a,uint32(l0)+16)
if j&2!=0{goto j
}
l=H
k:r=l+e<<1
b=int32(*_u16(a,uint32(r)))
if b&63488!=55296{d=b
goto a
}
if b&1024==0{goto l
}
if e<=0{d=b
goto a
}
u=int32(*_u16(a,uint32(r-2)))
if u&64512!=55296{d=b
goto a
}
d=b+u<<10-56613888
a:c=d
m:switch q-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
v=39
i=base.B2i32(c==v)
g=h+base.B2i32(c!=v)
c:if uint32(c)<65536{goto q
}
A=2
r:B=A+e
J= *_i32(a,uint32(l0)+8)
C=int32(*_i16(a,uint32(l0)+4))
if C<0{goto s
}
D=C>>5
t:if B<D{h=g
q=i
e=B
goto g
}
E=1
if uint32(E)<uint32(i-E){n=g
goto b
}
*_i32(a,uint32(l1))=1
n=g
b:return n
e:p=F
goto f
h:k=G
goto i
j:l=l0+6
goto k
l:s=e+1
if s==k{d=b
goto a
}
t=int32(*_u16(a,uint32(l+s<<1)))
if t&64512!=56320{d=b
goto a
}
c=b<<10+t-56613888
goto m
d:i=z
g=h+1
goto c
p:if c==39{goto u
}
y=3
v:z=y
goto d
o:I=base.B2i32(c!=39)
if c!=39{goto w
}
x=3
x:i=x
g=h+I
goto c
n:if c!=39{goto y
}
w=0
z:z=w
goto d
y:w=2
goto z
w:x=2
goto x
u:y=2
goto v
q:A=1
goto r
s:D=J
goto t
}
func Fn32633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,b,d,e,l,f,n,c,o,g,p,h,q,i,r,s int32
var j,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
_,_,_,_,_,_,_=r,t,v,x,C,E,G
k=m.G0
b=k-272
m.G0=b
*_i32(a,uint32(l0)+32)=l1
d=44
e=Fn31828(m,b+d,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=Fn34402(m,b+8,l1+1928)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=Fn32542(m,b- -64,e,f,l1,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=c+4
Fn31831(m,l0+d,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=c+24
Fn34265(m,l0- -64,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=c+80
r=Fn35529(m,l0+120,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=c+144
t=Fn35529(m,l0+184,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(c)+32))
if z!=0{goto c
}
b:C=Fn32298(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn34397(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn32298(m,e)
a=m.M
H=m.ExcPending
if H==0{*_i32(a,uint32(l0)+248)=l4
*_i32(a,uint32(l0)+36)=l3
m.G0=b+272
return
}
a:return
c:A= *_i32(a,uint32(h))
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn32863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,v,j,w,x,y,z,A,B,f,C,k,l,D,E int32
var F,G,n,c,b,H,g,o,I,p,h,J,K,d,q,e int32
var L,N,O,r,P,Q,R,S,T,U,s,i,V int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
j=0
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+28)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto g
}
A=int32(*_u16(a,uint32(l0)+8))
if uint32(A)<32{n=j
goto c
}
B=int32(*_u8(a,uint32(l1)+12))
f=Fn33551(m,l1,l0+4,B)
a=m.M
C= *_i32(a,uint32(l0)+12)
k=int32(*_i16(a,uint32(l0)+8))
if k<0{goto h
}
l=k>>5
i:if f!=l{n=f
goto c
}
D= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=D+f
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+32)
m.T0[F].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
d:V=m.G0
m.G0=V+32
return i
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:s=j
j:i=s
goto d
c:c= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1))
H= *_i32(a,uint32(b)+8)
g=int32(*_i16(a,uint32(b)+4))
if g<0{goto k
}
o=g>>5
l:if uint32(o)<=uint32(c){d=65535
goto b
}
I= *_i32(a,uint32(b)+16)
if g&2!=0{goto m
}
p=I
n:h=int32(*_u16(a,uint32(c<<1+p)))
if h&64512!=55296{d=h
goto b
}
J= *_i32(a,uint32(l1)+8)
if J<=c+1{d=h
goto b
}
K=Fn35538(m,b,c)
a=m.M
e=K
o:if e== -1{goto e
}
L= *_i32(a,uint32(l0)+68)
N=Fn35425(m,L,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto e
}
if uint32(e)<65536{goto p
}
r=2
q:P= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=P+r
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+32)
m.T0[R].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=0
goto d
h:l=C
goto i
e:T= *_i32(a,uint32(l1)+8)
U= *_i32(a,uint32(l1)+4)
s=base.B2i32(T-U==n)
goto j
b:if d&63488==55296{goto r
}
q=d
s:e=q
goto o
k:o=H
goto l
m:p=b+6
goto n
r:q= -1
goto s
p:r=1
goto q
}
func Fn32952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var g,h,i,j,k,v,c int64
var w,b,x,f,l,y,n,z,d,o,A,e,p,q,r,B int32
var C,s,D,t,E,F,G,H,u int32
g=0
w=m.G0
b=w-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
x= *_i32(a,uint32(l4))
if 0<x{c=g
goto a
}
if 12<=uint32(l2){goto b
}
e=l1
c:h=base.I64_extend_i32_s(e)-1
p=e<<3
q=p+21
r=33
if 0<=q{goto d
}
C=base.I32_div_s(p+22,r)
s=C-1
e:i=h*365+base.I64_extend_i32_s(s)
D=int32(*(*uint8)(unsafe.Add(a,_consts[198])))
if D!=0{goto f
}
t=0
g:if t<e{goto h
}
j=i
i:k=j+1948319
u= *_i32(a,uint32(b)+8)
if u==0{c=k
goto a
}
v=int64(*_i16(a,uint32(u<<1)+uint32(_consts[199])))
c=k+v
a:m.G0=b+16
return c
j: *_i32(a,uint32(l4))=1
c=g
goto a
b:f=12
l=b+8
if 0<=l2{goto k
}
n=1
z=base.I32_div_s(l2+n,f)
d=z-n
l:if l!=0{goto m
}
n:o=l1+d
*_i32(a,uint32(b+12))=o
if base.B2i32(d<0)^base.B2i32(o<l1)!=0{goto j
}
A= *_i32(a,uint32(b)+12)
e=A
goto c
k:y=base.I32_div_s(l2,f)
d=y
goto l
m: *_i32(a,uint32(l))=l2-f*d
goto n
d:B=base.I32_div_s(q,r)
s=B
goto e
f:t=1502
goto g
h:E=Fn32948(m)
a=m.M
F=m.ExcPending
if F!=0{goto o
}
G=Fn35425(m,E,base.I32_wrap_i64(h))
a=m.M
H=m.ExcPending
if H==0{j=i-base.I64_extend_i32_u(base.B2i32(G!=0))
goto i
}
o:return 0
}
func Fn33040(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,i,j,d,k,l,n,e,o,p,c,q int32
f= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b)+8)
if uint32(l1)<=55295{h= *_i32(a,uint32(b))
i=int32(*_u16(a,uint32(h+int32(uint32(l1)>>4)&268435454)))
c=l1&31+i<<2
}else{if uint32(l1)<=65535{j= *_i32(a,uint32(b))
if uint32(l1)<56320{d=640
}else{d=0
}
k=int32(*_u16(a,uint32(j+d+int32(uint32(l1)>>4)&268435454)))
c=l1&31+k<<2
}else{if 1114111<uint32(l1){c=128
}else{l= *_i32(a,uint32(b)+32)
if l<=l1{n= *_i32(a,uint32(b)+36)
c=n
}else{e= *_i32(a,uint32(b))
o=int32(*_u16(a,uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[200])))
p=int32(*_u16(a,uint32(e+int32(uint32(l1)>>4)&126+o<<1)))
c=l1&31+p<<2
}
}
}
}
q= *_i32(a,uint32(g+c<<2))
return q
}
func Fn33390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,n,o,c,d,p,j,e,f,q,g,k,l,r,h,s int32
var t,i int32
b=0
if l3==b{i=b
goto a
}
n= *_i32(a,uint32(l4))
if 0<n{i=b
goto a
}
if l3<0{goto d
}
o= *_i32(a,uint32(l2)+8)
c=int32(*_i16(a,uint32(l2)+4))
if c<0{goto e
}
d=c>>5
f:p= *_i32(a,uint32(l1)+8)
j=int32(*_u16(a,uint32(l1)+4))
e=base.I32_extend16_s(j)
if e<0{goto g
}
f=e>>5
h:if j&17!=0{g=0
goto b
}
if e&2!=0{g=l1+6
goto b
}
q= *_i32(a,uint32(l1)+16)
g=q
b:if d<l3{goto i
}
k=l3
j:if f<l3{goto k
}
l=l3
l:if c&17!=0{h=b
goto c
}
if c&2!=0{goto m
}
r= *_i32(a,uint32(l2)+16)
h=r
c:s=Fn33387(m,l0,g,l,h,k,l4)
a=m.M
t=m.ExcPending
if t!=0{goto n
}
i=s
a:return i
d: *_i32(a,uint32(l4))=1
return 0
e:d=o
goto f
g:f=p
goto h
i:k=d
goto j
k:l=f
goto l
m:h=l2+6
goto c
n:return 0
}
func Fn33403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,q,a,h,f,r,d,i,s,g,j,k,l,n,t,u int32
var o,v,p,e int32
c=0
q=m.G0
a=q-32
m.G0=a
h=int32(*(*uint16)(unsafe.Add(b,uint32(l1)+4)))
f=base.I32_extend16_s(h)
if h&17!=0{d=c
goto b
}
if f&2!=0{d=l1+6
goto b
}
r= *(*int32)(unsafe.Add(b,uint32(l1)+16))
d=r
b:if l3<0{e=c
goto a
}
i=0
s= *(*int32)(unsafe.Add(b,uint32(l1)+8))
if f<i{goto c
}
g=f>>5
d:if base.B2i32(d==i)&base.B2i32(g!=0)!=0{e=c
goto a
}
if l3!=0{goto e
}
j=1
f:if j==0{e=c
goto a
}
k=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(k)
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
if l2!=0{goto g
}
l=k
h: *(*int32)(unsafe.Add(b,uint32(a)+16))=l
if l2!=0{goto i
}
n=a+31
j: *(*int32)(unsafe.Add(b,uint32(a)+12))=n
*(*int32)(unsafe.Add(b,uint32(a)+8))=25881720
*(*int32)(unsafe.Add(b,uint32(a)+4))=0
Fn33401(m,l0,d,g,a+8,a+4)
b=m.M
t=m.ExcPending
if t!=0{goto k
}
u= *(*int32)(unsafe.Add(b,uint32(a)+20))
o=0
v= *(*int32)(unsafe.Add(b,uint32(a)+4))
if v<=o{goto l
}
p=o
m:e=p
a:m.G0=a+32
return e
c:g=s
goto d
e:j=l2
goto f
g:l=l3
goto h
i:n=l2
goto j
k:return 0
l:p=u
goto m
}
func Fn33508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,n,b,o,i,p,q,r,d,s,c,t,j,u,f,k int32
var l,v,w,x,y,z,A,g,e,B,C,D,E,F,G,H int32
var I int32
_,_=y,H
h=0
n=m.G0
b=n-144
m.G0=b
o=2
*_u16(a,uint32(b)+84)=uint16(o)
*_i32(a,uint32(b)+80)=26254004
i=Fn15043(m,l4,25862280,25838992,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l3!=0{g=l4
e=h
goto b
}
if i==0{g=l4
e=h
goto b
}
q= *_i32(a,uint32(i))
r= *_i32(a,uint32(q)+16)
d=m.T0[r].(func(*base.Module,int32)int32)(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d==0{goto c
}
*_i32(a,uint32(b)+12)=25884564
c=b+16
t=8
*_u16(a,uint32(c)+4)=uint16(t)
*_i32(a,uint32(c))=26254004
j= *_i32(a,uint32(b+12))
if j==0{goto d
}
f=Fn35766(m,j)
a=m.M
k=int32(*_u16(a,uint32(c)+4))
if f<=1023{goto e
}
*_i32(a,uint32(c)+8)=f
l=k| -32
f: *_i32(a,uint32(c)+16)=j
*_u16(a,uint32(c)+4)=uint16(l)
*_i32(a,uint32(c)+12)=f+1
g:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+184)
m.T0[w].(func(*base.Module,int32,int32))(m,d,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn35521(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=A
g=d
e=d
b:B= *_i32(a,uint32(g))
C= *_i32(a,uint32(B)+80)
m.T0[C].(func(*base.Module,int32,int32,int32,int32))(m,g,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto c
}
E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:H=Fn35521(m,b+80)
a=m.M
I=m.ExcPending
if I==0{m.G0=b+144
return
}
a:return
d:u=2
*_u16(a,uint32(c)+4)=uint16(u)
goto g
e:l=k&31|f<<5
goto f
}
func Fn33859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,b,r,s,t,c,u,v,w,x,d,y,z,f,A,i int32
var B,C,D,g,j,k,l,n,E,o,h,F,p,e,G int32
var H,I int64
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l3))
if 0<r{goto a
}
s= *_i32(a,uint32(l1))
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(t))
u= *_i32(a,uint32(l1)+4)
if u==0{goto c
}
v= *_i32(a,uint32(c)+8)
if v!=1{goto a
}
w= *_i32(a,uint32(c)+4)
if w==30{goto c
}
a: *_i64(a,uint32(l0))=0
b:m.G0=b+32
return
c:x= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=x
H= *_i64(a,uint32(c))
*_i64(a,uint32(b)+16)=H
d=b+8
y= *(*int32)(unsafe.Add(a,_consts[201]))
z= *_i32(a,uint32(b+16))
f= *_i32(a,uint32(y+z<<2))
*_i32(a,uint32(d))=f
if f==0{goto d
}
A=Fn37997(m,f)
a=m.M
*_i32(a,uint32(d)+4)=A
e:I= *_i64(a,uint32(d))
*_i64(a,uint32(b))=I
i= *_i32(a,uint32(l2))
if i!=0{goto f
}
g: *_i32(a,uint32(l3))=5
h=0
h:F= *_i32(a,uint32(l3))
if 0<F{goto i
}
if h==0{goto j
}
p= *_i32(a,uint32(h)+20)
if p!=0{goto k
}
e=9844351
l: *_i32(a,uint32(l0))=e
if e==0{goto m
}
G=Fn37997(m,e)
a=m.M
*_i32(a,uint32(l0)+4)=G
n:goto b
d: *_i32(a,uint32(d)+4)=0
goto e
f:B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(b))
D= *_i32(a,uint32(l2)+4)
g=D
j=i
o:k= *_i32(a,uint32(g))
l= *_i32(a,uint32(k)+4)
if l!=0{goto p
}
n=9844351
q:E=Fn38000(m,n,C,B)
a=m.M
if E==0{h=k
goto h
}
o=j-1
if o!=0{g=g+4
j=o
goto o
}
goto g
p:n=l
goto q
i: *_i64(a,uint32(l0))=0
goto b
j: *_i64(a,uint32(l0))=0
*_i32(a,uint32(l3))=5
goto b
k:e=p
goto l
m: *_i32(a,uint32(l0)+4)=0
goto n
}
func Fn34087(m*base.Module,l0 int32){a:=m.M
var u,v,w,x,g,b,y,c,h,z,A,i,d,j,B,k int32
var l,C,n,o,D,p,q,e,E,F,G,r,f,H,I,J int32
var s,K,L,N,O,P,Q,t,R,S,T,U,V,W,X int32
_=U
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
if l0!=0{goto e
}
f:X=m.G0
m.G0=X+32
return
d:base.Wasm_trap_unreachable()
for{}
e:x= *_i32(a,uint32(l0))
switch x-3{case 0:goto g
case 1:goto h
case 2:goto i
default:}
b:t= *_i32(a,uint32(l0)+72)
if t!=0{goto j
}
c:U=Fn35521(m,l0+4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn33742(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
k:O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+4)
m.T0[P].(func(*base.Module,int32))(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
h:s= *_i32(a,uint32(l0)+76)
if s==0{goto b
}
K=Fn33994(m,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn33742(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
g:f= *_i32(a,uint32(l0)+76)
if f==0{goto b
}
H= *_i32(a,uint32(f))
I= *_i32(a,uint32(H)+4)
m.T0[I].(func(*base.Module,int32))(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
i:g= *_i32(a,uint32(l0)+76)
if g==0{goto b
}
b=g
l:y= *_i32(a,uint32(b)+4)
if y==0{goto k
}
c=0
h= *_i32(a,uint32(b)+4)
if c<h{goto m
}
e=c
n:if e!=0{goto o
}
p:r= *_i32(a,uint32(l0)+76)
if r!=0{b=r
goto l
}
goto b
m:z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(0+z))
i=h-1
if i!=0{goto q
}
q=i
r: *_i32(a,uint32(b)+4)=q
e=A
goto n
q:d=c
j=c
s:B= *_i32(a,uint32(b)+12)
k=B+d
l=4
C= *_i32(a,uint32(k+l))
*_i32(a,uint32(k))=C
n=1
o=j+n
D= *_i32(a,uint32(b)+4)
p=D-n
if o<p{d=d+l
j=o
goto s
}
q=p
goto r
o:E=Fn33994(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn33742(m,E)
a=m.M
G=m.ExcPending
if G==0{goto p
}
a:return
j:R=Fn35414(m,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn33742(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
goto c
}
func Fn34304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,f,o,p,q,g,h,r,s,i,t,j,u,v,w int32
var e,x,y,k,z,A,d,B,b int32
var l int64
n=m.G0
c=n-16
m.G0=c
f= -1
if l1==f{b=f
goto a
}
o= *_i32(a,uint32(l0)+112)
p= *_i32(a,uint32(o)+8)
if p==0{goto c
}
q= *_i32(a,uint32(l0)+120)
g=0
*_i32(a,uint32(l0)+120)=g
*_i32(a,uint32(c)+12)=g
h= *_i32(a,uint32(l0)+116)
r= *_i32(a,uint32(h))
s= *_i32(a,uint32(r)+24)
i=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,h,q,c+12)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
j= *_i32(a,uint32(l0)+120)
if j!=0{goto d
}
e: *_i32(a,uint32(l0)+120)=i
v= *_i32(a,uint32(c)+12)
if 0<v{b= -1
goto a
}
l=Fn35791(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if l==base.I64_extend_i32_s(l1){goto f
}
e=l1
g:x=Fn34303(m,l0,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{b=e
goto a
}
k= *_i32(a,uint32(l0)+116)
z= *_i32(a,uint32(k))
A= *_i32(a,uint32(z)+52)
d=m.T0[A].(func(*base.Module,int32)int32)(m,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if d== -1{b=d
goto a
}
if l!=base.I64_extend_i32_s(d){e=d
goto g
}
b=d
a:m.G0=c+16
return b
c:b=l1
goto a
b:return 0
d:Fn35801(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto e
f:b=l1
goto a
}
func Fn34459(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,n,c,e,o,i,f,j,k,p,q,r,s,t,d int32
var u,v,w,l,x,g int32
_=v
h=0
b= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0))
if b==n{goto e
}
f:d=Fn34278(m,64)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto g
}
b:l= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l+1
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(x+l<<2))=d
g=d
c:return g
e:if b==8{goto h
}
c=b<<1
i:if c<=0{g=h
goto c
}
e=Fn34278(m,c<<2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{g=h
goto c
}
if b<=0{goto d
}
i= *_i32(a,uint32(l0)+8)
if b<i{goto j
}
f=i
k:if f<c{goto l
}
j=c
m:k=j<<2
if k==0{goto d
}
p= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,p,k)
d:q=int32(*_u8(a,uint32(l0)+12))
if q!=0{goto n
}
o:t=1
*_u8(a,uint32(l0)+12)=uint8(t)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=e
goto f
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
g:v=Fn35514(m,d,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn34793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,b,p,q,r,g,h,i,j,e,s,t,u,v,c int32
var w,x,y,z,A,B,C,D,k,E,F,G,H,I,J,l int32
var K,L,N,f,O,P,n int32
_,_,_=G,I,O
d=0
o=m.G0
b=o-128
m.G0=b
p= *_i32(a,uint32(l4))
if p<=d{goto f
}
n=d
g:m.G0=b+128
return n
f:q=int32(*_u8(a,uint32(l1)+4))
switch q{case 0:i=9844351
goto c
case 1:goto h
case 2:goto i
default:}
base.Wasm_trap_unreachable()
for{}
b:O=Fn35521(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=f
goto g
d:e=Fn35512(m,b- -64,j,-1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(e)+4))
if t&1!=0{goto j
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+92)
c=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,l2,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{f=d
goto b
}
if l3==0{goto k
}
B=2
*_u16(a,uint32(b)+4)=uint16(B)
*_i32(a,uint32(b))=26254004
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+28)
k=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,b,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{goto l
}
e:I=Fn35521(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=k
m:K= *_i32(a,uint32(c))
L= *_i32(a,uint32(K)+4)
m.T0[L].(func(*base.Module,int32))(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=l
goto b
c:j=i
goto d
h:i=l1+19
goto c
i:r= *_i32(a,uint32(l1)+28)
g= *_i32(a,uint32(r)+4)
if g!=0{goto n
}
h=9844351
o:j=h
goto d
n:h=g
goto o
a:return 0
j: *_i32(a,uint32(l4))=7
f=d
goto b
k:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+28)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,0,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=z
goto m
l:Fn34747(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn34462(m,b,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
goto e
}
func Fn34922(m*base.Module,l0 int32)int32{a:=m.M
var d,f,e,g,h,i,b,j,c int32
d=1
if uint32(l0)<=55295{f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[202])))
b=l0&31+f<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{e=640
}else{e=0
}
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[202])))
b=l0&31+g<<2
}else{if 1114111<uint32(l0){b=4756
}else{h=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[203])))
i=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[202])))
b=l0&31+i<<2
}
}
}
j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[202])))
if d<<(uint(j)%32)&28672!=0{c=d
}else{if 159<l0{c=0
}else{c=base.B2i32(l0&-4==28)|base.B2i32(l0==133)|base.B2i32(uint32(l0-9)<5)
}
}
return c
}
func Fn34931(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,f,g,h,b,i,j,d,k,l int32
if l1!=0{if uint32(l0)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[204])))
b=l0&31+e<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[204])))
b=l0&31+f<<2
}else{if 1114111<uint32(l0){b=6052
}else{g=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[205])))
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[204])))
b=l0&31+h<<2
}
}
}
i=0
*_u16(a,uint32(l1)+2)=uint16(i)
j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[204])))
d= *_i32(a,uint32(j<<2)+uint32(_consts[206]))
k=int32(uint32(d)>>26)
*_u8(a,uint32(l1))=uint8(k)
l=int32(uint32(d)>>24)&3
*_u8(a,uint32(l1)+1)=uint8(l)
}else{}
return
}
func Fn34990(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,j,b,h,k,i,p,l,q,e,c,n,o,f int32
g= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+16)
if l1<d{goto c
}
j=d
d:if l1<g{goto e
}
b=j
f:if b<d{goto g
}
*_i32(a,uint32(l0)+8)=b
f=65535
a:return f
c:j=l1
goto d
e:b=g
goto f
g:h= *_i32(a,uint32(l0)+20)
k=h+b<<1
i=int32(*_u16(a,uint32(k)))
if b<=g{e=b
c=i
goto b
}
if i&-1024!=56320{e=b
c=i
goto b
}
p=int32(*_u16(a,uint32(k-2)))
l=b-base.B2i32(p&64512==55296)
q=int32(*_u16(a,uint32(h+l<<1)))
e=l
c=q
b: *_i32(a,uint32(l0)+8)=e
if c&64512!=55296{f=c
goto a
}
n=e+1
if n==d{f=c
goto a
}
o=int32(*_u16(a,uint32(h+n<<1)))
if o&64512!=56320{f=c
goto a
}
return c<<10+o-56613888
}
func Fn34992(m*base.Module,l0 int32)int32{a:=m.M
var f,d,i,b,g,n,o,j,c,e,k,l,h int32
f= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+16)
if d<=f{goto c
}
i=1
b=f+i
*_i32(a,uint32(l0)+8)=b
g= *_i32(a,uint32(l0)+20)
n=int32(*_u16(a,uint32(g+f<<(uint(i)%32))))
if n&64512!=55296{c=b
goto b
}
if b==d{c=b
goto b
}
o=int32(*_u16(a,uint32(g+b<<1)))
if o&64512!=56320{c=b
goto b
}
j=f+2
*_i32(a,uint32(l0)+8)=j
c=j
b:if d<=c{goto c
}
e=int32(*_u16(a,uint32(g+c<<1)))
if e&64512!=55296{h=e
goto a
}
k=c+1
if k==d{h=e
goto a
}
l=int32(*_u16(a,uint32(g+k<<1)))
if l&64512!=56320{h=e
goto a
}
return e<<10+l-56613888
a:return h
c: *_i32(a,uint32(l0)+8)=d
h=65535
goto a
}
func Fn35106(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,i,j,k,l,n,o,f,g,p,q,r,s,d int32
var h int32
b= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(b){d=8
goto a
}
c=e-b
if c<=3{goto c
}
k=int32(*_u8(a,uint32(b)+3))
l=int32(*_u8(a,uint32(b)+2))
n=int32(*_u8(a,uint32(b)+1))
o=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+4
f=n<<16|o<<24
if uint32(f)<=1114111{goto d
}
b:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(b))
*_i32(a,uint32(p)+37)=q
r= *_i32(a,uint32(l0)+4)
s=4
*_u8(a,uint32(r)+36)=uint8(s)
d=12
a: *_i32(a,uint32(l1))=d
h=65535
e:return h
c:if c!=0{goto f
}
g: *_i32(a,uint32(l0)+8)=c+b
j= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(j)+36)=uint8(c)
d=11
goto a
f:i= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,i+37,b,c)
goto g
d:g=l<<8|k|f
if g&2095104!=55296{h=g
goto e
}
goto b
goto b
}
func Fn35191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,q,r,b,s,g,t,h,i,d,j,k,u,e,l int32
var n,v,o,w,p int32
f=l1<<12
c=l2<<6|l3|f
q= *_i32(a,uint32(l0)+16)
if q<=c{r= *_i32(a,uint32(l0)+12)
return r-2
}
b= *_i32(a,uint32(l0))
s=int32(*_u8(a,uint32(l0)+22))
if s!=0{g=128
}else{g=2040
}
t=int32(*_u16(a,uint32(b+f>>14<<1+g)))
h=int32(*_i16(a,uint32(b+int32(uint32(c)>>8)&62+t<<1)))
i=h&65535
d=int32(uint32(c)>>4)
j=d&31
if 0<=h{k=1
u=int32(*_u16(a,uint32(b+j<<(uint(k)%32)+i<<(uint(k)%32))))
p=u
}else{e=1
l=2
n=b+i&32767<<(uint(e)%32)+d&24<<(uint(e)%32)+int32(uint32(j)>>(uint(l)%32))&6
v=int32(*_u16(a,uint32(n)))
o=d&7<<(uint(e)%32)
w=int32(*_u16(a,uint32(n+o)+2))
p=v<<(uint(o+l)%32)&196608|w
}
return p+l3&15
}
func Fn35204(m*base.Module,l0 int32)int32{a:=m.M
var v,b,w,c,l,x,d,y,z,n,A,f,g,h,o,p int32
var q,i,r,j,k,B,C,D,e,s,E,F,G,H,I,t int32
var J,K,L,N,O,u int32
_=H
v=m.G0
b=v-80
m.G0=b
w= *_i32(a,uint32(l0)+52)
if w!=0{goto e
}
u=0
f:m.G0=b+80
return u
e: *_i32(a,uint32(b)+76)=0
c=b+68
l=9325885
*_i32(a,uint32(c))=l
x=Fn37997(m,l)
a=m.M
*_i32(a,uint32(c)+4)=x
d= *_i32(a,uint32(c)+4)
y= *_i32(a,uint32(l0)+52)
if d!=y{goto g
}
if d!=0{goto h
}
i:k=3
B= *_i32(a,uint32(l0)+52)
if k<B{goto j
}
k:e=b+60
s=9424170
*_i32(a,uint32(e))=s
E=Fn37997(m,s)
a=m.M
*_i32(a,uint32(e)+4)=E
F= *_i32(a,uint32(e))
G= *_i32(a,uint32(e)+4)
H=Fn34270(m,l0,F,G,b+76)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:u=1
goto f
c:Fn35311(m,b+4,t,b+76)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn34265(m,l0,b+4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+12))
if L==0{goto b
}
N= *_i32(a,uint32(b)+4)
Fn34280(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
g:z= *_i32(a,uint32(l0))
t=z
goto c
h:n= *_i32(a,uint32(l0))
A= *_i32(a,uint32(c))
f=0
if d==f{j=f
goto d
}
g=n
h=A
o=d
l:p=int32(*_u8(a,uint32(g)))
q=int32(*_u8(a,uint32(h)))
if p==q{goto m
}
j=p-q
d:if j!=0{t=n
goto c
}
goto i
m:i=1
r=o-i
if r!=0{g=g+i
h=h+i
o=r
goto l
}
j=f
goto d
j: *_i32(a,uint32(l0)+52)=k
C= *_i32(a,uint32(l0))
D=0
*_u8(a,uint32(C+k))=uint8(D)
goto k
a:return 0
}
func Fn35332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,n,c,e,o,i,f,j,k,p,q,r,s,t,d int32
var u,l,v,g int32
var w int64
h=0
b= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0))
if b==n{goto d
}
e:d=Fn34278(m,8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
g:l= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l+1
v= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(v+l<<2))=d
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
f:w= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=w
goto g
}
func Fn35349(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,b,n,o,p,q,r,d,s,t,u,v,w,x,i int32
var f,j,y,z,c,A,B,C,k,D,E,F,G,H,I,J int32
var g int32
var h int64
_,_,_,_,_,_=q,t,y,B,G,I
e=0
l= *_i32(a,uint32(l2))
if e<l{g=e
goto b
}
h=0
*_i64(a,uint32(l0)+16)=h
*_i64(a,uint32(l0)+8)=h
*_i64(a,uint32(l0))=h
*_i32(a,uint32(l0)+24)= -1
b=Fn37934(m,l1,9137603)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{g=e
goto b
}
o=Fn37949(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn37948(m,b,0,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=Fn37949(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn37948(m,b,o,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+68)
if v<0{goto d
}
x=Fn37920(m,b)
a=m.M
i= *_i32(a,uint32(b))
if x==0{f=i
goto c
}
Fn37921(m,b)
a=m.M
f=i
c:j=0
if base.B2i32(int32(uint32(f)>>5)&1==j)&base.B2i32(21<=d)==j{goto e
}
c=Fn34278(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto f
}
k=1
D=Fn37944(m,c,k,d,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=d{goto g
}
I=Fn37923(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+24)=d
*_i32(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+20)=c
g=k
b:return g
a:return 0
d:w= *_i32(a,uint32(b))
f=w
goto c
e:y=Fn37923(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
f:B=Fn37923(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l2))=7
return 0
g:Fn34280(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn37923(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
}
func Fn35487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,p,q,r,s,j,g,c,t,k,u,v,l,b,h,d int32
var w,x,n,y,z,e,f,o,A,B,C,D int32
_,_,_=q,y,A
i=0
p= *_i32(a,uint32(l4))
if i<p{goto b
}
q=Fn35438(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l3)+16)
j=base.I32_div_s(s,int32(2))
if j<=0{goto c
}
g= -1
c=i
e:t= *_i32(a,uint32(l3)+8)
k= *_i32(a,uint32(t+c<<3))
u= *_i32(a,uint32(l3)+8)
v= *_i32(a,uint32(u+c<<3+4))
l=v-1
if k<=l{goto f
}
f=g
g:o=c+1
if o!=j{g=f
c=o
goto e
}
if f<0{goto c
}
A=Fn35404(m,l0,f,1114111)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:C=int32(*_u8(a,uint32(l0)+20))
if C&1==0{goto b
}
D= *_i32(a,uint32(l4))
if 0<D{goto b
}
*_i32(a,uint32(l4))=7
b:return
a:return
f:b=g
h=k-1
h:d=h+1
w=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,d,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto i
}
if b<0{e=b
goto d
}
y=Fn35404(m,l0,b,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e= -1
d:if d!=l{b=e
h=d
goto h
}
f=e
goto g
i:if b<0{goto j
}
n=b
k:e=n
goto d
j:n=d
goto k
}
func Fn35511(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,k,l,f,b,g,n,h,i,d,c,j int32
e=0
*_u16(a,uint32(l0)+4)=uint16(e)
*_i32(a,uint32(l0))=26254004
if l1==e{goto c
}
if l3<l2{goto a
}
if l2< -1{goto a
}
if 0<=l3{goto d
}
a:l=1
*_u16(a,uint32(l0)+4)=uint16(l)
*_i64(a,uint32(l0)+12)=0
return l0
c:k=2
*_u16(a,uint32(l0)+4)=uint16(k)
return l0
d:if l2== -1{goto e
}
c=l2
f:if c<=1023{goto g
}
*_i32(a,uint32(l0)+8)=c
j=65504
h: *_i32(a,uint32(l0)+16)=l1
*_u16(a,uint32(l0)+4)=uint16(j)
*_i32(a,uint32(l0)+12)=l3
return l0
e:if l3==0{d=l1
goto b
}
f=l3<<1
b=l1
g=f
i:n=int32(*_u16(a,uint32(b)))
if n==0{d=b
goto b
}
h=2
i=g-h
if i!=0{b=b+h
g=i
goto i
}
d=l1+f
b:c=(d-l1)>>1
goto f
g:j=c<<5
goto h
}
func Fn35554(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,q,c,b,r,k,l,n,d,s,t,g,o,u int32
var v,w,x,p,f,y,e int32
h=0
i=int32(*_u16(a,uint32(l0)+4))
if i&17!=0{e=h
goto a
}
j=l0+6
q= *_i32(a,uint32(l0)+8)
c=base.I32_extend16_s(i)
if c<0{goto d
}
b=c>>5
e:r= *_i32(a,uint32(l0)+12)
k=c&2
if k!=0{goto f
}
l=r
g:if b<l{goto h
}
if b==2147483647{e=h
goto a
}
b:g=0
o=1
u=Fn35509(m,l0,b+o,-1,o,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
if u==0{e=g
goto a
}
w= *_i32(a,uint32(l0)+16)
x=int32(*_u8(a,uint32(l0)+4))
if x&2!=0{goto j
}
p=w
k:f=p
c:y=0
*_u16(a,uint32(f+b<<1))=uint16(y)
e=f
a:return e
d:b=q
goto e
f:l=29
goto g
h:n= *_i32(a,uint32(l0)+16)
if k!=0{goto l
}
d=n
m:if c&8!=0{goto n
}
if c&4==0{f=d
goto c
}
t= *_i32(a,uint32(n-4))
if t!=1{goto b
}
f=d
goto c
l:d=j
goto m
n:s=int32(*_u16(a,uint32(d+b<<1)))
if s!=0{goto b
}
e=d
goto a
i:return 0
j:p=j
goto k
}
func Fn35597(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,w,c,f,x,y,b,z,A,B,C,D,d,E,j,F int32
var k,l,g,n,o,G,h,p,q,H,r,I,s,J,e,K int32
var t,u,L,N,v int32
i=0
w=m.G0
c=w-16
m.G0=c
*_i32(a,uint32(c)+12)=i
f=Fn34499(m,c+12)
a=m.M
x=m.ExcPending
if x!=0{return 0
}
y= *_i32(a,uint32(c)+12)
if y<=0{if l1&-1024!=55296{b= *_i32(a,uint32(f)+32)
z= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{A= *_i32(a,uint32(b))
B=int32(*_u16(a,uint32(A+int32(uint32(l1)>>5)&134217726)))
e=B+l1&63
}else{if uint32(l1)<=1114111{C= *_i32(a,uint32(b)+16)
if C<=l1{D= *_i32(a,uint32(b)+12)
e=D-2
}else{d= *_i32(a,uint32(b))
E=int32(*_u8(a,uint32(b)+22))
if E!=0{j=128
}else{j=2040
}
F=int32(*_u16(a,uint32(d+l1>>14<<1+j)))
k=int32(*_i16(a,uint32(d+int32(uint32(l1)>>8)&62+F<<1)))
l=k&65535
g=int32(uint32(l1)>>4)
n=g&31
if 0<=k{o=1
G=int32(*_u16(a,uint32(d+n<<(uint(o)%32)+l<<(uint(o)%32))))
s=G
}else{h=1
p=2
q=d+l&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(n)>>(uint(p)%32))&6
H=int32(*_u16(a,uint32(q)))
r=g&7<<(uint(h)%32)
I=int32(*_u16(a,uint32(q+r)+2))
s=H<<(uint(r+p)%32)&196608|I
}
e=s+l1&15
}
}else{J= *_i32(a,uint32(b)+12)
e=J-1
}
}
K=int32(*_u16(a,uint32(z+e<<1)))
t=K
}else{t=1
}
u=t&65535
L=int32(*_u16(a,uint32(f)+14))
N=int32(*_u16(a,uint32(f)+26))
v=base.B2i32(uint32(L)<=uint32(u))&base.B2i32(uint32(u)<uint32(N))
}else{v=i
}
m.G0=c+16
return v
}
func Fn35681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,c,k,b,l,e,n,o,p,f,g,q,r,s,t int32
var u,v,w,h,x,i int32
var y,z,A int64
_=r
d=0
j= *_i32(a,uint32(l1))
if j<=d{goto b
}
i=d
c:return i
b:c=Fn34278(m,224)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=Fn34278(m,28)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto d
}
e=0
e:if e==0{goto f
}
p= *(*int32)(unsafe.Add(a,_consts[207]))
*_i32(a,uint32(b)+24)=p
y= *(*int64)(unsafe.Add(a,_consts[208]))
*_i64(a,uint32(b)+16)=y
z= *(*int64)(unsafe.Add(a,_consts[209]))
*_i64(a,uint32(b)+8)=z
A= *(*int64)(unsafe.Add(a,_consts[210]))
*_i64(a,uint32(b))=A
f=0
base.MemoryFill(m,c,f,int32(224))
g=Fn35657(m,f,l0,8428450,2,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35666(m,g,8593504,c,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
if t<=0{goto g
}
Fn35641(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn34280(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn34280(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=d
h:Fn35641(m,g)
a=m.M
x=m.ExcPending
if x==0{i=h
goto c
}
a:return 0
d:e=c
goto e
f: *_i32(a,uint32(l1))=7
Fn34280(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn34280(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
g: *_i32(a,uint32(b)+4)=c
h=b
goto h
}
func Fn35880(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,d,n,f,g,h,c,o,e,p,q,i,j,k,r int32
var s,t int32
l= *_i32(a,uint32(l2))
if l<=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
if b<= -2{goto c
}
d= *_i32(a,uint32(l0)+8)
if b<d{goto d
}
if 1073741824<=d{goto e
}
f=1
g=d<<(uint(f)%32)
h=b+f
if h<g{goto f
}
c=h
g:if 536870912<=uint32(c){goto h
}
o= *_i32(a,uint32(l0)+12)
e=Fn34279(m,o,c<<2)
a=m.M
p=m.ExcPending
if p!=0{goto i
}
if e==0{goto j
}
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+12)=e
q= *_i32(a,uint32(l0)+4)
i=q
j=e
k:k=2
*_i32(a,uint32(j+i<<(uint(k)%32)))=0
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(r+s<<(uint(k)%32)))=l1
t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=t+1
goto b
c: *_i32(a,uint32(l2))=1
return
d:n= *_i32(a,uint32(l0)+12)
i=b
j=n
goto k
e: *_i32(a,uint32(l2))=1
return
f:c=g
goto g
h: *_i32(a,uint32(l2))=1
return
i:return
j: *_i32(a,uint32(l2))=7
return
}
func Fn36003(m*base.Module,l0 int32)int32{a:=m.M
var e,h,v,f,b,w,i,j,c,d,k,l,n,x,g,o int32
var y,z,p,q,A,r,s,t,u int32
e=0
c:h=e+4
v= *_i32(a,uint32(l0+e))
if v!=0{e=h
goto c
}
f=0
b=Fn36085(m,h,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b!=0{goto d
}
u=f
e:return u
a:return 0
d:i=0
j= *_i32(a,uint32(l0))
if j!=0{goto f
}
t=i
g: *_i32(a,uint32(b+t<<2))=0
u=b
goto e
f:c=f
d=i
k=j
h:l=c+b
n=Fn36095(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l))=n
if n==0{goto i
}
r=d+1
s= *_i32(a,uint32(c+(l0+4)))
if s!=0{c=c+4
d=r
k=s
goto h
}
t=r
goto g
i:if d!=0{goto j
}
b:Fn36083(m,b,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
j:g=l-4
o=d+1
k:y= *_i32(a,uint32(g))
Fn36083(m,y,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=1
q=o-p
if p<q{g=g-4
o=q
goto k
}
goto b
goto b
}
func Fn36279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,t,l,d,u,b,v,g,h,n,i,j,w,c,k int32
var o,p,x,e,y,z,A,q,f int32
_=w
r= *_i32(a,uint32(l0))
s=m.T0[r].(func(*base.Module,int32)int32)(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
l=s+l1
if uint32(l2)<=uint32(l){goto c
}
d=l
d:u= *_i32(a,uint32(l0)+20)
b=m.T0[u].(func(*base.Module,int32,int32)int32)(m,d,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g=0
h=1085
e:n=1
i=int32(uint32(g+h)>>(uint(n)%32))
j= *_i32(a,uint32(i*12)+uint32(_consts[211]))
w=base.B2i32(uint32(j)<uint32(b))
if uint32(j)<uint32(b){goto f
}
c=g
g:if uint32(j)<uint32(b){goto h
}
k=i
i:if uint32(c)<uint32(k){g=c
h=k
goto e
}
o=0
if 1084<uint32(c){f=o
goto a
}
p=c*12
x= *_i32(a,uint32(p)+uint32(_consts[212]))
if uint32(b)<uint32(x){f=o
goto a
}
e= *_i32(a,uint32(p)+uint32(_consts[213]))
if 18<uint32(e){f=e
goto a
}
if int32(1)<<(uint(e)%32)&262224==0{f=e
goto a
}
y= *_i32(a,uint32(l0))
z=m.T0[y].(func(*base.Module,int32)int32)(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
q=z+d
if uint32(q)<uint32(l2){d=q
goto d
}
return 0
b:return 0
c:return 0
a: *_i32(a,uint32(l3))=b
*_i32(a,uint32(l4))=f
return 1
f:c=i+n
goto g
h:k=h
goto i
}
func Fn36566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,c,j int64
var b,d,p,k,e,q,l,n,r,s,f,g,t,u,o int32
if l1==0{goto a
}
if l1==1{goto b
}
h=base.I64_extend_i32_u(l1)
b=l0
d= -1
i=0
c:p=int32(*_u8(a,uint32(b)))
k=255
e=2
q= *_i32(a,uint32((p^d)&k<<(uint(e)%32))+uint32(_consts[214]))
l=8
n=q^int32(uint32(d)>>(uint(l)%32))
r=int32(*_u8(a,uint32(b+1)))
s= *_i32(a,uint32((n^r)&k<<(uint(e)%32))+uint32(_consts[214]))
f=s^int32(uint32(n)>>(uint(l)%32))
c=i+2
if h&4294967294!=c{b=b+e
d=f
i=c
goto c
}
if h&1==0{o=f
goto d
}
g=f
j=c
e:t=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(j))))
u= *_i32(a,uint32((t^g)&255<<2)+uint32(_consts[214]))
o=u^int32(uint32(g)>>8)
d:return int32(uint32(o^-1)>>16)&32767
a:return 0
b:g= -1
j=0
goto e
}
func Fn36615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,t,u,i,g,c,j,d,k,v,l,n,w,o,x int32
var y,h,e,p,z,q,r,A,f int32
s=m.G0
b=s-16
m.G0=b
t=Fn37990(m,l1,8785111)
a=m.M
if t==0{goto e
}
g=l1
c=l2
f:j= *_i32(a,uint32(l0))
if j!=0{goto g
}
h: *_i32(a,uint32(b))=g
Fn36718(m,l3,9590219,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
b:m.G0=b+16
return f
e:u=int32(*_u8(a,uint32(l2)))
if u==49{goto i
}
i=8671197
j:g=8969060
c=i
goto f
i:i=8913242
goto j
k:if l4!=0{goto l
}
y=Fn37997(m,c)
a=m.M
h=y+1
e=Fn38022(m,h)
a=m.M
if e==0{goto c
}
if h==0{goto c
}
base.MemoryCopy(m,e,c,h)
c:if e!=0{q=e
goto d
}
p=0
Fn36718(m,l3,8402340,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=p
goto b
g:d=l0
k=j
m:v=Fn37990(m,k,g)
a=m.M
if v==0{goto k
}
l=d+28
n= *_i32(a,uint32(l))
if n!=0{d=l
k=n
goto m
}
goto h
a:return 0
d:r=d+12
A= *_i32(a,uint32(r))
Fn38023(m,A)
a=m.M
*_i32(a,uint32(r))=q
f=d
goto b
l:o=Fn36616(m,c,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if o!=0{q=o
goto d
}
f=0
goto b
}
func Fn36852(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,b,d,z,A,B,e,c int32
if l0==0{c= -1
goto c
}
f= *_i32(a,uint32(l0)+4)
switch f{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
default:}
j:d=Fn17917(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d!=0{goto k
}
e=0
l: *_i32(a,uint32(l0)+8)=2
*_i32(a,uint32(l0)+12)=e
c= -1
c:return c
b:if 0<b{c=0
goto c
}
goto j
i:w= *_i32(a,uint32(l0))
x=Fn18689(m,w,l1,l2,24236892)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto b
h:t= *_i32(a,uint32(l0))
u=Fn18689(m,t,l1,l2,24236780)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto b
g:q= *_i32(a,uint32(l0))
r=Fn18689(m,q,l1,l2,24236444)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto b
f:n= *_i32(a,uint32(l0))
o=Fn18689(m,n,l1,l2,24236332)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto b
e:j= *_i32(a,uint32(l0))
k=Fn18689(m,j,l1,l2,24236220)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
goto b
d:g= *_i32(a,uint32(l0))
h=Fn18689(m,g,l1,l2,24267732)
a=m.M
i=m.ExcPending
if i==0{b=h
goto b
}
a:return 0
k:A=Fn17923(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=A
goto l
}
func Fn36870(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var n,a,e,f,o,g,h,c,p,i,j,q,k,r,s,l int32
var d int32
n=m.G0
a=n-1072
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
if l0==0{goto c
}
e=0
*(*uint8)(unsafe.Add(b,uint32(a)+1068))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)+1064))=e
*(*int32)(unsafe.Add(b,uint32(a)+1060))=l0
*(*int32)(unsafe.Add(b,uint32(a)+1056))=a+1040
f=a+16
*(*int32)(unsafe.Add(b,uint32(a)+1052))=f
*(*int32)(unsafe.Add(b,uint32(a)+1048))=f
Fn36863(m,a+1048,l1,l2)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1068)))
if g==0{goto d
}
e:p= *(*int32)(unsafe.Add(b,uint32(a)+1064))
if g!=0{goto f
}
i=p
g:d=i
b:m.G0=a+1072
return d
c: *(*int32)(unsafe.Add(b,_consts[2]))=28
d= -1
goto b
a:return 0
h:j=h-c
q= *(*int32)(unsafe.Add(b,uint32(a)+1060))
k=Fn37951(m,c,1,j,q)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(b,uint32(a)+1064))
if j!=k{goto i
}
l=k+s
j:d=l
goto b
d:h= *(*int32)(unsafe.Add(b,uint32(a)+1048))
c= *(*int32)(unsafe.Add(b,uint32(a)+1052))
if h!=c{goto h
}
goto e
f:i= -1
goto g
i:l= -1
goto j
}
func Fn37248(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,c,d,aG,aH,y,aI,z,A,B,C,D,e,f,aJ,aK int32
var E,aL,F,G,H,I,J,g,h,aM,aN,K,aO,L,N,O int32
var P,Q,i,j,aP,aQ,R,aR,S,T,U,V,W,k,l,aS int32
var aT,X,aU,Y,Z,aa,ab,ac,n,o,aV,aW,ad,aX,ae,af int32
var ag,ah,ai,p,q,aY,aZ,aj,a0,ak,al,am,an,ao,r,s int32
var a1,a2,ap,a3,aq,ar,as,at,au,t,u,a4,a5,av,a6,aw int32
var ax,ay,az,aA,v,w,a7,a8,aB,a9,aC,aD,aE,aF,b,ba int32
var bb int32
x=9389057
if l0!=x{goto b
}
c:B=0
d:C=B
e:if C==0{b=26753856
goto a
}
D=8932719
if l0!=D{goto f
}
g:H=0
h:I=H
i:if I==0{b=26753868
goto a
}
J=8517950
if l0!=J{goto j
}
k:O=0
l:P=O
m:if P==0{b=26753880
goto a
}
Q=8566016
if l0!=Q{goto n
}
o:U=0
p:V=U
q:if V==0{b=26753892
goto a
}
W=9424174
if l0!=W{goto r
}
s:aa=0
t:ab=aa
u:if ab==0{b=26753904
goto a
}
ac=8517961
if l0!=ac{goto v
}
w:ag=0
x:ah=ag
y:if ah==0{b=26753916
goto a
}
ai=8566026
if l0!=ai{goto z
}
A:am=0
B:an=am
C:if an==0{b=26753928
goto a
}
ao=8932729
if l0!=ao{goto D
}
E:as=0
F:at=as
G:if at==0{b=26753940
goto a
}
au=9433037
if l0!=au{goto H
}
I:ay=0
J:az=ay
K:if az==0{b=26753952
goto a
}
aA=9412165
if l0!=aA{goto L
}
M:aE=0
N:aF=aE
O:if aF!=0{goto P
}
b=26753964
a:ba= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1))=ba
bb= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=bb
P:return
b:if l0==0{goto Q
}
c=l0
d=x
R:aG=int32(*_u8(a,uint32(c)))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[215])))
y=int32(*_u8(a,uint32(d)))
aI=int32(*_u8(a,uint32(y)+uint32(_consts[215])))
z=aH-aI
if z!=0{B=z
goto d
}
A=1
if y!=0{c=c+A
d=d+A
goto R
}
goto c
Q:C= -1
goto e
f:if l0==0{goto S
}
e=l0
f=D
T:aJ=int32(*_u8(a,uint32(e)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[215])))
E=int32(*_u8(a,uint32(f)))
aL=int32(*_u8(a,uint32(E)+uint32(_consts[215])))
F=aK-aL
if F!=0{H=F
goto h
}
G=1
if E!=0{e=e+G
f=f+G
goto T
}
goto g
S:I= -1
goto i
j:if l0==0{goto U
}
g=l0
h=J
V:aM=int32(*_u8(a,uint32(g)))
aN=int32(*_u8(a,uint32(aM)+uint32(_consts[215])))
K=int32(*_u8(a,uint32(h)))
aO=int32(*_u8(a,uint32(K)+uint32(_consts[215])))
L=aN-aO
if L!=0{O=L
goto l
}
N=1
if K!=0{g=g+N
h=h+N
goto V
}
goto k
U:P= -1
goto m
n:if l0==0{goto W
}
i=l0
j=Q
X:aP=int32(*_u8(a,uint32(i)))
aQ=int32(*_u8(a,uint32(aP)+uint32(_consts[215])))
R=int32(*_u8(a,uint32(j)))
aR=int32(*_u8(a,uint32(R)+uint32(_consts[215])))
S=aQ-aR
if S!=0{U=S
goto p
}
T=1
if R!=0{i=i+T
j=j+T
goto X
}
goto o
W:V= -1
goto q
r:if l0==0{goto Y
}
k=l0
l=W
Z:aS=int32(*_u8(a,uint32(k)))
aT=int32(*_u8(a,uint32(aS)+uint32(_consts[215])))
X=int32(*_u8(a,uint32(l)))
aU=int32(*_u8(a,uint32(X)+uint32(_consts[215])))
Y=aT-aU
if Y!=0{aa=Y
goto t
}
Z=1
if X!=0{k=k+Z
l=l+Z
goto Z
}
goto s
Y:ab= -1
goto u
v:if l0==0{goto aa
}
n=l0
o=ac
ab:aV=int32(*_u8(a,uint32(n)))
aW=int32(*_u8(a,uint32(aV)+uint32(_consts[215])))
ad=int32(*_u8(a,uint32(o)))
aX=int32(*_u8(a,uint32(ad)+uint32(_consts[215])))
ae=aW-aX
if ae!=0{ag=ae
goto x
}
af=1
if ad!=0{n=n+af
o=o+af
goto ab
}
goto w
aa:ah= -1
goto y
z:if l0==0{goto ac
}
p=l0
q=ai
ad:aY=int32(*_u8(a,uint32(p)))
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[215])))
aj=int32(*_u8(a,uint32(q)))
a0=int32(*_u8(a,uint32(aj)+uint32(_consts[215])))
ak=aZ-a0
if ak!=0{am=ak
goto B
}
al=1
if aj!=0{p=p+al
q=q+al
goto ad
}
goto A
ac:an= -1
goto C
D:if l0==0{goto ae
}
r=l0
s=ao
af:a1=int32(*_u8(a,uint32(r)))
a2=int32(*_u8(a,uint32(a1)+uint32(_consts[215])))
ap=int32(*_u8(a,uint32(s)))
a3=int32(*_u8(a,uint32(ap)+uint32(_consts[215])))
aq=a2-a3
if aq!=0{as=aq
goto F
}
ar=1
if ap!=0{r=r+ar
s=s+ar
goto af
}
goto E
ae:at= -1
goto G
H:if l0==0{goto ag
}
t=l0
u=au
ah:a4=int32(*_u8(a,uint32(t)))
a5=int32(*_u8(a,uint32(a4)+uint32(_consts[215])))
av=int32(*_u8(a,uint32(u)))
a6=int32(*_u8(a,uint32(av)+uint32(_consts[215])))
aw=a5-a6
if aw!=0{ay=aw
goto J
}
ax=1
if av!=0{t=t+ax
u=u+ax
goto ah
}
goto I
ag:az= -1
goto K
L:if l0==0{goto ai
}
v=l0
w=aA
aj:a7=int32(*_u8(a,uint32(v)))
a8=int32(*_u8(a,uint32(a7)+uint32(_consts[215])))
aB=int32(*_u8(a,uint32(w)))
a9=int32(*_u8(a,uint32(aB)+uint32(_consts[215])))
aC=a8-a9
if aC!=0{aE=aC
goto N
}
aD=1
if aB!=0{v=v+aD
w=w+aD
goto aj
}
goto M
ai:aF= -1
goto O
}
func Fn37410(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,F,e,g,h,o,p,c,q,G,i,b,d,H,I,J int32
var r,K,L,s,t,N,u,O,P,v,w,Q,R,j,x,S int32
var T,U,V,W,y,f,X,Y,z int32
var A,B,Z,k,C,aa,l,D,ab,E int64
n=0
F=m.G0
e=F-16
m.G0=e
g=e+12
A=4
if g==0{goto i
}
p=Fn38022(m,24)
a=m.M
if p==0{i=n
goto b
}
c=p
q=g
j: *_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=A
*_i32(a,uint32(c)+4)=q
G=1
*_u8(a,uint32(c))=uint8(G)
*_u8(a,uint32(c)+1)=uint8(base.B2i32(g==0))
i=c
b:b=i
k:if b==0{goto l
}
if l1!=0{goto m
}
n:f=0
a:if b!=0{goto o
}
p:z=f
q:m.G0=e+16
return z
i:h=Fn38022(m,base.I32_wrap_i64(A))
a=m.M
if h==0{i=n
goto b
}
o=Fn38022(m,24)
a=m.M
if o!=0{c=o
q=h
goto j
}
Fn38023(m,h)
a=m.M
b=0
goto k
l:z= -1
goto q
m:d=l1
r:H= *_i32(a,uint32(d)+4)
if l2&768&H==0{goto c
}
B=0
Z= *_i64(a,uint32(b)+8)
if uint64(Z)<uint64(B){goto s
}
*_i64(a,uint32(b)+16)=B
J=1
*_u8(a,uint32(b))=uint8(J)
t:r=int32(*_u16(a,uint32(d)+8))
K=int32(*_u8(a,uint32(b)))
if K!=1{goto d
}
k= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(k){goto d
}
C=k+2
aa= *_i64(a,uint32(b)+8)
if uint64(C)<=uint64(aa){goto u
}
d:L=0
*_u8(a,uint32(b))=uint8(L)
e:u=int32(*_u16(a,uint32(d)+10))
O=int32(*_u8(a,uint32(b)))
if O!=1{goto f
}
l= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(l){goto f
}
D=l+2
ab= *_i64(a,uint32(b)+8)
if uint64(D)<=uint64(ab){goto v
}
f:P=0
*_u8(a,uint32(b))=uint8(P)
g:R=int32(*_u8(a,uint32(b)))
if R==0{goto w
}
x= -1
S=Fn37437(m,l0,e+12,4)
a=m.M
T=m.ExcPending
if T!=0{goto h
}
if S<0{f=x
goto a
}
E=int64(*_u16(a,uint32(d)+10))
if E==0{goto c
}
U= *_i32(a,uint32(d)+12)
V=Fn37437(m,l0,U,E)
a=m.M
W=m.ExcPending
if W!=0{goto h
}
if V<0{f=x
goto a
}
c:y= *_i32(a,uint32(d))
if y!=0{d=y
goto r
}
goto n
s:I=0
*_u8(a,uint32(b))=uint8(I)
goto t
u:s= *_i32(a,uint32(b)+4)
if s==0{goto e
}
*_i64(a,uint32(b)+16)=C
t=s+base.I32_wrap_i64(k)
N=int32(uint32(r)>>8)
*_u8(a,uint32(t)+1)=uint8(N)
*_u8(a,uint32(t))=uint8(r)
goto e
v:v= *_i32(a,uint32(b)+4)
if v==0{goto g
}
*_i64(a,uint32(b)+16)=D
w=v+base.I32_wrap_i64(l)
Q=int32(uint32(u)>>8)
*_u8(a,uint32(w)+1)=uint8(Q)
*_u8(a,uint32(w))=uint8(u)
goto g
w:j=l0+8
if j!=0{goto x
}
y:f= -1
goto a
x: *_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=20
goto y
h:return 0
o:X=int32(*_u8(a,uint32(b)+1))
if X==1{goto z
}
A:Fn38023(m,b)
a=m.M
goto p
z:Y= *_i32(a,uint32(b)+4)
Fn38023(m,Y)
a=m.M
goto A
}
func Fn37437(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var K,bm,L,bn,v,ag,ah,bo,bp,ai,N,aj,bq,ak,f,p int32
var i,B,br,bs,O,al,am,an,bt,P,bu,Q,ao,ap,bv,bw int32
var R,aq,ar,as,bx,by,at,q,t,u,S,au,av,r,aw,ax int32
var ay,az,aA,bz,C,w,e,bA,x,bB,y,bC,z,A,bD,aB int32
var bE,D,bF,bG,bH,bI,aC,bJ,E,bK,bL,bM,bN,aD,bO,F int32
var bP,bQ,bR,bS,aE,bT,G,bU,bV,bW,bX,aF,aG,aH,s,aI int32
var aJ,aK,aL,aM,bY,bZ,b0,b1,b2,aN,b,c,d,b3,aO,b4 int32
var aP,b5,aQ,b6,aR,b7,aS,b8,aT,b9,aU,ca,aV,cb,aW,cc int32
var aX,cd,aY,ce,aZ,cf,a0,cg,a1,ch,a2,ci,a3,cj,a4,ck int32
var a5,cl,a6,cm,T,H,U,g,a7,V,cn,k,j,co,h,a8 int32
var cp,cq,a9,cr,cs,ba,ct,cu,bb,cv,cw,bc,cx,cy,bd,cz int32
var cA,be,bf,cB,cC,bg,bh,W,l,n,I,cD,cE,X,cF,bi int32
var cG,Y,cH,cI,Z,cJ,cK,aa,cL,cM,ab,cN,cO,ac,cP,cQ int32
var o,ad,cR int32
var cS,ae,J,bj,bk,af,bl int64
K= *_i32(a,uint32(l0))
if 0<=l2{goto h
}
i:L=K+12
if L!=0{goto j
}
k:ae= -1
l:if ae<0{goto m
}
if l2!=ae{goto n
}
aj= *_i32(a,uint32(l0)+100)
if aj==0{goto c
}
if l2==0{goto c
}
bq= *_i32(a,uint32(aj))
ak=bq
J=0
o:f=l1+base.I32_wrap_i64(J)
bj=4294967295
bk=l2-J
if uint64(bj)<=uint64(bk){goto p
}
af=bk
q:p=base.I32_wrap_i64(af)
i=0
if f==i{goto r
}
B=ak^ -1
if 23<=uint32(p){goto s
}
T=f
H=p
U=B
t:if 8<=uint32(H){goto u
}
l=T
n=H
I=U
v:if n==0{o=I
goto a
}
cD=int32(*_u8(a,uint32(l)))
cE= *_i32(a,uint32((cD^I)&255<<2)+uint32(_consts[216]))
X=cE^int32(uint32(I)>>8)
if n==1{o=X
goto a
}
cF=int32(*_u8(a,uint32(l)+1))
bi=2
cG= *_i32(a,uint32((cF^X)&255<<(uint(bi)%32))+uint32(_consts[216]))
Y=cG^int32(uint32(X)>>8)
if n==bi{o=Y
goto a
}
cH=int32(*_u8(a,uint32(l)+2))
cI= *_i32(a,uint32((cH^Y)&255<<2)+uint32(_consts[216]))
Z=cI^int32(uint32(Y)>>8)
if n==3{o=Z
goto a
}
cJ=int32(*_u8(a,uint32(l)+3))
cK= *_i32(a,uint32((cJ^Z)&255<<2)+uint32(_consts[216]))
aa=cK^int32(uint32(Z)>>8)
if n==4{o=aa
goto a
}
cL=int32(*_u8(a,uint32(l)+4))
cM= *_i32(a,uint32((cL^aa)&255<<2)+uint32(_consts[216]))
ab=cM^int32(uint32(aa)>>8)
if n==5{o=ab
goto a
}
cN=int32(*_u8(a,uint32(l)+5))
cO= *_i32(a,uint32((cN^ab)&255<<2)+uint32(_consts[216]))
ac=cO^int32(uint32(ab)>>8)
if n==6{o=ac
goto a
}
cP=int32(*_u8(a,uint32(l)+6))
cQ= *_i32(a,uint32((cP^ac)&255<<2)+uint32(_consts[216]))
o=cQ^int32(uint32(ac)>>8)
a:ad=o^ -1
w:cR= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(cR))=ad
bl=J+af
if uint64(bl)<uint64(l2){ak=ad
J=bl
goto o
}
c:return 0
x:cS=Fn37455(m,K,l1,l2,11)
a=m.M
bn=m.ExcPending
if bn!=0{goto y
}
ae=cS
goto l
h:bm= *_i32(a,uint32(K)+36)
if bm==1{goto x
}
goto i
j: *_i32(a,uint32(L)+4)=0
*_i32(a,uint32(L))=18
goto k
y:return 0
m:v=l0+8
ag= *_i32(a,uint32(l0))
if ag==0{goto z
}
ah=Fn37471(m,ag)
a=m.M
if v==0{goto d
}
bo= *_i32(a,uint32(ah))
*_i32(a,uint32(v))=bo
bp= *_i32(a,uint32(ah)+4)
ai=bp
A: *_i32(a,uint32(v)+4)=ai
d:return-1
z:if v==0{goto d
}
*_i32(a,uint32(v))=18
ai=0
goto A
n:N=l0+8
if N!=0{goto B
}
C:return-1
B: *_i32(a,uint32(N)+4)=27
*_i32(a,uint32(N))=6
goto C
p:af=bj
goto q
r:ad=0
goto w
s:if f&3==0{q=f
t=p
u=B
goto b
}
br=int32(*_u8(a,uint32(f)))
bs= *_i32(a,uint32((br^B)&255<<2)+uint32(_consts[216]))
O=bs^int32(uint32(B)>>8)
al=1
am=f+al
an=p-al
if an==0{goto e
}
if am&3==0{goto e
}
bt=int32(*_u8(a,uint32(f)+1))
P=2
bu= *_i32(a,uint32((bt^O)&255<<(uint(P)%32))+uint32(_consts[216]))
Q=bu^int32(uint32(O)>>8)
ao=f+P
ap=p-P
if ap==0{goto f
}
if ao&3==0{goto f
}
bv=int32(*_u8(a,uint32(f)+2))
bw= *_i32(a,uint32((bv^Q)&255<<2)+uint32(_consts[216]))
R=bw^int32(uint32(Q)>>8)
aq=3
ar=f+aq
as=p-aq
if as==0{goto g
}
if ar&3==0{goto g
}
bx=int32(*_u8(a,uint32(f)+3))
by= *_i32(a,uint32((bx^R)&255<<2)+uint32(_consts[216]))
at=4
q=f+at
t=p-at
u=by^int32(uint32(R)>>8)
b:S=base.I32_div_u_s(t,int32(20))
au=S-1
if au==0{goto D
}
av=u
r=q
aw=i
ax=i
ay=i
az=i
aA=au
E:bz= *_i32(a,uint32(r))
C=bz^av
w=22
e=1020
bA= *_i32(a,uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[217]))
x=14
bB= *_i32(a,uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[218]))
y=6
bC= *_i32(a,uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[219]))
z=255
A=2
bD= *_i32(a,uint32(C&z<<(uint(A)%32))+uint32(_consts[220]))
aB=bA^(bB^(bC^bD))
bE= *_i32(a,uint32(r+16))
D=bE^az
bF= *_i32(a,uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[217]))
bG= *_i32(a,uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[218]))
bH= *_i32(a,uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[219]))
bI= *_i32(a,uint32(D&z<<(uint(A)%32))+uint32(_consts[220]))
aC=bF^(bG^(bH^bI))
bJ= *_i32(a,uint32(r+12))
E=bJ^ay
bK= *_i32(a,uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[217]))
bL= *_i32(a,uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[218]))
bM= *_i32(a,uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[219]))
bN= *_i32(a,uint32(E&z<<(uint(A)%32))+uint32(_consts[220]))
aD=bK^(bL^(bM^bN))
bO= *_i32(a,uint32(r+8))
F=bO^aw
bP= *_i32(a,uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[217]))
bQ= *_i32(a,uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[218]))
bR= *_i32(a,uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[219]))
bS= *_i32(a,uint32(F&z<<(uint(A)%32))+uint32(_consts[220]))
aE=bP^(bQ^(bR^bS))
bT= *_i32(a,uint32(r+4))
G=bT^ax
bU= *_i32(a,uint32(int32(uint32(G)>>(uint(w)%32))&e)+uint32(_consts[217]))
bV= *_i32(a,uint32(int32(uint32(G)>>(uint(x)%32))&e)+uint32(_consts[218]))
bW= *_i32(a,uint32(int32(uint32(G)>>(uint(y)%32))&e)+uint32(_consts[219]))
bX= *_i32(a,uint32(G&z<<(uint(A)%32))+uint32(_consts[220]))
aF=bU^(bV^(bW^bX))
aG=aA-1
if aG!=0{av=aB
r=r+20
aw=aE
ax=aF
ay=aD
az=aC
aA=aG
goto E
}
aH=20
s=q+S*aH-aH
aI=aB
aJ=aE
aK=aF
aL=aD
aM=aC
F:bY= *_i32(a,uint32(s)+16)
bZ= *_i32(a,uint32(s)+12)
b0= *_i32(a,uint32(s)+8)
b1= *_i32(a,uint32(s)+4)
b2= *_i32(a,uint32(s))
aN=b2^aI
b=8
c=255
d=2
b3= *_i32(a,uint32(aN&c<<(uint(d)%32))+uint32(_consts[216]))
aO=int32(uint32(aN)>>(uint(b)%32))^b3
b4= *_i32(a,uint32(aO&c<<(uint(d)%32))+uint32(_consts[216]))
aP=int32(uint32(aO)>>(uint(b)%32))^b4
b5= *_i32(a,uint32(aP&c<<(uint(d)%32))+uint32(_consts[216]))
aQ=int32(uint32(aP)>>(uint(b)%32))^b5
b6= *_i32(a,uint32(aQ&c<<(uint(d)%32))+uint32(_consts[216]))
aR=b1^(b6^aK)^int32(uint32(aQ)>>(uint(b)%32))
b7= *_i32(a,uint32(aR&c<<(uint(d)%32))+uint32(_consts[216]))
aS=int32(uint32(aR)>>(uint(b)%32))^b7
b8= *_i32(a,uint32(aS&c<<(uint(d)%32))+uint32(_consts[216]))
aT=int32(uint32(aS)>>(uint(b)%32))^b8
b9= *_i32(a,uint32(aT&c<<(uint(d)%32))+uint32(_consts[216]))
aU=int32(uint32(aT)>>(uint(b)%32))^b9
ca= *_i32(a,uint32(aU&c<<(uint(d)%32))+uint32(_consts[216]))
aV=b0^(ca^aJ)^int32(uint32(aU)>>(uint(b)%32))
cb= *_i32(a,uint32(aV&c<<(uint(d)%32))+uint32(_consts[216]))
aW=int32(uint32(aV)>>(uint(b)%32))^cb
cc= *_i32(a,uint32(aW&c<<(uint(d)%32))+uint32(_consts[216]))
aX=int32(uint32(aW)>>(uint(b)%32))^cc
cd= *_i32(a,uint32(aX&c<<(uint(d)%32))+uint32(_consts[216]))
aY=int32(uint32(aX)>>(uint(b)%32))^cd
ce= *_i32(a,uint32(aY&c<<(uint(d)%32))+uint32(_consts[216]))
aZ=bZ^(ce^aL)^int32(uint32(aY)>>(uint(b)%32))
cf= *_i32(a,uint32(aZ&c<<(uint(d)%32))+uint32(_consts[216]))
a0=int32(uint32(aZ)>>(uint(b)%32))^cf
cg= *_i32(a,uint32(a0&c<<(uint(d)%32))+uint32(_consts[216]))
a1=int32(uint32(a0)>>(uint(b)%32))^cg
ch= *_i32(a,uint32(a1&c<<(uint(d)%32))+uint32(_consts[216]))
a2=int32(uint32(a1)>>(uint(b)%32))^ch
ci= *_i32(a,uint32(a2&c<<(uint(d)%32))+uint32(_consts[216]))
a3=bY^(ci^aM)^int32(uint32(a2)>>(uint(b)%32))
cj= *_i32(a,uint32(a3&c<<(uint(d)%32))+uint32(_consts[216]))
a4=int32(uint32(a3)>>(uint(b)%32))^cj
ck= *_i32(a,uint32(a4&c<<(uint(d)%32))+uint32(_consts[216]))
a5=int32(uint32(a4)>>(uint(b)%32))^ck
cl= *_i32(a,uint32(a5&c<<(uint(d)%32))+uint32(_consts[216]))
a6=int32(uint32(a5)>>(uint(b)%32))^cl
cm= *_i32(a,uint32(a6&c<<(uint(d)%32))+uint32(_consts[216]))
T=s+20
H=t+S*-20
U=int32(uint32(a6)>>(uint(b)%32))^cm
goto t
e:q=am
t=an
u=O
goto b
f:q=ao
t=ap
u=Q
goto b
g:q=ar
t=as
u=R
goto b
D:s=q
aI=u
aJ=i
aK=i
aL=i
aM=i
goto F
u:g=T
a7=H
V=U
G:cn=int32(*_u8(a,uint32(g)))
k=255
j=2
co= *_i32(a,uint32((cn^V)&k<<(uint(j)%32))+uint32(_consts[216]))
h=8
a8=co^int32(uint32(V)>>(uint(h)%32))
cp=int32(*_u8(a,uint32(g+1)))
cq= *_i32(a,uint32((cp^a8)&k<<(uint(j)%32))+uint32(_consts[216]))
a9=int32(uint32(a8)>>(uint(h)%32))^cq
cr=int32(*_u8(a,uint32(g+j)))
cs= *_i32(a,uint32((cr^a9)&k<<(uint(j)%32))+uint32(_consts[216]))
ba=int32(uint32(a9)>>(uint(h)%32))^cs
ct=int32(*_u8(a,uint32(g+3)))
cu= *_i32(a,uint32((ct^ba)&k<<(uint(j)%32))+uint32(_consts[216]))
bb=int32(uint32(ba)>>(uint(h)%32))^cu
cv=int32(*_u8(a,uint32(g+4)))
cw= *_i32(a,uint32((cv^bb)&k<<(uint(j)%32))+uint32(_consts[216]))
bc=int32(uint32(bb)>>(uint(h)%32))^cw
cx=int32(*_u8(a,uint32(g+5)))
cy= *_i32(a,uint32((cx^bc)&k<<(uint(j)%32))+uint32(_consts[216]))
bd=int32(uint32(bc)>>(uint(h)%32))^cy
cz=int32(*_u8(a,uint32(g+6)))
cA= *_i32(a,uint32((cz^bd)&k<<(uint(j)%32))+uint32(_consts[216]))
be=int32(uint32(bd)>>(uint(h)%32))^cA
bf=7
cB=int32(*_u8(a,uint32(g+bf)))
cC= *_i32(a,uint32((cB^be)&k<<(uint(j)%32))+uint32(_consts[216]))
bg=int32(uint32(be)>>(uint(h)%32))^cC
bh=g+h
W=a7-h
if uint32(bf)<uint32(W){g=bh
a7=W
V=bg
goto G
}
l=bh
n=W
I=bg
goto v
}
func Fn37492(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var v,b,c,d,e,f,g,h,w,i,j,x,y,k,l,n int32
var z,o,A,B,p,q,C,D,r,s int32
var t,u int64
v=m.G0
b=v-16
m.G0=b
if l3!=0{c=l2
t=l3
d=l1
for{e=int32(*_u8(a,uint32(c)))
if l1!=0{f= *_i32(a,uint32(l0)+8)
g=e^int32(uint32((f&65533^3)*(f|2))>>8)
*_u8(a,uint32(d))=uint8(g)
h=g
}else{h=e
}
*_u8(a,uint32(b)+15)=uint8(h)
w= *_i32(a,uint32(l0))
i=b+15
if i==0{k=0
}else{j=w^ -1^ -1
x=int32(*_u8(a,uint32(i)))
y= *_i32(a,uint32((x^j)&255<<2)+uint32(_consts[216]))
k=y^int32(uint32(j)>>8)^ -1
}
l= -1
n=k^l
*_i32(a,uint32(l0))=n
z= *_i32(a,uint32(l0)+4)
o=(z+n&255)*134775813+1
*_i32(a,uint32(l0)+4)=o
A=int32(uint32(o)>>24)
*_u8(a,uint32(b)+15)=uint8(A)
B= *_i32(a,uint32(l0)+8)
p=b+15
if p==0{r=0
}else{q=B^l^ -1
C=int32(*_u8(a,uint32(p)))
D= *_i32(a,uint32((C^q)&255<<2)+uint32(_consts[216]))
r=D^int32(uint32(q)>>8)^ -1
}
*_i32(a,uint32(l0)+8)=r^ -1
s=1
u=t-1
if u!=0{c=c+s
t=u
d=d+s
continue
}
break
break
}
}else{}
m.G0=b+16
return
}
func Fn37875(m*base.Module,l0 float32)float32{a:=m.M
var c int32
var d,e,f float32
var k,l,g,h,i,b,n,o float64
var j,p int64
c=int32(uint32(base.I32_reinterpret_f32(l0))>>20)&2047
if uint32(c)<1067{goto a
}
if base.F32_eq(l0,math.Float32frombits(uint32(0xff800000)))!=0{f=float32(0)
goto b
}
if 2040<=uint32(c){goto c
}
if base.F32_gt(l0,float32(88.72283))!=0{goto d
}
if base.F32_lt(l0,float32(-103.97208))==0{goto a
}
e=float32(2.524355e-29)
return base.F32_mul(e,e)
b:return f
a:k= *(*float64)(unsafe.Add(a,_consts[221]))
l= *(*float64)(unsafe.Add(a,_consts[222]))
g=base.F64_mul(l,base.F64_promote_f32(l0))
h= *(*float64)(unsafe.Add(a,_consts[223]))
i=base.F64_add(g,h)
b=base.F64_sub(g,base.F64_sub(i,h))
n= *(*float64)(unsafe.Add(a,_consts[224]))
o= *(*float64)(unsafe.Add(a,_consts[225]))
j=base.I64_reinterpret_f64(i)
p= *_i64(a,uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[226]))
f=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k,b),n),base.F64_mul(b,b)),base.F64_add(base.F64_mul(o,b),float64(1))),base.F64_reinterpret_i64(j<<47+p)))
goto b
c:return base.F32_add(l0,l0)
d:d=float32(1.5845633e+29)
return base.F32_mul(d,d)
}
func Fn38005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,d,t,e,f,l,u,n,o,p,g,h,v,i,q int32
var j,k,r,w int32
var c int64
s=m.G0
b=s-32
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
d=int32(*_u8(a,uint32(l1)))
if d==0{goto b
}
t=int32(*_u8(a,uint32(l1)+1))
if t!=0{goto c
}
k=0
d:r=k+1
w=int32(*_u8(a,uint32(l0+k)))
if w==d{k=r
goto d
}
return r-1
b:return 0
c:e=l1+1
f=d
e:l=b+int32(uint32(f)>>3)&28
u= *_i32(a,uint32(l))
n=1
*_i32(a,uint32(l))=int32(int64(u)|int64(n<<(uint(f)%32)))
o=int32(*_u8(a,uint32(e)))
if o!=0{e=e+n
f=o
goto e
}
p=int32(*_u8(a,uint32(l0)))
if p==0{j=l0
goto a
}
g=l0
h=p
f:v= *_i32(a,uint32(b+int32(uint32(h)>>3)&28))
if int32(uint32(v)>>(uint(h)%32))&1==0{j=g
goto a
}
i=g+1
q=int32(*_u8(a,uint32(i)))
if q!=0{g=i
h=q
goto f
}
j=i
a:return j-l0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
