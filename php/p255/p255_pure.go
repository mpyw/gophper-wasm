//go:build !arm64 && !amd64

package p255
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p254"
"math"
"unsafe"
)
func Fn149(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,b,h,i,j,k,l,c,d,e int32
f= *_i32(a,uint32(l1)+16)
switch f-1{case 0:goto c
default:case 3:goto d
case 5:goto e
}
a:k=Fn13568(m,l0,l1,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
e=k
g:return e
b:c=0
if l3==c{e=c
goto g
}
d=0
*_i32(a,uint32(l3)+8)=d
*_i64(a,uint32(l3))=0
return d
d:j= *_i32(a,uint32(l1)+20)
if j==1937334628{goto b
}
goto a
e:h= *_i32(a,uint32(l1)+20)
i=int32(*_u16(a,uint32(l1+24)))
if h^1702260329|(i^29810)!=0{goto a
}
goto b
c:g=int32(*_u8(a,uint32(l1)+20))
b=g-100
if 21<uint32(b){goto a
}
if int32(1)<<(uint(b)%32)&2130485!=0{goto b
}
goto a
f:return 0
}
func Fn329(m*base.Module,l0 int64,l1 int64,l2 int64)int64{n:=m.M
var b,c,a,k,d,g,h,e,i int64
var j,f,l int32
b=base.I64_rem_s(l0,int64(100))
c=base.I64_rem_s(l0,int64(400))
if l0&3==0{goto b
}
c:f=9854432
a:a=7
k=int64(*(*int32)(unsafe.Add(n,uint32(f)+4)))
d=63
g=b>>(uint(d)%64)&100+b
l=base.I32_div_u_s(base.I32_wrap_i64(c>>(uint(d)%64)&400+c)&65535,int32(100))
h=base.I64_rem_s(k+(g+int64(uint64(g)>>2)-base.I64_extend_i32_u(l<<1))+a,a)
e=h>>(uint(d)%64)&a+h
if 4<e{goto d
}
i=e
e:return l1*a+l2-i-7
b:j=9854368
if b!=0{f=j
goto a
}
if c==0{f=j
goto a
}
goto c
d:i=e-a
goto e
}
func Fn413(m*base.Module)int32{a:=m.M
var f,c,b,g,h,d,i,e,j,k,l,n int32
f=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if f==0{goto c
}
d:c=0
*(*int32)(unsafe.Add(a,_consts[5]))=c
*(*int32)(unsafe.Add(a,_consts[6]))=c
*(*int32)(unsafe.Add(a,_consts[7]))=0
b= *(*int32)(unsafe.Add(a,_consts[8]))
if b!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[9]))=0
e= *(*int32)(unsafe.Add(a,_consts[10]))
if e!=0{goto g
}
h:Fn15148(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
c: *(*int32)(unsafe.Add(a,_consts[1]))=0
*(*int32)(unsafe.Add(a,_consts[2]))=10313
*(*int32)(unsafe.Add(a,_consts[3]))=0
*(*int32)(unsafe.Add(a,_consts[4]))=0
goto d
e:g=int32(*_u8(a,uint32(b)+4))
if g&64!=0{goto b
}
h= *_i32(a,uint32(b))
d=h-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[8]))=0
goto f
a:return 0
g:Fn13518(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11415(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[10]))=0
goto h
}
func Fn557(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,e,k,l,c,n,f,o,p,q int32
var d int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,9223099,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
e= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(e)+16)
if k==0{goto c
}
c=Fn593(m,e+20)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto d
}
p= *_i32(a,uint32(c)+8)
Fn595(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=base.I64_extend_i32_s(p)
e:if d== -1{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
b:m.G0=b+16
return
a:return
c:Fn11516(m,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:f=0
Fn10898(m,f,2,8776033,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= -1
goto e
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,l,n,o,p,q,r,d,s int32
var e int32
_,_=g,p
f=m.G0
b=f-16
m.G0=b
c=1
g=28001228
h= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=h+c
*_i32(a,uint32(b)+12)=l1
i=Fn9432(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=i
k=Fn9440(m,l0,b+12,l1+l2,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+8)
Fn9433(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28001228
q= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=q-1
if k==0{goto b
}
e=c
c:m.G0=b+16
return e
a:return 0
b: *_i32(a,uint32(b)+4)=l2
r= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=r-l1
d=0
Fn10898(m,d,8,8581494,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
e=d
goto c
}
func Fn1126(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,o,h,i,p int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
i=0
Fn1125(m,l0+48,l1,662,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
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
g:o=int32(*_u8(a,uint32(c)))
if uint32((o|32-97)&255)<26{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1128(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,d,j,b,k,l,e,f,g,c,n,h,o int32
i= *_i32(a,uint32(l0)+28)
if i!=1{goto c
}
l=int32(*_u8(a,uint32(l0)+56))
if l==6{goto d
}
Fn1125(m,l0+48,l1,664,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
c:d=1
Fn11502(m,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
return
f:c=g
g:n=int32(*_u8(a,uint32(c)))
if uint32((n-48)&255)<10{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1129(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,o,h,i,p int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
i=0
Fn1125(m,l0+48,l1,665,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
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
g:o=int32(*_u8(a,uint32(c)))
if uint32((o-97)&255)<26{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1130(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,o,h,i,p int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
i=1
Fn1125(m,l0+48,l1,666,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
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
g:o=int32(*_u8(a,uint32(c)))
if uint32((o-33)&255)<94{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1131(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,o,h,i,p int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
i=1
Fn1125(m,l0+48,l1,667,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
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
g:o=int32(*_u8(a,uint32(c)))
if uint32((o-32)&255)<95{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1133(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,l,b,n,o,e,f,g,c,h,i,j,p int32
k= *_i32(a,uint32(l0)+28)
if k!=1{goto b
}
o=int32(*_u8(a,uint32(l0)+56))
if o==6{goto c
}
j=0
Fn1125(m,l0+48,l1,669,j,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:d=1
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
d: *_i32(a,uint32(l1)+8)=2
return
e: *_i32(a,uint32(l1)+8)=2
return
c:e= *_i32(a,uint32(l0)+48)
f= *_i32(a,uint32(e)+16)
if f==0{goto e
}
g=e+20
c=g
f:h=int32(*_u8(a,uint32(c)))
if base.B2i32(5<=uint32(h-9))&base.B2i32(h!=32)!=0{goto d
}
i=c+1
if uint32(i)<uint32(g+f){c=i
goto f
}
*_i32(a,uint32(l1)+8)=3
return
}
func Fn1134(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,b,l,n,e,f,g,c,o,h,i,p int32
j= *_i32(a,uint32(l0)+28)
if j!=1{goto c
}
n=int32(*_u8(a,uint32(l0)+56))
if n==6{goto d
}
i=0
Fn1125(m,l0+48,l1,670,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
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
g:o=int32(*_u8(a,uint32(c)))
if uint32((o-65)&255)<26{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:g=e+20
goto f
b: *_i32(a,uint32(l1)+8)=3
return
h:h=c+1
if uint32(h)<uint32(g+f){c=h
goto g
}
goto b
goto b
}
func Fn1224(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,l,n,o,b,p,f,g,h,q,e,i,r,c int32
var s int32
var t int64
j=m.G0
d=j-16
m.G0=d
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[12]))
o= *_i32(a,uint32(l0)+16)
b=Fn11640(m,n,o,8939413,4,1,d)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto a
}
if f&255==10{goto d
}
e=b
e:i= *_i32(a,uint32(e))
r= *_i32(a,uint32(i))
*_i32(a,uint32(i))=r+1
c=e
a:t= *_i64(a,uint32(c))
s= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=s
*_i64(a,uint32(l1))=t
f:m.G0=d+16
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto f
}
c:return
d:g= *_i32(a,uint32(b))
h=g+8
q=int32(*_u8(a,uint32(g)+17))
if q==0{c=h
goto a
}
e=h
goto e
}
func Fn1225(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,l,n,o,b,p,f,g,h,q,e,i,r,c int32
var s int32
var t int64
j=m.G0
d=j-16
m.G0=d
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[12]))
o= *_i32(a,uint32(l0)+16)
b=Fn11640(m,n,o,8931317,4,1,d)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto a
}
if f&255==10{goto d
}
e=b
e:i= *_i32(a,uint32(e))
r= *_i32(a,uint32(i))
*_i32(a,uint32(i))=r+1
c=e
a:t= *_i64(a,uint32(c))
s= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=s
*_i64(a,uint32(l1))=t
f:m.G0=d+16
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto f
}
c:return
d:g= *_i32(a,uint32(b))
h=g+8
q=int32(*_u8(a,uint32(g)+17))
if q==0{c=h
goto a
}
e=h
goto e
}
func Fn1226(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,k,l,n,o,b,p,f,g,h,q,e,i,r,c int32
var s int32
var t int64
j=m.G0
d=j-16
m.G0=d
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[12]))
o= *_i32(a,uint32(l0)+16)
b=Fn11640(m,n,o,8933533,8,1,d)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto a
}
if f&255==10{goto d
}
e=b
e:i= *_i32(a,uint32(e))
r= *_i32(a,uint32(i))
*_i32(a,uint32(i))=r+1
c=e
a:t= *_i64(a,uint32(c))
s= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=s
*_i64(a,uint32(l1))=t
f:m.G0=d+16
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto f
}
c:return
d:g= *_i32(a,uint32(b))
h=g+8
q=int32(*_u8(a,uint32(g)+17))
if q==0{c=h
goto a
}
e=h
goto e
}
func Fn1248(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,f,k,g,l,n,h,o,p,q,r,s,b,d,i int32
var c int64
e= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+40)
f= *_i32(a,uint32(l0)+8)
k=base.B2i32(f==1)
if f==1{goto b
}
g=0
l=Fn11214(m,e,10,g,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
h=0
Fn10898(m,h,2,8782241,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
c: *_i32(a,uint32(l0))=d
if d!=0{goto d
}
i= -1
e:return i
b:if j&32!=0{goto f
}
r=Fn11439(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
g:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=e
d=b
goto c
a:return 0
f:p=Fn11413(m,48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto g
d:i=0
goto e
}
func Fn1359(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,e,k,l,n,o,p,f,q,r int32
var s int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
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
p= *_i32(a,uint32(b)+24)
f=Fn15389(m,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto d
}
Fn1735(m,f,l1,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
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
d:Fn1428(m,11,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn1451(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,c,d,e,l,n,o,f,p,q,g,r int32
var s,t,u int32
_=t
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
j=Fn11538(m,i,8635180,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto c
}
f= *_i32(a,uint32(e))
p= *_i32(a,uint32(b)+24)
q= *_i32(a,uint32(b)+28)
g=Fn1446(m,d,f,p,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{goto b
}
s= *_i32(a,uint32(c-12))
t=Fn1450(m,f,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+32
return
a:return
c:l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9202913,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn1490(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,c,i,j,y,z,e,k,A,B,f,l int32
var C,D,n,o,p,E,d,g,h,F,G,H,I,q,r,s int32
var t,J,K,L,N,O int32
u=m.G0
b=u-48
m.G0=b
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
w=Fn11538(m,v,9208792,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
c= *_i32(a,uint32(b)+44)
i= *_i32(a,uint32(c)+16)
if i==11{goto f
}
e=i
g:if e==10{goto h
}
f=e
i:if f==9{goto j
}
n=f
k:o= -1
if n!=8{g=o
goto d
}
p=8
E=Fn13678(m,c+20,p,9006521,p)
a=m.M
if E!=0{g=o
goto d
}
d=4
c: *_i32(a,uint32(b+36))=d
g=0
d:if g!=0{goto l
}
L= *_i32(a,uint32(b)+36)
N= *_i32(a,uint32(b)+40)
Fn1491(m,l0,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+48
return
a:return
f:j=11
y=Fn13678(m,c+20,j,8747646,j)
a=m.M
if y==0{d=1
goto c
}
z= *_i32(a,uint32(c)+16)
e=z
goto g
h:k=10
A=Fn13678(m,c+20,k,8747635,k)
a=m.M
if A==0{d=2
goto c
}
B= *_i32(a,uint32(c)+16)
f=B
goto i
j:l=9
C=Fn13678(m,c+20,l,9006939,l)
a=m.M
if C==0{d=3
goto c
}
D= *_i32(a,uint32(c)+16)
n=D
goto k
l:h= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(h-16))
if F==0{goto m
}
q=12
r= *_i32(a,uint32(h-q))
if r!=0{goto n
}
e:t=10401464
o:J=int32(*_u8(a,uint32(t)+9))
Fn1428(m,q,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
m:G= *_i32(a,uint32(h)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b))=H
Fn13876(m,0,9202913,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
n:s= *_i32(a,uint32(r)+4)
if s!=0{t=s
goto o
}
goto e
goto e
}
func Fn1521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,h,i,d,j,k,l,b,n,e,o,p,q,r int32
var s,t,u,v int32
c= *_i32(a,uint32(l0-16))
f= *_i32(a,uint32(c))
if f!=0{goto c
}
u=Fn13542(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:g=28090392
h= *(*int32)(unsafe.Add(a,_consts[13]))
*(*int32)(unsafe.Add(a,_consts[14]))=h
i= *_i32(a,uint32(c))
d= *(*int32)(unsafe.Add(a,_consts[14]))
j= *(*int32)(unsafe.Add(a,_consts[15]))
if d==j{goto d
}
b=d
e: *_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=i+16
n= *(*int32)(unsafe.Add(a,_consts[14]))
*(*int32)(unsafe.Add(a,_consts[14]))=n+16
e= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=e
o= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(l2))=(o-e)>>4
p= *_i32(a,uint32(l0)+24)
if p!=0{goto b
}
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q)+24)
if r!=0{goto b
}
return 0
d:Fn13218(m,g)
a=m.M
k=m.ExcPending
if k==0{l= *(*int32)(unsafe.Add(a,_consts[14]))
b=l
goto e
}
a:return 0
b:s=Fn13540(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return s
}
func Fn1544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,z,R,c,S,A,j,T,B,d,p,k,e,q,C,U int32
var V,D,W,f,E,r,F,s,t,G,X,H,l,I,b,Y int32
var u,n,g,v,J,Z,aa,K,ab,h,L,w,N,x,y,O int32
var ac,P,o,ad,Q,ae int32
i=0
if l0==i{c=i
goto g
}
z= *_i32(a,uint32(l0))
if z==0{c=i
goto g
}
R= *_i32(a,uint32(z))
c=R
g:if c==0{goto j
}
if c==0{goto h
}
A= *_i32(a,uint32(c)+12)
if A==0{goto h
}
j=A
k:T= *_i32(a,uint32(j)+4)
if T==1{goto l
}
B= *_i32(a,uint32(j)+24)
if B!=0{j=B
goto k
}
h:d=0
m:if d==0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[16]))
k=0
e= *_i32(a,uint32(d)+36)
if e==k{f=k
goto b
}
q= *_i32(a,uint32(e)+16)
if p==q{goto n
}
if q&1!=0{goto o
}
C=q
p:if C!=0{f=k
goto b
}
U= *_i32(a,uint32(e)+8)
V=Fn15581(m,U,p)
a=m.M
if V==0{f=k
goto b
}
D=1
W= *_i32(a,uint32(e)+16)
if W!=0{f=D
goto b
}
*_i32(a,uint32(e)+16)=p
f=D
b:E=f
q:if E==0{goto a
}
r= *_i32(a,uint32(d)+8)
F=8792282
if r==F{goto r
}
if r==0{goto s
}
s=r
t=F
t:G=int32(*_u8(a,uint32(s)))
X=int32(*_u8(a,uint32(t)))
if G!=X{goto u
}
H=1
if G!=0{s=s+H
t=t+H
goto t
}
l=1
d:if l==0{goto a
}
I= *_i32(a,uint32(d)+12)
if I==0{goto a
}
b=I
v:Y= *_i32(a,uint32(b)+4)
if Y!=1{goto e
}
u= *(*int32)(unsafe.Add(a,_consts[16]))
n=0
g= *_i32(a,uint32(b)+36)
if g==n{h=n
goto c
}
v= *_i32(a,uint32(g)+16)
if u==v{goto w
}
if v&1!=0{goto x
}
J=v
y:if J!=0{h=n
goto c
}
Z= *_i32(a,uint32(g)+8)
aa=Fn15581(m,Z,u)
a=m.M
if aa==0{h=n
goto c
}
K=1
ab= *_i32(a,uint32(g)+16)
if ab!=0{h=K
goto c
}
*_i32(a,uint32(g)+16)=u
h=K
c:L=h
z:if L==0{goto e
}
w= *_i32(a,uint32(b)+8)
N=9090332
if w==N{goto A
}
if w==0{goto B
}
x=w
y=N
C:O=int32(*_u8(a,uint32(x)))
ac=int32(*_u8(a,uint32(y)))
if O!=ac{goto D
}
P=1
if O!=0{x=x+P
y=y+P
goto C
}
o=1
f:if o==0{goto e
}
Fn1768(m,b,l1,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto i
}
return 0
j:Fn1428(m,11,1)
a=m.M
S=m.ExcPending
if S==0{return-1
}
i:return 0
a:Fn1768(m,i,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto i
}
return 0
l:d=j
goto m
n:E=1
goto q
o:C=0
goto p
r:l=1
goto d
s:l=0
goto d
u:l=0
goto d
e:Q= *_i32(a,uint32(b)+24)
if Q!=0{b=Q
goto v
}
goto a
w:L=1
goto z
x:J=0
goto y
A:o=1
goto f
B:o=0
goto f
D:o=0
goto f
}
func Fn1667(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,e,p,f,q,c,r,g,s,t,h,i,j,k int32
var u,v,w,x int32
var l,y,n int64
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
w= *_i32(a,uint32(v-16))
Fn1673(m,w,n,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
e:y= *_i64(a,uint32(b)+8)
n=y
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
func Fn1764(m*base.Module,l0 int32)int32{a:=m.M
var ai,aj,e,ak,al,h,am,an,ao,x,ap,d,q,aq,y,r int32
var z,i,j,A,ar,as,B,s,C,t,k,at,D,E,au,F int32
var l,u,av,G,aw,ax,H,n,I,ay,f,g,J,az,v,K int32
var L,aA,N,aB,O,P,Q,o,R,p,S,T,U,V,W,X int32
var b,c,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,aC,aD,w,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int64
_,_=ap,aC
ai= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(l0)+16)
e=Fn11462(m,(ai-int32(uint32(aj^-1)>>30)&1)<<4- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
ag=0
*_i64(a,uint32(e)+8)=ag
*_i64(a,uint32(e))=ag
al= *(*int32)(unsafe.Add(a,_consts[17]))
h=l0
g:am=int32(*_u8(a,uint32(h)))
if am==1{goto h
}
i:x= *_i32(a,uint32(h)+8)
if x!=0{h=x
goto g
}
j:ap=27972496
d= *_i32(a,uint32(h)+4)
ah= *_i64(a,uint32(d)+8)
if ah==0{goto k
}
w=ah
l:q= *(*int32)(unsafe.Add(a,_consts[18]))
aq= *(*int32)(unsafe.Add(a,_consts[19]))
y= *_i32(a,uint32(q+(aq|base.I32_wrap_i64(w))<<2))
if y== -1{goto m
}
r=y+q
z= *_i32(a,uint32(r)+24)
if z==d{t=r
goto d
}
i=r
j=z
n:aE= *_i64(a,uint32(i)+16)
if aE!=w{goto a
}
if j==0{goto a
}
A= *_i32(a,uint32(j)+16)
ar= *_i32(a,uint32(d)+16)
if A!=ar{goto a
}
as=Fn37983(m,j+20,d+20,A)
a=m.M
if as==0{t=i
goto d
}
a:B= *_i32(a,uint32(i)+12)
if B== -1{goto o
}
s=B+q
C= *_i32(a,uint32(s)+24)
if C!=d{i=s
j=C
goto n
}
t=s
d:k=t
e:if k!=0{goto p
}
D=0
q: *_i32(a,uint32(e)+8)=D
E=e+16
Fn13598(m,E,l0)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
F=0
*_i32(a,uint32(E)+24)=F
l= *_i32(a,uint32(l0)+24)
if l==F{goto b
}
u=e+48
av=int32(*_u8(a,uint32(l0)+19))
if av&2==0{goto f
}
G= *_i32(a,uint32(l0)+216)
if G==0{goto f
}
aw= *(*int32)(unsafe.Add(a,_consts[20]))
ax= *_i32(a,uint32(aw+G))
H=ax
r:n= *_i32(a,uint32(H))
I=n+l<<4
ay=int32(*_u8(a,uint32(l0)))
if ay!=1{goto s
}
Q=l&3
if Q!=0{goto t
}
W=u
X=n
u:if uint32((l-1)&268435455)<3{goto b
}
b=W
c=X
v:aH= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aH
aI= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aI
Y=24
aJ= *_i64(a,uint32(c+Y))
*_i64(a,uint32(b+Y))=aJ
Z=16
aK= *_i64(a,uint32(c+Z))
*_i64(a,uint32(b+Z))=aK
aa=40
aL= *_i64(a,uint32(c+aa))
*_i64(a,uint32(b+aa))=aL
ab=32
aM= *_i64(a,uint32(c+ab))
*_i64(a,uint32(b+ab))=aM
ac=48
aN= *_i64(a,uint32(c+ac))
*_i64(a,uint32(b+ac))=aN
ad=56
aO= *_i64(a,uint32(c+ad))
*_i64(a,uint32(b+ad))=aO
ae= -64
af=c-ae
if af!=I{b=b-ae
c=af
goto v
}
b:return e
c:return 0
h:an= *_i32(a,uint32(h)+364)
ao= *_i32(a,uint32(an)+84)
if ao==al{goto j
}
goto i
k:aC=Fn13772(m,d)
a=m.M
aD= *_i64(a,uint32(d)+8)
w=aD
goto l
m:k=0
goto e
o:k=0
goto e
p:at= *_i32(a,uint32(k))
D=at
goto q
f:H=l0+32
goto r
s:f=u
g=n
w:J=4
az= *_i32(a,uint32(g+J))
v= *_i32(a,uint32(g))
K=8
L= *_i32(a,uint32(g+K))
*_i32(a,uint32(f+K))=L
*_i32(a,uint32(f+J))=az
*_i32(a,uint32(f))=v
if L&65280!=0{goto x
}
y:N=12
aB= *_i32(a,uint32(g+N))
*_i32(a,uint32(f+N))=aB
O=16
P=g+O
if P!=I{f=f+O
g=P
goto w
}
goto b
x:aA= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aA+1
goto y
t:o=u
R=Q
p=n
z:aF= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=aF
aG= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aG
S=16
T=o+S
U=p+S
V=R-1
if V!=0{o=T
R=V
p=U
goto z
}
W=T
X=U
goto u
}
func Fn1832(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,e,x,c,J,y,K,i,h,L,N,j,k,O,z,P int32
var l,n,Q,A,o,R,S,B,b,f,T,C,U,p,q,V int32
var D,W,r,s,X,E,d,F,Y,Z,t,u,aa,G,v,w int32
var ab,H,g,ac,ad int32
var ae,af int64
I=m.G0
e=I-16
m.G0=e
x= *_i32(a,uint32(l0)+48)
c=x-80
Fn1813(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto h
}
y= *_i32(a,uint32(x-20))
K= *_i32(a,uint32(l0)+84)
if base.B2i32(y==K)&base.B2i32(y!= -1)!=0{goto d
}
*_i64(a,uint32(l0)+72)=0
i=e+12
h= *_i32(a,uint32(c)+20)
L=int32(*_u8(a,uint32(c)+8))
if L&4!=0{goto i
}
if h!=0{goto j
}
*_i32(a,uint32(i))=0
e:R= *_i32(a,uint32(e)+12)
S= *_i32(a,uint32(l0)+80)
if R==S{goto d
}
k:ae= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=ae+1
B=e+12
b= *_i32(a,uint32(c)+20)
f= *_i32(a,uint32(B))
T= *_i32(a,uint32(c)+8)
C=T&4
if C!=0{goto l
}
if uint32(b)<=uint32(f){goto a
}
W= *_i32(a,uint32(c)+16)
r=f
s=W+f<<5+8
m:X=int32(*_u8(a,uint32(s)))
if X!=0{d=r
goto f
}
E=r+1
if b!=E{r=E
s=s+32
goto m
}
a:ac= *_i32(a,uint32(e)+12)
ad= *_i32(a,uint32(l0)+80)
if ac!=ad{goto k
}
d:af= *_i64(a,uint32(l0)+72)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=af
m.G0=e+16
return
h:return
c: *_i32(a,uint32(i))=o
goto e
g:o=h
goto c
j:P= *_i32(a,uint32(c)+16)
l=0
n=P+8
n:Q=int32(*_u8(a,uint32(n)))
if Q!=0{o=l
goto c
}
A=l+1
if h!=A{l=A
n=n+32
goto n
}
goto g
o:N= *_i32(a,uint32(c)+16)
j=0
k=N+8
p:O=int32(*_u8(a,uint32(k)))
if O!=0{o=j
goto c
}
z=j+1
if h!=z{j=z
k=k+16
goto p
}
goto g
i:if h!=0{goto o
}
*_i32(a,uint32(i))=0
goto e
f:if uint32(b)<=uint32(d){goto a
}
F=b-1
if C!=0{goto q
}
if d==F{g=b
goto b
}
Z= *_i32(a,uint32(c)+16)
v=Z+d<<5+40
w=d+1
r:ab=int32(*_u8(a,uint32(v)))
if ab==0{goto s
}
g=w
b: *_i32(a,uint32(B))=g
goto a
l:if uint32(b)<=uint32(f){goto a
}
U= *_i32(a,uint32(c)+16)
p=f
q=U+f<<4+8
t:V=int32(*_u8(a,uint32(q)))
if V!=0{d=p
goto f
}
D=p+1
if b!=D{p=D
q=q+16
goto t
}
goto a
u:t=Y+d<<4+24
u=d+1
v:aa=int32(*_u8(a,uint32(t)))
if aa==0{goto w
}
g=u
goto b
q:if d==F{g=b
goto b
}
Y= *_i32(a,uint32(c)+16)
goto u
w:G=u+1
if G!=b{t=t+16
u=G
goto v
}
g=b
goto b
s:H=w+1
if H!=b{v=v+32
w=H
goto r
}
g=b
goto b
}
func Fn1845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var h,a,c,i,d,j,k,e,l,n,f,o,g,p int32
h=m.G0
a=h-32
m.G0=a
c=Fn11440(m)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
d=0
Fn13253(m,c,8,d,d)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn1846(m,a+28,8792038,0,8994066,36)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
e=1
*(*int32)(unsafe.Add(b,uint32(a)+24))=e
*(*int32)(unsafe.Add(b,uint32(a)+20))=l5
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1
l=Fn1847(m,a+12,a+28,l2,0,a+24,l3-e,l4)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+28))
o= *(*int32)(unsafe.Add(b,uint32(f)))
g=o-1
*(*int32)(unsafe.Add(b,uint32(f)))=g
if g==0{goto c
}
b:m.G0=a+32
return l
a:return 0
c:Fn1848(m,a+28)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn1857(m*base.Module,l0 int32){a:=m.M
var d,k,l,b,f,n,c,g,o,h,p,q,i,j,r,s int32
var e,t,u int32
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:b= *_i32(a,uint32(l0)+4)
if b!=0{goto e
}
f:e= *_i32(a,uint32(l0)+8)
if e!=0{goto g
}
b:return
c: *_i32(a,uint32(l0))=0
Fn13313(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11415(m,d)
a=m.M
l=m.ExcPending
if l==0{goto d
}
a:return
e: *_i32(a,uint32(l0)+4)=0
f= *_i32(a,uint32(b)+20)
if f!=0{goto h
}
i:Fn13313(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11459(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
h:n= *_i32(a,uint32(b)+16)
c=n
g=f<<5
j:o=int32(*_u8(a,uint32(c+8)))
if o!=0{goto k
}
l:i=32
j=g-i
if j!=0{c=c+i
g=j
goto j
}
goto i
k:h= *_i32(a,uint32(c))
Fn13313(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11415(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto l
g: *_i32(a,uint32(l0)+8)=0
Fn13313(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11459(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn2093(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,j,k,l,b,d,n,e,o int32
var p,q,f,r int64
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-8))
p= *_i64(a,uint32(c)+32)
if p==0{goto c
}
l= *_i32(a,uint32(c))
q= *_i64(a,uint32(c)+8)
f=1
r= *_i64(a,uint32(c)+24)
b=l+base.I32_wrap_i64((q-f)&(r-f))<<4
d:if b==0{goto a
}
d= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=d
if e&65280==0{goto a
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
a:return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
e:return
c:j= *(*int32)(unsafe.Add(a,_consts[21]))
Fn1920(m,j,8891695,0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
b=0
goto d
}
func Fn2118(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,b,i,j,k,l,n,o,p,q,r,c,s,t,u int32
var e,f,g int64
_=t
d=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
j=Fn11538(m,i,9511338,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-8))
Fn1973(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p-8))
r= *_i32(a,uint32(b)+12)
e=int64(*_i32(a,uint32(b)+8))
if e!=0{goto e
}
b:goto d
e:c=r
f=e
f:s= *_i32(a,uint32(q))
t=Fn1956(m,s,c,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=f-1
if g!=0{c=c+16
f=g
goto f
}
goto b
goto b
}
func Fn2178(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,c,n,d,o,e,p int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,8391991,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
l= *_i32(a,uint32(b)+12)
c=Fn1977(m,k,l,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if c==0{goto a
}
d= *_i32(a,uint32(c))
o= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=o
*_i32(a,uint32(l1))=d
if e&65280==0{goto a
}
p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+1
a:m.G0=b+16
return
b:return
}
func Fn2544(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,d,e,k,l,n,o,p int32
var f int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-32
m.G0=b
*_i64(a,uint32(b)+16)=0
c= *_i32(a,uint32(l0)+28)
j= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b))=b+28
d=2
if uint32(d)<=uint32(c){goto d
}
e=c
e:k=Fn11538(m,e,9510999,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
f= *_i64(a,uint32(b)+16)
if 13<=uint64(f){goto f
}
o= *_i32(a,uint32(base.I32_wrap_i64(f)<<2)+uint32(_consts[23]))
m.T0[o].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e=d
goto e
a:return
f:Fn11511(m,2,8539128,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn2778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,d,e,z,A,B,k,l,C,n,o,D,E,F,p,b int32
var G,H,I,J,q,r,K,s,t,L,N,O,u,c,P,h int32
var i,j,Q,v,w,R,S,g,x,f int32
y=m.G0
d=y-32
m.G0=d
e=1
z=Fn2785(m,l0,d+28,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z==0{goto f
}
H=Fn2785(m,l1,d+24,2,1)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if H==0{goto g
}
h= *_i32(a,uint32(d)+28)
i= *_i32(a,uint32(d)+24)
j= *_i32(a,uint32(h)+8)
Q= *_i32(a,uint32(i)+8)
if j!=Q{goto h
}
if j==1{goto i
}
S=Fn31599(m,h,i)
a=m.M
g=S
e:x=0
f=base.B2i32(x<g)-base.B2i32(g<x)
d:m.G0=d+32
return f
c:return 0
f:B= *(*int32)(unsafe.Add(a,_consts[24]))
if B!=0{f=e
goto d
}
k=int32(*_u8(a,uint32(l0)+8))
if k==10{goto j
}
n=l0
o=k
k:switch o&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:p=8793884
}
A:b=p
a: *_i32(a,uint32(d)+16)=b
Fn13878(m,8752148,d+16)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
f=e
goto d
y:p=8787396
goto A
m:b=8879606
goto a
l:b=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:b=8524527
goto a
x:b=9023364
goto a
w:b=9017202
goto a
q:b=8423666
goto a
v:b=8952703
goto a
u:b=8952984
goto a
s:b=8987399
goto a
p:b=8850815
goto a
o:b=8524692
goto a
n:b=8482294
goto a
r:D= *_i32(a,uint32(n))
E= *_i32(a,uint32(D)+16)
F= *_i32(a,uint32(E)+4)
b=F+20
goto a
j:l= *_i32(a,uint32(l0))
C=int32(*_u8(a,uint32(l)+16))
n=l+8
o=C
goto k
g:J= *(*int32)(unsafe.Add(a,_consts[24]))
if J!=0{f=e
goto d
}
q=int32(*_u8(a,uint32(l1)+8))
if q==10{goto B
}
s=l1
t=q
C:switch t&255-2{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8,9,13,15:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 14:goto P
case 16:goto Q
case 17:goto R
default:u=8793884
}
S:c=u
b: *_i32(a,uint32(d))=c
Fn13878(m,8752148,d)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
f=e
goto d
Q:u=8787396
goto S
E:c=8879606
goto b
D:c=8905609
goto b
L:base.Wasm_trap_unreachable()
for{}
R:c=8524527
goto b
P:c=9023364
goto b
O:c=9017202
goto b
I:c=8423666
goto b
N:c=8952703
goto b
M:c=8952984
goto b
K:c=8987399
goto b
H:c=8850815
goto b
G:c=8524692
goto b
F:c=8482294
goto b
J:L= *_i32(a,uint32(s))
N= *_i32(a,uint32(L)+16)
O= *_i32(a,uint32(N)+4)
c=O+20
goto b
B:r= *_i32(a,uint32(l1))
K=int32(*_u8(a,uint32(r)+16))
s=r+8
t=K
goto C
h:v=1
if j==v{goto T
}
w=v
U:g=w
goto e
T:w= -1
goto U
i:R=Fn31599(m,i,h)
a=m.M
g=R
goto e
}
func Fn3035(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
b=c-48
m.G0=b
d=Fn11941(m,9257369,10)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn11941(m,9247308,13)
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
*_i32(a,uint32(b)+32)=8466208
Fn9007(m,2,b+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(d))
*_i32(a,uint32(b)+16)=8727565
*_i32(a,uint32(b)+20)=j+20
Fn9007(m,2,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(f))
*_i32(a,uint32(b))=8740890
*_i32(a,uint32(b)+4)=l+20
Fn9007(m,2,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn9008(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11006(m,l0)
a=m.M
p=m.ExcPending
if p==0{m.G0=b+48
return
}
a:return
}
func Fn3160(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,k,d,l,n,o,b,p,e,q,f,g,r int32
var s,t,u,v int32
c=l0-8
h= *_i32(a,uint32(c))
if h!=0{goto b
}
f=0
*_i32(a,uint32(l1))=f
g=f
c: *_i32(a,uint32(l2))=g
r= *_i32(a,uint32(l0)+24)
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+24)
if t!=0{goto a
}
return 0
b:i=28090392
j= *(*int32)(unsafe.Add(a,_consts[13]))
*(*int32)(unsafe.Add(a,_consts[14]))=j
k= *_i32(a,uint32(c))
d= *(*int32)(unsafe.Add(a,_consts[14]))
l= *(*int32)(unsafe.Add(a,_consts[15]))
if d==l{goto d
}
b=d
e: *_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=k
p= *(*int32)(unsafe.Add(a,_consts[14]))
*(*int32)(unsafe.Add(a,_consts[14]))=p+16
e= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=e
q= *(*int32)(unsafe.Add(a,_consts[14]))
g=(q-e)>>4
goto c
d:Fn13218(m,i)
a=m.M
n=m.ExcPending
if n==0{o= *(*int32)(unsafe.Add(a,_consts[14]))
b=o
goto e
}
f:return 0
a:u=Fn13540(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
return u
}
func Fn3185(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,d,r,s,e,k,f,t,u,v,l,g,w,x,h,n int32
var y,z,i,j,o,b,A,B,C,D,E,F,G,H,p,c int32
var I int32
q=m.G0
d=q-16
m.G0=d
r= *_i32(a,uint32(l0)+28)
if r!=0{goto f
}
e= *_i32(a,uint32(l0)+16)
k=e-56
f= *_i32(a,uint32(k))
Fn3105(m,e-8)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if f==0{goto g
}
u= *_i32(a,uint32(f)+24)
v= *_i32(a,uint32(u)+12)
l=int32(*_i8(a,uint32(v)+69))
if l==2{goto h
}
o=l
i:b= *_i32(a,uint32(e-4))
if 0<b{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(o)
b:m.G0=d+16
return
f:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto b
}
c:return
g: *_i32(a,uint32(l1)+8)=1
goto b
h:g= *_i32(a,uint32(f)+24)
w=int32(*_u8(a,uint32(g)+28))
if w==1{j=0
goto d
}
x=int32(*_u8(a,uint32(g)+200))
if x==12{j=9
goto d
}
h=2
n= *_i32(a,uint32(g)+12)
y=int32(*_u8(a,uint32(n)+70))
if y!=h{i=h
goto e
}
z=int32(*_u8(a,uint32(n)+71))
if z!=2{i=h
goto e
}
i=1
e:j=i
d:o=j
goto i
j:if uint32(b)<=31{goto k
}
if uint32(b+128)<=8{goto l
}
if uint32(b-65536)<=34{goto m
}
if uint32(b-65792)<=32{goto n
}
if uint32(b-66048)<=13{goto o
}
if uint32(b-66304)<=21{goto p
}
if uint32(b-66560)<=8{goto q
}
if b&-2==66816{goto r
}
p=9160398
s:c=p
a: *_i32(a,uint32(d)+8)=c
*_i64(a,uint32(d))=base.I64_extend_i32_u(b)
Fn3176(m,k,b,8628445,d)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto b
k:A= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
c=A
goto a
l:B= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
c=B
goto a
m:C= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
c=C
goto a
n:D= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
c=D
goto a
o:E= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
c=E
goto a
p:F= *_i32(a,uint32(b<<2)+uint32(_consts[30]))
c=F
goto a
q:G= *_i32(a,uint32(b<<2)+uint32(_consts[31]))
c=G
goto a
r:H= *_i32(a,uint32(b<<2)+uint32(_consts[32]))
p=H
goto s
}
func Fn3186(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,d,q,r,e,f,s,t,u,k,g,v,w,h,l,x int32
var y,i,j,n,b,z,A,B,C,D,E,F,G,o,c,H int32
p=m.G0
d=p-16
m.G0=d
q= *_i32(a,uint32(l0)+28)
if q!=0{goto f
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-52))
Fn3105(m,e-8)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if f==0{goto g
}
t= *_i32(a,uint32(f)+24)
u= *_i32(a,uint32(t)+12)
k=int32(*_i8(a,uint32(u)+69))
if k==2{goto h
}
n=k
i:b= *_i32(a,uint32(e-4))
if 0<b{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n)
b:m.G0=d+16
return
f:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto b
}
c:return
g: *_i32(a,uint32(l1)+8)=1
goto b
h:g= *_i32(a,uint32(f)+24)
v=int32(*_u8(a,uint32(g)+28))
if v==1{j=0
goto d
}
w=int32(*_u8(a,uint32(g)+200))
if w==12{j=9
goto d
}
h=2
l= *_i32(a,uint32(g)+12)
x=int32(*_u8(a,uint32(l)+70))
if x!=h{i=h
goto e
}
y=int32(*_u8(a,uint32(l)+71))
if y!=2{i=h
goto e
}
i=1
e:j=i
d:n=j
goto i
j:if uint32(b)<=31{goto k
}
if uint32(b+128)<=8{goto l
}
if uint32(b-65536)<=34{goto m
}
if uint32(b-65792)<=32{goto n
}
if uint32(b-66048)<=13{goto o
}
if uint32(b-66304)<=21{goto p
}
if uint32(b-66560)<=8{goto q
}
if b&-2==66816{goto r
}
o=9160398
s:c=o
a: *_i32(a,uint32(d)+8)=c
*_i64(a,uint32(d))=base.I64_extend_i32_u(b)
Fn3176(m,e-56,b,8628445,d)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto b
k:z= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
c=z
goto a
l:A= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
c=A
goto a
m:B= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
c=B
goto a
n:C= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
c=C
goto a
o:D= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
c=D
goto a
p:E= *_i32(a,uint32(b<<2)+uint32(_consts[30]))
c=E
goto a
q:F= *_i32(a,uint32(b<<2)+uint32(_consts[31]))
c=F
goto a
r:G= *_i32(a,uint32(b<<2)+uint32(_consts[32]))
o=G
goto s
}
func Fn3277(m*base.Module,l0 int32)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w int32
_,_,_,_,_,_,_=a,c,i,k,n,t,v
a=Fn34397(m,l0+484)
b=m.ExcPending
if b!=0{goto a
}
c=Fn34397(m,l0+424)
d=m.ExcPending
if d!=0{goto a
}
Fn32724(m,l0+400)
e=m.ExcPending
if e!=0{goto a
}
Fn32724(m,l0+388)
f=m.ExcPending
if f!=0{goto a
}
Fn32607(m,l0+376)
g=m.ExcPending
if g!=0{goto a
}
Fn32717(m,l0+352)
h=m.ExcPending
if h!=0{goto a
}
i=Fn32298(m,l0+268)
j=m.ExcPending
if j!=0{goto a
}
k=Fn32298(m,l0+256)
l=m.ExcPending
if l!=0{goto a
}
n=Fn34397(m,l0+192)
o=m.ExcPending
if o!=0{goto a
}
Fn32724(m,l0+168)
p=m.ExcPending
if p!=0{goto a
}
Fn32724(m,l0+156)
q=m.ExcPending
if q!=0{goto a
}
Fn32607(m,l0+144)
r=m.ExcPending
if r!=0{goto a
}
Fn32717(m,l0+120)
s=m.ExcPending
if s!=0{goto a
}
t=Fn32298(m,l0+36)
u=m.ExcPending
if u!=0{goto a
}
v=Fn32298(m,l0+24)
w=m.ExcPending
if w==0{return l0
}
a:return 0
}
func Fn3424(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,e,n,o,f,p,q,r,s,g,d,b int32
var t,u,v,w,c,x int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+8))
if k!=8{goto b
}
l=int32(*_u8(a,uint32(l1)+8))
if l!=8{goto b
}
e= *_i32(a,uint32(l0))
n= *_i32(a,uint32(e)+20)
o= *_i32(a,uint32(n)+96)
f= *_i32(a,uint32(l1))
p= *_i32(a,uint32(f)+20)
q= *_i32(a,uint32(p)+96)
if o==q{goto d
}
b:r=Fn13586(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
c=r
a:x=m.G0
m.G0=x+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:g=32
d= *_i32(a,uint32(f-g))
b= *_i32(a,uint32(e-g))
if b==0{goto f
}
if d==0{goto g
}
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+12)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
w=m.ExcPending
if w==0{c=v^1
goto a
}
e:return 0
f:c=base.B2i32(d!=b)
goto a
g:c=1
goto a
}
func Fn3429(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,f,p,c,g,q,d,h,i,j,r,e,k,s int32
var b,t int32
var u int64
Fn3096(m,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
if n!=0{goto c
}
f= *_i32(a,uint32(l0)+16)
Fn3096(m,f-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto d
}
d=c+48
h= *_i32(a,uint32(c)+56)
if h&65280==0{b=d
goto b
}
if h&255==10{goto e
}
e=d
f:k= *_i32(a,uint32(e))
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+1
b=e
b:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
a:return
c:Fn11501(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:g=0
Fn13876(m,g,8641336,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:i= *_i32(a,uint32(d))
j=i+8
r=int32(*_u8(a,uint32(i)+17))
if r==0{b=j
goto b
}
e=j
goto f
}
func Fn3550(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,d,b,n,o,e,p,q,f,g,r,s,h,i,t int32
var j,k int32
if l2!=0{goto b
}
d= *_i32(a,uint32(l1))
b=Fn11445(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13459(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(l1))
p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
*_i32(a,uint32(b)+56)=776
q= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+48)=q
*_i32(a,uint32(b)+80)=d-16
*_i32(a,uint32(b)+64)=21355392
f=d-8
g= *_i32(a,uint32(f))
if g==0{goto c
}
r= *_i32(a,uint32(g)+88)
s=int32(*_i8(a,uint32(int32(uint32(r)>>28))+uint32(_consts[33])))
h=s
d: *_u8(a,uint32(b)+84)=uint8(base.B2i32(h==2))
i= *_i32(a,uint32(f))
if i==0{goto e
}
t= *_i32(a,uint32(i)+108)
j=t
f: *_i64(a,uint32(b)+120)=0
k=0
*_i32(a,uint32(b)+112)=k
*_i32(a,uint32(b)+104)=k
*_i64(a,uint32(b)+88)=base.I64_extend_i32_s(j)
return b
b:c=0
Fn13876(m,c,8989971,c)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
c:h= -1
goto d
e:j=0
goto f
}
func Fn3708(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,e,l,c,d,n,f,o int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
i=Fn11538(m,h,8805266,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
c:m.G0=b+16
return
a:return
b:k= *_i32(a,uint32(b)+8)
e=Fn35913(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
o=0
*_u8(a,uint32(c+f))=uint8(o)
goto c
d:base.MemoryCopy(m,f,e,c)
goto e
}
func Fn3868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,e,j,k,b,f,c,l,g int32
var h int64
i= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+20)
if uint32(i)<=uint32(d+52){goto a
}
b=d
b:f=b+52
*_i32(a,uint32(l0)+20)=f
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+96)=l4
c=0
*_i32(a,uint32(b)+92)=c
h=0
*_i64(a,uint32(b)+84)=h
l= *_i32(a,uint32(l1)+8)
*_i64(a,uint32(b)+72)=h
*_i32(a,uint32(b)+100)=c
*_i32(a,uint32(b)+80)=l1
*_i32(a,uint32(b)+68)=l3
*_i32(a,uint32(b)+64)=c
*_i32(a,uint32(b)+60)=2719
*_i32(a,uint32(b)+56)=l
*_i32(a,uint32(b)+52)=2720
g=f
c:return g
a:e=Fn3906(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(l0)+164)=e
if e!=0{g=0
goto c
}
k= *_i32(a,uint32(l0)+20)
b=k
goto b
d:return 0
}
func Fn4244(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,f,c,d,g,b,i,e,j,k,l int32
h=int32(*_u8(a,uint32(l1)))
if h==45{goto b
}
f= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+68)
if uint32(f)<uint32(c+1){goto c
}
e=c
d:j=45
*_u8(a,uint32(e))=uint8(j)
*_i32(a,uint32(l0)+68)=e+1
k= *_i32(a,uint32(l0)+44)
Fn3912(m,k,l1,18)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0))=3153
return l1
b: *_i32(a,uint32(l0))=3171
return l1+1
e: *_i32(a,uint32(l0)+124)=2
return l2
c:d= *_i32(a,uint32(l0)+64)
g=f-d+4097
b=Fn4328(m,d,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto e
}
*_i32(a,uint32(l0)+72)=b+g
e=b+(c-d)
goto d
a:return 0
}
func Fn4285(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,c,l,d,b,f,y,z,g,n,h,o,p,q,i int32
var j,k,r,s,t,e,A,u,B,C,D,E,v,F,G int32
w= *_i32(a,uint32(l1)+16)
x= *_i32(a,uint32(w)+96)
c= *_i32(a,uint32(l1)+4)
if c!=37{goto d
}
l=0
e:if 36<uint32(c){goto f
}
d=c*40+21376448
g:b= -696
h:f= *_i32(a,uint32(d)+20)
y= *_i32(a,uint32(b)+uint32(_consts[34]))
if f!=y{goto c
}
if 17<=uint32(f){goto i
}
g=d
j:n= *_i32(a,uint32(b)+uint32(_consts[35]))
h=int32(*_u8(a,uint32(g)))
o=int32(*_u8(a,uint32(n)))
p=base.B2i32(h==o)
if h==0{e=p
goto a
}
if h!=o{e=p
goto a
}
q=1
i=n+q
j=g+q
k:k=int32(*_u8(a,uint32(j)))
r=int32(*_u8(a,uint32(i)))
s=base.B2i32(k==r)
if k==0{e=s
goto a
}
t=1
if k==r{i=i+t
j=j+t
goto k
}
e=s
a:if e==0{goto c
}
A= *_i32(a,uint32(b)+uint32(_consts[36]))
u=Fn3919(m,x,A,f)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if u==0{goto l
}
C= *_i32(a,uint32(u)+28)
*_i32(a,uint32(l1)+56)=C
D=Fn4271(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return D
d:l=c
goto e
f:d=l
goto g
m:F=Fn4271(m,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
return F
c:v=b+12
if v!=0{b=v
goto h
}
goto m
i:z= *_i32(a,uint32(d))
g=z
goto j
b:return 0
l:return 1
}
func Fn4356(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
if c!=0{goto d
}
e:f= *_i32(a,uint32(l0)+12)
b=1
if uint32(f-b)<=uint32(b){goto f
}
g:i= *_i32(a,uint32(l0)+32)
if i!=0{goto h
}
i:l= *_i32(a,uint32(l0)+40)
if l!=0{goto j
}
k:p= *_i32(a,uint32(l0)+52)
if p!=0{goto l
}
m:s= *_i32(a,uint32(l0)+68)
if s!=0{goto n
}
c:v= *_i32(a,uint32(l0)+76)
if v==0{goto b
}
w= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+76,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:return
d:d= *_i32(a,uint32(l0)+84)
Fn3790(m,l0,d)
a=m.M
e=m.ExcPending
if e==0{goto e
}
a:return
f:g= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+16,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto g
h:j= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+32,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto i
j:n= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+40,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto k
l:q= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+52,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto m
n:t= *_i32(a,uint32(l0)+84)
Fn3790(m,l0+68,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn4646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[37])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[38])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[39])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[40])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[41])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[42])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[43])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[44])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[45])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[46])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[47])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[48])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[49])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4686(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,g,h,i,l,n,o,d,e,f,b int32
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l1))
k=c+j
if j==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:i=int32(*_u8(a,uint32(h)))
if 160<=uint32(i){goto e
}
o=i
f: *_i32(a,uint32(g))=o
d=g+4
e=h+1
if uint32(k)<=uint32(e){f=d
b=e
goto a
}
if uint32(d)<uint32(l2+l3<<2){g=d
h=e
goto d
}
f=d
b=e
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=k-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l=int32(*_u16(a,uint32(i<<1)+uint32(_consts[50])))
if l!=0{goto g
}
n= -1
h:o=n
goto f
g:n=l
goto h
}
func Fn4714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,h,g,i,b int32
c=l0
d=c&64512
e=int32(*_u16(a,uint32(l2)))
if e==0{goto a
}
f=l1+4
if d==56320{goto b
}
i=0
*_u16(a,uint32(l2))=uint16(i)
*_i32(a,uint32(l1))= -1
b=f
c:if d!=56320{goto d
}
*_i32(a,uint32(b))= -1
return b+4
a:b=l1
goto c
b:h=0
*_u16(a,uint32(l2))=uint16(h)
g=1023
*_i32(a,uint32(l1))=c&g|e&g<<10+65536
return f
e: *_i32(a,uint32(b))=c
return b+4
d:if d!=55296{goto e
}
*_u16(a,uint32(l2))=uint16(c)
return b
}
func Fn4715(m*base.Module,l0 int32)int32{var c,b,d,e,a int32
c=l0-65
if uint32(c&255)<26{a=c
goto a
}
if uint32((l0-97)&255)<=25{goto b
}
if uint32((l0-48)&255)<=9{goto c
}
switch l0-43{case 0:a=62
goto a
default:case 2:goto d
case 4:goto e
}
b=253
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l0))%64)))&base.B2i32(uint32(l0)<64)!=0{a=b
goto a
}
switch l0-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:d=1
goto f
default:}
d=0
f:if l0==0{a=b
goto a
}
if d!=0{a=b
goto a
}
if 0<=base.I32_extend8_s(l0){goto g
}
e= -1
h:a=e
a:return a&255
b:return(l0-71)&255
c:return(l0+4)&255
d:return 252
e:return 63
g:e= -2
goto h
}
func Fn4828(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,f,g,h,o,i,b,p,q,r,s,t,u,c int32
var d,e,v,j,w int32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
f=n-16
g= *_i32(a,uint32(f))
if g==0{goto d
}
if g!=0{}
i= *_i32(a,uint32(f))
if i!=0{goto e
}
u=Fn36554(m,38)
a=m.M
c=u
a:d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
w=0
*_u8(a,uint32(d+j))=uint8(w)
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
b:return
d:h=0
Fn13876(m,h,9058008,h)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
return
e:b= *_i32(a,uint32(i)+540)
if b==0{t=Fn36554(m,0)
a=m.M
c=t
goto a
}
p= *_i32(a,uint32(b)+28)
if p==0{goto h
}
q=int32(*_u8(a,uint32(b)+32))
if q!=0{c=b+32
goto a
}
h:r= *_i32(a,uint32(b)+20)
s=Fn36554(m,r)
a=m.M
c=s
goto a
f:base.MemoryCopy(m,j,c,d)
goto g
}
func Fn4859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,b,c,l,d,f,n,g,h,i,o,j,e int32
k=m.G0
b=k-16
m.G0=b
if l1==0{goto a
}
c= *_i32(a,uint32(l1)+16)
if c==0{goto a
}
if 252<=uint32(c){goto c
}
d=l1+20
f=c
d:n=int32(*_i8(a,uint32(d)))
if uint32(n-33)<94{goto e
}
i=0
Fn10898(m,i,2,8553363,i)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
e= -1
b:m.G0=b+16
return e
a:if l1!=0{goto g
}
j=0
h: *_i32(a,uint32(l2+l3))=j
e=0
goto b
c: *_i32(a,uint32(b))=250
Fn10898(m,0,2,9538333,b)
a=m.M
l=m.ExcPending
if l==0{e= -1
goto b
}
f:return 0
e:g=1
h=f-g
if h!=0{d=d+g
f=h
goto d
}
goto a
g:j=l1+20
goto h
}
func Fn4925(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,d,c,g,h,i,j,k,l,n,o,p int32
var q,r int64
_,_=k,n
e=m.G0
b=e-48
m.G0=b
f= *_i32(a,uint32(l0)+16)
q= *_i64(a,uint32(f-16))
if q==0{goto b
}
d=3
c: *_i32(a,uint32(b)+40)=d
c=Fn11437(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(c)+16)=11
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=0
*_u8(a,uint32(c)+31)=uint8(h)
r= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(c)+20)=r
i= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(c)+27)=i
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=c
j= *(*int32)(unsafe.Add(a,_consts[53]))
k=Fn11547(m,l1,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn12020(m,l1,b+16,b,1,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13803(m,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m.G0=b+48
return
b:d=2
goto c
a:return
}
func Fn5081(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,e,l,n,o,p,f,g,q,r,h,s int32
var t,u,v,b int32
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
r= *_i32(a,uint32(d))
h= *_i32(a,uint32(r))
s= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(s)+96)
u=m.T0[t].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(u)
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
func Fn5082(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,e,l,n,o,p,f,g,q,r,h,s int32
var t,u,v,b int32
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
r= *_i32(a,uint32(d))
h= *_i32(a,uint32(r))
s= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(s)+100)
u=m.T0[t].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(u)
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
func Fn5083(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,d,e,l,n,o,p,f,g,q,r,h,s int32
var t,u,v,b int32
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
if p==0{goto e
}
r= *_i32(a,uint32(d))
h= *_i32(a,uint32(r))
s= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(s)+108)
u=m.T0[t].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(u)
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
func Fn5109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,b,i,c,j,e,k,f,l,n,o,p,q,d,r,s int32
var g int32
h=m.G0
b=h-16
m.G0=b
i= *(*int32)(unsafe.Add(a,_consts[54]))
c=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
e=Fn13284(m,l0,c,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{goto c
}
d:r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn38023(m,c)
a=m.M
b:m.G0=b+16
return
a:return
c:if l3!=0{goto e
}
f=3721
f:l=int32(*_u8(a,uint32(l0)+4))
if l&128!=0{goto g
}
p=Fn11434(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
h: *_i32(a,uint32(e))=d
*_i32(a,uint32(d)+4)=l4
*_i32(a,uint32(d))=f
goto d
e:f=l3
goto f
g:n=Fn11413(m,8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
goto h
}
func Fn5139(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,u,n,v,w,x int64
var y,z,o,b,c,d,A,e,f,g,p,q,r,h,s,i int32
var B,C,t int32
j= *_i64(a,uint32(l1)+8)
if j==0{goto c
}
l=j
d:z= *_i32(a,uint32(l0))
u= *(*int64)(unsafe.Add(a,_consts[55]))
n=u^l
v=int64(*_u32(a,uint32(l0)+12))
w=base.I64_rem_u_s(n,v)
o= *_i32(a,uint32(z+base.I32_wrap_i64(w)<<2))
if o!=0{goto e
}
f:return 0
c:y= *_i32(a,uint32(l1)+16)
k=Fn13773(m,l1+20,y)
a=m.M
*_i64(a,uint32(l1)+8)=k
l=k
goto d
e:b=o
g:x= *_i64(a,uint32(b))
if x!=n{goto a
}
c= *_i32(a,uint32(b)+8)
if l1!=c{goto h
}
i:B=int32(*_u8(a,uint32(b)+20))
if B!=1{goto j
}
C= *_i32(a,uint32(b)+16)
return C
a:t= *_i32(a,uint32(b)+12)
if t!=0{b=t
goto g
}
goto f
h:d= *_i32(a,uint32(c)+16)
A= *_i32(a,uint32(l1)+16)
if d!=A{goto a
}
e=0
if d==e{i=e
goto b
}
f=c+20
g=l1+20
p=d
k:q=int32(*_u8(a,uint32(f)))
r=int32(*_u8(a,uint32(g)))
if q==r{goto l
}
i=q-r
b:if i!=0{goto a
}
goto i
l:h=1
s=p-h
if s!=0{f=f+h
g=g+h
p=s
goto k
}
i=e
goto b
j:return b
}
func Fn5156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,e,f,g,n,o,c,h,p,q,i,j,r,s,b,t int32
var u,v,w,x,y,d,k int32
if 8<uint32(l5){goto d
}
if int32(1)<<(uint(l5)%32)&262!=0{l=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(l)
return 0
}
d:e=l2+l3
if l1==0{goto e
}
f= *_i32(a,uint32(l1)+16)
if f==4{goto f
}
c=f
g:if c==3{goto h
}
i=c
i:if i!=2{goto b
}
j=2
r=Fn13678(m,l1+20,j,8746113,j)
a=m.M
if r!=0{goto b
}
b=1
a:if b!=0{goto j
}
d=0
*_u8(a,uint32(e))=uint8(d)
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(d)
k=d
k:return k
e:b=0
goto a
f:g=4
n=Fn13678(m,l1+20,g,8879606,g)
a=m.M
if n!=0{o= *_i32(a,uint32(l1)+16)
c=o
goto g
}
b=1
goto a
b:s=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(s!=0)
goto a
h:h=3
p=Fn13678(m,l1+20,h,8578816,h)
a=m.M
if p!=0{q= *_i32(a,uint32(l1)+16)
i=q
goto i
}
b=1
goto a
j:t=int32(*_u8(a,uint32(e)))
if t!=0{k=0
goto k
}
if l5==4{goto l
}
Fn13870(m,2,9515049,0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
return-1
l:u= *(*int32)(unsafe.Add(a,_consts[57]))
v=Fn37990(m,u,8817738)
a=m.M
if v==0{goto m
}
Fn5134(m,2,9515049,0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
return-1
m:Fn5134(m,2,9333522,0)
a=m.M
w=m.ExcPending
if w==0{return-1
}
c:return 0
}
func Fn5296(m*base.Module,l0 int32,l1 int32){a:=m.M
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
b:v=int32(*_u16(a,uint32(n)))
if 2130771968<=v*16777472{goto g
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
func Fn5297(m*base.Module,l0 int32,l1 int32){a:=m.M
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
b:v=int32(*_u16(a,uint32(n)))
if uint32(v-1)<=254{goto g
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
func Fn5319(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,L,u,ap,v,N,w,x,aq,O,ar,P,j,b,as int32
var Q,R,S,y,d,z,e,A,at,au,B,T,U,V,o,p int32
var av,aw,ax,W,X,C,f,D,g,E,ay,az,F,Y,Z,aa int32
var q,r,aA,aB,aC,aD,ab,aE,ac,aF,ad,c,ae,af,aG,aH int32
var G,ag,aI,aJ,ah,ai,aK,aL,k,aj,ak,al,H,h,I,i int32
var J,aM,aN,K,am,an,ao,s,t,aO,aP,aQ,aR,aS int32
l=0
n=9317794
Fn37763(m)
a=m.M
L=Fn37989(m,n,61)
a=m.M
if n==L{goto i
}
u=L-n
ap=int32(*_u8(a,uint32(u)+uint32(_consts[58])))
if ap!=0{j=l
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[59]))
if v==0{j=l
goto c
}
N= *_i32(a,uint32(v))
if N==0{j=l
goto c
}
w=N
x=v+4
j:aq=Fn38000(m,n,w,u)
a=m.M
if aq==0{goto k
}
l:P= *_i32(a,uint32(x))
if P!=0{w=P
x=x+4
goto j
}
j=l
c:b=j
m:if b!=0{goto n
}
aD= *(*int32)(unsafe.Add(a,_consts[60]))
ab=Fn13251(m,aD,9066081,12)
a=m.M
if ab==0{goto o
}
aE= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(20+aE))
aF= *(*int32)(unsafe.Add(a,_consts[61]))
if ac!=0{goto p
}
ad=aF
q:c=ad
r:if c==0{goto s
}
ae= *_i32(a,uint32(c)+16)
if ae==4{goto t
}
G=ae
u:if G==3{goto v
}
ah=G
w:if ah!=2{goto h
}
ai=2
aK=Fn13678(m,c+20,ai,8746113,ai)
a=m.M
if aK!=0{goto h
}
k=1
d:if k!=0{goto b
}
a:Fn13408(m,l1,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto x
}
return 0
b:aR= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[63]))=aR
goto a
y:aj=8746113
ak=int32(*_u8(a,uint32(b)))
if ak!=0{goto z
}
ao=aj
A:s=ao
t=0
e:aO=Fn37838(m,t)
a=m.M
aP=int32(*_u8(a,uint32(s)))
aQ=Fn37838(m,aP)
a=m.M
if aO-aQ!=0{goto a
}
goto b
i:b=0
goto m
B:j=O+1
goto c
k:O=w+u
ar=int32(*_u8(a,uint32(O)))
if ar==61{goto B
}
goto l
n:as=Fn37997(m,b)
a=m.M
switch as-1{case 0:goto C
case 1:goto y
case 2:default:goto a
}
R=8866974
S=int32(*_u8(a,uint32(b)))
if S!=0{goto D
}
V=R
E:o=V
p=0
f:av=Fn37838(m,p)
a=m.M
aw=int32(*_u8(a,uint32(o)))
ax=Fn37838(m,aw)
a=m.M
if av-ax==0{goto a
}
W=8578816
X=int32(*_u8(a,uint32(b)))
if X!=0{goto F
}
aa=W
G:q=aa
r=0
g:aA=Fn37838(m,r)
a=m.M
aB=int32(*_u8(a,uint32(q)))
aC=Fn37838(m,aB)
a=m.M
if aA-aC==0{goto b
}
goto a
C:Q=int32(*_u8(a,uint32(b)))
if Q==49{goto b
}
if Q==121{goto b
}
goto a
D:y=b+1
d=R
z=2
e=S
H:A=int32(*_u8(a,uint32(d)))
if A==0{o=d
p=e
goto f
}
if z==0{o=d
p=e
goto f
}
if e!=A{goto I
}
J:B=1
T=d+B
U=int32(*_u8(a,uint32(y)))
if U!=0{y=y+B
d=T
z=z-B
e=U
goto H
}
V=T
goto E
I:at=Fn37838(m,e)
a=m.M
au=Fn37838(m,A)
a=m.M
if at!=au{o=d
p=e
goto f
}
goto J
F:C=b+1
f=W
D=2
g=X
K:E=int32(*_u8(a,uint32(f)))
if E==0{q=f
r=g
goto g
}
if D==0{q=f
r=g
goto g
}
if g!=E{goto L
}
M:F=1
Y=f+F
Z=int32(*_u8(a,uint32(C)))
if Z!=0{C=C+F
f=Y
D=D-F
g=Z
goto K
}
aa=Y
goto G
L:ay=Fn37838(m,g)
a=m.M
az=Fn37838(m,E)
a=m.M
if ay!=az{q=f
r=g
goto g
}
goto M
o:c=0
goto r
p:ad=ac
goto q
s:k=0
goto d
t:af=4
aG=Fn13678(m,c+20,af,8879606,af)
a=m.M
if aG!=0{aH= *_i32(a,uint32(c)+16)
G=aH
goto u
}
k=1
goto d
h:aL=Fn37968(m,c+20)
a=m.M
k=base.B2i32(aL!=0)
goto d
v:ag=3
aI=Fn13678(m,c+20,ag,8578816,ag)
a=m.M
if aI!=0{aJ= *_i32(a,uint32(c)+16)
ah=aJ
goto w
}
k=1
goto d
z:al=1
H=b+al
h=aj
I=al
i=ak
N:J=int32(*_u8(a,uint32(h)))
if J==0{s=h
t=i
goto e
}
if I==0{s=h
t=i
goto e
}
if i!=J{goto O
}
P:K=1
am=h+K
an=int32(*_u8(a,uint32(H)))
if an!=0{H=H+K
h=am
I=I-K
i=an
goto N
}
ao=am
goto A
O:aM=Fn37838(m,i)
a=m.M
aN=Fn37838(m,J)
a=m.M
if aM!=aN{s=h
t=i
goto e
}
goto P
x:return 0
}
func Fn5326(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,aq,l,n,L,u,ar,v,N,w,x,as,O,at,P,j int32
var b,au,Q,R,S,y,d,z,e,A,av,aw,B,T,U,V int32
var o,p,ax,ay,az,W,X,C,f,D,g,E,aA,aB,F,Y int32
var Z,aa,q,r,aC,aD,aE,aF,ab,aG,ac,aH,ad,c,ae,af int32
var aI,aJ,G,ag,aK,aL,ah,ai,aM,aN,k,aj,ak,al,H,h int32
var I,i,J,aO,aP,K,am,an,ao,s,t,aQ,aR,aS,aT int32
ap= *_i32(a,uint32(l0)+28)
if ap!=0{goto j
}
l=9317794
n=0
Fn37763(m)
a=m.M
L=Fn37989(m,l,61)
a=m.M
if l==L{goto k
}
u=L-l
ar=int32(*_u8(a,uint32(u)+uint32(_consts[58])))
if ar!=0{j=n
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[59]))
if v==0{j=n
goto c
}
N= *_i32(a,uint32(v))
if N==0{j=n
goto c
}
w=N
x=v+4
l:as=Fn38000(m,l,w,u)
a=m.M
if as==0{goto m
}
n:P= *_i32(a,uint32(x))
if P!=0{w=P
x=x+4
goto l
}
j=n
c:b=j
o:if b!=0{goto p
}
aF= *(*int32)(unsafe.Add(a,_consts[60]))
ab=Fn13251(m,aF,9066081,12)
a=m.M
if ab==0{goto q
}
aG= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(20+aG))
aH= *(*int32)(unsafe.Add(a,_consts[61]))
if ac!=0{goto r
}
ad=aH
s:c=ad
t:if c==0{goto u
}
ae= *_i32(a,uint32(c)+16)
if ae==4{goto v
}
G=ae
w:if G==3{goto x
}
ah=G
y:if ah!=2{goto h
}
ai=2
aM=Fn13678(m,c+20,ai,8746113,ai)
a=m.M
if aM!=0{goto h
}
k=1
d:if k!=0{goto b
}
a:return
j:Fn11501(m)
a=m.M
aq=m.ExcPending
if aq==0{return
}
return
b:aT=1
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(aT)
goto a
z:aj=8746113
ak=int32(*_u8(a,uint32(b)))
if ak!=0{goto A
}
ao=aj
B:s=ao
t=0
e:aQ=Fn37838(m,t)
a=m.M
aR=int32(*_u8(a,uint32(s)))
aS=Fn37838(m,aR)
a=m.M
if aQ-aS!=0{goto a
}
goto b
k:b=0
goto o
C:j=O+1
goto c
m:O=w+u
at=int32(*_u8(a,uint32(O)))
if at==61{goto C
}
goto n
p:au=Fn37997(m,b)
a=m.M
switch au-1{case 0:goto D
case 1:goto z
case 2:default:goto a
}
R=8866974
S=int32(*_u8(a,uint32(b)))
if S!=0{goto E
}
V=R
F:o=V
p=0
f:ax=Fn37838(m,p)
a=m.M
ay=int32(*_u8(a,uint32(o)))
az=Fn37838(m,ay)
a=m.M
if ax-az==0{goto a
}
W=8578816
X=int32(*_u8(a,uint32(b)))
if X!=0{goto G
}
aa=W
H:q=aa
r=0
g:aC=Fn37838(m,r)
a=m.M
aD=int32(*_u8(a,uint32(q)))
aE=Fn37838(m,aD)
a=m.M
if aC-aE==0{goto b
}
goto a
D:Q=int32(*_u8(a,uint32(b)))
if Q==49{goto b
}
if Q==121{goto b
}
goto a
E:y=b+1
d=R
z=2
e=S
I:A=int32(*_u8(a,uint32(d)))
if A==0{o=d
p=e
goto f
}
if z==0{o=d
p=e
goto f
}
if e!=A{goto J
}
K:B=1
T=d+B
U=int32(*_u8(a,uint32(y)))
if U!=0{y=y+B
d=T
z=z-B
e=U
goto I
}
V=T
goto F
J:av=Fn37838(m,e)
a=m.M
aw=Fn37838(m,A)
a=m.M
if av!=aw{o=d
p=e
goto f
}
goto K
G:C=b+1
f=W
D=2
g=X
L:E=int32(*_u8(a,uint32(f)))
if E==0{q=f
r=g
goto g
}
if D==0{q=f
r=g
goto g
}
if g!=E{goto M
}
N:F=1
Y=f+F
Z=int32(*_u8(a,uint32(C)))
if Z!=0{C=C+F
f=Y
D=D-F
g=Z
goto L
}
aa=Y
goto H
M:aA=Fn37838(m,g)
a=m.M
aB=Fn37838(m,E)
a=m.M
if aA!=aB{q=f
r=g
goto g
}
goto N
q:c=0
goto t
r:ad=ac
goto s
u:k=0
goto d
v:af=4
aI=Fn13678(m,c+20,af,8879606,af)
a=m.M
if aI!=0{aJ= *_i32(a,uint32(c)+16)
G=aJ
goto w
}
k=1
goto d
h:aN=Fn37968(m,c+20)
a=m.M
k=base.B2i32(aN!=0)
goto d
x:ag=3
aK=Fn13678(m,c+20,ag,8578816,ag)
a=m.M
if aK!=0{aL= *_i32(a,uint32(c)+16)
ah=aL
goto y
}
k=1
goto d
A:al=1
H=b+al
h=aj
I=al
i=ak
O:J=int32(*_u8(a,uint32(h)))
if J==0{s=h
t=i
goto e
}
if I==0{s=h
t=i
goto e
}
if i!=J{goto P
}
i:K=1
am=h+K
an=int32(*_u8(a,uint32(H)))
if an!=0{H=H+K
h=am
I=I-K
i=an
goto O
}
ao=am
goto B
P:aO=Fn37838(m,i)
a=m.M
aP=Fn37838(m,J)
a=m.M
if aO!=aP{s=h
t=i
goto e
}
goto i
goto i
}
func Fn5327(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,aq,l,n,L,u,ar,v,N,w,x,as,O,at,P,j int32
var b,au,Q,R,S,y,d,z,e,A,av,aw,B,T,U,V int32
var o,p,ax,ay,az,W,X,C,f,D,g,E,aA,aB,F,Y int32
var Z,aa,q,r,aC,aD,aE,aF,ab,aG,ac,aH,ad,c,ae,af int32
var aI,aJ,G,ag,aK,aL,ah,ai,aM,aN,k,aj,ak,al,H,h int32
var I,i,J,aO,aP,K,am,an,ao,s,t,aQ,aR,aS,aT int32
ap= *_i32(a,uint32(l0)+28)
if ap!=0{goto j
}
l=9317794
n=0
Fn37763(m)
a=m.M
L=Fn37989(m,l,61)
a=m.M
if l==L{goto k
}
u=L-l
ar=int32(*_u8(a,uint32(u)+uint32(_consts[58])))
if ar!=0{j=n
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[59]))
if v==0{j=n
goto c
}
N= *_i32(a,uint32(v))
if N==0{j=n
goto c
}
w=N
x=v+4
l:as=Fn38000(m,l,w,u)
a=m.M
if as==0{goto m
}
n:P= *_i32(a,uint32(x))
if P!=0{w=P
x=x+4
goto l
}
j=n
c:b=j
o:if b!=0{goto p
}
aF= *(*int32)(unsafe.Add(a,_consts[60]))
ab=Fn13251(m,aF,9066081,12)
a=m.M
if ab==0{goto q
}
aG= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(20+aG))
aH= *(*int32)(unsafe.Add(a,_consts[61]))
if ac!=0{goto r
}
ad=aH
s:c=ad
t:if c==0{goto u
}
ae= *_i32(a,uint32(c)+16)
if ae==4{goto v
}
G=ae
w:if G==3{goto x
}
ah=G
y:if ah!=2{goto h
}
ai=2
aM=Fn13678(m,c+20,ai,8746113,ai)
a=m.M
if aM!=0{goto h
}
k=1
d:if k!=0{goto b
}
a:return
j:Fn11501(m)
a=m.M
aq=m.ExcPending
if aq==0{return
}
return
b:aT=0
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(aT)
goto a
z:aj=8746113
ak=int32(*_u8(a,uint32(b)))
if ak!=0{goto A
}
ao=aj
B:s=ao
t=0
e:aQ=Fn37838(m,t)
a=m.M
aR=int32(*_u8(a,uint32(s)))
aS=Fn37838(m,aR)
a=m.M
if aQ-aS!=0{goto a
}
goto b
k:b=0
goto o
C:j=O+1
goto c
m:O=w+u
at=int32(*_u8(a,uint32(O)))
if at==61{goto C
}
goto n
p:au=Fn37997(m,b)
a=m.M
switch au-1{case 0:goto D
case 1:goto z
case 2:default:goto a
}
R=8866974
S=int32(*_u8(a,uint32(b)))
if S!=0{goto E
}
V=R
F:o=V
p=0
f:ax=Fn37838(m,p)
a=m.M
ay=int32(*_u8(a,uint32(o)))
az=Fn37838(m,ay)
a=m.M
if ax-az==0{goto a
}
W=8578816
X=int32(*_u8(a,uint32(b)))
if X!=0{goto G
}
aa=W
H:q=aa
r=0
g:aC=Fn37838(m,r)
a=m.M
aD=int32(*_u8(a,uint32(q)))
aE=Fn37838(m,aD)
a=m.M
if aC-aE==0{goto b
}
goto a
D:Q=int32(*_u8(a,uint32(b)))
if Q==49{goto b
}
if Q==121{goto b
}
goto a
E:y=b+1
d=R
z=2
e=S
I:A=int32(*_u8(a,uint32(d)))
if A==0{o=d
p=e
goto f
}
if z==0{o=d
p=e
goto f
}
if e!=A{goto J
}
K:B=1
T=d+B
U=int32(*_u8(a,uint32(y)))
if U!=0{y=y+B
d=T
z=z-B
e=U
goto I
}
V=T
goto F
J:av=Fn37838(m,e)
a=m.M
aw=Fn37838(m,A)
a=m.M
if av!=aw{o=d
p=e
goto f
}
goto K
G:C=b+1
f=W
D=2
g=X
L:E=int32(*_u8(a,uint32(f)))
if E==0{q=f
r=g
goto g
}
if D==0{q=f
r=g
goto g
}
if g!=E{goto M
}
N:F=1
Y=f+F
Z=int32(*_u8(a,uint32(C)))
if Z!=0{C=C+F
f=Y
D=D-F
g=Z
goto L
}
aa=Y
goto H
M:aA=Fn37838(m,g)
a=m.M
aB=Fn37838(m,E)
a=m.M
if aA!=aB{q=f
r=g
goto g
}
goto N
q:c=0
goto t
r:ad=ac
goto s
u:k=0
goto d
v:af=4
aI=Fn13678(m,c+20,af,8879606,af)
a=m.M
if aI!=0{aJ= *_i32(a,uint32(c)+16)
G=aJ
goto w
}
k=1
goto d
h:aN=Fn37968(m,c+20)
a=m.M
k=base.B2i32(aN!=0)
goto d
x:ag=3
aK=Fn13678(m,c+20,ag,8578816,ag)
a=m.M
if aK!=0{aL= *_i32(a,uint32(c)+16)
ah=aL
goto y
}
k=1
goto d
A:al=1
H=b+al
h=aj
I=al
i=ak
O:J=int32(*_u8(a,uint32(h)))
if J==0{s=h
t=i
goto e
}
if I==0{s=h
t=i
goto e
}
if i!=J{goto P
}
i:K=1
am=h+K
an=int32(*_u8(a,uint32(H)))
if an!=0{H=H+K
h=am
I=I-K
i=an
goto O
}
ao=am
goto B
P:aO=Fn37838(m,i)
a=m.M
aP=Fn37838(m,J)
a=m.M
if aO!=aP{s=h
t=i
goto e
}
goto i
goto i
}
func Fn5365(m*base.Module,l0 int32){a:=m.M
var c,d,h,i,e,f,b,j,k,g,l,n,o,p int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+8)
if d==0{goto b
}
h=int32(*_u8(a,uint32(d)+4))
if h&64!=0{goto b
}
i= *_i32(a,uint32(d))
e=i-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
Fn38023(m,d)
a=m.M
b:f= *_i32(a,uint32(c)+36)
if f!=0{goto d
}
e:b= *_i32(a,uint32(c)+32)
if b==0{goto a
}
j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{goto a
}
k= *_i32(a,uint32(b))
g=k-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
Fn13313(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
n=int32(*_u8(a,uint32(b)+4))
if n&128!=0{goto f
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
a:Fn13620(m,c,1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
Fn38023(m,c)
a=m.M
return
d:Fn38023(m,f)
a=m.M
goto e
c:return
f:Fn38023(m,b)
a=m.M
goto a
}
func Fn5366(m*base.Module,l0 int32){a:=m.M
var c,d,h,i,e,j,f,k,b,l,n,g,o,p,q,r int32
var s int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+8)
if d==0{goto c
}
h=int32(*_u8(a,uint32(d)+4))
if h&64!=0{goto c
}
i= *_i32(a,uint32(d))
e=i-1
*_i32(a,uint32(d))=e
if e!=0{goto c
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:f= *_i32(a,uint32(c)+36)
if f!=0{goto d
}
e:b= *_i32(a,uint32(c)+32)
if b==0{goto b
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto b
}
n= *_i32(a,uint32(b))
g=n-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn13313(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+4))
if p&128!=0{goto f
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:Fn13620(m,c,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
d:Fn11415(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto e
f:Fn38023(m,b)
a=m.M
goto b
}
func Fn5378(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,d,j,e,k,l,c,n,o,f,p,q,r int32
var s,t,u,v int32
_=k
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+60)
j= *_i32(a,uint32(d))
e= *_i32(a,uint32(j)+20)
if e!=0{goto e
}
f:c= *_i32(a,uint32(b)+40)
if c==0{goto b
}
n=int32(*_u8(a,uint32(c)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(c))
f=o-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q=int32(*_u8(a,uint32(b)+8))
if q!=0{goto g
}
h:s=int32(*_u8(a,uint32(b)+24))
if s!=0{goto i
}
c:Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=m.G0
m.G0=v+32
return
d:base.Wasm_trap_unreachable()
for{}
e:k=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,d,b,1)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
g:Fn13803(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto h
i:Fn13803(m,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn5442(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,d,l,n,o,p,q int32
_=j
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c= *_i32(a,uint32(b))
if c!=0{goto e
}
f:d= *_i32(a,uint32(b)+20)
if d!=0{goto g
}
h:o=int32(*_u8(a,uint32(l0)+16))
if o&1!=0{goto i
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
j: *_i32(a,uint32(l0)+4)=0
goto d
e:h= *_i32(a,uint32(c)+8)
i= *_i32(a,uint32(h)+12)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,c,0)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b))=0
goto f
}
a:return
g:l=int32(*_u8(a,uint32(l0)+16))
if l&1!=0{goto k
}
Fn11415(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
l: *_i32(a,uint32(b)+20)=0
goto h
k:Fn38023(m,d)
a=m.M
goto l
i:Fn38023(m,b)
a=m.M
goto j
}
func Fn5739(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,d,e,f,h,c,i,j,k,l,n,o,p,q,r int32
var s,t int32
_,_,_,_,_=j,l,o,q,s
g=m.G0
b=g-16
m.G0=b
if l0==0{goto b
}
if l2==0{goto b
}
d= *_i32(a,uint32(l2)+16)
if d==0{goto b
}
e=l2+20
f=Fn5898(m,l0,e,d,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if f==0{goto b
}
c=0
i= *_i32(a,uint32(l2)+16)
j=Fn5740(m,l0,f,8792238,c,e,i,l1,c,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:m.G0=b+16
return
b: *_i32(a,uint32(b)+4)=22
*_i64(a,uint32(b)+8)=404
*_i32(a,uint32(b))=9005746
l=Fn11073(m,0,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn11074(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn10962(m,9606521,81)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn10962(m,9338806,31)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
}
func Fn5769(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,j,k,e,l,n,o,f,b,c,p,g,q int32
_=n
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(d)+20)
k= *_i32(a,uint32(j))
e= *_i32(a,uint32(d-k))
if e==0{goto c
}
f=e+20
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+g))=uint8(q)
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[65]))
n=Fn11991(m,l,0,8520894,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:base.MemoryCopy(m,g,f,b)
goto e
}
func Fn5804(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,e,j,k,d,b,f,c,l,n,g,o,p,q,r int32
var s int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(e)+20)
k= *_i32(a,uint32(j))
d=e-k
b= *_i32(a,uint32(d))
if b==0{goto b
}
f=int32(*_u16(a,uint32(b)+122))
if f&32!=0{goto e
}
if f&256!=0{goto b
}
q= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+96)=q-1
*_i32(a,uint32(d))=0
r= *_i32(a,uint32(b)+104)
Fn5828(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
e:c= *_i32(a,uint32(b)+48)
if c!=0{goto f
}
g:Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d))=0
return
f:l=int32(*_u8(a,uint32(c)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(c))
g=n-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c: *_i32(a,uint32(b)+48)=0
goto g
}
func Fn5967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,am,d,an,D,ao,ap,E,aq,F,ar,G,H,g,as,I int32
var p,e,at,q,au,J,av,K,h,r,L,s,t,N,O,P int32
var Q,u,R,S,T,aw,v,U,i,V,ax,ay,W,az,X,aA int32
var Y,Z,j,aB,aa,w,f,aC,x,aD,ab,aE,ac,k,y,ad int32
var z,A,ae,af,ag,ah,B,ai,aj,ak,aF,C,al,l,b int32
var n,aG,aH,o,aI,aJ,aK,aL int64
c=0
am=m.G0
d=am-16
m.G0=d
an= *_i32(a,uint32(l1)+24)
if an!=2{b=c
goto a
}
n=0
D=0
ao=int32(*_u8(a,uint32(l1)+8))
if ao&4!=0{goto k
}
F= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(F+(ar|base.I32_wrap_i64(n))<<2))
if G== -1{p=D
goto b
}
H=G
l:g=H+F
aH= *_i64(a,uint32(g)+16)
if aH!=n{goto f
}
as= *_i32(a,uint32(g)+24)
if as!=0{goto f
}
e=g
g:if e==0{b=c
goto a
}
at=int32(*_u8(a,uint32(e)+8))
if at!=6{b=c
goto a
}
q= *_i32(a,uint32(e))
au= *_i32(a,uint32(q)+16)
if au!=16{b=c
goto a
}
J=1
av= *_i32(a,uint32(q)+16)
K=int32(uint32(av)>>(uint(J)%32))
if K==0{i=J
goto c
}
h=q+21
r=d
L=K
m:s=0
t=int32(*_u8(a,uint32(h-1)))
N=t&223
O=N-65^(N-71)
P=31
if int32(uint32(O)>>(uint(P)%32))|(t^48-10)>>(uint(P)%32)==s{i=s
goto c
}
Q=int32(*_u8(a,uint32(h)))
u=Q&223
R=u-65^(u-71)
S=31
if int32(uint32(R)>>(uint(S)%32))|(Q^48-10)>>(uint(S)%32)==0{i=s
goto c
}
T=31
aw=u+R>>(uint(T)%32)&217-16|(O>>(uint(T)%32)&9+t)<<4
*_u8(a,uint32(r))=uint8(aw)
v=1
U=L-v
if U!=0{h=h+2
r=r+v
L=U
goto m
}
i=v
c:if i==0{b=c
goto a
}
o=1
V=0
ax=int32(*_u8(a,uint32(l1)+8))
if ax&4!=0{goto n
}
X= *_i32(a,uint32(l1)+16)
aA= *_i32(a,uint32(l1)+12)
Y= *_i32(a,uint32(X+(aA|base.I32_wrap_i64(o))<<2))
if Y== -1{w=V
goto d
}
Z=Y
o:j=Z+X
aJ= *_i64(a,uint32(j)+16)
if aJ!=o{goto h
}
aB= *_i32(a,uint32(j)+24)
if aB!=0{goto h
}
f=j
i:if f==0{b=c
goto a
}
aC=int32(*_u8(a,uint32(f)+8))
if aC!=6{b=c
goto a
}
x= *_i32(a,uint32(f))
aD= *_i32(a,uint32(x)+16)
if aD!=16{b=c
goto a
}
ab=1
aE= *_i32(a,uint32(x)+16)
ac=int32(uint32(aE)>>(uint(ab)%32))
if ac==0{l=ab
goto e
}
k=x+21
y=d|8
ad=ac
p:z=0
A=int32(*_u8(a,uint32(k-1)))
ae=A&223
af=ae-65^(ae-71)
ag=31
if int32(uint32(af)>>(uint(ag)%32))|(A^48-10)>>(uint(ag)%32)==z{l=z
goto e
}
ah=int32(*_u8(a,uint32(k)))
B=ah&223
ai=B-65^(B-71)
aj=31
if int32(uint32(ai)>>(uint(aj)%32))|(ah^48-10)>>(uint(aj)%32)==0{l=z
goto e
}
ak=31
aF=B+ai>>(uint(ak)%32)&217-16|(af>>(uint(ak)%32)&9+A)<<4
*_u8(a,uint32(y))=uint8(aF)
C=1
al=ad-C
if al!=0{k=k+2
y=y+C
ad=al
goto p
}
l=C
e:if l==0{b=c
goto a
}
aK= *_i64(a,uint32(d))
*_i64(a,uint32(l0)+8)=aK
aL= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0))=aL
b=1
a:m.G0=d+16
return b
b:e=p
goto g
k:aG=int64(*_u32(a,uint32(l1)+20))
if uint64(n)<uint64(aG){goto q
}
r:e=0
goto g
q:ap= *_i32(a,uint32(l1)+16)
E=ap+base.I32_wrap_i64(n)<<4
aq=int32(*_u8(a,uint32(E)+8))
if aq!=0{p=E
goto b
}
goto r
s:p=D
goto b
f:I= *_i32(a,uint32(g)+12)
if I!= -1{H=I
goto l
}
goto s
d:f=w
goto i
n:aI=int64(*_u32(a,uint32(l1)+20))
if uint64(o)<uint64(aI){goto t
}
u:f=0
goto i
t:ay= *_i32(a,uint32(l1)+16)
W=ay+base.I32_wrap_i64(o)<<4
az=int32(*_u8(a,uint32(W)+8))
if az!=0{w=W
goto d
}
goto u
j:w=V
goto d
h:aa= *_i32(a,uint32(j)+12)
if aa!= -1{Z=aa
goto o
}
goto j
goto j
}
func Fn6015(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,c,l,d,n,e,f,o,g,h,i,j,p,q,r int32
var s,t,u int32
var v int64
k=m.G0
b=k-16
m.G0=b
c=1
l= *_i32(a,uint32(l0)+28)
if l!=c{goto b
}
f=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==7{goto c
}
g=6
h=f
i=9
j=1
d:Fn11503(m,i,j,0,g,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:m.G0=b+16
return
c:q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(f))
s=Fn13279(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
v= *_i64(a,uint32(q-16))
*_i64(a,uint32(b)+8)=v
Fn8595(m,b+8,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto e
b:d=1
Fn11502(m,d,d)
a=m.M
n=m.ExcPending
if n==0{e=0
g=e
h=0
i=c
j=e
goto d
}
a:return
}
func Fn6035(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,d,j,c,k int32
e=m.G0
b=e-80
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+32
g=Fn11538(m,f,8869253,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto b
}
c:m.G0=b+80
return
a:return
b:Fn13803(m,27996056)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[66]))=d
j= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[67]))=j
c= *_i32(a,uint32(b)+40)
*(*int32)(unsafe.Add(a,_consts[68]))=c
if d&65280!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=3
*(*int32)(unsafe.Add(a,_consts[69]))=4547
goto c
d:k= *_i32(a,uint32(c))
*_i32(a,uint32(c))=k+1
goto e
}
func Fn6355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,c int32
d=m.G0
a=d-48
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+28))=a+32
*(*int32)(unsafe.Add(b,uint32(a)+24))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+20))=a+36
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+44
f=Fn11538(m,e,8549570,a+16)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+48
return c
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+44))
*(*int32)(unsafe.Add(b,uint32(a)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(a)+8))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+32))
*(*int32)(unsafe.Add(b,uint32(a)+12))=k
l=Fn6514(m,l1,l5,l3,l2,8573340,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=l
c=0
goto c
}
func Fn6523(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,d,j,k,l,n,e,o,p,c,q,r,s int32
var t,u,f,v int32
g=m.G0
b=g-16
m.G0=b
if l2!=0{goto c
}
n=int32(*_u8(a,uint32(l1)+8))
if n==6{goto d
}
c=Fn13655(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+16)
Fn6484(m,l0,c+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(c)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(c))
f=u-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
c:h=Fn6515(m,l2,l1,b+8,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+12)
Fn6484(m,l0,d,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if h==0{goto b
}
Fn11415(m,d)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
d:e= *_i32(a,uint32(l1))
o= *_i32(a,uint32(e)+16)
Fn6484(m,l0,e+20,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn6609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,h,c,i,f,j,d,e,k,g,l int32
b=Fn13251(m,l0,l1,l2)
a=m.M
if b==0{goto a
}
h=int32(*_u8(a,uint32(b)+8))
if h!=10{goto b
}
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
k= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l3)+8)=g
*_i32(a,uint32(l3)+4)=k
*_i32(a,uint32(l3))=e
if g&65280!=0{goto c
}
a:return
b:c= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3)+8)=f
*_i32(a,uint32(l3)+4)=i
*_i32(a,uint32(l3))=c
if f&65280==0{goto a
}
j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
return
c:l= *_i32(a,uint32(e))
*_i32(a,uint32(e))=l+1
goto a
}
func Fn7142(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,k,l,e,n,o,f,p,q int32
var r int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-16))
if c==0{goto e
}
o=int32(*_u8(a,uint32(c)+5))
if o&32!=0{goto f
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
e:d= *(*int32)(unsafe.Add(a,_consts[24]))
if d!=0{goto g
}
h:e=0
Fn13876(m,e,8521472,e)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto a
g:k= *_i32(a,uint32(d)+16)
l= *(*int32)(unsafe.Add(a,_consts[70]))
if k==l{goto a
}
goto h
i:r= *_i64(a,uint32(f-16))
*_i64(a,uint32(b)+8)=r
Fn7101(m,b+8,l1,1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto a
f:f= *_i32(a,uint32(c)+28)
p=int32(*_u8(a,uint32(f-9)))
if p&32==0{goto i
}
goto b
goto b
}
func Fn7144(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,k,l,e,n,o,f,p,q int32
var r int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-16))
if c==0{goto e
}
o=int32(*_u8(a,uint32(c)+5))
if o&32!=0{goto f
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
e:d= *(*int32)(unsafe.Add(a,_consts[24]))
if d!=0{goto g
}
h:e=0
Fn13876(m,e,8521472,e)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto a
g:k= *_i32(a,uint32(d)+16)
l= *(*int32)(unsafe.Add(a,_consts[70]))
if k==l{goto a
}
goto h
i:r= *_i64(a,uint32(f-16))
*_i64(a,uint32(b)+8)=r
Fn7101(m,b+8,l1,1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto a
f:f= *_i32(a,uint32(c)+28)
p=int32(*_u8(a,uint32(f-9)))
if p&32!=0{goto i
}
goto b
goto b
}
func Fn7322(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,d,n,o,p,e,f,c,g,q,h,r int32
var s int64
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-32))
if b==0{goto a
}
l= *_i32(a,uint32(b)+72)
switch l{case 0,3:goto a
default:}
o= *(*int32)(unsafe.Add(a,_consts[71]))
if b!=o{goto d
}
e=l0
e:f= *_i32(a,uint32(e)+32)
if f!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=1
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
h:return
a:d=0
Fn13876(m,d,9039604,d)
a=m.M
n=m.ExcPending
if n!=0{goto h
}
return
i:r= *_i32(a,uint32(c))
s=int64(*_u32(a,uint32(r)+20))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=s
return
d:p= *_i32(a,uint32(b)+188)
e=p
goto e
f:c=f
j:g= *_i32(a,uint32(c)+12)
if g!=0{goto k
}
b:h= *_i32(a,uint32(c)+32)
if h!=0{c=h
goto j
}
goto g
k:q=int32(*_u8(a,uint32(g)))
if q!=1{goto i
}
goto b
goto b
}
func Fn7361(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,e,f,g,h,d,c int32
a= -384
b:e= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[72])))
if e==0{goto c
}
f= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[73])))
if f==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[74])))
if g==0{goto e
}
h= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[75])))
if h==0{goto f
}
d=a+48
if d!=0{a=d
goto b
}
return
a: *(*int32)(unsafe.Add(b,uint32(c)+12))=0
*(*int32)(unsafe.Add(b,uint32(c)+8))=l2
*(*int32)(unsafe.Add(b,uint32(c)+4))=l1
*(*int32)(unsafe.Add(b,uint32(c)))=l0
return
c:c=a+27822960
goto a
d:c=a+27822972
goto a
e:c=a+27822984
goto a
f:c=a+27822996
goto a
}
func Fn7388(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,c,j,b,k,e,l,n,o,p,d,q int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[76]))
if h!=2{goto e
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if i!=10{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[78]))
j=int32(*_u8(a,uint32(c)+16))
if j!=7{goto a
}
b= *_i32(a,uint32(c)+8)
k= *_i32(a,uint32(b))
if uint32(k)<2{goto f
}
e=Fn13279(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=e
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{d=e
goto c
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o-1
p= *_i32(a,uint32(c)+8)
d=p
c:Fn13316(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a: *_i32(a,uint32(l1)+8)=3
return
d:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
b:return
e: *_i32(a,uint32(l1)+8)=2
return
f:d=b
goto c
}
func Fn7480(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,c int64
var q,r,h,d,i,e,j,s,k,t,u,l,n,v,o,w int32
var p,x int32
b=0
q= *_i32(a,uint32(l0)+28)
if q!=0{goto c
}
h= *_i32(a,uint32(l0)+16)
d=h-72
i= *_i32(a,uint32(d))
if i!=0{goto d
}
e:j=0
Fn13876(m,j,9022258,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=b
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
c:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
f:k= *_i32(a,uint32(h-44))
if uint32(k)<=3{goto g
}
l=e
h:n=Fn7461(m,d,l,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if n==0{goto i
}
o=n
f=b
j:g=f+1
w= *_i32(a,uint32(o)+24)
p=Fn7461(m,d,w,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if p!=0{o=p
f=g
goto j
}
c=g
goto b
d:e= *_i32(a,uint32(i))
if e!=0{goto f
}
goto e
g:t=int32(*_u8(a,uint32(k)+uint32(_consts[79])))
u= *_i32(a,uint32(e+t))
l=u
goto h
i:c=b
goto b
}
func Fn7830(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,h,i,j,d,k,l,n,o int32
var c int64
e=m.G0
b=e-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l2)+56)
if g!=0{goto b
}
if 4294967296<=uint64(c){goto c
}
if c!=0{goto d
}
e:Fn7818(m,l2,9435658,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:m.G0=b+16
return
a:return
d:d=base.I32_wrap_i64(c)
k=Fn11462(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+12)=k
Fn13516(m,l2+100,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+20)=d
*_i32(a,uint32(l1)+16)=o
goto b
c: *_i32(a,uint32(b))=8668155
Fn7818(m,l2,8635152,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l2)+56)
if i==0{goto e
}
goto b
goto b
}
func Fn7849(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,e,k,c,d,l,n,o,p,q,r,s,f int32
var t int32
var g int64
h=m.G0
b=h-32
m.G0=b
g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
i=int32(*_u8(a,uint32(l0)+8))
if i==6{goto c
}
e=Fn13655(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=e
d=e
d:l= *_i32(a,uint32(l2)+128)
n=Fn7864(m,b+16,d,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
*_i32(a,uint32(b))=d+20
Fn7818(m,l2,8545405,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f:if c==0{goto b
}
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(c))
f=s-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+32
return
c:j= *_i32(a,uint32(l0))
c=0
d=j
goto d
a:return
e:p= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=p
goto f
}
func Fn7964(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,p,q,d,c,r,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,8635180,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto c
}
l= *_i32(a,uint32(b)+8)
if l!=32{goto d
}
p= *_i32(a,uint32(b)+12)
q=m.G0
d=160
c=q-d
m.G0=c
r=Fn36989(m,c,p)
a=m.M
m.G0=c+d
if r!=0{goto e
}
e=3
f: *_i32(a,uint32(l1)+8)=e
b:m.G0=b+16
return
a:return
c:j= *(*int32)(unsafe.Add(a,_consts[24]))
Fn7880(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:n= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11514(m,n,1,8837679,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:e=2
goto f
}
func Fn8079(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,X,Y,z,Z,A,j,b,f,aa,B,ab,k,l,ac,C int32
var ad,n,o,ae,D,c,E,af,ag,p,q,ah,F,r,s,ai int32
var G,g,H,I,J,K,L,N,O,aj,ak,al,P,d,e,am int32
var Q,an,t,u,ao,R,S,ap,v,w,aq,T,h,ar,x,as int32
var at,U,i,V,W int32
_=ar
y= *_i32(a,uint32(l0)+20)
if y== -1{goto f
}
z=y
g:Z= *(*int32)(unsafe.Add(a,_consts[81]))
A=4
j=Z+z*12+A
b= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(j))
aa= *_i32(a,uint32(l1)+8)
B=aa&A
if B!=0{goto h
}
if uint32(b)<=uint32(f){goto a
}
ad= *_i32(a,uint32(l1)+16)
n=f
o=ad+f<<5+8
i:ae=int32(*_u8(a,uint32(o)))
if ae!=0{c=n
goto e
}
D=n+1
if b!=D{n=D
o=o+32
goto i
}
a:H= *_i32(a,uint32(l0)+24)
if H&33554432!=0{goto j
}
N=l0
O=H
k:if O&16777216==0{goto l
}
m:ak=Fn8051(m,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto n
}
return ak
f:Fn8050(m,l1,l0)
a=m.M
X=m.ExcPending
if X==0{Y= *_i32(a,uint32(l0)+20)
z=Y
goto g
}
n:return 0
e:if uint32(b)<=uint32(c){goto a
}
E=b-1
if B!=0{goto o
}
if c==E{g=b
goto b
}
ag= *_i32(a,uint32(l1)+16)
r=ag+c<<5+40
s=c+1
p:ai=int32(*_u8(a,uint32(r)))
if ai==0{goto q
}
g=s
b: *_i32(a,uint32(j))=g
goto a
h:if uint32(b)<=uint32(f){goto a
}
ab= *_i32(a,uint32(l1)+16)
k=f
l=ab+f<<4+8
r:ac=int32(*_u8(a,uint32(l)))
if ac!=0{c=k
goto e
}
C=k+1
if b!=C{k=C
l=l+16
goto r
}
goto a
s:p=af+c<<4+24
q=c+1
t:ah=int32(*_u8(a,uint32(p)))
if ah==0{goto u
}
g=q
goto b
o:if c==E{g=b
goto b
}
af= *_i32(a,uint32(l1)+16)
goto s
u:F=q+1
if F!=b{p=p+16
q=F
goto t
}
g=b
goto b
q:G=s+1
if G!=b{r=r+32
s=G
goto p
}
g=b
goto b
j:I=l0
v:J= *_i32(a,uint32(I))
K=J-56
L= *_i32(a,uint32(J-32))
if L&33554432!=0{I=K
goto v
}
N=K
O=L
goto k
w:P=0
d= *_i32(a,uint32(l1)+20)
e= *_i32(a,uint32(j))
am= *_i32(a,uint32(l1)+8)
Q=am&4
if Q==P{goto x
}
S=3
if uint32(d)<=uint32(e){i=S
goto c
}
ap= *_i32(a,uint32(l1)+16)
v=e
w=ap+e<<4+8
y:aq=int32(*_u8(a,uint32(w)))
if aq!=0{h=v
goto d
}
T=v+1
if d!=T{v=T
w=w+16
goto y
}
i=S
c:V=i
z:if V==3{goto A
}
W=P
B:return W
l:aj=int32(*_u8(a,uint32(N)+8))
if aj!=8{goto w
}
goto m
d:ar=base.B2i32(uint32(d)<=uint32(h))
if uint32(d)<=uint32(h){goto C
}
x=2
D:if Q!=0{i=x
goto c
}
if uint32(d)<=uint32(h){i=x
goto c
}
as= *_i32(a,uint32(l1)+16)
at= *_i32(a,uint32(as+h<<5)+24)
if at!=0{goto E
}
U=2
F:i=U
goto c
x:if uint32(d)<=uint32(e){h=e
goto d
}
an= *_i32(a,uint32(l1)+16)
t=e
u=an+e<<5+8
G:ao=int32(*_u8(a,uint32(u)))
if ao!=0{h=t
goto d
}
R=t+1
if d!=R{t=R
u=u+32
goto G
}
V=3
goto z
C:x=3
goto D
E:U=1
goto F
A:W= -1
goto B
}
func Fn8226(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,c,f,k,d,l,n,o,p,q,r,g int32
var s,t,u,e int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(c-8))
if f!=0{goto d
}
r= *_i32(a,uint32(c-24))
u=int64(*_i32(a,uint32(r)+8))
e=u
b:if e==0{goto e
}
g=2
f: *_i32(a,uint32(l1)+8)=g
g:m.G0=b+16
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto g
}
a:return
d:k= *_i32(a,uint32(c)+16)
d=0
Fn12023(m,f,c,k,b,d,d,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+8))
switch n{case 0:e=0
goto b
default:case 4:goto h
}
t=Fn13641(m,b,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13803(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=t
goto b
h:s= *_i64(a,uint32(b))
Fn13803(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=s
goto b
e:g=3
goto f
}
func Fn8228(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,c,d,e,n,o,p,f int32
var g int64
_=o
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
j=Fn11538(m,i,8805266,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
g= *_i64(a,uint32(b)+8)
l= *_i32(a,uint32(l0)+16)
c=l-12
d= *_i32(a,uint32(c))
e=d&4
if e==0{goto c
}
if base.I64_extend_i32_u(d&2)==g&2{goto c
}
n= *(*int32)(unsafe.Add(a,_consts[82]))
o=Fn11970(m,n,8751030,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
a:return
c:f=base.I32_wrap_i64(g)&3|e
*_i32(a,uint32(c))=f
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
goto b
}
func Fn8294(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,j,b,k,l,d,e,f,n,o,p,g,q,h,r int32
var s int32
_=o
i= *_i32(a,uint32(l0)+28)
if i!=1{goto b
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l-16))
e= *_i32(a,uint32(d)+20)
if e&1!=0{goto c
}
if e&2==0{goto d
}
f=9478948
e:n= *(*int32)(unsafe.Add(a,_consts[82]))
o=Fn11970(m,n,f,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:c=1
Fn11502(m,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:g=l0+48
q=int32(*_u8(a,uint32(l0)+57))
if q!=0{goto f
}
g:Fn8295(m,d,g,l0+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
c:f=9477748
goto e
f:h= *_i32(a,uint32(g))
r= *_i32(a,uint32(h))
*_i32(a,uint32(h))=r+1
goto g
}
func Fn8310(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,i,b,j,d,g,k,l,n,o,p,q,r,s,t,u int32
var c int32
var v,w,e,h int64
_=n
f=0
i=m.G0
b=i-16
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[24]))
if j!=0{c=f
goto a
}
if l2==0{goto c
}
d= *_i32(a,uint32(l2))
g=d-8
k= *_i32(a,uint32(g))
if k==0{goto c
}
l= *_i32(a,uint32(d)+16)
n=Fn13433(m,d,l,g,8914091,7,b,2,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[24]))
if p!=0{c=f
goto a
}
q=int32(*_u8(a,uint32(b)+8))
if q==4{goto d
}
w=Fn13641(m,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=w
e:h=0
Fn13803(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=base.B2i32(h<e)-base.B2i32(e<h)
a:m.G0=b+16
return c
c:t=Fn13685(m,l0,l1)
a=m.M
u=m.ExcPending
if u==0{c=t
goto a
}
b:return 0
d:v= *_i64(a,uint32(b))
e=v
goto e
}
func Fn8313(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,i,b,j,d,g,k,l,n,o,p,q,r,s,t,u int32
var c int32
var v,w,e,h int64
_=n
f=0
i=m.G0
b=i-16
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[24]))
if j!=0{c=f
goto a
}
if l2==0{goto c
}
d= *_i32(a,uint32(l2))
g=d-8
k= *_i32(a,uint32(g))
if k==0{goto c
}
l= *_i32(a,uint32(d)+16)
n=Fn13433(m,d,l,g,8914091,7,b,2,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[24]))
if p!=0{c=f
goto a
}
q=int32(*_u8(a,uint32(b)+8))
if q==4{goto d
}
w=Fn13641(m,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=w
e:h=0
Fn13803(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=base.B2i32(h<e)-base.B2i32(e<h)
a:m.G0=b+16
return c
c:t=Fn13685(m,l1,l0)
a=m.M
u=m.ExcPending
if u==0{c=t
goto a
}
b:return 0
d:v= *_i64(a,uint32(b))
e=v
goto e
}
func Fn8347(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,s,c,t,u,v,w,x,k,y,d,b,z,l,A,i int32
var j,n,o,p,e,q,f,r,B,C,D,E,F,g int32
_,_=u,D
h=0
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l1)+284)
u=Fn13433(m,l2,l1,t,8640295,11,l0,h,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[24]))
if w!=0{g= -1
goto b
}
x=int32(*_u8(a,uint32(l0)+8))
if x==8{goto d
}
e:B= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c))=B
C= *(*int32)(unsafe.Add(a,_consts[83]))
D=Fn11991(m,C,0,8952412,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g= -1
b:m.G0=c+16
return g
a:return 0
d:k=0
y= *_i32(a,uint32(l0))
d= *_i32(a,uint32(y)+16)
b= *(*int32)(unsafe.Add(a,_consts[84]))
if d==b{g=k
goto b
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto f
}
p=d
g:e= *_i32(a,uint32(p)+8)
q=base.B2i32(e==b)
if e==b{f=q
goto c
}
if e!=0{p=e
goto g
}
f=q
c:r=f
h:if r!=0{g=k
goto b
}
goto e
f:l= *_i32(a,uint32(d)+312)
if l==0{goto i
}
A= *_i32(a,uint32(d)+328)
i=A
j=l-1
j:n= *_i32(a,uint32(i))
o=base.B2i32(n==b)
if n==b{f=o
goto c
}
if j!=0{i=i+4
j=j-1
goto j
}
f=o
goto c
i:r=0
goto h
}
func Fn8388(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,c,j,e,k,l,n,d,o,p,q,f,r int32
var s,t,u,v,w,x int32
_,_=o,u
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(c-56))
if j== -1{goto d
}
l= *_i32(a,uint32(c-128))
n= *_i32(a,uint32(c-112))
d=0
o=Fn13433(m,l,n,d,8761118,11,b,d,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+8))
if q==0{goto b
}
f=b+16
Fn11609(m,c-48,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+16)
u=Fn11548(m,l1,t,2,b,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn13803(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13803(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
d:e=0
Fn13876(m,e,9057933,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn8457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,l,n,D,f,o,p,q,g,E,r,h,s,b int32
var c,t,F,G,u,i,v,j,d,w,H,x,I,J,K,L int32
var e,y,N int32
var z,O,P,k,Q int64
_=O
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
l= *_i32(a,uint32(l0))
n=Fn13579(m,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if n!=0{e=n
goto a
}
f=0
o= *_i32(a,uint32(l-112))
if o==f{e=f
goto a
}
p=l-128
q=o+48
z= *_i64(a,uint32(l1)+8)
if z==0{goto g
}
k=z
h:g= *_i32(a,uint32(q)+16)
E= *_i32(a,uint32(q)+12)
r= *_i32(a,uint32(g+(E|base.I32_wrap_i64(k))<<2))
if r== -1{goto i
}
h=r+g
s= *_i32(a,uint32(h)+24)
if s==l1{j=h
goto d
}
b=h
c=s
j:Q= *_i64(a,uint32(b)+16)
if Q!=k{goto b
}
if c==0{goto b
}
t= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(l1)+16)
if t!=F{goto b
}
G=Fn37983(m,c+20,l1+20,t)
a=m.M
if G==0{j=b
goto d
}
b:u= *_i32(a,uint32(b)+12)
if u== -1{goto k
}
i=u+g
v= *_i32(a,uint32(i)+24)
if v!=l1{b=i
c=v
goto j
}
j=i
d:d=j
e:if d==0{goto l
}
K= *_i32(a,uint32(d))
L= *_i32(a,uint32(p))
*_i32(a,uint32(l0))=L
e=K
a:y=e
m:N=m.G0
m.G0=N+32
return y
f:base.Wasm_trap_unreachable()
for{}
c:return 0
g:O=Fn13772(m,l1)
a=m.M
P= *_i64(a,uint32(l1)+8)
k=P
goto h
i:d=0
goto e
k:d=0
goto e
l:w= *_i32(a,uint32(p))
H= *_i32(a,uint32(w)+20)
x= *_i32(a,uint32(H)+60)
if x==0{e=f
goto a
}
*_i32(a,uint32(l0))=w
I=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
y=I
goto m
}
func Fn8894(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,c,j,k,f,l,n,d,o,p,e,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(b))
if c==0{goto b
}
j= *_i32(a,uint32(c)+4)
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f= *_i32(a,uint32(b))
l=int32(*_u8(a,uint32(b)+4))
if l==1{goto e
}
Fn11415(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:d= *_i32(a,uint32(b)+8)
if d==0{goto c
}
o=int32(*_u8(a,uint32(b)+4))
if o==1{goto f
}
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c:e= *_i32(a,uint32(l0)+8)
q=int32(*_u8(a,uint32(e)+4))
if q==1{goto g
}
Fn11415(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn38023(m,f)
a=m.M
goto b
f:Fn38023(m,d)
a=m.M
goto c
g:Fn38023(m,e)
a=m.M
goto h
}
func Fn9027(m*base.Module,l0 int32){a:=m.M
var b,e,j,k,c,f,l,d,n,g,h,o,i,p,q,r int32
b= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=0
e= *_i32(a,uint32(b)+20)
if e!=0{goto c
}
d:Fn13313(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(l0)+80))
if q&1!=0{goto e
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
c:j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+16)
c=k
f=e
f:l=int32(*_u8(a,uint32(c+8)))
if l==0{goto b
}
d= *_i32(a,uint32(c))
n=1
*_u8(a,uint32(d)+33)=uint8(n)
g=0
*_i32(a,uint32(d)+48)=g
h= *_i32(a,uint32(d)+40)
if h==g{goto b
}
Fn9028(m,h,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:i=f-1
if i!=0{c=c+(32-j<<2&16)
f=i
goto f
}
goto d
a:return
e:Fn38023(m,b)
a=m.M
return
}
func Fn9229(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,e,o,f,b,g,p,h,i,j,k,q,r,s,c int32
var t,u,v,l,w,x,y,z int32
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto b
}
b=l0+48
g=9
p=int32(*_u8(a,uint32(l0)+56))
if p==g{goto c
}
h=1
i=b
j=g
k=14
d:Fn11503(m,j,h,0,k,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
c:r= *_i32(a,uint32(b))
s= *(*int32)(unsafe.Add(a,_consts[85]))
c=Fn13504(m,r,8658096,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=0{goto e
}
f:return
b:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{f=0
h=f
i=0
j=d
k=f
goto d
}
a:return
e:u=Fn11133(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto g
}
x= *_i32(a,uint32(b))
Fn13501(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn11134(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto f
g:l=0
Fn10898(m,l,2,8842732,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
}
func Fn9439(m*base.Module,l0 int32)int32{a:=m.M
var d,i,e,b,n,j,c,o,p,f,k,g int32
var l,h int64
d=0
if l0==d{g=d
goto a
}
i= *_i32(a,uint32(l0))
if i==0{g=d
goto a
}
e= *_i32(a,uint32(i)+8)
if e!=0{goto b
}
c:b=Fn11454(m,4096)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
j=0
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=0
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+4)
if o==j{goto e
}
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(p)+8)=b
f: *_i32(a,uint32(c)+8)=b
f=b
h=0
g: *_i64(a,uint32(f))=h+1
k=f+base.I32_wrap_i64(h)<<4
*_i64(a,uint32(k+24))=0
g=k+16
a:return g
b:l= *_i64(a,uint32(e))
if l<255{f=e
h=l
goto g
}
goto c
d:return 0
e: *_i32(a,uint32(c)+4)=b
goto f
}
func Fn9463(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,k,s,l,n,o,p,t int32
var b,u,q,v int32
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
a:u= *(*int32)(unsafe.Add(a,_consts[86]))
if b!=0{goto g
}
q=8
h:v= *_i32(a,uint32(u+q))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
return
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
g:q=140
goto h
}
func Fn9464(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,k,s,l,n,o,p,t int32
var b,u,q,v int32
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
a:u= *(*int32)(unsafe.Add(a,_consts[86]))
if b!=0{goto g
}
q=12
h:v= *_i32(a,uint32(u+q))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
return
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
g:q=144
goto h
}
func Fn9510(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,y,h,n,o,z,d,p,i,A int32
var q int32
var B,e,C,D,E,r,j,f,g,k,F,G,l,c int64
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+16
v=Fn11538(m,t,8805101,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto c
}
x= *_i32(a,uint32(b)+28)
y= *_i32(a,uint32(x))
h=y-8
n= *_i32(a,uint32(h))
if n==0{goto d
}
Fn14141(m,n)
a=m.M
d= *_i32(a,uint32(h))
B= *_i64(a,uint32(b)+16)
Fn14139(m,d,0,40)
a=m.M
e= -1
C= *_i64(a,uint32(d)+8)
if uint64(C)<40{c=e
goto a
}
D= *_i64(a,uint32(d)+16)
E=Fn14138(m,d)
a=m.M
if uint64(E)<uint64(D){c=e
goto a
}
r= *_i64(a,uint32(d)+16)
j= *_i64(a,uint32(d)+8)
if uint64(r)<=uint64(j){c=e
goto a
}
if uint64(r-j)<32{c=e
goto a
}
f=j
e:p=base.I32_wrap_i64(f)
Fn14139(m,d,p,24)
a=m.M
i=d+p
g= *_i64(a,uint32(i)+16)
if uint64(g)<32{c=e
goto a
}
k= *_i64(a,uint32(d)+16)
if uint64(k-f)<uint64(g){c=e
goto a
}
F= *_i64(a,uint32(i)+8)
if uint64(g-24)<uint64(F){c=e
goto a
}
G= *_i64(a,uint32(i))
if B!=G{goto f
}
c=f
a:A= *_i32(a,uint32(h))
Fn14142(m,A)
a=m.M
if 0<=c{goto g
}
q=2
h: *_i32(a,uint32(l1)+8)=q
c:m.G0=b+32
return
b:return
d:o=0
Fn13876(m,o,9023170,o)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto c
f:l=f+g
if uint64(k)<=uint64(l){c=e
goto a
}
if uint64(k-l)<32{c=e
goto a
}
f=l
goto e
g:q=3
goto h
}
func Fn9600(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,c,h,i,j,k,l,n,o,p,q,r,d,s int32
var t,u,v,w,b,x int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto e
}
g= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(g-4))
h= *_i32(a,uint32(c))
if h==0{goto c
}
i= *_i32(a,uint32(c)+4)
if i==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[88]))
k=Fn11960(m,j,4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
return
e:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:n= *_i32(a,uint32(c)+16)
if n==0{goto d
}
o= *_i32(a,uint32(c)+20)
if o==0{goto d
}
p= *(*int32)(unsafe.Add(a,_consts[88]))
q=Fn11960(m,p,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
goto b
d:d= *(*int32)(unsafe.Add(a,_consts[88]))
s= *_i32(a,uint32(c)+72)
if s!=0{goto f
}
v=Fn11960(m,d,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
goto b
f:t=Fn11960(m,d,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto b
}
func Fn9673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_=u
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c-4))
j= *_i32(a,uint32(c-8))
k= *_i32(a,uint32(j+l2<<3+20))
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,i,l3,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!= -1{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[89]))
if o!=0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[90]))
r=int32(*_u8(a,uint32(l2)+uint32(_consts[91])))
s= *_i32(a,uint32(q+r))
*_i32(a,uint32(b))=s
t= *(*int32)(unsafe.Add(a,_consts[92]))
u=Fn11991(m,t,0,9027084,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto a
}
b:return
e:Fn11491(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn9674(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,p,b,f,q,g,r,c,s,t,h,i,u,j,k,l int32
var n,v,d,w,o,x int32
e=0
p=m.G0
b=p-16
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto c
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto d
}
h=1
i=Fn11520(m,c,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{d=i
goto b
}
j=9
k=c
l=h
n=4
e:Fn11503(m,j,l,0,n,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f:m.G0=b+16
return
b: *_i32(a,uint32(b))=d
w= *_i32(a,uint32(d)+4)
if w&64!=0{goto g
}
o=262
h: *_i32(a,uint32(b)+8)=o
Fn9675(m,l0,l1,l2,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto f
c:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{j=f
k=e
l=e
n=0
goto e
}
a:return
d:t= *_i32(a,uint32(c))
d=t
goto b
g:o=6
goto h
}
func Fn9702(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,b,i,j,k,l,c,d,n,f,o,g,p,q int32
e=0
h=m.G0
b=h-16
m.G0=b
*_i64(a,uint32(b)+8)=0
i= *(*int32)(unsafe.Add(a,_consts[93]))
j=Fn4369(m,l0,l1,b+8,i,1,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
g=e
c:p= *(*int32)(unsafe.Add(a,_consts[93]))
Fn3790(m,b+8,p)
a=m.M
q=m.ExcPending
if q==0{m.G0=b+16
return g
}
a:return 0
b:l= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+12)
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e:o=0
*_u8(a,uint32(f+c))=uint8(o)
g=d
goto c
d:base.MemoryCopy(m,f,l,c)
goto e
}
func Fn9877(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,d,q,i,c,r,j,k,s,t,e,l,n,o int32
var f,u,v,p int32
if l1==0{goto a
}
g= -1
if l1!=1{goto b
}
o=l0
f=g
c:u=int32(*_u8(a,uint32(o)))
v= *_i32(a,uint32((u^f)&255<<2)+uint32(_consts[94]))
p=v^int32(uint32(f)>>8)
d:return p^ -1
a:return 0
b:b=l0
h=l1& -2
d=g
e:q=int32(*_u8(a,uint32(b)))
i=255
c=2
r= *_i32(a,uint32((q^d)&i<<(uint(c)%32))+uint32(_consts[94]))
j=8
k=r^int32(uint32(d)>>(uint(j)%32))
s=int32(*_u8(a,uint32(b+1)))
t= *_i32(a,uint32((k^s)&i<<(uint(c)%32))+uint32(_consts[94]))
e=t^int32(uint32(k)>>(uint(j)%32))
l=b+c
n=h-c
if n!=0{b=l
h=n
d=e
goto e
}
if l1&1==0{p=e
goto d
}
o=l
f=e
goto c
}
func Fn9942(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,j,k,g,b,l,h,i,e,f,n,o,p,q int32
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
d= *_i32(a,uint32(l0))
if d==0{goto a
}
if uint32(c-1)<uint32(l2+d){goto a
}
j= *_i32(a,uint32(l0)+8)
e=j
f=d
b:if l2!=0{goto c
}
d:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
p=0
*_u8(a,uint32(n+o+l2))=uint8(p)
q= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=q+l2
return
a:k= *_i32(a,uint32(l0)+8)
g=l2+1024
b=Fn38025(m,k,c+g)
a=m.M
*_i32(a,uint32(l0)+8)=b
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l+g
h= *_i32(a,uint32(l0))
if h!=0{e=b
f=h
goto b
}
i=0
*_u8(a,uint32(b))=uint8(i)
e=b
f=i
goto b
c:base.MemoryCopy(m,e+f,l1,l2)
goto d
}
func Fn10000(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,f,g,h,i,j,k,d int32
e=m.G0
a=e-192
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+32))=l0
*(*int32)(unsafe.Add(b,uint32(a)+36))=l1
c=Fn9949(m,8606821,a+32)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn14104(m,c,a+48)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
j= *(*int32)(unsafe.Add(b,uint32(a)+72))
if j&61440==16384{d=1
goto d
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
Fn9927(m,8,3,9229618,8400957,a+16)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
b:d=0
d:Fn38023(m,c)
b=m.M
m.G0=a+192
return d
a:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)))=c
Fn9927(m,8,10,9229396,8457163,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn10063(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,h,n,o,p,q,r,d,e,f,i,s,t int32
var c,u,v,w,x,y,z,A,g int32
_=z
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
h=2
n=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if n&4==0{g=h
goto b
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if o&1==0{g=h
goto b
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
q=Fn11538(m,p,8391991,b)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q== -1{goto e
}
d=0
e= *(*int32)(unsafe.Add(a,_consts[97]))
if e==0{c=d
goto a
}
f= *_i32(a,uint32(e)+4)
if uint32(f)<=uint32(d){c=d
goto a
}
i=f+ -1
if uint32(f)<=uint32(i){c=d
goto a
}
s= *_i32(a,uint32(e)+12)
t= *_i32(a,uint32(e)+8)
c=s+t*i
a:u= *_i32(a,uint32(c)+72)
v= *_i32(a,uint32(c)+68)
w= *_i32(a,uint32(b)+12)
x= *(*int32)(unsafe.Add(a,_consts[98]))
y= *_i32(a,uint32(x)+36)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,28082012,u,v,w)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
g=3
b: *_i32(a,uint32(l1)+8)=g
e:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn10177(m*base.Module,l0 int32){a:=m.M
var b,d,h,e,i,c,f,j,g,k int32
b= *_i32(a,uint32(l0)+144)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+140)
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
a: *_i32(a,uint32(l0)+144)=0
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
b: *_i32(a,uint32(l0)+140)=0
goto g
i:Fn38023(m,c)
a=m.M
goto b
}
func Fn10276(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,d,e,f,b,c,o,g,h,p,i,q,r int32
var s,t,u,v,w int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+36)
if n!=0{goto c
}
d:w=m.G0
m.G0=w+32
return
b:base.Wasm_trap_unreachable()
for{}
c:if l1==0{goto e
}
d=Fn37997(m,l1)
a=m.M
e=0
if e<d{goto f
}
f=e
g:b=f
h:c=Fn11462(m,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c))=757932348
g=c+4
if b!=0{goto i
}
j:h=b+7
p=0
*_u8(a,uint32(c+h))=uint8(p)
i=b+g
q=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
*_u8(a,uint32(i)+2)=uint8(q)
r=int32(*(*uint16)(unsafe.Add(a,_consts[100])))
*_u16(a,uint32(i))=uint16(r)
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+36)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,s,c,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
e:b=0
goto h
f:f=d
goto g
a:return
i:base.MemoryCopy(m,g,l1,b)
goto j
}
func Fn10453(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,d,g,h,i,j,k int32
c=m.G0
b=c+ -64
m.G0=b
Fn9005(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+52)=9066992
*_i32(a,uint32(b)+48)=8693309
Fn9007(m,2,c+-16)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=9396249
g=Fn37990(m,d,d)
a=m.M
if g!=0{goto c
}
*_i32(a,uint32(b)+4)=9396249
*_i32(a,uint32(b))=8741318
Fn9007(m,2,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:Fn9008(m)
a=m.M
k=m.ExcPending
if k==0{m.G0=b- -64
return
}
a:return
c: *_i32(a,uint32(b)+36)=9396249
*_i32(a,uint32(b)+32)=8741084
Fn9007(m,2,c+-32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+20)=9396249
*_i32(a,uint32(b)+16)=8740912
Fn9007(m,2,c+-48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn10491(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,d,k,l,n,e,o int32
f=m.G0
b=f-32
m.G0=b
*_i64(a,uint32(b)+16)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+16
h=Fn11538(m,g,8784366,b)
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
b:m.G0=b+32
return
a:return
e:l= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(b)+16)
if n&8!=0{goto f
}
e=24
g:o= *_i32(a,uint32(d+e))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(base.B2i32(l&o!=0))
goto b
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f:e=20
goto g
}
func Fn10538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,l,n,o,p,b,h,i,j,q,d,e,r,k int32
var s int64
c=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if c!=0{goto b
}
f=1
c:g=f+l1
if l2!=0{goto d
}
o=Fn11462(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
b=o
f:if b!=0{goto g
}
h=0
h:if c!=0{goto i
}
i=0
j:j=i+b
if l1!=0{goto k
}
l:if c==0{goto a
}
*_i32(a,uint32(b))=l1
q=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if q!=1{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[103]))
if d==0{goto a
}
if l2!=0{goto m
}
e=85
n:r= *_i32(a,uint32(d))
if e==r{goto a
}
k=d+e<<3
s= *_i64(a,uint32(k)+8)
*_i64(a,uint32(k)+8)=s+1
a:return j
b:f=9
goto c
d:l=Fn11413(m,g)
a=m.M
n=m.ExcPending
if n==0{b=l
goto f
}
e:return 0
g:h=8
goto h
i:i=h
goto j
k:base.MemoryCopy(m,j,l0,l1)
goto l
m:e=86
goto n
}
func Fn10555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,b,c,j,k,l,n,o,p,q,d,r,s int32
var t,u,v,w,e int32
f=l1
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(c)+76)
k= *_i32(a,uint32(c)+72)
*_u16(a,uint32(b)+14)=uint16(f)
l= *_i32(a,uint32(l0)+136)
n= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(l0)+788)
p= *_i32(a,uint32(l0)+864)
q= *_i32(a,uint32(p)+180)
d=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,27,b+14,2,0,l0+700,l,n,o,q,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto c
}
e=d
d:m.G0=b+16
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+136)
u= *_i32(a,uint32(l0)+88)
v=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,s,5,0,27,1,t,u,l0+128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
goto d
}
func Fn10561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,b,c,j,k,l,n,o,p,q,d,r,s int32
var t,u,v,w,e int32
f=l1
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(c)+76)
k= *_i32(a,uint32(c)+72)
*_u8(a,uint32(b)+15)=uint8(f)
l= *_i32(a,uint32(l0)+136)
n= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(l0)+788)
p= *_i32(a,uint32(l0)+864)
q= *_i32(a,uint32(p)+180)
d=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,7,b+15,1,0,l0+700,l,n,o,q,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto c
}
e=d
d:m.G0=b+16
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+136)
u= *_i32(a,uint32(l0)+88)
v=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,s,4,0,7,1,t,u,l0+128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
goto d
}
func Fn10603(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,h,i,j,k,c,e,l,n,o,p,q,f,r int32
var s int64
_=l
d= *_i32(a,uint32(l0)+788)
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(d))
i=Fn13257(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=i
k= *_i32(a,uint32(d))
if k!=0{goto c
}
b:m.G0=b+48
return
a:return
c:c=0
e=0
d:s= *_i64(a,uint32(c+d+8))
*_i64(a,uint32(b))=s
l=Fn11088(m,b+16,25,8442292,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(c)+uint32(_consts[104]))
p= *_i32(a,uint32(c)+uint32(_consts[105]))
Fn11555(m,l1,o,p,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=e+1
r= *_i32(a,uint32(d))
if uint32(f)<uint32(r){c=c+8
e=f
goto d
}
goto b
goto b
}
func Fn10637(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,o,f,g,h,i,p,q,j,d,b,r,s,t,u,v int32
var c,k,w,l,n int32
e= *_i32(a,uint32(l0)+724)
o= *_i32(a,uint32(e))
f=o|l1
g=f|696965
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0))
if i!=0{goto c
}
d=g
d:if h==0{c=d
goto b
}
b= *_i32(a,uint32(h))
r= *_i32(a,uint32(b)+24)
if r!=0{goto a
}
s= *_i32(a,uint32(b)+28)
if s!=0{goto a
}
t= *_i32(a,uint32(b)+32)
if t!=0{goto a
}
u= *_i32(a,uint32(b)+36)
if u!=0{goto a
}
v= *_i32(a,uint32(b)+40)
if v==0{c=d
goto b
}
a:c=d|2048
b:k= *_i32(a,uint32(e)+24)
if k!=0{goto e
}
n=c
f:return n
c:p= *_i32(a,uint32(i)+8)
q=int32(*_u8(a,uint32(p)+8))
if q&1!=0{goto g
}
j=g
h:d=j
goto d
g:j=f|696997
goto h
e:w= *_i32(a,uint32(k)+24)
if w!=0{goto i
}
l=c
j:n=l
goto f
i:l=c|1048576
goto j
}
func Fn10660(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,k,l,b,n,o,p,c,q,r,d,s int32
var t,u,v,e,w int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *(*int32)(unsafe.Add(a,_consts[106]))
j= *_i32(a,uint32(l0))
if j==0{goto b
}
k=int32(*_u8(a,uint32(l0)+4))
l= *(*int32)(unsafe.Add(a,_consts[107]))
b=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,1,i<<2+12,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto b
}
o=int32(*_u8(a,uint32(l0)+4))
*_u8(a,uint32(b)+4)=uint8(o)
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=p
c= *_i32(a,uint32(l0))
q= *_i32(a,uint32(c)+864)
r= *_i32(a,uint32(q)+164)
d=m.T0[r].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=d
if d!=0{goto d
}
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(t)+8)
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:e=0
e:w=m.G0
m.G0=w+32
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=b
goto e
}
func Fn10663(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,h,i,j,e,f,k,b,l,d,n,o,p,q,r int32
var s,t int32
c=l0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[106]))
e=j<<2
f=(e+12)& -8
k= *(*int32)(unsafe.Add(a,_consts[107]))
b=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,1,f+e+128,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto d
}
b:t=m.G0
m.G0=t+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_u8(a,uint32(b)+4)=uint8(c)
d=b+f
*_u8(a,uint32(d)+53)=uint8(c)
*_i32(a,uint32(b))=d
n= *(*int32)(unsafe.Add(a,_consts[108]))
o=m.T0[n].(func(*base.Module)int32)(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.MemoryCopy(m,d+56,o,int32(72))
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+56)
m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn10758(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,d,k,c,e,l,n,f,o,p,g,q,r int32
var s,t,u,v,w int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
d= *_i32(a,uint32(b)+44)
if d!=0{goto d
}
e:t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+164)
m.T0[u].(func(*base.Module,int32))(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w=m.G0
m.G0=w+32
return
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(b)+36)
if k!=0{goto f
}
g=d
g:q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+136)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+44)=0
goto e
f:c=0
e=0
h:l= *_i32(a,uint32(b)+44)
Fn13803(m,l+c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=e+1
o= *_i32(a,uint32(b)+36)
if uint32(f)<uint32(o){c=c+24
e=f
goto h
}
p= *_i32(a,uint32(b)+44)
g=p
goto g
a:return
}
func Fn10914(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,d,f,i,j,k,l,n,e,o,p,g,q,r,c int32
_=l
b=0
*_i32(a,uint32(l1))=l0
h=m.G0
d=h-16
m.G0=d
*_i32(a,uint32(d)+12)=b
f=Fn11241(m,l0+20,9137603,65705,l1,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if f==0{c=b
goto a
}
j=Fn11115(m,f,-1073741824,d+12,8)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
r= *_i32(a,uint32(d)+12)
c=r
a:m.G0=d+16
return c
b:return 0
c:l=Fn11207(m,f,3)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l1==0{c=b
goto a
}
e= *_i32(a,uint32(l1))
if e==0{c=b
goto a
}
o=int32(*_u8(a,uint32(e)+4))
if o&64!=0{c=b
goto a
}
p= *_i32(a,uint32(e))
g=p-1
*_i32(a,uint32(e))=g
if g!=0{c=b
goto a
}
Fn11415(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=b
goto a
}
func Fn10993(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,b,j,c,k,e,l,n,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[109]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
c:return
b:b= *_i32(a,uint32(d)+24)
if b!=0{goto d
}
n= *(*int32)(unsafe.Add(a,_consts[61]))
f=n
g=6
e: *_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1))=f
return
d:j= *_i32(a,uint32(d)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto f
}
g:l=0
*_u8(a,uint32(b+e))=uint8(l)
f=c
g=262
goto e
f:base.MemoryCopy(m,e,j,b)
goto g
}
func Fn11157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,g,h,f,d,l,n,e,o,i,p,b,q,r,j int32
var s,t int32
c=Fn11470(m,1,40)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=0
*_i32(a,uint32(c)+24)=g
*_i32(a,uint32(c)+8)=l0
*_i32(a,uint32(c)+4)=l1
if l0==4{goto b
}
h=9140521
c:if l0==1{goto d
}
f=h
e:d=Fn11205(m,23672896,c,g,f)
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
*_i32(a,uint32(e)+8)=l0
i=0
*_i32(a,uint32(e)+4)=i
p= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(e))=p
b=Fn11205(m,23672860,e,i,f)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(c))=b
r= *_i32(a,uint32(b)+100)
j=r|2
*_i32(a,uint32(b)+100)=j
*_i32(a,uint32(b)+156)=d
s=int32(*_u16(a,uint32(b)+80))
t=s|16
*_u16(a,uint32(b)+80)=uint16(t)
*_i32(a,uint32(b)+100)=j|128
return d
}
a:return 0
b:h=9140529
goto c
d:f=9137603
goto e
}
func Fn11159(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,c,e,f,g,h,q,i,d,j,k,r,l,n,o int32
p=int32(*_u8(a,uint32(l0)))
switch p-97{case 0:goto c
default:o= -1
case 2:goto d
case 17:c=0
e=1
goto b
case 22:goto e
case 23:goto f
}
g:return o
b:if e!=0{goto h
}
f=c|268435456
i:g=43
h=Fn37989(m,l0,g)
a=m.M
q=int32(*_u8(a,uint32(h)))
if q==g{goto j
}
i=0
k:if i!=0{goto l
}
d=f
m:j=110
k=Fn37989(m,l0,j)
a=m.M
r=int32(*_u8(a,uint32(k)))
if r==j{goto n
}
l=0
o:if l!=0{goto p
}
n=d
q: *_i32(a,uint32(l1))=n
o=0
goto g
a:c=b
e=0
goto b
d:b=4096
goto a
f:b=20480
goto a
c:b=4097
goto a
e:b=36864
goto a
h:f=67108864
goto i
j:i=h
goto k
l:d=c|335544320
goto m
n:l=k
goto o
p:n=d|4
goto q
}
func Fn11338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,r,b,s,t,c,u,d,h,v,i,w,x,y,e int32
var z,A,f,B,g,j,C,D,k,E,l,F,n,G,o,H int32
p=m.G0
q=m.G4
if p-q<65536{goto b
}
r=m.G0
m.G0=r-32
b=l0+l3<<2
s= *_i32(a,uint32(b))
if s== -1{goto c
}
d:H=m.G0
m.G0=H+32
return
b:base.Wasm_trap_unreachable()
for{}
c:t= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b))= -2
c=t+l3*56
u= *_i32(a,uint32(c)+16)
if u!=0{goto e
}
f:o= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=o+1
*_i32(a,uint32(b))=o
goto d
e:d=0
h=0
g:v= *_i32(a,uint32(c))
i= *_i32(a,uint32(v+d))
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
m.G0=y-32
e=l0+i<<2
z= *_i32(a,uint32(e))
if z== -1{goto i
}
j:F=m.G0
m.G0=F+32
n=h+1
G= *_i32(a,uint32(c)+16)
if uint32(n)<uint32(G){d=d+4
h=n
goto g
}
goto f
h:base.Wasm_trap_unreachable()
for{}
i:A= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(e))= -2
f=A+i*56
B= *_i32(a,uint32(f)+16)
if B!=0{goto k
}
a:l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+1
*_i32(a,uint32(e))=l
goto j
k:g=0
j=0
l:C= *_i32(a,uint32(f))
D= *_i32(a,uint32(C+g))
Fn11338(m,l0,l1,l2,D)
a=m.M
k=j+1
E= *_i32(a,uint32(f)+16)
if uint32(k)<uint32(E){g=g+4
j=k
goto l
}
goto a
goto a
}
func Fn11488(m*base.Module)int32{a:=m.M
var c,b,j,k,l,n,o,p,d,e,f,g,h,q,r,i int32
c=0
b= *(*int32)(unsafe.Add(a,_consts[86]))
j= *_i32(a,uint32(b))
if j!=0{goto b
}
d=c
e=c
f=c
g=c
h=c
c: *_i32(a,uint32(b))=0
q=Fn11416(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
if e!=0{goto a
}
if d!=0{goto a
}
if f==0{i=c
goto e
}
a: *_i32(a,uint32(b)+232)=h
*_i32(a,uint32(b)+228)=g
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+220)=d
*_i32(a,uint32(b)+216)=f
i=1
e: *_i32(a,uint32(b))=i
return q
b:k= *_i32(a,uint32(b)+232)
l= *_i32(a,uint32(b)+228)
n= *_i32(a,uint32(b)+224)
o= *_i32(a,uint32(b)+216)
p= *_i32(a,uint32(b)+220)
d=p
e=n
f=o
g=l
h=k
goto c
d:return 0
}
func Fn11575(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,c,b,i,d,e,f,j,k,l,n,o,p,g,q int32
_=l
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+8)=1
b=Fn11462(m,(l2+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if l2!=0{goto c
}
d:e=0
*_u8(a,uint32(l2+d))=uint8(e)
f= *_i32(a,uint32(l0))
j= *_i32(a,uint32(f)+20)
k= *_i32(a,uint32(j)+24)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,b,c,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(b)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(b))
g=p-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=c+16
return
a:return
c:base.MemoryCopy(m,d,l1,l2)
goto d
}
func Fn11621(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,c,j,f,d,k,g,h,l,e,n,o int32
_=n
i=m.G0
b=i-16
m.G0=b
c=Fn11462(m,(l2+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(c)+16)=l2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if l2!=0{goto c
}
d:d=0
*_u8(a,uint32(l2+f))=uint8(d)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
k= *(*int32)(unsafe.Add(a,_consts[110]))
g= *_i32(a,uint32(k)+32)
if g==d{e=d
goto a
}
h= *_i32(a,uint32(g)+12)
if h==0{e=d
goto a
}
l= *_i32(a,uint32(h)+4)
e=int32(uint32(l)>>31)
a:n=Fn11612(m,l0,b,e)
a=m.M
o=m.ExcPending
if o==0{m.G0=b+16
return
}
b:return
c:base.MemoryCopy(m,f,l1,l2)
goto d
}
func Fn11633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,b,h,c,d,i,j,k,l,n,e,o int32
_=f
f=28089396
g= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=l0
b=Fn11462(m,(l3+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=b+20
if l3!=0{goto c
}
d:d=0
*_u8(a,uint32(l3+c))=uint8(d)
i= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(i)+44)
m.T0[j].(func(*base.Module,int32,int32,int32))(m,l1,b,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto b
}
n= *_i32(a,uint32(b))
e=n-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[111]))=g
return
a:return
c:base.MemoryCopy(m,c,l2,l3)
goto d
}
func Fn11707(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,x,b,o,y,c,z,A,p,d,e,f,B,q,g,h int32
var i,r,s,t,j,u,k,v,w,l int32
n= *_i32(a,uint32(l0)+20)
if n!=0{goto d
}
e:l=0
b:return l
d:x= *_i32(a,uint32(l0)+16)
b=x
o=n<<4
f:y=int32(*_u8(a,uint32(b+8)))
if y==0{goto a
}
c= *_i32(a,uint32(b))
if c==l1{goto a
}
z= *_i32(a,uint32(c)+20)
A= *_i32(a,uint32(l1)+20)
if z!=A{goto a
}
p=1
d= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(l1)+4)
if d==e{l=p
goto b
}
f= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(e)+16)
if f!=B{goto a
}
q=20
g=0
if f==g{k=g
goto c
}
h=d+q
i=e+q
r=f
g:s=int32(*_u8(a,uint32(h)))
t=int32(*_u8(a,uint32(i)))
if s==t{goto h
}
k=s-t
c:if k==0{l=p
goto b
}
a:v=16
w=o-v
if w!=0{b=b+v
o=w
goto f
}
goto e
h:j=1
u=r-j
if u!=0{h=h+j
i=i+j
r=u
goto g
}
k=g
goto c
}
func Fn11971(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var e,b,f,c,g,h,i,d,j,k,l,n,o,p,q,r int32
var s,t,u int32
_=g
e=m.G0
b=e-32
m.G0=b
f= *(*int32)(unsafe.Add(a,_consts[112]))
if l0!=0{goto c
}
c=f
d:g=Fn11547(m,b+16,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l1!=0{goto e
}
f:if l2!=0{goto g
}
b:s= *_i32(a,uint32(b)+16)
Fn11965(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+16)
m.G0=b+32
return u
c:c=l0
goto d
a:return 0
e: *_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+4)
if i&64!=0{goto h
}
d=262
i: *_i32(a,uint32(b)+8)=d
j= *_i32(a,uint32(b)+16)
k= *(*int32)(unsafe.Add(a,_consts[90]))
l= *_i32(a,uint32(k)+112)
Fn11630(m,c,j,l,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
h:d=6
goto i
g: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l2
o= *_i32(a,uint32(b)+16)
p= *(*int32)(unsafe.Add(a,_consts[90]))
q= *_i32(a,uint32(p)+108)
Fn11630(m,c,o,q,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn12016(m*base.Module)int32{a:=m.M
var f,g,b,d,k,h,c,l,n,o,p,q,i,r,s,e int32
var j int64
f=0
j= *(*int64)(unsafe.Add(a,_consts[113]))
if j!= -1{return base.I32_wrap_i64(j)
}
g= *(*int32)(unsafe.Add(a,_consts[110]))
if g==0{e=f
goto b
}
b=g
c:d= *_i32(a,uint32(b)+12)
if d!=0{goto d
}
e:h= *_i32(a,uint32(b)+32)
if h!=0{b=h
goto c
}
e=f
b:return e
f:c= *_i32(a,uint32(b))
if c==0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[24]))
if o==0{goto a
}
p=int32(*_u8(a,uint32(c)+24))
if p!=149{goto a
}
q= *_i32(a,uint32(c)+20)
if q!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[114]))
if i==0{goto a
}
r= *_i32(a,uint32(i)+20)
return r
d:k=int32(*_u8(a,uint32(d)))
if k!=1{goto f
}
goto e
g:l= *_i32(a,uint32(d)+68)
n= *_i32(a,uint32(l)+20)
return n
a:s= *_i32(a,uint32(c)+20)
e=s
goto b
}
func Fn12071(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,c,d,l,e,n,f,o int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+24)
i=Fn12068(m,h,0,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto a
}
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=l1
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=c
if k&-256==2147483392{goto c
}
d=8192
d:Fn13870(m,d,9198612,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto a
}
n= *_i32(a,uint32(c))
f=n-1
*_i32(a,uint32(c))=f
if f!=0{goto a
}
if e&128!=0{goto e
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:m.G0=b+16
return
b:return
c:d=16384
goto d
e:Fn38023(m,c)
a=m.M
goto a
}
func Fn12377(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,l,b,n,o,p,f,g,h,q,e,i,r,c,s int32
var j int32
var t int64
k= *_i32(a,uint32(l1)+12)
d=l0+k
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n==0{goto b
}
f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto a
}
if f&255==10{goto c
}
e=b
d:i= *_i32(a,uint32(e))
r= *_i32(a,uint32(i))
*_i32(a,uint32(i))=r+1
c=e
a:t= *_i64(a,uint32(c))
s= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+8)=s
*_i64(a,uint32(d))=t
j=l1
e:return j+28
b: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(d)+8)=1
p= *_i32(a,uint32(l0))
j=p
goto e
}
return 0
c:g= *_i32(a,uint32(b))
h=g+8
q=int32(*_u8(a,uint32(g)+17))
if q==0{c=h
goto a
}
e=h
goto d
}
func Fn12404(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
l=k+1
if l<k{i=5
*_i32(a,uint32(b)+8)=i
c=4890909195324358656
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
r=Fn12403(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{return 0
}
return r
}
func Fn12483(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,i,j,k,l,b,n,o,d,e,p,f,q,g int32
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l1)+12)
b=Fn12109(m,l0+4,j,c+12,k+l)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
if b==0{o= *_i32(a,uint32(l0))
g=o
}else{d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(d))
p= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=e
if f&65280!=0{q= *_i32(a,uint32(e))
*_i32(a,uint32(e))=q+1
}else{}
g=l1+28
}
m.G0=c+16
return g
}
func Fn12747(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,b,h,i,e,j,f,k,l,n,o int32
var p int64
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+8)
Fn13870(m,8,8990128,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
d= *_i32(a,uint32(l1)+4)
b=Fn11437(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i64(a,uint32(b))=111669149697
p= *_i64(a,uint32(d))
i= *_i32(a,uint32(d)+8)
e=0
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=p
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=b
j=int32(*_u8(a,uint32(d)+9))
if j==e{goto b
}
f= *_i32(a,uint32(d))
k= *_i32(a,uint32(f))
*_i32(a,uint32(f))=k+1
b:Fn12748(m,l0,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn12476(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
a:return 0
}
func Fn12943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,h,d,i,j,k,l,n,e,o,p,q,r int32
var s,t,u int32
_=g
f= *_i32(a,uint32(l1)+4)
b=l0+f
c= *_i32(a,uint32(b)+12)
if c!= -1{goto a
}
o= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[24]))=o
*_i32(a,uint32(b))=0
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(q)+68)
s=base.I32_div_s(l1-r,int32(28))
t=Fn12896(m,l0,l1,p,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return t
a:g=27830836
h= *(*int32)(unsafe.Add(a,_consts[115]))
d=h-1
*(*int32)(unsafe.Add(a,_consts[115]))=d
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+68)
if d==0{goto c
}
d:k=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
if k==1{goto e
}
e=28
return j+c*e+e
c: *(*int32)(unsafe.Add(a,_consts[115]))=65536
m.Gophper.Yield(m)
a=m.M
goto d
e:l=Fn12112(m,l0,l1)
a=m.M
n=m.ExcPending
if n==0{return l
}
b:return 0
}
func Fn12996(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,c,p,q,f,r,s,e,t,u,i,j,v,k,l int32
var w,x,y,n,b,z,A,g,h,B int32
o=m.G0
d=o-16
m.G0=d
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
p=int32(*_u8(a,uint32(c)+8))
if p==8{goto c
}
i=int32(*_u8(a,uint32(c)+8))
if i==10{goto d
}
k=c
l=i
e:switch l&255-2{case 0:goto f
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
default:n=8793884
}
u:b=n
a: *_i32(a,uint32(d))=b
Fn13878(m,8753820,d)
a=m.M
z=m.ExcPending
if z!=0{goto v
}
A= *_i32(a,uint32(l1)+12)
g=l0+A
h=0
b: *_i32(a,uint32(g)+8)=h
B= *_i32(a,uint32(l0))
m.G0=d+16
return B+28
c:q= *_i32(a,uint32(l1)+12)
f=l0+q
r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+16)
e= *_i32(a,uint32(s)+4)
*_i32(a,uint32(f))=e
t=int32(*_u8(a,uint32(e)+4))
if t&64!=0{g=f
h=6
goto b
}
u= *_i32(a,uint32(e))
*_i32(a,uint32(e))=u+1
g=f
h=262
goto b
s:n=8787396
goto u
g:b=8879606
goto a
f:b=8905609
goto a
n:base.Wasm_trap_unreachable()
for{}
t:b=8524527
goto a
r:b=9023364
goto a
q:b=9017202
goto a
k:b=8423666
goto a
p:b=8952703
goto a
o:b=8952984
goto a
m:b=8987399
goto a
j:b=8850815
goto a
i:b=8524692
goto a
h:b=8482294
goto a
l:w= *_i32(a,uint32(k))
x= *_i32(a,uint32(w)+16)
y= *_i32(a,uint32(x)+4)
b=y+20
goto a
d:j= *_i32(a,uint32(c))
v=int32(*_u8(a,uint32(j)+16))
k=j+8
l=v
goto e
v:return 0
}
func Fn12998(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,c,h,i,j,k,l,d,n,o,b,p,q,e,r int32
var s int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(f)+12)
if g==0{goto a
}
Fn13870(m,8192,9041897,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l1)+12)
d=l0+l
n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(n)+12)
b= *_i32(a,uint32(o)+4)
*_i32(a,uint32(d))=b
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto c
}
q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=q+1
e=262
d: *_i32(a,uint32(d)+8)=e
r= *(*int32)(unsafe.Add(a,_consts[24]))
if r!=0{goto e
}
return l1+28
a:c=0
Fn13876(m,c,8548889,c)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+i)+8)=0
j= *_i32(a,uint32(l0))
return j
}
b:return 0
c:e=6
goto d
e:s= *_i32(a,uint32(l0))
return s
}
func Fn13242(m*base.Module,l0 int32){a:=m.M
var e,b,f,c,g,d,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
Fn13221(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+200)
if b==0{goto b
}
f=int32(*_u8(a,uint32(b)+6))
if f&64==0{goto b
}
c=b-48
g= *_i32(a,uint32(c))
d=g-1
*_i32(a,uint32(c))=d
if d==0{goto d
}
i= *_i32(a,uint32(b-44))
if i&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:Fn13803(m,l0+56)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13803(m,l0+72)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(l0)+96))
if n!=0{goto e
}
f:p= *_i32(a,uint32(l0)+140)
if 2<=uint32(p){goto g
}
c:Fn13600(m,l0)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
d:Fn13596(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
e:Fn13803(m,l0+88)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto f
g:q= *_i32(a,uint32(l0)+144)
Fn13313(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+144)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn13245(m*base.Module,l0 int32)int32{a:=m.M
var b,k,l,n,o,p,q,d,e,c,f,g,h,i,r,s int32
var t,u,j int32
_=s
b= *_i32(a,uint32(l0)+48)
k=int32(*_u8(a,uint32(b)+64))
if k!=0{goto a
}
l= *_i32(a,uint32(b)+48)
if l==0{goto a
}
n= *_i32(a,uint32(b)+136)
if n!=0{goto a
}
Fn13228(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=int32(*_u8(a,uint32(b)+204))
q=p|4
*_u8(a,uint32(b)+204)=uint8(q)
a:d= *_i32(a,uint32(b)+136)
if d==0{goto c
}
e= *_i32(a,uint32(b)+148)
if e==0{goto d
}
i=e
e:r= *_i32(a,uint32(i)+48)
if r!=0{goto c
}
s=Fn13227(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c:u= *_i32(a,uint32(b)+48)
if u!=0{goto f
}
j= -1
g:return j
b:return 0
d:c=d
h:f= *_i32(a,uint32(c)+136)
if f!=0{c=f
goto h
}
g= *_i32(a,uint32(c)+148)
if g!=0{goto i
}
j: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
i=c
goto e
i:h=0
*_i32(a,uint32(g)+148)=h
*_i32(a,uint32(c)+148)=h
goto j
f:j=0
goto g
}
func Fn13280(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,b,c,f,g,n,o,h,p,d,i,q,j,k int32
e= *(*int32)(unsafe.Add(a,_consts[117]))
if e!=0{goto a
}
b:return
a:l= *(*int32)(unsafe.Add(a,_consts[81]))
b=8
c=l
f=e
c:g=b+c
n= *_i32(a,uint32(g-8))
if l0==n{goto d
}
j=c
e:k=f-1
if k!=0{b=b+12
c=j
f=k
goto c
}
goto b
d:o= *_i32(a,uint32(g-4))
h=Fn13275(m,l1,o)
a=m.M
p=m.ExcPending
if p==0{d= *(*int32)(unsafe.Add(a,_consts[81]))
i=b+d
q= *_i32(a,uint32(i))
*_i32(a,uint32(d+h*12)+8)=q
*_i32(a,uint32(i))=h
j=d
goto e
}
return
}
func Fn13329(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,j,k,c,d,l,h,n,e,f,o,i,g int32
b= *_i32(a,uint32(l0)+20)
j=int32(*_u8(a,uint32(l0)+8))
if j&4!=0{goto c
}
if b!=0{goto d
}
*_i32(a,uint32(l1))=0
return
a: *_i32(a,uint32(l1))=g
return
b:g=b
goto a
d:n= *_i32(a,uint32(l0)+16)
e=0
f=n+8
e:o=int32(*_u8(a,uint32(f)))
if o!=0{g=e
goto a
}
i=e+1
if b!=i{e=i
f=f+32
goto e
}
goto b
f:k= *_i32(a,uint32(l0)+16)
c=0
d=k+8
g:l=int32(*_u8(a,uint32(d)))
if l!=0{g=c
goto a
}
h=c+1
if b!=h{c=h
d=d+16
goto g
}
goto b
c:if b!=0{goto f
}
*_i32(a,uint32(l1))=0
return
}
func Fn13427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,b,i,j,c,k,d,l,e,n,f int32
var g int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0))
g=Fn13419(m,l1,0,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
*_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=c
Fn13870(m,2,9204944,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d= *_i32(a,uint32(c)+4)
if d&64!=0{goto a
}
l= *_i32(a,uint32(c))
e=l-1
*_i32(a,uint32(c))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:if g<0{goto d
}
*_i64(a,uint32(l2+l3))=g
f=0
e:m.G0=b+16
return f
b:return 0
c:Fn38023(m,c)
a=m.M
goto a
d:f= -1
goto e
}
func Fn13448(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,d,c,e,l,n,o,p,f,q,r,s int32
var b,t,u,v,w int32
var x int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto e
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d)+48)
if c==0{goto f
}
n=int32(*_u8(a,uint32(d)+52))
if n!=0{b=c
goto c
}
o=1
*_u8(a,uint32(d)+52)=uint8(o)
p= *_i32(a,uint32(c)+64)
f= *_i32(a,uint32(p)+20)
if f==0{b=c
goto c
}
m.T0[f].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[24]))
if r!=0{goto a
}
s= *_i32(a,uint32(d)+48)
b=s
c:x= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=x+1
t= *_i32(a,uint32(b)+64)
u= *_i32(a,uint32(t)+16)
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:w=m.G0
m.G0=w+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
f:e=0
Fn13876(m,e,9022345,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn13449(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,c,b,e,n,o,p,q,f,r,s,t int32
var d,u,v,w,x,g,y int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(c)+48)
if b==0{goto f
}
o=int32(*_u8(a,uint32(c)+52))
if o!=0{d=b
goto c
}
p=1
*_u8(a,uint32(c)+52)=uint8(p)
q= *_i32(a,uint32(b)+64)
f= *_i32(a,uint32(q)+20)
if f==0{d=b
goto c
}
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[24]))
if s!=0{goto b
}
t= *_i32(a,uint32(c)+48)
d=t
c:u= *_i32(a,uint32(d)+64)
v= *_i32(a,uint32(u)+4)
w=m.T0[v].(func(*base.Module,int32)int32)(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
g=3
h: *_i32(a,uint32(l1)+8)=g
b:y=m.G0
m.G0=y+32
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
Fn13876(m,e,9022345,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
g:g=2
goto h
}
func Fn13484(m*base.Module)int32{a:=m.M
var d,i,b,j,k,e,l,n,c,f,o,g,p,q,r,s int32
var t,u,v,h int32
_,_,_=j,r,u
d=0
i=m.G0
b=i-288
m.G0=b
j=28094080
k= *(*int32)(unsafe.Add(a,_consts[118]))
if base.B2i32(k==d)==0{goto c
}
h=d
d:m.G0=b+288
return h
c:e= *(*int32)(unsafe.Add(a,_consts[118]))
if e<=0{goto e
}
l= *(*int32)(unsafe.Add(a,_consts[119]))
n= *(*int32)(unsafe.Add(a,_consts[120]))
c=l+n*(e-1)
f:f= *_i32(a,uint32(c)+4)
o=int32(*_i8(a,uint32(c)))
*_i32(a,uint32(b)+16)=o
g=Fn37958(m,b+32,256,9575499,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[121]))
if q!=f{goto g
}
b:t= *(*int32)(unsafe.Add(a,_consts[122]))
u=Fn11970(m,t,b+32,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= -1
goto d
e:c=0
goto f
a:return 0
g: *_i32(a,uint32(b))=f
r=Fn37958(m,b+32+g,256-g,9100818,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn13517(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,e,b,f,n,o,c,g,d,h,i,p,q,r int32
var s,t int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
e=l0
c:b= *_i32(a,uint32(e))
if b==0{goto d
}
f=b+8
n=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{e=b
goto c
}
c= *_i32(a,uint32(b)+4)
if c!=0{goto e
}
g=l0
f:d= *_i32(a,uint32(b))
*_i32(a,uint32(g))=d
if d!=0{goto g
}
h=l0
h: *_i32(a,uint32(h)+4)=c
i= *_i32(a,uint32(l0)+16)
if i!=0{goto i
}
j:q=int32(*_u8(a,uint32(l0)+20))
if q!=0{goto k
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
l:s= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=s-1
d:t=m.G0
m.G0=t+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
e:g=c
goto f
g:h=d
goto h
i:m.T0[i].(func(*base.Module,int32))(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto j
k:Fn38023(m,b)
a=m.M
goto l
}
func Fn13562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c,j,k,l,n,o int32
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=e+1
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=g
Fn13870(m,8192,9045022,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
c=i-1
*_i32(a,uint32(l0))=c
if c!=0{goto b
}
j= *_i32(a,uint32(l0)+16)
Fn13596(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[24]))
if l!=0{goto b
}
n= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=n
Fn13876(m,0,9200340,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+32
return base.B2i32(c!=0)
a:return 0
}
func Fn13758(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,d,b,h,i,j,k,e,c,l,n,o,p,f,q int32
switch l0{case 0:goto c
case 1:goto d
default:}
a:return
e:c=0
f:l= *(*int32)(unsafe.Add(a,_consts[123]))
n= *(*int32)(unsafe.Add(a,_consts[124]))
o=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,l+n*c,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o!=0{goto a
}
f=c+1
q= *(*int32)(unsafe.Add(a,_consts[125]))
if f<q{c=f
goto f
}
goto a
c:d= *(*int32)(unsafe.Add(a,_consts[125]))
if d<=0{goto a
}
b=d+1
g:h= *(*int32)(unsafe.Add(a,_consts[123]))
i= *(*int32)(unsafe.Add(a,_consts[124]))
j=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,h+i*(b-2),l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{goto a
}
e=b-1
if 2<=e{b=e
goto g
}
goto a
d:g= *(*int32)(unsafe.Add(a,_consts[125]))
if g<=0{goto a
}
goto e
b:return
}
func Fn13822(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,c,l,b,d,n,e,o,p,q,f,r,s,g,h int32
var i,t int32
j=28090392
k= *(*int32)(unsafe.Add(a,_consts[13]))
*(*int32)(unsafe.Add(a,_consts[14]))=k
c= *_i32(a,uint32(l0-36))
if c!=0{goto a
}
b:i= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=i
t= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(l2))=(t-i)>>4
return
a:l= *_i32(a,uint32(l0-40))
b=l
d=c<<5
c:n=int32(*_u8(a,uint32(b+8)))
if n!=0{goto d
}
e:g=32
h=d-g
if h!=0{b=b+g
d=h
goto c
}
goto b
d:e= *(*int32)(unsafe.Add(a,_consts[14]))
o= *(*int32)(unsafe.Add(a,_consts[15]))
if e==o{goto f
}
f=e
g: *_i32(a,uint32(f))=b
r= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(r)+8)=13
s= *(*int32)(unsafe.Add(a,_consts[14]))
*(*int32)(unsafe.Add(a,_consts[14]))=s+16
goto e
f:Fn13218(m,j)
a=m.M
p=m.ExcPending
if p==0{q= *(*int32)(unsafe.Add(a,_consts[14]))
f=q
goto g
}
return
}
func Fn13831(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,f,i,j,z,k,l,A,B,c,n,o int32
var C,D,p,E,q,F,r,s,d,G,t,g,h,u,H int32
var e,I,J int64
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
x=Fn11538(m,w,8391991,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
f= *_i32(a,uint32(b)+12)
i=int32(*_u8(a,uint32(f)+8))
if i==10{goto g
}
k=f
l=i
h:if l&255!=8{goto i
}
B= *_i32(a,uint32(l0)+16)
c=B-56
n= *_i32(a,uint32(k))
e=base.I64_extend_i32_u(int32(uint32(n)>>3))
o=0
C=int32(*_u8(a,uint32(c)+8))
if C&4!=0{goto j
}
q= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(q+(F|base.I32_wrap_i64(e))<<2))
if r== -1{g=o
goto c
}
s=r
k:d=s+q
J= *_i64(a,uint32(d)+16)
if J!=e{goto d
}
G= *_i32(a,uint32(d)+24)
if G!=0{goto d
}
h=d
e:if h==0{goto b
}
u=1
Fn13817(m,n,c|u,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
a:return
g:j= *_i32(a,uint32(f))
z=int32(*_u8(a,uint32(j)+16))
k=j+8
l=z
goto h
i:Fn13878(m,8521776,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
c:h=g
goto e
j:I=int64(*_u32(a,uint32(c)+20))
if uint64(e)<uint64(I){goto l
}
m:h=0
goto e
l:D= *_i32(a,uint32(c)+16)
p=D+base.I32_wrap_i64(e)<<4
E=int32(*_u8(a,uint32(p)+8))
if E!=0{g=p
goto c
}
goto m
f:g=o
goto c
d:t= *_i32(a,uint32(d)+12)
if t!= -1{s=t
goto k
}
goto f
goto f
}
func Fn14010(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,f,d,j,c,b,g,k,l,n,e,o,p,q,r,s int32
var t,u,v,w,h int32
_,_,_,_,_=k,p,r,t,v
i=m.G0
f=16
d=i-f
m.G0=d
*_i32(a,uint32(d)+12)=l1
j=m.G0
c=j-f
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[126]))
g= *(*int32)(unsafe.Add(a,_consts[127]))
if g!=0{goto c
}
d:t=Fn38011(m,b,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn37942(m,10,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=16
m.G0=c+h
m.G0=d+h
return
c:k=Fn37943(m,g,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if n&1!=0{goto e
}
b:r=Fn37951(m,9614983,2,1,b)
a=m.M
s=m.ExcPending
if s==0{goto d
}
a:return
e:e=0
o=m.Gophper.Process_id(m,e,e,e)
a=m.M
*_i32(a,uint32(c))=o
p=Fn37939(m,b,9160673,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn14046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,fn,aL,fo,fp,bC,f,g,d,bD,bE,fq,V,fr,W,A int32
var aM,bF,bG,bH,fs,bI,bJ,bK,bL,bM,aN,bN,bO,bP,bQ,ft int32
var bR,aO,bS,e,fu,p,bT,aP,bU,fv,bV,X,B,bW,fw,aQ int32
var bX,bY,bZ,Y,fx,b0,b1,aR,b2,fy,b3,Z,C,b4,fz,aS int32
var b5,b6,b7,aa,fA,b8,b9,aT,ca,fB,cb,ab,D,cc,fC,aU int32
var cd,ce,cf,ac,fD,cg,ch,aV,ci,fE,cj,ad,E,ck,fF,aW int32
var cl,cm,cn,fG,co,fH,cp,n,r,aX,t,cq,cr,cs,ct,aY int32
var cu,cv,cw,aZ,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
var cJ,cK,cL,ae,af,a0,ag,a1,cM,cN,fI,a2,cO,cP,F,ah int32
var ai,a3,cQ,a4,cR,cS,cT,cU,cV,u,aj,cW,h,fJ,cX,fK int32
var cY,fL,cZ,fM,c0,fN,c1,fO,c2,fP,c3,fQ,fR,c4,c5,c6 int32
var j,c7,a5,c8,fS,c9,ak,G,da,fT,a6,db,dc,dd,al,fU int32
var de,df,a7,dg,fV,dh,am,H,di,fW,a8,dj,dk,dl,an,fX int32
var dm,dn,a9,do,fY,dp,ao,I,dq,fZ,ba,dr,ds,dt,ap,f0 int32
var du,dv,bb,dw,f1,dx,aq,J,dy,f2,bc,dz,dA,dB,f3,b int32
var v,k,f4,q,dC,bd,dD,f5,dE,ar,K,dF,f6,be,dG,dH int32
var dI,as,f7,dJ,dK,bf,dL,f8,dM,at,L,dN,f9,bg,dO,dP int32
var dQ,au,ga,dR,dS,bh,dT,gb,dU,av,N,dV,gc,bi,dW,dX int32
var dY,aw,gd,dZ,d0,bj,d1,ge,d2,ax,O,d3,gf,bk,d4,d5 int32
var d6,gg,d7,gh,d8,o,s,bl,w,d9,ea,eb,ec,bm,ed,ee int32
var ef,bn,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et int32
var eu,ay,az,bo,aA,bp,ev,ew,gi,bq,ex,ey,P,aB,aC,br int32
var ez,bs,eA,eB,eC,eD,eE,x,aD,eF,i,gj,eG,gk,eH,gl int32
var eI,gm,eJ,gn,eK,gp,eL,gq,eM,gr,gs,eN,eO,eP,l,eQ int32
var bt,eR,gt,eS,aE,Q,eT,gu,bu,eU,eV,eW,aF,gv,eX,eY int32
var bv,eZ,gw,e0,aG,R,e1,gx,bw,e2,e3,e4,aH,gy,e5,e6 int32
var bx,e7,gz,e8,aI,S,e9,gA,by,fa,fb,fc,aJ,gB,fd,fe int32
var bz,ff,gC,fg,aK,T,fh,gD,bA,fi,fj,fk,gE,c,y,U int32
var gF,bB,gG,gH,fl,fm int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fw,fz,fC,fF,fT,fW,fZ,f2,f6,f9,gc,gf,gu,gx,gA,gD
z= *_i32(a,uint32(l0))
if z!=0{goto t
}
u:if z!=0{goto v
}
w:return 0
i: *_u16(a,uint32(l1))=uint16(fm)
return 1
t:fn=Fn37992(m,z,9718121)
a=m.M
aL=fn+z
fo=int32(*_u8(a,uint32(aL)))
if fo!=0{goto x
}
bC=0
y: *_i32(a,uint32(l0))=bC
goto u
x:fp=0
*_u8(a,uint32(aL))=uint8(fp)
bC=aL+1
goto y
v:f=l1+8
g=l1+4
d=z
z:bD=47
bE=Fn37989(m,d,bD)
a=m.M
fq=int32(*_u8(a,uint32(bE)))
if fq==bD{goto A
}
V=0
B:if V!=0{goto C
}
D:U= *_i32(a,uint32(l0))
if U!=0{goto E
}
F:if U!=0{d=U
goto z
}
goto w
A:V=bE
goto B
C:fr=0
*_u8(a,uint32(V))=uint8(fr)
W=V+1
j:A=W+1
aM=int32(*_i8(a,uint32(W)))
bF=aM&255
if bF==32{W=A
goto j
}
if 4294967290<uint32(aM-14){W=A
goto j
}
bG=1
switch bF-43{case 0:bH=bG
goto k
default:case 2:goto G
}
bI=A-1
bJ=aM
bK=bG
H:bL=0
bM=bJ-48
if uint32(bM)<=9{goto I
}
aO=bL
J:if bK!=0{goto K
}
bS=aO
L: *_i32(a,uint32(l2))=bS
e=0
base.MemoryFill(m,l1,e,int32(128))
fu=m.G0
p=fu-16
switch e{case 0:goto M
case 1:goto N
default:}
*(*int32)(unsafe.Add(a,_consts[129]))=5
v= -1
c:if v==1{goto O
}
k=0
f4=m.G0
q=f4-16
switch int32(1){case 0:goto P
case 1:goto Q
default:}
*(*int32)(unsafe.Add(a,_consts[129]))=5
y= -1
d:if y==1{fm=2
goto i
}
goto D
k:fs=int32(*_i8(a,uint32(A)))
bI=A
bJ=fs
bK=bH
goto H
G:bH=0
goto k
I:aN=bI+1
bN=bM
bO=bL
R:bP=10
bQ=bO*bP-bN
ft=int32(*_i8(a,uint32(aN)))
bR=ft-48
if uint32(bR)<uint32(bP){aN=aN+1
bN=bR
bO=bQ
goto R
}
aO=bQ
goto J
K:bS=0-aO
goto L
a:v=b
goto c
N:co=int32(*_u8(a,uint32(d)))
if co==58{goto S
}
cp=d
T:n=0
r=cp
aX=co
t= -1
U:cq=0
if base.B2i32(aX&255==58)&base.B2i32(t<cq)==cq{goto V
}
aZ=1
cx=0
*_u16(a,uint32(p|n&7<<(uint(aZ)%32)))=uint16(cx)
cy=r+aZ
cz=int32(*_u8(a,uint32(r)+1))
if cz==cx{goto W
}
if n!=7{c4=cz
c5=cy
c6=n
goto l
}
X:v=0
goto c
M:bT=int32(*_i8(a,uint32(d)))
aP=bT-48
if 9<uint32(aP){b=e
goto a
}
bU=int32(*_i8(a,uint32(d)+1))
if 9<uint32(bU-48){goto Y
}
if bT==48{b=e
goto a
}
fv=int32(*_i8(a,uint32(d)+2))
bV=48
X=fv-bV
B=10
bW=aP*B+bU-bV
fw=base.B2i32(uint32(X)<uint32(B))
if uint32(X)<uint32(B){goto Z
}
aQ=bW
aa:if 255<uint32(aQ){b=e
goto a
}
if uint32(X)<uint32(B){goto ab
}
bX=2
ac:bY=aQ
bZ=bX
ad: *_u8(a,uint32(g))=uint8(bY)
Y=d+bZ
fx=int32(*_u8(a,uint32(Y)))
if fx!=46{b=e
goto a
}
b0=Y+1
b1=int32(*_i8(a,uint32(b0)))
aR=b1-48
if 9<uint32(aR){b=e
goto a
}
b2=int32(*_i8(a,uint32(Y)+2))
if 9<uint32(b2-48){goto ae
}
if b1==48{b=e
goto a
}
fy=int32(*_i8(a,uint32(Y)+3))
b3=48
Z=fy-b3
C=10
b4=aR*C+b2-b3
fz=base.B2i32(uint32(Z)<uint32(C))
if uint32(Z)<uint32(C){goto af
}
aS=b4
ag:if 255<uint32(aS){b=e
goto a
}
if uint32(Z)<uint32(C){goto ah
}
b5=2
ai:b6=aS
b7=b5
aj: *_u8(a,uint32(g)+1)=uint8(b6)
aa=b7+b0
fA=int32(*_u8(a,uint32(aa)))
if fA!=46{b=e
goto a
}
b8=aa+1
b9=int32(*_i8(a,uint32(b8)))
aT=b9-48
if 9<uint32(aT){b=e
goto a
}
ca=int32(*_i8(a,uint32(aa)+2))
if 9<uint32(ca-48){goto ak
}
if b9==48{b=e
goto a
}
fB=int32(*_i8(a,uint32(aa)+3))
cb=48
ab=fB-cb
D=10
cc=aT*D+ca-cb
fC=base.B2i32(uint32(ab)<uint32(D))
if uint32(ab)<uint32(D){goto al
}
aU=cc
am:if 255<uint32(aU){b=e
goto a
}
if uint32(ab)<uint32(D){goto an
}
cd=2
ao:ce=aU
cf=cd
ap: *_u8(a,uint32(g)+2)=uint8(ce)
ac=cf+b8
fD=int32(*_u8(a,uint32(ac)))
if fD!=46{b=e
goto a
}
cg=ac+1
ch=int32(*_i8(a,uint32(cg)))
aV=ch-48
if 9<uint32(aV){b=e
goto a
}
ci=int32(*_i8(a,uint32(ac)+2))
if uint32(ci-48)<=9{goto aq
}
cm=aV
cn=1
ar: *_u8(a,uint32(g)+3)=uint8(cm)
fG=int32(*_u8(a,uint32(cg+cn)))
v=base.B2i32(fG==0)
goto c
Y:bY=aP
bZ=1
goto ad
Z:aQ=X+bW*B
goto aa
ab:bX=3
goto ac
ae:b6=aR
b7=1
goto aj
af:aS=Z+b4*C
goto ag
ah:b5=3
goto ai
ak:ce=aT
cf=1
goto ap
al:aU=ab+cc*D
goto am
an:cd=3
goto ao
aq:if ch==48{b=e
goto a
}
fE=int32(*_i8(a,uint32(ac)+3))
cj=48
ad=fE-cj
E=10
ck=aV*E+ci-cj
fF=base.B2i32(uint32(ad)<uint32(E))
if uint32(ad)<uint32(E){goto as
}
aW=ck
at:if 255<uint32(aW){b=e
goto a
}
if uint32(ad)<uint32(E){goto au
}
cl=2
av:cm=aW
cn=cl
goto ar
as:aW=ad+ck*E
goto at
au:cl=3
goto av
S:fH=int32(*_u8(a,uint32(d)+1))
if fH==58{cp=d+1
goto T
}
v=0
goto c
aw:j=0
c7=int32(*_i8(a,uint32(u)))
a5=c7-48
if 9<uint32(a5){b=j
goto a
}
c8=int32(*_i8(a,uint32(u)+1))
if 9<uint32(c8-48){goto ax
}
if c7==48{b=j
goto a
}
fS=int32(*_i8(a,uint32(u)+2))
c9=48
ak=fS-c9
G=10
da=a5*G+c8-c9
fT=base.B2i32(uint32(ak)<uint32(G))
if uint32(ak)<uint32(G){goto ay
}
a6=da
az:if 255<uint32(a6){b=j
goto a
}
if uint32(ak)<uint32(G){goto aA
}
db=2
aB:dc=a6
dd=db
aC: *_u8(a,uint32(g)+12)=uint8(dc)
al=u+dd
fU=int32(*_u8(a,uint32(al)))
if fU!=46{b=j
goto a
}
de=al+1
df=int32(*_i8(a,uint32(de)))
a7=df-48
if 9<uint32(a7){b=j
goto a
}
dg=int32(*_i8(a,uint32(al)+2))
if 9<uint32(dg-48){goto aD
}
if df==48{b=j
goto a
}
fV=int32(*_i8(a,uint32(al)+3))
dh=48
am=fV-dh
H=10
di=a7*H+dg-dh
fW=base.B2i32(uint32(am)<uint32(H))
if uint32(am)<uint32(H){goto aE
}
a8=di
aF:if 255<uint32(a8){b=j
goto a
}
if uint32(am)<uint32(H){goto aG
}
dj=2
aH:dk=a8
dl=dj
aI: *_u8(a,uint32(g)+13)=uint8(dk)
an=dl+de
fX=int32(*_u8(a,uint32(an)))
if fX!=46{b=j
goto a
}
dm=an+1
dn=int32(*_i8(a,uint32(dm)))
a9=dn-48
if 9<uint32(a9){b=j
goto a
}
do=int32(*_i8(a,uint32(an)+2))
if 9<uint32(do-48){goto aJ
}
if dn==48{b=j
goto a
}
fY=int32(*_i8(a,uint32(an)+3))
dp=48
ao=fY-dp
I=10
dq=a9*I+do-dp
fZ=base.B2i32(uint32(ao)<uint32(I))
if uint32(ao)<uint32(I){goto aK
}
ba=dq
aL:if 255<uint32(ba){b=j
goto a
}
if uint32(ao)<uint32(I){goto aM
}
dr=2
aN:ds=ba
dt=dr
aO: *_u8(a,uint32(g)+14)=uint8(ds)
ap=dt+dm
f0=int32(*_u8(a,uint32(ap)))
if f0!=46{b=j
goto a
}
du=ap+1
dv=int32(*_i8(a,uint32(du)))
bb=dv-48
if 9<uint32(bb){b=j
goto a
}
dw=int32(*_i8(a,uint32(ap)+2))
if uint32(dw-48)<=9{goto aP
}
dA=bb
dB=1
aQ: *_u8(a,uint32(g)+15)=uint8(dA)
f3=int32(*_u8(a,uint32(du+dB)))
b=base.B2i32(f3==0)
goto a
l:n=n+1
r=c5
aX=c4
t=c6
goto U
aR:fR=int32(*_u8(a,uint32(a0)+1))
c4=fR
c5=a0+1
c6=t
goto l
e:cW=int32(*_u16(a,uint32(p)))
h=8
fJ=cW<<(uint(h)%32)|int32(uint32(cW)>>(uint(h)%32))
*_u16(a,uint32(g))=uint16(fJ)
cX=int32(*_u16(a,uint32(p)+2))
fK=cX<<(uint(h)%32)|int32(uint32(cX)>>(uint(h)%32))
*_u16(a,uint32(g)+2)=uint16(fK)
cY=int32(*_u16(a,uint32(p)+4))
fL=cY<<(uint(h)%32)|int32(uint32(cY)>>(uint(h)%32))
*_u16(a,uint32(g)+4)=uint16(fL)
cZ=int32(*_u16(a,uint32(p)+6))
fM=cZ<<(uint(h)%32)|int32(uint32(cZ)>>(uint(h)%32))
*_u16(a,uint32(g)+6)=uint16(fM)
c0=int32(*_u16(a,uint32(p)+8))
fN=c0<<(uint(h)%32)|int32(uint32(c0)>>(uint(h)%32))
*_u16(a,uint32(g)+8)=uint16(fN)
c1=int32(*_u16(a,uint32(p)+10))
fO=c1<<(uint(h)%32)|int32(uint32(c1)>>(uint(h)%32))
*_u16(a,uint32(g)+10)=uint16(fO)
c2=int32(*_u16(a,uint32(p)+12))
fP=c2<<(uint(h)%32)|int32(uint32(c2)>>(uint(h)%32))
*_u16(a,uint32(g)+12)=uint16(fP)
c3=int32(*_u16(a,uint32(p)+14))
fQ=c3<<(uint(h)%32)|int32(uint32(c3)>>(uint(h)%32))
*_u16(a,uint32(g)+14)=uint16(fQ)
if aj==0{goto aw
}
v=1
goto c
m:cQ=1
a4=p+a3<<(uint(cQ)%32)
cR=(F-a3)<<(uint(cQ)%32)+2
if cR!=0{goto aS
}
aT:if 6<F{u=ah
aj=ai
goto e
}
cS=1
cT=7-F
if cT<=cS{goto aU
}
cU=cT
aV:cV=cU<<1
if cV==0{u=ah
aj=ai
goto e
}
base.MemoryFill(m,a4,int32(0),cV)
u=ah
aj=ai
goto e
f: *_u16(a,uint32(p|n&7<<1))=uint16(ae)
a0=r+af
ag=int32(*_u8(a,uint32(a0)))
if ag==0{goto aW
}
a1=0
if n==7{b=a1
goto a
}
if ag==58{goto aR
}
if ag!=46{b=a1
goto a
}
if base.B2i32(t<0)&base.B2i32(uint32(n)<=5)!=0{b=a1
goto a
}
cM=1
cN=n+cM
fI=0
*_u16(a,uint32(p|cN&7<<(uint(cM)%32)))=uint16(fI)
a2=cN
n:cO=0
cP=base.B2i32(ag==cO)
if t<cO{u=r
aj=cP
goto e
}
F=a2
ah=r
ai=cP
a3=t
goto m
o:cB=4
cC=cA+aY<<(uint(cB)%32)
cD=int32(*_i8(a,uint32(r)+2))
cE=cD-48
if 10<=uint32(cE){goto aX
}
cG=cE
aY:cH=cC<<(uint(cB)%32)+cG
cI=int32(*_i8(a,uint32(r)+3))
cJ=cI-48
if 10<=uint32(cJ){goto aZ
}
cL=cJ
a0:ae=cH<<4+cL
af=4
goto f
a1:cA=cw-87
goto o
V:cr=base.I32_extend8_s(aX)
cs=cr-48
if 10<=uint32(cs){goto a2
}
aY=cs
a3:cu=int32(*_i8(a,uint32(r)+1))
cv=cu-48
if uint32(cv)<10{cA=cv
goto o
}
cw=cu|32
if uint32(cw-97)<=5{goto a1
}
ae=aY
af=1
goto f
a2:ct=cr|32
if 5<uint32(ct-97){goto X
}
aY=ct-87
goto a3
W:F=n
ah=cy
ai=aZ
a3=n
goto m
a4:ae=cH
af=3
goto f
a5:ae=cC
af=2
goto f
aX:cF=cD|32
if 5<uint32(cF-97){goto a5
}
cG=cF-87
goto aY
aZ:cK=cI|32
if 5<uint32(cK-97){goto a4
}
cL=cK-87
goto a0
aW:if 0<=t{a2=n
goto n
}
if n==7{a2=n
goto n
}
v=0
goto c
aS:base.MemoryCopy(m,a4-F<<1+14,a4,cR)
goto aT
aU:cU=cS
goto aV
ax:dc=a5
dd=1
goto aC
ay:a6=ak+da*G
goto az
aA:db=3
goto aB
aD:dk=a7
dl=1
goto aI
aE:a8=am+di*H
goto aF
aG:dj=3
goto aH
aJ:ds=a9
dt=1
goto aO
aK:ba=ao+dq*I
goto aL
aM:dr=3
goto aN
aP:if dv==48{b=j
goto a
}
f1=int32(*_i8(a,uint32(ap)+3))
dx=48
aq=f1-dx
J=10
dy=bb*J+dw-dx
f2=base.B2i32(uint32(aq)<uint32(J))
if uint32(aq)<uint32(J){goto a6
}
bc=dy
a7:if 255<uint32(bc){b=j
goto a
}
if uint32(aq)<uint32(J){goto a8
}
dz=2
a9:dA=bc
dB=dz
goto aQ
a6:bc=aq+dy*J
goto a7
a8:dz=3
goto a9
O:fm=1
goto i
b:y=c
goto d
Q:d7=int32(*_u8(a,uint32(d)))
if d7==58{goto ba
}
d8=d
bb:o=0
s=d8
bl=d7
w= -1
bc:d9=0
if base.B2i32(bl&255==58)&base.B2i32(w<d9)==d9{goto bd
}
bn=1
eg=0
*_u16(a,uint32(q|o&7<<(uint(bn)%32)))=uint16(eg)
eh=s+bn
ei=int32(*_u8(a,uint32(s)+1))
if ei==eg{goto be
}
if o!=7{eN=ei
eO=eh
eP=o
goto p
}
bf:y=0
goto d
P:dC=int32(*_i8(a,uint32(d)))
bd=dC-48
if 9<uint32(bd){c=k
goto b
}
dD=int32(*_i8(a,uint32(d)+1))
if 9<uint32(dD-48){goto bg
}
if dC==48{c=k
goto b
}
f5=int32(*_i8(a,uint32(d)+2))
dE=48
ar=f5-dE
K=10
dF=bd*K+dD-dE
f6=base.B2i32(uint32(ar)<uint32(K))
if uint32(ar)<uint32(K){goto bh
}
be=dF
bi:if 255<uint32(be){c=k
goto b
}
if uint32(ar)<uint32(K){goto bj
}
dG=2
bk:dH=be
dI=dG
bl: *_u8(a,uint32(f))=uint8(dH)
as=d+dI
f7=int32(*_u8(a,uint32(as)))
if f7!=46{c=k
goto b
}
dJ=as+1
dK=int32(*_i8(a,uint32(dJ)))
bf=dK-48
if 9<uint32(bf){c=k
goto b
}
dL=int32(*_i8(a,uint32(as)+2))
if 9<uint32(dL-48){goto bm
}
if dK==48{c=k
goto b
}
f8=int32(*_i8(a,uint32(as)+3))
dM=48
at=f8-dM
L=10
dN=bf*L+dL-dM
f9=base.B2i32(uint32(at)<uint32(L))
if uint32(at)<uint32(L){goto bn
}
bg=dN
bo:if 255<uint32(bg){c=k
goto b
}
if uint32(at)<uint32(L){goto bp
}
dO=2
bq:dP=bg
dQ=dO
br: *_u8(a,uint32(f)+1)=uint8(dP)
au=dQ+dJ
ga=int32(*_u8(a,uint32(au)))
if ga!=46{c=k
goto b
}
dR=au+1
dS=int32(*_i8(a,uint32(dR)))
bh=dS-48
if 9<uint32(bh){c=k
goto b
}
dT=int32(*_i8(a,uint32(au)+2))
if 9<uint32(dT-48){goto bs
}
if dS==48{c=k
goto b
}
gb=int32(*_i8(a,uint32(au)+3))
dU=48
av=gb-dU
N=10
dV=bh*N+dT-dU
gc=base.B2i32(uint32(av)<uint32(N))
if uint32(av)<uint32(N){goto bt
}
bi=dV
bu:if 255<uint32(bi){c=k
goto b
}
if uint32(av)<uint32(N){goto bv
}
dW=2
bw:dX=bi
dY=dW
bx: *_u8(a,uint32(f)+2)=uint8(dX)
aw=dY+dR
gd=int32(*_u8(a,uint32(aw)))
if gd!=46{c=k
goto b
}
dZ=aw+1
d0=int32(*_i8(a,uint32(dZ)))
bj=d0-48
if 9<uint32(bj){c=k
goto b
}
d1=int32(*_i8(a,uint32(aw)+2))
if uint32(d1-48)<=9{goto by
}
d5=bj
d6=1
bz: *_u8(a,uint32(f)+3)=uint8(d5)
gg=int32(*_u8(a,uint32(dZ+d6)))
y=base.B2i32(gg==0)
goto d
bg:dH=bd
dI=1
goto bl
bh:be=ar+dF*K
goto bi
bj:dG=3
goto bk
bm:dP=bf
dQ=1
goto br
bn:bg=at+dN*L
goto bo
bp:dO=3
goto bq
bs:dX=bh
dY=1
goto bx
bt:bi=av+dV*N
goto bu
bv:dW=3
goto bw
by:if d0==48{c=k
goto b
}
ge=int32(*_i8(a,uint32(aw)+3))
d2=48
ax=ge-d2
O=10
d3=bj*O+d1-d2
gf=base.B2i32(uint32(ax)<uint32(O))
if uint32(ax)<uint32(O){goto bA
}
bk=d3
bB:if 255<uint32(bk){c=k
goto b
}
if uint32(ax)<uint32(O){goto bC
}
d4=2
bD:d5=bk
d6=d4
goto bz
bA:bk=ax+d3*O
goto bB
bC:d4=3
goto bD
ba:gh=int32(*_u8(a,uint32(d)+1))
if gh==58{d8=d+1
goto bb
}
y=0
goto d
bE:l=0
eQ=int32(*_i8(a,uint32(x)))
bt=eQ-48
if 9<uint32(bt){c=l
goto b
}
eR=int32(*_i8(a,uint32(x)+1))
if 9<uint32(eR-48){goto bF
}
if eQ==48{c=l
goto b
}
gt=int32(*_i8(a,uint32(x)+2))
eS=48
aE=gt-eS
Q=10
eT=bt*Q+eR-eS
gu=base.B2i32(uint32(aE)<uint32(Q))
if uint32(aE)<uint32(Q){goto bG
}
bu=eT
bH:if 255<uint32(bu){c=l
goto b
}
if uint32(aE)<uint32(Q){goto bI
}
eU=2
bJ:eV=bu
eW=eU
bK: *_u8(a,uint32(f)+12)=uint8(eV)
aF=x+eW
gv=int32(*_u8(a,uint32(aF)))
if gv!=46{c=l
goto b
}
eX=aF+1
eY=int32(*_i8(a,uint32(eX)))
bv=eY-48
if 9<uint32(bv){c=l
goto b
}
eZ=int32(*_i8(a,uint32(aF)+2))
if 9<uint32(eZ-48){goto bL
}
if eY==48{c=l
goto b
}
gw=int32(*_i8(a,uint32(aF)+3))
e0=48
aG=gw-e0
R=10
e1=bv*R+eZ-e0
gx=base.B2i32(uint32(aG)<uint32(R))
if uint32(aG)<uint32(R){goto bM
}
bw=e1
bN:if 255<uint32(bw){c=l
goto b
}
if uint32(aG)<uint32(R){goto bO
}
e2=2
bP:e3=bw
e4=e2
bQ: *_u8(a,uint32(f)+13)=uint8(e3)
aH=e4+eX
gy=int32(*_u8(a,uint32(aH)))
if gy!=46{c=l
goto b
}
e5=aH+1
e6=int32(*_i8(a,uint32(e5)))
bx=e6-48
if 9<uint32(bx){c=l
goto b
}
e7=int32(*_i8(a,uint32(aH)+2))
if 9<uint32(e7-48){goto bR
}
if e6==48{c=l
goto b
}
gz=int32(*_i8(a,uint32(aH)+3))
e8=48
aI=gz-e8
S=10
e9=bx*S+e7-e8
gA=base.B2i32(uint32(aI)<uint32(S))
if uint32(aI)<uint32(S){goto bS
}
by=e9
bT:if 255<uint32(by){c=l
goto b
}
if uint32(aI)<uint32(S){goto bU
}
fa=2
bV:fb=by
fc=fa
bW: *_u8(a,uint32(f)+14)=uint8(fb)
aJ=fc+e5
gB=int32(*_u8(a,uint32(aJ)))
if gB!=46{c=l
goto b
}
fd=aJ+1
fe=int32(*_i8(a,uint32(fd)))
bz=fe-48
if 9<uint32(bz){c=l
goto b
}
ff=int32(*_i8(a,uint32(aJ)+2))
if uint32(ff-48)<=9{goto bX
}
fj=bz
fk=1
bY: *_u8(a,uint32(f)+15)=uint8(fj)
gE=int32(*_u8(a,uint32(fd+fk)))
c=base.B2i32(gE==0)
goto b
p:o=o+1
s=eO
bl=eN
w=eP
goto bc
bZ:gs=int32(*_u8(a,uint32(bo)+1))
eN=gs
eO=bo+1
eP=w
goto p
g:eF=int32(*_u16(a,uint32(q)))
i=8
gj=eF<<(uint(i)%32)|int32(uint32(eF)>>(uint(i)%32))
*_u16(a,uint32(f))=uint16(gj)
eG=int32(*_u16(a,uint32(q)+2))
gk=eG<<(uint(i)%32)|int32(uint32(eG)>>(uint(i)%32))
*_u16(a,uint32(f)+2)=uint16(gk)
eH=int32(*_u16(a,uint32(q)+4))
gl=eH<<(uint(i)%32)|int32(uint32(eH)>>(uint(i)%32))
*_u16(a,uint32(f)+4)=uint16(gl)
eI=int32(*_u16(a,uint32(q)+6))
gm=eI<<(uint(i)%32)|int32(uint32(eI)>>(uint(i)%32))
*_u16(a,uint32(f)+6)=uint16(gm)
eJ=int32(*_u16(a,uint32(q)+8))
gn=eJ<<(uint(i)%32)|int32(uint32(eJ)>>(uint(i)%32))
*_u16(a,uint32(f)+8)=uint16(gn)
eK=int32(*_u16(a,uint32(q)+10))
gp=eK<<(uint(i)%32)|int32(uint32(eK)>>(uint(i)%32))
*_u16(a,uint32(f)+10)=uint16(gp)
eL=int32(*_u16(a,uint32(q)+12))
gq=eL<<(uint(i)%32)|int32(uint32(eL)>>(uint(i)%32))
*_u16(a,uint32(f)+12)=uint16(gq)
eM=int32(*_u16(a,uint32(q)+14))
gr=eM<<(uint(i)%32)|int32(uint32(eM)>>(uint(i)%32))
*_u16(a,uint32(f)+14)=uint16(gr)
if aD==0{goto bE
}
y=1
goto d
q:ez=1
bs=q+br<<(uint(ez)%32)
eA=(P-br)<<(uint(ez)%32)+2
if eA!=0{goto b0
}
b1:if 6<P{x=aB
aD=aC
goto g
}
eB=1
eC=7-P
if eC<=eB{goto b2
}
eD=eC
b3:eE=eD<<1
if eE==0{x=aB
aD=aC
goto g
}
base.MemoryFill(m,bs,int32(0),eE)
x=aB
aD=aC
goto g
h: *_u16(a,uint32(q|o&7<<1))=uint16(ay)
bo=s+az
aA=int32(*_u8(a,uint32(bo)))
if aA==0{goto b4
}
bp=0
if o==7{c=bp
goto b
}
if aA==58{goto bZ
}
if aA!=46{c=bp
goto b
}
if base.B2i32(w<0)&base.B2i32(uint32(o)<=5)!=0{c=bp
goto b
}
ev=1
ew=o+ev
gi=0
*_u16(a,uint32(q|ew&7<<(uint(ev)%32)))=uint16(gi)
bq=ew
r:ex=0
ey=base.B2i32(aA==ex)
if w<ex{x=s
aD=ey
goto g
}
P=bq
aB=s
aC=ey
br=w
goto q
s:ek=4
el=ej+bm<<(uint(ek)%32)
em=int32(*_i8(a,uint32(s)+2))
en=em-48
if 10<=uint32(en){goto b5
}
ep=en
b6:eq=el<<(uint(ek)%32)+ep
er=int32(*_i8(a,uint32(s)+3))
es=er-48
if 10<=uint32(es){goto b7
}
eu=es
b8:ay=eq<<4+eu
az=4
goto h
b9:ej=ef-87
goto s
bd:ea=base.I32_extend8_s(bl)
eb=ea-48
if 10<=uint32(eb){goto ca
}
bm=eb
cb:ed=int32(*_i8(a,uint32(s)+1))
ee=ed-48
if uint32(ee)<10{ej=ee
goto s
}
ef=ed|32
if uint32(ef-97)<=5{goto b9
}
ay=bm
az=1
goto h
ca:ec=ea|32
if 5<uint32(ec-97){goto bf
}
bm=ec-87
goto cb
be:P=o
aB=eh
aC=bn
br=o
goto q
cc:ay=eq
az=3
goto h
cd:ay=el
az=2
goto h
b5:eo=em|32
if 5<uint32(eo-97){goto cd
}
ep=eo-87
goto b6
b7:et=er|32
if 5<uint32(et-97){goto cc
}
eu=et-87
goto b8
b4:if 0<=w{bq=o
goto r
}
if o==7{bq=o
goto r
}
y=0
goto d
b0:base.MemoryCopy(m,bs-P<<1+14,bs,eA)
goto b1
b2:eD=eB
goto b3
bF:eV=bt
eW=1
goto bK
bG:bu=aE+eT*Q
goto bH
bI:eU=3
goto bJ
bL:e3=bv
e4=1
goto bQ
bM:bw=aG+e1*R
goto bN
bO:e2=3
goto bP
bR:fb=bx
fc=1
goto bW
bS:by=aI+e9*S
goto bT
bU:fa=3
goto bV
bX:if fe==48{c=l
goto b
}
gC=int32(*_i8(a,uint32(aJ)+3))
fg=48
aK=gC-fg
T=10
fh=bz*T+ff-fg
gD=base.B2i32(uint32(aK)<uint32(T))
if uint32(aK)<uint32(T){goto ce
}
bA=fh
cf:if 255<uint32(bA){c=l
goto b
}
if uint32(aK)<uint32(T){goto cg
}
fi=2
ch:fj=bA
fk=fi
goto bY
ce:bA=aK+fh*T
goto cf
cg:fi=3
goto ch
E:gF=Fn37992(m,U,9718121)
a=m.M
bB=gF+U
gG=int32(*_u8(a,uint32(bB)))
if gG!=0{goto ci
}
fl=0
cj: *_i32(a,uint32(l0))=fl
goto F
ci:gH=0
*_u8(a,uint32(bB))=uint8(gH)
fl=bB+1
goto cj
}
func Fn14226(m*base.Module,l0 int32){a:=m.M
var e,f,n,o,g,d,p,q,h,r,s,t,i,j,u,v int32
var w,c,k,x,y,z,A,l,B,C,D,E,F int32
var b int64
_=u
e=0
f= *_i32(a,uint32(l0)+144)
if f!=0{n= *_i32(a,uint32(l0)+100)
o= *_i32(a,uint32(l0)+76)
if n!=0-o{g=0
d=e
for{p= *_i32(a,uint32(l0)+144)
q= *_i32(a,uint32(p+d))
Fn38023(m,q)
a=m.M
h=g+1
r= *_i32(a,uint32(l0)+100)
s= *_i32(a,uint32(l0)+76)
if uint32(h)<uint32(r+s){g=h
d=d+12
continue
}
break
break
}
t= *_i32(a,uint32(l0)+144)
i=t
}else{i=f
}
Fn38023(m,i)
a=m.M
*_i32(a,uint32(l0)+144)=0
}else{}
j= *_i32(a,uint32(l0)+140)
if j!= -1{u=Fn14353(m,j)
a=m.M
*_i32(a,uint32(l0)+140)= -1
}else{}
v= *_i32(a,uint32(l0)+136)
Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+136)=0
w= *_i32(a,uint32(l0)+100)
if w!=0{c=4
k=e
for{x= *_i32(a,uint32(l0)+96)
y= *_i32(a,uint32(x+c-4))
Fn38023(m,y)
a=m.M
z= *_i32(a,uint32(l0)+96)
A= *_i32(a,uint32(z+c))
Fn38023(m,A)
a=m.M
l=k+1
B= *_i32(a,uint32(l0)+100)
if uint32(l)<uint32(B){c=c+12
k=l
continue
}
break
break
}
}else{}
C= *_i32(a,uint32(l0)+96)
Fn38023(m,C)
a=m.M
b=0
*_i64(a,uint32(l0)+96)=b
D= *_i32(a,uint32(l0)+104)
Fn38023(m,D)
a=m.M
*_i32(a,uint32(l0)+104)=0
E= *_i32(a,uint32(l0)+112)
Fn38023(m,E)
a=m.M
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+120)=b
*_i64(a,uint32(l0)+112)=b
F= *_i32(a,uint32(l0)+64)
Fn38023(m,F)
a=m.M
*_i64(a,uint32(l0)+64)=b
return
}
func Fn14511(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,d,e,p,q,f,b,r,s,t,g,h,u,v int32
var i,c,j,w,k,x int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l1==0{goto a
}
d= *_i32(a,uint32(l1)+28)
if d==0{goto a
}
e= *_i32(a,uint32(d))
switch e-61{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto a
case 16:goto f
default:}
if e!=118{goto a
}
f:q= *_i32(a,uint32(l0)+uint32(_consts[131]))
*_i32(a,uint32(l0)+uint32(_consts[131]))=q+1
a:f= *_i32(a,uint32(l1)+12)
if f!=0{goto g
}
h:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(l0)+uint32(_consts[130]))
*_i32(a,uint32(l0)+uint32(_consts[130]))=p+1
goto a
g:b=f
i:r=m.G0
s=m.G4
if r-s<65536{goto j
}
t=m.G0
m.G0=t-32
if b==0{goto b
}
g= *_i32(a,uint32(b)+28)
if g==0{goto b
}
h= *_i32(a,uint32(g))
switch h-61{case 0:goto k
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto b
case 16:goto l
default:}
if h!=118{goto b
}
l:v= *_i32(a,uint32(l0)+uint32(_consts[131]))
*_i32(a,uint32(l0)+uint32(_consts[131]))=v+1
b:i= *_i32(a,uint32(b)+12)
if i!=0{goto m
}
c:w=m.G0
m.G0=w+32
k= *_i32(a,uint32(b)+8)
if k!=0{b=k
goto i
}
goto h
j:base.Wasm_trap_unreachable()
for{}
k:u= *_i32(a,uint32(l0)+uint32(_consts[130]))
*_i32(a,uint32(l0)+uint32(_consts[130]))=u+1
goto b
m:c=i
n:Fn14511(m,l0,c)
a=m.M
j= *_i32(a,uint32(c)+8)
if j!=0{c=j
goto n
}
goto c
goto c
}
func Fn14559(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,j,f,g,k,l,n,b,h,o,p,q,d,i,r int32
if l0==0{goto a
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto a
}
c=e
d:j= *_i32(a,uint32(c)+44)
if j==1{goto e
}
f= *_i32(a,uint32(c)+8)
if f!=0{c=f
goto d
}
a:g=0
f:if g!=0{goto g
}
Fn14607(m,l0,l1,l2,566,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=l1
h:if b==0{goto c
}
h= *_i32(a,uint32(b)+28)
if h==0{goto c
}
o= *_i32(a,uint32(h))
if o==48{goto i
}
c:p= *_i32(a,uint32(b))
b=p
goto h
e:g=c
goto f
g:Fn14607(m,l0,l1,l2,565,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
Fn14716(m,l0,l2)
a=m.M
l=m.ExcPending
if l==0{return
}
b:return
i:q= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l2)+4)=q
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(l2)+8)=b
d= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=d
i= *_i32(a,uint32(l2)+4)
if i!=0{goto j
}
k:r= *_i32(a,uint32(d)+12)
if b==r{goto l
}
m:return
j: *_i32(a,uint32(i)+8)=l2
goto k
l: *_i32(a,uint32(d)+12)=l2
goto m
}
func Fn14571(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,h,b,i,j,k,l,n,c,o int32
d= *_i32(a,uint32(l1))
switch base.I32_rotl(d-5,int32(31)){case 0:goto c
default:case 3:goto d
case 8:goto e
case 17:c=2
goto b
case 30:goto f
}
k= *_i32(a,uint32(l1)+8)
Fn14616(m,l0,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:Fn14572(m,l0,c,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
g:n=int32(*_u8(a,uint32(b)+uint32(_consts[132])))
c=n
goto b
d:h= *_i32(a,uint32(l0)+416)
b=h-1
if uint32(b)<4{goto g
}
i= *_i32(a,uint32(l1)+8)
Fn14616(m,l0,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:Fn14572(m,l0,8,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
e:Fn14572(m,l0,1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
c:Fn14572(m,l0,4,l2)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn14574(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,d,e,f,k,b,g,h,l,c,n,o,p,q,r int32
var s,t int32
i= *_i32(a,uint32(l0)+484)
if i!=0{goto c
}
d= *_i32(a,uint32(l1)+32)
if d==0{goto a
}
e=l0+924
f=Fn14573(m,l0,e,d)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if f!=0{goto d
}
b= *_i32(a,uint32(l1)+32)
if b==0{goto a
}
g=45
h=Fn37989(m,b,g)
a=m.M
l=int32(*_u8(a,uint32(h)))
if l==g{goto e
}
c=0
f:if c==0{goto a
}
if c-b<=0{goto a
}
n= *_i32(a,uint32(l0)+416)
if n==0{goto a
}
o= *_i32(a,uint32(l1)+32)
Fn14571(m,l0,24002656,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l1)+32)
r=Fn14573(m,l0,e,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l1)+28)=r
Fn14607(m,l0,l1,l1,564,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:return
c:j= *_i32(a,uint32(l0)+924)
*_i32(a,uint32(l1)+28)=j
goto a
b:return
d: *_i32(a,uint32(l1)+28)=f
goto a
e:c=h
goto f
}
func Fn14700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,l,b,g,h,n,d,e,c,o,p,q,f,r,s int32
var i,t,u int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
b=l2
f:g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+28)
if h==0{goto c
}
n= *_i32(a,uint32(h))
if n!=103{goto c
}
if l3!=0{goto g
}
Fn14607(m,l0,b,l1,577,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:if g!=0{b=g
goto f
}
u=m.G0
m.G0=u+32
return
e:base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(b)+12)
if i==0{goto b
}
Fn14700(m,l0,l1,i,l3,l4+1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:d= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(b)+4)
if e!=0{goto h
}
i:if d!=0{goto j
}
k:c= *_i32(a,uint32(b))
if c==0{goto d
}
o= *_i32(a,uint32(c)+12)
if b==o{goto l
}
m:p= *_i32(a,uint32(c)+16)
if p!=b{goto d
}
q= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+16)=q
d: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i32(a,uint32(b))=l1
f= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=f
if f!=0{goto n
}
*_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=b
o:Fn14607(m,l0,b,l1,611,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
h: *_i32(a,uint32(e)+8)=d
goto i
j: *_i32(a,uint32(d)+4)=e
goto k
l: *_i32(a,uint32(c)+12)=d
goto m
n: *_i32(a,uint32(f)+8)=b
*_i32(a,uint32(l1)+16)=b
goto o
a:return
}
func Fn14799(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,g,h,d,i,q,r,s,t,e,j,f,k,l,n int32
var u,v,o,p int32
a=0
if a<=l2{goto a
}
p=a
b:return p
a:if l2==0{goto c
}
c=l0+8
g=a
h=a
d=l1
d:i=4
q=int32(*(*uint8)(unsafe.Add(b,uint32(c-i))))
r= *(*int32)(unsafe.Add(b,uint32(d)))
s=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
t= *(*int32)(unsafe.Add(b,uint32(d+i)))
e=q*r+g+s*t
j=8
f=h+2
if(l2+1)&-2!=f{c=c+j
g=e
h=f
d=d+j
goto d
}
if l2&1!=0{o=e
goto e
}
k=e
l=f
f:n=l<<2
u=int32(*(*uint8)(unsafe.Add(b,uint32(n+(l0+4)))))
v= *(*int32)(unsafe.Add(b,uint32(l1+n)))
o=u*v+k
e:p=int32(uint32(o)>>3)
goto b
c:k=a
l=a
goto f
}
func Fn15097(m*base.Module,l0 int32){a:=m.M
var i,j,k,c,d,e,l,f,n,o,g,b,h,p,q,r int32
var s,t int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
d=1
*_i32(a,uint32(l0))=c-d
if d<c{goto b
}
e= *_i32(a,uint32(l0)+20)
if e!=0{goto e
}
f:f= *_i32(a,uint32(l0)+4)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+16)
if g!=0{goto i
}
c:r= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=m.G0
m.G0=t+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn15097(m,e)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
g:n= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[n].(func(*base.Module,int32))(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
i:b=g
j:h= *_i32(a,uint32(b))
p= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{b=h
goto j
}
goto c
goto c
}
func Fn15262(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,j,d,b,e,k,f,g int32
if l0==0{return
}
h= *_i32(a,uint32(l0)+32)
if h!=0{if l0==0{}else{*_i32(a,uint32(l0)+288)=1
c=l1&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(c)>>8)==0)
i= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=i&6889572|l1&74000869
if c!=0{j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+72)=10349
}else{}
if l1&524288==0{}else{d= *_i32(a,uint32(l0)+296)
if d==0{}else{Fn15099(m,d,0)
a=m.M
}
}
*_i32(a,uint32(l0)+364)=0
}
return
}
b=1
*_i32(a,uint32(l0)+288)=l1&b
e=int32(uint32(l1)>>(uint(b)%32))
*_i32(a,uint32(l0)+16)=e&b
*_i32(a,uint32(l0)+268)=int32(uint32(l1)>>7)&b
*_i32(a,uint32(l0)+104)=int32(uint32(l1)>>4)&b
k= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=k&8087648|l1&133921791
f=8
*_i32(a,uint32(l0)+276)=e&6|int32(uint32(l1)>>24)&f
g=l1^ -1
*_i32(a,uint32(l0)+364)=int32(uint32(g)>>12)&b
*_i32(a,uint32(l0)+208)=int32(uint32(g)>>(uint(f)%32))&b
return
}
func Fn15278(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var l,b,i,g,j,a,n,k,d,e,f,o,h,p int32
l=m.G0
b=l-32
m.G0=b
i=3
g=1
switch l1-g{case 0:goto d
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto e
case 3:goto f
case 4:goto g
case 5:j=8883099
goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 17:goto l
case 18:goto m
case 19:goto n
case 20:goto o
case 22:goto p
case 23:goto q
case 24:goto r
case 31:goto s
case 32:goto t
case 33:goto u
case 35,36:goto v
case 37:goto w
case 38:goto x
case 42:goto y
case 43:goto z
case 45:goto A
case 47:goto B
case 48:goto C
case 49:goto D
case 50:goto E
case 51:goto F
case 53:goto G
case 54:goto H
case 55:goto I
case 56:goto J
case 58:goto K
case 59:goto L
case 60:goto M
case 61:goto N
case 63:goto O
case 66:goto P
case 68:goto Q
case 69:goto R
case 70:goto S
case 72:goto T
case 73:goto U
case 74:goto V
case 77:goto W
case 78:goto X
case 79:goto Y
case 80:goto Z
case 81:goto aa
case 82:goto ab
case 83:goto ac
case 84:goto ad
case 85:goto ae
case 87:goto af
case 88:goto ag
case 91:goto ah
case 94:goto ai
case 95:goto aj
case 109:goto ak
case 113:goto al
case 114:goto b
case 115:goto am
case 116:goto an
case 117:goto ao
default:}
switch l1-1500{case 0:goto ap
case 1:goto aq
case 2:goto ar
case 3:goto as
case 4:goto at
case 5:goto au
case 6:goto av
case 7:goto aw
case 8:goto ax
case 9:goto ay
case 10:goto az
case 11:goto aA
case 12:goto aB
case 13:goto aC
case 14:goto aD
case 15:goto b
case 16:goto aE
case 17:goto aF
case 18:goto aG
case 19:goto aH
case 20:goto aI
case 21:goto aJ
case 22:goto aK
case 23:goto aL
case 24:goto aM
case 25:goto aN
case 26:goto aO
case 27:goto aP
case 28:goto aQ
case 29:goto aR
case 30:goto aS
case 31:goto aT
case 32:goto aU
case 33:goto aV
case 34:goto aW
case 35:goto aX
case 36:goto aY
case 37:goto aZ
case 38:goto a0
case 39:goto a1
case 40:goto a2
case 41:goto a3
case 42:goto a4
case 43:goto a5
case 44:goto a6
case 45:goto a7
case 46:goto a8
case 47:goto a9
case 48:goto ba
case 49:goto bb
case 50:goto bc
case 51:goto bd
case 52:goto be
case 53:goto bf
case 54:goto bg
case 55:goto bh
case 56:goto bi
case 57:goto bj
default:}
e:j=8965022
h:a=j
a:if l0==0{d=i
e=g
goto c
}
n= *(*int32)(unsafe.Add(c,uint32(l0)+32))
if n==0{d=i
e=g
goto c
}
if l1==32{goto bk
}
k=3
bl:d=k
e=5
c:if l2==0{goto bm
}
*(*int32)(unsafe.Add(c,uint32(b)+20))=l2
*(*int32)(unsafe.Add(c,uint32(b)+16))=a
h=0
Fn15275(m,l0,e,l1,d,l2,h,h,h,9740193,b+16)
c=m.M
p=m.ExcPending
if p!=0{goto bn
}
bo:m.G0=b+32
return
bj:a=8787806
goto a
bi:a=8409473
goto a
bh:a=8901728
goto a
bg:a=8901802
goto a
bf:a=8806164
goto a
be:a=9045684
goto a
bd:a=9039155
goto a
bc:a=8512433
goto a
bb:a=8647886
goto a
ba:a=8794115
goto a
a9:a=8452425
goto a
a8:a=8647964
goto a
a7:a=8647644
goto a
a6:a=8645848
goto a
a5:a=8396465
goto a
a4:a=8807967
goto a
a3:a=8453898
goto a
a2:a=8546509
goto a
a1:a=8808976
goto a
a0:a=8778283
goto a
aZ:a=8959337
goto a
aY:a=8925436
goto a
aX:a=9027454
goto a
aW:a=8545182
goto a
aV:a=8730351
goto a
aU:a=9032687
goto a
aT:a=8394202
goto a
aS:a=8400999
goto a
aR:a=9035292
goto a
aQ:a=8992767
goto a
aP:a=8994910
goto a
aO:a=8954023
goto a
aN:a=8645244
goto a
aM:a=8400506
goto a
aL:a=8992791
goto a
aK:a=8778210
goto a
aJ:a=8842196
goto a
aI:a=8825046
goto a
aH:a=8572677
goto a
aG:a=8592207
goto a
aF:a=8401125
goto a
aE:a=8644837
goto a
aD:a=8796114
goto a
aC:a=8544986
goto a
aB:a=8959873
goto a
aA:a=8545393
goto a
az:a=8533453
goto a
ay:a=8646801
goto a
ax:a=9074315
goto a
aw:a=8586881
goto a
av:a=9065352
goto a
au:a=8398486
goto a
at:a=8965354
goto a
as:a=8638062
goto a
ar:a=8953029
goto a
aq:a=9067831
goto a
ap:a=8649245
goto a
k:a=8661031
goto a
s:a=8857146
goto a
an:a=8396496
goto a
am:a=8597662
goto a
b:a=8487519
goto a
al:a=9074777
goto a
Z:a=8856671
goto a
ak:a=8842295
goto a
aj:a=8741849
goto a
ae:a=8807405
goto a
ad:a=9076110
goto a
g:a=8488001
goto a
f:a=8394469
goto a
W:a=9572346
goto a
X:a=8938641
goto a
t:a=9599145
goto a
u:a=9581444
goto a
V:a=9576886
goto a
U:a=9002826
goto a
M:a=9039574
goto a
p:a=9577189
goto a
aa:a=8926623
goto a
J:a=9038780
goto a
I:a=9051539
goto a
K:a=9048598
goto a
ai:a=9038396
goto a
L:a=8507841
goto a
ao:a=8507981
goto a
ab:a=9038705
goto a
T:a=9576873
goto a
o:a=8507920
goto a
H:a=9038859
goto a
G:a=9038897
goto a
Q:a=9038742
goto a
F:a=9038819
goto a
E:a=8730860
goto a
P:a=8730820
goto a
D:a=8730778
goto a
ah:a=9023870
goto a
ac:a=9051353
goto a
C:a=8731552
goto a
B:a=8913724
goto a
O:a=8939402
goto a
A:a=8937370
goto a
Y:a=9525911
goto a
S:a=8845089
goto a
R:a=8845402
goto a
N:a=8482982
goto a
z:a=9038962
goto a
y:a=9038932
goto a
w:a=8580054
goto a
x:a=9039038
goto a
af:a=8507878
goto a
v:a=9039009
goto a
ag:a=8690002
goto a
r:a=9577214
goto a
q:a=8938179
goto a
n:a=8836639
goto a
m:a=8836601
goto a
l:a=8487946
goto a
d:a=8647430
goto a
j:a=8884539
goto a
i:a=8883134
goto a
bk:k=2
goto bl
bm: *(*int32)(unsafe.Add(c,uint32(b)))=a
f=0
Fn15275(m,l0,e,l1,d,f,f,f,f,9742251,b)
c=m.M
o=m.ExcPending
if o==0{goto bo
}
bn:return
}
func Fn15381(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,b,i,d,j,k,l,n,o int32
var c int64
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *(*int32)(unsafe.Add(a,_consts[134]))
b=m.T0[h].(func(*base.Module,int32)int32)(m,60)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if b==0{goto a
}
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
d=0
*_i32(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=11
j= *(*int32)(unsafe.Add(a,_consts[135]))
if j==d{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[136]))
if k==0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[136]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:o=m.G0
m.G0=o+32
return b
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn15471(m*base.Module,l0 int32)int32{d:=m.M
var e,a,f,g,h,b,c int32
e=1
a= *(*int32)(unsafe.Add(d,uint32(l0)))
f=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
if 9<uint32((f-48)&255){c=e
goto b
}
g=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
if 9<uint32((g-48)&255){b=a+1
goto a
}
if f==48{c=e
goto b
}
h=int32(*(*uint8)(unsafe.Add(d,uint32(a)+2)))
if 9<uint32((h-48)&255){b=a+2
goto a
}
switch f-49{case 0:goto c
case 1:goto d
default:c=e
}
b:return c
a: *(*int32)(unsafe.Add(d,uint32(l0)))=b
c=0
goto b
d:if uint32(g)<=52{b=a+3
goto a
}
if g!=53{c=e
goto b
}
b=a+3
goto a
c:b=a+3
goto a
}
func Fn15575(m*base.Module,l0 int32)int32{a:=m.M
var ah,b,p,J,K,q,L,r,N,O,s,P,t,Q,u,v int32
var R,w,S,T,c,d,f,h,ai,x,i,j,y,U,z,V int32
var W,A,k,l,B,X,Y,Z,C,n,D,aa,E,ab,ac,F int32
var e,g,aj,ad,ae,o,ak,G,H,al,I,am,an,af,ao,ap int32
var aq,ag int32
ah=m.G0
b=ah-1024
m.G0=b
if l0!=0{goto e
}
ag=0
f:m.G0=b+1024
return ag
e:p=1023
if(b^l0)&3!=0{goto g
}
if l0&3==0{goto h
}
J=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b))=uint8(J)
if J==0{goto i
}
K=1
q=b+K
L=1022
r=l0+K
if r&3==0{goto j
}
N=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(q))=uint8(N)
if N==0{e=L
g=q
goto a
}
O=2
s=b+O
P=1021
t=l0+O
if t&3==0{goto k
}
Q=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(Q)
if Q==0{e=P
g=s
goto a
}
u=3
v=b+u
R=1020
w=l0+u
if w&u==0{goto l
}
S=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(S)
if S==0{e=R
g=v
goto a
}
T=4
c=1019
d=b+T
f=l0+T
h=1
b:if h==0{F=d
goto c
}
ai=int32(*_u8(a,uint32(f)))
if ai==0{goto m
}
if uint32(c)<4{k=c
l=d
B=f
goto d
}
x=c
i=d
j=f
n:y= *_i32(a,uint32(j))
U= -2139062144
if(16843008-y|y)&U!=U{X=x
Y=i
Z=j
goto o
}
*_i32(a,uint32(i))=y
z=4
V=i+z
W=j+z
A=x-z
if 3<uint32(A){x=A
i=V
j=W
goto n
}
k=A
l=V
B=W
d:if k==0{F=l
goto c
}
X=k
Y=l
Z=B
o:C=X
n=Y
D=Z
p:aa=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(n))=uint8(aa)
if aa==0{goto q
}
E=1
ab=n+E
ac=C-E
if ac!=0{C=ac
n=ab
D=D+E
goto p
}
F=ab
c:e=0
g=F
a:if e!=0{goto r
}
s:aj=0
*_u8(a,uint32(b)+1023)=uint8(aj)
ad=Fn37997(m,b)
a=m.M
ae=b+ad
if ad!=0{goto t
}
H=ae
u:al=int32(*_u8(a,uint32(H)))
if al!=47{af=9510092
goto v
}
I=H
w:if I==b{goto x
}
an=0
*_u8(a,uint32(I))=uint8(an)
y:af=b
v:ao= *(*int32)(unsafe.Add(a,_consts[137]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,af)
a=m.M
aq=m.ExcPending
if aq!=0{goto z
}
ag=ap
goto f
g:k=p
l=b
B=l0
goto d
h:c=p
d=b
f=l0
h=1
goto b
i:e=p
g=b
goto a
j:c=L
d=q
f=r
h=1
goto b
k:c=P
d=s
f=t
h=1
goto b
l:c=R
d=v
f=w
h=1
goto b
m:e=c
g=d
goto a
q:e=C
g=n
goto a
r:base.MemoryFill(m,g,int32(0),e)
goto s
t:o=ae
A:ak=int32(*_u8(a,uint32(o)))
if ak==47{I=o
goto w
}
G=o-1
if uint32(b)<uint32(G){o=G
goto A
}
H=G
goto u
x:am=0
*_u8(a,uint32(b)+1)=uint8(am)
goto y
z:return 0
}
func Fn15606(m*base.Module,l0 int32){a:=m.M
var b,d,h,e,i,j,k,f,l,g,n,o,p,q,r,s int32
var t int32
var c int64
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
c:s= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:d= *_i32(a,uint32(b)+16)
if d!=0{goto d
}
e:f= *_i32(a,uint32(b)+20)
if f!=0{goto f
}
g:c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
q= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d:h= *_i32(a,uint32(b)+12)
e=h<<2
if e!=0{goto h
}
i:i= *_i32(a,uint32(b)+16)
j= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto e
h:base.MemoryFill(m,d,int32(0),e)
goto i
a:return
f:l= *_i32(a,uint32(b)+12)
g=l<<2
if g!=0{goto j
}
k:n= *_i32(a,uint32(b)+20)
o= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
j:base.MemoryFill(m,f,int32(0),g)
goto k
}
func Fn15698(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,n,c,d,o,p,q,e,f,g,h,r int32
var s,t int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+188)
if b!=0{goto c
}
c= *_i32(a,uint32(l0)+108)
if c!=0{goto d
}
a:t=m.G0
m.G0=t+32
return
b:base.Wasm_trap_unreachable()
for{}
c:l= *_i32(a,uint32(l0)+112)
m.T0[b].(func(*base.Module,int32,int32))(m,l,l1)
a=m.M
n=m.ExcPending
if n==0{goto a
}
e:return
d:d= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l0)+112)
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1))
switch q-4{case 0,19:goto f
default:}
if d==1{goto g
}
g=4
h:h=g
i:r= *_i32(a,uint32(l0)+20)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,o,p,h,r)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
goto a
f:e=1
if d==e{goto j
}
f=2
k:h=f
goto i
j:f=e
goto k
g:g=3
goto h
}
func Fn16022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,j,k,d,l,e,n,c,o,f,p,q int32
_=i
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l2)+36)
i=Fn15902(m,b+12,l2,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l2)+36)
d= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(l3))
e=l-1000
if uint32(e)<=11{goto c
}
c=8650182
d: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d
Fn15910(m,l0,k,l1,2,d,c,0,9814548,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f!=0{goto e
}
b:m.G0=b+16
return
a:return
c:n= *_i32(a,uint32(e<<2)+uint32(_consts[138]))
c=n
goto d
e:p= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn16060(m*base.Module,l0 int32)int32{a:=m.M
var f,b,j,d,k,g,l,c,e,n,h,i int32
f=0
if l0==f{goto a
}
b=f
d:j=int32(*_u8(a,uint32(l0+b)))
switch j{case 0:goto a
default:case 9,10,13:goto e
}
b=b+1
goto d
b:return i
a:i=0
goto b
e:d=Fn15578(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
if d==0{goto a
}
g=b+d
l=int32(*_u8(a,uint32(g)))
c=g+1
e=l
g:if 13<uint32(e){goto c
}
if int32(1)<<(uint(e)%32)&9728==0{goto c
}
n=32
*_u8(a,uint32(c-1))=uint8(n)
c:h=int32(*_u8(a,uint32(c)))
if h!=0{c=c+1
e=h
goto g
}
i=d
goto b
f:return 0
}
func Fn16096(m*base.Module,l0 int32)int32{a:=m.M
var f,c,g,o,p,d,q,e,r,s,h,t,i,u,j,v int32
var k,w,x,l,y,n,z,A,b int32
f=0
c= -1
if l0==f{b=c
goto a
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto d
}
o= *_i32(a,uint32(g))
p= *_i32(a,uint32(o))
d=p
e:if d==0{b=c
goto a
}
if d==0{goto f
}
q= *_i32(a,uint32(d)+8)
e=q
g:if e==0{b=c
goto a
}
r= *_i32(a,uint32(e)+4)
switch r-13{case 0,2:i=f
goto c
case 1:goto h
default:b=c
}
a:return b
d:d=0
goto e
f:e=0
goto g
c:u= *_i32(a,uint32(l0))
j=Fn15573(m,u,9358281)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if j<0{b=c
goto a
}
k=j+i
w= *_i32(a,uint32(l0)+16)
if w!=0{goto i
}
n=k
j:z= *_i32(a,uint32(l0)+4)
Fn15479(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
b=n
goto a
h:s= *_i32(a,uint32(l0))
h=Fn15539(m,s,1,l0+28)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if h<0{b=c
goto a
}
i=h
goto c
b:return 0
i:x= *_i32(a,uint32(l0))
l=Fn15573(m,x,9843598)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if l<0{b=c
goto a
}
n=k+l
goto j
}
func Fn16113(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,f,o,j,d,p,k,q,b,r,l,s,g,t,u int32
var n,h,v,e int32
c= -1
if l0==0{e=c
goto a
}
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto c
}
f=i
e:o= *_i32(a,uint32(f)+4)
if o==1{goto f
}
j= *_i32(a,uint32(f)+24)
if j!=0{f=j
goto e
}
c:d=0
g:if d==0{e=c
goto a
}
p= *_i32(a,uint32(d)+4)
if p==18{e=c
goto a
}
k= *_i32(a,uint32(d)+32)
if k==0{e=c
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[134]))
b=m.T0[q].(func(*base.Module,int32)int32)(m,92)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{e=c
goto a
}
l=0
base.MemoryFill(m,b+16,l,int32(76))
*_i32(a,uint32(b)+56)=l1
*_i32(a,uint32(b)+12)=l
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=k
s= *_i32(a,uint32(d)+4)
if s==18{h=c
goto d
}
g=Fn16112(m,b,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if g<0{h=g
goto d
}
u= *_i32(a,uint32(b)+40)
if 0<u{goto h
}
n=g
i:h=n
d:Fn16111(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
e=h
a:return e
f:d=f
goto g
b:return 0
h:n= -1
goto i
}
func Fn16172(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,C,k,l,D,ak,E,h,al,F,i,G,H,am,I,n int32
var o,p,J,an,K,e,ao,q,L,f,c,N,O,P,Q,R int32
var S,r,T,U,s,V,W,t,X,Y,Z,aa,u,v,w,x int32
var ab,ac,y,ad,ae,af,b,ag,z,ah,ap,aq,ar,as,at,au int32
var ai,A,B,aj,av,d,j,aw,ax,ay int32
g=0
if l0==g{j=g
goto c
}
if l1==0{j=g
goto c
}
C=8792038
if l1==C{goto i
}
if l1==0{goto j
}
k=l1
l=C
k:D=int32(*_u8(a,uint32(k)))
ak=int32(*_u8(a,uint32(l)))
if D!=ak{goto l
}
E=1
if D!=0{k=k+E
l=l+E
goto k
}
h=1
d:if h!=0{j=8994066
goto c
}
al= *_i32(a,uint32(l0)+56)
if al==0{goto g
}
F= *_i32(a,uint32(l0)+60)
if F<=0{goto g
}
i=0
G=F
H=g
m:am= *_i32(a,uint32(l0)+56)
I= *_i32(a,uint32(am+i))
if I!=0{goto n
}
q=G
o:L=H+1
if L<q{i=i+4
G=q
H=L
goto m
}
g:f= *_i32(a,uint32(l0)+88)
c=0
if f==c{d=c
goto a
}
if l1==0{d=c
goto a
}
N= *_i32(a,uint32(f)+4)
if N==0{d=c
goto a
}
O= *_i32(a,uint32(f)+16)
P=base.I32_rotl(O,int32(15))
Q=O^15104
R=int32(*_u8(a,uint32(l1)))
if R!=0{goto p
}
t=Q
X=P
q:Y= *_i32(a,uint32(f))
Z=t*81
aa=7
u=5
v=base.I32_rotl(Z+base.I32_rotl(X+t*9,aa)*u,aa)*u
w=v^Z+base.I32_rotl(v,int32(14))
x=w^v+base.I32_rotl(w,int32(26))
ab=x^w+base.I32_rotl(x,u)
ac=ab^x+base.I32_rotl(ab,int32(24))
y=N-1
ad=ac&y
ae=Y+ad*20
af= *_i32(a,uint32(ae))
if af==0{d=c
goto a
}
b=ae
ag=af
z=0
r:if ag!=ac|-2147483648{goto e
}
ah= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(f)+12)
if ap==0{goto f
}
if l1!=ah{goto f
}
aq= *_i32(a,uint32(b)+8)
if aq!=0{goto f
}
ar= *_i32(a,uint32(b)+12)
if ar==0{goto h
}
f:as=Fn37990(m,ah,l1)
a=m.M
if as!=0{goto e
}
at= *_i32(a,uint32(b)+8)
if at!=0{goto e
}
au= *_i32(a,uint32(b)+12)
if au==0{goto h
}
e:ai=z+(ad+1)
if ai&y!=0{goto s
}
A=Y
t:B= *_i32(a,uint32(A))
if B==0{d=c
goto a
}
aj=z+1
if uint32(aj)<=uint32((ai-B)&y){b=A
ag=B
z=aj
goto r
}
d=c
a:j=d
c:return j
u:aw= *_i32(a,uint32(l0)+56)
ax= *_i32(a,uint32(aw+i))
ay= *_i32(a,uint32(ax)+8)
return ay
i:h=1
goto d
j:h=0
goto d
l:h=0
goto d
n:n= *_i32(a,uint32(I)+12)
if n==l1{goto v
}
if n==0{goto w
}
if l1==0{goto x
}
o=n
p=l1
y:J=int32(*_u8(a,uint32(o)))
an=int32(*_u8(a,uint32(p)))
if J!=an{goto z
}
K=1
if J!=0{o=o+K
p=p+K
goto y
}
e=1
b:if e!=0{goto u
}
ao= *_i32(a,uint32(l0)+60)
q=ao
goto o
v:e=1
goto b
w:e=0
goto b
x:e=0
goto b
z:e=0
goto b
p:S=R
r=l1+1
T=Q
U=P
A:s=(T+S&255)*9
V=base.I32_rotl(s+U,int32(7))*5
W=int32(*_u8(a,uint32(r)))
if W!=0{S=W
r=r+1
T=s
U=V
goto A
}
t=s
X=V
goto q
B:av= *_i32(a,uint32(b)+16)
d=av
goto a
h:goto B
s:A=b+20
goto t
}
func Fn16286(m*base.Module,l0 int32)int32{a:=m.M
var d,r,h,s,t,e,u,i,v,w,f,j,k,l,x,b int32
var y,c,z,A,B,n,o,C,p int32
var q,D,g int64
d= *_i32(a,uint32(l0)+940)
r= *_i32(a,uint32(d)+352)
h=r+1
*_i32(a,uint32(d)+352)=h
if uint32(h)<3{c=d
goto b
}
q=0
if l0==0{g=q
goto c
}
s= *_i32(a,uint32(l0))
if s!=0{g=q
goto c
}
D= *_i64(a,uint32(l0)+2008)
g=D
c:if g&4096!=0{goto e
}
e=0
if l0==e{f=e
goto d
}
u= *_i32(a,uint32(l0))
if u!=0{f=e
goto d
}
i= *_i32(a,uint32(l0)+48)
if i!=0{goto f
}
w= *_i32(a,uint32(l0)+44)
f=w
d:j=f
g:k=0
l=Fn17205(m,j,47,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b= *_i32(a,uint32(l0)+940)
y= *_i32(a,uint32(b)+284)
if uint32(y)<=uint32(l){c=b
goto b
}
*_i32(a,uint32(b)+284)=l
c=b
b:z= *_i32(a,uint32(c)+352)
if 13<=uint32(z){goto h
}
p=0
i:return p
e:t= *_i32(a,uint32(l0)+940)
c=t
goto b
f:v=Fn14761(m,i)
a=m.M
j=v
goto g
a:return 0
h:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9134311,372,8769419)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n= -1
o=0
Fn16899(m,l0,n,312,o,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=n
goto i
}
func Fn16316(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,j,i,k,l,n,b,c,o,p,d,q,e int32
f= *_i32(a,uint32(l0)+296)
if f==0{goto d
}
l=Fn17992(m,f,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{e=1
goto c
}
b=786691
c=70
b:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133198,c,9117916)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn16899(m,l0,80,b,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=d
c:return e
d:if l2<0{goto e
}
g=786691
h=64
j= *_i32(a,uint32(l0)+292)
i=Fn17210(m,j,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if i<=0{b=g
c=h
goto b
}
if i!=l2{b=g
c=h
goto b
}
e=1
goto c
e:b=237
c=59
goto b
a:return 0
}
func Fn16341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,e,j,b,k,c,f,l,n,o,p,q,r,s,t,d int32
var g,u,v,h int64
_=k
i= *_i32(a,uint32(l0)+2016)
if l1!=0{goto b
}
e=32
c:if i&e!=0{goto d
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q))
s=Fn19282(m,r,l2,32,0)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
d=s
f:if 0<d{goto g
}
h:return d
b:e=64
goto c
d:j=m.G0
b=j-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g=1000000000
k=Fn37745(m,0,g,b+8)
a=m.M
u= *_i64(a,uint32(b)+8)
v=base.I64_div_u_s(u,g)
m.G0=b+16
c=base.I32_wrap_i64(v)
f=8
*_i32(a,uint32(l2))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c,f)
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l))
o=Fn19282(m,n,l2+4,28,0)
a=m.M
p=m.ExcPending
if p==0{d=o
goto f
}
e:return 0
g:switch l3-1{case 0:h=91288358664752964
goto a
case 1:goto i
default:}
j:goto h
a: *_i64(a,uint32(l2+24))=h
goto j
i:h=19230764626825028
goto a
}
func Fn16387(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,c,l,n,i,o,d,j,b,p,q,r,k,s,e int32
var f int32
g=0
h= *_i32(a,uint32(l1)+24)
if base.I32_popcnt(h)!=1{e=g
goto a
}
c=base.I32_ctz(h)
if uint32(c-6)<20{goto b
}
switch c{case 0,1,2,3,4:goto b
case 5:goto d
default:e=g
}
a: *_i32(a,uint32(l2))=e
e:f=1
c:return f
b:d=0
j=l0+c<<2
b= *_i32(a,uint32(j)+736)
if b==d{f=d
goto c
}
p= *_i32(a,uint32(b)+36)
if p!=0{goto f
}
k=1
g:if k==0{f=d
goto c
}
s= *_i32(a,uint32(j+736))
e=s
goto a
d:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+672)
i=Fn18049(m,l,9260975,n)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
*_i32(a,uint32(l2))=i
if i!=0{goto e
}
return 0
h:return 0
f:q= *_i32(a,uint32(b)+20)
if q==0{goto i
}
j:k=1
goto g
i:r= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=r+1
goto j
}
func Fn16468(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,n,j,e,k,f,l,o,g,h,i,p,q,a int32
c=0
d=1
if l0==c{a=d
goto a
}
n= *(*int32)(unsafe.Add(b,uint32(l0)))
if n!=0{a=d
goto a
}
j=3939
if l1==0{goto d
}
if l2==0{g=c
h=j
i=c
goto b
}
if uint32(l2)<2{a=d
goto a
}
e=c
e:k=int32(*(*uint8)(unsafe.Add(b,uint32(l1+e))))
if k==0{a=d
goto a
}
f=e+k+1
if uint32(f)<uint32(l2){e=f
goto e
}
if l2!=f{a=d
goto a
}
l=Fn18843(m,l1,l2,9133944,3948)
b=m.M
o=m.ExcPending
if o!=0{goto c
}
if l==0{a=d
goto a
}
g=l
h=3951
i=l2
b:p= *(*int32)(unsafe.Add(b,uint32(l0)+2208))
Fn18829(m,p,9133944,h)
b=m.M
q=m.ExcPending
if q!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(l0)+2212))=i
*(*int32)(unsafe.Add(b,uint32(l0)+2208))=g
a=0
a:return a
d:g=c
h=j
i=c
goto b
c:return 0
}
func Fn16515(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,c,e,A,f,B,l,n,C,o,d,g,D,h,E int32
var p,q,F,r,G,s,t,H,u,v,w,I,x,y,J,K int32
var z,L,N,i,b int32
j= *_i32(a,uint32(l0))
if j&2!=0{goto c
}
s=j
d:t=1
if s&t!=0{goto e
}
f:u=0
v=58
w=Fn37989(m,l1,v)
a=m.M
I=int32(*_u8(a,uint32(w)))
if I==v{goto g
}
x=u
h:if x!=0{b=u
goto a
}
y= *_i32(a,uint32(l0)+12)
if y!=0{goto i
}
z= *_i32(a,uint32(l0)+16)
if z==0{i=1
goto b
}
L=Fn16434(m,z,92,0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto j
}
i=L
b:b=base.B2i32(0<i)
a:return b
c:k=1
c=l1
e=9113661
k:A=int32(*_i8(a,uint32(c)))
f=Fn18778(m,A)
a=m.M
B=int32(*_i8(a,uint32(e)))
l=Fn18778(m,B)
a=m.M
if f!=l{o=l
goto l
}
n=1
C=int32(*_u8(a,uint32(c)))
if C!=0{c=c+n
e=e+n
goto k
}
o=f
l:if f-o==0{b=k
goto a
}
d=l1
g=9113662
m:D=int32(*_i8(a,uint32(d)))
h=Fn18778(m,D)
a=m.M
E=int32(*_i8(a,uint32(g)))
p=Fn18778(m,E)
a=m.M
if h!=p{r=p
goto n
}
q=1
F=int32(*_u8(a,uint32(d)))
if F!=0{d=d+q
g=g+q
goto m
}
r=h
n:if h-r==0{b=k
goto a
}
G= *_i32(a,uint32(l0))
s=G
goto d
e:H=Fn37990(m,l1,8696961)
a=m.M
if H==0{b=t
goto a
}
goto f
g:x=w
goto h
i:J=Fn16463(m,y,92,0,l1)
a=m.M
K=m.ExcPending
if K==0{i=J
goto b
}
j:return 0
}
func Fn16555(m*base.Module)int32{b:=m.M
var f,g,a,h,i,j,k,l,n int32
var c,d,e int64
f=Fn16409(m,2097152)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
a=Fn18827(m,808,9122809,108)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if a==0{goto b
}
*(*int64)(unsafe.Add(b,uint32(a)+688))=304000000000
*(*int32)(unsafe.Add(b,uint32(a)+680))=1
i=255
*(*uint8)(unsafe.Add(b,uint32(a)+768))=uint8(i)
c=Fn19039(m)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+800))=1
*(*int64)(unsafe.Add(b,uint32(a)+696))=c
d=c+304000000000
if uint64(d)<uint64(c){goto c
}
e=d
d: *(*int64)(unsafe.Add(b,uint32(a)+704))=e
k=Fn18786(m,2,a,a+728)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto e
}
Fn18829(m,a,9122809,125)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return 0
a:return 0
c:e= -1
goto d
e:return a
}
func Fn16610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,h,d,i,e,j,k int32
b= *_i32(a,uint32(l0)+1784)
f=int32(*_u16(a,uint32(b)+18))
switch f&3-1{case 0:goto b
case 1:goto c
case 2:goto d
default:}
g= *_i32(a,uint32(l0)+60)
if g!=1{goto a
}
c= *_i32(a,uint32(b)+44)
if c==0{goto a
}
*_i32(a,uint32(l1))=c
h= *_i32(a,uint32(b)+48)
return h
c: *_i32(a,uint32(l1))=24119702
return 1
b: *_i32(a,uint32(l1))=24119700
return 1
d: *_i32(a,uint32(l1))=24119700
return 2
a:d= *_i32(a,uint32(b)+36)
if d==0{e= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(e)+972)
*_i32(a,uint32(l1))=j
k= *_i32(a,uint32(e)+964)
return k
}
*_i32(a,uint32(l1))=d
i= *_i32(a,uint32(b)+40)
return i
}
func Fn16752(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,l,n,g,c,o,p,h,i,d,b,j,q,r,s,t int32
var k,e int32
f=0
l= *_i32(a,uint32(l0)+1784)
n= *_i32(a,uint32(l)+72)
g=n+31
if g!=0{goto e
}
f:i=1
if l5==0{e=i
goto a
}
d=l2+12
b= -1116
g:j= *_i32(a,uint32(b)+uint32(_consts[139]))
if j==0{goto b
}
q= *_i32(a,uint32(b)+uint32(_consts[140]))
if q&l1==0{goto b
}
r= *_i32(a,uint32(d))
s=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,r)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if s!=0{goto b
}
return 0
a:return e
e:c=f
h:o=Fn16751(m,l0,c,l1,l2,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if o==0{e=f
goto a
}
h=c+1
if g!=h{c=h
goto h
}
goto f
c:return 0
d:e=i
goto a
b:k=b+36
if k!=0{d=d+28
b=k
goto g
}
goto d
goto d
}
func Fn16761(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,n,o,g,h,i,p,q,d,e,r,j,k,s,t int32
var f,u,b int32
c=1
l= *_i32(a,uint32(l0)+60)
if l!=0{b=c
goto a
}
n= *_i32(a,uint32(l0)+2144)
if n==0{b=c
goto a
}
o= *_i32(a,uint32(l0)+2140)
if o==0{b=c
goto a
}
g= *_i32(a,uint32(l0)+2152)
if g==0{b=c
goto a
}
h= *_i32(a,uint32(l0)+2148)
if h==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+608)
p= *_i32(a,uint32(i)+16)
q= *_i32(a,uint32(i)+20)
if p&4|q&8==0{b=c
goto a
}
d=g
e=h
c:r=int32(*_u8(a,uint32(d)))
if r!=0{goto d
}
if e!=0{b=c
goto a
}
e:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9123030,1385,8543315)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
Fn16899(m,l0,47,157,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=f
a:return b
d:j=1
k=e-j
if k!=0{d=d+j
e=k
goto c
}
goto e
b:return 0
}
func Fn16801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,f,g,h,i,j,k,l,e,n,o,p,q,r,s,t int32
var c,u,b int32
d=2
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+444)
if g==0{b=d
goto b
}
h= *_i32(a,uint32(l0)+464)
if h!=0{goto e
}
f:if l2!=128{goto c
}
j= *_i32(a,uint32(l0)+60)
if j!=0{goto c
}
k= *_i32(a,uint32(l0)+2284)
if k==0{goto c
}
l= *_i32(a,uint32(l0)+2436)
if l!=0{goto c
}
e=Fn16749(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if uint32(e)<2{b=e
goto b
}
c:o=Fn18870(m,l1,13172,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto g
}
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,551,8710083)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=c
b:return b
e:i= *_i32(a,uint32(l0)+596)
if i!=0{b=d
goto b
}
goto f
a:return 0
g:q=Fn18870(m,l1,0,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{b=1
goto b
}
goto d
goto d
}
func Fn16815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,b,j,k,l,n,o,p,q,r,s,c,t int32
var d,e int32
f= *_i32(a,uint32(l0)+2620)
if f==0{goto e
}
if l2!=128{goto b
}
g= *_i32(a,uint32(l0)+60)
if g!=0{goto b
}
h= *_i32(a,uint32(l0)+2284)
if h==0{goto b
}
i= *_i32(a,uint32(l0)+2436)
if i!=0{goto b
}
b=Fn16749(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if uint32(b)<2{e=b
goto c
}
b:k=Fn18870(m,l1,49,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
n=Fn18859(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
p=Fn18860(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto f
}
d:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9121362,1569,8821783)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
e:return 2
c:return e
a:return 0
f:d=1
*_i32(a,uint32(l0)+2616)=d
e=d
goto c
}
func Fn16847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,j,b,k,c,d,e,l,n,f,o,g,p int32
h= *_i32(a,uint32(l1)+8)
if h!=1{goto b
}
c= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l1)+8)=0
e=1
*_i32(a,uint32(l1))=c+e
if 4<=uint32((d-e)&255){goto c
}
g= *_i32(a,uint32(l0)+1896)
p=int32(*_u8(a,uint32(g)+768))
if p==255{goto d
}
e:return 1
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123752,191,8762510)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=0
Fn16899(m,l0,50,110,b,b)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123752,198,8762510)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn16899(m,l0,47,232,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
d: *_u8(a,uint32(g)+768)=uint8(d)
goto e
}
func Fn16860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,i,j,d,k,l,n,o,p,q,r,e,s int32
var f int32
b=l1
*_u16(a,uint32(l0)+936)=uint16(b)
*_u16(a,uint32(l0)+930)=uint16(b)
g= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(g)+724)=b
c=Fn16345(m,l0,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+932)=c
if c==0{goto b
}
l= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l2)+8)
o=Fn16641(m,c,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{goto c
}
f=1
d:return f
a:return 0
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123752,637,8687268)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn16899(m,l0,80,314,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123752,644,8687268)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn16899(m,l0,47,108,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
goto d
}
func Fn16867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,b,w int32
c= *_i32(a,uint32(l0)+900)
if c==0{goto c
}
d=Fn18870(m,l1,65281,2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto b
}
f=Fn18859(m,l1,2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{goto b
}
h=Fn18859(m,l1,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j= *_i32(a,uint32(l0)+828)
k=Fn18872(m,l1,l0+764,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto b
}
n= *_i32(a,uint32(l0)+896)
o=Fn18872(m,l1,l0+832,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18860(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s=Fn18860(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
return 1
c:return 2
b:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9123752,1598,8894681)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
w=m.ExcPending
if w==0{return 0
}
a:return 0
}
func Fn16877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,h,e,f,i,j,k,l,n,o,b,p,c int32
g= *_i32(a,uint32(l0)+2228)
if g==0{c=2
goto b
}
d= *_i32(a,uint32(l0)+608)
h= *_i32(a,uint32(d)+28)
if h!=64{goto e
}
f: *_i32(a,uint32(l0)+2228)=0
return 2
b:return c
c:i=Fn18870(m,l1,22,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto g
}
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9123752,1898,8772056)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=b
goto b
e:e= *_i32(a,uint32(d)+24)
if base.I32_popcnt(e)!=1{goto c
}
f=base.I32_ctz(e)
if 23<uint32(f){goto c
}
if int32(1)<<(uint(f)%32)&12846084==0{goto c
}
goto f
a:return 0
g:k=Fn18870(m,l1,0,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{c=1
goto b
}
goto d
goto d
}
func Fn16887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,n,c,o,p,q,r,s,t int32
var b,u,d int32
var v int64
e=int32(*_u8(a,uint32(l0)+2282))
if e==0{goto c
}
g=int32(*_u8(a,uint32(l0)+2283))
if g==1{goto d
}
e:i=0
*_u16(a,uint32(l0)+2282)=uint16(i)
return 2
c:f=0
*_u8(a,uint32(l0)+2283)=uint8(f)
return 2
f:j=Fn18870(m,l1,20,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l=Fn18859(m,l1,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
c=1
v=int64(*_u8(a,uint32(l0)+2282))
o=Fn18870(m,l1,v,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18860(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{d=c
goto g
}
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123752,2404,8915767)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=b
g:return d
d:h= *_i32(a,uint32(l0)+uint32(_consts[141]))
if h!=0{goto f
}
goto e
a:return 0
}
func Fn17087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,a,h,f,c,i,d,j,k,l,n,o,e int32
_=k
g=m.G0
a=g-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
if l1==0{goto b
}
h= *(*int32)(unsafe.Add(b,uint32(l1)))
if h!=0{goto b
}
f= -1
c=Fn17088(m,a+12,0,l2,f,l3)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<c{goto d
}
e:e=c
c:m.G0=a+16
return e
b:n=Fn17088(m,a+12,l1,l2,-1,l3)
b=m.M
o=m.ExcPending
if o==0{e=n
goto c
}
a:return 0
d:d=Fn18826(m,c,9133127,65)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{e=f
goto c
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
k=Fn17088(m,a+12,a+8,l2,-1,l3)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=d
goto e
}
func Fn17146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,l,g,n,h,i,j,o,p,d,q,e,k,r,s int32
var t,u,b int32
c=0
if l0==c{b=c
goto a
}
if l1==0{b=c
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto e
}
f: *_i32(a,uint32(l0))=0
g= *_i32(a,uint32(l0)+4)
if g!=0{goto g
}
h:h=0
*_i32(a,uint32(l0)+4)=h
i= *_i32(a,uint32(l1))
if i==h{goto c
}
j=Fn19072(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0))=j
if j!=0{goto c
}
return 0
a:return b
e:Fn17014(m,f)
a=m.M
l=m.ExcPending
if l==0{goto f
}
b:return 0
g:Fn17124(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto h
c:p= *_i32(a,uint32(l1)+4)
if p!=0{goto i
}
d:b=1
goto a
i:d=Fn17099(m,24126376)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0)+4)=d
e=0
if d==e{b=e
goto a
}
k= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(k))
s= *_i32(a,uint32(k)+4)
t=Fn17037(m,d,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{b=e
goto a
}
goto d
goto d
}
func Fn17174(m*base.Module,l0 int32){a:=m.M
var d,o,b,g,h,l,p,q,r,e,i,s,t,u,c,j int32
var k,n,v,w,x,f,y,z,A,B,C,D,E,F,G,H int32
_=B
d=Fn19019(m,5,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d!=0{goto f
}
g:D=Fn19019(m,4,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn19022(m,4,1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
b:return
a:return
f:b= *_i32(a,uint32(d))
if b==0{goto c
}
g=0
if b==g{e=g
goto d
}
h= *_i32(a,uint32(b))
if h==0{e=g
goto d
}
l=h-1
*_i32(a,uint32(b))=l
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(p!=0)|base.B2i32(h<3)
q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(q+l<<2))
e=r
d:if e==0{goto c
}
i=e
i:s= *_i32(a,uint32(i)+8)
Fn18829(m,s,9133043,95)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18829(m,i,9133043,97)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *_i32(a,uint32(d))
j=0
if c==j{f=j
goto e
}
k= *_i32(a,uint32(c))
if k==0{f=j
goto e
}
n=k-1
*_i32(a,uint32(c))=n
v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=base.B2i32(v!=0)|base.B2i32(k<3)
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(w+n<<2))
f=x
e:if f!=0{i=f
goto i
}
c:y= *_i32(a,uint32(d))
Fn19439(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,d,9133043,413)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn19022(m,5,1,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
h:Fn18829(m,D,9133043,74)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
goto b
}
func Fn17238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,f,c,i,g,d,j,k,l,n,o,p,q,r,s int32
var e int32
h=m.G0
b=h-528
m.G0=b
*_i32(a,uint32(b)+524)=l2
*_i32(a,uint32(b)+520)=l2
f= -1
c=Fn37964(m,b,512,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c<0{e=f
goto b
}
if 512<=uint32(c){goto c
}
r=Fn17210(m,l0,b,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=r
b:m.G0=b+528
return e
a:return 0
c:g=c+1
d=Fn18826(m,g,9121425,218)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{e=f
goto b
}
k= *_i32(a,uint32(b)+520)
l=Fn37964(m,d,g,l1,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn17210(m,l0,d,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,d,9121425,224)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=o
goto b
}
func Fn17504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,d,i,j,c,k,l,n,e,o,p,b int32
f= *_i32(a,uint32(l0)+8)
if f!=1{goto c
}
j= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(j)+4)
if l1!=0{goto d
}
e:if l2!=0{goto f
}
g:k= *_i32(a,uint32(c))
switch k{case 0:goto h
case 1:goto i
case 2:goto j
default:b=0
}
a:return b
c:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
Fn17929(m,9128476,59,9020663)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
d=0
Fn17930(m,46,181,d,d)
a=m.M
i=m.ExcPending
if i==0{return 0
}
b:return 0
d: *_i32(a,uint32(l1))=0
goto e
f: *_i32(a,uint32(l2))=0
goto g
j:if l1!=0{goto k
}
l:e=1
if l2==0{b=e
goto a
}
o= *_i32(a,uint32(c)+4)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(l2))=p
b=e
goto a
i:b=1
goto a
h:b=1
goto a
k:l= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(l))
*_i32(a,uint32(l1))=n
goto l
}
func Fn17547(m*base.Module,l0 int32)int32{a:=m.M
var c,l,d,e,f,n,g,b,h,i,o,p,q,r,s,t int32
var j,u,v,k,w int32
c= *_i32(a,uint32(l0)+12)
if c==0{goto c
}
l= *_i32(a,uint32(c))
d=l
d:e=0
f= *_i32(a,uint32(l0)+24)
if f==e{goto e
}
n= *_i32(a,uint32(f))
g=n
f:b= -56
g:h= *_i32(a,uint32(b)+uint32(_consts[142]))
i= *_i32(a,uint32(b)+uint32(_consts[143]))
o= *_i32(a,uint32(l0)+12)
p=Fn17548(m,h,i,1,o,base.B2i32(e<d))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r= *_i32(a,uint32(l0)+24)
s=Fn17548(m,h,i,2,r,base.B2i32(0<g))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
j=b+8
if j!=0{b=j
goto g
}
return 1
c:d= -1
goto d
e:g= -1
goto f
b:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9120892,268,8584043)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,46,161,k,k)
a=m.M
w=m.ExcPending
if w==0{return 0
}
a:return 0
}
func Fn17602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,b,f,k,e,l,n,o,g,h,p,q,i,r,c int32
d=0
j=m.G0
b=j-16
m.G0=b
if l0==d{c=d
goto b
}
f=Fn37980(m,l0,b+12,10)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto c
}
l=int32(*_u8(a,uint32(e)))
if l==0{goto c
}
if e!=l0+l1{c=d
goto b
}
c:if f<0{goto d
}
n=Fn17075(m,l2,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=1
goto b
}
g=764
h=524301
e:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9126126,g,9140011)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=0
Fn17930(m,13,h,i,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
b:m.G0=b+16
return c
a:return 0
d:g=760
h=187
goto e
}
func Fn17690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a2,fl,fm,b,bZ,S,T,fn,fo,r,s,g,a3,b0,a4,b1 int32
var B,C,b2,b3,a5,b4,b5,a6,b6,b7,b8,b9,ca,U,fp,cb int32
var a7,cc,a8,cd,a9,ce,cf,cg,ch,ci,V,cj,fq,W,ck,cl int32
var ba,bb,X,cm,cn,fr,Y,co,cp,fs,Z,cq,cr,cs,ct,D int32
var cu,ft,aa,cv,bc,bd,ab,cw,cx,fu,ac,cy,cz,fv,ad,cA int32
var cB,cC,l,cD,fw,be,fx,c,cE,ae,af,fy,fz,t,u,h int32
var bf,cF,bg,cG,E,F,cH,cI,bh,cJ,cK,bi,cL,cM,cN,cO int32
var cP,ag,fA,cQ,bj,cR,bk,cS,bl,cT,cU,cV,cW,cX,ah,cY int32
var fB,ai,cZ,c0,bm,bn,aj,c1,c2,fC,ak,c3,c4,fD,al,c5 int32
var c6,c7,c8,G,c9,fE,am,da,bo,bp,an,db,dc,fF,ao,dd int32
var de,fG,ap,df,dg,dh,n,di,fH,bq,fI,d,dj,aq,ar,fJ int32
var fK,v,w,i,br,dk,bs,dl,H,I,dm,dn,bt,do,dp,bu int32
var dq,dr,ds,dt,du,as,fL,dv,bv,dw,bw,dx,bx,dy,dz,dA int32
var dB,dC,at,dD,fM,au,dE,dF,by,bz,av,dG,dH,fN,aw,dI int32
var dJ,fO,ax,dK,dL,dM,dN,J,dO,fP,ay,dP,bA,bB,az,dQ int32
var dR,fQ,aA,dS,dT,fR,aB,dU,dV,dW,o,dX,fS,bC,fT,e int32
var dY,aC,aD,fU,fV,x,y,j,bD,dZ,bE,d0,K,L,d1,d2 int32
var bF,d3,d4,bG,d5,d6,d7,d8,d9,aE,fW,ea,bH,eb,bI,ec int32
var bJ,ed,ee,ef,eg,eh,aF,ei,fX,aG,ej,ek,bK,bL,aH,el int32
var em,fY,aI,en,eo,fZ,aJ,ep,eq,er,es,N,et,f0,aK,eu int32
var bM,bN,aL,ev,ew,f1,aM,ex,ey,f2,aN,ez,eA,eB,p,eC int32
var aO,f3,f4,f,eD,aP,aQ,f5,f6,z,A,k,bO,eE,bP,eF int32
var O,P,eG,eH,bQ,eI,eJ,bR,eK,eL,eM,eN,eO,aR,f7,eP int32
var bS,eQ,bT,eR,bU,eS,eT,eU,eV,eW,aS,eX,f8,aT,eY,eZ int32
var bV,bW,aU,e0,e1,f9,aV,e2,e3,ga,aW,e4,e5,e6,e7,Q int32
var e8,gb,aX,e9,bX,bY,aY,fa,fb,gc,aZ,fc,fd,gd,a0,fe int32
var ff,fg,q,fh,fi,R,fj,ge,fk,a1,gf,gg,gh,gi int32
a2=0
fl=24165648
fm=m.G0
b=fm-16
if l0!=0{goto m
}
bZ=a2
n:if bZ==0{goto o
}
S= *_i32(a,uint32(l0))
T= *(*int32)(unsafe.Add(a,_consts[144]))
fn=int32(*(*uint8)(unsafe.Add(a,_consts[145])))
if fn&4==0{goto p
}
q:r= *(*int32)(unsafe.Add(a,_consts[146]))
s= *_i32(a,uint32(l0)+4)
if r<s{goto r
}
g=s
s:if g<=0{V=a2
goto t
}
a3=T
b0=a2
a4=S
b1=g
u:B= *_i32(a,uint32(a3))
C= *_i32(a,uint32(a4))
b2=B^C
b3=31
a5=(B-C^C|b2^B)>>(uint(b3)%32)
*_i32(a,uint32(b)+12)=a5
b4= -1
b5=a5^b4
*_i32(a,uint32(b)+12)=b5
a6=(C^(B^(C-B)|b2))>>(uint(b3)%32)
*_i32(a,uint32(b)+12)=a6
b6=a6^b4
*_i32(a,uint32(b)+12)=b6
b7=1
b8=b6&(a5|b0&b5)|a6&b7
b9=4
ca=b1-b7
if ca!=0{a3=a3+b9
b0=b8
a4=a4+b9
b1=ca
goto u
}
V=b8
t:if r<=s{D=V
goto h
}
cj=r-g
if cj&1!=0{goto v
}
ba=V
bb=g
w:if cj==1{D=ba
goto h
}
X=T+bb<<2
cm=r-bb
cn=ba
x:fr= *_i32(a,uint32(X))
if fr!=0{goto y
}
Y= -1
z: *_i32(a,uint32(b)+12)=Y
co= -1
cp=Y^co
*_i32(a,uint32(b)+12)=cp
fs= *_i32(a,uint32(X+4))
if fs!=0{goto A
}
Z=co
B: *_i32(a,uint32(b)+12)=Z
cq=Z^ -1
*_i32(a,uint32(b)+12)=cq
cr=1
cs=cq&cr|Z&(cp&cr|cn&Y)
ct=cm-2
if ct!=0{X=X+8
cm=ct
cn=cs
goto x
}
D=cs
h:if s<=r{l=D
goto a
}
cu=s-g
if cu&1!=0{goto C
}
bc=D
bd=g
D:if cu==1{l=bc
goto a
}
ab=S+bd<<2
cw=s-bd
cx=bc
E:fu= *_i32(a,uint32(ab))
if fu!=0{goto F
}
ac= -1
G: *_i32(a,uint32(b)+12)=ac
cy= -1
cz=ac^cy
*_i32(a,uint32(b)+12)=cz
fv= *_i32(a,uint32(ab+4))
if fv!=0{goto H
}
ad=cy
I: *_i32(a,uint32(b)+12)=ad
cA=ad^ -1
*_i32(a,uint32(b)+12)=cA
cB=cA|ad&(cz|cx&ac)
cC=cw-2
if cC!=0{ab=ab+8
cw=cC
cx=cB
goto E
}
l=cB
a:cD=l
J:if cD==0{R=11137
goto f
}
fw=24165668
be=0
fx=m.G0
c=fx-16
if l0!=0{goto K
}
cE=be
L:if cE==0{goto M
}
ae= *_i32(a,uint32(l0))
af= *(*int32)(unsafe.Add(a,_consts[147]))
fy=int32(*(*uint8)(unsafe.Add(a,_consts[148])))
if fy&4==0{goto N
}
O:t= *(*int32)(unsafe.Add(a,_consts[149]))
u= *_i32(a,uint32(l0)+4)
if t<u{goto P
}
h=u
Q:if h<=0{ah=be
goto R
}
bf=af
cF=be
bg=ae
cG=h
S:E= *_i32(a,uint32(bf))
F= *_i32(a,uint32(bg))
cH=E^F
cI=31
bh=(E-F^F|cH^E)>>(uint(cI)%32)
*_i32(a,uint32(c)+12)=bh
cJ= -1
cK=bh^cJ
*_i32(a,uint32(c)+12)=cK
bi=(F^(E^(F-E)|cH))>>(uint(cI)%32)
*_i32(a,uint32(c)+12)=bi
cL=bi^cJ
*_i32(a,uint32(c)+12)=cL
cM=1
cN=cL&(bh|cF&cK)|bi&cM
cO=4
cP=cG-cM
if cP!=0{bf=bf+cO
cF=cN
bg=bg+cO
cG=cP
goto S
}
ah=cN
R:if t<=u{G=ah
goto i
}
cY=t-h
if cY&1!=0{goto T
}
bm=ah
bn=h
U:if cY==1{G=bm
goto i
}
aj=af+bn<<2
c1=t-bn
c2=bm
V:fC= *_i32(a,uint32(aj))
if fC!=0{goto W
}
ak= -1
X: *_i32(a,uint32(c)+12)=ak
c3= -1
c4=ak^c3
*_i32(a,uint32(c)+12)=c4
fD= *_i32(a,uint32(aj+4))
if fD!=0{goto Y
}
al=c3
Z: *_i32(a,uint32(c)+12)=al
c5=al^ -1
*_i32(a,uint32(c)+12)=c5
c6=1
c7=c5&c6|al&(c4&c6|c2&ak)
c8=c1-2
if c8!=0{aj=aj+8
c1=c8
c2=c7
goto V
}
G=c7
i:if u<=t{n=G
goto b
}
c9=u-h
if c9&1!=0{goto aa
}
bo=G
bp=h
ab:if c9==1{n=bo
goto b
}
an=ae+bp<<2
db=u-bp
dc=bo
ac:fF= *_i32(a,uint32(an))
if fF!=0{goto ad
}
ao= -1
ae: *_i32(a,uint32(c)+12)=ao
dd= -1
de=ao^dd
*_i32(a,uint32(c)+12)=de
fG= *_i32(a,uint32(an+4))
if fG!=0{goto af
}
ap=dd
ag: *_i32(a,uint32(c)+12)=ap
df=ap^ -1
*_i32(a,uint32(c)+12)=df
dg=df|ap&(de|dc&ao)
dh=db-2
if dh!=0{an=an+8
db=dh
dc=dg
goto ac
}
n=dg
b:di=n
ah:if di==0{R=11138
goto f
}
fH=24165688
bq=0
fI=m.G0
d=fI-16
if l0!=0{goto ai
}
dj=bq
aj:if dj==0{goto ak
}
aq= *_i32(a,uint32(l0))
ar= *(*int32)(unsafe.Add(a,_consts[150]))
fJ=int32(*(*uint8)(unsafe.Add(a,_consts[151])))
if fJ&4==0{goto al
}
am:v= *(*int32)(unsafe.Add(a,_consts[152]))
w= *_i32(a,uint32(l0)+4)
if v<w{goto an
}
i=w
ao:if i<=0{at=bq
goto ap
}
br=ar
dk=bq
bs=aq
dl=i
aq:H= *_i32(a,uint32(br))
I= *_i32(a,uint32(bs))
dm=H^I
dn=31
bt=(H-I^I|dm^H)>>(uint(dn)%32)
*_i32(a,uint32(d)+12)=bt
do= -1
dp=bt^do
*_i32(a,uint32(d)+12)=dp
bu=(I^(H^(I-H)|dm))>>(uint(dn)%32)
*_i32(a,uint32(d)+12)=bu
dq=bu^do
*_i32(a,uint32(d)+12)=dq
dr=1
ds=dq&(bt|dk&dp)|bu&dr
dt=4
du=dl-dr
if du!=0{br=br+dt
dk=ds
bs=bs+dt
dl=du
goto aq
}
at=ds
ap:if v<=w{J=at
goto j
}
dD=v-i
if dD&1!=0{goto ar
}
by=at
bz=i
as:if dD==1{J=by
goto j
}
av=ar+bz<<2
dG=v-bz
dH=by
at:fN= *_i32(a,uint32(av))
if fN!=0{goto au
}
aw= -1
av: *_i32(a,uint32(d)+12)=aw
dI= -1
dJ=aw^dI
*_i32(a,uint32(d)+12)=dJ
fO= *_i32(a,uint32(av+4))
if fO!=0{goto aw
}
ax=dI
ax: *_i32(a,uint32(d)+12)=ax
dK=ax^ -1
*_i32(a,uint32(d)+12)=dK
dL=1
dM=dK&dL|ax&(dJ&dL|dH&aw)
dN=dG-2
if dN!=0{av=av+8
dG=dN
dH=dM
goto at
}
J=dM
j:if w<=v{o=J
goto c
}
dO=w-i
if dO&1!=0{goto ay
}
bA=J
bB=i
az:if dO==1{o=bA
goto c
}
az=aq+bB<<2
dQ=w-bB
dR=bA
aA:fQ= *_i32(a,uint32(az))
if fQ!=0{goto aB
}
aA= -1
aC: *_i32(a,uint32(d)+12)=aA
dS= -1
dT=aA^dS
*_i32(a,uint32(d)+12)=dT
fR= *_i32(a,uint32(az+4))
if fR!=0{goto aD
}
aB=dS
aE: *_i32(a,uint32(d)+12)=aB
dU=aB^ -1
*_i32(a,uint32(d)+12)=dU
dV=dU|aB&(dT|dR&aA)
dW=dQ-2
if dW!=0{az=az+8
dQ=dW
dR=dV
goto aA
}
o=dV
c:dX=o
aF:if dX==0{R=11139
goto f
}
fS=24165708
bC=0
fT=m.G0
e=fT-16
if l0!=0{goto aG
}
dY=bC
aH:if dY==0{goto aI
}
aC= *_i32(a,uint32(l0))
aD= *(*int32)(unsafe.Add(a,_consts[153]))
fU=int32(*(*uint8)(unsafe.Add(a,_consts[154])))
if fU&4==0{goto aJ
}
aK:x= *(*int32)(unsafe.Add(a,_consts[155]))
y= *_i32(a,uint32(l0)+4)
if x<y{goto aL
}
j=y
aM:if j<=0{aF=bC
goto aN
}
bD=aD
dZ=bC
bE=aC
d0=j
aO:K= *_i32(a,uint32(bD))
L= *_i32(a,uint32(bE))
d1=K^L
d2=31
bF=(K-L^L|d1^K)>>(uint(d2)%32)
*_i32(a,uint32(e)+12)=bF
d3= -1
d4=bF^d3
*_i32(a,uint32(e)+12)=d4
bG=(L^(K^(L-K)|d1))>>(uint(d2)%32)
*_i32(a,uint32(e)+12)=bG
d5=bG^d3
*_i32(a,uint32(e)+12)=d5
d6=1
d7=d5&(bF|dZ&d4)|bG&d6
d8=4
d9=d0-d6
if d9!=0{bD=bD+d8
dZ=d7
bE=bE+d8
d0=d9
goto aO
}
aF=d7
aN:if x<=y{N=aF
goto k
}
ei=x-j
if ei&1!=0{goto aP
}
bK=aF
bL=j
aQ:if ei==1{N=bK
goto k
}
aH=aD+bL<<2
el=x-bL
em=bK
aR:fY= *_i32(a,uint32(aH))
if fY!=0{goto aS
}
aI= -1
aT: *_i32(a,uint32(e)+12)=aI
en= -1
eo=aI^en
*_i32(a,uint32(e)+12)=eo
fZ= *_i32(a,uint32(aH+4))
if fZ!=0{goto aU
}
aJ=en
aV: *_i32(a,uint32(e)+12)=aJ
ep=aJ^ -1
*_i32(a,uint32(e)+12)=ep
eq=1
er=ep&eq|aJ&(eo&eq|em&aI)
es=el-2
if es!=0{aH=aH+8
el=es
em=er
goto aR
}
N=er
k:if y<=x{p=N
goto d
}
et=y-j
if et&1!=0{goto aW
}
bM=N
bN=j
aX:if et==1{p=bM
goto d
}
aL=aC+bN<<2
ev=y-bN
ew=bM
aY:f1= *_i32(a,uint32(aL))
if f1!=0{goto aZ
}
aM= -1
a0: *_i32(a,uint32(e)+12)=aM
ex= -1
ey=aM^ex
*_i32(a,uint32(e)+12)=ey
f2= *_i32(a,uint32(aL+4))
if f2!=0{goto a1
}
aN=ex
a2: *_i32(a,uint32(e)+12)=aN
ez=aN^ -1
*_i32(a,uint32(e)+12)=ez
eA=ez|aN&(ey|ew&aM)
eB=ev-2
if eB!=0{aL=aL+8
ev=eB
ew=eA
goto aY
}
p=eA
d:eC=p
a3:if eC==0{R=11140
goto f
}
aO=0
f3=24165728
f4=m.G0
f=f4-16
if l0!=0{goto a4
}
eD=aO
a5:if eD==0{goto a6
}
aP= *_i32(a,uint32(l0))
aQ= *(*int32)(unsafe.Add(a,_consts[156]))
f5=int32(*(*uint8)(unsafe.Add(a,_consts[157])))
if f5&4==0{goto a7
}
a8:z= *(*int32)(unsafe.Add(a,_consts[158]))
A= *_i32(a,uint32(l0)+4)
if z<A{goto a9
}
k=A
ba:if k<=0{aS=aO
goto bb
}
bO=aQ
eE=aO
bP=aP
eF=k
bc:O= *_i32(a,uint32(bO))
P= *_i32(a,uint32(bP))
eG=O^P
eH=31
bQ=(O-P^P|eG^O)>>(uint(eH)%32)
*_i32(a,uint32(f)+12)=bQ
eI= -1
eJ=bQ^eI
*_i32(a,uint32(f)+12)=eJ
bR=(P^(O^(P-O)|eG))>>(uint(eH)%32)
*_i32(a,uint32(f)+12)=bR
eK=bR^eI
*_i32(a,uint32(f)+12)=eK
eL=1
eM=eK&(bQ|eE&eJ)|bR&eL
eN=4
eO=eF-eL
if eO!=0{bO=bO+eN
eE=eM
bP=bP+eN
eF=eO
goto bc
}
aS=eM
bb:if z<=A{Q=aS
goto l
}
eX=z-k
if eX&1!=0{goto bd
}
bV=aS
bW=k
be:if eX==1{Q=bV
goto l
}
aU=aQ+bW<<2
e0=z-bW
e1=bV
bf:f9= *_i32(a,uint32(aU))
if f9!=0{goto bg
}
aV= -1
bh: *_i32(a,uint32(f)+12)=aV
e2= -1
e3=aV^e2
*_i32(a,uint32(f)+12)=e3
ga= *_i32(a,uint32(aU+4))
if ga!=0{goto bi
}
aW=e2
bj: *_i32(a,uint32(f)+12)=aW
e4=aW^ -1
*_i32(a,uint32(f)+12)=e4
e5=1
e6=e4&e5|aW&(e3&e5|e1&aV)
e7=e0-2
if e7!=0{aU=aU+8
e0=e7
e1=e6
goto bf
}
Q=e6
l:if A<=z{q=Q
goto e
}
e8=A-k
if e8&1!=0{goto bk
}
bX=Q
bY=k
bl:if e8==1{q=bX
goto e
}
aY=aP+bY<<2
fa=A-bY
fb=bX
bm:gc= *_i32(a,uint32(aY))
if gc!=0{goto bn
}
aZ= -1
bo: *_i32(a,uint32(f)+12)=aZ
fc= -1
fd=aZ^fc
*_i32(a,uint32(f)+12)=fd
gd= *_i32(a,uint32(aY+4))
if gd!=0{goto bp
}
a0=fc
bq: *_i32(a,uint32(f)+12)=a0
fe=a0^ -1
*_i32(a,uint32(f)+12)=fe
ff=fe|a0&(fd|fb&aZ)
fg=fa-2
if fg!=0{aY=aY+8
fa=fg
fb=ff
goto bm
}
q=ff
e:fh=q
br:if fh!=0{goto bs
}
fi=11141
bt:R=fi
f:if R!=0{goto bu
}
fj=24168228
bv:if l3==0{goto bw
}
ge= *_i32(a,uint32(l3)+48)
fk=ge
bx:a1=Fn17754(m,fk,0,fj)
a=m.M
gf=m.ExcPending
if gf!=0{goto g
}
if a1!=0{goto by
}
bz:return 0
m:bZ=fl
goto n
o:cD=base.B2i32(l0==0)-0
goto J
bA:U= *(*int32)(unsafe.Add(a,_consts[146]))
fp= *_i32(a,uint32(l0)+4)
cb=U-fp
if cb!=0{l=cb
goto a
}
a7=0
if U<=a7{l=a7
goto a
}
cc=U<<2-4
a8=cc+S
cd=U+1
a9=T+cc
bB:ce= *_i32(a,uint32(a9))
cf= *_i32(a,uint32(a8))
if ce==cf{goto bC
}
if uint32(cf)<uint32(ce){goto bD
}
ci= -1
bE:l=ci
goto a
p:fo=int32(*_u8(a,uint32(l0)+16))
if fo&4==0{goto bA
}
goto q
r:g=r
goto s
bC:cg=4
ch=cd-1
if 2<=ch{a8=a8-cg
cd=ch
a9=a9-cg
goto bB
}
l=a7
goto a
bD:ci=1
goto bE
v:fq= *_i32(a,uint32(T+g<<2))
if fq!=0{goto bF
}
W= -1
bG: *_i32(a,uint32(b)+12)=W
ck=W^ -1
*_i32(a,uint32(b)+12)=ck
cl=1
ba=ck&cl|W&V
bb=g+cl
goto w
bF:W=0
goto bG
y:Y=0
goto z
A:Z=0
goto B
C:ft= *_i32(a,uint32(S+g<<2))
if ft!=0{goto bH
}
aa= -1
bI: *_i32(a,uint32(b)+12)=aa
cv=aa^ -1
*_i32(a,uint32(b)+12)=cv
bc=cv|aa&D
bd=g+1
goto D
bH:aa=0
goto bI
F:ac=0
goto G
H:ad=0
goto I
K:cE=fw
goto L
M:di=base.B2i32(l0==0)-0
goto ah
bJ:ag= *(*int32)(unsafe.Add(a,_consts[149]))
fA= *_i32(a,uint32(l0)+4)
cQ=ag-fA
if cQ!=0{n=cQ
goto b
}
bj=0
if ag<=bj{n=bj
goto b
}
cR=ag<<2-4
bk=cR+ae
cS=ag+1
bl=af+cR
bK:cT= *_i32(a,uint32(bl))
cU= *_i32(a,uint32(bk))
if cT==cU{goto bL
}
if uint32(cU)<uint32(cT){goto bM
}
cX= -1
bN:n=cX
goto b
N:fz=int32(*_u8(a,uint32(l0)+16))
if fz&4==0{goto bJ
}
goto O
P:h=t
goto Q
bL:cV=4
cW=cS-1
if 2<=cW{bk=bk-cV
cS=cW
bl=bl-cV
goto bK
}
n=bj
goto b
bM:cX=1
goto bN
T:fB= *_i32(a,uint32(af+h<<2))
if fB!=0{goto bO
}
ai= -1
bP: *_i32(a,uint32(c)+12)=ai
cZ=ai^ -1
*_i32(a,uint32(c)+12)=cZ
c0=1
bm=cZ&c0|ai&ah
bn=h+c0
goto U
bO:ai=0
goto bP
W:ak=0
goto X
Y:al=0
goto Z
aa:fE= *_i32(a,uint32(ae+h<<2))
if fE!=0{goto bQ
}
am= -1
bR: *_i32(a,uint32(c)+12)=am
da=am^ -1
*_i32(a,uint32(c)+12)=da
bo=da|am&G
bp=h+1
goto ab
bQ:am=0
goto bR
ad:ao=0
goto ae
af:ap=0
goto ag
ai:dj=fH
goto aj
ak:dX=base.B2i32(l0==0)-0
goto aF
bS:as= *(*int32)(unsafe.Add(a,_consts[152]))
fL= *_i32(a,uint32(l0)+4)
dv=as-fL
if dv!=0{o=dv
goto c
}
bv=0
if as<=bv{o=bv
goto c
}
dw=as<<2-4
bw=dw+aq
dx=as+1
bx=ar+dw
bT:dy= *_i32(a,uint32(bx))
dz= *_i32(a,uint32(bw))
if dy==dz{goto bU
}
if uint32(dz)<uint32(dy){goto bV
}
dC= -1
bW:o=dC
goto c
al:fK=int32(*_u8(a,uint32(l0)+16))
if fK&4==0{goto bS
}
goto am
an:i=v
goto ao
bU:dA=4
dB=dx-1
if 2<=dB{bw=bw-dA
dx=dB
bx=bx-dA
goto bT
}
o=bv
goto c
bV:dC=1
goto bW
ar:fM= *_i32(a,uint32(ar+i<<2))
if fM!=0{goto bX
}
au= -1
bY: *_i32(a,uint32(d)+12)=au
dE=au^ -1
*_i32(a,uint32(d)+12)=dE
dF=1
by=dE&dF|au&at
bz=i+dF
goto as
bX:au=0
goto bY
au:aw=0
goto av
aw:ax=0
goto ax
ay:fP= *_i32(a,uint32(aq+i<<2))
if fP!=0{goto bZ
}
ay= -1
b0: *_i32(a,uint32(d)+12)=ay
dP=ay^ -1
*_i32(a,uint32(d)+12)=dP
bA=dP|ay&J
bB=i+1
goto az
bZ:ay=0
goto b0
aB:aA=0
goto aC
aD:aB=0
goto aE
aG:dY=fS
goto aH
aI:eC=base.B2i32(l0==0)-0
goto a3
b1:aE= *(*int32)(unsafe.Add(a,_consts[155]))
fW= *_i32(a,uint32(l0)+4)
ea=aE-fW
if ea!=0{p=ea
goto d
}
bH=0
if aE<=bH{p=bH
goto d
}
eb=aE<<2-4
bI=eb+aC
ec=aE+1
bJ=aD+eb
b2:ed= *_i32(a,uint32(bJ))
ee= *_i32(a,uint32(bI))
if ed==ee{goto b3
}
if uint32(ee)<uint32(ed){goto b4
}
eh= -1
b5:p=eh
goto d
aJ:fV=int32(*_u8(a,uint32(l0)+16))
if fV&4==0{goto b1
}
goto aK
aL:j=x
goto aM
b3:ef=4
eg=ec-1
if 2<=eg{bI=bI-ef
ec=eg
bJ=bJ-ef
goto b2
}
p=bH
goto d
b4:eh=1
goto b5
aP:fX= *_i32(a,uint32(aD+j<<2))
if fX!=0{goto b6
}
aG= -1
b7: *_i32(a,uint32(e)+12)=aG
ej=aG^ -1
*_i32(a,uint32(e)+12)=ej
ek=1
bK=ej&ek|aG&aF
bL=j+ek
goto aQ
b6:aG=0
goto b7
aS:aI=0
goto aT
aU:aJ=0
goto aV
aW:f0= *_i32(a,uint32(aC+j<<2))
if f0!=0{goto b8
}
aK= -1
b9: *_i32(a,uint32(e)+12)=aK
eu=aK^ -1
*_i32(a,uint32(e)+12)=eu
bM=eu|aK&N
bN=j+1
goto aX
b8:aK=0
goto b9
aZ:aM=0
goto a0
a1:aN=0
goto a2
a4:eD=f3
goto a5
a6:fh=base.B2i32(l0==0)-0
goto br
ca:aR= *(*int32)(unsafe.Add(a,_consts[158]))
f7= *_i32(a,uint32(l0)+4)
eP=aR-f7
if eP!=0{q=eP
goto e
}
bS=0
if aR<=bS{q=bS
goto e
}
eQ=aR<<2-4
bT=eQ+aP
eR=aR+1
bU=aQ+eQ
cb:eS= *_i32(a,uint32(bU))
eT= *_i32(a,uint32(bT))
if eS==eT{goto cc
}
if uint32(eT)<uint32(eS){goto cd
}
eW= -1
ce:q=eW
goto e
a7:f6=int32(*_u8(a,uint32(l0)+16))
if f6&4==0{goto ca
}
goto a8
a9:k=z
goto ba
cc:eU=4
eV=eR-1
if 2<=eV{bT=bT-eU
eR=eV
bU=bU-eU
goto cb
}
q=bS
goto e
cd:eW=1
goto ce
bd:f8= *_i32(a,uint32(aQ+k<<2))
if f8!=0{goto cf
}
aT= -1
cg: *_i32(a,uint32(f)+12)=aT
eY=aT^ -1
*_i32(a,uint32(f)+12)=eY
eZ=1
bV=eY&eZ|aT&aS
bW=k+eZ
goto be
cf:aT=0
goto cg
bg:aV=0
goto bh
bi:aW=0
goto bj
bk:gb= *_i32(a,uint32(aP+k<<2))
if gb!=0{goto ch
}
aX= -1
ci: *_i32(a,uint32(f)+12)=aX
e9=aX^ -1
*_i32(a,uint32(f)+12)=e9
bX=e9|aX&Q
bY=k+1
goto bl
ch:aX=0
goto ci
bn:aZ=0
goto bo
bp:a0=0
goto bq
bs:fi=aO
goto bt
bu:fj=24168456
goto bv
bw:fk=0
goto bx
g:return 0
by:gg=Fn17768(m,a1,l0,l1,l2,l3)
a=m.M
gh=m.ExcPending
if gh!=0{goto g
}
if gg!=0{goto cj
}
Fn17755(m,a1)
a=m.M
gi=m.ExcPending
if gi!=0{goto g
}
goto bz
cj:return a1
}
func Fn17734(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,j,k,l,d,n,o,e,p,q,f,r,s int32
var t,b,u int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
j= *_i32(a,uint32(l0)+12)
if j!=0{goto e
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118823,397,8413471)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,16,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
c:u=m.G0
m.G0=u+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:o= *_i32(a,uint32(c))
e= *_i32(a,uint32(o)+172)
if e==0{goto f
}
s=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t==0{b=s
goto c
}
a:return 0
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9118823,402,8413471)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,16,786689,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=0
goto c
}
func Fn18063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,g,h,n,d,o,e,p,i,q,f,r,j,s,k,t int32
var l,u,v,w,x,c int32
b=0
if l3==b{e=b
goto c
}
g=58
h=Fn37989(m,l3,g)
a=m.M
n=int32(*_u8(a,uint32(h)))
if n==g{goto d
}
d=0
e:if d==0{goto f
}
e=d-l3
c:p= *_i32(a,uint32(l5))
i=Fn18764(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if i==0{c=b
goto a
}
f=Fn18769(m,i,l3,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if f==0{c=b
goto a
}
if 8388607<uint32(f){c=b
goto a
}
j= *_i32(a,uint32(l5)+4)
if uint32(j-256)<4294967041{c=b
goto a
}
if l0==0{goto g
}
l=l0
h:u= *_i32(a,uint32(l5)+32)
v= *_i32(a,uint32(l5)+36)
w=Fn19219(m,l,l2,j+f<<8,l4,l1,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=w
a:return c
d:d=h
goto e
f:o=Fn37997(m,l3)
a=m.M
e=o
goto c
b:return 0
g:s= *_i32(a,uint32(l5))
k=Fn18739(m,s,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if k==0{c=b
goto a
}
l=k
goto h
}
func Fn18078(m*base.Module,l0 int32)int32{a:=m.M
var g,d,b,h,f,n,e,i,o,p,q,r,j,s,t,k int32
var c int32
var l int64
g=0
d=m.G0
b=d+ -64
m.G0=b
h= *_i32(a,uint32(l0))
if h==g{c=g
goto a
}
f= *_i32(a,uint32(l0)+84)
if 0<f{c=f
goto a
}
n= *_i32(a,uint32(h)+36)
if n==0{c=f
goto a
}
e=d+ -48
*_i64(a,uint32(e)+12)= -4294967292
*_i32(a,uint32(e)+8)=d+ -52
*_i32(a,uint32(e)+4)=2
*_i32(a,uint32(e))=8762350
*_i32(a,uint32(b)+52)=0
l=0
*_i64(a,uint32(b)+44)=l
*_i64(a,uint32(b)+36)=l
i= -1
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+144)
q=Fn18393(m,o,p,d+-48)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<=0{c=i
goto a
}
j=l0+84
s=Fn18895(m,d+-48,j)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{c=i
goto a
}
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(j))=k
c=k
a:m.G0=b- -64
return c
b:return 0
}
func Fn18109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,u,v,l,w,x,n,h,o,y,d,e,c,i,f,z int32
var A,B,b,C,p,D,j,q,E,F,r,g,s,t int32
k=0
if l0==k{goto e
}
x= *_i32(a,uint32(l0)+12)
if x==0{goto f
}
n=1
h=0
if l0==h{d=h
goto c
}
o= *_i32(a,uint32(l0)+12)
if o==0{d=h
goto c
}
y=Fn19452(m,o)
a=m.M
d=y
c:if 0<d{goto g
}
t=n
h:return t
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9128963,625,8569386)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
Fn17930(m,59,786690,l,l)
a=m.M
w=m.ExcPending
if w==0{return 0
}
a:return 0
f:return 1
g:e=n
c=k
i:i= *_i32(a,uint32(l0)+12)
f=0
if i==f{b=f
goto b
}
if c<0{b=f
goto b
}
z= *_i32(a,uint32(i))
if z<=c{b=f
goto b
}
A= *_i32(a,uint32(i)+4)
B= *_i32(a,uint32(A+c<<2))
b=B
b:if b==0{goto j
}
C= *_i32(a,uint32(b))
p=C
k:if b==0{goto l
}
D= *_i32(a,uint32(b)+4)
j=D
m:if j==0{g=e
goto d
}
q= *_i32(a,uint32(p)+40)
if q==0{g=e
goto d
}
E=m.T0[q].(func(*base.Module,int32,int32)int32)(m,j,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto n
}
r=0
o:g=r
d:s=c+1
if d!=s{e=g
c=s
goto i
}
t=g
goto h
j:p=0
goto k
l:j=0
goto m
n:r=e
goto o
}
func Fn18147(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,d,e,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
_=i
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+84)
c=1
*_i32(a,uint32(l0)+84)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+100)
if d==0{goto c
}
e= *_i32(a,uint32(d)+20)
if e==0{goto c
}
i=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:Fn18789(m,6,l0,l0+88)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+104)
Fn19031(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18668(m,l0+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+68)
Fn17305(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+72)
Fn17305(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,l0,9134025,138)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn18226(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,d,e,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
_=i
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+80)
c=1
*_i32(a,uint32(l0)+80)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+92)
if d==0{goto c
}
e= *_i32(a,uint32(d)+28)
if e==0{goto c
}
i=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:Fn18789(m,7,l0,l0+84)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+96)
Fn19031(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18668(m,l0+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+64)
Fn17305(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+68)
Fn17305(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,l0,9134197,211)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn18461(m*base.Module,l0 int32)int32{a:=m.M
var d,k,l,n,b,e,o,f,g,h,i,p,q,r,s,t int32
var u,c int32
var j int64
d=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-48
m.G0=b
e=0
*_i32(a,uint32(b)+44)=e
o= *_i32(a,uint32(l0)+4)
if o==e{c=d
goto a
}
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8872313
f=0
*_i32(a,uint32(b)+36)=f
j=0
*_i64(a,uint32(b)+28)=j
*_i64(a,uint32(b)+20)=j
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+60)
if h==f{goto d
}
r= *_i32(a,uint32(l0)+4)
s=m.T0[h].(func(*base.Module,int32,int32)int32)(m,r,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{c=d
goto a
}
e:u= *_i32(a,uint32(b)+44)
c=u
a:m.G0=b+48
return c
c:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(g)+56)
if i==0{c=d
goto a
}
p=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto e
}
c=d
goto a
b:return 0
}
func Fn18555(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,k,d,l,e,f,n,b,o,p,g,q,r,s,h int32
var t,u,v,w,x,i int32
c= *_i32(a,uint32(l2)+24)
j=Fn18585(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==408{goto c
}
Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9131175,1829,8569091)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
Fn17930(m,6,224,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
d:u= *_i32(a,uint32(l2)+32)
v= *_i32(a,uint32(u)+4)
if v==1{goto e
}
i=0
f:return i
a:return 0
c:d=Fn18493(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= -1
if d==0{b=e
goto b
}
f= *_i32(a,uint32(d)+8)
if f==0{b=e
goto b
}
n= *_i32(a,uint32(f)+24)
b=n
b:if 0<=b{goto d
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9131175,1823,8569091)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,6,163,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
e: *_i32(a,uint32(l2)+24)=0
*_i32(a,uint32(l2)+20)=b
w=Fn18495(m,l0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=w
goto f
}
func Fn18597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,b,c,e,o,g,p,h,q,f,i,j,r,d,k int32
var l,s,t int64
n=m.G0
b=n-80
m.G0=b
if l1!=0{goto b
}
k=0
c:m.G0=b+80
return k
b:c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=l1
e=b+12
*_i32(a,uint32(e)+16)=0
l=0
*_i64(a,uint32(e)+8)=l
*_i64(a,uint32(e))=l
o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=o
s= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=s
t= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=t
g=Fn18593(m,l0,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
if g==0{goto e
}
h=b+32
if h==0{goto f
}
q= *_i32(a,uint32(h)+16)
f=base.B2i32(q!= -1)
g:i=0
j=base.B2i32(f!=i)
if l4==i{d=j
goto a
}
if f==0{d=j
goto a
}
r= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l4))=r
d=1
a:k=d&g
goto c
d:return 0
e:d=0
goto a
f:f=0
goto g
}
func Fn18712(m*base.Module,l0 int32){a:=m.M
var g,h,c,d,i,j,k,e,l,p,q,r,b,f,n,o int32
var s,t int32
if l0!=0{goto b
}
c:return
b:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
o=g
e: *_i32(a,uint32(l0)+52)=0
Fn18829(m,o,9129249,92)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,l0,9129249,93)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
d:c=g
d=0
i=h
f:j=d<<2
k= *_i32(a,uint32(c+j))
if k!=0{goto g
}
b=c
f=i
h: *_i32(a,uint32(b+j))=0
n=d+1
if uint32(n)<uint32(f){c=b
d=n
i=f
goto f
}
o=b
goto e
g:e=k
i:l= *_i32(a,uint32(e)+4)
Fn18829(m,e,9129249,108)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l!=0{e=l
goto i
}
q= *_i32(a,uint32(l0)+28)
r= *_i32(a,uint32(l0))
b=r
f=q
goto h
a:return
}
func Fn18880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,c,f,g,h,i,j,k,l,d,n,o int32
b=Fn18827(m,40,9132556,55)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9132556,80,8769491)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,15,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
d:o= *_i32(a,uint32(l2))
*_i32(a,uint32(b+32))=o
return 1
a:return 0
c: *_i32(a,uint32(b)+12)=4
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l1
c=1
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+16)=c
f= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=c+f
g= *_i32(a,uint32(l0)+8)
h=Fn19448(m,g,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<h{goto d
}
Fn18829(m,b,9132556,68)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn19040(m*base.Module){a:=m.M
var e,f,j,b,k,l,n,c,g,o,d,p,h,i int32
e=0
*(*int32)(unsafe.Add(a,_consts[159]))=e
f=Fn19029(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[160]))=f
if f!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[159]))
c=e
g=n
c:if g!=0{goto d
}
Fn19031(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
*(*int32)(unsafe.Add(a,_consts[160]))=d
p= *(*int32)(unsafe.Add(a,_consts[159]))
h=base.B2i32(p!=d)
i=d
e: *(*int32)(unsafe.Add(a,_consts[161]))=base.B2i32(i!=0)&h
return
a:return
b:b=Fn18710(m,11722,11723)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[159]))=b
l= *(*int32)(unsafe.Add(a,_consts[160]))
c=l
g=b
goto c
f: *_i32(a,uint32(b)+24)=11727
*_i32(a,uint32(b)+20)=11726
*_i32(a,uint32(b)+12)=11724
*_i32(a,uint32(b)+16)=11725
goto g
d:h=1
i=c
goto e
}
func Fn19048(m*base.Module,l0 int32){a:=m.M
var d,f,g,h,i,j,e,k,b,l,n,o,c int32
_=g
d= *(*int32)(unsafe.Add(a,_consts[159]))
if d!=0{goto b
}
c:return
b: *(*int32)(unsafe.Add(a,_consts[162]))=l0
f= *_i32(a,uint32(d)+48)
g=28164080
h= *(*int32)(unsafe.Add(a,_consts[159]))
*_i32(a,uint32(h)+48)=0
i= *(*int32)(unsafe.Add(a,_consts[159]))
Fn18717(m,i,11733)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[159]))
if l0<0{goto d
}
*_i32(a,uint32(e)+48)=f
goto c
a:return
d:Fn18712(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[163]))
if b!=0{goto e
}
f:Fn19451(m,b,11735)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[160]))
Fn19031(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
*(*int32)(unsafe.Add(a,_consts[163]))=c
*(*int32)(unsafe.Add(a,_consts[159]))=c
*(*int32)(unsafe.Add(a,_consts[160]))=c
return
e: *_i32(a,uint32(b)+24)=11734
goto f
}
func Fn19215(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn19016(m,b,11822,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0))
Fn19014(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
Fn19031(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
Fn19016(m,h,11822,l0+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
Fn19014(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+20)
Fn19031(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+32)
Fn19016(m,o,11822,l0+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+32)
Fn19014(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+36)
Fn19031(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+48)
Fn19016(m,u,11822,l0+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+48)
Fn19014(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+52)
Fn19031(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,l0,9118368,267)
a=m.M
A=m.ExcPending
if A==0{goto c
}
a:return
}
func Fn19305(m*base.Module,l0 int32)int32{a:=m.M
var b,h,t,k,C,l,u,n,o,D,v,E,w,c,d,F int32
var i,j,x,p,G,q,y,r,s,H,z,I,A,e,f,J int32
var K,L,N,O,P,B,Q,R,S,T,g int32
_,_=L,T
b=0
h=9303019
Fn37763(m)
a=m.M
t=Fn37989(m,h,61)
a=m.M
if h==t{goto e
}
k=t-h
C=int32(*_u8(a,uint32(k)+uint32(_consts[164])))
if C!=0{c=b
goto b
}
l= *(*int32)(unsafe.Add(a,_consts[59]))
if l==0{c=b
goto b
}
u= *_i32(a,uint32(l))
if u==0{c=b
goto b
}
n=u
o=l+4
f:D=Fn38000(m,h,n,k)
a=m.M
if D==0{goto g
}
h:w= *_i32(a,uint32(o))
if w!=0{n=w
o=o+4
goto f
}
c=b
b:d=c
i:if d!=0{goto j
}
k:i=9298737
j=0
Fn37763(m)
a=m.M
x=Fn37989(m,i,61)
a=m.M
if i==x{goto l
}
p=x-i
G=int32(*_u8(a,uint32(p)+uint32(_consts[165])))
if G!=0{e=j
goto c
}
q= *(*int32)(unsafe.Add(a,_consts[59]))
if q==0{e=j
goto c
}
y= *_i32(a,uint32(q))
if y==0{e=j
goto c
}
r=y
s=q+4
m:H=Fn38000(m,i,r,p)
a=m.M
if H==0{goto n
}
d:A= *_i32(a,uint32(s))
if A!=0{r=A
s=s+4
goto m
}
e=j
c:f=e
o:if f==0{g=b
goto a
}
J=int32(*_u8(a,uint32(f)))
if J==0{g=b
goto a
}
K=Fn37997(m,f)
a=m.M
if 4096<=uint32(K+6){g=b
goto a
}
L=Fn37985(m,l0,f)
a=m.M
N=Fn37997(m,l0)
a=m.M
O=47
*_u16(a,uint32(N+l0))=uint16(O)
P=Fn37997(m,l0)
a=m.M
B=P+l0
Q=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
*_u8(a,uint32(B)+4)=uint8(Q)
R= *(*int32)(unsafe.Add(a,_consts[167]))
*_i32(a,uint32(B))=R
return l0
a:return g
p:S=Fn37997(m,d)
a=m.M
if 4096<=uint32(S+1){g=b
goto a
}
T=Fn37985(m,l0,d)
a=m.M
g=l0
goto a
e:d=0
goto i
q:c=v+1
goto b
g:v=n+k
E=int32(*_u8(a,uint32(v)))
if E==61{goto q
}
goto h
j:F=int32(*_u8(a,uint32(d)))
if F!=0{goto p
}
goto k
l:f=0
goto o
r:e=z+1
goto c
n:z=r+p
I=int32(*_u8(a,uint32(z)))
if I==61{goto r
}
goto d
goto d
}
func Fn19353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,q,b,d,r,s,f,t,u,g,v,h,w,x,i,y int32
var j,k,l,z,A,n,B,o,p,e int32
var C,D int64
c=0
q=m.G0
b=q-32
m.G0=b
d=b+12
if d==c{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[168]))
*_i32(a,uint32(d)+16)=r
C= *(*int64)(unsafe.Add(a,_consts[169]))
*_i64(a,uint32(d)+8)=C
D= *(*int64)(unsafe.Add(a,_consts[170]))
*_i64(a,uint32(d))=D
c:if l0==0{e=c
goto b
}
s= *_i32(a,uint32(l0))
f=Fn17148(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1))=f
if f==0{e=c
goto b
}
u= *_i32(a,uint32(l0)+16)
g=Fn17148(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l2))=g
if g==0{e=c
goto b
}
h= *_i32(a,uint32(l0)+8)
if h!=0{goto d
}
i=b+12
if i==0{goto e
}
y= *_i32(a,uint32(i)+12)
j=y
f:k=j
g: *_i32(a,uint32(l3))=k
l= *_i32(a,uint32(l0)+12)
if l!=0{goto h
}
n=b+12
if n==0{goto i
}
B= *_i32(a,uint32(n)+16)
o=B
j:p=o
k: *_i32(a,uint32(l4))=p
e=1
b:m.G0=b+32
return e
a:return 0
d:w=Fn17001(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=w
goto g
e:j=20
goto f
h:z=Fn17001(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=z
goto k
i:o=1
goto j
}
func Fn19451(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,i,j,k,b,e,l,c,f,n,o,g,p,q,r int32
var s,t int32
d=0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0!=0{goto d
}
e:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(l0))
if 0<k{goto f
}
g:q= *_i32(a,uint32(l0)+4)
Fn18829(m,q,9128290,478)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,l0,9128290,479)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto e
f:b=d
e=d
h:l= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l+b))
if c==0{goto b
}
f= *_i32(a,uint32(l0)+24)
if f!=0{goto i
}
m.T0[l1].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:g=e+1
p= *_i32(a,uint32(l0))
if g<p{b=b+4
e=g
goto h
}
goto g
i:m.T0[f].(func(*base.Module,int32,int32))(m,l1,c)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
}
func Fn19490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,c,g,h,i,d,j,b,k int32
if l0==0{goto c
}
if 3<uint32(l1){goto b
}
if l3!=0{goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133983,107,8474582)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,40,105,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9133983,103,8474582)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,40,786690,c,c)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
b:b=Fn18827(m,36,9133983,108)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b))=l1
return b
}
return 0
}
func Fn19500(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,i,d,j,k,l,e,f,n,o,g,p,q int32
b=Fn18826(m,12,9124096,110)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
c=Fn17400(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=c
if c==0{goto c
}
*_i32(a,uint32(b)+4)=0
d=Fn19029(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d!=0{goto d
}
k= *_i32(a,uint32(b))
Fn17401(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=524303
f=123
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9124096,f,8651630)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,11,e,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,b,9124096,130)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
b:return 0
d: *_i32(a,uint32(l0)+12)=b
return 1
c:e=524291
f=116
goto e
}
func Fn19621(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,T,e,d,U,V,l,f,W,n,o,p,q,X,Y int32
var r,Z,s,aa,t,g,ab,u,v,w,h,ac,x,ad,y,ae int32
var z,i,af,A,B,C,D,E,ag,F,j,ah,G,H,I,J int32
var ai,K,L,aj,N,k,ak,O,P,Q,R,S int32
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0))
T= *_i32(a,uint32(c))
switch T{case 0:goto a
case 1:goto b
default:}
c:ai= *_i32(a,uint32(c)+4)
K= *_i32(a,uint32(ai))
L= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(K)+4)
N=256
k=aj&N
ak= *_i32(a,uint32(L)+4)
if k!=ak&N{goto d
}
P=Fn17056(m,K,L)
a=m.M
if k!=0{goto e
}
Q=P
f:R=Q
g:S=R
h:return S
i:E= *_i32(a,uint32(e))
ag= *_i32(a,uint32(d)+4)
F=256
j=ag&F
ah= *_i32(a,uint32(E)+4)
if j!=ah&F{goto j
}
H=Fn17056(m,d,E)
a=m.M
if j!=0{goto k
}
I=H
l:J=I
m:return J
b:X= *_i32(a,uint32(b))
if X!=1{goto c
}
Y= *_i32(a,uint32(c)+4)
r= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(r)+4)
t=256
g=aa&t
ab= *_i32(a,uint32(s)+4)
if g!=ab&t{goto n
}
v=Fn17056(m,r,s)
a=m.M
if g!=0{goto o
}
w=v
p:h=w
q:if h!=0{S=h
goto h
}
ac= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(ac)+4)
ad= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(ad)+4)
ae= *_i32(a,uint32(x)+4)
z=256
i=ae&z
af= *_i32(a,uint32(y)+4)
if i!=af&z{goto r
}
B=Fn17056(m,x,y)
a=m.M
if i!=0{goto s
}
C=B
t:D=C
u:return D
a:e= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(c)+4)
U= *_i32(a,uint32(b))
if U!=0{goto i
}
V= *_i32(a,uint32(d)+4)
l=256
f=V&l
W= *_i32(a,uint32(e)+4)
if f!=W&l{goto v
}
o=Fn17056(m,d,e)
a=m.M
if f!=0{goto w
}
p=o
x:q=p
y:return q
v:if f!=0{goto z
}
n=1
A:q=n
goto y
z:n= -1
goto A
w:p=0-o
goto x
n:if g!=0{goto B
}
u=1
C:h=u
goto q
B:u= -1
goto C
o:w=0-v
goto p
r:if i!=0{goto D
}
A=1
E:D=A
goto u
D:A= -1
goto E
s:C=0-B
goto t
j:if j!=0{goto F
}
G=1
G:J=G
goto m
F:G= -1
goto G
k:I=0-H
goto l
d:if k!=0{goto H
}
O=1
I:R=O
goto g
H:O= -1
goto I
e:Q=0-P
goto f
}
func Fn19680(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,q,k,g,r,l,n,s,t,o,p,u,v,h int32
var w,i,e,x,y,z,f,b int32
j=0
c=m.G0
d=c+ -64
m.G0=d
if l0==j{goto d
}
q= *_i32(a,uint32(l0))
k=q
e:g=Fn19065(m,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{b=j
goto b
}
*_i32(a,uint32(d)+4)=c+ -56
l=0
if g<l{b=l
goto b
}
*_i32(a,uint32(d)+8)=g
n=Fn19067(m,c+-60,24356064,73,4,12124)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if n!=0{goto f
}
o=0
p= *(*int32)(unsafe.Add(a,_consts[171]))
if p==o{b=o
goto b
}
Fn19455(m,p)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[171]))
h=Fn19446(m,v,c+-56)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[171]))
e=0
if i==e{f=e
goto c
}
if h<0{f=e
goto c
}
x= *_i32(a,uint32(i))
if x<=h{f=e
goto c
}
y= *_i32(a,uint32(i)+4)
z= *_i32(a,uint32(y+h<<2))
f=z
c:b=f
b:m.G0=d- -64
return b
d:k=0
goto e
a:return 0
f:t= *_i32(a,uint32(n))
b=t
goto b
}
func Fn19774(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,l,f,c,e,n,o,p,d,q,r,s,g,t,u int32
var v,h,w,i,x,j int32
_=u
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
if l1==0{goto d
}
l= *_i32(a,uint32(l1))
f=l
e:if 0<f{goto f
}
j=l2
g:m.G0=b+16
return j
d:f= -1
goto e
f:c=0
h:e=0
if l1==e{d=e
goto a
}
if c<0{d=e
goto a
}
n= *_i32(a,uint32(l1))
if n<=c{d=e
goto a
}
o= *_i32(a,uint32(l1)+4)
p= *_i32(a,uint32(o+c<<2))
d=p
a:q=Fn17001(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
switch q-5{case 0:g=24359824
goto c
default:case 12:goto i
}
Fn19787(m,0,d,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
j:h=c+1
if l1==0{goto k
}
w= *_i32(a,uint32(l1))
i=w
l:if h<i{c=h
goto h
}
x= *_i32(a,uint32(b)+12)
j=x
goto g
c:t= *_i32(a,uint32(g)+4)
u=Fn19780(m,0,t,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto j
i:g=24359832
goto c
b:return 0
k:i= -1
goto l
}
func Fn19784(m*base.Module,l0 int32)int32{a:=m.M
var i,n,o,aH,U,aI,p,j,V,W,X,q,Y,Z,r,s int32
var aa,ab,t,u,ac,v,w,ad,x,y,ae,af,ag,ah,ai,aj int32
var ak,al,aJ,z,am,an,A,ao,B,C,ap,D,E,aq,F,G int32
var ar,as,H,aK,aL,d,aM,aN,b,c,aO,aP,aQ,I,e,at int32
var au,J,K,L,aR,av,aS,N,f,aw,ax,O,P,Q,aT,ay int32
var aU,g,az,h,aA,aV,aB,aC,k,aD,aE,aF,l,R,S,aW int32
var T,aX,aY,aG int32
_,_,_=aS,aU,aX
i=0
n= *_i32(a,uint32(l0)+4)
o=n-1
aH=int32(*_u8(a,uint32(l0)+16))
if aH&4!=0{goto g
}
if n==0{goto h
}
aJ= *_i32(a,uint32(l0))
z= *_i32(a,uint32(aJ+o<<2))
am=0
an=16
A=int32(uint32(z)>>(uint(an)%32))
if A!=0{goto i
}
ao=am
j:if A!=0{goto k
}
B=z
l:C=int32(uint32(B)>>8)
if C!=0{goto m
}
ap=0
n:if C!=0{goto o
}
D=B
p:E=int32(uint32(D)>>4)
if E!=0{goto q
}
aq=0
r:if E!=0{goto s
}
F=D
t:G=int32(uint32(F)>>2)
if G!=0{goto u
}
ar=0
v:if G!=0{goto w
}
as=F
x:H=o<<5|base.B2i32(z!=am)|ao|ap|aq|ar+base.B2i32(1<uint32(as))
b:if H<=127{goto y
}
d=Fn17277(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if d!=0{goto z
}
aG=i
A:return aG
g:U= *_i32(a,uint32(l0)+8)
if 0<U{goto B
}
ak=i
C:if n!=0{goto D
}
al=0
E:H=al
goto b
B:aI= *_i32(a,uint32(l0))
p=aI
j=o
V=i
W=U
X=i
F:if j!=0{goto G
}
q= -1
H:Y=0
Z=16
r= *_i32(a,uint32(p))
s=int32(uint32(r)>>(uint(Z)%32))
if s!=0{goto I
}
aa=Y
J:ab=0
if s!=0{goto K
}
t=r
L:u=int32(uint32(t)>>8)
if u!=0{goto M
}
ac=ab
N:if u!=0{goto O
}
v=t
P:w=int32(uint32(v)>>4)
if w!=0{goto Q
}
ad=0
R:if w!=0{goto S
}
x=v
T:y=int32(uint32(x)>>2)
if y!=0{goto U
}
ae=0
V:if y!=0{goto W
}
af=x
X:if j!=0{goto Y
}
ag=aa|base.B2i32(r!=ab)|ac|ad|ae+base.B2i32(1<uint32(af))
Z:ah=(q^-1)&32+V+ag
ai=1
aj=W-ai
if aj!=0{p=p+4
j=j-ai
V=ah
W=aj
X=q
goto F
}
ak=ah
goto C
G:q=X
goto H
I:aa=Z
goto J
K:t=s
goto L
M:ac=8
goto N
O:v=u
goto P
Q:ad=4
goto R
S:x=w
goto T
U:ae=2
goto V
W:af=y
goto X
Y:ag=Y
goto Z
D:al=ak
goto E
h:H=0
goto b
i:ao=an
goto j
k:B=A
goto l
m:ap=8
goto n
o:D=C
goto p
q:aq=4
goto r
s:F=E
goto t
u:ar=2
goto v
w:as=G
goto x
y:aK=Fn17278(m,l0)
a=m.M
aL=m.ExcPending
if aL==0{return aK
}
a:return 0
z:aN=Fn37997(m,d)
a=m.M
b=aN+3
c=Fn18826(m,b,9127126,148)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if c==0{goto aa
}
aQ=int32(*_u8(a,uint32(d)))
if aQ==45{goto ab
}
N=8432686
if 2<=uint32(b){goto ac
}
if b==0{ay=N
goto ad
}
P=c
Q=N
c:aT=0
*_u8(a,uint32(P))=uint8(aT)
ay=Q
ad:aU=Fn37997(m,ay)
a=m.M
g=d
ae:az=0
if b==az{goto af
}
h=az
ag:aA=c+h
aV=int32(*_u8(a,uint32(aA)))
if aV==0{goto ah
}
aB=h+1
if b!=aB{h=aB
goto ag
}
T=g
d:aX=Fn37997(m,T)
a=m.M
Fn18829(m,d,9127126,162)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aG=c
goto A
aa:Fn18829(m,d,9127126,150)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
return 0
ab:I=8432629
if 2<=uint32(b){goto ai
}
if b==0{av=I
goto aj
}
K=c
L=I
e:aR=0
*_u8(a,uint32(K))=uint8(aR)
av=L
aj:aS=Fn37997(m,av)
a=m.M
g=d+1
goto ae
ai:e=0
ak:at=c+e
au=int32(*_u8(a,uint32(e)+uint32(_consts[172])))
if au==0{goto al
}
*_u8(a,uint32(at))=uint8(au)
J=e+1
if b-1!=J{e=J
goto ak
}
K=c+J
L=e+8432630
goto e
al:K=at
L=I+e
goto e
ac:f=0
am:aw=c+f
ax=int32(*_u8(a,uint32(f)+uint32(_consts[173])))
if ax==0{goto an
}
*_u8(a,uint32(aw))=uint8(ax)
O=f+1
if b-1!=O{f=O
goto am
}
P=c+O
Q=f+8432687
goto c
an:P=aw
Q=N+f
goto c
af:T=g
goto d
ah:if h==b-1{goto ao
}
aC=c+h
k=0
ap:aD=k+aC
aE=g+k
aF=int32(*_u8(a,uint32(aE)))
if aF==0{goto aq
}
*_u8(a,uint32(aD))=uint8(aF)
l=k+1
if h^-1+b!=l{k=l
goto ap
}
R=g+l
S=l+aC
f:aW=0
*_u8(a,uint32(S))=uint8(aW)
T=R
goto d
ao:R=g
S=aA
goto f
aq:R=aE
S=aD
goto f
}
func Fn19909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,R,b,S,T,U,j,V,W,p,q,X,r,Y,Z,aa int32
var k,s,ab,ac,t,d,u,v,l,w,x,y,z,ad,ae,A int32
var B,af,ag,C,ah,ai,c,f int32
var aj,g,n,h,D,E,F,G,H,o,I,J,K,L,N,i int64
var O,P,Q int64
_=aj
e=0
R=m.G0
b=R-48
m.G0=b
S= *_i32(a,uint32(l0)+4)
switch S-23{case 0:goto e
case 1:goto f
default:f=e
}
b:m.G0=b+48
return f
c:j=e
g:V= *_i32(a,uint32(l0)+8)
W=int32(*_u8(a,uint32(V+j)))
if base.B2i32(uint32(W-48)<10)==0{f=e
goto b
}
p=1
q=j+p
X= *_i32(a,uint32(l0))
r=X-p
if q<r{j=q
goto g
}
Y= *_i32(a,uint32(l0)+8)
Z=int32(*_u8(a,uint32(Y+r)))
if Z!=90{f=e
goto b
}
aa=m.G0
k=aa-16
m.G0=k
if l0==0{goto h
}
ac=Fn17490(m,b,l0)
a=m.M
t=ac
i:m.G0=k+16
if t==0{f=e
goto b
}
d=0
u= *_i32(a,uint32(b)+20)
n=base.I64_extend_i32_s(u)+1900
if 9999<uint64(n){c=d
goto a
}
v= *_i32(a,uint32(b)+12)
if v<=0{c=d
goto a
}
l= *_i32(a,uint32(b)+16)
h=base.I64_extend_i32_s(l)+1
if 12<uint64(h){c=d
goto a
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(b)+8)
D=int64(1)<<(uint(h)%64)
if D&5546!=0{o=31
goto d
}
if D&2640==0{goto j
}
o=30
d:I=base.I64_extend_i32_s(v)
if uint64(o)<uint64(I){c=d
goto a
}
if 59<w{c=d
goto a
}
if 59<x{c=d
goto a
}
if 23<y{c=d
goto a
}
J=base.I64_extend_i32_s(w)
K=base.I64_extend_i32_s(x)
L=base.I64_extend_i32_s(y)
if J|(K|L)<0{c=d
goto a
}
A=1
if A<l{goto k
}
N=9
l:B=2
af=base.I32_div_u_s((base.I32_wrap_i64(N+h)*153+B)&65535,int32(5))
i=n-base.I64_extend_i32_u(base.B2i32(l<B))
if i<0{goto m
}
O=i
n:ag=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(O)),int32(400))
P=base.I64_extend16_s(base.I64_extend_i32_u(ag))
Q=P*-400+i
C=base.I32_extend16_s(base.I32_wrap_i64(Q))
ah=base.I32_div_s(C,int32(4))
ai=base.I32_div_s(C,int32(-100))
*_i64(a,uint32(l1))=L*3600+K*60+J+(I+base.I64_extend_i32_u(af)+P*146097+Q*365+base.I64_extend16_s(base.I64_extend_i32_u(ah))+base.I64_extend16_s(base.I64_extend_i32_u(ai)))*86400-62162121600
c=A
a:f=base.B2i32(c!=0)
goto b
f:U= *_i32(a,uint32(l0))
if U!=15{f=e
goto b
}
goto c
e:T= *_i32(a,uint32(l0))
if T==13{goto c
}
f=e
goto b
h:s=k+8
aj=Fn37737(m,s)
a=m.M
g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
ab=Fn17483(m,s,b)
a=m.M
t=base.B2i32(ab!=0)
goto i
j:if h!=2{c=d
goto a
}
E=28
z=base.I32_wrap_i64(n)&65535
ad=base.I32_rem_u_s(z,int32(100))
if ad!=0{goto o
}
F=E
p:if u&3!=0{goto q
}
G=F
r:ae=base.I32_rem_u_s(z,int32(400))
if ae!=0{goto s
}
H=29
t:o=H
goto d
o:F=29
goto p
q:G=E
goto r
s:H=G
goto t
k:N=65533
goto l
m:O=i+65137
goto n
}
func Fn19936(m*base.Module,l0 int32){a:=m.M
var f,g,b,h,c,i,d,j,e,k,l,n,o int32
if l0!=0{goto b
}
c:return
b:f= *_i32(a,uint32(l0)+40)
Fn19451(m,f,12028)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b!=0{goto d
}
e:Fn19451(m,b,12256)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
c= *_i32(a,uint32(l0)+52)
if c!=0{goto f
}
g:Fn19451(m,c,12256)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
d= *_i32(a,uint32(l0)+60)
if d!=0{goto h
}
i:Fn19451(m,d,12256)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+60)=0
e= *_i32(a,uint32(l0)+68)
if e!=0{goto j
}
k:Fn19451(m,e,12256)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+68)=0
l= *_i32(a,uint32(l0)+80)
Fn18829(m,l,9126223,375)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,l0,9126223,376)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
d: *_i32(a,uint32(b)+24)=12255
goto e
f: *_i32(a,uint32(c)+24)=12255
goto g
h: *_i32(a,uint32(d)+24)=12255
goto i
j: *_i32(a,uint32(e)+24)=12255
goto k
}
func Fn20078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,d,h,i,e,j,k,l,n,o,p,q,f,r,c int32
b=0
g=m.G0
d=g-16
m.G0=d
*_i32(a,uint32(d)+12)=b
if l1==b{c=b
goto b
}
if l0==0{c=b
goto b
}
h=Fn20075(m,l1,l3,d+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{c=b
goto b
}
e= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=e+1
if base.B2i32(0<e)==0{c=b
goto b
}
j= *_i32(a,uint32(l0)+4)
Fn19369(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+40)=1
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+4)=l1
l= *_i32(a,uint32(l1)+88)
if l&61440==0{goto c
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9133150,130,8499843)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,57,786691,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=b
b:m.G0=d+16
return c
a:return 0
c: *_i32(a,uint32(l0)+8)=1
n=Fn20086(m,l0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto b
}
func Fn20456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,n,o,p,d,q,r,s,t int32
var u,v,w,b,e,x int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+80))
j=i&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(j)
if l3!=0{goto d
}
e:if l1!=0{goto f
}
g:v=Fn20462(m,l0,l5)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
b:e=b
h:x=m.G0
m.G0=x+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:k=Fn20546(m,l0,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=c
goto b
}
goto e
a:return 0
f:n= *_i32(a,uint32(l0)+60)
if n!=l2{goto i
}
r= *_i32(a,uint32(l0)+112)
s= *_i32(a,uint32(r))
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{b=c
goto b
}
goto g
i:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9122646,54,8498965)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,57,105,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
goto h
}
func Fn20904(m*base.Module,l0 int32){a:=m.M
var d,i,e,j,k,l,b,f,g,n,o,p,q,h,r int32
var c int64
d= *_i32(a,uint32(l0)+120)
if d!=0{goto b
}
c:e= *_i32(a,uint32(l0)+124)
if e!=0{goto d
}
e:b=l0+32
f= *_i32(a,uint32(l0)+32)
if f!=0{goto f
}
g:c=0
*_i64(a,uint32(l0)+120)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+16)=0
return
b:Fn18836(m,d,64,9126479,1630)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
d:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+4)
Fn18836(m,e,k,9126479,1632)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:g= *_i32(a,uint32(l0)+40)
if g!=0{goto h
}
h=f
i:Fn18829(m,h,9126479,1642)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+8)
Fn18836(m,g,o,9126479,1641)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+32)
h=q
goto i
}
func Fn21185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,e,i,j,c,k,l,f,n,o,p,g,q,d int32
h=m.G0
b=h-16
m.G0=b
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118415,816,8678867)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,57,786690,c,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=c
b:m.G0=b+16
return d
e: *_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+12)=0
l= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b))=l
f=Fn17107(m,b,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=f{d=f
goto b
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,826,8678867)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,57,524301,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=0
goto b
c:e= *_i32(a,uint32(l0)+68)
if e!=0{goto e
}
goto d
a:return 0
}
func Fn21387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,h,b,c,i,e,j,k,l,n,o,p,q,r,f,s int32
var t,u,v,g int32
d=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=d
c=Fn17099(m,24125804)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto b
}
e=m.T0[l4].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+12,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e<=0{goto b
}
k=Fn19055(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
o=Fn17072(m,c,k,l3,l2,n,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
g=c
c:m.G0=b+16
return g
b:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,107,8702519)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,524301,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17071(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
Fn18829(m,u,9118415,109)
a=m.M
v=m.ExcPending
if v==0{g=d
goto c
}
a:return 0
}
func Fn21388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,h,b,c,i,e,j,k,l,n,o,p,q,r,f,s int32
var t,u,v,g int32
d=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=d
c=Fn17099(m,24363064)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto b
}
e=m.T0[l4].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+12,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e<=0{goto b
}
k=Fn19055(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
o=Fn20006(m,c,k,l3,l2,n,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
g=c
c:m.G0=b+16
return g
b:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,171,8413080)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,524299,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn19998(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
Fn18829(m,u,9118415,173)
a=m.M
v=m.ExcPending
if v==0{g=d
goto c
}
a:return 0
}
func Fn21391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,b,k,l,e,n,c,g,o,h,f,p,q,r,s,t int32
var d,u,v,i int32
_=s
j=m.G0
b=j-16
m.G0=b
if l3!=0{goto c
}
c=0
*_i32(a,uint32(b)+12)=c
g=Fn17703(m,l2,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g<=0{d=c
goto b
}
h= *_i32(a,uint32(b)+12)
if h==0{d=c
goto b
}
f=Fn20062(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{d=c
goto b
}
q=Fn17210(m,f,h,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn17198(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=q
b:u= *_i32(a,uint32(b)+12)
Fn18829(m,u,9133494,97)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=d
d:m.G0=b+16
return i
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133494,175,8982988)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{i=e
goto d
}
a:return 0
}
func Fn21393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,b,k,l,e,n,c,g,o,h,f,p,q,r,s,t int32
var d,u,v,i int32
_=s
j=m.G0
b=j-16
m.G0=b
if l3!=0{goto c
}
c=0
*_i32(a,uint32(b)+12)=c
g=Fn17703(m,l2,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g<=0{d=c
goto b
}
h= *_i32(a,uint32(b)+12)
if h==0{d=c
goto b
}
f=Fn20062(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{d=c
goto b
}
q=Fn17210(m,f,h,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn17198(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=q
b:u= *_i32(a,uint32(b)+12)
Fn18829(m,u,9133494,97)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=d
d:m.G0=b+16
return i
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133494,177,8983003)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{i=e
goto d
}
a:return 0
}
func Fn21400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,k,f,l,b,d,n,o,p,q,r,g,s,h,t,e int32
var u,v,w,x,y,z,c,A,i int32
_=y
if l3!=0{goto c
}
b=0
if l4&1!=0{goto d
}
i=b
e:return i
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123217,229,8982773)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
d:d=Fn18566(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{c=b
goto b
}
o=Fn18582(m,d,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{c=b
goto b
}
if l5!=0{goto f
}
g:g= *_i32(a,uint32(l0))
if g==0{goto h
}
s= *_i32(a,uint32(g)+4)
h=s
i:t= *_i32(a,uint32(l0))
e=Fn20062(m,t,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{c=b
goto b
}
v= *_i32(a,uint32(l0)+4)
w=Fn21056(m,e,d,v,l0+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn17198(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=w
b:Fn18570(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=c
goto e
f:q=Fn18940(m,l0+8,l5,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=b
goto b
}
goto g
h:h=0
goto i
}
func Fn21403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,k,f,l,b,d,n,o,p,q,r,g,s,h,t,e int32
var u,v,w,x,y,z,c,A,i int32
_=y
if l3!=0{goto c
}
b=0
if l4&1!=0{goto d
}
i=b
e:return i
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123217,233,8982758)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
d:d=Fn18566(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{c=b
goto b
}
o=Fn18490(m,d,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{c=b
goto b
}
if l5!=0{goto f
}
g:g= *_i32(a,uint32(l0))
if g==0{goto h
}
s= *_i32(a,uint32(g)+4)
h=s
i:t= *_i32(a,uint32(l0))
e=Fn20062(m,t,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{c=b
goto b
}
v= *_i32(a,uint32(l0)+4)
w=Fn21056(m,e,d,v,l0+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn17198(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=w
b:Fn18570(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=c
goto e
f:q=Fn18940(m,l0+8,l5,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=b
goto b
}
goto g
h:h=0
goto i
}
func Fn21639(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var b int64
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
Fn18459(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn20067(m,l0+8)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+20)
Fn18831(m,g,h,9130650,374)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+28)
Fn18831(m,j,k,9130650,375)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+32)
o= *_i32(a,uint32(l0)+36)
Fn18831(m,n,o,9130650,376)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
b=0
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
Fn18829(m,l0,9130650,387)
a=m.M
q=m.ExcPending
if q==0{goto c
}
a:return
}
func Fn21754(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var e,d,k,f,g,h,l,b,n,i,j,o,p,a int32
e=0
if l0==e{a=e
goto a
}
if l1&7==0{goto d
}
if l1&2!=0{goto e
}
h=1
if l1&h==0{goto f
}
g:l= *(*int32)(unsafe.Add(c,uint32(l0)+72))
b=base.B2i32(l!=0)
b:n=base.B2i32(l1&4==0)
i=n&b
if l1&4==0{a=i
goto a
}
if b!=0{goto c
}
a=i
a:return a
d:return 1
c:j=0
o= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if o==j{a=j
goto a
}
p= *(*int32)(unsafe.Add(c,uint32(l0)+16))
a=base.B2i32(p!=0)
goto a
f:if l1&4==0{a=h
goto a
}
goto c
e:d=0
k=base.B2i32(l1&1==d)
f= *(*int32)(unsafe.Add(c,uint32(l0)+68))
g=k&base.B2i32(f!=d)
if l1&1==d{b=g
goto b
}
if f!=0{goto g
}
b=g
goto b
}
func Fn21780(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var e,d,k,f,g,h,l,b,n,i,j,o,p,a int32
e=0
if l0==e{a=e
goto a
}
if l1&7==0{goto d
}
if l1&2!=0{goto e
}
h=1
if l1&h==0{goto f
}
g:l= *(*int32)(unsafe.Add(c,uint32(l0)+68))
b=base.B2i32(l!=0)
b:n=base.B2i32(l1&4==0)
i=n&b
if l1&4==0{a=i
goto a
}
if b!=0{goto c
}
a=i
a:return a
d:return 1
c:j=0
o= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if o==j{a=j
goto a
}
p= *(*int32)(unsafe.Add(c,uint32(l0)+16))
a=base.B2i32(p!=0)
goto a
f:if l1&4==0{a=h
goto a
}
goto c
e:d=0
k=base.B2i32(l1&1==d)
f= *(*int32)(unsafe.Add(c,uint32(l0)+64))
g=k&base.B2i32(f!=d)
if l1&1==d{b=g
goto b
}
if f!=0{goto g
}
b=g
goto b
}
func Fn21895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,H,t,u,v,g,h,i,w,x,y,j,z,k,l int32
var n,c,b,d,A,B,I,C,J,D,K,L,o,p,q,E int32
var N,O,F,G,r,s int32
e=0
if l0==e{s=e
goto c
}
if l1==0{s=e
goto c
}
f= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l1)+4)
if f!=H{goto a
}
if l2&3==0{r=1
goto d
}
if l2&2==0{goto b
}
t= *_i32(a,uint32(l0)+144)
if t==0{goto b
}
u= *_i32(a,uint32(l1)+144)
if u==0{goto b
}
v= *_i32(a,uint32(f)+52)
g=0
if v==g{k=g
goto e
}
h=t
i=u
w=v
f:x=int32(*_u8(a,uint32(h)))
y=int32(*_u8(a,uint32(i)))
if x==y{goto g
}
k=x-y
e:if k!=0{goto a
}
h:r=1
d:s=r
c:return s
a:r=0
goto d
b:if l2&1==0{goto a
}
l= *_i32(a,uint32(l0)+148)
if l==0{goto a
}
n= *_i32(a,uint32(l1)+148)
if n==0{goto a
}
c= *_i32(a,uint32(f)+48)
b=0
if c==b{goto i
}
if c!=1{goto j
}
q=b
E=b
k:N=int32(*_u8(a,uint32(l+q)))
O=int32(*_u8(a,uint32(n+q)))
F=E|(N^O)
l:G=F
m:if G==0{goto h
}
goto a
g:j=1
z=w-j
if z!=0{h=h+j
i=i+j
w=z
goto f
}
k=g
goto e
i:G=0
goto m
j:d=b
A=b
n:B=l+d
I=int32(*_u8(a,uint32(B)))
C=n+d
J=int32(*_u8(a,uint32(C)))
D=1
K=int32(*_u8(a,uint32(B+D)))
L=int32(*_u8(a,uint32(C+D)))
o=A|(I^J)|(K^L)
p=d+2
if c&-2!=p{d=p
A=o
goto n
}
if c&1==0{F=o
goto l
}
q=p
E=o
goto k
}
func Fn22002(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,F,r,s,t,g,h,i,u,v,w,j,x,k,G int32
var H,c,b,d,y,z,I,A,J,B,K,L,l,n,o,C int32
var N,O,D,E,p,q int32
e=0
if l0==e{q=e
goto c
}
if l1==0{q=e
goto c
}
f= *_i32(a,uint32(l0)+144)
F= *_i32(a,uint32(l1)+144)
if f!=F{goto a
}
if l2&3==0{p=1
goto d
}
if l2&2==0{goto b
}
r= *_i32(a,uint32(l0)+128)
if r==0{goto b
}
s= *_i32(a,uint32(l1)+128)
if s==0{goto b
}
t= *_i32(a,uint32(f)+44)
g=0
if t==g{k=g
goto e
}
h=r
i=s
u=t
f:v=int32(*_u8(a,uint32(h)))
w=int32(*_u8(a,uint32(i)))
if v==w{goto g
}
k=v-w
e:if k!=0{goto a
}
h:p=1
d:q=p
c:return q
a:p=0
goto d
b:if l2&1==0{goto a
}
G= *_i32(a,uint32(l0)+140)
if G==0{goto a
}
H= *_i32(a,uint32(l1)+140)
if H==0{goto a
}
c= *_i32(a,uint32(f)+44)
b=0
if c==b{goto i
}
if c!=1{goto j
}
o=b
C=b
k:N=int32(*_u8(a,uint32(l0+o)))
O=int32(*_u8(a,uint32(l1+o)))
D=C|(N^O)
l:E=D
m:if E==0{goto h
}
goto a
g:j=1
x=u-j
if x!=0{h=h+j
i=i+j
u=x
goto f
}
k=g
goto e
i:E=0
goto m
j:d=b
y=b
n:z=l0+d
I=int32(*_u8(a,uint32(z)))
A=l1+d
J=int32(*_u8(a,uint32(A)))
B=1
K=int32(*_u8(a,uint32(z+B)))
L=int32(*_u8(a,uint32(A+B)))
l=y|(I^J)|(K^L)
n=d+2
if c&-2!=n{d=n
y=l
goto n
}
if c&1==0{D=l
goto l
}
o=n
C=l
goto k
}
func Fn22182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,h,i,j,d,k,b,e,f,l,n,o,p,g int32
c=0
h= *_i32(a,uint32(l0))
if h==c{goto b
}
b= *_i32(a,uint32(l0)+12)
e=0
f=base.B2i32(b==e)
if f==e{goto c
}
d:if f==0{goto e
}
f:l=Fn22183(m,l0,0,l1,l2,l3,l4,l5,l6)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto g
}
g=c
h:return g
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9133386,131,8499706)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,57,150,d,d)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:base.MemoryFill(m,l0+16,int32(0),b)
goto d
e:base.MemoryFill(m,l0+80,int32(1),b)
goto f
g:if l2|l4|l6==0{goto i
}
o=Fn22183(m,l0,1,l1,l2,l3,l4,l5,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=o
goto h
i:return 1
}
func Fn22238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,p,q,r,b,d,s,e,t,h,i,u,j,v,w,x int32
var y,k,f,z,l,A,B,C,D,n,E,o,c int32
g=0
p=Fn22230(m,l0,l2,15017,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=g
goto b
}
if l1==0{goto c
}
r=int32(*_u8(a,uint32(l1)))
if r!=0{goto e
}
f:v=Fn22247(m,l0,l1,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=g
goto b
}
c:x=int32(*_u8(a,uint32(l0)+16))
y=x&253
*_u8(a,uint32(l0)+16)=uint8(y)
k= *_i32(a,uint32(l0)+340)
if k!=0{l=k
goto d
}
f=Fn17984(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+340)=f
if f!=0{l=f
goto d
}
n=0
g:Fn17985(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
*_i32(a,uint32(l0)+340)=o
c=o
b:return c
a:return 0
e:b=l0+284
d=l1
h:s=int32(*_i8(a,uint32(b)))
e=Fn18778(m,s)
a=m.M
t=int32(*_i8(a,uint32(d)))
h=Fn18778(m,t)
a=m.M
if e!=h{j=h
goto i
}
i=1
u=int32(*_u8(a,uint32(b)))
if u!=0{b=b+i
d=d+i
goto h
}
j=e
i:if e-j==0{goto c
}
goto f
d:A= *_i32(a,uint32(l0)+336)
B=Fn17987(m,l,A,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{c=1
goto b
}
D= *_i32(a,uint32(l0)+340)
n=D
goto g
}
func Fn22305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,p,q,r,b,d,s,e,t,h,i,u,j,v,w,x int32
var y,k,f,z,l,A,B,C,D,n,E,o,c int32
g=0
p=Fn22297(m,l0,l2,15079,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=g
goto b
}
if l1==0{goto c
}
r=int32(*_u8(a,uint32(l1)))
if r!=0{goto e
}
f:v=Fn22314(m,l0,l1,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=g
goto b
}
c:x=int32(*_u8(a,uint32(l0)+16))
y=x&253
*_u8(a,uint32(l0)+16)=uint8(y)
k= *_i32(a,uint32(l0)+336)
if k!=0{l=k
goto d
}
f=Fn17984(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+336)=f
if f!=0{l=f
goto d
}
n=0
g:Fn17985(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
*_i32(a,uint32(l0)+336)=o
c=o
b:return c
a:return 0
e:b=l0+280
d=l1
h:s=int32(*_i8(a,uint32(b)))
e=Fn18778(m,s)
a=m.M
t=int32(*_i8(a,uint32(d)))
h=Fn18778(m,t)
a=m.M
if e!=h{j=h
goto i
}
i=1
u=int32(*_u8(a,uint32(b)))
if u!=0{b=b+i
d=d+i
goto h
}
j=e
i:if e-j==0{goto c
}
goto f
d:A= *_i32(a,uint32(l0)+332)
B=Fn17987(m,l,A,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{c=1
goto b
}
D= *_i32(a,uint32(l0)+336)
n=D
goto g
}
func Fn22395(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,k,l,d,e,n,c,o,f,p,g,q,r,s,h,i int32
var t,j int32
b=Fn18827(m,16,9129874,66)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto e
}
j=0
f:return j
a:return 0
e:if l0==0{goto g
}
l= *_i32(a,uint32(l0)+4)
d=l
h: *_i32(a,uint32(b))=d
if l1!=0{goto i
}
b:c=Fn18468(m,d,l2,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto c
}
f=Fn18458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f==0{g=c
goto d
}
h=c
i=b
j:Fn18470(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j=i
goto f
g:d=0
goto h
d:q= *_i32(a,uint32(b)+4)
Fn18829(m,q,9129874,91)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,b,9129874,92)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=g
i=0
goto j
c:g=0
goto d
i:e=Fn18840(m,l1,9129874,71)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto c
}
goto b
goto b
}
func Fn22442(m*base.Module,l0 int32)int32{a:=m.M
var c,g,b,e,h,i,j,f,k,l,n,o,p,q,r,s int32
var t,u,d int32
c=0
g=m.G0
b=g-80
m.G0=b
*_i32(a,uint32(b)+12)=c
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+24)
if e==0{d=c
goto a
}
h=int32(*_u8(a,uint32(l0)+16))
if h&16==0{goto c
}
l=Fn17994(m,e,b+16,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{d=c
goto a
}
o=int32(*_u8(a,uint32(l0)+16))
p=o&199
*_u8(a,uint32(l0)+16)=uint8(p)
q= *_i32(a,uint32(l0)+156)
r= *_i32(a,uint32(l0)+160)
s= *_i32(a,uint32(b)+12)
t=Fn22443(m,l0,q,r,b+16,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=t
a:m.G0=b+80
return d
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
Fn17929(m,9129927,1171,8803106)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
f=0
Fn17930(m,57,237,f,f)
a=m.M
k=m.ExcPending
if k==0{d=c
goto a
}
b:return 0
}
func Fn22447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,p,q,r,b,d,s,e,t,h,i,u,j,v,w,x int32
var y,z,k,f,A,l,B,C,D,E,n,F,o,c int32
g=0
p=Fn22435(m,l0,l2,15207,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=g
goto b
}
if l1==0{goto c
}
r=int32(*_u8(a,uint32(l1)))
if r!=0{goto e
}
f:v= *_i32(a,uint32(l0)+4)
w=Fn22457(m,l0,l1,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{c=g
goto b
}
c:y=int32(*_u8(a,uint32(l0)+16))
z=y&253
*_u8(a,uint32(l0)+16)=uint8(z)
k= *_i32(a,uint32(l0)+24)
if k!=0{l=k
goto d
}
f=Fn17984(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+24)=f
if f!=0{l=f
goto d
}
n=0
g:Fn17985(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
*_i32(a,uint32(l0)+24)=o
c=o
b:return c
a:return 0
e:b=l0+32
d=l1
h:s=int32(*_i8(a,uint32(b)))
e=Fn18778(m,s)
a=m.M
t=int32(*_i8(a,uint32(d)))
h=Fn18778(m,t)
a=m.M
if e!=h{j=h
goto i
}
i=1
u=int32(*_u8(a,uint32(b)))
if u!=0{b=b+i
d=d+i
goto h
}
j=e
i:if e-j==0{goto c
}
goto f
d:B= *_i32(a,uint32(l0)+20)
C=Fn17987(m,l,B,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{c=1
goto b
}
E= *_i32(a,uint32(l0)+24)
n=E
goto g
}
func Fn22761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var l,n,o,b,f,c,d,g,p,h,q,i,j,e,k int32
var r,s,t,u int64
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
b=o-16
m.G0=b
if l2!=0{goto b
}
c:m.G0=b+16
return
a:base.Wasm_trap_unreachable()
for{}
b:f=b|1
c=l0
d=l1
g=l2
d:r= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+8)=r
s= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=s
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
h=int32(*_u8(a,uint32(c)))
q=int32(*_u8(a,uint32(l4)))
i=h^q
*_u8(a,uint32(d))=uint8(i)
t= *_i64(a,uint32(f)+7)
*_i64(a,uint32(l4)+7)=t
u= *_i64(a,uint32(f))
*_i64(a,uint32(l4))=u
if l5!=0{goto f
}
j=h
g: *_u8(a,uint32(l4)+15)=uint8(j)
e=1
k=g-e
if k!=0{c=c+e
d=d+e
g=k
goto d
}
goto c
e:return
f:j=i
goto g
}
func Fn22844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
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
Fn22759(m,g,e,i,v,l0+32,c+12,int32(uint32(w)>>(uint(q)%32))&q,x)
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
func Fn22962(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n,o,p,q,r int32
var s,t,u int32
_,_=o,q
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:u=m.G0
m.G0=u+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+8)
if g!=0{goto e
}
f:j= *(*int32)(unsafe.Add(a,_consts[174]))
if j!=0{goto g
}
h:s= *(*int32)(unsafe.Add(a,_consts[175]))
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
e:b=12
i:h= *_i32(a,uint32(l0+b))
Fn22962(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=b+4
if c!=512{b=c
goto i
}
goto f
a:return
g:k= *(*int32)(unsafe.Add(a,_consts[176]))
l=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=28166848
p= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=p-l
q=28166884
r= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=r-1
goto h
}
func Fn23007(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,i,b,j,k,l,n,o,g,p,c,q,d,h,r,e int32
f=Fn23274(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
switch f{case 0:goto d
default:e=f
case 16:goto e
}
b:return e
c:e=0
goto b
e: *_i32(a,uint32(l1))=1
goto c
d: *_i32(a,uint32(l1))=0
f:b= *_i32(a,uint32(l0)+116)
j=int32(*_u8(a,uint32(b)+8))
if j!=0{goto c
}
k= *_i32(a,uint32(b)+56)
l=int32(*_u16(a,uint32(b)+26))
n= *_i32(a,uint32(b)+64)
o=int32(*_u16(a,uint32(l0)+70))
g=n+o<<1
p=int32(*_u8(a,uint32(g)))
c=8
q=int32(*_u8(a,uint32(g)+1))
d= *_i32(a,uint32(k+l&(p<<(uint(c)%32)|q)))
h=Fn23290(m,l0,int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(d,c))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h==0{goto f
}
e=h
goto b
a:return 0
}
func Fn23102(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,b,g,h,i,q,j,c,k,r,s,l,n,o,f int32
var p int32
if l2!=0{goto b
}
if l4!=0{goto c
}
o=0
d:f=o
e:if f!=0{goto f
}
p=l1-l3
g:return p
b:if l4==0{goto h
}
if l1<l3{goto i
}
d=l3
j:if 0<d{goto k
}
l:return l1-l3
h:return 1
a:f=l-n
goto e
m:r=int32(*_u8(a,uint32(b)))
s=int32(*_u8(a,uint32(r)+uint32(_consts[179])))
l=0
n=s
goto a
i:d=l1
goto j
k:e=l2
b=l4
g=d+1
n:h=int32(*_u8(a,uint32(e)))
if h==0{goto m
}
i=int32(*_u8(a,uint32(h)+uint32(_consts[179])))
q=int32(*_u8(a,uint32(b)))
j=int32(*_u8(a,uint32(q)+uint32(_consts[179])))
if i!=j{l=i
n=j
goto a
}
c=1
k=g-c
if uint32(c)<uint32(k){e=e+c
b=b+c
g=k
goto n
}
goto l
c:o= -1
goto d
f:p=f
goto g
}
func Fn23117(m*base.Module,l0 int64)int32{u:=m.M
var h,i,j,b,k,l,n,o,c,t,p int32
var d,q,a,e,r,f,s,g int64
if 8<=uint64(l0){goto b
}
if uint64(l0)<2{p=0
goto c
}
f=l0
n=40
d:s=f<<1
o=n-10
if uint64(f)<4{f=s
n=o
goto d
}
g=s
c=o
a:t=int32(*(*uint16)(unsafe.Add(u,uint32(base.I32_wrap_i64(g)&7<<1)+uint32(_consts[180]))))
p=c+t-10
c:return base.I32_extend16_s(p)
b:h=40
if 256<=uint64(l0){goto e
}
a=l0
b=h
f:if uint64(a)<16{g=a
c=b
goto a
}
e=a
k=b
g:r=int64(uint64(e)>>1)
l=k+10
if 31<uint64(e){e=r
k=l
goto g
}
g=r
c=l
goto a
e:d=l0
i=h
h:q=int64(uint64(d)>>4)
j=i+40
if 4095<uint64(d){d=q
i=j
goto h
}
a=q
b=j
goto f
}
func Fn23162(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,c,f,j,k,l,g int32
var n,e,h,o,d int64
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
if l1!=36{goto b
}
e= *_i64(a,uint32(l2))
h= *_i64(a,uint32(c))
if h<=e{goto c
}
if 0<=e{d=h
goto a
}
o= *_i64(a,uint32(c)+16)
d=o
a: *_i64(a,uint32(c)+16)=d
*_i64(a,uint32(l2))=d
d:g=0
e:m.G0=b+16
return g
b:f=12
if l1!=f{g=f
goto e
}
j= *_i32(a,uint32(c)+24)
n= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=n
*_i32(a,uint32(b))=j
k=Fn22877(m,9531655,b)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l2))=k
goto d
}
return 0
c:d=e
goto a
}
func Fn23528(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,b,e,f,r,g,s,t,u,d,v,w,x int32
var y,c,h,i,z,j,A,B,C,D,k,E,F,l,G,H int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
if l1==0{goto a
}
q= *_i32(a,uint32(l1))
if q<=0{goto a
}
b=l1+52
e=0
f:f=b-28
r= *_i32(a,uint32(f))
if 0<=r{goto b
}
g= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=g+1
*_i32(a,uint32(f))=g
s=int32(*_u8(a,uint32(b-31)))
if s&4==0{goto b
}
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t))
d= *_i32(a,uint32(u)+24)
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
if d==0{goto c
}
y= *_i32(a,uint32(d))
if y<=0{goto c
}
c=d+52
h=0
h:i=c-28
z= *_i32(a,uint32(i))
if 0<=z{goto d
}
j= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=j+1
*_i32(a,uint32(i))=j
A=int32(*_u8(a,uint32(c-31)))
if A&4==0{goto d
}
B= *_i32(a,uint32(c))
C= *_i32(a,uint32(B))
D= *_i32(a,uint32(C)+24)
Fn23528(m,l0,D)
a=m.M
d:k=h+1
E= *_i32(a,uint32(d))
if k<E{c=c+48
h=k
goto h
}
c:F=m.G0
m.G0=F+32
b:l=e+1
G= *_i32(a,uint32(l1))
if l<G{b=b+48
e=l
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
func Fn23680(m*base.Module,l0 int32){a:=m.M
var p,q,r,g,d,h,b,s,i,t,e,u,v,w,j,f int32
var k,c,x,l,y,z,n,A,o,B int32
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
if l0==0{goto a
}
g= *_i32(a,uint32(l0))
if g<=0{goto a
}
d=0
d:h=l0+8+d<<4
e:b= *_i32(a,uint32(h))
s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=s| -2147483648
i=int32(*_u8(a,uint32(b)))
if i!=173{goto f
}
h=b+12
goto e
c:base.Wasm_trap_unreachable()
for{}
g:B=m.G0
m.G0=B+32
return
a:goto g
f:if i==139{goto h
}
i:o=d+1
if o!=g{d=o
goto d
}
goto a
h:t= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(t)+20)
u=m.G0
v=m.G4
if u-v<65536{goto j
}
w=m.G0
m.G0=w-32
if e==0{goto b
}
j= *_i32(a,uint32(e))
if j<=0{goto b
}
f=0
k:k=e+8+f<<4
l:c= *_i32(a,uint32(k))
x= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=x| -2147483648
l=int32(*_u8(a,uint32(c)))
if l!=173{goto m
}
k=c+12
goto l
j:base.Wasm_trap_unreachable()
for{}
n:A=m.G0
m.G0=A+32
goto i
b:goto n
m:if l==139{goto o
}
p:n=f+1
if n!=j{f=n
goto k
}
goto b
o:y= *_i32(a,uint32(c)+20)
z= *_i32(a,uint32(y)+20)
Fn23680(m,z)
a=m.M
goto p
}
func Fn23704(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,l,c,e,f,n,o,g,h,p,q,i,j,r,k int32
var s,t,u,v,w int32
d=0
b= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(b))
if d<l{goto d
}
e:t=int32(*_u8(a,uint32(l1)+5))
if t&16!=0{goto f
}
v=Fn23461(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return v
d:c=b+8
e=d
g:f= *_i32(a,uint32(c))
n=Fn23652(m,0,l1,f,-1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 1<uint32(n){goto b
}
g= *_i32(a,uint32(l0))
h=Fn23081(m,g,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{j=h
goto c
}
q= *_i32(a,uint32(g))
i= *_i32(a,uint32(q)+8)
if i!=0{j=i
goto c
}
return 1
b:k=e+1
s= *_i32(a,uint32(b))
if k<s{c=c+16
e=k
goto g
}
goto e
a:return 0
c:r= *_i32(a,uint32(j)+12)
if r!=15583{goto b
}
return 1
f:u=0
*_u16(a,uint32(l0)+20)=uint16(u)
return 2
}
func Fn23847(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,c,e,j,k,l,b,n,o,p,q int32
var r,s,d,f float64
var t int64
g= *_i32(a,uint32(l2))
h=Fn23035(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if uint32(h-3)<4294967294{goto c
}
c= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(c)+16))
if e&8!=0{goto e
}
if e&36!=0{goto f
}
if e&18==0{d=float64(0)
goto b
}
s=Fn22865(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=s
b:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+8)
f=m.T0[l].(func(*base.Module,float64)float64)(m,d)
a=m.M
b= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(b)+17))
if n&144!=0{goto g
}
p=1
*_u16(a,uint32(b)+16)=uint16(p)
d:if base.F64_ne(f,f)!=0{goto c
}
q=8
*_u16(a,uint32(b)+16)=uint16(q)
*_f64(a,uint32(b))=f
c:return
a:return
e:r= *_f64(a,uint32(c))
d=r
goto b
f:t= *_i64(a,uint32(c))
d=base.F64_convert_i64_s(t)
goto b
g:Fn22918(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
goto d
}
func Fn23852(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,c,e,k,d,l,n,o int32
var p,q,b,g float64
var r,f int64
h= *_i32(a,uint32(l2))
i=Fn23035(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 4294967294<=uint32(i-3){goto c
}
d:return
a:return
c:c= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(c)+16))
if e&8!=0{goto e
}
if e&36!=0{goto f
}
if e&18==0{b=float64(0)
goto b
}
q=Fn22865(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=q
b:g=float64(0)
if base.F64_lt(b,g)!=0{goto g
}
f=base.I64_extend_i32_u(base.F64_gt(b,g))
h:d= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(d)+17))
if l&144!=0{goto i
}
o=4
*_u16(a,uint32(d)+16)=uint16(o)
*_i64(a,uint32(d))=f
goto d
e:p= *_f64(a,uint32(c))
b=p
goto b
f:r= *_i64(a,uint32(c))
b=base.F64_convert_i64_s(r)
goto b
g:f= -1
goto h
i:Fn22916(m,d,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
}
func Fn23925(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,c,j,d,k,l,n,o,e,p,q,r,f int32
var s,t,u,v,w int32
_,_=q,t
g= *_i32(a,uint32(l2))
b=Fn23915(m,l0,g,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
d:return
a:return
c:i= *_i32(a,uint32(l2)+4)
c=Fn23915(m,l0,i,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto e
}
f:Fn23411(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
e:d=0
k=Fn23926(m,b,d,c,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
switch k{case 0:goto g
default:case 3:goto h
case 4:goto i
}
f=1
*_i32(a,uint32(l0)+20)=f
s= *_i32(a,uint32(l0))
t=Fn22917(m,s,9243949,-1,f,-1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:Fn23411(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto f
i:e=1
*_i32(a,uint32(l0)+20)=e
p= *_i32(a,uint32(l0))
q=Fn22917(m,p,8693949,-1,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
h:Fn22993(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
g:Fn23916(m,l0,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn23954(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,i,c,j,k,l,n,d,e,f,o,p,q,g,r int32
if l2==0{goto a
}
b:c= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(c)+56)
k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(c)+52)
n=base.I32_rem_u_s(k,l)
d=j+n<<2
c:e= *_i32(a,uint32(d))
f=e+16
if e!=l1{d=f
goto c
}
o= *_i32(a,uint32(f))
*_i32(a,uint32(d))=o
p= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=p-1
Fn23955(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
return
e: *_i32(a,uint32(l1)+28)=b+20
g= *_i32(a,uint32(b)+44)
*_i32(a,uint32(g)+28)=l1
*_i32(a,uint32(l1)+24)=g
r= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=r+1
*_i32(a,uint32(b)+44)=l1
return
a:b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+4)
if uint32(h)<=uint32(i){goto e
}
goto b
d:return
}
func Fn23986(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,h,l,n,i,o,p,g,b,q,c,r,d,e int32
var s,j int64
f=0
k= *_i32(a,uint32(l0)+12)
h=Fn23987(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if h!=0{d=f
e=h
goto b
}
n= *_i32(a,uint32(k)+16)
i=7
o=Fn22857(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{d=f
e=i
goto b
}
g=n<<2+120
b=Fn22859(m,base.I64_extend_i32_u(g))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{d=f
e=i
goto b
}
c= *_i32(a,uint32(l0)+24)
if g!=0{goto c
}
d: *_i32(a,uint32(b)+8)=b+120
r= *_i32(a,uint32(c)+52)
*_i32(a,uint32(c)+52)=b
*_i32(a,uint32(b)+4)=r
s= *_i64(a,uint32(c)+32)
j=s+1
*_i64(a,uint32(c)+32)=j
*_i64(a,uint32(b)+16)=j
d=b
e=0
b: *_i32(a,uint32(l1))=d
return e
a:return 0
c:base.MemoryFill(m,b,int32(0),g)
goto d
}
func Fn24039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,n,i,b,d,e,f,g,j,o,p,k,l,h int32
c=0
n= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(n)+40)
if i==c{h=c
goto a
}
b=i
d:d= *_i32(a,uint32(b)+4)
if l2==0{goto e
}
if d==0{goto b
}
e=d
f=l2
f:g=int32(*_u8(a,uint32(f)))
j=int32(*_u8(a,uint32(e)))
if g==j{goto g
}
o=int32(*_u8(a,uint32(g)+uint32(_consts[179])))
p=int32(*_u8(a,uint32(j)+uint32(_consts[179])))
if o!=p{goto b
}
h:k=1
e=e+k
f=f+k
goto f
a:return h
i:h=c
goto a
b:l= *_i32(a,uint32(b)+20)
if l!=0{b=l
goto d
}
goto i
c: *_i32(a,uint32(l3))=15698
*_i32(a,uint32(l4))=b
h=1
goto a
e:if d==0{goto c
}
goto b
g:if g!=0{goto h
}
goto c
goto c
}
func Fn24101(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,g,w,ab,ac,x,ad,ae,h,af,b,ag,ah,ai,y,z int32
var A,l,B,aj,C,n,ak,al,am,i,D,o,E,F,G,an int32
var ao,p,q,r,H,I,ap,e,J,aq,ar,as,K,c,d,s int32
var L,N,O,t,P,f,Q,j,R,u,S,T,v,k,U,V int32
var W,X,Y,at,Z,au int32
var av,aw,ax int64
aa=m.G0
g=aa-16
m.G0=g
w= *_i32(a,uint32(l1)+56)
if 0<w{goto e
}
Fn24089(m,l0,l1)
a=m.M
au=m.ExcPending
if au!=0{goto f
}
g:m.G0=g+16
return
e:ab= *_i32(a,uint32(l1)+12)
ac= *_i32(a,uint32(ab))
x=w-1
*_i32(a,uint32(l1)+56)=x
ad= *_i32(a,uint32(l1)+64)
av=int64(*_i32(a,uint32(ad+x<<2)))
*_i64(a,uint32(l1)+24)=av
ae=m.G0
h=ae-16
m.G0=h
af= *_i32(a,uint32(l0)+44)
if af==0{goto h
}
i:m.G0=h+16
J= *_i32(a,uint32(l1)+24)
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+68)
if ar!=1{goto j
}
K=J
k:c=K+ac
d=g+8
s=int32(*_i8(a,uint32(c)))
if 0<=s{goto l
}
L=255
N=s&L
O=int32(*_i8(a,uint32(c)+1))
t=O&L
if 0<=O{goto m
}
P=int32(*_i8(a,uint32(c)+2))
f=(P&127|N<<14)&2080895
if 0<=P{goto n
}
Q=int32(*_i8(a,uint32(c)+3))
j=(t<<14|Q&127)&2080895
if 0<=Q{goto o
}
R=int32(*_u8(a,uint32(c)+4))
u=R|f<<14
S=base.I32_extend8_s(R)
if 0<=S{goto p
}
T=int32(*_i8(a,uint32(c)+5))
v=T&255|j<<14
k=j|f<<7
if 0<=T{goto q
}
U=int32(*_i8(a,uint32(c)+6))
V=U&255|u<<14
if 0<=U{goto r
}
W=int32(*_i8(a,uint32(c)+7))
X=W&255|v<<14
Y=V&2080895
if 0<=W{goto s
}
at=int32(*_u8(a,uint32(c)+8))
Z=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(X<<8&532709120|(at|Y<<(uint(Z)%32)))|base.I64_extend_i32_u(int32(uint32(S)>>3)&Z|k<<4)<<32
a:aw= *_i64(a,uint32(l1)+88)
ax= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l1)+88)=aw-ax
goto g
h:b= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag)+68)
if ah==1{goto t
}
al= *_i32(a,uint32(l1)+12)
am= *_i32(a,uint32(al))
i=am+b
D=int32(*_i8(a,uint32(i)))
o=D&255
if 0<=D{goto u
}
E=int32(*_i8(a,uint32(i)+1))
F=E&255
if 0<=E{goto v
}
G=int32(*_i8(a,uint32(i)+2))
if 0<=G{goto w
}
an=Fn24086(m,i,h+8)
a=m.M
ao= *_i32(a,uint32(h)+8)
p=an
q=ao&2147483647
c:r=q
H=p+b
x:I=1
*_i32(a,uint32(l1)+96)=int32(uint32(r)>>(uint(I)%32))
ap=r&I
*_u8(a,uint32(l1)+100)=uint8(ap)
e=H
b: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(e)
goto i
t:ai=0
*_u8(a,uint32(l1)+100)=uint8(ai)
*_i32(a,uint32(l1)+96)=1
y= *_i32(a,uint32(l1)+52)
z= *_i32(a,uint32(l1)+12)
A= *_i32(a,uint32(z)+8)
if y<A{goto y
}
l=A
z:if l<=b{goto A
}
B= *_i32(a,uint32(z))
aj=int32(*_u8(a,uint32(B+b)))
if aj!=0{goto B
}
C=1
*_u8(a,uint32(l1)+100)=uint8(C)
n=b+C
if l<=n{goto d
}
ak=int32(*_u8(a,uint32(n+B)))
if ak!=0{goto d
}
*_i32(a,uint32(l1)+96)=1
e=b+2
goto b
y:l=y
goto z
A:e=b
goto b
B:e=b
goto b
d: *_i32(a,uint32(l1)+96)=0
e=n
goto b
u:r=o
H=b+1
goto x
v:p=2
q=o<<7&16256|F
goto c
w:p=3
q=F<<7&16256|o<<14&2080768|G
goto c
j:as= *_i32(a,uint32(l1)+96)
K=as+J
goto k
l: *_i64(a,uint32(d))=base.I64_extend_i32_u(s)&255
goto a
m: *_i64(a,uint32(d))=base.I64_extend_i32_u(N<<7&16256|t)
goto a
n: *_i64(a,uint32(d))=base.I64_extend_i32_u(f|t<<7&16256)
goto a
o: *_i64(a,uint32(d))=base.I64_extend_i32_u(j|f<<7)
goto a
p: *_i64(a,uint32(d))=base.I64_extend_i32_u(u|j<<7)|base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(v|u<<7&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
goto a
r: *_i64(a,uint32(d))=base.I64_extend_i32_u(V&-266354561|v<<7&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
goto a
s: *_i64(a,uint32(d))=base.I64_extend_i32_u(X&-266354561|Y<<7)|base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
goto a
f:return
}
func Fn24233(m*base.Module,l0 int32)int32{a:=m.M
var h,e,b,c,i,f,j,d,k,l,n,o,p,q,r,s int32
var t,g int64
_=o
h=int32(*_u8(a,uint32(l0)+6))
if h==0{goto b
}
e=0
*_u8(a,uint32(l0)+6)=uint8(e)
b= *_i32(a,uint32(l0)+36)
if b==e{goto b
}
c= *_i32(a,uint32(b))
t= *_i64(a,uint32(b)+136)
if 0<t{goto d
}
e:f=Fn22911(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
*_i32(a,uint32(b)+36)=d
k=1
*_u8(a,uint32(b)+151)=uint8(k)
g=0
*_i64(a,uint32(b)+40)=g
l=65282
*_u16(a,uint32(b)+148)=uint16(l)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=g
*_i32(a,uint32(b)+48)=d
if f==d{goto f
}
c:o=Fn22912(m,c,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:Fn24234(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn24231(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
d:Fn22910(m,c,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return 0
f:n=int32(*_u8(a,uint32(c)+87))
if n==0{goto b
}
goto c
goto c
}
func Fn24347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,k,b,c,f,l,g,h,i,j int32
d=l3
e=0
*_u16(a,uint32(l0)+4)=uint16(e)
if l2==e{goto b
}
b=l2
c:if uint32(d-16410)<4294967270{goto a
}
if b==0{goto a
}
c=int32(*_u16(a,uint32(b)+84))
if c==0{goto d
}
f=c<<1
e:l=int32(*_u16(a,uint32(f+(b+84))))
if d==l{goto a
}
g=f-2
if g!=0{f=g
goto e
}
if 14<uint32(c){goto a
}
h=c
f:i=1
*_u16(a,uint32(b+h<<(uint(i)%32))+86)=uint16(d)
*_i32(a,uint32(l0))=b
j=c+i
*_u16(a,uint32(b)+84)=uint16(j)
*_u16(a,uint32(l0)+4)=uint16(j)
a:return
b:if l1==0{goto a
}
k= *_i32(a,uint32(l1)+20)
b=k
goto c
d:h=e
goto f
}
func Fn24438(m*base.Module,l0 int32){a:=m.M
var d,e,c,b,f,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,g int32
if l0!=0{goto b
}
c:return
b:d=0
d:e= *_i32(a,uint32(l0+d<<4))
if e!=0{goto e
}
f:g=d+1
if g!=63{d=g
goto d
}
*_i32(a,uint32(l0)+1016)=0
goto c
e:c=e
g:b= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+12)
Fn24677(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+44)
j= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+40)
n= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+32)
q= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+36)
t= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f!=0{c=f
goto g
}
goto f
a:return
}
func Fn24460(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,e,c,k,l,n,o,p,q,r,s,d int32
var t,u,v,w,b,x int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+17))
if i&1==0{goto d
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto e
}
t= *_i32(a,uint32(d))
u= *_i32(a,uint32(t)+24)
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,d,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
b:x=m.G0
m.G0=x+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(j))
c=Fn24334(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{goto f
}
r=Fn24996(m,l1,l2,c,2,1)
a=m.M
s=m.ExcPending
if s==0{b=r
goto b
}
a:return 0
f:l= *_i32(a,uint32(e)+120)
if l==1{goto g
}
p=Fn24996(m,l1,l2,c,1,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
g:n=Fn24996(m,l1,l2,c,2,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
goto b
e:b=0
goto b
}
func Fn24461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,j,f,k,c,d,l,n,g,e,o,p,q,r,b int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
f= *_i32(a,uint32(l0)+8)
if f!=0{goto d
}
c=0
e:switch l2-11{case 0:goto f
default:case 4:goto g
}
b:e= *_i32(a,uint32(l0)+4)
if e==0{goto h
}
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+52)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l1,l2,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
b=q
a:s=m.G0
m.G0=s+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(f))
c=k
goto e
g:g=0
*_i32(a,uint32(l4))=g
b=g
goto a
f:if c==0{goto b
}
d= *_i32(a,uint32(c))
if d==0{goto b
}
l=int32(*_u16(a,uint32(d)+20))
*_i32(a,uint32(l3))=l
n= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l4))=n
b=0
goto a
h:b=48
goto a
i:return 0
}
func Fn24518(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,e,f,u,A,B,C,b,n,c,d,D,v,g,o,p int32
var q,w,E,F,G,x,r,s,h,y,i,j,k,H,I,J int32
var z,l,K,L,N int32
t= *_i32(a,uint32(l0+4))
if t!=0{goto f
}
g:return
f:e=t
h:f= *_i32(a,uint32(e)+4)
u= *_i32(a,uint32(e)+12)
A= *_i32(a,uint32(f)+8)
if l2!=A{goto a
}
B=int32(*_u16(a,uint32(l1)+20))
C=int32(*_u16(a,uint32(f)+4))
if B!=C{goto a
}
b= *_i32(a,uint32(l1)+4)
n=Fn37997(m,b)
a=m.M
c= *_i32(a,uint32(f))
d=Fn37997(m,c)
a=m.M
if n!=0{goto i
}
v=0
j:if v!=d{goto a
}
if b==0{goto d
}
if c==0{goto d
}
g=int32(*_u8(a,uint32(b)))
if d==0{goto k
}
if g==0{goto l
}
o=b+1
p=c
q=d
w=g
m:E=int32(*_u8(a,uint32(w)+uint32(_consts[182])))
F=int32(*_u8(a,uint32(p)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[182])))
if E!=G{goto n
}
x=1
r=p+x
s=q-x
h=int32(*_u8(a,uint32(o)))
if h==0{i=r
j=h
k=s
goto b
}
y=1
if q!=y{o=o+y
p=r
q=s
w=h
goto m
}
i=r
j=h
k=s
b:if k==0{goto o
}
H=int32(*_u8(a,uint32(j)+uint32(_consts[182])))
I=int32(*_u8(a,uint32(i)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[182])))
l=base.B2i32(H==J)
c:if l==0{goto a
}
Fn24677(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
L= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[L].(func(*base.Module,int32))(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto e
}
a:if u!=0{e=u
goto h
}
goto g
i:D=int32(*_u8(a,uint32(n+b-1)))
v=n-base.B2i32(D==46)
goto j
d:z=0
l=base.B2i32(b|c==z)&base.B2i32(d!=z)
goto c
k:i=c
j=g
k=d
goto b
l:i=c
j=g
k=d
goto b
n:l=0
goto c
o:l=1
goto c
e:return
}
func Fn24561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,d,c,h,i,j,k,l,n,o,p,q,b,r int32
_=p
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l2&1!=0{goto d
}
d=0
e:if d==0{goto f
}
l= *_i32(a,uint32(l1)+16)
switch l{case 0:goto g
default:case 4:goto h
}
p=Fn15010(m,l1+16408)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
g:b=23
b:r=m.G0
m.G0=r+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:d=l4
goto e
f:c= *_i32(a,uint32(l1)+4)
if c==0{goto i
}
h= *_i32(a,uint32(c))
i= *_i32(a,uint32(h)+16)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,l2,l3,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
goto b
i:b=23
goto b
a:return 0
h: *_i32(a,uint32(l1)+uint32(_consts[183]))=l4
*_i32(a,uint32(l1)+uint32(_consts[184]))=l3
n=Fn24558(m,l0,l1,l2,4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
goto b
}
func Fn24593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var al,am,an,Q,b,f,y,z,A,R,ao,ap,aq,S,B,C int32
var g,T,h,i,j,ar,as,at,U,k,V,W,X,D,e,Y int32
var c,l,E,F,G,Z,au,av,aw,aa,H,I,n,ab,o,p int32
var q,ax,ay,az,ac,r,ad,J,aA,ae,d,s,K,L,N,af int32
var aB,aC,aD,ag,O,P,t,ah,u,v,w,aE,aF,aG,ai,x int32
var aj,ak int32
al= *_i32(a,uint32(l1)+36)
am=int32(*_u8(a,uint32(al)+10))
if am&4!=0{goto i
}
W=2
X= *_i32(a,uint32(l0)+748)
if X==0{J=W
goto g
}
D=X
j:e= *_i32(a,uint32(D))
Y=Fn37997(m,e)
a=m.M
if uint32(Y)<uint32(l3){goto k
}
c=l3
l:if e==0{goto h
}
if l2==0{goto h
}
l=int32(*_u8(a,uint32(e)))
if c==0{goto m
}
if l==0{goto n
}
E=e+1
F=l2
G=c
Z=l
o:au=int32(*_u8(a,uint32(Z)+uint32(_consts[182])))
av=int32(*_u8(a,uint32(F)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[182])))
if au!=aw{goto p
}
aa=1
H=F+aa
I=G-aa
n=int32(*_u8(a,uint32(E)))
if n==0{o=H
p=n
q=I
goto a
}
ab=1
if G!=ab{E=E+ab
F=H
G=I
Z=n
goto o
}
o=H
p=n
q=I
a:if q==0{goto q
}
ax=int32(*_u8(a,uint32(p)+uint32(_consts[182])))
ay=int32(*_u8(a,uint32(o)))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[182])))
r=base.B2i32(ax==az)
b:if r==0{goto r
}
if 4<uint32(l3){ak=1
goto s
}
J=0
g:aA=9437747
ae=5
if uint32(ae)<=uint32(l3){goto t
}
d=l3
u:if l2==0{goto v
}
s=int32(*(*uint8)(unsafe.Add(a,_consts[185])))
if d==0{goto w
}
if s==0{goto x
}
K=9437748
L=l2
N=d
af=s
y:aB=int32(*_u8(a,uint32(af)+uint32(_consts[182])))
aC=int32(*_u8(a,uint32(L)))
aD=int32(*_u8(a,uint32(aC)+uint32(_consts[182])))
if aB!=aD{goto z
}
ag=1
O=L+ag
P=N-ag
t=int32(*_u8(a,uint32(K)))
if t==0{u=O
v=t
w=P
goto c
}
ah=1
if N!=ah{K=K+ah
L=O
N=P
af=t
goto y
}
u=O
v=t
w=P
c:if w==0{goto A
}
aE=int32(*_u8(a,uint32(v)+uint32(_consts[182])))
aF=int32(*_u8(a,uint32(u)))
aG=int32(*_u8(a,uint32(aF)+uint32(_consts[182])))
x=base.B2i32(aE==aG)
d:if x!=0{goto B
}
aj=J
C:ak=aj
s:return ak
i:an=9437753
Q=5
if uint32(Q)<=uint32(l3){goto D
}
b=l3
E:if l2==0{goto F
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if b==0{goto G
}
if f==0{goto H
}
y=9437754
z=l2
A=b
R=f
I:ao=int32(*_u8(a,uint32(R)+uint32(_consts[182])))
ap=int32(*_u8(a,uint32(z)))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[182])))
if ao!=aq{goto J
}
S=1
B=z+S
C=A-S
g=int32(*_u8(a,uint32(y)))
if g==0{h=B
i=g
j=C
goto e
}
T=1
if A!=T{y=y+T
z=B
A=C
R=g
goto I
}
h=B
i=g
j=C
e:if j==0{goto K
}
ar=int32(*_u8(a,uint32(i)+uint32(_consts[182])))
as=int32(*_u8(a,uint32(h)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[182])))
k=base.B2i32(ar==at)
f:if k!=0{goto L
}
V=2
M:return V
D:b=Q
goto E
F:U=0
k=base.B2i32(an|l2==U)&base.B2i32(b!=U)
goto f
G:h=l2
i=f
j=b
goto e
H:h=l2
i=f
j=b
goto e
J:k=0
goto f
K:k=1
goto f
L:V=base.B2i32(4<uint32(l3))
goto M
k:c=Y
goto l
h:ac=0
r=base.B2i32(e|l2==ac)&base.B2i32(c!=ac)
goto b
m:o=l2
p=l
q=c
goto a
n:o=l2
p=l
q=c
goto a
p:r=0
goto b
q:r=1
goto b
r:ad= *_i32(a,uint32(D)+4)
if ad!=0{D=ad
goto j
}
J=W
goto g
t:d=ae
goto u
v:ai=0
x=base.B2i32(aA|l2==ai)&base.B2i32(d!=ai)
goto d
w:u=l2
v=s
w=d
goto c
x:u=l2
v=s
w=d
goto c
z:x=0
goto d
A:x=1
goto d
B:aj=base.B2i32(4<uint32(l3))
goto C
}
func Fn24822(m*base.Module,l0 int32)int32{b:=m.M
var i,a,f,d,c,j,k,l,n,g,h,o,e int32
i=m.G0
a=i-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=10000
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int64)(unsafe.Add(b,uint32(a)))=0
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if f==0{goto b
}
d=l0
c=f
f:if uint32((c-127)&255)<162{goto c
}
switch c-34{case 0,5:goto c
case 1,2,3,4:goto a
default:}
if c!=92{goto a
}
c:j=Fn25394(m,a,9165863,1)
b=m.M
k=m.ExcPending
if k!=0{goto d
}
if j==0{goto a
}
e=0
e:m.G0=a+16
return e
b:o= *(*int32)(unsafe.Add(b,uint32(a)))
e=o
goto e
g:e=0
goto e
a:l=Fn25394(m,a,d,1)
b=m.M
n=m.ExcPending
if n!=0{goto d
}
if l==0{goto h
}
goto g
d:return 0
h:g=d+1
h=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if h==0{goto b
}
d=g
c=h
goto f
}
func Fn24864(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,g,b,d,h,e,i,j,k,f,l,n,o int32
c=l2
g=m.G0
b=g-16
m.G0=b
if l0==0{goto a
}
d=int32(*_u8(a,uint32(l1)+152))
if d==c{goto a
}
h=int32(*_u8(a,uint32(l0)+1075))
if h&64==0{goto a
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[187]))
if k<=0{goto a
}
c:f=2
l= *_i32(a,uint32(c<<(uint(f)%32))+uint32(_consts[188]))
*_i32(a,uint32(b)+4)=l
n= *_i32(a,uint32(d<<(uint(f)%32))+uint32(_consts[188]))
*_i32(a,uint32(b))=n
Fn24498(m,l0,9158798,b)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
a: *_u8(a,uint32(l1)+152)=uint8(c)
m.G0=b+16
return
b:i= *_i32(a,uint32(e)+4)
if i<=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[187]))
if 0<j{goto c
}
goto a
d:return
}
func Fn24920(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var j,a,e,k,d,f,g,l,h,n,o,p,i,b int32
j=m.G0
a=j-1040
m.G0=a
e=Fn24524(m,l0,8398516)
c=m.M
k=m.ExcPending
if k!=0{goto b
}
if e==0{goto c
}
d=e+16
f= *(*int32)(unsafe.Add(c,uint32(d)+4))
if uint32(l1)<=uint32(f){goto d
}
g=Fn25146(m,l0,a+16,l1-f,a+12)
c=m.M
l=m.ExcPending
if l!=0{goto b
}
if g!=0{b=g
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(a)+12))
if h==0{goto e
}
n=Fn25394(m,d,a+16,h)
c=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto f
}
p= *(*int32)(unsafe.Add(c,uint32(d)+4))
if uint32(p)<uint32(l1){goto g
}
i=0
h:b=i
a:m.G0=a+1040
return b
b:return 0
c:b=2
goto a
d:b=0
goto a
e:b=56
goto a
f:b=27
goto a
g:i=81
goto h
}
func Fn25121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,o,p,h,q,i,r,j,s,c,t,k,d,u,v int32
var w,x,b,l,y,n,e int32
f= *_i32(a,uint32(l0)+16)
g=Fn25192(m,f,8746177)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=0
*_u8(a,uint32(l1))=uint8(p)
if g!=0{j=g
goto c
}
h=Fn25122(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{e=h
goto b
}
i=Fn25192(m,f,8746177)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i!=0{j=i
goto c
}
return 71
a:return 0
b:return e
c:s= *_i32(a,uint32(l0)+16)
c=Fn25192(m,s,8746177)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=0
*_u8(a,uint32(l1))=uint8(k)
if c==k{goto e
}
d=Fn25123(m,c,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c)+264)
if v==3{b=d
goto d
}
if d!=0{b=d
goto d
}
w=Fn25124(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=w
d:if b!=0{e=b
goto b
}
l= *_i32(a,uint32(j)+272)
if uint32(l+100)<=107{goto f
}
n=42
g:e=n
goto b
e:return 2
f:y=int32(*_u8(a,uint32(l)+uint32(_consts[189])))
n=y
goto g
}
func Fn25277(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,l,n,h,f,o,g,p,q,b,e,r,s,i int32
var d,t,u int32
j=0
k=m.G0
c=k-16
m.G0=c
*_u8(a,uint32(l1))=uint8(j)
l=Fn18779(m,6)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+4)=l
*_i32(a,uint32(c))=9256246
h=l2-2
f=Fn24725(m,l1,l2,8609615,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if uint32(f)<uint32(h){goto c
}
b=l1
e=l2
d:Fn17924(m,l0,b,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)))
if s==0{goto e
}
f:m.G0=c+16
return b
a:return 0
c:g=l1+f
p=0
*_u8(a,uint32(g)+2)=uint8(p)
q=8250
*_u16(a,uint32(g))=uint16(q)
b=g+2
e=h-f
goto d
e:if l0!=0{goto g
}
i=8645983
h:if l0!=0{goto i
}
d=8
j:if uint32(d)<uint32(e){goto k
}
if e!=0{goto l
}
b:goto f
g:i=8646096
goto h
i:d=13
goto j
k:if d!=0{goto m
}
n:t=0
*_u8(a,uint32(b+d))=uint8(t)
goto b
m:base.MemoryCopy(m,b,i,d)
goto n
l:u=0
*_u8(a,uint32(b))=uint8(u)
goto b
}
func Fn25493(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l int32
c= *_i32(a,uint32(l1)+48)
if c==0{goto c
}
e=int32(*_u8(a,uint32(l1)+92))
f=e|l2
*_u8(a,uint32(l1)+92)=uint8(f)
g=int32(*_u8(a,uint32(l1)+94))
switch g{case 0:goto b
case 1:goto d
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,8778601,9127041,79,8778466)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
e:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:return
d:i=int32(*_u8(a,uint32(l1)+96))
b=i&127
if 8<=uint32(b){goto e
}
Fn25467(m,l0+b<<5+72,l1+4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=0
*_u8(a,uint32(l1)+94)=uint8(k)
goto b
}
func Fn25510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,z,c,A,B,d,j,C,D,k,l,E,F,G,H int32
var n,I,J,K,e int32
var o,p,L,N,q,f,g,h,i,r,O,P,s,t,Q,u int64
var v,w,x int64
y=int32(*_u8(a,uint32(l0)+1624))
if y&1!=0{goto a
}
b=l0+1392
z=m.G0
c=z-16
m.G0=c
A=Fn37733(m,26781864,c)
a=m.M
if A== -1{goto f
}
L=int64(*_i32(a,uint32(c)+8))
N= *_i64(a,uint32(c))
q=L+N*1000000000
g:m.G0=c+16
f=base.I64_div_u_s(q,int64(1000000000))
B=m.G0
d=B-16
m.G0=d
g= *_i64(a,uint32(b)+24)
if f==g{goto b
}
*_i64(a,uint32(b)+24)=f
if uint64(f)<=uint64(g){goto h
}
h=f-g
i:i=0
r= *_i64(a,uint32(b)+8)
Fn38032(m,d,h,i,r,i)
a=m.M
O= *_i64(a,uint32(d)+8)
if O!=i{goto j
}
s= *_i64(a,uint32(b)+16)
t=h*r
if uint64(t^-1)<uint64(s){goto k
}
u=t+s
v= *_i64(a,uint32(b))
if uint64(u)<uint64(v){goto l
}
w=v
m: *_i64(a,uint32(b)+16)=w
b:m.G0=d+16
x= *_i64(a,uint32(b)+16)
if x!=0{goto n
}
j= -1
o:if j==0{goto a
}
C=int32(*_u8(a,uint32(l0)+1624))
if C&1!=0{goto a
}
*_i32(a,uint32(l0)+492)=15
D= *_i32(a,uint32(l0)+1500)
k=0
l=Fn25474(m,l0,D,11,k,k,1)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
if l!=0{e=l
goto c
}
F=int32(*_u8(a,uint32(l0)+1624))
G=F|1
*_u8(a,uint32(l0)+1624)=uint8(G)
a:H= *_i32(a,uint32(l0)+492)
if H==15{e=0
goto c
}
n= *_i32(a,uint32(l0)+1236)
if n!=0{goto p
}
e:e=0
c:return e
f:o=Fn37737(m,0)
a=m.M
if o!= -1{goto q
}
p=0
r:q=p
goto g
q:p=o*1000000000
goto r
h:h=1
goto i
j:P= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=P
goto b
k:Q= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=Q
goto b
l:w=u
goto m
n: *_i64(a,uint32(b)+16)=x-1
j=0
goto o
d:return 0
p:I= *_i32(a,uint32(l0)+1352)
J=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,I)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
if J!=0{e= -902
goto c
}
goto e
goto e
}
func Fn25531(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,h,i,c,j,f,k,l,g int32
var d,n int64
if l1==0{goto b
}
e=l0+1332
b=Fn25565(m,e,96)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
d=0
*_i64(a,uint32(b)+85)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
n= *_i64(a,uint32(l2))
i= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+64)=i
*_i64(a,uint32(b)+56)=n
c=0
*_u8(a,uint32(b)+71)=uint8(c)
*_u16(a,uint32(b)+69)=uint16(c)
j=1
*_u8(a,uint32(b)+68)=uint8(j)
*_i32(a,uint32(b)+12)=c
*_u16(a,uint32(b)+10)=uint16(c)
*_u8(a,uint32(b)+9)=uint8(c)
*_u8(a,uint32(b)+8)=uint8(c)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=c
f=Fn25482(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!=0{goto d
}
g=0
e:return g
b:return-501
a:return 0
c:return-901
d:Fn25566(m,e,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=f
goto e
}
func Fn25538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,h,g,c,i,j,k,d,l int32
b= *_i32(a,uint32(l3))
if 0<=b{e= -524
f= *_i32(a,uint32(l0))
if b^2147483647<f{d=e
}else{h= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l2))
if g<b{c=g
}else{c=b
}
if c^2147483647<h{d=e
}else{*_i32(a,uint32(l0))=b+f
i= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=i-c
j= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=j+c
k= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=k-c
d=0
}
}
return d
}
Fn37790(m,9436171,9124310,228,8869742)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn25582(m*base.Module,l0 int32,l1 int64){a:=m.M
var v,c int32
var g,d,h,e,b,i,j,f,k,l,n,o,p,w,x,q int64
var r,y,s,t,u int64
v=m.G0
c=v-16
m.G0=c
g= *_i64(a,uint32(l0)+24)
if l1==g{}else{*_i64(a,uint32(l0)+24)=l1
if uint64(l1)<=uint64(g){d=1
}else{d=l1-g
}
h=0
e= *_i64(a,uint32(l0)+8)
b=32
i=int64(uint64(e)>>(uint(b)%64))
j=int64(uint64(d)>>(uint(b)%64))
f=4294967295
k=e&f
l=d&f
n=k*l
o=int64(uint64(n)>>(uint(b)%64))+k*j
p=l*i+o&f
*_i64(a,uint32(c)+8)=d*h+h*e+i*j+int64(uint64(o)>>(uint(b)%64))+int64(uint64(p)>>(uint(b)%64))
*_i64(a,uint32(c))=n&f|p<<(uint(b)%64)
w= *_i64(a,uint32(c)+8)
if w!=0{x= *_i64(a,uint32(l0))
*_i64(a,uint32(l0)+16)=x
}else{q= *_i64(a,uint32(l0)+16)
r=d*e
if uint64(r^-1)<uint64(q){y= *_i64(a,uint32(l0))
*_i64(a,uint32(l0)+16)=y
}else{s=r+q
t= *_i64(a,uint32(l0))
if uint64(s)<uint64(t){u=s
}else{u=t
}
*_i64(a,uint32(l0)+16)=u
}
}
}
m.G0=c+16
return
}
func Fn25650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,e,i,c,j,k,l,d,n,o,p,q,r,s,t int32
var u,f,v,g int32
_,_=k,q
h=m.G0
b=h-16
m.G0=b
e= *_i32(a,uint32(l4))
if e!=0{goto b
}
c:c=b+12
j= *(*int32)(unsafe.Add(a,_consts[190]))
if j==0{goto d
}
e: *_i32(a,uint32(c))=0
d=Fn17258(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto f
}
g:t=Fn25617(m,l0,c,9149530,l1,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=t
h:if f==0{goto i
}
g= -1
j:m.G0=b+16
return g
b:Fn18570(m,e)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l4))=0
goto c
}
a:return 0
d:k=28167996
l= *(*int32)(unsafe.Add(a,_consts[190]))
*(*int32)(unsafe.Add(a,_consts[190]))=l+1
goto e
f:o=Fn19137(m,d,16573,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c))=o
q=Fn17198(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c))
if s!=0{f=0
goto h
}
goto g
i:v= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=v
g=0
goto j
}
func Fn25662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var k,l,n,o,d,p,q,b,r,s,t,u,v,e,w,x int32
var y,z,c,f,A,B,C,D,g,E,F,G,H,i,I,J int32
var j,h,K int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+4)
d=m.T0[o].(func(*base.Module,int32,int32)int32)(m,140,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto d
}
*_i32(a,uint32(d))=l6
q= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(d)+4)=q
b=d+12
r= *_i32(a,uint32(l1)+16)
if r==64{goto e
}
i= -34
f:if i!=0{goto g
}
j=1
*_i32(a,uint32(l3))=j
*_i32(a,uint32(l7))=d
*_i32(a,uint32(l5))=j
h=0
b:K=m.G0
m.G0=K+32
return h
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:h= -6
goto b
e:s= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+16)=s
t= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(b)+20)=t
u= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(b)+24)=u
v= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(b)+28)=v
e=l4+16
w= *_i32(a,uint32(e))
*_i32(a,uint32(b)+32)=w
x= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+36)=x
y= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+40)=y
z= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+12)=1797285236
*_i32(a,uint32(b)+8)=2036477234
*_i32(a,uint32(b)+4)=857760878
*_i32(a,uint32(b))=1634760805
*_i32(a,uint32(b)+44)=z
c=b- -64
f=l4+32
A= *_i32(a,uint32(f))
*_i32(a,uint32(c)+16)=A
B= *_i32(a,uint32(f)+4)
*_i32(a,uint32(c)+20)=B
C= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c)+24)=C
D= *_i32(a,uint32(f)+12)
*_i32(a,uint32(c)+28)=D
g=l4+48
E= *_i32(a,uint32(g))
*_i32(a,uint32(c)+32)=E
F= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+36)=F
G= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+40)=G
H= *_i32(a,uint32(g)+12)
*_i32(a,uint32(c)+12)=1797285236
*_i32(a,uint32(c)+8)=2036477234
*_i32(a,uint32(c)+4)=857760878
*_i32(a,uint32(c))=1634760805
*_i32(a,uint32(c)+44)=H
i=0
goto f
g:I= *_i32(a,uint32(l0)+12)
m.T0[I].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h= -1
goto b
}
func Fn25729(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,o,j,e,k,f,g,l,n,h,p,i,b int32
c= -1
if l0==0{b=c
}else{d= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
j=d+o
e= *_i32(a,uint32(l0)+4)
k=j-e
if uint32(k)<4{b=c
}else{if uint32(d)<uint32(k){b=c
}else{f= *_i32(a,uint32(e))
g=e+4
*_i32(a,uint32(l0)+4)=g
l=j-g
if uint32(d)<uint32(l){b=c
}else{n=8
h=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(n)%32))^base.I32_rotr(f,n)
if uint32(l)<uint32(h){b=c
}else{*_i32(a,uint32(l1))=g
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=p+h
i=0
if l2==i{b=i
}else{*_i32(a,uint32(l2))=h
b=i
}
}
}
}
}
}
return b
}
func Fn25768(m*base.Module,l0 int32)int32{a:=m.M
var g,j,e,k,l,h,i,b,f,c,n,o,p,d int32
g= *_i32(a,uint32(l0)+4)
if g!=0{goto b
}
*_i32(a,uint32(l0))=0
e= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+16)
if e==k{d=0
goto a
}
l=int32(*_u8(a,uint32(e)))
h=e+1
*_i32(a,uint32(l0)+8)=h
i=8
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=l
b=h
f=i
c:c=1
if b&c==0{d=c
goto a
}
n= *_i32(a,uint32(l0)+16)
if b==n{d=c
goto a
}
o=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+1
*_i32(a,uint32(l0)+4)=f+8
p= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=int32(int64(p)|int64(o<<(uint(f)%32)))
d=c
a:return d
b:j= *_i32(a,uint32(l0)+8)
b=j
f=g
goto c
}
func Fn25806(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,k,l,b,d,e,n,o,p,q,f,g,r int32
_,_=n,p
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+176)
if c==0{goto c
}
m.T0[c].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:l=m.G0
b=l-16
m.G0=b
if l1!=0{goto e
}
d=9055252
f: *_i32(a,uint32(b))=d
e= *(*int32)(unsafe.Add(a,_consts[126]))
n=Fn37939(m,e,8623538,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn37942(m,10,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+164)
if f==0{goto b
}
g= *_i32(a,uint32(l0)+168)
if g==0{goto b
}
m.T0[f].(func(*base.Module,int32,int32))(m,g,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
a:return
e:d=l1
goto f
}
func Fn26017(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,i,f,b,t,q,j,c,u,d,k,l,v,g,h int32
var w,n,x,y,r,s,z,A,e int32
o=0
if l2==o{e=o
goto a
}
p=26
i= *_i32(a,uint32(l0)+4)
if uint32(i^-1)<uint32(l2){e=p
goto a
}
f=l2+i
b= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b)+4)
if uint32(t)<uint32(f){goto c
}
r=i
s=b
d:if l2!=0{goto e
}
f:A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=A+l2
e=0
a:return e
c:q=f&1048575
if q!=0{goto g
}
j=0
h:if uint32(j^-1)<uint32(f){e=p
goto a
}
c=j+f
u= *_i32(a,uint32(b)+4)
if c!=u{goto i
}
j:n=0
k:if n!=0{e=n
goto a
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
r=y
s=x
goto d
g:j=1048576-q
goto h
i:if c==0{goto l
}
d=Fn25953(m,c)
a=m.M
if d==0{goto m
}
k= *_i32(a,uint32(b)+4)
if k==0{g=c
h=d
goto b
}
if uint32(k)<uint32(c){goto n
}
l=c
o:if l==0{g=c
h=d
goto b
}
v= *_i32(a,uint32(b))
base.MemoryCopy(m,d,v,l)
g=c
h=d
b:w= *_i32(a,uint32(b))
Fn38023(m,w)
a=m.M
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=h
goto j
l:g=0
h=0
goto b
m:n=26
goto k
n:l=k
goto o
e:z= *_i32(a,uint32(s))
base.MemoryCopy(m,z+r,l1,l2)
goto f
}
func Fn26565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var f,g,i,d,a,e,b,h,j,k int32
f=1
g=l2<<(uint(f)%32)
i=int32(*(*uint16)(unsafe.Add(c,uint32(l4+g-2))))
d=l0
a=0
for{if base.B2i32(l3==a)==0{e=l2+24792236
b=0
for{if base.B2i32(b==g)==0{h=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
j=int32(*(*uint16)(unsafe.Add(c,uint32(l5+a<<1))))
k=int32(uint32(i*((0-h)&255)+j*h+128)>>8)
*(*uint16)(unsafe.Add(c,uint32(d+b)))=uint16(k)
e=e+1
b=b+2
continue
}
break
break
}
d=d+l1<<(uint(f)%32)
a=a+1
continue
}
break
break
}
return
}
func Fn26885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){o:=m.M
var a,b,i,j,k,l,c,d,e,f,g,h,p,n int32
a=0
b=1
if a<l6{i=l6
}else{i=a
}
j=0
if j<l7{k=l7
}else{k=j
}
l=1
c=l0
d=l2<<(uint(b)%32)+l3*l5<<(uint(b)%32)+l4<<(uint(b)%32)
e=a
for{if e==i{break
}
f=d
g=k
h=c
for{if g!=0{p=int32(*(*uint16)(unsafe.Add(o,uint32(f))))
*(*uint16)(unsafe.Add(o,uint32(h)))=uint16(p)
n=2
f=f+n
g=g-1
h=h+n
continue
}
break
break
}
c=c+l1<<(uint(l)%32)
d=d+l5<<(uint(l)%32)
e=e+1
continue
break
}
return
}
func Fn26896(m*base.Module,l0 int32){a:=m.M
var b,f,k,g,l,n,c,d,e,o,p,h,i,q,j,r int32
if l0!=0{b=0
for{if b!=12{f= *_i32(a,uint32(l0+b))
if f!=0{k= *_i32(a,uint32(f-4))
Fn38023(m,k)
a=m.M
}else{}
b=b+4
continue
}
break
break
}
g= *_i32(a,uint32(l0)+32)
if g!=0{l= *_i32(a,uint32(g-4))
Fn38023(m,l)
a=m.M
}else{}
n= *_i32(a,uint32(l0)+28)
if n==0{}else{c=0
d=4
for{e= *_i32(a,uint32(l0)+28)
o= *_i32(a,uint32(l0)+24)
if o-1<=c{break
}
h=e+d
i= *_i32(a,uint32(h-4))
if i!=0{q= *_i32(a,uint32(i-4))
Fn38023(m,q)
a=m.M
}else{}
j= *_i32(a,uint32(h))
if j!=0{r= *_i32(a,uint32(j-4))
Fn38023(m,r)
a=m.M
}else{}
c=c+1
d=d+392
continue
break
}
if e!=0{p= *_i32(a,uint32(e-4))
Fn38023(m,p)
a=m.M
}else{}
}
base.MemoryFill(m,l0,int32(0),int32(48))
}else{}
return
}
func Fn26962(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,h,d,i,g,j,e,c,k int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
f= *_i32(a,uint32(l0)+uint32(_consts[191]))
if f==0{return 1
}
*_i32(a,uint32(b))=0
h= *_i32(a,uint32(f)+16)
d= *_i32(a,uint32(h))
i=int32(*_u8(a,uint32(d)+uint32(_consts[192])))
switch i{case 0:g=17
*_i32(a,uint32(b))=g
j= *_i32(a,uint32(d)+uint32(_consts[193]))
if j!=0{e=g
}else{e=145
}
*_i32(a,uint32(b))=e
c=e|64
default:c=64
case 2: *_i32(a,uint32(b))=16
c=80
case 3: *_i32(a,uint32(b))=32
c=96
}
k=int32(*_u8(a,uint32(d)+uint32(_consts[194])))
if k==1{*_i32(a,uint32(b))=c
}else{}
return 0
}
func Fn27010(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,d,e,f,b,i,j int32
var h int64
c=0
if c<l1{g=l1
}else{g=c
}
d=c
e=g
f=c
for{if e!=0{b=l0+f
i=3
*_u16(a,uint32(b)+uint32(_consts[195]))=uint16(i)
*_i32(a,uint32(b)+uint32(_consts[196]))= -458749
j=15
*_u16(a,uint32(b)+uint32(_consts[197]))=uint16(j)
*_i32(a,uint32(b)+uint32(_consts[198]))=1048569
h=1125869843120106
*_i64(a,uint32(b)+uint32(_consts[199]))=h
*_i64(a,uint32(b)+uint32(_consts[200]))=h
*_i64(a,uint32(l0+d)+uint32(_consts[201]))=137438953440
d=d+12
e=e-1
f=f+32
continue
}
break
break
}
return
}
func Fn27011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var d,g,a,b,h,i,e,f,j,k int32
d=0
if d<l3{g=l3
}else{g=d
}
a=d
b=l0+24
for{if a==g{break
}
if a!=0{j=l2
}else{j=0
}
*(*int32)(unsafe.Add(c,uint32(b)))=j
if a!=0{k=l1
}else{k=0
}
*(*int32)(unsafe.Add(c,uint32(b-4)))=k
*(*uint8)(unsafe.Add(c,uint32(b-8)))=uint8(base.B2i32(a!=0))
a=a+1
b=b+1336
continue
break
}
h=3
if l3<=h{i=h
}else{i=l3
}
e=i-l3
f=l3*1336+l0+24
for{if e!=0{*(*int64)(unsafe.Add(c,uint32(f-4)))=4294967297
e=e-1
f=f+1336
continue
}
break
break
}
return
}
func Fn27027(m*base.Module,l0 int32){a:=m.M
var f,p,S,T,q,U,r,V,W,X,s,Y,i,t,c,j int32
var Z,u,aa,v,ab,w,ac,x,ad,y,ae,z,af,A,ag,ah int32
var B,ai,C,aj,D,ak,E,b,k,F,G,H,I,al,e,am int32
var an,g,ao,ap,aq,ar,as,at,au,av,d,J,aw,ax,ay,l int32
var az,aA,K,L,aB,aC,N,aD,aE,aF,h,n,o,O,aG,aH int32
var aI,P,Q,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int64
var a0,a1,a2,a3,a4,a5,a6,a7,a8,R,a9,ba,bb,bc int64
base.MemoryFill(m,l0+9796,int32(0),int32(160))
f= *_i32(a,uint32(l0)+216)
p= *_i32(a,uint32(f)+80)
if p!=0{S= *_i32(a,uint32(f)+260)
T= *_i32(a,uint32(f)+256)
q=S*T
if q!=0{base.MemoryFill(m,p,int32(0),q)
}else{}
U= *_i32(a,uint32(l0)+216)
r=U
}else{r=f
}
*_i64(a,uint32(r+1404))= -280379760050175
V= *_i32(a,uint32(l0)+216)
W=0
*_u16(a,uint32(V)+1412)=uint16(W)
X=257
*_u16(a,uint32(l0)+uint32(_consts[202]))=uint16(X)
*_i64(a,uint32(l0)+uint32(_consts[203]))= -280379760050175
s=0
*_u16(a,uint32(l0)+uint32(_consts[204]))=uint16(s)
Y= *_i32(a,uint32(l0)+uint32(_consts[205]))
i= *_i32(a,uint32(l0)+532)
if i<21{c=s
}else{if uint32(i)<61{c=1
}else{if uint32(i)<121{t=2
}else{t=3
}
c=t
}
}
j=390
base.MemoryCopy(m,Y,c*j+25027856,j)
Z= *_i32(a,uint32(l0)+uint32(_consts[205]))
u=540
base.MemoryCopy(m,Z+j,c*u+25029424,u)
aa= *_i32(a,uint32(l0)+uint32(_consts[205]))
v=36
base.MemoryCopy(m,aa+930,c*v+25031584,v)
ab= *_i32(a,uint32(l0)+uint32(_consts[205]))
w=2100
base.MemoryCopy(m,ab+5990,c*w+25031728,w)
ac= *_i32(a,uint32(l0)+uint32(_consts[205]))
x=4200
base.MemoryCopy(m,ac+1790,c*x+25040128,x)
ad= *_i32(a,uint32(l0)+uint32(_consts[205]))
y=320
base.MemoryCopy(m,ad+1470,c*y+25056928,y)
ae= *_i32(a,uint32(l0)+uint32(_consts[205]))
z=48
base.MemoryCopy(m,ae+966,c*z+25058208,z)
af= *_i32(a,uint32(l0)+uint32(_consts[205]))
A=56
base.MemoryCopy(m,af+1014,c*A+25058400,A)
ag= *_i32(a,uint32(l0)+uint32(_consts[205]))
base.MemoryCopy(m,ag+1070,c<<6+25058624,int32(64))
ah= *_i32(a,uint32(l0)+uint32(_consts[205]))
B=72
base.MemoryCopy(m,ah+1134,c*B+25058880,B)
ai= *_i32(a,uint32(l0)+uint32(_consts[205]))
C=80
base.MemoryCopy(m,ai+1206,c*C+25059168,C)
aj= *_i32(a,uint32(l0)+uint32(_consts[205]))
D=88
base.MemoryCopy(m,aj+1286,c*D+25059488,D)
ak= *_i32(a,uint32(l0)+uint32(_consts[205]))
E=96
base.MemoryCopy(m,ak+1374,c*E+25059840,E)
b= *_i32(a,uint32(l0)+uint32(_consts[205]))
k=112
base.MemoryCopy(m,b+9720,int32(25060560),k)
base.MemoryCopy(m,b+9832,int32(25060672),k)
F=630
base.MemoryCopy(m,b+9944,int32(25065840),F)
base.MemoryCopy(m,b+10574,int32(25066480),F)
base.MemoryCopy(m,b+14186,int32(25060784),int32(700))
G=128
base.MemoryCopy(m,b+14886,int32(25061488),G)
aK= *(*int64)(unsafe.Add(a,_consts[206]))
*_i64(a,uint32(b)+uint32(_consts[207]))=aK
aL= *(*int64)(unsafe.Add(a,_consts[208]))
*_i64(a,uint32(b)+uint32(_consts[209]))=aL
aM= *(*int64)(unsafe.Add(a,_consts[210]))
*_i64(a,uint32(b)+uint32(_consts[211]))=aM
aN= *(*int64)(unsafe.Add(a,_consts[212]))
*_i64(a,uint32(b)+uint32(_consts[213]))=aN
aO= *(*int64)(unsafe.Add(a,_consts[214]))
*_i64(a,uint32(b)+uint32(_consts[215]))=aO
aP= *(*int64)(unsafe.Add(a,_consts[216]))
*_i64(a,uint32(b)+uint32(_consts[217]))=aP
aQ= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(b)+uint32(_consts[219]))=aQ
aR= *(*int64)(unsafe.Add(a,_consts[220]))
*_i64(a,uint32(b)+uint32(_consts[221]))=aR
H=54
base.MemoryCopy(m,b+11510,int32(25061680),H)
I=126
base.MemoryCopy(m,b+11204,int32(25061744),I)
al= *(*int32)(unsafe.Add(a,_consts[222]))
*_i32(a,uint32(b)+uint32(_consts[223]))=al
aS= *(*int64)(unsafe.Add(a,_consts[224]))
*_i64(a,uint32(b)+uint32(_consts[225]))=aS
base.MemoryCopy(m,b+11564,int32(25061888),H)
e=36
base.MemoryCopy(m,b+11618,int32(25061952),e)
base.MemoryCopy(m,b+11372,int32(25062000),int32(108))
base.MemoryCopy(m,b+11654,int32(25062112),I)
base.MemoryCopy(m,b+11780,int32(25062240),e)
base.MemoryCopy(m,b+11816,int32(25062288),e)
base.MemoryCopy(m,b+8090,int32(25062336),e)
am= *(*int32)(unsafe.Add(a,_consts[226]))
*_i32(a,uint32(b)+uint32(_consts[227]))=am
aT= *(*int64)(unsafe.Add(a,_consts[228]))
*_i64(a,uint32(b)+uint32(_consts[229]))=aT
base.MemoryCopy(m,b+8138,int32(25062384),e)
an=int32(*(*uint16)(unsafe.Add(a,_consts[230])))
*_u16(a,uint32(b)+uint32(_consts[231]))=uint16(an)
aU= *(*int64)(unsafe.Add(a,_consts[232]))
*_i64(a,uint32(b)+uint32(_consts[233]))=aU
aV= *(*int64)(unsafe.Add(a,_consts[234]))
*_i64(a,uint32(b)+uint32(_consts[235]))=aV
base.MemoryCopy(m,b+9412,int32(25062464),int32(176))
g=132
base.MemoryCopy(m,b+9588,int32(25062640),g)
base.MemoryCopy(m,b- -8192,int32(25062784),int32(144))
base.MemoryCopy(m,b+8336,int32(25062928),g)
base.MemoryCopy(m,b+8468,int32(25063072),int32(748))
aW= *(*int64)(unsafe.Add(a,_consts[236]))
*_i64(a,uint32(b)+uint32(_consts[237]))=aW
aX= *(*int64)(unsafe.Add(a,_consts[238]))
*_i64(a,uint32(b)+uint32(_consts[239]))=aX
aY= *(*int64)(unsafe.Add(a,_consts[240]))
*_i64(a,uint32(b)+uint32(_consts[241]))=aY
base.MemoryCopy(m,b+9240,int32(25063856),g)
base.MemoryCopy(m,b+9372,int32(25064000),int32(40))
ao=int32(*(*uint16)(unsafe.Add(a,_consts[242])))
*_u16(a,uint32(b)+uint32(_consts[243]))=uint16(ao)
aZ= *(*int64)(unsafe.Add(a,_consts[244]))
*_i64(a,uint32(b)+uint32(_consts[245]))=aZ
a0= *(*int64)(unsafe.Add(a,_consts[246]))
*_i64(a,uint32(b)+uint32(_consts[247]))=a0
base.MemoryCopy(m,b+12562,int32(25064080),g)
*_i64(a,uint32(b)+uint32(_consts[248]))=667638587
ap= *(*int32)(unsafe.Add(a,_consts[249]))
*_i32(a,uint32(b)+uint32(_consts[250]))=ap
a1= *(*int64)(unsafe.Add(a,_consts[251]))
*_i64(a,uint32(b)+uint32(_consts[252]))=a1
aq= *(*int32)(unsafe.Add(a,_consts[253]))
*_i32(a,uint32(b)+uint32(_consts[254]))=aq
ar=int32(*(*uint16)(unsafe.Add(a,_consts[255])))
*_u16(a,uint32(b)+uint32(_consts[256]))=uint16(ar)
as= *(*int32)(unsafe.Add(a,_consts[257]))
*_i32(a,uint32(b)+uint32(_consts[258]))=as
at=int32(*(*uint16)(unsafe.Add(a,_consts[259])))
*_u16(a,uint32(b)+uint32(_consts[260]))=uint16(at)
base.MemoryCopy(m,b+12726,int32(25064240),k)
base.MemoryCopy(m,b+12838,int32(25064352),int32(780))
base.MemoryCopy(m,b+14058,int32(25065136),G)
base.MemoryCopy(m,b+13618,int32(25067120),int32(440))
base.MemoryCopy(m,b+15170,int32(25067568),int32(5304))
base.MemoryCopy(m,b+20474,int32(25072880),int32(544))
au=int32(*(*uint16)(unsafe.Add(a,_consts[261])))
*_u16(a,uint32(b)+uint32(_consts[262]))=uint16(au)
a2= *(*int64)(unsafe.Add(a,_consts[263]))
*_i64(a,uint32(b)+uint32(_consts[264]))=a2
a3= *(*int64)(unsafe.Add(a,_consts[265]))
*_i64(a,uint32(b)+uint32(_consts[266]))=a3
a4= *(*int64)(unsafe.Add(a,_consts[267]))
*_i64(a,uint32(b)+uint32(_consts[268]))=a4
a5= *(*int64)(unsafe.Add(a,_consts[269]))
*_i64(a,uint32(b)+uint32(_consts[270]))=a5
av=int32(*(*uint16)(unsafe.Add(a,_consts[271])))
*_u16(a,uint32(b)+uint32(_consts[272]))=uint16(av)
a6= *(*int64)(unsafe.Add(a,_consts[273]))
*_i64(a,uint32(b)+uint32(_consts[274]))=a6
a7= *(*int64)(unsafe.Add(a,_consts[275]))
*_i64(a,uint32(b)+uint32(_consts[276]))=a7
a8= *(*int64)(unsafe.Add(a,_consts[277]))
*_i64(a,uint32(b)+uint32(_consts[278]))=a8
d=0
for{if d==54{break
}
l=d+(b+12508)
az=int32(*_u16(a,uint32(d)+uint32(_consts[279])))
*_u16(a,uint32(l)+16)=uint16(az)
bb= *_i64(a,uint32(d)+uint32(_consts[280]))
*_i64(a,uint32(l)+8)=bb
bc= *_i64(a,uint32(d)+uint32(_consts[281]))
*_i64(a,uint32(l))=bc
d=d+18
continue
break
}
base.MemoryCopy(m,b+15014,int32(25065424),int32(96))
J=int32(*(*uint16)(unsafe.Add(a,_consts[282])))
*_u16(a,uint32(b)+uint32(_consts[283]))=uint16(J)
R= *(*int64)(unsafe.Add(a,_consts[284]))
*_i64(a,uint32(b)+uint32(_consts[285]))=R
*_i64(a,uint32(b)+uint32(_consts[286]))=R
*_u16(a,uint32(b)+uint32(_consts[287]))=uint16(J)
base.MemoryCopy(m,b+15120,int32(25065536),int32(40))
aw=int32(*(*uint16)(unsafe.Add(a,_consts[288])))
*_u16(a,uint32(b)+uint32(_consts[289]))=uint16(aw)
a9= *(*int64)(unsafe.Add(a,_consts[290]))
*_i64(a,uint32(b)+uint32(_consts[291]))=a9
ba= *(*int64)(unsafe.Add(a,_consts[292]))
*_i64(a,uint32(b)+uint32(_consts[293]))=ba
base.MemoryCopy(m,b+21036,int32(25065616),int32(204))
ax=int32(*(*uint16)(unsafe.Add(a,_consts[294])))
*_u16(a,uint32(b)+uint32(_consts[295]))=uint16(ax)
ay= *(*int32)(unsafe.Add(a,_consts[296]))
*_i32(a,uint32(b)+uint32(_consts[297]))=ay
aA= *_i32(a,uint32(l0)+uint32(_consts[205]))
K=25060224
L=286
base.MemoryCopy(m,aA+11912,K,L)
aB= *_i32(a,uint32(l0)+uint32(_consts[205]))
base.MemoryCopy(m,aB+12198,K,L)
aC= *_i32(a,uint32(l0)+uint32(_consts[205]))
*_i32(a,uint32(aC)+uint32(_consts[298]))=1
N=0
aD= *_i32(a,uint32(l0)+uint32(_consts[299]))
aE= *_i32(a,uint32(l0)+uint32(_consts[205]))
base.MemoryCopy(m,aD,aE,int32(21244))
aF= *_i32(a,uint32(l0)+uint32(_consts[300]))
if aF==N{}else{h=N
for{if h==28{break
}
P= *_i32(a,uint32(h+(l0+220)))
if P== -1{}else{Q= *_i32(a,uint32(l0+396+P<<2))
if Q==0{}else{aJ= *_i32(a,uint32(l0)+uint32(_consts[205]))
base.MemoryCopy(m,Q+1416,aJ,int32(21244))
}
}
h=h+4
continue
break
}
n=0
o=1416
for{O= *_i32(a,uint32(l0)+uint32(_consts[301]))
aG=int32(*_u8(a,uint32(O)+16))
if uint32(aG)<=uint32(n){break
}
aH= *_i32(a,uint32(O)+12)
aI= *_i32(a,uint32(l0)+uint32(_consts[205]))
base.MemoryCopy(m,aH+o,aI,int32(21244))
n=n+1
o=o+22668
continue
break
}
}
return
}
func Fn27039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,c,d,o,e,f,g,p,h,q,r,s,t,u int32
var b,i,v,w,j,y,z,x int32
k=int32(*_u16(a,uint32(l0)+20))
l=int32(uint32(k)>>8)
n= *_i32(a,uint32(l0)+16)
d=l1
e=l2<<2
g= -1
h=k
c=d
o=e
f=g
p=h
for{q=int32(*_u16(a,uint32(c)))
r=1
s=int32(uint32(l*int32(uint32(q)>>6))>>(uint(r)%32))
t=2
u=f+r
b=o-4
if uint32(int32(uint32(n)>>16))<uint32(s+b){d=c+t
e=b
g=u
h=s+(l2-f)<<(uint(t)%32)-8
c=d
o=e
f=g
p=h
continue
}
break
break
}
i=1
v=int32(uint32(l*int32(uint32(q)>>6))>>(uint(i)%32))
w=p-v-b
j=15-(base.I32_clz(w)^31)
y=w<<(uint(j)%32)
*_u16(a,uint32(l0)+20)=uint16(y)
z=int32(*_u16(a,uint32(l0)+22))
x=z-j
*_u16(a,uint32(l0)+22)=uint16(x)
*_i32(a,uint32(l0)+16)=(n-(v+b)<<16+i)<<(uint(j)%32)-i
if base.I32_extend16_s(x)<0{Fn27036(m,l0)
a=m.M
}else{}
return u
}
func Fn27138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var g,d,e,f,h,b,i,c,j,k int32
g=l6
d=2
e=l4<<(uint(d)%32)
f=l5<<(uint(d)%32)
h= *_i32(a,uint32(f)+uint32(_consts[302]))
b=0
for{if b<h{i= *_i32(a,uint32(f)+uint32(_consts[303]))
c=0
for{if i<=c{break
}
*_u8(a,uint32(int32(int64(l0+134)+int64((l7+b)>>(uint(l3)%32)<<(uint(l1)%32)))+(c+l8)>>(uint(l2)%32)))=uint8(g)
k= *_i32(a,uint32(e)+uint32(_consts[303]))
c=k+c
continue
break
}
j= *_i32(a,uint32(e)+uint32(_consts[302]))
b=j+b
continue
}
break
break
}
return
}
func Fn27172(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,b,B,C,i,D,E,n,F,c,o,j,G,p,q,r int32
var d,k,e,s,t,H,I,f,u,v,J,w,x,g,l,h int32
var y,z,K,L,N int32
A= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(A))
B=int32(*_u8(a,uint32(b)+2))
if B!=0{goto a
}
C=int32(*_u8(a,uint32(b)+130))
if C!=0{goto a
}
i=int32(*_u8(a,uint32(b)))
if i==255{goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[304]))
E=int32(*_u8(a,uint32(D)+60))
if E==0{goto a
}
n=int32(1)<<(uint(i)%32)
if n&2033663==0{goto a
}
if n&3083263==0{goto a
}
F= *_i32(a,uint32(l1)+uint32(_consts[305]))
c=F+i*6
o=c+12562
j=Fn27039(m,l2+8,o,2)
a=m.M
G=int32(*_u8(a,uint32(l2)+32))
if G!=0{goto c
}
d: *_u8(a,uint32(b)+79)=uint8(j)
if j&255==0{goto b
}
f= *_i32(a,uint32(l1)+uint32(_consts[305]))
u=f+12694
v=Fn27039(m,l2+8,u,5)
a=m.M
J=int32(*_u8(a,uint32(l2)+32))
if J!=0{goto e
}
f: *_u8(a,uint32(b)+78)=uint8(v)
return
b:return
a:N=0
*_u8(a,uint32(b)+79)=uint8(N)
goto b
c:p=4
q=int32(*_u16(a,uint32(c)+uint32(_consts[306])))
r=int32(uint32(q)>>(uint(p)%32))+p
d=o
k=0
g:e=int32(*_u16(a,uint32(d)))
if k<base.I32_extend8_s(j){goto h
}
s=e-int32(uint32(e)>>(uint(r)%32))
i: *_u16(a,uint32(d))=uint16(s)
t=k+1
if 1!=t{d=d+2
k=t
goto g
}
H=int32(*_u16(a,uint32(c)+uint32(_consts[306])))
I=H+base.B2i32(uint32(q)<32)
*_u16(a,uint32(c)+uint32(_consts[306]))=uint16(I)
goto d
h:s=e+(32768-e)>>(uint(r)%32)
goto i
e:w=int32(*_u16(a,uint32(f)+uint32(_consts[307])))
x=int32(uint32(w)>>4)+5
g=u
l=0
j:h=int32(*_u16(a,uint32(g)))
if l<base.I32_extend8_s(v){goto k
}
y=h-int32(uint32(h)>>(uint(x)%32))
l: *_u16(a,uint32(g))=uint16(y)
z=l+1
if 4!=z{g=g+2
l=z
goto j
}
K=int32(*_u16(a,uint32(f)+uint32(_consts[307])))
L=K+base.B2i32(uint32(w)<32)
*_u16(a,uint32(f)+uint32(_consts[307]))=uint16(L)
goto f
k:y=h+(32768-h)>>(uint(x)%32)
goto l
}
func Fn27182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var f,a,b,d,e,n,g,h,i,j,k,l int32
f=0
if l3==f{goto a
}
a=l3
b=f
d=l2
e=l0
d:if d==0{goto a
}
if l3<=b{goto e
}
g=int32(*(*uint16)(unsafe.Add(c,uint32(l1+b<<1))))
if a<l2{goto f
}
b:j=a
k=b+1
l=g
g: *(*uint16)(unsafe.Add(c,uint32(e)))=uint16(l)
a=j
b=k
d=d-1
e=e+2
goto d
a:return
c:j=a+1
k=b
l=i
goto g
e:n=int32(*(*uint16)(unsafe.Add(c,uint32(l0+a<<1))))
i=n
goto c
f:h=int32(*(*uint16)(unsafe.Add(c,uint32(l0+a<<1))))
if uint32(h)<uint32(g&65535){i=h
goto c
}
goto b
goto b
}
func Fn27204(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,e,q,r,s,f,g,t,h,i,j,u,k,v,w,x int32
var y,l,b,z,G,A,n,B,C,D,c,o,d,E,F,H int32
var I int32
p=8
e=l0+p
q=int32(*_u16(a,uint32(e)+20))
r=int32(uint32(q)>>(uint(p)%32))
s= *_i32(a,uint32(e)+16)
g=l1
h=l2<<2
j= -1
k=q
f=g
t=h
i=j
u=k
for{v=int32(*_u16(a,uint32(f)))
w=1
x=int32(uint32(r*int32(uint32(v)>>6))>>(uint(w)%32))
y=2
l=i+w
b=t-4
if uint32(int32(uint32(s)>>16))<uint32(x+b){g=f+y
h=b
j=l
k=x+(l2-i)<<(uint(y)%32)-8
f=g
t=h
i=j
u=k
continue
}
break
break
}
z=int32(uint32(r*int32(uint32(v)>>6))>>1)
Fn27038(m,e,s-(z+b)<<16,u-z-b)
a=m.M
G=int32(*_u8(a,uint32(l0)+32))
if G!=0{A=1
n=l1+l2<<(uint(A)%32)
B=int32(*_u16(a,uint32(n)))
C=4
D=int32(uint32(B)>>(uint(C)%32))+base.B2i32(3<uint32(l2))+C
c=l1
o=0
for{d=int32(*_u16(a,uint32(c)))
if o<base.I32_extend8_s(l){E=d+(32768-d)>>(uint(D)%32)
}else{E=d-int32(uint32(d)>>(uint(D)%32))
}
*_u16(a,uint32(c))=uint16(E)
F=o+1
if l2-A!=F{c=c+2
o=F
continue
}
break
break
}
H=int32(*_u16(a,uint32(n)))
I=H+base.B2i32(uint32(B)<32)
*_u16(a,uint32(n))=uint16(I)
}else{}
return l
}
func Fn27271(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,d,f,g,h int32
e=m.G0
a=e-592
m.G0=a
base.MemoryCopy(m,a+4,l0+1076,int32(588))
c= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+84))=c
if c&-2!=10{}else{*(*int64)(unsafe.Add(b,uint32(a)+164))=42949672962
d=1
*(*int32)(unsafe.Add(b,uint32(a)+148))=d
*(*int32)(unsafe.Add(b,uint32(a)+580))=2
f=6
*(*uint8)(unsafe.Add(b,uint32(a)+197))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+192))=d
*(*int32)(unsafe.Add(b,uint32(a)+128))=3
*(*int32)(unsafe.Add(b,uint32(a)+104))=d
*(*int32)(unsafe.Add(b,uint32(a)+20))=7
if c!=10{}else{*(*int32)(unsafe.Add(b,uint32(a)+24))=1
}
}
g=Fn27249(m,l0,a+4)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
m.G0=a+592
return g
}
func Fn28498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{j:=m.M
var k,l,b,c,d,e,f,g,h,a,i,p,q,r,n,o int32
k=0
l=1
b=l4<<2
c=k
d=l2
e=l3
f=l0<<(uint(l)%32)
g=k
for{if base.B2i32(l5==g)==0{h=c
a=0
i=f
for{if base.B2i32(a==b)==0{p= *(*int32)(unsafe.Add(j,uint32(a+d)))
q= *(*int32)(unsafe.Add(j,uint32(a+e)))
r=int32(*(*uint16)(unsafe.Add(j,uint32(i))))
n=p-q*r
o=n>>31
h=h+int32(uint32(n^o-o+2048)>>12)
a=a+4
i=i+2
continue
}
break
break
}
c=h
d=d+b
e=e+b
f=f+l1<<(uint(l)%32)
g=g+1
continue
}
break
break
}
return c
}
func Fn28575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{o:=m.M
var c,j,k,l,a,d,e,f,g,b,p,q,n int32
var h,i int64
c=0
if c<l5{j=l5
}else{j=c
}
k=0
if k<l4{l=l4
}else{l=k
}
a=1
d=l2<<(uint(a)%32)
e=l0<<(uint(a)%32)
f=c
h=0
for{if base.B2i32(f==j)==0{g=l
b=0
i=h
for{if g!=0{p=int32(*(*uint16)(unsafe.Add(o,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(o,uint32(d+b))))
n=p-q
g=g-1
b=b+2
i=i+base.I64_extend_i32_u(n*n)
continue
}
break
break
}
d=d+l3<<(uint(a)%32)
e=e+l1<<(uint(a)%32)
f=f+1
h=i
continue
}
break
break
}
return h
}
func Fn29202(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{r:=m.M
var a,j,k,l,n,b,c,d,e,f,g,h,i,s,t,o int32
var p,q int32
a=0
if a<l5{j=l5
}else{j=a
}
k=0
if k<l4{l=l4
}else{l=k
}
n=1
b=l0
c=l2
d=a
e=a
for{if e!=j{f=c
g=b
h=l
i=d
for{if h!=0{s=int32(*(*uint16)(unsafe.Add(r,uint32(f))))
t=int32(*(*uint16)(unsafe.Add(r,uint32(g))))
o=s-t
p=o>>31
q=2
f=f+q
g=g+q
h=h-1
i=o^p-p+i
continue
}
break
break
}
b=b+l1<<(uint(n)%32)
c=c+l3<<(uint(n)%32)
d=i
e=e+1
continue
}
break
break
}
return d
}
func Fn29524(m*base.Module,l0 int32,l1 int32,l2 float64)int32{o:=m.M
var p,e,q,r,f,s,D,t,g,b,h,c,i,u,v,j int32
var w,E,x,d,k,l,y,z,n,A,F,B,a,C int32
p=0
switch l0-8{case 0:e=25073424
goto b
default:t=65535
case 2:goto e
case 4:goto f
}
g:g=base.I32_extend16_s(t)
b=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_convert_i32_s(g),base.F64_sqrt(l2))))
if b!=g{goto h
}
C=p
i:return C
b:q=l1+p
r=0
if r<q{goto j
}
f=r
k:if 255<=f{goto l
}
s=f
m:D=int32(*(*uint16)(unsafe.Add(o,uint32(e+s<<1))))
t=D
goto g
f:e=25074448
goto b
e:e=25073936
goto b
j:f=q
goto k
l:s=255
goto m
h:if b<g{goto n
}
if 254<l1{a=l1
goto a
}
d=l1
o:k=d+1
switch l0-8{case 0:l=25073424
goto c
default:B=65535
case 2:goto p
case 4:goto q
}
r:if 253<d{a=k
goto a
}
if base.I32_extend16_s(B)<b{d=k
goto o
}
a=k
a:C=a-l1
goto i
n:if l1<=0{a=l1
goto a
}
h=l1
s:c=h-1
switch l0-8{case 0:i=25073424
goto d
default:x=65535
case 2:goto t
case 4:goto u
}
v:if uint32(h)<2{a=c
goto a
}
if b<base.I32_extend16_s(x){h=c
goto s
}
a=c
goto a
d:u=c+0
v=0
if v<u{goto w
}
j=v
x:if 255<=j{goto y
}
w=j
z:E=int32(*(*uint16)(unsafe.Add(o,uint32(i+w<<1))))
x=E
goto v
u:i=25074448
goto d
t:i=25073936
goto d
w:j=u
goto x
y:w=255
goto z
c:y=d+1
z=0
if z<y{goto A
}
n=z
B:if 255<=n{goto C
}
A=n
D:F=int32(*(*uint16)(unsafe.Add(o,uint32(l+A<<1))))
B=F
goto r
q:l=25074448
goto c
p:l=25073936
goto c
A:n=y
goto B
C:A=255
goto D
}
func Fn29535(m*base.Module,l0 int32,l1 float64,l2 float64,l3 int32){a:=m.M
var v,l,n,c,d int32
var o,g,p,q,r,s,b,h,i,t,e,j,k,u,f float64
v=int32(*_u8(a,uint32(l0)+uint32(_consts[308])))
o=float64(-14.999999)
if base.F64_gt(l2,o)!=0{g=l2
}else{g=o
}
p=float64(15.999999)
if base.F64_lt(g,p)!=0{q=g
}else{q=p
}
r=base.F64_add(q,float64(15.5))
s=base.F64_add(r,r)
l=base.I32_trunc_sat_f64_s(base.F64_floor(s))
n=l<<3-8
c=v*520+n
d=base.F64_gt(l1,float64(16))*520+n
b=base.F64_sub(s,base.F64_convert_i32_s(l))
h= *_f64(a,uint32(c)+uint32(_consts[309]))
i= *_f64(a,uint32(c)+uint32(_consts[310]))
t= *_f64(a,uint32(c)+uint32(_consts[311]))
e= *_f64(a,uint32(c)+uint32(_consts[312]))
*_f64(a,uint32(l3))=base.F64_add(base.F64_mul(base.F64_mul(b,float64(0.5)),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_sub(base.F64_add(base.F64_mul(base.F64_sub(h,i),float64(3)),t),e)),base.F64_sub(base.F64_add(base.F64_mul(i,float64(4)),base.F64_add(base.F64_add(e,e),base.F64_mul(h,float64(-5)))),t))),base.F64_sub(i,e))),h)
j= *_f64(a,uint32(d)+uint32(_consts[313]))
k= *_f64(a,uint32(d)+uint32(_consts[314]))
u= *_f64(a,uint32(d)+uint32(_consts[315]))
f= *_f64(a,uint32(d)+uint32(_consts[316]))
*_f64(a,uint32(l3)+8)=base.F64_add(base.F64_mul(base.F64_mul(b,float64(0.5)),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_sub(base.F64_add(base.F64_mul(base.F64_sub(j,k),float64(3)),u),f)),base.F64_sub(base.F64_add(base.F64_mul(k,float64(4)),base.F64_add(base.F64_add(f,f),base.F64_mul(j,float64(-5)))),u))),base.F64_sub(k,f))),j)
return
}
func Fn29597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,b,g,s,t,u,v,w,h,f,x,y,i,d,e,z int32
var A,B,C,c,D,E,F,j,G,H,I,J int32
var k,K,L,l,N,n,O,P,Q,o,p,q,R int64
r=m.G0
b=r-16
m.G0=b
g= *_i32(a,uint32(l0)+uint32(_consts[317]))
if g!=10{goto c
}
if l3==0{goto b
}
d:k= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=k>>3+k
a:m.G0=b+16
return
b:s= *_i32(a,uint32(l0)+uint32(_consts[318]))
if s!=3{goto a
}
t=int32(*_u8(a,uint32(l0)+uint32(_consts[319])))
u= *_i32(a,uint32(l0))
v=int32(*_u8(a,uint32(l0)+uint32(_consts[320])))
w=int32(*_u8(a,uint32(u+v)+256))
if base.B2i32(t&253==0)|base.B2i32(w&254==2)!=0{goto a
}
h=8
f=b+h
x= *_i32(a,uint32(l1)+uint32(_consts[321]))
y= *_i32(a,uint32(x))
i=int32(*_u8(a,uint32(y)))
d=int32(*_u8(a,uint32(i)+uint32(_consts[322])))
e=int32(*_u8(a,uint32(i)+uint32(_consts[323])))
z= *_i32(a,uint32(l1)+uint32(_consts[324]))
A=int32(*_u8(a,uint32(z)+140))
if A&h!=0{goto e
}
G= *_i32(a,uint32(l1)+252)
H= *_i32(a,uint32(l1)+268)
P=Fn28198(m,G,H,e,d)
a=m.M
*_i64(a,uint32(b))=P
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+40)
Q=Fn28198(m,I,J,e,d)
a=m.M
o=Q
f: *_i64(a,uint32(f))=o
p= *_i64(a,uint32(b)+8)
q= *_i64(a,uint32(b))
if p<=q{goto a
}
R= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=R+(p-q)<<7
goto a
c:if l3==0{goto b
}
if g==11{goto d
}
goto b
e:B= *_i32(a,uint32(l1)+uint32(_consts[325]))
C= *_i32(a,uint32(l1)+252)
c=1
D= *_i32(a,uint32(l1)+268)
K=Fn28199(m,C<<(uint(c)%32),D,e,d)
a=m.M
*_i64(a,uint32(b))=K
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+40)
L=Fn28199(m,E<<(uint(c)%32),F,e,d)
a=m.M
*_i64(a,uint32(f))=L
j=B<<(uint(c)%32)-16
l=base.I64_extend_i32_u(int32(uint32(c<<(uint(j)%32))>>(uint(c)%32)))
N= *_i64(a,uint32(b))
n=base.I64_extend_i32_u(j)
*_i64(a,uint32(b))=(l+N)>>(uint(n)%64)
O= *_i64(a,uint32(f))
o=(O+l)>>(uint(n)%64)
goto f
}
func Fn29606(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,d,e,f,i,j,k int32
b=(l1-17)&255
if uint32(b)<=7{g= *_i32(a,uint32(l0+l2<<5+b<<2)+uint32(_consts[326]))
return g
}
c=l2&7
if l1==16{h= *_i32(a,uint32(l0+c<<3)+uint32(_consts[327]))
return h
}
d=3
e=int32(uint32(l2)>>(uint(d)%32))&1
f= *_i32(a,uint32(l0+c<<(uint(d)%32))+uint32(_consts[328]))
if l1==15{i= *_i32(a,uint32(l0+e<<3)+uint32(_consts[329]))
return i+f
}
j= *_i32(a,uint32(l0+int32(uint32(l2)>>1)&120+base.B2i32(l1!=13)<<2)+uint32(_consts[330]))
k= *_i32(a,uint32(l0+e<<3)+uint32(_consts[331]))
return j+(k+f)
}
func Fn29707(m*base.Module,l0 int32){a:=m.M
var h,b,c,d,e,f,i,j,g,k int32
h=4098
*_u16(a,uint32(l0)+4)=uint16(h)
*_i32(a,uint32(l0))=0
b=8
for{if b==8408{break
}
k=0
*_u8(a,uint32(l0+b))=uint8(k)
b=b+80
continue
break
}
c=0
d=l0+8408
for{if c==3840{break
}
e= *_i32(a,uint32(d))
if e==0{}else{f=l0+c
i= *_i32(a,uint32(f- -64))
j= *_i32(a,uint32(f+60))
g=i*j*200
if g==0{}else{base.MemoryFill(m,e,int32(0),g)
}
}
c=c+80
d=d+4
continue
break
}
return
}
func Fn29828(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,l,c,b,n,d,e,o,f,p,q,r,s int32
var t,g,u int32
_=p
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+104)
if k==0{goto a
}
if l2<=0{goto a
}
l= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+36)
b=l2
d:n= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(c)+60)
o= *_i32(a,uint32(l0)+104)
f= *_i32(a,uint32(l0))
p=Fn30187(m,c,n+(d-e),o+f*(e-d),f)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l1)+52)
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l1,l+l2-b,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
g=b-s
if 0<g{b=g
goto d
}
a:u=m.G0
m.G0=u+32
return 0
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn29912(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j int32
var b int64
c=int32(*_u8(a,uint32(l0-25)))
d=int32(*_u8(a,uint32(l0-26)))
e=int32(*_u8(a,uint32(l0-27)))
f=int32(*_u8(a,uint32(l0-28)))
g=int32(*_u8(a,uint32(l0-29)))
h=int32(*_u8(a,uint32(l0-30)))
i=int32(*_u8(a,uint32(l0-32)))
j=int32(*_u8(a,uint32(l0-31)))
b=base.I64_extend_i32_u(int32(uint32((c+(d+(e+(f+(g+(h+(i+j))))))+4)&65528)>>3))*72340172838076673
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+192)=b
*_i64(a,uint32(l0)+160)=b
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0))=b
return
}
func Fn30008(m*base.Module,l0 int32)int32{a:=m.M
var g,h,d,l,e,n,o,f,i,p,b,q int32
var j,c,r,k int64
g= *_i32(a,uint32(l0)+12)
h=5
d= *_i32(a,uint32(l0)+8)
if d<=0{e=h
goto a
}
if g<=0{e=h
goto a
}
l= *_i32(a,uint32(l0)+4)
switch l{case 0,4:goto c
default:e=4
}
a:n= *_i32(a,uint32(l0)+92)
if n==0{goto d
}
e:return 0
c:o= *_i32(a,uint32(l0)+160)
Fn38023(m,o)
a=m.M
j=0
*_i64(a,uint32(l0)+52)=j
f=0
*_i32(a,uint32(l0)+160)=f
c=base.I64_extend_i32_s(g)*base.I64_extend_i32_s(d)+31
i=4
if c!=j{goto f
}
g:p=Fn38022(m,i*base.I32_wrap_i64(c))
a=m.M
b=p
b:if b==0{goto h
}
*_i32(a,uint32(l0)+56)=d
*_i32(a,uint32(l0)+160)=b
*_i32(a,uint32(l0)+52)=(b+31)& -32
return 1
d: *_i32(a,uint32(l0)+92)=e
goto e
f:r=base.I64_div_u_s(int64(2147418112),c)
k=base.I64_extend_i32_u(i)
if 4294967295<uint64(c*k){b=f
goto b
}
if uint64(r)<uint64(k){b=f
goto b
}
goto g
h:q= *_i32(a,uint32(l0)+92)
if q==0{goto i
}
j:return 0
i: *_i32(a,uint32(l0)+92)=1
goto j
}
func Fn30185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var b,e,a,c,g,f int32
var h,j,i,k int64
b= *(*int32)(unsafe.Add(d,uint32(l3)))
e= *(*int32)(unsafe.Add(d,uint32(l2)))
if l1<=0{a=e
}else{if e!=0{a=e
}else{h=base.I64_extend_i32_u(l1)
j=base.I64_div_u_s(h+base.I64_extend_i32_s(b)*base.I64_extend_i32_s(l0)-1,h)
a=base.I32_wrap_i64(j)
}
}
if l0<=0{c=b
}else{if b!=0{c=b
}else{i=base.I64_extend_i32_u(l0)
k=base.I64_div_u_s(i+base.I64_extend_i32_s(a)*base.I64_extend_i32_s(l1)-1,i)
c=base.I32_wrap_i64(k)
}
}
g=0
if uint32(a-1073741824)<3221225473{f=g
}else{if uint32(c-1073741824)<3221225473{f=g
}else{*(*int32)(unsafe.Add(d,uint32(l2)))=a
*(*int32)(unsafe.Add(d,uint32(l3)))=c
f=1
}
}
return f
}
func Fn30346(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+332)
f= *_i32(a,uint32(l0)+364)
g= *_i32(a,uint32(f)+16)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return
}
i= *_i32(a,uint32(b)+32)
switch i{case 0: *_i32(a,uint32(b)+32)=2
j= *_i32(a,uint32(l0)+184)
if j!=0{}else{k= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=k+1
}
case 1: *_i32(a,uint32(b)+32)=2
case 2:l= *_i32(a,uint32(l0)+184)
if l!=0{*_i32(a,uint32(b)+32)=1
}else{}
n= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=n+1
default:}
o= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=o+1
p=m.G0
m.G0=p+32
return
}
}
func Fn30377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,k,l,n,o,c,d,b,e,g,p,q,r,s,t int32
var f,h,u,v int32
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+60)
if 0<l{goto b
}
c:v=m.G0
m.G0=v+32
return
a:base.Wasm_trap_unreachable()
for{}
b:n= *_i32(a,uint32(l0)+356)
o= *_i32(a,uint32(l0)+68)
c=l1
d=l3
b=o
e=n+28
g=0
d:p= *_i32(a,uint32(c))
q= *_i32(a,uint32(d))
r= *_i32(a,uint32(b+12))
s= *_i32(a,uint32(e))
m.T0[s].(func(*base.Module,int32,int32,int32,int32))(m,l0,b,p+l2<<2,q+r*l4<<2)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
f=4
h=g+1
u= *_i32(a,uint32(l0)+60)
if h<u{c=c+f
d=d+f
b=b+84
e=e+f
g=h
goto d
}
goto c
e:return
}
func Fn30711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,d,i,j,k,l,e,n,o,c,f,p,q,r,g int32
var s int32
b= *_i32(a,uint32(l0)+364)
h= *_i32(a,uint32(l0)+200)
if h!=0{goto c
}
d:n= *_i32(a,uint32(l0)+272)
if 0<n{goto e
}
a:return 1
c:d= *_i32(a,uint32(b)+76)
if d!=0{goto f
}
i= *_i32(a,uint32(b)+80)
Fn30714(m,l0,i)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=(k+1)&7
l= *_i32(a,uint32(l0)+200)
e=l
g: *_i32(a,uint32(b)+76)=e-1
goto d
f:e=d
goto g
b:return 0
e:o= *_i32(a,uint32(l0)+328)
c=l1
f=0
h:p= *_i32(a,uint32(c))
q=int32(*_i16(a,uint32(p)))
Fn30715(m,l0,b+212,int32(uint32(q)>>(uint(o)%32))&1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
g=f+1
s= *_i32(a,uint32(l0)+272)
if g<s{c=c+4
f=g
goto h
}
goto a
goto a
}
func Fn30744(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,b,d,r,s,t,u,v,e,h,f,i,w,x int32
var y,j,z,c,k,g,l,n int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+8)=l0
d= *_i32(a,uint32(l1)+20)
r= *_i32(a,uint32(l1)+12)
s=m.T0[r].(func(*base.Module,int32)int32)(m,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+4)
v=base.I32_rem_u_s(s,u)
e=d+v<<2
h= *_i32(a,uint32(e))
if h==0{g=e
goto b
}
f=e
i=h
d:w= *_i32(a,uint32(l1)+16)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,i,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{g=f
goto b
}
j=f-4
if uint32(j)<uint32(d){goto e
}
c=j
f:k= *_i32(a,uint32(c))
if k!=0{f=c
i=k
goto d
}
g=c
b:l= *_i32(a,uint32(g))
m.G0=b+16
if l!=0{goto g
}
n=0
h:return n
c:base.Wasm_trap_unreachable()
for{}
a:return 0
e:z= *_i32(a,uint32(l1)+4)
c=d+z<<2-4
goto f
g:n=l+4
goto h
}
func Fn30801(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var j,k,l,e,c,f,n,o,g,a,p,d,h,i,q int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if uint32(c)<uint32(e){goto c
}
i=85
d:q=m.G0
m.G0=q+32
return i
b:base.Wasm_trap_unreachable()
for{}
c:f= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if f!=0{goto e
}
g=e-c
if uint32(g)<uint32(l2){goto f
}
a=l2
g:if l2==0{d=a
goto a
}
if a==0{d=a
goto a
}
p= *(*int32)(unsafe.Add(b,uint32(l0)))
base.MemoryCopy(m,l1,p+c,a)
d=a
a: *(*int32)(unsafe.Add(b,uint32(l0)+8))=d+c
if uint32(d)<uint32(l2){goto h
}
h=0
i:i=h
goto d
e:n=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,l1,l2)
b=m.M
o=m.ExcPending
if o==0{d=n
goto a
}
return 0
f:a=g
goto g
h:h=85
goto i
}
func Fn30827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,k,e,c,l,f,n,o,p,q,r,g,d int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
b=j-16
m.G0=b
k=0
*_u8(a,uint32(b)+15)=uint8(k)
e=85
c= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+4)
if uint32(l)<=uint32(c){d=e
goto a
}
f= *_i32(a,uint32(l0)+20)
if f!=0{goto c
}
q= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(q+c)))
*_u8(a,uint32(b)+15)=uint8(r)
g=c
d: *_i32(a,uint32(l0)+8)=g+1
d=0
a: *_i32(a,uint32(l1))=d
s=int32(*_u8(a,uint32(b)+15))
m.G0=b+16
return s
b:base.Wasm_trap_unreachable()
for{}
c:n=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,b+15,1)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if n!=1{d=e
goto a
}
p= *_i32(a,uint32(l0)+8)
g=p
goto d
e:return 0
}
func Fn30874(m*base.Module,l0 int32)int32{a:=m.M
var c,d,k,e,b,l,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+176)
d=c+10
k= *_i32(a,uint32(l0)+180)
if uint32(d)<=uint32(k){e=int32(*_u16(a,uint32(c)))
b=8
l=e<<(uint(b)%32)|int32(uint32(e)>>(uint(b)%32))
*_u16(a,uint32(l0)+32)=uint16(l)
f=int32(*_u16(a,uint32(c)+2))
*_i32(a,uint32(l0)+36)=base.I32_extend16_s(f<<(uint(b)%32)|int32(uint32(f)>>(uint(b)%32)))
g=int32(*_u16(a,uint32(c)+4))
*_i32(a,uint32(l0)+40)=base.I32_extend16_s(g<<(uint(b)%32)|int32(uint32(g)>>(uint(b)%32)))
h=int32(*_u16(a,uint32(c)+6))
*_i32(a,uint32(l0)+44)=base.I32_extend16_s(h<<(uint(b)%32)|int32(uint32(h)>>(uint(b)%32)))
i=int32(*_u16(a,uint32(c)+8))
*_i32(a,uint32(l0)+176)=d
*_i32(a,uint32(l0)+48)=base.I32_extend16_s(i<<(uint(b)%32)|int32(uint32(i)>>(uint(b)%32)))
j=0
}else{j=20
}
return j
}
func Fn30950(m*base.Module,l0 int32)int32{a:=m.M
var p,d,e,q,f,g,h,i,r,j,k int64
var l,s,t,u,n,b,v,c,o int32
p=int64(*_u16(a,uint32(l0)+228))
l= *_i32(a,uint32(l0)+220)
if l==0{d=int64(*_i16(a,uint32(l0)+250))
if d==0{s= *_i32(a,uint32(l0)+212)
c=s
}else{e=int64(*_i16(a,uint32(l0)+248))
if e==0{t= *_i32(a,uint32(l0)+216)
c=t
}else{q=int64(*_i32(a,uint32(l0)+212))
f=q*e
g=63
h= -8192
i=14
r=int64(*_i32(a,uint32(l0)+216))
j=r*d
u=m.G0
n=16
b=u-n
m.G0=b
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(j+j>>(uint(g)%64)-h)>>(uint(i)%64)))
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(int64(uint64(f+f>>(uint(g)%64)-h)>>(uint(i)%64)))
v=Fn30833(m,b+8)
a=m.M
m.G0=b+n
c=v
}
}
*_i32(a,uint32(l0)+220)=c
o=c
}else{o=l
}
k=base.I64_extend_i32_s(o)*p
return base.I32_wrap_i64(int64(uint64(k+k>>63+32768)>>16))
}
func Fn31100(m*base.Module,l0 int32)int32{a:=m.M
var d,s,t,u,e,j,k,v,f,l,n,g,o,w,x,y int32
var p,c,q,r,z,h,A,B,C,D,i,E,F,G,b int32
d=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
e=u-16
m.G0=e
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+320)
v= *_i32(a,uint32(j)+96)
f= *_i32(a,uint32(v)+4)
if f==0{goto e
}
l= *_i32(a,uint32(f)+16)
if l==0{goto f
}
n=f+20
g=n
g:o= *_i32(a,uint32(g))
w= *_i32(a,uint32(o))
x= *_i32(a,uint32(w)+8)
y=Fn37990(m,x,8657792)
a=m.M
if y==0{goto h
}
p=g+4
if uint32(p)<uint32(n+l<<2){g=p
goto g
}
c=0
b:if c==0{b=d
goto a
}
if k==0{b=d
goto a
}
q= *_i32(a,uint32(k))
if q==0{b=d
goto a
}
r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if r==0{b=d
goto a
}
h= *_i32(a,uint32(l0))
A= *_i32(a,uint32(h)+100)
B= *_i32(a,uint32(h)+304)
C= *_i32(a,uint32(h)+4)
D= *_i32(a,uint32(r))
i=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,A,B+C*252,e+12)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
if i!=0{b=i
goto a
}
F= *_i32(a,uint32(l0)+40)
G= *_i32(a,uint32(e)+12)
*_i32(a,uint32(F))=G
b=i
a:m.G0=e+16
return b
d:base.Wasm_trap_unreachable()
for{}
e:c=0
goto b
f:c=0
goto b
h:c=o
goto b
c:return 0
}
func Fn31172(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,i,b,c,g,j,h,k,l,n,d int32
e=6
f= *_i32(a,uint32(l0)+280)
if f<=0{d=e
goto a
}
i= *_i32(a,uint32(l0)+284)
b=i-8
c=1
b:g=b+12
j= *_i32(a,uint32(b+8))
h=Fn37990(m,j,l1)
a=m.M
if f<=c{goto c
}
if h!=0{b=g
c=c+1
goto b
}
c:if h!=0{d=e
goto a
}
k=int32(*_u8(a,uint32(g)))
if k!=0{goto d
}
*_i32(a,uint32(l2))=2
n= *_i32(a,uint32(b+16))
*_i32(a,uint32(l2)+4)=n
e:d=0
a:return d
d: *_i32(a,uint32(l2))=1
l= *_i32(a,uint32(b+16))
*_i32(a,uint32(l2)+4)=l
goto e
}
func Fn31177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,f,h,i,d,j,k,l,c,n,o,p,q,r,s int32
var t,u,v,e int32
g=m.G0
b=g-16
m.G0=b
if uint32(l1)<=255{goto c
}
d=Fn30831(m,l0,25737824,b+11)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{e=d
goto b
}
k=0
*_u16(a,uint32(l2)+10)=uint16(k)
l=int32(*_u8(a,uint32(b)+11))
c=128
n=l-c
*_u16(a,uint32(l2))=uint16(n)
o=int32(*_u8(a,uint32(b)+12))
p=o-c
*_u16(a,uint32(l2)+2)=uint16(p)
q=int32(*_u8(a,uint32(b)+13))
r=q-c
*_u16(a,uint32(l2)+4)=uint16(r)
s=int32(*_u8(a,uint32(b)+14))
t=s-c
*_u16(a,uint32(l2)+6)=uint16(t)
u=int32(*_u8(a,uint32(b)+15))
v=u-c
*_u16(a,uint32(l2)+8)=uint16(v)
e=d
b:m.G0=b+16
return e
c:if l1&4!=0{goto d
}
f=25737792
e:h=Fn30831(m,l0,f,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=h
goto b
d:f=25737760
goto e
a:return 0
}
func Fn31185(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l0)+140)
Fn31184(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+144)
Fn30730(m,b,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
g= *_i32(a,uint32(l0)+132)
Fn30730(m,b,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+132)=0
i= *_i32(a,uint32(l0)+136)
Fn30730(m,b,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
k= *_i32(a,uint32(l0)+20)
Fn30730(m,b,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
n= *_i32(a,uint32(l0)+24)
Fn30730(m,b,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
p= *_i32(a,uint32(l0)+32)
Fn30730(m,b,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
r= *_i32(a,uint32(l0)+140)
Fn30730(m,b,r)
a=m.M
s=m.ExcPending
if s==0{*_i32(a,uint32(l0)+140)=0
goto c
}
a:return
}
func Fn31196(m*base.Module,l0 int32)int32{a:=m.M
var c,h,o,i,d,p,j,e,f,q,k,g,l,r,b,n int32
c=0
h=int32(*_u8(a,uint32(l0)))
o=base.B2i32(h==45)
i=l0+o
d=int32(*_i8(a,uint32(i)))
p=int32(*_u8(a,uint32(int32(uint32(d&248)>>3))+uint32(_consts[332])))
if int32(uint32(p)>>(uint(d&7)%32))&1==c{b=c
goto a
}
j=d
e=c
f=i+1
b:if 3274<base.I32_extend16_s(e){goto c
}
q=int32(*_u8(a,uint32(j)+uint32(_consts[333])))
k=q+e*10
g=int32(*_i8(a,uint32(f)))
l=1
r=int32(*_u8(a,uint32(int32(uint32(g&248)>>3))+uint32(_consts[332])))
if int32(uint32(r)>>(uint(g&7)%32))&l!=0{j=g
e=k
f=f+l
goto b
}
b=k
a:if h==45{goto d
}
n=b
e:return base.I32_extend16_s(n)
c:b=32767
goto a
d:n=0-b
goto e
}
func Fn31264(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,f,g,n,o,c,p,q,r,h,s,i,t int32
var u,d,e,v int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
f= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=f
g= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(g)+12)
o= *_i32(a,uint32(n)+16)
c=m.T0[o].(func(*base.Module,int32,int32)int32)(m,g,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(q)+16)
h=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l0,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto e
}
b:d=h
e=b+8
c:v= *_i32(a,uint32(e))
*_i32(a,uint32(l1))=v
m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:i=b+12
if h==0{d=c
e=i
goto c
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(b)+8)
if uint32(t)<=uint32(u){d=c
e=i
goto c
}
goto b
goto b
}
func Fn31302(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,l,c,n,d,e,f,g,o,h,p,q,r int32
i=m.G0
j=m.G4
if i-j<65536{base.Wasm_trap_unreachable()
for{}
}else{k=m.G0
b=k-16
m.G0=b
if l2!=0{l=int32(*_u8(a,uint32(l0)+356))
if l!=0{c=1447908440
}else{c=1986884728
}
e=812
f=912
g=c
}else{n=int32(*_u8(a,uint32(l0)+264))
if n!=0{d=1213027416
}else{d=1752003704
}
e=808
f=908
g=d
}
o= *_i32(a,uint32(l0)+556)
h=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,l1,b+12)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
if h==0{q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+e))=q
r= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0+f))=r
}else{}
m.G0=b+16
return h
}
}
func Fn31382(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o int64
var e,b,f,p,q,g,h,i,j,k,r,c,d,l int32
_=r
*_i32(a,uint32(l0)+2756)=l1
n= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(l0)+4)=n
o= *_i64(a,uint32(l1)+564)
*_i64(a,uint32(l0)+12)=o
e= *_i32(a,uint32(l1)+28)
b= *_i32(a,uint32(l1)+24)
f=b& -3
if f!=1{goto a
}
b:g=e|1
c: *_i32(a,uint32(l0)+2748)=g
h=2
i=base.B2i32(b&-2==h)
j=i|h
if b==4{goto d
}
k=i
e:r=base.B2i32(b==2)
if b==2{goto f
}
c=k
g:if f==1{goto h
}
d=c|4
i:if b==2{goto j
}
l=d
k: *_i32(a,uint32(l0)+2752)=l
return 0
a:p= *_i32(a,uint32(l1)+4)
q=int32(*_u8(a,uint32(p)+12))
if q&1==0{g=e
goto c
}
goto b
d:k=j
goto e
f:c=j
goto g
h:d=c
goto i
j:l=d|8
goto k
}
func Fn31389(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,e,b,c,d,n,o,p,f,q,r,g,s int32
var h,t,u int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
if l0!=0{goto c
}
d:u=m.G0
m.G0=u+32
return
b:base.Wasm_trap_unreachable()
for{}
c:l= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l)+100)
b=16
e:c=l0+b
d= *_i32(a,uint32(c))
if d!=0{goto f
}
g:h=b+4
if h!=364{b=h
goto e
}
Fn30730(m,e,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
f:n= *_i32(a,uint32(b)+uint32(_consts[334]))
o= *_i32(a,uint32(n)+4)
p= *_i32(a,uint32(o<<2)+uint32(_consts[335]))
f= *_i32(a,uint32(p)+16)
if f!=0{goto h
}
g=d
i:Fn30730(m,e,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c))=0
goto g
h:m.T0[f].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q==0{r= *_i32(a,uint32(c))
g=r
goto i
}
a:return
}
func Fn31500(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,a,i,b,h,j,e,f,g int32
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(l1)<=uint32(d){g=d
goto b
}
a=d
c:i=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
switch i{case 0,9,10,12,13,32:e=a
goto a
default:g=a
case 37:goto d
}
b: *(*int32)(unsafe.Add(c,uint32(l0)))=g
return
e:g=f
goto b
a:f=e+1
if uint32(f)<uint32(l1){a=f
goto c
}
goto e
d:b=a+1
h=37
f:switch h-10{case 0,3:goto g
default:}
if l1!=b{goto h
}
e=l1
goto a
g:e=b-1
goto a
h:j=int32(*(*uint8)(unsafe.Add(c,uint32(b))))
b=b+1
h=j
goto f
}
func Fn31505(m*base.Module,l0 int32)int32{a:=m.M
var Z,au,d,q,J,j,av,k,aa,aw,K,L,N,b,ab,ac int32
var r,s,t,ad,O,ax,u,ae,v,g,e,l,P,Q,af,w int32
var x,ag,y,z,A,ah,ai,R,aj,c,h,ay,ak,al,n,B int32
var am,S,az,C,an,D,i,f,o,T,U,ao,E,F,ap,G int32
var H,I,aq,ar,V,as,p,at,W,X,Y int32
Z=0
au=m.G0
d=au-16
m.G0=d
q= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0))
if uint32(q)<=uint32(J){N=J
goto f
}
j=J
k:av=int32(*_u8(a,uint32(j)))
switch av{case 0,9,10,12,13,32:K=j
goto b
default:N=j
case 37:goto l
}
f: *_i32(a,uint32(l0))=N
b= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=ab
ac=d+12
r=10
s=0
t= *_i32(a,uint32(ac))
if uint32(b)<=uint32(t){c=s
goto c
}
ad=int32(*_u8(a,uint32(t)))
switch ad-43{case 0,2:goto m
default:u=t
ae=1
}
n:v=base.I32_div_u_s(int32(2147483647),r)
if uint32(b)<=uint32(u){goto o
}
g=u
e=s
l=0
p:P=int32(*_u8(a,uint32(g)))
switch P{case 0,9,10,12,13,32:y=g
z=e
A=l
goto d
default:}
if base.I32_extend8_s(P)<0{y=g
z=e
A=l
goto d
}
Q=int32(*_i8(a,uint32(P)+uint32(_consts[336])))
if uint32(r)<=uint32(Q){y=g
z=e
A=l
goto d
}
af=1
if v<e{w=af
x=e
goto g
}
if e==v{goto q
}
r:w=l
x=r*e+Q
g:ag=g+1
if ag!=b{g=ag
e=x
l=w
goto p
}
y=b
z=x
A=w
d:if A&255!=0{goto s
}
ah=z
t:ai=y
R=ah
u: *_i32(a,uint32(ac))=ai
if ae!=0{goto v
}
aj=0-R
w:c=aj
c:h= *_i32(a,uint32(d)+12)
if ab==h{Y=Z
goto h
}
if uint32(b)<=uint32(h){W=h
X=c
goto i
}
ay=int32(*_u8(a,uint32(h)))
if ay!=35{W=h
X=c
goto i
}
ak=h+1
*_i32(a,uint32(d)+12)=ak
al=d+12
n=0
if uint32(c-37)<4294967261{p=n
goto a
}
B= *_i32(a,uint32(al))
if uint32(b)<=uint32(B){p=n
goto a
}
am=int32(*_u8(a,uint32(B)))
switch am-43{case 0,2:goto x
default:C=B
an=1
}
y:D=base.I32_div_u_s(int32(2147483647),c)
if uint32(b)<=uint32(C){goto z
}
i=C
f=n
o=0
A:T=int32(*_u8(a,uint32(i)))
switch T{case 0,9,10,12,13,32:G=i
H=f
I=o
goto e
default:}
if base.I32_extend8_s(T)<0{G=i
H=f
I=o
goto e
}
U=int32(*_i8(a,uint32(T)+uint32(_consts[336])))
if uint32(c)<=uint32(U){G=i
H=f
I=o
goto e
}
ao=1
if D<f{E=ao
F=f
goto j
}
if f==D{goto B
}
C:E=o
F=c*f+U
j:ap=i+1
if ap!=b{i=ap
f=F
o=E
goto A
}
G=b
H=F
I=E
e:if I&255!=0{goto D
}
aq=H
E:ar=G
V=aq
F: *_i32(a,uint32(al))=ar
if an!=0{goto G
}
as=0-V
H:p=as
a:at= *_i32(a,uint32(d)+12)
if ak==at{Y=Z
goto h
}
W=at
X=p
i: *_i32(a,uint32(l0))=W
Y=X
h:m.G0=d+16
return Y
I:N=L
goto f
b:L=K+1
if uint32(L)<uint32(q){j=L
goto k
}
goto I
l:k=j+1
aa=37
J:switch aa-10{case 0,3:goto K
default:}
if q!=k{goto L
}
K=q
goto b
K:K=k-1
goto b
L:aw=int32(*_u8(a,uint32(k)))
k=k+1
aa=aw
goto J
m:O=t+1
if O==b{c=s
goto c
}
ax=int32(*_u8(a,uint32(O)))
switch ax-43{case 0,2:c=s
goto c
default:u=O
ae=base.B2i32(ad!=45)
goto n
}
o:ai=u
R=0
goto u
q:if r*v^2147483647<Q{w=af
x=v
goto g
}
goto r
s:ah=2147483647
goto t
v:aj=R
goto w
x:S=B+1
if S==b{p=n
goto a
}
az=int32(*_u8(a,uint32(S)))
switch az-43{case 0,2:p=n
goto a
default:C=S
an=base.B2i32(am!=45)
goto y
}
z:ar=C
V=0
goto F
B:if c*D^2147483647<U{E=ao
F=D
goto j
}
goto C
D:aq=2147483647
goto E
G:as=V
goto H
}
func Fn31539(m*base.Module,l0 int32){a:=m.M
var h,c,f,g,d,e,i,b int32
h= *_i32(a,uint32(l0)+12)
if 0<h{goto b
}
c=3
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+8)
if uint32(g)<=uint32(f){b=c
goto a
}
d=f
c:e=d+1
*_i32(a,uint32(l0))=e
i=int32(*_u8(a,uint32(d)))
switch i-9{case 0,23:goto d
case 1,4:goto e
default:case 17:b=c
goto a
case 50:goto f
}
b:return
a: *_i32(a,uint32(l0)+12)=b
goto b
f:b=1
goto a
e:b=2
goto a
d:if e!=g{d=e
goto c
}
b=c
goto a
}
func Fn31582(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,c,n,d,f,o,p,q,r,s,t,g,u,v,h int32
var i,e,j,k int32
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(c)+128)
d= *_i32(a,uint32(n)+52)
if d==0{goto a
}
r= *_i32(a,uint32(d)+4)
s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s))
g=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,r,l1,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if g!=0{k=g
goto c
}
v= *_i32(a,uint32(b)+12)
h=b+8
i=v
d:e= *_i32(a,uint32(h))
*_i32(a,uint32(l2)+12)=e
j=0
*_i32(a,uint32(l2))=j
*_i32(a,uint32(l2)+4)=e
*_i32(a,uint32(l2)+8)=e+i
k=j
c:m.G0=b+16
return k
a:f=l1<<2
o= *_i32(a,uint32(c)+428)
p= *_i32(a,uint32(c)+432)
q= *_i32(a,uint32(p+f))
h=f+o
i=q
goto d
b:return 0
}
func Fn31921(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,c,j,k,l,e,d,n,o,p,f,q,r int32
var s,t,u,v int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0))=25838692
b= *_i32(a,uint32(l0)+112)
if b==0{goto b
}
c= *_i32(a,uint32(b)+992)
*_i32(a,uint32(b)+992)=0
if c!=0{goto e
}
f:e= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(e)+996)
*_i32(a,uint32(e)+996)=0
if d!=0{goto g
}
c:f= *_i32(a,uint32(l0)+112)
if f==0{goto b
}
q=Fn31909(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn33742(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=Fn32061(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=m.G0
m.G0=v+32
return t
d:base.Wasm_trap_unreachable()
for{}
e:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return 0
g:n= *_i32(a,uint32(d))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn32292(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,k,l,f,g,c,h,n,i,o,p,d,j,q,r int32
var s,t,u,v,w int32
e=0
if l0!=l1{goto c
}
d:return
c:b= *_i32(a,uint32(l0)+4)
if b!=0{goto e
}
f:u= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=u
v=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(v)
w=int32(*_u16(a,uint32(l1)+8))
*_u16(a,uint32(l0)+8)=uint16(w)
*_i32(a,uint32(l1)+4)=0
goto d
e:k= *_i32(a,uint32(b)+52)
Fn33742(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if 0<f{goto g
}
h:q=int32(*_u8(a,uint32(b)+16))
if q!=0{goto i
}
b:Fn33742(m,b)
a=m.M
t=m.ExcPending
if t==0{goto f
}
a:return
g:g=f
c=e
h=e
j:n= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(n+c))
if i!=0{goto k
}
d=g
l:j=h+1
if j<d{g=d
c=c+4
h=j
goto j
}
goto h
k:Fn33742(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+4)
d=p
goto l
i:r= *_i32(a,uint32(b)+8)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn32693(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,c,d,f,g,h int32
var i,j,k,l int64
b=l2
e= *_i32(a,uint32(l1))
if e==9{i= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=i
j= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=j
k= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=k
l= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=l
return
}
if uint32(b-1)<=998{c=0
*_i32(a,uint32(l0)+24)=c
d=1
*_u8(a,uint32(l0)+20)=uint8(d)
*_i32(a,uint32(l0)+16)=c
*_u16(a,uint32(l0)+14)=uint16(b)
*_u16(a,uint32(l0)+12)=uint16(d)
*_i32(a,uint32(l0))=4
f=int32(*_u16(a,uint32(l1)+21))
*_u16(a,uint32(l0)+21)=uint16(f)
g=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(g)
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=h
return
}
*_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0))=9
*_i32(a,uint32(l0)+8)=65810
return
}
func Fn32845(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C int32
_,_,_,_,_,_,_,_,_,_,_,_=e,g,i,k,n,p,r,t,v,x,z,B
*_i32(a,uint32(l0))=25862760
b=int32(*_u8(a,uint32(l0)+792))
if b!=0{goto b
}
c:e=Fn35521(m,l0+720)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn35521(m,l0+656)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn35521(m,l0+592)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35521(m,l0+528)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35521(m,l0+464)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,l0+400)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,l0+336)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,l0+272)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,l0+208)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,l0+144)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,l0+76)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35521(m,l0+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return l0
b:c= *_i32(a,uint32(l0)+784)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
a:return 0
}
func Fn32857(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g,h,i,c,j,k,l,n int32
_=k
b= *_i32(a,uint32(l0)+68)
if b&64!=0{goto d
}
if b&128!=0{goto e
}
g= *_i32(a,uint32(l0)+12)
if base.B2i32(g==0)==0{goto b
}
h=int32(*_u8(a,uint32(l0)+16))
if l2&16!=0{goto b
}
if h&1==0{goto b
}
Fn32050(m,l1,math.Float64frombits(uint64(0x8000000000000000)))
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d:Fn32050(m,l1,math.Float64frombits(uint64(0x7ff8000000000000)))
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
e:if b&1!=0{goto f
}
Fn32050(m,l1,math.Float64frombits(uint64(0x7ff0000000000000)))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
f:Fn32050(m,l1,math.Float64frombits(uint64(0xfff0000000000000)))
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
b:c=Fn34278(m,64)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto g
}
c:Fn32058(m,l1,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
g:k=Fn32395(m,c,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn32987(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,e,l,n,o,p,q,r,s,t,f,u int32
var g,d,v,w,x,y,b,z int32
var A,B int64
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
e=4
l= *_i32(a,uint32(k-e))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-e))
q= *_i32(a,uint32(p)+4)
if n!=q{b=c
goto a
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+8)
f=0
u= *_i32(a,uint32(l1)+8)
if base.B2i32(t==f)==base.B2i32(u!=f){b=c
goto a
}
g= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
if g!=0{b=c
goto a
}
d:A= *_i64(a,uint32(l0)+16)
B= *_i64(a,uint32(l1)+16)
b=base.B2i32(A==B)
a:z=m.G0
m.G0=z+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
if x!=0{goto d
}
b=c
goto a
e:return 0
}
func Fn32997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,e,l,n,o,p,q,r,s,t,f,u int32
var g,d,v,w,x,y,z,A,b,B int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
e=4
l= *_i32(a,uint32(k-e))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-e))
q= *_i32(a,uint32(p)+4)
if n!=q{b=c
goto a
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+8)
f=0
u= *_i32(a,uint32(l1)+8)
if base.B2i32(t==f)==base.B2i32(u!=f){b=c
goto a
}
g= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
if g!=0{b=c
goto a
}
d:z=int32(*_u8(a,uint32(l1)+16))
A=int32(*_u8(a,uint32(l0)+16))
b=base.B2i32(z==A)
a:B=m.G0
m.G0=B+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
if x!=0{goto d
}
b=c
goto a
e:return 0
}
func Fn33002(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,e,l,n,o,p,q,r,s,t,f,u int32
var g,d,v,w,x,y,b,z int32
var A,B float64
c=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
e=4
l= *_i32(a,uint32(k-e))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-e))
q= *_i32(a,uint32(p)+4)
if n!=q{b=c
goto a
}
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
if r!=s{b=c
goto a
}
t= *_i32(a,uint32(l0)+8)
f=0
u= *_i32(a,uint32(l1)+8)
if base.B2i32(t==f)==base.B2i32(u!=f){b=c
goto a
}
g= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l0)+12)
if d!=0{goto c
}
if g!=0{b=c
goto a
}
d:A= *_f64(a,uint32(l0)+16)
B= *_f64(a,uint32(l1)+16)
b=base.F64_eq(A,B)
a:z=m.G0
m.G0=z+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
if x!=0{goto d
}
b=c
goto a
e:return 0
}
func Fn33190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,h,i,j,b,k,e,l,f,n,g,o,p,q,r,c int32
d=0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l5))
if 0<k{c=d
goto a
}
if l2!=0{goto d
}
e=1
e:if e!=0{goto f
}
g: *_i32(a,uint32(l5))=1
c=d
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:if l2<0{goto h
}
f=l2
i: *_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=l1
if l4<0{goto j
}
g=l4
k: *_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=l3
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+52)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+8,b,l5)
a=m.M
r=m.ExcPending
if r!=0{goto l
}
c=q
goto a
d:e=l1
goto e
f:if l3!=0{goto b
}
if l4==0{goto b
}
goto g
h:l=Fn37997(m,l1)
a=m.M
f=l
goto i
j:n=Fn37997(m,l3)
a=m.M
g=n
goto k
l:return 0
}
func Fn33342(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,h,i,j,d,k,l,n,o,p,c,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_=t,v,x
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
*_i32(a,uint32(l0))=25880400
b= *_i32(a,uint32(l0)+92)
if b!=0{goto d
}
e:d= *_i32(a,uint32(l0)+224)
if d!=0{goto f
}
g:o= *_i32(a,uint32(l0)+272)
Fn34280(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l0)+280)
if c!=0{goto h
}
b:t=Fn34397(m,l0+232)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35521(m,l0+160)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,l0+96)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn31848(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=m.G0
m.G0=B+32
return z
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto e
}
a:return 0
f:k=Fn34827(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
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
func Fn33386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,l,g,c,n,d,o,h,i,e,p,f,q,j,r,s int32
var k int32
b=0
l= *_i32(a,uint32(l3))
if l<=b{goto c
}
k=b
d:return k
c:g=int32(*_u16(a,uint32(l1)+4))
c=base.I32_extend16_s(g)
if g&17!=0{d=0
goto a
}
if c&2!=0{d=l1+6
goto a
}
n= *_i32(a,uint32(l1)+16)
d=n
a:o= *_i32(a,uint32(l1)+8)
if c<0{goto e
}
h=c>>5
f:i=int32(*_u16(a,uint32(l2)+4))
e=base.I32_extend16_s(i)
if i&17!=0{f=b
goto b
}
if e&2!=0{goto g
}
p= *_i32(a,uint32(l2)+16)
f=p
b:q= *_i32(a,uint32(l2)+8)
if e<0{goto h
}
j=e>>5
i:r=Fn33387(m,l0,d,h,f,j,l3)
a=m.M
s=m.ExcPending
if s!=0{goto j
}
k=r
goto d
e:h=o
goto f
g:f=l2+6
goto b
h:j=q
goto i
j:return 0
}
func Fn33512(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,D,e,E,b,f,t,n,g,F,c,h,G,o,H,u int32
var v,p,I,q,i,J,w,x,K,y,L,r,j,z,N,A int32
var O,P,d,Q,s,k,B,R,C,S,T int32
_,_,_=K,Q,S
l=0
D=m.G0
e=D+ -64
m.G0=e
E=2
*_u16(a,uint32(e)+4)=uint16(E)
*_i32(a,uint32(e))=26254004
if l3<=l{goto b
}
b=l2
f=l
t= -1
n=l
f:g=0
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+12)=g
*_i32(a,uint32(c)+8)=g
*_i32(a,uint32(c)+4)=g
h=int32(*_i16(a,uint32(l0)+4))
if h&17!=0{o=g
goto c
}
if h&2!=0{o=l0+6
goto c
}
G= *_i32(a,uint32(l0)+16)
o=G
c:H= *_i32(a,uint32(l0)+8)
if h<0{goto g
}
u=h>>5
h:v=int32(*_u16(a,uint32(b)+4))
p=base.I32_extend16_s(v)
if v&17!=0{q=g
goto d
}
if p&2!=0{goto i
}
I= *_i32(a,uint32(b)+16)
q=I
d:i=0
J= *_i32(a,uint32(b)+8)
if p<i{goto j
}
w=p>>5
k:x=0
K=Fn35747(m,o+l1<<1,u-l1,q,w,x,c+8,c+4,c+12)
a=m.M
y= *_i32(a,uint32(c)+4)
L= *_i32(a,uint32(b)+8)
r=int32(*_i16(a,uint32(b)+4))
if r<x{goto l
}
j=r>>5
m:if y!=j{goto n
}
o:P= *_i32(a,uint32(c)+8)
d=P
a:m.G0=c+16
Q=base.B2i32(f<d)
if f<d{goto p
}
s=f
q:if f<d{goto r
}
k=t
s:B=n+1
if l3!=B{b=b- -64
f=s
t=k
n=B
goto f
}
if k<0{goto b
}
Fn31688(m,l4,2,k*3)
a=m.M
R=m.ExcPending
if R!=0{goto e
}
C=l1+s
t:S=Fn35521(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
m.G0=e- -64
return C
b:C=0-l1
goto t
g:u=H
goto h
i:q=b+6
goto d
j:w=J
goto k
l:j=L
goto m
n:if j==0{d=i
goto a
}
z=j-1
if y!=z{d=i
goto a
}
N= *_i32(a,uint32(b)+16)
if r&2!=0{goto u
}
A=N
v:O=int32(*_u16(a,uint32(z<<1+A)))
if O!=46{d=i
goto a
}
goto o
u:A=b+6
goto v
p:s=d
goto q
r:k=n
goto s
e:return 0
}
func Fn33566(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,f,p,q,r,s,t,g,u,h,v,i,d,w,e int32
var j,k,x,l,y,z,n,A,b int32
c=0
o= *_i32(a,uint32(l0))
f=4
p= *_i32(a,uint32(o-f))
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r-f))
t= *_i32(a,uint32(s)+4)
if q!=t{b=c
}else{g=int32(*_u16(a,uint32(l0)+8))
if g&1!=0{u=int32(*_u16(a,uint32(l1)+8))
b=u
}else{h=int32(*_u16(a,uint32(l1)+8))
if h&1!=0{b=c
}else{v= *_i32(a,uint32(l0)+12)
i=base.I32_extend16_s(g)
if i<0{d=v
}else{d=i>>5
}
w= *_i32(a,uint32(l1)+12)
e=base.I32_extend16_s(h)
if e<0{j=w
}else{j=e>>5
}
if d!=j{b=c
}else{k=l0+4
x= *_i32(a,uint32(l1)+20)
if e&2!=0{l=l1+10
}else{l=x
}
y= *_i32(a,uint32(k)+16)
z=int32(*_u16(a,uint32(k)+4))
if z&2!=0{n=l0+10
}else{n=y
}
A=Fn37983(m,n,l,d<<1)
a=m.M
b=base.B2i32(base.B2i32(A==0)!=0)
}
}
}
}
return b&1
}
func Fn33736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,i,d,j,k,c,e,f,l,n int32
g=m.G0
b=g-16
m.G0=b
Fn35503(m,l3)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u16(a,uint32(l1)+4))
if uint32(i)<32{goto a
}
*_i32(a,uint32(b)+12)=0
d=Fn33737(m,l1,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if d==0{goto a
}
k= *_i32(a,uint32(b)+12)
if 0<k{goto a
}
c= *_i32(a,uint32(d)+4)
if c==0{goto a
}
switch l2-16{case 0:e=c
goto c
default:case 16:goto d
}
a:m.G0=b+16
return l3
b:return 0
c:f= *_i32(a,uint32(e))
if f==0{goto a
}
*_i32(a,uint32(b)+8)=f
Fn35513(m,l3,1,b+8,-1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=n
goto a
d:e=c+4
goto c
}
func Fn33819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,c,b,g,o,e,p,q,r,s,t,d,f,h int32
var u,i,v,w,j,x,y,z,A,B,C int32
_=B
k=m.G0
l=m.G4
if k-l<65536{goto g
}
n=m.G0
c=n-80
m.G0=c
*_i32(a,uint32(c)+12)=l2
b=c+16
g=base.B2i32(l3== -1)
o=8
*_u16(a,uint32(b)+4)=uint16(o)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto h
}
if l3< -1{goto c
}
if base.B2i32(g==0)&base.B2i32(l3== -1)!=0{goto c
}
if g==0{goto d
}
if l3== -1{goto d
}
q=int32(*_u16(a,uint32(e+l3<<1)))
if q!=0{goto c
}
d=l3
f=8
e:if d<=1023{goto i
}
*_i32(a,uint32(b)+8)=d
h=f| -32
j: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+base.B2i32(g!=0)
f:u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+4)=u
i=0
*_i32(a,uint32(c)+8)=i
if l0==i{goto a
}
v=Fn15043(m,l0,25837900,25884568,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto a
}
j= *_i32(a,uint32(l0))
if l1!=0{goto k
}
z= *_i32(a,uint32(j)+128)
m.T0[z].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a:B=Fn35521(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
m.G0=c+80
return
g:base.Wasm_trap_unreachable()
for{}
h:p=2
*_u16(a,uint32(b)+4)=uint16(p)
goto f
d:if l3!= -1{d=l3
f=8
goto e
}
s=Fn35766(m,e)
a=m.M
t=int32(*_u16(a,uint32(b)+4))
d=s
f=t
goto e
c:r=1
*_u16(a,uint32(b)+4)=uint16(r)
*_i64(a,uint32(b)+12)=0
goto f
i:h=f&31|d<<5
goto j
b:return
k:x= *_i32(a,uint32(j)+132)
m.T0[x].(func(*base.Module,int32,int32,int32))(m,l0,b,c+8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
goto a
}
func Fn33927(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,e,b,f,g,c,l,h,d,i,j int32
if l1<=0{goto a
}
k= *_i32(a,uint32(l0)+380)
e= *_i32(a,uint32(l0)+384)
b=k
f=l1+1
d:if b==e{goto a
}
g=int32(*_u16(a,uint32(b)))
if e!=0{goto c
}
if g!=0{goto c
}
*_i32(a,uint32(l0)+384)=b
return
a:return
c:c=b+2
*_i32(a,uint32(l0)+380)=c
if g&64512!=55296{d=c
goto b
}
if c==e{d=c
goto b
}
l=int32(*_u16(a,uint32(c)))
if l&64512!=56320{d=c
goto b
}
h=b+4
*_i32(a,uint32(l0)+380)=h
d=h
b:i=1
j=f-i
if uint32(i)<uint32(j){b=d
f=j
goto d
}
goto a
goto a
}
func Fn33974(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,e,f,b,g,h,o,c,p,q,r,s,d,i int32
var t,j,u,v,w,x int32
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
*_i32(a,uint32(l0))=25890032
e= *_i32(a,uint32(l0)+76)
if e!=0{goto c
}
d: *_i64(a,uint32(l0)+76)=0
v=Fn34167(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=m.G0
m.G0=x+32
return v
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(l0)+80)
if 0<f{goto e
}
j=e
f:Fn34280(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:b=0
g=f
h=0
g:o= *_i32(a,uint32(l0)+76)
c= *_i32(a,uint32(o+b))
if c!=0{goto h
}
d=g
i:i=h+1
if i<d{b=b+4
g=d
h=i
goto g
}
t= *_i32(a,uint32(l0)+76)
j=t
goto f
h:p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,c)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(l0)+80)
d=s
goto i
}
a:return 0
}
func Fn33982(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,b,k,l,n,c,o,p,q,d,r,s int32
var t,e,u,v,w,x,y,z int32
_=x
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25890188
i= *_i32(a,uint32(l0)+84)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+12)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+16)
if e!=0{goto j
}
b:x=Fn35521(m,l0+20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=m.G0
m.G0=z+32
return l0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto i
j:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn33983(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,b,k,l,n,c,o,p,q,d,r,s int32
var t,e,u,v,w,x,y,z,A int32
_=x
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25890188
i= *_i32(a,uint32(l0)+84)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+12)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+16)
if e!=0{goto j
}
b:x=Fn35521(m,l0+20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn33742(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=m.G0
m.G0=A+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto e
f:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto i
j:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn34085(m*base.Module,l0 int32){a:=m.M
var b,e,k,f,l,g,c,n,d,h,o,i,p,q,j,r int32
var s,t,u,v int32
_=s
b=l0+68
e=int32(*_u16(a,uint32(l0)+72))
if e&1!=0{goto d
}
f=int32(*_u16(a,uint32(l0)+8))
if f&1!=0{goto a
}
l= *_i32(a,uint32(l0)+76)
g=base.I32_extend16_s(e)
if g<0{goto e
}
c=g>>5
f:n= *_i32(a,uint32(l0)+12)
d=base.I32_extend16_s(f)
if d<0{goto g
}
h=d>>5
h:if c!=h{goto a
}
o= *_i32(a,uint32(l0)+20)
if d&2!=0{goto i
}
i=o
j:p= *_i32(a,uint32(b)+16)
q=int32(*_u16(a,uint32(b)+4))
if q&2!=0{goto k
}
j=p
l:r=Fn37983(m,j,i,c<<1)
a=m.M
if r==0{goto b
}
a:s=Fn35527(m,b,l0+4)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u= *_i32(a,uint32(l0)+264)
*_u8(a,uint32(l0)+260)=uint8(base.B2i32(u!=0))
Fn34086(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b:return
d:k=int32(*_u16(a,uint32(l0)+8))
if k&1==0{goto a
}
goto b
e:c=l
goto f
g:h=n
goto h
i:i=l0+10
goto j
k:j=l0+74
goto l
c:return
}
func Fn34131(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,c,e,o,b,p,f,q,d,g,h,i,r,s int32
var t,u,v,j,w,x,y,z,A int32
_=s
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
c=n-80
m.G0=c
e=Fn34278(m,76)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(c)+12)=25892832
b=c+16
p=8
*_u16(a,uint32(b)+4)=uint16(p)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+12))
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
g:i=Fn34166(m,e,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35521(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=u
*_i32(a,uint32(i))=25892888
v= *_i32(a,uint32(l0)+68)
if v==0{goto b
}
j= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(j))
x= *_i32(a,uint32(w)+12)
y=m.T0[x].(func(*base.Module,int32)int32)(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn34169(m,i,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=c+80
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:q=2
*_u16(a,uint32(b)+4)=uint16(q)
goto g
e:h=g&31|d<<5
goto f
}
func Fn34140(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,i,j,b,k,e,l,n,f,o,p,q,r,g,s int32
var t,u,v,c,w int32
var x int64
_,_=l,o
d=0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
b=Fn34168(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b))=25893180
e=76
l=Fn35514(m,b+e,l1+e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=140
o=Fn35514(m,b+f,l1+f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
x= *_i64(a,uint32(l1)+204)
*_i64(a,uint32(b)+204)=x
q=int32(*_u8(a,uint32(l1)+212))
*_u8(a,uint32(b)+212)=uint8(q)
r= *_i32(a,uint32(l1)+216)
if r==0{c=d
goto b
}
g=Fn34278(m,220)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g==0{c=d
goto b
}
t= *_i32(a,uint32(l1)+216)
u=Fn34140(m,g,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
b: *_i32(a,uint32(b)+216)=c
w=m.G0
m.G0=w+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,p,q,i,b,c,d,j,r,e,k,f,l,g,n,s int32
var o int32
h= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(h+l1<<3))
q= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(q))
b=l1
c=l3
d=p
for{j=d>>31
r=int32(*_u8(a,uint32(i+(d^j-j)+l2+1)))
e=h+8+b<<3
k=b
for{f= *_i32(a,uint32(e))
l=1
g=k+l
n=f>>31
s=int32(*_u8(a,uint32(i+(f^n-n)+l2+l)))
if r==s{e=e+8
k=g
continue
}
break
break
}
o=1
if o<c{b=g
c=c-o
d=f
continue
}
break
break
}
return g
}
func Fn34286(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var o,a,p,h,d,q,b,i,j,e,f,k,g,l,n,r int32
_=r
o=m.G0
a=o-32
m.G0=a
if 0<=l1{h=l1
d=0
}else{p=45
*(*uint8)(unsafe.Add(c,uint32(l0)))=uint8(p)
h=0-l1
d=1
}
q=0
*(*uint8)(unsafe.Add(c,uint32(a)+29))=uint8(q)
b=h
i=a+29
j=d
for{e=i-1
f=10
k=base.I32_div_u_s(b,f)
g=b-k*f
if uint32(g&254)<uint32(f){l=g|48
}else{l=g+55
}
*(*uint8)(unsafe.Add(c,uint32(e)))=uint8(l)
n=j+1
if 10<=uint32(b){b=k
i=e
j=n
continue
}
break
break
}
r=Fn37985(m,l0+d,e)
c=m.M
m.G0=a+32
return n
}
func Fn34288(m*base.Module,l0 int32,l1 int32,l2 int32)int32{o:=m.M
var f,c,d,g,a,b,h,i,j,k,e,l,n int32
if l0==0{goto a
}
if l1==0{goto b
}
if l2!=0{goto c
}
d:n=0
e:return n
a:if l1!=0{goto f
}
f=0
g:return f
f:f= -1
goto g
b:return 1
c:c=l0
d=l1
g=l2
h:a=int32(*(*uint8)(unsafe.Add(o,uint32(d))))
b=int32(*(*uint8)(unsafe.Add(o,uint32(c))))
if b==0{goto i
}
if a&255==0{goto j
}
if uint32((b-65)&255)<26{goto k
}
i=b
l:if uint32((a-65)&255)<26{goto m
}
j=a
n:k=i-j&255
if k!=0{n=k
goto e
}
e=1
l=g-e
if l!=0{c=c+e
d=d+e
g=l
goto h
}
goto d
i:if a&255!=0{goto o
}
h=0
p:return h
o:h= -1
goto p
j:return 1
k:i=b|32
goto l
m:j=a|32
goto n
}
func Fn34457(m*base.Module,l0 int32)int32{a:=m.M
var K,z,A,L,N,n,o,B,p,C,D,O,d,q,r,s int32
var an,P,Q,R,S,e,T,E,U,V,ao,W,h,i,F,X int32
var t,u,G,v,H,I,Y,f,w,x,y,ap,Z,aa,ab,ac int32
var g,ad,J,ae,af,aq,ag,j,k,ah,ai,b,ar,c,as,at int32
var au,aj,ak,al,av,l,am int32
K=int32(*(*uint8)(unsafe.Add(a,_consts[337])))
if K!=0{goto k
}
F=42
l:X=0
t= *_i32(a,uint32(l0)+8)
if t==X{goto m
}
u=t+1
G=int32(uint32(F)>>23)&256+F
v=int32(*_u8(a,uint32(t)))
H= *_i32(a,uint32(l0)+12)
if 0<=H{goto n
}
if 16<=uint32(v){goto o
}
ae=v
af=u
p:aq=Fn34231(m,l0,af,ae,G)
a=m.M
k=aq
c:switch k-1{case 0:am=X
goto j
case 1:goto q
case 2:goto r
default:}
s:return-1
k:z=9844352
A=K
t:L=int32(*_u8(a,uint32(z)))
if L==0{F=(A|128)&255
goto l
}
N=A&255
n= *_i32(a,uint32(l0)+8)
if n==0{goto u
}
o=n+1
B=int32(uint32(N)>>23)&256+N
p=int32(*_u8(a,uint32(n)))
C= *_i32(a,uint32(l0)+12)
if 0<=C{goto v
}
if 16<=uint32(p){goto w
}
U=p
V=o
x:ao=Fn34231(m,l0,V,U,B)
a=m.M
i=ao
d:if i&1!=0{z=z+1
A=L
goto t
}
goto s
u:i=0
goto d
a:i=h
goto d
f:W=0
*_i32(a,uint32(l0)+8)=W
h=W
goto a
v:if p!=B{goto f
}
*_i32(a,uint32(l0)+8)=o
D=1
*_i32(a,uint32(l0)+12)=C-D
if C!=0{h=D
goto a
}
O=int32(*_u8(a,uint32(o)))
if uint32(O)<32{h=D
goto a
}
i=O&1^3
goto d
w:d=p
q=n
r=o
y:s=d&255
if uint32(s)<=31{goto z
}
if d&1!=0{goto f
}
if uint32(s)<162{e=r
goto g
}
if uint32(s)<=215{e=q+2
goto g
}
if uint32(s)<=251{e=q+3
goto g
}
S=1
e=r+int32(uint32(d)>>(uint(S)%32))&S+3
g:T=e+1
E=int32(*_u8(a,uint32(e)))
if 16<=uint32(E){d=E
q=e
r=T
goto y
}
U=E
V=T
goto x
z:an=int32(*_u8(a,uint32(r)))
if B!=an{goto f
}
P=q+2
*_i32(a,uint32(l0)+8)=P
*_i32(a,uint32(l0)+12)=d-17
Q=1
if d&255!=16{h=Q
goto a
}
R=int32(*_u8(a,uint32(P)))
if uint32(R)<32{h=Q
goto a
}
i=R&1^3
goto d
j:return am
q:ah= *_i32(a,uint32(l0)+8)
ai=1
b=ah+ai
ar=int32(*_u8(a,uint32(ah)))
c=int32(uint32(ar)>>(uint(ai)%32))
if c<=80{goto A
}
if uint32(c)<=107{goto B
}
if uint32(c)<=125{goto C
}
aj=int32(*_u8(a,uint32(b)+2))
ak=int32(*_u8(a,uint32(b)+1))
al=int32(*_u8(a,uint32(b)))
if c==126{goto D
}
av=int32(*_u8(a,uint32(b)+3))
l=av|(ak<<16|al<<24|aj<<8)
e:am=l
goto j
r:return 1
m:k=0
goto c
b:k=j
goto c
h:ag=0
*_i32(a,uint32(l0)+8)=ag
j=ag
goto b
n:if v!=G{goto h
}
*_i32(a,uint32(l0)+8)=u
I=1
*_i32(a,uint32(l0)+12)=H-I
if H!=0{j=I
goto b
}
Y=int32(*_u8(a,uint32(u)))
if uint32(Y)<32{j=I
goto b
}
k=Y&1^3
goto c
o:f=v
w=t
x=u
E:y=f&255
if uint32(y)<=31{goto F
}
if f&1!=0{goto h
}
if uint32(y)<162{g=x
goto i
}
if uint32(y)<=215{g=w+2
goto i
}
if uint32(y)<=251{g=w+3
goto i
}
ac=1
g=x+int32(uint32(f)>>(uint(ac)%32))&ac+3
i:ad=g+1
J=int32(*_u8(a,uint32(g)))
if 16<=uint32(J){f=J
w=g
x=ad
goto E
}
ae=J
af=ad
goto p
F:ap=int32(*_u8(a,uint32(x)))
if G!=ap{goto h
}
Z=w+2
*_i32(a,uint32(l0)+8)=Z
*_i32(a,uint32(l0)+12)=f-17
aa=1
if f&255!=16{j=aa
goto b
}
ab=int32(*_u8(a,uint32(Z)))
if uint32(ab)<32{j=aa
goto b
}
k=ab&1^3
goto c
A:l=c-16
goto e
B:as=int32(*_u8(a,uint32(b)))
l=as|c<<8-20736
goto e
C:at=int32(*_u8(a,uint32(b)+1))
au=int32(*_u8(a,uint32(b)))
l=at|(c<<16|au<<8)-7077888
goto e
D:l=ak<<8|al<<16|aj
goto e
}
func Fn34472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,b,h,e int32
var d int64
c=0
d=0
*_i64(a,uint32(l0)+72)=d
f=2
*_u16(a,uint32(l0)+12)=uint16(f)
*_i64(a,uint32(l0)+80)=d
*_i64(a,uint32(l0)+88)=d
*_i32(a,uint32(l0)+95)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+8)=26254004
*_i32(a,uint32(l0))=25898480
g= *_i32(a,uint32(l1))
if g<=c{goto a
}
b:return l0
a:b=Fn34278(m,524)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
if b==0{goto d
}
base.MemoryFill(m,b+8,int32(0),int32(516))
*_i32(a,uint32(b)+4)=32
e=b+12
*_i32(a,uint32(b))=e
*_i32(a,uint32(l0)+76)=e
*_i32(a,uint32(l0)+72)=b
goto b
c:return 0
d: *_i32(a,uint32(l1))=7
*_i32(a,uint32(l0+72))=0
return l0
}
func Fn34507(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,c,j,k,l,d,n,e,f,o,p,q,r,s int32
var g int32
_=o
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+4)
c=Fn34566(m,i,l1,b+24,b+20)
a=m.M
if c!=0{goto b
}
g=0
c:m.G0=b+32
return g
b:if b+24==c{goto d
}
*_i32(a,uint32(b)+16)=c
q= *_i32(a,uint32(b)+20)
Fn35513(m,l2,0,b+16,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=s
e:g=1
goto c
d:j= *_i32(a,uint32(b)+20)
k=int32(*_u8(a,uint32(l2)+4))
if k&1!=0{goto f
}
g:d=0
n= *_i32(a,uint32(l2)+8)
e=int32(*_i16(a,uint32(l2)+4))
if e<d{goto h
}
f=e>>5
i:o=Fn35518(m,l2,d,f,b+24,0,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto e
f:l=2
*_u16(a,uint32(l2)+4)=uint16(l)
goto g
h:f=n
goto i
a:return 0
}
func Fn34525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,f,k,g,c,h,d,l,n,i,o,p,q,e int32
_=p
j=m.G0
b=j-16
m.G0=b
f=2
k= *_i32(a,uint32(l2))
if 0<k{e=f
goto a
}
g=int32(*_u16(a,uint32(l1)+4))
if g&17==0{goto c
}
d: *_i32(a,uint32(l2))=1
e=f
a:m.G0=b+16
return e
b:l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+12)=1
n= *_i32(a,uint32(l0)+4)
if c<0{goto e
}
i=c>>5
f:o=int32(*_i8(a,uint32(l0)+8))
p=Fn34571(m,n,d,d+i<<1,o,b+12)
a=m.M
q= *_i32(a,uint32(b)+12)
e=q
goto a
c:c=base.I32_extend16_s(g)
if c&2!=0{goto g
}
h= *_i32(a,uint32(l1)+16)
if h!=0{d=h
goto b
}
goto d
g:d=l1+6
goto b
e:i=l
goto f
}
func Fn34561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var w,b,l,n,o,p,q,x,y,z,A,r,c,B,f,g int32
var C,s,d,D,e,h,E,j,k,t,i,u,F int32
var v int64
_=z
w=m.G0
b=w-48
m.G0=b
l=int32(*_u16(a,uint32(l3)+4))
if l&1!=0{goto d
}
n=l&30
e: *_u16(a,uint32(l3)+4)=uint16(n)
v=0
*_i64(a,uint32(b)+20)=v
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l0
*_i64(a,uint32(b)+28)=v
o=0
*_u8(a,uint32(b)+36)=uint8(o)
if l4<o{goto f
}
p=l4
g:if l2!=0{goto h
}
q=l4
i:x=Fn34544(m,b+12,q,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto j
}
k:r= *_i32(a,uint32(b)+20)
if r!=0{goto l
}
m:m.G0=b+48
return
d:n=2
goto e
f:p=(l2-l1)>>1
goto g
h:q=p
goto i
a:return
j:z=Fn34560(m,l0,l1,l2,b+12,l5)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto k
l:c= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+28)
f=(B-r)>>1
if f< -1{goto b
}
g=int32(*_u16(a,uint32(c)+4))
if g&16==0{goto b
}
C= *_i32(a,uint32(c)+12)
s=g&2
if s!=0{goto n
}
d=C
o:if f== -1{goto p
}
if f<d{goto q
}
t=d
r:i=t
s:if i<=1023{goto t
}
*_i32(a,uint32(c)+8)=i
u=g| -32
u:F=u&65519
*_u16(a,uint32(c)+4)=uint16(F)
b:goto m
n:d=29
goto o
p:D= *_i32(a,uint32(c)+16)
if s!=0{goto v
}
e=D
w:if d<=0{k=e
goto c
}
h=e
x:E=int32(*_u16(a,uint32(h)))
if E==0{k=h
goto c
}
j=h+2
if uint32(j)<uint32(e+d<<1){h=j
goto x
}
k=j
c:i=(k-e)>>1
goto s
v:e=c+6
goto w
q:t=f
goto r
t:u=g&31|i<<5
goto u
}
func Fn34582(m*base.Module,l0 int32)int32{d:=m.M
var f,l,g,a,j,n,k,h,b,e,o,i,c int32
f=0
l= *(*int32)(unsafe.Add(d,uint32(l0)+8))
g=int32(*(*int16)(unsafe.Add(d,uint32(l0)+4)))
if g<f{goto b
}
a=g>>5
c:j=0
if base.B2i32(a<=j)|base.B2i32(a==j)!=0{c=f
goto a
}
n= *(*int32)(unsafe.Add(d,uint32(l0)+16))
if g&2!=0{goto d
}
k=n
e:h=k
b=f
f:e=int32(*(*uint16)(unsafe.Add(d,uint32(h))))
if 256<=uint32(e){goto g
}
o=int32(*(*uint8)(unsafe.Add(d,uint32(e)+uint32(_consts[338]))))
if o&4==0{c=b
goto a
}
h:i=b+1
if base.B2i32(i<a)&base.B2i32(uint32(i)<uint32(a))!=0{h=h+2
b=i
goto f
}
c=a
a:return c
b:a=l
goto c
d:k=l0+6
goto e
g:if uint32((e-8234)&65535)<65508{c=b
goto a
}
if 24<=uint32((e-8208)&65535){goto h
}
c=b
goto a
}
func Fn34671(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,j,k,d,l,e,n,o,f,p,q,r,s int32
var t,b,u int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if 0<l1{goto d
}
if l1<0{goto e
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+56)
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=s
a:u=m.G0
m.G0=u+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:c=l1
f:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+52)
d=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if uint32(c)<2{b=d
goto a
}
if d!= -1{c=c-1
goto f
}
b=d
goto a
b:return 0
e:e=l1+1
g:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+48)
f=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if e==0{b=f
goto a
}
if f!= -1{e=e+1
goto g
}
b=f
goto a
}
func Fn34844(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,d,v,w,e,f,g,j,k,l,n,o,p,q,h int32
var c,r,s,t,u int32
b=0
i= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0)+4)
if b<d{goto a
}
s=b
b:if s<i{goto c
}
t=b
d:u=t
e:return u
a:v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(l0))
e=i
f=v
g=w
j=b
k=d
f:if e==0{goto g
}
l=int32(*_u8(a,uint32(g)))
n=base.I32_extend8_s(l)
o=int32(*_u8(a,uint32(f)))
p=base.I32_extend8_s(o)
if p<n{goto h
}
q=j
i:if n<p{goto j
}
h=q
k:if l!=o{u=h
goto e
}
c=1
r=k-c
if r!=0{e=e-c
f=f+c
g=g+c
j=h
k=r
goto f
}
s=d
goto b
g:return 1
h:q=1
goto i
j:h= -1
goto k
c:t= -1
goto d
}
func Fn35313(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,p,b,q,r,g,s,c,h,j,t,e,u,v,d,w int32
var x,k,y,l,n,i,o int32
var z int64
f=0
p=m.G0
b=p-48
m.G0=b
if l0==f{goto c
}
g=l0
d:s= *_i32(a,uint32(l3))
if s<=0{goto e
}
o=f
f:m.G0=b+48
return o
c:q=Fn34392(m)
a=m.M
r=m.ExcPending
if r==0{g=q
goto d
}
g:return 0
e:c=b+16
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+4)=l1
h=0
*_u8(a,uint32(c)+20)=uint8(h)
*_i32(a,uint32(c))=25895356
if h<l2{goto h
}
j=h
i: *_i32(a,uint32(c)+8)=j
*_i32(a,uint32(b)+40)=g
t=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+44)=t
z= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+8)=z
e=0
Fn35303(m,b+8,e,e,c,e,e,l3)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
v= *_i32(a,uint32(l3))
if 0<v{i=f
goto b
}
d= *_i32(a,uint32(c)+16)
w=int32(*_u8(a,uint32(c)+20))
if w!=0{goto j
}
if l3==0{goto a
}
if d<0{goto a
}
x= *_i32(a,uint32(l3))
if 0<x{goto a
}
if d<l2{goto k
}
if l2==d{goto l
}
l=15
m:n=l
n: *_i32(a,uint32(l3))=n
a:i=d
b:o=i
goto f
h:j=l2
goto i
j: *_i32(a,uint32(l3))=15
i=d
goto b
k:k=0
*_u8(a,uint32(l1+d))=uint8(k)
y= *_i32(a,uint32(l3))
if y== -124{n=k
goto n
}
goto a
l:l= -124
goto m
}
func Fn35318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,o,b,p,q,f,r,c,g,i,s,t,u,d,v,w int32
var j,x,k,l,h,n int32
var y int64
e=0
o=m.G0
b=o-48
m.G0=b
if l0==e{goto c
}
f=l0
d:r= *_i32(a,uint32(l3))
if r<=0{goto e
}
n=e
f:m.G0=b+48
return n
c:p=Fn34392(m)
a=m.M
q=m.ExcPending
if q==0{f=p
goto d
}
g:return 0
e:c=b+16
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+4)=l1
g=0
*_u8(a,uint32(c)+20)=uint8(g)
*_i32(a,uint32(c))=25895356
if g<l2{goto h
}
i=g
i: *_i32(a,uint32(c)+8)=i
s=Fn37997(m,f)
a=m.M
*_i32(a,uint32(b)+44)=s
*_i32(a,uint32(b)+40)=f
y= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+8)=y
Fn35314(m,b+8,c,1,l3)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
u= *_i32(a,uint32(l3))
if 0<u{h=e
goto b
}
d= *_i32(a,uint32(c)+16)
v=int32(*_u8(a,uint32(c)+20))
if v!=0{goto j
}
if l3==0{goto a
}
if d<0{goto a
}
w= *_i32(a,uint32(l3))
if 0<w{goto a
}
if d<l2{goto k
}
if l2==d{goto l
}
k=15
m:l=k
n: *_i32(a,uint32(l3))=l
a:h=d
b:n=h
goto f
h:i=l2
goto i
j: *_i32(a,uint32(l3))=15
h=d
goto b
k:j=0
*_u8(a,uint32(l1+d))=uint8(j)
x= *_i32(a,uint32(l3))
if x== -124{l=j
goto n
}
goto a
l:k= -124
goto m
}
func Fn35428(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,h,b,r,k,e,l,n,i,s,f,g,o,c,t int32
var p,q int32
_=s
d= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(d))
if j<=l1{goto b
}
p=j
c:q=base.B2i32(l2<p)
d:return q
b:h= *_i32(a,uint32(l0)+16)
b=h-1
if h<2{c=b
goto a
}
r= *_i32(a,uint32(d+h<<2-8))
if r<=l1{c=b
goto a
}
k=int32(uint32(b)>>1)
if k==0{c=b
goto a
}
e=k
l=0
n=b
e:i= *_i32(a,uint32(d+e<<2))
s=base.B2i32(l1<i)
if l1<i{goto f
}
f=e
g:if l1<i{goto h
}
g=n
i:o=int32(uint32(f+g)>>1)
if f!=o{e=o
l=f
n=g
goto e
}
c=g
a:if c&1!=0{q=0
goto d
}
t= *_i32(a,uint32(d+c<<2))
p=t
goto c
f:f=l
goto g
h:g=e
goto i
}
func Fn35715(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,j,f,k,l,n,g,o,e,h,p,i,b int32
c= -1
if l2<0{b=c
goto a
}
d=l1&268435455
switch int32(uint32(l1)>>28)-8{case 0:goto b
case 1:goto c
default:b=c
}
a:return b
c:n= *_i32(a,uint32(l0)+8)
g=n+d<<1
o=int32(*_u16(a,uint32(g)))
if uint32(o)<=uint32(l2){b=c
goto a
}
e=int32(*_u16(a,uint32(g+l2<<1)+2))
h= *_i32(a,uint32(l0)+32)
if h<=e{goto d
}
i=e
e:b=i|1610612736
goto a
b:if d==0{b=c
goto a
}
j= *_i32(a,uint32(l0)+4)
f=j+d<<2
k= *_i32(a,uint32(f))
if k<=l2{b=c
goto a
}
l= *_i32(a,uint32(f+l2<<2)+4)
return l
d:p= *_i32(a,uint32(l0)+28)
i=p+(e-h)
goto e
}
func Fn35798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,j,d,k,l,n,e,o,p,q,f,r,s,t,u int32
var c int32
var v,w,g,x,y,h int64
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
i= *_i32(a,uint32(l0))
if i!=878368812{c=b
goto a
}
j= *_i32(a,uint32(l1))
if j!=878368812{c=b
goto a
}
d= *_i32(a,uint32(l0)+52)
k= *_i32(a,uint32(l1)+52)
if d!=k{c=b
goto a
}
l= *_i32(a,uint32(l0)+60)
n= *_i32(a,uint32(l1)+60)
if l!=n{c=b
goto a
}
e= *_i32(a,uint32(l0)+40)
o= *_i32(a,uint32(l0)+28)
if e<=o{goto c
}
p= *_i32(a,uint32(d)+40)
w=m.T0[p].(func(*base.Module,int32)int64)(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=w
d:f= *_i32(a,uint32(l1)+40)
r= *_i32(a,uint32(l1)+28)
if f<=r{goto e
}
s= *_i32(a,uint32(l1)+52)
t= *_i32(a,uint32(s)+40)
y=m.T0[t].(func(*base.Module,int32)int64)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
h=y
f:c=base.B2i32(g==h)
a:return c
c:v= *_i64(a,uint32(l0)+32)
g=v+base.I64_extend_i32_s(e)
goto d
b:return 0
e:x= *_i64(a,uint32(l1)+32)
h=x+base.I64_extend_i32_s(f)
goto f
}
func Fn35801(m*base.Module,l0 int32){a:=m.M
var j,c,k,d,l,n,b,e,o,p,f,q,g,h,i,r int32
if l0==0{goto b
}
j= *_i32(a,uint32(l0))
if j!=878368812{goto c
}
c= *_i32(a,uint32(l0)+4)
if c&4==0{goto d
}
k= *_i32(a,uint32(l0)+52)
d= *_i32(a,uint32(k)+48)
if d!=0{goto e
}
b=c
f:e=b& -5
*_i32(a,uint32(l0)+4)=e
if b&2!=0{goto g
}
h=e
h:i=0
*_i32(a,uint32(l0)+52)=i
if h&1==i{goto i
}
*_i32(a,uint32(l0))=0
Fn34280(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
b:return
c:return
d:return
e:m.T0[d].(func(*base.Module,int32))(m,l0)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0)+4)
b=n
goto f
}
a:return
g:o= *_i32(a,uint32(l0)+56)
Fn34280(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
*_i32(a,uint32(l0)+56)=f
*_i32(a,uint32(l0)+24)=f
q= *_i32(a,uint32(l0)+4)
g=q& -3
*_i32(a,uint32(l0)+4)=g
h=g
goto h
i:return
}
func Fn35805(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,g,h,b,i,j,c,d int32
var f,k int64
e=0
g= *_i32(a,uint32(l2))
if e<g{d=e
goto a
}
h= *_i32(a,uint32(l1)+12)
if 0<h{goto b
}
b=Fn35800(m,l0,64,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l2))
if 0<j{d=b
goto a
}
*_i32(a,uint32(b)+60)=l1
*_i32(a,uint32(b)+52)=26275256
*_i32(a,uint32(b)+8)=0
f= -1
*_i64(a,uint32(b)+88)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=1
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+28)=1
k=int64(*_i32(a,uint32(l1)+16))
*_i64(a,uint32(b)+80)=k
c= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+64)=c
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+68)=c+32
d=b
a:return d
b: *_i32(a,uint32(l2))=16
return 0
c:return 0
}
func Fn36062(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c,j,k,l int32
d=m.G0
b=d-16
m.G0=b
if l0!=0{goto b
}
Fn37790(m,9260470,9132116,719,8491772)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560245,9132116,721,8491772)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9260364,9132116,720,8491772)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l2==0{goto d
}
e=int32(*_u16(a,uint32(l0)))
if e!=2{goto c
}
f= *_i32(a,uint32(l0)+24)
if uint32(f)<uint32(l2){goto e
}
c= -1
f:m.G0=b+16
return c
e:g=Fn36056(m,l0,b+8)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=i
c=g
goto f
}
a:return 0
}
func Fn36151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,b,c,k,n,f,o,p,q,r,s,t,u,l,j int32
var g,d,e int32
h=0
i= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(i){d=i
e=h
goto a
}
b=i
c=h
k=h
c:n= *_i32(a,uint32(l3)+20)
f=m.T0[n].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l3))
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if 127<uint32(f){d=b
e=c
goto a
}
s= *_i32(a,uint32(l3)+48)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,f,4)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{d=b
e=c
goto a
}
if 55<uint32(f){d=b
e=c
goto a
}
if uint32(int32(uint32(47-f)>>3))<uint32(c){goto d
}
l=k+1
j=c<<3+f-48
g=b+q
if uint32(l1)<=uint32(g){d=g
e=j
goto a
}
if uint32(l)<uint32(l2){b=g
c=j
k=l
goto c
}
d=g
e=j
a: *_i32(a,uint32(l0))=d
*_i32(a,uint32(l4))=e
return 0
b:return 0
d:return-200
}
func Fn36157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,f,i,j,c,e,k,d int32
_=i
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+4)=0
f= *_i32(a,uint32(h)+84)
if f!=0{goto b
}
c: *_i32(a,uint32(l0)+40)=l2
*_i32(a,uint32(l0)+36)=l1
d= -217
a:m.G0=b+16
return d
d:e= *_i32(a,uint32(c)+8)
switch e{case 0:d=e
goto a
case 1:goto e
default:}
k= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l3))=k
d=e
goto a
b: *_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
i=Fn36271(m,f,b+8,b+4)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
c= *_i32(a,uint32(b)+4)
if c!=0{goto d
}
goto c
f:return 0
e: *_i32(a,uint32(l3))=c+16
d=1
goto a
}
func Fn36164(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,e,b,h,i,f,j int32
c= *_i32(a,uint32(l1)+160)
if c&2!=0{goto b
}
*_i32(a,uint32(l1)+160)=c|2
if l0&128==0{goto a
}
d= *_i32(a,uint32(l1)+44)
g= *_i32(a,uint32(d)+72)
*_i32(a,uint32(d)+72)=g|128
e=384
if l0&e!=e{goto a
}
return-403
b:return-120
a:if l0&32768!=0{goto c
}
d:if l0&16!=0{goto e
}
f:return 0
c:b= *_i32(a,uint32(l1)+44)
h= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=h|32768
i= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=i&-1074790402|1
goto d
e:f= *_i32(a,uint32(l1)+44)
j= *_i32(a,uint32(f)+72)
*_i32(a,uint32(f)+72)=j|16
goto f
}
func Fn36283(m*base.Module,l0 int32)int32{a:=m.M
var s,j,b,c,d,k,t,l,e,u,f,n,v,o,w,p int32
var g,q,x,y,r,z,h,A,B,i int32
s=m.G0
j=16
b=s-j
m.G0=b
*_i32(a,uint32(b)+12)=l0
c=2
d=3
k=base.I32_div_s(c,d)
t= *_i32(a,uint32(b+12+k<<(uint(c)%32)))
l=255
e=1
u=int32(*_u16(a,uint32(int32(uint32(t)>>(uint(j-(c-k*d)<<(uint(d)%32))%32))&255&l<<(uint(e)%32))+uint32(_consts[339])))
f=3
n=base.I32_div_s(e,f)
v= *_i32(a,uint32(b+12+n<<2))
o=255
w=int32(*_u16(a,uint32(int32(uint32(v)>>(uint(16-(e-n*f)<<(uint(f)%32))%32))&l&o<<1)+uint32(_consts[340])))
p=0
g=3
q=base.I32_div_s(p,g)
x= *_i32(a,uint32(b+12+q<<2))
y=int32(*_u16(a,uint32(int32(uint32(x)>>(uint(16-(p-q*g)<<(uint(g)%32))%32))&o&255<<1)+uint32(_consts[341])))
r=u+w+y
if 2248<uint32(r){i=0
goto a
}
z= *_i32(a,uint32(b)+12)
h=r<<3
A= *_i32(a,uint32(h)+uint32(_consts[342]))
if z==A{goto c
}
b:i=0
a:m.G0=b+16
return i
c:B=int32(*_i16(a,uint32(h)+uint32(_consts[343])))
if 0<=B{i=h+26554112
goto a
}
goto b
goto b
}
func Fn36548(m*base.Module,l0 int32){a:=m.M
var h,b,e,i,f,c,j,k,l,n,g,o,d,p,q,r int32
if l0!=0{goto c
}
d:return
c:h= *_i32(a,uint32(l0)+4)
if h!=0{goto e
}
f:d= *_i32(a,uint32(l0)+104)
if d!=0{goto g
}
Fn38023(m,l0)
a=m.M
goto d
e:b=l0
e=0
h:Fn36468(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=int32(*_u8(a,uint32(b)))
if f&1!=0{goto i
}
n=f&252
*_u8(a,uint32(b))=uint8(n)
b:g=e+1
o= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(o){b=b+384
e=g
goto h
}
goto f
a:return
i:c= *_i32(a,uint32(b)+104)
if c==0{Fn38023(m,b)
a=m.M
goto b
}
j= *_i32(a,uint32(c)+508)
k= *_i32(a,uint32(c)+496)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,c,b,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
g:p= *_i32(a,uint32(d)+508)
q= *_i32(a,uint32(d)+496)
m.T0[q].(func(*base.Module,int32,int32,int32))(m,d,l0,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
}
func Fn36690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,e,j,k,l,n,o,c,p,q,f,r,s,g,d int32
var h int64
i=m.G0
b=i-48
m.G0=b
e= -1
j=Fn36688(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{d=e
goto b
}
if l3<0{goto c
}
*_i32(a,uint32(b)+24)=l1
h=4294967300
*_i64(a,uint32(b)+16)=h
*_i32(a,uint32(b)+36)=l3
*_i64(a,uint32(b)+28)=h
n= *_i32(a,uint32(l0)+768)
o= *_i32(a,uint32(n)+44)
c=Fn36662(m,l0,o,l2,l3,b+12,0,b+16,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto d
}
q= *_i32(a,uint32(c)+28)
f=q
e:Fn36628(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+12)
if f!=1{goto f
}
g=s
g:d=g
b:m.G0=b+48
return d
a:return 0
c:Fn36713(m,l0,8960644,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=e
goto b
d:f=7
goto e
f:g= -1
goto g
}
func Fn36753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ai,aj,ak,N,al,am,s,an,ao,ap,aq,ar,b,O,P,Q int32
var t,u,i,R,v,S,w,x,j,T,y,U,k,z,l,V int32
var A,W,B,X,c,d,e,h,as,C,n,o,D,Y,E,Z int32
var aa,F,p,q,G,ab,ac,ad,H,r,I,ae,J,af,ag,K int32
var f,g,at,au,ah,L,av int32
_=ap
ai=m.G0
aj=m.G4
if ai-aj<65536{goto j
}
ak=m.G0
m.G0=ak-32
N= *(*int32)(unsafe.Add(a,_consts[344]))
if N!=0{goto k
}
if l3==0{goto c
}
s= *_i32(a,uint32(l3)+100)
if s==0{goto c
}
an=Fn37997(m,s)
a=m.M
if uint32(l1)<uint32(an+1){goto l
}
b=s
m:if(l0^b)&3!=0{goto n
}
O=0
P=base.B2i32(l1!=O)
if b&3==O{goto o
}
if l1==0{goto p
}
Q=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0))=uint8(Q)
if Q==0{goto q
}
t=1
u=l0+t
i=l1-t
R=0
v=b+t
if v&3==R{goto d
}
if i==0{goto d
}
S=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(u))=uint8(S)
if S==0{f=i
g=u
goto a
}
w=2
x=l0+w
j=l1-w
T=0
y=b+w
if y&3==T{goto e
}
if j==0{goto e
}
U=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(U)
if U==0{f=j
g=x
goto a
}
k=3
z=l0+k
l=l1-k
V=0
A=b+k
if A&k==V{goto f
}
if l==0{goto f
}
W=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(z))=uint8(W)
if W==0{f=l
g=z
goto a
}
B=4
X=l1-B
c=X
d=l0+B
e=b+B
h=base.B2i32(X!=0)
b:if h==0{K=d
goto g
}
as=int32(*_u8(a,uint32(e)))
if as==0{goto r
}
if uint32(c)<4{p=c
q=d
G=e
goto h
}
C=c
n=d
o=e
s:D= *_i32(a,uint32(o))
Y= -2139062144
if(16843008-D|D)&Y!=Y{ab=C
ac=n
ad=o
goto t
}
*_i32(a,uint32(n))=D
E=4
Z=n+E
aa=o+E
F=C-E
if 3<uint32(F){C=F
n=Z
o=aa
goto s
}
p=F
q=Z
G=aa
h:if p==0{K=q
goto g
}
ab=p
ac=q
ad=G
t:H=ab
r=ac
I=ad
u:ae=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(r))=uint8(ae)
if ae==0{goto v
}
J=1
af=r+J
ag=H-J
if ag!=0{H=ag
r=af
I=I+J
goto u
}
K=af
g:f=0
g=K
a:if f!=0{goto w
}
x:at=0
*_u8(a,uint32(l0+l1-1))=uint8(at)
au=Fn37997(m,l0)
a=m.M
L=au
i:av=m.G0
m.G0=av+32
return L
j:base.Wasm_trap_unreachable()
for{}
k:al=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
am=m.ExcPending
if am==0{L=al
goto i
}
y:return 0
c:ah=0
*_u8(a,uint32(l0))=uint8(ah)
L=ah
goto i
l:ao= *(*int32)(unsafe.Add(a,_consts[126]))
ap=Fn36870(m,ao,9765956,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto y
}
ar= *_i32(a,uint32(l3)+100)
b=ar
goto m
n:p=l1
q=l0
G=b
goto h
o:c=l1
d=l0
e=b
h=P
goto b
p:c=l1
d=l0
e=b
h=P
goto b
q:f=l1
g=l0
goto a
d:c=i
d=u
e=v
h=base.B2i32(i!=R)
goto b
e:c=j
d=x
e=y
h=base.B2i32(j!=T)
goto b
f:c=l
d=z
e=A
h=base.B2i32(l!=V)
goto b
r:f=c
g=d
goto a
v:f=H
g=r
goto a
w:base.MemoryFill(m,g,int32(0),f)
goto x
}
func Fn36817(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,e,g,h,i,f,j,d,a int32
b= -1
e=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
switch e-142{case 0:goto c
case 1:a=b
goto a
default:}
if 0<=base.I32_extend8_s(e){goto d
}
f=2
if l1<f{a=b
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if 93<uint32((j+95)&255){a=b
goto a
}
d=f
b:a=d
a:return a
c:if l1<4{a=b
goto a
}
g=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if uint32((g+88)&255)<249{a=b
goto a
}
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
if 93<uint32((h+95)&255){a=b
goto a
}
i=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+3)))
if 94<=uint32((i+95)&255){a=b
goto a
}
d=4
goto b
d:d=1
goto b
}
func Fn36912(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,f,g,G,h,r,s,t,i,u,v int32
var w,H,I,J,K,L,N,O,P,c,j,k,l,n,o,p int64
var q,d,e,x,y,z,A,B,C,D int64
E=m.G0
b=E-208
m.G0=b
w=0
*_i64(a,uint32(b)+72)=w
*_i64(a,uint32(b)+64)=w
H= *(*int64)(unsafe.Add(a,_consts[345]))
*_i64(a,uint32(b))=H
I= *(*int64)(unsafe.Add(a,_consts[346]))
*_i64(a,uint32(b)+8)=I
J= *(*int64)(unsafe.Add(a,_consts[347]))
*_i64(a,uint32(b)+16)=J
K= *(*int64)(unsafe.Add(a,_consts[348]))
*_i64(a,uint32(b)+24)=K
L= *(*int64)(unsafe.Add(a,_consts[349]))
*_i64(a,uint32(b)+32)=L
N= *(*int64)(unsafe.Add(a,_consts[350]))
*_i64(a,uint32(b)+40)=N
O= *(*int64)(unsafe.Add(a,_consts[351]))
*_i64(a,uint32(b)+48)=O
P= *(*int64)(unsafe.Add(a,_consts[352]))
*_i64(a,uint32(b)+56)=P
Fn36909(m,b,l1,32)
a=m.M
F=m.G0
f=F-704
m.G0=f
g=b+80
G= *_i32(a,uint32(b+72))
h=int32(uint32(G)>>3)&127
r=g+h
if 112<=uint32(h){s=128-h
if s!=0{base.MemoryCopy(m,r,int32(26718608),s)
}else{}
Fn36910(m,b,g,f,f+640)
a=m.M
base.MemoryFill(m,g,int32(0),int32(112))
}else{t=112-h
if t==0{}else{base.MemoryCopy(m,r,int32(26718608),t)
}
}
c= *_i64(a,uint32(b- -64))
j=56
k=65280
l=40
n=16711680
o=24
p=4278190080
q=8
*_i64(a,uint32(b+192))=c<<(uint(j)%64)|c&k<<(uint(l)%64)|(c&n<<(uint(o)%64)|c&p<<(uint(q)%64))|(int64(uint64(c)>>(uint(q)%64))&p|int64(uint64(c)>>(uint(o)%64))&n|(int64(uint64(c)>>(uint(l)%64))&k|int64(uint64(c)>>(uint(j)%64))))
d= *_i64(a,uint32(b+72))
*_i64(a,uint32(b+200))=d<<(uint(j)%64)|d&k<<(uint(l)%64)|(d&n<<(uint(o)%64)|d&p<<(uint(q)%64))|(int64(uint64(d)>>(uint(q)%64))&p|int64(uint64(d)>>(uint(o)%64))&n|(int64(uint64(d)>>(uint(l)%64))&k|int64(uint64(d)>>(uint(j)%64))))
Fn36910(m,b,g,f,f+640)
a=m.M
i=0
for{e= *_i64(a,uint32(b+i))
x=56
y=65280
z=40
A=16711680
B=24
C=4278190080
D=8
*_i64(a,uint32(l0+i))=e<<(uint(x)%64)|e&y<<(uint(z)%64)|(e&A<<(uint(B)%64)|e&C<<(uint(D)%64))|(int64(uint64(e)>>(uint(D)%64))&C|int64(uint64(e)>>(uint(B)%64))&A|(int64(uint64(e)>>(uint(z)%64))&y|int64(uint64(e)>>(uint(x)%64))))
u=i+8
if u!=64{i=u
continue
}
break
break
}
v=704
Fn37037(m,f,v)
a=m.M
Fn37037(m,b,208)
a=m.M
m.G0=f+v
m.G0=b+208
return
}
func Fn37011(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var c,e,bC,bD,bE,f,P,Q,bF,bG,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,u,v,p,q,ad,r,bH,ae,d,b int32
var w,x,y,z,A,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,g,at,au,h,av,aw,i,ax,ay,j,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,B,C,D,aW,aX,aY,aZ,a0,a1,a2,a3,E int32
var F,G,a4,a5,a6,a7,a8,a9,ba,H,I,J,bb,bc,bd,be int32
var bf,bg,K,L,N,bh,bi,bj,bI,bk,bJ,bl,bK,bm,bL,bn int32
var bM,bo,bN,bp,bO,bq,bP,br,bQ,bs,bR,bt,bS,bu,bT,bv int32
var bU,bw,bV,bx,bW,bX,O,by,s,bY,bz,bA,bZ,o,n,b0 int32
var t,b1,b2,b3,bB int32
var b4,b5,b6,b7,l,k int64
c=m.G0
e=c+ -64
m.G0=e
if l2!=0{*_i64(a,uint32(e)+8)=7719281312240119090
*_i64(a,uint32(e))=3684054920433006693
*_i64(a,uint32(e)+48)=l4
bC= *_i32(a,uint32(l5))
*_i32(a,uint32(e)+16)=bC
b4= *_i64(a,uint32(l3))
*_i64(a,uint32(e)+56)=b4
b5= *_i64(a,uint32(l5+4))
*_i64(a,uint32(e)+20)=b5
b6= *_i64(a,uint32(l5+12))
*_i64(a,uint32(e)+28)=b6
b7= *_i64(a,uint32(l5+20))
*_i64(a,uint32(e)+36)=b7
bD= *_i32(a,uint32(l5+28))
*_i32(a,uint32(e)+44)=bD
bE=m.G0
f=bE+ -64
P= *_i32(a,uint32(c+-4))
Q= *_i32(a,uint32(c+-8))
bF= *_i32(a,uint32(c+-12))
bG= *_i32(a,uint32(c+-16))
R= *_i32(a,uint32(c+-20))
S= *_i32(a,uint32(c+-24))
T= *_i32(a,uint32(c+-28))
U= *_i32(a,uint32(c+-32))
V= *_i32(a,uint32(c+-36))
W= *_i32(a,uint32(c+-40))
X= *_i32(a,uint32(c+-44))
Y= *_i32(a,uint32(c+-48))
Z= *_i32(a,uint32(c+-52))
aa= *_i32(a,uint32(c+-56))
ab= *_i32(a,uint32(c+-60))
ac= *_i32(a,uint32(e))
u=l1
v=l0
l=l2
p=bF
q=bG
ad=0
for{if 63<uint64(l){d=u
b=v
w=ad
}else{k=0
*_i64(a,uint32(f)+56)=k
*_i64(a,uint32(f)+48)=k
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
r=0
for{bH=int32(*_u8(a,uint32(u+r)))
*_u8(a,uint32(r+f))=uint8(bH)
ae=r+1
if uint64(base.I64_extend_i32_u(ae))<uint64(l){r=ae
continue
}
break
break
}
d=f
b=f
w=v
}
x=X
y=Y
z=W
A=V
af=ac
ag=ab
ah=aa
ai=U
aj=S
ak=P
al=p
am=q
an=R
ao=Z
ap=T
aq=Q
ar= -20
for{as=y+af
g=16
at=base.I32_rotl(as^am,g)
au=at+ai
h=12
av=base.I32_rotl(au^y,h)
aw=av+as
i=8
ax=base.I32_rotl(aw^at,i)
ay=ax+au
j=7
az=base.I32_rotl(ay^av,j)
aA=A+ao
aB=base.I32_rotl(aA^ak,g)
aC=aB+an
aD=base.I32_rotl(aC^A,h)
aE=aD+aA
aF=az+aE
aG=z+ah
aH=base.I32_rotl(aG^aq,g)
aI=aH+aj
aJ=base.I32_rotl(aI^z,h)
aK=aJ+aG
aL=base.I32_rotl(aK^aH,i)
aM=base.I32_rotl(aF^aL,g)
aN=x+ag
aO=base.I32_rotl(aN^al,g)
aP=aO+ap
aQ=base.I32_rotl(aP^x,h)
aR=aQ+aN
aS=base.I32_rotl(aR^aO,i)
aT=aS+aP
aU=aM+aT
aV=base.I32_rotl(aU^az,h)
B=aV+aF
C=base.I32_rotl(B^aM,i)
D=C+aU
aW=base.I32_rotl(D^aV,j)
aX=base.I32_rotl(aB^aE,i)
aY=aX+aC
aZ=base.I32_rotl(aY^aD,j)
a0=aZ+aK
a1=base.I32_rotl(a0^aS,g)
a2=a1+ay
a3=base.I32_rotl(a2^aZ,h)
E=a3+a0
F=base.I32_rotl(E^a1,i)
G=F+a2
a4=base.I32_rotl(G^a3,j)
a5=aI+aL
a6=base.I32_rotl(a5^aJ,j)
a7=a6+aR
a8=base.I32_rotl(a7^ax,g)
a9=a8+aY
ba=base.I32_rotl(a9^a6,h)
H=ba+a7
I=base.I32_rotl(H^a8,i)
J=I+a9
bb=base.I32_rotl(J^ba,j)
bc=base.I32_rotl(aQ^aT,j)
bd=bc+aw
be=base.I32_rotl(bd^aX,g)
bf=be+a5
bg=base.I32_rotl(bf^bc,h)
K=bg+bd
L=base.I32_rotl(K^be,i)
N=L+bf
bh=base.I32_rotl(N^bg,j)
bi=ar+2
if bi!=0{x=bh
y=aW
z=bb
A=a4
af=K
ag=H
ah=E
ai=G
aj=N
ak=L
al=F
am=I
an=J
ao=B
ap=D
aq=C
ar=bi
continue
}
break
break
}
bj=4
bI= *_i32(a,uint32(d+bj))
bk=8
bJ= *_i32(a,uint32(d+bk))
bl=12
bK= *_i32(a,uint32(d+bl))
bm=16
bL= *_i32(a,uint32(d+bm))
bn=20
bM= *_i32(a,uint32(d+bn))
bo=24
bN= *_i32(a,uint32(d+bo))
bp=28
bO= *_i32(a,uint32(d+bp))
bq=32
bP= *_i32(a,uint32(d+bq))
br=36
bQ= *_i32(a,uint32(d+br))
bs=40
bR= *_i32(a,uint32(d+bs))
bt=44
bS= *_i32(a,uint32(d+bt))
bu=48
bT= *_i32(a,uint32(d+bu))
bv=52
bU= *_i32(a,uint32(d+bv))
bw=56
bV= *_i32(a,uint32(d+bw))
bx=60
bW= *_i32(a,uint32(d+bx))
bX= *_i32(a,uint32(d))
*_i32(a,uint32(b))=bX^(K+ac)
*_i32(a,uint32(b+bx))=bW^(L+P)
*_i32(a,uint32(b+bw))=bV^(C+Q)
*_i32(a,uint32(b+bv))=bU^(F+p)
*_i32(a,uint32(b+bu))=bT^(I+q)
*_i32(a,uint32(b+bt))=bS^(J+R)
*_i32(a,uint32(b+bs))=bR^(N+S)
*_i32(a,uint32(b+br))=bQ^(D+T)
*_i32(a,uint32(b+bq))=bP^(G+U)
*_i32(a,uint32(b+bp))=bO^(a4+V)
*_i32(a,uint32(b+bo))=bN^(bb+W)
*_i32(a,uint32(b+bn))=bM^(bh+X)
*_i32(a,uint32(b+bm))=bL^(aW+Y)
*_i32(a,uint32(b+bl))=bK^(B+Z)
*_i32(a,uint32(b+bk))=bJ^(E+aa)
*_i32(a,uint32(b+bj))=bI^(H+ab)
O=q+1
by=p+base.B2i32(O==0)
if uint64(l)<=64{break
}
bA= -64
u=d-bA
v=b-bA
l=l+ -64
p=by
q=O
ad=w
continue
break
}
if uint64(l)<=63{s=0
for{bY=int32(*_u8(a,uint32(s+b)))
*_u8(a,uint32(s+w))=uint8(bY)
bz=s+1
if uint32(bz)<uint32(base.I32_wrap_i64(l)){s=bz
continue
}
break
break
}
}else{}
*_i32(a,uint32(c+-12))=by
*_i32(a,uint32(c+-16))=O
bZ=m.G0
o=bZ-16
*_i32(a,uint32(o)+12)=e
n=0
for{b0= *_i32(a,uint32(o)+12)
t=0
*_u8(a,uint32(b0+n))=uint8(t)
b1= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b1+n+1))=uint8(t)
b2= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b2+n+2))=uint8(t)
b3= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b3+n+3))=uint8(t)
bB=n+4
if 64!=bB{n=bB
continue
}
break
break
}
}else{}
m.G0=e- -64
return 0
}
func Fn37041(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,g,d,r,h,s,i,j,k,t,u,l,n,o,e int32
var f,p,q,v,w,x int32
b=0
if l2==b{goto a
}
if l2!=1{goto b
}
f=b
p=b
c:q=l0+f
v=int32(*_u8(a,uint32(l1+f)))
w=int32(*_u8(a,uint32(q)))
x=v+(w+p)
*_u8(a,uint32(q))=uint8(x)
a:return
b:c=b
g=b
d:d=l0+c
r=int32(*_u8(a,uint32(d)))
h=l1+c
s=int32(*_u8(a,uint32(h)))
i=g+r+s
*_u8(a,uint32(d))=uint8(i)
j=1
k=d+j
t=int32(*_u8(a,uint32(h+j)))
u=int32(*_u8(a,uint32(k)))
l=8
n=t+(u+int32(uint32(i)>>(uint(l)%32)))
*_u8(a,uint32(k))=uint8(n)
o=int32(uint32(n)>>(uint(l)%32))
e=c+2
if l2&-2!=e{c=e
g=o
goto d
}
if l2&1==0{goto a
}
f=e
p=o
goto c
}
func Fn37228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,x,y,b,z,i,j,k,f,A,l,n,g,o,p,q int32
var B,c,r,d,s,C,t,e,u,D,h,E,v,F,G,H int32
var I,J,K int32
_=G
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
m.G0=y-32
b=Fn37137(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto i
}
i=Fn37997(m,b)
a=m.M
j=0
if j<i{goto j
}
k=j
k:f=k
l:if f<=0{goto d
}
A=int32(*_u8(a,uint32(b+f-1)))
if A!=45{goto m
}
n:u=0
Fn37099(m,l0,u,l2,9726474,u)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d:h=Fn15387(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h==0{goto e
}
v= *_i32(a,uint32(l0)+84)
if v==0{goto o
}
G=Fn15399(m,v,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:if b!=0{goto p
}
f:K=m.G0
m.G0=K+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:f=0
goto l
j:k=i
goto k
m:l=9510588
n=0
if b==n{goto c
}
g=Fn37997(m,l)
a=m.M
if g<=0{goto q
}
o=int32(*_u8(a,uint32(b)))
if o==0{goto c
}
p=0
if p<g{goto r
}
q=p
s:B=int32(*(*uint8)(unsafe.Add(a,_consts[353])))
c=b
r=o
t:if r&255!=B{goto g
}
if c==l{goto u
}
d=0
v:s=int32(*_u8(a,uint32(c+d)))
C=int32(*_u8(a,uint32(d)+uint32(_consts[353])))
if s!=C{goto g
}
if d==q-1{goto w
}
if s!=0{d=d+1
goto v
}
e=c
b:if e==0{goto d
}
goto n
c:e=n
goto b
q:e=b
goto b
r:q=g
goto s
g:t=int32(*_u8(a,uint32(c)+1))
if t!=0{c=c+1
r=t
goto t
}
goto c
u:e=c
goto b
w:e=c
goto b
o:Fn15359(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto e
p:I= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto f
goto f
}
func Fn37408(m*base.Module,l0 int32)int32{b:=m.M
var j,a,c,f,g,d,k,i,e,h int32
j=0
if l0==j{goto c
}
a=l0
c=l0
f=j
d:g= *(*int32)(unsafe.Add(b,uint32(a)))
d=int32(*(*uint16)(unsafe.Add(b,uint32(a)+8)))
if uint32(d)<=28788{goto e
}
if d==39169{goto a
}
if d==28789{goto a
}
e=c
h=a
b:if g!=0{a=g
c=e
f=h
goto d
}
return e
c:return 0
a: *(*int32)(unsafe.Add(b,uint32(a)))=0
k= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn38023(m,k)
b=m.M
Fn38023(m,a)
b=m.M
if a==c{goto f
}
i=c
g:if f==0{goto h
}
*(*int32)(unsafe.Add(b,uint32(f)))=g
e=i
h=f
goto b
e:if d==1{goto a
}
if d==25461{goto a
}
e=c
h=a
goto b
f:i=g
goto g
h:e=i
h=0
goto b
}
func Fn37454(m*base.Module,l0 int32){a:=m.M
var e,j,c,k,l,n,o int32
var p,f,g,d,b,q,h,i,r int64
if l0!=0{e= *_i32(a,uint32(l0)+40)
if e==0{p= *_i64(a,uint32(l0)+24)
b=p
}else{*_i32(a,uint32(e)+40)=0
j= *_i32(a,uint32(l0)+40)
*_i64(a,uint32(j)+32)=0
f= *_i64(a,uint32(l0)+24)
g= *_i64(a,uint32(l0)+32)
if uint64(g)<uint64(f){d=f
}else{d=g
}
*_i64(a,uint32(l0)+24)=d
b=d
}
q= *_i64(a,uint32(l0)+8)
if uint64(b)<uint64(q){h=b
c=base.I32_wrap_i64(b)<<4
for{k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k+c))
Fn38023(m,l)
a=m.M
i=h+1
r= *_i64(a,uint32(l0)+8)
if uint64(i)<uint64(r){h=i
c=c+16
continue
}
break
break
}
}else{}
n= *_i32(a,uint32(l0))
Fn38023(m,n)
a=m.M
o= *_i32(a,uint32(l0)+4)
Fn38023(m,o)
a=m.M
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn37464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f int64
var g,h,j,k,l,n,o,p,b,q,r,c,i int32
*_i32(a,uint32(l0)+32)=l1
d=4294967295
e= *_i64(a,uint32(l2))
if uint64(d)<=uint64(e){goto a
}
f=e
b:g=base.I32_wrap_i64(f)
*_i32(a,uint32(l0)+36)=g
h=l0+20
j=int32(*_u8(a,uint32(l0)+4))
if j==1{goto c
}
o=Fn15008(m,h,2)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
b=o
e:q= *_i32(a,uint32(l0)+36)
*_i64(a,uint32(l2))=base.I64_extend_i32_u(g-q)
switch b+5{case 0:goto f
default:case 5,6:i=b
goto g
}
h:c= *_i32(a,uint32(l0))
if c!=0{goto i
}
j:i=2
g:return i
a:f=d
goto b
c:k=int32(*_u8(a,uint32(l0)+16))
l=Fn14998(m,h,k<<2&4)
a=m.M
n=m.ExcPending
if n==0{b=l
goto e
}
d:return 0
f:r= *_i32(a,uint32(l0)+24)
if r!=0{goto h
}
return 3
i: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=13
goto j
}
func Fn37502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,d,r,e,g,s,t,b,h,i,u,v,j int32
var w,k,f,x int32
var l,c,y int64
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q=int32(*_u8(a,uint32(l0)+40))
if q!=0{goto e
}
if l1==0{goto f
}
r= *_i32(a,uint32(l0)+36)
if r==3{goto g
}
h:l= -1
*_i64(a,uint32(l1)+16)=l
*_i32(a,uint32(l1)+8)=0
c=0
*_i64(a,uint32(l1))=c
*_i64(a,uint32(l1)+48)=c
*_i64(a,uint32(l1)+40)=l
*_i64(a,uint32(l1)+24)=c
*_i64(a,uint32(l1)+32)=c
g= *_i32(a,uint32(l0))
if g==0{goto a
}
s=Fn37502(m,g,l1)
a=m.M
t=m.ExcPending
if t!=0{goto i
}
if 0<=s{goto a
}
b=l0+12
h= *_i32(a,uint32(l0))
if h==0{goto j
}
i=Fn37471(m,h)
a=m.M
if b==0{goto b
}
u= *_i32(a,uint32(i))
*_i32(a,uint32(b))=u
v= *_i32(a,uint32(i)+4)
j=v
k: *_i32(a,uint32(b)+4)=j
b:f= -1
c:x=m.G0
m.G0=x+32
return f
d:base.Wasm_trap_unreachable()
for{}
e:k= -1
l:f=k
goto c
f:d=l0+12
if d!=0{goto m
}
n:f= -1
goto c
m: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=18
goto n
g:e=l0+12
if e!=0{goto o
}
p:goto h
o: *_i32(a,uint32(e)+4)=44
*_i32(a,uint32(e))=5
goto p
a:y=Fn37455(m,l0,l1,64,3)
a=m.M
w=m.ExcPending
if w==0{k=base.I32_wrap_i64(y>>63)
goto l
}
i:return 0
j:if b==0{goto b
}
*_i32(a,uint32(b))=18
j=0
goto k
}
func Fn37600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,i,d,j,k,l,n,o,e,f,h,p,b int32
g=11
c= *_i32(a,uint32(l1)+8)
if c==0{b=g
goto a
}
i= *_i32(a,uint32(l0))
if i!=0{b=g
goto a
}
d= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(l0)+20)
if d!=j{goto b
}
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(c)+16)
if k!=l{goto b
}
n= *_i32(a,uint32(l0)+28)
o= *_i32(a,uint32(c)+20)
if n==o{b=0
goto a
}
b:e=8
if 4<uint32(d){b=e
goto a
}
f= *_i32(a,uint32(c)+16)
if 4<uint32(f){b=e
goto a
}
if 4<uint32(d+f){b=e
goto a
}
h= *_i32(a,uint32(c)+20)
if 4<uint32(h){b=e
goto a
}
p=257
*_u16(a,uint32(l0)+104)=uint16(p)
*_i32(a,uint32(l0)+28)=h
*_i32(a,uint32(l0)+24)=f
*_i32(a,uint32(l0)+20)=d
b=0
a:return b
}
func Fn37604(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,e,f,g,h,i,j,k,a,l,o,p,q,c,n int32
if l0==0{return 11
}
d=4096
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if uint32(e)<=uint32(d){f=d
}else{f=e
}
g=f-1
h=int32(uint32(g)>>2)|g
i=int32(uint32(h)>>3)|h
j=int32(uint32(i)>>4)|i
k=int32(uint32(j)>>8)|j
a=int32(uint32(k)>>16)|k
if a== -1{n=40
}else{l=a+1
if uint32(a)<=8190{o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[354]))))
c=o
}else{if uint32(a)<=33554430{p=int32(*(*uint8)(unsafe.Add(b,uint32(int32(uint32(l)>>12))+uint32(_consts[355]))))
c=p+24
}else{q=int32(*(*uint8)(unsafe.Add(b,uint32(int32(uint32(l)>>24))+uint32(_consts[355]))))
c=q+48
}
}
n=c-24
}
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(n)
return 0
}
func Fn37801(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,h,d,i,j,e,k,l int32
f=m.G0
b=f-16
m.G0=b
c= -100
d:g= *_i32(a,uint32(l0))
if g!=l1{goto a
}
*_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l0))
if h!=l1{goto a
}
*_i32(a,uint32(b)+12)=0
d=c+2
if d!=0{c=d
goto d
}
i= *_i32(a,uint32(l0))
if l1==i{goto c
}
a:m.G0=b+16
return
c:j=m.G0
e=j-16
m.G0=e
if 0|l0&3!=0{goto b
}
k= *_i32(a,uint32(l0))
if l1!=k{goto b
}
base.Wasm_trap_unreachable()
for{}
e:goto a
f:l= *_i32(a,uint32(l0))
if l==l1{goto c
}
goto e
b:m.G0=e+16
goto f
goto b
}
func Fn37810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n int32
var o,p,c int64
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0)+24)
f=Fn14218(m,e+131072,26797160)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
i=Fn14218(m,h+131086,26797160)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
o= *_i64(a,uint32(l0)+8)
p= *_i64(a,uint32(l0))
k= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b+24))=k+1900
c=32
*_i64(a,uint32(b+16))=base.I64_rotl(p,c)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=f
*_i64(a,uint32(b)+8)=base.I64_rotl(o,c)
l=Fn37958(m,l1,26,9772524,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 26<=l{goto b
}
m.G0=b+32
return l1
a:return 0
b:base.Wasm_trap_unreachable()
for{}
}
func Fn37865(m*base.Module,l0 float64,l1 float64,l2 int32)float64{var a,c,b float64
a=base.F64_mul(l0,l0)
c=base.F64_add(base.F64_mul(base.F64_mul(a,base.F64_mul(a,a)),base.F64_add(base.F64_mul(a,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))
b=base.F64_mul(l0,a)
if l2==0{return base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(a,c),float64(-0.16666666666666632))),l0)
}
return base.F64_sub(l0,base.F64_add(base.F64_sub(base.F64_mul(a,base.F64_sub(base.F64_mul(l1,float64(0.5)),base.F64_mul(b,c))),l1),base.F64_mul(b,float64(0.16666666666666632))))
}
func Fn37928(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,j,k,d,l,n,o,b,p,q,e,f,r int32
_=n
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=c-1|c
j= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+24)
if j!=k{goto b
}
c: *_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=0
b= *_i32(a,uint32(l0))
if b&4!=0{goto d
}
p= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(l0)+44)
e=p+q
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=e
f=b<<27>>31
e:r=m.G0
m.G0=r+32
return f
a:base.Wasm_trap_unreachable()
for{}
b:d=0
l= *_i32(a,uint32(l0)+32)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,d)
a=m.M
o=m.ExcPending
if o==0{goto c
}
return 0
d: *_i32(a,uint32(l0))=b|32
f= -1
goto e
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
