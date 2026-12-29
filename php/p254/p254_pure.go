//go:build !arm64 && !amd64

package p254
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p253"
"math"
"unsafe"
)
func Fn201(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,c,n,d,o,e,f,p,g,h,i,j,q,r,s int32
var t,u,v,w,x,k,y int32
_=t
l=m.G0
b=l-16
m.G0=b
c=1
n= *_i32(a,uint32(l0)+28)
if n!=c{goto c
}
f=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==7{goto d
}
g=6
h=f
i=9
j=1
e:Fn11503(m,i,j,0,g,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
d:r= *_i32(a,uint32(f))
s= *(*int32)(unsafe.Add(a,_consts[0]))
t=Fn11547(m,l1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=v-8
w=Fn202(m,b+12,r)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
k=0
Fn13876(m,k,8522032,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
c:d=1
Fn11502(m,d,d)
a=m.M
o=m.ExcPending
if o==0{e=0
g=e
h=0
i=c
j=e
goto e
}
a:return
}
func Fn203(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,c,n,d,o,e,f,p,g,h,i,j,q,r,s int32
var t,u,v,w,x,k,y int32
_=t
l=m.G0
b=l-16
m.G0=b
c=1
n= *_i32(a,uint32(l0)+28)
if n!=c{goto c
}
f=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==7{goto d
}
g=6
h=f
i=9
j=1
e:Fn11503(m,i,j,0,g,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
d:r= *_i32(a,uint32(f))
s= *(*int32)(unsafe.Add(a,_consts[1]))
t=Fn11547(m,l1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=v-8
w=Fn202(m,b+12,r)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
k=0
Fn13876(m,k,8522120,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
c:d=1
Fn11502(m,d,d)
a=m.M
o=m.ExcPending
if o==0{e=0
g=e
h=0
i=c
j=e
goto e
}
a:return
}
func Fn206(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,c,p,d,q,e,f,r,g,h,i,j,s,k,t int32
var l,u,v,n,w,x int32
o=m.G0
b=o-16
m.G0=b
c=1
p= *_i32(a,uint32(l0)+28)
if p!=c{goto c
}
f=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==7{goto d
}
g=f
h=9
i=6
j=1
e:Fn11503(m,h,j,0,i,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
d:k=l0+16
t= *_i32(a,uint32(k))
*_i32(a,uint32(b)+12)=t-8
l= *_i32(a,uint32(f))
u=Fn202(m,b+12,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto f
}
Fn207(m,k,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
c:d=1
Fn11502(m,d,d)
a=m.M
q=m.ExcPending
if q==0{e=0
g=e
h=c
i=0
j=e
goto e
}
a:return
f:n=0
Fn13876(m,n,8522032,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn209(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,c,p,d,q,e,f,r,g,h,i,j,s,k,t int32
var l,u,v,n,w,x int32
o=m.G0
b=o-16
m.G0=b
c=1
p= *_i32(a,uint32(l0)+28)
if p!=c{goto c
}
f=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==7{goto d
}
g=f
h=9
i=6
j=1
e:Fn11503(m,h,j,0,i,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
d:k=l0+16
t= *_i32(a,uint32(k))
*_i32(a,uint32(b)+12)=t-8
l= *_i32(a,uint32(f))
u=Fn202(m,b+12,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto f
}
Fn207(m,k,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
c:d=1
Fn11502(m,d,d)
a=m.M
q=m.ExcPending
if q==0{e=0
g=e
h=c
i=0
j=e
goto e
}
a:return
f:n=0
Fn13876(m,n,8522120,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn220(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,p,g,q,b,r,s,h,i,t,j,k,l,n,u int32
var c,o,v,w,x,d,y int32
e=0
f=1
p= *_i32(a,uint32(l0)+28)
if p!=f{goto d
}
b=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==6{goto e
}
h=1
i=Fn11520(m,b,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i!=0{c=i
goto b
}
j=9
k=b
l=h
n=4
f:Fn11503(m,j,l,0,n,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:return
b:o=l0+16
v= *_i32(a,uint32(c)+16)
w=Fn219(m,o,c+20,v,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto c
}
d= *_i32(a,uint32(o))
y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
q=m.ExcPending
if q==0{j=f
k=e
l=e
n=0
goto f
}
a:return
e:s= *_i32(a,uint32(b))
c=s
goto b
}
func Fn224(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,d,j,k,l,n,o,p,c,q int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
g=int32(*_u8(a,uint32(l0)+24))
h= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=h
i= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if g==8{goto b
}
d=0
c:j=Fn11539(m,f,d,9241041,b)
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
Fn225(m,l,n,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(p))
q= *_i32(a,uint32(c))
*_i32(a,uint32(c))=q+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto e
}
func Fn226(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,d,j,k,l,n,o,p,c,q int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
g=int32(*_u8(a,uint32(l0)+24))
h= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=h
i= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if g==8{goto b
}
d=0
c:j=Fn11539(m,f,d,9241041,b)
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
Fn225(m,l,n,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(p))
q= *_i32(a,uint32(c))
*_i32(a,uint32(c))=q+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto e
}
func Fn229(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,d,j,k,l,n,o,p,c,q int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
g=int32(*_u8(a,uint32(l0)+24))
h= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=h
i= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if g==8{goto b
}
d=0
c:j=Fn11539(m,f,d,9241041,b)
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
Fn230(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(p))
q= *_i32(a,uint32(c))
*_i32(a,uint32(c))=q+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto e
}
func Fn334(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,o,e,f,g,h,i,b int32
var j,k,l,n int64
c=1
d=int32(*_u8(a,uint32(l1)+12))
o=int32(*_u8(a,uint32(l0)+12))
if o==c{goto b
}
if d&1!=0{b=c
goto a
}
l= *_i64(a,uint32(l0))
n= *_i64(a,uint32(l1))
if uint64(l)<uint64(n){goto c
}
if uint64(n)<uint64(l){b=c
goto a
}
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l1)+8)
if uint32(h)<uint32(i){b= -1
goto a
}
b=base.B2i32(uint32(i)<uint32(h))
a:return b
b:e= -1
if d&1==0{b=e
goto a
}
j= *_i64(a,uint32(l1))
k= *_i64(a,uint32(l0))
if uint64(j)<uint64(k){b=e
goto a
}
if uint64(k)<uint64(j){b=1
goto a
}
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l0)+8)
if uint32(f)<uint32(g){b= -1
goto a
}
return base.B2i32(uint32(g)<uint32(f))
c:return-1
}
func Fn460(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,k,a,d,h,e,i,f,j,b int32
g=0
k=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if 9<uint32((k-48)&255){b=g
goto a
}
a=l0+1
b:d=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if d==0{goto c
}
if uint32((d-48)&255)<10{a=a+1
goto b
}
if 25<uint32((d&223-65)&255){b=g
goto a
}
c: *(*int32)(unsafe.Add(c,uint32(l1)))=a
h=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if h==0{b=1
goto a
}
e=a+1
i=h
d:f=base.B2i32(uint32((i&223-65)&255)<26)
if f==0{b=f
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
if j!=0{e=e+1
i=j
goto d
}
b=f
a:return b
}
func Fn556(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,e,l,n,c,o,f,p,q,g,r int32
var d int64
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
if j== -1{goto b
}
e= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(e)+16)
if l==0{goto c
}
c=Fn593(m,e+20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto d
}
if c==0{goto e
}
q= *_i32(a,uint32(c)+12)
g=q
f:Fn595(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=base.I64_extend_i32_s(g)
g:if d== -1{goto h
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
b:m.G0=b+16
return
a:return
c:Fn11516(m,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:f=0
Fn10898(m,f,2,8776033,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d= -1
goto g
e:g=0
goto f
h: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,k,l,d,n,o,p,q,r,c,s,t,e,u,b int32
var f,v,g,w,h,x int32
i=int32(*_u8(a,uint32(l0)+8))
if i==8{goto d
}
d=0
e:if d!=0{goto f
}
q=1
*_u8(a,uint32(l1))=uint8(q)
r=int32(*_u8(a,uint32(l0)+8))
if r==6{goto g
}
e=Fn13649(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e!=0{b=e
goto b
}
return 0
d:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+16)
l= *(*int32)(unsafe.Add(a,_consts[4]))
d=base.B2i32(k==l)
goto e
f:n=0
*_u8(a,uint32(l1))=uint8(n)
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o-8))
return p
b:f=Fn566(m,b,l2,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto c
}
w= *_i32(a,uint32(b))
h=w-1
*_i32(a,uint32(b))=h
if h!=0{goto c
}
if g&128!=0{goto h
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:return f
g:c= *_i32(a,uint32(l0))
s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{b=c
goto b
}
t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=t+1
b=c
goto b
a:return 0
h:Fn38023(m,b)
a=m.M
return f
}
func Fn812(m*base.Module)int32{a:=m.M
var f,g,h,i,j,k,l,n,b,o,p,q,c,r,s,d int32
var t,e int32
f= *(*int32)(unsafe.Add(a,_consts[5]))
if f!=0{goto a
}
g=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
if g!=1{e=0
goto c
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if h!=7{goto d
}
e:n= *(*int32)(unsafe.Add(a,_consts[8]))
b=Fn13251(m,n,9281942,20)
a=m.M
if b==0{goto a
}
o=int32(*_u8(a,uint32(b)+8))
if o!=6{goto f
}
g:q= *_i32(a,uint32(b))
c=q+20
r=Fn38006(m,c,8692068)
a=m.M
if r!=0{goto h
}
s=Fn38006(m,c,8894581)
a=m.M
if s==0{goto a
}
d=15
i: *(*int32)(unsafe.Add(a,_consts[5]))=d
a:t= *(*int32)(unsafe.Add(a,_consts[5]))
e=t
c:return e
d:i= *(*int32)(unsafe.Add(a,_consts[9]))
j= *_i32(a,uint32(i)+292)
k=Fn11840(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{goto a
}
goto e
b:return 0
f:Fn13646(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto g
h:d=31
goto i
}
func Fn858(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,e,b,j,o,k,c,d,p,f,g,q,r,h,s,t int32
var u,l,n,v int32
i= *_i32(a,uint32(l0)+4)
e=l1
b=l2
j=0
d:o= *_i32(a,uint32(i))
k=2147483647
if uint32(k)<=uint32(b){goto e
}
c=b
f:d=Fn15028(m,o,e,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
g= *_i32(a,uint32(i))
if g==f{h=f
goto b
}
q= *_i32(a,uint32(g)+16)
if q!=7247{h=f
goto b
}
r= *_i32(a,uint32(g)+76)
h=r
b:if h!=0{goto g
}
h:if d<0{goto i
}
l=d+j
n=b-c
if n!=0{goto j
}
c:return l
e:c=k
goto f
a:return 0
g:s=int32(*_u16(a,uint32(l0)+80))
t=s|8
*_u16(a,uint32(l0)+80)=uint16(t)
goto h
i:Fn857(m,l0,c,9090479)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return d
j:v=int32(*_u8(a,uint32(l0)+80))
if v&8==0{e=e+d
b=n
j=l
goto d
}
goto c
goto c
}
func Fn968(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
c=0
d=m.G0
b=d-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(c)
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
f=Fn11538(m,e,9136266,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto d
}
b:m.G0=b+16
return
a:return
d:h=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
j=int32(*_u8(a,uint32(b)+15))
if j!=0{goto c
}
Fn11565(m,l1,50)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(b)+15))
if l!=0{goto c
}
Fn11565(m,l1,60)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c:Fn11565(m,l1,70)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11565(m,l1,80)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11565(m,l1,85)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11565(m,l1,90)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11565(m,l1,100)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11565(m,l1,110)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11565(m,l1,120)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn983(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,b,q,d,c,r,j,e,f,g,k,l,n,h,o,i int32
var s,t,u,v,w,x int32
p=m.G0
b=p-16
m.G0=b
q= *(*int32)(unsafe.Add(a,_consts[9]))
d= *_i32(a,uint32(q)+92)
if l1==d{goto a
}
c= *_i32(a,uint32(l1)+16)
r= *_i32(a,uint32(d)+16)
if c==r{goto e
}
f:if c!=5{goto b
}
s= *_i32(a,uint32(l1)+20)
t=int32(*_u8(a,uint32(l1+24)))
if s^1818321779|(t^101)!=0{goto b
}
a:u= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=v
Fn13876(m,0,9199481,b)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
g:m.G0=b+16
return
b:Fn13569(m,l0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
goto g
e:j=20
e=0
if c==e{i=e
goto d
}
f=l1+j
g=d+j
k=c
h:l=int32(*_u8(a,uint32(f)))
n=int32(*_u8(a,uint32(g)))
if l==n{goto i
}
i=l-n
d:if i==0{goto a
}
goto f
i:h=1
o=k-h
if o!=0{f=f+h
g=g+h
k=o
goto h
}
i=e
goto d
c:return
}
func Fn1103(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,e,f,g,h int32
var d,i,j,k int64
c=m.G0
b=c+ -64
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=c+ -8
*_i32(a,uint32(b)+20)=c+ -24
*_i32(a,uint32(b)+16)=c+ -16
f=Fn11538(m,e,8794555,c+-48)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f== -1{goto a
}
d= *_i64(a,uint32(b)+56)
if uint64(d-2147483648)<=18446744069414584319{goto c
}
i= *_i64(a,uint32(b)+48)
j= *_i64(a,uint32(b)+40)
k=Fn1114(m,d,i,j)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
a:m.G0=b- -64
return
b:return
c: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto a
goto a
}
func Fn1116(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32){c:=m.M
var a,p,d,e,f,g,h,q,i,j,k int32
var l,n,o,b int64
a=0
if 18446743289341181267<=uint64(l0-784368370350){l=l0<<2+128331
n=1461
o=base.I64_div_u_s(l,n)
b=l-o*n
p=base.B2i32(1223<uint64(b))
d=p+base.I32_wrap_i64(o)
if uint32(d)<4801{e= -4801
}else{e= -4800
}
f=base.I32_wrap_i64(int64(uint64(b)>>2))*5+2
g=base.I32_div_u_s(f&65535,int32(153))
if 1223<uint64(b){h= -9
}else{h=3
}
q=base.I32_div_u_s((f-g*153)&255,int32(5))
i=q+1
j=e+d
k=g+h
}else{i=a
j=a
k=a
}
*(*int32)(unsafe.Add(c,uint32(l1)))=j
*(*int32)(unsafe.Add(c,uint32(l2)))=k
*(*int32)(unsafe.Add(c,uint32(l3)))=i
return
}
func Fn1284(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,d,o,b,e,p,f,g,c,q,r,s,h int32
var i int32
var t int64
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
d= *(*int32)(unsafe.Add(a,_consts[10]))
if d!=0{goto d
}
e:return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:o= *(*int32)(unsafe.Add(a,_consts[11]))
b=o
e=d<<5
f:p=int32(*_u8(a,uint32(b+8)))
if p==0{goto b
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f-8))
if g==0{goto b
}
t=int64(*_u32(a,uint32(f)+8))
c= *_i32(a,uint32(g)+4)
q=int32(*_u8(a,uint32(c)+4))
if q&64==0{goto g
}
h:Fn11562(m,l1,t,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:h=32
i=e-h
if i!=0{b=b+h
e=i
goto f
}
goto e
g:r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=r+1
goto h
}
func Fn1438(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,i,d,j,e,k,l,b,c,n,h,o,p,q int32
f=0
if l0==f{d=f
goto b
}
g= *_i32(a,uint32(l0))
if g==0{d=f
goto b
}
i= *_i32(a,uint32(g))
d=i
b:if d==0{goto c
}
e=Fn15439(m,d,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{goto d
}
b=Fn37997(m,e)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1))=c
o=0
*_u8(a,uint32(b+h))=uint8(o)
*_i32(a,uint32(l1)+8)=262
p= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[p].(func(*base.Module,int32))(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
c:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j==0{return-1
}
a:return 0
d: *_i32(a,uint32(l1)+8)=6
l= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=l
return 0
e:base.MemoryCopy(m,h,e,b)
goto f
}
func Fn1568(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,d,e,l,n,o,p int32
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+28)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+24
h=Fn11538(m,g,9223057,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto c
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-16))
if c==0{goto c
}
k= *_i32(a,uint32(b)+28)
if k!=0{goto a
}
d= *_i32(a,uint32(c))
if d==0{goto a
}
e= *_i32(a,uint32(d)+4)
if e==0{goto a
}
l=int32(*_u8(a,uint32(e)+24))
if l!=2{goto a
}
*_i32(a,uint32(b)+24)=0
a:n= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(b)+24)
Fn1674(m,c,n,o,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c:m.G0=b+32
return
b:return
}
func Fn1605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,p,b,q,r,e,s,j,k,f,g,l,t,c,h int32
var u,n,o int32
d=0
if l0==d{b=d
goto a
}
i= *_i32(a,uint32(l0))
if i==0{b=d
goto a
}
p= *_i32(a,uint32(i))
b=p
a:if b==0{goto d
}
r= *_i32(a,uint32(b)+4)
if r!=18{goto e
}
f= *_i32(a,uint32(l0-8))
if f==0{goto b
}
g=0
if f==g{c=g
goto c
}
l= *_i32(a,uint32(f))
if l==0{c=g
goto c
}
t= *_i32(a,uint32(l))
c=t
c:if c==0{goto b
}
h=c
f:u= *_i32(a,uint32(h)+4)
switch u-9{case 0,4:o=3
goto g
default:}
n= *_i32(a,uint32(h)+20)
if n!=0{h=n
goto f
}
b:o=2
g: *_i32(a,uint32(l1)+8)=o
return 0
d:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{return-1
}
return 0
e:e=b
h:s= *_i32(a,uint32(e)+4)
switch s-9{case 0,4:k=3
goto i
default:}
j= *_i32(a,uint32(e)+20)
if j!=0{e=j
goto h
}
k=2
i: *_i32(a,uint32(l1)+8)=k
return 0
}
func Fn1615(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,k,b,l,d,n,g,o,h,p,e,i,j,q,r int32
var s,t,u,v,w int32
_=u
c=0
if l0==c{b=c
goto b
}
f= *_i32(a,uint32(l0))
if f==0{b=c
goto b
}
k= *_i32(a,uint32(f))
b=k
b:if b==0{goto e
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto c
}
n= *_i32(a,uint32(d)+8)
g=n+1
if g==0{goto c
}
*_i32(a,uint32(d)+8)=g
c:o=int32(*_u8(a,uint32(l1)+8))
if o==1{goto f
}
h= *_i32(a,uint32(l1))
p= *_i32(a,uint32(h)+16)
e=h+20
i=p
g:j= *_i32(a,uint32(b)+4)
if 11<uint32(j){goto d
}
if int32(1)<<(uint(j)%32)&2054==0{goto d
}
Fn1784(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+32)
s=Fn15386(m,r,e,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn15399(m,b,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
e:Fn1428(m,11,1)
a=m.M
l=m.ExcPending
if l==0{return-1
}
a:return 0
f:e=9844351
i=0
goto g
d:Fn15427(m,b,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
}
func Fn1689(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var h,p,d,j,k,q,b,r,l,s,t,u,f,v,w,e int32
var n,g,c,x,y,z int32
var o,i int64
h=0
p=m.G0
d=p-16
m.G0=d
j= *_i32(a,uint32(l0))
if j==h{b=h
goto b
}
k= *_i32(a,uint32(j))
if k==0{b=h
goto b
}
q= *_i32(a,uint32(k))
b=q
b:if l1<0{goto c
}
if b==0{goto c
}
Fn1681(m,d,l0,b,l1)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
l= *_i32(a,uint32(d))
if l==0{goto e
}
e=l
f:o= *_i64(a,uint32(d)+8)
if o<=0{c=e
goto a
}
if e==0{c=e
goto a
}
n=e
i=o
g:g= *_i32(a,uint32(n)+24)
if uint64(i)<2{c=g
goto a
}
if g!=0{n=g
i=i-1
goto g
}
c=g
a:if c!=0{goto h
}
c: *_i32(a,uint32(l2)+8)=1
i:m.G0=d+16
return
h:x= *_i32(a,uint32(l0))
Fn1735(m,c,l2,x)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
Fn1682(m,l0,c,l1,l2)
a=m.M
z=m.ExcPending
if z==0{goto i
}
d:return
e:s= *_i32(a,uint32(b)+4)
if s==5{goto j
}
k:w= *_i32(a,uint32(b)+12)
e=w
goto f
j:t= *_i32(a,uint32(b)+32)
u= *_i32(a,uint32(b)+8)
f=Fn15112(m,t,u)
a=m.M
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
if f==0{goto l
}
v= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b)+40)=v
m:goto k
l: *_i32(a,uint32(b)+40)=0
goto m
}
func Fn1757(m*base.Module,l0 int32)int32{a:=m.M
var ai,aj,e,ak,al,h,am,an,ao,z,ap,d,q,aq,A,r int32
var B,i,j,C,ar,as,D,s,E,t,k,at,F,u,au,G int32
var l,v,av,H,aw,ax,I,n,J,ay,f,g,K,az,w,L int32
var N,aA,O,aB,P,Q,R,o,S,p,T,U,V,W,X,Y int32
var b,c,Z,aa,ab,ac,ad,ae,af,ag int32
var x,ah,aC,aD,y,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int64
_,_=ap,aC
ai= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(l0)+16)
e=Fn11462(m,(ai-int32(uint32(aj^-1)>>30)&1)<<4+72)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
x=0
*_i64(a,uint32(e)+16)=x
*_i64(a,uint32(e)+8)=x
*_i64(a,uint32(e))=x
al= *(*int32)(unsafe.Add(a,_consts[14]))
h=l0
g:am=int32(*_u8(a,uint32(h)))
if am==1{goto h
}
i:z= *_i32(a,uint32(h)+8)
if z!=0{h=z
goto g
}
j:ap=27972496
d= *_i32(a,uint32(h)+4)
ah= *_i64(a,uint32(d)+8)
if ah==0{goto k
}
y=ah
l:q= *(*int32)(unsafe.Add(a,_consts[15]))
aq= *(*int32)(unsafe.Add(a,_consts[16]))
A= *_i32(a,uint32(q+(aq|base.I32_wrap_i64(y))<<2))
if A== -1{goto m
}
r=A+q
B= *_i32(a,uint32(r)+24)
if B==d{t=r
goto d
}
i=r
j=B
n:aE= *_i64(a,uint32(i)+16)
if aE!=y{goto a
}
if j==0{goto a
}
C= *_i32(a,uint32(j)+16)
ar= *_i32(a,uint32(d)+16)
if C!=ar{goto a
}
as=Fn37983(m,j+20,d+20,C)
a=m.M
if as==0{t=i
goto d
}
a:D= *_i32(a,uint32(i)+12)
if D== -1{goto o
}
s=D+q
E= *_i32(a,uint32(s)+24)
if E!=d{i=s
j=E
goto n
}
t=s
d:k=t
e:if k!=0{goto p
}
F=0
q: *_i32(a,uint32(e)+16)=F
u=e+24
Fn13598(m,u,l0)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
G=0
*_i32(a,uint32(u)+24)=G
l= *_i32(a,uint32(l0)+24)
if l==G{goto b
}
v=e+56
av=int32(*_u8(a,uint32(l0)+19))
if av&2==0{goto f
}
H= *_i32(a,uint32(l0)+216)
if H==0{goto f
}
aw= *(*int32)(unsafe.Add(a,_consts[17]))
ax= *_i32(a,uint32(aw+H))
I=ax
r:n= *_i32(a,uint32(I))
J=n+l<<4
ay=int32(*_u8(a,uint32(l0)))
if ay!=1{goto s
}
R=l&3
if R!=0{goto t
}
X=v
Y=n
u:if uint32((l-1)&268435455)<3{goto b
}
b=X
c=Y
v:aH= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aH
aI= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aI
Z=24
aJ= *_i64(a,uint32(c+Z))
*_i64(a,uint32(b+Z))=aJ
aa=16
aK= *_i64(a,uint32(c+aa))
*_i64(a,uint32(b+aa))=aK
ab=40
aL= *_i64(a,uint32(c+ab))
*_i64(a,uint32(b+ab))=aL
ac=32
aM= *_i64(a,uint32(c+ac))
*_i64(a,uint32(b+ac))=aM
ad=48
aN= *_i64(a,uint32(c+ad))
*_i64(a,uint32(b+ad))=aN
ae=56
aO= *_i64(a,uint32(c+ae))
*_i64(a,uint32(b+ae))=aO
af= -64
ag=c-af
if ag!=J{b=b-af
c=ag
goto v
}
b:return u
c:return 0
h:an= *_i32(a,uint32(h)+364)
ao= *_i32(a,uint32(an)+84)
if ao==al{goto j
}
goto i
k:aC=Fn13772(m,d)
a=m.M
aD= *_i64(a,uint32(d)+8)
y=aD
goto l
m:k=0
goto e
o:k=0
goto e
p:at= *_i32(a,uint32(k))
F=at
goto q
f:I=l0+32
goto r
s:f=v
g=n
w:K=4
az= *_i32(a,uint32(g+K))
w= *_i32(a,uint32(g))
L=8
N= *_i32(a,uint32(g+L))
*_i32(a,uint32(f+L))=N
*_i32(a,uint32(f+K))=az
*_i32(a,uint32(f))=w
if N&65280!=0{goto x
}
y:O=12
aB= *_i32(a,uint32(g+O))
*_i32(a,uint32(f+O))=aB
P=16
Q=g+P
if Q!=J{f=f+P
g=Q
goto w
}
goto b
x:aA= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aA+1
goto y
t:o=v
S=R
p=n
z:aF= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=aF
aG= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aG
T=16
U=o+T
V=p+T
W=S-1
if W!=0{o=U
S=W
p=V
goto z
}
X=U
Y=V
goto u
}
func Fn1820(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,c,o,d,p,h,i,q,r,s,e,t,j,f,g int32
var u,k,v,w,l,x int32
_=v
n=m.G0
b=n-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+27))
if o&8!=0{goto c
}
h=l0+48
if c!=0{goto d
}
i=0
e:q=Fn1821(m,i,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s= *_i32(a,uint32(l0)+16)
e=s-80
Fn1813(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=0{goto f
}
g:Fn1822(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+16
return
c:d=0
Fn11503(m,10,c,d,d,d)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
d:i=h
goto e
f:j=c
f=h
h:g= *_i32(a,uint32(f))
*_i32(a,uint32(b))=g
u= *_i32(a,uint32(g)+4)
if u&64!=0{goto i
}
k=262
j: *_i32(a,uint32(b)+8)=k
v=Fn13284(m,e,g,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=j-1
if l!=0{j=l
f=f+16
goto h
}
goto g
i:k=6
goto j
}
func Fn1914(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,c int32
var l,n,o,p,d int64
e=m.G0
b=e-48
m.G0=b
l= *_i64(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0))
g= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[18]))=2
*(*int32)(unsafe.Add(a,_consts[19]))=b
*(*int32)(unsafe.Add(a,_consts[20]))=b+16
*_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=n
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=l
h=Fn12021(m,27975176,27975224)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
c=0
c:m.G0=b+48
return c
a:return 0
b:j=int32(*_u8(a,uint32(b)+8))
if j==4{goto d
}
p=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=p
e:c=base.I32_wrap_i64(d)
goto c
d:o= *_i64(a,uint32(b))
d=o
goto e
}
func Fn2051(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,e,n,f,g,h,o,c,i,p,q,j,r int32
var k,s,d,t,u int64
l=m.G0
b=l-16
m.G0=b
e=l0-8
Fn1922(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f= *_i32(a,uint32(e))
*_i64(a,uint32(b)+8)=0
g=int32(*_u8(a,uint32(l1)+8))
if g==10{goto c
}
c=l1
i=g
d:if i&255==4{goto e
}
p=Fn11526(m,c,b+8,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
s= *_i64(a,uint32(b)+8)
d=s
f:if d<0{goto g
}
t= *_i64(a,uint32(f)+32)
j=base.B2i32(d<t)
h:if j==0{goto b
}
u= *_i64(a,uint32(b)+8)
Fn1928(m,f,u,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
a:return
c:h= *_i32(a,uint32(l1))
o=int32(*_u8(a,uint32(h)+16))
c=h+8
i=o
goto d
e:k= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=k
d=k
goto f
g:j=0
goto h
}
func Fn2152(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,r,d,e,f,c,s,t,u,g int32
var h,i,j int32
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=0
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
n=Fn11538(m,l,8391991,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:p= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q-8))
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d)+8)
if e!=0{goto d
}
i=0
e:if i!=0{goto f
}
j=2
g: *_i32(a,uint32(l1)+8)=j
goto c
d:f= *_i32(a,uint32(d))
c=f
h:s=int32(*_u8(a,uint32(c+8)))
if s!=0{goto i
}
j:g=c+32
if uint32(g)<uint32(f+e<<5){c=g
goto h
}
h=0
k:i=h
goto e
i:t=Fn13691(m,p,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{h=c
goto k
}
goto j
f:j=3
goto g
}
func Fn2239(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,l,b,i,n,o,c,p,q,r,s,j,t,u,v,e int32
var w,x,f,k,y,g,z,A,h int32
_=z
d=0
l=m.G0
b=l-160
m.G0=b
i=l1+20
n=Fn11236(m,i,b+156,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{h=d
goto b
}
c=Fn11241(m,i,9137603,8,0,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{h=d
goto b
}
q=Fn11219(m,c,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto f
}
g:j=Fn2289(m,l0,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if j!=0{g=j
goto c
}
if l0==0{goto h
}
u=int32(*_u8(a,uint32(l0)+44))
if u&1==0{goto i
}
v= *_i32(a,uint32(l0)+36)
e=v
d:if l0==0{goto j
}
w=int32(*_u8(a,uint32(l0)+44))
if w&1==0{goto k
}
x= *_i32(a,uint32(l0)+16)
f=x
e: *_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=e
k=0
Fn10898(m,k,2,8609405,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=k
c:z=Fn11207(m,c,3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=g
b:m.G0=b+160
return h
a:return 0
f:s=int32(*_u8(a,uint32(b)+33))
if s&64!=0{g=8401602
goto c
}
goto g
h:e=28
goto d
i:e=0
goto d
j:f=8761856
goto e
k:f=0
goto e
}
func Fn2278(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,e,d,f,o,p,q,r,c,s,t,g,h int32
var i,j int32
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+8)
if uint32(l1)<uint32(l){goto c
}
e=l1+20
*_i32(a,uint32(l0)+8)=e
d=e<<4
f= *_i32(a,uint32(l0)+12)
if f==0{goto d
}
q=Fn11463(m,f,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
e: *_i32(a,uint32(l0)+12)=c
if c!=0{g=c
goto b
}
*_i32(a,uint32(b))=d
s= *(*int32)(unsafe.Add(a,_consts[21]))
Fn2270(m,l0,s,8581527,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j= -1
f:m.G0=b+16
return j
b:h=g+l1<<4
i=0
*_i32(a,uint32(h)+12)=i
*_i64(a,uint32(h)+4)=0
j=i
goto f
c:n= *_i32(a,uint32(l0)+12)
g=n
goto b
d:o=Fn11462(m,d)
a=m.M
p=m.ExcPending
if p==0{c=o
goto e
}
a:return 0
}
func Fn2296(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var b,e,r,I,ae,J,f,af,K,s,c,ag,ah,ai,d,t int32
var aj,ak,u,v,L,al,N,O,P,w,x,am,y,Q,g,an int32
var h,z,ao,i,j,A,B,R,C,S,T,D,k,l,n,U int32
var V,W,o,p,X,Y,E,Z,aa,ab,F,G,ap,aq,ac int32
var ar,H,ad,as,at,q int64
_,_=ah,aq
b=m.G0
e=b+ -64
m.G0=e
if l2&2!=0{goto e
}
H=l1
f: *_i64(a,uint32(e)+56)=H
if 253402318799<H{goto a
}
if l2&1!=0{goto g
}
f=b+ -56
at= *_i64(a,uint32(b+-8))
af=Fn37813(m,at,f)
a=m.M
if af<0{goto h
}
*_i32(a,uint32(f)+40)=26783640
*_i64(a,uint32(f)+32)=0
K=f
i:s=K
j:if s==0{goto a
}
c=Fn37810(m,s,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto k
}
if c==0{goto a
}
ah=9843598
ai=m.G0
d=ai-32
m.G0=d
t=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if t!=0{goto l
}
m:ak=Fn37989(m,c,base.I32_extend8_s(t))
a=m.M
g=ak
b:m.G0=d+32
an=0
*_u8(a,uint32(g-c+c))=uint8(an)
ac=c
n:m.G0=e- -64
return ac
e:Fn2261(m,b+-56,l1)
a=m.M
ar= *_i64(a,uint32(e)+8)
H=ar
goto f
a:h=9511032
z=25
if(l0^h)&3!=0{goto o
}
ao=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if ao==0{k=l0
l=h
n=z
goto c
}
i=l0
j=h
A=z
p:B= *_i32(a,uint32(j))
R= -2139062144
if(16843008-B|B)&R!=R{U=i
V=j
W=A
goto q
}
*_i32(a,uint32(i))=B
C=4
S=i+C
T=j+C
D=A-C
if 3<uint32(D){i=S
j=T
A=D
goto p
}
k=S
l=T
n=D
c:if n==0{F=k
G=l
goto d
}
U=k
V=l
W=n
q:o=U
p=V
X=W
r:Y=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(Y)
if Y==0{F=o
G=p
goto d
}
E=1
Z=o+E
aa=p+E
ab=X-E
if ab!=0{o=Z
p=aa
X=ab
goto r
}
F=Z
G=aa
d:ap=0
*_u8(a,uint32(F))=uint8(ap)
aq=Fn37997(m,G)
a=m.M
ac=l0
goto n
g:r=b+ -56
ad= *_i64(a,uint32(b+-8))
if 18310926899920143615<=uint64(ad-67908586878892801){goto s
}
t: *(*int32)(unsafe.Add(a,_consts[21]))=61
J=0
u:s=J
goto j
s:I=0
Fn37816(m,b+-24,b+-20,I,b+-16)
a=m.M
as=int64(*_i32(a,uint32(r)+36))
ae=Fn37813(m,ad+as,r)
a=m.M
if I<=ae{J=r
goto u
}
goto t
h: *(*int32)(unsafe.Add(a,_consts[21]))=61
K=0
goto i
k:return 0
v:q=0
*_i64(a,uint32(d)+24)=q
*_i64(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=q
*_i64(a,uint32(d))=q
u=9843599
v=t
w:L=d+int32(uint32(v)>>3)&28
al= *_i32(a,uint32(L))
N=1
*_i32(a,uint32(L))=int32(int64(al)|int64(N<<(uint(v)%32)))
O=int32(*_u8(a,uint32(u)))
if O!=0{u=u+N
v=O
goto w
}
P=int32(*_u8(a,uint32(c)))
if P==0{g=c
goto b
}
w=c
x=P
x:am= *_i32(a,uint32(d+int32(uint32(x)>>3)&28))
if int32(uint32(am)>>(uint(x)%32))&1!=0{g=w
goto b
}
y=w+1
Q=int32(*_u8(a,uint32(y)))
if Q!=0{w=y
x=Q
goto x
}
g=y
goto b
l:aj=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if aj!=0{goto v
}
goto m
o:k=l0
l=h
n=z
goto c
}
func Fn2346(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{b:=m.M
var e,a,f,d,g,h,i int32
var c int64
_=h
e=m.G0
a=e-256
m.G0=a
base.MemoryFill(m,a+32,int32(0),int32(224))
Fn2343(m,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
d=1
*(*uint8)(unsafe.Add(b,uint32(a)+62))=uint8(d)
g=257
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(g)
*(*uint8)(unsafe.Add(b,uint32(a)+60))=uint8(d)
*(*uint8)(unsafe.Add(b,uint32(a)+34))=uint8(d)
c=72340172838076673
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
if l1&32!=0{goto b
}
c:h=Fn2344(m,l0,a)
b=m.M
i=m.ExcPending
if i==0{m.G0=a+256
return 0
}
a:return 0
b:base.MemoryFill(m,a+127,int32(1),int32(129))
goto c
}
func Fn2399(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,c,k,l,n,o,p,q int32
var r int64
_=l
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
f= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
g=Fn11538(m,e,8696296,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
i= *_i32(a,uint32(b)+28)
j= *_i32(a,uint32(i))
c= *_i32(a,uint32(j-8))
if c==0{goto c
}
o= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(b)+20)
r=Fn2426(m,c,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=r
b:m.G0=b+32
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[26]))
l=Fn11970(m,k,9048492,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn2410(m*base.Module,l0 int32){a:=m.M
var c,h,i,d,j,k,l,b,n,o,p,q,e,r,f,s int32
var g,t,u int32
_,_=k,r
if l0!=0{goto c
}
d:return
c:c= *_i32(a,uint32(l0)+uint32(_consts[27]))
if c!=0{goto e
}
f:Fn2411(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l0)+uint32(_consts[28]))
if d==0{goto b
}
j=int32(*_u8(a,uint32(l0)+uint32(_consts[29])))
if j!=1{goto b
}
k=Fn11207(m,d,3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:b= *_i32(a,uint32(l0))
if b!= -1{goto g
}
h:f= *_i32(a,uint32(l0)+uint32(_consts[30]))
if f!=0{goto i
}
j:g= *_i32(a,uint32(l0)+uint32(_consts[31]))
if g!=0{goto k
}
l:Fn11415(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:Fn16556(m,c)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return
g:n=int32(*_u8(a,uint32(l0)+uint32(_consts[32])))
if n==1{goto m
}
e=b
n:r=Fn14042(m,e)
a=m.M
goto h
m:o= *_i32(a,uint32(l0)+uint32(_consts[33]))
Fn2412(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0))
e=q
goto n
i:Fn11415(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=0
goto j
k:Fn11415(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[31]))=0
goto l
}
func Fn3011(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,c,d,o,e,p,q,r int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
j= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
k=Fn11538(m,i,9211129,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(n))
d= *_i32(a,uint32(c-20))
if d==0{goto d
}
e= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(e)+16)
q= *_i32(a,uint32(c-24))
r= *_i32(a,uint32(q)+8)
m.T0[r].(func(*base.Module,int32,int32,int32))(m,d,e+20,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11510(m,1,8450104,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn3015(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,c,o,p,q,r,d,s int32
var t,e,u int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
j= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
k=Fn11538(m,i,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(n))
o= *_i32(a,uint32(c-20))
if o==0{goto d
}
q= *_i32(a,uint32(c)+20)
r= *_i32(a,uint32(q)+12)
d=m.T0[r].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
t= *_i32(a,uint32(d-20))
if t!=0{goto b
}
e=0
Fn13876(m,e,8829905,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11510(m,1,8450104,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn3092(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,l,a,d,g,n,o,c,h,i,j,k,e int32
f=0
l=m.G0
a=l-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=f
if l2<f{e=l2
}else{if l1<l2{e=l2
}else{d=0
if l2==d{c=d
}else{if l1<=l2{c=l2
}else{g=l0+l2<<1
n=int32(*(*uint16)(unsafe.Add(b,uint32(g-2))))
if n&64512!=55296{c=l2
}else{o=int32(*(*uint16)(unsafe.Add(b,uint32(g))))
c=l2-base.B2i32(o&64512==56320)
}
}
}
Fn35786(m,d,d,a+12,l0,c,-1,a+8)
b=m.M
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
if 0<i{j=c
}else{j=h
}
if i!=15{k=j
}else{k=h
}
e=k
}
}
m.G0=a+16
return e
}
func Fn3214(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,b,j,k,l,n,d,o,p,q,e,r,f,g,s int32
var t,u,h int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
if l==8{goto c
}
d=0
d:o=Fn11539(m,k,d,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(q))
Fn3096(m,e-32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(e-24))
if f==0{goto e
}
t=Fn33816(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
h=2
g: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+16
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8656298,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h=3
goto g
}
func Fn3268(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,o,b,f,d,g,p,h,c,q,r,s,i,t,u,j int32
var k,v,w,l,x,n int32
e=0
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=e
f= *(*int32)(unsafe.Add(a,_consts[36]))
if f==e{goto b
}
h=f
c:c=Fn33843(m,h,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
if r<=0{goto d
}
n= -1
e:m.G0=b+16
return n
b:d=0
g=Fn34893(m,d,d,d,b+12)
a=m.M
p=m.ExcPending
if p==0{*(*int32)(unsafe.Add(a,_consts[36]))=g
h=g
goto c
}
a:return 0
d:Fn34894(m,c,l0,l1,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=0
t=Fn34897(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto f
}
l=i
g:Fn32794(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=l
goto e
f:j=i
h:k=j+1
v=Fn34897(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!= -1{j=k
goto h
}
l=k
goto g
}
func Fn3357(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,b,j,k,l,n,d,o,p,q,e,r,f,g,s int32
var t,h int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
if l==8{goto c
}
d=0
d:o=Fn11539(m,k,d,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(q))
Fn3096(m,e-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
t=int32(*_u8(a,uint32(f)+140))
if int32(uint32(t)>>4)&1!=0{goto f
}
h=2
g: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+16
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8684739,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h=3
goto g
}
func Fn3535(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,g,b,h,c,q,i,r,s,d,e,t,u,D,j int32
var v,k,E,l,F,G,w,H,f,x,y,I,z,n,J,K int32
var L,A,N,B,C,O,P int32
_,_=F,K
o=8891405
p=int32(*_u8(a,uint32(l1)))
if p==0{goto c
}
g=l1+1
b=o
h=6
c=p
d:q=int32(*_u8(a,uint32(b)))
if c!=q{d=b
e=c
goto a
}
if q==0{d=b
e=c
goto a
}
if h==0{d=b
e=c
goto a
}
i=1
r=b+i
s=int32(*_u8(a,uint32(g)))
if s!=0{g=g+i
b=r
h=h-i
c=s
goto d
}
d=r
e=0
a:t=d
u=e
e:D=int32(*_u8(a,uint32(t)))
if u-D==0{goto f
}
g:return
c:t=o
u=0
goto e
f:j= *_i32(a,uint32(l0))
if j==0{goto h
}
v= *_i32(a,uint32(j)+16)
k=v+1
E= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(E){f=k
x=j
y=v
goto i
}
l=k
j:F=Fn13743(m,l0,l,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
w= *_i32(a,uint32(l0))
H= *_i32(a,uint32(w)+16)
f=l
x=w
y=H
i:I=95
*_u8(a,uint32(x+y)+20)=uint8(I)
z= *_i32(a,uint32(l0))
*_i32(a,uint32(z)+16)=f
n=f+1
J= *_i32(a,uint32(l0)+4)
if uint32(J)<=uint32(n){goto k
}
B=z
C=f
l:O=120
*_u8(a,uint32(C+B)+20)=uint8(O)
P= *_i32(a,uint32(l0))
*_i32(a,uint32(P)+16)=n
goto g
h:l=1
goto j
b:return
k:K=Fn13743(m,l0,n,0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
A= *_i32(a,uint32(l0))
N= *_i32(a,uint32(A)+16)
B=A
C=N
goto l
}
func Fn3581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,c,h,j,d,k,l,e,n,o,f,p,q,g,r int32
var s int32
i=m.G0
b=i-48
m.G0=b
c=4
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b)+32)=base.I64_extend_i32_u(l3)
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(b))=base.I64_extend_i32_s(l1)
h= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(h)+6))
if j&c==0{f=h
goto a
}
d=Fn11446(m)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l0))
base.MemoryCopy(m,d,l,int32(156))
e= *_i32(a,uint32(d)+8)
n=int32(*_u8(a,uint32(e)+4))
if n&64!=0{f=d
goto a
}
o= *_i32(a,uint32(e))
*_i32(a,uint32(e))=o+1
f=d
a:p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+8)
g=0
Fn12023(m,f,p,q,g,3,b,g,g)
a=m.M
r=m.ExcPending
if r==0{s= *(*int32)(unsafe.Add(a,_consts[38]))
m.G0=b+48
return base.B2i32(s==0)
}
b:return 0
}
func Fn3773(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,k,g,d,h,e,i,l,f,n,j int32
if l0==0{goto c
}
if l1==0{goto d
}
c=(l1+3)& -4
*_i32(a,uint32(l0)+8)=c
b=Fn4329(m,1,20)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto e
}
g=0
*_i32(a,uint32(b)+4)=g
d= *_i32(a,uint32(l0)+8)
if uint32(d)<=uint32(c^-1){goto f
}
h=g
g:if uint32(d)<uint32(c){goto h
}
e=d
i: *_i32(a,uint32(b)+8)=e
i=Fn4327(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b))=i
if i!=0{goto j
}
f=Fn4330(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0))=f
if f!=0{j=f
goto b
}
return 2
c:return 3
d:return 9
a:return 0
e: *_i32(a,uint32(l0))=0
return 2
f:h=d
goto g
h:e=h+c
goto i
b: *_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0)+12)=1
return 0
j: *_i32(a,uint32(l0))=b
j=b
goto b
}
func Fn4159(m*base.Module,l0 int32)int32{a:=m.M
var i,e,j,b,k,l,n,f,o,c,p,q,r,s,t,u int32
var g,v,h,d int32
i= *_i32(a,uint32(l0)+16)
if i==0{goto c
}
d:n= *_i32(a,uint32(l0)+20)
if n==0{goto e
}
f:r= *_i32(a,uint32(l0)+24)
if r==0{goto g
}
h:u= *_i32(a,uint32(l0)+36)
g=Fn3761(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+32)=g
if g!=0{goto i
}
h=2
j:d=h
b:return d
c:e=Fn3767(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+16)=e
b=Fn3768(m,e,256)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+124)=b
if b!=0{d=b
goto b
}
l= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=l|1
goto d
a:return 0
e:f=Fn3767(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+20)=f
c=Fn3768(m,f,256)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+124)=c
if c!=0{d=c
goto b
}
q= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=q|2
goto f
g:s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+24)=s
t= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=t|4
goto h
i:h=0
goto j
}
func Fn4276(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,k,g,c,l,h,i,j int32
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+8)
if e==0{goto a
}
f=e
b=d
d:k= *_i32(a,uint32(b))
g= *_i32(a,uint32(k+f<<2-4))
c= *_i32(a,uint32(g)+4)
switch c-113{case 0,29,30,32,41,42,43,44:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto a
default:}
switch c-44{case 0,9:goto b
default:}
a:return
b:if l1==c{goto e
}
f:h= *_i32(a,uint32(b)+8)
if h==0{goto c
}
*_i32(a,uint32(b)+8)=h-1
c:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i)+8)
if j!=0{f=j
b=i
goto d
}
goto a
e:l= *_i32(a,uint32(g)+12)
if l==l2{goto a
}
goto f
goto c
}
func Fn4476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,b,d,e,j,k,l,f,g,h,n,o,c int32
i=m.G0
b=i-16
m.G0=b
if l1==0{goto c
}
e= -1
j= *_i32(a,uint32(l1)+16)
k=Fn4408(m,l1+20,j,b+12,b+8,1,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{c=e
goto a
}
f= *_i32(a,uint32(b)+8)
if f==0{c=e
goto a
}
g=0
h= *(*int32)(unsafe.Add(a,_consts[39]))
if h!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[40]))=f
n= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[39]))=n
if l5!=16{c=g
goto a
}
Fn4395(m)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c=g
a:m.G0=b+16
return c
c:d= *(*int32)(unsafe.Add(a,_consts[39]))
if d!=0{goto f
}
g: *(*int64)(unsafe.Add(a,_consts[39]))=0
c=0
goto a
f:Fn38023(m,d)
a=m.M
goto g
b:return 0
d:Fn38023(m,h)
a=m.M
goto e
}
func Fn4530(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,e,f,k,l,n,o,p,q,r,s,c,g int32
var t,u,v,b,w int32
_=u
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
d= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+28)
*_i64(a,uint32(l0)+28)=0
if e<2{goto c
}
f= -1
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(l0)+16)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,int32(uint32(d)>>16)&255,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<0{b=f
goto b
}
if e==2{goto c
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+16)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,int32(uint32(d)>>8)&255,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<0{b=f
goto b
}
c:c=0
g= *_i32(a,uint32(l0)+20)
if g==c{b=c
goto b
}
t= *_i32(a,uint32(l0)+24)
u=m.T0[g].(func(*base.Module,int32)int32)(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=c
b:w=m.G0
m.G0=w+32
return b
d:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn4906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,g,d int64
var n,h,c,i,j,b,o,k,p,e,f int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[41]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[42]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[41]))=b
e=b
d=0
g: *_i64(a,uint32(e))=d+1
f=e+base.I32_wrap_i64(d)<<4+16
h: *_i32(a,uint32(l1))=f
*_i32(a,uint32(f)+8)=1
return 0
a:n= *_i32(a,uint32(l0))
f=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{e=c
d=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[42]))=b
goto f
}
func Fn4907(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,g,d int64
var n,h,c,i,j,b,o,k,p,e,f int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[41]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[42]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[41]))=b
e=b
d=0
g: *_i64(a,uint32(e))=d+1
f=e+base.I32_wrap_i64(d)<<4+16
h: *_i32(a,uint32(l1))=f
*_i32(a,uint32(f)+8)=3
return 0
a:n= *_i32(a,uint32(l0))
f=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{e=c
d=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[42]))=b
goto f
}
func Fn4908(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,g,d int64
var n,h,c,i,j,b,o,k,p,e,f int32
l= *_i64(a,uint32(l0)+16)
if l==0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[41]))
if h!=0{goto b
}
j=0
c:b=Fn11454(m,16400)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[42]))
if p==k{goto e
}
*_i32(a,uint32(j)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[41]))=b
e=b
d=0
g: *_i64(a,uint32(e))=d+1
f=e+base.I32_wrap_i64(d)<<4+16
h: *_i32(a,uint32(l1))=f
*_i32(a,uint32(f)+8)=2
return 0
a:n= *_i32(a,uint32(l0))
f=n
goto h
b:c=h
i:g= *_i64(a,uint32(c))
if g!=1024{e=c
d=g
goto g
}
i= *_i32(a,uint32(c)+8)
if i!=0{c=i
goto i
}
j=c
goto c
d:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[42]))=b
goto f
}
func Fn4952(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,f,b,c,i,d,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,g,z,A,B int32
var C int64
_=p
e=0
h=m.G0
f=560
b=h-f
m.G0=b
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(c))
d= *_i32(a,uint32(i)+88)
base.MemoryCopy(m,b,d,f)
*_i32(a,uint32(d)+532)=e
*_i64(a,uint32(d)+524)=0
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(k)+88)
C= *_i64(a,uint32(l)+8)
n= *_i32(a,uint32(c)+4)
o= *_i32(a,uint32(n)+48)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn5106(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s))
u= *_i32(a,uint32(t)+136)
Fn13518(m,u+524)
a=m.M
v=m.ExcPending
if v==0{w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w))
y= *_i32(a,uint32(x)+136)
g=560
base.MemoryCopy(m,y,b,g)
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(z))
B= *_i32(a,uint32(A)+88)
*_i64(a,uint32(B)+8)=C
m.G0=b+g
return
}
a:return
}
func Fn5138(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,x,y,l,b,c,d,z,e,f,g,n,o,p,h,q int32
var i,r,A,B,s,j int32
var t,u,v,C,w,D,E,F int64
k=0
t= *_i64(a,uint32(l1)+8)
if t==0{goto d
}
v=t
e:y= *_i32(a,uint32(l0))
C= *(*int64)(unsafe.Add(a,_consts[43]))
w=C^v
D=int64(*_u32(a,uint32(l0)+12))
E=base.I64_rem_u_s(w,D)
l= *_i32(a,uint32(y+base.I32_wrap_i64(E)<<2))
if l==0{j=k
goto a
}
b=l
f:F= *_i64(a,uint32(b))
if F!=w{goto b
}
c= *_i32(a,uint32(b)+8)
if l1!=c{goto g
}
h:r= *_i32(a,uint32(b)+16)
A=int32(*_u8(a,uint32(b)+20))
if A!=1{j=r
goto a
}
B= *_i32(a,uint32(r)+16)
return B
d:x= *_i32(a,uint32(l1)+16)
u=Fn13773(m,l1+20,x)
a=m.M
*_i64(a,uint32(l1)+8)=u
v=u
goto e
a:return j
i:j=k
goto a
b:s= *_i32(a,uint32(b)+12)
if s!=0{b=s
goto f
}
goto i
g:d= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(l1)+16)
if d!=z{goto b
}
e=0
if d==e{i=e
goto c
}
f=c+20
g=l1+20
n=d
j:o=int32(*_u8(a,uint32(f)))
p=int32(*_u8(a,uint32(g)))
if o==p{goto k
}
i=o-p
c:if i!=0{goto b
}
goto h
k:h=1
q=n-h
if q!=0{f=f+h
g=g+h
n=q
goto j
}
i=e
goto c
}
func Fn5331(m*base.Module,l0 int32,l1 int32){a:=m.M
var ar,as,o,p,O,w,at,x,P,y,z,au,Q,av,R,k int32
var b,l,aw,S,T,U,A,e,B,f,C,ax,ay,D,V,W int32
var X,q,r,az,aA,aB,Y,Z,E,g,F,h,G,aC,aD,H int32
var aa,ab,ac,s,t,aE,aF,aG,aH,ad,aI,ae,aJ,af,c,ag int32
var ah,aK,aL,I,ai,aM,aN,aj,ak,aO,aP,n,al,am,an,J int32
var i,K,j,L,aQ,aR,N,ao,ap,aq,u,v,aS,aT,aU,d int32
ar= *_i32(a,uint32(l0)+28)
if ar!=0{goto j
}
o=9317794
p=0
Fn37763(m)
a=m.M
O=Fn37989(m,o,61)
a=m.M
if o==O{goto k
}
w=O-o
at=int32(*_u8(a,uint32(w)+uint32(_consts[44])))
if at!=0{k=p
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[45]))
if x==0{k=p
goto b
}
P= *_i32(a,uint32(x))
if P==0{k=p
goto b
}
y=P
z=x+4
l:au=Fn38000(m,o,y,w)
a=m.M
if au==0{goto m
}
n:R= *_i32(a,uint32(z))
if R!=0{y=R
z=z+4
goto l
}
k=p
b:b=k
o:if b!=0{goto p
}
aH= *(*int32)(unsafe.Add(a,_consts[46]))
ad=Fn13251(m,aH,9066081,12)
a=m.M
if ad==0{goto q
}
aI= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(20+aI))
aJ= *(*int32)(unsafe.Add(a,_consts[13]))
if ae!=0{goto r
}
af=aJ
s:c=af
t:if c==0{goto u
}
ag= *_i32(a,uint32(c)+16)
if ag==4{goto v
}
I=ag
w:if I==3{goto x
}
aj=I
y:if aj!=2{goto h
}
ak=2
aO=Fn13678(m,c+20,ak,8746113,ak)
a=m.M
if aO!=0{goto h
}
n=1
c:if n!=0{goto d
}
d=2
a: *_i32(a,uint32(l1)+8)=d
return
j:Fn11501(m)
a=m.M
as=m.ExcPending
if as==0{return
}
return
d:d=3
goto a
z:al=8746113
am=int32(*_u8(a,uint32(b)))
if am!=0{goto A
}
aq=al
B:u=aq
v=0
e:aS=Fn37838(m,v)
a=m.M
aT=int32(*_u8(a,uint32(u)))
aU=Fn37838(m,aT)
a=m.M
if aS-aU!=0{d=l
goto a
}
goto d
k:b=0
goto o
C:k=Q+1
goto b
m:Q=y+w
av=int32(*_u8(a,uint32(Q)))
if av==61{goto C
}
goto n
p:l=2
aw=Fn37997(m,b)
a=m.M
switch aw-1{case 0:goto D
case 1:goto z
case 2:default:d=l
goto a
}
T=8866974
U=int32(*_u8(a,uint32(b)))
if U!=0{goto E
}
X=T
F:q=X
r=0
f:az=Fn37838(m,r)
a=m.M
aA=int32(*_u8(a,uint32(q)))
aB=Fn37838(m,aA)
a=m.M
if az-aB==0{d=l
goto a
}
Y=8578816
Z=int32(*_u8(a,uint32(b)))
if Z!=0{goto G
}
ac=Y
H:s=ac
t=0
g:aE=Fn37838(m,t)
a=m.M
aF=int32(*_u8(a,uint32(s)))
aG=Fn37838(m,aF)
a=m.M
if aE-aG==0{goto d
}
d=l
goto a
D:S=int32(*_u8(a,uint32(b)))
if base.B2i32(S==49)|base.B2i32(S==121)!=0{goto d
}
d=l
goto a
E:A=b+1
e=T
B=2
f=U
I:C=int32(*_u8(a,uint32(e)))
if C==0{q=e
r=f
goto f
}
if B==0{q=e
r=f
goto f
}
if f!=C{goto J
}
K:D=1
V=e+D
W=int32(*_u8(a,uint32(A)))
if W!=0{A=A+D
e=V
B=B-D
f=W
goto I
}
X=V
goto F
J:ax=Fn37838(m,f)
a=m.M
ay=Fn37838(m,C)
a=m.M
if ax!=ay{q=e
r=f
goto f
}
goto K
G:E=b+1
g=Y
F=2
h=Z
L:G=int32(*_u8(a,uint32(g)))
if G==0{s=g
t=h
goto g
}
if F==0{s=g
t=h
goto g
}
if h!=G{goto M
}
N:H=1
aa=g+H
ab=int32(*_u8(a,uint32(E)))
if ab!=0{E=E+H
g=aa
F=F-H
h=ab
goto L
}
ac=aa
goto H
M:aC=Fn37838(m,h)
a=m.M
aD=Fn37838(m,G)
a=m.M
if aC!=aD{s=g
t=h
goto g
}
goto N
q:c=0
goto t
r:af=ae
goto s
u:n=0
goto c
v:ah=4
aK=Fn13678(m,c+20,ah,8879606,ah)
a=m.M
if aK!=0{aL= *_i32(a,uint32(c)+16)
I=aL
goto w
}
n=1
goto c
h:aP=Fn37968(m,c+20)
a=m.M
n=base.B2i32(aP!=0)
goto c
x:ai=3
aM=Fn13678(m,c+20,ai,8578816,ai)
a=m.M
if aM!=0{aN= *_i32(a,uint32(c)+16)
aj=aN
goto y
}
n=1
goto c
A:an=1
J=b+an
i=al
K=an
j=am
O:L=int32(*_u8(a,uint32(i)))
if L==0{u=i
v=j
goto e
}
if K==0{u=i
v=j
goto e
}
if j!=L{goto P
}
i:N=1
ao=i+N
ap=int32(*_u8(a,uint32(J)))
if ap!=0{J=J+N
i=ao
K=K-N
j=ap
goto O
}
aq=ao
goto B
P:aQ=Fn37838(m,j)
a=m.M
aR=Fn37838(m,L)
a=m.M
if aQ!=aR{u=i
v=j
goto e
}
goto i
goto i
}
func Fn5743(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,f,g,h,i,j,k,l,d,n,o,p,q,r int32
_=o
c=0
e=m.G0
b=e-48
m.G0=b
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
g=Fn11538(m,f,9602938,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
i= *_i32(a,uint32(b)+44)
j= *_i32(a,uint32(b)+40)
k=Fn5854(m,i,j,b+36)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(b)+36)
if d!=0{goto c
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
b:m.G0=b+48
return
a:return
c: *_i32(a,uint32(b))=d
n= *(*int32)(unsafe.Add(a,_consts[47]))
o=Fn11991(m,n,0,8635152,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+36)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn5745(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,l,n,o,d,e,p,q,r int32
var s,t int32
_=q
f=m.G0
b=f-48
m.G0=b
*_i32(a,uint32(b)+40)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
h=Fn11538(m,g,9602884,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
Fn5844(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(b)+44)
k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(b)+40)
n=Fn5825(m,c+20,k,l,8,0,b+36)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto c
}
d=3
d: *_i32(a,uint32(l1)+8)=d
e= *_i32(a,uint32(b)+36)
if e==0{goto b
}
*_i32(a,uint32(b))=e
p= *(*int32)(unsafe.Add(a,_consts[47]))
q=Fn11991(m,p,0,8635152,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+36)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+48
return
a:return
c:d=2
goto d
}
func Fn5766(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,e,j,k,d,l,n,o,f,b,c,p,g,q int32
_=n
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(e)+20)
k= *_i32(a,uint32(j))
d= *_i32(a,uint32(e-k))
if d==0{goto c
}
f= *_i32(a,uint32(d)+12)
if f!=0{goto d
}
e:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[48]))
n=Fn11991(m,l,0,8520894,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:b= *_i32(a,uint32(d)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+g))=uint8(q)
goto e
f:base.MemoryCopy(m,g,f,b)
goto g
}
func Fn5875(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,i,j,k,c,l,n,o,p,q,r,s,t,u,e int32
var f,v,w,x,y,g,z int32
var A,B,C,D,h,E int64
_=q
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+24)
i= *_i32(a,uint32(d)+108)
if i!=0{goto b
}
c=d
c:l=int32(*_u8(a,uint32(c)+122))
if l&4!=0{goto d
}
p= *_i32(a,uint32(b)+4)
A= *_i64(a,uint32(b)+16)
B= *_i64(a,uint32(b)+8)
q=Fn11225(m,p,A+B,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(c))
u= *_i32(a,uint32(b)+8)
e=t-u
if uint32(l2)<uint32(e){goto e
}
f=e
f:v=Fn11211(m,s,l1,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+4)
C= *_i64(a,uint32(x)+120)
D= *_i64(a,uint32(b)+16)
h=C-D
*_i64(a,uint32(b)+8)=h
y=int32(*_u16(a,uint32(l0)+80))
E=int64(*_u32(a,uint32(c)))
if h==E{goto g
}
g=0
h:z=y&65527|g
*_u16(a,uint32(l0)+80)=uint16(z)
return v
b:j=Fn5884(m,d)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
a:return 0
d:n=int32(*_u16(a,uint32(l0)+80))
o=n|8
*_u16(a,uint32(l0)+80)=uint16(o)
return-1
e:f=l2
goto f
g:g=8
goto h
}
func Fn5878(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,e,j,k,l,f,h,n,o,p,q,g int32
var d,r,s,c,t,u,v,i int64
b= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(b)+24)
j= *_i32(a,uint32(e)+108)
if j!=0{goto c
}
f=e
d:d= *_i64(a,uint32(b)+16)
switch l2{case 0:goto e
case 1:goto f
case 2:goto g
default:c=0
}
a:h= -1
if c<d{g=h
goto b
}
t=int64(*_u32(a,uint32(f)))
if d+t<c{g=h
goto b
}
n= *_i32(a,uint32(b)+4)
o=Fn11225(m,n,c,0)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
q= *_i32(a,uint32(b)+4)
u= *_i64(a,uint32(q)+120)
v= *_i64(a,uint32(b)+16)
i=u-v
*_i64(a,uint32(l3))=i
*_i64(a,uint32(b)+8)=i
g=o
b:return g
c:k=Fn5884(m,e)
a=m.M
l=m.ExcPending
if l==0{f=k
goto d
}
h:return 0
e:c=l1+d
goto a
f:s= *_i64(a,uint32(b)+8)
c=s+(l1+d)
goto a
g:r=int64(*_u32(a,uint32(f)))
c=r+(l1+d)
goto a
}
func Fn5933(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,e,g,n,o,h,f,p,c,d,q,i,r int32
j=m.G0
b=j-4096
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[49]))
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
a:if f==0{goto g
}
c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
r=0
*_u8(a,uint32(c+i))=uint8(r)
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
*(*int32)(unsafe.Add(a,_consts[21]))=48
f=0
goto a
e: *(*int32)(unsafe.Add(a,_consts[21]))=68
f=0
goto a
g: *_i32(a,uint32(l1)+8)=2
p= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[50]))=p
goto b
i:base.MemoryCopy(m,i,b,c)
goto j
}
func Fn5937(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,o,e,p,b,q,r,f,g,s,h,i,j,k,t int32
var l,n,u,v,w,x,y int32
c=0
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto c
}
b=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{l=g
goto b
}
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:n=Fn14093(m,l+20)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if n==0{goto f
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
Fn5938(m,n,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:r= *_i32(a,uint32(b))
l=r
goto b
f: *_i32(a,uint32(l1)+8)=2
v= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[50]))=v
return
}
func Fn5940(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,o,e,p,b,q,r,f,g,s,h,i,j,k,t int32
var l,n,u,v,w,x,y int32
c=0
d=1
o= *_i32(a,uint32(l0)+28)
if o!=d{goto c
}
b=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{l=g
goto b
}
h=b
i=9
j=f
k=4
e:Fn11503(m,i,j,0,k,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:n=Fn14092(m,l+20)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if n==0{goto f
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
Fn5941(m,n,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
p=m.ExcPending
if p==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:r= *_i32(a,uint32(b))
l=r
goto b
f: *_i32(a,uint32(l1)+8)=2
v= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[50]))=v
return
}
func Fn5947(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,h,v,i,w,e,x,j,y,z,k,l,n,o,A int32
var f,B,C,D,d,p,b,g int32
var q,E,r,s,t int64
u=m.G0
c=u-16
m.G0=c
h=1
v= *_i32(a,uint32(l0)+28)
if v!=h{goto e
}
e=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto f
}
j=1
y=Fn11526(m,e,c+8,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
k=j
l=e
n=9
h:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
i:m.G0=c+16
return
c:f=base.I32_wrap_i64(r)
if f==4{goto j
}
if uint32(f)<=250{goto k
}
l: *(*int32)(unsafe.Add(a,_consts[21]))=28
b= -1
a:g=b
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
goto i
g:E= *_i64(a,uint32(c)+8)
r=E
goto c
e:i=1
Fn11502(m,i,i)
a=m.M
w=m.ExcPending
if w==0{k=0
l=0
n=h
goto h
}
b:return
f:q= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=q
r=q
goto c
j:B=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if B==0{base.MemoryFill(m,int32(28118064),int32(255),int32(256))
s=1024
*(*int64)(unsafe.Add(a,_consts[52]))=s
*(*int64)(unsafe.Add(a,_consts[53]))=s
t=8388608
*(*int64)(unsafe.Add(a,_consts[54]))=t
*(*int64)(unsafe.Add(a,_consts[55]))=t
D=1
*(*uint8)(unsafe.Add(a,_consts[51]))=uint8(D)
g=1024
goto d
}
C= *(*int32)(unsafe.Add(a,_consts[53]))
g=C
goto d
m:if-2<d{goto n
}
switch d&255-1{case 0:p=200809
goto o
case 1:goto p
default:case 3:goto q
case 5,6:goto r
case 9:goto s
case 10:goto t
}
n:p=d
o:b=p
goto a
k:d=int32(*_i16(a,uint32(f<<1)+uint32(_consts[56])))
if d!=0{goto m
}
goto l
s:b=0
goto a
r:b=1
goto a
t:b=2147483647
goto a
q:b=65536
goto a
p:b=131072
goto a
}
func Fn6010(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,d,l,n,c,o,p,q,r,e,s int32
var f,t,g int64
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k==0{goto d
}
Fn11501(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(d-12))
n= *_i32(a,uint32(d-16))
c=0
f=0
e:o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32,int32))(m,b,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[38]))
if q!=0{goto b
}
t= *_i64(a,uint32(b))
g=t<<(uint(base.I64_extend_i32_u(c<<3))%64)|f
r= *_i32(a,uint32(b)+8)
e=r+c
if uint32(e)<8{c=e
f=g
goto e
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_mul(base.F64_convert_i64_u(int64(uint64(g)>>11)),float64(1.1102230246251565e-16))
goto b
a:return
}
func Fn6037(m*base.Module,l0 int32){a:=m.M
var h,b,e,c,d,i,f,j,g,k,l,n,o int32
_=k
h=m.G0
b=h-32
m.G0=b
e=1
*_i32(a,uint32(b)+8)=e
if l0!=0{goto b
}
g=e
c: *_i32(a,uint32(b)+24)=g
k=Fn12020(m,0,27996072,b,1,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13803(m,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13803(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
m.G0=b+32
return
b:c=Fn37997(m,l0)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e:j=0
*_u8(a,uint32(c+f))=uint8(j)
*_i32(a,uint32(b)+16)=d
g=262
goto c
a:return
d:base.MemoryCopy(m,f,l0,c)
goto e
}
func Fn6065(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,n,f,b,o,p,q,g,r,s,h,t,u,e,v,w int32
var i,x,j,d,k,y,z,l int32
c=0
n=m.G0
f=16
b=n-f
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
if p==8{goto c
}
g=c
d:r=Fn11539(m,o,g,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r== -1{d=c
goto a
}
h= *_i32(a,uint32(b)+12)
t=int32(*_u8(a,uint32(h)+8))
if t!=8{d=c
goto a
}
u= *_i32(a,uint32(h))
e= *_i32(a,uint32(u-8))
if e==0{d=c
goto a
}
v=Fn6590(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v<0{d=c
goto a
}
i=0
x= *_i32(a,uint32(e)+88)
if i<x{goto e
}
j=i
f:d=j
a:k=1
y=Fn6490(m,d,k,k)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
l=3
h: *_i32(a,uint32(l1)+8)=l
m.G0=b+16
return
c:g=l0+f
goto d
b:return
e:j=e
goto f
g:l=2
goto h
}
func Fn6290(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,b,i,j,k,e,l,n,f,o,p,c,q,r,s int32
var g int32
var t int64
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
e=0
d:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
f= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto a
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p-8))
if c==0{goto a
}
q=Fn6590(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{goto a
}
s= *_i32(a,uint32(c)+88)
if s<=0{goto a
}
t=int64(*_i32(a,uint32(c)+12))
*_i64(a,uint32(l1))=t
g=4
e: *_i32(a,uint32(l1)+8)=g
m.G0=b+16
return
a:g=2
goto e
c:e=l0+d
goto d
b:return
}
func Fn6293(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,b,i,j,k,e,l,n,f,o,p,c,q,r,s int32
var g int32
var t int64
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
e=0
d:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
f= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto a
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p-8))
if c==0{goto a
}
q=Fn6590(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{goto a
}
s= *_i32(a,uint32(c)+88)
if s<=0{goto a
}
t= *_i64(a,uint32(c)+128)
*_i64(a,uint32(l1))=t
g=4
e: *_i32(a,uint32(l1)+8)=g
m.G0=b+16
return
a:g=2
goto e
c:e=l0+d
goto d
b:return
}
func Fn6296(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,b,i,j,k,e,l,n,f,o,p,c,q,r,s int32
var g int32
var t float64
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
e=0
d:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
f= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto a
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p-8))
if c==0{goto a
}
q=Fn6590(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{goto a
}
s= *_i32(a,uint32(c)+88)
if s<=0{goto a
}
t= *_f64(a,uint32(c)+24)
*_f64(a,uint32(l1))=t
g=5
e: *_i32(a,uint32(l1)+8)=g
m.G0=b+16
return
a:g=2
goto e
c:e=l0+d
goto d
b:return
}
func Fn6297(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,b,i,j,k,e,l,n,f,o,p,c,q,r,s int32
var g int32
var t float64
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
e=0
d:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
f= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto a
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p-8))
if c==0{goto a
}
q=Fn6590(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q<0{goto a
}
s= *_i32(a,uint32(c)+88)
if s<=0{goto a
}
t= *_f64(a,uint32(c)+32)
*_f64(a,uint32(l1))=t
g=5
e: *_i32(a,uint32(l1)+8)=g
m.G0=b+16
return
a:g=2
goto e
c:e=l0+d
goto d
b:return
}
func Fn6360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,c int32
var l,n int64
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+56
*(*int32)(unsafe.Add(b,uint32(a)+40))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8794247,a+32)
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
b:l= *(*int64)(unsafe.Add(b,uint32(a)+56))
*(*int64)(unsafe.Add(b,uint32(a+16)))=l
h= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
n= *(*int64)(unsafe.Add(b,uint32(a)+64))
*(*int64)(unsafe.Add(b,uint32(a)+8))=n
j=Fn6514(m,l1,l5,l3,l2,8794559,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=j
c=0
goto c
}
func Fn6401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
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
l=Fn6514(m,l1,l4,l2,9250459,8573340,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=l
c=0
goto c
}
func Fn6510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,k,l,e,f,c,n,o,p,q,r,s,t int32
var u,g,d int32
_=s
h=m.G0
b=h-32
m.G0=b
i=Fn6499(m,l0,b+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto d
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
e= *_i32(a,uint32(b)+8)
if e<=0{d=l1
goto b
}
f=e
e:c=Fn6501(m,l0,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto f
}
p= *_i32(a,uint32(b)+12)
Fn6502(m,l0,c,p,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
s=Fn13302(m,r,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:g=f-1
if g!=0{f=g
goto e
}
d=l1
b:m.G0=b+32
return d
a:return 0
d: *_i32(a,uint32(l1)+8)=1
d=0
goto b
f:Fn11567(m,l1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
goto c
}
func Fn6570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,p,q,r,c int32
var d,s int64
_=o
e=m.G0
b=e-32
m.G0=b
d=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
f=Fn6499(m,l2,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{goto b
}
h= *_i32(a,uint32(b)+12)
i=Fn6569(m,l2,h,base.B2i32(l4== -559038242),b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto b
}
k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto d
}
n= *_i32(a,uint32(l3))
o=Fn13302(m,n,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=0
c:m.G0=b+32
return c
b:q=int32(*_u16(a,uint32(l2)+148))
if q==0{goto e
}
Fn11567(m,l3,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f:c= -1
goto c
a:return 0
d:l= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=l
s= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=s
c=0
goto c
e: *_i32(a,uint32(l1)+8)=2
goto f
}
func Fn6599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,d,b,l,e,f,g,n int32
c= *_i32(a,uint32(l0)+136)
if c==0{h=int32(*_u8(a,uint32(l1)+4))
if h&64!=0{return l1
}
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return l1
}
j= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(c)+16)
d=j+k
b=Fn11462(m,(d+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
f= *_i32(a,uint32(c)+16)
if f!=0{base.MemoryCopy(m,e,c+20,f)
}else{}
g= *_i32(a,uint32(l1)+16)
if g!=0{base.MemoryCopy(m,e+f,l1+20,g)
}else{}
n=0
*_u8(a,uint32(e+d))=uint8(n)
return b
}
func Fn6615(m*base.Module,l0 int32)int32{a:=m.M
var b,g,n,h,i,j,d,f,c,o,p,q,r,s,e,t int32
var k,l,u,v int32
b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:return 0
d:g= *_i32(a,uint32(b)+16)
if g==0{goto a
}
n= *_i32(a,uint32(g)+20)
h= *_i32(a,uint32(b))
i=base.I32_rem_u_s(n,h)
j=b
d=0
f=h
f:c= *_i32(a,uint32(j)+8)
if uint32(i)<uint32(d){e=f
goto b
}
o= *_i32(a,uint32(c)+4)
if uint32(o+d)<=uint32(i){e=f
goto b
}
p= *_i32(a,uint32(c))
q=Fn6590(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q==0{goto g
}
s= *_i32(a,uint32(b))
e=s
b:t= *_i32(a,uint32(c)+4)
k=t+d
if uint32(k)<uint32(e){j=c
d=k
f=e
goto f
}
a:Fn6614(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
*_i32(a,uint32(l0))=0
goto e
g:l= *_i32(a,uint32(c))
if l==0{goto a
}
Fn6616(m,l,b+12)
a=m.M
u=m.ExcPending
if u==0{goto a
}
c:return 0
}
func Fn7083(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,c,i,j,k,e,f,l,n,o,d,p,q int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+16)
i= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+12
j=Fn11538(m,h,9242667,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:e=c-32
f=c-12
l= *_i32(a,uint32(f))
if l!=0{goto e
}
b: *_i32(a,uint32(c-8))=2
o= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(o))
p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+1
*_i32(a,uint32(c-24))=776
*_i32(a,uint32(e))=d
q= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(f))=q
goto d
e:Fn13803(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7208(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,t,u,v,w,b,i,x,y,j,z,A,B,d,C int32
var k,D,g,h,l,n,o,e,p,f,q,r int32
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
u=Fn11538(m,t,8707474,c)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if u== -1{goto a
}
w= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(w-16))
if b==0{goto d
}
A= *_i32(a,uint32(c)+12)
B= *_i32(a,uint32(A))
d= *_i32(a,uint32(B)+16)
if b!=d{goto e
}
f:r=3
g: *_i32(a,uint32(l1)+8)=r
a:m.G0=c+16
return
c:return
d:i= *(*int32)(unsafe.Add(a,_consts[38]))
if i!=0{goto h
}
i:j=0
Fn13876(m,j,8521472,j)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto a
h:x= *_i32(a,uint32(i)+16)
y= *(*int32)(unsafe.Add(a,_consts[59]))
if x==y{goto a
}
goto i
e:C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
o=d
k:e= *_i32(a,uint32(o)+8)
p=base.B2i32(e==b)
if e==b{f=p
goto b
}
if e!=0{o=e
goto k
}
f=p
b:q=f
l:if q==0{r=2
goto g
}
goto f
j:k= *_i32(a,uint32(d)+312)
if k==0{goto m
}
D= *_i32(a,uint32(d)+328)
g=D
h=k-1
n:l= *_i32(a,uint32(g))
n=base.B2i32(l==b)
if l==b{f=n
goto b
}
if h!=0{g=g+4
h=h-1
goto n
}
f=n
goto b
m:q=0
goto l
}
func Fn7229(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,b,i,w,x,j,y,z,k,l,c,A,n,B int32
var f,g,o,p,q,d,r,e,s,h int32
t= *_i32(a,uint32(l0)+28)
if t!=0{goto c
}
v= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(v-16))
if b==0{goto d
}
z=int32(*_u8(a,uint32(b)+16))
if z&83!=0{goto e
}
k= *_i32(a,uint32(b)+296)
if k!=3895{goto f
}
l=0
g:if l!=0{h=3
goto b
}
c= *(*int32)(unsafe.Add(a,_consts[60]))
if c!=b{goto h
}
i:h=3
b: *_i32(a,uint32(l1)+8)=h
j:return
c:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{return
}
k:return
d:i= *(*int32)(unsafe.Add(a,_consts[38]))
if i!=0{goto l
}
m:j=0
Fn13876(m,j,8521472,j)
a=m.M
y=m.ExcPending
if y!=0{goto k
}
return
l:w= *_i32(a,uint32(i)+16)
x= *(*int32)(unsafe.Add(a,_consts[59]))
if w==x{goto j
}
goto m
e: *_i32(a,uint32(l1)+8)=2
return
f:l=k
goto g
h:A=int32(*_u8(a,uint32(c)+16))
if A&1!=0{goto n
}
q=b
o:d= *_i32(a,uint32(q)+8)
r=base.B2i32(d==c)
if d==c{e=r
goto a
}
if d!=0{q=d
goto o
}
e=r
a:s=e
p:if s==0{h=2
goto b
}
goto i
n:n= *_i32(a,uint32(b)+312)
if n==0{goto q
}
B= *_i32(a,uint32(b)+328)
f=B
g=n-1
r:o= *_i32(a,uint32(f))
p=base.B2i32(o==c)
if o==c{e=p
goto a
}
if g!=0{f=f+4
g=g-1
goto r
}
e=p
goto a
q:s=0
goto p
}
func Fn7311(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,y,z,A,B,l,n,C,D,o,E,p,b,g,F int32
var q,h,r,d,e,s,G,H,t,i,u,j,f,I,J,v int32
var w,K,L,k,N int64
_=K
x=m.G0
c=x-16
m.G0=c
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
z=Fn11538(m,y,9223099,c)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z== -1{goto a
}
B= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(B-16))
if l==0{goto f
}
p=l+160
b= *_i32(a,uint32(c)+12)
w= *_i64(a,uint32(b)+8)
if w==0{goto g
}
k=w
h:g= *_i32(a,uint32(p)+16)
F= *_i32(a,uint32(p)+12)
q= *_i32(a,uint32(g+(F|base.I32_wrap_i64(k))<<2))
if q== -1{goto i
}
h=q+g
r= *_i32(a,uint32(h)+24)
if r==b{j=h
goto d
}
d=h
e=r
j:N= *_i64(a,uint32(d)+16)
if N!=k{goto b
}
if e==0{goto b
}
s= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(b)+16)
if s!=G{goto b
}
H=Fn37983(m,e+20,b+20,s)
a=m.M
if H==0{j=d
goto d
}
b:t= *_i32(a,uint32(d)+12)
if t== -1{goto k
}
i=t+g
u= *_i32(a,uint32(i)+24)
if u!=b{d=i
e=u
goto j
}
j=i
d:f=j
e:if f==0{goto l
}
I= *_i32(a,uint32(f))
J= *_i32(a,uint32(I)+12)
if J&64!=0{goto m
}
v=2
n: *_i32(a,uint32(l1)+8)=v
a:m.G0=c+16
return
c:return
f:n= *(*int32)(unsafe.Add(a,_consts[38]))
if n!=0{goto o
}
p:o=0
Fn13876(m,o,8521472,o)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto a
o:C= *_i32(a,uint32(n)+16)
D= *(*int32)(unsafe.Add(a,_consts[59]))
if C==D{goto a
}
goto p
g:K=Fn13772(m,b)
a=m.M
L= *_i64(a,uint32(b)+8)
k=L
goto h
i:f=0
goto e
k:f=0
goto e
l: *_i32(a,uint32(l1)+8)=2
goto a
m:v=3
goto n
}
func Fn7497(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,d,n,o,e,p,q,r,s,g,f,h,c,i,j int32
var t,u,b int32
k=int32(*_u8(a,uint32(l0)+8))
if k!=8{goto b
}
l=int32(*_u8(a,uint32(l1)+8))
if l!=8{goto b
}
d= *_i32(a,uint32(l0))
n= *_i32(a,uint32(d)+20)
o= *_i32(a,uint32(n)+96)
e= *_i32(a,uint32(l1))
p= *_i32(a,uint32(e)+20)
q= *_i32(a,uint32(p)+96)
if o==q{goto c
}
b:r=Fn13586(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
return r
c:g=72
f= *_i32(a,uint32(e-g))
h= *_i32(a,uint32(d-g))
if h!=0{goto e
}
c=1
if f!=0{b=c
goto a
}
i= *_i32(a,uint32(d-68))
if i==0{b=c
goto a
}
j= *_i32(a,uint32(e-68))
if j==0{b=c
goto a
}
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(j))
if t!=u{b=c
goto a
}
b=0
a:return b
d:return 0
e:if f!=0{return base.B2i32(f!=h)
}
return 1
}
func Fn7663(m*base.Module,l0 int32)int32{a:=m.M
var q,e,i,j,r,s,d,k,l,c,n,t,h,u,v,o int32
var f,p,g,w,x,y,z,A,B,b int32
q=m.G0
e=q-16
m.G0=e
i=1
j= *_i32(a,uint32(l0)+36)
if j==0{b=i
goto a
}
r= *_i32(a,uint32(j)+8)
s=Fn37990(m,r,9437354)
a=m.M
if s==0{b=i
goto a
}
d=0
k= *_i32(a,uint32(l0)+44)
l=9437354
if k!=0{goto d
}
e:f=0
c:if f==0{b=d
goto a
}
p= *_i32(a,uint32(f)+12)
if p==0{b=d
goto a
}
g= *_i32(a,uint32(p)+40)
if g==0{b=d
goto a
}
w=int32(*_u8(a,uint32(g)))
if w==49{goto f
}
g:y=Fn37990(m,g,8879606)
a=m.M
if y!=0{b=d
goto a
}
h:z= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(z)+8)
*_i32(a,uint32(e))=A
Fn13870(m,1,9566562,e)
a=m.M
B=m.ExcPending
if B!=0{goto i
}
b=d
a:m.G0=e+16
return b
d:c=k
j:n= *_i32(a,uint32(c)+8)
if n==0{goto b
}
t=Fn37990(m,n,9051564)
a=m.M
if t!=0{goto b
}
h= *_i32(a,uint32(c)+36)
if h==0{goto k
}
u= *_i32(a,uint32(h)+8)
v=Fn37990(m,u,l)
a=m.M
if v==0{f=c
goto c
}
b:o= *_i32(a,uint32(c)+24)
if o!=0{c=o
goto j
}
goto e
k:if l|h!=0{goto b
}
f=c
goto c
f:x=int32(*_u8(a,uint32(g)+1))
if x==0{goto h
}
goto g
i:return 0
}
func Fn7824(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,h,i,c,d,j,e,k,l,n int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+8)=l1
g=int32(*_u8(a,uint32(l0)+8))
if g!=7{goto c
}
i= *_i32(a,uint32(l0))
c= *_i32(a,uint32(i)+24)
if c==0{goto b
}
d=Fn11465(m,c,8,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+12)=d
e=c<<3
if e!=0{goto d
}
e:Fn13516(m,l2+100,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=c
*_i32(a,uint32(l1)+8)=l
Fn7826(m,l0,5911,b+8,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+16
return
c: *_i32(a,uint32(b))=8913584
Fn7818(m,l2,8635152,b)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
d:base.MemoryFill(m,d,int32(0),e)
goto e
}
func Fn8123(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,i,b,d,j,k,l,n,e,o,f,p,q,r,g,s int32
var t,h int32
c=0
i=m.G0
b=i-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
k=Fn11538(m,j,8527539,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(d-4128))
if n==0{goto c
}
f=d-4100
p=Fn37997(m,f)
a=m.M
q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
g=Fn9274(m,f,p,q,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=g
t= *_i32(a,uint32(g)+4)
if t&64!=0{goto d
}
h=262
e: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+16
return
a:return
c:e=0
Fn13876(m,e,9022530,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:h=6
goto e
}
func Fn8203(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,d,c,j,e,k,f,g,l,n,o,b,p,q,r int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
d=l0+16
c= *_i32(a,uint32(d))
j= *_i32(a,uint32(c-4128))
if j==0{goto c
}
f=c-4096
g= *_i32(a,uint32(f))
if g==0{goto d
}
b=g
e: *_i32(a,uint32(l1))=b
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto f
}
q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=q+1
*_i32(a,uint32(l1)+8)=262
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:e=0
Fn13876(m,e,9022530,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
g: *_i32(a,uint32(l1)+8)=6
r= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=r
return
d:l=Fn8172(m,d,c-4168)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto g
}
o= *_i32(a,uint32(f))
b=o
goto e
f: *_i32(a,uint32(l1)+8)=6
return
}
func Fn8223(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,b,o,p,q,r,d,f,g,h,s,e,i int32
var t,c,u int32
var v int64
_=q
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-24))
b= *_i32(a,uint32(n)+4)
if b!=0{goto c
}
d:p= *(*int32)(unsafe.Add(a,_consts[61]))
q=Fn11970(m,p,8908336,0)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
e:return
f:d=b+8
f= *_i32(a,uint32(b)+16)
if f&65280==0{c=d
goto a
}
if f&255==10{goto g
}
e=d
h:i= *_i32(a,uint32(e))
t= *_i32(a,uint32(i))
*_i32(a,uint32(i))=t+1
c=e
a:v= *_i64(a,uint32(c))
u= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=v
return
c:o=int32(*_u8(a,uint32(b)+16))
if o!=0{goto f
}
goto d
g:g= *_i32(a,uint32(d))
h=g+8
s=int32(*_u8(a,uint32(g)+17))
if s==0{c=h
goto a
}
e=h
goto h
}
func Fn8224(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,b,o,p,q,r,d,f,g,h,s,e,i int32
var t,c,u int32
var v int64
_=q
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-24))
b= *_i32(a,uint32(n))
if b!=0{goto c
}
d:p= *(*int32)(unsafe.Add(a,_consts[61]))
q=Fn11970(m,p,8908336,0)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
e:return
f:d=b+8
f= *_i32(a,uint32(b)+16)
if f&65280==0{c=d
goto a
}
if f&255==10{goto g
}
e=d
h:i= *_i32(a,uint32(e))
t= *_i32(a,uint32(i))
*_i32(a,uint32(i))=t+1
c=e
a:v= *_i64(a,uint32(c))
u= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=v
return
c:o=int32(*_u8(a,uint32(b)+16))
if o!=0{goto f
}
goto d
g:g= *_i32(a,uint32(d))
h=g+8
s=int32(*_u8(a,uint32(g)+17))
if s==0{c=h
goto a
}
e=h
goto h
}
func Fn8239(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,b,l,d,e,f,n,g,o,p,q,h,i,c,r int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(b-12))
d= *_i32(a,uint32(b-24))
e=b-20
f= *_i32(a,uint32(e))
if f==0{goto a
}
n= *_i32(a,uint32(f)+20)
g=n-1
*_i32(a,uint32(f)+20)=g
if g!=0{goto a
}
o= *_i32(a,uint32(e))
Fn11415(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
a:if l&2!=0{goto d
}
h=0
i=d
e: *_i32(a,uint32(b-16))=h
c= *_i32(a,uint32(i))
*_i32(a,uint32(e))=c
if c!=0{goto f
}
g:return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
c:return
d:q= *_i32(a,uint32(d)+8)
h=q-1
i=d+4
goto e
f:r= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=r+1
goto g
}
func Fn8267(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,f,c,l,n,o,p,q,g,d int32
var r,s,e,t int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8391991,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto d
}
e:m.G0=b+16
return
a:return
d:f= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b)+12)
l=int32(*_u8(a,uint32(c)+8))
if l==4{goto f
}
s=Fn8268(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[38]))
if o==0{e=s
goto b
}
d=2
c: *_i32(a,uint32(l1)+8)=d
goto e
b:t= *_i64(a,uint32(f-32))
if uint64(t)<=uint64(e){d=2
goto c
}
p= *_i32(a,uint32(f-24))
q=int32(*_u8(a,uint32(p+base.I32_wrap_i64(e)<<4)+8))
if q==1{goto g
}
g=3
h:d=g
goto c
f:r= *_i64(a,uint32(c))
e=r
goto b
g:g=2
goto h
}
func Fn8357(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,e,f,g,p,q,h,c,i,j,k,r,d,l,s int32
var b,t int32
var u int64
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-88))
if f==0{goto c
}
q= *_i32(a,uint32(e-84))
h=f+q*40
c=h+8
i= *_i32(a,uint32(h)+16)
if i&65280==0{b=c
goto a
}
if i&255==10{goto d
}
d=c
e:l= *_i32(a,uint32(d))
s= *_i32(a,uint32(l))
*_i32(a,uint32(l))=s+1
b=d
a:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
f:return
c:g=0
Fn13876(m,g,9057933,g)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
return
d:j= *_i32(a,uint32(c))
k=j+8
r=int32(*_u8(a,uint32(j)+17))
if r==0{b=k
goto a
}
d=k
goto e
}
func Fn8366(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,e,c,f,n,g,o,d,p,q int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
k=Fn11538(m,j,9223099,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!= -1{goto c
}
d:m.G0=b+16
return
b:return
c:e=i-8
c= *_i32(a,uint32(e))
f= *_i32(a,uint32(c)+4)
if f&64!=0{goto a
}
n= *_i32(a,uint32(c))
g=n-1
*_i32(a,uint32(c))=g
if g!=0{goto a
}
if f&128!=0{goto e
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:d= *_i32(a,uint32(b)+12)
p=int32(*_u8(a,uint32(d)+4))
if p&64==0{goto f
}
g: *_i32(a,uint32(e))=d
goto d
e:Fn38023(m,c)
a=m.M
goto a
f:q= *_i32(a,uint32(d))
*_i32(a,uint32(d))=q+1
goto g
}
func Fn8426(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,o,f,p,g,q,d,h,i,j,r,e,k,s int32
var b,t int32
var u int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(c-56))
if o== -1{goto c
}
g=c-24
q=int32(*_u8(a,uint32(g)))
if q!=0{goto d
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
e:return
c:f=0
Fn13876(m,f,9057933,f)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
return
d:d=c-32
h= *_i32(a,uint32(g))
if h&65280==0{b=d
goto a
}
if h&255==10{goto f
}
e=d
g:k= *_i32(a,uint32(e))
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+1
b=e
a:u= *_i64(a,uint32(b))
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=u
return
f:i= *_i32(a,uint32(d))
j=i+8
r=int32(*_u8(a,uint32(i)+17))
if r==0{b=j
goto a
}
e=j
goto g
}
func Fn8443(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,n,b,o,d,p,e,f,c,q,r,s,t int32
var u,g,v,w,x,h,y,z int32
var A int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+28)
if l!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(b-56))
if o== -1{goto f
}
e=b-128
f=b-104
c= *_i32(a,uint32(f))
if c==0{goto c
}
q= *_i32(a,uint32(c)+64)
r= *_i32(a,uint32(q)+4)
s=m.T0[r].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
Fn8376(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g= *_i32(a,uint32(f))
v= *_i32(a,uint32(g)+64)
w= *_i32(a,uint32(v)+16)
m.T0[w].(func(*base.Module,int32))(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=b+ -64
A= *_i64(a,uint32(h))
*_i64(a,uint32(h))=A+1
c:Fn8440(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:z=m.G0
m.G0=z+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
f:d=0
Fn13876(m,d,9057933,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn8736(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,f,g,h,o,i,p,q,j,r,b,k,l int32
var s int32
c= *_i32(a,uint32(l0)+28)
if uint32(c-3)<=4294967293{goto d
}
e=l0+48
if c==1{goto b
}
f=int32(*_u8(a,uint32(l0)+72))
if f==3{goto e
}
if f==2{goto b
}
g=l0- -64
h=Fn11523(m,g,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
switch h{case 0:goto b
default:case 2:b=h
k=9
l=g
goto c
}
e:i=Fn13853(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1))=i
q= *_i32(a,uint32(i)+4)
if q&64!=0{goto f
}
j=262
g: *_i32(a,uint32(l1)+8)=j
return
c:Fn11503(m,k,b,0,b,l)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
d:d=1
Fn11502(m,d,2)
a=m.M
n=m.ExcPending
if n==0{b=0
k=d
l=0
goto c
}
a:return
b:Fn13856(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
f:j=6
goto g
}
func Fn9020(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,d,e,f,n,c,o,g,p,q,h,i,j,k,r int32
var s,t,u,v,w int32
var x int64
_=s
l=m.G0
b=l-16
m.G0=b
*_i64(a,uint32(b)+8)=4294967295
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto c
}
if d==0{goto b
}
c=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==4{goto d
}
g=1
p=Fn11526(m,c,b+8,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
h=g
i=9
j=c
e:k=0
Fn11503(m,i,h,k,k,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f:m.G0=b+16
return
b:s=Fn10972(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+8)
Fn9011(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn10966(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto f
c:e=1
f=0
Fn11502(m,f,e)
a=m.M
n=m.ExcPending
if n==0{h=f
i=e
j=0
goto e
}
a:return
d:x= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=x
goto b
}
func Fn9160(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,g,h,i,j,k,d,l,e,n,o,a int32
var f int64
b= -1
g= *(*int32)(unsafe.Add(c,uint32(l1)+16))
if g!=60{a=b
goto a
}
h=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+20)))
if h!=36{a=b
goto a
}
i=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+21)))
if i!=50{a=b
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+22)))
if j!=121{a=b
goto a
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+23)))
if k!=36{a=b
goto a
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+24)))
if 9<uint32((d-48)&255){a=b
goto a
}
l=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+25)))
e=l-48
if 9<uint32(e&255){a=b
goto a
}
n=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+26)))
if n!=36{a=b
goto a
}
f=base.I64_extend_i32_u(e)&255+base.I64_extend_i32_u(d*10+32)&254
if 27<uint64(f-4){a=b
goto a
}
Fn11550(m,l0,8455750,4,f)
c=m.M
o=m.ExcPending
if o!=0{goto b
}
a=0
a:return a
b:return 0
}
func Fn9217(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,g,n,h,i,b,o,j,p,c,d,e,f,q,r,k int32
var s,t,u,v int32
l= *_i32(a,uint32(l0)+28)
if l!=2{goto c
}
i=l0+48
b=9
o=int32(*_u8(a,uint32(l0)+56))
if o!=b{goto d
}
j=l0- -64
p=int32(*_u8(a,uint32(l0)+72))
if p==7{goto e
}
c=2
d=j
e=b
f=6
b:Fn11503(m,e,c,0,f,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:r= *_i32(a,uint32(j))
k=Fn9214(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k==0{goto f
}
u=Fn9216(m,k,r)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!= -1{goto g
}
h:return
c:g=2
Fn11502(m,g,g)
a=m.M
n=m.ExcPending
if n==0{h=0
c=h
d=0
e=1
f=h
goto b
}
a:return
d:c=1
d=i
e=b
f=14
goto b
f:Fn11510(m,1,8448226,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
g: *_i32(a,uint32(l1)+8)=3
goto h
}
func Fn9218(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,g,n,h,i,b,o,j,p,c,d,e,f,q,r,k int32
var s,t,u,v int32
l= *_i32(a,uint32(l0)+28)
if l!=2{goto c
}
i=l0+48
b=9
o=int32(*_u8(a,uint32(l0)+56))
if o!=b{goto d
}
j=l0- -64
p=int32(*_u8(a,uint32(l0)+72))
if p==7{goto e
}
c=2
d=j
e=b
f=6
b:Fn11503(m,e,c,0,f,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:r= *_i32(a,uint32(j))
k=Fn9214(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if k==0{goto f
}
u=Fn9219(m,k,r)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!= -1{goto g
}
h:return
c:g=2
Fn11502(m,g,g)
a=m.M
n=m.ExcPending
if n==0{h=0
c=h
d=0
e=1
f=h
goto b
}
a:return
d:c=1
d=i
e=b
f=14
goto b
f:Fn11510(m,1,8448226,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
g: *_i32(a,uint32(l1)+8)=3
goto h
}
func Fn9221(m*base.Module,l0 int32){a:=m.M
var b,c,h,e,i,j,k,l,d,n,f,o,p,q,r,s int32
var g int64
b= *_i32(a,uint32(l0)+8)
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
r= *_i32(a,uint32(l0)+8)
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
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
func Fn9304(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,p,f,q,b,r,s,g,h,t,i,j,k,l,u int32
var c,n,o,v int32
var w int64
d=0
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
b=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==6{goto d
}
g=1
h=Fn11520(m,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{c=h
goto b
}
i=b
j=9
k=g
l=4
e:Fn11503(m,j,k,0,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:n= *_i32(a,uint32(c)+16)
if n!=1{goto f
}
g:w=int64(*_u8(a,uint32(c)+20))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=w
return
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
l=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
c=s
goto b
f:if n!=0{goto h
}
o=9043824
i:Fn10898(m,0,8192,o,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto g
h:o=9083963
goto i
}
func Fn9323(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,p,f,q,b,r,s,g,h,t,i,j,k,l,u int32
var c,v,w,n,x,y,o int32
d=0
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
b=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==6{goto d
}
g=1
h=Fn11520(m,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{c=h
goto b
}
i=b
j=9
k=g
l=4
e:Fn11503(m,j,k,0,l,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:v= *_i32(a,uint32(c)+16)
if v==0{goto f
}
n=Fn9324(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1))=n
y= *_i32(a,uint32(n)+4)
if y&64!=0{goto g
}
o=262
h: *_i32(a,uint32(l1)+8)=o
return
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{i=d
j=e
k=d
l=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
c=s
goto b
f: *_i32(a,uint32(l1)+8)=6
w= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l1))=w
return
g:o=6
goto h
}
func Fn9432(m*base.Module)int32{a:=m.M
var i,d,b,j,e,k,l,f,g,h int32
var c,n int64
i= *(*int32)(unsafe.Add(a,_consts[62]))
if i==0{goto a
}
b:b=Fn11454(m,4136)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+4)=c
*_i64(a,uint32(b)+12)=c
e=0
*_i32(a,uint32(b)+56)=e
*_i64(a,uint32(b)+48)=c
*_u8(a,uint32(b)+40)=uint8(e)
*_i32(a,uint32(b))=b+48
n= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+32)=n
k= *(*int32)(unsafe.Add(a,_consts[62]))
if k!=0{h=b
goto d
}
*(*int32)(unsafe.Add(a,_consts[64]))=b
f=b
g=1
e: *(*int32)(unsafe.Add(a,_consts[63]))=g
h=f
d:return h
f:l= *(*int32)(unsafe.Add(a,_consts[64]))
f=l
g=d+1
goto e
a:d= *(*int32)(unsafe.Add(a,_consts[63]))
if d!=0{goto f
}
goto b
c:return 0
}
func Fn9542(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,e,b,h,i,j,f,k,l,n,o,p,c,q,r,s int32
var d int32
g=m.G0
e=16
b=g-e
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{f=l0+e
}else{f=0
}
k=Fn11539(m,h,f,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k==0{n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-4))
c= *_i32(a,uint32(p))
if c==0{d= -28
}else{q= *_i32(a,uint32(c)+uint32(_consts[67]))
if q!=0{d=2
}else{r= *_i32(a,uint32(c)+uint32(_consts[68]))
if r!=0{d=1
}else{s= *_i32(a,uint32(c)+uint32(_consts[69]))
d=base.B2i32(s!=0)
}
}
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
}else{}
m.G0=b+16
return
}
func Fn9628(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,c,l,e,n,o,d,p,q,r,s int32
var t,u,v,w,x,f int32
_=v
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(c-4))
e=0
n= *_i32(a,uint32(c-8))
o= *_i32(a,uint32(n)+12)
d=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,l,e,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto e
}
*_i32(a,uint32(l1))=d
x= *_i32(a,uint32(d)+4)
if x&64!=0{goto f
}
f=262
g: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
e:q= *(*int32)(unsafe.Add(a,_consts[70]))
if q!=0{goto h
}
s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
u= *(*int32)(unsafe.Add(a,_consts[71]))
v=Fn11991(m,u,0,8850072,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
h:Fn11491(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:f=6
goto g
}
func Fn9629(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,c,k,l,n,d,o,p,q,r,s int32
var t,u,v,w,e int32
_=u
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(c-4))
l= *_i32(a,uint32(c-8))
n= *_i32(a,uint32(l)+12)
d=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,k,2,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto e
}
*_i32(a,uint32(l1))=d
w= *_i32(a,uint32(d)+4)
if w&64!=0{goto f
}
e=262
g: *_i32(a,uint32(l1)+8)=e
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[70]))
if p!=0{goto h
}
r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
t= *(*int32)(unsafe.Add(a,_consts[71]))
u=Fn11991(m,t,0,8850072,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
h:Fn11491(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:e=6
goto g
}
func Fn9641(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,c,k,l,n,d,o,p,q,r,s int32
var t,u,v,w,e int32
_=u
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(c-4))
l= *_i32(a,uint32(c-8))
n= *_i32(a,uint32(l)+12)
d=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,k,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto e
}
*_i32(a,uint32(l1))=d
w= *_i32(a,uint32(d)+4)
if w&64!=0{goto f
}
e=262
g: *_i32(a,uint32(l1)+8)=e
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[70]))
if p!=0{goto h
}
r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
t= *(*int32)(unsafe.Add(a,_consts[71]))
u=Fn11991(m,t,0,8850072,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
h:Fn11491(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:e=6
goto g
}
func Fn9675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,c,h,i,d,j,k,e,l,n,f,o,p,q,r int32
var s,t,u,v int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(h)+12)
d=m.T0[i].(func(*base.Module,int32)int32)(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
k= *_i32(a,uint32(c-8))
e= *_i32(a,uint32(k+l2<<3+24))
if e==0{goto c
}
*_i32(a,uint32(b)+8)=0
s= *_i32(a,uint32(d-4))
t=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,s,l3,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto b
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
a:return
c:l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l)+4)
f=20
o= *(*int32)(unsafe.Add(a,_consts[9]))
p=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
q= *_i32(a,uint32(o+p))
Fn12053(m,n+f,q+f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn9678(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,i,d,e,j,k,l,b,n,o,p,q,r,s int32
var t,u,v,w,x,f int32
_,_,_=o,r,w
g=int32(*_u8(a,uint32(l1)+8))
if g==1{goto c
}
d= *_i32(a,uint32(l1))
e=d+20
j= *_i32(a,uint32(d)+16)
k=Fn9808(m,l0,e,e+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
d:switch b{case 0:f=b
goto e
case 1:goto f
default:case 12:goto g
}
t= *(*int32)(unsafe.Add(a,_consts[70]))
if t!=0{goto h
}
v= *(*int32)(unsafe.Add(a,_consts[71]))
w=Fn11970(m,v,8701541,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:f= -1
e:return f
f:q= *(*int32)(unsafe.Add(a,_consts[73]))
r=Fn11970(m,q,9057240,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:n= *(*int32)(unsafe.Add(a,_consts[73]))
o=Fn11970(m,n,8455531,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:c=0
h=Fn9808(m,l0,c,c)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
h:Fn11491(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn9786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{e:=m.M
var a,f,c,g,b,d int32
if uint32(l1)<uint32(l2){goto b
}
c:d=l2
d:return d
b:a=l1
e:f=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
switch f-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto f
default:d=a
goto d
case 14,30:goto g
}
h:goto c
a:if uint32(b)<uint32(l2){a=b
goto e
}
goto h
g:b=a+1
goto a
f:c=Fn9785(m,l0,a,l2,l3)
e=m.M
g=m.ExcPending
if g!=0{goto i
}
if c!=0{b=c
goto a
}
return 0
i:return 0
}
func Fn9823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,h,e,i,d,j,k,l,n,c,f,g int32
if l1==0{goto c
}
b=l1+20
h=Fn37990(m,b,8497425)
a=m.M
if h==0{c=1
goto a
}
e=2
i=Fn37990(m,b,8578816)
a=m.M
if i==0{c=e
goto a
}
d=int32(*_u8(a,uint32(b)))
if d==0{goto d
}
if d!=110{goto e
}
k=int32(*_u8(a,uint32(b)+1))
if k!=111{goto b
}
l=int32(*_u8(a,uint32(b)+2))
if l==0{c=3
goto a
}
b:n=Fn37990(m,b,8667964)
a=m.M
if n!=0{f=0
goto f
}
c=4
a: *(*int32)(unsafe.Add(a,_consts[74]))=c
f=1
f:if f!=0{goto g
}
g= -1
h:return g
c:return-1
d:c=3
goto a
e:if d!=49{goto b
}
j=int32(*_u8(a,uint32(b)+1))
if j!=0{goto b
}
c=e
goto a
g:g=0
goto h
}
func Fn9925(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,b,c,n,d,e,f,g,o,p,q,h,r int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+12)
if l==0{goto a
}
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l0))
if n==b{goto d
}
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+8)=c
e=d
e:if c!=0{goto f
}
f=l0
g: *_i32(a,uint32(f)+4)=e
g= *_i32(a,uint32(l0)+8)
if g!=0{goto h
}
i:Fn38023(m,b)
a=m.M
q= *_i32(a,uint32(l0)+12)
h=q-1
*_i32(a,uint32(l0)+12)=h
if h!=0{goto c
}
a:r=m.G0
m.G0=r+32
return
b:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0))=c
e=0
goto e
f:f=c
goto g
h:o= *_i32(a,uint32(b))
m.T0[g].(func(*base.Module,int32,int32))(m,l1,o)
a=m.M
p=m.ExcPending
if p==0{goto i
}
return
}
func Fn10081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,p,E,b,q,c,F,l,r,s,d,G,n,t,u,e int32
var H,o,v,h,I,w,f,i,J,x,K,L,N,O,y,z int32
var A,P,Q,j,R,B,S,T,k,C int32
var D int64
g= *(*int32)(unsafe.Add(a,_consts[75]))
if l1==0{k=g
goto a
}
p=1
if uint32(p)<uint32(g-p){k=g
goto a
}
E=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if E&1==0{k=g
goto a
}
b=Fn38022(m,24)
a=m.M
D=0
*_i64(a,uint32(b)+4)=D
*_i32(a,uint32(b))=8783558
*_i64(a,uint32(b)+12)=D
*_i32(a,uint32(b)+20)=0
q=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8565601
F=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(c)+16)=q
*_i32(a,uint32(c)+12)=q
*_i32(a,uint32(c)+8)=F
l=b+8
e:r= *_i32(a,uint32(l))
if r!=0{l=r+12
goto e
}
*_i32(a,uint32(l))=c
s=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=12
*_i32(a,uint32(d))=8835609
G=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(d)+16)=s
*_i32(a,uint32(d)+12)=s
*_i32(a,uint32(d)+8)=G
n=b+8
f:t= *_i32(a,uint32(n))
if t!=0{n=t+12
goto f
}
*_i32(a,uint32(n))=d
u=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8922776
H=Fn9952(m,8453718,6)
a=m.M
*_i32(a,uint32(e)+16)=u
*_i32(a,uint32(e)+12)=u
*_i32(a,uint32(e)+8)=H
o=b+8
g:v= *_i32(a,uint32(o))
if v!=0{o=v+12
goto g
}
*_i32(a,uint32(o))=e
h=Fn38022(m,l1+1)
a=m.M
if h!=0{goto h
}
i:w=1
f=Fn38022(m,16)
a=m.M
*_i32(a,uint32(f)+8)=w
*_i32(a,uint32(f)+4)=w
i= *_i32(a,uint32(b)+4)
if i!=0{goto j
}
k: *_i32(a,uint32(f)+12)=l1
*_i32(a,uint32(f))=h
*_i32(a,uint32(b)+4)=f
Fn10068(m,28082012,b)
a=m.M
K=m.ExcPending
if K!=0{goto l
}
L=m.G0
N=m.G4
if L-N<65536{goto m
}
O=m.G0
m.G0=O-32
y= *_i32(a,uint32(b)+16)
if y!=0{goto n
}
o:z= *_i32(a,uint32(b)+12)
if z!=0{goto p
}
q:A= *_i32(a,uint32(b)+8)
if A!=0{goto r
}
s:P= *_i32(a,uint32(b)+20)
if P!=0{goto t
}
u:j= *_i32(a,uint32(b)+4)
if j!=0{goto v
}
w:Fn38023(m,b)
a=m.M
S=m.G0
m.G0=S+32
T= *(*int32)(unsafe.Add(a,_consts[75]))
k=T
a:if 1<uint32(k){goto x
}
C=0
y:return C
h:if l1==0{goto b
}
if l1==0{goto b
}
base.MemoryCopy(m,h,l0,l1)
b:I=0
*_u8(a,uint32(l1+h))=uint8(I)
goto i
j:J= *_i32(a,uint32(i)+4)
if J==0{goto c
}
x= *_i32(a,uint32(i))
if x==0{goto c
}
Fn38023(m,x)
a=m.M
c:Fn38023(m,i)
a=m.M
goto k
l:return 0
m:base.Wasm_trap_unreachable()
for{}
n:Fn9997(m,y)
a=m.M
goto o
p:Fn9997(m,z)
a=m.M
goto q
r:Fn9998(m,A)
a=m.M
goto s
t:Q= *_i32(a,uint32(b))
Fn38023(m,Q)
a=m.M
goto u
v:R= *_i32(a,uint32(j)+4)
if R==0{goto d
}
B= *_i32(a,uint32(j))
if B==0{goto d
}
Fn38023(m,B)
a=m.M
d:Fn38023(m,j)
a=m.M
goto w
x:C= -1
goto y
}
func Fn10229(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,f,b,g,h,i,j,k,l,n,d,o,p,q,r int32
var s,t int32
var u int64
e=int32(*_u8(a,uint32(l0)+240))
if e==0{goto b
}
c= *_i32(a,uint32(l0)+232)
f=int32(*_u8(a,uint32(c)+16))
if f!=7{goto b
}
b= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(b))
if uint32(g)<2{goto c
}
h=Fn13279(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=h
j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{goto c
}
k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k-1
c:l= *_i32(a,uint32(l0)+232)
n= *_i32(a,uint32(l)+8)
d=Fn13290(m,n,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(d)+8))
if p==1{goto d
}
e:u=int64(*_i32(a,uint32(l0)+256))
Fn11565(m,d,u)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+256)
*_i32(a,uint32(l0)+256)=t+1
b:return
a:return
d:q=Fn13254(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=q
goto e
}
func Fn10349(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,k,l,n,o,d,e,p,q,r,s int32
var f int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if i==8{goto c
}
c=0
d:k=Fn11539(m,h,c,8603560,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(n))
d= *_i32(a,uint32(o-8))
if d==0{goto e
}
q= *_i32(a,uint32(b)+28)
r=Fn16099(m,d,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
f=3
g: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+32
return
c:c=l0+16
goto d
a:return
e:e=0
Fn13876(m,e,8520852,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
f:f=2
goto g
}
func Fn10385(m*base.Module,l0 int32)int32{a:=m.M
var S,T,b,U,l,V,p,h,n,W,q,X,Y,r,i,s int32
var Z,e,f,t,aa,o,u,v,ab,w,ac,x,y,z,j,A int32
var k,B,C,D,E,F,G,c,d,H,I,J,K,L,N,O int32
var P,ad,ae,Q,R int32
var g,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int64
S= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4+104)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
g=0
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+24)=44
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
X= *(*int32)(unsafe.Add(a,_consts[17]))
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
h:ah= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=ah
ai= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ai
H=24
aj= *_i64(a,uint32(d+H))
*_i64(a,uint32(c+H))=aj
I=16
ak= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ak
J=40
al= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=al
K=32
am= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=am
L=48
an= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=an
N=56
ao= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=ao
O= -64
P=d-O
if P!=s{c=c-O
d=P
goto h
}
a:ad=Fn13254(m)
a=m.M
ae=m.ExcPending
if ae==0{*_i32(a,uint32(b)+4)=ad
Q=b+32
*_i32(a,uint32(Q)+8)=0
*_i64(a,uint32(Q))=0
R=4
*_i32(a,uint32(b)+128)=R
*_i32(a,uint32(b)+144)=R
ap=int64(*(*int32)(unsafe.Add(a,_consts[78])))
*_i64(a,uint32(b)+120)=ap
aq=int64(*(*int32)(unsafe.Add(a,_consts[79])))
*_i64(a,uint32(b)+136)=aq
return l
}
b:return 0
c:r=l0+32
goto d
e:e=n
f=i
i:t=4
aa= *_i32(a,uint32(f+t))
o= *_i32(a,uint32(f))
u=8
v= *_i32(a,uint32(f+u))
*_i32(a,uint32(e+u))=v
*_i32(a,uint32(e+t))=aa
*_i32(a,uint32(e))=o
if v&65280!=0{goto j
}
k:w=12
ac= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=ac
x=16
y=f+x
if y!=s{e=e+x
f=y
goto i
}
goto a
j:ab= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ab+1
goto k
f:j=n
A=z
k=i
l:af= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=af
ag= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ag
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
func Fn10396(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,d,e,i,j,k,l,c,n,o,p,q,r int32
var f int64
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=0
h= *_i32(a,uint32(l0)+16)
d=h-56
e= *_i32(a,uint32(d))
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
j=Fn11538(m,i,8690233,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto b
}
c:m.G0=b+32
return
a:return
b:l= *_i32(a,uint32(b)+28)
c=Fn10394(m,l0+16,d,e,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto d
}
f= -1
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto c
d:o= *_i32(a,uint32(b)+20)
p=Fn37110(m,o,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn15366(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=base.I64_extend_i32_s(p)
goto e
}
func Fn10444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,c,j,e,k,l,n,o,p,q,d,r,s int32
var f int32
g=m.G0
b=g-16
m.G0=b
h=Fn37997(m,l0)
a=m.M
i= *(*int32)(unsafe.Add(a,_consts[80]))
c=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,h,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
e=Fn13284(m,28085840,c,b)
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
f=s-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn38023(m,c)
a=m.M
b:m.G0=b+16
return
a:return
c:l=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if l&128!=0{goto e
}
p=Fn11435(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
f: *_i32(a,uint32(e))=d
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=l1
goto d
e:n=Fn11413(m,12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
goto f
}
func Fn10504(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,c,d,n,o,e,p,q,r,f int32
var g int64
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
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+16
return
a:return
e:o=int32(*_u8(a,uint32(c)+14))
if o==1{goto f
}
g= *_i64(a,uint32(b)+8)
if g<0{goto g
}
q=Fn37376(m,d,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto h
}
f=3
i: *_i32(a,uint32(l1)+8)=f
goto b
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f:e=0
Fn13876(m,e,9049254,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:f=2
goto i
}
func Fn10508(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,c,d,n,o,e,p,q,r,f int32
var g int64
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
if g<0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l-32))
if c!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:o=int32(*_u8(a,uint32(c)+14))
if o==1{goto g
}
q=Fn37521(m,d,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto h
}
f=3
i: *_i32(a,uint32(l1)+8)=f
goto b
d:d= *_i32(a,uint32(c))
if d!=0{goto f
}
goto e
g:e=0
Fn13876(m,e,9049254,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
h:f=2
goto i
}
func Fn10525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,d,g,j,b,f,k,l,n,o,p,q,h,r,s int32
var t,e int32
var u int64
i=m.G0
c=i-16
m.G0=c
d= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(d)+4)
if g==0{goto c
}
u=Fn37425(m,g,l1,base.I64_extend_i32_u(l2))
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=base.I32_wrap_i64(u)
if b<0{goto d
}
if l2<=b{goto e
}
h=0
f:if h==0{goto g
}
t= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=t+b
e=b
b:m.G0=c+16
return e
c:e=0
goto b
a:return 0
d:f= *_i32(a,uint32(d)+4)
k=int32(*_u16(a,uint32(l0)+80))
l=k|8
*_u16(a,uint32(l0)+80)=uint16(l)
n=Fn37402(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c))=n
Fn10898(m,0,2,8623502,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(f)+8)
Fn38023(m,q)
a=m.M
*_i32(a,uint32(f)+8)=0
e= -1
goto b
e:h=b
goto f
g:r=int32(*_u16(a,uint32(l0)+80))
s=r|8
*_u16(a,uint32(l0)+80)=uint16(s)
e=b
goto b
}
func Fn10557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,r,c,s,t int32
var u,v,w,x,d,e,y,z,A,B int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(b)+76)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l0)+136)
n= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(l0)+788)
p= *_i32(a,uint32(l0)+864)
q= *_i32(a,uint32(p)+180)
r= *_i32(a,uint32(b)+72)
c=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,2,j,k,0,l0+700,l,n,o,q,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto c
}
d=c
d:e= *_i32(a,uint32(l0)+88)
y= *_i32(a,uint32(e)+24)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=m.G0
m.G0=B+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+136)
v= *_i32(a,uint32(l0)+88)
w=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,t,4,0,2,1,u,v,l0+128)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
goto d
}
func Fn10558(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,k,c,l,n,o,p,q,r,d,s,t,e int32
var u,v,w,x,f,g,y,z,A,B int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(b)+76)
c=0
l= *_i32(a,uint32(l0)+136)
n= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(l0)+788)
p= *_i32(a,uint32(l0)+864)
q= *_i32(a,uint32(p)+180)
r= *_i32(a,uint32(b)+72)
d=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,14,c,c,1,l0+700,l,n,o,q,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d==0{goto c
}
f=d
d:g= *_i32(a,uint32(l0)+88)
y= *_i32(a,uint32(g)+24)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=m.G0
m.G0=B+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:t= *_i32(a,uint32(l0)+8)
e=1
u= *_i32(a,uint32(l0)+136)
v= *_i32(a,uint32(l0)+88)
w=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,t,4,e,14,e,u,v,l0+128)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto d
}
func Fn10578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bF,bG,bH,f,w,al,aQ,am,aR,J,aS,an,ao,K,aT,aU int32
var ap,aV,L,aW,g,b,h,x,bI,N,O,aq,ar,aX,as,aY int32
var aZ,at,y,z,A,n,o,p,P,Q,a0,a1,au,a2,a3,a4 int32
var R,S,bJ,bK,av,a5,a6,aw,a7,T,a8,a9,ax,ba,U,bb int32
var ay,az,bc,V,bd,be,i,c,j,B,bL,W,X,aA,aB,bf int32
var aC,bg,bh,aD,C,D,E,q,r,s,Y,Z,bi,bj,aE,bk int32
var bl,bm,aa,ab,bM,bN,d,aF,bn,bo,aG,bp,ac,bq,br,aH int32
var aI,ad,bs,aJ,aK,bt,ae,bu,bv,k,e,l,F,bO,af,ag int32
var aL,aM,bw,aN,bx,by,aO,G,H,I,t,u,v,ah,ai,bz int32
var bA,aP,bB,bC,bD,aj,ak,bP,bQ,bR,bE,bS,bT,bU,bV,bW int32
_,_,_=bK,bN,bQ
bF=m.G0
bG=m.G4
if bF-bG<65536{goto o
}
bH=m.G0
f=bH-16
m.G0=f
if l1!=0{goto p
}
bU= *_i32(a,uint32(l0)+556)
bV= *_i32(a,uint32(bU))
m.T0[bV].(func(*base.Module,int32))(m,l0)
a=m.M
bW=m.ExcPending
if bW!=0{goto g
}
n:m.G0=f+16
return
o:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(l0)+520)=l1
*_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
w=l0+513
al=5
if(w^l2)&3!=0{goto q
}
if l2&3==0{goto r
}
aQ=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(w))=uint8(aQ)
if aQ==0{goto s
}
am=l0+514
aR=4
J=l2+1
if J&3==0{g=am
b=J
h=aR
x=1
goto d
}
aS=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(am))=uint8(aS)
if aS==0{n=am
o=J
p=aR
goto a
}
an=l0+515
ao=3
K=l2+2
if K&ao==0{g=an
b=K
h=ao
x=1
goto d
}
aT=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(an))=uint8(aT)
if aT==0{n=an
o=K
p=ao
goto a
}
aU=3
ap=l0+516
aV=2
L=l2+aU
if L&aU==0{g=ap
b=L
h=aV
x=1
goto d
}
aW=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(ap))=uint8(aW)
if aW==0{n=ap
o=L
p=aV
goto a
}
g=l0+517
b=l2+4
h=1
x=1
d:if x==0{R=g
S=b
goto h
}
bI=int32(*_u8(a,uint32(b)))
if bI==0{y=g
z=b
A=h
goto i
}
if uint32(h)<4{y=g
z=b
A=h
goto i
}
N=g
O=b
aq=h
t:ar= *_i32(a,uint32(O))
aX= -2139062144
if(16843008-ar|ar)&aX!=aX{n=N
o=O
p=aq
goto a
}
*_i32(a,uint32(N))=ar
as=4
aY=N+as
aZ=O+as
at=aq-as
if 3<uint32(at){N=aY
O=aZ
aq=at
goto t
}
y=aY
z=aZ
A=at
i:if A==0{R=y
S=z
goto h
}
n=y
o=z
p=A
a:P=n
Q=o
a0=p
u:a1=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(a1)
if a1==0{R=P
S=Q
goto h
}
au=1
a2=P+au
a3=Q+au
a4=a0-au
if a4!=0{P=a2
Q=a3
a0=a4
goto u
}
R=a2
S=a3
h:bJ=0
*_u8(a,uint32(R))=uint8(bJ)
bK=Fn37997(m,S)
a=m.M
av=512
if(l0^l3)&3!=0{goto v
}
if l3&3==0{goto w
}
a5=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(l0))=uint8(a5)
if a5==0{goto x
}
a6=1
aw=l0+a6
a7=511
T=l3+a6
if T&3==0{i=aw
c=T
j=a7
B=1
goto e
}
a8=int32(*_u8(a,uint32(T)))
*_u8(a,uint32(aw))=uint8(a8)
if a8==0{q=aw
r=T
s=a7
goto b
}
a9=2
ax=l0+a9
ba=510
U=l3+a9
if U&3==0{i=ax
c=U
j=ba
B=1
goto e
}
bb=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(ax))=uint8(bb)
if bb==0{q=ax
r=U
s=ba
goto b
}
ay=3
az=l0+ay
bc=509
V=l3+ay
if V&ay==0{i=az
c=V
j=bc
B=1
goto e
}
bd=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(az))=uint8(bd)
if bd==0{q=az
r=V
s=bc
goto b
}
be=4
i=l0+be
c=l3+be
j=508
B=1
e:if B==0{aa=i
ab=c
goto j
}
bL=int32(*_u8(a,uint32(c)))
if bL==0{C=i
D=c
E=j
goto k
}
if uint32(j)<4{C=i
D=c
E=j
goto k
}
W=i
X=c
aA=j
y:aB= *_i32(a,uint32(X))
bf= -2139062144
if(16843008-aB|aB)&bf!=bf{q=W
r=X
s=aA
goto b
}
*_i32(a,uint32(W))=aB
aC=4
bg=W+aC
bh=X+aC
aD=aA-aC
if 3<uint32(aD){W=bg
X=bh
aA=aD
goto y
}
C=bg
D=bh
E=aD
k:if E==0{aa=C
ab=D
goto j
}
q=C
r=D
s=E
b:Y=q
Z=r
bi=s
z:bj=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(Y))=uint8(bj)
if bj==0{aa=Y
ab=Z
goto j
}
aE=1
bk=Y+aE
bl=Z+aE
bm=bi-aE
if bm!=0{Y=bk
Z=bl
bi=bm
goto z
}
aa=bk
ab=bl
j:bM=0
*_u8(a,uint32(aa))=uint8(bM)
bN=Fn37997(m,ab)
a=m.M
*_i32(a,uint32(f)+12)=l1
d=f|4
aF=5
if(d^l2)&3!=0{goto A
}
if l2&3==0{goto B
}
bn=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(d))=uint8(bn)
if bn==0{goto C
}
bo=1
aG=d+bo
bp=4
ac=l2+bo
if ac&3==0{k=aG
e=ac
l=bp
F=1
goto f
}
bq=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(aG))=uint8(bq)
if bq==0{t=aG
u=ac
v=bp
goto c
}
br=2
aH=d+br
aI=3
ad=l2+br
if ad&aI==0{k=aH
e=ad
l=aI
F=1
goto f
}
bs=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(aH))=uint8(bs)
if bs==0{t=aH
u=ad
v=aI
goto c
}
aJ=3
aK=d+aJ
bt=2
ae=l2+aJ
if ae&aJ==0{k=aK
e=ae
l=bt
F=1
goto f
}
bu=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(aK))=uint8(bu)
if bu==0{t=aK
u=ae
v=bt
goto c
}
bv=4
k=d+bv
e=l2+bv
l=1
F=1
f:if F==0{aj=k
ak=e
goto l
}
bO=int32(*_u8(a,uint32(e)))
if bO==0{G=k
H=e
I=l
goto m
}
if uint32(l)<4{G=k
H=e
I=l
goto m
}
af=k
ag=e
aL=l
D:aM= *_i32(a,uint32(ag))
bw= -2139062144
if(16843008-aM|aM)&bw!=bw{t=af
u=ag
v=aL
goto c
}
*_i32(a,uint32(af))=aM
aN=4
bx=af+aN
by=ag+aN
aO=aL-aN
if 3<uint32(aO){af=bx
ag=by
aL=aO
goto D
}
G=bx
H=by
I=aO
m:if I==0{aj=G
ak=H
goto l
}
t=G
u=H
v=I
c:ah=t
ai=u
bz=v
E:bA=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(ah))=uint8(bA)
if bA==0{aj=ah
ak=ai
goto l
}
aP=1
bB=ah+aP
bC=ai+aP
bD=bz-aP
if bD!=0{ah=bB
ai=bC
bz=bD
goto E
}
aj=bB
ak=bC
l:bP=0
*_u8(a,uint32(aj))=uint8(bP)
bQ=Fn37997(m,ak)
a=m.M
bR= *(*int32)(unsafe.Add(a,_consts[82]))
bE=m.T0[bR].(func(*base.Module,int32,int32)int32)(m,l3,1)
a=m.M
bS=m.ExcPending
if bS!=0{goto g
}
*_i32(a,uint32(f))=bE
if bE==0{goto n
}
Fn13516(m,l0+524,f)
a=m.M
bT=m.ExcPending
if bT!=0{goto g
}
goto n
q:y=w
z=l2
A=al
goto i
r:g=w
b=l2
h=al
x=1
goto d
s:n=w
o=l2
p=al
goto a
v:C=l0
D=l3
E=av
goto k
w:i=l0
c=l3
j=av
B=1
goto e
x:q=l0
r=l3
s=av
goto b
A:G=d
H=l2
I=aF
goto m
B:k=d
e=l2
l=aF
F=1
goto f
C:t=d
u=l2
v=aF
goto c
g:return
}
func Fn10759(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,b,j,e,k,l,n,o,f,p,q,r,s int32
var t,u,v,w,x,y,c,z int32
var A int64
_=n
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
d=1
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0))
if b==0{c=d
goto a
}
j= *_i32(a,uint32(b))
if j==0{c=d
goto a
}
e=0
A= *_i64(a,uint32(b)+8)
if A==0{c=e
goto a
}
e:k= *_i32(a,uint32(b)+24)
if k==3{goto f
}
g:f= *_i32(a,uint32(b)+28)
if f!=0{goto h
}
c:r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r)+24)
t=m.T0[s].(func(*base.Module,int32)int32)(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{c=e
goto a
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v)+28)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto e
}
c=e
a:z=m.G0
m.G0=z+32
return c
d:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(b)+656)
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(b)+24)=5
goto g
}
b:return 0
h:p= *_i32(a,uint32(f)+64)
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto c
goto c
}
func Fn10907(m*base.Module){a:=m.M
var b,d,h,e,i,c,f,j,g,k int32
b= *(*int32)(unsafe.Add(a,_consts[83]))
if b!=0{goto d
}
e:c= *(*int32)(unsafe.Add(a,_consts[84]))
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
a: *(*int32)(unsafe.Add(a,_consts[83]))=0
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
b: *(*int32)(unsafe.Add(a,_consts[84]))=0
goto g
i:Fn38023(m,c)
a=m.M
goto b
}
func Fn11063(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,q,d,h,i,j,r,k,s,l,t,u,e,f,g int32
var n,o,v,w,p int32
c=0
b= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l1)+16)
if b!=q{goto a
}
if b==0{goto b
}
if b!=1{goto c
}
g=c
n=c
d:o=20
v=int32(*_u8(a,uint32(l0+o+g)))
w=int32(*_u8(a,uint32(l1+o+g)))
p=n|(v^w)
e:return p
a:return-1
b:return 0
c:d=c
h=c
f:i=l0+d
j=20
r=int32(*_u8(a,uint32(i+j)))
k=l1+d
s=int32(*_u8(a,uint32(k+j)))
l=21
t=int32(*_u8(a,uint32(i+l)))
u=int32(*_u8(a,uint32(k+l)))
e=h|(r^s)|(t^u)
f=d+2
if b&-2!=f{d=f
h=e
goto f
}
if b&1==0{p=e
goto e
}
g=f
n=e
goto d
}
func Fn11362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,k,d,l,e,n,o,f,g,c,p,h,i int32
var q int64
j=m.G0
b=j-16
m.G0=b
k=int32(*_u8(a,uint32(l0)+5))
if k&32==0{goto a
}
d= *_i32(a,uint32(l0)+28)
if l3==0{goto b
}
c:q= *_i64(a,uint32(d-16))
*_i64(a,uint32(b)+8)=q
e=0
n=Fn11355(m,e,b+8,l1)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
g=base.B2i32(l1!=e)
c=n
e: *_u8(a,uint32(l2))=uint8(g)
p= *_i32(a,uint32(l0)+4)
if p&16781312==4096{goto f
}
i=c
g:m.G0=b+16
return i
a:f=0
*_i32(a,uint32(l1))=f
g=f
c= -520094722
goto e
b:l=int32(*_u8(a,uint32(d-9)))
if l&32!=0{goto a
}
goto c
d:return 0
f:h=0
*_u8(a,uint32(l2))=uint8(h)
*_i32(a,uint32(l1))=h
i=c|1024
goto g
}
func Fn11395(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,c,C,D,q,E,b,h,F,r,i,s,d,e,t int32
var G,H,u,j,v,k,f,l,g,I,w,J,K,x,y,z int32
var A int32
var B,L,N,n,O int64
_=L
o= *_i32(a,uint32(l0)+64)
if o!=0{goto e
}
f:return
e:p= *_i32(a,uint32(l0)+68)
c=p
g:C=int32(*_u8(a,uint32(c+24)))
if C!=61{goto b
}
D= *_i32(a,uint32(l1)+4)
q=D+160
E= *_i32(a,uint32(c+8))
b= *_i32(a,uint32(E))
B= *_i64(a,uint32(b)+8)
if B==0{goto h
}
n=B
i:h= *_i32(a,uint32(q)+16)
F= *_i32(a,uint32(q)+12)
r= *_i32(a,uint32(h+(F|base.I32_wrap_i64(n))<<2))
if r== -1{goto j
}
i=r+h
s= *_i32(a,uint32(i)+24)
if s==b{k=i
goto c
}
d=i
e=s
k:O= *_i64(a,uint32(d)+16)
if O!=n{goto a
}
if e==0{goto a
}
t= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(b)+16)
if t!=G{goto a
}
H=Fn37983(m,e+20,b+20,t)
a=m.M
if H==0{k=d
goto c
}
a:u= *_i32(a,uint32(d)+12)
if u== -1{goto l
}
j=u+h
v= *_i32(a,uint32(j)+24)
if v!=b{d=j
e=v
goto k
}
k=j
c:f=k
d:if f==0{goto b
}
l= *_i32(a,uint32(c+16))
g= *_i32(a,uint32(f))
I= *_i32(a,uint32(g)+44)
w=l+I+3
J=int32(*_u8(a,uint32(g)))
if J!=1{goto m
}
z=w
n: *_i32(a,uint32(c+4))=z<<4
b:A=c+28
if uint32(A)<uint32(p+o*28){c=A
goto g
}
goto f
h:L=Fn13772(m,b)
a=m.M
N= *_i64(a,uint32(b)+8)
n=N
goto i
j:f=0
goto d
l:f=0
goto d
m:K= *_i32(a,uint32(g)+60)
x= *_i32(a,uint32(g)+20)
if uint32(x)<uint32(l){goto o
}
y=l
p:z=K+w-y
goto n
o:y=x
goto p
}
func Fn11574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var h,c,b,i,d,e,f,j,k,l,n,o,p,g,q int32
_=l
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=l3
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
func Fn11591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,b,f,c,d,g,h,i,j,k,l int32
var n int64
e=m.G0
b=e-48
m.G0=b
f= *_i32(a,uint32(l2)+28)
c=f+l0*20
d= *_i32(a,uint32(c)+8)
if d&33554431==0{goto a
}
if l4&d!=0{goto a
}
*_i32(a,uint32(b)+44)=l4
*_i32(a,uint32(b)+40)=0
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l2)+8)
i= *_i32(a,uint32(c))
n= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+32)=n
j=Fn11835(m,b+32)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b+16))=j
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=l0+1
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=g
Fn13870(m,l3,9053051,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:m.G0=b+48
return
b:return
}
func Fn11620(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,c,d,k,g,e,l,h,i,n,f,o,p int32
_=o
j=m.G0
b=j-16
m.G0=b
c=Fn37997(m,l1)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto c
}
d:e=0
*_u8(a,uint32(c+g))=uint8(e)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
l= *(*int32)(unsafe.Add(a,_consts[85]))
h= *_i32(a,uint32(l)+32)
if h==e{f=e
goto a
}
i= *_i32(a,uint32(h)+12)
if i==0{f=e
goto a
}
n= *_i32(a,uint32(i)+4)
f=int32(uint32(n)>>31)
a:o=Fn11612(m,l0,b,f)
a=m.M
p=m.ExcPending
if p==0{m.G0=b+16
return
}
b:return
c:base.MemoryCopy(m,g,l1,c)
goto d
}
func Fn11647(m*base.Module,l0 int32)int32{a:=m.M
var d,g,e,h,i,f,b,j,c,k int32
var l,n,o int64
d= *(*int32)(unsafe.Add(a,_consts[86]))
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
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[86]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+48
c=b+16
e: *_i32(a,uint32(c))=67
k= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(c)+4)=k
l= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+24)=l
n= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+16)=n
o= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+8)=o
return c
a: *_i32(a,uint32(d))=e+32
c=e
goto e
b:f=h
goto c
d:return 0
}
func Fn11650(m*base.Module,l0 int64)int32{a:=m.M
var g,k int64
var l,d,h,e,i,j,f,b,n,c int32
g=l0
l= *(*int32)(unsafe.Add(a,_consts[87]))
d= *(*int32)(unsafe.Add(a,_consts[86]))
h= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 24<=uint32(h-e){goto a
}
i=40
j=h-d
if uint32(j)<=uint32(i){goto b
}
f=j
c:b=Fn11462(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[86]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+40
c=b+16
e: *_i32(a,uint32(c)+20)=l
*_i32(a,uint32(c)+16)=4
*_u32(a,uint32(c)+8)=uint32(g)
*_i32(a,uint32(c))=64
k=int64(uint64(g)>>32)
*_u32(a,uint32(c)+12)=uint32(k)
return c
a: *_i32(a,uint32(d))=e+24
c=e
goto e
b:f=i
goto c
d:return 0
}
func Fn11683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,c,d,b,e,h,f,p,g,q,r,i,s,j,k,l int32
var t,u,v,n,w int32
_=q
o= *_i32(a,uint32(l1)+8)
if o!=0{goto b
}
c:return
b:c=l1+12
d=0
d:if d!=0{goto e
}
f:u= *_i32(a,uint32(c))
Fn11687(m,l0,u,0,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n=d+1
w= *_i32(a,uint32(l1)+8)
if uint32(n)<uint32(w){c=c+4
d=n
goto d
}
goto c
e:b=Fn37997(m,l3)
a=m.M
e= *_i32(a,uint32(l0))
if e!=0{goto g
}
g=b
h:q=Fn13743(m,l0,g,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i= *_i32(a,uint32(l0))
s= *_i32(a,uint32(i)+16)
j=g
k=i
l=s
i:if b!=0{goto j
}
k:t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+16)=j
goto f
g:h= *_i32(a,uint32(e)+16)
f=h+b
p= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(p){j=f
k=e
l=h
goto i
}
g=f
goto h
a:return
j:base.MemoryCopy(m,k+l+20,l3,b)
goto k
}
func Fn11715(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,c,h int32
var i,j,k,l,n,o int64
d= *(*int32)(unsafe.Add(a,_consts[88]))
if d!=0{b=Fn11442(m)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(b)+16)=49
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=0
*_u8(a,uint32(b)+69)=uint8(f)
i= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(b)+20)=i
j= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(b)+28)=j
k= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(b)+36)=k
l= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(b)+44)=l
n= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(b)+52)=n
o= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(b)+60)=o
g=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
*_u8(a,uint32(b)+68)=uint8(g)
return b
}
c= *(*int32)(unsafe.Add(a,_consts[96]))
h= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=h|536870912
return 0
}
func Fn11763(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,q,f,r,c,s,t,g,h,u,i,j,k,l,v int32
var b,n,w,x,y,z,A,B,o,p int32
d=0
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto c
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto d
}
g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto b
}
i=c
j=9
k=g
l=4
e:Fn11503(m,j,k,0,l,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
b:n= *(*int32)(unsafe.Add(a,_consts[97]))
w=int32(*_u8(a,uint32(b)+20))
if w==92{goto f
}
A=Fn13252(m,n,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o=A
g:if o!=0{goto h
}
p=2
i: *_i32(a,uint32(l1)+8)=p
return
c:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{i=d
j=e
k=d
l=0
goto e
}
a:return
d:t= *_i32(a,uint32(c))
b=t
goto b
f:x= *_i32(a,uint32(b)+16)
y=Fn13250(m,n,b+21,x-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=y
goto g
h:p=3
goto i
}
func Fn11880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,u,v,w,h,i,j,x,y,e,k,l,f,z,A,B int32
var n,o,p,C,D,g,q,r,E,s,b,F,t,c,G int32
d=0
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l0)+24)
if uint32(h)<uint32(i){c=d
goto a
}
*_i32(a,uint32(l1))=h-i
j= *_i32(a,uint32(l0)+20)
if j!=0{goto e
}
f:c=1
a:G=m.G0
m.G0=G+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l0)+16)
e=y+8
k=j
g:l=int32(*_u8(a,uint32(e)))
if 7<=uint32(l){goto h
}
i:t=k-1
if t!=0{e=e+(32-x<<2&16)
k=t
goto g
}
goto f
h:if l!=7{c=d
goto a
}
f=0
z=m.G0
A=m.G4
if z-A<65536{goto j
}
B=m.G0
m.G0=B-32
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l0)+24)
if uint32(n)<uint32(o){b=f
goto b
}
*_i32(a,uint32(l1))=n-o
p= *_i32(a,uint32(l0)+20)
if p!=0{goto k
}
l:b=1
b:F=m.G0
m.G0=F+32
if b==0{c=d
goto a
}
goto i
j:base.Wasm_trap_unreachable()
for{}
k:C= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+16)
g=D+8
q=p
m:r=int32(*_u8(a,uint32(g)))
if 7<=uint32(r){goto n
}
c:s=q-1
if s!=0{g=g+(32-C<<2&16)
q=s
goto m
}
goto l
n:if r!=7{b=f
goto b
}
E=Fn11880(m,l0,l1)
a=m.M
if E==0{b=f
goto b
}
goto c
goto c
}
func Fn11970(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var h,i,c,b,j,d,k,e,l,f,n,g,o int32
if l1==0{goto c
}
c=Fn37997(m,l1)
a=m.M
b=Fn11462(m,(c+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if c!=0{goto d
}
e:k=0
*_u8(a,uint32(c+d))=uint8(k)
e=Fn11971(m,l0,b,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
n= *_i32(a,uint32(b))
g=n-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto f
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:return e
c:h=Fn11971(m,l0,0,l2)
a=m.M
i=m.ExcPending
if i==0{return h
}
a:return 0
d:base.MemoryCopy(m,d,l1,c)
goto e
f:Fn38023(m,b)
a=m.M
return e
}
func Fn11978(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,f,w,x,j,c,b,y,k,z,g,h,l,n,o,d int32
var p,e,q,r,A,B,s,t,C,D,i,E,F,G int32
var H,I,u int64
v=m.G0
f=v-16
m.G0=f
w= *_i32(a,uint32(l0)+28)
if w!=0{goto c
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j)+16)
b= *(*int32)(unsafe.Add(a,_consts[98]))
if c!=b{goto d
}
s=j
t=b
e:C= *(*int32)(unsafe.Add(a,_consts[9]))
D= *_i32(a,uint32(C)+4)
i=Fn11639(m,t,s,D,0,f)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F=int32(*_u8(a,uint32(i)+8))
if F==4{goto f
}
I=Fn13641(m,i,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
u=I
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=u
h:m.G0=f+16
return
c:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto h
}
b:return
d:y=int32(*_u8(a,uint32(b)+16))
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
goto e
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
f:H= *_i64(a,uint32(i))
u=H
goto g
}
func Fn12370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,e,j,k,l,c,n,o,p,q,r,f,s,d int32
var t,b,u int32
var v int64
Fn13870(m,8,8990185,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[38]))
if h!=0{goto c
}
i=int32(*_u8(a,uint32(l1)+9))
if i!=0{goto d
}
e:k=int32(*_u8(a,uint32(l0)+9))
if k==0{b=l0
goto b
}
l=int32(*_u8(a,uint32(l0)+8))
if l==10{goto f
}
d=l0
g:t= *_i32(a,uint32(d))
*_i32(a,uint32(l2))=t
b=d
b:v= *_i64(a,uint32(l1))
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=u
*_i64(a,uint32(b))=v
return b
a:return 0
c:return 28089048
d:e= *_i32(a,uint32(l1))
j= *_i32(a,uint32(e))
*_i32(a,uint32(e))=j+1
goto e
f:c= *_i32(a,uint32(l0))
n= *_i32(a,uint32(c)+24)
if n!=0{goto h
}
f=c+8
s=int32(*_u8(a,uint32(c)+17))
if s==0{b=f
goto b
}
d=f
goto g
h:o= *_i32(a,uint32(l3)+12)
p= *_i32(a,uint32(o)+4)
q=Fn12092(m,l0,l1,2,int32(uint32(p)>>31),l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,e,f,g,o,p,h,q,c,r,s,t,d int32
var u,i,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
b=l0+k
l=int32(*_u8(a,uint32(b)+8))
if l==12{goto c
}
e=b
d:f= *_i32(a,uint32(l1)+8)
g=l0+f
o=int32(*_u8(a,uint32(g)+8))
if o==0{goto e
}
h=g
f:q= *_i32(a,uint32(l1)+32)
c=l0+q
r=int32(*_u8(a,uint32(c)+8))
if r==0{goto g
}
h:Fn12382(m,e,h,c,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+4)
d=l0+t
u=int32(*_u8(a,uint32(d)+9))
if u==0{goto b
}
i= *_i32(a,uint32(d))
v= *_i32(a,uint32(i))
j=v-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
w= *_i32(a,uint32(d))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+56
c:n= *_i32(a,uint32(b))
e=n
goto d
e:Fn12090(m,f,l0)
a=m.M
p=m.ExcPending
if p==0{h=28089048
goto f
}
a:return 0
g: *_i32(a,uint32(c)+8)=1
goto h
}
func Fn12389(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,l,n,e,o,p,c,q,f,r,g,s,t,u int32
var d,v,h,w,i,x,y,z int32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l1)+32)
b=l0+k
l=int32(*_u8(a,uint32(b)+8))
if l==12{goto d
}
e=b
e:Fn12390(m,l0+16,l0+j,e,l1,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l1)+8)
c=l0+p
q=int32(*_u8(a,uint32(c)+9))
if q==0{goto b
}
f= *_i32(a,uint32(c))
r= *_i32(a,uint32(f))
g=r-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
s= *_i32(a,uint32(c))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u= *_i32(a,uint32(l1)+32)
d=l0+u
v=int32(*_u8(a,uint32(d)+9))
if v==0{goto c
}
h= *_i32(a,uint32(d))
w= *_i32(a,uint32(h))
i=w-1
*_i32(a,uint32(h))=i
if i!=0{goto c
}
x= *_i32(a,uint32(d))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+56
d:n= *_i32(a,uint32(b))
e=n
goto e
a:return 0
}
func Fn12485(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,k,l,n,c,o,p,d,q,e,r,f,s,t int32
var u,v,g,w,h int32
var x int64
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l1)+12)
c=Fn12109(m,l0+4,k,b+12,l+n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto c
}
v= *_i32(a,uint32(l1)+4)
g=l0+v
x= *_i64(a,uint32(g))
w= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=w
*_i64(a,uint32(c))=x
h=l1+28
d:m.G0=b+16
return h
a:return 0
c:p= *_i32(a,uint32(l1)+4)
d=l0+p
q=int32(*_u8(a,uint32(d)+9))
if q==0{goto b
}
e= *_i32(a,uint32(d))
r= *_i32(a,uint32(e))
f=r-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
s= *_i32(a,uint32(d))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u= *_i32(a,uint32(l0))
h=u
goto d
}
func Fn12557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,k,b,c,d,l,n,e,f,o,p,q,r int32
var s,t,u,v int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l1)+4)
b=l0+k
c=int32(*_u8(a,uint32(b)+8))
if c==8{e=b
goto b
}
if c!=10{goto a
}
d= *_i32(a,uint32(b))
l=int32(*_u8(a,uint32(d)+16))
switch l{case 0:goto d
default:case 8:e=d+8
goto b
}
a:u= *_i32(a,uint32(l0))
v=m.G0
m.G0=v+32
return u+28
c:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(e))
o= *_i32(a,uint32(j))
p= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(l1)+16)
r= *_i32(a,uint32(f)+20)
s= *_i32(a,uint32(r)+44)
m.T0[s].(func(*base.Module,int32,int32,int32))(m,f,o,p+q)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
goto a
d:Fn12084(m,l0)
a=m.M
n=m.ExcPending
if n==0{goto a
}
e:return 0
}
func Fn12665(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,b,l,e,n,f,o,p,q,r,c,s,g int32
var t,h,u,v,w,x int32
d=0
*_i32(a,uint32(l0))=l1
Fn13876(m,d,8449593,d)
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
c:w= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+w)+8)=0
x= *_i32(a,uint32(l0))
return x
a:return 0
}
func Fn12668(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,j,k,b,l,e,n,f,o,p,q,r,c,s,g int32
var t,h,u,v,w,x int32
d=0
*_i32(a,uint32(l0))=l1
Fn13876(m,d,8859304,d)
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
c:w= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+w)+8)=0
x= *_i32(a,uint32(l0))
return x
a:return 0
}
func Fn12740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,d,r,s,c,t int32
var e,u,f,v,w,x int32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+8)
b=l0+g
h=int32(*_u8(a,uint32(b)+8))
switch h-6{case 0:goto d
default:case 2:goto e
}
d=0
Fn13876(m,d,8849976,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s= *_i32(a,uint32(l1)+8)
c=l0+s
t=int32(*_u8(a,uint32(c)+9))
if t==0{goto c
}
e= *_i32(a,uint32(c))
u= *_i32(a,uint32(e))
f=u-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
v= *_i32(a,uint32(c))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:x= *_i32(a,uint32(l0))
return x+28
d:l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l1)+4)
o=Fn12035(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+q))=o
goto b
e:i= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l0+i))=k
goto b
a:return 0
}
func Fn12742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,c int32
var s,t int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
b=l0+d
c:e=int32(*_u8(a,uint32(b)+8))
switch e{case 0:goto d
default:case 6:goto e
case 8:goto f
case 10:goto g
}
h:c=0
Fn13876(m,c,8849976,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(l0))
return t+28
d:Fn12086(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[38]))
if q==0{goto h
}
r= *_i32(a,uint32(l0))
return r
g:o= *_i32(a,uint32(b))
b=o+8
goto c
e:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(l1)+4)
k=Fn12035(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+n))=k
goto b
f:f= *_i32(a,uint32(l1)+12)
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l0+f))=h
goto b
a:return 0
}
func Fn12750(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,h,b,i,e,j,f,k,l,c,n,o,p,q,r int32
var s int64
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+8)
Fn13870(m,8,8990128,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+4)
b=l0+h
if d==0{goto c
}
c=Fn11437(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i64(a,uint32(c))=111669149697
*_i32(a,uint32(c)+24)=0
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+16)=o
s= *_i64(a,uint32(b))
*_i64(a,uint32(c)+8)=s
*_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=c
b:Fn12748(m,l0,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12476(m,l0,l1)
a=m.M
r=m.ExcPending
if r==0{return q
}
a:return 0
c:i=int32(*_u8(a,uint32(b)+9))
if i==0{goto b
}
e= *_i32(a,uint32(b))
j= *_i32(a,uint32(e))
f=j-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
k= *_i32(a,uint32(b))
Fn13802(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn12803(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,d,n,b,e,o,p,g,h,q,f,i,r,c,s int32
var j int32
var t int64
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+12)
d=k+l
n= *_i32(a,uint32(l1)+4)
b=l0+n
e= *_i32(a,uint32(b)+8)
if e==0{goto b
}
if e&65280==0{c=b
goto a
}
if e&255==10{goto c
}
f=b
d:i= *_i32(a,uint32(f))
r= *_i32(a,uint32(i))
*_i32(a,uint32(i))=r+1
c=f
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
f=h
goto d
}
func Fn12941(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,g,l,n,b,h,i,j,o,e,k,p,c,q,r int32
var s int32
var t int64
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l1)+4)
g=l0+f
l=int32(*_u8(a,uint32(g)+8))
if l==0{goto b
}
b=g
c:h= *_i32(a,uint32(b)+8)
if h&65280==0{c=b
goto a
}
if h&255==10{goto d
}
e=b
e:k= *_i32(a,uint32(e))
p= *_i32(a,uint32(k))
*_i32(a,uint32(k))=p+1
c=e
a:t= *_i64(a,uint32(c))
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+96)=q
*_i64(a,uint32(d)+88)=t
r= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[85]))=r
Fn13221(m,d,1)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
return 1
b:Fn12090(m,f,l0)
a=m.M
n=m.ExcPending
if n==0{b=28089048
goto c
}
f:return 0
d:i= *_i32(a,uint32(b))
j=i+8
o=int32(*_u8(a,uint32(i)+17))
if o==0{c=j
goto a
}
e=j
goto e
}
func Fn13236(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,i,j,k,l,n,o,p,q,c,r,d int32
var s int32
_=p
e= *_i32(a,uint32(l0)+28)
if e!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
g=int32(*_u8(a,uint32(b)+64))
if g!=0{goto a
}
h= *_i32(a,uint32(b)+48)
if h==0{goto a
}
i= *_i32(a,uint32(b)+136)
if i!=0{goto a
}
Fn13228(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k=int32(*_u8(a,uint32(b)+204))
l=k|4
*_u8(a,uint32(b)+204)=uint8(l)
a:n= *(*int32)(unsafe.Add(a,_consts[38]))
if n!=0{goto c
}
o=int32(*_u8(a,uint32(b)+96))
if o==0{goto e
}
c= *_i32(a,uint32(b)+88)
r= *_i32(a,uint32(b)+92)
d= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=r
*_i32(a,uint32(l1))=c
if d&65280==0{goto c
}
s= *_i32(a,uint32(c))
*_i32(a,uint32(c))=s+1
c:return
d:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
e:p=Fn11970(m,0,9054217,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
}
func Fn13246(m*base.Module,l0 int32)int32{a:=m.M
var b,k,l,n,o,p,q,f,g,c,h,i,j,d,r,s int32
var t,e int32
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
a:f= *_i32(a,uint32(b)+136)
if f==0{goto d
}
g= *_i32(a,uint32(b)+148)
if g==0{goto e
}
d=g
f:r= *_i32(a,uint32(d)+48)
if r!=0{e=d
goto c
}
s=Fn13227(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
e=s
c:return e+56
b:return 0
d:e=b
goto c
e:c=f
g:h= *_i32(a,uint32(c)+136)
if h!=0{c=h
goto g
}
i= *_i32(a,uint32(c)+148)
if i!=0{goto h
}
i: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
d=c
goto f
h:j=0
*_i32(a,uint32(i)+148)=j
*_i32(a,uint32(c)+148)=j
goto i
}
func Fn13372(m*base.Module,l0 int32)int32{a:=m.M
var u,c,i,j,v,k,w,x,b,l,y,z,n,A,o,B int32
var p,q,e,C,r,g,f,D,h,E,s,F,G,H,I,J int32
var t int32
var d,K,L int64
_=H
u=m.G0
c=u-16
m.G0=c
i= *(*int32)(unsafe.Add(a,_consts[99]))
if i!=0{goto e
}
j=Fn11440(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[99]))=j
k=0
Fn13253(m,j,k,9841,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[99]))
b=x
f:d=base.I64_extend_i32_u(l0)
l=0
y=int32(*_u8(a,uint32(b)+8))
if y&4!=0{goto g
}
o= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o+(B|base.I32_wrap_i64(d))<<2))
if p== -1{g=l
goto b
}
q=p
h:e=q+o
L= *_i64(a,uint32(e)+16)
if L!=d{goto c
}
C= *_i32(a,uint32(e)+24)
if C!=0{goto c
}
f=e
d:if f!=0{goto i
}
h=Fn11440(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
s=0
Fn13253(m,h,s,9842,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=h
H=Fn13300(m,G,d,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=J|524288
t=h
j:m.G0=c+16
return t
e:b=i
goto f
a:return 0
b:f=g
goto d
g:K=int64(*_u32(a,uint32(b)+20))
if uint64(d)<uint64(K){goto k
}
l:f=0
goto d
k:z= *_i32(a,uint32(b)+16)
n=z+base.I32_wrap_i64(d)<<4
A=int32(*_u8(a,uint32(n)+8))
if A!=0{g=n
goto b
}
goto l
m:g=l
goto b
c:r= *_i32(a,uint32(e)+12)
if r!= -1{q=r
goto h
}
goto m
i:D= *_i32(a,uint32(f))
t=D
goto j
}
func Fn13670(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,f,c,g,h,e,d,i,p,q,j,r,s,t int32
var u,k,b,v int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
f=3
c=int32(*_u8(a,uint32(l1)+8))
if uint32(c)<uint32(f){b=f
goto a
}
if c==3{b=2
goto a
}
if c==10{goto e
}
d=l1
i=c
f:if i!=8{goto b
}
p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+20)
j= *_i32(a,uint32(q)+92)
if j==0{goto b
}
r=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,14,l0,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r==0{goto g
}
b:t=Fn13668(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if t!=0{goto h
}
k=3
i:b=k
a: *_i32(a,uint32(l0)+8)=b
g:v=m.G0
m.G0=v+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:g=3
h= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(h)+16))
if uint32(e)<uint32(g){b=g
goto a
}
if e==3{b=2
goto a
}
d=h+8
i=e
goto f
c:return 0
h:k=2
goto i
}
func Fn13999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,l,c,g,h,n,o,i,j,k int32
d= *(*int32)(unsafe.Add(a,_consts[100]))
if d<0{e=m.Gophper.Umask(m)
a=m.M
*(*int32)(unsafe.Add(a,_consts[100]))=e
f=e
}else{f=d
}
b= -1
m.Gophper.Create_mode(m,l1&(f^b)&4095)
a=m.M
l=m.G0
c=l-16
m.G0=c
g=Fn14097(m,l0,c+12,28254700,28254704,1)
a=m.M
if g==b{*(*int32)(unsafe.Add(a,_consts[21]))=44
k=b
}else{h= *(*int32)(unsafe.Add(a,_consts[101]))
n=Fn37997(m,h)
a=m.M
o=m.Wasi_snapshot_preview1.Path_create_directory(m,g,h,n)
a=m.M
i=o&65535
if i!=0{*(*int32)(unsafe.Add(a,_consts[21]))=i
j= -1
}else{j=0
}
k=j
}
m.G0=c+16
m.Gophper.Create_mode(m,int32(-1))
a=m.M
return k
}
func Fn14069(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var i,j,c,d,e,k,b,l,f,g,h int32
i=base.B2i32(l0<0)
if l0<0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[102]))
if j<=l0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[103]))
if c==0{goto d
}
d=c+l0*20
e= *_i32(a,uint32(d))
if 0<=e{b=e
goto a
}
k=int32(*_u8(a,uint32(d)+8))
if k!=1{b=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[21]))=8
return-1
a:if l1<0{goto e
}
l=m.Wasi_snapshot_preview1.Fd_filestat_set_size(m,b,l1)
a=m.M
f=l&65535
if f!=0{g=f
goto c
}
h=0
f:return h
b:if i==0{b=l0
goto a
}
return-1
d:b=l0
goto a
c: *(*int32)(unsafe.Add(a,_consts[21]))=g
h= -1
goto f
e:g=28
goto c
}
func Fn14073(m*base.Module,l0 int32)int32{a:=m.M
var b,C,c,D,E,j,F,o,d,p,G,f,q,r,s,g int32
var k,t,l,H,u,e,v,I,h,w,x,y,i,n,z,J int32
var K,A,L,N,B int32
_,_,_,_,_=E,J,K,L,N
b=Fn14064(m,8511363,67108864,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=b{goto b
}
B= -1
c:return B
a:return 0
b:c=Fn14064(m,8511363,67108864,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c<0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[104]))
if b<j{goto e
}
if j!=0{goto f
}
o=64
g:d=o
h:if d<=b{d=d<<1
goto h
}
p=0
G= *(*int32)(unsafe.Add(a,_consts[105]))
f=Fn38025(m,G,d*12)
a=m.M
if f==p{t=p
goto i
}
q= *(*int32)(unsafe.Add(a,_consts[104]))
r=(d-q)*12
if r!=0{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[104]))=d
*(*int32)(unsafe.Add(a,_consts[105]))=f
s=f
l:g=s+b*12
*_i64(a,uint32(g))=12884901888
*_i32(a,uint32(g)+8)=6
k=1
*_u8(a,uint32(g)+2)=uint8(k)
*_u8(a,uint32(g))=uint8(k)
t=k
i:if t!=0{goto m
}
n:J=Fn14042(m,b)
a=m.M
K=Fn14042(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[21]))=48
return-1
d:E=Fn37744(m,b)
a=m.M
return-1
o:A=m.Gophper.Pipe_open(m,b,c)
a=m.M
if A!=0{goto p
}
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=b
B=0
goto c
e:F= *(*int32)(unsafe.Add(a,_consts[105]))
s=F
goto l
f:o=j
goto g
j:base.MemoryFill(m,f+q*12,int32(0),r)
goto k
m:l= *(*int32)(unsafe.Add(a,_consts[104]))
if c<l{goto q
}
if l!=0{goto r
}
u=64
s:e=u
t:if e<=c{e=e<<1
goto t
}
v=0
I= *(*int32)(unsafe.Add(a,_consts[105]))
h=Fn38025(m,I,e*12)
a=m.M
if h==v{z=v
goto u
}
w= *(*int32)(unsafe.Add(a,_consts[104]))
x=(e-w)*12
if x!=0{goto v
}
w: *(*int32)(unsafe.Add(a,_consts[104]))=e
*(*int32)(unsafe.Add(a,_consts[105]))=h
y=h
x:i=y+c*12
*_i64(a,uint32(i))=12884901888
*_i32(a,uint32(i)+8)=6
n=1
*_u8(a,uint32(i)+2)=uint8(n)
*_u8(a,uint32(i))=uint8(n)
z=n
u:if z!=0{goto o
}
goto n
q:H= *(*int32)(unsafe.Add(a,_consts[105]))
y=H
goto x
r:u=l
goto s
v:base.MemoryFill(m,h+w*12,int32(0),x)
goto w
p:L=Fn14042(m,b)
a=m.M
N=Fn14042(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[21]))=A
return-1
}
func Fn14328(m*base.Module,l0 int32)int32{a:=m.M
var ab,d,ac,h,ad,i,u,j,r,ae,v,af,ag,w,k,x int32
var ah,e,f,y,ai,s,z,A,aj,B,ak,C,D,E,l,F int32
var n,G,H,I,J,K,L,b,c,N,O,P,Q,R,S,T int32
var U,g,V,al,am,W,an,X,ao,Y,Z,o,ap,aa,t,p int32
var aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,aH,aI,q,aJ,aK,aL,aM int64
_=aw
ab=m.G0
d=ab-32
m.G0=d
ac= *_i32(a,uint32(l0)+16)
h=Fn13602(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
u=0
*_i32(a,uint32(h)+24)=u
j= *_i32(a,uint32(i)+24)
if j==u{goto b
}
r=h+32
ae=int32(*_u8(a,uint32(i)+19))
if ae&2==0{goto d
}
v= *_i32(a,uint32(i)+216)
if v==0{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[17]))
ag= *_i32(a,uint32(af+v))
w=ag
i:k= *_i32(a,uint32(w))
x=k+j<<4
ah=int32(*_u8(a,uint32(i)))
if ah!=1{goto j
}
E=j&3
if E!=0{goto k
}
K=r
L=k
l:if uint32((j-1)&268435455)<3{goto b
}
b=K
c=L
m:aB= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aC
N=24
aD= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=aD
O=16
aE= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=aE
P=40
aF= *_i64(a,uint32(c+P))
*_i64(a,uint32(b+P))=aF
Q=32
aG= *_i64(a,uint32(c+Q))
*_i64(a,uint32(b+Q))=aG
R=48
aH= *_i64(a,uint32(c+R))
*_i64(a,uint32(b+R))=aH
S=56
aI= *_i64(a,uint32(c+S))
*_i64(a,uint32(b+S))=aI
T= -64
U=c-T
if U!=x{b=b-T
c=U
goto m
}
b:g= *(*int32)(unsafe.Add(a,_consts[106]))
if g!=0{goto n
}
o:aq= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(d))=ar+20
Fn13876(m,0,9037217,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:m.G0=d+32
return h
a:return 0
d:w=i+32
goto i
j:e=r
f=k
p:y=4
ai= *_i32(a,uint32(f+y))
s= *_i32(a,uint32(f))
z=8
A= *_i32(a,uint32(f+z))
*_i32(a,uint32(e+z))=A
*_i32(a,uint32(e+y))=ai
*_i32(a,uint32(e))=s
if A&65280!=0{goto q
}
r:B=12
ak= *_i32(a,uint32(f+B))
*_i32(a,uint32(e+B))=ak
C=16
D=f+C
if D!=x{e=e+C
f=D
goto p
}
goto b
q:aj= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aj+1
goto r
k:l=r
F=E
n=k
s:az= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=az
aA= *_i64(a,uint32(n))
*_i64(a,uint32(l))=aA
G=16
H=l+G
I=n+G
J=F-1
if J!=0{l=H
F=J
n=I
goto s
}
K=H
L=I
goto l
t:aL= *_i64(a,uint32(p))
*_i64(a,uint32(d)+24)=0
Fn14317(m,d+24,aL)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn14307(m,-1,d+24,d+8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto e
}
aM= *_i64(a,uint32(d)+8)
aw=Fn14324(m,h,aM)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn13604(m,h,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto e
n:q=int64(*_u32(a,uint32(l0)+8))
V=0
al=int32(*_u8(a,uint32(g)+8))
if al&4!=0{goto u
}
X= *_i32(a,uint32(g)+16)
ao= *_i32(a,uint32(g)+12)
Y= *_i32(a,uint32(X+(ao|base.I32_wrap_i64(q))<<2))
if Y== -1{t=V
goto c
}
Z=Y
v:o=Z+X
aK= *_i64(a,uint32(o)+16)
if aK!=q{goto f
}
ap= *_i32(a,uint32(o)+24)
if ap!=0{goto f
}
p=o
g:if p!=0{goto t
}
goto o
c:p=t
goto g
u:aJ=int64(*_u32(a,uint32(g)+20))
if uint64(q)<uint64(aJ){goto w
}
x:p=0
goto g
w:am= *_i32(a,uint32(g)+16)
W=am+base.I32_wrap_i64(q)<<4
an=int32(*_u8(a,uint32(W)+8))
if an!=0{t=W
goto c
}
goto x
h:t=V
goto c
f:aa= *_i32(a,uint32(o)+12)
if aa!= -1{Z=aa
goto v
}
goto h
goto h
}
func Fn14334(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,n,y,z,A,d,o,B,b,C,p,D,g,h,q int32
var r,s,e,t,f,u,v,i,E,j,F,k,G,H,I,l int32
var w,J int32
_,_=z,G
x= *_i32(a,uint32(l1))
c= *_i32(a,uint32(x)+16)
n= *_i32(a,uint32(c)+4)
y= *_i32(a,uint32(n)+16)
z=Fn14319(m,l0,n+20,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
o=Fn11607(m,l1,d,d,d,d,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[60]))
if b!=c{goto c
}
d:v=o|2
e:i= *_i32(a,uint32(l0))
if i==0{goto f
}
E= *_i32(a,uint32(i)+16)
j=E+1
F= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(F){l=j
w=i
goto g
}
k=j
h:G=Fn13743(m,l0,k,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0))
l=k
w=I
g: *_u8(a,uint32(l+w+19))=uint8(v)
J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+16)=l
return
a:return
c:C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto i
}
s=c
j:e= *_i32(a,uint32(s)+8)
t=base.B2i32(e==b)
if e==b{f=t
goto b
}
if e!=0{s=e
goto j
}
f=t
b:u=f
k:if u==0{v=o
goto e
}
goto d
i:p= *_i32(a,uint32(c)+312)
if p==0{goto l
}
D= *_i32(a,uint32(c)+328)
g=D
h=p-1
m:q= *_i32(a,uint32(g))
r=base.B2i32(q==b)
if q==b{f=r
goto b
}
if h!=0{g=g+4
h=h-1
goto m
}
f=r
goto b
l:u=0
goto k
f:k=1
goto h
}
func Fn14349(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,b,i,e,g,f,j,d,k,l,n,o int32
var p,q int64
h=m.G0
c=h-32
m.G0=c
b= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(c)+24)=0
p= *_i64(a,uint32(b))
Fn14317(m,c+24,p)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *_i32(a,uint32(b)+20)
if e!=0{goto c
}
f= *_i32(a,uint32(b)+24)
j= *(*int32)(unsafe.Add(a,_consts[107]))
if j!=b{d=f
goto b
}
*(*int32)(unsafe.Add(a,_consts[107]))=f
d=f
b:if d!=0{goto d
}
e: *_i64(a,uint32(b)+20)=0
k=Fn14347(m,l0,-6,c+24,c+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13803(m,c+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
q= *_i64(a,uint32(b))
m.Gophper.Obj_release(m,q)
a=m.M
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o==0{m.G0=c+32
return k-1
}
a:return 0
c:g= *_i32(a,uint32(b)+24)
*_i32(a,uint32(e)+24)=g
d=g
goto b
d: *_i32(a,uint32(d)+20)=e
goto e
}
func Fn14528(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,k,l,n,o,p,q,r,s,e,c,t,d,u,f,g int32
var v,h,w,x,y,z,i,A,B,C,D,j,E,F,G,H int32
var I,J,K,L int32
b=27832384
d:k= *_i32(a,uint32(b-96))
if k==l2{goto e
}
l= *_i32(a,uint32(b+-64))
if l==l2{goto f
}
n= *_i32(a,uint32(b-32))
if n==l2{goto g
}
o= *_i32(a,uint32(b))
if o==l2{e=b
goto c
}
p= *_i32(a,uint32(b+32))
if p==l2{goto h
}
q= *_i32(a,uint32(b- -64))
if q==l2{goto i
}
r= *_i32(a,uint32(b+96))
if r==l2{goto j
}
s= *_i32(a,uint32(b+128))
if s==l2{goto k
}
if uint32(b+160)<27837152{b=b+256
goto d
}
c=0
a:t= *_i32(a,uint32(c))
d=Fn14731(m,l0,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if l4!=0{goto l
}
f=627
m:if l3!=0{goto n
}
g=f
o:Fn14607(m,l0,l1,d,g,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
h= *_i32(a,uint32(l0)+uint32(_consts[108]))
w= *_i32(a,uint32(d)+32)
x= *_i32(a,uint32(h))
y= *_i32(a,uint32(x)+8)
m.T0[y].(func(*base.Module,int32,int32))(m,h,w)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
i= *_i32(a,uint32(l0)+uint32(_consts[108]))
A= *_i32(a,uint32(i))
B= *_i32(a,uint32(A)+8)
m.T0[B].(func(*base.Module,int32,int32))(m,i,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(l1)+60)=1
*_i32(a,uint32(l1)+44)=5
D= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=c
*_i32(a,uint32(l1)+24)=D
j= *_i32(a,uint32(l0)+uint32(_consts[108]))
E= *_i32(a,uint32(l1)+32)
F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,j,E)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+uint32(_consts[108]))
J= *_i32(a,uint32(c)+4)
K=Fn14437(m,I,J)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l1)+32)=K
return
c:c=e
goto a
e:e=b-96
goto c
f:c=b+ -64
goto a
g:c=b-32
goto a
h:c=b+32
goto a
i:c=b- -64
goto a
j:c=b+96
goto a
k:c=b+128
goto a
b:return
l:f=628
goto m
n:g=617
goto o
}
func Fn14683(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,e,f,g,c,b,p,q,r,s,t,u,v,w int32
var h,d,i,x,y,z,A,B,C,D,E,j,F,k,G int32
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
m.G0=o-32
if l1!=0{goto g
}
h:G=m.G0
m.G0=G+32
return
f:base.Wasm_trap_unreachable()
for{}
g:e=l1
i:f= *_i32(a,uint32(e)+28)
if f==0{goto c
}
g= *_i32(a,uint32(f))
if g==49{goto j
}
if g!=8{goto c
}
c=102
k:b=27832384
l:p= *_i32(a,uint32(b-96))
if p==c{goto m
}
q= *_i32(a,uint32(b+-64))
if q==c{goto n
}
r= *_i32(a,uint32(b-32))
if r==c{goto o
}
s= *_i32(a,uint32(b))
if s==c{h=b
goto d
}
t= *_i32(a,uint32(b+32))
if t==c{goto p
}
u= *_i32(a,uint32(b- -64))
if u==c{goto q
}
v= *_i32(a,uint32(b+96))
if v==c{goto r
}
w= *_i32(a,uint32(b+128))
if w==c{goto s
}
if uint32(b+160)<27837152{b=b+256
goto l
}
d=0
a:i= *_i32(a,uint32(l0)+uint32(_consts[108]))
x= *_i32(a,uint32(e)+32)
y= *_i32(a,uint32(i))
z= *_i32(a,uint32(y)+8)
m.T0[z].(func(*base.Module,int32,int32))(m,i,x)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[108]))
C= *_i32(a,uint32(d)+4)
D=Fn14437(m,B,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(e)+28)=d
*_i32(a,uint32(e)+32)=D
c:j= *_i32(a,uint32(e)+12)
if j!=0{goto t
}
e:k= *_i32(a,uint32(e)+8)
if k!=0{e=k
goto i
}
goto h
j:c=33
goto k
d:d=h
goto a
m:h=b-96
goto d
n:d=b+ -64
goto a
o:d=b-32
goto a
p:d=b+32
goto a
q:d=b- -64
goto a
r:d=b+96
goto a
s:d=b+128
goto a
b:return
t:Fn14683(m,l0,j)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto e
goto e
}
func Fn14686(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,aa,ab,x,b,ac,ad,ae,c,af,y,e,z,f,g,h int32
var A,i,j,B,C,k,D,E,F,G,l,H,I,n,ag,ah int32
var d,ai,J,o,K,p,q,r,L,s,t,N,O,u,P,Q int32
var R,S,v,T,U,w,V,aj,W,ak,X,al,Y,am int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto j
}
ab=m.G0
m.G0=ab-32
if l1==0{goto a
}
x= *_i32(a,uint32(l0)+68)
b=l1
b:ac= *_i32(a,uint32(b)+44)
if ac==9{goto k
}
X= *_i32(a,uint32(b)+12)
if X!=0{goto l
}
d:Y= *_i32(a,uint32(b)+8)
if Y!=0{b=Y
goto b
}
a:am=m.G0
m.G0=am+32
return
j:base.Wasm_trap_unreachable()
for{}
k:ad= *_i32(a,uint32(x)+84)
ae= *_i32(a,uint32(b)+36)
c=ad+ae
af=8866693
y=2
if c==0{goto m
}
e=int32(*_u8(a,uint32(c)))
z=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if e==z{goto n
}
D=y
E=z
F=e
o:if D==0{goto p
}
if base.I32_extend8_s(E)<base.I32_extend8_s(F){goto q
}
G= -1
r:l=G
e:n=l
f:if n!=0{goto g
}
ag= *_i32(a,uint32(x)+84)
ah= *_i32(a,uint32(b)+36)
d=ag+ah
ai=8792070
J=7
if d==0{goto s
}
o=int32(*_u8(a,uint32(d)))
K=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if o==K{goto t
}
P=J
Q=K
R=o
u:if P==0{goto v
}
if base.I32_extend8_s(Q)<base.I32_extend8_s(R){goto w
}
S= -1
x:v=S
h:w=v
i:if w==0{goto g
}
V=Fn14687(m,l0,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
if V!=0{b=V
goto b
}
goto a
g:W=Fn14530(m,l0,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if W!=0{b=W
goto b
}
goto a
m:if c!=0{goto y
}
H= -1
z:if c!=af{goto A
}
I=0
B:n=I
goto f
n:f=c+1
g=8866694
h=y
A=e
C:i=0
if A==i{l=i
goto e
}
if h==0{l=i
goto e
}
j=1
B=h-j
C=int32(*_u8(a,uint32(g)))
k=int32(*_u8(a,uint32(f)))
if C==k{f=f+j
g=g+j
h=B
A=k
goto C
}
D=B
E=C
F=k
goto o
p:n=0
goto f
q:G=1
goto r
y:H=1
goto z
A:I=H
goto B
s:if d!=0{goto D
}
T= -1
E:if d!=ai{goto F
}
U=0
G:w=U
goto i
t:p=d+1
q=8792071
r=J
L=o
H:s=0
if L==s{v=s
goto h
}
if r==0{v=s
goto h
}
t=1
N=r-t
O=int32(*_u8(a,uint32(q)))
u=int32(*_u8(a,uint32(p)))
if O==u{p=p+t
q=q+t
r=N
L=u
goto H
}
P=N
Q=O
R=u
goto u
v:w=0
goto i
w:S=1
goto x
D:T=1
goto E
F:U=T
goto G
c:return
l:Fn14686(m,l0,X)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
goto d
goto d
}
func Fn14690(m*base.Module,l0 int32)int32{a:=m.M
var C,f,D,av,E,p,F,g,G,aw,H,I,J,h,K,ax int32
var L,N,i,O,ay,P,q,Q,c,R,az,S,j,T,aA,U int32
var r,k,V,W,aB,aC,aD,X,Y,Z,aa,s,ab,aE,t,aF int32
var aG,ac,ad,aH,aI,ae,af,ag,l,ah,aJ,ai,u,b,aK,d int32
var aj,aL,ak,aM,v,aN,aO,n,al,am,w,x,o,an,aP,aQ int32
var aR,y,z,A,ao,B,ap,aq,aS,aT,aU,ar,as,at,e,au int32
_=aK
if l0==0{goto d
}
C= *_i32(a,uint32(l0)+12)
if C==0{goto d
}
f=C
i:D= *_i32(a,uint32(f)+28)
if D==0{goto f
}
av= *_i32(a,uint32(D))
if av!=48{goto f
}
p=f
j:if p==0{goto k
}
F= *_i32(a,uint32(p)+20)
if F!=0{goto l
}
m:I=0
n:if I!=0{return 1
}
k:if l0==0{goto b
}
J= *_i32(a,uint32(l0)+12)
if J==0{goto b
}
h=J
o:K= *_i32(a,uint32(h)+28)
if K!=0{goto p
}
q:L= *_i32(a,uint32(h)+8)
if L!=0{h=L
goto o
}
b:q=0
r:if q==0{goto e
}
Q= *_i32(a,uint32(q)+12)
if Q==0{goto e
}
c=Q
s:R= *_i32(a,uint32(c)+28)
if R==0{goto a
}
az= *_i32(a,uint32(R))
if az!=68{goto a
}
S= *_i32(a,uint32(c)+20)
if S!=0{goto t
}
u:r=0
v:if r==0{goto a
}
k= *_i32(a,uint32(r)+24)
if k==0{goto a
}
V=8642778
W=int32(*_i8(a,uint32(k)))
aB=Fn14713(m,W)
a=m.M
aC=int32(*(*int8)(unsafe.Add(a,_consts[111])))
aD=Fn14713(m,aC)
a=m.M
if aB==aD{goto w
}
ac=k
ad=V
x:aH=int32(*_i8(a,uint32(ac)))
aI=int32(*_i8(a,uint32(ad)))
if aI<aH{goto y
}
ae= -1
z:af=ae
A:if af!=0{goto a
}
ag= *_i32(a,uint32(c)+20)
if ag!=0{goto B
}
C:u=0
D:if u==0{goto a
}
b= *_i32(a,uint32(u)+24)
if b==0{goto a
}
aK=8504967
d=0
if b==d{v=d
goto g
}
aj=0
aL=int32(*_u8(a,uint32(b)))
if aL==aj{v=aj
goto g
}
ak=1
aM=Fn37997(m,b+ak)
a=m.M
v=aM+ak
g:aN=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if aN==0{n=d
goto E
}
aO=Fn37997(m,8504968)
a=m.M
n=aO+1
E:al=v-n
if al<0{e=d
goto c
}
am=1
w=b+am
x=d
F:o=b+x
an=int32(*_i8(a,uint32(o)))
aP=Fn14713(m,an)
a=m.M
aQ=int32(*(*int8)(unsafe.Add(a,_consts[112])))
aR=Fn14713(m,aQ)
a=m.M
if aP==aR{goto G
}
ar=n
H:if ar==0{e=o
goto c
}
as=1
at=x+as
if at!=al+am{w=w+as
x=at
goto F
}
e=0
c:if e==0{goto a
}
return 1
d:p=0
goto j
f:E= *_i32(a,uint32(f)+8)
if E!=0{f=E
goto i
}
goto d
l:g=F
I:G= *_i32(a,uint32(g)+20)
if G==0{goto J
}
aw=Fn14443(m,G,8707415)
a=m.M
if aw==0{I=g
goto n
}
J:H= *_i32(a,uint32(g))
if H!=0{g=H
goto I
}
goto m
e:return 0
K:N= *_i32(a,uint32(h)+12)
if N==0{goto b
}
i=N
L:O= *_i32(a,uint32(i)+28)
if O==0{goto h
}
ay= *_i32(a,uint32(O))
if ay!=46{goto h
}
q=i
goto r
p:ax= *_i32(a,uint32(K))
if ax==48{goto K
}
goto q
h:P= *_i32(a,uint32(i)+8)
if P!=0{i=P
goto L
}
goto b
a:au= *_i32(a,uint32(c)+8)
if au!=0{c=au
goto s
}
goto e
t:j=S
M:T= *_i32(a,uint32(j)+4)
if T==0{goto N
}
aA= *_i32(a,uint32(T))
if aA==87{r=j
goto v
}
N:U= *_i32(a,uint32(j))
if U!=0{j=U
goto M
}
goto u
w:X=k
Y=V
Z=W
O:if Z&255==0{goto P
}
aa=1
s=X+aa
ab=int32(*_i8(a,uint32(s)))
aE=Fn14713(m,ab)
a=m.M
t=Y+aa
aF=int32(*_i8(a,uint32(t)))
aG=Fn14713(m,aF)
a=m.M
if aE==aG{X=s
Y=t
Z=ab
goto O
}
ac=s
ad=t
goto x
P:af=0
goto A
y:ae=1
goto z
B:l=ag
Q:ah= *_i32(a,uint32(l)+4)
if ah==0{goto R
}
aJ= *_i32(a,uint32(ah))
if aJ==36{u=l
goto D
}
R:ai= *_i32(a,uint32(l))
if ai!=0{l=ai
goto Q
}
goto C
G:y=n
z=w
A=8504968
ao=an
S:if ao&255==0{e=o
goto c
}
if y==0{e=o
goto c
}
B=1
ap=y-B
aq=int32(*_i8(a,uint32(z)))
aS=Fn14713(m,aq)
a=m.M
aT=int32(*_i8(a,uint32(A)))
aU=Fn14713(m,aT)
a=m.M
if aU==aS{y=ap
z=z+B
A=A+B
ao=aq
goto S
}
ar=ap
goto H
}
func Fn14764(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,k,l,d,n,o,p,e,q,f,r,s,g int32
var t,u,v,b,w int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l0==0{b=c
goto b
}
if l1==0{b=c
goto b
}
if l2==0{b=c
goto b
}
k= *_i32(a,uint32(l0)+312)
l= *_i32(a,uint32(l0)+300)
d=Fn14470(m,l0,l2,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[113]))=d
o= *_i32(a,uint32(l0)+472)
if o==0{goto c
}
p= *_i32(a,uint32(l0)+464)
if p!=0{goto c
}
e=0
Fn14503(m,l0,e,e,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d:Fn14481(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[113]))=0
g= *_i32(a,uint32(l0)+uint32(_consts[108]))
t= *_i32(a,uint32(g))
u= *_i32(a,uint32(t)+8)
m.T0[u].(func(*base.Module,int32,int32))(m,g,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=1
b:w=m.G0
m.G0=w+32
return b
e:base.Wasm_trap_unreachable()
for{}
a:return 0
c:f=0
Fn14484(m,l0,f,f,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto d
goto d
}
func Fn14800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,s,c,h,i,d,t,e,j,u,v,w,f,k,g,l int32
var n,o,x,p,y,q,r int32
b=0
s=int32(*_u8(a,uint32(l0)+1))
if uint32(l2)<=uint32(s){goto a
}
r=b
b:return r
a:if l2!=0{goto c
}
l=b
n=b
d:o=n<<2
x= *_i32(a,uint32(l1+o))
p=0
y=int32(*_u8(a,uint32(l0+4+o)))
q=l|base.B2i32(x!=p)&base.B2i32(y==p)
e:r=base.B2i32(q==0)
goto b
c:c=l0+8
h=b
i=b
d=l1
f:t=int32(*_u8(a,uint32(c)))
e=0
j=4
u= *_i32(a,uint32(d+j))
v=int32(*_u8(a,uint32(c-j)))
w= *_i32(a,uint32(d))
f=base.B2i32(t==e)&base.B2i32(u!=e)|(h|base.B2i32(v==e)&base.B2i32(w!=e))
k=8
g=i+2
if(l2+1)&-2!=g{c=c+k
h=f
i=g
d=d+k
goto f
}
if l2&1!=0{q=f
goto e
}
l=f
n=g
goto d
}
func Fn15010(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,c,n,e,d,o,p,f,q,r,s,t,g,h int32
var u,v,i,b,w int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
c= -2
if l0==0{b=c
goto a
}
n= *_i32(a,uint32(l0)+32)
if n==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+36)
if e==0{b=c
goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{b=c
goto a
}
o= *_i32(a,uint32(d))
if o!=l0{b=c
goto a
}
p= *_i32(a,uint32(d)+4)
if 31<uint32(p-16180){b=c
goto a
}
f= *_i32(a,uint32(d)+56)
if f!=0{goto c
}
g=d
h=e
d:u= *_i32(a,uint32(l0)+40)
m.T0[h].(func(*base.Module,int32,int32))(m,u,g)
a=m.M
v=m.ExcPending
if v!=0{goto e
}
i=0
*_i32(a,uint32(l0)+28)=i
b=i
a:w=m.G0
m.G0=w+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:q= *_i32(a,uint32(l0)+40)
m.T0[e].(func(*base.Module,int32,int32))(m,q,f)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(l0)+36)
t= *_i32(a,uint32(l0)+28)
g=t
h=s
goto d
}
e:return 0
}
func Fn15015(m*base.Module,l0 int32){a:=m.M
var b,c,d,i,j,e,k,l,f,g,n,o,p,q,h int32
b= *_i32(a,uint32(l0)+uint32(_consts[114]))
if b==16{goto a
}
if b<8{goto b
}
g= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=g+1
n= *_i32(a,uint32(l0)+8)
o=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
*_u8(a,uint32(g+n))=uint8(o)
p=int32(*_u8(a,uint32(l0)+uint32(_consts[116])))
*_u16(a,uint32(l0)+uint32(_consts[115]))=uint16(p)
q= *_i32(a,uint32(l0)+uint32(_consts[114]))
h=q-8
c: *_i32(a,uint32(l0)+uint32(_consts[114]))=h
b:return
a:c= *_i32(a,uint32(l0)+20)
d=1
*_i32(a,uint32(l0)+20)=c+d
i= *_i32(a,uint32(l0)+8)
j=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
*_u8(a,uint32(c+i))=uint8(j)
e= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=e+d
k= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(l0)+uint32(_consts[116])))
*_u8(a,uint32(e+k))=uint8(l)
f=0
*_u16(a,uint32(l0)+uint32(_consts[115]))=uint16(f)
h=f
goto c
}
func Fn15107(m*base.Module){a:=m.M
var j,b,f,g,d,k,h,l,e,n,c,o int32
var i,p,q int64
_=o
j=m.G0
b=j-16
m.G0=b
f=Fn37754(m,28159900,8)
a=m.M
if f!=0{goto b
}
g=0
c:if g==0{goto a
}
d:d= *(*int32)(unsafe.Add(a,_consts[21]))
if d!=27{goto e
}
e=Fn37754(m,28159900,8)
a=m.M
if e!=0{goto f
}
g:if e!=0{goto d
}
a:m.G0=b+16
return
b: *(*int32)(unsafe.Add(a,_consts[21]))=f
g= -1
goto c
h:n=m.G0
c=n-16
m.G0=c
*_i64(a,uint32(c)+8)=0
i=1000000000
o=Fn37745(m,0,i,c+8)
a=m.M
p= *_i64(a,uint32(c)+8)
q=base.I64_div_u_s(p,i)
m.G0=c+16
*(*int32)(unsafe.Add(a,_consts[117]))=base.I32_rotl(b+12,int32(24))^ -1348992595
*(*int32)(unsafe.Add(a,_consts[118]))=base.I32_wrap_i64(q)^2635520
goto a
e:if d==52{goto h
}
*_i32(a,uint32(b))=d
k=m.G0
h=k-16
m.G0=h
*_i32(a,uint32(h)+12)=b
Fn15161(m,9771960,b)
a=m.M
l=m.ExcPending
if l!=0{goto i
}
base.Wasm_trap_unreachable()
for{}
i:return
f: *(*int32)(unsafe.Add(a,_consts[21]))=e
goto g
}
func Fn15288(m*base.Module,l0 int32,l1 int32){c:=m.M
var i,d,j,b,k,l,g,f,h,a,e,n int32
i=m.G0
d=i-16
m.G0=d
if l0==0{goto b
}
j= *(*int32)(unsafe.Add(c,uint32(l0)+36))
b=Fn15287(m,j,l1)
c=m.M
k=m.ExcPending
if k!=0{goto c
}
switch b-1524{case 0:goto g
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto d
case 19:f=2
goto e
default:}
if b==0{goto b
}
if b!=1500{goto d
}
g:l= *(*int32)(unsafe.Add(c,uint32(l0)+104))
if l!=0{goto h
}
g=1
i:f=g
e:switch b-1{case 0:goto j
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto k
case 3:goto l
case 4:goto m
case 5:h=8883099
goto n
case 6:goto o
case 7:goto p
case 8:goto q
case 17:goto r
case 18:goto s
case 19:goto t
case 20:goto u
case 22:goto v
case 23:goto w
case 24:goto x
case 31:goto y
case 32:goto z
case 33:goto A
case 35,36:goto B
case 37:goto C
case 38:goto D
case 42:goto E
case 43:goto F
case 45:goto G
case 47:goto H
case 48:goto I
case 49:goto J
case 50:goto K
case 51:goto L
case 53:goto M
case 54:goto N
case 55:goto O
case 56:goto P
case 58:goto Q
case 59:goto R
case 60:goto S
case 61:goto T
case 63:goto U
case 66:goto V
case 68:goto W
case 69:goto X
case 70:goto Y
case 72:goto Z
case 73:goto aa
case 74:goto ab
case 77:goto ac
case 78:goto ad
case 79:goto ae
case 80:goto af
case 81:goto ag
case 82:goto ah
case 83:goto ai
case 84:goto aj
case 85:goto ak
case 87:goto al
case 88:goto am
case 91:goto an
case 94:goto ao
case 95:goto ap
case 109:goto aq
case 113:goto ar
case 114:goto f
case 115:goto as
case 116:goto at
case 117:goto au
default:}
switch b-1500{case 0:goto av
case 1:goto aw
case 2:goto ax
case 3:goto ay
case 4:goto az
case 5:goto aA
case 6:goto aB
case 7:goto aC
case 8:goto aD
case 9:goto aE
case 10:goto aF
case 11:goto aG
case 12:goto aH
case 13:goto aI
case 14:goto aJ
case 15:goto f
case 16:goto aK
case 17:goto aL
case 18:goto aM
case 19:goto aN
case 20:goto aO
case 21:goto aP
case 22:goto aQ
case 23:goto aR
case 24:goto aS
case 25:goto aT
case 26:goto aU
case 27:goto aV
case 28:goto aW
case 29:goto aX
case 30:goto aY
case 31:goto aZ
case 32:goto a0
case 33:goto a1
case 34:goto a2
case 35:goto a3
case 36:goto a4
case 37:goto a5
case 38:goto a6
case 39:goto a7
case 40:goto a8
case 41:goto a9
case 42:goto ba
case 43:goto bb
case 44:goto bc
case 45:goto bd
case 46:goto be
case 47:goto bf
case 48:goto bg
case 49:goto bh
case 50:goto bi
case 51:goto bj
case 52:goto bk
case 53:goto bl
case 54:goto bm
case 55:goto bn
case 56:goto bo
case 57:goto bp
default:}
k:h=8965022
n:a=h
a:e=0
*(*int32)(unsafe.Add(c,uint32(d)+4))=e
*(*int32)(unsafe.Add(c,uint32(d)))=a
Fn15275(m,l0,8,b,f,e,e,e,e,9742251,d)
c=m.M
n=m.ExcPending
if n!=0{goto c
}
b:m.G0=d+16
return
d:f=3
goto e
c:return
h:g=2
goto i
bp:a=8787806
goto a
bo:a=8409473
goto a
bn:a=8901728
goto a
bm:a=8901802
goto a
bl:a=8806164
goto a
bk:a=9045684
goto a
bj:a=9039155
goto a
bi:a=8512433
goto a
bh:a=8647886
goto a
bg:a=8794115
goto a
bf:a=8452425
goto a
be:a=8647964
goto a
bd:a=8647644
goto a
bc:a=8645848
goto a
bb:a=8396465
goto a
ba:a=8807967
goto a
a9:a=8453898
goto a
a8:a=8546509
goto a
a7:a=8808976
goto a
a6:a=8778283
goto a
a5:a=8959337
goto a
a4:a=8925436
goto a
a3:a=9027454
goto a
a2:a=8545182
goto a
a1:a=8730351
goto a
a0:a=9032687
goto a
aZ:a=8394202
goto a
aY:a=8400999
goto a
aX:a=9035292
goto a
aW:a=8992767
goto a
aV:a=8994910
goto a
aU:a=8954023
goto a
aT:a=8645244
goto a
aS:a=8400506
goto a
aR:a=8992791
goto a
aQ:a=8778210
goto a
aP:a=8842196
goto a
aO:a=8825046
goto a
aN:a=8572677
goto a
aM:a=8592207
goto a
aL:a=8401125
goto a
aK:a=8644837
goto a
aJ:a=8796114
goto a
aI:a=8544986
goto a
aH:a=8959873
goto a
aG:a=8545393
goto a
aF:a=8533453
goto a
aE:a=8646801
goto a
aD:a=9074315
goto a
aC:a=8586881
goto a
aB:a=9065352
goto a
aA:a=8398486
goto a
az:a=8965354
goto a
ay:a=8638062
goto a
ax:a=8953029
goto a
aw:a=9067831
goto a
av:a=8649245
goto a
q:a=8661031
goto a
y:a=8857146
goto a
at:a=8396496
goto a
as:a=8597662
goto a
f:a=8487519
goto a
ar:a=9074777
goto a
af:a=8856671
goto a
aq:a=8842295
goto a
ap:a=8741849
goto a
ak:a=8807405
goto a
aj:a=9076110
goto a
m:a=8488001
goto a
l:a=8394469
goto a
ac:a=9572346
goto a
ad:a=8938641
goto a
z:a=9599145
goto a
A:a=9581444
goto a
ab:a=9576886
goto a
aa:a=9002826
goto a
S:a=9039574
goto a
v:a=9577189
goto a
ag:a=8926623
goto a
P:a=9038780
goto a
O:a=9051539
goto a
Q:a=9048598
goto a
ao:a=9038396
goto a
R:a=8507841
goto a
au:a=8507981
goto a
ah:a=9038705
goto a
Z:a=9576873
goto a
u:a=8507920
goto a
N:a=9038859
goto a
M:a=9038897
goto a
W:a=9038742
goto a
L:a=9038819
goto a
K:a=8730860
goto a
V:a=8730820
goto a
J:a=8730778
goto a
an:a=9023870
goto a
ai:a=9051353
goto a
I:a=8731552
goto a
H:a=8913724
goto a
U:a=8939402
goto a
G:a=8937370
goto a
ae:a=9525911
goto a
Y:a=8845089
goto a
X:a=8845402
goto a
T:a=8482982
goto a
F:a=9038962
goto a
E:a=9038932
goto a
C:a=8580054
goto a
D:a=9039038
goto a
al:a=8507878
goto a
B:a=9039009
goto a
am:a=8690002
goto a
x:a=9577214
goto a
w:a=8938179
goto a
t:a=8836639
goto a
s:a=8836601
goto a
r:a=8487946
goto a
j:a=8647430
goto a
p:a=8884539
goto a
o:a=8883134
goto a
}
func Fn15347(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,d,h,i,o,j,p,k,q,l,r,e,n,s int32
var t,b int32
c=0
if l1==c{b=c
goto a
}
f=0
*_i32(a,uint32(l1))=f
if l0==f{b=c
goto a
}
g=int32(*_u8(a,uint32(l0)))
if g==58{b=c
goto a
}
d=1
h=g
c:i=h&255
if i==0{b=c
goto a
}
if i!=58{goto d
}
j=l0+d
p=int32(*_u8(a,uint32(j)))
if p==0{b=c
goto a
}
k=Fn15577(m,l0,d-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l1))=k
if k==0{b=c
goto a
}
l=Fn15578(m,j)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if l!=0{b=l
goto a
}
e=0
n= *_i32(a,uint32(l1))
if n==e{b=e
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[s].(func(*base.Module,int32))(m,n)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1))=0
b=e
a:return b
d:o=int32(*_u8(a,uint32(l0+d)))
d=d+1
h=o
goto c
b:return 0
}
func Fn15350(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,C,o,d,p,q,D,b,r,s,t,u,v,w,E,g int32
var e,h,x,y,z,A,F,i,c,j,k,B,G,l,n int32
if l0==0{goto f
}
if l1==0{d=l0
goto b
}
f=l0
g:C=int32(*_u8(a,uint32(f)))
o=C-9
if 23<uint32(o){d=f
goto b
}
if int32(1)<<(uint(o)%32)&8388627==0{d=f
goto b
}
f=f+1
goto g
f:return-1
b:p=1
q= -1
D=m.G0
b=D-16
m.G0=b
r=58
s=int32(*_i8(a,uint32(d)))
if s<0{goto h
}
u=s&255
if r==u{c=d
goto a
}
*_i32(a,uint32(b)+12)=1
v=u
i:w=0
E=Fn15206(m,v,w)
a=m.M
if E==0{c=d
goto a
}
g= *_i32(a,uint32(b)+12)
if uint32(q)<uint32(g){goto d
}
e=d+g
h=q-g
j:x=int32(*_i8(a,uint32(e)))
if 0<=x{goto k
}
*_i32(a,uint32(b)+12)=4
z=Fn15595(m,e,b+12)
a=m.M
if z<0{c=e
goto a
}
A=z
l:F=Fn15205(m,A,w)
a=m.M
if F==0{c=e
goto a
}
i= *_i32(a,uint32(b)+12)
if uint32(h)<uint32(i){goto d
}
e=e+i
h=h-i
goto j
c:return n
m:if c==0{n=p
goto c
}
if d==c{n=p
goto c
}
if l1!=0{goto n
}
G=int32(*_u8(a,uint32(c)))
l=G
e:n=base.B2i32(l&255!=0)
goto c
a:m.G0=b+16
goto m
h: *_i32(a,uint32(b)+12)=4
t=Fn15595(m,d,b+12)
a=m.M
if 0<=t{v=t
goto i
}
c=d
goto a
d:c=0
goto a
k:y=x&255
if r==y{c=e
goto a
}
*_i32(a,uint32(b)+12)=1
A=y
goto l
n:j=c
o:k=int32(*_u8(a,uint32(j)))
B=k-9
if 23<uint32(B){l=k
goto e
}
if int32(1)<<(uint(B)%32)&8388627==0{l=k
goto e
}
j=j+1
goto o
}
func Fn15352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,C,p,d,q,r,g,D,b,s,t,u,v,w,E,h int32
var e,i,x,y,z,A,F,j,c,k,l,B,G,n,o int32
if l0==0{goto f
}
if l1==0{d=l0
goto b
}
f=l0
g:C=int32(*_u8(a,uint32(f)))
p=C-9
if 23<uint32(p){d=f
goto b
}
if int32(1)<<(uint(p)%32)&8388627==0{d=f
goto b
}
f=f+1
goto g
f:return-1
b:q=1
r= -1
g=0
D=m.G0
b=D-16
m.G0=b
s=int32(*_i8(a,uint32(d)))
if s<g{goto h
}
u=s&255
if g==u{c=d
goto a
}
*_i32(a,uint32(b)+12)=1
v=u
i:w=0
E=Fn15206(m,v,w)
a=m.M
if E==0{c=d
goto a
}
h= *_i32(a,uint32(b)+12)
if uint32(r)<uint32(h){goto d
}
e=d+h
i=r-h
j:x=int32(*_i8(a,uint32(e)))
if 0<=x{goto k
}
*_i32(a,uint32(b)+12)=4
z=Fn15595(m,e,b+12)
a=m.M
if z<0{c=e
goto a
}
A=z
l:F=Fn15205(m,A,w)
a=m.M
if F==0{c=e
goto a
}
j= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(j){goto d
}
e=e+j
i=i-j
goto j
c:return o
m:if c==0{o=q
goto c
}
if d==c{o=q
goto c
}
if l1!=0{goto n
}
G=int32(*_u8(a,uint32(c)))
n=G
e:o=base.B2i32(n&255!=0)
goto c
a:m.G0=b+16
goto m
h: *_i32(a,uint32(b)+12)=4
t=Fn15595(m,d,b+12)
a=m.M
if 0<=t{v=t
goto i
}
c=d
goto a
d:c=0
goto a
k:y=x&255
if g==y{c=e
goto a
}
*_i32(a,uint32(b)+12)=1
A=y
goto l
n:k=c
o:l=int32(*_u8(a,uint32(k)))
B=l-9
if 23<uint32(B){n=l
goto e
}
if int32(1)<<(uint(B)%32)&8388627==0{n=l
goto e
}
k=k+1
goto o
}
func Fn15504(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,h,u,e,i,v,w,b,j,c,k,d,x,l int32
var n,f,o,y,p,z,A,g,q,B,C,D int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
if l0!=0{goto e
}
f:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0)+20)
if h!=0{goto g
}
e=0
h:i= *_i32(a,uint32(l0)+4)
if i!=0{goto i
}
j:b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
if e!=0{goto k
}
p=b
l:z= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[z].(func(*base.Module,int32))(m,p)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a:g= *_i32(a,uint32(l0)+8)
if g!=0{goto m
}
n:B= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto f
g:u= *_i32(a,uint32(h)+80)
e=u
goto h
i:v= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[v].(func(*base.Module,int32))(m,i)
a=m.M
w=m.ExcPending
if w==0{goto j
}
b:return
k:j= -1
if b==0{f=j
goto c
}
c=e
o:if c==0{f=j
goto c
}
k= *_i32(a,uint32(c)+16)
if k!=0{goto p
}
q:n= *_i32(a,uint32(c)+20)
if n!=0{c=n
goto o
}
f=0
c:o=f
r:if o!=0{goto a
}
y= *_i32(a,uint32(l0)+12)
p=y
goto l
p:d=k
s:if uint32(b)<uint32(d+20){goto t
}
x= *_i32(a,uint32(d)+4)
if!(uint32(x)<uint32(b)){o=1
goto r
}
t:l= *_i32(a,uint32(d))
if l!=0{d=l
goto s
}
goto q
m:q=0
*_i32(a,uint32(g)+40)=q
*_i32(a,uint32(g)+48)=q
goto n
}
func Fn15576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var c,k,l,n,a,o,f,g,h,i,e,p,j,q,b,r int32
c=0
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
if l2==0{b=c
goto a
}
a= *(*int32)(unsafe.Add(d,uint32(l2)))
if 0<a{goto c
}
if l3<0{b=c
goto a
}
e=l3
d:p= *(*int32)(unsafe.Add(d,_consts[119]))
j=m.T0[p].(func(*base.Module,int32,int32)int32)(m,l0,l1*e)
d=m.M
q=m.ExcPending
if q!=0{goto e
}
if j==0{b=0
goto a
}
*(*int32)(unsafe.Add(d,uint32(l2)))=e
b=j
a:r=m.G0
m.G0=r+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:if 1000000000<=a{b=c
goto a
}
o=base.I32_div_u_s(int32(2147483647),l1)
if uint32(o)<uint32(a){b=c
goto a
}
f=1000000000
g=1
h=int32(uint32(a+g)>>(uint(g)%32))
if f-h<a{goto f
}
i=h+a
g:e=i
goto d
f:i=f
goto g
e:return 0
}
func Fn15689(m*base.Module,l0 int32)int32{b:=m.M
var a,d,k,h,i,e,l,c,f,n,g,j int32
if l0==0{goto b
}
a=l0
c:d= *(*int32)(unsafe.Add(b,uint32(a)+16))
k= *(*int32)(unsafe.Add(b,uint32(a)+28))
if d==k{goto d
}
e:if d==0{goto f
}
h=d-1
*(*int32)(unsafe.Add(b,uint32(a)+16))=h
i=h
g:e= *(*int32)(unsafe.Add(b,uint32(a)+8))
if e<=0{goto a
}
l= *(*int32)(unsafe.Add(b,uint32(a)+20))
c=e-1
f=l+e<<3-4
h:n= *(*int32)(unsafe.Add(b,uint32(f)))
if n<=i{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
g=1
if uint32(g)<uint32(c+g){c=c-g
f=f-8
goto h
}
a:j= *(*int32)(unsafe.Add(b,uint32(a)))
if j!=0{a=j
goto c
}
return 0
b:return-1
d: *(*int32)(unsafe.Add(b,uint32(a)+28))= -1
goto e
f:i=0
goto g
}
func Fn15723(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,c,k,h,l,i,n,j,o,d,p,q,r,s int32
var b int32
e=0
if l0==e{b=e
goto a
}
f= *_i32(a,uint32(l0)+64)
if f==0{b=e
goto a
}
g= *_i32(a,uint32(l0)+68)
if g!=0{goto d
}
c=f
e:k= *_i32(a,uint32(c)+4)
switch k-1{case 0,1:goto f
default:case 17:goto g
}
q=Fn15724(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
return q
a:return b
f:s= *_i32(a,uint32(c)+8)
b=s
goto a
g:h= *_i32(a,uint32(c)+12)
if h!=0{b=h
goto a
}
l= *_i32(a,uint32(l0)+88)
i=Fn15102(m,l,8565601,-1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if i!=0{b=i
goto a
}
j= *_i32(a,uint32(l0)+20)
if j!=0{goto h
}
d=0
Fn15147(m,d,d,d,1,d)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
d:c=g
goto e
b:return 0
h:Fn15273(m,j)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn15755(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,z,b,A,j,k,f,g,l,B,n,o,C,D int32
var E,F,G,c,H,p,q,h,i,r,I,s,t,J,K,d int32
var u,L,N,e,v,O int32
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
m.G0=y-32
z= *_i32(a,uint32(l0)+56)
b= *_i32(a,uint32(z+l1<<2))
if b==0{goto a
}
A= *_i32(a,uint32(b)+4)
if uint32(A)<2{goto a
}
j=0
*_i32(a,uint32(b)+4)=j
k= *_i32(a,uint32(b)+24)
if k<=j{goto a
}
f=4
g=k
l=0
f:B= *_i32(a,uint32(b)+28)
n=B+f
o= *_i32(a,uint32(n))
if o<0{e=g
goto c
}
C= *_i32(a,uint32(n-4))
if C!=0{e=g
goto c
}
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+56)
c= *_i32(a,uint32(G+o<<2))
if c==0{goto b
}
H= *_i32(a,uint32(c)+4)
if uint32(H)<2{goto b
}
p=0
*_i32(a,uint32(c)+4)=p
q= *_i32(a,uint32(c)+24)
if q<=p{goto b
}
h=4
i=q
r=0
h:I= *_i32(a,uint32(c)+28)
s=I+h
t= *_i32(a,uint32(s))
if t<0{d=i
goto d
}
J= *_i32(a,uint32(s-4))
if J!=0{d=i
goto d
}
Fn15755(m,l0,t)
a=m.M
K= *_i32(a,uint32(c)+24)
d=K
d:u=r+1
if u<d{h=h+20
i=d
r=u
goto h
}
b:L=m.G0
m.G0=L+32
N= *_i32(a,uint32(b)+24)
e=N
c:v=l+1
if v<e{f=f+20
g=e
l=v
goto f
}
a:O=m.G0
m.G0=O+32
return
e:base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
}
func Fn15853(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,s,T,U,V,W,X,e,d,t,u,v,w,x,y,f int32
var z,A,g,B,C,h,D,E,F,G,i,j,k,l,H,I int32
var n,J,K,L,b,N,o,O,Y,Z,aa,ab,ac,ad,P,p int32
var q,Q,ae,c,r,R,af,ag,ah,ai int32
S=int32(*_u8(a,uint32(l0)+51))
if S&1!=0{goto b
}
s= *_i32(a,uint32(l1)+24)
if s==0{goto g
}
V= *_i32(a,uint32(l0)+24)
if V!=0{goto h
}
e= *_i32(a,uint32(s)+24)
if e!=0{goto i
}
ah= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,ah,1101,9744377,l2,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
b:return
g:T= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,T,1,9738720,l2,0)
a=m.M
U=m.ExcPending
if U==0{return
}
c:return
h:W= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,W,1,9738660,l2,0)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
return
i:d=0
if e==d{c=d
goto a
}
if l2==0{c=d
goto a
}
t= *_i32(a,uint32(e)+4)
if t==0{c=d
goto a
}
u= *_i32(a,uint32(e)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l2)))
if x!=0{goto j
}
h=w
D=v
k:E= *_i32(a,uint32(e))
F=h*81
G=7
i=5
j=base.I32_rotl(F+base.I32_rotl(D+h*9,G)*i,G)*i
k=j^F+base.I32_rotl(j,int32(14))
l=k^j+base.I32_rotl(k,int32(26))
H=l^k+base.I32_rotl(l,i)
I=H^l+base.I32_rotl(H,int32(24))
n=t-1
J=I&n
K=E+J*20
L= *_i32(a,uint32(K))
if L==0{c=d
goto a
}
b=K
N=L
o=0
l:if N!=I|-2147483648{goto d
}
O= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(e)+12)
if Y==0{goto e
}
if l2!=O{goto e
}
Z= *_i32(a,uint32(b)+8)
if Z!=0{goto e
}
aa= *_i32(a,uint32(b)+12)
if aa==0{goto f
}
e:ab=Fn37990(m,O,l2)
a=m.M
if ab!=0{goto d
}
ac= *_i32(a,uint32(b)+8)
if ac!=0{goto d
}
ad= *_i32(a,uint32(b)+12)
if ad==0{goto f
}
d:P=o+(J+1)
if P&n!=0{goto m
}
p=E
n:q= *_i32(a,uint32(p))
if q==0{c=d
goto a
}
Q=o+1
if uint32(Q)<=uint32((P-q)&n){b=p
N=q
o=Q
goto l
}
c=d
a:if c!=0{goto o
}
af= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,af,1101,9744377,l2,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
return
j:y=x
f=l2+1
z=w
A=v
p:g=(z+y&255)*9
B=base.I32_rotl(g+A,int32(7))*5
C=int32(*_u8(a,uint32(f)))
if C!=0{y=C
f=f+1
z=g
A=B
goto p
}
h=g
D=B
goto k
q:ae= *_i32(a,uint32(b)+16)
c=ae
goto a
f:goto q
m:p=b+20
goto n
o:r=l0
r: *_i32(a,uint32(r)+24)=c
R= *_i32(a,uint32(r)+44)
if R!=0{r=R
goto r
}
goto b
goto b
}
func Fn15952(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,c,i,f,j,k,l,d,n,e,o,p int32
g= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,204)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
base.MemoryFill(m,b+4,int32(0),int32(200))
*_i32(a,uint32(b))=2
f=Fn15095(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+156)=f
if f==0{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[120]))
d=m.T0[l].(func(*base.Module,int32)int32)(m,12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto d
}
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+180)=d
return b
a:return 0
b:c=0
Fn15147(m,c,c,c,17,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:Fn15886(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
d:e=0
Fn15147(m,e,e,e,16,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+180)=0
Fn15886(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
}
func Fn16236(m*base.Module,l0 int32)int32{a:=m.M
var f,A,h,d,o,B,b,p,q,r,s,t,u,C,j,e int32
var k,v,w,x,y,D,l,c,E,n,z,F,i,G,H,I int32
var g int32
f=0
A=m.G0
h=A-16
m.G0=h
if l0==f{g=f
goto b
}
d= *_i32(a,uint32(l0))
if d==0{g=f
goto b
}
o=50000
B=m.G0
b=B-16
m.G0=b
p=58
q=int32(*_i8(a,uint32(d)))
if q<0{goto f
}
s=q&255
if p==s{c=d
goto a
}
*_i32(a,uint32(b)+12)=1
t=s
g:u=0
C=Fn15206(m,t,u)
a=m.M
if C==0{c=d
goto a
}
j= *_i32(a,uint32(b)+12)
if uint32(o)<uint32(j){goto c
}
e=d+j
k=o-j
h:v=int32(*_i8(a,uint32(e)))
if 0<=v{goto i
}
*_i32(a,uint32(b)+12)=4
x=Fn15595(m,e,b+12)
a=m.M
if x<0{c=e
goto a
}
y=x
j:D=Fn15205(m,y,u)
a=m.M
if D==0{c=e
goto a
}
l= *_i32(a,uint32(b)+12)
if uint32(k)<uint32(l){goto c
}
e=e+l
k=k-l
goto h
b:m.G0=h+16
return g
k:if c==0{goto l
}
n= *_i32(a,uint32(l0))
if c==n{g=f
goto b
}
z=Fn15577(m,n,c-n)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if z!=0{goto e
}
*_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{goto e
}
G= *_i32(a,uint32(i)+132)
H= *_i32(a,uint32(i)+128)
Fn15147(m,G,0,H,12,i+136)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
e: *_i32(a,uint32(l0))=c
g=z
goto b
a:m.G0=b+16
goto k
f: *_i32(a,uint32(b)+12)=4
r=Fn15595(m,d,b+12)
a=m.M
if 0<=r{t=r
goto g
}
c=d
goto a
c:c=0
goto a
i:w=v&255
if p==w{c=e
goto a
}
*_i32(a,uint32(b)+12)=1
y=w
goto j
l: *_i32(a,uint32(h))=8738576
Fn16140(m,l0,7,9742251,h)
a=m.M
E=m.ExcPending
if E==0{g=f
goto b
}
d:return 0
}
func Fn16237(m*base.Module,l0 int32)int32{a:=m.M
var f,A,h,d,p,j,B,b,q,r,s,t,u,C,k,e int32
var l,v,w,x,y,D,n,c,E,o,z,F,i,G,H,I int32
var g int32
f=0
A=m.G0
h=A-16
m.G0=h
if l0==f{g=f
goto b
}
d= *_i32(a,uint32(l0))
if d==0{g=f
goto b
}
p=50000
j=0
B=m.G0
b=B-16
m.G0=b
q=int32(*_i8(a,uint32(d)))
if q<j{goto f
}
s=q&255
if j==s{c=d
goto a
}
*_i32(a,uint32(b)+12)=1
t=s
g:u=0
C=Fn15206(m,t,u)
a=m.M
if C==0{c=d
goto a
}
k= *_i32(a,uint32(b)+12)
if uint32(p)<uint32(k){goto c
}
e=d+k
l=p-k
h:v=int32(*_i8(a,uint32(e)))
if 0<=v{goto i
}
*_i32(a,uint32(b)+12)=4
x=Fn15595(m,e,b+12)
a=m.M
if x<0{c=e
goto a
}
y=x
j:D=Fn15205(m,y,u)
a=m.M
if D==0{c=e
goto a
}
n= *_i32(a,uint32(b)+12)
if uint32(l)<uint32(n){goto c
}
e=e+n
l=l-n
goto h
b:m.G0=h+16
return g
k:if c==0{goto l
}
o= *_i32(a,uint32(l0))
if c==o{g=f
goto b
}
z=Fn15577(m,o,c-o)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if z!=0{goto e
}
*_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{goto e
}
G= *_i32(a,uint32(i)+132)
H= *_i32(a,uint32(i)+128)
Fn15147(m,G,0,H,12,i+136)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
e: *_i32(a,uint32(l0))=c
g=z
goto b
a:m.G0=b+16
goto k
f: *_i32(a,uint32(b)+12)=4
r=Fn15595(m,d,b+12)
a=m.M
if 0<=r{t=r
goto g
}
c=d
goto a
c:c=0
goto a
i:w=v&255
if j==w{c=e
goto a
}
*_i32(a,uint32(b)+12)=1
y=w
goto j
l: *_i32(a,uint32(h))=8738576
Fn16140(m,l0,7,9742251,h)
a=m.M
E=m.ExcPending
if E==0{g=f
goto b
}
d:return 0
}
func Fn16721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,g,h,i,j,k,l,n,e,o,p,f,b,q,r,s int32
var t,u,c int32
var v int64
*_i32(a,uint32(l4))=0
d= *_i32(a,uint32(l2)+12)
g= *_i32(a,uint32(l0)+2492)
h=Fn18870(m,l1,base.I64_extend_i32_u(l3),1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
v=int64(*_u32(a,uint32(l2)+4))
j=Fn18870(m,l1,v,2)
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
e= *_i32(a,uint32(l0)+2484)
if e!=0{goto d
}
e:f=1
if g!=0{goto f
}
b=d
g:if b==0{c=f
goto c
}
q=Fn18856(m,l1,b,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{c=f
goto c
}
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9125522,1578,8496847)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
c:return c
a:return 0
d:o=Fn18855(m,l1,e,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
goto e
f:b=d+1024
goto g
}
func Fn16793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,d,j,k,l,n,o,e,p,q,r,s,t int32
var u,b,v,c int32
var w int64
f=int32(*_u8(a,uint32(l0)+2252))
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
d=Fn16749(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if uint32(d)<2{c=d
goto d
}
b:k=Fn18870(m,l1,1,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto c
}
n=Fn18859(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
e=1
w=int64(*_u8(a,uint32(l0)+2252))
p=Fn18870(m,l1,w,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
r=Fn18860(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{c=e
goto d
}
c:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121362,148,8762476)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=b
d:return c
e:return 2
a:return 0
}
func Fn16951(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,p,q,r,d,s int32
var t,u,e int32
f= *_i32(a,uint32(l0)+2636)
if f!=0{goto b
}
g=Fn16317(m,l0,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
b=Fn17984(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+2636)=b
if b==0{goto d
}
n= *_i32(a,uint32(l0)+296)
o=Fn17999(m,b,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto e
}
Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133899,2828,9153441)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+2636)
Fn17985(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
*_i32(a,uint32(l0)+2636)=e
return e
b:return 1
a:return 0
c:return 0
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133899,2823,9153441)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
e:return 1
}
func Fn17012(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,a,h,i,j,k,e,l,n,c,o,p,f,q,r,d int32
g=m.G0
a=g-16
m.G0=a
h= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=h
i=Fn17043(m,a+12,a+8,a+4,a,l2)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i&128!=0{goto c
}
k= *(*int32)(unsafe.Add(b,uint32(a)+4))
if k==6{goto d
}
e=116
e:Fn17928(m)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9122547,242,9197158)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
Fn17930(m,13,e,c,c)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
d=c
b:m.G0=a+16
return d
d:p= *(*int32)(unsafe.Add(b,uint32(a)+8))
f=Fn17013(m,l0,a+12,p)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto f
}
r= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l1)))=r
d=f
goto b
a:return 0
c:e=102
goto e
f:d=0
goto b
}
func Fn17142(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,d,l,n,o,p,q,r int32
c=Fn19055(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
c:return 0
a:return 0
b:b=Fn17099(m,24126696)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto d
}
e:Fn17094(m,b,24126696)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d:if l1== -1{goto f
}
k= *_i32(a,uint32(b)+4)
if k==0{goto g
}
h:n= *_i32(a,uint32(b))
Fn17014(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=c
if l1==0{goto i
}
p= *_i32(a,uint32(b)+4)
Fn17036(m,p,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return b
f:g= *_i32(a,uint32(b))
Fn17014(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=c
i= *_i32(a,uint32(b)+4)
Fn17124(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=0
return b
j: *_i32(a,uint32(b))=0
goto e
g:d=Fn17099(m,24126376)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto j
}
goto h
i:return b
}
func Fn17182(m*base.Module,l0 int32)int32{a:=m.M
var b,i,c,d,j,k,e,f,l,n,o,p,g,h int32
b=Fn18827(m,32,9130557,47)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto b
}
h=0
c:return h
a:return 0
b:c=4096
*_i32(a,uint32(b))=c
d=Fn18826(m,c,9130557,52)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto d
}
e=4096
*_i32(a,uint32(b)+4)=e
f=Fn18826(m,e,9130557,58)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+20)=f
if f==0{goto e
}
*_i32(a,uint32(l0)+40)=b
g=1
*_i32(a,uint32(l0)+20)=g
*_i32(a,uint32(l0)+28)=0
h=g
goto c
d:Fn18829(m,b,9130557,54)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
e:n= *_i32(a,uint32(b)+8)
Fn18829(m,n,9130557,60)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,b,9130557,61)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
}
func Fn17258(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,e,j,k,d,b,l,f,c,g,n int32
var o,p int64
if l0==0{goto b
}
if l1<0{goto c
}
d=l1
d:b=Fn17197(m,24127388)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto e
}
f= *_i32(a,uint32(b)+40)
c= *_i32(a,uint32(f))
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c))=d
g= *_i32(a,uint32(f)+4)
o= *_i64(a,uint32(c)+8)
*_i64(a,uint32(g)+8)=o
p= *_i64(a,uint32(c))
*_i64(a,uint32(g))=p
*_i32(a,uint32(b)+36)=0
n= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=n|512
return b
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9126314,90,8863616)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=0
Fn17930(m,32,786690,e,e)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:k=Fn37997(m,l0)
a=m.M
d=k
goto d
e:return 0
}
func Fn17449(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,p,e,b,q,c,r,s,t,i,u,j,f,k,l,g int32
var n,v,o,w,h int32
_=s
d=0
p=m.G0
e=p-16
m.G0=e
b=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l2,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b<=0{h=d
goto b
}
c=Fn18826(m,b,9124952,44)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{h=d
goto b
}
*_i32(a,uint32(e)+12)=c
s=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l2,e+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=Fn17210(m,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=i{goto d
}
c:o=1
e:Fn18829(m,c,9124952,62)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=o
b:m.G0=e+16
return h
a:return 0
d:j=0
f=i
k=b
f:if f<=0{o=d
goto e
}
l=j+f
g=k-f
n=Fn17210(m,l1,c+l,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if n!=g{j=l
f=n
k=g
goto f
}
goto c
goto c
}
func Fn17563(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,e,c,k,f,l,d,n,g,o,h,p,q,r int32
var s int32
b=0
i=Fn17205(m,l0,128,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 0<=i{goto c
}
d:return-1
a:return 0
c:e=0
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l1))=e
c=b
e:k= *_i32(a,uint32(l2))
f=k+10240
*_i32(a,uint32(l2))=f
l= *_i32(a,uint32(l1))
d=Fn18828(m,l,f,9132289,965)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto b
}
*_i32(a,uint32(l1))=d
g=Fn17207(m,l0,d+c,10240)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g<=0{goto b
}
h=g+c
p=Fn17216(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=1{c=h
goto e
}
*_i32(a,uint32(l2))=h
return 1
b:r= *_i32(a,uint32(l1))
Fn18829(m,r,9132289,980)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=0
goto d
}
func Fn17673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,y,j,z,b,A,k,g,d,B,c,l,n,o int32
var C,D,h,i,p,q,r,s,t,e,f,E,F,u,G,H int32
var I,J,K,L,N int32
_=A
v=Fn17777(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto e
}
b= *_i32(a,uint32(l1)+16)
A=24142280
if b==0{goto f
}
g= *_i32(a,uint32(b)+12)
if g!=0{goto g
}
d=1
h:B= *(*int32)(unsafe.Add(a,_consts[121]))
if g!=B{e=d
goto b
}
c= *_i32(a,uint32(b)+4)
l= *(*int32)(unsafe.Add(a,_consts[122]))
if l<c{e=d
goto b
}
if g!=0{goto i
}
n= -1
j:if c<l{goto d
}
if c<=0{goto k
}
o=c<<2-4
C= *_i32(a,uint32(b))
D= *(*int32)(unsafe.Add(a,_consts[123]))
h=o+C
i=D+o
p=c+1
l:q= *_i32(a,uint32(h))
r= *_i32(a,uint32(i))
if uint32(r)<uint32(q){e=d
goto b
}
if uint32(q)<uint32(r){goto d
}
s=4
t=p-1
if 2<=t{h=h-s
i=i-s
p=t
goto l
}
f=0
c:if f!=0{goto m
}
if l2!=0{goto n
}
o:if l3!=0{goto p
}
q:return 1
a:return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9127586,326,8586123)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,16,106,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
f:if b!=0{goto r
}
k=1
s:f=k
goto c
r:k= -1
goto s
g:d= -1
goto h
b:f=e
goto c
i:n=1
goto j
d:e=n
goto b
k:f=0
goto c
m:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9127586,331,8586123)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
u=0
Fn17930(m,16,786689,u,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
n:H= *_i32(a,uint32(l1)+8)
I=Fn17312(m,l2,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{*_i32(a,uint32(l2)+12)=0
goto o
}
return 0
p:K= *_i32(a,uint32(l1)+12)
L=Fn17312(m,l3,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{*_i32(a,uint32(l3)+12)=0
goto q
}
return 0
}
func Fn17724(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,b,d,j,k,l,n,o,p,e,q,r,s,t,u int32
var v,f,w,x,g,y,z,h int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=b+12
if d!=0{goto b
}
c:if b!=0{goto d
}
e:p= *_i32(a,uint32(b))
e=Fn17723(m,p,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e!=0{goto f
}
g=0
g:Fn17726(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=c
h:m.G0=b+16
return h
b:j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(j)+8)
*_i32(a,uint32(d))=k
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l))
*_i32(a,uint32(b+8))=n
goto c
d:o= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=o
goto e
a:return 0
i:z= *_i32(a,uint32(b)+4)
h=z
goto h
f:r= *_i32(a,uint32(b)+8)
s=Fn17699(m,b+4,b+12,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto i
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132419,833,9365942)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=0
Fn17930(m,16,142,f,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+4)
g=x
goto g
}
func Fn18169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,k,l,e,n,b,c,o,f,g,p,d,q,r,s,h int32
var i int32
if l2!=0{goto d
}
e:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9126178,122,8821490)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,13,219,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
f:b= *_i32(a,uint32(l0))
if b!=0{f=b
goto b
}
c=Fn17308(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=c
if c!=0{f=c
goto b
}
return 0
d:j=int32(*_i8(a,uint32(l1)))
if 0<=j{goto f
}
goto e
a:return 0
b:g=Fn17317(m,l1,l2,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b|g!=0{goto g
}
d= *_i32(a,uint32(l0))
if d!=0{goto h
}
i=0
i:return i
g:return base.B2i32(g!=0)
h:q=int32(*_u8(a,uint32(l5)+20))
if q&1!=0{goto j
}
Fn17307(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:h=0
*_i32(a,uint32(l0))=h
i=h
goto i
j:Fn17305(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn18340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,c,i,b,j,f,k,l,n,o,p,q,r,s,t,h int32
var d,u,g int32
var v int64
e=l4
c=0
i=m.G0
b=i-32
m.G0=b
j=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
*_u8(a,uint32(b)+24)=uint8(j)
v= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(b)+16)=v
if 255<uint32(e){g=c
goto c
}
*_u8(a,uint32(b)+15)=uint8(e)
*_u8(a,uint32(b)+14)=uint8(base.B2i32(l2!=0))
f=Fn18003(m,l0,9376737,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{g=c
goto c
}
l=Fn17991(m,l1,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{d=c
goto b
}
o=Fn17992(m,l1,b+16,8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=c
goto b
}
q=Fn17992(m,l1,b+14,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=c
goto b
}
s=Fn17992(m,l1,l3,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto d
}
h=0
e:d=h
b:Fn17981(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=d
c:m.G0=b+32
return g
a:return 0
d:h= -1
goto e
}
func Fn18367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,c,b,p,q,r,s,f,g,t,u,v,h,i int32
var w,x,y,j,d,e,z,A,k,B int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0)+12)
b=Fn18877(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
q= *_i32(a,uint32(c)+72)
r=Fn18886(m,b,9137268,c+9,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
g= *_i32(a,uint32(c)+68)
if g!=0{goto f
}
h=2
g:i=Fn18887(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l1,h,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=i
e=x
b:Fn18878(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18935(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=e
h:B=m.G0
m.G0=B+32
return k
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:k=0
goto h
e:f=0
d=f
e=f
goto b
i:j=0
d=j
e=j
goto b
f:t= *_i32(a,uint32(c)+72)
u=Fn18886(m,b,8438167,g,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto i
}
h=3
goto g
}
func Fn18556(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,h,c,i,d,j,k,e,l,n,o,p,q,r,s int32
var t,u,f,v int32
b= *_i32(a,uint32(l2)+24)
g=Fn18585(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==408{goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9131175,1859,8967593)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,6,224,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d:return 0
a:return 0
c:c=Fn18493(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto e
}
b:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9131175,1852,8967593)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,6,163,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
f:n=Fn17770(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2)+32)
q= *_i32(a,uint32(p)+4)
if q!=1{goto d
}
*_i32(a,uint32(l2)+24)=0
*_i32(a,uint32(l2)+20)=n
r=Fn18495(m,l0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
e:d= *_i32(a,uint32(c)+8)
if d!=0{goto f
}
goto b
goto b
}
func Fn18613(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,t,u,v,b,i,w,j,e,k,x,l,n,f,y,z int32
var o,g,p,A,q,r,h,B,C,s,D,E,F,G,H,c int32
d=0
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
b=v-16
m.G0=b
i= -1
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
w= *_i32(a,uint32(l1)+48)
if w==0{goto f
}
if l0==0{goto c
}
j= *_i32(a,uint32(l0))
if j==0{goto c
}
e=l0
k=j
g:x=Fn37990(m,8803965,k)
a=m.M
if x==0{goto h
}
l=e+20
n= *_i32(a,uint32(l))
if n!=0{e=l
k=n
goto g
}
c:f=0
i:if f==0{c=d
goto a
}
y=Fn18895(m,f,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==0{c=d
goto a
}
if l0==0{goto d
}
o= *_i32(a,uint32(l0))
if o==0{goto d
}
g=l0
p=o
j:A=Fn37990(m,8730247,p)
a=m.M
if A==0{goto k
}
q=g+20
r= *_i32(a,uint32(q))
if r!=0{g=q
p=r
goto j
}
d:h=0
l:if h==0{c=d
goto a
}
B=Fn18895(m,h,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{c=d
goto a
}
s= *_i32(a,uint32(l1)+52)
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(s))=D
E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(s)+4)=E
F= *_i32(a,uint32(l1)+48)
G=m.T0[F].(func(*base.Module,int32)int32)(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=G
a:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
f:c=1
goto a
h:f=e
goto i
b:return 0
k:h=g
goto l
}
func Fn18779(m*base.Module,l0 int32)int32{d:=m.M
var e,f,a,b,c int32
_=e
switch l0{case 0:c=9381857
goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6,7:goto g
case 8:goto h
case 9:goto i
case 10:goto j
default:}
c=8953921
a:return c
f:return 9332461
j:return 9055262
i:e=Fn19032(m,28161360,11625)
d=m.M
f=m.ExcPending
if f!=0{goto k
}
a=int32(*(*uint8)(unsafe.Add(d,_consts[126])))
if a==0{}
if a!=0{goto l
}
b=9332477
m:return b
h:return 9584027
e:return 9594737
d:return 9407537
b:return 24244720
c:return 9320600
g:return 9402502
k:return 0
l:b=28161104
goto m
}
func Fn18823(m*base.Module){a:=m.M
var d,j,e,b,k,l,f,n,g,h,o,p,q,r,s,t int32
var i,c int32
d=Fn18827(m,8,9132944,61)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[127]))=d
e=0
if d==e{c=e
goto b
}
b=Fn19435(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto d
}
e:l= *(*int32)(unsafe.Add(a,_consts[127]))
*_i32(a,uint32(l))=b
f=Fn19029(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[127]))
*_i32(a,uint32(g)+4)=f
h= *_i32(a,uint32(g))
if h!=0{goto f
}
c:Fn19439(m,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[127]))
q= *_i32(a,uint32(p)+4)
Fn19031(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[127]))
Fn18829(m,s,9132944,70)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
*(*int32)(unsafe.Add(a,_consts[127]))=i
c=i
b: *(*int32)(unsafe.Add(a,_consts[128]))=c
return
a:return
d: *_i32(a,uint32(b)+24)=11642
goto e
f:if f!=0{c=1
goto b
}
goto c
goto c
}
func Fn18916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,d,l,n,o,p int32
e= *_i32(a,uint32(l0)+4)
if l3!=e{goto c
}
*_i32(a,uint32(l0)+16)=l2
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
i= *_i32(a,uint32(l0)+12)
if uint32(i)<uint32(l2){goto d
}
if l2!=0{goto e
}
f:if l3!=4{goto b
}
n= *_i32(a,uint32(l0)+12)
if uint32(n)<=uint32(l2){goto b
}
o= *_i32(a,uint32(l0)+8)
p=0
*_u8(a,uint32(o+l2))=uint8(p)
b:return 1
c:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9123201,1422,8802288)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn17930(m,15,129,b,b)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123201,1429,8802288)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,15,116,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
e:base.MemoryCopy(m,c,l1,l2)
goto f
}
func Fn18926(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,b,g,i,j,k,l,n,o,d,e,p,q,r,f int32
c=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
if l0==c{goto d
}
g=0
i= *_i32(a,uint32(l0)+8)
if i==g{d=c
e=g
goto a
}
j= *_i32(a,uint32(l0)+12)
if j==0{goto e
}
*_i32(a,uint32(b)+12)=0
k=Fn18913(m,l0,b+8,b+12,b+4,5)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{f=c
goto c
}
n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+8)
d=n
e=o
a:p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l2))
Fn18831(m,p,q,9123201,1580)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=e
f=1
c:m.G0=b+16
return f
d:f= -1
goto c
e:d=c
e=0
goto a
b:return 0
}
func Fn18930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,f,g,c,h,d,i,j,k,l,n,e,o,p,q int32
if l1!=0{goto b
}
b=0
c:if b==0{goto d
}
d= *_i32(a,uint32(l0)+4)
if l3==d{goto e
}
if l4!=d{goto f
}
if l2!=0{goto g
}
h:q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1))=q
return 1
b:b=l0
goto c
d:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9123201,1676,8802086)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
e:if l2!=0{goto i
}
j:j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(j))
*_i32(a,uint32(l1))=k
return 1
i:i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l2))=i
goto j
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123201,1684,8802086)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,15,129,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
g:p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l2))=p
goto h
}
func Fn19021(m*base.Module,l0 int32){a:=m.M
var b,k,c,l,d,n,e,o,f,p,g,q,h,r,i,s int32
var j,t,u int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+4)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+8)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+12)
if e!=0{goto k
}
l:f= *_i32(a,uint32(l0)+16)
if f!=0{goto m
}
n:g= *_i32(a,uint32(l0)+20)
if g!=0{goto o
}
p:h= *_i32(a,uint32(l0)+24)
if h!=0{goto q
}
r:i= *_i32(a,uint32(l0)+28)
if i!=0{goto s
}
t:j= *_i32(a,uint32(l0)+32)
if j!=0{goto u
}
b:Fn18829(m,l0,9125609,202)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:Fn19014(m,b)
a=m.M
k=m.ExcPending
if k==0{goto f
}
a:return
g:Fn19014(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto h
i:Fn19014(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto j
k:Fn19014(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto l
m:Fn19014(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto n
o:Fn19014(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto p
q:Fn19014(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto r
s:Fn19014(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto t
u:Fn19014(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn19285(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn19031(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn19264(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
Fn19264(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
Fn18829(m,h,9134113,493)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
Fn18829(m,j,9134113,495)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+24)
Fn18829(m,l,9134113,496)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+28)
Fn18829(m,o,9134113,497)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+32)
Fn18829(m,q,9134113,498)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+36)
Fn18829(m,s,9134113,499)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+40)
Fn18829(m,u,9134113,500)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18829(m,l0,9134113,502)
a=m.M
w=m.ExcPending
if w==0{goto c
}
a:return
}
func Fn19292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,h,c,e,f,d,j,k,l,n,g,o int32
b=Fn18827(m,36,9127656,24)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b: *_i32(a,uint32(b)+16)=l2
h=12288
if uint32(h)<=uint32(l3){goto d
}
c=l3
e: *_i32(a,uint32(b)+20)=c
if l1!=0{goto f
}
e=48
g:if uint32(e)<uint32(l2){goto h
}
f=e
i:if uint32(f)<uint32(c){goto j
}
d=c
k: *_i32(a,uint32(b)+24)=d
if l1!=0{goto l
}
l=Fn18827(m,d,9127656,39)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=l
m: *_i32(a,uint32(b))=g
if g!=0{goto n
}
Fn18829(m,b,9127656,49)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d:c=h
goto e
f:e=16
goto g
h:f=l2
goto i
j:d=f
goto k
l:j=Fn18827(m,d,9127656,37)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=j
goto m
n: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+32)=l0
return b
}
func Fn19309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,e,f,g,k,l,n,o,c,p,q,r,s,t,u int32
var h,i,v,w,x,y,z,A,d int32
j=m.G0
b=j-16
m.G0=b
e=b+12
f=b+4
if e!=0{goto c
}
d:if f!=0{goto e
}
f:o= *_i32(a,uint32(b)+8)
c=Fn19341(m,0,b+12,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{d=0
goto b
}
q= *_i32(a,uint32(b)+4)
r=Fn19354(m,c,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto g
}
h:Fn19369(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
b:m.G0=b+16
return d
c:g= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(g)+8)
*_i32(a,uint32(e))=k
l= *_i32(a,uint32(g))
*_i32(a,uint32(b+8))=l
goto d
e:n= *_i32(a,uint32(l1))
*_i32(a,uint32(f))=n
goto f
a:return 0
g:t= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=t& -61441
u= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(u))
if h==6{goto i
}
if h!=912{goto j
}
i=4096
k:v= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=v|i
j:w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(w))
y=Fn18579(m,l0,x,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{d=1
goto b
}
goto h
i:i=0
goto k
}
func Fn19384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,j,k,l,n,o,p,q,r,s,t,u,v,w,x,h int32
var y,e,c,f,d,z,A,B,b,C,D,E,F,G,H,I int32
var J,K,i int32
_,_,_,_,_,_,_,_=j,n,q,t,w,D,G,J
if l0==0{goto d
}
g= *_i32(a,uint32(l0)+28)
if g==0{goto e
}
j=Fn19448(m,l1,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+32)
n=Fn19448(m,l1,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+36)
q=Fn19448(m,l2,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+40)
t=Fn19448(m,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+44)
w=Fn19448(m,l3,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h= *_i32(a,uint32(l0)+72)
if h==0{goto f
}
y= *_i32(a,uint32(h))
e=y
g:if 0<e{goto h
}
c:return
d:return
e:return
a:return
f:e= -1
goto g
h:c=0
i:f= *_i32(a,uint32(l0)+72)
d=0
if f==d{b=d
goto b
}
if c<0{b=d
goto b
}
z= *_i32(a,uint32(f))
if z<=c{b=d
goto b
}
A= *_i32(a,uint32(f)+4)
B= *_i32(a,uint32(A+c<<2))
b=B
b:C= *_i32(a,uint32(b))
D=Fn19448(m,l1,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+4)
G=Fn19448(m,l2,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+8)
J=Fn19448(m,l3,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=c+1
if e!=i{c=i
goto i
}
goto c
goto c
}
func Fn19444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,o,c,e,f,h,i,j,k,p,l,n,g int32
d=0
if l0==d{g=d
goto a
}
b= *_i32(a,uint32(l0))
if b<=0{g=d
goto a
}
o= *_i32(a,uint32(l0)+4)
c=o
e=b<<2-4
f=d
b:h= *_i32(a,uint32(c))
if l1==h{goto c
}
l=4
n=f+1
if b!=n{c=c+l
e=e-l
f=n
goto b
}
g=0
a:return g
c:if f!=b-1{goto d
}
j=b
k=f
e: *_i32(a,uint32(l0))=k
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=base.B2i32(p!=0)|base.B2i32(j<3)
return h
d:if e!=0{goto f
}
g:i= *_i32(a,uint32(l0))
j=i
k=i-1
goto e
f:base.MemoryCopy(m,c,c+4,e)
goto g
}
func Fn19681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,d,t,u,h,b,i,v,j,w,f,x,k,y,z int32
var A,l,n,g,B,o,C,D,E,p,q,r,F,G,H,I int32
var c int32
e=0
s=m.G0
d=s-16
m.G0=d
t= *_i32(a,uint32(l0)+8)
if t!=2{c=e
goto b
}
u= *_i32(a,uint32(l0)+16)
h=int32(*_u8(a,uint32(u)))
if base.B2i32(h!=48)&base.B2i32(h!=4)!=0{c=e
goto b
}
b= *_i32(a,uint32(l0))
i=Fn19055(m,82)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=Fn19055(m,90)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(i)+12)
k=f-x
if k!=0{goto c
}
if f==0{goto d
}
y= *_i32(a,uint32(b)+16)
z= *_i32(a,uint32(i)+16)
A=Fn37983(m,y,z,f)
a=m.M
l=A
e:n=l
f:if n!=0{goto g
}
h:r=1
if l1&16!=0{c=r
goto b
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9134241,157,8743927)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b))
*_i32(a,uint32(d))=H
Fn17930(m,11,146,8744233,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=r
b:m.G0=d+16
return c
a:return 0
c:l=k
goto e
d:n=0
goto f
g:g= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(j)+12)
o=g-B
if o!=0{goto i
}
if g==0{goto j
}
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(j)+16)
E=Fn37983(m,C,D,g)
a=m.M
p=E
k:q=p
l:if q!=0{c=e
goto b
}
goto h
i:p=o
goto k
j:q=0
goto l
}
func Fn19894(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,k,b,d,l,n,o,p,q,r,e,s int32
var c,t,u,v,w int32
if l0!=0{goto b
}
c:return
b:f= *_i32(a,uint32(l0)+20)
Fn19439(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
Fn19451(m,h,12240)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+12)
if 0<j{goto d
}
e:c= *_i32(a,uint32(l0)+16)
if c!=0{goto f
}
g:Fn19451(m,c,12237)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
Fn18829(m,u,9132025,646)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18829(m,l0,9132025,647)
a=m.M
w=m.ExcPending
if w==0{goto c
}
a:return
d:k= *_i32(a,uint32(l0)+8)
b=k
d=0
h:l= *_i32(a,uint32(b))
Fn20024(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b+4))
Fn19451(m,o,12241)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b+8))
Fn19888(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=d+1
s= *_i32(a,uint32(l0)+12)
if e<s{b=b+16
d=e
goto h
}
goto e
f: *_i32(a,uint32(c)+24)=12242
goto g
}
func Fn19986(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,j,d,k,e,f,l,n,g,o,p,q,r,h int32
b=Fn18827(m,20,9131762,92)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
c=Fn19435(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto c
}
d: *_i32(a,uint32(b))=c
if c==0{goto e
}
d=Fn17400(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d!=0{goto f
}
e=524295
f=101
g:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9131762,f,8436178)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,13,e,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b))
Fn19439(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,b,9131762,111)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
b:return 0
c: *_i32(a,uint32(c)+24)=12272
goto d
f: *_i32(a,uint32(l0))=b
h=1
*_i32(a,uint32(b)+4)=h
return h
e:e=524303
f=97
goto g
}
func Fn20209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,aE,W,aF,aG,d,X,u,n,o,e,p,v,w,x,y int32
var z,A,B,Y,C,f,aH,k,D,aI,aJ,Z,aK,aL,E,aM int32
var aa,aN,ab,ac,F,ad,ae,q,G,af,r,h,ag,ah,ai,aj int32
var H,g,aO,I,aP,aQ,aR,aS,J,K,L,N,aT,ak,al,O int32
var am,an,s,P,ao,ap,t,i,aq,ar,as,at,Q,c,aU,R int32
var aV,aW,aX,aY,S,T,U,j,aZ,a0,V,a1,a2,a3,au,a4 int32
var av,a5,aw,ax,l,ay,az,aA,a6,aB,a7,a8,aC,a9,aD int32
b=l0+128
*_i32(a,uint32(l0)+116)=b
aE= *_i32(a,uint32(l0)+56)
W=1
if uint32(W)<uint32(aE-W){goto c
}
aF=int32(*_u8(a,uint32(l0)+80))
if aF&2!=0{goto c
}
aG=Fn20155(m,l1,l2<<3,b)
a=m.M
az=12492
aA=aG
g: *_i32(a,uint32(l0)+48)=az
a6= *_i32(a,uint32(l0)+56)
if a6==2{goto h
}
aB=0
i: *_i32(a,uint32(l0)+52)=aB
if aA<0{goto j
}
aD=1
k:return aD
c:d=l2<<3
X= -1
if l1==0{l=X
goto a
}
if b==0{l=X
goto a
}
if d==128{goto b
}
if d==256{goto b
}
if d==192{goto b
}
ay= -2
l:az=12432
aA=ay
goto g
a:ay=l
goto l
b:if d==128{goto m
}
if d==192{goto n
}
*_i32(a,uint32(b)+240)=14
d:u= *_i32(a,uint32(l1))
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
if d==128{goto o
}
F= *_i32(a,uint32(l1)+16)
ad=16
ae= -16711936
q=8
*_i32(a,uint32(b)+16)=int32(uint32((F^base.I32_rotr(F,ad))&ae)>>(uint(q)%32))^base.I32_rotr(F,q)
G= *_i32(a,uint32(l1)+20)
af=int32(uint32((G^base.I32_rotr(G,ad))&ae)>>(uint(q)%32))^base.I32_rotr(G,q)
*_i32(a,uint32(b)+20)=af
if d==192{goto p
}
O= *_i32(a,uint32(l1)+24)
am=16
an= -16711936
s=8
*_i32(a,uint32(b)+24)=int32(uint32((O^base.I32_rotr(O,am))&an)>>(uint(s)%32))^base.I32_rotr(O,s)
P= *_i32(a,uint32(l1)+28)
ao=int32(uint32((P^base.I32_rotr(P,am))&an)>>(uint(s)%32))^base.I32_rotr(P,s)
*_i32(a,uint32(b)+28)=ao
ap=0
if d!=256{l=ap
goto a
}
t= -192
i=ao
aq=A
ar=p
as=w
at=y
Q=24399120
q:c=t+b
aU= *_i32(a,uint32(Q))
R=1020
aV=int32(*_u8(a,uint32(int32(uint32(i)>>22)&R)+uint32(_consts[129])))
aW=int32(*_u8(a,uint32(int32(uint32(i)>>14)&R)+uint32(_consts[130])))
aX=int32(*_u8(a,uint32(int32(uint32(i)>>6)&R)+uint32(_consts[131])))
aY=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[132])))
S=aU^(aV^(aW<<24^ar^aX<<16^aY<<8))
*_i32(a,uint32(c+224))=S
T=S^as
*_i32(a,uint32(c+228))=T
U=T^at
*_i32(a,uint32(c+232))=U
j=aq^U
*_i32(a,uint32(c+236))=j
if t==0{l=ap
goto a
}
aZ=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[129])))
a0= *_i32(a,uint32(c+208))
V=1020
a1=int32(*_u8(a,uint32(int32(uint32(j)>>22)&V)+uint32(_consts[130])))
a2=int32(*_u8(a,uint32(int32(uint32(j)>>14)&V)+uint32(_consts[131])))
a3=int32(*_u8(a,uint32(int32(uint32(j)>>6)&V)+uint32(_consts[132])))
au=aZ^(a0^a1<<24^a2<<16^a3<<8)
*_i32(a,uint32(c+240))=au
a4= *_i32(a,uint32(c+212))
av=a4^au
*_i32(a,uint32(c+244))=av
a5= *_i32(a,uint32(c+216))
aw=a5^av
*_i32(a,uint32(c+248))=aw
ax=i^aw
*_i32(a,uint32(c+252))=ax
t=t+32
i=ax
aq=j
ar=S
as=T
at=U
Q=Q+4
goto q
m: *_i32(a,uint32(b)+240)=10
goto d
n: *_i32(a,uint32(b)+240)=12
goto d
e:l=0
goto a
o:B= -160
Y=p
C=24399120
r:f=b+B
aH= *_i32(a,uint32(C))
k= *_i32(a,uint32(f+172))
D=1020
aI=int32(*_u8(a,uint32(int32(uint32(k)>>14)&D)+uint32(_consts[130])))
aJ=int32(*_u8(a,uint32(int32(uint32(k)>>6)&D)+uint32(_consts[131])))
Z=16
aK=int32(*_u8(a,uint32(k&255<<2)+uint32(_consts[132])))
aL=int32(*_u8(a,uint32(int32(uint32(k)>>22)&D)+uint32(_consts[129])))
E=aH^(aI<<24^Y^aJ<<(uint(Z)%32)^aK<<8^aL)
*_i32(a,uint32(f+176))=E
aM= *_i32(a,uint32(f+164))
aa=aM^E
*_i32(a,uint32(f+180))=aa
aN= *_i32(a,uint32(f+168))
ab=aN^aa
*_i32(a,uint32(f+184))=ab
*_i32(a,uint32(f+188))=k^ab
ac=B+Z
if ac!=0{B=ac
Y=E
C=C+4
goto r
}
goto e
p:r= -168
h=af
ag=A
ah=p
ai=w
aj=y
H=24399120
s:g=r+b
aO= *_i32(a,uint32(H))
I=1020
aP=int32(*_u8(a,uint32(int32(uint32(h)>>22)&I)+uint32(_consts[129])))
aQ=int32(*_u8(a,uint32(int32(uint32(h)>>14)&I)+uint32(_consts[130])))
aR=int32(*_u8(a,uint32(int32(uint32(h)>>6)&I)+uint32(_consts[131])))
aS=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[132])))
J=aO^(aP^(aQ<<24^ah^aR<<16^aS<<8))
*_i32(a,uint32(g+192))=J
K=J^ai
*_i32(a,uint32(g+196))=K
L=K^aj
*_i32(a,uint32(g+200))=L
N=ag^L
*_i32(a,uint32(g+204))=N
if r==0{goto e
}
aT= *_i32(a,uint32(g+184))
ak=aT^N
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
goto s
h:aB=12493
goto i
j:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto f
}
Fn17929(m,9119439,121,8411816)
a=m.M
a8=m.ExcPending
if a8!=0{goto f
}
aC=0
Fn17930(m,57,101,aC,aC)
a=m.M
a9=m.ExcPending
if a9==0{aD=0
goto k
}
f:return 0
}
func Fn20479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,j,f,k,r,l,n,g,e,o,s,b,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,c int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var d,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,h,au,i int32
p=Fn20545(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto e
}
if l1==0{goto c
}
j= *_i32(a,uint32(l1))
if j==0{goto c
}
f=l1
k=j
f:r=Fn37990(m,8412610,k)
a=m.M
if r==0{goto g
}
l=f+20
n= *_i32(a,uint32(l))
if n!=0{f=l
k=n
goto f
}
c:g=0
h:if g==0{goto i
}
e= *_i32(a,uint32(l0)+60)
if e==0{goto d
}
o=1
s= *_i32(a,uint32(l0)+120)
b= *_i32(a,uint32(g)+8)
t=Fn19278(m,s,b,e,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<=0{goto d
}
v=int32(*_u8(a,uint32(b)))
w=int32(*_u8(a,uint32(v)+uint32(_consts[133])))
*_u8(a,uint32(b))=uint8(w)
x=int32(*_u8(a,uint32(b)+1))
y=int32(*_u8(a,uint32(x)+uint32(_consts[133])))
*_u8(a,uint32(b)+1)=uint8(y)
z=int32(*_u8(a,uint32(b)+2))
A=int32(*_u8(a,uint32(z)+uint32(_consts[133])))
*_u8(a,uint32(b)+2)=uint8(A)
B=int32(*_u8(a,uint32(b)+3))
C=int32(*_u8(a,uint32(B)+uint32(_consts[133])))
*_u8(a,uint32(b)+3)=uint8(C)
D=int32(*_u8(a,uint32(b)+4))
E=int32(*_u8(a,uint32(D)+uint32(_consts[133])))
*_u8(a,uint32(b)+4)=uint8(E)
F=int32(*_u8(a,uint32(b)+5))
G=int32(*_u8(a,uint32(F)+uint32(_consts[133])))
*_u8(a,uint32(b)+5)=uint8(G)
H=int32(*_u8(a,uint32(b)+6))
I=int32(*_u8(a,uint32(H)+uint32(_consts[133])))
*_u8(a,uint32(b)+6)=uint8(I)
J=int32(*_u8(a,uint32(b)+7))
K=int32(*_u8(a,uint32(J)+uint32(_consts[133])))
*_u8(a,uint32(b)+7)=uint8(K)
if uint32(e)<16{i=o
goto b
}
c=b+8
L=int32(*_u8(a,uint32(c)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[133])))
*_u8(a,uint32(c))=uint8(N)
O=int32(*_u8(a,uint32(c)+1))
P=int32(*_u8(a,uint32(O)+uint32(_consts[133])))
*_u8(a,uint32(c)+1)=uint8(P)
Q=int32(*_u8(a,uint32(c)+2))
R=int32(*_u8(a,uint32(Q)+uint32(_consts[133])))
*_u8(a,uint32(c)+2)=uint8(R)
S=int32(*_u8(a,uint32(c)+3))
T=int32(*_u8(a,uint32(S)+uint32(_consts[133])))
*_u8(a,uint32(c)+3)=uint8(T)
U=int32(*_u8(a,uint32(c)+4))
V=int32(*_u8(a,uint32(U)+uint32(_consts[133])))
*_u8(a,uint32(c)+4)=uint8(V)
W=int32(*_u8(a,uint32(c)+5))
X=int32(*_u8(a,uint32(W)+uint32(_consts[133])))
*_u8(a,uint32(c)+5)=uint8(X)
Y=int32(*_u8(a,uint32(c)+6))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[133])))
*_u8(a,uint32(c)+6)=uint8(Z)
aa=int32(*_u8(a,uint32(c)+7))
ab=int32(*_u8(a,uint32(aa)+uint32(_consts[133])))
*_u8(a,uint32(c)+7)=uint8(ab)
if uint32(e)<24{i=o
goto b
}
d=b+16
ac=int32(*_u8(a,uint32(d)))
ad=int32(*_u8(a,uint32(ac)+uint32(_consts[133])))
*_u8(a,uint32(d))=uint8(ad)
ae=int32(*_u8(a,uint32(d)+1))
af=int32(*_u8(a,uint32(ae)+uint32(_consts[133])))
*_u8(a,uint32(d)+1)=uint8(af)
ag=int32(*_u8(a,uint32(d)+2))
ah=int32(*_u8(a,uint32(ag)+uint32(_consts[133])))
*_u8(a,uint32(d)+2)=uint8(ah)
ai=int32(*_u8(a,uint32(d)+3))
aj=int32(*_u8(a,uint32(ai)+uint32(_consts[133])))
*_u8(a,uint32(d)+3)=uint8(aj)
ak=int32(*_u8(a,uint32(d)+4))
al=int32(*_u8(a,uint32(ak)+uint32(_consts[133])))
*_u8(a,uint32(d)+4)=uint8(al)
am=int32(*_u8(a,uint32(d)+5))
an=int32(*_u8(a,uint32(am)+uint32(_consts[133])))
*_u8(a,uint32(d)+5)=uint8(an)
ao=int32(*_u8(a,uint32(d)+6))
ap=int32(*_u8(a,uint32(ao)+uint32(_consts[133])))
*_u8(a,uint32(d)+6)=uint8(ap)
aq=int32(*_u8(a,uint32(d)+7))
ar=int32(*_u8(a,uint32(aq)+uint32(_consts[133])))
*_u8(a,uint32(d)+7)=uint8(ar)
return 1
a:return 0
e:return 0
g:g=f
goto h
i:return 1
b:return i
d:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9125554,161,8568740)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h=0
Fn17930(m,57,121,h,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i=h
goto b
}
func Fn20657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,c,e,g,d,f,o,p,q,h,i,r,s int32
var t,j int32
k=m.G0
b=k-16
m.G0=b
l=Fn18855(m,l1,128,b+12)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
if l==0{j=0
}else{c=0
for{e=1
g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=g+e
d=l0+c
f=4
o= *_i32(a,uint32(d+f))
p= *_i32(a,uint32(d))
q=o<<(uint(f)%32)|p
*_u8(a,uint32(g))=uint8(q)
h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=h+e
i=8
r= *_i32(a,uint32(d+i))
s= *_i32(a,uint32(d+12))
t=r|s<<(uint(f)%32)
*_u8(a,uint32(h))=uint8(t)
if uint32(c+i)<1016{c=c+16
continue
}
break
break
}
j=e
}
m.G0=b+16
return j
}
func Fn21041(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,j,b,k,c,l,n,o,p,q,d,r,g,s,h,t int32
var i,u,v,w,e int32
_=p
f=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=f
k= *_i32(a,uint32(l0))
c=Fn20062(m,k,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{e=f
goto b
}
n=Fn17446(m,c,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn17198(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if n<0{goto c
}
d= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(d))
g= *_i32(a,uint32(d)+4)
Fn18829(m,d,9128616,111)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(l0))
if h==0{goto d
}
t= *_i32(a,uint32(h)+4)
i=t
e:u=Fn21038(m,g,r,l3,l4,l5,l6,i,l0+4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18829(m,g,9128616,116)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=u
b:m.G0=b+16
return e
a:return 0
c:e=1
goto b
d:i=0
goto e
}
func Fn21146(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,h,i,j,d,k,e,l,n,o,p,c,q,r,f,s int32
var t,g int32
b=Fn17051(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
e=b+8
if l1==920{goto c
}
o=Fn18175(m,l0,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
d: *_i32(a,uint32(b))=c
if c<=0{goto e
}
g=16
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(l3))=b
*_i32(a,uint32(l4))=g
return 1
a:return 0
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118415,467,8569717)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
Fn17930(m,57,524301,d,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
c:l=Fn18177(m,l0,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
goto d
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,477,8569717)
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
Fn17052(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
}
func Fn21746(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,e,c,d,j,k,l,n,o int32
var f,p,q int64
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
b=i-112
m.G0=b
*_i32(a,uint32(b)+104)=l1
*_i32(a,uint32(b)+108)=l0
e= *_i32(a,uint32(l2)+4)
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+108
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=8803965
d=b+12
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+104
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8730247
*_i32(a,uint32(b)+88)=0
f=0
*_i64(a,uint32(b)+80)=f
*_i64(a,uint32(b)+72)=f
p= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=p
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=q
j= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=j
k= *_i32(a,uint32(e)+68)
l= *_i32(a,uint32(e)+64)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,b+32,k)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
m.G0=b+112
return n
}
}
func Fn21755(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,c,d,y,z,q,i,X,g,A,B,C,Y,Z,r,s int32
var D,E,F,G,H,j,k,l,e,f,I,J,t,n,aa,h int32
var K,L,N,ab,ac,u,v,O,P,Q,R,S,o,p,b,T int32
var U,V,ad,ae,af,ag,ah,ai,w,W int32
x=0
if l2&3==x{goto j
}
if l2&2==0{goto d
}
c= *_i32(a,uint32(l1)+68)
d= *_i32(a,uint32(l0)+68)
if d==0{goto d
}
if c==0{goto d
}
if c!=0{goto k
}
y=0
l:if y==0{goto m
}
q= *_i32(a,uint32(d)+12)
if q!=0{goto n
}
i=1
o:X= *_i32(a,uint32(c)+12)
if q!=X{j=i
goto b
}
g= *_i32(a,uint32(d)+4)
A= *_i32(a,uint32(c)+4)
if A<g{j=i
goto b
}
if q!=0{goto p
}
B= -1
q:if g<A{goto g
}
if g<=0{goto r
}
C=g<<2-4
Y= *_i32(a,uint32(d))
Z= *_i32(a,uint32(c))
r=C+Y
s=Z+C
D=g+1
s:E= *_i32(a,uint32(r))
F= *_i32(a,uint32(s))
if uint32(F)<uint32(E){j=i
goto b
}
if uint32(E)<uint32(F){goto g
}
G=4
H=D-1
if 2<=H{r=r-G
s=s-G
D=H
goto s
}
k=0
e:b=base.B2i32(k==0)
a:if l2&4==0{goto t
}
T=l0+8
U=l1+8
if b!=0{goto u
}
W=x
v:return W
j:b=1
goto a
d:l=0
if l2&1==l{b=l
goto a
}
e= *_i32(a,uint32(l1)+72)
f= *_i32(a,uint32(l0)+72)
if f==0{b=l
goto a
}
if e==0{b=l
goto a
}
if e!=0{goto w
}
I=0
x:if I==0{goto y
}
t= *_i32(a,uint32(f)+12)
if t!=0{goto z
}
n=1
A:aa= *_i32(a,uint32(e)+12)
if t!=aa{o=n
goto c
}
h= *_i32(a,uint32(f)+4)
K= *_i32(a,uint32(e)+4)
if K<h{o=n
goto c
}
if t!=0{goto B
}
L= -1
C:if h<K{goto h
}
if h<=0{goto D
}
N=h<<2-4
ab= *_i32(a,uint32(f))
ac= *_i32(a,uint32(e))
u=N+ab
v=ac+N
O=h+1
E:P= *_i32(a,uint32(u))
Q= *_i32(a,uint32(v))
if uint32(Q)<uint32(P){o=n
goto c
}
if uint32(P)<uint32(Q){goto h
}
R=4
S=O-1
if 2<=S{u=u-R
v=v-R
O=S
goto E
}
p=0
f:b=base.B2i32(p==0)
goto a
k:y=d
goto l
m:if d!=0{goto F
}
z=base.B2i32(c!=0)
G:k=z
goto e
F:z= -1
goto G
n:i= -1
goto o
b:k=j
goto e
p:B=1
goto q
g:j=B
goto b
r:k=0
goto e
w:I=f
goto x
y:if f!=0{goto H
}
J=base.B2i32(e!=0)
I:p=J
goto f
H:J= -1
goto I
z:n= -1
goto A
c:p=o
goto f
B:L=1
goto C
h:o=L
goto c
D:p=0
goto f
t:return b
u:V=0
ad= *_i32(a,uint32(T))
ae= *_i32(a,uint32(U))
af=Fn17326(m,ad,ae)
a=m.M
if af!=0{w=V
goto i
}
ag= *_i32(a,uint32(T)+8)
ah= *_i32(a,uint32(U)+8)
ai=Fn17326(m,ag,ah)
a=m.M
if ai!=0{w=V
goto i
}
w=1
i:W=base.B2i32(w!=0)
goto v
}
func Fn21769(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,q,b,r,e,j,f,k,s,l,n,g,t,u,c,v int32
var w,x,y,z,o,p,A,d,B,C,h int32
i=0
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+12)=i
if l0==i{goto f
}
r= *_i32(a,uint32(l0)+4)
e=r
g:if l1==0{goto b
}
if l1==0{goto c
}
j= *_i32(a,uint32(l1))
if j==0{goto c
}
f=l1
k=j
h:s=Fn37990(m,8520368,k)
a=m.M
if s==0{goto i
}
l=f+20
n= *_i32(a,uint32(l))
if n!=0{f=l
k=n
goto h
}
c:g=0
j:if g==0{goto b
}
t=Fn18922(m,g,b+12,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if t==0{d=c
goto d
}
if c==0{d=c
goto d
}
v= *_i32(a,uint32(c)+100)
w=Fn18732(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn18732(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if w!=y{goto k
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o)+80)
*_i32(a,uint32(o)+80)=p+1
if base.B2i32(0<p)==0{goto l
}
A= *_i32(a,uint32(b)+12)
d=A
d:if d!=0{h=d
goto e
}
b:B=Fn18225(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=B
e:m.G0=b+16
return h
f:e=0
goto g
i:g=f
goto j
a:return 0
k: *_i32(a,uint32(b)+12)=0
goto b
l:h=0
goto e
}
func Fn21775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,e,c,d,j,k,l,n,o int32
var f,p,q int64
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
b=i-112
m.G0=b
*_i32(a,uint32(b)+104)=l1
*_i32(a,uint32(b)+108)=l0
e= *_i32(a,uint32(l2)+4)
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+108
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=8803965
d=b+12
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+104
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8730247
*_i32(a,uint32(b)+88)=0
f=0
*_i64(a,uint32(b)+80)=f
*_i64(a,uint32(b)+72)=f
p= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=p
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=q
j= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=j
k= *_i32(a,uint32(e)+56)
l= *_i32(a,uint32(e)+52)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,b+32,k)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
m.G0=b+112
return n
}
}
func Fn21781(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,c,d,y,z,q,i,X,g,A,B,C,Y,Z,r,s int32
var D,E,F,G,H,j,k,l,e,f,I,J,t,n,aa,h int32
var K,L,N,ab,ac,u,v,O,P,Q,R,S,o,p,b,T int32
var U,V,ad,ae,af,ag,ah,ai,w,W int32
x=0
if l2&3==x{goto j
}
if l2&2==0{goto d
}
c= *_i32(a,uint32(l1)+64)
d= *_i32(a,uint32(l0)+64)
if d==0{goto d
}
if c==0{goto d
}
if c!=0{goto k
}
y=0
l:if y==0{goto m
}
q= *_i32(a,uint32(d)+12)
if q!=0{goto n
}
i=1
o:X= *_i32(a,uint32(c)+12)
if q!=X{j=i
goto b
}
g= *_i32(a,uint32(d)+4)
A= *_i32(a,uint32(c)+4)
if A<g{j=i
goto b
}
if q!=0{goto p
}
B= -1
q:if g<A{goto g
}
if g<=0{goto r
}
C=g<<2-4
Y= *_i32(a,uint32(d))
Z= *_i32(a,uint32(c))
r=C+Y
s=Z+C
D=g+1
s:E= *_i32(a,uint32(r))
F= *_i32(a,uint32(s))
if uint32(F)<uint32(E){j=i
goto b
}
if uint32(E)<uint32(F){goto g
}
G=4
H=D-1
if 2<=H{r=r-G
s=s-G
D=H
goto s
}
k=0
e:b=base.B2i32(k==0)
a:if l2&4==0{goto t
}
T=l0+8
U=l1+8
if b!=0{goto u
}
W=x
v:return W
j:b=1
goto a
d:l=0
if l2&1==l{b=l
goto a
}
e= *_i32(a,uint32(l1)+68)
f= *_i32(a,uint32(l0)+68)
if f==0{b=l
goto a
}
if e==0{b=l
goto a
}
if e!=0{goto w
}
I=0
x:if I==0{goto y
}
t= *_i32(a,uint32(f)+12)
if t!=0{goto z
}
n=1
A:aa= *_i32(a,uint32(e)+12)
if t!=aa{o=n
goto c
}
h= *_i32(a,uint32(f)+4)
K= *_i32(a,uint32(e)+4)
if K<h{o=n
goto c
}
if t!=0{goto B
}
L= -1
C:if h<K{goto h
}
if h<=0{goto D
}
N=h<<2-4
ab= *_i32(a,uint32(f))
ac= *_i32(a,uint32(e))
u=N+ab
v=ac+N
O=h+1
E:P= *_i32(a,uint32(u))
Q= *_i32(a,uint32(v))
if uint32(Q)<uint32(P){o=n
goto c
}
if uint32(P)<uint32(Q){goto h
}
R=4
S=O-1
if 2<=S{u=u-R
v=v-R
O=S
goto E
}
p=0
f:b=base.B2i32(p==0)
goto a
k:y=d
goto l
m:if d!=0{goto F
}
z=base.B2i32(c!=0)
G:k=z
goto e
F:z= -1
goto G
n:i= -1
goto o
b:k=j
goto e
p:B=1
goto q
g:j=B
goto b
r:k=0
goto e
w:I=f
goto x
y:if f!=0{goto H
}
J=base.B2i32(e!=0)
I:p=J
goto f
H:J= -1
goto I
z:n= -1
goto A
c:p=o
goto f
B:L=1
goto C
h:o=L
goto c
D:p=0
goto f
t:return b
u:V=0
ad= *_i32(a,uint32(T))
ae= *_i32(a,uint32(U))
af=Fn17326(m,ad,ae)
a=m.M
if af!=0{w=V
goto i
}
ag= *_i32(a,uint32(T)+8)
ah= *_i32(a,uint32(U)+8)
ai=Fn17326(m,ag,ah)
a=m.M
if ai!=0{w=V
goto i
}
w=1
i:W=base.B2i32(w!=0)
goto v
}
func Fn21839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,h,i,j,c,k,l,n,o,g,p,q,r,f,s,t int32
var u,v,d,w,e,x int32
b=0
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l1&3==0{e=b
goto b
}
if l0==0{e=b
goto b
}
c=Fn18877(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{e=b
goto b
}
l= *_i32(a,uint32(l0)+72)
n=Fn18890(m,c,0,9137268,l0+9,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{d=b
goto c
}
if l1&1==0{goto d
}
g= *_i32(a,uint32(l0)+68)
if g==0{goto d
}
p= *_i32(a,uint32(l0)+72)
q=Fn18890(m,c,0,8438167,g,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=b
goto c
}
d:f=Fn18887(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{d=b
goto c
}
t=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,f,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18936(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=t
c:Fn18878(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=d
b:x=m.G0
m.G0=x+32
return e
e:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn21877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,j,k,c,l,g,n,o,p,h,q,r,s,t,f int32
var u,v,w,x,d,y,e,z int32
b=0
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l1&1==0{e=b
goto b
}
if l0==0{e=b
goto b
}
c=Fn18877(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{e=b
goto b
}
g= *_i32(a,uint32(l0)+8)
if g!=0{goto f
}
g:h= *_i32(a,uint32(l0)+16)
if h!=0{goto h
}
d:f=Fn18887(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f==0{d=b
goto c
}
v=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,f,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18936(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=v
c:Fn18878(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=d
b:z=m.G0
m.G0=z+32
return e
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:n= *_i32(a,uint32(l0)+12)
o=Fn18890(m,c,0,8438167,g,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=b
goto c
}
goto g
h:q=Fn18079(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn18889(m,c,0,8667458,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{d=b
goto c
}
goto d
goto d
}
func Fn21979(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,e,c,d,j,k,l,n,o int32
var f,p,q int64
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
b=i-112
m.G0=b
*_i32(a,uint32(b)+104)=l1
*_i32(a,uint32(b)+108)=l0
e= *_i32(a,uint32(l2)+4)
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+108
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=8803965
d=b+12
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+104
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8730247
*_i32(a,uint32(b)+88)=0
f=0
*_i64(a,uint32(b)+80)=f
*_i64(a,uint32(b)+72)=f
p= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=p
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=q
j= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=j
k= *_i32(a,uint32(e)+52)
l= *_i32(a,uint32(e)+48)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,b+32,k)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
m.G0=b+112
return n
}
}
func Fn21986(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,g,h,G,H,v,l,am,i,I,J,K,an,ao,w,x int32
var L,N,O,P,Q,n,b,c,y,d,R,S,T,z,o,ap int32
var j,U,V,W,aq,ar,A,B,X,Y,Z,aa,ab,p,q,e int32
var f,ac,ad,C,r,as,k,ae,af,ag,at,au,D,E,ah,ai int32
var aj,ak,al,s,t,F int32
u=0
g= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l1)+20)
if h!=0{goto m
}
G=u
n:if G==0{goto o
}
v= *_i32(a,uint32(g)+12)
if v!=0{goto p
}
l=1
q:am= *_i32(a,uint32(h)+12)
if v!=am{n=l
goto a
}
i= *_i32(a,uint32(g)+4)
I= *_i32(a,uint32(h)+4)
if I<i{n=l
goto a
}
if v!=0{goto r
}
J= -1
s:if i<I{goto h
}
if i<=0{goto t
}
K=i<<2-4
an= *_i32(a,uint32(g))
ao= *_i32(a,uint32(h))
w=K+an
x=ao+K
L=i+1
u:N= *_i32(a,uint32(w))
O= *_i32(a,uint32(x))
if uint32(O)<uint32(N){n=l
goto a
}
if uint32(N)<uint32(O){goto h
}
P=4
Q=L-1
if 2<=Q{w=w-P
x=x-P
L=Q
goto u
}
b=0
d:if l2&3==0{goto v
}
if l2&2!=0{goto w
}
if l2&1!=0{goto i
}
return 0
m:G=g
goto n
o:if g!=0{goto x
}
H=base.B2i32(h!=0)
y:b=H
goto d
x:H= -1
goto y
p:l= -1
goto q
a:b=n
goto d
r:J=1
goto s
h:n=J
goto a
t:b=0
goto d
v:return base.B2i32(b==0)
e:return F
i:e= *_i32(a,uint32(l1)+24)
f= *_i32(a,uint32(l0)+24)
if f==0{goto z
}
if e==0{goto A
}
if b!=0{F=u
goto e
}
if e!=0{goto B
}
ac=0
C:if ac==0{goto D
}
C= *_i32(a,uint32(f)+12)
if C!=0{goto E
}
r=1
F:as= *_i32(a,uint32(e)+12)
if C!=as{s=r
goto b
}
k= *_i32(a,uint32(f)+4)
ae= *_i32(a,uint32(e)+4)
if ae<k{s=r
goto b
}
if C!=0{goto G
}
af= -1
H:if k<ae{goto j
}
if k<=0{goto I
}
ag=k<<2-4
at= *_i32(a,uint32(f))
au= *_i32(a,uint32(e))
D=ag+at
E=au+ag
ah=k+1
J:ai= *_i32(a,uint32(D))
aj= *_i32(a,uint32(E))
if uint32(aj)<uint32(ai){s=r
goto b
}
if uint32(ai)<uint32(aj){goto j
}
ak=4
al=ah-1
if 2<=al{D=D-ak
E=E-ak
ah=al
goto J
}
t=0
f:F=base.B2i32(t==0)
goto e
k:if R|base.B2i32(l2&1==0)!=0{F=u
goto e
}
goto i
w:c= *_i32(a,uint32(l0)+16)
y=0
d= *_i32(a,uint32(l1)+16)
R=base.B2i32(c!=y)&base.B2i32(d!=y)
if R==y{goto k
}
if b!=0{goto k
}
if d!=0{goto K
}
S=0
L:if S==0{goto M
}
z= *_i32(a,uint32(c)+12)
if z!=0{goto N
}
o=1
O:ap= *_i32(a,uint32(d)+12)
if z!=ap{p=o
goto c
}
j= *_i32(a,uint32(c)+4)
U= *_i32(a,uint32(d)+4)
if U<j{p=o
goto c
}
if z!=0{goto P
}
V= -1
Q:if j<U{goto l
}
if j<=0{goto R
}
W=j<<2-4
aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(d))
A=W+aq
B=ar+W
X=j+1
S:Y= *_i32(a,uint32(A))
Z= *_i32(a,uint32(B))
if uint32(Z)<uint32(Y){p=o
goto c
}
if uint32(Y)<uint32(Z){goto l
}
aa=4
ab=X-1
if 2<=ab{A=A-aa
B=B-aa
X=ab
goto S
}
q=0
g:return base.B2i32(q==0)
K:S=c
goto L
M:if c!=0{goto T
}
T=base.B2i32(d!=0)
U:q=T
goto g
T:T= -1
goto U
N:o= -1
goto O
c:q=p
goto g
P:V=1
goto Q
l:p=V
goto c
R:q=0
goto g
z:return 0
A:return 0
B:ac=f
goto C
D:if f!=0{goto V
}
ad=base.B2i32(e!=0)
W:t=ad
goto f
V:ad= -1
goto W
E:r= -1
goto F
b:t=s
goto f
G:af=1
goto H
j:s=af
goto b
I:t=0
goto f
}
func Fn22236(m*base.Module,l0 int32)int32{a:=m.M
var c,n,b,f,o,p,q,r,g,h,i,s,j,k,e,l int32
var t,u,v,d int32
c=0
n=m.G0
b=n-80
m.G0=b
*_i32(a,uint32(b)+12)=c
if l0==c{d=c
goto a
}
f= *_i32(a,uint32(l0)+340)
if f==0{d=c
goto a
}
o=Fn17994(m,f,b+16,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{d=c
goto a
}
q= *_i32(a,uint32(l0)+348)
r= *_i32(a,uint32(l0)+344)
g= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(l0)+336)
if h!=0{goto c
}
e=0
d:if e!=g{goto e
}
l=0
f:if l!=0{d=c
goto a
}
t= *_i32(a,uint32(l0)+8)
u=Fn18217(m,b+16,g,r,q,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
d=u
a:m.G0=b+80
return d
b:return 0
c:i=Fn18082(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
j=0
if j<i{goto g
}
k=j
h:e=k
goto d
g:k=i
goto h
e:l=e
goto f
}
func Fn22437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,b,e,i,j,k,f,l,n,o,p,q,r,g,s int32
var t,d int32
c=0
h=m.G0
b=h-80
m.G0=b
*_i32(a,uint32(b)+12)=c
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+24)
if e==0{d=c
goto a
}
i=int32(*_u8(a,uint32(l0)+16))
if i&16==0{goto c
}
if l1!=0{goto d
}
g=0
e:s=Fn22438(m,l0,l1,l2,l3,b+16,g)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d=s
a:m.G0=b+80
return d
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
Fn17929(m,9129927,867,8803161)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
f=0
Fn17930(m,57,237,f,f)
a=m.M
l=m.ExcPending
if l==0{d=c
goto a
}
b:return 0
d:n=Fn17994(m,e,b+16,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{d=c
goto a
}
p=int32(*_u8(a,uint32(l0)+16))
q=p&199
*_u8(a,uint32(l0)+16)=uint8(q)
r= *_i32(a,uint32(b)+12)
g=r
goto e
}
func Fn22766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var s,c,k,l,n,e,f,g,h,o,i,a,j,t,p,u int32
var d,q,v,r int32
s=m.G0
c=s-16
m.G0=c
k= *(*int32)(unsafe.Add(b,uint32(l0)+108))
*(*int32)(unsafe.Add(b,uint32(c)+12))=k
if l3!=0{goto a
}
r=k
b: *(*int32)(unsafe.Add(b,uint32(l0)+108))=r
m.G0=c+16
return 1
a:l=1073741824
if uint32(l)<=uint32(l3){goto c
}
n=l3
d:f=l1
h=l2
i=l3
j=n
e=f
g=h
o=i
a=j
e:t=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
p=1
Fn22759(m,g,e,a,l0+128,l0+32,c+12,int32(uint32(t)>>(uint(p)%32))&p,15512)
b=m.M
u=m.ExcPending
if u!=0{goto f
}
d=o-a
if uint32(d)<uint32(a){goto g
}
q=a
h:if d!=0{f=e+a
h=g+a
i=d
j=q
e=f
g=h
o=i
a=j
goto e
}
v= *(*int32)(unsafe.Add(b,uint32(c)+12))
r=v
goto b
c:n=l
goto d
f:return 0
g:q=d
goto h
}
func Fn22806(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,d,e,c,f,t int32
var u,g,v,h,w,x,y,z,A,B,C,D int32
i= *_i32(a,uint32(l0))
b=Fn22805(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l0)+16)
n=Fn20074(m,k,l,b+12,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0)+8)
r=Fn20074(m,p,q,b+4,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
d=20
e=b+d
c=l0+d
f= *_i32(a,uint32(c)+4)
if f!=0{goto e
}
g=0
f: *_i32(a,uint32(e)+4)=g
v= *_i32(a,uint32(c))
*_i32(a,uint32(e))=v
h=1
g:if h!=0{return b
}
b:Fn20067(m,b+20)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+12)
Fn18829(m,x,9130771,62)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+4)
A= *_i32(a,uint32(b)+8)
Fn18831(m,z,A,9130771,63)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18832(m,b,28)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,b,9130771,73)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
e:t=Fn17989(m,f)
a=m.M
if t!=0{u= *_i32(a,uint32(c)+4)
g=u
goto f
}
h=0
goto g
}
func Fn22821(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var j,k,l,a,d,e,f,n,o,p,g,h,i int32
var c int64
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
a=l-48
m.G0=a
d=0
*(*int32)(unsafe.Add(b,uint32(a)+44))=d
c=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
if l0==d{goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e==0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if f==0{goto a
}
*(*int64)(unsafe.Add(b,uint32(a)+12))= -4294967292
*(*int32)(unsafe.Add(b,uint32(a)+4))=6
*(*int32)(unsafe.Add(b,uint32(a)))=l1
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+44
n=m.T0[f].(func(*base.Module,int32,int32)int32)(m,e,a)
b=m.M
o=m.ExcPending
if o!=0{goto c
}
if n==0{goto a
}
if a==0{goto d
}
p= *(*int32)(unsafe.Add(b,uint32(a)+16))
g=base.B2i32(p!= -1)
e:if g==0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+44))
if h!=0{i=h
goto f
}
a:i=l2
f:m.G0=a+48
return i
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d:g=0
goto e
}
func Fn22964(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,f,c,g,h,d,i,j,k,l,n,o,p,q,e int32
a=l0
c:if a==l2{goto a
}
if l1!=0{goto d
}
e:c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch c{case 0,2:goto f
default:}
Fn23215(m,a)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
a:e= *(*int32)(unsafe.Add(b,uint32(a)+24))
if e!=0{a=e
goto c
}
return 0
d:f= *(*int32)(unsafe.Add(b,uint32(a)+64))
if f!=l1{goto a
}
goto e
f:g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if g&64!=0{goto g
}
if c==2{goto h
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=0
i:d=Fn23214(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if d==0{goto j
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
p=o&241
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(p)
return d
g:return 2835
h:h=0
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(h)
goto i
b:return 0
j:Fn23215(m,a)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=3
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(k)
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
n=l&241
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(n)
goto a
}
func Fn23094(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,h,i,c,j,d,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_,_=l,s,u
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b))=i
c=Fn22877(m,8449862,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=1
*_i32(a,uint32(l0)+20)=d
k= *_i32(a,uint32(l0))
l=Fn22917(m,k,c,-1,d,-1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto c
}
d:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:o= *(*int32)(unsafe.Add(a,_consts[134]))
if o!=0{goto e
}
f:w= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
e:p= *(*int32)(unsafe.Add(a,_consts[136]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[137]))
*(*int32)(unsafe.Add(a,_consts[137]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=v-1
goto f
}
func Fn23160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l0)+8)
if c<l1{goto b
}
c:return 0
b:b= *_i32(a,uint32(l0)+4)
if l1<2{goto d
}
d=int32(*_u8(a,uint32(b)+36))
if d&4!=0{return 8
}
d:switch l1-1{case 0:goto e
case 1,2:goto f
default:}
h= *_i32(a,uint32(b)+40)
if 1<h{goto g
}
if c!=1{goto a
}
*_i32(a,uint32(b)+44)=1
a: *_i32(a,uint32(l0)+8)=l1
goto c
f:if c!=1{goto a
}
g= *_i32(a,uint32(b)+44)
if 0<g{goto h
}
*_i32(a,uint32(b)+44)=1
goto a
e:e= *_i32(a,uint32(b)+44)
if!(0<e){f= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=f+1
goto a
}
return 5
h:return 5
g:return 5
}
func Fn23283(m*base.Module,l0 int32){a:=m.M
var g,i,j,c int64
var b,k,l,h,e,n,o,p,q,r,d,s int32
var f float64
_=q
g=0
b=int32(*_u16(a,uint32(l0)+16))
if b&36!=0{i= *_i64(a,uint32(l0))
c=i
d=b
}else{if b&8!=0{f= *_f64(a,uint32(l0))
if base.F64_lt(f,float64(-9.223372036854775e+18))!=0{c=int64(-9223372036854775807-1)
d=b
}else{if base.F64_gt(f,float64(9.223372036854775e+18))!=0{c=9223372036854775807
d=b
}else{c=base.I64_trunc_sat_f64_s(f)
d=b
}
}
}else{if b&18==0{c=g
d=b
}else{k= *_i32(a,uint32(l0)+8)
if k==0{c=g
d=b
}else{l=m.G0
h=16
e=l-h
m.G0=e
*_i64(a,uint32(e)+8)=0
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+12)
p=int32(*_u8(a,uint32(l0)+18))
q=Fn23037(m,n,e+8,o,p)
a=m.M
j= *_i64(a,uint32(e)+8)
m.G0=e+h
r=int32(*_u16(a,uint32(l0)+16))
c=j
d=r
}
}
}
}
*_i64(a,uint32(l0))=c
s=d&62016|4
*_u16(a,uint32(l0)+16)=uint16(s)
return
}
func Fn23834(m*base.Module,l0 int32){a:=m.M
var e,i,j,k,l,b,n,c,o,p,q,r int32
var f,g,h,d float64
var s int64
e= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(e)+16))
if 0<=i{goto b
}
l= *_i32(a,uint32(e)+8)
b=l
c:if b==0{d=float64(0)
goto a
}
n=int32(*_u8(a,uint32(b)+32))
if n!=0{goto d
}
s= *_i64(a,uint32(b)+16)
d=base.F64_convert_i64_s(s)
a:c= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(c)+17))
if o&144!=0{goto e
}
q=1
*_u16(a,uint32(c)+16)=uint16(q)
f:if base.F64_eq(d,d)!=0{goto g
}
h:return
b:j=Fn23012(m,l0,0)
a=m.M
k=m.ExcPending
if k==0{b=j
goto c
}
i:return
d:f= *_f64(a,uint32(b))
g= *_f64(a,uint32(b)+8)
if uint64(base.I64_reinterpret_f64(g)<<1)<18437736874454810624{goto j
}
h=f
k:d=h
goto a
j:h=base.F64_add(f,g)
goto k
e:Fn22918(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto i
}
goto f
g:r=8
*_u16(a,uint32(c)+16)=uint16(r)
*_f64(a,uint32(c))=d
goto h
}
func Fn23864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,l,n,g,c,h,o,f,d,p,e,i,q,r int32
var s int32
j=int32(*_u8(a,uint32(l1)))
if j!=168{goto a
}
k=int32(*_u8(a,uint32(l1)+7))
if k&3!=0{goto a
}
b= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l1)+44)
if l!=n{goto a
}
g= *_i32(a,uint32(l0))
c= *_i32(a,uint32(g)+280)
if c==0{goto a
}
h=l1+44
o= *_i32(a,uint32(c))
if h==o{goto b
}
f=c
c:d= *_i32(a,uint32(f)+12)
if d==0{goto a
}
p= *_i32(a,uint32(d))
if p!=h{f=d
goto c
}
if b==0{goto a
}
e=d
i=f+12
d:q= *_i32(a,uint32(e)+12)
*_i32(a,uint32(i))=q
r= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=r+1
s= *_i32(a,uint32(b))
*_i32(a,uint32(e)+12)=s
*_i32(a,uint32(b))=e
return 0
a:return 0
b:e=c
i=g+280
goto d
}
func Fn24148(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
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
*_i64(a,uint32(b)+100)=0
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
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,q,l3,8,l1,l2,r,s,l4)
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
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l,l3,8,l1,l2,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
goto b
}
func Fn24327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,b,h,e,i,j,k,l,n,o,p,q,r,f,d int32
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=c
if l1==c{goto a
}
h=int32(*_u8(a,uint32(l1)+1075))
if h&64==0{goto a
}
e= *_i32(a,uint32(l1)+2064)
if e!=0{goto f
}
if l0!=0{goto c
}
d=c
d:m.G0=b+16
return d
b:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+52)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,15,0,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
r= *_i32(a,uint32(b)+12)
if p!=0{goto g
}
f=r
h:d=f
goto d
c:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+8)
if k<=0{goto b
}
Fn24491(m,l1,l0,9243814,0)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
goto b
a:if l0==0{d=c
goto d
}
goto b
f:if l0==0{goto a
}
i= *_i32(a,uint32(e)+4)
if i<=0{goto a
}
goto c
e:return 0
g:f=0
goto h
}
func Fn24423(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var C,aa,d,D,b,E,F,G,k,l,H,n,o,p,I,J int32
var q,K,r,ab,L,s,g,h,ac,ad,N,ae,af,ag,O,P int32
var i,Q,t,c,R,S,T,u,v,U,w,x,y,V,W,z int32
var X int32
var A,e,ah,ai,B,f,Y,j,Z int64
C=0
aa=m.G0
d=aa-16
m.G0=d
D=d+4
*_i64(a,uint32(D)+4)=0
*_i32(a,uint32(D))=l0
b=d+4
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E))
if F==0{goto a
}
G= *_i32(a,uint32(b)+8)
if G!=0{goto e
}
f:l= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(E)+16)
if uint32(H)<=uint32(l){goto a
}
n=F+l<<2
o=l
g:p= *_i32(a,uint32(n))
if p!=0{goto h
}
I=o+1
if H!=I{n=n+4
o=I
goto g
}
a:J=0
i:q=J
j:if q!=0{goto k
}
X=C
l:m.G0=d+16
return X
e:k= *_i32(a,uint32(G))
*_i32(a,uint32(b)+8)=k
if k!=0{J=k
goto i
}
goto f
h: *_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=o+1
q=p
goto j
k:K=q
A= -1
r=C
m:ab= *_i32(a,uint32(K)+4)
L= *_i32(a,uint32(ab))
if L!=0{goto n
}
Z=A
t=r
o:c=d+4
R= *_i32(a,uint32(c))
S= *_i32(a,uint32(R))
if S==0{goto b
}
T= *_i32(a,uint32(c)+8)
if T!=0{goto p
}
q:v= *_i32(a,uint32(c)+4)
U= *_i32(a,uint32(R)+16)
if uint32(U)<=uint32(v){goto b
}
w=S+v<<2
x=v
r:y= *_i32(a,uint32(w))
if y!=0{goto s
}
V=x+1
if U!=V{w=w+4
x=V
goto r
}
b:W=0
t:z=W
u:if z!=0{K=z
A=Z
r=t
goto m
}
X=t
goto l
n:s=L
e=A
g=r
v:h= *_i32(a,uint32(s)+4)
ac= *_i32(a,uint32(h)+444)
if ac!=0{j=e
i=g
goto c
}
ad=int32(*_u8(a,uint32(h)+440))
if ad&5!=0{j=e
i=g
goto c
}
N=h+120
ah= *_i64(a,uint32(l1))
ai= *_i64(a,uint32(N))
B=ah-ai
if 9223372036854774<B{goto w
}
if B< -9223372036854774{goto x
}
ae= *_i32(a,uint32(l1)+8)
af= *_i32(a,uint32(N)+8)
ag=base.I32_div_s(ae-af,int32(1000))
f=base.I64_extend_i32_s(ag)+B*1000
d:O=base.B2i32(e<f)&base.B2i32(l2<=f)
if O!=0{goto y
}
Y=e
z:if O!=0{goto A
}
P=g
B:j=Y
i=P
c:Q= *_i32(a,uint32(s)+12)
if Q!=0{s=Q
e=j
g=i
goto v
}
Z=j
t=i
goto o
w:f=9223372036854775807
goto d
x:f=int64(-9223372036854775807-1)
goto d
y:Y=f
goto z
A:P=h
goto B
p:u= *_i32(a,uint32(T))
*_i32(a,uint32(c)+8)=u
if u!=0{W=u
goto t
}
goto q
s: *_i32(a,uint32(c)+8)=y
*_i32(a,uint32(c)+4)=x+1
z=y
goto u
}
func Fn24484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,h,b,i,j,e,c,k,l,g,n,o,p,q,r,d int32
f=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(l3))=f
if l0==f{goto d
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(j)+4)
c=Fn24312(m,i,e,l1,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if e==0{d=c
goto a
}
l=int32(*_u8(a,uint32(e)+1075))
if l&64==0{d=c
goto a
}
g= *_i32(a,uint32(e)+2064)
if g!=0{goto e
}
c:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+8)
if p<=0{d=c
goto a
}
q= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l2
Fn24491(m,e,l0,8441209,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
d=c
a:m.G0=b+16
return d
d:d=2
goto a
b:return 0
e:n= *_i32(a,uint32(g)+4)
if n<=0{d=c
goto a
}
goto c
goto c
}
func Fn24494(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,d,h,i,j,e,k,c,l int32
var n int64
f=m.G0
b=f-16
m.G0=b
if l0==0{goto a
}
g=int32(*_u8(a,uint32(l0)+1075))
if g&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[139]))
if j<=0{goto a
}
d:n= *_i64(a,uint32(l0)+80)
if n<0{c=0
goto b
}
e= *_i32(a,uint32(l0)+8)
if 15<uint32(e){c=9335841
goto b
}
k= *_i32(a,uint32(e<<2)+uint32(_consts[140]))
c=k
b: *_i32(a,uint32(b)+12)=l2
Fn24490(m,l0,27921240,c,0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
a:m.G0=b+16
return
c:h= *_i32(a,uint32(d)+4)
if h<=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[139]))
if 0<i{goto d
}
goto a
e:return
}
func Fn24544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64)int32{a:=m.M
var k,f,c,l,b,n,o,p,q,g,r,s,t,u,h,d int32
var e,i,v,j,w int32
if l2==0{goto b
}
k=int32(*_u8(a,uint32(l1+l2-1)))
if k==46{goto e
}
c=l2
f:l= *(*int32)(unsafe.Add(a,_consts[141]))
b=m.T0[l].(func(*base.Module,int32,int32)int32)(m,1,c+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto g
}
if c!=0{goto h
}
i: *_i64(a,uint32(b)+16)=l4
o=int32(*_u8(a,uint32(b)+24))
p=o&254|l3
*_u8(a,uint32(b)+24)=uint8(p)
q= *_i32(a,uint32(l0)+12)
if q==10000{goto j
}
k: *_i32(a,uint32(b)+4)=b
*_i32(a,uint32(b))=l0
h= *_i32(a,uint32(l0)+12)
if h==0{goto l
}
d= *_i32(a,uint32(l0)+4)
e=d+12
if d!=0{goto m
}
i=l0
n:v= *_i32(a,uint32(i))
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+12)=v
if d!=0{goto o
}
w= *_i32(a,uint32(l0))
*_i32(a,uint32(w)+8)=b
*_i32(a,uint32(l0))=b
c: *_i32(a,uint32(l0)+12)=h+1
b:return 0
e:f=l2-1
if f==0{goto b
}
c=f
goto f
a:return 0
g:return 27
h:base.MemoryCopy(m,b+25,l1,c)
goto i
j:g= *_i32(a,uint32(l0))
r= *_i32(a,uint32(g)+4)
Fn24677(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[t].(func(*base.Module,int32))(m,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto k
l: *_i64(a,uint32(b)+8)=0
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+4)=b
goto c
m:i=e
goto n
d: *_i32(a,uint32(e))=b
goto c
p: *_i32(a,uint32(l0)+4)=b
goto d
o:j= *_i32(a,uint32(e))
if j==0{goto p
}
*_i32(a,uint32(j)+8)=b
goto d
}
func Fn24581(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,f,h,i,j,b,c,k,l,n,o,p,q,r,s,e int32
var t,u,v,w,x,y,z,d int32
var A,B,C int64
_=o
g=int32(*_u8(a,uint32(l0)+1724))
f=253
h=g&f
*_u8(a,uint32(l0)+1724)=uint8(h)
i=int32(*_u8(a,uint32(l0)+1740))
j=i&f
*_u8(a,uint32(l0)+1740)=uint8(j)
b= *_i32(a,uint32(l0)+16)
c=l0+1600
k= *_i32(a,uint32(c)+4)
if k!=0{goto c
}
d:q= *_i32(a,uint32(c)+4)
if q!=0{goto e
}
f: *_i32(a,uint32(c)+4)=0
if l1!=0{d=l1
goto a
}
if l2!=0{d=l1
goto a
}
e=0
t=int32(*_u8(a,uint32(b)+441))
if t&1!=0{d=e
goto a
}
u=int32(*_u8(a,uint32(l0)+1072))
if u&1!=0{d=e
goto a
}
A=int64(*_u32(a,uint32(l0)+184))
B= *_i64(a,uint32(l0)+136)
C=int64(*_u32(a,uint32(l0)+176))
if A<B+C{d=e
goto a
}
Fn24486(m,l0,8654116,0)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
if b==0{goto b
}
switch int32(2){case 0:goto h
case 1:goto i
case 2:goto j
default:}
b:d=52
a:return d
c:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+4)
o=Fn24582(m,l0,l,n)
a=m.M
p=m.ExcPending
if p==0{goto d
}
g:return 0
e:r= *_i32(a,uint32(c))
s=0
*_u8(a,uint32(r))=uint8(s)
goto f
j:y=Fn24323(m,b)
a=m.M
if y!=0{goto b
}
z= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=z|4
goto b
i:x= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=x|4
goto b
h:w= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=w& -5
goto b
}
func Fn24676(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,c,e,g,f,h int32
*_i32(a,uint32(l2)+4)=l1
*_i32(a,uint32(l2))=l0
d= *_i32(a,uint32(l0)+12)
if d==0{*_i64(a,uint32(l2)+8)=0
*_i32(a,uint32(l0))=l2
*_i32(a,uint32(l0)+4)=l2
}else{b= *_i32(a,uint32(l0)+4)
c=b+12
if b!=0{e=c
}else{e=l0
}
g= *_i32(a,uint32(e))
*_i32(a,uint32(l2)+8)=b
*_i32(a,uint32(l2)+12)=g
if b!=0{f= *_i32(a,uint32(c))
if f==0{*_i32(a,uint32(l0)+4)=l2
}else{*_i32(a,uint32(f)+8)=l2
}
*_i32(a,uint32(c))=l2
}else{h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+8)=l2
*_i32(a,uint32(l0))=l2
}
}
*_i32(a,uint32(l0)+12)=d+1
return
}
func Fn24693(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,b,g int32
var c int64
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
c:c=0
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
g= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=g& -5
*_i32(a,uint32(l0)+32)=l0
if l2!=0{goto d
}
e:return 0
a:return 43
b:e= *_i32(a,uint32(l0)+32)
m.T0[d].(func(*base.Module,int32))(m,e)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return 0
d: *_i64(a,uint32(l0)+64)=l1
*_i32(a,uint32(l0)+32)=l5
*_i32(a,uint32(l0)+28)=l4
*_i32(a,uint32(l0)+24)=l3
*_i32(a,uint32(l0)+20)=l2
*_i32(a,uint32(l0)+8)=3
goto e
}
func Fn24744(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,d,h,i,j,k,e,l,n,o int32
f=m.G0
b=f-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
if c==l1{goto b
}
g=int32(*_u8(a,uint32(l0)+1075))
if g&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[139]))
if j<=0{goto a
}
e:if uint32(l1)<=15{goto f
}
e=9335841
g: *_i32(a,uint32(b))=e
Fn24494(m,l0,9158803,b)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
a: *_i32(a,uint32(l0)+8)=l1
if int32(1)<<(uint(l1)%32)&39927!=0{goto b
}
n= *_i32(a,uint32(l1<<2)+uint32(_consts[143]))
m.T0[n].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
b:m.G0=b+16
return
d:h= *_i32(a,uint32(d)+4)
if h<=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[139]))
if 0<i{goto e
}
goto a
f:k= *_i32(a,uint32(l1<<2)+uint32(_consts[140]))
e=k
goto g
c:return
}
func Fn25177(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,e,f,c,d,b,g,h,i,p,q,j,r,k int32
var s int32
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
e=l1+1
f= *_i32(a,uint32(l0)+8)
if uint32(e)<uint32(f){goto b
}
c=f
c:if uint32(l1)<uint32(c){goto d
}
e:s=m.G0
m.G0=s+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c=e
goto c
d:d=l1
b=l1<<2
f:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g+b))
if h!=0{goto g
}
h:k=d+1
if c!=k{d=k
b=b+4
goto f
}
goto e
g:i= *_i32(a,uint32(l0)+4)
if i!=0{goto i
}
j=g
j: *_i32(a,uint32(j+b))=0
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=r-1
goto h
i:m.T0[i].(func(*base.Module,int32,int32))(m,d,h)
a=m.M
p=m.ExcPending
if p==0{q= *_i32(a,uint32(l0))
j=q
goto j
}
return
}
func Fn25187(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,j,k,e,d,f,l,n,o,g,p,q,r int32
var b int64
if l1==0{h= *_i32(a,uint32(l0)+2164)
d=h
}else{i= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=i& -65
c= *_i32(a,uint32(l0)+2164)
if c&128==0{d=c
}else{j= *_i32(a,uint32(l1)+36)
k=int32(*_u8(a,uint32(j)+25))
if k&16!=0{e=c
}else{e=c& -129
}
d=e
}
}
*_i32(a,uint32(l0)+2164)=d& -2049
f= *_i32(a,uint32(l0)+1072)
l=int32(*_u8(a,uint32(l0)+279))
n=int32(uint32(f)>>29)&1|l&254
*_u8(a,uint32(l0)+279)=uint8(n)
if f&536870912!=0{o=5
*_u8(a,uint32(l0)+2163)=uint8(o)
}else{}
g=Fn24967(m,l0+120,l0)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
if g==0{b=0
*_i64(a,uint32(l0)+1128)=b
*_i64(a,uint32(l0)+1240)=b
*_i64(a,uint32(l0)+1136)=b
*_i64(a,uint32(l0)+1232)=b
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1584)=b
*_i64(a,uint32(l0)+1336)=b
*_i64(a,uint32(l0)+1592)=b
q=int32(*_u8(a,uint32(l0)+1564))
r=q&249
*_u8(a,uint32(l0)+1564)=uint8(r)
}else{}
return g
}
func Fn25304(m*base.Module)int32{a:=m.M
var t,u,b,v,c,j,f,d,k,g,h,l,w,x,y,n int32
var o,p,q,z,i,r,s,A,B,e,C,D,E,F int32
t= *(*int32)(unsafe.Add(a,_consts[144]))
if t!=24609188{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[145]))
if u==0{goto b
}
b=Fn24786(m,9311892)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[145]))
if b==0{e=c
goto a
}
if c==0{e=c
goto a
}
j=c
f=27921684
g:d= *_i32(a,uint32(j)+4)
if b==0{goto d
}
if d==0{goto d
}
k=int32(*_u8(a,uint32(b)))
if k!=0{goto h
}
q=d
i:z=int32(*_u8(a,uint32(q)))
i=base.B2i32(z==0)
e:if i==0{goto j
}
A= *_i32(a,uint32(f))
e=A
a: *(*int32)(unsafe.Add(a,_consts[144]))=e
C= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b:E= *(*int32)(unsafe.Add(a,_consts[144]))
F= *_i32(a,uint32(E))
return F
c:return 0
f:B= *(*int32)(unsafe.Add(a,_consts[145]))
e=B
goto a
d:i=base.B2i32(b|d==0)
goto e
h:g=b+1
h=d
l=k
k:w=int32(*_u8(a,uint32(l)+uint32(_consts[146])))
x=int32(*_u8(a,uint32(h)))
y=int32(*_u8(a,uint32(x)+uint32(_consts[146])))
if w!=y{goto l
}
n=1
o=h+n
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+n
h=o
l=p
goto k
}
q=o
goto i
l:i=0
goto e
j:r=f+4
s= *_i32(a,uint32(r))
if s!=0{j=s
f=r
goto g
}
goto f
goto f
}
func Fn25369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,c,g,l,e,h,f,n,i,o,p,j,q,r,s int32
var t,d int32
k=m.G0
b=k-16
m.G0=b
c= *_i32(a,uint32(l4))
if c==0{goto a
}
if l0== -1{goto a
}
g= *_i32(a,uint32(c)+16)
if g==0{goto a
}
l= *_i32(a,uint32(g)+220)
if l0==l{e=1
goto d
}
a:e=0
d:h= *_i32(a,uint32(c)+16)
f=h+e<<2+200
n= *_i32(a,uint32(f))
i=Fn25192(m,h,8746260)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if i==0{d= -1
goto c
}
p= *_i32(a,uint32(i)+68)
*_i32(a,uint32(f))=p
j=Fn24340(m,c,e,l1,l2,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(f))=n
if j!=0{goto e
}
r= *_i32(a,uint32(b)+12)
Fn24485(m,c,3,l1,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(b)+12)
d=t
c:m.G0=b+16
return d
b:return 0
e:if j==81{d= -6
goto c
}
d= -1
goto c
}
func Fn25375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,b,n,e,o,f,g,p,h,i,q,r,j,d int32
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l0)+16)
b=Fn25192(m,l,8746260)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=Fn24524(m,l0,8398643)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=2
if b==0{d=f
goto b
}
if e==0{d=f
goto b
}
d:g=Fn25364(m,l0,b,e,c+15)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *_i32(a,uint32(b)+16)
*_u8(a,uint32(l1))=uint8(base.B2i32(h==0))
i=int32(*_u8(a,uint32(c)+15))
if g!=0{goto c
}
if h==0{goto c
}
if i&1==0{goto d
}
c:if i&1!=0{goto e
}
j=0
f: *_i32(a,uint32(b)+44)=j
d=g
b:m.G0=c+16
return d
a:return 0
e:q= *_i32(a,uint32(b)+52)
r= *_i32(a,uint32(q)+360)
j=r&3
goto f
}
func Fn25492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,i,j,k,l,f,n,o,p,q,c,r,s,t,u int32
var v,w,x,y,z,A,B,C,h,D,E,F,b,G,d int32
if l1==0{goto g
}
e= -530
g=int32(*_u8(a,uint32(l0)+1624))
if g&1!=0{d=e
goto e
}
i= *_i32(a,uint32(l0)+492)
if i==15{d=e
goto e
}
if g&2!=0{goto c
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+1452)
if j!=k{goto d
}
l=int32(*_u8(a,uint32(l0)+1623))
f=int32(*_u8(a,uint32(l0)+1624))
if l|f&8!=0{goto f
}
n= *_i32(a,uint32(l0)+56)
if n==0{goto f
}
o= *_i32(a,uint32(l0)+1548)
p= *_i32(a,uint32(l0)+1432)
if uint32(p)<uint32(o){goto d
}
if f&4!=0{goto c
}
d:G=int32(*_u8(a,uint32(l1)+93))
d=G<<30>>31& -512
e:return d
g:return-510
c:q=int32(*_u8(a,uint32(l0)+1624))
if q&2!=0{b=0
goto b
}
c=1
r= *_i32(a,uint32(l0)+328)
if r!=0{b=c
goto b
}
s= *_i32(a,uint32(l0)+32)
if s!=0{b=c
goto b
}
t= *_i32(a,uint32(l0)+44)
if t!=0{b=c
goto b
}
u=Fn25468(m,l0+72)
a=m.M
if u==0{goto a
}
v=Fn25468(m,l0+104)
a=m.M
if v==0{goto a
}
w=Fn25468(m,l0+136)
a=m.M
if w==0{goto a
}
x=Fn25468(m,l0+168)
a=m.M
if x==0{goto a
}
y=Fn25468(m,l0+200)
a=m.M
if y==0{goto a
}
z=Fn25468(m,l0+232)
a=m.M
if z==0{goto a
}
A=Fn25468(m,l0+264)
a=m.M
if A==0{goto a
}
B=Fn25468(m,l0+296)
a=m.M
if B!=0{goto h
}
a:C= *_i32(a,uint32(l0)+1516)
if 0<C{b=c
goto b
}
h:h=0
D= *_i32(a,uint32(l0)+56)
if D==h{b=h
goto b
}
E= *_i32(a,uint32(l0)+1548)
F= *_i32(a,uint32(l0)+1432)
b=base.B2i32(uint32(F)<uint32(E))
b:if b==0{d=e
goto e
}
goto d
f:if f&12==0{goto d
}
goto c
goto c
}
func Fn25516(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,y,f,z,A,g,h,i,B,j,C,k,c,D int32
var E,l,n,o,F,b,G,H,I,J,K,p,L,q,d int32
var r,N,s,e,t,u,O int64
if l1==0{goto d
}
v=int32(*_u8(a,uint32(l0)+1604))
if v&1==0{goto e
}
w= *_i32(a,uint32(l0)+1528)
x=int32(*_u8(a,uint32(l0)+1625))
y= *_i32(a,uint32(l0)+1532)
f=Fn25517(m,l0,l0+1524,l0+1520,w,x,0,l2,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f< -900{d=f
goto b
}
r=base.I64_extend_i32_s(l1)
A= *_i32(a,uint32(l0)+24)
if A==0{goto c
}
g= *_i32(a,uint32(l0)+4)
N= *_i64(a,uint32(l0)+16)
s=N^r
e=33
t=(int64(uint64(s)>>(uint(e)%64))^s)* -49064778989728563
u=(int64(uint64(t)>>(uint(e)%64))^t)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(u)>>(uint(e)%64))^u)>>(uint(base.I64_extend_i32_u(64-h))%64)))
B= *_i32(a,uint32(g+i<<2))
if B==0{goto c
}
j= -1
C= *_i32(a,uint32(l0))
k=1
c=i
f:O= *_i64(a,uint32(C+c<<3))
if r==O{goto g
}
l=1
n=k+l
o=(c+l)&int32(int64(j<<(uint(h)%32))^int64(j))
F= *_i32(a,uint32(g+o<<2))
if uint32(n)<=uint32(F){k=n
c=o
goto f
}
c:b=0
h:if b==0{goto i
}
G=int32(*_u8(a,uint32(b)+92))
if G&2!=0{d=0
goto b
}
H= *_i32(a,uint32(b)+72)
I=int32(*_u8(a,uint32(b)+95))
J= *_i32(a,uint32(b)+56)
K= *_i32(a,uint32(b)+76)
p=Fn25517(m,l0,b+68,b- -64,H,I,J,l2,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if p<= -901{goto j
}
q=0
k:d=q
b:return d
d:return-501
e:return-519
a:return 0
g:D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(D+c<<2))
b=E
goto h
i:return 0
j:q=p
goto k
}
func Fn25571(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,g,h,i,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+88))
if a&32896==128{goto c
}
d= -1
e=14
if a&e!=e{b=d
goto a
}
if a&17==0{b=d
goto a
}
if a&32768!=0{goto d
}
e:if a&10240!=8192{goto b
}
g=4608
if a&g!=g{b=d
goto a
}
b:h=0
i=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+8)))
if i!=5{b=h
goto a
}
*(*int64)(unsafe.Add(c,uint32(l0)+8))= -1
*(*int32)(unsafe.Add(c,uint32(l0)+88))=a&1920
b=h
a:return b
c:if a&11!=1{b= -1
goto a
}
*(*int64)(unsafe.Add(c,uint32(l0)+8))= -1
goto b
d:f=129
if a&f!=f{b=d
goto a
}
*(*int64)(unsafe.Add(c,uint32(l0)+8))= -1
goto e
}
func Fn25803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,g,d,a int32
var e,h,f,i float64
c=l1-1
g=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+440)))
if g==8{if uint32(c)<=253{e=float64(255)
h=Fn37887(m,base.F64_div(base.F64_convert_i32_u(l1),e),base.F64_mul(base.F64_convert_i32_s(l2),float64(1e-05)))
b=m.M
d=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(h,e),float64(0.5))))
}else{d=l1
}
a=d&255
}else{if 65533<uint32(c){a=l1
}else{f=float64(65535)
i=Fn37887(m,base.F64_div(base.F64_convert_i32_u(l1),f),base.F64_mul(base.F64_convert_i32_s(l2),float64(1e-05)))
b=m.M
a=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i,f),float64(0.5))))
}
}
return a&65535
}
func Fn25881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,j,b,k,e,f,l,g,n,o,h,p,q,i,r,s int32
var t,u,c int32
d=0
j=m.G0
b=j-16
m.G0=b
if l0!=0{goto e
}
f:h=0
p=Fn25846(m,l0,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{c=d
goto b
}
i=int32(*_u8(a,uint32(b)+15))
if 4<=uint32(i){goto g
}
if l0==0{goto c
}
if l1==0{goto c
}
*_i32(a,uint32(l1)+272)=i
s= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=s|2048
c:t=int32(*_u8(a,uint32(l0)+356))
if t&128!=0{goto h
}
d: *_i32(a,uint32(l0)+536)=45455
c=3
b:m.G0=b+16
return c
e:Fn25836(m,l0,b+15,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e= *_i32(a,uint32(l0)+220)
f=768
l=int32(*_u8(a,uint32(l0)+391))
if l&32!=0{goto i
}
g=base.B2i32(e&2048==0)
j:if g==0{goto k
}
n= *_i32(a,uint32(l0)+416)
o=Fn14991(m,n,b+15,1)
a=m.M
*_i32(a,uint32(l0)+416)=o
k:goto f
a:return 0
i:g=base.B2i32(e&f!=f)
goto j
g:Fn25816(m,l0,9018971)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=d
goto b
h:u= *_i32(a,uint32(l0)+536)
if u!=0{c=3
goto b
}
goto d
goto d
}
func Fn26029(m*base.Module,l0 int32)int32{a:=m.M
var g,c,l,n,b,h,i,o,d,j,k,p,q,r,e,s int32
var t,f int32
g=0
c= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
if c==l{goto b
}
e=c
c: *_i32(a,uint32(l0)+8)=e+1
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+4)
f=s+t*e
a:return f
b:n= *_i32(a,uint32(l0)+4)
b=n*c
if b|c<0{f=g
goto a
}
h= *_i32(a,uint32(l0))
i=b<<1
if i==0{goto d
}
o=Fn38022(m,i)
a=m.M
d=o
e:if d==0{f=g
goto a
}
*_i32(a,uint32(l0))=d
j=0
k=base.B2i32(b==j)
if k==j{goto f
}
g:if k==0{goto h
}
i:q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=q<<1
Fn38023(m,h)
a=m.M
r= *_i32(a,uint32(l0)+8)
e=r
goto c
d:d=0
goto e
f:base.MemoryFill(m,b+d,int32(0),b)
goto g
h:p= *_i32(a,uint32(l0))
base.MemoryCopy(m,p,h,b)
goto i
}
func Fn26034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,D,E,F,n,G,H,ag,o,p,I,q,J,b,r int32
var K,d int32
var s,L,N,t,O,e,u,P,v,Q,f,ah,ai,w,R,S int64
var x,T,g,y,U,z,V,h,aj,ak,W,al,X,Y,Z,aa int64
var am,an,c,ab,ac,A,ad,i,B,ae,C,af,j,ao,ap int64
k=0
s=int64(*_i32(a,uint32(l0)))
L=s>>63
N=s^L-L
l= *_i32(a,uint32(l0)+4)
t=base.I64_extend_i32_s(l)
if l==k{f=N
}else{O=t>>63
u=t^O-O
v=N
e=u
P=v
for{Q=base.I64_rem_u_s(P,e)
if Q!=0{u=Q
v=e
e=u
P=v
continue
}
break
break
}
f=e
}
if 2<=uint64(f){ah=base.I64_div_s(s,f)
*_u32(a,uint32(l0))=uint32(ah)
ai=base.I64_div_s(t,f)
D=base.I32_wrap_i64(ai)
*_i32(a,uint32(l0)+4)=D
E=D
}else{E=l
}
F= *_i32(a,uint32(l1))
w=base.I64_extend_i32_s(F)
R=w>>63
S=w^R-R
n= *_i32(a,uint32(l1)+4)
x=base.I64_extend_i32_s(n)
if n==0{h=S
}else{T=x>>63
y=x^T-T
z=S
g=y
U=z
for{V=base.I64_rem_u_s(U,g)
if V!=0{y=V
z=g
g=y
U=z
continue
}
break
break
}
h=g
}
if 2<=uint64(h){aj=base.I64_div_s(x,h)
G=base.I32_wrap_i64(aj)
*_i32(a,uint32(l1)+4)=G
ak=base.I64_div_s(w,h)
H=base.I32_wrap_i64(ak)
*_i32(a,uint32(l1))=H
ag= *_i32(a,uint32(l0)+4)
o=ag
p=G
I=H
}else{o=E
p=n
I=F
}
if o==p{b=1
}else{q=0
W=base.I64_extend_i32_s(p)
al=int64(*_i32(a,uint32(l0)))
X=W*al
if 4294967295<uint64(X+2147483648){b=q
}else{Y=base.I64_extend_i32_s(o)
Z=W*Y
if 4294967295<uint64(Z+2147483648){b=q
}else{aa=base.I64_extend_i32_s(I)*Y
if 4294967295<uint64(aa+2147483648){b=q
}else{*_u32(a,uint32(l0))=uint32(X)
J=base.I32_wrap_i64(Z)
*_i32(a,uint32(l0)+4)=J
*_u32(a,uint32(l1))=uint32(aa)
*_i32(a,uint32(l1)+4)=J
b=1
}
}
}
}
if b==0{d=k
}else{am=int64(*_i32(a,uint32(l1)))
an=int64(*_i32(a,uint32(l0)))
c=am+an
if 4294967295<uint64(c+2147483648){d=k
}else{*_u32(a,uint32(l2))=uint32(c)
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+4)=r
ab=c>>63
ac=c^ab-ab
A=base.I64_extend_i32_s(r)
if r!=0{ad=A>>63
B=A^ad-ad
C=ac
i=B
ae=C
for{af=base.I64_rem_u_s(ae,i)
if af!=0{B=af
C=i
i=B
ae=C
continue
}
break
break
}
j=i
}else{j=ac
}
K=1
if uint64(j)<2{d=K
}else{ao=base.I64_div_s(A,j)
*_u32(a,uint32(l2)+4)=uint32(ao)
ap=base.I64_div_s(c,j)
*_u32(a,uint32(l2))=uint32(ap)
d=K
}
}
}
return d
}
func Fn26035(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,D,E,F,n,G,H,ag,o,p,I,q,J,b,r int32
var K,d int32
var s,L,N,t,O,e,u,P,v,Q,f,ah,ai,w,R,S int64
var x,T,g,y,U,z,V,h,aj,ak,W,al,X,Y,Z,aa int64
var am,an,c,ab,ac,A,ad,i,B,ae,C,af,j,ao,ap int64
k=0
s=int64(*_i32(a,uint32(l0)))
L=s>>63
N=s^L-L
l= *_i32(a,uint32(l0)+4)
t=base.I64_extend_i32_s(l)
if l==k{f=N
}else{O=t>>63
u=t^O-O
v=N
e=u
P=v
for{Q=base.I64_rem_u_s(P,e)
if Q!=0{u=Q
v=e
e=u
P=v
continue
}
break
break
}
f=e
}
if 2<=uint64(f){ah=base.I64_div_s(s,f)
*_u32(a,uint32(l0))=uint32(ah)
ai=base.I64_div_s(t,f)
D=base.I32_wrap_i64(ai)
*_i32(a,uint32(l0)+4)=D
E=D
}else{E=l
}
F= *_i32(a,uint32(l1))
w=base.I64_extend_i32_s(F)
R=w>>63
S=w^R-R
n= *_i32(a,uint32(l1)+4)
x=base.I64_extend_i32_s(n)
if n==0{h=S
}else{T=x>>63
y=x^T-T
z=S
g=y
U=z
for{V=base.I64_rem_u_s(U,g)
if V!=0{y=V
z=g
g=y
U=z
continue
}
break
break
}
h=g
}
if 2<=uint64(h){aj=base.I64_div_s(x,h)
G=base.I32_wrap_i64(aj)
*_i32(a,uint32(l1)+4)=G
ak=base.I64_div_s(w,h)
H=base.I32_wrap_i64(ak)
*_i32(a,uint32(l1))=H
ag= *_i32(a,uint32(l0)+4)
o=ag
p=G
I=H
}else{o=E
p=n
I=F
}
if o==p{b=1
}else{q=0
W=base.I64_extend_i32_s(p)
al=int64(*_i32(a,uint32(l0)))
X=W*al
if 4294967295<uint64(X+2147483648){b=q
}else{Y=base.I64_extend_i32_s(o)
Z=W*Y
if 4294967295<uint64(Z+2147483648){b=q
}else{aa=base.I64_extend_i32_s(I)*Y
if 4294967295<uint64(aa+2147483648){b=q
}else{*_u32(a,uint32(l0))=uint32(X)
J=base.I32_wrap_i64(Z)
*_i32(a,uint32(l0)+4)=J
*_u32(a,uint32(l1))=uint32(aa)
*_i32(a,uint32(l1)+4)=J
b=1
}
}
}
}
if b==0{d=k
}else{am=int64(*_i32(a,uint32(l0)))
an=int64(*_i32(a,uint32(l1)))
c=am-an
if 4294967295<uint64(c+2147483648){d=k
}else{*_u32(a,uint32(l2))=uint32(c)
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+4)=r
ab=c>>63
ac=c^ab-ab
A=base.I64_extend_i32_s(r)
if r!=0{ad=A>>63
B=A^ad-ad
C=ac
i=B
ae=C
for{af=base.I64_rem_u_s(ae,i)
if af!=0{B=af
C=i
i=B
ae=C
continue
}
break
break
}
j=i
}else{j=ac
}
K=1
if uint64(j)<2{d=K
}else{ao=base.I64_div_s(A,j)
*_u32(a,uint32(l2)+4)=uint32(ao)
ap=base.I64_div_s(c,j)
*_u32(a,uint32(l2))=uint32(ap)
d=K
}
}
}
return d
}
func Fn26047(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aE,h,aF,aG,F,G,H,I,J,aH,i,s,b,K,t,aI int32
var L,N,u,O,aJ,aK,P,Q,aL,aM,aN,R,aO,v,S,T int32
var j,U,aP,aQ,V,aR,W,w,X,aS,Y,Z,aa,k,x,ab int32
var ac,aT,l,y,c,ad,z,aU,ae,af,A,ag,aV,aW,ah,ai int32
var aX,aY,aZ,aj,a0,B,ak,al,n,am,a1,a2,an,a3,ao,C int32
var ap,a4,aq,ar,as,o,D,at,a5,au,a6,a7,a8,p,q,av int32
var a9,d,aw,ba,bb,bc,bd,be,bf,ax,ay,e,az,aA,bg,bh int32
var aB,bi,aC,E,aD,f,r,g int32
aE=m.G0
h=aE-16
m.G0=h
aF=int32(*_u16(a,uint32(l2)+82))
if aF==0{goto g
}
h:if l4!=0{goto i
}
j:G=0
H=Fn26018(m,l0,8816850,G,-1,G,h+12)
a=m.M
if H!=0{g=H
goto a
}
I=int32(*_u16(a,uint32(l2)+82))
J=16
if int32(uint32(I)>>(uint(J)%32))==0{goto k
}
x=24
l:if x!=0{g=x
goto a
}
ab=int32(*_u16(a,uint32(l2)+84))
ac=16
if int32(uint32(ab)>>(uint(ac)%32))==0{goto m
}
D=24
n:if D!=0{g=D
goto a
}
at= *_i32(a,uint32(h)+12)
a5= *_i32(a,uint32(l0)+4)
au=a5-at
if 8<=uint32(au){goto o
}
p=29
p:if l4==0{r=p
goto e
}
if p!=0{r=p
goto e
}
q= *_i32(a,uint32(l4+16)+4)
av= *_i32(a,uint32(l4)+8)
if av!=0{goto q
}
r:e=Fn26029(m,l4)
a=m.M
if e==0{goto s
}
az=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(az){goto t
}
*_i32(a,uint32(e)+8)=q
aA=az+1
*_u8(a,uint32(e))=uint8(aA)
*_u8(a,uint32(l4)+36)=uint8(aA)
bg= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e)+4)=bg
bh= *_i32(a,uint32(l4)+28)
aB=Fn26017(m,l1,bh,q)
a=m.M
if aB!=0{aD=aB
goto u
}
bi=int32(*_u8(a,uint32(e)))
aC=bi
v:E=Fn26029(m,l3)
a=m.M
if E==0{goto w
}
*_i32(a,uint32(E)+4)=0
*_u8(a,uint32(E))=uint8(aC)
aD=0
u:f=aD
b:r=f
e:if r!=0{g=r
goto a
}
x:g=0
a:m.G0=h+16
return g
g:aG=int32(*_u16(a,uint32(l2)+84))
if aG==0{goto x
}
goto h
i:F=l4+16
*_i64(a,uint32(F)+4)=0
*_i32(a,uint32(F))=l4+28
goto j
k:aH= *_i32(a,uint32(l0)+8)
i=J
s=aH
y:b= *_i32(a,uint32(l0)+4)
if s==0{goto z
}
v=s
S=b
A:T=8-v
if uint32(i)<uint32(T){goto B
}
j=T
C:U=j+v
*_i32(a,uint32(l0)+8)=U
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP))
V=aQ+S-1
aR=int32(*_u8(a,uint32(V)))
W= -1
w=i-j
X=8
aS=int32(int64(aR)|int64(int32(int64(W<<(uint(j)%32))^int64(W))&int32(uint32(I)>>(uint(w)%32))<<(uint(X-U)%32)))
*_u8(a,uint32(V))=uint8(aS)
Y= *_i32(a,uint32(l0)+8)
if Y==X{goto D
}
aa=Y
E:if w!=0{i=w
s=aa
goto y
}
k=0
c:x=k
goto l
z:K=26
if b== -1{k=K
goto c
}
t= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(t)+4)
if uint32(aI)<=uint32(b){goto F
}
P=t
Q=b
G:aL= *_i32(a,uint32(P))
aM=0
*_u8(a,uint32(aL+Q))=uint8(aM)
aN= *_i32(a,uint32(l0)+4)
R=aN+1
*_i32(a,uint32(l0)+4)=R
aO= *_i32(a,uint32(l0)+8)
v=aO
S=R
goto A
F:L=b+1
N=L&1048575
if N!=0{goto H
}
u=0
I:if uint32(u^-1)<=uint32(b){k=K
goto c
}
O=Fn25954(m,t,u+L)
a=m.M
if O!=0{k=O
goto c
}
aJ= *_i32(a,uint32(l0)+4)
aK= *_i32(a,uint32(l0))
P=aK
Q=aJ
goto G
H:u=1048576-N
goto I
B:j=i
goto C
D:Z=0
*_i32(a,uint32(l0)+8)=Z
aa=Z
goto E
m:aT= *_i32(a,uint32(l0)+8)
l=ac
y=aT
J:c= *_i32(a,uint32(l0)+4)
if y==0{goto K
}
B=y
ak=c
L:al=8-B
if uint32(l)<uint32(al){goto M
}
n=al
N:am=n+B
*_i32(a,uint32(l0)+8)=am
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1))
an=a2+ak-1
a3=int32(*_u8(a,uint32(an)))
ao= -1
C=l-n
ap=8
a4=int32(int64(a3)|int64(int32(int64(ao<<(uint(n)%32))^int64(ao))&int32(uint32(ab)>>(uint(C)%32))<<(uint(ap-am)%32)))
*_u8(a,uint32(an))=uint8(a4)
aq= *_i32(a,uint32(l0)+8)
if aq==ap{goto O
}
as=aq
P:if C!=0{l=C
y=as
goto J
}
o=0
d:D=o
goto n
K:ad=26
if c== -1{o=ad
goto d
}
z= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(z)+4)
if uint32(aU)<=uint32(c){goto Q
}
ah=z
ai=c
R:aX= *_i32(a,uint32(ah))
aY=0
*_u8(a,uint32(aX+ai))=uint8(aY)
aZ= *_i32(a,uint32(l0)+4)
aj=aZ+1
*_i32(a,uint32(l0)+4)=aj
a0= *_i32(a,uint32(l0)+8)
B=a0
ak=aj
goto L
Q:ae=c+1
af=ae&1048575
if af!=0{goto S
}
A=0
T:if uint32(A^-1)<=uint32(c){o=ad
goto d
}
ag=Fn25954(m,z,A+ae)
a=m.M
if ag!=0{o=ag
goto d
}
aV= *_i32(a,uint32(l0)+4)
aW= *_i32(a,uint32(l0))
ah=aW
ai=aV
goto R
S:A=1048576-af
goto T
M:n=l
goto N
O:ar=0
*_i32(a,uint32(l0)+8)=ar
as=ar
goto P
o:a6=Fn2322(m,au)
a=m.M
a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(a7))
*_i32(a,uint32(a8+at))=a6
p=0
goto p
q:a9= *_i32(a,uint32(l4))
d=a9
aw=av
U:ba= *_i32(a,uint32(d+8))
if ba!=q{goto f
}
bb= *_i32(a,uint32(l1))
bc= *_i32(a,uint32(bb))
bd= *_i32(a,uint32(d+4))
be= *_i32(a,uint32(l4)+28)
bf=Fn37983(m,bc+bd,be,q)
a=m.M
if bf!=0{goto f
}
ax=int32(*_u8(a,uint32(d)))
if ax!=0{aC=ax
goto v
}
f=29
goto b
f:ay=aw-1
if ay!=0{d=d+12
aw=ay
goto U
}
goto r
s:f=26
goto b
t:f=24
goto b
w:f=26
goto b
}
func Fn26149(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,b,h,e,i,j,c,d,f,p,k,l,q,n,g int32
o= *_i32(a,uint32(l2)+20)
if o!=0{b=1
h= *_i32(a,uint32(l0)+36)
e=(int32(int64(l1)+int64(b<<(uint(h)%32)))-b)>>(uint(h)%32)
i= *_i32(a,uint32(l2)+28)
j=(int32(int64(e)+int64(b<<(uint(i)%32)))-b)>>(uint(i)%32)
c=0
d=l2+320
f=0
for{if base.B2i32(e<=c)==0{*_i32(a,uint32(d))=c
c=c+j
d=d+4
f=f+1
continue
}
break
break
}
*_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(d))=e
p= *_i32(a,uint32(l0)+36)
k=j<<(uint(p)%32)
if k<l1{l=k
}else{l=l1
}
*_i32(a,uint32(l2)+36)=l
return
}
q= *_i32(a,uint32(l2)+4)
n= -1
for{g=n+1
if int32(1)<<(uint(g)%32)<q{n=g
continue
}
break
break
}
*_i32(a,uint32(l2)+28)=g
return
}
func Fn26367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,b,c,i,j,k,d,e,l,n,o,p,q,r,f,g int32
var s,t,u int32
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
c= *_i32(a,uint32(l0)+44)
i= *_i32(a,uint32(l0)+28)
if int32(1)<<(uint(l4)%32)&196615!=0{j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+4)
d=b+12
e=b+8
if j&1==0{}else{l= *_i32(a,uint32(l0)+uint32(_consts[147]))
if l==0{}else{n= *_i32(a,uint32(d))
*_i32(a,uint32(d))=n+1
}
}
if k&1==0{}else{o= *_i32(a,uint32(l0)+uint32(_consts[148]))
if o==0{}else{p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
}
}
q= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
f=r
g=q
}else{f=l2
g=l1
}
s= *_i32(a,uint32(l0)+uint32(_consts[149]))
t= *_i32(a,uint32(s)+140)
Fn26369(m,l0+6876,i+(l1*c+l2)<<2,c,g,f,l3,int32(uint32(t)>>3)&1)
a=m.M
u=m.ExcPending
if u!=0{return
}
m.G0=b+16
return
}
func Fn26861(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,i,p,j,a,b,e,f,k,g,h int32
var l,n,o int64
d=0
i=4
p=base.B2i32(d<l1)
j=9-l1
a=l0
b=d
e=i
for{if base.B2i32(b==64)==0{f=int32(uint32(b)>>(uint(p+base.B2i32(i<l1))%32))
if f<j{k=f
}else{k=j
}
if d<l1{g=k
}else{g=f
}
if g<=1{h=1
}else{h=g
}
l=72340172838076673
n=base.I64_extend_i32_u(h)*l
*(*int64)(unsafe.Add(c,uint32(a+24)))=n
*(*int64)(unsafe.Add(c,uint32(a+16)))=n
o=base.I64_extend_i32_u(h+e)*l
*(*int64)(unsafe.Add(c,uint32(a)))=o
*(*int64)(unsafe.Add(c,uint32(a)+8))=o
a=a+48
b=b+1
e=e+2
continue
}
break
break
}
return
}
func Fn27021(m*base.Module,l0 int32){a:=m.M
var d,e,w,c,b,f,g,x,h,i,y,j,k,z,l,n int32
var A,o,p,B,q,r,C,s,t,D,u,v,E int32
d=1
e=l0+8
for{if d!=0{w=0
*_u16(a,uint32(e))=uint16(w)
d=d-1
e=e+10
continue
}
break
break
}
c=0
for{if c==276{break
}
b=l0+c
f=1
g=b+32
for{if f!=0{x=0
*_u16(a,uint32(g))=uint16(x)
f=f-1
g=g+24
continue
}
break
break
}
h=2
i=b+42
for{if h!=0{y=0
*_u16(a,uint32(i))=uint16(y)
h=h-1
i=i+10
continue
}
break
break
}
j=1
k=b+62
for{if j!=0{z=0
*_u16(a,uint32(k))=uint16(z)
j=j-1
k=k+10
continue
}
break
break
}
l=1
n=b- -64+4
for{if l!=0{A=0
*_u16(a,uint32(n))=uint16(A)
l=l-1
n=n+6
continue
}
break
break
}
o=1
p=b+74
for{if o!=0{B=0
*_u16(a,uint32(p))=uint16(B)
o=o-1
p=p+6
continue
}
break
break
}
q=1
r=b+80
for{if q!=0{C=0
*_u16(a,uint32(r))=uint16(C)
q=q-1
r=r+6
continue
}
break
break
}
s=1
t=b+86
for{if s!=0{D=0
*_u16(a,uint32(t))=uint16(D)
s=s-1
t=t+6
continue
}
break
break
}
u=10
v=b+92
for{if u!=0{E=0
*_u16(a,uint32(v))=uint16(E)
u=u-1
v=v+6
continue
}
break
break
}
c=c+138
continue
break
}
return
}
func Fn27090(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,c,d,e,h,j,b,k,i,l,n int32
f=4
g=132
c=0
d=l0+f
e=l1+f
for{if base.B2i32(c==8)==0{h=c<<2
j= *_i32(a,uint32(h+(l1+g)))
*_i32(a,uint32(l0+g+h))=j
b=0
for{if base.B2i32(b==16)==0{k=int32(*_u16(a,uint32(b+e)))
*_u16(a,uint32(b+d))=uint16(k)
b=b+2
continue
}
break
break
}
i=16
c=c+1
d=d+i
e=e+i
continue
}
break
break
}
l=int32(*_u8(a,uint32(l1)+168))
*_u8(a,uint32(l0)+168)=uint8(l)
n= *_i32(a,uint32(l1)+164)
*_i32(a,uint32(l0)+164)=n
return
}
func Fn27488(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var h,s,i,j,t,c,a,k,b,d,e,l,n,f,g,o int32
var p,q,r int32
h=1
if uint32(l2<<(uint(h)%32))<=uint32(l0){goto a
}
i=l0-1
j=65535
t=Fn27480(m,(i-l2)&j,(i-l3)&j)
c=t
b:a=0
k= -1
b=0
c:if a!=0{goto d
}
d=l1
e:if l0<=int32(int64(int32(3)<<(uint(d)%32))+int64(b)){goto f
}
f=1
g=k+f
o=a+f
p=int32(int64(f<<(uint(d)%32))+int64(b))
if p<=c{a=o
k=g
b=p
goto c
}
q=1
if uint32(g)<=uint32(q){goto g
}
r=g
h:return l1+r+o-1
a:s=Fn27480(m,l2,l3)
c=s
goto b
d:d=a+(l1-h)
goto e
f:e=(l0-b)&65535
if 2<=uint32(e){goto i
}
n=0
j:return n+a
i:l=base.I32_clz(e)^31
n=l+base.B2i32(int32(2)<<(uint(l)%32)-e<=(c-b)&65535)
goto j
g:r=q
goto h
}
func Fn27491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,C,e,k,l,f,g,n,o,p,q,r,s,D,h,t int32
var u,i,v,w,x,b,j,c,y,z,E,F int32
var A,B int64
d=l0+16
if l1<=0{e=32768
}else{C=int32(*_u16(a,uint32(l2+l1<<1-2)))
e=C
}
k=1
l=l3-k
f=int32(*_u16(a,uint32(d)+24))
g=int32(uint32(f)>>8)
n=int32(*_u16(a,uint32(l2+l1<<(uint(k)%32))))
A= *_i64(a,uint32(d)+16)
if uint32(e)<=32767{o=2
p=6
q=1
r=(l3-l1)<<(uint(o)%32)+int32(uint32(g*int32(uint32(e)>>(uint(p)%32)))>>(uint(q)%32))
s=(l1-l)<<(uint(o)%32)-int32(uint32(g*int32(uint32(n)>>(uint(p)%32)))>>(uint(q)%32))+r
B=A+base.I64_extend_i32_u(f-r)
}else{s=(l1-l)<<2+f-int32(uint32(g*int32(uint32(n)>>6))>>1)
B=A
}
Fn27470(m,d,B,s)
a=m.M
D=int32(*_u8(a,uint32(l0)+48))
if D!=0{h=1
t=l3-h
if t<=h{u=h
}else{u=t
}
i=l2+l3<<1
v=int32(*_u16(a,uint32(i)))
w=4
x=int32(uint32(v)>>(uint(w)%32))+base.B2i32(3<l3)+w
b=l2
j=0
for{c=int32(*_u16(a,uint32(b)))
if j<base.I32_extend8_s(l1){y=c+(32768-c)>>(uint(x)%32)
}else{y=c-int32(uint32(c)>>(uint(x)%32))
}
*_u16(a,uint32(b))=uint16(y)
z=j+1
if u!=z{b=b+2
j=z
continue
}
break
break
}
E=int32(*_u16(a,uint32(i)))
F=E+base.B2i32(uint32(v)<32)
*_u16(a,uint32(i))=uint16(F)
}else{}
return
}
func Fn27583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,q,d,h,r,i,j,k,s,c,l,n,e,f,o,p int32
var b int32
var t float64
g= *_i32(a,uint32(l0)+uint32(_consts[150]))
q= *_i32(a,uint32(l0)+uint32(_consts[151]))
if 2<=uint32(q){goto c
}
e=0
f=g
d:o=l1+l2
if base.B2i32(e<o)&base.B2i32(l1<=e)==0{goto e
}
b:b=1
a:return b
c:d=1
h= *_i32(a,uint32(l0)+uint32(_consts[152]))
if h<0{b=d
goto a
}
r= *_i32(a,uint32(l0))
i= *_i32(a,uint32(r)+uint32(_consts[153]))
j= *_i32(a,uint32(i))
if j==0{b=d
goto a
}
k=j+h*240
s= *_i32(a,uint32(i)+4)
if uint32(s)<uint32(k){b=d
goto a
}
t= *_f64(a,uint32(k)+96)
c=base.I32_trunc_sat_f64_s(base.F64_mul(t,float64(4)))
l=g-c
if c<l{goto f
}
n=c
g:e=c
f=n
goto d
f:n=l
goto g
e:p=0
if f<l1{b=p
goto a
}
if o<=f{b=p
goto a
}
goto b
goto b
}
func Fn27584(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,q,d,h,r,i,j,k,s,c,l,n,e,f,o,p int32
var b int32
var t float64
g= *_i32(a,uint32(l0)+uint32(_consts[154]))
q= *_i32(a,uint32(l0)+uint32(_consts[151]))
if 2<=uint32(q){goto c
}
e=0
f=g
d:o=l1+l2
if base.B2i32(e<o)&base.B2i32(l1<=e)==0{goto e
}
b:b=1
a:return b
c:d=1
h= *_i32(a,uint32(l0)+uint32(_consts[152]))
if h<0{b=d
goto a
}
r= *_i32(a,uint32(l0))
i= *_i32(a,uint32(r)+uint32(_consts[153]))
j= *_i32(a,uint32(i))
if j==0{b=d
goto a
}
k=j+h*240
s= *_i32(a,uint32(i)+4)
if uint32(s)<uint32(k){b=d
goto a
}
t= *_f64(a,uint32(k)+104)
c=base.I32_trunc_sat_f64_s(base.F64_mul(t,float64(4)))
l=g-c
if c<l{goto f
}
n=c
g:e=c
f=n
goto d
f:n=l
goto g
e:p=0
if f<l1{b=p
goto a
}
if o<=f{b=p
goto a
}
goto b
goto b
}
func Fn27597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){i:=m.M
var c,j,k,l,a,d,e,f,g,b,h,n,o,p int32
c=0
if c<l0{j=l0
}else{j=c
}
k=0
if k<l1{l=l1
}else{l=k
}
a=1
d=l2
e=l6<<(uint(a)%32)
f=l4<<(uint(a)%32)
g=c
for{if base.B2i32(g==j)==0{b=0
h=l
for{if h!=0{n=int32(*(*uint16)(unsafe.Add(i,uint32(b+f))))
o=int32(*(*uint16)(unsafe.Add(i,uint32(b+e))))
p=n-o
*(*uint16)(unsafe.Add(i,uint32(b+d)))=uint16(p)
b=b+2
h=h-1
continue
}
break
break
}
d=d+l3<<(uint(a)%32)
e=e+l7<<(uint(a)%32)
f=l5<<(uint(a)%32)+f
g=g+1
continue
}
break
break
}
return
}
func Fn27617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,j,h,i,k,l,c,d,b,n,o int32
e=0
f= *_i32(a,uint32(l0)+4076)
g=f*l1
j= *_i32(a,uint32(l0)+4072)
*_u8(a,uint32(g+j+l2))=uint8(e)
if int32(1)<<(uint(l3)%32)&399376==e{}else{h=2
i=l3<<(uint(h)%32)
k= *_i32(a,uint32(i)+uint32(_consts[155]))
l= *_i32(a,uint32(i)+uint32(_consts[156]))
c=l2+g
d=0
for{if k<=d{break
}
b=0
for{if l<=b{break
}
n= *_i32(a,uint32(l0)+4072)
o=0
*_u8(a,uint32(n+c+b))=uint8(o)
b=b+4
continue
break
}
c=c+f<<(uint(h)%32)
d=d+4
continue
break
}
}
return
}
func Fn28520(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,ai,aj,ak,e,j,k,L,N,l,n,o,p,q,r,O int32
var f,s,al,am,t,P,Q,u,v,w,x,y,z,A,c,B int32
var R,C,S,T,U,V,W,X,D,E,d,F,Y,G,b,g int32
var h,i,H,I,Z,aa,ab,an int32
var ao,ap,ac,J,aq,ar,ad,as,ae,at,af,au,av,ag,aw,ax float32
var ah float32
K=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto b
}
ak=m.G0
m.G0=ak-32
e=K
j=K
c:if l3<=j{goto d
}
m.T0[l4].(func(*base.Module,int32,int32,int32))(m,l0+e,l2+e,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e=e+4
j=j+1
goto c
b:base.Wasm_trap_unreachable()
for{}
e:an=m.G0
m.G0=an+32
return
f:t=0
if t<l3{goto g
}
P=t
h:Q=l3<<2
u=l2
v=l1
w=t
i:if w==P{goto j
}
x=l3
y=v
z=u
k:if x!=0{goto l
}
u=u+4
v=v+Q
w=w+1
goto i
d:k=0
if k<l3{goto m
}
L=k
n:N=l3<<2
l=l2
n=l1
o=k
o:if o==L{goto p
}
p=l3
q=n
r=l
q:if p!=0{goto r
}
l=l+4
n=n+N
o=o+1
goto o
p:O=0
f=O
s=O
s:if l3<=s{goto f
}
m.T0[l4].(func(*base.Module,int32,int32,int32))(m,l1+f,l2+f,l3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=f+4
s=s+1
goto s
m:L=l3
goto n
r:ao= *_f32(a,uint32(r))
*_f32(a,uint32(q))=ao
p=p-1
q=q+4
r=r+N
goto q
a:return
j:A=0
ac=float32(0)
c=base.I32_div_s(l3,int32(2))
B=c+1
if A<B{goto t
}
R=A
u:C=2
S=l3<<(uint(C)%32)
T=c*(S+4)
U=3
V=l3<<(uint(U)%32)
W=c<<(uint(C)%32)
X=l3*c<<(uint(C)%32)
D=l1
E=l2
d=A
F=l2+l3*l3<<(uint(U)%32)
v:if d!=R{goto w
}
goto e
g:P=l3
goto h
l:ap= *_f32(a,uint32(z))
*_f32(a,uint32(y))=ap
x=x-1
y=y+4
z=z+Q
goto k
t:R=B
goto u
w:Y=0
G=base.B2i32(d!=Y)&base.B2i32(c+d<l3)
b=D
g=Y
h=F
i=E
H=c
x:if g==B{goto y
}
J=float32(0)
aq= *_f32(a,uint32(b))
I=base.B2i32(g!=0)&base.B2i32(H<l3)
Z=I&G
if Z!=0{goto z
}
ad=J
A: *_f32(a,uint32(i))=base.F32_sub(aq,ad)
if G!=0{goto B
}
ae=ac
C:if I!=0{goto D
}
af=J
E: *_f32(a,uint32(i+4))=base.F32_add(ae,af)
if G!=0{goto F
}
G:aa=8
ab=1
b=b+4
g=g+ab
h=h+aa
i=i+aa
H=H+ab
goto x
y:D=D+S
E=E+V
d=d+1
F=F+(0-V)
goto v
z:ar= *_f32(a,uint32(b+T))
ad=ar
goto A
B:as= *_f32(a,uint32(b+X))
ae=as
goto C
D:at= *_f32(a,uint32(b+W))
af=at
goto E
F:au= *_f32(a,uint32(b))
if Z!=0{goto H
}
ag=J
I: *_f32(a,uint32(h))=base.F32_add(au,ag)
aw= *_f32(a,uint32(b+X))
if I!=0{goto J
}
ah=ac
K: *_f32(a,uint32(h+4))=base.F32_sub(ah,aw)
goto G
H:av= *_f32(a,uint32(b+T))
ag=av
goto I
J:ax= *_f32(a,uint32(b+W))
ah=ax
goto K
}
func Fn28560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,j,k,l,n,o,b,e,f,p,q,g,h int32
var d int64
_=n
i=m.G0
c=i-16
m.G0=c
j=Fn28549(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
*_i32(a,uint32(l0)+64)=0
*_i64(a,uint32(l0)+72)=4607182418800017408
b=l0+16
if b!=0{goto c
}
g=0
d:h=g
e:m.G0=c+16
return h
a:return 0
b: *_i32(a,uint32(c))=l1
l= *(*int32)(unsafe.Add(a,_consts[157]))
n=Fn37939(m,l,9771189,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
goto e
c:d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
e=20
*_i32(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+36)=0
f= -1
*_f64(a,uint32(b)+24)=base.F64_convert_i32_u(int32(int64(f<<(uint(l2)%32))^int64(f)))
p=Fn28549(m,b,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto d
}
func Fn28564(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,h,d,f,e,g,l,i,n,j,o,k,p int32
var q,r,s,t float64
b=0
c= *_i32(a,uint32(l0)+12)
if b<c{h=c
}else{h=b
}
d=b
f=b
for{if base.B2i32(d==h)==0{e=f
g=c
for{if g!=0{l= *_i32(a,uint32(l0))
i=l+e
n= *_i32(a,uint32(l1))
q= *_f64(a,uint32(n+e))
r= *_f64(a,uint32(i))
*_f64(a,uint32(i))=base.F64_add(q,r)
e=e+8
g=g-1
continue
}
break
break
}
j=d<<3
o= *_i32(a,uint32(l0)+4)
k=j+o
p= *_i32(a,uint32(l1)+4)
s= *_f64(a,uint32(p+j))
t= *_f64(a,uint32(k))
*_f64(a,uint32(k))=base.F64_add(s,t)
d=d+1
f=f+c<<3
continue
}
break
break
}
return
}
func Fn28589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{o:=m.M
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
for{if f!=j{g=l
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
func Fn29421(m*base.Module,l0 int32,l1 int32,l2 float64,l3 float64){a:=m.M
var b,l,c,n,o,d,p,e,f,g,h,q,i,j,k,r float64
b= *_f64(a,uint32(l0)+64)
l= *_f64(a,uint32(l0)+160)
c=base.F64_mul(b,l)
*_f64(a,uint32(l1)+72)=c
n= *_f64(a,uint32(l1)+80)
*_f64(a,uint32(l1)+80)=base.F64_add(c,n)
o= *_f64(a,uint32(l1)+88)
*_f64(a,uint32(l1)+88)=base.F64_add(base.F64_abs(c),o)
if base.F64_gt(b,float64(0.05))!=0{d= *_f64(a,uint32(l0)+136)
p= *_f64(a,uint32(l0)+128)
e=base.F64_div(base.F64_abs(d),base.F64_add(base.F64_abs(p),float64(1e-06)))
f=base.F64_mul(l2,d)
if base.F64_gt(f,e)!=0{g=e
}else{g=f
}
h= *_f64(a,uint32(l0)+120)
q= *_f64(a,uint32(l0)+112)
i=base.F64_div(base.F64_abs(h),base.F64_add(base.F64_abs(q),float64(1e-06)))
j=base.F64_mul(l3,h)
if base.F64_lt(i,j)!=0{k=i
}else{k=j
}
r= *_f64(a,uint32(l1)+32)
*_f64(a,uint32(l1)+32)=base.F64_add(base.F64_mul(b,g),base.F64_add(base.F64_mul(b,k),r))
}else{}
return
}
func Fn29439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 float64)float64{a:=m.M
var p,q,g,b,h,c,r,i,d,j,e,k,s,t,l,u float64
var f,n,o float64
var v int32
if l1==0{return float64(0)
}
p= *_f64(a,uint32(l1)+32)
q= *_f64(a,uint32(l1)+8)
g= *_f64(a,uint32(l1)+184)
b=base.F64_div(base.F64_mul(p,base.F64_div(q,g)),g)
h=float64(0.5)
c=float64(1)
r= *_f64(a,uint32(l2)+88)
i= *_f64(a,uint32(l2)+96)
v= *_i32(a,uint32(l0)+16)
d=base.F64_sub(c,base.F64_add(base.F64_mul(r,h),base.F64_div(base.F64_add(i,i),base.F64_convert_i32_s(v))))
if base.F64_gt(d,c)!=0{j=c
}else{j=d
}
if base.F64_lt(d,float64(0.5))!=0{e=h
}else{e=j
}
if base.F64_eq(e,math.Float64frombits(uint64(0xfff0000000000000)))!=0{k=math.Float64frombits(uint64(0x7ff0000000000000))
}else{k=base.F64_abs(base.F64_sqrt(e))
}
s= *_f64(a,uint32(l2)+32)
t= *_f64(a,uint32(l2)+8)
if base.F64_lt(b,float64(0))!=0{l=float64(-1e-06)
}else{l=float64(1e-06)
}
u=Fn37887(m,base.F64_div(base.F64_mul(s,t),base.F64_add(b,l)),base.F64_div(base.F64_convert_i32_s(l3),float64(100)))
a=m.M
f=base.F64_mul(k,base.F64_mul(b,u))
if base.F64_lt(l5,f)!=0{n=l5
}else{n=f
}
if base.F64_gt(l4,f)!=0{o=l4
}else{o=n
}
return o
}
func Fn29496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var d,e,n,f,g,h,i,j,a,b int32
var k,o int64
var l float64
d= *(*int32)(unsafe.Add(c,uint32(l2)+192))
e= *(*int32)(unsafe.Add(c,uint32(l2)+196))
if e&-2!=2{b=d
}else{if 1<uint32(l4-3){a=d
}else{if l5==8{a=d
}else{if l3!=0{n= *(*int32)(unsafe.Add(c,uint32(l0)+44))
if 2<=n{f= -2
}else{f=0
}
g=f
}else{g=0
}
h=g*(l5-8)+d
i=0
if i<h{j=h
}else{j=i
}
a=j
}
}
if e!=2{b=a
}else{k= *(*int64)(unsafe.Add(c,uint32(l1)+uint32(_consts[158])))
if k<=0{b=a
}else{o= *(*int64)(unsafe.Add(c,uint32(l1)+uint32(_consts[159])))
l=base.F64_div(base.F64_convert_i64_s(o),base.F64_convert_i64_u(k))
if base.F64_lt(l,float64(0.1))==0{b=a
}else{b=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(l,base.F64_convert_i32_s(a)),float64(0.1)))
}
}
}
}
return b
}
func Fn29502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var h,i,j,k,a,b,e,f,d,p,q,l,r,n,o,s int32
var g int32
h=0
switch l2-8{case 0:i=l4<<11|base.B2i32(1<uint32(l3))<<10
a=i+28170640
b=i+28174736
default:a=h
b=h
case 2:j=l4<<11|base.B2i32(1<uint32(l3))<<10
a=j+28192144
b=j+28196240
case 4:k=l4<<11|base.B2i32(1<uint32(l3))<<10
a=k+28213648
b=k+28217744
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if l4!=0{f=400
}else{f=553
}
if l4!=0{d=5000
}else{d=8000
}
if d<e{p= *(*int32)(unsafe.Add(c,uint32(a+l1<<2)))
g=p
}else{if e<f{q= *(*int32)(unsafe.Add(c,uint32(b+l1<<2)))
g=q
}else{l=l1<<2
r= *(*int32)(unsafe.Add(c,uint32(b+l)))
n= *(*int32)(unsafe.Add(c,uint32(l+a)))
o=d-f
s=base.I32_div_s((r-n)*(d-e)+int32(uint32(o)>>1),o)
g=s+n
}
}
return g
}
func Fn29592(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32)int32{a:=m.M
var c,g,e,f,b,h,i,j,k,l,d int32
if l4<=2{goto c
}
b=4
d:h= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
if l2<=base.I64_extend_i32_u(h<<(uint(i+7)%32)){goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[160]))
k= *_i32(a,uint32(l4<<2)+uint32(_consts[163]))
if j<k{goto a
}
l= *_i32(a,uint32(l4<<2)+uint32(_consts[164]))
d=l*b
b:return base.B2i32(l2==9223372036854775807)|base.B2i32(l3<=l2*base.I64_extend_i32_s(d)>>2)
c:c=1
g= *_i32(a,uint32(l0)+uint32(_consts[160]))
e=(638-g<<(uint(c)%32))>>8
if e<=c{goto e
}
f=e
f:b=f<<2
goto d
e:f=c
goto f
a:if 1<l4{d=b
goto b
}
d=int32(uint32(b)>>2)*6
goto b
}
func Fn29593(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32){b:=m.M
var d,a,e int32
var g,h,c,i,f,j,k float64
if l2==l3{}else{if l4==0{}else{if int32(1)<<(uint(l1)%32)&196615!=0{d=base.B2i32(uint32(l1)<=17)
}else{d=0
}
if d!=0{}else{a=l0+l1*112
e= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[165])))
if 6399<e{}else{*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[165])))=e+1
g= *(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[166])))
*(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[166])))=base.F64_add(g,base.F64_convert_i64_s(l3))
h= *(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[167])))
c=base.F64_convert_i64_s(l2)
*(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[167])))=base.F64_add(h,c)
i= *(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[168])))
*(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[168])))=base.F64_add(base.F64_mul(c,c),i)
f=base.F64_div(base.F64_convert_i64_s(l2-l3),base.F64_convert_i32_s(l4))
j= *(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[169])))
*(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[169])))=base.F64_add(f,j)
k= *(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[170])))
*(*float64)(unsafe.Add(b,uint32(a)+uint32(_consts[170])))=base.F64_add(base.F64_mul(c,f),k)
}
}
}
}
return
}
func Fn29643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,f,g,s,h,i,j,k,l,b,n,c,o,t,p int32
var q,r int32
d=9
if uint32(d)<=uint32(l2){e=d
}else{e=l2
}
f=3
if uint32(l2)<=uint32(f){g=f
}else{g=l2
}
if 13<=uint32(l5){i=l5-13
}else{if uint32(l5)<=9{s= *_i32(a,uint32(l5<<2)+uint32(_consts[171]))
h=s
}else{h= -1
}
i=h
}
j=2
k=int32(*_u8(a,uint32(i+l3<<(uint(j)%32))+uint32(_consts[172])))
l=g+253
for{b=l&255
if base.B2i32(uint32(e+6)<uint32(b))==0{n=l1+k<<(uint(j)%32)+97212+b*676
c= *_i32(a,uint32(n))
if k!=l4{o=c+1
t= *_i32(a,uint32(l0)+uint32(_consts[173]))
p=t<<6
if o<p{q=o
}else{q=p
}
r=q
}else{r=c-c>>4
}
*_i32(a,uint32(n))=r
l=b+3
continue
}
break
break
}
return
}
func Fn29652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int64
*_i32(a,uint32(l0)+160)=l9
*_i32(a,uint32(l0)+144)=l8
*_i32(a,uint32(l0)+140)=l7
*_i32(a,uint32(l0)+132)=l6
*_i32(a,uint32(l0)+128)=l5
*_i32(a,uint32(l0)+104)=l4
*_i32(a,uint32(l0)+100)=l3
*_i32(a,uint32(l0)+96)=l2
*_i32(a,uint32(l0)+92)=l1
*_i64(a,uint32(l0))=0
b=4096
c=288
d=10
*_i32(a,uint32(l0)+168)=b-int32(uint32(c)>>(uint(l5)%32))<<(uint(d)%32)
*_i32(a,uint32(l0)+164)=b-int32(uint32(c)>>(uint(l6)%32))<<(uint(d)%32)
e=l0+84
if l9!=0{f=25576536
p=f
q=f
}else{g=25579136
h=int32(*_u8(a,uint32(l12)))
if h!=4{i=25577728
}else{i=g
}
if 5<=l2{j=g
}else{j=i
}
k=25579136
l=int32(*_u8(a,uint32(l12)+2))
if l!=4{n=25577728
}else{n=k
}
if 5<=l1{o=k
}else{o=n
}
p=j+h<<3
q=o+l<<3
}
*_i32(a,uint32(e)+4)=p
*_i32(a,uint32(e))=q
*_i32(a,uint32(l0)+136)=l10
s= *_i64(a,uint32(l11))
*_i64(a,uint32(l0)+108)=s
t= *_i64(a,uint32(l11)+8)
*_i64(a,uint32(l0)+116)=t
r= *_i32(a,uint32(l11)+16)
*_i32(a,uint32(l0)+124)=r
return
}
func Fn29722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,k,l,n,o,f,g,h,b,c,p,i,j,d int32
if l3==0{return 0
}
e=l3<<2
k=int32(*_u8(a,uint32(e)+uint32(_consts[174])))
l=int32(*_u8(a,uint32(l1)))
n=int32(*_u8(a,uint32(e)+uint32(_consts[175])))
o=int32(*_u8(a,uint32(l0)))
f=63
g=int32(*_u8(a,uint32(l2)+uint32(_consts[176])))
h=int32(*_u8(a,uint32(l2)+uint32(_consts[177])))
if uint32(h)<uint32(g){b=g
}else{b=h
}
if base.I32_popcnt(b)!=1{d=f
}else{c=base.I32_ctz(b)-3
if 4<uint32(c){d=f
}else{p=int32(*_u8(a,uint32(l3)+uint32(_consts[178])))
i=3
j=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(c<<(uint(i)%32)))%64)))
d=((base.B2i32(c!=0)&base.B2i32(p!=j&7)-j<<1)*i+24)&255
}
}
return base.B2i32(uint32(o)<uint32(n))+base.B2i32(uint32(l)<uint32(k))+d
}
func Fn29728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int64{a:=m.M
var i,b,c,j,k,l,n,o,p,q int64
var r,s,d,e,f,g,w,t,x,u,h,v int32
i=0
r=0
if r<l2{s=l2
}else{s=r
}
d=l0
e=l1
f=s
g=l4
b=i
c=i
for{if f!=0{w=int32(*_i16(a,uint32(g)))
j=int64(*_u8(a,uint32(l3+w)))
t= *_i32(a,uint32(d))
x= *_i32(a,uint32(e))
k=j*base.I64_extend_i32_s(t-x)
l=512
n=10
u=4
o=base.I64_extend_i32_s(t)*j
d=d+u
e=e+u
f=f-1
g=g+2
b=int64(uint64(o*o+l)>>(uint(n)%64))+b
c=c+int64(uint64(k*k+l)>>(uint(n)%64))
continue
}
break
break
}
h=1
v=l6<<(uint(h)%32)-16
p=base.I64_extend_i32_u(int32(uint32(h<<(uint(v)%32))>>(uint(h)%32)))
q=base.I64_extend_i32_u(v)
*_i64(a,uint32(l5))=int64(uint64(b+p)>>(uint(q)%64))
return int64(uint64(c+p)>>(uint(q)%64))
}
func Fn29737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,g,h,f,b,i,e,j,k int32
var l,n int64
c= *_i32(a,uint32(l4)+uint32(_consts[179]))
d= *_i32(a,uint32(l4)+uint32(_consts[180]))
if d<=7{*_i32(a,uint32(l4)+uint32(_consts[180]))=d+1
g=base.I32_rem_s(c+d,int32(8))
f=g
}else{h=base.I32_rem_s(c+1,int32(8))
*_i32(a,uint32(l4)+uint32(_consts[179]))=h
f=c
}
b=l4+f*2120
*_i32(a,uint32(b)+2112)=l1
i= *_i32(a,uint32(l2)+uint32(_consts[181]))
e= *_i32(a,uint32(i))
j=int32(*_u8(a,uint32(e)+133))
*_u8(a,uint32(b))=uint8(j)
l= *_i64(a,uint32(e)+142)
*_i64(a,uint32(b)+9)=l
n= *_i64(a,uint32(e)+134)
*_i64(a,uint32(b)+1)=n
if l0!=0{k= *_i32(a,uint32(l2)+uint32(_consts[182]))
base.MemoryCopy(m,b+1041,k,l0)
}else{}
base.MemoryCopy(m,b+2072,l3,int32(40))
return
}
func Fn29744(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,i,j,e,k,f,l,n,o,d,b int32
g= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(g))
h=int32(*_u16(a,uint32(c)+155))
i= *_i32(a,uint32(l1+h&7<<2)+uint32(_consts[183]))
if i!=0{b=0
goto a
}
if l0==0{goto b
}
e=3
k=int32(*_u8(a,uint32(c)))
f=l1+l0*1336
l= *_i32(a,uint32(f+20))
n= *_i32(a,uint32(f+24))
o=int32(*_u8(a,uint32(k<<2+24791040+l<<1+n)))
d=int32(*_u8(a,uint32(o)+uint32(_consts[184])))
switch d-11{case 0,1:b=e
goto a
case 2,3,4,5:goto c
case 6:goto d
case 7:goto e
default:}
if d==4{b=e
goto a
}
c:b=d
a:return b&255
b:j=int32(*_u8(a,uint32(c)+133))
b=j
goto a
d:b=9
goto a
e:b=10
goto a
}
func Fn29751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,f,g,j,h,i,k,l,c,d,b,n int32
e=l4
f= *_i32(a,uint32(l0)+4076)
g=f*l1
j= *_i32(a,uint32(l0)+4072)
*_u8(a,uint32(g+j+l2))=uint8(e)
if int32(1)<<(uint(l3)%32)&399376==0{}else{h=2
i=l3<<(uint(h)%32)
k= *_i32(a,uint32(i)+uint32(_consts[185]))
l= *_i32(a,uint32(i)+uint32(_consts[186]))
c=l2+g
d=0
for{if k<=d{break
}
b=0
for{if l<=b{break
}
n= *_i32(a,uint32(l0)+4072)
*_u8(a,uint32(n+c+b))=uint8(e)
b=b+4
continue
break
}
c=c+f<<(uint(h)%32)
d=d+4
continue
break
}
}
return
}
func Fn29773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,q,i,d,f,e,j,g,h,a,r,k,s,l,n,o int32
var p int32
c=0
q=m.G0
i=256
d=q-i
m.G0=d
base.MemoryFill(m,d,c,i)
*(*int32)(unsafe.Add(b,uint32(l3)))=c
f=l0
e=c
j=c
b:if e==16{goto a
}
g=16
h=f
a=j
c:if g!=0{goto d
}
f=f+l1
e=e+1
j=a
goto b
e:m.G0=d+256
return base.B2i32(16<=e)
a:goto e
d:r=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
k=d+r
s=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if s!=0{goto f
}
l=1
*(*uint8)(unsafe.Add(b,uint32(k)))=uint8(l)
n=a+l
*(*int32)(unsafe.Add(b,uint32(l3)))=n
if l2<=a{goto a
}
o=n
g:p=1
g=g-p
h=h+p
a=o
goto c
f:o=a
goto g
}
func Fn29814(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,c,d,h int32
e= -3
*_i32(a,uint32(l0)+48)=e
b=3
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+52)=l1-b
*_i32(a,uint32(l0)+44)=e-l1
f=l1*e
*_i32(a,uint32(l0)+32)=f
*_i32(a,uint32(l0)+20)=b-l1
*_i32(a,uint32(l0)+12)=l1+b
g=l1*b
*_i32(a,uint32(l0))=g
c=1
*_i32(a,uint32(l0)+60)=g-c
d=l1<<(uint(c)%32)
h=2
*_i32(a,uint32(l0)+56)=d-h
*_i32(a,uint32(l0)+40)=d^ -2
*_i32(a,uint32(l0)+36)=f-c
*_i32(a,uint32(l0)+28)=f+c
*_i32(a,uint32(l0)+24)=h-d
*_i32(a,uint32(l0)+8)=d+h
*_i32(a,uint32(l0)+4)=g+c
return
}
func Fn29978(m*base.Module){a:=m.M
var b,g,c,d,e,f int32
b= *(*int32)(unsafe.Add(a,_consts[187]))
g= *(*int32)(unsafe.Add(a,_consts[188]))
if b!=g{c=18931
*(*int32)(unsafe.Add(a,_consts[189]))=c
d=18932
*(*int32)(unsafe.Add(a,_consts[190]))=d
*(*int32)(unsafe.Add(a,_consts[191]))=c
*(*int32)(unsafe.Add(a,_consts[192]))=d
e=18933
*(*int32)(unsafe.Add(a,_consts[193]))=e
f=18934
*(*int32)(unsafe.Add(a,_consts[194]))=f
*(*int32)(unsafe.Add(a,_consts[195]))=18935
*(*int32)(unsafe.Add(a,_consts[196]))=e
*(*int32)(unsafe.Add(a,_consts[197]))=f
*(*int32)(unsafe.Add(a,_consts[198]))=18936
*(*int32)(unsafe.Add(a,_consts[199]))=18937
*(*int32)(unsafe.Add(a,_consts[188]))=b
}else{}
return
}
func Fn30604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,x,d,b,e,f,k,l,y,c,g,n,o,p,q,r int32
var s,t,h,i,z,A,u,v,w,B int32
j=0
x= *_i32(a,uint32(l0)+312)
if j<x{d= *_i32(a,uint32(l3))
b=0
e=j
for{f= *_i32(a,uint32(l0)+112)
if f!=0{k=2
l= *_i32(a,uint32(d+b<<(uint(k)%32)))
y= *_i32(a,uint32(l2+e<<(uint(k)%32)))
c=l
g=y
for{n=2
o=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(c+n))=uint16(o)
*_u16(a,uint32(c))=uint16(o)
p=c+4
if uint32(p)<uint32(l+f<<1){c=p
g=g+n
continue
}
break
break
}
}else{}
q=1
r=f<<(uint(q)%32)
s=2
t=q
h=d+(b|1)<<(uint(s)%32)
i=d+b<<(uint(s)%32)
for{if r!=0{z= *_i32(a,uint32(h))
A= *_i32(a,uint32(i))
base.MemoryCopy(m,z,A,r)
}else{}
u=4
v=t-1
if v!=0{t=v
h=h+u
i=i+u
continue
}
break
break
}
w=b+2
B= *_i32(a,uint32(l0)+312)
if w<B{b=w
e=e+1
continue
}
break
break
}
}else{}
return
}
func Fn30662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,i,j,c,d,e,k,l,n,f,b,o,g,p,q int32
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
c=1
d= *_i32(a,uint32(l0)+4)
if l1!=c{goto b
}
f=c
c:b=Fn30667(m,l0,f,128)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
g=0
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=g
p= *_i32(a,uint32(d)+72)
*_i32(a,uint32(d)+72)=b
*_i32(a,uint32(b)+44)=p
q=m.G0
m.G0=q+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=l1
*_i32(a,uint32(e)+20)=14
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n==0{f=l1
goto c
}
d:return 0
}
func Fn30663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,i,j,c,d,e,k,l,n,f,b,o,g,p,q int32
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
c=1
d= *_i32(a,uint32(l0)+4)
if l1!=c{goto b
}
f=c
c:b=Fn30667(m,l0,f,128)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
g=0
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=g
p= *_i32(a,uint32(d)+68)
*_i32(a,uint32(d)+68)=b
*_i32(a,uint32(b)+44)=p
q=m.G0
m.G0=q+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=l1
*_i32(a,uint32(e)+20)=14
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n==0{f=l1
goto c
}
d:return 0
}
func Fn30691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,p,q,c,r,b,h,s,d,t,u,i,v,j,k int32
var e,l,n,o int32
f=0
if l3<=f{}else{g= *_i32(a,uint32(l0)+112)
if g==0{}else{p= *_i32(a,uint32(l0)+460)
q= *_i32(a,uint32(p)+28)
c=f
for{r= *_i32(a,uint32(l1+c<<2))
b=r
h=g
for{s=int32(*_u8(a,uint32(b)))
d=1
t= *_i32(a,uint32(q+int32(uint32(s)>>(uint(d)%32))&124))
u=int32(*_u8(a,uint32(b+d)))
i=2
v=int32(*_u8(a,uint32(b+i)))
j=t+u<<4&4032+int32(uint32(v)>>(uint(i)%32))&62
k=int32(*_u16(a,uint32(j)))
e=k+d
if e!=e&65535{l=k
}else{l=e
}
*_u16(a,uint32(j))=uint16(l)
n=h-1
if n!=0{b=b+3
h=n
continue
}
break
break
}
o=c+1
if o!=l3{c=o
continue
}
break
break
}
}
}
return
}
func Fn30698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,q,r,c,s,b,g,t,h,i,u,v,w,j,k int32
var l,d,n,o,p int32
e=0
if l3<=e{}else{f= *_i32(a,uint32(l0)+112)
if f==0{}else{q= *_i32(a,uint32(l0)+460)
r= *_i32(a,uint32(q)+28)
c=e
for{s= *_i32(a,uint32(l1+c<<2))
b=s
g=f
for{t=int32(*_i16(a,uint32(b)))
h=7
i=2
u= *_i32(a,uint32(r+t>>(uint(h)%32)<<(uint(i)%32)))
v=int32(*_i16(a,uint32(b+i)))
w=int32(*_i16(a,uint32(b+4)))
j=1
k=u+v&-64+w>>(uint(h)%32)<<(uint(j)%32)
l=int32(*_u16(a,uint32(k)))
d=l+j
if d!=d&65535{n=l
}else{n=d
}
*_u16(a,uint32(k))=uint16(n)
o=g-1
if o!=0{b=b+6
g=o
continue
}
break
break
}
p=c+1
if p!=l3{c=p
continue
}
break
break
}
}
}
return
}
func Fn30800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,b int32
c=Fn37990(m,l1,8552139)
a=m.M
if c==0{goto b
}
l=Fn37990(m,l1,8928551)
a=m.M
if l==0{goto c
}
o=Fn37990(m,l1,8853346)
a=m.M
if o!=0{b=12
goto d
}
p=int32(*_u8(a,uint32(l0)+32))
*_u8(a,uint32(l2))=uint8(p)
a:b=0
d:return b
b:d= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l2))=d
e= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l2)+4)=e
f= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l2)+8)=f
g= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l2)+12)=g
h= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l2)+16)=h
i= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l2)+20)=i
j= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l2)+24)=j
k= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l2)+28)=k
goto a
c:n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l2))=n
goto a
}
func Fn30811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,d,b,e,f,p,g,q,c,h,i,r,s,j int32
var k,t int32
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
d=6
b=Fn37997(m,l2)
a=m.M
e=b+d
if-5<=b{goto b
}
if e!=0{j=d
goto c
}
c=0
d:if b!=0{goto e
}
f:h=0
i=c+b
r=int32(*(*uint16)(unsafe.Add(a,_consts[200])))
*_u16(a,uint32(i)+4)=uint16(r)
s= *(*int32)(unsafe.Add(a,_consts[201]))
*_i32(a,uint32(i))=s
*_i32(a,uint32(l3))=c
*_i32(a,uint32(l4))=h
j=h
c:k=j
g:t=m.G0
m.G0=t+32
return k
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0))
p= *_i32(a,uint32(f)+4)
g=m.T0[p].(func(*base.Module,int32,int32)int32)(m,f,e)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
if g!=0{c=g
goto d
}
k=64
goto g
h:return 0
e:base.MemoryCopy(m,c,l2,b)
goto f
}
func Fn30830(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,p,q,c,g,r,b,h,s,t,u,i,j,k,v int32
var l,n,d,e int32
f=0
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
c=q-16
m.G0=c
g=85
r= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
if uint32(r)<=uint32(b+3){d=f
e=g
goto a
}
h= *_i32(a,uint32(l0)+20)
if h!=0{goto c
}
i= *_i32(a,uint32(l0))
if i==0{goto d
}
j=b
k=i+b
e:v= *_i32(a,uint32(k))
l=j
n=v
f: *_i32(a,uint32(l0)+8)=l+4
d=n
e=0
a: *_i32(a,uint32(l1))=e
m.G0=c+16
return d
b:base.Wasm_trap_unreachable()
for{}
d:l=b
n=0
goto f
c:s=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+12,4)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
if s!=4{d=f
e=g
goto a
}
u= *_i32(a,uint32(l0)+8)
j=u
k=c+12
goto e
g:return 0
}
func Fn30949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,d,q,r,s,e,b,t,c,f int32
var u,g,h,v,i,j,k,l,w,n,o int64
p= *_i32(a,uint32(l0)+340)
u=int64(*_i32(a,uint32(p+l1<<2)))
d= *_i32(a,uint32(l0)+220)
if d==0{g=int64(*_i16(a,uint32(l0)+250))
if g==0{q= *_i32(a,uint32(l0)+212)
c=q
}else{h=int64(*_i16(a,uint32(l0)+248))
if h==0{r= *_i32(a,uint32(l0)+216)
c=r
}else{v=int64(*_i32(a,uint32(l0)+212))
i=v*h
j=63
k= -8192
l=14
w=int64(*_i32(a,uint32(l0)+216))
n=w*g
s=m.G0
e=16
b=s-e
m.G0=b
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(n+n>>(uint(j)%64)-k)>>(uint(l)%64)))
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(int64(uint64(i+i>>(uint(j)%64)-k)>>(uint(l)%64)))
t=Fn30833(m,b+8)
a=m.M
m.G0=b+e
c=t
}
}
*_i32(a,uint32(l0)+220)=c
f=c
}else{f=d
}
o=base.I64_extend_i32_s(f)*u
return base.I32_wrap_i64(int64(uint64(o+o>>63+32768)>>16))
}
func Fn30969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,i,v,j,w,k,x,y,l,n,z,o,A,B,d int32
var e,f,p,q,r,g,s,h,C,t,c int32
_=x
u=m.G0
b=u-16
m.G0=b
i=Fn30803(m,l0,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{c=i
goto b
}
j=Fn30802(m,l0,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k= *_i32(a,uint32(b)+12)
if k!=0{c=k
goto b
}
if uint32((j+32767)&65535)<2{goto d
}
e:n=Fn30803(m,l0,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n!=0{c=n
goto b
}
f:o=Fn30819(m,l0,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if o!=0{c=o
goto b
}
B= *_i32(a,uint32(l0)+32)
d=0
if l2==d{h=d
goto c
}
e=B
f=l1
p=l2
g:q=int32(*_u8(a,uint32(e)))
r=int32(*_u8(a,uint32(f)))
if q==r{goto h
}
h=q-r
c:Fn30821(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h!=0{goto i
}
t=0
j:c=t
b:m.G0=b+16
return c
a:return 0
d:x=Fn30830(m,l0,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l= *_i32(a,uint32(b)+12)
if l!=0{c=l
goto b
}
if j==32769{goto f
}
goto e
h:g=1
s=p-g
if s!=0{e=e+g
f=f+g
p=s
goto g
}
h=d
goto c
i:t=2
goto j
}
func Fn30980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,f,l,n,c,o,g,d,p,q,b,r,s,e,t,u int32
var v,h,i,j int32
_=v
k=0
*_i64(a,uint32(l3))=0
f= *_i32(a,uint32(l0)+496)
if f!=0{goto b
}
c:return 0
b:l= *_i32(a,uint32(f)+40)
if l==0{j=k
goto a
}
n=16
c=l1<<(uint(n)%32)|l2
o= *_i32(a,uint32(f)+36)
g=o+l<<4-n
d=o
d:p=4
q=base.I32_div_s((g-d)>>(uint(p)%32),int32(2))
b=d+q<<(uint(p)%32)
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(b)+4)
e=r<<16|s
if c==e{goto e
}
v=base.B2i32(uint32(e)<uint32(c))
if uint32(e)<uint32(c){goto f
}
h=d
g:if uint32(e)<uint32(c){goto h
}
i=b-16
i:if uint32(h)<=uint32(i){g=i
d=h
goto d
}
j=k
a: *_i32(a,uint32(l3)+4)=j
goto c
e:t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=t
u= *_i32(a,uint32(b)+12)
j=u
goto a
f:h=b+16
goto g
h:i=g
goto i
}
func Fn31028(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,b,g,k,h,i,l,n,e,f,o,p,q,r,s int32
var t,u,c int32
d=0
j=m.G0
b=j-16
m.G0=b
g= *_i32(a,uint32(l0)+36)
if g==d{c=d
goto a
}
k= *_i32(a,uint32(g)+28)
h=l0+36
i=Fn31039(m,h,l1,b+12,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(b)+4)=i
if i!=0{c=d
goto a
}
n= *_i32(a,uint32(b)+12)
if n==0{c=d
goto a
}
e= *_i32(a,uint32(b)+8)
f=Fn30775(m,k,e+1,b+4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+4)
if p==0{goto c
}
d:s= *_i32(a,uint32(l0)+68)
if s!=0{c=f
goto a
}
t= *_i32(a,uint32(h))
Fn30820(m,t,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=f
a:m.G0=b+16
return c
b:return 0
c:if e!=0{goto e
}
f:r=0
*_u8(a,uint32(e+f))=uint8(r)
goto d
e:q= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,f,q,e)
goto f
}
func Fn31143(m*base.Module,l0 int32)int32{a:=m.M
var j,b,c,e,k,l,n,f,o,p,q,d,g,h,r,s int32
var t,u,v,w,i,x int32
j=m.G0
b=j-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(c)+504)
k= *_i32(a,uint32(c)+100)
l= *_i32(a,uint32(c)+84)
if l==0{goto b
}
f=Fn30756(m,e,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f!=0{goto c
}
q= *_i32(a,uint32(b)+12)
d=q
d: *_i32(a,uint32(l0)+160)=d
g=d
h=0
e:r= *_i32(a,uint32(g)+156)
s= *_i32(a,uint32(r))
Fn30731(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+160)
v= *_i32(a,uint32(u)+156)
Fn30730(m,k,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(i)+156)=0
x= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(i)+156)=x
m.G0=b+16
return h
b:n= *_i32(a,uint32(e)+84)
d=n
goto d
a:return 0
c:p= *_i32(a,uint32(l0)+160)
g=p
h=f
goto e
}
func Fn31191(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,h,i,j,f,k,g,l,e,n,o,p,q,b int32
c=6
d= *_i32(a,uint32(l0)+140)
if d==0{b=c
goto a
}
if l1==0{b=c
goto a
}
h= *_i32(a,uint32(d)+68)
if h==0{b=c
goto a
}
i=int32(*_u8(a,uint32(l1)))
if i==0{b=c
goto a
}
j= *_i32(a,uint32(d)+88)
f=Fn30744(m,l1,j)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if f==0{b=c
goto a
}
g= *_i32(a,uint32(d)+76)
if g==0{b=c
goto a
}
l= *_i32(a,uint32(f))
e=g+l<<4
n= *_i32(a,uint32(e)+4)
switch n-1{case 0:goto d
case 1:goto e
case 2:goto f
default:b=c
}
a:return b
c:return 0
b:b=0
goto a
f: *_i32(a,uint32(l2))=3
q= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l2)+4)=q
goto b
e: *_i32(a,uint32(l2))=2
p= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l2)+4)=p
goto b
d: *_i32(a,uint32(l2))=1
o= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l2)+4)=o
goto b
}
func Fn31449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,c,d,i,j,k,l,f,e,n,o,h,p,q int32
g= *_i32(a,uint32(l0))
b=l3>>(uint(g)%32)
c=l2>>(uint(g)%32)
if c<0{goto c
}
d= *_i32(a,uint32(l0)+104)
if d<c{goto c
}
if b<0{f=d
e=c
goto a
}
if d<b{f=d
e=c
goto a
}
i= *_i32(a,uint32(l0)+116)
j= *_i32(a,uint32(l0)+112)
k=int32(*_u8(a,uint32(i+l1>>3-b*j)))
if k<<(uint(l1&7)%32)&128==0{f=d
e=c
goto a
}
b:return
a:if f<e{goto b
}
n= *_i32(a,uint32(l0)+116)
o= *_i32(a,uint32(l0)+112)
h=n+l1>>3-e*o
p=int32(*_u8(a,uint32(h)))
q=p|int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
*_u8(a,uint32(h))=uint8(q)
goto b
c:if b<0{goto b
}
l= *_i32(a,uint32(l0)+104)
f=l
e=b
goto a
}
func Fn31495(m*base.Module,l0 int32){a:=m.M
var k,b,l,n,e,c,f,o,p,g,h,d,i,q,j int32
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
f=Fn30732(m,l,1,n,e,c,b+12)
a=m.M
o=m.ExcPending
if o!=0{return
}
*_i32(a,uint32(l0))=f
p= *_i32(a,uint32(b)+12)
if p==0{if c==0{}else{if f==c{}else{g= *_i32(a,uint32(l0)+16)
if g<=0{}else{h= *_i32(a,uint32(l0)+20)
d=h
for{i= *_i32(a,uint32(d))
if i!=0{q= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=q+(i-c)
}else{}
j=d+4
if uint32(j)<uint32(h+g<<2){d=j
continue
}
break
break
}
}
}
}
*_i32(a,uint32(l0)+8)=e
}else{}
m.G0=b+16
return
}
func Fn31617(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,k,v,w,d,x,e,y,l,f,n,o,p,q,z int32
var A,r,B,s,b,C,g,h,D,t,u,i int32
if l1<=0{goto f
}
w= *_i32(a,uint32(l0))
d=Fn31601(m,l0,l2)
a=m.M
x=m.ExcPending
if x!=0{goto g
}
if w*28<=l1{i=d
goto a
}
if d!=0{i=d
goto a
}
e=0
y= *_i32(a,uint32(l2))
l=28
f=base.I32_div_u_s(l1,l)
n=l1-f*l
o=f+base.B2i32(n!=e)
p=y-o
if p<=e{goto b
}
q=p<<2
if q==0{goto b
}
z= *_i32(a,uint32(l2)+12)
base.MemoryFill(m,z+o<<2,int32(0),q)
b:A= *_i32(a,uint32(l2)+12)
r=A+f<<2
B= *_i32(a,uint32(r))
s= -1
*_i32(a,uint32(r))=B&int32(int64(s<<(uint(n)%32))^int64(s))
b= *_i32(a,uint32(l2))
if 0<b{goto h
}
if b!=0{goto c
}
d: *_i32(a,uint32(l2)+8)=0
c:i=e
a:return i
f:c=0
*_i32(a,uint32(l2))=c
*_i32(a,uint32(l2)+8)=c
j= *_i32(a,uint32(l2)+4)
if j<=c{goto e
}
k=j<<2
if k==0{goto e
}
v= *_i32(a,uint32(l2)+12)
base.MemoryFill(m,v,int32(0),k)
e:return 0
g:return 0
h:C= *_i32(a,uint32(l2)+12)
g=C+b<<2-4
h=b+1
i:D= *_i32(a,uint32(g))
if D!=0{goto c
}
*_i32(a,uint32(l2))=h-2
t=1
u=h-t
if t<u{g=g-4
h=u
goto i
}
goto d
goto d
}
func Fn32431(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,k,l,d,c,e,n,o,p,q,r int32
var f,g int64
h=m.G0
b=h-112
m.G0=b
i=int32(*_u8(a,uint32(l0)+56))
if i==1{goto c
}
d:d=0
*_i32(a,uint32(l0)+44)=d
*_i32(a,uint32(l0)+32)=d
f=0
*_i64(a,uint32(l0)+24)=f
*_i64(a,uint32(l0)+48)=f
*_i64(a,uint32(l0)+8)=f
*_u16(a,uint32(l0)+16)=uint16(d)
c=b+24
*_u8(a,uint32(c)+8)=uint8(d)
*_i32(a,uint32(c)+4)=34
*_i32(a,uint32(c))=b+36
e=b+84
*_u8(a,uint32(e)+24)=uint8(d)
*_i64(a,uint32(e)+16)=8927
*_i64(a,uint32(e)+8)=11884901889
*_i64(a,uint32(e))=4294967291705032713
*_i32(a,uint32(e)+12)=3
*_i32(a,uint32(c)+76)=d
g= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
Fn32751(m,c,b+8,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn32411(m,l0,c,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(c)+8))
if p!=0{goto e
}
b:m.G0=b+112
return
c:j= *_i32(a,uint32(l0)+48)
Fn34280(m,j)
a=m.M
k=m.ExcPending
if k==0{l=0
*_u8(a,uint32(l0)+56)=uint8(l)
goto d
}
a:return
e:q= *_i32(a,uint32(c))
Fn34280(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn32533(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,c,j,k,l,n,b,e,f,d,o,p,q,r int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0)+4)=25856612
*_i32(a,uint32(l0))=25856588
c= *_i32(a,uint32(l0)+264)
if c!=0{goto d
}
e:Fn32448(m,l0+24)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b!=0{goto f
}
g:r=m.G0
m.G0=r+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return 0
f:e=b-4
f= *_i32(a,uint32(e))
if f!=0{goto h
}
b:Fn33742(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:d=f<<6+b+ -64
i:o=Fn35521(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=o{d=d+ -64
goto i
}
goto b
goto b
}
func Fn32534(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,k,l,n,b,e,f,d,o,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0)+4)=25856612
*_i32(a,uint32(l0))=25856588
c= *_i32(a,uint32(l0)+264)
if c!=0{goto d
}
e:Fn32448(m,l0+24)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b!=0{goto f
}
g:Fn33742(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return
f:e=b-4
f= *_i32(a,uint32(e))
if f!=0{goto h
}
b:Fn33742(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:d=f<<6+b+ -64
i:o=Fn35521(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=o{d=d+ -64
goto i
}
goto b
goto b
}
func Fn32535(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,e,c,k,l,n,o,b,f,g,d,p,q,r int32
var s int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=25856612
e=l0-4
*_i32(a,uint32(e))=25856588
c= *_i32(a,uint32(l0)+260)
if c!=0{goto d
}
e:Fn32448(m,l0+20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b!=0{goto f
}
g:s=m.G0
m.G0=s+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return 0
f:f=b-4
g= *_i32(a,uint32(f))
if g!=0{goto h
}
b:Fn33742(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:d=g<<6+b+ -64
i:p=Fn35521(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=p{d=d+ -64
goto i
}
goto b
goto b
}
func Fn32645(m*base.Module,l0 int32)int32{a:=m.M
var h,n,b,o,p,c,e,q,i,r,s,t,f,u,j,v int32
var w,x,k,y,d,g,z,l,A,B,C,D,E,F int32
h=0
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=h
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+252)
switch p{case 0,3:goto h
case 1,4:goto i
case 2:i=h
goto f
case 5,6:goto j
case 7,8:goto k
default:}
a:base.Wasm_trap_unreachable()
for{}
l:r=int32(*_u8(a,uint32(l0)+29))
s= *_i32(a,uint32(l0)+256)
t=int32(*_u8(a,uint32(l0)+28))
f=l0+264
Fn32683(m,o,1,i,r,s,t,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
j=l0+8
v=Fn32358(m,f,j,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(l0)+16)
k=0
y= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+252)
switch y{case 0,3:goto m
case 1,4:goto n
case 2:l=k
goto g
case 5,6:goto o
case 7,8:goto p
default:}
c:base.Wasm_trap_unreachable()
for{}
f:goto l
d:q=int32(*_u8(a,uint32(e+c)))
i=q
goto f
k:if 4<=uint32(c){goto a
}
e=25859088
goto d
j:if 4<=uint32(c){goto a
}
e=25859084
goto d
i:if 4<=uint32(c){goto a
}
e=25859080
goto d
h:if 4<=uint32(c){goto a
}
e=25859076
goto d
b:return 0
q:A=int32(*_u8(a,uint32(l0)+29))
B= *_i32(a,uint32(l0)+256)
C=int32(*_u8(a,uint32(l0)+28))
Fn32683(m,x,k,l,A,B,C,0,f)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E=Fn32358(m,f,j,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
m.G0=b+16
return E+v
g:goto q
e:z=int32(*_u8(a,uint32(g+d)))
l=z
goto g
p:if 4<=uint32(d){goto c
}
g=25859088
goto e
o:if 4<=uint32(d){goto c
}
g=25859084
goto e
n:if 4<=uint32(d){goto c
}
g=25859080
goto e
m:if 4<=uint32(d){goto c
}
g=25859076
goto e
}
func Fn32819(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,c,l,f,g,d,e,h,i,n,o,p,j,q int32
b= *_i32(a,uint32(l0)+32)
k= *_i32(a,uint32(l0)+12)
if b<k{goto a
}
if b<=0{goto a
}
c=Fn34278(m,b<<3)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto a
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
if b<g{goto d
}
d=g
e:e=b<<1
if d<e{goto f
}
h=e
g:i=h<<2
if i!=0{goto h
}
i:n=int32(*_u8(a,uint32(l0)+16))
if n!=0{goto j
}
c:p=1
*_u8(a,uint32(l0)+16)=uint8(p)
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l0)+8)=c
a:j= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=j+1
q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(q+j<<2))=l1
return
b:return
d:d=b
goto e
f:h=d
goto g
h:base.MemoryCopy(m,c,f,i)
goto i
j:Fn34280(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn32820(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,c,l,f,g,d,e,h,i,n,o,p,j,q int32
b= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+8)
if b<k{goto a
}
if b<=0{goto a
}
c=Fn34278(m,b<<3)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto a
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+8)
if b<g{goto d
}
d=g
e:e=b<<1
if d<e{goto f
}
h=e
g:i=h<<2
if i!=0{goto h
}
i:n=int32(*_u8(a,uint32(l0)+12))
if n!=0{goto j
}
c:p=1
*_u8(a,uint32(l0)+12)=uint8(p)
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=c
a:j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=j+1
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(q+j<<2))=l1
return
b:return
d:d=b
goto e
f:h=d
goto g
h:base.MemoryCopy(m,c,f,i)
goto i
j:Fn34280(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn32849(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,c,l,f,g,d,e,h,i,n,o,p,j,q int32
b= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+16)
if b<k{goto a
}
if b<=0{goto a
}
c=Fn34278(m,b<<3)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto a
}
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
if b<g{goto d
}
d=g
e:e=b<<1
if d<e{goto f
}
h=e
g:i=h<<2
if i!=0{goto h
}
i:n=int32(*_u8(a,uint32(l0)+20))
if n!=0{goto j
}
c:p=1
*_u8(a,uint32(l0)+20)=uint8(p)
*_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(l0)+12)=c
a:j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=j+1
q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(q+j<<2))=l1
return
b:return
d:d=b
goto e
f:h=d
goto g
h:base.MemoryCopy(m,c,f,i)
goto i
j:Fn34280(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn32948(m*base.Module)int32{a:=m.M
var g,c,h,i,j,k,b,l,d,n,o,p,f,q,r,s int32
var t,u,v,w,x,y int32
var e int64
_,_=o,v
g=m.G0
c=g-160
m.G0=c
h= *(*int32)(unsafe.Add(a,_consts[202]))
if h==2{goto b
}
i=Fn35370(m,28248148)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
k=1
*(*uint8)(unsafe.Add(a,_consts[203]))=uint8(k)
b=c+8
e=0
*_i64(a,uint32(b)+24)=e
l=0
*_u8(a,uint32(b)+20)=uint8(l)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=c+60
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
d= -156
c:n=int32(*_i16(a,uint32(d)+uint32(_consts[204])))
o=Fn35407(m,b,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=d+2
if f!=0{d=f
goto c
}
q=Fn35419(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35455(m,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[205]))=s
Fn33793(m,13,21295)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35414(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn35371(m,28248148)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *(*int32)(unsafe.Add(a,_consts[205]))
m.G0=c+160
return y
a:return 0
}
func Fn32960(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,d,e,k,c,f,g,h,l,n,i,o int32
b=Fn34278(m,52)
a=m.M
j=m.ExcPending
if j!=0{return
}
if b!=0{d= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=d
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=e
k=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+8)=uint8(k)
c=l1+12
if c==d{f=12
g=b+f
*_i32(a,uint32(b))=g
h=e*f
if h==0{}else{base.MemoryCopy(m,g,c,h)
}
}else{l=0
*_u8(a,uint32(l1)+8)=uint8(l)
*_i32(a,uint32(l1)+4)=3
*_i32(a,uint32(l1))=c
}
*_i32(a,uint32(l0))=b
n= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(b)+48)=n
return
}
i=0
*_i32(a,uint32(l0))=i
o= *_i32(a,uint32(l2))
if o<=i{*_i32(a,uint32(l2))=7
}else{}
return
}
func Fn33010(m*base.Module,l0 int32,l1 float64)float64{a:=m.M
var i,j,k,l,e,b,n,o,p,q,f,c,r,s,t,u int32
var d,v,g,w,x,y,z,A int32
var B,C int64
var h float64
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+8)
if l!=0{goto a
}
e= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(e)+80)
if b==0{goto b
}
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+56)
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if p==0{goto b
}
d=1
d:if d!=0{goto a
}
v= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(v)+88)
w= *_i32(a,uint32(g))
x= *_i32(a,uint32(w)+136)
y=m.T0[x].(func(*base.Module,int32)int32)(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y!=1{goto f
}
a:B= *_i64(a,uint32(l0)+16)
h=base.F64_floor(base.F64_div(l1,base.F64_convert_i64_s(B)))
g:A=m.G0
m.G0=A+32
return h
e:base.Wasm_trap_unreachable()
for{}
f:C= *_i64(a,uint32(l0)+16)
h=base.F64_div(l1,base.F64_convert_i64_s(C))
goto g
b:f=0
c= *_i32(a,uint32(e)+84)
if c==f{d=f
goto d
}
r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+56)
t=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
u=m.ExcPending
if u==0{d=t
goto d
}
c:return float64(0)
}
func Fn33053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,c,d,n,o,p,e,f,q,g,r,s,t,u,h,b int32
var v,w,x,i,y,z,A,B,C,D,j,k int32
_,_=n,C
l=m.G0
c=l+ -64
m.G0=c
d=l0+12
n=Fn35527(m,d,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+20)
e=int32(*_i16(a,uint32(l0)+16))
if e<0{goto c
}
f=e>>5
d:Fn35564(m,d,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=192
if l4&g!=g{goto e
}
switch l4&15-10{case 0:goto f
case 1:goto g
default:case 3:h= -1
goto h
}
e:h=l4
h:b=h
b:if b&207==201{goto i
}
j:x= *_i32(a,uint32(l0)+8)
i=Fn35514(m,c,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35532(m,i,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn35440(m,x,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn35521(m,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=int32(*_u16(a,uint32(l0)+16))
if j&1!=0{goto k
}
k=j&30
l: *_u16(a,uint32(l0)+16)=uint16(k)
m.G0=c- -64
return
a:return
c:f=p
goto d
g:t= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(t))
b=u
goto b
f:r= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(r+int32(uint32(l4)>>11)&2097148))
b=s
goto b
i:v= *_i32(a,uint32(l1)+12)
Fn33052(m,l0,l3,v+int32(uint32(b)>>12)&1048574+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto j
k:k=2
goto l
}
func Fn33068(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var v,w float64
var x,h,i,j,k,l,b,n,c,d,y,z,A,B,e,C int32
var D,E,F,G,H int32
var o,f,g,p,q,r,s,t,u,I int64
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))=l1
if 0<l1{goto a
}
H=0
*_u16(a,uint32(l0)+12)=uint16(H)
b:return
a:v=Fn37880(m,base.F64_convert_i64_u(l1))
a=m.M
x= *_i32(a,uint32(l0)+8)
w=Fn37880(m,base.F64_convert_i32_s(x))
a=m.M
h=base.I32_trunc_sat_f64_s(base.F64_div(v,w))
i=h+1
j= *_i32(a,uint32(l0)+8)
k=i&65535
if j==0{goto c
}
o=base.I64_extend_i32_u(j)
if k&1!=0{goto d
}
f=1
e:l=int32(uint32(k)>>1)
if l!=0{goto f
}
t=f
g:u=t
h:I= *_i64(a,uint32(l0))
if I<u{goto i
}
c=i
j: *_u16(a,uint32(l0)+12)=uint16(c)
d= *_i32(a,uint32(l0)+80)
if d!=0{goto k
}
l:e= *_i32(a,uint32(l0)+84)
if e==0{goto b
}
C= *_i32(a,uint32(l0)+8)
D=int32(*_i16(a,uint32(l0)+12))
E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+16)
m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,e,C,D,l2)
a=m.M
G=m.ExcPending
if G!=0{goto m
}
return
c:u=0
goto h
d:f=o
goto e
f:b=l
g=o
p=f
n:q=g*g
if b&1!=0{goto o
}
r=1
p:s=r*p
n=int32(uint32(b)>>1)&32767
if n!=0{b=n
g=q
p=s
goto n
}
t=s
goto g
o:r=q
goto p
i:c=h
goto j
k:y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(d))
A= *_i32(a,uint32(z)+16)
m.T0[A].(func(*base.Module,int32,int32,int32,int32))(m,d,y,base.I32_extend16_s(c),l2)
a=m.M
B=m.ExcPending
if B==0{goto l
}
m:return
}
func Fn33144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,i,j,e int32
var d,k int64
b=0
d=0
f=m.G0
c=f-16
m.G0=c
g= *_i32(a,uint32(l1)+28)
k= *_i64(a,uint32(l1)+16)
*_i32(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i32(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=d
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0))=25875116
*_i64(a,uint32(l0)+16)=k
*_i32(a,uint32(l0)+28)=g
h= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=h
*_i32(a,uint32(c)+12)=b
Fn33145(m,l0,l1,c+12)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j= *_i32(a,uint32(l0)+52)
if 0<=j{e=56
base.MemoryCopy(m,l0+e,l1+e,int32(768))
}else{}
m.G0=c+16
return l0
}
func Fn33312(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,d,p,q,r,e int32
var s,t,u,v,w,x int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25880088
b= *_i32(a,uint32(l0)+80)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+80)=0
c= *_i32(a,uint32(l0)+68)
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+68)=0
d= *_i32(a,uint32(l0)+72)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+76)
if e!=0{goto i
}
j:v=Fn33564(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=m.G0
m.G0=x+32
return v
b:base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return 0
e:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto f
g:p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
goto h
i:s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+76)=0
goto j
}
func Fn33539(m*base.Module,l0 int32){a:=m.M
var c,d,x,g,l,y,n,h,z,A,i,j,B,k,o,b int32
var p,q,r,e,s,C,f,t,u,v,w int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
x= *_i32(a,uint32(d)+8)
g=int32(*_i16(a,uint32(d)+4))
if g<0{goto c
}
l=g>>5
d:if uint32(l)<=uint32(c){f=65535
goto b
}
y= *_i32(a,uint32(d)+16)
if g&2!=0{goto e
}
n=y
f:h=int32(*_u16(a,uint32(c<<1+n)))
if h&64512!=55296{f=h
goto b
}
z= *_i32(a,uint32(l0)+8)
if z<=c+1{f=h
goto b
}
A= *_i32(a,uint32(d)+8)
i=int32(*_i16(a,uint32(d)+4))
if i<0{goto g
}
j=i>>5
h:if uint32(j)<=uint32(c){e=65535
goto a
}
B= *_i32(a,uint32(d)+16)
if i&2!=0{goto i
}
k=B
j:o=k+c<<1
b=int32(*_u16(a,uint32(o)))
if b&63488!=55296{e=b
goto a
}
if b&1024==0{goto k
}
if c<=0{e=b
goto a
}
r=int32(*_u16(a,uint32(o-2)))
if r&64512!=55296{e=b
goto a
}
e=b+r<<10-56613888
a:s=e
l:C= *_i32(a,uint32(l0)+4)
u=s
v=C
m:if uint32(u)<65536{goto n
}
w=2
o: *_i32(a,uint32(l0)+4)=w+v
return
b:if f&63488==55296{goto p
}
t=f
q:u=t
v=c
goto m
c:l=x
goto d
e:n=d+6
goto f
g:j=A
goto h
i:k=d+6
goto j
k:p=c+1
if p==j{e=b
goto a
}
q=int32(*_u16(a,uint32(k+p<<1)))
if q&64512!=56320{e=b
goto a
}
s=b<<10+q-56613888
goto l
p:t= -1
goto q
n:w=1
goto o
}
func Fn33582(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,o,c,p,f,q,r,g,s,t,u,h,v,w,x,i int32
var j,y,k,l,d,e,n,z,A,B,C int32
_,_=t,A
b=Fn35679(m,0,9393026,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=Fn35666(m,b,8591141,0,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=Fn33583(m,c,l0,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!= -1{goto b
}
r= *_i32(a,uint32(l2))
if 0<r{goto b
}
*_i32(a,uint32(l2))=2
h=c
e:Fn35641(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l1==0{goto f
}
w= *_i32(a,uint32(l1)+88)
x=int32(*_i8(a,uint32(int32(uint32(w)>>28))+uint32(_consts[206])))
i=x
g:if i==7{goto h
}
i:return b
b:g=Fn35666(m,b,8588758,c,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35653(m,g,f,l1,l2)
a=m.M
u=m.ExcPending
if u==0{h=g
goto e
}
a:return 0
f:i= -1
goto g
h:j= -1
if l2==0{d=j
goto c
}
y= *_i32(a,uint32(l2))
if 0<y{d=j
goto c
}
if l1==0{goto j
}
k= *_i32(a,uint32(l1)+88)
if k&-268435456!=1879048192{goto k
}
l=4
d=k<<(uint(l)%32)>>(uint(l)%32)
c:e=d
d:n=Fn35666(m,b,8588758,0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn35653(m,n,e,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn35641(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j: *_i32(a,uint32(l2))=1
e= -1
goto d
k: *_i32(a,uint32(l2))=17
e= -1
goto d
}
func Fn33780(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,k,h,a,e,i,f int32
var j,g,d float64
c= *(*int32)(unsafe.Add(b,uint32(l0)+80))
if c<=0{goto b
}
k= *(*int32)(unsafe.Add(b,uint32(l0)+84))
h= *(*int32)(unsafe.Add(b,uint32(l0)+76))
a=c
e=k+c<<3-8
c:j= *(*float64)(unsafe.Add(b,uint32(e)))
if h==2{goto d
}
g=base.F64_sub(j,base.F64_convert_i32_s(l2))
e:if h!=0{goto f
}
d=base.F64_sub(g,base.F64_convert_i32_s(l3))
g:if base.F64_lt(d,l1)!=0{f=a
goto a
}
if base.B2i32(l4==0)&base.F64_eq(l1,d)!=0{f=a
goto a
}
*(*float64)(unsafe.Add(b,uint32(l5)))=d
i=1
if uint32(i)<uint32(a){a=a-i
e=e-8
goto c
}
f=0
a:return base.B2i32(f!=c)
b:return 0
d:g=j
goto e
f:d=g
goto g
}
func Fn33931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,k,u,v,w,x,y,e,z,A,B,C,D,E,F int32
var G,H,f,g,h,l,n,c,o,I,i,j,p,q,J,K int32
var L,N,O,P,Q,R,d int32
var r,s int64
b=0
t= *_i32(a,uint32(l0))
k=4
u= *_i32(a,uint32(t-k))
v= *_i32(a,uint32(u)+4)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w-k))
y= *_i32(a,uint32(x)+4)
if v!=y{c=b
goto a
}
e= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l1)+16)
if e!=z{c=b
goto a
}
A= *_i32(a,uint32(l0)+360)
B= *_i32(a,uint32(l1)+360)
if A!=B{c=b
goto a
}
C= *_i32(a,uint32(l0)+368)
D= *_i32(a,uint32(l1)+368)
if C!=D{c=b
goto a
}
E=int32(*_u8(a,uint32(l0)+372))
F=int32(*_u8(a,uint32(l1)+372))
if E!=F{c=b
goto a
}
if e<=0{c=1
goto a
}
G= *_i32(a,uint32(l1)+24)
H= *_i32(a,uint32(l0)+24)
f=H
g=G
h=e-1
d:r= *_i64(a,uint32(f))
s= *_i64(a,uint32(g))
l=base.B2i32(r==s)
if r!=s{c=l
goto a
}
n=8
if h!=0{f=f+n
g=g+n
h=h-1
goto d
}
c=l
a:if c==0{d=b
goto b
}
o=int32(*_u8(a,uint32(l0)+472))
I=int32(*_u8(a,uint32(l1)+472))
if o!=I{d=b
goto b
}
if o==0{goto e
}
c:J= *_i32(a,uint32(l0)+380)
K= *_i32(a,uint32(l0)+388)
L= *_i32(a,uint32(l1)+380)
N= *_i32(a,uint32(l1)+388)
return base.B2i32(J-K==L-N)
b:return d
f:O= *_i32(a,uint32(l0)+388)
P= *_i32(a,uint32(l1)+388)
if j-O!=q-P{d=b
goto b
}
Q= *_i32(a,uint32(l0)+380)
R= *_i32(a,uint32(l1)+380)
d=base.B2i32(Q-i==R-p)
goto b
e:i= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(l0)+392)
p= *_i32(a,uint32(l1)+376)
q= *_i32(a,uint32(l1)+392)
if base.B2i32(i==j)==base.B2i32(p!=q){d=b
goto b
}
if j!=i{goto f
}
goto c
goto c
}
func Fn34094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,b,g,c,h,i,d,e,j,k,l,n,o,p,q,r int32
_,_=o,q
f=m.G0
b=f-144
m.G0=b
g=2
*_u16(a,uint32(b)+84)=uint16(g)
*_i32(a,uint32(b)+80)=26254004
c=Fn35514(m,b+16,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(c)+8)
d=int32(*_i16(a,uint32(c)+4))
if d<0{goto b
}
e=d>>5
c:if e==0{goto d
}
e:Fn33970(m,l1,l2,l3,b+80)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn34092(m,l0,b+80,c,l2,l3,l4,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35521(m,b+80)
a=m.M
r=m.ExcPending
if r==0{m.G0=b+144
return
}
a:return
b:e=i
goto c
d: *_i32(a,uint32(b)+12)=25891524
Fn35513(m,c,1,b+12,3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=k
goto e
}
func Fn34249(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,p,q,r,s,g,h,d,t,i,c,j,k,u,e,l int32
var v,n,o,f int32
b=Fn34278(m,32)
a=m.M
p=m.ExcPending
if p!=0{return 0
}
if b!=0{q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q))
s= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(s+l1<<3))
h=g>>31
d=r+(g^h-h)+l2+1
if l4!=0{t= *_i32(a,uint32(l4)+4)
i=t
}else{i=0
}
*_i32(a,uint32(b)+24)=l4
*_i32(a,uint32(b)+20)=l3
c=0
*_i32(a,uint32(b)+16)=c
*_u8(a,uint32(b)+12)=uint8(c)
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b))=25895552
j=l3*37+i+298634171
*_i32(a,uint32(b)+4)=j
if d==c{f=c
}else{if l3<=0{f=c
}else{k=32
u=base.I32_div_s(l3-k,k)
e=d
l=c
for{v=int32(*_u8(a,uint32(e)))
n=v+l*37
o=e+u+1
if uint32(o)<uint32(d+l3){e=o
l=n
continue
}
break
break
}
f=n
}
}
*_i32(a,uint32(b)+4)=f+j*37
}else{}
return b
}
func Fn34309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,b,d,k,l,n,o,p,q,r,e,f,s,t int32
var u,v,g,w,x,y,c int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-16
m.G0=b
d= *_i32(a,uint32(l0)+116)
k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+68)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,d,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{c=0
goto b
}
p= *_i32(a,uint32(l0)+112)
q= *_i32(a,uint32(p)+8)
if q==0{c=1
goto b
}
r= *_i32(a,uint32(l0)+120)
e=0
*_i32(a,uint32(l0)+120)=e
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+116)
s= *_i32(a,uint32(f))
t= *_i32(a,uint32(s)+24)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,f,r,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(l0)+120)
if g!=0{goto e
}
c: *_i32(a,uint32(l0)+120)=u
x=Fn34303(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x^1
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:Fn35801(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn34403(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c,f,g,h,i,j,k,l,n int32
var o,p,q,r,s int64
*_i32(a,uint32(l0))=25897020
d=4
b=l0+d
e=0
*_u8(a,uint32(b))=uint8(e)
c=l1+d
f=int32(*_u8(a,uint32(c)))
switch f{case 0:goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:p= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=p
q= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=q
r= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=r
s= *_i64(a,uint32(c))
*_i64(a,uint32(b))=s
goto a
c:g=2
*_u8(a,uint32(b))=uint8(g)
h= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+24)=h
i=0
*_u8(a,uint32(c))=uint8(i)
j= *_i32(a,uint32(c)+9)
*_i32(a,uint32(b)+9)=j
o= *_i64(a,uint32(c)+1)
*_i64(a,uint32(b)+1)=o
k=int32(*_u16(a,uint32(c)+17))
*_u16(a,uint32(b)+17)=uint16(k)
l= *_i32(a,uint32(c)+13)
*_i32(a,uint32(b)+13)=l
n= *_i32(a,uint32(c)+19)
*_i32(a,uint32(b)+19)=n
goto a
}
func Fn34490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var c int64
_,_,_=l,p,r
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-144
m.G0=b
g= *_i32(a,uint32(l5))
if 0<g{goto b
}
if l4!=0{goto d
}
c= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b))=c
Fn35523(m,b+80,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=2
*_u16(a,uint32(b)+12)=uint16(i)
*_i32(a,uint32(b)+8)=26254004
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+12)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+80,b+8,l5)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn35547(m,b+8,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35521(m,b+80)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+144
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l5))=16
goto b
a:return
}
func Fn34494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n int32
d= *_i32(a,uint32(l1))
if 0<d{goto c
}
b=Fn34278(m,44)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
*_i32(a,uint32(l1))=7
if l0==0{goto b
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return 0
c:if l0==0{goto b
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
d: *_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+20)=l0
i=0
*_u8(a,uint32(b)+12)=uint8(i)
c=25915012
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+16)=25914872
*_i32(a,uint32(b)+36)=l0
*_i32(a,uint32(b)+24)=25915152
j=1
*_u8(a,uint32(b)+40)=uint8(j)
*_i32(a,uint32(b)+32)=c
return b
}
func Fn34521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,t,u,v,w,x,c,y,h,z,i,j,f,k,l int32
var A,g,n,o,B,p,C,q,D,d,E,r,s,F,G int32
e= *_i32(a,uint32(l0)+4)
if l1&-1024!=55296{b= *_i32(a,uint32(e)+32)
t= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{u= *_i32(a,uint32(b))
v=int32(*_u16(a,uint32(u+int32(uint32(l1)>>5)&134217726)))
d=v+l1&63
}else{if uint32(l1)<=1114111{w= *_i32(a,uint32(b)+16)
if w<=l1{x= *_i32(a,uint32(b)+12)
d=x-2
}else{c= *_i32(a,uint32(b))
y=int32(*_u8(a,uint32(b)+22))
if y!=0{h=128
}else{h=2040
}
z=int32(*_u16(a,uint32(c+l1>>14<<1+h)))
i=int32(*_i16(a,uint32(c+int32(uint32(l1)>>8)&62+z<<1)))
j=i&65535
f=int32(uint32(l1)>>4)
k=f&31
if 0<=i{l=1
A=int32(*_u16(a,uint32(c+k<<(uint(l)%32)+j<<(uint(l)%32))))
q=A
}else{g=1
n=2
o=c+j&32767<<(uint(g)%32)+f&24<<(uint(g)%32)+int32(uint32(k)>>(uint(n)%32))&6
B=int32(*_u16(a,uint32(o)))
p=f&7<<(uint(g)%32)
C=int32(*_u16(a,uint32(o+p)+2))
q=B<<(uint(p+n)%32)&196608|C
}
d=q+l1&15
}
}else{D= *_i32(a,uint32(b)+12)
d=D-1
}
}
E=int32(*_u16(a,uint32(t+d<<1)))
r=E
}else{r=1
}
s=r&65535
F=int32(*_u16(a,uint32(e)+10))
G=int32(*_u16(a,uint32(e)+30))
return base.B2i32(uint32(s)<uint32(F))|base.B2i32(uint32(G)<=uint32(s))
}
func Fn34553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,b,n,o,p int32
c= *_i32(a,uint32(l1)+32)
*_u16(a,uint32(l0)+4)=uint16(c)
d= *_i32(a,uint32(l1)+36)
*_u16(a,uint32(l0)+6)=uint16(d)
e= *_i32(a,uint32(l1)+72)
*_u16(a,uint32(l0)+8)=uint16(e)
f= *_i32(a,uint32(l1)+40)
*_u16(a,uint32(l0)+10)=uint16(f)
g= *_i32(a,uint32(l1)+56)
*_u16(a,uint32(l0)+12)=uint16(g)
h= *_i32(a,uint32(l1)+44)
*_u16(a,uint32(l0)+14)=uint16(h)
i= *_i32(a,uint32(l1)+60)
*_u16(a,uint32(l0)+16)=uint16(i)
j= *_i32(a,uint32(l1)+64)
*_u16(a,uint32(l0)+18)=uint16(j)
k= *_i32(a,uint32(l1)+68)
*_u16(a,uint32(l0)+20)=uint16(k)
l= *_i32(a,uint32(l1)+48)
*_u16(a,uint32(l0)+22)=uint16(l)
*_i32(a,uint32(l0)+32)=l2
*_i32(a,uint32(l0)+36)=l3
*_i32(a,uint32(l0)+40)=l4
b=int32(*_u16(a,uint32(l1)+80))
*_u16(a,uint32(l0)+26)=uint16(b)
n= *_i32(a,uint32(l1)+84)
*_u16(a,uint32(l0)+28)=uint16(n)
o= *_i32(a,uint32(l1)+52)
*_u16(a,uint32(l0)+30)=uint16(o)
p=int32(uint32(b)>>3)-65
*_u16(a,uint32(l0)+24)=uint16(p)
return
}
func Fn34598(m*base.Module)int32{a:=m.M
var c,h,i,e,b,j,k,l,n,d,f,o,p,g int32
c= *(*int32)(unsafe.Add(a,_consts[207]))
if c==0{goto b
}
h=int32(*_u8(a,uint32(c)))
if h==0{goto b
}
Fn34280(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:e=0
*(*int32)(unsafe.Add(a,_consts[208]))=e
*(*int32)(unsafe.Add(a,_consts[207]))=e
b= *(*int32)(unsafe.Add(a,_consts[209]))
if b!=0{goto e
}
f:d=0
*(*int32)(unsafe.Add(a,_consts[210]))=d
*(*int32)(unsafe.Add(a,_consts[209]))=d
f= *(*int32)(unsafe.Add(a,_consts[211]))
if f==d{goto c
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[212])))
if o&1==0{goto c
}
Fn34280(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
*(*uint8)(unsafe.Add(a,_consts[212]))=uint8(g)
*(*int32)(unsafe.Add(a,_consts[211]))=g
c:return 1
a:return 0
e:j=int32(*_u8(a,uint32(b)+8))
if j!=0{goto g
}
d:Fn33742(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
g:k= *_i32(a,uint32(b))
Fn34280(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
goto d
}
func Fn34605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f int64
var j,b,k,g,l,n,c,o,p,d,h,q,r,s,e,i int32
f=Fn35792(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=base.I32_wrap_i64(f)
k= *_i32(a,uint32(l0)+8)
if b!=k{goto c
}
b:d= *_i32(a,uint32(l0))
if d<=0{e=d
goto d
}
h=d
e:q= *_i32(a,uint32(l0+h<<2+16))
Fn35793(m,l1,base.I64_extend_i32_s(q+b))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
e=s
d:i=e-1
*_i32(a,uint32(l0)+12)=i
*_i32(a,uint32(l0)+16)=i
return e
a:return 0
c: *_i32(a,uint32(l0)+8)=b
g=20
l= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l)+8)
c=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l2,l1,l3-b,g,l0+g,l0+100,0,l0+4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=c
if 0<c{h=c
goto e
}
Fn35793(m,l1,base.I64_extend32_s(f))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn34618(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,l,n,d,o,p,q,r int32
var s,t,u,v,w,x int32
_,_,_,_=p,r,t,v
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
*_i32(a,uint32(l0))=25983800
b= *_i32(a,uint32(l0)+612)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+620)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+628)
if d!=0{goto h
}
b:p=Fn35414(m,l0+460)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn35414(m,l0+308)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35414(m,l0+156)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0))=25983124
v=Fn35414(m,l0+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=m.G0
m.G0=x+32
return l0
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
f:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:Fn35245(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn34866(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,e,i,j,k,l,n,o,b,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_=w
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(d)+8)
if 0<=e{b=c
goto b
}
i= *_i32(a,uint32(c)+8)
if i<=e{goto d
}
e:k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+20)
m.T0[l].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+24)
b=o
b:p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+20)
m.T0[q].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(s)+8)
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u)+76)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l1,t)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u16(a,uint32(l0)+16))
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(z)+60)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l1,y)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+8)=B
D=m.G0
m.G0=D+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(l0)+12)
if e<=j{b=c
goto b
}
goto e
a:return
}
func Fn34867(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
_=y
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+20)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+48)
l=m.T0[k].(func(*base.Module,int32)int32)(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if i<=l{goto c
}
v= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w)+60)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l1,v-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_i8(a,uint32(l0)+12))
B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(C)+72)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,A,B,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+8)=E
d:G=m.G0
m.G0=G+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:o=int32(*_i8(a,uint32(l0)+12))
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r)+72)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,o,p,q-1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+8)=t
goto d
}
func Fn34882(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[213])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[213])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[214])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[213])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[213])))
return h&31
}
func Fn34885(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[213])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[213])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[214])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[213])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[213])))
return int32(uint32(h)>>5)&7
}
func Fn34886(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[213])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[213])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[214])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[213])))
b=l0&31+g<<2
}
}
}
h=int32(*_u8(a,uint32(b<<1)+uint32(_consts[215])))
return h&3
}
func Fn34893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,b,j,f,g,k,d,l,n,o,p,h,q,r,s int32
var t,u,e int32
_,_=n,q
c=0
i=m.G0
b=i-112
m.G0=b
j= *_i32(a,uint32(l3))
if c<j{e=c
goto b
}
f=0
g=Fn34401(m,b,l0,f,f,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=Fn34211(m,g,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34397(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l3))
if 0<p{e=c
goto b
}
if d==0{goto d
}
if l1!=0{goto e
}
c:e=d
b:m.G0=b+112
return e
a:return 0
d: *_i32(a,uint32(l3))=7
e=c
goto b
e:h=112
base.MemoryFill(m,b,int32(0),h)
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b))=878368812
q=Fn35804(m,b,l1,base.I64_extend_i32_s(l2),l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s)+32)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,d,b,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn34915(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[216])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[216])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=4756
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[217])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[216])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[216])))
return h&31
}
func Fn34962(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,j,k,c,l,n,o,p,d,e,f,g,q,r,s int32
var h int32
b=l1
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
c=k-16
m.G0=c
if uint32(b)<=16383{goto b
}
d=int32(uint32(b)>>16)
if 1073676288<=uint32(b){goto c
}
e=b
f=d|16384
g=2
d: *_u16(a,uint32(c)+12)=uint16(e)
q=f|l2<<15
*_u16(a,uint32(c)+10)=uint16(q)
r=Fn34958(m,l0,c+10,g)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
h=r
f:m.G0=c+16
return h
a:base.Wasm_trap_unreachable()
for{}
b:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+60)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,l2<<15|b)
a=m.M
p=m.ExcPending
if p==0{h=o
goto f
}
e:return 0
c: *_u16(a,uint32(c)+14)=uint16(b)
e=d
f=32767
g=3
goto d
}
func Fn35147(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,b,g,d int32
var h,i,j,k,l,n int64
c=0
e= *_i32(a,uint32(l3))
if e<=c{goto a
}
d=c
b:return d
a:f= *_i32(a,uint32(l2))
if f!=0{b= *_i32(a,uint32(l0)+8)
h= *_i64(a,uint32(b))
i= *_i64(a,uint32(b)+8)
j= *_i64(a,uint32(b)+16)
k= *_i64(a,uint32(b)+24)
l= *_i64(a,uint32(b)+32)
n= *_i64(a,uint32(b)+40)
g=1
*_u8(a,uint32(l1)+34)=uint8(g)
*_i64(a,uint32(l1)+300)=n
*_i64(a,uint32(l1)+292)=l
*_i64(a,uint32(l1)+284)=k
*_i64(a,uint32(l1)+276)=j
*_i64(a,uint32(l1)+268)=i
*_i64(a,uint32(l1)+260)=h
*_i32(a,uint32(l1)+8)=l1+260
d=l1
goto b
}
*_i32(a,uint32(l2))=308
return 0
}
func Fn35185(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
c= *(*int32)(unsafe.Add(a,_consts[218]))
if uint32(l0-c)<128{return 0
}
d= *(*int32)(unsafe.Add(a,_consts[219]))
if uint32(l0-d)<128{return 1
}
e= *(*int32)(unsafe.Add(a,_consts[220]))
if uint32(l0-e)<128{return 2
}
f= *(*int32)(unsafe.Add(a,_consts[221]))
if uint32(l0-f)<128{return 3
}
g= *(*int32)(unsafe.Add(a,_consts[222]))
if uint32(l0-g)<128{return 4
}
h= *(*int32)(unsafe.Add(a,_consts[223]))
if uint32(l0-h)<128{return 5
}
i= *(*int32)(unsafe.Add(a,_consts[224]))
if uint32(l0-i)<128{return 6
}
j= *(*int32)(unsafe.Add(a,_consts[225]))
if uint32(l0-j)<128{b=7
}else{b= -1
}
return b
}
func Fn35202(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,l,n,o,g,p,h,i,c,j,q,r,s int32
var k,t,u int32
d= *_i32(a,uint32(l0)+160)
e= *_i32(a,uint32(l0)+164)
if 0<e{goto c
}
d:Fn34280(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *_i32(a,uint32(l0)+168)
i= *_i32(a,uint32(l0)+172)
if 0<i{goto e
}
f:Fn34280(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn34280(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
c:b=d+12
f=e
g:l=int32(*_u8(a,uint32(b)))
if l&1!=0{goto h
}
i:g=f-1
if g!=0{b=b+16
f=g
goto g
}
goto d
h:n= *_i32(a,uint32(b-8))
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o==0{goto i
}
a:return
e:c=h+12
j=i
j:q=int32(*_u8(a,uint32(c)))
if q&1!=0{goto k
}
b:k=j-1
if k!=0{c=c+16
j=k
goto j
}
goto f
k:r= *_i32(a,uint32(c-8))
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn35219(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,j,c,k,l,d,n,o,e,p int32
f= *_i32(a,uint32(l0))
if 0<f{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[227]))
if g==2{goto c
}
h=Fn35370(m,28251372)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
b=Fn35240(m,20633,20634,0,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[226]))=b
c= *_i32(a,uint32(l0))
if c<=0{goto d
}
d=c
e: *(*int32)(unsafe.Add(a,_consts[228]))=d
Fn35371(m,28251372)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[226]))
return o
b:p= *(*int32)(unsafe.Add(a,_consts[226]))
return p
c:e= *(*int32)(unsafe.Add(a,_consts[228]))
if e<=0{goto b
}
*_i32(a,uint32(l0))=e
goto b
a:return 0
d: *_i32(a,uint32(b)+20)=22842
Fn34999(m,23,22841)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
d=l
goto e
}
func Fn35288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,g,h,b,i,j,d,e,f int32
c=l2
if l1==0{goto b
}
if l0==0{goto b
}
g= *_i32(a,uint32(l3))
if g<=0{goto d
}
b:if c==0{goto c
}
Fn34280(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
c:return
d:b=Fn34278(m,16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto e
}
*_u8(a,uint32(b)+12)=uint8(c)
*_i32(a,uint32(b))=l1
d=0
*_i32(a,uint32(b)+4)=d
e= *_i32(a,uint32(l0)+12)
if e==d{goto f
}
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(f)+4)=b
*_i32(a,uint32(l0)+8)=b
g: *_i32(a,uint32(l0)+12)=e+1
goto c
a:return
e:if c!=0{goto h
}
i: *_i32(a,uint32(l3))=7
return
h:Fn34280(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto i
f: *_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(b)+8)=0
goto g
}
func Fn35360(m*base.Module,l0 int32){a:=m.M
var aD,aE,aF,aG,aH,aI,t,l,N,O,aJ,aK,aL,P,Q,R int32
var S,u,T,v,w,aM,e,U,aN,aO,aP,x,n,V,W,aQ int32
var aR,aS,X,Y,Z,aa,y,ab,z,A,aT,f,ac,aU,B,aV int32
var aW,b,C,ad,aX,ae,af,ag,D,ah,o,ai,c,p,E,F int32
var aj,aY,ak,q,G,g,al,am,h,H,r,an,i,ao,ap,aq int32
var ar,as,j,at,aZ,a0,d,au,a1,I,s,av,aw,a2,a3,a4 int32
var ax,ay,az,aA,J,aB,K,L,a5,k,aC int32
_,_,_,_,_,_,_,_,_,_=aD,aF,aI,aM,aP,aT,aU,a0,a1,a5
aD=Fn37806(m,28251444)
a=m.M
aE= *(*int32)(unsafe.Add(a,_consts[229]))
if aE==1{goto d
}
p:aH= *(*int32)(unsafe.Add(a,_consts[229]))
if aH==0{goto q
}
a1=28251444
I=0
s= *(*int32)(unsafe.Add(a,_consts[230]))
av=s&128
aw=s&15
if aw==I{K=I
L=I
goto a
}
a2=28255056
a3= *(*int32)(unsafe.Add(a,_consts[231]))
if a3!=a2{goto r
}
s:a4= *(*int32)(unsafe.Add(a,_consts[232]))
ax= *(*int32)(unsafe.Add(a,_consts[233]))
if a4!=ax&1073741823{goto e
}
if s&3!=1{goto f
}
ay= *(*int32)(unsafe.Add(a,_consts[234]))
if ay==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[234]))=ay-1
t:return
d:aF=Fn37805(m,28251468,28251444)
a=m.M
aG= *(*int32)(unsafe.Add(a,_consts[229]))
if aG==1{goto d
}
goto p
q: *(*int32)(unsafe.Add(a,_consts[229]))=1
aI=28251444
t=0
l= *(*int32)(unsafe.Add(a,_consts[230]))
N=l&128
O=l&15
if O==t{v=t
w=t
goto b
}
aJ=28255056
aK= *(*int32)(unsafe.Add(a,_consts[231]))
if aK!=aJ{goto u
}
v:aL= *(*int32)(unsafe.Add(a,_consts[232]))
P= *(*int32)(unsafe.Add(a,_consts[233]))
if aL!=P&1073741823{goto g
}
if l&3!=1{goto h
}
Q= *(*int32)(unsafe.Add(a,_consts[234]))
if Q==0{goto h
}
*(*int32)(unsafe.Add(a,_consts[234]))=Q-1
w:Fn35366(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto x
}
aO=28251444
aP=Fn37806(m,aO)
a=m.M
*(*int32)(unsafe.Add(a,_consts[229]))= -1
x=0
n= *(*int32)(unsafe.Add(a,_consts[230]))
V=n&128
W=n&15
if W==x{z=x
A=x
goto c
}
aQ=28255056
aR= *(*int32)(unsafe.Add(a,_consts[231]))
if aR!=aQ{goto y
}
z:aS= *(*int32)(unsafe.Add(a,_consts[232]))
X= *(*int32)(unsafe.Add(a,_consts[233]))
if aS!=X&1073741823{goto i
}
if n&3!=1{goto j
}
Y= *(*int32)(unsafe.Add(a,_consts[234]))
if Y==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[234]))=Y-1
A:aU=28251468
B=0
aV= *(*int32)(unsafe.Add(a,_consts[235]))
if aV==B{goto B
}
aZ= *(*int32)(unsafe.Add(a,_consts[236]))
if aZ==0{goto k
}
a0=28251476
C:d= *(*int32)(unsafe.Add(a,_consts[237]))
if d==d{goto D
}
au=d
E: *(*int32)(unsafe.Add(a,_consts[237]))=au
if d!=d{goto C
}
k:return
g:goto w
b:aM=28251448
F:e= *(*int32)(unsafe.Add(a,_consts[233]))
if e==e{goto G
}
U=e
H: *(*int32)(unsafe.Add(a,_consts[233]))=U
if e!=e{goto F
}
if O==0{goto l
}
if N==0{goto l
}
*_i32(a,uint32(w)+80)=0
l:goto g
u:Fn37797(m)
a=m.M
goto v
h:if N!=0{goto I
}
J:R=P<<1&(l<<29)>>31&2147483647
S= *(*int32)(unsafe.Add(a,_consts[238]))
u= *(*int32)(unsafe.Add(a,_consts[239]))
*_i32(a,uint32(S))=u
T=28255056
if u==28255128{v=R
w=T
goto b
}
*_i32(a,uint32(u-4))=S
v=R
w=T
goto b
I: *(*int32)(unsafe.Add(a,_consts[240]))=28251460
goto J
G:U=v
goto H
x:return
i:goto A
c:aT=28251448
K:f= *(*int32)(unsafe.Add(a,_consts[233]))
if f==f{goto L
}
ac=f
M: *(*int32)(unsafe.Add(a,_consts[233]))=ac
if f!=f{goto K
}
if W==0{goto m
}
if V==0{goto m
}
*_i32(a,uint32(A)+80)=0
m:goto i
y:Fn37797(m)
a=m.M
goto z
j:if V!=0{goto N
}
O:Z=X<<1&(n<<29)>>31&2147483647
aa= *(*int32)(unsafe.Add(a,_consts[238]))
y= *(*int32)(unsafe.Add(a,_consts[239]))
*_i32(a,uint32(aa))=y
ab=28255056
if y==28255128{z=Z
A=ab
goto c
}
*_i32(a,uint32(y-4))=aa
z=Z
A=ab
goto c
N: *(*int32)(unsafe.Add(a,_consts[240]))=28251460
goto O
L:ac=z
goto M
B:aW=m.G0
b=aW-16
m.G0=b
C= *(*int32)(unsafe.Add(a,_consts[241]))
if C!=0{goto P
}
ad=1
Q: *(*int32)(unsafe.Add(a,_consts[241]))=ad
*_i32(a,uint32(b)+12)=0
aX=28251500
if C!=0{goto R
}
S:o= *(*int32)(unsafe.Add(a,_consts[242]))
ai=0
if o==ai{h=o
H=base.B2i32(o!=ai)
r=B
goto n
}
c=o
p=B
E= -1
T:F= *_i32(a,uint32(c)+8)
if F!=0{goto U
}
aj=1
V: *_i32(a,uint32(c)+8)=aj
if F!=0{goto W
}
if p!=0{goto X
}
ak=c
Y:q=ak
G=E-1
Z:g= *_i32(a,uint32(c))
al=0
am=base.B2i32(g!=al)
if G==al{h=g
H=am
r=q
goto n
}
if g!=0{c=g
p=q
E=G
goto T
}
h=g
H=am
r=q
n:if H!=0{goto aa
}
*(*int32)(unsafe.Add(a,_consts[243]))=0
ab: *(*int32)(unsafe.Add(a,_consts[242]))=h
ac:i= *(*int32)(unsafe.Add(a,_consts[241]))
if i!=i{goto ad
}
ao=0
ae: *(*int32)(unsafe.Add(a,_consts[241]))=ao
if i!=i{goto ac
}
ap= *_i32(a,uint32(b)+12)
if ap!=0{goto af
}
ag:if r==0{goto ah
}
as=r+12
ai:j= *_i32(a,uint32(as))
if j!=j{goto aj
}
at=0
ak: *_i32(a,uint32(as))=at
if j!=j{goto ai
}
ah:m.G0=b+16
goto k
P:ad=C
goto Q
R:ae= *(*int32)(unsafe.Add(a,_consts[241]))
if ae==1{goto al
}
af=ae
am: *(*int32)(unsafe.Add(a,_consts[241]))=af
an:ag=2
Fn37801(m,aX,ag)
a=m.M
D= *(*int32)(unsafe.Add(a,_consts[241]))
if D!=0{goto ao
}
ah=ag
ap: *(*int32)(unsafe.Add(a,_consts[241]))=ah
if D!=0{goto an
}
goto S
al:af=2
goto am
ao:ah=D
goto ap
U:aj=F
goto V
W: *_i32(a,uint32(c)+16)=b+12
aY= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aY+1
q=p
G=E
goto Z
X:ak=p
goto Y
aa:an= *_i32(a,uint32(h)+4)
if an!=0{goto aq
}
ar: *_i32(a,uint32(h)+4)=0
goto ab
aq: *_i32(a,uint32(an))=0
goto ar
ad:ao=i
goto ae
af:aq=ap
as:Fn37801(m,b+12,aq)
a=m.M
ar= *_i32(a,uint32(b)+12)
if ar!=0{aq=ar
goto as
}
goto ag
aj:at=j
goto ak
D:au=d+1
goto E
e:goto t
a:a5=28251448
at:k= *(*int32)(unsafe.Add(a,_consts[233]))
if k==k{goto au
}
aC=k
av: *(*int32)(unsafe.Add(a,_consts[233]))=aC
if k!=k{goto at
}
if aw==0{goto o
}
if av==0{goto o
}
*_i32(a,uint32(L)+80)=0
o:goto e
r:Fn37797(m)
a=m.M
goto s
f:if av!=0{goto aw
}
ax:az=ax<<1&(s<<29)>>31&2147483647
aA= *(*int32)(unsafe.Add(a,_consts[238]))
J= *(*int32)(unsafe.Add(a,_consts[239]))
*_i32(a,uint32(aA))=J
aB=28255056
if J==28255128{K=az
L=aB
goto a
}
*_i32(a,uint32(J-4))=aA
K=az
L=aB
goto a
aw: *(*int32)(unsafe.Add(a,_consts[240]))=28251460
goto ax
au:aC=K
goto av
}
func Fn35362(m*base.Module,l0 int32){a:=m.M
var o,p,b,c,g,h,d,i,j,e,q,f,k,r,s,l int32
var t,u,v,n int32
_=u
o= *_i32(a,uint32(l0))
if o==0{goto b
}
p= *_i32(a,uint32(l0)+12)
if p==0{goto b
}
b=l0+12
d:c= *_i32(a,uint32(b))
if c==c{goto e
}
g=c
f: *_i32(a,uint32(b))=g
if c!=c{goto d
}
h=l0+8
g:d= *_i32(a,uint32(h))
if d==d{goto h
}
i=d
i: *_i32(a,uint32(h))=i
if d!=d{goto g
}
j= *_i32(a,uint32(b))
if j&2147483647==0{goto b
}
e=j
j:q=m.G0
f=q-16
m.G0=f
k= -100
k:r= *_i32(a,uint32(b))
if r!=e{goto a
}
*_i32(a,uint32(f)+12)=0
s= *_i32(a,uint32(b))
if s!=e{goto a
}
*_i32(a,uint32(f)+12)=0
l=k+2
if l!=0{k=l
goto k
}
t= *_i32(a,uint32(b))
if e==t{goto c
}
a:m.G0=f+16
n= *_i32(a,uint32(b))
if n&2147483647!=0{e=n
goto j
}
b:return
e:g=c| -2147483648
goto f
h:i=d+1
goto i
c:u=Fn38010(m,b,e,0)
a=m.M
v= *_i32(a,uint32(b))
if v==e{goto c
}
goto a
goto a
}
func Fn35544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,L,c,r,N,l,d,s,t,n,u,v,w,b,O,x int32
var o,e,P,y,z,A,B,C,f,g,D,h,Q,E,i,R int32
var F,p,G,H,j,S,I,T,J,K,q int32
k=0
L=m.G0
c=L-16
m.G0=c
if l4<k{q=k
goto b
}
if l4!=0{goto d
}
r=1
e:if r==0{q=k
goto b
}
N= *_i32(a,uint32(l0)+8)
l=int32(*_i16(a,uint32(l0)+4))
if l<0{goto f
}
d=l>>5
g:if l1<d{goto h
}
s=d
i:t=0
if t<=l1{goto j
}
n=t
k:u=d-n
if l2<u{goto l
}
v=u
m:w=0
if w<=l2{goto n
}
b=w
o:if b<=l4{goto p
}
q:H=0
*_i32(a,uint32(c)+12)=H
j=c+12
if j==H{goto a
}
if b<0{goto a
}
S= *_i32(a,uint32(j))
if 0<S{goto a
}
if b<l4{goto r
}
if l4==b{goto s
}
J=15
t:K=J
u: *_i32(a,uint32(j))=K
a:q=b
b:m.G0=c+16
return q
d:r=l3
goto e
f:d=N
goto g
h:s=l1
goto i
j:n=s
goto k
l:v=l2
goto m
n:b=v
goto o
p:O= *_i32(a,uint32(l0)+16)
if l&2!=0{goto v
}
x=O
w:o=n<<1+x
if b<=0{goto c
}
if b&1!=0{goto x
}
A=o
B=l3
C=b
y:if b==1{goto c
}
f=A
g=B
D=C+2
z:h=int32(*_u16(a,uint32(f)))
if uint32(h)<=127{goto A
}
B:E=0
C: *_u8(a,uint32(g))=uint8(E)
i=int32(*_u16(a,uint32(f+2)))
if uint32(i)<=127{goto D
}
E:F=0
F: *_u8(a,uint32(g+1))=uint8(F)
p=2
G=D-p
if p<G{f=f+4
g=g+p
D=G
goto z
}
c:goto q
v:x=l0+6
goto w
x:e=int32(*_u16(a,uint32(o)))
if uint32(e)<=127{goto G
}
H:y=0
I: *_u8(a,uint32(l3))=uint8(y)
z=1
A=o+2
B=l3+z
C=b-z
goto y
G:P= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[244]))
if int32(uint32(P)>>(uint(e)%32))&1!=0{y=e
goto I
}
goto H
A:Q= *_i32(a,uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[244]))
if int32(uint32(Q)>>(uint(h)%32))&1!=0{E=h
goto C
}
goto B
D:R= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[244]))
if int32(uint32(R)>>(uint(i)%32))&1!=0{F=i
goto F
}
goto E
r:I=0
*_u8(a,uint32(l3+b))=uint8(I)
T= *_i32(a,uint32(j))
if T== -124{K=I
goto u
}
goto a
s:J= -124
goto t
}
func Fn35595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l1)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[213])))
b=l1&31+e<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[213])))
b=l1&31+f<<2
}else{if 1114111<uint32(l1){b=3796
}else{g=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[214])))
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[213])))
b=l1&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[213])))
return int32(uint32(i)>>11)&d
}
func Fn35598(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l1)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[213])))
b=l1&31+e<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[213])))
b=l1&31+f<<2
}else{if 1114111<uint32(l1){b=3796
}else{g=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[214])))
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[213])))
b=l1&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[213])))
return int32(uint32(i)>>10)&d
}
func Fn35754(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,O,P,Q,h,R,S,i,T,U,v,V,b,e,j,W int32
var w,q,r,x,X,y,z,A,B,C,D,E,c,d,F,Y int32
var G,Z,H,aa,I,ab,k,ac,ad,ae,af,J,ag,l,ah,K int32
var f,ai,g,n,aj,s,t,L,o,N,ak,p int32
u=0
O=m.G0
P=m.G4
if O-P<65536{goto f
}
Q=m.G0
h=Q-16
m.G0=h
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+20)
i=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,l0,h+12,l1)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if i==0{p=u
goto a
}
U= *_i32(a,uint32(l1))
if 0<U{p=u
goto a
}
v= *_i32(a,uint32(h)+12)
if v<0{goto g
}
b=v
h:e=l0+4
j=Fn35525(m,e,b+1)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if j==0{goto i
}
if b<=0{goto c
}
w=b&7
if w==0{goto j
}
q=i
r=j
x=w
k:X=int32(*_u8(a,uint32(q)))
*_u16(a,uint32(r))=uint16(X)
y=r+2
z=1
A=q+z
B=x-z
if B!=0{q=A
r=y
x=B
goto k
}
C=A
D=y
E=b& -8
l:if uint32(b)<8{goto c
}
c=C
d=D
F=E+8
m:Y=int32(*_u8(a,uint32(c)))
*_u16(a,uint32(d))=uint16(Y)
G=2
Z=int32(*_u8(a,uint32(c+1)))
*_u16(a,uint32(d+G))=uint16(Z)
H=4
aa=int32(*_u8(a,uint32(c+G)))
*_u16(a,uint32(d+H))=uint16(aa)
I=6
ab=int32(*_u8(a,uint32(c+3)))
*_u16(a,uint32(d+I))=uint16(ab)
k=8
ac=int32(*_u8(a,uint32(c+H)))
*_u16(a,uint32(d+k))=uint16(ac)
ad=int32(*_u8(a,uint32(c+5)))
*_u16(a,uint32(d+10))=uint16(ad)
ae=int32(*_u8(a,uint32(c+I)))
*_u16(a,uint32(d+12))=uint16(ae)
af=int32(*_u8(a,uint32(c+7)))
*_u16(a,uint32(d+14))=uint16(af)
J=F-k
if k<J{c=c+k
d=d+16
F=J
goto m
}
c:ag=0
*_u16(a,uint32(j+b<<1))=uint16(ag)
if b< -1{goto d
}
l=int32(*_u16(a,uint32(e)+4))
if l&16==0{goto d
}
ah= *_i32(a,uint32(e)+12)
K=l&2
if K!=0{goto n
}
f=ah
o:if b== -1{goto p
}
if b<f{goto q
}
L=f
r:o=L
s:if o<=1023{goto t
}
*_i32(a,uint32(e)+8)=o
N=l| -32
u:ak=N&65519
*_u16(a,uint32(e)+4)=uint16(ak)
d:p=e
a:m.G0=h+16
return p
f:base.Wasm_trap_unreachable()
for{}
b:return 0
g:V=Fn37997(m,i)
a=m.M
b=V
goto h
i: *_i32(a,uint32(l1))=7
p=0
goto a
j:C=i
D=j
E=b
goto l
n:f=29
goto o
p:ai= *_i32(a,uint32(e)+16)
if K!=0{goto v
}
g=ai
w:if f<=0{t=g
goto e
}
n=g
x:aj=int32(*_u16(a,uint32(n)))
if aj==0{t=n
goto e
}
s=n+2
if uint32(s)<uint32(g+f<<1){n=s
goto x
}
t=s
e:o=(t-g)>>1
goto s
v:g=l0+10
goto w
q:L=b
goto r
t:N=l&31|o<<5
goto u
}
func Fn36000(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,h,c,i,d,j,k int32
e=int32(*(*uint16)(unsafe.Add(a,_consts[245])))
if e!=1{goto b
}
c:if l0==0{goto d
}
b= *_i32(a,uint32(l0))
h=int32(*_u16(a,uint32(b)+48))
if h!=2{goto e
}
*_i32(a,uint32(b)+148)=l1
c= *_i32(a,uint32(l0))
i=int32(*_u16(a,uint32(c)+48))
if i!=2{goto f
}
d=c+48
g: *_i32(a,uint32(d)+104)=l2
h:return
f:Fn37790(m,9560263,9122989,484,8713527)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9560263,9122989,484,8713527)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn35994(m,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=int32(*(*uint16)(unsafe.Add(a,_consts[245])))
if g!=1{goto h
}
goto c
a:return
d: *(*int32)(unsafe.Add(a,_consts[246]))=l1
d=27933216
goto g
}
func Fn36026(m*base.Module,l0 int32){b:=m.M
var c,h,a,e,i,f,j,k,l,n,o,p,q,d,g,r int32
_=l
c=0
h=m.G0
a=h-288
m.G0=a
e=Fn17919(m,a+28,a+24,c,c,c)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{goto c
}
d:m.G0=a+288
return
a:return
c:f=e
e:Fn17924(m,f,a+32,256)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if k==0{goto f
}
g:n= *(*int32)(unsafe.Add(b,_consts[247]))
if n!=0{goto h
}
b:d=0
g=Fn17919(m,a+28,a+24,d,d,d)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{f=g
goto e
}
goto d
f:l=Fn37985(m,l0,a+32)
b=m.M
goto g
h:o= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=o
p= *(*int32)(unsafe.Add(b,uint32(a)+24))
*(*int32)(unsafe.Add(b,uint32(a)+8))=p
*(*int32)(unsafe.Add(b,uint32(a)))=a+32
Fn36001(m,-1,9770216,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn36034(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,n,a,f,o,p,g,q,r,d,s,h,c,i,j,k int32
var t,u,l int32
_=t
e=0
n=m.G0
a=n-272
m.G0=a
base.MemoryFill(m,a+16,e,int32(256))
f=Fn17920(m)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if f!=0{goto c
}
l=e
d:m.G0=a+272
return l
a:return 0
c:Fn17924(m,f,a+16,256)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==167772294{goto e
}
c=e
f:if c!=0{goto g
}
i=9844351
h: *(*int32)(unsafe.Add(b,uint32(a)+12))=i
if c!=0{goto i
}
j=9844351
j: *(*int32)(unsafe.Add(b,uint32(a)+8))=j
if c!=0{goto k
}
k=9844351
l: *(*int32)(unsafe.Add(b,uint32(a)+4))=k
*(*int32)(unsafe.Add(b,uint32(a)))=a+16
t=Fn37958(m,l2,l3,8605786,a)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
l=l2
goto d
e:g=0
if l0==g{d=g
goto b
}
q= *(*int32)(unsafe.Add(b,uint32(l0)))
if q!=0{d=g
goto b
}
r= *(*int32)(unsafe.Add(b,uint32(l0)+1992))
d=r
b:if uint32(d)<=103{goto m
}
h=8646597
n:c=h
goto f
m:s= *(*int32)(unsafe.Add(b,uint32(d<<2)+uint32(_consts[248])))
h=s
goto n
g:i=9560404
goto h
i:j=c
goto j
k:k=9560758
goto l
}
func Fn36039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,o,p,h,d,n,i,q,e,j,b,k,r,f,l,c int32
g=0
if l0==g{h=g
}else{o= *_i32(a,uint32(l0))
if o!=0{h=g
}else{p= *_i32(a,uint32(l0)+952)
h=p
}
}
d= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l1)+4)
if base.B2i32(l2==0)!=h{i=0
if l0==i{b=i
}else{q= *_i32(a,uint32(l0))
if q!=0{b=i
}else{e= *_i32(a,uint32(l0)+464)
if uint32(d)<uint32(e){j=d
}else{j=e
}
if j==0{b=e
}else{base.MemoryCopy(m,n,l0+336,j)
b=e
}
}
}
*_i32(a,uint32(l1))=b
return b
}
k=0
if l0==k{c=k
}else{r= *_i32(a,uint32(l0))
if r!=0{c=k
}else{f= *_i32(a,uint32(l0)+596)
if uint32(d)<uint32(f){l=d
}else{l=f
}
if l==0{c=f
}else{base.MemoryCopy(m,n,l0+468,l)
c=f
}
}
}
*_i32(a,uint32(l1))=c
return c
}
func Fn36090(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,g,e,f,h,i,j int32
if l0!=0{goto d
}
e:return
f:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
if l1!=0{goto h
}
i:Fn38023(m,b)
a=m.M
b:if l1!=0{goto j
}
c:Fn38023(m,l0)
a=m.M
return
k:d= *_i32(a,uint32(c)+12)
if d==0{goto g
}
m.T0[d].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
h:c= *(*int32)(unsafe.Add(a,_consts[249]))
if c!=0{goto k
}
goto i
a:return
l:f= *_i32(a,uint32(e)+12)
if f==0{goto f
}
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
j:e= *(*int32)(unsafe.Add(a,_consts[249]))
if e!=0{goto l
}
goto c
goto c
}
func Fn36165(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,F,G,H,j,b,I,J,k,x,l,K,L,N,y,c int32
var O,z,P,e,n,Q,R,S,T,U,V,o,p,A,f,B int32
var q,g,C,r,W,s,t,D,u,v,w,d,X,Y,h,E int32
var Z int32
i=0
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
m.G0=H-32
if l1<=0{h=i
goto c
}
j=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,j)
a=m.M
if b==0{goto d
}
I=int32(*_u8(a,uint32(b-4)))
if I&3==0{goto d
}
if j==0{goto d
}
base.MemoryFill(m,b,int32(0),j)
d:if l1==1{goto g
}
if b==0{h=i
goto c
}
k=l1-1
x=l2+4
l=0
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
m.G0=N-32
if k<=0{e=l
goto e
}
y=1
c=Fn38024(m,y,56)
a=m.M
if k==y{goto i
}
if c==0{e=l
goto e
}
z=Fn36165(m,l0,k-1,l2+8)
a=m.M
if z==0{goto j
}
*_i32(a,uint32(c))=l0
*_i32(a,uint32(c)+16)=z
P= *_i32(a,uint32(x))
*_i32(a,uint32(c)+12)=P
k:e=c
e:n=e
l:Q=m.G0
m.G0=Q+32
if n==0{goto m
}
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+16)=n
Y= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+12)=Y
n:h=b
c:E=h
o:Z=m.G0
m.G0=Z+32
return E
f:base.Wasm_trap_unreachable()
for{}
g:if b==0{h=i
goto c
}
*_i32(a,uint32(b))=l0
J= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+12)=J
goto n
h:base.Wasm_trap_unreachable()
for{}
i:if c==0{e=l
goto e
}
*_i32(a,uint32(c))=l0
O= *_i32(a,uint32(x))
*_i32(a,uint32(c)+12)=O
goto k
j:Fn36136(m,c)
a=m.M
Fn38023(m,c)
a=m.M
n=0
goto l
m:R=m.G0
S=m.G4
if R-S<65536{goto p
}
T=m.G0
m.G0=T-32
if b==0{goto a
}
U= *_i32(a,uint32(b))
switch U{case 0:goto q
case 1:goto r
default:case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7,8:goto w
}
a:X=m.G0
m.G0=X+32
Fn38023(m,b)
a=m.M
E=0
goto o
p:base.Wasm_trap_unreachable()
for{}
b:Fn38023(m,d)
a=m.M
goto a
v:v= *_i32(a,uint32(b)+12)
if v!=0{goto x
}
y:w= *_i32(a,uint32(b)+32)
if w==0{goto a
}
Fn36136(m,w)
a=m.M
d=w
goto b
t:u= *_i32(a,uint32(b)+12)
if u==0{goto a
}
Fn36136(m,u)
a=m.M
d=u
goto b
s:D= *_i32(a,uint32(b)+40)
if D==0{goto a
}
d=D
goto b
u:r= *_i32(a,uint32(b)+12)
if r!=0{goto z
}
A:W= *_i32(a,uint32(b)+16)
if W!=3{goto a
}
s= *_i32(a,uint32(b)+20)
if s!=0{goto B
}
C:t= *_i32(a,uint32(b)+24)
if t==0{goto a
}
Fn36136(m,t)
a=m.M
d=t
goto b
r:g= *_i32(a,uint32(b)+48)
if g==0{goto a
}
C= *_i32(a,uint32(g))
if C==0{d=g
goto b
}
Fn38023(m,C)
a=m.M
d=g
goto b
w:p= *_i32(a,uint32(b)+12)
if p!=0{goto D
}
E:A= *_i32(a,uint32(b)+16)
if A==0{goto a
}
f=A
F:B= *_i32(a,uint32(f)+16)
q= *_i32(a,uint32(f)+12)
if q!=0{goto G
}
H:Fn38023(m,f)
a=m.M
if B!=0{f=B
goto F
}
goto a
q:V= *_i32(a,uint32(b)+48)
if V==0{goto a
}
o= *_i32(a,uint32(b)+12)
if o==0{goto a
}
if o!=b+24{d=o
goto b
}
goto a
D:Fn36136(m,p)
a=m.M
Fn38023(m,p)
a=m.M
goto E
G:Fn36136(m,q)
a=m.M
Fn38023(m,q)
a=m.M
goto H
z:Fn36136(m,r)
a=m.M
Fn38023(m,r)
a=m.M
goto A
B:Fn36136(m,s)
a=m.M
Fn38023(m,s)
a=m.M
goto C
x:Fn36136(m,v)
a=m.M
Fn38023(m,v)
a=m.M
goto y
}
func Fn36337(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var l,n,o,a,f,g,h,b,i,p,c,q,d,r,j,k int32
var s int32
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
if uint32(l1)<=uint32(l0){goto b
}
a=0
f= -1
c:g=1
h=f+g
b=a-g
i=l1+a
if uint32(i)<=uint32(l0){goto d
}
p=int32(*(*uint8)(unsafe.Add(e,uint32(i))))
if uint32((p+95)&255)<94{a=b
f=h
goto c
}
d:c=l1+b+1
q= *(*int32)(unsafe.Add(e,_consts[250]))
d=m.T0[q].(func(*base.Module,int32)int32)(m,c)
e=m.M
r=m.ExcPending
if r!=0{goto e
}
if uint32(d+c)<=uint32(l1){goto f
}
j=c
g:k=j
h:s=m.G0
m.G0=s+32
return k
a:base.Wasm_trap_unreachable()
for{}
b:k=l1
goto h
e:return 0
f:j=l1+(d+(h-d)&-2)+b+1
goto g
}
func Fn36408(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var l,n,o,a,f,g,h,b,i,p,c,q,d,r,j,k int32
var s int32
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
if uint32(l1)<=uint32(l0){goto b
}
a=0
f= -1
c:g=1
h=f+g
b=a-g
i=l1+a
if uint32(i)<=uint32(l0){goto d
}
p=int32(*(*uint8)(unsafe.Add(e,uint32(i))))
if uint32((p+95)&255)<94{a=b
f=h
goto c
}
d:c=l1+b+1
q= *(*int32)(unsafe.Add(e,_consts[251]))
d=m.T0[q].(func(*base.Module,int32)int32)(m,c)
e=m.M
r=m.ExcPending
if r!=0{goto e
}
if uint32(d+c)<=uint32(l1){goto f
}
j=c
g:k=j
h:s=m.G0
m.G0=s+32
return k
a:base.Wasm_trap_unreachable()
for{}
b:k=l1
goto h
e:return 0
f:j=l1+(d+(h-d)&-2)+b+1
goto g
}
func Fn36417(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var l,n,o,a,f,g,h,b,i,p,c,q,d,r,j,k int32
var s int32
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
if uint32(l1)<=uint32(l0){goto b
}
a=0
f= -1
c:g=1
h=f+g
b=a-g
i=l1+a
if uint32(i)<=uint32(l0){goto d
}
p=int32(*(*uint8)(unsafe.Add(e,uint32(i))))
if uint32((p+95)&255)<94{a=b
f=h
goto c
}
d:c=l1+b+1
q= *(*int32)(unsafe.Add(e,_consts[252]))
d=m.T0[q].(func(*base.Module,int32)int32)(m,c)
e=m.M
r=m.ExcPending
if r!=0{goto e
}
if uint32(d+c)<=uint32(l1){goto f
}
j=c
g:k=j
h:s=m.G0
m.G0=s+32
return k
a:base.Wasm_trap_unreachable()
for{}
b:k=l1
goto h
e:return 0
f:j=l1+(d+(h-d)&-2)+b+1
goto g
}
func Fn36590(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,d,g,b,l,n,h,c,o,p,q,i,e,r,j,f int32
k=m.G0
d=k-16
m.G0=d
g=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(124)))
b=Fn38022(m,g)
a=m.M
if b==0{goto a
}
l=int32(*_u8(a,uint32(b-4)))
if l&3==0{goto a
}
if g==0{goto a
}
base.MemoryFill(m,b,int32(0),g)
a:if b==0{goto f
}
*_i32(a,uint32(b)+4)=l0
*_i64(a,uint32(b)+16)=137438953475
n=Fn37997(m,l2)
a=m.M
h=n+1
c=Fn38022(m,h)
a=m.M
if c==0{goto c
}
if h==0{goto c
}
base.MemoryCopy(m,c,l2,h)
c: *_i32(a,uint32(b)+12)=c
if c==0{goto g
}
if l1==0{f=b
goto b
}
o=Fn36788(m,l1,d+12)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
switch o+1{case 0:goto i
case 1:goto j
default:}
q=Fn37997(m,l1)
a=m.M
i=q+1
e=Fn38022(m,i)
a=m.M
if e==0{goto d
}
if i==0{goto d
}
base.MemoryCopy(m,e,l1,i)
d:if e!=0{j=e
goto e
}
i:Fn38023(m,c)
a=m.M
g:Fn38023(m,b)
a=m.M
f=0
b:m.G0=d+16
return f
f:f=0
goto b
e: *_i32(a,uint32(b)+8)=j
f=b
goto b
j:r= *_i32(a,uint32(d)+12)
j=r
goto e
h:return 0
}
func Fn36599(m*base.Module,l0 int32){a:=m.M
var x,y,z,A,h,i,B,C,D,E,F,G,H,I,J,j int32
var d,K,L,N,c,k,l,n,e,O,o,P,p,q,f,r int32
var s,g,t,u,b,Q,R,S,v int32
var w int64
_,_=E,G
x=int32(*_u8(a,uint32(l0)+184))
if x!=0{goto b
}
y= *_i32(a,uint32(l0)+332)
if y== -1{goto b
}
z= *_i32(a,uint32(l0)+256)
if z!=0{goto b
}
A=88
h= *_i32(a,uint32(l0)+820)
i=h+5
B=Fn36699(m,i,l0)
a=m.M
if B!=0{goto e
}
C= *_i32(a,uint32(l0)+812)
D= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(C+D))=uint8(A)
*_i32(a,uint32(l0)+828)=i
*_i32(a,uint32(l0)+824)=h+1
e:E=Fn36709(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn36714(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=0
*_u8(a,uint32(l0)+275)=uint8(I)
Fn36594(m,l0,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
*_i32(a,uint32(l0)+276)=j
*_i32(a,uint32(l0)+264)=j
*_i64(a,uint32(l0)+256)=1
d= *_i32(a,uint32(l0)+212)
if d!=0{goto f
}
g:Fn36632(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=l0+884
if c!=0{goto h
}
c: *_i32(a,uint32(l0)+896)=0
P=int32(*_u8(a,uint32(l0)+184))
if P!=0{goto d
}
p= *_i32(a,uint32(l0)+696)
if p==0{goto d
}
Fn38023(m,p)
a=m.M
*_i32(a,uint32(l0)+696)=0
d:q= *_i32(a,uint32(l0)+296)
if q!=0{goto i
}
j: *_i64(a,uint32(l0)+296)=0
s= *_i32(a,uint32(l0)+740)
if s!=0{goto k
}
l:u=l0+740
w=0
*_i64(a,uint32(u))=w
*_i64(a,uint32(l0)+752)=w
b=0
*_u8(a,uint32(u)+8)=uint8(b)
*_i32(a,uint32(l0)+860)=4096
*_i32(a,uint32(l0)+628)=b
Q= *_i32(a,uint32(l0)+768)
Fn38023(m,Q)
a=m.M
*_u8(a,uint32(l0)+660)=uint8(b)
*_u8(a,uint32(l0)+268)=uint8(b)
*_i32(a,uint32(l0)+768)=b
*_u8(a,uint32(l0)+638)=uint8(b)
*_i32(a,uint32(l0)+632)=b
R= *_i32(a,uint32(l0)+640)
Fn38023(m,R)
a=m.M
*_u8(a,uint32(l0)+216)=uint8(b)
*_i32(a,uint32(l0)+640)=b
S=int32(*_u8(a,uint32(l0)+184))
if S==b{goto m
}
n:return
a:return
f:K=Fn37997(m,d)
a=m.M
Fn30705(m,d,K)
a=m.M
L= *_i32(a,uint32(l0)+212)
Fn38023(m,L)
a=m.M
*_i32(a,uint32(l0)+212)=0
goto g
h:k= *_i32(a,uint32(c))
if k!=26626304{goto o
}
n=256
e=Fn38022(m,n)
a=m.M
*_i32(a,uint32(c))=e
if e==0{goto p
}
O=0
*_u8(a,uint32(e))=uint8(O)
o=n
q: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c)+8)=o
goto c
o:l=0
*_i32(a,uint32(c)+4)=l
*_u8(a,uint32(k))=uint8(l)
goto c
p: *_i32(a,uint32(c))=26626304
o=0
goto q
i:f=q
r:r= *_i32(a,uint32(f)+12)
Fn38023(m,f)
a=m.M
if r!=0{f=r
goto r
}
goto j
k:g=s
s:t= *_i32(a,uint32(g))
Fn38023(m,g)
a=m.M
if t!=0{g=t
goto s
}
goto l
m: *_i32(a,uint32(l0)+728)=0
v= *_i32(a,uint32(l0)+736)
if v!=0{goto t
}
u: *_i32(a,uint32(l0)+732)=0
goto n
t:Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+736)=0
goto u
}
func Fn36691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,e,i,j,k,l,n,c,o,p,f,q,r,g,d int32
h=m.G0
b=h-48
m.G0=b
e= -1
i=Fn36688(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{d=e
goto b
}
if l3<0{goto c
}
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b)+16)=4294967300
*_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+28)=l3
l= *_i32(a,uint32(l0)+768)
n= *_i32(a,uint32(l)+48)
c=Fn36661(m,l0,n,b+8,b+12,b+16,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto d
}
p= *_i32(a,uint32(c)+28)
f=p
e:Fn36628(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+8)
if f!=1{goto f
}
g=r
g:d=g
b:m.G0=b+48
return d
a:return 0
c:Fn36713(m,l0,8960555,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=e
goto b
d:f=7
goto e
f:g= -1
goto g
}
func Fn37022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var o,p,Z,b,aa,q,e,y,f,z,A,B,c,r,C,g int32
var d,ab,h,ac,ad,D,E,ae,af,ag,F,G,ah,ai,aj,H int32
var I,ak,al,am,s,t,i,u,J,an,ao,ap,v,K,aq,L int32
var N,ar,j,as,O,P,at,Q,R,S,T,k,au,w,l,U int32
var x,V,W,n,av,X,Y int32
o=0
p=base.I32_wrap_i64(l3)
Z=m.G0
b=Z-240
m.G0=b
base.MemoryFill(m,b,o,int32(200))
aa=7936
*_u16(a,uint32(b)+228)=uint16(aa)
*_i32(a,uint32(b)+224)=0
if p!=0{goto b
}
c:ar=m.G0
j=ar-16
m.G0=j
as=int32(*_u8(a,uint32(b+228)))
if as==0{goto d
}
e:if l1!=0{goto f
}
g:m.G0=j+16
m.G0=b+240
return 0
b:q=o
e=o
h:if q==136{goto i
}
f=q
j:z=l2+e
A=136-f
B=p-e
if uint32(A)<uint32(B){goto k
}
c=B
l:r=0
if c==r{goto a
}
C=c&3
if 4<=uint32(c){goto m
}
t=r
n:i=b+(f+t)
u=z+t
J=C
o:an=int32(*_u8(a,uint32(i)))
ao=int32(*_u8(a,uint32(u)))
ap=an^ao
*_u8(a,uint32(i))=uint8(ap)
v=1
K=J-v
if K!=0{i=i+v
u=u+v
J=K
goto o
}
a:aq= *_i32(a,uint32(b)+224)
L=aq+c
*_i32(a,uint32(b)+224)=L
N=c+e
if uint32(N)<uint32(p){q=L
e=N
goto h
}
goto c
i:Fn36922(m,b)
a=m.M
y=0
*_i32(a,uint32(b)+224)=y
f=y
goto j
k:c=A
goto l
m:g=r
p:d=g+(b+f)
ab=int32(*_u8(a,uint32(d)))
h=z+g
ac=int32(*_u8(a,uint32(h)))
ad=ab^ac
*_u8(a,uint32(d))=uint8(ad)
D=1
E=d+D
ae=int32(*_u8(a,uint32(E)))
af=int32(*_u8(a,uint32(h+D)))
ag=ae^af
*_u8(a,uint32(E))=uint8(ag)
F=2
G=d+F
ah=int32(*_u8(a,uint32(G)))
ai=int32(*_u8(a,uint32(h+F)))
aj=ah^ai
*_u8(a,uint32(G))=uint8(aj)
H=3
I=d+H
ak=int32(*_u8(a,uint32(I)))
al=int32(*_u8(a,uint32(h+H)))
am=ak^al
*_u8(a,uint32(I))=uint8(am)
s=g+4
if c&-4!=s{g=s
goto p
}
if C==0{goto a
}
t=s
goto n
d:O=b+224
P= *_i32(a,uint32(O))
switch P-135{case 0:goto q
case 1:goto r
default:R=P
}
s:Fn36923(m,b,b+229,R,1)
a=m.M
S=128
t: *_u8(a,uint32(j)+15)=uint8(S)
T=1
Fn36923(m,b,j+15,135,T)
a=m.M
Fn36922(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(T)
*_i32(a,uint32(b+224))=0
goto e
r:Fn36922(m,b)
a=m.M
Q=0
*_i32(a,uint32(O))=Q
R=Q
goto s
q:at=int32(*_u8(a,uint32(b+229)))
S=at^ -128
goto t
f:k=b+224
au= *_i32(a,uint32(k))
w=au
l=0
u:if w==136{goto v
}
x=w
w:V=136-x
W=l1-l
if uint32(V)<uint32(W){goto x
}
n=W
y:Fn36924(m,b,l0+l,x,n)
a=m.M
av= *_i32(a,uint32(k))
X=av+n
*_i32(a,uint32(k))=X
Y=l+n
if uint32(Y)<uint32(l1){w=X
l=Y
goto u
}
goto g
v:Fn36922(m,b)
a=m.M
U=0
*_i32(a,uint32(k))=U
x=U
goto w
x:n=V
goto y
}
func Fn37029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,f,d,g,h,e,i,n,j,o,k,l,p,q int32
if 2147483646<uint32(l3){goto a
}
if uint32(l1)<=uint32(l3<<1){goto a
}
if l3!=0{goto b
}
l=0
c:p=0
*_u8(a,uint32(l+l0))=uint8(p)
return
a:Fn37036(m)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
b:b=l0
c=l2
f=l3
e:d=1
g=int32(*_u8(a,uint32(c)))
h=g&15
e=8
i=65526
n=int32(uint32(h<<(uint(e)%32)+(h+i)&55552+22272)>>(uint(e)%32))
*_u8(a,uint32(b+d))=uint8(n)
j=int32(uint32(g)>>4)
o=j+int32(uint32(j+i)>>(uint(e)%32))&217+87
*_u8(a,uint32(b))=uint8(o)
k=f-d
if k!=0{b=b+2
c=c+d
f=k
goto e
}
l=l3<<1
goto c
d:return
}
func Fn37037(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,g,h,c,o,d,p,q,r,e,i,f,j,s,t int32
var k,l int32
n=m.G0
b=n-16
*_i32(a,uint32(b)+12)=l0
if l1==0{goto a
}
g=l1&3
h=0
if 4<=uint32(l1){goto b
}
i=h
c:f=i
j=g
d:s= *_i32(a,uint32(b)+12)
t=0
*_u8(a,uint32(s+f))=uint8(t)
k=1
l=j-k
if l!=0{f=f+k
j=l
goto d
}
a:return
b:c=h
e:o= *_i32(a,uint32(b)+12)
d=0
*_u8(a,uint32(o+c))=uint8(d)
p= *_i32(a,uint32(b)+12)
*_u8(a,uint32(p+c+1))=uint8(d)
q= *_i32(a,uint32(b)+12)
*_u8(a,uint32(q+c+2))=uint8(d)
r= *_i32(a,uint32(b)+12)
*_u8(a,uint32(r+c+3))=uint8(d)
e=c+4
if l1&-4!=e{c=e
goto e
}
if g==0{goto a
}
i=e
goto c
}
func Fn37081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,j,b,k,l,c,n,o,f,e,i int32
var d int64
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
if g<h{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[119]))
b=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,h<<2- -64)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if b==0{i=0
goto c
}
l= *_i32(a,uint32(b)+4)
c=b+l<<2
d=0
*_i64(a,uint32(c+56))=d
*_i64(a,uint32(c+48))=d
*_i64(a,uint32(c+40))=d
*_i64(a,uint32(c+32))=d
*_i64(a,uint32(c+24))=d
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=n+10
o= *_i32(a,uint32(b)+4)
f=o
e=b
d: *_i32(a,uint32(e)+4)=f+1
*_i32(a,uint32(e+f<<2+24))=l1
i=e
c:return i
a:f=g
e=l0
goto d
b:return 0
}
func Fn37258(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,p,c,d,f,g,h,q,i,j,r,b,s,k int32
var e,t,u,v,w,x,y,z,A,B,C int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l1!=1{goto e
}
c=0
if l0==c{b=c
goto c
}
d= *_i32(a,uint32(l0)+20)
if d<=0{b=c
goto c
}
f=1
g=d-f
*_i32(a,uint32(l0)+20)=g
h= *_i32(a,uint32(l0)+28)
if d!=f{goto f
}
i=c
g: *_i32(a,uint32(l0)+16)=i
j=h+g<<2
r= *_i32(a,uint32(j))
*_i32(a,uint32(j))=0
b=r
c:s= *_i32(a,uint32(b))
k=1
e=s-k
if base.B2i32(uint32(e)<=8)&(int32(base.Ui32(int32(399))>>(uint(e)%32))&k)==0{goto h
}
x= *_i32(a,uint32(e<<2)+uint32(_consts[255]))
y=Fn16175(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn16142(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn16145(m,l0,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=m.G0
m.G0=C+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn16139(m,l0,12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
f:q= *_i32(a,uint32(h+d<<2-8))
i=q
goto g
h:t= *(*int32)(unsafe.Add(a,_consts[253]))
u= *(*int32)(unsafe.Add(a,_consts[254]))
m.T0[u].(func(*base.Module,int32,int32,int32))(m,t,9755685,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
Fn16142(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn37381(m*base.Module,l0 int32)int32{b:=m.M
var a,c,e,f int32
var d int64
a=Fn38022(m,104)
b=m.M
if a!=0{if l0!=0{base.MemoryCopy(m,a,l0,int32(104))
}else{d=0
*(*int64)(unsafe.Add(b,uint32(a)+32))=d
*(*int64)(unsafe.Add(b,uint32(a)+20))=d
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
c=0
*(*uint16)(unsafe.Add(b,uint32(a)+12))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+8))=656191
e=1
*(*uint16)(unsafe.Add(b,uint32(a)+6))=uint16(e)
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(c)
*(*int64)(unsafe.Add(b,uint32(a)+40))=d
*(*int64)(unsafe.Add(b,uint32(a)+48))=d
*(*int64)(unsafe.Add(b,uint32(a)+56))=d
*(*uint16)(unsafe.Add(b,uint32(a)+64))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+88))=c
*(*uint16)(unsafe.Add(b,uint32(a)+84))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+80))=c
*(*int64)(unsafe.Add(b,uint32(a)+72))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))= -2118778880
}
f=1
*(*uint8)(unsafe.Add(b,uint32(a)+5))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)))=0
}else{}
return a
}
func Fn37545(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,d,e,k,f,l,n,o int32
var b int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+16)
if j!=0{goto d
}
e:o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:c=l0+16
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+24)
if e!=0{goto f
}
if l1==0{goto a
}
f= *_i32(a,uint32(l1)+4)
if f==0{goto a
}
l= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32))(m,l,d)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
b: *_i64(a,uint32(l0)+8)= -1
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(c))=b
*_i64(a,uint32(c)+8)=b
*_i64(a,uint32(c)+16)=b
*_i64(a,uint32(c)+24)=b
goto e
f:m.T0[e].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
k=m.ExcPending
if k==0{goto b
}
g:return
a:Fn38023(m,d)
a=m.M
goto b
}
func Fn37553(m*base.Module,l0 int32){a:=m.M
var p,d,q,r,b,e,f,g,h,i,s,t,u,c,j,k int32
var l,n,o,v,w int32
p= *_i32(a,uint32(l0)+60)
d=p^ -1
q= *_i32(a,uint32(l0)+84)
if q!=0{r= *_i32(a,uint32(l0)+48)
b=r
e=0
for{f= *_i32(a,uint32(b))
g=f-d
if uint32(g)<=uint32(f){h=g
}else{h=0
}
*_i32(a,uint32(b))=h
i=e+1
s= *_i32(a,uint32(l0)+84)
if uint32(i)<uint32(s){b=b+4
e=i
continue
}
break
break
}
}else{}
t= *_i32(a,uint32(l0)+88)
if t!=0{u= *_i32(a,uint32(l0)+52)
c=u
j=0
for{k= *_i32(a,uint32(c))
l=k-d
if uint32(l)<=uint32(k){n=l
}else{n=0
}
*_i32(a,uint32(c))=n
o=j+1
v= *_i32(a,uint32(l0)+88)
if uint32(o)<uint32(v){c=c+4
j=o
continue
}
break
break
}
}else{}
w= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=w-d
return
}
func Fn37586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var j,k,l,n,o,g,c,h,d,i,b,p,q,r,s,t int32
var u,e,f,v int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(n){goto f
}
o= *_i32(a,uint32(l0)+48)
switch o{case 0:goto g
case 1:goto a
default:e=11
}
b:f=e
c:v=m.G0
m.G0=v+32
return f
e:base.Wasm_trap_unreachable()
for{}
f:f=0
goto c
a:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+20)
t=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,r,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
e=t
goto b
g:g=l0+52
c= *_i32(a,uint32(g))
h=13-c
d= *_i32(a,uint32(l6))
i=l7-d
if uint32(h)<uint32(i){goto i
}
b=i
j:if b==0{goto d
}
if b==0{goto d
}
base.MemoryCopy(m,d+l5,l0+56+c,b)
d: *_i32(a,uint32(l6))=d+b
*_i32(a,uint32(g))=b+c
p= *_i32(a,uint32(l0)+52)
if uint32(p)<13{goto k
}
*_i32(a,uint32(l0)+48)=1
q= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(q){e=0
goto b
}
goto a
i:b=h
goto j
k:f=0
goto c
h:return 0
}
func Fn37592(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,f,e,i,c,d,b int32
g= *_i32(a,uint32(l0)+16)
if g!=23687{goto a
}
b: *_i32(a,uint32(l0)+16)=23687
if l2==0{goto c
}
f= *_i32(a,uint32(l0))
if f==0{goto d
}
c=f
e:d=c+8
b=0
*_i32(a,uint32(d)+256)=b
*_i32(a,uint32(d)+248)=b
*_i32(a,uint32(d)+240)=b
*_i32(a,uint32(d)+232)=b
*_i32(a,uint32(d)+224)=l2
*_i64(a,uint32(c)+280)=0
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=b
return b
a:Fn37545(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
f:return 0
c:return 11
d:e=Fn37541(m,288,l1)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
*_i32(a,uint32(l0))=e
if e!=0{*_i32(a,uint32(l0)+24)=23688
*_i32(a,uint32(l0)+20)=23689
c=e
goto e
}
return 5
}
func Fn37637(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,j,d,f,g,k,i,l,n,e int32
var c int64
h= *_i32(a,uint32(l0))
if h==0{goto c
}
d=h
d:f=8
g= *_i32(a,uint32(l2)+12)
if g==0{e=f
goto a
}
k= *_i32(a,uint32(g))
if k!=0{e=f
goto a
}
i= *_i32(a,uint32(g)+4)
if uint32(i-257)<4294967040{e=f
goto a
}
*_i32(a,uint32(d)+48)=i
base.MemoryFill(m,d+52,int32(0),int32(257))
l=Fn37544(m,d,l1,l2+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
e=l
a:return e
c:b=Fn37541(m,312,l1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{goto e
}
*_i32(a,uint32(l0)+24)=23706
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b)+8)= -1
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
d=b
goto d
b:return 0
e:return 5
}
func Fn37764(m*base.Module){a:=m.M
var o,c,p,g,e,q,f,h,i,j,k,d,b,r,s,l int32
var n int64
o=m.G0
c=o-16
m.G0=c
p=m.Wasi_snapshot_preview1.Environ_sizes_get(m,c+12,c+8)
a=m.M
if p&65535==0{goto e
}
f:Fn37753(m,71)
a=m.M
base.Wasm_trap_unreachable()
for{}
b: *(*int32)(unsafe.Add(a,_consts[45]))=l
m.G0=c+16
return
e:g= *_i32(a,uint32(c)+12)
if g==0{goto g
}
e=g+1
if e==0{goto c
}
q= *_i32(a,uint32(c)+8)
f=Fn38022(m,q)
a=m.M
if f==0{goto c
}
h=4
i=0
if e==i{d=i
goto d
}
n=base.I64_extend_i32_u(e)*base.I64_extend_i32_u(h)
j=base.I32_wrap_i64(n)
if uint32(e|h)<65536{d=j
goto d
}
if base.I32_wrap_i64(int64(uint64(n)>>32))!=0{goto h
}
k=j
i:d=k
d:b=Fn38022(m,d)
a=m.M
if b==0{goto a
}
r=int32(*_u8(a,uint32(b-4)))
if r&3==0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a:if b!=0{goto j
}
Fn38023(m,f)
a=m.M
c:Fn37753(m,70)
a=m.M
base.Wasm_trap_unreachable()
for{}
g:l=28254692
goto b
j:s=m.Wasi_snapshot_preview1.Environ_get(m,b,f)
a=m.M
if s&65535==0{l=b
goto b
}
Fn38023(m,f)
a=m.M
Fn38023(m,b)
a=m.M
goto f
h:k= -1
goto i
}
func Fn37772(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,d,e,f,k,b,l,n,g,o,h,i int32
j=m.G0
c=j-16
m.G0=c
d=Fn14097(m,l0,c+12,28254700,28254704,1)
a=m.M
e= -1
if d==e{*(*int32)(unsafe.Add(a,_consts[21]))=44
i=e
}else{f= *(*int32)(unsafe.Add(a,_consts[101]))
k=m.G0
b=k-16
m.G0=b
l=Fn37997(m,f)
a=m.M
n=m.Wasi_snapshot_preview1.Path_readlink(m,d,f,l,l1,l2,b+12)
a=m.M
g=n&65535
if g!=0{*(*int32)(unsafe.Add(a,_consts[21]))=g
h= -1
}else{o= *_i32(a,uint32(b)+12)
h=o
}
m.G0=b+16
i=h
}
m.G0=c+16
return i
}
func Fn37792(m*base.Module,l0 int32)int32{a:=m.M
var f,o,g,h,i,j,c,b,p,q,r,k,d,l,n,e int32
_=q
f= -1
o=int32(*(*uint8)(unsafe.Add(a,_consts[256])))
if o!=0{e=f
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[257]))
if g==0{goto c
}
i=g
d:j= *(*int32)(unsafe.Add(a,_consts[258]))
if j==32{goto e
}
k=i
d=j
f: *(*int32)(unsafe.Add(a,_consts[258]))=d+1
l=k+d<<2
n=0
*_i32(a,uint32(l+132))=n
*_i32(a,uint32(l+4))=l0
e=n
b:return e
c:h=28254756
*(*int32)(unsafe.Add(a,_consts[257]))=h
i=h
goto d
e:c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(260))*base.I64_extend_i32_u(int32(1)))
b=Fn38022(m,c)
a=m.M
if b==0{goto a
}
p=int32(*_u8(a,uint32(b-4)))
if p&3==0{goto a
}
if c==0{goto a
}
base.MemoryFill(m,b,int32(0),c)
a:if b==0{e=f
goto b
}
q=28254744
r= *(*int32)(unsafe.Add(a,_consts[257]))
*_i32(a,uint32(b))=r
*(*int32)(unsafe.Add(a,_consts[257]))=b
k=b
d=0
goto f
}
func Fn37859(m*base.Module,l0 float64)float64{var b,B,o,C,p,q,a,j,g,r,s,t,c,u,v,k float64
var w,l,d,x,h,e,y float64
var z,f,A int64
var n,i int32
b=base.F64_abs(l0)
z=base.I64_reinterpret_f64(l0)
n=base.I32_wrap_i64(int64(uint64(z)>>52))&2047
if 1049<=uint32(n){goto f
}
if 1024<=uint32(n){goto g
}
if uint32(n)<997{e=b
goto a
}
p=base.F64_mul(l0,l0)
q=float64(1)
a=base.F64_add(b,base.F64_div(p,base.F64_add(base.F64_sqrt(base.F64_add(p,q)),q)))
j=float64(0)
f=base.I64_reinterpret_f64(a)
if f<=4601133429810003967{goto h
}
if uint64(f)<=9218868437227405311{goto c
}
h=a
b:e=h
a:if z<0{goto i
}
y=e
j:return y
f:B=Fn37880(m,b)
e=base.F64_add(B,float64(0.6931471805599453))
goto a
g:o=float64(1)
C=Fn37880(m,base.F64_add(base.F64_add(b,b),base.F64_div(o,base.F64_add(b,base.F64_sqrt(base.F64_add(base.F64_mul(l0,l0),o))))))
e=C
goto a
d:h=x
goto b
e:k=base.F64_div(c,base.F64_add(c,float64(2)))
w=base.F64_mul(c,base.F64_mul(c,float64(0.5)))
l=base.F64_mul(k,k)
d=base.F64_mul(l,l)
x=base.F64_add(base.F64_mul(u,float64(0.6931471803691238)),base.F64_add(c,base.F64_sub(base.F64_add(base.F64_mul(k,base.F64_add(w,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(l,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),v),w)))
goto d
c:g=base.F64_add(a,float64(1))
A=base.I64_reinterpret_f64(g)
i=base.I32_wrap_i64(int64(uint64(A)>>32))+614242
if uint32(i)<=1129316351{goto k
}
s=j
l:t=base.F64_convert_i32_s(int32(uint32(i)>>20)-1023)
c=base.F64_add(base.F64_reinterpret_i64(A&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32),float64(-1))
u=t
v=base.F64_add(base.F64_mul(t,float64(1.9082149292705877e-10)),s)
goto e
h:if 13830554455654793216<=uint64(f){goto m
}
if uint32(base.I32_wrap_i64(int64(uint64(f)>>31)))<2034237440{goto n
}
if 13822319959671308288<=uint64(f){goto c
}
c=a
u=j
v=j
goto e
m:if base.F64_eq(a,float64(-1))!=0{x=math.Float64frombits(uint64(0xfff0000000000000))
goto d
}
h=base.F64_div(base.F64_sub(a,a),float64(0))
goto b
n:h=a
goto b
k:if 1074790399<uint32(i){goto o
}
r=base.F64_sub(a,base.F64_add(g,float64(-1)))
p:s=base.F64_div(r,g)
goto l
o:r=base.F64_add(base.F64_sub(a,g),float64(1))
goto p
i:y=base.F64_neg(e)
goto j
}
func Fn37878(m*base.Module,l0 float64,l1 int32)float64{a:=m.M
var n,o,p,g,c,q,r,s,h,d,t,u,v,w int32
var i,j int64
var b,x,k,e,l,f float64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
i=base.I64_reinterpret_f64(l0)
g=2047
c=base.I32_wrap_i64(int64(uint64(i)>>52))&g
if c!=g{goto d
}
l=l0
e:f=l
a:w=m.G0
m.G0=w+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:if c!=0{*_i32(a,uint32(l1))=c-1022
l=base.F64_reinterpret_i64(i&-9218868437227405313|4602678819172646912)
goto e
}
if base.F64_eq(l0,float64(0))!=0{goto f
}
b=base.F64_mul(l0,float64(1.8446744073709552e+19))
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
j=base.I64_reinterpret_f64(b)
h=2047
d=base.I32_wrap_i64(int64(uint64(j)>>52))&h
if d!=h{goto h
}
k=b
i:e=k
b:u=m.G0
m.G0=u+32
v= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=v+ -64
f=e
goto a
f: *_i32(a,uint32(l1))=0
f=l0
goto a
g:base.Wasm_trap_unreachable()
for{}
h:if d!=0{*_i32(a,uint32(l1))=d-1022
k=base.F64_reinterpret_i64(j&-9218868437227405313|4602678819172646912)
goto i
}
if base.F64_eq(b,float64(0))==0{x=Fn37878(m,base.F64_mul(b,float64(1.8446744073709552e+19)),l1)
a=m.M
t= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=t+ -64
e=x
goto b
}
*_i32(a,uint32(l1))=0
e=b
goto b
}
func Fn37889(m*base.Module,l0 float64)float64{var d int64
var e int32
var a,b,f,c,g,h float64
d=base.I64_reinterpret_f64(l0)
e=base.I32_wrap_i64(int64(uint64(d)>>52))&2047
if uint32(e)<=1074{goto b
}
h=l0
c:return h
b:if uint32(e)<=1021{goto d
}
a=base.F64_abs(l0)
b=base.F64_sub(base.F64_add(base.F64_add(a,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),a)
if base.F64_gt(b,float64(0.5))!=0{goto e
}
f=base.F64_add(a,b)
if base.F64_le(b,float64(-0.5))==0{c=f
goto a
}
c=base.F64_add(f,float64(1))
a:if d<0{goto f
}
g=c
g:h=g
goto c
d:return base.F64_mul(l0,float64(0))
e:c=base.F64_add(base.F64_add(a,b),float64(-1))
goto a
f:g=base.F64_neg(c)
goto g
}
func Fn37891(m*base.Module,l0 float64,l1 int32)float64{var c,d,a float64
var e,f,g,h,b int32
if 1024<=l1{c=base.F64_mul(l0,float64(8.98846567431158e+307))
if uint32(l1)<2047{a=c
b=l1-1023
}else{e=3069
if uint32(e)<=uint32(l1){f=e
}else{f=l1
}
a=base.F64_mul(c,float64(8.98846567431158e+307))
b=f-2046
}
}else{if-1023<l1{a=l0
b=l1
}else{d=base.F64_mul(l0,float64(2.004168360008973e-292))
if 4294965304<uint32(l1){a=d
b=l1+969
}else{g= -2960
if uint32(l1)<=uint32(g){h=g
}else{h=l1
}
a=base.F64_mul(d,float64(2.004168360008973e-292))
b=h+1938
}
}
}
return base.F64_mul(a,base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn37906(m*base.Module)int32{a:=m.M
var b,c,o,d,e,f,g,p,q,h,r,i,j,k,l,n int32
_=q
b= *(*int32)(unsafe.Add(a,_consts[259]))
c= *(*int32)(unsafe.Add(a,_consts[260]))
if c==0{o= *_i32(a,uint32(b))
d=(o*1103515245+12345)&2147483647
*_i32(a,uint32(b))=d
return d
}
e= *(*int32)(unsafe.Add(a,_consts[261]))
f=2
g=b+e<<(uint(f)%32)
p= *_i32(a,uint32(g))
q=28255520
h= *(*int32)(unsafe.Add(a,_consts[262]))
r= *_i32(a,uint32(b+h<<(uint(f)%32)))
i=p+r
*_i32(a,uint32(g))=i
j=h+1
if j!=c{k=j
}else{k=0
}
*(*int32)(unsafe.Add(a,_consts[262]))=k
l=e+1
if c!=l{n=l
}else{n=0
}
*(*int32)(unsafe.Add(a,_consts[261]))=n
return int32(uint32(i)>>1)
}
func Fn37941(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,n,o,p,b,g,h,i,e,q,j,r,k,f,l,s int32
var t,u,v,w,c int32
d=l1
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(d)
g= *_i32(a,uint32(l0)+16)
if g!=0{goto d
}
h= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=h-1|h
i= *_i32(a,uint32(l0))
if i&8!=0{goto e
}
*_i64(a,uint32(l0)+4)=0
e= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+24)=e
*_i32(a,uint32(l0)+20)=e
q= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+16)=e+q
j=0
f:if j!=0{goto g
}
r= *_i32(a,uint32(l0)+16)
k=r
h:f= *_i32(a,uint32(l0)+20)
if k==f{goto b
}
l=d&255
s= *_i32(a,uint32(l0)+72)
if l==s{goto b
}
*_i32(a,uint32(l0)+20)=f+1
*_u8(a,uint32(f))=uint8(d)
c=l
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:t= *_i32(a,uint32(l0)+32)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+15,1)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
if u!=1{goto j
}
w=int32(*_u8(a,uint32(b)+15))
c=w
goto a
d:k=g
goto h
e: *_i32(a,uint32(l0))=i|32
j= -1
goto f
g:c= -1
goto a
i:return 0
j:c= -1
goto a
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
