//go:build !arm64 && !amd64

package p220
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p219"
"unsafe"
)
func Fn238(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,H,b,t,I,f,J,u,K,L,g,N,v,O,P,h int32
var Q,w,R,S,i,j,x,y,z,A,T,U,k,V,B,c int32
var W,X,C,l,Y,n,Z int32
var aa,ab,ac,D,ad,ae,e,o,p,d,af,q,E,F,r,G int64
s=0
H=m.G0
b=H-32
m.G0=b
*_i64(a,uint32(b)+8)=1
t= *_i32(a,uint32(l0)+28)
if t&-2!=2{goto e
}
f=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==4{goto f
}
u=1
K=Fn11526(m,f,b+24,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{i=f
j=u
goto c
}
g:g=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto h
}
v=2
O=Fn11526(m,g,b+16,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{i=g
j=v
goto c
}
i:if t==2{goto b
}
h=l0+80
Q=int32(*_u8(a,uint32(l0)+88))
if Q==4{goto j
}
w=3
R=Fn11526(m,h,b+8,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto b
}
i=h
j=w
c:x=i
y=j
z=9
k:A=0
Fn11503(m,z,y,A,A,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l:m.G0=b+32
return
b:U= *_i32(a,uint32(l0)+16)
k=Fn132(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
B=k-8
c= *_i32(a,uint32(B))
if c==0{goto m
}
D=1
*_i64(a,uint32(c)+16)=D
*_i64(a,uint32(c)+8)=D
ad= *_i64(a,uint32(b)+16)
ae= *_i64(a,uint32(b)+8)
e= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c))=e
base.MemoryFill(m,c+72,int32(0),int32(104))
o=base.I64_rem_s(e,int64(100))
p=base.I64_rem_s(e,int64(400))
if e&3==0{goto n
}
o:l=9854432
d:d=7
af=int64(*_i32(a,uint32(l)+4))
q=63
E=o>>(uint(q)%64)&100+o
Y=base.I32_div_u_s(base.I32_wrap_i64(p>>(uint(q)%64)&400+p)&65535,int32(100))
F=base.I64_rem_s(af+(E+int64(uint64(E)>>2)-base.I64_extend_i32_u(Y<<1))+d,d)
r=F>>(uint(q)%64)&d+F
if 4<r{goto p
}
G=r
q:n= *_i32(a,uint32(B))
*_i32(a,uint32(n)+196)=1
*_i64(a,uint32(n)+88)=ad*d+ae-G-7
Fn387(m,n,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=k
goto l
e:Fn11502(m,2,3)
a=m.M
I=m.ExcPending
if I==0{x=s
y=s
z=1
goto k
}
a:return
f:aa= *_i64(a,uint32(f))
*_i64(a,uint32(b)+24)=aa
goto g
h:ab= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=ab
goto i
j:ac= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=ac
goto b
m:W= *_i32(a,uint32(k)+16)
Fn195(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto r
n:C=9854368
if o!=0{l=C
goto d
}
if p==0{l=C
goto d
}
goto o
p:G=r-d
goto q
}
func Fn290(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,c,k,l,n,o,p,q,r,s,d,t,u,v,w int32
var x,y,z,A,e,B,C,D,E,F,G,H,I,f,J,K int32
var L,g,N,O,P,Q,R,S,T,U,h,V,W,X,i,Y int32
var Z int32
var aa int64
_,_,_,_,_,_,_,_,_,_,_=l,r,u,z,C,H,K,Q,S,V,Y
j=m.G0
b=j-16
m.G0=b
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
*_i32(a,uint32(b)+8)=1
c:r=Fn13293(m,l1,8471742,5,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
if d!=0{goto d
}
*_i32(a,uint32(b)+8)=1
e:z=Fn13293(m,l1,8485641,7,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
if e!=0{goto f
}
*_i32(a,uint32(b)+8)=1
g:H=Fn13293(m,l1,9007401,3,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
if f!=0{goto h
}
*_i32(a,uint32(b)+8)=1
i:Q=Fn13293(m,l1,8800706,8,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+8)=4
aa=int64(*_i32(a,uint32(l0)+20))
*_i64(a,uint32(b))=aa
S=Fn13293(m,l1,8597753,11,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(l0)+25))
if U!=0{goto j
}
h=2
k: *_i32(a,uint32(b)+8)=h
V=Fn13293(m,l1,8896852,18,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u8(a,uint32(l0)+26))
if X!=0{goto l
}
i=2
m: *_i32(a,uint32(b)+8)=i
Y=Fn13293(m,l1,8896908,16,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
m.G0=b+16
return
b:k= *_i32(a,uint32(l0)+4)
l=Fn11547(m,b,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b))
p=Fn371(m,c)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(o-8))=p
goto c
}
a:return
d:t= *_i32(a,uint32(l0)+4)
u=Fn11547(m,b,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b))
x=Fn371(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(w-8))=x
goto e
f:B= *_i32(a,uint32(l0)+4)
C=Fn11547(m,b,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b))
F=Fn371(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(E-8))=F
goto g
h:J= *(*int32)(unsafe.Add(a,_consts[0]))
K=Fn11547(m,b,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g= *_i32(a,uint32(b))
N=Fn374(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=1
*_u8(a,uint32(g-8))=uint8(P)
*_i32(a,uint32(g-16))=N
goto i
j:h=3
goto k
l:i=3
goto m
}
func Fn466(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,y,b,h,i,z,e,A,B,j,k,C,d,l,f,n int32
var o,p,D,q,r,s,t,u,v,w,E,F,c,x,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
g=0
y=m.G0
b=y-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto e
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto f
}
j=1
k=Fn11520(m,e,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k!=0{d=k
goto d
}
q=e
r=j
s=4
g:t=9
u=s
v=q
w=r
h:Fn11503(m,t,w,0,u,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+32
return
c:x= *_i32(a,uint32(d)+16)
if x==0{goto i
}
if 257<=uint32(x){goto j
}
if c!=0{goto k
}
R= *(*int32)(unsafe.Add(a,_consts[1]))
S= *_i32(a,uint32(l0)+16)
Fn11636(m,R,S,8805745,3,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[1]))
V= *_i32(a,uint32(l0)+16)
Fn11632(m,U,V,8396244,8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
l:F= *_i32(a,uint32(f))
c=F
goto c
e:i=1
Fn11502(m,i,2)
a=m.M
z=m.ExcPending
if z==0{t=i
u=0
v=g
w=g
goto h
}
a:return
d:l=0
if h==1{c=l
goto c
}
f=l0- -64
n=int32(*_u8(a,uint32(l0)+72))
if n==6{goto l
}
if n==1{c=l
goto c
}
o=2
p=Fn11520(m,f,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if p!=0{c=p
goto c
}
q=f
r=o
s=5
goto g
f:B= *_i32(a,uint32(e))
d=B
goto d
i:Fn11516(m,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j: *_i32(a,uint32(b))=256
Fn11511(m,1,8583572,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
k:I= *_i32(a,uint32(c)+16)
if 129<=uint32(I){goto m
}
K= *(*int32)(unsafe.Add(a,_consts[1]))
L= *_i32(a,uint32(l0)+16)
Fn11636(m,K,L,8805745,3,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[1]))
P= *_i32(a,uint32(l0)+16)
Fn11636(m,O,P,8396244,8,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
m: *_i32(a,uint32(b)+16)=128
Fn11511(m,2,8583572,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,v,b,f,w,h,d,i,x,j,y,z,k,A,l,B int32
var e,C,D,E,p,F,G,n,H,I,q,J,K,L,r,s int32
var N,O,o,t,u,P,Q,c int32
g=0
v=m.G0
b=v-32
m.G0=b
*_i32(a,uint32(l3))=g
*_i32(a,uint32(l2))=g
*_i32(a,uint32(l4))=g
f=1
w= *(*int32)(unsafe.Add(a,_consts[2]))
h=Fn18785(m,l0+24,w)
a=m.M
if h==0{c=f
goto b
}
d= *_i32(a,uint32(h)+4)
if d==0{c=f
goto b
}
i= *_i32(a,uint32(d)+100)
if i==0{c=f
goto b
}
x= *_i32(a,uint32(i)+4)
if x==0{c=f
goto b
}
j=0
y=Fn636(m,h,i+4,j,j,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{c=j
goto b
}
k=1
A=int32(*_u8(a,uint32(b)+24))
if A==k{c=k
goto b
}
l=Fn464(m,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=Fn465(m,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l==0{goto c
}
if e==0{goto d
}
G= *_i32(a,uint32(l)+16)
n=Fn637(m,l0,l+20,G,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n==0{goto e
}
q= *_i32(a,uint32(e)+16)
if 129<=uint32(q){goto f
}
r= *_i32(a,uint32(d)+104)
if r==0{goto g
}
o=q
t=r
h:if o!=0{goto i
}
j:u= *_i32(a,uint32(e)+16)
*_i32(a,uint32(d)+108)=u
*_i32(a,uint32(l4))=n
P= *_i32(a,uint32(d)+104)
*_i32(a,uint32(l2))=P
*_i32(a,uint32(l3))=u
Fn13803(m,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=k
b:m.G0=b+32
return c
a:return 0
c:Fn13803(m,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto b
d:Fn13803(m,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=0
Fn13880(m,8396113,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=p
goto b
e:Fn13803(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=base.B2i32(l1!=0)
goto b
f: *_i32(a,uint32(b))=128
Fn13880(m,8583559,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn16556(m,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn13803(m,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=0
goto b
g:s=Fn11445(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d)+104)=s
O= *_i32(a,uint32(e)+16)
o=O
t=s
goto h
i:base.MemoryCopy(m,t,e+20,o)
goto j
}
func Fn648(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,l,n,o,p,f,q,g,h,r,i,s,e,t,u int32
var c,j,v,k int32
a=l0
a:d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch d{case 0:goto d
default:case 85,86,87,88,89,90,94,95,96:goto e
case 91,92,93,97:goto f
case 112:goto g
case 117:k=a
goto c
case 119:goto h
case 154,156,158,160,162:goto i
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[3]))))
c=a+u
if l1==0{a=c
goto a
}
if 55<uint32((d-29)&255){a=c
goto a
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(c-1))))
if uint32(j)<192{a=c
goto a
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(j&63)+uint32(_consts[4]))))
a=c+v
goto a
c:return k
d:k=0
goto c
b:t=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[3]))))
a=t+(a+e)
goto a
i:s=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
e=s
goto b
f:h=2
r=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
if uint32((r-15)&255)<uint32(h){goto j
}
i=0
k:e=i
goto b
e:f=2
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if uint32((q-15)&255)<uint32(f){goto l
}
g=0
m:e=g
goto b
h:o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+6)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+5)))
a=o+(a+p<<8)
goto a
g:l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
a=l+(a+n<<8)
goto a
l:g=f
goto m
j:i=h
goto k
}
func Fn916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,Z,aa,ab,ac,ad,ae,w,d,x,b,k,af,l,n,o int32
var y,z,A,p,B,q,C,r,ag,ah,ai,e,aj,h,ak,D int32
var E,F,al,G,H,am,I,c,s,i,J,K,an,ao,ap,L int32
var N,O,P,t,Q,u,v,R,f,S,g int32
var T,U,V,aq,ar,as,at,W,au,X,av,Y,aw,ax int64
_=aj
j=0
if l0==j{g=j
goto a
}
T= *_i64(a,uint32(l1)+8)
if T==0{goto j
}
V=T
k:aq=int64(*_u32(a,uint32(l0)+16))
ar=base.I64_rem_u_s(V,aq)
aa= *(*int32)(unsafe.Add(a,_consts[5]))
if aa==0{goto l
}
m:ae= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(ae+base.I32_wrap_i64(ar)<<2))
if w!=0{goto n
}
o:H=0
am= *(*int32)(unsafe.Add(a,_consts[5]))
if am!=0{g=H
goto a
}
I=H
p:c= *_i32(a,uint32(l0))
s=0
i= *_i32(a,uint32(c))
J=i&128
K=i&15
if K==s{u=s
v=s
goto b
}
an=28255056
ao= *(*int32)(unsafe.Add(a,_consts[6]))
if ao!=an{goto q
}
r:ap= *(*int32)(unsafe.Add(a,_consts[7]))
L= *_i32(a,uint32(c)+4)
if ap!=L&1073741823{goto d
}
if i&3!=1{goto e
}
N= *_i32(a,uint32(c)+20)
if N==0{goto e
}
*_i32(a,uint32(c)+20)=N-1
s:g=I
a:return g
j:Z= *_i32(a,uint32(l1)+16)
U=Fn13773(m,l1+20,Z)
a=m.M
*_i64(a,uint32(l1)+8)=U
V=U
goto k
l:ab= *_i32(a,uint32(l0))
ac=Fn876(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto f
}
if ac==0{g=j
goto a
}
goto m
f:return 0
n:as= *_i64(a,uint32(l1)+8)
d= *_i32(a,uint32(l0))
x=w
t:b=x+d
at= *_i64(a,uint32(b)+96)
if at!=as{goto c
}
k= *_i32(a,uint32(b)+104)
af= *_i32(a,uint32(l1)+16)
if k!=af{goto c
}
l=0
if k==l{q=l
goto g
}
n=b+108
o=l1+20
y=k
u:z=int32(*_u8(a,uint32(n)))
A=int32(*_u8(a,uint32(o)))
if z==A{goto v
}
q=z-A
g:if q!=0{goto c
}
C= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(b))
*_i32(a,uint32(C+d))=r
if r!=0{goto w
}
x:W= *_i64(a,uint32(d)+80)
if W!=0{goto y
}
z:X= *_i64(a,uint32(d)+72)
if X!=0{goto A
}
B:av= *_i64(a,uint32(b)+16)
if av<=0{goto C
}
ai=m.G0
e=ai-16
m.G0=e
*_i64(a,uint32(e)+8)=0
Y=1000000000
aj=Fn37745(m,0,Y,e+8)
a=m.M
aw= *_i64(a,uint32(e)+8)
ax=base.I64_div_u_s(aw,Y)
m.G0=e+16
h= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(h)+128)
*_i32(a,uint32(b))=ak
*_i32(a,uint32(b)+4)=128
D=b-h
*_i32(a,uint32(h)+128)=D
*_i64(a,uint32(b)+48)=ax
E= *_i32(a,uint32(b))
if E==0{goto h
}
*_i32(a,uint32(E+h)+4)=D
h:F=1
al= *(*int32)(unsafe.Add(a,_consts[5]))
if al==0{I=F
goto p
}
g=F
goto a
c:G= *_i32(a,uint32(b))
if G!=0{x=G
goto t
}
goto o
v:p=1
B=y-p
if B!=0{n=n+p
o=o+p
y=B
goto u
}
q=l
goto g
w: *_i32(a,uint32(r+d)+4)=C
goto x
y:au= *_i64(a,uint32(b)+64)
*_i64(a,uint32(d)+80)=W-au
goto z
A: *_i64(a,uint32(d)+72)=X-1
goto B
C:ag= *_i32(a,uint32(l0)+8)
Fn924(m,ag,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto f
}
goto h
d:goto s
b:R=c+4
D:f= *_i32(a,uint32(R))
if f==f{goto E
}
S=f
F: *_i32(a,uint32(R))=S
if f!=f{goto D
}
if K==0{goto i
}
if J==0{goto i
}
*_i32(a,uint32(v)+80)=0
i:goto d
q:Fn37797(m)
a=m.M
goto r
e:if J!=0{goto G
}
H:O=L<<1&(i<<29)>>31&2147483647
P= *_i32(a,uint32(c)+12)
t= *_i32(a,uint32(c)+16)
*_i32(a,uint32(P))=t
Q=28255056
if t==28255128{u=O
v=Q
goto b
}
*_i32(a,uint32(t-4))=P
u=O
v=Q
goto b
G: *(*int32)(unsafe.Add(a,_consts[8]))=c+16
goto H
E:S=u
goto F
}
func Fn1101(m*base.Module,l0 int32,l1 int32){a:=m.M
var bV,bW,b,bX,bY,bZ,L,d,i,av,b0,e,N,O,b1,aw int32
var ax,ay,P,Q,b2,k,R,az,S,T,s,j,aA,aB,t,aC int32
var aD,b3,aE,aF,b4,B,aG,C,aH,u,aI,aJ,U,aK,b5,b6 int32
var aL,aM,b7,aN,b8,aO,aP,aQ,aR,aS,aT,V,W,b9,X,Y int32
var D,E,aU,v,aV,Z,aW,g,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,cj,ck,cl,cm,aX,cn,co,cp,aY,cq,cr,aZ,cs,ct,cu int32
var a0,cv,a1,cw int32
var w,a2,a3,aa,a4,a5,a6,a7,a8,ab,a9,ba,bb,bc,bd,be int64
var bf,ac,o,F,bg,bh,bi,bj,bk,bl,x,l,G,bm,ad,ae int64
var af,n,ag,y,c,bn,p,bo,f,h,bp,bq,br,z,ah,ai int64
var bs,q,bt,aj,bu,ak,bv,al,bw,bx,cx,by,bz,bA,bB,bC int64
var bD,H,am,bE,bF,bG,bH,bI,bJ,bK,an,I,ao,bL,bM,bN int64
var bO,bP,bQ,ap,J,aq,ar,A,as,at,bR,r,bS,au,K,bT int64
var bU int64
_=b3
bV=0
bW=m.G0
b=bW-96
m.G0=b
*_i64(a,uint32(b)+80)=0
*_u8(a,uint32(b)+79)=uint8(bV)
bX= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+80
*_i32(a,uint32(b)+36)=b+79
*_i32(a,uint32(b)+32)=b+88
bY=Fn11538(m,bX,8800388,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
if bY== -1{goto d
}
w= *_i64(a,uint32(b)+88)
L=b+72
d=b+68
i=b- -64
av=0
b0=m.G0
e=b0-32
m.G0=e
if uint64(w-324542847)<=18446744073385356766{goto p
}
O=base.I32_div_u_s(base.I32_wrap_i64(w)-347687,int32(6940))
a2=base.I64_extend_i32_u(O)
a3=a2*45971+31524
aa=16
a4=int64(uint64(a3)>>(uint(aa)%64))+a2*2744
b1=base.I32_div_u_s(base.I32_wrap_i64(a4),int32(25920))
a5=base.I64_extend_i32_u(b1)
a6=(a5*281474976684736+a4)<<(uint(aa)%64)|a3&65535
a7=base.I64_div_u_s(a6,int64(25920))
a8=a7*-25920+a6
ab=a7|a5<<(uint(aa)%64)
a9=w-354627
if ab<a9{goto q
}
o=ab
F=a8
ay=O
r:bg=w-348071
if o<=bg{goto s
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e)+16)=F
*_i64(a,uint32(e)+24)=o
bm=base.I64_rem_u_s(o,int64(7))
ad=o
ae=bm
S=base.I32_wrap_i64(bm)
af=F
T=av
h:n=ad
ag=ae
s=S
y=af
j=T
aA=1
t:c=w-347997
if y<=19439{goto u
}
bn=n+1
aB=s+1
if aB==7{bo=bn
goto v
}
p=bn
t=aB
e:if 5<uint32(t){f=p
goto i
}
if int32(1)<<(uint(t)%32)&41==0{f=p
goto i
}
bo=p
v:f=bo+1
i:aC=ay*19
h=f<<32
aD=base.I32_wrap_i64(f)
if base.I64_extend32_s(f)<=c{goto w
}
aI=aC+j
*_i32(a,uint32(L))=aI
if(h-760209211392)>>32<=c{goto x
}
*_i32(a,uint32(d))=7
U=base.I32_wrap_i64(c-f)+207
*_i32(a,uint32(i))=U
aK=1
b5=base.I32_rem_s(aI-aK,int32(19))
if aK<<(uint(b5)%32)&337060!=0{goto y
}
if 0<U{goto c
}
aM= -2
z:b7= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aM+b7
aN= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aN+30
if-30<aN{goto c
}
b8= *_i32(a,uint32(d))
*_i32(a,uint32(d))=b8-1
aO= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aO+29
if-29<aO{goto c
}
bu=0
aP=0
ak=n-365
bv=base.I64_div_s(ak+310,int64(6940))
al=base.I64_extend32_s(bv)
bw=al*45971+31524
bx=int64(uint64(bw)>>16)
cx=base.I64_div_u_s(bx^9223372036854775800,int64(2744))
if uint64(al)<=uint64(cx){goto A
}
H=bu
am=bu
B:aQ=base.I32_wrap_i64(bv)
bE=ak-6630
if H<bE{goto C
}
I=H
ao=am
aT=aQ
D:bL=ak-74
if bL<I{aq=I
Y=aP
ar=ao
goto j
}
bM=I
V=aP
bN=ao
W=10393648
E:b9= *_i32(a,uint32(W))
bO=bN+base.I64_extend_i32_s(b9*765433)
bP=25920
bQ=base.I64_div_s(bO,bP)
ap=bO-bQ*bP
X=V+1
J=bM+bQ
if 16<uint32(V){aq=J
Y=X
ar=ap
goto j
}
if J<=bL{bM=J
V=X
bN=ap
W=W+4
goto E
}
aq=J
Y=X
ar=ap
j: *_i32(a,uint32(e+12))=aT
*_i64(a,uint32(e+24))=aq
*_i32(a,uint32(e+8))=Y
*_i64(a,uint32(e+16))=ar
D= *_i32(a,uint32(e)+8)
A= *_i64(a,uint32(e)+24)
as=base.I64_rem_s(A,int64(7))
E=base.I32_wrap_i64(as)
at= *_i64(a,uint32(e)+16)
if at<=19439{goto F
}
bR=A+1
aU=E+1
if aU==7{bS=bR
goto G
}
r=bR
v=aU
f:if 5<uint32(v){au=r
goto k
}
if int32(1)<<(uint(v)%32)&41==0{au=r
goto k
}
bS=r
G:au=bS+1
k:aV=aD
Z=base.I32_wrap_i64(au)
H:K=c-base.I64_extend_i32_s(Z)
bT=K-29
aW=aV-Z
if base.B2i32(aW!=385)&base.B2i32(aW!=355)==0{goto I
}
if K<=58{goto J
}
bU= -58
K: *_i32(a,uint32(d))=3
g=base.I32_wrap_i64(K+bU)
a: *_i32(a,uint32(i))=g
c:m.G0=e+32
ca=int32(*_u8(a,uint32(b)+79))
if ca==0{goto L
}
cg= *_i32(a,uint32(b)+72)
if uint32(cg-10000)<=4294957296{goto M
}
ci= *_i32(a,uint32(b)+64)
cj= *_i32(a,uint32(b)+80)
ck=Fn1102(m,ci,cj,b+60)
a=m.M
cl=m.ExcPending
if cl!=0{goto b
}
cm= *_i32(a,uint32(b)+68)
aX= *_i32(a,uint32(b)+72)
cn= *_i32(a,uint32(b)+80)
co=Fn1102(m,aX,cn,b+56)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
*_i32(a,uint32(b)+8)=co
*_i32(a,uint32(b))=ck
aY=2
cq=base.I32_rem_s(aX-1,int32(19))
cr= *_i32(a,uint32(cq<<(uint(aY)%32))+uint32(_consts[9]))
if cr==13{goto N
}
aZ=10393920
O:cs= *_i32(a,uint32(cm<<(uint(aY)%32)+aZ))
*_i32(a,uint32(b)+4)=cs
ct=Fn13852(m,0,8612455,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ct
a0= *_i32(a,uint32(b)+60)
if a0!=0{goto P
}
l:a1= *_i32(a,uint32(b)+56)
if a1==0{goto d
}
Fn11415(m,a1)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
d:m.G0=b+96
return
b:return
p:N=0
*_i32(a,uint32(L))=N
*_i32(a,uint32(d))=N
g=N
goto a
q:ba=ab
bb=a8
aw=O
Q:bc=bb+179876755
bd=25920
be=base.I64_div_s(bc,bd)
bf=bc-be*bd
ax=aw+1
ac=ba+be
if ac<a9{ba=ac
bb=bf
aw=ax
goto Q
}
o=ac
F=bf
ay=ax
goto r
s:bh=o
P=av
bi=F
Q=10393648
R:b2= *_i32(a,uint32(Q))
bj=bi+base.I64_extend_i32_s(b2*765433)
bk=25920
bl=base.I64_div_s(bj,bk)
x=bj-bl*bk
k=P+1
l=bh+bl
if 16<uint32(P){goto S
}
if l<=bg{bh=l
P=k
bi=x
Q=Q+4
goto R
}
S: *_i32(a,uint32(e)+8)=k
*_i64(a,uint32(e)+16)=x
*_i64(a,uint32(e)+24)=l
G=base.I64_rem_s(l,int64(7))
R=base.I32_wrap_i64(G)
if 18<uint32(k){ad=l
ae=G
S=R
af=x
T=k
goto h
}
az=0
if int32(1)<<(uint(k)%32)&337060==az{ad=l
ae=G
S=R
af=x
T=k
goto h
}
n=l
ag=G
s=R
y=x
j=k
aA=az
goto t
u:if base.B2i32(ag==2)&aA&base.B2i32(9924<=y)!=0{goto T
}
if y<16789{goto U
}
if int32(base.Ui32(int32(149833))>>(uint(j)%32))&base.B2i32(uint32(j)<18)&base.B2i32(ag==1)==0{p=n
t=s
goto e
}
T:p=n+1
t=s+1
goto e
U:p=n
t=s
goto e
w: *_i32(a,uint32(L))=aC+j+1
if c<(h+253403070464)>>32{goto V
}
b4= *_i32(a,uint32(j<<2)+uint32(_consts[9]))
bp=y+base.I64_extend_i32_s(b4*765433)
bq=25920
br=base.I64_div_s(bp,bq)
z=br+n
ah=base.I64_rem_s(z,int64(7))
B=base.I32_wrap_i64(ah)
ai=bp-br*bq
if ai<=19439{goto W
}
bs=z+1
aH=B+1
if aH==7{bt=bs
goto X
}
q=bs
u=aH
g:if 5<uint32(u){aj=q
goto m
}
if int32(1)<<(uint(u)%32)&41==0{aj=q
goto m
}
bt=q
X:aj=bt+1
m:aV=base.I32_wrap_i64(aj)
Z=aD
goto H
V:b3=base.B2i32(c<(h+128849018880)>>32)
if c<(h+128849018880)>>32{goto Y
}
aE=2
Z: *_i32(a,uint32(d))=aE
if c<(h+128849018880)>>32{goto aa
}
aF= -29
ab:g=base.I32_wrap_i64(c-f)+aF
goto a
Y:aE=1
goto Z
aa:aF=1
goto ab
W:if uint32(j)<18{goto ac
}
aG= -18
ad:C=aG+j
if ai<9924{goto n
}
if ah!=2{goto n
}
if(int32(base.Ui32(int32(187227))>>(uint(C)%32))|base.B2i32(18<uint32(C)))&1!=0{goto ae
}
n:if ai<16789{q=z
u=B
goto g
}
if int32(base.Ui32(int32(149833))>>(uint(C)%32))&base.B2i32(uint32(C)<18)&base.B2i32(ah==1)==0{q=z
u=B
goto g
}
ae:q=z+1
u=B+1
goto g
ac:aG=1
goto ad
x:if(h-128849018880)>>32<c{goto af
}
if(h-257698037760)>>32<c{goto ag
}
if(h-382252089344)>>32<c{goto ah
}
if(h-511101108224)>>32<c{goto ai
}
aJ=base.I32_wrap_i64(c-f)
if(h-635655159808)>>32<c{goto aj
}
*_i32(a,uint32(d))=8
g=aJ+178
goto a
af: *_i32(a,uint32(d))=13
g=base.I32_wrap_i64(c-f)+30
goto a
ag: *_i32(a,uint32(d))=12
g=base.I32_wrap_i64(c-f)+60
goto a
ah: *_i32(a,uint32(d))=11
g=base.I32_wrap_i64(c-f)+89
goto a
ai: *_i32(a,uint32(d))=10
g=base.I32_wrap_i64(c-f)+119
goto a
aj: *_i32(a,uint32(d))=9
g=aJ+148
goto a
y:if 0<U{goto c
}
b6= *_i32(a,uint32(d))
*_i32(a,uint32(d))=b6-1
aL= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aL+30
if aL<= -30{aM= -1
goto z
}
goto c
A:by=bx+al*2744
bz=25920
bA=base.I64_div_u_s(by,bz)
bB=16
bC=bw&65535|(bA*281474976684736+by)<<(uint(bB)%64)
bD=base.I64_div_u_s(bC,bz)
H=bD|bA<<(uint(bB)%64)
am=bD*-25920+bC
goto B
C:bF=H
bG=am
aR=aQ
ak:bH=bG+179876755
bI=25920
bJ=base.I64_div_s(bH,bI)
bK=bH-bJ*bI
aS=aR+1
an=bF+bJ
if an<bE{bF=an
bG=bK
aR=aS
goto ak
}
I=an
ao=bK
aT=aS
goto D
F:if at<9924{goto o
}
if as!=2{goto o
}
if(int32(base.Ui32(int32(187227))>>(uint(D)%32))|base.B2i32(18<uint32(D)))&1!=0{goto al
}
o:if at<16789{r=A
v=E
goto f
}
if int32(base.Ui32(int32(149833))>>(uint(D)%32))&base.B2i32(uint32(D)<18)&base.B2i32(as==1)==0{r=A
v=E
goto f
}
al:r=A+1
v=E+1
goto f
J: *_i32(a,uint32(d))=2
g=base.I32_wrap_i64(bT)
goto a
I:if 59<K{bU= -59
goto K
}
*_i32(a,uint32(d))=2
g=base.I32_wrap_i64(bT)
goto a
L:cb= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+16)=cb
cc= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+20)=cc
cd= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+24)=cd
ce=Fn13852(m,0,8821570,b+16)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ce
goto d
M:Fn13880(m,9543908,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
goto d
N:aZ=10393856
goto O
P:Fn11415(m,a0)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
goto l
goto l
}
func Fn1115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,h,l,n,E,o,p,q,r,s,t,u,v,w,F,x int64
var G,H,f,c,i,y,b,z,j int64
var A,B,C,g,I,e,D,d int32
k=0
A=l0-1
B=19
C=base.I32_div_u_s(A,B)
*_i32(a,uint32(l1))=C
g=A-C*B
*_i32(a,uint32(l2))=g
h=int64(*_i32(a,uint32(l1)))
l=h*45971+31524
n=int64(uint64(l)>>16)
E=base.I64_div_u_s(n^9223372036854775800,int64(2744))
if uint64(h)<=uint64(E){goto d
}
u=k
v=k
e: *_i64(a,uint32(l3))=v
I= *_i32(a,uint32(g<<2)+uint32(_consts[10]))
w=u+base.I64_extend_i32_s(I*765433)
*_i64(a,uint32(l4))=w
F= *_i64(a,uint32(l3))
x=25920
G=base.I64_div_s(w,x)
*_i64(a,uint32(l3))=F+G
H= *_i64(a,uint32(l4))
f=base.I64_rem_s(H,x)
*_i64(a,uint32(l4))=f
c= *_i64(a,uint32(l3))
i=base.I64_rem_s(c,int64(7))
e=base.I32_wrap_i64(i)
if f<=19439{goto f
}
y=c+1
D=e+1
if D==7{z=y
goto g
}
d=D
b=y
a:if 5<uint32(d){j=b
goto b
}
if int32(1)<<(uint(d)%32)&41==0{j=b
goto b
}
z=b
g:j=z+1
b: *_u32(a,uint32(l5))=uint32(j)
return
d:o=n+h*2744
p=25920
q=base.I64_div_u_s(o,p)
r=16
s=l&65535|(q*281474976684736+o)<<(uint(r)%64)
t=base.I64_div_u_s(s,p)
u=t*-25920+s
v=t|q<<(uint(r)%64)
goto e
f:if f<9924{goto c
}
if i!=2{goto c
}
if int32(base.Ui32(int32(187227))>>(uint(g)%32))&1!=0{goto h
}
c:if f<16789{d=e
b=c
goto a
}
if i!=1{d=e
b=c
goto a
}
if int32(base.Ui32(int32(149833))>>(uint(g)%32))&1==0{d=e
b=c
goto a
}
h:d=e+1
b=c+1
goto a
}
func Fn1480(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,e,b,K,l,L,s,c,N,O,P,Q,f,t,R,S int32
var u,T,v,U,V,n,w,W,g,h,d,x,y,i,j,z int32
var A,X,Y,B,o,C,Z,p,D,E,q,r,F,G,k,aa int32
var H,ab,ac,ad,I,ae,af,ag int32
_=af
J=m.G0
e=J-16
m.G0=e
b= *_i32(a,uint32(l0)+28)
K=int32(*_u8(a,uint32(l0)+27))
if K&8!=0{goto g
}
s= *_i32(a,uint32(l0)+16)
c=s-16
N= *_i32(a,uint32(c))
if N==0{goto h
}
if b!=0{goto i
}
f=0
j:t= *_i32(a,uint32(c)+4)
if t==0{goto k
}
S=int32(*_u8(a,uint32(t)+24))
if S&65535==2{goto l
}
u=27972584
m:T= *_i32(a,uint32(u))
v=T
n:U=Fn1721(m,f,b,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto b
}
n=0
if c==n{g=n
goto c
}
w= *_i32(a,uint32(c))
if w==0{g=n
goto c
}
W= *_i32(a,uint32(w))
g=W
c:h= *_i32(a,uint32(g)+20)
if h==0{goto b
}
d= *_i32(a,uint32(g)+28)
x=0
y=base.B2i32(d==x)
if b==x{q=d
r=y
goto d
}
if d==0{q=d
r=y
goto d
}
i=d
o:j=f
z=b
p:A=8
X=int32(*_u8(a,uint32(j+A)))
if X==A{goto q
}
r:D=z-1
if D!=0{j=j+16
z=D
goto p
}
q=i
r=0
d:F=r
G=q
s:k= *_i32(a,uint32(c)+4)
if k==0{goto e
}
aa= *_i32(a,uint32(k)+8)
H=aa+1
if H==0{goto e
}
*_i32(a,uint32(k)+8)=H
e:ab=Fn1715(m,k,h,f,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+4)
if F!=0{goto t
}
I=G+24
u:ae= *_i32(a,uint32(I))
af=Fn1717(m,ad,ab,h,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=e+16
return
g:l=0
Fn11503(m,10,b,l,l,l)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
h:O= *_i32(a,uint32(s)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(e))=P
Fn13876(m,0,9202913,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:f=l0+48
goto j
k:R= *(*int32)(unsafe.Add(a,_consts[11]))
v=R
goto n
l:u=27972648
goto m
v:F=1
G=0
goto s
w:E= *_i32(a,uint32(i)+28)
if E!=0{i=E
goto o
}
goto v
q:Y= *_i32(a,uint32(j))
B=Y-16
o=0
if B==o{p=o
goto f
}
C= *_i32(a,uint32(B))
if C==0{p=o
goto f
}
Z= *_i32(a,uint32(C))
p=Z
f:if p==i{goto w
}
goto r
t:I=h+12
goto u
}
func Fn1630(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,b,s,t,u,f,g,l,v,w,x,e,h,i,j int32
var y,z,A,B,c,n,C,D,d,E,F,G,o,H,I,J int32
var K,L,k,N,O,P,p,Q,R int32
q=0
r=m.G0
b=r-32
m.G0=b
*_u8(a,uint32(b)+31)=uint8(q)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+31
t=Fn11538(m,s,9136266,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
f= *_i32(a,uint32(l0)+16)
g=f-16
l= *_i32(a,uint32(g))
if l==0{goto f
}
e= *_i32(a,uint32(l))
h= *_i32(a,uint32(e)+4)
i=0
j= *_i32(a,uint32(f-12))
if j==i{c=i
goto c
}
y=int32(*_u8(a,uint32(j)+24))
if y!=2{c=i
goto c
}
switch h-9{case 0,4:goto g
default:}
B= *_i32(a,uint32(j)+12)
c=B
c:if c!=0{goto h
}
n=0
i:C= *_i32(a,uint32(e)+32)
D=int32(*_u8(a,uint32(b)+31))
d=Fn1765(m,n,e,C,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d==0{goto j
}
switch h-9{case 0,4:goto k
default:}
P= *_i32(a,uint32(d)+4)
if P!=2{goto d
}
p= *_i32(a,uint32(e)+36)
if p==0{goto d
}
Q= *_i32(a,uint32(d)+36)
if Q!=0{goto d
}
*_i32(a,uint32(d)+36)=p
d:Fn1735(m,d,l1,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+32
return
a:return
f:v= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9202913,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z=Fn1795(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
goto c
h:n=c+8
goto i
j:if h&-5!=9{goto e
}
if c==0{goto e
}
Fn1798(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
k:if c!=0{goto l
}
Fn1735(m,d,l1,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1))
k=L-16
m:Fn1737(m,g,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(k)+4)
*_i32(a,uint32(O)+12)=c
goto b
l:G= *_i32(a,uint32(e)+4)
if G==9{goto n
}
o=27973032
o:H= *_i32(a,uint32(o))
I=Fn1769(m,l1,H,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=I
goto m
n:o=27973036
goto o
}
func Fn2342(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var h,r,i,b,s,j,c,d,t,k,u,v,l,w,x,y int32
var n,e,o,z,p,A,B,C,D,q,g int32
var f int64
h=0
r=m.G0
i=256
b=r-i
m.G0=b
base.MemoryFill(m,b,h,i)
s=int32(*_u8(a,uint32(l0)+9))
if s==h{goto c
}
d:Fn2343(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l1&128==0{goto e
}
f:if l1&64!=0{goto g
}
h:if l1&16!=0{goto i
}
j:if l1&32!=0{goto k
}
l:x=Fn2344(m,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{g= -1
goto b
}
n=1
e=0
o= *_i32(a,uint32(l0))
z= *_i32(a,uint32(o)+16)
p=Fn9337(m,o+20,z,e,e,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+16)=p
if p!=0{g=e
goto b
}
Fn13803(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l1&256==0{goto m
}
q=n
n: *_i32(a,uint32(l0)+8)=q
g=e
b:m.G0=b+256
return g
c:j= *_i32(a,uint32(l0))
c= *_i32(a,uint32(j)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto o
}
p: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=d
u=0
*_u8(a,uint32(c+k))=uint8(u)
goto d
a:return 0
o:base.MemoryCopy(m,k,j+20,c)
goto p
e:l=1
*_u8(a,uint32(b)+39)=uint8(l)
*_u8(a,uint32(b)+34)=uint8(l)
goto f
g:w=1
*_u8(a,uint32(b)+38)=uint8(w)
goto h
i:f=72340172838076673
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
goto j
k:base.MemoryFill(m,b+127,int32(1),int32(129))
goto l
m:D= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l0))=D
q=6
goto n
}
func Fn2345(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var t,b,u,c,v,f,w,x,y,z,k,A,B,e,C,D int32
var E,h,l,n,o,d,g,p,F,G,H,I,J,K,i,q int32
var j,L,N,r,s int32
t=m.G0
b=t-256
m.G0=b
Fn2343(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.MemoryFill(m,b,int32(1),int32(256))
c= -65
b:v=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
f=0
*_u8(a,uint32(b+v))=uint8(f)
w=int32(*_u8(a,uint32(c)+uint32(_consts[14])))
*_u8(a,uint32(b+w))=uint8(f)
x=int32(*_u8(a,uint32(c)+uint32(_consts[15])))
*_u8(a,uint32(b+x))=uint8(f)
y=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
*_u8(a,uint32(b+y))=uint8(f)
z=int32(*_u8(a,uint32(c)+uint32(_consts[17])))
*_u8(a,uint32(b+z))=uint8(f)
k=c+5
if k!=0{c=k
goto b
}
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+16)
e=Fn11476(m,B,3,24)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto c
}
*_i64(a,uint32(e))=94489280513
*_i64(a,uint32(e)+8)=0
h=e+20
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+16)
if n!=0{goto d
}
j=h
e:L=0
*_u8(a,uint32(j))=uint8(L)
*_i32(a,uint32(e)+16)=j-h
Fn13803(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r=e
s=262
f: *_i32(a,uint32(l0)+8)=s
*_i32(a,uint32(l0))=r
m.G0=b+256
return 0
a:return 0
c:Fn13803(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[12]))
r=E
s=6
goto f
d:o=l+20
d=h
g=o
g:p=int32(*_u8(a,uint32(g)))
F=int32(*_u8(a,uint32(b+p)))
if F!=0{goto h
}
*_u8(a,uint32(d))=uint8(p)
i=d+1
i:q=g+1
if uint32(q)<uint32(o+n){d=i
g=q
goto g
}
j=i
goto e
h:G=37
*_u8(a,uint32(d))=uint8(G)
H=int32(*_u8(a,uint32(g)))
I=int32(*_u8(a,uint32(int32(uint32(H)>>4))+uint32(_consts[18])))
*_u8(a,uint32(d)+1)=uint8(I)
J=int32(*_u8(a,uint32(g)))
K=int32(*_u8(a,uint32(J&15)+uint32(_consts[18])))
*_u8(a,uint32(d)+2)=uint8(K)
i=d+3
goto i
}
func Fn2351(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var l,y,r,b,s,n,z,c,A,f,B,g,o,h,p,t int32
var u,C,i,v,D,j,q,k,w,x,E,d,F,G int32
var e int64
l=0
y=m.G0
r=1024
b=y-r
m.G0=b
base.MemoryFill(m,b,l,r)
e=4294967297
*_i64(a,uint32(b)+224)=e
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=e
*_i64(a,uint32(b)+200)=e
*_i64(a,uint32(b)+192)=e
s=1
*_i32(a,uint32(b)+180)=s
*_i32(a,uint32(b)+172)=s
n= *_i32(a,uint32(l0))
z= *_i32(a,uint32(n)+16)
c=Fn11462(m,(z+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
f=0
B= *_i32(a,uint32(l0))
g= *_i32(a,uint32(B)+16)
if g==f{d=f
goto a
}
o=c+20
if g!=1{goto c
}
k=f
w=l
d:x=int32(*_u8(a,uint32(n+20+w)))
E= *_i32(a,uint32(b+x<<2))
if E==0{d=k
goto a
}
*_u8(a,uint32(k+o))=uint8(x)
d=k+1
a: *_i32(a,uint32(c)+16)=d
F=0
*_u8(a,uint32(d+c)+20)=uint8(F)
Fn13803(m,l0)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=c
m.G0=b+1024
return 0
}
b:return 0
c:h=f
p=l
e:t=p+n
u=int32(*_u8(a,uint32(t+20)))
C= *_i32(a,uint32(b+u<<2))
if C!=0{goto f
}
i=h
g:v=int32(*_u8(a,uint32(t+21)))
D= *_i32(a,uint32(b+v<<2))
if D!=0{goto h
}
j=i
i:q=p+2
if g&-2!=q{h=j
p=q
goto e
}
if g&1==0{d=j
goto a
}
k=j
w=q
goto d
f: *_u8(a,uint32(h+o))=uint8(u)
i=h+1
goto g
h: *_u8(a,uint32(i+o))=uint8(v)
j=i+1
goto i
}
func Fn2789(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{c:=m.M
var l,n,q,d,f,g,o,r,s,e,h,i,t,j,u,k int32
var a,v,w,x,y,p int32
var b int64
l= *(*int32)(unsafe.Add(c,uint32(l1)+16))
n=l1+20
q=Fn37997(m,n)
c=m.M
if l==q{goto e
}
if l3==0{goto f
}
Fn11511(m,l3,8848294,0)
c=m.M
s=m.ExcPending
if s!=0{goto b
}
c:p= -1
g:return p
h:if uint32(f)<2{goto i
}
if g!=48{goto j
}
if 16<uint64(l2){goto k
}
e=0
h=base.I32_wrap_i64(l2)
switch h-1{case 0,2,3,4,5,6,8,9,10,11,12,13,14:b=l2
a=e
goto a
case 1:goto l
case 7:goto m
default:}
i=int32(*(*uint8)(unsafe.Add(c,uint32(d+1))))
if i|32==120{goto n
}
if 8<uint64(l2){goto o
}
switch h-1{case 0,2,3,4,5,6:b=l2
a=e
goto a
case 1:k=i
goto d
default:j=i
}
p:if j|32==111{goto q
}
if 2<uint64(l2){goto r
}
if h-1!=0{k=j
goto d
}
b=l2
a=e
a:v=Fn14173(m,l0,d+a,base.I32_wrap_i64(b))
c=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!= -1{p=0
goto g
}
if l3==0{goto s
}
Fn11511(m,l3,8848294,0)
c=m.M
y=m.ExcPending
if y!=0{goto b
}
goto c
e:d=n
f=l
t:g=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
if base.B2i32(5<=uint32(g-9))&base.B2i32(g!=32)!=0{goto h
}
o=1
d=d+o
f=f-o
goto t
f:Fn13880(m,8848287,0)
c=m.M
r=m.ExcPending
if r==0{goto c
}
b:return 0
i:b=l2
a=0
goto a
j:b=l2
a=0
goto a
k:b=l2
a=0
goto a
d:if k|32!=98{b=l2
a=e
goto a
}
b=2
a=2
goto a
l:u=int32(*(*uint8)(unsafe.Add(c,uint32(d+1))))
k=u
goto d
m:t=int32(*(*uint8)(unsafe.Add(c,uint32(d+1))))
j=t
goto p
n:b=16
a=2
goto a
o:b=l2
a=e
goto a
q:b=8
a=2
goto a
r:b=l2
a=e
goto a
s:Fn13880(m,8848287,0)
c=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn3164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,t,b,u,v,i,w,x,y,z,A,d,j,B,k,l int32
var n,C,D,E,F,o,G,f,H,e,g,p,I,c,J,K int32
var L,N,O,P,Q,q,R,S,T,U,V,W,X,Y,Z,r int32
var aa,ab,s int32
var ac int64
_,_=R,aa
h=0
t=m.G0
b=t-112
m.G0=b
u=int32(*(*uint16)(unsafe.Add(a,_consts[19])))
*_u16(a,uint32(b)+104)=uint16(u)
ac= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+96)=ac
switch l0-1{case 0:goto d
case 1:goto e
case 2:goto f
default:e=h
g=h
}
b:p=Fn35512(m,b+28,e,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=Fn33567(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn33561(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
O= *_i32(a,uint32(N)+12)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,c,K)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto g
}
*_i32(a,uint32(b))=e
q=0
R=Fn13850(m,b+92,q,9021984,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+92)
Fn3102(m,l3,1,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+92)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(c))
Y= *_i32(a,uint32(X)+4)
m.T0[Y].(func(*base.Module,int32))(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r=q
h:aa=Fn35521(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
s=r
i:m.G0=b+112
return s
c:H=Fn37997(m,f)
a=m.M
e=f
g=H
goto b
e:if l2!=0{goto j
}
o=l1+16
k:G= *_i32(a,uint32(o))
f=G
goto c
d:if l2!=0{goto l
}
A= *_i32(a,uint32(l1)+8)
d=A
m:if uint32(d+86399)<=172798{goto n
}
Fn3102(m,l3,1,8959581)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
s=0
goto i
f:if l2!=0{goto o
}
i=l1+8
p:w= *_i32(a,uint32(i))
x= *_i32(a,uint32(w))
f=x
goto c
o:v= *_i32(a,uint32(l1))
i=v- -64
goto p
l:y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(y)+56)
d=z
goto m
n:j=base.I32_div_s(d,int32(3600))
*_i32(a,uint32(b)+16)=j
B=base.I32_div_s(d,int32(60))
k=j*-60+B
l=k>>31
*_i32(a,uint32(b)+20)=k^l-l
n=b+96
C=Fn11086(m,n,10,9091403,b+16)
a=m.M
D=m.ExcPending
if D==0{e=n
g=C
goto b
}
a:return 0
j:F= *_i32(a,uint32(l1))
o=F+60
goto k
g:r=c
goto h
}
func Fn3189(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,K,d,q,L,r,N,l,n,O,P,s,t,Q,u,v int32
var w,x,R,o,y,S,z,g,h,A,i,B,T,U,C,V int32
var W,X,Y,b,Z,aa,ab,ac,ad,ae,af,ag,D,e,ah,ai int32
var E,j,F,k,G,aj,ak,H,al,am,an,ao,c,ap,aq,ar int32
var as,at,au,av,aw,I,f,ax,ay,J int32
p=0
K=m.G0
d=K-48
m.G0=d
q=1
L= *_i32(a,uint32(l0)+28)
if L!=q{goto h
}
l= *_i32(a,uint32(l0)+16)
n=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto i
}
s=1
t=Fn11520(m,n,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if t!=0{o=t
goto d
}
u=n
v=9
w=s
x=4
j:Fn11503(m,v,w,0,x,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
k:m.G0=d+48
return
d:y= *_i32(a,uint32(o)+16)
Fn3105(m,l-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
z=o+20
g=l-56
h= *_i32(a,uint32(g))
if h!=0{goto l
}
Fn3176(m,g,27,8505469,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
E=1
m:j= *_i32(a,uint32(l-52))
if j!=0{goto n
}
Fn3176(m,g,27,8505418,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:J=2
o: *_i32(a,uint32(l1)+8)=J
goto k
h:r=1
Fn11502(m,r,r)
a=m.M
N=m.ExcPending
if N==0{u=p
v=q
w=p
x=0
goto j
}
a:return
i:P= *_i32(a,uint32(n))
o=P
goto d
l:A=0
*_i32(a,uint32(d)+44)=A
i=base.I32_extend8_s(y)
B=d+44
T= *_i32(a,uint32(B))
if T<=A{goto p
}
f:b= *_i32(a,uint32(d)+44)
if 0<b{goto q
}
r:E=base.B2i32(0<b)
goto m
p:U= *_i32(a,uint32(h)+24)
C= *_i32(a,uint32(U)+12)
V=int32(*_i8(a,uint32(C)+71))
if i<=V{goto s
}
t: *_i32(a,uint32(B))=1
goto f
u:if i!=0{goto v
}
w:Y=0
*_u8(a,uint32(h)+66)=uint8(Y)
*_u8(a,uint32(h)+61)=uint8(i)
goto f
s:W=int32(*_i8(a,uint32(C)+70))
if W<=i{goto u
}
goto t
v:X= *_i32(a,uint32(h)+20)
base.MemoryCopy(m,X,z,i)
goto w
q:if uint32(b)<=31{goto x
}
if uint32(b+128)<=8{goto y
}
if uint32(b-65536)<=34{goto z
}
if uint32(b-65792)<=32{goto A
}
if uint32(b-66048)<=13{goto B
}
if uint32(b-66304)<=21{goto C
}
if uint32(b-66560)<=8{goto D
}
if b&-2==66816{goto E
}
D=9160398
F:e=D
b: *_i32(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=base.I64_extend_i32_u(b)
Fn3176(m,g,b,8628445,d+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto r
x:Z= *_i32(a,uint32(b<<2)+uint32(_consts[21]))
e=Z
goto b
y:aa= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
e=aa
goto b
z:ab= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
e=ab
goto b
A:ac= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
e=ac
goto b
B:ad= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
e=ad
goto b
C:ae= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
e=ae
goto b
D:af= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
e=af
goto b
E:ag= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
D=ag
goto F
n:F=0
*_i32(a,uint32(d)+44)=F
k=base.I32_extend8_s(y)
G=d+44
aj= *_i32(a,uint32(G))
if aj<=F{goto G
}
g:c= *_i32(a,uint32(d)+44)
if 0<c{goto H
}
if E!=0{goto e
}
J=3
goto o
G:ak= *_i32(a,uint32(j)+24)
H= *_i32(a,uint32(ak)+12)
al=int32(*_i8(a,uint32(H)+71))
if k<=al{goto I
}
J: *_i32(a,uint32(G))=1
goto g
K:if k!=0{goto L
}
M:ao=0
*_u8(a,uint32(j)+66)=uint8(ao)
*_u8(a,uint32(j)+61)=uint8(k)
goto g
I:am=int32(*_i8(a,uint32(H)+70))
if am<=k{goto K
}
goto J
L:an= *_i32(a,uint32(j)+20)
base.MemoryCopy(m,an,z,k)
goto M
H:if uint32(c)<=31{goto N
}
if uint32(c+128)<=8{goto O
}
if uint32(c-65536)<=34{goto P
}
if uint32(c-65792)<=32{goto Q
}
if uint32(c-66048)<=13{goto R
}
if uint32(c-66304)<=21{goto S
}
if uint32(c-66560)<=8{goto T
}
if c&-2==66816{goto U
}
I=9160398
V:f=I
c: *_i32(a,uint32(d)+8)=f
*_i64(a,uint32(d))=base.I64_extend_i32_u(c)
Fn3176(m,g,c,8628445,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto e
N:ap= *_i32(a,uint32(c<<2)+uint32(_consts[21]))
f=ap
goto c
O:aq= *_i32(a,uint32(c<<2)+uint32(_consts[22]))
f=aq
goto c
P:ar= *_i32(a,uint32(c<<2)+uint32(_consts[23]))
f=ar
goto c
Q:as= *_i32(a,uint32(c<<2)+uint32(_consts[24]))
f=as
goto c
R:at= *_i32(a,uint32(c<<2)+uint32(_consts[25]))
f=at
goto c
S:au= *_i32(a,uint32(c<<2)+uint32(_consts[26]))
f=au
goto c
T:av= *_i32(a,uint32(c<<2)+uint32(_consts[27]))
f=av
goto c
U:aw= *_i32(a,uint32(c<<2)+uint32(_consts[28]))
I=aw
goto V
}
func Fn3289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,o,b,p,c,q,e,r,s,t,u,v,w,i,f,x int32
var g,y,j,k,z,A,B,C,l,d,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q int32
var R,S,n,T,U int64
_,_,_,_,_,_,_,_=r,t,v,A,D,I,N,P
h=0
o=m.G0
b=o-96
m.G0=b
p=2
*_u16(a,uint32(b)+20)=uint16(p)
*_i32(a,uint32(b)+16)=26254004
*_i32(a,uint32(l1))=1
*_i32(a,uint32(b)+12)=h
c=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e= *_i32(a,uint32(l0-8))
if e==0{goto d
}
*_i32(a,uint32(b)+88)=3
t=Fn13293(m,c,9019611,5,b+80)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35527(m,b+16,e+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=int32(*_u16(a,uint32(b)+20))
f=base.I32_extend16_s(i)
if i&17!=0{g=h
goto c
}
if f&2!=0{goto e
}
x= *_i32(a,uint32(b)+32)
g=x
c:y= *_i32(a,uint32(b)+24)
if f<0{goto f
}
j=f>>5
g:k=Fn3090(m,g,j,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k==0{goto b
}
*_i32(a,uint32(b)+88)=262
*_i32(a,uint32(b)+80)=k
A=Fn13293(m,c,9021539,2,b+80)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=m.G0
l=16
d=C-l
m.G0=d
D=Fn37732(m,d)
a=m.M
R= *_i64(a,uint32(d))
S= *_i64(a,uint32(d)+8)
m.G0=d+l
n=1000
T=base.I64_div_s(S,n)
E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+24)
m.T0[F].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,e,base.F64_convert_i64_s(R*n+T),0,b+8,b+4,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+12)
if 0<H{goto b
}
*_i32(a,uint32(b)+88)=4
U=int64(*_i32(a,uint32(b)+8))
*_i64(a,uint32(b)+80)=U
I=Fn13293(m,c,8507286,9,b+80)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+88)=4
K= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(b)+8)
*_i64(a,uint32(b)+80)=base.I64_extend_i32_s(K+L)
N=Fn13293(m,c,8507350,13,b+80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:P=Fn35521(m,b+16)
a=m.M
Q=m.ExcPending
if Q==0{m.G0=b+96
return c
}
a:return 0
d: *_i32(a,uint32(b)+88)=2
r=Fn13293(m,c,9019611,5,b+80)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
e:g=b+22
goto c
f:j=y
goto g
}
func Fn3307(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,b,n,o,p,q,j,r,s,t,f,k,u,g,l int32
var v,w,h,x,y,z,A,B,C,D,d,E,F,G,H,e int32
var I,J,K int32
var L float64
var N,O,P,Q int64
i=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+32)=i
Fn3096(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(c+-48))=c+ -16
*_i32(a,uint32(c+-44))=c+ -20
*_i32(a,uint32(b))=c+ -32
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -9
if p==8{goto d
}
j=0
e:r=Fn11539(m,o,j,8391178,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(t))
k=f-16
Fn3096(m,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
L= *_f64(a,uint32(b)+56)
w=int32(*_i8(a,uint32(b)+55))
h=f-12
x= *_i32(a,uint32(g))
y= *_i32(a,uint32(x)+24)
m.T0[y].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,g,L,w,c+-24,c+-28,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[30]))=A
B= *_i32(a,uint32(h))
if 0<B{goto g
}
D= *_i32(a,uint32(b)+48)
d= *_i32(a,uint32(D))
E= *_i32(a,uint32(d)+24)
if E!=0{goto h
}
Fn13804(m,d+8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d)+16)=4
O=int64(*_i32(a,uint32(b)+40))
*_i64(a,uint32(d)+8)=O
i:H= *_i32(a,uint32(b)+44)
e= *_i32(a,uint32(H))
I= *_i32(a,uint32(e)+24)
if I!=0{goto j
}
Fn13804(m,e+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=4
Q=int64(*_i32(a,uint32(b)+36))
*_i64(a,uint32(e)+8)=Q
c: *_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
a:return
d:j=l0+16
goto e
f:l=0
Fn13876(m,l,8927173,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:Fn3104(m,k,8507095)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:N=int64(*_i32(a,uint32(b)+40))
Fn11616(m,d,N)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto i
j:P=int64(*_i32(a,uint32(b)+36))
Fn11616(m,e,P)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
goto c
}
func Fn3496(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,e,f,s,c,t,u,v,w,g,d,x int32
var y,z,A,B,C,h,i,D,E,j,F,k,G,l,H,I int32
var n,J,K,L,N,O,P,Q int32
var R,S,T int64
o=m.G0
b=o-16
m.G0=b
Fn3096(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=0
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
e=0
f=b+8
if f==e{d=e
goto c
}
s= *_i32(a,uint32(f))
if s<=0{goto f
}
g=e
g:d=g
c:x= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[30]))=x
y= *_i32(a,uint32(b)+8)
if 0<y{goto h
}
A=Fn35234(m,d,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+8)
if 0<C{goto i
}
i=A
j:D=Fn13257(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=D
j=Fn35237(m,d,b+12,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j==0{goto d
}
k=j
k:G= *_i32(a,uint32(b)+12)
l=Fn3090(m,k,G,b+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l==0{goto d
}
Fn11570(m,l1,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=Fn35237(m,d,b+12,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n!=0{k=n
goto k
}
d:Fn35233(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[30]))=L
N= *_i32(a,uint32(b)+8)
if N<=0{goto b
}
O= *_i32(a,uint32(l1))
Fn13315(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
Fn3097(m,0,8550230)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+16
return
a:return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:c=Fn34278(m,36)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto l
}
*_i32(a,uint32(c)+28)=0
u= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(c)+24)=u
R= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(c)+16)=R
S= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(c)+8)=S
T= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(c))=T
v=Fn34189(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+32)=v
g=c
goto g
l: *_i32(a,uint32(f))=7
d=0
goto c
h:Fn3097(m,0,8550186)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:h=0
*_i32(a,uint32(b)+8)=h
i=h
goto j
}
func Fn3525(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,H,c,I,r,J,s,K,j,L,t,u,N,O,k,l int32
var v,P,w,x,y,z,A,B,Q,R,S,T,U,V,W,X int32
var Y,b,Z,aa,f,n,o,C,p,d,e,q,ab,ac,D,E int32
var F,g,h,ad,ae,af,G,ag,ah,ai,aj,ak,al int32
_=R
i=0
H=m.G0
c=H-16
m.G0=c
Fn3096(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=1
J= *_i32(a,uint32(l0)+28)
if J!=r{goto f
}
j=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L!=6{goto g
}
O= *_i32(a,uint32(j))
k=O
h:l= *_i32(a,uint32(k)+16)
v=k+20
P=Fn37997(m,v)
a=m.M
if l==P{goto i
}
w=1
x=9
j:y=x
z=j
A=w
B=16
k:Fn11503(m,y,A,0,B,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=c+16
return
a:return
i:if 157<=uint32(l){goto l
}
if l==0{goto m
}
b=v
n:Z=Fn13254(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Z
f=0
n=8767749
o:o=0
C=int32(*_u8(a,uint32(b)))
if C==o{g=n
h=o
goto c
}
p=b+1
d=n
e=C
p:q=int32(*_u8(a,uint32(d)))
if q==0{goto q
}
if e==q{goto e
}
ab=Fn37838(m,e)
a=m.M
ac=Fn37838(m,q)
a=m.M
if ab==ac{goto e
}
g=d
h=e
c:ad=Fn37838(m,h)
a=m.M
ae=int32(*_u8(a,uint32(g)))
af=Fn37838(m,ae)
a=m.M
if ad-af!=0{goto r
}
if f&131072!=0{goto d
}
Fn11555(m,l1,9052750,13,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
f:s=1
Fn11502(m,s,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
y=r
z=i
A=i
B=0
goto k
g:t=1
u=Fn11520(m,j,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if u!=0{k=u
goto h
}
w=t
x=9
goto j
l: *_i32(a,uint32(c))=156
R=Fn13850(m,c+12,0,8553833,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(c)+12)
Fn3101(m,1,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(c)+12)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
m:X=Fn3107(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=X
goto n
d:Fn3526(m,b,l1,8963489)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn3526(m,b,l1,8475327)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn3526(m,b,l1,8745670)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn3526(m,b,l1,8495110)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn3526(m,b,l1,8891405)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
s:g=E
h=o
goto c
q:g=d
h=e
goto c
e:D=1
E=d+D
F=int32(*_u8(a,uint32(p)))
if F!=0{p=p+D
d=E
e=F
goto p
}
goto s
r:G= *_i32(a,uint32(f)+uint32(_consts[35]))
if G!=0{f=f+4
n=G
goto o
}
goto d
goto d
}
func Fn4093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,i,e,n,f,g,h,j,o,k,p,q,r,s,w,t int32
var u,c,d,v,b int32
if uint32(l3)<=128{goto e
}
if uint32(l3-65377)<=62{goto f
}
l=1
if l3==165{goto g
}
if l3==8722{goto h
}
if l3==8254{goto i
}
i=255
if 65510<uint32(l3){b=i
goto a
}
if uint32(l3)<=13261{goto j
}
if uint32(l3)<19968{b=i
goto a
}
if 40865<=uint32(l3){e=l3
goto d
}
f=l3
g=27765488
h= -39936
c:j=int32(*_u16(a,uint32(h+(g+f<<1))))
if 8835<uint32(j){goto k
}
o=2
k= *_i32(a,uint32(l1))
if uint32(l2)<uint32(k+o){goto l
}
*_i32(a,uint32(l1))=k+1
p=j&65535
if uint32(p)<5828{goto m
}
q=193
n:r=188
s=base.I32_div_u_s(p,r)
w=q+s
*_u8(a,uint32(k))=uint8(w)
t=j-s*r
if uint32(t&65535)<63{goto o
}
u=65
p:c=o
d=u+t
b:v= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=v+1
*_u8(a,uint32(v))=uint8(d)
b=c
a:return base.I32_extend8_s(b)
e:c=1
d=l3
goto b
f:c=1
d=l3- -64
goto b
g:c=l
d=92
goto b
d:n=255
if uint32(e)<63785{b=n
goto a
}
if e==65510{b=n
goto a
}
f=e
g=27807296
h= -127570
goto c
h:e=65293
goto d
i:c=l
d=126
goto b
j:if uint32(l3-167)<939{goto q
}
if uint32(l3)<=8207{b=i
goto a
}
f=l3
g=27755376
h= -16416
goto c
q:f=l3
g=27753488
h= -334
goto c
k:return-1
l:return-2
m:q=129
goto n
o:u=64
goto p
}
func Fn4241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,k,d,z,e,f,g,A,l,B,n,h,C,b,i int32
var o,j,p,q,D,r,s,E,c,F,t,u,G,H,I,v int32
var w,J,K int32
var L,N int64
x=int32(*_u8(a,uint32(l0)+128))
if x==0{goto e
}
f:d=int32(*_u8(a,uint32(l1)))
switch d-91{case 0:goto g
case 1,2,3,4,5,6,7,8:goto a
case 9:goto c
default:}
if d==68{goto c
}
if d!=45{goto a
}
if l2-l1<=1{goto h
}
z=int32(*_u8(a,uint32(l1)+1))
if z!=45{goto a
}
*_i32(a,uint32(l0))=3171
return l1+2
e:y= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=y
k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(k))=l1
L= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(k)+8)=L
goto f
a:I=int32(*_u8(a,uint32(l0)+128))
if I==1{goto i
}
j:J= *_i32(a,uint32(l0)+44)
Fn3912(m,J,l1,18)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
*_i32(a,uint32(l0))=3153
return l1
g:if l2-l1<=6{goto k
}
C=Fn37983(m,9165885,l1,7)
a=m.M
if base.B2i32(C==0)==0{goto a
}
b=0
i= *_i32(a,uint32(l0)+48)
if i==b{c=b
goto b
}
o= *_i32(a,uint32(i)+16)
j= *_i32(a,uint32(o)+8)
p= *_i32(a,uint32(i)+8)
if j==1{goto l
}
q=0
m:if q==0{goto n
}
s=p
o:E= *_i32(a,uint32(s)+12)
c=E
b:if c&-3!=0{goto p
}
G= *_i32(a,uint32(l0)+44)
Fn3912(m,G,l1,4)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
*_i32(a,uint32(l0))=3153
return l1
c:if l2-l1<=6{goto q
}
e=8914997
f=l1
g=6
r:A=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(A)+uint32(_consts[36])))
B=int32(*_u8(a,uint32(f)))
n=int32(*_u8(a,uint32(B)+uint32(_consts[36])))
if l!=n{goto s
}
h=1
if g!=0{e=e+h
f=f+h
g=g-h
goto r
}
s:if base.B2i32(l==n)==0{goto a
}
*_i32(a,uint32(l0))=3173
return l1+7
h: *_i32(a,uint32(l0))=3170
return l1+1
q: *_i32(a,uint32(l0))=3172
*_i32(a,uint32(l0)+52)=8914997
return l1
k: *_i32(a,uint32(l0))=3174
*_i32(a,uint32(l0)+52)=9165885
return l1
l:q=p
goto m
n:if j==0{c=b
goto b
}
D= *_i32(a,uint32(o))
r= *_i32(a,uint32(D+j<<2-4))
if r==0{c=b
goto b
}
s=r
goto o
p:F= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=F
t= *_i32(a,uint32(l0)+32)
u=l1+7
*_i32(a,uint32(t))=u
N= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(t)+8)=N
*_i32(a,uint32(l0))=3175
return u
d:return 0
i:v= *_i32(a,uint32(l0)+32)
w= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(v)+4)=w
*_i32(a,uint32(v))=w
goto j
}
func Fn4554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,h,t,u,i,v,o,e,j,f,p,I,w,x,J,K int32
var y,z,A,B,C,b,k,g,D,c,d,l,q,E,F,G int32
var H,r,n int32
s=base.B2i32(l3!=0)
h= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l1))
u=h+t
i=u-1
if t<2{goto d
}
if l3==0{goto e
}
v=l2+l3<<2
o=l2
e=h
f:j=e+1
f=int32(*_i8(a,uint32(e)))
p=f&255
if 0<=f{goto g
}
if uint32((f+95)&255)<=62{goto h
}
I=int32(*_u8(a,uint32(e)+1))
w=e+2
x=1
J=int32(*_u16(a,uint32(I<<(uint(x)%32))+uint32(_consts[37])))
K=int32(*_u16(a,uint32(p<<(uint(x)%32))+uint32(_consts[38])))
y=J+K
if uint32(y)<=7807{goto i
}
if f&-33== -128{goto j
}
B=w
k:if 4294967279<uint32(f){goto l
}
C=B
m:b=C
k= -1
a: *_i32(a,uint32(o))=k
g=o+4
D=base.B2i32(uint32(g)<uint32(v))
if uint32(i)<=uint32(b){c=g
d=b
l=D
goto b
}
if uint32(g)<uint32(v){o=g
e=b
goto f
}
c=g
d=b
l=D
b:if d!=i{goto n
}
if l==0{goto o
}
q=int32(*_i8(a,uint32(i)))
E=255
F=q&E
if 63<=uint32((q+95)&E){goto p
}
G=F+65216
q:if q<0{goto r
}
H=F
s: *_i32(a,uint32(c))=H
r=c+4
n=u
c: *_i32(a,uint32(l0))=n
*_i32(a,uint32(l1))=i-n+1
return(r-l2)>>2
d:c=l2
d=h
l=s
goto b
e:c=l2
d=h
l=s
goto b
g:b=j
k=p
goto a
h:b=j
k=p+65216
goto a
i:z=int32(*_u16(a,uint32(y<<1)+uint32(_consts[39])))
if z!=0{goto t
}
A= -1
u:b=w
k=A
goto a
t:A=z
goto u
j:B=j
goto k
l:C=j
goto m
n:r=c
n=d
goto c
o:r=c
n=d
goto c
p:G= -1
goto q
r:H=G
goto s
}
func Fn4699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,h,n,p,j,q,d,b,r,y,s,t,u,z,v,w int32
var e,g,x,f,c,k,i,l int32
o=base.B2i32(1<uint32(l3))
h= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
p=n& -2
j=h+p
if p==0{goto e
}
if uint32(l3)<2{f=h
c=l2
k=o
goto a
}
q=l2+l3<<2-4
d=h
b=l2
f:r=d+2
y=int32(*_u8(a,uint32(d)+1))
s=int32(*_u8(a,uint32(d)))
t=y|s<<8
switch s&252-216{case 0:goto g
default:case 4:goto b
}
*_i32(a,uint32(b))=t
h:e=b+4
g=r
d:x=base.B2i32(uint32(e)<uint32(q))
if uint32(j)<=uint32(g){f=g
c=e
k=x
goto a
}
if uint32(e)<uint32(q){d=g
b=e
goto f
}
f=g
c=e
k=x
a:if f!=j{i=f
l=c
goto c
}
if n&1==0{i=f
l=c
goto c
}
if k==0{i=f
l=c
goto c
}
*_i32(a,uint32(c))= -1
i=j+1
l=c+4
c: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l1))=h+n-i
return(l-l2)>>2
e:f=h
c=l2
k=o
goto a
b: *_i32(a,uint32(b))= -1
goto h
g:if uint32(j)<=uint32(r){goto b
}
u=d+4
z=int32(*_u8(a,uint32(d)+3))
v=int32(*_u8(a,uint32(d)+2))
w=z|v<<8
switch v&252-216{case 0:goto b
default:case 4:goto i
}
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))= -1
e=b+8
g=u
goto d
i: *_i32(a,uint32(b))=t<<10&1047552|w&1023+65536
e=b+4
g=u
goto d
}
func Fn4700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,h,n,p,j,q,d,b,r,y,s,t,u,z,v,w int32
var e,g,x,f,c,k,i,l int32
o=base.B2i32(1<uint32(l3))
h= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
p=n& -2
j=h+p
if p==0{goto e
}
if uint32(l3)<2{f=h
c=l2
k=o
goto a
}
q=l2+l3<<2-4
d=h
b=l2
f:r=d+2
y=int32(*_u8(a,uint32(d)))
s=int32(*_u8(a,uint32(d)+1))
t=y|s<<8
switch s&252-216{case 0:goto g
default:case 4:goto b
}
*_i32(a,uint32(b))=t
h:e=b+4
g=r
d:x=base.B2i32(uint32(e)<uint32(q))
if uint32(j)<=uint32(g){f=g
c=e
k=x
goto a
}
if uint32(e)<uint32(q){d=g
b=e
goto f
}
f=g
c=e
k=x
a:if f!=j{i=f
l=c
goto c
}
if n&1==0{i=f
l=c
goto c
}
if k==0{i=f
l=c
goto c
}
*_i32(a,uint32(c))= -1
i=j+1
l=c+4
c: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l1))=h+n-i
return(l-l2)>>2
e:f=h
c=l2
k=o
goto a
b: *_i32(a,uint32(b))= -1
goto h
g:if uint32(j)<=uint32(r){goto b
}
u=d+4
z=int32(*_u8(a,uint32(d)+2))
v=int32(*_u8(a,uint32(d)+3))
w=z|v<<8
switch v&252-216{case 0:goto b
default:case 4:goto i
}
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))= -1
e=b+8
g=u
goto d
i: *_i32(a,uint32(b))=t<<10&1047552|w&1023+65536
e=b+4
g=u
goto d
}
func Fn4977(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,c,b,q,r,s,g,t,u,v,e,f,w,x,y int32
var z,A,B,C,d,h,D,E,F,i,G,H,I,J,K,L int32
var j,N,O,P,Q,R,k,S,T,U,V,W,l,X,Y,Z int32
var aa,ab,n,ac,ad,ae,af,ag int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+48)=c+ -4
if r==8{goto e
}
g=0
f:t=Fn11539(m,q,g,9242667,c+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(v))
f= *_i32(a,uint32(e-8))
if f==0{goto g
}
z= *_i32(a,uint32(f)+8)
if uint32(z)<=1{goto h
}
d= *_i32(a,uint32(f))
h= *_i32(a,uint32(d))
if h==0{goto i
}
i= *_i32(a,uint32(h))
G= *_i32(a,uint32(i)+864)
H= *_i32(a,uint32(G)+32)
I=m.T0[H].(func(*base.Module,int32)int32)(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto j
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:w= *_i32(a,uint32(e)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(e)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:D= *_i32(a,uint32(e)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,c+-32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
j:K=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if K&1==0{goto c
}
L= *_i32(a,uint32(d))
j= *_i32(a,uint32(L))
N= *_i32(a,uint32(j)+864)
O= *_i32(a,uint32(N)+68)
P=m.T0[O].(func(*base.Module,int32)int32)(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto c
}
R= *_i32(a,uint32(d))
k= *_i32(a,uint32(R))
S= *_i32(a,uint32(k)+864)
T= *_i32(a,uint32(S)+76)
U=m.T0[T].(func(*base.Module,int32)int32)(m,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(d))
l= *_i32(a,uint32(W))
X= *_i32(a,uint32(l)+864)
Y= *_i32(a,uint32(X)+68)
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(d))
n= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(n)+864)
ad= *_i32(a,uint32(ac)+72)
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,n)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn5089(m,U,Z,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,H,r,e,I,c,J,K,s,t,f,b,g,h,L,i int32
var j,k,u,v,w,l,x,n,N,O,y,P,z,o,A,Q int32
var d,R,B,C,D int32
var E,F,G,S,p,T,U int64
q=0
if l2==q{c=q
goto b
}
H=int32(*_u8(a,uint32(l3)+20))
if H!=1{c=l3
goto b
}
r=l3
d:e= *_i32(a,uint32(r)+16)
I=int32(*_u8(a,uint32(e)+20))
if I!=0{r=e
goto d
}
c=e
b:E= *_i64(a,uint32(l1)+8)
if E==0{goto e
}
G=E
f:K= *_i32(a,uint32(l0))
S= *(*int64)(unsafe.Add(a,_consts[42]))
p=S^G
s= *_i32(a,uint32(l0)+12)
T=base.I64_rem_u_s(p,base.I64_extend_i32_u(s))
t=K+base.I32_wrap_i64(T)<<2
f= *_i32(a,uint32(t))
if f!=0{goto g
}
h:o= *_i32(a,uint32(l0)+8)
if s!=o{goto i
}
D=0
j:return D
e:J= *_i32(a,uint32(l1)+16)
F=Fn13773(m,l1+20,J)
a=m.M
*_i64(a,uint32(l1)+8)=F
G=F
goto f
g:b=f
k:U= *_i64(a,uint32(b))
if U!=p{goto a
}
g= *_i32(a,uint32(b)+8)
if l1!=g{goto l
}
m:N=int32(*_u8(a,uint32(b)+20))
if N==1{goto n
}
if c!=0{goto o
}
*_i32(a,uint32(b)+16)=l3
return b
a:z= *_i32(a,uint32(b)+12)
if z!=0{b=z
goto k
}
goto h
l:h= *_i32(a,uint32(g)+16)
L= *_i32(a,uint32(l1)+16)
if h!=L{goto a
}
i=0
if h==i{n=i
goto c
}
j=g+20
k=l1+20
u=h
p:v=int32(*_u8(a,uint32(j)))
w=int32(*_u8(a,uint32(k)))
if v==w{goto q
}
n=v-w
c:if n!=0{goto a
}
goto m
q:l=1
x=u-l
if x!=0{j=j+l
k=k+l
u=x
goto p
}
n=i
goto c
n:if c==0{O= *_i32(a,uint32(b)+16)
*_i32(a,uint32(O)+16)=l3
return b
}
*_i32(a,uint32(b)+16)=c
return b
o:y=1
*_u8(a,uint32(b)+20)=uint8(y)
*_i32(a,uint32(b)+16)=c
P= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=P-y
return b
i:A=1
*_i32(a,uint32(l0)+8)=o+A
Q= *_i32(a,uint32(l0)+4)
d=Q+o*24
if l2==0{goto r
}
B=c
C=A
s: *_i32(a,uint32(d)+12)=f
*_u8(a,uint32(d)+20)=uint8(C)
*_i32(a,uint32(d)+16)=B
*_i32(a,uint32(d)+8)=l1
*_i64(a,uint32(d))=p
*_i32(a,uint32(t))=d
D=d
goto j
r:R= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=R+1
B=l3
C=0
goto s
}
func Fn5536(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,k,T,U,V,W,X,b,Y,Z,r,aa,ab,ac,ad,ae int32
var g,x,af,ag,y,ah,z,ai,A,B,l,aj,C,s,c,ak int32
var al,D,am,an,ao,ap,aq,t,E,n,ar,as,F,h,G,at int32
var au,H,av,I,aw,J,K,o,ax,L,u,d,ay,az,e,i int32
var f,aA,N,O,P,aB,aC,aD,v int32
var Q,p,aE,aF,aG,aH,j,R,q,aI,aJ,aK,aL,w int64
_,_=ad,aA
S=m.G0
k=S-16
m.G0=k
T=int32(*_u8(a,uint32(l0)+16))
if T&1!=0{goto k
}
W=Fn11470(m,1,52)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b=W
l:Y=123
*_u8(a,uint32(l0)+17)=uint8(Y)
*_i32(a,uint32(l0)+4)=b
*_i64(a,uint32(b)+12)=0
Z= *_i32(a,uint32(l0)+24)
r=Fn5537(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if r==0{goto m
}
Q=6
if l1==0{j=Q
goto b
}
g= *_i32(a,uint32(l1))
p=1000
x=0
af=int32(*_u8(a,uint32(g)+8))
if af&4!=0{goto n
}
z= *_i32(a,uint32(g)+16)
ai= *_i32(a,uint32(g)+12)
A= *_i32(a,uint32(z+(ai|base.I32_wrap_i64(p))<<2))
if A== -1{s=x
goto c
}
B=A
o:l=B+z
aF= *_i64(a,uint32(l)+16)
if aF!=p{goto e
}
aj= *_i32(a,uint32(l)+24)
if aj!=0{goto e
}
c=l
f:if c==0{j=Q
goto b
}
ak=int32(*_u8(a,uint32(c)+8))
if ak==4{goto p
}
aH=Fn13641(m,c,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j=aH
b:D= *(*int32)(unsafe.Add(a,_consts[43]))
if D!=0{goto q
}
r:R=j|64
s:an=Fn23099(m,r,b,base.I32_wrap_i64(R))
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn11415(m,r)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if an!=0{goto t
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(t)+368)=b
*_i32(a,uint32(t)+364)=4149
E= *_i32(a,uint32(t)+4)
if E!=0{goto u
}
v:if l1!=0{goto w
}
e=60000
x:i= *_i32(a,uint32(b))
f=0
*_i32(a,uint32(i)+456)=f
aA=base.B2i32(f<e)
if f<e{goto y
}
N=f
z: *_i32(a,uint32(i)+500)=N
if f<e{goto A
}
O=0
B: *_i32(a,uint32(i)+452)=O
if f<e{goto C
}
P=0
D: *_i32(a,uint32(i)+448)=P
aB=2
*_u8(a,uint32(l0)+22)=uint8(aB)
aC=int32(*_u8(a,uint32(l0)+16))
aD=aC|8
*_u8(a,uint32(l0)+16)=uint8(aD)
v=1
g: *_i32(a,uint32(l0))=23287096
m.G0=k+16
return v
k:U=Fn11492(m,1,52)
a=m.M
V=m.ExcPending
if V==0{b=U
goto l
}
a:return 0
m:ab= *(*int32)(unsafe.Add(a,_consts[44]))
ac= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(k))=ac
ad=Fn11991(m,ab,0,8616987,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
v=0
goto g
c:c=s
goto f
n:aE=int64(*_u32(a,uint32(g)+20))
if uint64(p)<uint64(aE){goto E
}
F:c=0
goto f
E:ag= *_i32(a,uint32(g)+16)
y=ag+base.I32_wrap_i64(p)<<4
ah=int32(*_u8(a,uint32(y)+8))
if ah!=0{s=y
goto c
}
goto F
G:s=x
goto c
e:C= *_i32(a,uint32(l)+12)
if C!= -1{B=C
goto o
}
goto G
p:aG= *_i64(a,uint32(c))
j=aG
goto b
q:am=int32(*_u8(a,uint32(D)))
if am!=0{R=j
goto s
}
goto r
t:Fn5529(m,l0,0,9124219,936)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
v=0
goto g
u:n=E
H:ar=int32(*_u16(a,uint32(n)+152))
as=ar&65532|2
*_u16(a,uint32(n)+152)=uint16(as)
F= *_i32(a,uint32(n)+8)
if F!=0{n=F
goto H
}
goto v
w:h= *_i32(a,uint32(l1))
q=2
G=0
at=int32(*_u8(a,uint32(h)+8))
if at&4!=0{goto I
}
I= *_i32(a,uint32(h)+16)
aw= *_i32(a,uint32(h)+12)
J= *_i32(a,uint32(I+(aw|base.I32_wrap_i64(q))<<2))
if J== -1{u=G
goto d
}
K=J
J:o=K+I
aJ= *_i64(a,uint32(o)+16)
if aJ!=q{goto h
}
ax= *_i32(a,uint32(o)+24)
if ax!=0{goto h
}
d=o
i:if d==0{w=60
goto j
}
ay=int32(*_u8(a,uint32(d)+8))
if ay==4{goto K
}
aL=Fn13641(m,d,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
w=aL
j:e=base.I32_wrap_i64(w)*1000
goto x
d:d=u
goto i
I:aI=int64(*_u32(a,uint32(h)+20))
if uint64(q)<uint64(aI){goto L
}
M:d=0
goto i
L:au= *_i32(a,uint32(h)+16)
H=au+base.I32_wrap_i64(q)<<4
av=int32(*_u8(a,uint32(H)+8))
if av!=0{u=H
goto d
}
goto M
N:u=G
goto d
h:L= *_i32(a,uint32(o)+12)
if L!= -1{K=L
goto J
}
goto N
K:aK= *_i64(a,uint32(d))
w=aK
goto j
y:N=e
goto z
A:O=i
goto B
C:P=15582
goto D
}
func Fn5586(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,D,d,E,e,p,k,b,f,F,q,G,l,n,r,s int32
var t,g,u,h,v,H,i,w,I,x,J,K,y,z,L,N int32
var O,P,A,Q,B,R,c,S,C,T,U,V,j,W,X int32
o= *_i32(a,uint32(l0)+28)
if 2<=uint32(o){goto g
}
if o==0{goto d
}
e=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==8{goto h
}
y=p
i:if y&255==1{goto d
}
z= *(*int32)(unsafe.Add(a,_consts[45]))
if z==0{goto j
}
N= *_i32(a,uint32(z)+4)
Fn11503(m,4,1,N+20,0,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
g:Fn11502(m,0,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
k:j= *(*int32)(unsafe.Add(a,_consts[46]))
if j==0{goto e
}
if j!=i{goto e
}
W= *_i32(a,uint32(j))
*_i32(a,uint32(j))=W-1
*(*int32)(unsafe.Add(a,_consts[46]))=0
e:Fn5579(m,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
d:P= *(*int32)(unsafe.Add(a,_consts[46]))
A=0
Fn10898(m,A,8192,9042920,A)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto l
}
c= *(*int32)(unsafe.Add(a,_consts[46]))
S= *_i32(a,uint32(c))
C=S-1
*_i32(a,uint32(c))=C
if C==0{goto m
}
U= *_i32(a,uint32(c)+4)
if U&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[46]))=0
*_i32(a,uint32(l1)+8)=3
return
h:k= *_i32(a,uint32(e))
b= *(*int32)(unsafe.Add(a,_consts[45]))
if b==0{i=k
goto f
}
f= *_i32(a,uint32(k)+16)
if f==b{i=k
goto f
}
F=int32(*_u8(a,uint32(b)+16))
if F&1!=0{goto n
}
t=f
o:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==b)
if g==b{h=u
goto c
}
if g!=0{t=g
goto o
}
h=u
c:v=h
p:if v==0{goto q
}
H= *_i32(a,uint32(e))
i=H
f:w=i-16
I= *_i32(a,uint32(w))
if I!=0{goto k
}
x=0
Fn13876(m,x,9048978,x)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
q:K=int32(*_u8(a,uint32(l0)+56))
y=K
goto i
n:q= *_i32(a,uint32(f)+312)
if q==0{goto r
}
G= *_i32(a,uint32(f)+328)
l=G
n=q-1
s:r= *_i32(a,uint32(l))
s=base.B2i32(r==b)
if r==b{h=s
goto c
}
if n!=0{l=l+4
n=n-1
goto s
}
h=s
goto c
r:v=0
goto p
j:Fn11503(m,9,1,0,19,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
l:B=0
Fn13876(m,B,8505735,B)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
m:Fn13596(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
goto b
}
func Fn5668(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,d,F,p,G,e,H,f,b,I,j,g,J,q,K,k int32
var l,r,s,t,h,u,i,v,L,n,c,w,N,O,o,P int32
var Q,R,S,T,x,U,V,W,X,Y,y,z,Z,A,aa,B int32
var ab,C,ac,ad,ae,af,D,ag int32
_=V
E=m.G0
d=E-272
m.G0=d
F= *_i32(a,uint32(l0)+28)
if F!=1{goto f
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[45]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto g
}
o=b
h:if o==0{goto i
}
Q= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,Q+20,0,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=d+272
return
f:p=1
Fn11502(m,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
j:S=Fn36676(m,c,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto k
}
if l2==1{goto l
}
z=Fn36588(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A=Fn36589(m,z,d+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A!=0{goto m
}
B=2
n: *_i32(a,uint32(l1)+8)=B
if A==0{goto o
}
c:C=Fn36648(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if C!=0{goto p
}
Fn38023(m,z)
a=m.M
q:ae=Fn36676(m,c,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto b
}
D=0
Fn10898(m,D,8,8971465,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
g:j= *_i32(a,uint32(f))
if b==0{n=j
goto e
}
g= *_i32(a,uint32(j)+16)
if g==b{n=j
goto e
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto r
}
t=g
s:h= *_i32(a,uint32(t)+8)
u=base.B2i32(h==b)
if h==b{i=u
goto d
}
if h!=0{t=h
goto s
}
i=u
d:v=i
t:if v==0{goto u
}
L= *_i32(a,uint32(f))
n=L
e:c= *_i32(a,uint32(n-16))
if c!=0{goto j
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
u:O= *(*int32)(unsafe.Add(a,_consts[45]))
o=O
goto h
r:q= *_i32(a,uint32(g)+312)
if q==0{goto v
}
K= *_i32(a,uint32(g)+328)
k=K
l=q-1
w:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{i=s
goto d
}
if l!=0{k=k+4
l=l-1
goto w
}
i=s
goto d
v:v=0
goto t
i:Fn11503(m,9,1,0,18,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
k:x=0
Fn10898(m,x,8,8971395,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:V=Fn36646(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn36647(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto x
}
y=2
y: *_i32(a,uint32(l1)+8)=y
goto q
x:y=3
goto y
m:B=3
goto n
o: *_i32(a,uint32(d))=d+16
Fn13870(m,2,8620790,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
p:Fn36628(m,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
goto c
}
func Fn5715(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,g,q,r,s,t,u,v,w,d,h,x,y int32
var c,z,i,A,B,C,j,k,D,e,f,E,F,G,l,H int32
var I,J,K,L,N,O int32
_=K
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
b=p-32
m.G0=b
g=0
*_u8(a,uint32(b)+27)=uint8(g)
*_i32(a,uint32(b)+20)=g
q=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if q!=1{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[49]))
s= *(*int32)(unsafe.Add(a,_consts[50]))
if r|s&8==0{goto g
}
h:u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+4)=b+27
*_i32(a,uint32(b))=b+28
v=Fn11534(m,u,9600456,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
d= *_i32(a,uint32(b)+28)
h=int32(*_u8(a,uint32(b)+27))
if h==0{goto i
}
j:c=Fn5714(m,d,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c==0{goto b
}
i= *_i32(a,uint32(b)+20)
if i!=0{goto k
}
j= *(*int32)(unsafe.Add(a,_consts[52]))
if j!=0{e=j
goto c
}
k=Fn11243(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[52]))=k
e=k
c:f=Fn11241(m,c+20,9137603,8,0,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(c)+4))
if F&64!=0{goto d
}
G= *_i32(a,uint32(c))
l=G-1
*_i32(a,uint32(c))=l
if l!=0{goto d
}
Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:if f==0{goto l
}
I=Fn11228(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11207(m,f,3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(I)
e:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
b:N= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[N].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
g:t=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if t&8!=0{goto b
}
goto h
a:return
i:x=int32(*_u8(a,uint32(d)+20))
if x==47{goto b
}
y=Fn38006(m,d+20,9439340)
a=m.M
if y!=0{goto b
}
goto j
k:A= *(*int32)(unsafe.Add(a,_consts[53]))
B=Fn13505(m,i,8450230,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
goto c
l: *_i32(a,uint32(l1)+8)=2
goto e
}
func Fn6013(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,x,y,z,b,A,h,B,i,c,C,d,D,j,E,F int32
var e,G,k,H,I,l,n,o,p,q,r,J,K,s,L,N int32
var O,P,Q,R int32
var S,t,T,f,u,v,U,V,W,w int64
g=0
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
b=z-32
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=2{goto f
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-12))
C= *_i32(a,uint32(i-16))
d=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto g
}
j=1
E=Fn11526(m,d,b+24,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{l=d
n=j
goto h
}
i:e=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==4{goto j
}
k=2
H=Fn11526(m,e,b+16,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
l=e
n=k
h:o=l
p=n
q=9
l:r=0
Fn11503(m,q,p,r,r,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
c:u= *_i64(a,uint32(b)+24)
if f<u{goto m
}
s= *_i32(a,uint32(C)+8)
L= *(*int32)(unsafe.Add(a,_consts[54]))
if s!=L{goto d
}
N= *_i32(a,uint32(c)+4)
if N==0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[55]))
m.T0[O].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v= *_i64(a,uint32(b)+24)
U= *_i64(a,uint32(b))
V= *_i64(a,uint32(b)+16)
w=v+base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(U)>>1)),float64(4.656612873077393e-10)),base.F64_add(base.F64_sub(base.F64_convert_i64_s(V),base.F64_convert_i64_s(v)),float64(1))))
n:R= *(*int32)(unsafe.Add(a,_consts[56]))
if R!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=w
goto b
k:T= *_i64(a,uint32(b)+16)
f=T
goto c
f:h=2
Fn11502(m,h,h)
a=m.M
B=m.ExcPending
if B==0{o=g
p=g
q=1
goto l
}
a:return
g:S= *_i64(a,uint32(d))
*_i64(a,uint32(b)+24)=S
goto i
j:t= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=t
f=t
goto c
m:Fn11511(m,2,9525646,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
d:W=m.T0[s].(func(*base.Module,int32,int64,int64)int64)(m,c,u,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w=W
goto n
}
func Fn6469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,v,b,w,h,x,f,y,z,i,j,A,k,l,B,d int32
var C,D,g,E,F,G,c,n,H,I,J,K,o,L,p,N int32
var O,P,q,r,s,t,Q,u int32
e=0
v=m.G0
b=v-32
m.G0=b
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
w= *_i32(a,uint32(l0)+28)
if w!=3{goto e
}
f=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto f
}
i=1
j=Fn11520(m,f,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j!=0{k=j
goto d
}
q=9
r=4
s=f
t=i
g:Fn11503(m,q,t,0,r,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u= -1
h:m.G0=b+32
return u
e:h=3
Fn11502(m,h,h)
a=m.M
x=m.ExcPending
if x==0{q=1
r=0
s=e
t=e
goto g
}
a:return 0
d:l=l0+80
B=int32(*_u8(a,uint32(l0)+88))
switch B-6{case 0:goto i
case 1:goto j
default:}
g=0
Fn10898(m,g,2,8422507,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=g
b:n=8
Fn6483(m,b+n,3,9223651,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn6526(m,b+8,k,l1,l4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn6523(m,b+8,l0- -64,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn6524(m,b+8,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o= *_i32(a,uint32(c)+4)
if o&64!=0{goto c
}
L= *_i32(a,uint32(c))
p=L-1
*_i32(a,uint32(c))=p
if p!=0{goto c
}
if o&128!=0{goto k
}
Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:O= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=O
P= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l3))=P
u=0
goto h
f:z= *_i32(a,uint32(f))
k=z
goto d
j: *_i64(a,uint32(b)+24)=0
Fn3654(m,b+24,l,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+24)
c=G
goto b
i:d= *_i32(a,uint32(l))
C=int32(*_u8(a,uint32(d)+4))
if C&64!=0{c=d
goto b
}
D= *_i32(a,uint32(d))
*_i32(a,uint32(d))=D+1
c=d
goto b
k:Fn38023(m,c)
a=m.M
goto c
}
func Fn6631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var av,d,g,aw,q,ax,ay,az,b,c,aA,aB,J,r,s,i int32
var aC,K,h,L,e,aD,N,O,j,P,t,u,aE,aF,Q,k int32
var R,aG,v,S,T,U,V,w,aH,W,aI,X,l,Y,x,y int32
var aJ,aK,Z,n,aa,aL,z,ab,ac,ad,ae,A,aM,af,aN,ag int32
var ah,B,ai,C,D,aO,aj,o,ak,al,E,aP,aQ,F,am,an int32
var G,aR,ao,aS,f,aT,ap,aU,aq,aV,H,ar,aW,aX,aY,aZ int32
var a0,a1,a2,a3,as,a4,a5,a6,a7,a8,at,a9,ba,bb,au,p int32
var bc,I int64
av=m.G0
d=av-16
m.G0=d
g= *_i32(a,uint32(l0))
bc=Fn13411(m,8829071,27)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if bc!=0{p=0
goto d
}
q= *_i32(a,uint32(l1)+16)
ax= *_i32(a,uint32(g))
ay= *_i32(a,uint32(ax)+136)
az= *_i32(a,uint32(ay)+16)
b=q+az
c=Fn11462(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(g))
J= *_i32(a,uint32(aB)+136)
r= *_i32(a,uint32(J)+16)
if r!=0{goto g
}
h:if q!=0{goto i
}
j:s=0
if b<=s{h=s
goto e
}
i=s
k:aC=int32(*_u8(a,uint32(c+i)))
if aC==123{h=i
goto e
}
K=i+1
if b!=K{i=K
goto k
}
l:if b<=0{goto m
}
O=0
if b!=1{goto n
}
V=c
w=O
o:aH=int32(*_u8(a,uint32(V)))
W=8
aI=int32(*_u16(a,uint32((aH^int32(uint32(w&65280)>>(uint(W)%32)))<<1)+uint32(_consts[57])))
f=aI^w<<(uint(W)%32)
b:I=Fn13411(m,8929809,22)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if 2147483648<=I{goto p
}
if I<=0{goto q
}
H=base.I32_wrap_i64(I)
f: *_i32(a,uint32(d)+8)=H
*_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=c
ar=0
aW=Fn6514(m,ar,ar,d+12,9295743,8997911,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn11415(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=0
*_u16(a,uint32(g)+16)=uint16(aZ)
a0= *_i32(a,uint32(d)+12)
a1=Fn6974(m,g,base.I32_extend16_s(f&16383),a0,aW)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if 0<=a1{goto r
}
s:as=0
Fn10898(m,as,8,8404176,as)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(d)+12)
Fn11415(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
p= -1
d:m.G0=d+16
return p
a:return 0
g:base.MemoryCopy(m,c,J+20,r)
goto h
i:base.MemoryCopy(m,c+r,l1+20,q)
goto j
t:if e<=0{goto u
}
ag=c+h
ah=0
if e!=1{goto v
}
an=ag
G=ah
w:aR=int32(*_u8(a,uint32(an)+1))
ao=8
aS=int32(*_u16(a,uint32((aR^int32(uint32(G&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[57])))
f=aS^G<<(uint(ao)%32)
goto b
c:if b<=0{goto x
}
X=0
if b!=1{goto y
}
ae=c
A=X
z:aM=int32(*_u8(a,uint32(ae)))
af=8
aN=int32(*_u16(a,uint32((aM^int32(uint32(A&65280)>>(uint(af)%32)))<<1)+uint32(_consts[57])))
f=aN^A<<(uint(af)%32)
goto b
A:if h^-1+b==e{goto c
}
if e!=0{goto t
}
goto c
e:if b==h{goto l
}
L=h+1
if b<=L{goto c
}
e=0
B:aD=int32(*_u8(a,uint32(e+(c+L))))
if aD==125{goto A
}
N=e+1
if h^-1+b!=N{e=N
goto B
}
goto c
m:f=0
goto b
n:j=c
P=b&2147483646
t=O
C:u=1
aE=int32(*_u8(a,uint32(j+u)))
aF=int32(*_u8(a,uint32(j)))
Q=65280
k=8
R=int32(*_u16(a,uint32((aF^int32(uint32(t&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[57])))
aG=int32(*_u16(a,uint32((aE^int32(uint32((R^t<<(uint(k)%32))&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[57])))
v=aG^R<<(uint(k)%32)
S=2
T=j+S
U=P-S
if U!=0{j=T
P=U
t=v
goto C
}
if b&1==0{f=v
goto b
}
V=T
w=v
goto o
x:f=0
goto b
y:l=c
Y=b&2147483646
x=X
D:y=1
aJ=int32(*_u8(a,uint32(l+y)))
aK=int32(*_u8(a,uint32(l)))
Z=65280
n=8
aa=int32(*_u16(a,uint32((aK^int32(uint32(x&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[57])))
aL=int32(*_u16(a,uint32((aJ^int32(uint32((aa^x<<(uint(n)%32))&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[57])))
z=aL^aa<<(uint(n)%32)
ab=2
ac=l+ab
ad=Y-ab
if ad!=0{l=ac
Y=ad
x=z
goto D
}
if b&1==0{f=z
goto b
}
ae=ac
A=z
goto z
u:f=0
goto b
v:B=ag
ai=e&2147483646
C=ah
E:D=1
aO=int32(*_u8(a,uint32(B+D)))
aj=65280
o=8
ak=int32(*_u16(a,uint32((aO^int32(uint32(C&aj)>>(uint(o)%32)))<<(uint(D)%32))+uint32(_consts[57])))
al=2
E=B+al
aP=int32(*_u8(a,uint32(E)))
aQ=int32(*_u16(a,uint32((int32(uint32((ak^C<<(uint(o)%32))&aj)>>(uint(o)%32))^aP)<<(uint(D)%32))+uint32(_consts[57])))
F=aQ^ak<<(uint(o)%32)
am=ai-al
if am!=0{B=E
ai=am
C=F
goto E
}
if e&1==0{f=F
goto b
}
an=E
G=F
goto w
p:ap=0
Fn10898(m,ap,8,9467125,ap)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
H=2147483647
goto f
q:aq=0
Fn10898(m,aq,8,8599835,aq)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
H=1440
goto f
F:a7= *_i32(a,uint32(d)+12)
Fn11415(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
at=Fn6953(m,g,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if at==0{goto G
}
ba= *_i32(a,uint32(g)+uint32(_consts[58]))
Fn6952(m,at,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{goto H
}
au=0
I:p=au
goto d
r:a3= *_i32(a,uint32(g)+uint32(_consts[58]))
if a3==0{goto F
}
goto s
G:p= -1
goto d
H:au= -1
goto I
}
func Fn6634(m*base.Module,l0 int32){a:=m.M
var g,h,v,w,x,y,z,d,e,i,A,f,B,j,C,k int32
var D,E,F,c,l,G,n,H,o,I,J,K,L,N,O,p int32
var P,q,Q,R,S,r,T,s,U,V,b,t,W,u,X,Y int32
var Z,aa,ab,ac int32
g=0
h= *_i32(a,uint32(l0)+80)
if h!=0{goto g
}
h:z= *_i32(a,uint32(l0))
if 0<z{goto i
}
j:J= *_i32(a,uint32(l0)+8)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+4)
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(l0)+33))
if O==0{goto d
}
p= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(p))
q=P-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
Q= *_i32(a,uint32(l0)+24)
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d:S=int32(*_u8(a,uint32(l0)+49))
if S==0{goto e
}
r= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(r))
s=T-1
*_i32(a,uint32(r))=s
if s!=0{goto e
}
U= *_i32(a,uint32(l0)+40)
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e:b= *_i32(a,uint32(l0)+56)
if b==0{goto b
}
t= *_i32(a,uint32(b)+4)
if t&64!=0{goto b
}
W= *_i32(a,uint32(b))
u=W-1
*_i32(a,uint32(b))=u
if u!=0{goto b
}
if t&128!=0{goto k
}
Fn11415(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:Y= *_i32(a,uint32(l0)+60)
Fn13313(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+60)
Fn11459(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11415(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return
g:v= *_i32(a,uint32(h)+4)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+80)
Fn11415(m,x)
a=m.M
y=m.ExcPending
if y==0{goto h
}
a:return
i:d=0
e=g
i=g
l:A= *_i32(a,uint32(l0)+8)
f=A+d
B=int32(*_u8(a,uint32(f+9)))
if B==0{goto f
}
j= *_i32(a,uint32(f))
C= *_i32(a,uint32(j))
k=C-1
*_i32(a,uint32(j))=k
if k!=0{goto f
}
D= *_i32(a,uint32(f))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f:F= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(F+e))
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto c
}
G= *_i32(a,uint32(c))
n=G-1
*_i32(a,uint32(c))=n
if n!=0{goto c
}
if l&128!=0{goto m
}
Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:o=i+1
I= *_i32(a,uint32(l0))
if o<I{d=d+16
e=e+4
i=o
goto l
}
goto j
m:Fn38023(m,c)
a=m.M
goto c
k:Fn38023(m,b)
a=m.M
goto b
}
func Fn7054(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,i,j,v,w,k,x,y,h,z,A,b int32
var d,B,C,D,e,E,F,f,G,l,n,o,p,H,I,J int32
var g,K,q int32
r=m.G0
c=r-16
m.G0=c
*_i64(a,uint32(c)+8)=0
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(u-16))
if i==0{goto f
}
Fn7055(m,c+8,i,0,9844351)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h= *_i32(a,uint32(c)+8)
if h!=0{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[12]))
g=J
b: *_i32(a,uint32(l1))=g
K= *_i32(a,uint32(g)+4)
if K&64!=0{goto h
}
q=262
i: *_i32(a,uint32(l1)+8)=q
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
f:j= *(*int32)(unsafe.Add(a,_consts[56]))
if j!=0{goto j
}
k:k=0
Fn13876(m,k,8521472,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
j:v= *_i32(a,uint32(j)+16)
w= *(*int32)(unsafe.Add(a,_consts[59]))
if v==w{goto c
}
goto k
g:z= *_i32(a,uint32(h)+16)
A=0
*_u8(a,uint32(h+z)+20)=uint8(A)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(c)+12)
if uint32(B)<=uint32(d){goto l
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto d
}
D= *_i32(a,uint32(b))
if D!=1{goto d
}
e=Fn11467(m,b,1,d,24)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
F= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=F& -513
*_i32(a,uint32(c)+12)=d
g=e
goto b
l:g=b
goto b
d:f=Fn11462(m,(d+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto m
}
n=l
n:o=n+1
if o!=0{goto o
}
p:H=int32(*_u8(a,uint32(b)+4))
if H&64==0{goto q
}
r: *_i32(a,uint32(c)+12)=d
g=f
goto b
m:n=d
goto n
o:p=20
base.MemoryCopy(m,f+p,b+p,o)
goto p
q:I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I-1
goto r
h:q=6
goto i
}
func Fn7198(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,s,b,K,d,t,L,N,u,O,P,Q,R,S,v,T int32
var w,x,U,V,e,c,k,W,y,l,z,f,g,A,X,Y int32
var B,n,C,o,h,p,i,Z,aa,ab,q,ac,D,E,ad,ae int32
var F,G,af,j,ag,ah,H int32
var I,ai,aj,r,ak int64
_,_=aa,ai
J=m.G0
s=16
b=J-s
m.G0=b
K= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(K-s))
if d==0{goto h
}
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
Q=Fn11538(m,P,9223099,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
S=int32(*_u8(a,uint32(d)+19))
if S&1==0{goto d
}
v= *_i32(a,uint32(d)+216)
if v==0{goto d
}
T= *(*int32)(unsafe.Add(a,_consts[60]))
w= *_i32(a,uint32(T+v))
if w!=0{goto i
}
j:U=Fn11541(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=U
e:c= *_i32(a,uint32(b)+12)
I= *_i64(a,uint32(c)+8)
if I==0{goto k
}
r=I
l:k= *_i32(a,uint32(e)+16)
W= *_i32(a,uint32(e)+12)
y= *_i32(a,uint32(k+(W|base.I32_wrap_i64(r))<<2))
if y== -1{goto m
}
l=y+k
z= *_i32(a,uint32(l)+24)
if z==c{o=l
goto f
}
f=l
g=z
n:ak= *_i64(a,uint32(f)+16)
if ak!=r{goto c
}
if g==0{goto c
}
A= *_i32(a,uint32(g)+16)
X= *_i32(a,uint32(c)+16)
if A!=X{goto c
}
Y=Fn37983(m,g+20,c+20,A)
a=m.M
if Y==0{o=f
goto f
}
c:B= *_i32(a,uint32(f)+12)
if B== -1{goto o
}
n=B+k
C= *_i32(a,uint32(n)+24)
if C!=c{f=n
g=C
goto n
}
o=n
f:h=o
g:if h==0{goto p
}
p= *_i32(a,uint32(h))
i= *_i32(a,uint32(b)+12)
Z= *(*int32)(unsafe.Add(a,_consts[61]))
aa=Fn11547(m,l1,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q= *_i32(a,uint32(l1))
*_i32(a,uint32(q-8))=7
*_i32(a,uint32(q-16))=p
ac= *_i32(a,uint32(p)+24)
*_i32(a,uint32(q-12))=ac
D= *_i32(a,uint32(l1))
*_i32(a,uint32(D)+32)=i
E=6
ad=int32(*_u8(a,uint32(i)+4))
if ad&64!=0{goto q
}
ae= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ae+1
F=262
r: *_i32(a,uint32(D)+40)=F
G= *_i32(a,uint32(l1))
af= *_i32(a,uint32(p)+24)
j= *_i32(a,uint32(af)+4)
*_i32(a,uint32(G)+48)=j
ag=int32(*_u8(a,uint32(j)+4))
if ag&64!=0{goto s
}
ah= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ah+1
H=262
t: *_i32(a,uint32(G)+56)=H
b:m.G0=b+16
return
h:t= *(*int32)(unsafe.Add(a,_consts[56]))
if t!=0{goto u
}
v:u=0
Fn13876(m,u,8521472,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
u:L= *_i32(a,uint32(t)+16)
N= *(*int32)(unsafe.Add(a,_consts[59]))
if L==N{goto b
}
goto v
a:return
d:e=d+160
goto e
i:x= *_i32(a,uint32(w)+4)
if x!=0{e=x
goto e
}
goto j
k:ai=Fn13772(m,c)
a=m.M
aj= *_i64(a,uint32(c)+8)
r=aj
goto l
m:h=0
goto g
o:h=0
goto g
p: *_i32(a,uint32(l1)+8)=2
goto b
q:F=E
goto r
s:H=E
goto t
}
func Fn7903(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,d,s,t,u,v,w,x,y,z,c,A,h,i,B,g int32
var e,C,l,b,D,E,n,F,G,H,o,f,j,p,q,I int32
var J,K,L int32
var k,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int64
var ac int64
r=m.G0
d=r-16
m.G0=d
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+4)=d+8
*_i32(a,uint32(d))=d+12
t=Fn11538(m,s,8635180,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto c
}
x= *_i32(a,uint32(d)+8)
if x!=32{goto d
}
c=Fn11445(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=96
k=0
*_i64(a,uint32(c)+8)=k
*_i64(a,uint32(c))=94489280513
h=c+84
i= *_i32(a,uint32(d)+12)
B=m.G0
g=B-160
m.G0=g
e=c+20
C=m.G0
l=208
b=C-l
m.G0=b
*_i64(a,uint32(b)+72)=k
*_i64(a,uint32(b)+64)=k
N= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b))=N
O= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(b)+8)=O
P= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(b)+16)=P
Q= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+24)=Q
R= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+32)=R
S= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+40)=S
T= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(b)+48)=T
U= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(b)+56)=U
Fn36909(m,b,i,32)
a=m.M
Fn36911(m,b,e)
a=m.M
m.G0=b+l
D=int32(*_u8(a,uint32(e)))
E=D&248
*_u8(a,uint32(e))=uint8(E)
n=c+51
F=int32(*_u8(a,uint32(n)))
G=F&63|64
*_u8(a,uint32(n))=uint8(G)
Fn36982(m,g,e)
a=m.M
H=m.G0
o=176
f=H-o
m.G0=f
j=f+96
Fn36968(m,j,g+80)
a=m.M
p=f+48
Fn36970(m,p,g,j)
a=m.M
Fn36970(m,f,g+40,j)
a=m.M
Fn36967(m,h,f)
a=m.M
Fn36967(m,f+144,p)
a=m.M
q=c+115
I=int32(*_u8(a,uint32(q)))
J=int32(*_u8(a,uint32(f)+144))
K=I^J<<7
*_u8(a,uint32(q))=uint8(K)
m.G0=f+o
V= *_i64(a,uint32(i))
W= *_i64(a,uint32(i)+8)
X= *_i64(a,uint32(i)+16)
Y= *_i64(a,uint32(i)+24)
*_i64(a,uint32(e)+24)=Y
*_i64(a,uint32(e)+16)=X
*_i64(a,uint32(e)+8)=W
*_i64(a,uint32(e))=V
Z= *_i64(a,uint32(h))
aa= *_i64(a,uint32(h)+8)
ab= *_i64(a,uint32(h)+16)
ac= *_i64(a,uint32(h)+24)
*_i64(a,uint32(c+76))=ac
*_i64(a,uint32(c+68))=ab
*_i64(a,uint32(c+60))=aa
*_i64(a,uint32(c+52))=Z
m.G0=g+160
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
L=0
*_u8(a,uint32(c)+116)=uint8(L)
b:m.G0=d+16
return
a:return
c:v= *(*int32)(unsafe.Add(a,_consts[56]))
Fn7880(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:y= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,y,1,8840378,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn7913(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,b,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,z,i,aI int32
var T,U,aJ,k,d,aK,c,V,aL,W,aM,X,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,A,B,n,o,p,q,Y,C,Z,aa int32
var ab,ac,D,ad,ae,af,ag,e,r,f,E,g,ah,s,F,ai int32
var h,G,t,H,u,I,J,aj,ak,K,al,L,N,v,O,am int32
var an,P,w,x,ao,ap,Q,R,S,aq,ar,as,at,au,aX,aY int32
var l,j,aZ,y,a0,a1,a2,av,a3,a4,a5,a6,a7 int32
var a8 int64
_=a5
aw=m.G0
b=aw-48
m.G0=b
ax= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+32
*_i32(a,uint32(b+16))=b+44
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+40
ay=Fn11538(m,ax,8543686,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{goto c
}
aC= *_i32(a,uint32(b)+24)
if aC!=24{goto d
}
aF= *_i32(a,uint32(b)+32)
if aF!=32{goto e
}
z= *_i32(a,uint32(b)+28)
i=Fn11462(m,(z+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(i)+16)=z
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
T=20
U=i+T
aJ= *_i32(a,uint32(b)+40)
a8=int64(*_u32(a,uint32(b)+28))
k= *_i32(a,uint32(b)+36)
d= *_i32(a,uint32(b)+44)
aK=m.G0
c=aK-32
m.G0=c
V=12
aL= *_i32(a,uint32(k+V))
W=8
aM= *_i32(a,uint32(k+W))
X=4
aN= *_i32(a,uint32(k+X))
aO= *_i32(a,uint32(d+28))
aP= *_i32(a,uint32(d+24))
aQ= *_i32(a,uint32(d+T))
aR= *_i32(a,uint32(d+16))
aS= *_i32(a,uint32(d+V))
aT= *_i32(a,uint32(d+W))
aU= *_i32(a,uint32(d+X))
aV= *_i32(a,uint32(k))
aW= *_i32(a,uint32(d))
A=aV
B=aW
n=1797285236
o=2036477234
p=857760878
q=1634760805
Y=aN
C=aR
Z=aM
aa=aS
ab=aT
ac=aU
D=aQ
ad=aL
ae=aP
af=aO
ag=22
f:e=7
r=base.I32_rotl(q+D,e)^aa
f=9
E=base.I32_rotl(r+q,f)^Z
g=13
ah=base.I32_rotl(E+r,g)^D
s=base.I32_rotl(n+C,e)^ab
F=base.I32_rotl(s+n,f)^Y
ai=base.I32_rotl(F+s,g)^C
h=18
G=base.I32_rotl(ai+F,h)^n
t=af^base.I32_rotl(A+o,e)
H=ah^base.I32_rotl(G+t,e)
u=ad^base.I32_rotl(B+p,e)
I=ae^base.I32_rotl(u+p,f)
J=base.I32_rotl(H+G,f)^I
aj=base.I32_rotl(J+H,g)^t
ak=base.I32_rotl(aj+J,h)^G
K=base.I32_rotl(o+t,f)^ac
al=base.I32_rotl(t+K,g)^A
L=base.I32_rotl(al+K,h)^o
N=base.I32_rotl(L+u,e)^ai
v=base.I32_rotl(N+L,f)^E
O=base.I32_rotl(v+N,g)^u
am=base.I32_rotl(O+v,h)^L
an=base.I32_rotl(u+I,g)^B
P=base.I32_rotl(I+an,h)^p
w=base.I32_rotl(P+r,e)^al
x=base.I32_rotl(w+P,f)^F
ao=base.I32_rotl(x+w,g)^r
ap=base.I32_rotl(ao+x,h)^P
Q=base.I32_rotl(E+ah,h)^q
R=base.I32_rotl(Q+s,e)^an
S=base.I32_rotl(R+Q,f)^K
aq=base.I32_rotl(S+R,g)^s
ar=base.I32_rotl(aq+S,h)^Q
as=2
at=ag-as
if uint32(as)<uint32(at){A=w
B=R
n=ak
o=am
p=ap
q=ar
Y=x
C=N
Z=v
aa=ao
ab=aq
ac=S
D=H
ad=O
ae=J
af=aj
ag=at
goto f
}
*_i32(a,uint32(c))=ar
*_i32(a,uint32(c+28))=O
*_i32(a,uint32(c+24))=v
*_i32(a,uint32(c+20))=x
*_i32(a,uint32(c+16))=w
*_i32(a,uint32(c+12))=ak
*_i32(a,uint32(c+8))=am
*_i32(a,uint32(c+4))=ap
au=16
aX=Fn37014(m,U,aJ,a8,k+au,0,c)
a=m.M
aY=m.G0
l=aY-au
*_i32(a,uint32(l)+12)=c
j=0
g:aZ= *_i32(a,uint32(l)+12)
y=0
*_u8(a,uint32(aZ+j))=uint8(y)
a0= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a0+j+1))=uint8(y)
a1= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a1+j+2))=uint8(y)
a2= *_i32(a,uint32(l)+12)
*_u8(a,uint32(a2+j+3))=uint8(y)
av=j+4
if 32!=av{j=av
goto g
}
m.G0=c+32
if aX!=0{goto h
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
a7=0
*_u8(a,uint32(z+U))=uint8(a7)
b:m.G0=b+48
return
a:return
c:aA= *(*int32)(unsafe.Add(a,_consts[56]))
Fn7880(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
d:aD= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,aD,2,8840173,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
e:aG= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,aG,3,8837946,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
h:Fn11415(m,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[70]))
a5=Fn11970(m,a4,8647430,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
goto b
}
func Fn7948(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,H,I,J,K,L,N,O,P,Q,l,R,S int32
var T,c,U,n,V,o,g,p,W,h,f,X,i,Y,Z,aa int32
var q,r,ab,d,j,ac,ad,s,ae,af,t,ag,ah,ai,u,aj int32
var ak,al,v,am,an,w,ao,ap,aq,ar,as,x,at,e,k,au int32
var av,y,aw,ax,z,ay,az,aA,A,aB,aC,aD,B,aE,C,D int32
var aF,aG,aH,aI,aJ int64
E=m.G0
b=E-48
m.G0=b
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+24
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b)+12)=b+28
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+44
G=Fn11538(m,F,8543686,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto c
}
K= *_i32(a,uint32(b)+24)
if K!=32{goto d
}
O= *_i32(a,uint32(b)+32)
if O!=32{goto e
}
l= *_i32(a,uint32(b)+44)
R= *_i32(a,uint32(b)+36)
aF=int64(*_u32(a,uint32(b)+28))
S= *_i32(a,uint32(b)+40)
T=m.G0
c=T-512
m.G0=c
Fn36887(m,c+32,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
n=c+32
Fn36909(m,n,R,aF)
a=m.M
V=m.G0
o= -64
g=V+o
m.G0=g
Fn36911(m,n,g)
a=m.M
p=c+240
Fn36909(m,p,g,64)
a=m.M
Fn36911(m,p,c+448)
a=m.M
Fn37037(m,g,64)
a=m.M
m.G0=g-o
aG= *_i64(a,uint32(c)+472)
*_i64(a,uint32(c)+24)=aG
aH= *_i64(a,uint32(c)+464)
*_i64(a,uint32(c)+16)=aH
aI= *_i64(a,uint32(c)+456)
*_i64(a,uint32(c)+8)=aI
aJ= *_i64(a,uint32(c)+448)
*_i64(a,uint32(c))=aJ
W=m.G0
h=W-16
*_i32(a,uint32(h)+12)=c+448
f=0
f:X= *_i32(a,uint32(h)+12)
i=0
*_u8(a,uint32(X+f))=uint8(i)
Y= *_i32(a,uint32(h)+12)
*_u8(a,uint32(Y+f+1))=uint8(i)
Z= *_i32(a,uint32(h)+12)
*_u8(a,uint32(Z+f+2))=uint8(i)
aa= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aa+f+3))=uint8(i)
q=f+4
if 64!=q{f=q
goto f
}
r=0
ab=m.G0
d=ab-16
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d)+8)=c
*_u16(a,uint32(d)+6)=uint16(r)
j=r
g:ac=int32(*_u16(a,uint32(d)+6))
ad= *_i32(a,uint32(d)+12)
s=ad+j
ae=int32(*_u8(a,uint32(s)))
af= *_i32(a,uint32(d)+8)
t=af+j
ag=int32(*_u8(a,uint32(t)))
ah=ac|(ae^ag)
*_u16(a,uint32(d)+6)=uint16(ah)
ai=int32(*_u16(a,uint32(d)+6))
u=1
aj=int32(*_u8(a,uint32(s+u)))
ak=int32(*_u8(a,uint32(t+u)))
al=ai|(aj^ak)
*_u16(a,uint32(d)+6)=uint16(al)
v=j+2
if v!=32{j=v
goto g
}
am=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(am)
an=int32(*_u16(a,uint32(d)+6))
w=1
ao=an-w
*_u16(a,uint32(d)+6)=uint16(ao)
ap=int32(*(*uint16)(unsafe.Add(a,_consts[71])))
aq=int32(*_u16(a,uint32(d)+6))
ar=int32(uint32(ap)>>2)^int32(uint32(aq)>>15)
*_u16(a,uint32(d)+6)=uint16(ar)
as=int32(*_u16(a,uint32(d)+6))
x=0
at=m.G0
e=at-16
*_i32(a,uint32(e)+12)=c
*_i32(a,uint32(e)+8)=l
*_u8(a,uint32(e)+7)=uint8(x)
k=x
h:au=int32(*_u8(a,uint32(e)+7))
av= *_i32(a,uint32(e)+8)
y=av+k
aw=int32(*_u8(a,uint32(y)))
ax= *_i32(a,uint32(e)+12)
z=ax+k
ay=int32(*_u8(a,uint32(z)))
az=au|(aw^ay)
*_u8(a,uint32(e)+7)=uint8(az)
aA=int32(*_u8(a,uint32(e)+7))
A=1
aB=int32(*_u8(a,uint32(y+A)))
aC=int32(*_u8(a,uint32(z+A)))
aD=aA|(aB^aC)
*_u8(a,uint32(e)+7)=uint8(aD)
B=k+2
if 32!=B{k=B
goto h
}
aE=int32(*_u8(a,uint32(e)+7))
C=1
m.G0=c+512
if c==l{goto i
}
D=as-w
j:if int32(uint32(aE-C)>>31)-C|D!=0{goto k
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
c:I= *(*int32)(unsafe.Add(a,_consts[56]))
Fn7880(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
d:L= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,L,3,8838052,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e:P= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,P,1,8837572,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:D= -1
goto j
k: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7962(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,l,n,o,p,q,r,s,t,u,v,w,d,x,y int32
var z,A,b,g,B,C,e,h,i,j,f,D,E,F,G,H int32
_=F
k=m.G0
c=k-32
m.G0=c
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+16
*_i32(a,uint32(c)+8)=c+24
*_i32(a,uint32(c)+4)=c+20
*_i32(a,uint32(c))=c+28
n=Fn11538(m,l,8549570,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto d
}
r= *_i32(a,uint32(c)+20)
if r!=32{goto e
}
u= *_i32(a,uint32(c)+16)
if u!=32{goto f
}
d=Fn11440(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=32
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
y= *_i32(a,uint32(c)+28)
z= *_i32(a,uint32(c)+24)
A=m.G0
b=A-800
m.G0=b
g= -1
B=Fn36989(m,b+640,y)
a=m.M
if B!=0{f=g
goto c
}
C=Fn36989(m,b+480,z)
a=m.M
if C!=0{f=g
goto c
}
Fn36975(m,b,b+480)
a=m.M
e=b+160
Fn36971(m,e,b+640,b)
a=m.M
h=b+280
Fn36970(m,b+320,e,h)
a=m.M
i=b+200
j=b+240
Fn36970(m,b+360,i,j)
a=m.M
Fn36970(m,b+400,j,h)
a=m.M
Fn36970(m,b+440,e,i)
a=m.M
Fn36991(m,d+20,b+320)
a=m.M
f=0
c:m.G0=b+800
if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
H=0
*_u8(a,uint32(d)+52)=uint8(H)
b:m.G0=c+32
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[56]))
Fn7880(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,s,1,8837679,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,v,2,8837679,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn11415(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[70]))
F=Fn11970(m,E,8647430,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn7974(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,l,n,o,p,q,r,s,t,u,v,w,d,x,y int32
var z,A,b,g,B,C,e,h,i,j,f,D,E,F,G,H int32
_=F
k=m.G0
c=k-32
m.G0=c
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+16
*_i32(a,uint32(c)+8)=c+24
*_i32(a,uint32(c)+4)=c+20
*_i32(a,uint32(c))=c+28
n=Fn11538(m,l,8549570,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto d
}
r= *_i32(a,uint32(c)+20)
if r!=32{goto e
}
u= *_i32(a,uint32(c)+16)
if u!=32{goto f
}
d=Fn11440(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=32
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
y= *_i32(a,uint32(c)+28)
z= *_i32(a,uint32(c)+24)
A=m.G0
b=A-800
m.G0=b
g= -1
B=Fn36989(m,b+640,y)
a=m.M
if B!=0{f=g
goto c
}
C=Fn36989(m,b+480,z)
a=m.M
if C!=0{f=g
goto c
}
Fn36975(m,b,b+480)
a=m.M
e=b+160
Fn36977(m,e,b+640,b)
a=m.M
h=b+280
Fn36970(m,b+320,e,h)
a=m.M
i=b+200
j=b+240
Fn36970(m,b+360,i,j)
a=m.M
Fn36970(m,b+400,j,h)
a=m.M
Fn36970(m,b+440,e,i)
a=m.M
Fn36991(m,d+20,b+320)
a=m.M
f=0
c:m.G0=b+800
if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
H=0
*_u8(a,uint32(d)+52)=uint8(H)
b:m.G0=c+32
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[56]))
Fn7880(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:s= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,s,1,8837679,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,v,2,8837679,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn11415(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[70]))
F=Fn11970(m,E,8647430,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn8560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,s,I,h,J,i,K,L,t,j,N,k,u,O,l int32
var P,n,Q,R,v,o,S,p,w,T,x,y,z int32
var q,d,A,B,e,C,D,r,f,E,F,g,G,H int64
c=m.G0
b=c+ -64
m.G0=b
s= *_i32(a,uint32(l0)+24)
if s!=0{k=s+20
}else{q= *_i64(a,uint32(l0)+16)
if q<0{I=0
*_u8(a,uint32(b)+52)=uint8(I)
d=0-q
h=c+ -13
for{A=10
B=base.I64_div_u_s(d,A)
J=base.I32_wrap_i64(d-B*A)|48
*_u8(a,uint32(h))=uint8(J)
i=h-1
if 9<uint64(d){d=B
h=i
continue
}
break
break
}
K=45
*_u8(a,uint32(i))=uint8(K)
k=i
}else{L=0
*_u8(a,uint32(b)+52)=uint8(L)
e=q
t=c+ -12
for{j=t-1
C=10
D=base.I64_div_u_s(e,C)
N=base.I32_wrap_i64(e-D*C)|48
*_u8(a,uint32(j))=uint8(N)
if 9<uint64(e){e=D
t=j
continue
}
break
break
}
k=j
}
}
u= *_i32(a,uint32(l1)+24)
if u!=0{p=u+20
}else{r= *_i64(a,uint32(l1)+16)
if r<0{O=0
*_u8(a,uint32(b)+20)=uint8(O)
f=0-r
l=c+ -45
for{E=10
F=base.I64_div_u_s(f,E)
P=base.I32_wrap_i64(f-F*E)|48
*_u8(a,uint32(l))=uint8(P)
n=l-1
if 9<uint64(f){f=F
l=n
continue
}
break
break
}
Q=45
*_u8(a,uint32(n))=uint8(Q)
p=n
}else{R=0
*_u8(a,uint32(b)+20)=uint8(R)
g=r
v=c+ -44
for{o=v-1
G=10
H=base.I64_div_u_s(g,G)
S=base.I32_wrap_i64(g-H*G)|48
*_u8(a,uint32(o))=uint8(S)
if 9<uint64(g){g=H
v=o
continue
}
break
break
}
p=o
}
}
w=Fn14222(m,k,p)
a=m.M
T=m.ExcPending
if T!=0{return 0
}
if w==0{x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l1)+12)
z=base.B2i32(uint32(y)<uint32(x))-base.B2i32(uint32(x)<uint32(y))
}else{z=w
}
m.G0=b- -64
return z
}
func Fn8709(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,t,i,u,f,v,w,j,k,x,l,n,o,p,y int32
var q,e,z,A,B,C,D,b,r,c,E,F,G,H,d,I int32
var s,J int32
g=0
h=1
t= *_i32(a,uint32(l0)+28)
if t!=h{goto c
}
f=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto d
}
j=1
k=Fn11520(m,f,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{q=k
goto b
}
l=f
n=9
o=j
p=4
e:Fn11503(m,n,o,0,p,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:e=Fn13325(m,28086840,q)
a=m.M
if e!=0{goto f
}
*_i32(a,uint32(l1)+8)=2
return
c:i=1
Fn11502(m,i,i)
a=m.M
u=m.ExcPending
if u==0{l=g
n=h
o=g
p=0
goto e
}
a:return
d:w= *_i32(a,uint32(f))
q=w
goto b
f:z=int32(*_u8(a,uint32(e)+8))
if z==7{goto g
}
b= *_i32(a,uint32(e))
r= *_i32(a,uint32(b)+4)
if r&64!=0{goto h
}
c= *_i32(a,uint32(b)+16)
switch c{case 0:goto i
case 1:goto j
default:}
if r&128==0{goto k
}
d=Fn11462(m,(c+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(c+s))=uint8(J)
return
g:A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
C= *_i32(a,uint32(e))
Fn8710(m,C,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
h: *_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=b
return
j:F=int32(*_u8(a,uint32(b)+20))
G= *_i32(a,uint32(F<<2)+uint32(_consts[72]))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=G
return
i: *_i32(a,uint32(l1)+8)=6
E= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l1))=E
return
k:H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H+1
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
return
l:base.MemoryCopy(m,s,b+20,c)
goto m
}
func Fn8712(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,f,p,q,r,s,t,c,g,u,v,h int32
var w,x,y,z,A,d,B,C,i,D,E,F,G,H,I,J int32
var K,L,N,O,j,P,e,Q,R,S,T,U,V int32
var W,X int64
_,_,_,_,_=s,z,G,L,U
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[73]))
if o==0{goto b
}
f=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
*_i32(a,uint32(b)+8)=4
W=int64(*(*int32)(unsafe.Add(a,_consts[74])))
*_i64(a,uint32(b))=W
q= *(*int32)(unsafe.Add(a,_consts[75]))
r= *_i32(a,uint32(q)+20)
s=Fn13285(m,f,r,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b))=c
g=6
u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{goto d
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
h=262
e: *_i32(a,uint32(b)+8)=h
w= *_i32(a,uint32(l1))
x= *(*int32)(unsafe.Add(a,_consts[75]))
y= *_i32(a,uint32(x)+112)
z=Fn13285(m,w,y,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b))=d
B=int32(*_u8(a,uint32(d)+4))
if B&64!=0{goto f
}
C= *_i32(a,uint32(d))
*_i32(a,uint32(d))=C+1
i=262
g: *_i32(a,uint32(b)+8)=i
D= *_i32(a,uint32(l1))
E= *(*int32)(unsafe.Add(a,_consts[75]))
F= *_i32(a,uint32(E))
G=Fn13285(m,D,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=4
X=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
*_i64(a,uint32(b))=X
I= *_i32(a,uint32(l1))
J= *(*int32)(unsafe.Add(a,_consts[75]))
K= *_i32(a,uint32(J)+4)
L=Fn13285(m,I,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if O==0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(b)+8)=j
P= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(b)+4)=P
e= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b))=e
if j&65280!=0{goto h
}
i:R= *_i32(a,uint32(l1))
S= *(*int32)(unsafe.Add(a,_consts[75]))
T= *_i32(a,uint32(S)+124)
U=Fn13285(m,R,T,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:h=g
goto e
f:i=g
goto g
h:Q= *_i32(a,uint32(e))
*_i32(a,uint32(e))=Q+1
goto i
}
func Fn8740(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,D,l,E,c,F,n,o,G,p,d,H,I,q,e,J int32
var r,s,K,L,i,N,j,O,f,g,t,u,v,w,P,b int32
var x,Q,R,S,y,z,T,A,k,B,C int32
h=0
D= *_i32(a,uint32(l0)+28)
if D!=2{goto e
}
c=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=6{goto f
}
p= *_i32(a,uint32(c))
if p!=0{d=p
goto c
}
q=0
g:e=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J!=6{goto h
}
L= *_i32(a,uint32(e))
i=L
i:N= *_i32(a,uint32(i)+16)
j=i+20
O=Fn37997(m,j)
a=m.M
if N==O{goto j
}
f=e
g=2
a:t=16
u=f
v=g
w=9
k:Fn11503(m,w,v,0,t,u)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return
j:b= -576
l:x= *_i32(a,uint32(b)+uint32(_consts[81]))
Q=Fn37990(m,x,q+20)
a=m.M
if Q==0{goto m
}
n:y=b+12
if y!=0{b=y
goto l
}
k=0
o:if k==0{goto p
}
B=int32(*_u16(a,uint32(k)+8))
*_i32(a,uint32(l1)+8)=4
C=8
*_i64(a,uint32(l1))=base.I64_extend_i32_u((B<<(uint(C)%32)|int32(uint32(B)>>(uint(C)%32)))&65535)
return
e:l=2
Fn11502(m,l,l)
a=m.M
E=m.ExcPending
if E==0{t=h
u=h
v=h
w=1
goto k
}
b:return
c:H= *_i32(a,uint32(d)+16)
I=Fn37997(m,d+20)
a=m.M
if H==I{q=d
goto g
}
f=c
g=1
goto a
f:n=1
o=Fn11520(m,c,n)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if o==0{f=c
g=n
goto a
}
d=o
goto c
h:r=2
s=Fn11520(m,e,r)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if s!=0{i=s
goto i
}
f=e
g=r
goto a
d: *(*int32)(unsafe.Add(a,_consts[82]))=28119952
*(*int32)(unsafe.Add(a,_consts[83]))=x
z=int32(*_u16(a,uint32(b)+uint32(_consts[84])))
T= *_i32(a,uint32(b)+uint32(_consts[85]))
*(*int32)(unsafe.Add(a,_consts[86]))=T
A=8
*(*int32)(unsafe.Add(a,_consts[87]))=(z<<(uint(A)%32)|int32(uint32(z)>>(uint(A)%32)))&65535
k=28119936
goto o
m:if j==0{goto d
}
R= *_i32(a,uint32(b)+uint32(_consts[85]))
S=Fn37990(m,R,j)
a=m.M
if S==0{goto d
}
goto n
p: *_i32(a,uint32(l1)+8)=2
return
}
func Fn8990(m*base.Module,l0 int32)int32{a:=m.M
var d,A,b,B,C,l,D,c,E,n,F,G,H,I,J,K int32
var e,o,p,L,N,f,q,r,O,P,Q,R,s,t,u,g int32
var S,T,U,h,v,i,w,V,W,X,Y,Z,aa,x,j,y int32
var ab,z,ac,k int32
_,_,_,_=F,H,X,Z
d=0
A=m.G0
b=A-16
m.G0=b
B=Fn11218(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B&255!=81{goto d
}
c=Fn11470(m,1,24)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=2
F=Fn11211(m,l0,b+n,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11211(m,l0,b+4,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11211(m,l0,b+6,4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==4{goto e
}
p=d
f: *_i32(a,uint32(c))=p
L=Fn11211(m,l0,b+10,4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==4{goto g
}
r=d
h: *_i32(a,uint32(c)+4)=r
O=Fn11225(m,l0,24,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto b
}
Q=Fn11211(m,l0,b+14,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=int32(*_u16(a,uint32(b)+14))
t=8
if 2<=uint32(Q){goto i
}
u=0
j:g=u&65535
*_i32(a,uint32(c)+20)=g
if g==0{goto k
}
h=g
l:if 256<uint32(h){goto b
}
if h==0{goto m
}
v=0
i=v
w=v
n:V=Fn11218(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11218(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11218(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
x=V+1
if x<i{goto o
}
j=x
p:y=w+1
ab= *_i32(a,uint32(c)+20)
if uint32(y)<uint32(ab){i=j
w=y
goto n
}
z=j
q: *_i32(a,uint32(c)+16)=z
k=c
c:m.G0=b+16
return k
a:return 0
d:l=0
Fn10898(m,l,2,9542717,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=d
goto c
e:e= *_i32(a,uint32(b)+6)
o=8
p=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(e,o)
goto f
g:f= *_i32(a,uint32(b)+10)
q=8
r=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(f,q)
goto h
b:Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=0
goto c
i:u=s<<(uint(t)%32)|int32(uint32(s)>>(uint(t)%32))
goto j
k:S=Fn11213(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto b
}
U= *_i32(a,uint32(c)+20)
h=U
goto l
m:z=0
goto q
o:j=i
goto p
}
func Fn9010(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=d,f,h,k,n,p,r,t,v,x,z,B,D,F,H,J
_,_,_,_,_,_,_,_,_,_,_,_,_=L,O,Q,S,U,W,Y,aa,ac,ae,ai,ak,am
c=m.G0
b=c-16
m.G0=b
d=Fn10962(m,9791014,94)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn10962(m,9358159,43)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn10962(m,9783848,7)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn9004(m,9790961,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn10962(m,9718877,69)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn10962(m,9719261,41)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn10962(m,9718535,20)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn10962(m,9719078,33)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn10962(m,9719872,104)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn10962(m,9718686,30)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn10962(m,9718633,52)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn10962(m,9718490,44)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn10962(m,9718328,93)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn10962(m,9718556,52)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn10962(m,9720000,22)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn10962(m,9719977,22)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn10962(m,9719112,32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn10962(m,9719145,43)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn10962(m,9718609,23)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn10962(m,9719392,62)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn10962(m,9719521,48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn10962(m,9719303,88)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn10962(m,9719622,20)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn10962(m,9719676,31)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn10962(m,9718422,67)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn10962(m,8390579,140)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn10962(m,9720037,341)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn9004(m,9783779,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=9432964
Fn9004(m,9342196,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn10962(m,9357862,59)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn10962(m,9783856,8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn10962(m,9790986,27)
a=m.M
an=m.ExcPending
if an==0{m.G0=b+16
return
}
a:return
}
func Fn9182(m*base.Module,l0 int32){a:=m.M
var i,z,c,b,o,A,e,p,j,q,f,B,C,r,D,k int32
var s,t,E,F,G,H,I,u,J,g,K,l,L,N,d,v int32
var n,w,x,O,P,Q,R,h,S,T,y,U,V int32
i=0
z=m.G0
c=z-16
m.G0=c
b= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(b)+4)
if i<o{goto g
}
h:E= *(*int32)(unsafe.Add(a,_consts[88]))
i:F=int32(*_u8(a,uint32(b)+28))
if F==1{goto j
}
I= *_i32(a,uint32(b))
u=Fn14078(m,I,c+12,base.B2i32(E==0))
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if u<=0{l=u
goto b
}
g= *_i32(a,uint32(c)+12)
if g&127!=0{d=g
goto c
}
*_i32(a,uint32(b)+24)=g
K=1
*_u8(a,uint32(b)+28)=uint8(K)
d=g
c:if d&127!=0{n=d
goto d
}
v=int32(uint32(d)>>8)&255
*_i32(a,uint32(c)+12)=v
n=v
d: *(*int32)(unsafe.Add(a,_consts[89]))=n
w= *_i32(a,uint32(b)+16)
x= *_i32(a,uint32(b)+20)
if x!=0{goto k
}
l:if w!=0{goto m
}
e:Q= *_i32(a,uint32(b)+8)
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h= *_i32(a,uint32(b)+12)
S=int32(*_u8(a,uint32(h)+4))
if S&64!=0{goto f
}
T= *_i32(a,uint32(h))
y=T-1
*_i32(a,uint32(h))=y
if y!=0{goto f
}
Fn11415(m,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f:Fn11415(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
m.G0=c+16
return
g:A= *_i32(a,uint32(b)+8)
e=i
p=o
j=A
q=i
n:f= *_i32(a,uint32(e+j))
if f!=0{goto o
}
k=p
s=j
p:t=q+1
if t<k{e=e+4
p=k
j=s
q=t
goto n
}
goto h
o:B= *_i32(a,uint32(f))
*_i32(a,uint32(f))=B-1
Fn13501(m,f)
a=m.M
C=m.ExcPending
if C==0{r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(r+e))=0
D= *_i32(a,uint32(b)+4)
k=D
s=r
goto p
}
a:return
q:if l<=0{goto r
}
N= *_i32(a,uint32(c)+12)
d=N
goto c
b:if l== -1{goto s
}
t:goto q
j:G= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+12)=G
H= *_i32(a,uint32(b))
l=H
goto b
s:L= *(*int32)(unsafe.Add(a,_consts[90]))
if L==27{goto i
}
goto t
r:n= -1
goto d
k:Fn11415(m,x)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto l
m:Fn11415(m,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto e
goto e
}
func Fn9280(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,q,r,c,s,t,G,d,u,v,g,h,w,x int32
var y,z,A,H,I,b,i,j,B,k,J,K,L,N,C,O int32
var e,P,f,D,E,l,F int32
if l3!=0{goto c
}
F=l0
d:return F
c:if uint32(l2)<uint32(l3){goto a
}
n=int32(*_u8(a,uint32(l1)))
o=int32(*_u8(a,uint32(n)+uint32(_consts[91])))
p=base.I32_extend8_s(o)
q=int32(*_u8(a,uint32(n)+uint32(_consts[92])))
r=base.I32_extend8_s(q)
c=Fn37982(m,l0,r,l2)
a=m.M
if q!=o{goto e
}
d=0
f:if uint32(c)<uint32(d){goto g
}
u=d
h:if c!=0{goto i
}
v=d
j:if d!=0{goto k
}
g=c
l:if l3==1{goto m
}
if g==0{goto a
}
h=l0+l2-l3
if uint32(h)<uint32(g){goto a
}
w=1
x=l1+w
y=x+l3-2
z=l3-w
A=int32(*_u8(a,uint32(l1+z)))
H=int32(*_u8(a,uint32(A)+uint32(_consts[92])))
I=int32(*_u8(a,uint32(A)+uint32(_consts[91])))
b=g
i=d
j=c
n:B=int32(*_u8(a,uint32(b+z)))
if base.B2i32(B!=H)&base.B2i32(B!=I)!=0{goto b
}
if uint32(y)<=uint32(x){goto o
}
k=1
p:J=int32(*_u8(a,uint32(l1+k)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[92])))
L=int32(*_u8(a,uint32(k+b)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[92])))
if K!=N{goto b
}
C=k+1
if uint32(l1+C)<uint32(y){k=C
goto p
}
return b
a:F=0
goto d
e:if c!=0{goto q
}
s=l2
r:if l3==1{goto s
}
t=l2
t:G=Fn37982(m,l0,p,t)
a=m.M
d=G
goto f
q:s=c-l0
goto r
s:t=s
goto t
g:u=c
goto h
i:v=u
goto j
k:g=v
goto l
m:return g
b:if b==j{goto u
}
e=j
v:if b==i{goto w
}
f=i
x:if uint32(e)<uint32(f){goto y
}
D=f
z:if e!=0{goto A
}
E=f
B:if f!=0{goto C
}
l=e
D:if l==0{goto a
}
if uint32(l)<=uint32(h){b=l
i=f
j=e
goto n
}
goto a
o:return b
u:O=Fn37982(m,j+1,r,h-b)
a=m.M
e=O
goto v
w:P=Fn37982(m,i+1,p,h-b)
a=m.M
f=P
goto x
y:D=e
goto z
A:E=D
goto B
C:l=E
goto D
}
func Fn9290(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,b,c,J,i,K,L,N,t,O,u,v,P,Q,d,e int32
var f,R,j,S,T,U,w,V,x,W,X,k,g,y,h,z int32
var l,n,o,A,B,C,p,D,q,E,F,r,G,H,Y,s int32
var Z int32
I=m.G0
b=I-32
m.G0=b
c= *_i32(a,uint32(l1))
J=int32(*_u8(a,uint32(l1)+8))
if J==6{d=l1
e=c
goto b
}
*_i32(a,uint32(b)+16)=c
i= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=i
K= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=K
if i&65280!=0{goto f
}
t=i
g:if t&255==6{goto h
}
u=b+16
v=Fn11532(m,u,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v!=0{d=u
e=v
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
G=b+16
H=l2
i:Fn13803(m,G)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=H
j:if s==b{goto k
}
d:m.G0=b+32
return
b:f= *_i32(a,uint32(l2))
R=int32(*_u8(a,uint32(l2)+8))
if R==6{k=l2
g=f
goto c
}
*_i32(a,uint32(b))=f
j= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=j
S= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=S
if j&65280!=0{goto l
}
w=j
m:if w&255==6{goto n
}
x=Fn11532(m,b,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if x!=0{k=b
g=x
goto c
}
Fn11508(m,2,4,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
r=b
o:if d!=b+16{s=r
goto j
}
G=d
H=r
goto i
f:L= *_i32(a,uint32(c))
*_i32(a,uint32(c))=L+1
N=int32(*_u8(a,uint32(b)+24))
t=N
goto g
h:O= *_i32(a,uint32(b)+16)
d=b+16
e=O
goto b
a:return
c:y= *_i32(a,uint32(e)+16)
h= *_i32(a,uint32(g)+16)
if uint32(h)<=uint32(y){goto p
}
F=2
q: *_i32(a,uint32(l0)+8)=F
r=k
goto o
l:T= *_i32(a,uint32(f))
*_i32(a,uint32(f))=T+1
U=int32(*_u8(a,uint32(b)+8))
w=U
goto m
n:V= *_i32(a,uint32(b))
k=b
g=V
goto c
p:z=20
l=0
if h==l{q=l
goto e
}
n=y+e-h+z
o=g+z
A=h
r:B=int32(*_u8(a,uint32(n)))
C=int32(*_u8(a,uint32(o)))
if B==C{goto s
}
q=B-C
e:if q!=0{goto t
}
E=3
u:F=E
goto q
s:p=1
D=A-p
if D!=0{n=n+p
o=o+p
A=D
goto r
}
q=l
goto e
t:E=2
goto u
k:Fn13803(m,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
goto d
}
func Fn9319(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,B,ao,C,ap,aq,K,L,ar,q,D,as,at,N,O,au int32
var r,i,s,j,av,aw,ax,P,Q,R,ay,az,aA,k,t,l int32
var u,f,E,F,v,S,T,U,n,w,V,x,y,G,H,z int32
var g,W,aB,aC,X,A,b,c,d,o,Y,Z,aa,aD,h,ab int32
var ac,ad,ae,af,I,ag,ah,e,aE,p,aF,aG,aH,aI,aJ,ai int32
var aj,ak,al,am,an,aK int32
J=0
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto j
}
C=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==6{goto k
}
K=1
L=Fn11520(m,C,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if L==0{ai=C
aj=K
goto e
}
q=L
l:D=l0- -64
as=int32(*_u8(a,uint32(l0)+72))
if as==6{goto m
}
N=2
O=Fn11520(m,D,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if O==0{ai=D
aj=N
goto e
}
r=O
n:i= *_i32(a,uint32(q)+16)
s= *_i32(a,uint32(r)+16)
if i==0-s{goto o
}
P=20
Q=q+P
R=r+P
ay=m.G0
az=m.G4
if ay-az<65536{goto p
}
aA=m.G0
m.G0=aA-32
if i==0{goto q
}
k=Q
t=i
l=R
u=s
f=0
E=Q+i
F=R+s
r:if u==0{goto s
}
v=0
S=v
T=v
U=v
n=k
w=t
V=v
t:x=S
y=l
G=T
H=U
z=V
u:if uint32(E)<=uint32(n){b=x
c=G
d=H
o=z
goto f
}
g=0
v:W=g+y
if uint32(F)<=uint32(W){A=g
goto g
}
aB=int32(*_u8(a,uint32(g+n)))
aC=int32(*_u8(a,uint32(W)))
if aB!=aC{A=g
goto g
}
X=g+1
if w!=X{g=X
goto v
}
A=w
g:if uint32(A)<=uint32(x){b=x
c=G
d=H
o=z
goto f
}
b=A
c=n-k
d=y-l
o=z+1
f:Y=y+1
if uint32(Y)<uint32(F){x=b
y=Y
G=c
H=d
z=o
goto u
}
Z=1
aa=n+Z
if uint32(aa)<uint32(E){S=b
T=c
U=d
n=aa
w=w-Z
V=o
goto t
}
if b!=0{goto w
}
ah=f
x:e=ah
b:aE=m.G0
m.G0=aE+32
if uint32(B)<3{goto c
}
p= *_i32(a,uint32(l0)+80)
aF= *_i32(a,uint32(p)+24)
if aF!=0{goto y
}
Fn13804(m,p+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(r)+16)
aJ= *_i32(a,uint32(q)+16)
*_i32(a,uint32(p)+16)=5
*_f64(a,uint32(p)+8)=base.F64_div(base.F64_mul(base.F64_convert_i32_u(e),float64(200)),base.F64_convert_i32_u(aI+aJ))
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
return
h:Fn11503(m,ak,am,0,an,al)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
return
j:Fn11502(m,2,3)
a=m.M
ao=m.ExcPending
if ao==0{ak=1
al=J
am=J
an=0
goto h
}
a:return
e:ak=9
al=ai
am=aj
an=4
goto h
k:aq= *_i32(a,uint32(C))
q=aq
goto l
m:at= *_i32(a,uint32(D))
r=at
goto n
o:if uint32(B)<3{goto i
}
j= *_i32(a,uint32(l0)+80)
av= *_i32(a,uint32(j)+24)
if av!=0{goto z
}
Fn13804(m,j+8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(j)+16)=5
*_i64(a,uint32(j)+8)=0
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
return
z:Fn11617(m,j,float64(0))
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto i
p:base.Wasm_trap_unreachable()
for{}
q:e=0
goto b
s:e=f
goto b
w:if c==0{h=b
goto d
}
if d==0{h=b
goto d
}
if uint32(o)<2{h=b
goto d
}
aD=Fn9320(m,k,c,l,d)
a=m.M
h=aD+b
d:ab=b+c
if uint32(t)<=uint32(ab){goto A
}
ac=b+d
if uint32(u)<=uint32(ac){goto B
}
ad=l+d+b
ae=u-ac
af=k+c+b
I=t-ab
ag=h+f
if I!=0{k=af
t=I
l=ad
u=ae
f=ag
E=af+I
F=ad+ae
goto r
}
ah=ag
goto x
A:e=h+f
goto b
B:e=h+f
goto b
y:Fn11617(m,p,base.F64_div(base.F64_mul(base.F64_convert_i32_u(e),float64(200)),base.F64_convert_i32_u(i+s)))
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto c
goto c
}
func Fn10023(m*base.Module,l0 int32){a:=m.M
var j,g,w,d,x,y,k,c,b,z,n,A,e,B,C,l int32
var o,p,D,q,r,h,E,s,F,G,t,H,I,f,u,v int32
var i,J,K int32
_,_=G,H
j=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
g=Fn38022(m,j)
a=m.M
if g==0{goto a
}
w=int32(*_u8(a,uint32(g-4)))
if w&3==0{goto a
}
if j==0{goto a
}
base.MemoryFill(m,g,int32(0),j)
a:d= *(*int32)(unsafe.Add(a,_consts[93]))
Fn10024(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[94]))
k= *_i32(a,uint32(y)+4)
c= *(*int32)(unsafe.Add(a,_consts[95]))
b= *_i32(a,uint32(c)+4)
if uint32(k)<uint32(b){goto f
}
n=k+32
*_i32(a,uint32(c)+4)=n
A= *_i32(a,uint32(c)+8)
e=Fn38025(m,A,n<<2)
a=m.M
*_i32(a,uint32(c)+8)=e
B= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(b)<uint32(B){goto g
}
h:q= *_i32(a,uint32(c)+4)
if uint32(q)<=uint32(b){h=e
goto b
}
r=(q-b)<<2
if r==0{h=e
goto b
}
base.MemoryFill(m,e+b<<2,int32(0),r)
h=e
b: *_i32(a,uint32(h+k<<2))=g
E= *(*int32)(unsafe.Add(a,_consts[94]))
s= *_i32(a,uint32(E)+4)
if d==0{goto d
}
if uint32(d)<=uint32(s){goto d
}
F= *(*int32)(unsafe.Add(a,_consts[96]))
i=F
c:J= *(*int32)(unsafe.Add(a,_consts[94]))
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(i+K<<2))= -1
return
e:return
f:z= *_i32(a,uint32(c)+8)
h=z
goto b
g:C= *(*int32)(unsafe.Add(a,_consts[96]))
l=C+b<<2
o=b
i: *_i32(a,uint32(l))= -1
p=o+1
D= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(p)<uint32(D){l=l+4
o=p
goto i
}
goto h
d:G=28081968
t=s+32
*(*int32)(unsafe.Add(a,_consts[93]))=t
H=28081972
I= *(*int32)(unsafe.Add(a,_consts[96]))
f=Fn38025(m,I,t<<2)
a=m.M
*(*int32)(unsafe.Add(a,_consts[96]))=f
u= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(u)<=uint32(d){i=f
goto c
}
v=(u-d)<<2
if v==0{i=f
goto c
}
base.MemoryFill(m,f+d<<2,int32(255),v)
i=f
goto c
}
func Fn10702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,w,b,l,x,f,y,z,A,B,n,C,D,E,c int32
var F,o,G,H,g,h,I,p,J,K,L,q,N,O,P,i int32
var e,r,Q,R,S,T,U,V,s,j,t,k,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,d int32
_=Z
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
b=w-16
m.G0=b
l= *_i32(a,uint32(l0)+8)
x=int32(*_u8(a,uint32(l)+4))
if x==1{goto e
}
af= *_i32(a,uint32(l1))
ag= *_i32(a,uint32(af)+112)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,l4,l5)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=ah
b:m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
e:f= *_i32(a,uint32(l)+20)
if f==0{i=l2
e=l3
goto c
}
y= *_i32(a,uint32(f)+24)
z=m.T0[y].(func(*base.Module,int32)int32)(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if uint32(z)<uint32(l3){goto f
}
c=l3
g:if c!=0{goto h
}
g=l2
h=l3
i:I= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(I)+20)
J= *_i32(a,uint32(p)+16)
K=m.T0[J].(func(*base.Module,int32)int32)(m,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{i=g
e=h
goto c
}
q= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(q)+20)
O= *_i32(a,uint32(N)+28)
m.T0[O].(func(*base.Module,int32))(m,q+20)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=g
e=h
c:if e==0{goto j
}
r=1
Q= *_i32(a,uint32(l1))
R= *_i32(a,uint32(Q)+112)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b+12,4,l4,l5)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==1{d=r
goto b
}
U=int32(*_u16(a,uint32(b)+12))
V=int32(*_u8(a,uint32(b)+14))
s=U|V<<16
j= *_i32(a,uint32(l0)+8)
t=int32(*_u8(a,uint32(j)+25))
k=int32(*_u8(a,uint32(b)+15))
if t!=k{goto k
}
X=k+1
*_u8(a,uint32(j)+25)=uint8(X)
Y= *_i32(a,uint32(j)+60)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,s,l4,l5)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(ab)+56)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,i,e,l4,l5)
a=m.M
ae=m.ExcPending
if ae==0{d=ad
goto b
}
a:return 0
f:B= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(B)+20)
C= *_i32(a,uint32(n)+24)
D=m.T0[C].(func(*base.Module,int32)int32)(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
goto g
h:F= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(F)+20)
G= *_i32(a,uint32(o)+20)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,o,c,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=l2+c
h=l3-c
goto i
j:d=0
goto b
k: *_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=t
Fn13870(m,2,8439238,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=r
goto b
}
func Fn10877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,w,b,k,l,x,n,y,h,o,z,A,p,d,i,B int32
var q,c,C,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var r,s,t,e,R,S,T,U,V,W,u,v,X,j,f int32
_,_=D,G
g=0
w=m.G0
b=w-4112
m.G0=b
k=int32(*_u8(a,uint32(l0)))
if k==g{f=g
goto c
}
l=Fn37997(m,l0)
a=m.M
if k==47{goto g
}
if l2!=0{goto h
}
y= *(*int32)(unsafe.Add(a,_consts[99]))
h= *(*int32)(unsafe.Add(a,_consts[100]))
if b==0{goto i
}
z=Fn37997(m,h)
a=m.M
if 4096<uint32(z+1){goto j
}
A=Fn37991(m,b,h)
a=m.M
p=A
k:d=p
d:if d!=0{goto e
}
if l0==y{goto e
}
i=Fn14064(m,l0,67108864,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i!= -1{goto l
}
H=0
*_u8(a,uint32(b))=uint8(H)
b:J=Fn11471(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[97]))=J
L=Fn37997(m,b)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[98]))=L
N=Fn13812(m,b+4104,l0,l4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto m
}
if l1!=0{goto n
}
S= *_i32(a,uint32(b)+uint32(_consts[97]))
T= *_i32(a,uint32(b)+uint32(_consts[98]))
U=Fn11472(m,S,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+uint32(_consts[97]))
u=W
v=U
o:Fn11415(m,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=v
f:f=j
c:m.G0=b+4112
return f
g:x=0
*_u8(a,uint32(b))=uint8(x)
goto b
h:if 4095<uint32(l3){f=g
goto c
}
n=l3+1
if n==0{goto b
}
base.MemoryCopy(m,b,l2,n)
goto b
e:if d!=0{goto b
}
I=0
*_u8(a,uint32(b))=uint8(I)
goto b
i:o=Fn37993(m,h)
a=m.M
if o!=0{p=o
goto k
}
*(*int32)(unsafe.Add(a,_consts[90]))=48
d=0
goto d
j: *(*int32)(unsafe.Add(a,_consts[90]))=68
d=0
goto d
a:return 0
l:q=4095
if uint32(q)<=uint32(l){goto p
}
c=l
q:if l1!=0{goto r
}
E=Fn11472(m,l0,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn14042(m,i)
a=m.M
j=E
goto f
p:c=q
goto q
r:if c!=0{goto s
}
t:C=0
*_u8(a,uint32(l1+c))=uint8(C)
D=Fn14042(m,i)
a=m.M
j=l1
goto f
s:base.MemoryCopy(m,l1,l0,c)
goto t
m:P= *_i32(a,uint32(b)+uint32(_consts[97]))
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=0
goto c
n:r= *_i32(a,uint32(b)+uint32(_consts[97]))
s=4095
t= *_i32(a,uint32(b)+uint32(_consts[98]))
if uint32(s)<=uint32(t){goto u
}
e=t
v:if e!=0{goto w
}
x:R=0
*_u8(a,uint32(l1+e))=uint8(R)
u=r
v=l1
goto o
u:e=s
goto v
w:base.MemoryCopy(m,l1,r,e)
goto x
}
func Fn11068(m*base.Module){a:=m.M
var l,n,o,b,p,e,q,r,s,t,f,g,d,u,v,h int32
var w,x,y,z,A,B,C,i,D,j,E,F,G,H,I int32
var c,k,J,K,L int64
_,_,_=v,B,H
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
b=o-16416
m.G0=b
p=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if p&1!=0{goto g
}
e=320
h:c= *_i64(a,uint32(e)+uint32(_consts[102]))
if c<=0{goto c
}
k= *(*int64)(unsafe.Add(a,_consts[103]))
if k<=c{goto c
}
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=k
Fn10898(m,0,2,8583195,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d:m.G0=b+16416
return
f:base.Wasm_trap_unreachable()
for{}
c:r= *(*int32)(unsafe.Add(a,_consts[104]))
s=Fn11156(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[105]))=s
f= *(*int32)(unsafe.Add(a,_consts[106]))
if f==0{goto d
}
g=f
i:d=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b+32,16384)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto j
}
E=1
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(E)
if c<=0{goto b
}
L= *(*int64)(unsafe.Add(a,_consts[108]))
if L<=c{goto b
}
k: *_i64(a,uint32(b)+16)=c
Fn10898(m,0,2,8583020,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G= *(*int32)(unsafe.Add(a,_consts[105]))
H=Fn11225(m,G,0,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
g:e=480
goto h
a:return
j:v=28087264
J= *(*int64)(unsafe.Add(a,_consts[108]))
*(*int64)(unsafe.Add(a,_consts[108]))=J+base.I64_extend_i32_u(d)
h=base.B2i32(16383<uint32(d))
if h==0{goto l
}
m:x= *(*int32)(unsafe.Add(a,_consts[105]))
y=Fn11217(m,x,b+32,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=d{goto n
}
if 0<c{goto o
}
e:if h==0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[106]))
if j!=0{g=j
goto i
}
goto b
l:w=1
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(w)
goto m
n:A= *(*int32)(unsafe.Add(a,_consts[105]))
B=Fn11227(m,A,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=0
Fn10898(m,i,2,9072859,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
o:K= *(*int64)(unsafe.Add(a,_consts[108]))
if c<K{goto k
}
goto e
goto e
}
func Fn11092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,C,b,q,e,i,D,E,r,F,s,t,G,H,j,I int32
var u,v,J,g,K,L,w,k,l,n,N,h,O,P,o,x int32
var p,y,z,c,d int32
var A,B,Q,R int64
f=0
C=m.G0
b=C-65552
m.G0=b
if l2==f{goto g
}
q=f
e=f
i=l2
h:D= *_i32(a,uint32(l0)+4)
if D!=2{goto b
}
E=int32(*_u8(a,uint32(l0)+24))
if E&1==0{goto b
}
A= *_i64(a,uint32(l0)+8)
if A== -1{goto i
}
B=1000
Q= *_i64(a,uint32(l0)+16)
R=base.I64_div_s(Q,B)
r=base.I32_wrap_i64(A*B+R)
d:F= *_i32(a,uint32(l0))
s=1
*_i32(a,uint32(b)+uint32(_consts[109]))=s
*_i32(a,uint32(b)+uint32(_consts[110]))=F
t=Fn14047(m,b+65544,s,r)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H=int32(*_i16(a,uint32(b)+uint32(_consts[111])))
if 0<t{goto j
}
j=t
k:if j!= -1{goto l
}
I= *(*int32)(unsafe.Add(a,_consts[90]))
if I==27{goto d
}
l:if j==0{goto m
}
if 0<=j{goto b
}
c= -1
d=e
a: *_i32(a,uint32(l3))=d
m.G0=b+65552
return c
g:c=f
d=f
goto a
n:c=p
d=o
goto a
b:u=65536
if uint32(u)<=uint32(i){goto o
}
v=i
e:J= *_i32(a,uint32(l0))
g=Fn14034(m,J,b,v)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
if g<0{goto p
}
q:w= -1
if g<0{c=w
d=e
goto a
}
if g==0{goto r
}
k=b
l=e
n=g
f:N= *_i32(a,uint32(l1))
h=Fn14037(m,N,k,n)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if h<0{goto s
}
t:if h<=0{c=w
d=l
goto a
}
o=h+l
x=n-h
if x!=0{k=h+k
l=o
n=x
goto f
}
p=0
if l2!= -1{goto u
}
y=p
v:z=i-y
if z!=0{q=p
e=o
i=z
goto h
}
goto n
i:r= -1
goto d
c:return 0
j:j=H
goto k
m:c=q
d=e
goto a
o:v=u
goto e
p:L= *(*int32)(unsafe.Add(a,_consts[90]))
if L==27{goto e
}
goto q
r:c=0
d=e
goto a
s:P= *(*int32)(unsafe.Add(a,_consts[90]))
if P==27{goto f
}
goto t
u:y=g
goto v
}
func Fn11221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,f,h,b,t,g,x,U,V,k,l,n,o,i,y int32
var W,X,c,z,d,A,B,Y,C,D,Z,aa,E,F,e,G int32
var u,v,H,I,J,ab,ac,K,L,N,ad,ae,af,ag,j,p int32
var q,ah,O int32
var ai,P,w,aj,Q,ak,R,al,am,S,T,an int64
_=aa
r=0
if l1==r{goto g
}
if l2==0{return 0
}
g:ai= *_i64(a,uint32(l0)+136)
s=l2
P=ai
f=r
h=l1
b=l1
t=r
h:g=s-1
w=P
i:aj= *_i64(a,uint32(l0)+144)
x=base.I32_wrap_i64(aj-w)
if x!=0{goto j
}
ab=int32(*_u8(a,uint32(l0)+80))
if ab&8!=0{j=f
p=h
q=b
goto a
}
if l1==0{goto k
}
K= *_i32(a,uint32(l0)+152)
if uint32(g)<uint32(K){goto l
}
L=K
m:N=L
n:ad=Fn11209(m,l0,N)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad!= -1{goto d
}
af=int32(*_u8(a,uint32(l0)+81))
if af&2==0{goto d
}
if l1!=0{O=0
goto e
}
Fn11415(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
return 0
e:return O
o:if j==0{goto p
}
ah=0
*_u8(a,uint32(p))=uint8(ah)
if l3!=0{goto q
}
r:O=q
goto e
a:goto o
j:U= *_i32(a,uint32(l0)+128)
V= *_i32(a,uint32(l0)+128)
Q= *_i64(a,uint32(l0)+136)
k=V+base.I32_wrap_i64(Q)
ak= *_i64(a,uint32(l0)+144)
l=base.I32_wrap_i64(ak-Q)
n= *_i32(a,uint32(l0)+100)
if n&4!=0{goto s
}
if n&8!=0{goto t
}
X=Fn37982(m,k,10,l)
a=m.M
c=X
b:z=U+base.I32_wrap_i64(w)
if c!=0{goto u
}
d=x
v:A=0
B=base.B2i32(c!=A)
if l1==A{goto w
}
aa=base.B2i32(uint32(d)<uint32(g))
if uint32(d)<uint32(g){goto x
}
E=g
y:if uint32(d)<uint32(g){goto z
}
F=1
A:e=E
G=F
u=h
v=b
H=t
B:if e!=0{goto C
}
D:R=base.I64_extend_i32_u(e)
al= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=R+al
am= *_i64(a,uint32(l0)+136)
S=am+R
*_i64(a,uint32(l0)+136)=S
I=e+f
J=e+u
if G==0{s=s-e
P=S
f=I
h=J
b=v
t=H
goto h
}
j=I
p=J
q=v
goto a
s:o=Fn37982(m,k,13,l)
a=m.M
i=Fn37982(m,k,10,l)
a=m.M
if o==0{goto f
}
if i==o+1{goto f
}
if uint32(i)<uint32(o){goto E
}
y=0
F:if y==0{*_i32(a,uint32(l0)+100)=n&-13|8
c=o
goto b
}
G: *_i32(a,uint32(l0)+100)=n& -5
c=i
goto b
f:if i!=0{goto G
}
c=0
goto b
E:y=i
goto F
t:W=Fn37982(m,k,13,l)
a=m.M
c=W
goto b
u:d=c-z+1
goto v
w:Y= *(*int32)(unsafe.Add(a,_consts[112]))
if Y!=0{j=f
p=h
q=b
goto a
}
C=d+t+1
D=Fn11463(m,b,C)
a=m.M
Z=m.ExcPending
if Z==0{e=d
G=B
u=D+f
v=D
H=C
goto B
}
c:return 0
x:E=d
goto y
z:F=B
goto A
C:base.MemoryCopy(m,u,z,e)
goto D
d:T= *_i64(a,uint32(l0)+136)
an= *_i64(a,uint32(l0)+144)
if T!=an{w=T
goto i
}
j=f
p=h
q=b
goto a
k:ac= *_i32(a,uint32(l0)+152)
N=ac
goto n
l:L=g
goto m
p:return 0
q: *_i32(a,uint32(l3))=j
goto r
}
func Fn11276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,b,h,o,p,d,e,q,i,r,c,s,t,u,v,w int32
var x,y,j,z,g,A,B,C,D,E,k,F,G,l,H,f int32
n=m.G0
b=n-80
m.G0=b
h= *_i32(a,uint32(l0)+4)
Fn11274(m,h,l4,b+16)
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
i=e+20
if d!=0{goto e
}
f:r=0
*_u8(a,uint32(d+i))=uint8(r)
*_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l2)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
c=Fn11437(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=0
*_u8(a,uint32(c)+28)=uint8(t)
*_i64(a,uint32(c)+20)=8386112020011577973
*_i32(a,uint32(c)+16)=8
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
u= *_i32(a,uint32(b)+16)
v=Fn12025(m,u,c,b- -64,2,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{goto c
}
y= *_i32(a,uint32(c))
j=y-1
*_i32(a,uint32(c))=j
if j!=0{goto c
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:g= -1
Fn13803(m,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13803(m,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if v== -1{goto g
}
k=int32(*_u8(a,uint32(b)+72))
if k!=7{goto h
}
F= *_i32(a,uint32(b)+64)
Fn11268(m,F,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=0
i:Fn13803(m,b- -64)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=l
b:m.G0=b+80
return f
a:return 0
d:f= -1
goto b
e:base.MemoryCopy(m,i,l1,d)
goto f
g:C= *_i32(a,uint32(h)+12)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b))=D+20
Fn11192(m,l0,l4,8,2,1,39,9602173,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=g
goto b
h:if k!=0{l=g
goto i
}
f=g
goto b
}
func Fn11281(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,g,n,o,d,e,p,h,q,c,r,s,t,u,v int32
var w,x,y,z,i,A,B,C,D,E,F,j,f,G,k int32
l=m.G0
b=l-80
m.G0=b
g= *_i32(a,uint32(l0)+4)
Fn11274(m,g,l3,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(b)+24))
if o==0{goto d
}
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if d!=0{goto e
}
f:q=0
*_u8(a,uint32(d+h))=uint8(q)
*_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l2)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
c=Fn11437(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
s=0
*_u8(a,uint32(c)+25)=uint8(s)
t= *(*int32)(unsafe.Add(a,_consts[113]))
*_i32(a,uint32(c)+20)=t
u=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
*_u8(a,uint32(c)+24)=uint8(u)
v= *_i32(a,uint32(b)+16)
w=Fn12025(m,v,c,b- -64,2,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{goto b
}
z= *_i32(a,uint32(c))
i=z-1
*_i32(a,uint32(c))=i
if i!=0{goto b
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:Fn13803(m,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13803(m,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if w== -1{goto g
}
j=int32(*_u8(a,uint32(b)+72))
if j&254!=2{f=0
goto c
}
f=base.B2i32(j==3)
c:Fn13803(m,b- -64)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=f
h:m.G0=b+80
return k
a:return 0
d:k=0
goto h
e:base.MemoryCopy(m,h,l1,d)
goto f
g:D= *_i32(a,uint32(g)+12)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b))=E+20
Fn11192(m,l0,l3,8,2,1,39,9602206,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=0
goto c
}
func Fn11408(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cG,r,cH,cI,aL,b,q,cJ,D,aM,i,cK,cL,cM,E,cN int32
var F,aN,cO,aO,cP,cQ,cR,cS,t,G,aP,aQ,u,aR,aS,cT int32
var cU,cV,cW,ag,aT,aU,cX,cY,aV,aW,cZ,aX,e,c0,c1,aY int32
var c2,aZ,c3,ah,c4,a0,c5,a1,ai,a2,c6,c7,a3,c8,a4,a5 int32
var a6,a7,aj,H,c9,da,a8,db,dc,I,a9,dd,ba,de,df,J int32
var bb,bc,K,bd,v,dg,be,bf,dh,ak,bg,bh,di,bi,dj,dk int32
var L,N,bj,O,P,bk,dl,bl,dm,bm,al,am,an,bn,bo,dn int32
var bp,s,bq,br,bs,Q,R,bt,do,dp,dq,ao,ap,j,dr,S int32
var bu,k,ds,dt,du,T,dv,U,bv,dw,bw,dx,dy,dz,dA,w int32
var V,bx,by,x,bz,bA,dB,dC,dD,dE,aq,bB,bC,dF,dG,bD int32
var bE,dH,bF,f,dI,dJ,bG,dK,bH,dL,ar,dM,bI,dN,bJ,dO int32
var bK,dP,as,l,dQ,W,bL,n,dR,dS,dT,X,dU,Y,bM,dV int32
var bN,dW,dX,dY,dZ,y,Z,bO,bP,z,bQ,bR,d0,d1,d2,d3 int32
var at,bS,bT,d4,d5,bU,bV,d6,bW,g,d7,d8,bX,d9,bY,ea int32
var au,eb,bZ,ec,b0,ed,b1,ee,av,o,ef,aa,b2,p,eg,eh int32
var ei,ab,ej,ac,b3,ek,b4,el,em,en,eo,A,ad,b5,b6,B int32
var b7,b8,ep,eq,er,es,aw,b9,ca,et,eu,cb,cc,ev,cd,h int32
var ew,ex,ce,ey,cf,ez,ax,eA,cg,eB,ch,eC,ci,eD,eE,ay int32
var eF,c,cj,eG,eH,ck,az,eI,eJ,eK,eL,cl,cm,eM,eN,cn int32
var eO,eP,aA,aB,co,aC,eQ,d,eR,aD,cp,eS,eT,cq,eU,cr int32
var eV,eW,aE,aF,cs,eX,ae,ct,C,aG,eY,aH,eZ,cu,e0,cv int32
var cw,cx,aI,cy,e1,af,cz,cA,cB,cC,aJ,e2,cD,cE,aK,e3 int32
var cF int32
cG= *_i32(a,uint32(l1)+8)
r=cG+l2*56
cH= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=cH&2147483647
cI= *_i32(a,uint32(l1)+32)
aL= *_i32(a,uint32(cI+l2<<2))
if aL!=0{goto q
}
r:s= *_i32(a,uint32(r)+8)
bq= *_i32(a,uint32(r)+12)
if uint32(s)<uint32(s+bq){goto s
}
t:aC=0
eQ= *_i32(a,uint32(l1)+8)
d=eQ+l2*56
eR= *_i32(a,uint32(d)+16)
if eR!=0{goto u
}
v:cr= *_i32(a,uint32(d)+20)
if cr!=0{goto w
}
x: *_i64(a,uint32(d)+16)=0
cA= *_i32(a,uint32(d)+28)
if cA<0{goto a
}
cB= *_i32(a,uint32(l1)+8)
cC=cB+cA*56
aJ= *_i32(a,uint32(cC)+40)
if l2==aJ{goto y
}
if aJ<0{goto a
}
cD=aJ
z:cE=cB+cD*56
aK= *_i32(a,uint32(cE)+44)
if aK<0{goto a
}
if l2!=aK{cD=aK
goto z
}
e3= *_i32(a,uint32(d)+44)
*_i32(a,uint32(cE)+44)=e3
a:cF= -1
*_i32(a,uint32(d)+44)=cF
*_i64(a,uint32(d)+36)= -1
*_i32(a,uint32(d)+28)=cF
return
q:b=aL
A:q= *_i32(a,uint32(b)+60)
cJ= *_i32(a,uint32(l1)+40)
D=cJ+q<<5
aM= *_i32(a,uint32(D)+20)
if aM==0{goto d
}
i=aM
B:cK= *_i32(a,uint32(i)+4)
if cK<0{goto C
}
cR= *_i32(a,uint32(i)+72)
cS= *_i32(a,uint32(cR))
t=1
G=cS
e:aP= *_i32(a,uint32(i)+80)
aQ=0
if t!=1{goto D
}
aT=aQ
E:aU=aT<<2
cX= *_i32(a,uint32(aP+aU))
if cX!=q{goto f
}
cY= *_i32(a,uint32(i)+72)
*_i32(a,uint32(cY+aU))=0
f:if G!=0{i=G
goto B
}
d:aV=0
*_i32(a,uint32(D)+20)=aV
aW= *_i32(a,uint32(D)+12)
if aV<=aW{goto F
}
G: *_i32(a,uint32(D)+12)= -1
ai=0
a2= *_i32(a,uint32(l1)+40)
c6= *_i32(a,uint32(b)+60)
c7= *_i32(a,uint32(b)+4)
a3=base.B2i32(ai<=c7)
if a3==ai{goto H
}
a6=1
I:a7= *_i32(a,uint32(b)+80)
aj=ai
J:H= *_i32(a,uint32(a7+aj<<2))
if a3==0{goto K
}
db= *_i32(a,uint32(b)+72)
dc= *_i32(a,uint32(db))
J=dc
b:bb=a2+H<<5
bc=bb+20
K= *_i32(a,uint32(bb)+20)
bd=base.B2i32(K==0)
if K==0{O=bc
P=bd
goto c
}
if b==K{O=bc
P=bd
goto c
}
v=K
L:dg= *_i32(a,uint32(v)+4)
if dg<0{goto M
}
dk= *_i32(a,uint32(v)+72)
L=dk
N:N= *_i32(a,uint32(L))
bj=base.B2i32(N==0)
if N==0{O=L
P=bj
goto c
}
if b!=N{v=N
goto L
}
O=L
P=bj
c:if P==0{goto O
}
P:bk=aj+1
if bk!=a6{aj=bk
goto J
}
dl= *_i32(a,uint32(b)+64)
bl=dl
Q:dm= *_i32(a,uint32(l1)+32)
bm=dm+bl<<2
al= *_i32(a,uint32(bm))
if b!=al{goto R
}
bn=al
bo=bm
S:dn= *_i32(a,uint32(bn))
*_i32(a,uint32(bo))=dn
*_i32(a,uint32(b)+60)= -1
*_i32(a,uint32(a2+c6<<5)+16)=0
bp= *_i32(a,uint32(b))
if bp!=0{b=bp
goto A
}
goto r
C:cL= *_i32(a,uint32(l1)+8)
cM= *_i32(a,uint32(i)+64)
E= *_i32(a,uint32(cL+cM*56)+20)
if E==0{goto d
}
cN= *_i32(a,uint32(i)+80)
F=0
aN=E
T:cO= *_i32(a,uint32(F+cN))
if cO==q{goto U
}
aO=aN-1
if aO!=0{F=F+4
aN=aO
goto T
}
t=E
G=0
goto e
U:cP= *_i32(a,uint32(i)+72)
cQ= *_i32(a,uint32(cP+F))
t=E
G=cQ
goto e
D:u=0
aR=aQ
V:aS=u+aP
cT= *_i32(a,uint32(aS))
if q==cT{goto W
}
X:cV= *_i32(a,uint32(aS+4))
if q==cV{goto Y
}
Z:ag=aR+2
if t&-2!=ag{u=u+8
aR=ag
goto V
}
if t&1==0{goto f
}
aT=ag
goto E
W:cU= *_i32(a,uint32(i)+72)
*_i32(a,uint32(cU+u))=0
goto X
Y:cW= *_i32(a,uint32(i)+72)
*_i32(a,uint32(cW+u+4))=0
goto Z
F:cZ= *_i32(a,uint32(l1)+36)
aX=aW
aa:e=cZ+aX*36
c0= *_i32(a,uint32(e))
if q!=c0{goto ab
}
aZ= -1
*_i32(a,uint32(e))=aZ
c3= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=aZ
ah=c3
ac:c4= *_i32(a,uint32(e)+4)
if q==c4{goto ad
}
ae:c5= *_i32(a,uint32(e)+8)
if q==c5{goto af
}
ag:if 0<=ah{aX=ah
goto aa
}
goto G
ab:c1= *_i32(a,uint32(e)+4)
if c1==q{goto ah
}
aY=32
ai:c2= *_i32(a,uint32(e+aY))
ah=c2
goto ac
ah:aY=28
goto ai
ad:a0= -1
*_i32(a,uint32(e)+28)=a0
*_i32(a,uint32(e)+4)=a0
goto ae
af:a1= -1
*_i32(a,uint32(e)+32)=a1
*_i32(a,uint32(e)+8)=a1
goto ag
H:c8= *_i32(a,uint32(l1)+8)
a4= *_i32(a,uint32(b)+64)
a5= *_i32(a,uint32(c8+a4*56)+20)
if a5==0{bl=a4
goto Q
}
a6=a5
goto I
aj:I=0
a9=a8
ak:dd= *_i32(a,uint32(I+a7))
if dd==H{goto al
}
ba=a9-1
if ba!=0{I=I+4
a9=ba
goto ak
}
J=0
goto b
K:c9= *_i32(a,uint32(l1)+8)
da= *_i32(a,uint32(b)+64)
a8= *_i32(a,uint32(c9+da*56)+20)
if a8!=0{goto aj
}
J=0
goto b
al:de= *_i32(a,uint32(b)+72)
df= *_i32(a,uint32(de+I))
J=df
goto b
M:be=0
bf= *_i32(a,uint32(v)+80)
dh= *_i32(a,uint32(bf))
if H!=dh{goto am
}
bi=be
an:dj= *_i32(a,uint32(v)+72)
L=dj+bi<<2
goto N
am:ak=bf+4
bg=be
ao:bh=bg+1
di= *_i32(a,uint32(ak))
if H!=di{ak=ak+4
bg=bh
goto ao
}
bi=bh
goto an
O: *_i32(a,uint32(O))=J
goto P
R:am=al
ap:an= *_i32(a,uint32(am))
if an!=b{am=an
goto ap
}
bn=an
bo=am
goto S
s:br=s
bs=bq
Q=s*28
R=s*36
bt=s
aq:do= *_i32(a,uint32(l0)+68)
dp=int32(*_u8(a,uint32(do+Q+24)))
if dp!=0{goto ar
}
aA=br
aB=bs
as:co=bt+1
if uint32(co)<uint32(aA+aB){br=aA
bs=aB
Q=Q+28
R=R+36
bt=co
goto aq
}
goto t
ar:dq= *_i32(a,uint32(l1)+36)
ao=dq+R
ap=ao+12
j= *_i32(a,uint32(ap))
if 0<=j{goto at
}
au:as=ao+16
l= *_i32(a,uint32(as))
if 0<=l{goto av
}
aw:av=ao+20
o= *_i32(a,uint32(av))
if 0<=o{goto ax
}
ay:eE= *_i32(a,uint32(l0)+68)
ay=eE+Q
eF= *_i32(a,uint32(l1)+36)
c=eF+R
cj= *_i32(a,uint32(c)+8)
if 0<=cj{goto az
}
aA:az= *_i32(a,uint32(c))
if 0<=az{goto aB
}
aC:cm= *_i32(a,uint32(c)+4)
if 0<=cm{goto aD
}
aE: *_i32(a,uint32(ay)+4)= -1
*_i32(a,uint32(ay)+24)=0
*_i64(a,uint32(ay)+8)= -1
eO= *_i32(a,uint32(r)+12)
eP= *_i32(a,uint32(r)+8)
aA=eP
aB=eO
goto as
at:dr= *_i32(a,uint32(l1)+40)
S=dr+j<<5
bu= *_i32(a,uint32(S)+20)
if bu==0{goto g
}
k=bu
aF:ds= *_i32(a,uint32(k)+4)
if ds<0{goto aG
}
dz= *_i32(a,uint32(k)+72)
dA= *_i32(a,uint32(dz))
w=1
V=dA
h:bx= *_i32(a,uint32(k)+80)
by=0
if w!=1{goto aH
}
bB=by
aI:bC=bB<<2
dF= *_i32(a,uint32(bx+bC))
if dF!=j{goto i
}
dG= *_i32(a,uint32(k)+72)
*_i32(a,uint32(dG+bC))=0
i:if V!=0{k=V
goto aF
}
g:bD=0
*_i32(a,uint32(S)+20)=bD
bE= *_i32(a,uint32(S)+12)
if bD<=bE{goto aJ
}
aK: *_i32(a,uint32(S)+12)= -1
dO= *_i32(a,uint32(ap))
bK= -1
*_i32(a,uint32(ap))=bK
dP= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(dP+dO<<5)+8)=bK
goto au
aG:dt= *_i32(a,uint32(l1)+8)
du= *_i32(a,uint32(k)+64)
T= *_i32(a,uint32(dt+du*56)+20)
if T==0{goto g
}
dv= *_i32(a,uint32(k)+80)
U=0
bv=T
aL:dw= *_i32(a,uint32(U+dv))
if dw==j{goto aM
}
bw=bv-1
if bw!=0{U=U+4
bv=bw
goto aL
}
w=T
V=0
goto h
aM:dx= *_i32(a,uint32(k)+72)
dy= *_i32(a,uint32(dx+U))
w=T
V=dy
goto h
aH:x=0
bz=by
aN:bA=x+bx
dB= *_i32(a,uint32(bA))
if j==dB{goto aO
}
aP:dD= *_i32(a,uint32(bA+4))
if j==dD{goto aQ
}
aR:aq=bz+2
if w&-2!=aq{x=x+8
bz=aq
goto aN
}
if w&1==0{goto i
}
bB=aq
goto aI
aO:dC= *_i32(a,uint32(k)+72)
*_i32(a,uint32(dC+x))=0
goto aP
aQ:dE= *_i32(a,uint32(k)+72)
*_i32(a,uint32(dE+x+4))=0
goto aR
aJ:dH= *_i32(a,uint32(l1)+36)
bF=bE
aS:f=dH+bF*36
dI= *_i32(a,uint32(f))
if j!=dI{goto aT
}
bH= -1
*_i32(a,uint32(f))=bH
dL= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=bH
ar=dL
aU:dM= *_i32(a,uint32(f)+4)
if j==dM{goto aV
}
aW:dN= *_i32(a,uint32(f)+8)
if j==dN{goto aX
}
aY:if 0<=ar{bF=ar
goto aS
}
goto aK
aT:dJ= *_i32(a,uint32(f)+4)
if dJ==j{goto aZ
}
bG=32
a0:dK= *_i32(a,uint32(f+bG))
ar=dK
goto aU
aZ:bG=28
goto a0
aV:bI= -1
*_i32(a,uint32(f)+28)=bI
*_i32(a,uint32(f)+4)=bI
goto aW
aX:bJ= -1
*_i32(a,uint32(f)+32)=bJ
*_i32(a,uint32(f)+8)=bJ
goto aY
av:dQ= *_i32(a,uint32(l1)+40)
W=dQ+l<<5
bL= *_i32(a,uint32(W)+20)
if bL==0{goto j
}
n=bL
a1:dR= *_i32(a,uint32(n)+4)
if dR<0{goto a2
}
dY= *_i32(a,uint32(n)+72)
dZ= *_i32(a,uint32(dY))
y=1
Z=dZ
k:bO= *_i32(a,uint32(n)+80)
bP=0
if y!=1{goto a3
}
bS=bP
a4:bT=bS<<2
d4= *_i32(a,uint32(bO+bT))
if d4!=l{goto l
}
d5= *_i32(a,uint32(n)+72)
*_i32(a,uint32(d5+bT))=0
l:if Z!=0{n=Z
goto a1
}
j:bU=0
*_i32(a,uint32(W)+20)=bU
bV= *_i32(a,uint32(W)+12)
if bU<=bV{goto a5
}
a6: *_i32(a,uint32(W)+12)= -1
ed= *_i32(a,uint32(as))
b1= -1
*_i32(a,uint32(as))=b1
ee= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(ee+ed<<5)+8)=b1
goto aw
a2:dS= *_i32(a,uint32(l1)+8)
dT= *_i32(a,uint32(n)+64)
X= *_i32(a,uint32(dS+dT*56)+20)
if X==0{goto j
}
dU= *_i32(a,uint32(n)+80)
Y=0
bM=X
a7:dV= *_i32(a,uint32(Y+dU))
if dV==l{goto a8
}
bN=bM-1
if bN!=0{Y=Y+4
bM=bN
goto a7
}
y=X
Z=0
goto k
a8:dW= *_i32(a,uint32(n)+72)
dX= *_i32(a,uint32(dW+Y))
y=X
Z=dX
goto k
a3:z=0
bQ=bP
a9:bR=z+bO
d0= *_i32(a,uint32(bR))
if l==d0{goto ba
}
bb:d2= *_i32(a,uint32(bR+4))
if l==d2{goto bc
}
bd:at=bQ+2
if y&-2!=at{z=z+8
bQ=at
goto a9
}
if y&1==0{goto l
}
bS=at
goto a4
ba:d1= *_i32(a,uint32(n)+72)
*_i32(a,uint32(d1+z))=0
goto bb
bc:d3= *_i32(a,uint32(n)+72)
*_i32(a,uint32(d3+z+4))=0
goto bd
a5:d6= *_i32(a,uint32(l1)+36)
bW=bV
be:g=d6+bW*36
d7= *_i32(a,uint32(g))
if l!=d7{goto bf
}
bY= -1
*_i32(a,uint32(g))=bY
ea= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=bY
au=ea
bg:eb= *_i32(a,uint32(g)+4)
if l==eb{goto bh
}
bi:ec= *_i32(a,uint32(g)+8)
if l==ec{goto bj
}
bk:if 0<=au{bW=au
goto be
}
goto a6
bf:d8= *_i32(a,uint32(g)+4)
if d8==l{goto bl
}
bX=32
bm:d9= *_i32(a,uint32(g+bX))
au=d9
goto bg
bl:bX=28
goto bm
bh:bZ= -1
*_i32(a,uint32(g)+28)=bZ
*_i32(a,uint32(g)+4)=bZ
goto bi
bj:b0= -1
*_i32(a,uint32(g)+32)=b0
*_i32(a,uint32(g)+8)=b0
goto bk
ax:ef= *_i32(a,uint32(l1)+40)
aa=ef+o<<5
b2= *_i32(a,uint32(aa)+20)
if b2==0{goto m
}
p=b2
bn:eg= *_i32(a,uint32(p)+4)
if eg<0{goto bo
}
en= *_i32(a,uint32(p)+72)
eo= *_i32(a,uint32(en))
A=1
ad=eo
n:b5= *_i32(a,uint32(p)+80)
b6=0
if A!=1{goto bp
}
b9=b6
bq:ca=b9<<2
et= *_i32(a,uint32(b5+ca))
if et!=o{goto o
}
eu= *_i32(a,uint32(p)+72)
*_i32(a,uint32(eu+ca))=0
o:if ad!=0{p=ad
goto bn
}
m:cb=0
*_i32(a,uint32(aa)+20)=cb
cc= *_i32(a,uint32(aa)+12)
if cb<=cc{goto br
}
bs: *_i32(a,uint32(aa)+12)= -1
eC= *_i32(a,uint32(av))
ci= -1
*_i32(a,uint32(av))=ci
eD= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(eD+eC<<5)+8)=ci
goto ay
bo:eh= *_i32(a,uint32(l1)+8)
ei= *_i32(a,uint32(p)+64)
ab= *_i32(a,uint32(eh+ei*56)+20)
if ab==0{goto m
}
ej= *_i32(a,uint32(p)+80)
ac=0
b3=ab
bt:ek= *_i32(a,uint32(ac+ej))
if ek==o{goto bu
}
b4=b3-1
if b4!=0{ac=ac+4
b3=b4
goto bt
}
A=ab
ad=0
goto n
bu:el= *_i32(a,uint32(p)+72)
em= *_i32(a,uint32(el+ac))
A=ab
ad=em
goto n
bp:B=0
b7=b6
bv:b8=B+b5
ep= *_i32(a,uint32(b8))
if o==ep{goto bw
}
bx:er= *_i32(a,uint32(b8+4))
if o==er{goto by
}
bz:aw=b7+2
if A&-2!=aw{B=B+8
b7=aw
goto bv
}
if A&1==0{goto o
}
b9=aw
goto bq
bw:eq= *_i32(a,uint32(p)+72)
*_i32(a,uint32(eq+B))=0
goto bx
by:es= *_i32(a,uint32(p)+72)
*_i32(a,uint32(es+B+4))=0
goto bz
br:ev= *_i32(a,uint32(l1)+36)
cd=cc
bA:h=ev+cd*36
ew= *_i32(a,uint32(h))
if o!=ew{goto bB
}
cf= -1
*_i32(a,uint32(h))=cf
ez= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=cf
ax=ez
bC:eA= *_i32(a,uint32(h)+4)
if o==eA{goto bD
}
bE:eB= *_i32(a,uint32(h)+8)
if o==eB{goto bF
}
bG:if 0<=ax{cd=ax
goto bA
}
goto bs
bB:ex= *_i32(a,uint32(h)+4)
if ex==o{goto bH
}
ce=32
bI:ey= *_i32(a,uint32(h+ce))
ax=ey
goto bC
bH:ce=28
goto bI
bD:cg= -1
*_i32(a,uint32(h)+28)=cg
*_i32(a,uint32(h)+4)=cg
goto bE
bF:ch= -1
*_i32(a,uint32(h)+32)=ch
*_i32(a,uint32(h)+8)=ch
goto bG
az:eG= *_i32(a,uint32(l1)+36)
eH=base.I32_div_s(c-eG,int32(36))
Fn11401(m,l1,eH,cj)
a=m.M
ck= -1
*_i32(a,uint32(c)+32)=ck
*_i32(a,uint32(c)+8)=ck
goto aA
aB:eI= *_i32(a,uint32(c)+4)
if eI!=az{goto bJ
}
eL= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+28)=eL
bK:cl= -1
*_i32(a,uint32(c)+24)=cl
*_i32(a,uint32(c))=cl
goto aC
bJ:eJ= *_i32(a,uint32(l1)+36)
eK=base.I32_div_s(c-eJ,int32(36))
Fn11401(m,l1,eK,az)
a=m.M
goto bK
aD:eM= *_i32(a,uint32(l1)+36)
eN=base.I32_div_s(c-eM,int32(36))
Fn11401(m,l1,eN,cm)
a=m.M
cn= -1
*_i32(a,uint32(c)+28)=cn
*_i32(a,uint32(c)+4)=cn
goto aE
u:aD=aC
cp=aC
bL:eS= *_i32(a,uint32(d))
eT= *_i32(a,uint32(eS+aD))
Fn11405(m,l1,l2,eT)
a=m.M
cq=cp+1
eU= *_i32(a,uint32(d)+16)
if uint32(cq)<uint32(eU){aD=aD+4
cp=cq
goto bL
}
goto v
w:eV= *_i32(a,uint32(l1)+12)
eW= *_i32(a,uint32(d)+24)
aE=cr
aF=aC
bM:cs= *_i32(a,uint32(eV+eW<<2+aF<<2))
if cs<0{af=aE
goto p
}
eX= *_i32(a,uint32(l1)+8)
ae=eX+cs*56
ct= *_i32(a,uint32(ae)+16)
if ct==0{af=aE
goto p
}
C=0
aG=ct
bN:eY= *_i32(a,uint32(ae))
aH=eY+C<<2
eZ= *_i32(a,uint32(aH))
if l2==eZ{goto bO
}
cx=C
aI=aG
bP:cy=cx+1
if uint32(cy)<uint32(aI){C=cy
aG=aI
goto bN
}
e1= *_i32(a,uint32(d)+20)
af=e1
p:cz=aF+1
if uint32(cz)<uint32(af){aE=af
aF=cz
goto bM
}
goto x
bO:cu=(aG+(C^ -1))<<2
if cu!=0{goto bQ
}
bR:e0= *_i32(a,uint32(ae)+16)
cv=1
cw=e0-cv
*_i32(a,uint32(ae)+16)=cw
cx=C-cv
aI=cw
goto bP
bQ:base.MemoryCopy(m,aH,aH+4,cu)
goto bR
y:e2= *_i32(a,uint32(d)+44)
*_i32(a,uint32(cC)+40)=e2
goto a
}
func Fn11757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,n,o,F,f,G,H,p,q,I,b,g,r,s,t,u int32
var J,h,i,j,k,K,c,L,N,v,O,w,x,y,z,A int32
var B,P,Q,R,S,T,U,V,W,d,C,D,E,l int32
e=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto h
}
f=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto i
}
p=1
q=Fn11520(m,f,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if q!=0{b=q
goto d
}
h=9
i=f
j=4
k=p
e:Fn11503(m,h,k,0,j,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
b:L=int32(*_u8(a,uint32(b)+4))
if L&32==0{goto c
}
N= *(*int32)(unsafe.Add(a,_consts[115]))
v= *_i32(a,uint32(b))
if uint32(N)<=uint32(int32(uint32(v-1)>>2)){goto c
}
O= *(*int32)(unsafe.Add(a,_consts[60]))
w= *_i32(a,uint32(O+v))
if w==0{goto c
}
x=2
y= *_i32(a,uint32(w)+16)
if y&l3!=0{goto j
}
z=3
k:if y&l2!=l2{goto l
}
A=z
m: *_i32(a,uint32(l1)+8)=A
return
n:c=base.B2i32(u!=0)
goto b
o:c=0
goto b
h:o=1
Fn11502(m,o,2)
a=m.M
F=m.ExcPending
if F==0{h=o
i=e
j=e
k=e
goto e
}
a:return
d:g=1
if n==g{c=g
goto b
}
r=int32(*_u8(a,uint32(l0)+72))
if r==3{c=g
goto b
}
s=2
if r==s{goto o
}
t=l0- -64
u=Fn11523(m,t,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if u!=2{goto n
}
h=9
i=t
j=s
k=2
goto e
i:H= *_i32(a,uint32(f))
b=H
goto d
c:if c==0{goto p
}
V=Fn12028(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=V
f:C=2
if d==0{l=C
goto g
}
D= *_i32(a,uint32(d)+16)
if D&l2!=l2{l=C
goto g
}
if D&l3!=0{goto q
}
E=3
r:l=E
g: *_i32(a,uint32(l1)+8)=l
return
j:z=x
goto k
l:A=x
goto m
p:B= *(*int32)(unsafe.Add(a,_consts[116]))
P=int32(*_u8(a,uint32(b)+20))
if P==92{goto s
}
T=Fn13252(m,B,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=T
goto f
s:Q= *_i32(a,uint32(b)+16)
R=Fn13250(m,B,b+21,Q-1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=R
goto f
q:E=2
goto r
}
func Fn11885(m*base.Module){a:=m.M
var ac,b,e,ad,h,ae,y,z,A,af,B,C,g,ag,d,D int32
var ah,E,c,F,G,H,i,j,I,ai,J,aj,K,k,L,l int32
var ak,n,N,O,o,p,P,al,Q,am,R,q,S,r,an,T int32
var U,V,s,t,W,ao,X,ap,Y,u,Z,v,aa,aq,ar,as int32
var ab,at,w,x,au int32
var f int64
ac=m.G0
b=ac-32
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[117]))
ad= *_i32(a,uint32(e)+8)
if ad!=0{goto i
}
Fn13872(m,64,8721763,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:h= *_i32(a,uint32(e)+4)
if h&8192==0{w=e
x=h
goto b
}
ae= *_i32(a,uint32(e)+28)
f= *_i64(a,uint32(ae-16))
*_i64(a,uint32(b)+16)=f
y=base.I32_wrap_i64(int64(uint64(f)>>32))
if y&256!=0{w=e
x=h
goto b
}
if y&4194304!=0{goto j
}
B=b+16
C=b+24
k:g=B
l:ag=int32(*_u8(a,uint32(g+7)))
if ag&1==0{goto d
}
d= *_i32(a,uint32(g))
D= *_i32(a,uint32(d)+16)
ah= *(*int32)(unsafe.Add(a,_consts[75]))
E= *_i32(a,uint32(ah)+256)
c= *_i32(a,uint32(E)+16)
if D==c{goto m
}
n=D
n:if n==8{goto o
}
T=n
p:if T!=9{goto d
}
U=d+20
V=8643059
if U==V{goto q
}
s=U
t=V
W=9
r:ao=int32(*_u8(a,uint32(s)))
X=int32(*_u8(a,uint32(ao)+uint32(_consts[92])))
ap=int32(*_u8(a,uint32(t)))
Y=int32(*_u8(a,uint32(ap)+uint32(_consts[92])))
if X==Y{goto s
}
v=X-Y
e:if v==0{goto c
}
d:aa=g+8
if uint32(aa)<uint32(C){g=aa
goto l
}
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b)+24)=f
aq=Fn11832(m,b+8,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b))=aq
Fn13872(m,64,8759395,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(w)+4)=x|16777216
m.G0=b+32
return
j:z=base.I32_wrap_i64(f)
A=z+4
af= *_i32(a,uint32(z))
B=A
C=A+af<<3
goto k
c:ab= *(*int32)(unsafe.Add(a,_consts[117]))
at= *_i32(a,uint32(ab)+4)
w=ab
x=at
goto b
m:F=20
G=d+F
H=E+F
if G==H{goto t
}
if c==0{goto f
}
i=G
j=H
I=c
u:ai=int32(*_u8(a,uint32(i)))
J=int32(*_u8(a,uint32(ai)+uint32(_consts[92])))
aj=int32(*_u8(a,uint32(j)))
K=int32(*_u8(a,uint32(aj)+uint32(_consts[92])))
if J==K{goto v
}
l=J-K
g:if l==0{goto c
}
ak= *_i32(a,uint32(d)+16)
n=ak
goto n
t:l=0
goto g
f:l=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto g
v:k=1
L=I-k
if L!=0{i=i+k
j=j+k
I=L
goto u
}
goto f
o:N=d+20
O=8642153
if N==O{goto w
}
o=N
p=O
P=8
x:al=int32(*_u8(a,uint32(o)))
Q=int32(*_u8(a,uint32(al)+uint32(_consts[92])))
am=int32(*_u8(a,uint32(p)))
R=int32(*_u8(a,uint32(am)+uint32(_consts[92])))
if Q==R{goto y
}
r=Q-R
h:if r==0{goto c
}
an= *_i32(a,uint32(d)+16)
T=an
goto p
w:r=0
goto h
z:r=0
goto h
y:q=1
S=P-q
if S!=0{o=o+q
p=p+q
P=S
goto x
}
goto z
q:v=0
goto e
A:v=0
goto e
s:u=1
Z=W-u
if Z!=0{s=s+u
t=t+u
W=Z
goto r
}
goto A
a:return
}
func Fn11983(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,f,p,L,b,g,q,r,N,O,c,s,P,h,t int32
var i,Q,j,R,S,u,T,v,w,x,U,V,d,k,y,l int32
var W,n,X,Y,z,Z,e,A,B,C,D,o,aa,ab,ac,E int32
var ad,F,G,ae,af,ag,H,I int32
_,_,_=R,X,ab
J=int32(*_u8(a,uint32(l0)+8))
if J!=7{goto b
}
f= *_i32(a,uint32(l0))
p= *_i32(a,uint32(f)+20)
if p!=0{goto c
}
d:return
b:Fn13870(m,2,8422541,0)
a=m.M
K=m.ExcPending
if K==0{return
}
a:return
c:L= *_i32(a,uint32(f)+16)
b=L
g=1
q=0
r=p
e:N=int32(*_u8(a,uint32(f)+8))
if N&4!=0{goto f
}
O= *_i32(a,uint32(b)+24)
c=O
s=b+32
g:P=int32(*_u8(a,uint32(b)+8))
if P!=0{goto h
}
H=g
i:I=r-1
if I!=0{b=s
g=H
q=c
r=I
goto e
}
goto d
f:c=q
s=b+16
goto g
h:if g&1==0{goto j
}
k:if c!=0{goto l
}
m:Fn11984(m,b,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H=0
goto i
j:h= *_i32(a,uint32(l1))
if h==0{goto n
}
t= *_i32(a,uint32(h)+16)
i=t+2
Q= *_i32(a,uint32(l1)+4)
if uint32(i)<uint32(Q){v=h
w=i
x=t
goto o
}
j=i
p:R=Fn13743(m,l1,j,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u= *_i32(a,uint32(l1))
T= *_i32(a,uint32(u)+16)
v=u
w=j
x=T
o:U=8236
*_u16(a,uint32(v+x)+20)=uint16(U)
V= *_i32(a,uint32(l1))
*_i32(a,uint32(V)+16)=w
goto k
n:j=2
goto p
l:d= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(l1))
if k!=0{goto q
}
n=d
r:X=Fn13743(m,l1,n,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(z)+16)
e=n
A=z
B=Z
s:if d!=0{goto t
}
u:D= *_i32(a,uint32(l1))
*_i32(a,uint32(D)+16)=e
o=e+2
aa= *_i32(a,uint32(l1)+4)
if uint32(aa)<=uint32(o){goto v
}
F=D
G=e
w:ae=8250
*_u16(a,uint32(G+F)+20)=uint16(ae)
af= *_i32(a,uint32(l1))
*_i32(a,uint32(af)+16)=o
goto m
q:y= *_i32(a,uint32(k)+16)
l=y+d
W= *_i32(a,uint32(l1)+4)
if uint32(l)<uint32(W){e=l
A=k
B=y
goto s
}
n=l
goto r
t:C=20
base.MemoryCopy(m,A+B+C,c+C,d)
goto u
v:ab=Fn13743(m,l1,o,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
E= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(E)+16)
F=E
G=ad
goto w
}
func Fn12209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,b,t,u,c,d,v,w,x,f,y,g,z,A,B int32
var C,h,D,i,E,F,G,H,j,I,k,J,K,l,n,L int32
var N,O,o,p,P,q,Q,R,e int32
_,_=J,N
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l2)+8)
if r==0{goto f
}
b=l2
g:t= *_i32(a,uint32(l3)+8)
if t==0{goto h
}
c=l3
i:d=Fn13685(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x=int32(*_u8(a,uint32(b)+9))
if x==0{goto b
}
f= *_i32(a,uint32(b))
y= *_i32(a,uint32(f))
g=y-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
z= *_i32(a,uint32(b))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B=int32(*_u8(a,uint32(l1)+26))
if B&6==0{goto c
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto c
}
h= *_i32(a,uint32(c))
D= *_i32(a,uint32(h))
i=D-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *(*int32)(unsafe.Add(a,_consts[56]))
if G!=0{goto j
}
j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto k
}
if d==0{goto l
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[118]))
l=K-1
*(*int32)(unsafe.Add(a,_consts[118]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto m
}
n:L=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if L==1{q=n
goto d
}
e=n
e:return e
f:Fn12084(m,l0)
a=m.M
s=m.ExcPending
if s==0{b=28089048
goto g
}
a:return 0
h:Fn12086(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=28089048
goto i
j:H= *_i32(a,uint32(l0))
return H
d:Q=Fn12112(m,l0,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto e
o:if d!=0{goto p
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[118]))
o=O-1
*(*int32)(unsafe.Add(a,_consts[118]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto q
}
r:P=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if P!=1{e=p
goto e
}
q=p
goto d
k:if j==34{goto o
}
I= *_i32(a,uint32(l1)+12)
if d!=0{goto s
}
k=3
t: *_i32(a,uint32(l0+I)+8)=k
return l1+28
s:k=2
goto t
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
p:return l1+56
q: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
}
func Fn12226(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,b,t,u,c,d,v,w,x,f,y,g,z,A,B int32
var C,h,D,i,E,F,G,H,j,I,k,J,K,l,n,L int32
var N,O,o,p,P,q,Q,R,e int32
_,_=J,N
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l2)+8)
if r==0{goto f
}
b=l2
g:t= *_i32(a,uint32(l3)+8)
if t==0{goto h
}
c=l3
i:d=Fn13685(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x=int32(*_u8(a,uint32(b)+9))
if x==0{goto b
}
f= *_i32(a,uint32(b))
y= *_i32(a,uint32(f))
g=y-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
z= *_i32(a,uint32(b))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B=int32(*_u8(a,uint32(l1)+26))
if B&6==0{goto c
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{goto c
}
h= *_i32(a,uint32(c))
D= *_i32(a,uint32(h))
i=D-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *(*int32)(unsafe.Add(a,_consts[56]))
if G!=0{goto j
}
j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto k
}
if d!=0{goto l
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[118]))
l=K-1
*(*int32)(unsafe.Add(a,_consts[118]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto m
}
n:L=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if L==1{q=n
goto d
}
e=n
e:return e
f:Fn12084(m,l0)
a=m.M
s=m.ExcPending
if s==0{b=28089048
goto g
}
a:return 0
h:Fn12086(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=28089048
goto i
j:H= *_i32(a,uint32(l0))
return H
d:Q=Fn12112(m,l0,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto e
o:if d==0{goto p
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[118]))
o=O-1
*(*int32)(unsafe.Add(a,_consts[118]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto q
}
r:P=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if P!=1{e=p
goto e
}
q=p
goto d
k:if j==34{goto o
}
I= *_i32(a,uint32(l1)+12)
if d!=0{goto s
}
k=2
t: *_i32(a,uint32(l0+I)+8)=k
return l1+28
s:k=3
goto t
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
p:return l1+56
q: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
}
func Fn12870(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,d,C,D,E,l,n,F,G,h,H,I,J,b,K,e int32
var L,o,N,i,j,p,q,r,f,s,g,t,O,P,c,Q int32
var R,u,S,v,T,U,w,x,V,W,X,y,z,Y,A,Z int32
var aa,k int32
_,_=T,W
*_i32(a,uint32(l0))=l1
B= *_i32(a,uint32(l1)+4)
d=l0+B
g:C=int32(*_u8(a,uint32(d)+8))
switch C{case 0:goto h
default:case 8:goto i
case 10:goto j
}
c:c=0
d:Q= *(*int32)(unsafe.Add(a,_consts[56]))
if Q!=0{goto k
}
u=int32(*_u8(a,uint32(l1)+27))
if u!=18{goto l
}
if c!=0{goto m
}
T=27830836
U= *(*int32)(unsafe.Add(a,_consts[118]))
w=U-1
*(*int32)(unsafe.Add(a,_consts[118]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto n
}
o:V=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if V==1{A=x
goto e
}
k=x
f:return k
h:Fn12084(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
j:O= *_i32(a,uint32(d))
d=O+8
goto g
i:D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l1)+16)
l= *_i32(a,uint32(D+E))
if l==0{goto p
}
b=l
q:K= *_i32(a,uint32(d))
e= *_i32(a,uint32(K)+16)
if b==e{c=1
goto d
}
L=int32(*_u8(a,uint32(b)+16))
if L&1!=0{goto r
}
r=e
s:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto s
}
g=s
b:t=g
t:c=t
goto d
p:n= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(n))
G= *_i32(a,uint32(n)+16)
h=Fn12027(m,F,G,128)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if h==0{goto c
}
I= *_i32(a,uint32(l0)+40)
J= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(I+J))=h
b=h
goto q
a:return 0
r:o= *_i32(a,uint32(e)+312)
if o==0{goto u
}
N= *_i32(a,uint32(e)+328)
i=N
j=o-1
v:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto v
}
g=q
goto b
u:t=0
goto t
k:R= *_i32(a,uint32(l0))
return R
e:Z=Fn12112(m,l0,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=Z
goto f
w:if c==0{goto x
}
W=27830836
X= *(*int32)(unsafe.Add(a,_consts[118]))
y=X-1
*(*int32)(unsafe.Add(a,_consts[118]))=y
z= *_i32(a,uint32(l1)+36)
if y==0{goto y
}
z:Y=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if Y!=1{k=z
goto f
}
A=z
goto e
l:if u==34{goto w
}
S= *_i32(a,uint32(l1)+12)
if c!=0{goto A
}
v=2
B: *_i32(a,uint32(l0+S)+8)=v
return l1+28
A:v=3
goto B
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
x:return l1+56
y: *(*int32)(unsafe.Add(a,_consts[118]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
}
func Fn12967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,e,j,k,C,D,E,l,F,n,o,p,q,G,b,r int32
var c,s,H,I,J,t,K,f,L,N,O,P,Q,g,R,S int32
var h,T,U,u,v,w,V,i,x,W,d,X,y,z,A,Y int32
var Z int64
B=m.G0
e=B-16
m.G0=e
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+16)
k=j& -4
C=int32(*_u8(a,uint32(l1)+25))
if C!=1{goto a
}
D=int32(*_u8(a,uint32(l1)+26))
switch D{case 0:goto h
case 1:goto c
default:}
a:p=e+12
q=Fn12088(m,p,k,1,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if q==0{goto i
}
b=q
r=p
j:c= *_i32(a,uint32(r))
s=j&3
if s==0{goto d
}
H= *_i32(a,uint32(c)+28)
if H&33554431==0{goto d
}
Fn12089(m,0,b,c,s)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
d:J=int32(*_u8(a,uint32(c)+5))
if J&28==0{h=b
goto e
}
t= *(*int32)(unsafe.Add(a,_consts[120]))
if t==0{goto k
}
f=t
l:L= *_i32(a,uint32(c)+20)
if f==L{goto m
}
N=int32(*_u8(a,uint32(c)+5))
if N&8==0{goto n
}
O= *_i32(a,uint32(c)+32)
P= *_i32(a,uint32(O)+20)
Q=Fn13547(m,P,f)
a=m.M
g=Q
f:if g!=0{h=b
goto e
}
R=int32(*_u8(a,uint32(b)+8))
if R==8{goto o
}
Fn12056(m,c,8411317)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
i:h=28089048
e:T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+T))=h
U= *_i32(a,uint32(l1)+12)
z=U
A=12
p: *_i32(a,uint32(l0+z)+8)=A
Y= *_i32(a,uint32(l0))
m.G0=e+16
return Y+28
o:u= *_i32(a,uint32(b)+8)
if u&65280==0{d=b
goto g
}
if u&255==10{goto q
}
i=b
r:x= *_i32(a,uint32(i))
W= *_i32(a,uint32(x))
*_i32(a,uint32(x))=W+1
d=i
g:X= *_i32(a,uint32(d)+8)
y= *_i32(a,uint32(l1)+12)
Z= *_i64(a,uint32(d))
*_i64(a,uint32(l0+y))=Z
z=y
A=X
goto p
c:F= *_i32(a,uint32(l0)+40)
n=F+k
o= *_i32(a,uint32(n+4))
if o==0{goto a
}
b=o
r=n+8
goto j
h:E= *_i32(a,uint32(l1)+8)
l=1
if uint32(l)<uint32(E&15-l){goto a
}
goto c
b:return 0
k:K=Fn12017(m)
a=m.M
f=K
goto l
m:g=1
goto f
n:g=0
goto f
q:v= *_i32(a,uint32(b))
w=v+8
V=int32(*_u8(a,uint32(v)+17))
if V==0{d=w
goto g
}
i=w
goto r
}
func Fn13250(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,l,n,g,b,d,e,o,p,h,i,q,j,r,k int32
var s int32
f=m.G0
c=l2+1
if 32769<=uint32(c){goto b
}
g=f-(l2+16)&-16
m.G0=g
b=g
c:if l2!=0{goto d
}
e:q=0
*_u8(a,uint32(b+l2))=uint8(q)
j=Fn13251(m,l0,b,l2)
a=m.M
if j!=0{goto f
}
k=0
g:if 32769<=uint32(c){goto h
}
a:m.G0=f
return k
b:l=Fn11462(m,c)
a=m.M
n=m.ExcPending
if n==0{b=l
goto c
}
i:return 0
d:d=l1
e=b
j:o=int32(*_u8(a,uint32(d)))
p=int32(*_u8(a,uint32(o)+uint32(_consts[92])))
*_u8(a,uint32(e))=uint8(p)
h=1
i=d+h
if uint32(i)<uint32(l1+l2){d=i
e=e+h
goto j
}
goto e
f:r= *_i32(a,uint32(j))
k=r
goto g
h:Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
goto a
goto a
}
func Fn13262(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,q,r,s,t,u,v,w,i,x,y,z,A,d,B,C int32
var j,e,D,k,E,F,G,H,I,b,J,l,K,L,N,O int32
var g,n,o,h,p int32
var c int64
if l1!=0{goto d
}
e= *_i32(a,uint32(l0)+28)
D=int32(*_u8(a,uint32(l0)+4))
if D&128!=0{goto e
}
if e==8{goto f
}
l=e*40
if l2!=0{goto g
}
N=Fn11462(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g=N
h:if g!=0{n=g
goto c
}
return-1
d:f= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+4))
if q&128!=0{goto i
}
if f==8{goto j
}
i=f<<4|8
if l2!=0{goto k
}
z=Fn11462(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
b:if d==0{goto l
}
B=20
*_u8(a,uint32(l0)+8)=uint8(B)
C= *_i32(a,uint32(l0)+12)
j=d-C<<2
*_i32(a,uint32(l0)+16)=j
*_i64(a,uint32(j-8))= -1
return 0
i:r=Fn11413(m,f<<4|8)
a=m.M
s=m.ExcPending
if s==0{d=r
goto b
}
a:return 0
j:if l2!=0{goto m
}
v=Fn11446(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
goto b
m:t=Fn11474(m,136)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto b
k:x=Fn11474(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
goto b
l:return-1
c:o=0-e<<1
*_i32(a,uint32(l0)+12)=o
*_i32(a,uint32(l0)+8)=16
h=e<<3
p=n+h
*_i32(a,uint32(l0)+16)=p
if h!=0{goto n
}
o:return 0
e:k=Fn11413(m,e*40)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{n=k
goto c
}
return-1
f:if l2!=0{goto p
}
H=Fn11450(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=H
q:if b==0{goto r
}
*_i32(a,uint32(l0)+12)= -16
J=16
*_u8(a,uint32(l0)+8)=uint8(J)
c= -1
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+56)=c
*_i32(a,uint32(l0)+16)=b- -64
return 0
p:F=Fn11474(m,320)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=F
goto q
r:return-1
g:K=Fn11474(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=K
goto h
n:base.MemoryFill(m,p+o<<2,int32(255),h)
goto o
}
func Fn13276(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,b,f,E,F,j,ac,G,ad,H,ae,af,ag,ah,I,J int32
var K,c,k,L,N,ai,l,n,O,aj,ak,al,o,am,p,q int32
var an,P,r,ao,ap,Q,aq,ar,as,R,S,T,d,s,U,V int32
var at,t,u,W,au,av,aw,v,ax,w,x,ay,X,y,az,aA int32
var i,Y,aB,Z,aC,g,e,aD,aE,z,A,aF,aa,aG,B,C int32
var aH,ab,h,aI int32
var aJ int64
D= *(*int32)(unsafe.Add(a,_consts[121]))
b=D+l0*12
f= *_i32(a,uint32(b))
if l1!=f{goto i
}
j:aI= *_i32(a,uint32(b)+4)
return aI
i:E= *_i32(a,uint32(b)+8)
if l0!=E{goto k
}
i=f
l:if 4294967293<uint32(i-1){goto b
}
Y=int32(*_u8(a,uint32(i)+10))
if Y==255{goto b
}
aB=Y-1
*_u8(a,uint32(i)+10)=uint8(aB)
b:Z=int32(*_u8(a,uint32(l1)+10))
if Z!=255{goto m
}
n: *_i32(a,uint32(b))=l1
g= *_i32(a,uint32(l1)+20)
e= *_i32(a,uint32(l1)+32)
aD=int32(*_u8(a,uint32(l1)+8))
if aD&4!=0{goto o
}
if uint32(g)<=uint32(e){h=e
goto a
}
aG= *_i32(a,uint32(l1)+16)
B=e
C=aG+e<<5+8
p:aH=int32(*_u8(a,uint32(C)))
if aH!=0{h=B
goto a
}
ab=B+1
if g!=ab{B=ab
C=C+32
goto p
}
c:h=g
a: *_i32(a,uint32(b)+4)=h
goto j
k:F=E
q:j=D+F*12
ac= *_i32(a,uint32(j))
if l1==ac{goto r
}
Q= *_i32(a,uint32(j)+8)
if Q!=l0{F=Q
goto q
}
aq=m.G0
ar=m.G4
if aq-ar<65536{goto s
}
as=m.G0
m.G0=as-32
R= *(*int32)(unsafe.Add(a,_consts[121]))
S=R+l0*12
T= *_i32(a,uint32(S)+8)
if l0!=T{goto t
}
u: *_i32(a,uint32(S)+8)=l0
az=m.G0
m.G0=az+32
aA= *_i32(a,uint32(b))
i=aA
goto l
r:if 4294967293<uint32(f-1){goto d
}
G=int32(*_u8(a,uint32(f)+10))
if G==255{goto d
}
ad=G-1
*_u8(a,uint32(f)+10)=uint8(ad)
d:H=int32(*_u8(a,uint32(l1)+10))
if H!=255{goto v
}
w:aJ= *_i64(a,uint32(j))
*_i64(a,uint32(b))=aJ
af=m.G0
ag=m.G4
if af-ag<65536{goto x
}
ah=m.G0
m.G0=ah-32
I= *(*int32)(unsafe.Add(a,_consts[121]))
J=I+l0*12
K= *_i32(a,uint32(J)+8)
if l0!=K{goto y
}
z: *_i32(a,uint32(J)+8)=l0
ao=m.G0
m.G0=ao+32
ap= *_i32(a,uint32(b)+4)
return ap
v:ae=H+1
*_u8(a,uint32(l1)+10)=uint8(ae)
goto w
x:base.Wasm_trap_unreachable()
for{}
y:c=K
A:k=c*12
L=I+k
N= *_i32(a,uint32(L)+8)
*_i32(a,uint32(L)+8)=c
ai= *(*int32)(unsafe.Add(a,_consts[121]))
l=ai+k
n= *_i32(a,uint32(l))
if 4294967293<uint32(n-1){goto e
}
O=int32(*_u8(a,uint32(n)+10))
if O==255{goto e
}
aj=O-1
*_u8(a,uint32(n)+10)=uint8(aj)
e: *_i32(a,uint32(l))=0
ak= *_i32(a,uint32(l)+8)
if c!=ak{goto B
}
C:al= *(*int32)(unsafe.Add(a,_consts[122]))
if al-1==c{goto D
}
E:if N!=l0{c=N
goto A
}
goto z
B:Fn13277(m,c)
a=m.M
goto C
D:o=0
if c==o{r=o
goto f
}
am= *(*int32)(unsafe.Add(a,_consts[121]))
p=c
q=am+k-12
F:an= *_i32(a,uint32(q))
if an!=0{goto G
}
P=p-1
if P!=0{p=P
q=q-12
goto F
}
r=o
f: *(*int32)(unsafe.Add(a,_consts[122]))=r
goto E
G:r=p
goto f
s:base.Wasm_trap_unreachable()
for{}
t:d=T
H:s=d*12
U=R+s
V= *_i32(a,uint32(U)+8)
*_i32(a,uint32(U)+8)=d
at= *(*int32)(unsafe.Add(a,_consts[121]))
t=at+s
u= *_i32(a,uint32(t))
if 4294967293<uint32(u-1){goto g
}
W=int32(*_u8(a,uint32(u)+10))
if W==255{goto g
}
au=W-1
*_u8(a,uint32(u)+10)=uint8(au)
g: *_i32(a,uint32(t))=0
av= *_i32(a,uint32(t)+8)
if d!=av{goto I
}
J:aw= *(*int32)(unsafe.Add(a,_consts[122]))
if aw-1==d{goto K
}
L:if V!=l0{d=V
goto H
}
goto u
I:Fn13277(m,d)
a=m.M
goto J
K:v=0
if d==v{y=v
goto h
}
ax= *(*int32)(unsafe.Add(a,_consts[121]))
w=d
x=ax+s-12
M:ay= *_i32(a,uint32(x))
if ay!=0{goto N
}
X=w-1
if X!=0{w=X
x=x-12
goto M
}
y=v
h: *(*int32)(unsafe.Add(a,_consts[122]))=y
goto L
N:y=w
goto h
m:aC=Z+1
*_u8(a,uint32(l1)+10)=uint8(aC)
goto n
o:if uint32(g)<=uint32(e){h=e
goto a
}
aE= *_i32(a,uint32(l1)+16)
z=e
A=aE+e<<4+8
O:aF=int32(*_u8(a,uint32(A)))
if aF!=0{h=z
goto a
}
aa=z+1
if g!=aa{z=aa
A=A+16
goto O
}
goto c
goto c
}
func Fn13539(m*base.Module,l0 int32)int32{a:=m.M
var l,d,x,b,y,z,A,n,i,j,o,B,k,C,g,D int32
var p,E,q,e,F,r,G,s,c,t,H,f,I,J,K,L int32
var N,O,P,u,Q,R,S,T,U,h,v int32
var V,W,X,w int64
l=0
d= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(d)+24)
b=Fn13257(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+24)
if z==0{goto b
}
Fn13265(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= *_i32(a,uint32(d)+24)
if n<=0{goto b
}
i=n
j=l
o=l
d:B= *_i32(a,uint32(d)+224)
k= *_i32(a,uint32(B+j))
if k==0{h=i
goto c
}
C= *_i32(a,uint32(k))
g=l0+C
D=int32(*_u8(a,uint32(g)+8))
switch D{case 0:h=i
goto c
default:e=g
case 10:goto e
}
f:F=int32(*_u8(a,uint32(e)+9))
if F!=0{goto g
}
h:s= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=s+1
c= *_i32(a,uint32(k)+8)
V= *_i64(a,uint32(e))
t=s<<5
H= *_i32(a,uint32(b)+16)
f=t+H
I= *_i32(a,uint32(e)+8)
*_i32(a,uint32(f)+8)=I
*_i64(a,uint32(f))=V
J=int32(*_u8(a,uint32(c)+4))
if J&64!=0{goto i
}
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=K& -17
L=int32(*_u8(a,uint32(c)+4))
if L&64==0{goto j
}
k:W= *_i64(a,uint32(c)+8)
if W==0{O= *_i32(a,uint32(c)+16)
X=Fn13773(m,c+20,O)
a=m.M
*_i64(a,uint32(c)+8)=X
}
i: *_i32(a,uint32(f)+24)=c
w= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+16)=w
P= *_i32(a,uint32(b)+12)
u=(P|base.I32_wrap_i64(w))<<2
Q= *_i32(a,uint32(b)+16)
R= *_i32(a,uint32(u+Q))
*_i32(a,uint32(f)+12)=R
S= *_i32(a,uint32(b)+16)
*_i32(a,uint32(S+u))=t
T= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=T+1
U= *_i32(a,uint32(d)+24)
h=U
c:v=o+1
if v<h{i=h
j=j+4
o=v
goto d
}
b:return b
a:return 0
e:p= *_i32(a,uint32(g))
E= *_i32(a,uint32(p))
if E==1{goto l
}
q=g
m:e=q
goto f
l:q=p+8
goto m
g:r= *_i32(a,uint32(e))
G= *_i32(a,uint32(r))
*_i32(a,uint32(r))=G+1
goto h
j:N= *_i32(a,uint32(c))
*_i32(a,uint32(c))=N+1
goto k
}
func Fn13937(m*base.Module,l0 int32)int32{a:=m.M
var s,R,b,f,t,u,v,w,j,S,T,U,V,W,X,Y int32
var Z,x,c,y,k,z,aa,A,ab,ac,B,ad,g,ae,af,C int32
var l,ag,h,ah,ai,aj,d,D,ak,al,am,n,o,i,an,ao int32
var E,F,G,ap,H,aq,I,J,p,K,L,e,ar,as,at,au int32
var av,aw,ax,ay,az,N,O,q,P,Q,aA,r,aB,aC int32
var aD int64
_,_,_,_,_=U,Y,aa,au,av
s=0
R=m.G0
b=R-4336
m.G0=b
f=s
t=s
u= -1
h:if u!=1{goto i
}
c=f
y=t
j:k=0
if y!=0{g=k
goto c
}
z=1
*(*uint8)(unsafe.Add(a,_consts[123]))=uint8(z)
aa=28087276
A= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=A|z
*_i32(a,uint32(b)+uint32(_consts[125]))=0
*_i32(a,uint32(b)+uint32(_consts[126]))=c
ab=Fn10918(m,b+4292,b+4112)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[124]))=A
if ab==0{g=k
goto c
}
B=int32(*_u8(a,uint32(b)+uint32(_consts[125])))
if B==0{g=k
goto c
}
*_i32(a,uint32(b)+uint32(_consts[126]))=c
Fn13803(m,b+4112)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=base.B2i32(B==2)
c: *(*int32)(unsafe.Add(a,_consts[127]))=c
*_i32(a,uint32(b)+uint32(_consts[126]))=c
Fn13768(m,b+4292)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(b)+16))
if af==0{goto k
}
*_i32(a,uint32(b)+uint32(_consts[126]))=c
C=b+16
l=0
ag=m.G0
h=ag-4096
m.G0=h
ah=int32(*_u8(a,uint32(C)))
if ah==l{goto l
}
ai=Fn37794(m,C,h)
a=m.M
if ai==0{goto e
}
aj=m.G0
d=aj-160
m.G0=d
D=Fn14097(m,h,d+156,28254672,28254676,1)
a=m.M
if D== -1{goto b
}
ak= *(*int32)(unsafe.Add(a,_consts[128]))
al=Fn37762(m,D,ak,d+8,0)
a=m.M
if al== -1{goto b
}
am= *_i32(a,uint32(d)+32)
if am&61440!=16384{goto m
}
n= *_i32(a,uint32(d)+156)
o=Fn37997(m,n)
a=m.M
i= *(*int32)(unsafe.Add(a,_consts[128]))
an=int32(*_u8(a,uint32(i)))
if an!=46{goto f
}
ao=int32(*_u8(a,uint32(i)+1))
if ao!=0{goto f
}
E=1
F=o+E
I=F
J=F
p=l
K=E
L=0
n:e=Fn38022(m,I+L+1)
a=m.M
if e==0{goto o
}
ar=47
*_u8(a,uint32(e))=uint8(ar)
as=Fn37991(m,e+1,n)
a=m.M
if p!=0{goto p
}
q:if K==0{goto r
}
s:av=27962932
aw= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=e
ax=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
if ax!=0{goto t
}
u:ay=1
*(*uint8)(unsafe.Add(a,_consts[129]))=uint8(ay)
b:m.G0=d+160
e:m.G0=h+4096
k:m.G0=b+4336
return g
a:az=int32(m.ExcTag)
aD=int64(m.ExcVals[0])
m.ExcPending=0
if az==0{goto v
}
m.ExcPending=1
w:return 0
i:v=0
*_u8(a,uint32(b)+16)=uint8(v)
*_i32(a,uint32(b)+uint32(_consts[126]))=f
w=b+16
j= *(*int32)(unsafe.Add(a,_consts[100]))
if w==v{goto x
}
T=Fn37997(m,j)
a=m.M
if 4095<uint32(T+1){goto y
}
U=Fn37991(m,w,j)
a=m.M
d: *_i32(a,uint32(b)+uint32(_consts[126]))=f
V= *_i32(a,uint32(l0)+uint32(_consts[130]))
Fn13761(m,b+4292,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=1
*_u8(a,uint32(b)+uint32(_consts[131]))=uint8(X)
Y=28089328
Z= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=b+4128
x=b+12
if x==0{goto z
}
*_i32(a,uint32(b)+uint32(_consts[132]))=1
*_i32(a,uint32(b)+uint32(_consts[133]))=x
c=Z
y=0
goto j
x:S=Fn37993(m,j)
a=m.M
if S!=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[90]))=48
goto d
y: *(*int32)(unsafe.Add(a,_consts[90]))=68
goto d
z:base.Wasm_trap_unreachable()
for{}
l: *(*int32)(unsafe.Add(a,_consts[90]))=44
goto e
m: *(*int32)(unsafe.Add(a,_consts[90]))=54
goto b
f:G=o+1
ap=int32(*_u8(a,uint32(n)))
H=base.B2i32(ap!=0)
aq=Fn37997(m,i)
a=m.M
I=G+H
J=G
p=H
K=l
L=aq
goto n
o: *(*int32)(unsafe.Add(a,_consts[90]))=48
goto b
p:at=47
*_u8(a,uint32(e+J))=uint8(at)
goto q
r:au=Fn37991(m,as+o+p,i)
a=m.M
goto s
t:Fn38023(m,aw)
a=m.M
goto u
v:N=int32(aD)
m.G0=b
O= *_i32(a,uint32(N+4))
q= *_i32(a,uint32(N))
P=b+12
Q= *_i32(a,uint32(q)+4)
if Q==0{goto g
}
if P==0{goto g
}
aA= *_i32(a,uint32(q))
if aA==P{goto A
}
r=0
B:if r!=0{goto C
}
Fn14365(m,q,O)
a=m.M
aC=m.ExcPending
if aC!=0{goto w
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
A:r=Q
goto B
C:aB= *_i32(a,uint32(b)+uint32(_consts[126]))
f=aB
t=O
u=r
goto h
}
func Fn14031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,h,g,B,p,q,r,C,i,b,D,E,j,F,G,H int32
var I,J,s,t,u,K,k,c,L,N,v,O,l,P,Q,R int32
var S,T,f,n,w,U,x,V,e,W,y,X,o,Y,z,Z int32
var aa,d int32
A=m.G0
h=A-144
m.G0=h
g= -1
if l0<0{goto j
}
B= *(*int32)(unsafe.Add(a,_consts[134]))
if B<=l0{goto k
}
p= *(*int32)(unsafe.Add(a,_consts[135]))
if p==0{goto l
}
q=p+l0*20
r= *_i32(a,uint32(q))
if 0<=r{i=r
goto f
}
C=int32(*_u8(a,uint32(q)+8))
if C!=1{i=l0
goto f
}
*(*int32)(unsafe.Add(a,_consts[90]))=8
i= -1
f:b=i
c:if b<0{d=g
goto a
}
D= *(*int32)(unsafe.Add(a,_consts[136]))
if b<D{goto m
}
n:if 2<uint32(b){goto d
}
G=Fn14066(m,b,h)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{goto d
}
I= *_i32(a,uint32(h)+24)
if I&61440!=49152{goto d
}
if l3&1!=0{goto o
}
if b<0{goto p
}
J= *(*int32)(unsafe.Add(a,_consts[134]))
if J<=b{goto q
}
s= *(*int32)(unsafe.Add(a,_consts[135]))
if s==0{goto r
}
t=s+b*20
u= *_i32(a,uint32(t))
if 0<=u{k=u
goto g
}
K=int32(*_u8(a,uint32(t)+8))
if K!=1{k=b
goto g
}
*(*int32)(unsafe.Add(a,_consts[90]))=8
k= -1
g:c=k
e:if c<0{d=g
goto a
}
L= *(*int32)(unsafe.Add(a,_consts[136]))
if L<=c{goto h
}
N= *(*int32)(unsafe.Add(a,_consts[137]))
v=N+c*12
O=int32(*_u8(a,uint32(v)))
if O!=1{goto h
}
l=0
P=Fn14032(m,v,c,l1,l2,l,l,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
d=P
a:m.G0=h+144
return d
j:b=l0
goto c
k:b=l0
goto c
l:b=l0
goto c
s:Y=int32(*_u8(a,uint32(j)+2))
if Y==1{goto t
}
z=0
Z=Fn14032(m,j,b,l1,l2,l3,z,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
d=Z
goto a
m:E= *(*int32)(unsafe.Add(a,_consts[137]))
j=E+b*12
F=int32(*_u8(a,uint32(j)))
if F!=0{goto s
}
goto n
d:V=m.G0
e=V-16
m.G0=e
if 4<=uint32(l3){goto u
}
*_i32(a,uint32(e)+12)=l2
*_i32(a,uint32(e)+8)=l1
W=m.Wasi_snapshot_preview1.Sock_recv(m,b,e+8,int32(1),l3,e+4,e+2)
a=m.M
y=W&65535
if y!=0{goto v
}
X= *_i32(a,uint32(e)+4)
o=X
i:m.G0=e+16
d=o
goto a
b:return 0
o: *(*int32)(unsafe.Add(a,_consts[90]))=6
d=g
goto a
p:c=b
goto e
q:c=b
goto e
r:c=b
goto e
h:if l2!=0{goto w
}
x:T=m.G0
f=T-16
m.G0=f
*_i32(a,uint32(f)+12)=l2
*_i32(a,uint32(f)+8)=l1
n=Fn37748(m,c,f+8,1,f+4)
a=m.M
if n!=0{goto y
}
U= *_i32(a,uint32(f)+4)
x=U
z:m.G0=f+16
d=x
goto a
w:R=Fn14033(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{d=g
goto a
}
goto x
y:if n==76{goto A
}
w=n
B: *(*int32)(unsafe.Add(a,_consts[90]))=w
x= -1
goto z
A:w=8
goto B
u: *(*int32)(unsafe.Add(a,_consts[90]))=58
o= -1
goto i
v: *(*int32)(unsafe.Add(a,_consts[90]))=y
o= -1
goto i
t: *(*int32)(unsafe.Add(a,_consts[90]))=57
d=g
goto a
}
func Fn14273(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,v,h,i,w,x,y,z,A,j,B,C,D int32
var E,F,G,H,I,J,K,k,l,n,L,d,N,o,O,p int32
var b,q,P,r,Q,s,t,u,R int32
var S,T int64
_,_,_,_=x,z,B,D
e= *(*int32)(unsafe.Add(a,_consts[138]))
if l0<e{goto c
}
f=e
d:g=0
if g<=l0{goto e
}
c=g
f:v= *(*int32)(unsafe.Add(a,_consts[139]))
if c==v{goto g
}
Fn14252(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn14253(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[139]))=c
H= *(*int32)(unsafe.Add(a,_consts[138]))
if c<H{goto h
}
k= *(*int32)(unsafe.Add(a,_consts[140]))
if k!=0{goto i
}
l=9844351
j:n=l
k:Fn14251(m,n,-1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[141]))
if d<=0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[142]))
o= *(*int32)(unsafe.Add(a,_consts[139]))
O= *(*int32)(unsafe.Add(a,_consts[138]))
p= *(*int32)(unsafe.Add(a,_consts[143]))
b=p
q=d
l:if O<=o{goto m
}
P= *_i32(a,uint32(N+o<<2))
r=P
n:Q= *_i32(a,uint32(b))
if r!=Q{goto o
}
t=d-1
*(*int32)(unsafe.Add(a,_consts[141]))=t
S= *_i64(a,uint32(b+4))
*(*int64)(unsafe.Add(a,_consts[144]))=S
u=p+t*12
T= *_i64(a,uint32(u))
*_i64(a,uint32(b))=T
R= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b+8))=R
b:return
c:f=l0
goto d
e:c=f
goto f
g:h= *(*int32)(unsafe.Add(a,_consts[145]))
i= *(*int32)(unsafe.Add(a,_consts[146]))
if i!=0{goto p
}
q:z=Fn37926(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[147]))
B=Fn37942(m,7,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn37926(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
p:w= *(*int32)(unsafe.Add(a,_consts[148]))
x=Fn37951(m,w,1,i,h)
a=m.M
y=m.ExcPending
if y==0{*(*int32)(unsafe.Add(a,_consts[146]))=0
goto q
}
a:return
h:I= *(*int32)(unsafe.Add(a,_consts[142]))
J= *_i32(a,uint32(I+c<<2))
K= *_i32(a,uint32(J))
n=K
goto k
i:l=k
goto j
m:r=0
goto n
o:s=q-1
if s==0{goto b
}
b=b+12
q=s
goto l
}
func Fn14301(m*base.Module,l0 int32){a:=m.M
var i,v,w,x,c,y,j,z,A,B,C,D,f,d,E,F int32
var G,k,H,b,l,g,n,I,J,e,o,p,K,h,L,q int32
var N,O,P,Q,R,S,T,U,V,W,r,X,Y,s,t int32
var Z,u int64
_,_=T,V
i=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
c=x-16
m.G0=c
y=int32(*_u8(a,uint32(l0)+8))
switch y-6{case 0:goto e
case 1:goto f
default:}
g:m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+8)=t
*_i32(a,uint32(l0))=s
goto g
f:f= *_i32(a,uint32(l0))
d=Fn11413(m,56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(f)+24)
Fn13253(m,d,F,8150,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k= *_i32(a,uint32(f)+20)
if k!=0{goto h
}
i:Fn13803(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(d))=2
Y= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=Y|64
s=d
t=7
goto c
e:j= *_i32(a,uint32(l0))
z= *_i32(a,uint32(j)+16)
A= *(*int32)(unsafe.Add(a,_consts[149]))
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,j+20,z,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13803(m,l0)
a=m.M
D=m.ExcPending
if D==0{s=B
t=6
goto c
}
a:return
h:H= *_i32(a,uint32(f)+16)
b=H
l=i
g=i
n=k
j:I=int32(*_u8(a,uint32(f)+8))
if I&4!=0{goto k
}
J= *_i32(a,uint32(b)+24)
Z= *_i64(a,uint32(b)+16)
e=J
o=g
u=Z
p=b+32
l:K=int32(*_u8(a,uint32(b)+8))
if K==0{goto b
}
h= *_i32(a,uint32(b))
L= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=q
*_i32(a,uint32(c)+4)=L
*_i32(a,uint32(c))=h
if q&65280!=0{goto m
}
n:Fn14301(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if e!=0{goto o
}
V=Fn13300(m,d,u,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:r=n-1
if r!=0{b=p
l=e
g=o
n=r
goto j
}
goto i
k:e=l
o=g+1
u=base.I64_extend_i32_u(g)
p=b+16
goto l
m:N= *_i32(a,uint32(h))
*_i32(a,uint32(h))=N+1
goto n
o:P= *_i32(a,uint32(e)+16)
Q= *(*int32)(unsafe.Add(a,_consts[149]))
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,e+20,P,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn13285(m,d,R,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn14785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,X,D,a3,Y,a4,Z,aa,ab,E,ac,k,a5,ad,ae,af int32
var l,ag,F,e,ah,ai,aj,ak,G,H,I,n,J,al,am,K int32
var L,an,ao,N,ap,aq,a6,o,p,q,r,s,a7,g,O,t int32
var ar,u,v,w,as,a8,b,x,c,at,a9,y,au,ba,z,av int32
var bb,A,aw,bc,ax,bd,ay,be,az,bf,B,aA,bg,aB,bh,aC int32
var bi,aD,bj,aE,bk,aF,bl,aG,bm,aH,bn,aI,bo,aJ,aK,d int32
var aL,aM,P,aN,bp,aO,bq,Q,aP,aQ,aR,f,br,h,aS,bs int32
var i,bt,aT,bu,bv,aU,bw,bx,aV,by,aW,aX,R,S,j,bz int32
var bA,bB,bC,T,U,aY,V,aZ,a0,bD,a1,W,a2 int32
if uint32(l3)<=1499{goto c
}
if l4&3!=0{goto d
}
if uint32(l5)<4096{goto e
}
aq=0
a6= *_i32(a,uint32(l1))
o=a6<<2+4
if l3==aq{goto f
}
p=l2+l3
base.MemoryFill(m,l4,int32(0),int32(4096))
if l3<20{goto g
}
q=l4+3072
r=l4+2048
s=l4+1024
a7= *_i32(a,uint32(l2))
g=a7
O=aq
h:t=l2+O
ar=4
u= *_i32(a,uint32(t+ar))
v=255
w=2
as=l4+g&v<<(uint(w)%32)
a8= *_i32(a,uint32(as))
b=1
*_i32(a,uint32(as))=a8+b
x=6
c=1020
at=s+int32(uint32(g)>>(uint(x)%32))&c
a9= *_i32(a,uint32(at))
*_i32(a,uint32(at))=a9+b
y=14
au=r+int32(uint32(g)>>(uint(y)%32))&c
ba= *_i32(a,uint32(au))
*_i32(a,uint32(au))=ba+b
z=22
av=q+int32(uint32(g)>>(uint(z)%32))&c
bb= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bb+b
A= *_i32(a,uint32(t+8))
aw=l4+u&v<<(uint(w)%32)
bc= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bc+b
ax=s+int32(uint32(u)>>(uint(x)%32))&c
bd= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=bd+b
ay=r+int32(uint32(u)>>(uint(y)%32))&c
be= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=be+b
az=q+int32(uint32(u)>>(uint(z)%32))&c
bf= *_i32(a,uint32(az))
*_i32(a,uint32(az))=bf+b
B= *_i32(a,uint32(t+12))
aA=l4+A&v<<(uint(w)%32)
bg= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=bg+b
aB=s+int32(uint32(A)>>(uint(x)%32))&c
bh= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=bh+b
aC=r+int32(uint32(A)>>(uint(y)%32))&c
bi= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=bi+b
aD=q+int32(uint32(A)>>(uint(z)%32))&c
bj= *_i32(a,uint32(aD))
*_i32(a,uint32(aD))=bj+b
aE=16
bk= *_i32(a,uint32(t+aE))
aF=l4+B&v<<(uint(w)%32)
bl= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=bl+b
aG=s+int32(uint32(B)>>(uint(x)%32))&c
bm= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=bm+b
aH=r+int32(uint32(B)>>(uint(y)%32))&c
bn= *_i32(a,uint32(aH))
*_i32(a,uint32(aH))=bn+b
aI=q+int32(uint32(B)>>(uint(z)%32))&c
bo= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=bo+b
aJ=O+aE
aK=l2+aJ
if uint32(aK+ar)<uint32(p-15){g=bk
O=aJ
goto h
}
d=aK
i:if uint32(p)<=uint32(d){goto a
}
aL=p-d
aM=aL&3
if aM!=0{goto j
}
aR=d
k:if 4294967292<uint32(d-p){goto a
}
f=aR
l:br=int32(*_u8(a,uint32(f)))
h=2
aS=l4+br<<(uint(h)%32)
bs= *_i32(a,uint32(aS))
i=1
*_i32(a,uint32(aS))=bs+i
bt=int32(*_u8(a,uint32(f+i)))
aT=l4+bt<<(uint(h)%32)
bu= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=bu+i
bv=int32(*_u8(a,uint32(f+h)))
aU=l4+bv<<(uint(h)%32)
bw= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=bw+i
bx=int32(*_u8(a,uint32(f+3)))
aV=l4+bx<<(uint(h)%32)
by= *_i32(a,uint32(aV))
*_i32(a,uint32(aV))=by+i
aW=f+4
if aW!=d+aL{f=aW
goto l
}
a:aX=0
R=aX
S=aX
m:j=l4+S
bz= *_i32(a,uint32(j))
bA= *_i32(a,uint32(j+3072))
bB= *_i32(a,uint32(j+2048))
bC= *_i32(a,uint32(j+1024))
T=bz+(bA+(bB+bC))
*_i32(a,uint32(j))=T
if uint32(R)<uint32(T){goto n
}
U=R
o:aY=S+4
if aY!=1024{R=U
S=aY
goto m
}
V=l4+1020
aZ=256
p:a0=aZ-1
bD= *_i32(a,uint32(V))
if bD==0{V=V-4
aZ=a0
goto p
}
*_i32(a,uint32(l1))=a0
if o!=0{goto q
}
r:a1=U
s:W=a1
b:return W
t:a2=0
*_i32(a,uint32(l1))=a2
return a2
c:C= *_i32(a,uint32(l1))
X=C<<2+4
if X!=0{goto u
}
v:if l3==0{goto t
}
D=l2
w:a3=int32(*_u8(a,uint32(D)))
Y=l0+a3<<2
a4= *_i32(a,uint32(Y))
Z=1
*_i32(a,uint32(Y))=a4+Z
aa=D+Z
if uint32(aa)<uint32(l2+l3){D=aa
goto w
}
ab=2
E=l0+C<<(uint(ab)%32)
ac=C+ab
x:k=ac-1
a5= *_i32(a,uint32(E))
if a5==0{E=E-4
ac=k
goto x
}
ad=k-1
*_i32(a,uint32(l1))=ad
ae=3
af=k&ae
l=0
if uint32(ae)<=uint32(ad){goto y
}
al=l
am=l
z:K=am
L=l0+al<<2
an=af
A:ao= *_i32(a,uint32(L))
if uint32(K)<uint32(ao){goto B
}
N=K
C:ap=an-1
if ap!=0{K=N
L=L+4
an=ap
goto A
}
W=N
goto b
u:base.MemoryFill(m,l0,int32(0),X)
goto v
y:ag=l
F=l
e=l0
D:ah= *_i32(a,uint32(e+12))
ai= *_i32(a,uint32(e+8))
aj= *_i32(a,uint32(e+4))
ak= *_i32(a,uint32(e))
if uint32(F)<uint32(ak){goto E
}
G=F
F:if uint32(G)<uint32(aj){goto G
}
H=G
H:if uint32(H)<uint32(ai){goto I
}
I=H
J:if uint32(I)<uint32(ah){goto K
}
n=I
L:J=ag+4
if k&-4!=J{ag=J
F=n
e=e+16
goto D
}
if af==0{W=n
goto b
}
al=J
am=n
goto z
E:G=ak
goto F
G:H=aj
goto H
I:I=ai
goto J
K:n=ah
goto L
B:N=ao
goto C
d:return-1
e:return-66
M:a1=0
goto s
f:if o!=0{goto N
}
O: *_i32(a,uint32(l1))=0
goto M
N:base.MemoryFill(m,l0,int32(0),o)
goto O
g:d=l2
goto i
j:P=d
aN=aM
P:bp=int32(*_u8(a,uint32(P)))
aO=l4+bp<<2
bq= *_i32(a,uint32(aO))
Q=1
*_i32(a,uint32(aO))=bq+Q
aP=P+Q
aQ=aN-Q
if aQ!=0{P=aP
aN=aQ
goto P
}
aR=aP
goto k
n:U=T
goto o
q:base.MemoryCopy(m,l0,l4,o)
goto r
}
func Fn15177(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,r,s,t,u,v,e,w,x,f,y,z,g,A,B int32
var C,D,h,i,j,k,E,F,l,G,H,I,b,J,n,K int32
var O,P,Q,R,S,T,L,o,p,N,U,d int32
c=0
if l0==c{d=c
goto a
}
if l1==0{d=c
goto a
}
q= *_i32(a,uint32(l0)+4)
if q==0{d=c
goto a
}
r= *_i32(a,uint32(l0)+16)
s=base.I32_rotl(r,int32(15))
t=r^15104
u=int32(*_u8(a,uint32(l1)))
if u!=0{goto e
}
g=t
A=s
f:B= *_i32(a,uint32(l0))
C=g*81
D=7
h=5
i=base.I32_rotl(C+base.I32_rotl(A+g*9,D)*h,D)*h
j=i^C+base.I32_rotl(i,int32(14))
k=j^i+base.I32_rotl(j,int32(26))
E=k^j+base.I32_rotl(k,h)
F=E^k+base.I32_rotl(E,int32(24))
l=q-1
G=F&l
H=B+G*20
I= *_i32(a,uint32(H))
if I==0{d=c
goto a
}
b=H
J=I
n=0
g:if J!=F|-2147483648{goto b
}
K= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(l0)+12)
if O==0{goto c
}
if l1!=K{goto c
}
P= *_i32(a,uint32(b)+8)
if P!=0{goto c
}
Q= *_i32(a,uint32(b)+12)
if Q==0{goto d
}
c:R=Fn37990(m,K,l1)
a=m.M
if R!=0{goto b
}
S= *_i32(a,uint32(b)+8)
if S!=0{goto b
}
T= *_i32(a,uint32(b)+12)
if T==0{goto d
}
b:L=n+(G+1)
if L&l!=0{goto h
}
o=B
i:p= *_i32(a,uint32(o))
if p==0{d=c
goto a
}
N=n+1
if uint32(N)<=uint32((L-p)&l){b=o
J=p
n=N
goto g
}
d=c
a:return d
e:v=u
e=l1+1
w=t
x=s
j:f=(w+v&255)*9
y=base.I32_rotl(f+x,int32(7))*5
z=int32(*_u8(a,uint32(e)))
if z!=0{v=z
e=e+1
w=f
x=y
goto j
}
g=f
A=y
goto f
k:U= *_i32(a,uint32(b)+16)
d=U
goto a
d:goto k
h:o=b+20
goto i
}
func Fn15206(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,f,g,x,d,h,y,i,j,k,v,z,A,l,n,o int32
var B,p,q,r,w,C,D,s,t,e,u,a int32
_=x
if l1==0{goto e
}
switch l0-47{case 0,15:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto f
default:}
if l0==32{goto b
}
f:if l0<=255{goto g
}
g=1
x=24055140
d=0
if uint32(l0)<=65535{goto h
}
o= *(*int32)(unsafe.Add(c,_consts[150]))
if o==0{e=d
goto c
}
if o<=0{e=d
goto c
}
B= *(*int32)(unsafe.Add(c,_consts[151]))
p=o-1
q=d
i:r=int32(uint32(p+q)>>1)
w=B+r<<3
C= *(*int32)(unsafe.Add(c,uint32(w)))
if uint32(l0)<uint32(C){goto j
}
D= *(*int32)(unsafe.Add(c,uint32(w)+4))
if uint32(l0)<=uint32(D){goto k
}
s=p
t=r+1
l:if t<=s{p=s
q=t
goto i
}
m:e=0
c:u=e
d:if u!=0{a=g
goto a
}
if l0==12295{a=g
goto a
}
if uint32(l0-19968)<20902{a=g
goto a
}
if uint32(l0-12321)<9{a=g
goto a
}
b:a=0
a:return a
e:switch l0-47{case 0,15:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto n
default:}
if l0==32{goto b
}
n:b=1
if uint32(l0&-33-65)<26{a=b
goto a
}
if l0==58{a=b
goto a
}
if l0==95{a=b
goto a
}
if uint32(l0-65536)<917504{a=b
goto a
}
if uint32(l0-65008)<526{a=b
goto a
}
if uint32(l0-63744)<1232{a=b
goto a
}
if uint32(l0-12289)<43007{a=b
goto a
}
if uint32(l0-11264)<1008{a=b
goto a
}
if uint32(l0-8304)<288{a=b
goto a
}
if l0&-2==8204{a=b
goto a
}
if uint32(l0-895)<7297{a=b
goto a
}
if uint32(l0-880)<14{a=b
goto a
}
if uint32(l0-248)<520{a=b
goto a
}
if uint32(l0-192)<23{a=b
goto a
}
if 31<=uint32(l0-216){goto b
}
a=b
goto a
g:f=1
if uint32(l0-192)<23{a=f
goto a
}
if uint32(l0&-33-65)<26{a=f
goto a
}
if 247<l0{a=f
goto a
}
if uint32(l0-216)<31{a=f
goto a
}
return base.B2i32(l0==95)|base.B2i32(l0==58)
h:h= *(*int32)(unsafe.Add(c,_consts[152]))
if h==0{e=d
goto c
}
if h<=0{e=d
goto c
}
y= *(*int32)(unsafe.Add(c,_consts[153]))
i=h-1
j=d
o:k=int32(uint32(i+j)>>1)
v=y+k<<2
z=int32(*(*uint16)(unsafe.Add(c,uint32(v))))
if l0<z{goto p
}
A=int32(*(*uint16)(unsafe.Add(c,uint32(v)+2)))
if uint32(l0&65535)<=uint32(A){goto q
}
l=i
n=k+1
r:if n<=l{i=l
j=n
goto o
}
goto m
p:l=k-1
n=j
goto r
q:u=1
goto d
j:s=r-1
t=q
goto l
k:u=1
goto d
}
func Fn15608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,G,e,f,H,v,c,w,g,x,y,j,z,A,I,k int32
var B,l,J,n,C,h,i,o,p,q,D,K,E,r,s,t int32
var F,L,u,N,b int32
d=0
G=m.G0
e=G-16
m.G0=e
if l0==d{goto g
}
v= *_i32(a,uint32(l1)+8)
if v!=0{goto h
}
c=9844351
i:w= *_i32(a,uint32(l1)+12)
if w!=0{goto j
}
g=9844351
k:x=int32(*_u8(a,uint32(g)))
if x==0{goto l
}
z= *_i32(a,uint32(l0)+16)
if z!=0{A=z
goto b
}
b=d
a:m.G0=e+16
return b
g:f=0
*_i32(a,uint32(e))=f
Fn15604(m,f,f,115,f,9726295,e)
a=m.M
H=m.ExcPending
if H==0{b=d
goto a
}
return 0
h:c=v
goto i
c:J= *_i32(a,uint32(l0))
n=J
m:if n<=k{b=l
goto a
}
C=n
n:h=C-1
i= *_i32(a,uint32(B+h<<2))
if i==0{goto d
}
o= *_i32(a,uint32(i)+12)
if g==o{goto e
}
if o==0{goto d
}
p=o
q=g
o:D=int32(*_u8(a,uint32(q)))
K=int32(*_u8(a,uint32(p)))
if D!=K{goto p
}
E=1
if D!=0{p=p+E
q=q+E
goto o
}
e:r= *_i32(a,uint32(i)+8)
if r==c{goto q
}
if r==0{goto f
}
s=r
t=c
r:F=int32(*_u8(a,uint32(t)))
L=int32(*_u8(a,uint32(s)))
if F!=L{goto s
}
u=1
if F!=0{s=s+u
t=t+u
goto r
}
b=u
goto a
b:I= *_i32(a,uint32(l0)+4)
k=I
B=A
l=0
goto c
t:if y!=0{A=j
goto b
}
k=d
B=j
l=1
goto c
j:g=w
goto k
l:y=int32(*_u8(a,uint32(c)))
j= *_i32(a,uint32(l0)+16)
if j!=0{goto t
}
b=base.B2i32(y==0)
goto a
u:b=l
goto a
p:if k<h{C=h
goto n
}
goto u
f:N=int32(*_u8(a,uint32(c)))
b=base.B2i32(N==0)
goto a
d:if x!=0{n=h
goto m
}
if i==0{goto f
}
goto e
q:b=1
goto a
s:b=0
goto a
}
func Fn16213(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,t,b,u,v,w,x,y,z,d,A,i,B,C,j,k int32
var l,D,n,o,p,q,e,f,E,F,g,G,r,H,s,I int32
var c,J,K,L,N,O int32
h=0
t=m.G0
b=t-48
m.G0=b
if l0==h{goto b
}
switch l1{case 0:goto e
case 1:goto d
default:}
*_i32(a,uint32(b))=8536904
Fn16140(m,l0,12,9742251,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+48
return
d:d= *_i32(a,uint32(l0)+20)
if d<=0{goto f
}
i= *_i32(a,uint32(l0)+16)
if i==0{goto g
}
B= *_i32(a,uint32(i))
switch B-1{case 0,8:goto h
default:}
g: *_i32(a,uint32(b)+32)=8922361
Fn16140(m,l0,11,9742251,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+4)
x=Fn16207(m,l0,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn16145(m,l0,x)
a=m.M
z=m.ExcPending
if z==0{goto d
}
a:return
f: *_i32(a,uint32(b)+16)=8648501
Fn16140(m,l0,23,9742251,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:j=1
k=d-j
*_i32(a,uint32(l0)+20)=k
l= *_i32(a,uint32(l0)+28)
if d!=j{goto i
}
n=h
j: *_i32(a,uint32(l0)+16)=n
o=l+k<<2
p= *_i32(a,uint32(o))
q=0
*_i32(a,uint32(o))=q
e=9844351
f= *_i32(a,uint32(p)+4)
if f==q{c=e
goto c
}
E= *_i32(a,uint32(f))
if E==0{c=e
goto c
}
F= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(F))
G= *_i32(a,uint32(g)+4)
switch G-1{case 0,1,6:goto k
default:c=e
case 17:goto l
}
c:J=Fn16187(m,l0,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn16145(m,l0,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+12)
Fn16146(m,N,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
i:D= *_i32(a,uint32(l+d<<2-8))
n=D
goto j
l:I= *_i32(a,uint32(g)+12)
c=I
goto c
k:r= *_i32(a,uint32(g)+8)
H=int32(*_u8(a,uint32(r)))
if H==32{goto m
}
s=r
n:c=s
goto c
m:s=9844351
goto n
}
func Fn16459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,l,n,o,b,p,g,q,d,r,s,t,h,u,v,w int32
var x,i,y,j,z,A,e,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,k,R,c int32
f=0
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-32
m.G0=b
if l0==0{c=f
goto b
}
p= *_i32(a,uint32(l0))
if p!=0{c=f
goto b
}
g= *_i32(a,uint32(l0)+96)
q=base.B2i32(g==1)
*_i32(a,uint32(l0)+124)=q
d= -1
if g==1{c=d
goto b
}
r= *_i32(a,uint32(l0)+56)
if r==0{goto f
}
v=int32(*_u8(a,uint32(l0)+72))
if v&1!=0{goto g
}
j= *_i32(a,uint32(l0)+168)
if 10<uint32(j){goto c
}
if int32(1)<<(uint(j)%32)&1282==0{goto c
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9133944,2705,8802328)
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
c=e
b:m.G0=b+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9133944,2684,8802328)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,20,276,h,h)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(l0)+124)=1
c=d
goto b
}
a:return 0
g: *_i32(a,uint32(l0)+52)=1
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9133944,2691,8802328)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,20,207,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+124)=1
c=d
goto b
c:C=Fn16903(m,l0,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{c=d
goto b
}
E=int32(*_u8(a,uint32(l0)+2017))
if E&1==0{goto d
}
F=Fn17176(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto d
}
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=l0
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H)+56)
*_i32(a,uint32(b)+28)=I
J=Fn16450(m,l0,b+12,10598)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+uint32(_consts[154]))
*_i32(a,uint32(l3))=L
k=J
h:Fn16455(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=k
goto b
d:N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+56)
P=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=P
goto h
}
func Fn16608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,y,z,b,k,A,B,l,i,C,D,E,n,F,G,H int32
var I,o,J,K,p,q,L,N,O,g,P,Q,R,r,d,S int32
var T,U,j,s,V,W,c,t,X,u,Y,Z,aa,v,ab,w int32
var h,ac,ad,x,e int32
f=0
if l1!= -1{g=l1
goto c
}
y= *_i32(a,uint32(l0)+60)
if y!=0{goto e
}
q= *_i32(a,uint32(l0)+1784)
L= *_i32(a,uint32(q))
N= *_i32(a,uint32(q)+20)
O=base.I32_div_s(L-N,int32(20))
g=O
c:if uint32(g)<=8{d=g
goto a
}
return 0
a:S= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(S)+116)
U= *_i32(a,uint32(T)+40)
if U&2|d==0{goto f
}
j= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(j)+960)
if s==0{e=f
goto b
}
V= *_i32(a,uint32(j)+968)
W=int32(*_u16(a,uint32(d<<1)+uint32(_consts[155])))
c=V
t=s
g:X=int32(*_u16(a,uint32(c+8)))
if W!=X{goto h
}
Y= *_i32(a,uint32(c+36))
if Y==0{e=f
goto b
}
Z= *_i32(a,uint32(c+12))
if Z==0{h=c
goto d
}
aa= *_i32(a,uint32(c+16))
v=aa&255
if uint32(v)<=14{goto i
}
w=0
j:if w==0{e=f
goto b
}
h=c
d:ac=Fn16609(m,l0,327691,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto k
}
if ac!=0{goto l
}
x=0
m:e=x
b:return e
n:P= *_i32(a,uint32(l0)+1784)
Q= *_i32(a,uint32(P)+20)
R= *_i32(a,uint32(Q)+124)
if R!=0{goto o
}
r=5
p:d=r
goto a
e:z= *_i32(a,uint32(l0)+188)
if z==0{goto q
}
b=0
r:k= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(k)+992)
if uint32(b)<uint32(A+9){goto s
}
l=0
t:i=l
u:if i!=0{goto v
}
w:n=b+1
F= *_i32(a,uint32(l0)+188)
if uint32(n)<uint32(F){b=n
goto r
}
return 0
q:return 0
x:switch b-4{case 0:goto y
case 1:goto n
default:g=b
goto c
}
s:if!(9<=uint32(b)){l=b<<3+24110704
goto t
}
B= *_i32(a,uint32(k)+220)
i=B+b<<3-72
goto u
v:C= *_i32(a,uint32(l0)+608)
D= *_i32(a,uint32(C)+20)
E= *_i32(a,uint32(i)+4)
if D&E!=0{goto x
}
goto w
y:G= *_i32(a,uint32(l0)+608)
H= *_i32(a,uint32(G)+20)
if H==32{goto z
}
I= *_i32(a,uint32(l0)+1784)
o= *_i32(a,uint32(I)+20)
J= *_i32(a,uint32(o)+124)
if J!=0{goto A
}
K= *_i32(a,uint32(o)+104)
if K!=0{goto B
}
p=4
C:d=p
goto a
z:d=4
goto a
A:d=6
goto a
B:p=5
goto C
o:r=6
goto p
f:h=24122052
goto d
h:u=t-1
if u!=0{c=c+60
t=u
goto g
}
e=f
goto b
i:ab= *_i32(a,uint32(j+v<<2)+840)
w=ab
goto j
k:return 0
l:x=h
goto m
}
func Fn17285(m*base.Module,l0 int32){a:=m.M
var f,g,d,b,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,e,P,Q,c,R int32
if l0!=0{goto c
}
d:return
c:f= *_i32(a,uint32(l0)+20)
Fn18829(m,f,9119283,262)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
d= *_i32(a,uint32(l0))
if d!=0{goto e
}
f:Fn18829(m,l0,9119283,182)
a=m.M
R=m.ExcPending
if R==0{goto d
}
a:return
e:b=d
g:h= *_i32(a,uint32(b))
if h!=0{goto h
}
i:j= *_i32(a,uint32(b)+20)
if j!=0{goto j
}
k:l= *_i32(a,uint32(b)+40)
if l!=0{goto l
}
m:o= *_i32(a,uint32(b)+60)
if o!=0{goto n
}
o:q= *_i32(a,uint32(b)+80)
if q!=0{goto p
}
q:s= *_i32(a,uint32(b)+100)
if s!=0{goto r
}
s:u= *_i32(a,uint32(b)+120)
if u!=0{goto t
}
u:w= *_i32(a,uint32(b)+140)
if w!=0{goto v
}
w:y= *_i32(a,uint32(b)+160)
if y!=0{goto x
}
y:A= *_i32(a,uint32(b)+180)
if A!=0{goto z
}
A:C= *_i32(a,uint32(b)+200)
if C!=0{goto B
}
C:E= *_i32(a,uint32(b)+220)
if E!=0{goto D
}
E:G= *_i32(a,uint32(b)+240)
if G!=0{goto F
}
G:I= *_i32(a,uint32(b)+260)
if I!=0{goto H
}
I:K= *_i32(a,uint32(b)+280)
if K!=0{goto J
}
K:N= *_i32(a,uint32(b)+300)
if N!=0{goto L
}
b:e= *_i32(a,uint32(l0))
P= *_i32(a,uint32(e)+324)
*_i32(a,uint32(l0)+4)=P
Fn18829(m,e,9119283,310)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=c
if c!=0{b=c
goto g
}
goto f
h:Fn17305(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto i
j:Fn17305(m,b+20)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto k
l:Fn17305(m,b+40)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto m
n:Fn17305(m,b+60)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto o
p:Fn17305(m,b+80)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto q
r:Fn17305(m,b+100)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto s
t:Fn17305(m,b+120)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto u
v:Fn17305(m,b+140)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto w
x:Fn17305(m,b+160)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto y
z:Fn17305(m,b+180)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto A
B:Fn17305(m,b+200)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto C
D:Fn17305(m,b+220)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto E
F:Fn17305(m,b+240)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto G
H:Fn17305(m,b+260)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto I
J:Fn17305(m,b+280)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto K
L:Fn17305(m,b+300)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn18242(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,u,c,e,k,v,w,x,l,y,f,z,A,B,g,C int32
var n,D,E,F,o,G,b,h,H,i,I,J,K,p,L,q int32
var N,O,P,Q,r,R,s,S,T,U,V,d,W,X,Y,t int32
j=0
u=m.G0
c=u-16
m.G0=c
*_i32(a,uint32(c)+12)=j
e= *_i32(a,uint32(l1)+12)
k= -1
v= *_i32(a,uint32(l1)+32)
if v==j{goto c
}
w= *_i32(a,uint32(e)+8)
if w==0{goto c
}
x= *_i32(a,uint32(e)+12)
if x==0{goto c
}
l=0
y= *_i32(a,uint32(e)+16)
if y==l{b=l
h=k
goto d
}
f=Fn17051(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f==0{goto e
}
n=Fn18235(m,e,f+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(f))=n
if 0<n{b=f
h=16
goto d
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9128802,108,8982937)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
Fn17930(m,10,524301,o,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=f
b:W= *_i32(a,uint32(c)+12)
Fn18829(m,W,9128802,138)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17052(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=0
f:m.G0=c+16
return t
d:H= *_i32(a,uint32(e)+64)
i=Fn17002(m,H,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if i==0{goto g
}
q=Fn17111(m,i,c+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17052(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q<=0{goto h
}
s=Fn19055(m,116)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s==0{d=b
goto b
}
T= *_i32(a,uint32(c)+12)
U=Fn20006(m,l0,s,h,b,T,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{t=1
goto f
}
d=b
goto b
c:b=0
h=k
goto d
a:return 0
e:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9128802,103,8982937)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=0
Fn17930(m,10,524301,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=g
goto b
g:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9128802,118,8982937)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=0
Fn17930(m,10,524301,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=b
goto b
h:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9128802,126,8982937)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=0
Fn17930(m,10,524301,r,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=b
goto b
}
func Fn18247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,q,c,i,r,s,t,j,u,b,v,w,x,e,y,z int32
var k,A,B,C,l,D,E,F,f,G,H,I,n,J,g,K int32
var L,N,O,o,P,Q,R,S,T,U,V,W,d,X,p int32
h=0
q=m.G0
c=q-16
m.G0=c
*_i32(a,uint32(c)+12)=h
i= *_i32(a,uint32(l1)+12)
if i!=0{goto c
}
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9128802,170,8973100)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j=0
Fn17930(m,10,101,j,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=h
b:Fn17052(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p=0
e:m.G0=c+16
return p
f:b=Fn17051(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto g
}
z= *_i32(a,uint32(l1)+12)
k=Fn18235(m,z,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b))=k
if k<=0{goto h
}
*_i32(a,uint32(b)+4)=16
E= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(E)+68)
f=Fn17002(m,F,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if f==0{goto i
}
g=Fn17111(m,f,c+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17055(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if g<=0{goto j
}
Q=Fn19055(m,116)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c)+12)
T=Fn17072(m,l0,Q,16,b,S,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{p=1
goto e
}
V= *_i32(a,uint32(c)+12)
Fn18831(m,V,g,9128802,207)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=b
goto b
c:r= *_i32(a,uint32(i)+68)
if r!=0{goto f
}
goto d
a:return 0
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9128802,177,8973100)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=0
Fn17930(m,10,524301,e,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=e
goto b
h:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9128802,183,8973100)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
Fn17930(m,10,524301,l,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=b
goto b
i:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9128802,192,8973100)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=0
Fn17930(m,10,109,n,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=b
goto b
j:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9128802,201,8973100)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
Fn17930(m,10,109,o,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=b
goto b
}
func Fn18501(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,D,E,F,p,q,G,H,r,I,J,s,t,u,K,g int32
var v,h,L,w,i,N,d,c,O,P,Q,j,x,y,e,R int32
var f,k,S,l,T,z,A,U,B,V,C,n,b int32
o=Fn18496(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if o<=0{b=o
goto a
}
if l0==1{goto f
}
r=Fn18496(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if r<=0{b=r
goto a
}
if l0!=8{d=l3
goto c
}
J= *_i32(a,uint32(l2)+4)
if J!=1{d=l3
goto c
}
g:s= -2
t= *_i32(a,uint32(l3)+4)
if t==0{b=s
goto a
}
u= *_i32(a,uint32(l2)+20)
K= *_i32(a,uint32(l3))
if u!=K{goto h
}
w=l3
i=t
i: *_i32(a,uint32(l2)+24)=i
N=Fn37997(m,i)
a=m.M
*_i32(a,uint32(l2)+20)=N
d=w
c:c=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if c<=0{b=c
goto a
}
switch l0-2{case 0:goto j
default:b=c
case 5:goto k
}
a:return b
b:return 0
f:E= *_i32(a,uint32(l2)+4)
if E!=0{goto l
}
F= *_i32(a,uint32(l2)+20)
if F== -2{goto m
}
p=2
n: *_i32(a,uint32(l2)+4)=p
q=Fn18496(m,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if q<=0{b=q
goto a
}
H= *_i32(a,uint32(l2)+4)
if H==2{goto g
}
d=l3
goto c
l:return 0
m: *_i32(a,uint32(l2)+20)=50
*_i32(a,uint32(l2)+24)=l2+40
p=1
goto n
h:g=l3
o:v= *_i32(a,uint32(g+12))
if v==0{b=s
goto a
}
h=g+8
L= *_i32(a,uint32(h))
if u!=L{g=h
goto o
}
w=h
i=v
goto i
p: *_i32(a,uint32(l2)+20)= -2
b=c
goto a
d:j= -1
*_i32(a,uint32(l2)+20)=j
x= *_i32(a,uint32(d)+4)
if x==0{n=j
goto e
}
y=x
e=d
q:R= *_i32(a,uint32(l2)+24)
f=R
k=y
r:S=int32(*_i8(a,uint32(f)))
l=Fn18778(m,S)
a=m.M
T=int32(*_i8(a,uint32(k)))
z=Fn18778(m,T)
a=m.M
if l!=z{B=z
goto s
}
A=1
U=int32(*_u8(a,uint32(f)))
if U!=0{f=f+A
k=k+A
goto r
}
B=l
s:if l-B==0{goto t
}
C= *_i32(a,uint32(e+12))
if C!=0{y=C
e=e+8
goto q
}
n=j
e: *_i32(a,uint32(l2)+24)=0
return n
j:Q= *_i32(a,uint32(l2)+4)
if Q!=1{b=c
goto a
}
goto d
k:P= *_i32(a,uint32(l2)+4)
switch P-1{case 0:goto p
case 1:goto d
default:b=c
goto a
}
t:V= *_i32(a,uint32(e))
*_i32(a,uint32(l2)+20)=V
n=1
goto e
}
func Fn18512(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,n,T,aE,v,aF,w,aG,aH,h,aI,U,b,x,V,y int32
var W,z,X,A,Y,B,Z,aa,C,ab,D,ac,c,d,f,i int32
var aJ,E,o,p,F,ad,G,ae,af,H,q,r,I,ag,ah,ai int32
var J,s,K,aj,L,ak,al,N,e,g,aK,am,aL,j,aM,an int32
var ao,t,aN,aO,aP,O,aQ,u,k,P,ap,aq,ar,aR,as,at int32
var au,av,aw,Q,ax,ay,az,aA,aS,aB,R,aC,S,aT,l int32
_=aG
aD=m.G0
n=aD-16
m.G0=n
T=Fn18496(m,l0,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto e
}
if T<=0{l=T
goto b
}
v= *_i32(a,uint32(l2)+4)
if l0==1{goto k
}
if l0!=8{goto c
}
if v!=1{goto c
}
l:w= *_i32(a,uint32(l2)+20)
if uint32(w)<=4294967292{goto m
}
h=l2+40
aI=int32(*_u8(a,uint32(w)+uint32(_consts[156])))
U=3
b= *_i32(a,uint32(aI<<(uint(U)%32))+uint32(_consts[157]))
x=49
if(h^b)&U!=0{goto n
}
if b&3==0{goto o
}
V=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(h))=uint8(V)
if V==0{goto p
}
y=l2+41
W=48
z=b+1
if z&3==0{goto q
}
X=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(X)
if X==0{e=W
g=y
goto a
}
A=l2+42
Y=47
B=b+2
if B&3==0{goto r
}
Z=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(Z)
if Z==0{e=Y
g=A
goto a
}
aa=3
C=l2+43
ab=46
D=b+aa
if D&aa==0{goto s
}
ac=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(C))=uint8(ac)
if ac==0{e=ab
g=C
goto a
}
c=45
d=l2+44
f=b+4
i=1
d:if i==0{N=d
goto f
}
aJ=int32(*_u8(a,uint32(f)))
if aJ==0{goto t
}
if uint32(c)<4{q=c
r=d
I=f
goto g
}
E=c
o=d
p=f
u:F= *_i32(a,uint32(p))
ad= -2139062144
if(16843008-F|F)&ad!=ad{ag=E
ah=o
ai=p
goto v
}
*_i32(a,uint32(o))=F
G=4
ae=o+G
af=p+G
H=E-G
if 3<uint32(H){E=H
o=ae
p=af
goto u
}
q=H
r=ae
I=af
g:if q==0{N=r
goto f
}
ag=q
ah=r
ai=I
v:J=ag
s=ah
K=ai
w:aj=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(s))=uint8(aj)
if aj==0{goto x
}
L=1
ak=s+L
al=J-L
if al!=0{J=al
s=ak
K=K+L
goto w
}
N=ak
f:e=0
g=N
a:if e!=0{goto y
}
z:aK=0
*_u8(a,uint32(l2)+89)=uint8(aK)
A:am=l2+40
*_i32(a,uint32(l2)+24)=am
aL=Fn37997(m,am)
a=m.M
*_i32(a,uint32(l2)+20)=aL
c:j=Fn18495(m,l0,l1,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto e
}
if j<=0{l=j
goto b
}
an= *_i32(a,uint32(l2)+4)
if base.B2i32(l0==7)&base.B2i32(an==2)==0{goto B
}
C:ao=0
t= *_i32(a,uint32(l2)+24)
aN=Fn37990(m,t,8464842)
a=m.M
if aN==ao{O=ao
goto h
}
aO=Fn37990(m,t,8431825)
a=m.M
if aO==0{O=1
goto h
}
aP=Fn37990(m,t,8696961)
a=m.M
if aP!=0{goto D
}
O=2
h:aQ= *_i32(a,uint32(O<<3)+uint32(_consts[158]))
S=aQ
E:if l0==2{goto F
}
*_i32(a,uint32(l2)+20)=S
G: *_i32(a,uint32(l2)+24)=0
l=j
b:m.G0=n+16
return l
e:return 0
k:if v==1{goto H
}
if v==2{goto l
}
goto c
H: *_i32(a,uint32(l2)+20)=50
aF= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+36)=aF
*_i32(a,uint32(l2)+24)=l2+40
goto c
m: *_i32(a,uint32(n))=w
aG=Fn17239(m,l2+40,50,9106399,n)
a=m.M
aH=m.ExcPending
if aH!=0{goto e
}
goto A
n:q=x
r=h
I=b
goto g
o:c=x
d=h
f=b
i=1
goto d
p:e=x
g=h
goto a
q:c=W
d=y
f=z
i=1
goto d
r:c=Y
d=A
f=B
i=1
goto d
s:c=ab
d=C
f=D
i=1
goto d
t:e=c
g=d
goto a
x:e=J
g=s
goto a
y:base.MemoryFill(m,g,int32(0),e)
goto z
B:if l0!=2{l=j
goto b
}
if an!=1{l=j
goto b
}
goto C
D:u=t
i:k=u+1
P=int32(*_i8(a,uint32(u)))
ap=P&255
if ap==32{u=k
goto i
}
if 4294967290<uint32(P-14){u=k
goto i
}
aq=1
switch ap-43{case 0:ar=aq
goto j
default:case 2:goto I
}
as=k-1
at=P
au=aq
J:av=0
aw=at-48
if uint32(aw)<=9{goto K
}
R=av
L:if au!=0{goto M
}
aC=R
N:S=aC
goto E
j:aR=int32(*_i8(a,uint32(k)))
as=k
at=aR
au=ar
goto J
I:ar=0
goto j
K:Q=as+1
ax=aw
ay=av
O:az=10
aA=ay*az-ax
aS=int32(*_i8(a,uint32(Q)))
aB=aS-48
if uint32(aB)<uint32(az){Q=Q+1
ax=aB
ay=aA
goto O
}
R=aA
goto L
M:aC=0-R
goto N
F:aT= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(aT))=S
goto G
}
func Fn18579(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,r,g,h,i,j,k,c,e,l,s,t,b,u,n,v int32
var w,x,o,y,z,A,p,B,C,D,q,E,F,G,H,f int32
d=Fn18392(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if l2==0{c=l1
goto b
}
if d==1172{goto d
}
if d==408{goto d
}
c=l1
b:e=0
if l0==e{f=e
goto e
}
l=0
s=Fn18561(m,l0,c,l,-1,l)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if s==0{f=e
goto e
}
*_i32(a,uint32(l0)+12)=l2
b= *_i32(a,uint32(l0))
if b<=407{goto h
}
if b==408{goto i
}
if b==1172{goto a
}
if b!=912{goto f
}
j:if l2!=0{goto k
}
n=0
l:v=int32(*_u8(a,uint32(l0)+36))
w=n|v&254
*_u8(a,uint32(l0)+36)=uint8(w)
a:f=base.B2i32(l2!=0)
e:return f
c:return 0
d:g= *_i32(a,uint32(l2)+8)
if g==0{c=l1
goto b
}
h= *_i32(a,uint32(g)+16)
if d==408{goto m
}
n:if h!=1172{goto o
}
j=l1
p:if d==1172{goto q
}
k=l1
r:c=k
goto b
m:i=1172
if h==i{c=i
goto b
}
goto n
o:j=408
goto p
q:k=j
goto r
f:G=int32(*_u8(a,uint32(l0)+36))
H=G&254
*_u8(a,uint32(l0)+36)=uint8(H)
goto a
s:if l2!=0{goto t
}
q=0
u:E=int32(*_u8(a,uint32(l0)+36))
F=q|E&254
*_u8(a,uint32(l0)+36)=uint8(F)
goto a
g:B=int32(*_u8(a,uint32(l0)+36))
C=p|B&254
*_u8(a,uint32(l0)+36)=uint8(C)
goto a
v:A= *_i32(a,uint32(l2)+92)
p=base.B2i32(A!=24179808)
goto g
i:if l2!=0{goto w
}
o=0
x:y=int32(*_u8(a,uint32(l0)+36))
z=o|y&254
*_u8(a,uint32(l0)+36)=uint8(z)
goto a
h:if b==6{goto j
}
if b==28{goto s
}
if b!=116{goto f
}
if l2!=0{goto v
}
p=0
goto g
k:u= *_i32(a,uint32(l2)+12)
n=base.B2i32(u!=24343592)
goto l
w:x= *_i32(a,uint32(l2))
o=base.B2i32(x!=24168168)
goto x
t:D= *_i32(a,uint32(l2)+100)
q=base.B2i32(D!=27910664)
goto u
}
func Fn19210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,h,w,x,y,z,A,B,i,C,D,E,b,F,G int32
var j,H,I,k,J,c,K,L,l,N,O,n,P,d,e,Q int32
var R,S,f,g,T,U,o,V,W,X,p,Y,Z,aa,q,ab int32
var ac,r,ad,ae,s,af,t,ag int32
if l0==0{goto d
}
x= *_i32(a,uint32(l0)+16)
y=Fn19065(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=22{goto e
}
D=Fn19202(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=Fn19204(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto f
}
G= *_i32(a,uint32(b))
j=G
g:if j<=0{goto h
}
c=Fn19435(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c!=0{goto i
}
j:if c!=0{goto k
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9131698,395,8554690)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=0
Fn17930(m,33,524303,n,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9131698,375,8554690)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,33,143,h,h)
a=m.M
w=m.ExcPending
if w==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9131698,380,8554690)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,33,113,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
f:j= -1
goto g
h:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9131698,390,8554690)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=0
Fn17930(m,33,142,k,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
l:d=0
m:e=0
if b==e{f=e
goto b
}
if d<0{f=e
goto b
}
Q= *_i32(a,uint32(b))
if Q<=d{f=e
goto b
}
R= *_i32(a,uint32(b)+4)
S= *_i32(a,uint32(R+d<<2))
f=S
b:g= *_i32(a,uint32(f)+4)
T= *_i32(a,uint32(g))
U= *_i32(a,uint32(g)+4)
o=Fn19827(m,l1,T,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if o!=0{r=o
goto c
}
if l2&16==0{goto n
}
o:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9131698,410,8554690)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
q=0
Fn17930(m,33,128,q,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn19439(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return 0
i: *_i32(a,uint32(c)+24)=11814
goto j
k:if b==0{goto p
}
L= *_i32(a,uint32(b))
l=L
q:if 0<l{goto l
}
return c
p:l= -1
goto q
r:Fn19439(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
s:return c
c:ad=Fn19448(m,c,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto r
}
s=d+1
if b==0{goto t
}
af= *_i32(a,uint32(b))
t=af
u:if s<t{d=s
goto m
}
goto s
n:W= *_i32(a,uint32(g))
X= *_i32(a,uint32(g)+4)
p=Fn19827(m,D,W,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if p!=0{r=p
goto c
}
goto o
t:t= -1
goto u
}
func Fn19679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,v,e,w,k,f,g,x,y,z,c,A,B,h,C,D int32
var E,F,G,H,I,J,K,L,N,l,n,O,o,P,p,q int32
var Q,R,S,T,U,V,W,X,d,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,i,r,ai,aj,s,t,ak,u,b int32
j=0
v=m.G0
e=v-16
m.G0=e
if l1==j{goto e
}
w= *_i32(a,uint32(l1))
k=w
f:if k<=0{b=1
goto b
}
f=j
g:g=0
if l1==g{c=g
goto c
}
if f<0{c=g
goto c
}
x= *_i32(a,uint32(l1))
if x<=f{c=g
goto c
}
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(y+f<<2))
c=z
c: *_i32(a,uint32(e)+4)=9844351
*_i32(a,uint32(e))=l3
A=Fn17237(m,l2,8605332,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{goto h
}
h=0
C= *_i32(a,uint32(c))
switch C{case 0:goto i
case 1:goto j
default:b=h
}
b:m.G0=e+16
return b
e:k= -1
goto f
k:b=s
goto b
a:return 0
h:b=0
goto b
d:if r<=0{b=i
goto b
}
ai=Fn17213(m,l2,9843598)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai<=0{b=i
goto b
}
s=1
t=f+s
if l1==0{goto l
}
ak= *_i32(a,uint32(l1))
u=ak
m:if t<u{f=t
goto g
}
goto k
j:l= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(l)+4)
O= *_i32(a,uint32(n)+4)
o= *_i32(a,uint32(l))
P= *_i32(a,uint32(o)+4)
p= *_i32(a,uint32(n))
q= *_i32(a,uint32(o))
Q=Fn19065(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn19065(m,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn17011(m,l2,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{goto n
}
W=Fn17213(m,l2,9362624)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<=0{goto o
}
d=0
Y=Fn19962(m,l2,Q,P,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<=0{b=d
goto b
}
aa=Fn17213(m,l2,9611077)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa<=0{b=d
goto b
}
ac=Fn17011(m,l2,p)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<=0{b=d
goto b
}
ae=Fn17213(m,l2,9362624)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{b=d
goto b
}
ag=Fn19962(m,l2,S,O,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i=d
r=ag
goto d
i:D= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(D))
F=Fn17011(m,l2,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{b=h
goto b
}
H=Fn17213(m,l2,9611077)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{b=h
goto b
}
J= *_i32(a,uint32(c)+4)
K= *_i32(a,uint32(J)+4)
L=Fn17011(m,l2,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=h
r=L
goto d
n:b=0
goto b
o:b=0
goto b
l:u= -1
goto m
}
func Fn19710(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,w,c,x,f,d,y,e,g,z,A,B,b,C,p,D int32
var E,F,G,q,h,H,r,I,i,J,s,K,L,N,O,j int32
var P,Q,R,t,S,T,U,u,V,W,v,X,l,n,Y,Z int32
var aa,o int32
_=T
k=0
w=m.G0
c=w-32
m.G0=c
if l2==k{goto e
}
x= *_i32(a,uint32(l2))
f=x
f:d=Fn19436(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d!=0{goto g
}
h:if d!=0{goto i
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9122944,75,9215419)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=0
Fn17930(m,34,524303,v,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
o=k
d:m.G0=c+32
return o
b:Fn17014(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17014(m,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn19451(m,d,12148)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=0
goto d
e:f= -1
goto f
a:return 0
g: *_i32(a,uint32(d)+20)=12147
goto h
i:if 0<f{goto j
}
k:o=d
goto d
j:e=k
l:g=0
if l2==g{b=g
goto c
}
if e<0{b=g
goto c
}
z= *_i32(a,uint32(l2))
if z<=e{b=g
goto c
}
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(A+e<<2))
b=B
c:C= *_i32(a,uint32(b)+8)
if C!=0{goto m
}
n:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9122944,82,9215419)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c))=F
Fn17930(m,34,110,8635152,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=0
l=q
n=q
goto b
o:h=Fn19059(m,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=0
I= *_i32(a,uint32(b)+8)
i=Fn19059(m,I,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if i!=0{goto p
}
s=r
q:if s==0{goto r
}
j=Fn17099(m,24357328)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if j==0{goto s
}
*_i32(a,uint32(j)+4)=i
*_i32(a,uint32(j))=h
T=Fn19448(m,d,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u=e+1
if f!=u{e=u
goto l
}
goto k
m:p= *_i32(a,uint32(b)+4)
if p!=0{goto o
}
goto n
p:s=h
goto q
r:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9122944,89,9215419)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+16)=N
Fn17930(m,34,110,8635152,c+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=h
n=i
goto b
s:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9122944,95,9215419)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
t=0
Fn17930(m,34,524301,t,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=h
n=i
goto b
}
func Fn19772(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,D,ae,E,af,d,ag,ah,r,F,ai,G,aj,e,ak,al int32
var s,H,am,I,an,f,ao,ap,t,J,aq,K,ar,g,as,at int32
var u,L,au,N,av,h,aw,ax,v,O,ay,P,az,i,aA,aB int32
var w,Q,aC,R,aD,j,aE,aF,x,S,aG,T,aH,k,aI,aJ int32
var y,U,aK,V,aL,l,aM,aN,z,W,aO,X,aP,n,aQ,aR int32
var A,Y,aS,Z,aT,o,aU,aV,B,aa,aW,ab,aX,p,aY,aZ int32
var C,ac,a0,ad,a1,q,a2,a3,c int32
b=0
if l1==0{d=b
goto c
}
D=0
ae= *_i32(a,uint32(l1))
if ae<=D{d=b
goto c
}
E= *_i32(a,uint32(l1)+8)
if E==0{d=b
goto c
}
af=int32(*_u8(a,uint32(E+D)))
d=base.B2i32(af&128!=0)
c:if d!=0{goto z
}
s=0
if l1==0{f=s
goto d
}
H=0
am= *_i32(a,uint32(l1))
if am<=H{f=s
goto d
}
I= *_i32(a,uint32(l1)+8)
if I==0{f=s
goto d
}
an=int32(*_u8(a,uint32(I+H)))
f=base.B2i32(an&64!=0)
d:if f==0{goto A
}
B:ao=Fn17213(m,l0,9244055)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=b
goto b
}
C:t=0
if l1==0{g=t
goto e
}
J=0
aq= *_i32(a,uint32(l1))
if aq<=J{g=t
goto e
}
K= *_i32(a,uint32(l1)+8)
if K==0{g=t
goto e
}
ar=int32(*_u8(a,uint32(K+J)))
g=base.B2i32(ar&32!=0)
e:if g==0{goto q
}
as=Fn17213(m,l0,9716809)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto r
}
c=b
b:return c
f:c=1
goto b
s:a2=Fn17213(m,l0,9197618)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{c=b
goto b
}
goto f
D:C=0
if l1==0{q=C
goto g
}
ac=0
a0= *_i32(a,uint32(l1))
if a0<=ac{q=C
goto g
}
ad= *_i32(a,uint32(l1)+8)
if ad==0{q=C
goto g
}
a1=int32(*_u8(a,uint32(ad+ac)))
q=base.B2i32(a1&2!=0)
g:if q==0{goto f
}
goto s
t:B=0
if l1==0{p=B
goto h
}
aa=0
aW= *_i32(a,uint32(l1))
if aW<=aa{p=B
goto h
}
ab= *_i32(a,uint32(l1)+8)
if ab==0{p=B
goto h
}
aX=int32(*_u8(a,uint32(ab+aa)))
p=base.B2i32(aX&2!=0)
h:if p==0{goto f
}
aY=Fn17213(m,l0,9716809)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto s
}
c=b
goto b
u:aU=Fn17213(m,l0,9271262)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{c=b
goto b
}
goto t
E:A=0
if l1==0{o=A
goto i
}
Y=0
aS= *_i32(a,uint32(l1))
if aS<=Y{o=A
goto i
}
Z= *_i32(a,uint32(l1)+8)
if Z==0{o=A
goto i
}
aT=int32(*_u8(a,uint32(Z+Y)))
o=base.B2i32(aT&4!=0)
i:if o==0{goto D
}
goto u
v:z=0
if l1==0{n=z
goto j
}
W=0
aO= *_i32(a,uint32(l1))
if aO<=W{n=z
goto j
}
X= *_i32(a,uint32(l1)+8)
if X==0{n=z
goto j
}
aP=int32(*_u8(a,uint32(X+W)))
n=base.B2i32(aP&4!=0)
j:if n==0{goto t
}
aQ=Fn17213(m,l0,9716809)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto u
}
c=b
goto b
w:aM=Fn17213(m,l0,9179548)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{c=b
goto b
}
goto v
F:y=0
if l1==0{l=y
goto k
}
U=0
aK= *_i32(a,uint32(l1))
if aK<=U{l=y
goto k
}
V= *_i32(a,uint32(l1)+8)
if V==0{l=y
goto k
}
aL=int32(*_u8(a,uint32(V+U)))
l=base.B2i32(aL&8!=0)
k:if l==0{goto E
}
goto w
x:x=0
if l1==0{k=x
goto l
}
S=0
aG= *_i32(a,uint32(l1))
if aG<=S{k=x
goto l
}
T= *_i32(a,uint32(l1)+8)
if T==0{k=x
goto l
}
aH=int32(*_u8(a,uint32(T+S)))
k=base.B2i32(aH&8!=0)
l:if k==0{goto v
}
aI=Fn17213(m,l0,9716809)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{goto w
}
c=b
goto b
y:aE=Fn17213(m,l0,9314767)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{c=b
goto b
}
goto x
G:w=0
if l1==0{j=w
goto m
}
Q=0
aC= *_i32(a,uint32(l1))
if aC<=Q{j=w
goto m
}
R= *_i32(a,uint32(l1)+8)
if R==0{j=w
goto m
}
aD=int32(*_u8(a,uint32(R+Q)))
j=base.B2i32(aD&16!=0)
m:if j==0{goto F
}
goto y
q:v=0
if l1==0{i=v
goto n
}
O=0
ay= *_i32(a,uint32(l1))
if ay<=O{i=v
goto n
}
P= *_i32(a,uint32(l1)+8)
if P==0{i=v
goto n
}
az=int32(*_u8(a,uint32(P+O)))
i=base.B2i32(az&16!=0)
n:if i==0{goto x
}
aA=Fn17213(m,l0,9716809)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto y
}
c=b
goto b
r:aw=Fn17213(m,l0,9289761)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{c=b
goto b
}
goto q
A:u=0
if l1==0{h=u
goto o
}
L=0
au= *_i32(a,uint32(l1))
if au<=L{h=u
goto o
}
N= *_i32(a,uint32(l1)+8)
if N==0{h=u
goto o
}
av=int32(*_u8(a,uint32(N+L)))
h=base.B2i32(av&32!=0)
o:if h==0{goto G
}
goto r
z:ag=Fn17213(m,l0,9243141)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{c=b
goto b
}
r=0
if l1==0{e=r
goto p
}
F=0
ai= *_i32(a,uint32(l1))
if ai<=F{e=r
goto p
}
G= *_i32(a,uint32(l1)+8)
if G==0{e=r
goto p
}
aj=int32(*_u8(a,uint32(G+F)))
e=base.B2i32(aj&64!=0)
p:if e==0{goto C
}
ak=Fn17213(m,l0,9716809)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto B
}
c=b
goto b
a:return 0
}
func Fn20914(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,B,b,C,f,D,i,r,j,g,k,l,E,F,G,H int32
var I,s,J,K,d,h,n,L,N,t,u,c,v,w,o,p int32
var x,y,z,A,e int32
var O,P,Q,R int64
q=0
B=m.G0
b=B-224
m.G0=b
C= *_i32(a,uint32(l1)+36)
f= *_i32(a,uint32(l1)+24)
O= *_i64(a,uint32(f))
*_i64(a,uint32(b))=O
P= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=P
Q= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+16)=Q
R= *_i64(a,uint32(f)+24)
*_i64(a,uint32(b)+24)=R
D= *_i32(a,uint32(l1))
i= *_i32(a,uint32(D)+40)
if i<=q{e=1
goto a
}
r=C
j=q
c:g=r
k=0
d: *_u8(a,uint32(b)+33)=uint8(k)
*_u8(a,uint32(b)+32)=uint8(j)
l=0
E= *_i32(a,uint32(l1)+8)
F=Fn17991(m,l0,E)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F==0{e=l
goto a
}
H=Fn17992(m,l0,b,34)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==0{e=l
goto a
}
s=l
e:J=Fn17997(m,l0,b+48,168)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{goto f
}
d=s
h=0
g:if 511<d{goto h
}
n=b+48+h
L=int32(*_u8(a,uint32(n+2)))
N=int32(*_u8(a,uint32(n)))
t=int32(*_u8(a,uint32(n+1)))
u=N|t<<8&3840
if uint32(u)<=3328{goto i
}
c=d
j:if uint32(c)<=511{goto k
}
p=c
l:if uint32(p)<512{s=p
goto e
}
h:x=g+512
y=k+1
if y!=i{g=x
k=y
goto d
}
z=1
A=j+z
if A!=i{r=x
j=A
goto c
}
e=z
a:m.G0=b+224
return e
f:e=0
goto a
b:return 0
i: *_u16(a,uint32(d+g))=uint16(u)
c=d+2
goto j
k:v=4
w=L<<(uint(v)%32)|int32(uint32(t)>>(uint(v)%32))
if uint32(w)<=3328{goto m
}
o=c
n:if uint32(h)<165{d=o
h=h+3
goto g
}
p=o
goto l
m: *_u16(a,uint32(c+g))=uint16(w)
o=c+2
goto n
}
func Fn20918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var q,B,r,g,C,D,h,i,a,j,k,d,n,o,e,b int32
var s,t,u,l,E,v,w,F,f,x,p,y,G,z,H,A int32
var I int32
q=0
B=m.G0
r=192
g=B-r
m.G0=g
C=Fn20929(m,g,r,l1,l2,l3)
c=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
h=g
i=q
c:a=1
j=l0+i
k=2
d=int32(*(*uint8)(unsafe.Add(c,uint32(h))))
n=6
o=7
e=int32(*(*uint8)(unsafe.Add(c,uint32(h+a))))
b=31
s=30
t=28
u=int32(uint32(d)>>(uint(n)%32))&a+int32(uint32(d)>>(uint(o)%32))+e&a+e<<29>>(uint(b)%32)+e<<(uint(s)%32)>>(uint(b)%32)+e<<(uint(t)%32)>>(uint(b)%32)
l=3329
E=u>>(uint(b)%32)&l+u
*(*uint16)(unsafe.Add(c,uint32(j+k)))=uint16(E)
v=26
w=d&a+d<<27>>(uint(b)%32)+d<<(uint(t)%32)>>(uint(b)%32)+d<<(uint(v)%32)>>(uint(b)%32)+int32(uint32(d)>>(uint(a)%32))&a+int32(uint32(d)>>(uint(k)%32))&a
F=w>>(uint(b)%32)&l+w
*(*uint16)(unsafe.Add(c,uint32(j)))=uint16(F)
f=int32(*(*uint8)(unsafe.Add(c,uint32(h+k))))
x=3
p=4
y=int32(uint32(f)>>(uint(x)%32))&a-int32(uint32(f)>>(uint(o)%32))+int32(uint32(f)>>(uint(k)%32))&a+int32(uint32(f)>>(uint(p)%32))&a+f<<25>>(uint(b)%32)+f<<(uint(v)%32)>>(uint(b)%32)
G=y>>(uint(b)%32)&l+y
*(*uint16)(unsafe.Add(c,uint32(j+n)))=uint16(G)
z=int32(uint32(e)>>5)&a-int32(uint32(e)>>(uint(o)%32))+int32(uint32(e)>>(uint(p)%32))&a+int32(uint32(e)>>(uint(n)%32))&a-f&a+f<<(uint(s)%32)>>(uint(b)%32)
H=z>>(uint(b)%32)&l+z
*(*uint16)(unsafe.Add(c,uint32(j+p)))=uint16(H)
if uint32(i)<504{h=h+x
i=i+8
goto c
}
A=a
d:Fn18832(m,g,192)
c=m.M
I=m.ExcPending
if I==0{m.G0=g+192
return A
}
a:return 0
b:A=q
goto d
}
func Fn21097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1504,8973902)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1504,8973902)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096==0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1729,8978092)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1729,8978092)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096==0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1753,8978176)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1753,8978176)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096==0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21684(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,z,b,r,s,f,g,h,k,l,i,A,B,C,t,D int32
var E,F,n,c,e,o,u,v,p,G,H,w,I,J,K,L int32
var N,O,P,x,Q,y,R,q,d int32
j=0
z=m.G0
b=z-16
m.G0=b
if l0==j{goto d
}
r=1
if l1==0{d=r
goto a
}
s= *_i32(a,uint32(l1))
if s==0{d=r
goto a
}
f=l1
g=0
h=s
k=j
l=j
i=j
h:A=int32(*_u8(a,uint32(h)))
switch A-105{case 0:goto i
default:n=g
c=k
e=l
o=i
case 6:goto j
}
c:u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
g=n
h=v
k=c
l=e
i=o
goto h
}
if c!=0{goto k
}
l:if e==0{d=1
goto a
}
x=0
Q= *_i32(a,uint32(e)+4)
if Q!=4{d=x
goto a
}
y= *_i32(a,uint32(e)+8)
if y==0{goto m
}
R=Fn18852(m,y,9254730)
a=m.M
q=base.B2i32(R==0)
n:if q==0{d=x
goto a
}
*_i32(a,uint32(l0)+16)=q
d=1
a:m.G0=b+16
return d
d:d=0
goto a
e:n=g
c=k
e=l
o=i
goto c
f:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9110706,t,8672777)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b))=h
Fn17930(m,57,252,9040380,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto d
j:C=Fn37990(m,8730607,h+1)
a=m.M
if C!=0{goto e
}
if i==0{n=g
c=k
e=f
o=f
goto c
}
t=55
goto f
i:B=Fn37990(m,8929412,h+1)
a=m.M
if B!=0{goto e
}
if g==0{n=f
c=f
e=l
o=i
goto c
}
t=44
goto f
b:return 0
k:p=0
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=p
G= *_i32(a,uint32(c)+8)
if G==p{goto g
}
H= *_i32(a,uint32(c)+12)
if H==0{goto g
}
w=0
I=Fn18914(m,c,b+12,w,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{d=w
goto a
}
g:K= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(l0)+28)
Fn18831(m,K,L,9126502,306)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=O
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=P
goto l
m:q=0
goto n
}
func Fn21698(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,z,b,r,s,f,g,h,k,l,i,A,B,C,t,D int32
var E,F,n,c,e,o,u,v,p,G,H,w,I,J,K,L int32
var N,O,P,x,Q,y,R,q,d int32
j=0
z=m.G0
b=z-16
m.G0=b
if l0==j{goto d
}
r=1
if l1==0{d=r
goto a
}
s= *_i32(a,uint32(l1))
if s==0{d=r
goto a
}
f=l1
g=0
h=s
k=j
l=j
i=j
h:A=int32(*_u8(a,uint32(h)))
switch A-105{case 0:goto i
default:n=g
c=k
e=l
o=i
case 6:goto j
}
c:u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
g=n
h=v
k=c
l=e
i=o
goto h
}
if c!=0{goto k
}
l:if e==0{d=1
goto a
}
x=0
Q= *_i32(a,uint32(e)+4)
if Q!=4{d=x
goto a
}
y= *_i32(a,uint32(e)+8)
if y==0{goto m
}
R=Fn18852(m,y,9254730)
a=m.M
q=base.B2i32(R==0)
n:if q==0{d=x
goto a
}
*_i32(a,uint32(l0)+16)=q
d=1
a:m.G0=b+16
return d
d:d=0
goto a
e:n=g
c=k
e=l
o=i
goto c
f:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9110619,t,8672747)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b))=h
Fn17930(m,57,252,9040380,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto d
j:C=Fn37990(m,8730607,h+1)
a=m.M
if C!=0{goto e
}
if i==0{n=g
c=k
e=f
o=f
goto c
}
t=55
goto f
i:B=Fn37990(m,8929412,h+1)
a=m.M
if B!=0{goto e
}
if g==0{n=f
c=f
e=l
o=i
goto c
}
t=44
goto f
b:return 0
k:p=0
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=p
G= *_i32(a,uint32(c)+8)
if G==p{goto g
}
H= *_i32(a,uint32(c)+12)
if H==0{goto g
}
w=0
I=Fn18914(m,c,b+12,w,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{d=w
goto a
}
g:K= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(l0)+28)
Fn18831(m,K,L,9126375,262)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=O
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=P
goto l
m:q=0
goto n
}
func Fn21727(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var X,Y,Z,aa,c,ab,ac,z,ad,A,ae,af,ag,B,ah,C int32
var ai,b,aj,ak,j,al,e,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,D,E,ax,F,k,ay,f,G,g,l,n,H,I,az int32
var aA,o,p,q,J,aB,aC,r,aD,aE,K,L,aF,aG,N,aH int32
var O,aI,P,aJ,Q,s,aK,h,R,i,t,u,S,T,aL,aM int32
var v,w,x,U,aN,aO,y,aP,aQ,V,W,aR,d int32
X= *_i32(a,uint32(l0)+8)
if X!=0{d= -2
goto b
}
Y= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(Y)+16)
aa=Fn17304(m,Z)
a=m.M
c=base.I32_div_s(aa+7,int32(8))
if l1==0{goto k
}
if l2==0{goto d
}
ae= *_i32(a,uint32(l2))
if uint32(c)<=uint32(ae){goto d
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9126541,317,8892896)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B=0
Fn17930(m,57,217,B,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return 0
b:return d
k:if c==0{goto l
}
A=0
if l2|l4==A{d=A
goto b
}
if l2!=0{goto m
}
n:if l4==0{d=1
goto b
}
*_i32(a,uint32(l4))=c
return 1
l:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9126541,299,8892896)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z=0
Fn17930(m,57,158,z,z)
a=m.M
ad=m.ExcPending
if ad==0{return 0
}
a:return 0
m: *_i32(a,uint32(l2))=c
goto n
d:C= *_i32(a,uint32(l0)+4)
ai= *_i32(a,uint32(C)+4)
b=Fn17283(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if b!=0{goto o
}
p:d=0
goto b
o:Fn17286(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=Fn17288(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=Fn17288(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if e==0{goto c
}
an= *_i32(a,uint32(C)+16)
ao=Fn17312(m,j,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto c
}
aq=Fn17398(m,j,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto c
}
as=Fn17649(m,e,j,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto c
}
au=Fn17397(m,e,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto c
}
if c<0{goto q
}
aw=Fn17320(m,e,l3,c,0,1)
a=m.M
D=aw
r:if b!=0{goto s
}
e:Fn17285(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if c!=D{d=0
goto b
}
aG= *_i32(a,uint32(l0)+4)
N=Fn19362(m,c,l3,l1,aG,3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
O=0
if base.B2i32(O<N)&base.B2i32(c==N)==O{goto t
}
if l2!=0{goto u
}
v:if l4==0{d=1
goto b
}
*_i32(a,uint32(l4))=c
return 1
c:if b!=0{goto w
}
f:Fn17285(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto p
q:D= -1
goto r
s:E= *_i32(a,uint32(b)+36)
if E!=0{goto x
}
ax= *_i32(a,uint32(b)+24)
F=ax-1
*_i32(a,uint32(b)+24)=F
k= *_i32(a,uint32(b)+32)
ay= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(ay+F<<2))
if uint32(k)<=uint32(f){goto g
}
G= *_i32(a,uint32(b)+12)
g=k-f
*_i32(a,uint32(b)+12)=G-g
l=1
n=(G-l)&15
if g&l==0{o=g
p=n
goto h
}
H=1
I=g-H
if n!=0{o=I
p=n-H
goto h
}
az= *_i32(a,uint32(b)+4)
aA= *_i32(a,uint32(az)+320)
*_i32(a,uint32(b)+4)=aA
o=I
p=15
h:if k==f+l{goto g
}
q=p
J=o
y:if q==0{goto z
}
r=q-1
A:if r!=0{goto B
}
aD= *_i32(a,uint32(b)+4)
aE= *_i32(a,uint32(aD)+320)
*_i32(a,uint32(b)+4)=aE
K=15
C:L=J-2
if L!=0{q=K
J=L
goto y
}
g: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=f
goto e
x: *_i32(a,uint32(b)+36)=E-1
goto e
z:aB= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(aB)+320)
*_i32(a,uint32(b)+4)=aC
r=15
goto A
B:K=r-1
goto C
t:Fn18832(m,l3,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return 0
u: *_i32(a,uint32(l2))=c
goto v
w:P= *_i32(a,uint32(b)+36)
if P!=0{goto D
}
aJ= *_i32(a,uint32(b)+24)
Q=aJ-1
*_i32(a,uint32(b)+24)=Q
s= *_i32(a,uint32(b)+32)
aK= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(aK+Q<<2))
if uint32(s)<=uint32(h){goto i
}
R= *_i32(a,uint32(b)+12)
i=s-h
*_i32(a,uint32(b)+12)=R-i
t=1
u=(R-t)&15
if i&t==0{v=i
w=u
goto j
}
S=1
T=i-S
if u!=0{v=T
w=u-S
goto j
}
aL= *_i32(a,uint32(b)+4)
aM= *_i32(a,uint32(aL)+320)
*_i32(a,uint32(b)+4)=aM
v=T
w=15
j:if s==h+t{goto i
}
x=w
U=v
E:if x==0{goto F
}
y=x-1
G:if y!=0{goto H
}
aP= *_i32(a,uint32(b)+4)
aQ= *_i32(a,uint32(aP)+320)
*_i32(a,uint32(b)+4)=aQ
V=15
I:W=U-2
if W!=0{x=V
U=W
goto E
}
i: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=h
goto f
D: *_i32(a,uint32(b)+36)=P-1
goto f
F:aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(aN)+320)
*_i32(a,uint32(b)+4)=aO
y=15
goto G
H:V=y-1
goto I
}
func Fn22548(m*base.Module,l0 int32)int32{a:=m.M
var g,q,r,s,c,t,f,h,i,u,v,d,b,w,x,j int32
var y,z,A,B,k,l,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,e,n,o,Q,R,S,T,U,p,V int32
g=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
c=Fn18843(m,l0,584,9130118,122)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=0{goto f
}
n=g
g:p=n
h:V=m.G0
m.G0=V+32
return p
e:base.Wasm_trap_unreachable()
for{}
b:Fn20891(m,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c)+316)
Fn18829(m,R,9130118,83)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn18832(m,c+268,32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn18829(m,c,9130118,85)
a=m.M
U=m.ExcPending
if U==0{p=0
goto h
}
a:return 0
f:f=0
*_i32(a,uint32(c)+316)=f
*_i32(a,uint32(c)+4)=f
h= *_i32(a,uint32(l0)+316)
if h==f{goto i
}
i=Fn18840(m,h,9130118,127)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+316)=i
if i==0{v= *_i32(a,uint32(c)+4)
o=v
goto b
}
i:d= *_i32(a,uint32(l0)+4)
b=Fn18827(m,32,9119302,59)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b!=0{goto j
}
c:e=0
d: *_i32(a,uint32(c)+4)=e
if e==0{o=g
goto b
}
n=c
goto g
j:x= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+28)=x
j= *_i32(a,uint32(d))
*_i32(a,uint32(b))=j
y= *_i32(a,uint32(j)+152)
z= *_i32(a,uint32(y)+4)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto k
}
k= *_i32(a,uint32(d)+24)
if k==0{e=b
goto d
}
l=Fn18460(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+24)=l
if l!=0{e=b
goto d
}
k:D= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(b)+12)
Fn18831(m,D,E,9119302,101)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+8)
H= *_i32(a,uint32(b)+12)
Fn18831(m,G,H,9119302,102)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+16)
K= *_i32(a,uint32(b)+20)
Fn18831(m,J,K,9119302,103)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+24)
Fn18459(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18829(m,b,9119302,105)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
goto c
}
func Fn23296(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,d,b,x,y,e,z,A,B,c,o,C,p,D,E,f int32
var F,i,G,q,H,I,r,j,J,K,L,N,O,X,P,k int32
var g,Q,Y,Z,aa,l,s,t,u,v,R,S,T,w,U,n int32
var ab,ac,ad,ae,af,ag,ah,h int32
var V int64
W=m.G0
d=W-32
m.G0=d
b=l1+1
x=int32(*_u8(a,uint32(l1)+1))
y=x&127
e=base.I32_extend8_s(x)
g:if e<=11{goto h
}
if e&1==0{goto d
}
g=int32(uint32(e-12)>>1)
Q=int32(*_u8(a,uint32(l1)))
if l0<g+Q{goto i
}
aa= *_i32(a,uint32(l2)+8)
l= *_i32(a,uint32(l2)+16)
if l<g{goto j
}
s=g
k:t=0
if s==t{n=t
goto e
}
u=l1+Q
v=aa
R=s
l:S=int32(*_u8(a,uint32(u)))
T=int32(*_u8(a,uint32(v)))
if S==T{goto m
}
n=S-T
e:if 0<n{goto d
}
if n<0{goto b
}
if g==l{goto n
}
if g<=l{goto b
}
d:ag=int32(*_i8(a,uint32(l2)+25))
h=ag
c:m.G0=d+32
return h
b:ah=int32(*_i8(a,uint32(l2)+24))
h=ah
goto c
h:if 0<=e{goto b
}
z=int32(*_i8(a,uint32(l1)+2))
A=z&255
if 0<=z{k=A|y<<7
goto f
}
B=int32(*_i8(a,uint32(l1)+3))
if 0<=B{goto o
}
c=d+24
o=int32(*_u8(a,uint32(b)))
C=base.I32_extend8_s(o)
if 0<=C{goto p
}
p=int32(*_i8(a,uint32(b)+1))
if 0<=p{goto q
}
D=p&255
E=int32(*_i8(a,uint32(b)+2))
f=(E&127|o<<14)&2080895
if 0<=E{goto r
}
F=int32(*_i8(a,uint32(b)+3))
i=(F&127|D<<14)&2080895
if 0<=F{goto s
}
G=int32(*_u8(a,uint32(b)+4))
q=G|f<<14
H=base.I32_extend8_s(G)
if 0<=H{goto t
}
I=int32(*_i8(a,uint32(b)+5))
r=I&255|i<<14
j=i|f<<7
if 0<=I{goto u
}
J=int32(*_i8(a,uint32(b)+6))
K=J&255|q<<14
if 0<=J{goto v
}
L=int32(*_i8(a,uint32(b)+7))
N=L&255|r<<14
O=K&2080895
if 0<=L{goto w
}
X=int32(*_u8(a,uint32(b)+8))
P=15
*_i64(a,uint32(c))=base.I64_extend_i32_u(N<<8&532709120|(X|O<<(uint(P)%32)))|base.I64_extend_i32_u(int32(uint32(H)>>3)&P|j<<4)<<32
a:V= *_i64(a,uint32(d)+24)
if 4294967296<=uint64(V){goto b
}
k=base.I32_wrap_i64(V)
f:if 11<k{e=k
goto g
}
goto b
o:k=A<<7&16256|y<<14|B
goto f
p: *_i64(a,uint32(c))=base.I64_extend_i32_u(o)
goto a
q: *_i64(a,uint32(c))=base.I64_extend_i32_u(p)&255|base.I64_extend_i32_u(C)&127<<7
goto a
r: *_i64(a,uint32(c))=base.I64_extend_i32_u(f|D<<7&16256)
goto a
s: *_i64(a,uint32(c))=base.I64_extend_i32_u(i|f<<7)
goto a
t: *_i64(a,uint32(c))=base.I64_extend_i32_u(q|i<<7)|base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
goto a
u: *_i64(a,uint32(c))=base.I64_extend_i32_u(r|q<<7&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
goto a
v: *_i64(a,uint32(c))=base.I64_extend_i32_u(K&-266354561|r<<7&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
goto a
w: *_i64(a,uint32(c))=base.I64_extend_i32_u(N&-266354561|O<<7)|base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
goto a
i: *_i32(a,uint32(d)+8)=9116851
*_i32(a,uint32(d)+4)=92971
*_i32(a,uint32(d))=8713303
Fn22847(m,11,9158234,d)
a=m.M
Y=m.ExcPending
if Y==0{Z=11
*_u8(a,uint32(l2)+23)=uint8(Z)
h=0
goto c
}
x:return 0
j:s=l
goto k
m:w=1
U=R-w
if U!=0{u=u+w
v=v+w
R=U
goto l
}
n=t
goto e
n:ab=int32(*_u16(a,uint32(l2)+20))
if!(2<=uint32(ab)){ae=1
*_u8(a,uint32(l2)+26)=uint8(ae)
af=int32(*_i8(a,uint32(l2)+22))
h=af
goto c
}
ac=Fn23267(m,l0,l1,l2,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto x
}
h=ac
goto c
}
func Fn23496(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,d,j,k,b,l,c,n,o,p,q,r,e,f int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O int32
_,_,_=t,G,I
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
d=i-80
m.G0=d
j= *_i32(a,uint32(l0)+40)
if j!=0{goto b
}
k=int32(*_u8(a,uint32(l0)+220))
if k!=0{goto b
}
b= *_i32(a,uint32(l0))
l= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+76)=l2
c=Fn22929(m,b,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto f
}
q=int32(*_u8(a,uint32(l0)+18))
r=q+1
*_u8(a,uint32(l0)+18)=uint8(r)
e=l0+208
f=76
base.MemoryCopy(m,d,e,f)
base.MemoryFill(m,e,int32(0),f)
s= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=s|2
t=Fn23076(m,l0,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+24)=l
v= *_i32(a,uint32(b)+356)
if uint32(v)<=uint32(c){goto d
}
w= *_i32(a,uint32(b)+348)
if uint32(w)<=uint32(c){goto g
}
y= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(y){goto d
}
z= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=z
*_i32(a,uint32(b)+336)=c
c:base.MemoryCopy(m,e,d,int32(76))
N=int32(*_u8(a,uint32(l0)+18))
O=N-1
*_u8(a,uint32(l0)+18)=uint8(O)
b:m.G0=d+80
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:o=int32(*_u8(a,uint32(b)+87))
if o==0{goto h
}
i:p= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=p+1
goto b
h: *_i32(a,uint32(l0)+12)=18
goto i
d:A= *_i32(a,uint32(b)+528)
if A!=0{goto j
}
C= *(*int32)(unsafe.Add(a,_consts[159]))
if C!=0{goto k
}
l:K= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
g:x= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=x
*_i32(a,uint32(b)+344)=c
goto c
j:Fn22852(m,b,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
k:D= *(*int32)(unsafe.Add(a,_consts[161]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[162]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[163]))
*(*int32)(unsafe.Add(a,_consts[163]))=J-1
goto l
}
func Fn23512(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,c,d,k,l,n,o,e,p,q,r,s,f int32
var t,u,v,w,g,x,y,z,A int32
h=m.G0
b=h-160
m.G0=b
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+16)
c= *_i32(a,uint32(j+l1<<4))
*_i32(a,uint32(b)+112)=1
d=Fn22878(m,24,b+128,9091699,b+112)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
n=Fn23050(m,l,d,c)
a=m.M
if n!=0{goto c
}
d: *_i32(a,uint32(b)+80)=2
e=Fn22878(m,24,d,9091699,b+80)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0))
r=Fn23050(m,q,e,c)
a=m.M
if r!=0{goto e
}
f: *_i32(a,uint32(b)+48)=3
f=Fn22878(m,24,e,9091699,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0))
v=Fn23050(m,u,f,c)
a=m.M
if v!=0{goto g
}
h: *_i32(a,uint32(b)+16)=4
g=Fn22878(m,24,f,9091699,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0))
z=Fn23050(m,y,g,c)
a=m.M
if z!=0{goto i
}
b:m.G0=b+160
return
a:return
c: *_i32(a,uint32(b)+108)=l3
*_i32(a,uint32(b)+104)=l2
*_i32(a,uint32(b)+100)=d
*_i32(a,uint32(b)+96)=c
Fn23496(m,l0,9236107,b+96)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e: *_i32(a,uint32(b)+76)=l3
*_i32(a,uint32(b)+72)=l2
*_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=c
Fn23496(m,l0,9236107,b- -64)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g: *_i32(a,uint32(b)+44)=l3
*_i32(a,uint32(b)+40)=l2
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=c
Fn23496(m,l0,9236107,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i: *_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=c
Fn23496(m,l0,9236107,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn23576(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,d,b,h,i,t,l,j,u,n,v,w,x,y,z,A int32
var B,o,g,C,D,E,p,F,G,H,I,J,c,k,q,K int32
var L,e,N,O,f int32
var r int64
s=m.G0
d=s-32
m.G0=d
b=int32(*_u8(a,uint32(l1)+43))
if b==1{goto f
}
o= *_i32(a,uint32(l1)+28)
if o&4097==0{c=b
goto a
}
g= *_i32(a,uint32(l0))
r= *_i64(a,uint32(g)+32)
if o&1!=0{goto g
}
if r&268435456==0{c=b
goto a
}
D= *_i32(a,uint32(g)+404)
if D!=0{c=b
goto a
}
E= *_i32(a,uint32(g)+200)
if E!=0{c=b
goto a
}
p=9068612
F= *_i32(a,uint32(g)+384)
if F<=0{e=p
goto b
}
G= *_i32(a,uint32(g)+408)
if G==0{c=b
goto a
}
e=p
b:N= *_i32(a,uint32(l1))
*_i32(a,uint32(d))=N
Fn22913(m,l0,e,d)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
f=1
c:m.G0=d+32
return f
a:k=0
if c&255!=2{f=k
goto c
}
q=8436702
if l2==0{e=q
goto b
}
K=int32(*_u8(a,uint32(l2)+10))
if K==0{f=k
goto c
}
L= *_i32(a,uint32(l2)+32)
if L!=0{f=k
goto c
}
e=q
goto b
h:H= *_i32(a,uint32(l1))
*_i32(a,uint32(d)+16)=H
Fn22913(m,l0,9593195,d+16)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
J=int32(*_u8(a,uint32(l1)+43))
c=J
goto a
f:h= *_i32(a,uint32(l1)+52)
i= *_i32(a,uint32(l0))
t= *_i32(a,uint32(h))
if i!=t{goto i
}
n=h
j:v= *_i32(a,uint32(n)+4)
w= *_i32(a,uint32(v))
x= *_i32(a,uint32(w)+52)
if x==0{goto k
}
y= *_i32(a,uint32(l0)+120)
if y!=0{goto e
}
z=int32(*_u8(a,uint32(l0)+22))
if z&32!=0{goto e
}
f=0
goto c
i:l=h
l:j= *_i32(a,uint32(l)+24)
u= *_i32(a,uint32(j))
if u!=i{l=j
goto l
}
n=j
goto j
k:e=9068612
goto b
e:A=int32(*_u8(a,uint32(h)+18))
B= *_i32(a,uint32(i)+32)
if uint32(int32(uint32(B)>>7)&1)<uint32(A){goto h
}
f=0
goto c
g:if r&268435457==1{c=b
goto a
}
C=int32(*_u8(a,uint32(l0)+18))
if C!=0{c=b
goto a
}
e=9068612
goto b
d:return 0
}
func Fn23899(m*base.Module,l0 int32){a:=m.M
var s,t,d,e,u,v,f,g,c,h,w,x,y,i,j,z int32
var k,l,A,n,B,C,D,E,F,o,p,G int32
var b,q,r int64
var H float64
s=int32(*_u8(a,uint32(l0)+40))
if s!=0{goto a
}
t=int32(*_u8(a,uint32(l0)+41))
if t==0{goto b
}
e= *_i32(a,uint32(l0)+8)
if uint32(e-10000)<4294952583{goto c
}
u= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(l0)+12)
f=e
g=u
c=v
d:h=int32(*_u8(a,uint32(l0)+44))
if h&1==0{goto e
}
c:b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
w=2
*_u8(a,uint32(l0)+44)=uint8(w)
return
a:return
e:x=1
*_u8(a,uint32(l0)+40)=uint8(x)
y=base.B2i32(c<3)
if c<3{goto f
}
i=c
g:j=306001
z=base.I32_div_s(i*j+j,int32(10000))
k=f-y
l=100
A=base.I32_div_u_s(k*36525+172251900,l)
n=(k+4800)&65535
B=base.I32_div_u_s(n,l)
C=base.I32_div_u_s(n,int32(400))
q=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g+z+A-B+C+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l0))=q
D=int32(*_u8(a,uint32(l0)+42))
if D==0{goto a
}
E= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(l0)+20)
H= *_f64(a,uint32(l0)+32)
r=base.I64_extend_i32_s(E*60000+F*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(H,float64(1000)),float64(0.5)))+q)
*_i64(a,uint32(l0))=r
o= *_i32(a,uint32(l0)+28)
if o==0{goto a
}
p=0
*_u16(a,uint32(l0)+41)=uint16(p)
*_i32(a,uint32(l0)+28)=p
G=h&230|8
*_u8(a,uint32(l0)+44)=uint8(G)
*_i64(a,uint32(l0))=r-base.I64_extend_i32_s(o*60000)
goto a
b:d=1
f=2000
g=d
c=d
goto d
f:i=c+12
goto g
}
func Fn24224(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,s,t,u,g,v,w,x,y,j,z,A,B,c,C,D int32
var E,F,G,h,H,I,J,i,K,L,k,N,b,l,O,d int32
var e,n,P int32
var o,p,q,r int64
_=I
f=0
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
g=7
v=Fn22857(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{d=f
e=g
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[159]))
if x!=0{goto f
}
L= *(*int32)(unsafe.Add(a,_consts[165]))
k=m.T0[L].(func(*base.Module,int32)int32)(m,256)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if k==0{d=f
e=g
goto b
}
b=k
d:l=0
base.MemoryFill(m,b,l,int32(256))
*_i32(a,uint32(b))=l0
O= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=O+1
d=b
e=l
b: *_i32(a,uint32(l1))=d
n=e
g:P=m.G0
m.G0=P+32
return n
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:y= *(*int32)(unsafe.Add(a,_consts[164]))
j=m.T0[y].(func(*base.Module,int32)int32)(m,256)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[166]))
if uint32(A)<=255{goto h
}
i:o= *(*int64)(unsafe.Add(a,_consts[167]))
if o<=0{goto c
}
p=base.I64_extend_i32_s(j)
q=int64(*(*uint32)(unsafe.Add(a,_consts[162])))
if o-p<=q{goto j
}
*(*int32)(unsafe.Add(a,_consts[168]))=0
c:B= *(*int32)(unsafe.Add(a,_consts[165]))
c=m.T0[B].(func(*base.Module,int32)int32)(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{d=f
e=g
goto b
}
D= *(*int32)(unsafe.Add(a,_consts[161]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[162]))
h=E+G
*(*int32)(unsafe.Add(a,_consts[162]))=h
H= *(*int32)(unsafe.Add(a,_consts[169]))
if uint32(H)<uint32(h){goto k
}
l:I=28166884
J= *(*int32)(unsafe.Add(a,_consts[163]))
i=J+1
*(*int32)(unsafe.Add(a,_consts[163]))=i
K= *(*int32)(unsafe.Add(a,_consts[170]))
if uint32(i)<=uint32(K){b=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[170]))=i
b=c
goto d
h: *(*int32)(unsafe.Add(a,_consts[166]))=256
goto i
j: *(*int32)(unsafe.Add(a,_consts[168]))=1
r= *(*int64)(unsafe.Add(a,_consts[171]))
if r==0{goto c
}
if q<r-p{goto c
}
*_i32(a,uint32(l1))=0
n=7
goto g
k: *(*int32)(unsafe.Add(a,_consts[169]))=h
goto l
}
func Fn24228(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var k,l,s,t,d,u,v,w,x,y,z,b,A,f,B,c int32
var g,C,n,D,h,E,F,G,H,I,i,J,o,K,j,L int32
var N,O,P,Q,e int32
var p,R,q,S,r int64
_=H
k=0
*_i32(a,uint32(l2))=k
l= *_i32(a,uint32(l0)+84)
s=Fn23021(m,l,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
d= *_i32(a,uint32(l)+100)
u=int32(*_u8(a,uint32(d)+17))
if u&144!=0{goto e
}
w=4
*_u16(a,uint32(d)+16)=uint16(w)
*_i64(a,uint32(d))=l1
c:x= *_i32(a,uint32(l0)+84)
y=Fn22901(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b= *_i32(a,uint32(l0)+84)
if y==100{goto f
}
if b==0{goto g
}
i= *_i32(a,uint32(b))
S= *_i64(a,uint32(b)+136)
if 0<S{goto h
}
i:o=Fn22911(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=0
*_i32(a,uint32(b)+36)=j
L=1
*_u8(a,uint32(b)+151)=uint8(L)
r=0
*_i64(a,uint32(b)+40)=r
N=65282
*_u16(a,uint32(b)+148)=uint16(N)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=r
*_i32(a,uint32(b)+48)=j
if o==j{goto j
}
d:P=Fn22912(m,i,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=P
b:return e
a:return 0
e:Fn22916(m,d,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
f:p=Fn22902(m,b,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l3!=0{goto k
}
l:f=Fn24230(m,l0,p,0,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c= *_i32(a,uint32(l0)+84)
if c==0{e=f
goto b
}
g= *_i32(a,uint32(c))
R= *_i64(a,uint32(c)+136)
if 0<R{goto m
}
n:n=Fn22911(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=0
*_i32(a,uint32(c)+36)=h
E=1
*_u8(a,uint32(c)+151)=uint8(E)
q=0
*_i64(a,uint32(c)+40)=q
F=65282
*_u16(a,uint32(c)+148)=uint16(F)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=q
*_i32(a,uint32(c)+48)=h
if n==h{goto o
}
p:H=Fn22912(m,g,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return f
k: *_i64(a,uint32(l3))=p
goto l
m:Fn22910(m,g,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto n
o:G=int32(*_u8(a,uint32(g)+87))
if G==0{e=f
goto b
}
goto p
g:return 0
h:Fn22910(m,i,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto i
j:O=int32(*_u8(a,uint32(i)+87))
if O==0{e=0
goto b
}
goto d
goto d
}
func Fn24507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,C,f,D,g,E,F,G,b,H,h,r,s,t,i,c int32
var j,I,J,K,k,l,u,L,N,n,o,v,p,O,d,P int32
var w,Q,x,R,S,T,y,z,A,B,U,V,W,e int32
q= *_i32(a,uint32(l0)+12)
if q!=0{goto d
}
e:f=27
D= *_i32(a,uint32(l0)+20)
g=l2+l4
E= *_i32(a,uint32(l0)+16)
if uint32(D)<uint32(g+E){e=f
goto a
}
F= *_i32(a,uint32(l0)+24)
G= *(*int32)(unsafe.Add(a,_consts[172]))
b=m.T0[G].(func(*base.Module,int32,int32)int32)(m,1,g+18)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if b==0{e=f
goto a
}
h=b+16
*_i32(a,uint32(b))=h
if l2!=0{goto f
}
g:r=l2+h+1
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b)+8)=l2
if l4!=0{goto h
}
i: *_i32(a,uint32(b)+12)=l4
if F&1!=0{goto j
}
k:l= *_i32(a,uint32(l0)+4)
u=l+1
L= *_i32(a,uint32(l0)+8)
if uint32(u)<uint32(L){goto l
}
n=l+16
o= *_i32(a,uint32(l0)+12)
if uint32(n)<uint32(o){goto m
}
v=o
n:if o!=0{goto o
}
p=n
p:O= *(*int32)(unsafe.Add(a,_consts[172]))
d=m.T0[O].(func(*base.Module,int32,int32)int32)(m,p,4)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if d==0{goto q
}
w= *_i32(a,uint32(l0))
if w!=0{goto r
}
s: *_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l0))=d
y= *_i32(a,uint32(l0)+4)
z=y
A=y+1
B=d
t: *_i32(a,uint32(l0)+4)=A
*_i32(a,uint32(B+z<<2))=b
U= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=g+U
return 0
a:return e
d:C= *_i32(a,uint32(l0)+4)
if uint32(q)<=uint32(C){e=27
goto a
}
goto e
b:return 0
f:base.MemoryCopy(m,h,l1,l2)
goto g
h:base.MemoryCopy(m,r,l3,l4)
goto i
j:s= *_i32(a,uint32(b))
t= *_i32(a,uint32(b)+8)
if t==0{goto c
}
i=s
c=s
j=t-1
u:I=int32(*_u8(a,uint32(c)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[173])))
*_u8(a,uint32(i))=uint8(J)
K=int32(*_u8(a,uint32(c)))
if K==0{goto c
}
k=1
if j!=0{i=i+k
c=c+k
j=j-k
goto u
}
c:goto k
q:V= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[V].(func(*base.Module,int32))(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
e=f
goto a
l:N= *_i32(a,uint32(l0))
z=l
A=u
B=N
goto t
m:v=n
goto n
o:p=v
goto p
r:Q= *_i32(a,uint32(l0)+4)
x=Q<<2
if x!=0{goto v
}
w:R= *_i32(a,uint32(l0))
S= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[S].(func(*base.Module,int32))(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto s
v:base.MemoryCopy(m,d,w,x)
goto w
}
func Fn24648(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,b,u,e,v,w,x,y,z,A,B,C int32
var D,E,h,F,G,H,I,J,i,d,j,K,L,N,O,P int32
var Q,R,f,k,S,T,U,V,W,X,Y,Z,aa,ab,l,n int32
var ac,o,ad,ae,af,ag,ah,ai,p,aj,ak,al,g int32
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+12)
t= *(*int32)(unsafe.Add(a,_consts[175]))
b=m.T0[t].(func(*base.Module,int32)int32)(m,r+s<<1+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{g=0
goto b
}
*_i32(a,uint32(b))=l0
e=b+12
*_i32(a,uint32(b)+4)=e
v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+8)=e+v
w= *_i32(a,uint32(l0)+16)
if uint32(w)<uint32(l2){goto d
}
i=l1
d=l2
j=e
e:K= *_i32(a,uint32(l0))
L=m.T0[K].(func(*base.Module,int32)int32)(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto c
}
O= *_i32(a,uint32(b)+8)
P= *_i32(a,uint32(l0))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto c
}
if d!=0{goto f
}
g:ac= *_i32(a,uint32(l0)+16)
if uint32(ac)<=uint32(d){goto h
}
o=d
i:ad= *_i32(a,uint32(b)+4)
ae= *_i32(a,uint32(l0)+4)
m.T0[ae].(func(*base.Module,int32,int32,int32))(m,ad,24601040,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
ah= *_i32(a,uint32(l0)+4)
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,ag,24601041,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
p=o+1
aj= *_i32(a,uint32(l0)+16)
if uint32(p)<uint32(aj){o=p
goto i
}
g=b
b:m.G0=c+16
return g
a:return 0
c:ak= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g=0
goto b
d:x= *_i32(a,uint32(l0))
y=m.T0[x].(func(*base.Module,int32)int32)(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
A= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(l0)+4)
m.T0[B].(func(*base.Module,int32,int32,int32))(m,A,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(l0)+12)
h=D+E
F= *_i32(a,uint32(b)+4)
G= *_i32(a,uint32(l0)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,h,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+4)
J= *_i32(a,uint32(l0)+20)
i=h
d=J
j=I
goto e
f:f=i
k=d
j:S=int32(*_u8(a,uint32(f)))
T=S^54
*_u8(a,uint32(c)+15)=uint8(T)
U= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(l0)+4)
m.T0[V].(func(*base.Module,int32,int32,int32))(m,U,c+15,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u8(a,uint32(f)))
Y=X^92
*_u8(a,uint32(c)+15)=uint8(Y)
Z= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(l0)+4)
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,Z,c+15,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=1
n=k-l
if n!=0{f=f+l
k=n
goto j
}
goto g
h:g=b
goto b
}
func Fn25218(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,b,y,o,z,A,B,C,D,g,E,F,G,p int32
var H,I,h,J,c,i,K,L,q,N,O,f,P,Q,r,R int32
var e,j,s,k,t,l,S,T,u,n,U,V,W,X,Y,d int32
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
b=x-32
m.G0=b
if l0==0{goto b
}
y=int32(*_u8(a,uint32(l0)+1075))
if y&64==0{goto b
}
o= *_i32(a,uint32(l0)+2064)
if o!=0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[176]))
if B<=0{goto b
}
g:Fn24496(m,l0,8828769,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:D=int32(*_u8(a,uint32(l0)+1078))
if D&128!=0{goto d
}
g= *_i32(a,uint32(l1)+4)
if g==0{goto h
}
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(g))
G= *_i32(a,uint32(F)+20)
p=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l0,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p!=0{d=p
goto c
}
I= *_i32(a,uint32(l0)+16)
h=Fn25192(m,I,8746137)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{goto i
}
c=E+16
i= *_i32(a,uint32(c))
if i==0{goto j
}
K= *_i32(a,uint32(i)+8)
L= *_i32(a,uint32(i)+12)
q=base.B2i32(uint32(L)<=uint32(K))
k:if q!=0{goto d
}
l:N=int32(*_u8(a,uint32(l0)+204))
if N&1!=0{goto d
}
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=l0
*_i32(a,uint32(b)+28)=1
O= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+24)=O
f=Fn25209(m,h+8,l0,c,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if f!=0{goto m
}
l= *_i32(a,uint32(c))
if l==0{goto n
}
S= *_i32(a,uint32(l)+8)
T= *_i32(a,uint32(l)+12)
u=base.B2i32(uint32(T)<=uint32(S))
o:if u==0{goto l
}
d:n= *_i32(a,uint32(l1)+4)
if n==0{goto p
}
U= *_i32(a,uint32(n))
V= *_i32(a,uint32(U)+20)
W=m.T0[V].(func(*base.Module,int32,int32)int32)(m,l0,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=W
c:m.G0=b+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:z= *_i32(a,uint32(o)+4)
if z<=0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[176]))
if 0<A{goto g
}
goto b
a:return 0
i:Fn24486(m,l0,8669143,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=2
goto c
h:d=23
goto c
j:q=1
goto k
m:if f==81{goto d
}
*_i32(a,uint32(b))=f
Fn24486(m,l0,9097654,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r= *_i32(a,uint32(c))
if r!=0{goto q
}
r: *_i32(a,uint32(c)+4)=0
d=f
goto c
q:R= *_i32(a,uint32(c)+8)
j=r
k=R
e=j
s=k
s:t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s
if t!=0{j=t
k=e
e=j
s=k
goto s
}
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c))=0
goto r
n:u=1
goto o
p:d=23
goto c
}
func Fn25342(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var at,b,bm,au,c,bn,bo,bp,bq,br,bs,bt,h,i,j,av int32
var bu,bv,bw,bx,d,k,l,n,aw,by,bz,bA,bB,e,o,p int32
var q,ax,bC,bD,bE,bF,f,r,s,t,ay,bG,bH,bI,bJ,g int32
var G,H,bK,az,I,J,bL,aA,K,L,bM,aB,N,O,bN,aC int32
var u,v,aD,P,Q,aE,bO,bP,bQ,aF,aG,aH,aI,bR,R,w int32
var x,aJ,S,T,aK,bS,bT,bU,aL,aM,aN,aO,bV,U,y,z int32
var aP,V,W,aQ,bW,bX,bY,aR,aS,aT,aU,bZ,X,A,B,aV int32
var Y,Z,aW,b0,b1,b2,aX,aY,aZ,a0,b3,aa,ab,ac,b4,a1 int32
var ad,ae,b5,a2,C,D,a3,af,ag,a4,b6,b7,b8,a5,a6,a7 int32
var a8,b9,ah,ai,aj,ca,a9,E,F,ba,ak,al,bb,cb,cc,cd int32
var bc,bd,be,bf,ce,am,an,ao,bg,ap,aq,bh,bi,bj,ar,bk int32
var as,bl int32
if l2!=0{goto A
}
at=520
B:b=l0+at
bm=int32(*_u8(a,uint32(b)+77))
if l2!=0{goto C
}
au=272
D:c=l1+au
bn=int32(*_u8(a,uint32(c)+77))
if bm!=bn{goto a
}
bo= *_i32(a,uint32(b)+72)
bp= *_i32(a,uint32(c)+72)
if bo!=bp{goto a
}
bq=int32(*_u8(a,uint32(b)+76))
br=int32(*_u8(a,uint32(c)+76))
if bq!=br{goto a
}
bs=int32(*_u8(a,uint32(c)+78))
bt=int32(*_u8(a,uint32(b)+78))
if(bs^bt)&15!=0{goto a
}
h= *_i32(a,uint32(b)+52)
i= *_i32(a,uint32(c)+52)
if h|i==0{d=1
goto b
}
j=0
if h==j{d=j
goto b
}
if i==0{d=j
goto b
}
av= *_i32(a,uint32(h)+4)
bu= *_i32(a,uint32(i)+4)
if av!=bu{d=j
goto b
}
bv= *_i32(a,uint32(h))
bw= *_i32(a,uint32(i))
bx=Fn37983(m,bv,bw,av)
a=m.M
d=base.B2i32(bx==0)
b:if d==0{goto a
}
k= *_i32(a,uint32(b)+56)
l= *_i32(a,uint32(c)+56)
if k|l==0{e=1
goto c
}
n=0
if k==n{e=n
goto c
}
if l==0{e=n
goto c
}
aw= *_i32(a,uint32(k)+4)
by= *_i32(a,uint32(l)+4)
if aw!=by{e=n
goto c
}
bz= *_i32(a,uint32(k))
bA= *_i32(a,uint32(l))
bB=Fn37983(m,bz,bA,aw)
a=m.M
e=base.B2i32(bB==0)
c:if e==0{goto a
}
o= *_i32(a,uint32(b)+60)
p= *_i32(a,uint32(c)+60)
if o|p==0{f=1
goto d
}
q=0
if o==q{f=q
goto d
}
if p==0{f=q
goto d
}
ax= *_i32(a,uint32(o)+4)
bC= *_i32(a,uint32(p)+4)
if ax!=bC{f=q
goto d
}
bD= *_i32(a,uint32(o))
bE= *_i32(a,uint32(p))
bF=Fn37983(m,bD,bE,ax)
a=m.M
f=base.B2i32(bF==0)
d:if f==0{goto a
}
r= *_i32(a,uint32(b)+64)
s= *_i32(a,uint32(c)+64)
if r|s==0{g=1
goto e
}
t=0
if r==t{g=t
goto e
}
if s==0{g=t
goto e
}
ay= *_i32(a,uint32(r)+4)
bG= *_i32(a,uint32(s)+4)
if ay!=bG{g=t
goto e
}
bH= *_i32(a,uint32(r))
bI= *_i32(a,uint32(s))
bJ=Fn37983(m,bH,bI,ay)
a=m.M
g=base.B2i32(bJ==0)
e:if g==0{goto a
}
G= *_i32(a,uint32(b))
H= *_i32(a,uint32(c))
if G==0{goto f
}
if H==0{goto f
}
bK=Fn37990(m,G,H)
a=m.M
az=base.B2i32(bK==0)
E:if az==0{goto a
}
I= *_i32(a,uint32(b)+4)
J= *_i32(a,uint32(c)+4)
if I==0{goto g
}
if J==0{goto g
}
bL=Fn37990(m,I,J)
a=m.M
aA=base.B2i32(bL==0)
F:if aA==0{goto a
}
K= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(c)+8)
if K==0{goto h
}
if L==0{goto h
}
bM=Fn37990(m,K,L)
a=m.M
aB=base.B2i32(bM==0)
G:if aB==0{goto a
}
N= *_i32(a,uint32(b)+12)
O= *_i32(a,uint32(c)+12)
if N==0{goto i
}
if O==0{goto i
}
bN=Fn37990(m,N,O)
a=m.M
aC=base.B2i32(bN==0)
H:if aC==0{goto a
}
u= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(c)+16)
if u==0{goto j
}
if v==0{goto j
}
aD=int32(*_u8(a,uint32(u)))
if aD!=0{goto I
}
aI=v
J:bR=int32(*_u8(a,uint32(aI)))
R=base.B2i32(bR==0)
k:if R==0{goto a
}
w= *_i32(a,uint32(b)+20)
x= *_i32(a,uint32(c)+20)
if w==0{goto l
}
if x==0{goto l
}
aJ=int32(*_u8(a,uint32(w)))
if aJ!=0{goto K
}
aO=x
L:bV=int32(*_u8(a,uint32(aO)))
U=base.B2i32(bV==0)
m:if U==0{goto a
}
y= *_i32(a,uint32(b)+68)
z= *_i32(a,uint32(c)+68)
if y==0{goto n
}
if z==0{goto n
}
aP=int32(*_u8(a,uint32(y)))
if aP!=0{goto M
}
aU=z
N:bZ=int32(*_u8(a,uint32(aU)))
X=base.B2i32(bZ==0)
o:if X==0{goto a
}
A= *_i32(a,uint32(b)+24)
B= *_i32(a,uint32(c)+24)
if A==0{goto p
}
if B==0{goto p
}
aV=int32(*_u8(a,uint32(A)))
if aV!=0{goto O
}
a0=B
P:b3=int32(*_u8(a,uint32(a0)))
aa=base.B2i32(b3==0)
q:if aa==0{goto a
}
ab= *_i32(a,uint32(b)+32)
ac= *_i32(a,uint32(c)+32)
if ab==0{goto r
}
if ac==0{goto r
}
b4=Fn37990(m,ab,ac)
a=m.M
a1=base.B2i32(b4==0)
Q:if a1==0{goto a
}
ad= *_i32(a,uint32(b)+28)
ae= *_i32(a,uint32(c)+28)
if ad==0{goto s
}
if ae==0{goto s
}
b5=Fn37990(m,ad,ae)
a=m.M
a2=base.B2i32(b5==0)
R:if a2==0{goto a
}
C= *_i32(a,uint32(b)+36)
D= *_i32(a,uint32(c)+36)
if C==0{goto t
}
if D==0{goto t
}
a3=int32(*_u8(a,uint32(C)))
if a3!=0{goto S
}
a8=D
T:b9=int32(*_u8(a,uint32(a8)))
ah=base.B2i32(b9==0)
u:if ah==0{goto a
}
ai= *_i32(a,uint32(b)+40)
aj= *_i32(a,uint32(c)+40)
if ai==0{goto v
}
if aj==0{goto v
}
ca=Fn37990(m,ai,aj)
a=m.M
a9=base.B2i32(ca==0)
U:if a9==0{goto a
}
E= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(c)+44)
if E==0{goto w
}
if F==0{goto w
}
ba=int32(*_u8(a,uint32(E)))
if ba!=0{goto V
}
bf=F
W:ce=int32(*_u8(a,uint32(bf)))
am=base.B2i32(ce==0)
x:if am==0{goto a
}
an= *_i32(a,uint32(b)+48)
ao= *_i32(a,uint32(c)+48)
bg=0
if an==bg{goto y
}
if ao==0{goto y
}
ap=an
aq=ao
bh=bg
X:bi=int32(*_u8(a,uint32(aq)))
bj=int32(*_u8(a,uint32(ap)))
ar=bh|base.I32_extend8_s(bi^bj)
if bj==0{as=ar
goto z
}
bk=1
if bi!=0{ap=ap+bk
aq=aq+bk
bh=ar
goto X
}
as=ar
z:if as!=0{goto a
}
bl=1
Y:return bl
a:bl=0
goto Y
A:at=616
goto B
C:au=352
goto D
f:az=base.B2i32(G|H==0)
goto E
g:aA=base.B2i32(I|J==0)
goto F
h:aB=base.B2i32(K|L==0)
goto G
i:aC=base.B2i32(N|O==0)
goto H
j:R=base.B2i32(u|v==0)
goto k
I:P=u+1
Q=v
aE=aD
Z:bO=int32(*_u8(a,uint32(aE)+uint32(_consts[177])))
bP=int32(*_u8(a,uint32(Q)))
bQ=int32(*_u8(a,uint32(bP)+uint32(_consts[177])))
if bO!=bQ{goto aa
}
aF=1
aG=Q+aF
aH=int32(*_u8(a,uint32(P)))
if aH!=0{P=P+aF
Q=aG
aE=aH
goto Z
}
aI=aG
goto J
aa:R=0
goto k
l:U=base.B2i32(w|x==0)
goto m
K:S=w+1
T=x
aK=aJ
ab:bS=int32(*_u8(a,uint32(aK)+uint32(_consts[177])))
bT=int32(*_u8(a,uint32(T)))
bU=int32(*_u8(a,uint32(bT)+uint32(_consts[177])))
if bS!=bU{goto ac
}
aL=1
aM=T+aL
aN=int32(*_u8(a,uint32(S)))
if aN!=0{S=S+aL
T=aM
aK=aN
goto ab
}
aO=aM
goto L
ac:U=0
goto m
n:X=base.B2i32(y|z==0)
goto o
M:V=y+1
W=z
aQ=aP
ad:bW=int32(*_u8(a,uint32(aQ)+uint32(_consts[177])))
bX=int32(*_u8(a,uint32(W)))
bY=int32(*_u8(a,uint32(bX)+uint32(_consts[177])))
if bW!=bY{goto ae
}
aR=1
aS=W+aR
aT=int32(*_u8(a,uint32(V)))
if aT!=0{V=V+aR
W=aS
aQ=aT
goto ad
}
aU=aS
goto N
ae:X=0
goto o
p:aa=base.B2i32(A|B==0)
goto q
O:Y=A+1
Z=B
aW=aV
af:b0=int32(*_u8(a,uint32(aW)+uint32(_consts[177])))
b1=int32(*_u8(a,uint32(Z)))
b2=int32(*_u8(a,uint32(b1)+uint32(_consts[177])))
if b0!=b2{goto ag
}
aX=1
aY=Z+aX
aZ=int32(*_u8(a,uint32(Y)))
if aZ!=0{Y=Y+aX
Z=aY
aW=aZ
goto af
}
a0=aY
goto P
ag:aa=0
goto q
r:a1=base.B2i32(ab|ac==0)
goto Q
s:a2=base.B2i32(ad|ae==0)
goto R
t:ah=base.B2i32(C|D==0)
goto u
S:af=C+1
ag=D
a4=a3
ah:b6=int32(*_u8(a,uint32(a4)+uint32(_consts[177])))
b7=int32(*_u8(a,uint32(ag)))
b8=int32(*_u8(a,uint32(b7)+uint32(_consts[177])))
if b6!=b8{goto ai
}
a5=1
a6=ag+a5
a7=int32(*_u8(a,uint32(af)))
if a7!=0{af=af+a5
ag=a6
a4=a7
goto ah
}
a8=a6
goto T
ai:ah=0
goto u
v:a9=base.B2i32(ai|aj==0)
goto U
w:am=base.B2i32(E|F==0)
goto x
V:ak=E+1
al=F
bb=ba
aj:cb=int32(*_u8(a,uint32(bb)+uint32(_consts[177])))
cc=int32(*_u8(a,uint32(al)))
cd=int32(*_u8(a,uint32(cc)+uint32(_consts[177])))
if cb!=cd{goto ak
}
bc=1
bd=al+bc
be=int32(*_u8(a,uint32(ak)))
if be!=0{ak=ak+bc
al=bd
bb=be
goto aj
}
bf=bd
goto W
ak:am=0
goto x
y:as=base.B2i32(an|ao!=0)
goto z
}
func Fn25612(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var c,a,e,l,n,o,p,q,r,s,t,u,v,w,x,f int32
var y,z,A,B,C,D,E,F,G,H,I,J,g,K,L,M int32
var N,O,j,P,Q,R,S,T,U,V,W,b,i,X,Y,Z int32
var aa,ab,ac,ad,ae,k,h,af,d int32
_,_,_,_,_,_=r,t,D,F,Q,S
c=Fn38022(m,l1)
if c==0{goto g
}
a= -1
switch l1-20{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11:d=a
goto b
case 12:goto i
default:}
if l1!=64{d=a
goto b
}
e=Fn17984(m)
l=m.ExcPending
if l!=0{goto a
}
if e==0{d=a
goto b
}
n=Fn18477(m,9409314)
o=m.ExcPending
if o!=0{goto a
}
p=Fn17990(m,e,n)
q=m.ExcPending
if q!=0{goto a
}
if p==0{j=e
goto d
}
r=Fn17992(m,e,l4,l5)
s=m.ExcPending
if s!=0{goto a
}
t=Fn17993(m,e,c,0)
u=m.ExcPending
if u!=0{goto a
}
Fn17985(m,e)
v=m.ExcPending
if v!=0{goto a
}
w=Fn18625(m,l0)
x=m.ExcPending
if x!=0{goto a
}
b=w
i=24236892
e:if b==0{goto f
}
if i==0{goto f
}
X=Fn18651(m,b)
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{h=a
goto c
}
Z=Fn19386(m,b,1)
aa=m.ExcPending
if aa!=0{goto a
}
if Z<=0{h=a
goto c
}
ab=Fn18638(m,b,i)
ac=m.ExcPending
if ac!=0{goto a
}
if ab<=0{h=a
goto c
}
ad=Fn18652(m,b,l2,l3,c,l1)
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=1{goto j
}
k=0
k:h=k
c:Fn18622(m,b)
af=m.ExcPending
if af!=0{goto a
}
d=h
b:Fn38023(m,c)
return d
g:return-1
l:Q=Fn17992(m,g,l4,l5)
R=m.ExcPending
if R!=0{goto a
}
S=Fn17993(m,g,c,0)
T=m.ExcPending
if T!=0{goto a
}
Fn17985(m,g)
U=m.ExcPending
if U!=0{goto a
}
V=Fn18625(m,l0)
W=m.ExcPending
if W!=0{goto a
}
b=V
i=24236444
goto e
d:Fn17985(m,j)
P=m.ExcPending
if P!=0{goto a
}
Fn38023(m,c)
return-1
i:g=Fn17984(m)
K=m.ExcPending
if K!=0{goto a
}
if g==0{d=a
goto b
}
L=Fn18477(m,9376522)
M=m.ExcPending
if M!=0{goto a
}
N=Fn17990(m,g,L)
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto l
}
j=g
goto d
h:f=Fn17984(m)
y=m.ExcPending
if y!=0{goto a
}
if f==0{d=a
goto b
}
z=Fn18477(m,9419206)
A=m.ExcPending
if A!=0{goto a
}
B=Fn17990(m,f,z)
C=m.ExcPending
if C!=0{goto a
}
if B==0{j=f
goto d
}
D=Fn17992(m,f,l4,l5)
E=m.ExcPending
if E!=0{goto a
}
F=Fn17993(m,f,c,0)
G=m.ExcPending
if G!=0{goto a
}
Fn17985(m,f)
H=m.ExcPending
if H!=0{goto a
}
I=Fn18625(m,l0)
J=m.ExcPending
if J==0{b=I
i=24236220
goto e
}
a:return 0
f:if b==0{d=a
goto b
}
h=a
goto c
j:k= -1
goto k
}
func Fn25753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var E,p,F,G,q,H,I,J int64
var K,e,L,N,r,O,s,l,t,u,c,n,P,Q,v,R int32
var S,w,x,y,d,o,T,U,z,f,V,W,X,Y,Z,g int32
var aa,A,ab,B,ac,C,b,i,h,ad,j,k,ae,af,ag,ah int32
var ai,D int32
_,_=L,aa
E= *_i64(a,uint32(l0)+72)
if E==0{goto d
}
e:N= *_i32(a,uint32(l0))
r= *_i32(a,uint32(N)+76)
O= *_i32(a,uint32(r)+356)
if O==0{goto f
}
g: *_i64(a,uint32(l0)+72)=0
C= -13
h:return C
d:K=m.G0
e=K-16
m.G0=e
*_i64(a,uint32(e)+8)=0
p=1000000000
L=Fn37745(m,0,p,e+8)
a=m.M
F= *_i64(a,uint32(e)+8)
G=base.I64_div_u_s(F,p)
m.G0=e+16
*_i64(a,uint32(l0)+72)=G
goto e
a: *_i32(a,uint32(l3))=i
ad= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=ad
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(b)+4)
if k!=0{goto i
}
ae= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ae)+4)=j
j:if j!=0{goto k
}
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(af))=k
l:ag= *_i32(a,uint32(h)+12)
m.T0[ag].(func(*base.Module,int32,int32))(m,b,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i64(a,uint32(l0)+72)=0
ai= *_i32(a,uint32(l4))
if uint32(ai)<uint32(l5){goto m
}
D=0
n:return D
f:s=l0+16
l=r
o:t=int32(*_u8(a,uint32(l1)))
u= *_i32(a,uint32(s)+4)
if u!=0{goto p
}
q:R=int32(*_u8(a,uint32(l1)+1))
S= *_i32(a,uint32(l0))
w= *_i32(a,uint32(S)+76)
x= *_i32(a,uint32(s)+4)
if x!=0{goto r
}
s:f=Fn25762(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if 0<=f{goto c
}
if f== -37{goto c
}
*_i64(a,uint32(l0)+72)=0
return f
p:c=u
t:n= *_i32(a,uint32(c)+16)
P=int32(*_u8(a,uint32(n)))
if P==t{goto u
}
v:v= *_i32(a,uint32(c))
if v!=0{c=v
goto t
}
goto q
u:if t==2{b=c
i=n
h=l
goto a
}
Q= *_i32(a,uint32(c)+12)
if Q==l2{b=c
i=n
h=l
goto a
}
goto v
r:y=R&255
d=x
w:o= *_i32(a,uint32(d)+16)
T=int32(*_u8(a,uint32(o)))
if y==T{goto x
}
y:z= *_i32(a,uint32(d))
if z!=0{d=z
goto w
}
goto s
x:if y==2{b=d
i=o
h=w
goto a
}
U= *_i32(a,uint32(d)+12)
if U==l2{b=d
i=o
h=w
goto a
}
goto y
c:if f<=0{goto z
}
A:ab= *_i32(a,uint32(l0))
B= *_i32(a,uint32(ab)+76)
ac= *_i32(a,uint32(B)+356)
if ac==0{l=B
goto o
}
goto g
b:return 0
z:W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+76)
Y= *_i32(a,uint32(X)+uint32(_consts[178]))
Z=m.G0
g=Z-16
m.G0=g
*_i64(a,uint32(g)+8)=0
q=1000000000
aa=Fn37745(m,0,q,g+8)
a=m.M
H= *_i64(a,uint32(g)+8)
I=base.I64_div_u_s(H,q)
m.G0=g+16
J= *_i64(a,uint32(l0)+72)
if Y+base.I32_wrap_i64(J-I)<=0{goto B
}
A= -37
if f==A{C=A
goto h
}
goto A
B: *_i64(a,uint32(l0)+72)=0
return-9
i: *_i32(a,uint32(k))=j
goto j
k: *_i32(a,uint32(j)+4)=k
goto l
m:D= -38
goto n
}
func Fn25804(m*base.Module,l0 int32){a:=m.M
var D,E,h,i,b,j,k,c,l,F,G,H,n,I,o,J int32
var K,L,N,O,p,q,d,r,s,e,t,P,Q,R,u,S int32
var v,T,w,x,f,y,z,g,A,U,V,W,B,X,C,Y int32
D= *_i32(a,uint32(l0)+544)
Fn25824(m,l0,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+544)=0
h= *_i32(a,uint32(l0)+548)
if h!=0{goto b
}
c:K= *_i32(a,uint32(l0)+552)
Fn25824(m,l0,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+552)=0
N= *_i32(a,uint32(l0)+556)
Fn25824(m,l0,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+556)=0
p= *_i32(a,uint32(l0)+560)
if p!=0{goto d
}
e:w= *_i32(a,uint32(l0)+564)
if w!=0{goto f
}
g:return
a:return
b:i= *_i32(a,uint32(l0)+524)
if i!= -23{goto h
}
o=h
i:Fn25824(m,l0,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+548)=0
goto c
h:b=1
j=b<<(uint(8-i)%32)
if j<=b{goto j
}
k=j
k:c=0
l=k
l:F= *_i32(a,uint32(l0)+548)
G= *_i32(a,uint32(F+c))
Fn25824(m,l0,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=l-1
if n!=0{c=c+4
l=n
goto l
}
I= *_i32(a,uint32(l0)+548)
o=I
goto i
j:k=b
goto k
d:q= *_i32(a,uint32(l0)+524)
if q!= -23{goto m
}
v=p
n:Fn25824(m,l0,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+560)=0
goto e
m:d=1
r=d<<(uint(8-q)%32)
if r<=d{goto o
}
s=r
p:e=0
t=s
q:P= *_i32(a,uint32(l0)+560)
Q= *_i32(a,uint32(P+e))
Fn25824(m,l0,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=t-1
if u!=0{e=e+4
t=u
goto q
}
S= *_i32(a,uint32(l0)+560)
v=S
goto n
o:s=d
goto p
f:x= *_i32(a,uint32(l0)+524)
if x!= -23{goto r
}
C=w
s:Fn25824(m,l0,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+564)=0
goto g
r:f=1
y=f<<(uint(8-x)%32)
if y<=f{goto t
}
z=y
u:g=0
A=z
v:U= *_i32(a,uint32(l0)+564)
V= *_i32(a,uint32(U+g))
Fn25824(m,l0,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
B=A-1
if B!=0{g=g+4
A=B
goto v
}
X= *_i32(a,uint32(l0)+564)
C=X
goto s
t:z=f
goto u
}
func Fn25882(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,i,j,w,x,k,l,n,y,z,A,d,B,h,C int32
var D,f,E,c,F,o,p,G,q,H,I,g,J,K,r,s int32
var t,L,N,O,P,u,Q,R,S,e int32
_,_,_=w,y,Q
v=m.G0
b=v-32
m.G0=b
i= *_i32(a,uint32(l0)+788)
switch i{case 0:goto c
case 1:goto f
default:}
k=1
l=i-k
*_i32(a,uint32(l0)+788)=l
if l!=k{goto c
}
n=0
y=Fn25846(m,l0,l2,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn25816(m,l0,8958652)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=n
b:m.G0=b+32
return e
c:d=l2+1
B= *_i32(a,uint32(l0)+792)
if uint32(B)<uint32(d){goto d
}
h= *_i32(a,uint32(l0)+820)
if h!=0{goto g
}
h:f=Fn25827(m,l0,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f==0{goto d
}
if d!=0{goto i
}
j: *_i32(a,uint32(l0)+824)=d
*_i32(a,uint32(l0)+820)=f
c=f
k:Fn25836(m,l0,c,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l2==0{goto e
}
o= *_i32(a,uint32(l0)+220)
p=768
G=int32(*_u8(a,uint32(l0)+391))
if G&32!=0{goto l
}
q=base.B2i32(o&2048==0)
m:if q==0{goto e
}
H= *_i32(a,uint32(l0)+416)
I=Fn14991(m,H,c,l2)
a=m.M
*_i32(a,uint32(l0)+416)=I
e:g=0
J=Fn25846(m,l0,g,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{e=g
goto b
}
r=0
*_u8(a,uint32(l2+c))=uint8(r)
s=Fn37997(m,c)
a=m.M
*_i32(a,uint32(b)+28)=r
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+20)=0
t=c+s+base.B2i32(l2!=s)
*_i32(a,uint32(b)+12)=t
L=Fn37997(m,t)
a=m.M
*_i32(a,uint32(b)+16)=L
N=Fn25890(m,l0,l1,b+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto n
}
Fn25816(m,l0,8402340)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=g
goto b
f:j=0
w=Fn25846(m,l0,l2,j)
a=m.M
x=m.ExcPending
if x==0{e=j
goto b
}
a:return 0
d:u=0
Q=Fn25846(m,l0,l2,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=u
goto b
g:C= *_i32(a,uint32(l0)+824)
if uint32(d)<=uint32(C){c=h
goto k
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:base.MemoryFill(m,f,int32(0),d)
goto j
l:q=base.B2i32(o&p!=p)
goto m
n:e=3
goto b
}
func Fn26033(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,u,v,h,w,c,i,x,j,y,d,R,S,k,z,A int64
var l,B,e,n,C,o,D,f,T,U,E,V,F,G,H,I int64
var p,J,K,L,q,N,O,W,r,s,P,t,Q,b int32
g=int64(*_i32(a,uint32(l0)))
u=g>>63
v=g^u-u
p= *_i32(a,uint32(l0)+4)
h=base.I64_extend_i32_s(p)
if p==0{d=v
}else{w=h>>63
i=h^w-w
j=v
c=i
x=j
for{y=base.I64_rem_u_s(x,c)
if y!=0{i=y
j=c
c=i
x=j
continue
}
break
break
}
d=c
}
if 2<=uint64(d){R=base.I64_div_s(g,d)
*_u32(a,uint32(l0))=uint32(R)
S=base.I64_div_s(h,d)
J=base.I32_wrap_i64(S)
*_i32(a,uint32(l0)+4)=J
K=J
}else{K=p
}
L= *_i32(a,uint32(l1))
k=base.I64_extend_i32_s(L)
z=k>>63
A=k^z-z
q= *_i32(a,uint32(l1)+4)
l=base.I64_extend_i32_s(q)
if q==0{f=A
}else{B=l>>63
n=l^B-B
o=A
e=n
C=o
for{D=base.I64_rem_u_s(C,e)
if D!=0{n=D
o=e
e=n
C=o
continue
}
break
break
}
f=e
}
if 2<=uint64(f){T=base.I64_div_s(l,f)
N=base.I32_wrap_i64(T)
*_i32(a,uint32(l1)+4)=N
U=base.I64_div_s(k,f)
O=base.I32_wrap_i64(U)
*_i32(a,uint32(l1))=O
W= *_i32(a,uint32(l0)+4)
r=W
s=N
P=O
}else{r=K
s=q
P=L
}
if r==s{b=1
}else{t=0
E=base.I64_extend_i32_s(s)
V=int64(*_i32(a,uint32(l0)))
F=E*V
if 4294967295<uint64(F+2147483648){b=t
}else{G=base.I64_extend_i32_s(r)
H=E*G
if 4294967295<uint64(H+2147483648){b=t
}else{I=base.I64_extend_i32_s(P)*G
if 4294967295<uint64(I+2147483648){b=t
}else{*_u32(a,uint32(l0))=uint32(F)
Q=base.I32_wrap_i64(H)
*_i32(a,uint32(l0)+4)=Q
*_u32(a,uint32(l1))=uint32(I)
*_i32(a,uint32(l1)+4)=Q
b=1
}
}
}
}
return b
}
func Fn27080(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,b,k,l,f,d,u,n,v,w,o,x,y,c,p,g int32
var q,z,r,A,B,h,i,j,e,C,D,s,E int32
t=int32(*_u8(a,uint32(l0)+76))
if t==0{b=l2
for{if b==3{break
}
k=2
l=0
f=base.B2i32(b!=l)<<(uint(k)%32)
d=l
for{u= *_i32(a,uint32(f+(l1+24)))
if u<=d{break
}
n= *_i32(a,uint32(l1+16+f))
if n!=0{v= *_i32(a,uint32(l1+40+b<<(uint(k)%32)))
w= *_i32(a,uint32(f+(l1+32)))
base.MemoryFill(m,v+w*d,int32(128),n)
}else{}
d=d+1
continue
break
}
b=b+1
continue
break
}
}else{o=1
x= *_i32(a,uint32(l0)+72)
y=o<<(uint(x-o)%32)
c=l2
for{if c==3{break
}
p=0
g=base.B2i32(c!=p)<<2
q=l1+24+g
z= *_i32(a,uint32(q))
if z<=p{}else{r=g+(l1+16)
A= *_i32(a,uint32(r))
B= *_i32(a,uint32(l1+40+c<<2))
h=B<<1
i=h
j=A
for{if j!=0{*_u16(a,uint32(i))=uint16(y)
i=i+2
j=j-1
continue
}
break
break
}
e=1
for{C= *_i32(a,uint32(q))
if C<=e{break
}
D= *_i32(a,uint32(r))
s=D<<1
if s!=0{E= *_i32(a,uint32(g+(l1+32)))
base.MemoryCopy(m,h+E*e<<1,h,s)
}else{}
e=e+1
continue
break
}
}
c=c+1
continue
break
}
}
return
}
func Fn27497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,b,Q,R,S,e,f,T,U,V,p,W,X,q,r,Y int32
var s,c,t,Z,u,aa,ab,ac,ad,ae,v,af,g,h,ag,ah int32
var ai,aj,ak,w,i,x,d,y,j,k,al,l,z,am,an,A int32
var ao,ap,B,aq,ar,n,C,D,E,F,G,o,H,I,J,as int32
var K,L,N,O,at int32
P=m.G0
b=P-16
m.G0=b
Q= *_i32(a,uint32(l0)+uint32(_consts[179]))
R= *_i32(a,uint32(l0)+uint32(_consts[180]))
S= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+uint32(_consts[181]))
if e==1{goto b
}
f=4
c:T= *_i32(a,uint32(l0)+uint32(_consts[182]))
U=int32(*_u8(a,uint32(T)+244))
V=int32(*_u8(a,uint32(l2)+28))
p= *_i32(a,uint32(l2)+20)
W= *_i32(a,uint32(S)+uint32(_consts[183]))
if W==0{goto a
}
switch f-3{case 0,3:goto d
default:}
a:q=U&1
if q!=0{goto e
}
r=0
f:Y=f<<3|r|2
*_u8(a,uint32(p))=uint8(Y)
s=1
if q==s{goto g
}
c=s
h: *_i32(a,uint32(l2)+36)=c
*_i32(a,uint32(l2)+32)=c
t=1
Z=base.I32_div_s(e+Q*R-t,e)
u= *_i32(a,uint32(l0)+uint32(_consts[181]))
if u==t{goto i
}
g=c
h=u
j:ag= *_i32(a,uint32(l0)+uint32(_consts[185]))
ah= *_i32(a,uint32(l0)+uint32(_consts[186]))
ai= *_i32(a,uint32(l0)+uint32(_consts[180]))
aj= *_i32(a,uint32(l0)+uint32(_consts[179]))
ak= *_i32(a,uint32(l2)+20)
w=0
*_i32(a,uint32(b)+12)=w
*_i32(a,uint32(b)+8)=ak+g
i=ag+ah
if i!=0{goto k
}
K=w
L=g
l:N=K+L
*_i32(a,uint32(l2)+36)=N
O= *_i32(a,uint32(l2)+12)
at= *_i32(a,uint32(O))
*_i32(a,uint32(O))=at+N
m.G0=b+16
return
b:f=6
goto c
d:X= *_i32(a,uint32(l0)+uint32(_consts[184]))
*_i32(a,uint32(l0)+uint32(_consts[184]))=X+1
goto a
e:r=4
goto f
g: *_u8(a,uint32(p)+1)=uint8(V)
c=2
goto h
i:aa= *_i32(a,uint32(l2))
ab= *_i32(a,uint32(l2)+20)
ac=Fn27498(m,l0,l1,aa,ab+c,0)
a=m.M
ad=m.ExcPending
if ad==0{ae= *_i32(a,uint32(l2)+36)
v=ac+ae
*_i32(a,uint32(l2)+36)=v
af= *_i32(a,uint32(l0)+uint32(_consts[181]))
g=v
h=af
goto j
}
return
k:x=8
d=b+x
y=base.B2i32(1<h)
j= *_i32(a,uint32(d)+4)
k=base.I32_div_s(j,x)
al= *_i32(a,uint32(d))
l=k+al
z=j-k<<3
if z==0{goto m
}
an=int32(*_u8(a,uint32(l)))
A=7-z
ao=an&base.I32_rotl(int32(-2),A)
*_u8(a,uint32(l))=uint8(ao)
ap= *_i32(a,uint32(d))
B=ap+k
aq=int32(*_u8(a,uint32(B)))
ar=int32(int64(aq)|int64(y<<(uint(A)%32)))
*_u8(a,uint32(B))=uint8(ar)
n: *_i32(a,uint32(d)+4)=j+1
if 2<=h{goto o
}
p:J= *_i32(a,uint32(b+8)+4)
as= *_i32(a,uint32(l2)+36)
K=int32(uint32(J)>>3)+base.B2i32(J&7!=0)
L=as
goto l
m:am=y<<7
*_u8(a,uint32(l))=uint8(am)
goto n
o:n=i
q:if 0<n{goto r
}
E=l3+Z
F=ai*aj
if E<F{goto s
}
G=F
t:o=i
u:if 0<o{goto v
}
goto p
r:C=1
D=n-C
Fn27475(m,b+8,int32(uint32(l3)>>(uint(D)%32))&C)
a=m.M
n=D
goto q
s:G=E
goto t
v:H=1
I=o-H
Fn27475(m,b+8,int32(uint32(G-1)>>(uint(I)%32))&H)
a=m.M
o=I
goto u
}
func Fn27523(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,ad,ae,b,af,z,ag,A,ah,ai,B,aj,ak,al,am,g int32
var C,d,n,an,o,h,D,ao,E,F,i,p,j,G,H,ap int32
var aq,I,q,r,J,K,s,L,N,O,t,P,Q,R,S,T int32
var ar,as,at,au,av,U,c,V,aw,W,ax,ay,k,X,e,u int32
var az,Y,aA,Z,v,aB,aC,aD,aE,l,aa,f,w,aF,ab,aG int32
var ac,x,aH int32
var aI int64
y=0
ad= *_i32(a,uint32(l0)+uint32(_consts[187]))
if ad==y{}else{ae= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(ae))
af=int32(*_u8(a,uint32(b)))
z= *_i32(a,uint32(l0)+uint32(_consts[188]))
ag= *_i32(a,uint32(z)+32)
A=ag-1
ah= *_i32(a,uint32(l1))
if A&ah==0{ai= *_i32(a,uint32(l1)+4)
B=base.B2i32(ai&A==0)
}else{B=y
}
aj=int32(*_u8(a,uint32(z)+28))
if base.B2i32(aj==af&255)&base.B2i32(l2!=0)!=0{}else{if B==0{}else{ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(l1)+uint32(_consts[189]))
am= *_i32(a,uint32(l0)+uint32(_consts[190]))
g=base.I32_div_s(ak-al,am)
C=g>>31
d=g^C-C
n=3
an=base.B2i32(uint32(d)<uint32(n))
if uint32(d)<uint32(n){o=d
}else{o=n
}
h= *_i32(a,uint32(l1)+uint32(_consts[191]))
D=h+15110
Fn27472(m,l3+16,o,D,4)
a=m.M
ao=int32(*_u8(a,uint32(l3)+48))
if ao!=0{E=int32(*_u16(a,uint32(h)+uint32(_consts[192])))
F=int32(uint32(E)>>4)+5
i=D
p=0
for{j=int32(*_u16(a,uint32(i)))
if p<base.I32_extend8_s(o){G=j+(32768-j)>>(uint(F)%32)
}else{G=j-int32(uint32(j)>>(uint(F)%32))
}
*_u16(a,uint32(i))=uint16(G)
H=p+1
if 3!=H{i=i+2
p=H
continue
}
break
break
}
ap=int32(*_u16(a,uint32(h)+uint32(_consts[192])))
aq=ap+base.B2i32(uint32(E)<32)
*_u16(a,uint32(h)+uint32(_consts[192]))=uint16(aq)
}else{}
if an==0{I=1
q=base.I32_clz(d-I)^31
r=3
for{if 0<r{J=1
K=r-J
Fn27487(m,l3,int32(uint32(q-I)>>(uint(K)%32))&J)
a=m.M
r=K
continue
}
break
break
}
s=q
for{if 0<s{L=1
N=s-L
Fn27487(m,l3,int32(uint32(d+base.I32_rotl(int32(-2),q))>>(uint(N)%32))&L)
a=m.M
s=N
continue
}
break
break
}
}else{}
if g!=0{O=int32(uint32(g)>>31)
t=l3+16
aI= *_i64(a,uint32(t)+16)
P=int32(*_u16(a,uint32(t)+24))
Q=int32(uint32(P&-256)>>1)+4
R=P-Q
if O!=0{S=R
}else{S=0
}
if O!=0{T=Q
}else{T=R
}
Fn27470(m,t,aI+base.I64_extend_i32_u(S),T)
a=m.M
}else{}
ar= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+uint32(_consts[189]))=ar
as= *_i32(a,uint32(l0)+uint32(_consts[193]))
if as==0{}else{at= *_i32(a,uint32(l0)+uint32(_consts[194]))
if at!=0{au= *_i32(a,uint32(l0)+uint32(_consts[188]))
av=int32(*_u8(a,uint32(au)+77))
if av!=0{U=2
}else{U=4
}
c=0
for{if c==U{break
}
V=c+(b+151)
aw=int32(*_i8(a,uint32(V)))
W=l1+c
ax=int32(*_i8(a,uint32(W)+uint32(_consts[195])))
ay= *_i32(a,uint32(l0)+uint32(_consts[196]))
k=base.I32_div_s(aw-ax,ay)
X=k>>31
e=k^X-X
u=3
az=base.B2i32(uint32(e)<uint32(u))
if uint32(e)<uint32(u){Y=e
}else{Y=u
}
aA= *_i32(a,uint32(l1)+uint32(_consts[191]))
Fn27491(m,l3,Y,aA+c*10+15120,4)
a=m.M
if az==0{Z=1
v=base.I32_clz(e-Z)^31
Fn27486(m,l3,v-Z,3)
a=m.M
Fn27486(m,l3,e+base.I32_rotl(int32(-2),v),v)
a=m.M
}else{}
if k!=0{Fn27487(m,l3,int32(uint32(k)>>31))
a=m.M
}else{}
aB=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(W)+uint32(_consts[195]))=uint8(aB)
c=c+1
continue
break
}
}else{aC=int32(*_i8(a,uint32(b)+150))
aD=int32(*_i8(a,uint32(l1)+uint32(_consts[197])))
aE= *_i32(a,uint32(l0)+uint32(_consts[196]))
l=base.I32_div_s(aC-aD,aE)
aa=l>>31
f=l^aa-aa
w=3
aF=base.B2i32(uint32(f)<uint32(w))
if uint32(f)<uint32(w){ab=f
}else{ab=w
}
aG= *_i32(a,uint32(l1)+uint32(_consts[191]))
Fn27491(m,l3,ab,aG+15160,4)
a=m.M
if aF==0{ac=1
x=base.I32_clz(f-ac)^31
Fn27486(m,l3,x-ac,3)
a=m.M
Fn27486(m,l3,f+base.I32_rotl(int32(-2),x),x)
a=m.M
}else{}
if l!=0{Fn27487(m,l3,int32(uint32(l)>>31))
a=m.M
}else{}
aH=int32(*_u8(a,uint32(b)+150))
*_u8(a,uint32(l1)+uint32(_consts[197]))=uint8(aH)
}
}
}
}
}
return
}
func Fn29193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,b,s,c,i,d,j,e,k,l,n,x,y,t,f,o int32
var g,p,u,h,q,r,v,z,A int32
w=m.G0
b=w-160
m.G0=b
if l3!=0{s=25382720
}else{s=25382726
}
c= -1
i=l0-l1
for{if c!=9{d=0
j=i
for{if d==8{break
}
e= -1
k=0
l=s
for{if e==2{break
}
x=int32(*_u8(a,uint32(e+j)))
y=int32(*_u16(a,uint32(l)))
e=e+1
k=x*y+k
l=l+2
continue
break
}
n=1
*_u16(a,uint32(b+16+c<<4+d<<(uint(n)%32)))=uint16(k)
d=d+n
j=j+n
continue
break
}
c=c+1
i=l1+i
continue
}
break
break
}
if l3!=0{t=25382726
}else{t=25382720
}
f=0
o=b
for{if f!=8{g=0
p=o
for{if g==8{break
}
u=0
h=u
q=u
r=p
for{if h==6{break
}
z=int32(*_u16(a,uint32(r)))
A=int32(*_u16(a,uint32(h+t)))
h=h+2
q=z*A+q
r=r+16
continue
break
}
v=1
*_u16(a,uint32(l2+f<<4+g<<(uint(v)%32)))=uint16(q)
g=g+v
p=p+2
continue
break
}
f=f+1
o=o+16
continue
}
break
break
}
m.G0=b+160
return
}
func Fn29352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,k,x,l,n,h,y,e,f,g,c,d,o,p,q int32
var z,r,s,A,t,u,B,C,D,E,v,w,F,b int32
i=255
j= *_i32(a,uint32(l0)+480)
if j<=l1{b=i
goto a
}
k= *_i32(a,uint32(l0)+484)
if k<=l2{b=i
goto a
}
x= *_i32(a,uint32(l0)+504)
l= *_i32(a,uint32(l0)+512)
n=2
h=x+l*l1<<(uint(n)%32)+l2<<(uint(n)%32)
y= *_i32(a,uint32(h))
e=int32(*_u8(a,uint32(y)))
if l3==e{goto c
}
f=int32(*_u8(a,uint32(e)+uint32(_consts[198])))
g=int32(*_u8(a,uint32(e)+uint32(_consts[199])))
c=int32(*_u8(a,uint32(l3)+uint32(_consts[198])))
d=int32(*_u8(a,uint32(l3)+uint32(_consts[199])))
if uint32(l3)<4{goto b
}
o=int32(uint32(c)>>1)
if j<=o+l1{goto b
}
p=int32(uint32(d)>>1)
if k<=p+l2{goto b
}
q= *_i32(a,uint32(h+p*l<<2))
if c==f{goto d
}
s= *_i32(a,uint32(h+o<<2))
if d==g{goto e
}
u=3
if f<<1!=c{b=u
goto a
}
if g<<1!=d{b=u
goto a
}
B=int32(*_u8(a,uint32(q)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[198])))
if c==C{goto f
}
D=int32(*_u8(a,uint32(s)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[199])))
if E==d{goto g
}
v=3
h:b=v
a:return b&255
c:b=0
goto a
b:if uint32(f)<uint32(c){goto i
}
w=0
j:F=int32(*_u8(a,uint32(base.B2i32(uint32(g)<uint32(d))|w)+uint32(_consts[200])))
b=F
goto a
d:if d==g<<2{goto k
}
z=int32(*_u8(a,uint32(q)))
if z==e{goto l
}
r=5
m:b=r
goto a
k:b=8
goto a
l:r=1
goto m
e:if c==f<<2{goto n
}
A=int32(*_u8(a,uint32(s)))
if A==e{goto o
}
t=7
p:b=t
goto a
n:b=9
goto a
o:t=2
goto p
f:b=4
goto a
g:v=6
goto h
i:w=2
goto j
}
func Fn30041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,l,P,g,d,n,o,p,q,h,i,r,s,t int32
var u,v,c,Q,w,x,y,R,z,A,B,C,D,e,E,F int32
var G,H,I,f,S,J,K,T,L,U,N,V,W,O,X int32
j=0
k= *_i32(a,uint32(l1)+16)
b= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(k+b*33+l0*11)))
if l0==j{P=int32(*_u16(a,uint32((l^255)<<1)+uint32(_consts[201])))
g=P
}else{g=j
}
d= *_i32(a,uint32(l1)+4)
if 0<=d{n= *_i32(a,uint32(l1)+24)
o= *_i32(a,uint32(n+b*12+l0<<2))
p= *_i32(a,uint32(l1)+8)
if b<d{q=12
h=p+b<<1
i=b*q+n+q
r=o
s=g
t=d-b
for{u=int32(*_u16(a,uint32(h)))
v=base.I32_extend16_s(u)>>15
c=(u^v-v)&65535
Q=int32(*_u16(a,uint32(c<<1)+uint32(_consts[202])))
w=67
if uint32(w)<=uint32(c){x=w
}else{x=c
}
y=1
R=int32(*_u16(a,uint32(r+x<<(uint(y)%32))))
z=s+Q+R
if uint32(y)<uint32(c){A=2
}else{A=c
}
B=2
C= *_i32(a,uint32(i+A<<(uint(B)%32)))
D=t-1
if D!=0{h=h+B
i=i+12
r=C
s=z
t=D
continue
}
break
break
}
e=d
E=C
F=z
}else{e=b
E=o
F=g
}
G=1
H=int32(*_u16(a,uint32(p+e<<(uint(G)%32))))
I=base.I32_extend16_s(H)>>15
f=(H^I-I)&65535
S=int32(*_u16(a,uint32(f<<(uint(G)%32))+uint32(_consts[202])))
J=67
if uint32(J)<=uint32(f){K=J
}else{K=f
}
T=int32(*_u16(a,uint32(E+K<<1)))
L=F+S+T
if uint32(e)<=14{U=int32(*_u8(a,uint32(e)+uint32(_consts[203])))
if f==1{N=11
}else{N=22
}
V=int32(*_u8(a,uint32(k+U*33+N)))
W=int32(*_u16(a,uint32(V<<1)+uint32(_consts[201])))
O=L+W
}else{O=L
}
return O
}
X=int32(*_u16(a,uint32(l<<1)+uint32(_consts[201])))
return X
}
func Fn30111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,A,b,k,B,c,C,l,D,E,F,n,G,H,o,I int32
var J,K,p,L,N,f,O,g,q,r,s,t,P,d,Q,h int32
var u,v,i,R,S,j,w,x,e,y,T int32
z=int32(*_u8(a,uint32(l1)))
switch z{case 0:goto b
case 1:goto c
default:}
N= *_i32(a,uint32(l0))
f=int32(*_u16(a,uint32(l1)+2))
if uint32(f)<=511{goto d
}
g=1
q=f-g
r=base.I32_clz(q)
s=int32(uint32(q)>>(uint(30-r)%32))&g|r<<(uint(g)%32)^62
e:t=N+s<<2+1024
P= *_i32(a,uint32(t))
*_i32(a,uint32(t))=P+1
d= *_i32(a,uint32(l1)+4)
if l2==0{goto f
}
i=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l3,d)
a=m.M
R=m.ExcPending
if R!=0{goto g
}
if i<=511{goto h
}
j=1
w=i-j
x=base.I32_clz(w)
e=int32(uint32(w)>>(uint(30-x)%32))&j|x<<(uint(j)%32)^62
a:y=l0+e<<2+3076
T= *_i32(a,uint32(y))
*_i32(a,uint32(y))=T+1
return
c:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(l1)+4)
p=J+K<<2+1120
L= *_i32(a,uint32(p))
*_i32(a,uint32(p))=L+1
return
b:A=int32(*_u8(a,uint32(l1)+7))
b=2
k=l0+A<<(uint(b)%32)
B= *_i32(a,uint32(k)+2052)
c=1
*_i32(a,uint32(k)+2052)=B+c
C=int32(*_u8(a,uint32(l1)+6))
l=l0+C<<(uint(b)%32)
D= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=D+c
E= *_i32(a,uint32(l0))
F=int32(*_u8(a,uint32(l1)+5))
n=E+F<<(uint(b)%32)
G= *_i32(a,uint32(n))
*_i32(a,uint32(n))=G+c
H=int32(*_u8(a,uint32(l1)+4))
o=l0+H<<(uint(b)%32)
I= *_i32(a,uint32(o)+1028)
*_i32(a,uint32(o)+1028)=I+c
return
d:O=int32(*_i8(a,uint32(f<<1)+uint32(_consts[204])))
s=O
goto e
f:if!(d<=511){h=1
u=d-h
v=base.I32_clz(u)
e=int32(uint32(u)>>(uint(30-v)%32))&h|v<<(uint(h)%32)^62
goto a
}
Q=int32(*_i8(a,uint32(d<<1)+uint32(_consts[204])))
e=Q
goto a
g:return
h:S=int32(*_i8(a,uint32(i<<1)+uint32(_consts[204])))
e=S
goto a
}
func Fn30118(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{b:=m.M
var l,a,n,o,p,q,j,r,s,e,t,u,v,w,x,y int32
var z,A int32
var B,C,f,D,E,c,g,h,F,G,i,k,d int64
l=m.G0
a=l-48
m.G0=a
n= *(*int32)(unsafe.Add(b,_consts[205]))
m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,a+24,a)
b=m.M
o=m.ExcPending
if o!=0{goto c
}
if l2!=0{goto d
}
e:if l3!=0{goto f
}
g:e= *(*int32)(unsafe.Add(b,uint32(a)+36))
if 4<e{goto h
}
if e<2{d=0
goto a
}
switch e-2{case 0:goto i
case 1:c=950
goto b
default:}
c=700
b:g= *(*int64)(unsafe.Add(b,uint32(a)+24))
t= *(*int32)(unsafe.Add(b,uint32(a)+32))
u= *(*int32)(unsafe.Add(b,uint32(a)+40))
h=g*(1000-c)+c*base.I64_extend_i32_u(t<<1-u)<<23
if 0<=h{goto j
}
G=base.I64_div_u_s(500-h,int64(1000))
i=0-G
k:if uint64(i)<uint64(g){goto l
}
k=i
m:d=k
a:v= *(*int32)(unsafe.Add(b,uint32(a)))
w= *(*int32)(unsafe.Add(b,uint32(a)+12))
x= *(*int32)(unsafe.Add(b,uint32(a)+4))
y= *(*int32)(unsafe.Add(b,uint32(a)+20))
z= *(*int32)(unsafe.Add(b,uint32(a)+8))
A= *(*int32)(unsafe.Add(b,uint32(a)+16))
m.G0=a+48
return d+base.I64_extend_i32_u(w*240+v*1600+x*2640+y*720+z*1840+A*3360)<<13+401814323
c:return 0
d:p=int32(*(*uint16)(unsafe.Add(b,uint32(a)+44)))
q= *(*int32)(unsafe.Add(b,uint32(a)+36))
if q!=1{goto n
}
j=p
o: *(*uint16)(unsafe.Add(b,uint32(l2)))=uint16(j)
goto e
n:j= -1
goto o
f:r= *(*int32)(unsafe.Add(b,uint32(a)+16))
s= *(*int32)(unsafe.Add(b,uint32(a)+20))
*(*uint8)(unsafe.Add(b,uint32(l3)))=uint8(base.B2i32(r|s!=0))
goto g
h:c=627
goto b
i:B= *(*int64)(unsafe.Add(b,uint32(a)+24))
C=int64(*(*uint32)(unsafe.Add(b,uint32(a)+32)))
f=B+C*830472192
if!(0<=f){E=base.I64_div_u_s(50-f,int64(100))
d=0-E
goto a
}
D=base.I64_div_u_s(f+50,int64(100))
d=D
goto a
j:F=base.I64_div_u_s(h+500,int64(1000))
i=F
goto k
l:k=g
goto m
}
func Fn30125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int64{a:=m.M
var z,o,b,A,B,C,D,d,e,E,F,p,q,G,H,I int32
var J,r,s int32
var K,L,f,t,g,N,O,u,h,P,Q,v,c,R,S,w int64
var x,i,j,k,l,n,y int64
z=m.G0
o=1024
b=z-o
m.G0=b
base.MemoryFill(m,b,int32(0),o)
A= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l6,l7,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[207]))
K=m.T0[C].(func(*base.Module,int32,int32)int64)(m,b,l8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
L=int64(*_u32(a,uint32(b)))
d=4
e=b+1020
f=2013265920
t=L*25165824
b:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(d+b))
g=f*base.I64_extend_i32_u(E+F)
if 0<=g{goto c
}
O=base.I64_div_u_s(50-g,int64(100))
u=0-O
d:h=f*6
if 0<=h{goto e
}
Q=base.I64_div_u_s(4-h,int64(10))
v=0-Q
f:c=t+u
p=4
q=d+p
if q!=64{d=q
e=e-p
f=v
t=c
goto b
}
G=int32(*_u8(a,uint32(l4)+1))
H=int32(*_u8(a,uint32(l5)+1))
I=int32(*_u8(a,uint32(l4)+2))
J=int32(*_u8(a,uint32(l5)+2))
m.G0=b+1024
if 0<=c{goto g
}
S=base.I64_div_u_s(5-c,int64(10))
w=0-S
h:x=K-w
r=l6&255
if G==r{goto i
}
i=x
j:if H==r{goto k
}
j=i
l:s=l7&255
if I==s{goto m
}
k=j
n:if s==J{goto o
}
l=k
p:if l6!=0{goto q
}
n=l-25165824
r:if l7!=0{goto s
}
y=n-25165824
t:return y
a:return 0
c:N=base.I64_div_u_s(g+50,int64(100))
u=N
goto d
e:P=base.I64_div_u_s(h+4,int64(10))
v=P
goto f
g:R=base.I64_div_u_s(c+5,int64(10))
w=R
goto h
i:i=x-25165824
goto j
k:j=i-25165824
goto l
m:k=j-25165824
goto n
o:l=k-25165824
goto p
q:n=l
goto r
s:y=n
goto t
}
func Fn30184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var f,g,r,h,i,j,s int64
var b,k,l,c,d,e,n,o,p,t,q int32
f=base.I64_extend_i32_s(l4)
g=f*base.I64_extend_i32_s(l7)<<3
if uint64(g)<=4294967295{*_i32(a,uint32(l0)+72)=l6
*_i32(a,uint32(l0)+68)=l3
*_i64(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+56)=l5
*_i32(a,uint32(l0)+52)=l4
*_i32(a,uint32(l0)+48)=l2
*_i32(a,uint32(l0)+44)=l1
*_i32(a,uint32(l0)+8)=l7
b=base.B2i32(l2<l5)
*_i32(a,uint32(l0)+4)=b
k=base.B2i32(l1<l4)
*_i32(a,uint32(l0))=k
if l1<l4{l=l1-1
}else{l=l4
}
*_i32(a,uint32(l0)+40)=l
if l1<l4{c=l4-1
}else{c=l1
}
*_i32(a,uint32(l0)+36)=c
if k==0{r=base.I64_div_u_s(int64(4294967296),f)
*_u32(a,uint32(l0)+12)=uint32(r)
}else{}
d=l5-b
*_i32(a,uint32(l0)+32)=d
e=l2-b
*_i32(a,uint32(l0)+28)=e
if b==0{*_i32(a,uint32(l0)+24)=e
h=4294967296
i=base.I64_div_u_s(base.I64_extend_i32_u(l5)<<32,base.I64_extend_i32_s(e)*base.I64_extend_i32_s(c))
if uint64(h)<=uint64(i){j=h
}else{j=i
}
*_u32(a,uint32(l0)+20)=uint32(j)
n=d
}else{*_i32(a,uint32(l0)+24)=d
n=c
}
*_i32(a,uint32(l0)+76)=l8
s=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(n))
*_u32(a,uint32(l0)+16)=uint32(s)
*_i32(a,uint32(l0)+80)=l8+l4*l7<<2
o=base.I32_wrap_i64(g)
if o!=0{base.MemoryFill(m,l8,int32(0),o)
}else{}
p= *(*int32)(unsafe.Add(a,_consts[208]))
t= *(*int32)(unsafe.Add(a,_consts[209]))
if p!=t{*(*int32)(unsafe.Add(a,_consts[210]))=18927
*(*int32)(unsafe.Add(a,_consts[211]))=18928
*(*int32)(unsafe.Add(a,_consts[212]))=18929
*(*int32)(unsafe.Add(a,_consts[213]))=18930
*(*int32)(unsafe.Add(a,_consts[209]))=p
}else{}
q=1
}else{q=0
}
return q
}
func Fn30368(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,E,F,G,e,f,H,I,J,K,g,b,h,c,d,i int32
var j,L,N,k,l,n,O,P,Q,o,p,R,S,q,r,s int32
var T,U,t,u,v,V,W,X,w,x,Y,Z,y,z,A,B int32
var C,aa int32
var ab,ac int64
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+44)
if l2==0{goto e
}
f:J= *_i32(a,uint32(l0)+28)
if J==0{goto g
}
h:aa=m.G0
m.G0=aa+32
return
d:base.Wasm_trap_unreachable()
for{}
e:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e))
*_i32(a,uint32(f)+20)=40
H= *_i32(a,uint32(f))
m.T0[H].(func(*base.Module,int32))(m,e)
a=m.M
I=m.ExcPending
if I==0{goto f
}
a:return
g:K= *_i32(a,uint32(l0)+40)
g= -1
b=l2+G
h=int32(int64(K)|int64(l1&int32(int64(g<<(uint(l2)%32))^int64(g))<<(uint(24-b)%32)))
if 8<=b{goto i
}
B=h
C=b
j: *_i32(a,uint32(l0)+44)=C
*_i32(a,uint32(l0)+40)=B
goto h
i:c=h
d=b
k:i= *_i32(a,uint32(l0)+32)
j=1
*_i32(a,uint32(l0)+32)=i+j
L=int32(uint32(c)>>16)
*_u8(a,uint32(i))=uint8(L)
N= *_i32(a,uint32(l0)+36)
k=N-j
*_i32(a,uint32(l0)+36)=k
if k==0{goto l
}
m:q=16711680
if c&q!=q{goto b
}
r= *_i32(a,uint32(l0)+32)
s=1
*_i32(a,uint32(l0)+32)=r+s
T=0
*_u8(a,uint32(r))=uint8(T)
U= *_i32(a,uint32(l0)+36)
t=U-s
*_i32(a,uint32(l0)+36)=t
if t!=0{goto b
}
u= *_i32(a,uint32(l0)+48)
v= *_i32(a,uint32(u)+24)
V= *_i32(a,uint32(v)+12)
W=m.T0[V].(func(*base.Module,int32)int32)(m,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto n
}
c:ac= *_i64(a,uint32(v))
*_i64(a,uint32(l0)+32)=ac
b:y=8
z=d-y
A=c<<(uint(y)%32)
if 15<d{c=A
d=z
goto k
}
B=A
C=z
goto j
l:l= *_i32(a,uint32(l0)+48)
n= *_i32(a,uint32(l)+24)
O= *_i32(a,uint32(n)+12)
P=m.T0[O].(func(*base.Module,int32)int32)(m,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto o
}
p:ab= *_i64(a,uint32(n))
*_i64(a,uint32(l0)+32)=ab
goto m
o:o= *_i32(a,uint32(l0)+48)
p= *_i32(a,uint32(o))
*_i32(a,uint32(p)+20)=24
R= *_i32(a,uint32(p))
m.T0[R].(func(*base.Module,int32))(m,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto p
n:w= *_i32(a,uint32(l0)+48)
x= *_i32(a,uint32(w))
*_i32(a,uint32(x)+20)=24
Y= *_i32(a,uint32(x))
m.T0[Y].(func(*base.Module,int32))(m,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
goto c
}
func Fn30421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var Q,R,S,T,j,k,l,n,o,p,q,r,b,U,z,V int32
var W,X,c,s,t,u,v,d,A,e,f,g,w,B,Y,h int32
var C,Z,D,E,aa,i,ab,ac,ad,x,F,G,H,I,J,K int32
var L,N,O,ae,P,af,ag,ah,y int32
if 0<l4{Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1))
T= *_i32(a,uint32(l0)+112)
j=l2
k=l3
l=l4
n=T
for{o=j<<2
p= *_i32(a,uint32(Q+o))
q= *_i32(a,uint32(o+R))
r= *_i32(a,uint32(o+S))
b= *_i32(a,uint32(k))
if b&3!=0{U=int32(*_u8(a,uint32(q)))
z=3
V=int32(*_u8(a,uint32(r)))
W=int32(*_u8(a,uint32(p)))
X=U<<(uint(z)%32)&2016|V<<8&63488|int32(uint32(W)>>(uint(z)%32))
*_u16(a,uint32(b))=uint16(X)
c=1
s=q+c
t=p+c
u=r+c
v=b+2
d=n-c
}else{s=q
t=p
u=r
v=b
d=n
}
A=int32(uint32(d)>>1)
if A!=0{e=s
f=t
g=u
w=v
B=A
for{Y=int32(*_u8(a,uint32(e)))
h=3
C=2016
Z=int32(*_u8(a,uint32(g)))
D=8
E=63488
aa=int32(*_u8(a,uint32(f)))
i=1
ab=int32(*_u8(a,uint32(g+i)))
ac=int32(*_u8(a,uint32(e+i)))
ad=int32(*_u8(a,uint32(f+i)))
*_i32(a,uint32(w))=Y<<(uint(h)%32)&C|Z<<(uint(D)%32)&E|int32(uint32(aa)>>(uint(h)%32))|(ab<<(uint(D)%32)&E|ac<<(uint(h)%32)&C|int32(uint32(ad)>>(uint(h)%32)))<<16
x=2
F=f+x
G=e+x
H=g+x
I=w+4
J=B-i
if J!=0{e=G
f=F
g=H
w=I
B=J
continue
}
break
break
}
K=G
L=F
N=H
O=I
}else{K=s
L=t
N=u
O=v
}
if d&1!=0{ae=int32(*_u8(a,uint32(K)))
P=3
af=int32(*_u8(a,uint32(N)))
ag=int32(*_u8(a,uint32(L)))
ah=ae<<(uint(P)%32)&2016|af<<8&63488|int32(uint32(ag)>>(uint(P)%32))
*_u16(a,uint32(O))=uint16(ah)
}else{}
y=1
if uint32(y)<uint32(l){j=j+y
k=k+4
l=l-y
n=d
continue
}
break
break
}
}else{}
return
}
func Fn30423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,P,Q,R,S,i,j,k,c,l,n,d,T,o,y,U int32
var z,p,q,e,A,f,r,g,B,V,C,s,h,D,t,E int32
var F,W,u,G,H,I,J,K,L,N,v,X,w,O,Y,x int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
P= *_i32(a,uint32(l0)+140)
Q= *_i32(a,uint32(P&3<<2)+uint32(_consts[214]))
R= *_i32(a,uint32(l1))
S= *_i32(a,uint32(l0)+112)
i=l2
j=l3
k=l4
c=Q
l=S
for{n= *_i32(a,uint32(R+i<<2))
d= *_i32(a,uint32(j))
if d&3!=0{T=int32(*_u8(a,uint32(n)))
o=int32(*_u8(a,uint32(T+(b+c&255))))
y=3
U=o<<(uint(y)%32)&2016|int32(uint32(o)>>(uint(y)%32))|o<<8&63488
*_u16(a,uint32(d))=uint16(U)
z=1
p=n+z
q=d+2
e=l-z
}else{p=n
q=d
e=l
}
A=int32(uint32(e)>>1)
if A!=0{f=p
r=q
g=c
B=A
for{V=int32(*_u8(a,uint32(f)))
C=255
s=int32(*_u8(a,uint32(V+(b+g&C))))
h=3
D=2016
t=8
E=63488
F=1
W=int32(*_u8(a,uint32(f+F)))
u=int32(*_u8(a,uint32(W+(b+int32(uint32(g)>>(uint(t)%32))&C))))
G=16
*_i32(a,uint32(r))=s<<(uint(h)%32)&D|int32(uint32(s)>>(uint(h)%32))|s<<(uint(t)%32)&E|(u<<(uint(t)%32)&E|u<<(uint(h)%32)&D|int32(uint32(u)>>(uint(h)%32)))<<(uint(G)%32)
H=f+2
I=r+4
J=base.I32_rotl(g,G)
K=B-F
if K!=0{f=H
r=I
g=J
B=K
continue
}
break
break
}
L=H
N=I
v=J
}else{L=p
N=q
v=c
}
if e&1!=0{X=int32(*_u8(a,uint32(L)))
w=int32(*_u8(a,uint32(X+(b+v&255))))
O=3
Y=w<<(uint(O)%32)&2016|int32(uint32(w)>>(uint(O)%32))|w<<8&63488
*_u16(a,uint32(N))=uint16(Y)
}else{}
x=1
if uint32(x)<uint32(k){i=i+x
j=j+4
k=k-x
c=v
l=e
continue
}
break
break
}
}else{}
return
}
func Fn30450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var Q,R,S,T,h,i,j,k,l,n,o,p,b,U,A,V int32
var W,X,q,r,s,t,u,c,B,d,e,f,v,C,Y,g int32
var D,Z,w,E,aa,x,ab,ac,ad,y,F,G,H,I,J,K int32
var L,N,O,ae,P,af,ag,ah,z int32
if 0<l4{Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1))
T= *_i32(a,uint32(l0)+112)
h=l2
i=l3
j=l4
k=T
for{l=h<<2
n= *_i32(a,uint32(Q+l))
o= *_i32(a,uint32(l+R))
p= *_i32(a,uint32(l+S))
b= *_i32(a,uint32(i))
if b&3!=0{U=int32(*_u16(a,uint32(o)))
A=3
V=int32(*_u16(a,uint32(p)))
W=int32(*_i16(a,uint32(n)))
X=U<<(uint(A)%32)&2016|V<<8&63488|int32(uint32(W)>>(uint(A)%32))
*_u16(a,uint32(b))=uint16(X)
q=2
r=o+q
s=n+q
t=p+q
u=b+4
c=k-1
}else{r=o
s=n
t=p
u=b
c=k
}
B=int32(uint32(c)>>1)
if B!=0{d=r
e=s
f=t
v=u
C=B
for{Y=int32(*_u16(a,uint32(d)))
g=3
D=2016
Z=int32(*_u16(a,uint32(f)))
w=8
E=63488
aa=int32(*_i16(a,uint32(e)))
x=2
ab=int32(*_u16(a,uint32(d+x)))
ac=int32(*_u16(a,uint32(f+x)))
ad=int32(*_i16(a,uint32(e+x)))
*_i32(a,uint32(v))=Y<<(uint(g)%32)&D|Z<<(uint(w)%32)&E|int32(uint32(aa)>>(uint(g)%32))|(ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
y=4
F=e+y
G=d+y
H=f+y
I=v+w
J=C-1
if J!=0{d=G
e=F
f=H
v=I
C=J
continue
}
break
break
}
K=G
L=F
N=H
O=I
}else{K=r
L=s
N=t
O=u
}
if c&1!=0{ae=int32(*_u16(a,uint32(K)))
P=3
af=int32(*_u16(a,uint32(N)))
ag=int32(*_i16(a,uint32(L)))
ah=ae<<(uint(P)%32)&2016|af<<8&63488|int32(uint32(ag)>>(uint(P)%32))
*_u16(a,uint32(O))=uint16(ah)
}else{}
z=1
if uint32(z)<uint32(j){h=h+z
i=i+4
j=j-z
k=c
continue
}
break
break
}
}else{}
return
}
func Fn30473(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var Q,R,S,T,h,i,j,k,l,n,o,p,b,U,A,V int32
var W,X,q,r,s,t,u,c,B,d,e,f,v,C,Y,g int32
var D,Z,w,E,aa,x,ab,ac,ad,y,F,G,H,I,J,K int32
var L,N,O,ae,P,af,ag,ah,z int32
if 0<l4{Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1))
T= *_i32(a,uint32(l0)+112)
h=l2
i=l3
j=l4
k=T
for{l=h<<2
n= *_i32(a,uint32(Q+l))
o= *_i32(a,uint32(l+R))
p= *_i32(a,uint32(l+S))
b= *_i32(a,uint32(i))
if b&3!=0{U=int32(*_u16(a,uint32(o)))
A=3
V=int32(*_u16(a,uint32(p)))
W=int32(*_u16(a,uint32(n)))
X=U<<(uint(A)%32)&2016|V<<8&63488|int32(uint32(W)>>(uint(A)%32))
*_u16(a,uint32(b))=uint16(X)
q=2
r=o+q
s=n+q
t=p+q
u=b+4
c=k-1
}else{r=o
s=n
t=p
u=b
c=k
}
B=int32(uint32(c)>>1)
if B!=0{d=r
e=s
f=t
v=u
C=B
for{Y=int32(*_u16(a,uint32(d)))
g=3
D=2016
Z=int32(*_u16(a,uint32(f)))
w=8
E=63488
aa=int32(*_u16(a,uint32(e)))
x=2
ab=int32(*_u16(a,uint32(d+x)))
ac=int32(*_u16(a,uint32(f+x)))
ad=int32(*_u16(a,uint32(e+x)))
*_i32(a,uint32(v))=Y<<(uint(g)%32)&D|Z<<(uint(w)%32)&E|int32(uint32(aa)>>(uint(g)%32))|(ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
y=4
F=e+y
G=d+y
H=f+y
I=v+w
J=C-1
if J!=0{d=G
e=F
f=H
v=I
C=J
continue
}
break
break
}
K=G
L=F
N=H
O=I
}else{K=r
L=s
N=t
O=u
}
if c&1!=0{ae=int32(*_u16(a,uint32(K)))
P=3
af=int32(*_u16(a,uint32(N)))
ag=int32(*_u16(a,uint32(L)))
ah=ae<<(uint(P)%32)&2016|af<<8&63488|int32(uint32(ag)>>(uint(P)%32))
*_u16(a,uint32(O))=uint16(ah)
}else{}
z=1
if uint32(z)<uint32(j){h=h+z
i=i+4
j=j-z
k=c
continue
}
break
break
}
}else{}
return
}
func Fn30971(m*base.Module,l0 int32){a:=m.M
var b,h,f,c,t,u,j,v,w,x,y,z,A,k,e,i int32
var l,B,C,g,n,D,E,o,d,p,F,G,q,H,I,r int32
var s,J,K int32
b= *_i32(a,uint32(l0)+532)
if b!=0{goto e
}
f:return
e:h= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(b))
c= *_i32(a,uint32(l0)+100)
t= *_i32(a,uint32(b)+24)
Fn30730(m,c,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+24)=0
if uint32(f)<2{goto b
}
j=f<<2-4
if j==0{goto b
}
base.MemoryFill(m,b+28,int32(0),j)
b:v= *_i32(a,uint32(b)+216)
Fn30730(m,c,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+216)=0
x= *_i32(a,uint32(b)+148)
Fn30730(m,c,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+148)=0
z= *_i32(a,uint32(b)+288)
Fn30730(m,c,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
*_i32(a,uint32(b)+288)=k
if f==k{goto c
}
e=f<<2
i=0
l=base.B2i32(e==i)
if l==i{goto g
}
h:if l==0{goto i
}
j:if e==i{goto c
}
base.MemoryFill(m,b+284,int32(0),e)
c:B= *_i32(a,uint32(b)+136)
Fn30730(m,c,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(b)+136)=0
if h!=0{goto k
}
d:J= *_i32(a,uint32(l0)+532)
Fn30730(m,c,J)
a=m.M
K=m.ExcPending
if K==0{*_i32(a,uint32(l0)+532)=0
goto f
}
a:return
g:base.MemoryFill(m,b+212,int32(0),e)
goto h
i:base.MemoryFill(m,b+144,int32(0),e)
goto j
k:g=b+8
n=h
l:D= *_i32(a,uint32(g))
Fn30730(m,c,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(g))=0
o=n-1
if o!=0{g=g+4
n=o
goto l
}
d=b+96
p=h
m:F= *_i32(a,uint32(d))
Fn30730(m,c,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d))=0
q=d-4
H= *_i32(a,uint32(q))
Fn30730(m,c,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=0
*_u8(a,uint32(d-8))=uint8(r)
*_i32(a,uint32(q))=r
s=p-1
if s!=0{d=d+12
p=s
goto m
}
goto d
goto d
}
func Fn31041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bB,bC,bD,r,s,bE,bF,bG,bH,bI,bJ,bK,bL,bM,c,al int32
var b,bN,am,an,bO,bP,bQ,bR,bS,bT,bU,t,u,bV,bW,ao int32
var v,w,ap,aq,ar,f,l,x,as,bX,i,y,at,bY,g,au int32
var n,bZ,av,aw,z,b0,ax,P,ay,az,aA,o,j,Q,aB,aC int32
var b1,aD,A,B,aE,C,D,p,aF,aG,aH,aI,aJ,aK,E,aL int32
var aM,aN,R,F,b2,aO,aP,k,S,aQ,aR,T,aS,b3,b4,b5 int32
var aT,q,aU,U,b6,b7,V,h,b8,aV,b9,ca,cb,aW,cc,cd int32
var W,aX,X,Y,aY,G,ce,d,H,cf,Z,aa,aZ,ab,a0,a1 int32
var ac,I,cg,ad,ae,a2,af,a3,a4,ch,a5,a6,ag,ci,cj,ck int32
var a7,a8,e int32
var a9,ah,ai,ba,cl,bb,bc,bd,cm,cn,be,bf,bg,co,aj,bh int64
var bi,bj,bk,bl,bm,ak,cp,bn,J,K,L,cq,bo,cr,bp,cs int64
var bq,br,N,bs,bt,bu,bv,ct,bw,O,bx,by,bz,bA,cu int64
_,_,_,_,_=bK,bZ,b0,cf,cg
bB=m.G0
bC=m.G4
if bB-bC<65536{goto l
}
bD=m.G0
r=bD-16
m.G0=r
s= *_i32(a,uint32(l0))
bE=int32(*_u8(a,uint32(s)+8))
if bE&2!=0{goto m
}
c=s
n:al=0
b= *_i32(a,uint32(c)+88)
bN=int32(*_u8(a,uint32(c)+8))
if bN&1!=0{goto o
}
B=b+12
*_i32(a,uint32(B)+24)=0
aj=0
*_i64(a,uint32(B)+16)=aj
*_i64(a,uint32(B)+8)=aj
*_i64(a,uint32(B))=aj
aE=65536
*_i32(a,uint32(b)+16)=aE
aM=20
aN=aE
p: *_i32(a,uint32(aM+b))=aN
R=0
f:F=R
g:if F!=0{e=F
goto a
}
b2= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(b2)+760)
aP= *_i32(a,uint32(aO)+3076)
k=0
S= *_i32(a,uint32(aO))
if S==k{goto q
}
aQ= *_i32(a,uint32(S)+16)
if aQ==0{goto r
}
aR=S+20
T=aR
s:aS= *_i32(a,uint32(T))
b3= *_i32(a,uint32(aS))
b4= *_i32(a,uint32(b3)+8)
b5=Fn37990(m,b4,8657792)
a=m.M
if b5==0{goto t
}
aT=T+4
if uint32(aT)<uint32(aR+aQ<<2){T=aT
goto s
}
q=0
d:if q==0{e=k
goto a
}
if aP==0{e=k
goto a
}
aU= *_i32(a,uint32(aP))
if aU==0{e=k
goto a
}
U=m.T0[aU].(func(*base.Module,int32)int32)(m,q)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if U==0{e=k
goto a
}
b7= *_i32(a,uint32(l0))
V= *_i32(a,uint32(b7)+760)
h= *_i32(a,uint32(V)+1436)
b8= *_i32(a,uint32(l0)+40)
aV= *_i32(a,uint32(b8))
b9= *_i32(a,uint32(aV))
ca= *_i32(a,uint32(l0)+16)
cb= *_i32(a,uint32(l0)+20)
aW=0
cc= *_i32(a,uint32(U)+4)
m.T0[cc].(func(*base.Module,int32,int32,int32,int32,int32))(m,b9,ca,cb,aW,aW)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
W= *_i32(a,uint32(V)+2020)
if W==0{e=k
goto a
}
aX=W<<2
X=V+aX+2020
Y=aV+aX
aY=W
u:G= *_i32(a,uint32(l0)+16)
ce= *_i32(a,uint32(X))
d= *_i32(a,uint32(ce)+64)
if d!=h{goto v
}
ch= *_i32(a,uint32(l0)+20)
a5=G
a6=ch
w:ag=0
ci= *_i32(a,uint32(Y))
cj= *_i32(a,uint32(U)+4)
m.T0[cj].(func(*base.Module,int32,int32,int32,int32,int32))(m,ci,a5,a6,ag,ag)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
a7=4
a8=aY-1
if a8!=0{X=X-a7
Y=Y-a7
aY=a8
goto u
}
e=ag
a:m.G0=r+16
return e
l:base.Wasm_trap_unreachable()
for{}
m:bF= *_i32(a,uint32(s)+580)
bG= *_i32(a,uint32(bF)+112)
bH=m.T0[bG].(func(*base.Module,int32,int32,int32)int32)(m,s,l1,r+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH==0{goto x
}
*_i32(a,uint32(l0)+44)= -1
bM= *_i32(a,uint32(l0))
c=bM
goto n
b:return 0
x:bJ= *_i32(a,uint32(r)+12)
bK=Fn31042(m,l0,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
e=0
goto a
h:aI=23
aJ=(aF+32)>>6
if 65535<aJ{R=aI
goto f
}
aK=(aH+32)>>6
if 65535<aK{R=aI
goto f
}
*_u16(a,uint32(b)+14)=uint16(aK)
*_u16(a,uint32(b)+12)=uint16(aJ)
ak=int64(*_i32(a,uint32(b)+20))
cp=int64(*_i16(a,uint32(c)+72))
bn=ak*cp
J=63
K=32768
L=16
E= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(bn+bn>>(uint(J)%64)+K)>>(uint(L)%64)))&E
cq=int64(*_i16(a,uint32(c)+70))
bo=ak*cq
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(bo+bo>>(uint(J)%64)+K)>>(uint(L)%64)))+63)&E
cr=int64(*_i16(a,uint32(c)+74))
bp=ak*cr
aL=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(bp+bp>>(uint(J)%64)+K)>>(uint(L)%64)))+aL)&E
cs=int64(*_i16(a,uint32(c)+76))
bq=cs*base.I64_extend_i32_s(aG)
aM=36
aN=(base.I32_wrap_i64(int64(uint64(bq+bq>>(uint(J)%64)+K)>>(uint(L)%64)))+aL)&E
goto p
c:bh=int64(*_u16(a,uint32(c)+68))
bi=bh*base.I64_extend_i32_s(D)
bj=63
bk=32768
bl=16
bm=base.I64_extend_i32_s(p)*bh
aF=base.I32_wrap_i64(int64(uint64(bm+bm>>(uint(bj)%64)+bk)>>(uint(bl)%64)))
aG=p
aH=base.I32_wrap_i64(int64(uint64(bi+bi>>(uint(bj)%64)+bk)>>(uint(bl)%64)))
goto h
i: *_i32(a,uint32(b)+20)=C
D=C
p=C
goto c
o:am= *_i32(a,uint32(l1))
switch am{case 0:goto y
case 1:goto z
case 2:goto A
case 3:goto B
case 4:goto C
default:f=al
l=al
}
j:x= *_i32(a,uint32(l1)+4)
as= *_i32(a,uint32(l1)+12)
if as!=0{goto D
}
i=x
E:y= *_i32(a,uint32(l1)+8)
at= *_i32(a,uint32(l1)+16)
if at!=0{goto F
}
g=y
G:if x!=0{goto H
}
au=1
I:if au!=0{goto J
}
K:if f==0{goto L
}
z=0
bb=base.I64_extend_i32_s(i)
b0=base.B2i32(i<z)
if i<z{goto M
}
bc=bb
N:bd=base.I64_extend_i32_u(f)
cm=base.I64_div_u_s(bc<<16+int64(uint64(bd)>>1),bd)
ax=base.I32_wrap_i64(cm)
if i<z{goto O
}
P=ax
P: *_i32(a,uint32(b)+16)=P
o=i
j=P
Q:if y==0{goto R
}
aC=g
S:switch am{case 0:aF=o
aG=j
aH=aC
goto h
default:case 3:goto T
}
b1= *_i32(a,uint32(b)+20)
D=b1
p=j
goto c
k: *_i32(a,uint32(b)+16)=A
D=A
p=A
goto c
e:ap=31
aq=w>>(uint(ap)%32)
ar=v>>(uint(ap)%32)
f=v^ar-ar
l=aq^w-aq
goto j
z:bV=int32(*_i16(a,uint32(c)+70))
bW=int32(*_i16(a,uint32(c)+72))
ao=bV-bW
v=ao
w=ao
goto e
C:t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=t
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=u
if t==0{A=u
goto k
}
if u!=0{D=u
p=t
goto c
}
C=t
goto i
B:bS=int32(*_i16(a,uint32(c)+76))
bT=int32(*_i16(a,uint32(c)+70))
bU=int32(*_i16(a,uint32(c)+72))
v=bS
w=bT-bU
goto e
A:bO= *_i32(a,uint32(c)+60)
bP= *_i32(a,uint32(c)+52)
bQ= *_i32(a,uint32(c)+64)
bR= *_i32(a,uint32(c)+56)
v=bO-bP
w=bQ-bR
goto e
y:an=int32(*_u16(a,uint32(c)+68))
f=an
l=an
goto j
D:bX=base.I32_div_s(x*as+36,int32(72))
i=bX
goto E
F:bY=base.I32_div_s(at*y+36,int32(72))
g=bY
goto G
U:ay= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=ay
cn=base.I64_div_u_s(ah*base.I64_extend_i32_u(f)+ba,ai)
az=base.I32_wrap_i64(cn)
if g<n{goto V
}
aA=az
W:o=aA
j=ay
goto Q
H:au=y
goto I
J:if l==0{goto X
}
n=0
a9=base.I64_extend_i32_s(g)
bZ=base.B2i32(g<n)
if g<n{goto Y
}
ah=a9
Z:ai=base.I64_extend_i32_u(l)
ba=int64(uint64(ai)>>1)
cl=base.I64_div_u_s(ah<<16+ba,ai)
av=base.I32_wrap_i64(cl)
if g<n{goto aa
}
aw=av
ab: *_i32(a,uint32(b)+20)=aw
if x==0{goto U
}
goto K
X:F=133
goto g
Y:ah=0-a9
goto Z
aa:aw=n-av
goto ab
L:F=133
goto g
M:bc=0-bb
goto N
O:P=z-ax
goto P
V:aA=0-az
goto W
R: *_i32(a,uint32(b)+20)=j
if f!=0{goto ac
}
Q=2147483647
ad:if o<0{goto ae
}
aB=Q
af:aC=aB
goto S
ac:be=base.I64_extend_i32_s(o)
if o<0{goto ag
}
bf=be
ah:bg=base.I64_extend_i32_u(f)
co=base.I64_div_u_s(base.I64_extend_i32_u(l)*bf+int64(uint64(bg)>>1),bg)
Q=base.I32_wrap_i64(co)
goto ad
ag:bf=0-be
goto ah
ae:aB=0-Q
goto af
T:aD= *_i32(a,uint32(b)+20)
if j<aD{C=j
goto i
}
A=aD
goto k
q:q=0
goto d
r:q=0
goto d
t:q=aS
goto d
v:H=0
br=base.I64_extend_i32_s(d)
cf=base.B2i32(d<H)
if d<H{goto ai
}
N=br
aj:if N==0{goto ak
}
bs=base.I64_extend_i32_s(h)
if h<0{goto al
}
bt=bs
am:bu=base.I64_extend_i32_s(G)
if G<0{goto an
}
bv=bu
ao:ct=base.I64_div_u_s(bt*bv+int64(uint64(N)>>1),N)
Z=base.I32_wrap_i64(ct)
ap:aa=0
aZ=G>>31|1
if h<aa{goto aq
}
ab=aZ
ar:if d<H{goto as
}
a0=ab
at:if a0<0{goto au
}
a1=Z
av:ac= *_i32(a,uint32(l0)+20)
I=0
bw=base.I64_extend_i32_s(d)
cg=base.B2i32(d<I)
if d<I{goto aw
}
O=bw
ax:if O==0{goto ay
}
bx=base.I64_extend_i32_s(h)
if h<0{goto az
}
by=bx
aA:bz=base.I64_extend_i32_s(ac)
if ac<0{goto aB
}
bA=bz
aC:cu=base.I64_div_u_s(by*bA+int64(uint64(O)>>1),O)
ad=base.I32_wrap_i64(cu)
aD:ae=0
a2=ac>>31|1
if h<ae{goto aE
}
af=a2
aF:if d<I{goto aG
}
a3=af
aH:if a3<0{goto aI
}
a4=ad
aJ:a5=a1
a6=a4
goto w
ai:N=0-br
goto aj
ak:Z=2147483647
goto ap
al:bt=0-bs
goto am
an:bv=0-bu
goto ao
aq:ab=aa-aZ
goto ar
as:a0=aa-ab
goto at
au:a1=H-Z
goto av
aw:O=0-bw
goto ax
ay:ad=2147483647
goto aD
az:by=0-bx
goto aA
aB:bA=0-bz
goto aC
aE:af=ae-a2
goto aF
aG:a3=ae-af
goto aH
aI:a4=I-ad
goto aJ
}
func Fn31364(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,s,h,P,l,n,Q,R,t,u,v,w,f,x,b,i int32
var c,y,S,T,z,o,A,j,B,d,C,k,e,U,D,E int32
var F,G,p,H,I,g,q,J,K int32
var L,N,O int64
_=U
r=l0+l2*1348
s=r+52
h= *_i32(a,uint32(r)+72)
if h!=0{P= *_i32(a,uint32(s)+12)
l=h+P*44
}else{l=0
}
n=l1+l2*452
L=int64(*_i32(a,uint32(n)+48))
Q= *_i32(a,uint32(l1)+44)
R=base.I32_div_u_s(Q,int32(40))
if uint32(h)<uint32(l){t=32
N=base.I64_extend_i32_u(R)*L
u=base.I32_wrap_i64(int64(uint64(N+N>>63+32768)>>16))
if t<=u{v=t
}else{v=u
}
w= *_i32(a,uint32(n+48)+216)
f=h
for{if w==0{}else{x=w
b=n+268
i=0
c=v
for{y= *_i32(a,uint32(b+24))
if y&1==0{g=i
q=c
}else{S= *_i32(a,uint32(s)+24)
T=int32(*_i8(a,uint32(f)+13))
if base.B2i32(y&2==0)^base.B2i32(S==T)!=0{g=i
q=c
}else{z=b+12
o=int32(*_i16(a,uint32(f)))
A= *_i32(a,uint32(b))
j=o-A
B=31
d=j>>(uint(B)%32)
C= *_i32(a,uint32(z))
k=o-C
e=k>>(uint(B)%32)
U=base.B2i32(uint32(k^e-e)<uint32(j^d-d))
if uint32(k^e-e)<uint32(j^d-d){D=z
}else{D=b
}
if uint32(k^e-e)<uint32(j^d-d){E=C
}else{E=A
}
F=o-E
G=F>>31
O=base.I64_extend_i32_u(F^G-G)*L
p=base.I32_wrap_i64(int64(uint64(O+O>>63+32768)>>16))
if p<c{H=D
}else{H=i
}
if c<p{I=c
}else{I=p
}
g=H
q=I
}
}
J=x-1
if J!=0{x=J
b=b+28
i=g
c=q
continue
}
break
break
}
if g==0{}else{*_i32(a,uint32(f)+20)=g
}
}
K=f+44
if uint32(K)<uint32(l){f=K
continue
}
break
break
}
}else{}
return
}
func Fn31996(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,q,r,j,e,D,k,l,E,s,F,G,H,f,t,d int32
var u,b,I,n,g,J,v,K,w,c,L,o,x,N,y,O int32
var P,Q,z,R,A,B,S,T,U,V,W,X,i,C,p int32
_,_,_,_,_=G,P,S,U,W
h= *_i32(a,uint32(l2))
q=int32(*_u16(a,uint32(l1)+4))
if q&1!=0{goto f
}
r=q&30
g: *_u16(a,uint32(l1)+4)=uint16(r)
j=l0+4
e=j+h<<6
D= *_i32(a,uint32(e)+8)
k=int32(*_i16(a,uint32(e)+4))
if k<0{goto h
}
l=k>>5
i:if l==0{f=h
goto c
}
E= *_i32(a,uint32(e)+16)
if k&2!=0{goto j
}
s=E
k:F=int32(*_u16(a,uint32(s)))
if F!=39{f=h
goto c
}
G=Fn35560(m,l1,e,0,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=h+1
c:t= *_i32(a,uint32(l0)+3204)
if t<=f{p=f
goto d
}
d=f
u=t
l:b=j+d<<6
I= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<0{goto m
}
g=n>>5
n:if g==0{goto e
}
J= *_i32(a,uint32(b)+16)
if n&2!=0{goto o
}
v=J
p:K=int32(*_u16(a,uint32(v)))
if K!=39{goto e
}
w=d+1
if u<=w{goto b
}
c=j+w<<6
L= *_i32(a,uint32(c)+8)
o=int32(*_i16(a,uint32(c)+4))
if o<0{goto q
}
x=o>>5
r:if x==0{goto b
}
N= *_i32(a,uint32(c)+16)
if o&2!=0{goto s
}
y=N
t:O=int32(*_u16(a,uint32(y)))
if O!=39{goto b
}
P=Fn35560(m,l1,b,0,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
z=0
R= *_i32(a,uint32(c)+8)
A=int32(*_i16(a,uint32(c)+4))
if A<z{goto u
}
B=A>>5
v:S=Fn35560(m,l1,c,z,B)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=d+2
w:C= *_i32(a,uint32(l0)+3204)
if i<C{d=i
u=C
goto l
}
p=i
d: *_i32(a,uint32(l2))=p
return
f:r=2
goto g
h:l=D
goto i
j:s=e+6
goto k
a:return
b:W=Fn35560(m,l1,b,0,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p=d
goto d
e:U=Fn35560(m,l1,b,0,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=d+1
goto w
m:g=I
goto n
o:v=b+6
goto p
q:x=L
goto r
s:y=c+6
goto t
u:B=R
goto v
}
func Fn32233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,q,i,r,j,c,d,e,k,s,f,g,h,t,l int32
var n,u,o,v int32
p= *_i32(a,uint32(l4))
if 0<p{o= -1
goto e
}
if base.B2i32(4294967264<uint32(l3-32))&base.B2i32(4294967284<=uint32(l2-13))==0{goto g
}
b= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0)+12)
if q<2{goto a
}
i= *_i32(a,uint32(l0))
r= *_i32(a,uint32(i+b<<2-4))
if r!= -2147483391{goto a
}
if b<=0{goto a
}
j=0
c=i
d=j
h:e= *_i32(a,uint32(c))
if e==0{goto f
}
if base.B2i32(-32769<l1)==0{goto i
}
if 32767<l1{goto b
}
if e<=l2<<8|l1<<16|l3{goto b
}
f:k=d-1
if j-b!=k{c=c+4
d=k
goto h
}
a:if 0<b{goto j
}
k:u= *_i32(a,uint32(l0)+8)
return u
b:v= *_i32(a,uint32(l0)+8)
return v-d
e:return o
g: *_i32(a,uint32(l4))=1
return-1
i:if e!= -2147483391{goto f
}
goto b
j:s= *_i32(a,uint32(l0))
f=s+b<<2-4
g=b+1
l:h= *_i32(a,uint32(f))
if h==0{goto c
}
if base.B2i32(-32769<l1)==0{goto m
}
if 32767<l1{goto d
}
if l2<<8|l1<<16|l3<h{goto c
}
d:t= *_i32(a,uint32(l0)+8)
o=t+g-2
goto e
c:l=1
n=g-l
if uint32(l)<uint32(n){f=f-4
g=n
goto l
}
goto k
m:if h!= -2147483391{goto c
}
goto d
goto d
}
func Fn32447(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,d,o,e,p,f,g,q,h,r,i,s,j,t,u,k int32
var v,w,l,x,y,z,A,B,b,c,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R int32
var S,T,U,V int64
_,_,_,_,_,_=v,F,H,J,L,O
n= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=n
S= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=S
d=16
Fn32292(m,l0+d,l1+d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=28
Fn32292(m,l0+e,l1+e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=40
base.MemoryCopy(m,l0+f,l1+f,int32(69))
g=112
Fn32716(m,l0+g,l1+g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
T= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+128)=T
U= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+120)=U
h=136
Fn32606(m,l0+h,l1+h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=148
Fn32723(m,l0+i,l1+i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=160
Fn32723(m,l0+j,l1+j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+180)
*_i32(a,uint32(l0)+180)=u
V= *_i64(a,uint32(l1)+172)
*_i64(a,uint32(l0)+172)=V
k=184
v=Fn34405(m,l0+k,l1+k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l= *_i32(a,uint32(l0)+224)
if l!=0{goto c
}
d:A= *_i32(a,uint32(l1)+224)
if A!=0{goto e
}
*_i64(a,uint32(l0)+224)=0
f:b= *_i32(a,uint32(l0)+236)
if b!=0{goto g
}
h:R= *_i32(a,uint32(l1)+236)
*_i32(a,uint32(l0)+236)=R
*_i32(a,uint32(l1)+236)=0
return
a:return
c:x=Fn32446(m,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn33742(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
e: *_i32(a,uint32(l0)+228)= -2147483648
B= *_i32(a,uint32(l1)+224)
*_i32(a,uint32(l0)+224)=B
*_i64(a,uint32(l1)+224)=0
goto f
g:c= *_i32(a,uint32(b)+2388)
if c!=0{goto i
}
b:F=Fn31912(m,b+268)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+4)=25857024
H=Fn35521(m,b+200)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35521(m,b+136)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn35521(m,b+72)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35521(m,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn33742(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto h
i:C= *_i32(a,uint32(c))
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn32463(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,F,G,h,l,n,o,H,i,c,p,e,q,r,s,t int32
var I,J,f,u,g,v,w,x,y,z,b,A,K,L,B,N int32
var C,O,P,D,E,j,Q,R,d int32
k=0
F= *_i32(a,uint32(l0)+52)
Fn33742(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
*_i32(a,uint32(l0)+52)=0
h= *_i32(a,uint32(l1))
if h== -1{d=k
goto a
}
l= *_i32(a,uint32(l0)+4)
if l<=0{goto d
}
n= *(*int32)(unsafe.Add(a,_consts[215]))
o= *_i32(a,uint32(l1)+8)
H= *_i32(a,uint32(l0)+8)
i=H
c=k
p=l
f:e= *_i32(a,uint32(i))
q= *_i32(a,uint32(e)+8)
r=0
if base.B2i32(q<r)&base.B2i32(r<o)!=0{b=c
goto b
}
s=0
if base.B2i32(o<s)&base.B2i32(s<q)!=0{b=c
goto b
}
t= *_i32(a,uint32(e))
if t!=h{b=c
goto b
}
I= *_i32(a,uint32(n+t<<2))
J= *_i32(a,uint32(n+h<<2))
if I!=J{b=c
goto b
}
f= *_i32(a,uint32(e)+4)
u=base.B2i32(uint32(f+51)<4294967288)
g= *_i32(a,uint32(l1)+4)
v=base.B2i32(uint32(g+59)<8)
if u|v!=0{goto g
}
w=c
h:if uint32(f+51)<4294967288{goto i
}
x=f*3+180
j:if uint32(g+59)<8{goto k
}
y=g-30
l:if u&v|base.B2i32(x!=y)!=0{goto m
}
z=w
n:b=z
b:A=p-1
if A!=0{i=i+4
c=b
p=A
goto f
}
if b==0{goto d
}
K= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=K+L
return 0
c:return 0
a:return d
d:B=0
N= *_i32(a,uint32(l2))
if B<N{d=B
goto a
}
C=l0+4
O=Fn32296(m,C,l1)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
D= *_i32(a,uint32(l2))
if O!=0{goto e
}
if 0<D{goto e
}
*_i32(a,uint32(l2))=7
return 0
g:w=e
goto h
i:x=f-30
goto j
k:y=g*3+180
goto l
m:z=c
goto n
e:E=0
if E<D{d=E
goto a
}
j=1
Q= *_i32(a,uint32(C))
if Q<2{d=j
goto a
}
R= *_i32(a,uint32(l0))
if R!=0{d=j
goto a
}
*_i32(a,uint32(l0))=1
d=j
goto a
}
func Fn32769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,b,y,o,z,A,g,h,B,C,i,D,f,p int32
var E,j,k,l,q,n,r,F,G,e,H,I,J,K,L,N int32
var O,P,Q,R,S,c,s,t,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,d int32
var u,al int64
var am float64
_,_,_,_=V,aa,af,aj
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l4))
if 0<y{d=l2
goto b
}
o=0
*_u8(a,uint32(b)+12)=uint8(o)
*_i32(a,uint32(b))=l1
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+24)
if A==6{goto e
}
g=o
f:if g!=0{goto g
}
h:C=0
*_u16(a,uint32(b)+4)=uint16(C)
c=l1
i:u=int64(*_u32(a,uint32(c)+24))
if uint64(u)<6{goto j
}
s=0
k:if s&1==0{goto c
}
t= *_i32(a,uint32(c)+20)
if t==0{goto c
}
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+76)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,t,l2,l3,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=l2
b:m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
l:i=b+4
D= *_i32(a,uint32(h)+104)
f=0
m:p=int32(*_u16(a,uint32(D+12+f)))
*_u16(a,uint32(i+f))=uint16(p)
if p!=0{f=f+2
goto m
}
E=1
*_u8(a,uint32(b)+12)=uint8(E)
j=h+8
*_i32(a,uint32(b))=j
k=i
l=l0+98
n:q=int32(*_u16(a,uint32(l)))
n=int32(*_u16(a,uint32(k)))
if n==0{goto o
}
r=2
if q==n{k=k+r
l=l+r
goto n
}
o:if n-q==0{c=j
goto i
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
e=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(e))
J= *_i32(a,uint32(I)+124)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,e,i,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L)+20)
O=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,j,l2,l3,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=O
goto b
e:g=z
goto f
g:h=Fn15043(m,g,26254212,25836988,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto l
}
goto h
a:return 0
c:X= *_i32(a,uint32(c)+24)
switch X-1{case 0:goto p
case 1:goto q
default:case 4:goto r
}
*_i32(a,uint32(l4))=3
d=l2
goto b
j:s=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(u<<3)%64)))
goto k
r:al= *_i64(a,uint32(c)+8)
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+60)
aj=m.T0[ai].(func(*base.Module,int32,int64,int32,int32,int32)int32)(m,l0,al,l2,l3,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=l2
goto b
q:ac= *_i32(a,uint32(c)+8)
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+48)
af=m.T0[ae].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,ac,l2,l3,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=l2
goto b
p:am= *_f64(a,uint32(c)+8)
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+36)
aa=m.T0[Z].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,l0,am,l2,l3,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=l2
goto b
}
func Fn32770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,b,y,o,z,A,g,h,B,C,i,D,f,p int32
var E,j,k,l,q,n,r,F,G,e,H,I,J,K,L,N int32
var O,P,Q,R,S,c,s,t,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,d int32
var u,al int64
var am float64
_,_,_,_=V,aa,af,aj
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l4))
if 0<y{d=l2
goto b
}
o=0
*_u8(a,uint32(b)+12)=uint8(o)
*_i32(a,uint32(b))=l1
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+24)
if A==6{goto e
}
g=o
f:if g!=0{goto g
}
h:C=0
*_u16(a,uint32(b)+4)=uint16(C)
c=l1
i:u=int64(*_u32(a,uint32(c)+24))
if uint64(u)<6{goto j
}
s=0
k:if s&1==0{goto c
}
t= *_i32(a,uint32(c)+20)
if t==0{goto c
}
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+72)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,t,l2,l3,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=l2
b:m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
l:i=b+4
D= *_i32(a,uint32(h)+104)
f=0
m:p=int32(*_u16(a,uint32(D+12+f)))
*_u16(a,uint32(i+f))=uint16(p)
if p!=0{f=f+2
goto m
}
E=1
*_u8(a,uint32(b)+12)=uint8(E)
j=h+8
*_i32(a,uint32(b))=j
k=i
l=l0+98
n:q=int32(*_u16(a,uint32(l)))
n=int32(*_u16(a,uint32(k)))
if n==0{goto o
}
r=2
if q==n{k=k+r
l=l+r
goto n
}
o:if n-q==0{c=j
goto i
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
e=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(e))
J= *_i32(a,uint32(I)+124)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,e,i,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L)+24)
O=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,j,l2,l3,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=O
goto b
e:g=z
goto f
g:h=Fn15043(m,g,26254212,25836988,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto l
}
goto h
a:return 0
c:X= *_i32(a,uint32(c)+24)
switch X-1{case 0:goto p
case 1:goto q
default:case 4:goto r
}
*_i32(a,uint32(l4))=3
d=l2
goto b
j:s=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(u<<3)%64)))
goto k
r:al= *_i64(a,uint32(c)+8)
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+64)
aj=m.T0[ai].(func(*base.Module,int32,int64,int32,int32,int32)int32)(m,l0,al,l2,l3,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=l2
goto b
q:ac= *_i32(a,uint32(c)+8)
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+52)
af=m.T0[ae].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,ac,l2,l3,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=l2
goto b
p:am= *_f64(a,uint32(c)+8)
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+40)
aa=m.T0[Z].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,l0,am,l2,l3,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=l2
goto b
}
func Fn33199(m*base.Module,l0 int32)int32{a:=m.M
var I,b,c,J,h,K,e,o,p,q,L,r,N,s,i,O int32
var j,t,P,u,Q,R,v,S,w,T,U,V,W,X,Y,d int32
var Z,k,aa,f,x,y,z,ab,A,B,ac,C,l,ad,n,D int32
var ae,E,af,ag,F,ah,g,ai,aj,ak,G,H int32
_,_,_=T,W,ai
I=m.G0
b=I-96
m.G0=b
*_i32(a,uint32(b)+28)=25878934
c=b+32
J=8
*_u16(a,uint32(c)+4)=uint16(J)
*_i32(a,uint32(c))=26254004
h= *_i32(a,uint32(b+28))
if h==0{goto e
}
e=Fn35766(m,h)
a=m.M
o=int32(*_u16(a,uint32(c)+4))
if e<=1023{goto f
}
*_i32(a,uint32(c)+8)=e
p=o| -32
g: *_i32(a,uint32(c)+16)=h
*_u16(a,uint32(c)+4)=uint16(p)
*_i32(a,uint32(c)+12)=e+1
h:q=int32(*_u16(a,uint32(l0)+4))
if q&1!=0{goto i
}
r=int32(*_u16(a,uint32(c)+4))
if r&1!=0{goto c
}
N= *_i32(a,uint32(l0)+8)
s=base.I32_extend16_s(q)
if s<0{goto j
}
i=s>>5
k:O= *_i32(a,uint32(c)+8)
j=base.I32_extend16_s(r)
if j<0{goto l
}
t=j>>5
m:if i!=t{goto c
}
P= *_i32(a,uint32(c)+16)
if j&2!=0{goto n
}
u=P
o:Q= *_i32(a,uint32(l0)+16)
R=int32(*_u16(a,uint32(l0)+4))
if R&2!=0{goto p
}
v=Q
q:S=Fn37983(m,v,u,i<<1)
a=m.M
w=base.B2i32(base.B2i32(S==0)!=0)
r:T=Fn35521(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+16)=V
if w&1==0{goto d
}
H=17
s:m.G0=b+96
return H
e:K=2
*_u16(a,uint32(c)+4)=uint16(K)
goto h
f:p=o&31|e<<5
goto g
d: *_i32(a,uint32(b)+24)=25878728
d=b+32
Z=8
*_u16(a,uint32(d)+4)=uint16(Z)
*_i32(a,uint32(d))=26254004
k= *_i32(a,uint32(b+24))
if k==0{goto t
}
f=Fn35766(m,k)
a=m.M
x=int32(*_u16(a,uint32(d)+4))
if f<=1023{goto u
}
*_i32(a,uint32(d)+8)=f
y=x| -32
v: *_i32(a,uint32(d)+16)=k
*_u16(a,uint32(d)+4)=uint16(y)
*_i32(a,uint32(d)+12)=f+1
w:z=int32(*_u16(a,uint32(l0)+4))
if z&1!=0{goto x
}
A=0
B=int32(*_u16(a,uint32(d)+4))
if B&1!=0{g=A
goto b
}
ac= *_i32(a,uint32(l0)+8)
C=base.I32_extend16_s(z)
if C<0{goto y
}
l=C>>5
z:ad= *_i32(a,uint32(d)+8)
n=base.I32_extend16_s(B)
if n<0{goto A
}
D=n>>5
B:if l!=D{g=A
goto b
}
ae= *_i32(a,uint32(d)+16)
if n&2!=0{goto C
}
E=ae
D:af= *_i32(a,uint32(l0)+16)
ag=int32(*_u16(a,uint32(l0)+4))
if ag&2!=0{goto E
}
F=af
F:ah=Fn37983(m,F,E,l<<1)
a=m.M
g=base.B2i32(base.B2i32(ah==0)!=0)
b:ai=Fn35521(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=ak
if g&1!=0{goto G
}
G= -1
H:H=G
goto s
c:W=Fn35521(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=Y
goto d
i:L=int32(*_u16(a,uint32(c)+4))
w=L
goto r
j:i=N
goto k
l:t=O
goto m
n:u=b+38
goto o
p:v=l0+6
goto q
a:return 0
t:aa=2
*_u16(a,uint32(d)+4)=uint16(aa)
goto w
u:y=x&31|f<<5
goto v
x:ab=int32(*_u16(a,uint32(d)+4))
g=ab
goto b
y:l=ac
goto z
A:D=ad
goto B
C:E=b+38
goto D
E:F=l0+6
goto F
G:G=16
goto H
}
func Fn33435(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var d,s,b,t,u,v,w,x,y,z,A,B,C,g,h,i int32
var j,D,E,F,G,H,I,k,l,J,K,L,N,n,O,o int32
var p,P,Q,R,S,c int32
var q,e,f,T,r float64
d=0
s=m.G0
b=s-32
m.G0=b
t=int32(*_u8(a,uint32(l0)+100))
if t==d{c=d
goto b
}
*_i32(a,uint32(b)+28)=0
Fn35368(m,28248324)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(l0)+116))
if v!=0{goto g
}
Fn33436(m,l0,b+28)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+28)
z= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,z)
a=m.M
if 0<y{c=d
goto b
}
h:A= *_i32(a,uint32(l0)+124)
q= *_f64(a,uint32(A)+8)
if base.F64_lt(l1,q)==0{goto i
}
j:B= *_i32(a,uint32(l0)+124)
Fn33787(m,l3,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:g=l0+132
h=l0+128
i= *_i32(a,uint32(l0)+128)
j= *_i32(a,uint32(l0)+132)
D= *_i32(a,uint32(j)+68)
E= *_i32(a,uint32(j)+72)
F= *_i32(a,uint32(i))
G= *_i32(a,uint32(F)+36)
H=m.T0[G].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,i,l1,D,E,l2,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k= *_i32(a,uint32(l0)+132)
l= *_i32(a,uint32(l0)+128)
J= *_i32(a,uint32(l)+68)
K= *_i32(a,uint32(l)+72)
L= *_i32(a,uint32(k))
N= *_i32(a,uint32(L)+36)
n=m.T0[N].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,k,l1,J,K,l2,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if H!=0{goto k
}
if n!=0{goto l
}
c=0
b:m.G0=b+32
return c
a:return 0
g:w= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,w)
a=m.M
goto h
i:if l2==0{goto c
}
if base.F64_ne(l1,q)!=0{goto c
}
goto j
d:P= *_i32(a,uint32(o))
Fn33788(m,l3,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(p))
Fn33789(m,l3,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=1
goto b
e: *_f64(a,uint32(l3)+8)=r
o=h
p=g
goto d
l:T= *_f64(a,uint32(b)+8)
r=T
goto e
m:if base.F64_gt(e,f)!=0{r=f
goto e
}
c=0
goto b
k:e= *_f64(a,uint32(b)+16)
if n!=0{goto n
}
f: *_f64(a,uint32(l3)+8)=e
o=g
p=h
goto d
n:f= *_f64(a,uint32(b)+8)
if base.F64_lt(e,f)==0{goto m
}
goto f
goto f
}
func Fn33517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,Y,g,Z,z,A,aa,q,B,C,D,r,s,E,ab,F int32
var c,t,ac,G,H,h,e,ad,u,ae,I,i,af,J,v,ag int32
var K,j,w,L,N,ah,k,O,P,Q,l,ai,R,n,aj,S int32
var T,f,o,ak,x,U,al,V,am,b,d,an,ao,W,ap,y int32
var X int32
_=an
p=0
Y=m.G0
g=Y-16
m.G0=g
Z= *_i32(a,uint32(l4))
if p<Z{goto b
}
z=int32(*_u16(a,uint32(l1)+4))
if z&1!=0{goto d
}
A=z&30
e: *_u16(a,uint32(l1)+4)=uint16(A)
aa= *_i32(a,uint32(l0)+8)
q=int32(*_i16(a,uint32(l0)+4))
if q<0{goto f
}
B=q>>5
g:if B<=0{goto b
}
C=6
D=q
r=1
s=p
E=p
h:ab= *_i32(a,uint32(l0)+16)
if D&2!=0{goto i
}
F=ab
j:c=int32(*_u16(a,uint32(F+s)))
if r&1!=0{goto k
}
t=c
l:ac=base.B2i32(c==39)
G=r^1
H=ac&G
if c==39{b=H
d=t
goto a
}
if G&1!=0{b=H
d=t
goto a
}
h=1
e=c&65535
if 127<uint32(e){goto m
}
ad=int32(*_u8(a,uint32(e)+uint32(_consts[217])))
if ad==0{goto n
}
u=0
ae= *_i32(a,uint32(l2)+8)
I=int32(*_i16(a,uint32(l2)+4))
if I<u{goto o
}
i=I>>5
p:af= *_i32(a,uint32(l2)+16)
J=int32(*_u16(a,uint32(l2)+4))
if J&2!=0{goto q
}
v=af
r:ag= *_i32(a,uint32(l2)+8)
K=base.I32_extend16_s(J)
if K<0{goto s
}
j=K>>5
t:if u<j{goto u
}
w=j
v:L=v+w<<1
N=0
ah=m.G0
k=ah-16
m.G0=k
*_u16(a,uint32(k)+14)=uint16(e)
O=j-w
if i<O{goto w
}
P=O
x:Q=0
if Q<=i{goto y
}
l=Q
z:if l<=0{f=N
goto c
}
if e&63488==55296{goto A
}
R=l<<1
n=L
B:aj=int32(*_u16(a,uint32(n)))
if e==aj{goto C
}
S=2
T=R-S
if T!=0{R=T
n=n+S
goto B
}
f=N
c:m.G0=k+16
if f!=0{goto D
}
o= -1
E:if o== -1{goto F
}
ak= *_i32(a,uint32(l3)+8)
x=int32(*_i16(a,uint32(l3)+4))
if x<0{goto G
}
U=x>>5
H:if uint32(U)<=uint32(o){b=h
d=65535
goto a
}
al= *_i32(a,uint32(l3)+16)
if x&2!=0{goto I
}
V=al
J:am=int32(*_u16(a,uint32(o<<1+V)))
b=h
d=am
a: *_u16(a,uint32(g)+14)=uint16(d)
an=Fn35502(m,l1,g+14,0,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto K
}
W=E+1
ap= *_i32(a,uint32(l0)+8)
y=int32(*_i16(a,uint32(l0)+4))
if y<0{goto L
}
X=y>>5
M:if W<X{D=y
r=b
s=s+2
E=W
goto h
}
if b!=0{goto b
}
F: *_i32(a,uint32(l4))=3
b:m.G0=g+16
return
d:A=2
goto e
f:B=aa
goto g
i:F=l0+C
goto j
k:t=39
goto l
m:b=h
d=c
goto a
n:b=h
d=c
goto a
o:i=ae
goto p
q:v=l2+6
goto r
s:j=ag
goto t
u:w=u
goto v
w:P=i
goto x
y:l=P
goto z
A:ai=Fn35764(m,L,l,k+14,1)
a=m.M
f=ai
goto c
C:f=n
goto c
D:o=(f-v)>>1
goto E
G:U=ak
goto H
I:V=l3+C
goto J
K:return
L:X=ap
goto M
}
func Fn33954(m*base.Module,l0 int32)int32{a:=m.M
var l,e,h,c,d,f,i,n,z,o,p,A,q,j,B,r int32
var s,t,u,v,w,g,C,x,b,y,D,k int32
l=0
e= *_i32(a,uint32(l0)+376)
h= *_i32(a,uint32(l0)+380)
c=int32(*_u8(a,uint32(e+h)))
if uint32(c)<204{k=l
goto b
}
if c!=234{goto c
}
d:d=65533
f=h+1
i= *_i32(a,uint32(l0)+384)
if f==i{b=d
goto a
}
if 224<=uint32(c){goto e
}
w=f
g=c&31
f:C=int32(*_u8(a,uint32(w+e)))
x=C^ -128
if 63<uint32(x&255){b=d
goto a
}
if 1023<uint32(g){goto g
}
if uint32(g)<12{goto h
}
b=x&255|g<<6
a:y=int32(*_u8(a,uint32(int32(uint32(b)>>5))+uint32(_consts[218])))
if y==0{goto i
}
D= *_i32(a,uint32(y<<2)+uint32(_consts[219]))
k=int32(uint32(D)>>(uint(b)%32))&1
b:return k
c:if uint32((c+28)&255)<10{k=l
goto b
}
goto d
e:if uint32(c)<=239{goto j
}
if 244<uint32(c){b=d
goto a
}
p=int32(*_u8(a,uint32(f+e)))
A=int32(*_i8(a,uint32(int32(uint32(p)>>4))+uint32(_consts[220])))
q=c-240
if int32(uint32(A)>>(uint(q)%32))&1==0{b=d
goto a
}
j=h+2
if j==i{b=d
goto a
}
B=int32(*_u8(a,uint32(j+e)))
r=B^ -128
if 63<uint32(r&255){b=d
goto a
}
s=r
t=j
u=p&63|q<<6
k:v=t+1
if v==i{b=d
goto a
}
w=v
g=s&255|u<<6
goto f
j:n=c&15
z=int32(*_u8(a,uint32(n)+uint32(_consts[221])))
o=int32(*_u8(a,uint32(f+e)))
if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1==0{b=d
goto a
}
s=o&63
t=f
u=n
goto k
g:b=int32(uint32(g)>>4)+55232
goto a
h:return 0
i:return 0
}
func Fn34333(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,b,r,f,s,t,u,g,v,w,c,x,h,y,z int32
var A,i,B,j,C,d,D,k,E,F,G,e,H int32
var l,n,o int64
p=Fn37990(m,l0,9113263)
a=m.M
if p==0{goto d
}
v=Fn37990(m,l0,8868398)
a=m.M
if v==0{goto e
}
B=Fn37990(m,l0,8868366)
a=m.M
if B!=0{goto f
}
j=0
C= *_i32(a,uint32(l1))
if j<C{e=j
goto c
}
d=Fn34278(m,64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==0{goto g
}
o=0
*_i64(a,uint32(d)+44)=o
k=0
*_i32(a,uint32(d)+32)=k
*_i32(a,uint32(d)+52)=k
*_i64(a,uint32(d)+56)=o
*_i32(a,uint32(d))=25896260
Fn34332(m,d,8868366,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn34494(m,d,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=F
c: *(*int32)(unsafe.Add(a,_consts[223]))=e
b:Fn34999(m,14,22305)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
f:base.Wasm_trap_unreachable()
for{}
d:q= *_i32(a,uint32(l1))
if q<=0{goto h
}
g=0
i: *(*int32)(unsafe.Add(a,_consts[222]))=g
goto b
h:b=Fn34278(m,64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto j
}
l=0
*_i64(a,uint32(b)+44)=l
f=0
*_i32(a,uint32(b)+32)=f
*_i32(a,uint32(b)+52)=f
*_i64(a,uint32(b)+56)=l
*_i32(a,uint32(b))=25896260
Fn34332(m,b,9113263,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn34494(m,b,l1)
a=m.M
u=m.ExcPending
if u==0{g=t
goto i
}
a:return
j: *_i32(a,uint32(l1))=7
*(*int32)(unsafe.Add(a,_consts[222]))=0
goto b
e:w= *_i32(a,uint32(l1))
if w<=0{goto k
}
i=0
l: *(*int32)(unsafe.Add(a,_consts[224]))=i
goto b
k:c=Fn34278(m,64)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto m
}
n=0
*_i64(a,uint32(c)+44)=n
h=0
*_i32(a,uint32(c)+32)=h
*_i32(a,uint32(c)+52)=h
*_i64(a,uint32(c)+56)=n
*_i32(a,uint32(c))=25896260
Fn34332(m,c,8868398,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34494(m,c,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=z
goto l
m: *_i32(a,uint32(l1))=7
*(*int32)(unsafe.Add(a,_consts[224]))=0
goto b
g: *_i32(a,uint32(l1))=7
e=0
goto c
}
func Fn34732(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,l,E,F,G,r,s,t,d,u,n,H,I,J,b,K int32
var e,f,v,o,L,N,O,c,P,Q,R,S,T,U,w,V int32
var x,W,y,g,h,z,X,Y,i,Z,aa,j,A,ab,ac,B int32
var C,ad,p,ae,k,q int32
D= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(D)+4)
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+112)
G= *_i32(a,uint32(F)+24)
r=G+3
s= *_i32(a,uint32(l1))
t=l-1
if s<t{goto g
}
h:q=0
b:return q
g:d=s
i:u= *_i32(a,uint32(l0)+12)
n=0
if d<n{b=n
goto c
}
H= *_i32(a,uint32(u)+4)
if H<=d{b=n
goto c
}
I= *_i32(a,uint32(u)+12)
J= *_i32(a,uint32(I+d<<2))
b=J
c:K= *_i32(a,uint32(l1))
e=K+1
*_i32(a,uint32(l1)+4)=e
if e<l{goto j
}
k=e
k: *_i32(a,uint32(l1))=k
if k<t{d=k
goto i
}
goto h
j:f=e
l:v= *_i32(a,uint32(l0)+12)
o=0
if f<o{c=o
goto d
}
L= *_i32(a,uint32(v)+4)
if L<=f{c=o
goto d
}
N= *_i32(a,uint32(v)+12)
O= *_i32(a,uint32(N+f<<2))
c=O
d:P= *_i32(a,uint32(b)+4)
Q= *_i32(a,uint32(c)+4)
if P!=Q{goto a
}
R= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(c)+8)
if R!=S{goto a
}
T= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(c)+16)
if T!=U{goto a
}
if r<=0{q=1
goto b
}
w= *_i32(a,uint32(c)+24)
V= *_i32(a,uint32(w)+4)
x= *_i32(a,uint32(b)+24)
W= *_i32(a,uint32(x)+4)
y=0
g=y
h=y
m:z=0
if g<W{goto n
}
i=z
o:if g<V{goto p
}
j=z
q:if i==j{goto e
}
A= *_i32(a,uint32(l1))
if A!=i{goto r
}
f:if j==A{goto e
}
ac= *_i32(a,uint32(l1)+4)
if j!=ac{goto a
}
e:B=1
C=g+B
if r!=C{g=C
h=h+4
goto m
}
q=B
goto b
s:ae= *_i32(a,uint32(l1))
k=ae+1
goto k
a:ad= *_i32(a,uint32(l1)+4)
p=ad+1
*_i32(a,uint32(l1)+4)=p
if p<l{f=p
goto l
}
goto s
n:X= *_i32(a,uint32(x)+16)
Y= *_i32(a,uint32(X+h))
i=Y
goto o
p:Z= *_i32(a,uint32(w)+16)
aa= *_i32(a,uint32(Z+h))
j=aa
goto q
r:ab= *_i32(a,uint32(l1)+4)
if i!=ab{goto a
}
goto f
goto f
}
func Fn34733(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,K,j,v,d,w,k,L,N,O,b,P,e,f,x,l int32
var Q,R,S,c,T,n,o,y,U,z,A,B,V,C,g,p int32
var q,W,D,X,E,r,s,F,G,H,t,I,J,h,i int32
u= *_i32(a,uint32(l1))
K= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(K)+4)
v=j-1
if v<=u{i=0
goto a
}
d=u
f:w= *_i32(a,uint32(l0)+16)
k=0
if d<k{b=k
goto c
}
L= *_i32(a,uint32(w)+4)
if L<=d{b=k
goto c
}
N= *_i32(a,uint32(w)+12)
O= *_i32(a,uint32(N+d<<2))
b=O
c:P= *_i32(a,uint32(l1))
e=P+1
*_i32(a,uint32(l1)+4)=e
if j<=e{h=e
goto g
}
f=e
h:x= *_i32(a,uint32(l0)+16)
l=0
if f<l{c=l
goto d
}
Q= *_i32(a,uint32(x)+4)
if Q<=f{c=l
goto d
}
R= *_i32(a,uint32(x)+12)
S= *_i32(a,uint32(R+f<<2))
c=S
d:T= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<0{goto i
}
o=n>>5
j:if o<=0{i=1
goto a
}
y=0
U= *_i32(a,uint32(c)+8)
z=int32(*_u16(a,uint32(c)+4))
A=base.I32_extend16_s(z)
if A<y{goto k
}
B=A>>5
l:V= *_i32(a,uint32(b)+16)
if n&2!=0{goto m
}
C=V
n:g=y
p=0
o:q=int32(*_u16(a,uint32(g+C)))
if uint32(p)<uint32(B){goto p
}
E=65535
q:r=E&65535
if q==r{goto b
}
s= *_i32(a,uint32(l1))
if q!=s{goto r
}
e:if r==s{goto b
}
G= *_i32(a,uint32(l1)+4)
if G==r{goto b
}
H=G
s:t=H+1
*_i32(a,uint32(l1)+4)=t
if t<j{f=t
goto h
}
h=s+1
g: *_i32(a,uint32(l1))=h
if h<v{d=h
goto f
}
i=0
a:return i
t:i=I
goto a
i:o=T
goto j
k:B=U
goto l
m:C=b+6
goto n
b:I=1
J=p+I
if o!=J{g=g+2
p=J
goto o
}
goto t
p:W= *_i32(a,uint32(c)+16)
if z&2!=0{goto u
}
D=W
v:X=int32(*_u16(a,uint32(D+g)))
E=X
goto q
u:D=c+6
goto v
r:F= *_i32(a,uint32(l1)+4)
if q!=F{H=F
goto s
}
goto e
goto e
}
func Fn34734(m*base.Module,l0 int32)int32{a:=m.M
var P,aC,d,b,aD,C,aE,aF,Q,R,S,T,aG,i,aH,j int32
var U,aI,k,aJ,aK,aL,aM,aN,aO,V,aP,W,aQ,X,l,n int32
var Y,aR,aS,o,aT,aU,p,Z,aV,aW,aa,ab,aX,D,aY,q int32
var E,ac,r,ad,aZ,ae,f,a0,a1,a2,e,a3,a4,F,a5,a6 int32
var a7,G,a8,a9,ba,H,bb,bc,bd,be,bf,af,bg,bh,bi,ag int32
var h,ah,I,bj,bk,bl,J,ai,g,K,s,bm,bn,bo,t,aj int32
var bp,bq,ak,al,am,an,c,br,L,bs,bt,ao,ap,aq,ar,bu int32
var u,bv,v,as,bw,w,bx,by,bz,bA,bB,bC,at,bD,au,bE int32
var av,x,y,aw,bF,bG,z,bH,bI,A,ax,bJ,bK,ay,az,bL int32
var N,bM,B,O,aA int32
var aB int64
P=0
aC=m.G0
d=aC-32
m.G0=d
*_i64(a,uint32(d)+24)=3
b=d+24
aD= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(aD)+4)
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE)+112)
Q=Fn34717(m,aF)
a=m.M
R= *_i32(a,uint32(b))
S=C-1
if R<S{goto l
}
m:E=0
d:if E!=0{goto n
}
aA=P
o:m.G0=d+32
return aA
l:T=R
p:aG= *_i32(a,uint32(l0)+12)
i=Fn35883(m,aG,T)
a=m.M
aH= *_i32(a,uint32(b))
j=aH+1
*_i32(a,uint32(b)+4)=j
if j<C{goto q
}
q=j
r: *_i32(a,uint32(b))=q
if q<S{T=q
goto p
}
goto m
q:U=j
s:aI= *_i32(a,uint32(l0)+12)
k=Fn35883(m,aI,U)
a=m.M
aJ= *_i32(a,uint32(i)+4)
aK= *_i32(a,uint32(k)+4)
if aJ!=aK{goto a
}
aL= *_i32(a,uint32(i)+8)
aM= *_i32(a,uint32(k)+8)
if aL!=aM{goto a
}
aN= *_i32(a,uint32(i)+16)
aO= *_i32(a,uint32(k)+16)
if aN!=aO{goto a
}
if Q<=0{E=1
goto d
}
V= *_i32(a,uint32(k)+24)
aP= *_i32(a,uint32(V)+4)
W= *_i32(a,uint32(i)+24)
aQ= *_i32(a,uint32(W)+4)
X=0
l=X
n=X
t:Y=0
if l<aQ{goto u
}
o=Y
v:if l<aP{goto w
}
p=Y
x:if o==p{goto e
}
Z= *_i32(a,uint32(b))
if Z!=o{goto y
}
z:if p==Z{goto e
}
aW= *_i32(a,uint32(b)+4)
if p!=aW{goto a
}
e:aa=1
ab=l+aa
if Q!=ab{l=ab
n=n+4
goto t
}
E=aa
goto d
A:aY= *_i32(a,uint32(b))
q=aY+1
goto r
a:aX= *_i32(a,uint32(b)+4)
D=aX+1
*_i32(a,uint32(b)+4)=D
if D<C{U=D
goto s
}
goto A
u:aR= *_i32(a,uint32(W)+16)
aS= *_i32(a,uint32(aR+n))
o=aS
goto v
w:aT= *_i32(a,uint32(V)+16)
aU= *_i32(a,uint32(aT+n))
p=aU
goto x
y:aV= *_i32(a,uint32(b)+4)
if o!=aV{goto a
}
goto z
n:ac=P
B:aB= *_i64(a,uint32(d)+24)
*_i64(a,uint32(d)+16)=aB
*_i64(a,uint32(d)+8)=aB
r=0
ad=d+8
aZ= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(ad)+4)
if f<r{e=r
goto f
}
a0= *_i32(a,uint32(ae)+4)
if a0<=f{e=r
goto f
}
a1= *_i32(a,uint32(ae)+12)
a2= *_i32(a,uint32(a1+f<<2))
e=a2
f:a3= *_i32(a,uint32(l0)+12)
Fn35884(m,a3,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if e!=0{goto C
}
D:bf= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(bf)+4)
bg= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(bg)+112)
bi= *_i32(a,uint32(bh)+24)
ag=bi+3
if 0<af{goto E
}
F:am=1
an=ac+am
c=d+24
br= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(br)+4)
bs= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(bs)+112)
ao=Fn34717(m,bt)
a=m.M
ap= *_i32(a,uint32(c))
aq=L-am
if ap<aq{goto G
}
H:O=0
g:if O!=0{ac=an
goto B
}
aA=an
goto o
b:return 0
C:F= *_i32(a,uint32(e)+20)
if F!=0{goto I
}
J:G= *_i32(a,uint32(e)+24)
if G!=0{goto K
}
L:H= *_i32(a,uint32(e)+12)
if H!=0{goto M
}
N:Fn33742(m,e)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
goto D
I:a5= *_i32(a,uint32(F))
a6= *_i32(a,uint32(a5)+4)
m.T0[a6].(func(*base.Module,int32))(m,F)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
goto J
K:a8= *_i32(a,uint32(G))
a9= *_i32(a,uint32(a8)+4)
m.T0[a9].(func(*base.Module,int32))(m,G)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
goto L
M:bb= *_i32(a,uint32(H))
bc= *_i32(a,uint32(bb)+4)
m.T0[bc].(func(*base.Module,int32))(m,H)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
goto N
E:h=r
O:ah= *_i32(a,uint32(l0)+12)
I=0
if h<I{J=I
goto h
}
bj= *_i32(a,uint32(ah)+4)
if bj<=h{J=I
goto h
}
bk= *_i32(a,uint32(ah)+12)
bl= *_i32(a,uint32(bk+h<<2))
J=bl
h:if base.B2i32(ag<=0)==0{goto P
}
Q:al=h+1
if al!=af{h=al
goto O
}
goto F
P:ai=0
g=ai
K=ai
R:s= *_i32(a,uint32(J)+24)
bm= *_i32(a,uint32(s)+4)
if g<bm{goto S
}
t=0
T:if t==f{goto U
}
aj=t-base.B2i32(f<t)
V:if g<0{goto i
}
bp= *_i32(a,uint32(s)+4)
if bp<=g{goto i
}
bq= *_i32(a,uint32(s)+16)
*_i32(a,uint32(bq+g<<2))=aj
i:ak=g+1
if ag!=ak{g=ak
K=K+4
goto R
}
goto Q
S:bn= *_i32(a,uint32(s)+16)
bo= *_i32(a,uint32(bn+K))
t=bo
goto T
U:aj=aZ
goto V
G:ar=ap
W:bu= *_i32(a,uint32(l0)+12)
u=Fn35883(m,bu,ar)
a=m.M
bv= *_i32(a,uint32(c))
v=bv+1
*_i32(a,uint32(c)+4)=v
if v<L{goto X
}
B=v
Y: *_i32(a,uint32(c))=B
if B<aq{ar=B
goto W
}
goto H
X:as=v
Z:bw= *_i32(a,uint32(l0)+12)
w=Fn35883(m,bw,as)
a=m.M
bx= *_i32(a,uint32(u)+4)
by= *_i32(a,uint32(w)+4)
if bx!=by{goto c
}
bz= *_i32(a,uint32(u)+8)
bA= *_i32(a,uint32(w)+8)
if bz!=bA{goto c
}
bB= *_i32(a,uint32(u)+16)
bC= *_i32(a,uint32(w)+16)
if bB!=bC{goto c
}
if ao<=0{O=1
goto g
}
at= *_i32(a,uint32(w)+24)
bD= *_i32(a,uint32(at)+4)
au= *_i32(a,uint32(u)+24)
bE= *_i32(a,uint32(au)+4)
av=0
x=av
y=av
aa:aw=0
if x<bE{goto ab
}
z=aw
ac:if x<bD{goto ad
}
A=aw
ae:if z==A{goto j
}
ax= *_i32(a,uint32(c))
if ax!=z{goto af
}
k:if A==ax{goto j
}
bK= *_i32(a,uint32(c)+4)
if A!=bK{goto c
}
j:ay=1
az=x+ay
if ao!=az{x=az
y=y+4
goto aa
}
O=ay
goto g
ag:bM= *_i32(a,uint32(c))
B=bM+1
goto Y
c:bL= *_i32(a,uint32(c)+4)
N=bL+1
*_i32(a,uint32(c)+4)=N
if N<L{as=N
goto Z
}
goto ag
ab:bF= *_i32(a,uint32(au)+16)
bG= *_i32(a,uint32(bF+y))
z=bG
goto ac
ad:bH= *_i32(a,uint32(at)+16)
bI= *_i32(a,uint32(bH+y))
A=bI
goto ae
af:bJ= *_i32(a,uint32(c)+4)
if z!=bJ{goto c
}
goto k
goto k
}
func Fn34876(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,o,g,B,C,c,h,i,D,p,d,q,r,E,s,j int32
var F,G,e,k,l,H,t,f,u,v,I,w,n,x,J,K int32
var y,z,A,L int32
b=0
*_i32(a,uint32(l1)+500)=b
*_i32(a,uint32(l1)+492)=b
*_i32(a,uint32(l1))=l0
o=int32(*_u8(a,uint32(l0)+94))
if o!=0{goto c
}
d:C=int32(*_u8(a,uint32(l0)+93))
s=C
e: *_u8(a,uint32(l1)+504)=uint8(s)
if o!=0{goto f
}
g:G=int32(*_u8(a,uint32(l0)+93))
w=G
h: *_i32(a,uint32(l1)+496)=0
n=w&1
*_i32(a,uint32(l1)+508)=n
*_u8(a,uint32(l1)+505)=uint8(n)
*_u8(a,uint32(l1)+506)=uint8(n)
x= *_i32(a,uint32(l0)+52)
if x!=0{goto i
}
y=l1+4
z=20
j: *_i32(a,uint32(l1)+488)=z
*_i32(a,uint32(l1)+484)=y
A= *_i32(a,uint32(l0)+84)
L=base.B2i32(A==1)|base.B2i32(A==6)
*_u8(a,uint32(l1)+2528)=uint8(L)
return
k:c= *_i32(a,uint32(l0)+132)
if c<=0{goto l
}
h=g
i=b
m:D= *_i32(a,uint32(h))
if 0<D{d=i
goto a
}
p=i+1
if c!=p{h=h+8
i=p
goto m
}
d=c
a:q=c-1
if d<q{goto n
}
r=q
o:E= *_i32(a,uint32(g+r<<3)+4)
s=E
goto e
c:g= *_i32(a,uint32(l0)+136)
B= *_i32(a,uint32(g))
if B<=0{goto k
}
goto d
l:d=b
goto a
n:r=d
goto o
p:e= *_i32(a,uint32(l0)+132)
if e<=0{goto q
}
k=j
l=0
r:H= *_i32(a,uint32(k))
if 0<H{f=l
goto b
}
t=l+1
if e!=t{k=k+8
l=t
goto r
}
f=e
b:u=e-1
if f<u{goto s
}
v=u
t:I= *_i32(a,uint32(j+v<<3)+4)
w=I
goto h
f:j= *_i32(a,uint32(l0)+136)
F= *_i32(a,uint32(j))
if F<=0{goto p
}
goto g
q:f=0
goto b
s:v=f
goto t
i:J= *_i32(a,uint32(l0)+28)
K=base.I32_div_u_s(J,int32(24))
y=x
z=K
goto j
}
func Fn34903(m*base.Module,l0 int32)int32{a:=m.M
var n,h,o,p,q,c,d,e,i,b,j,r,s,t,u,k int32
var v,w,f,l,g int32
if uint32(l0)<=55295{goto d
}
if uint32(l0)<=65535{goto e
}
if 1114111<uint32(l0){c=3596
goto a
}
if 919551<uint32(l0){c=13540
goto a
}
p=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[226])))
q=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+p<<1)+uint32(_consts[225])))
c=l0&31+q<<2
a:d=int32(*_u16(a,uint32(c<<1)+uint32(_consts[225])))
if d&8==0{goto f
}
e=int32(uint32(d)>>3)&8190
i=e+26021906
b=int32(*_u16(a,uint32(e)+uint32(_consts[227])))
if d&2==0{goto b
}
if b&16==0{goto b
}
j=int32(*_u8(a,uint32(b&15)+uint32(_consts[228])))
if b&256!=0{goto g
}
r=int32(*_u16(a,uint32(i+j<<1)))
f=r
h:if b&1024!=0{goto i
}
l=f
j:g=l+l0
c:return g
d:n=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[225])))
c=l0&31+n<<2
goto a
e:if uint32(l0)<56320{goto k
}
h=0
l:o=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[225])))
c=l0&31+o<<2
goto a
k:h=640
goto l
f:if d&2==0{g=l0
goto c
}
return l0+base.I32_extend16_s(d)>>7
g:k=i+j<<2
v=int32(*_u16(a,uint32(k)))
w=int32(*_u16(a,uint32(k)+2))
f=v<<16|w
goto h
b:if b&1==0{g=l0
goto c
}
if b&256!=0{t=int32(*_u16(a,uint32(e)+uint32(_consts[229])))
u=int32(*_u16(a,uint32(e)+uint32(_consts[230])))
return t<<16|u
}
s=int32(*_u16(a,uint32(e)+uint32(_consts[229])))
return s
i:l=0-f
goto j
}
func Fn34944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,c,w,x,b,y,z,d,i,e,A,j,k,B,l,C int32
var n,D,f,E,o,g,F,p,q,r,G,H,s,I,t,u int32
var J,K,L,N,h int32
_,_=G,J
v=m.G0
c=v-16
m.G0=c
w= *_i32(a,uint32(l3))
if 0<w{goto a
}
x= *_i32(a,uint32(l0)+92)
if 0<x{h=30
goto c
}
b= *_i32(a,uint32(l0)+80)
y= *_i32(a,uint32(l0)+76)
if b!=y{goto e
}
if b!=0{goto f
}
d=1024
g:if 536870911<uint32(d){goto h
}
i=d<<3
i:e=Fn34278(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if e==0{goto j
}
j= *_i32(a,uint32(l0)+80)
if j<=0{goto d
}
k=j<<3
if k==0{goto d
}
B= *_i32(a,uint32(l0)+72)
base.MemoryCopy(m,e,B,k)
d:l= *_i32(a,uint32(l0)+72)
if l!=0{goto k
}
l: *_i32(a,uint32(l0)+76)=d
*_i32(a,uint32(l0)+72)=e
n= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=n+1
D= *_i32(a,uint32(l3))
if 0<D{goto a
}
f=e+n<<3
m:E= *_i32(a,uint32(l1)+8)
o=int32(*_i16(a,uint32(l1)+4))
if o<0{goto n
}
g=o>>5
o:if 65535<g{h=8
goto c
}
F= *_i32(a,uint32(l0)+16)
p=int32(*_i16(a,uint32(l0)+12))
if p<0{goto p
}
q=p>>5
q: *_i32(a,uint32(f))=q
*_u16(a,uint32(c)+14)=uint16(g)
r=l0+8
G=Fn35502(m,r,c+14,0,1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(f)+4)=l2
s=0
I= *_i32(a,uint32(l1)+8)
t=int32(*_i16(a,uint32(l1)+4))
if t<s{goto r
}
u=t>>5
s:J=Fn35560(m,r,l1,s,u)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l3))
if 0<L{goto a
}
N=int32(*_u8(a,uint32(l0)+12))
if N&1==0{goto a
}
j:h=7
c: *_i32(a,uint32(l3))=h
a:m.G0=c+16
return
e: *_i32(a,uint32(l0)+80)=b+1
z= *_i32(a,uint32(l0)+72)
f=z+b<<3
goto m
f:d=b<<2
goto g
h:i= -1
goto i
b:return
k:Fn33742(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto l
n:g=E
goto o
p:q=F
goto q
r:u=I
goto s
}
func Fn35007(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,n,b,f,e,o,p,q,g,d,r,s,t,h,c int32
var u,i,v,j,w int32
var x,y,z,A,B,C int64
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
b=n-32
m.G0=b
if l0==0{goto b
}
if l2==0{goto a
}
if uint32(l1)<=1{goto f
}
g:g= *_i32(a,uint32(l0))
if g==22693{goto a
}
A= *(*int64)(unsafe.Add(a,_consts[231]))
*_i64(a,uint32(b))=A
d=0
*_i32(a,uint32(b)+28)=d
r= *(*int32)(unsafe.Add(a,_consts[232]))
*_i32(a,uint32(b)+24)=r
B= *(*int64)(unsafe.Add(a,_consts[233]))
*_i64(a,uint32(b)+16)=B
C= *(*int64)(unsafe.Add(a,_consts[234]))
*_i64(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=l0
s= *_i32(a,uint32(l0)+12)
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,s,b,d,d,d,3,b+28)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
a:h= *_i32(a,uint32(l0)+24)
if uint32(l1)<=1{goto h
}
d:i=0
*_u8(a,uint32(l0)+253)=uint8(i)
*_i32(a,uint32(l0)+180)= -1
*_u16(a,uint32(l0)+63)=uint16(i)
*_i64(a,uint32(l0)+52)=0
i:v= *_i32(a,uint32(h)+20)
j= *_i32(a,uint32(v)+20)
if j==0{goto b
}
m.T0[j].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
b:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
f:f= *_i32(a,uint32(l0)+4)
if f!=22692{goto j
}
k:if l1==1{goto a
}
goto g
j:x= *(*int64)(unsafe.Add(a,_consts[235]))
*_i64(a,uint32(b))=x
e=0
*_i32(a,uint32(b)+28)=e
o= *(*int32)(unsafe.Add(a,_consts[236]))
*_i32(a,uint32(b)+24)=o
y= *(*int64)(unsafe.Add(a,_consts[237]))
*_i64(a,uint32(b)+16)=y
z= *(*int64)(unsafe.Add(a,_consts[238]))
*_i64(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=l0
p= *_i32(a,uint32(l0)+16)
m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,p,b,e,e,3,b+28)
a=m.M
q=m.ExcPending
if q==0{goto k
}
c:return
h:c=0
*_i32(a,uint32(l0)+48)=c
*_u8(a,uint32(l0)+65)=uint8(c)
*_u8(a,uint32(l0)+36)=uint8(c)
*_u8(a,uint32(l0)+254)=uint8(c)
*_u8(a,uint32(l0)+62)=uint8(c)
u= *_i32(a,uint32(h)+24)
*_i32(a,uint32(l0)+44)=u
if l1==1{goto i
}
goto d
goto d
}
func Fn35036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,o,p,c,q,r,s,f,t,u,v,w int32
var g,d,x,y,e,z,h,A,B,C,D,E,F,i int32
var G,H,I int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-512
m.G0=b
n= *(*int32)(unsafe.Add(a,_consts[239]))
*_i32(a,uint32(b)+24)=n
G= *(*int64)(unsafe.Add(a,_consts[240]))
*_i64(a,uint32(b)+16)=G
H= *(*int64)(unsafe.Add(a,_consts[241]))
*_i64(a,uint32(b)+8)=H
I= *(*int64)(unsafe.Add(a,_consts[242]))
*_i64(a,uint32(b))=I
o= *_i32(a,uint32(l1))
if o<=0{goto d
}
i=0
e:m.G0=b+512
return i
c:base.Wasm_trap_unreachable()
for{}
d:p=1
*_u8(a,uint32(b)+8)=uint8(p)
c=Fn35033(m,l0,b+28,b,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
if 0<r{goto f
}
f=0
base.MemoryFill(m,b+252,f,int32(260))
*_i32(a,uint32(b)+276)=c
t=1
*_u8(a,uint32(b)+285)=uint8(t)
u= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+280)=u
v=int32(*_u8(a,uint32(b)+8))
if v==f{goto g
}
h:z= *_i32(a,uint32(c)+20)
h= *_i32(a,uint32(z)+12)
if h==0{goto b
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,b+252,b,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1))
if B<=0{goto b
}
C=int32(*_u8(a,uint32(b)+8))
if C!=0{goto b
}
Fn35002(m,b+252)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:Fn35031(m,c)
a=m.M
E=m.ExcPending
if E==0{F= *_i32(a,uint32(l1))
i=base.B2i32(F<=0)
goto e
}
a:return 0
f:Fn35031(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g: *_i32(a,uint32(b)+256)=22692
*_i32(a,uint32(b)+432)= -1
*_i32(a,uint32(b)+252)=22693
w= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+296)=w
g=b+360
*_i32(a,uint32(b)+272)=g
d= *_i32(a,uint32(c)+12)
x=int32(*_u8(a,uint32(d)+71))
*_u8(a,uint32(b)+312)=uint8(x)
y=int32(*_u8(a,uint32(d)+80))
*_u8(a,uint32(b)+318)=uint8(y)
e=int32(*_i8(a,uint32(d)+76))
*_u8(a,uint32(b)+313)=uint8(e)
if e!=0{goto i
}
j: *_i32(a,uint32(b)+508)=1
goto h
i:base.MemoryCopy(m,g,d+72,e)
goto j
}
func Fn35435(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,o,p,q,d,r,s,c,t,u,v,w int32
var x,y,e,z,A,B,C,f,D,g,E,F,G,H,I,J int32
var K,L,N,O,h,P,i,Q,R int32
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+48)
if n|o!=0{goto b
}
p=int32(*_u8(a,uint32(l0)+20))
if p&1!=0{goto b
}
*_i32(a,uint32(b)+12)=0
q= *_i32(a,uint32(l0)+44)
if q!=0{goto c
}
d=Fn34278(m,24)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto g
}
c=Fn35871(m,d,20621,20638,1,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+44)=c
u= *_i32(a,uint32(b)+12)
if u<=0{goto c
}
v= *_i32(a,uint32(c))
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
Fn35412(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
f:base.Wasm_trap_unreachable()
for{}
c:e=Fn34278(m,64)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{goto h
}
G=Fn35514(m,e,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+44)
Fn35890(m,I,G,22882,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+12)
if K<=0{goto b
}
L= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(l0)+48)
if L|N!=0{goto d
}
O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(O))=1114112
*_i32(a,uint32(l0)+16)=1
h= *_i32(a,uint32(l0)+36)
if h!=0{goto i
}
j:i= *_i32(a,uint32(l0)+44)
if i==0{goto d
}
Fn35875(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:R=1
*_u8(a,uint32(l0)+20)=uint8(R)
goto b
a:return
g: *_i32(a,uint32(l0)+44)=0
*_i32(a,uint32(b)+12)=7
Fn35412(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(l0)+48)
if A|B!=0{goto e
}
C= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(C))=1114112
*_i32(a,uint32(l0)+16)=1
f= *_i32(a,uint32(l0)+36)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+44)
if g==0{goto e
}
Fn35875(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e:F=1
*_u8(a,uint32(l0)+20)=uint8(F)
goto b
k:Fn34280(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto l
i:Fn34280(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto j
}
func Fn35468(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,N,d,r,s,O,P,Q,f,t,R,S,u,T,U,v int32
var V,g,w,b,n,W,X,x,Y,y,e,Z,aa,z,h,o int32
var ab,ac,A,ad,B,i,p,C,ae,af,ag,q,D,E,F,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,G,ar,j,H,as,at,I int32
var au,av,J,aw,k,K,c,ax,ay,L int32
_,_=af,ai
l=0
N= *_i32(a,uint32(l1))
if N<=l{goto h
}
L=0
i:return L
h:if uint32(l0-4096)<=26{goto j
}
j=0
if l0<j{k=j
goto d
}
if uint32(l0)<=75{goto k
}
if uint32(l0)<4096{k=j
goto d
}
if uint32(l0)<=4122{goto l
}
if uint32(l0)<=16383{goto m
}
if 16397<uint32(l0){goto n
}
J=l0-16384
if 13<=uint32(J){k=j
goto d
}
aw=int32(*_u8(a,uint32(J)+uint32(_consts[243])))
k=aw
d:c=k
b:ax=Fn35469(m,c,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
L=ax
goto i
j:d=l0*12
r=d+28251808
s=d+28202900
O= *_i32(a,uint32(d)+uint32(_consts[244]))
if O==2{goto g
}
P=Fn35370(m,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto g
}
f=0
if l0<f{g=f
goto e
}
if uint32(l0)<=75{goto o
}
if uint32(l0)<4096{g=f
goto e
}
if uint32(l0)<=4122{goto p
}
if uint32(l0)<=16383{goto q
}
if 16397<uint32(l0){goto r
}
v=l0-16384
if 13<=uint32(v){g=f
goto e
}
V=int32(*_u8(a,uint32(v)+uint32(_consts[243])))
g=V
e:b=g
c:n=Fn35469(m,b,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l1))
if 0<X{goto f
}
x=Fn34278(m,152)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if x==0{goto s
}
y=0
e=Fn35403(m,x,y,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(n)+16)
z=base.I32_div_s(aa,int32(2))
if 0<z{goto t
}
u:ah=int32(*_u8(a,uint32(e)+20))
if ah&1==0{goto v
}
*_i32(a,uint32(l1))=7
al=Fn35414(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn33742(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:ao= *_i32(a,uint32(l1))
*_i32(a,uint32(r-48904))=ao
Fn35371(m,s)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(d)+uint32(_consts[245]))
return aq
g:G= *_i32(a,uint32(r-48904))
if 0<G{goto w
}
x:ar= *_i32(a,uint32(d)+uint32(_consts[245]))
return ar
a:return 0
r:if l0&2147483646==28672{goto y
}
w=0
z:b=w
goto c
o:t=l0*12
R= *_i32(a,uint32(t)+uint32(_consts[246]))
if R==0{S= *_i32(a,uint32(t)+uint32(_consts[247]))
b=S
goto c
}
b=2
goto c
p:u=l0*20
T= *_i32(a,uint32(u)+uint32(_consts[248]))
if T==0{U= *_i32(a,uint32(u)+uint32(_consts[249]))
b=U
goto c
}
b=2
goto c
q:b=base.B2i32(l0&12287==8192)
goto c
y:w=2
goto z
s: *_i32(a,uint32(l1))=7
goto f
t:h=l
o=l
A:ab= *_i32(a,uint32(n)+8)
ac= *_i32(a,uint32(ab+h<<3+4))
A=ac-1
ad= *_i32(a,uint32(n)+8)
B= *_i32(a,uint32(ad+h<<3))
if B<=A{goto B
}
E=o
C:F=h+1
if F!=z{h=F
o=E
goto A
}
goto u
B:i=B
p=o
D:C=Fn35586(m,i,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if p!=C{goto E
}
q=p
F:D=i+1
if A+1!=D{i=D
p=q
goto D
}
E=q
goto C
E:af=Fn35407(m,e,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q=C
goto F
v:ai=Fn35449(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+uint32(_consts[245]))=e
Fn34999(m,16,22902)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto f
w: *_i32(a,uint32(l1))=G
goto x
n:if l0&2147483646==28672{goto G
}
K=0
H:c=K
goto b
k:H=l0*12
as= *_i32(a,uint32(H)+uint32(_consts[246]))
if as==0{at= *_i32(a,uint32(H)+uint32(_consts[247]))
c=at
goto b
}
c=2
goto b
l:I=l0*20
au= *_i32(a,uint32(I)+uint32(_consts[248]))
if au==0{av= *_i32(a,uint32(I)+uint32(_consts[249]))
c=av
goto b
}
c=2
goto b
m:c=base.B2i32(l0&12287==8192)
goto b
G:K=2
goto H
}
func Fn35941(m*base.Module,l0 int32)int32{e:=m.M
var j,n,o,f,b,a,c,g,p,q,k,l,h,d,i int32
j=0
n=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if uint32((n&223-65)&255)<=25{goto g
}
if 9<uint32((n-48)&255){goto h
}
a=1
c=j
d:g=int32(*(*uint8)(unsafe.Add(e,uint32(l0+a))))
if g==0{goto i
}
if g==59{goto j
}
if uint32((g-48)&255)<10{goto k
}
if c!=0{i=j
goto a
}
if g!=46{i=j
goto a
}
p=1
a=a+p
c=p
goto d
a:return i
i:i=base.B2i32(c==0)
goto a
e:k=l0+q
l:l=int32(*(*uint8)(unsafe.Add(e,uint32(k)+1)))
if uint32((l&223-65)&255)<26{goto b
}
if l==45{goto b
}
if uint32((l-48)&255)<=9{goto b
}
return 0
g:o=1
f=o
m:b=int32(*(*uint8)(unsafe.Add(e,uint32(l0+f))))
if b==0{i=o
goto a
}
if b==59{q=f
goto e
}
if uint32((b&223-65)&255)<26{goto f
}
if b==45{goto f
}
if!(uint32((b-48)&255)<=9){return 0
}
f:f=f+1
goto m
h:return 0
j:if c==0{q=a
goto e
}
return 0
k:a=a+1
c=0
goto d
b:h=k+2
n:d=int32(*(*uint8)(unsafe.Add(e,uint32(h))))
if d==0{goto o
}
if d==59{k=h
goto l
}
if uint32((d&223-65)&255)<26{goto c
}
if d==45{goto c
}
if uint32((d-48)&255)<=9{goto c
}
return 0
o:return 1
c:h=h+1
goto n
}
func Fn36074(m*base.Module,l0 int32)int32{a:=m.M
var b,o,p,f,g,d,c,q,h,i,r,s,t,j,u,k int32
var l,v,n,w,x,e,y,z,A,B,C,D int32
var E int64
if l0!=0{goto c
}
Fn37790(m,9260270,9125207,353,8499062)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560245,9125207,459,8507574)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9560245,9125207,191,8863710)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9260748,9125207,110,8889757)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:b=Fn36088(m,44)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto g
}
*_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(b))=2
p= *(*int32)(unsafe.Add(a,_consts[250]))
*_i32(a,uint32(b)+4)=p
f= *_i32(a,uint32(l0)+4)
if f==0{goto f
}
g= *_i32(a,uint32(b)+32)
if g!=0{goto h
}
d=b+24
i:c= *_i32(a,uint32(l0))
q= *_i32(a,uint32(b)+28)
if g!=0{goto j
}
h=24
k:i= *_i32(a,uint32(b+h))
if uint32(q-i)<uint32(c){goto l
}
j=i
m:if c!=0{goto n
}
o:u= *_i32(a,uint32(d))
*_i32(a,uint32(d))=u+c
k=c
p:l=int32(*_u16(a,uint32(b)))
v= *_i32(a,uint32(l0))
if v!=k{goto q
}
if l&65535!=2{goto d
}
*_i32(a,uint32(b)+36)=0
E= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+24)=E
return b
a:return 0
g:return 0
h:d=b+32
goto i
j:h=32
goto k
l:r=Fn36069(m,b,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{k= -1
goto p
}
t= *_i32(a,uint32(d))
j=t
goto m
n:base.MemoryCopy(m,j,f,c)
goto o
q:if l&65535!=2{goto e
}
n= *_i32(a,uint32(b)+20)
if n!=0{goto r
}
b:e=0
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+20)=e
*_u16(a,uint32(b))=uint16(e)
y= *_i32(a,uint32(b)+40)
Fn36083(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
r:w= *_i32(a,uint32(b)+40)
Fn36083(m,n,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn36461(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,b,n,o,p,q,r,s,t,e,g,u,c,f int32
var v,h,w,x,y,z,d,A,B,C,D,i int32
var E,F int64
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
b=l-336
m.G0=b
*_i32(a,uint32(b)+332)=l1
if 49<=uint32(l1){goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(286014822275585))>>(uint(base.I64_extend_i32_u(l1))%64)))&1==0{goto c
}
n=int32(*_u8(a,uint32(l1)+uint32(_consts[251])))
i=n
g:m.G0=b+336
return i
f:base.Wasm_trap_unreachable()
for{}
c:o= *_i32(a,uint32(l0)+96)
switch o{case 0,1:goto h
case 2:goto i
default:e=0
}
d: *_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=b+32
g= *_i32(a,uint32(l0)+128)
if g==0{goto b
}
Fn36457(m,g,b+24,b+332,l2,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *_i32(a,uint32(l0)+128)
f= *_i32(a,uint32(l0)+144)
if f==0{goto e
}
E= *_i64(a,uint32(f)+8)
F= *_i64(a,uint32(c)+112)
if E==F{goto e
}
Fn36459(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
e:h= *_i32(a,uint32(c)+540)
if h==0{goto b
}
w= *_i32(a,uint32(h)+20)
if w==31{goto j
}
k:y= *_i32(a,uint32(c)+508)
z= *_i32(a,uint32(c)+500)
d=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,c,2080,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto b
}
B= *_i32(a,uint32(c)+540)
base.MemoryCopy(m,d,B,int32(2080))
C= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(d)+16)=C
*_i32(a,uint32(l0)+144)=d
b:D= *_i32(a,uint32(b)+332)
i=D
goto g
i: *_i32(a,uint32(b)+16)=l0+16540
s=Fn37958(m,b+32,295,8621941,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=s
goto d
h:p=int32(*_u16(a,uint32(l0)+16))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=l0+16540
q=Fn37958(m,b+32,295,9094954,b)
a=m.M
r=m.ExcPending
if r==0{e=q
goto d
}
a:return 0
j:x= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=x+1
goto k
}
func Fn36825(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,c,b,h,k,g,e,f,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,d,l,n,o,p,q,r int32
var I int32
i=0
if l2<=i{goto c
}
c=l0
b=l1
h=i
k=l2+1
d:g= *_i32(a,uint32(c))
if g!=0{goto e
}
q=b
r=h
f:I=0
*_u8(a,uint32(q))=uint8(I)
return r
c:j=0
*_u8(a,uint32(l1))=uint8(j)
return j
e:e=int32(uint32(g)>>16)
f=e&255
if uint32(f-129)<=12{goto g
}
if uint32(f-144)<=9{goto h
}
if uint32(f-160)<=63{goto i
}
if g&15728640==14680064{goto j
}
if uint32(f-240)<=4{goto k
}
if uint32(f)<245{goto b
}
if f==255{goto b
}
*_u8(a,uint32(b)+1)=uint8(e)
E=157
*_u8(a,uint32(b))=uint8(E)
F= *_i32(a,uint32(c))
G=int32(uint32(F)>>8)
*_u8(a,uint32(b)+2)=uint8(G)
H= *_i32(a,uint32(c))
*_u8(a,uint32(b)+3)=uint8(H)
d=4
a:l=d+b
n=d+h
o=1
p=k-o
if o<p{c=c+4
b=l
h=n
k=p
goto d
}
q=l
r=n
goto f
g: *_u8(a,uint32(b))=uint8(e)
s= *_i32(a,uint32(c))
*_u8(a,uint32(b)+1)=uint8(s)
d=2
goto a
h: *_u8(a,uint32(b))=uint8(e)
t= *_i32(a,uint32(c))
u=int32(uint32(t)>>8)
*_u8(a,uint32(b)+1)=uint8(u)
v= *_i32(a,uint32(c))
*_u8(a,uint32(b)+2)=uint8(v)
d=3
goto a
i: *_u8(a,uint32(b)+1)=uint8(e)
w=154
*_u8(a,uint32(b))=uint8(w)
x= *_i32(a,uint32(c))
*_u8(a,uint32(b)+2)=uint8(x)
d=3
goto a
j: *_u8(a,uint32(b)+1)=uint8(e)
y=155
*_u8(a,uint32(b))=uint8(y)
z= *_i32(a,uint32(c))
*_u8(a,uint32(b)+2)=uint8(z)
d=3
goto a
k: *_u8(a,uint32(b)+1)=uint8(e)
A=156
*_u8(a,uint32(b))=uint8(A)
B= *_i32(a,uint32(c))
C=int32(uint32(B)>>8)
*_u8(a,uint32(b)+2)=uint8(C)
D= *_i32(a,uint32(c))
*_u8(a,uint32(b)+3)=uint8(D)
d=4
goto a
b: *_u8(a,uint32(b))=uint8(g)
d=1
goto a
}
func Fn36933(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ak,D,al,b,am,u,v,E,an,F,k,ao,w,l,G,x int32
var H,I,n,ap,J,K,f,L,aq,o,ar,N,O,as,P,Q int32
var R,S,p,at,y,q,T,z,U,V,r,au,W,X,A,B int32
var e,Y,Z,aa,c,d,av,ab,aw,ac,ax,ad,ae,ay,af,az int32
var C,aA,ag,aB,aC,ah,aD,i,g,aE,s,aF,aG,aH,ai,aI int32
var j,h,aJ,t,aK,aL,aM,aj int32
var aN,aO,aP,aQ int64
ak=l2
D=0
al=m.G0
b=al-432
m.G0=b
*_u8(a,uint32(b)+32)=uint8(ak)
aN= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=aN
aO= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=aO
aP= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=aP
aQ= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=aQ
Fn2843(m,b+48)
a=m.M
am=7936
*_u16(a,uint32(b+276))=uint16(am)
*_i32(a,uint32(b+272))=D
u=b+48
v=base.I32_wrap_i64(int64(33))
E=b+276
an=int32(*_u8(a,uint32(E)))
if an!=0{goto a
}
b:if v!=0{goto c
}
d:f=b+48
L=128
aq=m.G0
o=aq-16
m.G0=o
ar=int32(*_u8(a,uint32(b+276)))
if ar==0{goto e
}
f:p=b+272
at= *_i32(a,uint32(p))
y=at
q=0
g:if y==136{goto h
}
z=y
i:U=136-z
V=L-q
if uint32(U)<uint32(V){goto j
}
r=V
k:Fn36924(m,f,b+304+q,z,r)
a=m.M
au= *_i32(a,uint32(p))
W=au+r
*_i32(a,uint32(p))=W
X=q+r
if uint32(X)<uint32(L){y=W
q=X
goto g
}
m.G0=o+16
A=b+304
B=D
l:e=l0+B
Y=14
Z= *_i32(a,uint32(A))
aa=1431655765
c=int32(uint32(Z)>>1)&aa+Z&aa
d=3
av=int32(uint32(c)>>28)&d-int32(uint32(c)>>30)
*_u16(a,uint32(e+Y))=uint16(av)
ab=12
aw=int32(uint32(c)>>24)&d-int32(uint32(c)>>26)&d
*_u16(a,uint32(e+ab))=uint16(aw)
ac=10
ax=int32(uint32(c)>>20)&d-int32(uint32(c)>>22)&d
*_u16(a,uint32(e+ac))=uint16(ax)
ad=8
ae=16
ay=int32(uint32(c)>>(uint(ae)%32))&d-int32(uint32(c)>>18)&d
*_u16(a,uint32(e+ad))=uint16(ay)
af=6
az=int32(uint32(c)>>(uint(ab)%32))&d-int32(uint32(c)>>(uint(Y)%32))&d
*_u16(a,uint32(e+af))=uint16(az)
C=4
aA=int32(uint32(c)>>(uint(ad)%32))&d-int32(uint32(c)>>(uint(ac)%32))&d
*_u16(a,uint32(e+C))=uint16(aA)
ag=2
aB=int32(uint32(c)>>(uint(C)%32))&d-int32(uint32(c)>>(uint(af)%32))&d
*_u16(a,uint32(e+ag))=uint16(aB)
aC=c&d-int32(uint32(c)>>(uint(ag)%32))&d
*_u16(a,uint32(e))=uint16(aC)
ah=B+ae
if ah!=512{A=A+C
B=ah
goto l
}
aD=m.G0
i=aD-16
*_i32(a,uint32(i)+12)=b+48
g=0
m:aE= *_i32(a,uint32(i)+12)
s=0
*_u8(a,uint32(aE+g))=uint8(s)
aF= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aF+g+1))=uint8(s)
aG= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aG+g+2))=uint8(s)
aH= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aH+g+3))=uint8(s)
ai=g+4
if 256!=ai{g=ai
goto m
}
aI=m.G0
j=aI-16
*_i32(a,uint32(j)+12)=b+304
h=0
n:aJ= *_i32(a,uint32(j)+12)
t=0
*_u8(a,uint32(aJ+h))=uint8(t)
aK= *_i32(a,uint32(j)+12)
*_u8(a,uint32(aK+h+1))=uint8(t)
aL= *_i32(a,uint32(j)+12)
*_u8(a,uint32(aL+h+2))=uint8(t)
aM= *_i32(a,uint32(j)+12)
*_u8(a,uint32(aM+h+3))=uint8(t)
aj=h+4
if 128!=aj{h=aj
goto n
}
m.G0=b+432
return
a:Fn36922(m,u)
a=m.M
F=0
*_i32(a,uint32(b+272))=F
*_u8(a,uint32(E))=uint8(F)
goto b
c:k=b+272
ao= *_i32(a,uint32(k))
w=ao
l=0
o:if w==136{goto p
}
x=w
q:H=136-x
I=v-l
if uint32(H)<uint32(I){goto r
}
n=I
s:Fn36923(m,u,b+l,x,n)
a=m.M
ap= *_i32(a,uint32(k))
J=ap+n
*_i32(a,uint32(k))=J
K=n+l
if uint32(K)<uint32(v){w=J
l=K
goto o
}
goto d
p:Fn36922(m,u)
a=m.M
G=0
*_i32(a,uint32(k))=G
x=G
goto q
r:n=H
goto s
e:N=b+272
O= *_i32(a,uint32(N))
switch O-135{case 0:goto t
case 1:goto u
default:Q=O
}
v:Fn36923(m,f,b+277,Q,1)
a=m.M
R=128
w: *_u8(a,uint32(o)+15)=uint8(R)
S=1
Fn36923(m,f,o+15,135,S)
a=m.M
Fn36922(m,f)
a=m.M
*_u8(a,uint32(b+276))=uint8(S)
*_i32(a,uint32(b+272))=0
goto f
u:Fn36922(m,f)
a=m.M
P=0
*_i32(a,uint32(N))=P
Q=P
goto v
t:as=int32(*_u8(a,uint32(b+277)))
R=as^ -128
goto w
h:Fn36922(m,f)
a=m.M
T=0
*_i32(a,uint32(p))=T
z=T
goto i
j:r=U
goto k
}
func Fn37105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,e,b,g,l,n,o,p,q,f,h,i,r,s,t int32
var u,v,w,x,y,z,A,j,B,C,D,E,F,G,H,I int32
var J,K,L,c int32
d=0
k=m.G0
e=k-32
m.G0=e
if l1==d{c=d
goto a
}
b= *_i32(a,uint32(l1))
if b==0{c=d
goto a
}
g=int32(*_u8(a,uint32(b)))
if g==0{c=d
goto a
}
if l0==0{goto d
}
if g==58{c=d
goto a
}
f=b+1
h=g
e:i=h&255
if i==0{c=d
goto a
}
if i!=58{goto f
}
if g!=120{goto c
}
s=int32(*_u8(a,uint32(b)+1))
if s!=109{goto c
}
t=int32(*_u8(a,uint32(b)+2))
if t!=108{goto c
}
u=int32(*_u8(a,uint32(b)+3))
if u!=58{goto c
}
v=int32(*_u8(a,uint32(b)+4))
if v==0{c=d
goto a
}
w=Fn15578(m,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l1))=w
y= *(*int32)(unsafe.Add(a,_consts[252]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=8994066
a:m.G0=e+32
return c
d: *_i32(a,uint32(e))=b
l= *(*int32)(unsafe.Add(a,_consts[253]))
n= *(*int32)(unsafe.Add(a,_consts[254]))
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l,9736439,e)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[252]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l1))=0
c=d
goto a
}
b:return 0
f:r=int32(*_u8(a,uint32(f)))
f=f+1
h=r
goto e
c:A=0
*_u8(a,uint32(f-1))=uint8(A)
j=Fn15433(m,l0,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if j==0{goto g
}
H=Fn15578(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(l1))=H
J= *(*int32)(unsafe.Add(a,_consts[252]))
m.T0[J].(func(*base.Module,int32))(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(j)+8)
c=L
goto a
g: *_i32(a,uint32(e)+16)=b
*_i32(a,uint32(e)+20)=f
*_i32(a,uint32(e)+24)=b
C= *(*int32)(unsafe.Add(a,_consts[253]))
D= *(*int32)(unsafe.Add(a,_consts[254]))
m.T0[D].(func(*base.Module,int32,int32,int32))(m,C,9734315,e+16)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l1))=0
F= *(*int32)(unsafe.Add(a,_consts[252]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=d
goto a
}
func Fn37348(m*base.Module,l0 int32,l1 int32){a:=m.M
var a7,a8,a9,u,aa,ba,F,ab,bb,G,H,bc,v,w,ac,ad int32
var ae,bd,af,ag,be,j,k,ah,bf,ai,f,x,aj,bg,l,y int32
var ak,bh,d,al,am,an,bi,ao,ap,c,aq,I,ar,g,as,at int32
var bj,bk,J,K,bl,bm,L,n,au,z,av,aw,ax,e,ay,az int32
var A,B,N,aA,C,aB,aC,aD,aE,aF,O,aG,P,aH,aI,bn int32
var bo,bp,bq,br,bs,bt,aJ,aK,Q,o,aL,aM,aN,aO,aP,aQ int32
var aR,aS,R,aT,aU,aV,bu,bv,bw,bx,by,bz,bA,aW,aX,S int32
var h,i,T,U,bB,bC,bD,bE,D,E,bF,bG,aY,aZ,a0,V int32
var p,b,bH,bI,W,a1,bJ,X,a2,bK,Y,a3,bL,bM,bN,q int32
var r,bO,Z,bP,bQ,bR,bS,a4,bT,s,bU,bV,bW,bX int32
var a5,a6,t float64
a7=m.G0
a8=m.G4
if a7-a8<65536{goto p
}
a9=m.G0
u=a9-16
m.G0=u
switch l1{case 0:goto q
case 1:goto r
default:}
X=0
if l0==X{Y=X
goto h
}
a2= *_i32(a,uint32(l0)+12)
if a2==0{Y=X
goto h
}
bK= *_i32(a,uint32(a2)+100)
Y=bK
h: *_i32(a,uint32(u))=l1
a3=0
Fn37099(m,Y,a3,a3,9770671,u)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
*_i32(a,uint32(l0)+8)=12
i:m.G0=u+16
return
p:base.Wasm_trap_unreachable()
for{}
e:bU=Fn16173(m,t)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
Fn16145(m,l0,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
Fn16142(m,s)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
goto i
g:a6=float64(-1)
if q==0{t=a6
s=r
goto e
}
bO= *_i32(a,uint32(q)+4)
if bO!=18{a4=q
goto j
}
Z= *_i32(a,uint32(q))
if Z!=0{goto s
}
k:bQ= *(*int32)(unsafe.Add(a,_consts[253]))
bR= *(*int32)(unsafe.Add(a,_consts[254]))
m.T0[bR].(func(*base.Module,int32,int32,int32))(m,bQ,9812615,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
t=a6
s=r
goto e
q:bM= *_i32(a,uint32(l0)+12)
bN= *_i32(a,uint32(bM)+4)
q=bN
r=0
goto g
r:aa= *_i32(a,uint32(l0)+16)
if aa!=0{goto t
}
u:F=0
if l0==F{G=F
goto l
}
ab= *_i32(a,uint32(l0)+12)
if ab==0{G=F
goto l
}
bb= *_i32(a,uint32(ab)+100)
G=bb
l:H=0
Fn37099(m,G,H,H,9728078,H)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_i32(a,uint32(l0)+8)=11
goto i
v:a5=float64(-1)
v=0
if l0==v{j=v
goto m
}
w= *_i32(a,uint32(l0)+20)
if w<=0{j=v
goto m
}
ac=1
ad=w-ac
*_i32(a,uint32(l0)+20)=ad
ae= *_i32(a,uint32(l0)+28)
if w!=ac{goto w
}
af=v
x: *_i32(a,uint32(l0)+16)=af
ag=ae+ad<<2
be= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=0
j=be
m:k= *_i32(a,uint32(j)+4)
if k==0{t=a5
s=j
goto e
}
ah= *_i32(a,uint32(k))
if ah<=0{t=a5
s=j
goto e
}
bf= *_i32(a,uint32(k)+8)
ai= *_i32(a,uint32(bf))
if ah==1{q=ai
r=j
goto g
}
f=ai
x=4
aj=1
y:bg= *_i32(a,uint32(k)+8)
l= *_i32(a,uint32(bg+x))
y=0
if f==y{goto z
}
if l==0{goto A
}
if f==l{goto B
}
ak= *_i32(a,uint32(f)+4)
if ak!=2{goto C
}
bh= *_i32(a,uint32(f)+20)
d=bh
al=1
am=f
D:an= *_i32(a,uint32(l)+4)
if an!=2{goto E
}
bi= *_i32(a,uint32(l)+20)
ao=l
ap=1
c=bi
F:if d==c{goto G
}
g=1
as= *_i32(a,uint32(d)+4)
if as==18{p=g
goto c
}
at= *_i32(a,uint32(c)+4)
if at==18{p=g
goto c
}
bj= *_i32(a,uint32(c)+28)
if d==bj{p=g
goto c
}
bk= *_i32(a,uint32(c)+24)
if bk==d{goto H
}
if as!=1{n=g
goto f
}
if at!=1{n=g
goto f
}
J= *_i32(a,uint32(d)+40)
if 0<=J{n=g
goto f
}
K= *_i32(a,uint32(c)+40)
if 0<=K{n=g
goto f
}
bl= *_i32(a,uint32(d)+32)
bm= *_i32(a,uint32(c)+32)
if bl!=bm{n=g
goto f
}
if K<J{goto I
}
L= -1
J:if J!=K{p=L
goto c
}
n=L
f:au= *_i32(a,uint32(c)+20)
if au==0{goto K
}
z=au
av=0
L:if z==d{goto M
}
aw=av+1
ax= *_i32(a,uint32(z)+20)
if ax!=0{z=ax
av=aw
goto L
}
e=aw
ay=z
N:az= *_i32(a,uint32(d)+20)
if az==0{goto O
}
A=0
B=az
N=1-e
P:if c==B{goto Q
}
aA=1
C=A+aA
aB= *_i32(a,uint32(B)+20)
if aB!=0{A=C
B=aB
N=N+aA
goto P
}
if B!=ay{goto R
}
if A<e{Q=d
o=C
goto n
}
aC=A-e
if(aC+1)&7!=0{goto S
}
aG=C
P=d
T:if uint32(aC)<7{Q=P
o=e
goto n
}
aH=aG
aI=P
U:bn= *_i32(a,uint32(aI)+20)
bo= *_i32(a,uint32(bn)+20)
bp= *_i32(a,uint32(bo)+20)
bq= *_i32(a,uint32(bp)+20)
br= *_i32(a,uint32(bq)+20)
bs= *_i32(a,uint32(br)+20)
bt= *_i32(a,uint32(bs)+20)
aJ= *_i32(a,uint32(bt)+20)
aK=aH-8
if e<aK{aH=aK
aI=aJ
goto U
}
Q=aJ
o=e
n:if e<=o{S=c
goto o
}
aL=(e-o)&7
if aL==0{goto V
}
aM=c
aN=e
aO=aL
W:aP=1
aQ=aN-aP
aR= *_i32(a,uint32(aM)+20)
aS=aO-aP
if aS!=0{aM=aR
aN=aQ
aO=aS
goto W
}
R=aR
aT=aQ
X:if 4294967288<uint32(o-e){S=R
goto o
}
aU=R
aV=aT
Y:bu= *_i32(a,uint32(aU)+20)
bv= *_i32(a,uint32(bu)+20)
bw= *_i32(a,uint32(bv)+20)
bx= *_i32(a,uint32(bw)+20)
by= *_i32(a,uint32(bx)+20)
bz= *_i32(a,uint32(by)+20)
bA= *_i32(a,uint32(bz)+20)
aW= *_i32(a,uint32(bA)+20)
aX=aV-8
if o<aX{aU=aW
aV=aX
goto Y
}
S=aW
o:h=S
i=Q
Z:T= *_i32(a,uint32(i)+20)
U= *_i32(a,uint32(h)+20)
if T==U{goto aa
}
if T==0{goto ab
}
if U!=0{h=U
i=T
goto Z
}
b= -2
a:if b== -1{goto ac
}
W=f
ad:a1=aj+1
bJ= *_i32(a,uint32(k))
if a1<bJ{f=W
x=x+4
aj=a1
goto y
}
q=W
r=j
goto g
t:ba= *_i32(a,uint32(aa))
if ba==1{goto v
}
goto u
b:return
w:bd= *_i32(a,uint32(ae+w<<2-8))
af=bd
goto x
z:b= -2
goto a
A:b= -2
goto a
B:b=0
goto a
C:d=f
al=y
am=0
goto D
c:b=p
goto a
E:ao=y
ap=y
c=l
goto F
G:if al==ap{goto ae
}
if an==2{goto af
}
ar= -1
ag:b=ar
goto a
ae:if ak!=2{goto ah
}
aq=ao
ai:I= *_i32(a,uint32(aq)+28)
if I!=0{goto aj
}
b= -1
goto a
ah:b=0
goto a
aj:if I!=am{aq=I
goto ai
}
p=1
goto c
af:ar=1
goto ag
H:b= -1
goto a
I:L=1
goto J
K:e=0
ay=c
goto N
M:b=1
goto a
O:b= -2
goto a
Q:b= -1
goto a
R:b= -2
goto a
S:aD=d
aE=0
ak:aF= *_i32(a,uint32(aD)+20)
O=aE+1
if N&7!=O{aD=aF
aE=O
goto ak
}
aG=C-O
P=aF
goto T
V:R=c
aT=e
goto X
aa:bB= *_i32(a,uint32(h)+28)
if bB==i{goto al
}
bC= *_i32(a,uint32(h)+24)
if bC==i{goto am
}
bD= *_i32(a,uint32(i)+4)
if bD!=1{goto d
}
bE= *_i32(a,uint32(h)+4)
if bE!=1{goto d
}
D= *_i32(a,uint32(i)+40)
if 0<=D{goto d
}
E= *_i32(a,uint32(h)+40)
if 0<=E{goto d
}
bF= *_i32(a,uint32(i)+32)
bG= *_i32(a,uint32(h)+32)
if bF!=bG{goto d
}
if D==E{goto d
}
if D<E{goto an
}
aY=n
ao:if E<D{goto ap
}
aZ=aY
aq:b=aZ
goto a
ab:b= -2
goto a
al:b=1
goto a
am:b= -1
goto a
d:a0=i
ar:V= *_i32(a,uint32(a0)+24)
if V==0{goto as
}
if h!=V{a0=V
goto ar
}
p=1
goto c
an:aY= -1
goto ao
ap:aZ=1
goto aq
as:b= -1
goto a
ac:bH= *_i32(a,uint32(k)+8)
bI= *_i32(a,uint32(bH+x))
W=bI
goto ad
j:bT=Fn15417(m,a4,0)
a=m.M
t=base.F64_convert_i32_s(bT)
s=r
goto e
s:bP= *_i32(a,uint32(Z)+4)
if bP==1{a4=Z
goto j
}
goto k
goto k
}
func Fn37495(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,e,t,o,b,u,c,J,p,h,v,w,i,j,K,L int32
var N,O,x,P,Q,y,R,k,S,T,U,V,f,W,q,r int32
var d,z,X,A,B,C,Y,D,Z,aa,ab,ac,ad,ae,s,af int32
var l,ag,ah,E,ai,F,aj,ak,n,al,am,an,g int32
var ao,G,ap,aq,H int64
_=W
I=m.G0
e=I+ -64
m.G0=e
if l2!=1{goto c
}
if l1==0{goto c
}
if l4!=0{goto j
}
c:t=0
o=l0+8
if o!=0{goto k
}
l:g=t
a:m.G0=e- -64
return g
j:b=l0+8
if l3&1==0{goto m
}
c=Fn38022(m,40)
a=m.M
if c==0{goto n
}
J=Fn37997(m,l4)
a=m.M
p=J+1
h=Fn38022(m,p)
a=m.M
if h==0{goto d
}
if p==0{goto d
}
base.MemoryCopy(m,h,l4,p)
d: *_i32(a,uint32(c))=h
if h!=0{goto o
}
if b!=0{goto p
}
q:Fn38023(m,c)
a=m.M
r:v=0
if b!=0{goto s
}
t:g=v
goto a
k: *_i32(a,uint32(o)+4)=t
*_i32(a,uint32(o))=18
goto l
m:u=0
if b!=0{goto u
}
v:g=u
goto a
u: *_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=24
goto v
o:w=0
*_i32(a,uint32(c)+16)=w
i=c+28
*_i32(a,uint32(i)+8)=w
*_i64(a,uint32(i))=0
j=c+22
K=Fn37483(m,l1,j)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<K{goto e
}
N=Fn37502(m,l1,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N<0{goto w
}
U=int32(*_u8(a,uint32(e)))
if U&16!=0{goto x
}
V=m.G0
f=V-16
m.G0=f
*_i64(a,uint32(f)+8)=0
G=1000000000
W=Fn37745(m,0,G,f+8)
a=m.M
ap= *_i64(a,uint32(f)+8)
aq=base.I64_div_u_s(ap,G)
m.G0=f+16
H=aq
y:q=m.G0
r=q+ -64
m.G0=r
*_i64(a,uint32(r)+56)=H
d=Fn37817(m,q+-8,q+-56)
a=m.M
if d==0{goto z
}
A= *_i32(a,uint32(d)+20)
if A<=79{goto A
}
C=A
B:Y= *_i32(a,uint32(d)+4)
D=5
Z= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(d))
ab=Y<<(uint(D)%32)+Z<<11+int32(uint32(aa)>>1)
*_u16(a,uint32(j))=uint16(ab)
ac= *_i32(a,uint32(d)+12)
ad= *_i32(a,uint32(d)+16)
ae=ac+(C<<9+ad<<(uint(D)%32))+24608
*_u16(a,uint32(j)+2)=uint16(ae)
s=0
f:m.G0=r- -64
if 0<=s{goto e
}
if c!=0{goto C
}
g:g=0
goto a
n:if b!=0{goto D
}
E:goto r
D: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=14
goto E
p: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=14
goto q
s: *_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=14
goto t
h:an= *_i32(a,uint32(i)+8)
Fn38023(m,an)
a=m.M
*_i32(a,uint32(i)+8)=0
Fn38023(m,c)
a=m.M
goto g
e:F=Fn37486(m,l0,l1,23645,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if F!=0{g=F
goto a
}
ak= *_i32(a,uint32(c))
Fn38023(m,ak)
a=m.M
n= *_i32(a,uint32(c)+16)
if n!=0{goto F
}
G:goto h
b:return 0
w:if l1==0{goto H
}
x=Fn37471(m,l1)
a=m.M
if b==0{goto i
}
P= *_i32(a,uint32(x))
*_i32(a,uint32(b))=P
Q= *_i32(a,uint32(x)+4)
y=Q
I: *_i32(a,uint32(b)+4)=y
i:R= *_i32(a,uint32(c))
Fn38023(m,R)
a=m.M
k= *_i32(a,uint32(c)+16)
if k!=0{goto J
}
K:goto h
H:if b==0{goto i
}
*_i32(a,uint32(b))=18
y=0
goto I
J:S=int32(*_u8(a,uint32(k)+1))
if S==1{goto L
}
M:Fn38023(m,k)
a=m.M
goto K
L:T= *_i32(a,uint32(k)+4)
Fn38023(m,T)
a=m.M
goto M
x:ao= *_i64(a,uint32(e)+40)
H=ao
goto y
z: *_i32(a,uint32(j))=2162688
z= -1
if b==0{s=z
goto f
}
X= *(*int32)(unsafe.Add(a,_consts[90]))
Fn37398(m,b,18,X)
a=m.M
s=z
goto f
A:B=80
*_i32(a,uint32(d)+20)=B
C=B
goto B
C:af= *_i32(a,uint32(c))
Fn38023(m,af)
a=m.M
l= *_i32(a,uint32(c)+16)
if l!=0{goto N
}
O:E=c+28
ai= *_i32(a,uint32(E)+8)
Fn38023(m,ai)
a=m.M
*_i32(a,uint32(E)+8)=0
Fn38023(m,c)
a=m.M
goto g
N:ag=int32(*_u8(a,uint32(l)+1))
if ag==1{goto P
}
Q:Fn38023(m,l)
a=m.M
goto O
P:ah= *_i32(a,uint32(l)+4)
Fn38023(m,ah)
a=m.M
goto Q
F:al=int32(*_u8(a,uint32(n)+1))
if al==1{goto R
}
S:Fn38023(m,n)
a=m.M
goto G
R:am= *_i32(a,uint32(n)+4)
Fn38023(m,am)
a=m.M
goto S
}
func Fn37721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,C,d,o,i,p,j,D,E,f,q,F,G,r,H,s int32
var k,e,b,t,I,l,h,u,v,w,x,J,y,z,K,A int32
var L,N,O,c int32
var B,n,P,Q int64
g=l2
C=m.G0
d=C+ -64
m.G0=d
if l1==0{goto c
}
if uint32((g-260)&65535)<65533{goto c
}
if l4!=0{goto g
}
c:o=0
i=l0+8
if i!=0{goto h
}
i:c=o
a:m.G0=d- -64
return c
g:if l3&1!=0{goto j
}
D=Fn37502(m,l1,d)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{goto k
}
H=int32(*_u8(a,uint32(d)))
if H&8!=0{goto l
}
m:s=0
k=l0+8
if k!=0{goto n
}
o:c=s
goto a
h: *_i32(a,uint32(i)+4)=o
*_i32(a,uint32(i))=18
goto i
j:p=0
j=l0+8
if j!=0{goto p
}
q:c=p
goto a
p: *_i32(a,uint32(j)+4)=p
*_i32(a,uint32(j))=24
goto q
d:c=0
goto a
b:return 0
k:f=l0+8
if l1==0{goto r
}
q=Fn37471(m,l1)
a=m.M
if f==0{goto e
}
F= *_i32(a,uint32(q))
*_i32(a,uint32(f))=F
G= *_i32(a,uint32(q)+4)
r=G
s: *_i32(a,uint32(f)+4)=r
e:goto d
r:if f==0{goto e
}
*_i32(a,uint32(f))=18
r=0
goto s
t:e=l0+8
b=Fn38022(m,40)
a=m.M
if b==0{goto u
}
I=Fn37997(m,l4)
a=m.M
l=I+1
h=Fn38022(m,l)
a=m.M
if h==0{goto f
}
if l==0{goto f
}
base.MemoryCopy(m,h,l4,l)
f: *_i32(a,uint32(b))=h
if h==0{goto v
}
v=0
*_i32(a,uint32(b)+24)=v
*_u16(a,uint32(b)+4)=uint16(g)
w=b+28
*_i32(a,uint32(w)+8)=v
*_i64(a,uint32(w))=0
Q= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+8)=Q-n
x=Fn37486(m,l0,l1,23797,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if x!=0{c=x
goto a
}
if b!=0{goto w
}
x:goto d
l:if g==258{goto y
}
B=28
z:if g==257{goto A
}
n=B
B:P= *_i64(a,uint32(d)+32)
if uint64(n)<=uint64(P){goto t
}
goto m
y:B=24
goto z
A:n=20
goto B
n: *_i32(a,uint32(k)+4)=s
*_i32(a,uint32(k))=28
goto o
u:t=0
if e!=0{goto C
}
D:c=t
goto a
C: *_i32(a,uint32(e)+4)=t
*_i32(a,uint32(e))=14
goto D
v:u=0
if e!=0{goto E
}
F:Fn38023(m,b)
a=m.M
c=u
goto a
E: *_i32(a,uint32(e)+4)=u
*_i32(a,uint32(e))=14
goto F
w:y= *_i32(a,uint32(b))
z=Fn37997(m,y)
a=m.M
if z!=0{goto G
}
H:K= *_i32(a,uint32(b))
Fn38023(m,K)
a=m.M
A=b+28
L= *_i32(a,uint32(A)+8)
Fn38023(m,L)
a=m.M
*_i32(a,uint32(A)+8)=0
N= *_i32(a,uint32(b)+24)
Fn37720(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
Fn38023(m,b)
a=m.M
goto x
G:base.MemoryFill(m,y,int32(0),z)
goto H
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
