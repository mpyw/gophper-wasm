//go:build !arm64 && !amd64

package p268
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p267"
"unsafe"
)
func Fn129(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,j,R,k,S,o,f,l,T,p,U,V,q,g,r int32
var W,d,e,s,X,n,t,u,Y,v,Z,w,x,y,h,z int32
var i,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(j))=0
k=j+8
Fn13598(m,k,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
f= *_i32(a,uint32(l0)+24)
if f==o{goto a
}
l=j+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[0]))
V= *_i32(a,uint32(U+p))
q=V
d:g= *_i32(a,uint32(q))
r=g+f<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
}
y=f&3
if y!=0{goto f
}
E=l
F=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=E
c=F
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=g
i:s=4
X= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=X
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=Z
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:h=l
z=y
i=g
l:aa= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=aa
ab= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ab
A=16
B=h+A
C=i+A
D=z-1
if D!=0{h=B
z=D
i=C
goto l
}
E=B
F=C
goto g
}
func Fn141(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,d,e,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var P,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
P=0
*_i64(a,uint32(f)+8)=P
*_i64(a,uint32(f))=P
k=f+16
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+p))
q=W
d:h= *_i32(a,uint32(q))
r=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
G=24
af= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=af
H=16
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=40
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=32
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=48
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=56
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
Y= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Y
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
aa= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=aa
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
z=y
j=h
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn212(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[1]))
if d!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
c:e=Fn13254(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
g= *(*int32)(unsafe.Add(a,_consts[1]))
Fn213(m,l1,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
}
func Fn244(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c,f,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-8))
if c==0{goto b
}
h= *_i64(a,uint32(c)+48)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:f= *_i32(a,uint32(b)+16)
Fn195(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn326(m*base.Module,l0 int64,l1 int64,l2 int64)int64{f:=m.M
var b,a int32
var c,d,e int64
if l0&3==0{goto c
}
a:a=9854176
b:e=int64(*(*int32)(unsafe.Add(f,uint32(a+base.I32_wrap_i64(l1)<<2))))
return l2+e-1
c:b=9854112
c=base.I64_rem_s(l0,int64(100))
if c!=0{a=b
goto b
}
d=base.I64_rem_s(l0,int64(400))
if d==0{a=b
goto b
}
goto a
goto a
}
func Fn327(m*base.Module,l0 int64,l1 int64)int64{f:=m.M
var b,a int32
var c,d,e int64
if l0&3==0{goto c
}
a:a=9854304
b:e=int64(*(*int32)(unsafe.Add(f,uint32(a+base.I32_wrap_i64(l1)<<2))))
return e
c:b=9854240
c=base.I64_rem_s(l0,int64(100))
if c!=0{a=b
goto b
}
d=base.I64_rem_s(l0,int64(400))
if d==0{a=b
goto b
}
goto a
goto a
}
func Fn332(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c int32
if 9223372035<uint64(l1){return 10
}
if 999999999<uint32(l2){return 11
}
*_i32(a,uint32(l0)+8)=l2
*_i64(a,uint32(l0))=l1
b=0
c=(base.B2i32(l2!=b)|base.B2i32(l1!=0))&l3
*_u8(a,uint32(l0)+12)=uint8(c)
return b
}
func Fn371(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,g,d int32
b=Fn11470(m,1,224)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
base.MemoryCopy(m,b,l0,int32(224))
c= *_i32(a,uint32(l0)+60)
if c!=0{goto b
}
c:d= *_i32(a,uint32(l0)+64)
if d!=0{goto d
}
e:return b
a:return 0
b:f=Fn11471(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+60)=f
goto c
d: *_i32(a,uint32(b)+64)=d
goto e
}
func Fn419(m*base.Module)int32{a:=m.M
var e,f,g,h,b,c,i,d int32
e=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if e!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[4]))
if b==0{goto b
}
d=b
c:return d
a:f= *(*int32)(unsafe.Add(a,_consts[3]))
g=Fn13505(m,27964128,8450230,f)
a=m.M
h=m.ExcPending
if h==0{return g
}
d:return 0
b:c=Fn11243(m)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[4]))=c
d=c
goto c
}
func Fn433(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,e,i,f,d,j int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[5]))
if b!=0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[6]))
if i!=0{goto c
}
f=0
d:d=f
e:if d!=0{goto f
}
*_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
g:return
b:c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b+24))=c
if c!=0{goto h
}
e=0
i:d=e
goto e
h:e=c+8
goto i
c:f=28159940
goto d
f:Fn434(m,l1,d)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
return
}
func Fn470(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,n,c,d int32
_=i
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-8))
if b==0{goto c
}
k= *_i32(a,uint32(b)+664)
if k!=0{goto d
}
l= *_i32(a,uint32(b)+584)
if l!=0{goto e
}
n= *_i32(a,uint32(b)+744)
c=base.B2i32(n!=0)
a:if c!=0{goto f
}
d=2
g: *_i32(a,uint32(l1)+8)=d
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
h:return
c:h= *(*int32)(unsafe.Add(a,_consts[7]))
i=Fn11970(m,h,9019099,0)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
return
d:c=0
goto a
e:c=1
goto a
f:d=3
goto g
}
func Fn475(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,c int32
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-8))
if b==0{goto b
}
j= *_i32(a,uint32(b)+744)
if j!=0{goto c
}
c=2
d: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
e:return
b:g= *(*int32)(unsafe.Add(a,_consts[7]))
h=Fn11970(m,g,9019099,0)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
return
c:c=3
goto d
}
func Fn522(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
_=f
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
e= *(*int32)(unsafe.Add(b,_consts[8]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
f=Fn11538(m,d,9242667,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn594(m*base.Module,l0 int64)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
if 7<uint64(l0){b=0
goto a
}
c=2
d= *_i32(a,uint32(base.I32_wrap_i64(l0)<<(uint(c)%32))+uint32(_consts[9]))
e=Fn19043(m,d,c)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{b=e
goto a
}
g= *(*int32)(unsafe.Add(a,_consts[10]))
h= *(*int32)(unsafe.Add(a,_consts[11]))
i=Fn18049(m,g,d,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=i
a:return b
b:return 0
}
func Fn682(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,b,c,d,e,f int32
a=l0
b=l1
a:c=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
d=int32(*(*uint8)(unsafe.Add(g,uint32(b))))
if c|d==0{goto b
}
e=1
if c==d{a=a+e
b=b+e
goto a
}
if uint32(d)<uint32(c){goto c
}
f= -1
d:return f
b:return 0
c:f=1
goto d
}
func Fn683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{i:=m.M
var a,b,d,e,f,g,c,h int32
if l2!=0{goto a
}
b:return 0
a:a=l0
b=l1
d=l2
c:e=int32(*(*uint8)(unsafe.Add(i,uint32(a))))
f=int32(*(*uint8)(unsafe.Add(i,uint32(b))))
if e!=f{goto d
}
c=1
h=d-c
if h!=0{a=a+c
b=b+c
d=h
goto c
}
goto b
d:if uint32(f)<uint32(e){goto e
}
g= -1
f:return g
e:g=1
goto f
}
func Fn746(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn11555(m,l1,8851052,13,24559936)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11550(m,l1,8680251,13,3053004)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn841(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,j,S,o,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+136)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=88
base.MemoryFill(m,j,int32(0),o)
k=j+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+120
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn874(m*base.Module,l0 int32)int32{d:=m.M
var a,b,e,c int32
a=0
b:b= *(*int32)(unsafe.Add(d,uint32(a)+uint32(_consts[12])))
if b!=0{goto c
}
a:c=a+16
if c!=256{a=c
goto b
}
return 0
d:return a+27969728
c:e=Fn37990(m,b,l0)
d=m.M
if e==0{goto d
}
goto a
goto a
}
func Fn899(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var e,f,c,g int32
var a,d int64
e= *(*int32)(unsafe.Add(b,uint32(l0)))
a=Fn13420(m,l1,e)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a<=0{goto b
}
if uint64(a)<=1048575{goto c
}
d=a
d: *(*int64)(unsafe.Add(b,_consts[13]))=d
return 0
a:return 0
b:return-1
c:c=0
Fn10898(m,c,2,8592368,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
d=a<<20
goto d
}
func Fn912(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c int64
var b,f,d,e int32
c= *_i64(a,uint32(l1)+16)
if 0<c{}else{b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1)+4)
d=l2-b
*_i32(a,uint32(b+f))=d
e= *_i32(a,uint32(l1))
if e==0{}else{*_i32(a,uint32(b+e)+4)=d
}
}
return base.B2i32(c<=0)
}
func Fn934(m*base.Module)int64{a:=m.M
var g,h,i,b,j int32
var c,d,e,k,l,f int64
var n float64
_=j
g=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if g==1{goto a
}
i=m.G0
b=i-16
m.G0=b
*_i64(a,uint32(b)+8)=0
e=1000000000
j=Fn37745(m,0,e,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
l=base.I64_div_u_s(k,e)
m.G0=b+16
f=l
b:return f
a:c= *(*int64)(unsafe.Add(a,_consts[15]))
if c!=0{f=c
goto b
}
n=Fn11081(m)
a=m.M
h=m.ExcPending
if h==0{d=base.I64_trunc_sat_f64_s(n)
*(*int64)(unsafe.Add(a,_consts[15]))=d
return d
}
return 0
}
func Fn1002(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=c
if l0==4{goto b
}
if l1==0{goto c
}
Fn11511(m,l1,9025821,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:b= *(*int32)(unsafe.Add(a,_consts[16]))
c=Fn11991(m,b,0,8698736,0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:Fn13880(m,9025821,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
}
func Fn1035(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=100
c=base.I32_div_u_s(l0,b)
d=int32(*_u8(a,uint32(l0-c*b)+uint32(_consts[17])))
e=4
f=3855
g=int32(*_u8(a,uint32(c)+uint32(_consts[17])))
*_i32(a,uint32(l1))=(d<<(uint(e)%32)|d)&f<<16|(g<<(uint(e)%32)|g)&f
return
}
func Fn1110(m*base.Module,l0 int64,l1 int64,l2 int64)int64{var b,a int64
b=0
if uint64(l0-15)<18446744073709551602{a=b
}else{if uint64(l1-14)<18446744073709551603{a=b
}else{if uint64(l2-31)<18446744073709551586{a=b
}else{a=l1*30+int64(uint64(l0*1461)>>2)+l2+2375444
}
}
}
return a
}
func Fn1138(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,j,S,o,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+552)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=504
base.MemoryFill(m,j,int32(0),o)
k=j+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+536
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn1239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,b,i int32
var c int64
d=int32(*_u8(a,uint32(l0)+40))
if d&32!=0{goto a
}
g=Fn11436(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
c:c=0
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+16)=c
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+8)=i
return 0
a:e=Fn11413(m,24)
a=m.M
f=m.ExcPending
if f==0{b=e
goto c
}
b:return 0
}
func Fn1267(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
var i int64
_,_=b,e
b=28089560
c= *(*int32)(unsafe.Add(a,_consts[18]))
*(*int32)(unsafe.Add(a,_consts[18]))=0
d= *_i32(a,uint32(l0)+104)
i= *_i64(a,uint32(d)+8)
e=Fn13312(m,28089512,i)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=c
g= *_i32(a,uint32(l0)+104)
Fn11415(m,g)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+104)=0
return
}
a:return
}
func Fn1311(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,d,j,e,f,g,k,h,b,l,n,o int32
i=m.G0
c=i-16
m.G0=c
d=Fn449(m,l0,c+15)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if d==l1{goto d
}
if d==0{goto e
}
if l1==0{goto f
}
e=d
f=l1
g:g=int32(*_u8(a,uint32(e)))
k=int32(*_u8(a,uint32(f)))
if g!=k{goto h
}
h=1
if g!=0{e=e+h
f=f+h
goto g
}
b=1
a:l=int32(*_u8(a,uint32(c)+15))
if l==1{goto i
}
c:m.G0=c+16
return base.B2i32(b!=0)
b:return 0
d:b=1
goto a
e:b=0
goto a
f:b=0
goto a
h:b=0
goto a
i:n= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[n].(func(*base.Module,int32))(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn1314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,l,y,f,z,g,n,o,b,c,p,q,h,A,r,s int32
var B,t,C,d,j,u,v,w,e,k int32
var x int64
i=0
if l0==i{f=i
goto c
}
l= *_i32(a,uint32(l0))
if l==0{f=i
goto c
}
y= *_i32(a,uint32(l))
f=y
c:if f==0{goto e
}
g= *_i32(a,uint32(f)+40)
if g!=0{goto f
}
x=0
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=x
return 0
e:Fn1428(m,11,1)
a=m.M
z=m.ExcPending
if z==0{return-1
}
return 0
f:n=0
if g==n{goto h
}
o=int32(*_u8(a,uint32(g)))
if o==0{goto i
}
b=g
c=o
p=n
j:q=b+1
if 0<=base.I32_extend8_s(c){d=q
goto b
}
h= -1
A=int32(*_i8(a,uint32(q)))
if-65<A{e=h
goto a
}
r=b+2
s=224
if c&s!=s{d=r
goto b
}
B=int32(*_i8(a,uint32(r)))
if-65<B{e=h
goto a
}
t=240
if c&t==t{goto k
}
d=b+3
b:j=p+1
u=int32(*_u8(a,uint32(d)))
if u!=0{b=d
c=u
p=j
goto j
}
v=0
if v<j{goto l
}
w=v
m:e=w
a:k=e
d:x=base.I64_extend_i32_s(k)
goto g
h:k= -1
goto d
i:k=0
goto d
k:if c&248!=240{e=h
goto a
}
C=int32(*_i8(a,uint32(b)+3))
if-65<C{e=h
goto a
}
d=b+4
goto b
l:w=j
goto m
}
func Fn1410(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,e,i,j,k,b,c,f,l,d,n,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
e=Fn15381(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e==0{goto e
}
k= *_i32(a,uint32(l0)+16)
b=k-16
c=0
if b==c{d=c
goto b
}
f= *_i32(a,uint32(b))
if f==0{d=c
goto b
}
l= *_i32(a,uint32(f))
d=l
b:if d!=0{goto f
}
c:Fn443(m,b,e,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:Fn448(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
goto c
}
func Fn1428(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=l0-1
if uint32(c)<=15{goto a
}
b=8650395
b:if l1!=0{goto c
}
Fn420(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return
a:d= *_i32(a,uint32(c<<2)+uint32(_consts[20]))
b=d
goto b
c:e= *(*int32)(unsafe.Add(a,_consts[21]))
f=Fn11970(m,e,b,base.I64_extend_i32_u(l0))
a=m.M
g=m.ExcPending
if g==0{return
}
d:return
}
func Fn1549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,d,e,c,f,g,h int32
a=Fn1792(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+36))
c=Fn1550(m,e,a,a,l2,l3,0,l4)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(l1)))=a
return 0
a:return 0
b:return 4
c:Fn1799(m,l4,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn15366(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
return c
}
func Fn1596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,i,j,k,d,l int32
_=i
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
if e==0{c=b
goto a
}
f= *_i32(a,uint32(e))
c=f
a:if c==0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[22]))
i=Fn11547(m,l1,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l1))
d=0
Fn1672(m,l0,k-16,d,d,d,10399728)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return 0
c:Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g==0{return-1
}
b:return 0
}
func Fn1597(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,i,j,k,d,l int32
_=i
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
if e==0{c=b
goto a
}
f= *_i32(a,uint32(e))
c=f
a:if c==0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[23]))
i=Fn11547(m,l1,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l1))
d=0
Fn1672(m,l0,k-16,d,d,d,10399728)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return 0
c:Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g==0{return-1
}
b:return 0
}
func Fn1662(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=i
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h
i=Fn11991(m,0,0,8547529,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+16
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto c
}
b:return
}
func Fn1663(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=i
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h
i=Fn11991(m,0,0,8547427,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+16
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto c
}
b:return
}
func Fn1740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,r,k,f,l,b,c,n,s,t,o,g,p,h,i int32
var u,v int32
var q,w,x,j,y int64
_=w
d= *_i32(a,uint32(l0-8))
if d!=0{goto d
}
e:u=Fn13568(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
return u
g:if l3!=0{goto h
}
i:return 0
d:q= *_i64(a,uint32(l1)+8)
if q==0{goto j
}
j=q
k:e= *_i32(a,uint32(d)+16)
r= *_i32(a,uint32(d)+12)
k= *_i32(a,uint32(e+(r|base.I32_wrap_i64(j))<<2))
if k== -1{goto l
}
f=k+e
l= *_i32(a,uint32(f)+24)
if l==l1{h=f
goto b
}
b=f
c=l
m:y= *_i64(a,uint32(b)+16)
if y!=j{goto a
}
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l1)+16)
if n!=s{goto a
}
t=Fn37983(m,c+20,l1+20,n)
a=m.M
if t==0{h=b
goto b
}
a:o= *_i32(a,uint32(b)+12)
if o== -1{goto n
}
g=o+e
p= *_i32(a,uint32(g)+24)
if p!=l1{b=g
c=p
goto m
}
h=g
b:i=h
c:if i!=0{goto g
}
goto e
j:w=Fn13772(m,l1)
a=m.M
x= *_i64(a,uint32(l1)+8)
j=x
goto k
l:i=0
goto c
n:i=0
goto c
f:return 0
h: *_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto i
}
func Fn1745(m*base.Module,l0 int32)int32{a:=m.M
var d,f,e,b,g,h,c,i,j int32
d=Fn1744(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
e=d-16
b=e- -64
g=int32(*_u8(a,uint32(b)+8))
if g!=0{goto b
}
c:c=Fn1440(m,e,0)
a=m.M
i=int32(*_u8(a,uint32(c)+8))
if i!=0{goto d
}
e:return d
a:return 0
b:Fn13803(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto c
d:Fn13803(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c)+8)=0
goto e
}
func Fn1771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,c int32
if l0==0{goto a
}
if l1==0{goto a
}
d= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l0)+32)
if d!=e{goto a
}
f= *_i32(a,uint32(l1)+4)
if f==9{goto b
}
b=l0
c:if b==l1{goto d
}
c= *_i32(a,uint32(b)+20)
if c!=0{b=c
goto c
}
a:return 0
b:return-1
d:return-1
}
func Fn1785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j int32
if l1!=0{goto c
}
c=0
d:b=Fn15437(m,l0,l2,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
f= *_i32(a,uint32(b)+4)
if f==16{goto b
}
g= *_i32(a,uint32(b)+12)
Fn1767(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:i=Fn15420(m,l0,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
c:d= *_i32(a,uint32(l1)+8)
c=d
goto d
a:return 0
}
func Fn1796(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,o,p,h,q,i,r,j,k,d,s,l,f,c,n int32
var t,u,v,w int32
var e,x,y int64
b= *_i32(a,uint32(l0)+72)
if b==0{goto c
}
e=base.I64_rotl(base.I64_extend_i32_u(l1),int64(60))
g=0
o=int32(*_u8(a,uint32(b)+8))
if o&4!=0{goto f
}
i= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(i+(r|base.I32_wrap_i64(e))<<2))
if j== -1{f=g
goto a
}
k=j
g:d=k+i
y= *_i64(a,uint32(d)+16)
if y!=e{goto d
}
s= *_i32(a,uint32(d)+24)
if s!=0{goto d
}
c=d
e:if c==0{goto c
}
n= *_i32(a,uint32(c))
t= *_i32(a,uint32(l0)+72)
Fn13308(m,t,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
Fn1799(m,l0,n)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn15359(m,n)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c:return
a:c=f
goto e
f:x=int64(*_u32(a,uint32(b)+20))
if uint64(e)<uint64(x){goto h
}
i:c=0
goto e
h:p= *_i32(a,uint32(b)+16)
h=p+base.I32_wrap_i64(e)<<4
q=int32(*_u8(a,uint32(h)+8))
if q!=0{f=h
goto a
}
goto i
j:f=g
goto a
d:l= *_i32(a,uint32(d)+12)
if l!= -1{k=l
goto g
}
goto j
b:return
}
func Fn1833(m*base.Module,l0 int32){a:=m.M
var F,c,G,j,d,i,H,I,k,l,J,x,K,n,o,L int32
var y,f,b,g,N,z,O,p,q,P,A,Q,r,s,R,B int32
var e,C,S,T,t,u,U,D,v,w,V,E,h int32
F= *_i32(a,uint32(l0)+48)
c=F-80
Fn1813(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
j=l0+80
d= *_i32(a,uint32(l0)+80)
i= *_i32(a,uint32(c)+20)
H=int32(*_u8(a,uint32(c)+8))
if H&4!=0{goto f
}
if uint32(i)<=uint32(d){f=d
goto c
}
K= *_i32(a,uint32(c)+16)
n=K+d<<5+8
o=d
g:L=int32(*_u8(a,uint32(n)))
if L!=0{f=o
goto c
}
y=o+1
if i!=y{n=n+32
o=y
goto g
}
h:f=i
c:if d!=f{goto i
}
b= *_i32(a,uint32(c)+20)
g= *_i32(a,uint32(j))
N= *_i32(a,uint32(c)+8)
z=N&4
if z!=0{goto j
}
if uint32(b)<=uint32(g){goto a
}
Q= *_i32(a,uint32(c)+16)
r=g
s=Q+g<<5+8
k:R=int32(*_u8(a,uint32(s)))
if R!=0{e=r
goto d
}
B=r+1
if b!=B{r=B
s=s+32
goto k
}
a:return
e:return
f:if uint32(i)<=uint32(d){f=d
goto c
}
I= *_i32(a,uint32(c)+16)
k=I+d<<4+8
l=d
l:J=int32(*_u8(a,uint32(k)))
if J!=0{f=l
goto c
}
x=l+1
if i!=x{k=k+16
l=x
goto l
}
goto h
i: *_i32(a,uint32(j))=f
return
d:if uint32(b)<=uint32(e){goto a
}
C=b-1
if z!=0{goto m
}
if e==C{h=b
goto b
}
T= *_i32(a,uint32(c)+16)
v=T+e<<5+40
w=e+1
n:V=int32(*_u8(a,uint32(v)))
if V==0{goto o
}
h=w
b: *_i32(a,uint32(j))=h
goto a
j:if uint32(b)<=uint32(g){goto a
}
O= *_i32(a,uint32(c)+16)
p=g
q=O+g<<4+8
p:P=int32(*_u8(a,uint32(q)))
if P!=0{e=p
goto d
}
A=p+1
if b!=A{p=A
q=q+16
goto p
}
goto a
q:t=S+e<<4+24
u=e+1
r:U=int32(*_u8(a,uint32(t)))
if U==0{goto s
}
h=u
goto b
m:if e==C{h=b
goto b
}
S= *_i32(a,uint32(c)+16)
goto q
s:D=u+1
if D!=b{t=t+16
u=D
goto r
}
h=b
goto b
o:E=w+1
if E!=b{v=v+32
w=E
goto n
}
h=b
goto b
}
func Fn1853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c= *_i32(a,uint32(l1))
if c!=0{goto c
}
d:i= *_i32(a,uint32(l1)+4)
j=Fn15573(m,l0,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
c:d= -1
e=Fn15573(m,l0,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<0{b=d
goto b
}
g=Fn15539(m,l0,1,9362624)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g<0{b=d
goto b
}
goto d
a:return 0
}
func Fn1911(m*base.Module,l0 int32)int32{var a,b,c,d,e,f,g int32
if 8<=uint32(l0){a=1
b=l0-a
c=int32(uint32(b)>>(uint(a)%32))|b
d=int32(uint32(c)>>2)|c
e=int32(uint32(d)>>4)|d
f=int32(uint32(e)>>8)|e
g=int32(uint32(f)>>16)|f+a
}else{g=8
}
return g
}
func Fn1913(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,g,h,i,c int32
var j,k,d int64
e=m.G0
a=e-16
m.G0=a
f=Fn13684(m,a,l0,l1)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
c=0
c:m.G0=a+16
return c
a:return 0
b:h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+8)))
if h==4{goto d
}
k=Fn13641(m,a,0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
d=k
e:c=base.I32_wrap_i64(d)
goto c
d:j= *(*int64)(unsafe.Add(b,uint32(a)))
d=j
goto e
}
func Fn1932(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
var g,h,i int64
c=0
if l1<0{b=c
goto a
}
g= *_i64(a,uint32(l0)+32)
if g<=l1{b=c
goto a
}
d= *_i32(a,uint32(l0))
h= *_i64(a,uint32(l0)+8)
i= *_i64(a,uint32(l0)+16)
e=Fn1915(m,d+base.I32_wrap_i64((h-1)&(i+l1))<<4,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
b=base.B2i32(e!=0)
a:return b
b:return 0
}
func Fn1964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(e)+8)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1))
Fn1955(m,i,g,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn1977(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,d,i,b,e,j,k,c int32
f= *_i32(a,uint32(l0))
g=Fn1942(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=Fn1943(m,f,l1,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=0{goto c
}
b=0
d:if b!=0{c=b
goto b
}
if l2!=0{c=l2
goto b
}
e=0
j= *(*int32)(unsafe.Add(a,_consts[24]))
Fn1920(m,j,9001928,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=e
b:return c
a:return 0
c:b=d+16
goto d
}
func Fn1985(m*base.Module,l0 int32){a:=m.M
var c,f,b,d,g,h,e,i,j,k,l int32
c=0
f= *_i32(a,uint32(l0)+8)
if f!=0{goto b
}
c:j= *_i32(a,uint32(l0))
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:b=c
d=c
d:g= *_i32(a,uint32(l0))
Fn13803(m,g+b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e=d+1
i= *_i32(a,uint32(l0)+8)
if uint32(e)<uint32(i){b=b+16
d=e
goto d
}
goto c
a:return
}
func Fn1990(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0)+64)
g= *_i32(a,uint32(f)+8)
h=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+4)
Fn1987(m,e,h,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn2020(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,c,g,h,i int32
d= *_i32(a,uint32(l0)+84)
Fn1923(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+80)
f= *_i32(a,uint32(b))
c=f-1
*_i32(a,uint32(b))=c
if c==0{goto c
}
h= *_i32(a,uint32(b)+4)
if h&-1008==0{goto d
}
b:return
a:return
c:Fn13596(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
d:Fn13207(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn2057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,h,i,d,e int32
c=0
f= *_i32(a,uint32(l0-8))
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b)+12)
if g==c{d=c
e=0
}else{h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b))
d=h<<1
e=i
}
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=e
return 0
}
func Fn2073(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,b,g,d,h,i,e,j,k int32
var l,n,o,p,q,r,s,t int64
f=m.G0
c=f-16
m.G0=c
b=l0-80
g= *_i32(a,uint32(b))
d=1
*_i32(a,uint32(l1))=d
h=int32(*_u8(a,uint32(b)+76))
if h==d{l= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[25]))=l
n= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[26]))=n
o= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[27]))=o
p= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[28]))=p
q= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[29]))=q
r= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[30]))=r
s= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[31]))=s
t= *_i64(a,uint32(b)+64)
*(*int64)(unsafe.Add(a,_consts[32]))=t
i= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[33]))=i
e=1263
}else{e=1262
}
Fn1991(m,g,c,e)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k= *_i32(a,uint32(c))
m.G0=c+16
return k
}
func Fn2140(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-8))
b=Fn1974(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:h=Fn2014(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
return
}
func Fn2167(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-8))
b=Fn1974(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:h=Fn1997(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
return
}
func Fn2264(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,b,c,d,e,f,g int32
if l2!=0{goto a
}
b:return 0
a:a=l0
b=l1
c=l2
c:d=int32(*(*int8)(unsafe.Add(h,uint32(a))))
e=int32(*(*uint16)(unsafe.Add(h,uint32(b))))
if d!=e{goto d
}
f=1
g=c-f
if g!=0{a=a+f
b=b+2
c=g
goto c
}
goto b
d:return d&255-e
}
func Fn2310(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,a int32
if l1==0{a=l0
}else{b=l0-7
if 53<uint32(b&255){a=l0
}else{if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(b))%64)))&1==0{a=l0
}else{c=int32(*(*uint8)(unsafe.Add(d,uint32(b&255)+uint32(_consts[34]))))
a=c
}
}
}
return a
}
func Fn2436(m*base.Module,l0 int32){a:=m.M
var b,c,d,f,g,e,h,i int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:d= *_i32(a,uint32(c)+16)
if d!=0{goto d
}
e=c
e:Fn11415(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=0
goto c
d:Fn11415(m,d)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(b))
e=g
goto e
}
a:return
}
func Fn2481(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,g,b int32
_=f
d=l1
c= *_i32(a,uint32(l0)+32)
if c==8192{goto a
}
b=c
b: *_u8(a,uint32(l0+b)+36)=uint8(d)
*_i32(a,uint32(l0)+32)=b+1
return
a:e= *_i32(a,uint32(l0)+28)
f=Fn11217(m,e,l0+36,8192)
a=m.M
g=m.ExcPending
if g==0{b=0
goto b
}
return
}
func Fn2574(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,c,g,d int32
e=m.G0
a=e-16
m.G0=a
if l0!=0{goto a
}
d=0
b:m.G0=a+16
return d
a:if 34<uint32(l0){goto c
}
f= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[35])))
c=f
d: *(*int32)(unsafe.Add(b,uint32(a)+4))=c
*(*int32)(unsafe.Add(b,uint32(a)))=l1
Fn2708(m,9740180,a)
b=m.M
g=m.ExcPending
if g!=0{goto e
}
d=1
goto b
c:c=8650082
goto d
e:return 0
}
func Fn2607(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var d,o,h,i,p,q,r,s,b,e,t,j,k,u,v,w float64
var x,c float64
var y,f,l,z,A,g,n,B int32
d=base.F64_mul(l0,float64(6.283185307179586))
y=m.G0
f=y-16
m.G0=f
l=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32))&2147483647
if uint32(l)<=1072243195{if uint32(l)<1044816030{b=float64(1)
}else{o=Fn37863(m,d,float64(0))
a=m.M
b=o
}
}else{if 2146435072<=uint32(l){b=base.F64_sub(d,d)
}else{z=Fn37864(m,d,f)
a=m.M
h= *_f64(a,uint32(f)+8)
i= *_f64(a,uint32(f))
switch z&3-1{case 0:q=Fn37865(m,i,h,1)
a=m.M
b=base.F64_neg(q)
case 1:r=Fn37863(m,i,h)
a=m.M
b=base.F64_neg(r)
case 2:s=Fn37865(m,i,h,1)
a=m.M
b=s
default:p=Fn37863(m,i,h)
a=m.M
b=p
}
}
}
m.G0=f+16
e=base.F64_mul(l0,float64(3.141592653589793))
A=m.G0
g=A-16
m.G0=g
n=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(n)<=1072243195{if uint32(n)<1044816030{c=float64(1)
}else{t=Fn37863(m,e,float64(0))
a=m.M
c=t
}
}else{if 2146435072<=uint32(n){c=base.F64_sub(e,e)
}else{B=Fn37864(m,e,g)
a=m.M
j= *_f64(a,uint32(g)+8)
k= *_f64(a,uint32(g))
switch B&3-1{case 0:v=Fn37865(m,k,j,1)
a=m.M
c=base.F64_neg(v)
case 1:w=Fn37863(m,k,j)
a=m.M
c=base.F64_neg(w)
case 2:x=Fn37865(m,k,j,1)
a=m.M
c=x
default:u=Fn37863(m,k,j)
a=m.M
c=u
}
}
}
m.G0=g+16
return base.F64_add(base.F64_mul(b,float64(0.07999999821186066)),base.F64_add(base.F64_mul(c,float64(0.5)),float64(0.41999998688697815)))
}
func Fn2627(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var c,i,e,f,j,k,l,n,b,h float64
var o,d,g,p int32
if base.F64_le(base.F64_abs(l0),float64(1))!=0{c=base.F64_mul(l0,float64(3.141592653589793))
o=m.G0
d=o-16
m.G0=d
g=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(g)<=1072243195{if uint32(g)<1044816030{b=float64(1)
}else{i=Fn37863(m,c,float64(0))
a=m.M
b=i
}
}else{if 2146435072<=uint32(g){b=base.F64_sub(c,c)
}else{p=Fn37864(m,c,d)
a=m.M
e= *_f64(a,uint32(d)+8)
f= *_f64(a,uint32(d))
switch p&3-1{case 0:k=Fn37865(m,f,e,1)
a=m.M
b=base.F64_neg(k)
case 1:l=Fn37863(m,f,e)
a=m.M
b=base.F64_neg(l)
case 2:n=Fn37865(m,f,e,1)
a=m.M
b=n
default:j=Fn37863(m,f,e)
a=m.M
b=j
}
}
}
m.G0=d+16
h=base.F64_mul(base.F64_add(b,float64(1)),float64(0.5))
}else{h=float64(0)
}
return h
}
func Fn2632(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0)+32)
Fn11415(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
c= *_i32(a,uint32(b))
if c==0{goto b
}
e= *_i32(a,uint32(b)+20)
if e==0{goto b
}
Fn11415(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b))=0
b: *_i64(a,uint32(b)+4)=0
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn2646(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,l1,int32(uint32(l0)>>8)&255)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1)+8)
m.T0[g].(func(*base.Module,int32,int32))(m,l1,l0&255)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn2651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,h,i,e,j,f,k,b int32
c=0
g= *_i32(a,uint32(l1))
d=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if d== -1{b=c
goto a
}
i= *_i32(a,uint32(l1))
e=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if e== -1{b=c
goto a
}
f=1
if l0==0{b=f
goto a
}
k=e<<8|d
*_u16(a,uint32(l0))=uint16(k)
b=f
a:return b
b:return 0
}
func Fn2673(m*base.Module,l0 int32,l1 float64,l2 float64)int32{a:=m.M
var b,c int64
b=0
*_i64(a,uint32(l0)+8)=b
c=4607182418800017408
*_i64(a,uint32(l0))=c
*_i64(a,uint32(l0)+16)=b
*_f64(a,uint32(l0)+40)=l2
*_f64(a,uint32(l0)+32)=l1
*_i64(a,uint32(l0)+24)=c
return 1
}
func Fn2686(m*base.Module,l0 int32,l1 int32)int32{var b,d,a,e,c int32
b=9722731
if l0<=0{a=b
goto a
}
if l1<=0{a=b
goto a
}
d=base.I32_div_u_s(int32(2147483647),l1)
if uint32(l0)<=uint32(d){c=0
goto b
}
a=9722834
a:Fn2709(m,4,a,0)
e=m.ExcPending
if e!=0{goto c
}
c=1
b:return c
c:return 0
}
func Fn2707(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
_=h
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
d=Fn13849(m,b+12,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(l0)+12)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+12)
Fn11415(m,j)
a=m.M
k=m.ExcPending
if k==0{m.G0=b+16
return
}
a:return
}
func Fn2708(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,e,f,a,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
c= *(*int32)(unsafe.Add(b,_consts[36]))
if c!=0{goto b
}
c:m.G0=a+16
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.T0[c].(func(*base.Module,int32,int32,int32))(m,4,l0,g)
b=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn2751(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if d!=e{b=c
}else{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+4)
if f!=g{b=c
}else{h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l1)+8)
if h!=i{b=c
}else{j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l1)+12)
b=base.B2i32(j==k)
}
}
}
return b
}
func Fn2861(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,h,e,f,g int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if l2!=0{a=l1
d=c
for{h=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
e=h^d*16777619
f=a+1
if uint32(f)<uint32(l1+l2){a=f
d=e
continue
}
break
break
}
g=e
}else{g=c
}
*(*int32)(unsafe.Add(b,uint32(l0)))=g
return
}
func Fn2863(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,h,e,f,g int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if l2!=0{a=l1
d=c
for{h=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
e=(d^h)*16777619
f=a+1
if uint32(f)<uint32(l1+l2){a=f
d=e
continue
}
break
break
}
g=e
}else{g=c
}
*(*int32)(unsafe.Add(b,uint32(l0)))=g
return
}
func Fn2865(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,d,h,e,f int64
var a,g int32
c= *(*int64)(unsafe.Add(b,uint32(l0)))
if l2!=0{a=l1
d=c
for{h=int64(*(*uint8)(unsafe.Add(b,uint32(a))))
e=h^d*1099511628211
g=a+1
if uint32(g)<uint32(l1+l2){a=g
d=e
continue
}
break
break
}
f=e
}else{f=c
}
*(*int64)(unsafe.Add(b,uint32(l0)))=f
return
}
func Fn2867(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,d,h,e,f int64
var a,g int32
c= *(*int64)(unsafe.Add(b,uint32(l0)))
if l2!=0{a=l1
d=c
for{h=int64(*(*uint8)(unsafe.Add(b,uint32(a))))
e=(d^h)*1099511628211
g=a+1
if uint32(g)<uint32(l1+l2){a=g
d=e
continue
}
break
break
}
f=e
}else{f=c
}
*(*int64)(unsafe.Add(b,uint32(l0)))=f
return
}
func Fn2873(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,c,f,d,a int32
if l1!=2{a= -1
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=Fn3001(m,l0,l2,9407563)
b=m.M
if c!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(e)+72)))
if 32<=uint32(f){d= -2000
}else{d=0
}
a=d
}
}
return a
}
func Fn2909(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,c,f,d,a int32
if l1!=2{a= -1
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=Fn3001(m,l0,l2,9479713)
b=m.M
if c!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(e)+80)))
if 16<=uint32(f){d= -2000
}else{d=0
}
a=d
}
}
return a
}
func Fn2951(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b int32
var e,f,g,h int64
d=m.G0
c= -64
b=d+c
m.G0=b
Fn2950(m,b,l1)
a=m.M
e= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=e
f= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=f
g= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=g
h= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=h
m.G0=b-c
return
}
func Fn2952(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e int32
var f,g,h int64
d=m.G0
c= -64
b=d+c
m.G0=b
Fn2950(m,b,l1)
a=m.M
e= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+24)=e
f= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=f
g= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=g
h= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=h
m.G0=b-c
return
}
func Fn2966(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
base.MemoryFill(m,l0+24,int32(0),int32(80))
*_i64(a,uint32(l0)+16)= -1110518062304271993
*_i64(a,uint32(l0)+8)= -81985529216486896
*_i64(a,uint32(l0))=81985529216486895
b=1
*_u8(a,uint32(l0)+100)=uint8(b)
return
}
func Fn2972(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,c,f,d,a int32
if l1!=2{a= -1
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=Fn3001(m,l0,l2,8805131)
b=m.M
if c!=0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(e)+96))
if 64<=uint32(f){d= -2000
}else{d=0
}
a=d
}
}
return a
}
func Fn2981(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int64
b= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l2)+40)=b
c= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l2)+32)=c
d= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=d
e= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=e
f= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=f
g= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=g
return 0
}
func Fn2982(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,c,f,d,a int32
if l1!=2{a= -1
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=Fn3001(m,l0,l2,8794541)
b=m.M
if c!=0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(e)+40))
if 16<=uint32(f){d= -2000
}else{d=0
}
a=d
}
}
return a
}
func Fn2987(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var e,c,f,d,a int32
if l1!=2{a= -1
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=Fn3001(m,l0,l2,8685600)
b=m.M
if c!=0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(e)+72))
if 32<=uint32(f){d= -2000
}else{d=0
}
a=d
}
}
return a
}
func Fn3055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l1)+16)
if uint32(d)<=63{goto a
}
c= -1
b:return c
a:if l5&20!=0{goto c
}
d:if l1!=0{goto e
}
b=0
f: *_i32(a,uint32(l2+l3))=b
c=0
goto b
c:Fn10898(m,8437640,8192,9043985,0)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return 0
e:b=l1+20
goto f
}
func Fn3056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l1)+16)
if uint32(d)<=63{goto a
}
c= -1
b:return c
a:if l5&20!=0{goto c
}
d:if l1!=0{goto e
}
b=0
f: *_i32(a,uint32(l2+l3))=b
c=0
goto b
c:Fn10898(m,8437640,8192,9043942,0)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return 0
e:b=l1+20
goto f
}
func Fn3057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l1)+16)
if uint32(d)<=63{goto a
}
c= -1
b:return c
a:if l5&20!=0{goto c
}
d:if l1!=0{goto e
}
b=0
f: *_i32(a,uint32(l2+l3))=b
c=0
goto b
c:Fn10898(m,8437640,8192,9044027,0)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return 0
e:b=l1+20
goto f
}
func Fn3094(m*base.Module,l0 int32){a:=m.M
var g,b,d,e,h,i,f,c,j,k,l int32
if l0!=0{goto a
}
b:return
a:g=m.G0
b=g-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
e=b+12
h= *_i32(a,uint32(e))
if h<=d{goto c
}
d:c=0
e:if c!=0{goto f
}
g:m.G0=b+16
goto b
c:if l0!=0{goto h
}
f=1
i: *_i32(a,uint32(e))=f
goto d
h:i= *_i32(a,uint32(l0)+4)
if i==657779934{c=l0
goto e
}
f=3
goto i
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l==0{goto g
}
return
}
func Fn3171(m*base.Module,l0 int32){a:=m.M
var e,c,f,b,d,g,h int32
Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c= *_i32(a,uint32(l0-8))
if c!=0{goto c
}
d:b=l0-32
if b!=0{goto e
}
f:return
a:return
c:Fn11415(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto d
e:d= *_i32(a,uint32(b)+8)
if d!=0{goto g
}
b: *_i32(a,uint32(b)+8)=0
Fn3096(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto f
g:Fn32794(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn3176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,a,e,f,c,g int32
_=e
d=m.G0
a=d-1040
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
e=Fn11087(m,a+16,1024,l2,l3)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0!=0{goto b
}
c=0
c:Fn3102(m,c,l1,a+16)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+1040
return
}
a:return
b:c=l0+48
goto c
}
func Fn3196(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=Fn3098(m,f-8)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=1
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
c: *_i32(a,uint32(l1))=b
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto d
}
c=262
e: *_i32(a,uint32(l1)+8)=c
return
d:c=6
goto e
}
func Fn3275(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h+20
Fn13876(m,0,9082095,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c:m.G0=b+16
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto c
}
b:return
}
func Fn3317(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
_=i
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d)+8)
f=m.T0[e].(func(*base.Module,int32)int32)(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==28247130{goto b
}
b=27982168
c:h= *_i32(a,uint32(b))
i=Fn11547(m,l0,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(l0))
Fn3096(m,c-16)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(c-8))=l1
return
}
a:return
b:b=27982172
goto c
}
func Fn3555(m*base.Module,l0 int32){a:=m.M
var c int64
var d,e,b,f int32
c= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=c+1
d=int32(*_u8(a,uint32(l0)+104))
if d!=0{goto a
}
b:b= *_i32(a,uint32(l0)+112)
if b!=0{goto c
}
d:return
a:Fn13803(m,l0+96)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+104)=0
goto b
}
e:return
c:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
*_i32(a,uint32(l0)+112)=0
goto d
}
func Fn3573(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c int32
var h int64
d=m.G0
b=d-16
m.G0=b
Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn3572(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h=int64(*_i32(a,uint32(b)+12))
*_i64(a,uint32(l1))=h
c=4
c: *_i32(a,uint32(l1)+8)=c
m.G0=b+16
return
a:return
b:c=1
goto c
}
func Fn3579(m*base.Module,l0 int32,l1 int32){e:=m.M
var A,i,B,C,D,d,E,l,F,G,H,j,g,b,a,h int32
var n,I,o,p,q int32
var r,s,t,u,v,w,x,y,z,c,k,f float64
A=m.G0
i=A-16
m.G0=i
Fn3096(m,0)
e=m.M
B=m.ExcPending
if B!=0{goto e
}
C=Fn3572(m,l0,i+12)
e=m.M
D=m.ExcPending
if D!=0{goto e
}
if C== -1{goto f
}
d= *(*int32)(unsafe.Add(e,uint32(i)+12))
r=float64(-1.23456789e+08)
if uint32(d)<=55295{goto g
}
if uint32(d)<=65535{goto h
}
if 1114111<uint32(d){j=4756
goto c
}
G=int32(*(*uint16)(unsafe.Add(e,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[37]))))
H=int32(*(*uint16)(unsafe.Add(e,uint32(int32(uint32(d)>>4)&126+G<<1)+uint32(_consts[38]))))
j=d&31+H<<2
c:g=int32(*(*uint16)(unsafe.Add(e,uint32(j<<1)+uint32(_consts[38]))))
b=int32(uint32(g)>>6)
if b==0{k=r
goto d
}
if uint32(g)<=703{goto i
}
if uint32(g)<=1343{goto j
}
if uint32(g)<=11263{goto k
}
if uint32(g)<=30719{goto l
}
if uint32(g)<=49151{goto m
}
if uint32(g)<=51455{goto n
}
if uint32(g)<=52991{goto o
}
if 54015<uint32(g){k=r
goto d
}
p=1
k=base.F64_div(base.F64_convert_i32_u(b<<(uint(p)%32)&6|p),base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
d:f=k
a: *(*float64)(unsafe.Add(e,uint32(l1)))=f
q=5
p: *(*int32)(unsafe.Add(e,uint32(l1)+8))=q
m.G0=i+16
return
e:return
f:q=1
goto p
g:E=int32(*(*uint16)(unsafe.Add(e,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[38]))))
j=d&31+E<<2
goto c
h:if uint32(d)<56320{goto q
}
l=0
r:F=int32(*(*uint16)(unsafe.Add(e,uint32(int32(uint32(d)>>4)&268435454+l)+uint32(_consts[38]))))
j=d&31+F<<2
goto c
q:l=640
goto r
i:f=base.F64_convert_i32_u(b-1)
goto a
j:f=base.F64_convert_i32_u(b-11)
goto a
k:f=base.F64_convert_i32_u(b-21)
goto a
l:f=base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12),base.F64_convert_i32_u(b&15+1))
goto a
m:s=base.F64_convert_i32_u(int32(uint32(b)>>5)-14)
a=b&31
if uint32(a)<2{goto s
}
t=base.F64_mul(s,float64(10000))
if uint32(a)<6{c=t
h=a-2
goto b
}
u=base.F64_mul(t,float64(10000))
if uint32(a)<10{c=u
h=a-6
goto b
}
v=base.F64_mul(u,float64(10000))
if uint32(a)<14{c=v
h=a-10
goto b
}
w=base.F64_mul(v,float64(10000))
if uint32(a)<18{c=w
h=a-14
goto b
}
x=base.F64_mul(w,float64(10000))
if uint32(a)<22{c=x
h=a-18
goto b
}
y=base.F64_mul(x,float64(10000))
if uint32(a)<26{c=y
h=a-22
goto b
}
z=base.F64_mul(y,float64(10000))
if uint32(a)<30{c=z
h=a-26
goto b
}
c=base.F64_mul(z,float64(10000))
h=a-30
b:switch h-1{case 0:case 1:goto t
case 2:goto u
default:k=c
goto d
}
f=base.F64_mul(c,float64(10))
goto a
t:f=base.F64_mul(c,float64(100))
goto a
u:f=base.F64_mul(c,float64(1000))
goto a
s:c=s
h=a+2
goto b
n:n=2
I= *(*int32)(unsafe.Add(e,uint32(b&3<<(uint(n)%32))+uint32(_consts[39])))
f=base.F64_convert_i32_u(I*(int32(uint32(b)>>(uint(n)%32))-191))
goto a
o:o=1
f=base.F64_div(base.F64_convert_i32_u(b<<(uint(o)%32)&6|o),base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
goto a
}
func Fn3582(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,d,j,e int32
f=m.G0
b=f-16
m.G0=b
Fn3096(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn3572(m,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
c= *_i32(a,uint32(b)+12)
if uint32(c)<1114112{goto c
}
d=c
d:j=Fn35193(m,26081620,d)
a=m.M
*_i64(a,uint32(l1))=base.I64_extend_i32_s(j)
e=4
e: *_i32(a,uint32(l1)+8)=e
m.G0=b+16
return
a:return
b:e=1
goto e
c:d=int32(uint32(c)>>4)
goto d
}
func Fn3600(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,s,g int32
var h int32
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
if 1114111<uint32(a){d=6052
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[40]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[41]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[41]))))
s= *(*int32)(unsafe.Add(b,uint32(r<<2)+uint32(_consts[42])))
if s&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[41]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[41]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3601(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,c,i,j,k,a,l,e,n,o,p,d,q,f,g int32
h=m.G0
c=h-16
m.G0=c
Fn3096(m,0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=Fn3572(m,l0,c+12)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[38]))))
d=a&31+p<<2
a:q=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if q&31==2{goto f
}
f=2
g:g=f
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=g
m.G0=c+16
return
b:return
c:g=1
goto h
d:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+l<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
i:e=640
goto j
f:f=3
goto g
}
func Fn3604(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,c,i,j,k,a,l,e,n,o,p,d,q,f,g int32
h=m.G0
c=h-16
m.G0=c
Fn3096(m,0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=Fn3572(m,l0,c+12)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[38]))))
d=a&31+p<<2
a:q=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if q&31==9{goto f
}
f=2
g:g=f
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=g
m.G0=c+16
return
b:return
c:g=1
goto h
d:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+l<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
i:e=640
goto j
f:f=3
goto g
}
func Fn3607(m*base.Module,l0 int32,l1 int32){b:=m.M
var j,c,k,l,n,a,f,o,g,p,q,r,d,s,e,h int32
var i int32
j=m.G0
c=j-16
m.G0=c
Fn3096(m,0)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l=Fn3572(m,l0,c+12)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto d
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
f=1
if base.B2i32(uint32(a-97)<4294967270)&base.B2i32(uint32(a-65)<=37)!=0{e=f
goto c
}
if base.B2i32(uint32(a-65345)<4294967270)&base.B2i32(uint32(a-65313)<=37)!=0{e=f
goto c
}
if uint32(a)<=55295{goto e
}
if uint32(a)<=65535{goto f
}
if 1114111<uint32(a){d=4756
goto a
}
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
r=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[38]))))
d=a&31+r<<2
a:s=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
e=base.B2i32(s&31==9)
c:if e!=0{goto g
}
h=2
h:i=h
i: *(*int32)(unsafe.Add(b,uint32(l1)+8))=i
m.G0=c+16
return
b:return
d:i=1
goto i
e:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
f:if uint32(a)<56320{goto j
}
g=0
k:p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[38]))))
d=a&31+p<<2
goto a
j:g=640
goto k
g:h=3
goto h
}
func Fn3610(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,r,f,g,h int32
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
if uint32(a)<=159{goto d
}
if uint32(a)<=55295{goto e
}
if uint32(a)<=65535{goto f
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
f=base.B2i32(r&31==12)
g:if f!=0{goto h
}
g=2
i:h=g
j: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto j
d:f=base.B2i32(a==9)|base.B2i32(a==32)
goto g
e:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
f:if uint32(a)<56320{goto k
}
e=0
l:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
k:e=640
goto l
h:g=3
goto i
}
func Fn3612(m*base.Module,l0 int32,l1 int32){b:=m.M
var j,c,k,l,n,a,f,o,g,p,q,r,d,s,e,h int32
var i int32
j=m.G0
c=j-16
m.G0=c
Fn3096(m,0)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l=Fn3572(m,l0,c+12)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto d
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
f=1
if uint32(a)<=55295{goto e
}
if uint32(a)<=65535{goto f
}
if 1114111<uint32(a){d=4756
goto a
}
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
r=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[38]))))
d=a&31+r<<2
a:s=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if f<<(uint(s)%32)&28672!=0{e=f
goto c
}
if 159<a{e=0
goto c
}
e=base.B2i32(a&-4==28)|base.B2i32(a==133)|base.B2i32(uint32(a-9)<5)
c:if e!=0{goto g
}
h=2
h:i=h
i: *(*int32)(unsafe.Add(b,uint32(l1)+8))=i
m.G0=c+16
return
b:return
d:i=1
goto i
e:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
f:if uint32(a)<56320{goto j
}
g=0
k:p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[38]))))
d=a&31+p<<2
goto a
j:g=640
goto k
g:h=3
goto h
}
func Fn3613(m*base.Module,l0 int32,l1 int32){b:=m.M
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
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(28672))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3614(m*base.Module,l0 int32,l1 int32){b:=m.M
var k,c,l,n,o,a,f,p,g,q,r,s,d,t,e,h int32
var i,j int32
k=m.G0
c=k-16
m.G0=c
Fn3096(m,0)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
n=Fn3572(m,l0,c+12)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
if n== -1{goto e
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
f=1
if uint32(a)<=55295{goto f
}
if uint32(a)<=65535{goto g
}
if 1114111<uint32(a){d=4756
goto a
}
r=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
s=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+r<<1)+uint32(_consts[38]))))
d=a&31+s<<2
a:t=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if f<<(uint(t)%32)&28672!=0{goto h
}
if 22<uint32(a-9){e=0
goto c
}
e=base.B2i32(uint32(a-28)<4294967282)
c:h=e
i:if h!=0{goto j
}
i=2
k:j=i
l: *(*int32)(unsafe.Add(b,uint32(l1)+8))=j
m.G0=c+16
return
b:return
e:j=1
goto l
f:p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+p<<2
goto a
g:if uint32(a)<56320{goto m
}
g=0
n:q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[38]))))
d=a&31+q<<2
goto a
m:g=640
goto n
h:if a==160{goto d
}
if a==8239{goto d
}
if a!=8199{e=f
goto c
}
d:h=0
goto i
j:i=3
goto k
}
func Fn3619(m*base.Module,l0 int32,l1 int32){b:=m.M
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
if 1114111<uint32(a){d=3796
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[43]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[44]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[44]))))
if int32(uint32(r)>>12)&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[44]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[44]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3620(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,d,e int32
f=m.G0
b=f-16
m.G0=b
Fn3096(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn3572(m,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+12)
c=1
k=Fn34921(m,j,c)
a=m.M
if int32(uint32(k)>>24)&c!=0{goto c
}
d=2
d:e=d
e: *_i32(a,uint32(l1)+8)=e
m.G0=b+16
return
a:return
b:e=1
goto e
c:d=3
goto d
}
func Fn3621(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,d,e int32
f=m.G0
b=f-16
m.G0=b
Fn3096(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn3572(m,l0,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+12)
c=1
k=Fn34921(m,j,c)
a=m.M
if int32(uint32(k)>>25)&c!=0{goto c
}
d=2
d:e=d
e: *_i32(a,uint32(l1)+8)=e
m.G0=b+16
return
a:return
b:e=1
goto e
c:d=3
goto d
}
func Fn3625(m*base.Module,l0 int32,l1 int32){b:=m.M
var g,c,h,i,j,a,k,e,l,n,o,d,p,f int32
g=m.G0
c=g-16
m.G0=c
Fn3096(m,0)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
i=Fn3572(m,l0,c+12)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=3796
goto a
}
n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[43]))))
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+n<<1)+uint32(_consts[44]))))
d=a&31+o<<2
a:p=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[44]))))
*(*int64)(unsafe.Add(b,uint32(l1)))=base.I64_extend_i32_u(p&31)
f=4
f: *(*int32)(unsafe.Add(b,uint32(l1)+8))=f
m.G0=c+16
return
b:return
c:f=1
goto f
d:k=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[44]))))
d=a&31+k<<2
goto a
e:if uint32(a)<56320{goto g
}
e=0
h:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[44]))))
d=a&31+l<<2
goto a
g:e=640
goto h
}
func Fn3626(m*base.Module,l0 int32,l1 int32){b:=m.M
var g,c,h,i,j,a,k,e,l,n,o,d,p,f int32
g=m.G0
c=g-16
m.G0=c
Fn3096(m,0)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
i=Fn3572(m,l0,c+12)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+n<<1)+uint32(_consts[38]))))
d=a&31+o<<2
a:p=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
*(*int64)(unsafe.Add(b,uint32(l1)))=base.I64_extend_i32_s(p&31)
f=4
f: *(*int32)(unsafe.Add(b,uint32(l1)+8))=f
m.G0=c+16
return
b:return
c:f=1
goto f
d:k=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+k<<2
goto a
e:if uint32(a)<56320{goto g
}
e=0
h:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+l<<2
goto a
g:e=640
goto h
}
func Fn3627(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,c int32
d=m.G0
b=d-16
m.G0=b
Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn3572(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h= *_i32(a,uint32(b)+12)
i=Fn34501(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i64(a,uint32(l1))=base.I64_extend_i32_u(i)
c=4
c: *_i32(a,uint32(l1)+8)=c
m.G0=b+16
return
a:return
b:c=1
goto c
}
func Fn3628(m*base.Module,l0 int32,l1 int32){b:=m.M
var j,c,k,l,n,a,o,e,p,q,r,d,f,g,h,i int32
j=m.G0
c=j-16
m.G0=c
Fn3096(m,0)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
l=Fn3572(m,l0,c+12)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
r=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[38]))))
d=a&31+r<<2
a:f=1
g=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if 704<=uint32(g){goto f
}
h=int32(uint32(g)>>6)-f
g: *(*int64)(unsafe.Add(b,uint32(l1)))=base.I64_extend_i32_s(h)
i=4
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=i
m.G0=c+16
return
b:return
c:i=1
goto h
d:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+p<<2
goto a
i:e=640
goto j
f:h= -1
goto g
}
func Fn3859(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,c,g,h,d int32
e= *_i32(a,uint32(l1)+56)
switch e-10{case 0:goto a
default:case 18:d=1
goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_u8(a,uint32(b)+51)=uint8(c)
g= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(g))
*_i32(a,uint32(b)+4)=h
d=c
b:return d
a:Fn3865(m,l0)
a=m.M
f=m.ExcPending
if f==0{return 1
}
return 0
}
func Fn3889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,c,d int32
a=Fn3881(m,l0,l1,l2,l3)
b=m.M
c=m.ExcPending
if c!=0{goto b
}
if a==0{goto c
}
if uint32(l3)<=uint32(a){goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if d!=40{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+56))=2
return a+1
b:return 0
c:return 0
a: *(*int32)(unsafe.Add(b,uint32(l1)+56))=1
return a
}
func Fn3920(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,d,f,g,h,i,j,k int32
_,_=g,j
b= *_i32(a,uint32(l0)+60)
c= *_i32(a,uint32(l0)+16)
Fn3941(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:d= *_i32(a,uint32(b))
if d!=0{goto e
}
b:i= *_i32(a,uint32(c)+84)
j=Fn3782(m,i,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:f= *_i32(a,uint32(c)+88)
g=Fn3782(m,f,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn3939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,i,j,k,l,n,d int32
e= *_i32(a,uint32(l0)+84)
b=Fn3780(m,e,52)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
c=0
*_i32(a,uint32(b)+44)=c
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=g
h=Fn3940(m,b,l1,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto c
}
d=b
d:return d
a:return 0
b:return 0
c:j= *_i32(a,uint32(b)+16)
k= *_i32(a,uint32(j)+76)
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
goto d
}
func Fn3942(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+36)
if b!=0{*_i32(a,uint32(b)+20)=l1
}else{*_i32(a,uint32(l0)+32)=l1
}
*_i32(a,uint32(l1)+24)=b
*_i32(a,uint32(l1)+20)=0
*_i32(a,uint32(l1)+28)=l0
*_i32(a,uint32(l0)+36)=l1
return
}
func Fn4275(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f int32
b=Fn4268(m,l0,l1,2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{c= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(c)+60)=e
*_i32(a,uint32(c))=3090
f= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=3183
*_i32(a,uint32(l0)+52)=f
}else{}
return b
}
func Fn4333(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,q,e,r,s,f,g,b,h,i,t,u,j,k int32
var d,v,w,c,x,l int32
n=21700304
o=int32(*_u8(a,uint32(l1+l2-1)))
p=int32(*_u8(a,uint32(o)+uint32(_consts[45])))
q=int32(*_u8(a,uint32(l1)))
e=int32(*_u8(a,uint32(q)+uint32(_consts[45])))
r= *(*int32)(unsafe.Add(a,_consts[46]))
s=base.I32_rem_u_s(p*(e*e)+l2,r)
f=s<<4
g= *_i32(a,uint32(f)+uint32(_consts[47]))
if g==0{goto a
}
b=f+21700320
h=g
b:i= *_i32(a,uint32(b)+8)
if l2==i{goto c
}
if uint32(l2)<uint32(i){goto a
}
d:u= *_i32(a,uint32(b)+12)
j=u<<4
k= *_i32(a,uint32(j)+uint32(_consts[48]))
if k!=0{b=n+j
h=k
goto b
}
a:d=0
e:if d!=0{goto f
}
w= *(*int32)(unsafe.Add(a,_consts[49]))
c=Fn3771(m,l0,w,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto g
}
if c!=0{goto h
}
l=0
i:return l
c:t=Fn3799(m,h,l1,l2)
a=m.M
if t==0{goto d
}
d=b
goto e
f:v= *_i32(a,uint32(d)+4)
return v
g:return 0
h: *_i32(a,uint32(c)+28)=c
l=c
goto i
}
func Fn4788(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,a,d,e,f,g,h,i int32
_=h
c=m.G0
a=c-16
m.G0=a
d=Fn13254(m)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=775
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn4786(m,l1,l2,l3,l4,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l5)))
h=Fn13301(m,g,a)
b=m.M
i=m.ExcPending
if i==0{m.G0=a+16
return 1
}
a:return 0
}
func Fn4841(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
c:return
b:if b==0{goto d
}
d= *_i32(a,uint32(b)+104)
c=d
e:Fn36509(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*_u8(a,uint32(c)))
if f==1{goto f
}
Fn11415(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
g: *_i32(a,uint32(l0)+20)=0
goto c
d:c=0
goto e
a:return
f:Fn38023(m,c)
a=m.M
goto g
}
func Fn4844(m*base.Module,l0 int32)int32{a:=m.M
var o,Q,R,j,S,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
o=1
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11470(m,o,(Q-int32(uint32(R^-1)>>30)&o)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
k=j+16
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a: *_i32(a,uint32(j)+36)=27984056
return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn4856(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
if b==0{goto c
}
j= *_i32(a,uint32(b)+104)
d=j
d:k=int32(*_u8(a,uint32(d)))
if k!=0{goto e
}
e=2
f: *_i32(a,uint32(l1)+8)=e
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
g:return
b:c=0
Fn13876(m,c,9058008,c)
a=m.M
i=m.ExcPending
if i!=0{goto g
}
return
c:d=0
goto d
e:e=3
goto f
}
func Fn4918(m*base.Module,l0 int32)int32{a:=m.M
var o,Q,R,j,S,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
o=1
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11470(m,o,(Q-int32(uint32(R^-1)>>30)&o)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
k=j+16
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a: *_i32(a,uint32(j)+36)=27984184
return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn5140(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e=Fn5143(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c: *_i32(a,uint32(l1)+8)=3
goto d
}
func Fn5141(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e=Fn5143(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c: *_i32(a,uint32(l1)+8)=3
goto d
}
func Fn5142(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e=Fn5143(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c: *_i32(a,uint32(l1)+8)=3
goto d
}
func Fn5152(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
_=f
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
e= *(*int32)(unsafe.Add(b,_consts[53]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
f=Fn11538(m,d,9242667,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn5202(m*base.Module){a:=m.M
var b,e,f,g,c,h,d,i int32
b= *(*int32)(unsafe.Add(a,_consts[54]))
if b!=0{goto b
}
c:c=Fn11440(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=c
d=0
Fn13253(m,c,8,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:Fn13313(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[54]))
Fn11415(m,f)
a=m.M
g=m.ExcPending
if g==0{*(*int32)(unsafe.Add(a,_consts[54]))=0
goto c
}
a:return
}
func Fn5283(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b int32
var c int64
Fn11029(m,3922)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13253(m,27990432,16,501,0)
a=m.M
e=m.ExcPending
if e==0{c=0
*(*int64)(unsafe.Add(a,_consts[55]))=c
*(*int64)(unsafe.Add(a,_consts[56]))=c
f=65
*(*uint16)(unsafe.Add(a,_consts[57]))=uint16(f)
b=0
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(b)
return b
}
a:return 0
}
func Fn5407(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,j,S,o,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+144)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=96
base.MemoryFill(m,j,int32(0),o)
k=j+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+128
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn5432(m*base.Module,l0 int32){a:=m.M
var b,c,e,d,f int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto a
}
e= *_i32(a,uint32(b))
d=e-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
if c&128!=0{goto b
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a:return
b:Fn38023(m,b)
a=m.M
return
c:return
}
func Fn5453(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,l,c,n int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g))
b= *_i32(a,uint32(h))
i= *_i32(a,uint32(b)+864)
j= *_i32(a,uint32(i)+48)
k=m.T0[j].(func(*base.Module,int32)int32)(m,b)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
if k!=0{c= -1
}else{c=0
}
n=m.G0
m.G0=n+32
return c
}
}
func Fn5454(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,c,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(g))
if b!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(b))
h= *_i32(a,uint32(c)+864)
i= *_i32(a,uint32(h)+176)
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j==0{goto c
}
return
}
func Fn5455(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f))
b= *_i32(a,uint32(g))
h= *_i32(a,uint32(b)+864)
i= *_i32(a,uint32(h)+136)
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
l=m.G0
m.G0=l+32
return j&1
}
}
func Fn5754(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,f,g,b,h,i,j int32
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(c)+20)
g= *_i32(a,uint32(f))
b= *_i32(a,uint32(c-g))
if b==0{goto a
}
h=int32(*_u8(a,uint32(b)+269))
if h&1==0{goto a
}
i=Fn13311(m,27992456,b,4)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
a:return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
}
func Fn5860(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn5891(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[59]))
i=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=b
goto d
}
func Fn5992(m*base.Module,l0 int64,l1 int64)int64{a:=m.M
var b,c,d,e,f int32
var g int64
b= *(*int32)(unsafe.Add(a,_consts[60]))
c=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if c==0{goto a
}
b:g=m.T0[b].(func(*base.Module,int32,int64,int64)int64)(m,27992992,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return g
a: *(*int32)(unsafe.Add(a,_consts[62]))=0
Fn5958(m)
a=m.M
d=m.ExcPending
if d==0{e=1
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(e)
goto b
}
c:return 0
}
func Fn6039(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if d!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
c:Fn14260(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13803(m,27996072)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[63]))=0
*_i32(a,uint32(l1)+8)=3
return
}
func Fn6279(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[64]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6475(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6281(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[64]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6477(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6282(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[64]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6478(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6489(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,b,h,i,d int32
c=0
e=Fn6486(m,l0,c,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
c:d= -1
d:return d
a:return 0
b:g= *_i32(a,uint32(l0))
b=Fn11217(m,g,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if 0<b{goto e
}
f:if b==l2{d=l2
goto d
}
goto c
e:i= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(l0)+192)=i+b
goto f
}
func Fn6533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var b,c,d,e,a int32
if l4!=0{goto a
}
d=Fn6497(m,l0,l1,l2,l3,l4)
e=m.ExcPending
if e!=0{goto b
}
a=d
c:return a
a:b=Fn6503(m,l0,l1,l2,l3,l4)
c=m.ExcPending
if c==0{a=b
goto c
}
b:return 0
}
func Fn6534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var b,c,d,e,a int32
if l4!=0{goto a
}
d=Fn6535(m,l0,l1,l2,l3,l4)
e=m.ExcPending
if e!=0{goto b
}
a=d
c:return a
a:b=Fn6497(m,l0,l1,l2,l3,l4)
c=m.ExcPending
if c==0{a=b
goto c
}
b:return 0
}
func Fn6539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,c,d,e,f,b int32
a=0
if l4!=0{goto a
}
e=Fn6507(m,l0,l1,l2,l3,a)
f=m.ExcPending
if f!=0{goto b
}
b=e
c:return b
a:c=Fn6528(m,l0,l1,l2,l3,a)
d=m.ExcPending
if d==0{b=c
goto c
}
b:return 0
}
func Fn6980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b,c int32
if l3!= -559038242{goto b
}
Fn6982(m,l1,l2,1,5282,0)
b=m.ExcPending
if b!=0{goto a
}
return
c:Fn6982(m,l1,l2,1,5283,0)
c=m.ExcPending
if c!=0{goto a
}
return
b:if l3!=0{goto c
}
Fn6976(m,l3,l1,l2,l3)
a=m.ExcPending
if a==0{return
}
a:return
}
func Fn7034(m*base.Module,l0 int32)int32{a:=m.M
var s,e,t,j,f,k,b,c,l,u,v,n,g,o,h,d int32
var p,w,x,y,q,z int32
var r,A,B,i,C int64
_,_=s,A
s=28089568
r= *_i64(a,uint32(l0)+8)
if r==0{goto d
}
i=r
e:e= *(*int32)(unsafe.Add(a,_consts[65]))
t= *(*int32)(unsafe.Add(a,_consts[66]))
j= *_i32(a,uint32(e+(t|base.I32_wrap_i64(i))<<2))
if j== -1{goto f
}
f=j+e
k= *_i32(a,uint32(f)+24)
if k==l0{h=f
goto b
}
b=f
c=k
g:C= *_i64(a,uint32(b)+16)
if C!=i{goto a
}
if c==0{goto a
}
l= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(l0)+16)
if l!=u{goto a
}
v=Fn37983(m,c+20,l0+20,l)
a=m.M
if v==0{h=b
goto b
}
a:n= *_i32(a,uint32(b)+12)
if n== -1{goto h
}
g=n+e
o= *_i32(a,uint32(g)+24)
if o!=l0{b=g
c=o
goto g
}
h=g
b:d=h
c:if d==0{goto i
}
p= *_i32(a,uint32(d))
w= *_i32(a,uint32(p)+16)
x= *(*int32)(unsafe.Add(a,_consts[67]))
if w==x{goto j
}
q=0
Fn10898(m,q,2,8987338,q)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
return 0
d:A=Fn13772(m,l0)
a=m.M
B= *_i64(a,uint32(l0)+8)
i=B
goto e
f:d=0
goto c
h:d=0
goto c
i:return 0
j:y= *_i32(a,uint32(p)+20)
return y
k:return 0
}
func Fn7398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
Fn13408(m,l1,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
d= *(*int32)(unsafe.Add(a,_consts[69]))
if d==5592{*(*int32)(unsafe.Add(a,_consts[69]))=0
}else{}
b=0
*(*int32)(unsafe.Add(a,_consts[70]))=b
base.MemoryFill(m,int32(27822984),b,int32(120))
return b
}
func Fn7455(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
_=f
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
e= *(*int32)(unsafe.Add(b,_consts[71]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
f=Fn11538(m,d,9242667,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn7507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,c,f,g int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
e= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if e&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f=Fn7515(m,l0,a,0,l2,l4)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+16
return f
}
func Fn7509(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,g,c,h int32
Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn7492(m,l0-72)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0+-64))
if b==0{goto b
}
f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{goto b
}
g= *_i32(a,uint32(b))
c=g-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn13315(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn7533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k int32
_,_=f,j
d= *_i32(a,uint32(l3)+32)
c=0
b=Fn15378(m,d,c,9205761,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn15399(m,l3,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if l2==1{goto c
}
b:return b
a:return 0
c:h=Fn7534(m,b,8991167)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn15420(m,b,h,8796988,8879606)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn7618(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g,h,i int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b))
switch d-1{case 0,1,2:goto c
case 3:goto d
default:}
e:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:g= *_i32(a,uint32(c))
Fn11415(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
d:c=b+12
goto b
c:e= *_i32(a,uint32(b)+12)
Fn13313(m,e)
a=m.M
f=m.ExcPending
if f==0{c=b+12
goto b
}
a:return
}
func Fn7627(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b))
switch d-1{case 0,1,2:goto b
case 3:goto c
default:}
d:Fn38023(m,b)
a=m.M
return
a:g= *_i32(a,uint32(c))
Fn38023(m,g)
a=m.M
goto d
c:c=b+12
goto a
b:e= *_i32(a,uint32(b)+12)
Fn13313(m,e)
a=m.M
f=m.ExcPending
if f==0{c=b+12
goto a
}
return
}
func Fn7637(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,g,h,b int32
a=0
d=Fn13251(m,27997528,l1,l2)
c=m.M
if d==a{goto b
}
g=d
c:h= *(*int32)(unsafe.Add(c,uint32(g)))
b=h
a:return b
b:if l0==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+64))
if e==0{b=a
goto a
}
f=Fn13251(m,e,l1,l2)
c=m.M
if f==0{b=a
goto a
}
g=f
goto c
}
func Fn7669(m*base.Module,l0 int32){a:=m.M
var b,c,f,d,g,e,h,i,j,k int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:d= *_i32(a,uint32(b)+4)
if d!=0{goto e
}
f:e= *_i32(a,uint32(b)+24)
if e!=0{goto g
}
b:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:Fn11415(m,c)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
e:Fn11415(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto f
g:Fn13313(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+24)
Fn11415(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn7685(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,e,h,d,f,g,i,j,a int32
c=0
e= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if e==c{a=c
}else{h=Fn37990(m,e,l1)
b=m.M
if h!=0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+36))
f=0
g=base.B2i32(l2|d==f)
if l2==f{a=g
}else{if d==0{a=g
}else{i= *(*int32)(unsafe.Add(b,uint32(d)+8))
j=Fn37990(m,i,l2)
b=m.M
a=base.B2i32(j==0)
}
}
}
}
return a
}
func Fn7692(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
c=Fn37997(m,l0)
a=m.M
b=Fn37984(m,l0,58,c+1)
a=m.M
if b==0{goto a
}
if l0==b{goto a
}
d=Fn11472(m,l0,b-l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=b+1
return
a: *_i32(a,uint32(l1))=l0
*_i32(a,uint32(l2))=0
return
b:return
}
func Fn7872(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,j,S,o,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+304)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=256
base.MemoryFill(m,j,int32(0),o)
k=j+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+288
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn8036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f int32
b= *(*int32)(unsafe.Add(a,_consts[72]))
if b!=0{goto b
}
c:return 0
b:d=int32(*_u8(a,uint32(b)+4))
if d&64!=0{goto a
}
e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{goto a
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
a: *(*int32)(unsafe.Add(a,_consts[72]))=0
goto c
d:return 0
}
func Fn8101(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f int32
b=Fn11443(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13459(m,b)
a=m.M
e=m.ExcPending
if e==0{c= *_i32(a,uint32(l1))
f= *_i32(a,uint32(c))
*_i32(a,uint32(c))=f+1
*_u8(a,uint32(b)+80)=uint8(base.B2i32(l2!=0))
*_i32(a,uint32(b)+64)=23400128
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
return b
}
a:return 0
}
func Fn8116(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,h,i,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b-4128))
if g==0{goto b
}
i=int32(*_u8(a,uint32(b-4100)))
if i!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c=0
Fn13876(m,c,9022530,c)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c:d=3
goto d
}
func Fn8196(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-4128))
if b==0{goto c
}
h=Fn11228(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(h)
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:c=0
Fn13876(m,c,9022530,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn8318(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c,f,g,h,i int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-16))
f= *_i32(a,uint32(c)+16)
if f==0{goto b
}
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(b-12))
Fn8303(m,l1,g,h)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=1
return
}
func Fn8341(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i int32
_=f
c= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(c-16))
d=int32(*_u8(a,uint32(b)+20))
if d&1!=0{e= *(*int32)(unsafe.Add(a,_consts[73]))
f=Fn11970(m,e,9477748,0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return 0
}
h= *_i32(a,uint32(b)+16)
if h==0{return 0
}
i= *_i32(a,uint32(b))
return i
}
func Fn8377(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,h,i,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b-56))
if g== -1{goto b
}
i=int32(*_u8(a,uint32(b-88)))
if i!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c:d=3
goto d
}
func Fn8425(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,h,i,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b-56))
if g== -1{goto b
}
i=int32(*_u8(a,uint32(b-24)))
if i!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c:d=3
goto d
}
func Fn8708(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b=Fn10899(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l1))=b
f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{goto c
}
g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
*_i32(a,uint32(l1)+8)=262
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn8938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,g,h,i,j,d int32
_,_=e,h
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+4)
if c!=0{goto b
}
c:g= *_i32(a,uint32(b))
h=Fn11207(m,g,3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
*_i32(a,uint32(l0)+4)=d
return d
b:e=Fn11207(m,c,3)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(b)+4)=0
goto c
}
a:return 0
}
func Fn8980(m*base.Module,l0 int32)int32{a:=m.M
var l,f,n,o,g,p,h,q,i,j,b,r,k,e,c,s int32
var t,u int32
var d,v,w int64
_=l
if int32(base.Ui32(int32(2091007))>>(uint(l0)%32))&1&base.B2i32(uint32(l0)<=20)!=0{u= *_i32(a,uint32(l0<<2)+uint32(_consts[74]))
return u
}
l=28010096
d=base.I64_extend_i32_s(l0)
f=0
n=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if n&4!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[76]))
q= *(*int32)(unsafe.Add(a,_consts[77]))
i= *_i32(a,uint32(h+(q|base.I32_wrap_i64(d))<<2))
if i== -1{e=f
goto a
}
j=i
e:b=j+h
w= *_i64(a,uint32(b)+16)
if w!=d{goto b
}
r= *_i32(a,uint32(b)+24)
if r!=0{goto b
}
c=b
c:if c==0{goto f
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s))
return t
a:c=e
goto c
d:v=int64(*(*uint32)(unsafe.Add(a,_consts[78])))
if uint64(d)<uint64(v){goto g
}
h:c=0
goto c
g:o= *(*int32)(unsafe.Add(a,_consts[76]))
g=o+base.I32_wrap_i64(d)<<4
p=int32(*_u8(a,uint32(g)+8))
if p!=0{e=g
goto a
}
goto h
i:e=f
goto a
b:k= *_i32(a,uint32(b)+12)
if k!= -1{j=k
goto e
}
goto i
f:return 8781707
}
func Fn9004(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i,j int32
_=g
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
d=Fn13849(m,a+12,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
g=Fn10962(m,f,d)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn11415(m,i)
b=m.M
j=m.ExcPending
if j==0{m.G0=a+16
return
}
a:return
}
func Fn9018(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,f,g,c,h int32
_=f
b=Fn8956(m,l0,l1,3,9370286)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+16)
f=Fn10962(m,b+20,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(b)+4)
if c&64==0{goto b
}
c:return
a:return
b:if c&128!=0{goto d
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:Fn38023(m,b)
a=m.M
return
}
func Fn9063(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,b,h,d int32
var i,j int64
c= *_i32(a,uint32(l0)+4)
if c==0{return 0
}
e= *_i32(a,uint32(c))
f= *(*int32)(unsafe.Add(a,_consts[79]))
g= *(*int32)(unsafe.Add(a,_consts[80]))
b=Fn13503(m,e,0,f,g)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if b!=0{i= *_i64(a,uint32(b)+144)
j= *_i64(a,uint32(b)+136)
d=base.B2i32(j<i)
}else{d=0
}
return d
}
func Fn9209(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,b,d,g,h,i int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[81]))
if c!=0{goto d
}
a: *(*int64)(unsafe.Add(a,_consts[81]))=0
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
d:b=c
e:d= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b))
Fn11183(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if d!=0{b=d
goto e
}
goto a
goto a
}
func Fn9382(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if uint32((g-2)&255)<=4{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
c:return
b: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9459(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g int32
_=d
c= *(*int32)(unsafe.Add(a,_consts[82]))
if c==0{goto b
}
c:Fn13313(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11415(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d:return
b:d=28001236
e= *(*int32)(unsafe.Add(a,_consts[83]))
b=e-1
*(*int32)(unsafe.Add(a,_consts[83]))=b
if b!=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[84]))=0
goto c
a:return
}
func Fn9728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,c,e,f,g,h int32
_=g
d=m.G0
a=d-16
m.G0=a
c=Fn9401(m,l0,l1,a+15)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if l4!=0{goto b
}
if c!=0{goto b
}
f= *(*int32)(unsafe.Add(b,_consts[85]))
g=Fn11970(m,f,9057375,0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
b:m.G0=a+16
return c
a:return 0
}
func Fn9766(m*base.Module,l0 int32,l1 int32){var d,a,b,c,e,f int32
_=e
d=m.G0
a=d-96
m.G0=a
if l0==0{goto a
}
if l1==0{goto a
}
b=a+12
base.MemoryCopy(m,b,l0,int32(84))
c=0
e=Fn9765(m,b,c,l1,c)
f=m.ExcPending
if f!=0{goto b
}
a:m.G0=a+96
return
b:return
}
func Fn9841(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
e=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if e==0{goto b
}
*_i32(a,uint32(l1)+8)=2
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn9854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i int32
_=h
c=m.G0
b=c-16
m.G0=b
d=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if d==0{goto a
}
b:m.G0=b+16
return-1
a:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+16)
g= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b))=g+20
h=Fn11991(m,0,0,9024310,b)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return 0
}
func Fn9899(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0)+4)
if b&64!=0{goto a
}
d= *_i32(a,uint32(l0))
c=d-1
*_i32(a,uint32(l0))=c
if c!=0{goto a
}
if b&128!=0{goto b
}
Fn11415(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
a:return
b:Fn38023(m,l0)
a=m.M
return
c:return
}
func Fn9904(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,a int32
b=1
c= *(*int32)(unsafe.Add(d,_consts[89]))
if c==2{a=b
goto a
}
if l0!=16{goto b
}
if c!=1{goto b
}
e=int32(*(*uint8)(unsafe.Add(d,_consts[90])))
if e&16!=0{a=b
goto a
}
b:a=0
a:return a
}
func Fn9908(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,d,l,i,j,e,c,n,o,p,q,r,k int32
_=q
f=32
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+4)=7678
*_i32(a,uint32(b)+12)=f
g=Fn38022(m,128)
a=m.M
*_i32(a,uint32(b))=g
h=f
d=g
a:l=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(d))=l
i=h-1
if i!=0{h=i
d=d+4
goto a
}
*_i32(a,uint32(b)+8)=7679
j= *_i32(a,uint32(l0))
if j!=0{goto b
}
c:return b
b:e=j
d:c= *_i32(a,uint32(e))
n= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=p+1
q=Fn9887(m,b,n,o,c)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
k= *_i32(a,uint32(e)+8)
if k!=0{e=k
goto d
}
goto c
e:return 0
}
func Fn9914(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,s,t,u,i,j,c,v,b,d,w,f,k,l,n,o int32
var g,p,e,x,q,y,z,r int32
h= *(*int32)(unsafe.Add(a,_consts[91]))
s= *_i32(a,uint32(h))
if uint32(l0)<uint32(s){goto d
}
i=0
e:if i!=0{goto f
}
j=2
c=l0&255
v= *_i32(a,uint32(c<<(uint(j)%32))+uint32(_consts[92]))
*_i32(a,uint32(l0<<(uint(j)%32))+uint32(_consts[93]))=v
b= *(*int32)(unsafe.Add(a,_consts[91]))
d= *_i32(a,uint32(b))
if uint32(l0)<uint32(d){goto a
}
w=int32(*_u8(a,uint32(b)+8))
if w==0{goto a
}
f=l0+1
k=3
l=7
n=0
o=int32(uint32(f)>>(uint(k)%32))+base.B2i32(f&l!=n)
g=int32(uint32(d)>>(uint(k)%32))+base.B2i32(d&l!=n)
if o!=g{goto g
}
h: *_i32(a,uint32(b))=f
a:x= *_i32(a,uint32(b)+4)
q=x+int32(uint32(l0)>>3)
y=int32(*_u8(a,uint32(q)))
z=int32(int64(y)|int64(int32(1)<<(uint(l0&7)%32)))
*_u8(a,uint32(q))=uint8(z)
if c!=150{goto i
}
j:return
d:t= *_i32(a,uint32(h)+4)
u=int32(*_u8(a,uint32(t+int32(uint32(l0)>>3))))
i=u&(int32(1)<<(uint(l0&7)%32))
goto e
f:base.Wasm_trap_unreachable()
for{}
g:p=Fn38024(m,1,o)
a=m.M
e= *_i32(a,uint32(b)+4)
if d!=0{goto k
}
if e==0{goto b
}
c:Fn38023(m,e)
a=m.M
b: *_i32(a,uint32(b)+4)=p
goto h
k:if e==0{goto b
}
if g==0{goto c
}
base.MemoryCopy(m,p,e,g)
goto c
i: *_i32(a,uint32(c<<2)+uint32(_consts[92]))=l1
if l1!=0{goto l
}
r=c
m: *_u8(a,uint32(c)+uint32(_consts[94]))=uint8(r)
goto j
l:r= -106
goto m
}
func Fn9949(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e,f int32
var c int64
d=m.G0
a=d-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=l1
*(*int32)(unsafe.Add(b,uint32(a)+24))=0
c=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn9947(m,a+8,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+16))
m.G0=a+32
return f
}
func Fn10038(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+12)
d= *(*int32)(unsafe.Add(a,_consts[95]))
e= *_i32(a,uint32(c+d<<2+132))
if e!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if f&1==0{goto a
}
Fn10036(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:h=int32(*_u8(a,uint32(b)+24))
i=Fn9916(m,h,l0)
a=m.M
j=m.ExcPending
if j==0{return i
}
b:return 0
}
func Fn10136(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if b&1==0{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if d==0{goto c
}
a:f=0
*(*uint8)(unsafe.Add(a,_consts[97]))=uint8(f)
return
b:Fn13870(m,2,9572076,0)
a=m.M
c=m.ExcPending
if c==0{return
}
d:return
c:Fn13870(m,8,9033822,0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
goto a
goto a
}
func Fn10161(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f int32
var b int64
c=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if c&1==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[98]))
f= *_i32(a,uint32(e)+4)
b=base.I64_extend_i32_u(f-1)
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return
a:Fn13870(m,2,9572076,0)
a=m.M
d=m.ExcPending
if d==0{b=0
goto b
}
return
}
func Fn10194(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,k,f,g,b,h,i,d,l,j int32
c=Fn38022(m,12)
a=m.M
e=Fn10209(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
*_i32(a,uint32(c))=e
if e==0{Fn38023(m,c)
a=m.M
return 0
}
*_i32(a,uint32(c)+4)=16
f=64
g=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=7770
*_i32(a,uint32(b)+12)=f
h=Fn38022(m,256)
a=m.M
*_i32(a,uint32(b))=h
i=f
d=h
for{l=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(d))=l
j=i-1
if j!=0{i=j
d=d+4
continue
}
break
break
}
*_i32(a,uint32(c)+8)=b
return c
}
func Fn10195(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,k,f,g,b,h,i,d,l,j int32
c=Fn38022(m,12)
a=m.M
e=Fn10209(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
*_i32(a,uint32(c))=e
if e==0{Fn38023(m,c)
a=m.M
return 0
}
*_i32(a,uint32(c)+4)=32
f=64
g=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=7770
*_i32(a,uint32(b)+12)=f
h=Fn38022(m,256)
a=m.M
*_i32(a,uint32(b))=h
i=f
d=h
for{l=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(d))=l
j=i-1
if j!=0{i=j
d=d+4
continue
}
break
break
}
*_i32(a,uint32(c)+8)=b
return c
}
func Fn10221(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,j,S,o,k,T,p,f,l,U,q,V,W,r,g int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+336)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=288
base.MemoryFill(m,j,int32(0),o)
k=j+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+320
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:g= *_i32(a,uint32(r))
s=g+f<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:h=l
A=z
i=g
l:ab= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ab
ac= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ac
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn10268(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,d,c,i int32
e= *_i32(a,uint32(l0)+12)
f=Fn15253(m,e,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if f!=0{return 0
}
b= *_i32(a,uint32(l0)+12)
if b!=0{h= *_i32(a,uint32(b)+388)
if h!=0{d=b+384
}else{d=0
}
c=d
}else{c=0
}
if c==0{return 1
}
i= *_i32(a,uint32(c)+12)
return base.B2i32(uint32(i)<2)
}
func Fn10435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,r,k,f,l,b,c,n,s,t,o,g,p,h,i int32
var u,v int32
var q,w,x,j,y int64
_=w
d= *_i32(a,uint32(l0-28))
if d!=0{goto d
}
e:u=Fn13568(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
return u
g:if l3!=0{goto h
}
i:return 0
d:q= *_i64(a,uint32(l1)+8)
if q==0{goto j
}
j=q
k:e= *_i32(a,uint32(d)+16)
r= *_i32(a,uint32(d)+12)
k= *_i32(a,uint32(e+(r|base.I32_wrap_i64(j))<<2))
if k== -1{goto l
}
f=k+e
l= *_i32(a,uint32(f)+24)
if l==l1{h=f
goto b
}
b=f
c=l
m:y= *_i64(a,uint32(b)+16)
if y!=j{goto a
}
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l1)+16)
if n!=s{goto a
}
t=Fn37983(m,c+20,l1+20,n)
a=m.M
if t==0{h=b
goto b
}
a:o= *_i32(a,uint32(b)+12)
if o== -1{goto n
}
g=o+e
p= *_i32(a,uint32(g)+24)
if p!=l1{b=g
c=p
goto m
}
h=g
b:i=h
c:if i!=0{goto g
}
goto e
j:w=Fn13772(m,l1)
a=m.M
x= *_i64(a,uint32(l1)+8)
j=x
goto k
l:i=0
goto c
n:i=0
goto c
f:return 0
h: *_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto i
}
func Fn10472(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=i
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h
i=Fn11991(m,0,0,8503261,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+16
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto c
}
b:return
}
func Fn10474(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,d,b int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-32))
if d==0{goto a
}
b= *_i32(a,uint32(d))
if b==0{goto a
}
if b!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
return
a: *_i64(a,uint32(c-8))=0
return
c:Fn37396(m,b+8)
a=m.M
goto d
}
func Fn10562(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=0
c= *_i32(a,uint32(l0)+8)
d=1
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(c)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,d,b,b,d,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10564(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(b)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,17,c,d,l2,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10566(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(b)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,22,c,d,0,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10567(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(b)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,23,c,d,0,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10568(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(b)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,28,c,d,0,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10570(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+788)
h= *_i32(a,uint32(l0)+864)
i= *_i32(a,uint32(h)+180)
j= *_i32(a,uint32(b)+72)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,24,c,d,0,l0+700,e,f,g,i,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn10627(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
if l1!=0{b=9421284
}else{b=9428113
}
f= *_i32(a,uint32(l0)+864)
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,16)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn10682(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int64
b= *_i64(a,uint32(l0)+32)
*(*int64)(unsafe.Add(a,_consts[99]))=b
c= *_i64(a,uint32(l0)+24)
*(*int64)(unsafe.Add(a,_consts[100]))=c
d= *_i64(a,uint32(l0)+16)
*(*int64)(unsafe.Add(a,_consts[101]))=d
e= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[102]))=e
f= *_i64(a,uint32(l0))
*(*int64)(unsafe.Add(a,_consts[103]))=f
return
}
func Fn10695(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
var j int64
_=h
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
b=e-16
m.G0=b
j= *(*int64)(unsafe.Add(a,_consts[104]))
*_u32(a,uint32(b)+12)=uint32(j)
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f)+40)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,202,b+12)
a=m.M
i=m.ExcPending
if i!=0{return
}
m.G0=b+16
return
}
}
func Fn10700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,c,f,g int32
d=m.G0
a=d-16
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
c=Fn15023(m,l0,a+12,l2,l3)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if c==0{g= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l1)))=g
}else{}
m.G0=a+16
return base.B2i32(c!=0)
}
func Fn10720(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[f].(func(*base.Module,int32))(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn10763(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+12)
if uint32(l1)<=uint32(b){if l1!=0{c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,l2,c+d,l1)
}else{}
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e+l1
f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=f-l1
}else{}
return
}
func Fn10782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g)+16)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn10783(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g)+12)
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn10784(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g))
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn10785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g)+4)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn10786(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn10802(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,g,h,b int32
d=m.G0
c=d-16
m.G0=c
if l1!=0{goto a
}
g=Fn11470(m,1,1312)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
c: *_i32(a,uint32(b))=163
*_i32(a,uint32(l0))=b
m.G0=c+16
return
a:e=Fn11492(m,1,1312)
a=m.M
f=m.ExcPending
if f==0{b=e
goto c
}
b:return
}
func Fn10826(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+48)=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=27830332
return
}
func Fn10853(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+36)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+36)=0
goto c
}
return
}
func Fn10856(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+48)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i64(a,uint32(l0)+48)=0
goto c
}
return
}
func Fn10861(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i64(a,uint32(l0)+12)=0
goto c
}
return
}
func Fn10895(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f,g,h,i,j int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=Fn13849(m,a+8,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
g=Fn10962(m,f,d)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn11415(m,i)
b=m.M
j=m.ExcPending
if j==0{m.G0=a+16
return g
}
a:return 0
}
func Fn10929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,b,h,i,j,e,k,f,g,c int32
d= -1
b=l1+20
h= *_i32(a,uint32(l1)+16)
i=Fn37982(m,b,0,h)
a=m.M
if i!=0{c=d
}else{j=Fn37992(m,b,9836296)
a=m.M
e=j+b
k=int32(*_u8(a,uint32(e)))
if k!=0{f=e
}else{f=0
}
if f!=0{c=d
}else{if l1!=0{g=l1+20
}else{g=0
}
*_i32(a,uint32(l2+l3))=g
c=0
}
}
return c
}
func Fn10932(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,o,p,f,q,r,s,t,g,h int64
var d,b,i,u,v,w,N,x,y,z,A,j,B,O,C,e int32
var c,k,D,E,F,P,G,H,I,J,l,K,Q,L int32
if l5==1{goto e
}
Fn12034(m)
a=m.M
r=0
e=l1+20
a:c=e+1
k=int32(*_i8(a,uint32(e)))
D=k&255
if D==32{e=c
goto a
}
if 4294967290<uint32(k-14){e=c
goto a
}
E=1
switch D-43{case 0:F=E
goto b
default:case 2:goto f
}
G=c-1
H=k
I=E
g:J=H-48
if uint32(J)<=9{goto h
}
g=r
i:if I!=0{goto j
}
h=g
k: *(*int64)(unsafe.Add(a,_consts[106]))=h
if l5!=8{goto l
}
m:return 0
e:n=0
d=l1+20
c:b=d+1
i=int32(*_i8(a,uint32(d)))
u=i&255
if u==32{d=b
goto c
}
if 4294967290<uint32(i-14){d=b
goto c
}
v=1
switch u-43{case 0:w=v
goto d
default:case 2:goto n
}
x=b-1
y=i
z=v
o:A=y-48
if uint32(A)<=9{goto p
}
f=n
q:if z!=0{goto r
}
q=f
s: *(*int64)(unsafe.Add(a,_consts[106]))=q
return 0
d:N=int32(*_i8(a,uint32(b)))
x=b
y=N
z=w
goto o
n:w=0
goto d
p:j=x+1
B=A
o=n
t:p=o*10-base.I64_extend_i32_u(B)
O=int32(*_i8(a,uint32(j)))
C=O-48
if uint32(C)<10{j=j+1
B=C
o=p
goto t
}
f=p
goto q
r:q=0-f
goto s
b:P=int32(*_i8(a,uint32(c)))
G=c
H=P
I=F
goto g
f:F=0
goto b
h:l=G+1
K=J
s=r
u:t=s*10-base.I64_extend_i32_u(K)
Q=int32(*_i8(a,uint32(l)))
L=Q-48
if uint32(L)<10{l=l+1
K=L
s=t
goto u
}
g=t
goto i
j:h=0-g
goto k
l:Fn12033(m,h)
a=m.M
goto m
}
func Fn10951(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,a,g,h,c,i,j,d,e int32
f=m.G0
a=f-16
m.G0=a
g=Fn14043(m,l0,3,0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if l1!=0{goto b
}
c=4
c: *(*int32)(unsafe.Add(b,uint32(a)))=g&-5|c
i=Fn14043(m,l0,4,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
m.G0=a+16
d= -1
if i==d{goto d
}
e=0
e:return e
a:return 0
b:c=0
goto c
d:e=d
goto e
}
func Fn10952(m*base.Module,l0 int32){b:=m.M
var d,a,c,e int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c=1024
*(*int32)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0&-1024+c
Fn10898(m,0,2,9472097,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn10961(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
_=h
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[107]))
if f&1048576!=0{b=28086996
}else{b=27830616
}
g= *_i32(a,uint32(b))
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return
}
j=m.G0
m.G0=j+32
return
}
}
func Fn10976(m*base.Module,l0 int32,l1 int32){var b,c,d,e,a,f,g,h,i int32
if l0!=0{goto c
}
d=Fn10974(m,23672256,22,8496,l1,112)
e=m.ExcPending
if e!=0{goto a
}
a=d
d:f=Fn10975(m,a)
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto e
}
if a!=0{goto f
}
b:return
c:b=Fn10977(m,l0,l1,112)
c=m.ExcPending
if c==0{a=b
goto d
}
a:return
e:return
f:Fn10958(m,a)
h=m.ExcPending
if h!=0{goto a
}
Fn11415(m,a)
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn10989(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[108]))
if e==0{goto c
}
g=Fn10967(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto d
}
b=2
e: *_i32(a,uint32(l1)+8)=b
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:Fn10898(m,8786758,8,8828662,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:b=3
goto e
}
func Fn10990(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[108]))
if e==0{goto c
}
g=Fn10967(m,16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto d
}
b=2
e: *_i32(a,uint32(l1)+8)=b
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:Fn10898(m,8786758,8,8890730,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:b=3
goto e
}
func Fn11002(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
b= *(*int32)(unsafe.Add(a,_consts[109]))
if b!=0{*_i32(a,uint32(b)+16)=0
}else{}
c= *(*int32)(unsafe.Add(a,_consts[110]))
if c!=0{*_i32(a,uint32(c)+16)=0
}else{}
*_i32(a,uint32(l1)+8)=3
return
}
func Fn11072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
d=Fn11073(m,l3^1,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if l2==0{goto c
}
b:m.G0=a+16
return d
a:return 0
c:Fn11415(m,l0)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn11079(m*base.Module)int32{a:=m.M
var b,f,g,c,d,h,i,e int32
b= *(*int32)(unsafe.Add(a,_consts[111]))
if b!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[112]))
if c==0{goto b
}
d=28087280
h=Fn14104(m,c,d)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
if h!= -1{goto d
}
e=0
e:return e
a:f=m.T0[b].(func(*base.Module)int32)(m)
a=m.M
g=m.ExcPending
if g==0{return f
}
c:return 0
b:return 0
d:e=d
goto e
}
func Fn11086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var f,a,c,g,d,h,e int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
c=Fn11087(m,l0,l1,l2,l3)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
if uint32(l1)<=uint32(c){d=l1-1
h=0
*(*uint8)(unsafe.Add(b,uint32(l0+d)))=uint8(h)
e=d
}else{e=c
}
m.G0=a+16
return e
}
func Fn11096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,c,f,b int32
if l2&64!=0{*_i32(a,uint32(l0)+8)=11
return-1
}
d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(d))
c=Fn13327(m,e,base.I64_extend_i32_s(l1))
a=m.M
if c==0{b=0
}else{f= *_i32(a,uint32(c))
b=f
}
if b==0{*_i32(a,uint32(l0)+8)=5
return-1
}
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
return 0
}
func Fn11102(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c=0
if l0== -1{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if d==0{b=c
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[114]))
if e==0{b=c
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[115]))
if f!=l0{b=c
goto a
}
g= *(*int32)(unsafe.Add(a,_consts[116]))
h=m.T0[g].(func(*base.Module)int32)(m)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b=h
a:return b
b:return 1
c:return 0
}
func Fn11110(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o int64
var f,p,q,g,r,h,s,i,j,c,t,k,e,d,l,u int32
var v,w,x int32
b=base.I64_extend_i32_s(l1)
f=0
p=int32(*_u8(a,uint32(l0)+8))
if p&4!=0{goto e
}
h= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h+(s|base.I32_wrap_i64(b))<<2))
if i== -1{e=f
goto a
}
j=i
f:c=j+h
o= *_i64(a,uint32(c)+16)
if o!=b{goto b
}
t= *_i32(a,uint32(c)+24)
if t!=0{goto b
}
d=c
c:if d==0{goto g
}
l= *_i32(a,uint32(d))
u=int32(*_u8(a,uint32(l0)+56))
if u==1{goto h
}
Fn11415(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
i:w=Fn13312(m,l0,b)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
return base.B2i32(w==0)
a:d=e
goto c
e:n=int64(*_u32(a,uint32(l0)+20))
if uint64(b)<uint64(n){goto j
}
k:d=0
goto c
j:q= *_i32(a,uint32(l0)+16)
g=q+base.I32_wrap_i64(b)<<4
r=int32(*_u8(a,uint32(g)+8))
if r!=0{e=g
goto a
}
goto k
l:e=f
goto a
b:k= *_i32(a,uint32(c)+12)
if k!= -1{j=k
goto f
}
goto l
g:return 0
h:Fn38023(m,l)
a=m.M
goto i
d:return 0
}
func Fn11149(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
if c==0{return-1
}
d=Fn11211(m,c,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
f=int32(*_u16(a,uint32(l0)+80))
g= *_i32(a,uint32(b))
h=int32(*_u16(a,uint32(g)+80))
i=f&65527|h&8
*_u16(a,uint32(l0)+80)=uint16(i)
return d
}
func Fn11150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,g,h,e,i,f,j,k int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
if c!=0{goto c
}
e=0
d:Fn13803(m,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f= *_i32(a,uint32(b)+32)
if f!=0{goto e
}
b:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return e
c:if l1!=0{goto f
}
d=7
g:g=Fn11206(m,c,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e=g
goto d
f:d=3
goto g
a:return 0
e:Fn11415(m,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn11237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,g,e,f,h,i,b int32
a=0
d=Fn11236(m,l0,a,a)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
if d==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(d)))
if e==0{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(e)+32))
if f==0{b=a
goto a
}
h=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l0,l1,l2,l3)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
b=h
a:return b
b:return 0
}
func Fn11242(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,g,b,c,h,f,i,j int32
d=0
e= *_i32(a,uint32(l0)+116)
if e!=0{goto a
}
b=d
b:if l1!=0{goto c
}
f=d
d: *_i32(a,uint32(l0)+116)=f
if b!=0{goto e
}
f:return
a:g= *_i32(a,uint32(e)+20)
b=g
goto b
c:c= *_i32(a,uint32(l1)+24)
h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
f=c
goto d
e:i= *_i32(a,uint32(b)+24)
Fn13499(m,i)
a=m.M
j=m.ExcPending
if j==0{goto f
}
return
}
func Fn11372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=Fn11851(m,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto c
}
h= *_i32(a,uint32(l1<<2)+uint32(_consts[117]))
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=i
d:k=m.G0
m.G0=k+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:b= -1
goto d
}
func Fn11506(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var i,c,j,d,e,k,f,g,l,n,o,h,a,p int32
i=m.G0
c=i-16
m.G0=c
j= *(*int32)(unsafe.Add(b,_consts[118]))
if j==0{goto b
}
c:m.G0=c+16
return
b:d=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+8)))
if d==10{goto d
}
f=l2
g=d
e:switch g&255-2{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8,9,13,15:goto n
case 10:goto o
case 11:goto p
case 12:goto q
case 14:goto r
case 16:goto s
case 17:goto t
default:h=8793884
}
u:a=h
a: *(*int32)(unsafe.Add(b,uint32(c)+4))=a
*(*int32)(unsafe.Add(b,uint32(c)))=l1
Fn11510(m,l0,8754513,c)
b=m.M
p=m.ExcPending
if p!=0{goto v
}
goto c
s:h=8787396
goto u
g:a=8879606
goto a
f:a=8905609
goto a
n:base.Wasm_trap_unreachable()
for{}
t:a=8524527
goto a
r:a=9023364
goto a
q:a=9017202
goto a
k:a=8423666
goto a
p:a=8952703
goto a
o:a=8952984
goto a
m:a=8987399
goto a
j:a=8850815
goto a
i:a=8524692
goto a
h:a=8482294
goto a
l:l= *(*int32)(unsafe.Add(b,uint32(f)))
n= *(*int32)(unsafe.Add(b,uint32(l)+16))
o= *(*int32)(unsafe.Add(b,uint32(n)+4))
a=o+20
goto a
d:e= *(*int32)(unsafe.Add(b,uint32(l2)))
k=int32(*(*uint8)(unsafe.Add(b,uint32(e)+16)))
f=e+8
g=k
goto e
v:return
}
func Fn11507(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var i,c,j,d,e,k,f,g,l,n,o,h,a,p int32
i=m.G0
c=i-16
m.G0=c
j= *(*int32)(unsafe.Add(b,_consts[118]))
if j==0{goto b
}
c:m.G0=c+16
return
b:d=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+8)))
if d==10{goto d
}
f=l2
g=d
e:switch g&255-2{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8,9,13,15:goto n
case 10:goto o
case 11:goto p
case 12:goto q
case 14:goto r
case 16:goto s
case 17:goto t
default:h=8793884
}
u:a=h
a: *(*int32)(unsafe.Add(b,uint32(c)+4))=a
*(*int32)(unsafe.Add(b,uint32(c)))=l1
Fn11510(m,l0,8754309,c)
b=m.M
p=m.ExcPending
if p!=0{goto v
}
goto c
s:h=8787396
goto u
g:a=8879606
goto a
f:a=8905609
goto a
n:base.Wasm_trap_unreachable()
for{}
t:a=8524527
goto a
r:a=9023364
goto a
q:a=9017202
goto a
k:a=8423666
goto a
p:a=8952703
goto a
o:a=8952984
goto a
m:a=8987399
goto a
j:a=8850815
goto a
i:a=8524692
goto a
h:a=8482294
goto a
l:l= *(*int32)(unsafe.Add(b,uint32(f)))
n= *(*int32)(unsafe.Add(b,uint32(l)+16))
o= *(*int32)(unsafe.Add(b,uint32(n)+4))
a=o+20
goto a
d:e= *(*int32)(unsafe.Add(b,uint32(l2)))
k=int32(*(*uint8)(unsafe.Add(b,uint32(e)+16)))
f=e+8
g=k
goto e
v:return
}
func Fn11698(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,g,h,i,j,k int32
d= *_i32(a,uint32(l0)+28)
if d!=1{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[119]))
h= *_i32(a,uint32(l0)+16)
i= *(*int32)(unsafe.Add(a,_consts[120]))
j= *_i32(a,uint32(i)+92)
Fn11630(m,g,h,j,l0+48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:c=1
Fn11502(m,c,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn11813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,b,d,e,f int32
Fn11794(m,l0,l1,l2,l3,l4,1,0)
a=m.M
c=m.ExcPending
if c!=0{return
}
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=d|8388608
e= *_i32(a,uint32(b)+204)
if e==0{f= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=f|16
}else{}
return
}
func Fn11863(m*base.Module){a:=m.M
var f,b,c,d,e,g int32
f=m.G0
b=f-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[121]))
d= *(*int32)(unsafe.Add(a,_consts[122]))
if uint32(d)<uint32(c){e=c-d
}else{e=0
}
*_i32(a,uint32(b))=e
Fn13872(m,64,8738367,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn11929(m*base.Module,l0 int32){a:=m.M
var b,e,f,c,g,d,h,i,j int32
b= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(b)))
if e!=1{goto a
}
f=int32(*_u8(a,uint32(b)+17))
if f==0{goto a
}
c= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(c))
d=g-1
*_i32(a,uint32(c))=d
if d!=0{goto a
}
h= *_i32(a,uint32(b)+8)
Fn13802(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j==0{return
}
b:return
}
func Fn12009(m*base.Module,l0 int32)int32{a:=m.M
var b,e,d,f,g,h,i,c int32
b= *_i32(a,uint32(l0)+12)
e=int32(*_u8(a,uint32(b)))
if e==1{c=b
}else{d= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(d)+24))
if f&252!=204{c=b
}else{g= *(*int32)(unsafe.Add(a,_consts[123]))
h= *_i32(a,uint32(d)+16)
i= *_i32(a,uint32(g+h<<2))
c=i
}
}
return c
}
func Fn12052(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=g
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(l0)+8)
g=Fn11837(m,f,b+12,b+8,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+8)
Fn12053(m,e+20,i)
a=m.M
j=m.ExcPending
if j==0{m.G0=b+16
return
}
a:return
}
func Fn12077(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+4)=d
g= *(*int32)(unsafe.Add(a,_consts[124]))
Fn13876(m,g,8409122,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+16
return
}
func Fn12099(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h int32
c=0
*(*uint8)(unsafe.Add(a,_consts[125]))=uint8(c)
d=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
if d!=1{goto c
}
Fn12022(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:e= *(*int32)(unsafe.Add(a,_consts[127]))
if e!=0{goto d
}
b= *(*int32)(unsafe.Add(a,_consts[128]))
if b!=0{goto e
}
b:return
d:Fn11491(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
e:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn12184(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g int32
var h int64
b= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(b)+8)
if d==4{h= *_i64(a,uint32(b))
e= *_i32(a,uint32(l1)+12)
c=l0+e
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=h^ -1
return l1+28
}
f=Fn12185(m,l0,l1,b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn12388(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(l1)+32)
b=l0+d
e=int32(*_u8(a,uint32(b)+8))
if e==0{*_i32(a,uint32(b)+8)=1
}else{}
Fn12387(m,l0+16,c,b,l1,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
return g+56
}
func Fn12461(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,b,f,g int32
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(c))
*_i32(a,uint32(l0+d+e<<2))=b
f=int32(*_u8(a,uint32(c)+9))
if f!=0{g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
}else{}
return l1+28
}
func Fn12470(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(d))
*_i32(a,uint32(b))=e
Fn13876(m,0,9557515,b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
m.G0=b+16
return g
}
func Fn12669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
Fn12572(m,f,l0+g,8,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(l0))
return i+28
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12677(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
h=Fn12579(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return h
a: *_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1)+8)
Fn12598(m,l0+d,e,1,l1,l0)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0))
return g+28
}
b:return 0
}
func Fn12681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
Fn11496(m,f,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+i)+8)=1
j= *_i32(a,uint32(l0))
return j+28
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12725(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(l1)+8)
if int32(uint32(f)>>(uint(g<<1+6)%32))&3!=0{c= -2147483648
}else{c=0
}
*_i32(a,uint32(b)+24)=d&2147483647|c
return l1+28
}
func Fn13052(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+8)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f+g
return l1+28
}
func Fn13056(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+8)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_add(g,f)
return l1+28
}
func Fn13059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+8)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=g-f
return l1+28
}
func Fn13065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+8)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_sub(g,f)
return l1+28
}
func Fn13067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+8)
f= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f*g
return l1+28
}
func Fn13071(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+8)
f= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+4)
g= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=base.F64_mul(g,f)
return l1+28
}
func Fn13136(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b int32
var c,d,e int64
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i64(a,uint32(b))
d=c+1
if d<c{*_i32(a,uint32(b)+8)=5
e=4890909195324358656
}else{e=d
}
*_i64(a,uint32(b))=e
return l1+28
}
func Fn13140(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b int32
var c,d,e int64
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i64(a,uint32(b))
d=c-1
if c<=d{*_i32(a,uint32(b)+8)=5
e= -4332462841530417152
}else{e=d
}
*_i64(a,uint32(b))=e
return l1+28
}
func Fn13142(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
var f,g int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
f= *_i64(a,uint32(b))
e= *_i32(a,uint32(l1)+12)
c=l0+e
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=f
g= *_i64(a,uint32(b))
*_i64(a,uint32(b))=g+1
return l1+28
}
func Fn13144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
var f,g int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
f= *_i64(a,uint32(b))
e= *_i32(a,uint32(l1)+12)
c=l0+e
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=f
g= *_i64(a,uint32(b))
*_i64(a,uint32(b))=g-1
return l1+28
}
func Fn13173(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1!=2{goto a
}
b= *_i32(a,uint32(l0)+36)
if b==0{goto a
}
f= *_i32(a,uint32(l2))
g= *_i32(a,uint32(l2)+4)
m.T0[b].(func(*base.Module,int32,int32))(m,f,g)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn13179(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,c,h,i,j,d,e int32
_=j
f= *(*int32)(unsafe.Add(a,_consts[129]))
if f<=5{b=8948397
g=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
if g!=0{}else{c=28095636
h=Fn37997(m,l0)
a=m.M
Fn9138(m,c,l0,h)
a=m.M
i=Fn37997(m,b)
a=m.M
Fn9138(m,c,b,i)
a=m.M
Fn9138(m,28095636,28093064,4)
a=m.M
}
j=28093064
d= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=d+1
e=d
}else{e= -1
}
return e
}
func Fn13181(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+72)
if b!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l1))
g=m.T0[b].(func(*base.Module,int32)int32)(m,f)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=g+i
goto c
}
return
}
func Fn13200(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
b= *(*int32)(unsafe.Add(a,_consts[131]))
if b==0{*_i32(a,uint32(l1)+8)=1
return
}
e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=e+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
return
}
func Fn13414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,d,i,e,b,f int32
g= *(*int32)(unsafe.Add(a,_consts[132]))
c=Fn13251(m,g,l0,l1)
a=m.M
if c!=0{h= *_i32(a,uint32(c))
d= *_i32(a,uint32(h+20))
i= *(*int32)(unsafe.Add(a,_consts[133]))
if d!=0{e=d
}else{e=i
}
b=e
}else{b=0
}
if b!=0{f=b+20
}else{f=0
}
return f
}
func Fn13438(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,c,i,b,j int32
d=int32(*_u8(a,uint32(l0)+96))
if d!=0{goto a
}
b:f= *_i32(a,uint32(l0)+80)
g= *_i32(a,uint32(f)+284)
h= *_i32(a,uint32(g)+16)
c= *_i32(a,uint32(l0)+48)
i= *_i32(a,uint32(c)+16)
b=0
Fn12023(m,h,c,i,b,b,b,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
a:Fn13803(m,l0+88)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+96)=0
goto b
}
c:return
}
func Fn13439(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,c,i,b,j int32
d=int32(*_u8(a,uint32(l0)+96))
if d!=0{goto a
}
b:f= *_i32(a,uint32(l0)+80)
g= *_i32(a,uint32(f)+284)
h= *_i32(a,uint32(g)+20)
c= *_i32(a,uint32(l0)+48)
i= *_i32(a,uint32(c)+16)
b=0
Fn12023(m,h,c,i,b,b,b,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
a:Fn13803(m,l0+88)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+96)=0
goto b
}
c:return
}
func Fn13524(m*base.Module,l0 int32){a:=m.M
var f,b,d,c,g,e int32
f=m.G0
b=f-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[134]))
if d!=0{goto a
}
b:m.G0=b+16
return
a:c=d
c: *_i32(a,uint32(b)+12)=l0
Fn13173(m,c+8,2,l0)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
e= *_i32(a,uint32(c))
if e!=0{c=e
goto c
}
goto b
d:return
}
func Fn13550(m*base.Module,l0 int32)int32{a:=m.M
var k,l,e,f,g,s,n,h,b,t,u,v,i,o,p,c int32
var q,d,j,r int32
k= *(*int32)(unsafe.Add(a,_consts[135]))
if k==0{goto d
}
b=k
e:t= *_i32(a,uint32(l0)+20)
if b==t{goto f
}
u=int32(*_u8(a,uint32(l0)+5))
if u&8==0{goto g
}
v= *_i32(a,uint32(l0)+32)
i= *_i32(a,uint32(v)+20)
if b==0{goto h
}
o=1
if i==b{j=o
goto a
}
p=i
i:c= *_i32(a,uint32(p)+8)
if c!=0{goto j
}
k:if c!=0{j=o
goto a
}
q=b
l:d= *_i32(a,uint32(q)+8)
if i!=d{goto m
}
b:j=base.B2i32(d!=0)
a:r=j
n:return r
d:l= *(*int32)(unsafe.Add(a,_consts[136]))
if l!=0{goto o
}
p:h=0
c:b=h
goto e
o:e=l
q:f= *_i32(a,uint32(e)+12)
if f!=0{goto r
}
s:n= *_i32(a,uint32(e)+32)
if n!=0{e=n
goto q
}
goto p
r:g= *_i32(a,uint32(f)+12)
s=int32(*_u8(a,uint32(f)))
if s!=1{h=g
goto c
}
if g!=0{h=g
goto c
}
goto s
f:return 1
g:return 0
h:r=0
goto n
j:if b!=c{p=c
goto i
}
goto k
m:if d!=0{q=d
goto l
}
goto b
goto b
}
func Fn13590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,s,b,f,t,l,g,n,c,d,o,u,v,p,h int32
var q,i,e,w int32
var r,x int64
j= *_i32(a,uint32(l0)+16)
k=j+48
s= *(*int32)(unsafe.Add(a,_consts[120]))
b= *_i32(a,uint32(s)+100)
f= *_i32(a,uint32(k)+16)
t= *_i32(a,uint32(k)+12)
r= *_i64(a,uint32(b)+8)
l= *_i32(a,uint32(f+(t|base.I32_wrap_i64(r))<<2))
if l== -1{goto d
}
g=l+f
n= *_i32(a,uint32(g)+24)
if n==b{i=g
goto b
}
c=g
d=n
e:x= *_i64(a,uint32(c)+16)
if x!=r{goto a
}
if d==0{goto a
}
o= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(b)+16)
if o!=u{goto a
}
v=Fn37983(m,d+20,b+20,o)
a=m.M
if v==0{i=c
goto b
}
a:p= *_i32(a,uint32(c)+12)
if p== -1{goto f
}
h=p+f
q= *_i32(a,uint32(h)+24)
if q!=b{c=h
d=q
goto e
}
i=h
b:e=i
c:if e==0{goto g
}
w= *_i32(a,uint32(e))
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l2))=w
*_i32(a,uint32(l3))=l0
return 0
d:e=0
goto c
f:e=0
goto c
g:return-1
}
func Fn13801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,w,b,j,x,N,k,y,z,d,O,l,e,P,A,n int32
var B,c,o,C,Q,p,D,E,f,R,q,g,S,F,r,G int32
var s,H,T,t,I,J,h,U,u,i,V,K,v int32
_,_,_=O,R,U
L=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
if L!=0{goto d
}
w=28095636
b=Fn37997(m,l0)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[137]))
x=(j+b)&536870911
*(*int32)(unsafe.Add(a,_consts[137]))=x
N= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=N+base.B2i32(uint32(x)<uint32(j))+int32(uint32(b)>>29)
k=j&63
if k!=0{goto e
}
l=l0
e=b
f:if uint32(e)<64{goto g
}
P=Fn9135(m,w,l,e&-64)
a=m.M
A=P
n=e&63
h:if n==0{goto a
}
base.MemoryCopy(m,int32(28095660),A,n)
a:B=28095636
c=Fn37997(m,l1)
a=m.M
o= *(*int32)(unsafe.Add(a,_consts[137]))
C=(o+c)&536870911
*(*int32)(unsafe.Add(a,_consts[137]))=C
Q= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=Q+base.B2i32(uint32(C)<uint32(o))+int32(uint32(c)>>29)
p=o&63
if p!=0{goto i
}
q=l1
g=c
j:if uint32(g)<64{goto k
}
S=Fn9135(m,B,q,g&-64)
a=m.M
F=S
r=g&63
l:if r==0{goto b
}
base.MemoryCopy(m,int32(28095660),F,r)
b:if l3!=0{goto m
}
d:return
e:y=28095660
z=y+k
d=64-k
if uint32(b)<uint32(d){goto n
}
if d!=0{goto o
}
p:O=Fn9135(m,w,y,64)
a=m.M
l=l0+d
e=b-d
goto f
n:if b==0{goto a
}
base.MemoryCopy(m,z,l0,b)
goto a
o:base.MemoryCopy(m,z,l0,d)
goto p
g:A=l
n=e
goto h
i:D=28095660
E=D+p
f=64-p
if uint32(c)<uint32(f){goto q
}
if f!=0{goto r
}
s:R=Fn9135(m,B,D,64)
a=m.M
q=l1+f
g=c-f
goto j
q:if c==0{goto b
}
base.MemoryCopy(m,E,l1,c)
goto b
r:base.MemoryCopy(m,E,l1,f)
goto s
k:F=q
r=g
goto l
m:G=28095636
s= *(*int32)(unsafe.Add(a,_consts[137]))
H=(s+l3)&536870911
*(*int32)(unsafe.Add(a,_consts[137]))=H
T= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=T+base.B2i32(uint32(H)<uint32(s))+int32(uint32(l3)>>29)
t=s&63
if t!=0{goto t
}
u=l2
i=l3
u:if uint32(i)<64{goto v
}
V=Fn9135(m,G,u,i&-64)
a=m.M
K=V
v=i&63
w:if v==0{goto c
}
base.MemoryCopy(m,int32(28095660),K,v)
c:goto d
t:I=28095660
J=I+t
h=64-t
if uint32(l3)<uint32(h){goto x
}
if h!=0{goto y
}
z:U=Fn9135(m,G,I,64)
a=m.M
u=l2+h
i=l3-h
goto u
x:if l3==0{goto c
}
base.MemoryCopy(m,J,l2,l3)
goto c
y:base.MemoryCopy(m,J,l2,h)
goto z
v:K=u
v=i
goto w
}
func Fn13835(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,d,h,i int32
b= *(*int32)(unsafe.Add(a,_consts[139]))
e= *_i32(a,uint32(b)+24)
f= *_i32(a,uint32(b)+16)
c=Fn11462(m,(e-int32(uint32(f^-1)>>30)&1)<<4+56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i64(a,uint32(c))=0
d=c+8
h= *(*int32)(unsafe.Add(a,_consts[139]))
Fn13598(m,d,h)
a=m.M
i=m.ExcPending
if i==0{return d
}
a:return 0
}
func Fn13867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,b,c,d,e,j,k,l,n,o,p,f,q,g,r,s int32
var t,h,u int32
i=m.G0
b=i-16
m.G0=b
if l1==0{goto c
}
h=l1
d: *_i32(a,uint32(b)+8)=l4
Fn13869(m,l0,h,l2,l3,l4)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
m.G0=b+16
return
c:c=b+12
d=b+4
if base.I32_popcnt(l0)!=1{goto a
}
e=base.I32_ctz(l0)
if 14<uint32(e){goto a
}
if int32(1)<<(uint(e)%32)&30671==0{goto a
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
if j!=0{goto f
}
n=Fn12007(m)
a=m.M
if n==0{goto a
}
o=Fn12015(m)
a=m.M
*_i32(a,uint32(c))=o
p=Fn12016(m)
a=m.M
f=p
g: *_i32(a,uint32(d))=f
q= *_i32(a,uint32(c))
if q==0{goto b
}
h:t= *_i32(a,uint32(b)+12)
h=t
goto d
b:r= *(*int32)(unsafe.Add(a,_consts[120]))
s= *_i32(a,uint32(r)+44)
*_i32(a,uint32(c))=s
goto h
a:g=0
*_i32(a,uint32(d))=g
*_i32(a,uint32(c))=g
goto b
f:k= *(*int32)(unsafe.Add(a,_consts[141]))
*_i32(a,uint32(c))=k
l= *(*int32)(unsafe.Add(a,_consts[142]))
f=l
goto g
e:return
}
func Fn13870(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,d,e,i,j,k,l,n,o,f,p,g,q,r int32
var s,t,u int32
h=m.G0
b=h-16
m.G0=b
c=b+12
d=b+8
if base.I32_popcnt(l0)!=1{goto a
}
e=base.I32_ctz(l0)
if 14<uint32(e){goto a
}
if int32(1)<<(uint(e)%32)&30671==0{goto a
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
if i!=0{goto c
}
l=Fn12007(m)
a=m.M
if l==0{goto a
}
n=Fn12015(m)
a=m.M
*_i32(a,uint32(c))=n
o=Fn12016(m)
a=m.M
f=o
d: *_i32(a,uint32(d))=f
p= *_i32(a,uint32(c))
if p==0{goto b
}
e: *_i32(a,uint32(b)+4)=l2
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
Fn13869(m,l0,s,t,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
m.G0=b+16
return
b:q= *(*int32)(unsafe.Add(a,_consts[120]))
r= *_i32(a,uint32(q)+44)
*_i32(a,uint32(c))=r
goto e
a:g=0
*_i32(a,uint32(d))=g
*_i32(a,uint32(c))=g
goto b
c:j= *(*int32)(unsafe.Add(a,_consts[141]))
*_i32(a,uint32(c))=j
k= *(*int32)(unsafe.Add(a,_consts[142]))
f=k
goto d
f:return
}
func Fn13871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,d,c,e,f,k,l,n,o,p,q,g,r,h,s int32
var t,u,i,v int32
j=m.G0
b=j-16
m.G0=b
if l0==0{goto c
}
i=l0
d: *_i32(a,uint32(b)+8)=l3
Fn13869(m,64,i,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
c:d=64
c=b+12
e=b+4
if base.I32_popcnt(d)!=1{goto a
}
f=base.I32_ctz(d)
if 14<uint32(f){goto a
}
if int32(1)<<(uint(f)%32)&30671==0{goto a
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
if k!=0{goto f
}
o=Fn12007(m)
a=m.M
if o==0{goto a
}
p=Fn12015(m)
a=m.M
*_i32(a,uint32(c))=p
q=Fn12016(m)
a=m.M
g=q
g: *_i32(a,uint32(e))=g
r= *_i32(a,uint32(c))
if r==0{goto b
}
h:u= *_i32(a,uint32(b)+12)
i=u
goto d
b:s= *(*int32)(unsafe.Add(a,_consts[120]))
t= *_i32(a,uint32(s)+44)
*_i32(a,uint32(c))=t
goto h
a:h=0
*_i32(a,uint32(e))=h
*_i32(a,uint32(c))=h
goto b
f:l= *(*int32)(unsafe.Add(a,_consts[141]))
*_i32(a,uint32(c))=l
n= *(*int32)(unsafe.Add(a,_consts[142]))
g=n
goto g
e:return
}
func Fn13893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,e int32
var b int64
if l1==0{*(*int32)(unsafe.Add(a,_consts[143]))=524288
return 0
}
c= *_i32(a,uint32(l0))
b=Fn13420(m,l1,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if 0<=b{goto b
}
Fn13870(m,2,8679763,0)
a=m.M
e=m.ExcPending
if e==0{return-1
}
a:return 0
b: *(*uint32)(unsafe.Add(a,_consts[143]))=uint32(b)
return 0
}
func Fn13968(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,f,g,h,i,e int32
c= *_i32(a,uint32(l0)+uint32(_consts[144]))
if c!=0{goto a
}
b:return
a:b=c
c:d= *_i32(a,uint32(b)+16)
if d!=0{goto d
}
e:e= *_i32(a,uint32(b)+24)
if e!=0{b=e
goto c
}
goto b
d:f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b)+12)
m.T0[l1].(func(*base.Module,int32,int32,int32,int32,int32))(m,f,g,d,h,l2)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn14014(m*base.Module,l0 int32)int32{c:=m.M
var a,f,g,d,h,i,e,b int32
a=0
if l0<a{b=a
}else{f= *(*int32)(unsafe.Add(c,_consts[145]))
if f<=l0{b=a
}else{g= *(*int32)(unsafe.Add(c,_consts[146]))
d=g+l0*12
h=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
if h!=1{b=a
}else{i=int32(*(*uint8)(unsafe.Add(c,uint32(d)+2)))
if i!=0{e=2
}else{e=1
}
b=e
}
}
}
return b
}
func Fn14091(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d=Fn14089(m,1,l0,0,28120268,28120304,4096,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
*(*int32)(unsafe.Add(b,_consts[147]))=d
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn14092(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d=Fn14089(m,2,0,l0,28120268,28120304,4096,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
*(*int32)(unsafe.Add(b,_consts[147]))=d
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn14125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
if uint32(l1-1025)<=4294966271{*(*int32)(unsafe.Add(a,_consts[147]))=28
return-1
}
b=1
c=l1-b
d=l0+int32(uint32(c)>>3)
e=int32(*_u8(a,uint32(d)))
f=int32(int64(e)|int64(b<<(uint(c&7)%32)))
*_u8(a,uint32(d))=uint8(f)
return 0
}
func Fn14260(m*base.Module){a:=m.M
var b,c,d,e,f,g int32
_=c
b=0
*(*int32)(unsafe.Add(a,_consts[148]))=b
c=28158636
d= *(*int32)(unsafe.Add(a,_consts[149]))
Fn38023(m,d)
a=m.M
*(*int32)(unsafe.Add(a,_consts[149]))=b
e=int32(*(*uint8)(unsafe.Add(a,_consts[150])))
if e==1{goto a
}
b:return
a:f=0
*(*uint8)(unsafe.Add(a,_consts[150]))=uint8(f)
Fn14259(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return
}
func Fn14312(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f,g,h,d int32
c=0
e=int32(*_u8(a,uint32(l0)+8))
if e==c{goto b
}
a:g=1
*_u8(a,uint32(l0)+8)=uint8(g)
d=c
c:return d
d:h=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0))=b+1
d=h
goto c
b:b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
if b!=f{goto d
}
goto a
goto a
}
func Fn14313(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
c=int32(*_u8(a,uint32(l0)+8))
if c==0{goto b
}
a:e=1
*_u8(a,uint32(l0)+8)=uint8(e)
return 0
c:f= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=b+4
return f
b:d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0))
if 3<uint32(d-b){goto c
}
goto a
goto a
}
func Fn14314(m*base.Module,l0 int32)int64{a:=m.M
var c,d,b,e int32
var f int64
c=int32(*_u8(a,uint32(l0)+8))
if c==0{goto b
}
a:e=1
*_u8(a,uint32(l0)+8)=uint8(e)
return 0
c:f= *_i64(a,uint32(b))
*_i32(a,uint32(l0))=b+8
return f
b:d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0))
if 7<uint32(d-b){goto c
}
goto a
goto a
}
func Fn14325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,r,s,j,t,k,u,l,n,d,v,o,g,c int32
var p,q,e int32
var f,w,x,y int64
h=0
b= *(*int32)(unsafe.Add(a,_consts[151]))
if b==h{e=h
goto a
}
f=int64(*_u32(a,uint32(l0)+8))
i=0
r=int32(*_u8(a,uint32(b)+8))
if r&4!=0{goto f
}
k= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(k+(u|base.I32_wrap_i64(f))<<2))
if l== -1{g=i
goto b
}
n=l
g:d=n+k
x= *_i64(a,uint32(d)+16)
if x!=f{goto c
}
v= *_i32(a,uint32(d)+24)
if v!=0{goto c
}
c=d
d:p=0
q=base.B2i32(c!=p)
if l1==p{e=q
goto a
}
if c==0{e=q
goto a
}
y= *_i64(a,uint32(c))
*_i64(a,uint32(l1))=y
e=1
a:return e
b:c=g
goto d
f:w=int64(*_u32(a,uint32(b)+20))
if uint64(f)<uint64(w){goto h
}
i:c=0
goto d
h:s= *_i32(a,uint32(b)+16)
j=s+base.I32_wrap_i64(f)<<4
t=int32(*_u8(a,uint32(j)+8))
if t!=0{g=j
goto b
}
goto i
e:g=i
goto b
c:o= *_i32(a,uint32(d)+12)
if o!= -1{n=o
goto g
}
goto e
goto e
}
func Fn14335(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
var j int64
_=f
b= *_i32(a,uint32(l0))
c= *(*int32)(unsafe.Add(a,_consts[152]))
if c==0{goto a
}
d=int32(*_u8(a,uint32(b)+8))
if d!=8{goto a
}
e= *_i32(a,uint32(b))
j=int64(*_u32(a,uint32(e)+8))
f=Fn13312(m,c,j)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:Fn13803(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
}
func Fn14427(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1!=0{goto c
}
a:g=m.G0
m.G0=g+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *(*int32)(unsafe.Add(a,_consts[153]))
if b==0{Fn38023(m,l1)
a=m.M
goto a
}
m.T0[b].(func(*base.Module,int32))(m,l1)
a=m.M
f=m.ExcPending
if f==0{goto a
}
return
}
func Fn14461(m*base.Module,l0 int32)int32{a:=m.M
var f,b,c,d,g,h,e,i,j,k int32
f= *_i32(a,uint32(l0)+12)
if f!=0{b=l0+4
c= *_i32(a,uint32(b)+8)
if c!=0{d=c-1
*_i32(a,uint32(b)+8)=d
g= *_i32(a,uint32(b)+4)
h=int32(*_u8(a,uint32(g+d)))
e=h
}else{e= -1
}
return e
}
i= *_i32(a,uint32(l0))
j=Fn37930(m,i)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
return j
}
func Fn14531(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l1))=l0
b= *_i32(a,uint32(l0)+12)
if b==0{*_i32(a,uint32(l0)+16)=l1
}else{*_i32(a,uint32(b)+4)=l1
}
*_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1)+8)=b
*_i32(a,uint32(l0)+12)=l1
return
}
func Fn14547(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(c)+28)
if d==0{goto a
}
b=Fn14735(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if b==0{goto a
}
f= *_i32(a,uint32(b)+44)
if f==6{goto d
}
c:i= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(i)+12)=1
return
a:return
b:return
e:Fn14716(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
d:g= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(l1)+28)
if g==h{goto e
}
goto c
goto c
}
func Fn14655(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f int32
if l2==0{goto b
}
c= *_i32(a,uint32(l2)+24)
if c!=0{goto a
}
b= *_i32(a,uint32(l2)+4)
if b==0{goto b
}
d= *_i32(a,uint32(b))
if d==163{goto a
}
b:e= *_i32(a,uint32(l0)+76)
if e!=0{goto a
}
Fn14611(m,l0,l1,l2,598)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a:return
c:return
}
func Fn14723(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f int32
var g,h int64
c= *_i32(a,uint32(l0)+124)
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d))
b=m.T0[e].(func(*base.Module,int32,int32)int32)(m,c,68)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(b)+44)=4
g= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+48)=g
h= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+36)=h
return b
}
func Fn14727(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,f,e int32
if l0==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c==0{goto a
}
a=c
c:d= *(*int32)(unsafe.Add(b,uint32(a)+28))
if d==0{goto b
}
f= *(*int32)(unsafe.Add(b,uint32(d)))
if f!=48{goto b
}
return a
a:return 0
b:e= *(*int32)(unsafe.Add(b,uint32(a)+8))
if e!=0{a=e
goto c
}
goto a
goto a
}
func Fn14738(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b,g int32
var h,i int64
c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(c)+124)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e))
b=m.T0[f].(func(*base.Module,int32,int32)int32)(m,d,68)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(b)+44)=l1
h= *_i64(a,uint32(c))
*_i64(a,uint32(b)+48)=h
i= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+36)=i
return b
}
func Fn14755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,c int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+300)
e= *_i32(a,uint32(l0)+312)
f= *_i32(a,uint32(l0)+uint32(_consts[154]))
Fn14464(m,l0,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=Fn14470(m,l0,l1,e,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[154]))=b
if b!=0{goto c
}
c= -48
d:return c
b:return-28
a:return 0
c:c=0
goto d
}
func Fn14809(m*base.Module,l0 int32){a:=m.M
base.MemoryFill(m,l0,int32(0),int32(88))
*_i64(a,uint32(l0)+32)=7046029288634856825
*_i64(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)=6983438078262162902
return
}
func Fn14976(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var L,b,N,g,e,s,t,O,P,u,v,Q,w,x,o,y int32
var R,z,S,A,B,p,j,q,r,c,C,T,U,V,l,f int32
var D,E,k,d,W int32
var h,X,F,G,Y,Z,aa,ab,i,n,H,I,ac,J,K int64
L=m.G0
b=L-48
m.G0=b
N=m.G0
g=N-16
if l0!=0{goto e
}
if l1==0{goto e
}
d= -1
a:W= *_i32(a,uint32(b)+20)
ac= *_i64(a,uint32(b))
m.G0=b+48
if W!=1{goto f
}
J=0
g:if d!=0{goto h
}
K=J
i:return K
e:e=5
if uint32(l1)<uint32(e){goto j
}
h=0
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
u= *_i32(a,uint32(l0))
if u== -47205080{goto k
}
if u&-16!=407710288{goto l
}
v=8
if uint32(l1)<uint32(v){k=v
goto b
}
*_i32(a,uint32(b)+20)=1
Q= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=8
*_i32(a,uint32(b)+28)=Q-407710288
X=int64(*_u32(a,uint32(l0)+4))
*_i64(a,uint32(b))=X
d=0
goto a
b:d=k
goto a
j:if l1==0{k=e
goto b
}
*_i32(a,uint32(g)+12)= -47205080
s=0
t=base.B2i32(l1==s)
if t==s{goto m
}
n:O= *_i32(a,uint32(g)+12)
if O== -47205080{k=e
goto b
}
*_i32(a,uint32(g)+12)=407710288
if t==0{goto o
}
p:P= *_i32(a,uint32(g)+12)
if P&-16==407710288{k=e
goto b
}
d= -10
goto a
m:base.MemoryCopy(m,g+12,l0,l1)
goto n
o:base.MemoryCopy(m,g+12,l0,l1)
goto p
k:w=l0+e
x=w-1
o=int32(*_u8(a,uint32(x)))
y=2
R= *_i32(a,uint32(o&3<<(uint(y)%32))+uint32(_consts[155]))
z=int32(uint32(o)>>6)
S= *_i32(a,uint32(z<<(uint(y)%32))+uint32(_consts[156]))
A=int32(uint32(o&32)>>5)
B=0
p=R+e+S+base.B2i32(A==B)+A&base.B2i32(z==B)
if uint32(l1)<uint32(p){goto q
}
*_i32(a,uint32(b)+24)=p
j=int32(*_u8(a,uint32(x)))
if j&8!=0{goto r
}
q=j&32
if q==0{goto s
}
c=e
G=0
t:C=j&3
switch C-1{case 0:goto u
case 1:goto v
case 2:goto w
default:l=C
f=c
}
d:D=1
switch int32(uint32(j)>>6)-D{case 0:goto x
case 1:goto y
case 2:goto z
default:}
if q==0{i= -1
goto c
}
Y=int64(*_u8(a,uint32(l0+f)))
i=Y
c: *_i32(a,uint32(b)+32)=int32(uint32(j)>>2)&D
*_i32(a,uint32(b)+28)=l
*_i64(a,uint32(b))=i
E=0
*_i32(a,uint32(b)+20)=E
if q!=0{goto A
}
n=G
B: *_i64(a,uint32(b)+8)=n
H=131072
if uint64(H)<=uint64(n){goto C
}
I=n
D: *_u32(a,uint32(b)+16)=uint32(I)
k=E
goto b
l:d= -10
goto a
q:d=p
goto a
r:d= -14
goto a
s:r=int32(*_u8(a,uint32(w)))
if!(167<uint32(r)){F=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>3)+10))%64)
c=6
G=base.I64_extend_i32_u(r&7)*int64(uint64(F)>>3)+F
goto t
}
d= -16
goto a
w:V= *_i32(a,uint32(l0+c))
l=V
f=c+4
goto d
v:U=int32(*_u16(a,uint32(l0+c)))
l=U
f=c+2
goto d
u:T=int32(*_u8(a,uint32(l0+c)))
l=T
f=c+1
goto d
z:ab= *_i64(a,uint32(l0+f))
i=ab
goto c
y:aa=int64(*_u32(a,uint32(l0+f)))
i=aa
goto c
x:Z=int64(*_u16(a,uint32(l0+f)))
i=Z+256
goto c
A:n=i
goto B
C:I=H
goto D
f:J=ac
goto g
h:K= -2
goto i
}
func Fn15040(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,e,f,g,h,i,j int32
_,_,_=e,g,i
d=m.G0
c=d-16
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[157]))
e=Fn37951(m,9613576,11,1,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c)+12)=l1
g=Fn38011(m,b,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn37942(m,10,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn15053(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=1
if uint32(l0)<=uint32(b){goto b
}
c=l0
a:d=Fn38022(m,c)
a=m.M
if d==0{goto c
}
return d
b:c=b
goto a
d:Fn15040(m,8970841,0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
c:e= *(*int32)(unsafe.Add(a,_consts[158]))
if e==0{goto d
}
m.T0[e].(func(*base.Module))(m)
a=m.M
f=m.ExcPending
if f==0{goto a
}
e:return 0
}
func Fn15063(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var b,c,d,e,g,f,a int32
_=g
b=0
c=256
for{d=(b+c)>>1
e= *(*int32)(unsafe.Add(h,uint32(l1+d<<2)))
g=base.B2i32(l0<e)
if l0<e{f=d
}else{f=c
}
if l0<e{a=b
}else{a=d
}
if f-a!=1{b=a
c=f
continue
}
break
break
}
return a
}
func Fn15152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l14
d=Fn15151(m,l0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,l14)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn15158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32)int32{c:=m.M
var b,d,a,e,f int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=l14
e=Fn15150(m,l0,l1,l2,l3,l4,l5,l6,l7,l8,b,l9,l10,l11,l12,b,l13,l14)
c=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return e
}
func Fn15265(m*base.Module,l0 int32,l1 int32)int32{var c,a,d,b,e,f,g,h,i int32
c=0
if l1<c{goto b
}
a=Fn15305(m)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
b=Fn15297(m,a,l0,l1,0)
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
d:Fn15304(m,a)
i=m.ExcPending
if i!=0{goto a
}
b:return c
a:return 0
c:f=Fn15192(m,a,b)
g=m.ExcPending
if g!=0{goto a
}
if 0<=f{goto e
}
Fn15292(m,b)
h=m.ExcPending
if h!=0{goto a
}
goto d
e:return a
}
func Fn15306(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f,g,h int32
Fn15344(m)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *(*int32)(unsafe.Add(b,_consts[159]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,520)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b:base.MemoryFill(m,a,int32(0),int32(520))
f=Fn15303(m,a,l0,l1)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if 0<=f{goto d
}
Fn15304(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:return a
}
func Fn15354(m*base.Module,l0 int32){a:=m.M
var b,d,e,c,f,g,h,i int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
a:h= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto d
e:d= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto f
}
b:return
g:f= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[f].(func(*base.Module,int32))(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn15451(m*base.Module)int32{b:=m.M
var d,a,e int32
var c int64
d= *(*int32)(unsafe.Add(b,_consts[159]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,44)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+40))=0
c=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
}else{}
return a
}
func Fn15565(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,f int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if uint32(l2)<uint32(c){a=l2
}else{a=c
}
if a!=0{d= *(*int32)(unsafe.Add(b,uint32(l0)))
base.MemoryCopy(m,l1,d,a)
}else{}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(l0)))=e+a
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(l0)+4))=f-a
return a
}
func Fn15687(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto a
}
b:return
a:b=l0
c:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+20)
if d!=0{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
if c!=0{b=c
goto c
}
goto b
d:e= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[e].(func(*base.Module,int32))(m,d)
a=m.M
f=m.ExcPending
if f==0{goto e
}
f:return
}
func Fn15710(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+272)
if b==0{goto a
}
c= *_i32(a,uint32(b)+36)
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15731(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,h,g,i,c int32
b=0
if l0==b{return-1
}
d= *_i32(a,uint32(l0)+64)
if d==0{c=b
}else{e= *_i32(a,uint32(l0)+68)
if e!=0{f=e
}else{f=d
}
h= *_i32(a,uint32(f)+4)
g=h-2
if 16<uint32(g){c=b
}else{i=int32(*_u8(a,uint32(g)+uint32(_consts[160])))
c=i
}
}
return c
}
func Fn15776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,f,g,e,c int32
d= -1
if l0==0{c=d
goto a
}
b=Fn15771(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if b<0{c=d
goto a
}
g= *_i32(a,uint32(l0)+68)
e=g+b<<3
*_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=l1
c=b
a:return c
b:return 0
}
func Fn15953(m*base.Module,l0 int32){a:=m.M
var b,f,g,h,i,c,d,e,j int32
b=0
if l0!=0{*_i32(a,uint32(l0)+52)=2
f= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=f+1
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+8)
c=i
d=h
e=g
}else{c=b
d=b
e=b
}
Fn15147(m,d,c,e,17,0)
a=m.M
j=m.ExcPending
if j!=0{return
}
return
}
func Fn15954(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,e,f,a,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:a=l0
d:c= *(*int32)(unsafe.Add(b,uint32(a)))
g= *(*int32)(unsafe.Add(b,_consts[19]))
m.T0[g].(func(*base.Module,int32))(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto e
}
if c!=0{a=c
goto d
}
goto c
e:return
}
func Fn15993(m*base.Module,l0 int32){a:=m.M
var b,f,g,h,i,c,d,e,j int32
b=0
if l0!=0{*_i32(a,uint32(l0)+16)=2
f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=f+1
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+8)
c=i
d=h
e=g
}else{c=b
d=b
e=b
}
Fn15147(m,d,c,e,16,0)
a=m.M
j=m.ExcPending
if j!=0{return
}
return
}
func Fn15994(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,k,d,e,f,h,l,i,c,j int32
if l0==0{goto a
}
if l1==0{goto a
}
g= *_i32(a,uint32(l0)+44)
if g==0{goto a
}
b=g
d:k= *_i32(a,uint32(b)+36)
if k!=0{goto c
}
d= *_i32(a,uint32(b)+8)
if d==l1{goto e
}
if d==0{goto f
}
if l1==0{goto g
}
e=d
f=l1
h:h=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(f)))
if h!=l{goto i
}
i=1
if h!=0{e=e+i
f=f+i
goto h
}
c=1
b:if c==0{goto c
}
return b
a:return 0
c:j= *_i32(a,uint32(b)+24)
if j!=0{b=j
goto d
}
goto a
e:c=1
goto b
f:c=0
goto b
g:c=0
goto b
i:c=0
goto b
}
func Fn16032(m*base.Module,l0 int32)int32{a:=m.M
var f,o,i,p,q,r,s,e,g,t,j,b,u,v,w,x int32
var h,k,l,c,n,y,d int32
f=1
if l0==0{d=f
goto a
}
o= *_i32(a,uint32(l0)+16)
if o==0{d=f
goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{d=f
goto a
}
p= *_i32(a,uint32(i))
if 2<uint32(p-6){d=0
goto a
}
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
e=1
g= *_i32(a,uint32(l0)+12)
if g==0{c=e
goto b
}
t= *_i32(a,uint32(l0)+16)
if t==0{c=e
goto b
}
j= *_i32(a,uint32(g)+12)
if j==0{c=e
goto b
}
b=j
e:u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(u))
switch v-2{case 0,12:goto f
default:}
x=Fn16025(m,b)
a=m.M
h=base.B2i32(x==0)
g:k= *_i32(a,uint32(g))
if k==7{goto h
}
if h==0{goto c
}
c=0
b:n=c
i:y=m.G0
m.G0=y+32
d=n
a:return d
d:base.Wasm_trap_unreachable()
for{}
j:n=base.B2i32(k!=7)
goto i
f:w= *_i32(a,uint32(b)+16)
h=base.B2i32(w!=0)
goto g
c:l= *_i32(a,uint32(b)+8)
if l!=0{b=l
goto e
}
goto j
h:if h==0{c=e
goto b
}
goto c
goto c
}
func Fn16085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,d,e,n,i,j,k,l,f,o,p,g int32
h=0
if l0==l1{g=h
goto a
}
if l0==0{goto b
}
if l1==0{goto d
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b!=c{goto e
}
f:l=0
g:f=l
c:if f!=0{goto b
}
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l1)+8)
if o==p{g=h
goto a
}
b:g= -1
a:return g
d:return 1
e:if b==0{goto h
}
if c==0{goto i
}
d=b
e=c
j:n=int32(*_u8(a,uint32(d)))
i=int32(*_u8(a,uint32(e)))
j=n-i
if j!=0{l=j
goto g
}
k=1
if i!=0{d=d+k
e=e+k
goto j
}
goto f
h:f= -1
goto c
i:f=1
goto c
}
func Fn16127(m*base.Module,l0 int32){a:=m.M
var e,c,b,d,f,g int32
_=f
e= *_i32(a,uint32(l0)+124)
if e!=0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto a
}
b= *_i32(a,uint32(l0)+108)
if b<=0{goto a
}
if uint32(b)<50{goto b
}
d=0
c:f=Fn37943(m,l0+d+4,c)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
a:return
b:d=100-b<<1
goto c
d:return
}
func Fn16178(m*base.Module,l0 int32)float64{a:=m.M
var c,d,e float64
var b,f,g,h int32
if l0==0{goto b
}
b=Fn15408(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto c
}
e=Fn16149(m,b)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return e
b:c= *(*float64)(unsafe.Add(a,_consts[161]))
return c
a:return float64(0)
c:d= *(*float64)(unsafe.Add(a,_consts[161]))
return d
}
func Fn16331(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,f,d int32
b= *_i32(a,uint32(l0)+12)
if b&-16777216!=50331648{d=0
goto a
}
c=2
e=Fn18870(m,l1,base.I64_extend_i32_u(b&65535),c)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{d=c
goto a
}
return 0
a: *_i32(a,uint32(l2))=d
return 1
b:return 0
}
func Fn16360(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,d,e,a,f,g,h,i,b int32
c=0
if l2==c{goto c
}
a=Fn19833(m,l2)
f=m.ExcPending
if f!=0{goto a
}
if a==0{b=c
goto b
}
g=Fn16359(m,l0,l1,a)
h=m.ExcPending
if h!=0{goto a
}
if g!=0{b=1
goto b
}
Fn19522(m,a)
i=m.ExcPending
if i!=0{goto a
}
b=0
b:return b
c:d=Fn16359(m,l0,l1,0)
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn16383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(l0)+1784)
g= *_i32(a,uint32(b)+84)
h= *_i32(a,uint32(b)+76)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,0,l1,l2,l3,l4,g)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn16429(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
if c!=0{goto a
}
*_i32(a,uint32(l0)+124)=1
a:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
Fn17929(m,9133944,5244,8720505)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
b=0
Fn17930(m,20,786689,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
b:return 0
}
func Fn16442(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+100)
b=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if 2147483647<=uint32(b){c=2147483647
}else{c=b
}
j=m.G0
m.G0=j+32
return c
}
}
func Fn16452(m*base.Module,l0 int32){a:=m.M
var e,c,b,d,f,g,h,i,j int32
_=i
if l0!=0{goto b
}
b=0
c:d=0
*_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+60)=d
Fn16895(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+44)
*_i32(a,uint32(b)+56)=h
i=Fn16667(m,b+2708)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:e= *_i32(a,uint32(l0))
if e!=0{goto d
}
c=l0
e:b=c
goto c
d:c=0
goto e
a:return
}
func Fn16455(m*base.Module,l0 int32){a:=m.M
var g,h,b,i,c,d,e,f int32
g= *_i32(a,uint32(l0)+96)
if g!=1{goto a
}
h= *_i32(a,uint32(l0)+124)
if h!=0{goto a
}
b=Fn17920(m)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if b!=0{goto c
}
f=2
d: *_i32(a,uint32(l0)+124)=f
a:return
b:return
c:c=2
if b&-8388608==16777216{goto e
}
d=1
f:if b<0{goto g
}
e=d
h:f=e
goto d
e:d=c
goto f
g:e=c
goto h
}
func Fn16471(m*base.Module,l0 int32)int32{c:=m.M
var d,a,f,b,e,g int32
d=l0+588
a= *(*int32)(unsafe.Add(c,uint32(l0)+584))
if uint32(a)<=3{f=m.G0
b=f-16
*(*int32)(unsafe.Add(c,uint32(b)+12))=0
if a!=0{base.MemoryCopy(m,b+12,d,a)
}else{}
e=b+12
}else{e=d
}
g= *(*int32)(unsafe.Add(c,uint32(e)))
return g
}
func Fn16472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,p,q,b,r,j,c,d,e,k,l,n,f,o,g,h int32
i=1
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l1))
if p!=q{h=i
goto a
}
b= *_i32(a,uint32(l0)+584)
r= *_i32(a,uint32(l1)+584)
if b!=r{h=i
goto a
}
j=588
c=0
if b==c{g=c
goto b
}
d=l0+j
e=l1+j
k=b
c:l=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(e)))
if l==n{goto d
}
g=l-n
b:h=g
a:return h
d:f=1
o=k-f
if o!=0{d=d+f
e=e+f
k=o
goto c
}
g=c
goto b
}
func Fn16567(m*base.Module,l0 int32)int32{a:=m.M
var b,h,i,f,j,k,g,d,l,n,o,e,p,q,r,s int32
var c int32
_=r
b=0
h= *_i32(a,uint32(l0)+1896)
if h==b{c=b
goto a
}
i=int32(*_u8(a,uint32(l0)+72))
if i&1!=0{c=b
goto a
}
f=0
if l0==f{g=f
goto c
}
j= *_i32(a,uint32(l0))
if j!=0{g=f
goto c
}
k= *_i32(a,uint32(l0)+128)
g=k
c:if g!=0{c=b
goto a
}
d=0
if l0==d{e=d
goto b
}
l= *_i32(a,uint32(l0))
if l!=0{e=d
goto b
}
n= *_i32(a,uint32(l0)+116)
if n!=0{e=d
goto b
}
o= *_i32(a,uint32(l0)+96)
e=base.B2i32(o==0)
b:if e!=0{c=b
goto a
}
p= *_i32(a,uint32(l0)+2596)
q= *_i32(a,uint32(l0)+1896)
r=Fn16565(m,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
c=1
a:return c
d:return 0
}
func Fn16585(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=Fn16322(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto c
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+32)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=base.B2i32(j!=0)
d:l=m.G0
m.G0=l+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:b=0
goto d
}
func Fn16592(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,e,h,a,f,i,g,c int32
b=0
e= *(*int32)(unsafe.Add(d,uint32(l0)+980))
if e==b{c=b
goto a
}
h= *(*int32)(unsafe.Add(d,uint32(l0)+976))
a=h
f=e
b:i=int32(*(*uint16)(unsafe.Add(d,uint32(a+16))))
if l1!=i{goto c
}
c=a
a:return c
c:g=f-1
if g!=0{a=a+40
f=g
goto b
}
c=b
goto a
}
func Fn16628(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,b,c,h,i int32
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(d)+116)
f=int32(*_u8(a,uint32(e)+40))
if f&2==0{return 1
}
g= *_i32(a,uint32(l0)+1784)
if g==0{return 0
}
if l2!=0{b=728
}else{b=724
}
if l2!=0{c=736
}else{c=732
}
h=Fn16627(m,l1,l0+b,l0+c)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn16687(m*base.Module,l0 int32)int32{a:=m.M
var g,b,k,c,l,h,i,d,j,n,e,f,o,p int32
g=13
b= *_i32(a,uint32(l0)+2476)
if b==0{f=g
}else{if b==0{c=0
}else{k= *_i32(a,uint32(b))
c=k
}
if c==0{h=0
}else{l= *_i32(a,uint32(c)+16)
h=l&983047
}
if h!=2{f=g
}else{i= *_i32(a,uint32(l0)+2476)
d=0
if i==d{e=d
}else{j= *_i32(a,uint32(i))
if j==0{e=d
}else{n= *_i32(a,uint32(j)+4)
e=n
}
}
f=e+13
}
}
o= *_i32(a,uint32(l0)+2612)
p= *_i32(a,uint32(l0)+2484)
return o+(f+p)
}
func Fn16688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,c,d,e,f,g,h,j,k int32
b=0
i= *_i32(a,uint32(l0)+2472)
if i==b{f=0
g=l2
h=b
}else{c=int32(*_u8(a,uint32(l1)))
d=base.B2i32(c==23)
if c==23{e=1116
}else{e=0
}
f=d
g=d+l2
h=e
}
*_i32(a,uint32(l3))=f
j=Fn16700(m,l0,g,h)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
return base.B2i32(j!=0)
}
func Fn16765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+908)
Fn18829(m,b,9123030,1434)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i64(a,uint32(l0)+908)=0
d= *_i32(a,uint32(l0)+60)
if d!=0{goto b
}
c:return 1
a:return 0
b:e= *_i32(a,uint32(l0)+916)
Fn18829(m,e,9123030,1438)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(l0)+916)=0
goto c
}
func Fn16777(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,d,e,a,f,b int32
c=1
if l1!=2048{b=c
goto b
}
if l2!=0{b=c
goto b
}
Fn17928(m)
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9123030,1623,8564287)
e=m.ExcPending
if e!=0{goto a
}
a=0
Fn16899(m,l0,109,420,a,a)
f=m.ExcPending
if f!=0{goto a
}
b=a
b:return b
a:return 0
}
func Fn16785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,b,h int32
c=Fn16966(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e= *_i32(a,uint32(l1)+8)
if e==0{goto c
}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9123030,1591,8594477)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn16899(m,l0,50,110,b,b)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
b:return 0
c:return 1
}
func Fn16827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,b,f int32
c=int32(*_u8(a,uint32(l0)+2008))
if c&1!=0{}else{d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=d|512
e= *_i32(a,uint32(l0)+952)
if e!=0{}else{b= *_i32(a,uint32(l0)+1896)
f= *_i32(a,uint32(b)+784)
*_i32(a,uint32(b)+784)=f|1
}
}
return 1
}
func Fn16842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l8)+4)
if b==0{goto b
}
g= *_i32(a,uint32(l8))
h=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l3,l4,l7,g)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=1
goto d
c:return 0
}
func Fn16908(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,d,h,c int32
b=0
e= *_i32(a,uint32(l0)+96)
if e==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+332)
if f==0{c=b
goto a
}
g= *_i32(a,uint32(l0)+324)
if g==0{c=b
goto a
}
d= *_i32(a,uint32(l0)+116)
h= *_i32(a,uint32(l0)+60)
if h!=0{goto b
}
c=base.B2i32(d==13)
a:return c
b:return base.B2i32(d==0)|base.B2i32(d==22)
}
func Fn16952(m*base.Module,l0 int32,l1 int32)int32{var b,d,e,f,g,a,h,c int32
b=1
d=Fn18870(m,l1,1,b)
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto b
}
c=b
c:return c
a:return 0
b:Fn17928(m)
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9133899,964,9116070)
g=m.ExcPending
if g!=0{goto a
}
a=0
Fn16899(m,l0,80,786691,a,a)
h=m.ExcPending
if h!=0{goto a
}
c=a
goto c
}
func Fn17056(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,i,p,q,d,e,f,j,k,l,g,n,c,r,s int32
var h int32
b= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l1))
i=b-o
if i!=0{h=i
goto a
}
if b!=0{goto c
}
d:r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
h=r-s
a:return h
c:p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l1)+8)
d=0
if b==d{c=d
goto b
}
e=p
f=q
j=b
e:k=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(f)))
if k==l{goto f
}
c=k-l
b:if c!=0{h=c
goto a
}
goto d
f:g=1
n=j-g
if n!=0{e=e+g
f=f+g
j=n
goto e
}
c=d
goto b
}
func Fn17072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,e,f,g,h,i,j,d,k,l,b int32
c=0
e= *_i32(a,uint32(l0))
f=Fn17000(m,e,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto b
}
h= *_i32(a,uint32(l0)+4)
i=Fn17141(m,h,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto b
}
d=1
if l4==0{b=d
goto b
}
k= *_i32(a,uint32(l0)+8)
Fn17053(m,k,l4,l5)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=d
b:return b
a:return 0
}
func Fn17073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{b= *_i32(a,uint32(l4)+4)
c= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=c
}else{}
if l1!=0{d= *_i32(a,uint32(l4)+8)
e= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1))=e
f= *_i32(a,uint32(l4)+8)
g= *_i32(a,uint32(f))
*_i32(a,uint32(l2))=g
}else{}
if l3!=0{h= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l3))=h
}else{}
return 1
}
func Fn17099(m*base.Module,l0 int32)int32{c:=m.M
var b,e,a,f,g,h,d int32
b=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=b
f=Fn17100(m,a+12,l0,b,b,b)
c=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *(*int32)(unsafe.Add(c,uint32(a)+12))
m.G0=a+16
if f!=0{d=h
}else{d=0
}
return d
}
func Fn17163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ap,g,v,w,x,y,aq,d,l,z,h,A,b,B,n,C int32
var D,E,F,G,e,H,o,ar,as,at,au,p,I,J,K,L int32
var N,q,O,av,P,Q,R,S,r,c,f,s,T,U,V,aw int32
var W,X,ax,Y,Z,aa,ab,ac,ad,ae,i,j,af,ag,ay,ah int32
var ai,az,aj,ak,t,al,k,am,an int32
var u,ao int64
ap= *_i32(a,uint32(l0))
g= *_i32(a,uint32(ap))
v= *_i32(a,uint32(l3)+20)
if v&1!=0{goto d
}
e:w=0
x=int32(uint32(v)>>1)&base.B2i32(g<w)
if x!=0{goto f
}
y=g
g:aq=m.G0
d=aq-16
u=base.I64_extend_i32_u(y)
l=7
z=0
h:h=base.I32_wrap_i64(u)
*_u8(a,uint32(d+8+l))=uint8(h)
A=1
b=z+A
ao=int64(uint64(u)>>8)
if ao!=0{u=ao
l=l-A
z=b
goto h
}
if b!=0{goto i
}
if l1==0{k=1
goto a
}
aw=0
*_u8(a,uint32(l1))=uint8(aw)
am=1
j:an=am
k:return an
d:if g==0{an= -1
goto k
}
goto e
f:y=w-g
goto g
a:am=k
goto j
c:if b==1{k=s
goto a
}
ad=2
ae=Z
i=ac-ad
j=ab-ad
af=aa
l:ag=1
ay=int32(*_u8(a,uint32(i+ag)))
ah=255
ai=af+(ay^c)&ah
*_u8(a,uint32(j+ag))=uint8(ai)
az=int32(*_u8(a,uint32(i)))
aj=8
ak=(az^c)&ah+int32(uint32(ai)>>(uint(aj)%32))
*_u8(a,uint32(j))=uint8(ak)
t=2
al=ae-t
if al!=0{ae=al
i=i-t
j=j-t
af=int32(uint32(ak)>>(uint(aj)%32))
goto l
}
k=s
goto a
m:W=b-1
X=W+V
ax=int32(*_u8(a,uint32(d)+15))
Y=U+(ax^c&255)
*_u8(a,uint32(X))=uint8(Y)
Z=W
aa=int32(uint32(Y)>>8)
ab=X
ac=d+15
goto c
i:if x==0{goto n
}
n=255
if 128<uint32(h&n){goto o
}
if h&255!=128{goto p
}
if 2<=uint32(b){goto q
}
r=0
r:c=0-r
f=r
b:s=f+b
if l1==0{k=s
goto a
}
*_u8(a,uint32(l1))=uint8(c)
T=1
U=c&T
V=l1+f
if b&T!=0{goto m
}
Z=b
aa=U
ab=V+b
ac=d+16
goto c
n:B=0
c=B
f=base.B2i32(base.I32_extend8_s(h)<B)
goto b
o:c=n
f=1
goto b
p:c=n
f=0
goto b
q:C=1
D=b-C
E=3
F=D&E
G=0
if uint32(E)<=uint32(b-2){goto s
}
K=G
L=C
t:N=F
q=L+d-b+16
O=K
u:av=int32(*_u8(a,uint32(q)))
P=O|av
Q=1
R=N-Q
if R!=0{N=R
q=q+Q
O=P
goto u
}
S=P
v:r=base.B2i32(S!=0)
goto r
s:e=d-b+20
H=G
o=0
w:ar=int32(*_u8(a,uint32(e)))
as=int32(*_u8(a,uint32(e-1)))
at=int32(*_u8(a,uint32(e-2)))
au=int32(*_u8(a,uint32(e-3)))
p=ar|(as|(at|(H|au)))
I=4
J=o+I
if D&-4!=J{e=e+I
H=p
o=J
goto w
}
if F==0{S=p
goto v
}
K=p
L=o+5
goto t
}
func Fn17164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l2)+20)
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f))
*_i32(a,uint32(b))=g
if e&2!=0{c=9773439
}else{c=9724437
}
h=Fn17237(m,l0,c,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=b+16
return h
}
func Fn17169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ap,v,w,aq,d,l,x,g,y,b,z,n,A,B,C,D int32
var E,e,F,o,ar,as,at,au,p,G,H,I,J,K,q,L int32
var av,N,O,P,Q,r,c,f,s,R,S,T,aw,U,V,ax int32
var W,X,Y,Z,aa,ab,ac,h,i,ad,ae,ay,af,ag,az,ah int32
var ai,t,aj,j,ak,al int32
var k,am,an,u,ao int64
ap= *_i32(a,uint32(l0))
k= *_i64(a,uint32(ap))
v= *_i32(a,uint32(l3)+20)
if v&1!=0{goto d
}
e:am=0
w=int32(uint32(v)>>1)&base.B2i32(k<am)
if w!=0{goto f
}
an=k
g:aq=m.G0
d=aq-16
u=an
l=7
x=0
h:g=base.I32_wrap_i64(u)
*_u8(a,uint32(d+8+l))=uint8(g)
y=1
b=x+y
ao=int64(uint64(u)>>8)
if ao!=0{u=ao
l=l-y
x=b
goto h
}
if b!=0{goto i
}
if l1==0{j=1
goto a
}
aw=0
*_u8(a,uint32(l1))=uint8(aw)
ak=1
j:al=ak
k:return al
d:if k==0{al= -1
goto k
}
goto e
f:an=am-k
goto g
a:ak=j
goto j
c:if b==1{j=s
goto a
}
ab=2
ac=X
h=aa-ab
i=Z-ab
ad=Y
l:ae=1
ay=int32(*_u8(a,uint32(h+ae)))
af=255
ag=ad+(ay^c)&af
*_u8(a,uint32(i+ae))=uint8(ag)
az=int32(*_u8(a,uint32(h)))
ah=8
ai=(az^c)&af+int32(uint32(ag)>>(uint(ah)%32))
*_u8(a,uint32(i))=uint8(ai)
t=2
aj=ac-t
if aj!=0{ac=aj
h=h-t
i=i-t
ad=int32(uint32(ai)>>(uint(ah)%32))
goto l
}
j=s
goto a
m:U=b-1
V=U+T
ax=int32(*_u8(a,uint32(d)+15))
W=S+(ax^c&255)
*_u8(a,uint32(V))=uint8(W)
X=U
Y=int32(uint32(W)>>8)
Z=V
aa=d+15
goto c
i:if w==0{goto n
}
n=255
if 128<uint32(g&n){goto o
}
if g&255!=128{goto p
}
if 2<=uint32(b){goto q
}
r=0
r:c=0-r
f=r
b:s=f+b
if l1==0{j=s
goto a
}
*_u8(a,uint32(l1))=uint8(c)
R=1
S=c&R
T=l1+f
if b&R!=0{goto m
}
X=b
Y=S
Z=T+b
aa=d+16
goto c
n:z=0
c=z
f=base.B2i32(base.I32_extend8_s(g)<z)
goto b
o:c=n
f=1
goto b
p:c=n
f=0
goto b
q:A=1
B=b-A
C=3
D=B&C
E=0
if uint32(C)<=uint32(b-2){goto s
}
I=E
J=A
t:K=D
q=J+d-b+16
L=I
u:av=int32(*_u8(a,uint32(q)))
N=L|av
O=1
P=K-O
if P!=0{K=P
q=q+O
L=N
goto u
}
Q=N
v:r=base.B2i32(Q!=0)
goto r
s:e=d-b+20
F=E
o=0
w:ar=int32(*_u8(a,uint32(e)))
as=int32(*_u8(a,uint32(e-1)))
at=int32(*_u8(a,uint32(e-2)))
au=int32(*_u8(a,uint32(e-3)))
p=ar|(as|(at|(F|au)))
G=4
H=o+G
if B&-4!=H{e=e+G
F=p
o=H
goto w
}
if D==0{Q=p
goto v
}
I=p
J=o+5
goto t
}
func Fn17170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,c,g,h int32
var i int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l2)+20)
f= *_i32(a,uint32(l1))
i= *_i64(a,uint32(f))
*_i64(a,uint32(b))=i
if e&2!=0{c=9764125
}else{c=9724124
}
g=Fn17237(m,l0,c,b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=b+16
return g
}
func Fn17210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var f,a,b,g,h,c,d int32
f=m.G0
a=f-16
m.G0=a
if l2<=0{goto a
}
b=Fn17211(m,l0,l1,l2,a+12)
e=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *(*int32)(unsafe.Add(e,uint32(a)+12))
if 0<b{goto c
}
c=b
d:d=c
e:m.G0=a+16
return d
a:d=0
goto e
b:return 0
c:c=h
goto d
}
func Fn17217(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,a,b,d,f,g,e int32
c=0
if c<l1{goto a
}
a=c
b:if a<l2{goto c
}
b=l2
d:if b==0{goto e
}
d=b
f:f=Fn17213(m,l0,9718121)
g=m.ExcPending
if g!=0{goto g
}
if f!=1{goto h
}
e=d-1
if e!=0{d=e
goto f
}
return 1
a:a=l1
goto b
c:b=a
goto d
e:return 1
h:return 0
g:return 0
}
func Fn17220(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d,e int32
_=d
if l0==0{return l1
}
a=l0
for{c= *(*int32)(unsafe.Add(b,uint32(a)+44))
if c!=0{a=c
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(a)+44))=l1
if l1!=0{*(*int32)(unsafe.Add(b,uint32(l1)+48))=a
}else{}
d=Fn17205(m,l0,6,0,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
return l0
}
func Fn17283(m*base.Module,l0 int32)int32{b:=m.M
var a,d int32
var c int64
a=Fn18827(m,52,9119283,126)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(a)+48))=l0
*(*int32)(unsafe.Add(b,uint32(a)+44))=8
}else{}
return a
}
func Fn17316(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,c,h,d int32
b=0
e= *_i32(a,uint32(l0)+8)
if e<=b{goto a
}
b:c=0
*_i32(a,uint32(l0)+12)=c
h= *_i32(a,uint32(l0))
*_i32(a,uint32(h))=l1
*_i32(a,uint32(l0)+4)=base.B2i32(l1!=c)
d=1
c:return d
a:f=Fn17310(m,l0,1)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
if f==0{d=b
goto c
}
goto b
d:return 0
}
func Fn17369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,C,f,D,E,F,G,H,g,s,I,t,h,J,b,u int32
var c,i,j,v,w,K,L,k,l,n,x,N,O,o,P,Q int32
var y,z,d,R,e,p,S,A,q,B int32
r=0
Fn17286(m,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=Fn17288(m,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{g=r
goto b
}
E=Fn17312(m,f,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{g=r
goto b
}
G=Fn17368(m,l0,f,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=G
b:if l3!=0{goto f
}
c:d= *_i32(a,uint32(l0)+4)
if 0<d{goto g
}
B=d
h:if B==0{goto i
}
j:return g
a:return 0
f:s= *_i32(a,uint32(l3)+36)
if s!=0{goto k
}
I= *_i32(a,uint32(l3)+24)
t=I-1
*_i32(a,uint32(l3)+24)=t
h= *_i32(a,uint32(l3)+32)
J= *_i32(a,uint32(l3)+20)
b= *_i32(a,uint32(J+t<<2))
if uint32(h)<=uint32(b){goto d
}
u= *_i32(a,uint32(l3)+12)
c=h-b
*_i32(a,uint32(l3)+12)=u-c
i=1
j=(u-i)&15
if c&i==0{k=c
l=j
goto e
}
v=1
w=c-v
if j!=0{k=w
l=j-v
goto e
}
K= *_i32(a,uint32(l3)+4)
L= *_i32(a,uint32(K)+320)
*_i32(a,uint32(l3)+4)=L
k=w
l=15
e:if h==b+i{goto d
}
n=l
x=k
l:if n==0{goto m
}
o=n-1
n:if o!=0{goto o
}
P= *_i32(a,uint32(l3)+4)
Q= *_i32(a,uint32(P)+320)
*_i32(a,uint32(l3)+4)=Q
y=15
p:z=x-2
if z!=0{n=y
x=z
goto l
}
d: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=b
goto c
k: *_i32(a,uint32(l3)+36)=s-1
goto c
m:N= *_i32(a,uint32(l3)+4)
O= *_i32(a,uint32(N)+320)
*_i32(a,uint32(l3)+4)=O
o=15
goto n
o:y=o-1
goto p
g:R= *_i32(a,uint32(l0))
e=d
p=R+d<<2-4
q:S= *_i32(a,uint32(p))
if S!=0{q=e
goto r
}
A=1
if A<e{e=e-A
p=p-4
goto q
}
q=0
r: *_i32(a,uint32(l0)+4)=q
B=q
goto h
i: *_i32(a,uint32(l0)+12)=0
goto j
}
func Fn17372(m*base.Module)int32{a:=m.M
var b,i,e,c,d int32
var f,g,h int64
b=Fn18826(m,76,9121342,231)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b!=0{e=0
*_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+16)=e
f=0
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
c=b+20
*_i32(a,uint32(c)+16)=0
g=0
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
d=b+40
*_i32(a,uint32(d)+16)=0
h=0
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
*_i32(a,uint32(b)+72)=1
*_i64(a,uint32(b)+60)=0
}else{}
return b
}
func Fn17383(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,ad,ae,af,B,C,d,e,f,ag,D,ah,g,b,E,F int32
var G,h,H,I,i,j,J,K,k,l,L,n,o,N,p,q int32
var O,P,Q,R,S,T,U,V,ai,r,W,X,s,Y,t,u int32
var Z,v,w,aa,x,y,ab,ac,z,A int32
c=0
ad= *_i32(a,uint32(l1)+4)
if ad==c{A=c
goto a
}
ae=Fn17312(m,l0,l1)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if ae==0{A=c
goto a
}
B=l0+20
C=0
*_i32(a,uint32(B)+4)=C
*_i32(a,uint32(B)+12)=C
d=0
e= *_i32(a,uint32(l1)+4)
f=e-1
ag=int32(*_u8(a,uint32(l1)+16))
if ag&4!=0{goto d
}
if e==0{goto e
}
ai= *_i32(a,uint32(l1))
r= *_i32(a,uint32(ai+f<<2))
W=0
X=16
s=int32(uint32(r)>>(uint(X)%32))
if s!=0{goto f
}
Y=W
g:if s!=0{goto h
}
t=r
i:u=int32(uint32(t)>>8)
if u!=0{goto j
}
Z=0
k:if u!=0{goto l
}
v=t
m:w=int32(uint32(v)>>4)
if w!=0{goto n
}
aa=0
o:if w!=0{goto p
}
x=v
q:y=int32(uint32(x)>>2)
if y!=0{goto r
}
ab=0
s:if y!=0{goto t
}
ac=x
u:z=f<<5|base.B2i32(r!=W)|Y|Z|aa|ab+base.B2i32(1<uint32(ac))
b: *_i32(a,uint32(l0)+44)=0
*_i32(a,uint32(l0)+40)=z
A=1
a:return A
c:return 0
d:D= *_i32(a,uint32(l1)+8)
if 0<D{goto v
}
U=d
w:if e!=0{goto x
}
V=0
y:z=V
goto b
v:ah= *_i32(a,uint32(l1))
g=ah
b=f
E=d
F=D
G=d
z:if b!=0{goto A
}
h= -1
B:H=0
I=16
i= *_i32(a,uint32(g))
j=int32(uint32(i)>>(uint(I)%32))
if j!=0{goto C
}
J=H
D:K=0
if j!=0{goto E
}
k=i
F:l=int32(uint32(k)>>8)
if l!=0{goto G
}
L=K
H:if l!=0{goto I
}
n=k
J:o=int32(uint32(n)>>4)
if o!=0{goto K
}
N=0
L:if o!=0{goto M
}
p=n
N:q=int32(uint32(p)>>2)
if q!=0{goto O
}
O=0
P:if q!=0{goto Q
}
P=p
R:if b!=0{goto S
}
Q=J|base.B2i32(i!=K)|L|N|O+base.B2i32(1<uint32(P))
T:R=(h^-1)&32+E+Q
S=1
T=F-S
if T!=0{g=g+4
b=b-S
E=R
F=T
G=h
goto z
}
U=R
goto w
A:h=G
goto B
C:J=I
goto D
E:k=j
goto F
G:L=8
goto H
I:n=l
goto J
K:N=4
goto L
M:p=o
goto N
O:O=2
goto P
Q:P=q
goto R
S:Q=H
goto T
x:V=U
goto y
e:z=0
goto b
f:Y=X
goto g
h:t=s
goto i
j:Z=8
goto k
l:v=u
goto m
n:aa=4
goto o
p:x=w
goto q
r:ab=2
goto s
t:ac=y
goto u
}
func Fn17387(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,f,k,l,n,b,o,c,d,p,g,e,h int32
if l2<0{goto b
}
l=Fn17388(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if 0<b{goto c
}
h=b
d:if h==0{goto e
}
f:return l
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9122319,86,8505005)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,3,119,f,f)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:o= *_i32(a,uint32(l0))
c=b
d=o+b<<2-4
g:p= *_i32(a,uint32(d))
if p!=0{e=c
goto h
}
g=1
if g<c{c=c-g
d=d-4
goto g
}
e=0
h: *_i32(a,uint32(l0)+4)=e
h=e
goto d
e: *_i32(a,uint32(l0)+12)=0
goto f
}
func Fn17389(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,f,k,l,n,b,o,c,d,p,g,e,h int32
if l2<0{goto b
}
l=Fn17390(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if 0<b{goto c
}
h=b
d:if h==0{goto e
}
f:return l
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9122319,155,8504981)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,3,119,f,f)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:o= *_i32(a,uint32(l0))
c=b
d=o+b<<2-4
g:p= *_i32(a,uint32(d))
if p!=0{e=c
goto h
}
g=1
if g<c{c=c-g
d=d-4
goto g
}
e=0
h: *_i32(a,uint32(l0)+4)=e
h=e
goto d
e: *_i32(a,uint32(l0)+12)=0
goto f
}
func Fn17461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,f,g,d,e int32
b=0
if l3==b{e=b
goto a
}
c= *_i32(a,uint32(l3))
if c==0{e=b
goto a
}
f= *_i32(a,uint32(c)+20)
Fn18829(m,f,9130604,171)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
d=0
*_i32(a,uint32(c)+20)=d
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=d
e=1
a:return e
b:return 0
}
func Fn17512(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,c,g,h,d int32
e= *_i32(a,uint32(l0)+8)
switch e{case 0:b=l0
c=24
goto a
case 1:goto b
default:d=0
case 5:goto c
}
d:return d
a:g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(g+c))
d=h
goto d
c:f= *_i32(a,uint32(l0)+4)
b=f
c=36
goto a
b:b=l0
c=20
goto a
}
func Fn17515(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto b
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+20)
Fn18570(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+20)=l1
return
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9120591,520,8412421)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,46,124,b,b)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn17597(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h,i int32
if l0==0{goto b
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+36)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9134044,254,9077791)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,14,105,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn17616(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
Fn18829(m,b,9129746,294)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+44)
Fn18570(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
Fn18829(m,f,9129746,296)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9129746,297)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn17644(m*base.Module,l0 int32){a:=m.M
var b,f,g,d,c,e,h int32
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+8)
if b<f{g= *_i32(a,uint32(l0))
d=b
c=g+b<<2
for{*_i32(a,uint32(c))=0
e=d+1
h= *_i32(a,uint32(l0)+8)
if e<h{d=e
c=c+4
continue
}
break
break
}
}else{}
return
}
func Fn17757(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+52)
if c==0{goto d
}
e=c
e:m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
f:Fn18831(m,l0,24,9134136,793)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:d= *_i32(a,uint32(b)+48)
if d==0{goto f
}
e=d
goto e
a:return
}
func Fn17814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+80)
if b==0{goto b
}
g=Fn17366(m,l1,l2,l3,b,l4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121321,200,8784666)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,16,111,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn17815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+80)
if b==0{goto b
}
g=Fn17366(m,l1,l2,l2,b,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121321,211,8637542)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,16,111,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn17817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+80)
if b==0{goto b
}
g=Fn17342(m,l1,l2,b,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121321,271,8982861)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,16,111,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn17818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+80)
if b==0{goto b
}
g=Fn17369(m,l1,l2,b,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121321,282,8983560)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,16,111,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn17819(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+84)
if b==0{goto b
}
g=Fn17312(m,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return base.B2i32(g!=0)
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121321,293,8927037)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,16,111,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn17853(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,f,g,h,d int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
b=1
*_i32(a,uint32(l0))=c-b
if c<=b{goto b
}
d=b
c:return d
a:return 1
b:e= *_i32(a,uint32(l0)+4)
f=Fn17198(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
Fn18829(m,l0,9125165,50)
a=m.M
h=m.ExcPending
if h==0{d=f
goto c
}
d:return 0
}
func Fn17895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,h,i,c,j,d,k,l,n,e int32
if l1==0{goto c
}
f= *_i32(a,uint32(l1)+40)
b=f
d:g=Fn18764(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
c=Fn18772(m,g,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto e
}
b:l=int32(*_u8(a,uint32(l2)+20))
n=l|1
*_u8(a,uint32(l2)+20)=uint8(n)
e=0
f:return e
c:b=0
goto d
a:return 0
e:d=Fn17882(m,c,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{e=d
goto f
}
goto b
goto b
}
func Fn17932(m*base.Module)int32{a:=m.M
var d,b,h,e,i,f,g,j,c int32
d=0
b=Fn17915(m)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if b==0{c=d
}else{e= *_i32(a,uint32(b)+576)
i= *_i32(a,uint32(b)+580)
if e==i{c=d
}else{f=1
g=b+e<<2- -64
j= *_i32(a,uint32(g))
*_i32(a,uint32(g))=j+f
c=f
}
}
return c
}
func Fn17985(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
if b&1024==0{goto d
}
e:Fn17980(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9121063,116)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:c= *_i32(a,uint32(l0)+12)
Fn18622(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+12)=0
goto e
}
a:return
}
func Fn17990(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:g=Fn17987(m,l0,l1,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:b= *_i32(a,uint32(l0)+8)
if b&1024==0{goto d
}
e:Fn17980(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d:c= *_i32(a,uint32(l0)+12)
Fn18622(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+12)=0
goto e
}
a:return 0
}
func Fn17993(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=Fn17994(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if l0!=0{goto b
}
c:return b
a:return 0
b:d= *_i32(a,uint32(l0)+8)
if d&1024==0{goto d
}
e:Fn17980(m,l0,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:e= *_i32(a,uint32(l0)+12)
Fn18622(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto e
}
func Fn18057(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2))
if e==l0&255{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l2)+8)
g= *_i32(a,uint32(l2)+4)
m.T0[g].(func(*base.Module,int32,int32))(m,l1,f)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn18110(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+12)
if b!=0{goto d
}
e:Fn19451(m,b,11358)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+24)
Fn18829(m,d,9128963,700)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18937(m,l0+28)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9128963,702)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d: *_i32(a,uint32(b)+24)=11357
goto e
a:return
}
func Fn18152(m*base.Module,l0 int32)int32{a:=m.M
var d,i,j,k,a5,ac,a6,l,f,ad,ae,af,n,ag,ah,o int32
var p,ai,aj,q,r,ak,s,t,al,u,v,am,an,ao,ap,aq int32
var ar,as,at,a7,w,au,av,x,aw,y,z,ax,A,B,ay,C int32
var D,az,aA,E,aB,aC,g,e,F,G,H,a8,aD,a9,I,h int32
var aE,aF,aG,J,aH,aI,K,L,aJ,aK,N,O,aL,P,Q,aM int32
var R,S,aN,aO,aP,aQ,aR,aS,aT,aU,ba,T,aV,aW,U,aX int32
var V,W,aY,X,Y,aZ,Z,aa,a0,a1,b,c,a2,a3,a4,ab int32
d= *_i32(a,uint32(l0)+12)
if d!=0{goto e
}
aB= *_i32(a,uint32(l0)+64)
if aB!=0{goto f
}
aC= -1
g:g=aC
h:e= *_i32(a,uint32(l0)+8)
if e==0{goto i
}
F=0
G= *_i32(a,uint32(e)+4)
H=G-1
a8=int32(*_u8(a,uint32(e)+16))
if a8&4!=0{goto j
}
if G==0{goto k
}
ba= *_i32(a,uint32(e))
T= *_i32(a,uint32(ba+H<<2))
aV=0
aW=16
U=int32(uint32(T)>>(uint(aW)%32))
if U!=0{goto l
}
aX=aV
m:if U!=0{goto n
}
V=T
o:W=int32(uint32(V)>>8)
if W!=0{goto p
}
aY=0
q:if W!=0{goto r
}
X=V
s:Y=int32(uint32(X)>>4)
if Y!=0{goto t
}
aZ=0
u:if Y!=0{goto v
}
Z=X
w:aa=int32(uint32(Z)>>2)
if aa!=0{goto x
}
a0=0
y:if aa!=0{goto z
}
a1=Z
A:b=H<<5|base.B2i32(T!=aV)|aX|aY|aZ|a0+base.B2i32(1<uint32(a1))
b:if 15359<b{c=256
goto a
}
if 7679<b{c=192
goto a
}
if 3071<b{c=128
goto a
}
if 2047<b{c=112
goto a
}
if b<1024{goto B
}
c=80
a:if g!= -1{goto C
}
a4=c
D:ab=a4
c:return ab
e:i=0
j= *_i32(a,uint32(d)+4)
k=j-1
a5=int32(*_u8(a,uint32(d)+16))
if a5&4!=0{goto E
}
if j==0{goto F
}
a7= *_i32(a,uint32(d))
w= *_i32(a,uint32(a7+k<<2))
au=0
av=16
x=int32(uint32(w)>>(uint(av)%32))
if x!=0{goto G
}
aw=au
H:if x!=0{goto I
}
y=w
J:z=int32(uint32(y)>>8)
if z!=0{goto K
}
ax=0
L:if z!=0{goto M
}
A=y
N:B=int32(uint32(A)>>4)
if B!=0{goto O
}
ay=0
P:if B!=0{goto Q
}
C=A
R:D=int32(uint32(C)>>2)
if D!=0{goto S
}
az=0
T:if D!=0{goto U
}
aA=C
V:E=k<<5|base.B2i32(w!=au)|aw|ax|ay|az+base.B2i32(1<uint32(aA))
d:g=E
goto h
E:ac= *_i32(a,uint32(d)+8)
if 0<ac{goto W
}
as=i
X:if j!=0{goto Y
}
at=0
Z:E=at
goto d
W:a6= *_i32(a,uint32(d))
l=a6
f=k
ad=i
ae=ac
af=i
aa:if f!=0{goto ab
}
n= -1
ac:ag=0
ah=16
o= *_i32(a,uint32(l))
p=int32(uint32(o)>>(uint(ah)%32))
if p!=0{goto ad
}
ai=ag
ae:aj=0
if p!=0{goto af
}
q=o
ag:r=int32(uint32(q)>>8)
if r!=0{goto ah
}
ak=aj
ai:if r!=0{goto aj
}
s=q
ak:t=int32(uint32(s)>>4)
if t!=0{goto al
}
al=0
am:if t!=0{goto an
}
u=s
ao:v=int32(uint32(u)>>2)
if v!=0{goto ap
}
am=0
aq:if v!=0{goto ar
}
an=u
as:if f!=0{goto at
}
ao=ai|base.B2i32(o!=aj)|ak|al|am+base.B2i32(1<uint32(an))
au:ap=(n^-1)&32+ad+ao
aq=1
ar=ae-aq
if ar!=0{l=l+4
f=f-aq
ad=ap
ae=ar
af=n
goto aa
}
as=ap
goto X
ab:n=af
goto ac
ad:ai=ah
goto ae
af:q=p
goto ag
ah:ak=8
goto ai
aj:s=r
goto ak
al:al=4
goto am
an:u=t
goto ao
ap:am=2
goto aq
ar:an=v
goto as
at:ao=ag
goto au
Y:at=as
goto Z
F:E=0
goto d
G:aw=av
goto H
I:y=x
goto J
K:ax=8
goto L
M:A=z
goto N
O:ay=4
goto P
Q:C=B
goto R
S:az=2
goto T
U:aA=D
goto V
f:aC=aB
goto g
i:return-1
j:aD= *_i32(a,uint32(e)+8)
if 0<aD{goto av
}
aT=F
aw:if G!=0{goto ax
}
aU=0
ay:b=aU
goto b
av:a9= *_i32(a,uint32(e))
I=a9
h=H
aE=F
aF=aD
aG=F
az:if h!=0{goto aA
}
J= -1
aB:aH=0
aI=16
K= *_i32(a,uint32(I))
L=int32(uint32(K)>>(uint(aI)%32))
if L!=0{goto aC
}
aJ=aH
aD:aK=0
if L!=0{goto aE
}
N=K
aF:O=int32(uint32(N)>>8)
if O!=0{goto aG
}
aL=aK
aH:if O!=0{goto aI
}
P=N
aJ:Q=int32(uint32(P)>>4)
if Q!=0{goto aK
}
aM=0
aL:if Q!=0{goto aM
}
R=P
aN:S=int32(uint32(R)>>2)
if S!=0{goto aO
}
aN=0
aP:if S!=0{goto aQ
}
aO=R
aR:if h!=0{goto aS
}
aP=aJ|base.B2i32(K!=aK)|aL|aM|aN+base.B2i32(1<uint32(aO))
aT:aQ=(J^-1)&32+aE+aP
aR=1
aS=aF-aR
if aS!=0{I=I+4
h=h-aR
aE=aQ
aF=aS
aG=J
goto az
}
aT=aQ
goto aw
aA:J=aG
goto aB
aC:aJ=aI
goto aD
aE:N=L
goto aF
aG:aL=8
goto aH
aI:P=O
goto aJ
aK:aM=4
goto aL
aM:R=Q
goto aN
aO:aN=2
goto aP
aQ:aO=S
goto aR
aS:aP=aH
goto aT
ax:aU=aT
goto ay
k:b=0
goto b
l:aX=aW
goto m
n:V=U
goto o
p:aY=8
goto q
r:X=W
goto s
t:aZ=4
goto u
v:Z=Y
goto w
x:a0=2
goto y
z:a1=aa
goto A
B:ab=0
goto c
C:if g<160{goto aU
}
a2=int32(uint32(g)>>1)
if uint32(a2)<uint32(c){goto aV
}
a3=c
aW:a4=a3
goto D
aU:ab=0
goto c
aV:a3=a2
goto aW
}
func Fn18189(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,o,i,B,j,C,p,D,E,F,G,H,I,J,K,L int32
var e,N,b,O,c,q,r,k,f,P,d,s,t,u,Q,R int32
var l,n,v,w,x,y,z,g,h int32
A= *_i32(a,uint32(l0)+12)
o=8
i=A+o
B= *_i32(a,uint32(l1)+12)
j=B+o
C= *_i32(a,uint32(l0)+8)
p=0
D= *_i32(a,uint32(i))
E= *_i32(a,uint32(j))
F=Fn17326(m,D,E)
a=m.M
if F!=0{e=p
goto b
}
G= *_i32(a,uint32(i)+8)
H= *_i32(a,uint32(j)+8)
I=Fn17326(m,G,H)
a=m.M
if I!=0{e=p
goto b
}
if C!=24179644{e=1
goto b
}
J= *_i32(a,uint32(i)+4)
K= *_i32(a,uint32(j)+4)
L=Fn17326(m,J,K)
a=m.M
e=base.B2i32(L==0)
b:if e==0{goto e
}
N= *_i32(a,uint32(l1)+12)
b= *_i32(a,uint32(N)+68)
O= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(O)+68)
if c!=0{goto f
}
q=0
g:if q==0{goto h
}
k= *_i32(a,uint32(b)+12)
if k!=0{goto i
}
f=1
j:P= *_i32(a,uint32(c)+12)
if k!=P{g=f
goto a
}
d= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(c)+4)
if s<d{g=f
goto a
}
if k!=0{goto k
}
t= -1
l:if d<s{goto d
}
if d<=0{goto m
}
u=d<<2-4
Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(c))
l=u+Q
n=R+u
v=d+1
n:w= *_i32(a,uint32(l))
x= *_i32(a,uint32(n))
if uint32(x)<uint32(w){g=f
goto a
}
if uint32(w)<uint32(x){goto d
}
y=4
z=v-1
if 2<=z{l=l-y
n=n-y
v=z
goto n
}
h=0
c:return base.B2i32(h==0)
e:return 0
f:q=b
goto g
h:if b!=0{goto o
}
r=base.B2i32(c!=0)
p:h=r
goto c
o:r= -1
goto p
i:f= -1
goto j
a:h=g
goto c
k:t=1
goto l
d:g=t
goto a
m:h=0
goto c
}
func Fn18205(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+68)
if c==0{goto b
}
h=Fn18135(m,b,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9128737,433,8810416)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=0
Fn17930(m,5,125,d,d)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn18237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,c,f,g,d int32
switch l0{case 0:goto b
default:d=1
case 2:goto c
}
d:return d
c:f= *_i32(a,uint32(l1))
Fn18226(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1))=0
d=2
goto d
b:b=Fn18225(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l1))=b
if b!=0{goto e
}
c=0
f:return c
a:return 0
e:c=2
goto f
}
func Fn18265(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,h,b,f,i,j,g int32
c=0
d= *_i32(a,uint32(l1)+12)
if d==c{goto b
}
e=Fn18239(m,d,135)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if e==0{goto c
}
b=e
d:f=Fn18579(m,l0,116,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if f!=0{g=f
goto e
}
Fn18226(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:g=0
e:return g
b:b=c
goto d
a:return 0
}
func Fn18290(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,c,g,h,i int32
d= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(d)+8)
if b==0{goto b
}
h=Fn17633(m,b,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9128758,447,8810223)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,16,124,c,c)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn18403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+36)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l1,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
b=i
d:k=m.G0
m.G0=k+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=0
goto d
c:return 0
}
func Fn18404(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0))
b= *_i32(a,uint32(g)+60)
if b==0{goto b
}
h= *_i32(a,uint32(l0)+4)
i=m.T0[b].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=1
goto d
c:return 0
}
func Fn18408(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,c,j,d,k,l,n,e,o int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+44)
if i==0{goto b
}
b=0
c= *_i32(a,uint32(l0))
if c==b{goto c
}
j= *_i32(a,uint32(c)+108)
d=j
d:k= *_i32(a,uint32(l0)+44)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
e=l
f:o=m.G0
m.G0=o+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:e=0
goto f
c:d=0
goto d
e:return 0
}
func Fn18409(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,c,j,d,k,l,n,e,o int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+48)
if i==0{goto b
}
b=0
c= *_i32(a,uint32(l0))
if c==b{goto c
}
j= *_i32(a,uint32(c)+108)
d=j
d:k= *_i32(a,uint32(l0)+48)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
e=l
f:o=m.G0
m.G0=o+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:e=0
goto f
c:d=0
goto d
e:return 0
}
func Fn18426(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+48)
if b==0{goto b
}
g= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(b)+96)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn18445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var d,e,f,a,g,h,b,i int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
a= *(*int32)(unsafe.Add(c,uint32(l0)+120))
if a==0{goto b
}
g=m.T0[a].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,l3,l4)
c=m.M
h=m.ExcPending
if h!=0{goto c
}
b=g
d:i=m.G0
m.G0=i+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:b=0
goto d
c:return 0
}
func Fn18465(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0))
b= *_i32(a,uint32(g)+64)
if b==0{goto b
}
h= *_i32(a,uint32(l0)+4)
i=m.T0[b].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=1
goto d
c:return 0
}
func Fn18471(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,c,j,d,k,l,n,e,o int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+52)
if i==0{goto b
}
b=0
c= *_i32(a,uint32(l0))
if c==b{goto c
}
j= *_i32(a,uint32(c)+108)
d=j
d:k= *_i32(a,uint32(l0)+52)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
e=l
f:o=m.G0
m.G0=o+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:e=0
goto f
c:d=0
goto d
e:return 0
}
func Fn18491(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0))
if b==6{goto b
}
if b==912{goto b
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9119184,43,8481675)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,6,127,c,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
b:g=Fn18580(m,l0)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn18569(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,h,d,e,i,j,c int32
b=0
if l0==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+48)
if f!=0{goto b
}
d= *_i32(a,uint32(l0)+8)
if d==0{c=b
goto a
}
e= *_i32(a,uint32(d)+68)
if e==0{c=b
goto a
}
i=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
a:return c
b:g=Fn18426(m,l0,4)
a=m.M
h=m.ExcPending
if h==0{return base.B2i32(g==0)
}
c:return 0
}
func Fn18662(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+16)
e= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l1)+24)
Fn18669(m,l0,d,e,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l0)+28)=0
h= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+52)=h
c=1
a:return c
b:return 0
}
func Fn18678(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,c,F,G,w,k,ak,d,H,I,J,al,am,x,y int32
var K,L,N,O,P,l,n,e,f,Q,R,z,o,an,g,S int32
var T,U,ao,ap,A,B,V,W,X,Y,Z,p,q,h,i,aa int32
var ab,C,r,aq,j,ac,ad,ae,ar,as,D,E,af,ag,ah,ai int32
var aj,s,t,u int32
v=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if c!=0{goto k
}
F=v
l:if F==0{goto m
}
w= *_i32(a,uint32(b)+12)
if w!=0{goto n
}
k=1
o:ak= *_i32(a,uint32(c)+12)
if w!=ak{l=k
goto a
}
d= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(c)+4)
if H<d{l=k
goto a
}
if w!=0{goto p
}
I= -1
q:if d<H{goto h
}
if d<=0{goto r
}
J=d<<2-4
al= *_i32(a,uint32(b))
am= *_i32(a,uint32(c))
x=J+al
y=am+J
K=d+1
s:L= *_i32(a,uint32(x))
N= *_i32(a,uint32(y))
if uint32(N)<uint32(L){l=k
goto a
}
if uint32(L)<uint32(N){goto h
}
O=4
P=K-1
if 2<=P{x=x-O
y=y-O
K=P
goto s
}
n=0
d:if n!=0{u=v
goto e
}
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l1)+8)
if f!=0{goto t
}
Q=0
u:if Q==0{goto v
}
z= *_i32(a,uint32(e)+12)
if z!=0{goto w
}
o=1
x:an= *_i32(a,uint32(f)+12)
if z!=an{p=o
goto b
}
g= *_i32(a,uint32(e)+4)
S= *_i32(a,uint32(f)+4)
if S<g{p=o
goto b
}
if z!=0{goto y
}
T= -1
z:if g<S{goto i
}
if g<=0{goto A
}
U=g<<2-4
ao= *_i32(a,uint32(e))
ap= *_i32(a,uint32(f))
A=U+ao
B=ap+U
V=g+1
B:W= *_i32(a,uint32(A))
X= *_i32(a,uint32(B))
if uint32(X)<uint32(W){p=o
goto b
}
if uint32(W)<uint32(X){goto i
}
Y=4
Z=V-1
if 2<=Z{A=A-Y
B=B-Y
V=Z
goto B
}
q=0
f:if q!=0{u=v
goto e
}
if l2!=0{u=1
goto e
}
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+4)
if i!=0{goto C
}
aa=0
D:if aa==0{goto E
}
C= *_i32(a,uint32(h)+12)
if C!=0{goto F
}
r=1
G:aq= *_i32(a,uint32(i)+12)
if C!=aq{s=r
goto c
}
j= *_i32(a,uint32(h)+4)
ac= *_i32(a,uint32(i)+4)
if ac<j{s=r
goto c
}
if C!=0{goto H
}
ad= -1
I:if j<ac{goto j
}
if j<=0{goto J
}
ae=j<<2-4
ar= *_i32(a,uint32(h))
as= *_i32(a,uint32(i))
D=ae+ar
E=as+ae
af=j+1
K:ag= *_i32(a,uint32(D))
ah= *_i32(a,uint32(E))
if uint32(ah)<uint32(ag){s=r
goto c
}
if uint32(ag)<uint32(ah){goto j
}
ai=4
aj=af-1
if 2<=aj{D=D-ai
E=E-ai
af=aj
goto K
}
t=0
g:u=base.B2i32(t==0)
e:return u
k:F=b
goto l
m:if b!=0{goto L
}
G=base.B2i32(c!=0)
M:n=G
goto d
L:G= -1
goto M
n:k= -1
goto o
a:n=l
goto d
p:I=1
goto q
h:l=I
goto a
r:n=0
goto d
t:Q=e
goto u
v:if e!=0{goto N
}
R=base.B2i32(f!=0)
O:q=R
goto f
N:R= -1
goto O
w:o= -1
goto x
b:q=p
goto f
y:T=1
goto z
i:p=T
goto b
A:q=0
goto f
C:aa=h
goto D
E:if h!=0{goto P
}
ab=base.B2i32(i!=0)
Q:t=ab
goto g
P:ab= -1
goto Q
F:r= -1
goto G
c:t=s
goto g
H:ad=1
goto I
j:s=ad
goto c
J:t=0
goto g
}
func Fn18703(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b=(l0-1)&65535
if!(3<=uint32(b)){g= *_i32(a,uint32(b<<2)+uint32(_consts[162]))
return g
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9127827,210,9020967)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,57,232,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn18724(m*base.Module,l0 int32)int32{var a int64
var c,d,b,e,f,g int32
a=base.I64_extend_i32_u(l0)<<10
if int64(uint64(a)>>32)!=0{goto b
}
f=Fn18826(m,base.I32_wrap_i64(a),8835436,44)
g=m.ExcPending
if g!=0{goto a
}
return f
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,8835436,44,0)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,15,127,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn18744(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,g,c,h,f,i,j int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{return 0
}
d=58
e=Fn37989(m,a,d)
b=m.M
g=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if g==d{c=e
}else{c=0
}
if c==0{h=Fn37997(m,a)
b=m.M
f=h
}else{f=c-a
}
i=Fn18841(m,a,f,9126246,197)
b=m.M
j=m.ExcPending
if j!=0{return 0
}
return i
}
func Fn18791(m*base.Module){a:=m.M
var C,o,f,p,b,D,q,r,d,s,t,g,h,i,E,u int32
var F,v,j,w,c,G,x,y,e,z,A,k,l,n,H,B int32
var I int32
_,_=F,I
C=int32(*(*uint8)(unsafe.Add(a,_consts[163])))
if C!=0{goto c
}
d:v=28161376
j=9114570
w=512
c=0
e:G=int32(*_u8(a,uint32(c)+uint32(_consts[163])))
if G==0{goto f
}
x=c+1
if w!=x{c=x
goto e
}
B=j
g:I=Fn37997(m,B)
a=m.M
*(*int32)(unsafe.Add(a,_consts[164]))=28161376
return
c:o=28161376
f=9718121
p=512
b=0
h:D=int32(*_u8(a,uint32(b)+uint32(_consts[163])))
if D==0{goto i
}
q=b+1
if p!=q{b=q
goto h
}
u=f
j:F=Fn37997(m,u)
a=m.M
goto d
i:if b==511{goto k
}
r=o+b
d=0
l:s=d+r
t=int32(*_u8(a,uint32(d)+uint32(_consts[165])))
if t==0{goto m
}
*_u8(a,uint32(s))=uint8(t)
g=d+1
if b^-1+p!=g{d=g
goto l
}
h=d+9718122
i=g+r
a:E=0
*_u8(a,uint32(i))=uint8(E)
u=h
goto j
k:h=f
i=o+b
goto a
m:h=f+d
i=s
goto a
f:if c==511{goto n
}
y=v+c
e=0
o:z=e+y
A=int32(*_u8(a,uint32(e)+uint32(_consts[166])))
if A==0{goto p
}
*_u8(a,uint32(z))=uint8(A)
k=e+1
if c^-1+w!=k{e=k
goto o
}
l=e+9114571
n=k+y
b:H=0
*_u8(a,uint32(n))=uint8(H)
B=l
goto g
n:l=j
n=v+c
goto b
p:l=j+e
n=z
goto b
}
func Fn18838(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto a
}
b= *_i32(a,uint32(c))
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+16)
Fn38023(m,e)
a=m.M
f= *_i32(a,uint32(b)+32)
Fn38023(m,f)
a=m.M
Fn38023(m,b)
a=m.M
g=Fn14042(m,d)
a=m.M
h= *_i32(a,uint32(l0))
Fn38023(m,h)
a=m.M
switch g+1{case 0:goto b
case 1:goto c
default:}
a: *(*int32)(unsafe.Add(a,_consts[147]))=28
c:return
b:return
}
func Fn18842(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var c,a,f,d,e,b int32
if l1==0{b=l0
goto a
}
c=l1
a=l0
b:f=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
if f==0{b=a
goto a
}
d=1
e=c-d
if e!=0{c=e
a=a+d
goto b
}
b=l0+l1
a:return b-l0
}
func Fn18866(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
*_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+4)=0
*_i64(a,uint32(l0)+12)= -4294967296
c=int32(*_u8(a,uint32(l0)+24))
d=c|1
*_u8(a,uint32(l0)+24)=uint8(d)
b=Fn18827(m,20,9122434,110)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(l0)+20)=b
return base.B2i32(b!=0)
}
func Fn18868(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
b=0
d= *_i32(a,uint32(l0)+20)
if d==b{c=b
goto a
}
e= *_i32(a,uint32(d))
if e!=0{c=b
goto a
}
f=Fn18858(m,l0,d,1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f==0{c=b
goto a
}
h= *_i32(a,uint32(l0)+20)
Fn18829(m,h,9122434,360)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l0)+20)=0
c=1
a:return c
b:return 0
}
func Fn18877(m*base.Module)int32{a:=m.M
var b,d,c,e,f int32
b=Fn18827(m,12,9132556,93)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:c=Fn19435(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(b)+8)=c
if c!=0{goto f
}
Fn18829(m,b,9132556,98)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto c
d: *_i32(a,uint32(c)+24)=11647
goto e
f:return b
}
func Fn18893(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,e,f int32
if l0==0{goto a
}
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==0{goto a
}
a=l0
d=c
b:g=Fn37990(m,l1,d)
b=m.M
if g==0{goto c
}
e=a+20
f= *(*int32)(unsafe.Add(b,uint32(e)))
if f!=0{a=e
d=f
goto b
}
a:return 0
c:return a
}
func Fn18987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c,d,e,f int32
if l1<0{goto b
}
a=int32(uint32(l1)>>23)
c:if a!=0{goto d
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+48))
Fn17931(m,e,l1,l2,l3)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:a=2
goto c
d:if l1<0{goto e
}
c=8388607
f:Fn17931(m,a,c&l1,l2,l3)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
return
e:c=2147483647
goto f
a:return
}
func Fn19007(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,d,b,h,i,j,k,c int32
if l1!=0{goto c
}
g= *_i32(a,uint32(l0)+8)
d=1
b=g+d
*_i32(a,uint32(l0)+8)=b
h=int32(*_u8(a,uint32(l0)+104))
if h&d==0{c=b
goto a
}
i=Fn18952(m,l0,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{c=b
goto a
}
Fn18963(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
c=0
a:return c
c:e=Fn18973(m,l0,1,0)
a=m.M
f=m.ExcPending
if f==0{return e
}
b:return 0
}
func Fn19008(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,f,g,h,a int32
if l1!=0{goto c
}
Fn18963(m,l0)
h=m.ExcPending
if h!=0{goto b
}
a=1
a:return a
c:b=0
if l0==b{a=b
goto a
}
c=1
d=Fn18961(m,l0,c,c)
e=m.ExcPending
if e!=0{goto b
}
if d<0{a=b
goto a
}
if d!=0{a=1
goto a
}
f=Fn18962(m,l0)
g=m.ExcPending
if g==0{return f
}
b:return 0
}
func Fn19045(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
d= *(*int32)(unsafe.Add(b,_consts[167]))
Fn18718(m,d,11729,11730,a+4)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn19046(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
if e==f{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l1)+4)
m.T0[h].(func(*base.Module,int32,int32))(m,l0,g)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return
}
func Fn19190(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,c,d,e,f,g,h,b int32
a=Fn17054(m,4)
c=m.ExcPending
if c!=0{goto a
}
if a==0{b=0
goto b
}
d=Fn17049(m,a,l1,l2)
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto d
}
c:Fn17052(m,a)
h=m.ExcPending
if h!=0{goto a
}
b=0
b:return b
a:return 0
d:f=Fn19197(m,l0,51,4,a)
g=m.ExcPending
if g!=0{goto a
}
if f!=0{b=1
goto b
}
goto c
goto c
}
func Fn19204(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,l,c int32
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l0)+20)
if d==0{c=b
goto a
}
e= *_i32(a,uint32(l0)+16)
f=Fn19065(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f!=22{goto d
}
c:k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(k)+16)
c=l
a:return c
b:return 0
d:h= *_i32(a,uint32(l0)+16)
i=Fn19065(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=24{c=b
goto a
}
goto c
goto c
}
func Fn19220(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+16)
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
Fn18829(m,l0,9118368,232)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn19221(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+16)
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
Fn18829(m,l0,9118368,224)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn19234(m*base.Module,l0 int64,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l2))=b
*_i32(a,uint32(b)+48)=0
d= *_i32(a,uint32(l2))
Fn18718(m,d,11839,11840,l2)
a=m.M
e=m.ExcPending
if e!=0{return
}
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(f)+48)=c
return
}
func Fn19352(m*base.Module,l0 int32)int32{b:=m.M
var e,a,f,c,d,g,h int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=Fn17040(m,24342612,e)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto b
}
c:return 0
a:return 0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+4))
if c==0{goto d
}
d=Fn17149(m,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=d
if d!=0{goto e
}
Fn19337(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:return a
e:return a
}
func Fn19357(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn17307(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn17307(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn17307(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+12)
Fn17307(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+36)
Fn19031(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,l0,9132351,88)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
}
func Fn19377(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,k,e,f,b,g,c,l,n,o,d,p,j int32
h=0
i= *_i32(a,uint32(l0)+72)
if i==h{e= -1
}else{k= *_i32(a,uint32(i))
e=k
}
if e<=0{return 0
}
f=l1
b=h
for{g= *_i32(a,uint32(l0)+72)
c=0
if g==c{d=c
}else{if b<0{d=c
}else{l= *_i32(a,uint32(g))
if l<=b{d=c
}else{n= *_i32(a,uint32(g)+4)
o= *_i32(a,uint32(n+b<<2))
d=o
}
}
}
p= *_i32(a,uint32(d))
*_i32(a,uint32(f))=p
j=b+1
if e!=j{f=f+4
b=j
continue
}
break
break
}
return 1
}
func Fn19412(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
var d,e,f,g int64
if l0==0{return 1
}
b= *_i32(a,uint32(l0+16))
c= *(*int32)(unsafe.Add(a,_consts[168]))
d= *_i64(a,uint32(l0))
e= *(*int64)(unsafe.Add(a,_consts[169]))
f= *_i64(a,uint32(l0+8))
g= *(*int64)(unsafe.Add(a,_consts[170]))
return base.B2i32(base.I64_extend_i32_u(b^c)|(d^e|(f^g))==0)
}
func Fn19440(m*base.Module,l0 int32,l1 int32)int32{var b,c,a,d,e,f int32
if l0==0{goto b
}
if l1<0{goto c
}
e=Fn19437(m,l0,l1,1)
f=m.ExcPending
if f!=0{goto a
}
return e
b:Fn17928(m)
b=m.ExcPending
if b!=0{goto a
}
Fn17929(m,9128290,235,8873972)
c=m.ExcPending
if c!=0{goto a
}
a=0
Fn17930(m,15,786690,a,a)
d=m.ExcPending
if d==0{return 0
}
a:return 0
c:return 1
}
func Fn19455(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f int32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+8)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
c= *_i32(a,uint32(l0))
if 2<=c{goto b
}
c: *_i32(a,uint32(l0)+8)=1
a:return
b:e= *_i32(a,uint32(l0)+4)
Fn37972(m,e,c,4,b)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn19473(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+60)
d=1
*_i32(a,uint32(l0)+60)=c-d
if d<c{goto c
}
Fn18963(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:Fn18829(m,l0,9129079,39)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
c:return
b:return
}
func Fn19480(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+60)
d=1
*_i32(a,uint32(l0)+60)=c-d
if d<c{goto c
}
Fn18963(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:Fn18829(m,l0,9129079,39)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
c:return
b:return
}
func Fn19532(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
f= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(f)+12)
if b==0{goto a
}
g= *_i32(a,uint32(l0)+24)
m.T0[b].(func(*base.Module,int32,int32))(m,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn19610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,j,s,t,k,u,c,d,e,f,g,h,l,n,o,i int32
var p,b,q int32
r= *_i32(a,uint32(l0))
j= *_i32(a,uint32(r))
s= *_i32(a,uint32(j)+8)
t= *_i32(a,uint32(l1))
k= *_i32(a,uint32(t))
u= *_i32(a,uint32(k)+8)
c= *_i32(a,uint32(j))
d= *_i32(a,uint32(k))
if c<d{goto b
}
e=d
c:f=0
if e==f{b=f
goto a
}
g=s
h=u
l=e
d:n=int32(*_u8(a,uint32(g)))
o=int32(*_u8(a,uint32(h)))
if n==o{goto e
}
b=n-o
a:if b!=0{goto f
}
q=c-d
g:return q
b:e=c
goto c
e:i=1
p=l-i
if p!=0{g=g+i
h=h+i
l=p
goto d
}
b=f
goto a
f:q=b
goto g
}
func Fn19850(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
switch b-1{case 0:goto c
case 1:goto d
default:}
a:Fn18829(m,l0,9120737,686)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
d:e= *_i32(a,uint32(l0)+4)
Fn19968(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto a
c:c= *_i32(a,uint32(l0)+4)
Fn20024(m,c)
a=m.M
d=m.ExcPending
if d==0{goto a
}
b:return
}
func Fn19889(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+4)
Fn17014(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=int32(*_u8(a,uint32(l0)))
if d&4==0{goto e
}
b:g= *_i32(a,uint32(l0)+12)
Fn19451(m,g,12028)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9134375,27)
a=m.M
i=m.ExcPending
if i==0{goto d
}
a:return
e:e= *_i32(a,uint32(l0)+8)
Fn19451(m,e,12234)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn19905(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f,g,h,i,j int32
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+144)
if f!=0{goto c
}
i=Fn19901(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9118514,310,8470409)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,11,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return-1
}
a:return 0
c:g=Fn19900(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
}
func Fn19942(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,p,q,c,d,e,k,l,n,f,o,g int32
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+4)
j= *_i32(a,uint32(l1))
b= *_i32(a,uint32(j)+4)
if uint32(i)<uint32(b){goto b
}
if uint32(b)<uint32(i){goto c
}
p= *_i32(a,uint32(h))
q= *_i32(a,uint32(j))
c=0
if b==c{g=c
goto a
}
d=p
e=q
k=b
d:l=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(e)))
if l==n{goto e
}
g=l-n
a:return g
b:return-1
c:return 1
e:f=1
o=k-f
if o!=0{d=d+f
e=e+f
k=o
goto d
}
g=c
goto a
}
func Fn19943(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+80)
if l1!=0{goto a
}
b=0
b:if c!=b{goto c
}
d:if l1!=0{goto e
}
f:return
a:d= *_i32(a,uint32(l1)+80)
b=d
goto b
c:Fn18829(m,c,9126223,835)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+80)=b
goto d
}
return
e: *_i32(a,uint32(l1)+80)=0
goto f
}
func Fn19953(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,j,k,e,f,g,h,l,c,n,o,p,q,r,i int32
b=l0+72
d=l0+20
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(d))
e=Fn19073(m,j,k)
a=m.M
if e!=0{c=e
goto a
}
f=0
g= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(d)+4)
if g|h==f{c=f
goto a
}
l=Fn17038(m,g,h)
a=m.M
c=l
a:if c!=0{goto b
}
n= *_i32(a,uint32(l0)+212)
o= *_i32(a,uint32(l0)+216)
p= *_i32(a,uint32(l0)+220)
q=Fn17552(m,24363480,b,l0+80,l0,n,l1,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
i=q
d:return i
b:i=0
goto d
c:return 0
}
func Fn19984(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0))
if l1==c{goto b
}
b=Fn17136(m,24362904,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto c
}
e= *_i32(a,uint32(l0))
Fn17094(m,e,24362904)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=b
return 1
b:return base.B2i32(l1!=0)
a:return 0
c:return 0
}
func Fn20002(m*base.Module,l0 int32)int32{a:=m.M
var b,f,d,g,h,c,i,e int32
b=Fn20001(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
d= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=d+1
if base.B2i32(0<d)==0{goto c
}
e=b
d:return e
a:return 0
b:return 0
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9118740,466,8515631)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,11,786691,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=c
goto d
}
func Fn20007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,b,e,f,g int32
if l0!=0{c= *_i32(a,uint32(l4))
d= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=d
}else{}
if l1!=0{b= *_i32(a,uint32(l4)+4)
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=e
f= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=f
}else{}
if l3!=0{g= *_i32(a,uint32(l4))
*_i32(a,uint32(l3))=g
}else{}
return 1
}
func Fn20057(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[171]))
if b==0{goto b
}
h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c= -1
goto d
c:return 0
}
func Fn20158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+44)=l3
*_i32(a,uint32(l0)+40)=l4
*_i64(a,uint32(l0)+32)=b
c=56
d=(l2-1)&7|(l1<<2+c)&c
*_u8(a,uint32(l0))=uint8(d)
return
}
func Fn20161(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,u,n,o,e,p,v,w,x,y,z,A,B,Y,C int32
var f,ax,l,D,ay,az,Z,aA,aB,E,aC,aa,aD,ab,ac,F int32
var ad,ae,q,G,af,r,h,ag,ah,ai,aj,H,g,aE,I,aF int32
var aG,aH,aI,J,K,L,N,aJ,ak,al,O,am,an,s,P,ao int32
var t,i,ap,aq,ar,as,Q,c,aK,R,aL,aM,aN,aO,S,T int32
var U,j,aP,aQ,V,aR,aS,aT,at,aU,au,aV,av,aw,W,k int32
var aW,aX,aY,aZ,a0 int32
var X int64
d=l2<<3
b=l0+128
if l1==0{goto a
}
if b==0{goto a
}
if d==128{goto b
}
if d==256{goto b
}
if d==192{goto b
}
e:W=56
k=l0+W
aW= *_i32(a,uint32(l0)+8)
aX= *_i32(a,uint32(l0)+4)
X=0
*_i64(a,uint32(k))=X
*_i64(a,uint32(k)+8)=X
*_i32(a,uint32(k)+44)=b
*_i32(a,uint32(k)+40)=12432
*_i64(a,uint32(k)+32)=X
aY=(aX-1)&7|(aW<<2+W)&W
*_u8(a,uint32(k))=uint8(aY)
*_i32(a,uint32(l0)+104)=0
aZ=int32(*_u8(a,uint32(l0)))
a0=aZ|2
*_u8(a,uint32(l0))=uint8(a0)
return 1
a:goto e
b:if d==128{goto f
}
if d==192{goto g
}
*_i32(a,uint32(b)+240)=14
c:u= *_i32(a,uint32(l1))
n=16
o= -16711936
e=8
p=int32(uint32((u^base.I32_rotr(u,n))&o)>>(uint(e)%32))^base.I32_rotr(u,e)
*_i32(a,uint32(b))=p
v= *_i32(a,uint32(l1)+4)
w=int32(uint32((v^base.I32_rotr(v,n))&o)>>(uint(e)%32))^base.I32_rotr(v,e)
*_i32(a,uint32(b)+4)=w
x= *_i32(a,uint32(l1)+8)
y=int32(uint32((x^base.I32_rotr(x,n))&o)>>(uint(e)%32))^base.I32_rotr(x,e)
*_i32(a,uint32(b)+8)=y
z= *_i32(a,uint32(l1)+12)
A=int32(uint32((z^base.I32_rotr(z,n))&o)>>(uint(e)%32))^base.I32_rotr(z,e)
*_i32(a,uint32(b)+12)=A
if d==128{goto h
}
F= *_i32(a,uint32(l1)+16)
ad=16
ae= -16711936
q=8
*_i32(a,uint32(b)+16)=int32(uint32((F^base.I32_rotr(F,ad))&ae)>>(uint(q)%32))^base.I32_rotr(F,q)
G= *_i32(a,uint32(l1)+20)
af=int32(uint32((G^base.I32_rotr(G,ad))&ae)>>(uint(q)%32))^base.I32_rotr(G,q)
*_i32(a,uint32(b)+20)=af
if d==192{goto i
}
O= *_i32(a,uint32(l1)+24)
am=16
an= -16711936
s=8
*_i32(a,uint32(b)+24)=int32(uint32((O^base.I32_rotr(O,am))&an)>>(uint(s)%32))^base.I32_rotr(O,s)
P= *_i32(a,uint32(l1)+28)
ao=int32(uint32((P^base.I32_rotr(P,am))&an)>>(uint(s)%32))^base.I32_rotr(P,s)
*_i32(a,uint32(b)+28)=ao
if d!=256{goto a
}
t= -192
i=ao
ap=A
aq=p
ar=w
as=y
Q=24399120
j:c=t+b
aK= *_i32(a,uint32(Q))
R=1020
aL=int32(*_u8(a,uint32(int32(uint32(i)>>22)&R)+uint32(_consts[172])))
aM=int32(*_u8(a,uint32(int32(uint32(i)>>14)&R)+uint32(_consts[173])))
aN=int32(*_u8(a,uint32(int32(uint32(i)>>6)&R)+uint32(_consts[174])))
aO=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[175])))
S=aK^(aL^(aM<<24^aq^aN<<16^aO<<8))
*_i32(a,uint32(c+224))=S
T=S^ar
*_i32(a,uint32(c+228))=T
U=T^as
*_i32(a,uint32(c+232))=U
j=ap^U
*_i32(a,uint32(c+236))=j
if t==0{goto a
}
aP=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[172])))
aQ= *_i32(a,uint32(c+208))
V=1020
aR=int32(*_u8(a,uint32(int32(uint32(j)>>22)&V)+uint32(_consts[173])))
aS=int32(*_u8(a,uint32(int32(uint32(j)>>14)&V)+uint32(_consts[174])))
aT=int32(*_u8(a,uint32(int32(uint32(j)>>6)&V)+uint32(_consts[175])))
at=aP^(aQ^aR<<24^aS<<16^aT<<8)
*_i32(a,uint32(c+240))=at
aU= *_i32(a,uint32(c+212))
au=aU^at
*_i32(a,uint32(c+244))=au
aV= *_i32(a,uint32(c+216))
av=aV^au
*_i32(a,uint32(c+248))=av
aw=i^av
*_i32(a,uint32(c+252))=aw
t=t+32
i=aw
ap=j
aq=S
ar=T
as=U
Q=Q+4
goto j
f: *_i32(a,uint32(b)+240)=10
goto c
g: *_i32(a,uint32(b)+240)=12
goto c
d:goto a
h:B= -160
Y=p
C=24399120
k:f=b+B
ax= *_i32(a,uint32(C))
l= *_i32(a,uint32(f+172))
D=1020
ay=int32(*_u8(a,uint32(int32(uint32(l)>>14)&D)+uint32(_consts[173])))
az=int32(*_u8(a,uint32(int32(uint32(l)>>6)&D)+uint32(_consts[174])))
Z=16
aA=int32(*_u8(a,uint32(l&255<<2)+uint32(_consts[175])))
aB=int32(*_u8(a,uint32(int32(uint32(l)>>22)&D)+uint32(_consts[172])))
E=ax^(ay<<24^Y^az<<(uint(Z)%32)^aA<<8^aB)
*_i32(a,uint32(f+176))=E
aC= *_i32(a,uint32(f+164))
aa=aC^E
*_i32(a,uint32(f+180))=aa
aD= *_i32(a,uint32(f+168))
ab=aD^aa
*_i32(a,uint32(f+184))=ab
*_i32(a,uint32(f+188))=l^ab
ac=B+Z
if ac!=0{B=ac
Y=E
C=C+4
goto k
}
goto d
i:r= -168
h=af
ag=A
ah=p
ai=w
aj=y
H=24399120
l:g=r+b
aE= *_i32(a,uint32(H))
I=1020
aF=int32(*_u8(a,uint32(int32(uint32(h)>>22)&I)+uint32(_consts[172])))
aG=int32(*_u8(a,uint32(int32(uint32(h)>>14)&I)+uint32(_consts[173])))
aH=int32(*_u8(a,uint32(int32(uint32(h)>>6)&I)+uint32(_consts[174])))
aI=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[175])))
J=aE^(aF^(aG<<24^ah^aH<<16^aI<<8))
*_i32(a,uint32(g+192))=J
K=J^ai
*_i32(a,uint32(g+196))=K
L=K^aj
*_i32(a,uint32(g+200))=L
N=ag^L
*_i32(a,uint32(g+204))=N
if r==0{goto d
}
aJ= *_i32(a,uint32(g+184))
ak=aJ^N
*_i32(a,uint32(g+208))=ak
al=h^ak
*_i32(a,uint32(g+212))=al
r=r+24
h=al
ag=N
ah=J
ai=K
aj=L
H=H+4
goto l
}
func Fn20179(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,t,l,n,e,o,u,v,w,x,y,z,A,V,B int32
var f,au,k,C,av,aw,W,ax,ay,D,az,X,aA,Y,Z,E int32
var aa,ab,p,F,ac,q,h,ad,ae,af,ag,G,g,aB,H,aC int32
var aD,aE,aF,I,J,K,L,aG,ah,ai,N,aj,ak,r,O,al int32
var s,i,am,an,ao,ap,P,c,aH,Q,aI,aJ,aK,aL,R,S int32
var T,j,aM,aN,U,aO,aP,aQ,aq,aR,ar,aS,as,at,aT,aU int32
var aV int32
d=l2<<3
b=l0+648
if l1==0{goto a
}
if b==0{goto a
}
if d==128{goto b
}
if d==256{goto b
}
if d==192{goto b
}
e:Fn20175(m,l0+208,b,12432)
a=m.M
aT=m.ExcPending
if aT!=0{goto f
}
*_i32(a,uint32(l0)+640)=0
aU=int32(*_u8(a,uint32(l0)+52))
aV=aU|4
*_u8(a,uint32(l0)+52)=uint8(aV)
return 1
a:goto e
b:if d==128{goto g
}
if d==192{goto h
}
*_i32(a,uint32(b)+240)=14
c:t= *_i32(a,uint32(l1))
l=16
n= -16711936
e=8
o=int32(uint32((t^base.I32_rotr(t,l))&n)>>(uint(e)%32))^base.I32_rotr(t,e)
*_i32(a,uint32(b))=o
u= *_i32(a,uint32(l1)+4)
v=int32(uint32((u^base.I32_rotr(u,l))&n)>>(uint(e)%32))^base.I32_rotr(u,e)
*_i32(a,uint32(b)+4)=v
w= *_i32(a,uint32(l1)+8)
x=int32(uint32((w^base.I32_rotr(w,l))&n)>>(uint(e)%32))^base.I32_rotr(w,e)
*_i32(a,uint32(b)+8)=x
y= *_i32(a,uint32(l1)+12)
z=int32(uint32((y^base.I32_rotr(y,l))&n)>>(uint(e)%32))^base.I32_rotr(y,e)
*_i32(a,uint32(b)+12)=z
if d==128{goto i
}
E= *_i32(a,uint32(l1)+16)
aa=16
ab= -16711936
p=8
*_i32(a,uint32(b)+16)=int32(uint32((E^base.I32_rotr(E,aa))&ab)>>(uint(p)%32))^base.I32_rotr(E,p)
F= *_i32(a,uint32(l1)+20)
ac=int32(uint32((F^base.I32_rotr(F,aa))&ab)>>(uint(p)%32))^base.I32_rotr(F,p)
*_i32(a,uint32(b)+20)=ac
if d==192{goto j
}
N= *_i32(a,uint32(l1)+24)
aj=16
ak= -16711936
r=8
*_i32(a,uint32(b)+24)=int32(uint32((N^base.I32_rotr(N,aj))&ak)>>(uint(r)%32))^base.I32_rotr(N,r)
O= *_i32(a,uint32(l1)+28)
al=int32(uint32((O^base.I32_rotr(O,aj))&ak)>>(uint(r)%32))^base.I32_rotr(O,r)
*_i32(a,uint32(b)+28)=al
if d!=256{goto a
}
s= -192
i=al
am=z
an=o
ao=v
ap=x
P=24399120
k:c=s+b
aH= *_i32(a,uint32(P))
Q=1020
aI=int32(*_u8(a,uint32(int32(uint32(i)>>22)&Q)+uint32(_consts[172])))
aJ=int32(*_u8(a,uint32(int32(uint32(i)>>14)&Q)+uint32(_consts[173])))
aK=int32(*_u8(a,uint32(int32(uint32(i)>>6)&Q)+uint32(_consts[174])))
aL=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[175])))
R=aH^(aI^(aJ<<24^an^aK<<16^aL<<8))
*_i32(a,uint32(c+224))=R
S=R^ao
*_i32(a,uint32(c+228))=S
T=S^ap
*_i32(a,uint32(c+232))=T
j=am^T
*_i32(a,uint32(c+236))=j
if s==0{goto a
}
aM=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[172])))
aN= *_i32(a,uint32(c+208))
U=1020
aO=int32(*_u8(a,uint32(int32(uint32(j)>>22)&U)+uint32(_consts[173])))
aP=int32(*_u8(a,uint32(int32(uint32(j)>>14)&U)+uint32(_consts[174])))
aQ=int32(*_u8(a,uint32(int32(uint32(j)>>6)&U)+uint32(_consts[175])))
aq=aM^(aN^aO<<24^aP<<16^aQ<<8)
*_i32(a,uint32(c+240))=aq
aR= *_i32(a,uint32(c+212))
ar=aR^aq
*_i32(a,uint32(c+244))=ar
aS= *_i32(a,uint32(c+216))
as=aS^ar
*_i32(a,uint32(c+248))=as
at=i^as
*_i32(a,uint32(c+252))=at
s=s+32
i=at
am=j
an=R
ao=S
ap=T
P=P+4
goto k
g: *_i32(a,uint32(b)+240)=10
goto c
h: *_i32(a,uint32(b)+240)=12
goto c
d:goto a
i:A= -160
V=o
B=24399120
l:f=b+A
au= *_i32(a,uint32(B))
k= *_i32(a,uint32(f+172))
C=1020
av=int32(*_u8(a,uint32(int32(uint32(k)>>14)&C)+uint32(_consts[173])))
aw=int32(*_u8(a,uint32(int32(uint32(k)>>6)&C)+uint32(_consts[174])))
W=16
ax=int32(*_u8(a,uint32(k&255<<2)+uint32(_consts[175])))
ay=int32(*_u8(a,uint32(int32(uint32(k)>>22)&C)+uint32(_consts[172])))
D=au^(av<<24^V^aw<<(uint(W)%32)^ax<<8^ay)
*_i32(a,uint32(f+176))=D
az= *_i32(a,uint32(f+164))
X=az^D
*_i32(a,uint32(f+180))=X
aA= *_i32(a,uint32(f+168))
Y=aA^X
*_i32(a,uint32(f+184))=Y
*_i32(a,uint32(f+188))=k^Y
Z=A+W
if Z!=0{A=Z
V=D
B=B+4
goto l
}
goto d
j:q= -168
h=ac
ad=z
ae=o
af=v
ag=x
G=24399120
m:g=q+b
aB= *_i32(a,uint32(G))
H=1020
aC=int32(*_u8(a,uint32(int32(uint32(h)>>22)&H)+uint32(_consts[172])))
aD=int32(*_u8(a,uint32(int32(uint32(h)>>14)&H)+uint32(_consts[173])))
aE=int32(*_u8(a,uint32(int32(uint32(h)>>6)&H)+uint32(_consts[174])))
aF=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[175])))
I=aB^(aC^(aD<<24^ae^aE<<16^aF<<8))
*_i32(a,uint32(g+192))=I
J=I^af
*_i32(a,uint32(g+196))=J
K=J^ag
*_i32(a,uint32(g+200))=K
L=ad^K
*_i32(a,uint32(g+204))=L
if q==0{goto d
}
aG= *_i32(a,uint32(g+184))
ah=aG^L
*_i32(a,uint32(g+208))=ah
ai=h^ah
*_i32(a,uint32(g+212))=ai
q=q+24
h=ai
ad=L
ae=I
af=J
ag=K
G=G+4
goto m
f:return 0
}
func Fn20181(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,416,9120663,35)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+24))=16
*(*int32)(unsafe.Add(b,uint32(a)+4))=24404608
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d=a
}else{d=0
}
return d
}
func Fn20194(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,416,9120663,35)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+24))=24
*(*int32)(unsafe.Add(b,uint32(a)+4))=24404608
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d=a
}else{d=0
}
return d
}
func Fn20196(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,416,9120663,35)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+24))=32
*(*int32)(unsafe.Add(b,uint32(a)+4))=24404608
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d=a
}else{d=0
}
return d
}
func Fn20216(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,848,9134324,311)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24405280
*(*int32)(unsafe.Add(b,uint32(a)+56))=65539
*(*int32)(unsafe.Add(b,uint32(a)+64))=12
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+784))=16
d=a
}else{d=0
}
return d
}
func Fn20221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=l0+624
c=int32(*_u8(a,uint32(l0)+80))
if c&2!=0{goto b
}
f=Fn20214(m,b,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{return 0
}
c:return 1
b:d=Fn20213(m,b,l1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto c
}
return 0
a:return 0
}
func Fn20232(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,848,9134324,311)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24405280
*(*int32)(unsafe.Add(b,uint32(a)+56))=65539
*(*int32)(unsafe.Add(b,uint32(a)+64))=12
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+784))=16
c=a
}else{c=0
}
return c
}
func Fn20234(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,848,9134324,311)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24405280
*(*int32)(unsafe.Add(b,uint32(a)+56))=65539
*(*int32)(unsafe.Add(b,uint32(a)+64))=12
c=16
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+784))=16
d=a
}else{d=0
}
return d
}
func Fn20238(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+80)
f= *_i32(a,uint32(e)+16)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
Fn18831(m,l0,88,9120612,56)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn20343(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,aJ,bz,bA,N,aK,Q,aL,aq,bB,D,y,P,s,bC int32
var R,S,t,bD,T,bE,U,bF,V,bG,aM,bH,aN,aO,ar,bI int32
var z,bJ,W,bK,bL,bM,bN,aP,aQ,bO,aR,aS,as,bP,A,bQ int32
var X,bR,bS,bT,bU,aT,aU,aV,bV,aW,aX,at,bW,B,bX,Y int32
var bY,bZ,b0,b1,aY,au,aZ,a0,a1,av,a2,a3,aw,ax,b2,ay int32
var a4,a5,Z,a6,az,a7,aA,a8,a9,aa,aB,e,aC,f,aD,g int32
var d,h,i,j,k,l,n,b3,ab,E,c,b4,F,b5,G,b6 int32
var H,I,b7,ba,b8,ac,b9,ca,cb,cc,bb,bc,cd,ad,ce,cf int32
var cg,ch,bd,aE,ae,af,J,ci,ag,cj,ck,cl,cm,be,bf,bg int32
var bh,bi,bj,o,bk,bl,bm,bn,p,q,r,cn,ah,co,cp,cq int32
var cr,bo,cs,ai,ct,cu,cv,cw,bp,bq,cx,aj,cy,cz,cA,cB int32
var br,bs,cC,ak,cD,cE,cF,cG,bt,aF,bu,bv,bw,u,al,aG int32
var bx,v,by,w,x,K,L,am,an,ao,ap,aH,O,cH,cI,cJ int32
var cK,cL int32
var aI int64
_=b2
C=l2<<3
b=l0+112
aJ=0
bz=base.I32_div_s(C+256,int32(32))
if l1==aJ{goto a
}
if b==0{goto a
}
if C==128{goto b
}
if C==256{goto b
}
if C!=192{goto a
}
b: *_i32(a,uint32(b)+272)=bz
bA=int32(*_u8(a,uint32(l1)+13))
N=16
aK=int32(*_u8(a,uint32(l1)+12))
Q=24
aL=bA<<(uint(N)%32)|aK<<(uint(Q)%32)
aq=int32(*_u8(a,uint32(l1)+15))
bB=int32(*_u8(a,uint32(l1)+14))
D=8
y=aL|(aq|bB<<(uint(D)%32))
P=2
s=int32(uint32(C-128)>>(uint(P)%32))
bC= *_i32(a,uint32(s)+uint32(_consts[176]))
R=y^bC
S=14
t=1020
bD= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&t)+uint32(_consts[177]))
T=22
bE= *_i32(a,uint32(int32(uint32(R)>>(uint(T)%32))&t)+uint32(_consts[178]))
U=6
bF= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&t)+uint32(_consts[179]))
V=255
bG= *_i32(a,uint32(R&V<<(uint(P)%32))+uint32(_consts[180]))
aM=bD^bE^bF^bG
bH=int32(*_u8(a,uint32(l1)+9))
aN=int32(*_u8(a,uint32(l1)+8))
aO=bH<<(uint(N)%32)|aN<<(uint(Q)%32)
ar=int32(*_u8(a,uint32(l1)+11))
bI=int32(*_u8(a,uint32(l1)+10))
z=aO|(ar|bI<<(uint(D)%32))
bJ= *_i32(a,uint32(s)+uint32(_consts[181]))
W=z^bJ
bK= *_i32(a,uint32(int32(uint32(W)>>(uint(S)%32))&t)+uint32(_consts[177]))
bL= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&t)+uint32(_consts[178]))
bM= *_i32(a,uint32(int32(uint32(W)>>(uint(U)%32))&t)+uint32(_consts[179]))
bN= *_i32(a,uint32(W&V<<(uint(P)%32))+uint32(_consts[180]))
aP=bK^bL^bM^bN
aQ=aM^aP
bO=int32(*_u8(a,uint32(l1)+1))
aR=int32(*_u8(a,uint32(l1)))
aS=bO<<(uint(N)%32)|aR<<(uint(Q)%32)
as=int32(*_u8(a,uint32(l1)+3))
bP=int32(*_u8(a,uint32(l1)+2))
A=aS|(as|bP<<(uint(D)%32))
bQ= *_i32(a,uint32(s)+uint32(_consts[182]))
X=A^bQ
bR= *_i32(a,uint32(int32(uint32(X)>>(uint(S)%32))&t)+uint32(_consts[177]))
bS= *_i32(a,uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[178]))
bT= *_i32(a,uint32(int32(uint32(X)>>(uint(U)%32))&t)+uint32(_consts[179]))
bU= *_i32(a,uint32(X&V<<(uint(P)%32))+uint32(_consts[180]))
aT=bR^bS^bT^bU
aU=aQ^aT
aV= -16711936
bV=int32(*_u8(a,uint32(l1)+5))
aW=int32(*_u8(a,uint32(l1)+4))
aX=bV<<(uint(N)%32)|aW<<(uint(Q)%32)
at=int32(*_u8(a,uint32(l1)+7))
bW=int32(*_u8(a,uint32(l1)+6))
B=aX|(at|bW<<(uint(D)%32))
bX= *_i32(a,uint32(s)+uint32(_consts[183]))
Y=B^bX
bY= *_i32(a,uint32(int32(uint32(Y)>>(uint(S)%32))&t)+uint32(_consts[177]))
bZ= *_i32(a,uint32(int32(uint32(Y)>>(uint(T)%32))&t)+uint32(_consts[178]))
b0= *_i32(a,uint32(int32(uint32(Y)>>(uint(U)%32))&t)+uint32(_consts[179]))
b1= *_i32(a,uint32(Y&V<<(uint(P)%32))+uint32(_consts[180]))
aY=bY^bZ^b0^b1^aP
au=aY^aT
aZ=base.I32_rotl(aQ^au,N)
a0=aU<<(uint(D)%32)&aV|int32(uint32(aU)>>(uint(D)%32))&16711935^aZ
a1=a0^au
av=aY^aM
a2=int32(uint32((av^base.I32_rotr(av,N))&aV)>>(uint(D)%32))^base.I32_rotr(av,D)
a3=aZ^a2
aw=a1^a3
ax=a0^a2
b2=base.B2i32(uint32(C)<129)
if uint32(C)<129{goto d
}
ay= *_i32(a,uint32(l1)+20)
a4=16
a5= -16711936
Z=8
a6=int32(uint32((ay^base.I32_rotr(ay,a4))&a5)>>(uint(Z)%32))^base.I32_rotr(ay,Z)
az= *_i32(a,uint32(l1)+16)
a7=int32(uint32((az^base.I32_rotr(az,a4))&a5)>>(uint(Z)%32))^base.I32_rotr(az,Z)
if uint32(C)<193{e=aw
aC=a7
f=ax
aD=a6
goto c
}
aA= *_i32(a,uint32(l1)+28)
a8=16
a9= -16711936
aa=8
aB= *_i32(a,uint32(l1)+24)
e=int32(uint32((aB^base.I32_rotr(aB,a8))&a9)>>(uint(aa)%32))^base.I32_rotr(aB,aa)^aw
aC=a7
f=int32(uint32((aA^base.I32_rotr(aA,a8))&a9)>>(uint(aa)%32))^base.I32_rotr(aA,aa)^ax
aD=a6
c:g=31
d=1
*_i32(a,uint32(b)+200)=e<<(uint(g)%32)|int32(uint32(f)>>(uint(d)%32))^z
h=29
i=3
*_i32(a,uint32(b)+132)=e<<(uint(h)%32)|int32(uint32(f)>>(uint(i)%32))^B
*_i32(a,uint32(b)+76)=e<<(uint(d)%32)|int32(uint32(f)>>(uint(g)%32))^y
j=13
k=19
*_i32(a,uint32(b)+12)=e<<(uint(j)%32)|int32(uint32(f)>>(uint(k)%32))^y
l=aC^a1
*_i32(a,uint32(b)+204)=f<<(uint(g)%32)|int32(uint32(l)>>(uint(d)%32))^y
*_i32(a,uint32(b)+136)=f<<(uint(h)%32)|int32(uint32(l)>>(uint(i)%32))^z
*_i32(a,uint32(b)+64)=f<<(uint(d)%32)|int32(uint32(l)>>(uint(g)%32))^A
*_i32(a,uint32(b))=f<<(uint(j)%32)|int32(uint32(l)>>(uint(k)%32))^A
n=aD^au^a3
*_i32(a,uint32(b)+196)=n<<(uint(g)%32)|int32(uint32(e)>>(uint(d)%32))^B
*_i32(a,uint32(b)+192)=l<<(uint(g)%32)|int32(uint32(n)>>(uint(d)%32))^A
*_i32(a,uint32(b)+140)=l<<(uint(h)%32)|int32(uint32(n)>>(uint(i)%32))^y
*_i32(a,uint32(b)+128)=n<<(uint(h)%32)|int32(uint32(e)>>(uint(i)%32))^A
*_i32(a,uint32(b)+72)=n<<(uint(d)%32)|int32(uint32(e)>>(uint(g)%32))^z
*_i32(a,uint32(b)+68)=l<<(uint(d)%32)|int32(uint32(n)>>(uint(g)%32))^B
*_i32(a,uint32(b)+8)=n<<(uint(j)%32)|int32(uint32(e)>>(uint(k)%32))^z
*_i32(a,uint32(b)+4)=l<<(uint(j)%32)|int32(uint32(n)>>(uint(k)%32))^B
b3= *_i32(a,uint32(s)+uint32(_consts[184]))
ab=b3^f
E=14
c=1020
b4= *_i32(a,uint32(int32(uint32(ab)>>(uint(E)%32))&c)+uint32(_consts[180]))
F=22
b5= *_i32(a,uint32(int32(uint32(ab)>>(uint(F)%32))&c)+uint32(_consts[179]))
G=6
b6= *_i32(a,uint32(int32(uint32(ab)>>(uint(G)%32))&c)+uint32(_consts[178]))
H=255
I=2
b7= *_i32(a,uint32(ab&H<<(uint(I)%32))+uint32(_consts[177]))
ba=b4^b5^b6^b7
b8= *_i32(a,uint32(s)+uint32(_consts[185]))
ac=b8^e
b9= *_i32(a,uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[180]))
ca= *_i32(a,uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[179]))
cb= *_i32(a,uint32(int32(uint32(ac)>>(uint(G)%32))&c)+uint32(_consts[178]))
cc= *_i32(a,uint32(ac&H<<(uint(I)%32))+uint32(_consts[177]))
bb=b9^ca^cb^cc
bc=ba^bb
cd= *_i32(a,uint32(s)+uint32(_consts[186]))
ad=cd^l
ce= *_i32(a,uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[180]))
cf= *_i32(a,uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[179]))
cg= *_i32(a,uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[178]))
ch= *_i32(a,uint32(ad&H<<(uint(I)%32))+uint32(_consts[177]))
bd=ce^cf^cg^ch
aE=bc^bd
ae=16
af= -16711936
J=8
ci= *_i32(a,uint32(s)+uint32(_consts[187]))
ag=ci^n
cj= *_i32(a,uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[180]))
ck= *_i32(a,uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[179]))
cl= *_i32(a,uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[178]))
cm= *_i32(a,uint32(ag&H<<(uint(I)%32))+uint32(_consts[177]))
be=cj^ck^cl^cm^bb
bf=be^bd
bg=bc^bf
bh=int32(uint32((aE^base.I32_rotr(aE,ae))&af)>>(uint(J)%32))^base.I32_rotr(aE,J)^bg
bi=base.I32_rotl(bf,ae)
bj=bh^bi
o=bj^A
bk=ba^be
bl=16711935
bm=bk<<(uint(J)%32)&af|int32(uint32(bk)>>(uint(J)%32))&bl
bn=bm^bg
p=bn^(bi^B)
*_i32(a,uint32(b)+156)=o<<(uint(h)%32)|int32(uint32(p)>>(uint(i)%32))^f
q=bh^y^bm
*_i32(a,uint32(b)+152)=q<<(uint(h)%32)|int32(uint32(o)>>(uint(i)%32))^e
*_i32(a,uint32(b)+84)=o<<(uint(d)%32)|int32(uint32(p)>>(uint(g)%32))^n
*_i32(a,uint32(b)+80)=q<<(uint(d)%32)|int32(uint32(o)>>(uint(g)%32))^l
*_i32(a,uint32(b)+20)=o<<(uint(j)%32)|int32(uint32(p)>>(uint(k)%32))^n
*_i32(a,uint32(b)+16)=q<<(uint(j)%32)|int32(uint32(o)>>(uint(k)%32))^l
r=z^bj^bn
*_i32(a,uint32(b)+148)=r<<(uint(h)%32)|int32(uint32(q)>>(uint(i)%32))^n
*_i32(a,uint32(b)+144)=p<<(uint(h)%32)|int32(uint32(r)>>(uint(i)%32))^l
*_i32(a,uint32(b)+92)=r<<(uint(d)%32)|int32(uint32(q)>>(uint(g)%32))^f
*_i32(a,uint32(b)+88)=p<<(uint(d)%32)|int32(uint32(r)>>(uint(g)%32))^e
*_i32(a,uint32(b)+28)=r<<(uint(j)%32)|int32(uint32(q)>>(uint(k)%32))^f
*_i32(a,uint32(b)+24)=p<<(uint(j)%32)|int32(uint32(r)>>(uint(k)%32))^e
cn= *_i32(a,uint32(s)+uint32(_consts[188]))
ah=q^cn
co= *_i32(a,uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[177]))
cp= *_i32(a,uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[178]))
cq= *_i32(a,uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[179]))
cr= *_i32(a,uint32(ah&H<<(uint(I)%32))+uint32(_consts[180]))
bo=co^cp^cq^cr
cs= *_i32(a,uint32(s)+uint32(_consts[189]))
ai=r^cs
ct= *_i32(a,uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[177]))
cu= *_i32(a,uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[178]))
cv= *_i32(a,uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[179]))
cw= *_i32(a,uint32(ai&H<<(uint(I)%32))+uint32(_consts[180]))
bp=ct^cu^cv^cw
bq=bo^bp
cx= *_i32(a,uint32(s)+uint32(_consts[190]))
aj=o^cx
cy= *_i32(a,uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[177]))
cz= *_i32(a,uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[178]))
cA= *_i32(a,uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[179]))
cB= *_i32(a,uint32(aj&H<<(uint(I)%32))+uint32(_consts[180]))
br=cy^cz^cA^cB
bs=bq^br
cC= *_i32(a,uint32(s)+uint32(_consts[191]))
ak=p^cC
cD= *_i32(a,uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[177]))
cE= *_i32(a,uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[178]))
cF= *_i32(a,uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[179]))
cG= *_i32(a,uint32(ak&H<<(uint(I)%32))+uint32(_consts[180]))
bt=cD^cE^cF^cG^bp
aF=bt^br
bu=base.I32_rotl(bq^aF,ae)
bv=bs<<(uint(J)%32)&af|int32(uint32(bs)>>(uint(J)%32))&bl^bu
bw=bv^aF
u=bw^l
*_i32(a,uint32(b)+176)=u^(at<<(uint(h)%32)|int32(uint32(z)>>(uint(i)%32)))
al=7
*_i32(a,uint32(b)+112)=u^(y<<(uint(d)%32)|int32(uint32(aR)>>(uint(al)%32)))
*_i32(a,uint32(b)+48)=u^(y<<(uint(j)%32)|int32(uint32(aS)>>(uint(k)%32)))
aG=bo^bt
bx=int32(uint32((aG^base.I32_rotr(aG,ae))&af)>>(uint(J)%32))^base.I32_rotr(aG,J)
v=bv^(bx^f)
*_i32(a,uint32(b)+188)=v^(as<<(uint(h)%32)|int32(uint32(B)>>(uint(i)%32)))
by=bx^bu
w=by^(n^aF)
*_i32(a,uint32(b)+180)=w^(ar<<(uint(h)%32)|int32(uint32(y)>>(uint(i)%32)))
*_i32(a,uint32(b)+124)=v^(z<<(uint(d)%32)|int32(uint32(aK)>>(uint(al)%32)))
*_i32(a,uint32(b)+116)=w^(A<<(uint(d)%32)|int32(uint32(aW)>>(uint(al)%32)))
*_i32(a,uint32(b)+60)=v^(z<<(uint(j)%32)|int32(uint32(aL)>>(uint(k)%32)))
*_i32(a,uint32(b)+52)=w^(A<<(uint(j)%32)|int32(uint32(aX)>>(uint(k)%32)))
x=e^by^bw
*_i32(a,uint32(b)+184)=x^(aq<<(uint(h)%32)|int32(uint32(A)>>(uint(i)%32)))
*_i32(a,uint32(b)+120)=x^(B<<(uint(d)%32)|int32(uint32(aN)>>(uint(al)%32)))
*_i32(a,uint32(b)+56)=x^(B<<(uint(j)%32)|int32(uint32(aO)>>(uint(k)%32)))
*_i32(a,uint32(b)+172)=u<<(uint(h)%32)|int32(uint32(w)>>(uint(i)%32))^q
*_i32(a,uint32(b)+168)=v<<(uint(h)%32)|int32(uint32(u)>>(uint(i)%32))^r
*_i32(a,uint32(b)+100)=u<<(uint(d)%32)|int32(uint32(w)>>(uint(g)%32))^p
*_i32(a,uint32(b)+96)=v<<(uint(d)%32)|int32(uint32(u)>>(uint(g)%32))^o
*_i32(a,uint32(b)+36)=u<<(uint(j)%32)|int32(uint32(w)>>(uint(k)%32))^p
*_i32(a,uint32(b)+32)=v<<(uint(j)%32)|int32(uint32(u)>>(uint(k)%32))^o
*_i32(a,uint32(b)+164)=x<<(uint(h)%32)|int32(uint32(v)>>(uint(i)%32))^p
*_i32(a,uint32(b)+160)=w<<(uint(h)%32)|int32(uint32(x)>>(uint(i)%32))^o
*_i32(a,uint32(b)+108)=x<<(uint(d)%32)|int32(uint32(v)>>(uint(g)%32))^q
*_i32(a,uint32(b)+104)=w<<(uint(d)%32)|int32(uint32(x)>>(uint(g)%32))^r
*_i32(a,uint32(b)+44)=x<<(uint(j)%32)|int32(uint32(v)>>(uint(k)%32))^q
*_i32(a,uint32(b)+40)=w<<(uint(j)%32)|int32(uint32(x)>>(uint(k)%32))^r
if uint32(C)<129{goto a
}
K=31
L=1
*_i32(a,uint32(b)+236)=v<<(uint(K)%32)|int32(uint32(u)>>(uint(L)%32))^q
*_i32(a,uint32(b)+232)=x<<(uint(K)%32)|int32(uint32(v)>>(uint(L)%32))^r
*_i32(a,uint32(b)+228)=w<<(uint(K)%32)|int32(uint32(x)>>(uint(L)%32))^p
*_i32(a,uint32(b)+224)=u<<(uint(K)%32)|int32(uint32(w)>>(uint(L)%32))^o
*_i32(a,uint32(b)+220)=q<<(uint(K)%32)|int32(uint32(o)>>(uint(L)%32))^f
*_i32(a,uint32(b)+216)=r<<(uint(K)%32)|int32(uint32(q)>>(uint(L)%32))^e
*_i32(a,uint32(b)+212)=p<<(uint(K)%32)|int32(uint32(r)>>(uint(L)%32))^n
*_i32(a,uint32(b)+208)=o<<(uint(K)%32)|int32(uint32(p)>>(uint(L)%32))^l
if uint32(C)<193{goto a
}
am=19
an=13
*_i32(a,uint32(b)+268)=f<<(uint(am)%32)|int32(uint32(l)>>(uint(an)%32))^y
*_i32(a,uint32(b)+264)=e<<(uint(am)%32)|int32(uint32(f)>>(uint(an)%32))^z
*_i32(a,uint32(b)+260)=n<<(uint(am)%32)|int32(uint32(e)>>(uint(an)%32))^B
*_i32(a,uint32(b)+256)=l<<(uint(am)%32)|int32(uint32(n)>>(uint(an)%32))^A
ao=31
ap=1
*_i32(a,uint32(b)+252)=v^(aq<<(uint(ao)%32)|int32(uint32(A)>>(uint(ap)%32)))
*_i32(a,uint32(b)+248)=x^(ar<<(uint(ao)%32)|int32(uint32(y)>>(uint(ap)%32)))
*_i32(a,uint32(b)+244)=w^(at<<(uint(ao)%32)|int32(uint32(z)>>(uint(ap)%32)))
*_i32(a,uint32(b)+240)=u^(as<<(uint(ao)%32)|int32(uint32(B)>>(uint(ap)%32)))
a:aH=56
O=l0+aH
cH= *_i32(a,uint32(l0)+8)
cI= *_i32(a,uint32(l0)+4)
aI=0
*_i64(a,uint32(O))=aI
*_i64(a,uint32(O)+8)=aI
*_i32(a,uint32(O)+44)=b
*_i32(a,uint32(O)+40)=12647
*_i64(a,uint32(O)+32)=aI
cJ=(cI-1)&7|(cH<<2+aH)&aH
*_u8(a,uint32(O))=uint8(cJ)
*_i32(a,uint32(l0)+104)=0
cK=int32(*_u8(a,uint32(l0)))
cL=cK|2
*_u8(a,uint32(l0))=uint8(cL)
return 1
d:e=aw
aC=0
f=ax
aD=aJ
goto c
}
func Fn20349(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,aG,bw,bx,N,aH,P,aI,ap,by,D,y,O,s,bz int32
var Q,R,t,bA,S,bB,T,bC,U,bD,aJ,bE,aK,aL,aq,bF int32
var z,bG,V,bH,bI,bJ,bK,aM,aN,bL,aO,aP,ar,bM,A,bN int32
var W,bO,bP,bQ,bR,aQ,aR,aS,bS,aT,aU,as,bT,B,bU,X int32
var bV,bW,bX,bY,aV,at,aW,aX,aY,au,aZ,a0,av,aw,bZ,ax int32
var a1,a2,Y,a3,ay,a4,az,a5,a6,Z,aA,e,aB,f,aC,g int32
var d,h,i,j,k,l,n,b0,aa,E,c,b1,F,b2,G,b3 int32
var H,I,b4,a7,b5,ab,b6,b7,b8,b9,a8,a9,ca,ac,cb,cc int32
var cd,ce,ba,aD,ad,ae,J,cf,af,cg,ch,ci,cj,bb,bc,bd int32
var be,bf,bg,o,bh,bi,bj,bk,p,q,r,ck,ag,cl,cm,cn int32
var co,bl,cp,ah,cq,cr,cs,ct,bm,bn,cu,ai,cv,cw,cx,cy int32
var bo,bp,cz,aj,cA,cB,cC,cD,bq,aE,br,bs,bt,u,ak,aF int32
var bu,v,bv,w,x,K,L,al,am,an,ao,cE,cF,cG int32
_=bZ
C=l2<<3
b=l0+648
aG=0
bw=base.I32_div_s(C+256,int32(32))
if l1==aG{goto a
}
if b==0{goto a
}
if C==128{goto b
}
if C==256{goto b
}
if C!=192{goto a
}
b: *_i32(a,uint32(b)+272)=bw
bx=int32(*_u8(a,uint32(l1)+13))
N=16
aH=int32(*_u8(a,uint32(l1)+12))
P=24
aI=bx<<(uint(N)%32)|aH<<(uint(P)%32)
ap=int32(*_u8(a,uint32(l1)+15))
by=int32(*_u8(a,uint32(l1)+14))
D=8
y=aI|(ap|by<<(uint(D)%32))
O=2
s=int32(uint32(C-128)>>(uint(O)%32))
bz= *_i32(a,uint32(s)+uint32(_consts[176]))
Q=y^bz
R=14
t=1020
bA= *_i32(a,uint32(int32(uint32(Q)>>(uint(R)%32))&t)+uint32(_consts[177]))
S=22
bB= *_i32(a,uint32(int32(uint32(Q)>>(uint(S)%32))&t)+uint32(_consts[178]))
T=6
bC= *_i32(a,uint32(int32(uint32(Q)>>(uint(T)%32))&t)+uint32(_consts[179]))
U=255
bD= *_i32(a,uint32(Q&U<<(uint(O)%32))+uint32(_consts[180]))
aJ=bA^bB^bC^bD
bE=int32(*_u8(a,uint32(l1)+9))
aK=int32(*_u8(a,uint32(l1)+8))
aL=bE<<(uint(N)%32)|aK<<(uint(P)%32)
aq=int32(*_u8(a,uint32(l1)+11))
bF=int32(*_u8(a,uint32(l1)+10))
z=aL|(aq|bF<<(uint(D)%32))
bG= *_i32(a,uint32(s)+uint32(_consts[181]))
V=z^bG
bH= *_i32(a,uint32(int32(uint32(V)>>(uint(R)%32))&t)+uint32(_consts[177]))
bI= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&t)+uint32(_consts[178]))
bJ= *_i32(a,uint32(int32(uint32(V)>>(uint(T)%32))&t)+uint32(_consts[179]))
bK= *_i32(a,uint32(V&U<<(uint(O)%32))+uint32(_consts[180]))
aM=bH^bI^bJ^bK
aN=aJ^aM
bL=int32(*_u8(a,uint32(l1)+1))
aO=int32(*_u8(a,uint32(l1)))
aP=bL<<(uint(N)%32)|aO<<(uint(P)%32)
ar=int32(*_u8(a,uint32(l1)+3))
bM=int32(*_u8(a,uint32(l1)+2))
A=aP|(ar|bM<<(uint(D)%32))
bN= *_i32(a,uint32(s)+uint32(_consts[182]))
W=A^bN
bO= *_i32(a,uint32(int32(uint32(W)>>(uint(R)%32))&t)+uint32(_consts[177]))
bP= *_i32(a,uint32(int32(uint32(W)>>(uint(S)%32))&t)+uint32(_consts[178]))
bQ= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&t)+uint32(_consts[179]))
bR= *_i32(a,uint32(W&U<<(uint(O)%32))+uint32(_consts[180]))
aQ=bO^bP^bQ^bR
aR=aN^aQ
aS= -16711936
bS=int32(*_u8(a,uint32(l1)+5))
aT=int32(*_u8(a,uint32(l1)+4))
aU=bS<<(uint(N)%32)|aT<<(uint(P)%32)
as=int32(*_u8(a,uint32(l1)+7))
bT=int32(*_u8(a,uint32(l1)+6))
B=aU|(as|bT<<(uint(D)%32))
bU= *_i32(a,uint32(s)+uint32(_consts[183]))
X=B^bU
bV= *_i32(a,uint32(int32(uint32(X)>>(uint(R)%32))&t)+uint32(_consts[177]))
bW= *_i32(a,uint32(int32(uint32(X)>>(uint(S)%32))&t)+uint32(_consts[178]))
bX= *_i32(a,uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[179]))
bY= *_i32(a,uint32(X&U<<(uint(O)%32))+uint32(_consts[180]))
aV=bV^bW^bX^bY^aM
at=aV^aQ
aW=base.I32_rotl(aN^at,N)
aX=aR<<(uint(D)%32)&aS|int32(uint32(aR)>>(uint(D)%32))&16711935^aW
aY=aX^at
au=aV^aJ
aZ=int32(uint32((au^base.I32_rotr(au,N))&aS)>>(uint(D)%32))^base.I32_rotr(au,D)
a0=aW^aZ
av=aY^a0
aw=aX^aZ
bZ=base.B2i32(uint32(C)<129)
if uint32(C)<129{goto d
}
ax= *_i32(a,uint32(l1)+20)
a1=16
a2= -16711936
Y=8
a3=int32(uint32((ax^base.I32_rotr(ax,a1))&a2)>>(uint(Y)%32))^base.I32_rotr(ax,Y)
ay= *_i32(a,uint32(l1)+16)
a4=int32(uint32((ay^base.I32_rotr(ay,a1))&a2)>>(uint(Y)%32))^base.I32_rotr(ay,Y)
if uint32(C)<193{e=av
aB=a4
f=aw
aC=a3
goto c
}
az= *_i32(a,uint32(l1)+28)
a5=16
a6= -16711936
Z=8
aA= *_i32(a,uint32(l1)+24)
e=int32(uint32((aA^base.I32_rotr(aA,a5))&a6)>>(uint(Z)%32))^base.I32_rotr(aA,Z)^av
aB=a4
f=int32(uint32((az^base.I32_rotr(az,a5))&a6)>>(uint(Z)%32))^base.I32_rotr(az,Z)^aw
aC=a3
c:g=31
d=1
*_i32(a,uint32(b)+200)=e<<(uint(g)%32)|int32(uint32(f)>>(uint(d)%32))^z
h=29
i=3
*_i32(a,uint32(b)+132)=e<<(uint(h)%32)|int32(uint32(f)>>(uint(i)%32))^B
*_i32(a,uint32(b)+76)=e<<(uint(d)%32)|int32(uint32(f)>>(uint(g)%32))^y
j=13
k=19
*_i32(a,uint32(b)+12)=e<<(uint(j)%32)|int32(uint32(f)>>(uint(k)%32))^y
l=aB^aY
*_i32(a,uint32(b)+204)=f<<(uint(g)%32)|int32(uint32(l)>>(uint(d)%32))^y
*_i32(a,uint32(b)+136)=f<<(uint(h)%32)|int32(uint32(l)>>(uint(i)%32))^z
*_i32(a,uint32(b)+64)=f<<(uint(d)%32)|int32(uint32(l)>>(uint(g)%32))^A
*_i32(a,uint32(b))=f<<(uint(j)%32)|int32(uint32(l)>>(uint(k)%32))^A
n=aC^at^a0
*_i32(a,uint32(b)+196)=n<<(uint(g)%32)|int32(uint32(e)>>(uint(d)%32))^B
*_i32(a,uint32(b)+192)=l<<(uint(g)%32)|int32(uint32(n)>>(uint(d)%32))^A
*_i32(a,uint32(b)+140)=l<<(uint(h)%32)|int32(uint32(n)>>(uint(i)%32))^y
*_i32(a,uint32(b)+128)=n<<(uint(h)%32)|int32(uint32(e)>>(uint(i)%32))^A
*_i32(a,uint32(b)+72)=n<<(uint(d)%32)|int32(uint32(e)>>(uint(g)%32))^z
*_i32(a,uint32(b)+68)=l<<(uint(d)%32)|int32(uint32(n)>>(uint(g)%32))^B
*_i32(a,uint32(b)+8)=n<<(uint(j)%32)|int32(uint32(e)>>(uint(k)%32))^z
*_i32(a,uint32(b)+4)=l<<(uint(j)%32)|int32(uint32(n)>>(uint(k)%32))^B
b0= *_i32(a,uint32(s)+uint32(_consts[184]))
aa=b0^f
E=14
c=1020
b1= *_i32(a,uint32(int32(uint32(aa)>>(uint(E)%32))&c)+uint32(_consts[180]))
F=22
b2= *_i32(a,uint32(int32(uint32(aa)>>(uint(F)%32))&c)+uint32(_consts[179]))
G=6
b3= *_i32(a,uint32(int32(uint32(aa)>>(uint(G)%32))&c)+uint32(_consts[178]))
H=255
I=2
b4= *_i32(a,uint32(aa&H<<(uint(I)%32))+uint32(_consts[177]))
a7=b1^b2^b3^b4
b5= *_i32(a,uint32(s)+uint32(_consts[185]))
ab=b5^e
b6= *_i32(a,uint32(int32(uint32(ab)>>(uint(E)%32))&c)+uint32(_consts[180]))
b7= *_i32(a,uint32(int32(uint32(ab)>>(uint(F)%32))&c)+uint32(_consts[179]))
b8= *_i32(a,uint32(int32(uint32(ab)>>(uint(G)%32))&c)+uint32(_consts[178]))
b9= *_i32(a,uint32(ab&H<<(uint(I)%32))+uint32(_consts[177]))
a8=b6^b7^b8^b9
a9=a7^a8
ca= *_i32(a,uint32(s)+uint32(_consts[186]))
ac=ca^l
cb= *_i32(a,uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[180]))
cc= *_i32(a,uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[179]))
cd= *_i32(a,uint32(int32(uint32(ac)>>(uint(G)%32))&c)+uint32(_consts[178]))
ce= *_i32(a,uint32(ac&H<<(uint(I)%32))+uint32(_consts[177]))
ba=cb^cc^cd^ce
aD=a9^ba
ad=16
ae= -16711936
J=8
cf= *_i32(a,uint32(s)+uint32(_consts[187]))
af=cf^n
cg= *_i32(a,uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[180]))
ch= *_i32(a,uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[179]))
ci= *_i32(a,uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[178]))
cj= *_i32(a,uint32(af&H<<(uint(I)%32))+uint32(_consts[177]))
bb=cg^ch^ci^cj^a8
bc=bb^ba
bd=a9^bc
be=int32(uint32((aD^base.I32_rotr(aD,ad))&ae)>>(uint(J)%32))^base.I32_rotr(aD,J)^bd
bf=base.I32_rotl(bc,ad)
bg=be^bf
o=bg^A
bh=a7^bb
bi=16711935
bj=bh<<(uint(J)%32)&ae|int32(uint32(bh)>>(uint(J)%32))&bi
bk=bj^bd
p=bk^(bf^B)
*_i32(a,uint32(b)+156)=o<<(uint(h)%32)|int32(uint32(p)>>(uint(i)%32))^f
q=be^y^bj
*_i32(a,uint32(b)+152)=q<<(uint(h)%32)|int32(uint32(o)>>(uint(i)%32))^e
*_i32(a,uint32(b)+84)=o<<(uint(d)%32)|int32(uint32(p)>>(uint(g)%32))^n
*_i32(a,uint32(b)+80)=q<<(uint(d)%32)|int32(uint32(o)>>(uint(g)%32))^l
*_i32(a,uint32(b)+20)=o<<(uint(j)%32)|int32(uint32(p)>>(uint(k)%32))^n
*_i32(a,uint32(b)+16)=q<<(uint(j)%32)|int32(uint32(o)>>(uint(k)%32))^l
r=z^bg^bk
*_i32(a,uint32(b)+148)=r<<(uint(h)%32)|int32(uint32(q)>>(uint(i)%32))^n
*_i32(a,uint32(b)+144)=p<<(uint(h)%32)|int32(uint32(r)>>(uint(i)%32))^l
*_i32(a,uint32(b)+92)=r<<(uint(d)%32)|int32(uint32(q)>>(uint(g)%32))^f
*_i32(a,uint32(b)+88)=p<<(uint(d)%32)|int32(uint32(r)>>(uint(g)%32))^e
*_i32(a,uint32(b)+28)=r<<(uint(j)%32)|int32(uint32(q)>>(uint(k)%32))^f
*_i32(a,uint32(b)+24)=p<<(uint(j)%32)|int32(uint32(r)>>(uint(k)%32))^e
ck= *_i32(a,uint32(s)+uint32(_consts[188]))
ag=q^ck
cl= *_i32(a,uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[177]))
cm= *_i32(a,uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[178]))
cn= *_i32(a,uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[179]))
co= *_i32(a,uint32(ag&H<<(uint(I)%32))+uint32(_consts[180]))
bl=cl^cm^cn^co
cp= *_i32(a,uint32(s)+uint32(_consts[189]))
ah=r^cp
cq= *_i32(a,uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[177]))
cr= *_i32(a,uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[178]))
cs= *_i32(a,uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[179]))
ct= *_i32(a,uint32(ah&H<<(uint(I)%32))+uint32(_consts[180]))
bm=cq^cr^cs^ct
bn=bl^bm
cu= *_i32(a,uint32(s)+uint32(_consts[190]))
ai=o^cu
cv= *_i32(a,uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[177]))
cw= *_i32(a,uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[178]))
cx= *_i32(a,uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[179]))
cy= *_i32(a,uint32(ai&H<<(uint(I)%32))+uint32(_consts[180]))
bo=cv^cw^cx^cy
bp=bn^bo
cz= *_i32(a,uint32(s)+uint32(_consts[191]))
aj=p^cz
cA= *_i32(a,uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[177]))
cB= *_i32(a,uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[178]))
cC= *_i32(a,uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[179]))
cD= *_i32(a,uint32(aj&H<<(uint(I)%32))+uint32(_consts[180]))
bq=cA^cB^cC^cD^bm
aE=bq^bo
br=base.I32_rotl(bn^aE,ad)
bs=bp<<(uint(J)%32)&ae|int32(uint32(bp)>>(uint(J)%32))&bi^br
bt=bs^aE
u=bt^l
*_i32(a,uint32(b)+176)=u^(as<<(uint(h)%32)|int32(uint32(z)>>(uint(i)%32)))
ak=7
*_i32(a,uint32(b)+112)=u^(y<<(uint(d)%32)|int32(uint32(aO)>>(uint(ak)%32)))
*_i32(a,uint32(b)+48)=u^(y<<(uint(j)%32)|int32(uint32(aP)>>(uint(k)%32)))
aF=bl^bq
bu=int32(uint32((aF^base.I32_rotr(aF,ad))&ae)>>(uint(J)%32))^base.I32_rotr(aF,J)
v=bs^(bu^f)
*_i32(a,uint32(b)+188)=v^(ar<<(uint(h)%32)|int32(uint32(B)>>(uint(i)%32)))
bv=bu^br
w=bv^(n^aE)
*_i32(a,uint32(b)+180)=w^(aq<<(uint(h)%32)|int32(uint32(y)>>(uint(i)%32)))
*_i32(a,uint32(b)+124)=v^(z<<(uint(d)%32)|int32(uint32(aH)>>(uint(ak)%32)))
*_i32(a,uint32(b)+116)=w^(A<<(uint(d)%32)|int32(uint32(aT)>>(uint(ak)%32)))
*_i32(a,uint32(b)+60)=v^(z<<(uint(j)%32)|int32(uint32(aI)>>(uint(k)%32)))
*_i32(a,uint32(b)+52)=w^(A<<(uint(j)%32)|int32(uint32(aU)>>(uint(k)%32)))
x=e^bv^bt
*_i32(a,uint32(b)+184)=x^(ap<<(uint(h)%32)|int32(uint32(A)>>(uint(i)%32)))
*_i32(a,uint32(b)+120)=x^(B<<(uint(d)%32)|int32(uint32(aK)>>(uint(ak)%32)))
*_i32(a,uint32(b)+56)=x^(B<<(uint(j)%32)|int32(uint32(aL)>>(uint(k)%32)))
*_i32(a,uint32(b)+172)=u<<(uint(h)%32)|int32(uint32(w)>>(uint(i)%32))^q
*_i32(a,uint32(b)+168)=v<<(uint(h)%32)|int32(uint32(u)>>(uint(i)%32))^r
*_i32(a,uint32(b)+100)=u<<(uint(d)%32)|int32(uint32(w)>>(uint(g)%32))^p
*_i32(a,uint32(b)+96)=v<<(uint(d)%32)|int32(uint32(u)>>(uint(g)%32))^o
*_i32(a,uint32(b)+36)=u<<(uint(j)%32)|int32(uint32(w)>>(uint(k)%32))^p
*_i32(a,uint32(b)+32)=v<<(uint(j)%32)|int32(uint32(u)>>(uint(k)%32))^o
*_i32(a,uint32(b)+164)=x<<(uint(h)%32)|int32(uint32(v)>>(uint(i)%32))^p
*_i32(a,uint32(b)+160)=w<<(uint(h)%32)|int32(uint32(x)>>(uint(i)%32))^o
*_i32(a,uint32(b)+108)=x<<(uint(d)%32)|int32(uint32(v)>>(uint(g)%32))^q
*_i32(a,uint32(b)+104)=w<<(uint(d)%32)|int32(uint32(x)>>(uint(g)%32))^r
*_i32(a,uint32(b)+44)=x<<(uint(j)%32)|int32(uint32(v)>>(uint(k)%32))^q
*_i32(a,uint32(b)+40)=w<<(uint(j)%32)|int32(uint32(x)>>(uint(k)%32))^r
if uint32(C)<129{goto a
}
K=31
L=1
*_i32(a,uint32(b)+236)=v<<(uint(K)%32)|int32(uint32(u)>>(uint(L)%32))^q
*_i32(a,uint32(b)+232)=x<<(uint(K)%32)|int32(uint32(v)>>(uint(L)%32))^r
*_i32(a,uint32(b)+228)=w<<(uint(K)%32)|int32(uint32(x)>>(uint(L)%32))^p
*_i32(a,uint32(b)+224)=u<<(uint(K)%32)|int32(uint32(w)>>(uint(L)%32))^o
*_i32(a,uint32(b)+220)=q<<(uint(K)%32)|int32(uint32(o)>>(uint(L)%32))^f
*_i32(a,uint32(b)+216)=r<<(uint(K)%32)|int32(uint32(q)>>(uint(L)%32))^e
*_i32(a,uint32(b)+212)=p<<(uint(K)%32)|int32(uint32(r)>>(uint(L)%32))^n
*_i32(a,uint32(b)+208)=o<<(uint(K)%32)|int32(uint32(p)>>(uint(L)%32))^l
if uint32(C)<193{goto a
}
al=19
am=13
*_i32(a,uint32(b)+268)=f<<(uint(al)%32)|int32(uint32(l)>>(uint(am)%32))^y
*_i32(a,uint32(b)+264)=e<<(uint(al)%32)|int32(uint32(f)>>(uint(am)%32))^z
*_i32(a,uint32(b)+260)=n<<(uint(al)%32)|int32(uint32(e)>>(uint(am)%32))^B
*_i32(a,uint32(b)+256)=l<<(uint(al)%32)|int32(uint32(n)>>(uint(am)%32))^A
an=31
ao=1
*_i32(a,uint32(b)+252)=v^(ap<<(uint(an)%32)|int32(uint32(A)>>(uint(ao)%32)))
*_i32(a,uint32(b)+248)=x^(aq<<(uint(an)%32)|int32(uint32(y)>>(uint(ao)%32)))
*_i32(a,uint32(b)+244)=w^(as<<(uint(an)%32)|int32(uint32(z)>>(uint(ao)%32)))
*_i32(a,uint32(b)+240)=u^(ar<<(uint(an)%32)|int32(uint32(B)>>(uint(ao)%32)))
a:Fn20175(m,l0+208,b,12647)
a=m.M
cE=m.ExcPending
if cE!=0{goto e
}
*_i32(a,uint32(l0)+640)=0
cF=int32(*_u8(a,uint32(l0)+52))
cG=cF|4
*_u8(a,uint32(l0)+52)=uint8(cG)
return 1
d:e=av
aB=0
f=aw
aC=aG
goto c
e:return 0
}
func Fn20447(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,w,k,l,e,x,y,z,g,i,n,A,J,K,o,P int32
var p,c,b,Q,f,R,d,S,T,B,q,r,j,L,U,s int32
var V,W,X,Y,C,t,Z,u,aa,ab,ac,ad,D,E,ae,v int32
var af,ag,ah,ai,F,N,O,G,h,aj,ak,al,am,an int32
var H int64
I=l0+112
w= *_i32(a,uint32(l1)+12)
k=16
l= -16711936
e=8
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(l1))
g=0
i=int32(uint32((w^base.I32_rotr(w,k))&l)>>(uint(e)%32))^base.I32_rotr(w,e)^ -1301273892
n=int32(uint32((x^base.I32_rotr(x,k))&l)>>(uint(e)%32))^base.I32_rotr(x,e)^1736282519
A=int32(uint32((y^base.I32_rotr(y,k))&l)>>(uint(e)%32))^base.I32_rotr(y,e)^1453994832
J=int32(uint32((z^base.I32_rotr(z,k))&l)>>(uint(e)%32))^base.I32_rotr(z,e)^ -1548633402
K= -4
for{o=g+I
P= *_i32(a,uint32(g)+uint32(_consts[192]))
p=i^P^n^A
c=16
b=255
Q=int32(*_u8(a,uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[193])))
f=24
R=int32(*_u8(a,uint32(int32(uint32(p)>>(uint(f)%32)))+uint32(_consts[193])))
d=8
S=int32(*_u8(a,uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[193])))
T=int32(*_u8(a,uint32(p&b)+uint32(_consts[193])))
B=Q<<(uint(c)%32)|R<<(uint(f)%32)|S<<(uint(d)%32)|T
q=13
r=23
j=J^base.I32_rotl(B,q)^base.I32_rotl(B,r)^B
*_i32(a,uint32(o))=j
L=4
U= *_i32(a,uint32(g)+uint32(_consts[194]))
s=i^U^n^j
V=int32(*_u8(a,uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[193])))
W=int32(*_u8(a,uint32(int32(uint32(s)>>(uint(f)%32)))+uint32(_consts[193])))
X=int32(*_u8(a,uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[193])))
Y=int32(*_u8(a,uint32(s&b)+uint32(_consts[193])))
C=V<<(uint(c)%32)|W<<(uint(f)%32)|X<<(uint(d)%32)|Y
t=base.I32_rotl(C,q)^base.I32_rotl(C,r)^A^C
*_i32(a,uint32(o+L))=t
Z= *_i32(a,uint32(g)+uint32(_consts[195]))
u=i^Z^j^t
aa=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[193])))
ab=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[193])))
ac=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[193])))
ad=int32(*_u8(a,uint32(u&b)+uint32(_consts[193])))
D=aa<<(uint(c)%32)|ab<<(uint(f)%32)|ac<<(uint(d)%32)|ad
E=base.I32_rotl(D,q)^base.I32_rotl(D,r)^n^D
*_i32(a,uint32(o+d))=E
ae= *_i32(a,uint32(g)+uint32(_consts[196]))
v=j^ae^t^E
af=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[193])))
ag=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(f)%32)))+uint32(_consts[193])))
ah=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[193])))
ai=int32(*_u8(a,uint32(v&b)+uint32(_consts[193])))
F=af<<(uint(c)%32)|ag<<(uint(f)%32)|ah<<(uint(d)%32)|ai
N=base.I32_rotl(F,q)^base.I32_rotl(F,r)^i^F
*_i32(a,uint32(o+12))=N
O=K+L
if uint32(O)<28{g=g+c
i=N
n=E
A=t
J=j
K=O
continue
}
break
break
}
G=56
h=l0+G
aj= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+4)
H=0
*_i64(a,uint32(h))=H
*_i64(a,uint32(h)+8)=H
*_i32(a,uint32(h)+44)=I
*_i32(a,uint32(h)+40)=12783
*_i64(a,uint32(h)+32)=H
al=(ak-1)&7|(aj<<2+G)&G
*_u8(a,uint32(h))=uint8(al)
*_i32(a,uint32(l0)+104)=0
am=int32(*_u8(a,uint32(l0)))
an=am|2
*_u8(a,uint32(l0))=uint8(an)
return 1
}
func Fn20560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,b int32
*_i32(a,uint32(l1)+20)= -1
*_i32(a,uint32(l1))=6
*_i64(a,uint32(l1)+8)= -4294967284
*_i32(a,uint32(l1)+204)=l3
*_i32(a,uint32(l1)+4)=int32(uint32(l2)>>3)
c=int32(*_u8(a,uint32(l1)+52))
d=c|2
*_u8(a,uint32(l1)+52)=uint8(d)
if l0==0{b=0
}else{e= *_i32(a,uint32(l0)+4)
b=e
}
*_i32(a,uint32(l1)+200)=b
return
}
func Fn20592(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=16842816
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+44)=b
*_i64(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+60)=0
return
}
func Fn20609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,e,f,g,h,a,b int32
if l3!=0{goto b
}
a=1
c:if l2==0{b=a
goto a
}
if a==0{b=a
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=l3
b=1
a:return b
b:d=Fn20607(m,l0)
c=m.M
e=m.ExcPending
if e!=0{goto d
}
if d==0{b=0
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
g=Fn17997(m,f,l1,l3)
c=m.M
h=m.ExcPending
if h==0{a=base.B2i32(g!=0)
goto c
}
d:return 0
}
func Fn20788(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,751)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=6
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=28
*(*int32)(unsafe.Add(b,uint32(a)+368))=144
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20800(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,753)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=6
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=32
*(*int32)(unsafe.Add(b,uint32(a)+368))=136
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20804(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,755)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=6
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=48
*(*int32)(unsafe.Add(b,uint32(a)+368))=104
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20808(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,757)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=6
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=64
*(*int32)(unsafe.Add(b,uint32(a)+368))=72
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20812(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,759)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=1
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=28
*(*int32)(unsafe.Add(b,uint32(a)+368))=144
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20815(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,761)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=1
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=32
*(*int32)(unsafe.Add(b,uint32(a)+368))=136
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20818(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,763)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=1
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=48
*(*int32)(unsafe.Add(b,uint32(a)+368))=104
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20821(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,765)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=1
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+372))=64
*(*int32)(unsafe.Add(b,uint32(a)+368))=72
g= *(*int32)(unsafe.Add(b,_consts[197]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[198]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
_,_,_=d,e,i
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,c,int32(112))
d=Fn20708(m,b,l2,22)
a=m.M
e=Fn20708(m,b,l3,l4)
a=m.M
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+144)
h= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+108)=h
i=Fn20710(m,l5,b)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
return 1
}
func Fn20907(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+8)
Fn17981(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn17981(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
Fn17981(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn20904(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9126479,1779)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn21052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=1
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
d=Fn21053(m,l0,l1,l2,a+12,a+8,l3,l4)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn21055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,d,a,e,f int32
c=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
e=Fn21053(m,l0,l1,l2,a+12,a+8,l3,l4)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return e
}
func Fn21472(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l1==b{c=b
goto a
}
if l0==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=d+1
if base.B2i32(0<d)==0{c=b
goto a
}
e= *_i32(a,uint32(l0)+4)
Fn18147(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+4)=l1
g=Fn21473(m,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
a:return c
b:return 0
}
func Fn21489(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b= *_i32(a,uint32(l0)+4)
Fn17726(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn17726(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
Fn17981(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+28)
Fn18831(m,h,i,9129421,192)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9129421,194)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
}
func Fn21509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b))
c= *_i32(a,uint32(h)+56)
if c!=0{goto b
}
d=1
c:l=m.G0
m.G0=l+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(b)+4)
j=m.T0[c].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
k=m.ExcPending
if k==0{d=j
goto c
}
return 0
}
func Fn21718(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l1)+24)
if c!=0{*_i32(a,uint32(l0)+8)=4096
*_i32(a,uint32(l0)+4)=l1
return 1
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9126335,83,8499445)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,128,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn21720(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l1)+24)
if!(uint32(c)<=1){*_i32(a,uint32(l0)+8)=8192
*_i32(a,uint32(l0)+4)=l1
return 1
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9126335,95,8499494)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,128,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn22009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,c,a,e,f,g,h int32
if l0==0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=d
c:a=Fn18827(m,112,9122042,282)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto d
}
e:return 0
b:c=0
goto c
a:return 0
d: *(*int32)(unsafe.Add(b,uint32(a)+4))=c
f=Fn22010(m,a,l2)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto f
}
Fn18829(m,a,9122042,285)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
f:return a
}
func Fn22061(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e,f int32
a=Fn18827(m,16,9120084,65)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:Fn18829(m,a,9120084,67)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
d: *(*int32)(unsafe.Add(b,uint32(a)))=l0
return a
a:return 0
c:c=Fn22057(m)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
if c!=0{goto d
}
goto b
goto b
}
func Fn22083(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18694(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn20067(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+20)
Fn18831(m,e,f,9119998,103)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9119998,104)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn22095(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn20067(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+20)
Fn18832(m,l0+32,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+24)
Fn18832(m,l0+704,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9119955,155)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn22148(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0)+140)
Fn18832(m,b+28,32)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18832(m,b+60,16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,b+76,16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18832(m,b+96,48)
a=m.M
g=m.ExcPending
if g==0{c=0
*_i32(a,uint32(b)+92)=c
*_i32(a,uint32(l0)+136)=c
return 1
}
a:return 0
}
func Fn22156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0))
if b==0{goto a
}
d= *_i32(a,uint32(b))
if d==1{goto a
}
c=0
b:return c
a:e=Fn22131(m,l0,l1,l2,l3,l4,l5)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g= *_i32(a,uint32(l0))
if g==0{}
d:c=e
goto b
c:return 0
goto d
}
func Fn22166(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+140)
if b==0{goto b
}
c= *_i32(a,uint32(b)+8)
Fn17985(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn20067(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18836(m,b,352,9129296,478)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:Fn22139(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn22187(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+140)
if b==0{goto b
}
c= *_i32(a,uint32(b))
Fn18459(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn20067(m,b+4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18836(m,b,144,9133386,370)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:Fn22139(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn22190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,c,f,g,d,h,i,e int32
a=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+140))
f=Fn22183(m,c,a,l1,l2,l3,l4,a,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto b
}
e=a
c:return e
a:return 0
b:if l2|l4==0{goto d
}
d=0
h=Fn22183(m,c,1,l1,l2,l3,l4,d,d)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
e=h
goto c
d:return 1
}
func Fn22206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,f,g,h,i,c,d,j,e int32
b=1
f= *_i32(a,uint32(l0)+4)
if f!=b{goto b
}
e=b
c:return e
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132964,140,9072103)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
if i==2{goto d
}
c=193
e:d=0
Fn17930(m,57,c,d,d)
a=m.M
j=m.ExcPending
if j==0{e=0
goto c
}
a:return 0
d:c=192
goto e
}
func Fn22212(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+20)
Fn18829(m,b,9129765,78)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+24)
Fn18829(m,d,9129765,79)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+40)
Fn19031(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9129765,81)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn22213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,e,f,g,d,b int32
c=0
e=Fn22214(m,l0,l5)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e==0{b=c
}else{g= *_i32(a,uint32(l0)+12)
if uint32(g)<uint32(l1){b=c
}else{*_i32(a,uint32(l0)+44)=221953166
*_i32(a,uint32(l0)+32)=0
d=1
*_i32(a,uint32(l0)+8)=d
b=d
}
}
return b
}
func Fn22410(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,596,9130069,99)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+312))=1457
*(*int32)(unsafe.Add(b,uint32(a)+304))=1
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
d=a
}else{d=0
}
return d
}
func Fn22427(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,596,9130069,99)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+312))=1458
*(*int32)(unsafe.Add(b,uint32(a)+304))=1
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
d=a
}else{d=0
}
return d
}
func Fn22428(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,596,9130069,99)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+312))=1459
*(*int32)(unsafe.Add(b,uint32(a)+304))=1
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
d=a
}else{d=0
}
return d
}
func Fn22697(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,392,9135405,284)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24534988
*(*int32)(unsafe.Add(b,uint32(a)+56))=1
*(*int32)(unsafe.Add(b,uint32(a)+64))=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+384))=128
c=a
}else{c=0
}
return c
}
func Fn22706(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135405,286)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24534976
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+384))=128
d=a
}else{d=0
}
return d
}
func Fn22707(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135405,288)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24534976
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=5
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+384))=40
d=a
}else{d=0
}
return d
}
func Fn22709(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135405,290)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24534976
*(*int32)(unsafe.Add(b,uint32(a)+56))=2
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+384))=64
d=a
}else{d=0
}
return d
}
func Fn22711(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135405,293)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24535000
*(*int32)(unsafe.Add(b,uint32(a)+56))=4
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+384))=128
d=a
}else{d=0
}
return d
}
func Fn22712(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18827(m,392,9135405,295)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24535012
*(*int32)(unsafe.Add(b,uint32(a)+56))=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=8
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
c=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32|c
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+384))=128
d=a
}else{d=0
}
return d
}
func Fn22778(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
var e,f,g,h int64
b=Fn18826(m,32,9120403,56)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{e= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=e
f= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=f
g= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=g
h= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=h
c=b
}else{c=0
}
return c
}
func Fn22832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=l0+208
c=int32(*_u8(a,uint32(l0)+52))
if c&1!=0{goto b
}
f=Fn20177(m,b,l1,l3,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{return 0
}
c:return 1
b:d=Fn20176(m,b,l1,l3,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto c
}
return 0
a:return 0
}
func Fn22864(m*base.Module,l0 int32)int64{a:=m.M
var L,ai,h,j,q,N,r,s,t,O,k,P,Q,u,v,w int32
var R,S,b,T,l,d,e,U,aj,x,y,f,g,n,ak,z int32
var c,o,al,V,A,B,C,W,X,Y,i,D,am,an,Z,aa int32
var p,E,F,G,ao,ap,ab int32
var H,I,ac,J,ad,K,ae,af,ag,ah,aq int64
L=0
H=0
ai=m.G0
h=ai-16
m.G0=h
*_i64(a,uint32(h)+8)=H
j= *_i32(a,uint32(l0)+8)
q=h+8
N= *_i32(a,uint32(l0)+12)
r=int32(*_u8(a,uint32(l0)+18))
s=1
if r==s{goto i
}
t=3-r
O=N& -2
if O<=t{v=t
w=L
goto c
}
k=t
j:P=int32(*_u8(a,uint32(j+k)))
Q=base.B2i32(P!=0)
if P!=0{v=k
w=Q
goto c
}
u=k+2
if u<O{k=u
goto j
}
v=u
w=Q
c:R=1
S=v^R
b=2
T=w
l=j+r&R
k:d=j+S
if uint32(d)<=uint32(l){f=l
g=s
goto d
}
e=l
l:U=int32(*_u8(a,uint32(e)))
aj=int32(*_u8(a,uint32(U)+uint32(_consts[199])))
if aj&1!=0{goto m
}
switch U-43{case 0:goto n
default:y=e
case 2:goto o
}
e:f=y
g=s
d:if uint32(d)<=uint32(f){c=f
goto f
}
n=f
p:ak=int32(*_u8(a,uint32(n)))
if ak!=48{c=n
goto f
}
z=n+b
if uint32(z)<uint32(d){n=z
goto p
}
c=z
f:if uint32(d)<=uint32(c){goto q
}
o=0
I=H
r:al=int32(*_i8(a,uint32(o+c)))
V=al-48
if 9<uint32(V){B=o
J=I
C=T
goto s
}
ac=base.I64_extend_i32_u(V)+I*10
A=o+b
if uint32(c+A)<uint32(d){o=A
I=ac
goto r
}
B=A
J=ac
C=1
s:if 0<=J{W=C
X=B
K=J
goto g
}
if g!=0{goto t
}
ad=int64(-9223372036854775807-1)
u:Y=C
i=B
af=ad
v: *_i64(a,uint32(q))=af
if i!=0{goto h
}
if f!=c{goto h
}
a:aa=b*19
if uint32(i)<uint32(aa){goto b
}
if uint32(aa)<uint32(i){goto w
}
p=0
E=c
x:F=int32(*_u8(a,uint32(E)))
G=int32(*_u8(a,uint32(p)+uint32(_consts[200])))
ao=base.B2i32(F!=G)
if ao==0{goto y
}
z:if F!=G{goto A
}
ap=int32(*_i8(a,uint32(c+b*18)))
ab=ap-56
B:if ab<0{goto b
}
if g!=0{goto C
}
ag=int64(-9223372036854775807-1)
D: *_i64(a,uint32(q))=ag
b:aq= *_i64(a,uint32(h)+8)
m.G0=h+16
return aq
i:S=N
b=1
T=L
l=j
goto k
m:x=e+b
if uint32(x)<uint32(d){e=x
goto l
}
y=x
goto e
n:y=e+b
goto e
o:f=e+b
g=0
goto d
g:if g!=0{goto E
}
ae=0-K
F:Y=W
i=X
af=ae
goto v
q:W=1
X=0
K=H
goto g
t:ad=9223372036854775807
goto u
E:ae=K
goto F
h:if Y!=0{goto a
}
D=i+c
G:am=int32(*_u8(a,uint32(D)))
an=int32(*_u8(a,uint32(am)+uint32(_consts[199])))
if an&1==0{goto a
}
Z=D+b
if uint32(Z)<uint32(d){D=Z
goto G
}
goto a
w:if g!=0{goto H
}
ah=int64(-9223372036854775807-1)
I: *_i64(a,uint32(q))=ah
goto b
y:if uint32(p)<17{p=p+1
E=E+b
goto x
}
goto z
A:ab=(base.I32_extend8_s(F)-base.I32_extend8_s(G))*10
goto B
C:ag=9223372036854775807
goto D
H:ah=9223372036854775807
goto I
}
func Fn22893(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,a,c,d,e int32
f=m.G0
a=f-16
m.G0=a
c=1000000
d=base.I32_div_s(l1,c)
*(*int64)(unsafe.Add(b,uint32(a)))=base.I64_extend_i32_s(d)
*(*int32)(unsafe.Add(b,uint32(a)+8))=(l1-d*c)*1000
e=Fn37735(m,a)
b=m.M
if e!=0{*(*int32)(unsafe.Add(b,_consts[147]))=e
}else{}
m.G0=a+16
return l1
}
func Fn22984(m*base.Module,l0 int32)float64{a:=m.M
var b,c int32
var d,e float64
var f int64
b=int32(*_u16(a,uint32(l0)+16))
if b&8!=0{d= *_f64(a,uint32(l0))
return d
}
if b&36!=0{f= *_i64(a,uint32(l0))
return base.F64_convert_i64_s(f)
}
if b&18==0{return float64(0)
}
e=Fn22865(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return float64(0)
}
return e
}
func Fn23164(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,c int32
var g int64
b= *_i32(a,uint32(l0)+4)
g= *_i64(a,uint32(b))
if g<l1+base.I64_extend_i32_s(l2){c=0
}else{d=int32(*_u8(a,uint32(b)+36))
if d&2!=0{c=0
}else{e= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=e+1
f= *_i32(a,uint32(b)+24)
c=f+base.I32_wrap_i64(l1)
}
}
*_i32(a,uint32(l3))=c
return 0
}
func Fn23458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
_=d
if l3==0{goto a
}
c=int32(*_u8(a,uint32(l3)))
if c!=122{goto a
}
d=Fn23516(m,l0,15642,l3)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if l1==45{goto c
}
b=52
d:f=Fn23457(m,l0,b,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:h=Fn23421(m,l0,l1,l2,l3)
a=m.M
i=m.ExcPending
if i==0{return h
}
b:return 0
c:b=51
goto d
}
func Fn23483(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
_=f
c= *(*int32)(unsafe.Add(b,uint32(l0)+120))
if c!=0{goto b
}
a=l0
c:d= *(*int32)(unsafe.Add(b,uint32(a)+92))
e=int32(1)<<(uint(l1)%32)
if d&e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+92))=int32(int64(d)|int64(e))
if l1!=1{goto a
}
f=Fn22931(m,a)
b=m.M
g=m.ExcPending
if g!=0{goto d
}
a:return
b:a=c
goto c
d:return
}
func Fn23542(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=l1^ -1
b= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(b)+64)
e= *_i32(a,uint32(b)+68)
if d+e<0{Fn23618(m,b,l0,c)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
g= *_i32(a,uint32(b)+72)
h= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(g+c<<2))=h
return
}
func Fn23587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c,g,h int32
d=int32(*_u8(a,uint32(l1)))
if d!=168{goto a
}
b=int32(*_i16(a,uint32(l1)+32))
if b<0{goto b
}
e= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(e+b<<2))
if f<0{goto a
}
c=1
c:g=int32(*_u16(a,uint32(l0)+20))
h=c|g
*_u16(a,uint32(l0)+20)=uint16(h)
a:return 0
b:c=2
goto c
}
func Fn23588(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,e,f,g,h,d int32
b=l2
c= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(c)+87))
if e!=0{Fn23059(m,c,b,l1)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
g= *_i32(a,uint32(l0)+104)
h= *_i32(a,uint32(l0)+108)
d=g+h*20
*_i32(a,uint32(d-4))=l1
*_u8(a,uint32(d-19))=uint8(b)
return
}
func Fn23632(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l1
Fn23496(m,l0,9580904,a)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if l2==0{goto c
}
b:m.G0=a+16
return
a:return
c:Fn23496(m,l0,9581051,0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn23663(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,g,b,d,e,h int32
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(c)+276)
if f==0{}else{g= *_i32(a,uint32(l1)+44)
if g!=0{}else{b=l1
for{d= *_i32(a,uint32(b)+48)
if d!=0{b=d
continue
}
break
break
}
e= *_i32(a,uint32(b)+56)
if e==0{}else{h= *_i32(a,uint32(e)+8)
*_i32(a,uint32(c)+276)=h
}
}
}
return
}
func Fn23695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,d int32
e=int32(*_u8(a,uint32(l1)+7))
if e&1==0{}else{b= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(b)+32)
if c==0{}else{d= *_i32(a,uint32(b)+36)
*_i32(a,uint32(c))=d
if d!=0{*_i32(a,uint32(d)+32)=c
}else{}
*_i32(a,uint32(b)+32)=0
}
}
return 0
}
func Fn23799(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i int32
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto b
}
g= *_i32(a,uint32(c)+8)
b=g
c:if b==0{goto a
}
h=int32(*_u16(a,uint32(b)+16))
if h==0{goto a
}
Fn23002(m,l0,b)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
a:return
b:e=Fn23012(m,l0,0)
a=m.M
f=m.ExcPending
if f==0{b=e
goto c
}
d:return
}
func Fn23801(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,f,g,h int32
var i,c int64
d= *_i32(a,uint32(l2))
e=int32(*_u8(a,uint32(d)+17))
if e&8!=0{i=int64(*_u8(a,uint32(d)+19))
c=i
}else{c=0
}
b= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(b)+17))
if f&144!=0{Fn22916(m,b,c)
a=m.M
g=m.ExcPending
if g!=0{return
}
return
}
h=4
*_u16(a,uint32(b)+16)=uint16(h)
*_i64(a,uint32(b))=c
return
}
func Fn23891(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,h,b,d,i int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto b
}
h= *_i32(a,uint32(c)+8)
b=h
c:if b==0{goto a
}
d= *_i32(a,uint32(b))
if d==0{goto a
}
Fn23002(m,l0,d)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
a:return
b:f=Fn23012(m,l0,0)
a=m.M
g=m.ExcPending
if g==0{b=f
goto c
}
d:return
}
func Fn24292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+28)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn24295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+44)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn24296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+48)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn24297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+52)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=48
goto d
c:return 0
}
func Fn24315(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,g,d,e,h,i,f int32
_=h
c= *_i32(a,uint32(l1)+192)
if c!=0{goto a
}
b:return
a:b=c
c:g= *_i32(a,uint32(b))
d= *_i32(a,uint32(g)+40)
if d!=16107{goto d
}
e:f= *_i32(a,uint32(b)+4)
if f!=0{b=f
goto c
}
goto b
d:e=0
h=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l0,259,e,e)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn24323(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,h,f,g,d int32
b=0
if l0==b{d=b
goto a
}
e= *_i32(a,uint32(l0)+192)
if e==0{d=b
goto a
}
c=e
c:h= *_i32(a,uint32(c))
f= *_i32(a,uint32(h)+4)
if f&7==0{goto d
}
b:d=int32(uint32(f&4)>>2)
a:return d
d:g= *_i32(a,uint32(c)+4)
if g!=0{c=g
goto c
}
goto b
goto b
}
func Fn24344(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f int32
c=int32(*_u16(a,uint32(l0)+4))
if c==0{}else{b= *_i32(a,uint32(l0))
if b==0{}else{d= *_i32(a,uint32(b))
if d!= -1059136595{}else{e=int32(*_u16(a,uint32(b)+24))
if uint32(e)<uint32(c){}else{f=c-1
*_u16(a,uint32(b)+24)=uint16(f)
}
}
}
}
return
}
func Fn24447(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e,f int32
b= *_i32(a,uint32(l0)+40)
if b==0{goto b
}
d= *_i32(a,uint32(b)+4)
if int32(uint32(d)>>(uint(l1)%32))&1==0{goto a
}
c= *_i32(a,uint32(b)+40)
if c==0{goto a
}
e= *_i32(a,uint32(b)+48)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,2,e)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
a:return
b:return
c:return
}
func Fn24452(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:Fn24276(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
g= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn24525(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c,f int32
if l0!=0{goto b
}
a:return 0
b:a=24595216
c:d= *(*int32)(unsafe.Add(b,uint32(a+4)))
if d!=l0{goto d
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a+12))))
if e&1==0{return a
}
d:c=a+16
f= *(*int32)(unsafe.Add(b,uint32(c)))
if f!=0{a=c
goto c
}
goto a
goto a
}
func Fn24538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var e,a,b,f,c,d,g int32
if l1==0{e=base.I32_rem_u_s(int32(5381),l2)
return e
}
a=l0
b=5381
for{f=int32(*(*int8)(unsafe.Add(h,uint32(a))))
c=f^b*33
d=a+1
if uint32(d)<uint32(l0+l1){a=d
b=c
continue
}
break
break
}
g=base.I32_rem_u_s(c,l2)
return g
}
func Fn24551(m*base.Module,l0 int32){a:=m.M
var b,d,c,g,e,h,i,f int32
b=l0+1996
d= *_i32(a,uint32(b))
if d!=0{goto a
}
b:f=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+12)=f
*_i64(a,uint32(b))=0
return
a:c=d
c:g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+12)
h= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if e!=0{c=e
goto c
}
goto b
d:return
}
func Fn24616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,f,c,g int32
d=m.G0
a=d-16
m.G0=a
if l3!=0{e= *(*int32)(unsafe.Add(b,uint32(l3)+8))
f= *(*int32)(unsafe.Add(b,uint32(e)+4))
c=f
}else{c=0
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l2
Fn24486(m,c,8605243,a)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+16
return 0
}
func Fn24656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,d,h,e,c,i,j int32
var f int64
b= *_i32(a,uint32(l1)+8)
g=int32(*_u16(a,uint32(l0)+277))
d=4096
h=g|d
*_u16(a,uint32(l0)+277)=uint16(h)
f=0
*_i64(a,uint32(b)+24)=f
e=0
*_u8(a,uint32(b)+48)=uint8(e)
c=b+32
*_i32(a,uint32(c)+12)=d
*_i32(a,uint32(c)+8)=e
*_i64(a,uint32(c))=f
i=int32(*_u8(a,uint32(b)+66))
j=i&252
*_u8(a,uint32(b)+66)=uint8(j)
return 0
}
func Fn24692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,d,g,h int32
if l2==0{goto b
}
c= *_i32(a,uint32(l3)+36)
if c!=0{d=c
goto a
}
e= *_i32(a,uint32(l3)+16)
b=Fn37934(m,e,9137603)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
*_i32(a,uint32(l3)+36)=b
if b!=0{d=b
goto a
}
return-1
b:return-2
a:g=Fn37944(m,l0,l1,l2,d)
a=m.M
h=m.ExcPending
if h==0{return g
}
c:return 0
}
func Fn24708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,j,k,l,p,u,v,w,q,n,o,d,r,e,f int32
var g,x,y,z,s,h,t,i int32
b=0
if l0==b{i=b
goto a
}
if l0==0{goto d
}
if l1==0{goto d
}
c=int32(*_u8(a,uint32(l0)))
if l2==0{goto e
}
if c==0{goto f
}
j=l0+1
k=l1
l=l2
p=c
g:u=int32(*_u8(a,uint32(p)+uint32(_consts[202])))
v=int32(*_u8(a,uint32(k)))
w=int32(*_u8(a,uint32(v)+uint32(_consts[202])))
if u!=w{goto h
}
q=1
n=k+q
o=l-q
d=int32(*_u8(a,uint32(j)))
if d==0{e=n
f=d
g=o
goto b
}
r=1
if l!=r{j=j+r
k=n
l=o
p=d
goto g
}
e=n
f=d
g=o
b:if g==0{goto i
}
x=int32(*_u8(a,uint32(f)+uint32(_consts[202])))
y=int32(*_u8(a,uint32(e)))
z=int32(*_u8(a,uint32(y)+uint32(_consts[202])))
h=base.B2i32(x==z)
c:if h==0{i=b
goto a
}
t=int32(*_u8(a,uint32(l0+l2)))
if 59<uint32(t){i=b
goto a
}
i=base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513))>>(uint(base.I64_extend_i32_u(t))%64)))
a:return i&1
d:s=0
h=base.B2i32(l0|l1==s)&base.B2i32(l2!=s)
goto c
e:e=l1
f=c
g=l2
goto b
f:e=l1
f=c
g=l2
goto b
h:h=0
goto c
i:h=1
goto c
}
func Fn24722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,c,h,d int32
e=l0
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
if uint32(f)<uint32(g){b= *_i32(a,uint32(l1))
c=1
*_i32(a,uint32(l1))=b+c
*_u8(a,uint32(b))=uint8(e)
h= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=h+c
d=0
}else{d=1
}
return d
}
func Fn24750(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+16)
if b==0{}else{c= *_i32(a,uint32(b)+444)
if c==0{}else{d=c-1
*_i32(a,uint32(b)+444)=d
if d!=0{}else{*_i32(a,uint32(b)+8)=0
}
}
}
*_i32(a,uint32(l0)+16)=0
return
}
func Fn24796(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
if b==0{goto a
}
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(b)+12)
if c!=0{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
a:return
b:d=c-1
*_i32(a,uint32(b)+12)=d
if d!=0{goto a
}
goto c
d:return
}
func Fn24812(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,c,e,i,b,j,k,l,n,o,f,p int32
var q,r,g,s,t int64
_=n
h=m.G0
d=16
c=h-d
m.G0=c
e=l0+1096
i=m.G0
b=i-32
m.G0=b
j=Fn37733(m,26781864,b+d)
a=m.M
if j==0{q= *_i64(a,uint32(b)+16)
k= *_i32(a,uint32(b)+24)
l=base.I32_div_s(k,int32(1000))
g=q
f=l
}else{n=Fn37732(m,b)
a=m.M
r= *_i64(a,uint32(b))
o= *_i32(a,uint32(b)+8)
g=r
f=o
}
*_i32(a,uint32(e)+8)=f
*_i64(a,uint32(e))=g
m.G0=b+32
s= *_i64(a,uint32(l0)+1104)
*_i64(a,uint32(c)+8)=s
t= *_i64(a,uint32(l0)+1096)
*_i64(a,uint32(c))=t
Fn24811(m,l0,l1,c)
a=m.M
p=m.ExcPending
if p!=0{return
}
m.G0=c+16
return
}
func Fn24841(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+4)
f= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l2)+4)=0
h= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[h].(func(*base.Module,int32))(m,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24845(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto c
}
d=m.G0
m.G0=d-32
if l0==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
Fn24736(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:g= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=m.G0
m.G0=i+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn24901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,d,g,h,i int32
e= *_i32(a,uint32(l0)+16)
b=Fn25192(m,e,8746239)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
*_u8(a,uint32(l1))=uint8(c)
if b==c{goto b
}
d=0
g=Fn24830(m,l0,b,d,d)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(b)+128)
*_u8(a,uint32(l1))=uint8(base.B2i32(i==0))
return g
}
a:return 0
b:return 2
}
func Fn24914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn25153(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn25153(m,l2+16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[g].(func(*base.Module,int32))(m,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24926(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,c,j,b,k,l,n,o,f,i,p,g,h,d,q,t int32
var r,e,u,v int32
_=u
s=m.G0
c=s-96
m.G0=c
j=c+4
base.MemoryFill(m,c+20,int32(0),int32(76))
*_i64(a,uint32(j)+8)=1167088121787636990
*_i64(a,uint32(j))= -1167088121787636991
b=c+4
if l2==0{goto a
}
k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+16)
n=l+l2<<3
if uint32(n)<uint32(l){goto b
}
o=k
c: *_i32(a,uint32(b)+16)=n
*_i32(a,uint32(b)+20)=o+int32(uint32(l2)>>29)
f= *_i32(a,uint32(b)+88)
if f!=0{goto d
}
h=l1
d=l2
e:q=int32(uint32(d)>>6)
if q!=0{goto f
}
r=h
e=d
g:if e==0{goto a
}
*_i32(a,uint32(b)+88)=e
if e==0{goto a
}
base.MemoryCopy(m,c+28,r,e)
a:u=Fn20624(m,l0,c+4)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
m.G0=c+96
return 0
b:o=k+1
goto c
f:Fn20622(m,b,h,q)
a=m.M
r=h+d&-64
e=d&63
goto g
i:if l2!=0{goto j
}
k:t= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=t+l2
goto a
d:i=c+28
p=i+f
if uint32(l2+f|l2)<64{goto i
}
g=64-f
if g!=0{goto l
}
m:Fn20622(m,b,i,1)
a=m.M
base.MemoryFill(m,i,int32(0),int32(68))
h=l1+g
d=l2-g
goto e
l:base.MemoryCopy(m,p,l1,g)
goto m
j:base.MemoryCopy(m,p,l1,l2)
goto k
h:return 0
}
func Fn24976(m*base.Module,l0 int32)int32{a:=m.M
var j,b,f,k,c,d,g,e,h,l,n,o,p,q,r,i int32
j=int32(*_u8(a,uint32(l0)+278))
if j&1!=0{goto a
}
b=l0+212
f= *_i32(a,uint32(b))
if f!=0{goto b
}
c: *_i32(a,uint32(b)+4)=0
l=int32(*_u16(a,uint32(l0)+277))
n=l|512
*_u16(a,uint32(l0)+277)=uint16(n)
o=int32(*_u8(a,uint32(l0)+199))
p=o&253
*_u8(a,uint32(l0)+199)=uint8(p)
q=Fn24970(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
i=q
e:return i
a:i=0
goto e
b:k= *_i32(a,uint32(b)+8)
d=f
e=k
c=d
g=e
f:h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=g
if h!=0{d=h
e=c
c=d
g=e
goto f
}
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b))=0
goto c
d:return 0
}
func Fn25017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+16)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=23
goto d
c:return 0
}
func Fn25018(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+20)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=23
goto d
c:return 0
}
func Fn25022(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l1!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+24)
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[h].(func(*base.Module,int32))(m,l1)
a=m.M
i=m.ExcPending
if i==0{goto c
}
d:return
}
func Fn25028(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,e,f,b,g,h,i,j int32
var k,c int64
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+20)
k=m.T0[h].(func(*base.Module,int32,int32)int64)(m,l0,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=k
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c= -1
goto d
c:return 0
}
func Fn25058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,e,f,d int32
a=0
if l2==a{goto a
}
b=Fn37997(m,l2)
if 8000000<uint32(b){d=43
goto b
}
c=b
c:e=Fn25168(m,l0+804,l1&255,l2,c)
f=m.ExcPending
if f!=0{goto d
}
d=e
b:return d
a:c=a
goto c
d:return 0
}
func Fn25081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,d,g,h,i int32
e= *_i32(a,uint32(l0)+16)
b=Fn25192(m,e,8746156)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
*_u8(a,uint32(l1))=uint8(c)
if b==c{goto b
}
d=0
g=Fn24830(m,l0,b,d,d)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(b)+108)
*_u8(a,uint32(l1))=uint8(base.B2i32(i==0))
return g
}
a:return 0
b:return 2
}
func Fn25115(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+uint32(_consts[203]))
Fn25070(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn25153(m,l2+7196)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[h].(func(*base.Module,int32))(m,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25153(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{return
}
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
h=m.G0
m.G0=h+32
return
}
}
func Fn25161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,g,h,f,b,i,j,d int32
c=0
e= *_i32(a,uint32(l0))
if e==c{d=c
goto a
}
g= *_i32(a,uint32(l0)+8)
h=base.I32_rem_u_s(l1,g)
f=e+h<<2
b:b= *_i32(a,uint32(f))
if b==0{d=c
goto a
}
i= *_i32(a,uint32(b)+8)
if l1!=i{f=b
goto b
}
j= *_i32(a,uint32(b)+4)
d=j
a:return d
}
func Fn25171(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
var g,h,i,j int64
c=0
if l0==c{return 0
}
a=l0
d=c
for{g= *(*int64)(unsafe.Add(b,uint32(a)+32))
h= *(*int64)(unsafe.Add(b,uint32(a)+24))
i= *(*int64)(unsafe.Add(b,uint32(a)+16))
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
e=base.I32_wrap_i64(base.I64_popcnt(g))+(base.I32_wrap_i64(base.I64_popcnt(h))+(base.I32_wrap_i64(base.I64_popcnt(i))+(d+base.I32_wrap_i64(base.I64_popcnt(j)))))
f= *(*int32)(unsafe.Add(b,uint32(a)))
if f!=0{a=f
d=e
continue
}
break
break
}
return e
}
func Fn25208(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn24276(m,l2+96)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn24276(m,l2+128)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[g].(func(*base.Module,int32))(m,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25264(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,c,e,f,g int32
_=f
d=0
*_u8(a,uint32(l1))=uint8(d)
b= *_i32(a,uint32(l0)+4)
switch b-1{case 0:c=4
goto a
case 1:goto b
default:}
c:return
a:e= *_i32(a,uint32(l0)+24)
f=Fn25400(m,b,e+c,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
goto c
b:c=8
goto a
d:return
}
func Fn25265(m*base.Module,l0 int32)int32{a:=m.M
var y,c5,ad,a4,c6,f,a5,b2,ae,b3,a6,af,B,C,V,b4 int32
var b5,ag,b6,a7,a8,a9,ba,ah,bb,b7,c7,ai,c8,b8,d,bc int32
var s,g,b9,ca,l,j,c9,bd,aj,cb,da,be,ak,cc,db,bf int32
var al,cd,dc,ce,bg,bh,cf,am,W,dd,bi,an,de,bj,ao,df int32
var bk,ap,dg,cg,bl,ch,aq,ar,D,E,F,dh,ci,cj,o,p int32
var t,X,di,bm,ck,bn,cl,G,H,as,at,au,cm,av,cn,aw int32
var bo,bp,ax,bq,br,co,dj,w,ay,I,Y,dk,z,J,bs,cp int32
var bt,az,aA,aB,cq,cr,dl,aC,cs,dm,ct,dn,cu,do,bu,bv int32
var bw,cv,aD,dp,dq,bx,cw,b,by,K,dr,h,bz,cx,aE,cy int32
var bA,aF,L,N,Z,cz,cA,aG,cB,bB,bC,bD,bE,aH,bF,cC int32
var ds,aI,dt,cD,e,bG,u,i,cE,cF,n,k,du,bH,aJ,cG int32
var dv,bI,aK,cH,dw,bJ,aL,cI,dx,cJ,bK,bL,cK,aM,aa,dy int32
var bM,aN,dz,bN,aO,dA,bO,aP,dB,cL,bP,cM,aQ,aR,O,P int32
var Q,dC,cN,cO,q,r,v,ab,dD,bQ,cP,bR,cQ,R,S,aS int32
var aT,aU,cR,aV,cS,aW,bS,bT,aX,bU,bV,cT,dE,x,aY,T int32
var ac,dF,A,U,bW,cU,bX,aZ,a0,a1,cV,cW,dG,a2,cX,dH int32
var cY,dI,cZ,dJ,bY,bZ,b0,c0,a3,dK,dL,b1,c1,c,c2 int32
var c3,dM,dN,c4,dO,dP int64
y=0
c5=m.G0
ad=c5-32
m.G0=ad
a4=ad+28
c6=m.G0
f=c6-16
m.G0=f
switch y{case 0:goto G
case 1:goto H
default:b= -1
}
a:m.G0=f+16
if b<=0{goto I
}
c2=1
J:m.G0=ad+32
return c2
H:c3=0
*_i64(a,uint32(f)+8)=c3
*_i64(a,uint32(f))=c3
ai=int32(*_u8(a,uint32(l0)))
if ai==0{b=ai
goto a
}
if ai==58{goto K
}
b8=l0
L:d=b8
bc=ai
s=y
g=y
M:b9=255
ca=bc&b9
l=s+f
if uint32((bc-48)&b9)<10{goto u
}
j=0
switch ca-46{case 0:o=j
p=d
t=g
goto c
default:b=j
goto a
case 12:goto N
case 19,20,21,22,23,24,51,52,53,54,55,56:goto u
}
G:a5=0
*_u8(a,uint32(f))=uint8(a5)
b2=int32(*_u8(a,uint32(l0)))
if b2==a5{b=a5
goto a
}
ae=b2
b3=y
a6=l0+1
af=y
B=f
C=y
O:if uint32((ae-48)&255)<=9{goto P
}
a7=0
if ae&255!=46{b=a7
goto a
}
if af==0{b=a7
goto a
}
if C==4{b=a7
goto a
}
a8=0
*_u8(a,uint32(B)+1)=uint8(a8)
a9=a8
ba=B+1
ah=C
bb=a8
v:b7=int32(*_u8(a,uint32(a6)))
if b7!=0{ae=b7
b3=a9
a6=a6+1
af=bb
B=ba
C=ah
goto O
}
if ah<4{b=0
goto a
}
c7= *_i32(a,uint32(f))
*_i32(a,uint32(a4))=c7
b=1
goto a
P:V=0
b4=b3&255
if base.B2i32(b4==V)&base.B2i32(af!=V)!=0{b=V
goto a
}
b5=255
ag=b4*10+ae&b5-48
if uint32(b5)<uint32(ag){b=V
goto a
}
*_u8(a,uint32(B))=uint8(ag)
if af!=0{a9=ag
ba=B
ah=C
bb=1
goto v
}
if 3<C{b=V
goto a
}
b6=1
a9=ag
ba=B
ah=C+b6
bb=b6
goto v
m:dM= *_i64(a,uint32(f)+8)
*_i64(a,uint32(a4)+8)=dM
dN= *_i64(a,uint32(f))
*_i64(a,uint32(a4))=dN
b=1
goto a
g:b=0
goto a
K:c8=int32(*_u8(a,uint32(l0)+1))
if c8!=58{goto g
}
b8=l0+1
goto L
n:if J!=0{goto Q
}
if z==16{goto m
}
goto g
R:z=s
J=s+f
goto n
h:if 14<uint32(s){goto g
}
dk=int32(uint32(I)>>8)
*_u8(a,uint32(l))=uint8(dk)
*_u8(a,uint32(l+1))=uint8(I)
z=s+2
J=Y
goto n
o:I=ay
Y=l
goto h
c:if 12<uint32(s){b=o
goto a
}
X=0
di=m.G0
bm=di-16
*_u8(a,uint32(bm)+12)=uint8(X)
ck=int32(*_u8(a,uint32(p)))
if ck==X{w=X
goto e
}
bn=p+1
cl=X
G=X
H=bm+12
as=y
at=ck
S:if uint32((at-48)&255)<=9{goto T
}
aw=0
if as==aw{w=aw
goto e
}
if at!=46{w=aw
goto e
}
if G==4{w=aw
goto e
}
bo=0
*_u8(a,uint32(H)+1)=uint8(bo)
bp=bo
ax=G
bq=H+1
br=bo
w:co=int32(*_u8(a,uint32(bn)))
if co!=0{bn=bn+1
cl=bp
G=ax
H=bq
as=br
at=co
goto S
}
if ax<4{w=0
goto e
}
dj= *_i32(a,uint32(bm)+12)
*_i32(a,uint32(l))=dj
w=1
e:if w==0{b=o
goto a
}
z=s+4
J=t
goto n
U:if ch!=46{b=j
goto a
}
o=j
p=W
t=l
goto c
i:if 14<uint32(s){goto g
}
dh=int32(uint32(D)>>8)
*_u8(a,uint32(l))=uint8(dh)
*_u8(a,uint32(l+1))=uint8(D)
ci=s+2
cj=int32(*_u8(a,uint32(E)))
if cj!=0{d=E
bc=cj
s=ci
g=F
goto M
}
z=ci
J=F
goto n
N:if g!=0{b=j
goto a
}
am=int32(*_u8(a,uint32(d)+1))
if am==0{goto R
}
W=d+1
if uint32((am-48)&255)<10{goto x
}
switch am&255-46{case 0:o=j
p=W
t=l
goto c
default:b=j
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto x
}
u:c9=int32(*_u8(a,uint32(ca)+uint32(_consts[204])))
bd=c9&15
aj=int32(*_u8(a,uint32(d)+1))
if aj==0{I=bd
Y=g
goto h
}
if uint32((aj-48)&255)<10{goto V
}
cb=0
switch aj&255-46{case 0:o=cb
p=d
t=g
goto c
default:b=cb
goto a
case 12:D=bd
E=d+2
F=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
V:da=int32(*_u8(a,uint32(aj)+uint32(_consts[204])))
be=da&15|bd<<4
ak=int32(*_u8(a,uint32(d)+2))
if ak==0{I=be
Y=g
goto h
}
if uint32((ak-48)&255)<10{goto W
}
cc=0
switch ak&255-46{case 0:o=cc
p=d
t=g
goto c
default:b=cc
goto a
case 12:D=be
E=d+3
F=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
W:db=int32(*_u8(a,uint32(ak)+uint32(_consts[204])))
bf=db&15|be<<4
al=int32(*_u8(a,uint32(d)+3))
if al==0{I=bf
Y=g
goto h
}
if uint32((al-48)&255)<10{goto X
}
cd=0
switch al&255-46{case 0:o=cd
p=d
t=g
goto c
default:b=cd
goto a
case 12:D=bf
E=d+4
F=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
X:dc=int32(*_u8(a,uint32(al)+uint32(_consts[204])))
ce=dc&15|bf<<4
bg=int32(*_u8(a,uint32(d)+4))
if bg==0{I=ce
Y=g
goto h
}
bh=0
if uint32((bg-48)&255)<10{b=bh
goto a
}
cf=bg&255
if cf==58{goto Y
}
if cf==46{o=bh
p=d
t=g
goto c
}
b=bh
goto a
Y:D=ce
E=d+5
F=g
goto i
x:dd=int32(*_u8(a,uint32(am)+uint32(_consts[204])))
bi=dd&15
an=int32(*_u8(a,uint32(d)+2))
if an==0{ay=bi
goto o
}
if uint32((an-48)&255)<10{goto y
}
switch an&255-46{case 0:o=j
p=W
t=l
goto c
default:b=j
goto a
case 12:goto Z
case 19,20,21,22,23,24,51,52,53,54,55,56:goto y
}
p:D=aq
E=ar
F=l
goto i
Z:aq=bi
ar=d+3
goto p
y:de=int32(*_u8(a,uint32(an)+uint32(_consts[204])))
bj=de&15|bi<<4
ao=int32(*_u8(a,uint32(d)+3))
if ao==0{ay=bj
goto o
}
if uint32((ao-48)&255)<10{goto aa
}
switch ao&255-46{case 0:o=j
p=W
t=l
goto c
default:b=j
goto a
case 12:goto ab
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aa:df=int32(*_u8(a,uint32(ao)+uint32(_consts[204])))
bk=df&15|bj<<4
ap=int32(*_u8(a,uint32(d)+4))
if ap==0{ay=bk
goto o
}
if uint32((ap-48)&255)<10{goto z
}
switch ap&255-46{case 0:o=j
p=W
t=l
goto c
default:b=j
goto a
case 12:goto ac
case 19,20,21,22,23,24,51,52,53,54,55,56:goto z
}
ab:aq=bj
ar=d+4
goto p
z:dg=int32(*_u8(a,uint32(ap)+uint32(_consts[204])))
cg=dg&15|bk<<4
bl=int32(*_u8(a,uint32(d)+5))
if bl==0{ay=cg
goto o
}
if uint32((bl-48)&255)<10{b=j
goto a
}
ch=bl&255
if ch!=58{goto U
}
aq=cg
ar=d+6
goto p
ac:aq=bk
ar=d+5
goto p
T:au=0
cm=cl&255
if as&base.B2i32(cm==au)!=0{w=au
goto e
}
av=at+cm*10-48
if 255<uint32(av){w=au
goto e
}
*_u8(a,uint32(H))=uint8(av)
if as!=0{bp=av
ax=G
bq=H
br=1
goto w
}
if 3<G{w=au
goto e
}
cn=1
bp=av
ax=G+cn
bq=H
br=cn
goto w
Q:if z==16{goto g
}
bs=z+f-J
if bs<=0{goto m
}
cp=bs&3
bt=z+f
if uint32(J-bt)<=4294967292{goto ad
}
bv=1
ae:bw=f-bv+16
cv=cp
aD=bt-bv
af:dp=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(bw))=uint8(dp)
dq=0
*_u8(a,uint32(aD))=uint8(dq)
bx=1
cw=cv-bx
if cw!=0{bw=bw-bx
cv=cw
aD=aD-bx
goto af
}
goto m
ad:az= -1
ag:aA=az+f
aB=az+(bt-4)
cq=4
cr=aB+cq
dl=int32(*_u8(a,uint32(cr)))
*_u8(a,uint32(aA+16))=uint8(dl)
aC=0
*_u8(a,uint32(cr))=uint8(aC)
cs=aB+3
dm=int32(*_u8(a,uint32(cs)))
*_u8(a,uint32(aA+15))=uint8(dm)
*_u8(a,uint32(cs))=uint8(aC)
ct=aB+2
dn=int32(*_u8(a,uint32(ct)))
*_u8(a,uint32(aA+14))=uint8(dn)
*_u8(a,uint32(ct))=uint8(aC)
cu=aB+1
do=int32(*_u8(a,uint32(cu)))
*_u8(a,uint32(aA+13))=uint8(do)
*_u8(a,uint32(cu))=uint8(aC)
bu=az-cq
if bs&2147483644+bu!= -1{az=bu
goto ag
}
if cp==0{goto m
}
bv=0-bu
goto ae
I:by=ad+12
K=0
dr=m.G0
h=dr-16
m.G0=h
switch int32(1){case 0:goto ah
case 1:goto ai
default:c= -1
}
b:m.G0=h+16
c2=base.B2i32(0<c)
goto J
ai:c4=0
*_i64(a,uint32(h)+8)=c4
*_i64(a,uint32(h))=c4
aI=int32(*_u8(a,uint32(l0)))
if aI==0{c=aI
goto b
}
if aI==58{goto aj
}
cD=l0
ak:e=cD
bG=aI
u=K
i=K
al:cE=255
cF=bG&cE
n=u+h
if uint32((bG-48)&cE)<10{goto A
}
k=0
switch cF-46{case 0:q=k
r=e
v=i
goto d
default:c=k
goto b
case 12:goto am
case 19,20,21,22,23,24,51,52,53,54,55,56:goto A
}
ah:bz=0
*_u8(a,uint32(h))=uint8(bz)
cx=int32(*_u8(a,uint32(l0)))
if cx==bz{c=bz
goto b
}
aE=cx
cy=K
bA=l0+1
aF=K
L=h
N=K
an:if uint32((aE-48)&255)<=9{goto ao
}
bB=0
if aE&255!=46{c=bB
goto b
}
if aF==0{c=bB
goto b
}
if N==4{c=bB
goto b
}
bC=0
*_u8(a,uint32(L)+1)=uint8(bC)
bD=bC
bE=L+1
aH=N
bF=bC
B:cC=int32(*_u8(a,uint32(bA)))
if cC!=0{aE=cC
cy=bD
bA=bA+1
aF=bF
L=bE
N=aH
goto an
}
if aH<4{c=0
goto b
}
ds= *_i32(a,uint32(h))
*_i32(a,uint32(by))=ds
c=1
goto b
ao:Z=0
cz=cy&255
if base.B2i32(cz==Z)&base.B2i32(aF!=Z)!=0{c=Z
goto b
}
cA=255
aG=cz*10+aE&cA-48
if uint32(cA)<uint32(aG){c=Z
goto b
}
*_u8(a,uint32(L))=uint8(aG)
if aF!=0{bD=aG
bE=L
aH=N
bF=1
goto B
}
if 3<N{c=Z
goto b
}
cB=1
bD=aG
bE=L
aH=N+cB
bF=cB
goto B
q:dO= *_i64(a,uint32(h)+8)
*_i64(a,uint32(by)+8)=dO
dP= *_i64(a,uint32(h))
*_i64(a,uint32(by))=dP
c=1
goto b
j:c=0
goto b
aj:dt=int32(*_u8(a,uint32(l0)+1))
if dt!=58{goto j
}
cD=l0+1
goto ak
r:if U!=0{goto ap
}
if A==16{goto q
}
goto j
aq:A=u
U=u+h
goto r
k:if 14<uint32(u){goto j
}
dF=int32(uint32(T)>>8)
*_u8(a,uint32(n))=uint8(dF)
*_u8(a,uint32(n+1))=uint8(T)
A=u+2
U=ac
goto r
s:T=aY
ac=n
goto k
d:if 12<uint32(u){c=q
goto b
}
ab=0
dD=m.G0
bQ=dD-16
*_u8(a,uint32(bQ)+12)=uint8(ab)
cP=int32(*_u8(a,uint32(r)))
if cP==ab{x=ab
goto f
}
bR=r+1
cQ=ab
R=ab
S=bQ+12
aS=K
aT=cP
ar:if uint32((aT-48)&255)<=9{goto as
}
aW=0
if aS==aW{x=aW
goto f
}
if aT!=46{x=aW
goto f
}
if R==4{x=aW
goto f
}
bS=0
*_u8(a,uint32(S)+1)=uint8(bS)
bT=bS
aX=R
bU=S+1
bV=bS
C:cT=int32(*_u8(a,uint32(bR)))
if cT!=0{bR=bR+1
cQ=bT
R=aX
S=bU
aS=bV
aT=cT
goto ar
}
if aX<4{x=0
goto f
}
dE= *_i32(a,uint32(bQ)+12)
*_i32(a,uint32(n))=dE
x=1
f:if x==0{c=q
goto b
}
A=u+4
U=v
goto r
at:if cM!=46{c=k
goto b
}
q=k
r=aa
v=n
goto d
l:if 14<uint32(u){goto j
}
dC=int32(uint32(O)>>8)
*_u8(a,uint32(n))=uint8(dC)
*_u8(a,uint32(n+1))=uint8(O)
cN=u+2
cO=int32(*_u8(a,uint32(P)))
if cO!=0{e=P
bG=cO
u=cN
i=Q
goto al
}
A=cN
U=Q
goto r
am:if i!=0{c=k
goto b
}
aM=int32(*_u8(a,uint32(e)+1))
if aM==0{goto aq
}
aa=e+1
if uint32((aM-48)&255)<10{goto D
}
switch aM&255-46{case 0:q=k
r=aa
v=n
goto d
default:c=k
goto b
case 19,20,21,22,23,24,51,52,53,54,55,56:goto D
}
A:du=int32(*_u8(a,uint32(cF)+uint32(_consts[204])))
bH=du&15
aJ=int32(*_u8(a,uint32(e)+1))
if aJ==0{T=bH
ac=i
goto k
}
if uint32((aJ-48)&255)<10{goto au
}
cG=0
switch aJ&255-46{case 0:q=cG
r=e
v=i
goto d
default:c=cG
goto b
case 12:O=bH
P=e+2
Q=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
au:dv=int32(*_u8(a,uint32(aJ)+uint32(_consts[204])))
bI=dv&15|bH<<4
aK=int32(*_u8(a,uint32(e)+2))
if aK==0{T=bI
ac=i
goto k
}
if uint32((aK-48)&255)<10{goto av
}
cH=0
switch aK&255-46{case 0:q=cH
r=e
v=i
goto d
default:c=cH
goto b
case 12:O=bI
P=e+3
Q=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
av:dw=int32(*_u8(a,uint32(aK)+uint32(_consts[204])))
bJ=dw&15|bI<<4
aL=int32(*_u8(a,uint32(e)+3))
if aL==0{T=bJ
ac=i
goto k
}
if uint32((aL-48)&255)<10{goto aw
}
cI=0
switch aL&255-46{case 0:q=cI
r=e
v=i
goto d
default:c=cI
goto b
case 12:O=bJ
P=e+4
Q=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aw:dx=int32(*_u8(a,uint32(aL)+uint32(_consts[204])))
cJ=dx&15|bJ<<4
bK=int32(*_u8(a,uint32(e)+4))
if bK==0{T=cJ
ac=i
goto k
}
bL=0
if uint32((bK-48)&255)<10{c=bL
goto b
}
cK=bK&255
if cK==58{goto ax
}
if cK==46{q=bL
r=e
v=i
goto d
}
c=bL
goto b
ax:O=cJ
P=e+5
Q=i
goto l
D:dy=int32(*_u8(a,uint32(aM)+uint32(_consts[204])))
bM=dy&15
aN=int32(*_u8(a,uint32(e)+2))
if aN==0{aY=bM
goto s
}
if uint32((aN-48)&255)<10{goto E
}
switch aN&255-46{case 0:q=k
r=aa
v=n
goto d
default:c=k
goto b
case 12:goto ay
case 19,20,21,22,23,24,51,52,53,54,55,56:goto E
}
t:O=aQ
P=aR
Q=n
goto l
ay:aQ=bM
aR=e+3
goto t
E:dz=int32(*_u8(a,uint32(aN)+uint32(_consts[204])))
bN=dz&15|bM<<4
aO=int32(*_u8(a,uint32(e)+3))
if aO==0{aY=bN
goto s
}
if uint32((aO-48)&255)<10{goto az
}
switch aO&255-46{case 0:q=k
r=aa
v=n
goto d
default:c=k
goto b
case 12:goto aA
case 19,20,21,22,23,24,51,52,53,54,55,56:}
az:dA=int32(*_u8(a,uint32(aO)+uint32(_consts[204])))
bO=dA&15|bN<<4
aP=int32(*_u8(a,uint32(e)+4))
if aP==0{aY=bO
goto s
}
if uint32((aP-48)&255)<10{goto F
}
switch aP&255-46{case 0:q=k
r=aa
v=n
goto d
default:c=k
goto b
case 12:goto aB
case 19,20,21,22,23,24,51,52,53,54,55,56:goto F
}
aA:aQ=bN
aR=e+4
goto t
F:dB=int32(*_u8(a,uint32(aP)+uint32(_consts[204])))
cL=dB&15|bO<<4
bP=int32(*_u8(a,uint32(e)+5))
if bP==0{aY=cL
goto s
}
if uint32((bP-48)&255)<10{c=k
goto b
}
cM=bP&255
if cM!=58{goto at
}
aQ=cL
aR=e+6
goto t
aB:aQ=bO
aR=e+5
goto t
as:aU=0
cR=cQ&255
if aS&base.B2i32(cR==aU)!=0{x=aU
goto f
}
aV=aT+cR*10-48
if 255<uint32(aV){x=aU
goto f
}
*_u8(a,uint32(S))=uint8(aV)
if aS!=0{bT=aV
aX=R
bU=S
bV=1
goto C
}
if 3<R{x=aU
goto f
}
cS=1
bT=aV
aX=R+cS
bU=S
bV=cS
goto C
ap:if A==16{goto j
}
bW=A+h-U
if bW<=0{goto q
}
cU=bW&3
bX=A+h
if uint32(U-bX)<=4294967292{goto aC
}
bZ=1
aD:b0=h-bZ+16
c0=cU
a3=bX-bZ
aE:dK=int32(*_u8(a,uint32(a3)))
*_u8(a,uint32(b0))=uint8(dK)
dL=0
*_u8(a,uint32(a3))=uint8(dL)
b1=1
c1=c0-b1
if c1!=0{b0=b0-b1
c0=c1
a3=a3-b1
goto aE
}
goto q
aC:aZ= -1
aF:a0=aZ+h
a1=aZ+(bX-4)
cV=4
cW=a1+cV
dG=int32(*_u8(a,uint32(cW)))
*_u8(a,uint32(a0+16))=uint8(dG)
a2=0
*_u8(a,uint32(cW))=uint8(a2)
cX=a1+3
dH=int32(*_u8(a,uint32(cX)))
*_u8(a,uint32(a0+15))=uint8(dH)
*_u8(a,uint32(cX))=uint8(a2)
cY=a1+2
dI=int32(*_u8(a,uint32(cY)))
*_u8(a,uint32(a0+14))=uint8(dI)
*_u8(a,uint32(cY))=uint8(a2)
cZ=a1+1
dJ=int32(*_u8(a,uint32(cZ)))
*_u8(a,uint32(a0+13))=uint8(dJ)
*_u8(a,uint32(cZ))=uint8(a2)
bY=aZ-cV
if bW&2147483644+bY!= -1{aZ=bY
goto aF
}
if cU==0{goto q
}
bZ=0-bY
goto aD
}
func Fn25279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,e,c,d,b int32
a=0
if l1<a{b=a
}else{if l2!=0{b=a
}else{if l3==0{b=a
}else{e=Fn37997(m,l3)
c=e&2147483647
if l1<=c{b=a
}else{d=c+1
if d!=0{base.MemoryCopy(m,l0,l3,d)
}else{}
b=c
}
}
}
}
return b
}
func Fn25423(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,s,b,g,t,u,h,i,n,v,o,p,q,j,k,w int32
var l,r,d,e int32
var f int64
c= *_i32(a,uint32(l0))
s=m.G0
b=s-32
m.G0=b
g=int32(*_u8(a,uint32(l2)))
if g!=0{goto b
}
c:u=Fn37989(m,c,base.I32_extend8_s(g))
a=m.M
d=u
a:m.G0=b+32
e=d-c
if e!=0{goto d
}
*_i32(a,uint32(l1))=0
*_i32(a,uint32(l1)+4)=e
return 2
e:f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
h=l2+1
i=g
f:n=b+int32(uint32(i)>>3)&28
v= *_i32(a,uint32(n))
o=1
*_i32(a,uint32(n))=int32(int64(v)|int64(o<<(uint(i)%32)))
p=int32(*_u8(a,uint32(h)))
if p!=0{h=h+o
i=p
goto f
}
q=int32(*_u8(a,uint32(c)))
if q==0{d=c
goto a
}
j=c
k=q
g:w= *_i32(a,uint32(b+int32(uint32(k)>>3)&28))
if int32(uint32(w)>>(uint(k)%32))&1!=0{d=j
goto a
}
l=j+1
r=int32(*_u8(a,uint32(l)))
if r!=0{j=l
k=r
goto g
}
d=l
goto a
b:t=int32(*_u8(a,uint32(l2)+1))
if t!=0{goto e
}
goto c
d: *_i32(a,uint32(l1))=c
*_i32(a,uint32(l0))=e+c
*_i32(a,uint32(l1)+4)=e
return 0
}
func Fn25442(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,d,h,e int32
f=l1
a:b= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+16)
if g==c{goto b
}
*_i32(a,uint32(b)+16)=c+1
*_u8(a,uint32(c))=uint8(f)
e=0
c:return e
b:d=Fn25441(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
if d==0{goto a
}
e=d
goto c
d:return 0
}
func Fn25525(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
c=1
a=l1-c
if base.B2i32(uint32(a)<=8)&(int32(base.Ui32(int32(447))>>(uint(a)%32))&c)==0{Fn37790(m,9436744,9125777,8120,8575462)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{e=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[205]))))
f= *(*int32)(unsafe.Add(b,uint32(l0+e)))
return f
}
}
func Fn25541(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,c,g,h,b,d,e int32
if l1==0{goto a
}
a=l0
c=l1
b:g=int32(*(*uint8)(unsafe.Add(f,uint32(a))))
h=int32(*(*uint8)(unsafe.Add(f,uint32(g)+uint32(_consts[206]))))
if h!=0{goto c
}
e=0
d:return e
a:return 1
c:b=1
d=c-b
if d!=0{a=a+b
c=d
goto b
}
e=b
goto d
}
func Fn25623(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn18477(m,9419206)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17990(m,b,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
i= *_i32(a,uint32(l0))
Fn17985(m,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0))=c
return c
}
a:return 0
b:return 0
c:return 1
}
func Fn25626(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn18477(m,9376522)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17990(m,b,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
i= *_i32(a,uint32(l0))
Fn17985(m,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0))=c
return c
}
a:return 0
b:return 0
c:return 1
}
func Fn25627(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn18477(m,9390429)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17990(m,b,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
i= *_i32(a,uint32(l0))
Fn17985(m,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0))=c
return c
}
a:return 0
b:return 0
c:return 1
}
func Fn25628(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn18477(m,9409314)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17990(m,b,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
i= *_i32(a,uint32(l0))
Fn17985(m,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0))=c
return c
}
a:return 0
b:return 0
c:return 1
}
func Fn25629(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=b
if b==0{goto b
}
e=Fn18477(m,9384801)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17990(m,b,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
i= *_i32(a,uint32(l0))
Fn17985(m,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0))=c
return c
}
a:return 0
b:return 0
c:return 1
}
func Fn25659(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,c,f,g int32
if l2!=0{d= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+48)=d
e= *_i32(a,uint32(l2)+4)
c=e
}else{b=0
*_i32(a,uint32(l0)+48)=b
c=b
}
*_i32(a,uint32(l0)+52)=c
f= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+56)=f
g= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+60)=g
return
}
func Fn25706(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,c,i int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1))
if b!=0{goto b
}
c:c=0
*_i32(a,uint32(l1))=c
i=m.G0
m.G0=i+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+12)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn25724(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
if c!=0{*_i32(a,uint32(c))=b
}else{d= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+4)=b
}
if b!=0{*_i32(a,uint32(b)+4)=c
return
}
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e))=c
return
}
func Fn25771(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c int64
var d,e,f,b int32
*_i32(a,uint32(l0)+92)=l1
c= *_i64(a,uint32(l0)+560)
*_i64(a,uint32(l0)+560)=c+base.I64_extend_i32_u(l2)
d= *_i32(a,uint32(l0)+48)
if d==0{}else{e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+24)
if e!=f{}else{*_i32(a,uint32(l0)+48)=0
}
}
if uint32(l1-1)<3{b=l1
}else{b=0
}
return b
}
func Fn25787(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,X,a8,Y,a9,h,y,ba,bb,G,Z,aa,ab,bc,H,bd int32
var I,ac,ad,be,bf,J,ae,af,ag,bg,bh,ah,o,r,s,K int32
var ai,aj,p,ak,al,am,an,ao,bi,z,t,e,bj,u,bk,v int32
var bl,w,x,bm,ap,bn,A,bo,bp,bq,br,aq,bs,B,bt,bu int32
var bv,bw,ar,bx,C,by,bz,bA,bB,as,bC,D,bD,bE,bF,bG int32
var at,au,av,q,aw,ax,ay,az,aA,bH,bI,bJ,bK,bL,aB,b int32
var c,d,bM,aC,bN,aD,bO,aE,bP,aF,bQ,aG,bR,aH,bS,aI int32
var bT,aJ,bU,aK,bV,aL,bW,aM,bX,aN,bY,aO,bZ,aP,b0,aQ int32
var b1,aR,b2,aS,b3,aT,b4,aU,b5,L,E,N,f,aV,O,b6 int32
var j,i,b7,g,aW,b8,b9,aX,ca,cb,aY,cc,cd,aZ,ce,cf int32
var a0,cg,ch,a1,ci,cj,a2,a3,ck,cl,a4,a5,P,k,l,F int32
var cm,cn,Q,co,a6,cp,R,cq,cr,S,cs,ct,T,cu,cv,U int32
var cw,cx,V,cy,cz,n,a7 int32
if l2==0{goto c
}
W= *_i32(a,uint32(l0)+220)
X=768
a8=int32(*_u8(a,uint32(l0)+391))
if a8&32!=0{goto g
}
Y=base.B2i32(W&2048==0)
h:if Y==0{goto c
}
a9= *_i32(a,uint32(l0)+416)
h=0
if l1==h{goto i
}
y=a9^ -1
if 23<=uint32(l2){goto j
}
L=l1
E=l2
N=y
k:if 8<=uint32(E){goto l
}
k=L
l=E
F=N
m:if l==0{n=F
goto a
}
cm=int32(*_u8(a,uint32(k)))
cn= *_i32(a,uint32((cm^F)&255<<2)+uint32(_consts[207]))
Q=cn^int32(uint32(F)>>8)
if l==1{n=Q
goto a
}
co=int32(*_u8(a,uint32(k)+1))
a6=2
cp= *_i32(a,uint32((co^Q)&255<<(uint(a6)%32))+uint32(_consts[207]))
R=cp^int32(uint32(Q)>>8)
if l==a6{n=R
goto a
}
cq=int32(*_u8(a,uint32(k)+2))
cr= *_i32(a,uint32((cq^R)&255<<2)+uint32(_consts[207]))
S=cr^int32(uint32(R)>>8)
if l==3{n=S
goto a
}
cs=int32(*_u8(a,uint32(k)+3))
ct= *_i32(a,uint32((cs^S)&255<<2)+uint32(_consts[207]))
T=ct^int32(uint32(S)>>8)
if l==4{n=T
goto a
}
cu=int32(*_u8(a,uint32(k)+4))
cv= *_i32(a,uint32((cu^T)&255<<2)+uint32(_consts[207]))
U=cv^int32(uint32(T)>>8)
if l==5{n=U
goto a
}
cw=int32(*_u8(a,uint32(k)+5))
cx= *_i32(a,uint32((cw^U)&255<<2)+uint32(_consts[207]))
V=cx^int32(uint32(U)>>8)
if l==6{n=V
goto a
}
cy=int32(*_u8(a,uint32(k)+6))
cz= *_i32(a,uint32((cy^V)&255<<2)+uint32(_consts[207]))
n=cz^int32(uint32(V)>>8)
a:a7=n^ -1
n: *_i32(a,uint32(l0)+416)=a7
c:return
g:Y=base.B2i32(W&X!=X)
goto h
i:a7=0
goto n
j:if l1&3==0{o=l1
r=l2
s=y
goto b
}
ba=int32(*_u8(a,uint32(l1)))
bb= *_i32(a,uint32((ba^y)&255<<2)+uint32(_consts[207]))
G=bb^int32(uint32(y)>>8)
Z=1
aa=l1+Z
ab=l2-Z
if ab==0{goto d
}
if aa&3==0{goto d
}
bc=int32(*_u8(a,uint32(l1)+1))
H=2
bd= *_i32(a,uint32((bc^G)&255<<(uint(H)%32))+uint32(_consts[207]))
I=bd^int32(uint32(G)>>8)
ac=l1+H
ad=l2-H
if ad==0{goto e
}
if ac&3==0{goto e
}
be=int32(*_u8(a,uint32(l1)+2))
bf= *_i32(a,uint32((be^I)&255<<2)+uint32(_consts[207]))
J=bf^int32(uint32(I)>>8)
ae=3
af=l1+ae
ag=l2-ae
if ag==0{goto f
}
if af&3==0{goto f
}
bg=int32(*_u8(a,uint32(l1)+3))
bh= *_i32(a,uint32((bg^J)&255<<2)+uint32(_consts[207]))
ah=4
o=l1+ah
r=l2-ah
s=bh^int32(uint32(J)>>8)
b:K=base.I32_div_u_s(r,int32(20))
ai=K-1
if ai==0{goto o
}
aj=s
p=o
ak=h
al=h
am=h
an=h
ao=ai
p:bi= *_i32(a,uint32(p))
z=bi^aj
t=22
e=1020
bj= *_i32(a,uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[208]))
u=14
bk= *_i32(a,uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[209]))
v=6
bl= *_i32(a,uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[210]))
w=255
x=2
bm= *_i32(a,uint32(z&w<<(uint(x)%32))+uint32(_consts[211]))
ap=bj^(bk^(bl^bm))
bn= *_i32(a,uint32(p+16))
A=bn^an
bo= *_i32(a,uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[208]))
bp= *_i32(a,uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[209]))
bq= *_i32(a,uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[210]))
br= *_i32(a,uint32(A&w<<(uint(x)%32))+uint32(_consts[211]))
aq=bo^(bp^(bq^br))
bs= *_i32(a,uint32(p+12))
B=bs^am
bt= *_i32(a,uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[208]))
bu= *_i32(a,uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[209]))
bv= *_i32(a,uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[210]))
bw= *_i32(a,uint32(B&w<<(uint(x)%32))+uint32(_consts[211]))
ar=bt^(bu^(bv^bw))
bx= *_i32(a,uint32(p+8))
C=bx^ak
by= *_i32(a,uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[208]))
bz= *_i32(a,uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[209]))
bA= *_i32(a,uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[210]))
bB= *_i32(a,uint32(C&w<<(uint(x)%32))+uint32(_consts[211]))
as=by^(bz^(bA^bB))
bC= *_i32(a,uint32(p+4))
D=bC^al
bD= *_i32(a,uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[208]))
bE= *_i32(a,uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[209]))
bF= *_i32(a,uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[210]))
bG= *_i32(a,uint32(D&w<<(uint(x)%32))+uint32(_consts[211]))
at=bD^(bE^(bF^bG))
au=ao-1
if au!=0{aj=ap
p=p+20
ak=as
al=at
am=ar
an=aq
ao=au
goto p
}
av=20
q=o+K*av-av
aw=ap
ax=as
ay=at
az=ar
aA=aq
q:bH= *_i32(a,uint32(q)+16)
bI= *_i32(a,uint32(q)+12)
bJ= *_i32(a,uint32(q)+8)
bK= *_i32(a,uint32(q)+4)
bL= *_i32(a,uint32(q))
aB=bL^aw
b=8
c=255
d=2
bM= *_i32(a,uint32(aB&c<<(uint(d)%32))+uint32(_consts[207]))
aC=int32(uint32(aB)>>(uint(b)%32))^bM
bN= *_i32(a,uint32(aC&c<<(uint(d)%32))+uint32(_consts[207]))
aD=int32(uint32(aC)>>(uint(b)%32))^bN
bO= *_i32(a,uint32(aD&c<<(uint(d)%32))+uint32(_consts[207]))
aE=int32(uint32(aD)>>(uint(b)%32))^bO
bP= *_i32(a,uint32(aE&c<<(uint(d)%32))+uint32(_consts[207]))
aF=bK^(bP^ay)^int32(uint32(aE)>>(uint(b)%32))
bQ= *_i32(a,uint32(aF&c<<(uint(d)%32))+uint32(_consts[207]))
aG=int32(uint32(aF)>>(uint(b)%32))^bQ
bR= *_i32(a,uint32(aG&c<<(uint(d)%32))+uint32(_consts[207]))
aH=int32(uint32(aG)>>(uint(b)%32))^bR
bS= *_i32(a,uint32(aH&c<<(uint(d)%32))+uint32(_consts[207]))
aI=int32(uint32(aH)>>(uint(b)%32))^bS
bT= *_i32(a,uint32(aI&c<<(uint(d)%32))+uint32(_consts[207]))
aJ=bJ^(bT^ax)^int32(uint32(aI)>>(uint(b)%32))
bU= *_i32(a,uint32(aJ&c<<(uint(d)%32))+uint32(_consts[207]))
aK=int32(uint32(aJ)>>(uint(b)%32))^bU
bV= *_i32(a,uint32(aK&c<<(uint(d)%32))+uint32(_consts[207]))
aL=int32(uint32(aK)>>(uint(b)%32))^bV
bW= *_i32(a,uint32(aL&c<<(uint(d)%32))+uint32(_consts[207]))
aM=int32(uint32(aL)>>(uint(b)%32))^bW
bX= *_i32(a,uint32(aM&c<<(uint(d)%32))+uint32(_consts[207]))
aN=bI^(bX^az)^int32(uint32(aM)>>(uint(b)%32))
bY= *_i32(a,uint32(aN&c<<(uint(d)%32))+uint32(_consts[207]))
aO=int32(uint32(aN)>>(uint(b)%32))^bY
bZ= *_i32(a,uint32(aO&c<<(uint(d)%32))+uint32(_consts[207]))
aP=int32(uint32(aO)>>(uint(b)%32))^bZ
b0= *_i32(a,uint32(aP&c<<(uint(d)%32))+uint32(_consts[207]))
aQ=int32(uint32(aP)>>(uint(b)%32))^b0
b1= *_i32(a,uint32(aQ&c<<(uint(d)%32))+uint32(_consts[207]))
aR=bH^(b1^aA)^int32(uint32(aQ)>>(uint(b)%32))
b2= *_i32(a,uint32(aR&c<<(uint(d)%32))+uint32(_consts[207]))
aS=int32(uint32(aR)>>(uint(b)%32))^b2
b3= *_i32(a,uint32(aS&c<<(uint(d)%32))+uint32(_consts[207]))
aT=int32(uint32(aS)>>(uint(b)%32))^b3
b4= *_i32(a,uint32(aT&c<<(uint(d)%32))+uint32(_consts[207]))
aU=int32(uint32(aT)>>(uint(b)%32))^b4
b5= *_i32(a,uint32(aU&c<<(uint(d)%32))+uint32(_consts[207]))
L=q+20
E=r+K*-20
N=int32(uint32(aU)>>(uint(b)%32))^b5
goto k
d:o=aa
r=ab
s=G
goto b
e:o=ac
r=ad
s=I
goto b
f:o=af
r=ag
s=J
goto b
o:q=o
aw=s
ax=h
ay=h
az=h
aA=h
goto q
l:f=L
aV=E
O=N
r:b6=int32(*_u8(a,uint32(f)))
j=255
i=2
b7= *_i32(a,uint32((b6^O)&j<<(uint(i)%32))+uint32(_consts[207]))
g=8
aW=b7^int32(uint32(O)>>(uint(g)%32))
b8=int32(*_u8(a,uint32(f+1)))
b9= *_i32(a,uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[207]))
aX=int32(uint32(aW)>>(uint(g)%32))^b9
ca=int32(*_u8(a,uint32(f+i)))
cb= *_i32(a,uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[207]))
aY=int32(uint32(aX)>>(uint(g)%32))^cb
cc=int32(*_u8(a,uint32(f+3)))
cd= *_i32(a,uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[207]))
aZ=int32(uint32(aY)>>(uint(g)%32))^cd
ce=int32(*_u8(a,uint32(f+4)))
cf= *_i32(a,uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[207]))
a0=int32(uint32(aZ)>>(uint(g)%32))^cf
cg=int32(*_u8(a,uint32(f+5)))
ch= *_i32(a,uint32((cg^a0)&j<<(uint(i)%32))+uint32(_consts[207]))
a1=int32(uint32(a0)>>(uint(g)%32))^ch
ci=int32(*_u8(a,uint32(f+6)))
cj= *_i32(a,uint32((ci^a1)&j<<(uint(i)%32))+uint32(_consts[207]))
a2=int32(uint32(a1)>>(uint(g)%32))^cj
a3=7
ck=int32(*_u8(a,uint32(f+a3)))
cl= *_i32(a,uint32((ck^a2)&j<<(uint(i)%32))+uint32(_consts[207]))
a4=int32(uint32(a2)>>(uint(g)%32))^cl
a5=f+g
P=aV-g
if uint32(a3)<uint32(P){f=a5
aV=P
O=a4
goto r
}
k=a5
l=P
F=a4
goto m
}
func Fn25790(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,c,d int32
if l0==0{goto a
}
if l1==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l1)))
if a==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=0
Fn25791(m,l0,a,65535,-1)
b=m.M
c=m.ExcPending
if c!=0{goto b
}
base.MemoryFill(m,a,int32(0),int32(276))
Fn25824(m,l0,a)
b=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn25795(m*base.Module,l0 int32)int32{var a float64
var b,c int32
a=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(l0)),float64(0.5)))
if base.F64_ge(a,float64(-2.147483648e+09))!=0{b=base.I32_trunc_sat_f64_s(a)
}else{b=0
}
if base.F64_le(a,float64(2.147483647e+09))!=0{c=b
}else{c=0
}
return c
}
func Fn25830(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,e,c,f int32
a=Fn25788(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+828))=8192
*(*int32)(unsafe.Add(b,uint32(a)+216))=32768
e= *(*int32)(unsafe.Add(b,uint32(a)+220))
*(*int32)(unsafe.Add(b,uint32(a)+220))=e|3145728
c=0
Fn25838(m,a,c,c)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn25838(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a: *_i32(a,uint32(l0)+196)=l1
if l2!=0{goto c
}
b=16658
d: *_i32(a,uint32(l0)+192)=b
c= *_i32(a,uint32(l0)+188)
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+480)=0
goto b
c:b=l2
goto d
e: *_i32(a,uint32(l0)+188)=0
Fn25808(m,l0,8908608)
a=m.M
d=m.ExcPending
if d==0{goto f
}
return
}
func Fn25839(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+220)
if b&64==0{*_i32(a,uint32(l0)+220)=b|16384
d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=d|1024
goto b
}
Fn25815(m,l0,8702279)
a=m.M
c=m.ExcPending
if c==0{return
}
return
}
func Fn25840(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+220)
if b&64==0{*_i32(a,uint32(l0)+220)=b|16384
d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=d|33558528
goto b
}
Fn25815(m,l0,8702279)
a=m.M
c=m.ExcPending
if c==0{return
}
return
}
func Fn25841(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+220)
if b&64==0{*_i32(a,uint32(l0)+220)=b|16384
d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=d|20480
goto b
}
Fn25815(m,l0,8702279)
a=m.M
c=m.ExcPending
if c==0{return
}
return
}
func Fn25925(m*base.Module)int32{b:=m.M
var a,d int32
var c int64
a=Fn38022(m,164)
b=m.M
if a!=0{base.MemoryFill(m,a+20,int32(0),int32(144))
d=2
*(*uint16)(unsafe.Add(b,uint32(a)+80))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)+76))=131074
*(*int32)(unsafe.Add(b,uint32(a)+16))=1
c=0
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
}else{}
return a
}
func Fn25952(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
_=e
c=m.G0
b=c-16
m.G0=b
if l0==0{goto a
}
d=int32(*_u8(a,uint32(l0)))
if d!=0{goto a
}
*_i32(a,uint32(b)+12)=l2
e=Fn37964(m,l0,256,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g=0
*_u8(a,uint32(l0)+255)=uint8(g)
a:m.G0=b+16
return
b:return
}
func Fn26084(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,b,h,i,j,d int32
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(c))
if e!=0{goto a
}
b=c
b:h= *_i32(a,uint32(b)+40)
if h!=0{goto c
}
d=b
d:Fn38023(m,d)
a=m.M
return
a:Fn26094(m,c+4)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0)+4)
b=g
goto b
}
e:return
c:Fn26094(m,b+44)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
j= *_i32(a,uint32(l0)+4)
d=j
goto d
}
func Fn26098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=l3
Fn26097(m,l0,l1,l2,l3)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+208)
if e!=0{goto b
}
m.G0=b+16
return
a:return
b:f= *_i32(a,uint32(l0))
Fn14365(m,l0+212,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn26110(m*base.Module,l0 int32)int32{a:=m.M
var e,b,q,h,i,j,k,c,d,r,l,s,f,g,n,t int32
var u,o int32
var p int64
e=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(8)))
b=Fn38022(m,e)
a=m.M
if b==0{goto a
}
q=int32(*_u8(a,uint32(b-4)))
if q&3==0{goto a
}
if e==0{goto a
}
base.MemoryFill(m,b,int32(0),e)
a:if b!=0{goto e
}
o=0
f:return o
e:if l0!=0{goto g
}
h:o=b
goto f
g:h=4
i=0
if l0==i{c=i
goto c
}
p=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(h)
j=base.I32_wrap_i64(p)
if uint32(l0|h)<65536{c=j
goto c
}
if base.I32_wrap_i64(int64(uint64(p)>>32))!=0{goto i
}
k=j
j:c=k
c:d=Fn38022(m,c)
a=m.M
if d==0{goto b
}
r=int32(*_u8(a,uint32(d-4)))
if r&3==0{goto b
}
if c==0{goto b
}
base.MemoryFill(m,d,int32(0),c)
b: *_i32(a,uint32(b)+4)=d
if d==0{goto k
}
*_i32(a,uint32(b))=l0
goto h
i:k= -1
goto j
k:l=0
if b!=0{goto l
}
m:return 0
l:s= *_i32(a,uint32(b)+4)
if s==0{goto d
}
f=l
g=l
n:n= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(b))
if uint32(t)<=uint32(f){goto o
}
u= *_i32(a,uint32(n+g))
Fn26109(m,u)
a=m.M
f=f+1
g=g+4
goto n
d:Fn38023(m,b)
a=m.M
goto m
o:Fn38023(m,n)
a=m.M
goto d
}
func Fn26210(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,d,b,e,f,h int32
c= *_i32(a,uint32(l1))
if c!=0{g= *_i32(a,uint32(c-4))
Fn38023(m,g)
a=m.M
}else{}
d=0
*_i32(a,uint32(l1))=d
b=d
for{if b==12{break
}
e=l0+b
f= *_i32(a,uint32(e))
if f!=0{h= *_i32(a,uint32(f-4))
Fn38023(m,h)
a=m.M
}else{}
*_i32(a,uint32(e))=0
b=b+4
continue
break
}
return
}
func Fn26218(m*base.Module,l0 int32){a:=m.M
var t,u,v,i,w,e,j,f,k,b,x,c,g,y,d,h int32
var l,n,z,A,o,p,B,C,q,r,D,E,F,G,H int32
var s int64
t=m.G0
u=m.G4
if t-u<65536{goto b
}
v=m.G0
m.G0=v-32
i= *_i32(a,uint32(l0)+520)
if i!=0{goto c
}
d:e=0
j= *_i32(a,uint32(l0)+uint32(_consts[212]))
if e<j{goto e
}
f=e
f:k=l0+15912
b=e
g:x= *_i32(a,uint32(l0)+uint32(_consts[213]))
if x<=b{goto h
}
d=k
h=f
i:if h==0{goto a
}
l= *_i32(a,uint32(d))
if l==0{goto a
}
n=b<<2
z= *_i32(a,uint32(l+n))
Fn26114(m,z)
a=m.M
A= *_i32(a,uint32(d))
*_i32(a,uint32(A+n))=0
d=d+4
h=h-1
goto i
b:base.Wasm_trap_unreachable()
for{}
j:H=m.G0
m.G0=H+32
return
c:m.T0[i].(func(*base.Module,int32))(m,l0+468)
a=m.M
w=m.ExcPending
if w==0{goto d
}
return
e:f=j
goto f
k:F= *_i32(a,uint32(l0)+uint32(_consts[214]))
Fn26114(m,F)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[214]))=0
G= *_i32(a,uint32(l0)+uint32(_consts[215]))
Fn26114(m,G)
a=m.M
s=0
*_i64(a,uint32(l0)+uint32(_consts[213]))=s
*_i64(a,uint32(l0)+uint32(_consts[215]))=s
goto j
h:c=k
g=f
l:if g==0{goto k
}
y= *_i32(a,uint32(c))
Fn26114(m,y)
a=m.M
*_i32(a,uint32(c))=0
c=c+4
g=g-1
goto l
m:o= *_i32(a,uint32(l0)+uint32(_consts[214]))
if o!=0{goto n
}
o:q= *_i32(a,uint32(l0)+uint32(_consts[215]))
if q!=0{goto p
}
q:b=b+1
goto g
a:goto m
n:p=b<<2
B= *_i32(a,uint32(o+p))
Fn26114(m,B)
a=m.M
C= *_i32(a,uint32(l0)+uint32(_consts[214]))
*_i32(a,uint32(C+p))=0
goto o
p:r=b<<2
D= *_i32(a,uint32(q+r))
Fn26114(m,D)
a=m.M
E= *_i32(a,uint32(l0)+uint32(_consts[215]))
*_i32(a,uint32(E+r))=0
goto q
}
func Fn26368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
if l1&1==0{}else{b= *_i32(a,uint32(l0)+uint32(_consts[216]))
if b==0{}else{c= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=c+1
}
}
if l2&1==0{}else{d= *_i32(a,uint32(l0)+uint32(_consts[217]))
if d==0{}else{e= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=e+1
}
}
return
}
func Fn26441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var e,d int64
a=l0
b=0
for{if base.B2i32(b==16)==0{e=int64(*(*uint8)(unsafe.Add(c,uint32(b+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(c,uint32(a)+8))=d
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var e,d int64
a=l0
b=0
for{if base.B2i32(b==8)==0{e=int64(*(*uint8)(unsafe.Add(c,uint32(b+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(c,uint32(a)+8))=d
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var e,d int64
a=l0
b=0
for{if base.B2i32(b==32)==0{e=int64(*(*uint8)(unsafe.Add(c,uint32(b+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(c,uint32(a)+8))=d
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var e,d int64
a=l0
b=0
for{if base.B2i32(b==4)==0{e=int64(*(*uint8)(unsafe.Add(c,uint32(b+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(c,uint32(a)+8))=d
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var a,b int32
var c int64
a=l0
b=16
for{if b!=0{c= -9187201950435737472
*(*int64)(unsafe.Add(d,uint32(a)+8))=c
*(*int64)(unsafe.Add(d,uint32(a)))=c
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var a,b int32
var c int64
a=l0
b=8
for{if b!=0{c= -9187201950435737472
*(*int64)(unsafe.Add(d,uint32(a)+8))=c
*(*int64)(unsafe.Add(d,uint32(a)))=c
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var a,b int32
var c int64
a=l0
b=32
for{if b!=0{c= -9187201950435737472
*(*int64)(unsafe.Add(d,uint32(a)+8))=c
*(*int64)(unsafe.Add(d,uint32(a)))=c
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var a,b int32
var c int64
a=l0
b=4
for{if b!=0{c= -9187201950435737472
*(*int64)(unsafe.Add(d,uint32(a)+8))=c
*(*int64)(unsafe.Add(d,uint32(a)))=c
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var a,b int32
var c int64
a=l0
b=64
for{if b!=0{c= -9187201950435737472
*(*int64)(unsafe.Add(d,uint32(a)+8))=c
*(*int64)(unsafe.Add(d,uint32(a)))=c
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26778(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a int32
if uint32(l0-91)<=88{c=int32(*(*int16)(unsafe.Add(b,uint32(l0<<1)+uint32(_consts[218]))))
return c
}
if uint32(l0-181)<=88{d=int32(*(*int16)(unsafe.Add(b,uint32((270-l0)<<1)+uint32(_consts[219]))))
a=d
}else{a=1
}
return a
}
func Fn26790(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,a int32
b=0
if 7<uint32((l1-1)&255){a=b
}else{c= *(*int32)(unsafe.Add(d,uint32(l0+l1<<2+216)))
if c== -1{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(l0+c<<2+396)))
a=e
}
}
return a
}
func Fn26813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,z,A,i,B,j,C,k,D,l,E,F,G,f,c,H int32
var I,n,J,o,K,p,L,q,N,O,P,g,d,Q,R,r int32
var S,s,T,t,U,u,V,W,X,h,e,Y,Z,v,aa,w int32
var ab,x,ac,y,ad,ae,af int32
b=0
for{if b!=4{z=int32(*_u8(a,uint32(l3)))
A=int32(*_u8(a,uint32(l2)))
i=b+(l0-l1<<1)
B=int32(*_u8(a,uint32(i)))
j=b+(l0-l1)
C=int32(*_u8(a,uint32(j)))
k=l0+b
D=int32(*_u8(a,uint32(k)))
l=b+(l0+l1)
E=int32(*_u8(a,uint32(l)))
F=Fn26810(m,z,A,B,C,D,E)
a=m.M
G=int32(*_u8(a,uint32(l4)))
Fn26811(m,F,G,i,j,k,l)
a=m.M
b=b+1
continue
}
break
break
}
f=l0+4
c=0
for{if c!=4{H=int32(*_u8(a,uint32(l3)))
I=int32(*_u8(a,uint32(l2)))
n=c+(f-l1<<1)
J=int32(*_u8(a,uint32(n)))
o=c+(f-l1)
K=int32(*_u8(a,uint32(o)))
p=f+c
L=int32(*_u8(a,uint32(p)))
q=c+(f+l1)
N=int32(*_u8(a,uint32(q)))
O=Fn26810(m,H,I,J,K,L,N)
a=m.M
P=int32(*_u8(a,uint32(l4)))
Fn26811(m,O,P,n,o,p,q)
a=m.M
c=c+1
continue
}
break
break
}
g=l0+8
d=0
for{if d!=4{Q=int32(*_u8(a,uint32(l3)))
R=int32(*_u8(a,uint32(l2)))
r=d+(g-l1<<1)
S=int32(*_u8(a,uint32(r)))
s=d+(g-l1)
T=int32(*_u8(a,uint32(s)))
t=g+d
U=int32(*_u8(a,uint32(t)))
u=d+(g+l1)
V=int32(*_u8(a,uint32(u)))
W=Fn26810(m,Q,R,S,T,U,V)
a=m.M
X=int32(*_u8(a,uint32(l4)))
Fn26811(m,W,X,r,s,t,u)
a=m.M
d=d+1
continue
}
break
break
}
h=l0+12
e=0
for{if e!=4{Y=int32(*_u8(a,uint32(l3)))
Z=int32(*_u8(a,uint32(l2)))
v=e+(h-l1<<1)
aa=int32(*_u8(a,uint32(v)))
w=e+(h-l1)
ab=int32(*_u8(a,uint32(w)))
x=h+e
ac=int32(*_u8(a,uint32(x)))
y=e+(h+l1)
ad=int32(*_u8(a,uint32(y)))
ae=Fn26810(m,Y,Z,aa,ab,ac,ad)
a=m.M
af=int32(*_u8(a,uint32(l4)))
Fn26811(m,ae,af,v,w,x,y)
a=m.M
e=e+1
continue
}
break
break
}
return
}
func Fn26822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,b,ax,ay,f,k,l,n,o,p,q,r,s,t,u,v int32
var az,aA,aB,w,x,y,z,A,c,aC,aD,g,B,C,D,E int32
var F,G,H,I,J,K,L,aE,aF,aG,N,O,P,Q,R,d int32
var aH,aI,h,S,T,U,V,W,X,Y,Z,aa,ab,ac,aJ,aK int32
var aL,ad,ae,af,ag,ah,e,aM,aN,i,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,aO,aP,aQ,at,au,av,aw int32
j=0
b=j
for{if b!=4{ax=int32(*_u8(a,uint32(l3)))
ay=int32(*_u8(a,uint32(l2)))
f=b+(l0+l1*-3)
k=int32(*_u8(a,uint32(f)))
l=f+l1
n=int32(*_u8(a,uint32(l)))
o=l1+l
p=int32(*_u8(a,uint32(o)))
q=l1+o
r=int32(*_u8(a,uint32(q)))
s=l1+q
t=int32(*_u8(a,uint32(s)))
u=l1+s
v=int32(*_u8(a,uint32(u)))
az=Fn26818(m,ax,ay,k,n,p,r,t,v)
a=m.M
aA=int32(*_u8(a,uint32(l4)))
aB=Fn26819(m,k,n,p,r,t,v)
a=m.M
w=u+(j-l1<<2)
x=l1+w
y=l1+x
z=l1+y
Fn26820(m,az,aA,aB,f,w,x,y,z,l1+z)
a=m.M
b=b+1
continue
}
break
break
}
A=0
c=A
for{if c!=4{aC=int32(*_u8(a,uint32(l3)))
aD=int32(*_u8(a,uint32(l2)))
g=c+(l0+4+l1*-3)
B=int32(*_u8(a,uint32(g)))
C=g+l1
D=int32(*_u8(a,uint32(C)))
E=l1+C
F=int32(*_u8(a,uint32(E)))
G=l1+E
H=int32(*_u8(a,uint32(G)))
I=l1+G
J=int32(*_u8(a,uint32(I)))
K=l1+I
L=int32(*_u8(a,uint32(K)))
aE=Fn26818(m,aC,aD,B,D,F,H,J,L)
a=m.M
aF=int32(*_u8(a,uint32(l4)))
aG=Fn26819(m,B,D,F,H,J,L)
a=m.M
N=K+(A-l1<<2)
O=l1+N
P=l1+O
Q=l1+P
Fn26820(m,aE,aF,aG,g,N,O,P,Q,l1+Q)
a=m.M
c=c+1
continue
}
break
break
}
R=0
d=R
for{if d!=4{aH=int32(*_u8(a,uint32(l3)))
aI=int32(*_u8(a,uint32(l2)))
h=d+(l0+8+l1*-3)
S=int32(*_u8(a,uint32(h)))
T=h+l1
U=int32(*_u8(a,uint32(T)))
V=l1+T
W=int32(*_u8(a,uint32(V)))
X=l1+V
Y=int32(*_u8(a,uint32(X)))
Z=l1+X
aa=int32(*_u8(a,uint32(Z)))
ab=l1+Z
ac=int32(*_u8(a,uint32(ab)))
aJ=Fn26818(m,aH,aI,S,U,W,Y,aa,ac)
a=m.M
aK=int32(*_u8(a,uint32(l4)))
aL=Fn26819(m,S,U,W,Y,aa,ac)
a=m.M
ad=ab+(R-l1<<2)
ae=l1+ad
af=l1+ae
ag=l1+af
Fn26820(m,aJ,aK,aL,h,ad,ae,af,ag,l1+ag)
a=m.M
d=d+1
continue
}
break
break
}
ah=0
e=ah
for{if e!=4{aM=int32(*_u8(a,uint32(l3)))
aN=int32(*_u8(a,uint32(l2)))
i=e+(l0+12+l1*-3)
ai=int32(*_u8(a,uint32(i)))
aj=i+l1
ak=int32(*_u8(a,uint32(aj)))
al=l1+aj
am=int32(*_u8(a,uint32(al)))
an=l1+al
ao=int32(*_u8(a,uint32(an)))
ap=l1+an
aq=int32(*_u8(a,uint32(ap)))
ar=l1+ap
as=int32(*_u8(a,uint32(ar)))
aO=Fn26818(m,aM,aN,ai,ak,am,ao,aq,as)
a=m.M
aP=int32(*_u8(a,uint32(l4)))
aQ=Fn26819(m,ai,ak,am,ao,aq,as)
a=m.M
at=ar+(ah-l1<<2)
au=l1+at
av=l1+au
aw=l1+av
Fn26820(m,aO,aP,aQ,i,at,au,av,aw,l1+aw)
a=m.M
e=e+1
continue
}
break
break
}
return
}
func Fn26893(m*base.Module,l0 int32){a:=m.M
var c,f,b,d,g,e,h int32
if l0!=0{c= *_i32(a,uint32(l0)+20)
if c!=0{f= *_i32(a,uint32(c-4))
Fn38023(m,f)
a=m.M
}else{}
b=0
for{if b!=12{d= *_i32(a,uint32(l0+b))
if d!=0{g= *_i32(a,uint32(d-4))
Fn38023(m,g)
a=m.M
}else{}
b=b+4
continue
}
break
break
}
e= *_i32(a,uint32(l0)+28)
if e!=0{h= *_i32(a,uint32(e-4))
Fn38023(m,h)
a=m.M
}else{}
base.MemoryFill(m,l0,int32(0),int32(44))
}else{}
return
}
func Fn26927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,a int32
c=8
if l1==0{a=c
}else{if l2==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[220])))
if d!=0{a=1
}else{*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[221])))=l2
*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[222])))=l1
*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[223])))=l3
a=0
}
}
}
return a
}
func Fn26953(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d,f,g int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[220]))
if c==0{return 1
}
e= *_i32(a,uint32(c)+16)
d= *_i32(a,uint32(e))
f= *_i32(a,uint32(d)+uint32(_consts[224]))
*_i32(a,uint32(b))=f
g= *_i32(a,uint32(d)+uint32(_consts[225]))
*_i32(a,uint32(b)+4)=g
return 0
}
func Fn26954(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d,f,g int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[220]))
if c==0{return 1
}
e= *_i32(a,uint32(c)+16)
d= *_i32(a,uint32(e))
f= *_i32(a,uint32(d)+uint32(_consts[226]))
*_i32(a,uint32(b))=f
g= *_i32(a,uint32(d)+uint32(_consts[227]))
*_i32(a,uint32(b)+4)=g
return 0
}
func Fn26958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d,f int32
var g int64
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[220]))
if c==0{return 1
}
e= *_i32(a,uint32(c)+16)
d= *_i32(a,uint32(e))
f= *_i32(a,uint32(d)+uint32(_consts[228]))
*_i32(a,uint32(b))=f
g= *_i64(a,uint32(d)+uint32(_consts[229]))
*_i64(a,uint32(b)+4)=base.I64_rotl(g,int64(32))
return 0
}
func Fn26965(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d,f,g int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[220]))
if c==0{return 1
}
e= *_i32(a,uint32(c)+16)
d= *_i32(a,uint32(e))
f=int32(*_u8(a,uint32(d)+uint32(_consts[230])))
*_i32(a,uint32(b))=f
g=int32(*_u8(a,uint32(d)+uint32(_consts[231])))
*_i32(a,uint32(b)+4)=g
return 0
}
func Fn26973(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b int32
var a,c int64
b= *(*int32)(unsafe.Add(d,uint32(l1)))
a=base.I64_extend_i32_s(b)*base.I64_extend_i32_s(l0)+base.I64_extend_i32_s(b<<3-131072)
if a<0{c=0-int64(uint64(128-a)>>8)
}else{c=int64(uint64(a+128)>>8)
}
return base.I32_wrap_i64(c)
}
func Fn26974(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b int32
var a,c int64
b= *(*int32)(unsafe.Add(d,uint32(l1)+4))
a=base.I64_extend_i32_s(b)*base.I64_extend_i32_s(l0)+base.I64_extend_i32_s(b<<3-131072)
if a<0{c=0-int64(uint64(128-a)>>8)
}else{c=int64(uint64(a+128)>>8)
}
return base.I32_wrap_i64(c)
}
func Fn27000(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,f,d,g,h,e,i,j,k,b int32
c=0
f= *_i32(a,uint32(l3))
d=f+l2
g= *_i32(a,uint32(l0))
if d<g{b=c
}else{h= *_i32(a,uint32(l3)+4)
e=h+l1
i= *_i32(a,uint32(l0)+8)
if e<i{b=c
}else{j= *_i32(a,uint32(l0)+4)
if j<=d{b=c
}else{k= *_i32(a,uint32(l0)+12)
b=base.B2i32(e<k)
}
}
}
return b
}
func Fn27009(m*base.Module,l0 int32,l1 int32){f:=m.M
var g,c,d,a,b,h,e int32
g=0
*(*uint8)(unsafe.Add(f,uint32(l0)+uint32(_consts[232])))=uint8(g)
c=2
if l1<c{d=c
}else{d=4
}
a=l0+6861
b=d
for{if b!=0{h=0
*(*uint8)(unsafe.Add(f,uint32(a)))=uint8(h)
e=1
a=a+e
b=b-e
continue
}
break
break
}
return
}
func Fn27037(m*base.Module,l0 int32)int32{a:=m.M
var b,g,d,c,k,h,e,f,l,n,i,j int32
b= *_i32(a,uint32(l0)+16)
g=int32(*_u16(a,uint32(l0)+20))
d=int32(uint32(g&-256)>>1)+4
c=d<<16
k=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){h=0
}else{h=c
}
if uint32(b)<uint32(c){e=d
}else{e=g-d
}
f=15-(base.I32_clz(e)^31)
l=e<<(uint(f)%32)
*_u16(a,uint32(l0)+20)=uint16(l)
n=int32(*_u16(a,uint32(l0)+22))
i=n-f
*_u16(a,uint32(l0)+22)=uint16(i)
j=1
*_i32(a,uint32(l0)+16)=(b-h+j)<<(uint(f)%32)-j
if base.I32_extend16_s(i)<0{Fn27036(m,l0)
a=m.M
}else{}
return k
}
func Fn27038(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,s,t,k,l,n,o,u,v,b,f,c,g,d,h,i int32
var j,p,w,x,q,r int32
e=15-(base.I32_clz(l2)^31)
s=l2<<(uint(e)%32)
*_u16(a,uint32(l0)+20)=uint16(s)
t=int32(*_u16(a,uint32(l0)+22))
k=t-e
*_u16(a,uint32(l0)+22)=uint16(k)
l=1
*_i32(a,uint32(l0)+16)=(l1+l)<<(uint(e)%32)-l
if base.I32_extend16_s(k)<0{n=int32(*_i16(a,uint32(l0)+22))
o= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+16)
f=u
g=n
h=8-n
j=v
b=f
c=g
d=h
i=j
for{if d<0{break
}
if uint32(o)<=uint32(b){break
}
p=8
w=int32(*_u8(a,uint32(b)))
f=b+1
g=c+p
h=d-p
j=int32(int64(w<<(uint(d)%32))^int64(i))
b=f
c=g
d=h
i=j
continue
break
}
if uint32(o)<=uint32(b){x= *_i32(a,uint32(l0)+4)
q=16384
*_i32(a,uint32(l0)+4)=x-base.I32_extend16_s(c)+q
r=q
}else{r=c
}
*_u16(a,uint32(l0)+22)=uint16(r)
*_i32(a,uint32(l0)+16)=i
*_i32(a,uint32(l0)+12)=b
}else{}
return
}
func Fn27151(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,j,k,l,c,d,e int32
f=int32(*_u8(a,uint32(l0)+uint32(_consts[233])))
g=int32(*_u8(a,uint32(l0)+uint32(_consts[234])))
h=int32(*_u8(a,uint32(l0)+uint32(_consts[235])))
i=int32(*_u8(a,uint32(l0)+uint32(_consts[236])))
b=f+(g+(h+i))
j=int32(*_u8(a,uint32(l0)+uint32(_consts[237])))
k=int32(*_u8(a,uint32(l0)+uint32(_consts[238])))
l=int32(*_u8(a,uint32(l0)+uint32(_consts[239])))
c=j+(k+l)
if uint32(c)<=uint32(b){d=2
}else{d=0
}
if c==b{e=1
}else{e=d
}
return e
}
func Fn27197(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l1)+8)
if d!=e{b=c
}else{f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
if f!=g{b=c
}else{h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l1)+12)
if h!=i{b=c
}else{j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l1)+4)
b=base.B2i32(j==k)
}
}
}
return b
}
func Fn27208(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,c,d int32
a=int32(*(*uint16)(unsafe.Add(e,uint32(l0))))
b=int32(uint32(a)>>1)
c=(int32(uint32(a)>>12)^int32(uint32(a)>>3)^a^b)<<15|b
*(*uint16)(unsafe.Add(e,uint32(l0)))=uint16(c)
d= -1
return int32(int64(d<<(uint(l1)%32))^int64(d))&int32(uint32(c&65535)>>(uint(16-l1)%32))
}
func Fn27258(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27259(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27260(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27261(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+20))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27262(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+28))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27267(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+52))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27268(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+56))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27269(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+60))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27270(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+64))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27272(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+108))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27273(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+112))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27275(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+116))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27276(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+120))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27277(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+124))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27278(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+128))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27279(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+132))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27280(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+136))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27281(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+140))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27282(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+144))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27283(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+148))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27284(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+152))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27285(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+156))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27286(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+160))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27287(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+164))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27288(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+168))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27289(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+172))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27290(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+176))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27291(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+180))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27292(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+184))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27293(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+252))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27294(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+256))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27295(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+276))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27296(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+280))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27297(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+284))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27298(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+288))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27299(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+292))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27300(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+188))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27301(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+192))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27302(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+296))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27303(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+300))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27304(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+304))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27305(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+308))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27306(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+312))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27307(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+316))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27308(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+320))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27309(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+324))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27310(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+328))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27311(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+332))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27312(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+336))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27313(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+340))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27314(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+344))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27315(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+348))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27316(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+352))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27317(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+356))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27318(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+360))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27319(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+364))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27320(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+368))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27321(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+372))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27322(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+376))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27323(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+380))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27324(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+384))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27325(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+388))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27326(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+392))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27327(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+396))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27328(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+400))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27329(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+404))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27330(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+408))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27331(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+412))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27332(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+416))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27334(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+444))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27335(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+448))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27336(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+452))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27337(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+456))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27338(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+464))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27339(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+512))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27340(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+516))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27341(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+520))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27342(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*uint8)(unsafe.Add(b,uint32(a)+197))=uint8(e)
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27343(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+200))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27344(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+204))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27345(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+208))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27346(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+212))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27347(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+272))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27348(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+216))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27349(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+220))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27350(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+224))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27351(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+228))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27352(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+232))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27353(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+16))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27354(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+68))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27355(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+72))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27356(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+76))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27357(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+80))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27359(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+244))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27360(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+248))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27363(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+96))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27365(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+260))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27368(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+424))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27369(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+428))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27370(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+268))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27371(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+528))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27373(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+504))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27374(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+508))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27381(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+468))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27382(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+532))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27383(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+576))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27384(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+524))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27386(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+460))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27387(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+544))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27389(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+552))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27390(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+564))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27399(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+432))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27400(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+580))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27401(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+24))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27403(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+584))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27411(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+436))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27412(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+440))=e
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27431(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var a,e,b,c,d,f,g int32
a=0
if a<l1{e=l1
}else{e=a
}
b=l0
c=e
d=a
for{if c!=0{f= *(*int32)(unsafe.Add(h,uint32(b)))
g=f>>31
b=b+4
c=c-1
d=d+(f^g-g)
continue
}
break
break
}
return d
}
func Fn27432(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var a,e,b,c,d,f,g int32
a=0
if a<l1{e=l1
}else{e=a
}
b=l0
c=e
d=a
for{if c!=0{f=int32(*(*int16)(unsafe.Add(h,uint32(b))))
g=f>>31
b=b+2
c=c-1
d=d+(f^g-g)
continue
}
break
break
}
return d
}
func Fn27437(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,e,f,c,g,b,j,k int32
h= *_i32(a,uint32(l1)+uint32(_consts[240]))
i= *_i32(a,uint32(h)+140)
d=int32(16384)<<(uint(int32(uint32(i)>>3)&1)%32)
e=0
f=35
if uint64(2147418112-base.I64_extend_i32_u(f))<uint64(base.I64_extend_i32_u(d)){b=e
goto a
}
c=Fn38022(m,int32(int64(d)+int64(f)))
a=m.M
if c==0{b=e
goto a
}
g=(c+35)& -32
*_i32(a,uint32(g-4))=c
b=g
a: *_i32(a,uint32(l1)+uint32(_consts[241]))=b
if b==0{goto b
}
c:return
b:j= *_i32(a,uint32(l0)+44)
Fn26098(m,j,2,8863723,0)
a=m.M
k=m.ExcPending
if k==0{goto c
}
return
}
func Fn27493(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var l,b,i,c,e,f,j,n,a,o int32
var g,h,k int64
l=m.G0
b=l-16
m.G0=b
*(*int32)(unsafe.Add(d,uint32(b)+12))=0
g=base.I64_extend_i32_u(l0)
i=b+12
c= -1
e=Fn26906(m,g)
d=m.M
if 4294967295<uint64(g){a=c
}else{if 8<uint32(e){a=c
}else{if i==0{a=c
}else{if l1==0{a=c
}else{if uint32(l2)<uint32(e){a=c
}else{h=g
f=0
for{if f==e{break
}
k=int64(uint64(h)>>7)
if k==0{j=0
}else{j= -128
}
n=base.I32_wrap_i64(h)&127|j
*(*uint8)(unsafe.Add(d,uint32(l1+f)))=uint8(n)
h=k
f=f+1
continue
break
}
*(*int32)(unsafe.Add(d,uint32(i)))=e
a=0
}
}
}
}
}
o= *(*int32)(unsafe.Add(d,uint32(b)+12))
m.G0=b+16
return base.B2i32(a!=0)|base.B2i32(o!=l2)
}
func Fn27530(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,l,e,b,f,c,d,g,h int32
i= *_i32(a,uint32(l0)+4048)
j= *_i32(a,uint32(i))
k=int32(*_u16(a,uint32(j)+155))
l= *_i32(a,uint32(l0+k&7<<2)+uint32(_consts[242]))
if l!=0{goto c
}
e=int32(*_u8(a,uint32(l1)+uint32(_consts[243])))
if l2!=0{goto d
}
g=e
e:h=g&255
f:return h
c:h=0
goto f
d:b=e&255
f=3
switch b-11{case 0,1:c=f
goto a
case 2,3,4,5:goto g
case 6:goto h
case 7:goto i
default:}
if b==4{c=f
goto a
}
g:c=b
a:d=c
b:g=d
goto e
h:d=9
goto b
i:d=10
goto b
}
func Fn27553(m*base.Module,l0 int32,l1 int32,l2 float64)int32{a:=m.M
var g,p,h,d,q,r,b,c,i,e,f,s,j,k,l,t int32
var n,u,v,o int32
_=s
g=0
p= *_i32(a,uint32(l0)+uint32(_consts[244]))
h=int32(*_u8(a,uint32(l0)+uint32(_consts[245])))
d=Fn29486(m,l0,h,l1,float64(1),g)
a=m.M
q= *_i32(a,uint32(l0)+uint32(_consts[246]))
r= *_i32(a,uint32(l0)+uint32(_consts[247]))
b=r
c=q
for{if b<c{i=1
e=(b+c)>>(uint(i)%32)
f=Fn29486(m,l0,h,e,float64(1),0)
a=m.M
s=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(l2,base.F64_convert_i32_s(d)))<f)
if base.I32_trunc_sat_f64_s(base.F64_mul(l2,base.F64_convert_i32_s(d)))<f{j=e+i
}else{j=b
}
if base.I32_trunc_sat_f64_s(base.F64_mul(l2,base.F64_convert_i32_s(d)))<f{k=c
}else{k=e
}
b=j
c=k
continue
}
break
break
}
l=b-l1
t= *_i32(a,uint32(p)+8)
n=t*l1
u=base.I32_div_s(n,int32(100))
if u<g-l{v=base.I32_div_s(0-n,int32(100))
o=v
}else{o=l
}
return o
}
func Fn28062(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var s,b,q,e,f,g,h,i,j,c,t,u,v,k,d int32
var r,l,n,o,p,w,x int64
s=m.G0
b=s-16
m.G0=b
r=0
q=1
e=l4<<2
f=l2
g=l3
h=l0<<(uint(q)%32)
l=r
i=0
n=r
for{if base.B2i32(l5==i)==0{j=h
c=0
o=l
p=n
for{if base.B2i32(c==e)==0{t= *_i32(a,uint32(c+f))
u= *_i32(a,uint32(c+g))
v=int32(*_u16(a,uint32(j)))
k=t-u*v
if k<0{d=0-int32(uint32(2048-k)>>12)
}else{d=int32(uint32(k+2048)>>12)
}
j=j+2
c=c+4
o=o+base.I64_extend_i32_u(d*d)
p=p+base.I64_extend_i32_s(d)
continue
}
break
break
}
f=f+e
g=g+e
h=h+l1<<(uint(q)%32)
l=o
i=i+1
n=p
continue
}
break
break
}
*_i64(a,uint32(b))=l
*_i64(a,uint32(b+8))=n
w= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l7))=uint32(w)
x= *_i64(a,uint32(b))
*_u32(a,uint32(l6))=uint32(x)
m.G0=b+16
return
}
func Fn28202(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,k,r,l,n int32
var o,p,q,b,y,z,s,t int32
u=m.G0
d=u-16384
m.G0=d
e=128
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==e)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
k=128
r=0
l=l0
n=d
o=r
p=r
for{if base.B2i32(k==p)==0{q=o
b=0
for{if base.B2i32(k==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(n+b))))
s=y-z
t=s>>31
q=q+(s^t-t)
b=b+1
continue
}
break
break
}
l=l+l1
n=n+k
o=q
p=p+1
continue
}
break
break
}
m.G0=d+16384
return o
}
func Fn28208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u+ -8192
m.G0=d
e=128
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==64)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=128
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(64==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d- -8192
return n
}
func Fn28214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u+ -8192
m.G0=d
e=64
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==128)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=64
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(128==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d- -8192
return n
}
func Fn28220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,k,r,l,n int32
var o,p,q,b,y,z,s,t int32
u=m.G0
d=u-4096
m.G0=d
e=64
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==e)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
k=64
r=0
l=l0
n=d
o=r
p=r
for{if base.B2i32(k==p)==0{q=o
b=0
for{if base.B2i32(k==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(n+b))))
s=y-z
t=s>>31
q=q+(s^t-t)
b=b+1
continue
}
break
break
}
l=l+l1
n=n+k
o=q
p=p+1
continue
}
break
break
}
m.G0=d+4096
return o
}
func Fn28226(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-2048
m.G0=d
e=64
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==32)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=64
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(32==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+2048
return n
}
func Fn28304(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,d,e,f,g,h,i,a,v,w,j,x,q,r,k,l int32
var n,o,p,b,y,z,s,t int32
u=m.G0
d=u-1024
m.G0=d
e=64
f=d
g=l4
h=l2
i=0
for{if base.B2i32(i==16)==0{a=0
for{if base.B2i32(a==e)==0{v=int32(*(*uint8)(unsafe.Add(c,uint32(g+a))))
w=int32(*(*uint8)(unsafe.Add(c,uint32(a+h))))
j=1
x=int32(uint32(v+w+j)>>(uint(j)%32))
*(*uint8)(unsafe.Add(c,uint32(f+a)))=uint8(x)
a=a+j
continue
}
break
break
}
f=f+e
g=g+e
h=h+l3
i=i+1
continue
}
break
break
}
q=64
r=0
k=l0
l=d
n=r
o=r
for{if base.B2i32(16==o)==0{p=n
b=0
for{if base.B2i32(q==b)==0{y=int32(*(*uint8)(unsafe.Add(c,uint32(k+b))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(l+b))))
s=y-z
t=s>>31
p=p+(s^t-t)
b=b+1
continue
}
break
break
}
k=k+l1
l=l+q
n=p
o=o+1
continue
}
break
break
}
m.G0=d+1024
return n
}
func Fn28340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-4096
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=128
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==32)==0{a=0
j=64
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=128
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(32==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+4096
return p
}
func Fn28346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,t,d,u,f,g,h,i,a,j,z,A,k,B,l int32
var v,n,o,p,q,r,s,b,C,D,w,x int32
y=m.G0
e=y-4096
m.G0=e
t=int32(uint32(e)>>1)
d=1
u=64
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=t<<(uint(d)%32)
i=0
for{if base.B2i32(i==64)==0{a=0
j=32
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
l=64
v=0
n=1
o=l0<<(uint(n)%32)
p=t<<(uint(n)%32)
q=v
r=v
for{if base.B2i32(l==r)==0{s=q
b=0
for{if base.B2i32(b==l)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(p+b))))
w=C-D
x=w>>31
s=w^x-x+s
b=b+2
continue
}
break
break
}
o=o+l1<<(uint(n)%32)
p=p+l
q=s
r=r+1
continue
}
break
break
}
m.G0=e+4096
return q
}
func Fn28352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var z,e,s,t,d,u,f,g,h,i,a,j,A,B,k,C int32
var v,l,w,n,o,p,q,r,b,D,E,x,y int32
z=m.G0
e=z-2048
m.G0=e
s=int32(uint32(e)>>1)
t=32
d=1
u=64
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==t)==0{a=0
j=t
for{if j!=0{A=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
B=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
C=int32(uint32(A+B+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(C)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
v=0
l=1
w=64
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=v
q=v
for{if base.B2i32(32==q)==0{r=p
b=0
for{if base.B2i32(b==w)==0{D=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
E=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
x=D-E
y=x>>31
r=x^y-y+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+w
p=r
q=q+1
continue
}
break
break
}
m.G0=e+2048
return p
}
func Fn28358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-1024
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=64
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==16)==0{a=0
j=32
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=64
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(16==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+1024
return p
}
func Fn28364(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,t,d,u,f,g,h,i,a,j,z,A,k,B,l int32
var v,n,o,p,q,r,s,b,C,D,w,x int32
y=m.G0
e=y-1024
m.G0=e
t=int32(uint32(e)>>1)
d=1
u=32
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=t<<(uint(d)%32)
i=0
for{if base.B2i32(i==32)==0{a=0
j=16
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
l=32
v=0
n=1
o=l0<<(uint(n)%32)
p=t<<(uint(n)%32)
q=v
r=v
for{if base.B2i32(l==r)==0{s=q
b=0
for{if base.B2i32(b==l)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(p+b))))
w=C-D
x=w>>31
s=w^x-x+s
b=b+2
continue
}
break
break
}
o=o+l1<<(uint(n)%32)
p=p+l
q=s
r=r+1
continue
}
break
break
}
m.G0=e+1024
return q
}
func Fn28370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var z,e,s,t,d,u,f,g,h,i,a,j,A,B,k,C int32
var v,l,w,n,o,p,q,r,b,D,E,x,y int32
z=m.G0
e=z-512
m.G0=e
s=int32(uint32(e)>>1)
t=16
d=1
u=32
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==t)==0{a=0
j=t
for{if j!=0{A=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
B=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
C=int32(uint32(A+B+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(C)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
v=0
l=1
w=32
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=v
q=v
for{if base.B2i32(16==q)==0{r=p
b=0
for{if base.B2i32(b==w)==0{D=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
E=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
x=D-E
y=x>>31
r=x^y-y+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+w
p=r
q=q+1
continue
}
break
break
}
m.G0=e+512
return p
}
func Fn28376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-256
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=32
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==8)==0{a=0
j=16
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=32
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(8==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+256
return p
}
func Fn28380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,t,d,u,f,g,h,i,a,j,z,A,k,B,l int32
var v,n,o,p,q,r,s,b,C,D,w,x int32
y=m.G0
e=y-256
m.G0=e
t=int32(uint32(e)>>1)
d=1
u=16
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=t<<(uint(d)%32)
i=0
for{if base.B2i32(i==16)==0{a=0
j=8
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
l=16
v=0
n=1
o=l0<<(uint(n)%32)
p=t<<(uint(n)%32)
q=v
r=v
for{if base.B2i32(l==r)==0{s=q
b=0
for{if base.B2i32(b==l)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(p+b))))
w=C-D
x=w>>31
s=w^x-x+s
b=b+2
continue
}
break
break
}
o=o+l1<<(uint(n)%32)
p=p+l
q=s
r=r+1
continue
}
break
break
}
m.G0=e+256
return q
}
func Fn28386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var z,e,s,t,d,u,f,g,h,i,a,j,A,B,k,C int32
var v,l,w,n,o,p,q,r,b,D,E,x,y int32
z=m.G0
e=z-128
m.G0=e
s=int32(uint32(e)>>1)
t=8
d=1
u=16
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==t)==0{a=0
j=t
for{if j!=0{A=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
B=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
C=int32(uint32(A+B+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(C)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
v=0
l=1
w=16
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=v
q=v
for{if base.B2i32(8==q)==0{r=p
b=0
for{if base.B2i32(b==w)==0{D=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
E=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
x=D-E
y=x>>31
r=x^y-y+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+w
p=r
q=q+1
continue
}
break
break
}
m.G0=e+128
return p
}
func Fn28405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-512
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=16
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==32)==0{a=0
j=8
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=16
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(32==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+512
return p
}
func Fn28410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-512
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=64
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==8)==0{a=0
j=32
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=64
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(8==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+512
return p
}
func Fn28413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-2048
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=32
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==64)==0{a=0
j=16
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=32
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(64==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+2048
return p
}
func Fn28418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-2048
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=128
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==16)==0{a=0
j=64
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=128
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(16==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+2048
return p
}
func Fn28428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=128
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=128
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=128
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(64==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=128
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(64==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28431(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=64
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(128==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=64
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(128==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,e,f,g,h,i,j,k,b,C,v,D,E,w,x int32
var l,y,n,o,p,q,r,s,t,c,F,z,G,H,A,B int32
if l7==0{d=64
u=0
e=l0
f=l2
g=l4
h=l5
i=u
j=u
for{if base.B2i32(d==j)==0{k=i
b=0
for{if base.B2i32(d==b)==0{C=int32(*_u8(a,uint32(g+b)))
v=int32(*_u8(a,uint32(h+b)))
D=int32(*_u8(a,uint32(f+b)))
E=int32(*_u8(a,uint32(e+b)))
w=((C*(64-v)+D*v)<<10+32768)>>16-E
x=w>>31
k=k+(w^x-x)
b=b+1
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+d
h=h+l6
i=k
j=j+1
continue
}
break
break
}
return i
}
l=64
y=0
n=l0
o=l4
p=l2
q=l5
r=y
s=y
for{if base.B2i32(l==s)==0{t=r
c=0
for{if base.B2i32(l==c)==0{F=int32(*_u8(a,uint32(p+c)))
z=int32(*_u8(a,uint32(q+c)))
G=int32(*_u8(a,uint32(o+c)))
H=int32(*_u8(a,uint32(n+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
t=t+(A^B-B)
c=c+1
continue
}
break
break
}
n=n+l1
o=o+l
p=p+l3
q=q+l6
r=t
s=s+1
continue
}
break
break
}
return r
}
func Fn28433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=64
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(32==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=64
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(32==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var s,t,d,e,f,g,h,i,j,b,C,u,D,E,v,w int32
var x,y,k,l,n,o,p,q,r,c,F,z,G,H,A,B int32
if l7==0{s=64
t=0
d=l0
e=l2
f=l4
g=l5
h=t
i=t
for{if base.B2i32(16==i)==0{j=h
b=0
for{if base.B2i32(s==b)==0{C=int32(*_u8(a,uint32(f+b)))
u=int32(*_u8(a,uint32(g+b)))
D=int32(*_u8(a,uint32(e+b)))
E=int32(*_u8(a,uint32(d+b)))
v=((C*(64-u)+D*u)<<10+32768)>>16-E
w=v>>31
j=j+(v^w-w)
b=b+1
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+s
g=g+l6
h=j
i=i+1
continue
}
break
break
}
return h
}
x=64
y=0
k=l0
l=l4
n=l2
o=l5
p=y
q=y
for{if base.B2i32(16==q)==0{r=p
c=0
for{if base.B2i32(x==c)==0{F=int32(*_u8(a,uint32(n+c)))
z=int32(*_u8(a,uint32(o+c)))
G=int32(*_u8(a,uint32(l+c)))
H=int32(*_u8(a,uint32(k+c)))
A=((F*(64-z)+G*z)<<10+32768)>>16-H
B=A>>31
r=r+(A^B-B)
c=c+1
continue
}
break
break
}
k=k+l1
l=l+x
n=n+l3
o=o+l6
p=r
q=q+1
continue
}
break
break
}
return p
}
func Fn28451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=256
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(128==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=256
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(128==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=256
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(64==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=256
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(64==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,y,d,g,h,i,j,k,l,n,o,b,z,G,H,I int32
var A,B,p,C,e,q,r,s,t,u,v,w,x,c,D,J int32
var K,L,E,F int32
if l7==0{f=128
y=0
d=1
g=l0<<(uint(d)%32)
h=l2<<(uint(d)%32)
i=l4<<(uint(d)%32)
j=y
k=l5
l=y
for{if base.B2i32(f==l)==0{n=k
o=j
b=0
for{if base.B2i32(b==f)==0{z=int32(*_u8(a,uint32(n)))
G=int32(*_u16(a,uint32(h+b)))
H=int32(*_u16(a,uint32(i+b)))
I=int32(*_u16(a,uint32(g+b)))
A=int32(uint32(z*G+H*(64-z)+32)>>6)&65535-I
B=A>>31
n=n+1
o=A^B-B+o
b=b+2
continue
}
break
break
}
g=g+l1<<(uint(d)%32)
h=h+l3<<(uint(d)%32)
i=i+f
j=o
k=k+l6
l=l+1
continue
}
break
break
}
return j
}
p=128
C=0
e=1
q=l0<<(uint(e)%32)
r=l4<<(uint(e)%32)
s=l2<<(uint(e)%32)
t=C
u=l5
v=C
for{if base.B2i32(p==v)==0{w=u
x=t
c=0
for{if base.B2i32(c==p)==0{D=int32(*_u8(a,uint32(w)))
J=int32(*_u16(a,uint32(r+c)))
K=int32(*_u16(a,uint32(s+c)))
L=int32(*_u16(a,uint32(q+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
w=w+1
x=E^F-F+x
c=c+2
continue
}
break
break
}
q=q+l1<<(uint(e)%32)
r=r+p
s=s+l3<<(uint(e)%32)
t=x
u=u+l6
v=v+1
continue
}
break
break
}
return t
}
func Fn28455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=128
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(64==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=128
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(64==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=128
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(32==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=128
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(32==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28473(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,d,x,f,g,h,i,j,k,l,n,b,y,G,H,I int32
var z,A,B,e,C,o,p,q,r,s,t,u,v,c,D,J int32
var K,L,E,F int32
if l7==0{w=0
d=1
x=128
f=l0<<(uint(d)%32)
g=l2<<(uint(d)%32)
h=l4<<(uint(d)%32)
i=w
j=l5
k=w
for{if base.B2i32(16==k)==0{l=j
n=i
b=0
for{if base.B2i32(b==x)==0{y=int32(*_u8(a,uint32(l)))
G=int32(*_u16(a,uint32(g+b)))
H=int32(*_u16(a,uint32(h+b)))
I=int32(*_u16(a,uint32(f+b)))
z=int32(uint32(y*G+H*(64-y)+32)>>6)&65535-I
A=z>>31
l=l+1
n=z^A-A+n
b=b+2
continue
}
break
break
}
f=f+l1<<(uint(d)%32)
g=g+l3<<(uint(d)%32)
h=h+x
i=n
j=j+l6
k=k+1
continue
}
break
break
}
return i
}
B=0
e=1
C=128
o=l0<<(uint(e)%32)
p=l4<<(uint(e)%32)
q=l2<<(uint(e)%32)
r=B
s=l5
t=B
for{if base.B2i32(16==t)==0{u=s
v=r
c=0
for{if base.B2i32(c==C)==0{D=int32(*_u8(a,uint32(u)))
J=int32(*_u16(a,uint32(p+c)))
K=int32(*_u16(a,uint32(q+c)))
L=int32(*_u16(a,uint32(o+c)))
E=int32(uint32(D*J+K*(64-D)+32)>>6)&65535-L
F=E>>31
u=u+1
v=E^F-F+v
c=c+2
continue
}
break
break
}
o=o+l1<<(uint(e)%32)
p=p+C
q=q+l3<<(uint(e)%32)
r=v
s=s+l6
t=t+1
continue
}
break
break
}
return r
}
func Fn28567(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var e,f,b,a,c,g int32
var h,i float32
e=0
if e<l2{f=l2
}else{f=e
}
b=l0
a=l1
c=f
for{if c!=0{h= *(*float32)(unsafe.Add(d,uint32(b)))
i= *(*float32)(unsafe.Add(d,uint32(a)))
*(*float32)(unsafe.Add(d,uint32(a)))=base.F32_mul(h,i)
g=4
b=b+g
a=a+g
c=c-1
continue
}
break
break
}
return
}
func Fn28597(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e,n,o,j,k,l,p,q,f,r,g,s,h int32
var i,t int32
c= -1
d:if c==l1|l1>>31{goto a
}
b=c+1
if l0==0{goto e
}
d=l0+l2<<4+8
e=0
if e<=b{goto f
}
p=int32(*_u8(a,uint32(l0)+48))
if uint32(p)<uint32(0-b){h=e
goto b
}
q= *_i32(a,uint32(d)+4)
f=q+b
if 0<=f{g=f
goto c
}
r= *_i32(a,uint32(l0))
g=r+f
c:s= *_i32(a,uint32(l0)+40)
h=s+g*176
b:i=h
g:if i==0{goto a
}
t= *_i32(a,uint32(i)+172)
if t!=1{c=b
goto d
}
return b
a:return-1
e:i=0
goto g
f:n= *_i32(a,uint32(d))
if n<=b{h=e
goto b
}
o= *_i32(a,uint32(d)+4)
j=o+b
k= *_i32(a,uint32(l0))
if k<=j{goto h
}
l=0
i:g=j-l
goto c
h:l=k
goto i
}
func Fn28599(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var o,t,R,u,p,z,S,T,A,U,V,q,W,B,C,D int32
var h,b,d,e,f,g,E,F,a,X,G,v,w,H,r,Y int32
var s,x,Z,I,J,aa,K,L,i,j,k,l,n,N,O,y int32
var P,Q int32
_,_,_=Y,Z,aa
o=0
t=l1+4
f:if o!=8{goto g
}
u= -1
h:if u== -1{goto i
}
Q=u
j:return Q
k:o=o+1
t=t+8
goto f
g:R= *(*int32)(unsafe.Add(c,uint32(t)))
if R!= -1{goto k
}
u=o
goto h
i:p=0
z= *(*int32)(unsafe.Add(c,uint32(l0)))
S=Fn27568(m,l0)
c=m.M
if S==p{q=p
goto b
}
T= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[248])))
if T!=0{q=p
goto b
}
A=1
U=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[249]))))
if U==A{q=A
goto b
}
V= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[250])))
q=base.B2i32(1<V)
b:W= *(*int32)(unsafe.Add(c,uint32(z+l2<<2)+uint32(_consts[251])))
B=0
C=2147483647
D= -1
h=B
b=D
d=D
e=C
f=C
g=B
l:if h==8{goto m
}
F=l1+h<<3
a= *(*int32)(unsafe.Add(c,uint32(F)+4))
if a== -1{i=b
j=d
k=e
l=f
n=g
goto a
}
if W-3<a{i=b
j=d
k=e
l=f
n=g
goto a
}
X= *(*int32)(unsafe.Add(c,uint32(F)))
if q^1!=0{goto n
}
o:if X==1{goto p
}
aa=base.B2i32(a<e)
if a<e{goto q
}
K=e
r:if a<e{goto s
}
L=d
t:i=b
j=L
k=K
l=f
n=g
a:h=h+1
b=i
d=j
e=k
f=l
g=n
goto l
d:Q=P
goto j
c:P=y
goto d
u:if 0<=b{y=b
goto c
}
N= -1
if d!=N{goto v
}
O=b
w:y=O
goto c
m:if 2<g{goto x
}
E=0
y:if E!=0{y=b
goto c
}
if d<0{goto u
}
P=d
goto d
x:E=p
goto y
n:G=0
v=G
w=G
z:H=w+4
if H==36{x=v
goto e
}
r= *(*int32)(unsafe.Add(c,uint32(w+(z+256+l2<<5+13768))))
Y=base.B2i32(a!=r)
if a!=r{goto A
}
s=1
B:if r== -1{x=s
goto e
}
if a!=r{v=s
w=H
goto z
}
x=s
e:if x!=0{i=b
j=d
k=e
l=f
n=g
goto a
}
goto o
A:s=v
goto B
p:Z=base.B2i32(a<f)
if a<f{goto C
}
I=f
D:if a<f{goto E
}
J=b
F:i=J
j=d
k=e
l=I
n=g+1
goto a
C:I=a
goto D
E:J=h
goto F
q:K=a
goto r
s:L=h
goto t
v:O=N
goto w
}
func Fn28600(m*base.Module,l0 int32)int32{e:=m.M
var a,b,d,c int32
a=0
b=l0+4
a:if a!=8{goto b
}
c= -1
c:return c
d:a=a+1
b=b+8
goto a
b:d= *(*int32)(unsafe.Add(e,uint32(b)))
if d!= -1{goto d
}
c=a
goto c
}
func Fn28609(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
b=0
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+uint32(_consts[252]))
if e==b{c=b
}else{f= *_i32(a,uint32(l0)+uint32(_consts[253]))
if f==1{c=b
}else{g=int32(*_u8(a,uint32(l0)+uint32(_consts[254])))
if g==1{c=b
}else{h= *_i32(a,uint32(l0)+uint32(_consts[255]))
if h==0{c=b
}else{i=int32(*_u8(a,uint32(l0)+uint32(_consts[256])))
c=i^1
}
}
}
}
return c
}
func Fn28612(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,a,c,d int32
b=0
a=b
b:c=a+4
if c==36{goto c
}
d= *(*int32)(unsafe.Add(e,uint32(l0+a)))
if d<=l1{goto d
}
a:return 0
c:return 1
d:if b-l1<=d{a=c
goto b
}
goto a
goto a
}
func Fn29053(m*base.Module,l0 int32){a:=m.M
var b,h,c,i,d,j,e,k,f,l int32
var g int64
b= *_i32(a,uint32(l0))
if b!=0{h= *_i32(a,uint32(b-4))
Fn38023(m,h)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+4)
if c!=0{i= *_i32(a,uint32(c-4))
Fn38023(m,i)
a=m.M
}else{}
d= *_i32(a,uint32(l0)+8)
if d!=0{j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
}else{}
e= *_i32(a,uint32(l0)+12)
if e!=0{k= *_i32(a,uint32(e-4))
Fn38023(m,k)
a=m.M
}else{}
f= *_i32(a,uint32(l0)+16)
if f!=0{l= *_i32(a,uint32(f-4))
Fn38023(m,l)
a=m.M
}else{}
*_i32(a,uint32(l0)+16)=0
g=0
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(l0))=g
return
}
func Fn29083(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,g,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[257])))
if d==c{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[258])))
if e==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[259])))
if f!=d{a=1
}else{g= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[260])))
a=base.B2i32(g!=e)
}
}
}
return a
}
func Fn29127(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h int32
d=0
b=d
c=d
a:e= *_i32(a,uint32(l0)+uint32(_consts[261]))
if e<=b{goto b
}
f= *_i32(a,uint32(l0)+uint32(_consts[262]))
g= *(*int32)(unsafe.Add(a,_consts[263]))
m.T0[g].(func(*base.Module,int32))(m,f+c)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
b=b+1
c=c+28
goto a
b:return
c:return
}
func Fn29140(m*base.Module,l0 int32,l1 int32,l2 int32){h:=m.M
var a,e,b,c,d,f,g int32
a=0
if a<l2{e=l2
}else{e=a
}
b=l0
c=e
d=a
for{if c!=0{*(*int32)(unsafe.Add(h,uint32(b)))=d
f=d+1
if l1!=f{g=f
}else{g=0
}
b=b+4
c=c-1
d=g
continue
}
break
break
}
return
}
func Fn29156(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0)+12)
b=d+1
*_i32(a,uint32(l0)+12)=b
if l2==b{goto a
}
b:return
a:e= *_i32(a,uint32(l0)+8)
c=e+1
*_i32(a,uint32(l0)+8)=c
if l1!=c{*_i32(a,uint32(l0)+12)=0
goto b
}
*_i32(a,uint32(l0)+4)=1
return
}
func Fn29182(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
b=0
d= *_i32(a,uint32(l0)+uint32(_consts[264]))
if l1<b-d{c=b
}else{e= *_i32(a,uint32(l0)+uint32(_consts[265]))
if e<=l1{c=b
}else{f= *_i32(a,uint32(l0)+uint32(_consts[266]))
g= *_i32(a,uint32(l0)+uint32(_consts[267]))
h= *_i32(a,uint32(l0)+uint32(_consts[268]))
i=base.I32_rem_s(g+l1,h)
c=f+i*240
}
}
return c
}
func Fn29186(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
var e,f float64
c= *(*int32)(unsafe.Add(b,uint32(l0)))
d= *(*int32)(unsafe.Add(b,uint32(l1)))
if d<c{a= -1
}else{if c<d{a=1
}else{e= *(*float64)(unsafe.Add(b,uint32(l0)+8))
f= *(*float64)(unsafe.Add(b,uint32(l1)+8))
if base.F64_lt(e,f)!=0{a= -1
}else{a=base.F64_gt(e,f)
}
}
}
return a
}
func Fn29231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a int32
var c,d int64
a=0
for{if a==64{break
}
c=int64(*(*int32)(unsafe.Add(b,uint32(l0+a))))
d=int64(uint64(c*11586+2048)>>12)
*(*uint32)(unsafe.Add(b,uint32(l1+a)))=uint32(d)
a=a+4
continue
break
}
return
}
func Fn29264(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,c,d,e,h,i,j int32
f= *_i32(a,uint32(l2))
b=int32(*_i16(a,uint32(l0)))
g= *_i32(a,uint32(f+b<<2))
if b!=0{c=8
}else{c=0
}
d=int32(*_i16(a,uint32(l0)+2))
e=2
h= *_i32(a,uint32(l1+c+base.B2i32(d!=0)<<(uint(e)%32)))
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(i+d<<(uint(e)%32)))
return g+h+j
}
func Fn29271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,g,e,h,i,b int32
c=0
d=int32(*_i16(a,uint32(l1)+2))
f= *_i32(a,uint32(l0))
if d<f{b=c
}else{g= *_i32(a,uint32(l0)+4)
if g<d{b=c
}else{e=int32(*_i16(a,uint32(l1)))
h= *_i32(a,uint32(l0)+8)
if e<h{b=c
}else{i= *_i32(a,uint32(l0)+12)
b=base.B2i32(e<=i)
}
}
}
return b
}
func Fn29287(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c int32
d=0
if l0==d{c=d
goto a
}
b=l0+l2<<2
e=int32(*_u16(a,uint32(b)))
f=int32(*_u16(a,uint32(l1)))
if e==f{goto c
}
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=i
c=0
a:return c
c:g=int32(*_u16(a,uint32(b)+2))
h=int32(*_u16(a,uint32(l1)+2))
if g==h{c=1
goto a
}
goto b
goto b
}
func Fn29321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,ag,d,h,b,ah,c,Q,R,p,q,r,ai,S,s,e int32
var i,t,f,u,v,aj,ak,T,w,x,y,al,am,z,U,g int32
var A,an,V,j,B,k,W,ao,ap,C,X,Y,Z,D,aa,ab int32
var ac,aq,E,F,l,G,H,I,ad,J,K,L,ar,ae,N,O int32
var af,P int32
var n int64
o=0
ag=m.G0
d=ag-48
m.G0=d
h=d+16
b=int32(*_u8(a,uint32(l0)+48))
ah=m.G0
c=ah-32
if l2<=o{goto c
}
if l2!=0{goto d
}
e:n=0
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=n
S=0
if S<b{goto f
}
s=S
g:e=o
i=o
h:if base.B2i32(e<l2)&base.B2i32(i<b)==0{goto i
}
w=s
x=c
y=l0
j:if w!=0{goto k
}
U=i
l:e=e+1
i=U
goto h
m:A=0
an=m.G0
V=an-32
if g<=A{goto n
}
if g==1{P=l3
goto a
}
j=A
B=g-1
k=A
o:if B!=0{goto p
}
Y=0
Z=Y+k
if 2<=Z{goto q
}
D=Y
r:aa=l3-3
if aa<D{goto s
}
ab=aa
t:ac=1
aq= *_i32(a,uint32(h))
F=l3+2
G=ab
I=g-ac
J=ac<<(uint(l3)%32)-(1+aq)
L=V
E=F
l=G
H=I
ad=J
K=L
u:if H==0{P=E
goto a
}
ar= *_i32(a,uint32(K))
ae=1
N=ad-ar
if 2<=N{goto v
}
O=0
w:if l<O{goto x
}
af=O
y:F=E+l
G=af
I=H-ae
J=N
L=K+4
E=F
l=G
H=I
ad=J
K=L
goto u
b:goto m
c:Q=0
if Q<b{goto z
}
R=Q
A:p=l0
q=h
r=R
B:if r==0{g=b
goto b
}
ai=int32(*_u16(a,uint32(p)))
*_i32(a,uint32(q))=ai
p=p+2
q=q+4
r=r-1
goto B
z:R=b
goto A
d:base.MemoryFill(m,d,int32(0),l2)
goto e
f:s=b
goto g
i:t=l0
f=0
u=c
v=s
C:if v==0{g=f
goto b
}
aj= *_i32(a,uint32(u))
if aj==0{goto D
}
T=f
E:t=t+2
f=T
u=u+4
v=v-1
goto C
D:ak=int32(*_u16(a,uint32(t)))
*_i32(a,uint32(h+f<<2))=ak
T=f+1
goto E
F:w=w-1
x=x+4
y=y+2
goto j
k:al=int32(*_u16(a,uint32(y)))
am=int32(*_u16(a,uint32(l1+e<<1)))
if al!=am{goto F
}
z=1
*_i32(a,uint32(x))=z
*_u8(a,uint32(d+e))=uint8(z)
U=i+z
goto l
G:m.G0=d+48
return(P+l2)<<9
a:goto G
n:P=0
goto a
p:W=h+j
ao= *_i32(a,uint32(W+4))
ap= *_i32(a,uint32(W))
C=ao-ap
*_i32(a,uint32(j+V))=C
if k<C{goto H
}
X=k
I:j=j+4
B=B-1
k=X
goto o
H:X=C
goto I
q:D=32-base.I32_clz(Z-1)
goto r
s:ab=D
goto t
v:O=32-base.I32_clz(N-ae)
goto w
x:af=l
goto y
}
func Fn29413(m*base.Module,l0 int32)int32{var a int32
switch l0-6{case 0:goto a
case 1,2,4,5,7,8:goto b
case 3:goto c
case 6:goto d
case 9:a=0
goto e
default:}
if l0==3{goto f
}
b:a= -1
e:return a
f:return 4
a:return 3
c:return 2
d:return 1
}
func Fn29430(m*base.Module,l0 int32){a:=m.M
var o,p,b,q,r,s,t,c,e,f,u,v,w,x,g,d int32
var h,i,j float64
var k,l,n int64
o= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(l0)+uint32(_consts[269])))
b= *_i32(a,uint32(o+p<<2)+uint32(_consts[270]))
q= *_i32(a,uint32(l0)+uint32(_consts[253]))
if q!=0{c=0
}else{r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+uint32(_consts[271]))
if s==0{c=1
}else{t=int32(*_u8(a,uint32(l0)+uint32(_consts[249])))
c=base.B2i32(t==1)
}
}
if c!=0{e= *_i32(a,uint32(l0)+uint32(_consts[259]))
f= *_i32(a,uint32(l0)+uint32(_consts[260]))
*_i32(a,uint32(l0)+uint32(_consts[272]))=b
u=Fn29500(m,l0+243744)
a=m.M
if u==0{d=b
}else{v= *_i32(a,uint32(l0)+uint32(_consts[273]))
if v==1{d=b
}else{h=float64(2.147483647e+09)
w= *_i32(a,uint32(l0)+uint32(_consts[274]))
x= *_i32(a,uint32(l0)+uint32(_consts[275]))
i=base.F64_mul(base.F64_div(base.F64_convert_i32_s(w*x),base.F64_convert_i32_s(e*f)),base.F64_convert_i32_s(b))
if base.F64_ge(i,h)!=0{j=h
}else{j=i
}
g=base.I32_trunc_sat_f64_s(j)
*_i32(a,uint32(l0)+uint32(_consts[272]))=g
d=g
}
}
k=2147483647
l=base.I64_div_s(base.I64_extend_i32_s(d)<<12,base.I64_extend_i32_s(e*f))
if k<=l{n=k
}else{n=l
}
*_u32(a,uint32(l0)+uint32(_consts[276]))=uint32(n)
}else{}
*_i32(a,uint32(l0)+uint32(_consts[277]))=b
return
}
func Fn29460(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g int32
if l0!=0{b= *_i32(a,uint32(l0)+uint32(_consts[278]))
if b!=0{e= *_i32(a,uint32(b-4))
Fn38023(m,e)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[278]))=0
c= *_i32(a,uint32(l0)+uint32(_consts[279]))
if c!=0{f= *_i32(a,uint32(c-4))
Fn38023(m,f)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[279]))=0
d= *_i32(a,uint32(l0)+uint32(_consts[280]))
if d!=0{g= *_i32(a,uint32(d-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[280]))=0
}else{}
return
}
func Fn29471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,b,e,f,g,h int32
var c,i int64
d= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l2)+8)
e= *_i32(a,uint32(b)+216)
f= *_i32(a,uint32(l2)+16)
g= *_i32(a,uint32(b)+uint32(_consts[281]))
h=int32(*_u8(a,uint32(g)+76))
c=Fn29472(m,l0,d,e+1228,f,h)
a=m.M
*_i64(a,uint32(l2)+56)=c
i= *_i64(a,uint32(l2)+88)
*_i64(a,uint32(l2)+88)=c+i
return
}
func Fn29508(m*base.Module,l0 float64,l1 int32,l2 int32,l3 int32)int32{var a,b,e,c,j,f,g,h int32
var d,i float64
a=l2
b=l3
b:if!(a<b){return a
}
e=1
c=(a+b)>>(uint(e)%32)
switch l1-8{case 0:d=float64(0.25)
goto a
default:i=float64(-1)
case 2:goto c
case 4:goto d
}
e:f=base.F64_lt(i,l0)
if f!=0{goto f
}
g=a
g:if f!=0{goto h
}
h=c
i:a=g
b=h
goto b
a:j=Fn27029(m,c,0,l1)
i=base.F64_mul(d,base.F64_convert_i32_s(j))
goto e
d:d=float64(0.015625)
goto a
c:d=float64(0.0625)
goto a
f:g=c+e
goto g
h:h=b
goto i
}
func Fn29512(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var c int32
var h,d,e,a,f,g int64
c= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[282])))
if c!=0{h=int64(*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[283]))))
d=base.I64_div_s(h*base.I64_extend_i32_u(c),int64(100))
if l1<d{e=l1
}else{e=d
}
a=e
}else{a=l1
}
f=int64(*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[284]))))
if a<f{g=a
}else{g=f
}
return base.I32_wrap_i64(g)
}
func Fn29518(m*base.Module,l0 float64,l1 float64,l2 float64,l3 float64,l4 int32)int32{var e,c,k float64
var a,b,f,d,g,h,i,j int32
e=base.F64_mul(l0,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(l1,l0),l2),l0),l3))
if base.F64_gt(l0,e)!=0{c=e
}else{c=l0
}
if base.F64_le(c,float64(2))!=0{j=0
}else{a=0
b=255
for{if a<b{f=1
d=(a+b)>>(uint(f)%32)
k=Fn29485(m,d,l4)
g=base.F64_lt(k,c)
if g!=0{h=d+f
}else{h=a
}
if g!=0{i=b
}else{i=d
}
a=h
b=i
continue
}
break
break
}
j=a
}
return j
}
func Fn29521(m*base.Module,l0 int32,l1 int32){e:=m.M
var b,a,f int32
var c,d float64
b=l0
a=0
b:if a==256{return
}
switch l1-8{case 0:c=float64(0.25)
goto a
default:d=float64(-1)
case 2:goto c
case 4:goto d
}
e: *(*int32)(unsafe.Add(e,uint32(b)))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d,float64(0.0418)),float64(2.4107)))
b=b+4
a=a+1
goto b
a:f=Fn27029(m,a,0,l1)
e=m.M
d=base.F64_mul(c,base.F64_convert_i32_s(f))
goto e
d:c=float64(0.015625)
goto a
c:c=float64(0.0625)
goto a
}
func Fn29532(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{f:=m.M
var b,g,h,a,c,d,e int32
b=1
g=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if g&253==0{a=b
}else{if l2!=0{a=base.B2i32(l3<2)
}else{h= *(*int32)(unsafe.Add(f,uint32(l0)+16))
a=base.B2i32(h&7==1)
}
}
if l2!=0{c=a
}else{c=1
}
if l1!=0{d=c
}else{d=a
}
if l1==1{e=b
}else{e=d
}
return e
}
func Fn29536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l1)+76)
b=int32(*_u8(a,uint32(l0)+uint32(_consts[285])))
if b!=0{e= *_i32(a,uint32(l1)+72)
base.MemoryCopy(m,l2,e,b)
}else{}
c=int32(*_u8(a,uint32(l0)+uint32(_consts[286])))
if c!=0{base.MemoryCopy(m,l3,d,c)
}else{}
return
}
func Fn29579(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,g,i,j,c,d,h,a,k,l,f int32
if l1==0{goto d
}
e=l1+16
if l0<=7{goto e
}
c=int32(*(*int8)(unsafe.Add(b,uint32(e))))
d=int32(*(*int8)(unsafe.Add(b,uint32(e)+1)))
if d<=0{f=c
goto a
}
h=5
if base.B2i32(c<h)&base.B2i32(uint32(h)<=uint32(d))!=0{goto b
}
a=0
f:if a==9{goto b
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[287]))))
if k==c&255{goto g
}
c:a=a+1
goto f
d:return 0
e:g=l0&255
i=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if g!=i{j=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+17)))
return base.B2i32(g==j)
}
return 1
h:return base.B2i32(base.I32_extend8_s(f)==l0)
a:goto h
b:f=d<<2+c-13
goto a
i:f=a+20
goto a
g:l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[288]))))
if l==d&255{goto i
}
goto c
goto c
}
func Fn29591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int64
var d,e,f,g,h int32
b= *_i64(a,uint32(l0)+8)
c= *_i64(a,uint32(l1)+8)
if b==c{goto a
}
if c<b{goto b
}
g= -1
c:h=g
d:return h
a:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if d==e{h=0
goto d
}
if e<d{goto e
}
f= -1
f:return f
e:f=1
goto f
b:g=1
goto c
}
func Fn29602(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,g,e,h,f int32
b=0
c= *_i32(a,uint32(l0)+4056)
d= *_i32(a,uint32(l0)+4060)
if d!=0{g=int32(*_u16(a,uint32(d)+155))
e=int32(uint32(g)>>6)&1
}else{e=b
}
if c!=0{h=int32(*_u16(a,uint32(c)+155))
f=int32(uint32(h)>>6)&1
}else{f=b
}
return f+e
}
func Fn29635(m*base.Module,l0 int32)int32{c:=m.M
var a,b,d int32
a=0
b=l0+8
a:if a==3{goto b
}
d= *(*int32)(unsafe.Add(c,uint32(b)))
if d!=0{goto c
}
*(*int32)(unsafe.Add(c,uint32(b)))=1
return a
b:return-1
c:a=a+1
b=b+12
goto a
}
func Fn29750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int64){a:=m.M
var l,c,n,b,e,f,o,p,q,r,s,t int32
var d,g,h,i,u,v,j,k int64
l=m.G0
c=l-48
m.G0=c
Fn29747(m,l0,l1,0,l5,l3,l4,l6,l2,l7,l9,l10,c+8)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=c+8
e= *_i32(a,uint32(l8))
if e!=2147483647{goto c
}
d:o=0
*_u8(a,uint32(l8)+32)=uint8(o)
d=9223372036854775807
*_i64(a,uint32(l8)+24)=d
*_i64(a,uint32(l8)+16)=d
*_i64(a,uint32(l8)+8)=d
*_i64(a,uint32(l8))=2147483647
e:m.G0=c+48
return
b:return
f:g=2147483647
h=base.I64_extend_i32_s(f)+base.I64_extend_i32_s(e)
if g<=h{goto g
}
i=h
h: *_u32(a,uint32(l8))=uint32(i)
p= *_i32(a,uint32(l8)+4)
if p==0{goto i
}
j:u= *_i64(a,uint32(l8)+8)
v= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l8)+8)=u+v
j= *_i64(a,uint32(l8)+24)
if j==9223372036854775807{goto a
}
k= *_i64(a,uint32(b)+24)
if k==9223372036854775807{goto a
}
*_i64(a,uint32(l8)+24)=j+k
a:r=int32(*_u8(a,uint32(l8)+32))
s=int32(*_u8(a,uint32(b)+32))
t=r&s
*_u8(a,uint32(l8)+32)=uint8(t)
goto e
c:f= *_i32(a,uint32(b))
if f!=2147483647{goto f
}
goto d
g:i=g
goto h
i:q= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l8)+4)=q
goto j
}
func Fn29839(m*base.Module,l0 int32){a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l0)+2404)
Fn38023(m,d)
a=m.M
*_i64(a,uint32(l0)+2404)=0
b= *_i32(a,uint32(l0)+2388)
if b!=0{c= *_i32(a,uint32(b)+20)
if c!=0{Fn29818(m,c)
a=m.M
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(b)+20)=0
Fn38023(m,b)
a=m.M
}else{}
*_i32(a,uint32(l0)+2388)=0
return
}
func Fn29868(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var a,b,d,g,e,f,c int32
a=0
if l1<=a{c=a
goto a
}
b=l0
d=l1+1
b:g=int32(*(*uint8)(unsafe.Add(h,uint32(b))))
if g==255{goto c
}
c=1
a:return c
c:e=1
f=d-e
if 2<=f{b=b+e
d=f
goto b
}
c=a
goto a
}
func Fn29869(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,b,d,f,e,c int32
a=0
if l1<=a{c=a
goto a
}
b=l0
d=l1+1
b:f=int32(*(*uint8)(unsafe.Add(g,uint32(b))))
if f==255{goto c
}
c=1
a:return c
c:e=d-1
if 2<=e{b=b+4
d=e
goto b
}
c=a
goto a
}
func Fn29887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var A,aG,h,r,e,b,Q,R,s,S,t,T,aH,B,k,l int32
var aI,aJ,U,aK,aL,V,aM,W,aN,aO,X,C,aP,Y,D,aQ int32
var aR,aS,aT,E,aU,Z,aa,ab,aV,aW,aX,aY,ac,ad,F,aZ int32
var i,u,f,c,ae,af,v,ag,w,ah,a0,G,n,o,a1,a2 int32
var ai,a3,a4,aj,a5,ak,a6,a7,al,H,a8,am,I,a9,ba,bb int32
var bc,J,bd,an,ao,ap,be,bf,bg,bh,aq,ar,K,bi,j,x int32
var g,d,as,at,y,au,z,av,bj,L,p,q,bk,bl,aw,bm int32
var bn,ax,bo,ay,bp,bq,az,N,br,aA,O,bs,bt,bu,bv,P int32
var bw,aB,aC,aD,bx,by,bz,bA,aE,aF int32
A=1
aG= *(*int32)(unsafe.Add(a,_consts[289]))
h= *(*int32)(unsafe.Add(a,_consts[290]))
r= *(*int32)(unsafe.Add(a,_consts[291]))
e= *(*int32)(unsafe.Add(a,_consts[292]))
b=l0+4
Q=17
for{R=b+ -2
s=int32(*_u8(a,uint32(R)))
S=b+A
t=int32(*_u8(a,uint32(S)))
T=s-t
aH=int32(*_u8(a,uint32(e+T)))
B=b+ -1
k=int32(*_u8(a,uint32(B)))
l=int32(*_u8(a,uint32(b)))
aI=int32(*_u8(a,uint32(e+(k-l))))
if l2<<(uint(A)%32)|A<aH+aI<<2{}else{aJ=int32(*_u8(a,uint32(b+-4)))
U=int32(*_u8(a,uint32(b+-3)))
aK=int32(*_u8(a,uint32(e+(aJ-U))))
if l3<aK{}else{aL=int32(*_u8(a,uint32(e+(U-s))))
if uint32(l3)<uint32(aL){}else{V=int32(*_u8(a,uint32(e+(s-k))))
if uint32(l3)<uint32(V){}else{aM=int32(*_u8(a,uint32(b+3)))
W=int32(*_u8(a,uint32(b+2)))
aN=int32(*_u8(a,uint32(e+(aM-W))))
if uint32(l3)<uint32(aN){}else{aO=int32(*_u8(a,uint32(e+(W-t))))
if uint32(l3)<uint32(aO){}else{X=int32(*_u8(a,uint32(e+(t-l))))
if uint32(l3)<uint32(X){}else{C=(l-k)*3
if base.B2i32(V<=l4)&base.B2i32(uint32(X)<=uint32(l4))==0{aP=int32(*_i8(a,uint32(T+aG)))
Y=C+aP
D=3
aQ=int32(*_i8(a,uint32(r+(Y+4)>>(uint(D)%32))))
aR=int32(*_i8(a,uint32(r+(Y+D)>>(uint(D)%32))))
aS=int32(*_u8(a,uint32(aR+(h+k))))
*_u8(a,uint32(B))=uint8(aS)
aT=int32(*_u8(a,uint32(h+(l-aQ))))
*_u8(a,uint32(b))=uint8(aT)
}else{E=3
aU=int32(*_i8(a,uint32(r+(C+E)>>(uint(E)%32))))
Z=int32(*_i8(a,uint32(r+(C+4)>>(uint(E)%32))))
aa=1
ab=(Z+aa)>>(uint(aa)%32)
aV=int32(*_u8(a,uint32(h+ab+s)))
*_u8(a,uint32(R))=uint8(aV)
aW=int32(*_u8(a,uint32(aU+(h+k))))
*_u8(a,uint32(B))=uint8(aW)
aX=int32(*_u8(a,uint32(h+(l-Z))))
*_u8(a,uint32(b))=uint8(aX)
aY=int32(*_u8(a,uint32(h+(t-ab))))
*_u8(a,uint32(S))=uint8(aY)
}
}
}
}
}
}
}
}
ac=1
ad=Q-ac
if uint32(ac)<uint32(ad){b=b+l1
Q=ad
continue
}
break
break
}
F=1
aZ= *(*int32)(unsafe.Add(a,_consts[289]))
i= *(*int32)(unsafe.Add(a,_consts[290]))
u= *(*int32)(unsafe.Add(a,_consts[291]))
f= *(*int32)(unsafe.Add(a,_consts[292]))
c=l0+8
ae=17
for{af=c+ -2
v=int32(*_u8(a,uint32(af)))
ag=c+F
w=int32(*_u8(a,uint32(ag)))
ah=v-w
a0=int32(*_u8(a,uint32(f+ah)))
G=c+ -1
n=int32(*_u8(a,uint32(G)))
o=int32(*_u8(a,uint32(c)))
a1=int32(*_u8(a,uint32(f+(n-o))))
if l2<<(uint(F)%32)|F<a0+a1<<2{}else{a2=int32(*_u8(a,uint32(c+-4)))
ai=int32(*_u8(a,uint32(c+-3)))
a3=int32(*_u8(a,uint32(f+(a2-ai))))
if l3<a3{}else{a4=int32(*_u8(a,uint32(f+(ai-v))))
if uint32(l3)<uint32(a4){}else{aj=int32(*_u8(a,uint32(f+(v-n))))
if uint32(l3)<uint32(aj){}else{a5=int32(*_u8(a,uint32(c+3)))
ak=int32(*_u8(a,uint32(c+2)))
a6=int32(*_u8(a,uint32(f+(a5-ak))))
if uint32(l3)<uint32(a6){}else{a7=int32(*_u8(a,uint32(f+(ak-w))))
if uint32(l3)<uint32(a7){}else{al=int32(*_u8(a,uint32(f+(w-o))))
if uint32(l3)<uint32(al){}else{H=(o-n)*3
if base.B2i32(aj<=l4)&base.B2i32(uint32(al)<=uint32(l4))==0{a8=int32(*_i8(a,uint32(ah+aZ)))
am=H+a8
I=3
a9=int32(*_i8(a,uint32(u+(am+4)>>(uint(I)%32))))
ba=int32(*_i8(a,uint32(u+(am+I)>>(uint(I)%32))))
bb=int32(*_u8(a,uint32(ba+(i+n))))
*_u8(a,uint32(G))=uint8(bb)
bc=int32(*_u8(a,uint32(i+(o-a9))))
*_u8(a,uint32(c))=uint8(bc)
}else{J=3
bd=int32(*_i8(a,uint32(u+(H+J)>>(uint(J)%32))))
an=int32(*_i8(a,uint32(u+(H+4)>>(uint(J)%32))))
ao=1
ap=(an+ao)>>(uint(ao)%32)
be=int32(*_u8(a,uint32(i+ap+v)))
*_u8(a,uint32(af))=uint8(be)
bf=int32(*_u8(a,uint32(bd+(i+n))))
*_u8(a,uint32(G))=uint8(bf)
bg=int32(*_u8(a,uint32(i+(o-an))))
*_u8(a,uint32(c))=uint8(bg)
bh=int32(*_u8(a,uint32(i+(w-ap))))
*_u8(a,uint32(ag))=uint8(bh)
}
}
}
}
}
}
}
}
aq=1
ar=ae-aq
if uint32(aq)<uint32(ar){c=c+l1
ae=ar
continue
}
break
break
}
K=1
bi= *(*int32)(unsafe.Add(a,_consts[289]))
j= *(*int32)(unsafe.Add(a,_consts[290]))
x= *(*int32)(unsafe.Add(a,_consts[291]))
g= *(*int32)(unsafe.Add(a,_consts[292]))
d=l0+12
as=17
for{at=d+ -2
y=int32(*_u8(a,uint32(at)))
au=d+K
z=int32(*_u8(a,uint32(au)))
av=y-z
bj=int32(*_u8(a,uint32(g+av)))
L=d+ -1
p=int32(*_u8(a,uint32(L)))
q=int32(*_u8(a,uint32(d)))
bk=int32(*_u8(a,uint32(g+(p-q))))
if l2<<(uint(K)%32)|K<bj+bk<<2{}else{bl=int32(*_u8(a,uint32(d+-4)))
aw=int32(*_u8(a,uint32(d+-3)))
bm=int32(*_u8(a,uint32(g+(bl-aw))))
if l3<bm{}else{bn=int32(*_u8(a,uint32(g+(aw-y))))
if uint32(l3)<uint32(bn){}else{ax=int32(*_u8(a,uint32(g+(y-p))))
if uint32(l3)<uint32(ax){}else{bo=int32(*_u8(a,uint32(d+3)))
ay=int32(*_u8(a,uint32(d+2)))
bp=int32(*_u8(a,uint32(g+(bo-ay))))
if uint32(l3)<uint32(bp){}else{bq=int32(*_u8(a,uint32(g+(ay-z))))
if uint32(l3)<uint32(bq){}else{az=int32(*_u8(a,uint32(g+(z-q))))
if uint32(l3)<uint32(az){}else{N=(q-p)*3
if base.B2i32(ax<=l4)&base.B2i32(uint32(az)<=uint32(l4))==0{br=int32(*_i8(a,uint32(av+bi)))
aA=N+br
O=3
bs=int32(*_i8(a,uint32(x+(aA+4)>>(uint(O)%32))))
bt=int32(*_i8(a,uint32(x+(aA+O)>>(uint(O)%32))))
bu=int32(*_u8(a,uint32(bt+(j+p))))
*_u8(a,uint32(L))=uint8(bu)
bv=int32(*_u8(a,uint32(j+(q-bs))))
*_u8(a,uint32(d))=uint8(bv)
}else{P=3
bw=int32(*_i8(a,uint32(x+(N+P)>>(uint(P)%32))))
aB=int32(*_i8(a,uint32(x+(N+4)>>(uint(P)%32))))
aC=1
aD=(aB+aC)>>(uint(aC)%32)
bx=int32(*_u8(a,uint32(j+aD+y)))
*_u8(a,uint32(at))=uint8(bx)
by=int32(*_u8(a,uint32(bw+(j+p))))
*_u8(a,uint32(L))=uint8(by)
bz=int32(*_u8(a,uint32(j+(q-aB))))
*_u8(a,uint32(d))=uint8(bz)
bA=int32(*_u8(a,uint32(j+(z-aD))))
*_u8(a,uint32(au))=uint8(bA)
}
}
}
}
}
}
}
}
aE=1
aF=as-aE
if uint32(aE)<uint32(aF){d=d+l1
as=aF
continue
}
break
break
}
return
}
func Fn29928(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0))
d=1
e=2139062143
f=int32(uint32(b^c)>>(uint(d)%32))&e+c&b
g= *_i32(a,uint32(l1))
return int32(uint32(f^g)>>(uint(d)%32))&e+f&g
}
func Fn30082(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,b,c,d,i,j,f,g,e int32
a=0
if l2<=a{e=a
goto a
}
b=l0
c=l1
d=a
b:i= *(*int32)(unsafe.Add(h,uint32(b)))
j= *(*int32)(unsafe.Add(h,uint32(c)))
if i!=j{e=d
goto a
}
f=4
g=d+1
if l2!=g{b=b+f
c=c+f
d=g
goto b
}
e=l2
a:return e
}
func Fn30104(m*base.Module,l0 int32){a:=m.M
var c,g,b,d,h,e,f int32
c=0
g= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(g))
if b==c{e=c
f=0
}else{d= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b)+8)
e=d
f=d+h<<3
}
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0))=e
*_i32(a,uint32(l0)+4)=b
return
}
func Fn30136(m*base.Module,l0 int32){a:=m.M
var c,h,i,b,f,j,g,k int32
var d,e int64
c=l0+56
if c!=0{h= *_i32(a,uint32(c)+16)
Fn38023(m,h)
a=m.M
d=0
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
}else{}
i= *_i32(a,uint32(l0)+52)
if 0<i{b=l0+88
f=0
for{if b!=0{j= *_i32(a,uint32(b)+16)
Fn38023(m,j)
a=m.M
e=0
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
}else{}
g=f+1
k= *_i32(a,uint32(l0)+52)
if g<k{b=b+32
f=g
continue
}
break
break
}
}else{}
return
}
func Fn30188(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,b,h,e,i,j,k,c int32
d=0
f= *_i32(a,uint32(l0)+64)
g= *_i32(a,uint32(l0)+56)
if g<=f{c=d
goto a
}
b=d
b:h= *_i32(a,uint32(l0)+24)
if 0<h{c=b
goto a
}
e=b+1
Fn29970(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(l0)+56)
if j<k{b=e
goto b
}
c=e
a:return c
c:return 0
}
func Fn30193(m*base.Module,l0 int64,l1 int32)int32{var b,d,a int32
var e,c int64
b=0
if l0!=0{goto c
}
a:d=Fn38022(m,l1*base.I32_wrap_i64(l0))
a=d
b:return a
c:e=base.I64_div_u_s(int64(2147418112),l0)
c=base.I64_extend_i32_u(l1)
if 4294967295<uint64(l0*c){a=b
goto b
}
if uint64(e)<uint64(c){a=b
goto b
}
goto a
goto a
}
func Fn30194(m*base.Module,l0 int64,l1 int32)int32{k:=m.M
var e,c,f,g,h,a,b,l,d int32
var n,i,j int64
e=0
if l0!=0{goto d
}
e:c=base.I32_wrap_i64(l0)
f=0
if c==f{a=f
goto b
}
j=base.I64_extend_i32_u(c)*base.I64_extend_i32_u(l1)
g=base.I32_wrap_i64(j)
if uint32(c|l1)<65536{a=g
goto b
}
if base.I32_wrap_i64(int64(uint64(j)>>32))!=0{goto f
}
h=g
g:a=h
b:b=Fn38022(m,a)
k=m.M
if b==0{goto a
}
l=int32(*(*uint8)(unsafe.Add(k,uint32(b-4))))
if l&3==0{goto a
}
if a==0{goto a
}
base.MemoryFill(m,b,int32(0),a)
a:d=b
c:return d
d:n=base.I64_div_u_s(int64(2147418112),l0)
i=base.I64_extend_i32_u(l1)
if 4294967295<uint64(l0*i){d=e
goto c
}
if uint64(n)<uint64(i){d=e
goto c
}
goto e
f:h= -1
goto g
}
func Fn30354(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f))
b=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,280)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
*_i32(a,uint32(b)+276)=0
i=m.G0
m.G0=i+32
return b
}
}
func Fn30738(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a,g,h,i int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if e==c{return 0
}
f=e
a=d+1
g=c
for{h=base.I32_extend8_s(f)+g*31
i=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if i!=0{f=i
a=a+1
g=h
continue
}
break
break
}
return h
}
func Fn30823(m*base.Module,l0 int32)int32{b:=m.M
var g,a,c,d,e,f int32
g= *(*int32)(unsafe.Add(b,uint32(l0)+36))
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if uint32(a+1)<uint32(g){c=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
d=8
e=c<<(uint(d)%32)|int32(uint32(c)>>(uint(d)%32))
f=a+2
}else{e=0
f=a
}
*(*int32)(unsafe.Add(b,uint32(l0)+32))=f
return e&65535
}
func Fn30825(m*base.Module,l0 int32)int32{b:=m.M
var g,a,c,d,e,f int32
g= *(*int32)(unsafe.Add(b,uint32(l0)+36))
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if uint32(a+3)<uint32(g){c= *(*int32)(unsafe.Add(b,uint32(a)))
d=8
e=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(c,d)
f=a+4
}else{e=0
f=a
}
*(*int32)(unsafe.Add(b,uint32(l0)+32))=f
return e
}
func Fn30843(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
if l0==0{goto a
}
if l1==0{goto a
}
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
c: *_i64(a,uint32(l0))=0
a:return
b:b=c
d:d= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(l1)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,l1,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
if d!=0{b=d
goto d
}
goto c
e:return
}
func Fn30851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,d int32
var i,c int64
e= *_i32(a,uint32(l1)+72)
if e==1651078259{goto a
}
d=18
b:return d
a:i= *_i64(a,uint32(l1)+100)
*_i64(a,uint32(l0)+20)=i
f= *_i32(a,uint32(l0))
b=l0+28
if b!=0{goto c
}
d:g=Fn30849(m,f,l1+76,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
d=g
goto b
c:c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
goto d
e:return 0
}
func Fn30854(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+20)
b=6
*_i32(a,uint32(l1))=c<<(uint(b)%32)
d= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+12)=d<<(uint(b)%32)
e= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+8)=(c+e)<<(uint(b)%32)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+4)=(d-f)<<(uint(b)%32)
return
}
func Fn30908(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var d,h,b,e,c,i,f,a int32
d=Fn30909(m,l0,l1,l2,1)
g=m.M
h=m.ExcPending
if h!=0{goto b
}
if d!=0{a=d
goto a
}
b=0
if l1==b{a=b
goto a
}
e=l1
c=l2
c:i= *(*int32)(unsafe.Add(g,uint32(c)))
if i==0{goto d
}
a= -2
a:return a
b:return 0
d:f=e-1
if f!=0{e=f
c=c+4
goto c
}
a=b
goto a
}
func Fn30938(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+936)
if b!=0{goto a
}
b:return
a:c=0
*_u8(a,uint32(b)+44)=uint8(c)
*_i32(a,uint32(b)+40)=c
d= *_i32(a,uint32(l0)+100)
e= *_i32(a,uint32(l0)+104)
Fn30820(m,e,b+48)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
Fn30730(m,d,b)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+936)=0
goto b
}
c:return
}
func Fn31063(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+600)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=11
goto d
c:return 0
}
func Fn31065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+600)
if b==0{goto b
}
g= *_i32(a,uint32(b)+12)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=base.B2i32(h!=0)
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn31081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,o,p,q,r,i,d,e,f,j,k,l,g,n,h,b int32
c=1
o=int32(*_u8(a,uint32(l0)))
if o==0{b=c
goto a
}
p= *_i32(a,uint32(l0)+8)
if p!=l1{b=c
goto a
}
q= *_i32(a,uint32(l0)+12)
if q!=l2{b=c
goto a
}
if l2!=0{goto c
}
d:b=0
a:return b
c:r= *_i32(a,uint32(l0)+16)
i=l2<<2
d=0
if i==d{h=d
goto b
}
e=l3
f=r
j=i
e:k=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(f)))
if k==l{goto f
}
h=k-l
b:if h!=0{b=c
goto a
}
goto d
f:g=1
n=j-g
if n!=0{e=e+g
f=f+g
j=n
goto e
}
h=d
goto b
}
func Fn31141(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,e,i,c,d,j int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+504)
e=Fn30771(m,h,b+12)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if e==0{c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+44)=c
if c==0{}else{d= *_i32(a,uint32(c))
if d==0{}else{j= *_i32(a,uint32(d)+96)
if j==0{}else{*_i32(a,uint32(d)+88)=c
}
}
}
}else{}
m.G0=b+16
return e
}
func Fn31170(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,K,l,d,s,t,L,e,N,O,u,v,f,P,w int32
var x,n,o,y,p,g,z,Q,R,q,S,A,T int32
var h,B,C,D,U,E,F,V,r,W,G,i,j,k,X,H int64
var Y,I,Z,J int64
_=P
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c)+88)
K= *_i32(a,uint32(c)+32)
l=K+l1<<4
d= *_i32(a,uint32(l)+8)
s=32
t=6
L=int32(uint32(d+s)>>(uint(t)%32))
*_u16(a,uint32(b)+12)=uint16(L)
e= *_i32(a,uint32(l)+12)
N=int32(uint32(e+s)>>(uint(t)%32))
*_u16(a,uint32(b)+14)=uint16(N)
O=int32(*_u8(a,uint32(c)+8))
if O&1!=0{h=int64(*_u16(a,uint32(c)+68))
if h==0{u=2147483647
if d<0{v= -2147483647
}else{v=u
}
n=v
o=u
y=int32(uint32(e)>>31)
}else{f=0
B=int64(uint64(h)>>1)
C=base.I64_extend_i32_s(d)
P=base.B2i32(d<f)
if d<f{D=0-C
}else{D=C
}
U=base.I64_div_u_s(B|D<<16,h)
w=base.I32_wrap_i64(U)
if d<f{x=f-w
}else{x=w
}
E=base.I64_extend_i32_s(e)
if e<0{F=0-E
}else{F=E
}
V=base.I64_div_u_s(B|F<<16,h)
n=x
o=base.I32_wrap_i64(V)
y=int32(uint32(e)>>31)
}
*_i32(a,uint32(b)+16)=n
if y!=0{p=0-o
}else{p=o
}
*_i32(a,uint32(b)+20)=p
r=base.I64_extend_i32_s(p)
W=int64(*_i16(a,uint32(c)+72))
G=r*W
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(G+G>>(uint(i)%64)+j)>>(uint(k)%64)))&g
X=int64(*_i16(a,uint32(c)+70))
H=X*r
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
Y=int64(*_i16(a,uint32(c)+74))
I=Y*r
z=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64)))+z)&g
Z=int64(*_i16(a,uint32(c)+76))
J=Z*base.I64_extend_i32_s(n)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64)))+z)&g
}else{*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
Q=int32(*_i16(a,uint32(l)))
*_i32(a,uint32(b)+32)=Q<<6
*_i32(a,uint32(b)+36)=d
}
R= *_i32(a,uint32(c)+204)
q=6
*_i32(a,uint32(l0)+24)=R<<(uint(q)%32)
S=int32(*_i16(a,uint32(c)+236))
*_i32(a,uint32(l0)+36)=S<<(uint(q)%32)
A=0
T= *_i32(a,uint32(c)+208)
*_i32(a,uint32(l0)+28)=A-T<<(uint(q)%32)
return A
}
func Fn31186(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,f,g,d,h,i,j,b int32
a=0
if l0==a{b=a
goto a
}
if l1==0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+68))
if e==0{b=a
goto a
}
f=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
if f==0{b=a
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+88))
d=Fn30744(m,l1,g)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
if d==0{b=a
goto a
}
i= *(*int32)(unsafe.Add(c,uint32(l0)+76))
j= *(*int32)(unsafe.Add(c,uint32(d)))
b=i+j<<4
a:return b
b:return 0
}
func Fn31262(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+12)=b
c= *_i32(a,uint32(b)+8)
if c!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn31271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(g)+48)
if b==0{goto b
}
h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=150
goto d
c:return 0
}
func Fn31338(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,i,c,j int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+196)
b=d
c:e=Fn30819(m,b,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto d
}
if l0==0{goto e
}
i= *_i32(a,uint32(l0)+184)
c=i
f: *_i32(a,uint32(c))=84
Fn25806(m,l0,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b=0
goto c
a:return
d:if l2!=0{goto g
}
h:Fn30821(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
g:g= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,l1,g,l2)
goto h
e:c=0
goto f
}
func Fn31352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(g)+48)
if b==0{goto b
}
h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=150
goto d
c:return 0
}
func Fn31357(m*base.Module,l0 int32,l1 int32){a:=m.M
var as,f,d,g,at,au,G,H,b,I,J,j,av,o,K,p int32
var L,N,O,P,q,Q,aw,ax,ay,az,r,R,S,s,T,U int32
var aA,t,V,h,e,i,aB,aC,W,c,X,Y,k,aD,u,Z int32
var v,aa,ab,ac,ad,w,ae,aE,aF,aG,aH,x,af,ag,y,ah int32
var ai,aI,z,aj int32
var aJ,aK,aL,l,ak,A,B,C,al,am,an,n,ao,D,E,F int64
var ap,aq,ar int64
as= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+28)=as
aJ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+20)=aJ
aK= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+12)=aK
aL= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+4)=aL
f= *_i32(a,uint32(l1+12))
d=l0+48
g= *_i32(a,uint32(l1+4))
at= *_i32(a,uint32(l0+0)+492)
if g==at{goto c
}
d: *_i32(a,uint32(d)+448)=f
*_i32(a,uint32(d)+444)=g
*_i32(a,uint32(d)+4)=f
*_i32(a,uint32(d))=g
G= *_i32(a,uint32(d)+216)
if G==0{goto a
}
H=0
l=base.I64_extend_i32_s(g)
b=l0+H
I=H
J=G
e:j=b+292
av= *_i32(a,uint32(j))
*_i32(a,uint32(j))=av& -2
o=b+276
K= *_i32(a,uint32(b+268))
ak=base.I64_extend_i32_s(K)*l
A=63
B=32768
C=16
p=f+base.I32_wrap_i64(int64(uint64(ak+ak>>(uint(A)%64)+B)>>(uint(C)%64)))
*_i32(a,uint32(o))=p
*_i32(a,uint32(b+272))=p
L=b+288
N=b+280
O= *_i32(a,uint32(N))
al=base.I64_extend_i32_s(O)*l
P=f+base.I32_wrap_i64(int64(uint64(al+al>>(uint(A)%64)+B)>>(uint(C)%64)))
*_i32(a,uint32(L))=P
*_i32(a,uint32(b+284))=P
am=base.I64_extend_i32_s(K-O)*l
if uint32(base.I32_wrap_i64(int64(uint64(am+am>>(uint(A)%64)+B)>>(uint(C)%64)))+48)<=96{goto f
}
t=J
g:V=I+1
if uint32(V)<uint32(t){b=b+28
I=V
J=t
goto e
}
a:h= *_i32(a,uint32(l1+16))
e=l0+500
i= *_i32(a,uint32(l1+8))
aB= *_i32(a,uint32(l0+452)+492)
if i==aB{goto h
}
i: *_i32(a,uint32(e)+448)=h
*_i32(a,uint32(e)+444)=i
*_i32(a,uint32(e)+4)=h
*_i32(a,uint32(e))=i
W= *_i32(a,uint32(e)+216)
if W==0{goto b
}
n=base.I64_extend_i32_s(i)
c=l0+452
X=0
Y=W
j:k=c+292
aD= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aD& -2
u=c+276
Z= *_i32(a,uint32(c+268))
ao=base.I64_extend_i32_s(Z)*n
D=63
E=32768
F=16
v=h+base.I32_wrap_i64(int64(uint64(ao+ao>>(uint(D)%64)+E)>>(uint(F)%64)))
*_i32(a,uint32(u))=v
*_i32(a,uint32(c+272))=v
aa=c+288
ab=c+280
ac= *_i32(a,uint32(ab))
ap=base.I64_extend_i32_s(ac)*n
ad=h+base.I32_wrap_i64(int64(uint64(ap+ap>>(uint(D)%64)+E)>>(uint(F)%64)))
*_i32(a,uint32(aa))=ad
*_i32(a,uint32(c+284))=ad
aq=base.I64_extend_i32_s(Z-ac)*n
if uint32(base.I32_wrap_i64(int64(uint64(aq+aq>>(uint(D)%64)+E)>>(uint(F)%64)))+48)<=96{goto k
}
z=Y
l:aj=X+1
if uint32(aj)<uint32(z){c=c+28
X=aj
Y=z
goto j
}
b:return
c:au= *_i32(a,uint32(d)+448)
if au==f{goto a
}
goto d
f:q=32
Q=(p+q)& -64
*_i32(a,uint32(o))=Q
aw=Fn30780(m,Q,g)
a=m.M
ax= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ax|1
ay= *_i32(a,uint32(o))
az= *_i32(a,uint32(N))
r=aw-az
R=r>>31
an=base.I64_extend_i32_u(r^R-R)*l
S=base.I32_wrap_i64(int64(uint64(an+an>>63+32768)>>16))
if q<=S{goto m
}
s=0
n:T=0
if r<T{goto o
}
U=T-s
p: *_i32(a,uint32(L))=ay+U
aA= *_i32(a,uint32(d)+216)
t=aA
goto g
m:s=(S+q)&2147483584
goto n
o:U=s
goto p
h:aC= *_i32(a,uint32(e)+448)
if aC==h{goto b
}
goto i
k:w=32
ae=(v+w)& -64
*_i32(a,uint32(u))=ae
aE=Fn30780(m,ae,i)
a=m.M
aF= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aF|1
aG= *_i32(a,uint32(u))
aH= *_i32(a,uint32(ab))
x=aE-aH
af=x>>31
ar=base.I64_extend_i32_u(x^af-af)*n
ag=base.I32_wrap_i64(int64(uint64(ar+ar>>63+32768)>>16))
if w<=ag{goto q
}
y=0
r:ah=0
if x<ah{goto s
}
ai=ah-y
t: *_i32(a,uint32(aa))=aG+ai
aI= *_i32(a,uint32(e)+216)
z=aI
goto l
q:y=(ag+w)&2147483584
goto r
s:ai=y
goto t
}
func Fn31369(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0)+2756)=l1
b= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+2748)=b
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+4)=c
d= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=d
e= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+8)=e
f= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+16)=f
return 0
}
func Fn31390(m*base.Module,l0 int32)int32{a:=m.M
var b int32
*_i64(a,uint32(l0)+48)=2333
*_i64(a,uint32(l0)+40)=1181116008067
*_i64(a,uint32(l0)+32)=1181116007400
*_i64(a,uint32(l0)+24)=1717986918900
b=1
*_u8(a,uint32(l0)+20)=uint8(b)
*_i64(a,uint32(l0)+12)=128849018966
return 0
}
func Fn31409(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b=0
*_i32(a,uint32(l0)+1960)=b
*_i32(a,uint32(l0)+1444)=b
*_i32(a,uint32(l0)+928)=b
*_i32(a,uint32(l0)+412)=b
*_i32(a,uint32(l0)+208)=b
*_i32(a,uint32(l0)+4)=b
c= *_i32(a,uint32(l0))
Fn30730(m,c,l0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn31424(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,f,d int32
e=m.G0
a=e-16
m.G0=a
c=Fn30728(m,l0,4,a+12)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
d= *(*int32)(unsafe.Add(b,uint32(a)+12))
if d==0{*(*int32)(unsafe.Add(b,uint32(c)))=l0
}else{}
*(*int32)(unsafe.Add(b,uint32(l1)))=c
m.G0=a+16
return d
}
func Fn31602(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,g,e,f int32
b= *_i32(a,uint32(l0))
if b==0{return 0
}
c=b-1
d=c*28
g= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(g+c<<2))
if e!=0{f=d-base.I32_clz(e)+32
}else{f=d
}
return f
}
func Fn31605(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,c,g,d,e int32
f=m.G0
a=f-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
if l0!=0{goto a
}
b:m.G0=a+16
return
a:c=l0
c:Fn31597(m,c)
b=m.M
g=m.ExcPending
if g!=0{goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(a)+12))=d+4
e= *(*int32)(unsafe.Add(b,uint32(d)))
if e!=0{c=e
goto c
}
goto b
d:return
}
func Fn31732(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,g,h,c,i,j,k,d,l,e int32
var n,o int64
b=0
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+160)
n=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,l1+1,b,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+160)
o=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,l1,c,c,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
l= *_i32(a,uint32(l2))
if l<=d{goto b
}
e=d
c:return e
a:return 0
b:e=base.I32_wrap_i64(n-o)
goto c
}
func Fn31736(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,h int32
b=0
i= *_i32(a,uint32(l1))
if i<=b{goto a
}
h=b
b:return h
a:c=int32(*_i8(a,uint32(l0)+123))
if c!=0{goto c
}
d:g=12
e:j= *_i32(a,uint32(l0+g))
h=j
goto b
c:d=int32(*_i8(a,uint32(l0)+102))
e=0
if e<d{goto f
}
f=e
g:if f<c{g=96
goto e
}
goto d
f:f=d
goto g
}
func Fn31749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,p,q,r,s,t,e,f,g,h,u,v,i,j,b int32
var w,x,k,l,c,y,n int32
if l0!=l1{goto d
}
e:e=12
f=l0+e
g=l1+e
h=9844351
u=int32(*_u8(a,uint32(g)+4))
switch u{case 0:b=h
goto a
case 1:goto f
case 2:goto g
default:}
h:base.Wasm_trap_unreachable()
for{}
c:return n
d:o= *_i32(a,uint32(l0))
d=4
p= *_i32(a,uint32(o-d))
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r-d))
t= *_i32(a,uint32(s)+4)
if q!=t{n=0
goto c
}
goto e
i:n=base.B2i32(y==0)
goto c
b:y=Fn37990(m,b,c)
a=m.M
goto i
j:c=l0+31
goto b
a:w=int32(*_u8(a,uint32(f)+4))
switch w{case 0:c=h
goto b
case 1:goto j
case 2:goto k
default:goto h
}
f:b=l1+31
goto a
g:v= *_i32(a,uint32(g)+28)
i= *_i32(a,uint32(v)+4)
if i!=0{goto l
}
j=9844351
m:b=j
goto a
l:j=i
goto m
k:x= *_i32(a,uint32(f)+28)
k= *_i32(a,uint32(x)+4)
if k!=0{goto n
}
l=9844351
o:c=l
goto b
n:l=k
goto o
}
func Fn31777(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,c int32
b=0
d= *_i32(a,uint32(l2))
if d<=b{goto b
}
c=b
c:return c
b:e=Fn31796(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn31771(m,l0,base.F64_convert_i32_s(l1+25),1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn31796(m,l0,g,l2)
a=m.M
j=m.ExcPending
if j==0{k= *_i32(a,uint32(l2))
c=base.B2i32(e==i)&base.B2i32(k<=0)
goto c
}
a:return 0
}
func Fn31787(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+88)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,6,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *_i32(a,uint32(l1))
j=m.G0
m.G0=j+32
return base.B2i32(360<g)&base.B2i32(i<=0)
}
}
func Fn31860(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+76)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+76)=l1
i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn31861(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+12)
b=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
b:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+68)
m.T0[j].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn31864(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+16)
b=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
b:l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+80)
m.T0[j].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn32037(m*base.Module,l0 int32)int32{a:=m.M
var b,d int32
var c int64
b=2
*_u16(a,uint32(l0)+32)=uint16(b)
*_i32(a,uint32(l0)+24)=b
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+28)=26254004
*_i32(a,uint32(l0))=25842148
Fn35503(m,l0+28)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return l0
}
func Fn32042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f int32
var c int64
b=2
*_u16(a,uint32(l0)+32)=uint16(b)
*_i32(a,uint32(l0)+24)=b
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+28)=26254004
*_i32(a,uint32(l0))=25842148
Fn35503(m,l0+28)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn32041(m,l0,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn32086(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b int32
*_i32(a,uint32(l0))=25842336
c=l0+4
*_i64(a,uint32(c)+124)=20
d=0
*_u8(a,uint32(c))=uint8(d)
b=0
*_i32(a,uint32(l0)+280)=b
*_u8(a,uint32(l0)+148)=uint8(b)
*_i32(a,uint32(l0)+144)=8
*_i32(a,uint32(l0)+140)=l0+152
*_u8(a,uint32(l0)+136)=uint8(b)
return l0
}
func Fn32098(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)+24))
switch c{case 0:b=1
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return b
b:f= *_i32(a,uint32(l0)+20)
b=base.B2i32(f==l1)
goto a
c:d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(l0)+8)
return base.B2i32(d==l1)&base.B2i32(e==l2)
}
func Fn32101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(b)+4)
if l1!=d{goto a
}
e=int32(*_u8(a,uint32(l0)+12))
if e!=0{goto c
}
b:g=1
*_u8(a,uint32(l0)+13)=uint8(g)
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=c+l3
*_i32(a,uint32(b)+8)=c+l2
a:return
c:f=int32(*_u8(a,uint32(l0)+13))
if f!=0{goto a
}
goto b
goto b
}
func Fn32102(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e int32
if l1==0{}else{b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(b)+4)
if d== -1{}else{c= *_i32(a,uint32(b)+8)
if c== -1{}else{*_i32(a,uint32(b)+8)=l1+c
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=e+l1
}
}
}
return
}
func Fn32177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var b,e,a,f,g,c,d int32
b=0
e= *(*int32)(unsafe.Add(h,uint32(l2)))
if e<=b{goto a
}
d=b
b:return d
a:a=l1+78
if a&3!=0{goto c
}
f=base.I32_rem_s(a,int32(100))
if f!=0{goto d
}
g=base.I32_rem_s(a,int32(400))
if g!=0{goto e
}
c=366
f:d=c
goto b
c:return 365
d:return 366
e:c=365
goto f
}
func Fn32196(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,d,h,i,e,j,c int32
b=1
f=int32(*_i8(a,uint32(l0+101)))
g=int32(*_i8(a,uint32(l0+119)))
if g<f{goto b
}
d=19
c:if d==19{goto d
}
i=int32(*_i8(a,uint32(l0)+101))
if i<=0{c=b
goto a
}
e=8
e:j= *_i32(a,uint32(e+l0))
c=j
a:return c
b:d=b
goto c
d:h=int32(*_i8(a,uint32(l0)+119))
if h<=0{c=b
goto a
}
e=80
goto e
}
func Fn32204(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+88)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,6,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *_i32(a,uint32(l1))
j=m.G0
m.G0=j+32
return base.B2i32(g==355)&base.B2i32(i<=0)
}
}
func Fn32241(m*base.Module,l0 int32)int32{a:=m.M
var d,b,c,e,f,g,h int32
d=m.G0
b=d-16
m.G0=b
c=Fn34278(m,256)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto c
}
b:m.G0=b+16
return c
a:return 0
c:f=Fn32116(m,c,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(f))=25848816
*_i32(a,uint32(b)+12)=0
Fn32239(m,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn32263(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25849160
b=Fn35521(m,l0+196)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+132)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,l0)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn32274(m*base.Module,l0 int32)int32{a:=m.M
var v,e,w,h,x,i,j,y,k,c,p,d,b,l,q,z int32
var r,A,n,B,C,s,t,o,D,f,g,u int32
v=m.G0
e=v-16
m.G0=e
w=int32(*_u16(a,uint32(l0)+4))
if 32<=uint32(w){goto e
}
u=0
f:m.G0=e+16
return u
e:h=0
*_i32(a,uint32(e)+12)=h
x= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(l0)+4))
if i<h{goto g
}
j=i>>5
h:if uint32(j)<=uint32(h){d=65535
goto a
}
y= *_i32(a,uint32(l0)+16)
if i&2!=0{goto i
}
k=y
j:c=int32(*_u16(a,uint32(k+0)))
if c&63488!=55296{d=c
goto a
}
if c&1024==0{goto k
}
d=c
a:b=d
l:l=e+12
q= -1
if l==0{f=q
goto b
}
z= *_i32(a,uint32(l))
if 0<z{f=q
goto b
}
if 1114112<=uint32(b){goto m
}
if uint32(b)<=55295{n=int32(uint32(b)>>4)&268435454+26129888
goto d
}
if uint32(b)<56320{goto n
}
r=0
o:if uint32(b)<=65535{n=int32(uint32(b)>>4)&268435454+r+26129888
goto d
}
A=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[40])))
n=int32(uint32(b)>>4)&126+A<<1+26129888
d:B=int32(*_u16(a,uint32(n)))
C=int32(*_u16(a,uint32(B<<3+b&31<<1)+uint32(_consts[41])))
s= *_i32(a,uint32(C<<2)+uint32(_consts[293]))
t=s&1023
o=s&4095
if uint32(o)<1024{f=t
goto b
}
if uint32(o)<2048{goto p
}
if uint32(o)<3072{goto q
}
D=int32(*_u16(a,uint32(t<<1)+uint32(_consts[294])))
f=D
b:g=f
c:u=base.B2i32(g!=19)
goto f
g:j=x
goto h
i:k=l0+6
goto j
k:if 1==j{d=c
goto a
}
p=int32(*_u16(a,uint32(k+2)))
if p&64512!=56320{d=c
goto a
}
b=c<<10+p-56613888
goto l
m: *_i32(a,uint32(l))=1
g= -1
goto c
n:r=640
goto o
p:g=0
goto c
q:g=1
goto c
}
func Fn32275(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25849456
b=Fn34827(m,l0+212)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34827(m,l0+144)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=25849596
f=Fn34827(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34827(m,l0+4)
a=m.M
i=m.ExcPending
if i==0{return l0
}
a:return 0
}
func Fn32305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,h,b,c,d int32
var e int64
*_i32(a,uint32(l0))=25852212
f=Fn32042(m,l0+8,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
*_i32(a,uint32(l0)+104)=l2
h= *_i32(a,uint32(l3))
if 0<h{}else{b=0
e=int64(*_u32(a,uint32(f)+24))
if uint64(e)<6{c=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(e<<3)%64)))
}else{c=b
}
if c&1!=0{d=l2
}else{d=b
}
if d!=0{}else{*_i32(a,uint32(l3))=1
}
}
return
}
func Fn32344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,d,i,e,j,k,l,f,g int32
c=0
h= *_i32(a,uint32(l1))
if c<h{g=c
}else{b= *_i32(a,uint32(l0)+108)
d= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(d)+4)
if i<=b{g=c
}else{*_i32(a,uint32(l0)+108)=b+1
e=0
if b<e{f=e
}else{j= *_i32(a,uint32(d)+4)
if j<=b{f=e
}else{k= *_i32(a,uint32(d)+12)
l= *_i32(a,uint32(k+b<<2))
f=l
}
}
g=f
}
}
return g
}
func Fn32424(m*base.Module,l0 int32)int32{a:=m.M
var g,h,b,i,j,k,l,n,c,d,e,f int32
g= *_i32(a,uint32(l0)+12)
if g!=0{h=int32(*_u8(a,uint32(l0)+16))
if h&1!=0{b=0
}else{b=3
}
return b
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+16)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
n=int32(*_u8(a,uint32(l0)+16))
c=n&1
if c!=0{d=0
}else{d=3
}
if c!=0{e=1
}else{e=2
}
if k!=0{f=d
}else{f=e
}
return f
}
func Fn32441(m*base.Module)int32{a:=m.M
var b,c,d,e,f int32
b= *(*int32)(unsafe.Add(a,_consts[295]))
if b==2{goto b
}
c=Fn35370(m,28248000)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32438(m,28247264)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[296]))=0
Fn35371(m,28248000)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:return 28247264
a:return 0
}
func Fn32495(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
c= *_i32(a,uint32(l3))
if c<=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
if b==0{goto d
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
m.T0[e].(func(*base.Module,int32,int32,int32,int32))(m,b,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn32505(m,l2+148,l1,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d: *_i32(a,uint32(l3))=5
return
a:return
}
func Fn32496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c int32
if l1!=0{c=l1
goto a
}
d= *_i32(a,uint32(l0)+428)
if d!=0{c=d
goto a
}
e=Fn33114(m,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
b= *_i32(a,uint32(l0)+428)
if b!=0{goto d
}
c: *_i32(a,uint32(l0)+428)=e
c=e
a:return c
b:return 0
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto c
goto c
}
func Fn32517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g int32
_=e
b=Fn35514(m,l0,l1+l2<<6)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=int32(*_u8(a,uint32(b)+4))
if d&1==0{goto b
}
e=Fn35527(m,b,l1+320)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*_u8(a,uint32(b)+4))
if g&1==0{goto b
}
*_i32(a,uint32(l3))=5
b:return
a:return
}
func Fn32550(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var a,b,c,d,e,i,f,g int32
if l1&512!=0{a=196
}else{a=68
}
if l1&256!=0{b=4
}else{b=a
}
c=768
if l1&c==c{d=132
}else{d=b
}
e=l0+d
i= *(*int32)(unsafe.Add(h,uint32(e)+8))
f=int32(*(*int16)(unsafe.Add(h,uint32(e)+4)))
if f<0{g=i
}else{g=f>>5
}
return g
}
func Fn32558(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b=l0+l1&255*264
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(f)+8)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+4,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn32559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b=l0+l1&255*264
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,b+4,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn32560(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b=l1+l2&255*264
f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(f)+16)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,l0,b+4,l2)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn32569(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25857024
b=Fn35521(m,l0+196)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+132)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,l0)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn32578(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+80)=b
*_i64(a,uint32(l0)+72)= -4294967296
*_u16(a,uint32(l0)+68)=uint16(b)
c=2
*_u16(a,uint32(l0)+8)=uint16(c)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25857368
*_i32(a,uint32(l0+84))=b
return l0
}
func Fn32619(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int64
if uint32(l2-1)<=998{b=int64(*_u16(a,uint32(l1)+4))
c=int64(*_u32(a,uint32(l1)+8))
*_i64(a,uint32(l0)+4)=b|(base.I64_extend_i32_u(l2<<16)|c<<32)
*_i32(a,uint32(l0))=0
return
}
*_i32(a,uint32(l0)+4)=65810
*_i32(a,uint32(l0))=3
return
}
func Fn32723(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
if l0!=l1{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:d= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=d
e=int32(*_u16(a,uint32(l1)+4))
*_u16(a,uint32(l0)+4)=uint16(e)
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l1))=0
goto b
c:Fn34280(m,b)
a=m.M
c=m.ExcPending
if c==0{goto d
}
return
}
func Fn32755(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d int32
a=Fn32060(m,l0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(a)+108))=256
*(*int64)(unsafe.Add(b,uint32(a)+88))=3
*(*int64)(unsafe.Add(b,uint32(a)+80))=6294967296
d=1
*(*uint8)(unsafe.Add(b,uint32(a)+76))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)))=25861952
*(*int32)(unsafe.Add(b,uint32(a)+96))=0
return a
}
func Fn32764(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l4))
if f<=0{goto b
}
b=l2
c:k=m.G0
m.G0=k+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+44)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
j=m.ExcPending
if j==0{b=i
goto c
}
return 0
}
func Fn32790(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,c,d,e,f,g,k,h,l,n,o,i,p,q int32
_=p
j=int32(*_u16(a,uint32(l0)+98))
if j!=0{goto b
}
h=Fn32066(m,l0,1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if h!=0{goto c
}
n=Fn34392(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=n
d:p=Fn35198(m,i,l1,4,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:b=l1
c=l0+98
d=3
e:e=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b))=uint16(e)
if e==0{goto f
}
f=2
g=1
if uint32(g)<uint32(d){b=b+f
c=c+f
d=d-g
goto e
}
f:k=0
*_u16(a,uint32(l1)+6)=uint16(k)
return
a:return
c:i=h
goto d
}
func Fn32852(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
*_i32(a,uint32(l0))=25863940
b=int32(*_u8(a,uint32(l0)+40))
if b!=0{goto b
}
c: *_i32(a,uint32(l0))=25862932
e=int32(*_u8(a,uint32(l0)+12))
if e!=0{goto d
}
a:Fn38023(m,l0)
a=m.M
return
b:c= *_i32(a,uint32(l0)+32)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
e:return
d:f= *_i32(a,uint32(l0)+4)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto a
goto a
}
func Fn32905(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
var f,g int64
_=d
c=2
*_u16(a,uint32(l0)+8)=uint16(c)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25866104
b=4
d=Fn35527(m,l0+b,l1+b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *_i64(a,uint32(l1)+74)
*_i64(a,uint32(l0)+74)=f
g= *_i64(a,uint32(l1)+68)
*_i64(a,uint32(l0)+68)=g
return l0
}
func Fn32914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
*_i32(a,uint32(l0)+28)=l5
*_i32(a,uint32(l0)+24)=1
*_i32(a,uint32(l0)+20)=l4
*_i32(a,uint32(l0)+16)=l2
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25866260
return l0
}
func Fn32915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b int32
*_i32(a,uint32(l0)+28)=l6
*_i32(a,uint32(l0)+20)=l5
*_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25866260
if l4!=0{b=2
}else{b=3
}
*_i32(a,uint32(l0)+24)=b
return l0
}
func Fn32936(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,c,n int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+100)
if b!=0{goto b
}
k=Fn33586(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
c=k
d:n=m.G0
m.G0=n+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+52)
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j==0{c=i
goto d
}
c:return 0
}
func Fn32937(m*base.Module,l0 int32,l1 float64,l2 int32)int32{b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(d)+24))
m.T0[e].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,l1,0,a+12,a+8,l2)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(b,uint32(a)+8))
m.G0=a+16
return base.B2i32(g!=0)
}
func Fn33033(m*base.Module,l0 int32)int32{var a,b,c,d,e,f int32
a=l0+1
b=18
c=base.I32_div_s(a,b)
d=base.I32_rem_s(c,int32(254))
e=base.I32_div_s(a,int32(4572))
f=base.I32_rem_s(e,int32(251))
return(a-c*b)*14+2|(d<<8+512)|(f<<16+262144)| -33554432
}
func Fn33037(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
var g int64
b= *_i32(a,uint32(l1))
if 0<b{goto a
}
b:g=Fn33062(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
if g==4311744768{goto a
}
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+360)=d
e= *_i32(a,uint32(l1))
if e<=0{goto b
}
a:f= *_i32(a,uint32(l0)+16)
return f
c:return 0
}
func Fn33149(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,a,c,d int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if uint32(l1)<uint32(e){f= *(*int32)(unsafe.Add(b,uint32(l0)+32))
a=f
for{c= *(*int32)(unsafe.Add(b,uint32(a)))
if uint32(c)<=uint32(l1|65535){a=a+4
continue
}
break
break
}
d=c<<24+l1
}else{d=l1
}
return d
}
func Fn33177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+28))
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,a+12)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn33178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+36))
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,a+12)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn33184(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+96))
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,a+12)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn33185(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+92))
m.T0[g].(func(*base.Module,int32,int32,int32,int32))(m,l0,5,l1,a+12)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
}
func Fn33192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,c,f,g,h,i int32
_=h
d=m.G0
a=d+ -64
m.G0=a
e=2
*(*uint16)(unsafe.Add(b,uint32(a)+4))=uint16(e)
*(*int32)(unsafe.Add(b,uint32(a)))=26254004
if l2!=0{goto b
}
c=a
c:f=Fn34757(m,l0,l1,c,l3)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
m.G0=a- -64
return f
b:c=l2
goto c
a:return 0
}
func Fn33284(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+192)
if b==0{goto b
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+20)
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn33300(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g int32
_=e
c=2
*_u16(a,uint32(l0)+4)=uint16(c)
*_i32(a,uint32(l0))=26254004
b= *_i32(a,uint32(l1)+124)
if b==0{goto a
}
d=int32(*_u8(a,uint32(b)+121))
if d==0{goto a
}
e=Fn35515(m,l0,b+4,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn35503(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
b:return
}
func Fn33338(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,e,f,g,i,j,k,c,l,d int32
b=0
h= *_i32(a,uint32(l1))
if b<h{d=b
}else{e= *_i32(a,uint32(l0)+112)
if e==0{d=b
}else{f= *_i32(a,uint32(l0)+108)
g=0
if f<g{c=g
}else{i= *_i32(a,uint32(e)+4)
if i<=f{c=g
}else{j= *_i32(a,uint32(e)+12)
k= *_i32(a,uint32(j+f<<2))
c=k
}
}
if c==0{d=b
}else{l= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=l+1
d=c
}
}
}
return d
}
func Fn33366(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f,g int32
_=f
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+16)
if c!=0{goto d
}
e:f=Fn34397(m,l0+20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return l0
b:Fn34825(m,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+8)=0
goto c
}
a:return 0
d:Fn34825(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto e
}
func Fn33418(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
if d<=c{*_i32(a,uint32(l0)+8)=l1
f= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+12)=f+(c-d)
e=1
}else{e=0
}
return e
}
func Fn33526(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+324)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+324)=l1
i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn33628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b=0
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+36)
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b,l1,l3,1,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn32055(m,l2,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn33638(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l0)+188)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+40)
if c!=0{goto e
}
b:j= *_i32(a,uint32(l0)+44)
Fn35245(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+48)
Fn35245(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
c:d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+4)
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
e:g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn33649(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:Fn34280(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33652(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b=Fn34278(m,8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25886168
Fn35368(m,28249012)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=c
f= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=f+1
g= *(*int32)(unsafe.Add(a,_consts[297]))
Fn37808(m,g)
a=m.M
goto b
goto b
}
func Fn33671(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+60)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
k=m.G0
m.G0=k+32
return i
}
}
func Fn33690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,f,b,g int32
Fn35368(m,28249088)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto c
}
d:f= *(*int32)(unsafe.Add(a,_consts[298]))
Fn37808(m,f)
a=m.M
b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
b:return
a:return
c:Fn33689(m,l0,l4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto d
e:Fn33691(m,l0,b,l1,l2,l2,l3,l4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn33723(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0==25887388{goto a
}
if l0==0{goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn33738(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0==25886724{goto a
}
if l0==0{goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn33753(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e,f int32
var g int64
_=e
a=Fn34278(m,76)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b: *(*int32)(unsafe.Add(b,uint32(a)))=25887556
c=4
e=Fn35514(m,a+c,l0+c)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=25887608
g= *(*int64)(unsafe.Add(b,uint32(l0)+68))
*(*int64)(unsafe.Add(b,uint32(a)+68))=g
goto c
}
func Fn33773(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25887716
b= *_i32(a,uint32(l0)+84)
if b==0{goto a
}
if b==l0+88{goto a
}
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
a: *_i32(a,uint32(l0))=25887556
d=Fn35521(m,l0+4)
a=m.M
e=m.ExcPending
if e==0{return l0
}
b:return 0
}
func Fn33851(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,e,f,c,g,h int32
d=m.G0
a=d-16
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l2)))
f= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
c=8
g=Fn33861(m,f+c,e+c,l0,a+12)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=a+16
return 0-g
}
func Fn33893(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c int32
b=0
d= *_i32(a,uint32(l2))
if d<=b{goto a
}
c=b
b:return c
a:if!(224<=uint32(l1)){e= *_i32(a,uint32(l0+int32(uint32(l1)>>3)&536870908))
c=int32(uint32(e)>>(uint(l1)%32))&1
goto b
}
*_i32(a,uint32(l2))=1
return 0
}
func Fn33894(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l2))
if c<=0{goto a
}
b:return
a:if!(224<=uint32(l1)){b=l0+int32(uint32(l1)>>3)&536870908
d= *_i32(a,uint32(b))
*_i32(a,uint32(b))=int32(int64(d)|int64(int32(1)<<(uint(l1)%32)))
goto b
}
*_i32(a,uint32(l2))=1
return
}
func Fn33900(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,j,f,h,k,c,l,i,d,n,o,p,q,r,b,e int32
var s int32
g=0
j=m.G0
f=j-16
m.G0=f
*_i32(a,uint32(f)+12)=g
h=f+12
k= *_i32(a,uint32(h))
if k<=g{goto c
}
d:e=0
b:if e!=0{goto e
}
f:m.G0=f+16
return
c:if l0==0{goto g
}
c=3
l= *_i32(a,uint32(l0)+4)
if l!=944111087{b=c
goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{e=l0
goto b
}
d= *_i32(a,uint32(i))
if d==0{b=c
goto a
}
n= *_i32(a,uint32(d))
if n!=944111087{b=c
goto a
}
o=int32(*_u8(a,uint32(d)+4))
if o!=2{b=c
goto a
}
p=int32(*_u8(a,uint32(d)+5))
if p!=0{b=c
goto a
}
q=int32(*_u8(a,uint32(d)+6))
if q!=0{b=c
goto a
}
r=int32(*_u8(a,uint32(d)+7))
if r==0{e=l0
goto b
}
b=c
a: *_i32(a,uint32(h))=b
goto d
g:b=1
goto a
e: *_i32(a,uint32(e)+24)=l1
s= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=s|16
goto f
}
func Fn33932(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,c int32
d=0
*_i32(a,uint32(l0)+360)=d
*_i32(a,uint32(l0)+16)=d
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
e=int32(*_u16(a,uint32(b)+8))
if e&1!=0{f=2
}else{f=e&30
}
*_u16(a,uint32(b)+8)=uint16(f)
}else{}
g=1
*_u8(a,uint32(l0)+472)=uint8(g)
h= *_i32(a,uint32(l0)+400)
*_i32(a,uint32(l0)+384)=h
i= *_i32(a,uint32(l0)+388)
c=i+l1<<(uint(g)%32)
*_i32(a,uint32(l0)+392)=c
*_i32(a,uint32(l0)+380)=c
*_i32(a,uint32(l0)+376)=c
return
}
func Fn34088(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,d,i int32
_=f
b= *_i32(a,uint32(l0)+140)
if b!=0{goto c
}
d:f=Fn35874(m,l0+116)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(l0)+60)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+4)
if d!=0{goto g
}
b:return l0
c:Fn35245(m,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
a:return 0
e:Fn35245(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto f
g:Fn35245(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn34125(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d,g,h int32
_=g
b=Fn34278(m,148)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c:c=Fn34168(m,b,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(c)+76)=0
*_i32(a,uint32(c))=25892712
d=84
g=Fn35514(m,c+d,l0+d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn34171(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
_=k
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+32)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+16)
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,0,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34214(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,d,i,j int32
_,_,_=e,g,i
*_i32(a,uint32(l0))=25894868
b=4
e=Fn34402(m,l0+b,l1+b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=40
g=Fn34402(m,l0+c,l1+c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=76
i=Fn34402(m,l0+d,l1+d)
a=m.M
j=m.ExcPending
if j==0{return l0
}
a:return 0
}
func Fn34284(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
if l0!=0{a=l0
for{b=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
if uint32((b-65)&255)<26{c=b|32
}else{c=b
}
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(c)
if c&255!=0{a=a+1
continue
}
break
break
}
}else{}
return l0
}
func Fn34285(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
if l0!=0{a=l0
for{b=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
if uint32((b-97)&255)<26{c=b-32
}else{c=b
}
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(c)
if c&255!=0{a=a+1
continue
}
break
break
}
}else{}
return l0
}
func Fn34350(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
for{b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=b+1
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e))
c= *_i32(a,uint32(f+b*12))
if c==0{continue
}
break
break
}
g= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=g+1
return c
}
func Fn34391(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,c,d int32
e=int32(*_u8(a,uint32(l0)+4))
switch e{case 0:d=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return d
b:d=l0+19
goto a
c:f= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(f)+4)
if b!=0{goto d
}
c=9844351
e:return c
d:c=b
goto e
}
func Fn34485(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c,d,e,f int32
var g,b float64
c= *_i32(a,uint32(l1))
switch c-12{case 0:goto a
case 1:goto b
default:b=float64(-1.23456789e+08)
}
c:return b
b:e= *_i32(a,uint32(l0)+88)
f=int32(*_i16(a,uint32(l1)+10))
g= *_f64(a,uint32(e+f<<3))
b=g
goto c
a:d=int32(*_i16(a,uint32(l1)+10))
return base.F64_convert_i32_s(d)
}
func Fn34486(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var e,b,c,f,g,h int32
var i,d float64
e= *_i32(a,uint32(l0)+76)
b=e+l1<<4
c= *_i32(a,uint32(b))
if c&-2==12{goto a
}
d=float64(0)
b:return d
a:if c!=12{g= *_i32(a,uint32(l0)+88)
h=int32(*_i16(a,uint32(b)+10))
i= *_f64(a,uint32(g+h<<3))
d=i
goto b
}
f=int32(*_i16(a,uint32(b)+10))
return base.F64_convert_i32_s(f)
}
func Fn34540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,c,d,g,h int32
_=g
e= *_i32(a,uint32(l3))
if e<=0{goto a
}
b:return l1
a:if l1==l2{*_i32(a,uint32(l3))=1
goto b
}
b=0
f= *_i32(a,uint32(l2)+8)
c=int32(*_i16(a,uint32(l2)+4))
if c<b{goto c
}
d=c>>5
d:g=Fn35560(m,l1,l2,b,d)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return l1
c:d=f
goto d
e:return 0
}
func Fn34590(m*base.Module,l0 int32)int32{d:=m.M
var c,a,f,g,e,b int32
c=0
if 212<uint32(l0){b=c
}else{a= *(*int32)(unsafe.Add(d,uint32(l0<<2)+uint32(_consts[299])))
if a==0{b=c
}else{f=int32(*(*int8)(unsafe.Add(d,uint32(a)+uint32(_consts[300]))))
if f<=0{b=c
}else{g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[301]))))
if g!=0{e=a+25958449
}else{e=0
}
b=e
}
}
}
return b
}
func Fn34670(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
var l int64
_=i
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
l=Fn35791(m,l0+112)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=base.I32_wrap_i64(l)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+68)
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,d,e,c,f,g,h,i int32
j= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l1)+4)
if l2<b{d=l2
}else{d=b
}
e=0
if e<=l2{c=d
}else{c=e
}
*_i32(a,uint32(l0))=j+c
f=b-c
if l3<f{g=l3
}else{g=f
}
h=0
if h<=l3{i=g
}else{i=h
}
*_i32(a,uint32(l0)+4)=i
return l0
}
func Fn34940(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,f,g,b,q,r,A,L,s,o,N,t,u,O,B,C int32
var D,E,h,d,i,j,k,c,v,w,F,P,x,p,Q,y int32
var z,R,G,H,I,J,l,e,K int32
if 65536<=l1{goto k
}
i=l1
l:j= *_i32(a,uint32(l0)+8)
if j==0{goto m
}
k=j+2
c=int32(*_u16(a,uint32(j)))
v= *_i32(a,uint32(l0)+12)
if 0<=v{goto n
}
if uint32(c)<48{goto o
}
if uint32(c)<64{goto p
}
if base.I32_extend16_s(c)<0{goto e
}
x=c&63
if uint32(c)<16448{p=k
goto g
}
if 32704<=uint32(c){goto q
}
p=j+4
g:if 47<uint32(x){y=p
z=x
goto h
}
Q=Fn34938(m,l0,p,x,i)
a=m.M
e=Q
a:K=e
r:return K
k:n=(int32(uint32(l1)>>10)+55232)&65535
f= *_i32(a,uint32(l0)+8)
if f==0{goto s
}
g=f+2
b=int32(*_u16(a,uint32(f)))
q= *_i32(a,uint32(l0)+12)
if 0<=q{goto t
}
if uint32(b)<48{goto u
}
if uint32(b)<64{goto v
}
if base.I32_extend16_s(b)<0{goto f
}
s=b&63
if uint32(b)<16448{o=g
goto i
}
if 32704<=uint32(b){goto w
}
o=f+4
i:if 47<uint32(s){t=o
u=s
goto j
}
N=Fn34938(m,l0,o,s,n)
a=m.M
d=N
b:if d&1==0{K=0
goto r
}
i=l1&1023|56320
goto l
s:d=0
goto b
c:d=h
goto b
f:E=0
*_i32(a,uint32(l0)+8)=E
h=E
goto c
t:if n!=b{goto f
}
*_i32(a,uint32(l0)+8)=g
r=1
*_i32(a,uint32(l0)+12)=q-r
if q!=0{h=r
goto c
}
A=int32(*_u16(a,uint32(g)))
if uint32(A)<64{h=r
goto c
}
d=int32(uint32(A)>>15)^3
goto b
u:L=Fn34938(m,l0,g,b,n)
a=m.M
d=L
goto b
j:O=int32(*_u16(a,uint32(t)))
if n!=O{goto f
}
B=t+2
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+12)=u-49
C=1
if u!=48{h=C
goto c
}
D=int32(*_u16(a,uint32(B)))
if uint32(D)<64{h=C
goto c
}
d=int32(uint32(D)>>15)^3
goto b
v:t=g
u=b
goto j
w:o=f+6
goto i
m:e=0
goto a
d:e=l
goto a
e:J=0
*_i32(a,uint32(l0)+8)=J
l=J
goto d
n:if i!=c{goto e
}
*_i32(a,uint32(l0)+8)=k
w=1
*_i32(a,uint32(l0)+12)=v-w
if v!=0{l=w
goto d
}
F=int32(*_u16(a,uint32(k)))
if uint32(F)<64{l=w
goto d
}
e=int32(uint32(F)>>15)^3
goto a
o:P=Fn34938(m,l0,k,c,i)
a=m.M
e=P
goto a
h:R=int32(*_u16(a,uint32(y)))
if i!=R{goto e
}
G=y+2
*_i32(a,uint32(l0)+8)=G
*_i32(a,uint32(l0)+12)=z-49
H=1
if z!=48{l=H
goto d
}
I=int32(*_u16(a,uint32(G)))
if uint32(I)<64{l=H
goto d
}
e=int32(uint32(I)>>15)^3
goto a
p:y=k
z=c
goto h
q:p=j+6
goto g
}
func Fn34967(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+96)
if b!=0{goto b
}
c:i=Fn35521(m,l0+24)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn34970(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o int32
_=h
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b=0
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+96)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+20)
l=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return l
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34971(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o int32
_=h
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b=0
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+96)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+24)
l=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return l
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34976(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
var e,f int64
b=Fn34278(m,24)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b!=0{*_i32(a,uint32(b))=26224340
e= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b)+4)=e
f= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+12)=f
*_i32(a,uint32(b))=26224548
d= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=d
}else{}
return b
}
func Fn34978(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,g,d int32
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=b
e= *_i32(a,uint32(l0)+16)
if b<e{c=1
*_i32(a,uint32(l0)+8)=b+c
f= *_i32(a,uint32(l0)+20)
g=int32(*_u16(a,uint32(f+b<<(uint(c)%32))))
d=g
}else{d=65535
}
return d
}
func Fn34979(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,d,g,h,e int32
b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=b
f= *_i32(a,uint32(l0)+12)
if f<b{c=1
d=b-c
*_i32(a,uint32(l0)+8)=d
g= *_i32(a,uint32(l0)+20)
h=int32(*_u16(a,uint32(g+d<<(uint(c)%32))))
e=h
}else{e=65535
}
return e
}
func Fn34982(m*base.Module,l0 int32)int32{a:=m.M
var f,b,c,g,h,d,e int32
f= *_i32(a,uint32(l0)+8)
b=f+1
c= *_i32(a,uint32(l0)+16)
if b<c{g= *_i32(a,uint32(l0)+20)
h=int32(*_u16(a,uint32(g+b<<1)))
d=h
e=b
}else{d=65535
e=c
}
*_i32(a,uint32(l0)+8)=e
return d
}
func Fn34985(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,d,g,h,e int32
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if f<b{c=1
d=b-c
*_i32(a,uint32(l0)+8)=d
g= *_i32(a,uint32(l0)+20)
h=int32(*_u16(a,uint32(g+d<<(uint(c)%32))))
e=h
}else{e=65535
}
return e&65535
}
func Fn35046(m*base.Module,l0 int32){a:=m.M
var c,b,d,f,e,g,h int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto a
}
b:return
a:b=0
c:d= *_i32(a,uint32(b+c))
if d!=0{goto d
}
e:e=b+4
if e!=80{b=e
goto c
}
g= *_i32(a,uint32(l0)+8)
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
*_i32(a,uint32(l0)+8)=0
goto b
d:Fn35031(m,d)
a=m.M
f=m.ExcPending
if f==0{goto e
}
f:return
}
func Fn35206(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,e,f,g,d,h int32
if 0<l1{goto a
}
b:Fn34280(m,l0)
b=m.M
h=m.ExcPending
if h!=0{goto c
}
return
a:c=l1
a=l0+12
d:e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if e&1!=0{goto e
}
f:d=c-1
if d!=0{c=d
a=a+16
goto d
}
goto b
e:f= *(*int32)(unsafe.Add(b,uint32(a-8)))
Fn34280(m,f)
b=m.M
g=m.ExcPending
if g==0{goto f
}
c:return
}
func Fn35208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l2))
if b<=0{goto a
}
b:return 0
a:switch l1{case 0:goto c
case 1:goto d
default:}
*_i32(a,uint32(l2))=16
goto b
d:f=Fn35207(m,l0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
h= *_i32(a,uint32(f)+8)
return h
c:c=Fn35207(m,l0,l2)
a=m.M
d=m.ExcPending
if d==0{e= *_i32(a,uint32(c))
return e
}
e:return 0
}
func Fn35289(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
e:Fn34280(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
d:b=c
f:d= *_i32(a,uint32(b)+4)
e=int32(*_u8(a,uint32(b)+12))
if e!=0{goto g
}
h:Fn34280(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{b=d
goto f
}
goto e
g:f= *_i32(a,uint32(b))
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g==0{goto h
}
a:return
}
func Fn35326(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,h,d,e,f,g int32
c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(c)+4)
h=int32(*_u8(a,uint32(b)))
if h==0{d=0
f=d
g=d
}else{e=Fn37997(m,b)
a=m.M
*_i32(a,uint32(c)+4)=b+e+1
f=b
g=e
}
if l1!=0{*_i32(a,uint32(l1))=g
}else{}
return f
}
func Fn35445(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,g,c,h int32
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+48)
if d|e!=0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
f= *_i32(a,uint32(b)+4)
if f==0{goto a
}
Fn35875(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
c= *_i32(a,uint32(l0)+36)
if c==0{goto a
}
Fn34280(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i64(a,uint32(l0)+36)=0
a:return
b:return
}
func Fn35466(m*base.Module)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *(*int32)(unsafe.Add(a,_consts[302]))
if b!=0{goto b
}
c:c=0
*(*int32)(unsafe.Add(a,_consts[303]))=c
*(*int32)(unsafe.Add(a,_consts[302]))=c
return 1
b:d= *_i32(a,uint32(b))
Fn35230(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b)+4)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return 0
}
func Fn35523(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f int32
var c int64
d=m.G0
b=d-16
m.G0=b
e=2
*_u16(a,uint32(l0)+4)=uint16(e)
*_i32(a,uint32(l0))=26254004
c= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
Fn35524(m,l0,b)
a=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=b+16
return
}
func Fn35527(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn35515(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn35530(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,d,h,e int32
f= *_i32(a,uint32(l1)+8)
b=int32(*_i16(a,uint32(l1)+4))
if b<0{c=f
}else{c=b>>5
}
if uint32(l0)<uint32(c){g= *_i32(a,uint32(l1)+16)
if b&2!=0{d=l1+6
}else{d=g
}
h=int32(*_u16(a,uint32(l0<<1+d)))
e=h
}else{e=65535
}
return e
}
func Fn35537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,d,h,e int32
f= *_i32(a,uint32(l0)+8)
b=int32(*_i16(a,uint32(l0)+4))
if b<0{c=f
}else{c=b>>5
}
if uint32(l1)<uint32(c){g= *_i32(a,uint32(l0)+16)
if b&2!=0{d=l0+6
}else{d=g
}
h=int32(*_u16(a,uint32(l1<<1+d)))
e=h
}else{e=65535
}
return e
}
func Fn35571(m*base.Module,l0 int32)int32{b:=m.M
var a,p,g,c,q,d,e,i,r,j,h,k,s,l,n,f int32
var o int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{return 0
}
p= *(*int32)(unsafe.Add(b,uint32(a)+16))
g=int32(*(*int16)(unsafe.Add(b,uint32(a)+4)))
if g&2!=0{c=a+6
}else{c=p
}
q= *(*int32)(unsafe.Add(b,uint32(a)+8))
if g<0{d=q
}else{d=g>>5
}
e=0
if c==e{f=e
}else{i=32
r=base.I32_div_s(d-i,i)
if d<=0{f=e
}else{j=1
h=c
k=e
for{s=int32(*(*uint16)(unsafe.Add(b,uint32(h))))
l=s+k*37
n=h+(r<<(uint(j)%32)+2)
if uint32(n)<uint32(c+d<<(uint(j)%32)){h=n
k=l
continue
}
break
break
}
f=l
}
}
if uint32(f)<=1{o=1
}else{o=f
}
return o
}
func Fn35624(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var a,b,d,c int32
if uint32(l1-1568)<684{goto a
}
if 1031<uint32(l1-68288){c=0
goto b
}
a= -68288
b=25992016
c:d=int32(*(*uint8)(unsafe.Add(e,uint32(b+l1+a))))
c=d
b:return c
a:a= -1568
b=25991328
goto c
}
func Fn35644(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,g,e,k,h,l,q,r,b,f,s,t,u,v,w int32
var i,x,c,d,n,j int32
if l2!=0{goto c
}
d:j=0
b:return j
c:o= *_i32(a,uint32(l2))
if 0<o{j=0
goto b
}
if l0!=0{goto e
}
n=1
f: *_i32(a,uint32(l2))=n
goto d
e:p= *_i32(a,uint32(l0)+4)
g=p+20
e= *_i32(a,uint32(l0)+88)
k=0
if e&-268435456==1610612736{goto g
}
if 268435455<uint32(e){c=k
d=k
goto a
}
if e!=0{goto h
}
i=26272368
i:x= *_i32(a,uint32(i))
c=i+4
d=x
a:if l1!=0{goto j
}
k:if c!=0{j=c
goto b
}
n=17
goto f
g:h=e&268435455
l= *_i32(a,uint32(g)+28)
if h<l{goto l
}
r= *_i32(a,uint32(g)+8)
b=r+(h-l)<<1
m:f=int32(*_u16(a,uint32(b)))
if f&64512!=56320{goto n
}
if uint32(f)<=57326{goto o
}
if uint32(f)<=57342{goto p
}
u=int32(*_u16(a,uint32(b)+4))
v=int32(*_u16(a,uint32(b)+2))
c=b+6
d=u|v<<16
goto a
l:q= *_i32(a,uint32(g)+24)
b=q+h<<1
goto m
n:s=Fn35766(m,b)
a=m.M
c=b
d=s
goto a
o:c=b+2
d=f&1023
goto a
p:t=int32(*_u16(a,uint32(b)+2))
c=b+4
d=t|f<<16+537985024
goto a
h:w= *_i32(a,uint32(g)+4)
i=w+e<<2
goto i
j: *_i32(a,uint32(l1))=d
goto k
}
func Fn35774(m*base.Module,l0 int32,l1 int32,l2 int32){g:=m.M
var a,b,c,d,e,f int32
if l2<=0{goto a
}
a=l0
b=l1
c=l2
b:d=int32(*(*uint16)(unsafe.Add(g,uint32(b))))
*(*uint16)(unsafe.Add(g,uint32(a)))=uint16(d)
if d==0{goto a
}
e=2
f=1
if uint32(f)<uint32(c){a=a+e
b=b+e
c=c-f
goto b
}
a:return
}
func Fn35777(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var a,b,h,i,c,d,e,f int32
if 0<l2{goto b
}
a:f=0
c:return f
b:a=l0
b=l1
d:h=int32(*(*uint16)(unsafe.Add(g,uint32(a))))
i=int32(*(*uint16)(unsafe.Add(g,uint32(b))))
c=h-i
if c!=0{f=c
goto c
}
d=2
e=a+d
if uint32(e)<uint32(l0+l2<<1){a=e
b=b+d
goto d
}
goto a
goto a
}
func Fn35829(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+72)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+72)=0
i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn35846(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
if l0!=0{goto c
}
d:return
c:c=int32(*_u8(a,uint32(l0)+48))
if c!=0{goto e
}
f:b= *_i32(a,uint32(l0)+52)
if b!=0{goto g
}
b:Fn34280(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto d
e:d= *_i32(a,uint32(l0)+40)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto f
}
a:return
g:f= *_i32(a,uint32(b)+uint32(_consts[304]))
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+52)
Fn34280(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn35891(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
d= *_i32(a,uint32(l2))
if d<=0{goto a
}
b:m.G0=b+16
return
a:e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+4)
Fn34868(m,e,f,4,23081,b+12,0,l2)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return
}
func Fn35894(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+4)=b
*_i64(a,uint32(l0)+12)=b
*_i32(a,uint32(l0))=26276456
c=Fn34278(m,32)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0)+16)=c
if c==0{*_i32(a,uint32(l1))=7
return l0
}
*_i32(a,uint32(l0)+8)=8
return l0
}
func Fn35904(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+4)=b
*_i64(a,uint32(l0)+12)=b
*_i32(a,uint32(l0))=26276508
c=Fn34278(m,64)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+16)=c
if c==0{*_i32(a,uint32(l1))=7
return
}
*_i32(a,uint32(l0)+8)=8
return
}
func Fn36002(m*base.Module,l0 int32){a:=m.M
var c,d,b,f,e,g int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
if c!=0{goto d
}
e:Fn36083(m,l0,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:d=c
b=l0+4
f:Fn36083(m,d,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
e= *_i32(a,uint32(b))
if e!=0{d=e
b=b+4
goto f
}
goto e
a:return
}
func Fn36055(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,c,a,f,d int32
if l0==0{return 0
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(l0+l1+12))))
if e==0{c=l0
for{a= *(*int32)(unsafe.Add(b,uint32(c+l1<<2+4)))
f=int32(*(*uint8)(unsafe.Add(b,uint32(a+l1+12))))
if f==0{c=a
continue
}
break
break
}
d=a
}else{d=l0
}
return d
}
func Fn36094(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,f,g,b,h int32
if l0==0{goto b
}
if l1!=0{b=l1
goto a
}
c=Fn38022(m,8)
a=m.M
if c!=0{b=c
goto a
}
f=Fn36077(m)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(f))=2
return
b:d=Fn36077(m)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(d))=1
return
}
c:return
a:h=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+4)=l0
return
}
func Fn36097(m*base.Module)int32{b:=m.M
var a,c,d,e,f int32
a=Fn36088(m,24)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=3
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967296
d= *(*int32)(unsafe.Add(b,_consts[305]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=d
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+20)))
f=e&252
*(*uint8)(unsafe.Add(b,uint32(a)+20))=uint8(f)
}else{}
return a
}
func Fn36116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto d
c:return 0
}
func Fn36180(m*base.Module,l0 int32)int32{b:=m.M
var d,a,e int32
var c int64
d= *(*int32)(unsafe.Add(b,uint32(l0)+388))
if d==0{goto a
}
e=d
b:return e
a:a=Fn38022(m,24)
b=m.M
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int32)(unsafe.Add(b,uint32(l0)+388))=a
e=a
goto b
}
return 0
}
func Fn36258(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,d,g,h,i,e int32
b=l1
if b&65280!=0{f=int32(uint32(b)>>8)
*_u8(a,uint32(l2))=uint8(f)
c=l2+1
}else{c=l2
}
*_u8(a,uint32(c))=uint8(b)
d=c-l2+1
g= *_i32(a,uint32(l0))
h=m.T0[g].(func(*base.Module,int32)int32)(m,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if h!=d{e= -400
}else{e=d
}
return e
}
func Fn36263(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,b,c,e,i,j,f,g,d int32
a=0
if l2<=a{d=a
goto a
}
b=l0
c=l1
e=l2
b:i= *(*int32)(unsafe.Add(h,uint32(b)))
j= *(*int32)(unsafe.Add(h,uint32(c)))
if i==j{goto c
}
d= -1
a:return d
c:f=4
g=e-1
if g!=0{b=b+f
c=c+f
e=g
goto b
}
d=a
goto a
}
func Fn36291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,c,g,h int32
d= *_i32(a,uint32(l1))
b=int32(*_i8(a,uint32(d)))
if 0<=b{e=int32(*_u8(a,uint32(b)+uint32(_consts[306])))
*_u8(a,uint32(l3))=uint8(e)
f= *_i32(a,uint32(l1))
c=1
*_i32(a,uint32(l1))=f+c
return c
}
g=Fn36274(m,27952760,l0,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn36367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,d,h,e int32
f= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(f)))
if l0&1!=0{goto b
}
a:g=int32(*_u8(a,uint32(b)+uint32(_consts[307])))
d=g
c: *_u8(a,uint32(l3))=uint8(d)
h= *_i32(a,uint32(l1))
e=1
*_i32(a,uint32(l1))=h+e
return e
b:c=base.I32_extend8_s(b)
if c<0{d=c
goto c
}
goto a
goto a
}
func Fn36372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,d,h,e int32
f= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(f)))
if l0&1!=0{goto b
}
a:g=int32(*_u8(a,uint32(b)+uint32(_consts[308])))
d=g
c: *_u8(a,uint32(l3))=uint8(d)
h= *_i32(a,uint32(l1))
e=1
*_i32(a,uint32(l1))=h+e
return e
b:c=base.I32_extend8_s(b)
if c<0{d=c
goto c
}
goto a
goto a
}
func Fn36413(m*base.Module,l0 int32)int32{var b,a int32
b= -400
if 65535<uint32(l0){a=b
goto a
}
if 256<=uint32(l0){goto b
}
if 4294967202<=uint32(l0-255){a=b
goto a
}
a=1
a:return a
b:if 94<=uint32(int32(uint32(l0)>>8)-161){a=b
goto a
}
return 2
}
func Fn36427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,d,h,e int32
f= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(f)))
if l0&1!=0{goto b
}
a:g=int32(*_u8(a,uint32(b)+uint32(_consts[309])))
d=g
c: *_u8(a,uint32(l3))=uint8(d)
h= *_i32(a,uint32(l1))
e=1
*_i32(a,uint32(l1))=h+e
return e
b:c=base.I32_extend8_s(b)
if c<0{d=c
goto c
}
goto a
goto a
}
func Fn36451(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d int32
if l0==0{c=0
if l1==c{return c
}
*(*int32)(unsafe.Add(b,uint32(l1)))=38
return 0
}
if l1!=0{*(*int32)(unsafe.Add(b,uint32(l1)))=0
}else{}
a= *(*int32)(unsafe.Add(b,uint32(l0)+544))
if a==0{return 0
}
if a!=0{d=a+8
}else{d=0
}
return d
}
func Fn36464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,e,f,c int32
d=m.G0
a=d-16
m.G0=a
if l1!=0{goto a
}
c=0
b:m.G0=a+16
return c
a: *(*int32)(unsafe.Add(b,uint32(a)+12))=26
Fn36457(m,l0,0,a+12,l2,l1)
b=m.M
e=m.ExcPending
if e==0{f= *(*int32)(unsafe.Add(b,uint32(a)+12))
c=f
goto b
}
return 0
}
func Fn36483(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
if b==c{goto a
}
if uint32(c)<uint32(b){goto b
}
g= -1
c:h=g
d:return h
a:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if d==e{h=0
goto d
}
if uint32(e)<uint32(d){goto e
}
f= -1
f:return f
e:f=1
goto f
b:g=1
goto c
}
func Fn36522(m*base.Module,l0 int32){b:=m.M
var a int32
a=Fn38022(m,96)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l0)+4))=a
if a==0{*(*int32)(unsafe.Add(b,_consts[147]))=48
*(*int32)(unsafe.Add(b,uint32(a)))=l0
return
}
base.MemoryFill(m,a+4,int32(0),int32(92))
*(*int32)(unsafe.Add(b,uint32(a)))=l0
return
}
func Fn36684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,d,e,f,c,i,g,j,k,l,n int32
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+320)
if h==0{goto c
}
d:j=int32(*_u8(a,uint32(l0)+748))
k= *_i32(a,uint32(l0)+628)
l=Fn36685(m,l0,l1,l2,l3,j,base.B2i32(89999<k))
a=m.M
n=m.ExcPending
if n!=0{goto e
}
return l
b:return 0
c:b=l0+884
if b!=0{goto f
}
a: *_i32(a,uint32(l0)+896)=0
goto d
f:d= *_i32(a,uint32(b))
if d!=26626304{goto g
}
f=256
c=Fn38022(m,f)
a=m.M
*_i32(a,uint32(b))=c
if c==0{goto h
}
i=0
*_u8(a,uint32(c))=uint8(i)
g=f
i: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=g
goto a
g:e=0
*_i32(a,uint32(b)+4)=e
*_u8(a,uint32(d))=uint8(e)
goto a
h: *_i32(a,uint32(b))=26626304
g=0
goto i
e:return 0
}
func Fn36697(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l1)+804)
d= *_i32(a,uint32(l1)+808)
if b<d{*_i32(a,uint32(l1)+804)=b+1
e= *_i32(a,uint32(l1)+792)
f=int32(*_u8(a,uint32(e+b)))
*_u8(a,uint32(l0))=uint8(f)
c=0
}else{c= -1
}
return c
}
func Fn36698(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,d,e,h,b,q,i,r,f,j,c,s,k,l,g int32
var t,u,v,n int32
o=l0
p= *_i32(a,uint32(l1)+828)
d=p+1
e= *_i32(a,uint32(l1)+816)
if uint32(e)<uint32(d){goto d
}
l=0
e:g=l
c:if g!=0{goto f
}
t= *_i32(a,uint32(l1)+812)
u= *_i32(a,uint32(l1)+828)
*_u8(a,uint32(t+u))=uint8(o)
v= *_i32(a,uint32(l1)+828)
*_i32(a,uint32(l1)+828)=v+1
n=0
g:return n
d:h=e
h:b=h<<1
if 0<b{goto i
}
j:if uint32(b)<uint32(d){f=e
goto a
}
if b<=0{f=e
goto a
}
q= *_i32(a,uint32(l1)+812)
i=Fn38025(m,q,b)
a=m.M
if i==0{goto k
}
*_i32(a,uint32(l1)+816)=b
*_i32(a,uint32(l1)+812)=i
g=0
goto c
i:if uint32(b)<uint32(d){h=b
goto h
}
goto j
a:j=f
l:c=j- -8192
if 0<c{goto m
}
n:if uint32(c)<uint32(d){goto b
}
if c<=0{goto b
}
s= *_i32(a,uint32(l1)+812)
k=Fn38025(m,s,c)
a=m.M
if k==0{goto b
}
*_i32(a,uint32(l1)+816)=c
*_i32(a,uint32(l1)+812)=k
g=0
goto c
k:r= *_i32(a,uint32(l1)+816)
f=r
goto a
m:if uint32(c)<uint32(d){j=c
goto l
}
goto n
b:Fn36746(m,l1+884,9742989)
a=m.M
l= -1
goto e
f:n= -1
goto g
}
func Fn36747(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,g,h,i,j,k,l,b,v,n,f,o,p,q,r int32
var s,t,c,w,x,y,u,z,A int32
d=0
if l0==d{c=d
goto a
}
e= *_i32(a,uint32(l0)+8)
if e==0{c=d
goto a
}
g= *_i32(a,uint32(l0)+4)
if uint32(g^2147483647)<=uint32(l2){goto b
}
j=1
k=l2+g+j
if uint32(k)<=uint32(e){c=j
goto a
}
l=e
c:b=l<<1
if uint32(b)<uint32(k){l=b
goto c
}
v= *_i32(a,uint32(l0))
n=2147483647
if uint32(n)<=uint32(b){goto d
}
f=b
e:o=Fn38025(m,v,f)
a=m.M
if o!=0{goto f
}
p= *_i32(a,uint32(l0))
if p!=26626304{goto g
}
h:q=0
*_i32(a,uint32(l0)+4)=q
*_i32(a,uint32(l0))=26626304
r=q
i:s=r
t=0
j: *_i32(a,uint32(l0)+8)=s
c=t
a:if c!=0{goto k
}
l:return
b:h= *_i32(a,uint32(l0))
if h!=26626304{goto m
}
n:i=0
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=26626304
r=i
goto i
m:Fn38023(m,h)
a=m.M
goto n
d:f=n
goto e
f: *_i32(a,uint32(l0))=o
s=f
t=1
goto j
g:Fn38023(m,p)
a=m.M
goto h
k:if l2!=0{goto o
}
p:y= *_i32(a,uint32(l0)+4)
u=y+l2
*_i32(a,uint32(l0)+4)=u
z= *_i32(a,uint32(l0))
A=0
*_u8(a,uint32(z+u))=uint8(A)
goto l
o:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,w+x,l1,l2)
goto p
}
func Fn36755(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,c,g int32
d= *_i32(a,uint32(l0)+40)
b=Fn36731(m,d,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=f& -16
if 0<=b{}else{c= *(*int32)(unsafe.Add(a,_consts[147]))
if base.B2i32(c!=27)&base.B2i32(c!=6)!=0{}else{g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=g|10
}
}
return b
}
func Fn36777(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,f,c,e,g int32
if l0==3{if l1==0{}else{b=l1
for{d= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(b)+20)
Fn38023(m,f)
a=m.M
Fn38023(m,b)
a=m.M
if d!=0{b=d
continue
}
break
break
}
}
}else{if l1==0{}else{if l1!=0{c=l1
for{e= *_i32(a,uint32(c)+28)
g= *_i32(a,uint32(c)+24)
Fn38023(m,g)
a=m.M
Fn38023(m,c)
a=m.M
if e!=0{c=e
continue
}
break
break
}
}else{}
}
}
return
}
func Fn36830(m*base.Module,l0 int32)int32{g:=m.M
var a,c,b,d,e,f int32
a=int32(*(*uint8)(unsafe.Add(g,uint32(l0))))
if uint32((a+95)&255)<63{return 1
}
if base.I32_extend8_s(a)<0{return 2
}
c= -1
b=a&255
if b==127{d=c
}else{d=1
}
if uint32(b)<32{e=c
}else{e=d
}
if b!=0{f=e
}else{f=0
}
return f
}
func Fn36845(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,f,d,g int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(16)))
a=Fn38022(m,c)
b=m.M
if a==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if e&3==0{goto a
}
if c==0{goto a
}
base.MemoryFill(m,a,int32(0),c)
a:if a!=0{goto c
}
d:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn17914(m)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
d=Fn17984(m)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
if d!=0{goto e
}
base.MemoryFill(m,a,int32(0),int32(16))
Fn38023(m,a)
b=m.M
goto d
b:return 0
e:return a
}
func Fn36850(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
if l0==0{return 8402340
}
a= *(*int32)(unsafe.Add(f,uint32(l0)+8))
if a!=0{e=a
}else{b= *(*int32)(unsafe.Add(f,uint32(l0)+4))
if b==1{c=8795351
}else{c=8546690
}
if b==2{d=8911985
}else{d=c
}
e=d
}
return e
}
func Fn36851(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,f,d,g int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(16)))
a=Fn38022(m,c)
b=m.M
if a==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if e&3==0{goto a
}
if c==0{goto a
}
base.MemoryFill(m,a,int32(0),c)
a:if a!=0{goto c
}
d:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+4))=l0
Fn17914(m)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
d=Fn18693(m)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)))=d
if d!=0{goto e
}
base.MemoryFill(m,a,int32(0),int32(16))
Fn38023(m,a)
b=m.M
goto d
b:return 0
e:return a
}
func Fn36856(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
if l0==0{return 8402340
}
a= *(*int32)(unsafe.Add(f,uint32(l0)+12))
if a!=0{e=a
}else{b= *(*int32)(unsafe.Add(f,uint32(l0)+8))
if b==1{c=8795351
}else{c=8546690
}
if b==2{d=8911985
}else{d=c
}
e=d
}
return e
}
func Fn36888(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,l,ak,h,o,al,p,J,K,L,q,N,O,j,am,i int32
var r,an,s,P,Q,R,t,S,T,ao,n,k,ap,u,aq,ar int32
var as,U int32
var b,v,w,x,y,z,A,B,c,d,V,W,X,Y,Z,aa int64
var ab,e,C,D,E,F,G,H,I,f,g,ac,ad,ae,af,ag int64
var ah,ai int64
aj=m.G0
l=aj+ -64
m.G0=l
ak=m.G0
h=ak-704
m.G0=h
o=l0+80
al= *_i32(a,uint32(l0+72))
p=int32(uint32(al)>>3)&127
J=o+p
if 112<=uint32(p){K=128-p
if K!=0{base.MemoryCopy(m,J,int32(26718608),K)
}else{}
Fn36910(m,l0,o,h,h+640)
a=m.M
base.MemoryFill(m,o,int32(0),int32(112))
}else{L=112-p
if L==0{}else{base.MemoryCopy(m,J,int32(26718608),L)
}
}
b= *_i64(a,uint32(l0- -64))
v=56
w=65280
x=40
y=16711680
z=24
A=4278190080
B=8
*_i64(a,uint32(l0+192))=b<<(uint(v)%64)|b&w<<(uint(x)%64)|(b&y<<(uint(z)%64)|b&A<<(uint(B)%64))|(int64(uint64(b)>>(uint(B)%64))&A|int64(uint64(b)>>(uint(z)%64))&y|(int64(uint64(b)>>(uint(x)%64))&w|int64(uint64(b)>>(uint(v)%64))))
c= *_i64(a,uint32(l0+72))
*_i64(a,uint32(l0+200))=c<<(uint(v)%64)|c&w<<(uint(x)%64)|(c&y<<(uint(z)%64)|c&A<<(uint(B)%64))|(int64(uint64(c)>>(uint(B)%64))&A|int64(uint64(c)>>(uint(z)%64))&y|(int64(uint64(c)>>(uint(x)%64))&w|int64(uint64(c)>>(uint(v)%64))))
Fn36910(m,l0,o,h,h+640)
a=m.M
q=0
for{d= *_i64(a,uint32(l0+q))
V=56
W=65280
X=40
Y=16711680
Z=24
aa=4278190080
ab=8
*_i64(a,uint32(l+q))=d<<(uint(V)%64)|d&W<<(uint(X)%64)|(d&Y<<(uint(Z)%64)|d&aa<<(uint(ab)%64))|(int64(uint64(d)>>(uint(ab)%64))&aa|int64(uint64(d)>>(uint(Z)%64))&Y|(int64(uint64(d)>>(uint(X)%64))&W|int64(uint64(d)>>(uint(V)%64))))
N=q+8
if N!=64{q=N
continue
}
break
break
}
O=704
Fn37037(m,h,O)
a=m.M
Fn37037(m,l0,208)
a=m.M
m.G0=h+O
j=l0+208
Fn36909(m,j,l,64)
a=m.M
am=m.G0
i=am-704
m.G0=i
r=l0+288
an= *_i32(a,uint32(l0+280))
s=int32(uint32(an)>>3)&127
P=r+s
if 112<=uint32(s){Q=128-s
if Q!=0{base.MemoryCopy(m,P,int32(26718608),Q)
}else{}
Fn36910(m,j,r,i,i+640)
a=m.M
base.MemoryFill(m,r,int32(0),int32(112))
}else{R=112-s
if R==0{}else{base.MemoryCopy(m,P,int32(26718608),R)
}
}
e= *_i64(a,uint32(j- -64))
C=56
D=65280
E=40
F=16711680
G=24
H=4278190080
I=8
*_i64(a,uint32(l0+400))=e<<(uint(C)%64)|e&D<<(uint(E)%64)|(e&F<<(uint(G)%64)|e&H<<(uint(I)%64))|(int64(uint64(e)>>(uint(I)%64))&H|int64(uint64(e)>>(uint(G)%64))&F|(int64(uint64(e)>>(uint(E)%64))&D|int64(uint64(e)>>(uint(C)%64))))
f= *_i64(a,uint32(l0+280))
*_i64(a,uint32(l0+408))=f<<(uint(C)%64)|f&D<<(uint(E)%64)|(f&F<<(uint(G)%64)|f&H<<(uint(I)%64))|(int64(uint64(f)>>(uint(I)%64))&H|int64(uint64(f)>>(uint(G)%64))&F|(int64(uint64(f)>>(uint(E)%64))&D|int64(uint64(f)>>(uint(C)%64))))
Fn36910(m,j,r,i,i+640)
a=m.M
t=0
for{g= *_i64(a,uint32(j+t))
ac=56
ad=65280
ae=40
af=16711680
ag=24
ah=4278190080
ai=8
*_i64(a,uint32(l1+t))=g<<(uint(ac)%64)|g&ad<<(uint(ae)%64)|(g&af<<(uint(ag)%64)|g&ah<<(uint(ai)%64))|(int64(uint64(g)>>(uint(ai)%64))&ah|int64(uint64(g)>>(uint(ag)%64))&af|(int64(uint64(g)>>(uint(ae)%64))&ad|int64(uint64(g)>>(uint(ac)%64))))
S=t+8
if S!=64{t=S
continue
}
break
break
}
T=704
Fn37037(m,i,T)
a=m.M
Fn37037(m,j,208)
a=m.M
m.G0=i+T
ao=m.G0
n=ao-16
*_i32(a,uint32(n)+12)=l
k=0
for{ap= *_i32(a,uint32(n)+12)
u=0
*_u8(a,uint32(ap+k))=uint8(u)
aq= *_i32(a,uint32(n)+12)
*_u8(a,uint32(aq+k+1))=uint8(u)
ar= *_i32(a,uint32(n)+12)
*_u8(a,uint32(ar+k+2))=uint8(u)
as= *_i32(a,uint32(n)+12)
*_u8(a,uint32(as+k+3))=uint8(u)
U=k+4
if 64!=U{k=U
continue
}
break
break
}
m.G0=l- -64
return
}
func Fn36889(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var am,b,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var v,w,i,j,k,l,O,x,P,Q,R,S,y,T,U,V int32
var W,c,n,d,z,e,X,o,A,Y,f,B,p,C,q,D int32
var E,Z,aa,F,ab,G,H,r,I,ac,ad,J,s,t,ae,af int32
var K,L,N,ag,ah,ai,aj,aB,h,g,aC,u,aD,aE,aF,ak int32
var al int32
am=m.G0
b=am-32
m.G0=b
an=Fn36996(m,b,l2,l1)
a=m.M
ao=m.ExcPending
if ao!=0{return 0
}
if an==0{ap= *(*int32)(unsafe.Add(a,_consts[310]))
aq= *(*int32)(unsafe.Add(a,_consts[311]))
ar= *(*int32)(unsafe.Add(a,_consts[312]))
as= *_i32(a,uint32(b+28))
at= *_i32(a,uint32(b+24))
au= *_i32(a,uint32(b+20))
av= *_i32(a,uint32(b+16))
aw= *_i32(a,uint32(b+12))
ax= *_i32(a,uint32(b+8))
ay= *_i32(a,uint32(b+4))
az= *(*int32)(unsafe.Add(a,_consts[313]))
aA= *_i32(a,uint32(b))
v=az
w=aA
i=1797285236
j=2036477234
k=857760878
l=1634760805
O=ar
x=av
P=aq
Q=aw
R=ax
S=ay
y=au
T=ap
U=at
V=as
W=22
for{c=7
n=base.I32_rotl(l+y,c)^Q
d=9
z=base.I32_rotl(n+l,d)^P
e=13
X=base.I32_rotl(z+n,e)^y
o=base.I32_rotl(i+x,c)^R
A=base.I32_rotl(o+i,d)^O
Y=base.I32_rotl(A+o,e)^x
f=18
B=base.I32_rotl(Y+A,f)^i
p=V^base.I32_rotl(v+j,c)
C=X^base.I32_rotl(B+p,c)
q=T^base.I32_rotl(w+k,c)
D=U^base.I32_rotl(q+k,d)
E=base.I32_rotl(C+B,d)^D
Z=base.I32_rotl(E+C,e)^p
aa=base.I32_rotl(Z+E,f)^B
F=base.I32_rotl(j+p,d)^S
ab=base.I32_rotl(p+F,e)^v
G=base.I32_rotl(ab+F,f)^j
H=base.I32_rotl(G+q,c)^Y
r=base.I32_rotl(H+G,d)^z
I=base.I32_rotl(r+H,e)^q
ac=base.I32_rotl(I+r,f)^G
ad=base.I32_rotl(q+D,e)^w
J=base.I32_rotl(D+ad,f)^k
s=base.I32_rotl(J+n,c)^ab
t=base.I32_rotl(s+J,d)^A
ae=base.I32_rotl(t+s,e)^n
af=base.I32_rotl(ae+t,f)^J
K=base.I32_rotl(z+X,f)^l
L=base.I32_rotl(K+o,c)^ad
N=base.I32_rotl(L+K,d)^F
ag=base.I32_rotl(N+L,e)^o
ah=base.I32_rotl(ag+N,f)^K
ai=2
aj=W-ai
if uint32(ai)<uint32(aj){v=s
w=L
i=aa
j=ac
k=af
l=ah
O=t
x=H
P=r
Q=ae
R=ag
S=N
y=C
T=I
U=E
V=Z
W=aj
continue
}
break
break
}
*_i32(a,uint32(l0))=ah
*_i32(a,uint32(l0+28))=I
*_i32(a,uint32(l0+24))=r
*_i32(a,uint32(l0+20))=t
*_i32(a,uint32(l0+16))=s
*_i32(a,uint32(l0+12))=aa
*_i32(a,uint32(l0+8))=ac
*_i32(a,uint32(l0+4))=af
aB=m.G0
h=aB-16
*_i32(a,uint32(h)+12)=b
g=0
for{aC= *_i32(a,uint32(h)+12)
u=0
*_u8(a,uint32(aC+g))=uint8(u)
aD= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aD+g+1))=uint8(u)
aE= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aE+g+2))=uint8(u)
aF= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aF+g+3))=uint8(u)
ak=g+4
if 32!=ak{g=ak
continue
}
break
break
}
al=0
}else{al= -1
}
m.G0=b+32
return al
}
func Fn37006(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d int32
_=c
if uint64(4294967296-int64(uint64(l2+63)>>6))<uint64(base.I64_extend_i32_u(l4)){goto a
}
if!(4294967296<=uint64(l2)){b= *(*int32)(unsafe.Add(a,_consts[314]))
c=m.T0[b].(func(*base.Module,int32,int32,int64,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
return
}
a:Fn37036(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn37028(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto c
}
d=m.G0
m.G0=d-32
Fn37027(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if l1!=0{goto d
}
b:i=m.G0
m.G0=i+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f= *(*int32)(unsafe.Add(a,_consts[315]))
g= *_i32(a,uint32(f+16))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn37036(m*base.Module){a:=m.M
var e,b,f,c,g int32
var d int64
_=f
e=m.G0
b=e-16
m.G0=b
f=28253552
*(*int32)(unsafe.Add(a,_consts[316]))=0
*(*int32)(unsafe.Add(a,_consts[316]))=1
d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
c= *(*int32)(unsafe.Add(a,_consts[317]))
if c!=0{goto a
}
b:base.Wasm_trap_unreachable()
for{}
a:m.T0[c].(func(*base.Module))(m)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return
}
func Fn37050(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int64
*_i64(a,uint32(l0+32))=0
b= *(*int64)(unsafe.Add(a,_consts[318]))
*_i64(a,uint32(l0))=b
c= *(*int64)(unsafe.Add(a,_consts[319]))
*_i64(a,uint32(l0)+8)=c
d= *(*int64)(unsafe.Add(a,_consts[320]))
*_i64(a,uint32(l0)+16)=d
e= *(*int64)(unsafe.Add(a,_consts[321]))
*_i64(a,uint32(l0)+24)=e
return
}
func Fn37121(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var c,b,d,g,h,e,a int32
c= -1
if l0==0{a=c
goto a
}
if l1==0{a=c
goto a
}
if l2!=0{goto b
}
c:a=0
a:return a
b:b=l2
d:d=0
g=Fn37122(m,l0,b,l1,d,d)
f=m.M
h=m.ExcPending
if h!=0{goto e
}
if g==1{a=1
goto a
}
e= *(*int32)(unsafe.Add(f,uint32(b)))
if e!=0{b=e
goto d
}
goto c
e:return 0
}
func Fn37165(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,e,d,f,g int32
_=f
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
c= *_i32(a,uint32(l0)+48)
if c==0{goto c
}
d=c
d:f=Fn15173(m,d,l1,8772801,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
c:b=Fn15163(m,10)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l0)+48)=b
if b==0{goto a
}
d=b
goto d
b:return
}
func Fn37172(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,c,d,e,f,g,i,l,j,a,k int32
if l0==0{goto b
}
h= *(*int32)(unsafe.Add(b,uint32(l0)+88))
if h==0{goto b
}
if l1!=0{goto c
}
c=8497076
d:d=h
e:e= *(*int32)(unsafe.Add(b,uint32(d)+4))
if c==e{goto f
}
if c==0{goto g
}
if e==0{goto h
}
f=c
g=e
i:i=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
l=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if i!=l{goto j
}
j=1
if i!=0{f=f+j
g=g+j
goto i
}
a=1
a:if a!=0{goto k
}
k= *(*int32)(unsafe.Add(b,uint32(d)))
if k!=0{d=k
goto e
}
b:return 0
c:c=l1
goto d
f:a=1
goto a
g:a=0
goto a
h:a=0
goto a
j:a=0
goto a
k:return 1
}
func Fn37284(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l2!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l2)+4)
if b!=0{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[19]))
m.T0[g].(func(*base.Module,int32))(m,l2)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
goto c
d:Fn16142(m,b)
a=m.M
f=m.ExcPending
if f==0{goto e
}
f:return
}
func Fn37399(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,c int32
if l1==0{goto b
}
b=l1+12
if l0==0{goto a
}
d= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=d
e= *_i32(a,uint32(b)+4)
c=e
c: *_i32(a,uint32(l0)+4)=c
a:return
b:if l0==0{goto a
}
*_i32(a,uint32(l0))=18
c=0
goto c
}
func Fn37505(m*base.Module,l0 int32)int64{a:=m.M
var d,b,e,c,f int32
var g int64
d= *_i32(a,uint32(l0))
if d!=0{b=l0+12
if b!=0{*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=28
}else{}
return-1
}
e= *_i32(a,uint32(l0)+36)
if e!=1{c=l0+12
if c!=0{*_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=18
}else{}
return-1
}
g=Fn37455(m,l0,0,0,13)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return g
}
func Fn37526(m*base.Module,l0 int32)int64{a:=m.M
var d,e,f,g,h,i,b,j int32
var c int64
d= *_i32(a,uint32(l0)+164)
e=Fn37923(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<0{goto b
}
g= *_i32(a,uint32(l0)+160)
h= *_i32(a,uint32(l0)+24)
i=Fn37778(m,g,h)
a=m.M
if 0<=i{c=0
goto c
}
b=2
d:j= *(*int32)(unsafe.Add(a,_consts[147]))
if l0!=0{goto e
}
f:c= -1
c:return c
a:return 0
b:b=6
goto d
e: *_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=b
goto f
}
func Fn37534(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d,e,f int32
a=Fn38022(m,64)
b=m.M
if a!=0{c=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int64)(unsafe.Add(b,uint32(a)+52))=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(c)
d=1
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
e=9
if uint32(e)<=uint32(l1-d){f=e
}else{f=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=f
}else{}
return a
}
func Fn37540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn38022(m,64)
b=m.M
if a!=0{c=0
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int64)(unsafe.Add(b,uint32(a)+52))=0
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(c)
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(c)
*(*int32)(unsafe.Add(b,uint32(a)))=l2
d=9
if uint32(d)<=uint32(l1-1){e=d
}else{e=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=e
}else{}
return a
}
func Fn37688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,c,e int32
if l3!=1{return 8
}
b=Fn37541(m,32,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 5
}
c=0
*_i32(a,uint32(b))=c
e=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+4)=e+1
return c
}
func Fn37711(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var c int64
var d,e,b int32
c=l2
if uint64(c)<=4294967295{goto a
}
b:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return 0
e: *_i32(a,uint32(l0)+44)=0
*_u32(a,uint32(l0)+40)=uint32(c)
*_i32(a,uint32(l0)+36)=l1
return 1
a:d= *_i32(a,uint32(l0)+44)
e= *_i32(a,uint32(l0)+40)
if d==e{goto e
}
goto b
c: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=18
goto d
}
func Fn37716(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,c,a,f,g,h,d int32
e=m.G0
c=16
a=e-c
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f=Fn18036(m,l0,l2,a+12,l1,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
d=16
m.G0=a+d
return base.B2i32(f==1)&base.B2i32(h==d)
}
func Fn37803(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=l0
if uint32(d)<=2{e=28255056
f= *(*int32)(unsafe.Add(a,_consts[322]))
if f!=e{b=28255056
*(*int32)(unsafe.Add(a,_consts[322]))=b
*(*int32)(unsafe.Add(a,_consts[323]))=0
c=8388608
*(*int32)(unsafe.Add(a,_consts[324]))=c
*(*int32)(unsafe.Add(a,_consts[325]))=c
g= *(*int32)(unsafe.Add(a,_consts[326]))
*(*int32)(unsafe.Add(a,_consts[327]))=g
*(*int32)(unsafe.Add(a,_consts[328]))=c
*(*int32)(unsafe.Add(a,_consts[329]))=b
*(*int32)(unsafe.Add(a,_consts[330]))=b
}else{}
if l1!=0{h=int32(*(*uint8)(unsafe.Add(a,_consts[331])))
*_i32(a,uint32(l1))=h
}else{}
*(*uint8)(unsafe.Add(a,_consts[331]))=uint8(d)
}else{}
return
}
func Fn37824(m*base.Module)int32{c:=m.M
var d,a,e,b,f int32
d=m.G0
a=d-16
m.G0=a
for{e=Fn37754(m,a+12,4)
c=m.M
if e!=0{base.Wasm_trap_unreachable()
for{}
}else{b= *(*int32)(unsafe.Add(c,uint32(a)+12))
if uint32(b)<4{continue
}
break
}
}
m.G0=a+16
f=base.I32_rem_u_s(b,int32(62))
return f
}
func Fn37922(m*base.Module,l0 int32){a:=m.M
var y,z,A,B,j,b,k,n,o,g,p,q,d,r,l,s int32
var c,C,e,t,D,E,F,G,u,H,I,J,h,v,i,K int32
var w,f,x,L int32
_=I
y= *_i32(a,uint32(l0)+68)
if 0<=y{goto c
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=L& -49
d:return
c:z= *_i32(a,uint32(l0)+68)
A=28255056
B= *(*int32)(unsafe.Add(a,_consts[322]))
if B!=A{goto e
}
f:j= *(*int32)(unsafe.Add(a,_consts[332]))
if z&-1073741825==j{i=0
goto b
}
b=l0+68
k= *_i32(a,uint32(b))
if k!=0{goto g
}
n=j
h: *_i32(a,uint32(b))=n
o=1
if k==0{i=o
goto b
}
g= *_i32(a,uint32(b))
p=j|1073741824
if g!=0{goto i
}
q=p
j: *_i32(a,uint32(b))=q
if g==0{i=o
goto b
}
d=g
k:if d&1073741824==0{goto l
}
c=d
m:C=m.G0
e=C-16
m.G0=e
t= -100
n:D= *_i32(a,uint32(b))
if D!=c{goto a
}
*_i32(a,uint32(e)+12)=0
E= *_i32(a,uint32(b))
if E!=c{goto a
}
*_i32(a,uint32(e)+12)=0
F= *_i32(a,uint32(b))
if F!=c{goto a
}
*_i32(a,uint32(e)+12)=0
G= *_i32(a,uint32(b))
if G!=c{goto a
}
*_i32(a,uint32(e)+12)=0
u=t+4
if u!=0{t=u
goto n
}
H= *_i32(a,uint32(b))
if H!=c{goto a
}
o:I=Fn38010(m,b,c,0)
a=m.M
J= *_i32(a,uint32(b))
if J==c{goto o
}
a:m.G0=e+16
p:h= *_i32(a,uint32(b))
if h!=0{goto q
}
v=p
r: *_i32(a,uint32(b))=v
if h!=0{d=h
goto k
}
i=1
b:K= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=K& -49
if i==0{goto d
}
w=l0+68
s:f= *_i32(a,uint32(w))
if f!=f{goto t
}
x=0
u: *_i32(a,uint32(w))=x
if f!=f{goto s
}
return
e:Fn37797(m)
a=m.M
goto f
g:n=k
goto h
i:q=g
goto j
l:r=d|1073741824
l= *_i32(a,uint32(b))
if d==l{goto v
}
s=l
w: *_i32(a,uint32(b))=s
if d!=l{goto p
}
c=r
goto m
v:s=r
goto w
q:v=h
goto r
t:x=f
goto u
}
func Fn37924(m*base.Module,l0 int32)int32{a:=m.M
var A,B,C,D,E,j,b,k,o,p,g,q,r,d,s,l int32
var t,c,F,e,u,G,H,I,J,v,K,L,N,h,w,i int32
var x,y,f,z,n int32
_=L
A= *_i32(a,uint32(l0)+68)
if A<0{goto d
}
C= *_i32(a,uint32(l0)+68)
D=28255056
E= *(*int32)(unsafe.Add(a,_consts[322]))
if E!=D{goto e
}
f:j= *(*int32)(unsafe.Add(a,_consts[332]))
if C&-1073741825==j{i=0
goto b
}
b=l0+68
k= *_i32(a,uint32(b))
if k!=0{goto g
}
o=j
h: *_i32(a,uint32(b))=o
p=1
if k==0{i=p
goto b
}
g= *_i32(a,uint32(b))
q=j|1073741824
if g!=0{goto i
}
r=q
j: *_i32(a,uint32(b))=r
if g==0{i=p
goto b
}
d=g
k:if d&1073741824==0{goto l
}
c=d
m:F=m.G0
e=F-16
m.G0=e
u= -100
n:G= *_i32(a,uint32(b))
if G!=c{goto a
}
*_i32(a,uint32(e)+12)=0
H= *_i32(a,uint32(b))
if H!=c{goto a
}
*_i32(a,uint32(e)+12)=0
I= *_i32(a,uint32(b))
if I!=c{goto a
}
*_i32(a,uint32(e)+12)=0
J= *_i32(a,uint32(b))
if J!=c{goto a
}
*_i32(a,uint32(e)+12)=0
v=u+4
if v!=0{u=v
goto n
}
K= *_i32(a,uint32(b))
if K!=c{goto a
}
o:L=Fn38010(m,b,c,0)
a=m.M
N= *_i32(a,uint32(b))
if N==c{goto o
}
a:m.G0=e+16
p:h= *_i32(a,uint32(b))
if h!=0{goto q
}
w=q
r: *_i32(a,uint32(b))=w
if h!=0{d=h
goto k
}
i=1
b:x= *_i32(a,uint32(l0))
if i==0{n=x
goto c
}
y=l0+68
s:f= *_i32(a,uint32(y))
if f!=f{goto t
}
z=0
u: *_i32(a,uint32(y))=z
if f!=f{goto s
}
n=x
c:return int32(uint32(n)>>4)&1
d:B= *_i32(a,uint32(l0))
n=B
goto c
e:Fn37797(m)
a=m.M
goto f
g:o=k
goto h
i:r=g
goto j
l:s=d|1073741824
l= *_i32(a,uint32(b))
if d==l{goto v
}
t=l
w: *_i32(a,uint32(b))=t
if d!=l{goto p
}
c=s
goto m
v:t=s
goto w
q:w=h
goto r
t:z=f
goto u
}
func Fn37925(m*base.Module,l0 int32)int32{a:=m.M
var A,B,C,D,E,j,b,k,o,p,g,q,r,d,s,l int32
var t,c,F,e,u,G,H,I,J,v,K,L,N,h,w,i int32
var x,y,f,z,n int32
_=L
A= *_i32(a,uint32(l0)+68)
if A<0{goto d
}
C= *_i32(a,uint32(l0)+68)
D=28255056
E= *(*int32)(unsafe.Add(a,_consts[322]))
if E!=D{goto e
}
f:j= *(*int32)(unsafe.Add(a,_consts[332]))
if C&-1073741825==j{i=0
goto b
}
b=l0+68
k= *_i32(a,uint32(b))
if k!=0{goto g
}
o=j
h: *_i32(a,uint32(b))=o
p=1
if k==0{i=p
goto b
}
g= *_i32(a,uint32(b))
q=j|1073741824
if g!=0{goto i
}
r=q
j: *_i32(a,uint32(b))=r
if g==0{i=p
goto b
}
d=g
k:if d&1073741824==0{goto l
}
c=d
m:F=m.G0
e=F-16
m.G0=e
u= -100
n:G= *_i32(a,uint32(b))
if G!=c{goto a
}
*_i32(a,uint32(e)+12)=0
H= *_i32(a,uint32(b))
if H!=c{goto a
}
*_i32(a,uint32(e)+12)=0
I= *_i32(a,uint32(b))
if I!=c{goto a
}
*_i32(a,uint32(e)+12)=0
J= *_i32(a,uint32(b))
if J!=c{goto a
}
*_i32(a,uint32(e)+12)=0
v=u+4
if v!=0{u=v
goto n
}
K= *_i32(a,uint32(b))
if K!=c{goto a
}
o:L=Fn38010(m,b,c,0)
a=m.M
N= *_i32(a,uint32(b))
if N==c{goto o
}
a:m.G0=e+16
p:h= *_i32(a,uint32(b))
if h!=0{goto q
}
w=q
r: *_i32(a,uint32(b))=w
if h!=0{d=h
goto k
}
i=1
b:x= *_i32(a,uint32(l0))
if i==0{n=x
goto c
}
y=l0+68
s:f= *_i32(a,uint32(y))
if f!=f{goto t
}
z=0
u: *_i32(a,uint32(y))=z
if f!=f{goto s
}
n=x
c:return int32(uint32(n)>>5)&1
d:B= *_i32(a,uint32(l0))
n=B
goto c
e:Fn37797(m)
a=m.M
goto f
g:o=k
goto h
i:r=g
goto j
l:s=d|1073741824
l= *_i32(a,uint32(b))
if d==l{goto v
}
t=l
w: *_i32(a,uint32(b))=t
if d!=l{goto p
}
c=s
goto m
v:t=s
goto w
q:w=h
goto r
t:z=f
goto u
}
func Fn37938(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,c,h,i,j,d,k int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+76)
c= *_i32(a,uint32(b)+16)
if c==0{goto b
}
h= *_i32(a,uint32(b))
i=m.T0[c].(func(*base.Module,int32)int32)(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
d=i
d:k=m.G0
m.G0=k+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:d=0
goto d
c:return 0
}
func Fn37942(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
d=l0
b=d&255
e= *_i32(a,uint32(l1)+72)
if b==e{goto a
}
c= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l1)+16)
if c!=f{*_i32(a,uint32(l1)+20)=c+1
*_u8(a,uint32(c))=uint8(d)
return b
}
a:g=Fn37941(m,l1,b)
a=m.M
h=m.ExcPending
if h==0{return g
}
return 0
}
func Fn38010(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var c,a,d,b int32
c=m.G0
a=c-16
m.G0=a
if l2&-3|l0&3!=0{b= -28
goto a
}
d= *(*int32)(unsafe.Add(e,uint32(l0)))
if l1!=d{goto b
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=a+16
return b
b:b= -6
goto a
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
