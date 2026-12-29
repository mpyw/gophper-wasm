//go:build !arm64 && !amd64

package p256
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p255"
"unsafe"
)
func Fn130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,h,i,b,j,k,l,n,o,p,q,r,e,s,f int32
var t,u,c int32
g=m.G0
d=g-16
m.G0=d
if uint32(l1-1)<4{goto c
}
if l1==0{goto d
}
o=Fn13591(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c=o
a:m.G0=d+16
return c
c:q=Fn13540(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=Fn13279(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
f=l0-8
t= *_i32(a,uint32(f))
if t==0{c=e
goto a
}
Fn205(m,f,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=e
goto a
d:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h)+268)
if i==0{goto c
}
*_i32(a,uint32(d)+12)=0
b=Fn13543(m,l0,d+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{c=b
goto a
}
k= *_i32(a,uint32(d)+12)
if k!=0{c=b
goto a
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{c=b
goto a
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
c=b
goto a
b:return 0
}
func Fn273(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,c,b,l,n,o,p,q,r,s,d,e,t,u,f int32
var g,v,w,x,y,h,i,z int32
_=q
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
b=c-32
l= *_i32(a,uint32(b))
if l==0{goto c
}
p= *_i32(a,uint32(c-28))
q=Fn11547(m,l1,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
d=s-8
e=Fn368(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d))=e
u= *_i32(a,uint32(b))
base.MemoryCopy(m,e,u,int32(224))
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+60)
if g!=0{goto d
}
h=f
e:i= *_i32(a,uint32(h)+64)
if i!=0{goto f
}
g:return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
c:n= *_i32(a,uint32(c)+16)
Fn195(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:v=Fn11471(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(d))
*_i32(a,uint32(x)+60)=v
y= *_i32(a,uint32(b))
h=y
goto e
f:z= *_i32(a,uint32(d))
*_i32(a,uint32(z)+64)=i
goto g
}
func Fn307(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,p,q,r,d int32
var s,t int32
_,_,_,_=g,j,o,s
e=m.G0
b=e-16
m.G0=b
switch l0-10{case 0:goto c
default:case 2:goto d
case 4,5,6,7:goto e
}
q= *(*int32)(unsafe.Add(a,_consts[0]))
if uint32(l0)<=17{goto f
}
d=8984268
g: *_i32(a,uint32(b))=d
s=Fn11991(m,q,0,8625046,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
e:l= *(*int32)(unsafe.Add(a,_consts[0]))
if uint32(l0)<=17{goto h
}
c=8984268
i:o=Fn11970(m,l,c,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
d:i= *(*int32)(unsafe.Add(a,_consts[2]))
j=Fn11991(m,i,0,8698491,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
c:f= *(*int32)(unsafe.Add(a,_consts[0]))
g=Fn11970(m,f,9517320,0)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
h:n= *_i32(a,uint32(l0<<2)+uint32(_consts[1]))
c=n
goto i
f:r= *_i32(a,uint32(l0<<2)+uint32(_consts[1]))
d=r
goto g
}
func Fn325(m*base.Module,l0 int64,l1 int64,l2 int64)int64{n:=m.M
var a,b,c,k,d,f,g,h,i int64
var j,e,l int32
a=base.I64_rem_s(l0,int64(100))
b=base.I64_rem_s(l0,int64(400))
if l0&3==0{goto b
}
c:e=9854432
a:c=7
k=int64(*(*int32)(unsafe.Add(n,uint32(e+base.I32_wrap_i64(l1)<<2))))
d=63
f=a>>(uint(d)%64)&100+a
l=base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(d)%64)&400+b)&65535,int32(100))
g=base.I64_rem_s(k+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(l<<1))+6,c)
h=g>>(uint(d)%64)&c+g
if h==0{goto d
}
i=h
e:return i
b:j=9854368
if a!=0{e=j
goto a
}
if b==0{e=j
goto a
}
goto c
d:i=c
goto e
}
func Fn383(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,i,r,j,s,k,h,l,n,o,p int32
var q int32
b=Fn37997(m,l0)
a=m.M
c=Fn37997(m,l1)
a=m.M
if l0==l1{goto b
}
if uint32(b)<uint32(c){goto c
}
d=c
d:if 2<uint32(d){goto e
}
e=d
f:if e==0{goto a
}
f=l0
g=l1
i=e
g:r=int32(*_u8(a,uint32(f)))
j=int32(*_u8(a,uint32(r)+uint32(_consts[3])))
s=int32(*_u8(a,uint32(g)))
k=int32(*_u8(a,uint32(s)+uint32(_consts[3])))
if j==k{goto h
}
return j-k
b:return 0
a:n=2
if uint32(n)<uint32(b){goto i
}
o=b
j:p=2
if uint32(p)<uint32(c){goto k
}
q=c
l:return o-q
c:d=b
goto d
e:e=2
goto f
h:h=1
l=i-h
if l!=0{f=f+h
g=g+h
i=l
goto g
}
goto a
i:o=n
goto j
k:q=p
goto l
}
func Fn420(m*base.Module,l0 int32){a:=m.M
var d,b,f,e,g,h,i,j,k int32
var c int64
d=m.G0
b=d+ -64
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[4]))
if f!=0{goto b
}
*_i32(a,uint32(b))=l0
Fn10898(m,0,2,8635152,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:m.G0=b- -64
return
b:c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
e=0
*_i32(a,uint32(b)+56)=e
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=1
g=Fn15578(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=g
i= *(*int32)(unsafe.Add(a,_consts[4]))
Fn13516(m,i,d+-56)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return
}
func Fn508(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,z,r,A,g,b,B,C,d,D,s,E,h,i,t int32
var u,v,e,w,f,x,F,j,y,G,k,l,n,o,p,H int32
c=0
q=1
z= *_i32(a,uint32(l0)+28)
if z!=q{goto d
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[5]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto e
}
j=b
f:y=1
if j==0{goto g
}
G= *_i32(a,uint32(j)+4)
k=3
l=g
n=G+20
o=y
p=0
c:Fn11503(m,k,o,n,p,l)
a=m.M
H=m.ExcPending
if H!=0{goto h
}
a:return
d:r=1
Fn11502(m,r,r)
a=m.M
A=m.ExcPending
if A==0{k=q
l=c
n=c
o=c
p=0
goto c
}
h:return
e:if b==0{goto a
}
C= *_i32(a,uint32(g))
d= *_i32(a,uint32(C)+16)
if d==b{goto a
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto i
}
v=d
j:e= *_i32(a,uint32(v)+8)
w=base.B2i32(e==b)
if e==b{f=w
goto b
}
if e!=0{v=e
goto j
}
f=w
b:x=f
k:if x!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[5]))
j=F
goto f
i:s= *_i32(a,uint32(d)+312)
if s==0{goto l
}
E= *_i32(a,uint32(d)+328)
h=E
i=s-1
m:t= *_i32(a,uint32(h))
u=base.B2i32(t==b)
if t==b{f=u
goto b
}
if i!=0{h=h+4
i=i-1
goto m
}
f=u
goto b
l:x=0
goto k
g:k=9
l=g
n=c
o=y
p=18
goto c
}
func Fn605(m*base.Module,l0 int32)int32{a:=m.M
var h,n,b,o,p,i,q,d,r,e,c,s,j,t,k,f int32
var u,v,w,x,y,z,l,A,g int32
_,_=v,y
h=0
n=m.G0
b=n-16
m.G0=b
o= *(*int32)(unsafe.Add(a,_consts[6]))
p= *(*int32)(unsafe.Add(a,_consts[7]))
i=Fn17524(m,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=i
if i==0{g=h
goto b
}
d=b+12
if d!=0{goto c
}
e=0
d:if e!=0{goto e
}
c=0
f:if c==0{goto g
}
s= *_i32(a,uint32(c))
j=s
h:if c==0{goto i
}
t= *_i32(a,uint32(c)+4)
k=t
j:f=Fn17447(m,24145020,l0,d,j,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f!=0{goto k
}
l:l= *_i32(a,uint32(b)+12)
if f!=0{goto m
}
Fn17520(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=h
b:m.G0=b+16
return g
a:return 0
c:r= *_i32(a,uint32(d))
e=r
goto d
e:c=e+8
goto f
g:j=0
goto h
i:k=0
goto j
k:v=Fn17932(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17522(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn17933(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto l
m:g=l
goto b
}
func Fn606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,n,b,o,p,i,q,d,r,e,c,s,j,t,k,f int32
var u,v,w,x,y,z,l,A,g int32
_,_=v,y
h=0
n=m.G0
b=n-16
m.G0=b
o= *(*int32)(unsafe.Add(a,_consts[6]))
p= *(*int32)(unsafe.Add(a,_consts[7]))
i=Fn17524(m,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=i
if i==0{g=h
goto b
}
d=b+12
if d!=0{goto c
}
e=0
d:if e!=0{goto e
}
c=0
f:if c==0{goto g
}
s= *_i32(a,uint32(c))
j=s
h:if c==0{goto i
}
t= *_i32(a,uint32(c)+4)
k=t
j:f=Fn17467(m,l0,l1,24145020,d,j,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f!=0{goto k
}
l:l= *_i32(a,uint32(b)+12)
if f!=0{goto m
}
Fn17520(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=h
b:m.G0=b+16
return g
a:return 0
c:r= *_i32(a,uint32(d))
e=r
goto d
e:c=e+8
goto f
g:j=0
goto h
i:k=0
goto j
k:v=Fn17932(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17522(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn17933(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto l
m:g=l
goto b
}
func Fn637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,k,l,n,g,o,p,q,h,b,r,j,s,i,t int32
var u,f,c int32
d=0
e=Fn16405(m,l0,10245172)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{c=d
goto b
}
if l3==0{h=e
goto c
}
l=Fn16406(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==l3{h=e
goto c
}
g=Fn16405(m,l0,10245174)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g==0{c=d
goto b
}
p=Fn16406(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=l3{c=d
goto b
}
h=g
c:b=Fn16555(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{c=d
goto b
}
if uint32(l2)<=512{goto e
}
j=0
f:if j==0{goto g
}
*_i32(a,uint32(b)+716)=h
*_i32(a,uint32(b))=772
i=0
if l0==i{f=i
goto d
}
t= *_i32(a,uint32(l0))
if t!=0{f=i
goto d
}
u= *_i32(a,uint32(l0)+uint32(_consts[8]))
f=u
d:if f!=0{goto h
}
i:c=b
b:return c
a:return 0
g:Fn16556(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
e:if l2!=0{goto j
}
k: *_i32(a,uint32(b)+4)=l2
j=1
goto f
j:base.MemoryCopy(m,b+72,l1,l2)
goto k
h: *_i32(a,uint32(b)+756)=f
goto i
}
func Fn798(m*base.Module,l0 int32){a:=m.M
var c,d,g,h,i,j,k,l,b,n,e,f,o,p,q,r int32
var s int32
c=l0-4
d= *_i32(a,uint32(c))
if d!=0{goto c
}
d:j=int32(*_u8(a,uint32(l0-8)))
if j==1{goto e
}
f:b= *_i32(a,uint32(l0-12))
if b==0{goto b
}
n= *_i32(a,uint32(b)+72)
e=n-1
*_i32(a,uint32(b)+72)=e
f=b+72
if e==0{goto g
}
q= *_i32(a,uint32(b)+76)
if q&-1008!=0{goto b
}
Fn13207(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
c:Fn13313(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(c))
Fn11459(m,h)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(c))=0
goto d
}
a:return
e:k= *_i32(a,uint32(l0-12))
Fn13517(m,k+40,l0-16,368)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto f
g:Fn13596(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13600(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
}
func Fn991(m*base.Module,l0 int32){a:=m.M
var b,h,i,c,j,k,d,l,n int32
var e,f,g int64
*_i32(a,uint32(l0)+20)=0
*_i64(a,uint32(l0)+12)=0
b=Fn11413(m,24)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=0
*_u8(a,uint32(b)+20)=uint8(i)
e=1
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+12)=e
*(*int32)(unsafe.Add(a,_consts[9]))=b
*_i32(a,uint32(b)+8)=b+20
c=Fn11413(m,24)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=1
*_i64(a,uint32(c))=f
*_i64(a,uint32(c)+12)=f
*(*int32)(unsafe.Add(a,_consts[10]))=c
k=1
*_u8(a,uint32(c)+20)=uint8(k)
*_i32(a,uint32(c)+8)=c+20
d=Fn11413(m,24)
a=m.M
l=m.ExcPending
if l==0{g=1
*_i64(a,uint32(d))=g
*_i64(a,uint32(d)+12)=g
*(*int32)(unsafe.Add(a,_consts[11]))=d
n=2
*_u8(a,uint32(d)+20)=uint8(n)
*_i32(a,uint32(d)+8)=d+20
return
}
a:return
}
func Fn1117(m*base.Module,l0 int64,l1 int64,l2 int64)int64{var a,c,d,b int64
var e,f int32
a=0
if l0==a{b=a
goto a
}
if uint64(l0-2147478848)<18446744071562068055{b=a
goto a
}
if uint64(l1-13)<18446744073709551604{b=a
goto a
}
if uint64(l2-32)<18446744073709551585{b=a
goto a
}
if l0!= -4713{goto b
}
if l1!=1{goto b
}
if l2==1{b=a
goto a
}
b:if l0<0{goto c
}
c=4800
d:e=base.B2i32(uint64(l1)<3)
if uint64(l1)<3{goto e
}
d=65533
f:f=base.I32_div_u_s((base.I32_wrap_i64(d+l1)*153+2)&65535,int32(5))
b=l2+int64(uint64((c+l0-base.I64_extend_i32_u(e))*1461)>>2)+base.I64_extend_i32_u(f)-32083
a:return b
c:c=4801
goto d
e:d=9
goto f
}
func Fn1124(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,h,i,o int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
Fn1125(m,l0+48,l1,661,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
d:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
return
f:c=g
g:h=int32(*_u8(a,uint32(c)))
if base.B2i32(uint32(h-48)<10)|base.B2i32(uint32(h|32-97)<26)!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:i=c+1
if uint32(i)<uint32(g+f){c=i
goto g
}
goto b
goto b
}
func Fn1127(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,l,b,n,o,e,f,g,c,h,i,j,p int32
k= *_i32(a,uint32(l0)+28)
if k!=1{goto c
}
o=int32(*_u8(a,uint32(l0)+56))
if o==6{goto d
}
j=0
Fn1125(m,l0+48,l1,663,j,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
d:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
return
f:c=g
g:h=int32(*_u8(a,uint32(c)))
if base.B2i32(h==127)|base.B2i32(uint32(h)<32)!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:i=c+1
if uint32(i)<uint32(g+f){c=i
goto g
}
goto b
goto b
}
func Fn1132(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,d,n,b,o,p,e,f,g,c,h,q,i,j,k,r int32
l= *_i32(a,uint32(l0)+28)
if l!=1{goto c
}
p=int32(*_u8(a,uint32(l0)+56))
if p==6{goto d
}
k=0
Fn1125(m,l0+48,l1,668,k,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
d:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
return
f:c=g
g:h=int32(*_u8(a,uint32(c)))
if uint32(h-33)<=93{goto h
}
i=0
i:if i!=0{goto j
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:q=Fn37826(m,h)
a=m.M
i=base.B2i32(q==0)
goto i
j:j=c+1
if uint32(j)<uint32(g+f){c=j
goto g
}
goto b
goto b
}
func Fn1135(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,h,i,o int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
Fn1125(m,l0+48,l1,671,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
d:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
return
f:c=g
g:h=int32(*_u8(a,uint32(c)))
if base.B2i32(uint32(h-48)<10)|base.B2i32(uint32(h|32-97)<6)!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:i=c+1
if uint32(i)<uint32(g+f){c=i
goto g
}
goto b
goto b
}
func Fn1212(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,z,r,A,g,b,B,C,d,D,s,E,h,i,t int32
var u,v,e,w,f,x,F,j,y,G,k,l,n,o,p,H int32
c=0
q=1
z= *_i32(a,uint32(l0)+28)
if z!=q{goto d
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[12]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto e
}
j=b
f:y=1
if j==0{goto g
}
G= *_i32(a,uint32(j)+4)
k=3
l=g
n=G+20
o=y
p=0
c:Fn11503(m,k,o,n,p,l)
a=m.M
H=m.ExcPending
if H!=0{goto h
}
a:return
d:r=1
Fn11502(m,r,r)
a=m.M
A=m.ExcPending
if A==0{k=q
l=c
n=c
o=c
p=0
goto c
}
h:return
e:if b==0{goto a
}
C= *_i32(a,uint32(g))
d= *_i32(a,uint32(C)+16)
if d==b{goto a
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto i
}
v=d
j:e= *_i32(a,uint32(v)+8)
w=base.B2i32(e==b)
if e==b{f=w
goto b
}
if e!=0{v=e
goto j
}
f=w
b:x=f
k:if x!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[12]))
j=F
goto f
i:s= *_i32(a,uint32(d)+312)
if s==0{goto l
}
E= *_i32(a,uint32(d)+328)
h=E
i=s-1
m:t= *_i32(a,uint32(h))
u=base.B2i32(t==b)
if t==b{f=u
goto b
}
if i!=0{h=h+4
i=i-1
goto m
}
f=u
goto b
l:x=0
goto k
g:k=9
l=g
n=c
o=y
p=18
goto c
}
func Fn1282(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,n,c,d,o,p,q,r int32
var s int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
i= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
j=Fn11538(m,h,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
c= *_i32(a,uint32(n-8))
if c==0{goto d
}
p= *_i32(a,uint32(c)+44)
q= *_i32(a,uint32(p)+44)
r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:d=0
Fn13876(m,d,9049024,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn1381(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,K,u,L,N,O,P,Q,v,w,l,b,n,c,o,R int32
var S,p,x,y,z,g,h,T,U,V,A,B,q,d,r,e int32
var s,W,X,t,C,D,E,i,j,Y,Z,aa,F,G,H,k int32
var ab,ac,ad,ae,af,I,J,ag int32
f=Fn15451(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if f==0{goto e
}
u=Fn15466(m,l0,9362624)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn15462(m,f,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[O].(func(*base.Module,int32))(m,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(f))
if Q==0{k=l0
goto d
}
v=9440385
w=int32(*_u8(a,uint32(l0)))
if w!=0{goto f
}
z=v
g:g=z
h=0
b:T=Fn37838(m,h)
a=m.M
U=int32(*_u8(a,uint32(g)))
V=Fn37838(m,U)
a=m.M
if T-V==0{goto h
}
A=9436976
B=int32(*_u8(a,uint32(l0)))
if B!=0{goto i
}
E=A
j:i=E
j=0
c:Y=Fn37838(m,j)
a=m.M
Z=int32(*_u8(a,uint32(i)))
aa=Fn37838(m,Z)
a=m.M
F=Y-aa
if F!=0{goto k
}
G=16
l:H=l0+G
if F!=0{J=H
goto m
}
k=H
d:ab=Fn13814(m,k,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto n
}
ae=Fn10879(m,k,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto o
}
I=0
p:J=I
m:Fn15450(m,f)
a=m.M
ag=m.ExcPending
if ag==0{return J
}
a:return 0
e:return 0
f:l=l0+1
b=v
n=7
c=w
q:o=int32(*_u8(a,uint32(b)))
if o==0{g=b
h=c
goto b
}
if n==0{g=b
h=c
goto b
}
if c!=o{goto r
}
s:p=1
x=b+p
y=int32(*_u8(a,uint32(l)))
if y!=0{l=l+p
b=x
n=n-p
c=y
goto q
}
z=x
goto g
r:R=Fn37838(m,c)
a=m.M
S=Fn37838(m,o)
a=m.M
if R!=S{g=b
h=c
goto b
}
goto s
h:k=l0+7
goto d
i:q=l0+1
d=A
r=16
e=B
t:s=int32(*_u8(a,uint32(d)))
if s==0{i=d
j=e
goto c
}
if r==0{i=d
j=e
goto c
}
if e!=s{goto u
}
v:t=1
C=d+t
D=int32(*_u8(a,uint32(q)))
if D!=0{q=q+t
d=C
r=r-t
e=D
goto t
}
E=C
goto j
u:W=Fn37838(m,e)
a=m.M
X=Fn37838(m,s)
a=m.M
if W!=X{i=d
j=e
goto c
}
goto v
k:G=0
goto l
n:Fn15450(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return l1
o:I=l1
goto p
}
func Fn1412(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,d,k,f,b,c,l,h,i,n int32
e=0
if l0==e{d=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{d=e
goto a
}
j= *_i32(a,uint32(g))
d=j
a:if d==0{goto b
}
f= *_i32(a,uint32(d)+8)
if f!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
n= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(l1))=n
return 0
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
d:return 0
c:b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+h))=uint8(i)
return i
e:base.MemoryCopy(m,h,f,b)
goto f
}
func Fn1415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,d,k,f,b,c,l,h,i,n int32
e=0
if l0==e{d=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{d=e
goto a
}
j= *_i32(a,uint32(g))
d=j
a:if d==0{goto b
}
f= *_i32(a,uint32(d)+52)
if f!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
n= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(l1))=n
return 0
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
d:return 0
c:b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+h))=uint8(i)
return i
e:base.MemoryCopy(m,h,f,b)
goto f
}
func Fn1416(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,d,k,f,b,c,l,h,i,n int32
e=0
if l0==e{d=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{d=e
goto a
}
j= *_i32(a,uint32(g))
d=j
a:if d==0{goto b
}
f= *_i32(a,uint32(d)+56)
if f!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
n= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(l1))=n
return 0
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
d:return 0
c:b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+h))=uint8(i)
return i
e:base.MemoryCopy(m,h,f,b)
goto f
}
func Fn1444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,n,b,o,e,p,i,q,f,r,c,s,j,k,t int32
var g,l int32
d=0
if l0==d{b=d
goto a
}
h= *_i32(a,uint32(l0))
if h==0{b=d
goto a
}
n= *_i32(a,uint32(h))
b=n
a:if b==0{goto c
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
p= *_i32(a,uint32(e)+8)
i=p+1
if i==0{goto b
}
*_i32(a,uint32(e)+8)=i
b:q= *_i32(a,uint32(l1))
f=Fn1785(m,b,0,9021539,q+20)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
if f==0{goto e
}
c= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(f)+40)
if s!=2{goto f
}
g:if c!=0{goto h
}
i:return 0
c:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o==0{return-1
}
d:return 0
e:return-1
f: *_i32(a,uint32(f)+40)=2
goto g
h:j= *_i32(a,uint32(c)+8)
k=2
t=int32(*_u8(a,uint32(c)+24))
if t==k{goto j
}
g=3
k:if uint32(g)<uint32(j){goto l
}
l=g
m: *_i32(a,uint32(c)+8)=l
goto i
j:g=k
goto k
l:l=j
goto m
}
func Fn1471(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,e,k,l,n,o,p,q,r,s int32
var f int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
i=Fn11538(m,h,8635180,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto c
}
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(b)+24)
r=Fn1446(m,d,o,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto d
}
f=2
e: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+32
return
a:return
c:k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9202913,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:f=3
goto e
}
func Fn1506(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,b,k,l,f,c,d,n,h,i int32
e=0
if l0==e{b=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto a
}
j= *_i32(a,uint32(g))
b=j
a:if b==0{goto b
}
l= *_i32(a,uint32(b)+48)
if l==3{goto c
}
d: *_i32(a,uint32(l1)+8)=1
return 0
b:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
e:return 0
f:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
i=0
*_u8(a,uint32(c+h))=uint8(i)
return i
c:f= *_i32(a,uint32(b)+52)
if f!=0{goto f
}
goto d
g:base.MemoryCopy(m,h,f,c)
goto h
}
func Fn1609(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,k,d,l,h,f,b,c,n,i,j int32
e=0
if l0==e{d=e
goto a
}
g= *_i32(a,uint32(l0))
if g==0{d=e
goto a
}
k= *_i32(a,uint32(g))
d=k
a:if d==0{goto c
}
h= *_i32(a,uint32(d)+36)
if h==0{goto b
}
f= *_i32(a,uint32(h)+12)
if f==0{goto b
}
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+i))=uint8(j)
return j
c:Fn1428(m,11,1)
a=m.M
l=m.ExcPending
if l==0{return-1
}
d:return 0
b: *_i32(a,uint32(l1)+8)=1
return 0
e:base.MemoryCopy(m,i,f,b)
goto f
}
func Fn1780(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,g,a,h,i,j,k,l,c,n,o,p,q,f,r,s int32
var d int32
_,_=i,n
e=0
g=m.G0
a=g-80
m.G0=a
h= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if h==e{d=e
goto b
}
i=Fn11088(m,a+16,50,8497425,0)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn15433(m,l0,a+16)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto c
}
c=1
d: *(*int32)(unsafe.Add(b,uint32(a)))=c
n=Fn11088(m,a+16,50,9091689,a)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn15433(m,l0,a+16)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
f=c+1
if f!=1001{c=f
goto d
}
d=0
b:m.G0=a+80
return d
a:return 0
c:r=Fn15353(m,l0,l1,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
goto b
}
func Fn1818(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,s,t,h,i,j,k int32
var u,v,w int32
var l,x,n int64
d=0
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
g=1
s=Fn11526(m,c,b+8,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
h=c
i=9
j=g
f:k=0
Fn11503(m,i,j,k,k,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g:m.G0=b+16
return
b:v= *_i32(a,uint32(l0)+16)
Fn1812(m,v-80,l1,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto g
e:x= *_i64(a,uint32(b)+8)
n=x
goto b
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{h=d
i=e
j=d
goto f
}
a:return
d:l= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=l
n=l
goto b
}
func Fn1826(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,q,e,r,f,b,s,g,h,t,i,c,u,v,j,k int32
var l,n,o,p,w,x,y int32
d=1
q= *_i32(a,uint32(l0)+28)
if q!=d{goto c
}
b=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s!=6{goto d
}
i= *_i32(a,uint32(b))
if i==0{goto b
}
c=i
e:u= *_i32(a,uint32(c)+16)
v=Fn37997(m,c+20)
a=m.M
if u==v{goto b
}
j=1
k=9
f:l=b
n=j
o=k
p=16
g:Fn11503(m,o,n,0,p,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
b:x= *(*int32)(unsafe.Add(a,_consts[16]))
Fn13876(m,x,8565793,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
r=m.ExcPending
if r==0{f=0
l=f
n=0
o=d
p=f
goto g
}
a:return
d:g=1
h=Fn11520(m,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{c=h
goto e
}
j=g
k=9
goto f
}
func Fn1854(m*base.Module,l0 int32){a:=m.M
var b,c,h,e,i,j,k,l,d,n,f,o,p,q,r int32
var g int64
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
h= *_i32(a,uint32(c))
e=h-1
*_i32(a,uint32(c))=e
if e==0{goto d
}
j= *_i32(a,uint32(c)+4)
if j&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:Fn11603(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
n= *_i32(a,uint32(d))
f=n-1
*_i32(a,uint32(d))=f
if f==0{goto e
}
p= *_i32(a,uint32(d)+4)
if p&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
d:Fn13596(m,c)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
e:Fn13596(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn2062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,b,d,k,l,n,o,f,g,h,c,p,q,r,s int32
var t,i int32
_=s
*_i32(a,uint32(l1))=1
e= *_i32(a,uint32(l0-8))
j=m.G0
b=j-16
m.G0=b
d=Fn11440(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(e))
n= *_i32(a,uint32(l)+12)
Fn13253(m,d,n,501,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+8)
if g!=0{goto c
}
d:m.G0=b+16
return d
a:return 0
c:h= *_i32(a,uint32(f))
c=h
e:p=int32(*_u8(a,uint32(c+8)))
if p!=0{goto f
}
b:i=c+32
if uint32(i)<uint32(h+g<<5){c=i
goto e
}
goto d
f:q=Fn2003(m,c,c+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=q
s=Fn13301(m,d,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn2099(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,d,n,e,o int32
var p int64
f=m.G0
b=f-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8805266,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
p= *_i64(a,uint32(b)+8)
c=Fn1926(m,k,p)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto a
}
d= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=d
if e&65280==0{goto a
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
a:m.G0=b+16
return
b:return
}
func Fn2119(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,l,d,n,e,o int32
var p int64
f=m.G0
b=f-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8805266,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
p= *_i64(a,uint32(b)+8)
c=Fn1965(m,k,p)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto a
}
d= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=d
if e&65280==0{goto a
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
a:m.G0=b+16
return
b:return
}
func Fn2143(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
c=0
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
f=Fn11538(m,e,8391203,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h= *_i32(a,uint32(b)+12)
i=int32(*_u8(a,uint32(h)+8))
if i==1{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[17]))
Fn1920(m,r,9029339,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
a:return
c:j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
Fn1973(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n-8))
p= *_i32(a,uint32(b)+8)
Fn1962(m,o,1,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn2158(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,k,l,n,d,f,o,b,p,q,r,s int32
var e int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
c= *_i32(a,uint32(j))
k= *_i32(a,uint32(c)+12)
if k!=0{goto c
}
b=0
d:if b==0{goto e
}
r=Fn2003(m,b,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=r
f:if e!=0{goto g
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+8)
d=l+n<<5
h:f=d-32
o=int32(*_u8(a,uint32(d-24)))
if o==0{d=f
goto h
}
b=f
goto d
e:p= *(*int32)(unsafe.Add(a,_consts[18]))
Fn1920(m,p,8891695,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
goto f
g: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
return
}
func Fn2237(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,d,j,k,l,n,c,e,o,p int32
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if h==8{goto d
}
d=0
e:j=Fn11539(m,g,d,8805101,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(l))
c= *_i32(a,uint32(n-8))
if c==0{goto f
}
p= *_i32(a,uint32(b)+24)
if c==0{goto c
}
*_i32(a,uint32(c)+40)=p
c: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
d:d=l0+16
goto e
a:return
f:e=0
Fn13876(m,e,8521324,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto c
}
func Fn2272(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,c,g,h,i,j,d,k,l,n,o,p,q int32
_,_,_=i,l,o
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
f=int32(*_u8(a,uint32(l0)+44))
if f&1==0{goto c
}
d:m.G0=b+16
return
c:c= *_i32(a,uint32(l0)+52)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+16)
if d==0{goto b
}
k=int32(*_u8(a,uint32(d)))
if k==0{goto b
}
l=Fn2271(m,l0,9718121,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:o=Fn2269(m,l0,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
q= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=q|1
goto d
e:g= *_i32(a,uint32(l0)+16)
Fn11415(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(b))=c
i=Fn2271(m,l0,9360585,b)
a=m.M
j=m.ExcPending
if j==0{goto f
}
a:return
}
func Fn2497(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,k,t,c,u,g,b,v,w,d,x,l,y,h,i,n int32
var o,p,e,q,f,r,z,j,A,B,C int32
s= *_i32(a,uint32(l0)+28)
if s!=1{goto d
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[20]))
v=int32(*_u8(a,uint32(l0)+56))
if v==8{goto e
}
j=b
f:if j==0{goto g
}
B= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,B+20,0,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
d:k=1
Fn11502(m,k,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
b: *_i32(a,uint32(l1)+8)=3
return
e:if b==0{goto b
}
w= *_i32(a,uint32(g))
d= *_i32(a,uint32(w)+16)
if d==b{goto b
}
x=int32(*_u8(a,uint32(b)+16))
if x&1!=0{goto h
}
p=d
i:e= *_i32(a,uint32(p)+8)
q=base.B2i32(e==b)
if e==b{f=q
goto c
}
if e!=0{p=e
goto i
}
f=q
c:r=f
j:if r!=0{goto b
}
z= *(*int32)(unsafe.Add(a,_consts[20]))
j=z
goto f
h:l= *_i32(a,uint32(d)+312)
if l==0{goto k
}
y= *_i32(a,uint32(d)+328)
h=y
i=l-1
l:n= *_i32(a,uint32(h))
o=base.B2i32(n==b)
if n==b{f=o
goto c
}
if i!=0{h=h+4
i=i-1
goto l
}
f=o
goto c
k:r=0
goto j
g:Fn11503(m,9,1,0,18,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
}
func Fn2710(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
_,_,_,_,_,_,_=c,e,g,i,k,n,p
b= *(*int32)(unsafe.Add(a,_consts[21]))
switch l0-3{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
default:}
b:n=Fn38011(m,b,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn37926(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
g:k=Fn37951(m,9613661,10,1,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
f:i=Fn37951(m,9613131,9,1,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e:g=Fn37951(m,9614059,11,1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
d:e=Fn37951(m,9613694,12,1,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
c:c=Fn37951(m,9612778,10,1,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
a:return
}
func Fn2793(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,A,j,B,k,d,C,D,l,E,n,o,F,p,q int32
var G,H,I,r,b,J,f,g,s,K,h,t,i,u,L int32
var v,w,N,x,O,e,y int64
z=m.G0
c=z-16
m.G0=c
A= *_i32(a,uint32(l0)+28)
if A!=1{goto e
}
d=l0+48
C=Fn2785(m,d,c+12,1,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto f
}
l=1
E= *(*int32)(unsafe.Add(a,_consts[22]))
if E!=0{f=d
g=l
goto d
}
n=int32(*_u8(a,uint32(d)+8))
if n==10{goto g
}
p=d
q=n
h:switch q&255-2{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
case 7:goto p
case 8,9,13,15:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 14:goto u
case 16:goto v
case 17:goto w
default:r=8793884
}
x:b=r
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8752155,c)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
f=d
g=l
d:s=0
Fn11503(m,1,g,s,s,f)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
y:m.G0=c+16
return
f:h= *_i32(a,uint32(c)+12)
v=0
t= *_i32(a,uint32(h))
if t<=0{e=v
goto c
}
i= *_i32(a,uint32(h)+12)
w=int64(*_u32(a,uint32(i)))
u=t-1
if u==0{e=w
goto c
}
N=int64(*_u32(a,uint32(i)+4))
x=N<<28|w
if u==1{e=x
goto c
}
O=int64(*_u32(a,uint32(i)+8))
e=O<<56|x
c:L= *_i32(a,uint32(h)+8)
if L==1{goto z
}
y=e&9223372036854775807
A: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=y
goto y
e:j=1
Fn11502(m,j,j)
a=m.M
B=m.ExcPending
if B==0{k=0
f=k
g=k
goto d
}
b:return
v:r=8787396
goto x
j:b=8879606
goto a
i:b=8905609
goto a
q:base.Wasm_trap_unreachable()
for{}
w:b=8524527
goto a
u:b=9023364
goto a
t:b=9017202
goto a
n:b=8423666
goto a
s:b=8952703
goto a
r:b=8952984
goto a
p:b=8987399
goto a
m:b=8850815
goto a
l:b=8524692
goto a
k:b=8482294
goto a
o:G= *_i32(a,uint32(p))
H= *_i32(a,uint32(G)+16)
I= *_i32(a,uint32(H)+4)
b=I+20
goto a
g:o= *_i32(a,uint32(d))
F=int32(*_u8(a,uint32(o)+16))
p=o+8
q=F
goto h
z:y=v-e|int64(-9223372036854775807-1)
goto A
}
func Fn2829(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,v,g,w,h,d,x,y,i,z,j,k,A,l,n int32
var B,C,D,o,b,E,e,f,p,F,q,G,r,H,s,t int32
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
if v!=1{goto d
}
d=l0+48
x=Fn2785(m,d,c+12,1,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto e
}
i=1
z= *(*int32)(unsafe.Add(a,_consts[22]))
if z!=0{e=d
f=i
goto c
}
j=int32(*_u8(a,uint32(d)+8))
if j==10{goto f
}
l=d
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
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8752155,c)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
e=d
f=i
c:p=0
Fn11503(m,1,f,p,p,e)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
x:m.G0=c+16
return
e:q= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(q))
if G==0{goto y
}
r=1
H= *_i32(a,uint32(q)+8)
if H==r{goto z
}
s=r
A:t=s
B: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
goto x
d:g=1
Fn11502(m,g,g)
a=m.M
w=m.ExcPending
if w==0{h=0
e=h
f=h
goto c
}
b:return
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
n:B= *_i32(a,uint32(l))
C= *_i32(a,uint32(B)+16)
D= *_i32(a,uint32(C)+4)
b=D+20
goto a
f:k= *_i32(a,uint32(d))
A=int32(*_u8(a,uint32(k)+16))
l=k+8
n=A
goto g
y:t=0
goto B
z:s= -1
goto A
}
func Fn3007(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e,f,g,h,i,j,k,l,n,o int32
c=0
d=m.G0
a=d-48
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+27))=uint8(c)
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+28
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+27
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+32
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+36
f=Fn11538(m,e,9136231,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto c
}
b:m.G0=a+48
return
a:return
c:h= *(*int32)(unsafe.Add(b,uint32(a)+44))
i= *(*int32)(unsafe.Add(b,uint32(a)+40))
j= *(*int32)(unsafe.Add(b,uint32(a)+32))
k= *(*int32)(unsafe.Add(b,uint32(a)+36))
l= *(*int32)(unsafe.Add(b,uint32(a)+28))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+27)))
Fn3008(m,l1,h,i,j,k,l,n,0)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn3009(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e,f,g,h,i,j,k,l,n,o int32
c=0
d=m.G0
a=d-48
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+27))=uint8(c)
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+28
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+27
*(*int32)(unsafe.Add(b,uint32(a)))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+32
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+36
f=Fn11538(m,e,9136231,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto c
}
b:m.G0=a+48
return
a:return
c:h= *(*int32)(unsafe.Add(b,uint32(a)+44))
i= *(*int32)(unsafe.Add(b,uint32(a)+40))
j= *(*int32)(unsafe.Add(b,uint32(a)+32))
k= *(*int32)(unsafe.Add(b,uint32(a)+36))
l= *(*int32)(unsafe.Add(b,uint32(a)+28))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+27)))
Fn3008(m,l1,h,i,j,k,l,n,1)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn3017(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,d,l,b,e,n,o,p,c,q,r,s,f int32
var g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
d= *(*int32)(unsafe.Add(a,_consts[23]))
if d!=0{goto d
}
e:return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
d:l= *(*int32)(unsafe.Add(a,_consts[24]))
b=l
e=d<<5
f:n=int32(*_u8(a,uint32(b+8)))
if n==0{goto b
}
o= *_i32(a,uint32(b))
p=int32(*_u8(a,uint32(o)+44))
if p&1==0{goto b
}
c= *_i32(a,uint32(b+24))
q=int32(*_u8(a,uint32(c)+4))
if q&64==0{goto g
}
h:Fn11570(m,l1,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:f=32
g=e-f
if g!=0{b=b+f
e=g
goto f
}
goto e
g:r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=r+1
goto h
}
func Fn3288(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,k,l,b,n,o,c,p,q,d,r,s,e int32
var t,f,u,v int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[25]))
l= *_i32(a,uint32(k)+292)
b=m.T0[l].(func(*base.Module,int32)int32)(m,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13604(m,b,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c= *_i32(a,uint32(l0-8))
if c!=0{goto d
}
f=0
Fn13876(m,f,8927133,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v=m.G0
m.G0=v+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+48)
d=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=1
*_u8(a,uint32(b-4))=uint8(s)
if d!=0{*_i32(a,uint32(b-8))=d
goto b
}
e=0
Fn13876(m,e,8927104,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn3443(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,d,l,e,n,c,o,f,p int32
Fn3096(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
Fn3096(m,b-40)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b-32))
if k==0{goto c
}
e=b-16
n=int32(*_u8(a,uint32(e)))
if n==0{goto d
}
c= *_i32(a,uint32(b-24))
o= *_i32(a,uint32(b-20))
f= *_i32(a,uint32(e))
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=o
*_i32(a,uint32(l1))=c
if f&65280!=0{goto e
}
f:return
a:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
c:d=0
Fn13876(m,d,8641601,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=1
return
e:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
goto f
}
func Fn3577(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,l,b,n,e,o,f,p,d,q,g,r,s,h,i,j int32
var k,t int32
var u int64
c=0
l=m.G0
b=l-16
m.G0=b
Fn3096(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=1
o= *_i32(a,uint32(l0)+28)
if o!=e{goto c
}
d=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==4{goto d
}
g=1
r=Fn11526(m,d,b+8,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
h=d
i=9
j=g
e:k=0
Fn11503(m,i,j,k,k,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f:m.G0=b+16
return
a:return
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto f
c:f=1
Fn11502(m,f,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=c
i=e
j=c
goto e
d:u= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=u
goto b
}
func Fn3922(m*base.Module,l0 int32){a:=m.M
var b,f,g,e,h,i,j,k,c,d int32
_=h
b= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+80)
e= *_i32(a,uint32(g)+4)
if e!=0{goto b
}
c:j= *_i32(a,uint32(b)+72)
if l0==j{goto d
}
k= *_i32(a,uint32(b)+76)
if k!=l0{goto a
}
*_i32(a,uint32(b)+76)=0
a:c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(l0)+72)
if d!=0{goto e
}
*_i32(a,uint32(b)+64)=c
f:if c!=0{goto g
}
*_i32(a,uint32(b)+68)=d
h: *_i32(a,uint32(l0)+72)=0
*_i64(a,uint32(l0)+64)=0
return
b:h=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return
d: *_i32(a,uint32(b)+72)=0
goto a
e: *_i32(a,uint32(d)+68)=c
goto f
g: *_i32(a,uint32(c)+72)=d
goto h
}
func Fn3937(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,h,s,t,u,v,w,x,i,y,z,j,k,c,l,n int32
var A,B,o,p,e,C,D,E,F,f,g,q,b,G,H,r int32
d=0
h= *_i32(a,uint32(l0)+64)
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+96)
if l1==d{f=d
goto a
}
if l2==0{f=d
goto a
}
u=21375808
v=int32(*_u8(a,uint32(l1+l2-1)))
w=int32(*_u8(a,uint32(v)+uint32(_consts[26])))
x=int32(*_u8(a,uint32(l1)))
i=int32(*_u8(a,uint32(x)+uint32(_consts[26])))
y= *(*int32)(unsafe.Add(a,_consts[27]))
z=base.I32_rem_u_s(w*(i*i)+l2,y)
j=z<<4
k= *_i32(a,uint32(j)+uint32(_consts[28]))
if k==0{goto b
}
c=j+21375824
l=k
d:n= *_i32(a,uint32(c)+8)
if l2==n{goto e
}
if uint32(l2)<uint32(n){goto b
}
f:B= *_i32(a,uint32(c)+12)
o=B<<4
p= *_i32(a,uint32(o)+uint32(_consts[29]))
if p!=0{c=u+o
l=p
goto d
}
b:e=0
g:if e!=0{goto h
}
D= *(*int32)(unsafe.Add(a,_consts[30]))
E=Fn3772(m,t,D,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto i
}
f=E
a:g=f
j:if g==0{goto c
}
if h==0{goto c
}
q= *_i32(a,uint32(g)+28)
b=h
k:G= *_i32(a,uint32(b)+4)
if q==G{goto l
}
H= *_i32(a,uint32(b)+56)
if q==H{goto m
}
r= *_i32(a,uint32(b)+68)
if r!=0{b=r
goto k
}
c:return 0
e:A=Fn3799(m,l,l1,l2)
a=m.M
if A==0{goto f
}
e=c
goto g
h:C= *_i32(a,uint32(e)+4)
g=C
goto j
i:return 0
l:return b
m:return b
}
func Fn4237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,f,c,d,g,b,i,e,j int32
h=int32(*_u8(a,uint32(l1)))
if h==93{goto a
}
f= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+68)
if uint32(f)<uint32(c+1){goto b
}
e=c
c:j=93
*_u8(a,uint32(e))=uint8(j)
*_i32(a,uint32(l0))=3164
*_i32(a,uint32(l0)+68)=e+1
return l1
a: *_i32(a,uint32(l0))=3166
return l1+1
d: *_i32(a,uint32(l0)+124)=2
return l2
b:d= *_i32(a,uint32(l0)+64)
g=f-d+4097
b=Fn4328(m,d,g)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto d
}
*_i32(a,uint32(l0)+72)=b+g
e=b+(c-d)
goto c
e:return 0
}
func Fn4274(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,B,h,r,C,e,s,t,u,D,E,f,F,G,H,v int32
var w,j,I,J,K,x,L,N,O,P,Q,y,z,R,S,T int32
var g,d,U,V,W,i,c,X,Y,Z,b,aa,ab,ac,ad,A int32
var ae,af,l,ag,n,o,p,q int32
k=0
B=m.G0
h=B-16
m.G0=h
if l2==k{goto h
}
*_i32(a,uint32(h)+12)=0
c=l2
i:X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(l1)+40)
Z= *_i32(a,uint32(c)+12)
b=Fn4115(m,X,Y,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
if b==0{q=k
goto e
}
ab= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+48)=ab
ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(ac)+88)
A=Fn4152(m,l1,b+52,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
*_i32(a,uint32(l0)+60)=A
if A!=0{q=k
goto e
}
af= *_i32(a,uint32(h)+12)
if af==1{goto j
}
p= *_i32(a,uint32(c)+36)
if p!=0{goto k
}
*_i32(a,uint32(c)+32)=b
l: *_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(c)+36)=b
m:q=b
e:m.G0=h+16
return q
h:r=h+12
C=m.G0
e=C-16
m.G0=e
*_i32(a,uint32(r))=0
s=0
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t)+8)
if u==s{f=s
goto n
}
D= *_i32(a,uint32(t))
E= *_i32(a,uint32(D+u<<2-4))
f=E
n:F=int32(*_u8(a,uint32(l0)+40))
if F!=1{g=f
goto a
}
G= *_i32(a,uint32(f)+12)
if G!=2{d=f
goto b
}
H= *_i32(a,uint32(f)+4)
v=H-178
if 11<uint32(v){d=f
goto b
}
if int32(1)<<(uint(v)%32)&2371==0{d=f
goto b
}
w=Fn4325(m,l0,181,e+12)
a=m.M
j=Fn4325(m,l0,178,e+8)
a=m.M
if w!=0{goto o
}
if j!=0{goto f
}
x= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(x)+8)
if L==0{goto p
}
N= *_i32(a,uint32(x))
O= *_i32(a,uint32(N))
g=O
a:if g!=0{d=g
goto b
}
i=0
c:m.G0=e+16
c=i
goto i
b:U= *_i32(a,uint32(d)+4)
if U!=181{i=d
goto c
}
V= *_i32(a,uint32(d)+12)
if V!=2{i=d
goto c
}
W= *_i32(a,uint32(d)+92)
i=W
goto c
f:P= *_i32(a,uint32(j)+28)
if P!=0{goto q
}
Q= *_i32(a,uint32(e)+8)
y=Q-1
z= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(z)+8)
if uint32(R)<=uint32(y){goto r
}
S= *_i32(a,uint32(z))
T= *_i32(a,uint32(S+y<<2))
g=T
goto a
o:if j!=0{goto s
}
t:K= *_i32(a,uint32(w)+92)
i=K
goto c
s:I= *_i32(a,uint32(e)+12)
J= *_i32(a,uint32(e)+8)
if uint32(I)<=uint32(J){goto f
}
goto t
p:g=0
goto a
q: *_i32(a,uint32(r))=1
g=j
goto a
r:g=0
goto a
d:return 0
j:l= *_i32(a,uint32(c)+24)
if l!=0{goto u
}
n= *_i32(a,uint32(c)+28)
if n==0{goto v
}
*_i32(a,uint32(n)+32)=b
o=n
g: *_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(c)+24)=b
goto m
u: *_i32(a,uint32(l)+20)=b
ag= *_i32(a,uint32(c)+28)
o=ag
goto g
v:o=0
goto g
k: *_i32(a,uint32(p)+20)=b
goto l
}
func Fn4486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,c,i,j,b,k,d,e,l,n,f,g,o int32
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=0
i= *(*int32)(unsafe.Add(a,_consts[31]))
j= *(*int32)(unsafe.Add(a,_consts[32]))
b=Fn4756(m,l2,l3,l5,l4,i,j,c+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1))=d
e=Fn11462(m,d+1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0))=e
n= *_i32(a,uint32(b)+16)
f=n+1
if f!=0{goto c
}
d:g= *_i32(a,uint32(b)+4)
if g&64!=0{goto b
}
if g&128!=0{goto e
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=c+16
return l3
a:return 0
c:base.MemoryCopy(m,e,b+20,f)
goto d
e:Fn38023(m,b)
a=m.M
goto b
}
func Fn4552(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,b,f,g,h int32
if uint32(l0-10434)<=281{goto a
}
h=0
b:return h
a:if base.B2i32(l0!=10596)&base.B2i32(9<uint32(l0-10598))==0{goto c
}
*(*int32)(unsafe.Add(c,uint32(l1)))=0
b=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[33]))))
if 57344<uint32(b){goto d
}
f=b
e:if 61440<uint32(b){goto f
}
g=f
g:h=g
goto b
c:a=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[33]))))
if 57344<uint32(a){goto h
}
d=a
i:if 61440<uint32(a){goto j
}
e=d
k: *(*int32)(unsafe.Add(c,uint32(l1)))=e
return 8419
h:d=a|983040
goto i
j:e=a|65536
goto k
d:f=b|983040
goto e
f:g=b|65536
goto g
}
func Fn4786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,b,e,f,c,g,h,i,j,k,l,n int32
var o int64
d=int32(*_u8(a,uint32(l1)+9))
if d!=0{goto c
}
d:f=int32(*_u8(a,uint32(l2)+9))
if f!=0{goto e
}
f:h=int32(*_u8(a,uint32(l0)+4))
if h&64==0{goto g
}
h:Fn11554(m,l4,8418371,3,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11557(m,l4,8884994,5,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
o= *_i64(a,uint32(l2))
if o!=0{goto i
}
b:return
c:b= *_i32(a,uint32(l1))
e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=e+1
goto d
e:c= *_i32(a,uint32(l2))
g= *_i32(a,uint32(c))
*_i32(a,uint32(c))=g+1
goto f
g:i= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=i+1
goto h
a:return
i:Fn11557(m,l4,8603347,3,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11550(m,l4,8577833,5,base.I64_extend_i32_u(int32(uint32(l3)>>16)))
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn4862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,c,g,h,i,j,k,b,e,f int32
d=2
if l1==0{b=d
goto a
}
c=l1+20
g=Fn37990(m,c,8693501)
a=m.M
if g==0{goto b
}
h=Fn37990(m,c,8405343)
a=m.M
if h==0{b=d
goto a
}
i=Fn37990(m,c,8711136)
a=m.M
if i==0{goto c
}
j=Fn37990(m,c,8421897)
a=m.M
if j==0{goto d
}
k=Fn37990(m,c,8811225)
a=m.M
if k!=0{f= -1
goto e
}
b=5
a: *(*int32)(unsafe.Add(a,_consts[34]))=b
if l1!=0{goto f
}
e=0
g: *_i32(a,uint32(l2+l3))=e
f=0
e:return f
b:b=1
goto a
c:b=3
goto a
d:b=4
goto a
f:e=l1+20
goto g
}
func Fn5073(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,e,l,n,o,p,f,g,q,h,r,s int32
var t,b int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
c=k-16
m.G0=c
d= *_i32(a,uint32(l0))
if d==0{goto d
}
p= *_i32(a,uint32(d)+8)
if uint32(p)<=1{goto e
}
h= *_i32(a,uint32(d))
r= *_i32(a,uint32(h)+76)
s=m.T0[r].(func(*base.Module,int32)int32)(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(s)
b=0
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:e= -1
if l2!=0{b=e
goto a
}
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(c))=n
Fn13876(m,0,9048228,c)
a=m.M
o=m.ExcPending
if o==0{b=e
goto a
}
b:return 0
e:f= -1
if l2!=0{b=f
goto a
}
g=0
Fn13876(m,g,8505515,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
b=f
goto a
}
func Fn5074(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,e,l,n,o,p,f,g,q,h,r,s int32
var t,b int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
c=k-16
m.G0=c
d= *_i32(a,uint32(l0))
if d==0{goto d
}
p= *_i32(a,uint32(d)+8)
if uint32(p)<=1{goto e
}
h= *_i32(a,uint32(d))
r= *_i32(a,uint32(h)+60)
s=m.T0[r].(func(*base.Module,int32)int32)(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(s)
b=0
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:e= -1
if l2!=0{b=e
goto a
}
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(c))=n
Fn13876(m,0,9048228,c)
a=m.M
o=m.ExcPending
if o==0{b=e
goto a
}
b:return 0
e:f= -1
if l2!=0{b=f
goto a
}
g=0
Fn13876(m,g,8505515,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
b=f
goto a
}
func Fn5101(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,g,c,h,k,l,n,e,o,i,f,p,d int32
j=m.G0
b=j-16
m.G0=b
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
c:h= -1
if l2!=0{d=h
goto a
}
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9048228,b)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
d=h
a:m.G0=b+16
return d
e:e= *_i32(a,uint32(c))
o= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=o
*_i32(a,uint32(l1))=e
f=0
if i&65280==f{d=f
goto a
}
p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
d=f
goto a
b:c= *_i32(a,uint32(g))
if c!=0{goto e
}
goto c
d:return 0
}
func Fn5102(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,g,c,h,k,l,n,e,o,i,f,p,d int32
j=m.G0
b=j-16
m.G0=b
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
c:h= -1
if l2!=0{d=h
goto a
}
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9048228,b)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
d=h
a:m.G0=b+16
return d
e:e= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1)+4)=o
*_i32(a,uint32(l1))=e
f=0
if i&65280==f{d=f
goto a
}
p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
d=f
goto a
b:c= *_i32(a,uint32(g))
if c!=0{goto e
}
goto c
d:return 0
}
func Fn5118(m*base.Module,l0 int32){a:=m.M
var j,k,l,e,c,b,d,n,o,p,q,f,r,g,s,t int32
var h,i,u,v,w int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
e=l0-8
c= *_i32(a,uint32(e))
if c==0{goto b
}
b= *_i32(a,uint32(c))
if b!=0{goto f
}
i=c
g:Fn11415(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=m.G0
m.G0=w+32
return
e:base.Wasm_trap_unreachable()
for{}
f:d= *_i32(a,uint32(b))
if d==0{goto c
}
n= *_i32(a,uint32(d)+4)
o= *_i32(a,uint32(n)+48)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,d,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
f=0
Fn10898(m,f,2,8490892,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:g= *_i32(a,uint32(b)+4)
if g!=0{goto h
}
d:Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(e))
if h==0{goto b
}
i=h
goto g
a:return
h:Fn11415(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
goto d
}
func Fn5131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,d,g,c,h,e,b,i,j int32
if uint32(l0)<2097152{}else{if l0&2097151!=0{}else{*(*int32)(unsafe.Add(a,_consts[35]))=28
}
}
if l0==0{*(*int32)(unsafe.Add(a,_consts[35]))=28
c= -1
}else{f=l0+24
if uint32(f)<uint32(l0){*(*int32)(unsafe.Add(a,_consts[35]))=48
c= -1
}else{d=Fn38022(m,f)
a=m.M
if d==0{*(*int32)(unsafe.Add(a,_consts[35]))=48
c= -1
}else{*_i32(a,uint32(d)+16)=l0
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=34
*_i32(a,uint32(d))=3
g=d+24
if l0==0{}else{base.MemoryFill(m,g,int32(0),l0)
}
c=g
}
}
}
if c!= -1{h=1
*_i32(a,uint32(l2))=h
e=base.I32_wrap_i64(base.I64_extend_i32_u(h)*base.I64_extend_i32_u(int32(20)))
b=Fn38022(m,e)
a=m.M
if b==0{}else{i=int32(*_u8(a,uint32(b-4)))
if i&3==0{}else{if e==0{}else{base.MemoryFill(m,b,int32(0),e)
}
}
}
*_i32(a,uint32(l1))=b
if b==0{j= *_i32(a,uint32(c-8))
if l0!=j{*(*int32)(unsafe.Add(a,_consts[35]))=28
}else{Fn38023(m,c-24)
a=m.M
}
*_i32(a,uint32(l3))=9107813
return 0
}
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4
return 1
}
*_i32(a,uint32(l3))=8694960
return 0
}
func Fn5143(m*base.Module,l0 int32)int32{a:=m.M
var c,x,h,y,z,d,A,e,B,C,n,o,D,p,f,k int32
var q,E,F,r,G,H,s,l,j,I,t,J,g,K,L,N int32
var O,P,b int32
var u,Q,v,R,w,S,T,U,i int64
c=0
x=m.G0
h=x-48
m.G0=h
y= *_i32(a,uint32(l0)+28)
if y!=1{b=c
goto a
}
z=int32(*_u8(a,uint32(l0)+56))
if z!=6{b=c
goto a
}
d= *_i32(a,uint32(l0)+48)
A= *_i32(a,uint32(d)+16)
if A==0{b=c
goto a
}
e=Fn5238(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if e==0{b=c
goto a
}
C= *(*int32)(unsafe.Add(a,_consts[36]))
n=C+48
o=0
u= *_i64(a,uint32(e)+8)
if u==0{goto e
}
v=u
f:D= *_i32(a,uint32(n))
R= *(*int64)(unsafe.Add(a,_consts[37]))
w=R^v
S=int64(*_u32(a,uint32(n)+12))
T=base.I64_rem_u_s(w,S)
p= *_i32(a,uint32(D+base.I32_wrap_i64(T)<<2))
if p==0{l=o
goto c
}
f=p
g:U= *_i64(a,uint32(f))
if U!=w{goto d
}
k= *_i32(a,uint32(f)+8)
if e!=k{goto h
}
i:r= *_i32(a,uint32(f)+16)
G=int32(*_u8(a,uint32(f)+20))
if G!=1{l=r
goto c
}
H= *_i32(a,uint32(r)+16)
j=H
j:if j==0{b=c
goto a
}
I=int32(*_u8(a,uint32(j)+296))
if I!=0{b=c
goto a
}
t=1
J=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if J!=t{b=t
goto a
}
g=h+8
i=0
*_i64(a,uint32(g)+32)=i
*_i64(a,uint32(g)+24)=i
*_i64(a,uint32(g)+16)=i
*_i64(a,uint32(g)+8)=i
*_i64(a,uint32(g))=i
K=int32(*_u8(a,uint32(d)+4))
if K&64==0{goto k
}
l: *_i32(a,uint32(g)+20)=d
N=Fn5237(m,j,h+8)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
Fn13768(m,h+8)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=base.B2i32(N==0)
a:m.G0=h+48
return b
b:return 0
e:Q=Fn13772(m,e)
a=m.M
v=Q
goto f
c:j=l
goto j
m:l=o
goto c
d:s= *_i32(a,uint32(f)+12)
if s!=0{f=s
goto g
}
goto m
h:q= *_i32(a,uint32(k)+16)
E= *_i32(a,uint32(e)+16)
if q!=E{goto d
}
F=Fn37983(m,k+20,e+20,q)
a=m.M
if F!=0{goto d
}
goto i
k:L= *_i32(a,uint32(d))
*_i32(a,uint32(d))=L+1
goto l
}
func Fn5295(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,h,s,t,i,j,k int32
var l,u,n,v int32
d=0
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto d
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto e
}
g=1
h=b+8
s=Fn11526(m,c,h,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{n=h
goto b
}
i=c
j=9
k=g
f:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:m.G0=b+16
return
b:v=int32(*_u8(a,uint32(n)))
if v&127==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
goto f
}
a:return
e:n=c
goto b
g: *_i32(a,uint32(l1)+8)=3
goto c
}
func Fn5298(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,h,s,t,i,j,k int32
var l,u,n,v int32
d=0
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto d
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto e
}
g=1
h=b+8
s=Fn11526(m,c,h,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{n=h
goto b
}
i=c
j=9
k=g
f:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:m.G0=b+16
return
b:v= *_i32(a,uint32(n))
if v==65535{goto g
}
*_i32(a,uint32(l1)+8)=2
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
goto f
}
a:return
e:n=c
goto b
g: *_i32(a,uint32(l1)+8)=3
goto c
}
func Fn5300(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,h,s,t,i,j,k int32
var l,u,n int32
var v int64
d=0
o=m.G0
b=o-16
m.G0=b
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
g=1
h=b+8
s=Fn11526(m,c,h,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{n=h
goto b
}
i=c
j=9
k=g
e:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f:m.G0=b+16
return
b:v= *_i64(a,uint32(n))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=v&127
goto f
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
goto e
}
a:return
d:n=c
goto b
}
func Fn5557(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var b,d,e,c,h,f,i,j,k,l,n,o,p,q,r,s int32
var t,g int32
_,_=n,q
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+4)
if d==0{goto a
}
e=1
c=int32(*_u8(a,uint32(b)+8))
if c&e!=0{goto d
}
if c&2!=0{goto a
}
f=Fn22901(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
switch f-100{case 0:g=e
goto e
case 1:goto f
default:}
if f==1{goto g
}
c:s= *_i32(a,uint32(l0)+64)
Fn5529(m,s,l0,9121568,233)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:g=0
e:return g
d:h=c&254
*_u8(a,uint32(b)+8)=uint8(h)
return 1
f:j=int32(*_u8(a,uint32(b)+8))
k=j|2
*_u8(a,uint32(b)+8)=uint8(k)
l= *_i32(a,uint32(b)+4)
n=Fn22903(m,l)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return 0
g:p= *_i32(a,uint32(b)+4)
q=Fn22903(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto c
goto c
}
func Fn5709(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,e,E,b,o,j,f,X,F,p,Y,q,r,Z,G,s int32
var aa,t,u,ab,H,k,I,ac,J,K,g,L,c,h,ad,N int32
var ae,v,w,af,O,ag,x,y,ah,P,d,Q,ai,aj,z,A int32
var ak,R,B,C,al,S,i,D,am,T,U,V,l,an,n int32
var ao int64
W=m.G0
e=W-16
m.G0=e
if l2!=4097{n= -1
goto d
}
E=0
b= *_i32(a,uint32(l0)+4)
o=b+32
j= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(o))
X= *_i32(a,uint32(b)+8)
F=X&4
if F!=0{goto g
}
s=3
if uint32(j)<=uint32(f){g=s
goto a
}
aa= *_i32(a,uint32(b)+16)
t=f
u=aa+f<<5+8
h:ab=int32(*_u8(a,uint32(u)))
if ab!=0{k=t
I=s
goto e
}
H=t+1
if j!=H{t=H
u=u+32
goto h
}
g=s
a:L=g
i:if L==3{n=E
goto d
}
c= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(o))
ad= *_i32(a,uint32(b)+8)
N=ad&4
if N!=0{goto j
}
if uint32(c)<=uint32(h){goto b
}
ag= *_i32(a,uint32(b)+16)
x=h
y=ag+h<<5+8
k:ah=int32(*_u8(a,uint32(y)))
if ah!=0{d=x
goto f
}
P=x+1
if c!=P{x=P
y=y+32
goto k
}
b:D= *_i32(a,uint32(e)+12)
am= *_i32(a,uint32(D)+16)
if 4095<uint32(am){n=E
goto d
}
T=4097
base.MemoryFill(m,l1,int32(0),T)
U=4095
V= *_i32(a,uint32(D)+16)
if uint32(U)<=uint32(V){goto l
}
l=V
m:if l!=0{goto n
}
o:an=0
*_u8(a,uint32(l+l1))=uint8(an)
n=T
d:m.G0=e+16
return n
e:if uint32(j)<=uint32(k){g=I
goto a
}
if F!=0{goto p
}
ac= *_i32(a,uint32(b)+16)
J=ac+k<<5
K= *_i32(a,uint32(J)+24)
if K!=0{goto q
}
ao= *_i64(a,uint32(J)+16)
*_i64(a,uint32(e))=ao
r:g=2
goto a
g:p=3
if uint32(j)<=uint32(f){g=p
goto a
}
Y= *_i32(a,uint32(b)+16)
q=f
r=Y+f<<4+8
s:Z=int32(*_u8(a,uint32(r)))
if Z!=0{k=q
I=p
goto e
}
G=q+1
if j!=G{q=G
r=r+16
goto s
}
g=p
goto a
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(k)
goto r
q: *_i32(a,uint32(e+12))=K
L=1
goto i
f:if uint32(c)<=uint32(d){goto b
}
Q=c-1
if N!=0{goto t
}
if d==Q{i=c
goto c
}
aj= *_i32(a,uint32(b)+16)
B=aj+d<<5+40
C=d+1
u:al=int32(*_u8(a,uint32(B)))
if al==0{goto v
}
i=C
c: *_i32(a,uint32(o))=i
goto b
j:if uint32(c)<=uint32(h){goto b
}
ae= *_i32(a,uint32(b)+16)
v=h
w=ae+h<<4+8
w:af=int32(*_u8(a,uint32(w)))
if af!=0{d=v
goto f
}
O=v+1
if c!=O{v=O
w=w+16
goto w
}
goto b
x:z=ai+d<<4+24
A=d+1
y:ak=int32(*_u8(a,uint32(z)))
if ak==0{goto z
}
i=A
goto c
t:if d==Q{i=c
goto c
}
ai= *_i32(a,uint32(b)+16)
goto x
z:R=A+1
if R!=c{z=z+16
A=R
goto y
}
i=c
goto c
v:S=C+1
if S!=c{B=B+32
C=S
goto u
}
i=c
goto c
l:l=U
goto m
n:base.MemoryCopy(m,l1,D+20,l)
goto o
}
func Fn5744(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,c,d,n,o,p,q,r int32
_=o
e=m.G0
b=e-48
m.G0=b
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+32)=0
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+44
*_i32(a,uint32(b)+20)=b+32
g=Fn11538(m,f,8805251,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
Fn5844(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+44)
k=Fn5852(m,j,b+40)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto c
}
c=3
d: *_i32(a,uint32(l1)+8)=c
d= *_i32(a,uint32(b)+40)
if d==0{goto b
}
*_i32(a,uint32(b))=d
n= *(*int32)(unsafe.Add(a,_consts[39]))
o=Fn11991(m,n,0,8635152,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+40)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+48
return
a:return
c:c=2
goto d
}
func Fn5807(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,h,b,i,j,k,d,l,n,o,p,q,r int32
var s int64
_,_,_=j,n,q
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c)+20)
h= *_i32(a,uint32(g))
b= *_i32(a,uint32(c-h))
if b==0{goto c
}
d=int32(*_u16(a,uint32(b)+122))
if d&8!=0{goto d
}
if d&1!=0{goto e
}
p= *(*int32)(unsafe.Add(a,_consts[40]))
q=Fn11991(m,p,0,9067617,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[40]))
j=Fn11991(m,i,0,8521345,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
d:l= *(*int32)(unsafe.Add(a,_consts[40]))
n=Fn11991(m,l,0,9320978,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
e:s=int64(*_u32(a,uint32(b)+12))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=s
return
}
func Fn5831(m*base.Module,l0 int32){a:=m.M
var b,i,d,e,f,c,g,j,k,l,n,o,h,p,q,r int32
var s,t,u,v int32
_=n
b= *_i32(a,uint32(l0)+24)
if b==0{goto c
}
i=int32(*_u8(a,uint32(b)+123))
if i&1!=0{goto c
}
d=1
e= *_i32(a,uint32(b)+92)
if e<=d{goto d
}
f=e
e: *_i32(a,uint32(b)+92)=f-1
c= *_i32(a,uint32(l0)+4)
if c==0{goto b
}
g= *_i32(a,uint32(l0))
j= *_i32(a,uint32(g)+220)
if c==j{goto b
}
k= *_i32(a,uint32(g)+224)
if c==k{goto b
}
l= *_i32(a,uint32(b)+80)
if c==l{goto b
}
n=Fn11207(m,c,3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:h= *_i32(a,uint32(l0)+24)
p=int32(*_u8(a,uint32(h)+122))
if p&32==0{goto c
}
Fn5829(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+24)
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:t= *_i32(a,uint32(l0))
Fn5828(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
d:f=d
goto e
a:return
}
func Fn5835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,c,d,e,i,j,k,l,b,n,f,o int32
g=int32(*_u8(a,uint32(l0)+8))
if l2!=0{goto a
}
c=0
b:if c!=0{goto c
}
d=g
d:if d==0{goto e
}
b= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=b
if f&65280!=0{goto f
}
g:return 0
a:h= *_i32(a,uint32(l2)+24)
c=h
goto b
c:d=0
goto d
e: *_i32(a,uint32(l1)+8)=1
e= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(e)+16)
Fn9461(m,l1,e+20,i,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
k= *(*int32)(unsafe.Add(a,_consts[22]))
if k==0{goto i
}
Fn13803(m,l1)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l1)+8)=0
return-1
}
h:return 0
i:return 0
f:o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
goto g
}
func Fn5838(m*base.Module,l0 int32){a:=m.M
var h,e,i,b,j,c,d,k,f,l,g int32
h=int32(*_u8(a,uint32(l0)+9))
if h!=0{goto a
}
b:b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d:return
a:e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(e))
*_i32(a,uint32(e))=i+1
goto b
c:j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{goto e
}
c= *_i32(a,uint32(b)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto g
}
h:l=0
*_u8(a,uint32(c+f))=uint8(l)
g=d
i: *_i32(a,uint32(l0)+16)=g
goto d
e:g=b
goto i
f:return
g:base.MemoryCopy(m,f,b+20,c)
goto h
}
func Fn6022(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,d,i,j,k,e,l,c,b,n,o int32
_=i
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
d=0
*(*int32)(unsafe.Add(a,_consts[41]))=d
*(*int32)(unsafe.Add(a,_consts[42]))=d
i=Fn11939(m,9325814,12,8927992,1,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[43]))=0
*(*int32)(unsafe.Add(a,_consts[44]))=0
Fn13406(m,23316272,l1,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=8573104
l=Fn37990(m,e,e)
a=m.M
if l!=0{goto d
}
c=10087
e:if c==0{goto b
}
b=m.T0[c].(func(*base.Module)int32)(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=4566
*_i32(a,uint32(b)+4)=4567
*_i32(a,uint32(b))=4568
b:o=m.G0
m.G0=o+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=0
goto e
}
func Fn6038(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
b=m.G0
c=m.G4
if b-c<65536{goto e
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto f
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if g!=0{goto g
}
c:w=m.G0
m.G0=w+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
g:h= *(*int32)(unsafe.Add(a,_consts[45]))
if h==0{goto b
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if i==0{goto h
}
d:l=Fn14248(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[45]))
p=Fn14249(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.T0[o].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[45]))
if s==0{goto b
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if t&1!=0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[47]))
Fn14247(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:goto c
h:j= *(*int32)(unsafe.Add(a,_consts[47]))
Fn14247(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
goto d
}
func Fn6057(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,h,i,j,b,d,k,l,n,e,o,p,q int32
f=m.G0
c=f-16
m.G0=c
g= *_i32(a,uint32(l0)+28)
if g!=0{goto e
}
i=int32(*_u8(a,uint32(l0)+24))
if i==8{goto f
}
d: *_i32(a,uint32(l1)+8)=2
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l1)+8)=2
goto c
}
a:return
g:d=int32(*_u16(a,uint32(b)+148))
if d&1==0{goto c
}
if d&2!=0{goto b
}
k= *_i32(a,uint32(b))
if k==0{goto b
}
l=Fn6489(m,b,9835890,17)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto b
}
e=Fn6501(m,b,c+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{goto b
}
Fn11415(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn6591(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
f:j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-8))
if b!=0{goto g
}
goto d
goto d
}
func Fn6288(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,e,b,k,l,n,d,f,o,p,g,q,r,h,s,i int32
var c int32
j=m.G0
e=16
b=j-e
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
d=2
if l==8{f=l0+e
}else{f=0
}
o=Fn11539(m,k,f,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{return
}
if o== -1{c=d
}else{g= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(g)+8))
if q!=8{c=d
}else{r= *_i32(a,uint32(g))
h= *_i32(a,uint32(r-8))
if h==0{c=d
}else{s= *_i32(a,uint32(h)+88)
if 0<s{i=3
}else{i=2
}
c=i
}
}
}
*_i32(a,uint32(l1)+8)=c
m.G0=b+16
return
}
func Fn6431(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,n,D,E,o,F,p,G,q,r,e,H,s,j,c int32
var I,k,d,J,K,t,L,u,N,v,w,f,O,x,l,g int32
var P,Q,y,R,z int32
var h,S,T,A,i,U,V,B int64
C=int32(*_u8(a,uint32(l0)+8))
switch C-4{case 0:goto i
default:case 3:goto j
}
a:y=0
Fn10898(m,y,2,8884884,y)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
z= -1
k:return z
i:B= *_i64(a,uint32(l0))
if B<=0{goto a
}
*_i64(a,uint32(l1)+16)=B
return 0
j:b= *_i32(a,uint32(l0))
h=0
n=0
D=int32(*_u8(a,uint32(b)+8))
if D&4!=0{goto l
}
p= *_i32(a,uint32(b)+16)
G= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(p+(G|base.I32_wrap_i64(h))<<2))
if q== -1{j=n
goto b
}
r=q
m:e=r+p
T= *_i64(a,uint32(e)+16)
if T!=h{goto e
}
H= *_i32(a,uint32(e)+24)
if H!=0{goto e
}
c=e
f:if c!=0{goto n
}
o:k=0
d= *_i32(a,uint32(l0))
i=1
J=int32(*_u8(a,uint32(d)+8))
if J&4!=0{goto p
}
u= *_i32(a,uint32(d)+16)
N= *_i32(a,uint32(d)+12)
v= *_i32(a,uint32(u+(N|base.I32_wrap_i64(i))<<2))
if v== -1{l=k
goto c
}
w=v
q:f=w+u
V= *_i64(a,uint32(f)+16)
if V!=i{goto g
}
O= *_i32(a,uint32(f)+24)
if O!=0{goto g
}
g=f
h:if g==0{z=k
goto k
}
P=Fn13668(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
*_u8(a,uint32(l1)+24)=uint8(P)
return 0
b:c=j
goto f
l:S=int64(*_u32(a,uint32(b)+20))
if uint64(h)<uint64(S){goto r
}
s:c=0
goto f
r:E= *_i32(a,uint32(b)+16)
o=E+base.I32_wrap_i64(h)<<4
F=int32(*_u8(a,uint32(o)+8))
if F!=0{j=o
goto b
}
goto s
t:j=n
goto b
e:s= *_i32(a,uint32(e)+12)
if s!= -1{r=s
goto m
}
goto t
n:I=int32(*_u8(a,uint32(c)+8))
if I!=4{goto a
}
A= *_i64(a,uint32(c))
if A<=0{goto a
}
*_i64(a,uint32(l1)+16)=A
goto o
c:g=l
goto h
p:U=int64(*_u32(a,uint32(d)+20))
if uint64(i)<uint64(U){goto u
}
v:g=0
goto h
u:K= *_i32(a,uint32(d)+16)
t=K+base.I32_wrap_i64(i)<<4
L=int32(*_u8(a,uint32(t)+8))
if L!=0{l=t
goto c
}
goto v
w:l=k
goto c
g:x= *_i32(a,uint32(f)+12)
if x!= -1{w=x
goto q
}
goto w
d:return 0
}
func Fn6464(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,d,n,f,o,p,c,b,g,h,q,e,i,j,r,s int32
var t,u,k float64
l= *_i32(a,uint32(l1)+24)
d=Fn11470(m,1,l<<2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f= *_i32(a,uint32(l1)+20)
if f!=0{goto b
}
j=0
c:Fn6484(m,l0,d,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
b:o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l1)+16)
c=0
b=p
g=f
d:h=int32(*_u8(a,uint32(b+8)))
if h!=0{goto e
}
e=c
f:i=g-1
if i!=0{c=e
b=b+(32-o<<2&16)
g=i
goto d
}
j=e<<2
goto c
e:if h==5{goto g
}
u=Fn13654(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
k=u
h: *_f32(a,uint32(d+c<<2))=base.F32_demote_f64(k)
e=c+1
goto f
g:t= *_f64(a,uint32(b))
k=t
goto h
}
func Fn6480(m*base.Module,l0 int32){a:=m.M
var b,d,h,e,i,c,f,j,g,k int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+20)
if c!=0{goto f
}
g:return
d:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
h= *_i32(a,uint32(b))
e=h-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto h
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a: *_i32(a,uint32(l0)+16)=0
goto e
h:Fn38023(m,b)
a=m.M
goto a
c:return
f:f= *_i32(a,uint32(c)+4)
if f&64!=0{goto b
}
j= *_i32(a,uint32(c))
g=j-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
if f&128!=0{goto i
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b: *_i32(a,uint32(l0)+20)=0
goto g
i:Fn38023(m,c)
a=m.M
goto b
}
func Fn6507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,e,b,A,B,C,D,j,d,c,f,k,l,n,E,o int32
var p,q,r,g,s,F,t,G,H,u,I,v int32
var w,x,y,h,i int64
z=m.G0
e=z-16
m.G0=e
b=Fn6501(m,l2,e+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto e
}
f:C=int32(*_u16(a,uint32(l2)+148))
if C==0{goto g
}
Fn11567(m,l3,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h:j= -1
if b!=0{u=j
goto b
}
v=j
i:m.G0=e+16
return v
b:Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
v=u
goto i
j:w=0
d=b+1
c:c=d+1
f=int32(*_i8(a,uint32(d)))
k=f&255
if k==32{d=c
goto c
}
if 4294967290<uint32(f-14){d=c
goto c
}
l=1
switch k-43{case 0:n=l
goto d
default:case 2:goto k
}
o=c-1
p=f
q=l
l:r=p-48
if uint32(r)<=9{goto m
}
h=w
n:if q!=0{goto o
}
i=h
p:G=int32(*_u16(a,uint32(l2)+148))
if G==0{goto q
}
Fn11565(m,l3,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r:u=0
goto b
a:return 0
e:B=int32(*_u8(a,uint32(b)))
if B==58{goto j
}
goto f
g: *_i32(a,uint32(l1)+8)=2
goto h
d:E=int32(*_i8(a,uint32(c)))
o=c
p=E
q=n
goto l
k:n=0
goto d
m:g=o+1
s=r
x=w
s:y=x*10-base.I64_extend_i32_u(s)
F=int32(*_i8(a,uint32(g)))
t=F-48
if uint32(t)<10{g=g+1
s=t
x=y
goto s
}
h=y
goto n
o:i=0-h
goto p
q: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
goto r
}
func Fn6526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,g,p,ap,q,I,h,aq,J,r,c,b,s,i,ar,K int32
var f,L,d,as,N,O,j,P,t,u,at,au,Q,k,R,av int32
var v,S,T,U,V,w,aw,W,ax,X,l,Y,x,y,ay,az int32
var Z,n,aa,aA,z,ab,ac,ad,ae,A,aB,af,aC,ag,ah,B int32
var ai,C,D,aD,aj,o,ak,al,E,aE,aF,F,am,an,G,aG int32
var ao,aH,e,aI,aJ,aK int32
H=l1+20
g= *_i32(a,uint32(l1)+16)
p= *_i32(a,uint32(l2)+136)
if p==0{goto g
}
ap= *_i32(a,uint32(p)+16)
q=ap+g
I=1
h=Fn11470(m,q+I,I)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
J= *_i32(a,uint32(l2)+136)
r= *_i32(a,uint32(J)+16)
if r!=0{goto h
}
i:if g==0{c=h
b=q
goto d
}
base.MemoryCopy(m,h+r,H,g)
c=h
b=q
d:if l3!=0{goto j
}
k:Fn6484(m,l0,c,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
if p!=0{goto l
}
e:return
g:c=H
b=g
goto d
c:return
h:base.MemoryCopy(m,h,J+20,r)
goto i
j:s=0
if b<=s{f=s
goto f
}
i=s
m:ar=int32(*_u8(a,uint32(c+i)))
if ar==123{f=i
goto f
}
K=i+1
if b!=K{i=K
goto m
}
n:if b<=0{goto o
}
O=0
if b!=1{goto p
}
V=c
w=O
q:aw=int32(*_u8(a,uint32(V)))
W=8
ax=int32(*_u16(a,uint32((aw^int32(uint32(w&65280)>>(uint(W)%32)))<<1)+uint32(_consts[49])))
e=ax^w<<(uint(W)%32)
a:aI=e&16383
*_u16(a,uint32(l3))=uint16(aI)
goto k
r:if d<=0{goto s
}
ag=c+f
ah=0
if d!=1{goto t
}
an=ag
G=ah
u:aG=int32(*_u8(a,uint32(an)+1))
ao=8
aH=int32(*_u16(a,uint32((aG^int32(uint32(G&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[49])))
e=aH^G<<(uint(ao)%32)
goto a
b:if b<=0{goto v
}
X=0
if b!=1{goto w
}
ae=c
A=X
x:aB=int32(*_u8(a,uint32(ae)))
af=8
aC=int32(*_u16(a,uint32((aB^int32(uint32(A&65280)>>(uint(af)%32)))<<1)+uint32(_consts[49])))
e=aC^A<<(uint(af)%32)
goto a
y:if f^-1+b==d{goto b
}
if d!=0{goto r
}
goto b
f:if b==f{goto n
}
L=f+1
if b<=L{goto b
}
d=0
z:as=int32(*_u8(a,uint32(d+(c+L))))
if as==125{goto y
}
N=d+1
if f^-1+b!=N{d=N
goto z
}
goto b
o:e=0
goto a
p:j=c
P=b&2147483646
t=O
A:u=1
at=int32(*_u8(a,uint32(j+u)))
au=int32(*_u8(a,uint32(j)))
Q=65280
k=8
R=int32(*_u16(a,uint32((au^int32(uint32(t&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[49])))
av=int32(*_u16(a,uint32((at^int32(uint32((R^t<<(uint(k)%32))&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[49])))
v=av^R<<(uint(k)%32)
S=2
T=j+S
U=P-S
if U!=0{j=T
P=U
t=v
goto A
}
if b&1==0{e=v
goto a
}
V=T
w=v
goto q
v:e=0
goto a
w:l=c
Y=b&2147483646
x=X
B:y=1
ay=int32(*_u8(a,uint32(l+y)))
az=int32(*_u8(a,uint32(l)))
Z=65280
n=8
aa=int32(*_u16(a,uint32((az^int32(uint32(x&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[49])))
aA=int32(*_u16(a,uint32((ay^int32(uint32((aa^x<<(uint(n)%32))&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[49])))
z=aA^aa<<(uint(n)%32)
ab=2
ac=l+ab
ad=Y-ab
if ad!=0{l=ac
Y=ad
x=z
goto B
}
if b&1==0{e=z
goto a
}
ae=ac
A=z
goto x
s:e=0
goto a
t:B=ag
ai=d&2147483646
C=ah
C:D=1
aD=int32(*_u8(a,uint32(B+D)))
aj=65280
o=8
ak=int32(*_u16(a,uint32((aD^int32(uint32(C&aj)>>(uint(o)%32)))<<(uint(D)%32))+uint32(_consts[49])))
al=2
E=B+al
aE=int32(*_u8(a,uint32(E)))
aF=int32(*_u16(a,uint32((int32(uint32((ak^C<<(uint(o)%32))&aj)>>(uint(o)%32))^aE)<<(uint(D)%32))+uint32(_consts[49])))
F=aF^ak<<(uint(o)%32)
am=ai-al
if am!=0{B=E
ai=am
C=F
goto C
}
if d&1==0{e=F
goto a
}
an=E
G=F
goto u
l:Fn11415(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
goto e
goto e
}
func Fn6972(m*base.Module,l0 int32)int32{a:=m.M
var d,c,b,e,j,k,l,n,o,p,q,r,s,t,f,g int32
var h,u,i int32
d= *_i32(a,uint32(l0)+uint32(_consts[50]))
if d!=0{goto b
}
c:u= *_i32(a,uint32(l0))
i=0
*_u16(a,uint32(u)+148)=uint16(i)
return i
b:c=l0+24
b=d
d:e=int32(*_u16(a,uint32(b)+4))
j= *_i32(a,uint32(c+e<<2))
k= *_i32(a,uint32(j))
l=int32(*_u16(a,uint32(k)+148))
if l==1{goto e
}
f:h= *_i32(a,uint32(b)+12)
if h!=0{b=h
goto d
}
goto c
e:n= *_i32(a,uint32(c+base.I32_extend16_s(e)<<2))
o= *_i32(a,uint32(n))
p=Fn6957(m,o,9835890,17)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto g
}
s=int32(*_u16(a,uint32(b)+4))
t= *_i32(a,uint32(c+s<<2))
f= *_i32(a,uint32(t))
g=0
*_u16(a,uint32(f)+148)=uint16(g)
*_u8(a,uint32(f)+93)=uint8(g)
goto f
a:return 0
g:Fn6968(m,l0,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return-1
}
func Fn7005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,e,h,i,j,k,l,d,n,o,p,q,r,f,s int32
var t,b int32
var u,v int64
c= -1
g= *_i32(a,uint32(l1)+uint32(_consts[51]))
if g!=42{b=c
goto a
}
u= *_i64(a,uint32(l1)+uint32(_consts[52]))
if u!=2{b=c
goto a
}
e=l1+83032
h=Fn6959(m,l1,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{b=c
goto a
}
j= *_i32(a,uint32(l1)+uint32(_consts[51]))
if j!=36{b=c
goto a
}
k= *_i32(a,uint32(l1)+uint32(_consts[53]))
l= *_i32(a,uint32(l1)+uint32(_consts[52]))
d=Fn6495(m,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if d==0{b=c
goto a
}
v=Fn37978(m,d,0,10)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i64(a,uint32(l3))=v
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q=Fn6959(m,l1,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{b=c
goto a
}
if 3<uint32(l2){b=c
goto a
}
f=0
s= *_i32(a,uint32(l2<<2)+uint32(_consts[54]))
Fn6982(m,l0,l1,1,s,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn7007(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var j,b,g,c,d,k,l,n,o,p,q,r,h,e int32
var f,i int64
j=m.G0
b=j-32
m.G0=b
g= -1
if base.I32_wrap_i64(l2)&1!=0{e=g
goto b
}
if l2!=0{goto c
}
d:e=0
b:m.G0=b+32
return e
c:c=0
f=0
e:d=Fn6501(m,l0,b+28)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{e=g
goto b
}
if f&1==0{goto f
}
l= *_i32(a,uint32(b)+28)
Fn6502(m,l0,d,l,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn37997(m,c)
a=m.M
Fn11557(m,l1,c,o,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11415(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=c
g:i=f+1
if l2!=i{c=h
f=i
goto e
}
goto d
a:return 0
f:h=d
goto g
}
func Fn7262(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,d,j,k,e,l,f,b,n,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-16))
if c==0{goto d
}
f= *_i32(a,uint32(c))
if f==0{goto a
}
b= *_i32(a,uint32(f)+12)
if b==0{goto a
}
*_i32(a,uint32(l1))=b
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto e
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
*_i32(a,uint32(l1)+8)=262
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:return
d:d= *(*int32)(unsafe.Add(a,_consts[22]))
if d!=0{goto g
}
h:e=0
Fn13876(m,e,8521472,e)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
return
g:j= *_i32(a,uint32(d)+16)
k= *(*int32)(unsafe.Add(a,_consts[55]))
if j==k{goto b
}
goto h
a: *_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7264(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,d,e,k,l,f,n,c,o,p int32
var q int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(j-16))
if d==0{goto e
}
c= *_i32(a,uint32(d))
if c!=0{goto f
}
b: *_i32(a,uint32(l1)+8)=1
a:m.G0=b+16
return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
c:return
e:e= *(*int32)(unsafe.Add(a,_consts[22]))
if e!=0{goto g
}
h:f=0
Fn13876(m,f,8521472,f)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto a
g:k= *_i32(a,uint32(e)+16)
l= *(*int32)(unsafe.Add(a,_consts[55]))
if k==l{goto a
}
goto h
i:q= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+8)=q
Fn7101(m,b+8,l1,1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
goto a
f:o= *_i32(a,uint32(c)+28)
if o&33554431!=0{goto i
}
goto b
goto b
}
func Fn7413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l int32
var c int64
if l5!=16{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if d&1==0{goto b
}
b=0
Fn13876(m,b,8767830,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return-1
b:f= *(*int32)(unsafe.Add(a,_consts[56]))
if f==2{goto d
}
if l5==8{goto c
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if h&1==0{goto c
}
Fn7365(m,8485191)
a=m.M
i=m.ExcPending
if i==0{return-1
}
a:return 0
d:Fn7367(m,2,8875545)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
c:j= *_i32(a,uint32(l0))
c=Fn13420(m,l1,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if!(c<0){*_i64(a,uint32(l2+l3))=c
return 0
}
Fn10898(m,8398105,2,9434378,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
}
func Fn7414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l int32
var c int64
if l5!=16{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if d&1==0{goto b
}
b=0
Fn13876(m,b,8767830,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return-1
b:f= *(*int32)(unsafe.Add(a,_consts[56]))
if f==2{goto d
}
if l5==8{goto c
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if h&1==0{goto c
}
Fn7365(m,8485191)
a=m.M
i=m.ExcPending
if i==0{return-1
}
a:return 0
d:Fn7367(m,2,8875545)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
c:j= *_i32(a,uint32(l0))
c=Fn13420(m,l1,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if!(c<=0){*_i64(a,uint32(l2+l3))=c
return 0
}
Fn10898(m,8643908,2,9435304,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return-1
}
func Fn7428(m*base.Module,l0 int32)int32{a:=m.M
var b,e,i,c,j,k,f,l,d,n,o,g,p,q,h int32
_=i
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+20)
if e!= -1{goto d
}
e:c= *_i32(a,uint32(b))
if c!=0{goto f
}
g:d= *_i32(a,uint32(b)+4)
n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(d))
g=o-1
*_i32(a,uint32(d))=g
if g!=0{goto b
}
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
*_i32(a,uint32(l0))=h
return h
d:i=Fn14042(m,e)
a=m.M
*_i32(a,uint32(b)+20)= -1
goto e
f:j=int32(*_u8(a,uint32(c)+4))
if j&64!=0{goto c
}
k= *_i32(a,uint32(c))
f=k-1
*_i32(a,uint32(c))=f
if f!=0{goto c
}
Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c: *_i32(a,uint32(b))=0
goto g
a:return 0
}
func Fn7486(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,b,k,l,n,d,e,f,o,g,c,p,h int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
k=int32(*_u8(a,uint32(b-32)))
if k!=0{goto b
}
c: *_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
d:return
e:n= *_i32(a,uint32(b-40))
d= *_i32(a,uint32(n-72))
if d!=0{goto f
}
g:f=0
Fn13876(m,f,9022258,f)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(l1)+8)=2
return
b:l= *_i32(a,uint32(b-44))
if l!=3{goto e
}
goto c
h:g= *_i32(a,uint32(e)+12)
if g!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=2
return
f:e= *_i32(a,uint32(d))
if e!=0{goto h
}
goto g
i:c=g
k:p= *_i32(a,uint32(c)+4)
if p==1{goto l
}
h= *_i32(a,uint32(c)+24)
if h!=0{c=h
goto k
}
goto j
l: *_i32(a,uint32(l1)+8)=3
return
}
func Fn7487(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,c,f,n,o,d,g,h,i,p,e,j,q,b,r int32
var s int64
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
f=c-32
n=int32(*_u8(a,uint32(f)))
if n==0{goto a
}
o= *_i32(a,uint32(c-44))
if o==3{goto a
}
d=c-40
g= *_i32(a,uint32(f))
if g&65280==0{b=d
goto b
}
if g&255==10{goto d
}
e=d
e:j= *_i32(a,uint32(e))
q= *_i32(a,uint32(j))
*_i32(a,uint32(j))=q+1
b=e
b:s= *_i64(a,uint32(b))
r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=r
*_i64(a,uint32(l1))=s
a:return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
return
d:h= *_i32(a,uint32(d))
i=h+8
p=int32(*_u8(a,uint32(h)+17))
if p==0{b=i
goto b
}
e=i
goto e
}
func Fn7522(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,o,p,h,i,f,j,k,l,b,c,q,n,r,d int32
e=1
g= *_i32(a,uint32(l0)+80)
o=int32(*_u8(a,uint32(g)+40))
if o==0{d=e
goto a
}
p= *_i32(a,uint32(g)+32)
h= *_i32(a,uint32(p-72))
if h==0{d=e
goto a
}
i= *_i32(a,uint32(h))
if i==0{d=e
goto a
}
f= *_i32(a,uint32(i)+8)
if f==0{goto b
}
j=Fn37997(m,f)
a=m.M
k=0
if k<j{goto c
}
l=k
d:b=l
e:c=Fn11462(m,(b+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l1))=c
r=0
*_u8(a,uint32(b+n))=uint8(r)
d=262
a: *_i32(a,uint32(l1)+8)=d
return
b:b=0
goto e
c:l=j
goto d
f:return
g:base.MemoryCopy(m,n,f,b)
goto h
}
func Fn7583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,g,h,i,j,d,e,k,l,n,o,p,q,r int32
b= *_i32(a,uint32(l1)+16)
if b==0{goto b
}
f= *_i32(a,uint32(b))
switch f{case 0:goto d
case 1,2:goto e
case 3,4,5:goto f
default:}
Fn13870(m,1,8650160,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q=Fn7526(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
f:d= *_i32(a,uint32(b)+28)
if d==0{goto c
}
e= *_i32(a,uint32(d))
if base.B2i32(e!=300)&base.B2i32(e!=7)!=0{goto c
}
k=Fn7544(m,l0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
e:i=Fn7555(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
d:c= *_i32(a,uint32(b)+28)
if c==0{goto b
}
if l1==c{goto b
}
g=Fn7529(m,l0,c,l2)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
c:n=Fn7550(m,l0,l1,l2,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
}
func Fn7756(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,p,b,q,h,i,r,c,j,k,l,s,d,n,e,t int32
var u,v,w,o,f int32
switch l5-16{case 0,16:goto c
default:}
a:if l1!=0{goto d
}
o=0
e: *_i32(a,uint32(l2+l3))=o
f=0
b:return f
c:g= -1
p= *_i32(a,uint32(l1)+16)
b=l1+20
q=Fn37997(m,b)
a=m.M
if p!=q{f=g
goto b
}
h=59
i=Fn37989(m,b,h)
a=m.M
r=int32(*_u8(a,uint32(i)))
if r==h{goto f
}
c=0
g:if c!=0{goto h
}
e=b
i:t= *(*int32)(unsafe.Add(a,_consts[59]))
if t==0{goto a
}
u=int32(*_u8(a,uint32(e)))
if u==0{goto a
}
v=Fn10881(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
if v!=0{f=g
goto b
}
goto a
f:c=i
goto g
h:j=c+1
k=59
l=Fn37989(m,j,k)
a=m.M
s=int32(*_u8(a,uint32(l)))
if s==k{goto k
}
d=0
l:if d!=0{goto m
}
n=j
n:e=n
goto i
k:d=l
goto l
m:n=d+1
goto n
j:return 0
d:o=l1+20
goto e
}
func Fn8240(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,d,f,g,h,o,e,i,p,c,q int32
var r int64
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-20))
if b!=0{goto c
}
d: *_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
return
e:d=b+8
f= *_i32(a,uint32(b)+16)
if f&65280==0{c=d
goto a
}
if f&255==10{goto f
}
e=d
g:i= *_i32(a,uint32(e))
p= *_i32(a,uint32(i))
*_i32(a,uint32(i))=p+1
c=e
a:r= *_i64(a,uint32(c))
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=r
return
c:n=int32(*_u8(a,uint32(b)+16))
if n!=0{goto e
}
goto d
f:g= *_i32(a,uint32(d))
h=g+8
o=int32(*_u8(a,uint32(g)+17))
if o==0{c=h
goto a
}
e=h
goto g
}
func Fn8381(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,d,b,n,e,o,f,p,c,q,g,r int32
var s,t int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
d=l0+16
b= *_i32(a,uint32(d))
n= *_i32(a,uint32(b-56))
if n== -1{goto f
}
f=b-128
Fn8376(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i64(a,uint32(b+-64))=0
c= *_i32(a,uint32(b-104))
if c==0{goto c
}
q= *_i32(a,uint32(c)+64)
g= *_i32(a,uint32(q)+20)
if g==0{goto c
}
m.T0[g].(func(*base.Module,int32))(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:Fn8382(m,d,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=m.G0
m.G0=t+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
f:e=0
Fn13876(m,e,9057933,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn8404(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,l,d,n,e,o,c,p,f,q,r int32
var s int32
var t int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(b-56))
if l== -1{goto f
}
e=b-128
Fn8376(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(b+-64))=0
c= *_i32(a,uint32(b-104))
if c==0{goto c
}
p= *_i32(a,uint32(c)+64)
f= *_i32(a,uint32(p)+20)
if f==0{goto c
}
m.T0[f].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c:t= *_i64(a,uint32(b-48))
Fn8405(m,e,t)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
f:d=0
Fn13876(m,d,9057933,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn8411(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,l,d,n,e,o,c,p,f,q,r int32
var s,t,u int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(b-56))
if l== -1{goto f
}
e=b-128
Fn8376(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(b+-64))=0
c= *_i32(a,uint32(b-104))
if c==0{goto c
}
p= *_i32(a,uint32(c)+64)
f= *_i32(a,uint32(p)+20)
if f==0{goto c
}
m.T0[f].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c:r= *_i32(a,uint32(b-16))
Fn13316(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn8412(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
f:d=0
Fn13876(m,d,9057933,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn8445(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,c,n,f,o,d,g,h,i,p,e,j,q,b,r int32
var s int64
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(c-56))
if n== -1{goto c
}
d=c-48
g= *_i32(a,uint32(c-40))
if g&65280==0{b=d
goto a
}
if g&255==10{goto d
}
e=d
e:j= *_i32(a,uint32(e))
q= *_i32(a,uint32(j))
*_i32(a,uint32(j))=q+1
b=e
a:s= *_i64(a,uint32(b))
r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=r
*_i64(a,uint32(l1))=s
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
f:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
return
d:h= *_i32(a,uint32(d))
i=h+8
p=int32(*_u8(a,uint32(h)+17))
if p==0{b=i
goto a
}
e=i
goto e
}
func Fn8452(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,g,k,c,l,n,d,o,p,e,q,r,f,s int32
var t,u,v,h int32
var w int64
i=m.G0
b=i-16
m.G0=b
w= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=w+1
j= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l1)+12)
k=int32(*_u8(a,uint32(g)+6))
if k&4==0{e=g
goto b
}
c=Fn11446(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,c,n,int32(156))
d= *_i32(a,uint32(c)+8)
o=int32(*_u8(a,uint32(d)+4))
if o&64!=0{e=c
goto b
}
p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+1
e=c
b:q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l1)+20)
f=0
Fn12023(m,e,q,r,b,f,f,j,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn13668(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=b+16
if t!=0{goto c
}
h=2
d:return h
a:return 0
c:h=0
goto d
}
func Fn8547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,u,h,i,v,j,k,l,n,o,p,q int32
var r,w,x int64
var s,t,y,b,c float64
d=0
e= *_i32(a,uint32(l0)+24)
if e==d{goto b
}
s=Fn13787(m,e+20,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h= *_i32(a,uint32(l1)+24)
if h==0{goto c
}
i=h
t=s
d:y=Fn13787(m,i+20,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=t
c=y
e:if base.F64_lt(b,c)!=0{goto f
}
j=1
g:if base.F64_ne(b,c)!=0{goto h
}
k=0
i:l=k
j:n=d-l
if n!=0{goto k
}
o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(l1)+12)
q=base.B2i32(uint32(p)<uint32(o))-base.B2i32(uint32(o)<uint32(p))
l:return q
c:x= *_i64(a,uint32(l1)+16)
b=s
c=base.F64_convert_i64_s(x)
goto e
b:r= *_i64(a,uint32(l0)+16)
f= *_i32(a,uint32(l1)+24)
if f!=0{i=f
t=base.F64_convert_i64_s(r)
goto d
}
w= *_i64(a,uint32(l1)+16)
if w<r{goto m
}
g= -1
n:l=g
goto j
m:g=1
goto n
a:return 0
f:j= -1
goto g
h:k=j
goto i
k:q=n
goto l
}
func Fn8781(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,e,g,n,o,h,f,c,d,p,i,q int32
j=m.G0
b=j-4096
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[60]))
if b==0{goto d
}
n=Fn37997(m,e)
a=m.M
if 4096<uint32(n+1){goto e
}
o=Fn37991(m,b,e)
a=m.M
h=o
f:f=h
a:if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+4096
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
h:return
d:g=Fn37993(m,e)
a=m.M
if g!=0{h=g
goto f
}
*(*int32)(unsafe.Add(a,_consts[35]))=48
f=0
goto a
e: *(*int32)(unsafe.Add(a,_consts[35]))=68
f=0
goto a
g:c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
q=0
*_u8(a,uint32(c+i))=uint8(q)
goto b
i:base.MemoryCopy(m,i,b,c)
goto j
}
func Fn8805(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,c,d,n,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+20)
h= *(*int32)(unsafe.Add(a,_consts[61]))
if b==h{goto d
}
e:i=int32(*_u8(a,uint32(b)+16))
if i!=0{goto f
}
g:k=int32(*_u8(a,uint32(b)+16))
if k!=0{goto h
}
i:c= *_i32(a,uint32(b))
if c!=0{goto j
}
k:Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d: *(*int32)(unsafe.Add(a,_consts[61]))=0
goto e
f:Fn13803(m,b+8)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(b)+16)=0
goto g
}
a:return
h:Fn13803(m,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto i
j:d= *_i32(a,uint32(c)+4)
if d!=0{goto l
}
b:Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=0
goto k
l:m.T0[d].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn9028(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,b,h,i,j,d,k,l,e,n,o,p,q,r int32
var s int32
_,_=i,r
f= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1)+44)
Fn11106(m,f,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l1)+48)
if b==0{goto b
}
*_i32(a,uint32(l1)+48)=0
h= *_i32(a,uint32(b)+164)
i=Fn13312(m,h,base.I64_rotl(base.I64_extend_i32_u(l1),int64(61)))
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(b)+164)
k= *_i32(a,uint32(d)+24)
if k!=0{goto b
}
Fn13313(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(b)+164)
n=int32(*_u8(a,uint32(b)+80))
if n&1!=0{goto c
}
Fn11415(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d: *_i32(a,uint32(b)+164)=0
b: *_i64(a,uint32(l1)+40)= -4294967296
p=0
*_u8(a,uint32(l1)+32)=uint8(p)
q= *_i32(a,uint32(l0)+4)
r=Fn13312(m,q,base.I64_extend_i32_s(c))
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
c:Fn38023(m,e)
a=m.M
goto d
}
func Fn9046(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,e,i,b,j,c,k,l,n,o,f,p,d,q,g,r int32
_=n
h= *_i32(a,uint32(l0)+28)
if h!=1{goto b
}
c= *_i32(a,uint32(l0)+16)
k=int32(*_u8(a,uint32(c-24)))
if k==0{goto c
}
f=c-40
Fn13803(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d= *_i32(a,uint32(l0)+48)
q= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(c-32))=g
*_i32(a,uint32(c-36))=q
*_i32(a,uint32(f))=d
if g&65280!=0{goto d
}
e:return
b:e=1
Fn11502(m,e,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[62]))
n=Fn11970(m,l,8667581,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:r= *_i32(a,uint32(d))
*_i32(a,uint32(d))=r+1
goto e
}
func Fn9054(m*base.Module,l0 int32)int32{a:=m.M
var S,T,b,U,l,V,p,h,n,W,q,X,Y,r,i,s int32
var Z,f,g,t,aa,o,u,v,ab,w,ac,x,y,z,j,A int32
var k,B,C,D,E,F,G,c,d,H,I,J,K,L,N,O int32
var P,Q int32
var e,ad,ae,af,ag,ah,ai,aj,ak,al,am,R int64
S= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4+104)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
e=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
l=b+56
Fn13598(m,l,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
p=0
*_i32(a,uint32(l)+24)=p
h= *_i32(a,uint32(l0)+24)
if h==p{goto a
}
n=b+88
W=int32(*_u8(a,uint32(l0)+19))
if W&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[63]))
Y= *_i32(a,uint32(X+q))
r=Y
d:i= *_i32(a,uint32(r))
s=i+h<<4
Z=int32(*_u8(a,uint32(l0)))
if Z!=1{goto e
}
z=h&3
if z!=0{goto f
}
F=n
G=i
g:if uint32((h-1)&268435455)<3{goto a
}
c=F
d=G
h:af= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=af
ag= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ag
H=24
ah= *_i64(a,uint32(d+H))
*_i64(a,uint32(c+H))=ah
I=16
ai= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ai
J=40
aj= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=aj
K=32
ak= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=ak
L=48
al= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=al
N=56
am= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=am
O= -64
P=d-O
if P!=s{c=c-O
d=P
goto h
}
a:R=0
*_i64(a,uint32(b)+32)=R
Q=0
*_i32(a,uint32(b)+8)=Q
*_i64(a,uint32(b))=R
*_i32(a,uint32(b)+40)=Q
*_i64(a,uint32(b)+44)=4294967295
*_i32(a,uint32(b)+24)=1
return l
b:return 0
c:r=l0+32
goto d
e:f=n
g=i
i:t=4
aa= *_i32(a,uint32(g+t))
o= *_i32(a,uint32(g))
u=8
v= *_i32(a,uint32(g+u))
*_i32(a,uint32(f+u))=v
*_i32(a,uint32(f+t))=aa
*_i32(a,uint32(f))=o
if v&65280!=0{goto j
}
k:w=12
ac= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=ac
x=16
y=g+x
if y!=s{f=f+x
g=y
goto i
}
goto a
j:ab= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ab+1
goto k
f:j=n
A=z
k=i
l:ad= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ad
ae= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ae
B=16
C=j+B
D=k+B
E=A-1
if E!=0{j=C
A=E
k=D
goto l
}
F=C
G=D
goto g
}
func Fn9184(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,d,l,e,b,f,n,g,h,i,j,o,p,q,r int32
var s,t,u int32
var v int64
c=1
k= *_i32(a,uint32(l0)+28)
if k!=c{goto b
}
b=l0+48
f=9
n=int32(*_u8(a,uint32(l0)+56))
if n==f{goto c
}
g=14
h=b
i=f
j=1
d:Fn11503(m,i,j,0,g,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:p= *_i32(a,uint32(b))
q= *(*int32)(unsafe.Add(a,_consts[64]))
r=Fn13504(m,p,8546585,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto e
}
f:return
b:d=1
Fn11502(m,d,d)
a=m.M
l=m.ExcPending
if l==0{e=0
g=e
h=0
i=c
j=e
goto d
}
a:return
e: *(*int32)(unsafe.Add(a,_consts[65]))=1
t= *_i32(a,uint32(b))
Fn13501(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=0
*_i32(a,uint32(l1)+8)=4
v=int64(*(*int32)(unsafe.Add(a,_consts[66])))
*_i64(a,uint32(l1))=v
goto f
}
func Fn9639(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,h,i,j,b,k,c,l,n,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
d=1
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-4))
j= *_i32(a,uint32(i)+12)
switch j-d{case 0:goto c
case 1:goto d
case 2:b=9389509
goto a
case 3:goto e
case 4:goto f
default:e=d
}
g: *_i32(a,uint32(l1)+8)=e
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
h:return
a:k= *(*int32)(unsafe.Add(a,_consts[67]))
c=Fn11959(m,k,b)
a=m.M
l=m.ExcPending
if l!=0{goto h
}
n= *_i32(a,uint32(c))
*_i32(a,uint32(c))=n+1
*_i32(a,uint32(l1))=c
e=776
goto g
d:b=8879729
goto a
f:b=8395819
goto a
c:b=8749116
goto a
e:b=9374426
goto a
}
func Fn9664(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,j,b,k,l,n,o,d,p,q,e,r,s int32
var t,u,v,f,w int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(c)+292)
b=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0-4))
n= *_i32(a,uint32(l0-8))
o= *_i32(a,uint32(n)+8)
d=m.T0[o].(func(*base.Module,int32)int32)(m,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto d
}
*_i32(a,uint32(b-4))=d
Fn13604(m,b,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=b
e:w=m.G0
m.G0=w+32
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:q= *_i32(a,uint32(b))
e=q-1
*_i32(a,uint32(b))=e
if e==0{goto f
}
s= *_i32(a,uint32(b)+4)
if s&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:Fn11491(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
goto e
f:Fn13596(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn9741(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,d,f,g,h,b,n,c,o,p,e,i,q int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
d= *_i32(a,uint32(l1))
if d==0{goto c
}
g= *_i32(a,uint32(l1)+4)
if g==d{goto d
}
b=g-d
n= *_i32(a,uint32(l2))
c=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l2,b)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if c==0{goto f
}
if b!=0{goto g
}
h: *_i32(a,uint32(l0))=c
e=c+b
a: *_i32(a,uint32(l0)+4)=e
i=1
i:q=m.G0
m.G0=q+32
return i
b:base.Wasm_trap_unreachable()
for{}
c:f=0
*_i32(a,uint32(l0))=f
e=f
goto a
d:h=9176619
*_i32(a,uint32(l0))=h
e=h
goto a
e:return 0
f:i=0
goto i
g:p= *_i32(a,uint32(l1))
base.MemoryCopy(m,c,p,b)
goto h
}
func Fn9896(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,c,f,g,h,d,q,r,s,i,t,b,j,u int32
var v,w,k,l,x,y,e,z int32
_=r
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
c=2
f= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(f)+24))
h= *_i32(a,uint32(g<<(uint(c)%32))+uint32(_consts[68]))
if h!=0{goto d
}
b=g
e:j= *(*int32)(unsafe.Add(a,_consts[69]))
u= *_i32(a,uint32(j))
if uint32(b)<uint32(u){goto f
}
k=0
g:if k==0{e=c
goto a
}
l= *_i32(a,uint32(b<<2)+uint32(_consts[70]))
if l==0{e=c
goto a
}
x=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=x
a:z=m.G0
m.G0=z+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:d=h
h:q= *_i32(a,uint32(d))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
i= *_i32(a,uint32(d)+4)
if i!=0{d=i
goto h
}
t=int32(*_u8(a,uint32(f)+24))
b=t
goto e
b:return 0
f:v= *_i32(a,uint32(j)+4)
w=int32(*_u8(a,uint32(v+int32(uint32(b)>>3))))
k=w&(int32(1)<<(uint(b&7)%32))
goto g
}
func Fn9945(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,d,g,n,o,h,b,p,i,j,e,f,q,r,k int32
var s,t int32
l=l1
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
d= *_i32(a,uint32(l0))
if d==0{goto a
}
g=1
if uint32(c-g)<uint32(d+g){goto a
}
n= *_i32(a,uint32(l0)+8)
e=n
f=d
b: *_u8(a,uint32(e+f))=uint8(l)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0))
k=1
s=0
*_u8(a,uint32(q+r+k))=uint8(s)
t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=t+k
return
a:o= *_i32(a,uint32(l0)+8)
h=1025
b=Fn38025(m,o,c+h)
a=m.M
*_i32(a,uint32(l0)+8)=b
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=p+h
i= *_i32(a,uint32(l0))
if i!=0{e=b
f=i
goto b
}
j=0
*_u8(a,uint32(b))=uint8(j)
e=b
f=j
goto b
}
func Fn9990(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,ae,af,d,ag,k,l,H,ah,ai,I,e,aj,J,K,n int32
var o,ak,al,L,am,an,ao,ap,N,aq,b,p,q,ar,as,O int32
var f,at,P,Q,r,s,au,av,aw,ax,ay,g,t,u,az,aA int32
var R,h,aB,S,T,v,w,aC,aD,aE,aF,x,aG,aH,y,aI int32
var c,z,A,aJ,aK,U,i,aL,V,W,B,C,aM,aN,aO,aP int32
var aQ,aR,D,E,X,aS,aT,Y,j,aU,Z,aa,F,G,aV,aW int32
var ab,aX,aY,ac,aZ int32
ad=m.G0
ae=m.G4
if ad-ae<65536{goto m
}
af=m.G0
d=af-16
m.G0=d
ag=32
k= *_i32(a,uint32(l1)+4)
if k==0{goto b
}
l= *_i32(a,uint32(l1))
if l==0{goto b
}
H=1
if uint32(k-H)<uint32(l+H){goto b
}
ah= *_i32(a,uint32(l1)+8)
n=ah
o=l
g: *_u8(a,uint32(n+o))=uint8(ag)
ak= *_i32(a,uint32(l1)+8)
al= *_i32(a,uint32(l1))
L=1
am=0
*_u8(a,uint32(ak+al+L))=uint8(am)
an= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=an+L
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(l0)+4)
N=Fn9972(m,ao,ap,d+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b= *_i32(a,uint32(d)+12)
p= *_i32(a,uint32(l1)+4)
if p==0{goto c
}
q= *_i32(a,uint32(l1))
if q==0{goto c
}
if uint32(p-1)<uint32(b+q){goto c
}
ar= *_i32(a,uint32(l1)+8)
r=ar
s=q
h:if b!=0{goto n
}
o:au= *_i32(a,uint32(l1)+8)
av= *_i32(a,uint32(l1))
aw=0
*_u8(a,uint32(au+av+b))=uint8(aw)
ax= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ax+b
Fn11415(m,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g=2
t= *_i32(a,uint32(l1)+4)
if t==0{goto d
}
u= *_i32(a,uint32(l1))
if u==0{goto d
}
if uint32(t-1)<uint32(g+u){goto d
}
az= *_i32(a,uint32(l1)+8)
v=az
w=u
i:base.MemoryCopy(m,v+w,int32(9597001),g)
aC= *_i32(a,uint32(l1)+8)
aD= *_i32(a,uint32(l1))
aE=0
*_u8(a,uint32(aC+aD+g))=uint8(aE)
aF= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aF+g
x= *_i32(a,uint32(l0)+8)
if x!=0{goto p
}
q:aR=34
D= *_i32(a,uint32(l1)+4)
if D==0{goto e
}
E= *_i32(a,uint32(l1))
if E==0{goto e
}
X=1
if uint32(D-X)<uint32(E+X){goto e
}
aS= *_i32(a,uint32(l1)+8)
F=aS
G=E
j: *_u8(a,uint32(F+G))=uint8(aR)
aV= *_i32(a,uint32(l1)+8)
aW= *_i32(a,uint32(l1))
ab=1
aX=0
*_u8(a,uint32(aV+aW+ab))=uint8(aX)
aY= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aY+ab
ac= *_i32(a,uint32(l0)+12)
if ac!=0{goto r
}
k:m.G0=d+16
return
m:base.Wasm_trap_unreachable()
for{}
b:ai= *_i32(a,uint32(l1)+8)
I=1025
e=Fn38025(m,ai,k+I)
a=m.M
*_i32(a,uint32(l1)+8)=e
aj= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aj+I
J= *_i32(a,uint32(l1))
if J!=0{n=e
o=J
goto g
}
K=0
*_u8(a,uint32(e))=uint8(K)
n=e
o=K
goto g
a:return
c:as= *_i32(a,uint32(l1)+8)
O=b+1024
f=Fn38025(m,as,p+O)
a=m.M
*_i32(a,uint32(l1)+8)=f
at= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=at+O
P= *_i32(a,uint32(l1))
if P!=0{r=f
s=P
goto h
}
Q=0
*_u8(a,uint32(f))=uint8(Q)
r=f
s=Q
goto h
n:base.MemoryCopy(m,r+s,N,b)
goto o
d:aA= *_i32(a,uint32(l1)+8)
R=1026
h=Fn38025(m,aA,t+R)
a=m.M
*_i32(a,uint32(l1)+8)=h
aB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aB+R
S= *_i32(a,uint32(l1))
if S!=0{v=h
w=S
goto i
}
T=0
*_u8(a,uint32(h))=uint8(T)
v=h
w=T
goto i
p:aG= *_i32(a,uint32(x)+8)
aH= *_i32(a,uint32(x))
y=Fn9972(m,aG,aH,d+12)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c=Fn37997(m,y)
a=m.M
z= *_i32(a,uint32(l1)+4)
if z==0{goto f
}
A= *_i32(a,uint32(l1))
if A==0{goto f
}
if uint32(z-1)<uint32(c+A){goto f
}
aJ= *_i32(a,uint32(l1)+8)
B=aJ
C=A
l:if c!=0{goto s
}
t:aM= *_i32(a,uint32(l1)+8)
aN= *_i32(a,uint32(l1))
aO=0
*_u8(a,uint32(aM+aN+c))=uint8(aO)
aP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aP+c
Fn11415(m,y)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto q
f:aK= *_i32(a,uint32(l1)+8)
U=c+1024
i=Fn38025(m,aK,z+U)
a=m.M
*_i32(a,uint32(l1)+8)=i
aL= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aL+U
V= *_i32(a,uint32(l1))
if V!=0{B=i
C=V
goto l
}
W=0
*_u8(a,uint32(i))=uint8(W)
B=i
C=W
goto l
s:base.MemoryCopy(m,B+C,y,c)
goto t
e:aT= *_i32(a,uint32(l1)+8)
Y=1025
j=Fn38025(m,aT,D+Y)
a=m.M
*_i32(a,uint32(l1)+8)=j
aU= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aU+Y
Z= *_i32(a,uint32(l1))
if Z!=0{F=j
G=Z
goto j
}
aa=0
*_u8(a,uint32(j))=uint8(aa)
F=j
G=aa
goto j
r:Fn9990(m,ac,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto k
goto k
}
func Fn10020(m*base.Module,l0 int32){a:=m.M
var d,b,j,c,e,k,l,n,o,p,f,q,r,s,t,u int32
var g,v,h,w,i,x,y int32
d=0
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:y= *_i32(a,uint32(l0))
Fn38023(m,y)
a=m.M
Fn38023(m,l0)
a=m.M
return
a:j= *_i32(a,uint32(b)+24)
if j!=0{goto c
}
d:r= *_i32(a,uint32(b)+32)
Fn38023(m,r)
a=m.M
s= *_i32(a,uint32(b)+36)
Fn9893(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
u= *_i32(a,uint32(b)+16)
Fn38023(m,u)
a=m.M
g= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(g)+4)
Fn38023(m,v)
a=m.M
Fn38023(m,g)
a=m.M
h= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(h)+4)
Fn38023(m,w)
a=m.M
Fn38023(m,h)
a=m.M
i= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(i)+4)
Fn38023(m,x)
a=m.M
Fn38023(m,i)
a=m.M
Fn38023(m,b)
a=m.M
goto b
c:c=d
e=d
f:k= *_i32(a,uint32(b)+32)
l= *_i32(a,uint32(k+c))
n= *_i32(a,uint32(l)+8)
Fn38023(m,n)
a=m.M
o= *_i32(a,uint32(b)+32)
p= *_i32(a,uint32(o+c))
Fn38023(m,p)
a=m.M
f=e+1
q= *_i32(a,uint32(b)+24)
if uint32(f)<uint32(q){c=c+4
e=f
goto f
}
goto d
e:return
}
func Fn10096(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,b,j,k,g,l,n,h,o,d,e,f,p,q,r int32
var s,t,u int32
_,_=j,s
i=m.G0
c=i-16
m.G0=c
b=Fn38022(m,12)
a=m.M
j=28082148
k= *(*int32)(unsafe.Add(a,_consts[71]))
g=1
*(*int32)(unsafe.Add(a,_consts[71]))=k+g
l=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+4)=l1
n= *(*int32)(unsafe.Add(a,_consts[71]))
h=n+base.I32_wrap_i64(base.I64_extend_i32_s(l))&131071*10000
*_i32(a,uint32(b))=h
o=Fn37997(m,l2)
a=m.M
d=o+g
e=Fn38022(m,d)
a=m.M
if e==0{goto a
}
if d==0{goto a
}
base.MemoryCopy(m,e,l2,d)
a: *_i32(a,uint32(b)+8)=e
*_i32(a,uint32(c))=h
f=Fn9949(m,8442666,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l0)+24)
r=Fn37997(m,f)
a=m.M
s=Fn9887(m,q,f,r,b)
a=m.M
t=m.ExcPending
if t==0{Fn38023(m,f)
a=m.M
u= *_i32(a,uint32(b))
m.G0=c+16
return u
}
b:return 0
}
func Fn10179(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,h,e,i,c,f,j,g,k int32
b= *_i32(a,uint32(l1)+12)
if b==0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
h= *_i32(a,uint32(b))
e=h-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto d
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a:c= *_i32(a,uint32(l1)+8)
if c==0{goto b
}
f= *_i32(a,uint32(c)+4)
if f&64!=0{goto b
}
j= *_i32(a,uint32(c))
g=j-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
if f&128!=0{goto e
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b:Fn38023(m,l1)
a=m.M
return
d:Fn38023(m,b)
a=m.M
goto a
c:return
e:Fn38023(m,c)
a=m.M
Fn38023(m,l1)
a=m.M
return
}
func Fn10180(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,b,f,k,E,l,ad,F,G,H,ae,af,ag,ah,ai,aj int32
var n,g,I,o,ak,J,p,e,K,al,am,an,L,ao,ap,aq int32
var N,q,ar,as,at,O,P,au,av,aw,ax,ay,Q,c,r,s int32
var az,aA,R,h,aB,S,T,t,u,aC,aD,aE,aF,aG,v,w int32
var U,aH,aI,V,i,aJ,W,X,x,y,aK,aL,Y,aM,aN,z int32
var d,A,B,aO,aP,Z,j,aQ,aa,ab,C,D,aR,aS,aT,aU int32
_,_=as,ax
ac=m.G0
b=ac-16
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[72]))
k=Fn37997(m,l1)
a=m.M
if l1!=0{goto j
}
ah= *_i32(a,uint32(f))
ai= *_i32(a,uint32(f)+12)
aj=base.I32_rem_u_s(int32(-1237862857),ai)
n=0
g=0
I=ah+aj<<2
k:o=0
ak= *_i32(a,uint32(I))
J= *_i32(a,uint32(ak))
if J==o{q=o
goto e
}
p=J
l:e= *_i32(a,uint32(p))
K= *_i32(a,uint32(e)+12)
if l1==0{goto m
}
if K==1{goto a
}
am= *_i32(a,uint32(e)+8)
if n!=am{goto a
}
an=int32(*_u8(a,uint32(g)))
L= *_i32(a,uint32(e)+4)
ao=int32(*_u8(a,uint32(L)))
if an!=ao{goto a
}
ap=Fn37983(m,g,L,n)
a=m.M
if ap!=0{goto a
}
n:aq= *_i32(a,uint32(e))
*_i32(a,uint32(b+12))=aq
q=1
e:if q!=0{goto o
}
as=28084660
at= *(*int32)(unsafe.Add(a,_consts[73]))
O=at+1
*(*int32)(unsafe.Add(a,_consts[73]))=O
*_i32(a,uint32(b))=O
P=Fn9949(m,9537749,b)
a=m.M
au=m.ExcPending
if au!=0{goto f
}
*_i32(a,uint32(b)+12)=P
av= *(*int32)(unsafe.Add(a,_consts[72]))
aw=Fn37997(m,l1)
a=m.M
ax=Fn9887(m,av,l1,aw,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto f
}
Q= *_i32(a,uint32(b)+12)
c=Fn37997(m,Q)
a=m.M
r= *_i32(a,uint32(l0)+4)
if r==0{goto b
}
s= *_i32(a,uint32(l0))
if s==0{goto b
}
if uint32(r-1)<uint32(c+s){goto b
}
az= *_i32(a,uint32(l0)+8)
t=az
u=s
g:if c!=0{goto p
}
q:aC= *_i32(a,uint32(l0)+8)
aD= *_i32(a,uint32(l0))
aE=0
*_u8(a,uint32(aC+aD+c))=uint8(aE)
aF= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aF+c
aG=32
v= *_i32(a,uint32(l0)+4)
if v==0{goto c
}
w= *_i32(a,uint32(l0))
if w==0{goto c
}
U=1
if uint32(v-U)<uint32(w+U){goto c
}
aH= *_i32(a,uint32(l0)+8)
x=aH
y=w
h: *_u8(a,uint32(x+y))=uint8(aG)
aK= *_i32(a,uint32(l0)+8)
aL= *_i32(a,uint32(l0))
Y=1
aM=0
*_u8(a,uint32(aK+aL+Y))=uint8(aM)
aN= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aN+Y
z=l1
r:d=Fn37997(m,z)
a=m.M
A= *_i32(a,uint32(l0)+4)
if A==0{goto d
}
B= *_i32(a,uint32(l0))
if B==0{goto d
}
if uint32(A-1)<uint32(d+B){goto d
}
aO= *_i32(a,uint32(l0)+8)
C=aO
D=B
i:if d!=0{goto s
}
t:aR= *_i32(a,uint32(l0)+8)
aS= *_i32(a,uint32(l0))
aT=0
*_u8(a,uint32(aR+aS+d))=uint8(aT)
aU= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aU+d
m.G0=b+16
return
j:if k==0{goto u
}
E=5381
l=l1
v:ad=int32(*_i8(a,uint32(l)))
F=ad^E*33
G=l+1
if uint32(G)<uint32(l1+k){E=F
l=G
goto v
}
H=F
w:ae= *_i32(a,uint32(f))
af= *_i32(a,uint32(f)+12)
ag=base.I32_rem_u_s(H,af)
n=k
g=l1
I=ae+ag<<2
goto k
u:H=5381
goto w
x:q=o
goto e
a:N= *_i32(a,uint32(p)+8)
if N!=0{p=N
goto l
}
goto x
m:if K==0{goto a
}
al= *_i32(a,uint32(e)+4)
if al==g{goto n
}
goto a
o:ar= *_i32(a,uint32(b)+12)
z=ar
goto r
f:return
b:aA= *_i32(a,uint32(l0)+8)
R=c+1024
h=Fn38025(m,aA,r+R)
a=m.M
*_i32(a,uint32(l0)+8)=h
aB= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aB+R
S= *_i32(a,uint32(l0))
if S!=0{t=h
u=S
goto g
}
T=0
*_u8(a,uint32(h))=uint8(T)
t=h
u=T
goto g
p:base.MemoryCopy(m,t+u,Q,c)
goto q
c:aI= *_i32(a,uint32(l0)+8)
V=1025
i=Fn38025(m,aI,v+V)
a=m.M
*_i32(a,uint32(l0)+8)=i
aJ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aJ+V
W= *_i32(a,uint32(l0))
if W!=0{x=i
y=W
goto h
}
X=0
*_u8(a,uint32(i))=uint8(X)
x=i
y=X
goto h
d:aP= *_i32(a,uint32(l0)+8)
Z=d+1024
j=Fn38025(m,aP,A+Z)
a=m.M
*_i32(a,uint32(l0)+8)=j
aQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aQ+Z
aa= *_i32(a,uint32(l0))
if aa!=0{C=j
D=aa
goto i
}
ab=0
*_u8(a,uint32(j))=uint8(ab)
C=j
D=ab
goto i
s:base.MemoryCopy(m,C+D,z,d)
goto t
}
func Fn10181(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,b,f,k,E,l,ad,F,G,H,ae,af,ag,ah,ai,aj int32
var n,g,I,o,ak,J,p,e,K,al,am,an,L,ao,ap,aq int32
var N,q,ar,as,at,O,P,au,av,aw,ax,ay,Q,c,r,s int32
var az,aA,R,h,aB,S,T,t,u,aC,aD,aE,aF,aG,v,w int32
var U,aH,aI,V,i,aJ,W,X,x,y,aK,aL,Y,aM,aN,z int32
var d,A,B,aO,aP,Z,j,aQ,aa,ab,C,D,aR,aS,aT,aU int32
_,_=as,ax
ac=m.G0
b=ac-16
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[74]))
k=Fn37997(m,l1)
a=m.M
if l1!=0{goto j
}
ah= *_i32(a,uint32(f))
ai= *_i32(a,uint32(f)+12)
aj=base.I32_rem_u_s(int32(-1237862857),ai)
n=0
g=0
I=ah+aj<<2
k:o=0
ak= *_i32(a,uint32(I))
J= *_i32(a,uint32(ak))
if J==o{q=o
goto e
}
p=J
l:e= *_i32(a,uint32(p))
K= *_i32(a,uint32(e)+12)
if l1==0{goto m
}
if K==1{goto a
}
am= *_i32(a,uint32(e)+8)
if n!=am{goto a
}
an=int32(*_u8(a,uint32(g)))
L= *_i32(a,uint32(e)+4)
ao=int32(*_u8(a,uint32(L)))
if an!=ao{goto a
}
ap=Fn37983(m,g,L,n)
a=m.M
if ap!=0{goto a
}
n:aq= *_i32(a,uint32(e))
*_i32(a,uint32(b+12))=aq
q=1
e:if q!=0{goto o
}
as=28084672
at= *(*int32)(unsafe.Add(a,_consts[75]))
O=at+1
*(*int32)(unsafe.Add(a,_consts[75]))=O
*_i32(a,uint32(b))=O
P=Fn9949(m,9537749,b)
a=m.M
au=m.ExcPending
if au!=0{goto f
}
*_i32(a,uint32(b)+12)=P
av= *(*int32)(unsafe.Add(a,_consts[74]))
aw=Fn37997(m,l1)
a=m.M
ax=Fn9887(m,av,l1,aw,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto f
}
Q= *_i32(a,uint32(b)+12)
c=Fn37997(m,Q)
a=m.M
r= *_i32(a,uint32(l0)+4)
if r==0{goto b
}
s= *_i32(a,uint32(l0))
if s==0{goto b
}
if uint32(r-1)<uint32(c+s){goto b
}
az= *_i32(a,uint32(l0)+8)
t=az
u=s
g:if c!=0{goto p
}
q:aC= *_i32(a,uint32(l0)+8)
aD= *_i32(a,uint32(l0))
aE=0
*_u8(a,uint32(aC+aD+c))=uint8(aE)
aF= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aF+c
aG=32
v= *_i32(a,uint32(l0)+4)
if v==0{goto c
}
w= *_i32(a,uint32(l0))
if w==0{goto c
}
U=1
if uint32(v-U)<uint32(w+U){goto c
}
aH= *_i32(a,uint32(l0)+8)
x=aH
y=w
h: *_u8(a,uint32(x+y))=uint8(aG)
aK= *_i32(a,uint32(l0)+8)
aL= *_i32(a,uint32(l0))
Y=1
aM=0
*_u8(a,uint32(aK+aL+Y))=uint8(aM)
aN= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aN+Y
z=l1
r:d=Fn37997(m,z)
a=m.M
A= *_i32(a,uint32(l0)+4)
if A==0{goto d
}
B= *_i32(a,uint32(l0))
if B==0{goto d
}
if uint32(A-1)<uint32(d+B){goto d
}
aO= *_i32(a,uint32(l0)+8)
C=aO
D=B
i:if d!=0{goto s
}
t:aR= *_i32(a,uint32(l0)+8)
aS= *_i32(a,uint32(l0))
aT=0
*_u8(a,uint32(aR+aS+d))=uint8(aT)
aU= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aU+d
m.G0=b+16
return
j:if k==0{goto u
}
E=5381
l=l1
v:ad=int32(*_i8(a,uint32(l)))
F=ad^E*33
G=l+1
if uint32(G)<uint32(l1+k){E=F
l=G
goto v
}
H=F
w:ae= *_i32(a,uint32(f))
af= *_i32(a,uint32(f)+12)
ag=base.I32_rem_u_s(H,af)
n=k
g=l1
I=ae+ag<<2
goto k
u:H=5381
goto w
x:q=o
goto e
a:N= *_i32(a,uint32(p)+8)
if N!=0{p=N
goto l
}
goto x
m:if K==0{goto a
}
al= *_i32(a,uint32(e)+4)
if al==g{goto n
}
goto a
o:ar= *_i32(a,uint32(b)+12)
z=ar
goto r
f:return
b:aA= *_i32(a,uint32(l0)+8)
R=c+1024
h=Fn38025(m,aA,r+R)
a=m.M
*_i32(a,uint32(l0)+8)=h
aB= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aB+R
S= *_i32(a,uint32(l0))
if S!=0{t=h
u=S
goto g
}
T=0
*_u8(a,uint32(h))=uint8(T)
t=h
u=T
goto g
p:base.MemoryCopy(m,t+u,Q,c)
goto q
c:aI= *_i32(a,uint32(l0)+8)
V=1025
i=Fn38025(m,aI,v+V)
a=m.M
*_i32(a,uint32(l0)+8)=i
aJ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aJ+V
W= *_i32(a,uint32(l0))
if W!=0{x=i
y=W
goto h
}
X=0
*_u8(a,uint32(i))=uint8(X)
x=i
y=X
goto h
d:aP= *_i32(a,uint32(l0)+8)
Z=d+1024
j=Fn38025(m,aP,A+Z)
a=m.M
*_i32(a,uint32(l0)+8)=j
aQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aQ+Z
aa= *_i32(a,uint32(l0))
if aa!=0{C=j
D=aa
goto i
}
ab=0
*_u8(a,uint32(j))=uint8(ab)
C=j
D=ab
goto i
s:base.MemoryCopy(m,C+D,z,d)
goto t
}
func Fn10205(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,b,E,F,r,e,G,c,f,H,i,j,I,J,s,g int32
var K,t,u,k,l,L,N,O,P,Q,v,w,d,R,n,o int32
var x,S,T,y,h,U,z,A,p,q,V,W,B,X,Y,Z int32
var aa,ab,ac,ad,C int32
var ae,af int64
D=m.G0
b=D-32
m.G0=b
E= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+24)=E
ae= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+16)=ae
af= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+8)=af
Fn10206(m,b+8,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r=0
e=Fn9978(m,l2,r,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e!=0{goto f
}
g:d=b+8
R=10
n= *_i32(a,uint32(d)+4)
if n==0{goto b
}
o= *_i32(a,uint32(d))
if o==0{goto b
}
x=1
if uint32(n-x)<uint32(o+x){goto b
}
S= *_i32(a,uint32(d)+8)
p=S
q=o
d: *_u8(a,uint32(p+q))=uint8(R)
V= *_i32(a,uint32(d)+8)
W= *_i32(a,uint32(d))
B=1
X=0
*_u8(a,uint32(V+W+B))=uint8(X)
Y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Y+B
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b))=aa
Fn9881(m,Z,8635152,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0))
Fn9882(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
C= *_i32(a,uint32(b+8)+8)
if C!=0{goto h
}
i:m.G0=b+32
return
a:return
f:c=b+8
f= *_i32(a,uint32(e))
H= *_i32(a,uint32(e)+8)
i= *_i32(a,uint32(c)+4)
if i==0{goto c
}
j= *_i32(a,uint32(c))
if j==0{goto c
}
if uint32(i-1)<uint32(j+f){goto c
}
I= *_i32(a,uint32(c)+8)
k=j
l=I
e:if f!=0{goto j
}
k:L= *_i32(a,uint32(c)+8)
N= *_i32(a,uint32(c))
O=0
*_u8(a,uint32(L+N+f))=uint8(O)
P= *_i32(a,uint32(c))
*_i32(a,uint32(c))=P+f
Q= *_i32(a,uint32(e)+12)
v=Q-1
*_i32(a,uint32(e)+12)=v
if v==0{goto l
}
m:goto g
c:J= *_i32(a,uint32(c)+8)
s=f+1024
g=Fn38025(m,J,i+s)
a=m.M
*_i32(a,uint32(c)+8)=g
K= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=K+s
t= *_i32(a,uint32(c))
if t!=0{k=t
l=g
goto e
}
u=0
*_u8(a,uint32(g))=uint8(u)
k=u
l=g
goto e
j:base.MemoryCopy(m,k+l,H,f)
goto k
l:w= *_i32(a,uint32(e)+8)
if w!=0{goto n
}
o:Fn38023(m,e)
a=m.M
goto m
n:Fn38023(m,w)
a=m.M
goto o
b:T= *_i32(a,uint32(d)+8)
y=1025
h=Fn38025(m,T,n+y)
a=m.M
*_i32(a,uint32(d)+8)=h
U= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=U+y
z= *_i32(a,uint32(d))
if z!=0{p=h
q=z
goto d
}
A=0
*_u8(a,uint32(h))=uint8(A)
p=h
q=A
goto d
h:Fn38023(m,C)
a=m.M
goto i
}
func Fn10280(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,b,G,H,h,I,t,i,u,c,d,v,J,K,w,j int32
var x,k,e,L,N,O,l,P,y,n,z,f,g,A,Q,R int32
var B,o,C,p,q,S,T,U,V int32
var D,W,X,r,Y,E,Z,aa,s,ab int64
_,_,_,_=H,O,W,Z
F=m.G0
b=F-16
m.G0=b
if l2!=0{goto j
}
O=28085400
E= *_i64(a,uint32(l1)+8)
if E==0{goto k
}
s=E
l:l= *(*int32)(unsafe.Add(a,_consts[79]))
P= *(*int32)(unsafe.Add(a,_consts[80]))
y= *_i32(a,uint32(l+(P|base.I32_wrap_i64(s))<<2))
if y== -1{goto m
}
n=y+l
z= *_i32(a,uint32(n)+24)
if z==l1{p=n
goto d
}
f=n
g=z
n:ab= *_i64(a,uint32(f)+16)
if ab!=s{goto a
}
if g==0{goto a
}
A= *_i32(a,uint32(g)+16)
Q= *_i32(a,uint32(l1)+16)
if A!=Q{goto a
}
R=Fn37983(m,g+20,l1+20,A)
a=m.M
if R==0{p=f
goto d
}
a:B= *_i32(a,uint32(f)+12)
if B== -1{goto o
}
o=B+l
C= *_i32(a,uint32(o)+24)
if C!=l1{f=o
g=C
goto n
}
p=o
d:q=p
e:if q!=0{goto b
}
f:Fn13569(m,l0,l1,l2)
a=m.M
S=m.ExcPending
if S!=0{goto g
}
p:m.G0=b+16
return
b:T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(T)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=U
Fn13876(m,0,9200381,b)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
goto p
j:G= *_i32(a,uint32(l2))
if G!=28085400{goto q
}
N= *_i32(a,uint32(l2)+4)
if N==0{goto f
}
goto b
q:H=28085400
D= *_i64(a,uint32(l1)+8)
if D==0{goto r
}
r=D
s:h= *(*int32)(unsafe.Add(a,_consts[79]))
I= *(*int32)(unsafe.Add(a,_consts[80]))
t= *_i32(a,uint32(h+(I|base.I32_wrap_i64(r))<<2))
if t== -1{goto t
}
i=t+h
u= *_i32(a,uint32(i)+24)
if u==l1{k=i
goto h
}
c=i
d=u
u:Y= *_i64(a,uint32(c)+16)
if Y!=r{goto c
}
if d==0{goto c
}
v= *_i32(a,uint32(d)+16)
J= *_i32(a,uint32(l1)+16)
if v!=J{goto c
}
K=Fn37983(m,d+20,l1+20,v)
a=m.M
if K==0{k=c
goto h
}
c:w= *_i32(a,uint32(c)+12)
if w== -1{goto v
}
j=w+h
x= *_i32(a,uint32(j)+24)
if x!=l1{c=j
d=x
goto u
}
k=j
h:e=k
i:if e==0{goto f
}
L= *_i32(a,uint32(e))
*_i32(a,uint32(l2)+4)=L
*_i32(a,uint32(l2))=28085400
goto b
r:W=Fn13772(m,l1)
a=m.M
X= *_i64(a,uint32(l1)+8)
r=X
goto s
t:e=0
goto i
v:e=0
goto i
k:Z=Fn13772(m,l1)
a=m.M
aa= *_i64(a,uint32(l1)+8)
s=aa
goto l
m:q=0
goto e
o:q=0
goto e
g:return
}
func Fn10527(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,q,r,s,t,h,i,u,v,j,d,c,w,x int32
var y,k,l,z,A,n int32
var o,p,e int64
f= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(f)+4)
if b==0{goto f
}
g=255
if b==0{d=g
goto a
}
q= *_i32(a,uint32(b))
if q!=0{d=g
goto a
}
r= *_i32(a,uint32(b)+12)
s=Fn37499(m,r,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if 0<=s{d=0
goto a
}
h= *_i32(a,uint32(b)+12)
if h==0{goto g
}
i=Fn37471(m,h)
a=m.M
if b==0{goto d
}
u= *_i32(a,uint32(i))
*_i32(a,uint32(b))=u
v= *_i32(a,uint32(i)+4)
j=v
h: *_i32(a,uint32(b)+4)=j
d:d=255
a:o= -1
c= *_i32(a,uint32(f)+4)
if c==0{e=o
goto b
}
w= *_i32(a,uint32(c))
if w!=0{e=o
goto b
}
x= *_i32(a,uint32(c)+12)
p=Fn37504(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if 0<=p{e=p
goto b
}
k= *_i32(a,uint32(c)+12)
if k==0{goto i
}
l=Fn37471(m,k)
a=m.M
if c==0{goto e
}
z= *_i32(a,uint32(l))
*_i32(a,uint32(c))=z
A= *_i32(a,uint32(l)+4)
n=A
j: *_i32(a,uint32(c)+4)=n
e:e= -1
b: *_i64(a,uint32(l3))=e
return base.I32_extend8_s(d)
f:return-1
c:return 0
g:if b==0{goto d
}
*_i32(a,uint32(b))=18
j=0
goto h
i:if c==0{goto e
}
*_i32(a,uint32(c))=18
n=0
goto j
}
func Fn10532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,i,j,b,f,g,h int32
var k,l int64
c=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if c!=0{goto b
}
e=l1
c:d=Fn11470(m,l0,e)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if c==0{goto a
}
*_i32(a,uint32(d))=l1
j=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if j!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[83]))
if b==0{goto a
}
f= *_i32(a,uint32(b))
if f!=67{goto e
}
f:l= *_i64(a,uint32(b)+552)
*_i64(a,uint32(b)+552)=l+base.I64_extend_i32_u(l1)
a:if d!=0{goto g
}
g=0
h:if c!=0{goto i
}
h=0
j:return d+h
b:e=l1+8
goto c
d:return 0
e:k= *_i64(a,uint32(b)+544)
*_i64(a,uint32(b)+544)=k+1
if f==68{goto a
}
goto f
g:g=8
goto h
i:h=g
goto j
}
func Fn10534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,d,k,l,b,h,i,j int32
var n,o int64
c=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if c!=0{goto b
}
e=0
c:if l0!=0{goto d
}
f=0
e:if c!=0{goto f
}
g=l1
g:d=Fn11463(m,l0+f,g)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
if c==0{goto a
}
*_i32(a,uint32(d))=l1
l=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if l!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[83]))
if b==0{goto a
}
h= *_i32(a,uint32(b))
if h!=69{goto i
}
j:o= *_i64(a,uint32(b)+568)
*_i64(a,uint32(b)+568)=o+base.I64_extend_i32_u(l1)
a:if c!=0{goto k
}
i=0
l:if d!=0{goto m
}
j=0
n:return d+j
b:e= -8
goto c
d:f=e
goto e
f:g=l1+8
goto g
h:return 0
i:n= *_i64(a,uint32(b)+560)
*_i64(a,uint32(b)+560)=n+1
if h==70{goto a
}
goto j
k:i=8
goto l
m:j=i
goto n
}
func Fn10536(m*base.Module,l0 int32){a:=m.M
var c,d,e,i,j,b,f int32
var k,g,h,l,n int64
c=0
d=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if l0==c{goto c
}
if d&1==0{goto d
}
k=int64(*_u32(a,uint32(l0-4)))
e= -8
g=k
e:Fn11415(m,l0+e)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
h=g
g:if d&1==0{goto a
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if j!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[83]))
if b==0{goto a
}
f= *_i32(a,uint32(b))
if f!=71{goto h
}
b:n= *_i64(a,uint32(b)+584)
*_i64(a,uint32(b)+584)=n+h
a:return
c:h=0
goto g
d:e=c
g=0
goto e
f:return
h:l= *_i64(a,uint32(b)+576)
*_i64(a,uint32(b)+576)=l+1
if f==72{goto a
}
goto b
goto b
}
func Fn10626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,d,b,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,c,C int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
d=1
b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+96)
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,b,204,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{c=d
goto b
}
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+96)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,b,205,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{c=d
goto b
}
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+96)
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,b,206,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{c=d
goto b
}
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+96)
w=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,b,207,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{c=d
goto b
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+96)
A=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,b,208,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=base.B2i32(A!=0)
b:C=m.G0
m.G0=C+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn10707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,d,e,j,k,f,g,l int32
var c,n int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l3))
c=int64(*_u8(a,uint32(i)))
d= *_i32(a,uint32(l1)+84)
if d&32!=0{goto a
}
*_i64(a,uint32(l0))=base.I64_extend8_s(c)
b:g=4
c: *_i32(a,uint32(l0)+8)=g
l= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=l+1
m.G0=b+16
return
a:if d&64==0{*_i64(a,uint32(l0))=c
goto b
}
n= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+8)=c
*_u32(a,uint32(b))=uint32(n)
e=Fn13852(m,0,8442088,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(l0))=e
k=int32(*_u8(a,uint32(e)+4))
if k&64!=0{goto e
}
f=262
f:g=f
goto c
d:return
e:f=6
goto f
}
func Fn10765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,e,l,c,n,b,o,f,g,d,p,h,q,r int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
e= *_i32(a,uint32(l0)+32)
l= *(*int32)(unsafe.Add(a,_consts[84]))
c=l<<2+16
n= *_i32(a,uint32(e)+8)
b=m.T0[n].(func(*base.Module,int32,int32)int32)(m,e,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c!=0{goto c
}
d: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+4)=27829984
f= *_i32(a,uint32(l0)+32)
g=112
d=l1*g+g
p= *_i32(a,uint32(f)+8)
h=m.T0[p].(func(*base.Module,int32,int32)int32)(m,f,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=h
if d!=0{goto e
}
f:r=m.G0
m.G0=r+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:base.MemoryFill(m,b,int32(0),c)
goto d
e:base.MemoryFill(m,h,int32(0),d)
goto f
}
func Fn10885(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,k,f,g,l,c,d,n,h,o,p,e int32
i=Fn10878(m,l0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{e=0
goto b
}
b=Fn37934(m,l0,8685424)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if l1==0{e=b
goto b
}
if b==0{e=b
goto b
}
f=0
g=Fn10877(m,l0,f,f,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g==0{e=b
goto b
}
c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto c
}
d: *_i32(a,uint32(l1))=d
o=0
*_u8(a,uint32(c+h))=uint8(o)
Fn11415(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=b
b:return e
a:return 0
c:base.MemoryCopy(m,h,g,c)
goto d
}
func Fn10899(m*base.Module)int32{a:=m.M
var d,e,j,k,l,f,n,o,g,c,b,p,h,q,i int32
d= *(*int32)(unsafe.Add(a,_consts[85]))
if d==0{goto b
}
i=d
c:return i
b:e=Fn11079(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e==0{goto d
}
l= *_i32(a,uint32(e)+28)
f=Fn14091(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{goto e
}
g= *_i32(a,uint32(f))
c=Fn37997(m,g)
a=m.M
b=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=b+20
if c!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[85]))=b
q=0
*_u8(a,uint32(c+h))=uint8(q)
i=b
goto c
a:return 0
d:k= *(*int32)(unsafe.Add(a,_consts[15]))
return k
e:o= *(*int32)(unsafe.Add(a,_consts[15]))
return o
f:base.MemoryCopy(m,h,g,c)
goto g
}
func Fn10931(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,i,j,k,l,n,c,d,o,e,f,g,h int32
if l1==0{goto b
}
if base.B2i32(l5==16)|base.B2i32(l5==32)==0{goto b
}
b= *_i32(a,uint32(l1)+16)
if b==6{goto c
}
d:if b==0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[59]))
if k==0{goto a
}
l=Fn10881(m,l1+20)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
if l!=0{h= -1
goto f
}
a:d=l2+l3
g:o= *_i32(a,uint32(l1)+16)
if o!=0{goto h
}
e=0
i:f=d
g=e
j: *_i32(a,uint32(f))=g
h=0
f:return h
b:c=l2+l3
if l1!=0{d=c
goto g
}
f=c
g=0
goto j
c:i= *_i32(a,uint32(l1)+20)
j=int32(*_u16(a,uint32(l1+24)))
if i^1819507059|(j^26479)==0{goto a
}
goto d
e:return 0
h:e=l1
goto i
}
func Fn10971(m*base.Module,l0 int32){a:=m.M
var d,b,h,c,i,e,j,k,f,g int32
d= *(*int32)(unsafe.Add(a,_consts[86]))
if d==0{goto a
}
b= *_i32(a,uint32(d)+24)
if b!=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[15]))
f=k
g=6
c: *_i32(a,uint32(l0))=f
*_i32(a,uint32(l0)+8)=g
return
a: *_i32(a,uint32(l0)+8)=1
return
b:h= *_i32(a,uint32(d)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto e
}
f:j=0
*_u8(a,uint32(b+e))=uint8(j)
f=c
g=262
goto c
d:return
e:base.MemoryCopy(m,e,h,b)
goto f
}
func Fn10998(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,c,i,j,k,l,n,o,p,q int32
_=p
d=0
e=m.G0
b=e-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(d)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
g=Fn11538(m,f,9136266,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[86]))
if c==0{goto c
}
k=int32(*_u8(a,uint32(b)+15))
if k==1{goto d
}
p=Fn11000(m,c,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
a:return
c:i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=i
goto b
d:l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
Fn13758(m,1,8499,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn11023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,h,i,j,f,k,g,l,e,c,n,o,p,q,r,s int32
var b int32
if l2!=0{goto e
}
f:if l1!=0{goto g
}
d=9455793
h:if l0==0{goto c
}
h=int32(*_u8(a,uint32(l0)))
if h==0{goto c
}
if l3&4!=0{goto i
}
j:f=Fn11024(m,l0,d,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!= -1{b=f
goto b
}
if l3&2!=0{goto c
}
g=0
Fn10898(m,g,8,8400457,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:e= -1
c=Fn11022(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{b=e
goto b
}
o=int32(*_u8(a,uint32(c)))
if o==0{b=e
goto b
}
if l3&1!=0{goto k
}
d:r=Fn11024(m,c,d,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
b:return b
e: *_i32(a,uint32(l2))=0
goto f
g:d=l1
goto h
i:i=Fn10881(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{b= -1
goto b
}
goto j
a:return 0
k:p=Fn10881(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=e
goto b
}
goto d
goto d
}
func Fn11156(m*base.Module,l0 int32)int32{a:=m.M
var c,i,g,j,k,d,l,n,e,o,f,p,b,q,r,h int32
var s,t int32
c=Fn11470(m,1,40)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
g=0
*_i32(a,uint32(c)+24)=g
*_i32(a,uint32(c)+8)=g
*_i32(a,uint32(c)+4)=16384
if l0!=0{goto b
}
c:d=Fn11205(m,23672896,c,0,9140521)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=n|2
e=Fn11435(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
*_i32(a,uint32(e)+8)=f
*_i32(a,uint32(e)+4)=f
p= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(e))=p
b=Fn11205(m,23672860,e,f,9140521)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(c))=b
r= *_i32(a,uint32(b)+100)
h=r|2
*_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+156)=d
s=int32(*_u16(a,uint32(b)+80))
t=s|16
*_u16(a,uint32(b)+80)=uint16(t)
*_i32(a,uint32(b)+100)=h|128
return d
}
a:return 0
b:j=Fn11471(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+32)=j
goto c
}
func Fn11224(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,c,h,d,i,j,e,k,l,n,o,p,q,f,r int32
var s,t int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
c=Fn13849(m,b+12,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if d!=0{goto c
}
d:m.G0=b+16
return
a:return
c:if c==0{goto b
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i))
if j==0{goto e
}
l= *_i32(a,uint32(l0)+32)
if l!=0{goto f
}
p=Fn11216(m,l0,d,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=p
g:if f==0{goto b
}
r= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=r| -2147483648
b:s= *_i32(a,uint32(b)+12)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
e:e=0
Fn11193(m,l0,e,8,e,13,8950865,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
f:n=Fn11208(m,l0,d,c,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=n
goto g
}
func Fn11322(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,e,B,p,c,h,f,C,i,j,d,q,k,r,s,t int32
var l,D,u,v,w,E,b,F,G,H,I,x int32
var y,n,z,o,g,J int64
_,_=F,H
A=m.G0
e=A-16
m.G0=e
B=int32(*_u8(a,uint32(l1)+8))
if B==6{goto d
}
x= -1
e:m.G0=e+16
return x
d:p= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
h=int32(*_i8(a,uint32(c)+20))
if 57<h{goto b
}
f= *_i32(a,uint32(c)+16)
if h<=47{goto f
}
g:i=c+20
j=e+8
d=0
q=int32(*_u8(a,uint32(i)))
k=base.B2i32(q==45)
r=i+k
y=int64(*_i8(a,uint32(r)))
if base.B2i32(1<uint32(f))&base.B2i32(y==48)!=0{b=d
goto a
}
if 19<f-k{b=d
goto a
}
n=y-48
*_i64(a,uint32(j))=n
if q==45{goto h
}
s=1
i:if f!=s{goto j
}
g=n
k:E=int32(*_u8(a,uint32(i)))
if E==45{goto l
}
if g<0{b=d
goto a
}
m:b=1
a:if b==0{goto b
}
J= *_i64(a,uint32(e)+8)
F=Fn13312(m,p,J)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n:x=0
goto e
b:H=Fn13309(m,p,c)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
goto n
f:if h!=45{goto b
}
C=int32(*_u8(a,uint32(c)+21))
if uint32((C-58)&255)<246{goto b
}
goto g
h:s=2
goto i
j:t=k^ -1+f
z=n
l=r+1
o:D=int32(*_u8(a,uint32(l)))
u=D-48
if 9<uint32(u&255){b=d
goto a
}
o=z*10+base.I64_extend_i32_u(u)&255
*_i64(a,uint32(j))=o
v=1
w=t-v
if w!=0{t=w
z=o
l=l+v
goto o
}
g=o
goto k
l:if g-1<0{b=d
goto a
}
*_i64(a,uint32(j))=0-g
goto m
c:return 0
}
func Fn11414(m*base.Module,l0 int32){a:=m.M
var b,d,h,e,i,c,f,j,g,k int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+12)
if c!=0{goto f
}
g:return
d:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
h= *_i32(a,uint32(b))
e=h-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto h
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a: *_i32(a,uint32(l0)+8)=0
goto e
h:Fn38023(m,b)
a=m.M
goto a
c:return
f:f= *_i32(a,uint32(c)+4)
if f&64!=0{goto b
}
j= *_i32(a,uint32(c))
g=j-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
if f&128!=0{goto i
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b: *_i32(a,uint32(l0)+12)=0
goto g
i:Fn38023(m,c)
a=m.M
goto b
}
func Fn11554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,b,y,l,n,f,z,g,d,o,h,p,q,r,i,A int32
var s,t,u,B,c,C,D,E,F int32
var v,j,w,k,e,G int64
_,_=C,E
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+8)=l3
y= *_i32(a,uint32(l3)+4)
if y&64!=0{goto d
}
l=262
e: *_i32(a,uint32(b)+16)=l
n= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(l1)))
if 57<f{goto b
}
if f<=47{goto f
}
g:g=b+24
d=0
o=int32(*_u8(a,uint32(l1)))
h=base.B2i32(o==45)
p=l1+h
v=int64(*_i8(a,uint32(p)))
if base.B2i32(1<uint32(l2))&base.B2i32(v==48)!=0{c=d
goto a
}
if 19<l2-h{c=d
goto a
}
j=v-48
*_i64(a,uint32(g))=j
if o==45{goto h
}
q=1
i:if l2!=q{goto j
}
e=j
k:B=int32(*_u8(a,uint32(l1)))
if B==45{goto l
}
if e<0{c=d
goto a
}
m:c=1
a:if c==0{goto b
}
G= *_i64(a,uint32(b)+24)
C=Fn13303(m,n,G,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
n:m.G0=b+32
return
d:l=6
goto e
b:E=Fn13293(m,n,l1,l2,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
goto n
f:if f!=45{goto b
}
z=int32(*_u8(a,uint32(l1)+1))
if uint32((z-58)&255)<246{goto b
}
goto g
h:q=2
goto i
j:r=h^ -1+l2
w=j
i=p+1
o:A=int32(*_u8(a,uint32(i)))
s=A-48
if 9<uint32(s&255){c=d
goto a
}
k=w*10+base.I64_extend_i32_u(s)&255
*_i64(a,uint32(g))=k
t=1
u=r-t
if u!=0{r=u
w=k
i=i+t
goto o
}
e=k
goto k
l:if e-1<0{c=d
goto a
}
*_i64(a,uint32(g))=0-e
goto m
c:return
}
func Fn11584(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,s,j,d,k,e,c,b,t,l,n,f,g,u,v int32
var o,p,w,x,y,z,q,r int32
_=x
h=0
i= *_i32(a,uint32(l0))
if i==h{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[87]))
if l2!=0{goto d
}
j=s
e:d=l0
k=i
e=h
f:if base.B2i32(base.B2i32(l1== -1)==0)&base.B2i32(l1<=e)!=0{goto b
}
c=Fn37997(m,k)
a=m.M
b=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
l=b+20
n= *_i32(a,uint32(d))
if c!=0{goto g
}
c:w=0
*_u8(a,uint32(l+c))=uint8(w)
x=Fn13309(m,j,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q=d+32
r= *_i32(a,uint32(q))
if r!=0{d=q
k=r
e=e+1
goto f
}
b:return
d:j=l2
goto e
a:return
g:f=n
g=l
h:u=int32(*_u8(a,uint32(f)))
v=int32(*_u8(a,uint32(u)+uint32(_consts[88])))
*_u8(a,uint32(g))=uint8(v)
o=1
p=f+o
if uint32(p)<uint32(n+c){f=p
g=g+o
goto h
}
goto c
goto c
}
func Fn11602(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
_=j
c=m.G0
b=c-16
m.G0=b
switch l1-3{case 0:goto d
case 1:goto e
case 2:goto f
default:}
a:i= *(*int32)(unsafe.Add(a,_consts[87]))
j=Fn13311(m,i,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
g:m.G0=b+16
return
b: *_i32(a,uint32(b))=l0
Fn13870(m,2,9553145,b)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
goto g
e:h= *_i32(a,uint32(l0))
if h==1953069157{goto b
}
goto a
f:f= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(l0+4)))
if f^1852796003|(g^101)!=0{goto a
}
goto b
d:d=int32(*_u16(a,uint32(l0)))
e=int32(*_u8(a,uint32(l0+2)))
if d^26980|(e^101)==0{goto b
}
goto a
c:return
}
func Fn11608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,k,g,d,l,n,o,p,h,i int32
var q,j int64
c=0
e= *(*int32)(unsafe.Add(a,_consts[89]))
if e==c{d=c
goto a
}
b=e
c:f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
k=int32(*_u8(a,uint32(f)))
if k==1{goto b
}
d=b
a:l=Fn11537(m,l0,c,d,0,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if l!=0{goto e
}
i= -1
f:return i
g:d=0
goto a
b:g= *_i32(a,uint32(b)+32)
if g!=0{b=g
goto c
}
goto g
d:return 0
e: *_i32(a,uint32(l1))=48
o= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l1)+32)=o
q= *_i64(a,uint32(l0))
p= *_i32(a,uint32(l0)+8)
h=0
*_i32(a,uint32(l1)+36)=h
*_i32(a,uint32(l1)+16)=p
*_i64(a,uint32(l1)+8)=q
j=0
*_i64(a,uint32(l1)+24)=j
*_i64(a,uint32(l1)+40)=j
i=h
goto f
}
func Fn11660(m*base.Module,l0 int32)int32{a:=m.M
var k,d,g,e,h,i,f,b,l,c,j,n int32
k=l0
d= *(*int32)(unsafe.Add(a,_consts[90]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 32<=uint32(g-e){goto a
}
h=48
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:b=Fn11462(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[90]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+48
c=b+16
e:j=0
*_u16(a,uint32(c)+2)=uint16(j)
*_u16(a,uint32(c))=uint16(k)
*_i32(a,uint32(c)+8)=j
n= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(c)+4)=n
return c
a: *_i32(a,uint32(d))=e+32
c=e
goto e
b:f=h
goto c
d:return 0
}
func Fn11681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,g,e,n,f,o,p,h,q,i,j,k,r,s int32
var t,u,l int32
_=o
if l4!=0{goto b
}
c:return
b:b=l1+12
c=0
d:if c!=0{goto e
}
f:t= *_i32(a,uint32(b))
Fn11674(m,l0,t,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=c+1
if l4!=l{b=b+4
c=l
goto d
}
goto c
e:d= *_i32(a,uint32(l0))
if d==0{goto g
}
g= *_i32(a,uint32(d)+16)
e=g+2
n= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(n){i=d
j=e
k=g
goto h
}
f=e
i:o=Fn13743(m,l0,f,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *_i32(a,uint32(l0))
q= *_i32(a,uint32(h)+16)
i=h
j=f
k=q
h:r=8236
*_u16(a,uint32(i+k)+20)=uint16(r)
s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+16)=j
goto f
g:f=2
goto i
a:return
}
func Fn11923(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,j,d,k,l,e,n,o,f,p,q,c,r int32
_=n
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l1)+8)
if h!=1{c= -1
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(b)<=uint32(i){goto c
}
j= *(*int32)(unsafe.Add(a,_consts[93]))
d= *_i32(a,uint32(l1)+12)
Fn11891(m,b+8,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11892(m,j,b+8,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l2==18{goto d
}
f=0
p=Fn11887(m,l0,51,b+8,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(p)+16)=l2
c=f
b:m.G0=b+32
return c
c:Fn11863(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=0
n=Fn11887(m,l0,52,b+8,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=e
goto b
}
func Fn12057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,d,g,i,j,k,l,n,o,f,p,q,r,e int32
var s int64
h=m.G0
b=h-16
m.G0=b
c=1
d= *_i32(a,uint32(l0)+28)
g=int32(*_u8(a,uint32(l1)+8))
if int32(uint32(d)>>(uint(g)%32))&c!=0{e=c
goto a
}
if d&29360128==0{f=d
goto c
}
if g!=8{f=d
goto c
}
i= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+16)
s= *_i64(a,uint32(l0+24))
*_i64(a,uint32(b)+8)=s
l=Fn12058(m,i,b+8,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{e=c
goto a
}
o= *_i32(a,uint32(l0)+28)
f=o
c:p=Fn12049(m,f,l1,l2,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{e=c
goto a
}
Fn12059(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=0
a:m.G0=b+16
return e
b:return 0
}
func Fn12066(m*base.Module){a:=m.M
var f,b,g,h,e,c,i,j,d,k int32
f=m.G0
b=f-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[22]))
if g==0{goto d
}
e:m.G0=b+16
return
d:h= *(*int32)(unsafe.Add(a,_consts[89]))
e= *_i32(a,uint32(h))
c=int32(*_u8(a,uint32(e)+24))
if uint32(c)<=92{goto f
}
switch c-93{case 0,3:goto a
case 1,2:goto b
default:}
d=8541857
c: *_i32(a,uint32(b))=d
Fn13876(m,0,8635152,b)
a=m.M
k=m.ExcPending
if k!=0{goto g
}
goto e
h:d=8541905
goto c
b:base.Wasm_trap_unreachable()
for{}
a:i= *_i32(a,uint32(e)+16)
j= *_i32(a,uint32(i<<2)+uint32(_consts[94]))
d=j
goto c
f:switch c-84{case 0,3:goto a
case 1,2:goto b
default:goto h
}
g:return
}
func Fn12134(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,b,o,d,p,e,q,r,s,c,t int32
var f,u,g,v,w,x int32
_=k
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1)+8)
k=Fn13664(m,l0+h,l0+i,l0+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
b=l0+n
o=int32(*_u8(a,uint32(b)+9))
if o==0{goto b
}
d= *_i32(a,uint32(b))
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l1)+8)
c=l0+s
t=int32(*_u8(a,uint32(c)+9))
if t==0{goto c
}
f= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
g=u-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
v= *_i32(a,uint32(c))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:x= *_i32(a,uint32(l0))
return x+28
a:return 0
}
func Fn12179(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,b,o,d,p,e,q,r,s,c,t int32
var f,u,g,v,w,x int32
_=k
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1)+8)
k=Fn13662(m,l0+h,l0+i,l0+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
b=l0+n
o=int32(*_u8(a,uint32(b)+9))
if o==0{goto b
}
d= *_i32(a,uint32(b))
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l1)+8)
c=l0+s
t=int32(*_u8(a,uint32(c)+9))
if t==0{goto c
}
f= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
g=u-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
v= *_i32(a,uint32(c))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:x= *_i32(a,uint32(l0))
return x+28
a:return 0
}
func Fn12192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,b,o,d,p,e,q,r,s,c,t int32
var f,u,g,v,w,x int32
_=k
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1)+8)
k=Fn13667(m,l0+h,l0+i,l0+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
b=l0+n
o=int32(*_u8(a,uint32(b)+9))
if o==0{goto b
}
d= *_i32(a,uint32(b))
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l1)+8)
c=l0+s
t=int32(*_u8(a,uint32(c)+9))
if t==0{goto c
}
f= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
g=u-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
v= *_i32(a,uint32(c))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:x= *_i32(a,uint32(l0))
return x+28
a:return 0
}
func Fn12376(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,c,d,j,k,e,l,f,n,o,p,g,q int32
var r,s int64
h= *_i32(a,uint32(l1)+12)
b=l0+h
i= *_i32(a,uint32(l1)+4)
c=l0+i
d= *_i32(a,uint32(c))
j=int32(*_u8(a,uint32(c)+8))
if j==10{goto b
}
s= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b)+4)=s
*_i32(a,uint32(b))=d
a:return l1+28
b:r= *_i64(a,uint32(d)+8)
k= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=r
e= *_i32(a,uint32(c))
l= *_i32(a,uint32(e))
f=l-1
*_i32(a,uint32(e))=f
if f==0{goto c
}
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto a
}
g= *_i32(a,uint32(b))
q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=q+1
goto a
c:n= *_i32(a,uint32(c))
Fn11458(m,n)
a=m.M
o=m.ExcPending
if o==0{goto a
}
return 0
}
func Fn12398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,e,k,l,f,n,b,o,p,g,q,r,c,s,h int32
var t,i,u,v,w int32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
e=l0+d
k=int32(*_u8(a,uint32(e)+8))
if k==0{goto c
}
f=e
d:n= *_i32(a,uint32(l1)+32)
b=l0+n
o=int32(*_u8(a,uint32(b)+8))
if o==12{goto e
}
g=b
f:Fn12382(m,l0+j,f,g,l1,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1)+32)
c=l0+r
s=int32(*_u8(a,uint32(c)+9))
if s==0{goto b
}
h= *_i32(a,uint32(c))
t= *_i32(a,uint32(h))
i=t-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
u= *_i32(a,uint32(c))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w= *_i32(a,uint32(l0))
return w+56
c:Fn12090(m,d,l0)
a=m.M
l=m.ExcPending
if l==0{f=28089048
goto d
}
a:return 0
e:p= *_i32(a,uint32(b))
g=p
goto f
}
func Fn12410(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,f,g,o,b,h,i,p,j,q,e,r,s int32
var k,l,c,t int64
n= *_i32(a,uint32(l1)+4)
d=l0+n
f=int32(*_u8(a,uint32(d)+8))
if f==12{g= *_i32(a,uint32(d))
o=int32(*_u8(a,uint32(g)+8))
b=g
h=o
}else{b=d
h=f
}
if h&255==4{k= *_i64(a,uint32(b))
l=k-1
if k<=l{i=5
*_i32(a,uint32(b)+8)=i
c= -4332462841530417152
j=i
}else{p= *_i32(a,uint32(b)+8)
c=l
j=p
}
*_i64(a,uint32(b))=c
q= *_i32(a,uint32(l1)+12)
e=l0+q
*_i32(a,uint32(e)+8)=j
t=int64(uint64(c)>>32)
*_u32(a,uint32(e)+4)=uint32(t)
*_u32(a,uint32(e))=uint32(c)
return l1+28
}
r=Fn12409(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{return 0
}
return r
}
func Fn12462(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,i,b,j,k,l,n,o,p,q,c,r,e,s,f int32
var t,u,v,g int32
h= *_i32(a,uint32(l1)+4)
d=l0+h
i= *_i32(a,uint32(l1)+8)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==6{goto c
}
*_i32(a,uint32(l0))=l1
n=Fn13655(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d+p<<2))=n
q= *_i32(a,uint32(l1)+8)
c=l0+q
r=int32(*_u8(a,uint32(c)+9))
if r==0{goto b
}
e= *_i32(a,uint32(c))
s= *_i32(a,uint32(e))
f=s-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
t= *_i32(a,uint32(c))
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v= *_i32(a,uint32(l0))
g=v
d:return g+28
c:k= *_i32(a,uint32(l1)+16)
l= *_i32(a,uint32(b))
*_i32(a,uint32(d+k<<2))=l
g=l1
goto d
a:return 0
}
func Fn12513(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,c,i,d,j,k,l,n,o,b,p,q,r,s,e int32
var t,f,u,v,w int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+16)
c=Fn13257(m,int32(uint32(h)>>2))
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=l0+g
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=c
j=int32(*_u8(a,uint32(l1)+16))
if j&2!=0{goto d
}
c: *_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+12)
n= *_i32(a,uint32(l0+l))
o= *_i32(a,uint32(l1)+4)
b=l0+o
p=Fn13301(m,n,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
Fn12079(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)+9))
if s==0{goto b
}
e= *_i32(a,uint32(b))
t= *_i32(a,uint32(e))
f=t-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
u= *_i32(a,uint32(b))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w= *_i32(a,uint32(l0))
return w+28
a:return 0
d:Fn13265(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
goto c
}
func Fn12734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,h,i,b,j,k,c,l,n,e,o,p,f int32
var q,r int64
g= *_i32(a,uint32(l1)+4)
d=l0+g
q= *_i64(a,uint32(d))
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+12)
b=h+i
j= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=q
k=int32(*_u8(a,uint32(d)+8))
if k!=10{goto a
}
f=l1
b:return f+28
a: *_i32(a,uint32(l0))=l1
c=Fn11437(m)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
*_i64(a,uint32(c))=111669149697
r= *_i64(a,uint32(b))
n= *_i32(a,uint32(b)+8)
e=0
*_i32(a,uint32(c)+24)=e
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=r
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
Fn13870(m,8,8990083,e)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0))
f=p
goto b
}
c:return 0
}
func Fn12755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,l,e,n,o,b,p,f,q,g,r,s,t,c,u int32
var h,v,i,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+8)
d=l0+k
l=int32(*_u8(a,uint32(d)+8))
if l!=6{goto c
}
r= *_i32(a,uint32(l1)+4)
Fn12754(m,r,d)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l1)+8)
c=l0+t
u=int32(*_u8(a,uint32(c)+9))
if u==0{goto a
}
h= *_i32(a,uint32(c))
v= *_i32(a,uint32(h))
i=v-1
*_i32(a,uint32(h))=i
if i!=0{goto a
}
j=c
d:w= *_i32(a,uint32(j))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:y= *_i32(a,uint32(l0))
return y
c:e=0
Fn13876(m,e,8850268,e)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l1)+8)
b=l0+o
p=int32(*_u8(a,uint32(b)+9))
if p==0{goto a
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
g=q-1
*_i32(a,uint32(f))=g
if g==0{j=b
goto d
}
goto a
b:return 0
}
func Fn12801(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,i,d,c,j,k,l,e,n,o,f,p int32
var q,r int64
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+12)
b=g+h
i= *_i32(a,uint32(l1)+4)
d=l0+i
c= *_i32(a,uint32(d))
j=int32(*_u8(a,uint32(d)+8))
if j==10{goto b
}
r= *_i64(a,uint32(d)+4)
*_i64(a,uint32(b)+4)=r
*_i32(a,uint32(b))=c
a:return l1+28
b:q= *_i64(a,uint32(c)+8)
k= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=q
l= *_i32(a,uint32(c))
e=l-1
*_i32(a,uint32(c))=e
if e==0{goto c
}
o=int32(*_u8(a,uint32(b)+9))
if o==0{goto a
}
f= *_i32(a,uint32(b))
p= *_i32(a,uint32(f))
*_i32(a,uint32(f))=p+1
goto a
c:Fn11458(m,c)
a=m.M
n=m.ExcPending
if n==0{goto a
}
return 0
}
func Fn12828(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,c,t,b,u,d,e,k,v,w,x,f,y,l,g,h int32
var z,n,i,A,o,B,p,C,q,D,r,E,F,G,j int32
s= *_i32(a,uint32(l1)+4)
c=l0+s
t=int32(*_u8(a,uint32(c)+8))
if t!=7{goto e
}
C=int32(*_u8(a,uint32(c)+9))
if C==0{j=l1
goto a
}
q= *_i32(a,uint32(c))
D= *_i32(a,uint32(q))
r=D-1
*_i32(a,uint32(q))=r
if r!=0{j=l1
goto a
}
*_i32(a,uint32(l0))=l1
f:E= *_i32(a,uint32(c))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
b:G= *_i32(a,uint32(l0))
j=G
a:return j+28
e: *_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(c)+12)
if b!= -1{goto h
}
i:A=int32(*_u8(a,uint32(c)+9))
if A==0{goto b
}
o= *_i32(a,uint32(c))
B= *_i32(a,uint32(o))
p=B-1
*_i32(a,uint32(o))=p
if p==0{goto f
}
goto b
h:u= *(*int32)(unsafe.Add(a,_consts[95]))
d=u+b*12
e= *_i32(a,uint32(d))
if 4294967293<uint32(e-1){goto c
}
k=int32(*_u8(a,uint32(e)+10))
if k==255{goto c
}
v=k-1
*_u8(a,uint32(e)+10)=uint8(v)
c: *_i32(a,uint32(d))=0
w= *_i32(a,uint32(d)+8)
if b!=w{goto j
}
k:x= *(*int32)(unsafe.Add(a,_consts[96]))
if x-1==b{goto l
}
m:goto i
j:Fn13277(m,b)
a=m.M
goto k
l:f=0
if b==f{i=f
goto d
}
y= *(*int32)(unsafe.Add(a,_consts[95]))
l=12
g=b
h=y+b*l-l
n:z= *_i32(a,uint32(h))
if z!=0{goto o
}
n=g-1
if n!=0{g=n
h=h-12
goto n
}
i=f
d: *(*int32)(unsafe.Add(a,_consts[96]))=i
goto m
o:i=g
goto d
g:return 0
}
func Fn12881(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,x,y,n,o,z,b,e,A,p,f,q,c,d,r,B int32
var C,s,g,t,h,i,j,D,E,F,G,u,H,I,J,k int32
var K,L,v,N,O int32
var w,P int64
l=0
x= *_i32(a,uint32(l0)+40)
y= *_i32(a,uint32(l1)+16)
n= *_i32(a,uint32(x+y))
if n==l{goto d
}
v=n
e:N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+N))=v
return l1+28
f:O= *_i32(a,uint32(l0))
return O
d:o= *(*int32)(unsafe.Add(a,_consts[97]))
z= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(z))
e= *_i32(a,uint32(o)+16)
A= *_i32(a,uint32(o)+12)
w= *_i64(a,uint32(b)+8)
p= *_i32(a,uint32(e+(A|base.I32_wrap_i64(w))<<2))
if p== -1{goto g
}
f=p+e
q= *_i32(a,uint32(f)+24)
if q==b{h=f
goto b
}
c=f
d=q
h:P= *_i64(a,uint32(c)+16)
if P!=w{goto a
}
if d==0{goto a
}
r= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(b)+16)
if r!=B{goto a
}
C=Fn37983(m,d+20,b+20,r)
a=m.M
if C==0{h=c
goto b
}
a:s= *_i32(a,uint32(c)+12)
if s== -1{goto i
}
g=s+e
t= *_i32(a,uint32(g)+24)
if t!=b{c=g
d=t
goto h
}
h=g
b:i=h
c:j= *_i32(a,uint32(i))
D=int32(*_u8(a,uint32(j)+16))
if D&8==0{goto j
}
k=j
k:K= *_i32(a,uint32(l0)+40)
L= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(K+L))=k
v=k
goto e
g:i=0
goto c
i:i=0
goto c
j: *_i32(a,uint32(l0))=l1
E=int32(*_u8(a,uint32(l1)+26))
if E==1{goto l
}
u=l
m:H=Fn13379(m,j,u,b)
a=m.M
I=m.ExcPending
if I!=0{goto n
}
J= *(*int32)(unsafe.Add(a,_consts[22]))
if J!=0{goto f
}
k=H
goto k
l:F= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(F))
u=G
goto m
n:return 0
}
func Fn12903(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,e,b,n,f,o,p,g,q,h,r,i,j,s int32
var t,d int32
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+9))
if l!=0{goto c
}
*_i32(a,uint32(c)+8)=0
d=l1
a:return d+28
c:e=0
*_i32(a,uint32(c)+8)=e
b= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(b))
f=n-1
*_i32(a,uint32(b))=f
if f==e{goto d
}
g= *_i32(a,uint32(b)+4)
if g==26{goto e
}
i=b
j=g
f:if j&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
b:t= *_i32(a,uint32(l0))
d=t
goto a
d:Fn13802(m,b)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0))
d=p
goto a
}
g:return 0
e:q=int32(*_u8(a,uint32(b)+17))
if q&2==0{goto b
}
h= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(h)+4)
i=h
j=r
goto f
}
func Fn12915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,i,j,e,k,l,f,n,b,o,g,p,q,r int32
var s int32
h= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
c=l0+h
d= *_i32(a,uint32(c)+12)
if d== -1{goto c
}
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+68)
e=j+d*28
k=int32(*_u8(a,uint32(e)+26))
if k&6==0{goto c
}
l= *_i32(a,uint32(e)+8)
f=l0+l
Fn13803(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(f)+8)=1
c:b= *_i32(a,uint32(c))
if b!=0{goto d
}
e:s= *_i32(a,uint32(l0))
return s+28
a:return 0
d:o= *_i32(a,uint32(b))
g=o-1
*_i32(a,uint32(b))=g
if g==0{goto f
}
q= *_i32(a,uint32(b)+4)
if q&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b: *_i32(a,uint32(c))=0
goto e
f:Fn13596(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn12958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,b,o,d,p,e,q,r,s,c,t int32
var f,u,g,v,w,x int32
_=k
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1)+8)
k=Fn13684(m,l0+h,l0+i,l0+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
b=l0+n
o=int32(*_u8(a,uint32(b)+9))
if o==0{goto b
}
d= *_i32(a,uint32(b))
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l1)+8)
c=l0+s
t=int32(*_u8(a,uint32(c)+9))
if t==0{goto c
}
f= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
g=u-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
v= *_i32(a,uint32(c))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:x= *_i32(a,uint32(l0))
return x+28
a:return 0
}
func Fn13208(m*base.Module){a:=m.M
var b,f,g,h,i,j,e,c,d,k,l int32
b= *(*int32)(unsafe.Add(a,_consts[98]))
if uint32(b)<1073741824{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if f&1!=0{goto a
}
Fn13870(m,2,9825061,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h=1
*(*uint8)(unsafe.Add(a,_consts[100]))=uint8(h)
i=257
*(*uint16)(unsafe.Add(a,_consts[101]))=uint16(i)
return
a:j= *(*int32)(unsafe.Add(a,_consts[99]))
e=131072
if uint32(b)<uint32(e){goto c
}
c=b+e
d:if 1073741824<=uint32(c){goto e
}
d=c
f:k=Fn11469(m,j,d<<2)
a=m.M
l=m.ExcPending
if l==0{*(*int32)(unsafe.Add(a,_consts[98]))=d
*(*int32)(unsafe.Add(a,_consts[99]))=k
return
}
b:return
c:c=b<<1
goto d
e:d=1073741824
goto f
}
func Fn13400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,f,g,h,i,j,d,b,e,k int32
if!(3<=uint32(l1-270)){*_i32(a,uint32(l0)+8)=273-l1
return
}
c=(l3+28)& -8
f=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if f==1{goto a
}
i=Fn11462(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=22
b=i
c: *_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=1
e=b+20
if l3!=0{goto d
}
e: *_i32(a,uint32(l0))=b
k=0
*_u8(a,uint32(l3+e))=uint8(k)
*_i32(a,uint32(l0)+8)=262
return
a:g=Fn11413(m,c)
a=m.M
h=m.ExcPending
if h==0{d=150
b=g
goto c
}
b:return
d:base.MemoryCopy(m,e,l2,l3)
goto e
}
func Fn13501(m*base.Module,l0 int32){a:=m.M
var p,q,r,b,s,t,u,v,w,g,x,y,h,z,i,A int32
var j,k,c,B,l,e,f,C,n,D int32
var E,o,F,G,d,H,I int64
_,_=t,w
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
b=r-32
m.G0=b
s= *_i32(a,uint32(l0))
if s==0{goto g
}
v= *_i32(a,uint32(l0)+16)
if v<0{goto a
}
o= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=4294967295
*_i64(a,uint32(b)+24)=o
F= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=F
G= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=G
w=28094152
d=base.I64_extend32_s(o)
g=0
x=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if x&4!=0{goto h
}
i= *(*int32)(unsafe.Add(a,_consts[104]))
A= *(*int32)(unsafe.Add(a,_consts[105]))
j= *_i32(a,uint32(i+(A|base.I32_wrap_i64(d))<<2))
if j== -1{e=g
goto b
}
k=j
i:c=k+i
I= *_i64(a,uint32(c)+16)
if I!=d{goto c
}
B= *_i32(a,uint32(c)+24)
if B!=0{goto c
}
f=c
d:C= *_i32(a,uint32(f))
n= *_i32(a,uint32(C))
if n==0{goto a
}
m.T0[n].(func(*base.Module,int32))(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto j
}
a:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
g:E= *_i64(a,uint32(l0)+8)
t=Fn13312(m,28089512,E)
a=m.M
u=m.ExcPending
if u==0{goto a
}
j:return
b:f=e
goto d
h:H=int64(*(*uint32)(unsafe.Add(a,_consts[106])))
if uint64(d)<uint64(H){goto k
}
l:f=0
goto d
k:y= *(*int32)(unsafe.Add(a,_consts[104]))
h=y+base.I32_wrap_i64(d)<<4
z=int32(*_u8(a,uint32(h)+8))
if z!=0{e=h
goto b
}
goto l
e:e=g
goto b
c:l= *_i32(a,uint32(c)+12)
if l!= -1{k=l
goto i
}
goto e
goto e
}
func Fn13502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k int32
var d,e int64
f=m.G0
b=f-16
m.G0=b
d= *(*int64)(unsafe.Add(a,_consts[107]))
if d!=0{goto b
}
e=1
c:c=Fn11436(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(c)+20)=l0
*_i32(a,uint32(c)+16)=l1
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=107374182401
*_i32(a,uint32(b)+8)=265
*_i32(a,uint32(b))=c
h=Fn13300(m,28089512,e,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(h))
m.G0=b+16
return j
d:Fn13872(m,1,8435400,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if d==9223372036854775807{goto d
}
e=d
goto c
a:return 0
}
func Fn13804(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,b,l,c,n,o,p,d,q,e,r,f,g int32
var s,t int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+9))
if k==0{goto a
}
b= *_i32(a,uint32(l0))
l= *_i32(a,uint32(b))
c=l-1
*_i32(a,uint32(b))=c
if c==0{goto c
}
d= *_i32(a,uint32(b)+4)
if d==26{goto d
}
f=b
g=d
e:if g&-1008!=0{goto a
}
Fn13207(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
a:t=m.G0
m.G0=t+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+8)=1
n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(n&15<<2)+uint32(_consts[108]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p==0{goto a
}
f:return
d:q=int32(*_u8(a,uint32(b)+17))
if q&2==0{goto a
}
e= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(e)+4)
f=e
g=r
goto e
}
func Fn13808(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,b,l,d,c,n,o,p,q,e,r,f,g int32
var s,t,u int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+17))
if k==0{goto a
}
b= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(b))
d=l-1
*_i32(a,uint32(b))=d
c= *_i32(a,uint32(b)+4)
if d==0{goto d
}
if c==26{goto e
}
f=b
g=c
f:if g&-1008!=0{goto a
}
Fn13207(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:Fn11458(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
g:u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
d:n= *_i32(a,uint32(c&15<<2)+uint32(_consts[108]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
Fn11458(m,l0)
a=m.M
p=m.ExcPending
if p==0{goto g
}
b:return
e:q=int32(*_u8(a,uint32(b)+17))
if q&2==0{goto a
}
e= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(e)+4)
f=e
g=r
goto f
}
func Fn14070(m*base.Module,l0 int32)int32{a:=m.M
var i,j,d,e,f,k,b,l,c,g,h int32
i=base.B2i32(l0<0)
if l0<0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[109]))
if j<=l0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[110]))
if d==0{goto c
}
e=d+l0*20
f= *_i32(a,uint32(e))
if 0<=f{b=f
goto a
}
k=int32(*_u8(a,uint32(e)+8))
if k!=1{b=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=8
return-1
a:l=m.Wasi_snapshot_preview1.Fd_datasync(m,b)
a=m.M
c=l&65535
if c!=0{goto d
}
h=0
e:return h
b:if i==0{b=l0
goto a
}
return-1
c:b=l0
goto a
d:if c==76{goto f
}
g=c
g: *(*int32)(unsafe.Add(a,_consts[35]))=g
h= -1
goto e
f:g=8
goto g
}
func Fn14229(m*base.Module,l0 int32){a:=m.M
var d,l,n,e,c,o,p,f,q,r,s,g,b,h,i,j int32
var t,k,u,v int32
d= *_i32(a,uint32(l0)+144)
if d!=0{l= *_i32(a,uint32(l0)+100)
n= *_i32(a,uint32(l0)+76)
if l!=0-n{e=0
c=0
for{o= *_i32(a,uint32(l0)+144)
p= *_i32(a,uint32(o+c))
Fn38023(m,p)
a=m.M
f=e+1
q= *_i32(a,uint32(l0)+100)
r= *_i32(a,uint32(l0)+76)
if uint32(f)<uint32(q+r){e=f
c=c+12
continue
}
break
break
}
s= *_i32(a,uint32(l0)+144)
g=s
}else{g=d
}
Fn38023(m,g)
a=m.M
*_i32(a,uint32(l0)+144)=0
}else{}
b= *_i32(a,uint32(l0)+140)
if b!= -1{h= *_i32(a,uint32(b))
if h!= -1{Fn37849(m,h)
a=m.M
}else{}
i= *_i32(a,uint32(b)+4)
if i!= -1{Fn37849(m,i)
a=m.M
}else{}
j= *_i32(a,uint32(b)+8)
if j!= -1{Fn37849(m,j)
a=m.M
}else{}
t= *_i32(a,uint32(b)+20)
Fn38023(m,t)
a=m.M
k= *_i32(a,uint32(b)+24)
u= *_i32(a,uint32(b)+20)
if k!=u{Fn38023(m,k)
a=m.M
}else{}
Fn38023(m,b)
a=m.M
*_i32(a,uint32(l0)+140)= -1
}else{}
v= *_i32(a,uint32(l0)+136)
Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+136)=0
return
}
func Fn14297(m*base.Module)int32{a:=m.M
var b,c,d int32
_=c
b=0
*(*int32)(unsafe.Add(a,_consts[111]))=b
*(*int32)(unsafe.Add(a,_consts[112]))=b
*(*int32)(unsafe.Add(a,_consts[113]))=b
*(*int32)(unsafe.Add(a,_consts[114]))=b
*(*int32)(unsafe.Add(a,_consts[115]))=b
c=27832192
d= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=d+1
*(*int32)(unsafe.Add(a,_consts[117]))=b
*(*int32)(unsafe.Add(a,_consts[118]))=b
*(*int32)(unsafe.Add(a,_consts[119]))=b
*(*int32)(unsafe.Add(a,_consts[120]))=b
*(*int32)(unsafe.Add(a,_consts[121]))=b
*(*int32)(unsafe.Add(a,_consts[122]))=b
*(*int32)(unsafe.Add(a,_consts[123]))=b
*(*int32)(unsafe.Add(a,_consts[124]))=b
m.Gophper.Fn_request(m,b)
a=m.M
return b
}
func Fn14338(m*base.Module,l0 int32){a:=m.M
var c,d,i,j int64
var k,b,e,f,l,g,h,n,o,p,q int32
c=0
k=m.G0
b=k-32
m.G0=b
e=l0-48
d= *_i64(a,uint32(e))
*_i64(a,uint32(e))=c
if d!=c{goto b
}
c:f=l0-24
l= *_i32(a,uint32(f))
g=0
*_i32(a,uint32(f))=g
h=l0-8
n= *_i32(a,uint32(h))
*_i32(a,uint32(h))=g
*_i32(a,uint32(b)+8)=l
i= *_i64(a,uint32(l0-32))
*_i64(a,uint32(b))=i
*_i32(a,uint32(b)+24)=n
j= *_i64(a,uint32(l0-16))
*_i64(a,uint32(b)+16)=j
Fn13803(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13803(m,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13600(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b+32
return
b:m.Gophper.Obj_release(m,d)
a=m.M
goto c
a:return
}
func Fn14402(m*base.Module,l0 int32)int32{a:=m.M
var e,h,b,i,j,k,l,n,o,d,p,q,r,s,t,f int32
var g,u,v,w,c int32
e= *_i32(a,uint32(l0)+196)
if e==0{goto d
}
r= *_i32(a,uint32(l0)+200)
s=Fn14399(m,l0,e,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
f= *_i32(a,uint32(l0)+204)
if f==0{goto c
}
g=0
u= *_i32(a,uint32(l0)+208)
v=Fn14400(m,l0,f,u,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=g
goto b
}
c:c=1
b:return c
d:h= *_i32(a,uint32(l0)+204)
if h==0{goto c
}
b=0
i=Fn14393(m,l0,9359026,1,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{c=b
goto b
}
k= *_i32(a,uint32(l0)+204)
l= *_i32(a,uint32(l0)+208)
n=Fn14400(m,l0,k,l,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{c=b
goto b
}
d=0
p=Fn14393(m,l0,9358281,d,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
c=b
goto b
a:return 0
e:return 0
}
func Fn14445(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,j,k,c,d,e,l,f,g,n,o,h,p,q,r,s int32
var i,t,u int32
if l0==0{goto a
}
if l1==0{goto a
}
b=int32(*_u8(a,uint32(l0)))
j=int32(*_u8(a,uint32(l1)))
if b==j{goto c
}
p=l2
q=j
r=b
d:if p==0{goto e
}
if base.I32_extend8_s(q)<base.I32_extend8_s(r){goto f
}
s= -1
g:i=s
b:return i
a:if l0!=0{goto h
}
t= -1
i:if l0!=l1{goto j
}
u=0
k:return u
c:k=1
c=l0+k
d=l1+k
e=l2
l=b
l:f=0
if l==f{i=f
goto b
}
if e==0{i=f
goto b
}
g=1
n=e-g
o=int32(*_u8(a,uint32(d)))
h=int32(*_u8(a,uint32(c)))
if o==h{c=c+g
d=d+g
e=n
l=h
goto l
}
p=n
q=o
r=h
goto d
e:return 0
f:s=1
goto g
h:t=1
goto i
j:u=t
goto k
}
func Fn14999(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,o,p,g,q,r,h,i,s,t,u,v,j int32
var k,l,c,w,x,y,z,A,B,n,C int32
b= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(b)+uint32(_consts[125]))
if d==16{goto b
}
if d<8{goto c
}
i= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=i+1
s= *_i32(a,uint32(b)+8)
t=int32(*_u8(a,uint32(b)+uint32(_consts[126])))
*_u8(a,uint32(i+s))=uint8(t)
u=int32(*_u8(a,uint32(b)+uint32(_consts[127])))
*_u16(a,uint32(b)+uint32(_consts[126]))=uint16(u)
v= *_i32(a,uint32(b)+uint32(_consts[125]))
j=v-8
d: *_i32(a,uint32(b)+uint32(_consts[125]))=j
c:k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(l0)+16)
if uint32(k)<uint32(l){goto e
}
c=l
f:if c==0{goto a
}
if c!=0{goto g
}
h:y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=y+c
z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=z+c
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=A+c
B= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=B-c
n= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=n-c
if n!=c{goto a
}
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=C
a:return
b:e= *_i32(a,uint32(b)+20)
f=1
*_i32(a,uint32(b)+20)=e+f
o= *_i32(a,uint32(b)+8)
p=int32(*_u8(a,uint32(b)+uint32(_consts[126])))
*_u8(a,uint32(e+o))=uint8(p)
g= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=g+f
q= *_i32(a,uint32(b)+8)
r=int32(*_u8(a,uint32(b)+uint32(_consts[127])))
*_u8(a,uint32(g+q))=uint8(r)
h=0
*_u16(a,uint32(b)+uint32(_consts[126]))=uint16(h)
j=h
goto d
e:c=k
goto f
g:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,w,x,c)
goto h
}
func Fn15070(m*base.Module,l0 int32)int32{a:=m.M
var e,g,h,i,j,b,k,l,c,n,o,p,q,d,f,r int32
e=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0== -1{d=e
goto b
}
j= *(*int32)(unsafe.Add(a,_consts[128]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,24)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{d=e
goto b
}
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b)+16)=4294967294
*_i32(a,uint32(b)+12)=l0
l= *(*int32)(unsafe.Add(a,_consts[128]))
c=m.T0[l].(func(*base.Module,int32)int32)(m,l0+1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{goto d
}
*_i32(a,uint32(b))=c
q=0
*_u8(a,uint32(c))=uint8(q)
d=b
b:f=d
e:r=m.G0
m.G0=r+32
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:o= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
goto e
}
func Fn15111(m*base.Module,l0 int32)int32{a:=m.M
var b,I,t,i,j,u,J,v,d,w,k,l,x,K,y,e int32
var z,n,o,A,L,B,f,C,p,q,D,N,E,g,F,r int32
var s,G,O,H,h,c int32
b=0
if l0==b{c=b
goto a
}
I=int32(*_u8(a,uint32(l0)))
switch I-97{case 0:goto g
default:c=b
case 6:goto h
case 11:goto i
case 16:goto j
}
a:return c
j:F=8475647
if l0==F{goto k
}
if l0==0{goto l
}
r=l0
s=F
m:G=int32(*_u8(a,uint32(r)))
O=int32(*_u8(a,uint32(s)))
if G!=O{goto n
}
H=1
if G!=0{r=r+H
s=s+H
goto m
}
h=1
b:if h==0{c=b
goto a
}
c=27898944
goto a
g:z=8691746
if l0==z{goto o
}
if l0==0{goto p
}
n=l0
o=z
q:A=int32(*_u8(a,uint32(n)))
L=int32(*_u8(a,uint32(o)))
if A!=L{goto r
}
B=1
if A!=0{n=n+B
o=o+B
goto q
}
f=1
c:if f!=0{goto s
}
C=8560205
if l0==C{goto t
}
if l0==0{goto u
}
p=l0
q=C
v:D=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(q)))
if D!=N{goto w
}
E=1
if D!=0{p=p+E
q=q+E
goto v
}
g=1
d:if g==0{c=b
goto a
}
return 27898864
h:w=8504964
if l0==w{goto x
}
if l0==0{goto y
}
k=l0
l=w
z:x=int32(*_u8(a,uint32(k)))
K=int32(*_u8(a,uint32(l)))
if x!=K{goto A
}
y=1
if x!=0{k=k+y
l=l+y
goto z
}
e=1
e:if e==0{c=b
goto a
}
return 27898704
i:t=8498095
if l0==t{goto B
}
if l0==0{goto C
}
i=l0
j=t
D:u=int32(*_u8(a,uint32(i)))
J=int32(*_u8(a,uint32(j)))
if u!=J{goto E
}
v=1
if u!=0{i=i+v
j=j+v
goto D
}
d=1
f:if d==0{c=b
goto a
}
return 27898624
B:d=1
goto f
C:d=0
goto f
E:d=0
goto f
x:e=1
goto e
y:e=0
goto e
A:e=0
goto e
o:f=1
goto c
p:f=0
goto c
r:f=0
goto c
s:return 27898784
t:g=1
goto d
u:g=0
goto d
w:g=0
goto d
k:h=1
goto b
l:h=0
goto b
n:h=0
goto b
}
func Fn15125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,h,e,i,j,d,k,l,f,g,n,o,b int32
c= *_i32(a,uint32(l0)+4)
h=int32(*_u8(a,uint32(l0)+24))
if h&2!=0{goto c
}
if c!=0{goto d
}
g=0
*_i32(a,uint32(l2))=g
*_i32(a,uint32(l4))=g
return-1
a:return b&(b>>31)
e:n=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=n
goto a
c:if c!=0{goto e
}
e=0
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l4))=e
return-1
d:i= *_i32(a,uint32(l4))
j= *_i32(a,uint32(l0)+12)
d=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,j,l1,l2,l3,l4,l5)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if l5==0{b=d
goto a
}
if d!=0{b=d
goto a
}
l= *_i32(a,uint32(l4))
if l!=i{goto f
}
f=0
g:b=f
goto a
b:return 0
f:f= -2
goto g
}
func Fn15137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,e,c,j,d,g,b,h,i int32
_=j
if l3==0{goto a
}
e= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l4))
j=base.B2i32(e<c)
if e<c{goto b
}
d=c
c: *_i32(a,uint32(l2))=d
*_i32(a,uint32(l4))=d
if e<c{goto d
}
g=c
e:if 0<d{goto f
}
g:return g
a:f=0
*_i32(a,uint32(l4))=f
*_i32(a,uint32(l2))=f
return f
b:d=e
goto c
d:g= -3
goto e
f:b=0
h:h=int32(*_i8(a,uint32(b+l3)))
if h<0{goto i
}
*_u8(a,uint32(b+l1))=uint8(h)
i=b+1
if uint32(l3+i)<uint32(d+l3){b=i
goto h
}
goto g
i: *_i32(a,uint32(l2))=b
*_i32(a,uint32(l4))=b
return-2
}
func Fn15263(m*base.Module,l0 int32)int32{b:=m.M
var a,f,g,h,c,i,e,d,j,k,l,n,o int32
a=Fn15305(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto b
}
g= *(*int32)(unsafe.Add(b,uint32(a)+32))
if g!=0{goto c
}
c=0
*(*int32)(unsafe.Add(b,uint32(a)+288))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+268))=c
*(*int32)(unsafe.Add(b,uint32(a)+104))=c
i= *(*int32)(unsafe.Add(b,uint32(a)+360))
*(*int32)(unsafe.Add(b,uint32(a)+360))=i&8087648
*(*int32)(unsafe.Add(b,uint32(a)+276))=c
e=1
*(*int32)(unsafe.Add(b,uint32(a)+364))=e
*(*int32)(unsafe.Add(b,uint32(a)+208))=e
d:d=Fn15294(m,a,l0,0,1)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto e
}
f:Fn15304(m,a)
b=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
b:return 0
c:if a==0{goto g
}
*(*int32)(unsafe.Add(b,uint32(a)+288))=1
*(*int32)(unsafe.Add(b,uint32(a)+208))=1
h= *(*int32)(unsafe.Add(b,uint32(a)+360))
*(*int32)(unsafe.Add(b,uint32(a)+360))=h&6889572|0
*(*int32)(unsafe.Add(b,uint32(a)+364))=0
g:goto d
e:k=Fn15192(m,a,d)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if 0<=k{goto h
}
Fn15292(m,d)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
h:return a
}
func Fn15421(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,r,k,f,b,g,h,l,s,n,c,o,e,p,q int32
var i int32
j=0
if l0==l1{goto e
}
d=l0
f:r= *_i32(a,uint32(d)+4)
switch r-1{case 0:goto g
default:case 4,16:goto h
}
c:e= *_i32(a,uint32(d)+20)
if e!=l1{goto i
}
p=0
j:if p!=0{d=e
goto f
}
if e!=l1{goto k
}
q=1
l:return q
e:return 1
b:return i
h:i= -1
goto b
g:k= *_i32(a,uint32(d)+48)
if k==0{goto c
}
f=k
m:b= *_i32(a,uint32(f)+12)
if l2|b==0{i=j
goto b
}
if l2==0{goto d
}
if b==0{goto d
}
if b==l2{goto n
}
if b==0{goto o
}
if l2==0{goto p
}
g=b
h=l2
q:l=int32(*_u8(a,uint32(g)))
s=int32(*_u8(a,uint32(h)))
if l!=s{goto r
}
n=1
if l!=0{g=g+n
h=h+n
goto q
}
c=1
a:if c!=0{i=j
goto b
}
d:o= *_i32(a,uint32(f))
if o!=0{f=o
goto m
}
goto c
n:c=1
goto a
o:c=0
goto a
p:c=0
goto a
r:c=0
goto a
i:p=e
goto j
k:q= -1
goto l
}
func Fn15579(m*base.Module,l0 int32)int32{a:=m.M
var e,j,k,l,b,n,c,o,d,g,h,p,f,i,q int32
e=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
if l0==0{goto d
}
b=Fn37997(m,l0)
a=m.M
if b<0{f=e
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[128]))
c=m.T0[n].(func(*base.Module,int32)int32)(m,b+1)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if c==0{f=e
goto a
}
if b!=0{goto f
}
b:p=0
*_u8(a,uint32(b+c))=uint8(p)
g:f=c
a:i=f
h:q=m.G0
m.G0=q+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:i=0
goto h
e:return 0
f:d=e
i:g=int32(*_u8(a,uint32(l0+d)))
*_u8(a,uint32(d+c))=uint8(g)
if g==0{goto g
}
h=d+1
if b!=h{d=h
goto i
}
goto b
goto b
}
func Fn15693(m*base.Module,l0 int32)int32{a:=m.M
var l,n,b,f,E,o,p,q,r,g,F,c,s,t,u,v int32
var w,G,h,e,i,x,y,z,A,H,j,d,B,C,I,J int32
var K,L,D,k int32
l=0
n= *_i32(a,uint32(l0))
b=n
f=n
e:E=int32(*_u8(a,uint32(b)))
o=E-9
if 23<uint32(o){goto c
}
if int32(1)<<(uint(o)%32)&8388627==0{goto c
}
p=1
q=b+p
*_i32(a,uint32(l0))=q
b=q
f=f+p
goto e
f:r=50000
g=0
F=m.G0
c=F-16
m.G0=c
s=int32(*_i8(a,uint32(b)))
if s<g{goto g
}
u=s&255
if g==u{d=b
goto a
}
*_i32(a,uint32(c)+12)=1
v=u
h:w=0
G=Fn15206(m,v,w)
a=m.M
if G==0{d=b
goto a
}
h= *_i32(a,uint32(c)+12)
if uint32(r)<uint32(h){goto d
}
e=b+h
i=r-h
i:x=int32(*_i8(a,uint32(e)))
if 0<=x{goto j
}
*_i32(a,uint32(c)+12)=4
z=Fn15595(m,e,c+12)
a=m.M
if z<0{d=e
goto a
}
A=z
k:H=Fn15205(m,A,w)
a=m.M
if H==0{d=e
goto a
}
j= *_i32(a,uint32(c)+12)
if uint32(i)<uint32(j){goto d
}
e=e+j
i=i-j
goto i
c:goto f
b:return k
l:if d==0{k=l
goto b
}
if b==d{k=l
goto b
}
B=d-f
C= *_i32(a,uint32(l0)+12)
if C!=0{goto m
}
K=Fn15577(m,b,B)
a=m.M
L=m.ExcPending
if L!=0{goto n
}
D=K
o: *_i32(a,uint32(l0))=d
k=D
goto b
a:m.G0=c+16
goto l
g: *_i32(a,uint32(c)+12)=4
t=Fn15595(m,b,c+12)
a=m.M
if 0<=t{v=t
goto h
}
d=b
goto a
d:d=0
goto a
j:y=x&255
if g==y{d=e
goto a
}
*_i32(a,uint32(c)+12)=1
A=y
goto k
m:I=Fn15102(m,C,b,B)
a=m.M
J=m.ExcPending
if J==0{D=I
goto o
}
n:return 0
}
func Fn15707(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,e,j,k,b,l,c,n,f,o,d,p,q,g,r int32
var s int32
h= *_i32(a,uint32(l2)+4)
switch h-9{case 0,4:goto c
default:case 6,7,8:goto d
}
k= *_i32(a,uint32(l2)+32)
b=Fn15415(m,l2,k,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto e
}
q= *_i32(a,uint32(b)+32)
g=0
Fn15683(m,l1,q,b,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn15359(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d:return
c:i= *_i32(a,uint32(l2)+32)
e=0
Fn15683(m,l1,i,l2,e,e)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
e:if l0==0{goto f
}
f= *_i32(a,uint32(l0)+20)
if f!=0{goto g
}
d=0
Fn15147(m,d,d,d,1,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return
f:c=0
Fn15147(m,c,c,c,1,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
g:Fn15273(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn15721(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,g,h,p,i,j,q,k,c,r,l,n,s,t int32
var u,o,d int32
e=0
if l0==e{goto c
}
b= *_i32(a,uint32(l0)+64)
if b==0{d=e
goto a
}
f= *_i32(a,uint32(l0)+68)
if f!=0{goto d
}
g=b
e:h= *_i32(a,uint32(g)+4)
switch h-1{case 0:goto f
case 1,17:d=2
goto a
case 2:goto g
case 3,4,5,6,7,10,11:goto h
case 8,12:goto i
case 9,13:goto j
case 14,15,16,18,19:goto k
default:}
c:d= -1
a:return d
k:return 0
j:return 10
i:return 9
h:return h
g:if b==0{goto b
}
j=1
q= *_i32(a,uint32(b)+4)
if uint32(j)<uint32(q-3){goto b
}
k= *_i32(a,uint32(b)+40)
if k==0{l=j
goto l
}
c=k
m:r=int32(*_u8(a,uint32(c)))
switch r{case 0:goto n
default:case 9,10,13,32:goto o
}
b:l=0
l:n=l
p:if n==0{goto q
}
s= *_i32(a,uint32(l0)+64)
t=Fn15423(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto r
}
if t!=0{goto s
}
o=13
t:return o
f:p= *_i32(a,uint32(l0)+16)
if(p-2)&-3!=0{goto u
}
i=15
v:return i
d:g=f
goto e
u:i=1
goto v
n:n=1
goto p
o:c=c+1
goto m
q:return 3
r:return 0
s:o=14
goto t
}
func Fn15764(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,u,e,f,c,g,v,h,w,i,x,b,y,z int32
var A,B,j,k,d,l,C,n,D,o,E,F,p,G,q,H int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
if l1==0{goto a
}
u= *_i32(a,uint32(l1)+8)
if u!=2{goto a
}
e=0
*_i32(a,uint32(l1)+8)=e
f= *_i32(a,uint32(l1)+24)
if f<=e{goto a
}
c=4
g=f
f:v= *_i32(a,uint32(l1)+28)
h=v+c
w= *_i32(a,uint32(h-4))
if w!=0{goto c
}
i= *_i32(a,uint32(h))
if i<0{goto c
}
x= *_i32(a,uint32(l0)+56)
b= *_i32(a,uint32(x+i<<2))
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
m.G0=A-32
if b==0{goto b
}
B= *_i32(a,uint32(b)+8)
if B!=2{goto b
}
j=0
*_i32(a,uint32(b)+8)=j
k= *_i32(a,uint32(b)+24)
if k<=j{goto b
}
d=4
l=k
h:C= *_i32(a,uint32(b)+28)
n=C+d
D= *_i32(a,uint32(n-4))
if D!=0{goto d
}
o= *_i32(a,uint32(n))
if o<0{goto d
}
E= *_i32(a,uint32(l0)+56)
F= *_i32(a,uint32(E+o<<2))
Fn15764(m,l0,F)
a=m.M
d:p=l-1
if p!=0{d=d+20
l=p
goto h
}
b:G=m.G0
m.G0=G+32
c:q=g-1
if q!=0{c=c+20
g=q
goto f
}
a:H=m.G0
m.G0=H+32
return
e:base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
}
func Fn15877(m*base.Module,l0 int32){a:=m.M
var b,e,j,k,c,f,l,n,g,d,h,o,p,i,q,r int32
var s,t int32
if l0!=0{goto d
}
e:return
d:b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
e= *_i32(a,uint32(b))
j= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{goto b
}
c=e
f:f= *_i32(a,uint32(c))
l= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f!=0{c=f
goto f
}
b:g= *_i32(a,uint32(l0)+32)
if g!=0{goto g
}
h:i= *_i32(a,uint32(l0)+36)
if i!=0{goto i
}
c:s= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t==0{goto e
}
a:return
g:d=g
j:h= *_i32(a,uint32(d))
o= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{d=h
goto j
}
goto h
i:q= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[q].(func(*base.Module,int32))(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn15938(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ag,s,t,ah,bu,ai,r,u,bv,v,w,x,aj,bw,ak,l int32
var n,g,al,am,an,ao,ap,aq,y,ar,as,z,at,au,A,av int32
var aw,ax,ay,B,C,D,E,az,aA,F,aB,aC,aD,b,aE,G int32
var aF,bx,by,bz,bA,bB,bC,aG,H,I,aH,bD,c,aI,bE,aJ int32
var o,k,h,aK,aL,aM,aN,aO,aP,J,aQ,aR,K,aS,aT,L int32
var aU,aV,aW,aX,N,O,P,Q,aY,aZ,R,a0,a1,a2,d,a3 int32
var S,a4,bF,bG,bH,bI,bJ,bK,a5,T,U,a6,bL,e,bM,p int32
var i,a7,a8,a9,ba,bb,bc,V,bd,be,W,bf,bg,X,bh,bi int32
var bj,bk,Y,Z,aa,ab,bl,bm,ac,bn,bo,bp,f,bq,ad,br int32
var bN,bO,bP,bQ,bR,bS,bs,ae,af,bt,bT,j,q int32
if l1==0{goto q
}
if l2==0{goto m
}
ag=9151943
if l2==ag{goto r
}
if l2==0{goto s
}
s=l2
t=ag
t:ah=int32(*_u8(a,uint32(s)))
bu=int32(*_u8(a,uint32(t)))
if ah!=bu{goto u
}
ai=1
if ah!=0{s=s+ai
t=t+ai
goto t
}
r=1
f:if r==0{goto m
}
u=Fn16059(m,l1,l2)
a=m.M
bv=m.ExcPending
if bv!=0{goto v
}
if l0==0{q=u
goto d
}
if u!=0{q=u
goto d
}
w:v= *_i32(a,uint32(l0)+4)
if l2==v{goto x
}
if l2==0{goto y
}
if v==0{goto z
}
w=l2
x=v
A:aj=int32(*_u8(a,uint32(w)))
bw=int32(*_u8(a,uint32(x)))
if aj!=bw{goto B
}
ak=1
if aj!=0{w=w+ak
x=x+ak
goto A
}
l=1
e:if l!=0{goto C
}
D:aI= *_i32(a,uint32(l0)+48)
if aI==0{goto E
}
bE= *_i32(a,uint32(aI)+8)
aJ=bE
F:if aJ<2{goto G
}
o= *_i32(a,uint32(l0)+48)
if l2!=0{goto H
}
k=9582942
I:h=0
if o==h{e=h
goto a
}
if k==0{e=h
goto a
}
aK= *_i32(a,uint32(o)+4)
if aK==0{e=h
goto a
}
aL= *_i32(a,uint32(o)+16)
aM=base.I32_rotl(aL,int32(15))
aN=aL^15104
aO=int32(*_u8(a,uint32(k)))
if aO!=0{goto J
}
L=aN
aU=aM
K:aV= *_i32(a,uint32(o))
aW=L*81
aX=7
N=5
O=base.I32_rotl(aW+base.I32_rotl(aU+L*9,aX)*N,aX)*N
P=O^aW+base.I32_rotl(O,int32(14))
Q=P^O+base.I32_rotl(P,int32(26))
aY=Q^P+base.I32_rotl(Q,N)
aZ=aY^Q+base.I32_rotl(aY,int32(24))
R=aK-1
a0=aZ&R
a1=aV+a0*20
a2= *_i32(a,uint32(a1))
if a2==0{e=h
goto a
}
d=a1
a3=a2
S=0
L:if a3!=aZ|-2147483648{goto g
}
a4= *_i32(a,uint32(d)+4)
bF= *_i32(a,uint32(o)+12)
if bF==0{goto h
}
if k!=a4{goto h
}
bG= *_i32(a,uint32(d)+8)
if bG!=0{goto h
}
bH= *_i32(a,uint32(d)+12)
if bH==0{goto n
}
h:bI=Fn37990(m,a4,k)
a=m.M
if bI!=0{goto g
}
bJ= *_i32(a,uint32(d)+8)
if bJ!=0{goto g
}
bK= *_i32(a,uint32(d)+12)
if bK==0{goto n
}
g:a5=S+(a0+1)
if a5&R!=0{goto M
}
T=aV
N:U= *_i32(a,uint32(T))
if U==0{e=h
goto a
}
a6=S+1
if uint32(a6)<=uint32((a5-U)&R){d=T
a3=U
S=a6
goto L
}
e=h
a:if e==0{q=0
goto d
}
bM= *_i32(a,uint32(e)+52)
p= *_i32(a,uint32(bM)+28)
i=0
if p==i{j=i
goto b
}
if l1==0{j=i
goto b
}
a7= *_i32(a,uint32(p)+4)
if a7==0{j=i
goto b
}
a8= *_i32(a,uint32(p)+16)
a9=base.I32_rotl(a8,int32(15))
ba=a8^15104
bb=int32(*_u8(a,uint32(l1)))
if bb!=0{goto O
}
X=ba
bh=a9
P:bi= *_i32(a,uint32(p))
bj=X*81
bk=7
Y=5
Z=base.I32_rotl(bj+base.I32_rotl(bh+X*9,bk)*Y,bk)*Y
aa=Z^bj+base.I32_rotl(Z,int32(14))
ab=aa^Z+base.I32_rotl(aa,int32(26))
bl=ab^aa+base.I32_rotl(ab,Y)
bm=bl^ab+base.I32_rotl(bl,int32(24))
ac=a7-1
bn=bm&ac
bo=bi+bn*20
bp= *_i32(a,uint32(bo))
if bp==0{j=i
goto b
}
f=bo
bq=bp
ad=0
Q:if bq!=bm|-2147483648{goto i
}
br= *_i32(a,uint32(f)+4)
bN= *_i32(a,uint32(p)+12)
if bN==0{goto j
}
if l1!=br{goto j
}
bO= *_i32(a,uint32(f)+8)
if bO!=0{goto j
}
bP= *_i32(a,uint32(f)+12)
if bP==0{goto o
}
j:bQ=Fn37990(m,br,l1)
a=m.M
if bQ!=0{goto i
}
bR= *_i32(a,uint32(f)+8)
if bR!=0{goto i
}
bS= *_i32(a,uint32(f)+12)
if bS==0{goto o
}
i:bs=ad+(bn+1)
if bs&ac!=0{goto R
}
ae=bi
S:af= *_i32(a,uint32(ae))
if af==0{j=i
goto b
}
bt=ad+1
if uint32(bt)<=uint32((bs-af)&ac){f=ae
bq=af
ad=bt
goto Q
}
j=i
b:q=j
d:return q
q:return 0
m:if l0!=0{goto w
}
return 0
r:r=1
goto f
s:r=0
goto f
u:r=0
goto f
v:return 0
x:l=1
goto e
y:l=0
goto e
z:l=0
goto e
B:l=0
goto e
C:n= *_i32(a,uint32(l0)+28)
g=0
if n==g{c=g
goto c
}
if l1==0{c=g
goto c
}
al= *_i32(a,uint32(n)+4)
if al==0{c=g
goto c
}
am= *_i32(a,uint32(n)+16)
an=base.I32_rotl(am,int32(15))
ao=am^15104
ap=int32(*_u8(a,uint32(l1)))
if ap!=0{goto T
}
A=ao
av=an
U:aw= *_i32(a,uint32(n))
ax=A*81
ay=7
B=5
C=base.I32_rotl(ax+base.I32_rotl(av+A*9,ay)*B,ay)*B
D=C^ax+base.I32_rotl(C,int32(14))
E=D^C+base.I32_rotl(D,int32(26))
az=E^D+base.I32_rotl(E,B)
aA=az^E+base.I32_rotl(az,int32(24))
F=al-1
aB=aA&F
aC=aw+aB*20
aD= *_i32(a,uint32(aC))
if aD==0{c=g
goto c
}
b=aC
aE=aD
G=0
V:if aE!=aA|-2147483648{goto k
}
aF= *_i32(a,uint32(b)+4)
bx= *_i32(a,uint32(n)+12)
if bx==0{goto l
}
if l1!=aF{goto l
}
by= *_i32(a,uint32(b)+8)
if by!=0{goto l
}
bz= *_i32(a,uint32(b)+12)
if bz==0{goto p
}
l:bA=Fn37990(m,aF,l1)
a=m.M
if bA!=0{goto k
}
bB= *_i32(a,uint32(b)+8)
if bB!=0{goto k
}
bC= *_i32(a,uint32(b)+12)
if bC==0{goto p
}
k:aG=G+(aB+1)
if aG&F!=0{goto W
}
H=aw
X:I= *_i32(a,uint32(H))
if I==0{c=g
goto c
}
aH=G+1
if uint32(aH)<=uint32((aG-I)&F){b=H
aE=I
G=aH
goto V
}
c=g
c:if c!=0{q=c
goto d
}
goto D
T:aq=ap
y=l1+1
ar=ao
as=an
Y:z=(ar+aq&255)*9
at=base.I32_rotl(z+as,int32(7))*5
au=int32(*_u8(a,uint32(y)))
if au!=0{aq=au
y=y+1
ar=z
as=at
goto Y
}
A=z
av=at
goto U
Z:bD= *_i32(a,uint32(b)+16)
c=bD
goto c
p:goto Z
W:H=b+20
goto X
E:aJ= -1
goto F
G:return 0
H:k=l2
goto I
J:aP=aO
J=k+1
aQ=aN
aR=aM
aa:K=(aQ+aP&255)*9
aS=base.I32_rotl(K+aR,int32(7))*5
aT=int32(*_u8(a,uint32(J)))
if aT!=0{aP=aT
J=J+1
aQ=K
aR=aS
goto aa
}
L=K
aU=aS
goto K
ab:bL= *_i32(a,uint32(d)+16)
e=bL
goto a
n:goto ab
M:T=d+20
goto N
O:bc=bb
V=l1+1
bd=ba
be=a9
ac:W=(bd+bc&255)*9
bf=base.I32_rotl(W+be,int32(7))*5
bg=int32(*_u8(a,uint32(V)))
if bg!=0{bc=bg
V=V+1
bd=W
be=bf
goto ac
}
X=W
bh=bf
goto P
ad:bT= *_i32(a,uint32(f)+16)
j=bT
goto b
o:goto ad
R:ae=f+20
goto S
}
func Fn15942(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,l,n,o,g,h,b,p,e,f,q,i,r,s,t int32
var u,c,j,v int32
d=0
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l2==0{c=d
goto b
}
o= *_i32(a,uint32(l2))
if o==1{c=d
goto b
}
if l1==l2{goto f
}
i= *_i32(a,uint32(l2)+48)
if i&65536!=0{c=d
goto b
}
*_i32(a,uint32(l2)+48)=i|65536
r= *_i32(a,uint32(l2)+64)
s=Fn15942(m,l0,l1,r)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u= *_i32(a,uint32(l2)+48)
*_i32(a,uint32(l2)+48)=u^65536
c=s
b:j=c
g:v=m.G0
m.G0=v+32
return j
e:base.Wasm_trap_unreachable()
for{}
f:g=0
h= *_i32(a,uint32(l1))
switch h-2{case 0,19,20,21,22:goto h
case 1,7,8,9,10,11,16,17,18:e=g
goto d
case 2,3,12:b=36
goto a
case 4,5,6:goto i
case 13:goto j
case 14:goto k
case 15,23:goto l
case 24:goto m
default:}
if h!=2000{e=g
goto d
}
m:b=20
a:p= *_i32(a,uint32(l1+b))
e=p
d:f=0
Fn15919(m,l0,3009,l1,e,8682777,f,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
j=3009
goto g
k:b=32
goto a
i:b=16
goto a
l:b=24
goto a
h:b=12
goto a
j:b=52
goto a
c:return 0
}
func Fn16164(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,b,k,d,l,n,o,e,f,p int32
var c int64
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[128]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
e=0
d:f=e
e:p=m.G0
m.G0=p+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b))=1
d=Fn16156(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{*_i32(a,uint32(b))=9
e=b
goto d
}
n= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
goto e
}
func Fn16359(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,l,e,n,g,b,c,o,p,q,d,h,r,i,s,j int32
var t,u,k,v,w,x int32
if l0!=0{goto d
}
f=l1+216
e:l= *_i32(a,uint32(f))
e= *_i32(a,uint32(l))
if e==0{goto f
}
if l2==0{goto g
}
n= *_i32(a,uint32(l2))
g=n
h:if g<=0{goto c
}
b=0
i:c=0
if l2==c{d=c
goto b
}
if b<0{d=c
goto b
}
o= *_i32(a,uint32(l2))
if o<=b{d=c
goto b
}
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(p+b<<2))
d=q
b:h=Fn16638(m,l0,l1,d,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h==1{goto j
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121103,311,8749502)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
Fn17930(m,20,h,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
d:f=l0+1784
goto e
f:return 0
c:w= *_i32(a,uint32(e)+8)
Fn19522(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e)+8)=l2
return 1
g:g= -1
goto h
a:return 0
j:i=b+1
if l2==0{goto k
}
s= *_i32(a,uint32(l2))
j=s
l:if i<j{b=i
goto i
}
goto c
k:j= -1
goto l
}
func Fn16364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,e,f,l,c,d,n,b,g,o,p,h int32
if l0==0{goto a
}
switch l1-1{case 0:goto d
case 1:goto e
default:}
a:return 0
b:if uint32(d)<=uint32(c){goto a
}
n= *_i32(a,uint32(l0)+20)
b=n+c*20
g=d-c
f:o= *_i32(a,uint32(b))
if o==0{goto c
}
p= *_i32(a,uint32(b+4))
if p==0{goto c
}
*_i32(a,uint32(l0))=b
return 1
d:l= *_i32(a,uint32(l0)+24)
c=0
d=l
goto b
e:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+20)
k=base.I32_div_s(i-j,int32(20))
e=k+1
f= *_i32(a,uint32(l0)+24)
if uint32(e)<uint32(f){c=e
d=f
goto b
}
goto a
c:h=g-1
if h!=0{b=b+20
g=h
goto f
}
goto a
goto a
}
func Fn16370(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,r,b,c,s,l,e,t,u,v,f,g,h,n,o,p int32
var i,q,j,d,w,x,y,z int32
k=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=k
c=Fn19981(m,l0,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
l= -2
e=Fn19981(m,l1,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c<0{d=l
goto b
}
if e<0{d=l
goto b
}
if c!=e{goto d
}
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+8)
f=0
if c==f{j=f
goto c
}
g=u
h=v
n=c
e:o=int32(*_u8(a,uint32(g)))
p=int32(*_u8(a,uint32(h)))
if o==p{goto f
}
j=o-p
c:d=j
b:w= *_i32(a,uint32(b)+12)
Fn18829(m,w,9121103,754)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
Fn18829(m,y,9121103,755)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+16
return d
}
a:return 0
d:d=c-e
goto b
f:i=1
q=n-i
if q!=0{g=g+i
h=h+i
n=q
goto e
}
j=f
goto c
}
func Fn16433(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,e,h,i,j,k,l,n,o,p,d int32
c=0
f=m.G0
b=f-816
m.G0=b
if l0==c{d=c
goto a
}
if 32<uint32(l2){d=c
goto a
}
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
e=l0
c:if e==0{d=c
goto a
}
*_i32(a,uint32(b)+592)=l2
h= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+8)=h
if l2!=0{goto d
}
e:i= *_i32(a,uint32(e)+2596)
j= *_i32(a,uint32(i)+604)
k= *_i32(a,uint32(j))
if base.B2i32(k==1)==0{d=c
goto a
}
l= *_i32(a,uint32(e)+2596)
n= *_i32(a,uint32(l)+24)
o=Fn18716(m,n,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
d=base.B2i32(o!=0)
a:m.G0=b+816
return d
b:e=0
goto c
d:base.MemoryCopy(m,b+596,l1,l2)
goto e
f:return 0
}
func Fn16454(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,b,k,f,g,l,n,o,p,q,r,s,t int32
var u,v,c,e,w int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
d= -1
b= *_i32(a,uint32(l0))
if b==0{c=d
goto a
}
k= *_i32(a,uint32(b))
if k!=0{c=d
goto a
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0)+12)
switch l{case 0:goto e
case 1:goto f
case 2:goto g
default:c=d
}
a:e=c
b:w=m.G0
m.G0=w+32
return e
d:base.Wasm_trap_unreachable()
for{}
g:t= *_i32(a,uint32(l0)+16)
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
c=u
goto a
f:q= *_i32(a,uint32(l0)+16)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,g,f,b+4100)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
e=r
goto b
e:n= *_i32(a,uint32(l0)+16)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,g,f,b+4100)
a=m.M
p=m.ExcPending
if p==0{e=o
goto b
}
c:return 0
}
func Fn16503(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,c,s,t,u,f,v,g,h,k,w,x,y,d,b,l int32
var n,z,A,B,C,o,i,j,p,D,E,F,e,q,G int32
r= *_i32(a,uint32(l0))
if r!=0{goto b
}
c=Fn19435(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto e
}
f: *_i32(a,uint32(l0))=c
if c!=0{goto b
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133944,6627,8542427)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,20,524303,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
q=f
g:Fn17622(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return-1
b:g=0
if l1==g{d=g
goto c
}
h= *_i32(a,uint32(l1))
if h==0{d=g
goto c
}
k=h-1
*_i32(a,uint32(l1))=k
w= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(w!=0)|base.B2i32(h<3)
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(x+k<<2))
d=y
c:if d==0{goto h
}
b=d
l=0
i: *_i32(a,uint32(b)+60)=0
*_i32(a,uint32(b)+56)=l2
n=l2-1
if uint32(n)<=2{goto j
}
k:A= *_i32(a,uint32(l0))
B=Fn19448(m,A,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{q=b
goto g
}
o=l+1
i=0
if l1==i{e=i
goto d
}
j= *_i32(a,uint32(l1))
if j==0{e=i
goto d
}
p=j-1
*_i32(a,uint32(l1))=p
D= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(D!=0)|base.B2i32(j<3)
E= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(E+p<<2))
e=F
d:if e!=0{b=e
l=o
goto i
}
return o
a:return 0
e: *_i32(a,uint32(c)+24)=10608
goto f
h:return 0
j:z=int32(*_u8(a,uint32(n)+uint32(_consts[129])))
*_i32(a,uint32(b)+52)=z
goto k
}
func Fn16621(m*base.Module,l0 int32)int32{a:=m.M
var b,g,h,i,d,j,k,l,c,n,e,o,p,f,q,r int32
var s,t int32
b=Fn18827(m,8,9134275,5000)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
f:return 0
a:return 0
e:h= *_i32(a,uint32(l0)+368)
if h!=0{goto b
}
i= *_i32(a,uint32(l0)+364)
if i==0{goto b
}
d=Fn18693(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto c
}
return b
d:q= *_i32(a,uint32(b))
Fn18459(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18470(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,b,9134275,5021)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
c:f=0
goto d
b:k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+672)
c=Fn18468(m,k,9324027,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto c
}
e=Fn18458(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=e
if e==0{f=c
goto d
}
Fn18470(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return b
}
func Fn16622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,c,f,l,d,n,o,g,p,q,h,r,s,t int32
var u,v,w,e int32
var i,x,y int64
j=m.G0
b=j-80
m.G0=b
k= *_i32(a,uint32(l0))
if k==0{goto a
}
c=b+32
f=9380371
l=Fn37997(m,f)
a=m.M
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
d=b+12
*_i32(a,uint32(d)+16)=0
i=0
*_i64(a,uint32(d)+8)=i
*_i64(a,uint32(d))=i
n= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=n
x= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=x
y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=y
o= *_i32(a,uint32(l0))
g=32
p=Fn18462(m,o,l1,g,b+g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto a
}
e=1
c:m.G0=b+80
return e
a:h=0
r= *_i32(a,uint32(l0)+4)
if r==h{e=h
goto c
}
s= *_i32(a,uint32(l0)+4)
t=Fn18477(m,9380371)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=Fn18689(m,s,l1,32,t)
a=m.M
w=m.ExcPending
if w==0{e=v
goto c
}
b:return 0
}
func Fn16879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,f,i,j,g,c,k,l,n,o,p,q,r,s,b,t int32
var u,e,v,h int32
var w int64
d=1926
f= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(f)+116)
j=int32(*_u8(a,uint32(i)+40))
if j&8!=0{b=d
goto b
}
g= *_i32(a,uint32(f))
if g<772{b=d
goto b
}
if g==65536{b=d
goto b
}
c=1934
k=Fn18870(m,l1,43,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=c
goto b
}
n=Fn18859(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=c
goto b
}
w=int64(*_i32(a,uint32(l0)+36))
p=Fn18870(m,l1,w,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{b=c
goto b
}
r=Fn18860(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{h=1
goto c
}
b=c
b:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123752,b,8564312)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=e
c:return h
a:return 0
}
func Fn16899(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,f,g,b,h,i,j,c,d,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{goto e
}
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=l4
Fn17931(m,20,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+128)
if i!=0{goto f
}
c: *_i32(a,uint32(l0)+128)=1
c= *_i32(a,uint32(l0)+2720)
if c==0{goto d
}
d= *_i32(a,uint32(c)+64)
if d==0{goto d
}
k= *_i32(a,uint32(l0)+2728)
m.T0[d].(func(*base.Module,int32,int32))(m,k,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d: *_i32(a,uint32(l0)+96)=1
if l1== -1{goto b
}
n= *_i32(a,uint32(l0)+2724)
if n==0{goto b
}
Fn16348(m,l0,2,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:j= *_i32(a,uint32(l0)+96)
if j==1{goto b
}
goto c
goto c
}
func Fn16918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,i,e,j,k,c,l,n,o,p,f,q,r,g int32
d=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=d
i= *_i32(a,uint32(l0)+2216)
e= *_i32(a,uint32(l0)+2220)
j=Fn18873(m,l1,i,e,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121391,4450,8697273)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=d
d:m.G0=b+16
return g
e:if c!=0{goto f
}
g:g=1
goto d
a:return 0
b:c=32-(e+2)&31
l=Fn18857(m,l1,c,b+12,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto e
}
goto c
f:r= *_i32(a,uint32(b)+12)
base.MemoryFill(m,r,int32(0),c)
goto g
}
func Fn16927(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,e,g,j,k,f,l,b,n,o,p,q,r,s,t int32
var u,v,d,w,x,h int32
c=0
i=m.G0
e=i-16
m.G0=e
g= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(g))
k= *_i32(a,uint32(g)+672)
f=Fn18003(m,j,9376541,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{goto c
}
b=Fn17984(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{d=c
goto b
}
o=Fn17990(m,b,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{d=c
goto b
}
q=Fn17992(m,b,l0+260,32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<=0{d=c
goto b
}
s=Fn17992(m,b,l0+228,32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{d=c
goto b
}
u=Fn17994(m,b,l1,e+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=base.B2i32(0<u)
b:Fn17985(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn16473(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=d
d:m.G0=e+16
return h
a:return 0
c:h=c
goto d
}
func Fn17000(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var p,a,h,c,i,d,e,j,k,q,r int32
var l,f,n,g,o int64
p=m.G0
a=p-16
m.G0=a
l=base.I64_extend_i32_s(l1)
if 0<=l1{h=8
f=l
for{c=h-1
*(*uint8)(unsafe.Add(b,uint32(c+(a+8))))=uint8(f)
n=int64(uint64(f)>>8)
if n!=0{h=c
f=n
continue
}
break
break
}
e=c
j=2
}else{i=8
g=0-l
for{d=i-1
*(*uint8)(unsafe.Add(b,uint32(d+(a+8))))=uint8(g)
o=int64(uint64(g)>>8)
if o!=0{i=d
g=o
continue
}
break
break
}
e=d
j=258
}
*(*int32)(unsafe.Add(b,uint32(l0)+4))=j
k=8
q=Fn17049(m,l0,a+k+e,k-e)
b=m.M
r=m.ExcPending
if r!=0{return 0
}
m.G0=a+16
return q
}
func Fn17029(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,e,h,i,j,f,k,l,n,c int32
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+12)=b+16
d= -1
if l1==0{c=d
goto a
}
e= *_i32(a,uint32(l1)+4)
if 30<uint32(e){c=d
goto a
}
if int32(1)<<(uint(e)%32)&706998271!=0{c=d
goto a
}
*_i64(a,uint32(b)+24)=0
h=int32(*_i8(a,uint32(e)+uint32(_consts[130])))
*_i32(a,uint32(b)+16)=0
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l1))
f=Fn17016(m,b+12,i,j,h|4096,8192)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if f<0{c=f
goto a
}
l= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0))=l
n= *_i32(a,uint32(b)+16)
c=n
a:m.G0=b+32
return c
b:return 0
}
func Fn17079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,h,b,i,j,g,k,d,e,l,n,o,p,f int32
c=0
h=m.G0
b=h-32
m.G0=b
*_u8(a,uint32(b)+8)=uint8(c)
*_i32(a,uint32(b)+4)=c
if l3==c{goto c
}
if l0!=0{goto d
}
d=b+4
e:e=0
l=Fn17078(m,d,l1,l2,l3,-1,e,e,b+8,e,l4,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{goto f
}
p= *_i32(a,uint32(d))
f=p
b:m.G0=b+32
return f
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9133343,140,8709878)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g=0
Fn17930(m,13,786690,g,g)
a=m.M
k=m.ExcPending
if k==0{f=c
goto b
}
a:return 0
d:d=l0
goto e
f:Fn17098(m,d,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
goto b
}
func Fn17327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,b,e,k,l,n,o,c,h,p,i,q,j,r,f int32
d=0
if l1<d{f=d
goto a
}
g= *_i32(a,uint32(l0)+4)
b=int32(uint32(l1)>>5)
if g<=b{goto c
}
d:i=1
q= *_i32(a,uint32(l0))
j=q+b<<2
r= *_i32(a,uint32(j))
*_i32(a,uint32(j))=int32(int64(r)|int64(i<<(uint(l1)%32)))
f=i
a:return f
c:e=b+1
k= *_i32(a,uint32(l0)+8)
if k<=b{goto e
}
c=g
f:if b<c{goto b
}
h=(e-c)<<2
if h==0{goto b
}
p= *_i32(a,uint32(l0))
base.MemoryFill(m,p+c<<2,int32(0),h)
b: *_i32(a,uint32(l0)+4)=e
goto d
e:l=Fn17310(m,l0,e)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
if l==0{f=d
goto a
}
o= *_i32(a,uint32(l0)+4)
c=o
goto f
g:return 0
}
func Fn17364(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,j,b,c,k,l,n,e,o,f,g,p,q,r,s,t int32
var h,u,v,i int32
d=0
j=m.G0
b=j-16
m.G0=b
if l3!=0{f=l3
g=d
goto b
}
c=Fn17281(m,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{f=c
g=c
goto b
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9132896,525,8902000)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,3,524291,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=d
d:m.G0=b+16
return i
b:p=Fn17363(m,l0,l1,l2,f,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
if r!=0{goto e
}
c:Fn17285(m,g)
a=m.M
v=m.ExcPending
if v==0{i=p
goto d
}
a:return 0
e:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9132896,532,8902000)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,3,108,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn17460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,e,b,j,k,g,l,f,n,o,p,q,r,s,h int32
var t,d int32
_=q
c=0
i=m.G0
e=i-16
m.G0=e
if l3==c{goto c
}
b= *_i32(a,uint32(l3))
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(b)+4)
g=Fn17086(m,j,0,k)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if g<0{d=c
goto a
}
f=Fn18826(m,g,9130604,143)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(e)+12)=f
if f==0{d=c
goto a
}
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(l1))=f
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(b)+4)
q=Fn17086(m,o,e+12,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(s))
if h==0{d=c
goto a
}
t= *_i32(a,uint32(l1))
*_i32(a,uint32(l2))=h-t
d=1
a:m.G0=e+16
return d
c:d=c
goto a
b:return 0
}
func Fn17538(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,g,h,i,j,k,l,n,c,d,o,p,f,q,r int32
var s,t int32
e=524301
b=Fn17099(m,24142300)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{c=e
d=752
goto b
}
h= *_i32(a,uint32(l1)+28)
i=Fn19984(m,b,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto c
}
k= *_i32(a,uint32(b)+4)
l=Fn17048(m,k,l1+4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
c=e
d=760
b:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133598,d,8603158)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,46,c,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17094(m,b,24142300)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
d:s= *_i32(a,uint32(l0))
Fn17094(m,s,24142300)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0))=b
return 1
}
a:return 0
c:c=524299
d=756
goto b
}
func Fn17548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,h,e,i,j,k,f,g,l,n,o,b int32
c=0
d=Fn19807(m,l3,l0,-1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d<0{goto d
}
e=Fn19808(m,l3,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e==0{goto d
}
if e==0{goto f
}
j= *_i32(a,uint32(e)+4)
k=Fn19452(m,j)
a=m.M
f=k
g:if l1&l2==0{goto h
}
if l1&32==0{goto e
}
g=Fn19807(m,l3,l0,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g<0{goto e
}
n=Fn19808(m,l3,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{b=c
goto c
}
e:if int32(uint32(l1)>>6)&base.B2i32(f!=1)!=0{goto i
}
if f!=0{goto b
}
b=c
c:return b
b:b=1
goto c
d:if l1&l2==0{goto b
}
if l1&16==0{goto b
}
if l4!=0{b=c
goto c
}
goto b
a:return 0
f:f=0
goto g
h:return 0
i:return 0
}
func Fn17566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,f,g,h,d,i,j,k,b,l,n,o,p,q,r,e int32
var s,c,t int32
_=l
a=Fn17527(m,l0,0)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
j=Fn17464(m,l1,a,l2)
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto d
}
b=0
l=Fn17205(m,a,11,b,b)
n=m.ExcPending
if n!=0{goto a
}
o=Fn17528(m,l0,a,l1)
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto e
}
Fn17928(m)
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131675,958,8803288)
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,46,103,e,e)
s=m.ExcPending
if s!=0{goto a
}
c=b
b:Fn17223(m,a)
t=m.ExcPending
if t==0{return c
}
a:return 0
c:Fn17928(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9131675,947,8803288)
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,46,104,d,d)
i=m.ExcPending
if i!=0{goto a
}
return 0
d:c=0
goto b
e:c=1
goto b
}
func Fn17574(m*base.Module,l0 int32){a:=m.M
var j,b,k,e,f,g,d,l,n,o,c,p,q,r,s,t int32
var h,i,u,v,w,x int32
j= *_i32(a,uint32(l0)+4)
if j==0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+8)
if b==0{goto e
}
k= *_i32(a,uint32(b))
e=k
f:if 0<e{goto g
}
h:Fn19439(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
Fn18829(m,v,9128498,181)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18829(m,l0,9128498,182)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
e:e= -1
goto f
g:f=e+1
i:g=f-2
d=0
if b==d{c=d
goto b
}
if g<0{c=d
goto b
}
l= *_i32(a,uint32(b))
if l<=g{c=d
goto b
}
n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(n+g<<2))
c=o
b:p= *_i32(a,uint32(c)+8)
Fn18829(m,p,9128498,176)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+4)
Fn18829(m,r,9128498,177)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,c,9128498,178)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=1
i=f-h
if uint32(h)<uint32(i){f=i
goto i
}
goto h
a:return
}
func Fn17583(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,a,g,h,i,j,k,o,l,p,q,c,n,d int32
e=int32(*(*int8)(unsafe.Add(b,uint32(l1))))
if e<0{d=l1
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=l1
g=e
d:h=f+g&255<<1
i=int32(*(*uint16)(unsafe.Add(b,uint32(h))))
if i&32!=0{goto e
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(h))))
if p&775==0{goto f
}
b:c=a+1
c:n=int32(*(*int8)(unsafe.Add(b,uint32(c))))
if 0<=n{a=c
g=n
goto d
}
d=c
a:return d
e:j=int32(*(*int8)(unsafe.Add(b,uint32(a)+1)))
if j<0{c=a+2
goto c
}
k=1
o=int32(*(*uint16)(unsafe.Add(b,uint32(f+j<<(uint(k)%32)))))
if o&8!=0{goto g
}
l=a+2
h:c=l
goto c
g:l=a+k
goto h
f:q= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if q==0{d=a
goto a
}
if i&4096==0{d=a
goto a
}
goto b
goto b
}
func Fn17628(m*base.Module)int32{a:=m.M
var b,f,c,g,h,i,d,j,k,e,l,n,o int32
b=Fn18827(m,40,9133838,17)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:c=Fn19435(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(b)+4)=c
if c==0{goto f
}
*_i32(a,uint32(b)+8)=1
*_i32(a,uint32(b))=27910612
e= *(*int32)(unsafe.Add(a,_consts[131]))
if e==0{goto g
}
l=m.T0[e].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto h
}
Fn17629(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d: *_i32(a,uint32(c)+24)=11134
goto e
f:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133838,23,9000734)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,37,524303,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9133838,24)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
g:return b
h:return b
}
func Fn17632(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var h,o,p,i,q,d,r,s,t,j,u,k,l,c,v,e int32
var a,w,f,n,g,x int32
h=0
if l0==h{goto f
}
if l2!=0{k=l2
l=h
goto c
}
d=Fn17281(m,0)
b=m.M
r=m.ExcPending
if r!=0{goto b
}
if d!=0{k=d
l=d
goto c
}
Fn17928(m)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9128174,33,8873731)
b=m.M
t=m.ExcPending
if t!=0{goto b
}
j=0
Fn17930(m,16,524291,j,j)
b=m.M
u=m.ExcPending
if u!=0{goto b
}
return 0
f:Fn17928(m)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
Fn17929(m,9128174,26,8873731)
b=m.M
p=m.ExcPending
if p!=0{goto b
}
i=0
Fn17930(m,16,786690,i,i)
b=m.M
q=m.ExcPending
if q==0{return 0
}
b:return 0
c:c=Fn17637(m,l0,k)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
if l1==0{g=c
goto d
}
if c<=0{g=c
goto d
}
e=0
switch c-713{case 0:goto g
case 1,4,5,6,7,9,11,12,15:f=e
goto e
case 2:goto h
case 3:goto i
case 8:goto j
case 10:a=24172224
goto a
case 13:goto k
case 14:goto l
case 16:goto m
case 17:goto n
case 18:goto o
case 19:goto p
case 20:goto q
case 21:goto r
default:}
switch c-409{case 0:goto s
default:f=e
case 6:goto t
}
e:if f!=0{goto u
}
n=e
v:g=n
d:Fn17285(m,l)
b=m.M
x=m.ExcPending
if x!=0{goto b
}
return g
a:w= *(*int32)(unsafe.Add(b,uint32(a)))
f=w
goto e
i:a=24172336
goto a
h:a=24172328
goto a
t:a=24172320
goto a
g:a=24172312
goto a
s:a=24172304
goto a
q:a=24172296
goto a
o:a=24172288
goto a
m:a=24172280
goto a
k:a=24172272
goto a
j:a=24172264
goto a
r:a=24172256
goto a
p:a=24172248
goto a
n:a=24172240
goto a
l:a=24172232
goto a
u:n=c
goto v
}
func Fn17672(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,g,h,d,i,j,k,l,e,n,o,p,q,r,s,t int32
var u,v,f,b int32
if l3!=0{goto c
}
c=0
d:if c==0{goto e
}
j= *_i32(a,uint32(l1)+8)
k=Fn17312(m,j,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto f
}
e=0
n= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(n)+12)=0
o= *_i32(a,uint32(l1)+12)
p=Fn17312(m,o,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{b=e
goto b
}
r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(r)+12)=0
s= *_i32(a,uint32(l1)+16)
t=Fn17312(m,s,24142280)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{b=e
goto b
}
v= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(v)+12)=0
f=1
*_i32(a,uint32(l1)+20)=f
b=f
b:return b
c:c=l2
goto d
e:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9127586,294,8585994)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,16,786690,d,d)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
f:return 0
}
func Fn17739(m*base.Module,l0 int32)int32{a:=m.M
var d,g,h,i,j,k,f,l,n,b,o,p,q,r,s,t int32
var u,v,c,w,e,x int32
d=0
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
if l0==0{goto f
}
n= *_i32(a,uint32(l0)+44)
b=Fn17281(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto g
}
p=Fn17736(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=d
goto b
}
r= *_i32(a,uint32(l0)+16)
if r!=0{goto h
}
c:c=1
b:Fn17285(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=c
d:x=m.G0
m.G0=x+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118823,596,8413442)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,16,786690,f,f)
a=m.M
l=m.ExcPending
if l==0{e=0
goto d
}
a:return 0
g:e=0
goto d
h:s=Fn17737(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{c=d
goto b
}
u=Fn17738(m,l0,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{c=d
goto b
}
goto c
goto c
}
func Fn17742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,b,n,o,p,q,r,s int32
var d,t int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
c= *_i32(a,uint32(h)+20)
if c==0{goto b
}
i=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto b
}
d=0
e:t=m.G0
m.G0=t+32
return d
d:base.Wasm_trap_unreachable()
for{}
b:k= *_i32(a,uint32(l0)+8)
Fn17755(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn17761(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b==0{goto c
}
o= *_i32(a,uint32(b)+16)
if o!=1172{goto c
}
p= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=p|4
q= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=q+1
c:r= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=r+1
s= *_i32(a,uint32(l0)+8)
d=base.B2i32(s!=0)
goto e
a:return 0
}
func Fn17773(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,d,j,k,e,l,n,o,p,f,q,r,s int32
var b,t int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+60)
if d==0{goto d
}
n= *_i32(a,uint32(l1))
if n!=c{goto e
}
r=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
b:t=m.G0
m.G0=t+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9134136,843,8397038)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
l=m.ExcPending
if l==0{b=0
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9134136,847,8397038)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,16,101,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
goto b
}
func Fn17780(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,h,i,d,j,k,e,f,l,n,g,o,p,q int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+92)
if c==0{goto d
}
k= *_i32(a,uint32(l1))
if k==b{goto e
}
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134136,1002,8469859)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,16,101,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9134136,998,8469859)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,16,786689,d,d)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
b:p=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
e:e= *_i32(a,uint32(l0)+16)
if e==0{goto b
}
f= *_i32(a,uint32(l1)+4)
if f==0{goto b
}
if e==f{goto b
}
goto c
goto c
}
func Fn17786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,c,l,n,o int32
if l0==0{goto c
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+4)
if e!=407{goto a
}
f= *_i32(a,uint32(l0)+44)
if f==0{goto a
}
g= *_i32(a,uint32(l0)+48)
if g==0{goto a
}
h= *_i32(a,uint32(l0)+52)
if h==0{goto a
}
b= *_i32(a,uint32(l0)+56)
if b==0{goto a
}
i= *_i32(a,uint32(l0)+60)
if i==0{goto d
}
a:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
Fn17929(m,9134136,1403,8573608)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
c=0
Fn17930(m,16,786689,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
return 0
c:return 0
d:if l1!=0{goto e
}
f:if l2!=0{goto g
}
h:if l3!=0{goto i
}
j:return 1
b:return 0
e: *_i32(a,uint32(l1))=b
goto f
g:n= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l2))=n
goto h
i:o= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l3))=o
goto j
}
func Fn18044(m*base.Module,l0 int32)int32{a:=m.M
var f,d,b,i,g,j,e,k,l,n,o,h int32
var c int64
f=0
d=m.G0
b=d+ -64
m.G0=b
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=f
i= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=i&-257|256
g= *_i32(a,uint32(l0))
if g==f{goto a
}
j= *_i32(a,uint32(g)+36)
if j!=0{goto a
}
h=1
b:m.G0=b- -64
return h
a:e=d+ -48
*_i64(a,uint32(e)+12)= -4294967292
*_i32(a,uint32(e)+8)=d+ -52
*_i32(a,uint32(e)+4)=2
*_i32(a,uint32(e))=8859218
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+144)
n=Fn18394(m,k,l,d+-48)
a=m.M
o=m.ExcPending
if o==0{h=base.B2i32(n!=0)
goto b
}
return 0
}
func Fn18342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,c,h,i,j int32
b=Fn18827(m,84,9118763,23)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b))=l0
e=int32(*_u8(a,uint32(b)+8))
f=e&254|l2&1
*_u8(a,uint32(b)+8)=uint8(f)
if uint32(l1)<=3{goto c
}
d: *_i32(a,uint32(b)+80)=1
*_i32(a,uint32(b)+76)=l1
if l3==0{goto e
}
c=Fn18840(m,l3,9118763,50)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{goto f
}
Fn18829(m,0,9118763,57)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,b,9118763,60)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
b:return 0
c:g=int32(*_u8(a,uint32(l1)+uint32(_consts[132])))
*_i32(a,uint32(b)+72)=g
goto d
e:return b
f:return b
}
func Fn18417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,c,k,l,n,e,o,f,p,q,r,g,s,h,t int32
var u,v,i,d int32
b= *_i32(a,uint32(l1)+4)
if b!=0{f=b
goto b
}
j= *_i32(a,uint32(l1))
c=Fn18438(m,j,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+4)=c
if c!=0{f=c
goto b
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133552,37,8467962)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,6,524294,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
b:p= *_i32(a,uint32(l0))
if p==0{goto d
}
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l1)+8)
g=Fn18444(m,q,f,r,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=base.B2i32(g!=0)
if b!=0{d=h
goto c
}
if g!=0{d=h
goto c
}
t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l1)+4)
Fn18439(m,t,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
*_i32(a,uint32(l1)+4)=i
d=i
c:return d
a:return 0
d:return 1
}
func Fn18475(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,d,o,e,p,f,q,r,s,g,t,u,v int32
var w,x,h,y,i,z,A,B,j,c int32
_,_=r,w
k=m.G0
b=k-16
m.G0=b
l=Fn18804(m,4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=0
goto b
}
d=Fn19043(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=d
if d!=0{c=d
goto b
}
e=Fn18764(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=Fn18763(m,e,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto c
}
i=f
d:z=Fn18762(m,e,i,11525,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
if z!=0{goto e
}
j=0
f:c=j
b:m.G0=b+16
return c
a:return 0
c:r=Fn17932(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
t=Fn18049(m,l0,l1,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18028(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17933(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=Fn18763(m,e,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h==0{c=g
goto b
}
i=h
goto d
e:j=B
goto f
}
func Fn18478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,d,o,e,p,f,q,r,s,g,t,u,v int32
var w,x,h,y,i,z,A,B,j,c int32
_,_=r,w
k=m.G0
b=k-16
m.G0=b
l=Fn18804(m,8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=0
goto b
}
d=Fn19043(m,l1,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=d
if d!=0{c=d
goto b
}
e=Fn18764(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=Fn18763(m,e,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto c
}
i=f
d:z=Fn18762(m,e,i,11526,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
if z!=0{goto e
}
j=0
f:c=j
b:m.G0=b+16
return c
a:return 0
c:r=Fn17932(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
t=Fn18003(m,l0,l1,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17981(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17933(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=Fn18763(m,e,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h==0{c=g
goto b
}
i=h
goto d
e:j=B
goto f
}
func Fn18504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,z,A,B,c,b,e,k,l,n,C,o,p,q,r,s int32
var f,t,u,v,w,D,x,g,h,E,F,d,G,H,y,I int32
var J,K,L,i int32
j=Fn18496(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j<=0{i=j
goto b
}
A= *_i32(a,uint32(l2)+4)
if A!=2{i=0
goto b
}
if l0==4{goto e
}
f:K=Fn18495(m,l0,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=K
b:return i
a:return 0
e:B= *_i32(a,uint32(l2)+24)
c=B
c:b=c+1
e=int32(*_i8(a,uint32(c)))
k=e&255
if k==32{c=b
goto c
}
if 4294967290<uint32(e-14){c=b
goto c
}
l=1
switch k-43{case 0:n=l
goto d
default:case 2:goto g
}
o=b-1
p=e
q=l
h:r=0
s=p-48
if uint32(s)<=9{goto i
}
g=r
j:if q!=0{goto k
}
h=g
l:if uint32(h)<=3{goto m
}
d=0
n: *_i32(a,uint32(l2)+24)=d
if d==0{goto o
}
J=Fn37997(m,d)
a=m.M
*_i32(a,uint32(l2)+20)=J
goto f
d:C=int32(*_i8(a,uint32(b)))
o=b
p=C
q=n
goto h
g:n=0
goto d
i:f=o+1
t=s
u=r
p:v=10
w=u*v-t
D=int32(*_i8(a,uint32(f)))
x=D-48
if uint32(x)<uint32(v){f=f+1
t=x
u=w
goto p
}
g=w
goto j
k:h=0-g
goto l
m:E= *_i32(a,uint32(h<<2)+uint32(_consts[133]))
F= *_i32(a,uint32(E))
d=F
goto n
o:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9131175,1081,8916045)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
y=0
Fn17930(m,6,222,y,y)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
}
func Fn18539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 2<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+52)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 3<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+56)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 4<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+60)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 5<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+64)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18543(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 6<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+68)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18544(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 7<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+72)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18545(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 8<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+76)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18548(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 2<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+4)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18549(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 3<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+8)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18550(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 4<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+12)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18551(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 5<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+16)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18552(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 6<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+20)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 7<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+24)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18554(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,z,A,B,C,D,d,E,F,j,k,l,e int32
var n,G,o,f,g,h,H,p,I,J,q,r,s,t,u,i int32
var v,K,L,N,O,c int32
w=m.G0
b=w-96
m.G0=b
x= *_i32(a,uint32(l2)+24)
y=Fn18585(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=6{goto c
}
d:D= *_i32(a,uint32(l2)+24)
d=Fn18491(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+72)
j=Fn19452(m,F)
a=m.M
k=0
if k<j{goto e
}
l=k
f:if 8<=uint32(l){goto g
}
h:c=0
b:m.G0=b+96
return c
a:return 0
c:A= *_i32(a,uint32(l2)+24)
B=Fn18585(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=912{c=0
goto b
}
goto d
i:i=0
v= *_i32(a,uint32(b)+28)
if v==i{c=i
goto b
}
K= *_i32(a,uint32(l2)+32)
L= *_i32(a,uint32(K)+4)
if L!=2{c=i
goto b
}
*_i32(a,uint32(l2)+24)=v
N=Fn18495(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
e:l=j
goto f
g:e=b+48
n=0
G= *_i32(a,uint32(d)+72)
o=Fn19452(m,G)
a=m.M
if o<=n{goto j
}
if e|b!=0{goto k
}
t=1
l:u=t
m:if u!=0{goto i
}
goto h
j:u=0
goto m
k:f=n
g=e
h=b
n:H= *_i32(a,uint32(d)+72)
p=Fn19453(m,H,f)
a=m.M
if e!=0{goto o
}
p:if b!=0{goto q
}
r:q=4
r=1
s=f+r
if o!=s{f=s
g=g+q
h=h+q
goto n
}
t=r
goto l
o:I= *_i32(a,uint32(p)+4)
*_i32(a,uint32(g))=I
goto p
q:J= *_i32(a,uint32(p)+8)
*_i32(a,uint32(h))=J
goto r
}
func Fn18566(m*base.Module)int32{a:=m.M
var b,f,c,g,h,i,d,j,k,e,l,n,o,p int32
b=Fn18827(m,84,9133819,1437)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+20)=1
*_i64(a,uint32(b))=0
c=Fn19029(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+24)=c
if c!=0{goto c
}
d=1450
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133819,d,8436509)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,6,524303,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+24)
Fn19031(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,b,9133819,1466)
a=m.M
p=m.ExcPending
if p==0{return 0
}
a:return 0
b:return 0
c: *_i32(a,uint32(b)+32)=1
h=Fn18786(m,17,b,b+40)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{d=1457
goto d
}
return b
}
func Fn18619(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,h,c,i,j,k,e,l,n,o,p,q,r,d int32
f=m.G0
b=f-16
m.G0=b
if l0==0{goto d
}
j= *_i32(a,uint32(l0))
if j==0{goto b
}
k= *_i32(a,uint32(l0)+48)
if k!=0{goto b
}
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=14762
e=0
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l)+148)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b+8,11590,e,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
c:m.G0=b+16
return d
d:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9126013,386,8466025)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,6,786690,c,c)
a=m.M
i=m.ExcPending
if i==0{d=c
goto c
}
a:return 0
b:q=Fn18420(m,l0,l1,14762,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
goto c
}
func Fn18912(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,p,b,q,r,c,k,d,l,e,s,n,o,f,g,t int32
var u,h,v,w,x,i int32
j=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
q=Fn18913(m,l0,l1,b+12,j,4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{i=j
goto b
}
c= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(b)+12)
if uint32(k)<=uint32(c){goto d
}
g=c
e:if uint32(k)<=uint32(g){goto f
}
w= *_i32(a,uint32(l1))
x=0
*_u8(a,uint32(w+g))=uint8(x)
i=1
b:m.G0=b+16
return i
a:return 0
d:d= *_i32(a,uint32(l0)+8)
if c==0{f=d
goto c
}
l=c
e=d
g:s=int32(*_u8(a,uint32(e)))
if s==0{f=e
goto c
}
n=1
o=l-n
if o!=0{l=o
e=e+n
goto g
}
f=d+c
c:g=f-d
goto e
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123201,1403,8847527)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,15,128,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=h
goto b
}
func Fn18951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,c,d,k,l,g,e,n,o,b,p,q,r,s int32
var t,u,v,w,x,f,y int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
c=l1
d=0
d:k= *_i32(a,uint32(c))
switch k{case 0:goto e
default:g=d
case 4:goto f
}
g:c=c+8
d=g
goto d
c:base.Wasm_trap_unreachable()
for{}
h:y=m.G0
m.G0=y+32
return f
e:e=0
if d==e{f=e
goto b
}
n=m.T0[d].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=Fn18739(m,n,18)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{f=e
goto b
}
q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(b)+28)
s=m.T0[r].(func(*base.Module,int32)int32)(m,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l3))=s
u= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(b)+32)
w=m.T0[v].(func(*base.Module,int32)int32)(m,u)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l2))=w
f=1
b:goto h
f:l= *_i32(a,uint32(c+4))
g=l
goto g
a:return 0
}
func Fn19127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,h,i,b,c,j,k,l,n,d,o,p,q,e,r,s int32
var t,f int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
c=0
*_i32(a,uint32(b)+8)=c
j=Fn19115(m,b+8,b+4,c,l1,l2,l4,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
f=0
e:m.G0=b+16
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+12)=l
n= *_i32(a,uint32(b)+4)
d=m.T0[l0].(func(*base.Module,int32,int32,int32)int32)(m,l3,b+12,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto f
}
b:s= *_i32(a,uint32(b)+8)
Fn18829(m,s,9128695,34)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=d
goto e
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9128695,33,8700899)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,9,524301,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn19274(m*base.Module)int32{a:=m.M
var c,i,j,k,d,l,e,n,o,f,g,h,b int32
c=0
i=Fn19032(m,28164220,11857)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
if i==0{b=c
}else{k= *(*int32)(unsafe.Add(a,_consts[134]))
if k==0{b=c
}else{d= *(*int32)(unsafe.Add(a,_consts[135]))
if d==0{b=c
}else{l= *_i32(a,uint32(d))
if base.B2i32(l==1)==0{b=c
}else{e= *(*int32)(unsafe.Add(a,_consts[136]))
if e!=0{b=e
}else{n= *(*int32)(unsafe.Add(a,_consts[135]))
o= *_i32(a,uint32(n))
if base.B2i32(o==1)==0{b=0
}else{f= *(*int32)(unsafe.Add(a,_consts[136]))
if f==0{g=27910808
*(*int32)(unsafe.Add(a,_consts[136]))=g
h=g
}else{h=f
}
b=h
}
}
}
}
}
}
return b
}
func Fn19421(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,o,p,q,r,s,b int32
var t,d int32
c=0
if l0==c{d=c
goto c
}
e=Fn18072(m,l0,9420218)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{b=24343680
goto b
}
g=Fn18072(m,l0,9394632)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{b=24343688
goto b
}
i=Fn18072(m,l0,9380767)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{b=24343696
goto b
}
k=Fn18072(m,l0,9392597)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{b=24343704
goto b
}
n=Fn18072(m,l0,9409957)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{b=24343712
goto b
}
p=Fn18072(m,l0,9394448)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=24343720
goto b
}
r=Fn18072(m,l0,9380461)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{d=c
goto c
}
b=24343728
b:t= *_i32(a,uint32(b))
d=t
c:return d
a:return 0
}
func Fn19602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,j,d,k,l,h,b,n,g,o,p,i,c int32
e=0
f=Fn19601(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if f==0{c=e
goto a
}
d= *_i32(a,uint32(f)+4)
if d==0{c=e
goto a
}
k= *_i32(a,uint32(d))
switch k{case 0:goto f
case 1:goto g
default:}
c:b=Fn19435(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if b!=0{goto h
}
i:if b==0{c=0
goto a
}
switch l1-1{case 0:g=12036
goto d
case 1:goto j
default:}
k:i= *_i32(a,uint32(f)+4)
*_i32(a,uint32(i)+4)=b
*_i32(a,uint32(i))=1
c=b
a:return c
b:return 0
g:h= *_i32(a,uint32(d)+4)
if h!=0{c=h
goto a
}
goto c
f:l= *_i32(a,uint32(d)+4)
if l==0{goto c
}
c=e
goto a
h: *_i32(a,uint32(b)+24)=12035
goto i
d:o= *_i32(a,uint32(b)+16)
if o==g{goto e
}
p= *_i32(a,uint32(b))
if p<2{goto e
}
*_i32(a,uint32(b)+8)=0
e: *_i32(a,uint32(b)+16)=g
goto k
j:g=12037
goto d
}
func Fn19779(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var e,f,b,g,a,h,i,j,c,k,l,n,o,p,q,d int32
var r,s int32
if l2==0{goto b
}
a=Fn17054(m,12)
h=m.ExcPending
if h!=0{goto a
}
if a==0{goto c
}
l=Fn37997(m,l2)
n=Fn17049(m,a,l2,l)
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
Fn17928(m)
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9134697,59,9280771)
q=m.ExcPending
if q!=0{goto a
}
d=0
Fn17930(m,34,524301,d,d)
r=m.ExcPending
if r!=0{goto a
}
Fn17052(m,a)
s=m.ExcPending
if s!=0{goto a
}
return 0
b:Fn17928(m)
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134697,51,9280771)
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,34,107,b,b)
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn17928(m)
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134697,55,9280771)
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,34,524301,c,c)
k=m.ExcPending
if k!=0{goto a
}
return 0
d:return a
}
func Fn19796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{l:=m.M
var a,b,n,o,p,d,e,f,c,g,h,i,q,r,s,j int32
var t,k,u int32
if l4&32768==0{goto b
}
if uint32(l1)<=uint32(l3){d=l0
e=l1
goto a
}
a=l0
b=l1
e:n=int32(*(*uint8)(unsafe.Add(l,uint32(a))))
if n==0{d=a
e=b
goto a
}
if base.B2i32(l4&16!=0)&base.B2i32(n==46)!=0{d=a
e=b
goto a
}
o=1
p=b-o
if uint32(l3)<uint32(p){a=a+o
b=p
goto e
}
f=l0+(l1-l3)
c=l3
c:g=0
if c==g{k=g
goto d
}
h=f
i=l2
q=c
f:r=int32(*(*uint8)(unsafe.Add(l,uint32(h))))
s=int32(*(*uint8)(unsafe.Add(l,uint32(i))))
if r==s{goto g
}
k=r-s
d:u=base.B2i32(k==0)
h:return u
b:if l1!=l3{u=0
goto h
}
f=l0
c=l1
goto c
a:if l3!=e{goto b
}
f=d
c=l3
goto c
g:j=1
t=q-j
if t!=0{h=h+j
i=i+j
q=t
goto f
}
k=g
goto d
}
func Fn19827(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,t,b,u,i,j,d,e,v,w,x,c,k,y,l,h int32
var z,n,o,p,q,A,B,C,D,r,E,s,f int32
var F,G int64
g=0
t=m.G0
b=t-224
m.G0=b
if l0==g{f=g
goto a
}
*_i32(a,uint32(b)+28)=l1
F= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+12)=F
G= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+4)=G
if l0==0{goto d
}
u= *_i32(a,uint32(l0))
i=u
e:if i<=0{f=g
goto a
}
j=b+4
d=0
f:e=0
if l0==e{c=e
goto b
}
if d<0{c=e
goto b
}
v= *_i32(a,uint32(l0))
if v<=d{c=e
goto b
}
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(w+d<<2))
c=x
b:if c==0{goto c
}
k=c+4
y= *_i32(a,uint32(k)+4)
l=256
h=y&l
z= *_i32(a,uint32(j)+4)
if h!=z&l{goto g
}
o=Fn17056(m,k,j)
a=m.M
if h!=0{goto h
}
p=o
i:q=p
j:if q!=0{goto c
}
A= *_i32(a,uint32(c)+28)
B= *_i32(a,uint32(b)+28)
C=Fn19817(m,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto k
}
if C==0{f=c
goto a
}
c:r=d+1
if l0==0{goto l
}
E= *_i32(a,uint32(l0))
s=E
m:if r<s{d=r
goto f
}
f=0
a:m.G0=b+224
return f
d:i= -1
goto e
g:if h!=0{goto n
}
n=1
o:q=n
goto j
n:n= -1
goto o
h:p=0-o
goto i
k:return 0
l:s= -1
goto m
}
func Fn19856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,d,i,e,j,k,l,f,n,o,g,p,q,r,c int32
h=m.G0
b=h-32
m.G0=b
d= *_i32(a,uint32(l1)+12)
if d!=0{goto c
}
d:e=0
j=Fn19981(m,l1,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{c=e
goto b
}
l= *_i32(a,uint32(l1)+12)
f=l
e: *_i32(a,uint32(b)+20)=f
*_i64(a,uint32(b)+8)=34359738376
*_i32(a,uint32(b)+16)=b+20
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+24)=n
o= *_i32(a,uint32(l0)+4)
g=Fn18760(m,o,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+28)=g
if g==0{goto f
}
q= *_i32(a,uint32(b+28))
r= *_i32(a,uint32(q))
c=r
b:m.G0=b+32
return c
c:i= *_i32(a,uint32(l1)+4)
if i==0{f=d
goto e
}
goto d
a:return 0
f:c=0
goto b
}
func Fn19920(m*base.Module,l0 int32){a:=m.M
var b,d,e,c,f,g,h,i,j,k,l,n,o,p int32
_=d
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+72)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+20)
if c!=0{goto g
}
h:h= *_i32(a,uint32(l0)+88)
Fn19894(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
j= *_i32(a,uint32(l0)+84)
Fn19522(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
Fn18789(m,5,l0,l0+128)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
n= *_i32(a,uint32(l0)+152)
Fn18829(m,n,9118514,2944)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,l0,9118514,2945)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto d
e:d=m.T0[b].(func(*base.Module,int32)int32)(m,l0)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+72)=0
goto f
}
a:return
g:f= *_i32(a,uint32(l0)+124)
if f==0{goto i
}
b: *_i32(a,uint32(l0)+20)=0
goto h
i:Fn19936(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn20412(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,g,h,i,j,b,k,l int32
var d int64
c=0
e= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+192)=e
f= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+196)=f
g= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+200)=g
h= *_i32(a,uint32(l1)+28)
d=0
*_i64(a,uint32(l0))=d
*_i32(a,uint32(l0)+204)=h
*_i64(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+16)=c
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+20)=i&268435455
j= *_i32(a,uint32(l1)+4)
b=268435452
*_i32(a,uint32(l0)+24)=j&b
k= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+28)=k&b
l= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+224)=c
*_i32(a,uint32(l0)+32)=l&b
return
}
func Fn20713(m*base.Module,l0 int32)int32{a:=m.M
var b int64
*_i64(a,uint32(l0)+56)=5167115440072839076
*_i64(a,uint32(l0)+48)= -2662702644619276377
*_i64(a,uint32(l0)+40)= -8163818279084223215
*_i64(a,uint32(l0)+32)=7436329637833083697
*_i64(a,uint32(l0)+24)=1526699215303891257
*_i64(a,uint32(l0)+16)= -7973340178411365097
*_i64(a,uint32(l0)+8)=7105036623409894663
*_i64(a,uint32(l0))= -3766243637369397544
b=0
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+208)=206158430208
return 1
}
func Fn20714(m*base.Module,l0 int32)int32{a:=m.M
var b int64
*_i64(a,uint32(l0)+56)=6620516959819538809
*_i64(a,uint32(l0)+48)=2270897969802886507
*_i64(a,uint32(l0)+40)= -7276294671716946913
*_i64(a,uint32(l0)+32)=5840696475078001361
*_i64(a,uint32(l0)+24)= -6534734903238641935
*_i64(a,uint32(l0)+16)=4354685564936845355
*_i64(a,uint32(l0)+8)= -4942790177534073029
*_i64(a,uint32(l0))=7640891576956012808
b=0
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+208)=274877906944
return 1
}
func Fn20769(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
*_i64(a,uint32(l0)+56)=1230299281376055969
*_i64(a,uint32(l0)+48)=4583966954114332360
*_i64(a,uint32(l0)+40)=8638871050018654530
*_i64(a,uint32(l0)+32)=1111592415079452072
*_i64(a,uint32(l0)+24)=7466358040605728719
*_i64(a,uint32(l0)+16)=2160240930085379202
*_i64(a,uint32(l0)+8)=8350123849800275158
*_i64(a,uint32(l0))= -8341449602262348382
b=0
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+208)=120259084288
return 1
}
func Fn20775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
*_i64(a,uint32(l0)+56)=1060366662362279074
*_i64(a,uint32(l0)+48)=3098927326965381290
*_i64(a,uint32(l0)+40)= -4729309413028513390
*_i64(a,uint32(l0)+32)= -7626776825740460061
*_i64(a,uint32(l0)+24)= -7622211418569250115
*_i64(a,uint32(l0)+16)=2563595384472711505
*_i64(a,uint32(l0)+8)= -6965556091613846334
*_i64(a,uint32(l0))=2463787394917988140
b=0
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+208)=137438953472
return 1
}
func Fn20790(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,b,i,j,d,k,l,n,o,p,c,q,e,r int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+372)
if b== -1{goto d
}
l= *_i32(a,uint32(l0)+396)
if l&-2==2{c=0
goto b
}
if b==0{c=1
goto b
}
n= *_i32(a,uint32(l0)+388)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+396)=2
c=o
b:q= *_i32(a,uint32(l0)+372)
*_i32(a,uint32(l2))=q
e=c
e:r=m.G0
m.G0=r+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9120309,128,8803061)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,57,166,d,d)
a=m.M
k=m.ExcPending
if k==0{e=0
goto e
}
a:return 0
}
func Fn21017(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,b,d,j,f,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,g,y,h,z,A,e,B int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17069(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{e=c
goto b
}
f=b+12
if f!=0{goto c
}
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=Fn19065(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l2)+260)
r= *_i32(a,uint32(q)+12)
if o!=r{goto e
}
f:g= *_i32(a,uint32(l2))
if g==0{goto g
}
y= *_i32(a,uint32(g)+4)
h=y
h:z=Fn17724(m,d,h,l2+4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
b:Fn17071(m,d)
a=m.M
B=m.ExcPending
if B==0{m.G0=b+16
return e
}
a:return 0
c:k= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=k
goto d
e:s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(s))
u=Fn19065(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=408{e=c
goto b
}
w= *_i32(a,uint32(l2)+260)
x= *_i32(a,uint32(w)+12)
if x!=1172{e=c
goto b
}
goto f
g:h=0
goto h
}
func Fn21021(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,b,d,j,f,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,g,y,h,z,A,e,B int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17069(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{e=c
goto b
}
f=b+12
if f!=0{goto c
}
d:l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
o=Fn19065(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l2)+260)
r= *_i32(a,uint32(q)+12)
if o!=r{goto e
}
f:g= *_i32(a,uint32(l2))
if g==0{goto g
}
y= *_i32(a,uint32(g)+4)
h=y
h:z=Fn18350(m,d,h,l2+4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
b:Fn17071(m,d)
a=m.M
B=m.ExcPending
if B==0{m.G0=b+16
return e
}
a:return 0
c:k= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=k
goto d
e:s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(s))
u=Fn19065(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=408{e=c
goto b
}
w= *_i32(a,uint32(l2)+260)
x= *_i32(a,uint32(w)+12)
if x!=1172{e=c
goto b
}
goto f
g:h=0
goto h
}
func Fn21125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,k,l,n,b,f,g,o,p,q,r,s,t,h,i,d int32
var u,v,w,j,x,e int32
c=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
f=0
*_i32(a,uint32(b)+12)=f
g= -1
*_i32(a,uint32(b)+8)=g
o= *_i32(a,uint32(l6)+8)
if o==f{e=c
goto b
}
if l4!=0{goto d
}
h=g
i=c
e:d=Fn21386(m,l1,l2,i,h,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
j=c
g:Fn19131(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=j
b:m.G0=b+16
return e
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l6)+4)
q=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,p,b+12,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto h
}
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
h=t
i=s
goto e
a:return 0
h:e=c
goto b
f:v=Fn19958(m,l0,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=v
goto g
}
func Fn21127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,k,l,n,b,f,g,o,p,q,r,s,t,h,i,d int32
var u,v,w,j,x,e int32
c=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
f=0
*_i32(a,uint32(b)+12)=f
g= -1
*_i32(a,uint32(b)+8)=g
o= *_i32(a,uint32(l6)+8)
if o==f{e=c
goto b
}
if l4!=0{goto d
}
h=g
i=c
e:d=Fn21386(m,l1,l2,i,h,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
j=c
g:Fn19131(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=j
b:m.G0=b+16
return e
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l6)+4)
q=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,p,b+12,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto h
}
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
h=t
i=s
goto e
a:return 0
h:e=c
goto b
f:v=Fn19132(m,l0,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=v
goto g
}
func Fn21621(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o int32
var b int64
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn20064(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
Fn18831(m,e,f,9130689,134)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+32)
Fn18831(m,h,i,9130689,135)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
Fn18831(m,k,l,9130689,136)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
b=0
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130689,124)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
}
func Fn21663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,d,j,k,l,n,e,o,f,p,q,g,r,h,s int32
var t,u,v,w,x,b int32
c=0
i=m.G0
d=i-16
m.G0=d
if c<=l1{goto c
}
w=Fn18872(m,l0,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{b=c
goto a
}
b=1
a:m.G0=d+16
return b
c:if 30<uint32(l1){b=c
goto a
}
j=Fn18869(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{b=c
goto a
}
l=Fn18872(m,l0,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{b=c
goto a
}
e=d+12
if e==0{goto d
}
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e))=o
f=1
e:if f==0{b=c
goto a
}
p=Fn18860(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{b=c
goto a
}
g=d+8
if g==0{goto f
}
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(g))=r
h=1
g:if h==0{b=c
goto a
}
s= *_i32(a,uint32(d)+12)
t= *_i32(a,uint32(d)+8)
if s==t{b=1
goto a
}
u=Fn18870(m,l0,base.I64_extend_i32_u(l1|160),1)
a=m.M
v=m.ExcPending
if v==0{b=base.B2i32(u!=0)
goto a
}
b:return 0
d:f=0
goto e
f:h=0
goto g
}
func Fn21682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,i,j,k,g,l,n,h,o,e,p,d,q,r,s int32
var t,c,u,v int32
b=0
f= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+12)
if i==b{goto c
}
if f==0{goto d
}
n= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(n)+8)
o= *_i32(a,uint32(l0)+44)
e=Fn17281(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=Fn17308(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h==0{c=b
goto b
}
if d==0{c=b
goto b
}
if e==0{c=b
goto b
}
r=Fn17297(m,0,d,f,h,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{c=b
goto b
}
t= *_i32(a,uint32(d)+4)
c=base.B2i32(base.B2i32(t==0)==0)
b:Fn17307(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17285(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return c
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9126502,78,8810120)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=0
Fn17930(m,57,220,g,g)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
d:return l1^1
}
func Fn21714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+40)
if d==0{goto b
}
if l1==0{goto c
}
if l2!=0{goto d
}
e:l=Fn20925(m,l1,l3,l4,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9126436,261,8893341)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,57,128,c,c)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:if l2!=0{*_i32(a,uint32(l2))=32
return 1
}
return 0
d:h= *_i32(a,uint32(l2))
if!(uint32(h)<=31){*_i32(a,uint32(l2))=32
goto e
}
Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9126436,276,8893341)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17930(m,57,106,8795320,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
}
func Fn22084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,i,j,f,k,l,g,h,b,n,o,p,q,r,s,c int32
var t,u,d int32
e=0
i=Fn22085(m,l0,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{d=e
goto b
}
if l1!=0{goto d
}
s= *_i32(a,uint32(l0)+4)
c=0
t=Fn18689(m,s,c,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
b:return d
a:return 0
d:f= *_i32(a,uint32(l0)+16)
if f!=0{goto e
}
f:g=1
if uint32(l2)<=uint32(g){goto g
}
h=l2
h:b=Fn18826(m,h,9119998,185)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+16)=b
if b==0{d=e
goto b
}
if l2==0{goto c
}
if l2==0{goto c
}
base.MemoryCopy(m,b,l1,l2)
c: *_i32(a,uint32(l0)+20)=l2
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0+8))
q=Fn18689(m,o,l1,l2,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
e:k= *_i32(a,uint32(l0)+20)
Fn18831(m,f,k,9119998,183)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto f
g:h=g
goto h
}
func Fn22137(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,c,l,e,n,o,p,f,q,g,h,r,s,d int32
var t,b,u int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c=1
if l0==0{b=c
goto b
}
l= *_i32(a,uint32(l0))
if l!=0{b=c
goto b
}
e= *_i32(a,uint32(l0)+28)
if e==0{goto c
}
n= *_i32(a,uint32(l0)+24)
o=m.T0[e].(func(*base.Module,int32)int32)(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
g=765
h=182
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9130260,g,8854548)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=0
Fn17930(m,57,h,d,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=d
b:u=m.G0
m.G0=u+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:f=Fn19029(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=f
if f!=0{b=c
goto b
}
g=770
h=180
goto e
a:return 0
}
func Fn22209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,f,g,h,c,i,j,k,l,n,o,d,p,q,r,s int32
var e,t,u int32
b=Fn19292(m,l2,1,l3,l4)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto c
}
j=Fn22225(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l=Fn19301(m,b,l6,l7)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o= *_i32(a,uint32(b)+4)
d=0
*_i32(a,uint32(b)+28)=d
p= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(l1))=p
Fn19293(m,b)
a=m.M
q=m.ExcPending
if q==0{return o
}
a:return 0
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132964,187,9072169)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,57,524324,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9132964,199,9072169)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,57,186,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn19293(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
}
func Fn22452(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,b,o,p,q,r,s int32
var t,c,u,v,w,x int32
if l0!=0{goto b
}
c:return
b:d= *_i32(a,uint32(l0)+24)
Fn17985(m,d)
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
h= *_i32(a,uint32(l0)+88)
Fn17981(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+156)
Fn18829(m,j,9129927,1355)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+4)
Fn18829(m,l,9129927,1356)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+164)
if b!=0{goto d
}
c=0
e:Fn18829(m,c,9129927,639)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+164)=0
v= *_i32(a,uint32(l0)+8)
Fn19369(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18831(m,l0,168,9129927,1360)
a=m.M
x=m.ExcPending
if x==0{goto c
}
a:return
d:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(o)+16)
q=Fn17304(m,p)
a=m.M
r=base.I32_div_s(q+7,int32(8))
Fn18832(m,b,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+164)
c=t
goto e
}
func Fn22593(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,c,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_=u
d= *_i32(a,uint32(l0)+8)
switch d{case 0:goto e
case 1:goto f
default:}
g:return 1
e:t= *_i32(a,uint32(l0)+12)
u=Fn17198(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
Fn22592(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto g
f:e= *_i32(a,uint32(l0)+12)
if e!=0{goto h
}
i:i= *_i32(a,uint32(l0)+4)
Fn18829(m,i,9131400,118)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
if k!=1{goto j
}
b:Fn18829(m,l0,9131400,124)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 1
h:b=l0+12
if b==0{goto c
}
c= *_i32(a,uint32(b))
if c==0{goto c
}
f= *_i32(a,uint32(c))
g=Fn37725(m,f)
a=m.M
h= *_i32(a,uint32(b))
Fn38023(m,h)
a=m.M
switch g+1{case 0:goto d
case 1:goto d
default:}
c: *(*int32)(unsafe.Add(a,_consts[35]))=28
d:goto i
a:return 0
j:l= *_i32(a,uint32(l0)+16)
Fn17890(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+24)
Fn18829(m,o,9131400,121)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+20)
Fn18829(m,q,9131400,122)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn22673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,c,d,e,a,p,h,i,j,k,l,n,f,q,o int32
g=l0+128
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
h=1
Fn22665(m,d,c,8,a,g,l0+32,int32(uint32(p)>>(uint(h)%32))&h)
b=m.M
i=c+a
j=d+a
k=e-a
if e<a{c=i
d=j
e=k
continue
}
break
break
}
l=i
n=j
f=k
}else{l=l1
n=l2
f=l3
}
if f!=0{q=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
o=1
Fn22665(m,n,l,8,f,g,l0+32,int32(uint32(q)>>(uint(o)%32))&o)
b=m.M
}else{}
return 1
}
func Fn22719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,b,p,aB,L,aC,g,q,N,O,P,c,l,E,r,d int32
var Q,F,aD,aE,s,t,R,S,e,aF,aG,T,h,U,n,V int32
var u,W,X,G,Y,v,w,aH,Z,aI,aa,aJ,ab,aK,ac,ad int32
var x,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,f,y,o,i int32
var H,ap,aL,aM,j,aN,k,z,A,aq,ar,aO,I,J,as,at int32
var au,av,K,aw,B,C,aP,aQ,ax,aR,ay,aS,az,aA int32
var aT,aU int64
D= *_i32(a,uint32(l0)+68)
if uint32(D)<=uint32(l3){b=l0+128
p=0
for{aB=int32(*_u8(a,uint32(l0)+80))
L=1
aC=m.G0
g=aC-16
m.G0=g
aT= *_i64(a,uint32(l2+p))
*_i64(a,uint32(g)+8)=aT
if int32(uint32(aB)>>(uint(L)%32))&L!=0{q=g+8
N= *_i32(a,uint32(q)+4)
O=16
P= *_i32(a,uint32(q))
c=int32(uint32(N)>>(uint(O)%32))
l=N
E=P
r=int32(uint32(P)>>(uint(O)%32))
d=b
Q=3
F=5
for{aD= *_i32(a,uint32(d+12))
aE= *_i32(a,uint32(d))
s= -1
t=65535
R=(aE+(r&(c^s)+E+c&l))&t
S=1
e=R<<(uint(S)%32)|int32(uint32(R)>>15)
aF= *_i32(a,uint32(d+8))
aG= *_i32(a,uint32(d+4))
T=(aG+r+l&(e^s)+c&e)&t
h=T<<2|int32(uint32(T)>>14)
U=(aF+l+c&(h^s)+e&h)&t
n=U<<3|int32(uint32(U)>>13)
V=(aD+c+e&(n^s)+n&h)&t
u=V<<5|int32(uint32(V)>>11)
W=d+16
X=F-S
if X!=0{c=u
l=n
E=e
r=h
d=W
F=X
continue
}
G=Q-1
if G!=0{if G==2{Y=6
}else{Y=5
}
v=63
w=2
aH= *_i32(a,uint32(b+u&v<<(uint(w)%32)))
Z=aH+e
aI= *_i32(a,uint32(b+Z&v<<(uint(w)%32)))
aa=aI+h
aJ= *_i32(a,uint32(b+aa&v<<(uint(w)%32)))
ab=aJ+n
aK= *_i32(a,uint32(b+ab&v<<(uint(w)%32)))
c=aK+u
l=ab
E=Z
r=aa
d=W
Q=G
F=Y
continue
}
break
break
}
ac=65535
ad=16
*_i32(a,uint32(q)+4)=n&ac|u<<(uint(ad)%32)
*_i32(a,uint32(q))=e&ac|h<<(uint(ad)%32)
}else{x=g+8
ae= *_i32(a,uint32(x)+4)
af=16
ag= *_i32(a,uint32(x))
ah=ag
ai=ae
aj=int32(uint32(ag)>>(uint(af)%32))
ak=l0+380
al=int32(uint32(ae)>>(uint(af)%32))
am=3
an=5
for{ao=65535
f=ah&ao
y=ai&ao
o=aj
i=ak
H=al
ap=an
for{aL= *_i32(a,uint32(i-8))
aM= *_i32(a,uint32(i))
j=H<<11|int32(uint32(H)>>5)-(aM+((f^o)&y^f))
aN= *_i32(a,uint32(i-4))
k=y<<13|int32(uint32(y)>>3)-(aN+(j^(f^j)&o))
z=o<<14|int32(uint32(o)>>2)-(aL+((j^k)&f^k))
A=65535
aq=z&A
ar=1
aO= *_i32(a,uint32(i-12))
I=j&A
J=f<<15|int32(uint32(f)>>(uint(ar)%32))-(aO+(z&(I^-1)|j&k))
as=J&A
at=k&A
au=i-16
av=ap-ar
if av!=0{f=as
y=at
o=aq
i=au
H=I
ap=av
continue
}
break
break
}
K=am-1
if K!=0{if K==2{aw=6
}else{aw=5
}
B=63
C=2
aP= *_i32(a,uint32(b+z&B<<(uint(C)%32)))
aQ= *_i32(a,uint32(b+J&B<<(uint(C)%32)))
ax=65535
aR= *_i32(a,uint32(b+k&B<<(uint(C)%32)))
ay=j-aR
aS= *_i32(a,uint32(b+ay&B<<(uint(C)%32)))
ah=J-aS
ai=k-aP
aj=(z-aQ)&ax
ak=au
al=ay&ax
am=K
an=aw
continue
}
break
break
}
az=16
*_i32(a,uint32(x)+4)=at|I<<(uint(az)%32)
*_i32(a,uint32(x))=as|aq<<(uint(az)%32)
}
aU= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l1+p))=aU
m.G0=g+16
aA=p+D
if uint32(aA)<=uint32(l3-D){p=aA
continue
}
break
break
}
}else{}
return 1
}
func Fn22843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,c,n,o,u,e,f,g,h,i,j,b,k,p,l,v int32
var w,q,x,y,r,d,s int32
t=m.G0
c=t-16
m.G0=c
if l3!=0{goto a
}
b:m.G0=c+16
return 1
a:n=1073741824
if uint32(n)<=uint32(l3){goto c
}
o=l3
d:u= *_i32(a,uint32(l0)+108)
f=l1
h=l2
j=l3
k=o
l=u
e=f
g=h
i=j
b=k
p=l
e: *_i32(a,uint32(c)+12)=p
v= *_i32(a,uint32(l0)+116)
w=int32(*_u8(a,uint32(l0)+80))
q=1
x= *_i32(a,uint32(l0)+48)
Fn22761(m,g,e,i,v,l0+32,int32(uint32(w)>>(uint(q)%32))&q,x)
a=m.M
y=m.ExcPending
if y!=0{goto f
}
r= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+108)=r
d=i-b
if uint32(d)<uint32(b){goto g
}
s=b
h:if d!=0{f=e+b
h=g+b
j=d
k=s
l=r
e=f
g=h
i=j
b=k
p=l
goto e
}
goto b
c:o=n
goto d
f:return 0
g:s=d
goto h
}
func Fn22899(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,l,n,g,h,a,i,j,b,o,k,p,f int32
if l1==0{goto c
}
d=0
e=27912912
d:l= *(*int32)(unsafe.Add(c,uint32(e)))
n=Fn37990(m,l1,l)
c=m.M
if n==0{goto e
}
g=28
h=d+1
if h!=g{d=h
e=e+12
goto d
}
a=g
a:i=0
if a==28{f=i
goto b
}
j=a-28
b=a*12+27912924
f:o= *(*int32)(unsafe.Add(c,uint32(b+4)))
if o==0{goto g
}
p= *(*int32)(unsafe.Add(c,uint32(b)))
f=p
b:return f
c:a= -1
goto a
e:a=d
goto a
g:k=j+1
if k!=0{j=k
b=b+12
goto f
}
f=i
goto b
}
func Fn23003(m*base.Module,l0 int32){a:=m.M
var h,i,j,k,c,l,d,n,e,f,b,o,g int32
h=int32(*_u8(a,uint32(l0)+87))
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)+88))
if i!=0{goto a
}
j=1
*_u8(a,uint32(l0)+87)=uint8(j)
k= *_i32(a,uint32(l0)+200)
if 0<k{goto b
}
c:c=0
*_u16(a,uint32(l0)+308)=uint16(c)
l= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=l+1
d= *_i32(a,uint32(l0)+268)
if d==c{goto a
}
Fn22913(m,d,8402340,0)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
e= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(e)+12)=7
f= *_i32(a,uint32(e)+168)
if f==0{goto a
}
b=f
e: *_i32(a,uint32(b)+12)=7
o= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=o+1
g= *_i32(a,uint32(b)+168)
if g!=0{b=g
goto e
}
a:return
b: *_i32(a,uint32(l0)+296)=1
goto c
d:return
}
func Fn23012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,d,i,j,k,l,e,c,n,o,p int32
_=j
b= *_i32(a,uint32(l0)+8)
if l1<=0{goto a
}
i= *_i32(a,uint32(b)+24)
if i<l1{goto b
}
e= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=e
c=e
c:n=32768
*_u16(a,uint32(b)+16)=uint16(n)
o= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=o
if c==0{goto d
}
if l1!=0{goto e
}
f:p= *_i32(a,uint32(b)+8)
return p
a:f=int32(*_u8(a,uint32(b)+17))
if f&144!=0{goto g
}
h=1
*_u16(a,uint32(b)+16)=uint16(h)
h:d=0
*_i32(a,uint32(b)+8)=d
return d
g:Fn22918(m,b)
a=m.M
g=m.ExcPending
if g==0{goto h
}
i:return 0
b:j=Fn22914(m,b,l1,0)
a=m.M
k=m.ExcPending
if k!=0{goto i
}
l= *_i32(a,uint32(b)+8)
c=l
goto c
d:return 0
e:base.MemoryFill(m,c,int32(0),l1)
goto f
}
func Fn23044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,c,h,i,j,k,b,d,e,l,n,o,g,p int32
f=l1
c= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(l0)+112)
if h<=c{goto a
}
*_i32(a,uint32(l0)+108)=c+1
k= *_i32(a,uint32(l0)+104)
b=k+c*20
d=0
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(d)
*_u8(a,uint32(b))=uint8(f)
*_u8(a,uint32(b)+1)=uint8(d)
e=c
b:l= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(l)+87))
if n==0{goto c
}
d:return e
a:i=Fn23055(m,l0,f,l2,l3,l4)
a=m.M
j=m.ExcPending
if j==0{e=i
goto b
}
return 0
c:o= *_i32(a,uint32(l0)+104)
g=o+e*20
*_i32(a,uint32(g)+16)=l5
p=253
*_u8(a,uint32(g)+1)=uint8(p)
goto d
}
func Fn23058(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g,h,c,i,j,k,l int32
b=l2
d= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(d)+87))
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+104)
h= *_i32(a,uint32(l0)+108)
c=g+(h-1)*20
if b<0{goto c
}
d:Fn23046(m,l0,c,l1,b)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
a:return
b:if b== -12{goto a
}
Fn23059(m,d,b,l1)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
f:if b== -3{goto g
}
if l1==0{goto a
}
*_u8(a,uint32(c)+1)=uint8(b)
*_i32(a,uint32(c)+16)=l1
if b!= -12{goto a
}
l= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=l+1
goto a
c:i=int32(*_u8(a,uint32(c)+1))
if i==0{goto f
}
goto d
g:k=253
*_u8(a,uint32(c)+1)=uint8(k)
*_i32(a,uint32(c)+16)=l1
return
}
func Fn23089(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,d,n,o,e,b,c,f,g,h,p,q,r,i int32
var s int32
_=q
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
d= *_i32(a,uint32(l0)+500)
if l1<=11{goto c
}
e=100
b=l1*e-872
c=e
d:if b+c<=d{g=c
goto a
}
f=d-b
if 0<f{g=f
goto a
}
i=0
e:s=m.G0
m.G0=s+32
return i
b:base.Wasm_trap_unreachable()
for{}
c:n=int32(*_u8(a,uint32(l1)+uint32(_consts[137])))
o=int32(*_u8(a,uint32(l1)+uint32(_consts[138])))
b=n
c=o
goto d
a:h= *_i32(a,uint32(l0))
p= *_i32(a,uint32(h)+60)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,h,g*1000)
a=m.M
r=m.ExcPending
if r==0{i=1
goto e
}
return 0
}
func Fn23209(m*base.Module,l0 int32,l1 int64){a:=m.M
var i,b,d,j,e,k,l,f,n,g,o,p,q,r,c,h int32
var s,t,u int32
var v int64
i=m.G0
b=i-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[139]))
if d!=0{goto d
}
e:e= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k)+24)
f=m.T0[l].(func(*base.Module,int32,int32)int32)(m,e,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f!=0{c=f
goto b
}
v= *_i64(a,uint32(b)+8)
if v<=l1{c=0
goto b
}
g= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(g))
p= *_i32(a,uint32(o)+16)
q=m.T0[p].(func(*base.Module,int32,int64)int32)(m,g,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
b:h= *(*int32)(unsafe.Add(a,_consts[140]))
if h!=0{goto f
}
g:if c!=0{goto h
}
c:m.G0=b+16
return
d:m.T0[d].(func(*base.Module))(m)
a=m.M
j=m.ExcPending
if j==0{goto e
}
a:return
f:m.T0[h].(func(*base.Module))(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto g
h:t= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b))=t
Fn22847(m,c,8626339,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn23243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,d,h,i,c,j,k,l int32
e=m.G0
b=e-144
m.G0=b
f= *_i32(a,uint32(l0)+200)
g= *_i32(a,uint32(l0)+208)
if g==0{c=9844351
goto a
}
d= *_i32(a,uint32(l3)+16)
if d==0{c=9615004
goto a
}
*_i32(a,uint32(b)+16)=d+3
h=Fn22878(m,100,b+32,9614994,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c=h
a:j= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=j
k=base.I32_div_s(l2-l3,int32(20))
*_i32(a,uint32(b))=k
Fn22847(m,l1,9158501,b)
a=m.M
l=m.ExcPending
if l==0{m.G0=b+144
return
}
b:return
}
func Fn23545(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,b,f,g,c,h,i,j,n,o,p,d,k int32
_=n
e=0
l=m.G0
b=l-32
m.G0=b
if l1==e{goto a
}
f= *_i32(a,uint32(l1))
if f<=0{goto a
}
g=f
c=l1+8
h=e
b:i= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=l0
j=0
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=15633
*_i32(a,uint32(b)+12)=15632
*_i32(a,uint32(b)+8)=15637
*_i32(a,uint32(b)+4)=j
if i!=0{goto c
}
d=g
d:k=h+1
if k<d{g=d
c=c+16
h=k
goto b
}
a:m.G0=b+32
return
c:n=Fn23462(m,b+4,i)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l1))
d=p
goto d
}
return
}
func Fn23694(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,d,g,k,b,h,e,i,l,n,o,p,q,r,c,j int32
f= *_i32(a,uint32(l1)+4)
if f&128!=0{goto a
}
*_i32(a,uint32(l1)+4)=f|128
d= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(d))
if g<=0{goto a
}
k= *_i32(a,uint32(l0))
b=d+52
h=0
e=g
c:i= *_i32(a,uint32(b-36))
l=int32(*_u8(a,uint32(i)+29))
if l&64==0{c=e
goto b
}
n=int32(*_u8(a,uint32(b-31)))
if n&4==0{c=e
goto b
}
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o))
Fn23678(m,k,i,p,64)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
r= *_i32(a,uint32(d))
c=r
b:j=h+1
if j<c{b=b+48
h=j
e=c
goto c
}
a:return
d:return
}
func Fn23794(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,f,l,n,j,c,o,p,q,r,k,d,s,g,t int32
var u,v,h int64
var i float64
_=r
b= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(b)+16))
if e&36!=0{goto d
}
if e&8!=0{goto e
}
f=0
if e&18==f{d=f
goto a
}
l= *_i32(a,uint32(b)+8)
if l==0{d=f
goto a
}
n=m.G0
j=16
c=n-j
m.G0=c
*_i64(a,uint32(c)+8)=0
o= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(b)+18))
r=Fn23037(m,o,c+8,p,q)
a=m.M
v= *_i64(a,uint32(c)+8)
m.G0=c+j
h=v
b:k=base.I32_wrap_i64(h)
if uint32(k)<=43{d=k
goto a
}
g=0
c:Fn22991(m,l0,g,-1,1,0)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
return
a:s= *_i32(a,uint32(d<<2)+uint32(_consts[141]))
g=s
goto c
d:u= *_i64(a,uint32(b))
h=u
goto b
e:i= *_f64(a,uint32(b))
if base.F64_lt(i,float64(-9.223372036854775e+18))!=0{d=0
goto a
}
if base.F64_gt(i,float64(9.223372036854775e+18))!=0{g=0
goto c
}
h=base.I64_trunc_sat_f64_s(i)
goto b
f:return
}
func Fn23868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,g,c,b,k,f,d,l,e,h,n,o,p int32
i=int32(*_u8(a,uint32(l1)))
if i!=118{goto a
}
j=int32(*_u8(a,uint32(l1)+4))
if j&128==0{goto a
}
g= *_i32(a,uint32(l0))
c= *_i32(a,uint32(g)+280)
if c==0{goto a
}
b= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(c))
if l1==k{goto b
}
f=c
c:d= *_i32(a,uint32(f)+12)
if d==0{goto a
}
l= *_i32(a,uint32(d))
if l!=l1{f=d
goto c
}
e=d
h=f+12
d:if b!=0{n= *_i32(a,uint32(e)+12)
*_i32(a,uint32(h))=n
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=o+1
p= *_i32(a,uint32(b))
*_i32(a,uint32(e)+12)=p
*_i32(a,uint32(b))=e
return 0
}
a:return 0
b:e=c
h=g+280
goto d
}
func Fn24215(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var e,b,f,c,g,h,i,j,k,l,n int32
var o,d int64
e=m.G0
b=e-48
m.G0=b
f= *_i32(a,uint32(l0)+40)
if f!=0{goto b
}
o= *_i64(a,uint32(l0)+4)
*_i32(a,uint32(b)+40)=l1
*_i64(a,uint32(b)+32)=o
c=Fn24212(m,l0,9561762,b+32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
h=Fn22901(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=100{goto c
}
d=Fn22902(m,c,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==l2{goto c
}
*_i64(a,uint32(b+16))=d
*_i64(a,uint32(b)+8)=l2
*_i32(a,uint32(b))=l1
Fn24213(m,l0,9012158,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:l=Fn22907(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+40)=l
b:m.G0=b+48
return
a:return
}
func Fn24331(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,d,e,f,o,g,p,q,r,s,c,h,i int32
var j,t int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
if l0==0{goto d
}
b=l0
e:d=0
e=int32(*_u8(a,uint32(b)+17))
if e&2!=0{c=d
goto b
}
f= *_i32(a,uint32(b))
if e&1!=0{goto a
}
o=int32(*_u8(a,uint32(f)+4))
if o&64!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if g==0{goto a
}
p=int32(*_u8(a,uint32(g)+17))
if p&1==0{c=d
goto b
}
a:q= *_i32(a,uint32(f)+24)
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
c=r
b:h= *_i32(a,uint32(b)+4)
if c!=0{goto g
}
i=h
h:if i!=0{b=h
goto e
}
j=c
i:t=m.G0
m.G0=t+32
return j
c:base.Wasm_trap_unreachable()
for{}
d:j=0
goto i
f:return 0
g:i=0
goto h
}
func Fn24379(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,c,h,i,j,k,b,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto d
}
f=m.G0
m.G0=f-32
if l1==0{goto a
}
g=int32(*_u8(a,uint32(l1)+1075))
if g&64==0{goto a
}
c= *_i32(a,uint32(l1)+2064)
if c!=0{goto e
}
if l0==0{goto a
}
f:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+8)
if j<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a:b= *_i32(a,uint32(l0)+8)
if b!=0{goto g
}
c:p=m.G0
m.G0=p+32
return
d:base.Wasm_trap_unreachable()
for{}
e:if l0==0{goto a
}
h= *_i32(a,uint32(c)+4)
if 0<h{goto f
}
goto a
b:return
g:Fn25153(m,b+4)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn24434(m*base.Module,l0 int32)int32{a:=m.M
var b,z,d,q,A,B,r,c,k,e,C,s,f,t,l,g int32
var D,u,h,v,i,j,n,o,w,E,F,x,y,G,p int32
b=0
if l0==b{p=b
goto a
}
z=m.G0
d=z-32
m.G0=d
q=1
A=Fn25401(m,q,l0,d+28)
a=m.M
if A<=0{goto e
}
r=q
f:m.G0=d+32
if r!=0{p=b
goto a
}
c=Fn37997(m,l0)
a=m.M
k=0
if c==k{f=k
goto b
}
e=l0+c-1
g:if uint32(e)<uint32(l0){f=k
goto b
}
C=int32(*_u8(a,uint32(e)))
s=e-1
if C!=46{e=s
goto g
}
f=s+1
b:if f==0{i=c
j=b
goto c
}
t=f-l0
l=0
if t==l{h=l
goto d
}
g=l0+t-1
h:if uint32(g)<uint32(l0){h=l
goto d
}
D=int32(*_u8(a,uint32(g)))
u=g-1
if D!=46{g=u
goto h
}
h=u+1
d:if h==0{i=c
j=b
goto c
}
v=h+1
i=l0+c-v
j=v
c:if i==0{goto i
}
if j!=0{goto j
}
n=l0
k:o=n
w=5381
l:E=int32(*_u8(a,uint32(o)))
F=int32(*_i8(a,uint32(E)+uint32(_consts[143])))
x=F^w*33
y=o+1
if uint32(y)<uint32(n+i){o=y
w=x
goto l
}
G=base.I32_rem_u_s(x,int32(63))
p=G
a:return p
e:B=Fn25401(m,2,l0,d+12)
a=m.M
r=base.B2i32(0<B)
goto f
i:return 26
j:n=j
goto k
}
func Fn24455(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
f=int32(*_u8(a,uint32(l1)+1075))
if f&64==0{goto a
}
b= *_i32(a,uint32(l1)+2064)
if b!=0{goto d
}
if l0==0{goto a
}
e:h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+8)
if i<=0{goto a
}
Fn24491(m,l1,l0,8406178,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:Fn24456(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l0)+8)
n= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+8)=0
p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:if l0==0{goto a
}
g= *_i32(a,uint32(b)+4)
if 0<g{goto e
}
goto a
b:return
}
func Fn24586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,b,j,g,c,k,l,n,E,o,p,q,F,r,s,h int32
var d,t,G,e,i,u,v,w,x,H,f,y,z,I,J,A int32
var K,B,C int32
D=m.G0
b=D-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
*_i64(a,uint32(b))=0
j=b+12
g= *_i32(a,uint32(j))
c=Fn37992(m,g,9362314)
a=m.M
if c!=0{goto c
}
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=c
k=2
d:if k!=0{goto b
}
l=b+12
n= *_i32(a,uint32(l))
E=int32(*_u8(a,uint32(n)))
if E==58{goto e
}
o=5
f:if o!=0{goto g
}
h:s=b+12
h= *_i32(a,uint32(s))
d=Fn37992(m,h,9836296)
a=m.M
if d!=0{goto i
}
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=d
j:t= *_i32(a,uint32(b)+4)
if t==0{goto a
}
G= *_i32(a,uint32(b))
e=t-1
i=G
k:u=int32(*_u8(a,uint32(i)))
if base.B2i32(u!=32)&base.B2i32(u!=9)==0{goto l
}
H= *_i32(a,uint32(b))
f=e
m:y=int32(*_u8(a,uint32(f+H)))
if base.B2i32(y!=32)&base.B2i32(y!=9)!=0{goto a
}
*_i32(a,uint32(b)+4)=f
z=f-1
if z!= -1{f=z
goto m
}
a:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(b)+4)
A=Fn25405(m,I,J)
a=m.M
K=m.ExcPending
if K!=0{goto n
}
*_i32(a,uint32(l1))=A
if A!=0{goto o
}
B=27
p:C=B
q:m.G0=b+16
return C
b: *_i32(a,uint32(l1))=0
C=43
goto q
c: *_i32(a,uint32(b))=g
*_i32(a,uint32(j))=c+g
*_i32(a,uint32(b)+4)=c
k=0
goto d
e: *_i32(a,uint32(l))=n+1
o=0
goto f
g:p=b+12
q= *_i32(a,uint32(p))
F=int32(*_u8(a,uint32(q)))
if F==59{goto r
}
r=5
s:if r!=0{goto b
}
goto h
r: *_i32(a,uint32(p))=q+1
r=0
goto s
i: *_i32(a,uint32(b))=h
*_i32(a,uint32(s))=d+h
*_i32(a,uint32(b)+4)=d
goto j
l: *_i32(a,uint32(b)+4)=e
v=1
w=i+v
*_i32(a,uint32(b))=w
x=e-v
if x!= -1{e=x
i=w
goto k
}
goto a
n:return 0
o:B=0
goto p
}
func Fn24638(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,j,k,b,c,l,n,o,p,d,q,r int32
var s,t,u,v,w int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
Fn24276(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn24602(m,l1+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn24504(m,l1+72)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+116)
if k!=0{goto d
}
b:r= *_i32(a,uint32(l1)+112)
s= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[s].(func(*base.Module,int32))(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(l1)+112)=0
u= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[u].(func(*base.Module,int32))(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=m.G0
m.G0=w+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:b=0
c=0
e:l= *_i32(a,uint32(l1)+112)
n= *_i32(a,uint32(l+b))
o= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=c+1
q= *_i32(a,uint32(l1)+116)
if uint32(d)<uint32(q){b=b+4
c=d
goto e
}
goto b
goto b
}
func Fn24912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,k,f,l,n,o,p,b,q,e,r,s,g int32
var c,t int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
d=27
k= *(*int32)(unsafe.Add(a,_consts[144]))
f=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{c=d
goto b
}
n=Fn25190(m,l1,8746116,f,16340)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=d
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[144]))
b=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,72)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{c=d
goto b
}
e=b+16
*_i32(a,uint32(e)+12)=65536
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
*_i32(a,uint32(b)+12)=268435455
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
r=Fn24522(m,l0,8398516,b,16341)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto d
}
g=0
e:c=g
b:t=m.G0
m.G0=t+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g=27
goto e
}
func Fn25309(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,d,i,j,k,l,n,o,e,p,q,r,f,s,t int32
var u,v,w,g,x,c int32
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=100000
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
d=27
i=Fn25395(m,b,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{c=d
goto b
}
k=Fn25394(m,b,9362624,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{c=d
goto b
}
n=Fn25394(m,b,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=d
goto b
}
e=l1<<2
p= *_i32(a,uint32(l0)+2280)
q= *_i32(a,uint32(e+p))
r= *_i32(a,uint32(b))
f=Fn25067(m,q,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{goto c
}
g=0
d:x= *_i32(a,uint32(l0)+2280)
*_i32(a,uint32(x+e))=f
c=g
b:m.G0=b+16
return c
a:return 0
c:Fn25153(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+2280)
v= *_i32(a,uint32(u+e))
Fn25070(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=27
goto d
}
func Fn25355(m*base.Module,l0 int32)int32{a:=m.M
var e,B,f,n,o,p,q,b,C,D,c,E,F,G,H,I int32
var r,i,g,s,t,J,K,L,u,v,w,x,j,y,k,l int32
var z,d,A,h int32
_=E
e=0
B=m.G0
f=B-16
m.G0=f
n= *_i32(a,uint32(l0)+40)
if n!=0{goto f
}
g:p= *_i32(a,uint32(l0)+20)
if p==0{h=e
goto a
}
q= *_i32(a,uint32(p)+188)
if q==0{h=e
goto a
}
b=q
h:C= *_i32(a,uint32(b))
if C!=922961{goto i
}
c=b+20
E=Fn37806(m,c)
a=m.M
F=int32(*_u8(a,uint32(b)+48))
if F&1!=0{goto j
}
r=e
k:i=0
g= *_i32(a,uint32(c))
s=g&128
t=g&15
if t==i{k=i
l=i
goto b
}
J=28255056
K= *(*int32)(unsafe.Add(a,_consts[145]))
if K!=J{goto l
}
m:L= *(*int32)(unsafe.Add(a,_consts[146]))
u= *_i32(a,uint32(c)+4)
if L!=u&1073741823{goto c
}
if g&3!=1{goto d
}
v= *_i32(a,uint32(c)+20)
if v==0{goto d
}
*_i32(a,uint32(c)+20)=v-1
n:h=r
a:m.G0=f+16
return h
f:o= *_i32(a,uint32(n)+160)
if o!=0{b=o
goto h
}
goto g
i: *_i32(a,uint32(f))=b
Fn24486(m,l0,9067878,f)
a=m.M
D=m.ExcPending
if D==0{h=e
goto a
}
return 0
j:G= *_i32(a,uint32(b)+44)
H=28255056
I= *(*int32)(unsafe.Add(a,_consts[145]))
if I!=H{goto o
}
p:r=base.B2i32(28255056==G)
goto k
o:Fn37797(m)
a=m.M
goto p
c:goto n
b:z=b+24
q:d= *_i32(a,uint32(z))
if d==d{goto r
}
A=d
s: *_i32(a,uint32(z))=A
if d!=d{goto q
}
if t==0{goto e
}
if s==0{goto e
}
*_i32(a,uint32(l)+80)=0
e:goto c
l:Fn37797(m)
a=m.M
goto m
d:if s!=0{goto t
}
u:w=u<<1&(g<<29)>>31&2147483647
x= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(c)+16)
*_i32(a,uint32(x))=j
y=28255056
if j==28255128{k=w
l=y
goto b
}
*_i32(a,uint32(j-4))=x
k=w
l=y
goto b
t: *(*int32)(unsafe.Add(a,_consts[147]))=b+36
goto u
r:A=k
goto s
}
func Fn25458(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,g,h,i,j,k,d,l,e,f int32
if l1!=0{goto b
}
c:f=1
d:return f
b:a=l0
c=l1
e:g= *(*int32)(unsafe.Add(b,uint32(a)))
switch g-2{case 0:goto f
default:case 2:goto g
case 3:goto h
case 6:goto i
case 7:goto j
}
a:e=c-1
if e!=0{a=a+8
c=e
goto e
}
goto c
g:d=0
l= *(*int32)(unsafe.Add(b,uint32(a+4)))
if l<d{f=d
goto d
}
goto a
j:k= *(*int32)(unsafe.Add(b,uint32(a+4)))
if uint32(k)<=1{goto a
}
return 0
i:j= *(*int32)(unsafe.Add(b,uint32(a+4)))
if uint32(j)<2{goto a
}
return 0
h:i= *(*int32)(unsafe.Add(b,uint32(a+4)))
if 4278206464<=uint32(i-16777216){goto a
}
return 0
f:h= *(*int32)(unsafe.Add(b,uint32(a+4)))
if uint32(h)<2{goto a
}
return 0
}
func Fn25488(m*base.Module,l0 int32)int32{a:=m.M
var d,j,k,h,l,e,n,o,p,g,q,r,s,t,f,u int32
var v,w,x,y,z,A,B,C,D,E,F,i,G,H,I,c int32
var b int32
d=0
j=int32(*_u8(a,uint32(l0)+1623))
if j!=0{b=d
goto a
}
k= *_i32(a,uint32(l0)+1488)
if k<0{b=d
goto a
}
h=int32(*_u8(a,uint32(l0)+1624))
if h&9!=0{b=d
goto a
}
l= *_i32(a,uint32(l0)+492)
if l==15{b=d
goto a
}
if h&2!=0{goto d
}
e=1
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+1452)
if n!=o{b=e
goto a
}
p=int32(*_u8(a,uint32(l0)+1623))
g=int32(*_u8(a,uint32(l0)+1624))
if p|g&8!=0{goto e
}
q= *_i32(a,uint32(l0)+56)
if q==0{goto e
}
r= *_i32(a,uint32(l0)+1548)
s= *_i32(a,uint32(l0)+1432)
if uint32(s)<uint32(r){b=e
goto a
}
if g&4!=0{goto d
}
b=e
a:return b
d:t=int32(*_u8(a,uint32(l0)+1624))
if t&2!=0{c=0
goto c
}
f=1
u= *_i32(a,uint32(l0)+328)
if u!=0{c=f
goto c
}
v= *_i32(a,uint32(l0)+32)
if v!=0{c=f
goto c
}
w= *_i32(a,uint32(l0)+44)
if w!=0{c=f
goto c
}
x=Fn25468(m,l0+72)
a=m.M
if x==0{goto b
}
y=Fn25468(m,l0+104)
a=m.M
if y==0{goto b
}
z=Fn25468(m,l0+136)
a=m.M
if z==0{goto b
}
A=Fn25468(m,l0+168)
a=m.M
if A==0{goto b
}
B=Fn25468(m,l0+200)
a=m.M
if B==0{goto b
}
C=Fn25468(m,l0+232)
a=m.M
if C==0{goto b
}
D=Fn25468(m,l0+264)
a=m.M
if D==0{goto b
}
E=Fn25468(m,l0+296)
a=m.M
if E!=0{goto f
}
b:F= *_i32(a,uint32(l0)+1516)
if 0<F{c=f
goto c
}
f:i=0
G= *_i32(a,uint32(l0)+56)
if G==i{c=i
goto c
}
H= *_i32(a,uint32(l0)+1548)
I= *_i32(a,uint32(l0)+1432)
c=base.B2i32(uint32(I)<uint32(H))
c:b=c
goto a
e:if g&12==0{b=e
goto a
}
goto d
goto d
}
func Fn25511(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
b=l2
c=int32(*_u8(a,uint32(l1)+96))
if b!=c{goto b
}
c:return 0
d:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:e=int32(*_u8(a,uint32(l1)+94))
switch e{case 0:goto e
case 1:goto f
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e: *_u8(a,uint32(l1)+96)=uint8(b)
goto c
f:d=c&127
if 8<=uint32(d){goto d
}
Fn25467(m,l0+d<<5+72,l1+4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_u8(a,uint32(l1)+96)=uint8(b)
h=0
*_u8(a,uint32(l1)+94)=uint8(h)
i=Fn25483(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
}
func Fn25554(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,d,e,f,t,b,u,v,w,x,y,z,A,B,C,D int32
var E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,g,Y,Z,aa,ab,ac,ad,ae,h,af,ag,ah,ai int32
var aj,ak,al,am,i,an,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,j,aB,aC,aD,aE,aF,aG,k,l,aH,aI,aJ,n int32
var o,aK,aL,c,aM,p,q,aN,r int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int64
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int64
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz int64
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int64
var bQ,bR,bS,bT,bU,bV,bW,bX int64
s=m.G0
d=s-16
m.G0=d
e= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d))=e
f= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(d)+4)=f
t=int32(*_u8(a,uint32(l0)+126))
*_u8(a,uint32(d)+12)=uint8(base.B2i32(t!=0))
b= *_i32(a,uint32(e)+8)
u= *_i32(a,uint32(e)+12)
switch u-2{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:goto n
case 12:goto o
case 13:goto p
case 14:goto q
case 15:goto r
case 16:goto s
case 17:goto t
default:case 23:goto u
case 25:goto v
}
a:c= -1
b: *_i32(a,uint32(d)+8)=c
aM=int32(*_u8(a,uint32(l0)+125))
if aM!=0{goto w
}
x:bW= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1)+8)=bW
bX= *_i64(a,uint32(d))
*_i64(a,uint32(l1))=bX
*_i32(a,uint32(l0)+92)=f
*_i32(a,uint32(l0)+88)=e
*_i64(a,uint32(l0)+80)=0
r=0
y:m.G0=d+16
return r
v:aL=int32(*_u8(a,uint32(b)+26))
if aL!=110{goto a
}
bS= *_i64(a,uint32(b))
bT= *_i64(a,uint32(b+8))
bU= *_i64(a,uint32(b+16))
bV=int64(*_u16(a,uint32(b+24)))
if bS^7146495123166290785|(bT^7002372221548392047)|(bU^7598257762395450476|(bV^26983))!=0{goto a
}
c=19
goto b
u:aK=int32(*_u8(a,uint32(b)+24))
if aK!=121{goto a
}
bP= *_i64(a,uint32(b))
bQ= *_i64(a,uint32(b+8))
bR= *_i64(a,uint32(b+16))
if bP^8371475252671313011|(bQ^8390891584508289394)|(bR^8388361629458592557)!=0{goto a
}
c=55
goto b
t:aJ=int32(*_u8(a,uint32(b)+18))
switch aJ-101{case 0:goto z
default:goto a
case 9:goto A
}
s:aI=int32(*_u8(a,uint32(b)+17))
if aI!=101{goto a
}
bD= *_i64(a,uint32(b))
bE= *_i64(a,uint32(b+8))
bF=int64(*_u8(a,uint32(b+16)))
if bD^8458091574913364592|(bE^7017568593162627188)|(bF^116)!=0{goto a
}
c=47
goto b
r:aH=int32(*_u8(a,uint32(b)+16))
switch aH-101{case 0:goto B
default:goto a
case 2:goto C
}
q:aG=int32(*_u8(a,uint32(b)+15))
switch aG-101{case 0:goto D
default:goto a
case 2:goto E
case 9:goto F
}
p:aF=int32(*_u8(a,uint32(b)+14))
switch aF-101{case 0:goto G
default:goto a
case 2:goto H
}
o:aE=int32(*_u8(a,uint32(b)+13))
switch aE-104{case 0:goto I
default:goto a
case 12:goto J
}
n:aD=int32(*_u8(a,uint32(b)+12))
switch aD-100{case 0:goto K
case 1:goto L
default:goto a
case 4:goto M
case 8:goto N
case 10:goto O
case 15:goto P
}
m:aC=int32(*_u8(a,uint32(b)+11))
switch aC-101{case 0:goto Q
default:goto a
case 14:goto R
}
l:aB=int32(*_u8(a,uint32(b)+10))
if aB!=114{goto a
}
aZ= *_i64(a,uint32(b))
a0=int64(*_u16(a,uint32(b+8)))
if aZ^7377227664244106610|(a0^25972)!=0{goto a
}
c=52
goto b
k:aA=int32(*_u8(a,uint32(b)+9))
switch aA-101{case 0:goto S
default:goto a
case 9:goto T
case 15:goto U
case 20:goto V
}
j:az=int32(*_u8(a,uint32(b)+8))
if az!=108{goto a
}
aO= *_i64(a,uint32(b))
if aO!=8026381506781016122{goto a
}
c=66
goto b
i:aq=int32(*_u8(a,uint32(b)+7))
switch aq-101{case 0:goto W
default:goto a
case 3:goto X
case 9:goto Y
case 20:goto Z
}
h:ab=int32(*_u8(a,uint32(b)+6))
switch ab-100{case 0:goto aa
case 1:goto ab
default:goto a
case 4:goto ac
case 14:goto ad
case 15:goto ae
}
g:S=int32(*_u8(a,uint32(b)+5))
switch S-101{case 0:goto af
default:goto a
case 13:goto ag
case 15:goto ah
}
f:O=int32(*_u8(a,uint32(b)+4))
switch O-101{case 0:goto ai
default:goto a
case 3:goto aj
case 18:goto ak
}
e:A=int32(*_u8(a,uint32(b)+3))
switch A-101{case 0:goto al
default:goto a
case 2:goto am
case 6:goto an
case 8:goto ao
case 15:goto ap
case 20:goto aq
}
d:x=int32(*_u8(a,uint32(b)+2))
switch x-97{case 0:goto ar
default:goto a
case 4:goto as
}
c:v=int32(*_u8(a,uint32(b)+1))
if v!=101{goto a
}
w=int32(*_u8(a,uint32(b)))
if w!=116{goto a
}
c=61
goto b
as:z=int32(*_u16(a,uint32(b)))
if z!=26465{goto a
}
c=20
goto b
ar:y=int32(*_u16(a,uint32(b)))
if y!=26998{goto a
}
c=59
goto b
aq:L=int32(*_u16(a,uint32(b)))
N=int32(*_u8(a,uint32(b+2)))
if L^24950|(N^114)!=0{goto a
}
c=58
goto b
ap:J=int32(*_u16(a,uint32(b)))
K=int32(*_u8(a,uint32(b+2)))
if J^28520|(K^115)!=0{goto a
}
c=37
goto b
ao:H=int32(*_u16(a,uint32(b)))
I=int32(*_u8(a,uint32(b+2)))
if H^29286|(I^111)!=0{goto a
}
c=36
goto b
an:F=int32(*_u16(a,uint32(b)))
G=int32(*_u8(a,uint32(b+2)))
if F^26988|(G^110)!=0{goto a
}
c=44
goto b
am:D=int32(*_u16(a,uint32(b)))
E=int32(*_u8(a,uint32(b+2)))
if D^29797|(E^97)!=0{goto a
}
c=33
goto b
al:B=int32(*_u16(a,uint32(b)))
C=int32(*_u8(a,uint32(b+2)))
if B^24932|(C^116)!=0{goto a
}
c=32
goto b
ak:R= *_i32(a,uint32(b))
if R!=1869376609{goto a
}
c=21
goto b
aj:Q= *_i32(a,uint32(b))
if Q!=1952542778{goto a
}
c=3
goto b
ai:P= *_i32(a,uint32(b))
if P!=1735287154{goto a
}
c=49
goto b
ah:X= *_i32(a,uint32(b))
g=b+4
Y=int32(*_u8(a,uint32(g)))
if X^1701012321|(Y^112)==0{goto at
}
Z= *_i32(a,uint32(b))
aa=int32(*_u8(a,uint32(g)))
if Z^1701869669|(aa^99)!=0{goto a
}
c=34
goto b
ag:V= *_i32(a,uint32(b))
W=int32(*_u8(a,uint32(b+4)))
if V^1987208563|(W^101)!=0{goto a
}
c=53
goto b
af:T= *_i32(a,uint32(b))
U=int32(*_u8(a,uint32(b+4)))
if T^1802465123|(U^105)!=0{goto a
}
c=31
goto b
at:c=18
goto b
ae:am= *_i32(a,uint32(b))
i=b+4
an=int32(*_u16(a,uint32(i)))
if am^1635021626|(an^30068)==0{goto au
}
ao= *_i32(a,uint32(b))
ap=int32(*_u16(a,uint32(i)))
if ao^1768978533|(ap^25970)!=0{goto a
}
c=35
goto b
ad:ak= *_i32(a,uint32(b))
al=int32(*_u16(a,uint32(b+4)))
if ak^1701209458|(al^25970)!=0{goto a
}
c=50
goto b
ac:ai= *_i32(a,uint32(b))
aj=int32(*_u16(a,uint32(b+4)))
if ai^1919313266|(aj^29541)!=0{goto a
}
c=51
goto b
ab:ae= *_i32(a,uint32(b))
h=b+4
af=int32(*_u16(a,uint32(h)))
if ae^1751348026|(af^28005)==0{goto av
}
ag= *_i32(a,uint32(b))
ah=int32(*_u16(a,uint32(h)))
if ag^1919381621|(ah^25697)!=0{goto a
}
c=65
goto b
aa:ac= *_i32(a,uint32(b))
ad=int32(*_u16(a,uint32(b+4)))
if ac^1952804154|(ad^28520)!=0{goto a
}
c=1
goto b
av:c=5
goto b
au:c=7
goto b
Z:ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(b+3))
if ax^1869181552|(ay^1953067631)!=0{goto a
}
c=67
goto b
Y:av= *_i32(a,uint32(b))
aw= *_i32(a,uint32(b+3))
if av^1633906540|(aw^1869182049)!=0{goto a
}
c=45
goto b
X:at= *_i32(a,uint32(b))
au= *_i32(a,uint32(b+3))
if at^1831691881|(au^1668571501)!=0{goto a
}
c=38
goto b
W:ar= *_i32(a,uint32(b))
as= *_i32(a,uint32(b+3))
if ar^1915577961|(as^1735287154)!=0{goto a
}
c=41
goto b
V:aX= *_i64(a,uint32(b))
aY=int64(*_u8(a,uint32(b+8)))
if aX^7598258015748579642|(aY^116)!=0{goto a
}
c=0
goto b
U:aV= *_i64(a,uint32(b))
aW=int64(*_u8(a,uint32(b+8)))
if aV^7306915768252593013|(aW^110)!=0{goto a
}
c=57
goto b
T:aT= *_i64(a,uint32(b))
aU=int64(*_u8(a,uint32(b+8)))
if aT^7598807758576447331|(aU^111)!=0{goto a
}
c=62
goto b
S:aP= *_i64(a,uint32(b))
j=b+8
aQ=int64(*_u8(a,uint32(j)))
if aP^7596553519254300011|(aQ^118)==0{goto aw
}
aR= *_i64(a,uint32(b))
aS=int64(*_u8(a,uint32(j)))
if aR^7741528756228220275|(aS^105)!=0{goto a
}
c=54
goto b
aw:c=63
goto b
R:a3= *_i64(a,uint32(b))
a4= *_i64(a,uint32(b+3))
if a3^8607064322498650477|(a4^7237954716786714157)!=0{goto a
}
c=46
goto b
Q:a1= *_i64(a,uint32(b))
a2= *_i64(a,uint32(b+3))
if a1^3275364211029340003|(a2^8104636743005660532)!=0{goto a
}
c=30
goto b
P:bf= *_i64(a,uint32(b))
bg=int64(*_u32(a,uint32(b+8)))
if bf^8227360120361935713|(bg^1701277281)!=0{goto a
}
c=17
goto b
O:bd= *_i64(a,uint32(b))
be=int64(*_u32(a,uint32(b+8)))
if bd^8820707168001226081|(be^1869182049)!=0{goto a
}
c=22
goto b
N:bb= *_i64(a,uint32(b))
bc=int64(*_u32(a,uint32(b+8)))
if bb^8026308874470646115|(bc^1869771886)!=0{goto a
}
c=23
goto b
M:a9= *_i64(a,uint32(b))
ba=int64(*_u32(a,uint32(b+8)))
if a9^3271142129223427689|(ba^1668571501)!=0{goto a
}
c=40
goto b
L:a7= *_i64(a,uint32(b))
a8=int64(*_u32(a,uint32(b+8)))
if a7^3275364211029340003|(a8^1735287154)!=0{goto a
}
c=29
goto b
K:a5= *_i64(a,uint32(b))
a6=int64(*_u32(a,uint32(b+8)))
if a5^7237123168202350956|(a6^1701406313)!=0{goto a
}
c=43
goto b
J:bj= *_i64(a,uint32(b))
bk= *_i64(a,uint32(b+5))
if bj^7146496209793016673|(bk^7310312382841171316)!=0{goto a
}
c=14
goto b
I:bh= *_i64(a,uint32(b))
bi= *_i64(a,uint32(b+5))
if bh^3275364211029340003|(bi^8387794212886508654)!=0{goto a
}
c=27
goto b
H:bn= *_i64(a,uint32(b))
bo= *_i64(a,uint32(b+6))
if bn^7290611397868872545|(bo^7956000646299018541)!=0{goto a
}
c=15
goto b
G:bl= *_i64(a,uint32(b))
bm= *_i64(a,uint32(b+6))
if bl^7795014556134368097|(bm^7449364345741470765)!=0{goto a
}
c=16
goto b
F:bv= *_i64(a,uint32(b))
l=b+7
bw= *_i64(a,uint32(l))
if bv^3275364211029340003|(bw^8028075772393516077)==0{goto ax
}
bx= *_i64(a,uint32(b))
by= *_i64(a,uint32(l))
if bx^8026308960639218288|(by^8028075781016940143)!=0{goto a
}
c=64
goto b
E:bt= *_i64(a,uint32(b))
bu= *_i64(a,uint32(b+7))
if bt^3275364211029340003|(bu^7956000646299018541)!=0{goto a
}
c=25
goto b
D:bp= *_i64(a,uint32(b))
k=b+7
bq= *_i64(a,uint32(k))
if bp^3275364211029340003|(bq^7449364345741470765)==0{goto ay
}
br= *_i64(a,uint32(b))
bs= *_i64(a,uint32(k))
if br^7526769937478023031|(bs^8386093285716682088)!=0{goto a
}
c=60
goto b
ay:c=26
goto b
ax:c=28
goto b
C:bB= *_i64(a,uint32(b))
bC= *_i64(a,uint32(b+8))
if bB^8243107338930713204|(bC^7956000646299018541)!=0{goto a
}
c=56
goto b
B:bz= *_i64(a,uint32(b))
bA= *_i64(a,uint32(b+8))
if bz^7379539894159107689|(bA^7164780000596747625)!=0{goto a
}
c=39
goto b
A:bJ= *_i64(a,uint32(b))
n=b+8
bK= *_i64(a,uint32(n))
o=b+16
bL=int64(*_u16(a,uint32(o)))
if bJ^3275364211029340003|(bK^8388362703419435364)|(bL^28521)==0{goto az
}
bM= *_i64(a,uint32(b))
bN= *_i64(a,uint32(n))
bO=int64(*_u16(a,uint32(o)))
if bM^8458091574913364592|(bN^8386118574450632820)|(bO^28521)!=0{goto a
}
c=48
goto b
z:bG= *_i64(a,uint32(b))
bH= *_i64(a,uint32(b+8))
bI=int64(*_u16(a,uint32(b+16)))
if bG^7237123447387416169|(bH^7598466905525544553)|(bI^25454)!=0{goto a
}
c=42
goto b
az:c=24
goto b
w:p=0
q=Fn25551(m,l0,d,p,p)
a=m.M
aN=m.ExcPending
if aN!=0{goto aA
}
if q!=0{r=q
goto y
}
goto x
aA:return 0
}
func Fn25652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var i,a,j,e,k,l,f,c,n,o,p,q,g,r,s,t int32
var u,h,d int32
i=m.G0
a=i-80
m.G0=a
j= *(*int32)(unsafe.Add(b,uint32(l5)))
e= -1
k=Fn25628(m,a+12)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=e
goto b
}
if l3<=0{goto c
}
f=l3
c=l4
d:n= *(*int32)(unsafe.Add(b,uint32(c)))
o= *(*int32)(unsafe.Add(b,uint32(c+4)))
p=Fn25624(m,a+12,n,o)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
d=e
b:m.G0=a+80
return d
a:return 0
c:r=Fn25625(m,a+12,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{d=e
goto b
}
t=Fn25621(m,l0,j,a+16,64,l1,l2)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
h=0
g:d=h
goto b
e:g=f-1
if g!=0{f=g
c=c+8
goto d
}
goto c
f:h= -1
goto g
}
func Fn25655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var i,a,j,e,k,l,f,c,n,o,p,q,g,r,s,t int32
var u,h,d int32
i=m.G0
a=i-48
m.G0=a
j= *(*int32)(unsafe.Add(b,uint32(l5)))
e= -1
k=Fn25626(m,a+12)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=e
goto b
}
if l3<=0{goto c
}
f=l3
c=l4
d:n= *(*int32)(unsafe.Add(b,uint32(c)))
o= *(*int32)(unsafe.Add(b,uint32(c+4)))
p=Fn25624(m,a+12,n,o)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
d=e
b:m.G0=a+48
return d
a:return 0
c:r=Fn25625(m,a+12,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{d=e
goto b
}
t=Fn25621(m,l0,j,a+16,32,l1,l2)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
h=0
g:d=h
goto b
e:g=f-1
if g!=0{f=g
c=c+8
goto d
}
goto c
f:h= -1
goto g
}
func Fn25657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var i,a,j,e,k,l,f,c,n,o,p,q,g,r,s,t int32
var u,h,d int32
i=m.G0
a=i-48
m.G0=a
j= *(*int32)(unsafe.Add(b,uint32(l5)))
e= -1
k=Fn25623(m,a+12)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=e
goto b
}
if l3<=0{goto c
}
f=l3
c=l4
d:n= *(*int32)(unsafe.Add(b,uint32(c)))
o= *(*int32)(unsafe.Add(b,uint32(c+4)))
p=Fn25624(m,a+12,n,o)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
d=e
b:m.G0=a+48
return d
a:return 0
c:r=Fn25625(m,a+12,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{d=e
goto b
}
t=Fn25621(m,l0,j,a+16,20,l1,l2)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
h=0
g:d=h
goto b
e:g=f-1
if g!=0{f=g
c=c+8
goto d
}
goto c
f:h= -1
goto g
}
func Fn25956(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,c,d,i,j,e,k int32
if l2!=0{goto b
}
k= *_i32(a,uint32(l0))
Fn38023(m,k)
a=m.M
*_i64(a,uint32(l0))=0
c:return 0
b:f= *_i32(a,uint32(l0)+4)
if l2==f{goto d
}
if l2==0{goto e
}
h=Fn38022(m,l2)
a=m.M
b=h
f:if b==0{goto g
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
if uint32(c)<uint32(l2){goto h
}
d=l2
i:if d==0{goto a
}
i= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,i,d)
a:j= *_i32(a,uint32(l0))
Fn38023(m,j)
a=m.M
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=b
e=b
j:if l2==0{goto c
}
base.MemoryCopy(m,e,l1,l2)
return 0
d:g= *_i32(a,uint32(l0))
e=g
goto j
e:b=0
goto f
g:return 26
h:d=c
goto i
}
func Fn25961(m*base.Module,l0 int32){a:=m.M
var b,ax,h,ay,e,B,C,i,D,E,az,F,aA,aB,j,G int32
var aC,H,aD,I,J,k,K,L,aE,N,aF,aG,l,O,aH,n int32
var P,aI,Q,aJ,g,aK,o,R,aL,S,d,T,aM,p,aN,q int32
var U,V,W,r,X,aO,Y,aP,aQ,s,Z,aa,aR,c,aS,t int32
var aT,f,ab,ac,u,ad,ae,aU,af,aV,aW,v,ag,aX,ah,aY int32
var ai,aj,w,ak,al,aZ,am,a0,a1,x,an,a2,y,ao,a3,ap int32
var a4,aq,a5,ar,a6,z,as,A,at int32
var au,av,aw int64
b= *_i32(a,uint32(l0))
if b!=0{ax= *_i32(a,uint32(b)+8)
if ax!=0{h=0
for{ay= *_i32(a,uint32(b))
e= *_i32(a,uint32(ay+h<<2))
B=e+92
C= *_i32(a,uint32(e)+100)
if C!=0{i=24
D=C
E=0
for{az= *_i32(a,uint32(B))
F=az+i
aA= *_i32(a,uint32(F-20))
if aA!=0{Fn25955(m,F)
a=m.M
aB= *_i32(a,uint32(e)+100)
j=aB
}else{j=D
}
G=E+1
if uint32(G)<uint32(j){i=i+72
D=j
E=G
continue
}
break
break
}
}else{}
Fn26031(m,B)
a=m.M
Fn26031(m,e+108)
a=m.M
aC= *_i32(a,uint32(e)+132)
if aC!=0{Fn25955(m,e+124)
a=m.M
}else{}
Fn38023(m,e)
a=m.M
H=h+1
aD= *_i32(a,uint32(b)+8)
if uint32(H)<uint32(aD){h=H
continue
}
break
break
}
}else{}
Fn26031(m,b)
a=m.M
I=b+16
J= *_i32(a,uint32(b)+24)
if J!=0{k=24
K=J
L=0
for{aE= *_i32(a,uint32(I))
N=aE+k
aF= *_i32(a,uint32(N-20))
if aF!=0{Fn25955(m,N)
a=m.M
aG= *_i32(a,uint32(b)+24)
l=aG
}else{l=K
}
O=L+1
if uint32(O)<uint32(l){k=k+72
K=l
L=O
continue
}
break
break
}
}else{}
Fn26031(m,I)
a=m.M
Fn25955(m,b+32)
a=m.M
Fn26031(m,b- -64)
a=m.M
aH= *_i32(a,uint32(b)+56)
if aH!=0{n=8
P=0
for{aI= *_i32(a,uint32(b)+48)
Fn26031(m,aI+n)
a=m.M
Q=P+1
aJ= *_i32(a,uint32(b)+56)
if uint32(Q)<uint32(aJ){n=n+24
P=Q
continue
}
break
break
}
}else{}
Fn26031(m,b+48)
a=m.M
Fn38023(m,b)
a=m.M
}else{}
g=l0+4
aK= *_i32(a,uint32(l0)+12)
if aK!=0{o=68
R=0
for{aL= *_i32(a,uint32(g))
S=aL+o
d= *_i32(a,uint32(S-4))
if d!=0{Fn26031(m,d)
a=m.M
T=d+16
aM= *_i32(a,uint32(d)+24)
if aM!=0{p=0
for{aN= *_i32(a,uint32(T))
q=aN+p*20
U=q+4
V= *_i32(a,uint32(q)+12)
if V!=0{W=V
r=24
X=0
for{aO= *_i32(a,uint32(U))
Y=aO+r
aP= *_i32(a,uint32(Y-20))
if aP!=0{Fn25955(m,Y)
a=m.M
aQ= *_i32(a,uint32(q)+12)
s=aQ
}else{s=W
}
Z=X+1
if uint32(Z)<uint32(s){W=s
r=r+72
X=Z
continue
}
break
break
}
}else{}
Fn26031(m,U)
a=m.M
aa=p+1
aR= *_i32(a,uint32(d)+24)
if uint32(aa)<uint32(aR){p=aa
continue
}
break
break
}
}else{}
Fn26031(m,T)
a=m.M
Fn26031(m,d+32)
a=m.M
Fn26031(m,d+48)
a=m.M
Fn26031(m,d- -64)
a=m.M
Fn26031(m,d+80)
a=m.M
Fn38023(m,d)
a=m.M
}else{}
c= *_i32(a,uint32(S))
if c!=0{aS= *_i32(a,uint32(c)+8)
if aS!=0{t=0
for{aT= *_i32(a,uint32(c))
f= *_i32(a,uint32(aT+t<<2))
ab=f+92
ac= *_i32(a,uint32(f)+100)
if ac!=0{u=24
ad=ac
ae=0
for{aU= *_i32(a,uint32(ab))
af=aU+u
aV= *_i32(a,uint32(af-20))
if aV!=0{Fn25955(m,af)
a=m.M
aW= *_i32(a,uint32(f)+100)
v=aW
}else{v=ad
}
ag=ae+1
if uint32(ag)<uint32(v){u=u+72
ad=v
ae=ag
continue
}
break
break
}
}else{}
Fn26031(m,ab)
a=m.M
Fn26031(m,f+108)
a=m.M
aX= *_i32(a,uint32(f)+132)
if aX!=0{Fn25955(m,f+124)
a=m.M
}else{}
Fn38023(m,f)
a=m.M
ah=t+1
aY= *_i32(a,uint32(c)+8)
if uint32(ah)<uint32(aY){t=ah
continue
}
break
break
}
}else{}
Fn26031(m,c)
a=m.M
ai=c+16
aj= *_i32(a,uint32(c)+24)
if aj!=0{w=24
ak=aj
al=0
for{aZ= *_i32(a,uint32(ai))
am=aZ+w
a0= *_i32(a,uint32(am-20))
if a0!=0{Fn25955(m,am)
a=m.M
a1= *_i32(a,uint32(c)+24)
x=a1
}else{x=ak
}
an=al+1
if uint32(an)<uint32(x){w=w+72
ak=x
al=an
continue
}
break
break
}
}else{}
Fn26031(m,ai)
a=m.M
Fn25955(m,c+32)
a=m.M
Fn26031(m,c- -64)
a=m.M
a2= *_i32(a,uint32(c)+56)
if a2!=0{y=8
ao=0
for{a3= *_i32(a,uint32(c)+48)
Fn26031(m,a3+y)
a=m.M
ap=ao+1
a4= *_i32(a,uint32(c)+56)
if uint32(ap)<uint32(a4){y=y+24
ao=ap
continue
}
break
break
}
}else{}
Fn26031(m,c+48)
a=m.M
Fn38023(m,c)
a=m.M
}else{}
aq=R+1
a5= *_i32(a,uint32(l0)+12)
if uint32(aq)<uint32(a5){o=o+72
R=aq
continue
}
break
break
}
}else{}
ar= *_i32(a,uint32(g))
if ar!=0{Fn38023(m,ar)
a=m.M
}else{}
au=0
*_i64(a,uint32(g)+8)=au
*_i64(a,uint32(g))=au
Fn25962(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{return
}
z=l0+20
as= *_i32(a,uint32(z))
if as!=0{Fn38023(m,as)
a=m.M
}else{}
av=0
*_i64(a,uint32(z)+8)=av
*_i64(a,uint32(z))=av
A=l0+276
at= *_i32(a,uint32(A))
if at!=0{Fn38023(m,at)
a=m.M
}else{}
aw=0
*_i64(a,uint32(A)+8)=aw
*_i64(a,uint32(A))=aw
Fn38023(m,l0)
a=m.M
return
}
func Fn26025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,i,e,b,s,p,j,c,t,d,k,l,u,f,g,v int32
var n,w,x,q,r,y,z,h int32
o=26
i= *_i32(a,uint32(l0)+4)
if uint32(i^-1)<uint32(l1){h=o
goto a
}
e=l1+i
b= *_i32(a,uint32(l0))
s= *_i32(a,uint32(b)+4)
if uint32(s)<uint32(e){goto c
}
q=i
r=b
d:if l1!=0{goto e
}
f:z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=z+l1
h=0
a:return h
c:p=e&1048575
if p!=0{goto g
}
j=0
h:if uint32(j^-1)<uint32(e){h=o
goto a
}
c=j+e
t= *_i32(a,uint32(b)+4)
if c!=t{goto i
}
j:n=0
k:if n!=0{h=n
goto a
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
q=x
r=w
goto d
g:j=1048576-p
goto h
i:if c==0{goto l
}
d=Fn25953(m,c)
a=m.M
if d==0{goto m
}
k= *_i32(a,uint32(b)+4)
if k==0{f=c
g=d
goto b
}
if uint32(k)<uint32(c){goto n
}
l=c
o:if l==0{f=c
g=d
goto b
}
u= *_i32(a,uint32(b))
base.MemoryCopy(m,d,u,l)
f=c
g=d
b:v= *_i32(a,uint32(b))
Fn38023(m,v)
a=m.M
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=g
goto j
l:f=0
g=0
goto b
m:n=26
goto k
n:l=k
goto o
e:y= *_i32(a,uint32(r))
base.MemoryFill(m,y+q,int32(0),l1)
goto f
}
func Fn26051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Q,h,R,r,s,t,S,u,v,i,w,T,x,o,y,U int32
var V,W,X,Y,b,Z,z,A,j,B,aa,C,p,D,ab,ac int32
var ad,ae,af,c,E,ag,F,ah,ai,aj,k,l,G,ak,d,H int32
var al,am,an,ao,ap,aq,I,J,e,K,L,ar,as,N,at,O int32
var q,P,f,n,g int32
Q=m.G0
h=Q-16
m.G0=h
R=int32(*_u8(a,uint32(l2)+88))
if R&1!=0{goto g
}
h:g=0
a:m.G0=h+16
return g
g:if l4!=0{goto i
}
j:s=0
t=Fn26018(m,l0,8689029,s,-1,s,h+12)
a=m.M
if t!=0{g=t
goto a
}
S= *_i32(a,uint32(l2)+92)
u=26
v= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(v){b=u
goto c
}
i=v+4
w= *_i32(a,uint32(l0))
T= *_i32(a,uint32(w)+4)
if uint32(T)<uint32(i){goto k
}
l:U=Fn2322(m,S)
a=m.M
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V))
X= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(W+X))=U
Y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=Y+4
b=0
c:if b!=0{g=b
goto a
}
Z= *_i32(a,uint32(l2)+96)
z=26
A= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(A){c=z
goto d
}
j=A+4
B= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(B)+4)
if uint32(aa)<uint32(j){goto m
}
n:ab=Fn2322(m,Z)
a=m.M
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac))
ae= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ad+ae))=ab
af= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=af+4
c=0
d:if c!=0{g=c
goto a
}
E= *_i32(a,uint32(h)+12)
ag= *_i32(a,uint32(l0)+4)
F=ag-E
if 8<=uint32(F){goto o
}
k=29
p:if l4==0{n=k
goto e
}
if k!=0{n=k
goto e
}
l= *_i32(a,uint32(l4+16)+4)
G= *_i32(a,uint32(l4)+8)
if G!=0{goto q
}
r:e=Fn26029(m,l4)
a=m.M
if e==0{goto s
}
K=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(K){goto t
}
*_i32(a,uint32(e)+8)=l
L=K+1
*_u8(a,uint32(e))=uint8(L)
*_u8(a,uint32(l4)+36)=uint8(L)
ar= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e)+4)=ar
as= *_i32(a,uint32(l4)+28)
N=Fn26017(m,l1,as,l)
a=m.M
if N!=0{P=N
goto u
}
at=int32(*_u8(a,uint32(e)))
O=at
v:q=Fn26029(m,l3)
a=m.M
if q==0{goto w
}
*_i32(a,uint32(q)+4)=0
*_u8(a,uint32(q))=uint8(O)
P=0
u:f=P
b:n=f
e:if n!=0{g=n
goto a
}
goto h
i:r=l4+16
*_i64(a,uint32(r)+4)=0
*_i32(a,uint32(r))=l4+28
goto j
k:x=i&1048575
if x!=0{goto x
}
o=0
y:if uint32(o^-1)<uint32(i){b=u
goto c
}
y=Fn25954(m,w,i+o)
a=m.M
if y!=0{b=y
goto c
}
goto l
x:o=1048576-x
goto y
m:C=j&1048575
if C!=0{goto z
}
p=0
A:if uint32(p^-1)<uint32(j){c=z
goto d
}
D=Fn25954(m,B,j+p)
a=m.M
if D!=0{c=D
goto d
}
goto n
z:p=1048576-C
goto A
o:ah=Fn2322(m,F)
a=m.M
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai))
*_i32(a,uint32(aj+E))=ah
k=0
goto p
q:ak= *_i32(a,uint32(l4))
d=ak
H=G
B:al= *_i32(a,uint32(d+8))
if al!=l{goto f
}
am= *_i32(a,uint32(l1))
an= *_i32(a,uint32(am))
ao= *_i32(a,uint32(d+4))
ap= *_i32(a,uint32(l4)+28)
aq=Fn37983(m,an+ao,ap,l)
a=m.M
if aq!=0{goto f
}
I=int32(*_u8(a,uint32(d)))
if I!=0{O=I
goto v
}
f=29
goto b
f:J=H-1
if J!=0{d=d+12
H=J
goto B
}
goto r
s:f=26
goto b
t:f=24
goto b
w:f=26
goto b
}
func Fn26073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var e,f,b,g,a,c,h,i,j,d,k int32
e=31
f=l1>>(uint(e)%32)
b=l1^f-f
g=l0>>(uint(e)%32)
a=l0^g-g
switch l4-2{case 0:goto a
case 1:goto b
default:d=l4
}
c:if d==1{goto d
}
k=d
e:return k
f:return 0
a:if a==1{goto f
}
c=1
if l3*3==b{goto g
}
h=2
h:if l3==b{goto i
}
i=h
j:if b==1{goto k
}
j=i
l:d=j
goto c
b:if a<=l2<<1{goto a
}
if b<=l3<<1{goto a
}
return 3
g:h=c
goto h
i:i=c
goto j
k:j=c
goto l
d:k=base.B2i32(a!=l2)&base.B2i32(l2*3!=a)&base.B2i32(a!=1)
goto e
}
func Fn26525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var d,h,e,b,f,g,a,i,j int32
d=1
h=int32(*(*uint16)(unsafe.Add(c,uint32(l5+l3<<(uint(d)%32)-2))))
e=l0
b=0
for{if base.B2i32(l3==b)==0{f=0
g=int32(*(*uint8)(unsafe.Add(c,uint32(b+(l3+24792236)))))
a=f
for{if base.B2i32(a==l2<<(uint(d)%32))==0{i=int32(*(*uint16)(unsafe.Add(c,uint32(a+l4))))
j=int32(uint32(i*g+(h*((f-g)&255)+128))>>8)
*(*uint16)(unsafe.Add(c,uint32(e+a)))=uint16(j)
a=a+2
continue
}
break
break
}
e=e+l1<<(uint(d)%32)
b=b+1
continue
}
break
break
}
return
}
func Fn26781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,l,n,o,c,d,e,f,b,g,p,q,r,h,s int32
var i int32
j= *_i32(a,uint32(l0)+96)
if j<8{goto a
}
k= *_i32(a,uint32(l0)+92)
if k<8{goto a
}
l= *_i32(a,uint32(l3)+uint32(_consts[148]))
if l!=0{goto a
}
n=int32(*_i8(a,uint32(l2+l4+16)))
o= *_i32(a,uint32(l3)+uint32(_consts[149]))
c= *_i32(a,uint32(l0)+136)
d=0
e= *_i32(a,uint32(c))
if e== -1{b=d
goto b
}
f= *_i32(a,uint32(c)+4)
if f== -1{b=d
goto b
}
if e!=16384{b=1
goto b
}
b=base.B2i32(f!=16384)
b:if b!=0{goto a
}
g=l0+8
base.MemoryCopy(m,g,int32(24797592),int32(36))
p= *_i32(a,uint32(l1)+4)
if p==0{goto c
}
q=int32(*_u8(a,uint32(l4)+61))
if q!=0{goto c
}
i=l4+28
d:base.MemoryCopy(m,g,i,int32(36))
*_i32(a,uint32(l0))=1
a:return
c:r= *_i32(a,uint32(l1))
if r==0{goto a
}
h=o+n*36
s=int32(*_u8(a,uint32(h)+33))
if s!=0{goto a
}
i=h
goto d
}
func Fn26846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{var c,d,a,e,f,g,h,b,i,j,k,l,n,o,p,q int32
c=l8-8
d=l3-l6
a=31
e=d>>(uint(a)%32)
f=1
g=l4-l5
h=g>>(uint(a)%32)
b=base.I32_extend16_s(l0<<(uint(c)%32))
i=l7-l6
j=i>>(uint(a)%32)
k=l6-l5
l=k>>(uint(a)%32)
n=l2-l3
o=n>>(uint(a)%32)
p=l3-l4
q=p>>(uint(a)%32)
return 0-base.B2i32(int32(uint32(d^e-e)>>(uint(f)%32))+(g^h-h)<<(uint(f)%32)<=base.I32_extend16_s(l1<<(uint(c)%32)))&(base.B2i32(i^j-j<=b)&(base.B2i32(k^l-l<=b)&(base.B2i32(n^o-o<=b)&base.B2i32(p^q-q<=b))))
}
func Fn26917(m*base.Module,l0 int32)int32{a:=m.M
var g,h,f,d,b,i,e,c int32
var j,k int64
g= *_i32(a,uint32(l0)+24)
if g!=0{goto b
}
h=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(h)<19576{goto a
}
f=19576
d=Fn26112(m,f)
a=m.M
if d==0{goto a
}
base.MemoryFill(m,d,int32(0),f)
b=d
c:if b==0{goto d
}
*_i32(a,uint32(b)+364)=0
*_i32(a,uint32(b)+204)=1
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(l0)+24)=b
e= *_i32(a,uint32(l0)+20)
if e!=0{goto e
}
f: *_i32(a,uint32(b)+404)=1
c=0
*_i32(a,uint32(b)+uint32(_consts[150]))=c
*_i32(a,uint32(b)+396)=c
*_i32(a,uint32(b)+uint32(_consts[151]))=c
*_i64(a,uint32(b)+388)= -1
return c
b:return 0
a:b=0
goto c
d:return 2
e:j= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+200)=j
k= *_i64(a,uint32(e))
*_i64(a,uint32(b)+192)=k
*_i32(a,uint32(l0)+20)=b+192
goto f
}
func Fn26971(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,d,b,k,e,l,n,o,j,p,c int32
f= *_i32(a,uint32(l1)+8)
if f==0{goto a
}
g=1
h= *_i32(a,uint32(l0)+uint32(_consts[152]))
if h==0{c=g
goto b
}
i= *_i32(a,uint32(h)+16)
if i==0{c=g
goto b
}
d= *_i32(a,uint32(l1))
if d<0{goto a
}
b= *_i32(a,uint32(i))
k= *_i32(a,uint32(b)+uint32(_consts[153]))
if k<=d{goto a
}
e= *_i32(a,uint32(l1)+4)
if e<0{goto a
}
l= *_i32(a,uint32(b)+uint32(_consts[154]))
if l<=e{c=8
goto b
}
n= *_i32(a,uint32(b)+uint32(_consts[155]))
o= *_i32(a,uint32(b)+uint32(_consts[156]))
j=2
p= *_i32(a,uint32(n+o*d<<(uint(j)%32)+e<<(uint(j)%32)))
base.MemoryCopy(m,f,p,int32(160))
c=0
b:return c
a:return 8
}
func Fn26992(m*base.Module,l0 int32){a:=m.M
var b,h,i,j,k,c,e,f,g,l,d,n,o int32
b= *_i32(a,uint32(l0)+216)
h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=h
i= *_i32(a,uint32(l0)+532)
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+uint32(_consts[157]))= -1
*_i32(a,uint32(b)+36)=k
*_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+72)=i
c=1
e=b+40
for{if c!=8{f=0
if 7<uint32((c-1)&255){d=f
}else{g= *_i32(a,uint32(l0+c<<2+216))
if g== -1{d=f
}else{l= *_i32(a,uint32(l0+g<<2+396))
d=l
}
}
if d!=0{n= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e-32))=n
o= *_i32(a,uint32(d)+36)
*_i32(a,uint32(e))=o
}else{}
c=c+1
e=e+4
continue
}
break
break
}
return
}
func Fn27008(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,d,e,b,c,j,k,f,g,l,h,n int32
i=int32(*_u8(a,uint32(l0)+12))
d=1
e=i*(l2-d)
b=l0+92
c=e|e>>31+d
for{if c!=0{j= *_i32(a,uint32(b-68))
k= *_i32(a,uint32(b-72))
f=int32(*_u8(a,uint32(j+(l1<<2+24791040+k<<1))))
g=int32(*_u8(a,uint32(f)+uint32(_consts[158])))
if g!=0{l= *_i32(a,uint32(b-4))
base.MemoryFill(m,l,int32(0),g)
}else{}
h=int32(*_u8(a,uint32(f)+uint32(_consts[159])))
if h!=0{n= *_i32(a,uint32(b))
base.MemoryFill(m,n,int32(0),h)
}else{}
b=b+1336
c=c-1
continue
}
break
break
}
return
}
func Fn27036(m*base.Module,l0 int32){a:=m.M
var j,k,p,q,b,e,c,f,d,g,h,i,l,r,s,n int32
var o int32
j=int32(*_i16(a,uint32(l0)+22))
k= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+16)
e=p
f=j
g=8-j
i=q
b=e
c=f
d=g
h=i
for{if d<0{break
}
if uint32(k)<=uint32(b){break
}
l=8
r=int32(*_u8(a,uint32(b)))
e=b+1
f=c+l
g=d-l
i=int32(int64(r<<(uint(d)%32))^int64(h))
b=e
c=f
d=g
h=i
continue
break
}
if uint32(k)<=uint32(b){s= *_i32(a,uint32(l0)+4)
n=16384
*_i32(a,uint32(l0)+4)=s-base.I32_extend16_s(c)+n
o=n
}else{o=c
}
*_u16(a,uint32(l0)+22)=uint16(o)
*_i32(a,uint32(l0)+16)=h
*_i32(a,uint32(l0)+12)=b
return
}
func Fn27096(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,n,c,h,i,d,j,b,o,p,k,l,e,f,q int32
g= *_i32(a,uint32(l0)+uint32(_consts[160]))
if g!=0{goto b
}
c:c=0
*_i32(a,uint32(l0)+uint32(_consts[161]))=c
h=l1*21344
i=35
if uint64(2147418112-base.I64_extend_i32_u(i))<uint64(base.I64_extend_i32_u(h)){b=c
goto a
}
d=Fn38022(m,h+i)
a=m.M
if d==0{b=c
goto a
}
j=(d+35)& -32
*_i32(a,uint32(j-4))=d
b=j
a: *_i32(a,uint32(l0)+uint32(_consts[160]))=b
if b==0{goto d
}
e: *_i32(a,uint32(l0)+uint32(_consts[161]))=l1
k=0
if k<l1{goto f
}
l=k
g:e=l
f=21308
h:if e!=0{goto i
}
*_i32(a,uint32(l0)+uint32(_consts[163]))=0
return
b:n= *_i32(a,uint32(g-4))
Fn38023(m,n)
a=m.M
goto c
d:o= *_i32(a,uint32(l0)+uint32(_consts[162]))
Fn26098(m,o,2,9143650,0)
a=m.M
p=m.ExcPending
if p==0{goto e
}
return
f:l=l1
goto g
i:q= *_i32(a,uint32(l0)+uint32(_consts[160]))
base.MemoryFill(m,q+f,int32(0),int32(36))
e=e-1
f=f+21344
goto h
}
func Fn27185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{f:=m.M
var g,h,i,j,k,l,c,a,b,d,e,r,n,o,p,q int32
g=0
h= *(*int32)(unsafe.Add(f,uint32(l0)+uint32(_consts[164])))
if h==g{q=0
}else{i=0
if i<l3{j=l3
}else{j=i
}
k=0
if k<l2{l=l2
}else{l=k
}
c=2147483647
a=g
for{if a==j{q=c
break
}
b=c
d=l1+h
e=l
for{if e!=0{r= *(*int32)(unsafe.Add(f,uint32(l0)+484))
n=int32(*(*uint8)(unsafe.Add(f,uint32(d+a*r))))
if uint32(b)<uint32(n){o=b
}else{o=n
}
p=1
b=o
d=d+p
e=e-p
continue
}
break
break
}
c=b
a=a+1
continue
break
}
}
return q
}
func Fn27248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,h,c,d int32
if l0==0{goto c
}
b= *_i32(a,uint32(l2))
if b!=0{goto d
}
e:if l1!=b{goto f
}
g:if l1==0{goto a
}
g=Fn37990(m,l0,l1)
a=m.M
if g!=0{goto a
}
*_i32(a,uint32(l2))=l1
b:return 0
c:base.MemoryCopy(m,l3,int32(9454732),int32(42))
return 8
d:e=Fn37990(m,l0,b)
a=m.M
if e==0{goto b
}
goto e
f:if b!=0{goto h
}
i:goto g
h:f= *_i32(a,uint32(b-4))
Fn38023(m,f)
a=m.M
goto i
a:h=Fn37997(m,l0)
a=m.M
c=h+1
d=Fn26111(m,8,c)
a=m.M
if d==0{base.MemoryCopy(m,l3,int32(9449089),int32(50))
return 2
}
if c!=0{goto j
}
k: *_i32(a,uint32(l2))=d
goto b
j:base.MemoryCopy(m,d,l0,c)
goto k
}
func Fn27372(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,c,d,i,e,j,k,f,l,n,o,g int32
_=j
h=m.G0
b=h-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
c= *_i32(a,uint32(l1))
d=base.I32_div_s(c,int32(100))
if uint32(c-3200)<=4294963996{goto a
}
f=b+4
l=base.I32_rem_s(base.I32_extend16_s(c),int32(100))
*_u8(a,uint32(f+d)+468)=uint8(l)
n=Fn27249(m,l0,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
g=n
c:m.G0=b+592
return g
a:i= *_i32(a,uint32(l0)+2824)
*_i32(a,uint32(b))=d
e=i+51776
j=Fn37958(m,e,200,9104551,b)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0))=e
g=8
goto c
}
b:return 0
}
func Fn27377(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,l,d,e,n,o,f,p,q,b,g,h,i,j int64
c= *_i64(a,uint32(l0)+144)
k= *_i64(a,uint32(l0)+120)
l=base.I64_div_s(c*k,int64(1000))
*_i64(a,uint32(l1)+uint32(_consts[165]))=l
d= *_i64(a,uint32(l0)+136)
e= *_i64(a,uint32(l0)+128)
if e==0{n=base.I64_div_s(c,int64(8))
f=n
}else{o=base.I64_div_s(c*e,int64(1000))
f=o
}
*_i64(a,uint32(l1)+uint32(_consts[166]))=f
if d==0{p=base.I64_div_s(c,int64(8))
b=p
}else{q=base.I64_div_s(c*d,int64(1000))
b=q
}
*_i64(a,uint32(l1)+uint32(_consts[167]))=b
g= *_i64(a,uint32(l1)+uint32(_consts[168]))
if g<b{h=g
}else{h=b
}
*_i64(a,uint32(l1)+uint32(_consts[168]))=h
i= *_i64(a,uint32(l1)+uint32(_consts[169]))
if i<b{j=i
}else{j=b
}
*_i64(a,uint32(l1)+uint32(_consts[169]))=j
return
}
func Fn27419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,e,f,h,c,b,d,i,l,n,j,o,k int32
g=0
e= *_i32(a,uint32(l1))
if e==g{k=8
}else{f= *_i32(a,uint32(l0)+2824)
h= *_i32(a,uint32(f)+uint32(_consts[170]))
*_i32(a,uint32(e))=h
c=0
b=e+2004
d=f+7524
i=h
for{if i<=c{k=g
break
}
*_i32(a,uint32(b-2000))=c
l= *_i32(a,uint32(d))
*_i32(a,uint32(b-1000))=l
n= *_i32(a,uint32(d-6516))
*_i32(a,uint32(b))=n
j=4
o= *_i32(a,uint32(f)+uint32(_consts[170]))
c=c+1
b=b+j
d=d+j
i=o
continue
break
}
}
return k
}
func Fn27511(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,d,e,k,b,f,l,n int32
g= *_i32(a,uint32(l0)+uint32(_consts[171]))
h= *_i32(a,uint32(l1)+uint32(_consts[172]))
*_i32(a,uint32(l0)+uint32(_consts[171]))=g+h
i= *_i32(a,uint32(l0)+uint32(_consts[173]))
if i==0{}else{j=int32(*_u8(a,uint32(l0)+uint32(_consts[174])))
if j&1==0{}else{c= *_i32(a,uint32(l0)+uint32(_consts[175]))
d= *_i32(a,uint32(l1)+uint32(_consts[176]))
if d<c{e=c
}else{e=d
}
*_i32(a,uint32(l0)+uint32(_consts[175]))=e
}
}
k= *_i32(a,uint32(l0)+uint32(_consts[177]))
b=0
for{if b!=16{f=b+(k+1388)
l= *_i32(a,uint32(f))
n= *_i32(a,uint32(b+(l1+153168)))
*_i32(a,uint32(f))=l+n
b=b+4
continue
}
break
break
}
return
}
func Fn27710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var d,h,c,e,f,a,g,i,j,k,l,n int32
d=1
h=l4<<(uint(d)%32)
c=l0<<(uint(d)%32)
e=l1
f=0
for{if l3!=f{a=0
g=l4
for{if g!=0{i=int32(*(*uint8)(unsafe.Add(b,uint32(l5))))
j=int32(*(*uint16)(unsafe.Add(b,uint32(c+a))))
k=int32(*(*uint8)(unsafe.Add(b,uint32(l5)+1)))
l=int32(*(*uint16)(unsafe.Add(b,uint32(a+(c+2)))))
n=int32(uint32(i*j+k*l- -64)>>7)
*(*uint16)(unsafe.Add(b,uint32(e+a)))=uint16(n)
a=a+2
g=g-1
continue
}
break
break
}
c=c+(l2<<(uint(d)%32)-h)+a
e=e+h
f=f+1
continue
}
break
break
}
return
}
func Fn27711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){b:=m.M
var d,h,c,e,f,a,g,i,j,k,l,n int32
d=1
h=l5<<(uint(d)%32)
c=l0
e=l1
f=0
for{if base.B2i32(l4==f)==0{a=0
g=l5
for{if g!=0{i=int32(*(*uint8)(unsafe.Add(b,uint32(l6))))
j=int32(*(*uint16)(unsafe.Add(b,uint32(c+a))))
k=int32(*(*uint8)(unsafe.Add(b,uint32(l6)+1)))
l=int32(*(*uint16)(unsafe.Add(b,uint32(a+(c+l3<<(uint(d)%32))))))
n=int32(uint32(i*j+k*l- -64)>>7)
*(*uint16)(unsafe.Add(b,uint32(e+a)))=uint16(n)
a=a+2
g=g-1
continue
}
break
break
}
c=c+(l2<<(uint(d)%32)-h)+a
e=e+h
f=f+1
continue
}
break
break
}
return
}
func Fn27986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,E,g,q,r,d,s,V,W,X,Y,Z,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,aa,ab,ac int32
var y,ad,N,k,ae int32
var O int64
P=m.G0
b=P-24704
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+16384
o=0
for{if 65!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
q=b- -8192
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+E))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
t=1
u=128
v=l7
h=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(J+e)))
ab=int32(*_u16(a,uint32(e+I)))
ac=int32(uint32(L*aa+ab*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=64
ad=m.G0
N=16
k=ad-N
m.G0=k
Fn27713(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
O=int64(*_i32(a,uint32(k)+12))
ae= *_i32(a,uint32(l10))
m.G0=k+N
m.G0=b+24704
return ae-base.I32_wrap_i64(int64(uint64(O*O)>>12))
}
func Fn27987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-24704
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+16384
o=0
for{if 65!=o{c=0
p=64
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
q=b- -8192
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
t=1
u=128
v=l7
h=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=64
af=m.G0
N=16
k=af-N
m.G0=k
Fn27715(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>12)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+24704
return O
}
func Fn27988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-24704
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+16384
o=0
for{if 65!=o{c=0
p=64
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=64
C=l3<<1
D=0
E=128
g=b+16384
q=b- -8192
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=64
t=1
u=128
v=l7
h=int32(uint32(b- -8192)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=64
af=m.G0
N=16
k=af-N
m.G0=k
Fn27717(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>12)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+24704
return O
}
func Fn27989(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,q int32
var B,C,g,r,s,d,t,T,U,V,W,X,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-49280
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 129!=o{c=0
p=64
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(n+c))=uint16(S)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
q=128
B=l3<<1
C=0
g=b+32768
r=b+16384
s=C
for{if base.B2i32(q==s)==0{d=0
t=64
for{if t!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[178])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[179])))
W=int32(*_u16(a,uint32(d+(g+q))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(r+d))=uint16(X)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=128
w=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==128)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+w)))
Y=int32(*_u16(a,uint32(G+e)))
Z=int32(*_u16(a,uint32(e+F)))
aa=int32(uint32(I*Y+Z*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(aa)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=64
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,128,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+49280
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>13))
}
func Fn27990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-49280
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 129!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
q=128
B=l3<<1
C=0
g=b+32768
r=b+16384
s=C
for{if base.B2i32(q==s)==0{d=0
t=64
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+q))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Z)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=128
w=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==128)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=64
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,128,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>13)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+49280
return L
}
func Fn27991(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-49280
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=128
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 129!=o{c=0
p=64
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
q=128
B=l3<<1
C=0
g=b+32768
r=b+16384
s=C
for{if base.B2i32(q==s)==0{d=0
t=64
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+q))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Z)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+q
s=s+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
u=1
v=128
w=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==128)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==64)==0{I=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
w=w+l8
h=v+h
i=i+v
x=x+1
y=y+v
continue
}
break
break
}
J=64
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,128,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>13)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+49280
return L
}
func Fn27992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,y,z,f,n,o,c,p,O,P,Q,R,S,A int32
var B,C,g,q,r,d,s,T,U,V,W,X,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-49408
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=256
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 65!=o{c=0
p=128
for{if p!=0{O=int32(*_u8(a,uint32(y)+uint32(_consts[178])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[179])))
R=int32(*_u16(a,uint32(c+(f+2))))
S=int32(uint32(O*P+Q*R- -64)>>7)
*_u16(a,uint32(n+c))=uint16(S)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
q=b+16384
r=B
for{if base.B2i32(64==r)==0{d=0
s=128
for{if s!=0{T=int32(*_u8(a,uint32(A)+uint32(_consts[178])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(A)+uint32(_consts[179])))
W=int32(*_u16(a,uint32(d+(g+C))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(q+d))=uint16(X)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=256
v=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==128)==0{I=int32(*_u8(a,uint32(j+v)))
Y=int32(*_u16(a,uint32(G+e)))
Z=int32(*_u16(a,uint32(e+F)))
aa=int32(uint32(I*Y+Z*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(aa)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=128
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+49408
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>13))
}
func Fn27993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-49408
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=256
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 65!=o{c=0
p=128
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
q=b+16384
r=B
for{if base.B2i32(64==r)==0{d=0
s=128
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+C))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=256
v=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==128)==0{I=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=128
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>13)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+49408
return L
}
func Fn27994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-49408
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=256
f=l0<<(uint(l)%32)
n=b+32768
o=0
for{if 65!=o{c=0
p=128
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-z)+c
n=n+z
o=o+1
continue
}
break
break
}
A=l3<<1
B=0
C=256
g=b+32768
q=b+16384
r=B
for{if base.B2i32(64==r)==0{d=0
s=128
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+C))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+B+d
q=q+C
r=r+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
t=1
u=256
v=l7
h=int32(uint32(b+16384)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==128)==0{I=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(G+e)))
ab=int32(*_u16(a,uint32(e+F)))
ac=int32(uint32(I*aa+ab*(64-I)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
J=128
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>13)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+49408
return L
}
func Fn27995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,E,g,q,r,d,s,V,W,X,Y,Z,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,aa,ab,ac int32
var y,ad,N,k,ae int32
var O int64
P=m.G0
b=P-98560
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=256
f=l0<<(uint(l)%32)
n=b+65536
o=0
for{if 129!=o{c=0
p=128
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
T=int32(*_u16(a,uint32(c+(f+2))))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u16(a,uint32(n+c))=uint16(U)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
q=b+32768
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
Y=int32(*_u16(a,uint32(d+(g+E))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
t=1
u=256
v=l7
h=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(J+e)))
ab=int32(*_u16(a,uint32(e+I)))
ac=int32(uint32(L*aa+ab*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ac)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=128
ad=m.G0
N=16
k=ad-N
m.G0=k
Fn27713(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
O=int64(*_i32(a,uint32(k)+12))
ae= *_i32(a,uint32(l10))
m.G0=k+N
m.G0=b+98560
return ae-base.I32_wrap_i64(int64(uint64(O*O)>>14))
}
func Fn27996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-98560
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=256
f=l0<<(uint(l)%32)
n=b+65536
o=0
for{if 129!=o{c=0
p=128
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
q=b+32768
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
t=1
u=256
v=l7
h=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=128
af=m.G0
N=16
k=af-N
m.G0=k
Fn27715(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>14)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+98560
return O
}
func Fn27997(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-98560
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=256
f=l0<<(uint(l)%32)
n=b+65536
o=0
for{if 129!=o{c=0
p=128
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[178])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[179])))
V=int32(*_u16(a,uint32(c+(f+2))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(n+c))=uint16(W)
c=c+2
p=p-1
continue
}
break
break
}
f=f+(l1<<(uint(l)%32)-A)+c
n=n+A
o=o+1
continue
}
break
break
}
B=128
C=l3<<1
D=0
E=256
g=b+65536
q=b+32768
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[178])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[179])))
aa=int32(*_u16(a,uint32(d+(g+E))))
ab=int32(uint32(X*Y+Z*aa- -64)>>7)
*_u16(a,uint32(q+d))=uint16(ab)
d=d+2
s=s-1
continue
}
break
break
}
g=g+D+d
q=q+E
r=r+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=128
t=1
u=256
v=l7
h=int32(uint32(b+32768)>>(uint(F)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=G<<(uint(t)%32)
for{if base.B2i32(w==H)==0{if l9!=0{I=h
}else{I=i
}
if l9!=0{J=i
}else{J=h
}
K=0
e=K
j=K
for{if base.B2i32(j==H)==0{L=int32(*_u8(a,uint32(j+v)))
ac=int32(*_u16(a,uint32(J+e)))
ad=int32(*_u16(a,uint32(e+I)))
ae=int32(uint32(L*ac+ad*(64-L)+32)>>6)
*_u16(a,uint32(e+x))=uint16(ae)
e=e+2
j=j+1
continue
}
break
break
}
v=v+l8
h=u+h
i=i+u
w=w+1
x=x+u
continue
}
break
break
}
y=128
af=m.G0
N=16
k=af-N
m.G0=k
Fn27717(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>14)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+98560
return O
}
func Fn28429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{b:=m.M
var j,c,d,e,f,g,h,i,a,o,k,p,q,l,n int32
j=0
c=l0
d=l2
e=l4
f=l6
g=j
h=j
for{if base.B2i32(l9==h)==0{i=g
a=0
for{if base.B2i32(l8==a)==0{o=int32(*(*uint8)(unsafe.Add(b,uint32(e+a))))
k=int32(*(*uint8)(unsafe.Add(b,uint32(f+a))))
p=int32(*(*uint8)(unsafe.Add(b,uint32(d+a))))
q=int32(*(*uint8)(unsafe.Add(b,uint32(c+a))))
l=((o*(64-k)+p*k)<<10+32768)>>16-q
n=l>>31
i=i+(l^n-n)
a=a+1
continue
}
break
break
}
c=c+l1
d=d+l3
e=e+l5
f=f+l7
g=i
h=h+1
continue
}
break
break
}
return g
}
func Fn28573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{r:=m.M
var k,a,b,c,d,q int64
var e,l,n,o,p,f,g,h,i,j int32
k=0
e=0
if e<l3{l=l3
}else{l=e
}
n=0
if n<l2{o=l2
}else{o=n
}
p=1
a=k
f=e
g=l0<<(uint(p)%32)
b=k
for{if base.B2i32(f==l)==0{h=g
i=o
c=a
d=b
for{if i!=0{j=int32(*(*uint16)(unsafe.Add(r,uint32(h))))
h=h+2
i=i-1
c=c+base.I64_extend_i32_u(j)
d=d+base.I64_extend_i32_u(j*j)
continue
}
break
break
}
a=c
f=f+1
g=g+l1<<(uint(p)%32)
b=d
continue
}
break
break
}
q=base.I64_div_u_s(a*a,base.I64_extend_i32_s(l2*l3))
return b-q
}
func Fn29091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,d,e,l,n,o,p,q,r int32
f= *_i32(a,uint32(l0)+uint32(_consts[180]))
g= *_i32(a,uint32(l0)+uint32(_consts[181]))
Fn29490(m,l0,1,f,g)
a=m.M
h= *_i32(a,uint32(l0)+uint32(_consts[182]))
if l3<l2{b=l2
}else{b=l3
}
i= *_i32(a,uint32(l0)+uint32(_consts[180]))
j= *_i32(a,uint32(l0)+uint32(_consts[181]))
k=Fn29492(m,l0,h,l4,b,i,j)
a=m.M
c=k
d=0
for{if l1<=c{break
}
if 9<uint32(d){break
}
e=1
l= *_i32(a,uint32(l0)+uint32(_consts[180]))
n= *_i32(a,uint32(l0)+uint32(_consts[181]))
Fn29490(m,l0,e,l,n)
a=m.M
o= *_i32(a,uint32(l0)+uint32(_consts[182]))
p= *_i32(a,uint32(l0)+uint32(_consts[180]))
q= *_i32(a,uint32(l0)+uint32(_consts[181]))
r=Fn29492(m,l0,o,l4,b,p,q)
a=m.M
c=r
d=d+e
continue
break
}
return c
}
func Fn29197(m*base.Module,l0 float64,l1 int32){c:=m.M
var a,d,b,e float64
a=base.F64_mul(l0,l0)
d=float64(-0.5)
b=base.F64_mul(l0,a)
e=float64(0.5)
*(*float64)(unsafe.Add(c,uint32(l1)+24))=base.F64_add(base.F64_mul(a,d),base.F64_mul(b,e))
*(*float64)(unsafe.Add(c,uint32(l1)+16))=base.F64_add(base.F64_mul(b,float64(-1.5)),base.F64_add(base.F64_mul(l0,e),base.F64_add(a,a)))
*(*float64)(unsafe.Add(c,uint32(l1)+8))=base.F64_add(base.F64_mul(b,float64(1.5)),base.F64_add(base.F64_mul(a,float64(-2.5)),float64(1)))
*(*float64)(unsafe.Add(c,uint32(l1)))=base.F64_add(base.F64_mul(b,d),base.F64_add(base.F64_mul(l0,d),a))
return
}
func Fn29278(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,c,y,h,i,z,j,A,k,B,C,l,D,n,E,o int32
var F,p,e,G,d,q,H,I,r,J,f,s,t,u,K,L int32
var g,v,w,N,b int32
var O int64
x=m.G0
c=x-16
m.G0=c
y= *_i32(a,uint32(l0)+4)
h=int32(*_i16(a,uint32(l1)))
i=3
z=h<<(uint(i)%32)
*_u16(a,uint32(c)+12)=uint16(z)
j=int32(*_i16(a,uint32(l1)+2))
A=j<<(uint(i)%32)
*_u16(a,uint32(c)+14)=uint16(A)
k= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(k))
C= *_i32(a,uint32(k)+16)
l= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l))
n= *_i32(a,uint32(l)+16)
E= *_i32(a,uint32(y)+12)
o=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,B,C,j+(D+h*n),n,l2+8)
a=m.M
F=m.ExcPending
if F!=0{return 0
}
*_i32(a,uint32(l2)+4)=o
p=c+12
e=l0+100
G=m.G0
d=G-16
m.G0=d
q=int32(*_u8(a,uint32(e)+8))
if q==4{b=0
}else{O=int64(*_i32(a,uint32(e)+24))
H= *_i32(a,uint32(e)+12)
I=int32(*_u16(a,uint32(p)+2))
r= *_i32(a,uint32(e))
J=int32(*_u16(a,uint32(r)+2))
f=I-J
*_u16(a,uint32(d)+14)=uint16(f)
s=15
t=base.I32_extend16_s(f)>>(uint(s)%32)
u=f^t-t
K=int32(*_u16(a,uint32(p)))
L=int32(*_u16(a,uint32(r)))
g=K-L
*_u16(a,uint32(d)+12)=uint16(g)
v=base.I32_extend16_s(g)>>(uint(s)%32)
w=g^v-v
switch q{case 0:N=Fn29264(m,d+12,H,l0+116)
a=m.M
b=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(N)*O- -8192)>>14))
case 1:b=(base.I32_extend16_s(u)+base.I32_extend16_s(w))>>2
default:b=0
case 3:b=(base.I32_extend16_s(u)+base.I32_extend16_s(w))>>3
}
}
m.G0=d+16
*_i32(a,uint32(l2))=b
m.G0=c+16
return b+o
}
func Fn29416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,l,d,n,o,p,b,e,f,q,g,h,i,j,r,k int32
c=510-l3<<1
if c<=254{l=base.I32_div_s(c,int32(255))
d=l*3
}else{d=3
}
if l2==0{n=int32(*_u8(a,uint32(l0)))
b=base.B2i32(n==l1)
}else{if l1==1{o= *_i32(a,uint32(l2))
b=o
}else{p= *_i32(a,uint32(l2)+4)
b=p
}
}
e=l0+104
f= *_i32(a,uint32(e+l4<<2))
if f!=0{q=int32(*_u8(a,uint32(f)))
g=0
i=base.B2i32(q==g)+base.B2i32(b!=g)
}else{if b!=0{h=2
}else{h=1
}
i=h
}
j= *_i32(a,uint32(e+l5<<2))
if j!=0{r=int32(*_u8(a,uint32(j)))
k=base.B2i32(r==0)
}else{k=1
}
return base.B2i32(d<=k+i)
}
func Fn29451(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,b,B,n,C,o,p,D,E,h,q,r,d,s int32
var f,i,e,F,t,G,H,j,I,u,v,J,w,x,g,k int32
var y,K,L,z int32
l=0
A=m.G0
c=A-16
m.G0=c
*_i32(a,uint32(c)+12)=l
b=l
a:B= *_i32(a,uint32(l1))
if!(b<B){m.G0=c+16
return
}
if b<=0{goto b
}
n=l0+b*56
C= *_i32(a,uint32(n-8))
o= *_i32(a,uint32(n)+48)
if C!=o{goto b
}
if o!=2{goto e
}
b:p=l0+b*56
D= *_i32(a,uint32(p)+4)
E= *_i32(a,uint32(p))
if E<=D{goto f
}
e:h=c+12
q= *_i32(a,uint32(l1))
if q==1{goto g
}
r=1
d= *_i32(a,uint32(h))
if d!=q-r{goto h
}
s=0
i:if d!=0{goto j
}
f=1
k:if f==2{goto l
}
i=r
m:e=l0+d*56
switch f-1{case 0:goto n
case 1:goto o
default:}
F= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e-52))=F
j=d
c: *_i32(a,uint32(h))=j
I= *_i32(a,uint32(l1))
u=I-i
*_i32(a,uint32(l1))=u
v=56
J= *_i32(a,uint32(h))
w=J-base.B2i32(f==1)
x=u
g=l0+w*v
k=w
p:if x<=k{goto d
}
y=56
base.MemoryCopy(m,g,g+i*v,y)
K= *_i32(a,uint32(l1))
x=K
g=g+y
k=k+1
goto p
f:z=b+1
*_i32(a,uint32(c)+12)=z
b=z
goto a
q:L= *_i32(a,uint32(c)+12)
b=L
goto a
d:goto q
g: *_i32(a,uint32(l1))=0
goto d
h:s=0
goto i
j:f=s
goto k
l:i=2
goto m
o:H= *_i32(a,uint32(e+60))
*_i32(a,uint32(e-52))=H
j=d
goto c
n:t=d+1
G= *_i32(a,uint32(e))
*_i32(a,uint32(l0+t*56))=G
j=t
goto c
}
func Fn29654(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,Y,Z,aa,ab,ac,d,j,k,ad,ae,l,n,o,p int32
var q,r,s,t,u,e,af,f,g,h,i,ag,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,I,J,K,ah,L,N,O int32
var P,Q,R,S,T,U,V,W,ai,X int32
var aj,ak int64
b= *_i32(a,uint32(l0)+44)
c= *_i32(a,uint32(l0)+28)
Y= *_i32(a,uint32(l0)+52)
Z= *_i32(a,uint32(l2)+20)
aa= *_i32(a,uint32(l2)+16)
ab= *_i32(a,uint32(l0)+4048)
ac= *_i32(a,uint32(ab))
d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1)+124)=d
aj= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+116)=aj
ak= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+108)=ak
j=l1+84
k=ac+20
ad=int32(*_u8(a,uint32(l0)+132))
ae=int32(*_u8(a,uint32(l0)+133))
l=25579136
n=int32(*_u8(a,uint32(k)))
if n!=4{goto b
}
o=l
c:if 5<=ae{goto d
}
p=o
e:q=25579136
r=int32(*_u8(a,uint32(k)+2))
if r!=4{goto f
}
s=q
g:if 5<=ad{goto h
}
t=s
i: *_i32(a,uint32(j)+4)=p+n<<3
*_i32(a,uint32(j))=t+r<<3
u=10
e=Y+d*(Z>>(uint(u)%32))+aa>>(uint(u)%32)
af= *_i32(a,uint32(l1))
switch af{case 0:goto j
case 1:goto k
default:}
a:return
b:o=25577728
goto c
d:p=l
goto e
f:s=25577728
goto g
h:t=q
goto i
k:K=l1+8
ah= *_i32(a,uint32(l1)+140)
L= *_i32(a,uint32(l1)+112)
N= *_i32(a,uint32(l1)+116)
O= *_i32(a,uint32(l1)+120)
P= *_i32(a,uint32(l1)+124)
Q= *_i32(a,uint32(l1)+104)
R= *_i32(a,uint32(l1)+100)
S= *_i32(a,uint32(l1)+92)
T= *_i32(a,uint32(l1)+96)
U= *_i32(a,uint32(l1)+128)
V= *_i32(a,uint32(l1)+132)
W=l1+44
ai= *_i32(a,uint32(l1)+144)
if ai!=0{goto l
}
Fn26224(m,K,L,N,O,P,c,Q,R,S,T,b,U,V,W)
a=m.M
m:goto a
j:f=l1+84
g=l1+44
h= *_i32(a,uint32(l1)+96)
i= *_i32(a,uint32(l1)+92)
ag= *_i32(a,uint32(l1)+144)
if ag!=0{goto n
}
D= *_i32(a,uint32(l2)+12)
E= *_i32(a,uint32(l2)+8)
F= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2))
H=1024
if base.B2i32(G==H)&base.B2i32(F==H)==0{goto o
}
I=6
J=16
Fn26153(m,e,d,c,b,i,h,f,E>>(uint(I)%32),J,D>>(uint(I)%32),J,0,g)
a=m.M
goto a
n:v= *_i32(a,uint32(l2)+12)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l1)+140)
z= *_i32(a,uint32(l2))
A=1024
if base.B2i32(z==A)&base.B2i32(x==A)!=0{B=6
C=16
Fn26154(m,e,d,c,b,i,h,f,w>>(uint(B)%32),C,v>>(uint(B)%32),C,0,g,y)
a=m.M
goto a
}
Fn26154(m,e,d,c,b,i,h,f,w,z,v,x,1,g,y)
a=m.M
goto a
o:Fn26153(m,e,d,c,b,i,h,f,E,G,D,F,1,g)
a=m.M
goto a
l:X=1
Fn26223(m,K,L<<(uint(X)%32),N,O,P,c<<(uint(X)%32),Q,R,S,T,b,U,V,ah,W)
a=m.M
goto m
}
func Fn29718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var a,j,k,l,c,d,n,e,f,g,h,o int32
var p,q,i,r int64
a=0
p=0
*(*int64)(unsafe.Add(b,uint32(l5)))=p
*(*int32)(unsafe.Add(b,uint32(l4)))=a
if a<l3{j=l3
}else{j=a
}
k=0
if k<l2{l=l2
}else{l=k
}
c=l0
d=a
q=p
n=a
for{if d==j{break
}
e=c
f=l
i=q
g=n
for{if f!=0{h=int32(*(*int16)(unsafe.Add(b,uint32(e))))
o=g+h
*(*int32)(unsafe.Add(b,uint32(l4)))=o
r=i+base.I64_extend_i32_u(h*h)
*(*int64)(unsafe.Add(b,uint32(l5)))=r
e=e+2
f=f-1
i=r
g=o
continue
}
break
break
}
c=c+l1<<1
d=d+1
q=i
n=g
continue
break
}
return
}
func Fn29899(m*base.Module,l0 int32){a:=m.M
var f,b,g,e,c,d,h,i,j,k int32
f=int32(*_u8(a,uint32(l0)+63))
b=2
g=f+b
e=int32(*_u8(a,uint32(l0)+95))
c=1
d=16843009
*_i32(a,uint32(l0)+96)=int32(uint32(g+e+e<<(uint(c)%32))>>(uint(b)%32))*d
h=int32(*_u8(a,uint32(l0)+31))
i=h+b
*_i32(a,uint32(l0)+64)=int32(uint32(e+(i+f<<(uint(c)%32)))>>(uint(b)%32))*d
j=int32(*_u8(a,uint32(l0-c)))
*_i32(a,uint32(l0)+32)=int32(uint32(g+j+h<<(uint(c)%32))>>(uint(b)%32))*d
k=int32(*_u8(a,uint32(l0-33)))
*_i32(a,uint32(l0))=int32(uint32(i+k+j<<(uint(c)%32))>>(uint(b)%32))*d
return
}
func Fn29950(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,c,f,l,g,h,n,i,e,j,k,o int32
d=0
if l2<=d{goto a
}
if l2!=1{goto b
}
j=d
c:k=j<<2
o= *_i32(a,uint32(l0+k))
*_i32(a,uint32(l3+k))=o-16777216
a:return
b:b=l0
c=l3
f=d
d:l= *_i32(a,uint32(b))
g=16777216
*_i32(a,uint32(c))=l-g
h=4
n= *_i32(a,uint32(b+h))
*_i32(a,uint32(c+h))=n-g
i=8
e=f+2
if l2&2147483646!=e{b=b+i
c=c+i
f=e
goto d
}
if l2&1==0{goto a
}
j=e
goto c
}
func Fn29999(m*base.Module,l0 int32,l1 float32)int32{a:=m.M
var d,e int64
var b,j,k,l,n,o,p,q,r,s,f,g,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,c,h int32
var i,I float32
if l0!=0{d=0
*_i64(a,uint32(l0)+16)=d
*_f32(a,uint32(l0)+4)=l1
*_i64(a,uint32(l0)+32)=60
*_i64(a,uint32(l0)+8)=4
e=429496729600
*_i64(a,uint32(l0)+108)=e
*_i64(a,uint32(l0)+24)=214748364804
*_i64(a,uint32(l0)+64)=d
*_i64(a,uint32(l0)+72)=d
*_i64(a,uint32(l0)+40)=1
*_i64(a,uint32(l0)+56)=4294967396
*_i64(a,uint32(l0)+48)=4294967297
b=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+88)=e
*_i64(a,uint32(l0)+80)=d
*_i32(a,uint32(l0)+104)=b
if l0==b{c=b
}else{i= *_f32(a,uint32(l0)+4)
if base.F32_lt(i,float32(0))!=0{c=b
}else{if base.F32_gt(i,float32(100))!=0{c=b
}else{j= *_i32(a,uint32(l0)+16)
if j<0{c=b
}else{I= *_f32(a,uint32(l0)+20)
if base.F32_lt(I,float32(0))!=0{c=b
}else{k= *_i32(a,uint32(l0)+8)
if 6<uint32(k){c=b
}else{l= *_i32(a,uint32(l0)+24)
if uint32(l-5)<4294967292{c=b
}else{n= *_i32(a,uint32(l0)+28)
if 100<uint32(n){c=b
}else{o= *_i32(a,uint32(l0)+32)
if 100<uint32(o){c=b
}else{p= *_i32(a,uint32(l0)+36)
if 7<uint32(p){c=b
}else{q= *_i32(a,uint32(l0)+40)
if 1<uint32(q){c=b
}else{r= *_i32(a,uint32(l0)+44)
if 1<uint32(r){c=b
}else{s= *_i32(a,uint32(l0)+60)
if uint32(s-11)<4294967286{c=b
}else{f= *_i32(a,uint32(l0)+108)
if f<0{c=b
}else{g= *_i32(a,uint32(l0)+112)
if 100<g{c=b
}else{if g<f{c=b
}else{t= *_i32(a,uint32(l0)+64)
if 1<uint32(t){c=b
}else{u= *_i32(a,uint32(l0)+68)
if 7<uint32(u){c=b
}else{v= *_i32(a,uint32(l0)+72)
if 3<uint32(v){c=b
}else{w= *_i32(a,uint32(l0)+76)
if 100<uint32(w){c=b
}else{x= *_i32(a,uint32(l0)+48)
if x<0{c=b
}else{y= *_i32(a,uint32(l0)+52)
if y<0{c=b
}else{z= *_i32(a,uint32(l0)+56)
if 100<uint32(z){c=b
}else{A= *_i32(a,uint32(l0))
if 1<uint32(A){c=b
}else{B= *_i32(a,uint32(l0)+92)
if 100<uint32(B){c=b
}else{C= *_i32(a,uint32(l0)+12)
if 3<uint32(C){c=b
}else{D= *_i32(a,uint32(l0)+80)
if 1<uint32(D){c=b
}else{E= *_i32(a,uint32(l0)+84)
if 1<uint32(E){c=b
}else{F= *_i32(a,uint32(l0)+88)
if 1<uint32(F){c=b
}else{G= *_i32(a,uint32(l0)+96)
if 1<uint32(G){c=b
}else{H= *_i32(a,uint32(l0)+104)
c=base.B2i32(uint32(H)<2)
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
h=c
}else{h=0
}
return h
}
func Fn30014(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,h,i,q,j,r,k,s,t,l,d,e,f,n int32
var u,v,o,p int32
b=0
if l2<=b{goto a
}
if l2!=1{goto b
}
f=b
n=b
c:u=int32(*_u8(a,uint32(l0+f)))
v=int32(*_u8(a,uint32(l1+f)))
o=u-v
p=o*o+n
d:return p
a:return 0
b:c=b
g=b
e:h=l0+c
i=1
q=int32(*_u8(a,uint32(h+i)))
j=l1+c
r=int32(*_u8(a,uint32(j+i)))
k=q-r
s=int32(*_u8(a,uint32(h)))
t=int32(*_u8(a,uint32(j)))
l=s-t
d=k*k+(l*l+g)
e=c+2
if l2&2147483646!=e{c=e
g=d
goto e
}
if l2&1==0{p=d
goto d
}
f=e
n=d
goto c
}
func Fn30070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){e:=m.M
var a,b,f,c,d,g,h,i,n,j,k,l int32
if l3<=0{}else{if l2<=0{}else{a=l0
b=l3
for{f=l2
c=a
for{d= *(*int32)(unsafe.Add(e,uint32(c)))
g=24
h=5
i=l6+(d-(int32(uint32(d<<16>>(uint(g)%32)*base.I32_extend8_s(l4))>>(uint(h)%32))+int32(uint32(d<<8>>(uint(g)%32)*base.I32_extend8_s(l5))>>(uint(h)%32))))&255<<2
n= *(*int32)(unsafe.Add(e,uint32(i)))
j=1
*(*int32)(unsafe.Add(e,uint32(i)))=n+j
k=f-j
if k!=0{f=k
c=c+4
continue
}
break
break
}
l=1
if l<b{a=a+l1<<2
b=b-l
continue
}
break
break
}
}
}
return
}
func Fn30083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,c,f,l,g,h,n,i,e,j,k,o int32
d=0
if l2<=d{goto a
}
if l2!=1{goto b
}
j=d
c:k=j<<2
o= *_i32(a,uint32(l0+k))
*_i32(a,uint32(l3+k))=o+16777216
a:return
b:b=l0
c=l3
f=d
d:l= *_i32(a,uint32(b))
g=16777216
*_i32(a,uint32(c))=l+g
h=4
n= *_i32(a,uint32(b+h))
*_i32(a,uint32(c+h))=n+g
i=8
e=f+2
if l2&2147483646!=e{b=b+i
c=c+i
f=e
goto d
}
if l2&1==0{goto a
}
j=e
goto c
}
func Fn30113(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,d,c,f,g int32
var b int64
*_i32(a,uint32(l0)+3236)=l1
e= *_i32(a,uint32(l0))
d=4432
if l1<=0{c=d
}else{c=int32(int64(int32(4)<<(uint(l1)%32))+int64(d))
}
if c!=0{base.MemoryFill(m,l0,int32(0),c)
}else{}
*_i32(a,uint32(l0))=e
*_i32(a,uint32(l0)+3236)=l1
f=65535
*_u16(a,uint32(l0)+3248)=uint16(f)
*_i64(a,uint32(l0)+3240)= -1
*_i32(a,uint32(l0)+3304)=16843009
g=1
*_u8(a,uint32(l0)+3308)=uint8(g)
b=0
*_i64(a,uint32(l0)+3256)=b
*_i64(a,uint32(l0)+3264)=b
*_i64(a,uint32(l0)+3272)=b
*_i64(a,uint32(l0)+3280)=b
*_i64(a,uint32(l0)+3288)=b
*_i64(a,uint32(l0)+3296)=b
return
}
func Fn30117(m*base.Module,l0 int32)int64{a:=m.M
var k,b,c,d,e,l,f,n,g,o,h,p,i,j,q,r int32
var s,t,u,v,w,x int32
var y,z,A,B,C int64
k= *_i32(a,uint32(l0))
b=280
c= *_i32(a,uint32(l0)+3236)
if c<=0{goto b
}
d=int32(int64(int32(1)<<(uint(c)%32))+int64(b))
c:e=0
y=Fn30118(m,k,d,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
z=Fn30118(m,l0+4,256,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
A=Fn30118(m,l0+1028,256,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
B=Fn30118(m,l0+2052,256,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
i=l0+3076
j=0
C=Fn30118(m,i,40,j,j)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0))
s= *(*int32)(unsafe.Add(a,_consts[183]))
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,r+1024,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[183]))
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,i,40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return y+z+A+B+C+base.I64_extend_i32_u(t+w)<<23
b:d=b
goto c
a:return 0
}
func Fn30581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var g,h,i,b,c,j,k,d,e,f,l,n,o,p,q,r int32
var s,t,u,v,w int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+432)
*_i32(a,uint32(b)+12)=0
j= *_i32(a,uint32(c)+20)
k= *_i32(a,uint32(l5))
d=l6-k
e= *_i32(a,uint32(c)+24)
if uint32(d)<uint32(e){goto c
}
f=e
d:l= *_i32(a,uint32(l0)+452)
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,j,b+12,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(l5))
r= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(l0)+460)
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32,int32,int32,int32))(m,l0,p,l4+q<<2,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l5))
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l5))=v+w
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:f=d
goto d
a:return
}
func Fn30585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var g,h,i,b,c,j,k,d,e,f,l,n,o,p,q,r int32
var s,t,u,v,w int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+432)
*_i32(a,uint32(b)+12)=0
j= *_i32(a,uint32(c)+20)
k= *_i32(a,uint32(l5))
d=l6-k
e= *_i32(a,uint32(c)+24)
if uint32(d)<uint32(e){goto c
}
f=e
d:l= *_i32(a,uint32(l0)+452)
n= *_i32(a,uint32(l)+8)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,j,b+12,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(l5))
r= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(l0)+460)
t= *_i32(a,uint32(s)+8)
m.T0[t].(func(*base.Module,int32,int32,int32,int32))(m,l0,p,l4+q<<2,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l5))
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l5))=v+w
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:f=d
goto d
a:return
}
func Fn30840(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var i,j,k,f,c,g,l,a,n,h,d,e,o int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
if l1==0{goto d
}
f=Fn37997(m,l1)
b=m.M
c=f+1
if 2147483647<=uint32(f){goto e
}
l= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,c)
b=m.M
n=m.ExcPending
if n!=0{goto f
}
if a==0{goto g
}
if c==0{d=a
goto a
}
base.MemoryCopy(m,a,l1,c)
d=a
a: *(*int32)(unsafe.Add(b,uint32(l2)))=0
e=d
b:o=m.G0
m.G0=o+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:d=0
goto a
e:if c!=0{goto h
}
g=0
i: *(*int32)(unsafe.Add(b,uint32(l2)))=g
e=0
goto b
h:g=6
goto i
f:return 0
g:if a!=0{goto j
}
h=64
k: *(*int32)(unsafe.Add(b,uint32(l2)))=h
e=a
goto b
j:h=0
goto k
}
func Fn30966(m*base.Module,l0 int32)int32{a:=m.M
var c,h,i,d,b,e,f,g int32
*_i64(a,uint32(l0)+60)=2333
*_i64(a,uint32(l0)+52)=1181116008067
*_i64(a,uint32(l0)+44)=1181116007400
*_i64(a,uint32(l0)+36)=1717986918900
c=1
*_u8(a,uint32(l0)+32)=uint8(c)
*_i32(a,uint32(l0)+28)=c
h= *_i32(a,uint32(l0)+8)
i=m.G0
d=i-16
b=h^(d+8^(d+12))
e=int32(uint32(b)>>10)^int32(uint32(b)>>20)
f=e^b
*_i32(a,uint32(l0)+68)=f
if b<0{goto a
}
if b!=e{goto b
}
g=123456789
c: *_i32(a,uint32(l0)+68)=g
b:return 0
a:g=0-f
goto c
}
func Fn30975(m*base.Module,l0 int32)int32{a:=m.M
var d,s,t,u,e,i,j,v,f,k,l,g,n,w,x,y int32
var o,c,p,q,z,r,A,B,h,C,D,E,b int32
d=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
e=u-16
m.G0=e
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+552)
v= *_i32(a,uint32(i)+96)
f= *_i32(a,uint32(v)+4)
if f==0{goto e
}
k= *_i32(a,uint32(f)+16)
if k==0{goto f
}
l=f+20
g=l
g:n= *_i32(a,uint32(g))
w= *_i32(a,uint32(n))
x= *_i32(a,uint32(w)+8)
y=Fn37990(m,x,8657792)
a=m.M
if y==0{goto h
}
o=g+4
if uint32(o)<uint32(l+k<<2){g=o
goto g
}
c=0
b:if c==0{b=d
goto a
}
if j==0{b=d
goto a
}
p= *_i32(a,uint32(j))
if p==0{b=d
goto a
}
q=m.T0[p].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if q==0{b=d
goto a
}
r= *_i32(a,uint32(l0))
A= *_i32(a,uint32(r)+100)
B= *_i32(a,uint32(q))
h=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,A,r+168,e+12)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if h!=0{b=h
goto a
}
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(e)+12)
*_i32(a,uint32(D))=E
b=h
a:m.G0=e+16
return b
d:base.Wasm_trap_unreachable()
for{}
e:c=0
goto b
f:c=0
goto b
h:c=n
goto b
c:return 0
}
func Fn30984(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,aS,aT,aU,P,Q,aV,F,R,S,G,T,aW,aX,aY,U int32
var h,V,aZ,a0,i,c,W,b,a1,X,Y,a2,a3,a4,a5,a6 int32
var a7,a8,o,p,a9,ba,Z,q,r,aa,ab,ac,d,j,s,ad int32
var bb,f,t,ae,bc,e,af,k,bd,ag,ah,u,be,ai,H,aj int32
var ak,al,l,g,I,am,an,bf,ao,v,w,ap,x,y,n,aq int32
var ar,as,at,au,av,z,aw,ax,ay,J,A,bg,bh,bi,bj,az int32
var bk,bl,bm int32
var aA,K,L,aB,bn,aC,aD,aE,bo,bp,aF,aG,aH,bq,N,aI int64
var aJ,aK,aL,aM,aN,O,br,aO,B,C,D,bs,aP,bt,aQ,bu int64
var aR int64
_,_=bd,be
E=0
aS=m.G0
aT=m.G4
if aS-aT<65536{goto m
}
aU=m.G0
m.G0=aU-32
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+552)
aV= *_i32(a,uint32(P)+96)
F= *_i32(a,uint32(aV)+4)
if F==0{goto n
}
R= *_i32(a,uint32(F)+16)
if R==0{goto o
}
S=F+20
G=S
p:T= *_i32(a,uint32(G))
aW= *_i32(a,uint32(T))
aX= *_i32(a,uint32(aW)+8)
aY=Fn37990(m,aX,8657792)
a=m.M
if aY==0{goto q
}
U=G+4
if uint32(U)<uint32(S+R<<2){G=U
goto p
}
h=0
b:if h==0{i=E
goto c
}
if Q==0{i=E
goto c
}
V= *_i32(a,uint32(Q))
if V==0{i=E
goto c
}
aZ=m.T0[V].(func(*base.Module,int32)int32)(m,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto e
}
i=aZ
c:c= *_i32(a,uint32(l0))
W=0
b= *_i32(a,uint32(c)+88)
a1=int32(*_u8(a,uint32(c)+8))
if a1&1!=0{goto r
}
w=b+12
*_i32(a,uint32(w)+24)=0
N=0
*_i64(a,uint32(w)+16)=N
*_i64(a,uint32(w)+8)=N
*_i64(a,uint32(w))=N
ap=65536
*_i32(a,uint32(b)+16)=ap
ax=20
ay=ap
s: *_i32(a,uint32(ax+b))=ay
J=0
f:A=J
g:if A!=0{goto h
}
if i==0{goto h
}
bg= *_i32(a,uint32(l0)+40)
bh= *_i32(a,uint32(bg))
bi= *_i32(a,uint32(l0)+16)
bj= *_i32(a,uint32(l0)+20)
az=0
bk= *_i32(a,uint32(i)+4)
m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32))(m,bh,bi,bj,az,az)
a=m.M
bl=m.ExcPending
if bl!=0{goto e
}
h:bm=m.G0
m.G0=bm+32
return A
m:base.Wasm_trap_unreachable()
for{}
n:h=0
goto b
o:h=0
goto b
q:h=T
goto b
e:return 0
i:at=23
au=(aq+32)>>6
if 65535<au{J=at
goto f
}
av=(as+32)>>6
if 65535<av{J=at
goto f
}
*_u16(a,uint32(b)+14)=uint16(av)
*_u16(a,uint32(b)+12)=uint16(au)
O=int64(*_i32(a,uint32(b)+20))
br=int64(*_i16(a,uint32(c)+72))
aO=O*br
B=63
C=32768
D=16
z= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(aO+aO>>(uint(B)%64)+C)>>(uint(D)%64)))&z
bs=int64(*_i16(a,uint32(c)+70))
aP=O*bs
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(aP+aP>>(uint(B)%64)+C)>>(uint(D)%64)))+63)&z
bt=int64(*_i16(a,uint32(c)+74))
aQ=O*bt
aw=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(B)%64)+C)>>(uint(D)%64)))+aw)&z
bu=int64(*_i16(a,uint32(c)+76))
aR=bu*base.I64_extend_i32_s(ar)
ax=36
ay=(base.I32_wrap_i64(int64(uint64(aR+aR>>(uint(B)%64)+C)>>(uint(D)%64)))+aw)&z
goto s
a:aI=int64(*_u16(a,uint32(c)+68))
aJ=aI*base.I64_extend_i32_s(y)
aK=63
aL=32768
aM=16
aN=base.I64_extend_i32_s(n)*aI
aq=base.I32_wrap_i64(int64(uint64(aN+aN>>(uint(aK)%64)+aL)>>(uint(aM)%64)))
ar=n
as=base.I32_wrap_i64(int64(uint64(aJ+aJ>>(uint(aK)%64)+aL)>>(uint(aM)%64)))
goto i
j: *_i32(a,uint32(b)+20)=x
y=x
n=x
goto a
r:X= *_i32(a,uint32(l1))
switch X{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
default:d=W
j=W
}
k:s= *_i32(a,uint32(l1)+4)
ad= *_i32(a,uint32(l1)+12)
if ad!=0{goto y
}
f=s
z:t= *_i32(a,uint32(l1)+8)
ae= *_i32(a,uint32(l1)+16)
if ae!=0{goto A
}
e=t
B:if s!=0{goto C
}
af=1
D:if af!=0{goto E
}
F:if d==0{goto G
}
u=0
aC=base.I64_extend_i32_s(f)
be=base.B2i32(f<u)
if f<u{goto H
}
aD=aC
I:aE=base.I64_extend_i32_u(d)
bo=base.I64_div_u_s(aD<<16+int64(uint64(aE)>>1),aE)
ai=base.I32_wrap_i64(bo)
if f<u{goto J
}
H=ai
K: *_i32(a,uint32(b)+16)=H
l=f
g=H
L:if t==0{goto M
}
an=e
N:switch X{case 0:aq=l
ar=g
as=an
goto i
default:case 3:goto O
}
bf= *_i32(a,uint32(b)+20)
y=bf
n=g
goto a
l: *_i32(a,uint32(b)+16)=v
y=v
n=v
goto a
d:aa=31
ab=r>>(uint(aa)%32)
ac=q>>(uint(aa)%32)
d=q^ac-ac
j=ab^r-ab
goto k
u:a9=int32(*_i16(a,uint32(c)+70))
ba=int32(*_i16(a,uint32(c)+72))
Z=a9-ba
q=Z
r=Z
goto d
x:o= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=o
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=p
if o==0{v=p
goto l
}
if p!=0{y=p
n=o
goto a
}
x=o
goto j
w:a6=int32(*_i16(a,uint32(c)+76))
a7=int32(*_i16(a,uint32(c)+70))
a8=int32(*_i16(a,uint32(c)+72))
q=a6
r=a7-a8
goto d
v:a2= *_i32(a,uint32(c)+60)
a3= *_i32(a,uint32(c)+52)
a4= *_i32(a,uint32(c)+64)
a5= *_i32(a,uint32(c)+56)
q=a2-a3
r=a4-a5
goto d
t:Y=int32(*_u16(a,uint32(c)+68))
d=Y
j=Y
goto k
y:bb=base.I32_div_s(s*ad+36,int32(72))
f=bb
goto z
A:bc=base.I32_div_s(ae*t+36,int32(72))
e=bc
goto B
P:aj= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=aj
bp=base.I64_div_u_s(K*base.I64_extend_i32_u(d)+aB,L)
ak=base.I32_wrap_i64(bp)
if e<k{goto Q
}
al=ak
R:l=al
g=aj
goto L
C:af=t
goto D
E:if j==0{goto S
}
k=0
aA=base.I64_extend_i32_s(e)
bd=base.B2i32(e<k)
if e<k{goto T
}
K=aA
U:L=base.I64_extend_i32_u(j)
aB=int64(uint64(L)>>1)
bn=base.I64_div_u_s(K<<16+aB,L)
ag=base.I32_wrap_i64(bn)
if e<k{goto V
}
ah=ag
W: *_i32(a,uint32(b)+20)=ah
if s==0{goto P
}
goto F
S:A=133
goto g
T:K=0-aA
goto U
V:ah=k-ag
goto W
G:A=133
goto g
H:aD=0-aC
goto I
J:H=u-ai
goto K
Q:al=0-ak
goto R
M: *_i32(a,uint32(b)+20)=g
if d!=0{goto X
}
I=2147483647
Y:if l<0{goto Z
}
am=I
aa:an=am
goto N
X:aF=base.I64_extend_i32_s(l)
if l<0{goto ab
}
aG=aF
ac:aH=base.I64_extend_i32_u(d)
bq=base.I64_div_u_s(base.I64_extend_i32_u(j)*aG+int64(uint64(aH)>>1),aH)
I=base.I32_wrap_i64(bq)
goto Y
ab:aG=0-aF
goto ac
Z:am=0-I
goto aa
O:ao= *_i32(a,uint32(b)+20)
if g<ao{x=g
goto j
}
v=ao
goto l
}
func Fn31155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,e,k,l,d,n,f,o,p,g,q,r,s int32
var t,b int32
c=2
h= *_i32(a,uint32(l0))
i=Fn30803(m,l1,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{b=c
goto a
}
e=l0+4
k=Fn30831(m,l1,25737168,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{b=c
goto a
}
d=int32(*_u16(a,uint32(e)))
if d|256!=768{b=c
goto a
}
n= *_i32(a,uint32(l0)+8)
if d==768{goto c
}
f=118
d:if uint32(n)<uint32(f){b=c
goto a
}
if d==512{goto e
}
f:o=int32(*_u8(a,uint32(l0)+72))
if o&1!=0{b=c
goto a
}
p= *_i32(a,uint32(l0))
g=Fn30803(m,l1,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if g!=0{b=g
goto a
}
r= *_i32(a,uint32(l0)+8)
s=Fn30818(m,l1,r,l0+160)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=s
a:return b
b:return 0
c:f=148
goto d
e: *_i32(a,uint32(l0)+140)=0
*_i64(a,uint32(l0)+132)=0
goto f
}
func Fn31195(m*base.Module,l0 int32)int32{a:=m.M
var g,b,l,c,h,d,i,e,j,n,k,o,f int32
g=0
b=int32(*_i8(a,uint32(l0)))
l=int32(*_u8(a,uint32(int32(uint32(b&248)>>3))+uint32(_consts[184])))
if int32(uint32(l)>>(uint(b&7)%32))&1==g{goto b
}
c=0
h=b
d=l0+1
c:i=65535
if 6551<uint32(c&i){f=i
goto a
}
e=int32(*_i8(a,uint32(d)))
j=1
n=int32(*_u8(a,uint32(h)+uint32(_consts[185])))
k=n+c*10
o=int32(*_u8(a,uint32(int32(uint32(e&248)>>3))+uint32(_consts[184])))
if int32(uint32(o)>>(uint(e&7)%32))&j!=0{c=k
h=e
d=d+j
goto c
}
f=k
a:return f&65535
b:f=g
goto a
}
func Fn31332(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,c,g,h,i,j,k,f,l,n,o,p,d int32
e=6
b= *_i32(a,uint32(l1))
if uint32(l2)<uint32(b+5){d=e
}else{c= *_i32(a,uint32(l0)+12)
g=int32(*_u8(a,uint32(b)))
*_u16(a,uint32(c))=uint16(g)
h=int32(*_u8(a,uint32(b)+1))
*_u16(a,uint32(c)+2)=uint16(h)
i=int32(*_i8(a,uint32(b)+2))
*_u16(a,uint32(c)+4)=uint16(i)
j=int32(*_i8(a,uint32(b)+3))
*_u16(a,uint32(c)+6)=uint16(j)
k=int32(*_u8(a,uint32(b)+4))
*_u16(a,uint32(c)+8)=uint16(k)
f=b+8
if uint32(l2)<uint32(f){d=e
}else{l=int32(*_i8(a,uint32(b)+5))
*_u16(a,uint32(c)+10)=uint16(l)
n=int32(*_i8(a,uint32(b)+6))
*_u16(a,uint32(c)+12)=uint16(n)
o=int32(*_u8(a,uint32(b)+7))
p=1
*_u8(a,uint32(l0)+16)=uint8(p)
*_u16(a,uint32(c)+14)=uint16(o)
*_i32(a,uint32(l1))=f
d=0
}
}
return d
}
func Fn31551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,k,l,n,o,p,g,q,h,r,d,e,f,s,t int32
var u,i,b,v int32
c=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
if 255<uint32(l1){b=c
goto a
}
n= *_i32(a,uint32(l0)+16)
o=int32(*_u16(a,uint32(n+l1<<1)))
p= *_i32(a,uint32(l0)+20)
g=m.T0[p].(func(*base.Module,int32)int32)(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
h= *_i32(a,uint32(l0)+24)
if h==0{b=c
goto a
}
r= *_i32(a,uint32(l0)+28)
d=r
e=c
e:f= *_i32(a,uint32(d))
if f==0{goto b
}
s=int32(*_u8(a,uint32(f)))
t=int32(*_u8(a,uint32(g)))
if s!=t{goto b
}
u=Fn37990(m,f,g)
a=m.M
if u==0{b=e
goto a
}
b:i=e+1
if h!=i{d=d+4
e=i
goto e
}
b=0
a:v=m.G0
m.G0=v+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:return 0
}
func Fn31634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,h,C,i,j,k,D,l,n,o,p,E,q,F,r int32
var G,c,s,t,H,I,f,g,u,v,w,x,y,d,z,J int32
var e,K,A int32
B=m.G0
b=B-16
m.G0=b
h=Fn31608(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{goto e
}
A=h
f:m.G0=b+16
return A
a:return 0
e:i= *_i32(a,uint32(l1))
if i==0{goto g
}
j=i-1
k=j*28
D= *_i32(a,uint32(l1)+12)
l= *_i32(a,uint32(D+j<<2))
if l!=0{goto h
}
n=k
i:o=n
d:p=Fn31603(m,l0,o,b,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{e=p
goto b
}
if base.B2i32(l2==1)==0{goto j
}
k:r=Fn31625(m,l0,b,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{e=r
goto b
}
c= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1))
if s<c{goto l
}
if c<s{goto m
}
if 0<c{goto n
}
o:d=0
c:if d== -1{goto p
}
z=Fn31639(m,l0,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if z==0{goto d
}
e=z
b:Fn31597(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
A=e
goto f
g:o=0
goto d
h:n=k-base.I32_clz(l)+32
goto i
j:q=Fn31620(m,b,l2,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{e=q
goto b
}
goto k
l:d=1
goto c
m:d= -1
goto c
n:t=c<<2-4
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l1)+12)
f=t+H
g=I+t
u=c
q:v= *_i32(a,uint32(f))
w= *_i32(a,uint32(g))
if uint32(w)<uint32(v){goto r
}
if uint32(v)<uint32(w){goto s
}
x=4
y=u-1
if y!=0{f=f-x
g=g-x
u=y
goto q
}
goto o
r:d=1
goto c
s:d= -1
goto c
p:e=0
goto b
}
func Fn31694(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,d,e,k,l int32
f=m.G0
b=f-16
m.G0=b
if uint32(l1)<=23{goto b
}
c:m.G0=b+16
return
b:g=int32(*_u8(a,uint32(l0)+140))
if g&8!=0{goto d
}
e:c=0
*_i32(a,uint32(l0+l1<<2)+4)=c
*_u8(a,uint32(l0+l1)+100)=uint8(c)
if l1!=23{goto f
}
e=0
*_u8(a,uint32(l0)+102)=uint8(e)
*_i32(a,uint32(l0)+12)=e
a:k=int32(*_u8(a,uint32(l0)+140))
l=k&240
*_u8(a,uint32(l0)+140)=uint8(l)
goto c
d: *_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+128)
m.T0[i].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
j=m.ExcPending
if j==0{goto e
}
return
f:if l1!=2{goto a
}
d=0
*_u8(a,uint32(l0)+123)=uint8(d)
*_i32(a,uint32(l0)+96)=d
goto a
}
func Fn31769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,d,o,p,e,q,r,f,s int32
var t,c int32
var u int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+92)
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+232)
m.T0[l].(func(*base.Module,int32,int32,int32))(m,b+4,l0,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
o= *_i32(a,uint32(l3))
if d<o{c=d
goto b
}
u=Fn31770(m,l0,l1,l2,base.B2i32(j==1),l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
q= *_i32(a,uint32(l3))
if e<q{c=e
goto b
}
r= *_i32(a,uint32(b)+4)
f=base.I32_wrap_i64(u)
s=Fn31771(m,r,base.F64_convert_i32_s(f-2440562),1,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s-f+2440587
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn31794(m*base.Module)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,l,n,d,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[186]))
if b!=0{goto c
}
d:c= *(*int32)(unsafe.Add(a,_consts[187]))
if c!=0{goto e
}
f:d= *(*int32)(unsafe.Add(a,_consts[188]))
if d!=0{goto g
}
h: *(*int32)(unsafe.Add(a,_consts[189]))=0
r=m.G0
m.G0=r+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{*(*int32)(unsafe.Add(a,_consts[186]))=0
goto d
}
a:return 0
e:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[187]))=0
goto f
g:o= *_i32(a,uint32(d))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[188]))=0
goto h
}
func Fn31838(m*base.Module)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,l,n,d,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[190]))
if b!=0{goto c
}
d:c= *(*int32)(unsafe.Add(a,_consts[191]))
if c!=0{goto e
}
f:d= *(*int32)(unsafe.Add(a,_consts[192]))
if d!=0{goto g
}
h: *(*int32)(unsafe.Add(a,_consts[193]))=0
r=m.G0
m.G0=r+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{*(*int32)(unsafe.Add(a,_consts[190]))=0
goto d
}
a:return 0
e:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[191]))=0
goto f
g:o= *_i32(a,uint32(d))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[192]))=0
goto h
}
func Fn31941(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,d,k,e,l,n,o,p,q,f,c,r int32
var s,t,u int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+112)
if j==0{goto b
}
d=Fn34278(m,2436)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto e
}
p=Fn31892(m,d,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(l0)+112)
c= *_i32(a,uint32(f)+744)
if c!=0{goto f
}
c: *_i32(a,uint32(f)+744)=p
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:e= *_i32(a,uint32(l0)+112)
if e!=0{goto g
}
h: *_i32(a,uint32(l0)+112)=0
goto b
g:l=Fn31909(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
f:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn31973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_,_=l,t,v
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
b=e-80
m.G0=b
f= *_i32(a,uint32(l0)+112)
if f==0{goto c
}
*_i32(a,uint32(b)+76)=0
*_i32(a,uint32(b)+72)=25895776
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+272)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35527(m,l1,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+156)
q=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn32682(m,b+8,l1,q,1,b+76)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35529(m,l1,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+80
return l1
b:base.Wasm_trap_unreachable()
for{}
c:Fn35503(m,l1)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return 0
}
func Fn32311(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,q,c,r,s,t,e,g,f,u,v,h,i,j,k,w int32
var x,l,n,o,p,y,z,A,B int32
var d int64
_=s
b=Fn32060(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=25852304
c=Fn34402(m,b+76,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn34472(m,b+112,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=0
*_i64(a,uint32(b)+225)=d
*_i64(a,uint32(b)+220)=d
*_i64(a,uint32(b)+212)=d
*_i64(a,uint32(b)+236)=d
*_i64(a,uint32(b)+244)=d
e=b+252
g=0
*_i32(a,uint32(e)+12)=g
*_i32(a,uint32(e)+8)=g
*_i32(a,uint32(e)+4)=b
*_i32(a,uint32(e))=25852656
f=b+268
*_i32(a,uint32(f)+12)=1
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=b
*_i32(a,uint32(f))=25852656
u=int32(*_u8(a,uint32(c)+4))
switch u{case 0:j=9844351
goto b
case 1:goto f
case 2:goto g
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
c:w=int32(*_u8(a,uint32(c)+4))
switch w{case 0:o=9844351
goto d
case 1:goto h
case 2:goto i
default:}
base.Wasm_trap_unreachable()
for{}
b:k=j
goto c
f:j=c+19
goto b
g:v= *_i32(a,uint32(c)+28)
h= *_i32(a,uint32(v)+4)
if h!=0{goto j
}
i=9844351
k:k=i
goto c
j:i=h
goto k
e:Fn32067(m,b,k,p)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+40)
m.T0[A].(func(*base.Module,int32,int32,int32))(m,b,l1,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return b
d:p=o
goto e
h:o=c+19
goto d
i:x= *_i32(a,uint32(c)+28)
l= *_i32(a,uint32(x)+4)
if l!=0{goto l
}
n=9844351
m:p=n
goto e
l:n=l
goto m
}
func Fn32411(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,f,g,h,i,j,k,l,n,o,p,q,r,c,s int32
var t,u,d,v,w int32
b=0
e= *_i32(a,uint32(l2))
if b<e{goto a
}
f= *_i32(a,uint32(l1))
g=int32(*_u8(a,uint32(f)+8))
if int32(uint32(g)>>7)!=0{goto d
}
e:j= *_i32(a,uint32(l1))
k=int32(*_u8(a,uint32(j)+8))
if k&48!=0{goto f
}
o= *_i32(a,uint32(l1))
p=int32(*_u8(a,uint32(o)+8))
if int32(uint32(p&64)>>6)!=0{goto g
}
c= *_i32(a,uint32(l1))
s=int32(*_u8(a,uint32(c)+9))
if s!=0{d=b
goto b
}
t= *_i32(a,uint32(c))
if t!=1{d=b
goto b
}
u=int32(*_u8(a,uint32(c)+8))
d=base.B2i32(u&112==0)
b:if d!=0{goto a
}
Fn32428(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
Fn32402(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
a:return
d:h=int32(*_u8(a,uint32(l0)+16))
i=h|1
*_u8(a,uint32(l0)+16)=uint8(i)
goto e
f:l=int32(*_u8(a,uint32(l0)+16))
n=l|4
*_u8(a,uint32(l0)+16)=uint8(n)
return
g:q=int32(*_u8(a,uint32(l0)+16))
r=q|2
*_u8(a,uint32(l0)+16)=uint8(r)
return
c:return
}
func Fn32760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,g,l,n,o,p,q,r,s,t,u,v,w,x,y int32
var z,A,B,C,h,d,e,i,f,j,D,E,F,G,b int32
c=0
if l0==l1{goto b
}
k= *_i32(a,uint32(l0))
g=4
l= *_i32(a,uint32(k-g))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-g))
q= *_i32(a,uint32(p)+4)
if base.B2i32(n==q)==0{b=c
goto a
}
r= *_i32(a,uint32(l0)+80)
s= *_i32(a,uint32(l1)+80)
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+84)
u= *_i32(a,uint32(l1)+84)
if t!=u{b=c
goto a
}
v= *_i32(a,uint32(l0)+88)
w= *_i32(a,uint32(l1)+88)
if v!=w{b=c
goto a
}
x= *_i32(a,uint32(l0)+92)
y= *_i32(a,uint32(l1)+92)
if x!=y{b=c
goto a
}
z=int32(*_u8(a,uint32(l0)+76))
A=int32(*_u8(a,uint32(l1)+76))
if z!=A{b=c
goto a
}
B=int32(*_u8(a,uint32(l0)+96))
C=int32(*_u8(a,uint32(l1)+96))
if B!=C{b=c
goto a
}
h=98
d=l0+h
e=l1+h
c:i=int32(*_u16(a,uint32(e)))
f=int32(*_u16(a,uint32(d)))
if f==0{goto d
}
j=2
if i==f{d=d+j
e=e+j
goto c
}
d:if f-i!=0{b=c
goto a
}
D=int32(*_u8(a,uint32(l0)+97))
E=int32(*_u8(a,uint32(l1)+97))
if D!=E{b=c
goto a
}
F= *_i32(a,uint32(l0)+108)
G= *_i32(a,uint32(l1)+108)
b=base.B2i32(F==G)
a:return b
b:return 1
}
func Fn32904(m*base.Module,l0 int32){a:=m.M
var f,j,c,k,g,b,l,e,n,d,h,i,o,p,q,r int32
var s,t,u int32
_,_=p,t
f=0
j=m.G0
c=j-80
m.G0=c
*_u8(a,uint32(l0)+72)=uint8(f)
*_i32(a,uint32(l0)+68)=10
k=2
*_u16(a,uint32(l0)+8)=uint16(k)
g=26254004
*_i32(a,uint32(l0)+4)=g
*_i32(a,uint32(l0))=25866104
*_i32(a,uint32(c)+12)=25866120
b=c+16
l=8
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b))=g
e= *_i32(a,uint32(c+12))
if e==f{goto b
}
d=Fn35766(m,e)
a=m.M
h=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto c
}
*_i32(a,uint32(b)+8)=d
i=h| -32
d: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(i)
*_i32(a,uint32(b)+12)=d+1
e:o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=o
p=Fn35515(m,l0+4,b,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[194])))
*_u8(a,uint32(l0)+77)=uint8(r)
s= *(*int32)(unsafe.Add(a,_consts[195]))
*_i32(a,uint32(l0)+73)=s
t=Fn35521(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=c+80
return
b:n=2
*_u16(a,uint32(b)+4)=uint16(n)
goto e
c:i=h&31|d<<5
goto d
a:return
}
func Fn33115(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,e,j,k,l,b,n,d,o,p,q,r,f,s,t int32
var u,c,v,g int32
_=p
if l1!=0{goto c
}
e=Fn33113(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l2))
if k<=0{goto d
}
g=0
e:return g
c:h=Fn33112(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i==0{return h
}
a:return 0
d:l= *_i32(a,uint32(e)+16)
b=Fn34278(m,16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto f
}
p=Fn33103(m,b,l)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l2))
if 0<r{c=b
goto b
}
f= *_i32(a,uint32(b)+12)
if f<=0{c=b
goto b
}
*_i32(a,uint32(l2))=f
s= *_i32(a,uint32(b))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
b:Fn34825(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=c
goto e
f:d=0
o= *_i32(a,uint32(l2))
if d<o{c=d
goto b
}
*_i32(a,uint32(l2))=7
c=d
goto b
}
func Fn33200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,u,e,f,c,g,q,h,r,v,s,w,b,i,x,j int32
var t,k,l,y,n,o,p int32
d= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(d)+8)
e=int32(*_i16(a,uint32(d)+4))
if e<0{goto c
}
f=e>>5
d:if f<=l1{p=l1
goto a
}
c=l1
g=d
q=e
h=l1<<1
r=f
e:if uint32(c)<uint32(r){goto f
}
b=65535
g:i=0
if b<i{j=i
goto b
}
if uint32(b)<=255{goto h
}
if 27<uint32(b-8206){j=i
goto b
}
j=base.B2i32(uint32(b-8232)<4294967272)
b:t=j
i:if t==0{p=c
goto a
}
k=c+1
l= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l)+8)
n=int32(*_i16(a,uint32(l)+4))
if n<0{goto j
}
o=n>>5
k:if k<o{c=k
g=l
q=n
h=h+2
r=o
goto e
}
p=k
a:return p
c:f=u
goto d
f:v= *_i32(a,uint32(g)+16)
if q&2!=0{goto l
}
s=v
m:w=int32(*_u16(a,uint32(s+h)))
b=w
goto g
l:s=g+6
goto m
h:x=int32(*_u8(a,uint32(b)+uint32(_consts[196])))
t=int32(uint32(x)>>2)&1
goto i
j:o=y
goto k
}
func Fn33404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,k,a,e,f,g,h,l,n,i,o,j,d int32
c=0
k=m.G0
a=k-32
m.G0=a
if base.B2i32(l1==c)&base.B2i32(l2!=c)!=0{d=c
goto a
}
if l4<0{d=c
goto a
}
if l4!=0{goto b
}
e=1
c:if e==0{d=c
goto a
}
f=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(f)
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
if l3!=0{goto d
}
g=f
e: *(*int32)(unsafe.Add(b,uint32(a)+16))=g
if l3!=0{goto f
}
h=a+31
g: *(*int32)(unsafe.Add(b,uint32(a)+12))=h
*(*int32)(unsafe.Add(b,uint32(a)+8))=25881720
*(*int32)(unsafe.Add(b,uint32(a)+4))=0
Fn33401(m,l0,l1,l2,a+8,a+4)
b=m.M
l=m.ExcPending
if l!=0{goto h
}
n= *(*int32)(unsafe.Add(b,uint32(a)+20))
i=0
o= *(*int32)(unsafe.Add(b,uint32(a)+4))
if o<=i{goto i
}
j=i
j:d=j
a:m.G0=a+32
return d
b:e=l3
goto c
d:g=l4
goto e
f:h=l3
goto g
h:return 0
i:j=n
goto j
}
func Fn33439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,g,h,i,j,k,l,n,e,f,b,o,c int32
d=0
g= *_i32(a,uint32(l4))
if d<g{goto a
}
Fn35368(m,28248324)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(l0)+116))
if i==0{goto d
}
e:k= *(*int32)(unsafe.Add(a,_consts[197]))
Fn37808(m,k)
a=m.M
l= *_i32(a,uint32(l4))
if 0<l{goto a
}
n= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l1))=n
e= *_i32(a,uint32(l0)+128)
if e==0{c=d
goto c
}
f= *_i32(a,uint32(l3))
if f<=0{goto f
}
*_i32(a,uint32(l2))=e
b=1
g:if f<=b{c=b
goto c
}
o= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(l2+b<<2))=o
c=b+1
c: *_i32(a,uint32(l3))=c
a:return
b:return
d:Fn33436(m,l0,l4)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto e
f:b=0
goto g
}
func Fn33502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,b,c,d,i,e,f,j,k,l,g,n,o,p,q int32
_,_=j,p
h=m.G0
b=h-80
m.G0=b
if l1<0{goto b
}
if l3<=l1{goto b
}
if l4==0{goto c
}
l=2
*_u16(a,uint32(b)+20)=uint16(l)
*_i32(a,uint32(b)+16)=26254004
g=1
Fn34828(m,b+12,l4,g,g,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn34829(m,b+12,l2+l1<<6,l0,l5)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn34827(m,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+80
return
c:c=l2+l1<<6
d=0
i= *_i32(a,uint32(c)+8)
e=int32(*_i16(a,uint32(c)+4))
if e<d{goto d
}
f=e>>5
e:j=Fn35560(m,l0,c,d,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:f=i
goto e
a:return
}
func Fn33548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,t,f,n,u,o,g,v,w,h,i,x,j,p,b int32
var q,r,s,e,k,l,y,z int32
d= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
t= *_i32(a,uint32(c)+8)
f=int32(*_i16(a,uint32(c)+4))
if f<0{goto c
}
n=f>>5
d:if uint32(n)<=uint32(d){l=65535
goto b
}
u= *_i32(a,uint32(c)+16)
if f&2!=0{goto e
}
o=u
f:g=int32(*_u16(a,uint32(d<<1+o)))
if g&64512==55296{goto g
}
h:if g&63488!=55296{l=g
goto b
}
return 0
b:y=Fn35425(m,l1,l)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
return base.B2i32(y!=0)
c:n=t
goto d
j:w= *_i32(a,uint32(c)+8)
h=int32(*_i16(a,uint32(c)+4))
if h<0{goto k
}
i=h>>5
l:if uint32(i)<=uint32(d){e=65535
goto a
}
x= *_i32(a,uint32(c)+16)
if h&2!=0{goto m
}
j=x
n:p=j+d<<1
b=int32(*_u16(a,uint32(p)))
if b&63488!=55296{e=b
goto a
}
if b&1024==0{goto o
}
if d<=0{e=b
goto a
}
s=int32(*_u16(a,uint32(p-2)))
if s&64512!=55296{e=b
goto a
}
e=b+s<<10-56613888
a:k=e
p:if k!= -1{l=k
goto b
}
return 0
e:o=c+6
goto f
g:v= *_i32(a,uint32(l0)+8)
if d+1<v{goto j
}
goto h
k:i=w
goto l
m:j=c+6
goto n
o:q=d+1
if q==i{e=b
goto a
}
r=int32(*_u16(a,uint32(j+q<<1)))
if r&64512!=56320{e=b
goto a
}
k=b<<10+r-56613888
goto p
i:return 0
}
func Fn33761(m*base.Module,l0 int32)int32{a:=m.M
var b,f,e,g,h,c,i,d,j int32
var k,l,n,o,p int64
_=g
b=Fn34278(m,88)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b: *_i32(a,uint32(b))=25887556
e=4
g=Fn35514(m,b+e,l0+e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=25887664
k= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+68)=k
c=Fn34278(m,32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(b)+76)=c
p= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=p
goto c
d:d= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(c))=25866260
j= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+4)=j
l= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=l
n= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+16)=n
o= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+24)=o
goto e
}
func Fn33781(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,j,f,g,d,h int32
var i,e,b float64
c= *_i32(a,uint32(l0)+80)
if c<=0{goto b
}
j= *_i32(a,uint32(l0)+84)
f= *_i32(a,uint32(l0)+76)
g=c+1
d=j+c<<3-8
c:i= *_f64(a,uint32(d))
if f==2{goto d
}
e=base.F64_sub(i,base.F64_convert_i32_s(l2))
e:if f!=0{goto f
}
b=base.F64_sub(e,base.F64_convert_i32_s(l3))
g:if base.F64_lt(b,l1)!=0{goto a
}
if base.B2i32(l4!=0)&base.F64_eq(l1,b)!=0{goto a
}
h=g-1
if 2<=h{g=h
d=d-8
goto c
}
return 0
b:return 0
a: *_f64(a,uint32(l5))=b
return 1
d:e=i
goto e
f:b=e
goto g
}
func Fn33787(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,d,b,i,j,k,l,n,o,p,e,c,q,r int32
var s,t,u,v,w,x int32
var y float64
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
if l0!=l1{goto d
}
e:x=m.G0
m.G0=x+32
return
c:base.Wasm_trap_unreachable()
for{}
d:y= *_f64(a,uint32(l1)+8)
*_f64(a,uint32(l0)+8)=y
d= *_i32(a,uint32(l1)+16)
b= *_i32(a,uint32(l0)+16)
if b!=0{goto f
}
g:l= *_i32(a,uint32(d))
n= *_i32(a,uint32(l)+12)
o=m.T0[n].(func(*base.Module,int32)int32)(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+16)=o
e= *_i32(a,uint32(l1)+20)
c= *_i32(a,uint32(l0)+20)
if c!=0{goto h
}
b:t= *_i32(a,uint32(e))
u= *_i32(a,uint32(t)+12)
v=m.T0[u].(func(*base.Module,int32)int32)(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+20)=v
goto e
f:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k==0{goto g
}
a:return
h:q= *_i32(a,uint32(c))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn33794(m*base.Module)int32{a:=m.M
var g,h,i,b,c,j,k,d,l,n,e,o,p,f,q int32
_,_,_=j,l,o
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
b= -156
c:c= *_i32(a,uint32(b)+uint32(_consts[198]))
if c!=0{goto d
}
e:d= *_i32(a,uint32(b)+uint32(_consts[199]))
if d!=0{goto f
}
g:e= *_i32(a,uint32(b)+uint32(_consts[200]))
if e!=0{goto h
}
i:f=b+12
if f!=0{b=f
goto c
}
q=m.G0
m.G0=q+32
return 1
b:base.Wasm_trap_unreachable()
for{}
d:j=m.T0[c].(func(*base.Module)int32)(m)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b)+uint32(_consts[198]))=0
goto e
}
a:return 0
f:l=m.T0[d].(func(*base.Module)int32)(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[199]))=0
goto g
h:o=m.T0[e].(func(*base.Module)int32)(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[200]))=0
goto i
}
func Fn33800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,n,o,p,q,b,r,s,t,f,g,h,d,u,i int32
var e,j,k int32
c=0
l= *_i32(a,uint32(l2))
if l<=c{goto e
}
k=0
f:return k
e:n= *_i32(a,uint32(l0))
if n!=25880872{goto g
}
o= *_i32(a,uint32(l2))
if 0<o{e=c
goto a
}
switch l1{case 0:goto h
case 1:goto i
default:}
*_i32(a,uint32(l2))=1
j=0
j:k=j
goto f
g: *_i32(a,uint32(l2))=16
return 0
a:j=e
goto j
b:r=int32(*_u8(a,uint32(b)+4))
if r==0{e=c
goto a
}
s=int32(*_u8(a,uint32(b)+4))
switch s{case 0:h=9844351
goto c
case 1:goto k
case 2:goto l
default:}
base.Wasm_trap_unreachable()
for{}
m:q= *_i32(a,uint32(l0)+12)
b=q+88
goto b
i:b=l0+20
goto b
h:p=int32(*_u8(a,uint32(l0)+60))
if p==0{goto m
}
b=l0+20
goto b
d:u=int32(*_u8(a,uint32(d)))
if u!=0{goto n
}
i=8476035
o:e=i
goto a
c:d=h
goto d
k:h=b+19
goto c
l:t= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(t)+4)
if f!=0{goto p
}
g=9844351
q:d=g
goto d
p:g=f
goto q
n:i=d
goto o
}
func Fn33873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,l,c,n,o,b,i,p,f,q,r,s,t,u,d,g int32
var j,v,k,w,x,y,h int32
_=x
e=0
l=m.G0
c=l-80
m.G0=c
n= *_i32(a,uint32(l3))
if e<n{h=e
goto a
}
if l0!=0{goto h
}
i: *_i32(a,uint32(l3))=1
h=e
a:m.G0=c+80
return h
c:o= *_i32(a,uint32(l0))
if o!=25880872{goto j
}
*_i32(a,uint32(c)+12)=l1
b=c+16
i=int32(uint32(l2)>>31)
p=8
*_u16(a,uint32(b)+4)=uint16(p)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+12))
if f==0{goto k
}
if l2< -1{goto b
}
if base.B2i32(i==0)&base.B2i32(l2== -1)!=0{goto b
}
if i==0{goto d
}
if l2== -1{goto d
}
r=int32(*_u16(a,uint32(f+l2<<1)))
if r!=0{goto b
}
d=l2
g=8
e:if d<=1023{goto l
}
*_i32(a,uint32(b)+8)=d
j=g| -32
m: *_i32(a,uint32(b)+16)=f
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b)+12)=d+base.B2i32(i!=0)
f:v= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=v
k=Fn33408(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto g
}
if k==0{goto n
}
o:x=Fn35521(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto g
}
h=k
goto a
h:if l1!=0{goto c
}
if l2==0{goto c
}
goto i
j: *_i32(a,uint32(l3))=16
h=e
goto a
k:q=2
*_u16(a,uint32(b)+4)=uint16(q)
goto f
d:if l2!= -1{d=l2
g=8
goto e
}
t=Fn35766(m,f)
a=m.M
u=int32(*_u16(a,uint32(b)+4))
d=t
g=u
goto e
b:s=1
*_u16(a,uint32(b)+4)=uint16(s)
*_i64(a,uint32(b)+12)=0
goto f
l:j=g&31|d<<5
goto m
g:return 0
n: *_i32(a,uint32(l3))=7
goto o
}
func Fn34228(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,i,j,c,d,k,b,l,h,n,e,f int32
if 0<l2{goto c
}
d:return
c:g= *_i32(a,uint32(l0)+16)
if uint32(g^2147483647)<uint32(l2){goto e
}
*_i32(a,uint32(l0)+16)=l2+g
j= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
d=j-c
if l2<=d{b=l2
goto a
}
k=1
*_u8(a,uint32(l0)+20)=uint8(k)
if 0<d{b=d
goto a
}
e=d
f=c
b: *_i32(a,uint32(l0)+12)=e+f
goto d
e:i=1
*_u8(a,uint32(l0)+20)=uint8(i)
*_i32(a,uint32(l0)+16)=2147483647
return
a:l= *_i32(a,uint32(l0)+4)
h=l+c
if l1==h{e=b
f=c
goto b
}
if b!=0{goto f
}
g:n= *_i32(a,uint32(l0)+12)
e=b
f=n
goto b
f:base.MemoryCopy(m,h,l1,b)
goto g
}
func Fn34230(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,c,d,h int32
if l1<=80{return l1-16
}
if uint32(l1)<=107{e=int32(*_u8(a,uint32(l0)))
return e|l1<<8-20736
}
if uint32(l1)<=125{f=int32(*_u8(a,uint32(l0)+1))
g=int32(*_u8(a,uint32(l0)))
return f|(l1<<16|g<<8)-7077888
}
b=int32(*_u8(a,uint32(l0)+2))
c=int32(*_u8(a,uint32(l0)+1))
d=int32(*_u8(a,uint32(l0)))
if l1==126{return c<<8|d<<16|b
}
h=int32(*_u8(a,uint32(l0)+3))
return h|(c<<16|d<<24|b<<8)
}
func Fn34315(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,j,d,k,b,l,n,e,o,p,q,r,s,t int32
var u,f,c,v int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l2))
if j<=0{goto e
}
f=0
f:c=f
b:v=m.G0
m.G0=v+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:d=Fn34278(m,64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto g
}
b=Fn35514(m,d,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l2))
if n<=0{goto h
}
c:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s==0{c=0
goto b
}
a:return 0
g: *_i32(a,uint32(l2))=7
c=0
goto b
i:Fn35890(m,e,b,22272,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l2))
f=base.B2i32(u<=0)
goto f
h:e=l0+4
o=Fn35887(m,e,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<0{goto i
}
goto c
goto c
}
func Fn34334(m*base.Module)int32{a:=m.M
var b,h,i,j,c,d,k,l,n,e,f,o,p,q,g,r int32
var s int32
b= *(*int32)(unsafe.Add(a,_consts[201]))
if b!=0{goto c
}
d:c=0
*(*int32)(unsafe.Add(a,_consts[202]))=c
*(*int32)(unsafe.Add(a,_consts[201]))=c
d= *(*int32)(unsafe.Add(a,_consts[203]))
if d!=0{goto e
}
f:e=0
*(*int32)(unsafe.Add(a,_consts[204]))=e
*(*int32)(unsafe.Add(a,_consts[203]))=e
f= *(*int32)(unsafe.Add(a,_consts[205]))
if f!=0{goto g
}
b:g=0
*(*int32)(unsafe.Add(a,_consts[206]))=g
*(*int32)(unsafe.Add(a,_consts[205]))=g
r= *(*int32)(unsafe.Add(a,_consts[207]))
Fn35245(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[207]))=0
return 1
c:h=Fn34493(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,h)
a=m.M
j=m.ExcPending
if j==0{goto d
}
a:return 0
e:k=Fn34493(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
g:o=Fn34493(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn33742(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn34466(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,f,j,g,h,k,i,l,a int32
b=0
d=int32(*(*int8)(unsafe.Add(c,uint32(l0))))
if uint32((d-48)&255)<=9{goto b
}
h=d-65
if 25<uint32(h){a=b
goto a
}
k=int32(*(*int8)(unsafe.Add(c,uint32(l0)+1)))
i=k-65
if 25<uint32(i){a=b
goto a
}
l=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
if l!=0{a=b
goto a
}
a=h*26+i+1001
a:return a
b:e=int32(*(*int8)(unsafe.Add(c,uint32(l0)+1)))
if uint32((e-58)&255)<246{a=b
goto a
}
f=int32(*(*int8)(unsafe.Add(c,uint32(l0)+2)))
if uint32((f-58)&255)<246{a=b
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+3)))
if j!=0{a=b
goto a
}
g=10
return(d*g+e)*g+f-5327
}
func Fn34580(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=0
if l0<a{b=a
goto a
}
if uint32(l0)<=255{goto b
}
if 27<uint32(l0-8206){b=a
goto a
}
b=base.B2i32(uint32(l0-8232)<4294967272)
a:return b
b:c=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[196]))))
return int32(uint32(c)>>2)&1
}
func Fn34753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,e,l,f,n,g,c,o,d,h,p,i,q,r,j int32
var s,t,u,v int32
_=t
k=int32(*_u8(a,uint32(l0)+72))
if k==0{goto a
}
b=l0+8
e=int32(*_u16(a,uint32(l0)+12))
if e&1!=0{goto c
}
f=int32(*_u16(a,uint32(l1)+4))
if f&1!=0{goto a
}
n= *_i32(a,uint32(l0)+16)
g=base.I32_extend16_s(e)
if g<0{goto d
}
c=g>>5
e:o= *_i32(a,uint32(l1)+8)
d=base.I32_extend16_s(f)
if d<0{goto f
}
h=d>>5
g:if c!=h{goto a
}
p= *_i32(a,uint32(l1)+16)
if d&2!=0{goto h
}
i=p
i:q= *_i32(a,uint32(b)+16)
r=int32(*_u16(a,uint32(b)+4))
if r&2!=0{goto j
}
j=q
k:s=Fn37983(m,j,i,c<<1)
a=m.M
if base.B2i32(s==0)==0{goto a
}
l:t=Fn35527(m,l3,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return l3
a:Fn35503(m,l3)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return l3
c:l=int32(*_u16(a,uint32(l1)+4))
if l&1!=0{goto l
}
goto a
d:c=n
goto e
f:h=o
goto g
h:i=l1+6
goto i
j:j=l0+14
goto k
b:return 0
}
func Fn34889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,i,j,k,f,e,g,l,n,o,h,c int32
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l0))
if l0!=d{goto b
}
c:Fn34888(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if l1<0{c=b
goto a
}
k= *_i32(a,uint32(l0)+220)
if k<=l1{c=b
goto a
}
f= *_i32(a,uint32(l0)+224)
e=f+l1*12
g= *_i32(a,uint32(e))
if l2!=0{goto e
}
f:if l3!=0{goto g
}
h:c=int32(uint32(g)>>31)
a:return c
b:if d==0{c=b
goto a
}
i= *_i32(a,uint32(d))
if i!=d{c=b
goto a
}
goto c
d:return 0
e: *_i32(a,uint32(l2))=g&2147483647
goto f
g:if l1!=0{goto i
}
o= *_i32(a,uint32(f)+4)
h=o
j: *_i32(a,uint32(l3))=h
goto h
i:l= *_i32(a,uint32(e)+4)
n= *_i32(a,uint32(e-8))
h=l-n
goto j
}
func Fn34989(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,e,h,c,i,d int32
b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=b
f= *_i32(a,uint32(l0)+12)
if b<=f{d=65535
}else{g=1
e=b-g
*_i32(a,uint32(l0)+8)=e
h= *_i32(a,uint32(l0)+20)
c=int32(*_u16(a,uint32(h+e<<(uint(g)%32))))
if e<=f{d=c
}else{if c&64512!=56320{d=c
}else{i=int32(*_u16(a,uint32(h+b<<1-4)))
if i&64512!=55296{d=c
}else{*_i32(a,uint32(l0)+8)=b-2
d=c+i<<10-56613888
}
}
}
}
return d
}
func Fn35342(m*base.Module,l0 int32)int32{a:=m.M
var i,j,r,e,b,f,k,s,l,t,u,g,n,o,v,h int32
var c,p,w,x,y,q,d int32
i=45
j=Fn37989(m,l0,i)
a=m.M
r=int32(*_u8(a,uint32(j)))
if r==i{goto c
}
e=0
d:if e!=0{goto e
}
c=l0
f:p=0
w=Fn37997(m,c)
a=m.M
if w!=2{d=p
goto a
}
x=int32(*_i8(a,uint32(c)))
if base.B2i32(uint32((x&223-65)&255)<26)==0{d=p
goto a
}
y=int32(*_u8(a,uint32(c)+1))
if uint32((y-48)&255)<10{goto g
}
q=0
h:d=q
a:return d
c:e=j
goto d
e:b=l0
f=e
i:k=f-b
if k<0{goto j
}
l=k
k:if l!=2{goto b
}
t=int32(*_i8(a,uint32(b)))
if base.B2i32(uint32((t&223-65)&255)<26)==0{goto b
}
u=int32(*_u8(a,uint32(b)+1))
if uint32((u-48)&255)<10{d=b
goto a
}
b:g=f+1
n=45
o=Fn37989(m,g,n)
a=m.M
v=int32(*_u8(a,uint32(o)))
if v==n{goto l
}
h=0
m:if h!=0{b=g
f=h
goto i
}
c=g
goto f
j:s=Fn37997(m,b)
a=m.M
l=s
goto k
l:h=o
goto m
g:q=c
goto h
}
func Fn35395(m*base.Module,l0 int32)int32{a:=m.M
var J,K,L,b,N,O,P,h,f,r,s,Q,R,S,t,u int32
var v,w,i,x,j,k,y,d,z,c,T,U,V,l,g,A int32
var B,W,X,Y,C,D,E,F,n,G,o,p,H,e,I,Z int32
var aa,q,ab,ac,ad,ae int32
_=U
J=m.G0
K=m.G4
if J-K<65536{goto k
}
L=m.G0
m.G0=L-32
*_i32(a,uint32(l0))=26253436
b= *(*int32)(unsafe.Add(a,_consts[208]))
Fn35364(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l:O=Fn35392(m,l0,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto l
}
h=0
f= *_i32(a,uint32(b))
r=f&128
s=f&15
if s==h{j=h
k=h
goto b
}
Q=28255056
R= *(*int32)(unsafe.Add(a,_consts[145]))
if R!=Q{goto m
}
n:S= *(*int32)(unsafe.Add(a,_consts[146]))
t= *_i32(a,uint32(b)+4)
if S!=t&1073741823{goto d
}
if f&3!=1{goto e
}
u= *_i32(a,uint32(b)+20)
if u==0{goto e
}
*_i32(a,uint32(b)+20)=u-1
o:c= *(*int32)(unsafe.Add(a,_consts[208]))
Fn35364(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn35392(m,l0,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=0
g= *_i32(a,uint32(c))
A=g&128
B=g&15
if B==l{o=l
p=l
goto c
}
W=28255056
X= *(*int32)(unsafe.Add(a,_consts[145]))
if X!=W{goto p
}
q:Y= *(*int32)(unsafe.Add(a,_consts[146]))
C= *_i32(a,uint32(c)+4)
if Y!=C&1073741823{goto f
}
if g&3!=1{goto g
}
D= *_i32(a,uint32(c)+20)
if D==0{goto g
}
*_i32(a,uint32(c)+20)=D-1
r:Z= *_i32(a,uint32(l0)+4)
Fn35245(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
q= *_i32(a,uint32(l0)+40)
if q!=0{goto s
}
h: *_i32(a,uint32(l0)+40)=0
ae=m.G0
m.G0=ae+32
return l0
k:base.Wasm_trap_unreachable()
for{}
a:return 0
d:goto o
b:y=b+4
t:d= *_i32(a,uint32(y))
if d==d{goto u
}
z=d
v: *_i32(a,uint32(y))=z
if d!=d{goto t
}
if s==0{goto i
}
if r==0{goto i
}
*_i32(a,uint32(k)+80)=0
i:goto d
m:Fn37797(m)
a=m.M
goto n
e:if r!=0{goto w
}
x:v=t<<1&(f<<29)>>31&2147483647
w= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(b)+16)
*_i32(a,uint32(w))=i
x=28255056
if i==28255128{j=v
k=x
goto b
}
*_i32(a,uint32(i-4))=w
j=v
k=x
goto b
w: *(*int32)(unsafe.Add(a,_consts[147]))=b+16
goto x
u:z=j
goto v
f:goto r
c:H=c+4
y:e= *_i32(a,uint32(H))
if e==e{goto z
}
I=e
A: *_i32(a,uint32(H))=I
if e!=e{goto y
}
if B==0{goto j
}
if A==0{goto j
}
*_i32(a,uint32(p)+80)=0
j:goto f
p:Fn37797(m)
a=m.M
goto q
g:if A!=0{goto B
}
C:E=C<<1&(g<<29)>>31&2147483647
F= *_i32(a,uint32(c)+12)
n= *_i32(a,uint32(c)+16)
*_i32(a,uint32(F))=n
G=28255056
if n==28255128{o=E
p=G
goto c
}
*_i32(a,uint32(n-4))=F
o=E
p=G
goto c
B: *(*int32)(unsafe.Add(a,_consts[147]))=c+16
goto C
z:I=o
goto A
s:ab= *_i32(a,uint32(q))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto h
goto h
}
func Fn35470(m*base.Module)int32{a:=m.M
var b,e,j,k,l,f,c,g,n,o,p,h,d,q,r,i int32
b= -564
c:e= *_i32(a,uint32(b)+uint32(_consts[209]))
if e!=0{goto d
}
e: *_i64(a,uint32(b)+uint32(_consts[209]))=0
f=b+12
if f!=0{b=f
goto c
}
c= -304
f:g= *_i32(a,uint32(c)+uint32(_consts[210]))
if g!=0{goto g
}
b: *_i32(a,uint32(c)+uint32(_consts[210]))=0
h=c+4
if h!=0{c=h
goto f
}
d= -108
h:q= *_i32(a,uint32(d)+uint32(_consts[211]))
Fn34280(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+uint32(_consts[211]))=0
i=d+4
if i!=0{d=i
goto h
}
return 1
d:j=Fn35414(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn33742(m,j)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return 0
g:n=Fn35414(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn35577(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,c,n,x,o,I,e,J,p,f,K,d,y,z,L int32
var g,A,N,q,h,r,B,C,D,i,j,O,E,F,s,t int32
var k,G,P,u,l,H,v int32
w=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b==c{goto d
}
if b==0{v=w
goto b
}
if c==0{v=w
goto b
}
n=int32(*_i16(a,uint32(b)+4))
x=int32(*_u16(a,uint32(c)+4))
if x&1!=0{goto e
}
o=0
I= *_i32(a,uint32(b)+8)
if n<o{goto f
}
e=n>>5
g:J= *_i32(a,uint32(c)+16)
p=base.I32_extend16_s(x)
if p&2!=0{goto h
}
f=J
i:K= *_i32(a,uint32(c)+8)
if p<0{goto j
}
d=p>>5
k:y=0
if y<d{goto l
}
z=y
m:L=m.G0
g=L-16
m.G0=g
A=int32(*_u16(a,uint32(b)+4))
if A&1!=0{l=255
goto a
}
N= *_i32(a,uint32(b)+8)
q=base.I32_extend16_s(A)
if q<0{goto n
}
h=q>>5
o:if o<h{goto p
}
r=h
q:B=h-r
if e<B{goto r
}
C=B
s:D=0
if D<=e{goto t
}
i=D
u:if f!=0{goto v
}
j=0
w:O= *_i32(a,uint32(b)+16)
if q&2!=0{goto x
}
E=O
y:F=r<<1+E
if f!=0{goto z
}
s=0
A:t=f+s<<1
if F!=t{goto B
}
if j<0{goto C
}
u=j
D:if i==u{goto c
}
l=int32(uint32(i-u)>>24)|1
a:m.G0=g+16
H=base.I32_extend8_s(l)
E:v=base.B2i32(H==0)
b:return v
d:return 1
e:H=(n^ -1)&1
goto E
f:e=I
goto g
h:f=c+6
goto i
j:d=K
goto k
l:z=d
goto m
n:h=N
goto o
p:r=o
goto q
r:C=e
goto s
t:i=C
goto u
v:j=z
goto w
c:l=0
goto a
x:E=b+6
goto y
z:s=d&(d>>31)
goto A
B:k=0
*_i32(a,uint32(g)+12)=k
G=Fn35747(m,F,i,t,j,65536,k,k,g+12)
a=m.M
if G==k{goto c
}
l=int32(uint32(G)>>24)|1
goto a
C:P=Fn35766(m,t+s<<1)
a=m.M
u=P
goto D
}
func Fn35641(m*base.Module,l0 int32){a:=m.M
var d,h,b,i,e,j,f,k,c,l,g,n,o,p int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+4)
if d!=0{goto e
}
f:f= *_i32(a,uint32(l0)+8)
if f!=0{goto g
}
c:c= *_i32(a,uint32(l0)+16)
if c==0{goto d
}
if c==l0+20{goto d
}
Fn34280(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d:g=0
*_i32(a,uint32(l0)+84)=g
*_i32(a,uint32(l0)+16)=g
n= *_i32(a,uint32(l0)+96)
if n!=19700503{goto b
}
o= *_i32(a,uint32(l0)+100)
if o!=19641227{goto b
}
Fn34280(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:return
e:Fn35368(m,28252868)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=d
h:i= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=i-1
e= *_i32(a,uint32(b)+8)
if e!=0{b=e
goto h
}
j= *(*int32)(unsafe.Add(a,_consts[212]))
Fn37808(m,j)
a=m.M
goto f
a:return
g:Fn34280(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
goto c
}
func Fn35672(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,O,b,w,x,y,z,c,A,d,e,i,B,j,f,k int32
var P,C,D,E,l,n,Q,o,F,G,g,p,H,q,h,r int32
var R,I,J,K,s,t,S,u,L,N int32
v=0
O=m.G0
b=O-32
m.G0=b
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w))
*_i32(a,uint32(b)+28)=x
y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(y))
*_i32(a,uint32(b)+24)=z
c= *_i32(a,uint32(y)+4)
A= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+8)=z
d= *_i32(a,uint32(b+12))
e= *_i32(a,uint32(b+8))
if d==e{goto e
}
i=0
if d==i{o=i
goto a
}
if e==0{o=i
goto a
}
B=int32(*_u8(a,uint32(d)))
if B==0{l=e
n=v
goto b
}
j=B
f=e
k=d+1
f:P=int32(*_u8(a,uint32(f)))
if P!=j&255{goto g
}
C=1
D=f+C
E=int32(*_u8(a,uint32(k)))
if E!=0{j=E
f=D
k=k+C
goto f
}
l=D
n=v
b:Q=int32(*_u8(a,uint32(l)))
o=base.B2i32(Q==n&255)
a:F=o
h:if F!=0{goto i
}
N=0
j:m.G0=b+32
return N
e:F=1
goto h
g:l=f
n=j
goto b
i: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=c
G=0
g= *_i32(a,uint32(b+4))
if g==c{goto k
}
p=0
if g==p{u=p
goto c
}
if c==0{u=p
goto c
}
H=int32(*_u8(a,uint32(g)))
if H==0{s=c
t=G
goto d
}
q=H
h=c
r=g+1
l:R=int32(*_u8(a,uint32(h)))
if R!=q&255{goto m
}
I=1
J=h+I
K=int32(*_u8(a,uint32(r)))
if K!=0{q=K
h=J
r=r+I
goto l
}
s=J
t=G
d:S=int32(*_u8(a,uint32(s)))
u=base.B2i32(S==t&255)
c:L=u
n:N=base.B2i32(L!=0)
goto j
k:L=1
goto n
m:s=h
t=q
goto d
}
func Fn35796(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var f,g,j,d,c,k,h,l,n,i,o,p,b int32
var e,q,r int64
f= -1
e= *_i64(a,uint32(l0)+32)
if l1<e{c=f
goto b
}
q=int64(*_i32(a,uint32(l0)+28))
if e+q<=l1{c=f
goto b
}
g=base.I32_wrap_i64(l1-e)
*_i32(a,uint32(l0)+40)=g
j= *_i32(a,uint32(l0)+48)
d=int32(*_u16(a,uint32(j+g<<1)))
if d&63488!=55296{b=d
goto a
}
c=d
b:Fn35793(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
r= *_i64(a,uint32(l0)+32)
if l1<r{b=c
goto a
}
h= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l0)+44)
if l<=h{b=c
goto a
}
n= *_i32(a,uint32(l0)+48)
i=int32(*_u16(a,uint32(n+h<<1)))
if i&63488!=55296{b=i
goto a
}
o=Fn35795(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
b=o
a:return b
c:return 0
}
func Fn35874(m*base.Module,l0 int32)int32{a:=m.M
var d,j,k,l,n,e,f,b,g,o,h,p,q,r,c,i int32
var s,t,u int32
d=0
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
*_i32(a,uint32(l0))=26276404
n= *_i32(a,uint32(l0)+16)
if n==0{goto a
}
e= *_i32(a,uint32(l0)+4)
if e<=0{goto a
}
f=e
b=d
g=d
c:o= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(o+b))
if h!=0{goto d
}
c=f
e:i=g+1
if i<c{f=c
b=b+4
g=i
goto c
}
a: *_i32(a,uint32(l0)+4)=0
s= *_i32(a,uint32(l0)+12)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
*_i32(a,uint32(l0)+12)=0
u=m.G0
m.G0=u+32
return l0
b:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l0)+16)
m.T0[p].(func(*base.Module,int32))(m,h)
a=m.M
q=m.ExcPending
if q==0{r= *_i32(a,uint32(l0)+4)
c=r
goto e
}
f:return 0
}
func Fn35967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,o,e,f,w,x,y,z,b,A,B,C,D,E,F,G int32
var i,j,k,p,l,c,d,n,H,I,q,r,s,g,h,J int32
var K,L,t,u int32
v= *_i32(a,uint32(l0))
o= *_i32(a,uint32(v)+36)
if o!=0{goto f
}
g:return 0
f:e=o
h:f= *_i32(a,uint32(e)+36)
w= *_i32(a,uint32(f)+4)
x= *_i32(a,uint32(f)+12)
y=Fn35981(m,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if l1!=0{goto i
}
j:u= *_i32(a,uint32(e)+44)
if u!=0{e=u
goto h
}
goto g
c:return 0
i:b=l1
k:A= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(b)+12)
C=Fn35981(m,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C!=y{goto a
}
E= *_i32(a,uint32(f)+4)
F= *_i32(a,uint32(b)+4)
G=Fn37990(m,E,F)
a=m.M
if G!=0{goto a
}
i= *_i32(a,uint32(f)+8)
if i==0{goto a
}
j= *_i32(a,uint32(b)+8)
if j==0{goto a
}
k=0
p=int32(*_u8(a,uint32(j)))
if p==k{g=i
h=k
goto b
}
l=j+1
c=i
d=p
l:n=int32(*_u8(a,uint32(c)))
if n==0{goto m
}
if d==n{goto d
}
H=Fn37838(m,d)
a=m.M
I=Fn37838(m,n)
a=m.M
if H==I{goto d
}
g=c
h=d
b:J=Fn37838(m,h)
a=m.M
K=int32(*_u8(a,uint32(g)))
L=Fn37838(m,K)
a=m.M
if J-L==0{return e
}
a:t= *_i32(a,uint32(b))
if t!=0{b=t
goto k
}
goto j
e:g=r
h=k
goto b
m:g=c
h=d
goto b
d:q=1
r=c+q
s=int32(*_u8(a,uint32(l)))
if s!=0{l=l+q
c=r
d=s
goto l
}
goto e
goto e
}
func Fn35974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,i,f,g,h,j,k,l int32
if l1!=0{goto b
}
Fn37790(m,9260507,9121030,1081,8867640)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260493,9121030,1083,8867640)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9260506,9121030,1082,8867640)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(l1))
if c==0{goto d
}
if l2==0{goto c
}
b= -1
d= *_i32(a,uint32(l2))
if b<=d{goto e
}
g=b
h=b
f: *_i32(a,uint32(l2))=h
return g
e:e=d+1
i= *_i32(a,uint32(c+e<<2))
if i!=0{goto g
}
f= -1
h:g=0
h=f
goto f
g:f=e
goto h
a:return 0
}
func Fn35976(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,b,g,h,i,j,c,k,l,n,e,o,p int32
var q int64
_=p
d= *_i32(a,uint32(l1))
if d==0{goto c
}
i=Fn37997(m,d)
a=m.M
j=Fn37997(m,l2)
a=m.M
c=Fn36089(m,d,i+j+2,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1))=c
if c!=0{goto d
}
e: *_i32(a,uint32(l0)+4)= -10
return-1
b:e= *_i32(a,uint32(l1))
o=Fn37997(m,e)
a=m.M
p=Fn37991(m,o+e,l2)
a=m.M
return 0
d:l=Fn37997(m,c)
a=m.M
n=10
*_u16(a,uint32(l+c))=uint16(n)
goto b
c:f=Fn37997(m,l2)
a=m.M
b=Fn36085(m,f+11,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1))=b
if b==0{goto e
}
h= *(*int32)(unsafe.Add(a,_consts[213]))
*_i32(a,uint32(b)+7)=h
q= *(*int64)(unsafe.Add(a,_consts[214]))
*_i64(a,uint32(b))=q
goto b
a:return 0
}
func Fn36346(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,u,v,n,o,e,p,f,g,h,q,r,s,i,w int32
var b,j,k,x,t,c int32
_=w
d=0
if uint32(l1)<=14{goto b
}
n=l1-15
if 1<uint32(n){goto c
}
o= *_i32(a,uint32(n<<2)+uint32(_consts[216]))
e=0
p=o+4
f= *_i32(a,uint32(o))
if f!=0{goto d
}
k=e
e:if uint32(k)<uint32(f){goto f
}
t=e
g:c=t
a:return c
b:if uint32(l0)<=127{goto h
}
if base.B2i32(l1!=12)&base.B2i32(l1&13!=5)!=0{c=d
goto a
}
if uint32(l0)<=255{goto i
}
if 65535<uint32(l0){c=d
goto a
}
v= *_i32(a,uint32(int32(uint32(l0)>>6)&67108860)+uint32(_consts[217]))
if v!=2{c=d
goto a
}
return 1
h:l=1
u=int32(*_u16(a,uint32(l0<<(uint(l)%32))+uint32(_consts[215])))
return int32(uint32(u)>>(uint(l1)%32))&l
i:return 0
c:return-6
d:g=f
h=e
j:q=g+h
r=1
s=int32(uint32(q)>>(uint(r)%32))
i= *_i32(a,uint32(p+(q<<2|4)))
w=base.B2i32(uint32(i)<uint32(l0))
if uint32(i)<uint32(l0){goto k
}
b=h
l:if uint32(i)<uint32(l0){goto m
}
j=s
n:if uint32(b)<uint32(j){g=j
h=b
goto j
}
k=b
goto e
k:b=s+r
goto l
m:j=g
goto n
f:x= *_i32(a,uint32(p+k<<3))
t=base.B2i32(uint32(x)<=uint32(l0))
goto g
}
func Fn36479(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,bh,b,bi,ax,bj,ay,bk,az,aA,aB,c,aC,bl,d,aD int32
var aE,aF,N,O,s,aG,P,aH,Q,R,t,aI,S,aJ,u,T int32
var v,aK,U,aL,V,aM,f,g,j,q,bm,W,w,x,X,aN int32
var Y,aO,aP,Z,y,z,aa,aQ,aR,aS,ab,A,ac,aT,ad,aU int32
var aV,ae,k,o,aW,bn,aX,e,aY,aZ,a0,af,ag,B,a1,ah int32
var a2,ai,aj,C,a3,ak,a4,D,al,E,a5,am,a6,an,a7,h int32
var i,l,r,bo,ao,F,G,ap,a8,aq,a9,ba,ar,H,I,as int32
var bb,bc,bd,at,J,au,be,av,bf,bg,aw,n,p,bp,bq,br int32
var bs,K int32
L=0
bh=m.G0
b=bh-256
m.G0=b
if l0!=L{}
if l0==0{goto q
}
bi= *_i32(a,uint32(l0)+36)
ax=bi
r:if ax==1{K=L
goto e
}
bj=int32(*_u8(a,uint32(l0)+1))
if bj&8!=0{goto s
}
br=Fn36567(m,l0+8,l1,l2)
a=m.M
bs=m.ExcPending
if bs!=0{goto f
}
K=br
e:m.G0=b+256
return K
q:ax=0
goto r
s:ay= *_i32(a,uint32(l0)+544)
if ay==0{goto t
}
bk= *_i32(a,uint32(ay)+4)
az=bk
u:aA=az+l2
if 250<uint32(aA){K=L
goto e
}
aB= *_i32(a,uint32(l0)+544)
if aB!=0{goto v
}
c=0
w:aC= *_i32(a,uint32(l0)+544)
if aC==0{goto x
}
bl= *_i32(a,uint32(aC)+4)
d=bl
y:if(b^c)&3!=0{goto z
}
aD=0
aE=base.B2i32(d!=aD)
if c&3==aD{goto A
}
if d==0{goto B
}
aF=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(aF)
if aF==0{goto C
}
N=1
O=b+N
s=d-N
aG=0
P=c+N
if P&3==aG{goto g
}
if s==0{goto g
}
aH=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(O))=uint8(aH)
if aH==0{k=s
o=O
goto a
}
Q=2
R=b+Q
t=d-Q
aI=0
S=c+Q
if S&3==aI{goto h
}
if t==0{goto h
}
aJ=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(R))=uint8(aJ)
if aJ==0{k=t
o=R
goto a
}
u=3
T=b+u
v=d-u
aK=0
U=c+u
if U&u==aK{goto i
}
if v==0{goto i
}
aL=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(aL)
if aL==0{k=v
o=T
goto a
}
V=4
aM=d-V
f=aM
g=b+V
j=c+V
q=base.B2i32(aM!=0)
c:if q==0{ae=g
goto j
}
bm=int32(*_u8(a,uint32(j)))
if bm==0{goto D
}
if uint32(f)<4{y=f
z=g
aa=j
goto k
}
W=f
w=g
x=j
E:X= *_i32(a,uint32(x))
aN= -2139062144
if(16843008-X|X)&aN!=aN{aQ=W
aR=w
aS=x
goto F
}
*_i32(a,uint32(w))=X
Y=4
aO=w+Y
aP=x+Y
Z=W-Y
if 3<uint32(Z){W=Z
w=aO
x=aP
goto E
}
y=Z
z=aO
aa=aP
k:if y==0{ae=z
goto j
}
aQ=y
aR=z
aS=aa
F:ab=aQ
A=aR
ac=aS
G:aT=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(A))=uint8(aT)
if aT==0{goto H
}
ad=1
aU=A+ad
aV=ab-ad
if aV!=0{ab=aV
A=aU
ac=ac+ad
goto G
}
ae=aU
j:k=0
o=ae
a:if k!=0{goto I
}
J:aW= *_i32(a,uint32(l0)+544)
if aW==0{goto K
}
bn= *_i32(a,uint32(aW)+4)
aX=bn
L:e=b+aX
if(e^l1)&3!=0{goto M
}
aY=0
aZ=base.B2i32(l2!=aY)
if l1&3==aY{goto N
}
if l2==0{goto O
}
a0=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(e))=uint8(a0)
if a0==0{goto P
}
af=1
ag=e+af
B=l2-af
a1=0
ah=l1+af
if ah&3==a1{goto l
}
if B==0{goto l
}
a2=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(ag))=uint8(a2)
if a2==0{n=B
p=ag
goto b
}
ai=2
aj=e+ai
C=l2-ai
a3=0
ak=l1+ai
if ak&3==a3{goto m
}
if C==0{goto m
}
a4=int32(*_u8(a,uint32(ak)))
*_u8(a,uint32(aj))=uint8(a4)
if a4==0{n=C
p=aj
goto b
}
D=3
al=e+D
E=l2-D
a5=0
am=l1+D
if am&D==a5{goto n
}
if E==0{goto n
}
a6=int32(*_u8(a,uint32(am)))
*_u8(a,uint32(al))=uint8(a6)
if a6==0{n=E
p=al
goto b
}
an=4
a7=l2-an
h=a7
i=e+an
l=l1+an
r=base.B2i32(a7!=0)
d:if r==0{aw=i
goto o
}
bo=int32(*_u8(a,uint32(l)))
if bo==0{goto Q
}
if uint32(h)<4{H=h
I=i
as=l
goto p
}
ao=h
F=i
G=l
R:ap= *_i32(a,uint32(G))
a8= -2139062144
if(16843008-ap|ap)&a8!=a8{bb=ao
bc=F
bd=G
goto S
}
*_i32(a,uint32(F))=ap
aq=4
a9=F+aq
ba=G+aq
ar=ao-aq
if 3<uint32(ar){ao=ar
F=a9
G=ba
goto R
}
H=ar
I=a9
as=ba
p:if H==0{aw=I
goto o
}
bb=H
bc=I
bd=as
S:at=bb
J=bc
au=bd
T:be=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(J))=uint8(be)
if be==0{goto U
}
av=1
bf=J+av
bg=at-av
if bg!=0{at=bg
J=bf
au=au+av
goto T
}
aw=bf
o:n=0
p=aw
b:if n!=0{goto V
}
W:bp=Fn36567(m,l0+8,b,aA)
a=m.M
bq=m.ExcPending
if bq!=0{goto f
}
K=bp
goto e
t:az=0
goto u
v:c=aB+8
goto w
x:d=0
goto y
z:y=d
z=b
aa=c
goto k
A:f=d
g=b
j=c
q=aE
goto c
B:f=d
g=b
j=c
q=aE
goto c
C:k=d
o=b
goto a
g:f=s
g=O
j=P
q=base.B2i32(s!=aG)
goto c
h:f=t
g=R
j=S
q=base.B2i32(t!=aI)
goto c
i:f=v
g=T
j=U
q=base.B2i32(v!=aK)
goto c
D:k=f
o=g
goto a
H:k=ab
o=A
goto a
I:base.MemoryFill(m,o,int32(0),k)
goto J
K:aX=0
goto L
M:H=l2
I=e
as=l1
goto p
N:h=l2
i=e
l=l1
r=aZ
goto d
O:h=l2
i=e
l=l1
r=aZ
goto d
P:n=l2
p=e
goto b
l:h=B
i=ag
l=ah
r=base.B2i32(B!=a1)
goto d
m:h=C
i=aj
l=ak
r=base.B2i32(C!=a3)
goto d
n:h=E
i=al
l=am
r=base.B2i32(E!=a5)
goto d
Q:n=h
p=i
goto b
U:n=at
p=J
goto b
V:base.MemoryFill(m,p,int32(0),n)
goto W
f:return 0
}
func Fn36486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,k,c,e,d,g,l,n,h,o,i,p,q,f int32
j=m.G0
b=j-16
m.G0=b
if l0==0{f=38
goto a
}
if l1!=0{goto b
}
c=0
c:if c!=0{goto d
}
e=9
e: *_i32(a,uint32(b)+12)=e
if c!=0{goto f
}
d=8454998
g: *_i32(a,uint32(b)+8)=d
if uint32(e)<255{goto h
}
g=0
i:if g==0{goto j
}
if l2!=0{goto k
}
h=11211
l:o=int32(*_u8(a,uint32(d)))
if o==47{goto m
}
i=0
n:p=Fn36485(m,l0,b+8,h,l3,i)
a=m.M
q=m.ExcPending
if q!=0{goto o
}
f=p
a:m.G0=b+16
return f
b:k=Fn37997(m,l1)
a=m.M
c=k
goto c
d:e=c
goto e
f:d=l1
goto g
h:g=d
goto i
j:l=Fn36456(m,l0,38,9406060,9074054,25)
a=m.M
n=m.ExcPending
if n==0{f=l
goto a
}
o:return 0
k:h=l2
goto l
m:i=2
goto n
}
func Fn36519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,e,f,g,c,h,i,j,k,d,l,n,o int32
b=l0+292
e= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=e
f=Fn36557(m,b,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
switch f{case 0,15:goto c
default:d=0
}
b:if d!=0{goto d
}
e:return
c:c=1
h=Fn36556(m,b,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
switch h{case 0,15,21,22,23,24,25,32,42:goto f
default:d=c
goto b
}
a:return
f:j= *_i32(a,uint32(b))
k=0
*_u8(a,uint32(j))=uint8(k)
d=c
goto b
d:l= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=l
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3)+4)=n-o
goto e
}
func Fn36560(m*base.Module,l0 int32){a:=m.M
var f,g,h,d,b,i,j,k,e,c,l,n,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
if l0!=0{goto d
}
a:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
b= *_i32(a,uint32(l0)+12)
if b!=0{goto e
}
Fn38023(m,d)
a=m.M
b:e=int32(*_u8(a,uint32(l0)+16))
if e&1!=0{goto f
}
p=e&252
*_u8(a,uint32(l0)+16)=uint8(p)
goto a
e:i= *_i32(a,uint32(b)+508)
j= *_i32(a,uint32(b)+496)
m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,d,i)
a=m.M
k=m.ExcPending
if k==0{goto b
}
g:return
f:c= *_i32(a,uint32(l0)+12)
if c==0{Fn38023(m,l0)
a=m.M
goto a
}
l= *_i32(a,uint32(c)+508)
n= *_i32(a,uint32(c)+496)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,c,l0,l)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
goto a
goto a
}
func Fn36694(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,b,j,k,l,f,n,c,o,p,g,q,r,h,d int32
e=0
i=m.G0
b=i-32
m.G0=b
j=Fn36688(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{d=e
goto b
}
l= *_i32(a,uint32(l0)+768)
f= *_i32(a,uint32(l)+12)
if f==0{goto c
}
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+20)=4294967300
c=Fn36661(m,l0,f,b+16,b+12,b+20,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto d
}
p= *_i32(a,uint32(c)+28)
g=p
e:Fn36628(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+16)
if g==1{goto f
}
h=0
g:d=h
b:m.G0=b+32
return d
a:return 0
c: *_i32(a,uint32(b))=8895262
Fn36713(m,l0,8615297,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=e
goto b
d:g=7
goto e
f:h=r
goto g
}
func Fn36958(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,d,e,h,f,i,j,k,l,c,n,b int32
a=0
d=int32(*(*uint8)(unsafe.Add(g,uint32(l0))))
if uint32((d-58)&255)<246{b=a
goto a
}
e=a
h=d
f=a
b:if 429496729<uint32(f){b=a
goto a
}
i=h&255-48
j=f*10
if uint32(j^-1)<uint32(i){b=a
goto a
}
k=i+j
l=1
c=e+l
n=int32(*(*uint8)(unsafe.Add(g,uint32(l0+e+l))))
if 245<uint32((n-58)&255){e=c
h=n
f=k
goto b
}
if c==0{b=a
goto a
}
if base.B2i32(d==48)&base.B2i32(c!=1)!=0{b=a
goto a
}
*(*int32)(unsafe.Add(g,uint32(l1)))=k
b=l0+c
a:return b
}
func Fn36962(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32)int32{b:=m.M
var d,g,a,h,e,i,j,f,c int32
d=0
g=m.G0
a=g-16
m.G0=a
base.MemoryFill(m,l0,d,int32(128))
if base.B2i32(uint32(l4)<2147483649)&base.B2i32(uint64(l2|l3)<=4294967295)==d{goto c
}
if base.B2i32(8191<uint32(l4))&base.B2i32(l3!=0)==0{goto d
}
Fn37028(m,a,16)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
e=0
i=Fn36959(m,base.I32_wrap_i64(l3),int32(uint32(l4)>>10),1,l1,base.I32_wrap_i64(l2),a,16,e,32,l0,128,2)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto e
}
f=e
f:c=f
b:m.G0=a+16
return c
c: *(*int32)(unsafe.Add(b,_consts[35]))=22
c= -1
goto b
d: *(*int32)(unsafe.Add(b,_consts[35]))=28
c= -1
goto b
a:return 0
e:f= -1
goto f
}
func Fn37309(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,b,j,k,l,n,o,p,q,r,s,t int32
var u,d,c float64
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if 2<=uint32(l1){goto e
}
if l1!=1{goto f
}
b=Fn16150(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
if k!=0{goto g
}
d=Fn37336(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{c=d
goto c
}
o= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=d
c:q=Fn16173(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn16145(m,l0,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=m.G0
m.G0=t+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn16139(m,l0,12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
f:u=Fn37336(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=u
goto c
g:Fn16139(m,l0,11)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
}
func Fn37322(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,i,b,j,k,l,n,o,p,q,r,s,t int32
var u,d,c float64
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if 2<=l1{goto e
}
if l1!=1{goto f
}
b=Fn16150(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
if k!=0{goto g
}
d=Fn37338(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{c=d
goto c
}
o= *(*int32)(unsafe.Add(a,_consts[14]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=d
c:q=Fn16173(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn16145(m,l0,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=m.G0
m.G0=t+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn16139(m,l0,12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
f:u=Fn37338(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=u
goto c
g:Fn16139(m,l0,11)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
}
func Fn37487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,c,i,j,b,d,e int32
var k,g,l,f int64
_=l
h=m.G0
c=h-16
m.G0=c
k= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(c)+8)=k
g=m.T0[l1].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,l0,l2,c+8,8,14)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if g<0{goto c
}
b=Fn38022(m,64)
a=m.M
if b==0{goto d
}
d=0
*_i32(a,uint32(b)+8)=d
f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+32)=f
*_u8(a,uint32(b)+40)=uint8(d)
*_i64(a,uint32(b)+44)=4294967296
Fn1855(m,b+12)
a=m.M
*_i64(a,uint32(b)+56)=f
*_u16(a,uint32(b)+52)=uint16(d)
e:if b==0{goto f
}
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+24)=g&9223372036854726911
e=b
b:m.G0=c+16
return e
a:return 0
c:if l3!=0{goto g
}
h:l=m.T0[l1].(func(*base.Module,int32,int32,int32,int64,int32)int64)(m,l0,l2,l3,12,4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
goto b
g: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=18
goto h
d:Fn37398(m,l3,14,0)
a=m.M
goto e
f:e=0
goto b
}
func Fn37673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,j,c,f,g,d,h,k,l,i int32
e=5
if l3==e{goto d
}
a:i=8
e:return i
d:b=Fn37541(m,96,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{i=e
goto e
}
c=int32(*_u8(a,uint32(l2)))
if 224<uint32(c){goto c
}
f=base.I32_div_u_s(c,int32(45))
*_i32(a,uint32(b)+20)=f
g=(f*-45+c)&255
d=base.I32_div_u_s(g,int32(9))
*_i32(a,uint32(b)+16)=d
h=d*-9+g
*_i32(a,uint32(b)+12)=h
if 4<uint32(d+h){goto c
}
k= *_i32(a,uint32(l2)+1)
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=k
*_i32(a,uint32(l0))=b
return 0
b:return 0
c:Fn37542(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn37739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{b:=m.M
var g,a,h,c,i,j,f,d,k,e int32
g=m.G0
a=g-48
m.G0=a
if l3<0{*(*int32)(unsafe.Add(b,_consts[35]))=28
e= -1
}else{*(*int32)(unsafe.Add(b,uint32(a)+44))=l2
*(*int32)(unsafe.Add(b,uint32(a)+40))=l1
h=m.Wasi_snapshot_preview1.Fd_pread(m,l0,a+40,int32(1),l3,a+36)
b=m.M
c=h&65535
if c!=0{if c!=76{d=c
}else{i=Fn37746(m,l0,a+8)
b=m.M
if i!=0{d=76
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
if j&2!=0{f=70
}else{f=8
}
d=f
}
}
*(*int32)(unsafe.Add(b,_consts[35]))=d
e= -1
}else{k= *(*int32)(unsafe.Add(b,uint32(a)+36))
e=k
}
}
m.G0=a+48
return e
}
func Fn37740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{b:=m.M
var g,a,h,c,i,j,f,d,k,e int32
g=m.G0
a=g-48
m.G0=a
if l3<0{*(*int32)(unsafe.Add(b,_consts[35]))=28
e= -1
}else{*(*int32)(unsafe.Add(b,uint32(a)+44))=l2
*(*int32)(unsafe.Add(b,uint32(a)+40))=l1
h=m.Wasi_snapshot_preview1.Fd_pwrite(m,l0,a+40,int32(1),l3,a+36)
b=m.M
c=h&65535
if c!=0{if c!=76{d=c
}else{i=Fn37746(m,l0,a+8)
b=m.M
if i!=0{d=76
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
if j&64!=0{f=70
}else{f=8
}
d=f
}
}
*(*int32)(unsafe.Add(b,_consts[35]))=d
e= -1
}else{k= *(*int32)(unsafe.Add(b,uint32(a)+36))
e=k
}
}
m.G0=a+48
return e
}
func Fn37848(m*base.Module,l0 int32)int32{q:=m.M
var i,j,a,b,c,k,l,r,d,e,f,n,o,g,p,h int32
_=r
i=28711
if l0==i{h=17005
goto a
}
j=3439
a=i
b=6879
c=j
k=j
l=0
b:if b==1{h=0
goto a
}
r=base.B2i32(uint32(l0)<uint32(a))
if uint32(l0)<uint32(a){goto c
}
d=k
d:if uint32(l0)<uint32(a){goto e
}
e=b-c
f:f=1
n=int32(uint32(e)>>(uint(f)%32))
o=d+n
g=int32(*(*uint16)(unsafe.Add(q,uint32(o<<(uint(f)%32))+uint32(_consts[218]))))
p=int32(*(*uint16)(unsafe.Add(q,uint32(int32(uint32(g)>>8)*188+g&255<<(uint(f)%32))+uint32(_consts[219]))))
if l0!=p{a=p
b=e
c=n
k=o
l=d
goto b
}
h=g+8481
a:return h
c:d=l
goto d
e:e=c
goto f
}
func Fn37863(m*base.Module,l0 float64,l1 float64)float64{var b,a,c,d,e float64
b=float64(1)
a=base.F64_mul(l0,l0)
c=base.F64_mul(a,float64(0.5))
d=base.F64_sub(b,c)
e=base.F64_mul(a,a)
return base.F64_add(d,base.F64_add(base.F64_sub(base.F64_sub(b,d),c),base.F64_sub(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(e,e),base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(l0,l1))))
}
func Fn37893(m*base.Module,l0 float64)float64{var g,a,r,h,i,s,c,k,t,d,u,v,w,f,x,y float64
var l,z,A,B,n,b,F,C,D float64
var o,p int64
var j,E,q,e int32
g=base.F64_copysign(float64(0.5),l0)
a=base.F64_abs(l0)
o=base.I64_reinterpret_f64(a)
if uint64(o)<=4649454526309335039{goto e
}
F=Fn37872(m,base.F64_add(a,float64(-1416.0996898839683)))
C=float64(2.247116418577895e+307)
D=base.F64_mul(base.F64_add(g,g),base.F64_mul(base.F64_mul(F,C),C))
f:return D
e:p=base.I64_reinterpret_f64(a)
j=base.I32_wrap_i64(int64(uint64(p)>>32))&2147483647
if 1078159482<=uint32(j){goto g
}
if uint32(j)<1071001155{goto h
}
if 1072734897<uint32(j){goto b
}
if 0<=p{goto i
}
q= -1
h=float64(-1.9082149292705877e-10)
i=base.F64_add(a,float64(0.6931471803691238))
c:s=base.F64_sub(i,h)
c=s
e=q
k=base.F64_sub(base.F64_sub(i,s),h)
j:t=base.F64_mul(c,float64(0.5))
d=base.F64_mul(c,t)
u=base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
v=base.F64_sub(float64(3),base.F64_mul(u,t))
w=base.F64_mul(d,base.F64_div(base.F64_sub(u,v),base.F64_sub(float64(6),base.F64_mul(c,v))))
if e==0{goto k
}
f=base.F64_sub(base.F64_sub(base.F64_mul(c,base.F64_sub(w,k)),k),d)
switch e+1{case 0:goto l
default:case 2:goto m
}
y=base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023)<<52)
if 57<=uint32(e){goto n
}
A=base.F64_reinterpret_i64(base.I64_extend_i32_u(e^1023)<<52)
if uint32(e)<=19{goto o
}
B=base.F64_add(base.F64_sub(c,base.F64_add(f,A)),float64(1))
p:n=base.F64_mul(B,y)
d:b=n
a:if uint64(o)<=4607182418800017407{goto q
}
return base.F64_mul(g,base.F64_add(b,base.F64_div(b,base.F64_add(b,float64(1)))))
h:if uint32(j)<1016070144{n=a
goto d
}
c=a
e=0
k=float64(0)
goto j
b:E=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),a)))
r=base.F64_convert_i32_s(E)
q=E
h=base.F64_mul(r,float64(1.9082149292705877e-10))
i=base.F64_add(a,base.F64_mul(r,float64(-0.6931471803691238)))
goto c
g:if base.F64_ne(a,a)!=0{n=a
goto d
}
if p<0{goto r
}
if base.F64_gt(a,float64(709.782712893384))==0{goto b
}
b=base.F64_mul(a,float64(8.98846567431158e+307))
goto a
r:b=float64(-1)
goto a
i:q=1
h=float64(1.9082149292705877e-10)
i=base.F64_add(a,float64(-0.6931471803691238))
goto c
k:b=base.F64_sub(c,base.F64_sub(base.F64_mul(c,w),d))
goto a
m:if base.F64_lt(c,float64(-0.25))!=0{goto s
}
x=base.F64_sub(c,f)
b=base.F64_add(base.F64_add(x,x),float64(1))
goto a
l:b=base.F64_add(base.F64_mul(base.F64_sub(c,f),float64(0.5)),float64(-0.5))
goto a
s:b=base.F64_mul(base.F64_sub(f,base.F64_add(c,float64(0.5))),float64(-2))
goto a
n:l=base.F64_add(base.F64_sub(c,f),float64(1))
if e==1024{goto t
}
z=base.F64_mul(l,y)
u:b=base.F64_add(z,float64(-1))
goto a
t:z=base.F64_mul(base.F64_add(l,l),float64(8.98846567431158e+307))
goto u
o:B=base.F64_add(base.F64_sub(float64(1),A),base.F64_sub(c,f))
goto p
q:if uint64(o)<4490088828488384512{D=l0
goto f
}
return base.F64_mul(g,base.F64_sub(base.F64_add(b,b),base.F64_div(base.F64_mul(b,b),base.F64_add(b,float64(1)))))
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
