//go:build !arm64 && !amd64

package p252
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p251"
"unsafe"
)
func Fn218(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,d,j,k,l,n,o,p,q,r,c,s int32
var e int32
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
h=int32(*_u8(a,uint32(l0)+24))
i= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
if h==8{goto b
}
d=0
c:j=Fn11539(m,g,d,8603560,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+32
return
b:d=l0+16
goto c
a:return
d:l= *_i32(a,uint32(b)+28)
n= *_i32(a,uint32(b)+24)
o= *_i32(a,uint32(b)+20)
p=Fn219(m,l,n,o,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto f
}
e=2
g: *_i32(a,uint32(l1)+8)=e
goto e
f:r= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(r))
s= *_i32(a,uint32(c))
*_i32(a,uint32(c))=s+1
*_i32(a,uint32(l1))=c
e=776
goto g
}
func Fn434(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,b,j,k,l,c,n,o,p,q int32
var r,s,t,u int64
_=e
d= *(*int32)(unsafe.Add(a,_consts[1]))
e=Fn11547(m,l0,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
r=int64(*_u32(a,uint32(l1)+12))
Fn11574(m,l0,8798479,5,r)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
s=int64(*_i32(a,uint32(l1)+4))
Fn11574(m,l0,8984818,4,s)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
t=int64(*_i32(a,uint32(l1)+40))
Fn11574(m,l0,8746707,6,t)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l1)+8)
if b!=0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[2]))
Fn11576(m,l0,8965495,7,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d:c= *_i32(a,uint32(l1)+16)
if c!=0{goto e
}
o= *(*int32)(unsafe.Add(a,_consts[2]))
Fn11576(m,l0,8947381,4,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:u=int64(*_i32(a,uint32(l1)+20))
Fn11574(m,l0,8928476,4,u)
a=m.M
q=m.ExcPending
if q==0{return
}
a:return
c:Fn11577(m,l0,8965495,7,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto d
e:Fn11577(m,l0,8947381,4,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn457(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,c,b,d,e int32
if l1==0{goto c
}
a=l0
c=l1
d:b=int32(*(*uint8)(unsafe.Add(f,uint32(a))))
switch b-33{case 0,2,3,4,5,6,9,10,12,13,61,62,63,91,93:goto a
default:}
if uint32((b-48)&255)<10{goto a
}
if uint32((b&223-65)&255)<=25{goto a
}
return 1
c:return 1
b:return 0
a:d=1
e=c-d
if e!=0{a=a+d
c=e
goto d
}
goto b
goto b
}
func Fn633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,c,d,l,e,i,f,n,g,o,p,q,h,r,s,t int32
var j,u,v,b int32
k=m.G0
c=k-16
m.G0=c
*_i32(a,uint32(l3))=0
d=1
l= *(*int32)(unsafe.Add(a,_consts[3]))
e=Fn18785(m,l0+24,l)
a=m.M
if e==0{b=d
goto a
}
i= *_i32(a,uint32(e)+4)
if i==0{b=d
goto a
}
f= *_i32(a,uint32(i)+100)
if f==0{b=d
goto a
}
n= *_i32(a,uint32(f)+24)
if n==0{b=d
goto a
}
g=0
o=Fn636(m,e,f+24,l1,l2,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=0{b=g
goto a
}
q=int32(*_u8(a,uint32(c)+8))
if q!=1{goto c
}
d:b=1
a:m.G0=c+16
return b
b:return 0
c:h=Fn464(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if h==0{goto e
}
t= *_i32(a,uint32(h)+16)
j=Fn637(m,l0,h+20,t,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
Fn13803(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if j==0{b=g
goto a
}
*_i32(a,uint32(l3))=j
goto d
e:Fn13803(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=g
goto a
}
func Fn634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,c,j,d,k,l,n,f,o,p,q,g,r,h,s int32
var e int32
i=m.G0
b=i-32
m.G0=b
c=Fn16470(m,24107920)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto c
}
l=Fn16546(m,c,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=1{goto d
}
p=Fn16545(m,c,l2,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==1{goto e
}
*_i32(a,uint32(b))=l2
g=0
Fn11193(m,l0,g,2,1,3,9562564,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=g
f:Fn16427(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=h
b:m.G0=b+32
return e
a:return 0
c:d=0
Fn11193(m,l0,d,2,1,22,8450000,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=d
goto b
d: *_i32(a,uint32(b)+16)=l1
f=0
Fn11193(m,l0,f,2,1,3,8655297,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=f
goto f
e:e=c
goto b
}
func Fn850(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
c=m.G0
b=c-80
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8467598
Fn9007(m,2,b- -64)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+52)=9439302
*_i32(a,uint32(b)+48)=8662022
Fn9007(m,2,b+48)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+36)=8894522
*_i32(a,uint32(b)+32)=8658329
Fn9007(m,2,b+32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+20)=9412154
*_i32(a,uint32(b)+16)=8743502
Fn9007(m,2,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=9412154
*_i32(a,uint32(b))=8743519
Fn9007(m,2,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn9008(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11006(m,l0)
a=m.M
k=m.ExcPending
if k==0{m.G0=b+80
return
}
a:return
}
func Fn879(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,k,s,l,n,o,p,t int32
var b,u,v,w,q,x int32
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto c
}
f=0
if c==f{b=f
goto a
}
g=int32(*_u8(a,uint32(l0)+56))
if g==3{b=1
goto a
}
h=2
if g==h{goto d
}
i=1
j=l0+48
k=Fn11523(m,j,i)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if k!=2{goto e
}
l=j
n=9
o=i
p=h
f:Fn11503(m,n,o,0,p,l)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
return
a:u= *(*int32)(unsafe.Add(a,_consts[4]))
v=Fn917(m,l1,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto g
}
h:return
e:b=base.B2i32(k!=0)
goto a
d:b=0
goto a
c:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{l=e
n=d
o=0
p=0
goto f
}
b:return
g:q=0
Fn10898(m,q,2,8945727,q)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto h
}
func Fn970(m*base.Module,l0 int32){a:=m.M
var f,b,c,g,h,i,j,k,l,d,n,e,o int32
f=m.G0
b=f-48
m.G0=b
c=Fn960(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9005(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+36)=9066992
*_i32(a,uint32(b)+32)=8466303
Fn9007(m,2,b+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+20)=9396407
*_i32(a,uint32(b)+16)=8741372
Fn9007(m,2,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=c+20
*_i32(a,uint32(b))=8742296
Fn9007(m,2,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn9008(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto b
}
n= *_i32(a,uint32(c))
e=n-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+48
return
a:return
c:Fn38023(m,c)
a=m.M
goto b
}
func Fn986(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,k,d,l,e,f,n,o,g,p,c,q,r,h int32
var s,t,u,v,w,x int32
var y int64
_,_=u,w
i=m.G0
b=i-16
m.G0=b
j=Fn13540(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=Fn13279(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=l0-16
f= *_i32(a,uint32(e))
if f==0{goto b
}
c=f
c: *_i32(a,uint32(b))=c
q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto d
}
r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=r+1
h=262
e: *_i32(a,uint32(b)+8)=h
s= *(*int32)(unsafe.Add(a,_consts[5]))
t= *_i32(a,uint32(s)+92)
u=Fn13286(m,d,t,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=4
y=int64(*_u32(a,uint32(l0-12)))
*_i64(a,uint32(b))=y
w=Fn13293(m,d,8956244,5,b)
a=m.M
x=m.ExcPending
if x==0{m.G0=b+16
return d
}
a:return 0
b:n= *_i32(a,uint32(l0-8))
o= *_i32(a,uint32(l0-12))
g=Fn1051(m,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(e))=g
c=g
goto c
d:h=6
goto e
}
func Fn1190(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,l,f,n,o,p,g,q,h,r,d,c,e,s,t int32
var u,v,w,x,y,i,j,z int32
_=v
k=int32(*_u8(a,uint32(l2)+8))
if k!=6{goto d
}
q= *_i32(a,uint32(l2))
h=Fn24696(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if h==0{goto a
}
d=h
c=0
e=q
e:s=Fn24699(m,d,l1+20)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto f
}
c:if c==0{goto a
}
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{goto a
}
y= *_i32(a,uint32(c))
i=y-1
*_i32(a,uint32(c))=i
if i!=0{goto a
}
j=c
g:Fn11415(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:return
d:b=Fn13655(m,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
f=Fn24696(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if f!=0{goto h
}
if b==0{goto a
}
o=int32(*_u8(a,uint32(b)+4))
if o&64!=0{goto a
}
p= *_i32(a,uint32(b))
g=p-1
*_i32(a,uint32(b))=g
if g==0{j=b
goto g
}
goto a
b:return
h:d=f
c=b
e=b
goto e
f:u= *_i32(a,uint32(e)+16)
v=Fn24684(m,d,e+20,u)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
goto c
}
func Fn1251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var i,a,c,j,e,k,l,n,f,o,p,g,q,h,r,d int32
i=m.G0
a=i-16
m.G0=a
if l1==0{goto d
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
Fn1296(m,a+4,l1+20)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2+20
if l3==1{goto e
}
f=0
o=Fn1301(m,e,a+4,a+12,f,f)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
g=o
f:Fn1293(m,a+4)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
switch g+1{case 0:goto g
default:d=0
case 2:goto b
}
c:m.G0=a+16
return d
d:c=0
Fn10898(m,c,2,9068725,c)
b=m.M
j=m.ExcPending
if j==0{d=c
goto c
}
a:return 0
e:l=Fn1301(m,e,a+4,a+12,1,0)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
g=l
goto f
b:d= -1
goto c
g:h=0
Fn10898(m,h,2,8950190,h)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn1300(m*base.Module,l0 int32)int32{a:=m.M
var c,j,b,k,l,n,d,e,o,p,q,r,f,s,g,t int32
var h,i,u,v,w int32
var x,y,z int64
_,_=l,q
c=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=0
k= *_i32(a,uint32(l0)+8)
x=int64(*_u32(a,uint32(l0)+28))
l=Fn11225(m,k,x,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
if d!=0{goto c
}
e=9844351
d:o=Fn11471(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b))=o
q=Fn1299(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
if f!=0{goto e
}
f:g= *_i32(a,uint32(l0)+20)
if g!=0{goto g
}
h:h=l0+16
*_i64(a,uint32(l0)+16)=0
i= *_i32(a,uint32(l0)+24)
if i!=0{goto i
}
b:y= *_i64(a,uint32(b)+8)
*_i64(a,uint32(h)+8)=y
z= *_i64(a,uint32(b))
*_i64(a,uint32(h))=z
v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(b))
m.G0=b+16
return base.B2i32(v|w!=0)
a:return 0
c:e=d
goto d
e:Fn11415(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:Fn11415(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:Fn11415(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn1302(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,s,d,i,j,e,t,f,k,u,v,w int32
var l,x,y,c,g,n,z,h,A,B int32
o=m.G0
b=o-32
m.G0=b
*_i32(a,uint32(b)+24)=0
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
q=Fn11538(m,p,8527515,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(b)+28)
if d==0{goto f
}
i=1
j=0
e=Fn15204(m,d,-1,j)
a=m.M
if e==j{f=i
goto c
}
if d==e{f=i
goto c
}
t=int32(*_u8(a,uint32(e)))
f=base.B2i32(t&255!=0)
c:k=f
g:if k!=0{goto h
}
v= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(b)+24)
l=Fn15372(m,0,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l==0{goto i
}
c=s-16
g=0
if c==g{h=g
goto d
}
n= *_i32(a,uint32(c))
if n==0{h=g
goto d
}
z= *_i32(a,uint32(n))
h=z
d:if h!=0{goto j
}
e:Fn443(m,c,l,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
return
a:return
f:k= -1
goto g
h:Fn1428(m,5,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
i:Fn1428(m,11,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:Fn448(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn1307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,l,b,n,o,p,q,c,h,i,r,f,j,d,s int32
var k,t,u,v,w,x,y,z,A,B int32
_=y
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
l= *_i32(a,uint32(g))
b=l
b:if b==0{goto d
}
o= *_i32(a,uint32(b)+40)
if o==2{goto e
}
f:c= *_i32(a,uint32(l0)+4)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l1))
Fn1784(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
if k==0{goto c
}
t=int32(*_u8(a,uint32(k)+24))
if t!=2{goto c
}
u= *_i32(a,uint32(b)+32)
v= *_i32(a,uint32(d)+16)
w=Fn15386(m,u,d+20,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn15399(m,b,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
d:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{return-1
}
a:return 0
e:p= *_i32(a,uint32(b)+32)
Fn15509(m,p,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+40)=2
goto f
g:h= *_i32(a,uint32(c)+8)
i=2
r=int32(*_u8(a,uint32(c)+24))
if r==i{goto i
}
f=3
j:if uint32(f)<uint32(h){goto k
}
j=f
l: *_i32(a,uint32(c)+8)=j
goto h
i:f=i
goto j
k:j=h
goto l
c:A= *_i32(a,uint32(d)+16)
Fn15428(m,b,d+20,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
}
func Fn1332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,e,g,n,d,o,f,b,c,p,h,i int32
j=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
if j!=0{goto c
}
Fn13870(m,8192,9044214,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[7]))
if l!=0{return-1
}
c:e=0
if l0==e{d=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{d=e
goto b
}
n= *_i32(a,uint32(g))
d=n
b:if d==0{goto d
}
f= *_i32(a,uint32(d)+60)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
return 0
a:return 0
d:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return-1
e:b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
i=0
*_u8(a,uint32(b+h))=uint8(i)
return i
f:base.MemoryCopy(m,h,f,b)
goto g
}
func Fn1449(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,c,d,e,n,o,p,f,q,r,g,s int32
var t,u,v,h int32
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
k=Fn11538(m,j,8635180,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto c
}
f= *_i32(a,uint32(e))
q= *_i32(a,uint32(b)+24)
r= *_i32(a,uint32(b)+28)
g=Fn1446(m,d,f,q,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g==0{goto d
}
t= *_i32(a,uint32(c-12))
u=Fn1450(m,f,g,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto e
}
h=2
f: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+32
return
a:return
c:n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(b))=o
Fn13876(m,0,9202913,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:h=3
goto f
}
func Fn1487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,c,d,e,l,n,o,f,g,h,p,q,r,s,i int32
var j,t,u int32
k=m.G0
b=k-32
m.G0=b
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto c
}
f= *_i32(a,uint32(l3))
g=f-16
h= *_i32(a,uint32(g))
if h==0{goto d
}
s= *_i32(a,uint32(e))
i= *_i32(a,uint32(h))
j=Fn1488(m,l2,s,d,i)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if j==0{goto e
}
if 4294967293<uint32(j){goto a
}
Fn1735(m,i,l1,g)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=b+32
return
c:l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9202913,b)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return
d:p= *_i32(a,uint32(f)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b)+16)=q
Fn13876(m,0,9202913,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
e: *_i32(a,uint32(l1)+8)=1
goto a
}
func Fn1519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,d,i,j,k,l,n,o,p,q,e,r,s int32
var t,u,c int32
var v int64
f=m.G0
b=f-32
m.G0=b
if l1==0{goto c
}
Fn1668(m,b+8,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+16)
switch k{case 0:goto d
case 1:goto e
default:}
t= *_i32(a,uint32(l0-16))
v= *_i64(a,uint32(b)+8)
Fn1673(m,t,v,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=l3
b:m.G0=b+32
return c
c:g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=h
d=0
Fn13876(m,d,9202082,b)
a=m.M
i=m.ExcPending
if i==0{c=d
goto b
}
a:return 0
e:p= *_i32(a,uint32(b)+8)
Fn1518(m,b+24,p,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e= *_i32(a,uint32(b)+28)
if e!=0{goto f
}
*_i32(a,uint32(l3)+8)=1
c=l3
goto b
d:l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l)+4)
Fn13877(m,n,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
goto b
f:r= *_i32(a,uint32(b)+24)
Fn1735(m,e,l3,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=l3
goto b
}
func Fn1523(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,f,c,g,p,d,q,e,r,s,t int32
var u,v,h,w,i,x,y,z,A,B int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=9370927
*_i32(a,uint32(b)+8)=5
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
l=Fn11538(m,k,8686705,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b)+8)
c=0
if f==c{d=c
goto c
}
g=Fn3787(m,21380656,o,f)
a=m.M
if g==0{d=c
goto c
}
p= *_i32(a,uint32(g)+4)
d=p
c:if d==0{goto d
}
e=Fn1792(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e!=0{goto e
}
Fn1428(m,11,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
a:return
d:Fn11511(m,1,8856353,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:s= *_i32(a,uint32(b)+12)
t=Fn15578(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(e)+60)=t
v= *(*int32)(unsafe.Add(a,_consts[8]))
h=Fn1769(m,l1,v,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(h)+4)
*_i32(a,uint32(i)+16)=10420576
x=2
*_u8(a,uint32(i)+24)=uint8(x)
y=Fn1795(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(h)+4)
*_i32(a,uint32(A)+12)=y
goto b
}
func Fn1607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,l,b,n,h,i,f,c,d,o,j,k int32
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
l= *_i32(a,uint32(g))
b=l
b:if b==0{goto c
}
h= *_i32(a,uint32(b)+4)
if 18<uint32(h){goto a
}
if int32(1)<<(uint(h)%32)&262150==0{goto a
}
i= *_i32(a,uint32(b)+36)
if i==0{goto a
}
f= *_i32(a,uint32(i)+8)
if f==0{goto a
}
c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
k=0
*_u8(a,uint32(c+j))=uint8(k)
return k
c:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{return-1
}
d:return 0
a: *_i32(a,uint32(l1)+8)=1
return 0
e:base.MemoryCopy(m,j,f,c)
goto f
}
func Fn1812(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var X,d,Y,l,h,Z,aa,n,o,ab,E,ac,p,q,ad,F int32
var r,G,b,e,ae,H,af,s,t,ag,I,ah,u,v,ai,J int32
var c,K,aj,ak,w,x,al,L,y,z,am,N,f,an,i,g int32
var ao,O,ap,A,B,aq,P,ar,C,D,as,Q,j,at,R,S int32
var k,au,av,T int32
var aw,U,V,W,ax int64
_=an
X=m.G0
d=X-16
m.G0=d
Fn1813(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto j
}
if l2<0{goto e
}
aw=int64(*_u32(a,uint32(l0)+24))
if uint64(aw)<=uint64(l2){goto e
}
l=d+12
h= *_i32(a,uint32(l0)+20)
Z=int32(*_u8(a,uint32(l0)+8))
if Z&4!=0{goto k
}
if h!=0{goto l
}
*_i32(a,uint32(l))=0
f:if l2!=0{goto m
}
n:an=0
i= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(d+12))
ao= *_i32(a,uint32(l0)+8)
O=ao&4
if O!=0{goto o
}
if uint32(i)<=uint32(g){goto a
}
ar= *_i32(a,uint32(l0)+16)
C=g
D=ar+g<<5+8
p:as=int32(*_u8(a,uint32(D)))
if as!=0{j=C
goto g
}
Q=C+1
if i!=Q{C=Q
D=D+32
goto p
}
a:k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1))=k
au=int32(*_u8(a,uint32(k)+4))
if au&64!=0{goto q
}
av= *_i32(a,uint32(k))
*_i32(a,uint32(k))=av+1
T=262
r: *_i32(a,uint32(l1)+8)=T
s:m.G0=d+16
return
j:return
e: *_i32(a,uint32(l1)+8)=1
goto s
d: *_i32(a,uint32(l))=r
goto f
h:r=h
goto d
l:ac= *_i32(a,uint32(l0)+16)
p=0
q=ac+8
t:ad=int32(*_u8(a,uint32(q)))
if ad!=0{r=p
goto d
}
F=p+1
if h!=F{p=F
q=q+32
goto t
}
goto h
u:aa= *_i32(a,uint32(l0)+16)
n=0
o=aa+8
v:ab=int32(*_u8(a,uint32(o)))
if ab!=0{r=n
goto d
}
E=n+1
if h!=E{n=E
o=o+16
goto v
}
goto h
k:if h!=0{goto u
}
*_i32(a,uint32(l))=0
goto f
m:U=l2+1
w:G=d+12
b= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(G))
ae= *_i32(a,uint32(l0)+8)
H=ae&4
if H!=0{goto x
}
if uint32(b)<=uint32(e){goto b
}
ah= *_i32(a,uint32(l0)+16)
u=e
v=ah+e<<5+8
y:ai=int32(*_u8(a,uint32(v)))
if ai!=0{c=u
goto i
}
J=u+1
if b!=J{u=J
v=v+32
goto y
}
b:V=1
W=U-V
if uint64(V)<uint64(W){U=W
goto w
}
goto n
i:if uint32(b)<=uint32(c){goto b
}
K=b-1
if H!=0{goto z
}
if c==K{f=b
goto c
}
ak= *_i32(a,uint32(l0)+16)
y=ak+c<<5+40
z=c+1
A:am=int32(*_u8(a,uint32(y)))
if am==0{goto B
}
f=z
c: *_i32(a,uint32(G))=f
goto b
x:if uint32(b)<=uint32(e){goto b
}
af= *_i32(a,uint32(l0)+16)
s=e
t=af+e<<4+8
C:ag=int32(*_u8(a,uint32(t)))
if ag!=0{c=s
goto i
}
I=s+1
if b!=I{s=I
t=t+16
goto C
}
goto b
D:w=aj+c<<4+24
x=c+1
E:al=int32(*_u8(a,uint32(w)))
if al==0{goto F
}
f=x
goto c
z:if c==K{f=b
goto c
}
aj= *_i32(a,uint32(l0)+16)
goto D
F:L=x+1
if L!=b{w=w+16
x=L
goto E
}
f=b
goto c
B:N=z+1
if N!=b{y=y+32
z=N
goto A
}
f=b
goto c
g:if uint32(i)<=uint32(j){goto a
}
if O!=0{goto G
}
at= *_i32(a,uint32(l0)+16)
R=at+j<<5
S= *_i32(a,uint32(R)+24)
if S!=0{goto H
}
ax= *_i64(a,uint32(R)+16)
*_i64(a,0)=ax
I:goto a
o:if uint32(i)<=uint32(g){goto a
}
ap= *_i32(a,uint32(l0)+16)
A=g
B=ap+g<<4+8
J:aq=int32(*_u8(a,uint32(B)))
if aq!=0{j=A
goto g
}
P=A+1
if i!=P{A=P
B=B+16
goto J
}
goto a
G: *_i64(a,0)=base.I64_extend_i32_u(j)
goto I
H: *_i32(a,uint32(d+8))=S
goto a
q:T=6
goto r
}
func Fn1851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,l,e,d,n,f,o,p,q,r,s,t int32
var u,v,w,g,x,y,b int32
c= -1
h= *_i32(a,uint32(l1)+8)
i=Fn15573(m,l0,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{b=c
goto b
}
k=Fn15539(m,l0,2,9597001)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k<0{b=c
goto b
}
e= *_i32(a,uint32(l1)+12)
if e!=0{goto d
}
e:x=Fn15539(m,l0,1,9599225)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
b:return b
a:return 0
d:d=e
f:n= *_i32(a,uint32(d)+4)
switch n-3{case 0:goto g
default:case 2:goto h
}
c:g= *_i32(a,uint32(d)+24)
if g!=0{d=g
goto f
}
goto e
h:q=Fn15539(m,l0,1,9582293)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{b=c
goto b
}
s= *_i32(a,uint32(d)+8)
t=Fn1850(m,l0,s,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<0{b=c
goto b
}
v=Fn15539(m,l0,1,9360477)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<0{b=c
goto b
}
goto c
g:f= *_i32(a,uint32(d)+40)
if f==0{goto c
}
o=Fn1850(m,l0,f,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto c
}
b=c
goto b
}
func Fn1852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,h,i,f,j,k,g,l,e,d,n,o,p,q int32
_=p
c=m.G0
b=c+ -64
m.G0=b
h=29550
*_u16(a,uint32(b)+16)=uint16(h)
b:i= *_i32(a,uint32(l4))
*_i32(a,uint32(b))=i
f=Fn11088(m,c+-48|2,30,8447544,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=k+1
g=f+2
l=Fn13251(m,l1,c+-48,g)
a=m.M
if l!=0{goto b
}
e=f+3
d=Fn11462(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto c
}
d:Fn1846(m,l0,d,1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+56)=13
*_i32(a,uint32(b)+48)=l2
p=Fn13291(m,l1,d,g,c+-16)
a=m.M
q=m.ExcPending
if q==0{m.G0=b- -64
return d
}
a:return 0
c:base.MemoryCopy(m,d,c+-48,e)
goto d
}
func Fn1880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,y,i,j,z,d,k,A,B,b,l,C,D,E int32
var F,G,n,o,H,e,p,I,J,c,q,K,r,s,f,g int32
var L,t,h,u,N int32
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
y=int32(*_u8(a,uint32(l0)+8))
switch y-7{case 0:goto g
case 1:goto h
default:h=0
}
c:u=h
i:N=m.G0
m.G0=N+32
return u
f:base.Wasm_trap_unreachable()
for{}
a:h=0
goto c
g:d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(d)+20)
if k==0{goto a
}
A= *_i32(a,uint32(d)+8)
B= *_i32(a,uint32(d)+16)
b=B
l=k
j:C=int32(*_u8(a,uint32(b+8)))
if C!=0{goto k
}
l:t=l-1
if t!=0{b=b+(32-A<<2&16)
l=t
goto j
}
goto a
h:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i-12))
if j==0{goto a
}
z= *_i32(a,uint32(j))
if z!=l1{goto a
}
u=i-16
goto i
k:D=m.G0
E=m.G4
if D-E<65536{goto m
}
F=m.G0
m.G0=F-32
G=int32(*_u8(a,uint32(b)+8))
switch G-7{case 0:goto n
case 1:goto o
default:f=0
}
d:g=f
p:L=m.G0
m.G0=L+32
if g!=0{h=g
goto c
}
goto l
m:base.Wasm_trap_unreachable()
for{}
b:f=0
goto d
n:e= *_i32(a,uint32(b))
p= *_i32(a,uint32(e)+20)
if p==0{goto b
}
I= *_i32(a,uint32(e)+8)
J= *_i32(a,uint32(e)+16)
c=J
q=p
q:K=int32(*_u8(a,uint32(c+8)))
if K!=0{goto r
}
e:s=q-1
if s!=0{c=c+(32-I<<2&16)
q=s
goto q
}
goto b
o:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n-12))
if o==0{goto b
}
H= *_i32(a,uint32(o))
if H!=l1{goto b
}
g=n-16
goto p
r:r=Fn1880(m,c,l1)
a=m.M
if r!=0{f=r
goto d
}
goto e
goto e
}
func Fn1884(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,q,h,r,e,i,s,j,k,t,l,n,o,p int32
var u,v,c,d,w,x int32
_=w
b=0
f= *_i32(a,uint32(l0)+28)
if 2<=uint32(f){goto c
}
r= *_i32(a,uint32(l0)+16)
if f==0{c=b
d=b
goto a
}
e=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i==6{goto d
}
switch i-1{case 0:c=b
d=b
goto a
default:case 6:goto e
}
j=1
k=Fn11520(m,e,j)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if k!=0{c=k
d=b
goto a
}
l=9
n=e
o=j
p=27
f:Fn11503(m,l,o,0,p,n)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
a:w=Fn1860(m,r-40,c,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return
d:v= *_i32(a,uint32(e))
c=v
d=b
goto a
c:g=1
Fn11502(m,0,g)
a=m.M
q=m.ExcPending
if q==0{h=0
l=g
n=h
o=b
p=h
goto f
}
b:return
e:s= *_i32(a,uint32(e))
c=b
d=s
goto a
}
func Fn1963(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,e,l,n,b,f,o,p,g,q,r,h,s,t,i int32
var j,u,d,v,w,x,y int32
_=v
if l1==0{goto a
}
k=int32(*_u8(a,uint32(l1)+8))
if k==7{goto d
}
s=int32(*_u8(a,uint32(l1)+8))
if s!=8{goto e
}
t= *_i32(a,uint32(l1))
i= *_i32(a,uint32(t)+16)
j= *(*int32)(unsafe.Add(a,_consts[9]))
if i==j{goto f
}
u=Fn13700(m,i,j)
a=m.M
d=u
c:if d!=0{goto g
}
x= *(*int32)(unsafe.Add(a,_consts[10]))
Fn1920(m,x,8522245,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
a:return
d:c= *_i32(a,uint32(l1))
e= *_i32(a,uint32(c)+20)
if e==0{goto a
}
l= *_i32(a,uint32(c)+8)
n= *_i32(a,uint32(c)+16)
b=n
f=e
h:o=int32(*_u8(a,uint32(b+8)))
switch o{case 0:goto i
default:g=b
case 10:goto j
}
k:q= *_i32(a,uint32(l0))
Fn1955(m,q,g,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
i:h=f-1
if h!=0{b=b+(32-l<<2&16)
f=h
goto h
}
goto a
j:p= *_i32(a,uint32(b))
g=p+8
goto k
b:return
e:d=0
goto c
f:d=1
goto c
g:v=Fn8446(m,l1,1259,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return
}
func Fn2195(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,n,o,p,q,b,r,s,f,t,e,g,u int32
var v,d,h,w,x,y,i int32
var z,A,B,C,D,E,F,G int64
j=m.G0
c=j-16
m.G0=c
*_i32(a,uint32(c)+12)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
l=Fn11538(m,k,8391991,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(l0)+16)
Fn1984(m,o-80)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
b=q-80
r=int32(*_u8(a,uint32(b)+76))
if r==1{goto d
}
f=1262
e:t= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(t))
g= *_i32(a,uint32(e)+20)
if g==0{goto b
}
u= *_i32(a,uint32(e)+8)
v= *_i32(a,uint32(e)+16)
d=v
h=g
f:w=int32(*_u8(a,uint32(d+8)))
if w!=0{goto g
}
c:i=h-1
if i!=0{d=d+(32-u<<2&16)
h=i
goto f
}
b:m.G0=c+16
return
a:return
d:z= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[11]))=z
A= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[12]))=A
B= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[13]))=B
C= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[14]))=C
D= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[15]))=D
E= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[16]))=E
F= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[17]))=F
G= *_i64(a,uint32(b)+64)
*(*int64)(unsafe.Add(a,_consts[18]))=G
s= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[19]))=s
f=1263
goto e
g:x= *_i32(a,uint32(b))
Fn1987(m,x,d,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
goto c
}
func Fn2248(m*base.Module,l0 int32,l1 int32,l2 int64)int64{b:=m.M
var f,c,g,d,h,i int32
var e,a int64
f=m.G0
c=f-16
m.G0=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if g&8!=0{a=l2
goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+6)))
switch d-1{case 0:goto b
case 1,6,9:goto c
case 2,4,12,16,17,18,19,23,24,25,26,27,28,29,30,31,35,36,37,40,41,42,43,44,45,46,47,48,49,50,51,52,53,60:a=l2
goto a
case 3,5,7,8,10,11,13,14,15,20,21,22,32,33,34,54,55,56,57,58,59:goto d
default:}
e=4294967295
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+40)))
if h&64==0{a=e
goto a
}
*(*int32)(unsafe.Add(b,uint32(c)))=d
Fn2297(m,9770001,c)
b=m.M
i=m.ExcPending
if i!=0{goto e
}
a=e
a:m.G0=c+16
return a
d:a=base.I64_extend32_s(l2)
goto a
c:a=base.I64_extend16_s(l2)
goto a
b:a=base.I64_extend8_s(l2)
goto a
e:return 0
}
func Fn2685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a9,Z,ba,bb,bc,bd,v,aa,j,p,h,J,be,bf,K,ab int32
var ac,bg,ad,bh,L,ae,af,bi,bj,N,ag,ah,bk,bl,ai,q int32
var t,u,O,aj,ak,r,al,am,an,ao,ap,bm,B,w,e,bn int32
var x,bo,y,bp,z,A,bq,aq,br,C,bs,bt,bu,bv,ar,bw int32
var D,bx,by,bz,bA,as,bB,E,bC,bD,bE,bF,at,bG,F,bH int32
var bI,bJ,bK,au,av,aw,s,ax,ay,az,aA,aB,bL,bM,bN,bO int32
var bP,aC,b,c,d,bQ,aD,bR,aE,bS,aF,bT,aG,bU,aH,bV int32
var aI,bW,aJ,bX,aK,bY,aL,bZ,aM,b0,aN,b1,aO,b2,aP,b3 int32
var aQ,b4,aR,b5,aS,b6,aT,b7,aU,b8,aV,b9,P,G,Q,f int32
var aW,R,ca,k,i,cb,g,aX,cc,cd,aY,ce,cf,aZ,cg,ch int32
var a0,ci,cj,a1,ck,cl,a2,cm,cn,a3,a4,co,cp,a5,a6,S int32
var l,n,H,cq,cr,T,cs,a7,ct,U,cu,cv,V,cw,cx,W int32
var cy,cz,X,cA,cB,Y,cC,cD,o,I,cE,a8,cF int32
if l3==0{goto g
}
a9= *_i32(a,uint32(l1))
Z=8
*_i32(a,uint32(l0+a9))=int32(uint32((l4^base.I32_rotr(l4,int32(16)))&-16711936)>>(uint(Z)%32))^base.I32_rotr(l4,Z)
ba= *_i32(a,uint32(l1))
bb= *_i32(a,uint32(l2))
*_i32(a,uint32(l0+ba)+4)=bb
if l4==0{goto c
}
if l4==0{goto c
}
bc= *_i32(a,uint32(l1))
base.MemoryCopy(m,l0+bc+8,l3,l4)
c:bd= *_i32(a,uint32(l1))
v=l0+bd
aa=4
j=v+aa
p=l4+aa
h=0
if j==h{goto h
}
J= -1
if 23<=uint32(p){goto i
}
P=j
G=p
Q=J
j:if 8<=uint32(G){goto k
}
l=P
n=G
H=Q
l:if n==0{o=H
goto a
}
cq=int32(*_u8(a,uint32(l)))
cr= *_i32(a,uint32((cq^H)&255<<2)+uint32(_consts[20]))
T=cr^int32(uint32(H)>>8)
if n==1{o=T
goto a
}
cs=int32(*_u8(a,uint32(l)+1))
a7=2
ct= *_i32(a,uint32((cs^T)&255<<(uint(a7)%32))+uint32(_consts[20]))
U=ct^int32(uint32(T)>>8)
if n==a7{o=U
goto a
}
cu=int32(*_u8(a,uint32(l)+2))
cv= *_i32(a,uint32((cu^U)&255<<2)+uint32(_consts[20]))
V=cv^int32(uint32(U)>>8)
if n==3{o=V
goto a
}
cw=int32(*_u8(a,uint32(l)+3))
cx= *_i32(a,uint32((cw^V)&255<<2)+uint32(_consts[20]))
W=cx^int32(uint32(V)>>8)
if n==4{o=W
goto a
}
cy=int32(*_u8(a,uint32(l)+4))
cz= *_i32(a,uint32((cy^W)&255<<2)+uint32(_consts[20]))
X=cz^int32(uint32(W)>>8)
if n==5{o=X
goto a
}
cA=int32(*_u8(a,uint32(l)+5))
cB= *_i32(a,uint32((cA^X)&255<<2)+uint32(_consts[20]))
Y=cB^int32(uint32(X)>>8)
if n==6{o=Y
goto a
}
cC=int32(*_u8(a,uint32(l)+6))
cD= *_i32(a,uint32((cC^Y)&255<<2)+uint32(_consts[20]))
o=cD^int32(uint32(Y)>>8)
a:I=o^ -1
m:cE= *_i32(a,uint32(l1))
a8=8
*_i32(a,uint32(l0+cE+l4)+8)=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(a8)%32))^base.I32_rotr(I,a8)
cF= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l4+cF+12
return 0
g:return-6
h:I=0
goto m
i:if j&3==0{q=j
t=p
u=J
goto b
}
be=int32(*_u8(a,uint32(j)))
bf= *_i32(a,uint32((be^J)&255<<2)+uint32(_consts[20]))
K=bf^16777215
ab=v+5
ac=p-1
if ac==0{goto d
}
if ab&3==0{goto d
}
bg=int32(*_u8(a,uint32(j)+1))
ad=2
bh= *_i32(a,uint32((bg^K)&255<<(uint(ad)%32))+uint32(_consts[20]))
L=bh^int32(uint32(K)>>8)
ae=v+6
af=p-ad
if af==0{goto e
}
if ae&3==0{goto e
}
bi=int32(*_u8(a,uint32(j)+2))
bj= *_i32(a,uint32((bi^L)&255<<2)+uint32(_consts[20]))
N=bj^int32(uint32(L)>>8)
ag=v+7
ah=p-3
if ah==0{goto f
}
if ag&3==0{goto f
}
bk=int32(*_u8(a,uint32(j)+3))
bl= *_i32(a,uint32((bk^N)&255<<2)+uint32(_consts[20]))
ai=8
q=v+ai
t=p-4
u=bl^int32(uint32(N)>>(uint(ai)%32))
b:O=base.I32_div_u_s(t,int32(20))
aj=O-1
if aj==0{goto n
}
ak=u
r=q
al=h
am=h
an=h
ao=h
ap=aj
o:bm= *_i32(a,uint32(r))
B=bm^ak
w=22
e=1020
bn= *_i32(a,uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[21]))
x=14
bo= *_i32(a,uint32(int32(uint32(B)>>(uint(x)%32))&e)+uint32(_consts[22]))
y=6
bp= *_i32(a,uint32(int32(uint32(B)>>(uint(y)%32))&e)+uint32(_consts[23]))
z=255
A=2
bq= *_i32(a,uint32(B&z<<(uint(A)%32))+uint32(_consts[24]))
aq=bn^(bo^(bp^bq))
br= *_i32(a,uint32(r+16))
C=br^ao
bs= *_i32(a,uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[21]))
bt= *_i32(a,uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[22]))
bu= *_i32(a,uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[23]))
bv= *_i32(a,uint32(C&z<<(uint(A)%32))+uint32(_consts[24]))
ar=bs^(bt^(bu^bv))
bw= *_i32(a,uint32(r+12))
D=bw^an
bx= *_i32(a,uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[21]))
by= *_i32(a,uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[22]))
bz= *_i32(a,uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[23]))
bA= *_i32(a,uint32(D&z<<(uint(A)%32))+uint32(_consts[24]))
as=bx^(by^(bz^bA))
bB= *_i32(a,uint32(r+8))
E=bB^al
bC= *_i32(a,uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[21]))
bD= *_i32(a,uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[22]))
bE= *_i32(a,uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[23]))
bF= *_i32(a,uint32(E&z<<(uint(A)%32))+uint32(_consts[24]))
at=bC^(bD^(bE^bF))
bG= *_i32(a,uint32(r+4))
F=bG^am
bH= *_i32(a,uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[21]))
bI= *_i32(a,uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[22]))
bJ= *_i32(a,uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[23]))
bK= *_i32(a,uint32(F&z<<(uint(A)%32))+uint32(_consts[24]))
au=bH^(bI^(bJ^bK))
av=ap-1
if av!=0{ak=aq
r=r+20
al=at
am=au
an=as
ao=ar
ap=av
goto o
}
aw=20
s=q+O*aw-aw
ax=aq
ay=at
az=au
aA=as
aB=ar
p:bL= *_i32(a,uint32(s)+16)
bM= *_i32(a,uint32(s)+12)
bN= *_i32(a,uint32(s)+8)
bO= *_i32(a,uint32(s)+4)
bP= *_i32(a,uint32(s))
aC=bP^ax
b=8
c=255
d=2
bQ= *_i32(a,uint32(aC&c<<(uint(d)%32))+uint32(_consts[20]))
aD=int32(uint32(aC)>>(uint(b)%32))^bQ
bR= *_i32(a,uint32(aD&c<<(uint(d)%32))+uint32(_consts[20]))
aE=int32(uint32(aD)>>(uint(b)%32))^bR
bS= *_i32(a,uint32(aE&c<<(uint(d)%32))+uint32(_consts[20]))
aF=int32(uint32(aE)>>(uint(b)%32))^bS
bT= *_i32(a,uint32(aF&c<<(uint(d)%32))+uint32(_consts[20]))
aG=bO^(bT^az)^int32(uint32(aF)>>(uint(b)%32))
bU= *_i32(a,uint32(aG&c<<(uint(d)%32))+uint32(_consts[20]))
aH=int32(uint32(aG)>>(uint(b)%32))^bU
bV= *_i32(a,uint32(aH&c<<(uint(d)%32))+uint32(_consts[20]))
aI=int32(uint32(aH)>>(uint(b)%32))^bV
bW= *_i32(a,uint32(aI&c<<(uint(d)%32))+uint32(_consts[20]))
aJ=int32(uint32(aI)>>(uint(b)%32))^bW
bX= *_i32(a,uint32(aJ&c<<(uint(d)%32))+uint32(_consts[20]))
aK=bN^(bX^ay)^int32(uint32(aJ)>>(uint(b)%32))
bY= *_i32(a,uint32(aK&c<<(uint(d)%32))+uint32(_consts[20]))
aL=int32(uint32(aK)>>(uint(b)%32))^bY
bZ= *_i32(a,uint32(aL&c<<(uint(d)%32))+uint32(_consts[20]))
aM=int32(uint32(aL)>>(uint(b)%32))^bZ
b0= *_i32(a,uint32(aM&c<<(uint(d)%32))+uint32(_consts[20]))
aN=int32(uint32(aM)>>(uint(b)%32))^b0
b1= *_i32(a,uint32(aN&c<<(uint(d)%32))+uint32(_consts[20]))
aO=bM^(b1^aA)^int32(uint32(aN)>>(uint(b)%32))
b2= *_i32(a,uint32(aO&c<<(uint(d)%32))+uint32(_consts[20]))
aP=int32(uint32(aO)>>(uint(b)%32))^b2
b3= *_i32(a,uint32(aP&c<<(uint(d)%32))+uint32(_consts[20]))
aQ=int32(uint32(aP)>>(uint(b)%32))^b3
b4= *_i32(a,uint32(aQ&c<<(uint(d)%32))+uint32(_consts[20]))
aR=int32(uint32(aQ)>>(uint(b)%32))^b4
b5= *_i32(a,uint32(aR&c<<(uint(d)%32))+uint32(_consts[20]))
aS=bL^(b5^aB)^int32(uint32(aR)>>(uint(b)%32))
b6= *_i32(a,uint32(aS&c<<(uint(d)%32))+uint32(_consts[20]))
aT=int32(uint32(aS)>>(uint(b)%32))^b6
b7= *_i32(a,uint32(aT&c<<(uint(d)%32))+uint32(_consts[20]))
aU=int32(uint32(aT)>>(uint(b)%32))^b7
b8= *_i32(a,uint32(aU&c<<(uint(d)%32))+uint32(_consts[20]))
aV=int32(uint32(aU)>>(uint(b)%32))^b8
b9= *_i32(a,uint32(aV&c<<(uint(d)%32))+uint32(_consts[20]))
P=s+20
G=t+O*-20
Q=int32(uint32(aV)>>(uint(b)%32))^b9
goto j
d:q=ab
t=ac
u=K
goto b
e:q=ae
t=af
u=L
goto b
f:q=ag
t=ah
u=N
goto b
n:s=q
ax=u
ay=h
az=h
aA=h
aB=h
goto p
k:f=P
aW=G
R=Q
q:ca=int32(*_u8(a,uint32(f)))
k=255
i=2
cb= *_i32(a,uint32((ca^R)&k<<(uint(i)%32))+uint32(_consts[20]))
g=8
aX=cb^int32(uint32(R)>>(uint(g)%32))
cc=int32(*_u8(a,uint32(f+1)))
cd= *_i32(a,uint32((cc^aX)&k<<(uint(i)%32))+uint32(_consts[20]))
aY=int32(uint32(aX)>>(uint(g)%32))^cd
ce=int32(*_u8(a,uint32(f+i)))
cf= *_i32(a,uint32((ce^aY)&k<<(uint(i)%32))+uint32(_consts[20]))
aZ=int32(uint32(aY)>>(uint(g)%32))^cf
cg=int32(*_u8(a,uint32(f+3)))
ch= *_i32(a,uint32((cg^aZ)&k<<(uint(i)%32))+uint32(_consts[20]))
a0=int32(uint32(aZ)>>(uint(g)%32))^ch
ci=int32(*_u8(a,uint32(f+4)))
cj= *_i32(a,uint32((ci^a0)&k<<(uint(i)%32))+uint32(_consts[20]))
a1=int32(uint32(a0)>>(uint(g)%32))^cj
ck=int32(*_u8(a,uint32(f+5)))
cl= *_i32(a,uint32((ck^a1)&k<<(uint(i)%32))+uint32(_consts[20]))
a2=int32(uint32(a1)>>(uint(g)%32))^cl
cm=int32(*_u8(a,uint32(f+6)))
cn= *_i32(a,uint32((cm^a2)&k<<(uint(i)%32))+uint32(_consts[20]))
a3=int32(uint32(a2)>>(uint(g)%32))^cn
a4=7
co=int32(*_u8(a,uint32(f+a4)))
cp= *_i32(a,uint32((co^a3)&k<<(uint(i)%32))+uint32(_consts[20]))
a5=int32(uint32(a3)>>(uint(g)%32))^cp
a6=f+g
S=aW-g
if uint32(a4)<uint32(S){f=a6
aW=S
R=a5
goto q
}
l=a6
n=S
H=a5
goto l
}
func Fn2715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,k,b,d,e,l,h,f,c,i,j int32
g=0
k= *_i32(a,uint32(l0)+uint32(_consts[25]))
if k!=g{return l2<<8+l1<<16+l3
}
b= *_i32(a,uint32(l0)+12)
if 0<b{goto a
}
b: *_i32(a,uint32(l0)+12)=b+1
f=b
c:c=l0+f<<2
*_i32(a,uint32(c+1040))=l2
*_i32(a,uint32(c+16))=l1
*_i32(a,uint32(c+2064))=l3
i=0
*_i32(a,uint32(c)+uint32(_consts[26]))=i
*_i32(a,uint32(c+3088))=i
j=f
d:return j
a:d=l0+3088
e=g
e:l= *_i32(a,uint32(d))
if l!=0{goto f
}
h=e+1
if b!=h{d=d+4
e=h
goto e
}
if b==256{j= -1
goto d
}
goto b
f:f=e
goto c
}
func Fn2856(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,c,d,k,p,l,e,q,n,f,r,s,g,h,i int32
var o,t,u int32
b=0
if l2==b{goto a
}
j= *_i32(a,uint32(l0))
if l2!=1{goto b
}
i=j
o=b
c:t=int32(*_u8(a,uint32(l1+o)))
u= *_i32(a,uint32((t^i)&255<<2)+uint32(_consts[27]))
*_i32(a,uint32(l0))=u^int32(uint32(i)>>8)
a:return
b:c=j
d=b
d:k=l1+d
p=int32(*_u8(a,uint32(k)))
l=255
e=2
q= *_i32(a,uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[27]))
n=8
f=q^int32(uint32(c)>>(uint(n)%32))
*_i32(a,uint32(l0))=f
r=int32(*_u8(a,uint32(k+1)))
s= *_i32(a,uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[27]))
g=s^int32(uint32(f)>>(uint(n)%32))
*_i32(a,uint32(l0))=g
h=d+e
if l2&-2!=h{c=g
d=h
goto d
}
if l2&1==0{goto a
}
i=g
o=h
goto c
}
func Fn2857(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,c,d,k,p,l,e,q,n,f,r,s,g,h,i int32
var o,t,u int32
b=0
if l2==b{goto a
}
j= *_i32(a,uint32(l0))
if l2!=1{goto b
}
i=j
o=b
c:t=int32(*_u8(a,uint32(l1+o)))
u= *_i32(a,uint32((t^i)&255<<2)+uint32(_consts[28]))
*_i32(a,uint32(l0))=u^int32(uint32(i)>>8)
a:return
b:c=j
d=b
d:k=l1+d
p=int32(*_u8(a,uint32(k)))
l=255
e=2
q= *_i32(a,uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[28]))
n=8
f=q^int32(uint32(c)>>(uint(n)%32))
*_i32(a,uint32(l0))=f
r=int32(*_u8(a,uint32(k+1)))
s= *_i32(a,uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[28]))
g=s^int32(uint32(f)>>(uint(n)%32))
*_i32(a,uint32(l0))=g
h=d+e
if l2&-2!=h{c=g
d=h
goto d
}
if l2&1==0{goto a
}
i=g
o=h
goto c
}
func Fn2918(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,n,e,f,g,o int32
var h,i,j,k,l int64
if l1!=0{goto b
}
k=0
*_i64(a,uint32(l0)+8)=k
*_i64(a,uint32(l0))=k
a: *_i32(a,uint32(l0)+32)=0
l=0
*_i64(a,uint32(l0)+24)=l
*_i64(a,uint32(l0)+16)=l
return
b:b=Fn13251(m,l1,9072615,4)
a=m.M
if b==0{j=0
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
goto a
}
c=int32(*_u8(a,uint32(b)+8))
if c==10{goto c
}
e=b
f=c
d:if f&255==4{goto e
}
g=0
Fn10898(m,g,8192,9435162,g)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
i=0
*_i64(a,uint32(l0)+8)=i
*_i64(a,uint32(l0))=i
goto a
c:d= *_i32(a,uint32(b))
n=int32(*_u8(a,uint32(d)+16))
e=d+8
f=n
goto d
e:h= *_i64(a,uint32(e))
*_i64(a,uint32(l0)+8)=h
*_i64(a,uint32(l0))=h
goto a
f:return
}
func Fn3000(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,v,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,d,u int32
e=0
c= *_i32(a,uint32(l0))
v=int32(*_i8(a,uint32(c)))
b=int32(*_u8(a,uint32(v)+uint32(_consts[29])))
*_i32(a,uint32(l2))=b
f= *_i32(a,uint32(l1))
g=f&(b-1)
if g!=0{h=b-g
}else{h=e
}
*_i32(a,uint32(l1))=h+f
i= *_i32(a,uint32(l3))
if uint32(b)<uint32(i){j=i
}else{j=b
}
*_i32(a,uint32(l3))=j
k=c+1
l=int32(*_u8(a,uint32(c)+1))
if 9<uint32((l-48)&255){*_i32(a,uint32(l0))=k
return 1
}
n=l
o=e
p=k
for{q=10
r=255
s=48
t=o*q+n&r-s
d=p+1
u=int32(*_u8(a,uint32(d)))
if uint32((u-s)&r)<uint32(q){n=u
o=t
p=d
continue
}
break
break
}
*_i32(a,uint32(l0))=d
return t
}
func Fn3141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,h,i,b,j,k,l,n,o,p,q,r,c int32
var e float64
var f int64
d=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[7]))
if j!=0{goto d
}
k= *(*int32)(unsafe.Add(a,_consts[30]))
l= *_i32(a,uint32(k)+4)
if 0<l{c=d
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[31]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,b,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o== -1{c=d
goto a
}
q=int32(*_u8(a,uint32(b)+8))
if q==5{goto e
}
Fn13640(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
f= *_i64(a,uint32(b))
if f<0{goto f
}
c=base.B2i32(f!=0)
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:c=d
goto a
b:return 0
e:e= *_f64(a,uint32(b))
if base.F64_lt(e,float64(0))==0{c=base.F64_gt(e,float64(0))
goto a
}
c= -1
goto a
f:c= -1
goto a
}
func Fn3361(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,f,r,c,g,s int32
var t,u,h,v int32
d=0
i=m.G0
b=i-32
m.G0=b
*_i32(a,uint32(b)+24)=d
Fn3096(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+31
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,9140414,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+24)
f= *_i32(a,uint32(q))
Fn3096(m,f-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto e
}
t=int32(*_i8(a,uint32(b)+31))
u=int32(*_u8(a,uint32(c)+140))
if t!=0{goto f
}
h=0
g:v=u&239|h
*_u8(a,uint32(c)+140)=uint8(v)
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:e=l0+16
goto d
e:g=0
Fn13876(m,g,8684739,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h=16
goto g
}
func Fn3866(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,o,p,e,q,r,c,d,s int32
var t,u,v,b,w int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=1
*_u8(a,uint32(l2)+49)=uint8(i)
j= *_i32(a,uint32(l2)+4)
if j!=2682{goto d
}
l= *_i32(a,uint32(l2)+16)
n=int32(*_u8(a,uint32(l2)+51))
o= *_i32(a,uint32(l2)+28)
p= *_i32(a,uint32(o)+4)
e=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l,n)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if e!=0{goto e
}
r=0
*_u8(a,uint32(l2)+49)=uint8(r)
c= *_i32(a,uint32(l0)+20)
d=c-52
*_i32(a,uint32(l0)+20)=d
s= *_i32(a,uint32(l0)+12)
if uint32(d)<=uint32(s){goto f
}
t= *_i32(a,uint32(c-44))
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,d)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=u
a:w=m.G0
m.G0=w+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+108)=k
b=l0+48
goto a
b:return 0
e: *_i32(a,uint32(l0)+164)=e
b=0
goto a
f: *_i32(a,uint32(c-48))=2718
b=l1
goto a
}
func Fn4163(m*base.Module,l0 int32){a:=m.M
var c,g,b,i,d,j,h,k,l,n,o,p,q,r,e,f int32
var s,t int32
c= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(c)+24)
b= *_i32(a,uint32(c)+28)
if g==b{goto a
}
i= *_i32(a,uint32(b)+16)
d=g
c:j= *_i32(a,uint32(d)+16)
if i!=j{goto d
}
k= *_i32(a,uint32(l0)+44)
l= *_i32(a,uint32(b))
Fn3912(m,k,l,9)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(c)+24)
if b==o{goto e
}
f:q= *_i32(a,uint32(c)+28)
if b==q{goto g
}
h:e= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(b)+28)
if f!=0{goto i
}
j:if e!=0{goto k
}
l: *_i64(a,uint32(b)+28)=0
s= *_i32(a,uint32(l0)+40)
Fn4149(m,b,s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:return
d:h= *_i32(a,uint32(d)+28)
if b!=h{d=h
goto c
}
goto a
b:return
e:p= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+24)=p
goto f
g:r= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c)+28)=r
goto h
i: *_i32(a,uint32(f)+32)=e
goto j
k: *_i32(a,uint32(e)+28)=f
goto l
}
func Fn4196(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,f,n,b,g,h,d,i,c,o,e,p int32
j=int32(*_u8(a,uint32(l1)))
k= *_i32(a,uint32(j<<2)+uint32(_consts[33]))
if k==255{goto a
}
*_i32(a,uint32(l0)+56)=l1
f= *_i32(a,uint32(l0)+68)
n= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=f+(n^ -1)
b=f
g=3122
b: *_i32(a,uint32(l0))=g
h= *_i32(a,uint32(l0)+72)
if uint32(h)<uint32(b+1){goto c
}
e=b
d:p=47
*_u8(a,uint32(e))=uint8(p)
*_i32(a,uint32(l0)+68)=e+1
return l1
a:l= *_i32(a,uint32(l0)+68)
b=l
g=3119
goto b
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
i=h-d+4097
c=Fn4328(m,d,i)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+i
e=c+(b-d)
goto d
f:return 0
}
func Fn4201(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,f,n,b,g,h,d,i,c,o,e,p int32
j=int32(*_u8(a,uint32(l1)))
k= *_i32(a,uint32(j<<2)+uint32(_consts[33]))
if k==255{goto a
}
*_i32(a,uint32(l0)+56)=l1
f= *_i32(a,uint32(l0)+68)
n= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=f+(n^ -1)
b=f
g=3129
b: *_i32(a,uint32(l0))=g
h= *_i32(a,uint32(l0)+72)
if uint32(h)<uint32(b+1){goto c
}
e=b
d:p=47
*_u8(a,uint32(e))=uint8(p)
*_i32(a,uint32(l0)+68)=e+1
return l1
a:l= *_i32(a,uint32(l0)+68)
b=l
g=3125
goto b
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
i=h-d+4097
c=Fn4328(m,d,i)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+i
e=c+(b-d)
goto d
f:return 0
}
func Fn4206(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,k,f,g,d,h,c,l,e,n int32
b= *_i32(a,uint32(l0)+68)
i=int32(*_u8(a,uint32(l1)))
j= *_i32(a,uint32(i<<2)+uint32(_consts[33]))
if j!=255{goto a
}
f=3130
b: *_i32(a,uint32(l0))=f
g= *_i32(a,uint32(l0)+72)
if uint32(g)<uint32(b+1){goto c
}
e=b
d:n=47
*_u8(a,uint32(e))=uint8(n)
*_i32(a,uint32(l0)+68)=e+1
return l1
a: *_i32(a,uint32(l0)+56)=l1
k= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=k^ -1+b
f=3134
goto b
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
h=g-d+4097
c=Fn4328(m,d,h)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+h
e=c+(b-d)
goto d
f:return 0
}
func Fn4213(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,f,n,b,g,h,d,i,c,o,e,p int32
j=int32(*_u8(a,uint32(l1)))
k= *_i32(a,uint32(j<<2)+uint32(_consts[33]))
if k==255{goto a
}
*_i32(a,uint32(l0)+56)=l1
f= *_i32(a,uint32(l0)+68)
n= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=f+(n^ -1)
b=f
g=3142
b: *_i32(a,uint32(l0))=g
h= *_i32(a,uint32(l0)+72)
if uint32(h)<uint32(b+1){goto c
}
e=b
d:p=47
*_u8(a,uint32(e))=uint8(p)
*_i32(a,uint32(l0)+68)=e+1
return l1
a:l= *_i32(a,uint32(l0)+68)
b=l
g=3138
goto b
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
i=h-d+4097
c=Fn4328(m,d,i)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+i
e=c+(b-d)
goto d
f:return 0
}
func Fn4825(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,l,c,d,e,n,b,o,p,q,r,s int32
var t,u,f,v,w,x int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
l= *_i32(a,uint32(l0)+16)
c=l-16
d= *_i32(a,uint32(c))
if d==0{goto e
}
if d!=0{}
b= *_i32(a,uint32(c))
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=3
b:x=m.G0
m.G0=x+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
e:e=0
Fn13876(m,e,9058008,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:o= *_i32(a,uint32(b)+480)
p= *_i32(a,uint32(b)+508)
q= *_i32(a,uint32(b)+496)
m.T0[q].(func(*base.Module,int32,int32,int32))(m,b,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(b)+460)=0
*_i32(a,uint32(b)+480)=0
s= *_i32(a,uint32(b)+40)
t= *_i32(a,uint32(b)+36)
Fn36549(m,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+40)=f
v= *_i32(a,uint32(b)+44)
Fn36491(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+44)=0
goto g
}
func Fn4883(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
c=m.G0
b=c-80
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8467375
Fn9007(m,2,b- -64)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8467359
Fn9007(m,2,b+48)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+36)=9436744
*_i32(a,uint32(b)+32)=9272472
Fn9007(m,2,b+32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+20)=9425597
*_i32(a,uint32(b)+16)=8743292
Fn9007(m,2,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=9433073
*_i32(a,uint32(b))=8743254
Fn9007(m,2,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn9008(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11006(m,l0)
a=m.M
k=m.ExcPending
if k==0{m.G0=b+80
return
}
a:return
}
func Fn5119(m*base.Module,l0 int32){a:=m.M
var d,c,o,e,b,p,f,q,g,r,s,t,h,u,i,v int32
var w,j,x,k,l,n,y,z int32
d=l0-8
c= *_i32(a,uint32(d))
if c==0{goto b
}
o= *_i32(a,uint32(c))
if o!=0{goto e
}
n=c
f:Fn11415(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
e:e= *_i32(a,uint32(c)+4)
if e!=0{goto g
}
h:k=0
*_i32(a,uint32(c))=k
l= *_i32(a,uint32(d))
if l==k{goto b
}
n=l
goto f
g:b=e
i:p=int32(*_u8(a,uint32(b)+9))
if p==0{goto c
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
g=q-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
r= *_i32(a,uint32(b))
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:t=int32(*_u8(a,uint32(b)+25))
if t==0{goto d
}
h= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(h))
i=u-1
*_i32(a,uint32(h))=i
if i!=0{goto d
}
v= *_i32(a,uint32(b)+16)
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:j= *_i32(a,uint32(b)+36)
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j!=0{b=j
goto i
}
goto h
a:return
}
func Fn5150(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,b,q,c,d,r,e,f,g,j,k,l,h,n,i int32
var s,t,u,v,w,x,y,z int32
o= *_i32(a,uint32(l0)+28)
if o!=0{goto f
}
b= *(*int32)(unsafe.Add(a,_consts[34]))
if b==0{goto b
}
q=int32(*_u8(a,uint32(b)))
if q==0{goto b
}
c=Fn37997(m,b)
a=m.M
d= *(*int32)(unsafe.Add(a,_consts[35]))
if d==0{goto c
}
r=Fn37997(m,d)
a=m.M
if uint32(r)<uint32(c){goto c
}
e=0
if c==e{i=e
goto d
}
f=d
g=b
j=c
g:k=int32(*_u8(a,uint32(f)))
l=int32(*_u8(a,uint32(g)))
if k==l{goto h
}
i=k-l
d:if i==0{goto b
}
c:Fn13870(m,2,8874591,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
f:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
b:t=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
if t!=1{goto e
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if u&1==0{goto e
}
v= *(*int32)(unsafe.Add(a,_consts[38]))
w=int32(*_u8(a,uint32(v)+104))
if w!=0{goto i
}
e: *_i32(a,uint32(l1)+8)=2
return
h:h=1
n=j-h
if n!=0{f=f+h
g=g+h
j=n
goto g
}
i=e
goto d
i:Fn5224(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn5232(m,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn5223(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
}
func Fn5204(m*base.Module){a:=m.M
var c,f,n,d,b,g,o,p,e,h,i,q,r,j,k,l int32
var s,t,u int32
var v int64
c= *(*int32)(unsafe.Add(a,_consts[39]))
f= *_i32(a,uint32(c)+20)
if f!=0{goto b
}
l=c
c:Fn13313(m,l)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[39]))
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[39]))=0
d:return
b:n= *_i32(a,uint32(c)+16)
d=0
b=n
g=f
e:o=int32(*_u8(a,uint32(c)+8))
if o&4!=0{goto f
}
p= *_i32(a,uint32(b)+16)
e=p
h=d
i=b+32
g:q=int32(*_u8(a,uint32(b)+8))
if q!=0{goto h
}
i:j=g-1
if j!=0{d=h
b=i
g=j
goto e
}
k= *(*int32)(unsafe.Add(a,_consts[39]))
if k==0{goto d
}
l=k
goto c
f:e=d
h=d+1
i=b+16
goto g
h:v= *_i64(a,uint32(b))
*_u32(a,uint32(e))=uint32(v)
r= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=r|32
goto i
a:return
}
func Fn5337(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,g,h,i,j,c,k,l,n int32
var d int64
e=m.G0
b=e-48
m.G0=b
d= *_i64(a,uint32(l0)+8)
if d==20240423{goto b
}
k= *_i32(a,uint32(l0))
*_i32(a,uint32(b+16))=20240423
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b))=k
Fn13872(m,1,9099243,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn13872(m,1,8551570,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:f=Fn13251(m,28088176,8706570,3)
a=m.M
if f==0{goto c
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+40)=13
*_i32(a,uint32(b)+32)=l0
i=Fn13291(m,27991232,h,g,b+32)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
m.G0=b+48
if i!=0{goto d
}
c= -1
e:return c
a:return 0
d:c=0
goto e
}
func Fn5403(m*base.Module,l0 int32)int32{a:=m.M
var e,g,f,d,h,b,n,o,i,p,q,c,j,r,k,s int32
var t,u,l,v,w,x,y,z int32
_=y
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
d: *_i64(a,uint32(l0)+28)=0
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+36)
l=m.T0[u].(func(*base.Module,int32)int32)(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l==0{goto e
}
y=Fn5373(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f:return base.B2i32(l!=0)
c:g= *_i32(a,uint32(l0)+32)
if 0<g{goto g
}
k=e
h:Fn11415(m,k)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
g:f=e
d=g
h=0
i:b= *_i32(a,uint32(f))
if b==0{c=d
goto b
}
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{c=d
goto b
}
o= *_i32(a,uint32(b))
i=o-1
*_i32(a,uint32(b))=i
if i!=0{c=d
goto b
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+32)
c=q
b:j=h+1
if j<c{f=f+24
d=c
h=j
goto i
}
r= *_i32(a,uint32(l0)+28)
k=r
goto h
a:return 0
e:w=int32(*_u16(a,uint32(l0)+14))
x=w&65534
*_u16(a,uint32(l0)+14)=uint16(x)
goto f
}
func Fn5547(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var d,p,b,h,q,r,f,s,g,e,t,i,j,k,u,v int32
var w,x,y,z,l,c int32
var n,o int64
_=t
d=0
p=m.G0
b=p-16
m.G0=b
h= *_i32(a,uint32(l0)+4)
n=l1-1002
if 3<uint64(n){goto d
}
switch base.I32_wrap_i64(n)-1{case 0,1:c=d
goto a
case 2:goto e
default:}
w=Fn5354(m,b+8,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{c=d
goto a
}
y= *_i32(a,uint32(h))
z= *_i32(a,uint32(b)+8)
if z!=0{goto f
}
l=255
g: *_i32(a,uint32(y)+72)=l
c:c=1
a:m.G0=b+16
return c
d:if l1!=2{c=d
goto a
}
q=Fn5354(m,b+8,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{c=d
goto a
}
f= *_i32(a,uint32(h))
s= *_i32(a,uint32(b)+8)
g=s*1000
e=0
*_i32(a,uint32(f)+456)=e
t=base.B2i32(e<g)
if e<g{goto h
}
i=e
i: *_i32(a,uint32(f)+500)=i
if e<g{goto j
}
j=0
k: *_i32(a,uint32(f)+452)=j
if e<g{goto l
}
k=0
m: *_i32(a,uint32(f)+448)=k
goto c
b:return 0
h:i=g
goto i
j:j=f
goto k
l:k=15582
goto m
e:u=Fn5354(m,b+8,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{c=d
goto a
}
o= *_i64(a,uint32(b)+8)
if 2<uint64(o){c=d
goto a
}
*_u32(a,uint32(h)+48)=uint32(o)
goto c
f:l= -1
goto g
}
func Fn5576(m*base.Module,l0 int32)int32{a:=m.M
var d,j,k,b,l,e,f,n,o,p,g,q,r,h,s,t int32
var u,c,v,w,x,y,z,A,i int32
_=v
d= *_i32(a,uint32(l0))
j= *_i32(a,uint32(d)+16)
k= *(*int32)(unsafe.Add(a,_consts[40]))
if j==k{goto c
}
i=0
d:return i
c:b= *_i32(a,uint32(d)+20)
if b==0{goto e
}
l= *_i32(a,uint32(b)+236)
e=l
f:if e==4192{goto g
}
h:n=Fn36676(m,b,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto i
}
j:g=Fn36648(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g!=0{goto k
}
h=4
if b==0{c=h
goto b
}
s= *_i32(a,uint32(b)+256)
if s!=0{c=h
goto b
}
t= *_i32(a,uint32(b)+260)
if t!=0{c=1
goto b
}
u= *_i32(a,uint32(b)+264)
c=u
b:if c==0{goto l
}
v=27991825
w=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
x=1
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(x)
y=Fn36649(m,b,9359331)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn36628(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(w)
i=0
goto d
e:e=0
goto f
g:f=0
if b==f{goto m
}
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+236)=4192
m:goto h
a:return 0
i:Fn10898(m,8786451,8,8971465,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return-1
k:Fn36628(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto j
l:return 0
}
func Fn5929(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,e,k,c,d,l,f,n int32
_=j
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
if b!=0{goto c
}
e=27832080
d:if e==0{goto e
}
c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
n=0
*_u8(a,uint32(c+f))=uint8(n)
a:m.G0=b+32
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
f:return
c:j=Fn37985(m,b,27832080)
a=m.M
e=b
goto d
e: *_i32(a,uint32(l1)+8)=2
k= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[43]))=k
goto a
g:base.MemoryCopy(m,f,b,c)
goto h
}
func Fn6056(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,k,l,n,s,t,b,u int32
var o,p,v,w,x int32
var q float64
_=w
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto d
}
f=0
if c==f{b=f
goto a
}
g=l0+48
h=7
i=int32(*_u8(a,uint32(l0)+56))
if i==h{goto e
}
if i==1{b=0
goto a
}
j=9
k=g
l=h
n=1
f:Fn11503(m,j,n,0,l,k)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return
a:u= *_i32(a,uint32(l0)+16)
q=float64(0)
o=0
p=Fn6589(m,9425603,9,6379,q,q,o,o,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(u-8))=p
if b!=0{goto g
}
c:return
e:t= *_i32(a,uint32(g))
b=t
goto a
d:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{j=d
k=e
l=0
n=0
goto f
}
b:return
g:w=Fn6587(m,p,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn6364(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var c,h,b,d,e,f,g,i,j,k,l,n,o,p,q,r int32
var s int32
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
if c<l6{goto c
}
d=c
d:if l1!=0{goto e
}
e=1
f:if 0<l7{goto g
}
f=0
h:g= *_i32(a,uint32(l1<<2)+uint32(_consts[44]))
i=Fn37997(m,g)
a=m.M
Fn6483(m,b,d+e+f,g,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l1!=0{goto i
}
j:Fn6522(m,b,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l7!=0{goto k
}
l:if l6!=0{goto m
}
b:r= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=r
s= *_i32(a,uint32(b)+4)
m.G0=b+16
return s
c:d=2
goto d
e:e=2
goto f
g:f=2
goto h
a:return 0
i:Fn6484(m,b,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto j
k:Fn6484(m,b,9187542,5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn6521(m,b,l7)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto l
m:Fn6484(m,b,9277085,5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn6484(m,b,l5,l6)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn6414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,c int32
var n int64
d=m.G0
a=d-80
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+64))=0
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+44))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8784294,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+60))
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+4))=j
n= *(*int64)(unsafe.Add(b,uint32(a)+64))
*(*int64)(unsafe.Add(b,uint32(a)+8))=n
k=Fn6514(m,l1,l4,l2,9254436,8438506,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=k
c=0
goto c
}
func Fn6495(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,j,f,b,k,c,l,d,n,o,p,q,r,s,t int32
var u,v,h,w,g int32
_=t
e=0
if l1== -1{g=e
goto b
}
i=Fn6486(m,l0,1,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{g=e
goto b
}
f=l1+2
b=Fn11462(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if-1<=l1{goto e
}
f:w=0
*_u8(a,uint32(l1+b))=uint8(w)
g=b
b:return g
a:return 0
e:c=e
g:l= *_i32(a,uint32(l0))
d=Fn11211(m,l,c+b,f-c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d<=0{goto h
}
r= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(l0)+196)=r+d
c:h=c+d
if h<f{c=h
goto g
}
goto f
d:s= *(*int32)(unsafe.Add(a,_consts[45]))
t=Fn11970(m,s,8512405,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
h:if d<0{goto d
}
o= *_i32(a,uint32(l0))
p=Fn11213(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
goto c
goto c
}
func Fn6540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,d,g,h,i,j,e,k,l,n,o,p,q,r,s int32
var t,c int32
var u int64
_=o
f=m.G0
b=f-32
m.G0=b
if l4!= -559038242{goto c
}
q=Fn6496(m,b,l1,l2,l3,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
b:m.G0=b+32
return c
d:s=Fn6498(m,l1,l2,l3,1,2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
goto b
c:if l4!=0{goto d
}
d=Fn6501(m,l2,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{goto e
}
h= *_i32(a,uint32(b)+28)
Fn6502(m,l2,d,h,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
f:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto g
}
n= *_i32(a,uint32(l3))
o=Fn13302(m,n,b+8)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
e: *_i32(a,uint32(b)+16)=2
e= -1
goto f
g:l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=l
u= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=u
c=e
goto b
}
func Fn6543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,d,h,i,j,k,e,l,n,o,p,q,r,s,f int32
var t,u,c int32
var v int64
_=p
g=m.G0
b=g-32
m.G0=b
if l4!= -559038242{goto c
}
r=Fn6496(m,b,l1,l2,l3,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=r
b:m.G0=b+32
return c
d:f=0
t=Fn6498(m,l1,l2,l3,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
goto b
c:if l4!=0{goto d
}
d=Fn6501(m,l2,b+28)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d==0{goto e
}
i= *_i32(a,uint32(b)+28)
Fn6502(m,l2,d,i,b+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11415(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
f:l=int32(*_u16(a,uint32(l2)+148))
if l==0{goto g
}
o= *_i32(a,uint32(l3))
p=Fn13302(m,o,b+8)
a=m.M
q=m.ExcPending
if q==0{c=e
goto b
}
a:return 0
e: *_i32(a,uint32(b)+16)=2
e= -1
goto f
g:n= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=n
v= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=v
c=e
goto b
}
func Fn7024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,d,i,b,j,e,k,f,l,n,o,c,p,q,r,s int32
var t,u,v,w,g,x,y,z,A,B,C,D int32
h= *_i32(a,uint32(l2)+uint32(_consts[46]))
if h!=43{goto c
}
r=int32(*_u16(a,uint32(l3)+8))
if r!=0{goto d
}
e:Fn11415(m,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
c:d=0
Fn10898(m,d,1,9007929,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l3))
j=int32(*_u8(a,uint32(b)+9))
if j==0{c=b
goto b
}
e= *_i32(a,uint32(b))
k= *_i32(a,uint32(e))
f=k-1
*_i32(a,uint32(e))=f
if f!=0{c=b
goto b
}
l= *_i32(a,uint32(b))
Fn13802(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l3))
c=o
b:Fn11415(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11415(m,l3)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l1)+8)=2
return
}
a:return
d:s= *_i32(a,uint32(l2))
t=int32(*_u16(a,uint32(s)+148))
if t!=1{goto f
}
x= *_i32(a,uint32(l3))
y=Fn13668(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11567(m,l2+81960,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g:B= *_i32(a,uint32(l3))
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
f:u= *_i32(a,uint32(l3))
v=Fn13668(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
goto g
h:g=3
goto i
}
func Fn7389(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,j,k,l,n,o int32
var p,q,d int64
_=q
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[47]))
if h!=2{goto e
}
*_i64(a,uint32(b)+8)= -1
j= *(*int32)(unsafe.Add(a,_consts[48]))
if j==0{goto f
}
b:p= *(*int64)(unsafe.Add(a,_consts[49]))
l= *(*int32)(unsafe.Add(a,_consts[50]))
n= *_i32(a,uint32(l)+24)
q=m.T0[n].(func(*base.Module,int32,int64,int32)int64)(m,27996956,p,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
d= *_i64(a,uint32(b)+8)
if 0<=d{goto g
}
h: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+16
return
d:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto a
}
c:return
e:c=0
Fn10898(m,c,2,8737136,c)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto a
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
goto a
f:k=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if k&1==0{goto h
}
goto b
goto b
}
func Fn7633(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,G,q,r,c,s,H,I,t,i,u,v,J,f,w int32
var x,j,b,k,d,y,l,z,A,g,h,B,C,K,L,N int32
var O,D,e,E,P,Q,F,n,R,S,T,U,V,W,X int32
o= *_i32(a,uint32(l1))
if o==0{goto g
}
q=o
h: *_i64(a,uint32(q))=0
r= *_i32(a,uint32(l0)+44)
if r!=0{goto i
}
j:i=0
k:u= *_i32(a,uint32(l1))
v=0
*_u8(a,uint32(u)+4)=uint8(v)
if i==v{goto a
}
J= *_i32(a,uint32(i)+12)
f= *_i32(a,uint32(J)+40)
w=8879606
x=int32(*_u8(a,uint32(f)))
if x==0{goto l
}
j=f+1
b=w
k=4
d=x
m:y=int32(*_u8(a,uint32(b)))
if d!=y{g=b
h=d
goto b
}
if y==0{g=b
h=d
goto b
}
if k==0{g=b
h=d
goto b
}
l=1
z=b+l
A=int32(*_u8(a,uint32(j)))
if A!=0{j=j+l
b=z
k=k-l
d=A
goto m
}
g=z
h=0
b:B=g
C=h
n:K=int32(*_u8(a,uint32(B)))
if C-K!=0{goto o
}
p:O=1
*_u8(a,uint32(u)+4)=uint8(O)
a:D= *_i32(a,uint32(l0)+44)
if D!=0{goto q
}
r:n=0
s:if n==0{goto t
}
c:S= *_i32(a,uint32(n)+12)
T= *_i32(a,uint32(S)+40)
U= *_i32(a,uint32(l0)+8)
V=Fn7621(m,T,U,1)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
X= *_i32(a,uint32(l1))
*_i32(a,uint32(X))=V
return
g:p=Fn11434(m)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(l1))=p
q=p
goto h
}
d:return
i:c=r
u:s= *_i32(a,uint32(c)+8)
if s==0{goto e
}
H=Fn37990(m,s,9023392)
a=m.M
if H!=0{goto e
}
I= *_i32(a,uint32(c)+36)
if 0|I==0{i=c
goto k
}
e:t= *_i32(a,uint32(c)+24)
if t!=0{c=t
goto u
}
goto j
l:B=w
C=0
goto n
o:L=int32(*_u8(a,uint32(f)))
if L!=49{goto a
}
N=int32(*_u8(a,uint32(f)+1))
if N!=0{goto a
}
goto p
q:e=D
v:E= *_i32(a,uint32(e)+8)
if E==0{goto f
}
P=Fn37990(m,E,8884994)
a=m.M
if P!=0{goto f
}
Q= *_i32(a,uint32(e)+36)
if 0|Q==0{n=e
goto s
}
f:F= *_i32(a,uint32(e)+24)
if F!=0{e=F
goto v
}
goto r
t:Fn13870(m,1,8882527,0)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
goto c
goto c
}
func Fn7660(m*base.Module,l0 int32){a:=m.M
var j,b,k,c,l,d,n,o,p,e,q,r,s,f,t,u int32
var v,g,w,x,y,h,z,A,B,i,C,D,E,F int32
Fn13313(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+84)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+80)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+60)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+64)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+56)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+76)
if g!=0{goto m
}
n:h= *_i32(a,uint32(l0)+68)
if h!=0{goto o
}
p:i= *_i32(a,uint32(l0)+72)
if i!=0{goto q
}
b:Fn11415(m,l0)
a=m.M
F=m.ExcPending
if F==0{return
}
a:return
c:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto f
g:Fn13313(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+60)
Fn11415(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto h
i:Fn13313(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+64)
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto j
k:Fn13313(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+56)
Fn11415(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto l
m:Fn13313(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+76)
Fn11415(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto n
o:Fn13313(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+68)
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto p
q:Fn13313(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+72)
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn7754(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,g,l,c,n,d,o,p,q,e,f int32
var r int64
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,9602890,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j!= -1{goto d
}
e:m.G0=b+16
return
c:return
d:g= *_i32(a,uint32(l0)+16)
r= *_i64(a,uint32(g)+80)
l= *_i32(a,uint32(g)+88)
*_i32(a,uint32(l1)+8)=l
*_i64(a,uint32(l1))=r
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
if n==0{goto a
}
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+80)=c
o=int32(*_u8(a,uint32(c)+4))
if o&64!=0{e=d
f=6
goto b
}
p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
e=d
f=262
b: *_i32(a,uint32(e)+88)=f
goto e
a:q= *_i32(a,uint32(l0)+16)
e=q
f=1
goto b
}
func Fn7833(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,b,f,g,h,d,i,j,k,l int32
e=m.G0
c=e-16
m.G0=c
b= *_i32(a,uint32(l0))
if b==0{goto c
}
f=int32(*_u16(a,uint32(b)))
if f==0{goto d
}
g=Fn13254(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
d=int32(*_u16(a,uint32(b)))
switch d-1{case 0:goto e
case 1:goto f
case 2:goto g
default:}
*_i32(a,uint32(c))=d
Fn7834(m,l2,9032534,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:m.G0=c+16
return
c: *_i32(a,uint32(l1)+8)=1
goto a
d: *_i32(a,uint32(l1)+8)=1
goto a
b:return
g:Fn7832(m,b,l1,23386576,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
f:Fn7832(m,b,l1,23386432,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
e:Fn7832(m,b,l1,23386336,l2)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
goto a
}
func Fn7963(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,v,w,x,y,z,d,A,f,g,B,h int32
var b,i,j,k,l,n,e,o,p,q,C int32
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
t=Fn11538(m,s,8635180,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto c
}
x= *_i32(a,uint32(c)+8)
if x!=64{goto d
}
d=Fn11440(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=32
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g= *_i32(a,uint32(c)+12)
B=m.G0
h=896
b=B-h
m.G0=b
i=b+848
Fn36966(m,i,g)
a=m.M
j=b+800
Fn36966(m,j,g+f)
a=m.M
k=b+320
Fn36993(m,k,i)
a=m.M
l=b+160
Fn36993(m,l,j)
a=m.M
n=b+640
Fn36975(m,n,l)
a=m.M
e=b+480
Fn36971(m,e,k,n)
a=m.M
o=b+600
Fn36970(m,b,e,o)
a=m.M
p=b+520
q=b+560
Fn36970(m,b+40,p,q)
a=m.M
Fn36970(m,b+80,q,o)
a=m.M
Fn36970(m,b+120,e,p)
a=m.M
Fn36991(m,d+20,b)
a=m.M
m.G0=b+h
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
C=0
*_u8(a,uint32(d)+52)=uint8(C)
b:m.G0=c+16
return
a:return
c:v= *(*int32)(unsafe.Add(a,_consts[7]))
Fn7880(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:y= *(*int32)(unsafe.Add(a,_consts[52]))
Fn11514(m,y,1,8840010,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn7984(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,c,n,o int32
var p,q int64
d=m.G0
b=d-48
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
f=Fn11538(m,e,8635180,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
h= *_i32(a,uint32(b)+44)
i= *_i32(a,uint32(b)+40)
j=Fn37033(m,b+16,h,i)
a=m.M
if j!=0{goto c
}
c=Fn11438(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+16)=16
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=0
*_u8(a,uint32(c)+36)=uint8(o)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
p= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+20)=p
q= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+28)=q
b:m.G0=b+48
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[52]))
Fn11514(m,k,1,8545462,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn8127(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,d,i,f,j,k,c,l,n,o,p,e,q,r int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
d=b-4168
i= *_i32(a,uint32(b-4144))
f=i&240
if f!=0{goto d
}
o=Fn8125(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
e=0
Fn8128(m,e,d,e,e,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
b:return
e:r= *_i32(a,uint32(b))
*_i32(a,uint32(b))=r+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
goto b
d:if f!=32{goto e
}
j=Fn8125(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
c= *_i32(a,uint32(b-4152))
*_i32(a,uint32(l1))=c
l=int32(*_u8(a,uint32(c)+4))
if l&64==0{n= *_i32(a,uint32(c))
*_i32(a,uint32(c))=n+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn8273(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,l,n,b,o,c,e,p,f,q,r,s int32
var t,u,d,v int64
_=k
g=int32(*_u8(a,uint32(l1)+8))
if g==4{goto c
}
u=Fn8268(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[7]))
if i!=0{goto b
}
d=u
d:v= *_i64(a,uint32(l0))
if uint64(v)<=uint64(d){goto e
}
n= *_i32(a,uint32(l0)+8)
b=n+base.I32_wrap_i64(d)<<4
o=int32(*_u8(a,uint32(b)+9))
if o!=0{goto f
}
*_i32(a,uint32(b)+8)=1
*_i64(a,uint32(b))=0
b:return
c:t= *_i64(a,uint32(l1))
d=t
goto d
a:return
e:j= *(*int32)(unsafe.Add(a,_consts[53]))
k=Fn11970(m,j,8961318,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
f: *_i64(a,uint32(b)+4)=4294967296
c= *_i32(a,uint32(b))
e=0
*_i32(a,uint32(b))=e
p= *_i32(a,uint32(c))
f=p-1
*_i32(a,uint32(c))=f
if f==e{goto g
}
r= *_i32(a,uint32(c)+4)
if r&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
g:Fn13802(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
}
func Fn8302(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,c,d,e,f,g,h,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_=n,s
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
c=16
d=l0+c
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e-c))
g= *_i32(a,uint32(f)+20)
if g&1!=0{goto d
}
if g&2==0{goto e
}
h=9478948
f:l= *(*int32)(unsafe.Add(a,_consts[54]))
n=Fn11970(m,l,h,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
e:p=Fn8297(m,f,b,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto g
}
u= *_i32(a,uint32(e-12))
Fn8303(m,l1,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn13803(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13803(m,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
d:h=9477748
goto f
g:r= *(*int32)(unsafe.Add(a,_consts[54]))
s=Fn11970(m,r,8695615,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn8526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,l,n,g,o,b,d,p,q,h,r,c,e,i,s,t int32
var u,v,w,j,x,y,z,k,A int32
f=0
l=int32(*_u8(a,uint32(l0)+8))
if l==6{goto d
}
g=Fn13655(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=g
d=g
e:p=int32(*_u8(a,uint32(l1)+8))
if p==6{goto f
}
h=Fn13655(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=h
e=h
g:i=20
s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(e)+16)
u=Fn9360(m,d+i,s,e+i,t,l2)
a=m.M
if b==0{goto b
}
v=int32(*_u8(a,uint32(b)+4))
if v&64!=0{goto b
}
w= *_i32(a,uint32(b))
j=w-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:if c==0{goto c
}
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{goto c
}
z= *_i32(a,uint32(c))
k=z-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:return u
d:n= *_i32(a,uint32(l0))
b=f
d=n
goto e
a:return 0
f:q= *_i32(a,uint32(l1))
c=f
e=q
goto g
}
func Fn8628(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,f,g,s,h,i,d,t,u,j,k,v,l,n,o int32
var e,w,x,p,q,b int32
c=Fn13685(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{return 0
}
f=int32(*_u8(a,uint32(l1)+8))
if f==10{g= *_i32(a,uint32(l1))
s=int32(*_u8(a,uint32(g)+16))
h=g+8
i=s
}else{h=l1
i=f
}
if i&255!=8{b=c
}else{if c!=1{b=c
}else{d= *_i32(a,uint32(h))
t= *_i32(a,uint32(d)+16)
u=int32(*_u8(a,uint32(t)+19))
if u&16==0{b=1
}else{j=int32(*_u8(a,uint32(l0)+8))
if j==10{k= *_i32(a,uint32(l0))
v=int32(*_u8(a,uint32(k)+16))
l=k+8
n=v
}else{l=l0
n=j
}
o= -1
if n&255!=8{b=o
}else{e= *_i32(a,uint32(l))
w= *_i32(a,uint32(e)+16)
x=int32(*_u8(a,uint32(w)+19))
if x&16==0{b=o
}else{if uint32(e)<uint32(d){p= -1
}else{p=1
}
if d!=e{q=p
}else{q=0
}
b=q
}
}
}
}
}
return b
}
func Fn8705(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,f,t,g,u,d,v,h,w,x,i,j,k,l,y int32
var z,n,A,c,o,p,q int32
var r,B,e int64
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto d
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
h=1
w=Fn11526(m,d,b+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
i=h
j=d
k=9
g:l=0
Fn11503(m,k,i,l,l,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:if 4294967296<=uint64(e){goto h
}
n=base.I32_wrap_i64(e)
A=m.G0
c=A-16
m.G0=c
*_i32(a,uint32(c)+12)=0
o=1000000
p=base.I32_div_u_s(n,o)
*_i64(a,uint32(c))=base.I64_extend_i32_u(p)
*_i32(a,uint32(c)+8)=(n-p*o)*1000
q=Fn37735(m,c)
a=m.M
if q!=0{goto i
}
j:m.G0=c+16
goto b
f:B= *_i64(a,uint32(b)+8)
e=B
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{i=0
j=0
k=f
goto g
}
a:return
e:r= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=r
e=r
goto c
h: *_i32(a,uint32(b))= -1
Fn11511(m,1,8446915,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i: *(*int32)(unsafe.Add(a,_consts[42]))=q
goto j
}
func Fn8718(m*base.Module){a:=m.M
var g,r,b,h,i,j,s,t,u,c,k,d,l,v,w,x int32
var n,o,e,p,q,y,f,z int32
var A int64
_=t
g=0
r=m.G0
b=r-192
m.G0=b
h= -1
i=g
j=g
b:if h!=1{goto c
}
d=j
l=i
d:if l==0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[55]))=d
g:m.G0=b+192
return
c:s= *(*int32)(unsafe.Add(a,_consts[56]))
if s==0{goto g
}
t=28089328
u= *(*int32)(unsafe.Add(a,_consts[55]))
c=b+16
*(*int32)(unsafe.Add(a,_consts[55]))=c
k=b+12
if k!=0{*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=k
d=u
l=0
goto d
}
base.Wasm_trap_unreachable()
for{}
e:v= *(*int32)(unsafe.Add(a,_consts[56]))
Fn13318(m,v,6648)
a=m.M
w=m.ExcPending
if w==0{goto f
}
x=int32(m.ExcTag)
A=int64(m.ExcVals[0])
m.ExcPending=0
if x==0{goto h
}
m.ExcPending=1
i:return
h:n=int32(A)
m.G0=b
o= *_i32(a,uint32(n+4))
e= *_i32(a,uint32(n))
p=b+12
q= *_i32(a,uint32(e)+4)
if q==0{goto a
}
if p==0{goto a
}
y= *_i32(a,uint32(e))
if y==p{goto j
}
f=0
k:if f==0{goto l
}
h=f
i=o
j=d
goto b
a:base.Wasm_trap_unreachable()
for{}
j:f=q
goto k
l:Fn14365(m,e,o)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
base.Wasm_trap_unreachable()
for{}
}
func Fn8750(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,H,q,I,f,J,r,s,K,t,c,L,N,u,v int32
var w,x,y,z,O,b,g,h,P,A,i,B,d,e,C,Q int32
var R,D,j,E,k,l,F int32
var G,S,T,n,U int64
_=S
o=0
p=1
H= *_i32(a,uint32(l0)+28)
if H!=p{goto h
}
f=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto i
}
t= *_i32(a,uint32(f))
if t!=0{c=t
goto b
}
b=0
j:g= *(*int32)(unsafe.Add(a,_consts[57]))
if g==0{goto k
}
G= *_i64(a,uint32(b)+8)
if G==0{goto l
}
n=G
m:h= *_i32(a,uint32(g)+16)
P= *_i32(a,uint32(g)+12)
A= *_i32(a,uint32(h+(P|base.I32_wrap_i64(n))<<2))
if A== -1{goto n
}
i=A+h
B= *_i32(a,uint32(i)+24)
if B==b{k=i
goto c
}
d=i
e=B
o:U= *_i64(a,uint32(d)+16)
if U!=n{goto a
}
if e==0{goto a
}
C= *_i32(a,uint32(e)+16)
Q= *_i32(a,uint32(b)+16)
if C!=Q{goto a
}
R=Fn37983(m,e+20,b+20,C)
a=m.M
if R==0{k=d
goto c
}
a:D= *_i32(a,uint32(d)+12)
if D== -1{goto p
}
j=D+h
E= *_i32(a,uint32(j)+24)
if E!=b{d=j
e=E
goto o
}
k=j
c:l=k
d:if l!=0{goto q
}
F=2
r: *_i32(a,uint32(l1)+8)=F
return
e:Fn11503(m,y,x,0,z,w)
a=m.M
O=m.ExcPending
if O!=0{goto f
}
return
h:q=1
Fn11502(m,q,q)
a=m.M
I=m.ExcPending
if I==0{w=o
x=o
y=p
z=0
goto e
}
f:return
g:w=f
x=u
y=v
z=16
goto e
b:L= *_i32(a,uint32(c)+16)
N=Fn37997(m,c+20)
a=m.M
if L==N{b=c
goto j
}
u=1
v=9
goto g
i:r=1
s=Fn11520(m,f,r)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
if s!=0{c=s
goto b
}
u=r
v=9
goto g
k: *_i32(a,uint32(l1)+8)=2
return
l:S=Fn13772(m,b)
a=m.M
T= *_i64(a,uint32(b)+8)
n=T
goto m
n:l=0
goto d
p:l=0
goto d
q:F=3
goto r
}
func Fn8818(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,d,r,e,f,s,t,b,u,v,w,x,g,h,i int32
var j,k,l,n,y,o,z,A,B,p,C int32
c=1
q= *_i32(a,uint32(l0)+28)
if q!=c{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[7]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=h
l=f
n=1
j:Fn11503(m,k,n,0,j,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:o= *_i32(a,uint32(b)+20)
Fn11185(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn11213(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto k
}
p=2
l: *_i32(a,uint32(l1)+8)=p
Fn11188(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
r=m.ExcPending
if r==0{e=0
j=e
k=c
l=0
n=e
goto j
}
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[58]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[59]))
w= *_i32(a,uint32(b)+16)
if v==w{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
f:h=1
goto g
h:i=0
goto i
k:p=3
goto l
}
func Fn8984(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,n,o,p,q,h,r,i,f,s,d,j,g,t,e,k int32
var l,b int32
a=0
n=Fn11225(m,l0,0,a)
c=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{b=a
goto a
}
p=Fn11218(m,l0)
c=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{b=a
goto a
}
c:h=Fn11218(m,l0)
c=m.M
r=m.ExcPending
if r!=0{goto b
}
if h<0{b=a
goto a
}
if h&128!=0{goto c
}
i=a
d:f=Fn11218(m,l0)
c=m.M
s=m.ExcPending
if s!=0{goto b
}
if f<0{b=a
goto a
}
d=f&127|i<<7
if 2048<uint32(d){b=a
goto a
}
if f&128!=0{i=d
goto d
}
j=a
e:g=Fn11218(m,l0)
c=m.M
t=m.ExcPending
if t!=0{goto b
}
if g<0{b=a
goto a
}
e=g&127|j<<7
if 2048<uint32(e){b=a
goto a
}
if g&128!=0{j=e
goto e
}
if d==0{b=a
goto a
}
if e==0{b=a
goto a
}
k=15
if l2!=0{b=k
goto a
}
l= *(*int32)(unsafe.Add(c,uint32(l1)))
*(*int32)(unsafe.Add(c,uint32(l)+4))=e
*(*int32)(unsafe.Add(c,uint32(l)))=d
b=k
a:return b
b:return 0
}
func Fn9022(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,e,f,g,q,c,r,h,s,t,i,j,k,l,u int32
var v int32
var n,o,w,d int64
p=m.G0
b=p-16
m.G0=b
n=4294967295
*_i64(a,uint32(b)+8)=n
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto c
}
if e==0{d=n
goto a
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto d
}
h=1
s=Fn11526(m,c,b+8,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{goto e
}
i=h
j=9
k=c
f:l=0
Fn11503(m,j,i,l,l,k)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g:m.G0=b+16
return
a:Fn8766(m,base.I32_wrap_i64(d))
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+8)=3
goto g
e:w= *_i64(a,uint32(b)+8)
d=w
goto a
c:f=1
g=0
Fn11502(m,g,f)
a=m.M
q=m.ExcPending
if q==0{i=g
j=f
k=0
goto f
}
b:return
d:o= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=o
d=o
goto a
}
func Fn9150(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,k,l int32
var d,n,e,o,p,q,r,c,f int64
_=j
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
b=Fn11079(m)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
d= *(*int64)(unsafe.Add(a,_consts[60]))
if d!= -1{goto d
}
e:if b!=0{goto f
}
j=28000896
k=Fn14085(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[60]))=base.I64_extend_i32_u(k)
l=Fn14086(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[61]))=base.I64_extend_i32_u(l)
r= *(*int64)(unsafe.Add(a,_consts[60]))
c=r
g:if 0<=c{f=c
goto a
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
c:return
a: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
d:n= *(*int64)(unsafe.Add(a,_consts[61]))
if n!= -1{c=d
goto g
}
goto e
f:e=int64(*_u32(a,uint32(b)+28))
*(*int64)(unsafe.Add(a,_consts[60]))=e
o=int64(*_u32(a,uint32(b)+32))
*(*int64)(unsafe.Add(a,_consts[61]))=o
p= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[62]))=p
q= *_i64(a,uint32(b)+88)
*(*int64)(unsafe.Add(a,_consts[63]))=q
f=e
goto a
}
func Fn9153(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,i int32
var j,k,l,n,d,o,p,c int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b=Fn11079(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
j= *(*int64)(unsafe.Add(a,_consts[60]))
if j!= -1{goto c
}
d:if b!=0{goto e
}
h=Fn14085(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[60]))=base.I64_extend_i32_u(h)
i=Fn14086(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[61]))=base.I64_extend_i32_u(i)
f:p= *(*int64)(unsafe.Add(a,_consts[62]))
c=p
g:if c<0{goto h
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
c:k= *(*int64)(unsafe.Add(a,_consts[61]))
if k!= -1{goto f
}
goto d
e:l=int64(*_u32(a,uint32(b)+28))
*(*int64)(unsafe.Add(a,_consts[60]))=l
n=int64(*_u32(a,uint32(b)+32))
*(*int64)(unsafe.Add(a,_consts[61]))=n
d= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[62]))=d
o= *_i64(a,uint32(b)+88)
*(*int64)(unsafe.Add(a,_consts[63]))=o
c=d
goto g
h: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9154(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,i int32
var j,k,l,n,o,d,p,c int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b=Fn11079(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
j= *(*int64)(unsafe.Add(a,_consts[60]))
if j!= -1{goto c
}
d:if b!=0{goto e
}
h=Fn14085(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[60]))=base.I64_extend_i32_u(h)
i=Fn14086(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[61]))=base.I64_extend_i32_u(i)
f:p= *(*int64)(unsafe.Add(a,_consts[63]))
c=p
g:if c<0{goto h
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
c:k= *(*int64)(unsafe.Add(a,_consts[61]))
if k!= -1{goto f
}
goto d
e:l=int64(*_u32(a,uint32(b)+28))
*(*int64)(unsafe.Add(a,_consts[60]))=l
n=int64(*_u32(a,uint32(b)+32))
*(*int64)(unsafe.Add(a,_consts[61]))=n
o= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[62]))=o
d= *_i64(a,uint32(b)+88)
*(*int64)(unsafe.Add(a,_consts[63]))=d
c=d
goto g
h: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9249(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,t,e,u,b,v,w,f,g,x,h,c,y,z,i,j int32
var A,k,l,n,o,p,q,B,r,s,C,D int32
d=0
t= *_i32(a,uint32(l0)+28)
if t!=2{goto c
}
b=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{k=b
l=f
goto e
}
h=g
f:c=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==6{goto g
}
i=2
j=Fn11520(m,c,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j!=0{r=j
goto b
}
k=c
l=i
e:n=4
o=k
p=l
q=9
h:Fn11503(m,q,p,0,n,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
b:s=20
C=Fn14222(m,h+s,r+s)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
return
c:e=2
Fn11502(m,e,e)
a=m.M
u=m.ExcPending
if u==0{n=0
o=d
p=d
q=1
goto h
}
a:return
d:w= *_i32(a,uint32(b))
h=w
goto f
g:z= *_i32(a,uint32(c))
r=z
goto b
}
func Fn9413(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,c,a,i,j,d,e,k,l,q,n,g,o,p,h,r int32
if l1!=0{goto b
}
h=l0
c:r=0
*(*uint8)(unsafe.Add(b,uint32(h)))=uint8(r)
return h-l0
b:f=l1
c=l0
a=l0
d:i=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
j=f-1
if uint32(j)<2{goto a
}
if i!=37{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<6)==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if base.B2i32(uint32(e-48)<10)|base.B2i32(uint32(e|32-97)<6)==0{goto a
}
k=6
l=9
q=int32(uint32(e)>>(uint(k)%32))*l+(e&15|(int32(uint32(d)>>(uint(k)%32))*l+d)<<4)
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(q)
n=a+2
g=f-3
e:o=1
p=c+o
if g!=0{f=g
c=p
a=n+o
goto d
}
h=p
goto c
a: *(*uint8)(unsafe.Add(b,uint32(c)))=uint8(i)
n=a
g=j
goto e
}
func Fn9444(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,g,d,b,n,h,c,o,p,e,i,j,q int32
var k,f,r int64
l=int32(*_u8(a,uint32(l1)+9))
if l==0{goto a
}
g= *_i32(a,uint32(l0))
if g==0{goto a
}
d= *_i32(a,uint32(g)+8)
if d!=0{goto b
}
c:b=Fn11454(m,4096)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
h=0
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+4)
if o==h{goto e
}
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(p)+8)=b
f: *_i32(a,uint32(c)+8)=b
e=b
f=0
g: *_i64(a,uint32(e))=f+1
i=e+base.I32_wrap_i64(f)<<4
j=i+24
*_i64(a,uint32(j))=0
r= *_i64(a,uint32(l1))
q= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(j))=q
*_i64(a,uint32(i+16))=r
a:return
b:k= *_i64(a,uint32(d))
if k<255{e=d
f=k
goto g
}
goto c
d:return
e: *_i32(a,uint32(c)+4)=b
goto f
}
func Fn9508(m*base.Module,l0 int32,l1 int64)int64{a:=m.M
var c,l,n,o,j,f,d,e,g,p,q,h,b int64
var k,i int32
Fn14139(m,l0,0,40)
a=m.M
c= -1
l= *_i64(a,uint32(l0)+8)
if uint64(l)<40{b=c
goto a
}
n= *_i64(a,uint32(l0)+16)
o= *_i64(a,uint32(l0-8))
if uint64(o)<uint64(n){b=c
goto a
}
j= *_i64(a,uint32(l0)+16)
f= *_i64(a,uint32(l0)+8)
if uint64(j)<=uint64(f){b=c
goto a
}
if uint64(j-f)<32{b=c
goto a
}
d=f
b:k=base.I32_wrap_i64(d)
Fn14139(m,l0,k,24)
a=m.M
i=l0+k
e= *_i64(a,uint32(i)+16)
if uint64(e)<32{b=c
goto a
}
g= *_i64(a,uint32(l0)+16)
if uint64(g-d)<uint64(e){b=c
goto a
}
p= *_i64(a,uint32(i)+8)
if uint64(e-24)<uint64(p){b=c
goto a
}
q= *_i64(a,uint32(i))
if l1!=q{goto c
}
b=d
a:return b
c:h=d+e
if uint64(g)<=uint64(h){b=c
goto a
}
if uint64(g-h)<32{b=c
goto a
}
d=h
goto b
}
func Fn9720(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,e,c,j,f,k,l,n,o,d,p,g,h int32
b= *_i32(a,uint32(l0)+36)
if b==0{goto b
}
e= *_i32(a,uint32(l0)+32)
if b==1{goto c
}
c=Fn11465(m,b,1,24)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto e
}
f:k=0
*_u8(a,uint32(b+f))=uint8(k)
d=c
a: *_i32(a,uint32(l2))=d
p=int32(*_u8(a,uint32(d)+4))
if p&64!=0{goto g
}
g=262
h:h=g
i: *_i32(a,uint32(l2)+8)=h
return 0
c:n=int32(*_u8(a,uint32(e)))
o= *_i32(a,uint32(n<<2)+uint32(_consts[64]))
d=o
goto a
j:l= *(*int32)(unsafe.Add(a,_consts[2]))
d=l
goto a
b:i= *_i32(a,uint32(l0)+44)
if i!=0{goto j
}
h=1
goto i
d:return 0
e:base.MemoryCopy(m,f,e,b)
goto f
g:g=6
goto h
}
func Fn9721(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,e,c,j,f,k,l,n,o,d,p,g,h int32
b= *_i32(a,uint32(l0)+44)
i= *_i32(a,uint32(l0)+36)
if b|i!=0{goto b
}
h=1
c: *_i32(a,uint32(l2)+8)=h
return 0
b:e= *_i32(a,uint32(l0)+40)
if 2<=uint32(b){goto d
}
if b==0{goto e
}
n=int32(*_u8(a,uint32(e)))
o= *_i32(a,uint32(n<<2)+uint32(_consts[64]))
d=o
a: *_i32(a,uint32(l2))=d
p=int32(*_u8(a,uint32(d)+4))
if p&64!=0{goto f
}
g=262
g:h=g
goto c
d:c=Fn11465(m,b,1,24)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto i
}
j:k=0
*_u8(a,uint32(b+f))=uint8(k)
d=c
goto a
h:return 0
i:base.MemoryCopy(m,f,e,b)
goto j
e:l= *(*int32)(unsafe.Add(a,_consts[2]))
d=l
goto a
f:g=6
goto g
}
func Fn9746(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g int32
switch l0{case 0:g=48
goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
case 8:goto i
case 9:goto j
case 10:goto k
case 11:goto l
case 12:goto m
case 13:goto n
case 14:goto o
default:}
if l1==1{goto p
}
f=102
q:g=f
a:return g
o:if l1==1{goto r
}
e=101
s:return e
n:if l1==1{goto t
}
d=100
u:return d
m:if l1==1{goto v
}
c=99
w:return c
l:if l1==1{goto x
}
b=98
y:return b
k:if l1==1{goto z
}
a=97
A:return a
j:return 57
i:return 56
h:return 55
g:return 54
f:return 53
e:return 52
d:return 51
c:return 50
b:return 49
z:a=65
goto A
x:b=66
goto y
v:c=67
goto w
t:d=68
goto u
r:e=69
goto s
p:f=70
goto q
}
func Fn9794(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,s,d,t,u,v,w,x,c,q,y,z,A,h,e int32
var B,f,C,g,D,i,E,j,r,k,l,n,F,G,b int32
_=s
o=2
if l0==0{b=o
goto a
}
p=0
if base.B2i32(l1==p)==base.B2i32(l2!=p){b=o
goto a
}
s=23633176
d=0
t= *(*int32)(unsafe.Add(a,_consts[65]))
if t==0{c=d
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[66]))
if u==0{c=d
goto b
}
v= *(*int32)(unsafe.Add(a,_consts[67]))
if v==0{c=d
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[68]))
if w==0{c=d
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[69]))
c=base.B2i32(x!=0)
b:if c!=1{b=10
goto a
}
if uint32(l1)<uint32(l2){goto e
}
q=0
f:if q==0{goto g
}
A=int32(*_u8(a,uint32(l1)))
if A==91{goto h
}
g=0
D=m.G0
i=D-16
m.G0=i
if l1==g{j=g
goto c
}
if l2==0{j=g
goto c
}
E=Fn9754(m,i+12,l1,l2)
a=m.M
j=base.B2i32(E==0)
c:m.G0=i+16
if j!=0{goto i
}
r=3
j:k=l1
l=l2
n=r
d:F=Fn9795(m,l0,n,k,l,23633176)
a=m.M
G=m.ExcPending
if G!=0{goto k
}
b=F
a:return b
e:q=l1
goto f
g:y=Fn9795(m,l0,3,l1,l2,23633176)
a=m.M
z=m.ExcPending
if z==0{return y
}
k:return 0
h:h=1
if l2-l1<2{b=h
goto a
}
e=l2-1
B=int32(*_u8(a,uint32(e)))
if B!=93{b=h
goto a
}
f=l1+1
if uint32(e)<=uint32(f){b=h
goto a
}
C=int32(*_u8(a,uint32(f)))
if C|32==118{k=f
l=e
n=2
goto d
}
k=f
l=e
n=1
goto d
i:r=g
goto j
}
func Fn9839(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,b,d,k,e,l,f,n,o,p,q,r int32
var s,t,u,v int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+12)
j=int32(*_u8(a,uint32(c)))
if j==1{goto c
}
b= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(c)+104)
if d!=0{goto e
}
f:if b==0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto a
}
l=int32(*_u8(a,uint32(e)))
if l==1{goto a
}
f= *_i32(a,uint32(b))
if f==0{goto a
}
n=int32(*_u8(a,uint32(f)+24))
if n!=101{goto a
}
c:Fn9848(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l0)+8)
Fn9849(m,l0,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
g:v=m.G0
m.G0=v+32
return
d:base.Wasm_trap_unreachable()
for{}
a:t= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto g
e:k=Fn37990(m,8800854,d+20)
a=m.M
if k==0{goto c
}
goto f
b:return
}
func Fn9881(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,c,q,r int32
var s,t int64
_,_=g,o
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0))
switch e-1{case 0:goto c
case 1:goto d
default:}
q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=q
Fn9927(m,7,0,9296876,9567204,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+32
return
d: *_i32(a,uint32(b)+28)=l2
i= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+24)=i
s= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+16)=s
t= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+8)=t
Fn9947(m,b+8,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(b)+8)
o=Fn15033(m,k,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(b+8)+8)
if c!=0{goto e
}
f:goto b
c: *_i32(a,uint32(b)+28)=l2
f= *_i32(a,uint32(l0)+4)
g=Fn38011(m,f,l1,l2)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
e:Fn38023(m,c)
a=m.M
goto f
}
func Fn9903(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ab,ac,ad,F,b,G,j,ae,H,af,ag,r,s,ah,ai,bc int32
var aj,ak,al,am,I,c,J,k,an,K,ao,ap,t,u,aq,ar int32
var bd,as,at,au,av,L,d,N,l,aw,O,ax,ay,v,w,az int32
var aA,be,aB,aC,aD,aE,P,e,Q,n,aF,R,aG,aH,x,y int32
var aI,aJ,bf,aK,aL,aM,aN,S,f,T,o,aO,U,aP,aQ,z int32
var A,aR,aS,bg,aT,aU,aV,aW,V,g,W,p,aX,X,aY,aZ int32
var B,C,a0,a1,bh,a2,a3,a4,a5,Y,h,Z,q,a6,aa,a7 int32
var a8,D,E,a9,ba,bi,bb,i,bj,bk int32
_=bj
ab=8866974
if l1==0{goto i
}
ac=int32(*_u8(a,uint32(l0)))
if ac==0{goto j
}
ad=1
F=l0+ad
b=ab
G=l1-ad
j=ac
k:ae=int32(*_u8(a,uint32(b)))
if j!=ae{r=b
s=j
goto b
}
if ae==0{r=b
s=j
goto b
}
if G==0{r=b
s=j
goto b
}
H=1
af=b+H
ag=int32(*_u8(a,uint32(F)))
if ag!=0{F=F+H
b=af
G=G-H
j=ag
goto k
}
r=af
s=0
b:ah=r
ai=s
l:bc=int32(*_u8(a,uint32(ah)))
aj=ai-bc
m:if aj==0{goto n
}
ak=8690115
if l1==0{goto o
}
al=int32(*_u8(a,uint32(l0)))
if al==0{goto p
}
am=1
I=l0+am
c=ak
J=l1-am
k=al
q:an=int32(*_u8(a,uint32(c)))
if k!=an{t=c
u=k
goto c
}
if an==0{t=c
u=k
goto c
}
if J==0{t=c
u=k
goto c
}
K=1
ao=c+K
ap=int32(*_u8(a,uint32(I)))
if ap!=0{I=I+K
c=ao
J=J-K
k=ap
goto q
}
t=ao
u=0
c:aq=t
ar=u
r:bd=int32(*_u8(a,uint32(aq)))
as=ar-bd
s:if as==0{i=1
goto a
}
at=8965893
if l1==0{goto t
}
au=int32(*_u8(a,uint32(l0)))
if au==0{goto u
}
av=1
L=l0+av
d=at
N=l1-av
l=au
v:aw=int32(*_u8(a,uint32(d)))
if l!=aw{v=d
w=l
goto d
}
if aw==0{v=d
w=l
goto d
}
if N==0{v=d
w=l
goto d
}
O=1
ax=d+O
ay=int32(*_u8(a,uint32(L)))
if ay!=0{L=L+O
d=ax
N=N-O
l=ay
goto v
}
v=ax
w=0
d:az=v
aA=w
w:be=int32(*_u8(a,uint32(az)))
aB=aA-be
x:if aB==0{goto y
}
aC=8835718
if l1==0{goto z
}
aD=int32(*_u8(a,uint32(l0)))
if aD==0{goto A
}
aE=1
P=l0+aE
e=aC
Q=l1-aE
n=aD
B:aF=int32(*_u8(a,uint32(e)))
if n!=aF{x=e
y=n
goto e
}
if aF==0{x=e
y=n
goto e
}
if Q==0{x=e
y=n
goto e
}
R=1
aG=e+R
aH=int32(*_u8(a,uint32(P)))
if aH!=0{P=P+R
e=aG
Q=Q-R
n=aH
goto B
}
x=aG
y=0
e:aI=x
aJ=y
C:bf=int32(*_u8(a,uint32(aI)))
aK=aJ-bf
D:if aK==0{goto E
}
aL=8542833
if l1==0{goto F
}
aM=int32(*_u8(a,uint32(l0)))
if aM==0{goto G
}
aN=1
S=l0+aN
f=aL
T=l1-aN
o=aM
H:aO=int32(*_u8(a,uint32(f)))
if o!=aO{z=f
A=o
goto f
}
if aO==0{z=f
A=o
goto f
}
if T==0{z=f
A=o
goto f
}
U=1
aP=f+U
aQ=int32(*_u8(a,uint32(S)))
if aQ!=0{S=S+U
f=aP
T=T-U
o=aQ
goto H
}
z=aP
A=0
f:aR=z
aS=A
I:bg=int32(*_u8(a,uint32(aR)))
aT=aS-bg
J:if aT==0{goto K
}
aU=8942718
if l1==0{goto L
}
aV=int32(*_u8(a,uint32(l0)))
if aV==0{goto M
}
aW=1
V=l0+aW
g=aU
W=l1-aW
p=aV
N:aX=int32(*_u8(a,uint32(g)))
if p!=aX{B=g
C=p
goto g
}
if aX==0{B=g
C=p
goto g
}
if W==0{B=g
C=p
goto g
}
X=1
aY=g+X
aZ=int32(*_u8(a,uint32(V)))
if aZ!=0{V=V+X
g=aY
W=W-X
p=aZ
goto N
}
B=aY
C=0
g:a0=B
a1=C
O:bh=int32(*_u8(a,uint32(a0)))
a2=a1-bh
P:if a2==0{goto Q
}
a3=8993585
if l1==0{goto R
}
a4=int32(*_u8(a,uint32(l0)))
if a4==0{goto S
}
a5=1
Y=l0+a5
h=a3
Z=l1-a5
q=a4
T:a6=int32(*_u8(a,uint32(h)))
if q!=a6{D=h
E=q
goto h
}
if a6==0{D=h
E=q
goto h
}
if Z==0{D=h
E=q
goto h
}
aa=1
a7=h+aa
a8=int32(*_u8(a,uint32(Y)))
if a8!=0{Y=Y+aa
h=a7
Z=Z-aa
q=a8
goto T
}
D=a7
E=0
h:a9=D
ba=E
U:bi=int32(*_u8(a,uint32(a9)))
bb=ba-bi
V:if bb!=0{goto W
}
i=32
a:bj=28081756
bk= *(*int32)(unsafe.Add(a,_consts[74]))
*(*int32)(unsafe.Add(a,_consts[74]))=bk|i
return 1
i:aj=0
goto m
j:ah=ab
ai=0
goto l
n:return 1
o:as=0
goto s
p:aq=ak
ar=0
goto r
t:aB=0
goto x
u:az=at
aA=0
goto w
y:i=2
goto a
z:aK=0
goto D
A:aI=aC
aJ=0
goto C
E:i=4
goto a
F:aT=0
goto J
G:aR=aL
aS=0
goto I
K:i=8
goto a
L:a2=0
goto P
M:a0=aU
a1=0
goto O
Q:i=16
goto a
R:bb=0
goto V
S:a9=a3
ba=0
goto U
W:return 0
}
func Fn9936(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,r,f,i,j,k,g,h,l,n,o,d,b,s,e,t int32
var p,u,v int32
var q int64
c= *_i32(a,uint32(l0))
if uint32(l1)<uint32(c){goto b
}
r=int32(*_u8(a,uint32(l0)+8))
if r==0{goto b
}
f=l1+1
i=3
j=7
k=0
g=int32(uint32(f)>>(uint(i)%32))+base.B2i32(f&j!=k)
h=int32(uint32(c)>>(uint(i)%32))+base.B2i32(c&j!=k)
if g!=h{goto e
}
f: *_i32(a,uint32(l0))=f
b:t= *_i32(a,uint32(l0)+4)
p=t+int32(uint32(l1)>>3)
u=int32(*_u8(a,uint32(p)))
v=int32(int64(u)|int64(int32(1)<<(uint(l1&7)%32)))
*_u8(a,uint32(p))=uint8(v)
return
e:l=1
q=base.I64_extend_i32_u(l)*base.I64_extend_i32_u(g)
n=base.I32_wrap_i64(q)
if uint32(l|g)<65536{d=n
goto g
}
if base.I32_wrap_i64(int64(uint64(q)>>32))!=0{goto h
}
o=n
i:d=o
g:b=Fn38022(m,d)
a=m.M
if b==0{goto a
}
s=int32(*_u8(a,uint32(b-4)))
if s&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a:e= *_i32(a,uint32(l0)+4)
if c!=0{goto j
}
if e==0{goto c
}
d:Fn38023(m,e)
a=m.M
c: *_i32(a,uint32(l0)+4)=b
goto f
h:o= -1
goto i
j:if e==0{goto c
}
if h==0{goto d
}
base.MemoryCopy(m,b,e,h)
goto d
}
func Fn9937(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,r,f,i,j,k,g,h,l,n,o,d,b,s,e,t int32
var p,u,v int32
var q int64
c= *_i32(a,uint32(l0))
if uint32(l1)<uint32(c){goto b
}
r=int32(*_u8(a,uint32(l0)+8))
if r==0{goto b
}
f=l1+1
i=3
j=7
k=0
g=int32(uint32(f)>>(uint(i)%32))+base.B2i32(f&j!=k)
h=int32(uint32(c)>>(uint(i)%32))+base.B2i32(c&j!=k)
if g!=h{goto e
}
f: *_i32(a,uint32(l0))=f
b:t= *_i32(a,uint32(l0)+4)
p=t+int32(uint32(l1)>>3)
u=int32(*_u8(a,uint32(p)))
v=u&base.I32_rotl(int32(-2),l1&7)
*_u8(a,uint32(p))=uint8(v)
return
e:l=1
q=base.I64_extend_i32_u(l)*base.I64_extend_i32_u(g)
n=base.I32_wrap_i64(q)
if uint32(l|g)<65536{d=n
goto g
}
if base.I32_wrap_i64(int64(uint64(q)>>32))!=0{goto h
}
o=n
i:d=o
g:b=Fn38022(m,d)
a=m.M
if b==0{goto a
}
s=int32(*_u8(a,uint32(b-4)))
if s&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a:e= *_i32(a,uint32(l0)+4)
if c!=0{goto j
}
if e==0{goto c
}
d:Fn38023(m,e)
a=m.M
c: *_i32(a,uint32(l0)+4)=b
goto f
h:o= -1
goto i
j:if e==0{goto c
}
if h==0{goto d
}
base.MemoryCopy(m,b,e,h)
goto d
}
func Fn9943(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,d,e,l,n,h,c,o,i,j,f,g,p,q,r int32
var s int32
b= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
if uint32(d-1)<uint32(e+b){goto a
}
l= *_i32(a,uint32(l0)+8)
f=e
g=l
b:if b!=0{goto c
}
d:p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0))
r=0
*_u8(a,uint32(p+q+b))=uint8(r)
s= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=s+b
return
a:n= *_i32(a,uint32(l0)+8)
h=b+1024
c=Fn38025(m,n,d+h)
a=m.M
*_i32(a,uint32(l0)+8)=c
o= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=o+h
i= *_i32(a,uint32(l0))
if i!=0{f=i
g=c
goto b
}
j=0
*_u8(a,uint32(c))=uint8(j)
f=j
g=c
goto b
c:base.MemoryCopy(m,f+g,k,b)
goto d
}
func Fn10019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aj,b,ak,al,E,am,g,n,F,o,an,G,H,I,ao,ap int32
var aq,ar,as,at,p,h,J,q,au,K,r,d,L,av,aw,ax int32
var N,ay,az,aA,O,s,aB,aC,i,P,t,aD,Q,R,S,aE int32
var aF,aG,aH,aI,aJ,u,j,T,v,aK,U,w,e,V,aL,aM int32
var aN,W,aO,aP,aQ,X,x,aR,k,y,Y,z,aS,Z,aa,ab int32
var aT,aU,aV,aW,aX,aY,A,l,ac,B,aZ,ad,C,f,ae,a0 int32
var a1,a2,af,a3,a4,a5,ag,D,ah,c,a6,a7,ai,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
_,_=bf,bj
aj=m.G0
b=aj-16
m.G0=b
ak=Fn10018(m,l0,b+12)
a=m.M
al=m.ExcPending
if al!=0{goto e
}
if ak==0{goto d
}
E= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(E)+20)
if am==0{goto d
}
g= *_i32(a,uint32(E)+8)
n=Fn37997(m,l1)
a=m.M
if l1!=0{goto j
}
ar= *_i32(a,uint32(g))
as= *_i32(a,uint32(g)+12)
at=base.I32_rem_u_s(int32(-1237862857),as)
p=0
h=0
J=ar+at<<2
k:q=0
au= *_i32(a,uint32(J))
K= *_i32(a,uint32(au))
if K==q{s=q
goto f
}
r=K
l:d= *_i32(a,uint32(r))
L= *_i32(a,uint32(d)+12)
if l1==0{goto m
}
if L==1{goto a
}
aw= *_i32(a,uint32(d)+8)
if p!=aw{goto a
}
ax=int32(*_u8(a,uint32(h)))
N= *_i32(a,uint32(d)+4)
ay=int32(*_u8(a,uint32(N)))
if ax!=ay{goto a
}
az=Fn37983(m,h,N,p)
a=m.M
if az!=0{goto a
}
n:aA= *_i32(a,uint32(d))
*_i32(a,uint32(b+8))=aA
s=1
f:if s==0{goto d
}
aB= *_i32(a,uint32(b)+8)
aC= *_i32(a,uint32(aB)+4)
i= *_i32(a,uint32(aC)+36)
if l2!=0{goto o
}
aH= *_i32(a,uint32(i))
aI= *_i32(a,uint32(i)+12)
aJ=base.I32_rem_u_s(int32(-1237862857),aI)
u=0
j=0
T=aH+aJ<<2
p:v=0
aK= *_i32(a,uint32(T))
U= *_i32(a,uint32(aK))
if U==v{x=v
goto g
}
w=U
q:e= *_i32(a,uint32(w))
V= *_i32(a,uint32(e)+12)
if l2==0{goto r
}
if V==1{goto b
}
aM= *_i32(a,uint32(e)+8)
if u!=aM{goto b
}
aN=int32(*_u8(a,uint32(j)))
W= *_i32(a,uint32(e)+4)
aO=int32(*_u8(a,uint32(W)))
if aN!=aO{goto b
}
aP=Fn37983(m,j,W,u)
a=m.M
if aP!=0{goto b
}
s:aQ= *_i32(a,uint32(e))
*_i32(a,uint32(b))=aQ
x=1
g:if x==0{goto d
}
aR= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(aR)+16)
y=Fn37997(m,l1)
a=m.M
if l1!=0{goto t
}
aW= *_i32(a,uint32(k))
aX= *_i32(a,uint32(k)+12)
aY=base.I32_rem_u_s(int32(-1237862857),aX)
A=0
l=0
ac=aW+aY<<2
u:B=0
aZ= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(aZ))
if ad==B{D=B
goto h
}
C=ad
v:f= *_i32(a,uint32(C))
ae= *_i32(a,uint32(f)+12)
if l1==0{goto w
}
if ae==1{goto c
}
a1= *_i32(a,uint32(f)+8)
if A!=a1{goto c
}
a2=int32(*_u8(a,uint32(l)))
af= *_i32(a,uint32(f)+4)
a3=int32(*_u8(a,uint32(af)))
if a2!=a3{goto c
}
a4=Fn37983(m,l,af,A)
a=m.M
if a4!=0{goto c
}
x:a5= *_i32(a,uint32(f))
*_i32(a,uint32(b+4))=a5
D=1
h:if D==0{goto y
}
i:bh= *_i32(a,uint32(b)+4)
bi= *_i32(a,uint32(bh)+8)
bj=Fn9887(m,bi,l2,l3,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto e
}
d:m.G0=b+16
return
e:return
j:if n==0{goto z
}
F=5381
o=l1
A:an=int32(*_i8(a,uint32(o)))
G=an^F*33
H=o+1
if uint32(H)<uint32(l1+n){F=G
o=H
goto A
}
I=G
B:ao= *_i32(a,uint32(g))
ap= *_i32(a,uint32(g)+12)
aq=base.I32_rem_u_s(I,ap)
p=n
h=l1
J=ao+aq<<2
goto k
z:I=5381
goto B
C:s=q
goto f
a:O= *_i32(a,uint32(r)+8)
if O!=0{r=O
goto l
}
goto C
m:if L==0{goto a
}
av= *_i32(a,uint32(d)+4)
if av==h{goto n
}
goto a
o:if l3==0{goto D
}
P=5381
t=l2
E:aD=int32(*_i8(a,uint32(t)))
Q=aD^P*33
R=t+1
if uint32(R)<uint32(l2+l3){P=Q
t=R
goto E
}
S=Q
F:aE= *_i32(a,uint32(i))
aF= *_i32(a,uint32(i)+12)
aG=base.I32_rem_u_s(S,aF)
u=l3
j=l2
T=aE+aG<<2
goto p
D:S=5381
goto F
G:x=v
goto g
b:X= *_i32(a,uint32(w)+8)
if X!=0{w=X
goto q
}
goto G
r:if V==0{goto b
}
aL= *_i32(a,uint32(e)+4)
if aL==j{goto s
}
goto b
t:if y==0{goto H
}
Y=5381
z=l1
I:aS=int32(*_i8(a,uint32(z)))
Z=aS^Y*33
aa=z+1
if uint32(aa)<uint32(l1+y){Y=Z
z=aa
goto I
}
ab=Z
J:aT= *_i32(a,uint32(k))
aU= *_i32(a,uint32(k)+12)
aV=base.I32_rem_u_s(ab,aU)
A=y
l=l1
ac=aT+aV<<2
goto u
H:ab=5381
goto J
K:D=B
goto h
c:ag= *_i32(a,uint32(C)+8)
if ag!=0{C=ag
goto v
}
goto K
w:if ae==0{goto c
}
a0= *_i32(a,uint32(f)+4)
if a0==l{goto x
}
goto c
y:ah= *_i32(a,uint32(b)+8)
c=Fn38022(m,16)
a=m.M
a6=Fn37993(m,l1)
a=m.M
*_i32(a,uint32(c)+4)=ah
*_i32(a,uint32(c))=a6
a7=Fn9884(m,128,0)
a=m.M
*_i32(a,uint32(c)+8)=a7
ai= *_i32(a,uint32(ah)+4)
a8= *_i32(a,uint32(ai)+20)
a9= *_i32(a,uint32(ai)+8)
ba= *_i32(a,uint32(a9))
bb=Fn9934(m,(a8+1)*ba)
a=m.M
*_i32(a,uint32(c)+12)=bb
*_i32(a,uint32(b)+4)=c
bc= *_i32(a,uint32(b)+12)
bd= *_i32(a,uint32(bc)+16)
be=Fn37997(m,l1)
a=m.M
bf=Fn9887(m,bd,l1,be,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto e
}
goto i
goto i
}
func Fn10103(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,u,e,N,k,v,w,f,O,l,x,P,n,y,c,z int32
var g,Q,o,A,B,h,R,p,C,S,q,D,d,E,i,T int32
var r,F,G,j,U,s,H,V,t,I int32
var J,K,L int64
b=Fn38022(m,24)
a=m.M
J=0
*_i64(a,uint32(b)+4)=J
*_i32(a,uint32(b))=8450068
*_i64(a,uint32(b)+12)=J
*_i32(a,uint32(b)+20)=0
u=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8939413
N=Fn9952(m,8571982,6)
a=m.M
*_i32(a,uint32(e)+16)=u
*_i32(a,uint32(e)+12)=u
*_i32(a,uint32(e)+8)=N
k=b+8
for{v= *_i32(a,uint32(k))
if v!=0{k=v+12
continue
}
break
break
}
*_i32(a,uint32(k))=e
w=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=2
*_i32(a,uint32(f))=9021539
O=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(f)+16)=w
*_i32(a,uint32(f)+12)=w
*_i32(a,uint32(f)+8)=O
l=b+8
for{x= *_i32(a,uint32(l))
if x!=0{l=x+12
continue
}
break
break
}
*_i32(a,uint32(l))=f
P= *_i32(a,uint32(l0))
n=P+12
for{y= *_i32(a,uint32(n))
if y!=0{n=y+16
continue
}
break
break
}
*_i32(a,uint32(n))=b
c=Fn38022(m,24)
a=m.M
K=0
*_i64(a,uint32(c)+4)=K
*_i32(a,uint32(c))=8450068
*_i64(a,uint32(c)+12)=K
*_i32(a,uint32(c)+20)=0
z=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8939413
Q=Fn9952(m,8572040,12)
a=m.M
*_i32(a,uint32(g)+16)=z
*_i32(a,uint32(g)+12)=z
*_i32(a,uint32(g)+8)=Q
o=c+8
for{A= *_i32(a,uint32(o))
if A!=0{o=A+12
continue
}
break
break
}
*_i32(a,uint32(o))=g
B=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=2
*_i32(a,uint32(h))=9021539
R=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(h)+16)=B
*_i32(a,uint32(h)+12)=B
*_i32(a,uint32(h)+8)=R
p=c+8
for{C= *_i32(a,uint32(p))
if C!=0{p=C+12
continue
}
break
break
}
*_i32(a,uint32(p))=h
S= *_i32(a,uint32(l0))
q=S+12
for{D= *_i32(a,uint32(q))
if D!=0{q=D+16
continue
}
break
break
}
*_i32(a,uint32(q))=c
d=Fn38022(m,24)
a=m.M
L=0
*_i64(a,uint32(d)+4)=L
*_i32(a,uint32(d))=8450068
*_i64(a,uint32(d)+12)=L
*_i32(a,uint32(d)+20)=0
E=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=4
*_i32(a,uint32(i))=8939413
T=Fn9952(m,8539279,22)
a=m.M
*_i32(a,uint32(i)+16)=E
*_i32(a,uint32(i)+12)=E
*_i32(a,uint32(i)+8)=T
r=d+8
for{F= *_i32(a,uint32(r))
if F!=0{r=F+12
continue
}
break
break
}
*_i32(a,uint32(r))=i
G=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=2
*_i32(a,uint32(j))=9021539
U=Fn9952(m,9413394,1)
a=m.M
*_i32(a,uint32(j)+16)=G
*_i32(a,uint32(j)+12)=G
*_i32(a,uint32(j)+8)=U
s=d+8
for{H= *_i32(a,uint32(s))
if H!=0{s=H+12
continue
}
break
break
}
*_i32(a,uint32(s))=j
V= *_i32(a,uint32(l0))
t=V+12
for{I= *_i32(a,uint32(t))
if I!=0{t=I+16
continue
}
break
break
}
*_i32(a,uint32(t))=d
return
}
func Fn10166(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,j,K,d,L,w,N,k,O,P,x,f,g,Q int32
var b,y,z,A,B,h,C,D,l,E,R,n,o,p,c,F int32
var q,G,H,r,S,e,T,I,U,s,V,W,J,i int32
t=0
u=9510910
if l1==t{goto f
}
j=l1
g:K=Fn38005(m,j,u)
a=m.M
d=K+j
L=int32(*_u8(a,uint32(d)))
if L==0{goto h
}
N=Fn37992(m,d,u)
a=m.M
k=N+d
O=int32(*_u8(a,uint32(k)))
if O!=0{goto i
}
*(*int32)(unsafe.Add(a,_consts[75]))=0
x=d
j:f=x
a:if f!=0{goto k
}
l:return
f:v= *(*int32)(unsafe.Add(a,_consts[75]))
if v==0{x=t
goto j
}
j=v
goto g
h:w=0
*(*int32)(unsafe.Add(a,_consts[75]))=w
f=w
goto a
i: *(*int32)(unsafe.Add(a,_consts[75]))=k+1
P=0
*_u8(a,uint32(k))=uint8(P)
f=d
goto a
k:g=f
m:Q=Fn37997(m,g)
a=m.M
b=g
b:y=b+1
z=int32(*_u8(a,uint32(b)))
if z==9{b=y
goto b
}
if z==32{b=y
goto b
}
A=g+Q
B=A-1
if uint32(B)<=uint32(b){l=A
goto c
}
h=B
n:C=int32(*_u8(a,uint32(h)))
if base.B2i32(C!=32)&base.B2i32(C!=9)==0{goto o
}
l=h+1
c:E=0
*_u8(a,uint32(l))=uint8(E)
R=Fn37997(m,b)
a=m.M
n=R+1
o=Fn38022(m,n)
a=m.M
if o==E{goto d
}
if n==0{goto d
}
base.MemoryCopy(m,o,b,n)
d:p= *_i32(a,uint32(l0)+4)
c=Fn38022(m,12)
a=m.M
*_i32(a,uint32(c))=o
F= *_i32(a,uint32(l0)+12)
if F==0{goto p
}
*_i32(a,uint32(c)+4)=p
q= *_i32(a,uint32(p)+8)
*_i32(a,uint32(c)+8)=q
if q!=0{goto q
}
G=l0
r: *_i32(a,uint32(G)+4)=c
*_i32(a,uint32(p)+8)=c
s: *_i32(a,uint32(l0)+12)=F+1
H=9510910
r= *(*int32)(unsafe.Add(a,_consts[75]))
if r==0{J=0
goto t
}
S=Fn38005(m,r,H)
a=m.M
e=S+r
T=int32(*_u8(a,uint32(e)))
if T==0{goto u
}
U=Fn37992(m,e,H)
a=m.M
s=U+e
V=int32(*_u8(a,uint32(s)))
if V!=0{goto v
}
*(*int32)(unsafe.Add(a,_consts[75]))=0
J=e
t:i=J
e:if i!=0{g=i
goto m
}
goto l
o:D=h-1
if uint32(b)<uint32(D){h=D
goto n
}
l=b+1
goto c
p: *_i64(a,uint32(c)+4)=0
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+4)=c
goto s
q:G=q
goto r
u:I=0
*(*int32)(unsafe.Add(a,_consts[75]))=I
i=I
goto e
v: *(*int32)(unsafe.Add(a,_consts[75]))=s+1
W=0
*_u8(a,uint32(s))=uint8(W)
i=e
goto e
}
func Fn10289(m*base.Module)int32{a:=m.M
var f,g,h,i,j,k,b,l,n,o,p,c,q,r,s,t int32
var u,v,w,d,x,y,e,z int32
_,_,_=j,l,o
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *(*int32)(unsafe.Add(a,_consts[76]))
if i!= -1{goto b
}
c:o=28085104
p= *(*int32)(unsafe.Add(a,_consts[79]))
c=48
q=Fn13251(m,p+c,8762152,4)
a=m.M
r= *_i32(a,uint32(q))
s= *_i32(a,uint32(r)+36)
*(*int32)(unsafe.Add(a,_consts[80]))=s
t= *(*int32)(unsafe.Add(a,_consts[79]))
u=Fn13251(m,t+c,8792038,3)
a=m.M
v= *_i32(a,uint32(u))
w= *_i32(a,uint32(v)+36)
*(*int32)(unsafe.Add(a,_consts[81]))=w
d= *(*int32)(unsafe.Add(a,_consts[82]))
if d!=0{goto d
}
e=0
e:z=m.G0
m.G0=z+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:j=28085256
k= *(*int32)(unsafe.Add(a,_consts[77]))
b=1
*(*int32)(unsafe.Add(a,_consts[77]))=k+b
l=28085348
n= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=n+b
goto c
d:x=m.T0[d].(func(*base.Module)int32)(m)
a=m.M
y=m.ExcPending
if y==0{e=x
goto e
}
return 0
}
func Fn10348(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,d,q,r,s,t,e,f,u,c,g,h int32
var i,j,v,w,k int32
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if o==8{goto c
}
d=0
d:q=Fn11539(m,n,d,8603560,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(s))
e= *_i32(a,uint32(t-8))
if e==0{goto e
}
c= *_i32(a,uint32(b)+28)
if c==0{goto f
}
g=Fn37997(m,c)
a=m.M
h=0
if h<g{goto g
}
i=h
h:j=i
i:v=Fn16100(m,e,c,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto j
}
k=3
k: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+32
return
c:d=l0+16
goto d
a:return
e:f=0
Fn13876(m,f,8520852,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:j=0
goto i
g:i=g
goto h
j:k=2
goto k
}
func Fn10599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,j,k,b,d,l,n,o,e,p,q,r,c,s,t,u int32
var f,g,h,v,w int32
var x,y int64
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
b=k-16
m.G0=b
d= *_i32(a,uint32(l0)+136)
l= *_i32(a,uint32(d)+556)
n= *_i32(a,uint32(l))
m.T0[n].(func(*base.Module,int32))(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(l0)+88)
p= *_i32(a,uint32(e)+24)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l3!=0{goto c
}
c=9844351
d:s=Fn37997(m,c)
a=m.M
x= *_i64(a,uint32(l0)+80)
t= *_i32(a,uint32(l0)+724)
u= *_i32(a,uint32(t)+20)
y= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+8)=y
if l1!=0{goto e
}
f=9844351
f:if l2!=0{goto g
}
g=9844351
h:if l2!=0{goto i
}
h=0
j:v=Fn10541(m,l0,f,g,h,c,s,b+8,u,0,x,l4,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.G0=b+16
return v
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=l3
goto d
e:f=l1
goto f
g:g=l2
goto h
i:h=l5
goto j
}
func Fn10753(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,b,k,d,e,f,l,n,o,g,p,q,r,c int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
switch l1{case 0:goto e
case 1:goto f
default:}
g= *_i32(a,uint32(b)+88)
p= *_i32(a,uint32(g)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,g,2054,9431854,9035444)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
b:c=1
a:s=m.G0
m.G0=s+32
return c
d:base.Wasm_trap_unreachable()
for{}
f:e= *_i32(a,uint32(l2))
if uint32(e)<=1{goto g
}
f= *_i32(a,uint32(b)+88)
l= *_i32(a,uint32(f)+556)
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,f,2054,9431854,9035444)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
c=1
goto a
e:k=int32(*_u8(a,uint32(l2)))
d=0
*_u8(a,uint32(b)+652)=uint8(base.B2i32(k!=d))
c=d
goto a
g: *_i64(a,uint32(b)+16)=base.I64_extend_i32_u(e)
c=0
goto a
c:return 0
}
func Fn10800(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,b,k,d,l,c,n,o,p,q,r,s int32
var t,u,v,w,e,x int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
i= *(*int32)(unsafe.Add(a,_consts[84]))
j= *(*int32)(unsafe.Add(a,_consts[85]))
b=Fn10547(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
d=i<<2+140
l= *_i32(a,uint32(b)+8)
c=m.T0[l].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto d
}
e:o= *_i32(a,uint32(b)+8)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,b,l0<<4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+32)=b
r=0
*_u8(a,uint32(c)+16)=uint8(r)
*_i32(a,uint32(c)+12)=p
*_i32(a,uint32(c)+8)=l0
s= *(*int32)(unsafe.Add(a,_consts[86]))
t=m.T0[s].(func(*base.Module)int32)(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.MemoryCopy(m,c+36,t,int32(104))
v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v))
*_i32(a,uint32(b)+4)=w
e=c
f:x=m.G0
m.G0=x+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:e=0
goto f
d:base.MemoryFill(m,c,int32(0),d)
goto e
}
func Fn10911(m*base.Module,l0 int32)int32{a:=m.M
var f,i,b,e,c,j,d,k,g,l,n,o,p,h int32
_=o
f=0
i=m.G0
b=i-16
m.G0=b
e= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+12)=e
c=Fn11241(m,e+20,9137603,65673,b+12,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto b
}
*_i64(a,uint32(l0)+28)=0
d=0
*_i32(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+20)=e
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=k
*_i32(a,uint32(l0)+12)=8447
*_i32(a,uint32(l0)+8)=8448
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+16)=8449
*_i32(a,uint32(l0)+4)=d
g=2
*_u8(a,uint32(l0)+28)=uint8(g)
l=int32(*_u16(a,uint32(c)+80))
n=l|16
*_u16(a,uint32(c)+80)=uint16(n)
o=Fn11214(m,c,g,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=f
c:m.G0=b+16
return h
a:return 0
b:h= -1
goto c
}
func Fn10925(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,i,b,d,j,k,v,w,f,l,x,y,g,n,z,A int32
var o,p,B,C,q,D,r,c,s,h,E,F,G,e,H,I int32
var J,K,L,N,O,P,Q,R int32
var t int64
_,_,_,_,_=H,J,L,O,Q
if l1==1{goto e
}
f:i=20
g:b= *_i32(a,uint32(i+l0))
d=1
if b==0{c=d
goto a
}
j= *_i32(a,uint32(b)+16)
if j==2{goto h
}
f=j
i:if f==3{goto j
}
g=f
k:if g==4{goto l
}
o=g
m:if o!=6{goto c
}
p=6
B=Fn13678(m,b+20,p,8636954,p)
a=m.M
if B==0{goto n
}
C= *_i32(a,uint32(b)+16)
if C!=6{goto c
}
q=6
D=Fn13678(m,b+20,q,8453718,q)
a=m.M
if D==0{c=d
goto a
}
c:t=Fn37969(m,b+20)
a=m.M
if 2<uint64(t&255){goto o
}
r=base.I32_wrap_i64(t)
p:c=r
a:s=1
h= *(*int32)(unsafe.Add(a,_consts[87]))
E=Fn37990(m,h,8816925)
a=m.M
if E==0{e=s
goto d
}
F=Fn37990(m,h,8817765)
a=m.M
if F==0{e=s
goto d
}
G=Fn37990(m,h,8861825)
a=m.M
e=base.B2i32(G==0)
d:switch c&255-1{case 0:goto q
case 1:goto r
default:}
Q=Fn10962(m,8867569,3)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
return
e:u=int32(*_u8(a,uint32(l0)+38))
if u!=0{i=24
goto g
}
goto f
h:k=2
v=Fn13678(m,b+20,k,8746113,k)
a=m.M
if v==0{c=d
goto a
}
w= *_i32(a,uint32(b)+16)
f=w
goto i
j:l=3
x=Fn13678(m,b+20,l,8578816,l)
a=m.M
if x==0{c=d
goto a
}
y= *_i32(a,uint32(b)+16)
g=y
goto k
l:n=4
z=Fn13678(m,b+20,n,8879606,n)
a=m.M
if z==0{c=d
goto a
}
A= *_i32(a,uint32(b)+16)
o=A
goto m
n:c=2
goto a
o:r=1
goto p
q:if e!=0{goto s
}
O=Fn10962(m,8768012,2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return
r:if e!=0{goto t
}
J=Fn10962(m,8768012,2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
return
t:H=Fn10962(m,9224920,6)
a=m.M
I=m.ExcPending
if I==0{return
}
b:return
s:L=Fn10962(m,9181679,6)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
return
}
func Fn11034(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,c,b,d,i,f,j,k,l,n,e,o,g,p int32
h=m.G0
c=h-16
m.G0=c
b=Fn37997(m,l1)
a=m.M
if 2<=uint32(b){goto c
}
if b==0{goto d
}
l=int32(*_u8(a,uint32(l1)))
n= *_i32(a,uint32(l<<2)+uint32(_consts[64]))
e=n
a: *_i32(a,uint32(c))=e
o= *_i32(a,uint32(e)+4)
if o&64!=0{goto e
}
g=262
f: *_i32(a,uint32(c)+8)=g
Fn11035(m,l0,c,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
m.G0=c+16
return
c:d=Fn11465(m,b,1,24)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if b!=0{goto g
}
h:j=0
*_u8(a,uint32(b+f))=uint8(j)
e=d
goto a
b:return
g:base.MemoryCopy(m,f,l1,b)
goto h
d:k= *(*int32)(unsafe.Add(a,_consts[2]))
e=k
goto a
e:g=6
goto f
}
func Fn11050(m*base.Module,l0 int32){a:=m.M
var s,b,t,f,g,n,i,u,j,o,k,l,v,p,w,q int32
var c,h,x,y,d,e,z,r,A,B,C int32
_,_=x,B
s=m.G0
b=s-16
m.G0=b
t=Fn13251(m,l0,9166596,10)
a=m.M
if t==0{goto b
}
f=9166596
g=0
Fn37763(m)
a=m.M
n=Fn37989(m,f,61)
a=m.M
if f==n{goto d
}
i=n-f
u=int32(*_u8(a,uint32(i)+uint32(_consts[88])))
if u!=0{c=g
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[89]))
if j==0{c=g
goto a
}
o= *_i32(a,uint32(j))
if o==0{c=g
goto a
}
k=o
l=j+4
e:v=Fn38000(m,f,k,i)
a=m.M
if v==0{goto f
}
g:q= *_i32(a,uint32(l))
if q!=0{k=q
l=l+4
goto e
}
c=g
a:h=c
h:if h==0{goto i
}
d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
r=e+20
if d!=0{goto j
}
k:A=0
*_u8(a,uint32(d+r))=uint8(A)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=e
B=Fn13293(m,l0,9166596,10,b)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
b:m.G0=b+16
return
d:h=0
goto h
l:c=p+1
goto a
f:p=k+i
w=int32(*_u8(a,uint32(p)))
if w==61{goto l
}
goto g
i:x=Fn13311(m,l0,9166596,10)
a=m.M
y=m.ExcPending
if y==0{goto b
}
c:return
j:base.MemoryCopy(m,r,h,d)
goto k
}
func Fn11214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,l,n,o,f,g,p,h,i,j,c,d,b,e,q int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0))
f= *_i32(a,uint32(o)+32)
if f!=0{goto d
}
e:switch l1-2{case 0:goto f
default:b= -2
case 3:goto g
}
a:e=b
b:q=m.G0
m.G0=q+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
if g!= -2{b=g
goto a
}
goto e
h:return 0
f:c= *_i32(a,uint32(l0)+100)
if l2==0{goto i
}
d=0
if c&2==d{b=d
goto a
}
*_i32(a,uint32(l0)+100)=c& -3
b=d
goto a
g:h= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=l2
i=2147483647
if uint32(i)<=uint32(h){goto j
}
j=h
k:e=j
goto b
j:j=i
goto k
i: *_i32(a,uint32(l0)+100)=c|2
e=0
goto b
}
func Fn11263(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,d,b,h,e,i,j,k,l,n,o,f,p,q,r int32
var s int32
var t int64
_=k
g=m.G0
c=g-16
m.G0=c
d= *_i32(a,uint32(l0)+4)
b=Fn11438(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=12
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=0
*_u8(a,uint32(b)+32)=uint8(e)
t= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(b)+20)=t
i= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(b)+28)=i
j= *_i32(a,uint32(d)+8)
k=Fn12025(m,j,b,c,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(b))
f=o-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn13803(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn13803(m,d+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=0
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s==0{m.G0=c+16
return 0
}
a:return 0
}
func Fn11271(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,d,b,h,e,i,j,k,l,n,o,f,p,q,r int32
var s int32
var t int64
_=k
g=m.G0
c=g-16
m.G0=c
d= *_i32(a,uint32(l0)+4)
b=Fn11438(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=12
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=0
*_u8(a,uint32(b)+32)=uint8(e)
t= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(b)+20)=t
i= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+28)=i
j= *_i32(a,uint32(d)+8)
k=Fn12025(m,j,b,c,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(b))
f=o-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn13803(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn13803(m,d+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=0
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s==0{m.G0=c+16
return 0
}
a:return 0
}
func Fn11314(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,h,H,I,e,b,n,J,K,o,i,L,N,O,P,p int32
var q,Q,R,r,f,S,T,U,c,s,V,W,t,j,X,Y int32
var Z,aa,u,v,ab,ac,w,ad,k,x,g,ae,af,ag,d,y int32
var ah,ai,z,l,aj,ak,al,am,A,B,an,ao,C,D,E,F int32
G= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(l0))
H= *_i32(a,uint32(h)+68)
I=base.I32_div_s(l1-H,int32(7))
e= *_i32(a,uint32(G+I))
b= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l2)+8)
if 0<=n{J= *_i32(a,uint32(b)+36)
K=base.I32_div_s(l2-J,int32(36))
Fn11401(m,b,K,n)
a=m.M
o= -1
*_i32(a,uint32(l2)+32)=o
*_i32(a,uint32(l2)+8)=o
}else{}
i= *_i32(a,uint32(l2))
if 0<=i{L= *_i32(a,uint32(l2)+4)
if L!=i{N= *_i32(a,uint32(b)+36)
O=base.I32_div_s(l2-N,int32(36))
Fn11401(m,b,O,i)
a=m.M
}else{P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+28)=P
}
p= -1
*_i32(a,uint32(l2)+24)=p
*_i32(a,uint32(l2))=p
}else{}
q= *_i32(a,uint32(l2)+4)
if 0<=q{Q= *_i32(a,uint32(b)+36)
R=base.I32_div_s(l2-Q,int32(36))
Fn11401(m,b,R,q)
a=m.M
r= -1
*_i32(a,uint32(l2)+28)=r
*_i32(a,uint32(l2)+4)=r
}else{}
*_i32(a,uint32(l1)+4)= -1
*_i32(a,uint32(l1)+24)=0
*_i64(a,uint32(l1)+8)= -1
f= *_i32(a,uint32(e)+4)
S= *_i32(a,uint32(b)+36)
T= *_i32(a,uint32(h)+68)
U=base.I32_div_s(f-T,int32(28))
c=S+U*36
s= *_i32(a,uint32(c)+8)
if 0<=s{V= *_i32(a,uint32(b)+36)
W=base.I32_div_s(c-V,int32(36))
Fn11401(m,b,W,s)
a=m.M
t= -1
*_i32(a,uint32(c)+32)=t
*_i32(a,uint32(c)+8)=t
}else{}
j= *_i32(a,uint32(c))
if 0<=j{X= *_i32(a,uint32(c)+4)
if X!=j{Y= *_i32(a,uint32(b)+36)
Z=base.I32_div_s(c-Y,int32(36))
Fn11401(m,b,Z,j)
a=m.M
}else{aa= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+28)=aa
}
u= -1
*_i32(a,uint32(c)+24)=u
*_i32(a,uint32(c))=u
}else{}
v= *_i32(a,uint32(c)+4)
if 0<=v{ab= *_i32(a,uint32(b)+36)
ac=base.I32_div_s(c-ab,int32(36))
Fn11401(m,b,ac,v)
a=m.M
w= -1
*_i32(a,uint32(c)+28)=w
*_i32(a,uint32(c)+4)=w
}else{}
*_i32(a,uint32(f)+4)= -1
*_i32(a,uint32(f)+24)=0
*_i64(a,uint32(f)+8)= -1
ad= *_i32(a,uint32(e)+32)
if ad!=0{k=e+36
x=0
for{g= *_i32(a,uint32(k))
ae= *_i32(a,uint32(b)+36)
af= *_i32(a,uint32(h)+68)
ag=base.I32_div_s(g-af,int32(28))
d=ae+ag*36
y= *_i32(a,uint32(d)+8)
if 0<=y{ah= *_i32(a,uint32(b)+36)
ai=base.I32_div_s(d-ah,int32(36))
Fn11401(m,b,ai,y)
a=m.M
z= -1
*_i32(a,uint32(d)+32)=z
*_i32(a,uint32(d)+8)=z
}else{}
l= *_i32(a,uint32(d))
if 0<=l{aj= *_i32(a,uint32(d)+4)
if aj!=l{ak= *_i32(a,uint32(b)+36)
al=base.I32_div_s(d-ak,int32(36))
Fn11401(m,b,al,l)
a=m.M
}else{am= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+28)=am
}
A= -1
*_i32(a,uint32(d)+24)=A
*_i32(a,uint32(d))=A
}else{}
B= *_i32(a,uint32(d)+4)
if 0<=B{an= *_i32(a,uint32(b)+36)
ao=base.I32_div_s(d-an,int32(36))
Fn11401(m,b,ao,B)
a=m.M
C= -1
*_i32(a,uint32(d)+28)=C
*_i32(a,uint32(d)+4)=C
}else{}
*_i32(a,uint32(g)+4)= -1
*_i32(a,uint32(g)+24)=0
*_i64(a,uint32(g)+8)= -1
D=x+1
E= *_i32(a,uint32(e)+32)
if uint32(D)<uint32(E){k=k+4
x=D
continue
}
break
break
}
F=E+2
}else{F=2
}
*_i32(a,uint32(e)+12)=0
return F
}
func Fn11334(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,f,E,l,g,n,o,b,p,q,F,G,H,h int32
var I,r,i,s,t,c,u,J,K,v,j,w,d,L,x,k int32
var y,e,N int32
var z,A int64
B=m.G0
C=m.G4
if B-C<65536{goto c
}
D=m.G0
m.G0=D-32
if l0==l1{e=1
goto a
}
f=0
E= *(*int32)(unsafe.Add(a,_consts[94]))
l= *_i32(a,uint32(l1+E<<2+132))
g= *_i32(a,uint32(l))
n=l2+int32(uint32(g)>>3)&536870904
z= *_i64(a,uint32(n))
if base.I32_wrap_i64(int64(uint64(z)>>(uint(base.I64_extend_i32_u(g))%64)))&1!=0{e=f
goto a
}
*_i64(a,uint32(n))=int64(1)<<(uint(base.I64_extend_i32_u(g&63))%64)|z
o= *_i32(a,uint32(l)+56)
if o==0{e=f
goto a
}
b=o
p=f
d:q= *_i32(a,uint32(b))
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
m.G0=H-32
if l0==q{d=1
goto b
}
h=0
I= *(*int32)(unsafe.Add(a,_consts[94]))
r= *_i32(a,uint32(q+I<<2+132))
i= *_i32(a,uint32(r))
s=l2+int32(uint32(i)>>3)&536870904
A= *_i64(a,uint32(s))
if base.I32_wrap_i64(int64(uint64(A)>>(uint(base.I64_extend_i32_u(i))%64)))&1!=0{d=h
goto b
}
*_i64(a,uint32(s))=int64(1)<<(uint(base.I64_extend_i32_u(i&63))%64)|A
t= *_i32(a,uint32(r)+56)
if t==0{d=h
goto b
}
c=t
u=h
f:J= *_i32(a,uint32(c))
K=Fn11334(m,l0,J,l2)
a=m.M
if K!=0{goto g
}
j=u
h:w= *_i32(a,uint32(c)+16)
if w!=0{c=w
u=j
goto f
}
d=j
b:L=m.G0
m.G0=L+32
if d!=0{goto i
}
k=p
j:y= *_i32(a,uint32(b)+16)
if y!=0{b=y
p=k
goto d
}
e=k
a:N=m.G0
m.G0=N+32
return e
c:base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
g:v=1
*_u8(a,uint32(c)+24)=uint8(v)
j=v
goto h
i:x=1
*_u8(a,uint32(b)+24)=uint8(x)
k=x
goto j
}
func Fn11380(m*base.Module,l0 int32){a:=m.M
var d,k,e,b,l,c,f,g,n,h,o,i,p,q,r,j int32
d= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(d)+20))
if k==92{goto c
}
d:return
c:e= *_i32(a,uint32(d)+16)
b=Fn11462(m,(e+27)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=e-1
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=b+20
if c!=0{goto e
}
f:g=0
*_u8(a,uint32(c+f))=uint8(g)
n=int32(*_u8(a,uint32(l0)+9))
if n==g{goto b
}
h= *_i32(a,uint32(l0))
o= *_i32(a,uint32(h))
i=o-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
p= *_i32(a,uint32(l0))
Fn13802(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b: *_i32(a,uint32(l0))=b
r= *_i32(a,uint32(b)+4)
if r&64!=0{goto g
}
j=262
h: *_i32(a,uint32(l0)+8)=j
goto d
a:return
e:base.MemoryCopy(m,f,d+21,c)
goto f
g:j=6
goto h
}
func Fn11500(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var b,w,x,c,d,y,z,e int32
var A int64
f=int32(*_u8(a,uint32(l0)+8))
switch f-1{case 0:goto a
case 1,2:goto b
case 3:goto c
case 4:goto d
case 5:goto e
case 6:goto f
case 7:goto g
case 8:goto h
default:e=0
}
i:return e
h:v= *_i32(a,uint32(l0))
A=int64(*_i32(a,uint32(v)+16))
b=Fn13327(m,28094152,A)
a=m.M
if b==0{goto j
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+8)
c=x
k:d= *(*int32)(unsafe.Add(a,_consts[5]))
if c!=0{goto l
}
z= *_i32(a,uint32(d)+192)
e=z
goto i
g:t= *(*int32)(unsafe.Add(a,_consts[5]))
u= *_i32(a,uint32(t)+16)
return u
f:r= *(*int32)(unsafe.Add(a,_consts[5]))
s= *_i32(a,uint32(r)+184)
return s
e:p= *(*int32)(unsafe.Add(a,_consts[5]))
q= *_i32(a,uint32(p)+120)
return q
d:n= *(*int32)(unsafe.Add(a,_consts[5]))
o= *_i32(a,uint32(n)+180)
return o
c:k= *(*int32)(unsafe.Add(a,_consts[5]))
l= *_i32(a,uint32(k)+176)
return l
b:i= *(*int32)(unsafe.Add(a,_consts[5]))
j= *_i32(a,uint32(i)+172)
return j
a:g= *(*int32)(unsafe.Add(a,_consts[5]))
h= *_i32(a,uint32(g)+168)
return h
j:c=0
goto k
l:y= *_i32(a,uint32(d)+188)
return y
}
func Fn11508(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,c,k,d,l,n,o,p,e,f,q,g,h,r,s,t int32
var i,b,u,v int32
j=m.G0
c=j-32
m.G0=c
k= *(*int32)(unsafe.Add(a,_consts[7]))
if k!=0{goto b
}
d=int32(*_u8(a,uint32(l2)+8))
if l1&-2==16{goto e
}
if 3<uint32(l1-30){goto c
}
if d!=6{goto c
}
n= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+20)=n+20
o= *_i32(a,uint32(l1<<2)+uint32(_consts[95]))
*_i32(a,uint32(c)+16)=o
Fn11510(m,l0,8759882,c+16)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
b:m.G0=c+32
return
c:e=int32(*_u8(a,uint32(l2)+8))
if e==10{goto f
}
g=l2
h=e
g:switch h&255-2{case 0:goto h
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
default:i=8793884
}
w:b=i
a: *_i32(a,uint32(c)+4)=b
u= *_i32(a,uint32(l1<<2)+uint32(_consts[95]))
*_i32(a,uint32(c))=u
Fn11510(m,l0,8754542,c)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
goto b
e:if d!=6{goto c
}
Fn11511(m,l0,8582139,0)
a=m.M
l=m.ExcPending
if l==0{goto b
}
d:return
u:i=8787396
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
n:r= *_i32(a,uint32(g))
s= *_i32(a,uint32(r)+16)
t= *_i32(a,uint32(s)+4)
b=t+20
goto a
f:f= *_i32(a,uint32(l2))
q=int32(*_u8(a,uint32(f)+16))
g=f+8
h=q
goto g
}
func Fn11649(m*base.Module,l0 int32)int32{a:=m.M
var l,n,d,g,e,h,i,f,b,o,c,j,k int32
l= *(*int32)(unsafe.Add(a,_consts[96]))
n= *_i32(a,uint32(l0)+4)
d= *(*int32)(unsafe.Add(a,_consts[97]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 24<=uint32(g-e){goto a
}
h=40
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:b=Fn11462(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[97]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+40
c=b+16
e: *_i32(a,uint32(c)+20)=l
*_i32(a,uint32(c)+8)=l0
j=64
*_i32(a,uint32(c))=j
if n&j!=0{goto f
}
k=262
g: *_i32(a,uint32(c)+16)=k
return c
a: *_i32(a,uint32(d))=e+24
c=e
goto e
b:f=h
goto c
d:return 0
f:k=6
goto g
}
func Fn11750(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,f,o,g,h,p,i,j,k,l,q,c,d,r,s int32
var t,u,v,e,w,x int32
b=1
n= *_i32(a,uint32(l0)+28)
if n!=b{goto c
}
h=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==8{goto d
}
i=18
j=h
k=9
l=1
e:Fn11503(m,k,l,0,i,j)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
d:c= *_i32(a,uint32(h))
d=Fn13541(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto f
}
s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+24)
if t!=0{e=b
goto b
}
u= *_i32(a,uint32(c)+20)
if u!=23768808{e=b
goto b
}
v=int32(*_u8(a,uint32(d)+4))
e=int32(uint32(v&32)>>5)
b:w=Fn13345(m,d,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
return
c:f=1
Fn11502(m,f,f)
a=m.M
o=m.ExcPending
if o==0{g=0
i=g
j=0
k=b
l=g
goto e
}
a:return
f: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
}
func Fn11806(m*base.Module,l0 int32){a:=m.M
var h,i,d,j,k,l,c,e,n,f,o,b,p,g,q,r int32
var s int32
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)+48))
switch i-1{case 0:goto d
case 1:goto e
default:}
b:b= *_i32(a,uint32(l0)+204)
if b==0{goto c
}
p= *_i32(a,uint32(b))
g=p-1
*_i32(a,uint32(b))=g
if g==0{goto f
}
r= *_i32(a,uint32(b)+4)
if r&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:return
a:return
d:c= *_i32(a,uint32(l0)+56)
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto b
}
n= *_i32(a,uint32(c))
f=n-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
if e&128!=0{goto g
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:d=l0+48
j=int32(*_u8(a,uint32(l0)+54))
if j&128==0{goto h
}
i:Fn13619(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
h:Fn13624(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto i
g:Fn38023(m,c)
a=m.M
goto b
f:Fn13596(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
}
func Fn11986(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,f,w,x,j,c,b,y,k,z,g,h,l,n,o,d int32
var p,e,q,r,A,B,s,t,C,D,i,E,F,G,H,u int32
var I,J,K int32
v=m.G0
f=v-16
m.G0=f
w= *_i32(a,uint32(l0)+28)
if w!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j)+16)
b= *(*int32)(unsafe.Add(a,_consts[98]))
if c!=b{goto e
}
s=j
t=b
f:C= *(*int32)(unsafe.Add(a,_consts[5]))
D= *_i32(a,uint32(C)+124)
i=Fn11639(m,t,s,D,1,f)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[7]))
if F!=0{goto c
}
G=int32(*_u8(a,uint32(i)+8))
if G==10{goto g
}
u=i
h:I= *_i32(a,uint32(u))
J=Fn11985(m,I,1)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=J
c:m.G0=f+16
return
d:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto c
}
b:return
e:y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto i
}
o=c
j:d= *_i32(a,uint32(o)+8)
p=base.B2i32(d==b)
if d==b{e=p
goto a
}
if d!=0{o=d
goto j
}
e=p
a:q=e
k:if q&1!=0{goto l
}
r=28091152
m:A= *_i32(a,uint32(r))
B= *_i32(a,uint32(l0)+16)
s=B
t=A
goto f
i:k= *_i32(a,uint32(c)+312)
if k==0{goto n
}
z= *_i32(a,uint32(c)+328)
g=z
h=k-1
o:l= *_i32(a,uint32(g))
n=base.B2i32(l==b)
if l==b{e=n
goto a
}
if h!=0{g=g+4
h=h-1
goto o
}
e=n
goto a
n:q=0
goto k
l:r=28091028
goto m
g:H= *_i32(a,uint32(i))
u=H+8
goto h
}
func Fn12063(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,g,h,i,j,k,l,c,n,d,o,e,p int32
f=m.G0
a=f-48
m.G0=a
g= *(*int32)(unsafe.Add(b,uint32(l0)+28))
Fn12048(m,l0,g-20,l1,a+44,a+40,a+36,a+32,a+28)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(a)+4))=k
l= *(*int32)(unsafe.Add(b,uint32(a)+44))
*(*int32)(unsafe.Add(b,uint32(a)+8))=l
c= *(*int32)(unsafe.Add(b,uint32(a)+32))
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
Fn13878(m,9054937,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(c)+4))
if d&64!=0{goto b
}
o= *(*int32)(unsafe.Add(b,uint32(c)))
e=o-1
*(*int32)(unsafe.Add(b,uint32(c)))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,c)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=a+48
return
a:return
c:Fn38023(m,c)
b=m.M
goto b
}
func Fn12506(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,j,d,k,l,b,n,e,o,p,q,r,s,t int32
var u,f,v,g,w,x,y int32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+16)
c=Fn13257(m,int32(uint32(i)>>2))
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=l0+h
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=c
k=int32(*_u8(a,uint32(l1)+16))
if k&2!=0{goto c
}
d: *_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
n=int32(*_u8(a,uint32(b)+9))
if n!=0{goto e
}
f:p= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(l0+p))
r=Fn13301(m,q,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
Fn12079(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+9))
if u==0{goto b
}
f= *_i32(a,uint32(b))
v= *_i32(a,uint32(f))
g=v-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
w= *_i32(a,uint32(b))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
a:return 0
c:Fn13265(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:e= *_i32(a,uint32(b))
o= *_i32(a,uint32(e))
*_i32(a,uint32(e))=o+1
goto f
}
func Fn12795(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,l,b,g,h,c,i,n,j,o,p,q,r,d,e,s int32
var k,t int32
f= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+12)
b=f+l
g= *_i32(a,uint32(l1)+8)
h=g-1
c= *_i32(a,uint32(f)+12)
i= *_i32(a,uint32(c)+20)
if uint32(i)<=uint32(h){goto b
}
j=h
c:o= *_i32(a,uint32(c)+28)
p=int32(*_u8(a,uint32(o+j*20)+11))
if p&2==0{goto a
}
q=Fn12794(m,l0,l1,g,b)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
return q
a:d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(d))
s= *_i32(a,uint32(d)+4)
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if k&65280!=0{goto e
}
f:return l1+28
b:n=int32(*_u8(a,uint32(c)+5))
if n&64==0{goto a
}
j=i
goto c
d:return 0
e:t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
goto f
}
func Fn12917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,b,l,e,n,f,o,p,q,r,c,s,g int32
var t,h,u,v,w,x,y int32
d=0
*_i32(a,uint32(l0))=l1
Fn13876(m,d,8642585,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(l1)+26))
if j&6==0{goto b
}
k= *_i32(a,uint32(l1)+8)
b=l0+k
l=int32(*_u8(a,uint32(b)+9))
if l==0{goto b
}
e= *_i32(a,uint32(b))
n= *_i32(a,uint32(e))
f=n-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
o= *_i32(a,uint32(b))
Fn13802(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q=int32(*_u8(a,uint32(l1)+25))
if q&6==0{goto c
}
r= *_i32(a,uint32(l1)+4)
c=l0+r
s=int32(*_u8(a,uint32(c)+9))
if s==0{goto c
}
g= *_i32(a,uint32(c))
t= *_i32(a,uint32(g))
h=t-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
u= *_i32(a,uint32(c))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w=int32(*_u8(a,uint32(l1)+27))
if w&6!=0{goto d
}
e:y= *_i32(a,uint32(l0))
return y
a:return 0
d:x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+x)+8)=0
goto e
}
func Fn13000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,b,o,p,c,q,i,r,d,e,s,j,t,u,v int32
var f,k,w,g,h int32
l=int32(*_u8(a,uint32(l0)+24))
if l==8{goto c
}
i= *_i32(a,uint32(l0)+16)
if i!=0{goto d
}
*_i32(a,uint32(l0))=l1
j=0
Fn13876(m,j,8548954,j)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+u)+8)=0
v= *_i32(a,uint32(l0))
return v
a: *_i32(a,uint32(g)+8)=h
return l1+28
b:w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
g=k
h=262
goto a
c:n= *_i32(a,uint32(l1)+12)
b=l0+n
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o)+16)
c= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=c
q=int32(*_u8(a,uint32(c)+4))
if q&64==0{f=c
k=b
goto b
}
g=b
h=6
goto a
d:r= *_i32(a,uint32(l1)+12)
d=l0+r
e= *_i32(a,uint32(i)+4)
*_i32(a,uint32(d))=e
s=int32(*_u8(a,uint32(e)+4))
if s&64==0{f=e
k=d
goto b
}
g=d
h=6
goto a
e:return 0
}
func Fn13002(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,e,o,p,q,r,s,t,u,v,w,x,y,z,A,B int32
var C,D,E,f,F,G,g,b,H,h,c,I,J,K,i,j int32
var L,d,N,k,O,l,P,Q,R int32
var S int64
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+4)
e=l0+n
o=int32(*_u8(a,uint32(e)+8))
switch o-1{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:g=0
}
l:b=g
a:H= *_i32(a,uint32(l1)+12)
h=l0+H
if b!=0{goto m
}
c=Fn11438(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
J=0
*_u8(a,uint32(c)+32)=uint8(J)
S= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(c)+20)=S
K= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(c)+28)=K
i=c
j=262
n: *_i32(a,uint32(h)+8)=j
*_i32(a,uint32(h))=i
L= *_i32(a,uint32(l1)+4)
d=l0+L
N=int32(*_u8(a,uint32(d)+9))
if N==0{goto c
}
k= *_i32(a,uint32(d))
O= *_i32(a,uint32(k))
l=O-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
P= *_i32(a,uint32(d))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
c:R= *_i32(a,uint32(l0))
return R+28
k:D= *_i32(a,uint32(e))
E=Fn13513(m,D)
a=m.M
f= *(*int32)(unsafe.Add(a,_consts[5]))
if E!=0{goto o
}
G= *_i32(a,uint32(f)+192)
g=G
goto l
j:B= *(*int32)(unsafe.Add(a,_consts[5]))
C= *_i32(a,uint32(B)+16)
b=C
goto a
i:z= *(*int32)(unsafe.Add(a,_consts[5]))
A= *_i32(a,uint32(z)+184)
b=A
goto a
h:x= *(*int32)(unsafe.Add(a,_consts[5]))
y= *_i32(a,uint32(x)+120)
b=y
goto a
g:v= *(*int32)(unsafe.Add(a,_consts[5]))
w= *_i32(a,uint32(v)+180)
b=w
goto a
f:t= *(*int32)(unsafe.Add(a,_consts[5]))
u= *_i32(a,uint32(t)+176)
b=u
goto a
e:r= *(*int32)(unsafe.Add(a,_consts[5]))
s= *_i32(a,uint32(r)+172)
b=s
goto a
d:p= *(*int32)(unsafe.Add(a,_consts[5]))
q= *_i32(a,uint32(p)+168)
b=q
goto a
o:F= *_i32(a,uint32(f)+188)
b=F
goto a
m:i=b
j=6
goto n
b:return 0
}
func Fn13230(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,b,n,o,p,q,r,s,d,e,c,f,g,h,i int32
var t,u,v,w,j int32
_=u
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
n=int32(*_u8(a,uint32(b)+64))
if n!=0{goto a
}
o= *_i32(a,uint32(b)+48)
if o==0{goto a
}
p= *_i32(a,uint32(b)+136)
if p!=0{goto a
}
Fn13228(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r=int32(*_u8(a,uint32(b)+204))
s=r|4
*_u8(a,uint32(b)+204)=uint8(s)
a:d= *_i32(a,uint32(b)+136)
if d==0{goto c
}
e= *_i32(a,uint32(b)+148)
if e==0{goto e
}
i=e
f:t= *_i32(a,uint32(i)+48)
if t!=0{goto c
}
u=Fn13227(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c:w= *_i32(a,uint32(b)+48)
if w!=0{goto g
}
j=2
h: *_i32(a,uint32(l1)+8)=j
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
b:return
e:c=d
i:f= *_i32(a,uint32(c)+136)
if f!=0{c=f
goto i
}
g= *_i32(a,uint32(c)+148)
if g!=0{goto j
}
k: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
i=c
goto f
j:h=0
*_i32(a,uint32(g)+148)=h
*_i32(a,uint32(c)+148)=h
goto k
g:j=3
goto h
}
func Fn13253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,d,e,g,c int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(l0)+48)=l2
*_i64(a,uint32(l0)+40)=int64(-9223372036854775807-1)
*_i32(a,uint32(l0)+32)=0
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+16)=23707240
*_i64(a,uint32(l0)+8)= -8589934584
*_i32(a,uint32(l0))=1
if l3!=0{goto b
}
d=7
c: *_i32(a,uint32(l0)+4)=d
if uint32(l1)<9{c=8
goto a
}
if 33554433<=uint32(l1){goto d
}
c=int32(2)<<(uint(base.I32_clz(l1-1)^31)%32)
a: *_i32(a,uint32(l0)+28)=c
m.G0=b+16
return
b:d=151
goto c
d: *_i64(a,uint32(b)+4)=137438953504
*_i32(a,uint32(b))=l1
e=0
Fn11410(m,e,9514060,b)
a=m.M
g=m.ExcPending
if g==0{c=e
goto a
}
return
}
func Fn13257(m*base.Module,l0 int32)int32{a:=m.M
var f,c,b,g,e,h,d int32
f=m.G0
c=f-16
m.G0=c
b=Fn11440(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+48)=501
*_i64(a,uint32(b)+40)=int64(-9223372036854775807-1)
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=23707240
*_i64(a,uint32(b)+8)= -8589934584
*_i64(a,uint32(b))=30064771073
if uint32(l0)<9{d=8
goto b
}
if 33554433<=uint32(l0){goto c
}
d=int32(2)<<(uint(base.I32_clz(l0-1)^31)%32)
b: *_i32(a,uint32(b)+28)=d
m.G0=c+16
return b
a:return 0
c: *_i64(a,uint32(c)+4)=137438953504
*_i32(a,uint32(c))=l0
e=0
Fn11410(m,e,9514060,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=e
goto b
}
func Fn13325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,y,z,d,A int64
var B,e,C,q,f,r,b,c,g,D,h,i,j,s,t,u int32
var k,v,l,w,n,x,o int32
p= *_i64(a,uint32(l1)+8)
if p==0{goto d
}
d=p
e:e= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(e+(C|base.I32_wrap_i64(d))<<2))
if q== -1{goto f
}
f=q+e
r= *_i32(a,uint32(f)+24)
if r==l1{o=f
goto b
}
b=f
c=r
g:A= *_i64(a,uint32(b)+16)
if A!=d{goto a
}
if c==0{goto a
}
g= *_i32(a,uint32(c)+16)
D= *_i32(a,uint32(l1)+16)
if g!=D{goto a
}
h=0
if g==h{l=h
goto c
}
i=c+20
j=l1+20
s=g
h:t=int32(*_u8(a,uint32(i)))
u=int32(*_u8(a,uint32(j)))
if t==u{goto i
}
l=t-u
c:if l==0{o=b
goto b
}
a:w= *_i32(a,uint32(b)+12)
if w== -1{goto j
}
n=w+e
x= *_i32(a,uint32(n)+24)
if x!=l1{b=n
c=x
goto g
}
o=n
b:return o
d:B= *_i32(a,uint32(l1)+16)
y=Fn13773(m,l1+20,B)
a=m.M
*_i64(a,uint32(l1)+8)=y
z= *_i64(a,uint32(l1)+8)
d=z
goto e
f:return 0
i:k=1
v=s-k
if v!=0{i=i+k
j=j+k
s=v
goto h
}
l=h
goto c
j:return 0
}
func Fn13330(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,l,n,o,d,e,p,h,i,f,g,q,j,k,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+20))
l=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if l&4!=0{goto b
}
if a==0{c=a
goto a
}
o= *(*int32)(unsafe.Add(b,uint32(l0)+16))
f=o+a<<5-24
g=1-a
c:q=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if q==0{goto d
}
c=0-g
a: *(*int32)(unsafe.Add(b,uint32(l1)))=c
return
e:d=n+a<<4-8
e=1-a
f:p=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if p==0{goto g
}
*(*int32)(unsafe.Add(b,uint32(l1)))=0-e
return
b:if a==0{c=a
goto a
}
n= *(*int32)(unsafe.Add(b,uint32(l0)+16))
goto e
g:h=1
i=e+h
if i!=h{d=d-16
e=i
goto f
}
c=a
goto a
d:j=1
k=g+j
if k!=j{f=f-32
g=k
goto c
}
c=a
goto a
}
func Fn13401(m*base.Module,l0 int32){a:=m.M
var d,e,j,k,f,b,g,l,h,n,c,o,p,i int32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d))
j=int32(*_u8(a,uint32(e)+4))
if j&64!=0{goto c
}
k= *_i32(a,uint32(e))
f=k-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
Fn38023(m,e)
a=m.M
c:b= *_i32(a,uint32(d)+20)
if b==0{goto a
}
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto a
}
l= *_i32(a,uint32(b))
h=l-1
*_i32(a,uint32(b))=h
if h!=0{goto a
}
if g&128!=0{goto d
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
a:c= *_i32(a,uint32(d)+24)
if c==0{goto b
}
o=int32(*_u8(a,uint32(c)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(c))
i=p-1
*_i32(a,uint32(c))=i
if i!=0{goto b
}
Fn38023(m,c)
a=m.M
b:Fn38023(m,d)
a=m.M
return
d:Fn38023(m,b)
a=m.M
goto a
e:return
}
func Fn13437(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,j,k,f,l,n,o,b,g,p,q,d,e,r,h int32
var s int32
var t int64
c=0
i= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(i)+284)
k= *_i32(a,uint32(j)+12)
f= *_i32(a,uint32(l0)+48)
l= *_i32(a,uint32(f)+16)
Fn12023(m,k,f,l,l1,c,c,c,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(l1)+8))
if o!=10{goto b
}
b= *_i32(a,uint32(l1))
g= *_i32(a,uint32(b))
if g==1{goto c
}
*_i32(a,uint32(b))=g-1
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d)+8)
r= *_i32(a,uint32(d)+12)
h= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=r
*_i32(a,uint32(l1))=e
if h&65280==0{goto b
}
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s+1
b:return
a:return
c:t= *_i64(a,uint32(b)+8)
p= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=p
*_i64(a,uint32(l1))=t
Fn11458(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
}
func Fn13442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,l,b,g,h,i,d,n,o,j,p,q,r,s,t,k int32
var u,e,v,w,x,y,f int32
_=x
c=0
l=m.G0
b=l-32
m.G0=b
g= -1
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+16)
d=Fn13433(m,h,i,c,8872871,9,b+16,c,c,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(d)+8))
switch o{case 0:e=g
goto c
case 1:f=g
goto b
default:k=g
case 6:goto d
}
e:Fn13803(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=k
c:if e!= -1{f=e
goto b
}
v= *(*int32)(unsafe.Add(a,_consts[7]))
if v!=0{f=e
goto b
}
w= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=w
x=Fn11991(m,0,0,9259917,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= -1
b:m.G0=b+32
return f
d:j= *_i32(a,uint32(d))
p= *_i32(a,uint32(j)+16)
q=Fn11472(m,j+20,p)
a=m.M
r=m.ExcPending
if r==0{*_i32(a,uint32(l1))=q
s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s)+16)
*_i32(a,uint32(l2))=t
k=0
goto e
}
a:return 0
}
func Fn13447(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,d,b,e,n,o,p,q,f,r,s,t int32
var c,u,g,v,w int32
var x int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d)+48)
if b==0{goto f
}
o=int32(*_u8(a,uint32(d)+52))
if o!=0{c=b
goto c
}
p=1
*_u8(a,uint32(d)+52)=uint8(p)
q= *_i32(a,uint32(b)+64)
f= *_i32(a,uint32(q)+20)
if f==0{c=b
goto c
}
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[7]))
if s!=0{goto a
}
t= *_i32(a,uint32(d)+48)
c=t
c:u= *_i32(a,uint32(c)+64)
g= *_i32(a,uint32(u)+12)
if g!=0{goto g
}
x= *_i64(a,uint32(c)+72)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=x
a:w=m.G0
m.G0=w+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto a
}
b:return
f:e=0
Fn13876(m,e,9022345,e)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
g:m.T0[g].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
goto a
}
func Fn13498(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,b,h,n,H,I,o,p,i,q,J,K,r,L,s,N int32
var t,u,d,O,v,j,k,P,w,Q,c,x,R,S,y,l int32
var z,A,T,e,B,U,C,V,D,E,F,f int32
var g,W,X int64
_=G
G=28089768
b=l0
h:h=(l1-b-32)>>4
if h<0{goto c
}
n= *_i32(a,uint32(b)+16)
H= *_i32(a,uint32(n)+24)
if H<=h{goto c
}
I= *_i32(a,uint32(n)+224)
o= *_i32(a,uint32(I+h<<2))
if o==0{l=b
goto d
}
f=o
a:return f
d:z= *_i32(a,uint32(l)+16)
A= *_i32(a,uint32(z)+124)
if A!=0{goto i
}
j:F=0
k:f=F
goto a
l:R= *_i32(a,uint32(c)+16)
S= *_i32(a,uint32(R)+224)
y= *_i32(a,uint32(S+(l1-c-32)>>2))
if y!=0{f=y
goto a
}
l=c
goto d
c:p=0
i= *_i32(a,uint32(b)+12)
if i<p{f=p
goto a
}
if 1073741824<=uint32(i){goto m
}
c=b
x=i
n:if x&1073741824!=0{b=c
goto h
}
goto l
m:g=int64(*_u32(a,uint32(b)+8))
q=0
J=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if J&4!=0{goto o
}
s= *(*int32)(unsafe.Add(a,_consts[102]))
N= *(*int32)(unsafe.Add(a,_consts[103]))
t= *_i32(a,uint32(s+(N|base.I32_wrap_i64(g))<<2))
if t== -1{j=q
goto b
}
u=t
p:d=u+s
X= *_i64(a,uint32(d)+16)
if X!=g{goto e
}
O= *_i32(a,uint32(d)+24)
if O!=0{goto e
}
k=d
f:P= *_i32(a,uint32(k))
w= *_i32(a,uint32(P))
Q= *_i32(a,uint32(w)+12)
c=w
x=Q
goto n
b:k=j
goto f
o:W=int64(*(*uint32)(unsafe.Add(a,_consts[104])))
if uint64(g)<uint64(W){goto q
}
r:k=0
goto f
q:K= *(*int32)(unsafe.Add(a,_consts[102]))
r=K+base.I32_wrap_i64(g)<<4
L=int32(*_u8(a,uint32(r)+8))
if L!=0{j=r
goto b
}
goto r
s:j=q
goto b
e:v= *_i32(a,uint32(d)+12)
if v!= -1{u=v
goto p
}
goto s
i:T= *_i32(a,uint32(z)+120)
e=T
B=A<<5
t:U=int32(*_u8(a,uint32(e+8)))
if U!=0{goto u
}
g:D=32
E=B-D
if E!=0{e=e+D
B=E
goto t
}
goto j
u:C= *_i32(a,uint32(e))
V= *_i32(a,uint32(C))
if V==l1-l{F=C
goto k
}
goto g
goto g
}
func Fn13593(m*base.Module,l0 int32){a:=m.M
var i,j,d,k,l,c,e,n,b,f,o,g,p,q,r,s int32
var t,h,u int32
_=i
i=28089921
j=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
d=2
k=j|d
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(k)
l= *_i32(a,uint32(l0)+4)
if uint32(d)<=uint32(l){goto b
}
c:return
b:c=4
e=1
d:n= *_i32(a,uint32(l0))
b= *_i32(a,uint32(n+c))
if b&1!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&256!=0{goto a
}
*_i32(a,uint32(b)+4)=f|256
o= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(o)+8)
if g==1284{goto e
}
f:r= *_i32(a,uint32(b))
*_i32(a,uint32(b))=r+1
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t-1
a:h=e+1
u= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(u){c=c+4
e=h
goto d
}
goto c
e:p= *_i32(a,uint32(b)+16)
q= *_i32(a,uint32(p)+232)
if q==0{goto a
}
goto f
g:return
}
func Fn13594(m*base.Module,l0 int32){a:=m.M
var b,c,h,e,k,i,d,f,l,g,n,j int32
b= *_i32(a,uint32(l0))
if b==0{}else{c= *_i32(a,uint32(l0)+4)
if uint32(c)<2{}else{h=b+4
if c&1==0{e= *_i32(a,uint32(h))
if e&1==0{k= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=k|256
}else{}
i=b+8
}else{i=h
}
if c&1073741823==2{}else{d=i
for{f= *_i32(a,uint32(d))
if f&1==0{l= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=l|256
}else{}
g= *_i32(a,uint32(d+4))
if g&1==0{n= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=n|256
}else{}
j=d+8
if j!=b+c<<2{d=j
continue
}
break
break
}
}
}
}
return
}
func Fn13682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,d,n,b,e,o,p,f,q,c,g,h,r,s,t int32
var u,i,v,w,x,j,y int32
k=int32(*_u8(a,uint32(l0)+8))
if k==6{goto d
}
d=Fn13655(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=d
e=d
e:o=int32(*_u8(a,uint32(l1)+8))
if o==6{goto f
}
f=Fn13655(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=f
g=f
g:h=20
r=Fn14222(m,e+h,g+h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto b
}
t=int32(*_u8(a,uint32(b)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(b))
i=u-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:if c==0{goto c
}
w=int32(*_u8(a,uint32(c)+4))
if w&64!=0{goto c
}
x= *_i32(a,uint32(c))
j=x-1
*_i32(a,uint32(c))=j
if j!=0{goto c
}
Fn11415(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:return r
d:l= *_i32(a,uint32(l0))
b=0
e=l
goto e
a:return 0
f:p= *_i32(a,uint32(l1))
c=0
g=p
goto g
}
func Fn13850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,i,j,k,b,e,l,n,o,f,p,g,h,q,r,s int32
var c int32
d=0
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+12)=l3
e=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
if l0==e{c=d
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[l].(func(*base.Module,int32,int32,int32))(m,b+16,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l1==0{goto c
}
o= *_i32(a,uint32(b)+20)
if uint32(o)<=uint32(l1){goto c
}
*_i32(a,uint32(b)+20)=l1
c:f= *_i32(a,uint32(b)+16)
if f==0{goto d
}
p= *_i32(a,uint32(b)+20)
g=0
*_u8(a,uint32(f+p))=uint8(g)
h= *_i32(a,uint32(b)+16)
if h==g{goto d
}
*_i32(a,uint32(l0))=h
q= *_i32(a,uint32(b)+20)
c=q
a:m.G0=b+32
return c
e:base.Wasm_trap_unreachable()
for{}
b:return 0
d:r=Fn11472(m,9844351,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0))=r
c=d
goto a
}
func Fn13885(m*base.Module,l0 int32){a:=m.M
var d,e,f,n,g,b,o,h,p,c,i,j,k,l int32
d= *(*int32)(unsafe.Add(a,_consts[107]))
if uint32(d)<uint32(l0){goto a
}
b:return
a:e= *(*int32)(unsafe.Add(a,_consts[108]))
f= *(*int32)(unsafe.Add(a,_consts[109]))
n= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(n)<=uint32(l0){goto c
}
c=d
i=f
j=e
d:k=(l0-c)<<2
if k!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[107]))=l0
goto b
c:g=(l0+4095)& -4096
*(*int32)(unsafe.Add(a,_consts[110]))=g
b=Fn11469(m,f,(g+e)<<2)
a=m.M
o=m.ExcPending
if o==0{*(*int32)(unsafe.Add(a,_consts[109]))=b
h= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[111]))=b+h<<2-1
p= *(*int32)(unsafe.Add(a,_consts[107]))
c=p
i=b
j=h
goto d
}
return
e:l=2
base.MemoryFill(m,i+j<<(uint(l)%32)+c<<(uint(l)%32),int32(0),k)
goto f
}
func Fn13916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,i,b,d,c,j,h,k,l,n,o,p,q,r,e,f int32
g=0
i=m.G0
b=i-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[112]))
if d==g{f=g
goto b
}
c=l1
d:j= *_i32(a,uint32(d)+4)
h=Fn14035(m,j,l0+l1-c,c,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if h<0{goto e
}
e=c-h
f:if 0<e{c=e
goto d
}
f=l1
b:m.G0=b+16
return f
a:return 0
e:l= *(*int32)(unsafe.Add(a,_consts[42]))
if l!=6{goto c
}
n= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+12)=2
*_i32(a,uint32(b)+8)=n
o=Fn14047(m,b+8,1,10000)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{goto c
}
q=int32(*_i16(a,uint32(b)+14))
if 0<q{e=c
goto f
}
c:Fn10920(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=l1-c
goto b
}
func Fn13979(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,F,G,H,e,t,b,I,J,K,f,g,h,u int32
var v,w,i,x,j,L,y,k,d,z,l,N,n,A,o,p int32
var O,B,P,C,c,D,E int32
q= *(*int32)(unsafe.Add(a,_consts[112]))
if q==0{goto b
}
if 3<=l1{goto f
}
e=l1
g:t= *_i32(a,uint32(q+8268+e&127<<2))
if t==0{goto b
}
b=t
h:I= *_i32(a,uint32(b))
if I!=e{goto c
}
J= *_i32(a,uint32(b)+4)
if J!=l1{goto c
}
K= *_i32(a,uint32(b)+8)
f=0
if l1==f{j=f
goto d
}
g=K
h=l0
u=l1
i:v=int32(*_u8(a,uint32(g)))
w=int32(*_u8(a,uint32(h)))
if v==w{goto j
}
j=v-w
d:if j!=0{goto c
}
L= *_i32(a,uint32(b)+16)
k=L
k:if k!=0{goto l
}
d=0
Fn37763(m)
a=m.M
z=Fn37989(m,l0,61)
a=m.M
if l0==z{goto m
}
l=z-l0
N=int32(*_u8(a,uint32(l0+l)))
if N!=0{c=d
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[89]))
if n==0{c=d
goto a
}
A= *_i32(a,uint32(n))
if A==0{c=d
goto a
}
o=A
p=n+4
n:O=Fn38000(m,l0,o,l)
a=m.M
if O==0{goto o
}
e:C= *_i32(a,uint32(p))
if C!=0{o=C
p=p+4
goto n
}
c=d
a:D=c
p:E=D
q:return E
b:k=0
goto k
f:r=l0+l1
s=2
F=int32(*_i8(a,uint32(r-s)))
G=int32(*_i8(a,uint32(r-1)))
H=int32(*_i8(a,uint32(l0)+3))
e=F<<4+l1+(G+H)<<(uint(s)%32)
goto g
c:y= *_i32(a,uint32(b)+20)
if y!=0{b=y
goto h
}
goto b
j:i=1
x=u-i
if x!=0{g=g+i
h=h+i
u=x
goto i
}
j=f
goto d
l:E=k
goto q
m:D=0
goto p
r:c=B+1
goto a
o:B=o+l
P=int32(*_u8(a,uint32(B)))
if P==61{goto r
}
goto e
goto e
}
func Fn14020(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,d,o,g,h,i,p,f,b,q,r,j,s,t,k,l int32
var u,e,v,w,c int32
_=v
n=m.G0
d=n-512
m.G0=d
if l0<0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[113]))
if o<=l0{goto h
}
g= *(*int32)(unsafe.Add(a,_consts[114]))
if g==0{goto i
}
h=g+l0*20
i= *_i32(a,uint32(h))
if 0<=i{f=i
goto c
}
p=int32(*_u8(a,uint32(h)+8))
if p!=1{f=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[42]))=8
f= -1
c:b=f
b:if b<0{goto j
}
q= *(*int32)(unsafe.Add(a,_consts[115]))
if q<=b{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[116]))
j=r+b*12
s=int32(*_u8(a,uint32(j)))
if s!=1{goto d
}
t=int32(*_u8(a,uint32(j)+2))
if t!=1{goto k
}
d: *(*int32)(unsafe.Add(a,_consts[42]))=57
c= -1
a:m.G0=d+512
return c
g:b=l0
goto b
h:b=l0
goto b
i:b=l0
goto b
j:c= -1
goto a
k:k= -1
l=Fn14019(m,l1,l2,d)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
if l<0{c=k
goto a
}
e=m.Gophper.Sock_bind(m,b,d,l)
a=m.M
if e==0{goto l
}
if e==27{goto m
}
f: *(*int32)(unsafe.Add(a,_consts[42]))=e
c=k
goto a
e:return 0
l:c=e
goto a
m:v=Fn14117(m)
a=m.M
w=m.ExcPending
if w!=0{goto e
}
goto f
goto f
}
func Fn14100(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,f,g,c,h,o,p,i,d,q,r,e,j,s,k int32
var l int32
n=m.G0
b=n-8208
m.G0=b
f=int32(*_u8(a,uint32(l0)))
if f!=47{goto c
}
e=l0
d:j=0
s=Fn37997(m,e)
a=m.M
k=m.Gophper.Path_mkfifo(m,e,s,l1)
a=m.M
if k==j{l=j
goto e
}
*(*int32)(unsafe.Add(a,_consts[42]))=k
a:l= -1
e:m.G0=b+8208
return l
c:if f==0{goto f
}
g=b+4112
c= *(*int32)(unsafe.Add(a,_consts[117]))
if g==0{goto g
}
o=Fn37997(m,c)
a=m.M
if 4096<uint32(o+1){goto h
}
p=Fn37991(m,g,c)
a=m.M
i=p
i:d=i
b:if d==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
q=Fn37958(m,b+16,4096,8609615,b)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
if 4096<=uint32(q){goto k
}
e=b+16
goto d
f: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto a
g:h=Fn37993(m,c)
a=m.M
if h!=0{i=h
goto i
}
*(*int32)(unsafe.Add(a,_consts[42]))=48
d=0
goto b
h: *(*int32)(unsafe.Add(a,_consts[42]))=68
d=0
goto b
j:return 0
k: *(*int32)(unsafe.Add(a,_consts[42]))=37
goto a
}
func Fn14107(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,f,g,c,h,o,p,i,d,q,r,e,j,s,k int32
var l int32
n=m.G0
b=n-8208
m.G0=b
f=int32(*_u8(a,uint32(l0)))
if f!=47{goto c
}
e=l0
d:j=0
s=Fn37997(m,e)
a=m.M
k=m.Gophper.Path_chmod(m,e,s,l1)
a=m.M
if k==j{l=j
goto e
}
*(*int32)(unsafe.Add(a,_consts[42]))=k
a:l= -1
e:m.G0=b+8208
return l
c:if f==0{goto f
}
g=b+4112
c= *(*int32)(unsafe.Add(a,_consts[117]))
if g==0{goto g
}
o=Fn37997(m,c)
a=m.M
if 4096<uint32(o+1){goto h
}
p=Fn37991(m,g,c)
a=m.M
i=p
i:d=i
b:if d==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
q=Fn37958(m,b+16,4096,8609615,b)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
if 4096<=uint32(q){goto k
}
e=b+16
goto d
f: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto a
g:h=Fn37993(m,c)
a=m.M
if h!=0{i=h
goto i
}
*(*int32)(unsafe.Add(a,_consts[42]))=48
d=0
goto b
h: *(*int32)(unsafe.Add(a,_consts[42]))=68
d=0
goto b
j:return 0
k: *(*int32)(unsafe.Add(a,_consts[42]))=37
goto a
}
func Fn14109(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,f,g,c,h,o,p,i,d,q,r,e,j,s,k int32
var l int32
n=m.G0
b=n-8208
m.G0=b
f=int32(*_u8(a,uint32(l0)))
if f!=47{goto c
}
e=l0
d:j=0
s=Fn37997(m,e)
a=m.M
k=m.Gophper.Path_chown(m,e,s,l1,l2,int32(1))
a=m.M
if k==j{l=j
goto e
}
*(*int32)(unsafe.Add(a,_consts[42]))=k
a:l= -1
e:m.G0=b+8208
return l
c:if f==0{goto f
}
g=b+4112
c= *(*int32)(unsafe.Add(a,_consts[117]))
if g==0{goto g
}
o=Fn37997(m,c)
a=m.M
if 4096<uint32(o+1){goto h
}
p=Fn37991(m,g,c)
a=m.M
i=p
i:d=i
b:if d==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
q=Fn37958(m,b+16,4096,8609615,b)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
if 4096<=uint32(q){goto k
}
e=b+16
goto d
f: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto a
g:h=Fn37993(m,c)
a=m.M
if h!=0{i=h
goto i
}
*(*int32)(unsafe.Add(a,_consts[42]))=48
d=0
goto b
h: *(*int32)(unsafe.Add(a,_consts[42]))=68
d=0
goto b
j:return 0
k: *(*int32)(unsafe.Add(a,_consts[42]))=37
goto a
}
func Fn14110(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,g,h,c,i,o,p,j,d,q,r,e,f,s,k int32
var l int32
n=m.G0
b=n-8208
m.G0=b
g=int32(*_u8(a,uint32(l0)))
if g!=47{goto c
}
e=l0
d:f=0
s=Fn37997(m,e)
a=m.M
k=m.Gophper.Path_chown(m,e,s,l1,l2,f)
a=m.M
if k==f{l=f
goto e
}
*(*int32)(unsafe.Add(a,_consts[42]))=k
a:l= -1
e:m.G0=b+8208
return l
c:if g==0{goto f
}
h=b+4112
c= *(*int32)(unsafe.Add(a,_consts[117]))
if h==0{goto g
}
o=Fn37997(m,c)
a=m.M
if 4096<uint32(o+1){goto h
}
p=Fn37991(m,h,c)
a=m.M
j=p
i:d=j
b:if d==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
q=Fn37958(m,b+16,4096,8609615,b)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
if 4096<=uint32(q){goto k
}
e=b+16
goto d
f: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto a
g:i=Fn37993(m,c)
a=m.M
if i!=0{j=i
goto i
}
*(*int32)(unsafe.Add(a,_consts[42]))=48
d=0
goto b
h: *(*int32)(unsafe.Add(a,_consts[42]))=68
d=0
goto b
j:return 0
k: *(*int32)(unsafe.Add(a,_consts[42]))=37
goto a
}
func Fn14135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,b,i,j,k,e int32
var g,f int64
_,_=i,j
h=m.G0
c=h-16
m.G0=c
d=m.Gophper.Shm_attach(m,l0,l1,c+8)
a=m.M
if d<0{goto c
}
g= *_i64(a,uint32(c)+8)
if l1&1073741824!=0{goto d
}
f=g
e:if uint64(f)<=2147483631{goto f
}
a:i=m.Gophper.Shm_detach(m,d)
a=m.M
*(*int32)(unsafe.Add(a,_consts[42]))=48
e= -1
b:m.G0=c+16
return e
c: *(*int32)(unsafe.Add(a,_consts[42]))=0-d
e= -1
goto b
g: *_i64(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=d
j=28151224
k= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(b))=k
*(*int32)(unsafe.Add(a,_consts[118]))=b
e=b+16
goto b
d:f=0
goto e
f:b=Fn38022(m,base.I32_wrap_i64(f)+16)
a=m.M
if b!=0{goto g
}
goto a
goto a
}
func Fn14161(m*base.Module,l0 int32,l1 int64){b:=m.M
var l,a,d,e,f,g,h,i,n,o,p int32
var j,c,k int64
l=m.G0
a=l-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=3
j=l1>>63
c=l1^j-j
d=268435455
e=base.I32_wrap_i64(c)&d
*(*int32)(unsafe.Add(b,uint32(a)+20))=e
f=base.I32_wrap_i64(int64(uint64(c)>>28))&d
*(*int32)(unsafe.Add(b,uint32(a)+24))=f
k=int64(uint64(c)>>56)
*(*uint32)(unsafe.Add(b,uint32(a)+28))=uint32(k)
if f!=0{goto b
}
g=base.B2i32(e!=0)
c:if k==0{goto d
}
h=3
e: *(*int32)(unsafe.Add(b,uint32(a)+4))=h
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+20
i=Fn31601(m,a+4,l0)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if i!=0{goto f
}
if l1<0{goto g
}
h:m.G0=a+32
return
b:g=2
goto c
d:h=g
goto e
i:Fn14149(m,9722699)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
f:if i== -2{goto i
}
Fn14151(m)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g: *(*int32)(unsafe.Add(b,uint32(l0)+8))=1
goto h
}
func Fn14259(m*base.Module){a:=m.M
var o,p,q,r,c,g,s,t,u,v,w,b,x,h,i,j int32
var k,y,d,e,l,z,f,n,A,B,C,D,E int32
_,_,_,_,_=t,v,z,B,D
o=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if o==0{goto d
}
q=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if q==1{goto e
}
f:c= *(*int32)(unsafe.Add(a,_consts[120]))
g= *(*int32)(unsafe.Add(a,_consts[121]))
if g!=0{goto g
}
h:v=Fn37926(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=0
x= *(*int32)(unsafe.Add(a,_consts[113]))
if x<=b{goto i
}
h= *(*int32)(unsafe.Add(a,_consts[114]))
if h==0{goto j
}
i=0
j=h+i
k= *_i32(a,uint32(j))
if i<=k{d=k
goto b
}
y=int32(*_u8(a,uint32(j)+8))
if y!=1{d=b
goto b
}
*(*int32)(unsafe.Add(a,_consts[42]))=8
d= -1
b:e=d
c:l=0
z=m.Gophper.Tty_mode(m,e,l)
a=m.M
*(*uint8)(unsafe.Add(a,_consts[119]))=uint8(l)
f=c
k:n= *(*int32)(unsafe.Add(a,_consts[121]))
if n!=0{goto l
}
m:D=Fn37926(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
d:p= *(*int32)(unsafe.Add(a,_consts[120]))
f=p
goto k
e:Fn14242(m,9718123)
a=m.M
r=m.ExcPending
if r==0{goto f
}
a:return
g:s= *(*int32)(unsafe.Add(a,_consts[122]))
t=Fn37951(m,s,1,g,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[121]))=0
goto h
i:e=b
goto c
j:e=b
goto c
l:A= *(*int32)(unsafe.Add(a,_consts[122]))
B=Fn37951(m,A,1,n,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[121]))=0
goto m
}
func Fn14346(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,f,k,g,l,n,o,p,e,d,q,r,h,s,t int32
var u,v,i,c int32
var w int64
j=m.G0
b=j-32
m.G0=b
f= *_i32(a,uint32(l0)+4)
k=int32(*_u8(a,uint32(f)+8))
if k&2==0{goto c
}
*_i64(a,uint32(b)+24)=0
w= *_i64(a,uint32(f))
Fn14317(m,b+24,w)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=Fn14319(m,b+24,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto d
}
t=Fn14347(m,l0,-4,b+24,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(b)+8)
if t!=0{goto e
}
i= -1
f:c=i
a:m.G0=b+32
return c
c:g=0
Fn10898(m,g,8,8950865,g)
a=m.M
l=m.ExcPending
if l==0{c= -1
goto a
}
b:return 0
d:e= -1
d= *_i32(a,uint32(b)+24)
if d==0{c=e
goto a
}
q=int32(*_u8(a,uint32(d)+4))
if q&64!=0{c=e
goto a
}
r= *_i32(a,uint32(d))
h=r-1
*_i32(a,uint32(d))=h
if h!=0{c=e
goto a
}
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=e
goto a
e:i=v
goto f
}
func Fn14524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,T,U,s,d,t,V,i,u,f,v,W,w,g,x,j int32
var k,X,y,z,l,A,B,n,o,C,D,p,E,F,G,H int32
var I,Y,Z,aa,J,e,K,ab,h,q,L,r,N,ac,ad,ae int32
var af,b,O,P,ag,c,Q,R,ah int32
S=m.G0
T=m.G4
if S-T<65536{goto f
}
U=m.G0
m.G0=U-32
s= *_i32(a,uint32(l0)+12)
if s==0{goto g
}
d=s
h:t= *_i32(a,uint32(d)+28)
if t==0{goto c
}
V= *_i32(a,uint32(t))
if V!=1{goto c
}
i=0
u= *_i32(a,uint32(d)+20)
if u!=0{goto i
}
j:g=0
k:if g==0{c=i
goto a
}
x= *_i32(a,uint32(g)+24)
if x==0{c=i
goto a
}
j=x
l:k=int32(*_i8(a,uint32(j)))
if k==0{c=i
goto a
}
if uint32(k)<=127{goto m
}
y=0
n:if y!=0{j=j+1
goto l
}
z= *_i32(a,uint32(g)+24)
l=int32(*_u8(a,uint32(l1)))
A=int32(*_u8(a,uint32(z)))
if l==A{goto o
}
F=l
G=A
p:if base.I32_extend8_s(G)<base.I32_extend8_s(F){goto q
}
H= -1
r:I=H
s:c=base.B2i32(I==0)
a:if c==0{goto t
}
d:R=c
u:ah=m.G0
m.G0=ah+32
return R
f:base.Wasm_trap_unreachable()
for{}
g:R=0
goto u
c:Y=m.G0
Z=m.G4
if Y-Z<65536{goto v
}
aa=m.G0
m.G0=aa-32
J= *_i32(a,uint32(d)+12)
if J==0{goto w
}
e=J
x:K= *_i32(a,uint32(e)+28)
if K==0{goto e
}
ab= *_i32(a,uint32(K))
if ab!=1{goto e
}
h=0
q=Fn14626(m,e,60)
a=m.M
if q==h{b=h
goto b
}
L= *_i32(a,uint32(q)+24)
if L==0{b=h
goto b
}
r=L
y:N=int32(*_i8(a,uint32(r)))
if N==0{b=h
goto b
}
ac=Fn14706(m,N)
a=m.M
if ac!=0{r=r+1
goto y
}
ad= *_i32(a,uint32(q)+24)
ae=Fn14443(m,l1,ad)
a=m.M
b=base.B2i32(ae==0)
b:if b==0{goto z
}
A:P=b
B:ag=m.G0
m.G0=ag+32
c=P
goto a
i:f=u
C:v= *_i32(a,uint32(f)+4)
if v==0{goto D
}
W= *_i32(a,uint32(v))
if W==60{g=f
goto k
}
D:w= *_i32(a,uint32(f))
if w!=0{f=w
goto C
}
goto j
m:X= *_i32(a,uint32(k<<2)+uint32(_consts[124]))
y=int32(uint32(X)>>3)&1
goto n
o:B=1
n=l1+B
o=z+B
C=l
E:if C==0{goto F
}
D=int32(*_u8(a,uint32(o)))
p=int32(*_u8(a,uint32(n)))
E=1
if p==D{n=n+E
o=o+E
C=p
goto E
}
F=p
G=D
goto p
F:I=0
goto s
q:H=1
goto r
v:base.Wasm_trap_unreachable()
for{}
w:P=0
goto B
e:af=Fn14524(m,e,l1)
a=m.M
b=af
goto b
z:O= *_i32(a,uint32(e)+8)
if O!=0{e=O
goto x
}
goto A
t:Q= *_i32(a,uint32(d)+8)
if Q!=0{d=Q
goto h
}
goto d
goto d
}
func Fn14588(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,h,s,ar,t,c,u,as,v,b,d,w,x,at,au,av int32
var y,z,A,B,i,C,aw,j,ax,ay,D,E,az,aA,F,G int32
var e,H,I,aB,aC,aD,J,K,L,N,k,O,aE,l,aF,aG int32
var P,Q,aH,aI,R,S,T,aJ,f,U,V,aK,aL,aM,W,X int32
var Y,Z,n,aa,aN,o,aO,aP,ab,ac,aQ,aR,ad,ae,g,af int32
var ag,aS,aT,aU,ah,ai,aj,ak,p,al,aV,q,aW,aX,am,an int32
var aY,aZ,ao,ap,aq,a0,a1 int32
r= *_i32(a,uint32(l1)+20)
if r!=0{goto d
}
e:t= *_i32(a,uint32(l1)+20)
if t!=0{goto f
}
g:b=0
h:if b==0{goto b
}
d= *_i32(a,uint32(b)+24)
if d==0{goto b
}
w=8505263
x=int32(*_i8(a,uint32(d)))
at=Fn14713(m,x)
a=m.M
au=int32(*(*int8)(unsafe.Add(a,_consts[125])))
av=Fn14713(m,au)
a=m.M
if at==av{goto i
}
D=d
E=w
j:az=int32(*_i8(a,uint32(D)))
aA=int32(*_i8(a,uint32(E)))
if aA<az{goto k
}
F= -1
l:G=F
m:if G!=0{goto n
}
o:T= *_i32(a,uint32(l0)+68)
aJ= *_i32(a,uint32(T)+32)
*_i32(a,uint32(T)+32)=aJ&57928
return
d:h=r
p:s= *_i32(a,uint32(h))
Fn14639(m,l0,l1,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if s!=0{h=s
goto p
}
goto e
c:return
b:return
f:c=t
q:u= *_i32(a,uint32(c)+4)
if u==0{goto r
}
as= *_i32(a,uint32(u))
if as==7{b=c
goto h
}
r:v= *_i32(a,uint32(c))
if v!=0{c=v
goto q
}
goto g
a:Fn14611(m,l0,l1,b,555)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
goto b
s:f= *_i32(a,uint32(b)+24)
if f==0{goto a
}
U=8689807
V=int32(*_i8(a,uint32(f)))
aK=Fn14713(m,V)
a=m.M
aL=int32(*(*int8)(unsafe.Add(a,_consts[126])))
aM=Fn14713(m,aL)
a=m.M
if aK==aM{goto t
}
ab=f
ac=U
u:aQ=int32(*_i8(a,uint32(ab)))
aR=int32(*_i8(a,uint32(ac)))
if aR<aQ{goto v
}
ad= -1
w:ae=ad
x:if ae!=0{goto y
}
z:aq= *_i32(a,uint32(l0)+68)
a0= *_i32(a,uint32(aq)+32)
*_i32(a,uint32(aq)+32)=a0& -4
return
i:y=d
z=w
A=x
A:if A&255==0{goto B
}
B=1
i=y+B
C=int32(*_i8(a,uint32(i)))
aw=Fn14713(m,C)
a=m.M
j=z+B
ax=int32(*_i8(a,uint32(j)))
ay=Fn14713(m,ax)
a=m.M
if aw==ay{y=i
z=j
A=C
goto A
}
D=i
E=j
goto j
B:G=0
goto m
k:F=1
goto l
n:e= *_i32(a,uint32(b)+24)
if e==0{goto a
}
H=8504015
I=int32(*_i8(a,uint32(e)))
aB=Fn14713(m,I)
a=m.M
aC=int32(*(*int8)(unsafe.Add(a,_consts[127])))
aD=Fn14713(m,aC)
a=m.M
if aB==aD{goto C
}
P=e
Q=H
D:aH=int32(*_i8(a,uint32(P)))
aI=int32(*_i8(a,uint32(Q)))
if aI<aH{goto E
}
R= -1
F:S=R
G:if S!=0{goto s
}
goto o
C:J=e
K=H
L=I
H:if L&255==0{goto I
}
N=1
k=J+N
O=int32(*_i8(a,uint32(k)))
aE=Fn14713(m,O)
a=m.M
l=K+N
aF=int32(*_i8(a,uint32(l)))
aG=Fn14713(m,aF)
a=m.M
if aE==aG{J=k
K=l
L=O
goto H
}
P=k
Q=l
goto D
I:S=0
goto G
E:R=1
goto F
t:W=f
X=U
Y=V
J:if Y&255==0{goto K
}
Z=1
n=W+Z
aa=int32(*_i8(a,uint32(n)))
aN=Fn14713(m,aa)
a=m.M
o=X+Z
aO=int32(*_i8(a,uint32(o)))
aP=Fn14713(m,aO)
a=m.M
if aN==aP{W=n
X=o
Y=aa
goto J
}
ab=n
ac=o
goto u
K:ae=0
goto x
v:ad=1
goto w
y:g= *_i32(a,uint32(b)+24)
if g==0{goto a
}
af=8773227
ag=int32(*_i8(a,uint32(g)))
aS=Fn14713(m,ag)
a=m.M
aT=int32(*(*int8)(unsafe.Add(a,_consts[128])))
aU=Fn14713(m,aT)
a=m.M
if aS==aU{goto L
}
am=g
an=af
M:aY=int32(*_i8(a,uint32(am)))
aZ=int32(*_i8(a,uint32(an)))
if aZ<aY{goto N
}
ao= -1
O:ap=ao
P:if ap!=0{goto a
}
goto z
L:ah=g
ai=af
aj=ag
Q:if aj&255==0{goto R
}
ak=1
p=ah+ak
al=int32(*_i8(a,uint32(p)))
aV=Fn14713(m,al)
a=m.M
q=ai+ak
aW=int32(*_i8(a,uint32(q)))
aX=Fn14713(m,aW)
a=m.M
if aV==aX{ah=p
ai=q
aj=al
goto Q
}
am=p
an=q
goto M
R:ap=0
goto P
N:ao=1
goto O
}
func Fn14983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var l,n,b,e,f,g,h,i,j,k,c,d int32
l= *_i32(a,uint32(l0)+uint32(_consts[129]))
if l!=0{goto c
}
b=131072
d:if l4!=0{goto a
}
if uint32(l2)<=uint32(l3+b- -64){goto a
}
e=l1+b+32
*_i32(a,uint32(l0)+uint32(_consts[131]))=e
c=l3+e
d=1
b: *_i32(a,uint32(l0)+uint32(_consts[132]))=d
*_i32(a,uint32(l0)+uint32(_consts[133]))=c
return
c:n= *_i32(a,uint32(l0)+uint32(_consts[130]))
b=n
goto d
a:if uint32(l3)<=65536{goto e
}
g=l1+l5
h=g-l3
i=h+65504
if l6!=0{goto f
}
j=h
g: *_i32(a,uint32(l0)+uint32(_consts[131]))=j
if l6!=0{goto h
}
k=g
i:c=k
d=2
goto b
e:f=l0+30216
*_i32(a,uint32(l0)+uint32(_consts[131]))=f
c=l3+f
d=0
goto b
f:j=i
goto g
h:k=l3+i-65536
goto i
}
func Fn15065(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,d,b,l,e,n,o,p,f,q,r,s,g,t int32
var u,v,w,x,y,z,h,c,A int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
d= -2
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+32)
if b==0{c=d
goto a
}
l= *_i32(a,uint32(b))
if l!=l0{c=d
goto a
}
e= *_i32(a,uint32(b)+3148)
if e!=0{goto e
}
f:f= *_i32(a,uint32(b)+3152)
if f!=0{goto g
}
h:g= *_i32(a,uint32(b)+3156)
if g!=0{goto i
}
c:w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(l0)+32)
y= *_i32(a,uint32(l0)+40)
m.T0[y].(func(*base.Module,int32,int32))(m,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=0
*_i32(a,uint32(l0)+32)=h
c=h
a:A=m.G0
m.G0=A+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(l0)+44)
o= *_i32(a,uint32(l0)+40)
m.T0[o].(func(*base.Module,int32,int32))(m,n,e)
a=m.M
p=m.ExcPending
if p==0{goto f
}
b:return 0
g:q= *_i32(a,uint32(l0)+44)
r= *_i32(a,uint32(l0)+40)
m.T0[r].(func(*base.Module,int32,int32))(m,q,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto h
i:t= *_i32(a,uint32(l0)+44)
u= *_i32(a,uint32(l0)+40)
m.T0[u].(func(*base.Module,int32,int32))(m,t,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto c
goto c
}
func Fn15095(m*base.Module)int32{a:=m.M
var g,h,i,j,k,b,l,e,n,o,c,p,d,q int32
var f int64
_,_=n,o
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
Fn15344(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[134]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto c
}
d:q=m.G0
m.G0=q+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:e=0
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b))=1
f=0
*_i64(a,uint32(b)+4)=f
*_i64(a,uint32(b)+12)=f
*_i32(a,uint32(b)+20)=e
n=28159936
o=28159932
c= *(*int32)(unsafe.Add(a,_consts[135]))
p= *(*int32)(unsafe.Add(a,_consts[136]))
d=c^p
*(*int32)(unsafe.Add(a,_consts[136]))=base.I32_rotl(d,int32(13))
*(*int32)(unsafe.Add(a,_consts[135]))=d<<9^base.I32_rotl(c,int32(26))^d
*_i32(a,uint32(b)+24)=(c*-957401248|int32(uint32(c*-1640531525)>>27))*5
goto d
}
func Fn15389(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,d,h,i,j,k,l,e,n int32
var c int64
f= *(*int32)(unsafe.Add(a,_consts[134]))
b=m.T0[f].(func(*base.Module,int32)int32)(m,60)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=0
e:return e
f:Fn15359(m,b)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056031
*_i32(a,uint32(b)+4)=8
if l1!=0{goto g
}
b:i= *(*int32)(unsafe.Add(a,_consts[137]))
if i==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[138]))
if j==0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[138]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c: *_i32(a,uint32(b)+32)=l0
e=b
goto e
g:d=Fn15578(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+40)=d
if d==0{goto f
}
goto b
goto b
}
func Fn15424(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,h,i,e,u,v,w,x,j,k,f,b,l,c int32
var n,d,y,o,p,g,q,z,A,B int32
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
m.G0=t-32
if l0==0{goto a
}
if l1==0{goto a
}
h= *_i32(a,uint32(l0)+4)
if 7<uint32(h){goto a
}
if int32(1)<<(uint(h)%32)&166==0{goto a
}
i= *_i32(a,uint32(l0)+32)
if i==0{goto b
}
e= *_i32(a,uint32(i)+80)
if e==0{goto b
}
u=Fn15102(m,e,l1,-1)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
j=e
k=0
f=u
g:if f==0{goto a
}
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=f
if b==0{goto a
}
if k==0{goto h
}
i:z= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
a:B=m.G0
m.G0=B+32
return
f:base.Wasm_trap_unreachable()
for{}
b:w=Fn15578(m,l1)
a=m.M
x=m.ExcPending
if x==0{j=0
k=1
f=w
goto g
}
c:return
h:l= -1
if b==0{g=l
goto d
}
c=j
j:if c==0{g=l
goto d
}
n= *_i32(a,uint32(c)+16)
if n!=0{goto k
}
e:p= *_i32(a,uint32(c)+20)
if p!=0{c=p
goto j
}
g=0
d:q=g
l:if q!=0{goto a
}
goto i
k:d=n
m:if uint32(b)<uint32(d+20){goto n
}
y= *_i32(a,uint32(d)+4)
if!(uint32(y)<uint32(b)){q=1
goto l
}
n:o= *_i32(a,uint32(d))
if o!=0{d=o
goto m
}
goto e
goto e
}
func Fn15570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,c,f,o,p,g,d,q,h,r,s,i,t,u,j int32
var k,l,v,w,x,b int32
e=0
n=m.G0
c=n-16
m.G0=c
if l1<e{b=e
goto a
}
f= -1
if l0==0{b=f
goto a
}
o= *_i32(a,uint32(l0)+28)
if o!=0{b=f
goto a
}
p= *_i32(a,uint32(l0)+12)
if p!=0{goto d
}
v= *_i32(a,uint32(l0)+16)
w=Fn15083(m,v,l2,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{b=l1
goto a
}
c: *_i32(a,uint32(l0)+28)=2
b= -1
a:m.G0=c+16
return b
d:g= *_i32(a,uint32(l0)+20)
if g==0{goto e
}
h=g
f:r=Fn15083(m,h,l2,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto c
}
i= -1
*_i32(a,uint32(c)+12)=i
t=Fn15126(m,l0,c+12,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{b=i
goto a
}
j=2147483647
k= *_i32(a,uint32(c)+12)
if uint32(j)<=uint32(k){goto g
}
l=k
h:b=l
goto a
e:d=Fn15070(m,50)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0)+20)=d
if d==0{goto c
}
h=d
goto f
b:return 0
g:l=j
goto h
}
func Fn15609(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,d,c,j,e,k,l,n,o,p,q,r,s,t,u int32
var v,w,f,g,x,y,z,h int32
_,_,_,_,_=l,q,t,v,y
i=m.G0
b=i-16
m.G0=b
if l1!=0{goto c
}
d=0
d:if d==0{goto e
}
e= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(l0)+12)
if k!=0{goto f
}
v=Fn15573(m,e,9358418)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:f= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l0)+8)
if g!=0{goto h
}
y=Fn15573(m,f,9599013)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:h=1
i:m.G0=b+16
return h
c:d=l0
goto d
e:c=0
*_i32(a,uint32(b))=c
Fn15604(m,l1,c,115,c,9726295,b)
a=m.M
j=m.ExcPending
if j==0{h=c
goto i
}
a:return 0
f:l=Fn15573(m,e,9361075)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1)+16)
p= *_i32(a,uint32(l0)+12)
q=Fn15573(m,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1)+16)
t=Fn15573(m,s,9359020)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto g
h:Fn15574(m,f,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn15669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,e,b,j,k,g,l,n,o,h,p,q,r,f,s int32
var t,u,v,w,d int32
_=v
i=m.G0
c=i-16
m.G0=c
e= -1
b= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(b)+12)
if j!=0{d=e
goto b
}
k= *_i32(a,uint32(b)+20)
if k!=0{d=e
goto b
}
g=Fn15123(m,l1,1,c+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g!=0{goto c
}
o= *_i32(a,uint32(c)+12)
if o!=0{goto d
}
e: *_i32(a,uint32(l0))=l1
v=Fn15127(m,b,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
b:m.G0=c+16
return d
a:return 0
c:Fn15665(m,b,g,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=e
goto b
d:h=Fn15070(m,4000)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{t= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+12)=t
u= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=u
*_i32(a,uint32(b)+16)=h
goto e
}
q= *_i32(a,uint32(c)+12)
Fn15129(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+28)=2
f=0
Fn15147(m,f,f,f,7,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=e
goto b
}
func Fn15792(m*base.Module,l0 int32){a:=m.M
var d,k,l,e,n,b,f,o,g,p,c,h,q,r,s,i int32
var t,u,j,v,w,x,y,z,A int32
d= *_i32(a,uint32(l0)+4)
if d!=0{goto b
}
c:e= *_i32(a,uint32(l0)+8)
if e!=0{goto d
}
e:b= *_i32(a,uint32(l0)+16)
if b!=0{goto f
}
g:z= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:k= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
d:Fn15366(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:f= *_i32(a,uint32(b)+8)
if f!=0{goto h
}
i:g= *_i32(a,uint32(b)+36)
if g!=0{goto j
}
k:x= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
h:Fn15366(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto i
j:p= *_i32(a,uint32(b)+32)
if 0<p{goto l
}
j=g
m:v= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[v].(func(*base.Module,int32))(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto k
l:c=0
h=0
n:q= *_i32(a,uint32(b)+36)
r= *_i32(a,uint32(q+c))
Fn15793(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=h+1
t= *_i32(a,uint32(b)+32)
if i<t{c=c+4
h=i
goto n
}
u= *_i32(a,uint32(b)+36)
j=u
goto m
}
func Fn15802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var J,K,L,u,j,k,v,N,w,g,l,n,x,O,y,d int32
var z,o,p,A,P,B,h,q,r,C,Q,D,e,b,R,c int32
var S,s,t,E,T,F,f,G,H,U,V,I,W,X,i,Y int32
J=m.G0
K=m.G4
if J-K<65536{goto j
}
L=m.G0
m.G0=L-32
u=8850815
if l1==u{goto k
}
if l1==0{goto l
}
j=l1
k=u
m:v=int32(*_u8(a,uint32(j)))
N=int32(*_u8(a,uint32(k)))
if v!=N{goto n
}
w=1
if v!=0{j=j+w
k=k+w
goto m
}
g=1
e:if g!=0{goto o
}
z=8763907
if l1==z{goto p
}
if l1==0{goto q
}
o=l1
p=z
r:A=int32(*_u8(a,uint32(o)))
P=int32(*_u8(a,uint32(p)))
if A!=P{goto s
}
B=1
if A!=0{o=o+B
p=p+B
goto r
}
h=1
f:if h==0{goto t
}
if l2==l5{goto u
}
if l2==0{goto v
}
if l5==0{goto w
}
q=l2
r=l5
x:C=int32(*_u8(a,uint32(q)))
Q=int32(*_u8(a,uint32(r)))
if C!=Q{goto y
}
D=1
if C!=0{q=q+D
r=r+D
goto x
}
e=1
a:if e!=0{goto z
}
b=Fn15803(m,0,l2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c=Fn15803(m,0,l5)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if b==0{goto h
}
if c==0{goto h
}
if b==c{goto A
}
if b==0{goto B
}
if c==0{goto C
}
s=b
t=c
D:E=int32(*_u8(a,uint32(s)))
T=int32(*_u8(a,uint32(t)))
if E!=T{goto E
}
F=1
if E!=0{s=s+F
t=t+F
goto D
}
f=1
c:H=base.B2i32(f!=0)
F:U= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[U].(func(*base.Module,int32))(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
I=H
G:if c!=0{goto H
}
i:i=I
g:Y=m.G0
m.G0=Y+32
return i
j:base.Wasm_trap_unreachable()
for{}
k:g=1
goto e
l:g=0
goto e
n:g=0
goto e
o:if l2==l5{goto I
}
if l2==0{goto J
}
if l5==0{goto K
}
l=l2
n=l5
L:x=int32(*_u8(a,uint32(l)))
O=int32(*_u8(a,uint32(n)))
if x!=O{goto M
}
y=1
if x!=0{l=l+y
n=n+y
goto L
}
d=1
d:i=d
goto g
I:d=1
goto d
J:d=0
goto d
K:d=0
goto d
M:d=0
goto d
p:h=1
goto f
q:h=0
goto f
s:h=0
goto f
t:i= -1
goto g
u:e=1
goto a
v:e=0
goto a
w:e=0
goto a
y:e=0
goto a
z:i=1
goto g
b:return 0
h:G= -1
if b==0{I=G
goto G
}
H=G
goto F
A:f=1
goto c
B:f=0
goto c
C:f=0
goto c
E:f=0
goto c
H:W= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[W].(func(*base.Module,int32))(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto i
goto i
}
func Fn15887(m*base.Module,l0 int32){a:=m.M
var b,e,k,l,n,o,c,f,p,q,r,s,g,t,h,d int32
var i,u,v,j,w,x,y int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+20)
if c!=0{goto e
}
f:g= *_i32(a,uint32(l0)+24)
if g!=0{goto g
}
h:h= *_i32(a,uint32(l0)+28)
if h!=0{goto i
}
j:j= *_i32(a,uint32(l0)+8)
if j!=0{goto k
}
b:x= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:e= *_i32(a,uint32(b))
if e!=0{goto l
}
m:n= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
l:k= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[k].(func(*base.Module,int32))(m,e)
a=m.M
l=m.ExcPending
if l==0{goto m
}
a:return
e:f= *_i32(a,uint32(c))
if f!=0{goto n
}
o:r= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[r].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
n:p= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto o
g:Fn15165(m,g,10420)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:d=h
p:i= *_i32(a,uint32(d))
u= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{d=i
goto p
}
goto j
k:Fn15097(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn16027(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,c,i,j,b,k,l,n,d,o,p,e int32
f=0
g= *_i32(a,uint32(l1))
switch g-1{case 0:goto e
default:case 3:d=l1
goto a
}
f:if l1==l2{e=f
goto b
}
c=l1
c:if uint32(l3)<2{goto d
}
i=int32(*_u8(a,uint32(c)+48))
if i&2==0{goto d
}
return 1
b:return e
a:o=Fn16021(m,l0,d,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
e=o
goto b
e:h= *_i32(a,uint32(l1)+88)
if h!=45{d=l1
goto a
}
goto f
h:d=b
goto a
d:if l3&1==0{goto i
}
j=int32(*_u8(a,uint32(c)+48))
if j&4!=0{return 1
}
i:b= *_i32(a,uint32(c)+64)
if b==l2{e=f
goto b
}
k= *_i32(a,uint32(b))
switch k-1{case 0:goto j
default:case 4:c=b
goto c
}
n= *_i32(a,uint32(b)+88)
if n==45{c=b
goto c
}
goto h
j:l= *_i32(a,uint32(b)+88)
if l!=45{d=b
goto a
}
return 1
g:return 0
}
func Fn16047(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,j,b,k,c,l,n,o,p,d,e,f,q,r int32
var s,t,u int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[134]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if b==0{goto d
}
r= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(b))=r
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(l1)+112)=b
s= *_i32(a,uint32(l1)+184)
if s!=0{goto a
}
t= *_i32(a,uint32(l0))
if t!=24{goto a
}
*_i32(a,uint32(l1)+184)=1
a:u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:c=0
if l1!=0{goto e
}
d=c
e=c
f=0
f:Fn15147(m,e,f,d,17,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
e: *_i32(a,uint32(l1)+52)=2
l= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+56)=l+1
n= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l1)+4)
d=p
e=n
f=o
goto f
}
func Fn16058(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,c,j,k,d,l,n,e,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l0!=0{goto e
}
f:q=m.G0
m.G0=q+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l0
g:i= *_i32(a,uint32(b))
switch i-1{case 0,1,2,15,16,17,18,19,21,22,23,24,25,26,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,45:goto a
default:case 20,27:goto h
}
b:e= *_i32(a,uint32(b)+4)
o= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if e!=0{b=e
goto g
}
goto f
a:d= *_i32(a,uint32(b)+8)
if d==0{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto b
h:c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k==0{goto a
}
c:return
}
func Fn16334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,i,j,k,l,f,n,o,g,p,q,r,b,s,t,c int32
var u,v,h,w,x,y,z,A,d,B int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l0==0{d=e
goto c
}
l= *_i32(a,uint32(l0))
if l!=0{d=e
goto c
}
f=0
*(*int32)(unsafe.Add(a,_consts[42]))=f
n= *_i32(a,uint32(l0)+320)
if n==f{goto a
}
o= *_i32(a,uint32(l0))
if o!=0{goto a
}
g=l0+2708
p=Fn16669(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
r= *_i32(a,uint32(g)+52)
if r!=0{goto a
}
b=0
if l0==b{c=b
goto d
}
s= *_i32(a,uint32(l0))
if s!=0{c=b
goto d
}
t= *_i32(a,uint32(l0)+128)
c=t
d:if c!=0{goto a
}
Fn16897(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+320)=0
v= *_i32(a,uint32(l0)+328)
h=1
*_i32(a,uint32(l0)+328)=v+h
w= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(l0)+324)=w+h
a:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x)+76)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,23,l1,l2,l3)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=z
c:B=m.G0
m.G0=B+32
return d
e:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn16614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,n,o,g,p,c,d,h,q,e,i,r,j,k,l,s int32
var t,u,b int32
_=r
f=0
n= *_i32(a,uint32(l1)+12)
if n!=0{goto b
}
e=int32(*_u16(a,uint32(l1)+8))
if e==2055{b=128
goto a
}
i=0
r=base.B2i32(e==2056)
if e==2056{goto c
}
k= *_i32(a,uint32(l1)+24)
if k<9{b=i
goto a
}
l=k-9
s= *_i32(a,uint32(l0)+992)
if s<=l{b=i
goto a
}
t= *_i32(a,uint32(l0)+988)
u= *_i32(a,uint32(t+l*60)+40)
b=u
a:return b
b:o= *_i32(a,uint32(l1)+16)
g=o&255
if uint32(g)<=14{goto d
}
c=0
e:if c==0{b=f
goto a
}
d= *_i32(a,uint32(c))
h=Fn18082(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
if h<=0{b=f
goto a
}
if d!=4{goto g
}
return 39
d:p= *_i32(a,uint32(l0+g<<2)+840)
c=p
goto e
f:return 0
g:if d==64{goto h
}
if d!=114{goto i
}
return 67
h:return d
i:return h<<2
c:if e==2056{goto j
}
j=0
k:return j
j:j=224
goto k
}
func Fn16720(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,e,c,b,k,f,g,l,n,o,p,q,r,h,i,j int32
var s,t,u int32
if l2==0{goto c
}
d=l1
e=l2
c=l4
b=l5
d:k=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b+24))=k
f= *_i32(a,uint32(b))
g=f&7^3
*_i32(a,uint32(b+12))=g
l= *_i32(a,uint32(b+8))
n=Fn18862(m,c,f,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{j=1543
goto b
}
p= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=p+1
q=Fn18855(m,c,g,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto e
}
h=28
i=e-1
if i!=0{d=d+16
e=i
c=c+h
b=b+h
goto d
}
return 1
c:return 1
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9125522,j,8496784)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:j=1548
goto b
a:return 0
}
func Fn16749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,d,f,i,e,g,j,k,l,b int32
c=0
if l0==c{goto b
}
h= *_i32(a,uint32(l0)+2284)
if h==0{goto c
}
d= *_i32(a,uint32(l0)+2392)
if 30<uint32(d){b=c
goto a
}
f= *_i32(a,uint32(d*36)+uint32(_consts[140]))
i= *_i32(a,uint32(l0)+2396)
if i==1{goto d
}
if l1==0{b=c
goto a
}
j= *_i32(a,uint32(l0)+2572)
if j==0{b=c
goto a
}
if int32(1)<<(uint(d)%32)&2047017474!=0{b=2
goto a
}
k=Fn16748(m,l0,f&65535,d,l1)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
b=k
a:return b
b:return 2
c:return 2
d:if int32(1)<<(uint(d)%32)&100466173==0{goto f
}
e= *_i32(a,uint32(l0)+2388)
if 19<uint32(e){b=c
goto a
}
g=1
*_i32(a,uint32(l0)+2388)=e+g
*_u16(a,uint32(l0+e<<(uint(g)%32))+2348)=uint16(f)
return 2
f:return 2
e:return 0
}
func Fn17230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,o,d,e,p,q,b,r,s,f,t,u,g,v,h int32
var i,j,k,c,w int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
if l2==0{goto d
}
d=2147483647
if uint32(d)<=uint32(l2){goto e
}
e=l2
f:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+20)
b=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=s& -129
if b==0{goto g
}
i=0
if i<b{goto h
}
j=i
i: *_i32(a,uint32(l3))=j
if 0<=b{goto j
}
k=b
k:c=k
a:w=m.G0
m.G0=w+32
return c
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l3))=0
c=1
goto a
e:e=d
goto f
b:return 0
g:f=0
t=Fn17205(m,l0,2,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=v|128
h=0
*_i32(a,uint32(l3))=h
c=h
goto a
}
g=0
*_i32(a,uint32(l3))=g
c=g
goto a
h:j=b
goto i
j:k=1
goto k
}
func Fn17244(m*base.Module,l0 int32)int32{a:=m.M
var e,b,i,j,h,k,l,f,c,n,o,p,d,q,r,s int32
var g int32
e=0
if l0==e{g=e
goto b
}
b= *_i32(a,uint32(l0)+40)
if b==0{g=e
goto b
}
i= *_i32(a,uint32(b)+4)
Fn18829(m,i,9124117,48)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
h=0
*_i32(a,uint32(b)+12)=h
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(l0)+20)=h
k= *_i32(a,uint32(b)+36)
Fn17193(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b))
if f==0{goto c
}
c= *_i32(a,uint32(f)+40)
n= *_i32(a,uint32(c))
if n!=l0{goto c
}
o= *_i32(a,uint32(c)+4)
Fn18829(m,o,9124117,48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
*_i32(a,uint32(b))=d
*_i32(a,uint32(c)+12)=d
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(f)+20)=d
*_i32(a,uint32(c))=d
c:q= *_i32(a,uint32(b)+40)
Fn19031(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,b,9124117,334)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=1
b:return g
a:return 0
}
func Fn17395(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,d,g,s,t,h,u,e,i,v,w,j int64
var a,k,l,c,n,o,p,q,r int32
f=0
if l1==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if a<=0{goto b
}
d=base.I64_extend_i32_u(l1)
k= *(*int32)(unsafe.Add(b,uint32(l0)))
if a!=1{goto c
}
r=a
i=f
d:v=int64(*(*uint32)(unsafe.Add(b,uint32(k+r<<2-4))))
w=base.I64_rem_u_s(v|i<<32,d)
j=w
e:return base.I32_wrap_i64(j)
a:return-1
b:return 0
c:l=a&2147483646
c=a<<2+k-8
n=a
g=f
f:s=int64(*(*uint32)(unsafe.Add(b,uint32(c))))
t=int64(*(*uint32)(unsafe.Add(b,uint32(c+4))))
h=32
u=base.I64_rem_u_s(t|g<<(uint(h)%64),d)
e=base.I64_rem_u_s(s|u<<(uint(h)%64),d)
o=2
p=n-o
q=l-o
if q!=0{l=q
c=c-8
n=p
g=e
goto f
}
if a&1==0{j=e
goto e
}
r=p
i=e
goto d
}
func Fn17530(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,c,w int32
d= *_i32(a,uint32(l0))
b=Fn19065(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b<=204{goto b
}
if b==205{goto c
}
if b==786{goto d
}
if b==1059{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+12)
return g
}
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133598,337,8915835)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn17930(m,46,152,c,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
d:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+12)
return t
c:q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+20)
return r
f:o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(o)+4)
return p
g:l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l)+8)
return n
h:j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(j)+12)
return k
i:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+8)
return i
a:return 0
b:switch b-22{case 0:goto i
case 1:goto h
default:goto e
case 3:goto g
case 4:goto f
}
}
func Fn17591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,d,k,l,n,e,o,p,b,f,g,h,q,r,c int32
if l0==0{goto d
}
if l1==0{goto e
}
p=m.G0
b=p-16
m.G0=b
if l0==0{goto b
}
if l1==0{goto b
}
*_i32(a,uint32(b)+4)=l1
f=0
*_i32(a,uint32(b)+8)=f
g= *_i32(a,uint32(l0)+8)
if g!=0{goto f
}
b:c=0
c:m.G0=b+16
return c
d:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134044,289,8722612)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,14,105,d,d)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134044,294,8722612)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,14,107,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
f:h=Fn18716(m,g,b+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h==0{c=f
goto c
}
r= *_i32(a,uint32(h)+8)
c=r
goto c
}
func Fn17749(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,c,k,d,b,l,n,o,e,p,f,q,r,s,t int32
var g,u,v,h int32
if l2<0{goto c
}
d= *_i32(a,uint32(l0)+16)
if d!=0{f=d
goto b
}
b=Fn17309(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+16)=b
if b!=0{f=b
goto b
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118823,978,8438108)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,16,524291,e,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118823,972,8438108)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,16,524550,c,c)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
b:q=Fn17317(m,l1,l2,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{v= *_i32(a,uint32(l0)+52)
h=1
*_i32(a,uint32(l0)+52)=v+h
return h
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9118823,982,8438108)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,16,524291,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
}
func Fn17775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,l,n,e,o,p,f,g,q,r,h,s int32
var t,u,b,v int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+100)
if d==0{goto f
}
p= *_i32(a,uint32(l1))
if p==c{goto g
}
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134136,1036,8873662)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn17930(m,16,101,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
d:v=m.G0
m.G0=v+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134136,1032,8873662)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
o=m.ExcPending
if o==0{b=0
goto d
}
a:return 0
b:t=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto d
g:f= *_i32(a,uint32(l0)+16)
if f==0{goto b
}
g= *_i32(a,uint32(l1)+4)
if g==0{goto b
}
if f==g{goto b
}
goto c
goto c
}
func Fn17777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,c,d,l,n,e,o,p,f,g,q,r,h,s int32
var t,u,b,v int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+96)
if d==0{goto f
}
p= *_i32(a,uint32(l1))
if p==c{goto g
}
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134136,1015,8397014)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn17930(m,16,101,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
d:v=m.G0
m.G0=v+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134136,1011,8397014)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
o=m.ExcPending
if o==0{b=0
goto d
}
a:return 0
b:t=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto d
g:f= *_i32(a,uint32(l0)+16)
if f==0{goto b
}
g= *_i32(a,uint32(l1)+4)
if g==0{goto b
}
if f==g{goto b
}
goto c
goto c
}
func Fn17816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,A,B,h,C,b,q,D,e,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,r,S,d,s,T,t,i,U,f,u int32
var g,j,k,v,w,V,W,l,n,o,x,X,Y,p,Z,aa int32
var y,z,ab int32
c=0
A= *_i32(a,uint32(l0)+80)
if A==c{goto g
}
if l3!=0{b=l3
q=c
goto c
}
B= *_i32(a,uint32(l0)+104)
h=Fn17283(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h!=0{b=h
q=h
goto c
}
return 0
g:return 0
c:Fn17286(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=Fn17288(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e==0{d=c
goto b
}
F=Fn17316(m,e,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{d=c
goto b
}
H= *_i32(a,uint32(l0)+40)
I=Fn17351(m,e,H,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{d=c
goto b
}
K= *_i32(a,uint32(l0)+40)
L= *_i32(a,uint32(l0)+80)
N=Fn17299(m,l1,l2,e,K,b,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{d=c
goto b
}
P= *_i32(a,uint32(l1)+4)
if base.B2i32(P==0)==0{goto h
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9121321,255,8437716)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=0
Fn17930(m,16,165,r,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=c
b:if b!=0{goto i
}
d:Fn17285(m,q)
a=m.M
ab=m.ExcPending
if ab==0{return d
}
a:return 0
h:d=1
goto b
i:s= *_i32(a,uint32(b)+36)
if s!=0{goto j
}
T= *_i32(a,uint32(b)+24)
t=T-1
*_i32(a,uint32(b)+24)=t
i= *_i32(a,uint32(b)+32)
U= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(U+t<<2))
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
V= *_i32(a,uint32(b)+4)
W= *_i32(a,uint32(V)+320)
*_i32(a,uint32(b)+4)=W
l=w
n=15
f:if i==f+j{goto e
}
o=n
x=l
k:if o==0{goto l
}
p=o-1
m:if p!=0{goto n
}
Z= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(Z)+320)
*_i32(a,uint32(b)+4)=aa
y=15
o:z=x-2
if z!=0{o=y
x=z
goto k
}
e: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=f
goto d
j: *_i32(a,uint32(b)+36)=s-1
goto d
l:X= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(X)+320)
*_i32(a,uint32(b)+4)=Y
p=15
goto m
n:y=p-1
goto o
}
func Fn17823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,i,j,k,l,n,f,o,p,q,b,r,s,c,g,t int32
var u,v,w,x,y,h,z,d,A int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l0==0{goto b
}
if l1==0{goto b
}
if l2!=0{goto f
}
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9120988,160,8637515)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,16,134,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17285(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
c:A=m.G0
m.G0=A+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:if l3!=0{c=l3
g=e
goto d
}
q= *_i32(a,uint32(l0)+104)
b=Fn17281(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{c=b
g=b
goto d
}
Fn17285(m,0)
a=m.M
s=m.ExcPending
if s==0{d=0
goto c
}
a:return 0
d:t=Fn17391(m,l1,l2,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto g
}
h=e
h:Fn17285(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=h
goto c
g:v= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(l0)+88)
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l1,v,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=base.B2i32(x!=0)
goto h
}
func Fn17956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,h,i,j,c,k,l,n,f,g,o,p,d,q,r,s int32
var t,b int32
e= -1
h=Fn17955(m,l0,0,l2,l4,l5)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<=0{b=e
goto b
}
j= *_i32(a,uint32(l2))
c=Fn18826(m,j,9124327,297)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1))=c
if c==0{b=e
goto b
}
l=Fn17955(m,l0,c,l2,l4,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{goto c
}
f= *_i32(a,uint32(l2))
if f==0{goto c
}
g=1
if l3==0{b=g
goto b
}
if l3==f{b=g
goto b
}
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9124327,302,9107835)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,6,524294,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l2))
Fn18831(m,r,s,9124327,303)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1))=0
b=d
b:return b
a:return 0
}
func Fn18414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,i,j,k,l,n,o,e,p,f,q,r,g,s,h,t int32
var u,v,w,b,c,x int32
d=0
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l0==0{b=d
goto b
}
l= *_i32(a,uint32(l0))
if l!=4096{goto e
}
f= *_i32(a,uint32(l0)+24)
if f==0{goto f
}
if l3!=0{goto g
}
h=l1
h:if h!=0{b=d
goto b
}
t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(t)+28)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,l1,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
b:c=b
c:x=m.G0
m.G0=x+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9126581,234,8893263)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,6,151,e,e)
a=m.M
p=m.ExcPending
if p==0{c= -1
goto c
}
a:return 0
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9126581,239,8893263)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,6,150,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= -2
goto c
g:h=0
goto h
}
func Fn18859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,e,h,i,b,j,k,f,l,n,o,p,d int32
c=0
g=m.G0
e=g-16
m.G0=e
h= *_i32(a,uint32(l0)+20)
if h==c{d=c
goto a
}
if l1!=0{goto c
}
d:b=Fn18827(m,20,9122434,380)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{d=c
goto a
}
*_i32(a,uint32(b)+8)=l1
k= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=k
*_i32(a,uint32(l0)+20)=b
f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=f+l1
if l1==0{goto e
}
*_i32(a,uint32(b)+4)=f
l=Fn18856(m,l0,l1,e+12)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{d=c
goto a
}
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=o+l1
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=p+l1
f:d=1
a:m.G0=e+16
return d
c:i=int32(*_u8(a,uint32(l0)+24))
if i&1!=0{d=c
goto a
}
goto d
b:return 0
e: *_i32(a,uint32(b)+4)=0
goto f
}
func Fn18928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,n,b,o,p,q,r,s,h,e,f,t,i,j,u,v int32
var k,w,l,x,y,d,z,g int32
c=0
n=m.G0
b=n-32
m.G0=b
if l2==c{goto e
}
q= *_i32(a,uint32(l3))
r=Fn18862(m,b+4,l2,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{g=c
goto c
}
f:h=l0
e=l1
g:f= *_i32(a,uint32(e))
t= *_i32(a,uint32(f)+4)
if t!=5{d=c
goto b
}
i= *_i32(a,uint32(f)+8)
if i==0{goto d
}
j= *_i32(a,uint32(f)+12)
if j==0{goto d
}
u=Fn18872(m,b+4,i,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{d=c
goto b
}
d:k=h-1
if k!=0{h=k
e=e+4
goto g
}
if l3==0{goto h
}
w= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(l3))=w
l=1
i:if l==0{d=c
goto b
}
x=Fn18868(m,b+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=base.B2i32(x!=0)
b:Fn18876(m,b+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=d
c:m.G0=b+32
return g
e:o=Fn18865(m,b+4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto f
}
g=c
goto c
a:return 0
h:l=0
goto i
}
func Fn19232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,v,w,x,e,q,r,y,z,f,g,A,i,s,t,j int32
var h,B,c,C,k,D,E,F,G,H,I,l,d int32
var n,J,u,o,p int64
b=0
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
e=x-32
m.G0=e
if l0==0{d=b
goto a
}
if l2<=0{d=b
goto a
}
if l3==0{d=b
goto a
}
q= *_i32(a,uint32(l0)+4)
if q==0{d=b
goto a
}
r=q+l2&3<<4
y= *_i32(a,uint32(r)+4)
z= *_i32(a,uint32(y))
if base.B2i32(z==1)==0{d=b
goto a
}
f= *_i32(a,uint32(r))
n=base.I64_extend_i32_u(l2)
g=0
if f==g{c=g
goto b
}
A= *_i32(a,uint32(f)+16)
if A==0{c=g
goto b
}
J= *_i64(a,uint32(f)+8)
if uint64(J)<uint64(n){c=g
goto b
}
i= *_i32(a,uint32(f)+20)
if i==0{h=i
goto c
}
s= *_i32(a,uint32(f))
if s<2{h=i
goto c
}
u=base.I64_extend_i32_u(s)
t=i
o=u
p=u<<2-4
g:j= *_i32(a,uint32(t+base.I32_wrap_i64(int64(uint64(n)>>(uint(p)%64)))&15<<2))
if j==0{h=j
goto c
}
if 2<uint64(o){t=j
o=o-1
p=p-4
goto g
}
h=j
c:if h==0{c=g
goto b
}
B= *_i32(a,uint32(h+base.I32_wrap_i64(n)&15<<2))
c=B
b:if c==0{l=b
goto d
}
*_i32(a,uint32(e)+8)=l1
*_i32(a,uint32(e)+12)=l3
C= *_i32(a,uint32(c)+8)
k=Fn18716(m,C,e+8)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
if k==0{l=b
goto d
}
E= *_i32(a,uint32(k)+8)
F= *_i32(a,uint32(k)+12)
G=m.T0[F].(func(*base.Module,int32)int32)(m,E)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
if G==0{l=b
goto d
}
I= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l4))=I
l=1
d:d=l
a:m.G0=e+32
return d
f:base.Wasm_trap_unreachable()
for{}
e:return 0
}
func Fn19454(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,b,j,k,e,l,f,n,o,p,g,h,q,r,s int32
var d int32
c=0
i=m.G0
b=i-16
m.G0=b
if l0==c{goto d
}
if 0<=l1{goto e
}
b:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9128290,501,8508178)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,15,524550,9093279,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=c
c:m.G0=b+16
return d
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9128290,497,8508178)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
l=m.ExcPending
if l==0{d=c
goto c
}
a:return 0
f:g=2
h=l1<<(uint(g)%32)
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(h+q))=l2
*_i32(a,uint32(l0)+8)=base.B2i32(uint32(f)<uint32(g))
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r+h))
d=s
goto c
e:f= *_i32(a,uint32(l0))
if l1<f{goto f
}
goto b
goto b
}
func Fn19714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,c,o,p,i,j,b,q,h,d,r,s,t,e int32
var f,u,v,w,g int32
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
c=n-32
m.G0=c
o=Fn19715(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{g= -1
goto b
}
if l1== -1{g=1
goto b
}
i=l1-1
if 10<=uint32(i){goto g
}
f=i*28+27911664
d:u= *_i32(a,uint32(f)+12)
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,f,l0,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:m.G0=c+32
return g
f:base.Wasm_trap_unreachable()
for{}
a:return 0
h:if 2147483637<uint32(b){f=0
goto d
}
h= *(*int32)(unsafe.Add(a,_consts[141]))
d=0
if h==d{e=d
goto c
}
if b<0{e=d
goto c
}
r= *_i32(a,uint32(h))
if r<=b{e=d
goto c
}
s= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(s+b<<2))
e=t
c:f=e
goto d
g:j= *(*int32)(unsafe.Add(a,_consts[141]))
if j!=0{goto i
}
e:g= -1
goto b
i: *_i32(a,uint32(c)+4)=l1
b=Fn19446(m,j,c+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if 0<=b{goto h
}
goto e
goto e
}
func Fn19803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,h,i,p,q,d,r,s,t,g,u,v,w,j int32
var c,x,y,z,A,e,B,C,D,f,E,F,k,G,l int32
_,_,_,_,_=p,u,x,z,E
n=m.G0
b=n-32
m.G0=b
if l1==0{goto e
}
o= *_i32(a,uint32(l1))
h=o
f:if h<=0{goto c
}
*_i32(a,uint32(b)+20)=9844351
i=l2+2
*_i32(a,uint32(b)+16)=i
p=Fn17237(m,l0,8605332,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=0
if l1==d{g=d
goto d
}
r= *_i32(a,uint32(l1))
if r<=d{g=d
goto d
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(s+0))
g=t
d:u=Fn19745(m,l0,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l1==0{goto g
}
w= *_i32(a,uint32(l1))
j=w
h:if j<2{goto c
}
c=1
i:x=Fn17213(m,l0,9843598)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=i
z=Fn17237(m,l0,8605332,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=0
if l1==e{f=e
goto b
}
if c<0{f=e
goto b
}
B= *_i32(a,uint32(l1))
if B<=c{f=e
goto b
}
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(C+c<<2))
f=D
b:E=Fn19745(m,l0,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=c+1
if l1==0{goto j
}
G= *_i32(a,uint32(l1))
l=G
k:if k<l{c=k
goto i
}
c:m.G0=b+32
return 1
e:h= -1
goto f
a:return 0
g:j= -1
goto h
j:l= -1
goto k
}
func Fn19817(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,w,x,y,z,A,b,B,c,k,l,n,d,e int32
var f,o,p,q,g,r,h,i,s,j int32
if l1==0{goto f
}
if l0==0{goto g
}
t= *_i32(a,uint32(l0)+12)
if t!=0{goto h
}
i:v=Fn19981(m,l0,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto b
}
return-2
f:return base.B2i32(l0!=0)
g:return-1
b:x= *_i32(a,uint32(l1)+12)
if x!=0{goto j
}
k:z=Fn19981(m,l1,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if 0<=z{goto c
}
return-2
h:u= *_i32(a,uint32(l0)+4)
if u==0{goto b
}
goto i
a:return 0
c:b= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l1)+16)
c=b-B
if c|b==0{goto l
}
if c==0{goto m
}
i=c
n:s=0
j=base.B2i32(s<i)-base.B2i32(i<s)
d:return j
j:y= *_i32(a,uint32(l1)+4)
if y==0{goto c
}
goto k
l:return 0
m:k= -2
l= *_i32(a,uint32(l0)+12)
if l==0{j=k
goto d
}
n= *_i32(a,uint32(l1)+12)
if n==0{j=k
goto d
}
d=0
if b==d{h=d
goto e
}
e=l
f=n
o=b
o:p=int32(*_u8(a,uint32(e)))
q=int32(*_u8(a,uint32(f)))
if p==q{goto p
}
h=p-q
e:i=h
goto n
p:g=1
r=o-g
if r!=0{e=e+g
f=f+g
o=r
goto o
}
h=d
goto e
}
func Fn19826(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,q,f,g,h,c,d,r,s,t,e,l,b,u,v,w int32
var n,x,o,y,z,i,p,j int32
k=0
if l1==k{goto e
}
q= *_i32(a,uint32(l1))
f=q
f:if f<=0{j=1
goto b
}
g=f-1
h=k
g:if l2&2!=0{goto h
}
c=h
i:d=0
if l1==d{e=d
goto c
}
if c<0{e=d
goto c
}
r= *_i32(a,uint32(l1))
if r<=c{e=d
goto c
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(s+c<<2))
e=t
c:l= *_i32(a,uint32(l0))
if l!=0{o=l
goto d
}
b=Fn19435(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=0{goto j
}
k: *_i32(a,uint32(l0))=b
if b!=0{o=b
goto d
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9124805,184,8436195)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n=0
Fn17930(m,11,524303,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
b:return j
e:f= -1
goto f
l:j=0
goto b
h:c=g
goto i
d:y=Fn19824(m,o,e,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto m
}
goto l
a:return 0
j: *_i32(a,uint32(b)+24)=12216
goto k
m:i=1
p=g-i
if p== -1{j=i
goto b
}
g=p
h=h+i
goto g
}
func Fn20419(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,i,b,j,c,f,k,g,l,n,o,p,q,r,s int32
var d int32
var t,u int64
e=0
if l2!=13{d=e
goto a
}
t= *_i64(a,uint32(l1)+5)
*_i64(a,uint32(l0)+649)=t
u= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+644)=u
h=int32(*_u8(a,uint32(l1)+12))
i=int32(*_u8(a,uint32(l1)+11))
b=h|i<<8
j=int32(*_u8(a,uint32(l0)+80))
if j&2==0{goto b
}
g=b
c: *_i32(a,uint32(l0)+688)=g
l= *_i32(a,uint32(l0)+616)
*_i32(a,uint32(l0)+292)=l
n= *_i32(a,uint32(l0)+644)
o= *_i32(a,uint32(l0)+620)
*_i32(a,uint32(l0)+296)=n^o
p= *_i32(a,uint32(l0)+648)
q= *_i32(a,uint32(l0)+624)
*_i32(a,uint32(l0)+300)=p^q
r=int32(*_u8(a,uint32(l0)+680))
s=r&253
*_u8(a,uint32(l0)+680)=uint8(s)
d=16
a:return d
b:if uint32(b)<16{d=e
goto a
}
c=b-16
f=8
k=c<<(uint(f)%32)|int32(uint32(c&65280)>>(uint(f)%32))
*_u16(a,uint32(l0)+655)=uint16(k)
g=c
goto c
}
func Fn20911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,g,f,j,b,e,d int32
var k,l,n,o,p,q,r,s int64
c=0
if l2==c{d=c
goto a
}
h= *_i32(a,uint32(l2)+32)
if h!=0{d=c
goto a
}
if l1!=64{d=c
goto a
}
i= *_i32(a,uint32(l2)+48)
if i!=0{d=c
goto a
}
g= *_i32(a,uint32(l2)+120)
if g==0{goto b
}
b=g
c: *_i32(a,uint32(l2)+44)=b
*_i32(a,uint32(l2)+48)=b+32
k= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+56)=k
l= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+48)=l
n= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+40)=n
o= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+32)=o
e= *_i32(a,uint32(l2)+44)
p= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(e)+8)=p
q= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(e)+16)=q
r= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(e)+24)=r
s= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(e))=s
d=l2
a:return d
b:f=Fn18826(m,64,9126479,1833)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(l2)+120)=f
if f==0{d=c
goto a
}
b=f
goto c
d:return 0
}
func Fn21519(m*base.Module,l0 int32){a:=m.M
var b,f,g,c,h,i,d,j,k,e,l,n,o,p,q,r int32
var s,t,u int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+8)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+16)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+24)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+32)
if e!=0{goto k
}
b:o= *_i32(a,uint32(l0)+92)
Fn17981(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+96)
Fn18470(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+100)
Fn18829(m,s,9135325,1007)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.MemoryFill(m,l0,int32(0),int32(104))
Fn18829(m,l0,9135325,1011)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:f= *_i32(a,uint32(l0)+12)
Fn18831(m,b,f,9135325,993)
a=m.M
g=m.ExcPending
if g==0{goto f
}
a:return
g:h= *_i32(a,uint32(l0)+20)
Fn18831(m,c,h,9135325,996)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto h
i:j= *_i32(a,uint32(l0)+28)
Fn18831(m,d,j,9135325,999)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto j
k:l= *_i32(a,uint32(l0)+36)
Fn18831(m,e,l,9135325,1002)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn21531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,c,k,d,e,l,h,n,o,p,q,r,s,f,t int32
var g int32
var i,u,v int64
j=m.G0
b=j-80
m.G0=b
if l2==0{goto d
}
*_i32(a,uint32(b)+76)=l2
c=Fn17984(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto e
}
d=b+32
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+76
*_i32(a,uint32(d)+4)=2
*_i32(a,uint32(d))=8872313
e=b+12
*_i32(a,uint32(e)+16)=0
i=0
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=l
u= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=u
v= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=v
h=0
n=Fn17987(m,c,l0,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=1{f=h
goto b
}
p=Fn17992(m,c,l3,64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=1{f=h
goto b
}
r=Fn17994(m,c,l1,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=base.B2i32(r==1)
b:Fn17985(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=f
c:m.G0=b+80
return g
d:g=0
goto c
a:return 0
e:g=0
goto c
}
func Fn21567(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b,c int64
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+8)
Fn18459(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+36)
Fn18831(m,g,h,9130889,158)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+28)
Fn18831(m,j,k,9130889,159)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+20)
Fn18831(m,n,o,9130889,160)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+44)
Fn18831(m,q,r,9130889,161)
a=m.M
s=m.ExcPending
if s==0{b=0
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+4)=b
c=4294967296
*_i64(a,uint32(l0)+44)=c
*_i32(a,uint32(l0))=d
*_i64(a,uint32(l0)+52)=c
*_i32(a,uint32(l0)+12)=32
return
}
a:return
}
func Fn21664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,d,j,k,l,n,o,p,q,r,s,t,e,u,f int32
var v,w,g,x,h,y,z,A,B,b int32
c=0
i=m.G0
d=i-16
m.G0=d
if c<=l1{goto c
}
d:l=Fn18869(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{b=c
goto a
}
o=Fn18872(m,l0,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{b=c
goto a
}
q=Fn18860(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{b=c
goto a
}
s=Fn18870(m,l0,4,1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{b=c
goto a
}
if l1<0{goto e
}
e=d+12
if e==0{goto f
}
u= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e))=u
f=1
g:if f==0{b=c
goto a
}
v=Fn18860(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{b=c
goto a
}
g=d+8
if g==0{goto h
}
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(g))=x
h=1
i:if h==0{b=c
goto a
}
y= *_i32(a,uint32(d)+12)
z= *_i32(a,uint32(d)+8)
if y==z{b=1
goto a
}
A=Fn18870(m,l0,base.I64_extend_i32_u(l1|160),1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=base.B2i32(A!=0)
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
goto d
b:return 0
e:b=1
goto a
f:f=0
goto g
h:h=0
goto i
}
func Fn21672(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
c= *_i32(a,uint32(l0))
b=l0+4
Fn20067(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
Fn18831(m,e,f,9131015,367)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+24)
Fn18831(m,h,i,9131015,368)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l= *_i32(a,uint32(l0)+44)
Fn18831(m,k,l,9131015,369)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(l0)+48)
Fn18831(m,o,p,9131015,370)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+36)
s= *_i32(a,uint32(l0)+52)
Fn18831(m,r,s,9131015,371)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+40)
v= *_i32(a,uint32(l0)+56)
Fn18831(m,u,v,9131015,372)
a=m.M
w=m.ExcPending
if w==0{base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(l0)+72)=1
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,z,c,A,B,n,C,D,o,E,d,F,p,j,g,G int32
var f,q,r,s,H,I,k,l,t,u,v,w,x,h,i,J int32
var K,y,L,N,O,e int32
_=F
b=0
z=m.G0
c=z-16
m.G0=c
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+8)=b
if l0==b{e=b
goto b
}
if l1==0{e=b
goto b
}
A=Fn20075(m,l1,l3,c+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{e=b
goto b
}
n= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=n+1
if base.B2i32(0<n)==0{e=b
goto b
}
C= *_i32(a,uint32(l0)+4)
Fn19369(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+4)=l1
o=c+12
if o!=0{goto f
}
g:d= *_i32(a,uint32(c)+12)
if d!=0{goto h
}
i:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9126541,167,8499211)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
y=0
Fn17930(m,57,158,y,y)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=b
b:m.G0=c+16
return e
a:return 0
f:E= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(o))=E
goto g
j:N=Fn21734(m,l0,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=N
goto b
h:F=24142280
if d==0{goto k
}
j= *_i32(a,uint32(d)+12)
if j!=0{goto l
}
g=1
m:G= *(*int32)(unsafe.Add(a,_consts[142]))
if j!=G{h=g
goto c
}
f= *_i32(a,uint32(d)+4)
q= *(*int32)(unsafe.Add(a,_consts[143]))
if q<f{h=g
goto c
}
if j!=0{goto n
}
r= -1
o:if f<q{goto e
}
if f<=0{goto p
}
s=f<<2-4
H= *_i32(a,uint32(d))
I= *(*int32)(unsafe.Add(a,_consts[144]))
k=s+H
l=I+s
t=f+1
q:u= *_i32(a,uint32(k))
v= *_i32(a,uint32(l))
if uint32(v)<uint32(u){h=g
goto c
}
if uint32(u)<uint32(v){goto e
}
w=4
x=t-1
if 2<=x{k=k-w
l=l-w
t=x
goto q
}
i=0
d:if 0<i{goto j
}
goto i
k:if d!=0{goto r
}
p=1
s:i=p
goto d
r:p= -1
goto s
l:g= -1
goto m
c:i=h
goto d
n:r=1
goto o
e:h=r
goto c
p:i=0
goto d
}
func Fn21759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,i,j,k,b,l,f,g,n,h,o,p,e,q,r,s int32
var t,c,u,d,v int32
a=0
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
m.G0=k-32
if l1&7==0{d=a
goto c
}
if l0==0{d=a
goto c
}
b=Fn18877(m)
l=m.ExcPending
if l!=0{goto a
}
if b==0{d=a
goto c
}
if l1&132!=0{goto g
}
if l1&3==0{goto d
}
e:h=0
o=Fn18183(m,l0,b,h,h,l1&1)
p=m.ExcPending
if p!=0{goto a
}
if o==0{c=a
goto b
}
d:e=Fn18887(m,b)
q=m.ExcPending
if q!=0{goto a
}
if e==0{c=a
goto b
}
r=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,e,l3)
s=m.ExcPending
if s!=0{goto a
}
Fn18936(m,e)
t=m.ExcPending
if t!=0{goto a
}
c=r
b:Fn18878(m,b)
u=m.ExcPending
if u!=0{goto a
}
d=c
c:v=m.G0
m.G0=v+32
return d
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:f=0
g=Fn18182(m,l0,b,f,f)
n=m.ExcPending
if n!=0{goto a
}
if l1&3!=0{goto h
}
if g==0{c=a
goto b
}
goto d
h:if g==0{c=a
goto b
}
goto e
goto e
}
func Fn22079(m*base.Module,l0 int32)int32{a:=m.M
var e,o,b,i,c,f,g,j,p,k,d,l,n,q,r,s int32
var t,u,h int32
e=0
o=m.G0
b=o-16
m.G0=b
if l0==e{goto a
}
i= *_i32(a,uint32(l0))
if i==0{goto a
}
c=l0
f=i
g=e
j=e
d:p=Fn37990(m,8872313,f)
a=m.M
if p!=0{goto e
}
if g!=0{goto f
}
k=c
d=c
g:l=c+20
n= *_i32(a,uint32(l))
if n!=0{c=l
f=n
g=k
j=d
goto d
}
if d==0{goto a
}
q=Fn18902(m,d,16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
h=0
c:m.G0=b+16
return h
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9109143,38,8676226)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=f
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
h=0
goto c
a:h=1
goto c
e:k=g
d=j
goto g
b:return 0
}
func Fn22113(m*base.Module,l0 int32)int32{a:=m.M
var e,o,b,i,c,f,g,j,p,k,d,l,n,q,r,s int32
var t,u,h int32
e=0
o=m.G0
b=o-16
m.G0=b
if l0==e{goto a
}
i= *_i32(a,uint32(l0))
if i==0{goto a
}
c=l0
f=i
g=e
j=e
d:p=Fn37990(m,8872313,f)
a=m.M
if p!=0{goto e
}
if g!=0{goto f
}
k=c
d=c
g:l=c+20
n= *_i32(a,uint32(l))
if n!=0{c=l
f=n
g=k
j=d
goto d
}
if d==0{goto a
}
q=Fn18902(m,d,16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
h=0
c:m.G0=b+16
return h
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9109233,38,8676327)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=f
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
h=0
goto c
a:h=1
goto c
e:k=g
d=j
goto g
b:return 0
}
func Fn22116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b int64
var e,f,g,c int32
d= *_i64(a,uint32(l1))
b= *_i64(a,uint32(l1)+8)
if l3!=0{e=l3
}else{e=4
}
*_i32(a,uint32(l0)+52)=e
if l2!=0{f=l2
}else{f=2
}
*_i32(a,uint32(l0)+48)=f
*_i32(a,uint32(l0)+40)=0
*_i64(a,uint32(l0))=0
g= *_i32(a,uint32(l0)+44)
if g!=0{c=g
}else{c=16
}
*_i32(a,uint32(l0)+44)=c
*_i64(a,uint32(l0)+32)=b^8387220255154660723
*_i64(a,uint32(l0)+24)=d^7816392313619706465
*_i64(a,uint32(l0)+16)=b^7237128888997146477
*_i64(a,uint32(l0)+8)=d^8317987319222330741
if c==16{*_i64(a,uint32(l0)+16)=b^7237128888997146499
}else{}
return 1
}
func Fn22127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,k,c,h,i,e,b,d,l,n,o,p,q,r,s,j int32
var t,f int32
g=0
k=m.G0
c=k-16
m.G0=c
*_i32(a,uint32(c)+12)=l0
h=int32(uint32(l2+7)>>3)
if uint32(l3)<uint32(h){goto c
}
i=l3
d:if l2<0{goto e
}
e=i
f:if uint32(e)<uint32(l4){goto g
}
b=l4
h:d=Fn18826(m,b,9130260,161)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d==0{f=g
goto b
}
n= *_i32(a,uint32(l0)+64)
o=Fn22128(m,l0,d,b,n,l5,c+12,4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto i
}
*_i32(a,uint32(l1))=d
f=b
b:m.G0=c+16
return f
c:i=h
goto d
e:e=l3
goto f
g:b=e
goto h
a:return 0
i:Fn18836(m,d,b,9130260,177)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9130260,178,9072150)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=0
Fn17930(m,57,191,j,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=g
goto b
}
func Fn22301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,b,k,c,f,l,n,o,p,q,r,s,t,g,h int32
var u,v,w,d int32
var i,x,y int64
e=0
j=m.G0
b=j-80
m.G0=b
k= *_i32(a,uint32(l0)+12)
if k==32768{goto c
}
g= *_i32(a,uint32(l0)+340)
if l4!=g{goto d
}
h=0
e:if h!=0{d=e
goto a
}
u= *_i32(a,uint32(l0)+8)
v=Fn17808(m,l3,l4,l1,l2,u)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
d=v
a:m.G0=b+80
return d
c:c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8909969
f=b+12
*_i32(a,uint32(f)+16)=0
i=0
*_i64(a,uint32(f)+8)=i
*_i64(a,uint32(f))=i
l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=l
x= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=x
y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=y
n=Fn22302(m,l0,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=e
goto a
}
p= *_i32(a,uint32(l0)+336)
q=Fn17992(m,p,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<=0{d=e
goto a
}
s=Fn22303(m,l0)
a=m.M
t=m.ExcPending
if t==0{d=s
goto a
}
b:return 0
d:h=g
goto e
}
func Fn22458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,k,h,i,j,d,l,n,o,p,q,r,s,e,f,t int32
var u,g,v,b int32
c=1
k= *_i32(a,uint32(l0)+84)
switch k-3{case 0:goto e
default:b=c
case 2:goto f
case 3:goto g
}
a:return b
c:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn17929(m,9129927,f,8859004)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=0
Fn17930(m,57,e,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=g
goto a
g:l= *_i32(a,uint32(l0)+152)
if l== -1{b=c
goto a
}
if l1!=0{goto h
}
i:if l2==0{b=c
goto a
}
q= *_i32(a,uint32(l0)+88)
r=Fn18072(m,q,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{b=c
goto a
}
j:e=174
f=203
goto c
f:switch l3-672{case 0:goto k
case 1:goto l
case 2:goto m
default:}
if l3!=64{goto n
}
j=51
o:d=j
d:if d!= -1{b=c
goto a
}
e=170
f=194
goto c
e:h=168
i=188
if l1!=0{e=h
f=i
goto c
}
if l3!=0{e=h
f=i
goto c
}
b=c
goto a
m:d=53
goto d
l:d=54
goto d
k:d=52
goto d
n:j= -1
goto o
h:n= *_i32(a,uint32(l0)+20)
o=Fn18072(m,n,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto j
}
goto i
b:return 0
}
func Fn22574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,c,j,k,l,n,o,p,q,r,s,e,t,u,v int32
var f,g,w,x,y,z,h,d int32
b=0
i=m.G0
c=i-96
m.G0=c
*_i32(a,uint32(c)+12)=b
if l0==b{d=b
goto a
}
j= *_i32(a,uint32(l0)+328)
if j==0{d=b
goto a
}
if l1==0{goto c
}
o=Fn22573(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{d=b
goto a
}
q= *_i32(a,uint32(l0)+328)
r=Fn17994(m,q,c+16,c+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{d=b
goto a
}
e= *_i32(a,uint32(c)+12)
t= *_i32(a,uint32(l0)+8)
u=Fn17710(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if uint32(l3)<uint32(u){d=b
goto a
}
f= *_i32(a,uint32(l0)+332)
if e!=f{goto d
}
g=0
e:if g!=0{d=b
goto a
}
w= *_i32(a,uint32(l0)+8)
x=Fn22563(m,c+16,e,l1,c+92,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x<=0{d=b
goto a
}
z= *_i32(a,uint32(c)+92)
h=z
f: *_i32(a,uint32(l2))=h
d=1
a:m.G0=c+96
return d
c:k= *_i32(a,uint32(l0)+8)
l=Fn17710(m,k)
a=m.M
n=m.ExcPending
if n==0{h=l
goto f
}
b:return 0
d:g=f
goto e
}
func Fn22773(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,r,s,d,t,P,b,u,v,Q,R,k,w,x,y,g int32
var h,z,S,T,A,U,V,B,W,X,C,D,l,n,o,Y int32
var c,E,F,Z,aa,p,G,H,I,i,j,J,ab,ac,K,ad int32
var ae,L,af,ag,N,O,e,q int32
f= *_i32(a,uint32(l0))
if f!=0{goto c
}
l=l1
n=l2
d:o=n& -8
if o!=0{goto e
}
a:e=n&7
if e==0{goto f
}
if e==0{q=e
goto b
}
base.MemoryCopy(m,l0+4,l+o,e)
q=e
b: *_i32(a,uint32(l0))=q
f:return 1
c:r=l0+4
s=r+f
d=8-f
if uint32(l2)<uint32(d){goto g
}
if d!=0{goto h
}
i:t=0
*_i32(a,uint32(l0))=t
P=m.G0
b=P-144
m.G0=b
u=l0+20
v=l0+12
Q=int32(*_u8(a,uint32(l0)+20))
R=int32(*_u8(a,uint32(l0)+12))
k=t
w=Q
x=R
j:y=r+k
g= *_i32(a,uint32(y+4))
h= *_i32(a,uint32(y))
z=159
S=x&z|64
*_u8(a,uint32(l0)+12)=uint8(S)
T=w&z|32
*_u8(a,uint32(l0)+20)=uint8(T)
*_i32(a,uint32(b)+128)=h
*_i32(a,uint32(b)+136)=h
*_i32(a,uint32(b)+132)=g
*_i32(a,uint32(b)+140)=g
Fn20470(m,v)
a=m.M
Fn20471(m,v,b)
a=m.M
A=1
Fn20497(m,b+136,b,A)
a=m.M
Fn20470(m,u)
a=m.M
Fn20471(m,u,b)
a=m.M
Fn20497(m,b+128,b,A)
a=m.M
U= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+24)=g^U
V= *_i32(a,uint32(b)+128)
B=h^V
*_i32(a,uint32(l0)+20)=B
W= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+16)=g^W
X= *_i32(a,uint32(b)+136)
C=h^X
*_i32(a,uint32(l0)+12)=C
D=k+8
if uint32(D)<8{k=D
w=B
x=C
goto j
}
m.G0=b+144
l=l1+d
n=l2-d
goto d
g:if l2!=0{goto k
}
l:q=l2+f
goto b
k:base.MemoryCopy(m,s,l1,l2)
goto l
h:base.MemoryCopy(m,s,l1,d)
goto i
e:Y=m.G0
c=Y-144
m.G0=c
E=l0+20
F=l0+12
Z=int32(*_u8(a,uint32(l0)+20))
aa=int32(*_u8(a,uint32(l0)+12))
p=0
G=Z
H=aa
m:I=l+p
i= *_i32(a,uint32(I+4))
j= *_i32(a,uint32(I))
J=159
ab=H&J|64
*_u8(a,uint32(l0)+12)=uint8(ab)
ac=G&J|32
*_u8(a,uint32(l0)+20)=uint8(ac)
*_i32(a,uint32(c)+128)=j
*_i32(a,uint32(c)+136)=j
*_i32(a,uint32(c)+132)=i
*_i32(a,uint32(c)+140)=i
Fn20470(m,F)
a=m.M
Fn20471(m,F,c)
a=m.M
K=1
Fn20497(m,c+136,c,K)
a=m.M
Fn20470(m,E)
a=m.M
Fn20471(m,E,c)
a=m.M
Fn20497(m,c+128,c,K)
a=m.M
ad= *_i32(a,uint32(c)+140)
*_i32(a,uint32(l0)+24)=i^ad
ae= *_i32(a,uint32(c)+128)
L=j^ae
*_i32(a,uint32(l0)+20)=L
af= *_i32(a,uint32(c)+132)
*_i32(a,uint32(l0)+16)=i^af
ag= *_i32(a,uint32(c)+136)
N=j^ag
*_i32(a,uint32(l0)+12)=N
O=p+8
if uint32(O)<uint32(o){p=O
G=L
H=N
goto m
}
m.G0=c+144
goto a
goto a
}
func Fn22804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,h,i,b,c,j,k,l,n,o,p,q,d int32
var e int64
f=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
if l3==0{d=f
goto b
}
if l4==0{d=f
goto b
}
c=Fn18827(m,l4,9135620,306)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{d=f
goto b
}
k=Fn22798(m,l0,c,l4,l5)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=8581150
o=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,l2,2,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,c,9135620,318)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=o
b:m.G0=b+48
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn18829(m,c,9135620,310)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=f
goto b
}
func Fn22907(m*base.Module,l0 int32)int32{a:=m.M
var i,b,c,j,e,k,l,f,n,o,p,g,q,h,r,s int32
var d int32
var t int64
i=m.G0
b=i-16
m.G0=b
if l0==0{goto d
}
c= *_i32(a,uint32(l0))
if c!=0{goto e
}
h=21
Fn22847(m,h,8491375,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=93796
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=h
b:m.G0=b+16
return d
d:d=0
goto b
e:t= *_i64(a,uint32(l0)+136)
if 0<t{goto f
}
g:e=Fn22911(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn22850(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{goto h
}
c:o=Fn22912(m,c,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=o
i:Fn22925(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=g
goto b
f:Fn22910(m,c,l0)
a=m.M
j=m.ExcPending
if j==0{goto g
}
a:return 0
h:f=0
n=int32(*_u8(a,uint32(c)+87))
if n==f{g=f
goto i
}
goto c
goto c
}
func Fn23131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,d,e,l,n,f,o,p,q,r,s,t,u int32
var c,g,h int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
b=k-48
m.G0=b
d=1
e= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(e)+28))
if uint32(d)<uint32(l){c=d
goto a
}
n=int32(*_u8(a,uint32(e)+29))
if n!=0{c=0
goto a
}
*_i64(a,uint32(b)+32)=1
f=1
*_i32(a,uint32(b)+16)=f
o= *(*int32)(unsafe.Add(a,_consts[145]))
*_i64(a,uint32(b)+24)=base.I64_extend_i32_s(o+f)
p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=b+16
q= *(*int32)(unsafe.Add(a,_consts[146]))
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,p,7,b)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r!=0{goto d
}
u=int32(*_u16(a,uint32(b)+16))
c=base.B2i32(u!=2)
a:g=c
h=0
e: *_i32(a,uint32(l1))=g
m.G0=b+48
return h
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d:t= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l0)+20)=t
g=0
h=3594
goto e
}
func Fn23224(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_=n,p
b= *_i32(a,uint32(l0)+356)
if uint32(b)<=uint32(l1){goto b
}
c= *_i32(a,uint32(l0)+348)
if uint32(c)<=uint32(l1){goto c
}
e= *_i32(a,uint32(l0)+352)
if!(uint32(l1)<uint32(e)){f= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=f
*_i32(a,uint32(l0)+336)=l1
return
}
b:g= *_i32(a,uint32(l0)+528)
if g!=0{goto d
}
if l1!=0{goto e
}
f:return
c:d= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=d
*_i32(a,uint32(l0)+344)=l1
return
d:Fn22852(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:i= *(*int32)(unsafe.Add(a,_consts[147]))
if i!=0{goto g
}
h:r= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[r].(func(*base.Module,int32))(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:j= *(*int32)(unsafe.Add(a,_consts[148]))
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=28166848
o= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=o-k
p=28166884
q= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=q-1
goto h
}
func Fn23236(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,b,o,f,g,h,p,q,i,r,s,t,u,v,w int32
var e,j,k,x,y,l,c int32
d=0
if l0==d{c=d
goto a
}
n=int32(*_u8(a,uint32(l0)+8))
if n!=2{c=d
goto a
}
b= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=o
if l1!=2{goto c
}
f= *_i32(a,uint32(b)+8)
if f==0{goto c
}
g=0
h=Fn22964(m,f,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if h!=0{c=h
goto a
}
c:q= *_i32(a,uint32(b))
i=Fn23191(m,q,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if i!=0{c=i
goto a
}
if 0<=l2{goto d
}
s=int32(*_u8(a,uint32(b)+24))
if s&16==0{goto d
}
*_i32(a,uint32(b)+48)=0
d:t=Fn22938(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(v)+56)
e= *_i32(a,uint32(w)+28)
j=8
k=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(e,j)
if k!=0{goto e
}
x= *_i32(a,uint32(b))
y= *_i32(a,uint32(x)+28)
l=y
f: *_i32(a,uint32(b)+48)=l
c=t
a:return c
b:return 0
e:l=k
goto f
}
func Fn23401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,g,h,i,c,d,j,k,l,n,o int32
var p,q,r,e int64
f=m.G0
b=f-32
m.G0=b
p= *_i64(a,uint32(l1)+8)
q= *_i64(a,uint32(l1)+16)
if uint64(p)<=uint64(q+base.I64_extend_i32_s(l0)){goto b
}
c: *_i32(a,uint32(b)+4)=l3
if 0<l0{goto d
}
e:n= *_i32(a,uint32(l1)+4)
e= *_i64(a,uint32(l1)+16)
o=Fn37997(m,n+base.I32_wrap_i64(e))
a=m.M
*_i64(a,uint32(l1)+16)=base.I64_extend_i32_s(o)+e
f:m.G0=b+32
return
b:g=Fn23400(m,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto f
}
goto c
a:return
d:r= *_i64(a,uint32(l1)+16)
i= *_i32(a,uint32(l1)+4)
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=l0
c=0
*_i32(a,uint32(b)+8)=c
*_u16(a,uint32(b)+28)=uint16(c)
d=i+base.I32_wrap_i64(r)
*_i32(a,uint32(b)+12)=d
Fn22862(m,b+8,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+24)
l=0
*_u8(a,uint32(d+k))=uint8(l)
goto e
}
func Fn23464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,h,i,j,d,k,l,n,o,e,c,p,q,r,s int32
var f,t int64
g=m.G0
b=g-16
m.G0=b
if l1==0{goto d
}
d= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+4)
if k<=d{goto e
}
*_i32(a,uint32(l1))=d+1
e=l1+d<<4
f=0
*_i64(a,uint32(e+8))=f
*_i64(a,uint32(e+16))=f
c=l1
b:if base.B2i32(l3==0)&base.B2i32(l4== -1)!=0{goto c
}
p= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(p)+181))
if q!=0{goto c
}
t= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=base.I64_rotl(t,int64(32))
Fn22913(m,l0,9584328,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:Fn23436(m,l0,c,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
m.G0=b+16
return c
d:h= *_i32(a,uint32(l0))
i=Fn23443(m,h,0)
a=m.M
j=m.ExcPending
if j==0{c=i
goto b
}
a:return 0
e:l= *_i32(a,uint32(l0))
n=Fn23509(m,l,l1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto b
}
func Fn23835(m*base.Module,l0 int32){a:=m.M
var e,k,l,n,o,b,p,c,q,r,s,t int32
var f,u int64
var g,h,i,j,d float64
e= *_i32(a,uint32(l0)+8)
k=int32(*_i16(a,uint32(e)+16))
if 0<=k{goto c
}
o= *_i32(a,uint32(e)+8)
b=o
d:if b==0{goto a
}
f= *_i64(a,uint32(b)+24)
if f<=0{goto a
}
p=int32(*_u8(a,uint32(b)+32))
if p!=0{goto e
}
u= *_i64(a,uint32(b)+16)
j=base.F64_convert_i64_s(u)
f:d=base.F64_div(j,base.F64_convert_i64_u(f))
c= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(c)+17))
if q&144!=0{goto g
}
s=1
*_u16(a,uint32(c)+16)=uint16(s)
b:if base.F64_ne(d,d)!=0{goto a
}
t=8
*_u16(a,uint32(c)+16)=uint16(t)
*_f64(a,uint32(c))=d
a:return
c:l=Fn23012(m,l0,0)
a=m.M
n=m.ExcPending
if n==0{b=l
goto d
}
h:return
e:g= *_f64(a,uint32(b))
h= *_f64(a,uint32(b)+8)
if uint64(base.I64_reinterpret_f64(h)<<1)<18437736874454810624{goto i
}
i=g
j:j=i
goto f
i:i=base.F64_add(g,h)
goto j
g:Fn22918(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
goto b
goto b
}
func Fn23883(m*base.Module,l0 int32){a:=m.M
var f,i,j,k,l,b,c,n,o,p,q,d,r,s,t int32
var g,h int64
var e float64
f= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(f)+16))
if 0<=i{goto d
}
l= *_i32(a,uint32(f)+8)
b=l
e:if b==0{goto a
}
g= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=g
h= *_i64(a,uint32(b)+16)
if 2<=h{goto f
}
d= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(d)+17))
if r&144!=0{goto g
}
b:t=8
*_u16(a,uint32(d)+16)=uint16(t)
*_i64(a,uint32(d))=0
a:return
d:j=Fn23012(m,l0,24)
a=m.M
k=m.ExcPending
if k==0{b=j
goto e
}
c:return
f:e=base.F64_div(base.F64_convert_i64_s(g),base.F64_convert_i64_u(h-1))
c= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(c)+17))
if n&144!=0{goto h
}
p=1
*_u16(a,uint32(c)+16)=uint16(p)
i:if base.F64_ne(e,e)!=0{goto a
}
q=8
*_u16(a,uint32(c)+16)=uint16(q)
*_f64(a,uint32(c))=e
return
h:Fn22918(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
goto i
g:Fn22918(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
goto b
goto b
}
func Fn23900(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,b,y,z,A,B,g,h,C,D,i,j,d,k,E,F int32
var G,l,n,H,o,p,I,q,J,K,L,N,O,r,s,P int32
var Q,e,R,S,T,f,U,V,W int32
var c,t,u,v,X,w int64
var Y float64
x=m.G0
b=x-48
m.G0=b
y=Fn23898(m,l0,l1,l2,b)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y!=0{goto a
}
A=int32(*_u8(a,uint32(b)+40))
if A!=0{goto b
}
B=int32(*_u8(a,uint32(b)+41))
if B==0{goto d
}
h= *_i32(a,uint32(b)+8)
if uint32(h-10000)<4294952583{goto e
}
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+12)
i=h
j=C
d=D
f:k=int32(*_u8(a,uint32(b)+44))
if k&1==0{goto g
}
e:c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
E=2
*_u8(a,uint32(b)+44)=uint8(E)
h:v= *_i64(a,uint32(b))
Q=int32(*_u8(a,uint32(b)+44))
if Q&4!=0{goto i
}
X=base.I64_div_s(v,int64(1000))
w=X-210866760000
f= *_i32(a,uint32(l0))
U=int32(*_u8(a,uint32(f)+17))
if U&144!=0{goto j
}
W=4
*_u16(a,uint32(f)+16)=uint16(W)
*_i64(a,uint32(f))=w
a:m.G0=b+48
return
c:return
b:goto h
g:F=1
*_u8(a,uint32(b)+40)=uint8(F)
G=base.B2i32(d<3)
if d<3{goto k
}
l=d
l:n=306001
H=base.I32_div_s(l*n+n,int32(10000))
o=i-G
p=100
I=base.I32_div_u_s(o*36525+172251900,p)
q=(o+4800)&65535
J=base.I32_div_u_s(q,p)
K=base.I32_div_u_s(q,int32(400))
t=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(j+H+I-J+K+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(b))=t
L=int32(*_u8(a,uint32(b)+42))
if L==0{goto b
}
N= *_i32(a,uint32(b)+24)
O= *_i32(a,uint32(b)+20)
Y= *_f64(a,uint32(b)+32)
u=base.I64_extend_i32_s(N*60000+O*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y,float64(1000)),float64(0.5)))+t)
*_i64(a,uint32(b))=u
r= *_i32(a,uint32(b)+28)
if r==0{goto b
}
s=0
*_u16(a,uint32(b)+41)=uint16(s)
*_i32(a,uint32(b)+28)=s
P=k&230|8
*_u8(a,uint32(b)+44)=uint8(P)
*_i64(a,uint32(b))=u-base.I64_extend_i32_s(r*60000)
goto b
d:g=1
i=2000
j=g
d=g
goto f
k:l=d+12
goto l
i:e= *_i32(a,uint32(l0))
R=int32(*_u8(a,uint32(e)+17))
if R&144!=0{goto m
}
n:T=8
*_u16(a,uint32(e)+16)=uint16(T)
*_f64(a,uint32(e))=base.F64_div(base.F64_convert_i64_s(v-210866760000000),float64(1000))
goto a
m:Fn22918(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
goto n
j:Fn22916(m,f,w)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
goto a
goto a
}
func Fn23988(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,b,c,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_,_=p,r
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:v=m.G0
m.G0=v+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0))
Fn23989(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(g)+24)
b=i+52
e:c= *_i32(a,uint32(b))
if l0!=c{b=c+4
goto e
}
j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=j
k= *(*int32)(unsafe.Add(a,_consts[147]))
if k!=0{goto f
}
g:t= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto d
}
a:return 0
f:l= *(*int32)(unsafe.Add(a,_consts[148]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=s-1
goto g
}
func Fn24077(m*base.Module,l0 int32,l1 int64){a:=m.M
var f,i,d,g,j,k,h,l int64
var c,e,b,n,o,p,q,r,s,t,u int32
f=0
c= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+24)
i= *_i64(a,uint32(e)+32)
if f<i{goto d
}
e:t= *_i32(a,uint32(c)+44)
if t==0{goto f
}
c:return
d:d=f
g:b= *_i32(a,uint32(e+56+base.I32_wrap_i64(d)<<2))
n=int32(*_u8(a,uint32(b)+16))
if n!=0{goto a
}
g= *_i64(a,uint32(b))
j= *_i64(a,uint32(l0))
if base.B2i32(g!=j)&base.B2i32(l1<=g)!=0{goto a
}
Fn24078(m,c,b,1,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=int32(*_u8(a,uint32(b)+16))
if p!=0{goto a
}
h:k= *_i64(a,uint32(b))
if l1<=k{goto a
}
q= *_i32(a,uint32(c)+44)
if q!=0{goto a
}
Fn24078(m,c,b,0,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s=int32(*_u8(a,uint32(b)+16))
if s==0{goto h
}
a:h=d+1
l= *_i64(a,uint32(e)+32)
if h<l{d=h
goto g
}
goto e
b:return
f:Fn24083(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto c
goto c
}
func Fn24079(m*base.Module,l0 int32)int32{a:=m.M
var l,g,c,d,e,n,o,p,q,r,s,h,t int32
var i,f,j,u,v,w,b,k int64
l= *_i32(a,uint32(l0)+52)
if l==0{goto d
}
r= *_i32(a,uint32(l0)+28)
Fn24078(m,r,l0,0,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:h= *_i32(a,uint32(l0)+28)
t= *_i32(a,uint32(h)+44)
*_i32(a,uint32(h)+44)=0
return t
d:g= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+24)
i= *_i64(a,uint32(c)+32)
if 0<i{goto e
}
f:p= *_i32(a,uint32(g)+44)
if p!=0{goto b
}
Fn24083(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:d=c+56
f=i
j=0
g:e= *_i32(a,uint32(d))
n=int32(*_u8(a,uint32(e)+16))
if n!=0{b=f
goto c
}
u= *_i64(a,uint32(e))
v= *_i64(a,uint32(l0))
if u!=v{b=f
goto c
}
Fn24078(m,g,e,0,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
w= *_i64(a,uint32(c)+32)
b=w
c:k=j+1
if k<b{d=d+4
f=b
j=k
goto g
}
goto f
a:return 0
}
func Fn24169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,j,d,g,k,b,l,f,n,o,p,q,h,r,s,i int32
var t,u,v,c int32
e=0
j=m.G0
d=j-16
m.G0=d
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l3))=e
g=25
if l1<e{c=g
goto a
}
k= *_i32(a,uint32(l0))
b= *_i32(a,uint32(k)+12)
l= *_i32(a,uint32(b)+16)
if l<=l1{c=g
goto a
}
f=0
n= *_i32(a,uint32(b)+24)
o=int32(*_u8(a,uint32(n+l1)))
if o!=0{c=f
goto a
}
p= *_i32(a,uint32(b)+36)
if p&-3==1{c=f
goto a
}
q= *_i32(a,uint32(b)+64)
if q==0{c=f
goto a
}
h=Fn24007(m,l0,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if h!=0{c=h
goto a
}
s= *_i32(a,uint32(l0)+48)
i=Fn24008(m,b,s,l1,d+12,d+8)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if i==0{goto c
}
d: *_i64(a,uint32(b)+100)=0
c=i
a:m.G0=d+16
return c
b:return 0
c:u= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l2))=u
v= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l3))=v
goto d
}
func Fn24170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,h,i,d,b,j,e,k,f,l,n,o,p,q,r,s int32
var t,u,v,w,c,x,y int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+12)
*_i32(a,uint32(b)+104)=l4
*_i32(a,uint32(b)+100)=l3
if l1==0{goto d
}
j= *_i32(a,uint32(b)+76)
if j==0{goto e
}
f:f= *_i32(a,uint32(b)+84)
if f!=0{goto g
}
q= *_i32(a,uint32(b)+76)
r= *_i32(a,uint32(b)+100)
s= *_i32(a,uint32(b)+104)
t= *_i32(a,uint32(b)+80)
u= *_i32(a,uint32(t)+12)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,q,l5,8,l1,l2,r,s,l6)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
b:x= *_i32(a,uint32(d)+12)
*_i64(a,uint32(x)+100)=0
y=m.G0
m.G0=y+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:c=0
goto b
e:e=Fn24023(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{c=e
goto b
}
goto f
a:return 0
g:l= *_i32(a,uint32(b)+76)
n= *_i32(a,uint32(f)+8)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l,l5,8,l1,l2,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto b
}
func Fn24258(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var d,k,f,c,g,b,e,h,l,n,o,p,q,r,s,t int32
var i int32
var u,j int64
_=n
d=0
if l3<=d{goto b
}
k=base.I32_rem_u_s(base.I32_wrap_i64(l1),int32(97))
f= *_i32(a,uint32(l0+k<<2)+112)
if f==0{b=d
goto c
}
c=f
d:u= *_i64(a,uint32(c)+8)
if l1==u{goto e
}
g= *_i32(a,uint32(c)+28)
if g!=0{c=g
goto d
}
b=d
c:e=l2
f:if e==b{goto g
}
h= *_i32(a,uint32(e))
if h!=0{e=h
goto f
}
if b==0{goto b
}
l= *_i32(a,uint32(b))
n=Fn24232(m,l0,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=l2
p= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=p+1
b:j= *_i64(a,uint32(l2)+8)
if l3!=0{goto h
}
s=Fn24257(m,l0,l1,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=s
i:return i
e:b=c
goto c
g:return 267
a:return 0
h:q=Fn24256(m,l0,l1,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=q
goto i
}
func Fn24283(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,d,b,c,p,i,e,j,k,q,f,l,r,n,g,s int32
var t,o int32
h=0
*_i32(a,uint32(l3))=h
if l2==h{goto a
}
d=l1
b=l2
b:c= *_i32(a,uint32(l0))
if c!=0{goto c
}
d:t= *_i32(a,uint32(l3))
if t!=0{goto e
}
o=81
f:return o
a:return 81
c:p= *_i32(a,uint32(c)+12)
i= *_i32(a,uint32(c)+8)
e=p-i
if e!=0{goto g
}
n=d
g=b
h:Fn24284(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
if g!=0{d=n
b=g
goto b
}
goto d
g:j=c+i+16
if uint32(e)<=uint32(b){goto j
}
if b!=0{goto k
}
l:q= *_i32(a,uint32(c)+8)
f=b
l=q+b
m: *_i32(a,uint32(c)+8)=l
r= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=r+f
n=d+f
g=b-f
goto h
j:if e!=0{goto n
}
o:k=0
*_i32(a,uint32(c)+12)=k
f=e
l=k
goto m
n:base.MemoryCopy(m,d,j,e)
goto o
k:base.MemoryCopy(m,d,j,b)
goto l
i:return 0
e:o=0
goto f
}
func Fn24414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,y,z,e,c,A,k,g,l,d,h,B,C,i,n int32
var o,p,j,D,E,q,F,f,r,s,t,G,u,H,I,v int32
var J,w int32
x=m.G0
b=x-32
m.G0=b
y= *_i32(a,uint32(l0))
if y!=0{goto c
}
d:w=0
e:m.G0=b+32
return w
c:z= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(z)+144)
c=b+4
A=0
*_u16(a,uint32(c)+24)=uint16(A)
*_i64(a,uint32(c)+16)= -1
*_i64(a,uint32(c)+8)=8589934592
*_i32(a,uint32(c)+4)=b+28
*_i32(a,uint32(c))=b+20
k= *_i32(a,uint32(l0))
if k!=0{goto f
}
g:Fn24995(m,b+4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
f:g=k
h:l= *_i32(a,uint32(g)+4)
d=b+4
h=0
*_i32(a,uint32(d)+8)=h
B= *_i32(a,uint32(d)+12)
if B!=0{goto i
}
j=h
j:if j!=0{goto k
}
l:Fn24753(m,e,l,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=Fn24332(m,e,l,b+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f= *_i32(a,uint32(e)+16)
if f==0{goto b
}
r= *_i32(a,uint32(f)+444)
if r==0{goto b
}
s=r-1
*_i32(a,uint32(f)+444)=s
if s!=0{goto b
}
*_i32(a,uint32(f)+8)=0
b: *_i32(a,uint32(e)+16)=0
if q==0{goto m
}
u=q
n:Fn24995(m,b+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn24990(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
w=u
goto e
i:C= *_i32(a,uint32(d))
i=C
n=h
o: *_i32(a,uint32(i))= -1
o=n+1
p= *_i32(a,uint32(d)+12)
if uint32(o)<uint32(p){i=i+4
n=o
goto o
}
j=p
goto j
k:D= *_i32(a,uint32(d)+4)
base.MemoryFill(m,D,int32(0),j)
goto l
a:return 0
p:v= *_i32(a,uint32(g)+12)
if v!=0{g=v
goto h
}
goto g
m:t=Fn24991(m,l1,b+4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if t==0{goto p
}
u=t
goto n
}
func Fn24603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,E,o,F,p,q,G,r,f,g,s,H,h,t,i,u int32
var v,j,b,k,c,w,l,x,y,d,e,z,A,I,B,C int32
var J,D int32
if l0==0{goto a
}
n= *_i32(a,uint32(l0))
if n==0{goto a
}
if l1==0{goto a
}
E= *_i32(a,uint32(n))
if E!= -1059136595{goto a
}
o=int32(*_u8(a,uint32(l1)))
if o==0{goto a
}
if o==58{goto d
}
e:p=58
q=Fn37989(m,l1+1,p)
a=m.M
G=int32(*_u8(a,uint32(q)))
if G==p{goto f
}
r=0
g:if r!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{goto a
}
g=Fn37997(m,l1)
a=m.M
s= *_i32(a,uint32(f)+116)
if s==0{goto a
}
H= *_i32(a,uint32(f)+112)
h=H
t=s
h:i= *_i32(a,uint32(h))
if g==0{goto i
}
u=int32(*_u8(a,uint32(l1)))
if u==0{goto j
}
v=1
j=l1+v
b=i
k=g-v
c=u
k:w=int32(*_u8(a,uint32(b)))
if c!=w{d=b
e=c
goto b
}
if w==0{d=b
e=c
goto b
}
if k==0{d=b
e=c
goto b
}
l=1
x=b+l
y=int32(*_u8(a,uint32(j)))
if y!=0{j=j+l
b=x
k=k-l
c=y
goto k
}
d=x
e=0
b:z=d
A=e
l:I=int32(*_u8(a,uint32(z)))
B=A-I
m:if B!=0{goto c
}
C=i+g
J=int32(*_u8(a,uint32(C)))
if J!=58{goto c
}
return C+1
a:return 0
d:F=int32(*_u8(a,uint32(l1)+1))
if F==0{goto a
}
goto e
f:r=q
goto g
c:D=t-1
if D!=0{h=h+4
t=D
goto h
}
goto a
i:B=0
goto m
j:z=i
A=0
goto l
}
func Fn24636(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,g,k,l,n,h,e,o,p,d,q,r,s,c int32
var t,u,v,f int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+16)
g=Fn24637(m,b+12,l0,j,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if g!=0{f=g
goto c
}
l=int32(*_u8(a,uint32(l0)+1075))
if l&64==0{goto d
}
h= *_i32(a,uint32(l0)+2064)
if h!=0{goto e
}
p= *_i32(a,uint32(b)+12)
d=p
f:q= *_i32(a,uint32(d))
r= *_i32(a,uint32(q)+8)
if r<=0{c=d
goto a
}
Fn24491(m,l0,d,9411416,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=d
a:t= *_i32(a,uint32(c)+4)
if t==0{goto g
}
u=Fn24311(m,c,l0,b+11)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f=u
c:m.G0=b+16
return f
b:return 0
d:n= *_i32(a,uint32(b)+12)
c=n
goto a
e:e= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(h)+4)
if o<=0{c=e
goto a
}
if e!=0{d=e
goto f
}
c=e
goto a
g:f=0
goto c
}
func Fn24837(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,l,b,d,i,n,o,e,p,q,f,j,k,g,c int32
var r,s int64
h=0
l=m.G0
b=l-16
m.G0=b
d= *_i32(a,uint32(l1)+8)
if d==h{goto b
}
i=0
n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l1)+12)
e=Fn24341(m,l0,i,n+o-d,d,i,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if e!=81{goto d
}
*_i32(a,uint32(b)+12)=0
f=h
e:j= *_i32(a,uint32(l1)+8)
if f!=j{goto f
}
k=0
*_i32(a,uint32(l1)+12)=k
*_i64(a,uint32(l1)+4)=0
g=l0+1096
Fn25425(m,g)
a=m.M
r= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l1)+24)=r
s= *_i64(a,uint32(g))
*_i64(a,uint32(l1)+16)=s
c=k
a:m.G0=b+16
return c
b:c=0
goto a
c:return 0
d:if e!=0{c=e
goto a
}
q= *_i32(a,uint32(b)+12)
f=q
goto e
f: *_i32(a,uint32(l1)+8)=j-f
c=0
goto a
}
func Fn24881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,b,e,k,l,n,r,y,z,A,s,o,p,f,t int32
var g,h,i,B,C,D,u,j,q,v,E,w,F,x int32
d= -132
c=9249465
f:b= *_i32(a,uint32(d)+uint32(_consts[152]))
if uint32(l1)<uint32(b){goto a
}
if l0==0{goto d
}
if c==0{goto d
}
e=int32(*_u8(a,uint32(l0)))
if b==0{goto g
}
if e==0{goto h
}
k=l0+1
l=c
n=b
r=e
i:y=int32(*_u8(a,uint32(r)+uint32(_consts[153])))
z=int32(*_u8(a,uint32(l)))
A=int32(*_u8(a,uint32(z)+uint32(_consts[153])))
if y!=A{goto j
}
s=1
o=l+s
p=n-s
f=int32(*_u8(a,uint32(k)))
if f==0{g=o
h=f
i=p
goto b
}
t=1
if n!=t{k=k+t
l=o
n=p
r=f
goto i
}
g=o
h=f
i=p
b:if i==0{goto k
}
B=int32(*_u8(a,uint32(h)+uint32(_consts[153])))
C=int32(*_u8(a,uint32(g)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[153])))
j=base.B2i32(B==D)
c:if j==0{goto a
}
if l2!=0{goto l
}
m:if l1==b{goto e
}
q=int32(*_u8(a,uint32(l0+b)))
if 229<uint32((q-91)&255){goto a
}
if 245<uint32((q-58)&255){goto a
}
v=q&255
if v==95{goto a
}
if v!=45{goto e
}
a:E= *_i32(a,uint32(d)+uint32(_consts[154]))
w=d+12
if w!=0{d=w
c=E
goto f
}
x=0
n:return x&65535
e:F=int32(*_u16(a,uint32(d)+uint32(_consts[155])))
x=F
goto n
d:u=0
j=base.B2i32(l0|c==u)&base.B2i32(b!=u)
goto c
g:g=c
h=e
i=b
goto b
h:g=c
h=e
i=b
goto b
j:j=0
goto c
k:j=1
goto c
l: *_i32(a,uint32(l2))=b
goto m
}
func Fn24897(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,i,j,d,e,k,l,c,n,o,p,f,q,r,s int32
var t,g int32
var u,v int64
_=k
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+16)
u= *_i64(a,uint32(i))
v=base.I64_rem_s(u,int64(26))
j=int32(*_u8(a,uint32(l1)+142))
d=j+1
*_u8(a,uint32(l1)+142)=uint8(d)
*_i32(a,uint32(b)+20)=d&255
*_i32(a,uint32(b)+16)=base.I32_wrap_i64(v)&2147483647+65
e=l1+136
k=Fn24725(m,e,5,9090967,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=l1+108
n= *_i32(a,uint32(c)+4)
if n!=0{goto b
}
c: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=e
f=Fn25396(m,c,8612938,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto d
}
g=f
e:m.G0=b+32
return g
a:return 0
b:o= *_i32(a,uint32(c))
p=0
*_u8(a,uint32(o))=uint8(p)
goto c
d: *_i32(a,uint32(b)+28)=l3
r= *_i32(a,uint32(c))
s=Fn24832(m,l0,l1,r,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=s
goto e
}
func Fn24906(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,e,o,d,p,f,q,g,c,r,h,i,j,s,t int32
var u,v,w,x,k,l int32
n=m.G0
b=n-16
m.G0=b
e= *_i32(a,uint32(l2)+28)
if e!=0{goto b
}
k=0
c: *_i32(a,uint32(l1)+128)=k
l=0
d:m.G0=b+16
return l
b:o= *_i32(a,uint32(e))
d=Fn24896(m,o,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f= *_i32(a,uint32(l2)+28)
if f!=0{goto e
}
g=9844351
f:c=Fn24896(m,g,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d!=0{goto g
}
h=9844351
h: *_i32(a,uint32(b))=h
if c!=0{goto i
}
i=9844351
j: *_i32(a,uint32(b)+4)=i
j=Fn24897(m,l0,l1,8612876,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[t].(func(*base.Module,int32))(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn25407(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j!=0{l=j
goto d
}
k=6
goto c
a:return 0
e:q= *_i32(a,uint32(f)+4)
g=q
goto f
g:h=d
goto h
i:i=c
goto j
}
func Fn24916(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,b,p,i,q,h,r,s,j,c,t,f,u,v,k int32
var l,w,n,g,x,y,z,A,B,C,e int32
var D,E int64
o=m.G0
d=o-16
m.G0=d
b=Fn24524(m,l0,8398516)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
i=Fn25145(m,l0,l1,l2,0,d+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if i!=0{e=i
goto b
}
h=l0+1096
Fn25425(m,h)
a=m.M
D= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+56)=D
E= *_i64(a,uint32(h))
*_i64(a,uint32(b)+48)=E
r= *_i32(a,uint32(d)+12)
Fn24485(m,l0,2,l1,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j= *_i32(a,uint32(d)+12)
if j!=l2{goto e
}
A= *_i32(a,uint32(b)+4)
if A!=0{goto f
}
g: *_i32(a,uint32(b)+4)=0
e=0
b:m.G0=d+16
return e
a:return 0
d:e=2
goto b
e:c=l2-j
t= *_i32(a,uint32(b)+4)
if t!=0{goto h
}
x= *_i32(a,uint32(d)+12)
y=Fn25394(m,b,l1+x,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
goto b
h:f= *_i32(a,uint32(b)+4)
if uint32(f)<uint32(c){goto i
}
if c==f{goto j
}
if c==0{goto k
}
if c!=0{goto l
}
m: *_i32(a,uint32(b)+4)=c
w= *_i32(a,uint32(b))
n=0
*_u8(a,uint32(w+c))=uint8(n)
g=n
c:e=g
goto b
i:g=43
goto c
j:g=0
goto c
k:if f!=0{goto n
}
o:k=0
*_i32(a,uint32(b)+4)=k
g=k
goto c
n:u= *_i32(a,uint32(b))
v=0
*_u8(a,uint32(u))=uint8(v)
goto o
l:l= *_i32(a,uint32(b))
base.MemoryCopy(m,l,l+(f-c),c)
goto m
f:B= *_i32(a,uint32(b))
C=0
*_u8(a,uint32(B))=uint8(C)
goto g
}
func Fn25110(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,i,l,q,r,s,n,j,k,c,o,d,e,f int32
var t,u,v,p int32
if l0==0{goto b
}
if l1==0{goto b
}
b=int32(*_u8(a,uint32(l0)))
if l2==0{goto c
}
if b==0{goto d
}
g=l0+1
h=l1
i=l2
l=b
e:q=int32(*_u8(a,uint32(l)+uint32(_consts[153])))
r=int32(*_u8(a,uint32(h)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[153])))
if q!=s{goto f
}
n=1
j=h+n
k=i-n
c=int32(*_u8(a,uint32(g)))
if c==0{d=j
e=c
f=k
goto a
}
o=1
if i!=o{g=g+o
h=j
i=k
l=c
goto e
}
d=j
e=c
f=k
a:if f==0{goto g
}
t=int32(*_u8(a,uint32(e)+uint32(_consts[153])))
u=int32(*_u8(a,uint32(d)))
v=int32(*_u8(a,uint32(u)+uint32(_consts[153])))
return base.B2i32(t==v)
b:p=0
return base.B2i32(l0|l1==p)&base.B2i32(l2!=p)
c:d=l1
e=b
f=l2
goto a
d:d=l1
e=b
f=l2
goto a
f:return 0
g:return 1
}
func Fn25134(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var c,j,k,f,g,l,n,h,i,o,d,p,q,r,b int32
var e int64
c=1
if l1==0{b=c
goto a
}
e= *_i64(a,uint32(l0)+512)
if e==0{b=c
goto a
}
j=int32(*_u8(a,uint32(l0)+1066))
if j!=2{goto d
}
if l1<e{b=c
goto a
}
n=int32(*_u8(a,uint32(l0)+1075))
if n&64==0{goto b
}
h=8830861
i= *_i32(a,uint32(l0)+2064)
if i==0{d=h
goto c
}
o= *_i32(a,uint32(i)+4)
if o<=0{goto b
}
d=h
c:Fn24489(m,l0,d,0)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
b:q=int32(*_u8(a,uint32(l0)+2369))
r=q|1
*_u8(a,uint32(l0)+2369)=uint8(r)
b=0
a:return b
d:if e<l1{b=c
goto a
}
k=int32(*_u8(a,uint32(l0)+1075))
if k&64==0{goto b
}
f=8830820
g= *_i32(a,uint32(l0)+2064)
if g==0{d=f
goto c
}
l= *_i32(a,uint32(g)+4)
if 0<l{d=f
goto c
}
goto b
e:return 0
}
func Fn25189(m*base.Module,l0 int32)int32{a:=m.M
var e,h,i,b,c,j,k,g,l,n,o,f,d,p int32
e= *_i32(a,uint32(l0))
if e!=0{goto d
}
b=int32(*_u16(a,uint32(l0)+32))
if b&3072==1024{goto e
}
if b&512==0{d=b
goto a
}
c= *_i32(a,uint32(l0)+4)
j=int32(*_u8(a,uint32(c)+1077))
if j&16==0{d=b
goto a
}
k=int32(*_u8(a,uint32(c)+1075))
if k&64==0{f=b
goto b
}
g= *_i32(a,uint32(c)+2064)
if g!=0{goto f
}
c:Fn24489(m,c,8509703,0)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
o=int32(*_u16(a,uint32(l0)+32))
f=o
b:d=f|128
a:p=d&65279
*_u16(a,uint32(l0)+32)=uint16(p)
h:return base.B2i32(e!=0)
d:h= *_i32(a,uint32(l0)+4)
Fn24753(m,h,e,1)
a=m.M
i=m.ExcPending
if i==0{goto h
}
g:return 0
e:d=b&63359
goto a
f:l= *_i32(a,uint32(g)+4)
if l<=0{f=b
goto b
}
goto c
goto c
}
func Fn25249(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,j,e,f,d,g,k,l,h,n,o,p,q,i,r int32
b= *_i32(a,uint32(l1))
if b==0{goto b
}
c= *_i32(a,uint32(l0)+40)
if c==0{goto c
}
j=int32(*_u8(a,uint32(c)+4))
if j&8==0{goto c
}
d=c+128
f:g=0
*_i32(a,uint32(l1))=g
if c==g{goto d
}
if d!=c+128{goto d
}
Fn24447(m,l0,3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:l= *_i32(a,uint32(b)+28)
h=l-1
*_i32(a,uint32(b)+28)=h
if h==0{goto g
}
e:i= *_i32(a,uint32(l0)+40)
if i==0{goto b
}
if d!=i+128{goto b
}
Fn24449(m,l0,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:return
c:e= *_i32(a,uint32(l0)+20)
if e!=0{goto h
}
f=0
i:d=f
goto f
h:f=e+164
goto i
a:return
g:n= *_i32(a,uint32(b))
Fn24373(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
goto e
}
func Fn25323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,b,f,n,c,o,d,g,p,q,r,s,h,t int32
var u,i,v,e int32
_=r
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-96
m.G0=b
if l3==1{goto d
}
f=16
e:n= *_i32(a,uint32(l2+f))
c=Fn25324(m,b+12,l0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if c==0{goto f
}
if d==0{e=c
goto b
}
i=c
g:Fn24299(m,b+12,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=i
b:m.G0=b+96
return e
c:base.Wasm_trap_unreachable()
for{}
d:f=24
goto e
a:return 0
f:g= *_i32(a,uint32(d)+8)
p= *_i32(a,uint32(g))
q= *_i32(a,uint32(p)+24)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,b+16,79)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn25312(m,g+4,l1,n,l2+272,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{i=h
goto g
}
Fn24309(m,l0,l2,l3,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
goto b
}
func Fn25380(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,d,i,j,k,l,n,f,o,g,p,q,r,h,s int32
var t,u,v,b int32
c=2
e= *_i32(a,uint32(l0)+16)
d=Fn25192(m,e,8746260)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{b=c
goto b
}
if l1==0{goto d
}
e:n= *_i32(a,uint32(l0)+16)
f=Fn25192(m,n,8746260)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=Fn24524(m,l0,8398643)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{b=c
goto b
}
if g==0{b=c
goto b
}
if l1==0{goto f
}
h=l1
g:s=Fn24803(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{b=42
goto b
}
u=int32(*_u8(a,uint32(l0)+199))
v=u&252
*_u8(a,uint32(l0)+199)=uint8(v)
b=h
b:return b
a:return 0
d:if l2!=0{goto c
}
j= *_i32(a,uint32(l0)+772)
if j==0{goto c
}
k=int32(*_u8(a,uint32(e)+441))
if k&1!=0{goto c
}
*_i32(a,uint32(d)+20)=21
c:Fn25384(m,l0,d,46)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:q=Fn25366(m,l0,f,g,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=q
goto g
}
func Fn25412(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,o,b,c,i,d,p,j,k,e,f,l,n,q,g int32
h= *_i32(a,uint32(l0))
*_i64(a,uint32(l1))=0
o=int32(*_u8(a,uint32(h)))
if o!=34{goto c
}
b=h
c=0
d:i=b+1
d=int32(*_u8(a,uint32(b)+1))
if d!=92{goto e
}
p=int32(*_u8(a,uint32(b)+2))
if p==0{e=c
f=i
goto a
}
j=1
k=c+j
if uint32(l2)<uint32(k){g=j
goto b
}
e=k
f=b+2
a:l=1
n=e+l
if uint32(n)<=uint32(l2){b=f
c=n
goto d
}
g=l
b:return g
c:return 3
f:q= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=q+1
*_i32(a,uint32(l1)+4)=c
*_i32(a,uint32(l0))=b+2
g=0
goto b
e:if d==0{goto g
}
if d==34{goto f
}
e=c
f=i
goto a
g:return 4
}
func Fn25691(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,h,i,j,k,l,n,o,p,c,q,r,d,s int32
var t,e,u,v int32
b=l1+100
f= *_i32(a,uint32(b))
Fn17305(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=0
h= *_i32(a,uint32(l1)+104)
Fn17305(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+104)=0
j= *_i32(a,uint32(l1)+108)
Fn17305(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+108)=0
l= *_i32(a,uint32(l1)+112)
Fn17305(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+112)=0
o= *_i32(a,uint32(l1)+96)
Fn17285(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+96)=0
c= *_i32(a,uint32(l1)+4)
if c!=0{goto b
}
c:d= *_i32(a,uint32(l1)+8)
if d!=0{goto d
}
e:e= *_i32(a,uint32(l1)+120)
if e!=0{goto f
}
g: *_i32(a,uint32(l1))=0
return
a:return
b:q= *_i32(a,uint32(l0)+12)
m.T0[q].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+4)=0
goto c
d:s= *_i32(a,uint32(l0)+12)
m.T0[s].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto e
f:u= *_i32(a,uint32(l0)+12)
m.T0[u].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+120)=0
goto g
}
func Fn25705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var h,f,a,e,d,i,j,k,l,n,g,o,p,q,r,s int32
var c,t int32
h=m.G0
f=16
a=h-f
m.G0=a
e=8
*(*int32)(unsafe.Add(b,uint32(a+e)))=int32(uint32((l2^base.I32_rotr(l2,f))&-16711936)>>(uint(e)%32))^base.I32_rotr(l2,e)
*(*int32)(unsafe.Add(b,uint32(a+12)))=0
d=1
i= *(*int32)(unsafe.Add(b,uint32(l7)))
j=Fn25605(m,a+12,i,32,9380767)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=d
goto b
}
l=Fn25607(m,a+12,a+8,4)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=d
goto b
}
g=Fn25607(m,a+12,l3,l4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if l5==0{goto c
}
if l6==0{goto c
}
if g==0{goto c
}
p=Fn25607(m,a+12,l5,l6)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
c=d
b:Fn25609(m,a+12)
b=m.M
t=m.ExcPending
if t==0{m.G0=a+16
return c
}
a:return 0
d:r=Fn25608(m,a+12,l1)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c=base.B2i32(r==0)
goto b
c:if g==0{c=d
goto b
}
goto d
goto d
}
func Fn25708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var h,f,a,e,d,i,j,k,l,n,g,o,p,q,r,s int32
var c,t int32
h=m.G0
f=16
a=h-f
m.G0=a
e=8
*(*int32)(unsafe.Add(b,uint32(a+e)))=int32(uint32((l2^base.I32_rotr(l2,f))&-16711936)>>(uint(e)%32))^base.I32_rotr(l2,e)
*(*int32)(unsafe.Add(b,uint32(a+12)))=0
d=1
i= *(*int32)(unsafe.Add(b,uint32(l7)))
j=Fn25606(m,a+12,i,20)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=d
goto b
}
l=Fn25607(m,a+12,a+8,4)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=d
goto b
}
g=Fn25607(m,a+12,l3,l4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if l5==0{goto c
}
if l6==0{goto c
}
if g==0{goto c
}
p=Fn25607(m,a+12,l5,l6)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
c=d
b:Fn25609(m,a+12)
b=m.M
t=m.ExcPending
if t==0{m.G0=a+16
return c
}
a:return 0
d:r=Fn25608(m,a+12,l1)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c=base.B2i32(r==0)
goto b
c:if g==0{c=d
goto b
}
goto d
goto d
}
func Fn25710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var h,f,a,e,d,i,j,k,l,n,g,o,p,q,r,s int32
var c,t int32
h=m.G0
f=16
a=h-f
m.G0=a
e=8
*(*int32)(unsafe.Add(b,uint32(a+e)))=int32(uint32((l2^base.I32_rotr(l2,f))&-16711936)>>(uint(e)%32))^base.I32_rotr(l2,e)
*(*int32)(unsafe.Add(b,uint32(a+12)))=0
d=1
i= *(*int32)(unsafe.Add(b,uint32(l7)))
j=Fn25605(m,a+12,i,16,9385462)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=d
goto b
}
l=Fn25607(m,a+12,a+8,4)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=d
goto b
}
g=Fn25607(m,a+12,l3,l4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if l5==0{goto c
}
if l6==0{goto c
}
if g==0{goto c
}
p=Fn25607(m,a+12,l5,l6)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
c=d
b:Fn25609(m,a+12)
b=m.M
t=m.ExcPending
if t==0{m.G0=a+16
return c
}
a:return 0
d:r=Fn25608(m,a+12,l1)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c=base.B2i32(r==0)
goto b
c:if g==0{c=d
goto b
}
goto d
goto d
}
func Fn25712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var h,f,a,e,d,i,j,k,l,n,g,o,p,q,r,s int32
var c,t int32
h=m.G0
f=16
a=h-f
m.G0=a
e=8
*(*int32)(unsafe.Add(b,uint32(a+e)))=int32(uint32((l2^base.I32_rotr(l2,f))&-16711936)>>(uint(e)%32))^base.I32_rotr(l2,e)
*(*int32)(unsafe.Add(b,uint32(a+12)))=0
d=1
i= *(*int32)(unsafe.Add(b,uint32(l7)))
j=Fn25605(m,a+12,i,20,9429188)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=d
goto b
}
l=Fn25607(m,a+12,a+8,4)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{c=d
goto b
}
g=Fn25607(m,a+12,l3,l4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if l5==0{goto c
}
if l6==0{goto c
}
if g==0{goto c
}
p=Fn25607(m,a+12,l5,l6)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
c=d
b:Fn25609(m,a+12)
b=m.M
t=m.ExcPending
if t==0{m.G0=a+16
return c
}
a:return 0
d:r=Fn25608(m,a+12,l1)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c=base.B2i32(r==0)
goto b
c:if g==0{c=d
goto b
}
goto d
goto d
}
func Fn25775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,o,f,c,d,i,p,q,j,k,l,g,n,r,h int32
e=0
b= *_i32(a,uint32(l1)+4)
if b==e{goto b
}
f= *_i32(a,uint32(l1))
c=l0+f&255<<2
d=int32(*_u8(a,uint32(c)))
if uint32(d)<=8{goto c
}
if uint32(b)<9{h=e
goto a
}
i=2
p= *_i32(a,uint32(d<<(uint(i)%32))+uint32(_consts[157]))
q=int32(*_u16(a,uint32(c)+2))
j=c+int32(uint32(p&f)>>6)&67108860+q<<(uint(i)%32)
k=int32(*_u8(a,uint32(j)))
if uint32(b-8)<uint32(k){h=e
goto a
}
l=j
g=k+8
d: *_i32(a,uint32(l1))=int32(uint32(f)>>(uint(g)%32))
*_i32(a,uint32(l1)+4)=b-g
n=l
e:r=int32(*_u16(a,uint32(n)+2))
*_i32(a,uint32(l2))=r
h=1
a:return h
b:o=int32(*_u8(a,uint32(l0)))
if o==0{n=l0
goto e
}
return 0
c:if uint32(d)<=uint32(b){l=c
g=d
goto d
}
return 0
}
func Fn25865(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,c,d,k,e,l,n,f,o,p,q,r,g,s int32
var t,u,h int32
i=m.G0
b=i-16
m.G0=b
if l0!=0{goto c
}
d:f=0
o=Fn25846(m,l0,f,f)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto e
}
h=0
f:m.G0=b+16
return h
c:Fn25836(m,l0,b+12,4)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c= *_i32(a,uint32(l0)+220)
d=768
k=int32(*_u8(a,uint32(l0)+391))
if k&32!=0{goto g
}
e=base.B2i32(c&2048==0)
h:if e==0{goto i
}
l= *_i32(a,uint32(l0)+416)
n=Fn14991(m,l,b+12,4)
a=m.M
*_i32(a,uint32(l0)+416)=n
i:goto d
b:return 0
g:e=base.B2i32(c&d!=d)
goto h
e:q=int32(*_u8(a,uint32(b)+12))
r=int32(*_u8(a,uint32(b)+13))
g=int32(*_u8(a,uint32(b)+14))
s=int32(*_u8(a,uint32(b)+15))
if l0==0{goto a
}
if l1==0{goto a
}
*_u8(a,uint32(l1)+43)=uint8(s)
*_u8(a,uint32(l1)+42)=uint8(g)
*_u8(a,uint32(l1)+41)=uint8(r)
*_u8(a,uint32(l1)+40)=uint8(q)
if g!=0{goto j
}
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=u|131072
a:h=3
goto f
j:Fn25808(m,l0,8538810)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
goto a
}
func Fn25868(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,l,b,n,e,f,o,g,p,q,h,r,s,t,i,u int32
var v,w,x,j,y,k,z,c int32
d=0
l=m.G0
b=l-16
m.G0=b
if l0!=0{goto d
}
e:h=0
r=Fn25846(m,l0,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{c=d
goto b
}
t=int32(*_u8(a,uint32(b)+12))
i=t<<24
if i<0{goto f
}
v=int32(*_u8(a,uint32(b)+15))
w=int32(*_u8(a,uint32(b)+13))
x=int32(*_u8(a,uint32(b)+14))
j=v|w<<16|x<<8|i
if l0==0{goto c
}
if l1==0{goto c
}
*_i32(a,uint32(l1)+268)=j
y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=y|1
c:k=3
z= *_i32(a,uint32(l0)+536)
if z!=0{c=k
goto b
}
*_i32(a,uint32(l0)+536)=j
c=k
b:m.G0=b+16
return c
d:Fn25836(m,l0,b+12,4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e= *_i32(a,uint32(l0)+220)
f=768
o=int32(*_u8(a,uint32(l0)+391))
if o&32!=0{goto g
}
g=base.B2i32(e&2048==0)
h:if g==0{goto i
}
p= *_i32(a,uint32(l0)+416)
q=Fn14991(m,p,b+12,4)
a=m.M
*_i32(a,uint32(l0)+416)=q
i:goto e
a:return 0
g:g=base.B2i32(e&f!=f)
goto h
f:Fn25816(m,l0,9018971)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=d
goto b
}
func Fn26209(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,s,c,i,t,j,e,u,f,g,k,v,w,l,n int32
var o,x,d,p,y,q,r,z int32
b=0
for{if b==12{break
}
q=b+(l0+14156)
r= *_i32(a,uint32(q))
if r!=0{z= *_i32(a,uint32(r-4))
Fn38023(m,z)
a=m.M
}else{}
*_i32(a,uint32(q))=0
b=b+4
continue
break
}
h=0
s= *_i32(a,uint32(l0)+uint32(_consts[158]))
Fn26114(m,s)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[158]))=h
c=h
for{if c==12{break
}
i=l0+14144+c
t= *_i32(a,uint32(i))
Fn26114(m,t)
a=m.M
*_i32(a,uint32(i))=0
c=c+4
continue
break
}
j= *_i32(a,uint32(l2))
if j!=0{Fn26114(m,j)
a=m.M
*_i32(a,uint32(l2))=0
}else{}
e= *_i32(a,uint32(l0)+uint32(_consts[159]))
if e<2{}else{u= *_i32(a,uint32(l1))
if u==0{}else{f=e
g=e*420-412
for{if f<=1{break
}
w= *_i32(a,uint32(l1))
l=w+g
n=l+12
o=0
x= *_i32(a,uint32(n))
Fn26114(m,x)
a=m.M
*_i32(a,uint32(n))=o
d=o
for{if d==12{break
}
p=l+d
y= *_i32(a,uint32(p))
Fn26114(m,y)
a=m.M
*_i32(a,uint32(p))=0
d=d+4
continue
break
}
f=f-1
g=g-420
continue
break
}
k= *_i32(a,uint32(l1))
if k!=0{v= *_i32(a,uint32(k-4))
Fn38023(m,v)
a=m.M
}else{}
*_i32(a,uint32(l1))=0
}
}
return
}
func Fn26765(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){k:=m.M
var b,c,d,n,e,f,g,o,l,h,p,i,j,a int32
b=l4
c=l2
d=0
for{if c!=0{n=int32(*(*uint16)(unsafe.Add(k,uint32(b))))
b=b+2
c=c-1
d=d+n
continue
}
break
break
}
e=l5
f=l3
g=d
for{if f!=0{o=int32(*(*uint16)(unsafe.Add(k,uint32(e))))
e=e+2
f=f-1
g=g+o
continue
}
break
break
}
l=l2+l3
h=1
p=base.I32_div_u_s(g+int32(uint32(l)>>(uint(h)%32)),l)
i=l0
j=0
for{if base.B2i32(l3==j)==0{a=0
for{if base.B2i32(l2<<(uint(h)%32)==a)==0{*(*uint16)(unsafe.Add(k,uint32(i+a)))=uint16(p)
a=a+2
continue
}
break
break
}
i=i+l1<<(uint(h)%32)
j=j+1
continue
}
break
break
}
return
}
func Fn26792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var j,e,k,b,d,f,l,c,n,o,g,t,u,p,q,r int32
var h,i,s int32
j=3
if j<=l6{e=j
}else{e=l6
}
if e<l5{k=l5
}else{k=e
}
b=l5*1336+l0+8
d=l5
f=l5<<2+l2+40
for{if d==k{break
}
l=4
c=b+l
n= *_i32(a,uint32(f))
o=0
g=base.B2i32(o<d)<<2
t= *_i32(a,uint32(l2+16+g))
u= *_i32(a,uint32(g+(l2+24)))
p= *_i32(a,uint32(g+(l2+32)))
q= *_i32(a,uint32(b-l))
r= *_i32(a,uint32(b))
if l3&1==o{h=l3
}else{if r==0{h=l3
}else{h=l3-base.B2i32(int32(1)<<(uint(l1)%32)&131077!=0)
}
}
if l4&1==0{i=l4
}else{if q==0{i=l4
}else{i=l4-base.B2i32(int32(1)<<(uint(l1)%32)&65539!=0)
}
}
s=2
*_i32(a,uint32(c)+16)=p
*_i32(a,uint32(c)+12)=u
*_i32(a,uint32(c)+8)=t
*_i32(a,uint32(c)+4)=n
*_i32(a,uint32(c))=n+p*(h<<(uint(s)%32)>>(uint(r)%32))+i<<(uint(s)%32)>>(uint(q)%32)
b=b+1336
d=d+1
f=f+4
continue
break
}
return
}
func Fn26824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{var b,a,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s int32
b=l4-l7
a=31
c=b>>(uint(a)%32)
d=1
e=l5-l6
f=e>>(uint(a)%32)
g=l2-l3
h=g>>(uint(a)%32)
i=l3-l4
j=i>>(uint(a)%32)
k=l4-l5
l=k>>(uint(a)%32)
n=l7-l6
o=n>>(uint(a)%32)
p=l8-l7
q=p>>(uint(a)%32)
r=l9-l8
s=r>>(uint(a)%32)
return 0-base.B2i32(uint32(int32(uint32(b^c-c)>>(uint(d)%32))+(e^f-f)<<(uint(d)%32))<=uint32(l1))&(base.B2i32(uint32(g^h-h)<=uint32(l0))&base.B2i32(uint32(i^j-j)<=uint32(l0))&base.B2i32(uint32(k^l-l)<=uint32(l0))&base.B2i32(uint32(n^o-o)<=uint32(l0))&base.B2i32(uint32(p^q-q)<=uint32(l0))&base.B2i32(uint32(r^s-s)<=uint32(l0)))
}
func Fn26827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,r,e,V,v,s,f,g,h,i,j,k,l,n,w,x int32
var y,c,z,A,B,C,D,E,F,G,H,I,J,K,W,o int32
var p,L,N,O,P,q,Q,R,S,t,T,d,X,u,Y,U int32
var Z,aa int32
b=l0-3
r=4
b:if r==0{return
}
e=int32(*_u8(a,uint32(l3)))
V=int32(*_u8(a,uint32(l2)))
v=int32(*_u8(a,uint32(b)))
s=1
f=b+s
g=int32(*_u8(a,uint32(f)))
h=b+2
i=int32(*_u8(a,uint32(h)))
j=b+3
k=int32(*_u8(a,uint32(j)))
l=b+4
n=int32(*_u8(a,uint32(l)))
w=b+5
x=int32(*_u8(a,uint32(w)))
y=v-g
c=31
z=y>>(uint(c)%32)
A=g-i
B=A>>(uint(c)%32)
C=n-k
D=C>>(uint(c)%32)
E=x-n
F=E>>(uint(c)%32)
G=g-n
H=G>>(uint(c)%32)
I=i-k
J=I>>(uint(c)%32)
K=0-base.B2i32(uint32(y^z-z)<=uint32(e))&base.B2i32(uint32(A^B-B)<=uint32(e))&base.B2i32(uint32(C^D-D)<=uint32(e))&base.B2i32(uint32(E^F-F)<=uint32(e))&base.B2i32(uint32(int32(uint32(G^H-H)>>(uint(s)%32))+(I^J-J)<<(uint(s)%32))<=uint32(V))
W=int32(*_u8(a,uint32(l4)))
o=1
p=3
if K==0{goto a
}
if 0-base.B2i32(uint32(g-i+o)<uint32(p))&base.B2i32(uint32(n-k+o)<uint32(p))&base.B2i32(uint32(v-i+o)<uint32(p))&base.B2i32(uint32(x-k+o)<uint32(p))==0{goto a
}
L=int32(*_u8(a,uint32(w)))
N=int32(*_u8(a,uint32(l)))
O=int32(*_u8(a,uint32(j)))
P=int32(*_u8(a,uint32(f)))
q=1
Q=P<<(uint(q)%32)
R=int32(*_u8(a,uint32(h)))
S=4
t=R<<(uint(q)%32)+S
T=int32(*_u8(a,uint32(b)))
d=3
X=int32(uint32(O+(Q+(t+T*d)))>>(uint(d)%32))
*_u8(a,uint32(f))=uint8(X)
u=O<<(uint(q)%32)
Y=int32(uint32(N+(u+(T+t+Q)))>>(uint(d)%32))
*_u8(a,uint32(h))=uint8(Y)
U=N<<(uint(q)%32)
Z=int32(uint32(L+(U+(t+P+u)))>>(uint(d)%32))
*_u8(a,uint32(j))=uint8(Z)
aa=int32(uint32(R+u+U+L*d+S)>>(uint(d)%32))
*_u8(a,uint32(l))=uint8(aa)
c:b=b+l1
r=r-1
goto b
a:Fn26811(m,K,W,f,h,j,l)
a=m.M
goto c
}
func Fn27070(m*base.Module,l0 int32){a:=m.M
var b,e,f,l,d,n,g,o,h,p,i,c,j,k,q int32
b=0
for{if b!=8{e=b+(l0+252900)
f= *_i32(a,uint32(e))
l= *_i32(a,uint32(l0)+uint32(_consts[160]))
if l!=0{d=f<<1
}else{d=f
}
if d!=0{n= *_i32(a,uint32(d-4))
Fn38023(m,n)
a=m.M
}else{}
*_i32(a,uint32(e))=0
b=b+4
continue
}
break
break
}
*_i64(a,uint32(l0)+uint32(_consts[161]))=0
g= *_i32(a,uint32(l0)+uint32(_consts[162]))
if g!=0{o= *_i32(a,uint32(g-4))
Fn38023(m,o)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[162]))=0
h= *_i32(a,uint32(l0)+uint32(_consts[163]))
if h!=0{p= *_i32(a,uint32(h-4))
Fn38023(m,p)
a=m.M
}else{}
i=0
*_i32(a,uint32(l0)+uint32(_consts[163]))=i
c=i
for{if c==8{break
}
j=c+(l0+252924)
k= *_i32(a,uint32(j))
if k!=0{q= *_i32(a,uint32(k-4))
Fn38023(m,q)
a=m.M
}else{}
*_i32(a,uint32(j))=0
c=c+4
continue
break
}
return
}
func Fn27081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+uint32(_consts[164]))
if l1!=0{goto d
}
o= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+12)=o
p= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+8)=p
b:Fn27082(m,l0,l3,b+12,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(b)+8)
Fn27083(m,l0,r,s,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn27085(m,l0,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn27086(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=b+16
return
d:e= *_i32(a,uint32(c))
f= *_i32(a,uint32(c)+4)
Fn27084(m,l3,e,f,b+12,b+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(c)+8)
if h<=i{goto e
}
c:l= *_i32(a,uint32(l0)+44)
Fn26098(m,l,7,8580210,0)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
e:j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(c)+12)
if j<=k{goto b
}
goto c
goto c
}
func Fn27099(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,e,b,f,c,g,i int32
h=m.G0
d=h-16
m.G0=d
e=l0+220
b= *_i32(a,uint32(l0))
f=d+12
if f==0{base.Wasm_trap_unreachable()
for{}
}else{*_i32(a,uint32(e)+4)=1
*_i32(a,uint32(e))=f
*_i32(a,uint32(b)+uint32(_consts[165]))=17317
*_i32(a,uint32(b)+uint32(_consts[166]))=17318
c=17319
*_i32(a,uint32(b)+uint32(_consts[167]))=c
*_i32(a,uint32(b)+uint32(_consts[168]))=c
*_i32(a,uint32(b)+uint32(_consts[169]))=c
*_i32(a,uint32(b)+uint32(_consts[170]))=c
*_i32(a,uint32(b)+uint32(_consts[168]))=17320
*_i32(a,uint32(b)+uint32(_consts[170]))=17321
*_i32(a,uint32(b)+uint32(_consts[165]))=17322
*_i32(a,uint32(b)+uint32(_consts[166]))=17323
*_i32(a,uint32(b)+uint32(_consts[167]))=17324
*_i32(a,uint32(b)+uint32(_consts[169]))=17325
g=0
*_i32(a,uint32(l0)+216)=g
i= *_i32(a,uint32(b)+uint32(_consts[171]))
m.G0=d+16
return base.B2i32(i==g)
}
}
func Fn27135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var A,B,Z,aa,C,b,c,ab,ac,g,D,d,n,E,ad,F int32
var G,H,ae,I,J,K,af,ag,o,h,p,i,q,r,L,N int32
var O,e,s,j,P,t,ah,ai,aj,Q,ak,al,R,am,an,ao int32
var u,S,T,ap,U,aq,V,ar,as,at,au,av,k,v,W,w int32
var X,f,l,x,y,aw,Y,z,ax,ay,az,aA,aB,aC int32
A= *_i32(a,uint32(l0)+uint32(_consts[172]))
*_i32(a,uint32(l1)+4076)=A
B=l2*A
Z= *_i32(a,uint32(l0)+uint32(_consts[173]))
*_i32(a,uint32(l1)+4072)=B+Z+l3
aa= *_i32(a,uint32(l0)+uint32(_consts[174]))
C=2
*_i32(a,uint32(l1)+4048)=aa+B<<(uint(C)%32)+l3<<(uint(C)%32)
b=int32(*_u8(a,uint32(l6)+uint32(_consts[175])))
c=int32(*_u8(a,uint32(l6)+uint32(_consts[176])))
ab= *_i32(a,uint32(l0)+uint32(_consts[177]))
ac=int32(*_u8(a,uint32(ab)+77))
if ac!=0{goto h
}
g=3
i:D=2
d=l1+133
n=g
j:if n!=0{goto k
}
K=l1+4024
af= *_i32(a,uint32(l0)+uint32(_consts[178]))
ag= *_i32(a,uint32(l0)+uint32(_consts[179]))
o=0
*_i32(a,uint32(l1)+4)=l3
*_i32(a,uint32(l1))=l2
h=5
*_i32(a,uint32(l1)+4088)=o-l2<<(uint(h)%32)
*_i32(a,uint32(l1)+4080)=o-l3<<(uint(h)%32)
p= *_i32(a,uint32(K))
i=base.B2i32(p<l2)
*_u8(a,uint32(l1)+4052)=uint8(i)
*_u8(a,uint32(l1)+4054)=uint8(i)
q= *_i32(a,uint32(K)+8)
r=base.B2i32(q<l3)
*_u8(a,uint32(l1)+4053)=uint8(r)
*_i32(a,uint32(l1)+4092)=(af-(l2+c))<<(uint(h)%32)
L=l3+b
*_i32(a,uint32(l1)+4084)=(ag-L)<<(uint(h)%32)
N=1
if uint32(N)<uint32(b){goto l
}
O=base.B2i32(q<l3-N)
m:e= *_i32(a,uint32(l1)+1356)
if e!=0{goto n
}
s=r
o: *_u8(a,uint32(l1)+4055)=uint8(s)
j= *_i32(a,uint32(l1)+1360)
if j==0{t=i
goto a
}
if 1<uint32(c){t=i
goto a
}
P=base.B2i32(p<l2-1)
*_u8(a,uint32(l1)+4054)=uint8(P)
t=P
a:if p<l2{goto p
}
Q=o
q: *_i32(a,uint32(l1)+4060)=Q
if q<l3{goto r
}
R=0
s: *_i32(a,uint32(l1)+4056)=R
if l2&1!=0{goto b
}
if c&1==0{goto b
}
if j!=0{goto t
}
b:if b&1==0{goto c
}
if l3&1!=0{goto c
}
am=base.B2i32(e==0)
*_u8(a,uint32(l1)+12)=uint8(am)
if e==0{goto d
}
e:as=0
*_u8(a,uint32(l1)+uint32(_consts[180]))=uint8(as)
*_u8(a,uint32(l1)+uint32(_consts[181]))=uint8(b)
*_u8(a,uint32(l1)+uint32(_consts[182]))=uint8(c)
if uint32(c)<=uint32(b){goto f
}
if L&(c-1)!=0{goto f
}
at=1
*_u8(a,uint32(l1)+uint32(_consts[180]))=uint8(at)
f:au=0
*_u8(a,uint32(l1)+uint32(_consts[183]))=uint8(au)
if uint32(b)<=uint32(c){goto g
}
if(b-1)&l2!=0{goto g
}
av=1
*_u8(a,uint32(l1)+uint32(_consts[183]))=uint8(av)
g:k= *_i32(a,uint32(l0)+uint32(_consts[184]))
v=0
W=3
if W<=g{goto u
}
w=g
v:if w<v{goto w
}
X=w
x:f=l1+24
l=v
x=k+1268
y:if l==X{goto z
}
y=4
aw= *_i32(a,uint32(x))
Y=0
z=base.B2i32(Y<l)<<2
ax= *_i32(a,uint32(k+1244+z))
ay= *_i32(a,uint32(z+(k+1252)))
az= *_i32(a,uint32(z+(k+1260)))
aA= *_i32(a,uint32(f-y))
aB= *_i32(a,uint32(f))
Fn26793(m,f+y,l6,aw,ax,ay,az,l2,l3,Y,aA,aB)
a=m.M
f=f+1336
l=l+1
x=x+y
goto y
h:g=1
goto i
k:E=4
ad= *_i32(a,uint32(d-109))
F=int32(uint32(c<<(uint(D)%32))>>(uint(ad)%32))&255
if uint32(F)<=uint32(E){goto A
}
G=F
B: *_u8(a,uint32(d))=uint8(G)
H=4
ae= *_i32(a,uint32(d-113))
I=int32(uint32(b<<(uint(D)%32))>>(uint(ae)%32))&255
if uint32(I)<=uint32(H){goto C
}
J=I
D: *_u8(a,uint32(d-1))=uint8(J)
d=d+1336
n=n-1
goto j
A:G=E
goto B
C:J=H
goto D
l:O=r
goto m
n:s=O
goto o
p:ah= *_i32(a,uint32(l1)+4048)
ai= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(ah-ai<<2))
Q=aj
goto q
r:ak= *_i32(a,uint32(l1)+4048)
al= *_i32(a,uint32(ak-4))
R=al
goto s
t:ar=0
*_u8(a,uint32(l1)+12)=uint8(ar)
goto e
d:ao= *_i32(a,uint32(l1)+4048)
u= *_i32(a,uint32(l1)+8)
S=ao-(u*(l2&j)+l3&e)<<2
T=0
if t!=0{goto E
}
U=T
F: *_i32(a,uint32(l1)+4068)=U
if s!=0{goto G
}
V=T
H: *_i32(a,uint32(l1)+4064)=V
goto e
c:an=1
*_u8(a,uint32(l1)+12)=uint8(an)
goto d
E:ap= *_i32(a,uint32(S+(e-u)<<2))
U=ap
goto F
G:aq= *_i32(a,uint32(S+j*u<<2-4))
V=aq
goto H
z:Fn27134(m,l0,l1,l4,l6)
a=m.M
aC=m.ExcPending
if aC!=0{goto I
}
return
u:w=W
goto v
w:X=v
goto x
I:return
}
func Fn27147(m*base.Module,l0 int32)int32{a:=m.M
var j,b,c,k,d,e,s,t,f,u,v,g,l,n,o,p int32
var h,w,q,x,r,i int32
j=0
b= *_i32(a,uint32(l0)+4056)
c= *_i32(a,uint32(l0)+4060)
k=int32(*_u8(a,uint32(l0)+4053))
d=int32(*_u8(a,uint32(l0)+4052))
if k&d&1!=0{e=0
s=int32(*_u8(a,uint32(c)+155))
if s&128==e{t=int32(*_i8(a,uint32(c)+16))
f=base.B2i32(t<=0)
}else{f=e
}
u=int32(*_u8(a,uint32(b)+155))
if u&128==0{v=int32(*_i8(a,uint32(b)+16))
g=base.B2i32(v<=0)
}else{g=e
}
l=1
n=(g|f)&l
if f&l!=0{o=3
}else{o=n
}
if g!=0{p=o
}else{p=n
}
return p
}
if(d|k)&255==0{i=j
}else{if d&1!=0{h=c
}else{h=b
}
w=int32(*_u8(a,uint32(h)+155))
if w&128!=0{i=j
}else{q=0
x=int32(*_i8(a,uint32(h)+16))
if x<=q{r=2
}else{r=q
}
i=r
}
}
return i
}
func Fn27219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,r,t,c,d,e,f,g,h,i,u,b,j,k int32
var l,s,n int32
o=0
p=8
if l1==o{n=p
}else{if l2==0{n=p
}else{if l0==0{q=1
*_i32(a,uint32(l2))=q
*_i32(a,uint32(l1))=q
}else{r=0
*_i32(a,uint32(l1))=r
*_i32(a,uint32(l2))=r
t= *_i32(a,uint32(l1))
d=4
f=o
h=t
c=d
e=f
g=h
for{if c!=0{i=1
d=c-i
f=e+i
h=g+int32(uint32(l0)>>(uint(e|8)%32))&i
c=d
e=f
g=h
continue
}
break
break
}
*_i32(a,uint32(l1))=g
u= *_i32(a,uint32(l2))
j=0
l=u
b=j
k=l
for{if base.B2i32(b==8)==0{s=1
j=b+s
l=k+int32(uint32(l0)>>(uint(b)%32))&s
b=j
k=l
continue
}
break
break
}
*_i32(a,uint32(l2))=k
}
n=0
}
}
return n
}
func Fn28616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var e,f,h,i,j,a,c,d,k,g,l,n int32
e=0
*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[185])))=e
if l3!=0{f=l0+15376
}else{f=l0+15636
}
h=l1>>(uint(l2)%32)
if l3!=0{i=15324
}else{i=15328
}
j= *(*int32)(unsafe.Add(b,uint32(l0+i)))
a=0
c=e
d=e
k=h
for{if l1<=d{break
}
if 63<uint32(a){break
}
*(*int32)(unsafe.Add(b,uint32(c+f)))=d
g=k+base.B2i32(a==int32(int64(int32(1)<<(uint(l2)%32)-l1)+int64(h<<(uint(l2)%32))))
if g<j{l=g
}else{l=j
}
a=a+1
c=c+4
d=l+d
k=g
continue
break
}
if l3!=0{n=15316
}else{n=15320
}
*(*int32)(unsafe.Add(b,uint32(l0+n)))=a
*(*int32)(unsafe.Add(b,uint32(c+f)))=l1
return
}
func Fn29065(m*base.Module,l0 int32){a:=m.M
var f,g,b,h,i,j,c,k,l,n,w,x,y,z,A,o int32
var p,e,q,r,s,d,t,u,B,v int32
f= *_i32(a,uint32(l0)+uint32(_consts[186]))
g= *_i32(a,uint32(l0)+uint32(_consts[187]))
if g<f{goto c
}
b=g
d:h=16
if b<=h{goto e
}
i=b
f:j= -1
g:c=j+1
if i<<(uint(c)%32)<1023{j=c
goto g
}
k=9
if uint32(k)<=uint32(c){goto h
}
l=c
i: *_i32(a,uint32(l0)+uint32(_consts[188]))=l
n= *_i32(a,uint32(l0)+uint32(_consts[189]))
if n==0{goto b
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[190])))
if w&253!=0{goto j
}
v=b
k: *_i32(a,uint32(l0)+uint32(_consts[193]))=v
b:return
c:b=f
goto d
e:i=h
goto f
h:l=k
goto i
j:x= *_i32(a,uint32(l0)+uint32(_consts[191]))
if x==0{goto l
}
m:if n<2{goto a
}
o= *_i32(a,uint32(l0)+uint32(_consts[193]))
if o== -1{goto a
}
p=o<<1
if b<p{goto n
}
e=p
o:q=16
if e<=q{goto p
}
r=e
q:s= -1
r:d=s+1
if r<<(uint(d)%32)<1023{s=d
goto r
}
t=9
if uint32(t)<=uint32(d){goto s
}
u=d
t: *_i32(a,uint32(l0)+uint32(_consts[188]))=u
a:B=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
if B!=1{goto b
}
v= -1
goto k
l:y= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
A=int32(*_u8(a,uint32(y+z)+256))
if A!=6{goto a
}
goto m
n:e=b
goto o
p:r=q
goto q
s:u=t
goto t
}
func Fn29087(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,c,k,d,l,n,b,o,p,e int32
f=int32(*_u8(a,uint32(l0)+uint32(_consts[195])))
if f!=2{goto a
}
g=int32(*_u8(a,uint32(l0)+uint32(_consts[196])))
if g==0{goto b
}
h= *_i32(a,uint32(l0)+uint32(_consts[203]))
if base.F64_le(base.F64_add(base.F64_mul(base.F64_convert_i32_s(h),float64(-0.25)),float64(1)),float64(0))!=0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[204]))
if i==0{goto b
}
j= *_i32(a,uint32(l0)+uint32(_consts[205]))
if j==0{goto a
}
b:c= *_i32(a,uint32(l0)+uint32(_consts[197]))
if c==0{goto c
}
e=c
d: *_i32(a,uint32(l0)+uint32(_consts[202]))=e
a:return
c:k= *_i32(a,uint32(l0)+uint32(_consts[198]))
d=int32(*_u8(a,uint32(k)+28))
l=int32(*_u8(a,uint32(d)+uint32(_consts[199])))
n=int32(*_u8(a,uint32(d)+uint32(_consts[200])))
b=Fn26111(m,8,l*n<<4)
a=m.M
if b==0{goto e
}
f: *_i32(a,uint32(l0)+uint32(_consts[197]))=b
e=b
goto d
e:o= *_i32(a,uint32(l0)+uint32(_consts[201]))
Fn26098(m,o,2,8702390,0)
a=m.M
p=m.ExcPending
if p==0{goto f
}
return
}
func Fn29399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,n,o,p,h,i,c,j,k,d,e,f,q,l int32
g=l2*l3
b=g*l1
n= *_i32(a,uint32(l0))
if n<b{goto b
}
c: *_i32(a,uint32(l0)+16)=l2
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
c=1
if l1<=c{goto d
}
j=l1
e:k=g<<2
d=j-1
e=l0+24
f=k
f:if d==0{l=c
goto a
}
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(e))=q+f
d=d-1
e=e+4
f=f+k
goto f
a:return l
b:o= *_i32(a,uint32(l0))
if o!=0{goto g
}
h:i=Fn26111(m,8,b<<2)
a=m.M
*_i32(a,uint32(l0)+20)=i
if i==0{goto i
}
*_i32(a,uint32(l0))=b
goto c
g:p= *_i32(a,uint32(l0)+20)
Fn26114(m,p)
a=m.M
h=0
*_i32(a,uint32(l0))=h
*_i32(a,uint32(l0)+20)=h
goto h
i:l=0
goto a
d:j=c
goto e
}
func Fn29507(m*base.Module,l0 int32){a:=m.M
var f,b,A,B,q,C,r,s,g,h,D,E,c,i,t,F int32
var G,j,H,I,J,u,v,K,L int32
var N,O,k,l,d,w,n,x,P,Q,y,o,e,z,p,R int64
var S,T float64
f=0
b= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+uint32(_consts[191]))
if A==f{N= *_i64(a,uint32(b)+uint32(_consts[206]))
k=N-base.I64_extend_i32_s(f)
}else{O= *_i64(a,uint32(b)+uint32(_consts[206]))
B= *_i32(a,uint32(l0)+uint32(_consts[207]))
k=O+base.I64_extend_i32_s(B-f)
}
l= *_i64(a,uint32(b)+uint32(_consts[208]))
if k<l{d=k
}else{d=l
}
*_i64(a,uint32(b)+uint32(_consts[206]))=d
q= *_i32(a,uint32(l0)+uint32(_consts[209]))
if q==1{w=0-l
if w<d{n=d
}else{n=w
}
*_i64(a,uint32(b)+uint32(_consts[206]))=n
x=n
}else{x=d
}
*_i64(a,uint32(b)+uint32(_consts[210]))=x
C= *_i32(a,uint32(b)+uint32(_consts[211]))
if C==0{}else{r= *_i32(a,uint32(l0)+uint32(_consts[212]))
s= *_i32(a,uint32(l0)+uint32(_consts[213]))
g=r+1
h=r*13568+22808
for{if s<=g{break
}
D= *_i32(a,uint32(l0)+uint32(_consts[214]))
E= *_i32(a,uint32(l0)+uint32(_consts[215]))
c=D+E*s*13568+h
P= *_i64(a,uint32(c)+uint32(_consts[216]))
S= *_f64(a,uint32(c)+uint32(_consts[217]))
T=Fn37889(m,base.F64_div(base.F64_convert_i64_s(P),S))
a=m.M
i=c+216
Q= *_i64(a,uint32(i))
y=Q+base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(T)-f)
o= *_i64(a,uint32(c))
if y<o{e=y
}else{e=o
}
*_i64(a,uint32(i))=e
t=c+184
*_i64(a,uint32(t))=e
if q==1{z=0-o
if z<e{p=e
}else{p=z
}
*_i64(a,uint32(t))=p
*_i64(a,uint32(i))=p
}else{}
g=g+1
h=h+13568
continue
break
}
}
*_i64(a,uint32(l0)+uint32(_consts[218]))=0
*_i32(a,uint32(l0)+uint32(_consts[219]))=1
F= *_i32(a,uint32(l0)+uint32(_consts[207]))
*_i32(a,uint32(l0)+uint32(_consts[220]))=F
R= *_i64(a,uint32(l0)+uint32(_consts[186]))
*_i64(a,uint32(l0)+uint32(_consts[221]))=R
G= *_i32(a,uint32(l0)+uint32(_consts[222]))
if G!=0{*_i64(a,uint32(l0)+uint32(_consts[223]))=0
}else{}
j= *_i32(a,uint32(l0)+uint32(_consts[224]))
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+uint32(_consts[211]))
if I==0{}else{if j<2{}else{J= *_i32(a,uint32(l0)+uint32(_consts[215]))
u=l0+J
v=1
*_u8(a,uint32(u)+uint32(_consts[225]))=uint8(v)
*_u8(a,uint32(u)+uint32(_consts[226]))=uint8(v)
}
}
K= *_i32(a,uint32(l0)+uint32(_consts[215]))
if K==j-1{*_i32(a,uint32(l0)+uint32(_consts[227]))=j
}else{}
L= *_i32(a,uint32(l0)+uint32(_consts[213]))
*_i32(a,uint32(l0)+uint32(_consts[228]))=L
return
}
func Fn29543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var d,f,b,g,c,h,i,j,k int32
var l,n,e,o int64
d=l10
f=m.G0
b=f-32
m.G0=b
*_u8(a,uint32(l1)+64)=uint8(d)
g= *_i32(a,uint32(l4+d<<2))
c=int32(*_u8(a,uint32(l11)+uint32(_consts[229])))
Fn26806(m,l0+243744,l2,l11,0,l5,l6,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn26807(m,l2,l11,0,l7,c,l6,c)
a=m.M
Fn29546(m,l0,l11,l3,l2,b+28,b+16,b+27,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
l= *_i64(a,uint32(b)+16)
n=int64(*_i32(a,uint32(l3)+uint32(_consts[230])))
j= *_i32(a,uint32(b)+28)
e=l<<7+(n*base.I64_extend_i32_s(g+j)+256)>>9
o= *_i64(a,uint32(l9))
if e<o{goto b
}
c:m.G0=b+32
return
a:return
b: *_i64(a,uint32(l9))=e
k=int32(*_u8(a,uint32(l1)+64))
*_u8(a,uint32(l8))=uint8(k)
goto c
}
func Fn29544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var j,k,b,c,l,d,n,e,f,o,p,q,r,g int32
var h,i int64
if l3<0{return 9223372036854775807
}
j=int32(*_u8(a,uint32(l1)+uint32(_consts[231])))
h=Fn29721(m,l0,l2,l4,l3,l1,j)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
if h!=9223372036854775807{b= *_i32(a,uint32(l2)+uint32(_consts[232]))
c= *_i32(a,uint32(l2)+uint32(_consts[233]))
if c!=0{l=int32(*_u8(a,uint32(c)+132))
d=l
}else{d=0
}
if b!=0{n=int32(*_u8(a,uint32(b)+132))
e=n
}else{e=0
}
f=e+d
o=int32(*_u8(a,uint32(l4)+32))
if o!=0{p= *_i32(a,uint32(l2+f<<3)+uint32(_consts[234]))
g=p
}else{q= *_i32(a,uint32(l4))
r= *_i32(a,uint32(l2+f<<3)+uint32(_consts[235]))
g=q+r
}
*_i32(a,uint32(l4))=g
i=h
}else{i=9223372036854775807
}
return i
}
func Fn29615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,c,d,j,b,r,s,f,k,e,l,n,o,p,g,q int32
var t,u,v,h int32
i=0
c=int32(*_i8(a,uint32(l2)))
d=int32(*_i8(a,uint32(l2)+1))
if d<=i{f=c
goto a
}
j=5
if base.B2i32(c<j)&base.B2i32(uint32(j)<=uint32(d))!=0{goto c
}
b=0
f:if b==9{goto c
}
r=int32(*_u8(a,uint32(b)+uint32(_consts[236])))
if r==c&255{goto g
}
h:b=b+1
goto f
i:k=base.I32_extend8_s(f)&255
e=int32(*_u8(a,uint32(l0+k)+1160))
switch l3-13{case 0:h=i
goto d
case 1:goto j
case 2:goto k
default:}
b:h=0
d:return h
a:goto i
c:f=d<<2+c-13
goto a
l:f=b+20
goto a
g:s=int32(*_u8(a,uint32(b)+uint32(_consts[237])))
if s==d&255{goto l
}
goto h
e:return 1
k:switch e{case 0:h=1
goto d
case 1:goto b
default:}
if l1!=0{goto m
}
l=0
n:n=4
if uint32(n)<=uint32(e){goto o
}
o=e
p:p=o+1
g=l0+k<<5+l
q:q=p-1
if q==0{goto b
}
t= *_i32(a,uint32(g))
u=int32(*_i8(a,uint32(l1+l2)))
v= *_i32(a,uint32(l0+1192+u<<2))
if v!=t{p=q
g=g+8
goto q
}
goto e
j:if 2<=uint32(e){goto b
}
goto e
m:l=4
goto n
o:o=n
goto p
}
func Fn29765(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,o,p,e,c,f,g,h,i,q,r,j,k,l,n int32
var s int32
d=15
if uint32(d)<=uint32(l0){goto a
}
b=l0
b:if uint32(l0)<=15{goto c
}
c=l0-14
f= *_i32(a,uint32(l2))
if 45<uint32(l0){goto d
}
g=c
h=f
e:i=g<<2
q= *_i32(a,uint32(i)+uint32(_consts[238]))
r= *_i32(a,uint32(i)+uint32(_consts[239]))
k=h+q
l=r
f: *_i32(a,uint32(l2))=k
n=l
g:s= *_i32(a,uint32(l1+b<<2-12))
return s+n
a:b=d
goto b
d:if c&(l0-15)!=0{goto h
}
j=1024
i:k=f+j
l=base.I32_clz(c)<<10^32256
goto f
c:o= *_i32(a,uint32(l2))
p= *_i32(a,uint32(l1+b<<2)+40)
e=o+p
*_i32(a,uint32(l2))=e
if l0==15{g=1
h=e
goto e
}
n=0
goto g
h:j=0
goto i
}
func Fn29781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32,l6 int32,l7 int32,l8 int32)int64{a:=m.M
var r,b,s,c,t,u,v,w,e,k,f,x,y,z,A,h int32
var B,l,C,D,E,F,G,n,H,I,J,K,L,d,o,N int32
var O,i,p,P,Q,R int32
var S,q,g,T,j int64
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l1)+uint32(_consts[217]))
c= *_i32(a,uint32(s))
t=Fn29743(m,l0,l1,b+8,l2,l4)
a=m.M
u=m.ExcPending
if u!=0{return 0
}
if t==0{j=9223372036854775807
}else{v= *_i32(a,uint32(b)+8)
w=m.G0
e=w-32
m.G0=e
k=int32(*_u8(a,uint32(c)+3))
f=int32(*_u8(a,uint32(c)+131))
x=int32(*_u8(a,uint32(l0)+uint32(_consts[240])))
y=int32(*_u8(a,uint32(c)))
z=Fn27170(m,x,y)
a=m.M
if z==0{d=l3
}else{if k!=0{d=l3
}else{A=int32(*_u8(a,uint32(c)+130))
h=0
B= *_i32(a,uint32(l1+base.B2i32(A!=h)<<3+base.B2i32(f!=h)<<2)+uint32(_consts[241]))
l=B+l3
if f==h{d=l
}else{C=int32(*_u8(a,uint32(l2)+uint32(_consts[242])))
D= *_i32(a,uint32(l1+C*28+f<<2)+uint32(_consts[243]))
E= *_i32(a,uint32(l1)+1688)
F=int32(*_u8(a,uint32(E)))
G=Fn29335(m,f,F)
a=m.M
n=1
H=Fn27146(m,l1+224,n,e)
a=m.M
I= *_i32(a,uint32(l0)+uint32(_consts[198]))
J= *_i32(a,uint32(I)+72)
K=Fn29323(m,c+82,e,H,J)
a=m.M
L=Fn29697(m,l1,n,l2)
a=m.M
d=D+l+G+K+L
}
}
}
if uint32(l2)<3{i=d
}else{o=int32(*_u8(a,uint32(k)+uint32(_consts[244])))
if uint32((o-9)&255)<248{i=d
}else{N=int32(*_i8(a,uint32(c)+77))
O= *_i32(a,uint32(l1+o*28+N<<2)+uint32(_consts[245]))
i=O+d
}
}
m.G0=e+32
p=v+i
S=int64(*_i32(a,uint32(l1)+uint32(_consts[230])))
q= *_i64(a,uint32(b)+16)
g=(base.I64_extend_i32_s(p)*S+256)>>9+q<<7
T= *_i64(a,uint32(l8))
if T<=g{j=g
}else{*_i64(a,uint32(l8))=g
P=int32(*_i8(a,uint32(c)+77))
*_i32(a,uint32(l7))=P
*_i32(a,uint32(l5))=p
*_i64(a,uint32(l6)+8)=q
Q=int32(*_u8(a,uint32(b)+40))
*_u8(a,uint32(l6)+32)=uint8(Q)
R= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l6))=R
j=g
}
}
m.G0=b+48
return j
}
func Fn29786(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,n,o,p,g,q,r,s,c,t,u,v,d,h,w int32
var i,j,k,l,e int32
f=0
b= *_i32(a,uint32(l1)+84)
n= *_i32(a,uint32(l1)+88)
if n==f{goto b
}
o= *_i32(a,uint32(l0)+uint32(_consts[217]))
p= *_i32(a,uint32(o))
g=int32(*_u8(a,uint32(p)+2))
q=int32(*_u8(a,uint32(l0)+uint32(_consts[246])))
if q==1{goto c
}
c=f
d:t=int32(*_u8(a,uint32(l0)+uint32(_consts[247])))
if t==1{goto e
}
d=0
f:h=b-1
w= *_i32(a,uint32(l0)+uint32(_consts[248]))
if w<=127{goto g
}
if d&c==0{e=h
goto a
}
k=2
if b<=k{goto h
}
l=b
i:e=l-2
a:return e
b:return b-1
c:r= *_i32(a,uint32(l0)+uint32(_consts[232]))
s=int32(*_u8(a,uint32(r)+2))
c=base.B2i32(s!=g&255)
goto d
e:u= *_i32(a,uint32(l0)+uint32(_consts[233]))
v=int32(*_u8(a,uint32(u)+2))
d=base.B2i32(v!=g&255)
goto f
g:if(d|c)&1==0{e=h
goto a
}
i=2
if b<=i{goto j
}
j=b
k:return j-2
j:j=i
goto k
h:l=k
goto i
}
func Fn29858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,o,p,f,q,r,g,s,t,h,u,v,i,j int32
var k,c,l,w,x,n int32
if l3<=0{goto b
}
d=l3&3
if 4<=uint32(l3){goto c
}
k=l0
d:c=k
l=d
e:w= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[w].(func(*base.Module,int32,int32,int32))(m,c,l2,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=l-1
if n!=0{c=c+l1
l=n
goto e
}
b:return
c:b=l0
e=l3&2147483644
f:o= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[o].(func(*base.Module,int32,int32,int32))(m,b,l2,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=b+l1
q= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[q].(func(*base.Module,int32,int32,int32))(m,f,l2,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=f+l1
s= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[s].(func(*base.Module,int32,int32,int32))(m,g,l2,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=g+l1
u= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[u].(func(*base.Module,int32,int32,int32))(m,h,l2,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=h+l1
j=e-4
if j!=0{b=i
e=j
goto f
}
if d==0{goto b
}
k=i
goto d
a:return
}
func Fn29860(m*base.Module){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[250]))
c= *(*int32)(unsafe.Add(a,_consts[251]))
if b!=c{*(*int32)(unsafe.Add(a,_consts[252]))=18828
*(*int32)(unsafe.Add(a,_consts[249]))=18829
*(*int32)(unsafe.Add(a,_consts[253]))=18830
*(*int32)(unsafe.Add(a,_consts[254]))=18831
*(*int32)(unsafe.Add(a,_consts[255]))=18832
*(*int32)(unsafe.Add(a,_consts[256]))=18833
*(*int32)(unsafe.Add(a,_consts[257]))=18834
*(*int32)(unsafe.Add(a,_consts[258]))=18835
*(*int32)(unsafe.Add(a,_consts[259]))=18836
*(*int32)(unsafe.Add(a,_consts[260]))=18837
*(*int32)(unsafe.Add(a,_consts[261]))=18838
*(*int32)(unsafe.Add(a,_consts[262]))=18839
*(*int32)(unsafe.Add(a,_consts[251]))=b
}else{}
return
}
func Fn29910(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int64
c=int64(*_u8(a,uint32(l0)+31))
b=72340172838076673
*_i64(a,uint32(l0)+32)=c*b
d=int64(*_u8(a,uint32(l0)+63))
*_i64(a,uint32(l0)+64)=d*b
e=int64(*_u8(a,uint32(l0)+95))
*_i64(a,uint32(l0)+96)=e*b
f=int64(*_u8(a,uint32(l0)+127))
*_i64(a,uint32(l0)+128)=f*b
g=int64(*_u8(a,uint32(l0)+159))
*_i64(a,uint32(l0)+160)=g*b
h=int64(*_u8(a,uint32(l0)+191))
*_i64(a,uint32(l0)+192)=h*b
i=int64(*_u8(a,uint32(l0)+223))
*_i64(a,uint32(l0)+224)=i*b
j=int64(*_u8(a,uint32(l0-1)))
*_i64(a,uint32(l0))=j*b
return
}
func Fn29911(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j int32
var b int64
c=int32(*_u8(a,uint32(l0+223)))
d=int32(*_u8(a,uint32(l0+191)))
e=int32(*_u8(a,uint32(l0+159)))
f=int32(*_u8(a,uint32(l0+127)))
g=int32(*_u8(a,uint32(l0+95)))
h=int32(*_u8(a,uint32(l0+63)))
i=int32(*_u8(a,uint32(l0-1)))
j=int32(*_u8(a,uint32(l0+31)))
b=base.I64_extend_i32_u(int32(uint32((c+(d+(e+(f+(g+(h+(i+j))))))+4)&65528)>>3))*72340172838076673
*_i64(a,uint32(l0+224))=b
*_i64(a,uint32(l0+192))=b
*_i64(a,uint32(l0+160))=b
*_i64(a,uint32(l0+128))=b
*_i64(a,uint32(l0+96))=b
*_i64(a,uint32(l0- -64))=b
*_i64(a,uint32(l0+32))=b
*_i64(a,uint32(l0))=b
return
}
func Fn30310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,h,e,f,i,w,x,j,k,l,n,o,p,q,b,c int32
var r,y,z,s,A,B,g,C,D,t,E,F,u,v int32
d= *_i32(a,uint32(l0)+328)
h=l3&3
if h!=0{e=l1
f=l2
i=h
for{w=int32(*_i16(a,uint32(e)))
x=w>>(uint(d)%32)
*_u16(a,uint32(f))=uint16(x)
j=2
k=f+j
l=e+j
n=i-1
if n!=0{e=l
f=k
i=n
continue
}
break
break
}
o=l
p=k
q=l3& -4
}else{o=l1
p=l2
q=l3
}
if 3<=uint32(l3-1){b=o
c=p
r=q
for{y=int32(*_i16(a,uint32(b)))
z=y>>(uint(d)%32)
*_u16(a,uint32(c))=uint16(z)
s=2
A=int32(*_i16(a,uint32(b+s)))
B=A>>(uint(d)%32)
*_u16(a,uint32(c+s))=uint16(B)
g=4
C=int32(*_i16(a,uint32(b+g)))
D=C>>(uint(d)%32)
*_u16(a,uint32(c+g))=uint16(D)
t=6
E=int32(*_i16(a,uint32(b+t)))
F=E>>(uint(d)%32)
*_u16(a,uint32(c+t))=uint16(F)
u=8
v=r-g
if v!=0{b=b+u
c=c+u
r=v
continue
}
break
break
}
}else{}
return
}
func Fn30321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,h,e,f,i,w,x,j,k,l,n,o,p,q,b,c int32
var r,y,z,s,A,B,g,C,D,t,E,F,u,v int32
d= *_i32(a,uint32(l0)+328)
h=l3&3
if h!=0{e=l1
f=l2
i=h
for{w=int32(*_u16(a,uint32(e)))
x=int32(uint32(w)>>(uint(d)%32))
*_u16(a,uint32(f))=uint16(x)
j=2
k=f+j
l=e+j
n=i-1
if n!=0{e=l
f=k
i=n
continue
}
break
break
}
o=l
p=k
q=l3& -4
}else{o=l1
p=l2
q=l3
}
if 3<=uint32(l3-1){b=o
c=p
r=q
for{y=int32(*_u16(a,uint32(b)))
z=int32(uint32(y)>>(uint(d)%32))
*_u16(a,uint32(c))=uint16(z)
s=2
A=int32(*_u16(a,uint32(b+s)))
B=int32(uint32(A)>>(uint(d)%32))
*_u16(a,uint32(c+s))=uint16(B)
g=4
C=int32(*_u16(a,uint32(b+g)))
D=int32(uint32(C)>>(uint(d)%32))
*_u16(a,uint32(c+g))=uint16(D)
t=6
E=int32(*_u16(a,uint32(b+t)))
F=int32(uint32(E)>>(uint(d)%32))
*_u16(a,uint32(c+t))=uint16(F)
u=8
v=r-g
if v!=0{b=b+u
c=c+u
r=v
continue
}
break
break
}
}else{}
return
}
func Fn30403(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,c,l,n,o,d,p,b,e,q,r,s,t,u int32
var v,w,f,x,g,h,y int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0)+416)
if c!=0{goto d
}
l=Fn30401(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto e
}
o= *_i32(a,uint32(l0)+416)
d=o
f:p= *_i32(a,uint32(l0)+440)
b= *_i32(a,uint32(p)+20)
if d==b+208{goto g
}
t= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(t)+20)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
e:h=0
h:y=m.G0
m.G0=y+32
return h
c:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0)+440)
x= *_i32(a,uint32(f)+20)
g=1
*_i32(a,uint32(f)+20)=(x+g)&7
h=g
goto h
d:d=c
goto f
a:return 0
g:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=b
*_i32(a,uint32(e)+20)=98
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+416)=0
goto b
}
func Fn30493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,h,e,f,i,t,u,j,k,l,n,o,p,b,c,q int32
var v,w,g,x,y,r,z,A,B,C,s int32
d= *_i32(a,uint32(l0)+412)
h=l3&3
if h!=0{e=l1
f=l2
i=h
for{t= *_i32(a,uint32(e))
u=t<<(uint(d)%32)
*_u16(a,uint32(f))=uint16(u)
j=f+2
k=e+4
l=i-1
if l!=0{e=k
f=j
i=l
continue
}
break
break
}
n=k
o=j
p=l3& -4
}else{n=l1
o=l2
p=l3
}
if 3<=uint32(l3-1){b=n
c=o
q=p
for{v= *_i32(a,uint32(b))
w=v<<(uint(d)%32)
*_u16(a,uint32(c))=uint16(w)
g=4
x= *_i32(a,uint32(b+g))
y=x<<(uint(d)%32)
*_u16(a,uint32(c+2))=uint16(y)
r=8
z= *_i32(a,uint32(b+r))
A=z<<(uint(d)%32)
*_u16(a,uint32(c+g))=uint16(A)
B= *_i32(a,uint32(b+12))
C=B<<(uint(d)%32)
*_u16(a,uint32(c+6))=uint16(C)
s=q-g
if s!=0{b=b+16
c=c+r
q=s
continue
}
break
break
}
}else{}
return
}
func Fn30838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var g,h,a,i,b,j,k,l,n,o,c,p,d,q,r,s int32
var t,u,v,e,w,x,f,y,z,A,B int32
g=31
h=l2>>(uint(g)%32)
a=l2^h-h
i=l3>>(uint(g)%32)
b=l3^i-i
if uint32(a)<uint32(b){j=a
}else{j=b
}
k=3
if uint32(b)<uint32(a){l=a
}else{l=b
}
n=31
o=l0>>(uint(n)%32)
c=l0^o-o
p=l1>>(uint(n)%32)
d=l1^p-p
if uint32(c)<uint32(d){q=c
}else{q=d
}
r=3
if uint32(d)<uint32(c){s=c
}else{s=d
}
t=l0+l2
u=31
v=t>>(uint(u)%32)
e=t^v-v
w=l1+l3
x=w>>(uint(u)%32)
f=w^x-x
if uint32(e)<uint32(f){y=e
}else{y=f
}
z=3
if uint32(f)<uint32(e){A=e
}else{A=f
}
B=int32(uint32(y*z)>>(uint(z)%32))+A
return base.B2i32(int32(uint32(j*k)>>(uint(k)%32))+l+(int32(uint32(q*r)>>(uint(r)%32))+s)-B<int32(uint32(B)>>4))
}
func Fn30952(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,c,j,k,l,n,d,o,e,f,g,p,q,r int32
var s int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+308)
if i!=3{goto a
}
c= *_i32(a,uint32(l0)+348)
j= *_i32(a,uint32(l0)+340)
if c==j{goto a
}
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+344)
n= *_i32(a,uint32(l0)+336)
d=Fn30786(m,k,4,l,n,c,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+348)=d
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+16)=e
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l0)+344)=f
g=f<<2
if g!=0{goto c
}
d:q= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+340)=q
a:r= *_i32(a,uint32(l0)+16)
if r==0{goto e
}
f:m.G0=b+16
return
b:return
c:p= *_i32(a,uint32(l0)+340)
base.MemoryCopy(m,d,p,g)
goto d
e:s= *_i32(a,uint32(l0)+340)
*_i32(a,uint32(s+l1<<2))=l2
goto f
}
func Fn31030(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,j,k,l,n,o,p,q,r int32
var c int64
if l1!=0{goto b
}
c:return
b:d= *_i32(a,uint32(l1)+604)
if d!=0{goto d
}
e:j= *_i32(a,uint32(l1)+640)
Fn30730(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+640)=0
l= *_i32(a,uint32(l1)+568)
Fn30730(m,l0,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+568)=0
o= *_i32(a,uint32(l1)+576)
Fn30730(m,l0,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+576)=0
q= *_i32(a,uint32(l1)+588)
Fn30730(m,l0,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+588)=0
goto c
d:e= *_i32(a,uint32(d)+28)
f= *_i32(a,uint32(l1)+636)
if f!=0{goto f
}
g:b=l1+604
h= *_i32(a,uint32(l1)+632)
Fn30730(m,e,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+32)=0
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
goto e
f:Fn30820(m,d,l1+636)
a=m.M
g=m.ExcPending
if g==0{goto g
}
a:return
}
func Fn31277(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var j,a,e,k,f,l,n,g,o,p,h,q,r,i,d,c int32
j=m.G0
a=j-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
e=Fn30827(m,l0,a+12)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
if f!=0{c=f
goto b
}
switch e-253{case 0:goto d
case 1:goto e
case 2:goto f
default:d=e
}
c: *(*uint16)(unsafe.Add(b,uint32(l1)))=uint16(d)
c=0
b:m.G0=a+16
return c
a:return 0
e:q=Fn30827(m,l0,a+12)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
if i!=0{c=i
goto b
}
d=q+506
goto c
f:o=Fn30827(m,l0,a+12)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
if h!=0{c=h
goto b
}
d=o+253
goto c
d:l=Fn30802(m,l0,a+12)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g==0{d=l
goto c
}
c=g
goto b
}
func Fn31329(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,b,f,c,g,h,l,n,i,o,p,d,j,q,r,e int32
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=0
f= *_i32(a,uint32(l2))
c=f+l4
if 31457280<uint32(c){e=10
goto a
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l1))
if uint32(h)<uint32(c){goto b
}
d=g
j=f
c:if l4!=0{goto d
}
e: *_i32(a,uint32(l0))=d
q= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=q+l4
r= *_i32(a,uint32(b)+12)
e=r
a:m.G0=b+16
return e
b:l=Fn30786(m,l5,1,h,c,g,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
i= *_i32(a,uint32(b)+12)
if i!=0{e=i
goto a
}
o= *_i32(a,uint32(l2))
*_i32(a,uint32(l1))=o+l4
p= *_i32(a,uint32(l2))
d=l
j=p
goto c
f:return 0
d:base.MemoryCopy(m,d+j,l3,l4)
goto e
}
func Fn31450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,h,b,i,j,k,f,l,n,o,c,p,q,r,g int32
var s,t int32
d= *_i32(a,uint32(l0)+4)
e=0-d
if l2!=(l2+d-1)&e{}else{h= *_i32(a,uint32(l0))
b=l2>>(uint(h)%32)
if b<0{}else{i= *_i32(a,uint32(l0)+104)
if i<b{}else{j= *_i32(a,uint32(l0)+116)
k= *_i32(a,uint32(l0)+112)
f=j+l1>>3-b*k
l=int32(*_u8(a,uint32(f)))
n=l|int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
*_u8(a,uint32(f))=uint8(n)
}
}
}
if l3!=l3&e{}else{o= *_i32(a,uint32(l0))
c=l3>>(uint(o)%32)
if c<0{}else{p= *_i32(a,uint32(l0)+104)
if p<c{}else{q= *_i32(a,uint32(l0)+116)
r= *_i32(a,uint32(l0)+112)
g=q+l1>>3-c*r
s=int32(*_u8(a,uint32(g)))
t=s|int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
*_u8(a,uint32(g))=uint8(t)
}
}
}
return
}
func Fn31494(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,h,i,d,j,k,l,n,o,p,e int32
var q,r int64
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(l0)+28)=l2
g=Fn30732(m,l2,4,c,l1,c,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+20)=g
i= *_i32(a,uint32(b)+12)
if i!=0{goto b
}
d=0
j=Fn30732(m,l2,4,d,l1,d,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+24)=j
l= *_i32(a,uint32(b)+12)
if l!=0{goto b
}
*_i32(a,uint32(l0)+16)=l1
*_i64(a,uint32(l0)+8)= -2401053092612145152
*_i64(a,uint32(l0))=0
q= *(*int64)(unsafe.Add(a,_consts[263]))
*_i64(a,uint32(l0)+32)=q
r= *(*int64)(unsafe.Add(a,_consts[264]))
*_i64(a,uint32(l0)+40)=r
e=0
c:m.G0=b+16
return e
a:return 0
b:n= *_i32(a,uint32(l0)+20)
Fn30730(m,l2,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
p= *_i32(a,uint32(b)+12)
e=p
goto c
}
func Fn31591(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var g,h,a,k,l,n,i,d,e,t,b,c,o,p,j,q int32
var r,s,u int32
_=t
g= *(*int32)(unsafe.Add(f,uint32(l0)+16))
if g!=0{goto b
}
c:return 0
a:u= *(*int32)(unsafe.Add(f,uint32(s)+4))
return u
b:h= *(*int32)(unsafe.Add(f,uint32(l0)+20))
a=h+g<<2&-8
k=h
l=0
n=h+g<<3
d:i= *(*int32)(unsafe.Add(f,uint32(a)))
if l1==i{goto e
}
d=i&2147483647
if l1==d{goto f
}
e=l
g:t=base.B2i32(uint32(d)<uint32(l1))
if uint32(d)<uint32(l1){goto h
}
b=k
i:if uint32(d)<uint32(l1){goto j
}
c=a
k:o=3
p=b+(c-b)>>4<<(uint(o)%32)
j=a+(l1-i)<<(uint(o)%32)
if uint32(j)<uint32(b){goto l
}
q=j
m:if uint32(c)<=uint32(j){goto n
}
r=q
o:if uint32(b)<uint32(c){a=r
k=b
l=e
n=c
goto d
}
if e!=0{s=e
goto a
}
goto c
e:s=a
goto a
f:e=a
goto g
h:b=a+8
goto i
j:c=n
goto k
l:q=p
goto m
n:r=p
goto o
}
func Fn31649(m*base.Module){a:=m.M
var e,r,c,j,s,b,t,u,v,w,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
c=r-304
m.G0=c
*_i32(a,uint32(c)+300)=e
j=Fn34401(m,c+4,8460855,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn32112(m,c+40,j,c+300)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=25829096
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+300)
if w<=0{goto d
}
e:I=Fn31667(m,b)
a=m.M
J=m.ExcPending
if J==0{m.G0=c+304
return
}
a:return
d:x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=c+300
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b,1,-80,c+300)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b,c+300)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[265]))=O
G=Fn31686(m,b,1,c+300)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[266]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(b)+140))
i=g
h=B
c: *_f64(a,uint32(b)+128)=i
C=h&240|9
*_u8(a,uint32(b)+140)=uint8(C)
base.MemoryFill(m,b+4,int32(0),int32(120))
D=2
*_u8(a,uint32(b)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(b)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(b)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn31687(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,b,j,k,l,n,c,d,o,p,q,e,r int32
var s,t,u,v,w,x int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l1))
if 0<i{goto a
}
b=int32(*_u8(a,uint32(l0)+140))
if b&1!=0{goto d
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+124)
m.T0[k].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l1))
if 0<n{goto a
}
c=int32(*_u8(a,uint32(l0)+140))
if c&20==4{goto e
}
d= -12
f:o=d&c|1
*_u8(a,uint32(l0)+140)=uint8(o)
p= *_i32(a,uint32(l1))
if 0<p{goto a
}
q=int32(*_u8(a,uint32(l0)+140))
e=q
g:if e&2!=0{goto a
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+128)
m.T0[s].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(l1))
if 0<u{goto a
}
v=int32(*_u8(a,uint32(l0)+140))
w=v|6
*_u8(a,uint32(l0)+140)=uint8(w)
a:x=m.G0
m.G0=x+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e=b
goto g
b:return
e:d= -10
goto f
}
func Fn31708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var b,k,f,g,c,e,l,h,n,i,o,j,a int32
b=0
k= *(*int32)(unsafe.Add(d,uint32(l2)))
if b<k{a=b
goto a
}
if uint32(l1-8)<=4294967288{goto c
}
f=int32(*(*uint16)(unsafe.Add(d,uint32(l0)+141)))
g=15
c=int32(uint32(f)>>7)&g
e=int32(uint32(f)>>11)&g
if c==e{goto d
}
if uint32(c)<uint32(e){goto e
}
if uint32(l1)<=uint32(e){goto b
}
if uint32(l1)<uint32(c){a=b
goto a
}
b:if l1==c{goto f
}
if l1!=e{a=1
goto a
}
o= *(*int32)(unsafe.Add(d,uint32(l0)+148))
if 86399999<o{goto g
}
j=3
h:a=j
a:return a
c: *(*int32)(unsafe.Add(d,uint32(l2)))=1
return 0
d:if l1!=c{a=b
goto a
}
l= *(*int32)(unsafe.Add(d,uint32(l0)+144))
if l!=0{goto i
}
h=1
j:return h
i:h=2
goto j
e:if uint32(l1)<uint32(c){a=b
goto a
}
if uint32(l1)<=uint32(e){goto b
}
a=b
goto a
f:n= *(*int32)(unsafe.Add(d,uint32(l0)+144))
if n!=0{goto k
}
i=1
l:return i
k:i=2
goto l
g:j=1
goto h
}
func Fn31816(m*base.Module){a:=m.M
var e,r,c,j,s,b,t,u,v,w,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
c=r-288
m.G0=c
*_i32(a,uint32(c)+284)=e
j=Fn34401(m,c+12,9113282,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn31804(m,c+48,j,c+284)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=25836684
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+284)
if w<=0{goto d
}
e:I=Fn31667(m,b)
a=m.M
J=m.ExcPending
if J==0{m.G0=c+288
return
}
a:return
d:x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=c+284
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b,1,-80,c+284)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b,c+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[267]))=O
G=Fn31686(m,b,1,c+284)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[268]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(b)+140))
i=g
h=B
c: *_f64(a,uint32(b)+128)=i
C=h&240|9
*_u8(a,uint32(b)+140)=uint8(C)
base.MemoryFill(m,b+4,int32(0),int32(120))
D=2
*_u8(a,uint32(b)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(b)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(b)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn31900(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,d,h,c,i,j,k,l,n,e,o,p int32
f= *_i32(a,uint32(l0))
if 0<f{goto c
}
b=Fn34278(m,56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
n= *_i32(a,uint32(l0))
if!(0<n){*_i32(a,uint32(l0))=7
return 0
}
c:return 0
b:Fn33742(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
d:e= *_i32(a,uint32(b))
if e==0{goto b
}
Fn35245(m,e)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return 0
e:d=0
*_i32(a,uint32(b))=d
h= *_i32(a,uint32(l0))
if d<h{goto b
}
c=b+4
Fn35243(m,c,20619,20620,0,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
if 0<j{goto d
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=20621
k= *_i32(a,uint32(l0))
if 0<k{goto d
}
l= *_i32(a,uint32(b))
*_i32(a,uint32(l)+12)=20622
return b
}
func Fn32023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,i,c,j,d,k,l,g,n,o,p,q,r,s,t,u int32
var e,h,v,b int32
f=0
i=m.G0
c=i-16
m.G0=c
j= *_i32(a,uint32(l1))
if f<j{b=f
goto a
}
d=1
k=int32(*_i8(a,uint32(l0+101)))
l=int32(*_i8(a,uint32(l0+119)))
if l<k{goto b
}
g=19
c:if g==19{goto d
}
p=int32(*_i8(a,uint32(l0)+100))
if 0<p{goto e
}
f:r=int32(*_i8(a,uint32(l0)+101))
if r<=0{b=d
goto a
}
s= *_i32(a,uint32(l0)+8)
b=s
a:m.G0=c+16
return b
b:g=d
goto c
d:n=int32(*_i8(a,uint32(l0)+119))
if n<=0{b=d
goto a
}
o= *_i32(a,uint32(l0)+80)
b=o
goto a
g:t=int32(*_i8(a,uint32(l0)+101))
if 0<t{goto h
}
e=d
i: *_i32(a,uint32(c)+12)=e
h=e+ -5500
*_i32(a,uint32(c+12))=h
if 1^base.B2i32(h<e)!=0{goto j
}
v= *_i32(a,uint32(c)+12)
b=v
goto a
e:q= *_i32(a,uint32(l0)+4)
if q!=1{goto g
}
goto f
h:u= *_i32(a,uint32(l0)+8)
e=u
goto i
j: *_i32(a,uint32(l1))=1
b=0
goto a
}
func Fn32025(m*base.Module){a:=m.M
var e,r,c,j,s,b,t,u,v,w,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
c=r-288
m.G0=c
*_i32(a,uint32(c)+284)=e
j=Fn34401(m,c+12,9113930,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn31804(m,c+48,j,c+284)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=25841560
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+284)
if w<=0{goto d
}
e:I=Fn31667(m,b)
a=m.M
J=m.ExcPending
if J==0{m.G0=c+288
return
}
a:return
d:x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=c+284
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b,1,-80,c+284)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b,c+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[269]))=O
G=Fn31686(m,b,1,c+284)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[270]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(b)+140))
i=g
h=B
c: *_f64(a,uint32(b)+128)=i
C=h&240|9
*_u8(a,uint32(b)+140)=uint8(C)
base.MemoryFill(m,b+4,int32(0),int32(120))
D=2
*_u8(a,uint32(b)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(b)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(b)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn32181(m*base.Module){a:=m.M
var e,r,b,j,s,t,u,v,w,c,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
b=r-288
m.G0=b
*_i32(a,uint32(b)+284)=e
j=Fn34401(m,b+12,8766590,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn32173(m,b+48,j,b+284)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+284)
if w<=0{goto d
}
e:I=Fn31667(m,b+48)
a=m.M
J=m.ExcPending
if J==0{m.G0=b+288
return
}
a:return
d:c=b+48
x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=b+284
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b+48,1,-80,b+284)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b+48,b+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[271]))=O
G=Fn31686(m,b+48,1,b+284)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[272]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(c)+140))
i=g
h=B
c: *_f64(a,uint32(c)+128)=i
C=h&240|9
*_u8(a,uint32(c)+140)=uint8(C)
base.MemoryFill(m,b+52,int32(0),int32(120))
D=2
*_u8(a,uint32(c)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(c)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn32202(m*base.Module){a:=m.M
var e,r,b,j,s,t,u,v,w,c,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
b=r-288
m.G0=b
*_i32(a,uint32(b)+284)=e
j=Fn34401(m,b+12,8796913,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn32187(m,b+48,j,b+284)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+284)
if w<=0{goto d
}
e:I=Fn31667(m,b+48)
a=m.M
J=m.ExcPending
if J==0{m.G0=b+288
return
}
a:return
d:c=b+48
x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=b+284
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b+48,1,-80,b+284)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b+48,b+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[273]))=O
G=Fn31686(m,b+48,1,b+284)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[274]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(c)+140))
i=g
h=B
c: *_f64(a,uint32(c)+128)=i
C=h&240|9
*_u8(a,uint32(c)+140)=uint8(C)
base.MemoryFill(m,b+52,int32(0),int32(120))
D=2
*_u8(a,uint32(c)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(c)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn32271(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,D,d,e,p,f,al,q,am,g,E,F,r,G,H,I int32
var J,K,L,s,N,b,an,O,h,c,t,ao,P,u,ap,Q int32
var i,R,S,v,T,aq,w,U,V,W,x,X,j,ar,Y,Z int32
var k,y,as,aa,ab,ac,z,A,ad,at,l,au,B,n,ae,af int32
var C,ag,ah,ai,o,av,aj,aw,ax int32
_=aw
ak= *_i32(a,uint32(l1)+8)
D=int32(*_i16(a,uint32(l1)+4))
if D<0{goto b
}
d=D>>5
c:e=d&(d>>31)
p=d-e
f=int32(*_i16(a,uint32(l1)+4))
if f&1!=0{s= -1
goto d
}
al= *_i32(a,uint32(l1)+16)
if f&2!=0{goto e
}
q=al
f:am= *_i32(a,uint32(l1)+8)
if f<0{goto g
}
g=f>>5
h:if e<g{goto i
}
E=g
j:F=0
if F<=e{goto k
}
r=F
l:G=g-r
if p<G{goto m
}
H=G
n:I=0
if I<=p{goto o
}
J=I
p:K=Fn35764(m,q+r<<1,J,25849712,12)
a=m.M
if K!=0{goto q
}
L= -1
r:s=L
d:if 0<=s{goto s
}
t:return
b:d=ak
goto c
e:q=l1+6
goto f
g:g=am
goto h
i:E=e
goto j
k:r=E
goto l
m:H=p
goto n
o:J=H
goto p
q:L=(K-q)>>1
goto r
s:N=47
b=s+12
an= *_i32(a,uint32(l1)+8)
O=int32(*_i16(a,uint32(l1)+4))
if O<0{goto u
}
h=O>>5
v:if b<h{goto w
}
c=h
x:t=h-c
ao= *_i32(a,uint32(l1)+16)
P=int32(*_u16(a,uint32(l1)+4))
if P&2!=0{goto y
}
u=ao
z:ap= *_i32(a,uint32(l1)+8)
Q=base.I32_extend16_s(P)
if Q<0{goto A
}
i=Q>>5
B:if c<i{goto C
}
R=i
D:S=0
if S<=c{goto E
}
v=S
F:T=0
aq=m.G0
w=aq-16
m.G0=w
*_u16(a,uint32(w)+14)=uint16(N)
U=i-v
if t<U{goto G
}
V=U
H:W=0
if W<=t{goto I
}
x=W
J:if x<=0{k=T
goto a
}
X=x<<1
j=u+v<<1
K:ar=int32(*_u16(a,uint32(j)))
if N==ar{goto L
}
Y=2
Z=X-Y
if Z!=0{X=Z
j=j+Y
goto K
}
k=T
a:m.G0=w+16
if k!=0{goto M
}
y= -1
N:if y<0{goto O
}
ac=y
P:z=ac-b
A=l0+260
ad=25
at=m.G0
l=at-16
m.G0=l
if A==0{goto Q
}
au= *_i32(a,uint32(l1)+8)
B=int32(*_i16(a,uint32(l1)+4))
if B<0{goto R
}
n=B>>5
S:if b<n{goto T
}
ae=n
U:af=0
if af<=b{goto V
}
C=af
W:ag=n-C
if z<ag{goto X
}
ah=ag
Y:ai=0
if ai<=z{goto Z
}
o=ai
aa:if o<=ad{goto ab
}
ac: *_i32(a,uint32(l)+12)=0
aw=Fn35781(m,A,ad,o,l+12)
a=m.M
Q:m.G0=l+16
ax=0
*_u8(a,uint32(l0)+284)=uint8(ax)
goto t
u:h=an
goto v
w:c=b
goto x
y:u=l1+6
goto z
A:i=ap
goto B
C:R=c
goto D
E:v=R
goto F
G:V=t
goto H
I:x=V
goto J
L:k=j
goto a
M:y=(k-u)>>1
goto N
O:as= *_i32(a,uint32(l1)+8)
aa=int32(*_i16(a,uint32(l1)+4))
if aa<0{goto ad
}
ab=aa>>5
ae:ac=ab
goto P
ad:ab=as
goto ae
R:n=au
goto S
T:ae=b
goto U
V:C=ae
goto W
X:ah=z
goto Y
Z:o=ah
goto aa
ab:av= *_i32(a,uint32(l1)+16)
if B&2!=0{goto af
}
aj=av
ag:Fn35272(m,C<<1+aj,A,o)
a=m.M
goto ac
af:aj=l1+6
goto ag
}
func Fn32313(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,b,p,q,r,c int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_,_,_=v,x,z,B
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25852304
g= *_i32(a,uint32(l0)+244)
Fn35245(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+248)
Fn35245(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+220)
Fn34280(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+212)
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(l0)+236)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+240)
if c!=0{goto f
}
b:v=Fn32350(m,l0+268)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn32350(m,l0+252)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34476(m,l0+112)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn34397(m,l0+76)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn32061(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=m.G0
m.G0=F+32
return D
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
f:s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn32321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,h,i,j,d,k,l,n,o,p,b,q,e,r,c int32
var s,t int32
f= *_i32(a,uint32(l3))
if 0<f{goto d
}
j= *_i32(a,uint32(l0)+244)
if j==0{goto e
}
f:if l2!=0{c=l2
goto b
}
b=Fn34278(m,76)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto g
}
base.MemoryFill(m,b,int32(0),int32(76))
e=Fn32060(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(e))=25852716
c=e
b:s= *_i32(a,uint32(l0)+244)
Fn35255(m,s,l1,c,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:return
d:if l2==0{goto c
}
g= *_i32(a,uint32(l2))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,l2)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
e:d=Fn35240(m,20423,20424,20874,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+244)=d
l= *_i32(a,uint32(l3))
if!(0<l){*_i32(a,uint32(d)+20)=20621
goto f
}
if l2==0{goto c
}
n= *_i32(a,uint32(l2))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
g:c=0
goto b
}
func Fn32478(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,b,n,o,p,q,r,g,h,i,d,s,j,t,u int32
var e,k,v,w,x int32
var l int64
c=0
f=m.G0
b=f+ -64
m.G0=b
l=0
*_i64(a,uint32(b)+56)=l
*_i32(a,uint32(b)+52)=c
*_u8(a,uint32(b)+16)=uint8(c)
*_i32(a,uint32(b)+12)=8
*_i64(a,uint32(b))=l
*_i32(a,uint32(b)+8)=f+ -44
n=Fn32464(m,l0,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(n))
q= *_i32(a,uint32(b)+52)
Fn33742(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if 0<g{goto c
}
d:v=int32(*_u8(a,uint32(b)+16))
if v!=0{goto e
}
b:m.G0=b- -64
return p
a:return 0
c:h=g
i=0
d=c
f:s= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(s+d))
if j!=0{goto g
}
e=h
h:k=i+1
if k<e{h=e
i=k
d=d+4
goto f
}
goto d
g:Fn33742(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+4)
e=u
goto h
e:w= *_i32(a,uint32(b)+8)
Fn34280(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn32486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,j,b,k,e,i,l,n,o,p,q,c,r,s,t,u int32
var v,d,f,w,x,y,z,A,g,B,C,D,E,F int32
_,_,_,_=p,u,z,E
h=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(l3)+52)=h
k= *_i32(a,uint32(l3))
*_u8(a,uint32(k))=uint8(h)
e=b+24
i=9437044
*_i32(a,uint32(e))=i
l=Fn37997(m,i)
a=m.M
*_i32(a,uint32(e)+4)=l
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(e)+4)
p=Fn34270(m,l3,n,o,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=b+16
*_i32(a,uint32(c))=l0
if l0==0{goto b
}
r=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(c)+4)=r
c:s= *_i32(a,uint32(c))
t= *_i32(a,uint32(c)+4)
u=Fn34270(m,l3,s,t,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=b+8
if l1!=0{goto d
}
f=8469579
e: *_i32(a,uint32(d))=f
if f==0{goto f
}
w=Fn37997(m,f)
a=m.M
*_i32(a,uint32(d)+4)=w
g:x= *_i32(a,uint32(d))
y= *_i32(a,uint32(d)+4)
z=Fn34270(m,l3,x,y,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l2!=0{goto h
}
g=8526615
i: *_i32(a,uint32(b))=g
if g==0{goto j
}
B=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+4)=B
k:C= *_i32(a,uint32(b))
D= *_i32(a,uint32(b)+4)
E=Fn34270(m,l3,C,D,l4)
a=m.M
F=m.ExcPending
if F==0{m.G0=b+32
return
}
a:return
b: *_i32(a,uint32(c)+4)=0
goto c
d:f=8842471
goto e
f: *_i32(a,uint32(d)+4)=0
goto g
h:g=8526450
goto i
j: *_i32(a,uint32(b)+4)=0
goto k
}
func Fn32489(m*base.Module,l0 int32)int32{a:=m.M
var e,j,k,l,f,g,b,h,n,c,o,p,q,r,d,i int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_=s,u,w
e=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
*_i32(a,uint32(l0))=25856052
f= *_i32(a,uint32(l0)+120)
if 0<f{goto d
}
e: *_i32(a,uint32(l0)+824)=25858952
s=Fn32393(m,l0+1112)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn32393(m,l0+952)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,l0+828)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(l0)+20))
if y!=0{goto f
}
b:B=m.G0
m.G0=B+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:g=f
b=e
h=e
g:n= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(n+b))
if c!=0{goto h
}
d=g
i:i=h+1
if i<d{g=d
b=b+8
h=i
goto g
}
goto e
h:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q==0{r= *_i32(a,uint32(l0)+120)
d=r
goto i
}
a:return 0
f:z= *_i32(a,uint32(l0)+12)
Fn34280(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn32539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,n,o,c,p,q,r,s,t,u,v,w,f,x,i,y int32
var z,A,B,C,D,j,b,d,g,E,F,G,H,I,e,h int32
var k,J,K,L,N,O,P int32
_,_=L,O
l=m.G0
n=m.G4
if l-n<65536{goto h
}
o=m.G0
c=o-80
m.G0=c
p=Fn37990(m,l1,8907198)
a=m.M
if p==0{goto b
}
q=int32(*_u8(a,uint32(l1)))
switch q-100{case 0:goto i
default:case 3:goto j
case 12:goto k
}
a:w=Fn33535(m,l1,l4)
a=m.M
f=w
c:x= *_i32(a,uint32(l4))
if 0<x{goto b
}
i=f<<6
y= *_i32(a,uint32(l0)+4)
z=int32(*_u8(a,uint32(i+y)+4))
if z&1==0{goto b
}
*_i32(a,uint32(c)+76)=0
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(A)+16)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,l2,c+76,l4)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
*_i32(a,uint32(c)+72)=C
j=8
b=c+j
d= *_i32(a,uint32(c)+76)
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(c+72))
if g==0{goto l
}
if d< -1{goto e
}
if 0&base.B2i32(d== -1)!=0{goto e
}
if d== -1{goto m
}
F=int32(*_u16(a,uint32(g+d<<1)))
if F!=0{goto e
}
e=d
h=8
f:if e<=1023{goto n
}
*_i32(a,uint32(b)+8)=e
k=h| -32
o: *_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b)+12)=e+1
g:J= *_i32(a,uint32(c)+72)
*_i32(a,uint32(c)+4)=J
K= *_i32(a,uint32(l0)+4)
L=Fn35529(m,K+i,b)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
O=Fn35521(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
b:m.G0=c+80
return
h:base.Wasm_trap_unreachable()
for{}
k:t=int32(*_u8(a,uint32(l1)+1))
if t!=101{goto a
}
u=int32(*_u8(a,uint32(l1)+2))
if u!=114{goto a
}
v=int32(*_u8(a,uint32(l1)+3))
if v!=0{goto a
}
f=9
goto c
j:s=Fn37990(m,l1+1,8676787)
a=m.M
if s!=0{goto a
}
f=10
goto c
i:r=Fn37990(m,l1+1,8781194)
a=m.M
if r!=0{goto a
}
f=8
goto c
d:return
l:E=2
*_u16(a,uint32(b)+4)=uint16(E)
goto g
m:if d!= -1{e=d
h=8
goto f
}
H=Fn35766(m,g)
a=m.M
I=int32(*_u16(a,uint32(b)+4))
e=H
h=I
goto f
e:G=1
*_u16(a,uint32(b)+4)=uint16(G)
*_i64(a,uint32(b)+12)=0
goto g
n:k=h&31|e<<5
goto o
}
func Fn32579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,k,l,e,n,o,p,f,q,r,s,t,c,d,u,g int32
var v,w,x,y,z,h,i,j int32
_,_=r,w
b= *_i32(a,uint32(l0)+72)
k= *_i32(a,uint32(l0)+76)
if k!= -1{goto b
}
l= *_i32(a,uint32(l0)+80)
if l+b<=0{goto b
}
e=2
n=int32(*_u8(a,uint32(l0)+68))
o=Fn32079(m,l1,l2,l3,l0+4,e,b+e,n,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
j=o
c:return j
b:if 0<b{goto d
}
c=b
e:d= *_i32(a,uint32(l0)+80)
if 0<d{goto f
}
h=c
i=d
g:j=i+h
goto c
a:return 0
d:f=2
q=int32(*_u8(a,uint32(l0)+68))
r=Fn32078(m,l1,l2,l0+4,f,b+f,q,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+72)
c=t
goto e
f:u= *_i32(a,uint32(l0)+76)
g=u+1
v=int32(*_u8(a,uint32(l0)+68))
w=Fn32078(m,l1,l3+c,l0+4,g,d+g,v,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+72)
z= *_i32(a,uint32(l0)+80)
h=y
i=z
goto g
}
func Fn32639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,d,k,l,n,o,c,p,q,r,s,e,f,t,u int32
var g,v,w,h,x,y,z,A,B,C,i int32
_,_=t,v
j=m.G0
b=j-128
m.G0=b
d= *_i32(a,uint32(l0)+8)
if d==0{goto b
}
c=Fn32395(m,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn32696(m,l1+96,c,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l3))
if r<=0{goto c
}
g=5
d:v=Fn32393(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
x=Fn32424(m,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(h))
A= *_i32(a,uint32(z)+8)
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,h,x,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=B
e: *_i32(a,uint32(l1)+184)=i
m.G0=b+128
return
b:k= *_i32(a,uint32(l0)+4)
l=Fn32424(m,l2)
a=m.M
n=m.ExcPending
if n==0{o= *_i32(a,uint32(k+l<<2)+108)
i=o
goto e
}
a:return
c:Fn33117(m,b- -64,d,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=Fn33534(m,b- -64)
a=m.M
if e<0{goto f
}
f=e
g:t=Fn35521(m,b- -64)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=f
goto d
f:f=5
goto g
}
func Fn32712(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,k,l,n,c,o,p,d,q,r,s,e,f int32
var t,u,g int32
_,_,_,_,_=i,l,o,r,t
h=m.G0
b=h-16
m.G0=b
if l0|l1==0{goto c
}
k=46
*_u16(a,uint32(b)+12)=uint16(k)
l=Fn35502(m,l2,b+12,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<l0{goto d
}
e:if l1== -1{goto f
}
e=l1-l0
if e<=0{goto b
}
f=e
g:t=Fn35532(m,l2,35)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=f-1
if g!=0{f=g
goto g
}
b:m.G0=b+16
return
c:i=Fn35502(m,l2,25860648,0,-1)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(b)+8)=25860648
goto b
}
a:return
d:c=l0
h:o=Fn35532(m,l2,48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=c-1
if d!=0{c=d
goto h
}
goto e
f:q=42
*_u16(a,uint32(b)+14)=uint16(q)
r=Fn35502(m,l2,b+14,0,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn32964(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b int64
var c,g,h,i,j,k,l,d,n,o,p,e,q,r,s,t int32
var u,v int32
f= *_i64(a,uint32(l1))
b=f+6
if uint64(b)<=5{goto c
}
t=Fn33070(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn33742(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
c:switch base.I32_wrap_i64(b)-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
default:}
e= *_i32(a,uint32(l0)+100)
if e!=0{goto i
}
b: *_i32(a,uint32(l0)+100)=l1
return
d:d= *_i32(a,uint32(l0)+96)
if d!=0{goto j
}
k: *_i32(a,uint32(l0)+96)=l1
return
e:Fn32965(m,l0,3,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
f:Fn32965(m,l0,2,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
g:Fn32965(m,l0,1,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
h:c= *_i32(a,uint32(l0)+80)
if c!=0{goto l
}
m: *_i32(a,uint32(l0)+80)=l1
return
l:g=Fn33070(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn33742(m,g)
a=m.M
i=m.ExcPending
if i==0{goto m
}
a:return
j:n=Fn33070(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto k
i:q=Fn33070(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn33742(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn32993(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,c,d,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_=n,t,z
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{goto c
}
Fn32981(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:c=int32(*_u16(a,uint32(l1)+4))
if c&1!=0{goto e
}
d=c&30
f: *_u16(a,uint32(l1)+4)=uint16(d)
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+52)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_u16(a,uint32(b)+10)=uint16(k)
n=Fn35502(m,l1,b+10,0,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+52)
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_u16(a,uint32(b)+12)=uint16(r)
t=Fn35502(m,l1,b+12,0,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+52)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_u16(a,uint32(b)+14)=uint16(x)
z=Fn35502(m,l1,b+14,0,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
e:d=2
goto f
a:return
}
func Fn33052(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,d,c,j,k,l,n,o,e,p,q,r,f,s,g int32
var h,t,u,v,w,x,y,z,A int32
_=w
i=m.G0
b=i-176
m.G0=b
*_i32(a,uint32(b)+8)=l2
d=l0+80
c=Fn34966(m,b+12,b+8,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=k
l=Fn34968(m,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
c:Fn34967(m,c)
a=m.M
A=m.ExcPending
if A==0{m.G0=b+176
return
}
a:return
b:o= *_i32(a,uint32(l0)+8)
e=Fn35514(m,b+112,l0+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35532(m,e,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
s= *_i32(a,uint32(c)+32)
g=int32(*_i16(a,uint32(c)+28))
if g<f{goto d
}
h=g>>5
e:t=Fn35560(m,q,c+24,f,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn35440(m,o,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn34968(m,c,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
goto c
d:h=s
goto e
}
func Fn33093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var f,a,c,d,g,h,i,j,k,l,n,o,p int32
var e int64
_,_,_=j,l,o
f=m.G0
a=f-176
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+172))=0
*(*int64)(unsafe.Add(b,uint32(a)+164))=4294967295
*(*int32)(unsafe.Add(b,uint32(a)+160))=25842244
c=2
*(*uint16)(unsafe.Add(b,uint32(a)+100))=uint16(c)
d=26254004
*(*int32)(unsafe.Add(b,uint32(a)+96))=d
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+24))=c
e=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
*(*int32)(unsafe.Add(b,uint32(a)+28))=d
*(*int32)(unsafe.Add(b,uint32(a)))=25842148
Fn35503(m,a+28)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int64)(unsafe.Add(b,uint32(a)+8))=base.I64_extend_i32_s(l2)
h=Fn33091(m,l1,a,base.F64_convert_i32_s(l2),a+96,a+160,l3)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35514(m,l0,h)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn32044(m,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,a+96)
b=m.M
p=m.ExcPending
if p==0{m.G0=a+176
return
}
a:return
}
func Fn33316(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,j,k,c,b,l,e,n,o,p,q,f,r int32
var s,t,u,v,w,x,y,z int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
d=Fn34278(m,88)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto d
}
e:z=m.G0
m.G0=z+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:k=m.G0
c=k-16
m.G0=c
b=Fn32918(m,d,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b))=25880088
e= *_i32(a,uint32(l0)+68)
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(n)+12)
p=m.T0[o].(func(*base.Module,int32)int32)(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
*_u8(a,uint32(b)+84)=uint8(f)
*_i32(a,uint32(b)+80)=f
*_i32(a,uint32(b)+68)=p
r= *_i32(a,uint32(l0)+72)
s=Fn33309(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+72)=s
u= *_i32(a,uint32(l0)+76)
v=Fn33309(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+76)=v
x=int32(*_u8(a,uint32(l0)+84))
if x!=0{goto f
}
b:m.G0=c+16
goto e
f: *_i32(a,uint32(c)+12)=0
Fn33310(m,b,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn33521(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,h,a,i,j,k,l,c,e,f,n,g,o,p,q,r int32
var s int64
_=q
d=0
h=m.G0
a=h-80
m.G0=a
i= *(*int32)(unsafe.Add(b,uint32(l0)+320))
j=25882144
k=2
*(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(k)
*(*int32)(unsafe.Add(b,uint32(a)+8))=26254004
l=int32(*(*uint16)(unsafe.Add(b,_consts[275])))
if l!=0{goto b
}
g=d
c: *(*int32)(unsafe.Add(b,uint32(a)+76))=g
*(*int32)(unsafe.Add(b,uint32(a)+72))=j
s= *(*int64)(unsafe.Add(b,uint32(a)+72))
*(*int64)(unsafe.Add(b,uint32(a)))=s
Fn35561(m,a+8,a)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33517(m,l1,l0+92,i+352,a+8,l2)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,a+8)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=a+80
return
b:c=25882146
e=d
d:f=e+1
n=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
if n!=0{c=c+2
e=f
goto d
}
g=f
goto c
a:return
}
func Fn33547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,f,ai,u,C,aj,D,v,ak,al,w,x,am,y,E,c int32
var F,G,H,h,I,p,J,b,K,an,ao,L,ap,aq,ar,k int32
var l,N,O,d,q,P,Q,R,as,S,at,au,z,T,U,V int32
var av,W,aw,ax,r,i,ay,X,az,aA,aB,n,o,Y,Z,e int32
var s,aa,ab,ac,aC,ad,aD,aE,A,ae,af,ag,aF,ah,aG,aH int32
var t,j,B int32
g= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(f)+8)
u=int32(*_i16(a,uint32(f)+4))
if u<0{goto n
}
C=u>>5
o:if uint32(C)<=uint32(g){p=65535
goto h
}
aj= *_i32(a,uint32(f)+16)
if u&2!=0{goto p
}
D=aj
q:v=int32(*_u16(a,uint32(g<<1+D)))
if v&64512!=55296{p=v
goto h
}
ak= *_i32(a,uint32(l0)+8)
if ak<=g+1{p=v
goto h
}
al= *_i32(a,uint32(f)+8)
w=int32(*_i16(a,uint32(f)+4))
if w<0{goto r
}
x=w>>5
s:if uint32(x)<=uint32(g){h=65535
goto a
}
am= *_i32(a,uint32(f)+16)
if w&2!=0{goto t
}
y=am
u:E=y+g<<1
c=int32(*_u16(a,uint32(E)))
if c&63488!=55296{h=c
goto a
}
if c&1024==0{goto v
}
if g<=0{h=c
goto a
}
H=int32(*_u16(a,uint32(E-2)))
if H&64512!=55296{h=c
goto a
}
h=c+H<<10-56613888
a:I=h
w:b=I
x:K=base.B2i32(b==l1)
if b==l1{B=K
goto i
}
an=int32(*_u8(a,uint32(l0)+12))
if an&1==0{B=K
goto i
}
if uint32(b)<=55295{goto y
}
if uint32(b)<=65535{goto z
}
if 1114111<uint32(b){k=3596
goto d
}
if 919551<uint32(b){k=13540
goto d
}
aq=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[276])))
ar=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[277])))
k=b&31+ar<<2
d:l=int32(*_u16(a,uint32(k<<1)+uint32(_consts[277])))
if l&8==0{goto A
}
N=int32(uint32(l)>>3)&8190
O=int32(*_i16(a,uint32(N)+uint32(_consts[278])))
if 0<=O{goto j
}
if b==73{goto B
}
if b!=304{goto j
}
i=105
b:if uint32(l1)<=55295{goto C
}
if uint32(l1)<=65535{goto D
}
if 1114111<uint32(l1){n=3596
goto e
}
if 919551<uint32(l1){n=13540
goto e
}
aA=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[276])))
aB=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+aA<<1)+uint32(_consts[277])))
n=l1&31+aB<<2
e:o=int32(*_u16(a,uint32(n<<1)+uint32(_consts[277])))
if o&8==0{goto E
}
Y=int32(uint32(o)>>3)&8190
Z=int32(*_i16(a,uint32(Y)+uint32(_consts[278])))
if 0<=Z{goto k
}
if l1==73{goto F
}
if l1!=304{goto k
}
j=105
c:B=base.B2i32(i==j)
i:return B
h:if p&63488==55296{goto G
}
J=p
H:b=J
goto x
n:C=ai
goto o
p:D=f+6
goto q
r:x=al
goto s
t:y=f+6
goto u
v:F=g+1
if F==x{h=c
goto a
}
G=int32(*_u16(a,uint32(y+F<<1)))
if G&64512!=56320{h=c
goto a
}
I=c<<10+G-56613888
goto w
G:J= -1
goto H
f:i=r
goto b
y:ao=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[277])))
k=b&31+ao<<2
goto d
z:if uint32(b)<56320{goto I
}
L=0
J:ap=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[277])))
k=b&31+ap<<2
goto d
I:L=640
goto J
A:if l&2==0{r=b
goto f
}
i=b+base.I32_extend16_s(l)>>7
goto b
j:d=O&65535
if d&512!=0{r=b
goto f
}
q=N+26021906
if d&16!=0{goto K
}
P=0
L:if P==0{goto M
}
Q=int32(*_u8(a,uint32(d&15)+uint32(_consts[279])))
R=0
if d&256==R{goto N
}
S=q+Q<<2
at=int32(*_u16(a,uint32(S)))
au=int32(*_u16(a,uint32(S)+2))
z=at<<16|au
O:if d&1024!=0{goto P
}
T=z
Q:i=T+b
goto b
B:i=305
goto b
l:V=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[279])))
if d&256==0{goto R
}
W=q+V<<2
aw=int32(*_u16(a,uint32(W)))
ax=int32(*_u16(a,uint32(W)+2))
r=aw<<16|ax
goto f
S:if d&1==0{r=b
goto f
}
U=0
goto l
K:P=l&2
goto L
M:if d&2==0{goto S
}
U=1
goto l
N:as=int32(*_u16(a,uint32(q+Q<<1)))
z=as
goto O
P:T=R-z
goto Q
R:av=int32(*_u16(a,uint32(q+V<<1)))
i=av
goto b
g:j=t
goto c
C:ay=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[277])))
n=l1&31+ay<<2
goto e
D:if uint32(l1)<56320{goto T
}
X=0
U:az=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+X)+uint32(_consts[277])))
n=l1&31+az<<2
goto e
T:X=640
goto U
E:if o&2==0{t=l1
goto g
}
j=l1+base.I32_extend16_s(o)>>7
goto c
k:e=Z&65535
if e&512!=0{t=l1
goto g
}
s=Y+26021906
if e&16!=0{goto V
}
aa=0
W:if aa==0{goto X
}
ab=int32(*_u8(a,uint32(e&15)+uint32(_consts[279])))
ac=0
if e&256==ac{goto Y
}
ad=s+ab<<2
aD=int32(*_u16(a,uint32(ad)))
aE=int32(*_u16(a,uint32(ad)+2))
A=aD<<16|aE
Z:if e&1024!=0{goto aa
}
ae=A
ab:j=ae+l1
goto c
F:j=305
goto c
m:ag=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[279])))
if e&256==0{goto ac
}
ah=s+ag<<2
aG=int32(*_u16(a,uint32(ah)))
aH=int32(*_u16(a,uint32(ah)+2))
t=aG<<16|aH
goto g
ad:if e&1==0{t=l1
goto g
}
af=0
goto m
V:aa=o&2
goto W
X:if e&2==0{goto ad
}
af=1
goto m
Y:aC=int32(*_u16(a,uint32(s+ab<<1)))
A=aC
goto Z
aa:ae=ac-A
goto ab
ac:aF=int32(*_u16(a,uint32(s+ag<<1)))
j=aF
goto c
}
func Fn33559(m*base.Module){a:=m.M
var e,r,c,j,s,b,t,u,v,w,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J int32
var K,L,o,N int64
var g,p,q,i,O float64
_,_,_=u,y,I
e=0
r=m.G0
c=r-304
m.G0=c
*_i32(a,uint32(c)+300)=e
j=Fn34401(m,c+4,9107734,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn32112(m,c+40,j,c+300)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=25884908
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+300)
if w<=0{goto d
}
e:I=Fn31667(m,b)
a=m.M
J=m.ExcPending
if J==0{m.G0=c+304
return
}
a:return
d:x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
K= *_i64(a,uint32(d))
L= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
N=base.I64_div_s(L,o)
g=base.F64_convert_i64_s(K*o+N)
f=c+300
z= *_i32(a,uint32(f))
if z<=0{goto f
}
b:Fn31703(m,b,1,-80,c+300)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
O=Fn31681(m,b,c+300)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[280]))=O
G=Fn31686(m,b,1,c+300)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[281]))=G
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto g
}
B=int32(*_u8(a,uint32(b)+140))
i=g
h=B
c: *_f64(a,uint32(b)+128)=i
C=h&240|9
*_u8(a,uint32(b)+140)=uint8(C)
base.MemoryFill(m,b+4,int32(0),int32(120))
D=2
*_u8(a,uint32(b)+124)=uint8(D)
goto b
h:l=int32(*_u8(a,uint32(b)+140))
if l&16!=0{i=p
h=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(b)+140))
if n&16!=0{i=q
h=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn33569(m*base.Module,l0 int32)int32{b:=m.M
var k,a,l,n,d,e,f,g,h,o,c,p,i,q,r,s int32
var t,j int32
_,_=q,s
k=m.G0
a=k-80
m.G0=a
l=Fn33570(m,l0,a+76,a+72,a+68,a- -64)
b=m.M
if l==0{goto c
}
n=2
*(*uint16)(unsafe.Add(b,uint32(a)+4))=uint16(n)
*(*int32)(unsafe.Add(b,uint32(a)))=26254004
d= *(*int32)(unsafe.Add(b,uint32(a)+72))
e= *(*int32)(unsafe.Add(b,uint32(a)+68))
f= *(*int32)(unsafe.Add(b,uint32(a)+64))
g= *(*int32)(unsafe.Add(b,uint32(a)+76))
h=Fn33571(m,d,e,f,int32(uint32(g)>>31),a)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
c=Fn34278(m,136)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto d
}
b:s=Fn35521(m,h)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
j=c
e:m.G0=a+80
return j
c:j=0
goto e
a:return 0
d:i=60
q=Fn33420(m,c,g*((d*i+e)*i+f)*1000,h)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn33590(m*base.Module,l0 int32)int32{a:=m.M
var b,g,h,i,j,c,k,d,e,l,n,o int32
var f,p int64
b=Fn34278(m,124)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b: *_i32(a,uint32(b)+104)=32
h=2
*_u16(a,uint32(b)+8)=uint16(h)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
f=0
*_i64(a,uint32(b)+108)=f
*_i64(a,uint32(b)+116)=f
*_i32(a,uint32(b))=25885296
i= *_i32(a,uint32(l0)+112)
if i==0{*_i32(a,uint32(b)+112)=0
o= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+108)=o
p= *_i64(a,uint32(l0)+116)
*_i64(a,uint32(b)+116)=p
goto c
}
j= *_i32(a,uint32(l0)+116)
c=Fn34278(m,j<<2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+112)=c
if c==0{*_i32(a,uint32(b)+108)=0
*_i64(a,uint32(b)+116)=0
return b
}
d= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+116)=d
e=d<<2
if e!=0{goto d
}
e: *_i32(a,uint32(b)+108)=c
n= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(b)+120)=n
return b
d:l= *_i32(a,uint32(l0)+112)
base.MemoryCopy(m,c,l,e)
goto e
}
func Fn33881(m*base.Module,l0 int32){a:=m.M
var b,i,c,j,d,k,l,n,o,p,q,r,s,e,t,f int32
var g,u,v,h,w,x int32
if l0!=0{goto e
}
f:return
e:b= *_i32(a,uint32(l0)+20)
if b==l0+24{goto b
}
if b==0{goto b
}
Fn34280(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:c= *_i32(a,uint32(l0)+1052)
if c==0{goto c
}
if c==l0+1056{goto c
}
Fn34280(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:d= *_i32(a,uint32(l0)+3124)
if d!=0{goto g
}
h:o= *_i32(a,uint32(l0)+3120)
Fn33874(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+3128)
Fn33874(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l0)+3132))
if s==0{goto d
}
e= *_i32(a,uint32(l0)+3112)
if e==0{goto d
}
Fn32794(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d:f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+12)
if g!=0{goto i
}
h=f
j:Fn34280(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn34280(m,l0)
a=m.M
x=m.ExcPending
if x==0{goto f
}
a:return
g:k=Fn33872(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto h
i:Fn32794(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
h=v
goto j
}
func Fn34238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,v,w,x,n,f,d,y,z,A,o,g,p,h,i int32
var j,k,q,r,s,l,t,e,u int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if 0<=c{goto b
}
w=int32(*_u8(a,uint32(b-c)))
x=int32(*_u8(a,uint32(b+(c^-1))))
n=1-c
f=w|x<<8
c:d= *_i32(a,uint32(l2))
if 0<=d{goto d
}
z=int32(*_u8(a,uint32(b-d)))
A=int32(*_u8(a,uint32(b+(d^-1))))
o=1-d
g=z|A<<8
e:p=f-g
if p<=0{goto f
}
h=g
g:i=0
if h==i{e=i
goto a
}
j=b+n
k=b+o
q=h
h:r=int32(*_u8(a,uint32(j)))
s=int32(*_u8(a,uint32(k)))
if r==s{goto i
}
e=r-s
a:if e!=0{goto j
}
u=p
k:return u
b:v=int32(*_u8(a,uint32(b+c)))
n=c+1
f=v
goto c
d:y=int32(*_u8(a,uint32(b+d)))
o=d+1
g=y
goto e
f:h=f
goto g
i:l=1
t=q-l
if t!=0{j=j+l
k=k+l
q=t
goto h
}
e=i
goto a
j:u=e
goto k
}
func Fn34244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,v,i,j,k,l,n,b,c,w,d,e,o,p,q int32
var x,r,s,t,u,f int32
g=0
h=l1+1
if l2<=h{f=g
goto a
}
v= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(v))
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(j+l1<<3))
l=k>>31
n=k^l-l
b=h
c=g
b:w=int32(*_u8(a,uint32(n+i+l3+1)))
d=j+b<<3
e=b
c:o= *_i32(a,uint32(d))
p=o>>31
q=o^p-p
x=int32(*_u8(a,uint32(i+q+l3+1)))
if x==w{goto d
}
s=1
t=c+s
u=e+s
if u<l2{n=q
b=u
c=t
goto b
}
f=t
a:return f+1
d:r=e+1
if r<l2{d=d+8
e=r
goto c
}
f=c
goto a
}
func Fn34287(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var f,g,h,i,d,e,a,b,j,k,l,n,o,p,q,r int32
var s,t int32
if l0==0{goto a
}
if l1==0{goto b
}
g=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if h!=0{goto c
}
r=g
d:if r&255!=0{goto e
}
s=0
f:t=s
g:return t
a:if l1!=0{goto h
}
f=0
i:return f
h:f= -1
goto i
b:return 1
c:i=1
d=l0+i
e=l1+i
a=g
b=h
j:if a&255==0{goto k
}
if uint32((b-65)&255)<26{goto l
}
j=b
m:k=255
if uint32((a-65)&k)<26{goto n
}
l=a
o:n=j&k-l&255
if n!=0{t=n
goto g
}
o=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
q=1
if p!=0{d=d+q
e=e+q
a=o
b=p
goto j
}
r=o
goto d
k:return 1
l:j=b|32
goto m
n:l=a|32
goto o
e:s= -1
goto f
}
func Fn34370(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_,_,_,_,_,_,_,_,_,_=i,k,n,p,r,t,v,x,z,B
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25896752
b= *_i32(a,uint32(l0)+332)
if b!=0{goto c
}
d:i=Fn35521(m,l0+528)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35521(m,l0+464)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35521(m,l0+400)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,l0+336)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn34827(m,l0+260)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn34827(m,l0+192)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34827(m,l0+124)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn34397(m,l0+88)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34397(m,l0+48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn34397(m,l0+4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=m.G0
m.G0=D+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return 0
}
func Fn34405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i,j,k,l,n int32
var o,p,q,r,s int64
if l0==l1{goto a
}
b=l0+4
Fn34395(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e=0
*_u8(a,uint32(b))=uint8(e)
c=l1+4
f=int32(*_u8(a,uint32(c)))
switch f{case 0:goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
a:return l0
b:return 0
c:p= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=p
q= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=q
r= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=r
s= *_i64(a,uint32(c))
*_i64(a,uint32(b))=s
goto a
d:g=2
*_u8(a,uint32(l0)+4)=uint8(g)
h= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=h
i=0
*_u8(a,uint32(l1)+4)=uint8(i)
j= *_i32(a,uint32(l1)+13)
*_i32(a,uint32(l0)+13)=j
o= *_i64(a,uint32(l1)+5)
*_i64(a,uint32(l0)+5)=o
k=int32(*_u16(a,uint32(l1)+21))
*_u16(a,uint32(l0)+21)=uint16(k)
l= *_i32(a,uint32(l1)+17)
*_i32(a,uint32(l0)+17)=l
n= *_i32(a,uint32(l1)+23)
*_i32(a,uint32(l0)+23)=n
return l0
}
func Fn34429(m*base.Module,l0 int32)int32{a:=m.M
var b,j,k,g,c,l,d,n,e,o,f,p,h,i int32
b=Fn34278(m,120)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{goto a
}
k= *_i32(a,uint32(l0)+116)
g= *_i32(a,uint32(l0)+108)
c= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(b)+104)=32
l=2
*_u16(a,uint32(b)+8)=uint16(l)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
d=0
*_i32(a,uint32(b)+116)=d
*_i32(a,uint32(b)+112)=c
*_i32(a,uint32(b)+108)=d
*_i32(a,uint32(b))=25897764
if c<=d{goto a
}
Fn33742(m,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
e=Fn34278(m,c+1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+108)=e
if e==0{goto a
}
if g!=0{goto c
}
f=9844351
d:if c!=0{goto e
}
f:p= *_i32(a,uint32(b)+108)
h=0
*_u8(a,uint32(p+c))=uint8(h)
i= *_i32(a,uint32(b)+108)
if i==h{goto a
}
*_i32(a,uint32(b)+116)=i+(k-f)
a:return b
b:return 0
c:f=g
goto d
e:base.MemoryCopy(m,e,f,c)
goto f
}
func Fn34517(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,t,u,v,w,x,c,y,i,z,j,k,g,l,n int32
var A,h,o,p,B,q,C,r,D,d,E,s,e,F,G int32
f= *_i32(a,uint32(l0)+4)
if l1&-1024!=55296{b= *_i32(a,uint32(f)+32)
t= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{u= *_i32(a,uint32(b))
v=int32(*_u16(a,uint32(u+int32(uint32(l1)>>5)&134217726)))
d=v+l1&63
}else{if uint32(l1)<=1114111{w= *_i32(a,uint32(b)+16)
if w<=l1{x= *_i32(a,uint32(b)+12)
d=x-2
}else{c= *_i32(a,uint32(b))
y=int32(*_u8(a,uint32(b)+22))
if y!=0{i=128
}else{i=2040
}
z=int32(*_u16(a,uint32(c+l1>>14<<1+i)))
j=int32(*_i16(a,uint32(c+int32(uint32(l1)>>8)&62+z<<1)))
k=j&65535
g=int32(uint32(l1)>>4)
l=g&31
if 0<=j{n=1
A=int32(*_u16(a,uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32))))
r=A
}else{h=1
o=2
p=c+k&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(l)>>(uint(o)%32))&6
B=int32(*_u16(a,uint32(p)))
q=g&7<<(uint(h)%32)
C=int32(*_u16(a,uint32(p+q)+2))
r=B<<(uint(q+o)%32)&196608|C
}
d=r+l1&15
}
}else{D= *_i32(a,uint32(b)+12)
d=D-1
}
}
E=int32(*_u16(a,uint32(t+d<<1)))
s=E
}else{s=1
}
e=s&65535
F=int32(*_u16(a,uint32(f)+10))
G=int32(*_u16(a,uint32(f)+30))
return base.B2i32(e==65024)|base.B2i32(uint32(e)<uint32(F))|base.B2i32(uint32(e)<64513)&base.B2i32(uint32(G)<=uint32(e))
}
func Fn34533(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,x,y,z,A,B,c,C,j,D,k,l,g,n int32
var o,E,h,p,q,F,r,G,s,H,d,I,t,i,J,u int32
var K,v,w int32
e= *_i32(a,uint32(l0)+4)
f=1
if l1&-1024!=55296{b= *_i32(a,uint32(e)+32)
x= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{y= *_i32(a,uint32(b))
z=int32(*_u16(a,uint32(y+int32(uint32(l1)>>5)&134217726)))
d=z+l1&63
}else{if uint32(l1)<=1114111{A= *_i32(a,uint32(b)+16)
if A<=l1{B= *_i32(a,uint32(b)+12)
d=B-2
}else{c= *_i32(a,uint32(b))
C=int32(*_u8(a,uint32(b)+22))
if C!=0{j=128
}else{j=2040
}
D=int32(*_u16(a,uint32(c+l1>>14<<1+j)))
k=int32(*_i16(a,uint32(c+int32(uint32(l1)>>8)&62+D<<1)))
l=k&65535
g=int32(uint32(l1)>>4)
n=g&31
if 0<=k{o=1
E=int32(*_u16(a,uint32(c+n<<(uint(o)%32)+l<<(uint(o)%32))))
s=E
}else{h=1
p=2
q=c+l&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(n)>>(uint(p)%32))&6
F=int32(*_u16(a,uint32(q)))
r=g&7<<(uint(h)%32)
G=int32(*_u16(a,uint32(q+r)+2))
s=F<<(uint(r+p)%32)&196608|G
}
d=s+l1&15
}
}else{H= *_i32(a,uint32(b)+12)
d=H-1
}
}
I=int32(*_u16(a,uint32(x+d<<1)))
t=I
}else{t=f
}
i=t&65535
J=int32(*_u16(a,uint32(e)+26))
if uint32(J)<=uint32(i){u=2
}else{u=0
}
K=int32(*_u16(a,uint32(e)+14))
if uint32(i)<uint32(K){v=f
}else{v=u
}
if 65025<uint32(i){w=f
}else{w=v
}
return w
}
func Fn34583(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var f,b,g,a,j,k,l,d,h,i,e int32
if l1<=0{e=l0
goto a
}
f=1
b=l0
g=l1+f
d:a=int32(*(*uint16)(unsafe.Add(c,uint32(b))))
if uint32(a)<=255{goto e
}
if uint32(a)<8206{goto b
}
if uint32(a)<=12336{goto f
}
if 264<uint32((a+706)&65535){goto b
}
d=base.B2i32(uint32((a+443)&65535)<65275)
c:if d!=0{e=b
goto a
}
b:h=1
i=g-h
if h<i{b=b+2
g=i
goto d
}
e=l0+l1<<(uint(f)%32)
a:return e
e:j=int32(*(*uint8)(unsafe.Add(c,uint32(a)+uint32(_consts[282]))))
d=j&1
goto c
f:k=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[283]))))
l= *(*int32)(unsafe.Add(c,uint32(k<<2)+uint32(_consts[284])))
d=int32(uint32(l)>>(uint(a)%32))&1
goto c
}
func Fn34663(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,n,b,o,d,e,f,p,q,c,i,h,r,g,s int32
var t,u,v,w,x,y int32
var j int64
_,_=p,x
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l2))
if o<=0{goto d
}
e:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+240)
e=0
*_u16(a,uint32(d)+536)=uint16(e)
*_i32(a,uint32(d)+24)=e
*_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=0
f= *_i32(a,uint32(l0)+244)
j=0
*_i64(a,uint32(f)+28)=j
*_i32(a,uint32(f)+24)= -1
*_i64(a,uint32(f)+36)=j
Fn24989(m,f+4)
a=m.M
p=Fn35799(m,l0+112,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=25985740
c=l0+264
*_i64(a,uint32(c)+8)=0
i= *_i32(a,uint32(b+12))
*_i32(a,uint32(c)+20)=i
if i!=0{goto f
}
h=0
g: *_i32(a,uint32(c)+16)=h
*_i32(a,uint32(c)+4)=h
r= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=r
g= *_i32(a,uint32(l0)+260)
if g==c{goto b
}
if g==0{goto b
}
s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b: *_i32(a,uint32(l0)+260)=c
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+40)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y==0{goto e
}
a:return
f:h=0
goto g
}
func Fn34672(m*base.Module,l0 int32)int32{a:=m.M
var b,e,k,l,n,c,f,o,p,q,r,g,d,h,i,s int32
var t,u,j int32
b= *_i32(a,uint32(l0)+240)
e= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(b)+12)
if e==k{goto a
}
g=1
d=(e+g)&127
*_i32(a,uint32(b)+20)=d
h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b+d<<2)+24)
*_i32(a,uint32(h)+232)=i
s=int32(*_u16(a,uint32(b+d<<(uint(g)%32))+536))
*_i32(a,uint32(h)+236)=s
*_i32(a,uint32(b)+16)=i
b:t=int32(*_u8(a,uint32(l0)+288))
if t!=0{goto c
}
u= *_i32(a,uint32(l0)+232)
j=u
d:return j
a:l=Fn34694(m,b)
a=m.M
n=m.ExcPending
if n==0{c= *_i32(a,uint32(b)+4)
f=1
o=l^f
*_u8(a,uint32(c)+288)=uint8(o)
p= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+232)=p
q= *_i32(a,uint32(b)+20)
r=int32(*_u16(a,uint32(b+q<<(uint(f)%32)+536)))
*_i32(a,uint32(c)+236)=r
goto b
}
return 0
c:j= -1
goto d
}
func Fn34811(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,n,o,f,g,b,h,c,p,q,r,d,s,t int32
var e,u,v,w,x,i,y,z int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l2))
if n<=0{goto f
}
c:z=m.G0
m.G0=z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if l1==0{goto g
}
Fn35368(m,28250484)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
f= *_i32(a,uint32(l0)+4)
if f==0{goto a
}
g= *_i32(a,uint32(f)+4)
if g<=0{goto a
}
b=0
h:h= *_i32(a,uint32(l0)+4)
c=0
if b<c{d=c
goto d
}
p= *_i32(a,uint32(h)+4)
if p<=b{d=c
goto d
}
q= *_i32(a,uint32(h)+12)
r= *_i32(a,uint32(q+b<<2))
d=r
d:if d==l1{goto i
}
i=b+1
if g!=i{b=i
goto h
}
a:y= *(*int32)(unsafe.Add(a,_consts[285]))
Fn37808(m,y)
a=m.M
goto c
g: *_i32(a,uint32(l2))=1
goto c
b:return
i:s= *_i32(a,uint32(l0)+4)
Fn35884(m,s,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
e= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(e)+4)
if u!=0{goto a
}
v= *_i32(a,uint32(e))
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32))(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l0)+4)=0
goto a
}
func Fn34905(m*base.Module,l0 int32)int32{b:=m.M
var d,c,e,f,g,a,h int32
if uint32(l0)<=55295{d=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[277]))))
a=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[277]))))
a=l0&31+e<<2
}else{if 1114111<uint32(l0){a=3596
}else{if 919551<uint32(l0){a=13540
}else{f=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[276]))))
g=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[277]))))
a=l0&31+g<<2
}
}
}
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[277]))))
return h&3
}
func Fn34906(m*base.Module,l0 int32)int32{b:=m.M
var d,c,e,f,g,a,h int32
if uint32(l0)<=55295{d=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[277]))))
a=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[277]))))
a=l0&31+e<<2
}else{if 1114111<uint32(l0){a=3596
}else{if 919551<uint32(l0){a=13540
}else{f=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[276]))))
g=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[277]))))
a=l0&31+g<<2
}
}
}
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[277]))))
return h&7
}
func Fn34926(m*base.Module,l0 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i,j int32
if uint32(l0)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[286])))
b=l0&31+e<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[286])))
b=l0&31+f<<2
}else{if 1114111<uint32(l0){b=6052
}else{g=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[287])))
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[286])))
b=l0&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[286])))
j= *_i32(a,uint32(i<<2)+uint32(_consts[288]))
return j&d
}
func Fn34927(m*base.Module,l0 int32)int32{a:=m.M
var g,c,h,i,j,b,d,e,f int32
if uint32(l0)<=55295{g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[289])))
b=l0&31+g<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[289])))
b=l0&31+h<<2
}else{if 1114111<uint32(l0){b=4756
}else{i=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[290])))
j=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[289])))
b=l0&31+j<<2
}
}
}
d=1
e=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[289])))
if 704<=uint32(e){f= -1
}else{f=int32(uint32(e)>>6)-d
}
return f
}
func Fn34961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,b,C,f,D,g,s,E,t,F,d,h,i,G,c int32
var H,u,j,e,v,w,k,x,y,z,l,A,n,o,I,J int32
var B,K,p,L,N,O,P int32
_,_=I,O
q=0
r=m.G0
b=r+ -64
m.G0=b
C= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(C+l1<<3))
D= *_i32(a,uint32(l0)+16)
g=int32(*_i16(a,uint32(l0)+12))
if g<q{goto d
}
s=g>>5
e:if uint32(f)<uint32(s){goto f
}
d=65535
g:h=l0+8
i=f+1
G=m.G0
c=G-16
m.G0=c
H= *_i32(a,uint32(h)+8)
u=int32(*_u16(a,uint32(h)+4))
j=base.I32_extend16_s(u)
if j<0{goto h
}
e=j>>5
i:if i<e{goto j
}
v=e
k:w=0
if w<=i{goto l
}
k=w
m:if u&17==0{goto n
}
o:n= -2
o=l0+14
a: *_i32(a,uint32(c)+12)=o+k<<1
I=Fn35510(m,b,0,c+12,n)
a=m.M
J= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=J
m.G0=c+16
B=int32(*_u16(a,uint32(b)+4))
if B&17!=0{p=q
goto b
}
if B&2!=0{goto p
}
K= *_i32(a,uint32(b)+16)
p=K
b:L=Fn34958(m,l0,p+l2<<1,l3)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O=Fn35521(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
m.G0=b- -64
return L
d:s=D
goto e
f:E= *_i32(a,uint32(l0)+24)
if g&2!=0{goto q
}
t=E
r:F=int32(*_u16(a,uint32(f<<1+t)))
d=F
goto g
q:t=l0+14
goto r
h:e=H
goto i
j:v=i
goto k
l:k=v
goto m
n:x=e-k
if d<x{goto s
}
y=x
t:z=0
if z<=d{goto u
}
l=z
v:if j&2!=0{goto w
}
A= *_i32(a,uint32(h)+16)
if A!=0{n=l
o=A
goto a
}
goto o
s:y=d
goto t
u:l=y
goto v
w:n=l
o=l0+14
goto a
p:p=r+ -58
goto b
c:return 0
}
func Fn35190(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,e,p,f,g,c,h,i,q,d,j,k,r,l,s int32
var n int32
b= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(l0)+22))
if o!=0{e=128
}else{e=2040
}
p=int32(*_u16(a,uint32(b+l1>>14<<1+e)))
f=int32(*_i16(a,uint32(b+int32(uint32(l1)>>8)&62+p<<1)))
g=f&65535
c=int32(uint32(l1)>>4)
h=c&31
if 0<=f{i=1
q=int32(*_u16(a,uint32(b+h<<(uint(i)%32)+g<<(uint(i)%32))))
n=q
}else{d=1
j=2
k=b+g&32767<<(uint(d)%32)+c&24<<(uint(d)%32)+int32(uint32(h)>>(uint(j)%32))&6
r=int32(*_u16(a,uint32(k)))
l=c&7<<(uint(d)%32)
s=int32(*_u16(a,uint32(k+l)+2))
n=r<<(uint(l+j)%32)&196608|s
}
return n+l1&15
}
func Fn35370(m*base.Module,l0 int32)int32{a:=m.M
var x,b,y,z,k,l,A,B,n,C,D,E,F,f,G,c int32
var g,e,o,p,H,I,J,q,r,s,t,h,u,i,j,v int32
var d,w int32
x=m.G0
b=x-16
m.G0=b
y= *(*int32)(unsafe.Add(a,_consts[291]))
if y!= -1{goto g
}
h:k=1
*_u8(a,uint32(b)+8)=uint8(k)
l= *(*int32)(unsafe.Add(a,_consts[292]))
*_i32(a,uint32(b)+4)=l
Fn35364(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0))
if B!=0{goto i
}
*_i32(a,uint32(l0))=1
f=k
c:G=int32(*_u8(a,uint32(b)+8))
if G==1{goto j
}
k:m.G0=b+16
return f
g: *_i32(a,uint32(b)+4)=22867
*_i32(a,uint32(b)+12)=b+4
Fn35360(m,b+12)
a=m.M
z=m.ExcPending
if z==0{goto h
}
b:return 0
i:n=0
C= *_i32(a,uint32(l0))
if C!=1{f=n
goto c
}
l:D= *(*int32)(unsafe.Add(a,_consts[293]))
Fn35363(m,D,b+4)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(l0))
if F==1{goto l
}
f=n
goto c
j:c= *_i32(a,uint32(b)+4)
g=0
e= *_i32(a,uint32(c))
o=e&128
p=e&15
if p==g{i=g
j=g
goto a
}
H=28255056
I= *(*int32)(unsafe.Add(a,_consts[294]))
if I!=H{goto m
}
n:J= *(*int32)(unsafe.Add(a,_consts[295]))
q= *_i32(a,uint32(c)+4)
if J!=q&1073741823{goto d
}
if e&3!=1{goto e
}
r= *_i32(a,uint32(c)+20)
if r==0{goto e
}
*_i32(a,uint32(c)+20)=r-1
o:goto k
d:goto o
a:v=c+4
p:d= *_i32(a,uint32(v))
if d==d{goto q
}
w=d
r: *_i32(a,uint32(v))=w
if d!=d{goto p
}
if p==0{goto f
}
if o==0{goto f
}
*_i32(a,uint32(j)+80)=0
f:goto d
m:Fn37797(m)
a=m.M
goto n
e:if o!=0{goto s
}
t:s=q<<1&(e<<29)>>31&2147483647
t= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(c)+16)
*_i32(a,uint32(t))=h
u=28255056
if h==28255128{i=s
j=u
goto a
}
*_i32(a,uint32(h-4))=t
i=s
j=u
goto a
s: *(*int32)(unsafe.Add(a,_consts[296]))=c+16
goto t
q:w=i
goto r
}
func Fn35373(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,k,f,b,l,n,c,d,o,e,p,q,r,g int32
var s int32
h= *_i32(a,uint32(l0))
if 0<h{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[297]))
if i==2{goto c
}
j=Fn35370(m,28251680)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto c
}
f=0
b=Fn35224(m,f,26253396,26253400,22869,f,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[299]))=b
n= *_i32(a,uint32(l0))
if 0<n{goto e
}
c=0
if b==c{e=c
goto d
}
d= *_i32(a,uint32(b)+4)
if d==0{e=c
goto d
}
o=Fn35210(m,d)
a=m.M
e=o+d
d: *(*int32)(unsafe.Add(a,_consts[300]))=e
f:Fn34999(m,18,22870)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[298]))=q
Fn35371(m,28251680)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l0))
return base.B2i32(s<=0)
c:g= *(*int32)(unsafe.Add(a,_consts[298]))
if g<=0{goto b
}
*_i32(a,uint32(l0))=g
goto b
a:return 0
e: *(*int32)(unsafe.Add(a,_consts[299]))=0
goto f
}
func Fn35517(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var s,c,t,d,u,a,e,h,i,j,f,k,g,l,v,n int32
var o,p,q,r,w,x int32
_=w
s=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(s)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
c=int32(*(*int16)(unsafe.Add(b,uint32(l1)+4)))
if l2<0{t= *(*int32)(unsafe.Add(b,uint32(l1)+8))
if c<0{d=t
}else{d=c>>5
}
f=d
k=d
g=d&(d>>31)
}else{u= *(*int32)(unsafe.Add(b,uint32(l1)+8))
if c<0{a=u
}else{a=c>>5
}
if l2<a{e=l2
}else{e=a
}
if e<a{h=e
}else{h=a
}
i=0
if i<=a{j=h
}else{j=i
}
f=a-e
k=a
g=j
}
l=0
v= *(*int32)(unsafe.Add(b,uint32(l1)+16))
if c&2!=0{n=l1+6
}else{n=v
}
o=k-g
if f<o{p=f
}else{p=o
}
q=0
if q<=f{r=p
}else{r=q
}
w=Fn35518(m,l0,l,l,n,g,r)
b=m.M
x=m.ExcPending
if x!=0{return 0
}
return l0
}
func Fn35529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,c,d,e,k,l,b,f,g,h,n,o,p,q int32
i=int32(*_u8(a,uint32(l0)+4))
if i&4==0{goto a
}
j= *_i32(a,uint32(l0)+16)
c=j-4
d= *_i32(a,uint32(c))
e=1
*_i32(a,uint32(c))=d-e
if d!=e{goto a
}
k= *_i32(a,uint32(l0)+16)
Fn34280(m,k-4)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
a:b=int32(*_u16(a,uint32(l1)+4))
*_u16(a,uint32(l0)+4)=uint16(b)
f=base.I32_extend16_s(b)
if b&2!=0{goto d
}
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=n
o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=o
if f<0{goto e
}
f:q=1
*_u16(a,uint32(l1)+4)=uint16(q)
*_i64(a,uint32(l1)+12)=0
b:return l0
c:return 0
d:if l0==l1{goto b
}
g=f>>5<<1
if g==0{goto b
}
h=6
base.MemoryCopy(m,l0+h,l1+h,g)
return l0
e:p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=p
goto f
}
func Fn35545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,b,v,l,f,e,n,o,g,p,q,r,h,s,c,i int32
var w,j,x,y,z,A,d,k,t,B int32
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l1)+8)
l=int32(*_u16(a,uint32(l1)+4))
f=base.I32_extend16_s(l)
if f<0{goto d
}
e=f>>5
e:if l2<e{goto f
}
n=e
g:o=0
if o<=l2{goto h
}
g=o
i:if l&17==0{goto j
}
k:c= -2
i=l1+6
a: *_i32(a,uint32(b)+12)=i+g<<1
w=8
*_u16(a,uint32(l0)+4)=uint16(w)
*_i32(a,uint32(l0))=26254004
j= *_i32(a,uint32(b+12))
if j==0{goto l
}
if c< -1{goto b
}
if 1&base.B2i32(c== -1)!=0{goto b
}
if c!= -1{d=c
k=8
goto m
}
z=Fn35766(m,j)
a=m.M
A=int32(*_u16(a,uint32(l0)+4))
d=z
k=A
m:if d<=1023{goto n
}
*_i32(a,uint32(l0)+8)=d
t=k| -32
o: *_i32(a,uint32(l0)+16)=j
*_u16(a,uint32(l0)+4)=uint16(t)
*_i32(a,uint32(l0)+12)=d+0
c:B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=B
m.G0=b+16
return
d:e=v
goto e
f:n=l2
goto g
h:g=n
goto i
j:p=e-g
if l3<p{goto p
}
q=p
q:r=0
if r<=l3{goto r
}
h=r
s:if f&2!=0{goto t
}
s= *_i32(a,uint32(l1)+16)
if s!=0{c=h
i=s
goto a
}
goto k
p:q=l3
goto q
r:h=q
goto s
t:c=h
i=l1+6
goto a
l:x=2
*_u16(a,uint32(l0)+4)=uint16(x)
goto c
b:y=1
*_u16(a,uint32(l0)+4)=uint16(y)
*_i64(a,uint32(l0)+12)=0
goto c
n:t=k&31|d<<5
goto o
}
func Fn35549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var b,d,r,s,f,t,e,h,i,g,j,k,l,n,o,p int32
var q,a int32
b= -1
if l3==0{a=b
goto a
}
if l2<0{a=b
goto a
}
if l1==0{a=b
goto a
}
d=int32(*(*int16)(unsafe.Add(c,uint32(l0)+4)))
if d&1!=0{a=b
goto a
}
if l3<0{goto b
}
c:s= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if d&2!=0{goto d
}
f=s
e:t= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if d<0{goto f
}
e=d>>5
g:if l4<e{goto h
}
h=e
i:i=0
if i<=l4{goto j
}
g=i
k:j=e-g
if l5<j{goto l
}
k=j
m:l=0
if l<=l5{goto n
}
n=l
o:o=1
p=Fn35764(m,f+g<<1,n,l1+l2<<(uint(o)%32),l3)
c=m.M
if p!=0{goto p
}
q= -1
q:a=q
a:return a
b:r=int32(*(*uint16)(unsafe.Add(c,uint32(l1+l2<<1))))
if r==0{a=b
goto a
}
goto c
d:f=l0+6
goto e
f:e=t
goto g
h:h=l4
goto i
j:g=h
goto k
l:k=l5
goto m
n:n=k
goto o
p:q=(p-f)>>(uint(o)%32)
goto q
}
func Fn35721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,v,c,w,x,o,y,z,A,B,g,p,C,q,r,k int32
var D,E,F,d,h,s,G,i,b,H,e,I,l,J,j,K int32
var t,u,L,f int32
n=0
v=m.G0
c=v-16
m.G0=c
w= *_i32(a,uint32(l4))
if n<w{f=n
goto a
}
if l1<0{goto d
}
x= *_i32(a,uint32(l0)+16)
o=base.I32_div_s(x,int32(2))
if l1<o{goto e
}
g=l1-o
p= *_i32(a,uint32(l0)+44)
if p==0{goto f
}
C= *_i32(a,uint32(p)+4)
q=C
g:if g<q{goto h
}
*_i32(a,uint32(l4))=8
f= -1
a:m.G0=c+16
return f
d: *_i32(a,uint32(l4))=1
f= -1
goto a
e:y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(y+l1<<3))
*_i32(a,uint32(l2))=z
A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(A+l1<<3+4))
*_i32(a,uint32(l3))=B-1
f=0
goto a
f:q=0
goto g
h:r= *_i32(a,uint32(l0)+44)
k=0
if g<k{d=k
goto c
}
D= *_i32(a,uint32(r)+4)
if D<=g{d=k
goto c
}
E= *_i32(a,uint32(r)+12)
F= *_i32(a,uint32(E+g<<2))
d=F
c:h=0
*_i32(a,uint32(c)+12)=h
s=c+12
G= *_i32(a,uint32(d)+8)
i=int32(*_i16(a,uint32(d)+4))
if i<h{goto i
}
b=i>>5
j:H= *_i32(a,uint32(l4))
if H<=0{goto k
}
t=b
l:u=t
m:L= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=L
f=u
goto a
i:b=G
goto j
k:if i&1!=0{goto n
}
e= *_i32(a,uint32(s))
if b<=0{j=e
goto b
}
if h<b{j=e
goto b
}
I= *_i32(a,uint32(d)+16)
if i&2!=0{goto o
}
l=I
p:if l==e{j=e
goto b
}
Fn35776(m,e,l,b)
a=m.M
J= *_i32(a,uint32(s))
j=J
b:K=Fn35780(m,j,h,b,l4)
a=m.M
t=K
goto l
n: *_i32(a,uint32(l4))=1
u=b
goto m
o:l=d+6
goto p
}
func Fn35802(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var e,i,f,c,b,j,k,g,l,h,d int32
e=0
i= *_i32(a,uint32(l3))
if e<i{d=e
goto a
}
if 18446744071562067967<=uint64(l2-2147483648){goto b
}
c: *_i32(a,uint32(l3))=1
return 0
a:return d
d:b=Fn35800(m,l0,480,l3)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
k= *_i32(a,uint32(l3))
if 0<k{d=b
goto a
}
*_i32(a,uint32(b)+60)=c
*_i32(a,uint32(b)+52)=26275060
g=base.I32_wrap_i64(l2)
*_i32(a,uint32(b)+92)=g
*_i32(a,uint32(b)+88)=g
if l2<0{goto f
}
g:h= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+64)=h
*_i32(a,uint32(b)+68)=h+240
d=b
goto a
b:if l2==0{goto h
}
f=l1
i:if l1!=0{goto j
}
c=f
k:if c!=0{goto d
}
goto c
h:f=26275056
goto i
j:c=l1
goto k
e:return 0
f: *_i32(a,uint32(b)+92)=0
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=l|2
goto g
}
func Fn35842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,o,b,p,q,r,c,s,t,d,h,i,e,j,u,k int32
var v,w,l,x,f,n,y,z int32
_=y
g=0
o=m.G0
b=o+ -64
m.G0=b
if l1!=0{goto b
}
c:m.G0=b- -64
return
b:p=2
*_u16(a,uint32(b)+4)=uint16(p)
*_i32(a,uint32(b))=26254004
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+12)
c=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l1,b,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c)+8)
d=int32(*_i16(a,uint32(c)+4))
if d<0{goto d
}
h=d>>5
e:if 0<h{goto f
}
g:y=Fn35521(m,b)
a=m.M
z=m.ExcPending
if z==0{goto c
}
a:return
d:h=t
goto e
f:i=d
e=g
j=g
h:u= *_i32(a,uint32(c)+16)
if i&2!=0{goto i
}
k=u
j:v=int32(*_u16(a,uint32(k+e)))
Fn35840(m,l0,v,1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=j+1
x= *_i32(a,uint32(c)+8)
f=int32(*_i16(a,uint32(c)+4))
if f<0{goto k
}
n=f>>5
l:if l<n{i=f
e=e+2
j=l
goto h
}
goto g
i:k=c+6
goto j
k:n=x
goto l
}
func Fn35963(m*base.Module,l0 int32)int32{a:=m.M
var h,d,e,r,f,b,s,i,j,c,k,l,n,t,u,o int32
var p,q,g int32
h=0
if l0==h{goto c
}
d=h
d:e=d+4
r= *_i32(a,uint32(l0+d))
if r!=0{d=e
goto d
}
f=0
if e==4{g=f
goto b
}
b=Fn36085(m,e,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{g=f
goto b
}
i=0
j= *_i32(a,uint32(l0))
if j!=0{goto e
}
q=i
f: *_i32(a,uint32(b+q<<2))=0
g=b
b:return g
c:return 0
a:return 0
e:c=f
k=i
l=j
g:n=Fn36095(m,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c+b))=n
if n==0{goto h
}
o=k+1
p= *_i32(a,uint32(c+(l0+4)))
if p!=0{c=c+4
k=o
l=p
goto g
}
q=o
goto f
h:Fn36084(m,b,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
}
func Fn36047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,c,h,i,j,k,d,l,n,o,p,q,r,b int32
var s int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0!=0{goto d
}
Fn37790(m,9260818,9125277,1598,8785682)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
b:s=m.G0
m.G0=s+32
return b
e:Fn37790(m,9260281,9125277,1599,8785682)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:c= *_i32(a,uint32(l0)+12)
if c==0{goto e
}
switch l1-7{case 0:goto f
case 1:goto g
default:}
h:d= *_i32(a,uint32(l0)+16)
if d==0{goto i
}
l= *_i32(a,uint32(d)+8)
n= *_i32(a,uint32(l)+8)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto b
g:i= *_i32(a,uint32(c))
j=Fn16442(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<=0{goto h
}
b=1
goto b
f:h= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=h
b=1
goto b
a:return 0
i:b=0
goto b
}
func Fn36103(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h,i,j,k,l,n int32
if l1!=0{goto c
}
Fn37790(m,9260748,9130324,417,9089665)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560313,9130324,420,9089665)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9260832,9130324,419,9089665)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9260885,9130324,418,9089665)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if l0==0{goto f
}
d= *_i32(a,uint32(l0)+8)
if d==0{goto e
}
e=int32(*_u16(a,uint32(l0)))
if e!=3{goto d
}
g:b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(f)+12)
c=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<0{goto h
}
b:return c
a:return 0
h:i= *(*int32)(unsafe.Add(a,_consts[42]))
if i==27{goto g
}
goto b
goto b
}
func Fn36143(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,j,e,c,k,l,n,o,p,f,q,g,h,r,i int32
_=q
*_i32(a,uint32(l0))=0
d=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,d)
a=m.M
if b==0{goto a
}
j=int32(*_u8(a,uint32(b-4)))
if j&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a:if b==0{goto b
}
*_i32(a,uint32(b))=1
if 0<l2{goto c
}
d: *_i32(a,uint32(l0))=b
return 0
b:return-5
c:e=l2
c=l3
e:k= *_i32(a,uint32(l1)+12)
if k<=1{goto f
}
g:f= *_i32(a,uint32(c))
q=Fn36144(m,b+48,f,f)
a=m.M
h:i=e-1
if i!=0{e=i
c=c+4
goto e
}
goto d
i:g= *_i32(a,uint32(c))
h=b+16+int32(uint32(g)>>3)&536870908
r= *_i32(a,uint32(h))
*_i32(a,uint32(h))=int32(int64(r)|int64(int32(1)<<(uint(g)%32)))
goto h
f:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l1)+24)
o=m.T0[n].(func(*base.Module,int32)int32)(m,l)
a=m.M
p=m.ExcPending
if p!=0{goto j
}
if o==1{goto i
}
goto g
j:return 0
}
func Fn36221(m*base.Module,l0 int32){a:=m.M
var i,y,z,A,j,c,k,l,B,b,n,C,D,E,o,d int32
var p,q,F,r,G,e,s,f,t,u,H,I,g,v,h,w int32
var x,J int32
i=0
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
m.G0=A-32
j= *_i32(a,uint32(l0)+16)
if 0<j{goto d
}
e:h= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+12)
if w<=0{goto a
}
x=w<<2
if x==0{goto a
}
base.MemoryFill(m,h,int32(0),x)
a: *_i32(a,uint32(l0)+8)= -1
*_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0))= -1
if h!=0{goto f
}
g:Fn38023(m,l0)
a=m.M
J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:c=i
k=i
l=j
h:B= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(B+c))
if b!=0{goto i
}
g=l
j:v=k+1
if v<g{c=c+4
k=v
l=g
goto h
}
goto e
i:n=0
C=m.G0
D=m.G4
if C-D<65536{goto k
}
E=m.G0
m.G0=E-32
o= *_i32(a,uint32(b)+16)
if 0<o{goto l
}
m:f= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(b)+12)
if t<=0{goto b
}
u=t<<2
if u==0{goto b
}
base.MemoryFill(m,f,int32(0),u)
b: *_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b))= -1
if f!=0{goto n
}
o:Fn38023(m,b)
a=m.M
H=m.G0
m.G0=H+32
I= *_i32(a,uint32(l0)+16)
g=I
goto j
k:base.Wasm_trap_unreachable()
for{}
l:d=n
p=n
q=o
p:F= *_i32(a,uint32(b)+20)
r= *_i32(a,uint32(F+d))
if r!=0{goto q
}
e=q
r:s=p+1
if s<e{d=d+4
p=s
q=e
goto p
}
goto m
q:Fn36221(m,r)
a=m.M
G= *_i32(a,uint32(b)+16)
e=G
goto r
n:Fn38023(m,f)
a=m.M
goto o
f:Fn38023(m,h)
a=m.M
goto g
}
func Fn36334(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,b,g,c,p,h,q,r,i,s,j,k,l,t,n int32
var u,d,v,f int32
e=0
o=m.G0
b=o-32
m.G0=b
g= -223
c=l2-l1
if 30<uint32(c){f=g
}else{if c!=0{base.MemoryCopy(m,b,l1,c)
}else{}
p=0
*_u8(a,uint32(b+c))=uint8(p)
h=4
if uint32(h)<uint32(c-h){d=e
}else{q=int32(*_u8(a,uint32(b)+2))
r=int32(*_u8(a,uint32(q)+uint32(_consts[301])))
i=int32(*_u8(a,uint32(b)))
s=int32(*_u8(a,uint32(i)+uint32(_consts[301])))
j=c+r+s
if 55<uint32(j){d=e
}else{k=j<<3
l= *_i32(a,uint32(k)+uint32(_consts[302]))
t=int32(*_u8(a,uint32(l)))
if i!=t{d=e
}else{n=1
u=Fn37990(m,b+n,l+n)
a=m.M
if u!=0{d=e
}else{d=k+27953296
}
}
}
}
if d==0{f=g
}else{v= *_i32(a,uint32(d)+4)
f=v
}
}
m.G0=b+32
return f
}
func Fn36345(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,b,g,c,p,h,q,r,i,s,j,k,l,t,n int32
var u,d,v,f int32
e=0
o=m.G0
b=o-32
m.G0=b
g= -223
c=l2-l1
if 30<uint32(c){f=g
}else{if c!=0{base.MemoryCopy(m,b,l1,c)
}else{}
p=0
*_u8(a,uint32(b+c))=uint8(p)
h=4
if uint32(h)<uint32(c-h){d=e
}else{q=int32(*_u8(a,uint32(b)+2))
r=int32(*_u8(a,uint32(q)+uint32(_consts[303])))
i=int32(*_u8(a,uint32(b)))
s=int32(*_u8(a,uint32(i)+uint32(_consts[303])))
j=c+r+s
if 55<uint32(j){d=e
}else{k=j<<3
l= *_i32(a,uint32(k)+uint32(_consts[304]))
t=int32(*_u8(a,uint32(l)))
if i!=t{d=e
}else{n=1
u=Fn37990(m,b+n,l+n)
a=m.M
if u!=0{d=e
}else{d=k+27953840
}
}
}
}
if d==0{f=g
}else{v= *_i32(a,uint32(d)+4)
f=v
}
}
m.G0=b+32
return f
}
func Fn36405(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,h,i,j,k,d,l,c,n,e,f,o,p,q,g,r int32
a=l0
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
if 16777216<=uint32(a){goto b
}
if uint32(a)<65536{c=l1
goto c
}
d=l1
d:l=int32(uint32(a)>>16)
*(*uint8)(unsafe.Add(b,uint32(d)))=uint8(l)
c=d+1
c:if a&65280==0{goto e
}
f:n=int32(uint32(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(n)
e=c+1
g: *(*uint8)(unsafe.Add(b,uint32(e)))=uint8(a)
f=e-l1+1
o= *(*int32)(unsafe.Add(b,_consts[305]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,l1)
b=m.M
q=m.ExcPending
if q!=0{goto h
}
if p!=f{goto i
}
g=f
j:r=m.G0
m.G0=r+32
return g
a:base.Wasm_trap_unreachable()
for{}
b:k=int32(uint32(a)>>24)
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(k)
d=l1+1
goto d
e:if l1==c{e=l1
goto g
}
goto f
h:return 0
i:g= -400
goto j
}
func Fn36659(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,t,u,v,w,x,y,z,A,f,g,j,b,B,k,C int32
var h,l,c,D,n,o,i,E,F,p,q,G,H,I,r,J int32
var K,L,N,O,s,P,Q,d int32
e= -1
if l0==0{d=e
goto a
}
t= *_i32(a,uint32(l0)+260)
switch t-4{case 0,2:goto f
default:}
Fn36713(m,l0,8545051,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return-1
a:return d
f:Fn36719(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if 0<l2{goto g
}
h:d=1
goto a
b:return 0
g:w= *_i32(a,uint32(l0)+816)
x= *_i32(a,uint32(l0)+820)
if l2<=w-x-5{goto i
}
y=Fn36714(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y<0{d=e
goto a
}
A= *_i32(a,uint32(l0)+820)
f=l2+A+5
g= *_i32(a,uint32(l0)+816)
if uint32(g)<uint32(f){goto j
}
o=0
k:i=o
e:if i!=0{E=int32(*_u8(a,uint32(l0)+275))
return 0-(E^1)
}
i:F=100
p= *_i32(a,uint32(l0)+820)
q=p+5
G=Fn36699(m,q,l0)
a=m.M
if G!=0{goto l
}
H= *_i32(a,uint32(l0)+812)
I= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(H+I))=uint8(F)
*_i32(a,uint32(l0)+828)=q
*_i32(a,uint32(l0)+824)=p+1
r=0
m:if r<0{d=e
goto a
}
J= *_i32(a,uint32(l0)+828)
K=Fn36699(m,J+l2,l0)
a=m.M
if K!=0{goto n
}
if l2!=0{goto o
}
p:O= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=O+l2
s=0
q:if s<0{d=e
goto a
}
P=Fn36709(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P<0{d=e
goto a
}
goto h
j:j=g
r:b=j<<1
if 0<b{goto s
}
t:if uint32(b)<uint32(f){h=g
goto c
}
if b<=0{h=g
goto c
}
B= *_i32(a,uint32(l0)+812)
k=Fn38025(m,B,b)
a=m.M
if k==0{goto u
}
*_i32(a,uint32(l0)+816)=b
*_i32(a,uint32(l0)+812)=k
i=0
goto e
s:if uint32(b)<uint32(f){j=b
goto r
}
goto t
c:l=h
v:c=l- -8192
if 0<c{goto w
}
x:if uint32(c)<uint32(f){goto d
}
if c<=0{goto d
}
D= *_i32(a,uint32(l0)+812)
n=Fn38025(m,D,c)
a=m.M
if n==0{goto d
}
*_i32(a,uint32(l0)+816)=c
*_i32(a,uint32(l0)+812)=n
i=0
goto e
u:C= *_i32(a,uint32(l0)+816)
h=C
goto c
w:if uint32(c)<uint32(f){l=c
goto v
}
goto x
d:Fn36746(m,l0+884,9742989)
a=m.M
o= -1
goto k
l:r= -1
goto m
n:s= -1
goto q
o:L= *_i32(a,uint32(l0)+812)
N= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,L+N,l1,l2)
goto p
}
func Fn36674(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,b,e,f,l,g,h,n,o,p,i,j,d int32
c=0
k=m.G0
b=k-32
m.G0=b
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0))
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+4)
h=0
if base.B2i32(l2<g)&base.B2i32(h<=l2)==h{goto c
}
o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(o+l1<<2))
i= *_i32(a,uint32(p+l2<<3))
if i!= -1{goto d
}
j=0
e:d=j
a:m.G0=b+32
return d
b: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=e-1
Fn36630(m,l0+100,9095359,b+16)
a=m.M
l=m.ExcPending
if l==0{d=c
goto a
}
f:return 0
c: *_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=g-1
Fn36630(m,l0+100,9095395,b)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
d=c
goto a
d:j=i
goto e
}
func Fn36675(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,d,e,f,j,g,h,k,l,n,o,c int32
i=m.G0
b=i-32
m.G0=b
d=1
if l0==0{c=d
goto a
}
e= *_i32(a,uint32(l0))
f=0
if base.B2i32(l1<e)&base.B2i32(f<=l1)==f{goto b
}
g= *_i32(a,uint32(l0)+4)
h=0
if base.B2i32(l2<g)&base.B2i32(h<=l2)==h{goto c
}
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l+l1<<2))
o= *_i32(a,uint32(n+l2<<3))
c=base.B2i32(o== -1)
a:m.G0=b+32
return c
b: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=e-1
Fn36630(m,l0+100,9095359,b+16)
a=m.M
j=m.ExcPending
if j==0{c=d
goto a
}
d:return 0
c: *_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=g-1
Fn36630(m,l0+100,9095395,b)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
c=d
goto a
}
func Fn36832(m*base.Module,l0 int32,l1 int32)int32{k:=m.M
var e,a,b,l,f,g,h,c,i,j,d int32
_=l
if l1<=0{d=l0
goto a
}
e=l1
a=l0
e:b=int32(*(*int8)(unsafe.Add(k,uint32(a))))
if 0<=b{goto f
}
l=base.B2i32(uint32((b+95)&255)<63)
if uint32((b+95)&255)<63{goto c
}
if uint32(e)<2{goto c
}
if 31<=uint32((b+127)&255){goto g
}
d:f=2
g=int32(*(*int8)(unsafe.Add(k,uint32(a)+1)))
if g< -3{c=f
goto b
}
if uint32((g+-64)&255)<63{c=f
goto b
}
d=a
a:return d-l0
h:d=i
goto a
b:i=a+c
j=e-c
if 0<j{e=j
a=i
goto e
}
goto h
f:if b!=0{c=1
goto b
}
d=a
goto a
c:h=1
if uint32((b+95)&255)<63{c=h
goto b
}
if uint32(e)<2{d=a
goto a
}
c=h
goto b
g:if 28<uint32((b+32)&255){d=a
goto a
}
goto d
goto d
}
func Fn36848(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,d,h,i,j,e,k,l,n,f,a,c int32
if l0==0{c= -1
goto d
}
g= *(*int32)(unsafe.Add(b,uint32(l0)))
switch g{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
default:}
a:d=0
h= *(*int32)(unsafe.Add(b,uint32(l0)+12))
i=Fn17994(m,h,l1,d)
b=m.M
j=m.ExcPending
if j!=0{goto c
}
if 0<i{c=d
goto d
}
e=Fn17917(m)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
if e!=0{goto k
}
f=0
l: *(*int32)(unsafe.Add(b,uint32(l0)+8))=f
a=2
b: *(*int32)(unsafe.Add(b,uint32(l0)+4))=a
c= -1
d:return c
j:if 64<=uint32(l2){goto a
}
a=1
goto b
i:if 48<=uint32(l2){goto a
}
a=1
goto b
h:if 32<=uint32(l2){goto a
}
a=1
goto b
g:if 28<=uint32(l2){goto a
}
a=1
goto b
f:if 20<=uint32(l2){goto a
}
a=1
goto b
e:if 16<=uint32(l2){goto a
}
a=1
goto b
c:return 0
k:l=Fn17923(m,e)
b=m.M
n=m.ExcPending
if n!=0{goto c
}
f=l
goto l
}
func Fn36996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,d,c,o,p,q,r,s,t int32
var u,v,w,x,y,z,e,A,f int32
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
b=i-16
m.G0=b
j=0
*_u8(a,uint32(b)+15)=uint8(j)
k= *(*int32)(unsafe.Add(a,_consts[306]))
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
if l==0{d=0
for{c=l0+d
o=int32(*_u8(a,uint32(c)))
p=int32(*_u8(a,uint32(b)+15))
q=o|p
*_u8(a,uint32(b)+15)=uint8(q)
r=int32(*_u8(a,uint32(c+1)))
s=int32(*_u8(a,uint32(b)+15))
t=r|s
*_u8(a,uint32(b)+15)=uint8(t)
u=int32(*_u8(a,uint32(c+2)))
v=int32(*_u8(a,uint32(b)+15))
w=u|v
*_u8(a,uint32(b)+15)=uint8(w)
x=int32(*_u8(a,uint32(c+3)))
y=int32(*_u8(a,uint32(b)+15))
z=x|y
*_u8(a,uint32(b)+15)=uint8(z)
e=d+4
if e!=32{d=e
continue
}
break
break
}
A=int32(*_u8(a,uint32(b)+15))
f=(A<<23-8388608)>>31
}else{f= -1
}
m.G0=b+16
return f
}
}
func Fn37016(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,b,c,k,l,e,n,o,f,p,q,r,g,s,t int32
var u,h,v,w,i,x,y,z,A,B int32
d=0
j=m.G0
b=j-16
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=l1
*_u16(a,uint32(b)+6)=uint16(d)
c=d
for{k=int32(*_u16(a,uint32(b)+6))
l= *_i32(a,uint32(b)+12)
e=l+c
n=int32(*_u8(a,uint32(e)))
o= *_i32(a,uint32(b)+8)
f=o+c
p=int32(*_u8(a,uint32(f)))
q=k|(n^p)
*_u16(a,uint32(b)+6)=uint16(q)
r=int32(*_u16(a,uint32(b)+6))
g=1
s=int32(*_u8(a,uint32(e+g)))
t=int32(*_u8(a,uint32(f+g)))
u=r|(s^t)
*_u16(a,uint32(b)+6)=uint16(u)
h=c+2
if h!=16{c=h
continue
}
break
break
}
v=int32(*_u16(a,uint32(b)+6))
*_u16(a,uint32(b)+6)=uint16(v)
w=int32(*_u16(a,uint32(b)+6))
i=1
x=w-i
*_u16(a,uint32(b)+6)=uint16(x)
y=int32(*(*uint16)(unsafe.Add(a,_consts[307])))
z=int32(*_u16(a,uint32(b)+6))
A=int32(uint32(y)>>2)^int32(uint32(z)>>15)
*_u16(a,uint32(b)+6)=uint16(A)
B=int32(*_u16(a,uint32(b)+6))
return B-i
}
func Fn37017(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,b,c,k,l,e,n,o,f,p,q,r,g,s,t int32
var u,h,v,w,i,x,y,z,A,B int32
d=0
j=m.G0
b=j-16
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=l1
*_u16(a,uint32(b)+6)=uint16(d)
c=d
for{k=int32(*_u16(a,uint32(b)+6))
l= *_i32(a,uint32(b)+12)
e=l+c
n=int32(*_u8(a,uint32(e)))
o= *_i32(a,uint32(b)+8)
f=o+c
p=int32(*_u8(a,uint32(f)))
q=k|(n^p)
*_u16(a,uint32(b)+6)=uint16(q)
r=int32(*_u16(a,uint32(b)+6))
g=1
s=int32(*_u8(a,uint32(e+g)))
t=int32(*_u8(a,uint32(f+g)))
u=r|(s^t)
*_u16(a,uint32(b)+6)=uint16(u)
h=c+2
if h!=32{c=h
continue
}
break
break
}
v=int32(*_u16(a,uint32(b)+6))
*_u16(a,uint32(b)+6)=uint16(v)
w=int32(*_u16(a,uint32(b)+6))
i=1
x=w-i
*_u16(a,uint32(b)+6)=uint16(x)
y=int32(*(*uint16)(unsafe.Add(a,_consts[307])))
z=int32(*_u16(a,uint32(b)+6))
A=int32(uint32(y)>>2)^int32(uint32(z)>>15)
*_u16(a,uint32(b)+6)=uint16(A)
B=int32(*_u16(a,uint32(b)+6))
return B-i
}
func Fn37156(m*base.Module,l0 int32)int32{a:=m.M
var h,G,H,I,t,c,u,b,J,v,d,K,w,L,i,j int32
var k,l,x,N,y,e,n,o,p,q,z,O,A,f,B,P int32
var Q,R,C,D,r,E,F,g,s int32
h=0
if l0==h{goto g
}
G= *_i32(a,uint32(l0)+68)
H= *_i32(a,uint32(G)+24)
I= *_i32(a,uint32(l0)+216)
if H==I{s=h
goto c
}
t= *_i32(a,uint32(l0))
if t==0{s=h
goto c
}
c=t
h:u= *_i32(a,uint32(c)+92)
if u!=0{goto i
}
j:if c!=0{goto k
}
d:g=0
e:if g!=0{c=g
goto h
}
s=0
c:return s
g:return-1
i:b=u
l:J= *_i32(a,uint32(l0)+68)
v= *_i32(a,uint32(J)+12)
if v!=0{goto m
}
n:P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(b)+12)
Fn37157(m,l0,P,Q)
a=m.M
R=m.ExcPending
if R!=0{goto o
}
p:C= *_i32(a,uint32(b))
if C!=0{b=C
goto l
}
goto j
m:d=v
q:K= *_i32(a,uint32(d)+8)
w=0
L= *_i32(a,uint32(b)+12)
if base.B2i32(K==w)==base.B2i32(L!=w){goto f
}
i= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(d)+4)
if i==j{goto r
}
if i==0{goto s
}
if j==0{goto t
}
k=i
l=j
u:x=int32(*_u8(a,uint32(k)))
N=int32(*_u8(a,uint32(l)))
if x!=N{goto v
}
y=1
if x!=0{k=k+y
l=l+y
goto u
}
e=1
a:if e==0{goto f
}
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(d)+8)
if n==o{goto w
}
if n==0{goto x
}
if o==0{goto y
}
p=n
q=o
z:z=int32(*_u8(a,uint32(p)))
O=int32(*_u8(a,uint32(q)))
if z!=O{goto A
}
A=1
if z!=0{p=p+A
q=q+A
goto z
}
f=1
b:if f!=0{goto p
}
f:B= *_i32(a,uint32(d))
if B!=0{d=B
goto q
}
goto n
r:e=1
goto a
s:e=0
goto a
t:e=0
goto a
v:e=0
goto a
w:f=1
goto b
x:f=0
goto b
y:f=0
goto b
A:f=0
goto b
o:return 0
k:D= *_i32(a,uint32(c)+8)
if D!=0{g=D
goto e
}
r=c
B:E= *_i32(a,uint32(r)+4)
if E!=0{g=E
goto e
}
F= *_i32(a,uint32(r))
if F!=0{r=F
goto B
}
goto d
goto d
}
func Fn37388(m*base.Module,l0 int64,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,g,o,b,h,p,i,j,k,q,l,r,s,t int32
var u,v,w,f int32
var n,x int64
c=m.G0
d=c+ -64
m.G0=d
*_i64(a,uint32(d)+56)=l0
e=c+ -56
n= *_i64(a,uint32(c+-8))
if 18310926899920143615<=uint64(n-67908586878892801){goto b
}
c: *(*int32)(unsafe.Add(a,_consts[42]))=61
b=0
d:if b==0{goto e
}
i= *_i32(a,uint32(b)+20)
if i<=79{goto f
}
k=i
g:q= *_i32(a,uint32(b)+4)
l=5
r= *_i32(a,uint32(b)+8)
s= *_i32(a,uint32(b))
t=q<<(uint(l)%32)+r<<11+int32(uint32(s)>>1)
*_u16(a,uint32(l1))=uint16(t)
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+16)
w=u+(k<<9+v<<(uint(l)%32))+24608
*_u16(a,uint32(l1)+2)=uint16(w)
f=0
a:m.G0=d- -64
return f
b:g=0
Fn37816(m,c+-24,c+-20,g,c+-16)
a=m.M
x=int64(*_i32(a,uint32(e)+36))
o=Fn37813(m,n+x,e)
a=m.M
if g<=o{b=e
goto d
}
goto c
e: *_i32(a,uint32(l1))=2162688
h= -1
if l2==0{f=h
goto a
}
p= *(*int32)(unsafe.Add(a,_consts[42]))
if l2!=0{goto h
}
i:f=h
goto a
h: *_i32(a,uint32(l2)+4)=p
*_i32(a,uint32(l2))=18
goto i
f:j=80
*_i32(a,uint32(b)+20)=j
k=j
goto g
}
func Fn37480(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,b,d,h,i,r,s,j,e,k int32
var f,l,n,o,g,p,t int64
q=m.G0
c=q-16
m.G0=c
b=Fn38022(m,64)
a=m.M
if b==0{goto a
}
d=0
*_i32(a,uint32(b)+8)=d
f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+32)=f
*_u8(a,uint32(b)+40)=uint8(d)
*_i64(a,uint32(b)+44)=4294967296
h=b+12
*_i32(a,uint32(h)+8)=d
*_i64(a,uint32(h))=f
l=0
*_i64(a,uint32(b)+56)=l
i=0
*_u16(a,uint32(b)+52)=uint16(i)
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
n=m.T0[l0].(func(*base.Module,int32,int32,int64,int32)int64)(m,l1,i,l,14)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if n<0{goto c
}
o=n
d: *_i64(a,uint32(b)+24)=o
*_i32(a,uint32(c))= -1
s=m.G0
j=s-16
*_i32(a,uint32(j)+12)=c
e=c
g=int64(1)<<(uint(base.I64_extend_i32_u(int32(14)))%64)
e:k=e+4
*_i32(a,uint32(j)+12)=k
p=int64(*_i32(a,uint32(e)))
if 0<=p{e=k
g=g|int64(1)<<(uint(p)%64)
goto e
}
t= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=g|t
f:m.G0=c+16
return b
a:if l2!=0{goto g
}
h:goto f
g: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=14
goto h
b:return 0
c:o=63
goto d
}
func Fn37998(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var k,l,g,b,h,a,d,n,o,i,p,q,r,e,c,s int32
var j,t int32
if l2==0{goto b
}
k=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if k!=0{goto c
}
r=l1
d:e=r
c=0
a:if uint32(c-65)<26{goto e
}
s=c
f:j=int32(*(*uint8)(unsafe.Add(f,uint32(e))))
if uint32(j-65)<26{goto g
}
t=j
h:return s-t
b:return 0
c:l=1
g=l0+l
b=l1
h=l2-l
a=k
i:d=int32(*(*uint8)(unsafe.Add(f,uint32(b))))
if d==0{e=b
c=a
goto a
}
if h==0{e=b
c=a
goto a
}
if a!=d{goto j
}
k:i=1
p=b+i
q=int32(*(*uint8)(unsafe.Add(f,uint32(g))))
if q!=0{g=g+i
b=p
h=h-i
a=q
goto i
}
r=p
goto d
j:if uint32(a-65)<26{goto l
}
n=a
m:if uint32(d-65)<26{goto n
}
o=d
o:if n!=o{e=b
c=a
goto a
}
goto k
l:n=a|32
goto m
n:o=d|32
goto o
e:s=c|32
goto f
g:t=j|32
goto h
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
