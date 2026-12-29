//go:build !arm64 && !amd64

package p243
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p242"
"unsafe"
)
func Fn152(m*base.Module,l0 int32)int32{a:=m.M
var e,V,W,b,X,h,Y,q,i,o,Z,r,aa,ab,s,j int32
var t,ac,f,g,u,ad,p,v,w,ae,x,af,y,z,A,k int32
var B,l,C,D,E,F,G,H,c,d,I,J,K,L,N,O int32
var P,Q,ag,ah,ai,aj,ak,R,al,am,S,an,ao,T,ap,aq int32
var U,ar,as int32
var n,at,au,av,aw,ax,ay,az,aA,aB,aC int64
e= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(e)+24)
W= *_i32(a,uint32(e)+16)
b=Fn11462(m,(V-int32(uint32(W^-1)>>30)&1)<<4+80)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n=0
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
*_i64(a,uint32(b))=n
h=b+32
Fn13598(m,h,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=0
*_i32(a,uint32(h)+24)=q
i= *_i32(a,uint32(e)+24)
if i==q{goto b
}
o=b+64
Z=int32(*_u8(a,uint32(e)+19))
if Z&2==0{goto c
}
r= *_i32(a,uint32(e)+216)
if r==0{goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[0]))
ab= *_i32(a,uint32(aa+r))
s=ab
d:j= *_i32(a,uint32(s))
t=j+i<<4
ac=int32(*_u8(a,uint32(e)))
if ac!=1{goto e
}
A=i&3
if A!=0{goto f
}
G=o
H=j
g:if uint32((i-1)&268435455)<3{goto b
}
c=G
d=H
h:av= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=av
aw= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aw
I=24
ax= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ax
J=16
ay= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=ay
K=40
az= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=az
L=32
aA= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=aA
N=48
aB= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aB
O=56
aC= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aC
P= -64
Q=d-P
if Q!=t{c=c-P
d=Q
goto h
}
b:Fn13604(m,h,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(l0-8)))
*_u8(a,uint32(b)+24)=uint8(ah)
ai= *_i32(a,uint32(l0-12))
*_i32(a,uint32(b)+20)=ai
aj=int32(*_u16(a,uint32(l0-7)))
*_u16(a,uint32(b)+25)=uint16(aj)
ak= *_i32(a,uint32(l0-28))
*_i32(a,uint32(b)+4)=ak
R= *_i32(a,uint32(l0-32))
if R!=0{goto i
}
j:S= *_i32(a,uint32(l0-24))
if S!=0{goto k
}
l:T= *_i32(a,uint32(l0-20))
if T!=0{goto m
}
n:U= *_i32(a,uint32(l0-16))
if U!=0{goto o
}
p:return h
a:return 0
c:s=e+32
goto d
e:f=o
g=j
q:u=4
ad= *_i32(a,uint32(g+u))
p= *_i32(a,uint32(g))
v=8
w= *_i32(a,uint32(g+v))
*_i32(a,uint32(f+v))=w
*_i32(a,uint32(f+u))=ad
*_i32(a,uint32(f))=p
if w&65280!=0{goto r
}
s:x=12
af= *_i32(a,uint32(g+x))
*_i32(a,uint32(f+x))=af
y=16
z=g+y
if z!=t{f=f+y
g=z
goto q
}
goto b
r:ae= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ae+1
goto s
f:k=o
B=A
l=j
t:at= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=at
au= *_i64(a,uint32(l))
*_i64(a,uint32(k))=au
C=16
D=k+C
E=l+C
F=B-1
if F!=0{k=D
B=F
l=E
goto t
}
G=D
H=E
goto g
i:al=Fn371(m,R)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b))=al
goto j
k:an=Fn371(m,S)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+8)=an
goto l
m:ap=Fn371(m,T)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+12)=ap
goto n
o:ar=Fn374(m,U)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+16)=ar
goto p
}
func Fn241(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,q,b,g,r,h,s,c,t,i,u,v,j,k,l,n int32
var w,x,y,d,z,A,B,o,C,D int32
var p,E,e,F int64
f=0
q=m.G0
b=q-16
m.G0=b
g=1
r= *_i32(a,uint32(l0)+28)
if r!=g{goto d
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto e
}
i=1
u=Fn11526(m,c,b+8,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
j=c
k=9
l=i
g:n=0
Fn11503(m,k,l,n,n,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
c:if 1000000<=uint64(e){goto h
}
d= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(d-8))
if z==0{goto i
}
o=Fn132(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(o-8))
F=int64(*_i32(a,uint32(b)+8))
*_i64(a,uint32(D)+48)=F
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=o
goto b
f:E= *_i64(a,uint32(b)+8)
e=E
goto c
d:h=1
Fn11502(m,h,h)
a=m.M
s=m.ExcPending
if s==0{j=f
k=g
l=f
goto g
}
a:return
e:p= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=p
e=p
goto c
h: *_i64(a,uint32(b))=e
x= *(*int32)(unsafe.Add(a,_consts[1]))
Fn11514(m,x,1,8758357,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
i:A= *_i32(a,uint32(d)+16)
Fn195(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn246(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,f,t,g,u,d,v,h,i,w,j,c,x,y int32
var k,l,n,o,p,q,z,r,A,B,C,D,E,F,G,H int32
var I,J,K int32
_=B
e=0
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto f
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v!=6{goto g
}
j= *_i32(a,uint32(d))
if j!=0{c=j
goto b
}
r=0
h:A= *(*int32)(unsafe.Add(a,_consts[2]))
B=Fn11547(m,l1,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l1))
E=Fn247(m,D-24,r,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=G
Fn10898(m,0,2,8635152,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+12)
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn13803(m,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+16
return
d:Fn11503(m,p,o,0,q,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
f:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{n=e
o=e
p=f
q=0
goto d
}
a:return
e:n=d
o=k
p=l
q=16
goto d
b:x= *_i32(a,uint32(c)+16)
y=Fn37997(m,c+20)
a=m.M
if x==y{r=c
goto h
}
k=1
l=9
goto e
g:h=1
i=Fn11520(m,d,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{c=i
goto b
}
k=h
l=9
goto e
}
func Fn395(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,t,j,u,k,f,v,w,x,l,y,b,d,n,o int32
var p,z,A,g,q,e,h,r,B,C,s,D,E int32
c= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(c)+8)
if i==16{goto b
}
b=i
d=c
c:if b<=16{goto d
}
e:return
b:t= *_i32(a,uint32(c))
j=Fn11463(m,t,512)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=k+1
*_i32(a,uint32(c))=j
f=j+k<<4
*_i32(a,uint32(f)+4)= -1
v=0
*_u8(a,uint32(f)+8)=uint8(v)
w=Fn11471(m,9054088)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(f)+12)=w
l= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(l)+8)
b=y
d=l
goto c
}
a:return
d:n= *_i32(a,uint32(d))
if b&(b-1)==0{goto f
}
g=b
q=n
g: *_i32(a,uint32(d)+8)=g+1
e=q+g<<4
h= *_i32(a,uint32(l0)+20)
if h==0{goto h
}
B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+4)=h-B
C=int32(*_u8(a,uint32(h)))
s=C
i: *_u8(a,uint32(e)+8)=uint8(s)
D=Fn11471(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e)+12)=D
goto e
f:if b!=0{goto j
}
o=16
k:p=Fn11463(m,n,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d))=p
A= *_i32(a,uint32(d)+8)
g=A
q=p
goto g
j:o=b<<5
goto k
h:r=0
*_i32(a,uint32(e)+4)=r
s=r
goto i
}
func Fn495(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,o,p,q,r,s,t,u,d,v,e,w,f int32
var b,x,y,z,A,g,B,h,C,i,c,D,E,F int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
Fn11555(m,l1,8943196,17,8779494)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11555(m,l1,8437856,21,9302017)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11555(m,l1,8651656,16,8533930)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11555(m,l1,8437835,20,9229000)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11555(m,l1,8651783,19,8890939)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11555(m,l1,9153883,25,8785137)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[3]))
d=Fn13251(m,u,8943049,14)
a=m.M
if d==0{goto c
}
v= *_i32(a,uint32(d))
e= *_i32(a,uint32(20+v))
w= *(*int32)(unsafe.Add(a,_consts[4]))
if e!=0{goto d
}
f=w
e:b=f
f:x=int32(*_u8(a,uint32(b)+4))
if x&64==0{goto g
}
h:Fn11554(m,l1,8943038,10,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[3]))
g=Fn13251(m,A,8827115,14)
a=m.M
if g==0{goto i
}
B= *_i32(a,uint32(g))
h= *_i32(a,uint32(20+B))
C= *(*int32)(unsafe.Add(a,_consts[4]))
if h!=0{goto j
}
i=C
k:c=i
l:D=int32(*_u8(a,uint32(c)+4))
if D&64==0{goto m
}
n:Fn11554(m,l1,8827104,10,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
c:b=0
goto f
d:f=e
goto e
g:y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=y+1
goto h
i:c=0
goto l
j:i=h
goto k
m:E= *_i32(a,uint32(c))
*_i32(a,uint32(c))=E+1
goto n
}
func Fn579(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,c,d,n,o,p,q,r,s,t,u,g,b,v,h int32
var w,x,y,z,A,i,B,j,C,D,f,E,k int32
e=0
l=m.G0
c=l-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
d=Fn18625(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto d
}
k=e
e:m.G0=c+16
return k
a:return 0
d:o=Fn18398(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{goto c
}
q=Fn18399(m,d,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<=0{goto c
}
if l2==0{goto f
}
g=l2
g:b=Fn11462(m,(g+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=b+20
w=Fn18400(m,d,h,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<=0{goto h
}
j= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+16)=j
C=0
*_u8(a,uint32(h+j))=uint8(C)
f=b
b:Fn18622(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=f
goto e
c:Fn492(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=e
goto b
f:s=Fn18400(m,d,0,c+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto c
}
u= *_i32(a,uint32(c)+12)
g=u
goto g
h:Fn492(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{f=e
goto b
}
A= *_i32(a,uint32(b))
i=A-1
*_i32(a,uint32(b))=i
if i!=0{f=e
goto b
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=e
goto b
}
func Fn788(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,g,t,h,u,i,c,v,j,w,x,k,l,n,o int32
var y,z,p,q,A,r,B,d,e,C,D,f,E,F,G,H int32
var I int32
var J int64
s=m.G0
b=s-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g=1
t= *_i32(a,uint32(l0)+28)
if t!=g{goto e
}
i= *_i32(a,uint32(l0)+16)
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
j=1
w=Fn11526(m,c,b+8,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto c
}
k=j
l=9
n=c
g:o=0
Fn11503(m,l,k,o,o,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:z= *_i32(a,uint32(i-24))
if z!=0{goto h
}
i:r=0
Fn13876(m,r,9048336,r)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:h=1
Fn11502(m,h,h)
a=m.M
u=m.ExcPending
if u==0{k=0
l=g
n=0
goto g
}
a:return
f:J= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=J
goto c
j:d= *_i32(a,uint32(q))
e=0
if d==e{f=e
goto d
}
C= *_i32(a,uint32(d)+120)
if C==0{f=e
goto d
}
D=int32(*_u16(a,uint32(d)+144))
f=D
d:if f==0{goto k
}
E= *_i32(a,uint32(p))
F= *_i32(a,uint32(E))
G= *_i32(a,uint32(b)+8)
H=Fn23019(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(H)
goto b
h:p=i-20
q= *_i32(a,uint32(p))
A=int32(*_u8(a,uint32(q)+8))
if A!=0{goto j
}
goto i
k: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,b,o,p,q,r,s,t,u,v,w,c,x,y,z int32
var h,A,i,B,f,C,g,D,E,j,k,l,F,d int32
_,_=o,v
e=0
n=m.G0
b=n-16
m.G0=b
o=28001228
p= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=p+1
*_i64(a,uint32(b)+8)=0
q=Fn9457(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(b)+4)=q
Fn9452(m,b+8,l2,b+4)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(b)+4)
Fn9459(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=28001228
w= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=w-1
c= *_i32(a,uint32(b)+8)
x= *(*int32)(unsafe.Add(a,_consts[6]))
if x!=0{goto c
}
if c==0{d=e
goto a
}
A= *_i32(a,uint32(c)+16)
i=Fn11472(m,c+20,A)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(l0))=i
if i==0{d=e
goto a
}
f= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1))=C
g=1
D=int32(*_u8(a,uint32(f)+4))
if D&64!=0{d=g
goto a
}
E= *_i32(a,uint32(f))
j=E-1
*_i32(a,uint32(f))=j
if j!=0{d=g
goto a
}
k=f
l=g
d:Fn11415(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d=l
a:m.G0=b+16
return d
b:return 0
c:if c==0{d=e
goto a
}
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{d=e
goto a
}
z= *_i32(a,uint32(c))
h=z-1
*_i32(a,uint32(c))=h
if h==0{k=c
l=e
goto d
}
d=e
goto a
}
func Fn1092(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,d,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C int32
var c int64
_,_,_,_=n,r,v,z
e=m.G0
b=e-32
m.G0=b
*_i64(a,uint32(b)+24)= -1
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
g=Fn11538(m,f,8784403,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *_i64(a,uint32(b)+24)
if c== -1{goto c
}
if 4<=uint64(c){goto d
}
Fn1093(m,base.I32_wrap_i64(c),l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn13263(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn1093(m,0,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1))
n=Fn13303(m,l,0,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn1093(m,1,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
r=Fn13303(m,q,1,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn1093(m,2,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1))
v=Fn13303(m,u,2,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn1093(m,3,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1))
z=Fn13303(m,y,3,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
d:Fn11511(m,1,9314091,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn1290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,aj,l,ak,al,am,an,ao,ap,aq,n,c,ar,as,at,i int32
var e,o,B,C,D,au,E,F,G,H,I,p,J,K,L,N int32
var av,O,q,f,P,aw,ax,r,b,ay,az,aA,s,t,u,Q int32
var R,S,v,T,w,aB,aC,aD,aE,j,g,x,U,V,W,aF int32
var X,Y,Z,aa,ab,y,ac,ad,ae,af,aG,ag,z,h,ah,aH int32
var aI,ai,k,aJ,aK,aL,aM,aN,aO,d,aP int32
_,_=am,aK
A=Fn11452(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l= *_i32(a,uint32(l1)+4)
ak= *_i32(a,uint32(l1))
al= *_i32(a,uint32(l0)+8)
am=Fn11225(m,al,0,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+8)
ap=Fn11213(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{d=A
goto b
}
n=1024
c=A
i:ar= *_i32(a,uint32(l0)+8)
as=Fn11221(m,ar,c,15,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{d=c
goto b
}
i=c
c:e=i+1
o=int32(*_i8(a,uint32(i)))
B=o&255
if B==32{i=e
goto c
}
if 4294967290<uint32(o-14){i=e
goto c
}
C=1
switch B-43{case 0:D=C
goto d
default:case 2:goto j
}
E=e-1
F=o
G=C
k:H=0
I=F-48
if uint32(I)<=9{goto l
}
q=H
m:if G!=0{goto n
}
f=q
o:if uint32(n)<=uint32(f){goto p
}
r=n
b=c
q:ay= *_i32(a,uint32(l0)+8)
az=Fn11211(m,ay,b,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=l{goto e
}
s=0
if l==s{w=s
goto f
}
t=b
u=ak
Q=l
r:R=int32(*_u8(a,uint32(t)))
S=int32(*_u8(a,uint32(u)))
if R==S{goto s
}
w=R-S
f:if w!=0{goto e
}
Fn11415(m,b)
a=m.M
aB=m.ExcPending
if aB==0{return 1
}
a:return 0
b:Fn11415(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
return 0
t:d=k
goto b
d:au=int32(*_i8(a,uint32(e)))
E=e
F=au
G=D
goto k
j:D=0
goto d
l:p=E+1
J=I
K=H
u:L=10
N=K*L-J
av=int32(*_i8(a,uint32(p)))
O=av-48
if uint32(O)<uint32(L){p=p+1
J=O
K=N
goto u
}
q=N
goto m
n:f=0-q
goto o
p:if 4294966271<uint32(f){d=c
goto b
}
P=f+1024
aw=Fn11463(m,c,P)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
r=P
b=aw
goto q
e:aC= *_i32(a,uint32(l0)+8)
aD=Fn11221(m,aC,b,15,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{d=b
goto b
}
j=b
g:g=j+1
x=int32(*_i8(a,uint32(j)))
U=x&255
if U==32{j=g
goto g
}
if 4294967290<uint32(x-14){j=g
goto g
}
V=1
switch U-43{case 0:W=V
goto h
default:case 2:goto v
}
X=g-1
Y=x
Z=V
w:aa=0
ab=Y-48
if uint32(ab)<=9{goto x
}
z=aa
y:if Z!=0{goto z
}
h=z
A:if uint32(r)<=uint32(h){goto B
}
ai=r
k=b
C:aJ= *_i32(a,uint32(l0)+8)
aK=Fn11211(m,aJ,k,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+8)
aN=Fn11213(m,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{n=ai
c=k
goto i
}
goto t
s:v=1
T=Q-v
if T!=0{t=t+v
u=u+v
Q=T
goto r
}
w=s
goto f
h:aF=int32(*_i8(a,uint32(g)))
X=g
Y=aF
Z=W
goto w
v:W=0
goto h
x:y=X+1
ac=ab
ad=aa
D:ae=10
af=ad*ae-ac
aG=int32(*_i8(a,uint32(y)))
ag=aG-48
if uint32(ag)<uint32(ae){y=y+1
ac=ag
ad=af
goto D
}
z=af
goto y
z:h=0-z
goto A
B:if 4294966271<uint32(h){d=b
goto b
}
ah=h+1024
aH=Fn11463(m,b,ah)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ai=ah
k=aH
goto C
}
func Fn1352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,h,n,e,o,g,c,d,p,i,j,k,q,b,r,l int32
var s int32
var t int64
f=0
if l0==f{e=f
goto a
}
h= *_i32(a,uint32(l0))
if h==0{e=f
goto a
}
n= *_i32(a,uint32(h))
e=n
a:if e==0{goto d
}
g= *_i32(a,uint32(e)+72)
if g!=0{goto e
}
k= *_i32(a,uint32(l0)+4)
if k==0{goto b
}
q=int32(*_u8(a,uint32(k)+24))
if q!=2{goto b
}
b=Fn11437(m)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
l=0
*_u8(a,uint32(b)+31)=uint8(l)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
t= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(b)+20)=t
s= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+27)=s
return l
d:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o==0{return-1
}
c:return 0
e:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
j=0
*_u8(a,uint32(c+i))=uint8(j)
return j
f:base.MemoryCopy(m,i,g,c)
goto g
b: *_i32(a,uint32(l1)+8)=1
return 0
}
func Fn1492(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,o,y,c,z,d,b,A,h,e,B,p,C,i,j,q int32
var r,s,f,t,g,u,D,k,l,E,F,G,H,n,I,J int32
var K,v,L,N,w,O int32
x= *_i32(a,uint32(l0)+28)
if x!=2{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[9]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto f
}
n=b
g:if n==0{goto h
}
J= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
e:o=2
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
c:Fn1491(m,l0,E,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
i:v=Fn11520(m,l,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if v!=0{w=v
goto c
}
Fn11503(m,9,2,0,4,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
f:h= *_i32(a,uint32(d))
if b==0{k=h
goto d
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto d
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
k=D
d:l=l0- -64
E= *_i32(a,uint32(k-8))
F=int32(*_u8(a,uint32(l0)+72))
if F!=6{goto i
}
G= *_i32(a,uint32(l))
w=G
goto c
m:H= *(*int32)(unsafe.Add(a,_consts[9]))
n=H
goto g
j:p= *_i32(a,uint32(e)+312)
if p==0{goto n
}
C= *_i32(a,uint32(e)+328)
i=C
j=p-1
o:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=r
goto b
n:u=0
goto l
h:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
}
func Fn1526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,b,h,i,c,d,j,e,k,l,f,n int32
g=m.G0
b=g-48
m.G0=b
if l2!=1{goto a
}
h=int32(*_u8(a,uint32(l0)+32))
if h!=1{goto a
}
i= *_i32(a,uint32(l1))
if i==4{goto b
}
a:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l0))
if uint32(l4)<=1{goto d
}
if uint32(c)<=35{goto e
}
f=8646069
f: *_i32(a,uint32(b+32))=l3+l4-1
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=f
Fn422(m,d,l2,l3,9723727,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
b:m.G0=b+48
return
d:if uint32(c)<=35{goto g
}
e=8646069
h: *_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=e
Fn422(m,d,l2,l3,9723826,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
goto b
g:j= *_i32(a,uint32(c<<2)+uint32(_consts[10]))
e=j
goto h
c:return
e:l= *_i32(a,uint32(c<<2)+uint32(_consts[10]))
f=l
goto f
}
func Fn1577(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,n,e,g,o,b,p,h,f,q,r,s,i,t int32
var u,c,d,v,w,x int32
var y,z,A,B int64
j= *_i32(a,uint32(l2)+12)
if j!=0{goto c
}
e=8565601
g= *_i32(a,uint32(l0)+4)
if g!=0{c=g
d=e
goto a
}
o= *(*int32)(unsafe.Add(a,_consts[11]))
b=Fn11440(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+16)=29
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=0
*_u8(a,uint32(b)+49)=uint8(h)
y= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(b)+20)=y
z= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(b)+28)=z
A= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(b)+36)=A
B= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(b)+41)=B
f=Fn1571(m,l0,h,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(f)+16)=o
*_i32(a,uint32(l0)+4)=f
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{c=f
d=e
goto a
}
s= *_i32(a,uint32(b))
i=s-1
*_i32(a,uint32(b))=i
if i!=0{c=f
d=e
goto a
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(l0)+4)
c=u
d=e
a:v= *_i32(a,uint32(l2)+8)
w=Fn15420(m,l1,c,d,v)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return w
c:k=Fn1575(m,l0,8565601,5,9437078,29)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l2)+12)
c=k
d=n
goto a
}
b:return 0
}
func Fn1699(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var h,u,b,l,n,v,c,w,o,p,e,x,q,i,j,d int32
var y,f,z,A,B,C int32
var D,k,g,r,s,t int64
h=0
u=m.G0
b=u-16
m.G0=b
l= *_i32(a,uint32(l0))
if l==h{c=h
goto b
}
n= *_i32(a,uint32(l))
if n==0{c=h
goto b
}
v= *_i32(a,uint32(n))
c=v
b:if l1<0{goto a
}
if c==0{goto a
}
Fn1681(m,b,l0,c,l1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
o= *_i32(a,uint32(b))
if o!=0{i=o
goto d
}
p= *_i32(a,uint32(c)+12)
if p!=0{goto f
}
g:D= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=D
a: *_i32(a,uint32(l2)+8)=1
h:m.G0=b+16
return
i:A= *_i32(a,uint32(l0))
Fn1735(m,f,l2,A)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
Fn1682(m,l0,f,l1,l2)
a=m.M
C=m.ExcPending
if C==0{goto h
}
c:return
d:k= *_i64(a,uint32(b)+8)
if 0<k{goto j
}
f=i
t=k
k: *_i64(a,uint32(b)+8)=t
z= *_i32(a,uint32(f)+4)
if z==1{goto i
}
goto a
f:e=p
l:x= *_i32(a,uint32(e)+4)
if x==1{i=e
goto d
}
q= *_i32(a,uint32(e)+24)
if q!=0{e=q
goto l
}
goto g
j:j=i
g=k
e:d= *_i32(a,uint32(j)+24)
if d==0{goto m
}
y= *_i32(a,uint32(d)+4)
if y!=1{j=d
goto e
}
r=1
s=g-r
if r<g{j=d
g=s
goto e
}
f=d
t=s
goto k
m: *_i64(a,uint32(b)+8)=g-1
goto a
}
func Fn1777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,u,v,c,w,l,b,e,f,n,o,x,g,i,j,k int32
var p,y,q,d,r,z,h,s,A,B,C,D int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
c=l1
g:w= *_i32(a,uint32(c)+4)
if w!=1{goto d
}
l= *_i32(a,uint32(c)+48)
if l!=0{goto h
}
i:s= *_i32(a,uint32(c)+12)
if s==0{goto d
}
A= *_i32(a,uint32(c)+16)
Fn1777(m,l0,s,A,l3)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d:if c!=l2{goto j
}
D=m.G0
m.G0=D+32
return
f:base.Wasm_trap_unreachable()
for{}
h:b=l
e=0
k:f= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+8)
if n==0{goto l
}
o=Fn15434(m,l3,n)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if o==0{goto m
}
g= *_i32(a,uint32(b)+12)
if g==0{goto e
}
i= *_i32(a,uint32(o)+12)
if i==g{goto n
}
if i==0{goto o
}
if g==0{goto p
}
j=i
k=g
q:p=int32(*_u8(a,uint32(j)))
y=int32(*_u8(a,uint32(k)))
if p!=y{goto r
}
q=1
if p!=0{j=j+q
k=k+q
goto q
}
d=1
a:if d!=0{goto e
}
h=b
c:if f!=0{b=f
e=h
goto k
}
goto i
l:h=b
goto c
b:return
m:h=b
goto c
e:r=0
*_i32(a,uint32(b))=r
if e==r{goto s
}
*_i32(a,uint32(e))=f
t:Fn414(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=e
goto c
n:d=1
goto a
o:d=0
goto a
p:d=0
goto a
r:d=0
goto a
s: *_i32(a,uint32(c)+48)=f
goto t
j:C= *_i32(a,uint32(c)+24)
c=C
goto g
}
func Fn1849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,v,e,k,l,i,w,n,c,d,x,b,y,o,p,z int32
var A,B,q,j,f int32
var r,g,s,t,u int64
h=0
v= *_i32(a,uint32(l0))
if l3!=0{goto e
}
e=9844351
f:k=Fn13251(m,v,e,l4)
a=m.M
if k==0{f=h
goto a
}
l= *_i32(a,uint32(k))
i= *_i32(a,uint32(l)+20)
if i==0{f=h
goto a
}
w= *_i32(a,uint32(l)+16)
n=w+i<<4
c=h
r=base.I64_extend_i32_u(i)
g:d=n-16
g=1-r
h:x=int32(*_u8(a,uint32(d+8)))
if x==0{goto i
}
b= *_i32(a,uint32(d))
y=Fn37997(m,b)
a=m.M
o=Fn13251(m,l1,b,y)
a=m.M
if o==0{goto b
}
p= *_i32(a,uint32(o))
if p==e{goto b
}
z=Fn37990(m,p,e)
a=m.M
if z!=0{j=c
goto c
}
b:if l2==b{goto j
}
if l2!=0{goto k
}
B=int32(*_u8(a,uint32(b)))
if B!=0{goto d
}
return b
a:return f
e:e=l3
goto f
l:f=j
goto a
i:s=1
t=g+s
if t!=s{d=d-16
g=t
goto h
}
f=c
goto a
c:u=0
if g!=u{n=d
c=j
r=u-g
goto g
}
goto l
j:return b
d:if c!=0{goto m
}
q=b
n:j=q
goto c
k:A=Fn37990(m,l2,b)
a=m.M
if A!=0{goto d
}
return b
m:q=c
goto n
}
func Fn1943(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,d,y,z,k,l,A,b,B,C,D,e,c,E,n,F int32
var h,i,o,p,q,f,r,g,s,G,t,u,H,I,v,J int32
var K,L,N,O,P,w,j int32
_=J
x=m.G0
d=x-16
m.G0=d
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(y+(z-1)&l2<<2))
if k!= -1{goto f
}
g:j=0
d:m.G0=d+16
return j
f:l=k
h:A= *_i32(a,uint32(l0))
b=A+l<<5
B= *_i32(a,uint32(b)+12)
if B!=l2{goto a
}
C=int32(*_u8(a,uint32(b)+8))
if C!=8{goto e
}
D= *_i32(a,uint32(b))
e= *_i32(a,uint32(D)+16)
c= *(*int32)(unsafe.Add(a,_consts[16]))
if e!=c{goto i
}
j:G=int32(*_u8(a,uint32(l1)+8))
if G!=8{goto a
}
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+16)
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(H)+16)
if u!=I{goto a
}
v=0
J=Fn13433(m,t,u,v,8571510,6,d,1,l1,v)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L=int32(*_u8(a,uint32(d)+8))
switch L-2{case 0:goto a
case 1:j=b
goto d
default:}
Fn13803(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
a:w= *_i32(a,uint32(b)+28)
if w!= -1{l=w
goto h
}
goto g
e:N=Fn13691(m,b,l1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N==0{goto a
}
j=b
goto d
i:E=int32(*_u8(a,uint32(c)+16))
if E&1!=0{goto k
}
q=e
l:f= *_i32(a,uint32(q)+8)
r=base.B2i32(f==c)
if f==c{g=r
goto c
}
if f!=0{q=f
goto l
}
g=r
c:s=g
m:if s==0{goto e
}
goto j
k:n= *_i32(a,uint32(e)+312)
if n==0{goto n
}
F= *_i32(a,uint32(e)+328)
h=F
i=n-1
o:o= *_i32(a,uint32(h))
p=base.B2i32(o==c)
if o==c{g=p
goto c
}
if i!=0{h=h+4
i=i-1
goto o
}
g=p
goto c
n:s=0
goto m
b:return 0
}
func Fn1971(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,f,o,d,g,p,h,i,b,q,r,s,c,t,u,e int32
var v,j,w,k,l,x int32
n= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
o=m.G0
d=o-16
m.G0=d
g=Fn1939(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *_i32(a,uint32(f)+8)
if h!=0{goto e
}
b:m.G0=d+16
l=Fn11470(m,1,4)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l))=g
return l
}
a:return 0
e:i= *_i32(a,uint32(f))
b=i
f:q=int32(*_u8(a,uint32(b+8)))
if q==0{goto c
}
r=Fn1954(m,g,b,d+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(d)+12)
if r==0{goto d
}
t=int32(*_u8(a,uint32(c)+24))
if t==0{goto d
}
Fn13803(m,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+24)=0
d:e= *_i32(a,uint32(b+16))
v= *_i32(a,uint32(b+20))
j= *_i32(a,uint32(b+24))
*_i32(a,uint32(c)+24)=j
*_i32(a,uint32(c)+20)=v
*_i32(a,uint32(c)+16)=e
if j&65280==0{goto c
}
w= *_i32(a,uint32(e))
*_i32(a,uint32(e))=w+1
c:k=b+32
if uint32(k)<uint32(i+h<<5){b=k
goto f
}
goto b
goto b
}
func Fn2338(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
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
Fn11571(m,l1,8482294)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11571(m,l1,8767399)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11571(m,l1,8524692)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11571(m,l1,8686747)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11571(m,l1,8748927)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11571(m,l1,8785502)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11571(m,l1,8797373)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11571(m,l1,8693284)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn11571(m,l1,9117932)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11571(m,l1,8850815)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11571(m,l1,9053471)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11571(m,l1,9073226)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11571(m,l1,8558211)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11571(m,l1,8558206)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11571(m,l1,8436966)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11571(m,l1,8797395)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11571(m,l1,8785570)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11571(m,l1,8481379)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn11571(m,l1,8524580)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn11571(m,l1,8596289)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11571(m,l1,8812701)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn2384(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,e,q,r,s,t,u,c,v int32
var w,x,f,g,d,y,h,z int32
_=r
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
k= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
l=Fn11538(m,j,8696296,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-8))
if e==0{goto d
}
t= *_i32(a,uint32(b)+24)
u= *_i32(a,uint32(b)+20)
c=Fn2418(m,e,9182649,4,t,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto e
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
f= *_i32(a,uint32(c))
if f!=0{goto f
}
c:Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+32
return
a:return
d:q= *(*int32)(unsafe.Add(a,_consts[18]))
r=Fn11970(m,q,9048492,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f:g=f
d=c+4
g:Fn11571(m,l1,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h= *_i32(a,uint32(d))
if h!=0{g=h
d=d+4
goto g
}
goto c
goto c
}
func Fn2426(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var c,j,k,l,f,n,b int64
var C,D,E,F,G,H,g,o,p,q,I,J,K,r,s,e int32
var d,h,t,u,v,L,w,x,y,z,i,A,N,B int32
c= -1
if l0==0{b=c
goto a
}
C=Fn2419(m,l0,2)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==0{b=c
goto a
}
E=Fn2415(m,l0,9288040,4,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{b=c
goto a
}
*_i32(a,uint32(l0)+144)=0
G=Fn2408(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=c
goto a
}
g=l0+148
f:o=int32(*_u8(a,uint32(g)))
if 9<uint32((o-48)&255){goto c
}
p=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((p-48)&255){goto c
}
q=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((q-48)&255){goto c
}
I=int32(*_u8(a,uint32(l0)+151))
if I==32{goto g
}
c:J=Fn2408(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{goto f
}
b=c
a:return b
b:return 0
g:r=o*100+p*10+q-5328
*_i32(a,uint32(l0)+144)=r
base.MemoryCopy(m,g,l0+152,int32(4092))
s= *_i32(a,uint32(l0)+uint32(_consts[19]))
if s!=0{goto h
}
i:if r!=213{b=c
goto a
}
j=0
e=g
d:d=e+1
h=int32(*_i8(a,uint32(e)))
t=h&255
if t==32{e=d
goto d
}
if 4294967290<uint32(h-14){e=d
goto d
}
u=1
switch t-43{case 0:v=u
goto e
default:case 2:goto j
}
w=d-1
x=h
y=u
k:z=x-48
if uint32(z)<=9{goto l
}
f=j
m:if y!=0{goto n
}
n=f
o:b=n
goto a
h: *_i32(a,uint32(l0)+uint32(_consts[19]))=s-4
goto i
e:L=int32(*_i8(a,uint32(d)))
w=d
x=L
y=v
goto k
j:v=0
goto e
l:i=w+1
A=z
k=j
p:l=k*10-base.I64_extend_i32_u(A)
N=int32(*_i8(a,uint32(i)))
B=N-48
if uint32(B)<10{i=i+1
A=B
k=l
goto p
}
f=l
goto m
n:n=0-f
goto o
}
func Fn2983(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,j,g,h,i,k int32
var c int64
d=0
base.MemoryFill(m,l0,d,int32(88))
if l1==d{goto a
}
b=Fn13251(m,l1,9072615,4)
a=m.M
if b==0{goto a
}
e=int32(*_u8(a,uint32(b)+8))
if e==10{goto b
}
g=b
h=e
c:if h&255==4{goto d
}
i=0
Fn10898(m,i,8192,9435162,i)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
a:base.MemoryFill(m,l0,int32(0),int32(88))
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)=6983438078262162902
*_i64(a,uint32(l0)+32)=7046029288634856825
return
d:c= *_i64(a,uint32(g))
base.MemoryFill(m,l0,int32(0),int32(88))
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c-4417276706812531889
*_i64(a,uint32(l0)+8)=c+6983438078262162902
*_i64(a,uint32(l0)+32)=c+7046029288634856825
return
b:f= *_i32(a,uint32(b))
j=int32(*_u8(a,uint32(f)+16))
g=f+8
h=j
goto c
e:return
}
func Fn3030(m*base.Module,l0 int32){a:=m.M
var k,l,n,b,f,o,c,d,g,p,q,r,s,e,h,i int32
var j,t,u,v,w,x int32
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
b=n-2096
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[20]))
if f==0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[21]))
c=b+48
d=o+24
g=f<<5
d:p=int32(*_u8(a,uint32(d-16)))
if p!=0{goto e
}
e=c
f:h=32
i=g-h
if i!=0{c=e
d=d+h
g=i
goto d
}
j=e
g:t=0
*_u8(a,uint32(j))=uint8(t)
Fn9005(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8466735
Fn9007(m,2,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=8589646
*_i32(a,uint32(b)+4)=b+48
Fn9007(m,2,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn9008(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b+2096
return
b:base.Wasm_trap_unreachable()
for{}
c:j=b+48
goto g
e:q= *_i32(a,uint32(d))
*_i32(a,uint32(b)+32)=q+20
r=Fn11086(m,c,b+2096-c,9604756,b+32)
a=m.M
s=m.ExcPending
if s==0{e=r+c
goto f
}
a:return
}
func Fn3170(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,d,h,u,i,v,g,w,j,x,y,k,l,n,o,z int32
var b,A,B,C,D,E,F,G,H,p,c,e,f,I,q,J int32
var r,K,s int64
t=m.G0
d=t-16
m.G0=d
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto d
}
g=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
j=1
x=Fn11526(m,g,d+8,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto f
}
k=j
l=g
n=9
g:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h:m.G0=d+16
return
c:b=base.I32_wrap_i64(s)
if uint32(b)<=31{goto i
}
if uint32(b+128)<=8{goto j
}
if uint32(b-65536)<=34{goto k
}
if uint32(b-65792)<=32{goto l
}
if uint32(b-66048)<=13{goto m
}
if uint32(b-66304)<=21{goto n
}
if uint32(b-66560)<=8{goto o
}
if b&-2==66816{goto p
}
p=9160398
q:c=p
a:e=Fn37997(m,c)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
q=f+20
if e!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
J=0
*_u8(a,uint32(e+q))=uint8(J)
goto h
f:K= *_i64(a,uint32(d)+8)
s=K
goto c
d:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{k=0
l=0
n=h
goto g
}
b:return
e:r= *_i64(a,uint32(g))
*_i64(a,uint32(d)+8)=r
s=r
goto c
i:A= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
c=A
goto a
j:B= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
c=B
goto a
k:C= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
c=C
goto a
l:D= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
c=D
goto a
m:E= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
c=E
goto a
n:F= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
c=F
goto a
o:G= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
c=G
goto a
p:H= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
p=H
goto q
r:base.MemoryCopy(m,q,c,e)
goto s
}
func Fn3221(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,e,o,p,q,r,f,s,t,u,g,h,v int32
var c,i,w,x,y,d,z,A,B,j,C,D,E int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
e=0
*_i32(a,uint32(b)+12)=e
Fn3096(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+12
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(u))
h=g-32
Fn3096(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(g-24))
if c==0{goto f
}
x= *_i32(a,uint32(c))
y= *_i32(a,uint32(x)+64)
d=m.T0[y].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{goto g
}
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+12)
j=m.T0[B].(func(*base.Module,int32)int32)(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j==0{goto h
}
Fn3317(m,l1,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f=l0+16
goto e
f:i=0
Fn13876(m,i,8656298,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=1
goto b
h:Fn3102(m,h,7,8684495)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3228(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,b,o,p,d,g,h,q,i,j,k,r,s,t,u int32
var v,w,l,x,y,z,A,B,C,c int32
var f int64
_,_=r,x
e=0
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l2)+4)
if e<o{c=e
goto b
}
p=Fn37997(m,l1)
a=m.M
d=Fn13251(m,l0,l1,p)
a=m.M
if d==0{c=e
goto b
}
g=int32(*_u8(a,uint32(d)+8))
if g==10{goto c
}
i=d
j=g
d:if j&255!=4{goto e
}
f= *_i64(a,uint32(i))
if uint64(f-2147483648)<=18446744069414584319{goto f
}
c=base.I32_wrap_i64(f)
b:m.G0=b+32
return c
c:h= *_i32(a,uint32(d))
q=int32(*_u8(a,uint32(h)+16))
i=h+8
j=q
goto d
e: *_i32(a,uint32(b)+16)=l1
k=0
r=Fn13850(m,b+28,k,9563540,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+28)
Fn3102(m,l2,1,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+28)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w==0{c=k
goto b
}
a:return 0
f: *_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b))=f
l=0
x=Fn13850(m,b+28,l,9563720,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+28)
Fn3102(m,l2,1,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+28)
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=l
goto b
}
func Fn3292(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,o,b,p,f,q,g,r,d,s,t,h,i,u,j,k int32
var l,n,v,e,w,x,y,z,A,B,C,D,E,F,G int32
_=F
c=0
o=m.G0
b=o-80
m.G0=b
Fn3096(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto c
}
d=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto d
}
h=1
i=Fn11520(m,d,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{e=i
goto b
}
j=d
k=h
l=9
n=4
e:Fn11503(m,l,k,0,n,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f:m.G0=b+80
return
a:return
b:w= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+76)=0
x=2
*_u16(a,uint32(b)+16)=uint16(x)
*_i32(a,uint32(b)+12)=26254004
y=Fn3115(m,b+12,e+20,w,b+76)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto g
}
C=Fn33567(m,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn3282(m,C,l1,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h:F=Fn35521(m,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
c:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=c
k=c
l=f
n=0
goto e
d:t= *_i32(a,uint32(d))
e=t
goto b
g:A= *_i32(a,uint32(b)+76)
Fn3101(m,A,9383050)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto h
}
func Fn3293(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,l,z,c,A,d,b,B,i,e,C,n,D,j,k int32
var o,p,q,f,r,g,s,E,h,t,F,u,G,H,I,J int32
var K,L,N,v,w,O,P int32
Fn3096(m,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
if y!=1{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
B=int32(*_u8(a,uint32(l0)+56))
if B!=8{goto c
}
i= *_i32(a,uint32(d))
if b==0{h=i
goto d
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto d
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto f
}
q=e
g:f= *_i32(a,uint32(q)+8)
r=base.B2i32(f==b)
if f==b{g=r
goto b
}
if f!=0{q=f
goto g
}
g=r
b:s=g
h:if s==0{goto c
}
E= *_i32(a,uint32(d))
h=E
d:t=h-24
F=int32(*_u8(a,uint32(t)))
if F!=0{goto i
}
u=0
Fn13876(m,u,9036343,u)
a=m.M
G=m.ExcPending
if G==0{return
}
a:return
e:l=1
Fn11502(m,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
i:N= *_i32(a,uint32(h-20))
v=0
w=Fn3164(m,N,t,v,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if w==0{goto j
}
Fn3282(m,w,l1,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
c:H= *(*int32)(unsafe.Add(a,_consts[2]))
if H==0{goto k
}
J= *(*int32)(unsafe.Add(a,_consts[2]))
K= *_i32(a,uint32(J)+4)
Fn11503(m,3,1,K+20,0,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
f:n= *_i32(a,uint32(e)+312)
if n==0{goto l
}
D= *_i32(a,uint32(e)+328)
j=D
k=n-1
m:o= *_i32(a,uint32(j))
p=base.B2i32(o==b)
if o==b{g=p
goto b
}
if k!=0{j=j+4
k=k-1
goto m
}
g=p
goto b
l:s=0
goto h
k:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
j: *_i32(a,uint32(l1)+8)=1
return
}
func Fn3419(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var c int64
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,d int32
var v,b,e int32
c=l0-4
if 44<uint64(c){goto b
}
switch base.I32_wrap_i64(c)-1{case 0,1,2,4,5,6,7,8,9,10,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42:goto b
case 3:goto e
case 11:goto f
case 27:goto g
case 43:goto h
default:}
h=Fn34497(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b: *_i32(a,uint32(l1))=1
return 0
h:o= *_i32(a,uint32(l1))
if o<=0{goto i
}
b=0
j:if b!=0{goto k
}
e=0
l:return e
e:l=Fn34341(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
g:j=Fn34335(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
f:f=Fn34496(m,l1)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
i:p= *(*int32)(unsafe.Add(a,_consts[31]))
if p==2{goto c
}
q=Fn35370(m,28249764)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto c
}
Fn34333(m,8868398,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[32]))=t
Fn35371(m,28249764)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d:v= *(*int32)(unsafe.Add(a,_consts[33]))
b=v
goto j
c:d= *(*int32)(unsafe.Add(a,_consts[32]))
if d<=0{goto d
}
*_i32(a,uint32(l1))=d
goto d
k:e=b+4
goto l
}
func Fn3597(m*base.Module,l0 int32,l1 int32){b:=m.M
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
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[34]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[35]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[35]))))
s= *(*int32)(unsafe.Add(b,uint32(r<<2)+uint32(_consts[36])))
if int32(uint32(s)>>8)&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[35]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[35]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3598(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,d,j,k,l,a,n,e,o,p,q,c,f,r,g,h int32
i=m.G0
d=i-16
m.G0=d
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,d+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(d)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){c=3596
goto a
}
if 919551<uint32(a){c=13540
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
c=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(c<<(uint(f)%32))+uint32(_consts[38]))))
if r&3==f{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=d+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
c=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
c=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3599(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,d,i,j,k,a,l,e,n,o,p,c,q,f,g int32
h=m.G0
d=h-16
m.G0=d
Fn3096(m,0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=Fn3572(m,l0,d+12)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(d)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){c=3596
goto a
}
if 919551<uint32(a){c=13540
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[38]))))
c=a&31+p<<2
a:q=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[38]))))
if q&3==2{goto f
}
f=2
g:g=f
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=g
m.G0=d+16
return
b:return
c:g=1
goto h
d:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
c=a&31+l<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
c=a&31+n<<2
goto a
i:e=640
goto j
f:f=3
goto g
}
func Fn3853(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,e,f,j,k,l,b,n,o,p,q,r,s,t,u,c int32
var v,w,x,y,z,A,B,C,D,E,F,d,G,H,g,h int32
i= *_i32(a,uint32(l1)+56)
if i!=18{goto d
}
Fn3865(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn3864(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto e
}
r= *_i32(a,uint32(b)+56)
switch r-1{case 0:goto f
case 1:goto g
default:case 17:goto h
}
c: *_i32(a,uint32(l0)+164)=12
H= *_i32(a,uint32(l0)+20)
g=1
*_u8(a,uint32(H)+51)=uint8(g)
h=g
i:return h
d:e= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(f))
*_i32(a,uint32(e)+4)=j
k= *_i32(a,uint32(f)+4)
*_i32(a,uint32(e)+16)=k
return 1
a:return 0
e:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+52)
q=0
*_u8(a,uint32(l0)+160)=uint8(q)
*_i32(a,uint32(l0)+164)=p
return 1
b:switch d{case 0:h=1
goto i
default:goto c
case 2:goto j
}
g:E=Fn3856(m,l0,b,2717)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=E
goto b
h:Fn3865(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=Fn3864(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto k
}
z= *_i32(a,uint32(c)+56)
switch z-1{case 0:goto l
case 1:goto m
default:goto c
}
f:s=Fn3852(m,l0,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
goto b
k:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+52)
y=0
*_u8(a,uint32(l0)+160)=uint8(y)
*_i32(a,uint32(l0)+164)=x
return 1
m:C=Fn3855(m,l0,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto b
l:A=Fn3854(m,l0,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
goto b
j:G=0
*_u8(a,uint32(l0)+160)=uint8(G)
*_i32(a,uint32(l0)+164)=2
return 1
}
func Fn3870(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,d,k,l,f,n,g,o,e,h,p,q,r,b int32
c= *_i32(a,uint32(l1)+60)
i= *_i32(a,uint32(l2)+32)
if uint32(c)<uint32(i){b=l1
goto a
}
j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+32)=j+c
d= *_i32(a,uint32(l1)+56)
k= *_i32(a,uint32(l2)+44)
if d==k{goto d
}
e:switch d-2{case 0,21:goto f
default:b=l1
case 19:e=22
goto b
case 20,22,24:goto g
case 23:goto h
case 25:goto c
}
a:return b
c:r=1
*_u8(a,uint32(l2)+49)=uint8(r)
*_i32(a,uint32(l2))=2721
*_i32(a,uint32(l0)+108)=c
b=l0+48
goto a
d:l= *_i32(a,uint32(l2)+36)
if l==0{goto c
}
goto e
b:h=Fn3809(m,l0,e)
a=m.M
p=m.ExcPending
if p!=0{goto i
}
if h!=0{goto j
}
q= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=q+1
return l1
f:e=24
goto b
g:f= *_i32(a,uint32(l2)+36)
if f==0{b=l1
goto a
}
n= *_i32(a,uint32(l0)+44)
g=n-4
o= *_i32(a,uint32(g))
if o!=d{b=l1
goto a
}
*_i32(a,uint32(l0)+44)=g
*_i32(a,uint32(l2)+36)=f-1
return l1
h:e=26
goto b
i:return 0
j: *_i32(a,uint32(l0)+164)=h
return 0
}
func Fn4069(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,b,c,k,l,d,n,o,i,p,e,j,q,r,s int32
var t,f int32
g= *_i32(a,uint32(l1))
if uint32(g)<uint32(l2){goto b
}
c:return 0
b:h=g
d:b= *_i32(a,uint32(h))
if uint32(b)<=127{goto e
}
if b&-128==63360{goto f
}
i= *_i32(a,uint32(l0)+16)
if i==0{goto g
}
p= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l0)+12)
if uint32(p)<uint32(e+j){goto h
}
if e!=0{goto i
}
j:r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=r+s
a:t= *_i32(a,uint32(l1))
f=t+4
*_i32(a,uint32(l1))=f
if uint32(f)<uint32(l2){h=f
goto d
}
goto c
e:c= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+8)
if c!=k{*_i32(a,uint32(l0)+12)=c+1
l= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(l+c))=uint8(b)
goto a
}
return 15
f:d= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+8)
if d!=n{*_i32(a,uint32(l0)+12)=d+1
o= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(o+d))=uint8(b)
goto a
}
return 15
g:return 1
h:return 15
i:q= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,q+j,i,e)
goto j
}
func Fn4300(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,d,c,e,f,g,r,s,t,h,i,u,j,b,v,w int32
var x,y,z,k,l,n,o,A,p,B,C,D int32
q= *_i32(a,uint32(l1)+40)
if q!=84{goto c
}
d= *_i32(a,uint32(l1)+24)
if d!=0{goto f
}
g:r=Fn4301(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return r
c:Fn4265(m,l0,l1,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h)+8)
if i==0{goto a
}
u= *_i32(a,uint32(h))
j= *_i32(a,uint32(u+i<<2-4))
if j==0{goto a
}
b=j
h:v= *_i32(a,uint32(b)+12)
if v==3{goto i
}
j:x=Fn4266(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto a
}
z= *_i32(a,uint32(b)+12)
if z==2{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k)+8)
if l==0{goto d
}
*_i32(a,uint32(k)+8)=l-1
d:n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n)+8)
if o==0{goto a
}
A= *_i32(a,uint32(n))
p= *_i32(a,uint32(A+o<<2-4))
if p!=0{b=p
goto h
}
a:B= *_i32(a,uint32(l0)+48)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return C
f:c=d
k:e= *_i32(a,uint32(c)+16)
if e==0{goto e
}
f= *_i32(a,uint32(e)+28)
if 29<uint32(f){goto e
}
if int32(1)<<(uint(f)%32)&536872000!=0{goto c
}
e:g= *_i32(a,uint32(c)+28)
if g!=0{c=g
goto k
}
goto g
b:return 0
i:w= *_i32(a,uint32(b)+4)
if uint32(w-128)<5{goto a
}
goto j
goto d
}
func Fn4764(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,b int32
c= *(*int32)(unsafe.Add(a,_consts[39]))
if l0==c{return 23255276
}
d= *(*int32)(unsafe.Add(a,_consts[40]))
if l0==d{return 23255164
}
e= *(*int32)(unsafe.Add(a,_consts[41]))
if l0==e{return 23255192
}
f= *(*int32)(unsafe.Add(a,_consts[42]))
if l0==f{return 23255304
}
g= *(*int32)(unsafe.Add(a,_consts[43]))
if l0==g{return 23255332
}
h= *(*int32)(unsafe.Add(a,_consts[44]))
if l0==h{return 23255136
}
i= *(*int32)(unsafe.Add(a,_consts[45]))
if l0==i{return 23255108
}
j= *(*int32)(unsafe.Add(a,_consts[46]))
if l0==j{return 23255248
}
k= *(*int32)(unsafe.Add(a,_consts[47]))
if l0==k{return 23255416
}
l= *(*int32)(unsafe.Add(a,_consts[48]))
if l0==l{return 23255360
}
n= *(*int32)(unsafe.Add(a,_consts[49]))
if l0==n{return 23255388
}
o=23255220
p= *(*int32)(unsafe.Add(a,_consts[50]))
if p==l0{b=o
}else{b=0
}
return b
}
func Fn4765(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,b,B,c int32
d=23255276
e= *(*int32)(unsafe.Add(a,_consts[39]))
if l0==e{b=d
goto a
}
f=23255164
g= *(*int32)(unsafe.Add(a,_consts[40]))
if l0==g{b=f
goto a
}
h=23255192
i= *(*int32)(unsafe.Add(a,_consts[41]))
if l0==i{b=h
goto a
}
j=23255304
k= *(*int32)(unsafe.Add(a,_consts[42]))
if l0==k{b=j
goto a
}
l=23255332
n= *(*int32)(unsafe.Add(a,_consts[43]))
if l0==n{b=l
goto a
}
o=23255136
p= *(*int32)(unsafe.Add(a,_consts[44]))
if l0==p{b=o
goto a
}
q=23255108
r= *(*int32)(unsafe.Add(a,_consts[45]))
if l0==r{b=q
goto a
}
s=23255248
t= *(*int32)(unsafe.Add(a,_consts[46]))
if l0==t{b=s
goto a
}
u=23255416
v= *(*int32)(unsafe.Add(a,_consts[47]))
if l0==v{b=u
goto a
}
w=23255360
x= *(*int32)(unsafe.Add(a,_consts[48]))
if l0==x{b=w
goto a
}
y=23255388
z= *(*int32)(unsafe.Add(a,_consts[49]))
if l0==z{b=y
goto a
}
A= *(*int32)(unsafe.Add(a,_consts[50]))
if A!=l0{c=9844351
goto b
}
b=23255220
a:B= *_i32(a,uint32(b)+4)
c=B
b:return c
}
func Fn4931(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,h,i,d,j,k,l,n,o,p int32
var q,r int64
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+28)=0
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
g=Fn11538(m,f,8391137,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
i=int32(*_u8(a,uint32(c-7)))
if i==1{goto d
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(c-24672))=0
Fn4932(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
d:d= *_i32(a,uint32(b)+28)
if d==0{goto e
}
r= *_i64(a,uint32(c-24680))
k= *_i32(a,uint32(c-24672))
*_i32(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=r
l=Fn4934(m,l1,d,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13803(m,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if l==0{goto c
}
*_i32(a,uint32(l1)+8)=1
goto b
e:q= *_i64(a,uint32(c-24680))
j= *_i32(a,uint32(c-24672))
*_i32(a,uint32(l1)+8)=j
*_i64(a,uint32(l1))=q
goto c
}
func Fn4955(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,e,o,p,q,c,d,r,s,t int32
var u,v,w,x,f,y,g,z,A,B int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-48
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[51]))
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
f= *_i32(a,uint32(d))
y= *_i32(a,uint32(f)+80)
g=m.T0[y].(func(*base.Module,int32)int32)(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g==0{goto h
}
Fn11549(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn4956(m,l1,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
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
h: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4964(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,e,o,p,q,c,d,r,s,t int32
var u,v,w,x,f,y,z,A,B,C,g,D,E int32
_=z
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-48
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[51]))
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
f= *_i32(a,uint32(d))
y= *_i32(a,uint32(f)+108)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,f,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+44)
C= *_i32(a,uint32(B))
g=C-8
D= *_i32(a,uint32(g))
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(g))=0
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
goto b
}
func Fn4994(m*base.Module,l0 int32,l1 int32){a:=m.M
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
l= *(*int32)(unsafe.Add(a,_consts[52]))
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
x= *_i32(a,uint32(d))
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(f)+4)
z= *_i32(a,uint32(y)+100)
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
func Fn4997(m*base.Module,l0 int32,l1 int32){a:=m.M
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
l= *(*int32)(unsafe.Add(a,_consts[52]))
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
x= *_i32(a,uint32(d))
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(f)+4)
z= *_i32(a,uint32(y)+96)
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
func Fn5111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,c,p,h,G,q,H,r,I,d,s,J,b,i int32
var j,K,t,k,u,e,f,v,L,N,w,l,x,n,g,O int32
var P,Q,R,y,S,z,T,U,A,B int32
var C,V,W,o,X int64
_,_=T,V
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
c=F-16
m.G0=c
p=l0-4
h= *_i32(a,uint32(p))
G= *_i32(a,uint32(h)+24)
q=Fn13257(m,G+1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r= *_i32(a,uint32(h)+20)
if r!=0{goto h
}
i: *_i32(a,uint32(l1))=1
m.G0=c+16
return q
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:I= *_i32(a,uint32(h)+16)
d=I+24
s=r<<5
j:J=int32(*_u8(a,uint32(d-16)))
if J==0{goto b
}
b= *_i32(a,uint32(d))
i= *_i32(a,uint32(p))
if i==0{goto d
}
C= *_i64(a,uint32(b)+8)
if C==0{goto k
}
o=C
l:j= *_i32(a,uint32(i)+16)
K= *_i32(a,uint32(i)+12)
t= *_i32(a,uint32(j+(K|base.I32_wrap_i64(o))<<2))
if t== -1{goto m
}
k=t+j
u= *_i32(a,uint32(k)+24)
if u==b{n=k
goto e
}
e=k
f=u
n:X= *_i64(a,uint32(e)+16)
if X!=o{goto c
}
if f==0{goto c
}
v= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(b)+16)
if v!=L{goto c
}
N=Fn37983(m,f+20,b+20,v)
a=m.M
if N==0{n=e
goto e
}
c:w= *_i32(a,uint32(e)+12)
if w== -1{goto o
}
l=w+j
x= *_i32(a,uint32(l)+24)
if x!=b{e=l
f=x
goto n
}
n=l
e:g=n
f:if g==0{goto d
}
O= *_i32(a,uint32(g))
P= *_i32(a,uint32(O))
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0-8,c,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
z=c
p:T=Fn13284(m,q,b,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:A=32
B=s-A
if B!=0{d=d+A
s=B
goto j
}
goto i
d:y=Fn13554(m,l0,b,3,0,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if y==28089048{goto b
}
z=y
goto p
k:V=Fn13772(m,b)
a=m.M
W= *_i64(a,uint32(b)+8)
o=W
goto l
m:g=0
goto f
o:g=0
goto f
}
func Fn5183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,n,o,f,b,g,p,q,r,c,h,s,t,u,v,w int32
var i,d,x,j,k,l,y,z int32
e= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1)+320)
if uint32(e)<=uint32(n){goto b
}
o= *_i32(a,uint32(l1)+316)
f=e-o
*_i32(a,uint32(l0))=f
b=l3+f
g= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(l1)+320)
if uint32(g)<=uint32(p){goto b
}
q= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+24)=g-q
Fn5182(m,b,l1,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(b)+16)
if c!=0{goto e
}
f:d= *_i32(a,uint32(b)+20)
if d==0{goto c
}
x= *_i32(a,uint32(l1)+320)
if uint32(d)<=uint32(x){goto c
}
j= *_i32(a,uint32(l1)+316)
k=d-j
*_i32(a,uint32(b)+20)=k
if d!=j{goto g
}
l=0
h:Fn5173(m,l,l1,l2,l3,3887)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:Fn5186(m,b+28,l1,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:return
a:return
e:h= *(*int32)(unsafe.Add(a,_consts[53]))
s= *_i32(a,uint32(h)+152)
if uint32(c)<uint32(s){goto d
}
t= *_i32(a,uint32(h)+156)
if uint32(t)<=uint32(c){goto d
}
u=Fn5171(m,c,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=u
i: *_i32(a,uint32(b)+16)=i
goto f
d:w= *_i32(a,uint32(l1)+316)
i=c-w
goto i
g:l=l3+k
goto h
}
func Fn5311(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,f,x,g,y,e,z,h,A,B,i,j,k,l,C int32
var n,o,p,q,r,D,E,s,c,d,F,t,G int32
var u,H,v int64
w=m.G0
b=w-16
m.G0=b
f=1
x= *_i32(a,uint32(l0)+28)
if x!=f{goto c
}
e=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==4{goto d
}
h=1
A=Fn11526(m,e,b+8,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto e
}
i=h
j=e
k=9
f:l=0
Fn11503(m,k,i,l,l,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g:m.G0=b+16
return
b:n=base.I32_wrap_i64(v)
o= *(*int32)(unsafe.Add(a,_consts[54]))
if o==0{goto h
}
q=o
i:if uint32(n)<=76{goto j
}
r=0
k:D=int32(*_u16(a,uint32(r<<1)+uint32(_consts[55])))
E= *_i32(a,uint32(q)+20)
s=Fn37851(m,D+26781896,E)
a=m.M
c=Fn37997(m,s)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
t=d+20
if c!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
G=0
*_u8(a,uint32(c+t))=uint8(G)
goto g
e:H= *_i64(a,uint32(b)+8)
v=H
goto b
c:g=1
Fn11502(m,g,g)
a=m.M
y=m.ExcPending
if y==0{i=0
j=0
k=f
goto f
}
a:return
d:u= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=u
v=u
goto b
h:p=28255024
*(*int32)(unsafe.Add(a,_consts[54]))=p
q=p
goto i
j:r=n
goto k
l:base.MemoryCopy(m,t,s,c)
goto m
}
func Fn5336(m*base.Module,l0 int32){a:=m.M
var e,u,b,i,v,w,x,j,y,c,d,k,l,z,A,B int32
var C,D,E,n,f,g,o,p,q,h,r,F,s,t,G,H int32
_=C
e=0
u=m.G0
b=u-48
m.G0=b
*_i32(a,uint32(b)+44)=e
i=Fn11471(m,9844351)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn9005(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+36)=9066992
*_i32(a,uint32(b)+32)=8466922
Fn9007(m,2,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[56]))
if j!=0{goto b
}
q=i
h=e
c: *_i32(a,uint32(b))=8551626
if h!=0{goto d
}
r=9844351
e: *_i32(a,uint32(b)+4)=r
Fn9007(m,2,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
s= *_i32(a,uint32(b)+44)
if s!=0{goto f
}
t=q
g:Fn11415(m,t)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn9008(m)
a=m.M
H=m.ExcPending
if H==0{m.G0=b+48
return
}
a:return
b:y= *(*int32)(unsafe.Add(a,_consts[57]))
c=y
d=i
k=e
l=j<<5
h:z=int32(*_u8(a,uint32(c+8)))
if z!=0{goto i
}
f=d
g=k
j:o=32
p=l-o
if p!=0{c=c+o
d=f
k=g
l=p
goto h
}
q=f
h=g
goto c
i:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A))
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=d
C=Fn13850(m,b+44,0,8633810,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn11415(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n= *_i32(a,uint32(b)+44)
f=n
g=n
goto j
d:r=h+2
goto e
f:t=s
goto g
}
func Fn5369(m*base.Module,l0 int32){a:=m.M
var j,k,l,b,n,c,d,e,o,f,p,q,r,s,g,t int32
var u,v,w,x,y,z,h,i,A,B,C,D int32
_=t
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
b= *_i32(a,uint32(l0-8))
if b!=0{goto e
}
f:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(b)+4)
if n==0{goto a
}
c= *_i32(a,uint32(b))
if c==0{goto a
}
d= *_i32(a,uint32(c)+24)
if d==0{goto a
}
e=int32(*_u8(a,uint32(b)+16))
if e&1!=0{goto g
}
h:f= *_i32(a,uint32(c)+56)
if f!=0{goto i
}
if e&16==0{goto a
}
g=d
j:t=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=int32(*_u8(a,uint32(b)+16))
w=v&239
*_u8(a,uint32(b)+16)=uint8(w)
a:x=int32(*_u8(a,uint32(b)+16))
if x&1==0{goto c
}
y= *_i32(a,uint32(b)+48)
if 2<uint32(y){goto c
}
z= *_i32(a,uint32(b)+4)
if z==0{goto c
}
h= *_i32(a,uint32(b))
if h==0{goto c
}
i= *_i32(a,uint32(h)+52)
if i==0{goto c
}
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn5371(m,b,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto f
g:o= *_i32(a,uint32(b)+48)
if 2<uint32(o){goto a
}
goto h
i:p=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto a
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+24)
g=s
goto j
b:return
}
func Fn5941(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,h,c,i,j,k,l,d,n,o,e,p,q,f,r int32
var s int32
var t,u int64
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
Fn11551(m,l1,8939413,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c:c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
Fn11551(m,l1,8996763,6)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e:t=int64(*_u32(a,uint32(l0)+8))
Fn11550(m,l1,9016816,3,t)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
u=int64(*_u32(a,uint32(l0)+12))
Fn11550(m,l1,9019853,3,u)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
if d!=0{goto f
}
Fn11551(m,l1,8560670,5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g:e= *_i32(a,uint32(l0)+20)
if e!=0{goto h
}
Fn11551(m,l1,8651901,3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i:f= *_i32(a,uint32(l0)+24)
if f!=0{goto j
}
Fn11551(m,l1,8794721,5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn11555(m,l1,8939413,4,b)
a=m.M
g=m.ExcPending
if g==0{goto c
}
a:return
d:Fn11555(m,l1,8996763,6,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto e
f:Fn11555(m,l1,8560670,5,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:Fn11555(m,l1,8651901,3,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
j:Fn11555(m,l1,8794721,5,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
}
func Fn6284(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,f,b,o,p,q,g,h,r,s,i,t,u,e,v,w int32
var x,j,c,k,y,l,z,d int32
_=w
n=m.G0
f=16
b=n-f
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
g=2
if p==8{goto d
}
h=0
e:r=Fn11539(m,o,h,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{d=g
goto b
}
i= *_i32(a,uint32(b)+12)
t=int32(*_u8(a,uint32(i)+8))
if t==8{goto f
}
g:v= *(*int32)(unsafe.Add(a,_consts[59]))
w=Fn11970(m,v,8421528,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=g
b: *_i32(a,uint32(l1)+8)=d
m.G0=b+16
return
d:h=l0+f
goto e
a:return
h:j=3
c= *_i32(a,uint32(e)+176)
if c==0{d=j
goto b
}
k= *_i32(a,uint32(c)+4)
if k&64!=0{goto c
}
y= *_i32(a,uint32(c))
l=y-1
*_i32(a,uint32(c))=l
if l!=0{goto c
}
if k&128!=0{goto i
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c: *_i32(a,uint32(e)+176)=0
d=j
goto b
f:u= *_i32(a,uint32(i))
e= *_i32(a,uint32(u-8))
if e!=0{goto h
}
goto g
i:Fn38023(m,c)
a=m.M
goto c
}
func Fn6428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,b,q,r int32
var s,t,u int32
var v,w int64
c= *_i32(a,uint32(l3))
if c!=0{goto f
}
g:e= *_i32(a,uint32(l3)+4)
if e!=0{goto h
}
i:g= *_i32(a,uint32(l3)+8)
if g!=0{goto j
}
k:i= *_i32(a,uint32(l3)+28)
switch i-1{case 0:goto l
case 1:goto m
default:}
b:v= *_i64(a,uint32(l3)+16)
if v==0{goto c
}
Fn6484(m,l1,9187542,5)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
w= *_i64(a,uint32(l3)+16)
Fn6521(m,l1,w)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(l3)+24))
if o!=1{goto c
}
Fn6484(m,l1,9168895,3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c:b= *_i32(a,uint32(l3)+32)
if b==0{goto d
}
q= *_i32(a,uint32(l3)+36)
if q==0{goto d
}
if b==1{goto n
}
Fn6484(m,l1,9183199,9)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e:t= *_i32(a,uint32(l3)+36)
Fn6526(m,l1,t,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d:return
f:Fn6484(m,l1,9310656,9)
a=m.M
d=m.ExcPending
if d==0{goto g
}
a:return
h:Fn6484(m,l1,9183190,8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto i
j:Fn6484(m,l1,9275058,8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto k
m:Fn6484(m,l1,9320840,4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
l:Fn6484(m,l1,9320918,3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
n:Fn6484(m,l1,9295379,5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
goto e
}
func Fn6494(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,b,B,C,D,j,E,k,e,F,l,G,H,I,J,K int32
var d,c,f,n,o,p,L,q,r,s,t,g,u,N,v,O int32
var P,Q,h int32
var w,x,y,i,z int64
_=P
A=m.G0
b=A-272
m.G0=b
B=Fn6486(m,l0,1,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto g
}
D= *_i32(a,uint32(l0))
j=Fn11218(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=255
e=j&k
if e!=k{goto h
}
i: *_i32(a,uint32(l1))=base.I32_extend8_s(j)
l=e-36
if 22<uint32(l){goto b
}
if int32(1)<<(uint(l)%32)&4194369==0{goto b
}
G= *_i32(a,uint32(l0))
H=Fn11221(m,G,b,255,b+268)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto c
}
J= *_i32(a,uint32(l0)+196)
K= *_i32(a,uint32(b)+268)
*_i32(a,uint32(l0)+196)=J+K
w=0
d=b
d:c=d+1
f=int32(*_i8(a,uint32(d)))
n=f&255
if n==32{d=c
goto d
}
if 4294967290<uint32(f-14){d=c
goto d
}
o=1
switch n-43{case 0:p=o
goto e
default:case 2:goto j
}
q=c-1
r=f
s=o
k:t=r-48
if uint32(t)<=9{goto l
}
i=w
m:if s!=0{goto n
}
z=i
o: *_i64(a,uint32(l2))=z
p:h=0
f:m.G0=b+272
return h
a:return 0
g: *_i32(a,uint32(l1))= -1
h= -1
goto f
h:F= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(l0)+196)=F+1
goto i
q: *_i64(a,uint32(l2))=0
goto p
c:h= -1
goto f
b:if e!=255{goto q
}
O= *(*int32)(unsafe.Add(a,_consts[59]))
P=Fn11970(m,O,8512405,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
e:L=int32(*_i8(a,uint32(c)))
q=c
r=L
s=p
goto k
j:p=0
goto e
l:g=q+1
u=t
x=w
r:y=x*10-base.I64_extend_i32_u(u)
N=int32(*_i8(a,uint32(g)))
v=N-48
if uint32(v)<10{g=g+1
u=v
x=y
goto r
}
i=y
goto m
n:z=0-i
goto o
}
func Fn6538(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,r,i,s,k,z,e,A,t,B,l,C,D,f,E int32
var F,c,u,v,G,d,n,H,I,o,J,K,L,N,O,P int32
var w,j,p,Q,g,R,x,S,q,T,U,h int32
var V int64
var W float64
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(l1)+8)=2
*_i32(a,uint32(b)+28)=0
r=9718121
i=b+28
if l0!=0{k=l0
goto e
}
s= *_i32(a,uint32(i))
if s!=0{k=s
goto e
}
f=0
b:if f!=0{goto f
}
g:m.G0=b+32
return
e:z=Fn38005(m,k,r)
a=m.M
e=z+k
A=int32(*_u8(a,uint32(e)))
if A==0{goto h
}
B=Fn37992(m,e,r)
a=m.M
l=B+e
C=int32(*_u8(a,uint32(l)))
if C!=0{goto i
}
*_i32(a,uint32(i))=0
f=e
goto b
h:t=0
*_i32(a,uint32(i))=t
f=t
goto b
i:D=0
*_u8(a,uint32(l))=uint8(D)
*_i32(a,uint32(i))=l+1
f=e
goto b
f:E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
c=f
j:u=61
v=Fn37989(m,c,u)
a=m.M
G=int32(*_u8(a,uint32(v)))
if G==u{goto k
}
d=0
l:if d!=0{goto m
}
Fn11571(m,l1,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:w=9718121
j=b+28
p= *_i32(a,uint32(j))
if p!=0{goto n
}
h=0
d:if h!=0{c=h
goto j
}
goto g
a:return
k:d=v
goto l
m:n=d+1
H=int32(*_i8(a,uint32(d)+1))
if 57<H{goto o
}
I=Fn37997(m,n)
a=m.M
o=0
J=Fn13637(m,n,I,b+16,b+8,o,o,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
switch J-4{case 0:goto p
case 1:goto q
default:}
o:Fn11555(m,l1,c,d-c,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
q:W= *_f64(a,uint32(b)+8)
Fn11553(m,l1,c,d-c,W)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
p:V= *_i64(a,uint32(b)+16)
Fn11550(m,l1,c,d-c,V)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
n:Q=Fn38005(m,p,w)
a=m.M
g=Q+p
R=int32(*_u8(a,uint32(g)))
if R==0{goto r
}
S=Fn37992(m,g,w)
a=m.M
q=S+g
T=int32(*_u8(a,uint32(q)))
if T!=0{goto s
}
*_i32(a,uint32(j))=0
h=g
goto d
r:x=0
*_i32(a,uint32(j))=x
h=x
goto d
s:U=0
*_u8(a,uint32(q))=uint8(U)
*_i32(a,uint32(j))=q+1
h=g
goto d
}
func Fn6592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,i,j,k,l,c,n,o,f,d,p,q,r,s,t int32
var g,u,v,w,x,y,e int32
var z float64
var A int64
_=x
h=m.G0
b=h-32
m.G0=b
i=Fn6499(m,l2,b+28)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto c
}
c= *_i32(a,uint32(b)+28)
if c<=0{goto d
}
n=Fn13257(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=n
f=c
e:d=Fn6501(m,l2,b+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto f
}
z=Fn37967(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11569(m,b+8,z)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11415(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g:g=f-1
if g!=0{f=g
goto e
}
h:u=int32(*_u16(a,uint32(l2)+148))
if u==0{goto i
}
w= *_i32(a,uint32(l3))
x=Fn13302(m,w,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j:e=0
b:m.G0=b+32
return e
a:return 0
c:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto k
}
Fn11567(m,l3,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= -1
goto b
k: *_i32(a,uint32(l1)+8)=2
e= -1
goto b
d: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
goto h
f:Fn11567(m,b+8,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
i:v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=v
A= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=A
goto j
}
func Fn6604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,R,c,S,T,t,U,b,u,v,w,f,g,x,V,y int32
var W,z,h,A,i,X,j,B,C,k,l,D,Y,E,Z,F int32
var n,G,o,aa,H,I,J,p,q,K,ab,L,ac,N,r,O int32
var s,e,P,ad,Q,ae int32
d=Fn13251(m,l0,l1,l2)
a=m.M
if d==0{goto a
}
R=int32(*_u8(a,uint32(d)+8))
if R==6{goto h
}
t=Fn13655(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if t==0{goto a
}
b=t
d:u= *_i32(a,uint32(b)+16)
if u==4{goto i
}
j=u
j:if j==3{goto k
}
H=j
l:if H!=1{e=0
goto b
}
I=b+20
J=9426750
if I==J{goto m
}
p=I
q=J
K=1
n:ab=int32(*_u8(a,uint32(p)))
L=int32(*_u8(a,uint32(ab)+uint32(_consts[60])))
ac=int32(*_u8(a,uint32(q)))
N=int32(*_u8(a,uint32(ac)+uint32(_consts[60])))
if L==N{goto o
}
s=L-N
e:e=base.B2i32(s==0)
b: *_i32(a,uint32(l3))=e
P= *_i32(a,uint32(b)+4)
if P&64!=0{goto a
}
ad= *_i32(a,uint32(b))
Q=ad-1
*_i32(a,uint32(b))=Q
if Q!=0{goto a
}
if P&128!=0{goto p
}
Fn11415(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
a:return
h:c= *_i32(a,uint32(d))
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{b=c
goto d
}
T= *_i32(a,uint32(c))
*_i32(a,uint32(c))=T+1
b=c
goto d
c:return
i:v=b+20
w=8879606
if v==w{goto q
}
f=v
g=w
x=4
r:V=int32(*_u8(a,uint32(f)))
y=int32(*_u8(a,uint32(V)+uint32(_consts[60])))
W=int32(*_u8(a,uint32(g)))
z=int32(*_u8(a,uint32(W)+uint32(_consts[60])))
if y==z{goto s
}
i=y-z
f:if i==0{e=1
goto b
}
X= *_i32(a,uint32(b)+16)
j=X
goto j
q:i=0
goto f
t:i=0
goto f
s:h=1
A=x-h
if A!=0{f=f+h
g=g+h
x=A
goto r
}
goto t
k:B=b+20
C=8578816
if B==C{goto u
}
k=B
l=C
D=3
v:Y=int32(*_u8(a,uint32(k)))
E=int32(*_u8(a,uint32(Y)+uint32(_consts[60])))
Z=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(Z)+uint32(_consts[60])))
if E==F{goto w
}
o=E-F
g:if o==0{e=1
goto b
}
aa= *_i32(a,uint32(b)+16)
H=aa
goto l
u:o=0
goto g
x:o=0
goto g
w:n=1
G=D-n
if G!=0{k=k+n
l=l+n
D=G
goto v
}
goto x
m:s=0
goto e
y:s=0
goto e
o:r=1
O=K-r
if O!=0{p=p+r
q=q+r
K=O
goto n
}
goto y
p:Fn38023(m,b)
a=m.M
return
}
func Fn6990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,e,i,j,k,l,n,o,p,c,q,d,r,f,s int32
var t,u,v,w int32
var g,x,y int64
_=v
h=m.G0
b=h-16
m.G0=b
e= *_i32(a,uint32(l2)+uint32(_consts[61]))
i= *_i32(a,uint32(l2))
j=int32(*_u8(a,uint32(i)+186))
*_u8(a,uint32(e)+186)=uint8(j)
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
k= *_i32(a,uint32(l2)+uint32(_consts[62]))
if k==42{goto c
}
d: *_i32(a,uint32(b)+8)=2
e:o= *_i32(a,uint32(l2))
p=int32(*_u16(a,uint32(o)+148))
if p!=1{goto f
}
u= *_i32(a,uint32(l2)+uint32(_consts[64]))
v=Fn13301(m,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
c:x= *_i64(a,uint32(l2)+uint32(_consts[63]))
l=Fn6553(m,b,e,x,base.B2i32(l3!=0))
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=l{goto e
}
goto d
a:return
f:c= *_i32(a,uint32(b))
q=int32(*_u8(a,uint32(b)+8))
if q!=10{goto g
}
d= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=r
*_i32(a,uint32(l1))=d
if f&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:y= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=c
goto b
h:s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
goto i
}
func Fn7060(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,d,o,f,p,q,g,r,s,t,h,b,u,i,v int32
var w,x,e,j,c,y,z,k int32
_=w
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(d-16))
if o==0{goto d
}
s=int32(*_u8(a,uint32(d-24)))
if s==0{goto a
}
t= *_i32(a,uint32(d-32))
h=t+48
if h==0{goto a
}
b= *_i32(a,uint32(h)+12)
if b==0{goto a
}
u= *_i32(a,uint32(b)+16)
if u&268435456!=0{goto e
}
i=27996664
f:v= *_i32(a,uint32(i))
w=Fn11547(m,l1,v)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
e= *_i32(a,uint32(l1))
*_i32(a,uint32(e-8))=0
*_i32(a,uint32(e-16))=b
*_i32(a,uint32(e-12))=b
j= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(j)+32)=c
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{goto g
}
z= *_i32(a,uint32(c))
*_i32(a,uint32(c))=z+1
k=262
h: *_i32(a,uint32(j)+40)=k
a:return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
b:return
d:f= *(*int32)(unsafe.Add(a,_consts[6]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
return
i:p= *_i32(a,uint32(f)+16)
q= *(*int32)(unsafe.Add(a,_consts[65]))
if p==q{goto a
}
goto j
e:i=27996660
goto f
g:k=6
goto h
}
func Fn7121(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,d,e,r,s,f,t,u,v,g,h,i int32
var c,j,w,x,y,z,k int32
var l,A int64
_=y
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
q= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(q-16))
if d==0{goto d
}
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=u
g= *_i32(a,uint32(d))
h= *_i32(a,uint32(g))
if h==0{goto b
}
i=g+4
c=i
e:l= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=l
j=base.I32_wrap_i64(int64(uint64(l)>>32))
if j&2097152!=0{goto f
}
g:A= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=A
Fn7101(m,b,b+16,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
y=Fn13301(m,x,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=c+8
if uint32(k)<uint32(i+h<<3){c=k
goto e
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
d:e= *(*int32)(unsafe.Add(a,_consts[6]))
if e!=0{goto h
}
i:f=0
Fn13876(m,f,8521472,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
h:r= *_i32(a,uint32(e)+16)
s= *(*int32)(unsafe.Add(a,_consts[65]))
if r==s{goto b
}
goto i
f: *_i32(a,uint32(b)+12)=j& -2097153
goto g
}
func Fn7200(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,d,c,f,o,p,g,q,r,h,s,t,u int32
var v,w,i,x,y,e,z,A,B,j,C int32
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d-16))
if c==0{goto d
}
r= *_i32(a,uint32(c)+16)
if r&268435539!=0{goto e
}
h= *_i32(a,uint32(c)+236)
if h!=0{goto f
}
t=int32(*_u8(a,uint32(d-24)))
if t!=0{goto g
}
x=Fn11547(m,b,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto a
}
e= *_i32(a,uint32(b))
z= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=z|256
A= *_i32(a,uint32(e)+20)
B= *_i32(a,uint32(A)+12)
if B!=0{goto h
}
j=2
i: *_i32(a,uint32(l1)+8)=j
Fn13803(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto a
}
b:return
d:f= *(*int32)(unsafe.Add(a,_consts[6]))
if f!=0{goto j
}
k:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
j:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[65]))
if o==p{goto a
}
goto k
e: *_i32(a,uint32(l1)+8)=2
goto a
f:s= *_i32(a,uint32(h)+4)
*_i32(a,uint32(l1)+8)=s&1|2
goto a
g:u= *_i32(a,uint32(d-32))
v= *_i32(a,uint32(u)+20)
w= *_i32(a,uint32(v)+12)
if w!=0{goto l
}
i=2
m: *_i32(a,uint32(l1)+8)=i
goto a
l:i=3
goto m
h:j=3
goto i
}
func Fn7230(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,d,f,p,q,g,r,s,e,t,u,v,h,i int32
var j,b,c,w,k,x int32
_=u
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
o= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(o-16))
if d==0{goto d
}
s=int32(*_u8(a,uint32(d)))
if s!=1{goto a
}
e= *_i32(a,uint32(d)+364)
if e==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[66]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
h= *_i32(a,uint32(l1))
*_i32(a,uint32(h-16))=e
*_i64(a,uint32(h-12))=0
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(e)+20)
b=Fn37997(m,j)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto e
}
f:x=0
*_u8(a,uint32(b+k))=uint8(x)
*_i32(a,uint32(i)+40)=262
*_i32(a,uint32(i)+32)=c
a:return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
b:return
d:f= *(*int32)(unsafe.Add(a,_consts[6]))
if f!=0{goto g
}
h:g=0
Fn13876(m,g,8521472,g)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
return
g:p= *_i32(a,uint32(f)+16)
q= *(*int32)(unsafe.Add(a,_consts[65]))
if p==q{goto a
}
goto h
e:base.MemoryCopy(m,k,j,b)
goto f
}
func Fn7317(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,d,c,e,n,o,p,q,r,s,t,u,v int32
var f,g,h,w,i,x,y,z,A,B,C int32
_,_=t,B
j=m.G0
b=j-32
m.G0=b
Fn7152(m,l0,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[6]))
if l!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d-16))
if c==0{goto d
}
o=int32(*_u8(a,uint32(c)+12))
if o&64!=0{goto c
}
p= *_i32(a,uint32(d)+32)
q= *_i32(a,uint32(c)+24)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b)+16)=r
*_i32(a,uint32(b)+20)=p
s= *(*int32)(unsafe.Add(a,_consts[65]))
t=Fn11991(m,s,0,8907171,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:v= *(*int32)(unsafe.Add(a,_consts[6]))
if v!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-16))
if g==0{goto e
}
i= *_i32(a,uint32(g)+24)
x= *_i32(a,uint32(i)+348)
if x!=0{goto b
}
y= *_i32(a,uint32(f)+32)
z= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=z
*_i32(a,uint32(b)+4)=y
A= *(*int32)(unsafe.Add(a,_consts[65]))
B=Fn11991(m,A,0,8907131,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+32
return
a:return
d:e=0
Fn13876(m,e,8521472,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
e:h=0
Fn13876(m,h,8521472,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn7319(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,n,x,c,y,d,b,z,e,A,f,B,o,C,i,j int32
var p,q,r,g,s,h,t,D,k,E,F,G,u,v,H,I int32
var l,J,K int32
w= *_i32(a,uint32(l0)+28)
if w!=1{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[67]))
z=int32(*_u8(a,uint32(l0)+56))
if z==8{goto f
}
k=b
g:if k==0{goto h
}
F= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,F+20,0,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
e:n=1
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
b:u=e-32
v=e-12
H= *_i32(a,uint32(v))
if H!=0{goto i
}
d: *_i32(a,uint32(e-8))=3
l= *_i32(a,uint32(d))
J= *_i32(a,uint32(l))
*_i32(a,uint32(l))=J+1
*_i32(a,uint32(e-24))=776
*_i32(a,uint32(u))=l
K= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(v))=K
return
f:e= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
A= *_i32(a,uint32(d))
f= *_i32(a,uint32(A)+16)
if f==b{goto b
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto j
}
r=f
k:g= *_i32(a,uint32(r)+8)
s=base.B2i32(g==b)
if g==b{h=s
goto c
}
if g!=0{r=g
goto k
}
h=s
c:t=h
l:if t!=0{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[67]))
k=D
goto g
j:o= *_i32(a,uint32(f)+312)
if o==0{goto m
}
C= *_i32(a,uint32(f)+328)
i=C
j=o-1
n:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{h=q
goto c
}
if j!=0{i=i+4
j=j-1
goto n
}
h=q
goto c
m:t=0
goto l
h:Fn11503(m,9,1,0,18,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
i:Fn13803(m,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn7425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,e,b,j,f,k,l,n,o,p,q,r,g,s,h,t int32
var c int32
var d int64
i=m.G0
e=16
b=i-e
m.G0=b
*_i32(a,uint32(b)+12)=0
if l5!=e{goto c
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if j&1==0{goto c
}
f=0
Fn13876(m,f,8767830,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= -1
b:m.G0=b+16
return c
c:l= *(*int32)(unsafe.Add(a,_consts[68]))
if l==2{goto f
}
if l5==8{goto d
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if o&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
p=m.ExcPending
if p==0{c= -1
goto b
}
a:return 0
f:Fn7367(m,2,8875545)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c= -1
goto b
d:d=Fn37979(m,l1+20,b+12,10)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=4{goto g
}
h:g= *_i32(a,uint32(b)+12)
if g==0{goto e
}
if uint64(d-7)<18446744073709551613{goto e
}
s=int32(*_u8(a,uint32(g)))
if s==0{goto i
}
e:h=0
Fn10898(m,h,2,9384487,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
goto b
g:Fn10898(m,8729643,8192,9043404,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto h
i: *(*int64)(unsafe.Add(a,_consts[71]))=d
c=0
goto b
}
func Fn7457(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,d,r,f,s,t,u,v,g,w int32
var c,h,i,j,e int64
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
n= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+16
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+12)=b+24
o=Fn11538(m,l,8805097,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(q))
r=int32(*_u8(a,uint32(d-19)))
if r&16!=0{goto c
}
c= *_i64(a,uint32(b)+24)
if 0<=c{goto d
}
e:Fn11511(m,3,8961243,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+32
return
a:return
c:f=0
Fn13876(m,f,8760634,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:u= *_i32(a,uint32(d-16))
v= *_i32(a,uint32(u-12))
g= *_i32(a,uint32(b)+20)
i=h-c
j=int64(*_u32(a,uint32(g)+16))
if i<j{goto g
}
e=j
h:w=m.Gophper.Shm_write(m,v,c,g+20,base.I32_wrap_i64(e))
a=m.M
if w!=0{goto i
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
goto b
d:h= *_i64(a,uint32(d-8))
if c<=h{goto f
}
goto e
g:e=i
goto h
i:base.Wasm_trap_unreachable()
for{}
}
func Fn7547(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,e,C,D,r,E,F,s,G,t,H,u,v,f,I,w int32
var l,g,J,K,L,N,O,P,x,y,c,z,Q,n,R,S int32
var A,h,T,U,V,b,W,i,o,X,p,d,B,j,Y,Z int32
var k,aa,ab int64
_,_,_,_=D,K,O,Y
q=0
e=Fn7527(m,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l1==0{goto i
}
x= *_i32(a,uint32(e)+44)
y=8991167
if x!=0{goto j
}
k:h=0
f:if h==0{j=l1
goto c
}
T= *(*int32)(unsafe.Add(a,_consts[73]))
U= *_i32(a,uint32(h)+12)
V= *_i32(a,uint32(U)+40)
b=Fn7635(m,T,e,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{j=l1
goto c
}
if l1==b{j=l1
goto c
}
i=b
l:if i==0{goto m
}
o= *_i32(a,uint32(i)+16)
if o==0{goto n
}
X= *_i32(a,uint32(o))
if X==3{goto o
}
p= *_i32(a,uint32(o)+28)
if b==p{d=q
goto b
}
if i!=p{i=p
goto l
}
d=q
b:if d!=0{goto p
}
B=l1
q:j=B
c:Y=Fn7529(m,l0,j,e)
a=m.M
Z=m.ExcPending
if Z==0{return
}
a:return
i:D=27997584
k=999998
r=0
E=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if E&4!=0{goto r
}
t= *(*int32)(unsafe.Add(a,_consts[75]))
H= *(*int32)(unsafe.Add(a,_consts[76]))
u= *_i32(a,uint32(t+(H|base.I32_wrap_i64(k))<<2))
if u== -1{l=r
goto d
}
v=u
s:f=v+t
ab= *_i64(a,uint32(f)+16)
if ab!=k{goto g
}
I= *_i32(a,uint32(f)+24)
if I!=0{goto g
}
g=f
h:if g!=0{goto t
}
Fn13870(m,1,8857045,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn7529(m,l0,0,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
d:g=l
goto h
r:aa=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
if uint64(k)<uint64(aa){goto u
}
v:g=0
goto h
u:F= *(*int32)(unsafe.Add(a,_consts[75]))
s=F+base.I32_wrap_i64(k)<<4
G=int32(*_u8(a,uint32(s)+8))
if G!=0{l=s
goto d
}
goto v
w:l=r
goto d
g:w= *_i32(a,uint32(f)+12)
if w!= -1{v=w
goto s
}
goto w
t:J= *_i32(a,uint32(g))
K=Fn7529(m,l0,J,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
j:c=x
x:z= *_i32(a,uint32(c)+8)
if z==0{goto e
}
Q=Fn37990(m,z,8922776)
a=m.M
if Q!=0{goto e
}
n= *_i32(a,uint32(c)+36)
if n==0{goto y
}
R= *_i32(a,uint32(n)+8)
S=Fn37990(m,R,y)
a=m.M
if S==0{h=c
goto f
}
e:A= *_i32(a,uint32(c)+24)
if A!=0{c=A
goto x
}
goto k
y:if y|n!=0{goto e
}
h=c
goto f
m:d=b
goto b
n:d=b
goto b
o:d=b
goto b
p:B=d
goto q
}
func Fn7797(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,x,c,y,d,n,i,b,e,z,o,A,j,k,p,q int32
var r,f,s,g,t,B,h,C,u,D,E,v,w,F,G,H int32
l= *_i32(a,uint32(l0)+28)
if 2<=uint32(l){goto e
}
if l==0{goto c
}
d=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n==8{goto f
}
v=n
g:if v&255==1{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[78]))
if w==0{goto h
}
G= *_i32(a,uint32(w)+4)
Fn11503(m,4,1,G+20,0,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
e:Fn11502(m,0,1)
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
c: *(*int32)(unsafe.Add(a,_consts[79]))=0
return
i: *_i32(a,uint32(h-24))=0
return
f:i= *_i32(a,uint32(d))
b= *(*int32)(unsafe.Add(a,_consts[78]))
if b==0{h=i
goto d
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto d
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto j
}
r=e
k:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto k
}
g=s
b:t=g
l:if t==0{goto m
}
B= *_i32(a,uint32(d))
h=B
d:C= *_i32(a,uint32(h-32))
if 0<=C{goto i
}
u=0
Fn11514(m,u,1,9049039,u)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
m:E=int32(*_u8(a,uint32(l0)+56))
v=E
goto g
j:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
A= *_i32(a,uint32(e)+328)
j=A
k=o-1
o:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto o
}
g=q
goto b
n:t=0
goto l
h:Fn11503(m,9,1,0,19,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
}
func Fn7859(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,c,b,i,j,d,k,l,n,f,e,o,p,q,r int32
var s,t,u,v int32
var w int64
_=u
g=m.G0
h=m.G4
if g-h<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+8)
d=Fn7866(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto d
}
n= *_i32(a,uint32(d))
f=n+12
e= *_i32(a,uint32(l0))
if uint32(e)<uint32(f){goto e
}
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+56)=13
*_i32(a,uint32(b)+48)=c+ -20
p=Fn13291(m,l2,8763111,8,c+-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto f
}
s= *_i32(a,uint32(d)+16)
m.T0[s].(func(*base.Module,int32,int32,int32))(m,l0+12,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn13311(m,l2,8763111,8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:w= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b))=w
Fn7834(m,l2,9032230,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e: *_i64(a,uint32(b)+24)=base.I64_extend_i32_u(e)
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(f)
Fn7834(m,l2,9011234,c+-48)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+32)=8763045
Fn7834(m,l2,8635152,c+-32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn7865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,i,j,k,e,l,n,o,f,p,c int32
var g,q,r,d,s,t,u,v int64
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l3)+4)
switch i-1{case 0:goto c
case 1:goto d
default:}
f=0
Fn13880(m,8512191,f)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c=f
a:m.G0=b+32
return c
d:d=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
l=Fn7863(m,b,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{goto e
}
s= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=s
t= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=t
u= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=u
v= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=v
o=2
*_u16(a,uint32(l0))=uint16(o)
*_i32(a,uint32(l1))=32
c=1
goto a
c:g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
j=Fn7864(m,b,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{goto f
}
q= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=q
r= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=r
e=1
*_u16(a,uint32(l0))=uint16(e)
*_i32(a,uint32(l1))=16
c=e
goto a
b:return 0
f:c=0
goto a
e:c=0
goto a
}
func Fn7941(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,c,q,d,r,e,s int32
var t,u,v,w,x,y,z,A,B,f int32
_,_=s,y
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,8635180,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
n= *_i32(a,uint32(b)+8)
if n!=32{goto d
}
c=Fn11443(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+16)=64
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
r= *_i32(a,uint32(b)+12)
e=0
s=Fn36904(m,d,32,r,32,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn36997(m,c+52,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto e
}
*_i32(a,uint32(l1))=c
A=0
*_u8(a,uint32(c)+84)=uint8(A)
B= *_i32(a,uint32(c)+4)
if B&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+16
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,o,1,8840332,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[80]))
y=Fn11970(m,x,8647430,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:f=6
goto g
}
func Fn7957(m*base.Module,l0 int32,l1 int32){a:=m.M
var aN,b,aO,aP,aQ,aR,aS,aT,aU,aV,c,u,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,v,h,w,x,y,z,A int32
var i,j,k,B,C,D,E,F,G,H,I,d,J,K,e,L int32
var N,f,O,P,g,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,l,n,an,ao int32
var ap,aq,ar,as,at,au,o,p,av,aw,ax,ay,az,aA,aB,q int32
var r,aC,aD,aE,aF,aG,aH,s,t,aI,aJ,a9,ba,bb,bc,aK int32
var aL,aM int32
var bd int64
aN=m.G0
b=aN-96
m.G0=b
aO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
aP=Fn11538(m,aO,8635180,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP== -1{goto c
}
aT= *_i32(a,uint32(b)+8)
if aT!=32{goto d
}
c= *_i32(a,uint32(b)+12)
u=b+16
Fn37028(m,u,24)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aK=28
aX= *_i32(a,uint32(b+aK))
aL=24
aY= *_i32(a,uint32(b+aL))
aM=20
aZ= *_i32(a,uint32(b+aM))
a0= *_i32(a,uint32(c+aK))
a1= *_i32(a,uint32(c+aL))
a2= *_i32(a,uint32(c+aM))
a3= *_i32(a,uint32(c+16))
a4= *_i32(a,uint32(c+12))
a5= *_i32(a,uint32(c+8))
a6= *_i32(a,uint32(c+4))
a7= *_i32(a,uint32(u))
a8= *_i32(a,uint32(c))
v=a7
h=a8
w=857760878
x=1634760805
y=2036477234
z=aX
A=aZ
i=a4
j=a5
k=a6
B=a0
C=a1
D=a3
E=1797285236
F=aY
G=a2
H=10
e:I=h+x
d=16
J=base.I32_rotl(v^I,d)
K=J+D
e=12
L=base.I32_rotl(K^h,e)
N=L+I
f=8
O=base.I32_rotl(N^J,f)
P=O+K
g=7
Q=base.I32_rotl(P^L,g)
R=i+E
S=base.I32_rotl(z^R,d)
T=S+B
U=base.I32_rotl(T^i,e)
V=U+R
W=Q+V
X=y+j
Y=base.I32_rotl(F^X,d)
Z=Y+C
aa=base.I32_rotl(Z^j,e)
ab=aa+X
ac=base.I32_rotl(ab^Y,f)
ad=base.I32_rotl(W^ac,d)
ae=w+k
af=base.I32_rotl(A^ae,d)
ag=af+G
ah=base.I32_rotl(ag^k,e)
ai=ah+ae
aj=base.I32_rotl(ai^af,f)
ak=aj+ag
al=ad+ak
am=base.I32_rotl(al^Q,e)
l=am+W
n=base.I32_rotl(l^ad,f)
an=n+al
ao=base.I32_rotl(S^V,f)
ap=ao+T
aq=base.I32_rotl(ap^U,g)
ar=aq+ab
as=base.I32_rotl(ar^aj,d)
at=as+P
au=base.I32_rotl(at^aq,e)
o=au+ar
p=base.I32_rotl(o^as,f)
av=p+at
aw=Z+ac
ax=base.I32_rotl(aw^aa,g)
ay=ax+ai
az=base.I32_rotl(ay^O,d)
aA=az+ap
aB=base.I32_rotl(aA^ax,e)
q=aB+ay
r=base.I32_rotl(q^az,f)
aC=r+aA
aD=base.I32_rotl(ah^ak,g)
aE=aD+N
aF=base.I32_rotl(aE^ao,d)
aG=aF+aw
aH=base.I32_rotl(aG^aD,e)
s=aH+aE
t=base.I32_rotl(s^aF,f)
aI=t+aG
aJ=H-1
if aJ!=0{v=r
h=base.I32_rotl(an^am,g)
w=q
x=s
y=o
z=t
A=p
i=base.I32_rotl(av^au,g)
j=base.I32_rotl(aC^aB,g)
k=base.I32_rotl(aI^aH,g)
B=aC
C=aI
D=av
E=l
F=n
G=an
H=aJ
goto e
}
*_i32(a,uint32(b+44))=s
*_i32(a,uint32(b+72))=t
*_i32(a,uint32(b+68))=n
*_i32(a,uint32(b+64))=p
*_i32(a,uint32(b+60))=r
*_i32(a,uint32(b+56))=l
*_i32(a,uint32(b+52))=o
*_i32(a,uint32(b+48))=q
*_i32(a,uint32(b+76))=1
bd= *_i64(a,uint32(b+32))
*_i64(a,uint32(b+88))=0
*_i64(a,uint32(b+80))=bd
a9=Fn13254(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a9
Fn11572(m,l1,b+44,52)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn11572(m,l1,b+16,24)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
b:m.G0=b+96
return
a:return
c:aR= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
d:aU= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,aU,1,8838509,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
goto b
}
func Fn7983(m*base.Module,l0 int32,l1 int32){a:=m.M
var cI,d,cJ,cK,cL,cM,cN,cO,ax,b,ay,e,c,cP,cQ,X int32
var cR,cS,bd,be,cT,Y,G,Z,az,bf,bg,cU,aA,aa,aB,aC int32
var cV,bh,ab,bi,aD,i,j,bj,bk,cW,cX,bl,bm,cY,cZ,bn int32
var bo,H,c0,c1,bp,I,ac,J,aE,ad,bq,br,c2,aF,ae,aG int32
var aH,c3,bs,af,bt,aI,k,l,bu,c4,bv,bw,c5,c6,bx,c7 int32
var by,bz,K,c8,c9,bA,L,ag,N,aJ,ah,bB,bC,da,aK,ai int32
var aL,aM,db,bD,aj,bE,aN,n,o,bF,dc,bG,bH,dd,de,bI int32
var df,bJ,bK,O,dg,dh,bL,P,ak,Q,aO,al,bM,bN,di,aP int32
var am,aQ,aR,dj,bO,an,bP,aS,p,q,bQ,dk,bR,bS,dl,dm int32
var bT,dn,bU,bV,aT,aU,bW,bX,aV,r,ao,s,do,dp,dq,bY int32
var bZ,b0,t,aW,u,ap,dr,ds,dt,b1,b2,b3,v,aX,w,aq int32
var du,dv,dw,b4,b5,b6,x,aY,y,ar,dx,dy,dz,b7,b8,b9 int32
var z,aZ,A,as,dA,dB,dC,ca,cb,cc,B,a0,C,at,dD,dE int32
var dF,cd,ce,cf,R,cg,S,ch,dG,ci,a1,au,cj,g,h,dH int32
var dI,f,a2,ck,D,av,a3,cl,cm,cn,a4,co,cp,cq,cr,T int32
var U,cs,ct,a5,a6,cu,dJ,a7,cv,cw,cx,a8,cy,E,F,cz int32
var dK,cA,cB,dL,dM,cC,dN,cD,cE,aw,a9,cF,ba,bb,cG,dO int32
var bc,dP,dQ,dR,V,W,dS,cH,dT int32
var dU,dV int64
_,_,_,_,_,_,_,_=dq,dt,dw,dz,dC,dF,dG,dQ
cI=m.G0
d=cI-80
m.G0=d
cJ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+4)=d+72
*_i32(a,uint32(d))=d+76
cK=Fn11538(m,cJ,8635180,d)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK== -1{goto b
}
cM= *_i32(a,uint32(d)+72)
if cM!=16{goto m
}
ax=d+16
b= *_i32(a,uint32(d)+76)
ay=0
e=m.G0
c=e+ -64
dU= *_i64(a,uint32(b))
dV=int64(*_u32(a,uint32(b+8)))
if dU|(dV^4294901760)!=0{goto n
}
cT=int32(*_u8(a,uint32(b+12)))
Y=cT
G=ay
Z=c
az=1
o:bf=10
bg=base.I32_div_u_s(Y,bf)
cU=Y-bg*bf|48
*_u8(a,uint32(G+(e+-4)))=uint8(cU)
aA=1
aa=G+aA
if 9<uint32(Y){Y=bg
G=aa
Z=Z+aA
az=az+aA
goto o
}
if 2147483646<uint32(G){H=c
goto d
}
if(Z+1)&3!=0{goto p
}
bi=aa
aD=c
q:if uint32(G)<3{H=aD
goto d
}
i=bi+c+56
j=aD
r:bj=3
bk=j+bj
cW=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bk))=uint8(cW)
cX=int32(*_u8(a,uint32(i+bj)))
*_u8(a,uint32(j))=uint8(cX)
bl=1
bm=2
cY=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(j+bl))=uint8(cY)
cZ=int32(*_u8(a,uint32(i+bl)))
*_u8(a,uint32(j+bm))=uint8(cZ)
bn=4
bo=j+bn
if bk!=Z{i=i-bn
j=bo
goto r
}
H=bo
d:c0=46
*_u8(a,uint32(H))=uint8(c0)
c1=int32(*_u8(a,uint32(b+13)))
bp=1
I=H+bp
ac=c1
J=0
aE=bp
ad=I
s:bq=10
br=base.I32_div_u_s(ac,bq)
c2=ac-br*bq|48
*_u8(a,uint32(J+(e+-4)))=uint8(c2)
aF=1
ae=J+aF
if 9<uint32(ac){ac=br
J=ae
aE=aE+aF
ad=ad+aF
goto s
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto t
}
bt=ae
aI=I
u:if uint32(J)<3{K=aI
goto e
}
k=bt+c+56
l=aI
v:bu=3
c4=int32(*_u8(a,uint32(k+bu)))
*_u8(a,uint32(l))=uint8(c4)
bv=1
bw=2
c5=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l+bv))=uint8(c5)
c6=int32(*_u8(a,uint32(k+bv)))
*_u8(a,uint32(l+bw))=uint8(c6)
bx=l+bu
c7=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(bx))=uint8(c7)
by=4
bz=l+by
if bx!=ad{k=k-by
l=bz
goto v
}
K=bz
e:c8=46
*_u8(a,uint32(K))=uint8(c8)
c9=int32(*_u8(a,uint32(b+14)))
bA=1
L=K+bA
ag=c9
N=0
aJ=bA
ah=L
w:bB=10
bC=base.I32_div_u_s(ag,bB)
da=ag-bC*bB|48
*_u8(a,uint32(N+(e+-4)))=uint8(da)
aK=1
ai=N+aK
if 9<uint32(ag){ag=bC
N=ai
aJ=aJ+aK
ah=ah+aK
goto w
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto x
}
bE=ai
aN=L
y:if uint32(N)<3{O=aN
goto f
}
n=bE+c+56
o=aN
z:bF=3
dc=int32(*_u8(a,uint32(n+bF)))
*_u8(a,uint32(o))=uint8(dc)
bG=1
bH=2
dd=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o+bG))=uint8(dd)
de=int32(*_u8(a,uint32(n+bG)))
*_u8(a,uint32(o+bH))=uint8(de)
bI=o+bF
df=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bI))=uint8(df)
bJ=4
bK=o+bJ
if bI!=ah{n=n-bJ
o=bK
goto z
}
O=bK
f:dg=46
*_u8(a,uint32(O))=uint8(dg)
dh=int32(*_u8(a,uint32(b+15)))
bL=1
P=O+bL
ak=dh
Q=0
aO=bL
al=P
A:bM=10
bN=base.I32_div_u_s(ak,bM)
di=ak-bN*bM|48
*_u8(a,uint32(Q+(e+-4)))=uint8(di)
aP=1
am=Q+aP
if 9<uint32(ak){ak=bN
Q=am
aO=aO+aP
al=al+aP
goto A
}
if 2147483646<uint32(Q){aT=P
goto g
}
if(al-O)&3!=0{goto B
}
bP=am
aS=P
C:if uint32(Q)<3{aT=aS
goto g
}
p=bP+c+56
q=aS
D:bQ=3
dk=int32(*_u8(a,uint32(p+bQ)))
*_u8(a,uint32(q))=uint8(dk)
bR=1
bS=2
dl=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q+bR))=uint8(dl)
dm=int32(*_u8(a,uint32(p+bR)))
*_u8(a,uint32(q+bS))=uint8(dm)
bT=q+bQ
dn=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bT))=uint8(dn)
bU=4
bV=q+bU
if al!=bT{p=p-bU
q=bV
goto D
}
aT=bV
g:aU=aT-c
if uint32(aU)<46{goto E
}
bc=0
h:if bc==0{goto F
}
V=Fn37997(m,d+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cH=W+20
if V!=0{goto G
}
H: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
dT=0
*_u8(a,uint32(V+cH))=uint8(dT)
b:m.G0=d+80
return
a:return
m:cN= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,cN,1,8840850,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto b
i:if bb!=0{goto I
}
J:dO=0
*_u8(a,uint32(ax+cG))=uint8(dO)
bc=ax
goto h
E:bb=aU+1
cG=aU
goto i
j:do=int32(*_u8(a,uint32(b+5)))
dp=int32(*_u8(a,uint32(b+4)))
if do|dp!=0{goto K
}
if ao<0{goto L
}
b0=ao
M:t=s
aW=aV
u=r+1
ap=b0
N:dr=int32(*_u8(a,uint32(b+7)))
ds=int32(*_u8(a,uint32(b+6)))
if dr|ds!=0{goto O
}
if ap<0{goto P
}
b3=ap
Q:v=t
aX=aW
w=u+1
aq=b3
R:du=int32(*_u8(a,uint32(b+9)))
dv=int32(*_u8(a,uint32(b+8)))
if du|dv!=0{goto S
}
if aq<0{goto T
}
b6=aq
U:x=v
aY=aX
y=w+1
ar=b6
V:dx=int32(*_u8(a,uint32(b+11)))
dy=int32(*_u8(a,uint32(b+10)))
if dx|dy!=0{goto W
}
if ar<0{goto X
}
b9=ar
Y:z=x
aZ=aY
A=y+1
as=b9
Z:dA=int32(*_u8(a,uint32(b+13)))
dB=int32(*_u8(a,uint32(b+12)))
if dA|dB!=0{goto aa
}
if as<0{goto ab
}
cc=as
ac:B=z
a0=aZ
C=A+1
at=cc
ad:dD=int32(*_u8(a,uint32(b+15)))
dE=int32(*_u8(a,uint32(b+14)))
if dD|dE!=0{goto ae
}
if at<0{goto af
}
cf=at
ag:R=B
cg=a0
S=C+1
ch=cf
ah:dG=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto ai
}
ci=cg
aj:if uint32(R)<uint32(S){goto ak
}
a1=R
al:if uint32(a1)<2{goto am
}
au=ci
an:cj=au+a1
g=c
h=ay
ao:if au==h{goto ap
}
if h==0{f=g
goto k
}
if base.B2i32(h==cj)&base.B2i32(0<=au)!=0{f=g
goto k
}
dI=58
*_u8(a,uint32(g))=uint8(dI)
f=g+1
k:a2=1
ck=b+h<<(uint(a2)%32)
D=int32(*_u8(a,uint32(ck)))
av=int32(*_u8(a,uint32(ck+a2)))
a3=av&15
if uint32(a3)<10{goto aq
}
cl=a3+87
ar: *_u8(a,uint32(c)+60)=uint8(cl)
if uint32(av|D<<8)<16{T=a2
U=f
goto c
}
cm=int32(uint32(av)>>4)
if uint32(av)<160{goto as
}
cn=cm+87
at: *_u8(a,uint32(c)+61)=uint8(cn)
if D==0{goto au
}
a4=D&15
if uint32(a4)<10{goto av
}
co=a4+87
aw: *_u8(a,uint32(c)+62)=uint8(co)
if uint32(D)<16{goto ax
}
cp=4
cq=int32(uint32(D)>>(uint(cp)%32))
if uint32(D)<160{goto ay
}
cr=cq+87
az: *_u8(a,uint32(c)+63)=uint8(cr)
T=cp
U=f+3
c:cs=U-f
ct=(cs+1)&3
if ct!=0{goto aA
}
a8=f
cy=T
aB:if uint32(cs)<3{aw=a8
a9=h
goto l
}
E=a8
F=cy+(e+ -8)
aC:cz=3
dK=int32(*_u8(a,uint32(F+cz)))
*_u8(a,uint32(E))=uint8(dK)
cA=1
cB=2
dL=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E+cA))=uint8(dL)
dM=int32(*_u8(a,uint32(F+cA)))
*_u8(a,uint32(E+cB))=uint8(dM)
cC=E+cz
dN=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cC))=uint8(dN)
cD=4
cE=E+cD
if cC!=U{E=cE
F=F-cD
goto aC
}
aw=cE
a9=h
l:cF=a9+1
if cF<8{g=aw
h=cF
goto ao
}
ba=aw-c
if uint32(ba)<46{bb=ba
cG=ba
goto i
}
bc=0
goto h
aD:if X!=0{goto aE
}
bW=2
aF:bX=0
aV= -1
r=bW
ao=base.B2i32(X!=bX)
s=bX
goto j
n:cP=int32(*_u8(a,uint32(b+1)))
cQ=int32(*_u8(a,uint32(b)))
X=cP|cQ
cR=int32(*_u8(a,uint32(b+3)))
cS=int32(*_u8(a,uint32(b+2)))
if cR|cS==0{goto aD
}
bd= -1
if X!=0{goto aG
}
be=0
aH:aV=be
r=ay
ao=bd
s=base.B2i32(X==0)
goto j
aG:be=bd
goto aH
p:aB=0
aC=e+ -5
aI:cV=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+c))=uint8(cV)
bh=1
ab=aB+bh
if az&3!=ab{aB=ab
aC=aC-bh
goto aI
}
bi=aa-ab
aD=ab+c
goto q
t:aG=0
aH=e+ -5
aJ:c3=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+I))=uint8(c3)
bs=1
af=aG+bs
if aE&3!=af{aG=af
aH=aH-bs
goto aJ
}
bt=ae-af
aI=af+I
goto u
x:aL=0
aM=e+ -5
aK:db=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+L))=uint8(db)
bD=1
aj=aL+bD
if aJ&3!=aj{aL=aj
aM=aM-bD
goto aK
}
bE=ai-aj
aN=aj+L
goto y
B:aQ=0
aR=e+ -5
aL:dj=int32(*_u8(a,uint32(am+aR)))
*_u8(a,uint32(aQ+P))=uint8(dj)
bO=1
an=aQ+bO
if aO&3!=an{aQ=an
aR=aR-bO
goto aL
}
bP=am-an
aS=an+P
goto C
aE:bW=1
goto aF
K:dq=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aM
}
bY=s
aN:if uint32(s)<uint32(r){goto aO
}
bZ=aV
aP:t=bY
aW=bZ
u=0
ap= -1
goto N
aM:bY=r
goto aN
aO:bZ=ao
goto aP
L:b0=2
goto M
O:dt=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aQ
}
b1=t
aR:if uint32(t)<uint32(u){goto aS
}
b2=aW
aT:v=b1
aX=b2
w=0
aq= -1
goto R
aQ:b1=u
goto aR
aS:b2=ap
goto aT
P:b3=3
goto Q
S:dw=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aU
}
b4=v
aV:if uint32(v)<uint32(w){goto aW
}
b5=aX
aX:x=b4
aY=b5
y=0
ar= -1
goto V
aU:b4=w
goto aV
aW:b5=aq
goto aX
T:b6=4
goto U
W:dz=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto aY
}
b7=x
aZ:if uint32(x)<uint32(y){goto a0
}
b8=aY
a1:z=b7
aZ=b8
A=0
as= -1
goto Z
aY:b7=y
goto aZ
a0:b8=ar
goto a1
X:b9=5
goto Y
aa:dC=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a2
}
ca=z
a3:if uint32(z)<uint32(A){goto a4
}
cb=aZ
a5:B=ca
a0=cb
C=0
at= -1
goto ad
a2:ca=A
goto a3
a4:cb=as
goto a5
ab:cc=6
goto ac
ae:dF=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto a6
}
cd=B
a7:if uint32(B)<uint32(C){goto a8
}
ce=a0
a9:R=cd
cg=ce
S=0
ch= -1
goto ah
a6:cd=C
goto a7
a8:ce=at
goto a9
af:cf=7
goto ag
ai:ci=ch
goto aj
ak:a1=S
goto al
am:au= -1
goto an
ap:dH=14906
*_u16(a,uint32(g))=uint16(dH)
aw=g+2
a9=cj-1
goto l
aq:cl=a3|48
goto ar
as:cn=cm|48
goto at
au:T=2
U=f+1
goto c
av:co=a4|48
goto aw
ax:T=3
U=f+2
goto c
ay:cr=cq|48
goto az
aA:a5=f
a6=T
cu=ct
ba:dJ=int32(*_u8(a,uint32(a6+(e+-5))))
*_u8(a,uint32(a5))=uint8(dJ)
a7=1
cv=a5+a7
cw=a6-a7
cx=cu-a7
if cx!=0{a5=cv
a6=cw
cu=cx
goto ba
}
a8=cv
cy=cw
goto aB
I:base.MemoryCopy(m,ax,c,bb)
goto J
F:dP= *(*int32)(unsafe.Add(a,_consts[80]))
dQ=Fn11970(m,dP,8647430,0)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto b
G:base.MemoryCopy(m,cH,d+16,V)
goto H
}
func Fn8017(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,l,n,d,o,p,i,e,q,r,g,s,f int32
var t,u,h,v,w,j,x,y,k int64
b=0
*_i32(a,uint32(l2))=4
*_i32(a,uint32(l1))=67108864
if l0==b{f=b
goto b
}
c=Fn13251(m,l0,8455635,11)
a=m.M
if c!=0{goto e
}
f:d=Fn13251(m,l0,8455745,9)
a=m.M
if d==0{goto c
}
o=int32(*_u8(a,uint32(d)+8))
if o==4{goto g
}
w=Fn13641(m,d,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
j=w
h:i=base.I32_wrap_i64(j)
*_i32(a,uint32(l2))=i
if i!=0{goto c
}
g=8962003
d:Fn13880(m,g,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f= -1
b:return f
e:l=int32(*_u8(a,uint32(c)+8))
if l==4{goto i
}
u=Fn13641(m,c,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h=u
j:if 2097144<uint64(h-8){g=8960349
goto d
}
*_i32(a,uint32(l1))=base.I32_wrap_i64(h)<<10
goto f
i:t= *_i64(a,uint32(c))
h=t
goto j
a:return 0
c:e=Fn13251(m,l0,8600508,7)
a=m.M
if e==0{f=b
goto b
}
q=int32(*_u8(a,uint32(e)+8))
if q==4{goto k
}
y=Fn13641(m,e,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
k=y
l:if k==1{f=b
goto b
}
g=8727586
goto d
g:v= *_i64(a,uint32(d))
j=v
goto h
k:x= *_i64(a,uint32(e))
k=x
goto l
}
func Fn8080(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,F,G,H,I,b,s,t,J,K,u,L,v,e,f int32
var c,N,w,O,k,l,P,x,Q,n,o,R,y,i,z,d int32
var g,S,A,T,h,B,C,D,U,p,E,V,j,W int32
var X int64
q= *_i32(a,uint32(l0)+16)
r=q-56
F=Fn8039(m,r)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l0)+28)
if H!=0{goto f
}
b= *_i32(a,uint32(F))
s=q-36
t= *_i32(a,uint32(s))
if t== -1{goto g
}
u=t
h:L= *(*int32)(unsafe.Add(a,_consts[81]))
v=4
e=0
f= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(L+u*12+v))
N= *_i32(a,uint32(b)+8)
w=N&v
if w!=0{goto i
}
if uint32(f)<=uint32(c){d=e
goto a
}
Q= *_i32(a,uint32(b)+16)
n=c
o=Q+c<<5+8
j:R=int32(*_u8(a,uint32(o)))
if R!=0{i=n
goto c
}
y=n+1
if f!=y{n=y
o=o+32
goto j
}
d=e
a:g=d
k:if g==0{goto l
}
S=int32(*_u8(a,uint32(g)+8))
if S!=12{h=g
goto d
}
A= *_i32(a,uint32(g))
T=int32(*_u8(a,uint32(A)+8))
if T!=0{h=A
goto d
}
*_i32(a,uint32(l1)+8)=1
return
b:return
f:Fn11501(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
return
g:Fn8050(m,b,r)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(s))
u=K
goto h
c:if uint32(f)<=uint32(i){d=e
goto a
}
z= *_i32(a,uint32(b)+16)
if w!=0{goto m
}
d=z+i<<5
goto a
i:if uint32(f)<=uint32(c){d=e
goto a
}
O= *_i32(a,uint32(b)+16)
k=c
l=O+c<<4+8
n:P=int32(*_u8(a,uint32(l)))
if P!=0{i=k
goto c
}
x=k+1
if f!=x{k=x
l=l+16
goto n
}
d=e
goto a
m:g=z+i<<4
goto k
l: *_i32(a,uint32(l1)+8)=1
return
d:B= *_i32(a,uint32(h)+8)
if B&65280==0{j=h
goto e
}
if B&255==10{goto o
}
p=h
p:E= *_i32(a,uint32(p))
V= *_i32(a,uint32(E))
*_i32(a,uint32(E))=V+1
j=p
e:X= *_i64(a,uint32(j))
W= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l1)+8)=W
*_i64(a,uint32(l1))=X
return
o:C= *_i32(a,uint32(h))
D=C+8
U=int32(*_u8(a,uint32(C)+17))
if U==0{j=D
goto e
}
p=D
goto p
}
func Fn8149(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,b,n,o,p,q,r,f,g,h,s,t,d int32
var e,u,i,v int32
j=m.G0
c=j-4096
m.G0=c
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(b-4148))
if n!=1{goto a
}
o= *_i32(a,uint32(b-4152))
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b-4100)))
if p==0{goto a
}
q=Fn8125(m,b-4168)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto c
}
a:f= *_i32(a,uint32(b-4156))
if f==0{goto f
}
h=f
g:s=Fn13814(m,h+20,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto d
}
d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
i=e+20
if d!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
v=0
*_u8(a,uint32(d+i))=uint8(v)
c:m.G0=c+4096
return
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto c
}
b:return
d: *_i32(a,uint32(l1)+8)=2
goto c
f:g= *_i32(a,uint32(b-4152))
if g==0{goto d
}
h=g
goto g
h:base.MemoryCopy(m,i,c,d)
goto i
}
func Fn8180(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,b,p,e,q,f,g,d,h,r,s,t,i,c,u int32
var v,j,w,k,x,y,z,A,B,l int32
var C int64
_=A
n= *_i32(a,uint32(l0)+28)
if n!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(b-4128))
if p==0{goto f
}
f=l0+16
g=b-4168
d=b-4096
h= *_i32(a,uint32(d))
if h==0{goto g
}
c=h
h:u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{goto b
}
v= *_i32(a,uint32(c))
j=v-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b: *_i32(a,uint32(d))=0
c:k=b-4104
x=int32(*_u8(a,uint32(k)))
if x!=0{goto i
}
j:z=int32(*_u8(a,uint32(b-4144)))
if z&2!=0{goto k
}
d:l=b-4088
C= *_i64(a,uint32(l))
*_i64(a,uint32(l))=C+1
l:return
e:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
f:e=0
Fn13876(m,e,9022530,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
g:r=int32(*_u8(a,uint32(b-4104)))
if r!=0{goto c
}
s=Fn8172(m,f,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto l
}
i= *_i32(a,uint32(d))
if i==0{goto c
}
c=i
goto h
i:Fn13803(m,b-4112)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(k))=0
goto j
k:A=Fn8172(m,f,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
goto d
}
func Fn8194(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,d,k,l,n,e,o,f,p,g,c,q,r,h,s int32
var i,t,u,v,w,x,y int32
var z int64
j=m.G0
b=j-32
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+16
l=Fn11538(m,k,8784366,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
e=d-4128
o= *_i32(a,uint32(e))
if o==0{goto d
}
g=d-4096
c= *_i32(a,uint32(g))
if c!=0{goto e
}
f:i=d-4104
t=int32(*_u8(a,uint32(i)))
if t!=0{goto g
}
h:v= *_i32(a,uint32(e))
z= *_i64(a,uint32(b)+24)
w= *_i32(a,uint32(b)+16)
x=Fn11225(m,v,z,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(x)
b:m.G0=b+32
return
a:return
d:f=0
Fn13876(m,f,9022530,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto c
}
r= *_i32(a,uint32(c))
h=r-1
*_i32(a,uint32(c))=h
if h!=0{goto c
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c: *_i32(a,uint32(g))=0
goto f
g:Fn13803(m,d-4112)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(i))=0
goto h
}
func Fn8218(m*base.Module,l0 int32){a:=m.M
var b,e,j,k,d,c,f,l,g,n,h,o,p,q,r,i int32
var s,t,u int32
var v int64
_=j
b= *_i32(a,uint32(l0)+96)
*_i64(a,uint32(b)+48)=0
v= *_i64(a,uint32(b)+24)
e= *_i32(a,uint32(b)+40)
if e!=0{goto e
}
f:d=b+68
d:c= *_i32(a,uint32(b)+16)
if c!=0{goto g
}
h:h= *_i32(a,uint32(b)+40)
if h!=0{goto i
}
j:q=0
*_u8(a,uint32(d))=uint8(q)
k:if v&4096==0{goto a
}
r=int32(*_u8(a,uint32(d)))
if r!=46{goto a
}
i=int32(*_u8(a,uint32(b)+69))
if i==0{goto d
}
if i!=46{goto a
}
s=int32(*_u8(a,uint32(b)+70))
if s==0{goto d
}
a:t=int32(*_u8(a,uint32(l0)+88))
if t!=0{goto l
}
m:return
e:j=Fn11225(m,e,0,0)
a=m.M
k=m.ExcPending
if k==0{goto f
}
b:return
g:f= *_i32(a,uint32(c)+4)
if f&64!=0{goto c
}
l= *_i32(a,uint32(c))
g=l-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
if f&128!=0{goto n
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
c: *_i32(a,uint32(b)+16)=0
goto h
n:Fn38023(m,c)
a=m.M
goto c
i:o=Fn11240(m,h,d)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=0{goto k
}
goto j
l:Fn13803(m,l0+80)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+88)=0
goto m
}
func Fn8271(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,h,i,j,k,l,n,o,p,b,q,f,r,s,t,c int32
var u,g,v,w,x,y int32
var z,A,d,B,C,D int64
_=n
if l1==0{goto c
}
i=int32(*_u8(a,uint32(l1)+8))
if i==4{goto d
}
A=Fn8268(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[6]))
if k!=0{goto b
}
d=A
e:B= *_i64(a,uint32(l0))
if uint64(B)<=uint64(d){goto f
}
p= *_i32(a,uint32(l0)+8)
b=p+base.I32_wrap_i64(d)<<4
q=int32(*_u8(a,uint32(l2)+9))
if q!=0{goto g
}
h:s=int32(*_u8(a,uint32(b)+9))
if s!=0{goto i
}
D= *_i64(a,uint32(l2))
y= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=y
*_i64(a,uint32(b))=D
b:return
c:e=0
Fn13876(m,e,8423851,e)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
d:z= *_i64(a,uint32(l1))
d=z
goto e
f:l= *(*int32)(unsafe.Add(a,_consts[82]))
n=Fn11970(m,l,8961318,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
g:f= *_i32(a,uint32(l2))
r= *_i32(a,uint32(f))
*_i32(a,uint32(f))=r+1
goto h
i:t= *_i32(a,uint32(l2))
C= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(b)+4)=C
c= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t
u= *_i32(a,uint32(c))
g=u-1
*_i32(a,uint32(c))=g
if g==0{goto j
}
w= *_i32(a,uint32(c)+4)
if w&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
j:Fn13802(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
}
func Fn8351(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,o,p,b,f,q,d,e,g,r,h,s,t,u int32
var v,i,j,w,x,y,c,z,A,B int32
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+28)
if o!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
f=b-88
q= *_i32(a,uint32(f))
if q!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:B=m.G0
m.G0=B+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto b
}
c:return
g:d= *_i32(a,uint32(b-84))
if d<0{goto a
}
e=d*40
g=d+1
i:r= *_i32(a,uint32(f))
h= *_i32(a,uint32(r+e))
s= *_i32(a,uint32(h)+64)
t= *_i32(a,uint32(s)+4)
u=m.T0[t].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if u!=0{goto j
}
*_i32(a,uint32(l1)+8)=3
goto b
a:j= *_i32(a,uint32(b-60))
if j==0{goto d
}
w=int32(*_u8(a,uint32(b-68)))
if w!=1{goto d
}
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(b-36))
c=0
Fn12023(m,j,x,y,c,c,c,c,c)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
d:A=0
*_u8(a,uint32(b-68))=uint8(A)
goto h
j:i=g-1
if 0<i{e=e-40
g=i
goto i
}
goto a
goto a
}
func Fn8596(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,q,c,j,r,k,s,l,t,u,b,n,o,p,v,d int32
var w,x,y,z,A,B,e,f,g,h,C,D,E,F int32
var G int64
i=0
q=m.G0
c=q-16
m.G0=c
j=1
r= *_i32(a,uint32(l0)+28)
if r!=j{goto d
}
l=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==10{goto e
}
b=l
f:n=1
o=6
p=9
v=int32(*_u8(a,uint32(b)+8))
if v!=7{e=o
f=b
g=p
h=n
goto c
}
d= *_i32(a,uint32(b))
w= *_i32(a,uint32(d))
if uint32(w)<2{goto b
}
x=Fn13279(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=x
z=int32(*_u8(a,uint32(d)+4))
if z&64!=0{goto b
}
A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A-1
B=int32(*_u8(a,uint32(b)+8))
if B==7{goto b
}
e=o
f=b
g=p
h=n
c:Fn11503(m,g,h,0,e,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g:m.G0=c+16
return
b: *_i32(a,uint32(c)+8)=23313120
D=Fn5987(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+12)=D
G= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c))=G
Fn8595(m,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto g
d:k=1
Fn11502(m,k,k)
a=m.M
s=m.ExcPending
if s==0{e=0
f=i
g=j
h=i
goto c
}
a:return
e:u= *_i32(a,uint32(l))
b=u+8
goto f
}
func Fn8695(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,y,k,z,e,A,B,l,n,C,o,p,q,r,D int32
var s,t,f,g,h,E,u,b,c,F,d,G,v,w,x,H int32
var I,J,K,L int32
_=K
i=0
j=1
y= *_i32(a,uint32(l0)+28)
if y!=j{goto f
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto g
}
l=1
n=Fn11520(m,e,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if n!=0{s=n
goto b
}
o=e
p=9
q=l
r=4
h:Fn11503(m,p,q,0,r,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
b:t= *(*int32)(unsafe.Add(a,_consts[83]))
if t!=0{goto i
}
j:b=0
c:c=Fn11945(m,s,b,512)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c==0{goto d
}
d= *_i32(a,uint32(c))
G= *_i32(a,uint32(c)+4)
v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=G
*_i32(a,uint32(l1))=d
if v&65280==0{goto e
}
w= *_i32(a,uint32(d)+4)
if w&15!=8{goto k
}
x=0
l:if x==0{goto m
}
Fn13807(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e:J=int32(*_u8(a,uint32(l1)+8))
if J!=11{goto d
}
K=Fn12019(m,l1,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:return
f:k=1
Fn11502(m,k,k)
a=m.M
z=m.ExcPending
if z==0{o=i
p=j
q=i
r=0
goto h
}
a:return
g:B= *_i32(a,uint32(e))
s=B
goto b
i:f=t
n:g= *_i32(a,uint32(f)+12)
if g!=0{goto o
}
p:u= *_i32(a,uint32(f)+32)
if u!=0{f=u
goto n
}
goto j
o:h= *_i32(a,uint32(g)+12)
E=int32(*_u8(a,uint32(g)))
if E!=1{b=h
goto c
}
if h!=0{b=h
goto c
}
goto p
k:x=w&128
goto l
m:H= *_i32(a,uint32(d))
*_i32(a,uint32(d))=H+1
goto e
}
func Fn8704(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,d,j,K,k,L,g,N,l,O,P,n,o,p,q,Q int32
var R,S,e,r,T,U,b,V,s,W,X,Y,t,u,v int32
var w,Z,h,c,x,y,z,A,i,B,C,D,E,F,G,H int64
var I,f int64
J=m.G0
d=J-16
m.G0=d
j=1
K= *_i32(a,uint32(l0)+28)
if K!=j{goto e
}
g=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==4{goto f
}
l=1
O=Fn11526(m,g,d+8,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto g
}
n=l
o=g
p=9
h:q=0
Fn11503(m,p,n,q,q,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:m.G0=d+16
return
d:if 4294967296<=uint64(h){goto i
}
S=m.G0
e=S-16
m.G0=e
c=0
*_i64(a,uint32(e)+8)=c
r=base.I32_wrap_i64(h)
*_i64(a,uint32(e))=base.I64_extend_i32_u(r)
T=0
U=m.G0
b=U-112
m.G0=b
*_i64(a,uint32(b)+104)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+96)=c
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_u16(a,uint32(b)+104)=uint16(T)
V= *(*int32)(unsafe.Add(a,_consts[84]))
*_i32(a,uint32(b)+80)=V
s= *_i32(a,uint32(e)+8)
if 999999999<uint32(s){u=28
goto j
}
x= *_i64(a,uint32(e))
if x<0{f=c
goto b
}
*_i32(a,uint32(b)+20)=0
Fn37734(m,b,x,b+20)
a=m.M
y= -1
W= *_i32(a,uint32(b)+20)
z=0
A= *_i64(a,uint32(b)+8)
i=z-A&1
if W|base.B2i32(i^A!=z)!=0{f=y
goto b
}
if i<0{f=y
goto b
}
B= -1
C= *_i64(a,uint32(b))
D=C+base.I64_extend_i32_u(s)
E=0
F=base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(C)))+i
G=E-F&1
if G<E{goto k
}
H=D
l:if G^F!=0{goto m
}
I=H
n:f=I
b: *_i64(a,uint32(b)+88)=f
X=Fn37752(m,b- -64,b+24,1,b+60)
a=m.M
Y=int32(*_u16(a,uint32(b)+32))
if(X|Y)&65535!=0{goto o
}
t=0
p:u=t
j:m.G0=b+112
m.G0=e+16
if u!=0{goto q
}
v=0
r: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
goto c
g:Z= *_i64(a,uint32(d)+8)
h=Z
goto d
e:k=1
Fn11502(m,k,k)
a=m.M
L=m.ExcPending
if L==0{n=0
o=0
p=j
goto h
}
a:return
f:w= *_i64(a,uint32(g))
*_i64(a,uint32(d)+8)=w
h=w
goto d
i: *_i32(a,uint32(d))= -1
Fn11511(m,1,8446915,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
k:H=B
goto l
m:I=B
goto n
o:t=58
goto p
q:v=r
goto r
}
func Fn8729(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,f,t,g,u,d,v,w,h,i,x,j,k,l int32
var n,y,o,z,p,A,c,q,B,r,C int32
var D int64
e=0
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto d
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto e
}
h=1
i=Fn11520(m,d,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{o=i
goto c
}
j=d
k=9
l=h
n=4
f:Fn11503(m,k,l,0,n,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:D=Fn13418(m,o,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
p= *_i32(a,uint32(b)+12)
if p==0{goto b
}
*_i32(a,uint32(b))=p
Fn13870(m,2,9204975,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto b
}
B= *_i32(a,uint32(c))
r=B-1
*_i32(a,uint32(c))=r
if r!=0{goto b
}
if q&128!=0{goto g
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{j=e
k=f
l=e
n=0
goto f
}
a:return
e:w= *_i32(a,uint32(d))
o=w
goto c
g:Fn38023(m,c)
a=m.M
goto b
}
func Fn9006(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,i,b,j,k,l,d,g,e,n,c,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,h,D,E,F int32
_,_,_,_,_,_,_,_=k,p,s,u,x,z,B,E
f=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
j= *(*int32)(unsafe.Add(a,_consts[85]))
if j==f{goto d
}
e:if 0<l0{goto f
}
g:D= *(*int32)(unsafe.Add(a,_consts[85]))
if D==0{goto h
}
b:m.G0=b+16
return
d:k=Fn10962(m,9358253,14)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return
f:d=f
i:g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=g+4
e= *_i32(a,uint32(g))
if e!=0{goto j
}
k:c=9718121
l:o= *(*int32)(unsafe.Add(a,_consts[85]))
if o==0{goto m
}
w=Fn37997(m,c)
a=m.M
x=Fn10962(m,c,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d<l0-1{goto n
}
B=Fn10962(m,9843598,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:h=d+1
if l0!=h{d=h
goto i
}
goto g
j:n=int32(*_u8(a,uint32(e)))
if n!=0{c=e
goto l
}
goto k
m:p=Fn10962(m,9339112,4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn37997(m,c)
a=m.M
s=Fn10962(m,c,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn10962(m,9339153,5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
n:z=Fn10962(m,9611024,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
h:E=Fn10962(m,9782703,6)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn9024(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,b,u,v,g,h,w,i,j,k,l,x,c int32
var y,z,n,o,p,q,A,r,B,C,s int32
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto d
}
if d==0{goto e
}
b=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==6{goto f
}
g=1
h=Fn11520(m,b,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h!=0{c=h
goto b
}
i=9
j=b
k=g
l=4
g:Fn11503(m,i,k,0,l,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
c:o=int32(*_u8(a,uint32(n)))
p=o-97
if int32(1)<<(uint(p)%32)&2502657!=0{goto h
}
q=0
i:if q==0{goto j
}
r=Fn9009(m,base.I32_extend8_s(o))
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1))=r
C= *_i32(a,uint32(r)+4)
if C&64!=0{goto k
}
s=262
l: *_i32(a,uint32(l1)+8)=s
return
b:y= *_i32(a,uint32(c)+16)
if y==1{goto m
}
Fn11511(m,1,8660953,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
d:e=1
Fn11502(m,0,e)
a=m.M
t=m.ExcPending
if t==0{f=0
i=e
j=f
k=0
l=f
goto g
}
a:return
e:n=9154951
goto c
f:v= *_i32(a,uint32(b))
c=v
goto b
m:n=c+20
goto c
h:q=base.B2i32(uint32(p)<=21)
goto i
j:Fn11511(m,1,9583418,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
k:s=6
goto l
}
func Fn9044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,l,n,o,b,c,p,q,r,s,t,e,f,u,g int32
var v,w,x,h,y,z,A,i,j,B,C,D int32
_,_=n,z
k=int32(*_u8(a,uint32(l0)+32))
if k==1{goto d
}
e:l= *(*int32)(unsafe.Add(a,_consts[86]))
n=Fn11970(m,l,8667581,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return-1
f:b= *_i32(a,uint32(d))
c= *_i32(a,uint32(l0)+44)
if 0<=c{goto g
}
h: *_i32(a,uint32(b)+8)=3
f= -1
i:if f==0{goto c
}
if b==0{goto j
}
u= *_i32(a,uint32(b)+8)
g=u
k:if g==5{goto l
}
m:if b==0{goto n
}
x= *_i32(a,uint32(b)+8)
h=x
o:y= *(*int32)(unsafe.Add(a,_consts[87]))
z=Fn11970(m,y,8778240,base.I64_extend_i32_u(h))
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return-1
d:d= *_i32(a,uint32(l0)+40)
if d!=0{goto f
}
goto e
a:return 0
c:i=0
*_u8(a,uint32(l0)+34)=uint8(i)
*_i32(a,uint32(l0)+4)=l1
j= *_i32(a,uint32(l0)+36)
if j==i{goto b
}
if l1&65!=1{goto b
}
B= *_i32(a,uint32(j))
if B==0{goto b
}
C= *_i32(a,uint32(l0)+40)
D=1
*_u8(a,uint32(C)+8)=uint8(D)
b:return 0
p:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+20)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,c,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto q
}
e=0
r:f=e
goto i
g:p=int32(*_u8(a,uint32(b)+16))
if p&1!=0{goto p
}
goto h
q:e= -1
goto r
j:g=3
goto k
l:v=Fn11105(m,b,c,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto c
}
goto m
n:h=3
goto o
}
func Fn9172(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,v,w,x,y,f,z,b,A,B,g,h,C,i,c,D int32
var E,j,k,F,l,n,o,p,q,r,G,d,s,H,t,I int32
var J,u,K int32
e=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0)+28)
if y!=2{goto e
}
b=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto f
}
g=1
h=Fn11520(m,b,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{l=b
n=g
goto g
}
i=h
h:c=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==6{goto i
}
j=2
k=Fn11520(m,c,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if k!=0{d=k
goto c
}
l=c
n=j
g:o=4
p=l
q=n
r=9
j:Fn11503(m,r,q,0,o,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:K=m.G0
m.G0=K+32
return
d:base.Wasm_trap_unreachable()
for{}
c:s=Fn9169(m,d,23613164)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s==0{goto k
}
t= *_i32(a,uint32(s)+8)
if t==0{goto l
}
I=m.T0[t].(func(*base.Module,int32,int32)int32)(m,i,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto m
}
u=2
n: *_i32(a,uint32(l1)+8)=u
goto b
e:f=2
Fn11502(m,f,f)
a=m.M
z=m.ExcPending
if z==0{o=0
p=e
q=e
r=1
goto j
}
a:return
f:B= *_i32(a,uint32(b))
i=B
goto h
i:E= *_i32(a,uint32(c))
d=E
goto c
k: *_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(l1)+8)=3
goto b
m:u=3
goto n
}
func Fn9275(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,y,b,z,A,i,j,B,c,C,k,d,D,E int32
var l,n,F,e,G,o,p,q,H,I,r,s,t,u,v,w int32
var x,J int32
f=0
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto d
}
b=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
i=1
j=Fn11520(m,b,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==0{s=b
t=i
goto b
}
c=j
f:C= *_i32(a,uint32(c)+16)
if g==1{goto g
}
d=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==6{goto h
}
l=2
n=Fn11520(m,d,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n==0{s=d
t=l
goto b
}
e=n
i:G= *_i32(a,uint32(e)+16)
o=e+20
p=G
j:q=Fn9274(m,c+20,C,o,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1))=q
I= *_i32(a,uint32(q)+4)
if I&64!=0{goto k
}
r=262
l: *_i32(a,uint32(l1)+8)=r
return
c:Fn11503(m,u,w,0,x,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
d:h=1
Fn11502(m,h,2)
a=m.M
y=m.ExcPending
if y==0{u=h
v=f
w=f
x=0
goto c
}
a:return
b:u=9
v=s
w=t
x=4
goto c
e:A= *_i32(a,uint32(b))
c=A
goto f
g:k=0
o=k
p=k
goto j
h:E= *_i32(a,uint32(d))
e=E
goto i
k:r=6
goto l
}
func Fn9363(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,t,f,u,c,v,g,w,x,d,y,z,h,i int32
var A,j,k,l,n,o,p,q,B,r,C,D,E,F int32
var G int64
e=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
g=1
w=Fn11526(m,c,b+8,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
j=c
k=g
l=0
g:n=l
o=j
p=k
q=9
h:Fn11503(m,q,p,0,n,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i:m.G0=b+16
return
c:C=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if C==0{goto j
}
d:Fn11025(m,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto i
e:f=2
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{n=0
o=e
p=e
q=1
goto h
}
a:return
b:d=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==6{goto k
}
h=2
i=Fn11520(m,d,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!=0{r=i
goto c
}
j=d
k=h
l=4
goto g
f:G= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=G
goto b
k:z= *_i32(a,uint32(d))
r=z
goto c
j:D= *(*int32)(unsafe.Add(a,_consts[89]))
Fn14009(m,D,0)
a=m.M
E=1
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(E)
goto d
goto d
}
func Fn9500(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,d,c,l,e,n,o int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
i= *(*int32)(unsafe.Add(a,_consts[90]))
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,8402691,16,1)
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
*(*int32)(unsafe.Add(a,_consts[91]))=c
*_i32(a,uint32(c)+292)=7366
e=28080744
*_i32(a,uint32(c)+280)=e
base.MemoryCopy(m,e,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[92]))=7367
*(*int32)(unsafe.Add(a,_consts[93]))=7368
*(*int32)(unsafe.Add(a,_consts[94]))=24
*(*int32)(unsafe.Add(a,_consts[95]))=207
*(*int32)(unsafe.Add(a,_consts[96]))=0
n=Fn11015(m,8779536,28080848)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto c
}
d:m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *(*int64)(unsafe.Add(a,_consts[97]))=10000
goto d
}
func Fn9581(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,e,f,p,g,q,r,h,i,s,j,t,d,b,c int32
var u,k,v int32
var l int64
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f=e+32
p=int32(*_u8(a,uint32(e)+40))
switch p{case 0:goto c
default:h=f
case 10:goto d
}
e:l= *_i64(a,uint32(h))
i=base.I32_wrap_i64(l)
if l<=255{goto f
}
j=i-260
if uint32(j)<=151{goto g
}
d=0
h:if d==0{goto i
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
v=0
*_u8(a,uint32(b+k))=uint8(v)
return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
d:r= *_i32(a,uint32(f))
h=r+8
goto e
c:g=0
Fn13876(m,g,8726495,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
f:s= *_i32(a,uint32(i&255<<2)+uint32(_consts[98]))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=s
return
g:t= *_i32(a,uint32(j<<2)+uint32(_consts[99]))
d=t
goto h
i: *_i32(a,uint32(l1)+8)=1
return
j:base.MemoryCopy(m,k,d,b)
goto k
}
func Fn9606(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,v,w,b,i,x,j,y,c,k,d,l,z,n,o int32
var p,q,A,r,e,B,s,f,t,C,D,g,E,F,G,H int32
_=G
h=0
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
b=w-16
m.G0=b
i=1
x= *_i32(a,uint32(l0)+28)
if x!=i{goto f
}
c=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k==6{goto g
}
d=1
if k==d{f=d
goto b
}
l=Fn11520(m,c,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l!=0{e=l
goto c
}
n=9
o=c
p=d
q=5
h:Fn11503(m,n,p,0,q,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(b)+8)=f
t= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(t)+20)
D= *_i32(a,uint32(C)+12)
g=m.T0[D].(func(*base.Module,int32)int32)(m,t)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g==0{goto d
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=g
F= *_i32(a,uint32(g-4))
G=Fn9678(m,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c: *_i32(a,uint32(b))=e
B=int32(*_u8(a,uint32(e)+4))
if B&64!=0{goto i
}
s=262
j:f=s
goto b
g:r= *_i32(a,uint32(c))
if r!=0{e=r
goto c
}
f=1
goto b
f:j=1
Fn11502(m,j,j)
a=m.M
y=m.ExcPending
if y==0{n=i
o=h
p=h
q=0
goto h
}
a:return
i:s=6
goto j
}
func Fn9808(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,i,z,d,l,n,A,g,B,C,D,E,F,e,o int32
var G,H,I,j,p,c,k,J,K,L,q,r,s,f,h,N int32
var t,O,P,Q,R,u,S,v,T,U,w,b int32
_=A
x=m.G0
y=m.G4
if x-y<65536{goto j
}
i=23633176
z=m.G0
d=z-16
m.G0=d
l=2
if l0==0{b=l
goto a
}
n=0
if base.B2i32(l1==n)==base.B2i32(l2!=n){b=l
goto a
}
A=23633176
g=0
B= *(*int32)(unsafe.Add(a,_consts[100]))
if B==0{e=g
goto b
}
C= *(*int32)(unsafe.Add(a,_consts[101]))
if C==0{e=g
goto b
}
D= *(*int32)(unsafe.Add(a,_consts[102]))
if D==0{e=g
goto b
}
E= *(*int32)(unsafe.Add(a,_consts[103]))
if E==0{e=g
goto b
}
F= *(*int32)(unsafe.Add(a,_consts[104]))
e=base.B2i32(F!=0)
b:if e!=1{goto k
}
if l1==0{goto f
}
if l0==0{goto l
}
o=1
G= *_i32(a,uint32(l0)+16)
if G!=0{j=o
goto g
}
H= *_i32(a,uint32(l0)+24)
if H!=0{j=o
goto g
}
I= *_i32(a,uint32(l0)+28)
j=base.B2i32(I!=0)
g:p=j
m:if p==0{goto n
}
if l1==0{goto o
}
if l2==0{goto p
}
if uint32(l2)<=uint32(l1){f=1
goto c
}
c=l1
q:k=0
J=int32(*_u8(a,uint32(c)))
switch J-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:q=c
goto h
default:f=k
case 4:goto r
}
c:h=f
d:if h!=0{goto f
}
b=1
a:m.G0=d+16
return b
j:base.Wasm_trap_unreachable()
for{}
k:b=10
goto a
f:N= *_i32(a,uint32(l0)+76)
if N!=1{goto i
}
t= *_i32(a,uint32(l0)+8)
O= *_i32(a,uint32(l0)+12)
if t==O{goto i
}
P= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[P].(func(*base.Module,int32,int32))(m,i,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
i: *_i64(a,uint32(l0)+8)=0
if l1==0{goto s
}
R= *_i32(a,uint32(l0)+76)
if R==0{goto t
}
u: *_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
v=8
T=Fn9741(m,l0+v,d+v,i)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
if T!=0{goto v
}
w=3
w:b=w
goto a
l:p=0
goto m
n:b=12
goto a
o:h=0
goto d
p:h=0
goto d
x:f=r
goto c
h:r=1
s=q+r
if uint32(s)<uint32(l2){c=s
goto q
}
goto x
r:if l2-c<3{goto y
}
K=int32(*_u8(a,uint32(c)+1))
switch K-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto z
default:f=k
goto c
}
y:h=0
goto d
z:L=int32(*_u8(a,uint32(c)+2))
switch L-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:q=c+2
goto h
default:f=k
goto c
}
e:return 0
s:b=0
goto a
t:u=Fn9771(m,l0,i)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
if u!=0{b=u
goto a
}
goto u
v:w=0
goto w
}
func Fn9880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,i,x,f,g,h,b,y,j int32
var z,A,B,k,d,l,n,C,D,E,o,F,p,G,e int32
_=D
q=m.G0
c=q-16
m.G0=c
r=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if r==1{goto f
}
g: *_i32(a,uint32(l0))=1
p=Fn9863(m,l1,l3,l2,l0+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+4)=p
e=base.B2i32(p!=0)
b:m.G0=c+16
return e
f:s=int32(*_u8(a,uint32(l3)))
if s!=97{goto c
}
t=int32(*_u8(a,uint32(l3)+1))
if t!=98{goto c
}
u=int32(*_u8(a,uint32(l3)+2))
if u==0{goto h
}
c:if l2!=0{goto i
}
i=8391801
x=Fn37997(m,i)
a=m.M
f=x+1
g=Fn38022(m,f)
a=m.M
if g==0{goto d
}
if f==0{goto d
}
base.MemoryCopy(m,g,i,f)
d:h=g
j:b=Fn9863(m,l1,l3,h,l0+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn38023(m,h)
a=m.M
j=0
if b==j{e=j
goto b
}
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=2
z= *_i32(a,uint32(b)+68)
if z<0{goto k
}
B=Fn37920(m,b)
a=m.M
k= *_i32(a,uint32(b)+56)
if B==0{d=k
goto e
}
Fn37921(m,b)
a=m.M
d=k
e:if d<0{goto l
}
l=d
m:n=Fn15026(m,l,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+8)=n
if n!=0{e=1
goto b
}
D=Fn37923(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0
goto b
h:o=0
Fn9927(m,o,3,9332638,8946813,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto g
i: *_i32(a,uint32(c))=l2
v=Fn9949(m,8391776,c)
a=m.M
w=m.ExcPending
if w==0{h=v
goto j
}
a:return 0
k:A= *_i32(a,uint32(b)+56)
d=A
goto e
l: *(*int32)(unsafe.Add(a,_consts[106]))=8
l= -1
goto m
}
func Fn9970(m*base.Module)int32{a:=m.M
var j,b,g,h,c,k,l,n,o,p,e,q,i,r,s,t int32
var u,d,f,w int32
var v int64
j=0
b=Fn38022(m,36)
a=m.M
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+12)=j
*_i64(a,uint32(b)+16)=0
g= *(*int32)(unsafe.Add(a,_consts[107]))
*_i32(a,uint32(b))=g
h= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(b)+4)=h
c= *(*int32)(unsafe.Add(a,_consts[109]))
*_i32(a,uint32(b)+8)=c
if g== -1{goto d
}
if 0<g{goto e
}
k=j
f: *_i32(a,uint32(b))=k
e:if h== -1{goto g
}
l=0
if l<h{goto h
}
n=l
i: *_i32(a,uint32(b)+4)=n
h:o=1023
if c== -1{e=o
goto b
}
if 1023<c{e=o
goto b
}
p=0
if p<c{q=c
goto j
}
e=p
b: *_i32(a,uint32(b)+8)=e
q=e
j:i=q+1
r=16
s=0
if i==s{d=s
goto c
}
v=base.I64_extend_i32_u(i)*base.I64_extend_i32_u(r)
t=base.I32_wrap_i64(v)
if uint32(i|r)<65536{d=t
goto c
}
if base.I32_wrap_i64(int64(uint64(v)>>32))!=0{goto k
}
u=t
l:d=u
c:f=Fn38022(m,d)
a=m.M
if f==0{goto a
}
w=int32(*_u8(a,uint32(f-4)))
if w&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,f,int32(0),d)
a: *_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=f
return b
d:k=2147483647
goto f
g:n=2147483647
goto i
k:u= -1
goto l
}
func Fn10163(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,c,n,d,o,p int32
var q,r int64
e=m.G0
b=e-32
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[110]))
*_i32(a,uint32(b)+24)=f
q= *(*int64)(unsafe.Add(a,_consts[111]))
*_i64(a,uint32(b)+16)=q
r= *(*int64)(unsafe.Add(a,_consts[112]))
*_i64(a,uint32(b)+8)=r
Fn10164(m,28082188,9230287,7,l0,b+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn10164(m,28082204,9195895,4,l0,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn10164(m,28082220,9182097,5,l0,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn10164(m,28082236,9304530,7,l0,b+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn10164(m,28082252,9220544,6,l0,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn10164(m,28082268,9178821,4,l0,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=8
Fn10164(m,28082300,9247156,c,l0,b+c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=8
Fn10164(m,28082284,9183299,d,l0,b+d)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(b)+16)
m.G0=b+32
return p
}
a:return 0
}
func Fn10191(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,f,X,Y,Z,aa,ab,b,j,r,s,ac,ad,H,k,ae int32
var I,J,t,u,af,ag,ah,ai,K,h,aj,c,i,ak,v,w int32
var al,am,L,l,an,N,O,x,y,ao,ap,aq,ar,as,P,Q int32
var d,n,z,A,at,au,R,o,av,S,T,B,C,aw,ax,ay int32
var az,e,p,D,E,aA,aB,U,q,aC,V,W,F,G,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO int64
g=m.G0
f=g+ -64
m.G0=f
X= *(*int32)(unsafe.Add(a,_consts[113]))
*_i32(a,uint32(f)+56)=X
aN= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(f)+48)=aN
aO= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(f)+40)=aO
Y=int32(*_u16(a,uint32(l1)+28))
*_i32(a,uint32(f)+32)=int32(uint32(Y)>>1)
Fn9948(m,g+-24,9844101,g+-32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(f)+16)=aa
Fn9948(m,g+-24,9844101,g+-48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b=g+ -24
j=4
r= *_i32(a,uint32(b)+4)
if r==0{goto b
}
s= *_i32(a,uint32(b))
if s==0{goto b
}
if uint32(r-1)<uint32(j+s){goto b
}
ac= *_i32(a,uint32(b)+8)
t=ac
u=s
f:base.MemoryCopy(m,t+u,int32(9844181),j)
af= *_i32(a,uint32(b)+8)
ag= *_i32(a,uint32(b))
ah=0
*_u8(a,uint32(af+ag+j))=uint8(ah)
ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+j
K=0
h=Fn9978(m,l2,K,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if h!=0{goto j
}
d=g+ -24
n=3
z= *_i32(a,uint32(d)+4)
if z==0{goto c
}
A= *_i32(a,uint32(d))
if A==0{goto c
}
if uint32(z-1)<uint32(n+A){goto c
}
at= *_i32(a,uint32(d)+8)
B=at
C=A
g:base.MemoryCopy(m,B+C,int32(9335120),n)
aw= *_i32(a,uint32(d)+8)
ax= *_i32(a,uint32(d))
ay=0
*_u8(a,uint32(aw+ax+n))=uint8(ay)
az= *_i32(a,uint32(d))
*_i32(a,uint32(d))=az+n
k:e=g+ -24
p=1
D= *_i32(a,uint32(e)+4)
if D==0{goto d
}
E= *_i32(a,uint32(e))
if E==0{goto d
}
if uint32(D-1)<uint32(p+E){goto d
}
aA= *_i32(a,uint32(e)+8)
F=aA
G=E
h:base.MemoryCopy(m,F+G,int32(9843598),p)
aD= *_i32(a,uint32(e)+8)
aE= *_i32(a,uint32(e))
aF=0
*_u8(a,uint32(aD+aE+p))=uint8(aF)
aG= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aG+p
aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(f)+48)
*_i32(a,uint32(f))=aI
Fn9881(m,aH,8635152,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0))
Fn9882(m,aK)
a=m.M
aL=m.ExcPending
if aL==0{aM= *_i32(a,uint32(f)+48)
Fn38023(m,aM)
a=m.M
m.G0=f- -64
return
}
a:return
b:ad= *_i32(a,uint32(b)+8)
H=1028
k=Fn38025(m,ad,r+H)
a=m.M
*_i32(a,uint32(b)+8)=k
ae= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ae+H
I= *_i32(a,uint32(b))
if I!=0{t=k
u=I
goto f
}
J=0
*_u8(a,uint32(k))=uint8(J)
t=k
u=J
goto f
j:c=g+ -24
i= *_i32(a,uint32(h))
ak= *_i32(a,uint32(h)+8)
v= *_i32(a,uint32(c)+4)
if v==0{goto e
}
w= *_i32(a,uint32(c))
if w==0{goto e
}
if uint32(v-1)<uint32(w+i){goto e
}
al= *_i32(a,uint32(c)+8)
x=w
y=al
i:if i!=0{goto l
}
m:ao= *_i32(a,uint32(c)+8)
ap= *_i32(a,uint32(c))
aq=0
*_u8(a,uint32(ao+ap+i))=uint8(aq)
ar= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ar+i
as= *_i32(a,uint32(h)+12)
P=as-1
*_i32(a,uint32(h)+12)=P
if P==0{goto n
}
o:goto k
e:am= *_i32(a,uint32(c)+8)
L=i+1024
l=Fn38025(m,am,v+L)
a=m.M
*_i32(a,uint32(c)+8)=l
an= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=an+L
N= *_i32(a,uint32(c))
if N!=0{x=N
y=l
goto i
}
O=0
*_u8(a,uint32(l))=uint8(O)
x=O
y=l
goto i
l:base.MemoryCopy(m,x+y,ak,i)
goto m
n:Q= *_i32(a,uint32(h)+8)
if Q!=0{goto p
}
q:Fn38023(m,h)
a=m.M
goto o
p:Fn38023(m,Q)
a=m.M
goto q
c:au= *_i32(a,uint32(d)+8)
R=1027
o=Fn38025(m,au,z+R)
a=m.M
*_i32(a,uint32(d)+8)=o
av= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=av+R
S= *_i32(a,uint32(d))
if S!=0{B=o
C=S
goto g
}
T=0
*_u8(a,uint32(o))=uint8(T)
B=o
C=T
goto g
d:aB= *_i32(a,uint32(e)+8)
U=1025
q=Fn38025(m,aB,D+U)
a=m.M
*_i32(a,uint32(e)+8)=q
aC= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aC+U
V= *_i32(a,uint32(e))
if V!=0{F=q
G=V
goto h
}
W=0
*_u8(a,uint32(q))=uint8(W)
F=q
G=W
goto h
}
func Fn10207(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var am,b,an,ao,ap,O,h,aq,ar,c,as,t,u,P,at,au int32
var Q,l,av,R,S,v,w,aw,ax,T,ay,az,d,j,aA,x int32
var y,aB,aC,U,n,aD,V,W,z,A,aE,aF,aG,aH,e,o int32
var B,C,aI,aJ,X,p,aK,Y,Z,D,E,aL,aM,aN,aO,aP int32
var aa,ab,ac,i,aQ,f,k,aR,F,G,aS,aT,ad,q,aU,ae int32
var af,H,I,aV,aW,aX,aY,aZ,ag,ah,g,r,J,K,a0,a1 int32
var ai,s,a2,aj,ak,L,N,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var al int32
var bc,bd int64
am=m.G0
b=am-32
m.G0=b
an= *(*int32)(unsafe.Add(a,_consts[116]))
*_i32(a,uint32(b)+24)=an
bc= *(*int64)(unsafe.Add(a,_consts[117]))
*_i64(a,uint32(b)+16)=bc
bd= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(b)+8)=bd
ao=int32(*_u8(a,uint32(l2)+204))
if ao&1==0{goto b
}
ap= *_i32(a,uint32(l2)+48)
if ap==0{goto b
}
O=0
h=Fn9978(m,l2+72,O,O)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if h==0{goto b
}
Fn10206(m,b+8,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=b+8
as=40
t= *_i32(a,uint32(c)+4)
if t==0{goto c
}
u= *_i32(a,uint32(c))
if u==0{goto c
}
P=1
if uint32(t-P)<uint32(u+P){goto c
}
at= *_i32(a,uint32(c)+8)
v=at
w=u
h: *_u8(a,uint32(v+w))=uint8(as)
aw= *_i32(a,uint32(c)+8)
ax= *_i32(a,uint32(c))
T=1
ay=0
*_u8(a,uint32(aw+ax+T))=uint8(ay)
az= *_i32(a,uint32(c))
*_i32(a,uint32(c))=az+T
d=b+8
j= *_i32(a,uint32(h))
aA= *_i32(a,uint32(h)+8)
x= *_i32(a,uint32(d)+4)
if x==0{goto d
}
y= *_i32(a,uint32(d))
if y==0{goto d
}
if uint32(x-1)<uint32(y+j){goto d
}
aB= *_i32(a,uint32(d)+8)
z=y
A=aB
i:if j!=0{goto m
}
n:aE= *_i32(a,uint32(d)+8)
aF= *_i32(a,uint32(d))
aG=0
*_u8(a,uint32(aE+aF+j))=uint8(aG)
aH= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aH+j
e=b+8
o=4
B= *_i32(a,uint32(e)+4)
if B==0{goto e
}
C= *_i32(a,uint32(e))
if C==0{goto e
}
if uint32(B-1)<uint32(o+C){goto e
}
aI= *_i32(a,uint32(e)+8)
D=aI
E=C
j:base.MemoryCopy(m,D+E,int32(9611024),o)
aL= *_i32(a,uint32(e)+8)
aM= *_i32(a,uint32(e))
aN=0
*_u8(a,uint32(aL+aM+o))=uint8(aN)
aO= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aO+o
aP= *_i32(a,uint32(h)+12)
aa=aP-1
*_i32(a,uint32(h)+12)=aa
if aa==0{goto o
}
p:ac=0
i=Fn9978(m,l2+56,ac,ac)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if i!=0{goto q
}
r:g=b+8
r=2
J= *_i32(a,uint32(g)+4)
if J==0{goto f
}
K= *_i32(a,uint32(g))
if K==0{goto f
}
if uint32(J-1)<uint32(r+K){goto f
}
a0= *_i32(a,uint32(g)+8)
L=a0
N=K
k:base.MemoryCopy(m,L+N,int32(9825777),r)
a3= *_i32(a,uint32(g)+8)
a4= *_i32(a,uint32(g))
a5=0
*_u8(a,uint32(a3+a4+r))=uint8(a5)
a6= *_i32(a,uint32(g))
*_i32(a,uint32(g))=a6+r
a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b))=a8
Fn9881(m,a7,8635152,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0))
Fn9882(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
al= *_i32(a,uint32(b+8)+8)
if al!=0{goto s
}
b:m.G0=b+32
return
a:return
c:au= *_i32(a,uint32(c)+8)
Q=1025
l=Fn38025(m,au,t+Q)
a=m.M
*_i32(a,uint32(c)+8)=l
av= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=av+Q
R= *_i32(a,uint32(c))
if R!=0{v=l
w=R
goto h
}
S=0
*_u8(a,uint32(l))=uint8(S)
v=l
w=S
goto h
d:aC= *_i32(a,uint32(d)+8)
U=j+1024
n=Fn38025(m,aC,x+U)
a=m.M
*_i32(a,uint32(d)+8)=n
aD= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aD+U
V= *_i32(a,uint32(d))
if V!=0{z=V
A=n
goto i
}
W=0
*_u8(a,uint32(n))=uint8(W)
z=W
A=n
goto i
m:base.MemoryCopy(m,z+A,aA,j)
goto n
e:aJ= *_i32(a,uint32(e)+8)
X=1028
p=Fn38025(m,aJ,B+X)
a=m.M
*_i32(a,uint32(e)+8)=p
aK= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aK+X
Y= *_i32(a,uint32(e))
if Y!=0{D=p
E=Y
goto j
}
Z=0
*_u8(a,uint32(p))=uint8(Z)
D=p
E=Z
goto j
o:ab= *_i32(a,uint32(h)+8)
if ab!=0{goto t
}
u:Fn38023(m,h)
a=m.M
goto p
t:Fn38023(m,ab)
a=m.M
goto u
q:f=b+8
k= *_i32(a,uint32(i))
aR= *_i32(a,uint32(i)+8)
F= *_i32(a,uint32(f)+4)
if F==0{goto g
}
G= *_i32(a,uint32(f))
if G==0{goto g
}
if uint32(F-1)<uint32(G+k){goto g
}
aS= *_i32(a,uint32(f)+8)
H=G
I=aS
l:if k!=0{goto v
}
w:aV= *_i32(a,uint32(f)+8)
aW= *_i32(a,uint32(f))
aX=0
*_u8(a,uint32(aV+aW+k))=uint8(aX)
aY= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aY+k
aZ= *_i32(a,uint32(i)+12)
ag=aZ-1
*_i32(a,uint32(i)+12)=ag
if ag==0{goto x
}
y:goto r
g:aT= *_i32(a,uint32(f)+8)
ad=k+1024
q=Fn38025(m,aT,F+ad)
a=m.M
*_i32(a,uint32(f)+8)=q
aU= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aU+ad
ae= *_i32(a,uint32(f))
if ae!=0{H=ae
I=q
goto l
}
af=0
*_u8(a,uint32(q))=uint8(af)
H=af
I=q
goto l
v:base.MemoryCopy(m,H+I,aR,k)
goto w
x:ah= *_i32(a,uint32(i)+8)
if ah!=0{goto z
}
A:Fn38023(m,i)
a=m.M
goto y
z:Fn38023(m,ah)
a=m.M
goto A
f:a1= *_i32(a,uint32(g)+8)
ai=1026
s=Fn38025(m,a1,J+ai)
a=m.M
*_i32(a,uint32(g)+8)=s
a2= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=a2+ai
aj= *_i32(a,uint32(g))
if aj!=0{L=s
N=aj
goto k
}
ak=0
*_u8(a,uint32(s))=uint8(ak)
L=s
N=ak
goto k
s:Fn38023(m,al)
a=m.M
goto b
}
func Fn10330(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,r,s,e,t,u,v,w,c,f,x,g int32
var h,i,y,z,j,A,k,d,l int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
b=p-32
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if r==8{goto e
}
e=0
f:t=Fn11539(m,q,e,8603560,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+20)
w= *_i32(a,uint32(v))
c= *_i32(a,uint32(w-8))
if c==0{goto g
}
g= *_i32(a,uint32(b)+28)
h= -1
if c==0{d=h
goto c
}
if g==0{d=h
goto c
}
i= *_i32(a,uint32(c)+24)
if i!=0{goto h
}
i:j=Fn15578(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+24)=j
if j!=0{goto j
}
k= -1
k:d=k
c:if d== -1{goto l
}
l=3
m: *_i32(a,uint32(l1)+8)=l
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
e:e=l0+16
goto f
a:return
g:f=0
Fn13876(m,f,8520852,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:y= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[y].(func(*base.Module,int32))(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto i
j:k=0
goto k
l:l=2
goto m
}
func Fn10456(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,j,k,l,n,o,b,p,f,q,d,r,s,t int32
var u,v,w,x,g,y,z,A,B,C,e int32
var D,E,F,G,H,I int64
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
j=Fn11538(m,i,8685424,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto c
}
l= *_i32(a,uint32(c)+12)
n= *_i32(a,uint32(l))
o= *(*int32)(unsafe.Add(a,_consts[121]))
b=Fn13504(m,n,8401704,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto c
}
f=2
q= *_i32(a,uint32(b))
if q==0{e=f
goto b
}
D= *_i64(a,uint32(b)+8)
E= *_i64(a,uint32(b)+16)
if uint64(E)<=uint64(D){e=f
goto b
}
d=Fn11442(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b))
F= *_i64(a,uint32(b)+8)
t=Fn37510(m,s,F,0,d+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto d
}
v= *_i32(a,uint32(c)+12)
w= *_i32(a,uint32(v))
G= *_i64(a,uint32(w)+8)
*_i64(a,uint32(d)+72)=G
x= *_i32(a,uint32(b))
H= *_i64(a,uint32(b)+8)
g=Fn37423(m,x,H,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d))=g
if g==0{goto d
}
I= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=I+1
z= *(*int32)(unsafe.Add(a,_consts[122]))
A=Fn13502(m,d,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1))=A
e=265
b: *_i32(a,uint32(l1)+8)=e
c:m.G0=c+16
return
a:return
d:Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=f
goto b
}
func Fn10507(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,c,d,l,n,e,o,p,q,r,s int32
var t,u,v,w,x,y,f int32
var z int64
g=m.G0
b=g-96
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
i=Fn11538(m,h,8549570,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(k-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:m.G0=b+96
return
a:return
e:n=int32(*_u8(a,uint32(c)+14))
if n==1{goto f
}
p= *_i32(a,uint32(b)+16)
if p==0{goto g
}
r= *_i32(a,uint32(b)+20)
if r==0{goto h
}
t= *_i32(a,uint32(b)+28)
u=Fn37509(m,d,t,0,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto i
}
z= *_i64(a,uint32(b)+48)
w= *_i32(a,uint32(b)+24)
x=Fn37417(m,d,z,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto j
}
f=3
k: *_i32(a,uint32(l1)+8)=f
goto b
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f:e=0
Fn13876(m,e,9049254,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
g:Fn11516(m,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
h:Fn11516(m,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
i: *_i32(a,uint32(l1)+8)=2
goto b
j:f=2
goto k
}
func Fn10539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,n,x,y,z,A,b,o,p,c,q,r,f,g,s int32
var h,i,t,u,d,v,B,j,k,C,w int32
var D int64
e=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if e!=0{goto c
}
l=1
d:n=l+l1
if l2!=0{goto e
}
z=Fn11462(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto f
}
b=z
g:if b!=0{goto h
}
o=0
i:if e!=0{goto j
}
p=0
k:c=p+b
q=int32(*_u8(a,uint32(l0)))
if q==0{d=c
goto b
}
if l1==0{d=c
goto b
}
r=1
f=l0+r
g=c
s=q
h=l1-r
l: *_u8(a,uint32(g))=uint8(s)
i=g+1
t=int32(*_u8(a,uint32(f)))
if t==0{d=i
goto b
}
u=1
if h!=0{f=f+u
g=i
s=t
h=h-u
goto l
}
d=i
b:v=0
*_u8(a,uint32(d))=uint8(v)
if e==v{goto a
}
*_i32(a,uint32(b))=l1
B=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
if B!=1{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[125]))
if j==0{goto a
}
if l2!=0{goto m
}
k=81
n:C= *_i32(a,uint32(j))
if k==C{goto a
}
w=j+k<<3
D= *_i64(a,uint32(w)+8)
*_i64(a,uint32(w)+8)=D+1
a:return c
c:l=9
goto d
e:x=Fn11413(m,n)
a=m.M
y=m.ExcPending
if y==0{b=x
goto g
}
f:return 0
h:o=8
goto i
j:p=o
goto k
m:k=82
goto n
}
func Fn10703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,l,n,b,g,o,p,q,r,s,t,e,u,c,v,w int32
var x,y,z,h,A,i,B,C,D,E,f,F,G,j,H,I int32
var J,K,L,N,O,d int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
g=1
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o)+112)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b+13,3,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==1{d=g
goto b
}
s=int32(*_u16(a,uint32(b)+13))
t=int32(*_u8(a,uint32(b)+15))
e=s|t<<16
if e!=0{goto d
}
j=Fn10761(m,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(I)+20)=j
J= *_i32(a,uint32(j))
K= *_i32(a,uint32(l1))
L= *_i32(a,uint32(K)+112)
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,J,l2,l3,l4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=base.B2i32(N==1)
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:u= *(*int32)(unsafe.Add(a,_consts[126]))
c=m.T0[u].(func(*base.Module,int32)int32)(m,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w)+112)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,c,l2,l3,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=1{goto e
}
f=g
f:if c==0{d=f
goto b
}
F= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=f
goto b
e:h=Fn10761(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(i)+20)=h
B= *_i32(a,uint32(h))
C= *_i32(a,uint32(i)+44)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32)int32)(m,B,e,c,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=D
goto f
}
func Fn10866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,b,f,c,p,q,r,g,s,t,u,d,v,h int32
var w,i,x,y,z,j,A,k,B,e int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-16
m.G0=b
f=1
c= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0)+788)
r= *_i32(a,uint32(l0)+136)
g= *_i32(a,uint32(c))
s= *_i32(a,uint32(c)+4)
t=Fn10846(m,l1,c,p,q,r,l0+700,g,s,14)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{e=f
goto b
}
d= *_i32(a,uint32(l1))
switch d{case 0:j=2120
goto c
case 1:goto e
default:}
*_i32(a,uint32(l1)+16)=d-1
v= *(*int32)(unsafe.Add(a,_consts[126]))
h=m.T0[v].(func(*base.Module,int32)int32)(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+12)=h
i= *_i32(a,uint32(l1)+16)
if i!=0{goto f
}
g:x= *_i32(a,uint32(l1)+12)
y= *_i32(a,uint32(l1)+16)
z=0
*_u8(a,uint32(x+y))=uint8(z)
e=0
b:m.G0=b+16
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b))=j
Fn10898(m,0,2,9514357,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
Fn10898(m,k,2,9038190,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=f
goto b
e:j=2123
goto c
f:base.MemoryCopy(m,h,g+1,i)
goto g
}
func Fn10992(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,e,b,n,d,o,f,p,q,g,h,r,s int32
var i,t,u,v int32
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[128]))
if e==0{goto d
}
b= *_i32(a,uint32(e)+24)
if b!=0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[4]))
g=q
h=6
f: *_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1))=g
r=Fn10967(m,16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[128]))
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(i)+8)
*_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c))=t+20
Fn10898(m,8786758,8,9535716,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=c+16
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
e:n= *_i32(a,uint32(e)+16)
d=Fn11462(m,(b+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if b!=0{goto g
}
h:p=0
*_u8(a,uint32(b+f))=uint8(p)
g=d
h=262
goto f
g:base.MemoryCopy(m,f,n,b)
goto h
}
func Fn11165(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,n,g,o,p,q,i,r,c,j,s,h,k,t,u int32
var d,v,w,l,x,e,y,z int32
_=u
b= *_i32(a,uint32(l0)+4)
if l1!=0{goto e
}
*_i64(a,uint32(b))= -4294967296
e=0
c:y=int32(*_u8(a,uint32(l0)+80))
if y&1!=0{goto f
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return e
e:f= *_i32(a,uint32(b))
if f!=0{goto g
}
i= *_i32(a,uint32(b)+4)
if i== -1{goto h
}
r=Fn14042(m,i)
a=m.M
*_i32(a,uint32(b)+4)= -1
c=r
b:j= *_i32(a,uint32(b)+16)
if j==0{e=c
goto c
}
s=m.G0
h=s-16
m.G0=h
k=Fn14097(m,j+20,h+12,28254700,28254704,1)
a=m.M
if k== -1{goto i
}
t= *(*int32)(unsafe.Add(a,_consts[129]))
u=Fn37760(m,k,t)
a=m.M
j:m.G0=h+16
d= *_i32(a,uint32(b)+16)
v=int32(*_u8(a,uint32(d)+4))
if v&64!=0{goto d
}
w= *_i32(a,uint32(d))
l=w-1
*_i32(a,uint32(d))=l
if l!=0{goto d
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d: *_i32(a,uint32(b)+16)=0
e=c
goto c
g:n=int32(*_u8(a,uint32(b)+8))
if n&1!=0{goto k
}
p=Fn37923(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=0
c=p
goto b
k: *(*int32)(unsafe.Add(a,_consts[106]))=0
g=Fn14083(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g&127!=0{c=g
goto b
}
c=int32(uint32(g)>>8)&255
goto b
a:return 0
h:return 0
i: *(*int32)(unsafe.Add(a,_consts[106]))=44
goto j
f:Fn38023(m,b)
a=m.M
return e
}
func Fn11471(m*base.Module,l0 int32)int32{a:=m.M
var f,h,b,g,c,i,j,k,d,l,e int32
f=0
h=m.G0
b=h-16
m.G0=b
g=Fn37997(m,l0)
a=m.M
c=g+1
if c==f{goto b
}
d=Fn11462(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if c==0{e=d
goto a
}
base.MemoryCopy(m,d,l0,c)
e=d
a:m.G0=b+16
return e
b:i= *(*int32)(unsafe.Add(a,_consts[130]))
j=int32(*_u8(a,uint32(i)+172))
*_i32(a,uint32(b))=g
Fn11410(m,j,9545943,b)
a=m.M
k=m.ExcPending
if k==0{e=f
goto a
}
c:return 0
}
func Fn11578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,c,d,k,e,l,b,n,f,g,h,o,p,q,r,s int32
var t,i,u,v int32
_=q
j=m.G0
c=j-16
m.G0=c
d=Fn11462(m,(l4+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d)+16)=l4
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if l4!=0{goto c
}
d:l=0
*_u8(a,uint32(l4+e))=uint8(l)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=d
b=Fn11462(m,(l2+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=b+20
if l2!=0{goto e
}
f:g=0
*_u8(a,uint32(l2+f))=uint8(g)
h= *_i32(a,uint32(l0))
o= *_i32(a,uint32(h)+20)
p= *_i32(a,uint32(o)+24)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,b,c,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto b
}
t= *_i32(a,uint32(b))
i=t-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:Fn13803(m,c)
a=m.M
v=m.ExcPending
if v==0{m.G0=c+16
return
}
a:return
c:base.MemoryCopy(m,e,l3,l4)
goto d
e:base.MemoryCopy(m,f,l1,l2)
goto f
}
func Fn11743(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,z,b,q,r,s,t,A,u,B,C,v,e,f int32
var g,D,w,c,E,x,F,h,i,j,k,G,l,y,d,H int32
var I int32
n=0
o= *_i32(a,uint32(l0)+28)
if 2<=uint32(o){goto f
}
if o!=0{goto g
}
h:Fn13870(m,8192,9041838,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[6]))
if C!=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[83]))
if v!=0{goto i
}
j:c=0
d:if c==0{goto k
}
l=c
e:y= *_i32(a,uint32(l)+8)
if y!=0{goto l
}
k: *_i32(a,uint32(l1)+8)=2
return
c:return
l:d= *_i32(a,uint32(y)+4)
*_i32(a,uint32(l1))=d
H=int32(*_u8(a,uint32(d)+4))
if H&64!=0{goto m
}
I= *_i32(a,uint32(d))
*_i32(a,uint32(d))=I+1
*_i32(a,uint32(l1)+8)=262
goto c
b:Fn11503(m,i,k,0,j,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
f:p=1
Fn11502(m,0,p)
a=m.M
z=m.ExcPending
if z==0{h=0
i=p
j=n
k=n
goto b
}
a:return
n:E= *_i32(a,uint32(b))
x=Fn12028(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if x!=0{l=x
goto e
}
h=b
i=r
j=q
k=s
goto b
g:b=l0+48
q=32
r=9
s=1
t=int32(*_u8(a,uint32(l0)+56))
if t==6{goto n
}
if t!=8{h=b
i=r
j=q
k=s
goto b
}
A= *_i32(a,uint32(b))
u= *_i32(a,uint32(A)+16)
if u!=0{l=u
goto e
}
goto h
i:e=v
o:f= *_i32(a,uint32(e)+12)
if f!=0{goto p
}
q:w= *_i32(a,uint32(e)+32)
if w!=0{e=w
goto o
}
goto j
p:g= *_i32(a,uint32(f)+12)
D=int32(*_u8(a,uint32(f)))
if D!=1{c=g
goto d
}
if g!=0{c=g
goto d
}
goto q
m: *_i32(a,uint32(l1)+8)=6
return
}
func Fn11798(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,l,v,w,x,n,o,p,y,q,d,r,s,f,z int32
var t,u,A,g,h,i,j,B,C,b,c,D int32
e=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto d
}
w= *(*int32)(unsafe.Add(a,_consts[131]))
x= *_i32(a,uint32(w)+84)
n=l0+48
o=9
p=int32(*_u8(a,uint32(l0)+56))
if p!=8{goto e
}
y= *_i32(a,uint32(n))
q=y
f:if k==1{goto g
}
d=l0- -64
r=0
s=int32(*_u8(a,uint32(l0)+72))
if s==8{goto h
}
f=0
switch s-1{case 0:b=f
c=r
goto a
default:case 5:goto i
}
t=2
u=Fn11520(m,d,t)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if u!=0{b=f
c=u
goto a
}
g=t
h=d
i=o
j=35
c:Fn11503(m,i,g,0,j,h)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return
a:Fn11797(m,l1,l0+16,q,b,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return
h:C= *_i32(a,uint32(d))
b=C
c=r
goto a
d:l=1
Fn11502(m,l,2)
a=m.M
v=m.ExcPending
if v==0{g=e
h=e
i=l
j=0
goto c
}
b:return
e:if p==1{q=e
goto f
}
g=1
h=n
i=o
j=19
goto c
g:b=0
c=x
goto a
i:z= *_i32(a,uint32(d))
b=f
c=z
goto a
}
func Fn11820(m*base.Module){a:=m.M
var b,c,h,d,i,j,k,l,e,n,o,p,f,q,r,s int32
var g,t,u,v int32
b= *(*int32)(unsafe.Add(a,_consts[132]))
if b==0{goto b
}
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto b
}
h= *_i32(a,uint32(b))
d=h-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
if c&128!=0{goto c
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[132]))=0
Fn13757(m,28088568)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13757(m,28088900)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13757(m,28088968)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[133]))
if e!=0{goto d
}
e:f= *(*int32)(unsafe.Add(a,_consts[134]))
if f!=0{goto f
}
g:g= *(*int32)(unsafe.Add(a,_consts[135]))
if g!=0{goto h
}
i: *(*int32)(unsafe.Add(a,_consts[136]))=0
return
c:Fn38023(m,b)
a=m.M
goto b
a:return
d:Fn13313(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[133]))
Fn11459(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[133]))=0
goto e
f:Fn13313(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[134]))
Fn11459(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[134]))=0
goto g
h:Fn13313(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[135]))
Fn11459(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[135]))=0
goto i
}
func Fn12023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){b:=m.M
var h,a,c,i,j,k,d,e,l,f,g,n,o,p int32
h=m.G0
a=h-96
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+64))=l1
*(*int32)(unsafe.Add(b,uint32(a)+32))=48
*(*int32)(unsafe.Add(b,uint32(a)+68))=l4
if l3!=0{goto d
}
c=a+80
e: *(*int32)(unsafe.Add(b,uint32(a)+56))=c
*(*int32)(unsafe.Add(b,uint32(a)+76))=l6
*(*int32)(unsafe.Add(b,uint32(a)+60))=l5
*(*int32)(unsafe.Add(b,uint32(a)+72))=l7
*(*int32)(unsafe.Add(b,uint32(a)+48))=0
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
i=Fn12021(m,a+32,a+12)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
k= *(*int32)(unsafe.Add(b,_consts[6]))
if k!=0{goto b
}
d=9844351
e= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if e!=0{goto f
}
f=d
g=d
g:n= *(*int32)(unsafe.Add(b,uint32(l0)+8))
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
*(*int32)(unsafe.Add(b,uint32(a)))=f
*(*int32)(unsafe.Add(b,uint32(a)+8))=n+20
Fn13872(m,16,8605961,a)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:c=l3
goto e
b:if l3==0{goto h
}
c:m.G0=a+96
return
a:return
f:l= *(*int32)(unsafe.Add(b,uint32(e)+4))
f=l+20
g=9362338
goto g
h:Fn13803(m,a+80)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn12381(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,r,g,s,t,c,u,v,h,w,x,d,y,i int32
var z,j,A,B,C,e,D,k,E,l,F,G,H,f,I,n int32
var J,o,K,L,N int32
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+4)
b=l0+p
q=int32(*_u8(a,uint32(b)+8))
if q==12{goto e
}
g=b
f:s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+32)
c=l0+t
u=int32(*_u8(a,uint32(c)+8))
if u==12{goto g
}
h=c
h:Fn12382(m,g,l0+s,h,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+4)
d=l0+x
y=int32(*_u8(a,uint32(d)+9))
if y==0{goto b
}
i= *_i32(a,uint32(d))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
A= *_i32(a,uint32(d))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C= *_i32(a,uint32(l1)+8)
e=l0+C
D=int32(*_u8(a,uint32(e)+9))
if D==0{goto c
}
k= *_i32(a,uint32(e))
E= *_i32(a,uint32(k))
l=E-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
F= *_i32(a,uint32(e))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:H= *_i32(a,uint32(l1)+32)
f=l0+H
I=int32(*_u8(a,uint32(f)+9))
if I==0{goto d
}
n= *_i32(a,uint32(f))
J= *_i32(a,uint32(n))
o=J-1
*_i32(a,uint32(n))=o
if o!=0{goto d
}
K= *_i32(a,uint32(f))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:N= *_i32(a,uint32(l0))
return N+56
e:r= *_i32(a,uint32(b))
g=r
goto f
g:v= *_i32(a,uint32(c))
h=v
goto h
a:return 0
}
func Fn12495(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,j,k,l,n,e,o,p,q,b,r,f,s,t,c int32
var u,v,g,h int32
var w int64
i=m.G0
d=i-16
m.G0=d
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l1)+12)
e=Fn12109(m,l0+4,k,d+12,l+n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{goto b
}
q= *_i32(a,uint32(l1)+4)
b=l0+q
r=int32(*_u8(a,uint32(b)+8))
switch r{case 0:goto c
default:case 10:goto d
}
e:c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
v= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
w= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=v
*_i64(a,uint32(c)+8)=w
g=c
f: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=g
h=l1+28
g:m.G0=d+16
return h
a:return 0
b:p= *_i32(a,uint32(l0))
h=p
goto g
c: *_i32(a,uint32(b)+8)=1
goto e
d:f= *_i32(a,uint32(b))
s= *_i32(a,uint32(f))
*_i32(a,uint32(f))=s+1
t= *_i32(a,uint32(b))
g=t
goto f
}
func Fn12883(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,d,l,n,o,e,f,p,q,r,g,h,s,c int32
var i,t,u int32
_,_=n,q
*_i32(a,uint32(l0))=l1
j= *(*int32)(unsafe.Add(a,_consts[6]))
if j!=0{c=l1
goto a
}
k= *_i32(a,uint32(l1)+16)
b=k&1
d=int32(*_u8(a,uint32(l1)+27))
if d!=18{goto b
}
if b!=0{goto c
}
n=27830836
o= *(*int32)(unsafe.Add(a,_consts[137]))
e=o-1
*(*int32)(unsafe.Add(a,_consts[137]))=e
f= *_i32(a,uint32(l1)+36)
if e==0{goto d
}
e:p=int32(*(*uint8)(unsafe.Add(a,_consts[138])))
if p!=1{c=f
goto a
}
i=f
f:t=Fn12112(m,l0,i)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
a:return c
h:if b==0{goto i
}
q=27830836
r= *(*int32)(unsafe.Add(a,_consts[137]))
g=r-1
*(*int32)(unsafe.Add(a,_consts[137]))=g
h= *_i32(a,uint32(l1)+36)
if g==0{goto j
}
k:s=int32(*(*uint8)(unsafe.Add(a,_consts[138])))
if s==1{i=h
goto f
}
c=h
goto a
b:if d==34{goto h
}
l= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+l)+8)=b|2
return l1+28
c:return l1+56
d: *(*int32)(unsafe.Add(a,_consts[137]))=65536
m.Gophper.Yield(m)
a=m.M
goto e
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[137]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
g:return 0
}
func Fn13088(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,l,n,e,o,p,q,b,r,s,t,h,i,u int32
var v,f,w,j,x,k,y,z,A int32
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto c
}
e=l0+c
o=int32(*_u8(a,uint32(e)+8))
switch o{case 0:goto d
default:b=e
case 10:goto e
}
a:r=int32(*_u8(a,uint32(b)+8))
if r==7{goto f
}
i=2
g:u=int32(*_u8(a,uint32(l1)+25))
if u&6==0{goto b
}
v= *_i32(a,uint32(l1)+4)
f=l0+v
w=int32(*_u8(a,uint32(f)+9))
if w==0{goto b
}
j= *_i32(a,uint32(f))
x= *_i32(a,uint32(j))
k=x-1
*_i32(a,uint32(j))=k
if k!=0{goto b
}
y= *_i32(a,uint32(f))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
b:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=i
return l1+28
c:if g==2{goto i
}
d=l0+c
l=int32(*_u8(a,uint32(d)+8))
if l!=10{b=d
goto a
}
n= *_i32(a,uint32(d))
b=n+8
goto a
i:b=l0+c
goto a
e:q= *_i32(a,uint32(e))
b=q+8
goto a
d:Fn12090(m,c,l0)
a=m.M
p=m.ExcPending
if p==0{b=28089048
goto a
}
h:return 0
f:s= *_i32(a,uint32(b))
t= *_i32(a,uint32(s)+24)
if t!=0{goto j
}
h=3
k:i=h
goto g
j:h=2
goto k
}
func Fn13091(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,l,n,e,o,p,q,b,r,s,t,h,i,u int32
var v,f,w,j,x,k,y,z,A int32
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto c
}
e=l0+c
o=int32(*_u8(a,uint32(e)+8))
switch o{case 0:goto d
default:b=e
case 10:goto e
}
a:r=int32(*_u8(a,uint32(b)+8))
if r==7{goto f
}
i=3
g:u=int32(*_u8(a,uint32(l1)+25))
if u&6==0{goto b
}
v= *_i32(a,uint32(l1)+4)
f=l0+v
w=int32(*_u8(a,uint32(f)+9))
if w==0{goto b
}
j= *_i32(a,uint32(f))
x= *_i32(a,uint32(j))
k=x-1
*_i32(a,uint32(j))=k
if k!=0{goto b
}
y= *_i32(a,uint32(f))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
b:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=i
return l1+28
c:if g==2{goto i
}
d=l0+c
l=int32(*_u8(a,uint32(d)+8))
if l!=10{b=d
goto a
}
n= *_i32(a,uint32(d))
b=n+8
goto a
i:b=l0+c
goto a
e:q= *_i32(a,uint32(e))
b=q+8
goto a
d:Fn12090(m,c,l0)
a=m.M
p=m.ExcPending
if p==0{b=28089048
goto a
}
h:return 0
f:s= *_i32(a,uint32(b))
t= *_i32(a,uint32(s)+24)
if t!=0{goto j
}
h=2
k:i=h
goto g
j:h=3
goto k
}
func Fn13618(m*base.Module,l0 int32){a:=m.M
var b,i,j,e,k,l,f,n,o,c,p,q,g,r,s,t int32
var d,u,v,h,w int32
b= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(b)))
if i==2{goto f
}
e= *_i32(a,uint32(b)+8)
k=int32(*_u8(a,uint32(e)+4))
if k&64!=0{goto c
}
l= *_i32(a,uint32(e))
f=l-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
Fn38023(m,e)
a=m.M
c:n= *_i32(a,uint32(b)+12)
if n!=0{goto d
}
Fn13620(m,b,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c= *_i32(a,uint32(b)+32)
if c==0{goto d
}
p=int32(*_u8(a,uint32(c)+4))
if p&64!=0{goto b
}
q= *_i32(a,uint32(c))
g=q-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn13313(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(c)+4))
if s&128!=0{goto g
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b: *_i32(a,uint32(b)+32)=0
d:d= *_i32(a,uint32(b)+40)
if d!=0{goto h
}
i:w=int32(*_u8(a,uint32(b)+7))
if w&2==0{goto j
}
k:return
f:Fn13619(m,b)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
g:Fn38023(m,c)
a=m.M
goto b
h:u=int32(*_u8(a,uint32(d)+4))
if u&64!=0{goto e
}
v= *_i32(a,uint32(d))
h=v-1
*_i32(a,uint32(d))=h
if h!=0{goto e
}
Fn38023(m,d)
a=m.M
e: *_i32(a,uint32(b)+40)=0
goto i
j:Fn38023(m,b)
a=m.M
goto k
}
func Fn14013(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,d,b int32
var e,f int64
if l0==4{goto b
}
if uint32(l0)<=250{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[106]))=28
b= -1
a:return b
b:g=int32(*(*uint8)(unsafe.Add(a,_consts[139])))
if g==0{base.MemoryFill(m,int32(28118064),int32(255),int32(256))
e=1024
*(*int64)(unsafe.Add(a,_consts[141]))=e
*(*int64)(unsafe.Add(a,_consts[140]))=e
f=8388608
*(*int64)(unsafe.Add(a,_consts[142]))=f
*(*int64)(unsafe.Add(a,_consts[143]))=f
i=1
*(*uint8)(unsafe.Add(a,_consts[139]))=uint8(i)
return 1024
}
h= *(*int32)(unsafe.Add(a,_consts[140]))
return h
e:if-2<c{goto f
}
switch c&255-1{case 0:d=200809
goto g
case 1:goto h
default:case 3:goto i
case 5,6:goto j
case 9:goto k
case 10:goto l
}
f:d=c
g:b=d
goto a
c:c=int32(*_i16(a,uint32(l0<<1)+uint32(_consts[144])))
if c!=0{goto e
}
goto d
k:b=0
goto a
j:b=1
goto a
l:b=2147483647
goto a
i:b=65536
goto a
h:b=131072
goto a
}
func Fn14045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,aa,b,e,ab,o,ac,ad,y,ae,z,f,af,p,ag,ah int32
var A,B,g,ai,q,aj,ak,C,D,h,al,r,am,an,E,F int32
var i,ao,s,ap,aq,G,H,l,ar,t,as,at,I,J,j,au int32
var u,av,aw,K,ax,ay,az,aA,n,k,v,L,N,O,aB,P int32
var Q,R,S,T,w,U,V,W,X,aC,Y,x,Z,c int32
d=0
aa=m.G0
b=aa-16
m.G0=b
e= *_i32(a,uint32(l0))
if e!=0{goto e
}
f: *_i32(a,uint32(b)+12)=e
if e==0{c=d
goto a
}
ae=int32(*_u8(a,uint32(e)))
if ae==0{c=d
goto a
}
z=b+12
f= *_i32(a,uint32(z))
if f!=0{goto g
}
h:if f==0{c=d
goto a
}
B=b+12
g= *_i32(a,uint32(B))
if g!=0{goto i
}
j:if g==0{c=d
goto a
}
D=b+12
h= *_i32(a,uint32(D))
if h!=0{goto k
}
l:if h==0{c=d
goto a
}
F=b+12
i= *_i32(a,uint32(F))
if i!=0{goto m
}
n:if i==0{c=d
goto a
}
H=b+12
l= *_i32(a,uint32(H))
if l!=0{goto o
}
p:if l==0{c=d
goto a
}
J=b+12
j= *_i32(a,uint32(J))
if j!=0{goto q
}
r:if j==0{c=d
goto a
}
ax=Fn37980(m,f,0,10)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l1))=ax
az=Fn37980(m,g,0,10)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i32(a,uint32(l1)+4)=az
n=h
c:k=n+1
v=int32(*_i8(a,uint32(n)))
L=v&255
if L==32{n=k
goto c
}
if 4294967290<uint32(v-14){n=k
goto c
}
N=1
switch L-43{case 0:O=N
goto d
default:case 2:goto s
}
P=k-1
Q=v
R=N
t:S=0
T=Q-48
if uint32(T)<=9{goto u
}
x=S
v:if R!=0{goto w
}
Z=x
x: *_i32(a,uint32(l1)+16)=j
*_i32(a,uint32(l1)+12)=i
*_i32(a,uint32(l1)+8)=Z
c=1
a:m.G0=b+16
return c
e:ab=Fn37992(m,e,9843598)
a=m.M
o=ab+e
ac=int32(*_u8(a,uint32(o)))
if ac!=0{goto y
}
y=0
z: *_i32(a,uint32(l0))=y
goto f
y:ad=0
*_u8(a,uint32(o))=uint8(ad)
y=o+1
goto z
g:af=Fn37992(m,f,9844189)
a=m.M
p=af+f
ag=int32(*_u8(a,uint32(p)))
if ag!=0{goto A
}
A=0
B: *_i32(a,uint32(z))=A
goto h
A:ah=0
*_u8(a,uint32(p))=uint8(ah)
A=p+1
goto B
i:ai=Fn37992(m,g,9844189)
a=m.M
q=ai+g
aj=int32(*_u8(a,uint32(q)))
if aj!=0{goto C
}
C=0
D: *_i32(a,uint32(B))=C
goto j
C:ak=0
*_u8(a,uint32(q))=uint8(ak)
C=q+1
goto D
k:al=Fn37992(m,h,9844189)
a=m.M
r=al+h
am=int32(*_u8(a,uint32(r)))
if am!=0{goto E
}
E=0
F: *_i32(a,uint32(D))=E
goto l
E:an=0
*_u8(a,uint32(r))=uint8(an)
E=r+1
goto F
m:ao=Fn37992(m,i,9844189)
a=m.M
s=ao+i
ap=int32(*_u8(a,uint32(s)))
if ap!=0{goto G
}
G=0
H: *_i32(a,uint32(F))=G
goto n
G:aq=0
*_u8(a,uint32(s))=uint8(aq)
G=s+1
goto H
o:ar=Fn37992(m,l,9844189)
a=m.M
t=ar+l
as=int32(*_u8(a,uint32(t)))
if as!=0{goto I
}
I=0
J: *_i32(a,uint32(H))=I
goto p
I:at=0
*_u8(a,uint32(t))=uint8(at)
I=t+1
goto J
q:au=Fn37992(m,j,9844189)
a=m.M
u=au+j
av=int32(*_u8(a,uint32(u)))
if av!=0{goto K
}
K=0
L: *_i32(a,uint32(J))=K
goto r
K:aw=0
*_u8(a,uint32(u))=uint8(aw)
K=u+1
goto L
b:return 0
d:aB=int32(*_i8(a,uint32(k)))
P=k
Q=aB
R=O
goto t
s:O=0
goto d
u:w=P+1
U=T
V=S
M:W=10
X=V*W-U
aC=int32(*_i8(a,uint32(w)))
Y=aC-48
if uint32(Y)<uint32(W){w=w+1
U=Y
V=X
goto M
}
x=X
goto v
w:Z=0-x
goto x
}
func Fn14083(m*base.Module,l0 int32)int32{a:=m.M
var k,b,c,l,g,d,n,e,j,o,p,q,r,f,s,t int32
var u,h int32
var i int64
_=q
k=m.G0
b=k-32
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[145]))
if c==0{goto b
}
l= *_i32(a,uint32(c))
if l0==l{e=c
j=28119984
goto e
}
g=c
f:d= *_i32(a,uint32(g)+8)
if d==0{goto b
}
n= *_i32(a,uint32(d))
if l0!=n{g=d
goto f
}
e=d
j=g+8
e:o= *_i32(a,uint32(e)+8)
*_i32(a,uint32(j))=o
p= *_i32(a,uint32(e)+4)
Fn38023(m,e)
a=m.M
q=Fn37923(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
g: *_i32(a,uint32(b)+28)=0
i=0
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
h:f=m.Gophper.Proc_wait(m,p,int32(0),b+28,b)
a=m.M
if f== -27{goto i
}
if f<0{goto a
}
u= *_i32(a,uint32(b)+28)
h=u
d:m.G0=b+32
return h
b: *(*int32)(unsafe.Add(a,_consts[106]))=12
h= -1
goto d
c:return 0
j:h= -1
goto d
a: *(*int32)(unsafe.Add(a,_consts[106]))=0-f
if f== -27{goto g
}
goto j
i:s=Fn14117(m)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if s!=0{goto h
}
goto a
goto a
}
func Fn14222(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,o,e,p,q,r,f,s,t,u,c,g int32
var v,h,w,x,y,z,d,A,B,i int32
_=u
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-80
m.G0=b
*_i32(a,uint32(b)+12)=0
n=Fn14217(m,3,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[146]))
p=Fn37990(m,b+16,28152320)
a=m.M
if p!=0{goto d
}
c=e
e:g=b+12
v= *_i32(a,uint32(g))
if v<=0{goto f
}
d=0
g:A= *_i32(a,uint32(b)+12)
if 0<A{goto b
}
if d!=0{i=d
goto h
}
b:B=Fn37990(m,l0,l1)
a=m.M
i=B
h:m.G0=b+80
return i
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn32794(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=0
*(*uint8)(unsafe.Add(a,_consts[147]))=uint8(r)
f=Fn33809(m,b+16,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))=f
t= *_i32(a,uint32(b)+12)
if!(0<t){u=Fn37985(m,28152320,b+16)
a=m.M
c=f
goto e
}
*(*int32)(unsafe.Add(a,_consts[146]))=0
goto b
f:h= -1
w= *_i32(a,uint32(c))
x= *_i32(a,uint32(w)+148)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c,l0,h,l1,h,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=y
goto g
}
func Fn14250(m*base.Module){a:=m.M
var f,b,c,g,t,h,i,j,k,l,u,n,o,d,e,p int32
var v,q,r,s int32
f= *(*int32)(unsafe.Add(a,_consts[148]))
b= *(*int32)(unsafe.Add(a,_consts[149]))
if 0<b{c=b<<4+f-16
g=b+1
for{t= *_i32(a,uint32(c))
Fn38023(m,t)
a=m.M
h=1
i=g-h
if uint32(h)<uint32(i){c=c-16
g=i
continue
}
break
break
}
}else{}
Fn38023(m,f)
a=m.M
*(*int64)(unsafe.Add(a,_consts[148]))=0
j= *(*int32)(unsafe.Add(a,_consts[150]))
if 0<j{k=j
for{l=k-1
*(*int32)(unsafe.Add(a,_consts[150]))=l
u= *(*int32)(unsafe.Add(a,_consts[151]))
n=u+l*12
o= *_i32(a,uint32(n)+4)
d= *_i32(a,uint32(n)+8)
if 0<d{e=o+d<<4-16
p=d+1
for{v= *_i32(a,uint32(e))
Fn38023(m,v)
a=m.M
q=1
r=p-q
if uint32(q)<uint32(r){e=e-16
p=r
continue
}
break
break
}
}else{}
Fn38023(m,o)
a=m.M
s= *(*int32)(unsafe.Add(a,_consts[150]))
if 0<s{k=s
continue
}
break
break
}
}else{}
return
}
func Fn14272(m*base.Module){a:=m.M
var i,b,c,j,k,l,n,o,d,p,q,r,s,e,t,u int32
var f,v,w,x,y,z,A,g,h,B,C int32
_,_,_,_=k,n,p,r
i= *(*int32)(unsafe.Add(a,_consts[152]))
if i==0{goto b
}
e=2
*(*int32)(unsafe.Add(a,_consts[156]))=e
t= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[158]))=t
u= *(*int32)(unsafe.Add(a,_consts[159]))
f= *_i32(a,uint32(u<<(uint(e)%32))+uint32(_consts[160]))
v=Fn37997(m,f)
a=m.M
Fn14256(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[157]))
Fn14257(m,f,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[148]))
A= *(*int32)(unsafe.Add(a,_consts[149]))
g=4
h=z+A<<(uint(g)%32)
*_i32(a,uint32(h-8))=x
B= *(*int32)(unsafe.Add(a,_consts[157]))
*_i32(a,uint32(h-g))=B
C= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[161]))=C
return
b:b= *(*int32)(unsafe.Add(a,_consts[153]))
c= *(*int32)(unsafe.Add(a,_consts[154]))
if c!=0{goto c
}
d:n=Fn37926(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[162]))
p=Fn37942(m,7,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn37926(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
c:j= *(*int32)(unsafe.Add(a,_consts[155]))
k=Fn37951(m,j,1,c,b)
a=m.M
l=m.ExcPending
if l==0{*(*int32)(unsafe.Add(a,_consts[154]))=0
goto d
}
a:return
}
func Fn14291(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,Z,b,r,s,e,aa,ab,c,t,ac,ad,u,v,F,ae int32
var G,H,I,w,x,af,y,J,i,d,j,z,ag,K,L,A int32
var f,B,g,C,ah,ai,D,N,O,P,k,l,aj,ak,al,Q int32
var am,R,n,an,ao,E,S,ap,o,p,T,U,aq,V,ar,W int32
var X,Y int32
var q int64
_=aa
h=0
Z=int32(*_u8(a,uint32(l1)))
if Z==h{goto d
}
b=l1
r=l2
s=h
e=h
e:aa=8390833
ab=m.G0
c=ab-32
m.G0=c
t=int32(*(*uint8)(unsafe.Add(a,_consts[163])))
if t!=0{goto f
}
g:ad=Fn37989(m,b,base.I32_extend8_s(t))
a=m.M
i=ad
a:m.G0=c+32
d=i-b
j= -104
h:z= *_i32(a,uint32(j)+uint32(_consts[164]))
ag=Fn37997(m,z)
a=m.M
if ag!=d{goto c
}
if d==0{goto i
}
K=int32(*_u8(a,uint32(z)))
if K!=0{goto j
}
P=b
k:k=P
l=0
b:aj=Fn37838(m,l)
a=m.M
ak=int32(*_u8(a,uint32(k)))
al=Fn37838(m,ak)
a=m.M
Q=aj-al
l:if Q!=0{goto c
}
am= *_i32(a,uint32(j)+uint32(_consts[165]))
o=am|r
p=s
T=e
m:U=b+d
aq=int32(*_u8(a,uint32(U)))
V=U+base.B2i32(aq==124)
ar=int32(*_u8(a,uint32(V)))
if ar!=0{b=V
r=o
s=p
e=T
goto e
}
if p!=0{goto n
}
W=o
o:X=W
Y=p
p: *_i32(a,uint32(l0)+4)=X
*_i32(a,uint32(l0))=Y
return
d:X=l2
Y=h
goto p
q:q=0
*_i64(a,uint32(c)+24)=q
*_i64(a,uint32(c)+16)=q
*_i64(a,uint32(c)+8)=q
*_i64(a,uint32(c))=q
u=8390834
v=t
r:F=c+int32(uint32(v)>>3)&28
ae= *_i32(a,uint32(F))
G=1
*_i32(a,uint32(F))=int32(int64(ae)|int64(G<<(uint(v)%32)))
H=int32(*_u8(a,uint32(u)))
if H!=0{u=u+G
v=H
goto r
}
I=int32(*_u8(a,uint32(b)))
if I==0{i=b
goto a
}
w=b
x=I
s:af= *_i32(a,uint32(c+int32(uint32(x)>>3)&28))
if int32(uint32(af)>>(uint(x)%32))&1!=0{i=w
goto a
}
y=w+1
J=int32(*_u8(a,uint32(y)))
if J!=0{w=y
x=J
goto s
}
i=y
goto a
f:ac=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
if ac!=0{goto q
}
goto g
t:n=Fn11469(m,s,d+e+2)
a=m.M
an=m.ExcPending
if an!=0{goto u
}
if e!=0{goto v
}
E=0
w:if d!=0{goto x
}
y:S=E+d
ap=0
*_u8(a,uint32(n+S))=uint8(ap)
o=r
p=n
T=S
goto m
c:R=j+8
if R!=0{j=R
goto h
}
goto t
i:Q=0
goto l
j:L=1
A=z+L
f=b
B=d-L
g=K
z:C=int32(*_u8(a,uint32(f)))
if C==0{k=f
l=g
goto b
}
if B==0{k=f
l=g
goto b
}
if g!=C{goto A
}
B:D=1
N=f+D
O=int32(*_u8(a,uint32(A)))
if O!=0{A=A+D
f=N
B=B-D
g=O
goto z
}
P=N
goto k
A:ah=Fn37838(m,g)
a=m.M
ai=Fn37838(m,C)
a=m.M
if ah!=ai{k=f
l=g
goto b
}
goto B
u:return
v:ao=124
*_u8(a,uint32(n+e))=uint8(ao)
E=e+1
goto w
x:base.MemoryCopy(m,E+n,b,d)
goto y
n:W=o|8388608
goto o
}
func Fn14426(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,f,o,p,q,c,g,r,s,t,u,h,v int32
var w,x,d,i,j,y,e,z,A,B,C int32
_,_=s,A
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-32
m.G0=b
if l1==0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[169]))
if h!=0{goto e
}
x=Fn38025(m,l1,l2)
a=m.M
d=x
f:if d!=0{e=d
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[168]))
if i==0{goto g
}
j=i
h:m.T0[j].(func(*base.Module,int32))(m,9599258)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=0
b:m.G0=b+32
return e
c:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(b)+16)=9599258
z= *(*int32)(unsafe.Add(a,_consts[162]))
A=Fn37939(m,z,9740230,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn37793(m,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:f= *(*int32)(unsafe.Add(a,_consts[167]))
if f!=0{goto i
}
q=Fn38022(m,l2)
a=m.M
c=q
j:if c!=0{e=c
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[168]))
if g!=0{j=g
goto h
}
*_i32(a,uint32(b))=9599258
r= *(*int32)(unsafe.Add(a,_consts[162]))
s=Fn37939(m,r,9740230,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn37793(m,2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:o=m.T0[f].(func(*base.Module,int32)int32)(m,l2)
a=m.M
p=m.ExcPending
if p==0{c=o
goto j
}
a:return 0
e:v=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
goto f
}
func Fn14592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,y,z,c,d,f,g,n,o,h,i,p,q,j,r,s int32
var t,u,v,A,B,b,C,k,D,w,E,F,G,H,e,I int32
var J,K,L,N,x,O int32
l=1
y= *_i32(a,uint32(l0)+uint32(_consts[170]))
if y==0{b=l
goto a
}
z= *_i32(a,uint32(l1)+12)
if z==0{goto h
}
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(l3))
b=base.B2i32(A==B)
a:C= *_i32(a,uint32(l1)+12)
if C!=0{goto c
}
k= *_i32(a,uint32(l2))
if k==0{goto d
}
D= *_i32(a,uint32(l1)+28)
if k==D{goto d
}
w= *_i32(a,uint32(l0)+uint32(_consts[171]))
E= *_i32(a,uint32(w))
F= *_i32(a,uint32(E)+8)
m.T0[F].(func(*base.Module,int32,int32))(m,w,k)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l1)+12)
if H!=0{goto c
}
d:e= *_i32(a,uint32(l3))
if e==0{goto e
}
I= *_i32(a,uint32(l1)+28)
if e==I{goto e
}
J= *_i32(a,uint32(l0)+uint32(_consts[171]))
K=Fn14437(m,J,e)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l2))=K
f:if b!=0{goto g
}
x= *_i32(a,uint32(l0)+uint32(_consts[170]))
if x==0{goto g
}
m.T0[x].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
g:return
h:c= *_i32(a,uint32(l2))
d= *_i32(a,uint32(l3))
if c==d{b=l
goto a
}
f=0
if c==f{b=f
goto a
}
if d==0{b=f
goto a
}
g=int32(*_u8(a,uint32(c)))
n=int32(*_u8(a,uint32(d)))
if g==n{goto i
}
s=g
t=n
j:if base.I32_extend8_s(t)<base.I32_extend8_s(s){goto k
}
u= -1
l:v=u
m:b=base.B2i32(v==0)
goto a
i:o=1
h=c+o
i=d+o
p=g
n:if p==0{goto o
}
q=int32(*_u8(a,uint32(i)))
j=int32(*_u8(a,uint32(h)))
r=1
if j==q{h=h+r
i=i+r
p=j
goto n
}
s=j
t=q
goto j
o:v=0
goto m
k:u=1
goto l
c:N= *_i32(a,uint32(l3))
*_i32(a,uint32(l2))=N
goto f
b:return
e: *_i32(a,uint32(l2))=e
goto f
}
func Fn14644(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,t,i,j,k,d,u,W,X,Y,v,w,x,y,l,z int32
var Z,n,aa,ab,A,B,ac,ad,C,D,E,b,F,o,c,p int32
var e,G,ae,af,ag,H,I,J,K,q,L,ah,r,ai,aj,N int32
var O,ak,al,P,Q,R,S,T,U,s,f,g,V int32
h=0
if l2==h{goto e
}
t= *_i32(a,uint32(l2))
if t==0{f=h
g= -1
goto a
}
i= *_i32(a,uint32(l0)+20)
j=l2+4
k=0
d=t
f:u=int32(*_i8(a,uint32(i)))
W=Fn14713(m,u)
a=m.M
X=int32(*_i8(a,uint32(d)))
Y=Fn14713(m,X)
a=m.M
if W==Y{goto g
}
A=i
B=d
h:ac=int32(*_i8(a,uint32(A)))
ad=int32(*_i8(a,uint32(B)))
if ad<ac{goto i
}
C= -1
j:D=C
k:if D==0{b=k
goto l
}
E= *_i32(a,uint32(j))
if E!=0{j=j+4
k=k+1
d=E
goto f
}
b= -1
l:F= *_i32(a,uint32(l2))
if F==0{goto b
}
o= *_i32(a,uint32(l1)+20)
c=0
p=l2+4
e=F
m:G=int32(*_i8(a,uint32(o)))
ae=Fn14713(m,G)
a=m.M
af=int32(*_i8(a,uint32(e)))
ag=Fn14713(m,af)
a=m.M
if ae==ag{goto n
}
N=o
O=e
o:ak=int32(*_i8(a,uint32(N)))
al=int32(*_i8(a,uint32(O)))
if al<ak{goto p
}
P= -1
q:Q=P
r:if Q!=0{goto s
}
S=0
if c|b<S{U=c
s=base.B2i32(S<=c)
goto c
}
if uint32(b)<uint32(c){goto t
}
T=1
u:return T
d:return V
a:V=f&base.B2i32(g== -1)
goto d
e:f=h
g= -1
goto a
g:v=i
w=d
x=u
v:if x&255==0{goto w
}
y=1
l=v+y
z=int32(*_i8(a,uint32(l)))
Z=Fn14713(m,z)
a=m.M
n=w+y
aa=int32(*_i8(a,uint32(n)))
ab=Fn14713(m,aa)
a=m.M
if Z==ab{v=l
w=n
x=z
goto v
}
A=l
B=n
goto h
w:D=0
goto k
i:C=1
goto j
c:if U!= -1{f=s
g=b
goto a
}
if 0<=b{V= -1
goto d
}
f=s
g=b
goto a
b:U= -1
s=0
goto c
n:H=o
I=e
J=G
x:if J&255==0{goto y
}
K=1
q=H+K
L=int32(*_i8(a,uint32(q)))
ah=Fn14713(m,L)
a=m.M
r=I+K
ai=int32(*_i8(a,uint32(r)))
aj=Fn14713(m,ai)
a=m.M
if ah==aj{H=q
I=r
J=L
goto x
}
N=q
O=r
goto o
y:Q=0
goto r
p:P=1
goto q
s:R= *_i32(a,uint32(p))
if R!=0{c=c+1
p=p+4
e=R
goto m
}
goto b
t:T= -1
goto u
}
func Fn14684(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,c,h,s,i,t,f,u,v,w,j,g,k,e int32
var b,x,y,z,A,B,C,D,E,l,d,n,F,G,H,I int32
var J,K,L,N,o,O int32
var P int64
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
if l1!=0{goto f
}
g:O=m.G0
m.G0=O+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c=l1
h:h= *_i32(a,uint32(c)+12)
if h!=0{goto i
}
j:i= *_i32(a,uint32(c)+28)
if i==0{goto b
}
t= *_i32(a,uint32(i)+20)
if t!=10136{goto b
}
f= *_i32(a,uint32(c)+12)
if f==0{goto b
}
u= *_i32(a,uint32(f)+8)
if u!=0{goto b
}
v= *_i32(a,uint32(f)+60)
if v==0{goto b
}
P= *_i64(a,uint32(f)+12)
*_i64(a,uint32(c)+12)=P
*_i32(a,uint32(f)+12)=0
Fn14716(m,l0,f)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
j= *_i32(a,uint32(c)+12)
if j!=0{goto k
}
l:e=15
b=27832384
m:x= *_i32(a,uint32(b-96))
if x==e{goto n
}
y= *_i32(a,uint32(b+-64))
if y==e{goto o
}
z= *_i32(a,uint32(b-32))
if z==e{goto p
}
A= *_i32(a,uint32(b))
if A==e{l=b
goto d
}
B= *_i32(a,uint32(b+32))
if B==e{goto q
}
C= *_i32(a,uint32(b- -64))
if C==e{goto r
}
D= *_i32(a,uint32(b+96))
if D==e{goto s
}
E= *_i32(a,uint32(b+128))
if E==e{goto t
}
if uint32(b+160)<27837152{b=b+256
goto m
}
d=0
a:n= *_i32(a,uint32(l0)+uint32(_consts[171]))
F= *_i32(a,uint32(c)+32)
G= *_i32(a,uint32(n))
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32))(m,n,F)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
J= *_i32(a,uint32(l0)+uint32(_consts[171]))
K= *_i32(a,uint32(d)+4)
L=Fn14437(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
*_i32(a,uint32(c)+60)=1
*_i32(a,uint32(c)+28)=d
*_i32(a,uint32(c)+32)=L
b:o= *_i32(a,uint32(c)+8)
if o!=0{c=o
goto h
}
goto g
i:Fn14684(m,l0,h)
a=m.M
s=m.ExcPending
if s==0{goto j
}
c:return
k:g=j
u: *_i32(a,uint32(g))=c
k= *_i32(a,uint32(g)+8)
if k!=0{g=k
goto u
}
goto l
d:d=l
goto a
n:l=b-96
goto d
o:d=b+ -64
goto a
p:d=b-32
goto a
q:d=b+32
goto a
r:d=b- -64
goto a
s:d=b+96
goto a
t:d=b+128
goto a
}
func Fn14725(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,j,k,d,b,l,u,v,w,x,e,n,y int32
var z,A,f,B,o,p,q,r,C,D,E,F,s,t int32
g=int32(*_u8(a,uint32(l1)))
if g!=0{goto b
}
c:return
b:h=l1
i=g
d:c= *_i32(a,uint32(l0)+88)
j= *_i32(a,uint32(l0)+92)
if uint32(j+2)<uint32(c){goto a
}
k=j
d=c
e:if d!=0{goto f
}
b=8192
g:if uint32(b)<uint32(c){goto h
}
e=k
i:if uint32(b)<=uint32(e+2){k=e
d=b
goto e
}
n= *_i32(a,uint32(l0)+124)
y= *_i32(a,uint32(l0)+84)
z= *_i32(a,uint32(n))
A= *_i32(a,uint32(z)+4)
f=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,n,y,b)
a=m.M
B=m.ExcPending
if B!=0{goto j
}
if f==0{goto a
}
o= *_i32(a,uint32(l0)+88)
p=b-o
if p!=0{goto k
}
l: *_i32(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+84)=f
a:q= *_i32(a,uint32(l0)+92)
r=1
*_i32(a,uint32(l0)+92)=q+r
C= *_i32(a,uint32(l0)+84)
*_u8(a,uint32(q+C))=uint8(i)
D= *_i32(a,uint32(l0)+84)
E= *_i32(a,uint32(l0)+92)
F=0
*_u8(a,uint32(D+E))=uint8(F)
s=h+r
t=int32(*_u8(a,uint32(s)))
if t!=0{h=s
i=t
goto d
}
goto c
f:b=d<<1
goto g
h:l= *_i32(a,uint32(l0)+124)
u= *_i32(a,uint32(l))
v= *_i32(a,uint32(u)+12)
m.T0[v].(func(*base.Module,int32,int32))(m,l,9832655)
a=m.M
w=m.ExcPending
if w==0{x= *_i32(a,uint32(l0)+92)
e=x
goto i
}
j:return
k:base.MemoryFill(m,f+o,int32(0),p)
goto l
}
func Fn14793(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c int64
var d,e,f,k,g,b,l,h,i,n,j int32
if l2==0{goto b
}
*_i32(a,uint32(l0)+12)=l1
d=4
*_i32(a,uint32(l0)+16)=l1+d
if uint32(d)<=uint32(l2){goto c
}
*_i32(a,uint32(l0)+8)=l1
b=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l0))=b
switch l2-2{case 0:i=b
goto a
case 1:goto d
default:}
e:j=int32(*_u8(a,uint32(l1+l2-1)))
if j==0{goto f
}
*_i32(a,uint32(l0)+4)=base.I32_clz(j)-l2<<3+9
return l2
b: *_i32(a,uint32(l0)+16)=0
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
return-72
c:e=l1+l2
f=e-4
*_i32(a,uint32(l0)+8)=f
k= *_i32(a,uint32(f))
*_i32(a,uint32(l0))=k
g=int32(*_u8(a,uint32(e-1)))
if g==0{*_i32(a,uint32(l0)+4)=0
return-1
}
*_i32(a,uint32(l0)+4)=8-(base.I32_clz(g)^31)
return l2
a:n=int32(*_u8(a,uint32(l1)+1))
*_i32(a,uint32(l0))=n<<8+i
goto e
d:l=int32(*_u8(a,uint32(l1)+2))
h=l<<16|b
*_i32(a,uint32(l0))=h
i=h
goto a
f: *_i32(a,uint32(l0)+4)=0
return-20
}
func Fn15022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,f,j,k,l,n,o,v,g,e,p,h,q,w,r int32
var s,t,i,x,y,z,u,A,B,c int32
_=A
d=m.G0
b=d+ -64
m.G0=b
f= -2
if l1==0{c=f
goto a
}
j=0
if base.B2i32(l2==j)&base.B2i32(l3!=j)!=0{c=f
goto a
}
k= *_i32(a,uint32(l1))
if k!=0{goto c
}
l=1
d:if l==0{c=f
goto a
}
n=0
*_i32(a,uint32(l1))=n
*_i32(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=0
o=Fn14993(m,d+-56,l4)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if o!=0{c=o
goto a
}
g=0
*_i32(a,uint32(b)+24)=g
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=l2
e=l3
p=g
h=k
e:if p==0{goto f
}
q=h
g:w= *_i32(a,uint32(b)+12)
if w==0{goto h
}
if e!=0{goto i
}
r=4
j:s=e
t=r
k:i=Fn14998(m,d+-56,t)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if i==0{goto l
}
z= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=z-l0
if i!=1{goto m
}
u=0
n:A=Fn14995(m,d+-56)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=u
a:m.G0=b- -64
return c
c:l=l0
goto d
b:return 0
f: *_i32(a,uint32(b)+24)=h
q=0
goto g
h: *_i32(a,uint32(b)+12)=e
s=0
t=4
goto k
i:r=0
goto j
l:y= *_i32(a,uint32(b)+24)
e=s
p=y
h=q
goto e
m:u=i
goto n
}
func Fn15035(m*base.Module,l0 int32)int32{a:=m.M
var b,c,i,j,d,k,l,e,n,o,p,q,r,s,f,g int32
var t,h int32
b= *_i32(a,uint32(l0)+32)
c=Fn38022(m,b<<1)
a=m.M
*_i32(a,uint32(l0)+36)=c
if c==0{goto b
}
j= *_i32(a,uint32(l0)+44)
if j!=0{goto c
}
d=Fn38022(m,b)
a=m.M
*_i32(a,uint32(l0)+40)=d
if d==0{goto d
}
*_i32(a,uint32(l0)+152)=0
*_i64(a,uint32(l0)+144)=0
l= *_i32(a,uint32(l0)+80)
e=8
n= *_i32(a,uint32(l0)+84)
o=Fn14994(m,l0+112,l,e,31,e,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto e
}
f=0
*_i32(a,uint32(l0)+112)=f
g= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+28)=g
t= *_i32(a,uint32(l0)+44)
if t==f{goto f
}
g:return 0
b:Fn15027(m,l0,-4,8402340)
a=m.M
i=m.ExcPending
if i==0{return-1
}
a:return 0
c: *_i32(a,uint32(l0)+28)=b
return 0
d:Fn38023(m,c)
a=m.M
Fn15027(m,l0,-4,8402340)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return-1
e:q= *_i32(a,uint32(l0)+40)
Fn38023(m,q)
a=m.M
r= *_i32(a,uint32(l0)+36)
Fn38023(m,r)
a=m.M
Fn15027(m,l0,-4,8402340)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return-1
f: *_i32(a,uint32(l0)+128)=g
h= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+124)=h
*_i32(a,uint32(l0)+4)=h
goto g
}
func Fn15049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,g,h,i,d,j,k,l,n,e,o,p,q,r,s int32
var f,t,u,v int32
b= *_i32(a,uint32(l1)+8)
if l4==0{goto f
}
if l0==b{goto c
}
d= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(b)+4)
k=Fn37990(m,d,j)
a=m.M
if k!=0{goto g
}
c:l= *_i32(a,uint32(l1)+4)
if l2!=l{goto a
}
n= *_i32(a,uint32(l1)+28)
if n!=1{*_i32(a,uint32(l1)+28)=l3
return
}
a:return
b:q= *_i32(a,uint32(l1)+16)
if q!=l2{goto h
}
d:if l3!=1{goto a
}
*_i32(a,uint32(l1)+32)=1
return
g:e= *_i32(a,uint32(l1))
if l0==e{goto b
}
o= *_i32(a,uint32(e)+4)
p=Fn37990(m,d,o)
a=m.M
if p!=0{goto a
}
goto b
f:c= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(b)+4)
if c==g{goto c
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+4)
if c==i{goto b
}
goto a
i: *_i32(a,uint32(l1)+20)=l2
*_i32(a,uint32(l1)+32)=l3
s= *_i32(a,uint32(l1)+40)
f=1
*_i32(a,uint32(l1)+40)=s+f
t= *_i32(a,uint32(l1)+36)
if t!=f{goto e
}
u= *_i32(a,uint32(l1)+24)
if u!=2{goto e
}
v=1
*_u8(a,uint32(l1)+54)=uint8(v)
e: *_i32(a,uint32(l1)+44)=4
goto a
h:r= *_i32(a,uint32(l1)+20)
if l2!=r{goto i
}
goto d
goto d
}
func Fn15191(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,N,O,v,i,j,f,w,x,g,k,y,z,d,l,n int32
var o,A,B,p,e,C,D,E,F,G,H,q,r,P,Q,h int32
var R,I,s,J,K,L,t,u,S,T,U,b int32
_=R
c=0
N= *_i32(a,uint32(l0)+312)
if l1==N{b=c
goto a
}
if l1!=0{goto d
}
K= *_i32(a,uint32(l0)+484)
L= *_i32(a,uint32(K)+20)
if L==2147483647{b=c
goto a
}
t=K
u=L
e:S= *_i32(a,uint32(t)+24)
if u<S{b=c
goto a
}
T= *_i32(a,uint32(t))
U= *_i32(a,uint32(T+u*20))
b=U
a:return b
d:O= *_i32(a,uint32(l0)+296)
v= *_i32(a,uint32(O)+24)
i=base.I32_rotl(v,int32(15))
j=v^15104
f=0
f:w=l1+f
x=int32(*_u8(a,uint32(w)))
if x==0{d=i
l=j
goto b
}
g=(j+x)*9
k=base.I32_rotl(g+i,int32(7))*5
if f== -2{d=k
l=g
goto b
}
y=int32(*_u8(a,uint32(w+1)))
if y==0{d=k
l=g
goto b
}
z=(g+y)*9
i=base.I32_rotl(z+k,int32(7))*5
j=z
f=f+2
goto f
g:p= *_i32(a,uint32(l0)+484)
e= *_i32(a,uint32(p)+4)
if e==0{b=c
goto a
}
C= *_i32(a,uint32(p)+12)
D=(e-1)&B
E=C+D<<3
F= *_i32(a,uint32(E))
if F==0{b=c
goto a
}
G=D
H=F
q=E
h:r= *_i32(a,uint32(q)+4)
if r==2147483647{goto c
}
if H!=B{goto c
}
P= *_i32(a,uint32(l0)+336)
Q= *_i32(a,uint32(P+r<<3))
if Q==l1{t=p
u=r
goto e
}
c:h=G+1
R=base.B2i32(h==e)
if h==e{goto i
}
I=h
j:if h==e{goto k
}
s=q+8
l:J= *_i32(a,uint32(s))
if J!=0{G=I
H=J
q=s
goto h
}
b=c
goto a
m:n=d^l+base.I32_rotl(d,int32(14))
o=n^d+base.I32_rotl(n,int32(26))
A=o^n+base.I32_rotl(o,int32(5))
B=A^o+base.I32_rotl(A,int32(24))| -2147483648
goto g
b:goto m
i:I=0
goto j
k:s=C
goto l
}
func Fn15232(m*base.Module,l0 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,t,c,u int32
var v,w,x,d,y,e,z,A,f int32
if l0!=0{goto e
}
f:return
e:g=int32(*_u8(a,uint32(l0)+361))
if g&2!=0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
h= *_i32(a,uint32(b)+108)
if h!= -554844497{goto a
}
i= *_i32(a,uint32(b)+116)
if i!=0{goto c
}
j= *_i32(a,uint32(b)+120)
if j!=0{goto c
}
k= *_i32(a,uint32(b)+56)
if k!=0{goto a
}
l= *_i32(a,uint32(b)+60)
if l!=0{goto a
}
c: *_i32(a,uint32(l0)+324)=1
a:n= *_i32(a,uint32(l0)+296)
o=Fn15102(m,n,8792038,3)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+312)=o
q= *_i32(a,uint32(l0)+296)
r=Fn15102(m,q,8565601,5)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0)+316)=r
t= *_i32(a,uint32(l0)+296)
c=Fn15102(m,t,8994066,36)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+320)=c
v= *_i32(a,uint32(l0)+312)
if v==0{goto d
}
w= *_i32(a,uint32(l0)+316)
if w==0{goto d
}
if c!=0{goto g
}
d:Fn15273(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
g:d= *_i32(a,uint32(l0)+296)
y= *_i32(a,uint32(l0)+360)
if y&524288!=0{goto h
}
e=100000000
i:if d==0{goto j
}
*_i32(a,uint32(d)+28)=e
j:z= *_i32(a,uint32(l0)+136)
A= *_i32(a,uint32(l0)+104)
if A!=0{goto k
}
f=0
l: *_i32(a,uint32(l0)+136)=z&-5|f
goto f
b:return
h:e=0
goto i
k:f=4
goto l
}
func Fn15787(m*base.Module,l0 int32)int32{a:=m.M
var q,c,g,r,d,i,s,j,t,k,u,v,h,l,n,o int32
var p,b,w,x,e,y,f int32
q=m.G0
c=q-16
m.G0=c
g=Fn15788(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g&-1024!=55296{f=g
goto b
}
d= *_i32(a,uint32(l0)+4)
i=d+1
*_i32(a,uint32(l0)+4)=i
s=int32(*_u8(a,uint32(d)+1))
if s!=92{h=i
goto c
}
j=d+2
*_i32(a,uint32(l0)+4)=j
t=int32(*_u8(a,uint32(d)+2))
if t!=117{h=j
goto c
}
k=Fn15788(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if k&-1024==56320{goto d
}
v= *_i32(a,uint32(l0)+4)
h=v
c:l=1450
*_i32(a,uint32(l0)+12)=l
n= *_i32(a,uint32(l0))
o=8498472
*_i32(a,uint32(c))=o
p= -1
b=0
w=Fn15158(m,b,b,b,b,b,14,l,3,b,o,n,b,h-n,9740734,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<=w{f=p
goto b
}
*_i32(a,uint32(l0)+12)=2
e=0
Fn15147(m,e,e,e,14,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=p
b:m.G0=c+16
return f
a:return 0
d:f=g<<10+k-56613888
goto b
}
func Fn15948(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,e,g,b,t,c,u,h,d,v,i,j,f,k int32
var w,x,l,n,o,p,y int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
if l2!=0{goto e
}
f:o=0
g:p=o
h:y=m.G0
m.G0=y+32
return p
d:base.Wasm_trap_unreachable()
for{}
e:e=l2
i:g= *_i32(a,uint32(e)+4)
if g==0{goto a
}
b=g
j:t= *_i32(a,uint32(b))
if t==1{goto a
}
if l1==b{goto k
}
h= *_i32(a,uint32(b)+48)
if h&65664==128{goto l
}
b:l= *_i32(a,uint32(b)+64)
if l!=0{b=l
goto j
}
a:n= *_i32(a,uint32(e))
if n!=0{e=n
goto i
}
goto f
k:c=0
Fn15919(m,l0,3003,l1,c,8682739,c,c,c)
a=m.M
u=m.ExcPending
if u==0{p=3003
goto h
}
m:return 0
l: *_i32(a,uint32(b)+48)=h|65536
d=b
n:v= *_i32(a,uint32(d))
if v!=4{f=0
goto c
}
i= *_i32(a,uint32(d)+92)
if i!=0{f=i
goto c
}
j= *_i32(a,uint32(d)+64)
if j!=0{d=j
goto n
}
f=0
c:k=Fn15948(m,l0,l1,f)
a=m.M
w=m.ExcPending
if w!=0{goto m
}
x= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=x^65536
if k!=0{o=k
goto g
}
goto b
goto b
}
func Fn16048(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,p,b,q,r,g,s,h,d,j,t,u,v,w,k,x int32
var y,z,l,c,A,n,B,C,e,i,D,E,F,o,G,H int32
f=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=f
Fn15903(m,b+12,l0,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
g=Fn15592(m,r,9814586)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=g
h=0
if l2==h{l=f
goto b
}
d= *_i32(a,uint32(l2)+12)
j= *_i32(a,uint32(l2)+16)
if j==0{goto f
}
t=Fn15578(m,8391101)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn15592(m,t,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=Fn15592(m,v,8390771)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{n=k
goto c
}
y=Fn15592(m,k,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
g:i=0
Fn15894(m,l0,2,l1,h,h,g,e,i,i,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto d
}
E= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[E].(func(*base.Module,int32))(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:o= *_i32(a,uint32(b)+12)
if o!=0{goto h
}
e:m.G0=b+16
return
a:return
c:B=Fn15592(m,n,9542285)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
goto g
b:c=0
Fn15894(m,l0,2,l1,c,c,g,l,c,c,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
f:if d!=0{l=d
goto b
}
n=0
goto c
h:G= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[G].(func(*base.Module,int32))(m,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
goto e
}
func Fn16091(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,o,p,e,q,f,r,s,k,t,g,u,h,v int32
var w,x,y,z,l,n,A,B,C,D,E,F,G,H,I,J int32
var c,d int32
i=0
if l0==i{goto d
}
b=i
e:j= *_i32(a,uint32(l0)+4)
if j==0{goto f
}
o= *_i32(a,uint32(j))
p= *_i32(a,uint32(o))
e=p
g:if e==0{goto h
}
if e==0{goto i
}
q= *_i32(a,uint32(e)+8)
f=q
j:if f==0{goto k
}
r= *_i32(a,uint32(f)+4)
switch r-7{case 0:g=b
goto c
case 1:goto l
case 2,3:goto m
case 4,5:goto n
case 6,7,8:goto o
case 9:goto p
default:}
return b
d:return-1
q:return-1
f:e=0
goto g
h:return b
i:f=0
goto j
k:return b
b:if 0<=c{b=c+d
goto e
}
goto q
p:I=Fn16092(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
d=b
goto b
o:G=Fn16096(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=G
d=b
goto b
n:E=Fn16095(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
d=b
goto b
m:C=Fn16094(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=C
d=b
goto b
c:u= *_i32(a,uint32(l0))
h=Fn15573(m,u,9358281)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+16)
if w!=0{goto r
}
l=h
n=g
s:A= *_i32(a,uint32(l0)+4)
Fn15479(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=l
d=n
goto b
l:s= *_i32(a,uint32(l0))
k=Fn15573(m,s,9165802)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if k<0{goto t
}
g=k+b
goto c
a:return 0
t:return-1
r:if h<0{goto u
}
x= *_i32(a,uint32(l0))
y=Fn15573(m,x,9843598)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=y
n=h+g
goto s
u:return-1
}
func Fn16098(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,s,i,t,u,d,v,e,w,j,x,y,f,z,g int32
var A,k,B,l,C,n,D,o,E,F,p,G,H,q,I,J int32
var r,K,b int32
h=0
c= -1
if l0==h{b=c
goto a
}
if l1==0{b=c
goto a
}
s=int32(*_u8(a,uint32(l1)))
if s==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+4)
if i==0{goto d
}
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(t))
d=u
e:if d==0{b=c
goto a
}
if d==0{goto f
}
v= *_i32(a,uint32(d)+8)
e=v
g:if e==0{b=c
goto a
}
w= *_i32(a,uint32(e)+4)
switch w-1{case 0:n=h
goto c
case 1:goto h
default:b=c
}
a:return b
d:d=0
goto e
f:e=0
goto g
c:D= *_i32(a,uint32(l0))
o=Fn15573(m,D,9718121)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if o<0{b=c
goto a
}
F= *_i32(a,uint32(l0))
p=Fn15573(m,F,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if p<0{b=c
goto a
}
H= *_i32(a,uint32(l0))
q=Fn15573(m,H,9359020)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if q<0{b=c
goto a
}
J= *_i32(a,uint32(l0))
r=Fn15539(m,J,1,l0+28)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if r<0{b=c
goto a
}
*_i32(a,uint32(e)+4)=2
b=n+o+p+q+r
goto a
h:j= *_i32(a,uint32(l0)+4)
if j==0{goto i
}
x= *_i32(a,uint32(j))
y= *_i32(a,uint32(x))
f=y
j:if f==0{b=c
goto a
}
if f==0{goto k
}
z= *_i32(a,uint32(f)+8)
g=z
l:if g==0{b=c
goto a
}
A= *_i32(a,uint32(g)+4)
if A!=2{b=c
goto a
}
k=1
*_i32(a,uint32(g)+4)=k
B= *_i32(a,uint32(l0))
l=Fn15539(m,B,k,l0+28)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l<0{b=c
goto a
}
n=l
goto c
i:f=0
goto j
k:g=0
goto l
b:return 0
}
func Fn16168(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,y,z,i,A,B,C,j,D,k,E,F,af,ag,l,G int32
var H,ah,I,ai,J,b,e,aj,f,ak,K,L,N,O,n,P int32
var Q,R,o,S,T,U,V,g,p,W,q,X,Y,Z,r,aa int32
var ab,s,t,u,ac,ad,v,w,x,ae,al,am,an,c,d,ao int32
h=0
if l0==h{d=h
goto a
}
if l1==0{d=h
goto a
}
if l2!=0{goto c
}
y=int32(*_u8(a,uint32(l1)))
if y!=0{goto e
}
j=5
f:D=int32(*_u8(a,uint32(j)+uint32(_consts[172])))
if D==255{goto c
}
k=j
E=D
g:F=E&255<<3
af= *_i32(a,uint32(F)+uint32(_consts[173]))
ag=Fn37990(m,af,l1)
a=m.M
if ag==0{goto h
}
if k<=62{goto i
}
l=0
j:G=int32(*_u8(a,uint32(l)+uint32(_consts[172])))
if G!=255{k=l
E=G
goto g
}
c:H= *_i32(a,uint32(l0)+112)
if H!=0{goto k
}
l:J=0
b= *_i32(a,uint32(l0)+40)
if b==J{d=J
goto a
}
e=0
aj=m.G0
f=aj-16
m.G0=f
if b==e{c=e
goto b
}
if l1==0{c=e
goto b
}
ak= *_i32(a,uint32(b)+4)
if ak==0{c=e
goto b
}
K= *_i32(a,uint32(b)+16)
L=base.I32_rotl(K,int32(15))
N=K^15104
O=int32(*_u8(a,uint32(l1)))
if O!=0{goto m
}
U=L
V=N
n:g=V*9
p=base.I32_rotl(U+g,int32(7))*5
if l2==0{s=p
t=g
goto d
}
W=int32(*_u8(a,uint32(l2)))
if W==0{s=p
t=g
goto d
}
q=l2+1
X=W
Y=p
Z=g
o:r=(Z+X&255)*9
aa=base.I32_rotl(r+Y,int32(7))*5
ab=int32(*_u8(a,uint32(q)))
if ab!=0{q=q+1
X=ab
Y=aa
Z=r
goto o
}
s=aa
t=r
d:u=0
ac=t*9
ad=5
v=base.I32_rotl(s+ac,int32(7))*ad
w=v^ac+base.I32_rotl(v,int32(14))
x=w^v+base.I32_rotl(w,int32(26))
ae=x^w+base.I32_rotl(x,ad)
al=Fn15170(m,b,l1,l2,u,ae^x+base.I32_rotl(ae,int32(24)),f+12)
a=m.M
am= *_i32(a,uint32(f)+12)
if am==u{c=u
goto b
}
an= *_i32(a,uint32(al)+16)
c=an
b:m.G0=f+16
d=c
a:return d
h:ao= *_i32(a,uint32(F)+uint32(_consts[174]))
return ao
e:z=y
i=l1+1
A=5381
p:B=A*33+z&255
C=int32(*_u8(a,uint32(i)))
if C!=0{z=C
i=i+1
A=B
goto p
}
j=B&63
goto f
i:l=k+1
goto j
k:ah= *_i32(a,uint32(l0)+116)
I=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,ah,l1,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto q
}
if I!=0{d=I
goto a
}
goto l
q:return 0
m:n=l1+1
P=O
Q=L
R=N
r:o=(R+P&255)*9
S=base.I32_rotl(o+Q,int32(7))*5
T=int32(*_u8(a,uint32(n)))
if T!=0{n=n+1
P=T
Q=S
R=o
goto r
}
U=S
V=o
goto n
}
func Fn16203(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,k,e,l,i,n,j,s,b,c,o,p,t,d,q int32
var u,r,f int32
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto a
}
if l1!=0{goto e
}
e= *_i32(a,uint32(g)+4)
l= *_i32(a,uint32(e)+4)
switch l-2{case 0:goto f
default:b=e
c=l
case 16:goto g
}
b:if c==9{goto a
}
o= *_i32(a,uint32(b)+24)
if o!=0{f=o
goto c
}
p= *_i32(a,uint32(b)+20)
if p==0{goto a
}
t= *_i32(a,uint32(g))
d=p
h:if d==t{goto a
}
q= *_i32(a,uint32(d)+24)
if q!=0{goto i
}
d:r= *_i32(a,uint32(d)+20)
if r!=0{d=r
goto h
}
a:f=0
c:return f
e:h= *_i32(a,uint32(l1)+4)
switch h-2{case 0,16:b=l1
c=h
goto b
default:}
k= *_i32(a,uint32(l1)+12)
if k==0{b=l1
c=h
goto b
}
f=k
goto c
f:j= *_i32(a,uint32(e)+20)
if j==0{goto a
}
s= *_i32(a,uint32(j)+4)
b=j
c=s
goto b
g:i= *_i32(a,uint32(e))
if i==0{goto a
}
n= *_i32(a,uint32(i)+4)
if n!=18{b=i
c=n
goto b
}
goto a
i:u= *_i32(a,uint32(d)+4)
if u!=9{f=q
goto c
}
goto d
goto d
}
func Fn16376(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,b,f,l,n,o,g,p,q,r,h,s,t,u,i int32
var d,v,w,x,y,z,A,B,C,D,j,E,F,G,e,H int32
var I,J,K int32
_,_=C,H
c=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=c
f=Fn17197(m,24127332)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{goto d
}
q=Fn17205(m,f,108,3,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<=0{e=c
goto b
}
h=0
s=Fn19140(m,f,b+12,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
e:Fn17914(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=1
b:H=Fn17198(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+12)
Fn20024(m,J)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+16
return e
}
a:return 0
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9121103,867,8810782)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,20,524320,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=c
goto b
c:u= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(u)+40)
if i==0{e=c
goto b
}
d=Fn19983(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{e=c
goto b
}
w=Fn18716(m,l2,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
z=Fn19448(m,l0,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto g
}
C=Fn18714(m,l2,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h:j=0
E=Fn19140(m,f,b+12,j,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
goto e
f:Fn19982(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto h
g:Fn19982(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=c
goto b
}
func Fn17018(m*base.Module,l0 int32,l1 int32)int32{j:=m.M
var k,d,l,f,a,n,o,b,t,p,q,g,h,i,c,r int32
var e,s int32
k=2147483647
if uint32(k)<=uint32(l0){goto c
}
d=l0
d:l= *(*int32)(unsafe.Add(j,uint32(l1)))
f=l&10519
if f==l{goto e
}
a=f|8192
f:if a&1!=0{goto g
}
b=a
h:if b&2!=0{goto i
}
g=b
j:if uint32(l0)<128{goto k
}
h=g&16367
l:if 255<uint32(l0){goto m
}
i=h
n:if 65535<uint32(l0){goto o
}
c=i
p:if c&8192==0{goto q
}
r=c&8191
if 1114111<uint32(l0){e=r
goto a
}
if l0&2095104!=55296{s=c
goto b
}
e=r
a:if e!=0{s=e
goto b
}
return-1
c:d=k
goto d
e:a=f
goto f
g:if uint32(d-48)<10{goto r
}
n=a&10518
s:if l0==32{goto t
}
o=n
u:b=o
goto h
r:n=a
goto s
t:o=a
goto u
i:if uint32(d)<=127{goto v
}
p=0
w:if p!=0{goto x
}
q=b&16381
y:g=q
goto j
v:t=int32(*(*uint16)(unsafe.Add(j,uint32(d<<1)+uint32(_consts[175]))))
p=base.B2i32(2048&t!=0)
goto w
x:q=b
goto y
b: *(*int32)(unsafe.Add(j,uint32(l1)))=s
return 1
k:h=g
goto l
m:i=h&16379
goto n
o:c=i&14335
goto p
q:e=c
goto a
}
func Fn17091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var D,at,h,au,e,av,r,c,aw,s,b,E,F,G,H,i int32
var ax,ay,I,J,g,K,t,az,L,N,O,u,v,aA,w,P int32
var Q,j,k,l,n,aB,R,aC,aD,S,aE,T,d,aF,U,x int32
var V,W,f,X,aG,Y,y,z,Z,A,aa,ab,o,p,ac,ad int32
var aH,aI,aJ,aK,ae,aL,af,ag,ah,ai,aj,ak,al,B,am,an int32
var ao,ap,aq,q,ar,as,C int32
_,_=aw,aI
D=0
at=m.G0
h=at-16
m.G0=h
au= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(h)+12)=au
e=Fn17093(m,l0,D,h+12,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e== -1{C=D
goto b
}
r= *_i32(a,uint32(h)+12)
if l3== -1{goto g
}
c=l3
h:aw=base.B2i32(e== -2)
if e== -2{goto i
}
s=0
j:if e== -2{goto k
}
b=e
l:if l1==0{goto c
}
E=r+3
if int32(1)<<(uint(E)%32)&1572865!=0{goto m
}
F=0
n:if F==0{goto o
}
p:aH= *_i32(a,uint32(l1))
aI=Fn17093(m,l0,aH,h+12,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if e== -2{goto q
}
aL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aL+e
c:af=r+3
if int32(1)<<(uint(af)%32)&1572865!=0{goto r
}
ag=0
s:if ag!=0{C=b
goto b
}
if b<0{goto t
}
ah=1
if 31<=c{goto u
}
B=ah
v:if s==2{goto w
}
am=B+1
if uint32(b)<128{q=am
goto d
}
an=am
ao=b
x:ap=an+1
aq=int32(uint32(ao)>>8)
if aq!=0{an=ap
ao=aq
goto x
}
q=ap
d:if b^2147483647<=q{goto y
}
ar=b+q
z:as=ar
A:C=as
b:m.G0=h+16
return C
a:return 0
g:c=r
goto h
i:s=2
goto j
k:b=0
goto l
m:F=base.B2i32(uint32(E)<=20)
goto n
o:if e== -2{goto B
}
G=0
C:H=l4&192|G
i= *_i32(a,uint32(l1))
if c<=30{goto D
}
ay=H|31
*_u8(a,uint32(i))=uint8(ay)
I= -1
J=c
E:g=I+1
K=int32(uint32(J)>>7)
if K!=0{I=g
J=K
goto E
}
t=g+i
az=c&127
*_u8(a,uint32(t+1))=uint8(az)
if g==0{goto e
}
L=g&3
if L!=0{goto F
}
P=c
Q=g
G:if uint32(g)<4{goto e
}
j=P
k=Q-3
H:l=k+i
n=128
aB=int32(uint32(j)>>14)|n
*_u8(a,uint32(l+2))=uint8(aB)
R=3
aC=int32(uint32(j)>>7)|n
*_u8(a,uint32(l+R))=uint8(aC)
aD=int32(uint32(j)>>21)|n
*_u8(a,uint32(l+1))=uint8(aD)
S=int32(uint32(j)>>28)
aE=S|n
*_u8(a,uint32(l))=uint8(aE)
T=4
if T<k+R{j=S
k=k-T
goto H
}
e:d=t+2
I:if s==2{goto J
}
if 128<=b{goto K
}
*_u8(a,uint32(d))=uint8(b)
*_i32(a,uint32(l1))=d+1
f:goto p
B:G=32
goto C
D:ax=H|c&31
*_u8(a,uint32(i))=uint8(ax)
d=i+1
goto I
F:N=0
O=c
u=N
L:v=int32(uint32(O)>>7)
aA=v|128
*_u8(a,uint32(u+t))=uint8(aA)
w=u-1
if N-L!=w{O=v
u=w
goto L
}
P=v
Q=g+w
goto G
J:aF=128
*_u8(a,uint32(d))=uint8(aF)
*_i32(a,uint32(l1))=d+1
goto f
K:U=0
x=1
V=b
M:W=1
f=U+W
X=int32(uint32(V)>>8)
if X!=0{U=f
x=x+W
V=X
goto M
}
aG=f|128
*_u8(a,uint32(d))=uint8(aG)
if f&3!=0{goto N
}
aa=b
ab=f
O:if 3<=uint32(f-1){goto P
}
Q: *_i32(a,uint32(l1))=f+d+1
goto f
N:Y=0
y=b
z=Y
R: *_u8(a,uint32(z+(f+d)))=uint8(y)
Z=int32(uint32(y)>>8)
A=z-1
if Y-x&3!=A{y=Z
z=A
goto R
}
aa=Z
ab=f+A
goto O
P:o=aa
p=ab-3
S:ac=8
*_i32(a,uint32(p+d))=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(ac)%32))^base.I32_rotr(o,ac)
ad=4
if ad<p+3{o=0
p=p-ad
goto S
}
goto Q
q:aK=0
ae= *_i32(a,uint32(l1))
*_u16(a,uint32(ae))=uint16(aK)
*_i32(a,uint32(l1))=ae+2
goto c
r:ag=base.B2i32(uint32(af)<=20)
goto s
t:as= -1
goto A
u:ai=c
aj=ah
T:ak=aj+1
al=int32(uint32(ai)>>7)
if al!=0{ai=al
aj=ak
goto T
}
B=ak
goto v
w:q=B+3
goto d
y:ar= -1
goto z
}
func Fn17247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,n,g,h,o,c,p,q,d,r,i,j,k,l,s int32
var b int32
e= *_i32(a,uint32(l0))
if e==0{goto d
}
g= *_i32(a,uint32(l0)+4)
if l1==g{b=1
goto a
}
h=0
if uint32(l1)<uint32(g){goto e
}
f:c=Fn18828(m,e,l1,9124117,134)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if c==0{b=h
goto a
}
q= *_i32(a,uint32(l0)+8)
if q!=0{goto g
}
*_i64(a,uint32(l0)+12)=0
c: *_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=c
h:b=1
a:return b
d:f=Fn18826(m,l1,9124117,37)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0))=f
if f==0{goto i
}
*_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+4)=l1
*_i64(a,uint32(l0)+8)=0
goto h
b:return 0
i:return 0
e:o= *_i32(a,uint32(l0)+8)
if o!=0{b=h
goto a
}
goto f
g:d= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+12)
if uint32(d)<uint32(r){goto c
}
i= *_i32(a,uint32(l0)+4)
j=l1-i
k=i-d
if k!=0{goto j
}
k:s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=s+j
goto c
j:l=d+c
base.MemoryCopy(m,l+j,l,k)
goto k
}
func Fn17445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,j,g,e,k,c,l,n,o,h,p,f,q,i,r int32
var s,t,u,v,w int32
if l1==0{goto b
}
b= *_i32(a,uint32(l1))
switch l0-3{case 0:goto e
default:case 7:goto f
case 8,10:goto g
case 9:goto c
}
b:return 1
e:v= *_i32(a,uint32(b)+12)
Fn18829(m,v,9135452,377)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:s= *_i32(a,uint32(l3)+4)
t=Fn17528(m,b,s,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<t{goto b
}
return 0
c:q= *_i32(a,uint32(l3))
i=Fn17527(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l3)+4)=i
if i!=0{goto b
}
return 0
f:d=Fn17525(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{f=0
goto d
}
g= *_i32(a,uint32(d))
if g==0{goto h
}
c=g
i: *_i32(a,uint32(l3+8))=c+8
l= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=l&-49|16
f=1
d:if 0<f{goto c
}
return 0
a:return 0
j:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9125192,35,8781594)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
Fn17930(m,46,524334,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
goto d
h:e=Fn17054(m,4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d))=e
if e==0{goto j
}
c=e
goto i
}
func Fn17462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,k,l,n,c,b,o,p,q,g,r,s,t,u,v,w int32
var h,x,f,y,z,A,B,C,i,j,D,E,d int32
e=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
c=n-16
m.G0=c
if l3==0{d=e
goto a
}
b= *_i32(a,uint32(l3))
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+4)=o
p= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=p
q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+8)=q
g= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(g)+16)
s= *_i32(a,uint32(r)+16)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,11,b,g,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t<=0{d=e
goto a
}
v= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
h=Fn17086(m,v,0,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if h<0{d=e
goto a
}
f=Fn18826(m,h,9130604,217)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(c)+12)=f
if f==0{d=e
goto a
}
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(l1))=f
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(b)+4)
B=Fn17086(m,z,c+12,A)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
i= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(i))
if j==0{d=e
goto a
}
*_i32(a,uint32(l1))=j
D= *_i32(a,uint32(b)+20)
E= *_i32(a,uint32(i))
*_i32(a,uint32(l2))=D+(B-E)
d=1
a:m.G0=c+16
return d
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn17615(m*base.Module,l0 int32){a:=m.M
var b,f,g,h,l,e,n,c,o,p,q,d,i,r,s,t int32
var u,v,w,j,x,y,z,k,A,B,C,D int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto d
}
e:return
d:f=0
*_i32(a,uint32(l0)+20)=f
if l0==f{goto b
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto b
}
h=0
*_i32(a,uint32(l0)+4)=h
*_i32(a,uint32(g)+80)=h
b:l= *_i32(a,uint32(b)+4)
if l!=0{goto f
}
g:B= *_i32(a,uint32(b))
Fn18829(m,B,9127379,47)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,b,9127379,48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
f:e=0
h:n= *_i32(a,uint32(b))
c=n+e*12
o= *_i32(a,uint32(c))
Fn18829(m,o,9127379,39)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(c)+8)
if q!=0{goto i
}
c:y= *_i32(a,uint32(c)+4)
Fn18829(m,y,9127379,44)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=e+1
A= *_i32(a,uint32(b)+4)
if uint32(k)<uint32(A){e=k
goto h
}
goto g
a:return
i:d=4
i=0
j:r= *_i32(a,uint32(c)+4)
s= *_i32(a,uint32(r+d-4))
Fn18829(m,s,9127379,41)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+4)
v= *_i32(a,uint32(u+d))
Fn18829(m,v,9127379,42)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=i+1
x= *_i32(a,uint32(c)+8)
if uint32(j)<uint32(x){d=d+8
i=j
goto j
}
goto c
goto c
}
func Fn17752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,l,d,n,o,p,q,r,e,s,t,f,g int32
var u,v,h,w,x,c,y int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
b=Fn18827(m,56,9128716,74)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto d
}
e:c=0
b:y=m.G0
m.G0=y+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(b)+44)=l0
*_i32(a,uint32(b)+28)=1
if l1!=0{goto f
}
g: *_i32(a,uint32(b)+24)=4
*_i32(a,uint32(b)+4)=1
o= *(*int32)(unsafe.Add(a,_consts[176]))
*_i32(a,uint32(b))=o
p=Fn18786(m,8,b,b+36)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto h
}
r= *_i32(a,uint32(b))
e= *_i32(a,uint32(r)+8)
if e==0{goto i
}
s=m.T0[e].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto j
}
f=786693
g=104
k:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9128716,g,8481554)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,16,f,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l:Fn17726(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
f:d=Fn18840(m,l1,9128716,86)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+48)=d
if d==0{goto l
}
goto g
h:f=524303
g=98
goto k
i:c=b
goto b
j:c=b
goto b
}
func Fn17753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,l,n,o,b,g,p,h,q,r,i,s,t,u,j,v int32
var w,x,c,f,k,y,z,d int32
e=0
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
g=0
*_i32(a,uint32(b)+8)=g
p= *_i32(a,uint32(l3))
h= *_i32(a,uint32(p)+36)
if h==g{goto d
}
if l1<0{goto e
}
w=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+8,b+4,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{d=e
goto b
}
c= *_i32(a,uint32(b)+4)
if uint32(c)<uint32(l1){goto f
}
f=l1
g:k= *_i32(a,uint32(b)+8)
if f!=0{goto h
}
i:Fn18831(m,k,c,9128716,147)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
d=z
b:m.G0=b+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9128716,131,8413640)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,16,152,i,i)
a=m.M
s=m.ExcPending
if s==0{d=e
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9128716,135,8413640)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
Fn17930(m,16,161,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=e
goto b
f: *_i32(a,uint32(b)+12)=c
f=c
goto g
h:base.MemoryCopy(m,l0,k,f)
goto i
}
func Fn17776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,k,c,l,n,o,d,p,q,e,f,r,s,g,t int32
var u,v,w,x,h,y,z,A,B,C,b,D int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0))
l= *_i32(a,uint32(c)+68)
if l==0{goto e
}
q= *_i32(a,uint32(l1))
if q==c{goto f
}
g:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9134136,938,8586172)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,16,101,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=0
b:D=m.G0
m.G0=D+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9134136,934,8586172)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,16,786689,d,d)
a=m.M
p=m.ExcPending
if p==0{b=0
goto b
}
a:return 0
c:u=Fn17777(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto h
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+68)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=B
goto b
f:e= *_i32(a,uint32(l0)+16)
if e==0{goto c
}
f= *_i32(a,uint32(l1)+4)
if f==0{goto c
}
if e==f{goto c
}
goto g
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134136,942,8586172)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,16,106,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=0
goto b
}
func Fn17805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,w,x,b,l,y,c,z,A,B,C,D,f,g,h,i int32
var n,o,p,j,q,k,E,F,r,G,H,I,J,s,K,t int32
var L,d,e,N,O,P,u int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-16
m.G0=b
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=0
l=Fn17704(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+12)=l
c= -1
if l!=0{goto e
}
u=c
f:m.G0=b+16
return u
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:z=Fn17706(m,b+12,b+8,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=0
e=c
goto b
}
B= *_i32(a,uint32(b)+12)
C=Fn17707(m,B,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if l4!=C{d=f
e=c
goto b
}
g=0
if l4==g{k=g
goto c
}
h=l3
i=f
n=l4
g:o=int32(*_u8(a,uint32(h)))
p=int32(*_u8(a,uint32(i)))
if o==p{goto h
}
k=o-p
c:if k!=0{d=f
e=c
goto b
}
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(l5))
r= *_i32(a,uint32(F)+56)
if r!=0{goto i
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9130372,31,8410669)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s=0
Fn17930(m,16,152,s,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
t= -1
j:L= *_i32(a,uint32(b)+4)
d=L
e=t
b:Fn18829(m,d,9127215,437)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+12)
Fn17705(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u=e
goto f
h:j=1
q=n-j
if q!=0{h=h+j
i=i+j
n=q
goto g
}
k=g
goto c
i:G=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,E,l5)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=G
goto j
}
func Fn17871(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,d,b,o,c,p,e,q,r,f,s,g,t,u int32
var v,h,w,x,y,i,z int32
var A,B,C,j int64
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
d=32
m.G0=n-d
b=Fn18827(m,d,9133673,334)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto c
}
d:i=0
e:z=m.G0
m.G0=z+32
return i
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:A= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=A
B= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=B
C= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=C
j= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=j
c=base.I32_wrap_i64(j)
p= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=p+1
e=Fn17883(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{goto f
}
r= *_i32(a,uint32(e)+108)
f=r
g:s= *_i32(a,uint32(c)+24)
g=m.T0[s].(func(*base.Module,int32)int32)(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=g
if g!=0{goto h
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133673,347,8688349)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,60,786691,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17881(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18829(m,b,9133673,355)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
f:f=0
goto g
h:i=b
goto e
}
func Fn18016(m*base.Module,l0 int32)int32{e:=m.M
var c,a,d,b int32
c=0
switch l0-713{case 0:goto c
case 1,4,5,6,7,9,11,12,15:b=c
goto b
case 2:goto d
case 3:goto e
case 8:goto f
case 10:a=24172224
goto a
case 13:goto g
case 14:goto h
case 16:goto i
case 17:goto j
case 18:goto k
case 19:goto l
case 20:goto m
case 21:goto n
default:}
switch l0-409{case 0:goto o
default:b=c
case 6:goto p
}
b:return b
a:d= *(*int32)(unsafe.Add(e,uint32(a)))
b=d
goto b
e:a=24172336
goto a
d:a=24172328
goto a
p:a=24172320
goto a
c:a=24172312
goto a
o:a=24172304
goto a
m:a=24172296
goto a
k:a=24172288
goto a
i:a=24172280
goto a
g:a=24172272
goto a
f:a=24172264
goto a
n:a=24172256
goto a
l:a=24172248
goto a
j:a=24172240
goto a
h:a=24172232
goto a
}
func Fn18048(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,e,h,f,q,i,r,s,t,j,d,u,v,w int32
var x,y,k,z,b,c,A,B,g,C,l,D int32
_=s
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
e=111
h=1268
if l1==0{b=h
c=e
goto b
}
f= *_i32(a,uint32(l1))
if f==0{b=h
c=e
goto b
}
q= *_i32(a,uint32(f)+36)
if q==0{goto e
}
i=190
r= *_i32(a,uint32(f)+88)
if r==0{goto f
}
s=Fn18027(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.MemoryCopy(m,l0,l1,int32(152))
j=0
*_i32(a,uint32(l0)+144)=j
d= *_i32(a,uint32(l1)+148)
if d==j{goto c
}
u= *_i32(a,uint32(d)+20)
if u!=0{goto c
}
v= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=v+1
c:w= *_i32(a,uint32(l1)+144)
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+88)
k=m.T0[y].(func(*base.Module,int32)int32)(m,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+144)=k
if k!=0{l=1
goto g
}
b=1294
c=i
b:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133085,b,8406035)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=0
Fn17930(m,6,c,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=g
g:D=m.G0
m.G0=D+32
return l
d:base.Wasm_trap_unreachable()
for{}
e:b=1273
c=e
goto b
f:b=1278
c=i
goto b
a:return 0
}
func Fn18090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,e,h,x,i,y,n,o,z,p,q,A,f,j,B int32
var k,C,r,s,D,t,u,l,v,E,w,c,F,G,H,I int32
var J,K,L,N,O int32
var d int64
_=K
g=m.G0
b=g+ -64
m.G0=b
*_i32(a,uint32(b)+56)=l3
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
e=l2
h=9328761
d:x=int32(*_i8(a,uint32(e)))
i=Fn18778(m,x)
a=m.M
y=int32(*_i8(a,uint32(h)))
n=Fn18778(m,y)
a=m.M
if i!=n{p=n
goto e
}
o=1
z=int32(*_u8(a,uint32(e)))
if z!=0{e=e+o
h=h+o
goto d
}
p=i
e:if i-p==0{goto f
}
f=l2
j=9323131
g:B=int32(*_i8(a,uint32(f)))
k=Fn18778(m,B)
a=m.M
C=int32(*_i8(a,uint32(j)))
r=Fn18778(m,C)
a=m.M
if k!=r{t=r
goto h
}
s=1
D=int32(*_u8(a,uint32(f)))
if D!=0{f=f+s
j=j+s
goto g
}
t=k
h:if k-t!=0{goto c
}
u= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=u+4
l= *_i32(a,uint32(u))
v=0
if l==v{w=v
goto i
}
E=Fn37997(m,l)
a=m.M
w=E
i: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=w
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8687675
c: *_i32(a,uint32(b)+60)=0
c=Fn18620(m,l0,l2,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c==0{goto b
}
G=Fn18611(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto b
}
I=Fn18629(m,c,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
K=Fn18612(m,c,g+-4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:Fn18622(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+60)
m.G0=b- -64
return O
f:q= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=q+4
A= *_i32(a,uint32(q))
*_i32(a,uint32(b)+52)=A
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=g+ -12
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8541551
goto c
a:return 0
}
func Fn18177(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,b,d,h,i,j,s,t,u,v,k,l,n,w,x int32
var y,o,z,A,f,B,C,D,E,g,F,G,H,p,q,I int32
var r int32
e=0
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+12)=e
d=l0+8
h=c+ -20
i=c+ -16
j=c+ -12
if h!=0{goto c
}
d:if i!=0{goto e
}
f:if j!=0{goto g
}
h:v= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+56)=v
k=c+ -40
l=c+ -52
n=c+ -56
if k!=0{goto i
}
j:if l!=0{goto k
}
l:if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=o
z= *_i32(a,uint32(b)+8)
if z== -1{g=e
goto a
}
A= *_i32(a,uint32(b)+24)
if A==0{g=e
goto a
}
if o<=0{g=e
goto a
}
*_i32(a,uint32(b)+28)=8
*_i32(a,uint32(b)+32)=c+ -48
f=Fn17308(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(b)+36)=f
if f==0{goto o
}
C= *_i32(a,uint32(b)+8)
D=Fn17316(m,f,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{g=c+ -32
goto a
}
p=f
q=0
p:Fn17307(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
r=q
q:m.G0=b- -64
return r
c:s= *_i32(a,uint32(d))
*_i32(a,uint32(h))=s
goto d
e:t= *_i32(a,uint32(d)+4)
*_i32(a,uint32(i))=t
goto f
g:u= *_i32(a,uint32(d)+8)
*_i32(a,uint32(j))=u
goto h
i:w= *_i32(a,uint32(d)+16)
*_i32(a,uint32(k))=w
goto j
k:x= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l))=x
goto l
m:y= *_i32(a,uint32(d)+24)
*_i32(a,uint32(n))=y
goto n
a: *_i32(a,uint32(b)+60)=g
F=Fn17089(m,c+-20,l1,24179272)
a=m.M
G=m.ExcPending
if G==0{H= *_i32(a,uint32(b)+36)
p=H
q=F
goto p
}
b:return 0
o:r=e
goto q
}
func Fn18507(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,h,i,j,c,k,e,l,f,n,o,p,q,r,g,s int32
var b int32
d=Fn18496(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d<=0{b=d
goto b
}
i= *_i32(a,uint32(l2)+4)
if i!=2{b=0
goto b
}
if l0==1{goto e
}
c=Fn18495(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if l0!=7{b=c
goto b
}
if c<=0{b=c
goto b
}
e= *_i32(a,uint32(l2)+24)
l=Fn37990(m,e,8501600)
a=m.M
if l!=0{goto f
}
*_i32(a,uint32(l2)+20)=0
g: *_i32(a,uint32(l2)+24)=0
return c
b:return b
a:return 0
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131175,1134,9112936)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,6,147,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b= -2
goto b
h: *_i64(a,uint32(l2)+20)=4294967294
goto c
f:p=Fn37990(m,e,8873764)
a=m.M
if p!=0{goto h
}
*_i32(a,uint32(l2)+20)=1
goto g
d: *_i32(a,uint32(l2)+20)=0
*_i32(a,uint32(l2)+24)=f
n=Fn18495(m,1,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
i:f=8873764
goto d
e:j= *_i32(a,uint32(l2)+20)
switch j{case 0:f=8501600
goto d
case 1:goto i
default:goto c
}
}
func Fn18587(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
if l0<=1033{goto b
}
switch l0-1034{case 0:goto c
case 1:goto d
default:}
switch l0-1087{case 0:goto e
case 1:goto f
default:}
if l0==1172{goto g
}
a:n=Fn19057(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
return n
i:l= *(*int32)(unsafe.Add(a,_consts[181]))
return l
j:k= *(*int32)(unsafe.Add(a,_consts[178]))
return k
g:j= *(*int32)(unsafe.Add(a,_consts[182]))
return j
d:i= *(*int32)(unsafe.Add(a,_consts[183]))
return i
c:h= *(*int32)(unsafe.Add(a,_consts[184]))
return h
f:g= *(*int32)(unsafe.Add(a,_consts[185]))
return g
e:f= *(*int32)(unsafe.Add(a,_consts[186]))
return f
k:if l0!=408{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[187]))
return e
l:d= *(*int32)(unsafe.Add(a,_consts[180]))
return d
b:if l0<=407{goto m
}
switch l0-912{case 0:goto l
case 1,2,3,4,5,6,7:goto a
case 8:goto i
default:goto k
}
m:if l0==6{goto n
}
if l0==28{goto j
}
if l0!=116{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[179]))
return c
n:b= *(*int32)(unsafe.Add(a,_consts[177]))
return b
h:return 0
}
func Fn18698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,l,b,c,n,d,g,o,h,e,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,i,E,F,G,j int32
var k,H,I int64
f=0
l=m.G0
b=l-80
m.G0=b
*_i32(a,uint32(b)+28)=f
c=Fn18620(m,l0,9323131,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=b+32
g=0
if l2==g{h=g
goto c
}
o=Fn37997(m,l2)
a=m.M
h=o
c: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=h
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8687675
e=b+8
*_i32(a,uint32(e)+16)=0
k=0
*_i64(a,uint32(e)+8)=k
*_i64(a,uint32(e))=k
p= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=p
H= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=H
I= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=I
if c==0{goto b
}
q=Fn18609(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<=0{goto b
}
s=Fn18629(m,c,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto b
}
u=Fn18614(m,c,b+28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{goto b
}
w= *_i32(a,uint32(b)+28)
x=Fn18595(m,w,l3,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==1{goto d
}
b:Fn18622(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+28)
Fn18570(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9131902,122,8413997)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
Fn17930(m,15,786691,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=f
e:m.G0=b+80
return j
a:return 0
d:Fn18622(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+28)
j=G
goto e
}
func Fn18856(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,t,u,k,d,e,f,l,n,o,v,w,p,g,q,r int32
var h,x,y,z,A,i,s,B,j,b int32
c=0
if l1==c{b=c
goto a
}
t= *_i32(a,uint32(l0)+20)
if t==0{b=c
goto a
}
u= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+12)
if uint32(u-k)<uint32(l1){b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{goto b
}
e= *_i32(a,uint32(d))
if uint32(l1)<=uint32(e-k){goto b
}
if uint32(e)<uint32(l1){goto d
}
f=e
e:l=f<<1
if uint32(l)<=256{goto f
}
n=l
g:if f<0{goto h
}
o=n
i:v=Fn17402(m,d,o)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
if v==0{b=c
goto a
}
b:if l2==0{b=1
goto a
}
p= *_i32(a,uint32(l0)+4)
if p==0{goto k
}
h=p
l:x=int32(*_u8(a,uint32(l0)+24))
if x&1!=0{goto m
}
A= *_i32(a,uint32(l0)+8)
i=h+A
n: *_i32(a,uint32(l2))=i
s=1
B=int32(*_u8(a,uint32(l0)+24))
if B&s==0{b=s
goto a
}
j=i-l1
c: *_i32(a,uint32(l2))=j
b=1
a:return b
d:f=l1
goto e
f:n=256
goto g
h:o= -1
goto i
j:return 0
k:g=0
q= *_i32(a,uint32(l0))
if q==g{j=g
goto c
}
r= *_i32(a,uint32(q)+4)
if r==0{j=g
goto c
}
h=r
goto l
m:y= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l0)+8)
i=h+y-z
goto n
}
func Fn18958(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,b,n,c,o,p,q,r,s,t,d,g,u int32
var e,v,w,x,y,f,z,h,A,B,C,D int32
if l0!=0{goto b
}
c:return
b:i=int32(*_u8(a,uint32(l0)+36))
j=i|2
*_u8(a,uint32(l0)+36)=uint8(j)
k= *_i32(a,uint32(l0)+20)
Fn18829(m,k,9131519,295)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:Fn19451(m,b,11660)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g:Fn19451(m,c,11662)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+12)
Fn19031(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+16)
Fn19031(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+28)
if t!=0{goto h
}
i:B= *_i32(a,uint32(l0)+24)
Fn18829(m,B,9131519,305)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,l0,9131519,306)
a=m.M
D=m.ExcPending
if D==0{goto c
}
a:return
d: *_i32(a,uint32(b)+24)=11659
goto e
f: *_i32(a,uint32(c)+24)=11661
goto g
h:d=12
g=0
j:u= *_i32(a,uint32(l0)+24)
e=u+d
v= *_i32(a,uint32(e-12))
Fn18829(m,v,9131519,282)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(e-8))
Fn18829(m,x,9131519,283)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(e))
if f!=0{goto k
}
l:Fn19451(m,f,11658)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h=g+1
A= *_i32(a,uint32(l0)+28)
if uint32(h)<uint32(A){d=d+20
g=h
goto j
}
goto i
k: *_i32(a,uint32(f)+24)=11657
goto l
}
func Fn19072(m*base.Module,l0 int32)int32{a:=m.M
var k,b,l,n,o,d,p,q,c,r,e,s,t,f,u,g int32
var h,v,i,j,w,x int32
if l0!=0{goto c
}
d:return 0
c:k=int32(*_u8(a,uint32(l0)+20))
if k&1==0{goto e
}
b=Fn17015(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto f
}
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=q|13
c= *_i32(a,uint32(l0)+12)
if 0<c{goto g
}
f=c
h: *_i32(a,uint32(b)+12)=f
u= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=u
g= *_i32(a,uint32(l0)+4)
if g!=0{goto i
}
j:i= *_i32(a,uint32(l0))
if i==0{goto k
}
j=Fn18840(m,i,9133958,46)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b))=j
if j==0{goto b
}
return b
e:return l0
a:return 0
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9133958,29,8688420)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,8,524301,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
b:Fn17014(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
g:r= *_i32(a,uint32(l0)+16)
e=Fn18843(m,r,c,9133958,37)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=e
if e==0{goto b
}
t= *_i32(a,uint32(l0)+12)
f=t
goto h
i:h=Fn18840(m,g,9133958,43)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+4)=h
if h==0{goto b
}
goto j
k:return b
}
func Fn19278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,n,o,p,c,q,r,s,g,t,h,u,v,w,x,i int32
var y,d,z,j,A,B,k,C,l,D,E,e,b,F int32
f=0
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
c=Fn19274(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto c
}
if c==27910808{goto c
}
if l2<0{goto f
}
h= *_i32(a,uint32(c)+4)
if h!=0{goto g
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134113,370,8429725)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,36,101,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b= -1
b:F=m.G0
m.G0=F+32
return b
e:base.Wasm_trap_unreachable()
for{}
c:d=Fn18739(m,l0,5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{e=f
goto d
}
j= *_i32(a,uint32(d)+12)
if j!=0{goto h
}
k=Fn19279(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k==0{e=f
goto d
}
l=0
D=Fn19266(m,k,l1,l2,l3,l,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=D
d:b=e
goto b
a:return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9134113,365,8429725)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,36,105,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b= -1
goto b
g:u=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto b
h:A=Fn18979(m,j,1,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
goto b
}
func Fn19282(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,n,o,p,c,q,r,s,g,t,h,u,v,w,x,i int32
var y,d,z,j,A,B,k,C,l,D,E,e,b,F int32
f=0
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
c=Fn19274(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto c
}
if c==27910808{goto c
}
if l2<0{goto f
}
h= *_i32(a,uint32(c)+4)
if h!=0{goto g
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134113,413,8429744)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,36,101,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b= -1
b:F=m.G0
m.G0=F+32
return b
e:base.Wasm_trap_unreachable()
for{}
c:d=Fn18739(m,l0,5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{e=f
goto d
}
j= *_i32(a,uint32(d)+12)
if j!=0{goto h
}
k=Fn19283(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k==0{e=f
goto d
}
l=0
D=Fn19266(m,k,l1,l2,l3,l,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=D
d:b=e
goto b
a:return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9134113,408,8429744)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,36,105,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b= -1
goto b
g:u=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto b
h:A=Fn18979(m,j,0,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
goto b
}
func Fn19298(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,c,j,d,k,l,e,n,o,p,q,f,r int32
var s,t,u,v,w,x int32
g= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+4)
if uint32(g-b)<uint32(l2){goto c
}
d= *_i32(a,uint32(l0))
if d==0{goto d
}
if l2!=0{goto e
}
f:return 1
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9127656,301,9076581)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,36,106,c,c)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9127656,306,9076581)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,36,786691,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
e:o= *_i32(a,uint32(l0)+24)
if uint32(o)<=uint32(b){goto b
}
if b+d!=l1{goto b
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9127656,320,9076581)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,36,786691,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
b:s=Fn19297(m,l0,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto g
}
if l2!=0{goto h
}
i:w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=w+l2
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=x
goto f
g:return 0
h:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,u+v,l1,l2)
goto i
}
func Fn19525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,b,k,l,n,o,p,q,r,s,e,t,u,v,w int32
var f,x,g,y,z,h,A,i,B,C,c int32
d=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=4
k=Fn17237(m,l0,9613464,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<=0{c=d
goto b
}
n= *_i32(a,uint32(l1))
o=Fn17011(m,l0,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{c=d
goto b
}
if l2!=0{goto d
}
e:s= *_i32(a,uint32(l1))
e=Fn19065(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if e==0{goto c
}
u=Fn19074(m,e,b+24,b+28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto c
}
w= *_i32(a,uint32(b)+28)
f=Fn18383(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{goto c
}
g= *_i32(a,uint32(f)+84)
if g==0{goto c
}
y=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,8,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=y
b:m.G0=b+32
return c
a:return 0
d: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=4
q=Fn17237(m,l0,9361630,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<=0{c=d
goto b
}
goto e
c:h=Fn17210(m,l0,9843598,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=base.B2i32(h==1)
if l2==0{c=i
goto b
}
if h!=1{c=i
goto b
}
B=Fn19526(m,l0,l2,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto b
}
func Fn19810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,v,d,k,w,x,l,y,b,n,z,e,o,p,c,f int32
var A,B,C,g,q,i,D,r,E,F,G,s,t,u,H,I int32
var J,K,L,N,O,P,Q,R,j int32
h=0
v=m.G0
d=v-16
m.G0=d
if l1!=0{goto e
}
k=h
f:if k==0{goto g
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
n= *_i32(a,uint32(l1))
if b==0{goto h
}
z= *_i32(a,uint32(b))
e=z
i:if e<=0{goto b
}
o=0
if o<e{goto j
}
p=o
k:c=h
l:f=0
if b==f{g=f
goto c
}
if c<0{g=f
goto c
}
A= *_i32(a,uint32(b))
if A<=c{g=f
goto c
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+c<<2))
g=C
c:q= *_i32(a,uint32(g))
i= *_i32(a,uint32(q)+12)
D= *_i32(a,uint32(n)+12)
r=i-D
if r!=0{goto m
}
if i==0{goto n
}
E= *_i32(a,uint32(q)+16)
F= *_i32(a,uint32(n)+16)
G=Fn37983(m,E,F,i)
a=m.M
s=G
o:t=s
p:if t!=0{goto q
}
if c== -1{goto b
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9120913,126,8635682)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l1))
K=Fn19065(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn19057(m,K)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d))=N
Fn17930(m,11,140,8607885,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=0
d:m.G0=d+16
return j
e:k=l0
goto f
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9120913,122,8635682)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=0
Fn17930(m,11,786690,l,l)
a=m.M
y=m.ExcPending
if y==0{j=h
goto d
}
a:return 0
b:Q=Fn19809(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j=Q
goto d
h:e= -1
goto i
j:p=e
goto k
m:s=r
goto o
n:t=0
goto p
q:u=c+1
if u!=p{c=u
goto l
}
goto b
goto b
}
func Fn19813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,u,d,v,w,l,x,b,i,y,z,e,n,o,c,f int32
var A,B,C,g,p,j,D,q,E,F,G,r,s,t,H,I int32
var J,K,L,N,O,k int32
h=0
u=m.G0
d=u-16
m.G0=d
if l0==h{goto e
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
i=Fn19055(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i!=0{goto f
}
g:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9120913,198,9313398)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn19057(m,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d))=J
Fn17930(m,11,140,8607885,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
k=0
d:m.G0=d+16
return k
e:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9120913,194,9313398)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=0
Fn17930(m,11,786690,l,l)
a=m.M
x=m.ExcPending
if x==0{k=h
goto d
}
a:return 0
b:N=Fn19812(m,l0,l1,l2,l3,l4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=N
goto d
f:if b==0{goto h
}
z= *_i32(a,uint32(b))
e=z
i:if e<=0{goto b
}
n=0
if n<e{goto j
}
o=n
k:c=h
l:f=0
if b==f{g=f
goto c
}
if c<0{g=f
goto c
}
A= *_i32(a,uint32(b))
if A<=c{g=f
goto c
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+c<<2))
g=C
c:p= *_i32(a,uint32(g))
j= *_i32(a,uint32(p)+12)
D= *_i32(a,uint32(i)+12)
q=j-D
if q!=0{goto m
}
if j==0{goto n
}
E= *_i32(a,uint32(p)+16)
F= *_i32(a,uint32(i)+16)
G=Fn37983(m,E,F,j)
a=m.M
r=G
o:s=r
p:if s!=0{goto q
}
if c== -1{goto b
}
goto g
h:e= -1
goto i
j:o=e
goto k
m:r=q
goto o
n:s=0
goto p
q:t=c+1
if t!=o{c=t
goto l
}
goto b
goto b
}
func Fn20035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,b,j int32
var k,l,n,o,p,q,r,s,c,aa,t,u,v,w,x,y int32
var z,A,B,C,d,e,f,D,ab,ac,ad,E,F,ae,G,af int32
var g,H,ag,I,ah,ai,J,K,L,h,aj int32
i=0
N=m.G0
O=m.G4
if N-O<65536{goto f
}
P=m.G0
m.G0=P-32
Q= *(*int32)(unsafe.Add(a,_consts[188]))
R= *(*int32)(unsafe.Add(a,_consts[189]))
S= *(*int32)(unsafe.Add(a,_consts[190]))
T= *(*int32)(unsafe.Add(a,_consts[191]))
U= *(*int32)(unsafe.Add(a,_consts[192]))
V= *(*int32)(unsafe.Add(a,_consts[193]))
W= *(*int32)(unsafe.Add(a,_consts[194]))
X= *(*int32)(unsafe.Add(a,_consts[195]))
Y= *(*int32)(unsafe.Add(a,_consts[196]))
Z= *(*int32)(unsafe.Add(a,_consts[197]))
b=l1
j=Q
k=R
l=S
n=T
o=U
p=V
q=W
r=X
s=Y
c=Z
b:aa= *_i32(a,uint32(b))
switch aa{case 0:goto g
default:d=c
case 40:goto h
case 41:goto i
case 42:goto j
case 43:goto k
case 44:goto l
case 45:goto m
case 46:goto n
case 48:goto o
case 49:goto p
case 50:goto q
}
a:b=b+8
c=d
goto b
f:base.Wasm_trap_unreachable()
for{}
d:aj=m.G0
m.G0=aj+32
return h
g:e=l1
f=i
D=i
e:ab= *_i32(a,uint32(e))
switch ab{case 0:goto r
default:E=f
case 2:goto s
case 4:goto t
}
u:e=e+8
f=E
goto e
n:if c!=0{d=c
goto a
}
C= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[197]))=C
d=C
goto a
m:if s!=0{d=c
goto a
}
B= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[196]))=B
b=b+8
s=B
goto b
l:if r!=0{d=c
goto a
}
A= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[195]))=A
b=b+8
r=A
goto b
q:if q!=0{d=c
goto a
}
z= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[194]))=z
b=b+8
q=z
goto b
o:if p!=0{d=c
goto a
}
y= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[193]))=y
b=b+8
p=y
goto b
p:if o!=0{d=c
goto a
}
x= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[192]))=x
b=b+8
o=x
goto b
k:if n!=0{d=c
goto a
}
w= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[191]))=w
b=b+8
n=w
goto b
j:if l!=0{d=c
goto a
}
v= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[190]))=v
b=b+8
l=v
goto b
i:if k!=0{d=c
goto a
}
u= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[189]))=u
b=b+8
k=u
goto b
h:if j!=0{d=c
goto a
}
t= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[188]))=t
b=b+8
j=t
goto b
r:if f==0{goto v
}
F=Fn22815(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
*_i32(a,uint32(l3))=F
if F!=0{goto w
}
H=0
x:Fn22816(m,H)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
I=0
*_i32(a,uint32(l3))=I
h=I
goto d
t:ad= *_i32(a,uint32(e+4))
E=ad
goto u
s:ac= *_i32(a,uint32(e+4))
e=e+8
D=ac
goto e
v:h=0
goto d
c:return 0
y:ah=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if g!=0{goto z
}
A:J= *_i32(a,uint32(l3))
if J!=0{goto B
}
C:K= *_i32(a,uint32(l3))
if K!=0{goto D
}
E:L= *_i32(a,uint32(l3))
if L!=0{goto F
}
G: *_i32(a,uint32(l2))=24364016
h=1
goto d
w:G=Fn20054(m)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
g= *_i32(a,uint32(l3))
if G!=0{goto y
}
H=g
goto x
z: *_i32(a,uint32(g)+4)=ah
goto A
B: *_i32(a,uint32(J))=l0
goto C
D: *_i32(a,uint32(K)+8)=G
goto E
F: *_i32(a,uint32(L)+12)=D
goto G
}
func Fn20159(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,c,d,e,v,f,g,h,w,i,j,k,x,l,n int32
var y,o,p,z,q,r,A,s,t,B,C int32
u=int32(*_u8(a,uint32(l0)+15))
b=u+l1&255
*_u8(a,uint32(l0)+15)=uint8(b)
c=8
d=int32(uint32(l1)>>(uint(c)%32))
e=int32(uint32(b)>>(uint(c)%32))
if d|e==0{}else{v=int32(*_u8(a,uint32(l0)+14))
f=v+(e+d&255)
*_u8(a,uint32(l0)+14)=uint8(f)
g=int32(uint32(l1)>>16)
h=int32(uint32(f)>>8)
if g|h==0{}else{w=int32(*_u8(a,uint32(l0)+13))
i=w+(h+g&255)
*_u8(a,uint32(l0)+13)=uint8(i)
j=int32(uint32(l1)>>24)
k=int32(uint32(i)>>8)
if j|k==0{}else{x=int32(*_u8(a,uint32(l0)+12))
l=x+(j+k)
*_u8(a,uint32(l0)+12)=uint8(l)
n=int32(uint32(l)>>8)
if n==0{}else{y=int32(*_u8(a,uint32(l0)+11))
o=n+y
*_u8(a,uint32(l0)+11)=uint8(o)
p=int32(uint32(o)>>8)
if p==0{}else{z=int32(*_u8(a,uint32(l0)+10))
q=p+z
*_u8(a,uint32(l0)+10)=uint8(q)
r=int32(uint32(q)>>8)
if r==0{}else{A=int32(*_u8(a,uint32(l0)+9))
s=r+A
*_u8(a,uint32(l0)+9)=uint8(s)
t=int32(uint32(s)>>8)
if t==0{}else{B=int32(*_u8(a,uint32(l0)+8))
C=B+t
*_u8(a,uint32(l0)+8)=uint8(C)
}
}
}
}
}
}
}
return
}
func Fn20218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,g,h,i,j,k,l,n,o,e,p,q,r,s,t,u int32
var f,v,w,x,y,z,A,B,b,c,C int32
d=0
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
*_i64(a,uint32(l0)+788)=0
j=int32(*_u8(a,uint32(l0)+80))
k=j&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(k)
if l3!=0{goto e
}
f:if l1!=0{goto g
}
h:A=Fn20229(m,l0,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
b:c=b
c:C=m.G0
m.G0=C+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(l0)+64)
if l!=l4{goto i
}
j:q=Fn20546(m,l0,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{b=d
goto b
}
*_i32(a,uint32(l0)+776)=1
goto f
i:if!(uint32(l4-16)<=4294967280){*_i32(a,uint32(l0)+64)=l4
goto j
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9134324,120,8499742)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,109,e,e)
a=m.M
p=m.ExcPending
if p==0{c=0
goto c
}
a:return 0
g:s= *_i32(a,uint32(l0)+60)
if s!=l2{goto k
}
w= *_i32(a,uint32(l0)+112)
x= *_i32(a,uint32(w))
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{b=d
goto b
}
goto h
k:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9134324,131,8499742)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,57,105,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
goto c
}
func Fn20300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var u,v,w,x,y,z,A,B,C,D,i,E,F,b,j,c int32
var d,k,l,G,n,H,o,I,J,f,g,h,p,K,L,q int32
var r,N,O,s,P,Q,R,S,T,U,V,t,e,W int32
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
m.G0=w-32
x=int32(*_u8(a,uint32(l0)+80))
y=x&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(y)
if l3!=0{goto g
}
h:if l1==0{goto c
}
B= *_i32(a,uint32(l0)+60)
if B!=l2{goto i
}
if l6==0{goto j
}
k:b=int32(uint32(l2)>>1)
j=l1+b
c=0
if b==c{goto l
}
if b!=1{goto m
}
h=c
p=c
n:K=int32(*_u8(a,uint32(l1+h)))
L=int32(*_u8(a,uint32(j+h)))
q=p|(K^L)
o:r=q
p:if r!=0{goto d
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9122595,60,8671106)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=0
Fn17930(m,57,149,s,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
b:W=m.G0
m.G0=W+32
return e
f:base.Wasm_trap_unreachable()
for{}
e:e=t
goto b
g:z=Fn20546(m,l0,l3,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{t=0
goto e
}
goto h
a:return 0
c:U=Fn20307(m,l0,l5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=U
goto e
i:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9122595,91,8498952)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
Fn17930(m,57,105,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0
goto b
d:Q= *_i32(a,uint32(l0)+112)
R= *_i32(a,uint32(Q))
S=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto c
}
e=0
goto b
j:F= *(*int32)(unsafe.Add(a,_consts[198]))
if F!=0{goto d
}
goto k
l:r=0
goto p
m:d=c
k=c
q:l=l1+d
G=int32(*_u8(a,uint32(l)))
n=j+d
H=int32(*_u8(a,uint32(n)))
o=1
I=int32(*_u8(a,uint32(l+o)))
J=int32(*_u8(a,uint32(n+o)))
f=k|(G^H)|(I^J)
g=d+2
if b&-2!=g{d=g
k=f
goto q
}
if b&1==0{q=f
goto o
}
h=g
p=f
goto n
}
func Fn20476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,j,k,l,d,e,n,o,p,q,f,g,r,s,t,h int32
var u,v,w,x,y,z,A,B,C,b,i,D int32
c=0
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
d=0
*_i32(a,uint32(l0)+72)=d
*_i32(a,uint32(l0)+108)=d
e=int32(*_u8(a,uint32(l0)+80))
n=e&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(n)
if l3!=0{goto e
}
if e&4==0{goto b
}
q= *_i32(a,uint32(l0)+56)
f=2
if uint32(f)<uint32(q-f){goto b
}
g= *_i32(a,uint32(l0)+64)
if g==0{goto b
}
base.MemoryCopy(m,l0+32,l0,g)
b:if l1!=0{goto f
}
g:B=Fn20536(m,l0,l5)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=base.B2i32(B!=0)
c:i=b
h:D=m.G0
m.G0=D+32
return i
d:base.Wasm_trap_unreachable()
for{}
e:o=Fn20546(m,l0,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
b=c
goto c
a:return 0
f:r= *_i32(a,uint32(l0)+60)
if r!=l2{goto i
}
v= *_i32(a,uint32(l0)+112)
w= *_i32(a,uint32(v))
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=c
goto c
}
z=int32(*_u8(a,uint32(l0)+80))
A=z|8
*_u8(a,uint32(l0)+80)=uint8(A)
goto g
i:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9125554,100,8498978)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,57,105,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
goto h
}
func Fn20602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,g,h,i,j,r,b,k,s,t,l,u,v,n,d,e int32
var o,p,q,f int32
c=l7
g=0
if 255<uint32(c){f=g
goto a
}
h=0
if l5!=0{goto e
}
i=h
f:j=l4+i+c+1
r=base.I32_rem_u_s(j,c)
b=j-r
if uint32(l1)<uint32(b){goto g
}
k=h
h:if k!=0{f=g
goto a
}
if l0==0{goto i
}
*_u8(a,uint32(l0)+1)=uint8(c)
v=1
*_u8(a,uint32(l0))=uint8(v)
n=l0+2
if l4!=0{goto j
}
k:d=l4+n
if l5==0{e=d
goto b
}
if l6==0{e=d
goto b
}
if l6!=0{goto l
}
m:e=l6+d
b:o=e-l0
if b==o{goto c
}
p=b-o
if p==0{goto c
}
base.MemoryFill(m,e,int32(0),p)
c:q=1
if l2==0{f=q
goto a
}
*_i32(a,uint32(l2))=b
f=q
a:return f
e:i=l6
goto f
g:k=l1
goto h
i:if l2!=0{*_i32(a,uint32(l2))=b
return 1
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
Fn17929(m,9132071,132,9077054)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
l=0
Fn17930(m,57,786690,l,l)
a=m.M
u=m.ExcPending
if u==0{return 0
}
d:return 0
j:base.MemoryCopy(m,n,l3,l4)
goto k
l:base.MemoryCopy(m,d,l5,l6)
goto m
}
func Fn21386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,b,e,n,f,o,p,c,h,q,i,r,j,s,t,u int32
var v,k,w,x,y,z,A,B,C,g,D,d int32
l=m.G0
b=l-1040
m.G0=b
e=Fn21387(m,l0,l1,l2,l3,l4,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{goto d
}
c=0
*_i32(a,uint32(b)+12)=c
h= *_i32(a,uint32(l5))
if h==c{goto e
}
q= *_i32(a,uint32(h)+4)
i=q
f:r= *_i32(a,uint32(l5)+12)
if r==0{g=c
goto c
}
j=16
s=Fn18942(m,b+j,1024,b+12,0,1,l5+j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto g
}
x= *_i32(a,uint32(l5)+12)
y= *_i32(a,uint32(b)+12)
z=Fn19166(m,-1,x,b+16,y,0,e,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
Fn18832(m,b+16,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=z
c:Fn17071(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=g
b:m.G0=b+1040
return d
a:return 0
d:f=0
switch l3-6{case 0:goto h
default:d=f
goto b
case 10:}
Fn17052(m,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=f
goto b
h:Fn17014(m,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=f
goto b
e:i=0
goto f
g:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9118415,129,9366083)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,57,159,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=c
goto c
}
func Fn21583(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,e,f,d,g,u int32
var v,h,w,i,x,y,z,A,B,C,D,E int32
var F,c int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,48,9135365,108)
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
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+8)
s=Fn20074(m,q,r,b+4,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
e=32
f=b+e
d=l0+e
g= *_i32(a,uint32(d)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
w= *_i32(a,uint32(d))
*_i32(a,uint32(f))=w
i=1
g:if i!=0{F= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=F
x= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+40)=x
return b
}
b:Fn20067(m,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
Fn18829(m,z,9135365,131)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(b)+8)
Fn18831(m,B,C,9135365,133)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
Fn18829(m,b,9135365,143)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
e:u=Fn17989(m,g)
a=m.M
if u!=0{v= *_i32(a,uint32(d)+4)
h=v
goto f
}
i=0
goto g
}
func Fn21592(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,e,f,d,g,u int32
var v,h,w,i,x,y,z,A,B,C,D,E int32
var F,c int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,48,9131056,146)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=j
l= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+24)
o=Fn20074(m,l,n,b+20,b+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+16)
s=Fn20074(m,q,r,b+12,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
e=4
f=b+e
d=l0+e
g= *_i32(a,uint32(d)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
w= *_i32(a,uint32(d))
*_i32(a,uint32(f))=w
i=1
g:if i!=0{F= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=F
x= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+40)=x
return b
}
b:Fn20067(m,b+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+20)
Fn18829(m,z,9131056,156)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+16)
Fn18831(m,B,C,9131056,157)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
Fn18829(m,b,9131056,167)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
e:u=Fn17989(m,g)
a=m.M
if u!=0{v= *_i32(a,uint32(d)+4)
h=v
goto f
}
i=0
goto g
}
func Fn21734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,x,d,p,q,e,f,g,j,y,z,k,c,r,s,l int32
var A,t,h,n,B,o,C,u,v,D,w,E,F,G,b int32
i=0
x=m.G0
d=x-16
m.G0=d
if l0==i{goto d
}
p=1
if l1==0{b=p
goto a
}
q= *_i32(a,uint32(l1))
if q==0{b=p
goto a
}
e=l1
f=0
g=q
j=i
e:y=int32(*_u8(a,uint32(g)))
if y!=111{k=f
c=j
goto c
}
z=Fn37990(m,8730607,g+1)
a=m.M
if z!=0{goto f
}
if f!=0{goto g
}
k=e
c=e
c:r=e+20
s= *_i32(a,uint32(r))
if s!=0{e=r
f=k
g=s
j=c
goto e
}
if c==0{b=1
goto a
}
l=0
A= *_i32(a,uint32(c)+4)
if A!=4{b=l
goto a
}
t= *_i32(a,uint32(c)+8)
if t==0{b=l
goto a
}
h=9288171
n=t
h:B=int32(*_i8(a,uint32(h)))
o=Fn18778(m,B)
a=m.M
C=int32(*_i8(a,uint32(n)))
u=Fn18778(m,C)
a=m.M
if o!=u{w=u
goto i
}
v=1
D=int32(*_u8(a,uint32(h)))
if D!=0{h=h+v
n=n+v
goto h
}
w=o
i:if o-w!=0{b=l
goto a
}
*_i32(a,uint32(l0)+8)=0
b=1
a:m.G0=d+16
return b
d:b=i
goto a
g:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn17929(m,9110747,108,8672806)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(d))=g
Fn17930(m,57,252,9040380,d)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=0
goto a
f:k=f
c=j
goto c
b:return 0
}
func Fn21812(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,d,j,e,k,l,n,f,g,o,h,p,q,r,s int32
var t,u,v,w,c int32
b=0
if l0==b{c=b
goto a
}
i= *_i32(a,uint32(l0)+24)
switch i-2{case 0:goto f
default:e=b
case 2:d=24168144
goto c
case 4:goto g
}
h:if e!=0{goto i
}
j:n= *_i32(a,uint32(l0)+32)
f=n&24576
if f==0{g=24168112
goto d
}
if f!=16384{goto k
}
g=24168128
d:o= *_i32(a,uint32(g)+4)
h=o
l:if h!=0{goto m
}
n:r= *_i32(a,uint32(l0)+20)
if r&2!=0{goto o
}
e:u= *_i32(a,uint32(l0)+32)
v=Fn18888(m,l1,l2,8862317,int32(uint32(u)>>12)&1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=v
a:return c
c:j= *_i32(a,uint32(d)+4)
e=j
goto h
g:d=24168160
goto c
f:d=24168152
goto c
i:k=Fn18889(m,l1,l2,8525067,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{c=b
goto a
}
goto j
b:return 0
k:if f!=8192{h=0
goto l
}
g=24168120
goto d
m:p=Fn18889(m,l1,l2,8810535,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{c=b
goto a
}
goto n
o:s=Fn18888(m,l1,l2,9114262,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{c=b
goto a
}
goto e
goto e
}
func Fn21952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,d,i,e,g,j,h,r,b,k,l,n,o,s,t int32
var u,v,p,w,x,y,z,c int32
f=0
q=m.G0
d=q-16
m.G0=d
if l0==f{goto d
}
if l1==0{goto c
}
i= *_i32(a,uint32(l1))
if i==0{goto c
}
e=l1
g=i
j=f
h=f
e:r=Fn37990(m,8594220,g)
a=m.M
if r!=0{goto f
}
if h!=0{goto g
}
b=e
k=e
h:l=e+20
n= *_i32(a,uint32(l))
if n!=0{e=l
g=n
j=b
h=k
goto e
}
if b==0{goto c
}
o=0
s= *_i32(a,uint32(b)+4)
if s!=4{c=o
goto b
}
t= *_i32(a,uint32(l0)+4)
Fn18829(m,t,9121716,640)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+8)
p=Fn18840(m,v,9121716,641)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+4)=p
if p==0{c=o
goto b
}
c:c=1
b:m.G0=d+16
return c
d:c=0
goto b
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9109683,305,8675713)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d))=g
Fn17930(m,57,252,9040380,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
goto b
f:b=j
k=h
goto h
a:return 0
}
func Fn22537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,b,f,d,g,i,e,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,c int32
h=m.G0
b=h-32
m.G0=b
if l4==0{goto e
}
f=0
if 255<uint32(l3){c=f
goto c
}
d=l1+l3+2
if uint32(d)<uint32(l1){c=f
goto c
}
*_i32(a,uint32(l6))=d
if 1025<=uint32(d){goto f
}
e=l5
g:j=Fn18862(m,b+4,e,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l=Fn18870(m,b+4,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn18870(m,b+4,base.I64_extend_i32_u(l3),1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18872(m,b+4,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s=Fn18872(m,b+4,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u=Fn18868(m,b+4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
c=e
c:m.G0=b+32
return c
e: *_i32(a,uint32(l6))=l1
c=l0
goto c
f:g=Fn18827(m,d,9134450,267)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if g==0{c=f
goto c
}
e=g
goto g
a:return 0
b:if l5!=e{goto h
}
d:Fn18876(m,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=f
goto c
h:Fn18829(m,e,9134450,278)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
goto d
}
func Fn22840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,s,h,c,d,i,t,u,j,v,w,e,k,l,f int32
var n,o,g,x,y,p,z,A,B,q,C,D,E int32
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+12)=s
h=int32(*_i8(a,uint32(l0)+80))
if 0<=h{goto c
}
B= *_i32(a,uint32(l0)+116)
q=1
C= *_i32(a,uint32(l0)+48)
Fn22760(m,l2,l1,l3,B,l0+32,int32(uint32(h)>>(uint(q)%32))&q,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+108)=E
m.G0=b+16
return 1
c:if 268435456<=uint32(l3){goto d
}
n=l1
o=l2
g=l3
e:if g==0{goto b
}
x= *_i32(a,uint32(l0)+116)
y=int32(*_u8(a,uint32(l0)+80))
p=1
z= *_i32(a,uint32(l0)+48)
Fn22760(m,o,n,g<<3,x,l0+32,int32(uint32(y)>>(uint(p)%32))&p,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
d:c=l1
d=l2
i=l3
f:t= *_i32(a,uint32(l0)+116)
u=int32(*_u8(a,uint32(l0)+80))
j=1
v= *_i32(a,uint32(l0)+48)
Fn22760(m,d,c,-2147483648,t,l0+32,int32(uint32(u)>>(uint(j)%32))&j,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=268435456
k=d+e
l=c+e
f=i-e
if 268435455<uint32(f){c=l
d=k
i=f
goto f
}
n=l
o=k
g=f
goto e
a:return 0
}
func Fn22856(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,f,g,e,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_,_=t,v
if l1!=0{goto c
}
d:return
c:b=l2*20
e:c=l1+b
d=int32(*_i8(a,uint32(c-19)))
if d<= -7{goto f
}
g:e=b-20
if e!=0{b=e
goto e
}
h= *_i32(a,uint32(l0)+356)
if uint32(h)<=uint32(l1){goto b
}
i= *_i32(a,uint32(l0)+348)
if uint32(i)<=uint32(l1){goto h
}
k= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(k){goto b
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=l
*_i32(a,uint32(l0)+336)=l1
return
f:f= *_i32(a,uint32(c-4))
Fn23059(m,l0,d,f)
a=m.M
g=m.ExcPending
if g==0{goto g
}
a:return
b:n= *_i32(a,uint32(l0)+528)
if n!=0{goto i
}
p= *(*int32)(unsafe.Add(a,_consts[199]))
if p!=0{goto j
}
k:x= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[x].(func(*base.Module,int32))(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
h:j= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l0)+344)=l1
return
i:Fn22852(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
j:q= *(*int32)(unsafe.Add(a,_consts[201]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=w-1
goto k
}
func Fn22887(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x int32
var c,y,z int64
d=m.G0
b=d-352
m.G0=b
e=int32(*_u8(a,uint32(l0)+18))
if e&128!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g= *(*int32)(unsafe.Add(a,_consts[204]))
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,f,b- -64)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{goto d
}
c= *_i64(a,uint32(b)+80)
if uint64(c)<=1{goto e
}
o= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=o
Fn22847(m,28,8627416,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:m.G0=b+352
return
b:return
d:j= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+48)=j
Fn22847(m,28,8618230,b+48)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
f:q= *_i32(a,uint32(l0)+8)
if q==0{goto a
}
r= *_i32(a,uint32(l0)+32)
s= *(*int32)(unsafe.Add(a,_consts[205]))
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,r,b+208)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto g
}
c:w= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=w
Fn22847(m,28,8625545,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
e:if base.I32_wrap_i64(c)==1{goto f
}
l= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+16)=l
Fn22847(m,28,8625573,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
g:y= *_i64(a,uint32(b)+216)
v= *_i32(a,uint32(l0)+8)
z= *_i64(a,uint32(v)+8)
if y==z{goto a
}
goto c
goto c
}
func Fn23214(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,o,b,p,e,q,f,r,s,d,g,t,u int32
var v,w,x,y,z,A,B,C,c,D int32
var E,h,i int64
_,_=x,z
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n=int32(*_u8(a,uint32(l0)+69))
Fn23008(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
h=int64(*_u32(a,uint32(l0)+44))
*_i64(a,uint32(l0)+56)=h
b=Fn22859(m,h+17)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
e=0
q= *_i32(a,uint32(l0)+56)
f=Fn23065(m,l0,e,q,b,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[199]))
if t!=0{goto g
}
h:B= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=f
b:D=m.G0
m.G0=D+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:E= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+56)=E
c=0
goto b
e:c=7
goto b
f:s= *_i32(a,uint32(l0)+56)
d=b+s
g=0
*_u8(a,uint32(d)+16)=uint8(g)
i=0
*_i64(a,uint32(d)+8)=i
*_i64(a,uint32(d))=i
*_i32(a,uint32(l0)+16)=b
c=g
goto b
g:u= *(*int32)(unsafe.Add(a,_consts[201]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=A-1
goto h
}
func Fn23325(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_,_=t,v
if l1!=0{goto d
}
e:return
d:e= *_i32(a,uint32(l1))
if 0<e{goto f
}
g:if l0==0{goto b
}
h= *_i32(a,uint32(l0)+356)
if uint32(h)<=uint32(l1){goto c
}
i= *_i32(a,uint32(l0)+348)
if uint32(i)<=uint32(l1){goto h
}
k= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(k){goto c
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=l
*_i32(a,uint32(l0)+336)=l1
return
f:b=l1+12
c=0
i:Fn23324(m,l0,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=c+1
g= *_i32(a,uint32(l1))
if d<g{b=b+24
c=d
goto i
}
goto g
a:return
b:p= *(*int32)(unsafe.Add(a,_consts[199]))
if p!=0{goto j
}
k:x= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[x].(func(*base.Module,int32))(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
c:n= *_i32(a,uint32(l0)+528)
if n==0{goto b
}
Fn22852(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
h:j= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l0)+344)=l1
return
j:q= *(*int32)(unsafe.Add(a,_consts[201]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=w-1
goto k
}
func Fn23491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,f,g,h,k,l,n,i,o,d,j,p,q,r,s int32
var e,t,u,v,w int32
b= *_i32(a,uint32(l1)+52)
c=int32(*_u16(a,uint32(l2)+8))
if c==0{goto a
}
if b==0{goto a
}
f= *_i32(a,uint32(b))
if f<c{d=f
goto b
}
g=b+8
h= *_i32(a,uint32(g+c<<4-16))
if h!=0{goto d
}
i=c
e: *_i32(a,uint32(i<<4+g-16))=l3
return
f:t=1
*_u16(a,uint32(l2)+8)=uint16(t)
u= *_i32(a,uint32(l0))
v=Fn23443(m,u,l3)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
*_i32(a,uint32(l1)+52)=v
return
b:j=d+1
*_u16(a,uint32(l2)+8)=uint16(j)
p= *_i32(a,uint32(b)+4)
if p<=d{goto g
}
*_i32(a,uint32(b))=j
e=b+d<<4
*_i32(a,uint32(e+20))=0
*_i64(a,uint32(e+12))=0
*_i32(a,uint32(e+8))=l3
*_i32(a,uint32(l1)+52)=b
return
a:if b==0{goto f
}
o= *_i32(a,uint32(b))
d=o
goto b
d:k= *_i32(a,uint32(l0))
Fn22853(m,k,h)
a=m.M
l=m.ExcPending
if l==0{n=int32(*_u16(a,uint32(l2)+8))
i=n
goto e
}
c:return
g:q= *_i32(a,uint32(l0))
r=Fn23509(m,q,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(l1)+52)=r
return
}
func Fn23718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,p,q,c int64
var f,r,d,l,s,t,u,b,n,g,v,w,o,e,x,y int32
var z,A,h,i,B int32
var j float64
_,_=t,A
k=0
f=0
r=m.G0
d=r-16
m.G0=d
l= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=f
if l1==f{h=f
i=f
goto b
}
s=int32(*_u8(a,uint32(l)+84))
t=Fn23082(m,l,l1,s,67,d+12)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
b= *_i32(a,uint32(d)+12)
if b==0{goto d
}
g=int32(*_u16(a,uint32(b)+16))
if g&36!=0{goto e
}
if g&8!=0{goto f
}
if g&18==0{c=k
goto a
}
v= *_i32(a,uint32(b)+8)
if v==0{c=k
goto a
}
w=m.G0
o=16
e=w-o
m.G0=e
*_i64(a,uint32(e)+8)=0
x= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(b)+12)
z=int32(*_u8(a,uint32(b)+18))
A=Fn23037(m,x,e+8,y,z)
a=m.M
q= *_i64(a,uint32(e)+8)
m.G0=e+o
c=q
a:h=b
i=base.B2i32(0<base.I32_wrap_i64(c))
b:Fn22976(m,h)
a=m.M
B=m.ExcPending
if B==0{m.G0=d+16
return i
}
c:return 0
d:n=0
h=n
i=n
goto b
e:p= *_i64(a,uint32(b))
c=p
goto a
f:j= *_f64(a,uint32(b))
if base.F64_lt(j,float64(-9.223372036854775e+18))!=0{goto g
}
if base.F64_gt(j,float64(9.223372036854775e+18))!=0{goto h
}
c=base.I64_trunc_sat_f64_s(j)
goto a
g:c=int64(-9223372036854775807-1)
goto a
h:c=9223372036854775807
goto a
}
func Fn23733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,b,E,d,F,q,f,r,g,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,s,X,h,Y,Z,i,aa int32
var t,ab,ac,u,ad,ae,j,v,w,af,ag,ah,x,c,ai,e int32
var aj,y,k,z,l,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,A,aA,n,aB,aC,o,aD,B,aE,aF,aG int32
var p,aH,aI,C int32
D=int32(*_u8(a,uint32(l1)+4))
if D&32!=0{goto a
}
b=l2
b:E=int32(*_u8(a,uint32(b)))
d=E
o:switch d-139{case 0:goto p
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto d
case 29:goto q
case 31:goto r
case 33:goto s
case 38:goto f
case 39:goto t
default:}
if d==36{goto u
}
d:V=int32(*_u16(a,uint32(b)+5))
if V&1056!=0{goto v
}
if d==176{goto w
}
x:X=int32(*_u8(a,uint32(b)+1))
h=X
g:i=base.I32_extend8_s(h)
h:if i!=0{goto a
}
aa= *_i32(a,uint32(l0))
t=Fn23080(m,aa,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto i
}
if t!=0{goto y
}
z:u= *_i32(a,uint32(l0)+8)
if 0<u{goto A
}
B:c=l1
c:ai=int32(*_u8(a,uint32(c)))
e=ai
C:switch e-139{case 0:goto D
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto e
case 29:goto E
case 31:goto F
case 33:goto G
case 38:goto j
case 39:goto H
default:}
if e==36{goto I
}
e:ay=int32(*_u16(a,uint32(c)+5))
if ay&1056!=0{goto J
}
if e==176{goto K
}
L:aA=int32(*_u8(a,uint32(c)+1))
n=aA
k:o=base.I32_extend8_s(n)
l:if o<=65{goto M
}
N:aD= *_i32(a,uint32(l0)+8)
B=aD+1
*_i32(a,uint32(l0)+8)=B
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE))
aG= *_i32(a,uint32(l0)+24)
p=Fn23239(m,aF,aG,base.I64_extend_i32_u(B<<3))
a=m.M
aH=m.ExcPending
if aH!=0{goto i
}
*_i32(a,uint32(l0)+24)=p
if p==0{goto O
}
aI= *_i32(a,uint32(l0)+8)
C=p+aI<<3
*_i32(a,uint32(C-4))=l2
*_i32(a,uint32(C-8))=l1
a:return
u:Y= *_i32(a,uint32(b)+8)
Z=Fn23415(m,Y,0)
a=m.M
i=base.I32_extend8_s(Z)
goto h
f:T= *_i32(a,uint32(b)+20)
U= *_i32(a,uint32(T+8))
b=U
goto b
s:S=int32(*_u8(a,uint32(b)+1))
if S!=88{goto d
}
goto f
t:N= *_i32(a,uint32(b)+12)
O= *_i32(a,uint32(N)+20)
P= *_i32(a,uint32(O)+20)
Q=int32(*_i16(a,uint32(b)+32))
R= *_i32(a,uint32(P+Q<<4+8))
b=R
goto b
p:J= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(J)+20)
L= *_i32(a,uint32(K+8))
b=L
goto b
m:r=68
g=int32(*_i16(a,uint32(b)+32))
if g<0{h=r
goto g
}
G=int32(*_i16(a,uint32(f)+34))
if G<=g{h=r
goto g
}
H= *_i32(a,uint32(f)+4)
I=int32(*_u8(a,uint32(H+g*12)+5))
i=base.I32_extend8_s(I)
goto h
r:q= *_i32(a,uint32(b)+44)
if q==0{goto d
}
f=q
goto m
q:F= *_i32(a,uint32(b)+44)
f=F
goto m
v:W= *_i32(a,uint32(b+12))
b=W
goto b
w:s=int32(*_u8(a,uint32(b)+2))
if s!=176{d=s
goto o
}
goto x
i:return
y:ac= *_i32(a,uint32(t)+12)
if ac!=15583{goto a
}
goto z
A:ad= *_i32(a,uint32(l1)+28)
ae= *_i32(a,uint32(l0)+24)
j=ae
v=u
P:w= *_i32(a,uint32(j))
af= *_i32(a,uint32(w)+28)
if ad==af{goto Q
}
R:x=v-1
if x!=0{j=j+8
v=x
goto P
}
goto B
Q:ag=int32(*_u16(a,uint32(w)+32))
ah=int32(*_u16(a,uint32(l1)+32))
if ag==ah{goto a
}
goto R
I:aB= *_i32(a,uint32(c)+8)
aC=Fn23415(m,aB,0)
a=m.M
o=base.I32_extend8_s(aC)
goto l
j:aw= *_i32(a,uint32(c)+20)
ax= *_i32(a,uint32(aw+8))
c=ax
goto c
G:av=int32(*_u8(a,uint32(c)+1))
if av!=88{goto e
}
goto j
H:aq= *_i32(a,uint32(c)+12)
ar= *_i32(a,uint32(aq)+20)
as= *_i32(a,uint32(ar)+20)
at=int32(*_i16(a,uint32(c)+32))
au= *_i32(a,uint32(as+at<<4+8))
c=au
goto c
D:an= *_i32(a,uint32(c)+20)
ao= *_i32(a,uint32(an)+20)
ap= *_i32(a,uint32(ao+8))
c=ap
goto c
n:z=68
l=int32(*_i16(a,uint32(c)+32))
if l<0{n=z
goto k
}
ak=int32(*_i16(a,uint32(k)+34))
if ak<=l{n=z
goto k
}
al= *_i32(a,uint32(k)+4)
am=int32(*_u8(a,uint32(al+l*12)+5))
o=base.I32_extend8_s(am)
goto l
F:y= *_i32(a,uint32(c)+44)
if y==0{goto e
}
k=y
goto n
E:aj= *_i32(a,uint32(c)+44)
k=aj
goto n
J:az= *_i32(a,uint32(c+12))
c=az
goto c
K:A=int32(*_u8(a,uint32(c)+2))
if A!=176{e=A
goto C
}
goto L
M: *_i32(a,uint32(l0)+16)=1
goto N
O: *_i32(a,uint32(l0)+8)=0
return
}
func Fn23771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,o,p,q,r,s,t,u,c,e,f,g,b,v,w,h int32
var i,x,y,j,z,A,B,k,C,l,D,E,F,n,G int32
_=E
d= *_i32(a,uint32(l0)+8)
if d==0{goto d
}
c=d
e:e= *_i32(a,uint32(l0)+120)
if e!=0{goto f
}
f=l0
g:g= *_i32(a,uint32(f)+128)
if g!=0{goto h
}
i:i=Fn23770(m,l0,l1,l2,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0))
*_i32(a,uint32(y)+68)= -1
if i==0{goto b
}
j=i
j:z= *_i32(a,uint32(l1))
if z!=0{goto k
}
k=0
l:C= *_i32(a,uint32(l0)+48)
l=C+1
*_i32(a,uint32(l0)+48)=l
D= *_i32(a,uint32(j)+8)
E=Fn23478(m,c,50,l3,l5,l,D,-4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n= *_i32(a,uint32(c)+108)
if n<=0{goto b
}
G= *_i32(a,uint32(c)+104)
*_u16(a,uint32(G+n*20-18))=uint16(k)
b:return
d:o= *_i32(a,uint32(l0)+120)
if o!=0{goto c
}
p= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(p)+80))
if q&8!=0{goto c
}
r=int32(*_u16(a,uint32(l0)+27))
s=r|128
*_u16(a,uint32(l0)+27)=uint16(s)
c:t=Fn23043(m,l0)
a=m.M
u=m.ExcPending
if u==0{c=t
goto e
}
a:return
f:f=e
goto g
h:b=g
m:v= *_i32(a,uint32(b))
if l1==v{goto n
}
o:h= *_i32(a,uint32(b)+4)
if h!=0{b=h
goto m
}
goto i
n:w= *_i32(a,uint32(b)+12)
if w==l4{j=b
goto j
}
goto o
k:A= *_i32(a,uint32(l0))
B=int32(*_u8(a,uint32(A)+33))
k=base.B2i32(B&32==0)
goto l
}
func Fn23818(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,o,p,b,j,e,q int64
var c,f,r,s,k,d,t,u,v,w,l,x,y,z,g,A int32
var B,n,C,D int32
var h float64
_,_=w,y
i=0
c= *_i32(a,uint32(l2))
f=int32(*_u16(a,uint32(c)+16))
if f&36!=0{goto c
}
if f&8!=0{goto d
}
if f&18==0{b=i
goto a
}
r= *_i32(a,uint32(c)+8)
if r==0{b=i
goto a
}
s=m.G0
k=16
d=s-k
m.G0=d
*_i64(a,uint32(d)+8)=0
t= *_i32(a,uint32(c)+8)
u= *_i32(a,uint32(c)+12)
v=int32(*_u8(a,uint32(c)+18))
w=Fn23037(m,t,d+8,u,v)
a=m.M
p= *_i64(a,uint32(d)+8)
m.G0=d+k
b=p
a:j=1
if b<=j{goto e
}
e=b
f:l= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l)+20)
q=int64(*_i32(a,uint32(x)+120))
if q<e{goto g
}
g=Fn22859(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if g==0{goto h
}
n=base.I32_wrap_i64(e)
Fn22879(m,n,g)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn22991(m,l0,g,n,0,15565)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return
c:o= *_i64(a,uint32(c))
b=o
goto a
d:h= *_f64(a,uint32(c))
if base.F64_lt(h,float64(-9.223372036854775e+18))!=0{goto i
}
if base.F64_gt(h,float64(9.223372036854775e+18))!=0{goto j
}
b=base.I64_trunc_sat_f64_s(h)
goto a
i:b=int64(-9223372036854775807-1)
goto a
j:b=9223372036854775807
goto a
e:e=j
goto f
g: *_i32(a,uint32(l0)+20)=18
y=Fn22917(m,l,8861223,-1,1,0)
a=m.M
z=m.ExcPending
if z==0{return
}
b:return
h:Fn22993(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return
}
func Fn23910(m*base.Module,l0 int32)int32{a:=m.M
var k,b,l,n,o,f,p,g,q,r,h,i,c,s,j,t int32
var u,v,d,w,x,y,z,A,B,C,D,E,F,e int32
_,_,_=u,A,C
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l)+104)
o= *_i32(a,uint32(l0)+16)
f=n+o*20
p=int32(*_u8(a,uint32(f)))
if p!=67{goto c
}
g=int32(*_u16(a,uint32(f)+2))
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+32)
*_i32(a,uint32(b))=r
if g&8!=0{goto d
}
h=8428721
e:if g&4!=0{goto f
}
i=h
g: *_i32(a,uint32(b)+4)=i
c=Fn22877(m,8616067,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=1
*_i32(a,uint32(l0)+20)=j
t= *_i32(a,uint32(l0))
u=Fn22917(m,t,c,-1,j,-1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
if c==d{e=d
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[199]))
if w!=0{goto h
}
i:E= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[E].(func(*base.Module,int32))(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=d
b:m.G0=b+16
return e
c:e=1
goto b
d:h=8746581
goto e
f:i=8481018
goto g
a:return 0
h:x= *(*int32)(unsafe.Add(a,_consts[201]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=D-1
goto i
}
func Fn23957(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,o,p,h,i,j,k,d,q,f,b,r,s,t,g int32
var l,n,u,v,w,x int32
e= *_i32(a,uint32(l0)+36)
if uint32(l1)<=uint32(e){goto b
}
c:return
b:c= *_i32(a,uint32(l0)+52)
if uint32(e-l1)<uint32(c){goto d
}
h=1
i=int32(uint32(c)>>(uint(h)%32))
j=i
k=i-h
e:d=j
f:q= *_i32(a,uint32(l0)+56)
f=q+d<<2
a:b= *_i32(a,uint32(f))
if b!=0{goto g
}
if d!=k{goto h
}
*_i32(a,uint32(l0)+36)=l1-1
goto c
d:o=base.I32_rem_u_s(l1,c)
p=base.I32_rem_u_s(e,c)
j=o
k=p
goto e
g:r= *_i32(a,uint32(b)+8)
if!(uint32(l1)<=uint32(r)){f=b+16
goto a
}
s= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f))=s
t= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=t-1
g= *_i32(a,uint32(b)+24)
if g!=0{goto i
}
j:Fn23955(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto k
}
goto a
i:l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l)+24)=g
*_i32(a,uint32(g)+28)=l
*_i32(a,uint32(b)+24)=0
n= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=u-1
goto j
k:return
h:w= *_i32(a,uint32(l0)+52)
x=base.I32_rem_u_s(d+1,w)
d=x
goto f
}
func Fn23959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,d,f,o,p,g,q,h,r,s,i,t,u,e,b,v int32
var j,k,w,c int32
var l int64
n=m.G0
d=n-16
m.G0=d
f= *_i32(a,uint32(l0)+24)
o=Fn23093(m,f,l1,-1,1,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
d:s=Fn37997(m,l1)
a=m.M
i=7
t=Fn22857(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{c=i
goto b
}
e=s+1
l=base.I64_extend_i32_u(e)+24
b=Fn22859(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{c=i
goto b
}
j=base.I32_wrap_i64(l)
if j!=0{goto e
}
f:k=b+24
*_i32(a,uint32(b)+4)=k
if e!=0{goto g
}
h: *_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b))=l0
w= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(b)+20)=w
c=0
b:m.G0=d+16
return c
a:return 0
c: *_i32(a,uint32(d))=l1
g=Fn22877(m,8635152,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g==0{goto i
}
h=Fn23092(m,f,l1,-1,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h!=0{c=h
goto b
}
goto d
i:c=7
goto b
e:base.MemoryFill(m,b,int32(0),j)
goto f
g:base.MemoryCopy(m,k,l1,e)
goto h
}
func Fn24106(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,e,f,g,l,c,d,h,n,o,p,i,q int32
var b int64
j= *_i32(a,uint32(l0))
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(k))
f= *_i32(a,uint32(e)+68)
if f==1{goto d
}
g= *_i32(a,uint32(l1)+44)
if g==0{goto e
}
l= *_i32(a,uint32(g))
if l==0{goto f
}
if f==0{goto g
}
c= *_i32(a,uint32(e)+16)
if c<=100{goto h
}
*_i32(a,uint32(l1)+48)=15719
a:return
d: *_i32(a,uint32(l1)+48)=15714
return
e: *_i32(a,uint32(l1)+48)=15715
return
f: *_i32(a,uint32(l1)+48)=15716
return
g: *_i32(a,uint32(l1)+48)=15717
return
h: *_i32(a,uint32(l1)+48)=15718
d= *_i32(a,uint32(l1)+40)
if uint32(c)<=uint32(d){goto a
}
if d!=0{goto i
}
h=64
j:b=base.I64_extend_i32_s(h)
k:if uint64(b)<uint64(base.I64_extend_i32_u(c)){b=b<<1
goto k
}
n= *_i32(a,uint32(l1)+32)
o=Fn22857(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=0{goto c
}
i=Fn22861(m,n,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if i==0{goto c
}
*_i32(a,uint32(l1)+32)=i
*_u32(a,uint32(l1)+40)=uint32(b)
return
i:h=d
goto j
c: *_i32(a,uint32(l0))=7
return
b:return
}
func Fn24203(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,c,b,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_,_,_,_=l,o,t,z,B
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
Fn24204(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=l0+56
b= *_i32(a,uint32(l0)+56)
if b!=0{goto c
}
d: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
s= *_i32(a,uint32(l0)+4)
t=Fn22907(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[199]))
if v!=0{goto e
}
f:D= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=m.G0
m.G0=F+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *(*int32)(unsafe.Add(a,_consts[199]))
if h!=0{goto g
}
h:q= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
g:i= *(*int32)(unsafe.Add(a,_consts[201]))
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=28166848
n= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=n-j
o=28166884
p= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=p-1
goto h
e:w= *(*int32)(unsafe.Add(a,_consts[201]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[202]))
*(*int32)(unsafe.Add(a,_consts[202]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=C-1
goto f
}
func Fn24247(m*base.Module,l0 int32)int32{a:=m.M
var h,b,e,i,l,n,c,f,j,o,p,d,g,k,q,r int32
h=0
if l0==h{goto c
}
b=h
d:e=int32(*_u8(a,uint32(l0+b)))
i=int32(*_u8(a,uint32(b)+uint32(_consts[206])))
if e==i{goto e
}
l=int32(*_u8(a,uint32(e)+uint32(_consts[207])))
n=int32(*_u8(a,uint32(i)+uint32(_consts[207])))
if l==n{goto b
}
c=0
f:f=int32(*_u8(a,uint32(l0+c)))
j=int32(*_u8(a,uint32(c)+uint32(_consts[208])))
if f!=j{goto g
}
if f==0{goto a
}
h:c=c+1
goto f
c:return 0
b:b=b+1
goto d
a:return 1
e:if e==0{goto a
}
goto b
i:d=0
j:g=int32(*_u8(a,uint32(l0+d)))
k=int32(*_u8(a,uint32(d)+uint32(_consts[209])))
if g!=k{goto k
}
if g==0{goto a
}
l:d=d+1
goto j
g:o=int32(*_u8(a,uint32(f)+uint32(_consts[207])))
p=int32(*_u8(a,uint32(j)+uint32(_consts[207])))
if o==p{goto h
}
goto i
k:q=int32(*_u8(a,uint32(g)+uint32(_consts[207])))
r=int32(*_u8(a,uint32(k)+uint32(_consts[207])))
if q==r{goto l
}
return 0
}
func Fn24678(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,b,c,n,e,f,d,o,p,g,q,r,s int32
var h int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l0==0{goto c
}
l= *_i32(a,uint32(l0)+12)
if l==0{goto c
}
e:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(b))
if c==0{goto a
}
n= *_i32(a,uint32(c))
if n==b{goto f
}
f= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(b)+8)
if d!=0{goto g
}
h:if f==0{goto i
}
*_i32(a,uint32(f)+8)=d
b:o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=o-1
h=0
*_i64(a,uint32(b)+8)=h
p= *_i32(a,uint32(b)+4)
*_i64(a,uint32(b))=h
g= *_i32(a,uint32(c)+8)
if g==0{goto a
}
m.T0[g].(func(*base.Module,int32,int32))(m,0,p)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
a:r= *_i32(a,uint32(l0)+12)
if r!=0{goto e
}
c:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
f:e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=e
if e!=0{*_i32(a,uint32(e)+8)=0
goto b
}
*_i32(a,uint32(c)+4)=0
goto b
g: *_i32(a,uint32(d)+12)=f
goto h
i: *_i32(a,uint32(c)+4)=d
goto b
j:return
}
func Fn24679(m*base.Module,l0 int32){a:=m.M
var d,g,h,b,i,j,k,e,l,n,o,p,q,r,s,t int32
var u,v,w,x int32
var c,f int64
if l0!=0{goto c
}
d:return
c:d= *_i32(a,uint32(l0)+28)
if d!=0{goto e
}
f:c=0
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c
b=0
*_i32(a,uint32(l0)+100)=b
*_i64(a,uint32(l0)+92)=c
*_i64(a,uint32(l0)+64)=c
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+360)=1
*_i32(a,uint32(l0)+72)=b
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=i& -5
*_i32(a,uint32(l0)+32)=l0
j= *_i32(a,uint32(l0)+40)
Fn25070(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=l0+72
l=int32(*_u8(a,uint32(l0)+12))
if l&1!=0{goto g
}
b:p= *_i32(a,uint32(l0)+48)
q= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
s= *_i32(a,uint32(l0)+56)
t= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
v= *_i32(a,uint32(l0)+52)
w= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.MemoryFill(m,l0,int32(0),int32(368))
f=0
*_i64(a,uint32(e))=f
*_i32(a,uint32(l0)+360)=1
*_i64(a,uint32(e)+8)=f
goto d
e:g= *_i32(a,uint32(l0)+32)
m.T0[d].(func(*base.Module,int32))(m,g)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return
g:n= *_i32(a,uint32(l0)+44)
Fn25070(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn24801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,ar,d,as,A,e,f,B,at,au,av,C,D,E,F,aw int32
var g,ax,ay,az,G,h,i,H,aA,aB,aC,I,J,K,L,aD int32
var j,aE,aF,N,k,l,O,aG,aH,aI,P,Q,R,S,aJ,n int32
var aK,aL,T,o,p,U,aM,aN,aO,V,W,X,Y,aP,q,aQ int32
var aR,Z,r,s,aa,aS,aT,aU,ab,ac,ad,ae,aV,t,aW,af int32
var u,v,ag,aX,aY,aZ,ah,ai,aj,ak,a0,w,a1,a2,al,x int32
var y,am,a3,a4,a5,an,ao,ap,aq,a6,z,a7,a8,a9,c int32
b=0
ar=m.G0
d=ar-16
m.G0=d
if l1==b{c=b
goto a
}
as=8559508
if l1==0{goto i
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[211])))
if A!=0{goto j
}
F=l1
k:aw=int32(*_u8(a,uint32(F)))
g=base.B2i32(aw==0)
b:if g!=0{goto l
}
az=8835363
if l1==0{goto m
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[212])))
if G!=0{goto n
}
L=l1
o:aD=int32(*_u8(a,uint32(L)))
j=base.B2i32(aD==0)
c:if j!=0{goto p
}
aF=9384650
if l1==0{goto q
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[213])))
if N!=0{goto r
}
S=l1
s:aJ=int32(*_u8(a,uint32(S)))
n=base.B2i32(aJ==0)
d:if n!=0{goto t
}
aL=9154850
if l1==0{goto u
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[214])))
if T!=0{goto v
}
Y=l1
w:aP=int32(*_u8(a,uint32(Y)))
q=base.B2i32(aP==0)
e:if q!=0{goto x
}
aR=9389171
if l1==0{goto y
}
Z=int32(*(*uint8)(unsafe.Add(a,_consts[215])))
if Z!=0{goto z
}
ae=l1
A:aV=int32(*_u8(a,uint32(ae)))
t=base.B2i32(aV==0)
f:if t==0{goto B
}
C:a1=4
*_u8(a,uint32(l2))=uint8(a1)
c=b
a:m.G0=d+16
return c
i:g=base.B2i32(as|l1==0)
goto b
j:e=8559509
f=l1
B=A
D:at=int32(*_u8(a,uint32(B)+uint32(_consts[216])))
au=int32(*_u8(a,uint32(f)))
av=int32(*_u8(a,uint32(au)+uint32(_consts[216])))
if at!=av{goto E
}
C=1
D=f+C
E=int32(*_u8(a,uint32(e)))
if E!=0{e=e+C
f=D
B=E
goto D
}
F=D
goto k
E:g=0
goto b
l:ax=int32(*_u8(a,uint32(l2)))
switch ax-3{case 0,5:c=b
goto a
default:}
ay=2
*_u8(a,uint32(l2))=uint8(ay)
c=b
goto a
m:j=base.B2i32(az|l1==0)
goto c
n:h=8835364
i=l1
H=G
F:aA=int32(*_u8(a,uint32(H)+uint32(_consts[216])))
aB=int32(*_u8(a,uint32(i)))
aC=int32(*_u8(a,uint32(aB)+uint32(_consts[216])))
if aA!=aC{goto G
}
I=1
J=i+I
K=int32(*_u8(a,uint32(h)))
if K!=0{h=h+I
i=J
H=K
goto F
}
L=J
goto o
G:j=0
goto c
p:aE=7
*_u8(a,uint32(l2))=uint8(aE)
c=b
goto a
q:n=base.B2i32(aF|l1==0)
goto d
r:k=9384651
l=l1
O=N
H:aG=int32(*_u8(a,uint32(O)+uint32(_consts[216])))
aH=int32(*_u8(a,uint32(l)))
aI=int32(*_u8(a,uint32(aH)+uint32(_consts[216])))
if aG!=aI{goto I
}
P=1
Q=l+P
R=int32(*_u8(a,uint32(k)))
if R!=0{k=k+P
l=Q
O=R
goto H
}
S=Q
goto s
I:n=0
goto d
t:aK=5
*_u8(a,uint32(l2))=uint8(aK)
c=b
goto a
u:q=base.B2i32(aL|l1==0)
goto e
v:o=9154851
p=l1
U=T
J:aM=int32(*_u8(a,uint32(U)+uint32(_consts[216])))
aN=int32(*_u8(a,uint32(p)))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[216])))
if aM!=aO{goto K
}
V=1
W=p+V
X=int32(*_u8(a,uint32(o)))
if X!=0{o=o+V
p=W
U=X
goto J
}
Y=W
goto w
K:q=0
goto e
x:aQ=6
*_u8(a,uint32(l2))=uint8(aQ)
c=b
goto a
L:a2=8688729
if l1==0{goto M
}
al=int32(*(*uint8)(unsafe.Add(a,_consts[217])))
if al!=0{goto N
}
aq=l1
O:a6=int32(*_u8(a,uint32(aq)))
z=base.B2i32(a6==0)
g:if z!=0{goto P
}
*_i32(a,uint32(d))=l3
Fn24486(m,l0,9565146,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto Q
}
c=7
goto a
y:t=base.B2i32(aR|l1==0)
goto f
z:r=9389172
s=l1
aa=Z
R:aS=int32(*_u8(a,uint32(aa)+uint32(_consts[216])))
aT=int32(*_u8(a,uint32(s)))
aU=int32(*_u8(a,uint32(aT)+uint32(_consts[216])))
if aS!=aU{goto S
}
ab=1
ac=s+ab
ad=int32(*_u8(a,uint32(r)))
if ad!=0{r=r+ab
s=ac
aa=ad
goto R
}
ae=ac
goto A
S:t=0
goto f
B:aW=8572875
if l1==0{goto T
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[218])))
if af!=0{goto U
}
ak=l1
V:a0=int32(*_u8(a,uint32(ak)))
w=base.B2i32(a0==0)
h:if w==0{goto L
}
goto C
T:w=base.B2i32(aW|l1==0)
goto h
U:u=8572876
v=l1
ag=af
W:aX=int32(*_u8(a,uint32(ag)+uint32(_consts[216])))
aY=int32(*_u8(a,uint32(v)))
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[216])))
if aX!=aZ{goto X
}
ah=1
ai=v+ah
aj=int32(*_u8(a,uint32(u)))
if aj!=0{u=u+ah
v=ai
ag=aj
goto W
}
ak=ai
goto V
X:w=0
goto h
M:z=base.B2i32(a2|l1==0)
goto g
N:x=8688730
y=l1
am=al
Y:a3=int32(*_u8(a,uint32(am)+uint32(_consts[216])))
a4=int32(*_u8(a,uint32(y)))
a5=int32(*_u8(a,uint32(a4)+uint32(_consts[216])))
if a3!=a5{goto Z
}
an=1
ao=y+an
ap=int32(*_u8(a,uint32(x)))
if ap!=0{x=x+an
y=ao
am=ap
goto Y
}
aq=ao
goto O
Z:z=0
goto g
P:a7=int32(*_u8(a,uint32(l2)))
if a7==1{c=b
goto a
}
a8=0
*_u8(a,uint32(l2))=uint8(a8)
c=b
goto a
Q:return 0
}
func Fn24818(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,e,h,l,c,n,o,p,q,d,r,s,t,i,u,v int32
var b int32
var w,j,x,y,z,A,B,C,f,g,D int64
k=m.G0
e=k-16
m.G0=e
h=Fn24804(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if h!=0{b=h
goto a
}
c=0
n=int32(*_u8(a,uint32(l0)+277))
if n&2!=0{b=c
goto a
}
o=int32(*_u16(a,uint32(l0)+1050))
if o==0{b=c
goto a
}
w= *_i64(a,uint32(l0)+456)
if w==0{b=c
goto a
}
p=Fn24960(m,l0+1256)
a=m.M
if p!=0{b=c
goto a
}
q=Fn24960(m,l0+1152)
a=m.M
if q!=0{b=c
goto a
}
j= *_i64(a,uint32(l0)+1344)
if j<0{goto c
}
d=l0+1584
x= *_i64(a,uint32(l0)+456)
if j<x{goto e
}
*_i64(a,uint32(d))=0
c:Fn24764(m,l0,5,1000,l1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=c
a:m.G0=e+16
return b
b:return 0
e:y= *_i64(a,uint32(d))
if y==0{goto f
}
B= *_i64(a,uint32(l1))
C= *_i64(a,uint32(d))
f=B-C
if 9223372036854774<f{goto g
}
if f< -9223372036854774{goto h
}
r= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(d)+8)
t=base.I32_div_s(r-s,int32(1000))
g=base.I64_extend_i32_s(t)+f*1000
d:i=int32(*_u16(a,uint32(l0)+1050))
if g<base.I64_extend_i32_u(i*1000){goto c
}
D= *_i64(a,uint32(l0)+456)
*_i32(a,uint32(e)+8)=i
*_i64(a,uint32(e))=D
Fn24486(m,l0,8599758,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=28
goto a
f:z= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+8)=z
A= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=A
goto c
g:g=9223372036854775807
goto d
h:g=int64(-9223372036854775807-1)
goto d
}
func Fn24823(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,p,q,d,r,s,e,f,i,t,u,v,g,j,w int32
var k,x,c,y,z,l int32
var h,n int64
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+216)
*_i32(a,uint32(b)+8)=l2
d=Fn24728(m,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto c
}
*_i32(a,uint32(b)+12)=0
s=Fn37997(m,d)
a=m.M
e=d
f=s
d:i=Fn25145(m,l0,e,f,0,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i!=0{c=i
goto b
}
u= *_i32(a,uint32(b)+12)
Fn24485(m,l0,4,e,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if g==f{goto e
}
j=28
w=Fn24802(m,l0)
a=m.M
h=Fn24396(m,l0,w)
a=m.M
if h<0{c=j
goto b
}
if h==0{goto f
}
n=h
g:k=Fn24986(m,-1,q,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k<0{goto h
}
if k!=0{e=e+g
f=f-g
goto d
}
c=j
b:y= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=c
i:m.G0=b+16
return l
a:return 0
c:l=27
goto i
e:c=0
goto b
f:n=9223372036854775807
goto g
h:c=55
goto b
}
func Fn25306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n,e,h,o,p,f,q,r,c,s,t,i,u,v,w int32
var d,x,y,j,z,A,B,k,l,C,b int32
g=0
n=m.G0
e=n-16
m.G0=e
h= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(h)+120)
if o==g{b=g
goto a
}
p= *_i32(a,uint32(l0)+4)
f=Fn24334(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if f== -1{b=g
goto a
}
r=int32(*_u8(a,uint32(h)+120))
if r&2!=0{goto d
}
d=Fn24996(m,l1,l2,f,1,2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if l1==0{b=d
goto a
}
y=int32(*_u8(a,uint32(l1)+1075))
if y&64==0{b=d
goto a
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto e
}
c:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+8)
if B<=0{b=d
goto a
}
k=d
l=9094000
f: *_i32(a,uint32(e))=f
Fn24491(m,l1,l0,l,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
b=k
a:m.G0=e+16
return b
b:return 0
d:c=Fn24996(m,l1,l2,f,2,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if l1==0{b=c
goto a
}
t=int32(*_u8(a,uint32(l1)+1075))
if t&64==0{b=c
goto a
}
i= *_i32(a,uint32(l1)+2064)
if i!=0{goto g
}
h:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+8)
if w<=0{b=c
goto a
}
k=c
l=9093928
goto f
g:u= *_i32(a,uint32(i)+4)
if u<=0{b=c
goto a
}
goto h
e:z= *_i32(a,uint32(j)+4)
if z<=0{b=d
goto a
}
goto c
goto c
}
func Fn25313(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:F=int32(*_u8(a,uint32(l0)+17))
G=F&254
*_u8(a,uint32(l0)+17)=uint8(G)
H=m.G0
m.G0=H+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+56)
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i64(a,uint32(b)+108)=0
i=int32(*_u8(a,uint32(b)+124))
j=i&253
*_u8(a,uint32(b)+124)=uint8(j)
Fn24796(m,b+4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn24796(m,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
o= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+12)=0
q= *_i32(a,uint32(b)+16)
r= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=0
*_u8(a,uint32(b)+24)=uint8(t)
*_i64(a,uint32(b)+16)=0
u= *_i32(a,uint32(b)+40)
Fn25349(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+64)
x= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+64)=0
Fn24276(m,b+68)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+32)
B= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[B].(func(*base.Module,int32))(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[210]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E==0{*_i32(a,uint32(l0)+8)=0
goto d
}
a:return
}
func Fn25500(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,i,b,j,k,l,d,e,n,o,p,f int32
c= *_i32(a,uint32(l0)+1236)
if c==0{goto c
}
g= *_i32(a,uint32(l0)+1352)
h=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,g)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{return-902
}
c:switch l2+533{case 0:goto d
case 1,2,28:goto e
case 3,4,5,6,7,8,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27:goto f
case 9:goto g
case 10:goto h
case 11:goto i
case 23:b=5
goto a
default:}
if l2== -107{goto j
}
f:b=2
a:j=int32(*_u8(a,uint32(l0)+1624))
if j&1==0{goto k
}
l:f=0
m:return f
b:return 0
j:b=8
goto a
e:b=1
goto a
d:b=7
goto a
g:b=3
goto a
i:b=6
goto a
h:b=9
goto a
k:k= *_i32(a,uint32(l0)+1500)
*_i32(a,uint32(l0)+492)=15
if l3!=0{goto n
}
d=0
o:e=Fn25474(m,l0,k,b,l3,d,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if e!=0{f=e
goto m
}
o=int32(*_u8(a,uint32(l0)+1624))
p=o|1
*_u8(a,uint32(l0)+1624)=uint8(p)
goto l
n:l=Fn37997(m,l3)
a=m.M
d=l
goto o
}
func Fn26049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,y,Z,g,z,aa,ab,ac,ad,ae,l,n,o,A,B,C int32
var p,D,q,E,F,G,i,af,ag,d,H,r,I,J,ah,ai int32
var aj,s,ak,al,c,K,L,am,an,N,O,t,j,u,ao,P int32
var v,Q,ap,aq,R,S,ar,as,e,at,T,U,k,au,av,f int32
var V,w,W,X,aw,ax,ay,x,az,aA,h,Y int32
b= *_i32(a,uint32(l0+16)+4)
y= *_i32(a,uint32(l0)+8)
if y!=0{goto f
}
g:G=0
i= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+12)
if i==af{goto h
}
s=i
i: *_i32(a,uint32(l0)+8)=s+1
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(l0)+4)
c=ak+al*s
b:if c==0{goto j
}
K=int32(*_u8(a,uint32(l0)+36))
if 126<uint32(K){goto k
}
*_i32(a,uint32(c)+8)=b
L=K+1
*_u8(a,uint32(c))=uint8(L)
*_u8(a,uint32(l0)+36)=uint8(L)
am= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+4)=am
an= *_i32(a,uint32(l0)+28)
N=0
if b==N{e=N
goto a
}
O=26
t= *_i32(a,uint32(l1)+4)
if uint32(t^-1)<uint32(b){e=O
goto a
}
j=b+t
u= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(u)+4)
if uint32(ao)<uint32(j){goto l
}
R=t
S=u
m:if b!=0{goto n
}
o:as= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=as+b
e=0
a:if e!=0{Y=e
goto p
}
at=int32(*_u8(a,uint32(c)))
T=at
q:U=0
k= *_i32(a,uint32(l2)+8)
au= *_i32(a,uint32(l2)+12)
if k==au{goto r
}
x=k
s: *_i32(a,uint32(l2)+8)=x+1
az= *_i32(a,uint32(l2))
aA= *_i32(a,uint32(l2)+4)
h=az+aA*x
c:if h==0{goto t
}
*_i32(a,uint32(h)+4)=l3
*_u8(a,uint32(h))=uint8(T)
Y=0
p:return Y
f:Z= *_i32(a,uint32(l0))
g=Z
z=y
u:aa= *_i32(a,uint32(g+8))
if aa!=b{goto d
}
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(ab))
ad= *_i32(a,uint32(g+4))
ae= *_i32(a,uint32(l0)+28)
l=0
if b==l{q=l
goto e
}
n=ac+ad
o=ae
A=b
v:B=int32(*_u8(a,uint32(n)))
C=int32(*_u8(a,uint32(o)))
if B==C{goto w
}
q=B-C
e:if q!=0{goto d
}
E=int32(*_u8(a,uint32(g)))
if E!=0{T=E
goto q
}
return 29
d:F=z-1
if F!=0{g=g+12
z=F
goto u
}
goto g
w:p=1
D=A-p
if D!=0{n=n+p
o=o+p
A=D
goto v
}
q=l
goto e
h:ag= *_i32(a,uint32(l0)+4)
d=ag*i
if d|i<0{c=G
goto b
}
H= *_i32(a,uint32(l0))
r=Fn25953(m,d<<1)
a=m.M
if r==0{c=G
goto b
}
*_i32(a,uint32(l0))=r
I=0
J=base.B2i32(d==I)
if J==I{goto x
}
y:if J==0{goto z
}
A:ai= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ai<<1
Fn38023(m,H)
a=m.M
aj= *_i32(a,uint32(l0)+8)
s=aj
goto i
x:base.MemoryFill(m,d+r,int32(0),d)
goto y
z:ah= *_i32(a,uint32(l0))
base.MemoryCopy(m,ah,H,d)
goto A
j:return 26
k:return 24
l:P=j&1048575
if P!=0{goto B
}
v=0
C:if uint32(v^-1)<uint32(j){e=O
goto a
}
Q=Fn25954(m,u,v+j)
a=m.M
if Q!=0{e=Q
goto a
}
ap= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(l1)+4)
R=aq
S=ap
goto m
B:v=1048576-P
goto C
n:ar= *_i32(a,uint32(S))
base.MemoryCopy(m,ar+R,an,b)
goto o
r:av= *_i32(a,uint32(l2)+4)
f=av*k
if f|k<0{h=U
goto c
}
V= *_i32(a,uint32(l2))
w=Fn25953(m,f<<1)
a=m.M
if w==0{h=U
goto c
}
*_i32(a,uint32(l2))=w
W=0
X=base.B2i32(f==W)
if X==W{goto D
}
E:if X==0{goto F
}
G:ax= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=ax<<1
Fn38023(m,V)
a=m.M
ay= *_i32(a,uint32(l2)+8)
x=ay
goto s
D:base.MemoryFill(m,f+w,int32(0),f)
goto E
F:aw= *_i32(a,uint32(l2))
base.MemoryCopy(m,aw,V,f)
goto G
t:return 26
}
func Fn26904(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,d,q,e,b,f,A,B,g,r,h,s,i,t,C int32
var u,D,j,k,c,v,l,w,x,y,z,n int32
o=0
p= -1
if l0==o{n=p
goto a
}
d= *_i32(a,uint32(l0))
q=0
if q<d{goto c
}
e=q
d:b=o
f=8
e:if b!=e{goto f
}
g=e
g:if g==d{n=p
goto a
}
r= *_i32(a,uint32(l0)+4)
h=g*12
s=r+h
i= *_i32(a,uint32(s))
t= *_i32(a,uint32(s)+4)
if uint32(l1)<=uint32(t){goto h
}
if i!=0{goto i
}
j:u=1
D=base.I32_div_u_s(int32(2147418101),u)
if uint32(D)<uint32(l1){goto b
}
j=u*l1
k=Fn26112(m,j)
a=m.M
if k==0{goto b
}
if j!=0{goto k
}
l:c=k
m:v= *_i32(a,uint32(l0)+4)
l=v+h
*_i32(a,uint32(l))=c
if c==0{goto n
}
*_i32(a,uint32(l)+4)=l1
w=l1
x=c
y=v
o: *_i32(a,uint32(l2)+4)=w
*_i32(a,uint32(l2))=x
z=h+y
*_i32(a,uint32(z)+8)=1
*_i32(a,uint32(l2)+8)=z
n=0
a:return n
c:e=d
goto d
p:b=b+1
f=f+12
goto e
f:A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(A+f))
if B!=0{goto p
}
g=b
goto g
h:w=t
x=i
y=r
goto o
i:C= *_i32(a,uint32(i-4))
Fn38023(m,C)
a=m.M
goto j
b:c=0
goto m
k:base.MemoryFill(m,k,int32(0),j)
goto l
n: *_i32(a,uint32(l)+4)=0
return-1
}
func Fn27127(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,e,r,f,s,g,P,t,h,ar,Q,R,S,as,u,v int32
var at,w,i,b,j,x,T,y,U,au,z,av,aw,A,ax,V int32
var W,ay,X,Y,B,az,C,Z,k,c,l,D,aa,E,ab,aA int32
var F,aB,aC,G,aD,ac,ad,aE,ae,af,ag,aF,ah,ai,H,aj int32
var I,aG,J,ak,n,d,o,K,al,L,am,aH,N,aI,aJ,O int32
var aK,an,ao,aL,ap,aq,p int32
var aM int64
q=l2+8
r=3
s=0
e=r
f=s
e:if 0<=e{goto f
}
*_i32(a,uint32(l0))=f
S=f<<4
as= *_i32(a,uint32(S)+uint32(_consts[219]))
if as==0{goto g
}
B=128
az=int32(*_u16(a,uint32(l1)+4))
C=(az+96)&65535
Z=0
k=Z
c=Z
h:if k!=0{goto i
}
l=4
j:if B<=int32(int64(int32(3)<<(uint(l)%32))+int64(c)){goto k
}
aB=Fn27066(m,l2)
a=m.M
if aB!=0{goto l
}
aC=Fn27065(m,l2,l)
a=m.M
G=aC+c
m:if uint32(C<<1)<=uint32(B){goto n
}
ac=127
ad=65535
aE=Fn26914(m,(ac-C)&ad,G&ad)
a=m.M
ae=ac-aE
o:af=ae&65535
*_i32(a,uint32(l0)+4)=af-96
aF= *_i32(a,uint32(S)+uint32(_consts[220]))
if aF==0{goto p
}
I=128
aG=int32(*_u16(a,uint32(l1)+8))
J=(aG+32)&65535
ak=0
n=ak
d=ak
q:if n!=0{goto r
}
o=4
s:if I<=int32(int64(int32(3)<<(uint(o)%32))+int64(d)){goto t
}
aI=Fn27066(m,l2)
a=m.M
if aI!=0{goto u
}
aJ=Fn27065(m,l2,o)
a=m.M
O=aJ+d
v:if uint32(J<<1)<=uint32(I){goto w
}
an=127
ao=65535
aL=Fn26914(m,(an-J)&ao,O&ao)
a=m.M
ap=an-aL
x:p=ap&65535-32
a: *_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l1)+8)=p
aM= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=aM
return
f:g= *_i32(a,uint32(q)+16)
P=int32(*_u16(a,uint32(q)+20))
t=int32(uint32(P&-256)>>1)+4
h=t<<16
ar=base.B2i32(uint32(g)<uint32(h))
if uint32(g)<uint32(h){goto y
}
Q=h
z:if uint32(g)<uint32(h){goto A
}
R=P-t
B:Fn27038(m,q,g-Q,R)
a=m.M
r=e-1
s=int32(int64(ar<<(uint(e)%32))|int64(f))
e=r
f=s
goto e
y:Q=0
goto z
A:R=t
goto B
g:u=0
*_i32(a,uint32(l0)+4)=u
v=128
at=int32(*_u16(a,uint32(l1)+8))
w=(at+32)&65535
i=u
b=u
C:if i!=0{goto D
}
j=4
E:if v<=int32(int64(int32(3)<<(uint(j)%32))+int64(b)){goto F
}
av=Fn27066(m,l2)
a=m.M
if av!=0{goto G
}
aw=Fn27065(m,l2,j)
a=m.M
A=aw+b
H:if uint32(w<<1)<=uint32(v){goto I
}
V=127
W=65535
ay=Fn26914(m,(V-w)&W,A&W)
a=m.M
X=V-ay
J:p=X&65535-32
goto a
G:Y=1
i=i+Y
b=int32(int64(Y<<(uint(j)%32))+int64(b))
goto C
D:j=i+3
goto E
F:x=(v-b)&65535
if uint32(x)<2{z=0
goto b
}
T=base.I32_clz(x)^31
y=Fn27065(m,l2,T)
a=m.M
U=int32(2)<<(uint(T)%32)-x
if y<U{z=y
goto b
}
au=Fn27066(m,l2)
a=m.M
z=au+(y<<1-U)
b:A=z+b
goto H
I:ax=Fn26914(m,w,A&65535)
a=m.M
X=ax
goto J
l:ag=1
k=k+ag
c=int32(int64(ag<<(uint(l)%32))+int64(c))
goto h
i:l=k+3
goto j
k:D=(B-c)&65535
if uint32(D)<2{F=0
goto c
}
aa=base.I32_clz(D)^31
E=Fn27065(m,l2,aa)
a=m.M
ab=int32(2)<<(uint(aa)%32)-D
if E<ab{F=E
goto c
}
aA=Fn27066(m,l2)
a=m.M
F=aA+(E<<1-ab)
c:G=F+c
goto m
n:aD=Fn26914(m,C,G&65535)
a=m.M
ae=aD
goto o
p:ah= -32
ai=224-af
if ai<=ah{goto K
}
H=ai
L:if 95<=H{goto M
}
aj=H
N:p=aj
goto a
K:H=ah
goto L
M:aj=95
goto N
u:aq=1
n=n+aq
d=int32(int64(aq<<(uint(o)%32))+int64(d))
goto q
r:o=n+3
goto s
t:K=(I-d)&65535
if uint32(K)<2{N=0
goto d
}
al=base.I32_clz(K)^31
L=Fn27065(m,l2,al)
a=m.M
am=int32(2)<<(uint(al)%32)-K
if L<am{N=L
goto d
}
aH=Fn27066(m,l2)
a=m.M
N=aH+(L<<1-am)
d:O=N+d
goto v
w:aK=Fn26914(m,J,O&65535)
a=m.M
ap=aK
goto x
}
func Fn27227(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,h,n,f,o,p,q,r,s,c,t,u,v int32
var w,d,i,x,y,g,z,A,B,e int32
_=A
j=m.G0
b=j-16
m.G0=b
if l1!=0{goto d
}
e:l= *_i32(a,uint32(l0)+8)
h=Fn37981(m,l,b+12,10)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
f= *_i32(a,uint32(l0)+8)
o=int32(*_u8(a,uint32(f)))
if o==0{goto a
}
p= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(p)))
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(r)+16)
c=s
f:t= *_i32(a,uint32(c))
if t==0{goto a
}
u= *_i32(a,uint32(c+4))
if u!=h{c=c+8
goto f
}
e=h
b:m.G0=b+16
return e
d:k=0
*_u8(a,uint32(l1))=uint8(k)
goto e
c:return 0
a:v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(v)+16)
d=w
g:i= *_i32(a,uint32(d))
if i!=0{goto h
}
g=0
if l1==g{e=g
goto b
}
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=z
A=Fn37958(m,l1,200,9827104,b)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
e=g
goto b
h:x=Fn37990(m,f,i)
a=m.M
if x==0{y= *_i32(a,uint32(d+4))
e=y
goto b
}
d=d+8
goto g
}
func Fn27385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,c,o,b,p,q,d,r,e,f,s,g,h,i int32
var t,u,v,w,x,j int64
k=m.G0
l=m.G4
if k-l<65536{goto a
}
n=m.G0
c=n-32
m.G0=c
o= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(o)+228)
p= *_i32(a,uint32(b)+uint32(_consts[221]))
q=int32(*_u8(a,uint32(p)+28))
d= *_i32(a,uint32(l1))
r= *_i32(a,uint32(d)+24)
*_i32(a,uint32(c)+24)=r
t= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=t
u= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=u
v= *_i64(a,uint32(d))
*_i64(a,uint32(c))=v
if b+590360!=0{goto b
}
i=8
c:m.G0=c+32
return i
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(b)+uint32(_consts[222]))=q
e= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+uint32(_consts[223]))=e
w= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+uint32(_consts[224]))=w
x= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+uint32(_consts[225]))=x
j= *_i64(a,uint32(c))
*_i64(a,uint32(b)+uint32(_consts[226]))=j
f=m.T0[base.I32_wrap_i64(j)].(func(*base.Module,int32,int32,int32)int32)(m,e,b+590368,b+590372)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
switch f-1{case 0:h=f
goto e
case 1:goto f
default:g=1
}
g: *_i32(a,uint32(b)+uint32(_consts[228]))=g
h=0
e:i=h
goto c
f: *_i32(a,uint32(b)+uint32(_consts[227]))=1
g=0
goto g
d:return 0
}
func Fn27622(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var au,c,J,K,L,N,b,O,s,P,t,Q,R,d,u,e int32
var S,T,av,aw,v,U,V,f,w,g,W,X,ax,ay,x,h int32
var i,Y,y,z,Z,aa,j,A,k,ab,ac,az,aA,ad,B,ae int32
var af,l,C,n,ag,ah,aB,aC,D,ai,E,aj,ak,o,F,p int32
var al,am,aD,aE,an,ao,ap,G,H,aq,ar,q,I,r,as,at int32
var aF,aG int32
au=m.G0
c=au-16
m.G0=c
J=31
K=l0>>(uint(J)%32)
L=K^ -1+(l0^K)
N=L>>3
if N!=0{b=base.I32_clz(N)^J
}else{b=0
}
if b!=0{O=int32(-2)<<(uint(b+2)%32)
}else{O=0
}
*_i32(a,uint32(c+12))=L+O
s= *_i32(a,uint32(c)+12)
P=4
t=l1+58
Q=int32(*_u16(a,uint32(t)))
R=int32(uint32(Q)>>(uint(P)%32))+P
d=l1+54
u=0
for{e=int32(*_u16(a,uint32(d)))
if u<int32(uint32(l0)>>31){S=e+(32768-e)>>(uint(R)%32)
}else{S=e-int32(uint32(e)>>(uint(R)%32))
}
*_u16(a,uint32(d))=uint16(S)
T=u+1
if 1!=T{d=d+2
u=T
continue
}
break
break
}
av=int32(*_u16(a,uint32(t)))
aw=av+base.B2i32(uint32(Q)<32)
*_u16(a,uint32(t))=uint16(aw)
v=l1+22
U=int32(*_u16(a,uint32(v)))
V=int32(uint32(U)>>4)+5
f=l1
w=0
for{g=int32(*_u16(a,uint32(f)))
if w<b{W=g+(32768-g)>>(uint(V)%32)
}else{W=g-int32(uint32(g)>>(uint(V)%32))
}
*_u16(a,uint32(f))=uint16(W)
X=w+1
if 10!=X{f=f+2
w=X
continue
}
break
break
}
ax=int32(*_u16(a,uint32(v)))
ay=ax+base.B2i32(uint32(U)<32)
*_u16(a,uint32(v))=uint16(ay)
x=s>>3
if b!=0{h=0
i=l1+78
for{if h==b{break
}
Y=1
y=4
z=i+y
Z=int32(*_u16(a,uint32(z)))
aa=int32(uint32(Z)>>(uint(y)%32))+y
j=i
A=0
for{k=int32(*_u16(a,uint32(j)))
if A<int32(uint32(x)>>(uint(h)%32))&Y{ab=k+(32768-k)>>(uint(aa)%32)
}else{ab=k-int32(uint32(k)>>(uint(aa)%32))
}
*_u16(a,uint32(j))=uint16(ab)
ac=A+1
if Y!=ac{j=j+2
A=ac
continue
}
break
break
}
az=int32(*_u16(a,uint32(z)))
aA=az+base.B2i32(uint32(Z)<32)
*_u16(a,uint32(z))=uint16(aA)
h=h+1
i=i+6
continue
break
}
}else{ad=4
B=l1+76
ae=int32(*_u16(a,uint32(B)))
af=int32(uint32(ae)>>(uint(ad)%32))+ad
l=l1+72
C=0
for{n=int32(*_u16(a,uint32(l)))
if C<base.I32_extend8_s(x){ag=n+(32768-n)>>(uint(af)%32)
}else{ag=n-int32(uint32(n)>>(uint(af)%32))
}
*_u16(a,uint32(l))=uint16(ag)
ah=C+1
if 1!=ah{l=l+2
C=ah
continue
}
break
break
}
aB=int32(*_u16(a,uint32(B)))
aC=aB+base.B2i32(uint32(ae)<32)
*_u16(a,uint32(B))=uint16(aC)
}
if l2<0{}else{if b!=0{D=l1+44
}else{D=l1+x*10+24
}
ai=3
E=D+8
aj=int32(*_u16(a,uint32(E)))
ak=int32(uint32(aj)>>4)+5
o=D
F=0
for{p=int32(*_u16(a,uint32(o)))
if F<int32(uint32(s)>>1)&ai{al=p+(32768-p)>>(uint(ak)%32)
}else{al=p-int32(uint32(p)>>(uint(ak)%32))
}
*_u16(a,uint32(o))=uint16(al)
am=F+1
if ai!=am{o=o+2
F=am
continue
}
break
break
}
aD=int32(*_u16(a,uint32(E)))
aE=aD+base.B2i32(uint32(aj)<32)
*_u16(a,uint32(E))=uint16(aE)
if l2==0{}else{if b!=0{an=66
}else{an=60
}
ao=l1+an
ap=1
G=4
H=ao+G
aq=int32(*_u16(a,uint32(H)))
ar=int32(uint32(aq)>>(uint(G)%32))+G
q=ao
I=0
for{r=int32(*_u16(a,uint32(q)))
if I<s&ap{as=r+(32768-r)>>(uint(ar)%32)
}else{as=r-int32(uint32(r)>>(uint(ar)%32))
}
*_u16(a,uint32(q))=uint16(as)
at=I+1
if ap!=at{q=q+2
I=at
continue
}
break
break
}
aF=int32(*_u16(a,uint32(H)))
aG=aF+base.B2i32(uint32(aq)<32)
*_u16(a,uint32(H))=uint16(aG)
}
}
m.G0=c+16
return
}
func Fn29444(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
var e,f,r,g,h,i,j,k,c,l,n,o,d,p,q float64
a=l0+240
for{if base.B2i32(uint32(l1)<=uint32(a))==0{e= *(*float64)(unsafe.Add(b,uint32(a-224)))
f= *(*float64)(unsafe.Add(b,uint32(a+16)))
r= *(*float64)(unsafe.Add(b,uint32(a+32)))
g=base.F64_mul(e,base.F64_sub(f,r))
if base.F64_gt(g,float64(0.001))!=0{h=base.F64_sqrt(g)
}else{h=float64(0.03162277660168379)
}
i= *(*float64)(unsafe.Add(b,uint32(a+208)))
j=base.F64_sub(e,i)
k=float64(0.001)
if base.F64_gt(j,k)!=0{c=j
}else{c=k
}
l=base.F64_sub(f,i)
n=float64(0.001)
if base.F64_gt(l,n)!=0{o=l
}else{o=n
}
d=base.F64_mul(base.F64_div(h,c),base.F64_sqrt(base.F64_div(c,o)))
if base.F64_gt(d,float64(1))!=0{p=float64(1)
}else{p=d
}
if base.F64_lt(d,float64(0))!=0{q=float64(0)
}else{q=p
}
*(*float64)(unsafe.Add(b,uint32(a+216)))=q
a=a+240
continue
}
break
break
}
*(*int64)(unsafe.Add(b,uint32(l0)+216))=4607182418800017408
return
}
func Fn29478(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var V,W,o,X,bo,Y,Z,bp,p,aa,b,ab,c,q,r,ac int32
var ad,s,t,ae,af,ag,ah,ai,aj,u,ak,bq,al,am,br,an int32
var ao,d,ap,e,v,w,aq,ar,x,y,as,at,au,av,aw,z int32
var ax,bs,ay,az,bt,aA,aB,f,aC,g,A,B,aD,aE,C,D int32
var aF,aG,aH,aI,aJ,aK,E,aL,bu,aM,aN,bv,F,aO,h,aP int32
var i,G,H,aQ,aR,I,J,aS,aT,aU,aV,aW,aX,K,aY,bw int32
var aZ,a0,bx,a1,a2,j,a3,k,L,N,a4,a5,O,P,a6,a7 int32
var a8,a9,ba,Q,bb,by,bc,bd,bz,be,bf,l,bg,n,R,S int32
var bh,bi,T,U,bj,bk,bl,bm,bn int32
V=0
W=base.B2i32(l0!=7)
if W==V{goto a
}
aj=V
b:u=32
ak=2
bq=int32(*_u16(a,uint32(l2)+2))
al=23
am=65535
br=int32(*_u16(a,uint32(l1)+2))
an=0
ao=Fn27485(m,u,(bq+al)&am,(br+al)&am)
a=m.M
d=an
ap= -1
e=an
c:if d!=0{goto d
}
v=ak
e:if u<=int32(int64(int32(3)<<(uint(v)%32))+int64(e)){goto f
}
x=1
y=ap+x
as=d+x
at=int32(int64(x<<(uint(v)%32))+int64(e))
if at<=ao{d=as
ap=y
e=at
goto c
}
au=1
if uint32(y)<=uint32(au){goto g
}
av=y
h:aw=ak+av+as-1
i:z=64
ax=3
bs=int32(*_u16(a,uint32(l2)+4))
ay=17
az=65535
bt=int32(*_u16(a,uint32(l1)+4))
aA=0
aB=Fn27485(m,z,(bs+ay)&az,(bt+ay)&az)
a=m.M
f=aA
aC= -1
g=aA
j:if f!=0{goto k
}
A=ax
l:if z<=int32(int64(int32(3)<<(uint(A)%32))+int64(g)){goto m
}
C=1
D=aC+C
aF=f+C
aG=int32(int64(C<<(uint(A)%32))+int64(g))
if aG<=aB{f=aF
aC=D
g=aG
goto j
}
aH=1
if uint32(D)<=uint32(aH){goto n
}
aI=D
o:aJ=ax+aI+aF-1
p:aK=aw+aj+aJ
if W==0{goto q
}
aX=aK
r:K=32
aY=2
bw=int32(*_u16(a,uint32(l2)+18))
aZ=23
a0=65535
bx=int32(*_u16(a,uint32(l1)+18))
a1=0
a2=Fn27485(m,K,(bw+aZ)&a0,(bx+aZ)&a0)
a=m.M
j=a1
a3= -1
k=a1
s:if j!=0{goto t
}
L=aY
u:if K<=int32(int64(int32(3)<<(uint(L)%32))+int64(k)){goto v
}
O=1
P=a3+O
a6=j+O
a7=int32(int64(O<<(uint(L)%32))+int64(k))
if a7<=a2{j=a6
a3=P
k=a7
goto s
}
a8=1
if uint32(P)<=uint32(a8){goto w
}
a9=P
x:ba=aY+a9+a6-1
y:Q=64
bb=3
by=int32(*_u16(a,uint32(l2)+20))
bc=17
bd=65535
bz=int32(*_u16(a,uint32(l1)+20))
be=0
bf=Fn27485(m,Q,(by+bc)&bd,(bz+bc)&bd)
a=m.M
l=be
bg= -1
n=be
z:if l!=0{goto A
}
R=bb
B:if Q<=int32(int64(int32(3)<<(uint(R)%32))+int64(n)){goto C
}
T=1
U=bg+T
bj=l+T
bk=int32(int64(T<<(uint(R)%32))+int64(n))
if bk<=bf{l=bj
bg=U
n=bk
goto z
}
bl=1
if uint32(U)<=uint32(bl){goto D
}
bm=U
E:bn=bb+bm+bj-1
F:return ba+aX+bn
a:o=16
X=1
bo=int32(*_u16(a,uint32(l2)))
Y=5
Z=65535
bp=int32(*_u16(a,uint32(l1)))
p=0
aa=Fn27485(m,o,(bo+Y)&Z,(bp+Y)&Z)
a=m.M
b=p
ab= -1
c=p
G:if b!=0{goto H
}
q=X
I:if o<=int32(int64(int32(3)<<(uint(q)%32))+int64(c)){goto J
}
s=1
t=ab+s
ae=b+s
af=int32(int64(s<<(uint(q)%32))+int64(c))
if af<=aa{b=ae
ab=t
c=af
goto G
}
ag=1
if uint32(t)<=uint32(ag){goto K
}
ah=t
L:ai=X+ah+ae-1
M:aj=ai
goto b
H:q=b+p
goto I
J:r=(o-c)&65535
if 2<=uint32(r){goto N
}
ad=0
O:ai=ad+b
goto M
N:ac=base.I32_clz(r)^31
ad=ac+base.B2i32(int32(2)<<(uint(ac)%32)-r<=(aa-c)&65535)
goto O
K:ah=ag
goto L
d:v=d+1
goto e
f:w=(u-e)&65535
if 2<=uint32(w){goto P
}
ar=0
Q:aw=ar+d
goto i
P:aq=base.I32_clz(w)^31
ar=aq+base.B2i32(int32(2)<<(uint(aq)%32)-w<=(ao-e)&65535)
goto Q
g:av=au
goto h
k:A=f+2
goto l
m:B=(z-g)&65535
if 2<=uint32(B){goto R
}
aE=0
S:aJ=aE+f
goto p
R:aD=base.I32_clz(B)^31
aE=aD+base.B2i32(int32(2)<<(uint(aD)%32)-B<=(aB-g)&65535)
goto S
n:aI=aH
goto o
q:E=16
aL=1
bu=int32(*_u16(a,uint32(l2)+16))
aM=5
aN=65535
bv=int32(*_u16(a,uint32(l1)+16))
F=0
aO=Fn27485(m,E,(bu+aM)&aN,(bv+aM)&aN)
a=m.M
h=F
aP= -1
i=F
T:if h!=0{goto U
}
G=aL
V:if E<=int32(int64(int32(3)<<(uint(G)%32))+int64(i)){goto W
}
I=1
J=aP+I
aS=h+I
aT=int32(int64(I<<(uint(G)%32))+int64(i))
if aT<=aO{h=aS
aP=J
i=aT
goto T
}
aU=1
if uint32(J)<=uint32(aU){goto X
}
aV=J
Y:aW=aL+aV+aS-1
Z:aX=aW+aK
goto r
U:G=h+F
goto V
W:H=(E-i)&65535
if 2<=uint32(H){goto aa
}
aR=0
ab:aW=aR+h
goto Z
aa:aQ=base.I32_clz(H)^31
aR=aQ+base.B2i32(int32(2)<<(uint(aQ)%32)-H<=(aO-i)&65535)
goto ab
X:aV=aU
goto Y
t:L=j+1
goto u
v:N=(K-k)&65535
if 2<=uint32(N){goto ac
}
a5=0
ad:ba=a5+j
goto y
ac:a4=base.I32_clz(N)^31
a5=a4+base.B2i32(int32(2)<<(uint(a4)%32)-N<=(a2-k)&65535)
goto ad
w:a9=a8
goto x
A:R=l+2
goto B
C:S=(Q-n)&65535
if 2<=uint32(S){goto ae
}
bi=0
af:bn=bi+l
goto F
ae:bh=base.I32_clz(S)^31
bi=bh+base.B2i32(int32(2)<<(uint(bh)%32)-S<=(bf-n)&65535)
goto af
D:bm=bl
goto E
}
func Fn29618(m*base.Module,l0 int32)int32{a:=m.M
var o,b,p,c,e,f,q,g,r,s,t,h,u,v,w,x int32
var y,z,A,i,B,C,D,E,l,F,j,G,H,I,J,n int32
var K,k,L,N,O,P,d int32
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+uint32(_consts[229]))
c= *_i32(a,uint32(p))
e=int32(*_u8(a,uint32(c)+2))
switch e-19{case 0,2:goto c
default:case 5:goto d
}
if e&253==20{goto e
}
if e!=16{goto b
}
n=0
K= *_i32(a,uint32(l0)+uint32(_consts[229]))
k= *_i32(a,uint32(K))
L=int32(*_u16(a,uint32(k)+155))
N=int32(*_u8(a,uint32(k)+2))
Fn27629(m,b+12,n,k+16,int32(uint32(L)>>4)&3+base.B2i32(uint32((N-21)&255)<2),l0+11376)
a=m.M
O= *_i32(a,uint32(c)+8)
P= *_i32(a,uint32(b)+12)
if O==P{d=n
goto a
}
b:d=1
a:m.G0=b+16
return d
c:A= *_i32(a,uint32(l0)+uint32(_consts[229]))
i= *_i32(a,uint32(A))
B=int32(*_u16(a,uint32(i)+155))
C=int32(*_u8(a,uint32(i)+2))
Fn27629(m,b+12,1,i+16,int32(uint32(B)>>4)&3+base.B2i32(uint32((C-21)&255)<2),l0+11376)
a=m.M
D= *_i32(a,uint32(c)+12)
E= *_i32(a,uint32(b)+12)
if D!=E{goto b
}
d=0
goto a
d:f=0
q= *_i32(a,uint32(l0)+uint32(_consts[229]))
g= *_i32(a,uint32(q))
r=int32(*_u16(a,uint32(g)+155))
s=int32(*_u8(a,uint32(g)+2))
Fn27629(m,b+12,f,g+16,int32(uint32(r)>>4)&3+base.B2i32(uint32((s-21)&255)<2),l0+11376)
a=m.M
t= *_i32(a,uint32(l0)+uint32(_consts[229]))
h= *_i32(a,uint32(t))
u=int32(*_u16(a,uint32(h)+155))
v=int32(*_u8(a,uint32(h)+2))
Fn27629(m,b+8,1,h+16,int32(uint32(u)>>4)&3+base.B2i32(uint32((v-21)&255)<2),l0+11376)
a=m.M
w= *_i32(a,uint32(c)+8)
x= *_i32(a,uint32(b)+12)
if w==x{d=f
goto a
}
y= *_i32(a,uint32(c)+12)
z= *_i32(a,uint32(b)+8)
if y!=z{goto b
}
d=f
goto a
e:l=0
F= *_i32(a,uint32(l0)+uint32(_consts[229]))
j= *_i32(a,uint32(F))
G=int32(*_u16(a,uint32(j)+155))
H=int32(*_u8(a,uint32(j)+2))
Fn27629(m,b+12,l,j+16,int32(uint32(G)>>4)&3+base.B2i32(uint32((H-21)&255)<2),l0+11376)
a=m.M
I= *_i32(a,uint32(c)+8)
J= *_i32(a,uint32(b)+12)
if I!=J{goto b
}
d=l
goto a
}
func Fn29884(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,r,i,b,j,s,t,k,u,l,d,n,o,e int32
var v,w,c,p,x,y,z,A,q int32
f=1
g= *(*int32)(unsafe.Add(a,_consts[230]))
h= *(*int32)(unsafe.Add(a,_consts[231]))
r= *(*int32)(unsafe.Add(a,_consts[232]))
i= *(*int32)(unsafe.Add(a,_consts[233]))
b=l0-2
j=16
for{s=int32(*_u8(a,uint32(b)))
t=int32(*_u8(a,uint32(b+3)))
k=s-t
u=int32(*_u8(a,uint32(i+k)))
l=b+1
d=int32(*_u8(a,uint32(l)))
n=2
o=b+n
e=int32(*_u8(a,uint32(o)))
v=int32(*_u8(a,uint32(i+(d-e))))
if u+v<<(uint(n)%32)<=l2<<(uint(f)%32)|f{w=int32(*_i8(a,uint32(k+r)))
c=3
p=w+(e-d)*c
x=int32(*_i8(a,uint32(h+(p+4)>>(uint(c)%32))))
y=int32(*_i8(a,uint32(h+(p+c)>>(uint(c)%32))))
z=int32(*_u8(a,uint32(y+(g+d))))
*_u8(a,uint32(l))=uint8(z)
A=int32(*_u8(a,uint32(g+(e-x))))
*_u8(a,uint32(o))=uint8(A)
}else{}
q=j-1
if q!=0{b=b+l1
j=q
continue
}
break
break
}
return
}
func Fn30487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,e,E,n,o,f,p,q,r,s,t,u,g,v int32
var w,b,c,d,x,h,y,F,z,A,G,B,C,i,D int32
j= *_i32(a,uint32(l2))
k= *_i32(a,uint32(l3))
l=(j+k)&65535
*_i32(a,uint32(l4))=l
e=l5-1
if e==0{}else{if e&1!=0{E= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l3)+4)
o=(E+(j+n))&65535
*_i32(a,uint32(l4)+4)=o
f=4
p=n
q=o
r=l2+f
s=l3+f
t=l4+f
u=l5-2
}else{p=k
q=l
r=l2
s=l3
t=l4
u=e
}
if l5==2{}else{g=8
v=p
w=q
b=r+g
c=s+g
d=t+g
x=u
for{h=4
y=w-v
F= *_i32(a,uint32(c-h))
z= *_i32(a,uint32(b-h))
A=65535
*_i32(a,uint32(d-h))=(y+F+z)&A
G= *_i32(a,uint32(b))
B= *_i32(a,uint32(c))
C=(G+(y+z+B))&A
*_i32(a,uint32(d))=C
i=8
D=x-2
if D!=0{v=B
w=C
b=b+i
c=c+i
d=d+i
x=D
continue
}
break
break
}
}
}
return
}
func Fn30536(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,i,j,k,l,e,n,o,p,d,q,r,s,t int32
var u,v,f,w,x,y,b int32
c=0
g= *_i32(a,uint32(l0)+420)
h= *_i32(a,uint32(g)+12)
if h!=0{b=c
goto a
}
i= *_i32(a,uint32(l0)+76)
if i!=0{b=c
goto a
}
j= *_i32(a,uint32(l0)+300)
if j!=0{b=c
goto a
}
k= *_i32(a,uint32(l0)+40)
if k!=3{b=c
goto a
}
l= *_i32(a,uint32(l0)+36)
if l!=3{b=c
goto a
}
e= *_i32(a,uint32(l0)+44)
if uint32(e-6)<10{goto b
}
switch e-2{case 0:goto b
default:b=c
case 14:goto d
}
a:return b
c:d= *_i32(a,uint32(l0)+216)
q= *_i32(a,uint32(d)+8)
if q!=2{b=c
goto a
}
r= *_i32(a,uint32(d)+92)
if r!=1{b=c
goto a
}
s= *_i32(a,uint32(d)+176)
if s!=1{b=c
goto a
}
t= *_i32(a,uint32(d)+12)
if 2<t{b=c
goto a
}
u= *_i32(a,uint32(d)+96)
if u!=1{b=c
goto a
}
v= *_i32(a,uint32(d)+180)
if v!=1{b=c
goto a
}
f= *_i32(a,uint32(d)+36)
w= *_i32(a,uint32(l0)+316)
if f!=w{b=c
goto a
}
x= *_i32(a,uint32(d)+120)
if x!=f{b=c
goto a
}
y= *_i32(a,uint32(d)+204)
b=base.B2i32(y==f)
goto a
b:o= *_i32(a,uint32(l0)+120)
p= *_i32(a,uint32(e<<2)+uint32(_consts[234]))
if o!=p{b=c
goto a
}
goto c
d:n= *_i32(a,uint32(l0)+120)
if n==3{goto c
}
b=c
goto a
}
func Fn30582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var l,n,o,e,b,f,p,q,r,s,t,u,g,v,w,c int32
var h,x,y,z,A,d,B,i,C,D,E,F,G,j,k,H int32
var I int32
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
e=32
m.G0=o-e
b= *_i32(a,uint32(l0)+432)
f= *_i32(a,uint32(b)+32)
if f!=0{goto c
}
q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+28)
g=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,r,s,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+20)=g
w= *_i32(a,uint32(b)+32)
c=w
h=g
d:x= *_i32(a,uint32(b)+24)
y= *_i32(a,uint32(l0)+452)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,h,b+e,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d= *_i32(a,uint32(b)+32)
if uint32(c)<uint32(d){goto e
}
j=d
f:k= *_i32(a,uint32(b)+24)
if uint32(k)<=uint32(j){goto g
}
h:I=m.G0
m.G0=I+32
return
b:base.Wasm_trap_unreachable()
for{}
c:p= *_i32(a,uint32(b)+20)
c=f
h=p
goto d
a:return
e:B= *_i32(a,uint32(b)+20)
i=d-c
C= *_i32(a,uint32(l0)+460)
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,l0,B+c<<2,0,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=F+i
G= *_i32(a,uint32(b)+32)
j=G
goto f
g: *_i32(a,uint32(b)+32)=0
H= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=H+k
goto h
}
func Fn30586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var l,n,o,e,b,f,p,q,r,s,t,u,g,v,w,c int32
var h,x,y,z,A,d,B,i,C,D,E,F,G,j,k,H int32
var I int32
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
e=32
m.G0=o-e
b= *_i32(a,uint32(l0)+432)
f= *_i32(a,uint32(b)+32)
if f!=0{goto c
}
q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+28)
g=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,r,s,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+20)=g
w= *_i32(a,uint32(b)+32)
c=w
h=g
d:x= *_i32(a,uint32(b)+24)
y= *_i32(a,uint32(l0)+452)
z= *_i32(a,uint32(y)+8)
m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,h,b+e,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d= *_i32(a,uint32(b)+32)
if uint32(c)<uint32(d){goto e
}
j=d
f:k= *_i32(a,uint32(b)+24)
if uint32(k)<=uint32(j){goto g
}
h:I=m.G0
m.G0=I+32
return
b:base.Wasm_trap_unreachable()
for{}
c:p= *_i32(a,uint32(b)+20)
c=f
h=p
goto d
a:return
e:B= *_i32(a,uint32(b)+20)
i=d-c
C= *_i32(a,uint32(l0)+460)
D= *_i32(a,uint32(C)+8)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,l0,B+c<<2,0,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=F+i
G= *_i32(a,uint32(b)+32)
j=G
goto f
g: *_i32(a,uint32(b)+32)=0
H= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=H+k
goto h
}
func Fn30995(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,l,n,u,c,o,p,d,e,j,q,f,g,r,h int32
var s,v,k,t int32
i=0
b= *_i32(a,uint32(l0)+532)
if b==i{goto c
}
l= *_i32(a,uint32(b))
if l==0{goto d
}
n= *_i32(a,uint32(b)+4)
u= *_i32(a,uint32(b)+136)
c=i
o=i
e:p=65536
if n==0{h=p
goto a
}
d=0
e=p
j=l2
f:if uint32(l1)<=uint32(d){goto g
}
q= *_i32(a,uint32(j))
if int32(uint32(c)>>(uint(d)%32))&1!=0{goto h
}
f=65536-q
i:if f<=0{goto j
}
if 65535<uint32(f){g=e
goto b
}
g=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(e)+32768)>>16))
b:r=d+1
if n!=r{d=r
e=g
j=j+4
goto f
}
h=g
a:s=u+c<<2
v= *_i32(a,uint32(s))
if h!=v{goto k
}
k=o
l:t=c+1
if t!=l{c=t
o=k
goto e
}
return base.I32_extend8_s(k-1)
c:return 6
d:return-1
g:g=int32(uint32(e)>>1)
goto b
h:f=q
goto i
j:h=0
goto a
k: *_i32(a,uint32(s))=h
k=1
goto l
}
func Fn31577(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,c,i,t,u,d,e,v,w,x,y,z,j,A,f,h int32
var B,k,C,l,n,D,o,E,g,p,F,q,b int32
var r int64
s=m.G0
c=s-16
m.G0=c
r=0
*_i64(a,uint32(l2)+8)=r
*_i64(a,uint32(l2))=r
i= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(i)+128)
u= *_i32(a,uint32(t)+52)
if u!=0{goto c
}
d=18
if 255<uint32(l1){b=d
goto a
}
e= *_i32(a,uint32(l0)+532)
v= *_i32(a,uint32(e)+1188)
if v==0{b=d
goto a
}
w= *_i32(a,uint32(e)+3084)
x= *_i32(a,uint32(w))
y=m.T0[x].(func(*base.Module,int32)int32)(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
j= *_i32(a,uint32(e)+20)
if j==0{b=d
goto a
}
A= *_i32(a,uint32(e)+1188)
f=0
h=A
d:B=int32(*_u16(a,uint32(h)))
if y!=B{goto e
}
if f<0{b=d
goto a
}
C= *_i32(a,uint32(l0)+4)
l=f
n=C
f:D= *_i32(a,uint32(l0)+596)
o=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,l,c+12,c+8)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if o!=0{b=o
goto a
}
g= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2)+12)=g
p=0
F= *_i32(a,uint32(c)+8)
if g!=0{goto g
}
q=p
h: *_i32(a,uint32(l2)+8)=q
b=p
a:m.G0=c+16
return b
c:l=l1
n=i
goto f
b:return 0
e:k=f+1
if j!=k{f=k
h=h+2
goto d
}
b=d
goto a
g:q=g+F
goto h
}
func Fn31718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,n,o,p,f,q,r,s,t,u,g,v,w,x,y int32
var h,i,j,d,z,e,k,A,B,C,D,E,F,G,H,b int32
var I int32
c=0
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l1))
if 0<p{b=c
goto a
}
f= *_i32(a,uint32(l0)+136)
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q)+36)
s=m.T0[r].(func(*base.Module,int32)int32)(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{b=c
goto a
}
u= *_i32(a,uint32(l1))
if 0<u{b=c
goto a
}
g=int32(*_u8(a,uint32(l0)+140))
if g&1==0{goto e
}
e=c
k=g
f:if k&2==0{goto g
}
c:H= *_i32(a,uint32(l0)+68)
b=base.B2i32(H!=0)
a:I=m.G0
m.G0=I+32
return b
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+124)
m.T0[w].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(l1))
if 0<y{b=c
goto a
}
h=int32(*_u8(a,uint32(l0)+140))
if h&20==4{goto h
}
i= -12
i:j=i&h|1
*_u8(a,uint32(l0)+140)=uint8(j)
d=0
z= *_i32(a,uint32(l1))
if d<z{b=d
goto a
}
e=d
k=j
goto f
h:i= -10
goto i
g:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+128)
m.T0[B].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l1))
if 0<D{b=e
goto a
}
E=int32(*_u8(a,uint32(l0)+140))
F=E|6
*_u8(a,uint32(l0)+140)=uint8(F)
G= *_i32(a,uint32(l1))
if 0<G{b=e
goto a
}
goto c
goto c
}
func Fn32018(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,e,k,b,f,l,n,o,p,q,r,s,g,t int32
var h,u,i int32
j= *_i32(a,uint32(l0)+8)
c=int32(*_i16(a,uint32(l0)+4))
if c<0{goto c
}
d=c>>5
d:switch d-1{case 0:goto e
case 1:goto f
default:}
a:return-1
b:return i
g:u= *_i32(a,uint32(h<<2)+uint32(_consts[235]))
i=u
goto b
e:s= *_i32(a,uint32(l0)+16)
if c&2!=0{goto h
}
g=s
i:t=int32(*_u16(a,uint32(g)))
h=(t-72)&65535
if uint32(h)<36{goto g
}
goto a
f:e=6
k= *_i32(a,uint32(l0)+16)
if c&2!=0{goto j
}
b=k
k:f=int32(*_u16(a,uint32(b)))
switch f-72{case 0:goto l
case 1,2:goto a
case 3:goto m
default:}
if f!=104{goto a
}
l=int32(*_u16(a,uint32(b)+2))
if l==98{goto n
}
n=int32(*_u16(a,uint32(b)+2))
if n!=66{goto a
}
return 5
c:d=j
goto d
l:q=int32(*_u16(a,uint32(b)+2))
if q==98{goto o
}
r=int32(*_u16(a,uint32(b)+2))
if r!=66{goto a
}
return 9
m:o=int32(*_u16(a,uint32(b)+2))
if o==98{i=e
goto b
}
p=int32(*_u16(a,uint32(b)+2))
if p!=66{goto a
}
return 7
j:b=l0+e
goto k
n:return 4
o:return 8
h:g=l0+6
goto i
}
func Fn32096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,b,g,p,c,q,h,i,e,f,j,k,r,s,t,u int32
var l,n,d,v int32
o= *_i32(a,uint32(l5))
if o<=0{goto d
}
e:return
a: *_i32(a,uint32(l5))=7
return
d:b= *_i32(a,uint32(l0)+144)
g= *_i32(a,uint32(l0)+280)
if b!=g{goto f
}
if b<=0{goto a
}
c=Fn34278(m,b<<5)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if c==0{goto a
}
h= *_i32(a,uint32(l0)+140)
i= *_i32(a,uint32(l0)+144)
if b<i{goto g
}
e=i
h:f=b<<1
if e<f{goto i
}
j=f
j:k=j<<4
if k!=0{goto k
}
l:r=int32(*_u8(a,uint32(l0)+148))
if r!=0{goto m
}
c:t=1
*_u8(a,uint32(l0)+148)=uint8(t)
*_i32(a,uint32(l0)+144)=f
*_i32(a,uint32(l0)+140)=c
u= *_i32(a,uint32(l0)+280)
l=u
n=c
n:d=n+l<<4
*_i32(a,uint32(d)+12)=l4
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=l1
v= *_i32(a,uint32(l0)+280)
*_i32(a,uint32(l0)+280)=v+1
goto e
f:p= *_i32(a,uint32(l0)+140)
l=g
n=p
goto n
b:return
g:e=b
goto h
i:j=e
goto j
k:base.MemoryCopy(m,c,h,k)
goto l
m:Fn34280(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto c
goto c
}
func Fn32132(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,d,o,p,e,q,r,f,s,t,u,v,g int32
var w,x,y,z,A,B,C,D,E,F,h,G,i,b,c,H int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l1))
if 0<n{b=0
goto a
}
d=1970
o=int32(*_i8(a,uint32(l0+101)))
p=int32(*_i8(a,uint32(l0+119)))
if p<o{goto e
}
e=19
f:q=int32(*_i8(a,uint32(l0+117)))
r=int32(*_i8(a,uint32(l0+100+e)))
if r<q{goto g
}
f=e
h:switch f-1{case 0:goto i
default:b=d
case 16:goto j
case 18:goto k
}
a:c=b
b:H=m.G0
m.G0=H+32
return c
d:base.Wasm_trap_unreachable()
for{}
j:A= *_i32(a,uint32(l0)+72)
B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+180)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,A,B,l1)
a=m.M
F=m.ExcPending
if F!=0{goto l
}
h=0
G= *_i32(a,uint32(l1))
if G<=h{goto m
}
i=h
n:b=i
goto a
i:u=int32(*_i8(a,uint32(l0)+100))
if u<=0{goto c
}
v= *_i32(a,uint32(l0)+4)
switch v{case 0:goto o
case 1:goto c
default:}
*_i32(a,uint32(l1))=1
c=0
goto b
k:s=int32(*_i8(a,uint32(l0)+119))
if s<=0{b=d
goto a
}
t= *_i32(a,uint32(l0)+80)
c=t
goto b
e:e=1
goto f
g:f=17
goto h
c:y=int32(*_i8(a,uint32(l0)+101))
if y<=0{b=d
goto a
}
z= *_i32(a,uint32(l0)+8)
c=z
goto b
o:g=0
w=int32(*_i8(a,uint32(l0)+101))
if w<=g{b=g
goto a
}
x= *_i32(a,uint32(l0)+8)
c=1-x
goto b
l:return 0
m:i=E
goto n
}
func Fn32302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,d,u,v,w,x,y,e,f,g,h,i,j,z,b,A int32
var k,l,n,o,p,q,r,B,c,C,s,D int32
if l0==l1{return 1
}
t= *_i32(a,uint32(l0))
d=4
u= *_i32(a,uint32(t-d))
v= *_i32(a,uint32(u)+4)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w-d))
y= *_i32(a,uint32(x)+4)
if v!=y{return 0
}
e= *_i32(a,uint32(l0)+4)
if e!=0{f= *_i32(a,uint32(e)+52)
if f!=0{g=f
}else{g=9844351
}
k=g
}else{h= -1
i=int32(*_i8(a,uint32(l0)+10))
if i<0{b=h
}else{j=int32(*_i16(a,uint32(l0)+8))
if j<0{b=h
}else{z= *_i32(a,uint32(i<<2)+uint32(_consts[236]))
b=z+j
}
}
A= *_i32(a,uint32(b<<2)+uint32(_consts[237]))
k=A
}
l= *_i32(a,uint32(l1)+4)
if l!=0{n= *_i32(a,uint32(l)+52)
if n!=0{o=n
}else{o=9844351
}
s=o
}else{p= -1
q=int32(*_i8(a,uint32(l1)+10))
if q<0{c=p
}else{r=int32(*_i16(a,uint32(l1)+8))
if r<0{c=p
}else{B= *_i32(a,uint32(q<<2)+uint32(_consts[236]))
c=B+r
}
}
C= *_i32(a,uint32(c<<2)+uint32(_consts[237]))
s=C
}
D=Fn37990(m,k,s)
a=m.M
return base.B2i32(D==0)
}
func Fn32372(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,v,b,j,k,c,d,l,e,w,n,x,o,y,f,z int32
var p,q,r,g,h,s,A,t,u int32
i=0
v=int32(*_u16(a,uint32(l1)+2))
*_u16(a,uint32(l0)+2)=uint16(v)
b=int32(*_i16(a,uint32(l1)))
if b<=i{goto a
}
if 4<=uint32(b){goto b
}
q=i
c:r=q<<2+4
g=l1+r
h=l0+r
s=b&3
d:A= *_i32(a,uint32(g))
*_i32(a,uint32(h))=A
t=4
u=s-1
if u!=0{g=g+t
h=h+t
s=u
goto d
}
a: *_u16(a,uint32(l0))=uint16(b)
return
b:j=2
k=int32(uint32(b)>>(uint(j)%32))&8191
c=0
e:d=l0+c
l=4
e=l1+c
w= *_i32(a,uint32(e+l))
*_i32(a,uint32(d+l))=w
n=8
x= *_i32(a,uint32(e+n))
*_i32(a,uint32(d+n))=x
o=12
y= *_i32(a,uint32(e+o))
*_i32(a,uint32(d+o))=y
f=16
z= *_i32(a,uint32(e+f))
*_i32(a,uint32(d+f))=z
p=c+f
if k<<4!=p{c=p
goto e
}
if b&3==0{goto a
}
q=k<<(uint(j)%32)
goto c
}
func Fn32381(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,p,a,d,u,h,i,j,b,k,l,q,n,v,e,w int32
var f,r,o,s,t int32
g=int32(*(*int16)(unsafe.Add(c,uint32(l0)+2)))
p=int32(*(*int16)(unsafe.Add(c,uint32(l0))))
a=g+p
d=int32(*(*int16)(unsafe.Add(c,uint32(l1)+2)))
u=int32(*(*int16)(unsafe.Add(c,uint32(l1))))
h=d+u
if a<h{goto c
}
if h<a{goto d
}
if d<g{goto e
}
i=g
f:if a<=i{goto g
}
j=2
b=a
k=l1+(a<<(uint(j)%32)-d<<(uint(j)%32))
l=l0+p<<(uint(j)%32)
q=0
h:n=0
if b<=g{e=n
goto a
}
if a<b{e=0
goto a
}
v= *(*int32)(unsafe.Add(c,uint32(l)))
e=v
a:if b<=d{f=n
goto b
}
if h<b{f=n
goto b
}
w= *(*int32)(unsafe.Add(c,uint32(k)))
f=w
b:if uint32(f)<uint32(e){goto i
}
r=q
j:if uint32(e)<uint32(f){goto k
}
o=r
l:if e!=f{goto m
}
s=4
t=b-1
if i<t{b=t
k=k-s
l=l-s
q=o
goto h
}
return 0
c:return-1
d:return 1
e:i=d
goto f
g:return 0
m:return o
i:r=1
goto j
k:o= -1
goto l
}
func Fn32438(m*base.Module,l0 int32){a:=m.M
var e,f,g,d,b,c,h int32
_=f
e=1
*_u8(a,uint32(l0)+8)=uint8(e)
*_u8(a,uint32(l0))=uint8(e)
f=Fn31830(m,l0+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=1
*_u8(a,uint32(l0)+720)=uint8(d)
b=2
*_u16(a,uint32(l0)+652)=uint16(b)
c=26254004
*_i32(a,uint32(l0)+648)=c
*_u16(a,uint32(l0)+588)=uint16(b)
*_i32(a,uint32(l0)+584)=c
*_u16(a,uint32(l0)+524)=uint16(b)
*_i32(a,uint32(l0)+520)=c
*_u16(a,uint32(l0)+460)=uint16(b)
*_i32(a,uint32(l0)+456)=c
*_u8(a,uint32(l0)+440)=uint8(d)
*_u16(a,uint32(l0)+376)=uint16(b)
*_i32(a,uint32(l0)+372)=c
*_u8(a,uint32(l0)+364)=uint8(d)
*_u16(a,uint32(l0)+304)=uint16(b)
*_i32(a,uint32(l0)+300)=c
*_u16(a,uint32(l0)+240)=uint16(b)
*_i32(a,uint32(l0)+236)=c
*_u16(a,uint32(l0)+176)=uint16(b)
*_i32(a,uint32(l0)+172)=c
*_u16(a,uint32(l0)+112)=uint16(b)
*_i32(a,uint32(l0)+108)=c
*_u8(a,uint32(l0)+36)=uint8(d)
*_i32(a,uint32(l0)+32)=0
Fn32439(m,l0)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn32473(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,b,u,v,e,w,f,x,g,y,k,c,z,A,B,C int32
var D,d,E,l,h,F,i,n,o,j,p,q,r,s,G,H int32
var I,J,K,L,N int32
_,_=C,I
t=m.G0
b=t-16
m.G0=b
u= *_i32(a,uint32(l2))
if 0<u{goto a
}
v= *_i32(a,uint32(l1))
e=v-51200
if 0<=e{goto c
}
d: *_i32(a,uint32(l2))=1
a:m.G0=b+16
return
e:f=0
*_i32(a,uint32(l0)+80)=f
x= *(*int32)(unsafe.Add(a,_consts[239]))
g= *_i32(a,uint32(x+e<<2))
y= *_i32(a,uint32(l0)+28)
*_u8(a,uint32(y))=uint8(f)
k=l0+28
c=b+8
*_i32(a,uint32(c))=g
if g==f{goto f
}
z=Fn37997(m,g)
a=m.M
*_i32(a,uint32(c)+4)=z
g:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(c)+4)
C=Fn34270(m,k,A,B,l2)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l0)+8)
if d<E{goto h
}
i:K= *_i32(a,uint32(l2))
if 0<K{goto a
}
*_i32(a,uint32(l0))=0
L= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+8)=L
N= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+4)=N
goto a
c:w= *(*int32)(unsafe.Add(a,_consts[238]))
if e<w{goto e
}
goto d
f: *_i32(a,uint32(c)+4)=0
goto g
b:return
h:l=l0+4
h= *(*int32)(unsafe.Add(a,_consts[240]))
F= *_i32(a,uint32(l))
i= *_i32(a,uint32(l)+4)
if d<i{goto j
}
n=i
k:o=0
if o<=d{goto l
}
j=o
m: *_i32(a,uint32(b))=F+j
p=i-j
if h<p{goto n
}
q=p
o:r=0
if r<=h{goto p
}
s=r
q: *_i32(a,uint32(b)+4)=s
G= *_i32(a,uint32(b))
H= *_i32(a,uint32(b)+4)
I=Fn34270(m,k,G,H,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto i
j:n=d
goto k
l:j=n
goto m
n:q=h
goto o
p:s=q
goto q
}
func Fn32730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,b,f,q,r,s,t,u,v,w,x,y,z,g int32
var A,h,i,j,k,c,B,d,C,D,E,F,e,l,G,H int32
var I int32
var J float64
_=y
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-48
m.G0=b
f= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q)+8)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,f,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l3))
if 0<t{goto b
}
Fn32434(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+16)
J=Fn32416(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn33853(m,b,v,J,l2+96,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn32290(m,l2+336,l0+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g= *_i32(a,uint32(l3))
if g<=0{goto d
}
e:h= *_i32(a,uint32(b))
if 0<h{goto f
}
g:G=int32(*_u8(a,uint32(b)+12))
if G==0{goto b
}
H= *_i32(a,uint32(b)+4)
Fn34280(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn32725(m,b,l1,l2,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
f:i=0
j=h
k=i
c=i
h:B= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(B+c))
if d!=0{goto i
}
e=j
j:l=k+1
if l<e{j=e
k=l
c=c+4
goto h
}
goto g
i:C= *_i32(a,uint32(d))
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b))
e=F
goto j
}
func Fn32774(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,e,l,f,n,o,p,d,q,r,s,t,u int32
var h,v,g,w,x,y,z,A,B,c,C,D int32
_=C
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-128
m.G0=b
e=Fn32037(m,b+32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+80)
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,e,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
q= *_i32(a,uint32(l2)+4)
if f==q{c=d
goto b
}
*_i32(a,uint32(b)+20)=0
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+144)
m.T0[s].(func(*base.Module,int32,int32,int32))(m,l0,b+24,b+20)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+20)
if 0<u{c=d
goto b
}
h=Fn34278(m,112)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h==0{goto d
}
*_i32(a,uint32(b)+16)=b+24
g=Fn31822(m,h,e,b+16,b+20)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=x
y= *_i32(a,uint32(b)+20)
if y<=0{goto e
}
*_i32(a,uint32(l2)+4)=f
z= *_i32(a,uint32(g))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=d
b:C=Fn32044(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.G0=b+128
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(l2)+4)=f
c=d
goto b
e:c=g
goto b
}
func Fn32841(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p int64
var b,q,r,c,s,t,u,d,v,w,e,x,y,f,z,A int32
var g,B,C,h,D,E,i,F,G,j,H,I,k,J,K,l int32
var L,N,n,O,P,o,Q int32
_,_,_,_,_,_,_,_,_,_,_,_=q,s,v,x,z,B,D,F,H,J,L,O
p= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=p
b=12
q=Fn35529(m,l0+b,l1+b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=76
s=Fn35529(m,l0+c,l1+c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(l1)+140))
*_u8(a,uint32(l0)+140)=uint8(u)
d=144
v=Fn35529(m,l0+d,l1+d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=208
x=Fn35529(m,l0+e,l1+e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=272
z=Fn35529(m,l0+f,l1+f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=336
B=Fn35529(m,l0+g,l1+g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=400
D=Fn35529(m,l0+h,l1+h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=464
F=Fn35529(m,l0+i,l1+i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=528
H=Fn35529(m,l0+j,l1+j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=592
J=Fn35529(m,l0+k,l1+k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=656
L=Fn35529(m,l0+l,l1+l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=720
O=Fn35529(m,l0+n,l1+n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=784
Fn34265(m,l0+o,l1+o)
a=m.M
Q=m.ExcPending
if Q==0{return l0
}
a:return 0
}
func Fn32925(m*base.Module,l0 int32){a:=m.M
var b,r,s,t,c,u,v,w,d,x,y,z,e,A,B,C int32
var j,k,f,l,n,D,g,E,F,G,H,h,o,I,p,J int32
var q int32
var i int64
b= *_i32(a,uint32(l0)+120)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+124)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+132)
if d!=0{goto f
}
g:e= *_i32(a,uint32(l0)+144)
if e!=0{goto h
}
i:j= *_i32(a,uint32(l0)+136)
if j!=0{goto j
}
k:q=0
*_u16(a,uint32(l0)+140)=uint16(q)
i=0
*_i64(a,uint32(l0)+132)=i
*_i64(a,uint32(l0)+120)=i
*_i64(a,uint32(l0)+144)=i
*_u16(a,uint32(l0)+128)=uint16(q)
return
b:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
d:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:x= *_i32(a,uint32(d))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto g
h:A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:k=int32(*_i16(a,uint32(l0)+140))
if 0<k{goto l
}
p=j
m:Fn34280(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto k
l:f=0
l=k
n=0
n:D= *_i32(a,uint32(l0)+136)
g= *_i32(a,uint32(D+f))
if g!=0{goto o
}
h=l
p:o=n+1
if o<h{f=f+4
l=h
n=o
goto n
}
I= *_i32(a,uint32(l0)+136)
p=I
goto m
o:E= *_i32(a,uint32(g))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_i16(a,uint32(l0)+140))
h=H
goto p
}
func Fn33120(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,S,j,T,t,f,g,u,U,k,h,l,v,w,x,c int32
var V,y,W,n,o,z,A,p,B,q,C,D,E,F,G,d int32
var H,b,I,J,X,K,Y,L,r,Z,s,N,O,aa,P,ab int32
var ac,Q,ad,R,i int32
e=0
S=m.G0
j=S-16
m.G0=j
T= *_i32(a,uint32(l1)+8)
t=int32(*_i16(a,uint32(l1)+4))
if t<e{goto e
}
f=t>>5
f:g=5
u=int32(*_u16(a,uint32(l1)+4))
if u&1!=0{d=255
goto a
}
U= *_i32(a,uint32(l1)+8)
k=base.I32_extend16_s(u)
if k<0{goto g
}
h=k>>5
h:if e<h{goto i
}
l=h
j:v=h-l
if f<v{goto k
}
w=v
l:x=0
if x<=f{goto m
}
c=x
n:V= *_i32(a,uint32(l1)+16)
y=25874306
W=base.B2i32(c<g)
n=base.B2i32(g<c)-W
if c<g{goto o
}
o=g
p:if o<=0{d=n
goto a
}
if k&2!=0{goto q
}
z=V
r:A=l<<1+z
if A==y{d=n
goto a
}
p=A
B=o+1
q=y
s:C=int32(*_u16(a,uint32(p)))
D=int32(*_u16(a,uint32(q)))
if C==D{goto t
}
d=int32(uint32(C-D)>>15)|1
a: *_i32(a,uint32(j)+12)=25874306
if base.I32_extend8_s(d)==0{goto d
}
H= *_i32(a,uint32(l0)+4)
if H==0{i=e
goto b
}
b=H
u:I=int32(*_u16(a,uint32(b)+8))
if I&1!=0{goto v
}
K=int32(*_u16(a,uint32(l1)+4))
if K&1!=0{goto c
}
Y= *_i32(a,uint32(b)+12)
L=base.I32_extend16_s(I)
if L<0{goto w
}
r=L>>5
x:Z= *_i32(a,uint32(l1)+8)
s=base.I32_extend16_s(K)
if s<0{goto y
}
N=s>>5
z:if r!=N{goto c
}
O=b+4
aa= *_i32(a,uint32(l1)+16)
if s&2!=0{goto A
}
P=aa
B:ab= *_i32(a,uint32(O)+16)
ac=int32(*_u16(a,uint32(O)+4))
if ac&2!=0{goto C
}
Q=ab
D:ad=Fn37983(m,Q,P,r<<1)
a=m.M
if ad==0{goto d
}
c:R= *_i32(a,uint32(b)+68)
if R!=0{b=R
goto u
}
i=0
b:m.G0=j+16
return i
e:f=T
goto f
g:h=U
goto h
i:l=e
goto j
k:w=f
goto l
m:c=w
goto n
o:o=c
goto p
q:z=l1+6
goto r
t:E=2
F=1
G=B-F
if F<G{p=p+E
B=G
q=q+E
goto s
}
d=n
goto a
d:i=1
goto b
v:J=1
X=int32(*_u16(a,uint32(l1)+4))
if X&J!=0{i=J
goto b
}
goto c
w:r=Y
goto x
y:N=Z
goto z
A:P=l1+6
goto B
C:Q=b+10
goto D
}
func Fn33169(m*base.Module,l0 int32){a:=m.M
var q,k,r,l,s,b,t,u,e,v,w,c,f,x,g,h int32
var i,n,o,y,d,z,A,B,p,C,D,E,j,F,G,H int32
var I,J int32
q=m.G0
k=q-32
m.G0=k
r= *_i32(a,uint32(l0))
if 0<r{goto b
}
l=Fn34278(m,164)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l==0{goto f
}
b=Fn33155(m,l,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+20)
if u!=0{goto g
}
*_i32(a,uint32(l0))=7
c:H= *_i32(a,uint32(b))
I= *_i32(a,uint32(H)+4)
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=k+32
return
a:return
f: *_i32(a,uint32(l0))=7
goto b
g:e=Fn35224(m,8794451,8442964,9142848,21466,b+124,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+136)=e
if 0<w{goto c
}
c=0
if e==c{g=c
goto e
}
f= *_i32(a,uint32(e)+4)
if f==0{g=c
goto e
}
x=Fn35210(m,f)
a=m.M
g=x+f
e:h= *_i32(a,uint32(b)+136)
i= -1
if h==0{d=i
goto d
}
n= *_i32(a,uint32(h)+4)
if n==0{d=i
goto d
}
o= *_i32(a,uint32(h)+24)
if o<0{d=i
goto d
}
y=Fn35210(m,n)
a=m.M
d=o-y
d:Fn33166(m,c,g,d,b,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0))
if 0<A{goto c
}
Fn33793(m,31,21467)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=Fn34278(m,56)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p==0{goto c
}
D=Fn34415(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=Fn33171(m,p,D,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+8)=G+1
*(*int32)(unsafe.Add(a,_consts[241]))=j
goto b
}
func Fn33271(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,c,p,q,b,r,f,s,d,g,h,t,u,e,v,i int32
var w,j,k,x,y,z,A,l,B,C,n,D,E,F,G,H int32
var I,J int32
_,_,_=x,z,I
o=m.G0
c=o-144
m.G0=c
p= *_i32(a,uint32(l1))
if 0<p{goto c
}
q= *_i32(a,uint32(l0)+172)
if q!=0{goto c
}
*_i32(a,uint32(c)+76)=25879992
b=c+80
r=8
*_u16(a,uint32(b)+4)=uint16(r)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+76))
if f==0{goto d
}
d=Fn35766(m,f)
a=m.M
g=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
h=g| -32
f: *_i32(a,uint32(b)+16)=f
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+1
g:t= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+8)=t
u= *_i32(a,uint32(l0)+168)
e=Fn35514(m,c+12,u+900)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
w= *_i32(a,uint32(e)+8)
j=int32(*_i16(a,uint32(e)+4))
if j<i{goto h
}
k=j>>5
i:x=Fn35560(m,b,e,i,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=Fn34278(m,96)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l==0{goto j
}
n=Fn33066(m,l,l0,b,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
if E<=0{goto k
}
F=Fn33070(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn33742(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=Fn35521(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:m.G0=c+144
return
d:s=2
*_u16(a,uint32(b)+4)=uint16(s)
goto g
e:h=g&31|d<<5
goto f
a:return
h:k=w
goto i
j:C= *_i32(a,uint32(l1))
if 0<C{goto b
}
*_i32(a,uint32(l1))=7
goto b
k: *_i32(a,uint32(l0)+172)=n
goto b
}
func Fn33272(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,c,p,q,b,r,f,s,d,g,h,t,u,e,v,i int32
var w,j,k,x,y,z,A,l,B,C,n,D,E,F,G,H int32
var I,J int32
_,_,_=x,z,I
o=m.G0
c=o-144
m.G0=c
p= *_i32(a,uint32(l1))
if 0<p{goto c
}
q= *_i32(a,uint32(l0)+176)
if q!=0{goto c
}
*_i32(a,uint32(c)+76)=25880004
b=c+80
r=8
*_u16(a,uint32(b)+4)=uint16(r)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+76))
if f==0{goto d
}
d=Fn35766(m,f)
a=m.M
g=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
h=g| -32
f: *_i32(a,uint32(b)+16)=f
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+1
g:t= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+8)=t
u= *_i32(a,uint32(l0)+168)
e=Fn35514(m,c+12,u+964)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
w= *_i32(a,uint32(e)+8)
j=int32(*_i16(a,uint32(e)+4))
if j<i{goto h
}
k=j>>5
i:x=Fn35560(m,b,e,i,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=Fn34278(m,96)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l==0{goto j
}
n=Fn33066(m,l,l0,b,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
if E<=0{goto k
}
F=Fn33070(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn33742(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=Fn35521(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:m.G0=c+144
return
d:s=2
*_u16(a,uint32(b)+4)=uint16(s)
goto g
e:h=g&31|d<<5
goto f
a:return
h:k=w
goto i
j:C= *_i32(a,uint32(l1))
if 0<C{goto b
}
*_i32(a,uint32(l1))=7
goto b
k: *_i32(a,uint32(l0)+176)=n
goto b
}
func Fn33505(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,z,e,i,A,j,B,b,k,l,c,C,n,o,p int32
var q,f,g,D,r,E,s,t,u,v,w int32
var x,y int64
d=0
if l1<=d{return 0
}
h=l1-1
z= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(l0)+4))
if e<0{i=z
}else{i=e>>5
}
if uint32(h)<uint32(i){A= *_i32(a,uint32(l0)+16)
if e&2!=0{j=l0+6
}else{j=A
}
B=int32(*_u16(a,uint32(h<<1+j)))
b=B
}else{b=65535
}
if uint32(b)<=127{k=int32(*_u8(a,uint32(b)+uint32(_consts[242])))
if k==255{l=38
}else{l=k
}
c=base.I32_extend8_s(l)
}else{c=38
}
if c!=38{C= *_i32(a,uint32(l0)+8)
n=int32(*_u16(a,uint32(l0)+4))
o=base.I32_extend16_s(n)
if o<0{p=C
}else{p=o>>5
}
q=2
f=l1<<1-4
g=d
for{if uint32(g+(l1-q))<uint32(p){D= *_i32(a,uint32(l0)+16)
if n&q!=0{r=l0+6
}else{r=D
}
E=int32(*_u16(a,uint32(r+f)))
s=E
}else{s=65535
}
t=g-1
if s&65535==b{f=f-2
g=t
continue
}
break
break
}
u=0
if c!=38{x=int64(1)<<(uint(base.I64_extend_i32_u(c))%64)
y=0
v=base.B2i32(x&17187585530!=y)|base.B2i32(u-t<3)&base.B2i32(x&503840772!=y)
}else{v=u
}
w=base.B2i32(v==0)
}else{w=d
}
return w
}
func Fn33981(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,r,s,t,d,u,j,e,f,g,k,v,l,w,x,y int32
var b,z,A,n,h,i,o,p,B,q,C int32
c=0
r=m.G0
s=m.G4
if r-s<65536{goto b
}
t=m.G0
m.G0=t-32
d= *_i32(a,uint32(l2)+12)
u= *_i32(a,uint32(l0)+80)
if u<=0{goto c
}
j= *_i32(a,uint32(l2)+8)
e=d
f=c
g=c
k=c
d: *_i32(a,uint32(l2)+8)=j
if j==e{q=g
goto e
}
v= *_i32(a,uint32(l0)+76)
l= *_i32(a,uint32(v+f))
w= *_i32(a,uint32(l))
x= *_i32(a,uint32(w)+44)
m.T0[x].(func(*base.Module,int32,int32,int32,int32))(m,l,l1,l2,l3)
a=m.M
y=m.ExcPending
if y!=0{goto f
}
if l3==0{goto g
}
A= *_i32(a,uint32(l2)+12)
n= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+12)=n
h=n
i=A
a:o=g-e+i
p=k+1
B= *_i32(a,uint32(l0)+80)
if p<B{e=h
f=f+4
g=o
k=p
goto d
}
q=o
e: *_i32(a,uint32(l2)+12)=d+q
h:C=m.G0
m.G0=C+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l2)+8)=d
goto h
f:return
g:b= *_i32(a,uint32(l2)+12)
z= *_i32(a,uint32(l2)+8)
if b!=z{*_i32(a,uint32(l2)+8)=b
h=b
i=b
goto a
}
h=b
i=b
goto a
}
func Fn34168(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,c,i,e,n,f,o,p,q,r,b,d,g,s int32
var t,u,v,h,w,x,y,z int32
_=p
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
c=l-16
m.G0=c
*_i32(a,uint32(l0))=25894384
i=4
e=Fn35514(m,l0+i,l1+i)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f=0
*_i32(a,uint32(l0)+68)=f
o= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+72)=o
*_u16(a,uint32(c)+14)=uint16(f)
p=Fn35502(m,e,c+14,f,1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l0)+12)
b=int32(*_i16(a,uint32(l0)+8))
if b<0{goto e
}
d=b>>5
f:g=d-1
if g!=0{goto c
}
if b&1==0{goto c
}
s=int32(*_u8(a,uint32(e)+4))
if s&1!=0{goto g
}
a:h= *_i32(a,uint32(l1)+68)
if h!=0{goto h
}
i:m.G0=c+16
return l0
d:base.Wasm_trap_unreachable()
for{}
b:return 0
c:if d==0{goto a
}
if d<=1024{goto j
}
*_i32(a,uint32(l0)+12)=g
v=b|65504
*_u16(a,uint32(l0)+8)=uint16(v)
goto a
e:d=r
goto f
g:t=2
*_u16(a,uint32(e)+4)=uint16(t)
goto a
j:u=b&31|g<<5
*_u16(a,uint32(l0)+8)=uint16(u)
goto a
h:w= *_i32(a,uint32(h))
x= *_i32(a,uint32(w)+12)
y=m.T0[x].(func(*base.Module,int32)int32)(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+68)=y
goto i
}
func Fn34449(m*base.Module,l0 int32)int32{a:=m.M
var p,q,b,r,s,t,u,c,g,h,d,i,v,w,j,x int32
var y,z,e,k,l,f,n,A,B,o,C,D,E,F,G,H int32
var I int32
_=D
p= *_i32(a,uint32(l0))
Fn35641(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+264)
if c!=0{goto e
}
f:y= *_i32(a,uint32(l0)+276)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e= *_i32(a,uint32(l0)+280)
if e!=0{goto g
}
h:D=Fn32234(m,l0+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+12)
Fn35245(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+8)
Fn35245(m,H)
a=m.M
I=m.ExcPending
if I==0{return l0
}
a:return 0
c:r=int32(*_u8(a,uint32(b)+8))
if r!=0{goto i
}
j:Fn33742(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
i:s= *_i32(a,uint32(b))
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto j
e:g=c-4
h= *_i32(a,uint32(g))
if h!=0{goto k
}
l:Fn33742(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto f
k:d=h*28
m:i=d+c
v= *_i32(a,uint32(i-16))
if v!=0{goto n
}
o:j=d-28
if j!=0{d=j
goto m
}
goto l
n:Fn34468(m,i-28)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto o
g:k=e-4
l= *_i32(a,uint32(k))
if l!=0{goto p
}
q:Fn33742(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto h
p:f=l*28
r:n=f+e
A= *_i32(a,uint32(n-16))
if A!=0{goto s
}
b:o=f-28
if o!=0{f=o
goto r
}
goto q
s:Fn34468(m,n-28)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn34502(m*base.Module,l0 int32)int32{a:=m.M
var i,C,c,D,E,F,G,H,I,J,K,r,s,L,b,N int32
var O,P,t,e,Q,R,S,T,U,V,W,n,j,X,p,Y int32
var f,Z,aa,u,g,ab,ac,h,ad,ae,af,ag,ah,ai,o,aj int32
var d,v,w,ak,al,am,an,x,y,z,A,B,ao,k,q,l int32
i=0
C=m.G0
c=C-16
m.G0=c
*_i32(a,uint32(c)+12)=i
D= *(*int32)(unsafe.Add(a,_consts[243]))
if D==2{goto g
}
E=Fn35370(m,28250084)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{goto g
}
G=Fn34495(m,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[245]))=G
Fn34999(m,15,22369)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(c)+12)
*(*int32)(unsafe.Add(a,_consts[244]))=J
Fn35371(m,28250084)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
h:s= *(*int32)(unsafe.Add(a,_consts[245]))
if s!=0{goto j
}
b=0
k:N= *_i32(a,uint32(c)+12)
if 0<N{l=i
goto c
}
O=int32(*_u16(a,uint32(b)+4))
if l0<O{l=i
goto c
}
if uint32(l0)<=65535{goto l
}
m:if l0&-1024!=55296{goto n
}
p=1
Y=int32(*_u16(a,uint32(b)+22))
if uint32(p)<uint32(Y){d=p
goto d
}
f=p
o:Z=int32(*_u16(a,uint32(b)+30))
if uint32(Z)<=uint32(f){k=0
goto a
}
aa=int32(*_u16(a,uint32(b)+26))
if uint32(aa)<=uint32(f){d=f
goto d
}
u=f&6
if 3<=uint32(u){goto p
}
q=int32(uint32(u)>>1)
i:l=q
c:m.G0=c+16
return l
g:r= *(*int32)(unsafe.Add(a,_consts[244]))
if r<=0{goto h
}
*_i32(a,uint32(c)+12)=r
goto h
b:return 0
j:L= *_i32(a,uint32(s))
b=L
goto k
l:P= *_i32(a,uint32(b)+40)
t=int32(*_u8(a,uint32(P+int32(uint32(l0)>>8))))
if t==0{l=i
goto c
}
if int32(1)<<(uint(int32(uint32(l0)>>5)&7)%32)&t==0{l=i
goto c
}
goto m
a:q=k
goto i
d:v=0
w=d&65535
ak=int32(*_u16(a,uint32(b)+10))
if uint32(w)<=uint32(ak){k=v
goto a
}
al=int32(*_u16(a,uint32(b)+12))
if w==al|1{k=v
goto a
}
am= *_i32(a,uint32(b)+36)
an=int32(*_u16(a,uint32(b)+22))
x=int32(*_u16(a,uint32(b)+26))
if uint32(d&65535)<uint32(x){goto q
}
y=an+(d-x)
r:z=am+y&65534
A=int32(*_u16(a,uint32(z)))
B=int32(uint32(A)>>8)
if A&128==0{k=B
goto a
}
ao=int32(*_u8(a,uint32(z-1)))
k=ao<<8|B
goto a
n:e= *_i32(a,uint32(b)+32)
Q= *_i32(a,uint32(e)+4)
if uint32(l0)<=65535{goto s
}
if uint32(l0)<=1114111{goto t
}
W= *_i32(a,uint32(e)+12)
n=W-1
e:j=int32(*_u16(a,uint32(Q+n<<1)))
X=int32(*_u16(a,uint32(b)+22))
if uint32(j)<uint32(X){d=j
goto d
}
if uint32(j)<64512{f=j
goto o
}
q=int32(uint32(j)>>1)&255*257
goto i
s:R= *_i32(a,uint32(e))
S=int32(*_u16(a,uint32(R+int32(uint32(l0)>>5)&134217726)))
n=S+l0&63
goto e
t:T= *_i32(a,uint32(e)+16)
if!(T<=l0){V=Fn35190(m,e,l0)
a=m.M
n=V
goto e
}
U= *_i32(a,uint32(e)+12)
n=U-2
goto e
p:g= *_i32(a,uint32(b)+32)
ab= *_i32(a,uint32(g)+4)
ac=int32(*_u16(a,uint32(b)+24))
h=l0+int32(uint32(f)>>3)-ac
if uint32(h)<=65535{goto u
}
if uint32(h)<=1114111{goto v
}
ai= *_i32(a,uint32(g)+12)
o=ai-1
f:aj=int32(*_u16(a,uint32(ab+o<<1)))
d=aj
goto d
u:ad= *_i32(a,uint32(g))
ae=int32(*_u16(a,uint32(ad+int32(uint32(h)>>5)&134217726)))
o=ae+h&63
goto f
v:af= *_i32(a,uint32(g)+16)
if!(af<=h){ah=Fn35190(m,g,h)
a=m.M
o=ah
goto f
}
ag= *_i32(a,uint32(g)+12)
o=ag-2
goto f
q:y=d
goto r
}
func Fn34728(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,u,v,w,x,j,y,d,z,b,e,A,B int32
var C,f,D,E,F,G,k,H,I,l,n,J,c,g,h,K int32
var L,N,i,O,P,Q,o,p,R,S int32
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
if l1==0{goto a
}
t= *_i32(a,uint32(l1))
switch t-3{case 0,3:goto a
default:}
u= *_i32(a,uint32(l1)+8)
Fn34728(m,l0,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l1)+12)
Fn34728(m,l0,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
j= *_i32(a,uint32(l1))
if j==8{goto f
}
l=j
g:if l&-2!=10{goto a
}
n= *_i32(a,uint32(l1)+112)
J= *_i32(a,uint32(n)+4)
if J==0{goto a
}
c=0
g=n
h:h=0
if c<h{i=h
goto c
}
K= *_i32(a,uint32(g)+4)
if K<=c{i=h
goto c
}
L= *_i32(a,uint32(g)+12)
N= *_i32(a,uint32(L+c<<2))
i=N
c:O= *_i32(a,uint32(i)+116)
P= *_i32(a,uint32(l1)+108)
Fn34729(m,l0,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
o=c+1
p= *_i32(a,uint32(l1)+112)
R= *_i32(a,uint32(p)+4)
if uint32(o)<uint32(R){c=o
g=p
goto h
}
a:S=m.G0
m.G0=S+32
return
e:base.Wasm_trap_unreachable()
for{}
b:return
f:y= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(y)+112)
z= *_i32(a,uint32(d)+4)
if z==0{goto a
}
b=0
i:e=0
if b<e{f=e
goto d
}
A= *_i32(a,uint32(d)+4)
if A<=b{f=e
goto d
}
B= *_i32(a,uint32(d)+12)
C= *_i32(a,uint32(B+b<<2))
f=C
d:D= *_i32(a,uint32(f)+116)
E= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(E)+108)
Fn34729(m,l0,D,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
k=b+1
H= *_i32(a,uint32(d)+4)
if uint32(k)<uint32(H){b=k
goto i
}
I= *_i32(a,uint32(l1))
l=I
goto g
}
func Fn34924(m*base.Module,l0 int32)int32{a:=m.M
var d,f,e,g,h,i,b,j,c int32
d=1
if uint32(l0)<=55295{goto d
}
if uint32(l0)<=65535{goto e
}
if 1114111<uint32(l0){b=4756
goto a
}
h=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[247])))
i=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[246])))
b=l0&31+i<<2
a:j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[246])))
if d<<(uint(j)%32)&28672!=0{goto f
}
if 22<uint32(l0-9){c=0
goto b
}
c=base.B2i32(uint32(l0-28)<4294967282)
b:return c
d:f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[246])))
b=l0&31+f<<2
goto a
e:if uint32(l0)<56320{goto g
}
e=0
h:g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[246])))
b=l0&31+g<<2
goto a
g:e=640
goto h
f:if l0==160{goto c
}
if l0==8239{goto c
}
if l0!=8199{c=d
goto b
}
c:return 0
}
func Fn35141(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,l,n,o,c,f,g,d,p,e,h,q,i,r,j int32
var s int32
var t,u int64
k=int32(*_u8(a,uint32(l1)+8))
if k==0{goto b
}
c:return
b:b=Fn34278(m,48)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b!=0{goto d
}
*_i32(a,uint32(l2))=7
goto c
a:return
d: *_i32(a,uint32(l0)+44)=65535
*_i32(a,uint32(b))=65534
n=0
*_u8(a,uint32(b)+25)=uint8(n)
o= *_i32(a,uint32(l1)+12)
c=o&15
if uint32(c)<=8{goto e
}
Fn34280(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l2))=1
*_i32(a,uint32(l0)+8)=0
return
e:f=1
*_u8(a,uint32(b)+24)=uint8(f)
t= *(*int64)(unsafe.Add(a,_consts[248]))
*_i64(a,uint32(b)+26)=t
u= *(*int64)(unsafe.Add(a,_consts[249]))
*_i64(a,uint32(b)+33)=u
g=c*12
d= *_i32(a,uint32(g)+uint32(_consts[250]))
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=d
p=int32(*_u16(a,uint32(g)+uint32(_consts[251])))
e=p<<7
*_u16(a,uint32(b)+8)=uint16(e)
*_u16(a,uint32(b)+4)=uint16(e)
*_u16(a,uint32(b)+6)=uint16(e)
h=b+26
q=Fn37997(m,h)
a=m.M
i=q+h
r=c|48
*_u8(a,uint32(i))=uint8(r)
j=0
*_u8(a,uint32(i+f))=uint8(j)
*_i32(a,uint32(b)+44)=j
return
}
func Fn35160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,b,h,i,d,j,k,l,n,e,o,D,E,F int32
var c,p,q,f,r,s,t,u,g,v,G,w,x,H,y,z int32
var I int32
A=m.G0
B=m.G4
if A-B<65536{goto d
}
C=m.G0
m.G0=C-32
b=l0+l1<<10
h= *_i32(a,uint32(b)+644)
if base.B2i32(h<0)&base.B2i32(h&15728640!=7340032)!=0{goto a
}
i= *_i32(a,uint32(b)+260)
if base.B2i32(i<0)&base.B2i32(i&15728640!=7340032)!=0{goto a
}
d=0
e:j=d+b
k= *_i32(a,uint32(j))
if base.B2i32(k<0)&base.B2i32(k&15728640!=7340032)!=0{goto a
}
l= *_i32(a,uint32(j+4))
if base.B2i32(l<0)&base.B2i32(l&15728640!=7340032)!=0{goto a
}
n=d+8
if n!=1024{d=n
goto e
}
e=0
f:o= *_i32(a,uint32(e+b))
if 0<=o{goto g
}
h:y=e+4
if y!=1024{e=y
goto f
}
z=0
i:I=m.G0
m.G0=I+32
return z
d:base.Wasm_trap_unreachable()
for{}
a:z=1
goto i
g:D=m.G0
E=m.G4
if D-E<65536{goto j
}
F=m.G0
m.G0=F-32
c=l0+int32(uint32(o)>>24)<<10
p= *_i32(a,uint32(c)+644)
if base.B2i32(p<0)&base.B2i32(p&15728640!=7340032)!=0{goto b
}
q= *_i32(a,uint32(c)+260)
if base.B2i32(q<0)&base.B2i32(q&15728640!=7340032)!=0{goto b
}
f=0
k:r=f+c
s= *_i32(a,uint32(r))
if base.B2i32(s<0)&base.B2i32(s&15728640!=7340032)!=0{goto b
}
t= *_i32(a,uint32(r+4))
if base.B2i32(t<0)&base.B2i32(t&15728640!=7340032)!=0{goto b
}
u=f+8
if u!=1024{f=u
goto k
}
g=0
l:v= *_i32(a,uint32(g+c))
if 0<=v{goto m
}
c:w=g+4
if w!=1024{g=w
goto l
}
x=0
n:H=m.G0
m.G0=H+32
if x!=0{goto a
}
goto h
j:base.Wasm_trap_unreachable()
for{}
b:x=1
goto n
m:G=Fn35160(m,l0,int32(uint32(v)>>24))
a=m.M
if G!=0{goto b
}
goto c
goto c
}
func Fn35271(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,e,f,h,v,i,j,k,l,n,o,p,b,c,q,w int32
var r,x,s,y,t,z,d,A,B,C,D,u int32
if l2<=0{}else{g=l2&7
if g==0{n=l0
o=l1
p=l2
}else{e=l0
f=l1
h=g
for{v=int32(*_u8(a,uint32(e)))
*_u16(a,uint32(f))=uint16(v)
i=f+2
j=1
k=e+j
l=h-j
if l!=0{e=k
f=i
h=l
continue
}
break
break
}
n=k
o=i
p=l2& -8
}
if uint32(l2)<8{}else{b=n
c=o
q=p+8
for{w=int32(*_u8(a,uint32(b)))
*_u16(a,uint32(c))=uint16(w)
r=2
x=int32(*_u8(a,uint32(b+1)))
*_u16(a,uint32(c+r))=uint16(x)
s=4
y=int32(*_u8(a,uint32(b+r)))
*_u16(a,uint32(c+s))=uint16(y)
t=6
z=int32(*_u8(a,uint32(b+3)))
*_u16(a,uint32(c+t))=uint16(z)
d=8
A=int32(*_u8(a,uint32(b+s)))
*_u16(a,uint32(c+d))=uint16(A)
B=int32(*_u8(a,uint32(b+5)))
*_u16(a,uint32(c+10))=uint16(B)
C=int32(*_u8(a,uint32(b+t)))
*_u16(a,uint32(c+12))=uint16(C)
D=int32(*_u8(a,uint32(b+7)))
*_u16(a,uint32(c+14))=uint16(D)
u=q-d
if d<u{b=b+d
c=c+16
q=u
continue
}
break
break
}
}
}
return
}
func Fn35337(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,g,e,f,i,l,n,h,j,c,o,p,q,r,s int32
var t,u,b int32
if 0<=l1{g=l1
e=l1
goto b
}
d=Fn37997(m,l0)
a=m.M
if 0<=d{goto e
}
k=Fn37997(m,l0)
a=m.M
g=d
e=k
b:if 3<uint32(e-5){goto c
}
f=l0
i=e
f:l=int32(*_i8(a,uint32(f)))
if base.B2i32(uint32((l&223-65)&255)<26)==0{goto g
}
h:h=1
j=i-h
if j!=0{f=f+h
i=j
goto f
}
b=h
a:return b
c:c=0
if g!=4{b=c
goto a
}
o=int32(*_u8(a,uint32(l0)))
if 9<uint32((o-48)&255){b=c
goto a
}
p=int32(*_i8(a,uint32(l0)+1))
if base.B2i32(uint32((p&223-65)&255)<26)==0{goto i
}
j:r=int32(*_i8(a,uint32(l0)+2))
if base.B2i32(uint32((r&223-65)&255)<26)==0{goto k
}
l:t=int32(*_i8(a,uint32(l0)+3))
if base.B2i32(uint32((t&223-65)&255)<26)==0{goto m
}
d:b=1
goto a
e:g=d
e=d
goto b
g:n=int32(*_u8(a,uint32(f)))
if 9<uint32((n-48)&255){goto c
}
goto h
i:q=int32(*_u8(a,uint32(l0)+1))
if 9<uint32((q-48)&255){b=c
goto a
}
goto j
k:s=int32(*_u8(a,uint32(l0)+2))
if 9<uint32((s-48)&255){b=c
goto a
}
goto l
m:u=int32(*_u8(a,uint32(l0)+3))
if 9<uint32((u-48)&255){b=c
goto a
}
goto d
goto d
}
func Fn35425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,n,d,h,o,i,y,z,A,B,j,C,k,b int32
var D,p,q,e,r,l,E,f,g,s,c,t,u,F int32
_=E
v=m.G0
w=m.G4
if v-w<65536{goto b
}
x=m.G0
m.G0=x-32
n= *_i32(a,uint32(l0)+24)
if n==0{goto c
}
i=n
d:y= *_i32(a,uint32(i))
z= *_i32(a,uint32(y)+8)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
u=A
f:F=m.G0
m.G0=F+32
return u
b:base.Wasm_trap_unreachable()
for{}
g:if l1<=1114111{goto h
}
t=0
i:u=t
goto f
c:d=l0
j:h= *_i32(a,uint32(d)+48)
if h==0{goto g
}
o= *_i32(a,uint32(h)+28)
if o==0{d=h+4
goto j
}
i=o
goto d
e:return 0
h:j= *_i32(a,uint32(d)+8)
C= *_i32(a,uint32(j))
if l1<C{c=0
goto a
}
k= *_i32(a,uint32(d)+16)
b=k-1
if k<2{c=b
goto a
}
D= *_i32(a,uint32(j+k<<2-8))
if D<=l1{c=b
goto a
}
p=int32(uint32(b)>>1)
if p==0{c=b
goto a
}
q=0
e=p
r=b
k:l= *_i32(a,uint32(j+e<<2))
E=base.B2i32(l1<l)
if l1<l{goto l
}
f=e
m:if l1<l{goto n
}
g=r
o:s=int32(uint32(f+g)>>1)
if f!=s{q=f
e=s
r=g
goto k
}
c=g
a:t=c&1
goto i
l:f=q
goto m
n:g=e
goto o
}
func Fn35960(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,h,i,d,j,k,l,n,o,c,p,q,r int32
var s int32
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[252])))
if f&1!=0{goto c
}
d:if l0!=0{goto e
}
Fn37790(m,9260851,9123806,103,8886809)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn36001(m,1,9758246,0)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return 0
f:Fn37790(m,9260470,9123806,106,8886809)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260256,9123806,105,8886809)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560263,9123806,104,8886809)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0))
i=int32(*_u16(a,uint32(h)+48))
if i!=2{goto h
}
if l1==0{goto g
}
if l2==0{goto f
}
d=0
j= *_i32(a,uint32(l2)+28)
k= *_i32(a,uint32(l2)+24)
if j==k{c=d
goto b
}
*_i32(a,uint32(b))=b+12
l=Fn36063(m,l2,8389922,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto i
}
o= *_i32(a,uint32(b)+12)
c=o
b:m.G0=b+16
return c
i: *_i32(a,uint32(l0)+4)= -4
c=d
goto b
}
func Fn36104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,n,i,c,o,d,e,p,j,k,f,g,b,q,l,r int32
var s,t,u int32
h=0
if l0!=0{goto d
}
Fn37790(m,9260885,9130324,180,8700980)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9560313,9130324,181,8700980)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:n=int32(*_u16(a,uint32(l0)))
if n!=3{goto e
}
if l1==0{goto a
}
i=l0+8
c= *_i32(a,uint32(l0)+8)
if c==0{f=i
g=h
goto c
}
o= *_i32(a,uint32(c))
if l2<o{goto f
}
j=c
k=i
g:f=k
g=j
c:b=Fn36086(m,20)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if b==0{goto a
}
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l2
*_i32(a,uint32(f))=b
l= *_i32(a,uint32(l1))
if l!=0{goto h
}
a:return
f:d=c
i:e= *_i32(a,uint32(d)+16)
if e!=0{goto j
}
f=d+16
g=h
goto c
k:j=e
k=d+16
goto g
j:p= *_i32(a,uint32(e))
if l2<p{d=e
goto i
}
goto k
b:return
h:r=m.T0[l].(func(*base.Module,int32,int32)int32)(m,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<0{goto a
}
goto a
goto a
}
func Fn36122(m*base.Module,l0 int32)int32{a:=m.M
var f,d,g,j,k,b,l,n,y,z,A,B,C,D,E,F int32
var c,h,o,p,q,r,s,i,t,u,G,v,w,x,e,H int32
var I int32
f=0
d= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
if uint32(g)<=uint32(d){e=f
goto a
}
j=g-d
k=j&7
if uint32(d-g)<=4294967288{goto b
}
r=d
s=f
c:i=r
t=s
u=k
d:G=int32(*_u8(a,uint32(i)))
v=G+t*997
w=1
x=u-w
if x!=0{i=i+w
t=v
u=x
goto d
}
e=v
a:H=int32(*_u16(a,uint32(l0)))
I= *_i32(a,uint32(l0)+4)
return H+(I+(int32(uint32(e)>>5)+e))
b:b=d
l=f
n=j& -8
e:y=int32(*_u8(a,uint32(b+7)))
z=int32(*_u8(a,uint32(b+6)))
A=int32(*_u8(a,uint32(b+5)))
B=int32(*_u8(a,uint32(b+4)))
C=int32(*_u8(a,uint32(b+3)))
D=int32(*_u8(a,uint32(b+2)))
E=int32(*_u8(a,uint32(b+1)))
F=int32(*_u8(a,uint32(b)))
c=997
h=y+(z+(A+(B+(C+(D+(E+(F+l*c)*c)*c)*c)*c)*c)*c)*c
o=8
p=b+o
q=n-o
if q!=0{b=p
l=h
n=q
goto e
}
if k==0{e=h
goto a
}
r=p
s=h
goto c
}
func Fn36520(m*base.Module,l0 int32){a:=m.M
var l,b,g,e,n,o,p,q,h,r,i,j,f,s,t,u int32
var v,k,w,c int32
var d int64
_,_=o,t
l=m.G0
b=l-32
m.G0=b
g= *_i32(a,uint32(l0)+20)
if g==0{goto c
}
r= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+16)
if uint32(r)<uint32(i-1){goto a
}
j=i+8
f=Fn38025(m,g,j<<2)
a=m.M
*_i32(a,uint32(l0)+20)=f
if f==0{goto d
}
k=f
e:w= *_i32(a,uint32(l0)+16)
c=k+w<<2
d=0
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
*_i32(a,uint32(l0)+16)=j
a:m.G0=b+32
return
c:e=Fn38022(m,4)
a=m.M
*_i32(a,uint32(l0)+20)=e
if e!=0{goto f
}
*_i32(a,uint32(b))=9555537
n= *(*int32)(unsafe.Add(a,_consts[162]))
o=Fn37939(m,n,9742251,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l0)+20)
h=q
g: *_i32(a,uint32(h))=0
*_i64(a,uint32(l0)+12)=4294967296
goto a
f:h=e
goto g
b:return
d: *_i32(a,uint32(b)+16)=9555537
s= *(*int32)(unsafe.Add(a,_consts[162]))
t=Fn37939(m,s,9742251,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+20)
k=v
goto e
}
func Fn36627(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,n,e,d,o,g,b,h,z,i,p,A,q,r,s,B int32
var j,f,k,t,C,u,v,D,E,w,x,y,F,l int32
c=0
if l0==c{l=c
goto a
}
n=l1*20
e=Fn38022(m,n)
a=m.M
if e==0{l=c
goto a
}
d=c
o=n
g=c
d:b=d+e
h=l0+d
z= *_i32(a,uint32(h))
*_i32(a,uint32(b))=z
i=0
*_u8(a,uint32(b+16))=uint8(i)
*_i32(a,uint32(b+12))=i
p=8
A= *_i32(a,uint32(h+p))
*_i32(a,uint32(b+p))=A
q=4
r=h+q
s= *_i32(a,uint32(r))
B=Fn37997(m,s)
a=m.M
j=B+1
f=Fn38022(m,j)
a=m.M
if f==i{goto b
}
if j==0{goto b
}
base.MemoryCopy(m,f,s,j)
b: *_i32(a,uint32(b+q))=f
if f==0{goto e
}
D= *_i32(a,uint32(r))
E=Fn37997(m,D)
a=m.M
w=1
x=E+o+w
y=g+w
if l1!=y{d=d+20
o=x
g=y
goto d
}
F= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=F+x
l=e
a:return l
e:if d!=0{goto f
}
c:Fn38023(m,e)
a=m.M
return 0
f:k=b-16
t=g+1
g:C= *_i32(a,uint32(k))
Fn38023(m,C)
a=m.M
u=1
v=t-u
if u<v{k=k-20
t=v
goto g
}
goto c
goto c
}
func Fn36857(m*base.Module)int32{a:=m.M
var i,Q,e,j,R,u,v,f,k,l,w,E,F,G,x,y int32
var g,n,o,z,H,I,J,p,b,S,q,T,A,c,r,U int32
var B,C,h,s,t,D,K,L,N,O,V,P,W,X,Y,Z int32
var d int32
_,_=W,Y
i=0
Q=m.G0
e=Q-16
m.G0=e
j=Fn14212(m,i,i)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
u=j
v=9324597
h:f=int32(*_u8(a,uint32(u)))
k=int32(*_u8(a,uint32(v)))
if f==k{E=f
goto c
}
if uint32((f-65)&255)<26{goto i
}
l=f
j:if uint32((k-65)&255)<26{goto k
}
w=k
l:if l==w{E=l
goto c
}
G=l-w
m:if G==0{d=i
goto a
}
x=j
y=9174115
n:g=int32(*_u8(a,uint32(x)))
n=int32(*_u8(a,uint32(y)))
if g==n{H=g
goto d
}
if uint32((g-65)&255)<26{goto o
}
o=g
p:if uint32((n-65)&255)<26{goto q
}
z=n
r:if o==z{H=o
goto d
}
J=o-z
s:if J==0{d=i
goto a
}
p= -1
b=Fn37853(m,1,j)
a=m.M
if b==0{d=p
goto a
}
S= *_i32(a,uint32(b))
if S!=0{goto t
}
q=9272088
u:if q==0{goto v
}
T=Fn37997(m,q)
a=m.M
A=T+1
c=Fn38022(m,A)
a=m.M
if c==0{goto e
}
if A==0{goto e
}
base.MemoryCopy(m,c,q,A)
e:if base.B2i32(b!=0)&base.B2i32(b!=26797160)&base.B2i32(b!=26797184)&base.B2i32(b!=28255296)&base.B2i32(b!=28255320)!=0{goto w
}
x:if c==0{d=p
goto a
}
r= -880
y:U= *_i32(a,uint32(r)+uint32(_consts[253]))
B=c
C=U
z:h=int32(*_u8(a,uint32(B)))
s=int32(*_u8(a,uint32(C)))
if h==s{K=h
goto f
}
if uint32((h-65)&255)<26{goto A
}
t=h
B:if uint32((s-65)&255)<26{goto C
}
D=s
D:if t==D{K=t
goto f
}
N=t-D
E:if N!=0{goto F
}
Fn38023(m,c)
a=m.M
V= *_i32(a,uint32(r)+uint32(_consts[254]))
d=V
a:m.G0=e+16
return d
b:return 0
G:G=0
goto m
c:F=1
if E!=0{u=u+F
v=v+F
goto h
}
goto G
i:l=f|32
goto j
k:w=k|32
goto l
H:J=0
goto s
d:I=1
if H!=0{x=x+I
y=y+I
goto n
}
goto H
o:o=g|32
goto p
q:z=n|32
goto r
t:q=9370927
goto u
v:if base.B2i32(b!=0)&base.B2i32(b!=26797160)&base.B2i32(b!=26797184)&base.B2i32(b!=28255296)&base.B2i32(b!=28255320)!=0{goto I
}
J:d=p
goto a
I:Fn38023(m,b)
a=m.M
goto J
w:Fn38023(m,b)
a=m.M
goto x
g: *_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e))=j
P= *(*int32)(unsafe.Add(a,_consts[162]))
W=Fn36870(m,P,9585594,e)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y=Fn37942(m,10,P)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
Fn38023(m,c)
a=m.M
d=p
goto a
K:N=0
goto E
f:L=1
if K!=0{B=B+L
C=C+L
goto z
}
goto K
A:t=h|32
goto B
C:D=s|32
goto D
F:O=r+8
if O!=0{r=O
goto y
}
goto g
goto g
}
func Fn36947(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var o,p,q,b,ac,ad,ae,af,r,ag,ah,ai,c,s,k,aj int32
var t,ak,u,v,al,am,an,ao,w,e,x,y,l,z,A,f int32
var B,C,D,E,F,G,H,I,J,K,L,g,N,h,O,P int32
var ap,Q,R,S,T,aq,d,i,ar,as,U,at,au,V,av,aw int32
var ax,W,ay,az,aA,X,aB,aC,Y,aD,aE,aF,aG,aH int32
var j,aI,n,aJ,aK,aL,Z,aa,ab,aM int64
o=0
p=m.G0
q= -64
b=(p-192)&q
m.G0=b
j=0
*_i64(a,uint32(b)+84)=j
*_i64(a,uint32(b)+92)=j
*_i32(a,uint32(b)+100)=o
*_u8(a,uint32(b)+144)=uint8(o)
*_i64(a,uint32(b)+120)=j
ac= *_i32(a,uint32(l3+16))
*_i32(a,uint32(b)+104)=ac
aI= *_i64(a,uint32(l3+20))
*_i64(a,uint32(b)+108)=aI
ad= *_i32(a,uint32(l3+28))
*_i32(a,uint32(b)+116)=ad
ae= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+64)=ae&67108863
af= *_i32(a,uint32(l3+3))
*_i32(a,uint32(b)+68)=int32(uint32(af)>>2)&67108611
r=6
ag= *_i32(a,uint32(l3+r))
*_i32(a,uint32(b)+72)=int32(uint32(ag)>>4)&67092735
ah= *_i32(a,uint32(l3+9))
*_i32(a,uint32(b)+76)=int32(uint32(ah)>>(uint(r)%32))&66076671
ai= *_i32(a,uint32(l3+12))
*_i32(a,uint32(b)+80)=int32(uint32(ai)>>8)&1048575
c=b-q
Fn36945(m,c,l1,l2)
a=m.M
n= *_i64(a,uint32(c+56))
if n!=j{s=c- -64
k=base.I32_wrap_i64(n)
aj=1
*_u8(a,uint32(s+k))=uint8(aj)
if 15<uint64(n+1){}else{t=15-k
if t==0{}else{base.MemoryFill(m,c+k+65,int32(0),t)
}
}
ak=1
*_u8(a,uint32(c+80))=uint8(ak)
Fn36951(m,c,s,16)
a=m.M
}else{}
u=52
aJ=int64(*_u32(a,uint32(c+u)))
aK=int64(*_u32(a,uint32(c+48)))
aL=int64(*_u32(a,uint32(c+44)))
v=20
al= *_i32(a,uint32(c+v))
am= *_i32(a,uint32(c+36))
an= *_i32(a,uint32(c+32))
ao= *_i32(a,uint32(c+28))
w= *_i32(a,uint32(c+24))
e=26
x=ao+int32(uint32(w)>>(uint(e)%32))
y=an+int32(uint32(x)>>(uint(e)%32))
l=am+int32(uint32(y)>>(uint(e)%32))
z=5
A=al+int32(uint32(l)>>(uint(e)%32))*z
f=67108863
B=A&f
C=B+z
D=w&f+int32(uint32(A)>>(uint(e)%32))
E=int32(uint32(C)>>(uint(e)%32))+D
F=x&f
G=int32(uint32(E)>>(uint(e)%32))+F
H=y&f
I=int32(uint32(G)>>(uint(e)%32))+H
J=int32(uint32(I)>>(uint(e)%32))+l&f
K=J-67108864
L=31
g=K>>(uint(L)%32)
N=int32(uint32(K)>>(uint(L)%32))-1
h=N&f
O=g&D|h&E
P=O<<(uint(e)%32)|(h&C|g&B)
ap= *_i32(a,uint32(c+40))
Q=P+ap
*_i32(a,uint32(b+48))=Q
R=g&F|h&G
Z=base.I64_extend_i32_u(base.B2i32(uint32(Q)<uint32(P)))+(aL+base.I64_extend_i32_u(int32(uint32(O)>>6)|R<<(uint(v)%32)))
*_u32(a,uint32(b+u))=uint32(Z)
S=g&H|h&I
aa=32
ab=aK+base.I64_extend_i32_u(S<<14|int32(uint32(R)>>12))+int64(uint64(Z)>>(uint(aa)%64))
*_u32(a,uint32(b+56))=uint32(ab)
aM=aJ+base.I64_extend_i32_u((N&J|g&l)<<8|int32(uint32(S)>>18))+int64(uint64(ab)>>(uint(aa)%64))
*_u32(a,uint32(b+60))=uint32(aM)
Fn37037(m,c,88)
a=m.M
T=0
aq=m.G0
d=aq-16
*_i32(a,uint32(d)+12)=l0
*_i32(a,uint32(d)+8)=b+48
*_u16(a,uint32(d)+6)=uint16(T)
i=T
for{ar=int32(*_u16(a,uint32(d)+6))
as= *_i32(a,uint32(d)+12)
U=as+i
at=int32(*_u8(a,uint32(U)))
au= *_i32(a,uint32(d)+8)
V=au+i
av=int32(*_u8(a,uint32(V)))
aw=ar|(at^av)
*_u16(a,uint32(d)+6)=uint16(aw)
ax=int32(*_u16(a,uint32(d)+6))
W=1
ay=int32(*_u8(a,uint32(U+W)))
az=int32(*_u8(a,uint32(V+W)))
aA=ax|(ay^az)
*_u16(a,uint32(d)+6)=uint16(aA)
X=i+2
if X!=16{i=X
continue
}
break
break
}
aB=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(aB)
aC=int32(*_u16(a,uint32(d)+6))
Y=1
aD=aC-Y
*_u16(a,uint32(d)+6)=uint16(aD)
aE=int32(*(*uint16)(unsafe.Add(a,_consts[255])))
aF=int32(*_u16(a,uint32(d)+6))
aG=int32(uint32(aE)>>2)^int32(uint32(aF)>>15)
*_u16(a,uint32(d)+6)=uint16(aG)
aH=int32(*_u16(a,uint32(d)+6))
m.G0=p
return aH-Y
}
func Fn36948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,d,l,e,f,n,g,o,p,h,i,j,q,r,s int32
var t int32
var c int64
b=0
k= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=k&67108863
d=4
l= *_i32(a,uint32(l1+3))
*_i32(a,uint32(l0+d))=int32(uint32(l)>>2)&67108611
e=8
f=6
n= *_i32(a,uint32(l1+f))
*_i32(a,uint32(l0+e))=int32(uint32(n)>>(uint(d)%32))&67092735
g=12
o= *_i32(a,uint32(l1+9))
*_i32(a,uint32(l0+g))=int32(uint32(o)>>(uint(f)%32))&66076671
p= *_i32(a,uint32(l1+g))
h=20
c=0
*_i64(a,uint32(l0+h))=c
i=28
*_i64(a,uint32(l0+i))=c
*_i32(a,uint32(l0+36))=b
j=16
*_i32(a,uint32(l0+j))=int32(uint32(p)>>(uint(e)%32))&1048575
q= *_i32(a,uint32(l1+j))
*_i32(a,uint32(l0+40))=q
r= *_i32(a,uint32(l1+h))
*_i32(a,uint32(l0+44))=r
s= *_i32(a,uint32(l1+24))
*_i32(a,uint32(l0+48))=s
t= *_i32(a,uint32(l1+i))
*_u8(a,uint32(l0+80))=uint8(b)
*_i64(a,uint32(l0+56))=c
*_i32(a,uint32(l0+52))=t
return b
}
func Fn37227(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,x,y,z,A,i,j,B,f,c,C,k,l,g,n,o int32
var p,D,b,q,d,r,E,s,e,t,F,G,H,h,I,u int32
var J,v,K,L,N,O,P,Q,R,S,T int32
_=L
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
m.G0=y-32
z= *_i32(a,uint32(l0)+84)
if z==0{goto b
}
A= *_i32(a,uint32(l3)+72)
if A==0{goto b
}
i= *_i32(a,uint32(l3)+68)
if i==0{goto i
}
f=i
j:c=Fn37137(m,l0,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=9357749
l=0
if c==l{goto d
}
g=Fn37997(m,k)
a=m.M
if g<=0{goto k
}
n=int32(*_u8(a,uint32(c)))
if n==0{goto d
}
o=0
if o<g{goto l
}
p=o
m:D=int32(*(*uint8)(unsafe.Add(a,_consts[256])))
b=c
q=n
n:if q&255!=D{goto f
}
if b==k{goto o
}
d=0
p:r=int32(*_u8(a,uint32(b+d)))
E=int32(*_u8(a,uint32(d)+uint32(_consts[256])))
if r!=E{goto f
}
if d==p-1{goto q
}
if r!=0{d=d+1
goto p
}
e=b
c:if e!=0{goto r
}
G= *_i32(a,uint32(l0)+84)
H= *_i32(a,uint32(G)+32)
h=Fn15377(m,H,f,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if h==0{goto e
}
u= *_i32(a,uint32(l0)+84)
if u!=0{goto s
}
Fn15359(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e:O= *_i32(a,uint32(l3)+68)
if O!=f{goto t
}
g:if c==0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[R].(func(*base.Module,int32))(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:T=m.G0
m.G0=T+32
return
h:base.Wasm_trap_unreachable()
for{}
s:L=Fn15399(m,u,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto e
u:v=0
Fn37099(m,l0,v,l2,9756104,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
i:j=Fn37138(m,l0,l2,8939413,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==0{goto u
}
f=j
goto j
a:return
d:e=l
goto c
k:e=c
goto c
l:p=g
goto m
f:s=int32(*_u8(a,uint32(b)+1))
if s!=0{b=b+1
q=s
goto n
}
goto d
o:e=b
goto c
q:e=b
goto c
r:t=0
Fn37099(m,l0,t,l2,9726014,t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto e
t:P= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[P].(func(*base.Module,int32))(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto g
goto g
}
func Fn37250(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,L,N,x,O,d,P,Q,y,k,l,z,R,A,i,B int32
var j,e,C,f,n,o,D,S,E,g,p,q,r,s,F,T int32
var G,H,U,I,V,t,u,v,w,J,W,K,h,X,Y,Z int32
var aa,c int32
b=0
if l2==b{c=b
goto a
}
L= *_i32(a,uint32(l2)+4)
if L!=1{c=b
goto a
}
N= *_i32(a,uint32(l2)+12)
if N!=0{goto i
}
d= *_i32(a,uint32(l3)+12)
if d==0{goto j
}
Q=int32(*_u8(a,uint32(d)))
if Q!=120{goto f
}
y=8792038
if d==y{goto k
}
if d==0{goto l
}
k=d
l=y
m:z=int32(*_u8(a,uint32(k)))
R=int32(*_u8(a,uint32(l)))
if z!=R{goto n
}
A=1
if z!=0{k=k+A
l=l+A
goto m
}
i=1
e:if i!=0{c=b
goto a
}
f:B= *_i32(a,uint32(l2)+48)
if B!=0{goto o
}
p:U= *_i32(a,uint32(l3)+12)
I=Fn15433(m,l2,U)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
if I!=0{goto q
}
r:X= *_i32(a,uint32(l3)+8)
Y= *_i32(a,uint32(l3)+12)
Z=Fn15353(m,l2,X,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto g
}
c=Z
a:return c
i:x=0
Fn37099(m,l0,x,l1,9795416,x)
a=m.M
O=m.ExcPending
if O==0{return 0
}
g:return 0
j:P= *_i32(a,uint32(l2)+36)
if P!=0{goto f
}
c=b
goto a
k:i=1
goto e
l:i=0
goto e
n:i=0
goto e
o:j=B
s:e= *_i32(a,uint32(j)+12)
C=0
f= *_i32(a,uint32(l3)+12)
if base.B2i32(e==C)==base.B2i32(f!=C){goto h
}
if e!=f{goto t
}
u:p= *_i32(a,uint32(j)+8)
q= *_i32(a,uint32(l3)+8)
if p==q{goto b
}
if p==0{goto b
}
if q==0{goto b
}
r=p
s=q
v:F=int32(*_u8(a,uint32(r)))
T=int32(*_u8(a,uint32(s)))
if F!=T{goto b
}
G=1
if F!=0{r=r+G
s=s+G
goto v
}
b:return 0
h:H= *_i32(a,uint32(j))
if H!=0{j=H
goto s
}
goto p
t:if e==f{goto w
}
if e==0{goto x
}
if f==0{goto y
}
n=e
o=f
z:D=int32(*_u8(a,uint32(n)))
S=int32(*_u8(a,uint32(o)))
if D!=S{goto A
}
E=1
if D!=0{n=n+E
o=o+E
goto z
}
g=1
c:if g==0{goto h
}
goto u
w:g=1
goto c
x:g=0
goto c
y:g=0
goto c
A:g=0
goto c
q:t= *_i32(a,uint32(I)+8)
u= *_i32(a,uint32(l3)+8)
if t==u{goto B
}
if t==0{goto C
}
if u==0{goto D
}
v=t
w=u
E:J=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(w)))
if J!=W{goto F
}
K=1
if J!=0{v=v+K
w=w+K
goto E
}
h=1
d:if h!=0{c=b
goto a
}
goto r
B:h=1
goto d
C:h=0
goto d
D:h=0
goto d
F:h=0
goto d
}
func Fn37283(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,aj,ak,B,g,al,h,am,an,ao,ap,aq,k,ar,as,l int32
var C,n,D,E,i,e,f,d,F,G,H,I,J,K,o,L int32
var N,p,O,P,q,Q,R,S,T,r,s,t,u,U,V,v int32
var W,X,Y,b,Z,w,aa,at,au,av,aw,ax,ay,ab,x,y int32
var ac,az,c,ad,z,aA,ae,A,af,ag,j int32
var ah int64
ai=m.G0
aj=m.G4
if ai-aj<65536{goto k
}
ak=m.G0
B=16
g=ak-B
m.G0=g
al= *(*int32)(unsafe.Add(a,_consts[257]))
h=m.T0[al].(func(*base.Module,int32)int32)(m,B)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if h==0{goto l
}
ah=0
*_i64(a,uint32(h)+8)=ah
*_i64(a,uint32(h))=ah
aq= *_i32(a,uint32(l0))
k=Fn37163(m,aq,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(h))=k
*_i32(a,uint32(g)+12)=k
Fn15181(m,k,23571,l0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(g)+8)=l0
l= *_i32(a,uint32(l0))
if l!=0{goto m
}
n:i=0
f:if i==0{goto g
}
e=i
o:if e==0{goto c
}
f= *_i32(a,uint32(e)+172)
if f==0{goto c
}
d=0
if f==d{c=d
goto a
}
if l1==0{c=d
goto a
}
F= *_i32(a,uint32(f)+4)
if F==0{c=d
goto a
}
G= *_i32(a,uint32(f)+16)
H=base.I32_rotl(G,int32(15))
I=G^15104
J=int32(*_u8(a,uint32(l1)))
if J!=0{goto p
}
q=I
Q=H
q:R= *_i32(a,uint32(f))
S=q*81
T=7
r=5
s=base.I32_rotl(S+base.I32_rotl(Q+q*9,T)*r,T)*r
t=s^S+base.I32_rotl(s,int32(14))
u=t^s+base.I32_rotl(t,int32(26))
U=u^t+base.I32_rotl(u,r)
V=U^u+base.I32_rotl(U,int32(24))
v=F-1
W=V&v
X=R+W*20
Y= *_i32(a,uint32(X))
if Y==0{c=d
goto a
}
b=X
Z=Y
w=0
r:if Z!=V|-2147483648{goto d
}
aa= *_i32(a,uint32(b)+4)
at= *_i32(a,uint32(f)+12)
if at==0{goto e
}
if l1!=aa{goto e
}
au= *_i32(a,uint32(b)+8)
if au!=0{goto e
}
av= *_i32(a,uint32(b)+12)
if av==0{goto h
}
e:aw=Fn37990(m,aa,l1)
a=m.M
if aw!=0{goto d
}
ax= *_i32(a,uint32(b)+8)
if ax!=0{goto d
}
ay= *_i32(a,uint32(b)+12)
if ay==0{goto h
}
d:ab=w+(W+1)
if ab&v!=0{goto s
}
x=R
t:y= *_i32(a,uint32(x))
if y==0{c=d
goto a
}
ac=w+1
if uint32(ac)<=uint32((ab-y)&v){b=x
Z=y
w=ac
goto r
}
c=d
a:if c==0{goto c
}
ad= *_i32(a,uint32(c)+4)
if ad!=0{z=ad
goto u
}
c:z=0
u:if z!=0{goto v
}
w:if e!=0{goto x
}
i:j=0
j:if j!=0{e=j
goto o
}
g:m.G0=g+16
return h
k:base.Wasm_trap_unreachable()
for{}
b:return 0
l:an= *(*int32)(unsafe.Add(a,_consts[258]))
ao= *(*int32)(unsafe.Add(a,_consts[259]))
m.T0[ao].(func(*base.Module,int32,int32,int32))(m,an,9722269,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto g
m:C= *_i32(a,uint32(l)+8)
if C!=0{i=C
goto f
}
n=l
y:D= *_i32(a,uint32(n)+4)
if D!=0{i=D
goto f
}
E= *_i32(a,uint32(n))
if E!=0{n=E
goto y
}
goto n
p:K=J
o=l1+1
L=I
N=H
z:p=(L+K&255)*9
O=base.I32_rotl(p+N,int32(7))*5
P=int32(*_u8(a,uint32(o)))
if P!=0{K=P
o=o+1
L=p
N=O
goto z
}
q=p
Q=O
goto q
A:az= *_i32(a,uint32(b)+16)
c=az
goto a
h:goto A
s:x=b+20
goto t
v:Fn15181(m,z,23572,g+8)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
goto w
x:ae= *_i32(a,uint32(e)+8)
if ae!=0{j=ae
goto j
}
A=e
B:af= *_i32(a,uint32(A)+4)
if af!=0{j=af
goto j
}
ag= *_i32(a,uint32(A))
if ag!=0{A=ag
goto B
}
goto i
goto i
}
func Fn37488(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,g,t,u,d,v,e,h,w,x,b,i,j,y int32
var z,k,l,A,n,B,C,o,p,D,f,c,E int32
var F,G int64
_=B
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
g= -1
t=int32(*_u8(a,uint32(l0)+40))
if t!=0{f=g
goto b
}
u= *_i32(a,uint32(l0)+36)
if u==3{goto h
}
v= *_i32(a,uint32(l0)+32)
if v!=0{goto i
}
h= *_i32(a,uint32(l0))
if h==0{goto c
}
w=Fn37488(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
if 0<=w{goto c
}
b=l0+12
i= *_i32(a,uint32(l0))
if i==0{goto j
}
j=Fn37471(m,i)
a=m.M
if b==0{goto e
}
y= *_i32(a,uint32(j))
*_i32(a,uint32(b))=y
z= *_i32(a,uint32(j)+4)
k=z
k: *_i32(a,uint32(b)+4)=k
e:c= -1
a:E=m.G0
m.G0=E+32
return c
g:base.Wasm_trap_unreachable()
for{}
b:c=f
goto a
h:d=l0+12
if d!=0{goto l
}
m:c= -1
goto a
l: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=23
goto m
f:o=0
*_u16(a,uint32(l0)+52)=uint16(o)
p=l0+12
if p!=0{goto n
}
o: *_i64(a,uint32(l0)+56)=0
D= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=D+1
f=o
goto b
i:F= *_i64(a,uint32(l0)+24)
if F&64!=0{goto f
}
e=l0+12
if e!=0{goto p
}
q:c= -1
goto a
p: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=29
goto q
c:l=0
G=Fn37455(m,l0,l,0,l)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
if 0<=G{goto f
}
n= *_i32(a,uint32(l0))
if n==0{f=g
goto b
}
B=Fn37456(m,n)
a=m.M
C=m.ExcPending
if C==0{c= -1
goto a
}
d:return 0
j:if b==0{goto e
}
*_i32(a,uint32(b))=18
k=0
goto k
n: *_i64(a,uint32(p))=0
goto o
}
func Fn37628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{o:=m.M
var e,b,f,g,a,h,i,j,k,l,c,n,d int32
e=l4& -4
if e==0{goto b
}
b=0
c:f=l1+b
g=l3+b
a= *(*int32)(unsafe.Add(o,uint32(g)))
if a&-67108864== -1811939328{goto d
}
if a&-1627389952!= -1879048192{goto a
}
j=int32(uint32(a)>>3)
if(j+131072)&1835008!=0{goto a
}
k=int32(uint32(f)>>12)
if l2!=0{goto e
}
l=0-k
f:c=int32(uint32(a)>>29)&3|j&2097148+l
n=a&-1879048161|c<<29|c<<3&2097120|(0-c&131072)&14680064
g: *(*int32)(unsafe.Add(o,uint32(g)))=n
a:d=b+4
if uint32(d)<uint32(e){b=d
goto c
}
return d
b:return 0
d:h=int32(uint32(f)>>2)
if l2!=0{goto h
}
i=0-h
i:n=(a+i)&67108863| -1811939328
goto g
h:i=h
goto i
e:l=k
goto f
}
func Fn37631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,c,d,b,e,j,k,l,n,v,o,p,w,q,f int32
var r,x,s,y,z,t,g,u int32
h=0
i=l4& -4
if i!=0{goto b
}
u=h
c:return u
b:c=h
d=0-l1
d:b=l3+c
e=int32(*_u8(a,uint32(b)))
if e!=127{goto e
}
k=int32(*_u8(a,uint32(b+1)))
if uint32(k)<192{goto a
}
l=k
f:n=b+3
v=int32(*_u8(a,uint32(n)))
o=2
p=b+o
w=int32(*_u8(a,uint32(p)))
if l2!=0{goto g
}
q=d
h:f=(v|(l<<16|e<<24|w<<8))<<(uint(o)%32)+q
r=int32(uint32(f)>>2)
*_u8(a,uint32(n))=uint8(r)
x=int32(uint32(f)>>10)
*_u8(a,uint32(p))=uint8(x)
s=f<<7>>9&1069547520
y=int32(uint32(s)>>24)|64
*_u8(a,uint32(b))=uint8(y)
z=int32(uint32(s|r&4128768)>>16)
*_u8(a,uint32(b+1))=uint8(z)
a:t=4
g=c+t
if uint32(g)<uint32(i){c=g
d=d-t
goto d
}
u=g
goto c
e:if e!=64{goto a
}
j=int32(*_u8(a,uint32(b+1)))
if uint32(j)<64{l=j
goto f
}
goto a
g:q=l1+c
goto h
}
func Fn37674(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var l,n,o,e,b,p,c,q,f int32
var r,g,d,h,i,j,k int64
l=l3
n= *_i32(a,uint32(l0)+16)
if n!=23743{goto b
}
c: *_i32(a,uint32(l0)+16)=23743
e= *_i32(a,uint32(l0))
if e!=0{goto d
}
b=Fn37541(m,184,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(l0)+36)=23744
*_i32(a,uint32(l0)+24)=23745
*_i32(a,uint32(l0)+20)=23746
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b)+8)= -1
g=32768
*_i64(a,uint32(b)+80)=g
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
c=b
h=g
f:if uint64(l2)<uint64(h){goto g
}
h:f=0
*_i32(a,uint32(c)+96)=f
i=0
*_i64(a,uint32(c)+88)=i
*_i32(a,uint32(c)+56)=f
*_u8(a,uint32(c)+52)=uint8(l)
*_i32(a,uint32(c)+48)=f
*_i64(a,uint32(c)+64)=i
j=1
if uint64(l2)<=uint64(j){goto i
}
k=l2
j: *_i64(a,uint32(c)+72)=k
return 0
b:Fn37545(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return 0
d:r= *_i64(a,uint32(e)+80)
c=e
h=r
goto f
e:return 5
g:Fn37545(m,c,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(c)+80)=32768
goto h
i:k=j
goto j
}
func Fn37820(m*base.Module,l0 int32)int32{d:=m.M
var b,j,k,c,p,q,e,r,f,g,s,t,l,n,u,v int32
var w,h,i,o,x,y,a int32
b=53
j= *(*int32)(unsafe.Add(d,uint32(l0)+28))
k= *(*int32)(unsafe.Add(d,uint32(l0)+24))
c=7
p=base.I32_rem_u_s(k+6,c)
q=base.I32_div_u_s(j-p+c,c)
e=k-j
r=base.I32_rem_u_s(e+369,c)
f=q+base.B2i32(uint32(r)<3)
if f!=b{goto d
}
w=base.I32_rem_u_s(e+371,int32(7))
switch w-3{case 0:goto e
case 1:a=b
goto a
default:}
b:a=1
a:return a
d:if f!=0{a=f
goto a
}
g=52
s=base.I32_rem_u_s(e+6,int32(7))
switch s-4{case 0:case 1:goto f
default:a=g
goto a
}
c:return 53
f:t= *(*int32)(unsafe.Add(d,uint32(l0)+20))
l=base.I32_rem_s(t,int32(400))
if l&3!=1{a=g
goto a
}
n=(l+1899)&65535
u=base.I32_rem_u_s(n,int32(400))
v=base.I32_rem_u_s(n,int32(100))
if v!=0{goto c
}
if u!=0{a=g
goto a
}
goto c
e:h= *(*int32)(unsafe.Add(d,uint32(l0)+20))
if 2147481747<h{goto g
}
i=h
h:if i&3!=0{goto b
}
o=i+1900
x=base.I32_rem_s(o,int32(400))
y=base.I32_rem_s(o,int32(100))
if y!=0{a=b
goto a
}
if x==0{a=b
goto a
}
goto b
g:i=h-2000
goto h
}
func Fn37947(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var E,F,G,H,I,J,K,k,b,l,p,q,g,r,s,d int32
var t,n,u,c,L,e,v,N,O,P,Q,w,R,S,T,h int32
var x,i,y,z,U,V,W,A,X,Y,Z,aa,B,ab,ac,ad int32
var j,C,f,D,ae int32
var o,af int64
_,_=S,Y
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
m.G0=G-32
H= *_i32(a,uint32(l0)+68)
if H<0{goto h
}
I= *_i32(a,uint32(l0)+68)
J=28255056
K= *(*int32)(unsafe.Add(a,_consts[260]))
if K!=J{goto i
}
j:k= *(*int32)(unsafe.Add(a,_consts[261]))
if I&-1073741825==k{i=0
goto b
}
b=l0+68
l= *_i32(a,uint32(b))
if l!=0{goto k
}
p=k
l: *_i32(a,uint32(b))=p
q=1
if l==0{i=q
goto b
}
g= *_i32(a,uint32(b))
r=k|1073741824
if g!=0{goto m
}
s=r
n: *_i32(a,uint32(b))=s
if g==0{i=q
goto b
}
d=g
o:if d&1073741824==0{goto p
}
c=d
q:L=m.G0
e=L-16
m.G0=e
v= -100
r:N= *_i32(a,uint32(b))
if N!=c{goto a
}
*_i32(a,uint32(e)+12)=0
O= *_i32(a,uint32(b))
if O!=c{goto a
}
*_i32(a,uint32(e)+12)=0
P= *_i32(a,uint32(b))
if P!=c{goto a
}
*_i32(a,uint32(e)+12)=0
Q= *_i32(a,uint32(b))
if Q!=c{goto a
}
*_i32(a,uint32(e)+12)=0
w=v+4
if w!=0{v=w
goto r
}
R= *_i32(a,uint32(b))
if R!=c{goto a
}
s:S=Fn38010(m,b,c,0)
a=m.M
T= *_i32(a,uint32(b))
if T==c{goto s
}
a:m.G0=e+16
t:h= *_i32(a,uint32(b))
if h!=0{goto u
}
x=r
v: *_i32(a,uint32(b))=x
if h!=0{d=h
goto o
}
i=1
b:y=base.B2i32(i==0)
w:if 3<=uint32(l2){goto x
}
if l2!=1{o=l1
goto d
}
z= *_i32(a,uint32(l0)+8)
if z==0{o=l1
goto d
}
U= *_i32(a,uint32(l0)+4)
o=l1-base.I64_extend_i32_s(z-U)
d:V= *_i32(a,uint32(l0)+20)
W= *_i32(a,uint32(l0)+24)
if V==W{goto e
}
A=0
X= *_i32(a,uint32(l0)+32)
Y=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,l0,A,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto f
}
aa= *_i32(a,uint32(l0)+20)
if aa!=0{goto e
}
j= -1
c:if y==0{goto y
}
z:ae=m.G0
m.G0=ae+32
return j
g:base.Wasm_trap_unreachable()
for{}
h:y=1
goto w
i:Fn37797(m)
a=m.M
goto j
k:p=l
goto l
m:s=g
goto n
p:t=d|1073741824
n= *_i32(a,uint32(b))
if d==n{goto A
}
u=n
B: *_i32(a,uint32(b))=u
if d!=n{goto t
}
c=t
goto q
A:u=t
goto B
u:x=h
goto v
x: *(*int32)(unsafe.Add(a,_consts[106]))=28
j= -1
goto c
e:B=0
*_i32(a,uint32(l0)+24)=B
*_i64(a,uint32(l0)+16)=0
ab= *_i32(a,uint32(l0)+36)
af=m.T0[ab].(func(*base.Module,int32,int64,int32)int64)(m,l0,o,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto f
}
if af<0{goto C
}
*_i64(a,uint32(l0)+4)=0
ad= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ad& -17
j=B
goto c
f:return 0
C:j= -1
goto c
y:C=l0+68
D:f= *_i32(a,uint32(C))
if f!=f{goto E
}
D=0
F: *_i32(a,uint32(C))=D
if f!=f{goto D
}
goto z
E:D=f
goto F
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
