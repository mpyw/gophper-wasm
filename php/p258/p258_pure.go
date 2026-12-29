//go:build !arm64 && !amd64

package p258
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p257"
"unsafe"
)
func Fn142(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var e,c,f,g,h,d,i,j,k,l,n,o,a int32
e=m.G0
c=e-16
m.G0=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0-8))))
if f==0{goto c
}
d=Fn147(m,l0,l1,3,l3,c)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if d!=28089048{goto d
}
n=Fn13588(m,l0,l1,l2,l3)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
a=n
a:m.G0=c+16
return a
c:g=Fn13588(m,l0,l1,l2,l3)
b=m.M
h=m.ExcPending
if h==0{a=g
goto a
}
b:return 0
e:a=0
goto a
d:switch l2{case 0:case 1:goto f
case 2:a=1
goto a
default:goto e
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(d)+8)))
a=base.B2i32(l!=1)
goto a
f:j=Fn13668(m,d)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
a=j
goto a
}
func Fn274(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,d,b,l,n,o,p,q,c,e,r,s,f,g,t int32
var u,v,w,h,i,x int32
_=o
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
b=d-20
l= *_i32(a,uint32(b))
if l==0{goto b
}
n= *_i32(a,uint32(d-28))
o=Fn11547(m,l1,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
c=q-8
e=Fn368(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=e
s= *_i32(a,uint32(b))
base.MemoryCopy(m,e,s,int32(224))
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+60)
if g!=0{goto d
}
h=f
e:i= *_i32(a,uint32(h)+64)
if i==0{goto b
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(x)+64)=i
b:return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:t=Fn11471(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(v)+60)=t
w= *_i32(a,uint32(b))
h=w
goto e
}
func Fn294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var s,b,i,c,j,d,e,t,f,u,k,g,h,l,n,o int32
var v,p,q,r int32
s=m.G0
b=s-16
m.G0=b
if l1==0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[0]))
if i!=0{goto b
}
c=10236884
c:j= *_i32(a,uint32(c)+4)
if j!=0{goto d
}
e:l=0
f:if l!=0{goto a
}
*_i32(a,uint32(b))=l1
n= *(*int32)(unsafe.Add(a,_consts[1]))
if n!=0{goto g
}
o=9320635
h: *_i32(a,uint32(b)+4)=o
Fn10898(m,0,2,9089348,b)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
r= -1
j:m.G0=b+16
return r
a:p=0
if l1!=0{goto k
}
q=p
l: *_i32(a,uint32(l2+l3))=q
r=p
goto j
b:c=i
goto c
d:d=0
e=j-1
m:t= *_i32(a,uint32(c)+8)
f=int32(uint32(d+e)>>1)
u= *_i32(a,uint32(t+f<<3))
k=Fn382(m,l1+20,u)
a=m.M
if k<0{goto n
}
if k==0{goto o
}
g=f+1
h=e
p:if g<=h{d=g
e=h
goto m
}
goto e
n:g=d
h=f-1
goto p
o:l=1
goto f
g:o=n
goto h
i:return 0
k:q=l1+20
goto l
}
func Fn324(m*base.Module,l0 int64,l1 int64,l2 int64)int64{k:=m.M
var a,b,i,c,e,f,g int64
var h,d,j int32
a=base.I64_rem_s(l0,int64(100))
b=base.I64_rem_s(l0,int64(400))
if l0&3==0{goto c
}
a:d=9854432
b:i=int64(*(*int32)(unsafe.Add(k,uint32(d+base.I32_wrap_i64(l1)<<2))))
c=63
e=a>>(uint(c)%64)&100+a
j=base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535,int32(100))
f=7
g=base.I64_rem_s(i+(l2+e+int64(uint64(e)>>2)-base.I64_extend_i32_u(j<<1))+6,f)
return g>>(uint(c)%64)&f+g
c:h=9854368
if a!=0{d=h
goto b
}
if b==0{d=h
goto b
}
goto a
goto a
}
func Fn378(m*base.Module,l0 int32){a:=m.M
var d,i,b,e,j,k,l,f,n,o,p,q,c,g,r,s int32
var t,h,u,v,w,x int32
d=0
i= *_i32(a,uint32(l0)+12)
if d<i{goto c
}
d:o= *_i32(a,uint32(l0)+4)
Fn11415(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+8)
if 0<q{goto e
}
b:v= *_i32(a,uint32(l0))
Fn11415(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11415(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
c:b=12
e=d
f:j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(j+b))
Fn11415(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=e+1
n= *_i32(a,uint32(l0)+12)
if f<n{b=b+16
e=f
goto f
}
goto d
a:return
e:c=12
g=0
g:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r+c))
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=g+1
u= *_i32(a,uint32(l0)+8)
if h<u{c=c+16
g=h
goto g
}
goto b
goto b
}
func Fn448(m*base.Module,l0 int32){a:=m.M
var b,g,d,c,e,h,i,j,f,k,l int32
_=k
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:f= *_i32(a,uint32(l0)+4)
if f==0{goto b
}
k=Fn416(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
b:return
d:g= *_i32(a,uint32(b)+4)
d=g-1
*_i32(a,uint32(b)+4)=d
if d==0{goto f
}
j= *_i32(a,uint32(b)+8)
if l0!=j{goto c
}
*_i32(a,uint32(b)+8)=0
c: *_i32(a,uint32(l0))=0
goto e
f:c= *_i32(a,uint32(b))
if c!=0{goto g
}
h:e= *_i32(a,uint32(b)+8)
if e!=0{goto i
}
j:Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn447(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
g: *_i32(a,uint32(c))=0
goto h
i: *_i32(a,uint32(e))=0
goto j
a:return
}
func Fn490(m*base.Module,l0 int32){a:=m.M
var b,g,h,c,i,j,k,l,d,e,n,o,f,p int32
_=n
*_i64(a,uint32(l0))=0
b=l0+8
g=Fn18736(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=g
c=Fn18827(m,164,9120782,486)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c!=0{goto b
}
c:d=0
d: *_i32(a,uint32(b)+8)=d
if d==0{goto e
}
e=0
n=Fn17610(m,d,e,e,50)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=l0+16
f: *_i32(a,uint32(b)+12)=0
p= *_i32(a,uint32(f))
*_i32(a,uint32(b))=p
return
a:return
b:j=Fn18734(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{d=c
goto d
}
Fn18829(m,c,9120782,489)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
e:f=l0+12
goto f
}
func Fn731(m*base.Module,l0 int32){a:=m.M
var b,d,f,e,g,c,j,k,h,l,i,n,o,p int32
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:return
c:d= *_i32(a,uint32(b)+4)
if d!=0{goto e
}
f:o= *_i32(a,uint32(b))
Fn641(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn38023(m,b)
a=m.M
goto d
e:f= *_i32(a,uint32(b)+16)
if f!= -1{goto g
}
h:Fn11415(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto f
g:e=d
g=f+1
i:c= *_i32(a,uint32(e))
if c==0{goto b
}
j=int32(*_u8(a,uint32(c)+4))
if j&64!=0{goto b
}
k= *_i32(a,uint32(c))
h=k-1
*_i32(a,uint32(c))=h
if h!=0{goto b
}
Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:i=g-1
if i!=0{e=e+4
g=i
goto i
}
goto h
a:return
}
func Fn941(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,c,l,d,n,e,o,p,q,r,s int32
var t,u,v,f,w int32
_=s
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
c=b-96
l=int32(*_u16(a,uint32(c)))
if l==0{goto e
}
e=b-68
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+8)
q= *_i32(a,uint32(b-60))
if p==q{goto f
}
g:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+8)
if v!=0{goto h
}
f=2
i: *_i32(a,uint32(l1)+8)=f
a:w=m.G0
m.G0=w+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
e:d=0
Fn13876(m,d,8641966,d)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
f:r= *_i32(a,uint32(b-80))
s=m.T0[r].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto g
h:f=3
goto i
}
func Fn1066(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c=m.G0
b=c+ -64
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+52)=9067000
*_i32(a,uint32(b)+48)=8467885
Fn9007(m,2,c+-16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+36)=9439326
*_i32(a,uint32(b)+32)=8466417
Fn9007(m,2,c+-32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+20)=8544322
*_i32(a,uint32(b)+16)=8466367
Fn9007(m,2,c+-48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+4)=9364353
*_i32(a,uint32(b))=8743735
Fn9007(m,2,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn9008(m)
a=m.M
i=m.ExcPending
if i==0{m.G0=b- -64
return
}
a:return
}
func Fn1097(m*base.Module,l0 int32,l1 int32){b:=m.M
var w,a,x,y,z,c,j,d,e,A,k,l,n,o,p,q int32
var r,s,B,f,g,h,C,D,E,F,G int32
var t,u,v,i int64
w=m.G0
a=w-48
m.G0=a
x= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+40
y=Fn11538(m,x,8805266,a+16)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto c
}
d:m.G0=a+48
return
a:return
c:t= *(*int64)(unsafe.Add(b,uint32(a)+40))
c=0
if uint64(t-78435229598420)<18446665638479953197{goto e
}
u=t<<2+128179
v=146097
i=base.I64_div_u_s(u,v)
j=base.I32_wrap_i64(u-i*v)|3
d=base.I32_div_u_s(j,int32(1461))
if uint64(base.I64_extend_i32_u(21474836-d))<uint64(i){f=c
g=c
h=0
goto b
}
e=j-d*1461
A=base.B2i32(1223<uint32(e))
k=A+(d+base.I32_wrap_i64(i)*100)
if k<4801{goto f
}
l= -4800
g:if 1223<uint32(e){goto h
}
n=3
i:o=2
p=5
q=int32(uint32(e)>>(uint(o)%32))*p+o
r=153
s=base.I32_div_u_s(q&65535,r)
B=base.I32_div_u_s((q-s*r)&255,p)
f=n+s
g=l+k
h=B+1
b: *(*int32)(unsafe.Add(b,uint32(a+36)))=g
*(*int32)(unsafe.Add(b,uint32(a+32)))=f
*(*int32)(unsafe.Add(b,uint32(a+28)))=h
C= *(*int32)(unsafe.Add(b,uint32(a)+32))
*(*int32)(unsafe.Add(b,uint32(a)))=C
D= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=D
E= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)+8))=E
F=Fn13852(m,0,8821570,a)
b=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=262
*(*int32)(unsafe.Add(b,uint32(l1)))=F
goto d
e:f=c
g=c
h=0
goto b
f:l= -4801
goto g
h:n= -9
goto i
}
func Fn1099(m*base.Module,l0 int32,l1 int32){b:=m.M
var r,a,s,t,u,c,v,e,f,g,h,i,w,j,k,l int32
var x,y,z,A,B int32
var n,o,p,q,d int64
r=m.G0
a=r-48
m.G0=a
s= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+40
t=Fn11538(m,s,8805266,a+16)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto b
}
c:m.G0=a+48
return
a:return
b:n= *(*int64)(unsafe.Add(b,uint32(a)+40))
c=0
if 18446743289341181267<=uint64(n-784368370350){goto d
}
j=c
k=c
l=c
e: *(*int32)(unsafe.Add(b,uint32(a+36)))=k
*(*int32)(unsafe.Add(b,uint32(a+32)))=l
*(*int32)(unsafe.Add(b,uint32(a+28)))=j
x= *(*int32)(unsafe.Add(b,uint32(a)+32))
*(*int32)(unsafe.Add(b,uint32(a)))=x
y= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=y
z= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)+8))=z
A=Fn13852(m,0,8821570,a)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=262
*(*int32)(unsafe.Add(b,uint32(l1)))=A
goto c
d:o=n<<2+128331
p=1461
q=base.I64_div_u_s(o,p)
d=o-q*p
v=base.B2i32(1223<uint64(d))
e=v+base.I32_wrap_i64(q)
if uint32(e)<4801{goto f
}
f= -4800
g:g=base.I32_wrap_i64(int64(uint64(d)>>2))*5+2
h=base.I32_div_u_s(g&65535,int32(153))
if 1223<uint64(d){goto h
}
i=3
i:w=base.I32_div_u_s((g-h*153)&255,int32(5))
j=w+1
k=f+e
l=h+i
goto e
f:f= -4801
goto g
h:i= -9
goto i
}
func Fn1104(m*base.Module,l0 int32,l1 int32){b:=m.M
var p,a,q,r,s,c,d,e,f,g,h,i,t,j,u,k int32
var l,n,v,w,x,y,z int32
var o int64
p=m.G0
a=p-48
m.G0=a
q= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+40
r=Fn11538(m,q,8805266,a+16)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!= -1{goto b
}
c:m.G0=a+48
return
a:return
b:o= *(*int64)(unsafe.Add(b,uint32(a)+40))
c=0
if 18446744073709546503<=uint64(o-2380953){goto d
}
k=c
l=c
n=c
e: *(*int32)(unsafe.Add(b,uint32(a+36)))=l
*(*int32)(unsafe.Add(b,uint32(a+32)))=n
*(*int32)(unsafe.Add(b,uint32(a+28)))=k
v= *(*int32)(unsafe.Add(b,uint32(a)+32))
*(*int32)(unsafe.Add(b,uint32(a)))=v
w= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=w
x= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)+8))=x
y=Fn13852(m,0,8821570,a)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=262
*(*int32)(unsafe.Add(b,uint32(l1)))=y
goto c
d:d=2
e=base.I32_wrap_i64(o)<<(uint(d)%32)+823
f=65535
g=1461
h=base.I32_div_u_s(e&f,g)
i=(e-h*g)&f
t=base.I32_div_u_s(i,int32(120))
j=1
u=base.I32_rem_u_s(int32(uint32(i)>>(uint(d)%32)),int32(30))
k=u+j
l=h
n=t+j
goto e
}
func Fn1316(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,d,i,j,k,l,n,o,p int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
g=Fn11538(m,f,8635180,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
l= *_i32(a,uint32(d))
n= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(b)+24)
Fn15445(m,l,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b: *_i32(a,uint32(l1)+8)=3
m.G0=b+32
return
a:return
c:i= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=j
Fn13876(m,0,9202913,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn1331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,d,k,f,b,c,l,h,i int32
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
f= *_i32(a,uint32(d)+60)
if f!=0{goto c
}
*_i32(a,uint32(l1)+8)=1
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
func Fn1333(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,c,e,l,b,n,o,p,f,g,q,r,h,s int32
var t,u,v,w,d,x int32
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
m.G0=k-32
c=0
if l0==c{b=c
goto b
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto b
}
l= *_i32(a,uint32(e))
b=l
b:if b==0{goto g
}
o=int32(*_u8(a,uint32(l1)+8))
if o==1{goto c
}
p= *_i32(a,uint32(l1))
f=p+20
g=Fn15124(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g==0{goto c
}
Fn15129(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(b)+60)
if h!=0{goto h
}
d:u=Fn15578(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+60)=u
d=0
e:x=m.G0
m.G0=x+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{d= -1
goto e
}
a:return 0
c:Fn13880(m,8856294,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d= -1
goto e
h:s= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[s].(func(*base.Module,int32))(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
goto d
}
func Fn1336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,j,d,k,f,b,c,l,h,i int32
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
*_i32(a,uint32(l1)+8)=1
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
func Fn1409(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,d,i,j,k,l,n,o,p int32
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+28)=0
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
g=Fn11538(m,f,9511338,b+16)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d=c-16
i= *_i32(a,uint32(d))
if i==0{goto c
}
n= *_i32(a,uint32(b)+24)
o= *_i32(a,uint32(b)+28)
Fn1722(m,d,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+32
return
a:return
c:j= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=k
Fn13876(m,0,9202913,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn1720(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,k,l,f,n,g,o,p,d,h,q,b,c,r,i,j int32
var s,t,u,v int32
_=u
e= *_i32(a,uint32(l0)+4)
if e==0{goto e
}
l=int32(*_u8(a,uint32(e)+24))
if l&65535==2{goto f
}
f=27972584
g:n= *_i32(a,uint32(f))
g=n
h:o=Fn1721(m,l1,l2,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
d=0
if l0==d{b=d
goto c
}
h= *_i32(a,uint32(l0))
if h==0{b=d
goto c
}
q= *_i32(a,uint32(h))
b=q
c:c= *_i32(a,uint32(l0)+4)
if c==0{goto d
}
r= *_i32(a,uint32(c)+8)
i=r+1
if i==0{goto d
}
*_i32(a,uint32(c)+8)=i
d:j=Fn1715(m,c,b,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j==0{goto b
}
t= *_i32(a,uint32(l0)+4)
u=Fn1717(m,t,j,b,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:return
e:k= *(*int32)(unsafe.Add(a,_consts[3]))
g=k
goto h
f:f=27972648
goto g
a:return
}
func Fn1767(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,c,d,j,k,l,n,o,e,f,p,q,r int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
if l0!=0{goto e
}
f:r=m.G0
m.G0=r+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l0
g:c= *_i32(a,uint32(b)+24)
d= *_i32(a,uint32(b))
if d==0{goto b
}
j= *_i32(a,uint32(d)+8)
if j==0{goto b
}
Fn15401(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
a:if c!=0{b=c
goto g
}
goto f
b:l= *_i32(a,uint32(b)+4)
if l==5{goto a
}
n= *_i32(a,uint32(b)+12)
Fn1767(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
e= *_i32(a,uint32(b)+4)
if int32(1)<<(uint(e)%32)&214028!=0{goto h
}
f=0
i:if f!=0{goto a
}
p= *_i32(a,uint32(b)+44)
Fn1767(m,p)
a=m.M
q=m.ExcPending
if q==0{goto a
}
c:return
h:f=base.B2i32(uint32(e)<=17)
goto i
}
func Fn1809(m*base.Module,l0 int32){a:=m.M
var g,d,b,h,i,c,e,f,j,k,l,n,o,p,q int32
_=l
Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=l0-16
b= *_i32(a,uint32(d))
if b!=0{goto c
}
d:return
a:return
c:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+4)
c=i-1
*_i32(a,uint32(b)+4)=c
if c==0{goto e
}
f:if c==0{goto g
}
b:l=Fn446(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13313(m,l0-80)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0-24))
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:e= *_i32(a,uint32(b))
if e!=0{goto h
}
i:f= *_i32(a,uint32(b)+8)
if f!=0{goto j
}
k:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
h: *_i32(a,uint32(e))=0
goto i
j: *_i32(a,uint32(f))=0
goto k
g:Fn447(m,h)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn1840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var g,l,b,n,o,p,h,e,q,c,i,r,d,s,t,j int32
var u,v,w,x,y,z,f,A,B int32
var C,k int64
_=A
g=Fn15124(m,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn15558(m,l0,g,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
p= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b))
e=Fn15666(m,p,h,l4,32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e!=0{goto d
}
f= -1
e:C= *_i64(a,uint32(h)+120)
A=Fn15550(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f<0{goto f
}
k=C&4294967295
g:return k
a:return 0
c:Fn15129(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return-1
d:c=0
if l2==c{d=c
goto b
}
i= *_i32(a,uint32(l2))
if i==0{d=c
goto b
}
r= *_i32(a,uint32(i)+8)
d=r
b:if d!=0{goto h
}
j=0
i:u=Fn1845(m,e,b,l2,l3,c,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn15551(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn15681(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=u|w|y
goto e
h:s= *_i32(a,uint32(d)+4)
t= *_i32(a,uint32(s)+12)
j=t
goto i
f:k=base.I64_extend_i32_s(f)
goto g
}
func Fn1944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,e,b,k,g,h,c,d,l,i,j int32
f= *_i32(a,uint32(l0)+12)
if uint32(f)<=uint32(l1){goto a
}
e= *_i32(a,uint32(l0)+8)
if e!=f{goto b
}
c:k= *_i32(a,uint32(l0))
return k+l1<<5
a:return 0
d:if uint32(e)<=uint32(b){goto a
}
g= *_i32(a,uint32(l0))
h=5
c=g+b<<(uint(h)%32)
d=b
e:l=int32(*_u8(a,uint32(c+8)))
if l!=0{goto f
}
i=d
g:j=c+32
if uint32(j)<uint32(g+e<<(uint(h)%32)){c=j
d=i
goto e
}
goto a
b:b= *_i32(a,uint32(l0)+20)
if uint32(b)<=uint32(l1){goto d
}
goto c
f:if l1!=d{i=d+1
goto g
}
return c
}
func Fn2009(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b int32
var e,f,g,h,i,j,k,l int64
c=int32(*_u8(a,uint32(l0)+76))
if c==1{e= *_i64(a,uint32(l0)+48)
*(*int64)(unsafe.Add(a,_consts[4]))=e
f= *_i64(a,uint32(l0)+40)
*(*int64)(unsafe.Add(a,_consts[5]))=f
g= *_i64(a,uint32(l0)+32)
*(*int64)(unsafe.Add(a,_consts[6]))=g
h= *_i64(a,uint32(l0)+24)
*(*int64)(unsafe.Add(a,_consts[7]))=h
i= *_i64(a,uint32(l0)+16)
*(*int64)(unsafe.Add(a,_consts[8]))=i
j= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[9]))=j
k= *_i64(a,uint32(l0)+56)
*(*int64)(unsafe.Add(a,_consts[10]))=k
l= *_i64(a,uint32(l0)+64)
*(*int64)(unsafe.Add(a,_consts[11]))=l
d= *_i32(a,uint32(l0)+72)
*(*int32)(unsafe.Add(a,_consts[12]))=d
b=1263
}else{b=1262
}
return b
}
func Fn2078(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o int32
var c,p int64
d=m.G0
b=d-32
m.G0=b
*_i64(a,uint32(b)+24)=0
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
f=Fn11538(m,e,8805266,b+16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto b
}
c= *_i64(a,uint32(b)+24)
if c<0{goto c
}
j= *_i32(a,uint32(l0)+16)
Fn1922(m,j-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-8))
p= *_i64(a,uint32(b)+24)
Fn1924(m,n,p)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+32
return
a:return
c: *_u32(a,uint32(b))=uint32(c)
h= *(*int32)(unsafe.Add(a,_consts[13]))
Fn1920(m,h,8758513,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn2125(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,c,h,d,i,e,u,k,l,f,g,v,n int32
var o,b,w,x,j,y,p,z int32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s-8))
c= *_i32(a,uint32(t))
h= *_i32(a,uint32(c)+12)
d=h-1
if uint32(h)<=uint32(d){goto a
}
i= *_i32(a,uint32(c)+8)
if i!=h{goto f
}
g:u= *_i32(a,uint32(c))
b=u+d<<5
b:if b==0{goto h
}
c:if b==0{goto d
}
j= *_i32(a,uint32(b))
y= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=j
if p&65280==0{goto d
}
z= *_i32(a,uint32(j))
*_i32(a,uint32(j))=z+1
d:return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
i:return
a:b=0
goto b
j:if uint32(i)<=uint32(e){goto a
}
k= *_i32(a,uint32(c))
l=5
f=k+e<<(uint(l)%32)
g=e
k:v=int32(*_u8(a,uint32(f+8)))
if v!=0{goto l
}
n=g
m:o=f+32
if uint32(o)<uint32(k+i<<(uint(l)%32)){f=o
g=n
goto k
}
goto a
f:e= *_i32(a,uint32(c)+20)
if uint32(e)<=uint32(d){goto j
}
goto g
l:if d!=g{n=g+1
goto m
}
b=f
goto b
h:w= *(*int32)(unsafe.Add(a,_consts[14]))
Fn1920(m,w,8891695,0)
a=m.M
x=m.ExcPending
if x!=0{goto i
}
goto c
goto c
}
func Fn2188(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,d,i,j,k,l,b,c,n,e,o int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(h-80))
i= *_i32(a,uint32(d)+8)
if i==0{goto c
}
l= *_i32(a,uint32(d))
b=l
d:if b==0{goto a
}
c= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=c
if e&65280==0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
c:j= *(*int32)(unsafe.Add(a,_consts[14]))
Fn1920(m,j,8891695,0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
b=0
goto d
}
func Fn2339(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,k,l,d,e int32
var n int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8635180,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:j= *_i32(a,uint32(b)+8)
c= -252
d:k= *_i32(a,uint32(c)+uint32(_consts[15]))
l=Fn37990(m,k,j)
a=m.M
if l==0{goto e
}
d=c+12
if d!=0{c=d
goto d
}
e=2
f: *_i32(a,uint32(l1)+8)=e
goto c
e:n=int64(*_i32(a,uint32(c)+uint32(_consts[16])))
*_i64(a,uint32(l1))=n
e=4
goto f
}
func Fn2390(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,c,l,n,o,p,q,r,d int32
_=n
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
g= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+27
h=Fn11538(m,f,9140414,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(j))
c= *_i32(a,uint32(k-8))
if c==0{goto c
}
p=int32(*_u8(a,uint32(b)+27))
q=Fn2422(m,c,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto d
}
d=2
e: *_i32(a,uint32(l1)+8)=d
b:m.G0=b+32
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[18]))
n=Fn11970(m,l,9048492,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:d=3
goto e
}
func Fn2676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,h,i,f,j,c,k,l,g,n,b int32
if l2!=0{goto b
}
c:if l3!=0{goto d
}
e:if l4!=0{goto f
}
g:d= -6
if l0==0{b=d
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=d
goto a
}
if l1!=0{goto h
}
c=e
i:if l2!=0{goto j
}
k:if l3!=0{goto l
}
m:g=0
if l4==g{b=g
goto a
}
n= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l4))=n
b=g
a:return b
b: *_i32(a,uint32(l2))=0
goto c
d: *_i32(a,uint32(l3))=0
goto e
f: *_i32(a,uint32(l4))=0
goto g
h:h=e
i=l1
n:f= *_i32(a,uint32(h)+12)
if f==0{b=d
goto a
}
j=i-1
if j!=0{h=f
i=j
goto n
}
c=f
goto i
j:k= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=k
goto k
l:l= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l3))=l
goto m
}
func Fn2834(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,f,g,h,i,j,k,l int32
var c int64
d=m.G0
a=d-48
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
f= *(*int32)(unsafe.Add(b,_consts[19]))
*(*int32)(unsafe.Add(b,uint32(a)+20))=f
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+24))=a+32
g=Fn11538(m,e,8805101,a+16)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
c= *(*int64)(unsafe.Add(b,uint32(a)+32))
if 137438953408<=uint64(c){goto c
}
j= *(*int32)(unsafe.Add(b,uint32(a)+44))
k= *(*int32)(unsafe.Add(b,uint32(j)))
Fn14184(m,k-16,c)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
b:m.G0=a+48
return
a:return
c: *(*int64)(unsafe.Add(b,uint32(a)))=277025390591
Fn11511(m,2,9106312,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn2943(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+56)=5167115440072839076
*_i64(a,uint32(l0)+48)= -2662702644619276377
*_i64(a,uint32(l0)+40)= -8163818279084223215
*_i64(a,uint32(l0)+32)=7436329637833083697
*_i64(a,uint32(l0)+24)=1526699215303891257
*_i64(a,uint32(l0)+16)= -7973340178411365097
*_i64(a,uint32(l0)+8)=7105036623409894663
*_i64(a,uint32(l0))= -3766243637369397544
return
}
func Fn2947(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+56)=6620516959819538809
*_i64(a,uint32(l0)+48)=2270897969802886507
*_i64(a,uint32(l0)+40)= -7276294671716946913
*_i64(a,uint32(l0)+32)=5840696475078001361
*_i64(a,uint32(l0)+24)= -6534734903238641935
*_i64(a,uint32(l0)+16)=4354685564936845355
*_i64(a,uint32(l0)+8)= -4942790177534073029
*_i64(a,uint32(l0))=7640891576956012808
return
}
func Fn2948(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+56)=1060366662362279074
*_i64(a,uint32(l0)+48)=3098927326965381290
*_i64(a,uint32(l0)+40)= -4729309413028513390
*_i64(a,uint32(l0)+32)= -7626776825740460061
*_i64(a,uint32(l0)+24)= -7622211418569250115
*_i64(a,uint32(l0)+16)=2563595384472711505
*_i64(a,uint32(l0)+8)= -6965556091613846334
*_i64(a,uint32(l0))=2463787394917988140
return
}
func Fn2949(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+56)=1230299281376055969
*_i64(a,uint32(l0)+48)=4583966954114332360
*_i64(a,uint32(l0)+40)=8638871050018654530
*_i64(a,uint32(l0)+32)=1111592415079452072
*_i64(a,uint32(l0)+24)=7466358040605728719
*_i64(a,uint32(l0)+16)=2160240930085379202
*_i64(a,uint32(l0)+8)=8350123849800275158
*_i64(a,uint32(l0))= -8341449602262348382
return
}
func Fn3016(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,d,l,b,e,n,c,o,p,q,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
d= *(*int32)(unsafe.Add(a,_consts[20]))
if d!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[21]))
b=l+24
e=d<<5
e:n=int32(*_u8(a,uint32(b-16)))
if n!=0{goto f
}
g:f=32
g=e-f
if g!=0{b=b+f
e=g
goto e
}
goto d
f:c= *_i32(a,uint32(b))
o=int32(*_u8(a,uint32(c)+4))
if o&64==0{goto h
}
i:Fn11570(m,l1,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
goto i
}
func Fn3031(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,f,g,h,i,j,k,l,n,o,a int32
_,_,_,_=e,g,i,k
Fn13406(m,21323536,l1,l0)
b=m.ExcPending
if b!=0{goto a
}
c=Fn11119(m,9511182,21324724)
d=m.ExcPending
if d!=0{goto a
}
if c!= -1{goto b
}
a= -1
c:return a
a:return 0
b:e=Fn11939(m,9257369,10,8707918,1,l1)
f=m.ExcPending
if f!=0{goto a
}
g=Fn11939(m,9247308,13,8707918,1,l1)
h=m.ExcPending
if h!=0{goto a
}
i=Fn11936(m,9196266,24,1,1,l1)
j=m.ExcPending
if j!=0{goto a
}
k=Fn11936(m,9227013,35,2,1,l1)
l=m.ExcPending
if l!=0{goto a
}
Fn10983(m,8663311,16,2081)
n=m.ExcPending
if n!=0{goto a
}
Fn10982(m,8663311,16,2082)
o=m.ExcPending
if o!=0{goto a
}
a=0
goto c
}
func Fn3098(m*base.Module,l0 int32)int32{a:=m.M
var f,b,j,k,l,n,o,p,q,r,h,c,d,g,s,t int32
var u,e,v,i,w int32
if l0!=0{goto b
}
f=27981276
c:b= *_i32(a,uint32(f)+4)
if uint32(b)<=31{goto d
}
if uint32(b+128)<=8{goto e
}
if uint32(b-65536)<=34{goto f
}
if uint32(b-65792)<=32{goto g
}
if uint32(b-66048)<=13{goto h
}
if uint32(b-66304)<=21{goto i
}
if uint32(b-66560)<=8{goto j
}
if b&-2==66816{goto k
}
h=9160398
l:c=h
a:d=Fn37997(m,c)
a=m.M
g= *_i32(a,uint32(f))
if g!=0{goto m
}
e=Fn11462(m,(d+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto n
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
i=e+20
if d!=0{goto o
}
p:w=0
*_u8(a,uint32(d+i))=uint8(w)
return e
b:f=l0
goto c
d:j= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
c=j
goto a
e:k= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
c=k
goto a
f:l= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
c=l
goto a
g:n= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
c=n
goto a
h:o= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
c=o
goto a
i:p= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
c=p
goto a
j:q= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
c=q
goto a
k:r= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
h=r
goto l
m:s= *_i32(a,uint32(g)+16)
t=Fn13786(m,g+20,s,9614983,2,c,d)
a=m.M
u=m.ExcPending
if u==0{return t
}
n:return 0
o:base.MemoryCopy(m,i,c,d)
goto p
}
func Fn3115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,t,b,u,v,l,w,x,n,o,e,f,y,p,c,z int32
var d,g,A,i,j,q,h,r,B,C,D,s int32
k=0
t=m.G0
b=t-16
m.G0=b
if l2<k{goto d
}
u=Fn35525(m,l0,l2+1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
*_i32(a,uint32(l3))=l
*_i32(a,uint32(b)+12)=l
w= *_i32(a,uint32(l0)+12)
x=int32(*_u16(a,uint32(l0)+4))
if x&2!=0{goto e
}
n=w
f:o= -1
Fn35784(m,u,n,b+12,l1,l2,o,l3)
a=m.M
e= *_i32(a,uint32(b)+12)
if e<o{goto b
}
f=int32(*_u16(a,uint32(l0)+4))
if f&16==0{goto b
}
y= *_i32(a,uint32(l0)+12)
p=f&2
if p!=0{goto g
}
c=y
h:if e== -1{goto i
}
if e<c{goto j
}
q=c
k:h=q
l:if h<=1023{goto m
}
*_i32(a,uint32(l0)+8)=h
r=f| -32
n:B=r&65519
*_u16(a,uint32(l0)+4)=uint16(B)
b:C= *_i32(a,uint32(l3))
if C<=0{s=k
goto o
}
p:Fn35503(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
s= -1
o:m.G0=b+16
return s
d: *_i32(a,uint32(l3))=15
goto p
a:return 0
e:n=29
goto f
g:c=29
goto h
i:z= *_i32(a,uint32(l0)+16)
if p!=0{goto q
}
d=z
r:if c<=0{j=d
goto c
}
g=d
s:A=int32(*_u16(a,uint32(g)))
if A==0{j=g
goto c
}
i=g+2
if uint32(i)<uint32(d+c<<1){g=i
goto s
}
j=i
c:h=(j-d)>>1
goto l
q:d=l0+6
goto r
j:q=e
goto k
m:r=f&31|h<<5
goto n
}
func Fn3153(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,k,c,l,b,d,n,o,e,p,q int32
var r int64
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
Fn3096(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
Fn3096(m,c-16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b= *_i32(a,uint32(c-8))
if b==0{goto e
}
o= *_i32(a,uint32(b)+64)
e= *_i32(a,uint32(o)+12)
if e!=0{goto f
}
r= *_i64(a,uint32(b)+72)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=r
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:d=0
Fn13876(m,d,8641336,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:m.T0[e].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn3179(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,p,e,q,f,b,r,s,g,h,t,i,j,k,l int32
var u,n,v,w,x,o int32
c=0
d=1
p= *_i32(a,uint32(l1)+28)
if p!=d{goto c
}
f= *_i32(a,uint32(l1)+16)
b=l1+48
r=int32(*_u8(a,uint32(l1)+56))
if r==6{goto d
}
g=1
h=Fn11520(m,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{n=h
goto b
}
i=9
j=b
k=g
l=4
e:Fn11503(m,i,k,0,l,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:Fn3105(m,f-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn3180(m,f-56,l0,n+20)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
o=2
g: *_i32(a,uint32(l2)+8)=o
return
c:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{i=d
j=c
k=c
l=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
n=s
goto b
f:o=3
goto g
}
func Fn3320(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,k,l,b,n,o,c,p,q,d,r,e,s int32
var f,t,u int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[30]))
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
Fn13876(m,f,8684699,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+12)
d=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d!=0{*_i32(a,uint32(b-8))=d
goto b
}
e=0
Fn13876(m,e,8684670,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,c,i,j,d,k,l,n,e,o,p,q,r,s int32
var t,f int32
var u int64
_=s
g=m.G0
b=g-80
m.G0=b
if 0<l1{goto c
}
c=b+8
i=Fn166(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d= *_i32(a,uint32(i))
*_i32(a,uint32(c))=d
if d==0{goto d
}
k=Fn37997(m,d)
a=m.M
*_i32(a,uint32(c)+4)=k
e:u= *_i64(a,uint32(c))
*_i64(a,uint32(b))=u
Fn35523(m,b+16,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+20))
e=n&1
if e!=0{goto f
}
p=Fn33567(m,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn31676(m,l0,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=Fn35521(m,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=base.B2i32(e==0)
g:m.G0=b+80
return f
c:Fn3101(m,l1,8897031)
a=m.M
h=m.ExcPending
if h==0{f=0
goto g
}
a:return 0
d: *_i32(a,uint32(c)+4)=0
goto e
f:Fn3101(m,1,9551156)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn3417(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,d,b,i,j,k,e,l,n,o,p,f,q,r,g int32
c=0
h=m.G0
d=16
b=h-d
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+12)=c
k= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto b
}
e=c
c:l=Fn11539(m,i,e,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
b:e=l0+d
goto c
a:return
d:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
f=Fn3098(m,p-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1))=f
r= *_i32(a,uint32(f)+4)
if r&64!=0{goto f
}
g=262
g: *_i32(a,uint32(l1)+8)=g
goto e
f:g=6
goto g
}
func Fn3481(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,d,n,o,f,p,q,g,r,c,e,h,s int32
var t,u,v,i int32
var w,x int64
j= *_i32(a,uint32(l0)+112)
k=Fn35788(m,j,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
i= -1
*_i32(a,uint32(l0)+116)=i
return i
a:return 0
b:b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(b)+40)
n= *_i32(a,uint32(b)+44)
if d<n{goto c
}
d:p=Fn35795(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(l0)+112)
r= *_i32(a,uint32(g)+40)
c=g
e=r
h=p
e: *_i32(a,uint32(l0)+116)=h
s= *_i32(a,uint32(c)+28)
if e<=s{goto f
}
t= *_i32(a,uint32(c)+52)
u= *_i32(a,uint32(t)+40)
x=m.T0[u].(func(*base.Module,int32)int64)(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return base.I32_wrap_i64(x)
c:o= *_i32(a,uint32(b)+48)
f=int32(*_u16(a,uint32(o+d<<1)))
if uint32(f)<=55295{c=b
e=d
h=f
goto e
}
goto d
f:w= *_i64(a,uint32(c)+32)
return base.I32_wrap_i64(w+base.I64_extend_i32_u(e))
}
func Fn3553(m*base.Module,l0 int32)int32{a:=m.M
var g,b,e,h,c,i,j,k,d,l,n,o,p,f,q,r int32
var s int32
g=m.G0
b=g-16
m.G0=b
e=l0+96
h=int32(*_u8(a,uint32(l0)+104))
if h!=0{goto b
}
*_i32(a,uint32(b)+12)=0
c= *_i32(a,uint32(l0)+80)
i= *_i32(a,uint32(c)+8)
j= *_i32(a,uint32(l0)+120)
k= *_i32(a,uint32(c)+12)
d=Fn35653(m,i,j,k,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+12)=d
n= *_i32(a,uint32(b)+12)
if n<=0{goto c
}
*_i32(a,uint32(l0)+104)=0
b:m.G0=b+16
return e
a:return 0
c:o=int32(*_u8(a,uint32(l0)+84))
if o==1{goto d
}
e:Fn3558(m,e,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:if d==0{goto f
}
p= *_i32(a,uint32(d))
f=p
g:q=Fn11471(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+112)=q
goto e
f:f=0
goto g
}
func Fn3678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p int32
_,_,_,_,_,_=d,f,h,j,l,o
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b)+12)=l1
if 0<=l1{goto c
}
d:if 0<=l2{goto e
}
f:if 0<=l3{goto g
}
b:m.G0=b+16
return
c:d=Fn35998(m,l0,3,l4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35999(m,l0,3,b+12)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return
e:h=Fn35998(m,l0,4,l5)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35999(m,l0,4,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto f
g:l=Fn35998(m,l0,2,l6)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35999(m,l0,2,b+4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn3707(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,c,d,l,n,o int32
var p int64
_=n
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
g= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=b+8
h=Fn11538(m,f,9242667,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(j))
c= *_i32(a,uint32(k-24))
if c==0{goto c
}
n=Fn35998(m,c,49,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int64(*_i32(a,uint32(b)+12))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=p
b:m.G0=b+16
return
a:return
c:d=0
Fn13876(m,d,9048938,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn3744(m*base.Module,l0 int32)int32{a:=m.M
var h,b,k,l,n,i,o,d,p,q,e,j,f,g,c int32
h=0
b= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(k){goto b
}
if 4294967167<uint32(b){c=h
goto a
}
n= *_i32(a,uint32(l0))
i=b+128
o= *_i32(a,uint32(l0)+12)
d=Fn4328(m,n,i*o<<2)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if d==0{c=h
goto a
}
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=d
q= *_i32(a,uint32(l0)+8)
e=q
j=d
d: *_i32(a,uint32(l0)+8)=e+1
f= *_i32(a,uint32(l0)+12)
g=j+f*e
if f==0{c=g
goto a
}
base.MemoryFill(m,g,int32(0),f)
c=g
a:return c
b:l= *_i32(a,uint32(l0))
e=b
j=l
goto d
c:return 0
}
func Fn3822(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,j,k,d,l,n,o,p,q,r,s,e,t int32
var c,f,u,v,w int32
_=p
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(h)+4)
b=Fn3779(m,i,12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto c
}
d=Fn3862(m,l0,l1,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+164)=d
if d!=0{goto d
}
r= *_i32(a,uint32(g)+4)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(s)+28)=b
*_i32(a,uint32(b)+8)=0
b:e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(e))=0
t= *_i32(a,uint32(l0)+164)
if t!=0{goto e
}
w= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(w)+4)=2682
return 1
a:return 0
c:k=0
*_u8(a,uint32(l0)+160)=uint8(k)
*_i32(a,uint32(l0)+164)=2
goto b
d:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n)+4)
p=Fn3782(m,o,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e: *_i32(a,uint32(e)+4)=0
c= *_i32(a,uint32(l0)+20)
f=1
*_u8(a,uint32(c)+51)=uint8(f)
u= *_i32(a,uint32(c)+28)
v= *_i32(a,uint32(u))
*_i32(a,uint32(c)+4)=v
return f
}
func Fn4227(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,d,g,b,i,e,h,j,k int32
f= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+68)
if uint32(f)<uint32(c+1){goto a
}
e=c
b:h=10
*_u8(a,uint32(e))=uint8(h)
*_i32(a,uint32(l0)+68)=e+1
j=int32(*_u8(a,uint32(l1)))
k= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=k
return l1+base.B2i32(j==h)
c: *_i32(a,uint32(l0)+124)=2
return l2
a:d= *_i32(a,uint32(l0)+64)
g=f-d+4097
b=Fn4328(m,d,g)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto c
}
*_i32(a,uint32(l0)+72)=b+g
e=b+(c-d)
goto b
d:return 0
}
func Fn4287(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,k,g,h,i,j,l int32
d= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(d)+8)
if c==0{goto a
}
e= *_i32(a,uint32(d))
b=0
f=c
b:k= *_i32(a,uint32(b+(e+c<<2)-4))
if l1!=k{goto c
}
h=0-b
if h!=0{goto d
}
e:j= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+8)=l-1
a:return
c:g=f-1
if g!=0{b=b-4
f=g
goto b
}
goto a
d:i=e+c<<2+b
base.MemoryCopy(m,i-4,i,h)
goto e
}
func Fn4319(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,b,f,k,g,h,i,j,l int32
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d)+8)
if c==0{goto a
}
e= *_i32(a,uint32(d))
b=0
f=c
b:k= *_i32(a,uint32(b+(e+c<<2)-4))
if l1!=k{goto c
}
h=0-b
if h!=0{goto d
}
e:j= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+8)=l-1
a:return
c:g=f-1
if g!=0{b=b-4
f=g
goto b
}
goto a
d:i=e+c<<2+b
base.MemoryCopy(m,i-4,i,h)
goto e
}
func Fn4325(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,o,e,f,b,p,q,h,i,c,j,k,l,n int32
g= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(g)+8)
if d!=0{goto c
}
a:c=0
if l2==c{n=c
goto d
}
j=c
k=c
e: *_i32(a,uint32(l2))=j
l=k
f:n=l
d:return n
c:o= *_i32(a,uint32(g))
e=o+d<<2-4
f=1-d
g:b= *_i32(a,uint32(e))
p= *_i32(a,uint32(b)+4)
if p!=l1{goto b
}
q= *_i32(a,uint32(b)+12)
if q!=2{goto b
}
if l2==0{l=b
goto f
}
j=0-f
k=b
goto e
b:h=1
i=f+h
if i!=h{e=e-4
f=i
goto g
}
goto a
goto a
}
func Fn4365(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,b,n,o,c,p,q int32
d= *_i32(a,uint32(l1)+52)
if d!=0{goto a
}
b:h=int32(*_u8(a,uint32(l0)+64))
*_u8(a,uint32(l1)+64)=uint8(h)
i= *_i32(a,uint32(l0)+52)
if i!=0{goto c
}
d:return 0
a:e= *_i32(a,uint32(l1)+84)
Fn3790(m,l1+52,e)
a=m.M
f=m.ExcPending
if f==0{g=0
*_u8(a,uint32(l1)+64)=uint8(g)
*_i64(a,uint32(l1)+56)=0
goto b
}
e:return 0
c:j= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+60)=j
k= *_i32(a,uint32(l1)+84)
l= *_i32(a,uint32(l0)+56)
b=Fn3779(m,k,l+1)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
*_i32(a,uint32(l1)+52)=b
if b==0{goto f
}
o= *_i32(a,uint32(l0)+56)
c=o+1
if c!=0{goto g
}
h:q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+56)=q
goto d
f:return 2
g:p= *_i32(a,uint32(l0)+52)
base.MemoryCopy(m,b,p,c)
goto h
}
func Fn4394(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,b,c,j,k,l,n,o,p int32
var q int64
_=n
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[34]))=g
h= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[36]))=h
q= *(*int64)(unsafe.Add(a,_consts[37]))
*(*int64)(unsafe.Add(a,_consts[38]))=q
*(*int32)(unsafe.Add(a,_consts[39]))=0
Fn4395(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[40]))
if b!=0{goto d
}
b:k= *(*int32)(unsafe.Add(a,_consts[33]))
l= *(*int32)(unsafe.Add(a,_consts[41]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=m.G0
m.G0=p+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=0
Fn13253(m,b+16,c,3321,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn4498(m*base.Module,l0 int32)int32{a:=m.M
var f,v,j,g,w,b,k,o,l,c,d,n,x,y,p,q int32
var r,h,i,z,A,B,C,s,D,t,u,E,e int32
f= -1
if l0==0{e=f
goto a
}
v=int32(*_u8(a,uint32(l0)))
if v==0{e=f
goto a
}
j=22570104
g=22569872
e:w=int32(*_u8(a,uint32(j)))
if w!=0{goto f
}
g:t= *_i32(a,uint32(g)+8)
if t!=0{j=t
g=g+8
goto e
}
e=f
a:return e
h:u= *_i32(a,uint32(g)+4)
if u==0{e=f
goto a
}
E= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(E))=u
e=0
goto a
f:b=j
i:k=0
o=int32(*_u8(a,uint32(b)))
if o==k{h=l0
i=k
goto b
}
l=b+1
c=l0
d=o
j:n=int32(*_u8(a,uint32(c)))
if n==0{goto k
}
if d==n{goto c
}
x=Fn37838(m,d)
a=m.M
y=Fn37838(m,n)
a=m.M
if x==y{goto c
}
h=c
i=d
b:z=Fn37838(m,i)
a=m.M
A=int32(*_u8(a,uint32(h)))
B=Fn37838(m,A)
a=m.M
if z-B==0{goto h
}
C=Fn37997(m,b)
a=m.M
s=C+b+1
D=int32(*_u8(a,uint32(s)))
if D!=0{b=s
goto i
}
goto g
d:h=q
i=k
goto b
k:h=c
i=d
goto b
c:p=1
q=c+p
r=int32(*_u8(a,uint32(l)))
if r!=0{l=l+p
c=q
d=r
goto j
}
goto d
goto d
}
func Fn4523(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,g,h,k,l,d,e,f,b int32
c= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
j=c+i
if i==0{goto b
}
if l3==0{goto c
}
g=l2
h=c
d:k=int32(*_i8(a,uint32(h)))
if k<0{goto e
}
l=k&255
f: *_i32(a,uint32(g))=l
d=g+4
e=h+1
if uint32(j)<=uint32(e){f=d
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
*_i32(a,uint32(l1))=j-b
return(f-l2)>>2
b:f=l2
b=c
goto a
c:f=l2
b=c
goto a
e:l= -1
goto f
}
func Fn4558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,n,d,e,f,g,h,i,b,o,j,k,p,q,r,s int32
var l int32
c= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l1))
if uint32(c-n)<uint32(l3){goto a
}
l=0
b:return l
a:d= *_i32(a,uint32(l0)+24)
e=1
f=c-d-20
g=int32(uint32(f)>>(uint(e)%32))
if uint32(l3)<uint32(g){goto c
}
h=l3
d:i=h+f
b=Fn11479(m,d,e,i,21)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
if b!=0{goto f
}
r= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=r
s= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+4)=s
l= -1
goto b
c:h=g
goto d
e:return 0
f:j=20
k=b+j
p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1))=k+(p-q)-j
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l2))=i+k
return 0
}
func Fn4921(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c,f,g,h,i,j int32
var k int64
d=m.G0
b=d-16
m.G0=b
e=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
*_u8(a,uint32(b)+15)=uint8(e)
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
g=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
h=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
i=Fn11538(m,f,9136266,b)
a=m.M
j=m.ExcPending
if j!=0{return
}
if i!= -1{k=int64(*_u8(a,uint32(b)+15))
*_u8(a,uint32(c-7))=uint8(h)
*_u8(a,uint32(c-8))=uint8(g)
*_i64(a,uint32(c-16))=k
}else{}
m.G0=b+16
return
}
func Fn5099(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,d,c,j,k,l,n,e,f int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d-8))
if c==0{goto b
}
j= *_i32(a,uint32(c)+8)
if uint32(j)<=1{goto d
}
e= *_i32(a,uint32(c))
if e==0{goto b
}
f= *_i32(a,uint32(e)+36)
if f==0{goto b
}
*_i32(a,uint32(c))=f
*_i32(a,uint32(l1)+8)=3
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
e:return
b: *_i32(a,uint32(l1)+8)=2
goto a
d:k= *_i32(a,uint32(d)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l
Fn13876(m,0,9022407,b)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
goto a
goto a
}
func Fn5130(m*base.Module,l0 int32)int32{a:=m.M
var d,v,e,w,l,f,b,x,n,y,i,j,o,p,q,g int32
var r,h,s,z,k,t,A,B,C,u,D,c int32
d=0
v=m.G0
e=v-16
m.G0=e
w=int32(*_u8(a,uint32(l0)+8))
if w!=8{c=d
goto a
}
l= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[45]))
if f!=b{goto c
}
k=l
d:t= *_i32(a,uint32(k-8))
if t==0{goto e
}
u= *_i32(a,uint32(t))
if u==0{c=d
goto a
}
D= *_i32(a,uint32(u))
c=D
a:m.G0=e+16
return c
c:x=int32(*_u8(a,uint32(b)+16))
if x&1!=0{goto f
}
q=f
g:g= *_i32(a,uint32(q)+8)
r=base.B2i32(g==b)
if g==b{h=r
goto b
}
if g!=0{q=g
goto g
}
h=r
b:s=h
h:if s==0{c=d
goto a
}
z= *_i32(a,uint32(l0))
k=z
goto d
f:n= *_i32(a,uint32(f)+312)
if n==0{goto i
}
y= *_i32(a,uint32(f)+328)
i=y
j=n-1
j:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{h=p
goto b
}
if j!=0{i=i+4
j=j-1
goto j
}
h=p
goto b
i:s=0
goto h
e:A= *_i32(a,uint32(k)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(e))=B
Fn13876(m,0,9048228,e)
a=m.M
C=m.ExcPending
if C==0{c=d
goto a
}
return 0
}
func Fn5439(m*base.Module,l0 int32)int32{a:=m.M
var j,u,c,v,w,d,b,x,k,y,h,i,l,n,o,e int32
var p,f,q,z,r,s,A,t,B,C,D,g int32
j=0
u=m.G0
c=u-16
m.G0=c
v=int32(*_u8(a,uint32(l0)+8))
if v!=8{g=j
goto a
}
w= *_i32(a,uint32(l0))
d= *_i32(a,uint32(w)+16)
b= *(*int32)(unsafe.Add(a,_consts[46]))
if d!=b{goto c
}
d:z= *_i32(a,uint32(l0))
r= *_i32(a,uint32(z-8))
s= *_i32(a,uint32(r)+60)
if s!=23284448{goto e
}
C= *_i32(a,uint32(r)+4)
D= *_i32(a,uint32(C))
g=D
a:m.G0=c+16
return g
c:x=int32(*_u8(a,uint32(b)+16))
if x&1!=0{goto f
}
o=d
g:e= *_i32(a,uint32(o)+8)
p=base.B2i32(e==b)
if e==b{f=p
goto b
}
if e!=0{o=e
goto g
}
f=p
b:q=f
h:if q==0{g=j
goto a
}
goto d
f:k= *_i32(a,uint32(d)+312)
if k==0{goto i
}
y= *_i32(a,uint32(d)+328)
h=y
i=k-1
j:l= *_i32(a,uint32(h))
n=base.B2i32(l==b)
if l==b{f=n
goto b
}
if i!=0{h=h+4
i=i-1
goto j
}
f=n
goto b
i:q=0
goto h
e:A= *_i32(a,uint32(s))
*_i32(a,uint32(c))=A
t=0
Fn10898(m,t,2,8611372,c)
a=m.M
B=m.ExcPending
if B==0{g=t
goto a
}
return 0
}
func Fn5580(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,c,j,k,l,n,d,o,p,q int32
_=p
e=m.G0
b=e-32
m.G0=b
if l0==0{goto b
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if f&1!=0{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{goto c
}
d:c=Fn5583(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if k==1{goto e
}
f: *_i32(a,uint32(b)+16)=c
n= *_i32(a,uint32(c)+4)
if n&64!=0{goto g
}
d=262
h: *_i32(a,uint32(b)+24)=d
o= *_i32(a,uint32(l0)+8)
p=Fn13301(m,o,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+32
return
c:h=Fn13254(m)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+8)=h
goto d
}
a:return
e: *_i32(a,uint32(b))=c
Fn10898(m,0,8,9204975,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto f
g:d=6
goto h
}
func Fn5689(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var j,c,k,e,l,n,b,o,p,f,g,h,i,q,r,s int32
var d int32
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0))
e=k+20
if l2&1024!=0{goto c
}
b=Fn36649(m,l1,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto d
}
p= *_i32(a,uint32(b)+28)
f=p
e:if f==1{goto f
}
if b==0{goto g
}
g= *_i32(a,uint32(b)+128)
if g!=0{goto h
}
h=9844351
i:i=h
j: *_i32(a,uint32(c))=i
Fn10898(m,0,2,8635152,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn36628(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
k:d=0
b:m.G0=c+16
return d
f:Fn36628(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=1
goto b
c:l=Fn36635(m,l1,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto k
}
d=1
goto b
a:return 0
d:f=7
goto e
g:i=9844351
goto j
h:h=g
goto i
}
func Fn5717(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[50]))
Fn5718(m,l,n,0,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5719(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[51]))
Fn5718(m,l,n,1,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5720(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[52]))
Fn5718(m,l,n,2,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5721(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[53]))
Fn5718(m,l,n,3,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[53]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5722(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[54]))
Fn5718(m,l,n,4,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5723(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[55]))
Fn5718(m,l,n,5,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[55]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5724(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[56]))
Fn5718(m,l,n,6,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5725(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[57]))
Fn5718(m,l,n,7,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5726(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[58]))
Fn5718(m,l,n,8,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5727(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[59]))
Fn5718(m,l,n,9,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5728(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[60]))
Fn5718(m,l,n,10,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5729(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[61]))
Fn5718(m,l,n,11,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[61]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5730(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[62]))
Fn5718(m,l,n,15,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5731(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[63]))
Fn5718(m,l,n,13,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[63]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5734(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[64]))
Fn5718(m,l,n,16,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[64]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5735(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if f==0{goto d
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8696614,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
o= *(*int32)(unsafe.Add(a,_consts[65]))
Fn5718(m,l,n,17,o,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn5827(m*base.Module,l0 int32){a:=m.M
var f,c,b,d,g,e,h,i,j,k int32
var l int64
f=m.G0
c=f-16
m.G0=c
b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e:i=int32(*_u8(a,uint32(l0)+8))
if i!=0{goto f
}
b:m.G0=c+16
return
d:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
g= *_i32(a,uint32(b))
e=g-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto g
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a: *_i32(a,uint32(l0)+16)=0
goto e
g:Fn38023(m,b)
a=m.M
goto a
c:return
f:j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(c)+8)=j
l= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=l
Fn13803(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
goto b
goto b
}
func Fn5887(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,e,j,k,l,n,f,b,o,p,q,r,c int32
g=int32(*_u8(a,uint32(l0)+269))
if g&1!=0{goto c
}
d=l0+220
d:e= *_i32(a,uint32(d))
if e!=0{c=e
goto a
}
j= *_i32(a,uint32(l0))
k=Fn10881(m,j+20)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{c=0
goto a
}
n= *_i32(a,uint32(l0))
f=0
b=Fn11241(m,n+20,9137603,18,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=int32(*_u8(a,uint32(l0)+269))
if p&1==0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[66]))
r= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(q+r*12))=b
c=b
a:return c
c:h= *(*int32)(unsafe.Add(a,_consts[66]))
i= *_i32(a,uint32(l0)+264)
d=h+i*12
goto d
b:return 0
e: *_i32(a,uint32(l0)+220)=b
return b
}
func Fn5956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,d,h,i,e,j,k,f,l,n,o,p int32
var q,r int64
_,_,_=j,l,o
g=m.G0
b=g-16
m.G0=b
c=8
b:d=Fn5988(m,l0+c,4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=d
i= *_i32(a,uint32(d)+4)
if i&64!=0{goto c
}
e=262
d: *_i32(a,uint32(b)+8)=e
j=Fn13301(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=c+4
if f!=2504{c=f
goto b
}
*_i32(a,uint32(b)+8)=4
q=int64(*_u32(a,uint32(l0)))
*_i64(a,uint32(b))=q
l=Fn13301(m,l1,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=4
r=int64(*_u32(a,uint32(l0)+4))
*_i64(a,uint32(b))=r
o=Fn13301(m,l1,b)
a=m.M
p=m.ExcPending
if p==0{m.G0=b+16
return 1
}
a:return 0
c:e=6
goto d
}
func Fn5964(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b int32
var d,r,c,h,i,e,j,k,l,n,o,p,f,s,g int64
q=m.G0
b=q-16
m.G0=b
d= *_i64(a,uint32(l1))
r= *_i64(a,uint32(l1)+8)
c=32
h=1132846948
i=int64(uint64(d)>>(uint(c)%64))
e=4294967295
j=2681009733
k=d&e
l=j*k
n=int64(uint64(l)>>(uint(c)%64))+j*i
o=k*h+n&e
*_i64(a,uint32(b)+8)=d*2549297995355413924+r*4865540595714422341+h*i+int64(uint64(n)>>(uint(c)%64))+int64(uint64(o)>>(uint(c)%64))
*_i64(a,uint32(b))=l&e|o<<(uint(c)%64)
*_i64(a,uint32(l0)+8)=8
p= *_i64(a,uint32(b))
f=p+1442695040888963407
*_i64(a,uint32(l1))=f
s= *_i64(a,uint32(b)+8)
g=s+base.I64_extend_i32_u(base.B2i32(uint64(f)<uint64(p)))+6364136223846793005
*_i64(a,uint32(l1)+8)=g
*_i64(a,uint32(l0))=base.I64_rotr(g^f,int64(uint64(g)>>58))
m.G0=b+16
return
}
func Fn5966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,h,i,d,j,k,e,l,n,f,o,p int32
var q,r int64
_,_=j,o
g=m.G0
b=g-32
m.G0=b
q= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=q
c=Fn5988(m,b+24,8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=c
i= *_i32(a,uint32(c)+4)
if i&64!=0{goto b
}
d=262
c: *_i32(a,uint32(b)+16)=d
j=Fn13301(m,l1,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
r= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+24)=r
e=Fn5988(m,b+24,8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=e
n= *_i32(a,uint32(e)+4)
if n&64!=0{goto d
}
f=262
e: *_i32(a,uint32(b)+16)=f
o=Fn13301(m,l1,b+8)
a=m.M
p=m.ExcPending
if p==0{m.G0=b+32
return 1
}
a:return 0
b:d=6
goto c
d:f=6
goto e
}
func Fn5985(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,c,n,b,o,d,e,f,g,h,i,p,q int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
c= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(c)+292)
b=m.T0[n].(func(*base.Module,int32)int32)(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=8
e= *_i32(a,uint32(l0-d))
*_i32(a,uint32(b-d))=e
f= *_i32(a,uint32(l0-4))
if f!=0{goto c
}
d:Fn13604(m,b,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=m.G0
m.G0=q+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:g=b-4
h= *_i32(a,uint32(g))
i= *_i32(a,uint32(e))
if i!=0{goto e
}
f: *_i32(a,uint32(g))=h
goto d
e:base.MemoryCopy(m,h,f,i)
goto f
}
func Fn5988(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,n,c,f,d,g,h,o,p,i,j,k,l,q int32
e=0
b=Fn11465(m,l1,2,24)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
*_i32(a,uint32(b)+16)=l1<<1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if l1!=0{c=l0
f=l1
d=e
for{g=b+d
h=int32(*_u8(a,uint32(c)))
o=int32(*_u8(a,uint32(h&15)+uint32(_consts[67])))
*_u8(a,uint32(g+21))=uint8(o)
p=int32(*_u8(a,uint32(int32(uint32(h)>>4))+uint32(_consts[67])))
*_u8(a,uint32(g+20))=uint8(p)
i=1
j=d+2
k=f-i
if k!=0{c=c+i
f=k
d=j
continue
}
break
break
}
l=j
}else{l=e
}
q=0
*_u8(a,uint32(b+l)+20)=uint8(q)
return b
}
func Fn6012(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p,q,r int32
var s int64
_=q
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
i= *_i32(a,uint32(c-12))
j= *_i32(a,uint32(c-16))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[68]))
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
if 9<=uint32(o){goto e
}
*_i32(a,uint32(l1)+8)=4
s= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=int64(uint64(s)>>1)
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
e:p= *(*int32)(unsafe.Add(a,_consts[69]))
q=Fn11970(m,p,8482053,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
goto a
}
func Fn6354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,c int32
d=m.G0
a=d-48
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+24))=a+36
*(*int32)(unsafe.Add(b,uint32(a)+20))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+44
f=Fn11538(m,e,8391577,a+16)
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
i= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+36))
*(*int32)(unsafe.Add(b,uint32(a)+8))=j
k=Fn6514(m,l1,l5,l3,l2,8437987,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=k
c=0
goto c
}
func Fn6363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,c int32
var l float64
d=m.G0
a=d-48
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+24))=a+32
*(*int32)(unsafe.Add(b,uint32(a)+20))=a+40
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+44
f=Fn11538(m,e,8997911,a+16)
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
i= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
l= *(*float64)(unsafe.Add(b,uint32(a)+32))
*(*float64)(unsafe.Add(b,uint32(a)+8))=l
j=Fn6514(m,l1,l5,l3,l2,8866463,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=j
c=0
goto c
}
func Fn6525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,an,p,G,g,ao,H,q,c,b,r,h,ap,I,f,J int32
var d,aq,K,L,i,N,s,t,ar,as,O,j,P,at,u,Q int32
var R,S,T,v,au,U,av,V,k,W,w,x,aw,ax,X,l int32
var Y,ay,y,Z,aa,ab,ac,z,az,ad,aA,ae,af,A,ag,B int32
var C,aB,ah,n,ai,aj,D,aC,aD,E,ak,al,F,aE,am,aF int32
var e,aG,aH,aI int32
o= *_i32(a,uint32(l3)+136)
if o==0{goto g
}
an= *_i32(a,uint32(o)+16)
p=an+l2
G=1
g=Fn11470(m,p+G,G)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
H= *_i32(a,uint32(l3)+136)
q= *_i32(a,uint32(H)+16)
if q!=0{goto h
}
i:if l2==0{c=g
b=p
goto d
}
base.MemoryCopy(m,q+g,l1,l2)
c=g
b=p
d:if l4!=0{goto j
}
k:Fn6484(m,l0,c,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
if o!=0{goto l
}
e:return
g:c=l1
b=l2
goto d
c:return
h:base.MemoryCopy(m,g,H+20,q)
goto i
j:r=0
if b<=r{f=r
goto f
}
h=r
m:ap=int32(*_u8(a,uint32(c+h)))
if ap==123{f=h
goto f
}
I=h+1
if b!=I{h=I
goto m
}
n:if b<=0{goto o
}
L=0
if b!=1{goto p
}
T=c
v=L
q:au=int32(*_u8(a,uint32(T)))
U=8
av=int32(*_u16(a,uint32((au^int32(uint32(v&65280)>>(uint(U)%32)))<<1)+uint32(_consts[70])))
e=av^v<<(uint(U)%32)
a:aG=e&16383
*_u16(a,uint32(l4))=uint16(aG)
goto k
r:if d<=0{goto s
}
ae=c+f
af=0
if d!=1{goto t
}
al=ae
F=af
u:aE=int32(*_u8(a,uint32(al)+1))
am=8
aF=int32(*_u16(a,uint32((aE^int32(uint32(F&65280)>>(uint(am)%32)))<<1)+uint32(_consts[70])))
e=aF^F<<(uint(am)%32)
goto a
b:if b<=0{goto v
}
V=0
if b!=1{goto w
}
ac=c
z=V
x:az=int32(*_u8(a,uint32(ac)))
ad=8
aA=int32(*_u16(a,uint32((az^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[70])))
e=aA^z<<(uint(ad)%32)
goto a
y:if f^-1+b==d{goto b
}
if d!=0{goto r
}
goto b
f:if b==f{goto n
}
J=f+1
if b<=J{goto b
}
d=0
z:aq=int32(*_u8(a,uint32(d+(c+J))))
if aq==125{goto y
}
K=d+1
if f^-1+b!=K{d=K
goto z
}
goto b
o:e=0
goto a
p:i=c
N=b&2147483646
s=L
A:t=1
ar=int32(*_u8(a,uint32(i+t)))
as=int32(*_u8(a,uint32(i)))
O=65280
j=8
P=int32(*_u16(a,uint32((as^int32(uint32(s&O)>>(uint(j)%32)))<<(uint(t)%32))+uint32(_consts[70])))
at=int32(*_u16(a,uint32((ar^int32(uint32((P^s<<(uint(j)%32))&O)>>(uint(j)%32)))<<(uint(t)%32))+uint32(_consts[70])))
u=at^P<<(uint(j)%32)
Q=2
R=i+Q
S=N-Q
if S!=0{i=R
N=S
s=u
goto A
}
if b&1==0{e=u
goto a
}
T=R
v=u
goto q
v:e=0
goto a
w:k=c
W=b&2147483646
w=V
B:x=1
aw=int32(*_u8(a,uint32(k+x)))
ax=int32(*_u8(a,uint32(k)))
X=65280
l=8
Y=int32(*_u16(a,uint32((ax^int32(uint32(w&X)>>(uint(l)%32)))<<(uint(x)%32))+uint32(_consts[70])))
ay=int32(*_u16(a,uint32((aw^int32(uint32((Y^w<<(uint(l)%32))&X)>>(uint(l)%32)))<<(uint(x)%32))+uint32(_consts[70])))
y=ay^Y<<(uint(l)%32)
Z=2
aa=k+Z
ab=W-Z
if ab!=0{k=aa
W=ab
w=y
goto B
}
if b&1==0{e=y
goto a
}
ac=aa
z=y
goto x
s:e=0
goto a
t:A=ae
ag=d&2147483646
B=af
C:C=1
aB=int32(*_u8(a,uint32(A+C)))
ah=65280
n=8
ai=int32(*_u16(a,uint32((aB^int32(uint32(B&ah)>>(uint(n)%32)))<<(uint(C)%32))+uint32(_consts[70])))
aj=2
D=A+aj
aC=int32(*_u8(a,uint32(D)))
aD=int32(*_u16(a,uint32((int32(uint32((ai^B<<(uint(n)%32))&ah)>>(uint(n)%32))^aC)<<(uint(C)%32))+uint32(_consts[70])))
E=aD^ai<<(uint(n)%32)
ak=ag-aj
if ak!=0{A=D
ag=ak
B=E
goto C
}
if d&1==0{e=E
goto a
}
al=D
F=E
goto u
l:Fn11415(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
goto e
goto e
}
func Fn6549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,c,d,k,e,l,f,n,b,o,g,p int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
c=j-16
m.G0=c
d=Fn6501(m,l1,c+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto d
}
e=int32(*_u8(a,uint32(d)))
Fn11415(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=base.B2i32(e==43)
if l3==0{b=f
goto b
}
if e!=43{b=f
goto b
}
m.T0[l3].(func(*base.Module,int32))(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=1
b:o=int32(*_u16(a,uint32(l1)+148))
if o==0{goto e
}
Fn11567(m,l2,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f:m.G0=c+16
return b-1
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:b=0
goto b
e:if b!=0{goto g
}
g=2
h: *_i32(a,uint32(l0)+8)=g
goto f
g:g=3
goto h
}
func Fn6994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
var h,i int64
if l3== -559038242{goto b
}
Fn6976(m,l2,l1,l2,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:c= *_i32(a,uint32(l2))
b=int32(*_u16(a,uint32(c)+148))
d= *_i32(a,uint32(l2)+uint32(_consts[71]))
if d!=58{goto c
}
if b&65535!=1{goto d
}
i= *_i64(a,uint32(l2)+uint32(_consts[72]))
Fn11565(m,l2+81960,i)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
c:if b&65535!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
e: *_i32(a,uint32(l1)+8)=2
return
a:return
d:h= *_i64(a,uint32(l2)+uint32(_consts[72]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
}
func Fn7023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,f,c,g,h,i,j,k,l,n,o,p int32
var q,r,s,t int64
d= *_i32(a,uint32(l2)+uint32(_consts[71]))
if d!=58{goto b
}
c= *_i32(a,uint32(l3))
q= *_i64(a,uint32(c))
r= *_i64(a,uint32(l2)+uint32(_consts[72]))
*_i64(a,uint32(c))=q+r
g=int32(*_u16(a,uint32(l3)+8))
if g!=0{goto c
}
d:Fn11415(m,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:b=0
Fn10898(m,b,2,9008149,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn11415(m,l3)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:h= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(h)+148))
if i!=1{goto e
}
k= *_i32(a,uint32(l3))
t= *_i64(a,uint32(k))
Fn11565(m,l2+81960,t)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f:n= *_i32(a,uint32(l3))
Fn11415(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:j= *_i32(a,uint32(l3))
s= *_i64(a,uint32(j))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=s
goto f
}
func Fn7063(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,e,f,j,k,g,l,n,c,o,d,p int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(b-16))
if e==0{goto c
}
n=int32(*_u8(a,uint32(b-24)))
if n!=0{goto d
}
d=0
Fn11813(m,l1,e,d,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[68]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
f:j= *_i32(a,uint32(f)+16)
k= *(*int32)(unsafe.Add(a,_consts[73]))
if j==k{goto e
}
goto g
d:c= *_i32(a,uint32(b-32))
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
return
}
func Fn7071(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,b,l,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
b= *_i32(a,uint32(c)+40)
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[73]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64==0{n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7145(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,d,b,e,l,n,f,o,g,p,q,h,r,s,i int32
var c int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-16))
if b==0{goto c
}
g=2
p=int32(*_u8(a,uint32(b)+6))
if p&32==0{c=g
goto a
}
q= *_i32(a,uint32(d-12))
h= *_i32(a,uint32(q)+228)
if h==0{c=g
goto a
}
r= *_i32(a,uint32(h)+12)
s= *_i32(a,uint32(b)+12)
if r==s{goto d
}
i=2
e:c=i
a: *_i32(a,uint32(l1)+8)=c
f:return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
g:return
c:e= *(*int32)(unsafe.Add(a,_consts[68]))
if e!=0{goto h
}
i:f=0
Fn13876(m,f,8521472,f)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
return
h:l= *_i32(a,uint32(e)+16)
n= *(*int32)(unsafe.Add(a,_consts[73]))
if l==n{goto f
}
goto i
d:i=3
goto e
}
func Fn7155(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,c,n,f,o,d,g,h,i,p,e,j,q,b,r int32
var s int64
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
n=int32(*_u8(a,uint32(c)+40))
if n==0{goto c
}
d=c+32
g= *_i32(a,uint32(c)+40)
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
Fn13876(m,f,8726406,f)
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
func Fn7156(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,d,j,k,e,l,n,o int32
var p int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-16))
if c==0{goto d
}
n= *_i32(a,uint32(c)+32)
if n&33554431==0{goto e
}
p= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b)+8)=p
Fn7101(m,b+8,l1,1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto a
}
b:return
d:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:j= *_i32(a,uint32(d)+16)
k= *(*int32)(unsafe.Add(a,_consts[73]))
if j==k{goto a
}
goto g
e: *_i32(a,uint32(l1)+8)=1
goto a
}
func Fn7165(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,b,l,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
b= *_i32(a,uint32(c)+16)
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[73]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64==0{n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7184(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,b,l,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
b= *_i32(a,uint32(c)+356)
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[73]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64==0{n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7194(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,y,z,A,B,l,n,C,D,o,E,p,b,f,F int32
var q,g,r,d,e,s,G,H,t,h,u,i,j,v int32
var w,I,J,k,K int64
_=I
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
h:f= *_i32(a,uint32(p)+16)
F= *_i32(a,uint32(p)+12)
q= *_i32(a,uint32(f+(F|base.I32_wrap_i64(k))<<2))
if q== -1{goto i
}
g=q+f
r= *_i32(a,uint32(g)+24)
if r==b{i=g
goto d
}
d=g
e=r
j:K= *_i64(a,uint32(d)+16)
if K!=k{goto b
}
if e==0{goto b
}
s= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(b)+16)
if s!=G{goto b
}
H=Fn37983(m,e+20,b+20,s)
a=m.M
if H==0{i=d
goto d
}
b:t= *_i32(a,uint32(d)+12)
if t== -1{goto k
}
h=t+f
u= *_i32(a,uint32(h)+24)
if u!=b{d=h
e=u
goto j
}
i=h
d:j=i
e:if j!=0{goto l
}
v=2
m: *_i32(a,uint32(l1)+8)=v
a:m.G0=c+16
return
c:return
f:n= *(*int32)(unsafe.Add(a,_consts[68]))
if n!=0{goto n
}
o:o=0
Fn13876(m,o,8521472,o)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto a
n:C= *_i32(a,uint32(n)+16)
D= *(*int32)(unsafe.Add(a,_consts[73]))
if C==D{goto a
}
goto o
g:I=Fn13772(m,b)
a=m.M
J= *_i64(a,uint32(b)+8)
k=J
goto h
i:j=0
goto e
k:j=0
goto e
l:v=3
goto m
}
func Fn7330(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,d,j,k,e,l,c,n,f,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto d
}
c= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=c
if f&65280==0{goto a
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
a:return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
e:return
d:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
b:e=0
Fn13876(m,e,8521472,e)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
return
f:j= *_i32(a,uint32(d)+16)
k= *(*int32)(unsafe.Add(a,_consts[73]))
if j==k{goto a
}
goto b
goto b
}
func Fn7331(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,d,i,j,e,k,b,l,n int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==0{goto b
}
b= *_i32(a,uint32(c)+20)
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
d:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[68]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
f:i= *_i32(a,uint32(d)+16)
j= *(*int32)(unsafe.Add(a,_consts[73]))
if i==j{goto d
}
goto g
c: *_i32(a,uint32(l1))=b
l=int32(*_u8(a,uint32(b)+4))
if l&64==0{n= *_i32(a,uint32(b))
*_i32(a,uint32(b))=n+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7494(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,c,o,i,d,j,e,k,p,q,r,l,s int32
var t,n int32
f= *_i32(a,uint32(l0))
b=f-72
g= *_i32(a,uint32(b))
if g!=0{goto b
}
c:c=0
Fn13876(m,c,9022258,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=c
d:d= *_i32(a,uint32(f-44))
if d!=0{goto e
}
n=i
f:return n
b:h= *_i32(a,uint32(g))
if h!=0{i=h
goto d
}
goto c
a:return 0
e:j= *_i32(a,uint32(b))
if j!=0{goto g
}
h:k=0
Fn13876(m,k,9022258,k)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
i:if uint32(d)<=3{goto j
}
l=e
k:s=Fn7461(m,b,l,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
n=s
goto f
g:e= *_i32(a,uint32(j))
if e!=0{goto i
}
goto h
j:q=int32(*_u8(a,uint32(d)+uint32(_consts[74])))
r= *_i32(a,uint32(e+q))
l=r
goto k
}
func Fn7717(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,c,e,k,l,n,d,o int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
h=Fn11538(m,g,8707474,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-8))
if c==0{goto c
}
*_i32(a,uint32(c)+56)=3
Fn13803(m,c+32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(n))
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
*_i32(a,uint32(c)+40)=776
*_i32(a,uint32(c)+32)=d
b:m.G0=b+16
return
a:return
c:e=0
Fn13876(m,e,8520821,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn8091(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,h,c,i,j,k,l,n,e int32
var o,p,f,q int64
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l0-8))
if d!=0{goto b
}
q=Fn8063(m,l0-56)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i64(a,uint32(l1))=q
c:e=0
d:m.G0=b+16
return e
b:h= *_i32(a,uint32(l0)+16)
c=0
Fn12023(m,d,l0,h,b,c,c,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+8))
switch j{case 0:goto e
default:case 4:goto f
}
p=Fn13641(m,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=p
g: *_i64(a,uint32(l1))=f
Fn13803(m,b)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return 0
e: *_i64(a,uint32(l1))=0
e= -1
goto d
f:o= *_i64(a,uint32(b))
f=o
goto g
}
func Fn8191(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,c,d,j,k,l int32
var n int64
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+16)=0
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+16
*_i32(a,uint32(b)+4)=b+28
h=Fn11538(m,g,8391123,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
c= *_i32(a,uint32(f-4128))
if c==0{goto c
}
n= *_i64(a,uint32(b)+16)
k= *_i32(a,uint32(b)+28)
Fn8806(m,c,n,1,k,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=0
Fn13876(m,d,9022530,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8248(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,d,b,h,i,e,j,k,c,l,n int32
if l2!=0{goto b
}
d= *_i32(a,uint32(l1))
b=Fn11443(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13459(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *_i32(a,uint32(l1))
j= *_i32(a,uint32(e))
*_i32(a,uint32(e))=j+1
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+64)=23406112
k= *_i32(a,uint32(d-16))
*_i32(a,uint32(b)+84)=k
c= *_i32(a,uint32(d-20))
*_i32(a,uint32(b)+80)=c
l= *_i32(a,uint32(d-12))
*_i32(a,uint32(b)+88)=l&3
if c!=0{goto c
}
d:return b
b:f=0
Fn13876(m,f,8989971,f)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:n= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=n+1
goto d
}
func Fn8317(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,e,n,b,f,g,h,o,d,i,p,c,q int32
var r int64
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l-16))
n= *_i32(a,uint32(e)+16)
if n==0{goto c
}
b= *_i32(a,uint32(e))
f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto a
}
if f&255==10{goto d
}
d=b
e:i= *_i32(a,uint32(d))
p= *_i32(a,uint32(i))
*_i32(a,uint32(i))=p+1
c=d
a:r= *_i64(a,uint32(c))
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=r
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
return
c: *_i32(a,uint32(l1)+8)=1
return
d:g= *_i32(a,uint32(b))
h=g+8
o=int32(*_u8(a,uint32(g)+17))
if o==0{c=h
goto a
}
d=h
goto e
}
func Fn8387(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,d,i,e,j,k,l,c,n,o,p,q,r int32
var s,t,u int32
_,_=n,s
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(d-56))
if i== -1{goto d
}
k= *_i32(a,uint32(d-128))
l= *_i32(a,uint32(d-112))
c=0
n=Fn13433(m,k,l,c,8761118,11,b,c,c,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+8))
if p==0{goto b
}
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q)+16)
s=Fn11548(m,l1,r,1,b,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13803(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
d:e=0
Fn13876(m,e,9057933,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,d,i,j,k,l,n,o,e,p,q,r,s,f int32
var t,c int32
var u,v int64
g=m.G0
b=g-16
m.G0=b
h= *(*int32)(unsafe.Add(a,_consts[75]))
if h!=0{goto c
}
j=int32(*_u8(a,uint32(l0)+72))
if j&4==0{goto d
}
n=Fn8471(m,b,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{c= -1
goto b
}
e= *_i32(a,uint32(b)+8)
if e!=0{goto e
}
v= *_i64(a,uint32(b))
r=Fn13312(m,l0,v)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=r
f:Fn8472(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=f
b:m.G0=b+16
return c
c:d=0
Fn13876(m,d,9035678,d)
a=m.M
i=m.ExcPending
if i==0{c= -1
goto b
}
a:return 0
d:u=int64(*_u32(a,uint32(l1)+8))
k=Fn13312(m,l0,u)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
goto b
e:p=Fn13309(m,l0,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=p
goto f
}
func Fn8652(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,r,c,b,d,s,t,e,u,f,g,h,i int32
var v,j,k,l,w int32
n=m.G0
o=m.G4
if n-o<65536{goto a
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l0))
c=0
b=r
d=q
b:s= *(*int32)(unsafe.Add(a,_consts[76]))
t= *_i32(a,uint32(s+c))
e=m.T0[t].(func(*base.Module,int32,int32)int32)(m,b,d)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if e!=0{goto d
}
g=32
h=d+g
i=b+g
v=int32(*_u8(a,uint32(b+40)))
if v!=0{c=c+4
b=i
d=h
goto b
}
j= *_i32(a,uint32(i)+12)
k= *_i32(a,uint32(h)+12)
l=base.B2i32(uint32(k)<uint32(j))-base.B2i32(uint32(j)<uint32(k))
e:w=m.G0
m.G0=w+32
return l
a:base.Wasm_trap_unreachable()
for{}
c:return 0
d:if e<=0{goto f
}
f=1
g:l=f
goto e
f:f= -1
goto g
}
func Fn8687(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,p,f,q,b,r,s,g,h,t,i,j,k,l,u int32
var c,v,n,w,x,o int32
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
n=Fn8685(m,c+20,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=n
x= *_i32(a,uint32(n)+4)
if x&64!=0{goto f
}
o=262
g: *_i32(a,uint32(l1)+8)=o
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
f:o=6
goto g
}
func Fn9031(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,c,d,j,k,e,l,n,o,p,f,q,b,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{Fn11501(m)
a=m.M
i=m.ExcPending
if i!=0{return
}
return
}
c=0
d=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
e=k-2
if e!= -1{if d&1==0{b=c
}else{l= *(*int32)(unsafe.Add(a,_consts[78]))
if l==0{b=c
}else{n= *(*int32)(unsafe.Add(a,_consts[79]))
if n!=e{b=c
}else{o=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
b=o
}
}
}
}else{p= *(*int32)(unsafe.Add(a,_consts[78]))
f=0
if d&base.B2i32(p!=f)==f{b=c
}else{q=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
b=q
}
}
if b&1!=0{g=3
}else{g=2
}
*_i32(a,uint32(l1)+8)=g
return
}
func Fn9149(m*base.Module)int64{a:=m.M
var b,f,g,h,i int32
var c,j,d,k,l,n,o,e int64
_=g
b=Fn11079(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int64)(unsafe.Add(a,_consts[81]))
if c!= -1{goto b
}
c:if b!=0{goto d
}
g=28000896
h=Fn14085(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[81]))=base.I64_extend_i32_u(h)
i=Fn14086(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[82]))=base.I64_extend_i32_u(i)
o= *(*int64)(unsafe.Add(a,_consts[81]))
e=o
e:return e
a:return 0
b:j= *(*int64)(unsafe.Add(a,_consts[82]))
if j!= -1{e=c
goto e
}
goto c
d:d=int64(*_u32(a,uint32(b)+28))
*(*int64)(unsafe.Add(a,_consts[81]))=d
k=int64(*_u32(a,uint32(b)+32))
*(*int64)(unsafe.Add(a,_consts[82]))=k
l= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[83]))=l
n= *_i64(a,uint32(b)+88)
*(*int64)(unsafe.Add(a,_consts[84]))=n
return d
}
func Fn9158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,b,x,y,n,z,d,c,A,e,o,p,q,B,r int32
var C,s,D,E,f,g,h,t,u,F,G,v,i,w,H,j int32
k=0
l=20
b=Fn8767(m,l0+l,l1+l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{j=k
goto b
}
y= *_i32(a,uint32(l1)+16)
if uint32(y)<=12{goto e
}
d=0
c= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(l1)+16)
if c!=A{goto f
}
if c==0{goto g
}
if c!=1{goto h
}
h=d
t=d
i:u=20
F=int32(*_u8(a,uint32(b+u+h)))
G=int32(*_u8(a,uint32(l1+u+h)))
v=t|(F^G)
j:i=v
c:w= *_i32(a,uint32(b)+4)
if w&64!=0{goto d
}
if w&128!=0{goto k
}
Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:j=base.B2i32(i==0)
b:return j
a:return 0
e:n= *_i32(a,uint32(b)+4)
if n&64!=0{j=k
goto b
}
if n&128!=0{goto l
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
l:Fn38023(m,b)
a=m.M
return 0
f:i= -1
goto c
g:i=0
goto c
h:e=d
o=d
m:p=b+e
q=20
B=int32(*_u8(a,uint32(p+q)))
r=l1+e
C=int32(*_u8(a,uint32(r+q)))
s=21
D=int32(*_u8(a,uint32(p+s)))
E=int32(*_u8(a,uint32(r+s)))
f=o|(B^C)|(D^E)
g=e+2
if c&-2!=g{e=g
o=f
goto m
}
if c&1==0{v=f
goto j
}
h=g
t=f
goto i
k:Fn38023(m,b)
a=m.M
goto d
}
func Fn9174(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,d,l,b,e,n,c,o,p,q,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
d= *(*int32)(unsafe.Add(a,_consts[85]))
if d!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[86]))
b=l+24
e=d<<5
e:n=int32(*_u8(a,uint32(b-16)))
if n!=0{goto f
}
g:f=32
g=e-f
if g!=0{b=b+f
e=g
goto e
}
goto d
f:c= *_i32(a,uint32(b))
o=int32(*_u8(a,uint32(c)+4))
if o&64==0{goto h
}
i:Fn11570(m,l1,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
goto i
}
func Fn9206(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,d,l,b,e,n,c,o,p,q,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
d= *(*int32)(unsafe.Add(a,_consts[87]))
if d!=0{goto c
}
d:return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[88]))
b=l+24
e=d<<5
e:n=int32(*_u8(a,uint32(b-16)))
if n!=0{goto f
}
g:f=32
g=e-f
if g!=0{b=b+f
e=g
goto e
}
goto d
f:c= *_i32(a,uint32(b))
o=int32(*_u8(a,uint32(c)+4))
if o&64==0{goto h
}
i:Fn11570(m,l1,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto g
h:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
goto i
}
func Fn9207(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,e,d,f,o,c,g,p,b,q,r,s,h int32
var i int32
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
e= *(*int32)(unsafe.Add(a,_consts[89]))
if e!=0{goto d
}
d=28087856
e:f= *_i32(a,uint32(d)+20)
if f!=0{goto f
}
g:return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:d=e
goto e
f:o= *_i32(a,uint32(d)+16)
c=o+24
g=f<<5
h:p=int32(*_u8(a,uint32(c-16)))
if p==0{goto b
}
b= *_i32(a,uint32(c))
if b==0{goto b
}
q=int32(*_u8(a,uint32(b)+4))
if q&64==0{goto i
}
j:Fn11570(m,l1,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:h=32
i=g-h
if i!=0{c=c+h
g=i
goto h
}
goto g
i:r= *_i32(a,uint32(b))
*_i32(a,uint32(b))=r+1
goto j
}
func Fn9270(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,p,e,q,b,r,s,f,g,t,h,i,j,k,u int32
var l,n,v,w,o int32
c=0
d=1
p= *_i32(a,uint32(l0)+28)
if p!=d{goto c
}
b=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==6{goto d
}
f=1
g=Fn11520(m,b,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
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
u=m.ExcPending
if u!=0{goto a
}
return
b:n=Fn13712(m,l,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1))=n
w= *_i32(a,uint32(n)+4)
if w&64!=0{goto f
}
o=262
g: *_i32(a,uint32(l1)+8)=o
return
c:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{h=c
i=d
j=c
k=0
goto e
}
a:return
d:s= *_i32(a,uint32(b))
l=s
goto b
f:o=6
goto g
}
func Fn9364(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,e,j,d,k,f,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,g,D,E,h,b,c,F,G,H int32
var I int64
i= *_i32(a,uint32(l0)+28)
if i!=1{goto c
}
f=l0+48
l=int32(*_u8(a,uint32(f)+8))
switch l-1{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:h=0
}
l:b=h
a:if b!=0{goto m
}
c=Fn11438(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
G=0
*_u8(a,uint32(c)+32)=uint8(G)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
I= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(c)+20)=I
H= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(c)+28)=H
return
c:e=1
Fn11502(m,e,e)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
k=m.ExcPending
if k==0{return
}
b:return
k:B= *_i32(a,uint32(f))
C=Fn13513(m,B)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[92]))
if C!=0{goto n
}
E= *_i32(a,uint32(g)+192)
h=E
goto l
j:z= *(*int32)(unsafe.Add(a,_consts[92]))
A= *_i32(a,uint32(z)+16)
b=A
goto a
i:x= *(*int32)(unsafe.Add(a,_consts[92]))
y= *_i32(a,uint32(x)+184)
b=y
goto a
h:v= *(*int32)(unsafe.Add(a,_consts[92]))
w= *_i32(a,uint32(v)+120)
b=w
goto a
g:t= *(*int32)(unsafe.Add(a,_consts[92]))
u= *_i32(a,uint32(t)+180)
b=u
goto a
f:r= *(*int32)(unsafe.Add(a,_consts[92]))
s= *_i32(a,uint32(r)+176)
b=s
goto a
e:p= *(*int32)(unsafe.Add(a,_consts[92]))
q= *_i32(a,uint32(p)+172)
b=q
goto a
d:n= *(*int32)(unsafe.Add(a,_consts[92]))
o= *_i32(a,uint32(n)+168)
b=o
goto a
n:D= *_i32(a,uint32(g)+188)
b=D
goto a
m: *_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=b
return
}
func Fn9546(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,o,p,e,q,f int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{d=l0+c
}else{d=0
}
k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k==0{n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-4))
e= *_i32(a,uint32(p))
if e!=0{q= *_i32(a,uint32(e)+uint32(_consts[94]))
f=q
}else{f= -1
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
}else{}
m.G0=b+16
return
}
func Fn9547(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,o,p,e,q,f int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{d=l0+c
}else{d=0
}
k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k==0{n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-4))
e= *_i32(a,uint32(p))
if e!=0{q= *_i32(a,uint32(e)+uint32(_consts[95]))
f=q
}else{f= -1
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
}else{}
m.G0=b+16
return
}
func Fn9548(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,o,p,e,q,f int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{d=l0+c
}else{d=0
}
k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k==0{n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-4))
e= *_i32(a,uint32(p))
if e!=0{q= *_i32(a,uint32(e)+uint32(_consts[96]))
f=q
}else{f= -1
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
}else{}
m.G0=b+16
return
}
func Fn9549(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,i,j,d,k,l,n,o,p,e,q,f int32
g=m.G0
c=16
b=g-c
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{d=l0+c
}else{d=0
}
k=Fn11539(m,h,d,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k==0{n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-4))
e= *_i32(a,uint32(p))
if e!=0{q= *_i32(a,uint32(e)+uint32(_consts[97]))
f=q
}else{f= -1
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
}else{}
m.G0=b+16
return
}
func Fn9613(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,f,i,b,j,k,l,n,o,p,q,c,d,r,s int32
var e int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
f=1
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-4))
j= *_i32(a,uint32(b)+16)
if j==0{e=f
goto b
}
k= *_i32(a,uint32(b)+20)
if k==0{e=f
goto b
}
l= *(*int32)(unsafe.Add(a,_consts[98]))
n= *_i32(a,uint32(b)+24)
if n!=0{c=1
goto a
}
o= *_i32(a,uint32(b)+28)
if o!=0{c=2
goto a
}
p= *_i32(a,uint32(b)+32)
if p==0{goto c
}
q= *_i32(a,uint32(b)+36)
if q==0{goto c
}
c=3
a:d=Fn11960(m,l,c)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
*_i32(a,uint32(l1))=d
e=776
b: *_i32(a,uint32(l1)+8)=e
return
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
e:return
c:c=4
goto a
}
func Fn9815(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p,q int32
_,_=k,o
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==1{goto c
}
d:g= *_i32(a,uint32(l0)+20)
if g==0{goto e
}
f:h= *(*int32)(unsafe.Add(a,_consts[99]))
i= *(*int32)(unsafe.Add(a,_consts[100]))
b= *_i32(a,uint32(i<<2)+uint32(_consts[101]))
j=Fn37997(m,b)
a=m.M
k=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
e:n= *(*int32)(unsafe.Add(a,_consts[99]))
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,9335841,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
c:f=int32(*_u8(a,uint32(l0)+38))
if f!=0{goto f
}
goto d
a:return
}
func Fn9816(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p,q int32
_,_=k,o
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==1{goto c
}
d:g= *_i32(a,uint32(l0)+20)
if g==0{goto e
}
f:h= *(*int32)(unsafe.Add(a,_consts[99]))
i= *(*int32)(unsafe.Add(a,_consts[102]))
b= *_i32(a,uint32(i<<2)+uint32(_consts[103]))
j=Fn37997(m,b)
a=m.M
k=m.T0[h].(func(*base.Module,int32,int32)int32)(m,b,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g:q=m.G0
m.G0=q+32
return
b:base.Wasm_trap_unreachable()
for{}
e:n= *(*int32)(unsafe.Add(a,_consts[99]))
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,9335841,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
c:f=int32(*_u8(a,uint32(l0)+38))
if f!=0{goto f
}
goto d
a:return
}
func Fn10065(m*base.Module)int32{a:=m.M
var g,h,i,c,j,k,d,l,b,e,n int32
var f int64
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
c= *(*int32)(unsafe.Add(a,_consts[104]))
if c!=0{goto b
}
d=0
c:l=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if l&4!=0{goto d
}
e:n=m.G0
m.G0=n+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:j=m.T0[c].(func(*base.Module)int32)(m)
a=m.M
k=m.ExcPending
if k==0{d=j
goto c
}
return 0
d:b=0
*(*int32)(unsafe.Add(a,_consts[106]))=b
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(b)
e=1
*(*int32)(unsafe.Add(a,_consts[108]))=e
f=0
*(*int64)(unsafe.Add(a,_consts[109]))=f
*(*int64)(unsafe.Add(a,_consts[110]))=f
*(*int32)(unsafe.Add(a,_consts[111]))=b
*(*uint8)(unsafe.Add(a,_consts[112]))=uint8(e)
goto e
}
func Fn10077(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,c,d,g,n,h,z,o,p,q,A,B,C,D,E int32
var F,i,f,r,j,G,s,k,e,t,H,I,J,u,K,L int32
var N,v,l,w,O,P,Q,R,x int32
y=m.G0
b=y-32
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[113]))
if c!=0{goto d
}
e: *_i32(a,uint32(b))=l1+20
w=0
Fn9927(m,2,10,w,9444130,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
x=w
f:m.G0=b+32
return x
g: *_i32(a,uint32(b)+24)=l1
P= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+28)=P
*_i32(a,uint32(b)+20)=l0
Q= *_i32(a,uint32(l0)+24)
Fn9891(m,Q,b+20,7709,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
x=1
goto f
d:d=l1+20
g= *_i32(a,uint32(l1)+16)
if d!=0{goto h
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(c)+12)
F=base.I32_rem_u_s(int32(-1237862857),E)
i=0
f=0
r=D+F<<2
i:j=0
G= *_i32(a,uint32(r))
s= *_i32(a,uint32(G))
if s==j{l=j
goto c
}
k=s
j:e= *_i32(a,uint32(k))
t= *_i32(a,uint32(e)+12)
if d==0{goto k
}
if t==1{goto a
}
I= *_i32(a,uint32(e)+8)
if i!=I{goto a
}
J=int32(*_u8(a,uint32(f)))
u= *_i32(a,uint32(e)+4)
K=int32(*_u8(a,uint32(u)))
if J!=K{goto a
}
L=Fn37983(m,f,u,i)
a=m.M
if L!=0{goto a
}
l:N= *_i32(a,uint32(e))
*_i32(a,uint32(b+16))=N
l=1
c:if l!=0{goto g
}
goto e
h:if g==0{goto m
}
n=5381
h=d
n:z=int32(*_i8(a,uint32(h)))
o=z^n*33
p=h+1
if uint32(p)<uint32(d+g){n=o
h=p
goto n
}
q=o
o:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(c)+12)
C=base.I32_rem_u_s(q,B)
i=g
f=d
r=A+C<<2
goto i
m:q=5381
goto o
p:l=j
goto c
a:v= *_i32(a,uint32(k)+8)
if v!=0{k=v
goto j
}
goto p
k:if t==0{goto a
}
H= *_i32(a,uint32(e)+4)
if H==f{goto l
}
goto a
b:return 0
}
func Fn10149(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,f,d,e,g,h,p,q,c int32
var r int64
i=m.G0
b=i-32
m.G0=b
*_i64(a,uint32(b)+24)=2
j=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if j&1==0{goto c
}
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
n=Fn11538(m,l,8784403,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if n== -1{goto b
}
f= *_i32(a,uint32(b)+24)
d=0
if f<d{c=d
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[114]))
if e==0{c=d
goto a
}
g= *_i32(a,uint32(e)+4)
if uint32(g)<=uint32(f){c=d
goto a
}
h=g+(f^ -1)
if uint32(g)<=uint32(h){c=d
goto a
}
p= *_i32(a,uint32(e)+12)
q= *_i32(a,uint32(e)+8)
c=p+q*h
a:if c==0{goto b
}
r=int64(*_i32(a,uint32(c)+68))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=r
b:m.G0=b+32
return
c: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
k=m.ExcPending
if k==0{goto b
}
d:return
}
func Fn10206(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,p,c,g,h,F,G,q,d int32
var H,r,s,i,j,I,J,K,L,t,u,N,e,k,l,O int32
var P,v,f,Q,w,x,n,o,R,S,T,U int32
var V,W int64
y=m.G0
b=y-32
m.G0=b
V=Fn9959(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
W= *(*int64)(unsafe.Add(a,_consts[115]))
*_f64(a,uint32(b)+16)=base.F64_div(base.F64_convert_i64_u(V-W),float64(1e+09))
Fn9948(m,l0,9608831,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[116]))
C= *_i32(a,uint32(B+8))
*_i32(a,uint32(b))=C
Fn9948(m,l0,9603936,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u16(a,uint32(l1)+28))
if 2<=uint32(E){goto f
}
g:e=5
k= *_i32(a,uint32(l0)+4)
if k==0{goto b
}
l= *_i32(a,uint32(l0))
if l==0{goto b
}
if uint32(k-1)<uint32(e+l){goto b
}
O= *_i32(a,uint32(l0)+8)
n=O
o=l
d:base.MemoryCopy(m,n+o,int32(9610951),e)
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0))
T=0
*_u8(a,uint32(R+S+e))=uint8(T)
U= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=U+e
m.G0=b+32
return
a:return
f:p=0
h:c=2
g= *_i32(a,uint32(l0)+4)
if g==0{goto c
}
h= *_i32(a,uint32(l0))
if h==0{goto c
}
if uint32(g-1)<uint32(c+h){goto c
}
F= *_i32(a,uint32(l0)+8)
i=F
j=h
e:base.MemoryCopy(m,i+j,int32(9718109),c)
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0))
K=0
*_u8(a,uint32(I+J+c))=uint8(K)
L= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=L+c
t=1
u=p+t
N=int32(*_u16(a,uint32(l1)+28))
if uint32(u)<uint32(int32(uint32(N)>>(uint(t)%32))){p=u
goto h
}
goto g
c:G= *_i32(a,uint32(l0)+8)
q=1026
d=Fn38025(m,G,g+q)
a=m.M
*_i32(a,uint32(l0)+8)=d
H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=H+q
r= *_i32(a,uint32(l0))
if r!=0{i=d
j=r
goto e
}
s=0
*_u8(a,uint32(d))=uint8(s)
i=d
j=s
goto e
b:P= *_i32(a,uint32(l0)+8)
v=1029
f=Fn38025(m,P,k+v)
a=m.M
*_i32(a,uint32(l0)+8)=f
Q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=Q+v
w= *_i32(a,uint32(l0))
if w!=0{n=f
o=w
goto d
}
x=0
*_u8(a,uint32(f))=uint8(x)
n=f
o=x
goto d
}
func Fn10275(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,d,l,n,o,p,q,r int32
var s int32
_=i
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
if c==0{goto d
}
r= *_i32(a,uint32(l0)+8)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,r,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+36)
if h==0{goto b
}
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=l2
i=Fn13850(m,b+12,0,9357742,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(b)+12)
l=Fn37997(m,d)
a=m.M
n= *_i32(a,uint32(l0)+36)
m.T0[n].(func(*base.Module,int32,int32,int32))(m,k,d,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
}
func Fn10285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,J,h,K,t,i,u,b,c,v,L,N,w,j,x,k int32
var d,y,z,O,l,P,A,n,B,e,f,C,Q,R,D,o int32
var E,p,g,S,T,U,q,V,W,F int32
var G,X,Y,r,Z,H,aa,ab,s,ac int64
_,_,_,_=J,O,X,aa
if l3!=0{goto j
}
O=28085400
H= *_i64(a,uint32(l1)+8)
if H==0{goto k
}
s=H
l:l= *(*int32)(unsafe.Add(a,_consts[117]))
P= *(*int32)(unsafe.Add(a,_consts[118]))
A= *_i32(a,uint32(l+(P|base.I32_wrap_i64(s))<<2))
if A== -1{goto m
}
n=A+l
B= *_i32(a,uint32(n)+24)
if B==l1{p=n
goto d
}
e=n
f=B
n:ac= *_i64(a,uint32(e)+16)
if ac!=s{goto a
}
if f==0{goto a
}
C= *_i32(a,uint32(f)+16)
Q= *_i32(a,uint32(l1)+16)
if C!=Q{goto a
}
R=Fn37983(m,f+20,l1+20,C)
a=m.M
if R==0{p=e
goto d
}
a:D= *_i32(a,uint32(e)+12)
if D== -1{goto o
}
o=D+l
E= *_i32(a,uint32(o)+24)
if E!=l1{e=o
f=E
goto n
}
p=o
d:g=p
e:if g!=0{goto p
}
f:S=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
T=m.ExcPending
if T!=0{goto g
}
return S
b:V=Fn10325(m,l0-16,q,l4)
a=m.M
W=m.ExcPending
if W!=0{goto g
}
if V== -1{goto q
}
F=l4
r:return F
p:U= *_i32(a,uint32(g))
q=U
goto b
j:I= *_i32(a,uint32(l3))
if I!=28085400{goto s
}
z= *_i32(a,uint32(l3)+4)
if z==0{goto f
}
q=z
goto b
s:J=28085400
G= *_i64(a,uint32(l1)+8)
if G==0{goto t
}
r=G
u:h= *(*int32)(unsafe.Add(a,_consts[117]))
K= *(*int32)(unsafe.Add(a,_consts[118]))
t= *_i32(a,uint32(h+(K|base.I32_wrap_i64(r))<<2))
if t== -1{goto v
}
i=t+h
u= *_i32(a,uint32(i)+24)
if u==l1{k=i
goto h
}
b=i
c=u
w:Z= *_i64(a,uint32(b)+16)
if Z!=r{goto c
}
if c==0{goto c
}
v= *_i32(a,uint32(c)+16)
L= *_i32(a,uint32(l1)+16)
if v!=L{goto c
}
N=Fn37983(m,c+20,l1+20,v)
a=m.M
if N==0{k=b
goto h
}
c:w= *_i32(a,uint32(b)+12)
if w== -1{goto x
}
j=w+h
x= *_i32(a,uint32(j)+24)
if x!=l1{b=j
c=x
goto w
}
k=j
h:d=k
i:if d==0{goto f
}
y= *_i32(a,uint32(d))
*_i32(a,uint32(l3)+4)=y
*_i32(a,uint32(l3))=28085400
q=y
goto b
t:X=Fn13772(m,l1)
a=m.M
Y= *_i64(a,uint32(l1)+8)
r=Y
goto u
v:d=0
goto i
x:d=0
goto i
k:aa=Fn13772(m,l1)
a=m.M
ab= *_i64(a,uint32(l1)+8)
s=ab
goto l
m:g=0
goto e
o:g=0
goto e
g:return 0
q:F=28089048
goto r
}
func Fn10297(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,b,j,k,l,d,n,o,e,c int32
f=0
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
if b==0{c= -1
goto a
}
j= *_i32(a,uint32(b)+8)
switch j-2{case 0:goto e
default:case 2:goto f
}
d= *_i32(a,uint32(b)+20)
if d==0{e=f
goto c
}
n= *_i32(a,uint32(d)+104)
if n!=1{e=f
goto c
}
o= *_i32(a,uint32(d)+100)
e=o
c:c=e
a:if c!=1{goto b
}
*_i32(a,uint32(l1)+8)=3
return
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
return
b: *_i32(a,uint32(l1)+8)=2
return
f:l= *_i32(a,uint32(b)+148)
c=base.B2i32(l==0)
goto a
e:k= *_i32(a,uint32(b)+128)
c=base.B2i32(k==0)
goto a
}
func Fn10372(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,j,c,k,l,d,n,o,p,f,q,r,e,s int32
var t,g,u int32
_=o
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
b=Fn11434(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i64(a,uint32(b))=0
c=Fn15561(m,7931,7932,b,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto c
}
d=Fn16081(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto d
}
o=Fn15550(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:f=0
Fn13876(m,f,8658443,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
d:r= *_i32(a,uint32(l0)+16)
e=0
s=Fn11548(m,l1,r,e,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto f
}
Fn16088(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
c:Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:g= *_i32(a,uint32(l1))
*_i32(a,uint32(g-4))=b
*_i32(a,uint32(g-8))=d
return
}
func Fn10389(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,f,k,b,d,e,l,n,o,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[119]))
if base.B2i32(j!=0)==0{e=9774871
goto a
}
c=0
if l0==c{b=c
goto b
}
f= *_i32(a,uint32(l0)+12)
if f==0{b=c
goto b
}
k= *_i32(a,uint32(f)+100)
b=k
b:if b==0{e=9724488
goto a
}
d= *_i32(a,uint32(b)+132)
if d!=0{goto e
}
e=9729172
a:l= *(*int32)(unsafe.Add(a,_consts[120]))
n= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l,e,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
Fn1856(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
e:q= *_i32(a,uint32(d)+44)
Fn1863(m,d+32,l0,l1,0,q,8008)
a=m.M
r=m.ExcPending
if r==0{goto f
}
c:return
}
func Fn10391(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,f,k,b,d,e,l,n,o,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[119]))
if base.B2i32(j!=0)==0{e=9774871
goto a
}
c=0
if l0==c{b=c
goto b
}
f= *_i32(a,uint32(l0)+12)
if f==0{b=c
goto b
}
k= *_i32(a,uint32(f)+100)
b=k
b:if b==0{e=9724488
goto a
}
d= *_i32(a,uint32(b)+132)
if d!=0{goto e
}
e=9729172
a:l= *(*int32)(unsafe.Add(a,_consts[120]))
n= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l,e,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
Fn1856(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
e:q= *_i32(a,uint32(d)+44)
Fn1863(m,d+32,l0,l1,1,q,8008)
a=m.M
r=m.ExcPending
if r==0{goto f
}
c:return
}
func Fn10406(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,f,k,b,d,e,l,n,o,p,q,r int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[119]))
if base.B2i32(j!=0)==0{e=9774871
goto a
}
c=0
if l0==c{b=c
goto b
}
f= *_i32(a,uint32(l0)+12)
if f==0{b=c
goto b
}
k= *_i32(a,uint32(f)+100)
b=k
b:if b==0{e=9724488
goto a
}
d= *_i32(a,uint32(b)+132)
if d!=0{goto e
}
e=9729172
a:l= *(*int32)(unsafe.Add(a,_consts[120]))
n= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[n].(func(*base.Module,int32,int32,int32))(m,l,e,0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
Fn1856(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
f:s=m.G0
m.G0=s+32
return
d:base.Wasm_trap_unreachable()
for{}
e:q= *_i32(a,uint32(d)+44)
Fn1866(m,d+32,l0,l1,q,8008)
a=m.M
r=m.ExcPending
if r==0{goto f
}
c:return
}
func Fn10425(m*base.Module,l0 int32){a:=m.M
var f,b,c,g,d,h,i,j,k,l,e,n int32
f=m.G0
b=f-32
m.G0=b
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(c))
switch g-1{case 0:goto c
default:case 5:goto d
case 6:goto e
}
e=0
Fn10898(m,e,2,8647445,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+32
return
e:k= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+16)=k
Fn10898(m,0,2,8623389,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:i= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=i
Fn10898(m,0,2,8623407,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
c:d=0
Fn10898(m,d,2,8842862,d)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn10462(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,v,w,c,x,i,y,z,j,A,B int32
var k,C,l,D,n,o,d,E,p,f,g,h int32
var e,F,G,H int64
_=z
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
s=Fn11538(m,r,8685424,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s== -1{goto c
}
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(u))
w= *(*int32)(unsafe.Add(a,_consts[122]))
c=Fn13504(m,v,8399737,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if c==0{goto c
}
i=2
y= *_i32(a,uint32(c))
if y==0{h=i
goto d
}
z=28089512
e= *_i64(a,uint32(c)+72)
j=0
A=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if A&4!=0{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[124]))
D= *(*int32)(unsafe.Add(a,_consts[125]))
n= *_i32(a,uint32(l+(D|base.I32_wrap_i64(e))<<2))
if n== -1{f=j
goto a
}
o=n
i:d=o+l
G= *_i64(a,uint32(d)+16)
if G!=e{goto e
}
E= *_i32(a,uint32(d)+24)
if E!=0{goto e
}
g=d
f:if g==0{h=i
goto d
}
H= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l1))=H
h=4
d: *_i32(a,uint32(l1)+8)=h
c:m.G0=b+16
return
b:return
a:g=f
goto f
h:F=int64(*(*uint32)(unsafe.Add(a,_consts[126])))
if uint64(e)<uint64(F){goto j
}
k:g=0
goto f
j:B= *(*int32)(unsafe.Add(a,_consts[124]))
k=B+base.I32_wrap_i64(e)<<4
C=int32(*_u8(a,uint32(k)+8))
if C!=0{f=k
goto a
}
goto k
g:f=j
goto a
e:p= *_i32(a,uint32(d)+12)
if p!= -1{o=p
goto i
}
goto g
goto g
}
func Fn10463(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,v,w,c,x,i,y,z,j,A,B int32
var k,C,l,D,n,o,d,E,p,f,g,h int32
var e,F,G,H int64
_=z
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
s=Fn11538(m,r,8685424,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s== -1{goto c
}
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(u))
w= *(*int32)(unsafe.Add(a,_consts[122]))
c=Fn13504(m,v,8399737,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if c==0{goto c
}
i=2
y= *_i32(a,uint32(c))
if y==0{h=i
goto d
}
z=28089512
e= *_i64(a,uint32(c)+72)
j=0
A=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if A&4!=0{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[124]))
D= *(*int32)(unsafe.Add(a,_consts[125]))
n= *_i32(a,uint32(l+(D|base.I32_wrap_i64(e))<<2))
if n== -1{f=j
goto a
}
o=n
i:d=o+l
G= *_i64(a,uint32(d)+16)
if G!=e{goto e
}
E= *_i32(a,uint32(d)+24)
if E!=0{goto e
}
g=d
f:if g==0{h=i
goto d
}
H= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l1))=H
h=4
d: *_i32(a,uint32(l1)+8)=h
c:m.G0=b+16
return
b:return
a:g=f
goto f
h:F=int64(*(*uint32)(unsafe.Add(a,_consts[126])))
if uint64(e)<uint64(F){goto j
}
k:g=0
goto f
j:B= *(*int32)(unsafe.Add(a,_consts[124]))
k=B+base.I32_wrap_i64(e)<<4
C=int32(*_u8(a,uint32(k)+8))
if C!=0{f=k
goto a
}
goto k
g:f=j
goto a
e:p= *_i32(a,uint32(d)+12)
if p!= -1{o=p
goto i
}
goto g
goto g
}
func Fn10530(m*base.Module,l0 int32)int32{a:=m.M
var c,e,d,i,j,b,f,g,h int32
var k,l int64
c=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
if c!=0{goto b
}
e=l0
c:d=Fn11462(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if c==0{goto a
}
*_i32(a,uint32(d))=l0
j=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if j!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[129]))
if b==0{goto a
}
f= *_i32(a,uint32(b))
if f!=65{goto e
}
f:l= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+536)=l+base.I64_extend_i32_u(l0)
a:if c!=0{goto g
}
g=0
h:if d!=0{goto i
}
h=0
j:return d+h
b:e=l0+8
goto c
d:return 0
e:k= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+528)=k+1
if f==66{goto a
}
goto f
g:g=8
goto h
i:h=g
goto j
}
func Fn10787(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,c,o,p,q,r,s,d int32
var t,u,v,e,w int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto c
}
d:l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+116)
c=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+20)=c
p= *_i32(a,uint32(c)+4)
q= *_i32(a,uint32(p)+20)
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==1{goto e
}
e=0
f:w=m.G0
m.G0=w+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(i)+28)
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+20)=0
goto d
}
a:return 0
e:d= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(d)+4)
u= *_i32(a,uint32(t)+28)
m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
e=1
goto f
}
func Fn11080(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,y,z,A,d,o,p,q,r,i,b,j,c,k,B,C int32
var l,s,t,u,f,g,D,E,F,v,w,G,n,H,x,I int32
var J,K,L,e int32
_=J
h=0
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
d=A-16
m.G0=d
o= *(*int32)(unsafe.Add(a,_consts[130]))
if o==0{e=h
goto a
}
p=9166596
if l1==0{goto e
}
q=int32(*_u8(a,uint32(l0)))
if q!=0{goto f
}
u=p
g:f=u
g=0
b:D=Fn37838(m,g)
a=m.M
E=int32(*_u8(a,uint32(f)))
F=Fn37838(m,E)
a=m.M
v=D-F
h:if v==0{e=h
goto a
}
w=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if w==0{e=h
goto a
}
n=Fn11471(m,w)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(d)+12)=n
x= *(*int32)(unsafe.Add(a,_consts[131]))
if x==0{e=n
goto a
}
I=Fn37997(m,n)
a=m.M
J=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,3,l0,d+12,I,0)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
L= *_i32(a,uint32(d)+12)
e=L
a:m.G0=d+16
return e
d:base.Wasm_trap_unreachable()
for{}
e:v=0
goto h
f:r=1
i=l0+r
b=p
j=l1-r
c=q
i:k=int32(*_u8(a,uint32(b)))
if k==0{f=b
g=c
goto b
}
if j==0{f=b
g=c
goto b
}
if c!=k{goto j
}
k:l=1
s=b+l
t=int32(*_u8(a,uint32(i)))
if t!=0{i=i+l
b=s
j=j-l
c=t
goto i
}
u=s
goto g
j:B=Fn37838(m,c)
a=m.M
C=Fn37838(m,k)
a=m.M
if B!=C{f=b
g=c
goto b
}
goto k
c:return 0
}
func Fn11108(m*base.Module,l0 int32){a:=m.M
var c,g,h,b,d,i,e,j,k,f,l,n,o int32
if l0!=0{goto c
}
d:return
c:c= *_i32(a,uint32(l0)+20)
if c!=0{goto e
}
f:Fn13313(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(l0)+56))
if n==1{goto g
}
Fn11415(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+16)
b=h
d=c
h:i=int32(*_u8(a,uint32(b+8)))
if i==0{goto b
}
e= *_i32(a,uint32(b))
j=int32(*_u8(a,uint32(l0)+56))
if j==1{goto i
}
Fn11415(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:f=d-1
if f!=0{b=b+(32-g<<2&16)
d=f
goto h
}
goto f
i:Fn38023(m,e)
a=m.M
goto b
a:return
g:Fn38023(m,l0)
a=m.M
return
}
func Fn11167(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,h,c,d,i,e,j,f,k,l,n,o,p,q int32
var g int64
b= *_i32(a,uint32(l0)+4)
h=int32(*_u8(a,uint32(b)+8))
if h&32==0{goto b
}
f= *_i32(a,uint32(b)+4)
if 0<=f{goto c
}
k= *_i32(a,uint32(b))
l=Fn37948(m,k,base.I32_wrap_i64(l1),l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b))
p=Fn37949(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(l3))=base.I64_extend_i32_s(p)
return l
b:c=0
d= *_i32(a,uint32(l0)+116)
if d!=0{goto d
}
e=c
e:Fn11192(m,c,e,8,2,1,6,8782214,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return-1
d:i= *_i32(a,uint32(d)+20)
e=i
goto e
a:return 0
c:g=Fn14067(m,f,l1,l2)
a=m.M
if g!= -1{*_i64(a,uint32(l3))=g
return 0
}
return-1
}
func Fn11174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,l,n,o,p,q,r,s,t,u,v,c,f,w,d,g int32
var x,e,b,h,y,z,A,B,C,i,j,D int32
_,_=x,C
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l3&4096!=0{goto e
}
if l3&1024==0{goto f
}
g:v=m.G0
c=v-16
m.G0=c
f=Fn14097(m,l1,c+12,28254700,28254704,1)
a=m.M
if f== -1{goto h
}
w= *(*int32)(unsafe.Add(a,_consts[133]))
d=Fn37757(m,f,w,67117060)
a=m.M
if d== -1{e=0
goto a
}
g=Fn14072(m,d)
a=m.M
if g!=0{e=g
goto a
}
x=Fn14042(m,d)
a=m.M
e=0
a:b=e
i:m.G0=c+16
if b==0{goto b
}
h=Fn11205(m,23673068,b,0,l2)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if h!=0{i=h
goto j
}
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(b)+16)
Fn38023(m,A)
a=m.M
B= *_i32(a,uint32(b)+32)
Fn38023(m,B)
a=m.M
Fn38023(m,b)
a=m.M
C=Fn14042(m,z)
a=m.M
b:i=0
j:j=i
k:D=m.G0
m.G0=D+32
return j
d:base.Wasm_trap_unreachable()
for{}
e:o=23672848
p= *(*int32)(unsafe.Add(a,_consts[132]))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,o,l1,l2,l3,l4,l5)
a=m.M
s=m.ExcPending
if s==0{j=r
goto k
}
c:return 0
f:t=Fn10881(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if t!=0{goto b
}
goto g
h: *(*int32)(unsafe.Add(a,_consts[134]))=44
b=0
goto i
}
func Fn11175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,A,d,o,p,i,b,j,c,k,B,C,l,q,r,s int32
var f,g,D,E,F,t,u,G,H,I,n,v,w,J,K,x int32
var L,N,O,P,y,z,Q,h int32
e=0
A=m.G0
d=A-272
m.G0=d
o=9439286
p=int32(*_u8(a,uint32(l1)))
if p!=0{goto d
}
s=o
e:f=s
g=0
b:D=Fn37838(m,g)
a=m.M
E=int32(*_u8(a,uint32(f)))
F=Fn37838(m,E)
a=m.M
if D-F!=0{goto f
}
t=7
g:u=l1+t
G=Fn10881(m,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{h=e
goto c
}
I=m.G0
n=I-16
m.G0=n
v=Fn14097(m,u,n+12,28254700,28254704,1)
a=m.M
w= -1
if v==w{goto h
}
J= *(*int32)(unsafe.Add(a,_consts[133]))
K=Fn37760(m,v,J)
a=m.M
x=K
i:m.G0=n+16
if x== -1{goto j
}
y=1
z=0
Fn8856(m,y,z,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=y
c:m.G0=d+272
return h
d:i=l1+1
b=o
j=6
c=p
k:k=int32(*_u8(a,uint32(b)))
if k==0{f=b
g=c
goto b
}
if j==0{f=b
g=c
goto b
}
if c!=k{goto l
}
m:l=1
q=b+l
r=int32(*_u8(a,uint32(i)))
if r!=0{i=i+l
b=q
j=j-l
c=r
goto k
}
s=q
goto e
l:B=Fn37838(m,c)
a=m.M
C=Fn37838(m,k)
a=m.M
if B!=C{f=b
g=c
goto b
}
goto m
f:t=e
goto g
a:return 0
h: *(*int32)(unsafe.Add(a,_consts[134]))=44
x=w
goto i
j:if l2&8==0{h=e
goto c
}
L= *(*int32)(unsafe.Add(a,_consts[134]))
N=Fn10949(m,L,d+16,256)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d))=N
Fn11192(m,l0,l3,l2,2,1,24,8635152,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=e
goto c
}
func Fn11479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,d,l int32
var e int64
f=m.G0
b=f-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[116]))
g=int32(*_u8(a,uint32(c)+172))
h=1
*_u8(a,uint32(c)+172)=uint8(h)
e=base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
if 4294967296<=uint64(e){goto a
}
j=Fn11463(m,l0,base.I32_wrap_i64(e))
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
c:l= *(*int32)(unsafe.Add(a,_consts[116]))
*_u8(a,uint32(l)+172)=uint8(g)
m.G0=b+16
return d
a: *_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
Fn11410(m,1,9513995,b)
a=m.M
i=m.ExcPending
if i==0{d=0
goto c
}
b:return 0
}
func Fn11492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,k,c,d,f,e,l int32
var g int64
h=m.G0
b=h-16
m.G0=b
g=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
if int64(uint64(g)>>32)!=0{goto b
}
c=base.I32_wrap_i64(g)
d=Fn38022(m,c)
a=m.M
if d!=0{goto c
}
f=c
d:if f!=0{goto e
}
if c==0{e=d
goto a
}
base.MemoryFill(m,d,int32(0),c)
e=d
a:m.G0=b+16
return e
e:Fn11422(m)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
b:i= *(*int32)(unsafe.Add(a,_consts[116]))
j=int32(*_u8(a,uint32(i)+172))
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+8)=0
Fn11410(m,j,9513995,b)
a=m.M
k=m.ExcPending
if k==0{e=0
goto a
}
f:return 0
c:f=0
goto d
}
func Fn11550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var w,b,l,f,x,g,d,n,h,o,p,q,i,y,r,s int32
var t,z,c,A,B,C,D int32
var u,j,v,k,e,E int64
_,_=A,C
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+16)=4
*_i64(a,uint32(b)+8)=l3
l= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(l1)))
if 57<f{goto b
}
if f<=47{goto d
}
e:g=b+24
d=0
n=int32(*_u8(a,uint32(l1)))
h=base.B2i32(n==45)
o=l1+h
u=int64(*_i8(a,uint32(o)))
if base.B2i32(1<uint32(l2))&base.B2i32(u==48)!=0{c=d
goto a
}
if 19<l2-h{c=d
goto a
}
j=u-48
*_i64(a,uint32(g))=j
if n==45{goto f
}
p=1
g:if l2!=p{goto h
}
e=j
i:z=int32(*_u8(a,uint32(l1)))
if z==45{goto j
}
if e<0{c=d
goto a
}
k:c=1
a:if c==0{goto b
}
E= *_i64(a,uint32(b)+24)
A=Fn13303(m,l,E,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
l:m.G0=b+32
return
b:C=Fn13293(m,l,l1,l2,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
goto l
d:if f!=45{goto b
}
x=int32(*_u8(a,uint32(l1)+1))
if uint32((x-58)&255)<246{goto b
}
goto e
f:p=2
goto g
h:q=h^ -1+l2
v=j
i=o+1
m:y=int32(*_u8(a,uint32(i)))
r=y-48
if 9<uint32(r&255){c=d
goto a
}
k=v*10+base.I64_extend_i32_u(r)&255
*_i64(a,uint32(g))=k
s=1
t=q-s
if t!=0{q=t
v=k
i=i+s
goto m
}
e=k
goto i
j:if e-1<0{c=d
goto a
}
*_i64(a,uint32(g))=0-e
goto k
c:return
}
func Fn11552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,b,l,n,f,y,g,d,o,h,p,q,r,i,z,s int32
var t,u,A,c,B,C,D,E int32
var v,j,w,k,e,F int64
_,_=B,D
x=m.G0
b=x-32
m.G0=b
if l3!=0{goto d
}
l=2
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
k:A=int32(*_u8(a,uint32(l1)))
if A==45{goto l
}
if e<0{c=d
goto a
}
m:c=1
a:if c==0{goto b
}
F= *_i64(a,uint32(b)+24)
B=Fn13303(m,n,F,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
n:m.G0=b+32
return
d:l=3
goto e
b:D=Fn13293(m,n,l1,l2,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto n
f:if f!=45{goto b
}
y=int32(*_u8(a,uint32(l1)+1))
if uint32((y-58)&255)<246{goto b
}
goto g
h:q=2
goto i
j:r=h^ -1+l2
w=j
i=p+1
o:z=int32(*_u8(a,uint32(i)))
s=z-48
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
func Fn11553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64){a:=m.M
var w,b,l,f,x,g,d,n,h,o,p,q,i,y,r,s int32
var t,z,c,A,B,C,D int32
var u,j,v,k,e,E int64
_,_=A,C
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+16)=5
*_f64(a,uint32(b)+8)=l3
l= *_i32(a,uint32(l0))
f=int32(*_i8(a,uint32(l1)))
if 57<f{goto b
}
if f<=47{goto d
}
e:g=b+24
d=0
n=int32(*_u8(a,uint32(l1)))
h=base.B2i32(n==45)
o=l1+h
u=int64(*_i8(a,uint32(o)))
if base.B2i32(1<uint32(l2))&base.B2i32(u==48)!=0{c=d
goto a
}
if 19<l2-h{c=d
goto a
}
j=u-48
*_i64(a,uint32(g))=j
if n==45{goto f
}
p=1
g:if l2!=p{goto h
}
e=j
i:z=int32(*_u8(a,uint32(l1)))
if z==45{goto j
}
if e<0{c=d
goto a
}
k:c=1
a:if c==0{goto b
}
E= *_i64(a,uint32(b)+24)
A=Fn13303(m,l,E,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
l:m.G0=b+32
return
b:C=Fn13293(m,l,l1,l2,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
goto l
d:if f!=45{goto b
}
x=int32(*_u8(a,uint32(l1)+1))
if uint32((x-58)&255)<246{goto b
}
goto e
f:p=2
goto g
h:q=h^ -1+l2
v=j
i=o+1
m:y=int32(*_u8(a,uint32(i)))
r=y-48
if 9<uint32(r&255){c=d
goto a
}
k=v*10+base.I64_extend_i32_u(r)&255
*_i64(a,uint32(g))=k
s=1
t=q-s
if t!=0{q=t
v=k
i=i+s
goto m
}
e=k
goto i
j:if e-1<0{c=d
goto a
}
*_i64(a,uint32(g))=0-e
goto k
c:return
}
func Fn11747(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,g,q,r,s,h,d,e,f,t int32
var i,c,u,v,w,x int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,9324597,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
g= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(g)+17))
if q&16==0{goto e
}
f:h= *(*int32)(unsafe.Add(a,_consts[119]))
if h!=0{goto g
}
h:c=0
c:u= *_i32(a,uint32(b)+12)
Fn11748(m,c,u,0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
Fn11748(m,c,w,1,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+16
return
a:return
e:r=Fn11543(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
goto f
g:d=h
i:e= *_i32(a,uint32(d)+12)
if e!=0{goto j
}
d:i= *_i32(a,uint32(d)+32)
if i!=0{d=i
goto i
}
goto h
j:f= *_i32(a,uint32(e)+12)
t=int32(*_u8(a,uint32(e)))
if t!=1{c=f
goto c
}
if f!=0{c=f
goto c
}
goto d
goto d
}
func Fn11967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,c,b,g,h,i,j,k,d,l,e,n int32
f=m.G0
c=f-16
m.G0=c
*_i32(a,uint32(c)+12)=l4
b=Fn13851(m,0,l3,l4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[135])))
if h==1{goto c
}
d:j= *(*int32)(unsafe.Add(a,_consts[136]))
m.T0[j].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
l= *_i32(a,uint32(b))
e=l-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto e
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=c+16
return
a:return
c:Fn13613(m,l0,l1,l2,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto d
e:Fn38023(m,b)
a=m.M
goto b
}
func Fn12015(m*base.Module)int32{a:=m.M
var f,c,g,d,e,i,h,j,b int32
f= *(*int32)(unsafe.Add(a,_consts[137]))
if f!=0{b=f
goto a
}
c=0
g= *(*int32)(unsafe.Add(a,_consts[119]))
if g==c{b=c
goto a
}
d=g
c:e= *_i32(a,uint32(d)+12)
if e!=0{goto d
}
b:h= *_i32(a,uint32(d)+32)
if h!=0{d=h
goto c
}
b=c
a:return b
e:j= *_i32(a,uint32(e)+104)
b=j
goto a
d:i=int32(*_u8(a,uint32(e)))
if i!=1{goto e
}
goto b
goto b
}
func Fn12048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var l,c,n,o,p,q,d,e,r,s,t,f,g,u,h,i int32
var v,w,x,j,b,k int32
var y int64
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l3))=n+20
o= *_i32(a,uint32(l0)+12)
if o!=0{goto b
}
d=9844351
*_i32(a,uint32(l4))=d
e=d
c: *_i32(a,uint32(l5))=e
r= *_i32(a,uint32(l0)+12)
y= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(c)+8)=y
s=Fn11832(m,c+8,r)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
*_i32(a,uint32(l6))=s
if l2!=0{goto e
}
k=8926596
f: *_i32(a,uint32(l7))=k
m.G0=c+16
return
b: *_i32(a,uint32(l4))=9362338
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+4)
e=q+20
goto c
d:return
e:f=int32(*_u8(a,uint32(l2)+8))
if f==10{goto g
}
h=l2
i=f
h:switch i&255-2{case 0:goto i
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
default:j=8793884
}
x:b=j
a:k=b
goto f
v:j=8787396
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
o:v= *_i32(a,uint32(h))
w= *_i32(a,uint32(v)+16)
x= *_i32(a,uint32(w)+4)
b=x+20
goto a
g:g= *_i32(a,uint32(l2))
u=int32(*_u8(a,uint32(g)+16))
h=g+8
i=u
goto h
}
func Fn12141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,c,j,k,l,n,o,d,p,q int32
var e,f,g,r,s,h int64
i= *_i32(a,uint32(l1)+8)
b=l0+i
c= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(c)+8)
if j!=4{goto a
}
k= *_i32(a,uint32(b)+8)
if k!=4{goto a
}
l= *_i32(a,uint32(l1)+12)
e= *_i64(a,uint32(b))
f=1
g=e+f
if uint64(g)<=uint64(f){goto b
}
r= *_i64(a,uint32(c))
s=base.I64_rem_s(r,e)
h=s
c:d=l0+l
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=h
return l1+28
a:p=Fn12140(m,l0,l1,c,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
return p
b:if base.I32_wrap_i64(g)-1!=0{h=0
goto c
}
n=Fn12142(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
d:return 0
}
func Fn12143(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,j,k,l,n,o,d,p,q int32
var e,f,g,r,s,h int64
b= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+4)
c=l0+i
j= *_i32(a,uint32(c)+8)
if j!=4{goto a
}
k= *_i32(a,uint32(b)+8)
if k!=4{goto a
}
l= *_i32(a,uint32(l1)+12)
e= *_i64(a,uint32(b))
f=1
g=e+f
if uint64(g)<=uint64(f){goto b
}
r= *_i64(a,uint32(c))
s=base.I64_rem_s(r,e)
h=s
c:d=l0+l
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=h
return l1+28
a:p=Fn12140(m,l0,l1,c,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
return p
b:if base.I32_wrap_i64(g)-1!=0{h=0
goto c
}
n=Fn12142(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
d:return 0
}
func Fn12380(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,e,k,l,c,n,o,p,d,q,f,r,g int32
var s,t,u int32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
b=l0+h
i=int32(*_u8(a,uint32(b)+8))
if i==12{goto c
}
e=b
d:k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+32)
c=l0+l
n=int32(*_u8(a,uint32(c)+8))
if n==0{goto e
}
f:Fn12379(m,e,k,c,l1,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l1)+4)
d=l0+p
q=int32(*_u8(a,uint32(d)+9))
if q==0{goto b
}
f= *_i32(a,uint32(d))
r= *_i32(a,uint32(f))
g=r-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
s= *_i32(a,uint32(d))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u= *_i32(a,uint32(l0))
return u+56
c:j= *_i32(a,uint32(b))
e=j
goto d
e: *_i32(a,uint32(c)+8)=1
goto f
a:return 0
}
func Fn12392(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,j,k,f,l,b,n,o,g,p,q,c,r,h,s int32
var i,t,u,v int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
e=l0+d
j=int32(*_u8(a,uint32(e)+8))
if j!=0{goto c
}
Fn12090(m,d,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=28089048
d:l= *_i32(a,uint32(l1)+32)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n==12{goto e
}
g=b
f:Fn12390(m,l0+16,f,g,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+32)
c=l0+q
r=int32(*_u8(a,uint32(c)+9))
if r==0{goto b
}
h= *_i32(a,uint32(c))
s= *_i32(a,uint32(h))
i=s-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
t= *_i32(a,uint32(c))
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v= *_i32(a,uint32(l0))
return v+56
c:f=e
goto d
a:return 0
e:o= *_i32(a,uint32(b))
g=o
goto f
}
func Fn12463(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,g,b,h,c,i,j,k,l,n,o,p,q,r,e int32
f= *_i32(a,uint32(l1)+4)
d=l0+f
g= *_i32(a,uint32(l1)+8)
b=l0+g
h=int32(*_u8(a,uint32(b)+8))
if h==6{goto a
}
*_i32(a,uint32(l0))=l1
l=int32(*_u8(a,uint32(b)+8))
if l==0{goto b
}
c:o=Fn13655(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d+q<<2))=o
r= *_i32(a,uint32(l0))
e=r
e:return e+28
a:c= *_i32(a,uint32(b))
i=int32(*_u8(a,uint32(c)+4))
if i&64==0{goto f
}
g:k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d+k<<2))=c
e=l1
goto e
f:j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
goto g
b:Fn12086(m,l0)
a=m.M
n=m.ExcPending
if n==0{goto c
}
d:return 0
}
func Fn12738(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,d,e,f,b,k,g,l,n,o,h,p,q,i,r int32
var s int32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+4)
c=l0+j
d=int32(*_u8(a,uint32(c)+8))
if d!=8{goto d
}
b=c
e:k=int32(*_u8(a,uint32(b)+9))
if k!=0{goto f
}
g:Fn11994(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0))
return o
b:if h==0{goto h
}
c:i=0
Fn13876(m,i,8542591,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i:s= *_i32(a,uint32(l0))
return s
d:if d!=10{h=d
goto b
}
e= *_i32(a,uint32(c))
f=int32(*_u8(a,uint32(e)+16))
if f!=8{h=f
goto b
}
b=e+8
goto e
f:g= *_i32(a,uint32(b))
l= *_i32(a,uint32(g))
*_i32(a,uint32(g))=l+1
goto g
a:return 0
h:Fn12084(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[68]))
if q!=0{goto i
}
goto c
goto c
}
func Fn12931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,j,k,c int32
var l,d int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
e=int32(*_u8(a,uint32(b)+204))
if e&2!=0{goto b
}
Fn13803(m,b+56)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13803(m,b+72)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+80)=4
*_i32(a,uint32(b)+64)=1
l= *_i64(a,uint32(b)+112)
d=l+1
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+112)=d
j=int32(*_u8(a,uint32(l1)+27))
if j!=0{goto c
}
*_i32(a,uint32(b)+104)=0
d: *_i32(a,uint32(l0))=l1
return 1
b:f=Fn12917(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
c:k= *_i32(a,uint32(l1)+12)
c=l0+k
*_i32(a,uint32(b)+104)=c
*_i32(a,uint32(c)+8)=1
goto d
}
func Fn13022(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,c,b,k,l,d,e,n,o,p,f int32
_=k
g= *_i32(a,uint32(l1)+4)
h=int32(*_u8(a,uint32(g)+8))
if 2<=uint32(h){goto b
}
i= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+16)
c=j&3
if c==0{b=1
goto a
}
if c==1{b=2
goto a
}
b=3
a: *_i32(a,uint32(l0+i)+8)=b
k=27830836
l= *(*int32)(unsafe.Add(a,_consts[138]))
d=l-1
*(*int32)(unsafe.Add(a,_consts[138]))=d
e= *_i32(a,uint32(l1)+8)
if d==0{goto c
}
d:n=int32(*(*uint8)(unsafe.Add(a,_consts[139])))
if n==1{goto e
}
f=e
f:return f
b:return l1+28
c: *(*int32)(unsafe.Add(a,_consts[138]))=65536
m.Gophper.Yield(m)
a=m.M
goto d
e:o=Fn12112(m,l0,e)
a=m.M
p=m.ExcPending
if p==0{f=o
goto f
}
return 0
}
func Fn13023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,c,b,k,l,d,e,n,o,p,f int32
_=k
g= *_i32(a,uint32(l1)+4)
h=int32(*_u8(a,uint32(l0+g)+8))
if 2<=uint32(h){goto b
}
i= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+16)
c=j&3
if c==0{b=1
goto a
}
if c==1{b=2
goto a
}
b=3
a: *_i32(a,uint32(l0+i)+8)=b
k=27830836
l= *(*int32)(unsafe.Add(a,_consts[138]))
d=l-1
*(*int32)(unsafe.Add(a,_consts[138]))=d
e= *_i32(a,uint32(l1)+8)
if d==0{goto c
}
d:n=int32(*(*uint8)(unsafe.Add(a,_consts[139])))
if n==1{goto e
}
f=e
f:return f
b:return l1+28
c: *(*int32)(unsafe.Add(a,_consts[138]))=65536
m.Gophper.Yield(m)
a=m.M
goto d
e:o=Fn12112(m,l0,e)
a=m.M
p=m.ExcPending
if p==0{f=o
goto f
}
return 0
}
func Fn13274(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,d,e,l,h,n,f,g,o,i,c int32
b= *_i32(a,uint32(l0)+20)
j=int32(*_u8(a,uint32(l0)+8))
if j&4!=0{goto c
}
if uint32(b)<=uint32(l1){c=l1
goto a
}
n= *_i32(a,uint32(l0)+16)
f=n+l1<<5+8
g=l1
d:o=int32(*_u8(a,uint32(f)))
if o!=0{c=g
goto a
}
i=g+1
if b!=i{f=f+32
g=i
goto d
}
b:c=b
a:return c
c:if uint32(b)<=uint32(l1){c=l1
goto a
}
k= *_i32(a,uint32(l0)+16)
d=k+l1<<4+8
e=l1
e:l=int32(*_u8(a,uint32(d)))
if l!=0{c=e
goto a
}
h=e+1
if b!=h{d=d+16
e=h
goto e
}
goto b
goto b
}
func Fn13417(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,d,e,x,ad,y,ae,z,f,A,g,af,h,B int32
var C,i,j,D,ag,E,ah,F,k,G,l,ai,H,I,J,n int32
var o,K,aj,L,ak,N,p,O,q,c,b,r,P,Q,R,al int32
var S,T,U,V,W,s,X,Y,Z,aa,am,ab,t,ac int32
if l0==0{goto g
}
u= *_i32(a,uint32(l0)+16)
if u==4{goto h
}
h=u
i:if h==3{goto j
}
H=h
k:if H!=2{goto a
}
I=l0+20
J=8746113
if I==J{goto l
}
n=I
o=J
K=2
m:aj=int32(*_u8(a,uint32(n)))
L=int32(*_u8(a,uint32(aj)+uint32(_consts[140])))
ak=int32(*_u8(a,uint32(o)))
N=int32(*_u8(a,uint32(ak)+uint32(_consts[140])))
if L==N{goto n
}
q=L-N
b:if q!=0{goto a
}
return 1
g:return 0
h:v=l0+20
w=8879606
if v==w{goto o
}
d=v
e=w
x=4
p:ad=int32(*_u8(a,uint32(d)))
y=int32(*_u8(a,uint32(ad)+uint32(_consts[140])))
ae=int32(*_u8(a,uint32(e)))
z=int32(*_u8(a,uint32(ae)+uint32(_consts[140])))
if y==z{goto q
}
g=y-z
c:if g==0{goto r
}
af= *_i32(a,uint32(l0)+16)
h=af
goto i
o:g=0
goto c
s:g=0
goto c
q:f=1
A=x-f
if A!=0{d=d+f
e=e+f
x=A
goto p
}
goto s
r:return 1
a:c=l0+20
d:b=c+1
r=int32(*_i8(a,uint32(c)))
P=r&255
if P==32{c=b
goto d
}
if 4294967290<uint32(r-14){c=b
goto d
}
Q=1
switch P-43{case 0:R=Q
goto e
default:case 2:goto t
}
S=b-1
T=r
U=Q
u:V=0
W=T-48
if uint32(W)<=9{goto v
}
t=V
w:if U!=0{goto x
}
ac=t
y:return base.B2i32(ac!=0)
j:B=l0+20
C=8578816
if B==C{goto z
}
i=B
j=C
D=3
A:ag=int32(*_u8(a,uint32(i)))
E=int32(*_u8(a,uint32(ag)+uint32(_consts[140])))
ah=int32(*_u8(a,uint32(j)))
F=int32(*_u8(a,uint32(ah)+uint32(_consts[140])))
if E==F{goto B
}
l=E-F
f:if l==0{goto C
}
ai= *_i32(a,uint32(l0)+16)
H=ai
goto k
z:l=0
goto f
D:l=0
goto f
B:k=1
G=D-k
if G!=0{i=i+k
j=j+k
D=G
goto A
}
goto D
C:return 1
l:q=0
goto b
E:q=0
goto b
n:p=1
O=K-p
if O!=0{n=n+p
o=o+p
K=O
goto m
}
goto E
e:al=int32(*_i8(a,uint32(b)))
S=b
T=al
U=R
goto u
t:R=0
goto e
v:s=S+1
X=W
Y=V
F:Z=10
aa=Y*Z-X
am=int32(*_i8(a,uint32(s)))
ab=am-48
if uint32(ab)<uint32(Z){s=s+1
X=ab
Y=aa
goto F
}
t=aa
goto w
x:ac=0-t
goto y
}
func Fn13424(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,c,C,D,h,i,j,d,b,e,k,l,n,E int32
var o,p,q,r,s,f,t,u,v,w,F,x,g,y,G,H int32
var I,J,K,L int32
_,_=H,K
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
c=B-16
m.G0=c
if l1!=1{goto a
}
C=int32(*_u8(a,uint32(l0)+38))
if C!=1{goto a
}
D= *_i32(a,uint32(l0)+24)
i=D
f:j=i+20
d=j
b:b=d+1
e=int32(*_i8(a,uint32(d)))
k=e&255
if k==32{d=b
goto b
}
if 4294967290<uint32(e-14){d=b
goto b
}
l=1
switch k-43{case 0:n=l
goto c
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
y=g
l:if y== -1{goto m
}
*_i32(a,uint32(c))=j
J= *(*int32)(unsafe.Add(a,_consts[141]))
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,8635152,c)
a=m.M
L=m.ExcPending
if L!=0{goto n
}
d:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
a:h= *_i32(a,uint32(l0)+20)
if h==0{goto d
}
i=h
goto f
c:E=int32(*_i8(a,uint32(b)))
o=b
p=E
q=n
goto h
g:n=0
goto c
i:f=o+1
t=s
u=r
o:v=10
w=u*v-t
F=int32(*_i8(a,uint32(f)))
x=F-48
if uint32(x)<uint32(v){f=f+1
t=x
u=w
goto o
}
g=w
goto j
k:y=0-g
goto l
m:G= *(*int32)(unsafe.Add(a,_consts[99]))
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,9035563,9)
a=m.M
I=m.ExcPending
if I==0{goto d
}
n:return
}
func Fn13450(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,c,b,d,l,n,o,e,f,p,q,r int32
var s int32
var t int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(c)+48)
if b==0{goto e
}
n=1
*_u8(a,uint32(c)+52)=uint8(n)
o= *_i32(a,uint32(b)+64)
e= *_i32(a,uint32(o)+20)
if e==0{goto f
}
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(c)+48)
*_i64(a,uint32(r)+72)=0
a:s=m.G0
m.G0=s+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
e:d=0
Fn13876(m,d,9022345,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:t= *_i64(a,uint32(b)+72)
if t==0{goto a
}
f=0
Fn13876(m,f,8858025,f)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn13503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,b,p,I,J,f,c,g,h,q,r,K,L,N,s,O int32
var t,u,v,w,i,x,P,y,d,Q,j,k,l,z,A,R int32
var S,T,B,U,n,C,D,E,F,V,o,G,W,e int32
H=m.G0
b=H-32
m.G0=b
if l0==0{goto c
}
p= *_i32(a,uint32(l0)+16)
if p==l2{goto g
}
if l3!=p{goto c
}
J= *_i32(a,uint32(l0)+20)
e=J
b:m.G0=b+32
return e
c:f=0
if l1==f{e=f
goto b
}
c=b+28
g= *(*int32)(unsafe.Add(a,_consts[119]))
if g==0{goto h
}
h= *_i32(a,uint32(g)+12)
q=int32(*_u8(a,uint32(h)))
if q!=1{goto i
}
w=h
j:i= *_i32(a,uint32(w)+12)
if c!=0{goto k
}
l:if i==0{goto m
}
P= *_i32(a,uint32(i)+4)
d=P+20
a:Q= *_i32(a,uint32(b)+28)
j=0
k= *(*int32)(unsafe.Add(a,_consts[119]))
if k==j{o=j
goto d
}
l= *_i32(a,uint32(k)+12)
z=int32(*_u8(a,uint32(l)))
if z==1{F=l
goto e
}
A= *_i32(a,uint32(k))
R=int32(*_u8(a,uint32(A)+24))
if R&252==204{goto n
}
n=l
C=z
o:switch C-1{case 0:F=n
goto e
case 1:goto p
default:o=j
}
d:G=o
q: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=Q
*_i32(a,uint32(b))=d
Fn13878(m,8987082,b)
a=m.M
W=m.ExcPending
if W!=0{goto r
}
e=f
goto b
g:I= *_i32(a,uint32(l0)+20)
e=I
goto b
f:y=9844351
*_i32(a,uint32(c))=y
d=y
goto a
h:if c!=0{goto f
}
d=9844351
goto a
s:if c!=0{goto f
}
d=9844351
goto a
i:r= *_i32(a,uint32(g))
K=int32(*_u8(a,uint32(r)+24))
if K&252==204{goto t
}
t=h
u=q
u:v=1
if uint32(v)<uint32((u-v)&255){goto s
}
w=t
goto j
t:L= *(*int32)(unsafe.Add(a,_consts[142]))
N= *_i32(a,uint32(r)+16)
s= *_i32(a,uint32(L+N<<2))
O=int32(*_u8(a,uint32(s)))
t=s
u=O
goto u
k:if i!=0{goto v
}
x=9844351
w: *_i32(a,uint32(c))=x
goto l
v:x=9362338
goto w
m:d=9844351
goto a
e:V= *_i32(a,uint32(F)+8)
o=V+20
goto d
p:D= *_i32(a,uint32(n)+8)
if D!=0{goto x
}
E=8749315
y:G=E
goto q
n:S= *(*int32)(unsafe.Add(a,_consts[142]))
T= *_i32(a,uint32(A)+16)
B= *_i32(a,uint32(S+T<<2))
U=int32(*_u8(a,uint32(B)))
n=B
C=U
goto o
x:E=D+20
goto y
r:return 0
}
func Fn13760(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,h,b,c,i,f,j,g int32
var d int64
e=0
d=0
*_i64(a,uint32(l0)+28)=d
*_i32(a,uint32(l0)+36)=e
*_i64(a,uint32(l0)+20)=d
*_i64(a,uint32(l0)+12)=d
*_i64(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=l1
h=1
*_u8(a,uint32(l0)+28)=uint8(h)
if l2!=0{goto a
}
g=e
b: *_i32(a,uint32(l0)+20)=g
return
a:b=Fn37997(m,l2)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto d
}
e:j=0
*_u8(a,uint32(b+f))=uint8(j)
g=c
goto b
c:return
d:base.MemoryCopy(m,f,l2,b)
goto e
}
func Fn13761(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c,d,f,e,g int32
b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
if l1==0{*_i32(a,uint32(l0)+20)=0
return
}
c=Fn37997(m,l1)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{return
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if c!=0{base.MemoryCopy(m,e,l1,c)
}else{}
g=0
*_u8(a,uint32(c+e))=uint8(g)
*_i32(a,uint32(l0)+20)=d
return
}
func Fn13868(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,w,x,y,z,l,f,n,g,h,A,o,B,b,p,q int32
var c,i,C,r,d,D,E,F,G,H,s,I,J,j,e,t int32
var K,u,L,N int32
var v int64
if base.I32_popcnt(l0)!=1{goto a
}
k=base.I32_ctz(l0)
if 14<uint32(k){goto a
}
if int32(1)<<(uint(k)%32)&30671==0{goto a
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
if w!=0{goto g
}
z= *(*int32)(unsafe.Add(a,_consts[119]))
if base.B2i32(z!=0)==0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[137]))
if l!=0{b=l
goto c
}
f=0
n= *(*int32)(unsafe.Add(a,_consts[119]))
if n==f{b=f
goto c
}
g=n
h:h= *_i32(a,uint32(g)+12)
if h!=0{goto i
}
j:o= *_i32(a,uint32(g)+32)
if o!=0{g=o
goto h
}
b=f
c: *_i32(a,uint32(l1))=b
p=0
v= *(*int64)(unsafe.Add(a,_consts[144]))
if v== -1{goto k
}
e=base.I32_wrap_i64(v)
d:t=e
l: *_i32(a,uint32(l2))=t
K= *_i32(a,uint32(l1))
if K==0{goto e
}
m:return
e:L= *(*int32)(unsafe.Add(a,_consts[92]))
N= *_i32(a,uint32(L)+44)
*_i32(a,uint32(l1))=N
goto m
a:u=0
*_i32(a,uint32(l2))=u
*_i32(a,uint32(l1))=u
goto e
g:x= *(*int32)(unsafe.Add(a,_consts[145]))
*_i32(a,uint32(l1))=x
y= *(*int32)(unsafe.Add(a,_consts[146]))
t=y
goto l
n:B= *_i32(a,uint32(h)+104)
b=B
goto c
i:A=int32(*_u8(a,uint32(h)))
if A!=1{goto n
}
goto j
k:q= *(*int32)(unsafe.Add(a,_consts[119]))
if q==0{j=p
goto f
}
c=q
o:i= *_i32(a,uint32(c)+12)
if i!=0{goto p
}
q:r= *_i32(a,uint32(c)+32)
if r!=0{c=r
goto o
}
j=p
f:e=j
goto d
r:d= *_i32(a,uint32(c))
if d==0{goto s
}
F= *(*int32)(unsafe.Add(a,_consts[68]))
if F==0{goto b
}
G=int32(*_u8(a,uint32(d)+24))
if G!=149{goto b
}
H= *_i32(a,uint32(d)+20)
if H!=0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[147]))
if s==0{goto b
}
I= *_i32(a,uint32(s)+20)
e=I
goto d
p:C=int32(*_u8(a,uint32(i)))
if C!=1{goto r
}
goto q
s:D= *_i32(a,uint32(i)+68)
E= *_i32(a,uint32(D)+20)
e=E
goto d
b:J= *_i32(a,uint32(d)+20)
j=J
goto f
}
func Fn13948(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,f,g,h,i,d,j,k,l int32
var e int64
b= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(b)+228)
e= *(*int64)(unsafe.Add(a,_consts[148]))
if e<=0{goto a
}
if!(uint32(l2+c)<=uint32(base.I32_wrap_i64(e))){f=257
*_u16(a,uint32(b)+44)=uint16(f)
g=int32(*_u16(a,uint32(l0)+14))
h=int32(*_u16(a,uint32(l0)+12))
*_i32(a,uint32(b)+68)=g+h*100
return 1
}
a:i= *_i32(a,uint32(b)+224)
d=Fn11468(m,i,1,c,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(b)+224)=d
if l2!=0{goto c
}
d:l= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b)+228)=l+l2
return 0
b:return 0
c:k= *_i32(a,uint32(b)+228)
base.MemoryCopy(m,d+k,l1,l2)
goto d
}
func Fn14012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b int32
var c,d,g,h int64
if 16<=uint32(l0){*(*int32)(unsafe.Add(a,_consts[134]))=28
return-1
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
if e==0{base.MemoryFill(m,int32(28118064),int32(255),int32(256))
c=1024
*(*int64)(unsafe.Add(a,_consts[150]))=c
*(*int64)(unsafe.Add(a,_consts[151]))=c
d=8388608
*(*int64)(unsafe.Add(a,_consts[152]))=d
*(*int64)(unsafe.Add(a,_consts[153]))=d
f=1
*(*uint8)(unsafe.Add(a,_consts[149]))=uint8(f)
}else{}
b=l0<<4
g= *_i64(a,uint32(b)+uint32(_consts[154]))
*_i64(a,uint32(l1)+8)=g
h= *_i64(a,uint32(b)+uint32(_consts[155]))
*_i64(a,uint32(l1))=h
return 0
}
func Fn14079(m*base.Module,l0 int32)int32{b:=m.M
var f,a,c,g,h,i,d int32
var e int64
f=m.G0
a=f-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=0
e=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
*(*int64)(unsafe.Add(b,uint32(a)+8))=e
*(*int64)(unsafe.Add(b,uint32(a)))=e
b:c=m.Gophper.Proc_wait(m,int32(-1),int32(0),a+28,a)
b=m.M
if c== -27{goto c
}
if 0<=c{goto d
}
e: *(*int32)(unsafe.Add(b,_consts[134]))=0-c
d= -1
a:m.G0=a+32
return d
d:if l0==0{d=c
goto a
}
if c==0{d=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+28))
*(*int32)(unsafe.Add(b,uint32(l0)))=i
d=c
goto a
c:g=Fn14117(m)
b=m.M
h=m.ExcPending
if h!=0{goto f
}
if g!=0{goto b
}
goto e
f:return 0
}
func Fn14150(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,b,h,i,e,j,k,l,n,c,d,t,u,f int32
var v,g,w,x int32
var o,p int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
o=base.I64_extend_i32_u(l0)<<2
if int64(uint64(o)>>32)==0{goto f
}
Fn14151(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
g:x=m.G0
m.G0=x+32
return g
f:b=base.I32_wrap_i64(o)
h= *(*int32)(unsafe.Add(a,_consts[156]))
if h==10090{goto h
}
f=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{g=f
goto c
}
base.MemoryFill(m,f,int32(0),b)
g=f
c:goto g
h:i=1
if uint32(b)<=uint32(i){goto i
}
e=b
j:j=1
k=0
if e==k{c=k
goto d
}
p=base.I64_extend_i32_u(e)*base.I64_extend_i32_u(j)
l=base.I32_wrap_i64(p)
if uint32(e|j)<65536{c=l
goto d
}
if base.I32_wrap_i64(int64(uint64(p)>>32))!=0{goto k
}
n=l
l:c=n
d:d=Fn38022(m,c)
a=m.M
if d==0{goto b
}
t=int32(*_u8(a,uint32(d-4)))
if t&3==0{goto b
}
if c==0{goto b
}
base.MemoryFill(m,d,int32(0),c)
b:if d!=0{g=d
goto c
}
Fn14149(m,9722699)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:e=i
goto j
k:n= -1
goto l
a:return 0
}
func Fn14509(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,g,b,h,s,i,c,j,d,e,t,k,u int32
var l,f,v,n,w int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l0)+uint32(_consts[157]))
if uint32(r-4)<4294967293{goto a
}
g= *_i32(a,uint32(l1)+20)
if g!=0{goto e
}
f:c=0
g:if c==0{goto a
}
j= *_i32(a,uint32(c)+24)
if j==0{goto a
}
d=j
h:e=int32(*_i8(a,uint32(d)))
if e==0{goto a
}
if uint32(e)<=127{goto i
}
k=0
j:if k!=0{d=d+1
goto h
}
Fn14610(m,l0,l1,723)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:l= *_i32(a,uint32(l1)+12)
if l!=0{goto k
}
c:w=m.G0
m.G0=w+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=g
l:h= *_i32(a,uint32(b)+4)
if h==0{goto m
}
s= *_i32(a,uint32(h))
if s==145{c=b
goto g
}
m:i= *_i32(a,uint32(b))
if i!=0{b=i
goto l
}
goto f
i:t= *_i32(a,uint32(e<<2)+uint32(_consts[158]))
k=int32(uint32(t)>>3)&1
goto j
b:return
k:f=l
n:Fn14509(m,l0,f)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
n= *_i32(a,uint32(f)+8)
if n!=0{f=n
goto n
}
goto c
goto c
}
func Fn14520(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,d,c,a,f int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[157])))
if uint32(e-4)<4294967293{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if d==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(d)))
switch c-52{case 0:a=685
goto b
case 1:goto c
case 2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23:goto a
case 24:goto d
default:}
if c==94{goto e
}
if c!=6{goto a
}
a=686
b:Fn14610(m,l0,l1,a)
b=m.M
f=m.ExcPending
if f!=0{goto f
}
a:return
c:a=689
goto b
e:a=688
goto b
d:a=687
goto b
f:return
}
func Fn14586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,j,k,l,a,e,n,g,o,p,f,h,i,b,q int32
d=0
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
if l1==0{b=d
goto a
}
a=l1
f:e=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l0,a,l3)
c=m.M
n=m.ExcPending
if n!=0{goto b
}
g= *(*int32)(unsafe.Add(c,uint32(a)+12))
if g==0{f=e
goto c
}
if e&-3!=0{f=e
goto c
}
o=Fn14586(m,l0,g,l2,l3)
c=m.M
p=m.ExcPending
if p!=0{goto b
}
f=o
c:switch f-2{case 0,1:b=d
goto a
case 2:h=a
goto g
case 3:goto d
default:}
h=a+8
g:i= *(*int32)(unsafe.Add(c,uint32(h)))
if i!=0{a=i
goto f
}
b=d
a:q=m.G0
m.G0=q+32
return b
e:base.Wasm_trap_unreachable()
for{}
d:b=5
goto a
b:return 0
goto d
}
func Fn15091(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,h,b,n,i,o,p,q,j,r,s,k,l int32
var t,c int32
d=115
if l0==0{c=d
goto a
}
if l1==0{c=d
goto a
}
if l2<0{goto b
}
b=l2
c:if b==0{goto d
}
n= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
if uint32(n-i)<=uint32(b){goto e
}
j=i
f:if b!=0{goto g
}
h:s= *_i32(a,uint32(l0)+4)
k=s+b
*_i32(a,uint32(l0)+4)=k
l=0
t= *_i32(a,uint32(l0))
*_u8(a,uint32(t+k))=uint8(l)
c=l
a:return c
b:if l1==0{goto i
}
e=Fn37997(m,l1)
a=m.M
f=0
if f<e{goto j
}
g=f
k:h=g
l:b=h
goto c
i:h=0
goto l
j:g=e
goto k
d:return 0
e:o=Fn15090(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto m
}
if o<0{goto n
}
q= *_i32(a,uint32(l0)+4)
j=q
goto f
m:return 0
n:return 2
g:r= *_i32(a,uint32(l0))
base.MemoryCopy(m,r+j,l1,b)
goto h
}
func Fn15273(m*base.Module,l0 int32){a:=m.M
var c,b,n,e,f,d,o,g,p,h,i,j,k,l,q,r int32
c=0
if l0==c{goto b
}
*_i32(a,uint32(l0)+172)= -1
e=2
*_i32(a,uint32(l0)+84)=e
*_i32(a,uint32(l0)+212)=e
*_i32(a,uint32(l0)+12)=0
f= *_i32(a,uint32(l0)+496)
if f!=0{goto c
}
d= *_i32(a,uint32(l0))
o= *_i32(a,uint32(d)+108)
if o== -554844497{goto d
}
a:p= *_i32(a,uint32(d)+88)
h=0
i=p
e:j=h
k=i
l=4
f:q= *_i32(a,uint32(l0+l))
Fn15147(m,j,k,q,1,l0+384)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
return
b:b=0
Fn15147(m,b,b,b,1,b)
a=m.M
n=m.ExcPending
if n==0{return
}
g:return
c:j=f
k=c
l=500
goto f
d:g= *_i32(a,uint32(d)+124)
if g!=0{h=g
i=c
goto e
}
goto a
goto a
}
func Fn15362(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,i,j,k,c,d int32
b= *_i32(a,uint32(l0)+20)
if b!=0{e= *_i32(a,uint32(l0)+4)
if e==2{f= *_i32(a,uint32(b)+44)
if f!=l0{}else{g= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+44)=g
}
}else{h= *_i32(a,uint32(b)+12)
if l0==h{i= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+12)=i
}else{}
j= *_i32(a,uint32(b)+16)
if j!=l0{}else{k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=k
}
}
*_i32(a,uint32(l0)+20)=0
}else{}
c= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(l0)+24)
if d!=0{*_i32(a,uint32(d)+28)=c
}else{}
if c!=0{*_i32(a,uint32(c)+24)=d
}else{}
*_i64(a,uint32(l0)+24)=0
return
}
func Fn15383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,e,i,b,j,k,f,d int32
c=0
if l0==c{d=c
goto a
}
if l2==0{d=c
goto a
}
g= *_i32(a,uint32(l0)+4)
switch g-1{case 0:goto c
default:d=c
case 8,10,12:e=l1
goto b
}
a:return d
b:i= *_i32(a,uint32(l0)+32)
b=Fn15380(m,i,e,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if b==0{d=c
goto a
}
*_i32(a,uint32(b)+20)=l0
k= *_i32(a,uint32(l0)+12)
if k==0{goto e
}
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(f)+24)=b
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(l0)+16)=b
f:d=b
goto a
c:if l1!=0{e=l1
goto b
}
h= *_i32(a,uint32(l0)+36)
e=h
goto b
d:return 0
e: *_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
goto f
}
func Fn15597(m*base.Module,l0 int32,l1 int32)int32{r:=m.M
var e,f,b,c,g,h,d,s,j,k,a,l,n,o,p,q int32
var i int32
e=0
if l0==e{i=e
goto b
}
if l1<=0{i=e
goto b
}
f=l1
b=l0
c:c=int32(*(*uint8)(unsafe.Add(r,uint32(b))))
if c==0{n=b
goto d
}
g=b+1
if 0<=base.I32_extend8_s(c){a=g
goto a
}
if c&64==0{a=g
goto a
}
h=c
d=g
e:s=int32(*(*uint8)(unsafe.Add(r,uint32(d))))
if s==0{a=d
goto a
}
j=1
k=d+j
if h&32!=0{h=h<<(uint(j)%32)
d=k
goto e
}
a=k
a:l=1
if l<f{f=f-l
b=a
goto c
}
n=a
d:o=n-l0
p=0
if p<o{goto f
}
q=p
g:i=q
b:return i
f:q=o
goto g
}
func Fn15599(m*base.Module,l0 int32,l1 int32)int32{n:=m.M
var c,h,d,a,i,j,e,b,k,o,f,l,g int32
c=0
if l0==c{g=c
goto a
}
if l1<0{g=c
goto a
}
if l1==0{goto c
}
h=l1
d=l0
d:a=int32(*(*uint8)(unsafe.Add(n,uint32(d))))
if a==0{goto e
}
i=d+1
if 0<=base.I32_extend8_s(a){f=i
goto b
}
j=192
if a&j!=j{goto f
}
e=a
b=i
g:if e&64==0{f=b
goto b
}
k=1
o=int32(*(*int8)(unsafe.Add(n,uint32(b))))
if o< -64{e=e<<(uint(k)%32)
b=b+k
goto g
}
return 0
a:return g
c:return l0
h:g=f
goto a
e:return 0
b:l=h-1
if l!=0{h=l
d=f
goto d
}
goto h
f:return 0
}
func Fn15616(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,f,u,P,b,Q,v,R,w,p,x,j,S,k,T,y int32
var z,U,V,W,X,Y,h,A,q,B,Z,C,c,D,aa,ab int32
var r,g,d,ac,E,ad,F,s,G,l,ae,n,af,H,I,ag int32
var ah,ai,aj,ak,i,J,t,K,al,L,e,N,o int32
var am,an,ao int64
O=m.G0
f=O-32
m.G0=f
u=1
if l0==0{o=u
goto c
}
if l1==0{o=u
goto c
}
P= *_i32(a,uint32(l1)+4)
if P!=18{goto g
}
am= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(f)+24)=am
an= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(f)+16)=an
ao= *_i64(a,uint32(l1))
*_i64(a,uint32(f)+8)=ao
if l2==0{goto h
}
aa= *_i32(a,uint32(l2)+4)
if aa!=2{r=l2
goto f
}
ab= *_i32(a,uint32(l2)+20)
r=ab
f: *_i32(a,uint32(f)+8)=r
g=f+8
d=0
if l0==d{e=d
goto a
}
if g==0{e=d
goto a
}
ac= *_i32(a,uint32(g)+4)
if ac!=18{goto i
}
F= *_i32(a,uint32(l0))
if F<=0{e=d
goto a
}
s=d
G=d
l=F
j:ae= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(ae+s))
af= *_i32(a,uint32(n)+4)
if af!=18{i=l
goto d
}
H=1
if g==n{e=H
goto a
}
I= *_i32(a,uint32(g))
if I==0{i=l
goto d
}
ag= *_i32(a,uint32(n))
if ag!=I{i=l
goto d
}
ah= *_i32(a,uint32(g)+12)
ai= *_i32(a,uint32(n)+12)
aj=Fn15581(m,ah,ai)
a=m.M
if aj!=0{e=H
goto a
}
ak= *_i32(a,uint32(l0))
i=ak
d:J=G+1
if J<i{s=s+4
G=J
l=i
goto j
}
N=0
k:o=N
c:m.G0=f+32
return o
g:b=0
if l0==b{c=b
goto b
}
if l1==0{c=b
goto b
}
Q= *_i32(a,uint32(l1)+4)
if Q!=18{goto l
}
w= *_i32(a,uint32(l0))
if w<=0{c=b
goto b
}
p=b
x=b
j=w
m:S= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(S+p))
T= *_i32(a,uint32(k)+4)
if T!=18{h=j
goto e
}
y=1
if l1==k{c=y
goto b
}
z= *_i32(a,uint32(l1))
if z==0{h=j
goto e
}
U= *_i32(a,uint32(k))
if U!=z{h=j
goto e
}
V= *_i32(a,uint32(l1)+12)
W= *_i32(a,uint32(k)+12)
X=Fn15581(m,V,W)
a=m.M
if X!=0{c=y
goto b
}
Y= *_i32(a,uint32(l0))
h=Y
e:A=x+1
if A<h{p=p+4
x=A
j=h
goto m
}
D=0
n:o=D
goto c
b:D=c
goto n
o:q=R
B=v
p:Z= *_i32(a,uint32(q))
if l1!=Z{goto q
}
c=1
goto b
l:v= *_i32(a,uint32(l0))
if v<=0{c=b
goto b
}
R= *_i32(a,uint32(l0)+8)
goto o
q:C=B-1
if C!=0{q=q+4
B=C
goto p
}
c=b
goto b
h:r=0
goto f
a:N=e
goto k
r:t=ad
K=E
s:al= *_i32(a,uint32(t))
if g!=al{goto t
}
e=1
goto a
i:E= *_i32(a,uint32(l0))
if E<=0{e=d
goto a
}
ad= *_i32(a,uint32(l0)+8)
goto r
t:L=K-1
if L!=0{t=t+4
K=L
goto s
}
e=d
goto a
}
func Fn15720(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,r,s,g,h,i,j,k,l,n,o,p,q int32
var d int32
b=0
if l0==b{return-1
}
e= *_i32(a,uint32(l0)+64)
if e==0{d=b
}else{f= *_i32(a,uint32(l0)+68)
if f!=0{c=f
}else{c=e
}
r= *_i32(a,uint32(c)+4)
if r!=1{d=b
}else{s= *_i32(a,uint32(l0)+16)
switch s-2{case 0,2:d=b
default:g= *_i32(a,uint32(c)+44)
if g==0{l=b
}else{h=g
i=b
for{j=i+1
k= *_i32(a,uint32(h)+24)
if k!=0{h=k
i=j
continue
}
break
break
}
l=j
}
n=c+48
o=l-1
for{p=o+1
q= *_i32(a,uint32(n))
if q!=0{n=q
o=p
continue
}
break
break
}
d=p
}
}
}
return d
}
func Fn15840(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,d,g,h,i,f,j,a int32
c= -1
if l0==0{a=c
goto a
}
if l1==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+84))
if e==0{a=c
goto a
}
d=l1
c:g=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
switch g{case 0:goto d
default:case 9,10,13,32:goto e
}
h=Fn15741(m,e,8450980,l0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if 0<=h{a=1
goto a
}
f=0
Fn15828(m,l0,39,9608182,f,f)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
return-1
a:return a
d:a=1
goto a
e:d=d+1
goto c
b:return 0
}
func Fn15891(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,h,i,j,k,c,l,n,d,b,o,p,q,r int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if l0==0{goto b
}
h=Fn15578(m,9716496)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn15592(m,h,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=Fn15592(m,j,9822789)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
switch n-1{case 0:goto e
case 1:d=1818
goto c
default:}
f:if c==0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r=m.G0
m.G0=r+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c:b=0
Fn15894(m,l0,2,d,b,b,c,l1,b,b,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto f
e:d=3069
goto c
}
func Fn15900(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,e,k,f,l,b,n,o,p,g,q,r,c,h int32
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:if l1==0{goto e
}
e=Fn15578(m,8391101)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=e
f=Fn15592(m,e,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0))=f
b=Fn15592(m,f,8390771)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0))=b
if l2==0{g=b
goto b
}
o=Fn15592(m,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=o
f: *_i32(a,uint32(l0))=c
h=c
g:return h
c:i= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[i].(func(*base.Module,int32))(m,d)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0))=0
goto d
}
a:return 0
b:q=Fn15592(m,g,9542285)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
goto f
e:if l2!=0{h=l2
goto g
}
g=0
goto b
}
func Fn15940(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,u,ae,bs,af,l,n,g,ag,ah,ai,aj,ak,al,v int32
var am,an,w,ao,ap,x,aq,ar,as,at,y,z,A,B,au,av int32
var C,aw,ax,ay,b,az,D,aA,bt,bu,bv,bw,bx,by,aB,E int32
var F,aC,bz,c,aD,bA,aE,o,k,h,aF,aG,aH,aI,aJ,aK int32
var G,aL,aM,H,aN,aO,I,aP,aQ,aR,aS,J,K,L,N,aT int32
var aU,O,aV,aW,aX,d,aY,P,aZ,bB,bC,bD,bE,bF,bG,a0 int32
var Q,R,a1,bH,e,bI,p,i,a2,a3,a4,a5,a6,a7,S,a8 int32
var a9,T,ba,bb,U,bc,bd,be,bf,V,W,X,Y,bg,bh,Z int32
var bi,bj,bk,f,bl,aa,bm,bJ,bK,bL,bM,bN,bO,bn,ab,ac int32
var bo,bP,j,bQ,bR,bS,bp,bT,bU,bV,bq,br,bW,bX,bY,ad int32
var q,r int32
switch l1-14{case 0:goto q
default:r=0
case 3:goto r
}
e:return r
q:if l0==0{goto s
}
if l2==0{goto t
}
bQ= *_i32(a,uint32(l0)+4)
bR=Fn15581(m,l3,bQ)
a=m.M
if bR!=0{goto u
}
v:bT= *_i32(a,uint32(l0)+48)
bU=Fn15184(m,bT)
a=m.M
if bU<2{goto w
}
bV= *_i32(a,uint32(l0)+48)
if l3!=0{goto x
}
bq=9582942
y:br=Fn15177(m,bV,bq)
a=m.M
if br==0{ad=0
goto m
}
bW= *_i32(a,uint32(br)+52)
bX= *_i32(a,uint32(bW)+40)
bY=Fn15177(m,bX,l2)
a=m.M
ad=bY
m:q=ad
f:r=q
goto e
r:if l0==0{goto z
}
if l2==0{goto A
}
s= *_i32(a,uint32(l0)+4)
if l3==s{goto B
}
if l3==0{goto C
}
if s==0{goto D
}
t=l3
u=s
E:ae=int32(*_u8(a,uint32(t)))
bs=int32(*_u8(a,uint32(u)))
if ae!=bs{goto F
}
af=1
if ae!=0{t=t+af
u=u+af
goto E
}
l=1
d:if l!=0{goto G
}
H:aD= *_i32(a,uint32(l0)+48)
if aD==0{goto I
}
bA= *_i32(a,uint32(aD)+8)
aE=bA
J:if aE<2{goto K
}
o= *_i32(a,uint32(l0)+48)
if l3!=0{goto L
}
k=9582942
M:h=0
if o==h{e=h
goto a
}
if k==0{e=h
goto a
}
aF= *_i32(a,uint32(o)+4)
if aF==0{e=h
goto a
}
aG= *_i32(a,uint32(o)+16)
aH=base.I32_rotl(aG,int32(15))
aI=aG^15104
aJ=int32(*_u8(a,uint32(k)))
if aJ!=0{goto N
}
I=aI
aP=aH
O:aQ= *_i32(a,uint32(o))
aR=I*81
aS=7
J=5
K=base.I32_rotl(aR+base.I32_rotl(aP+I*9,aS)*J,aS)*J
L=K^aR+base.I32_rotl(K,int32(14))
N=L^K+base.I32_rotl(L,int32(26))
aT=N^L+base.I32_rotl(N,J)
aU=aT^N+base.I32_rotl(aT,int32(24))
O=aF-1
aV=aU&O
aW=aQ+aV*20
aX= *_i32(a,uint32(aW))
if aX==0{e=h
goto a
}
d=aW
aY=aX
P=0
P:if aY!=aU|-2147483648{goto g
}
aZ= *_i32(a,uint32(d)+4)
bB= *_i32(a,uint32(o)+12)
if bB==0{goto h
}
if k!=aZ{goto h
}
bC= *_i32(a,uint32(d)+8)
if bC!=0{goto h
}
bD= *_i32(a,uint32(d)+12)
if bD==0{goto n
}
h:bE=Fn37990(m,aZ,k)
a=m.M
if bE!=0{goto g
}
bF= *_i32(a,uint32(d)+8)
if bF!=0{goto g
}
bG= *_i32(a,uint32(d)+12)
if bG==0{goto n
}
g:a0=P+(aV+1)
if a0&O!=0{goto Q
}
Q=aQ
R:R= *_i32(a,uint32(Q))
if R==0{e=h
goto a
}
a1=P+1
if uint32(a1)<=uint32((a0-R)&O){d=Q
aY=R
P=a1
goto P
}
e=h
a:if e==0{r=0
goto e
}
bI= *_i32(a,uint32(e)+52)
p= *_i32(a,uint32(bI)+56)
i=0
if p==i{j=i
goto b
}
if l2==0{j=i
goto b
}
a2= *_i32(a,uint32(p)+4)
if a2==0{j=i
goto b
}
a3= *_i32(a,uint32(p)+16)
a4=base.I32_rotl(a3,int32(15))
a5=a3^15104
a6=int32(*_u8(a,uint32(l2)))
if a6!=0{goto S
}
U=a5
bc=a4
T:bd= *_i32(a,uint32(p))
be=U*81
bf=7
V=5
W=base.I32_rotl(be+base.I32_rotl(bc+U*9,bf)*V,bf)*V
X=W^be+base.I32_rotl(W,int32(14))
Y=X^W+base.I32_rotl(X,int32(26))
bg=Y^X+base.I32_rotl(Y,V)
bh=bg^Y+base.I32_rotl(bg,int32(24))
Z=a2-1
bi=bh&Z
bj=bd+bi*20
bk= *_i32(a,uint32(bj))
if bk==0{j=i
goto b
}
f=bj
bl=bk
aa=0
U:if bl!=bh|-2147483648{goto i
}
bm= *_i32(a,uint32(f)+4)
bJ= *_i32(a,uint32(p)+12)
if bJ==0{goto j
}
if l2!=bm{goto j
}
bK= *_i32(a,uint32(f)+8)
if bK!=0{goto j
}
bL= *_i32(a,uint32(f)+12)
if bL==0{goto o
}
j:bM=Fn37990(m,bm,l2)
a=m.M
if bM!=0{goto i
}
bN= *_i32(a,uint32(f)+8)
if bN!=0{goto i
}
bO= *_i32(a,uint32(f)+12)
if bO==0{goto o
}
i:bn=aa+(bi+1)
if bn&Z!=0{goto V
}
ab=bd
W:ac= *_i32(a,uint32(ab))
if ac==0{j=i
goto b
}
bo=aa+1
if uint32(bo)<=uint32((bn-ac)&Z){f=ab
bl=ac
aa=bo
goto U
}
j=i
b:return j
z:return 0
A:return 0
B:l=1
goto d
C:l=0
goto d
D:l=0
goto d
F:l=0
goto d
G:n= *_i32(a,uint32(l0)+56)
g=0
if n==g{c=g
goto c
}
if l2==0{c=g
goto c
}
ag= *_i32(a,uint32(n)+4)
if ag==0{c=g
goto c
}
ah= *_i32(a,uint32(n)+16)
ai=base.I32_rotl(ah,int32(15))
aj=ah^15104
ak=int32(*_u8(a,uint32(l2)))
if ak!=0{goto X
}
x=aj
aq=ai
Y:ar= *_i32(a,uint32(n))
as=x*81
at=7
y=5
z=base.I32_rotl(as+base.I32_rotl(aq+x*9,at)*y,at)*y
A=z^as+base.I32_rotl(z,int32(14))
B=A^z+base.I32_rotl(A,int32(26))
au=B^A+base.I32_rotl(B,y)
av=au^B+base.I32_rotl(au,int32(24))
C=ag-1
aw=av&C
ax=ar+aw*20
ay= *_i32(a,uint32(ax))
if ay==0{c=g
goto c
}
b=ax
az=ay
D=0
Z:if az!=av|-2147483648{goto k
}
aA= *_i32(a,uint32(b)+4)
bt= *_i32(a,uint32(n)+12)
if bt==0{goto l
}
if l2!=aA{goto l
}
bu= *_i32(a,uint32(b)+8)
if bu!=0{goto l
}
bv= *_i32(a,uint32(b)+12)
if bv==0{goto p
}
l:bw=Fn37990(m,aA,l2)
a=m.M
if bw!=0{goto k
}
bx= *_i32(a,uint32(b)+8)
if bx!=0{goto k
}
by= *_i32(a,uint32(b)+12)
if by==0{goto p
}
k:aB=D+(aw+1)
if aB&C!=0{goto aa
}
E=ar
ab:F= *_i32(a,uint32(E))
if F==0{c=g
goto c
}
aC=D+1
if uint32(aC)<=uint32((aB-F)&C){b=E
az=F
D=aC
goto Z
}
c=g
c:if c!=0{r=c
goto e
}
goto H
X:al=ak
v=l2+1
am=aj
an=ai
ac:w=(am+al&255)*9
ao=base.I32_rotl(w+an,int32(7))*5
ap=int32(*_u8(a,uint32(v)))
if ap!=0{al=ap
v=v+1
am=w
an=ao
goto ac
}
x=w
aq=ao
goto Y
ad:bz= *_i32(a,uint32(b)+16)
c=bz
goto c
p:goto ad
aa:E=b+20
goto ab
I:aE= -1
goto J
K:return 0
L:k=l3
goto M
N:aK=aJ
G=k+1
aL=aI
aM=aH
ae:H=(aL+aK&255)*9
aN=base.I32_rotl(H+aM,int32(7))*5
aO=int32(*_u8(a,uint32(G)))
if aO!=0{aK=aO
G=G+1
aL=H
aM=aN
goto ae
}
I=H
aP=aN
goto O
af:bH= *_i32(a,uint32(d)+16)
e=bH
goto a
n:goto af
Q:Q=d+20
goto R
S:a7=a6
S=l2+1
a8=a5
a9=a4
ag:T=(a8+a7&255)*9
ba=base.I32_rotl(T+a9,int32(7))*5
bb=int32(*_u8(a,uint32(S)))
if bb!=0{a7=bb
S=S+1
a8=T
a9=ba
goto ag
}
U=T
bc=ba
goto T
ah:bP= *_i32(a,uint32(f)+16)
j=bP
goto b
o:goto ah
V:ab=f+20
goto W
s:q=0
goto f
t:q=0
goto f
u:bS= *_i32(a,uint32(l0)+40)
bp=Fn15177(m,bS,l2)
a=m.M
if bp!=0{ad=bp
goto m
}
goto v
w:q=0
goto f
x:bq=l3
goto y
}
func Fn15963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,s,e,f,g,n,t,o,c,u,h,i,j,p,v int32
var q,d,w,x,y,z,b,A,r int32
k= *_i32(a,uint32(l0)+176)
if k!= -1{goto f
}
g:s= *_i32(a,uint32(l0)+108)
e= *_i32(a,uint32(s)+12)
if e==l1{goto h
}
if e==0{goto i
}
if l1==0{goto j
}
f=e
g=l1
k:n=int32(*_u8(a,uint32(f)))
t=int32(*_u8(a,uint32(g)))
if n!=t{goto l
}
o=1
if n!=0{f=f+o
g=g+o
goto k
}
c=1
a:if c!=0{goto m
}
n:Fn15891(m,l0,8603626,8831898)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
o:x=Fn15960(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x<0{goto p
}
d:return
f:l= *_i32(a,uint32(l0)+96)
if!(k<l){*_i32(a,uint32(l0)+176)= -1
goto g
}
*_i32(a,uint32(l0)+96)=l-1
return
h:c=1
goto a
i:c=0
goto a
j:c=0
goto a
l:c=0
goto a
m:u= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(u)+16)
if h==l3{goto q
}
if h==0{goto r
}
if l3==0{goto s
}
i=h
j=l3
t:p=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if p!=v{goto u
}
q=1
if p!=0{i=i+q
j=j+q
goto t
}
d=1
b:if d!=0{goto o
}
goto n
q:d=1
goto b
r:d=0
goto b
s:d=0
goto b
u:d=0
goto b
c:return
p:Fn15891(m,l0,8603626,9554963)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(l0)+52)= -1
b= *_i32(a,uint32(l0)+40)
if b==0{goto e
}
*_i32(a,uint32(b)+212)=2
A= *_i32(a,uint32(b)+84)
if A!=0{goto e
}
r=111
*_i32(a,uint32(b)+388)=r
*_i32(a,uint32(b)+84)=r
*_i32(a,uint32(b)+12)=0
e:goto d
goto d
}
func Fn16069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,j,k,c,g,d,h,i,l int32
b= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0))
f=e+1
j=Fn37990(m,f,9433450)
a=m.M
if j!=0{goto a
}
k=Fn37990(m,b+1,9433450)
a=m.M
if k==0{return 0
}
a:c=int32(*_u8(a,uint32(e)))
g=int32(*_u8(a,uint32(b)))
if c!=g{goto b
}
if c==45{goto c
}
d=1
d:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+4)
if h!=i{goto e
}
l=Fn37990(m,f,b+1)
a=m.M
return l*d
b:return g-c
c:d= -1
goto d
e:return(h-i)*d
}
func Fn16281(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,b,l,n,o,p,q,r int32
var s,t,u,v int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+940)
if d!=0{goto c
}
d:b=l0+2708
l= *_i32(a,uint32(b)+68)
if l!=0{goto e
}
f:Fn16323(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+940)
Fn18829(m,u,9134311,161)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+940)=0
b:return
c:Fn16282(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+940)
g= *_i32(a,uint32(f)+272)
Fn16307(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+940)
j= *_i32(a,uint32(i)+276)
Fn16307(m,j)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return
e:Fn16659(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+68)
p= *_i32(a,uint32(o)+4)
Fn16307(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+68)
Fn18829(m,r,9135660,47)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+68)=0
goto f
}
func Fn16457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,e,c,f,l,n,g,o,h,p,q,i,d int32
j=m.G0
b=j-16
m.G0=b
if l0!=0{goto c
}
c=0
d:f= -1
if l2<0{goto e
}
h=Fn16453(m,l0,l1,l2,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+12)
if 0<h{goto f
}
i=h
g:d=i
b:m.G0=b+16
return d
c:k= *_i32(a,uint32(l0))
if k!=0{goto h
}
e=l0
i:c=e
goto d
h:e=0
goto i
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133944,2479,9089741)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,20,271,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{d=f
goto b
}
*_i32(a,uint32(c)+124)=1
d=f
goto b
a:return 0
f:i=q
goto g
}
func Fn16460(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,e,c,f,l,n,g,o,h,p,q,i,d int32
j=m.G0
b=j-16
m.G0=b
if l0!=0{goto c
}
c=0
d:f= -1
if l2<0{goto e
}
h=Fn16459(m,l0,l1,l2,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+12)
if 0<h{goto f
}
i=h
g:d=i
b:m.G0=b+16
return d
c:k= *_i32(a,uint32(l0))
if k!=0{goto h
}
e=l0
i:c=e
goto d
h:e=0
goto i
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133944,2821,8889860)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,20,271,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{d=f
goto b
}
*_i32(a,uint32(c)+124)=1
d=f
goto b
a:return 0
f:i=q
goto g
}
func Fn16539(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,i,d,j,e,k,l,n,f,o,p,q,r,s int32
var c int32
b=0
if l0==b{c=b
goto b
}
g= *_i32(a,uint32(l0))
if g!=0{c=b
goto b
}
if l1==0{goto c
}
e=Fn16638(m,l0,0,l1,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=1{goto d
}
p= *_i32(a,uint32(l0)+1784)
q= *_i32(a,uint32(l0)+4)
r=Fn16540(m,p,l1,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=r
b:return c
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9134436,41,8897613)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,20,786690,d,d)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134436,47,8897613)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,20,e,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
}
func Fn16631(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,H,h,I,r,s,J,t,c,i,K,j,L,u,v int32
var N,w,d,k,O,l,P,x,y,Q,z,e,n,R,o,S int32
var A,B,T,C,f,p,U,q,V,D,E,W,F,G,X,Y int32
var Z int32
b=l2
g=9328761
b:H=int32(*_i8(a,uint32(b)))
h=Fn18778(m,H)
a=m.M
I=int32(*_i8(a,uint32(g)))
r=Fn18778(m,I)
a=m.M
if h!=r{t=r
goto c
}
s=1
J=int32(*_u8(a,uint32(b)))
if J!=0{b=b+s
g=g+s
goto b
}
t=h
c:if h-t==0{goto d
}
c=l2
i=9207618
e:K=int32(*_i8(a,uint32(c)))
j=Fn18778(m,K)
a=m.M
L=int32(*_i8(a,uint32(i)))
u=Fn18778(m,L)
a=m.M
if j!=u{w=u
goto f
}
v=1
N=int32(*_u8(a,uint32(c)))
if N!=0{c=c+v
i=i+v
goto e
}
w=j
f:if j-w!=0{goto g
}
h: *_i32(a,uint32(l0))=912
return
d: *_i32(a,uint32(l0))=6
return
i:e=l2
n=9328846
j:R=int32(*_i8(a,uint32(e)))
o=Fn18778(m,R)
a=m.M
S=int32(*_i8(a,uint32(n)))
A=Fn18778(m,S)
a=m.M
if o!=A{C=A
goto k
}
B=1
T=int32(*_u8(a,uint32(e)))
if T!=0{e=e+B
n=n+B
goto j
}
C=o
k:if o-C==0{goto l
}
f=l2
p=9328844
m:U=int32(*_i8(a,uint32(f)))
q=Fn18778(m,U)
a=m.M
V=int32(*_i8(a,uint32(p)))
D=Fn18778(m,V)
a=m.M
if q!=D{F=D
goto n
}
E=1
W=int32(*_u8(a,uint32(f)))
if W!=0{f=f+E
p=p+E
goto m
}
F=q
n:if q-F==0{goto o
}
G=Fn19060(m,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1))=G
if G==0{goto p
}
q:return
g:d=l2
k=9207622
r:O=int32(*_i8(a,uint32(d)))
l=Fn18778(m,O)
a=m.M
P=int32(*_i8(a,uint32(k)))
x=Fn18778(m,P)
a=m.M
if l!=x{z=x
goto s
}
y=1
Q=int32(*_u8(a,uint32(d)))
if Q!=0{d=d+y
k=k+y
goto r
}
z=l
s:if l-z!=0{goto i
}
goto h
l: *_i32(a,uint32(l0))=116
return
o: *_i32(a,uint32(l0))=408
return
a:return
p:Y=Fn19061(m,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1))=Y
goto q
}
func Fn16755(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var h,c,d,i,f,j,k,e,l,a int32
var g,n int64
h= *(*int32)(unsafe.Add(b,uint32(l0)+60))
if h==0{goto c
}
d=1
i= *(*int32)(unsafe.Add(b,uint32(l0)+2608))
if i==0{a=d
goto a
}
if l2!=0{a=d
goto a
}
n= *(*int64)(unsafe.Add(b,uint32(l0)+2008))
if n&262144!=0{a=d
goto a
}
f=1195
d:Fn17928(m)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
Fn17929(m,9123030,f,8894663)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
e=0
Fn16899(m,l0,40,338,e,e)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
a=e
a:return a
c:c=1
g= *(*int64)(unsafe.Add(b,uint32(l0)+2008))
if g&4!=0{a=c
goto a
}
if l2!=0{a=c
goto a
}
if g&262144!=0{a=c
goto a
}
f=1183
goto d
b:return 0
}
func Fn16758(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,b,c,k,l,n,o,p,q,r,s,d,e,t int32
var f,u,g,v int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+1896)
if b==0{goto a
}
c=int32(*_u8(a,uint32(b)+768))
if c==255{goto e
}
if 3<uint32((c-1)&255){goto a
}
l= *_i32(a,uint32(l0)+2728)
n= *_i32(a,uint32(l0)+2720)
o= *_i32(a,uint32(n)+80)
m.T0[o].(func(*base.Module,int32,int32))(m,l,int32(256)<<(uint(c)%32))
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l0)+2724)
r= *_i32(a,uint32(q)+80)
s= *_i32(a,uint32(l0)+2732)
d= *_i32(a,uint32(l0)+1896)
if d==0{goto c
}
e=int32(*_u8(a,uint32(d)+768))
if 3<uint32((e-1)&255){goto c
}
f=int32(256)<<(uint(e)%32)
f:m.T0[r].(func(*base.Module,int32,int32))(m,s,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:g=1
g:v=m.G0
m.G0=v+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:k=0
*_u8(a,uint32(b)+768)=uint8(k)
g=1
goto g
b:return 0
c:t= *_i32(a,uint32(l0)+2044)
f=t
goto f
}
func Fn16786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,f,q,r,s,t,l,u,v,c,d,w,g,x,n,y int32
var z,e,b,A,o,p,B,C,D,E,F,G,H,I,h,J int32
var K,i,L,j int32
k=2
f=0
q= *_i32(a,uint32(l0)+60)
if q==f{goto d
}
if l0==0{c=f
goto b
}
r= *_i32(a,uint32(l0))
if r!=0{c=f
goto b
}
s= *_i32(a,uint32(l0)+60)
if s==0{goto g
}
l= *_i32(a,uint32(l0)+2000)
if l!=0{c=l
goto b
}
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u)+184)
c=v
b:d=c
h:if d==0{goto d
}
w=Fn19452(m,d)
a=m.M
if w!=0{b=d
goto i
}
d:g=0
if l0==g{e=g
goto c
}
x= *_i32(a,uint32(l0))
if x!=0{e=g
goto c
}
n= *_i32(a,uint32(l0)+1996)
if n!=0{e=n
goto c
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+180)
e=z
c:b=e
i:if b==0{j=k
goto e
}
if b==0{goto j
}
A= *_i32(a,uint32(b))
o=A
k:if o==0{j=k
goto e
}
p=1567
B=Fn18870(m,l1,47,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{h=p
goto f
}
D=Fn18859(m,l1,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{h=p
goto f
}
F=Fn16969(m,l0,b,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto l
}
H=Fn18860(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto m
}
h=1577
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9123030,h,8594439)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=i
e:return j
g:t= *_i32(a,uint32(l0)+656)
d=t
goto h
j:o= -1
goto k
a:return 0
l:return 0
m:return 1
}
func Fn16868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,g,h,e,i,j,f,k,l,n,o,p,q,d,r,b int32
c=2
g= *_i32(a,uint32(l0)+2576)
if g!=1{b=c
goto a
}
h= *_i32(a,uint32(l0)+952)
if h!=0{goto d
}
e:k=Fn18870(m,l1,0,2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto f
}
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
Fn17929(m,9123752,1621,8935591)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=d
a:return b
d:e= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(e)+116)
j=int32(*_u8(a,uint32(i)+40))
if j&8!=0{b=c
goto a
}
f= *_i32(a,uint32(e))
if f<772{b=c
goto a
}
if f==65536{b=c
goto a
}
goto e
b:return 0
f:n=Fn18870(m,l1,0,2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{b=1
goto a
}
goto c
goto c
}
func Fn17590(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,f,b,g,h,c,i,d,j,k,e,l,n,o,p,q int32
_=p
a=Fn17250(m,l1,9137603)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto b
}
n=Fn17580(m,l0,a,l2)
o=m.ExcPending
if o!=0{goto a
}
p=Fn17198(m,a)
q=m.ExcPending
if q==0{return n
}
a:return 0
b:b=Fn17921(m)
g=m.ExcPending
if g!=0{goto a
}
Fn17928(m)
h=m.ExcPending
if h!=0{goto a
}
if b<0{goto c
}
c=8388607
d:if b&c==128{goto e
}
Fn17929(m,9130627,181,9077761)
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,14,524290,e,e)
l=m.ExcPending
if l!=0{goto a
}
return 0
c:c=2147483647
goto d
e:Fn17929(m,9130627,179,9077761)
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,14,114,d,d)
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17592(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,g,h,i,d,j,k,e,l int32
f=m.G0
b=f-16
m.G0=b
c=Fn17569(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l0==0{goto c
}
Fn17929(m,9134044,316,8847020)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+4)=l2
if l1!=0{goto d
}
e=9844351
e: *_i32(a,uint32(b))=e
Fn17930(m,14,108,8607876,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:m.G0=b+16
return c
a:return 0
c:Fn17929(m,9134044,313,8847020)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,14,106,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:e=l1
goto e
}
func Fn17729(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,c,k,l,d,e,n,o,f,p,q,b,r,g int32
if l0!=0{goto b
}
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118823,190,8413865)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,16,786690,c,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
d:l= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l)+32)
if d!=0{goto e
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9118823,202,8413865)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
Fn17930(m,16,152,b,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=b
f:return g
b:h= *_i32(a,uint32(l0)+8)
if h!=0{goto d
}
goto c
a:return 0
e:e=m.T0[d].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=1{g=e
goto f
}
o= *_i32(a,uint32(l0)+52)
f=1
*_i32(a,uint32(l0)+52)=o+f
return f
}
func Fn18001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,f,g,h,i,j,k,l,n,d,o,p,q,r,s int32
var t,e int32
c=0
b=Fn18827(m,24,9121063,107)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
e=c
d:return e
a:return 0
c:g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=g|1
h=Fn17987(m,b,l4,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{d=c
goto b
}
j=Fn17992(m,b,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
l=Fn17994(m,b,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=base.B2i32(l!=0)
b:o= *_i32(a,uint32(b)+8)
if o&1024==0{goto e
}
f:Fn17980(m,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18832(m,b,24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,b,9121063,116)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=d
goto d
e:p= *_i32(a,uint32(b)+12)
Fn18622(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto f
}
func Fn18056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,d,b,g,h,e,i,j,k,l,f,n int32
_=g
c=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+24)=l0
g=Fn18052(m,d+-40,c,l1,c,c,l4,l5,l6)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
e= *_i32(a,uint32(b)+44)
if e!=0{goto c
}
d:j=Fn18739(m,l0,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn19226(m,j,11331,d+-52)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+44)
if f!=0{goto e
}
b:m.G0=b- -64
return
a:return
c:Fn19226(m,e,11331,d+-52)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto d
e:Fn19216(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn18173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,e,i,b,j,k,c,l,n,o,p,q,f,g,r,d int32
h= *_i32(a,uint32(l0))
if h==0{goto e
}
o=Fn18169(m,l0,l1,l2,l0,l0,l5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
return 0
b:return d
c:g= *_i32(a,uint32(l0))
r= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=r|4
d=1
goto b
d:f=0
*_i32(a,uint32(l0))=f
return f
f:Fn17307(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
e:e=Fn17309(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=e
b=0
if e==b{d=b
goto b
}
j=Fn18169(m,l0,l1,l2,l0,l0,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto c
}
c= *_i32(a,uint32(l0))
if c==0{d=b
goto b
}
l=int32(*_u8(a,uint32(l5)+20))
if l&1==0{goto f
}
Fn17305(m,c)
a=m.M
n=m.ExcPending
if n==0{goto d
}
a:return 0
}
func Fn18293(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,p,q,d,r,s int32
var t,u,v,e int32
f= *_i32(a,uint32(l1)+64)
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
b=Fn17752(m,g,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
n=Fn17719(m,b,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p=Fn17720(m,b,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
d=1
r=Fn17718(m,b,l0,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t=Fn18579(m,f,408,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{e=d
goto d
}
b:Fn17726(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
d:return e
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9128758,603,8773342)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,16,524304,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn18520(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,h,i,j,k,l,n,g,o,p,q,r,c,d,s int32
var t,u,v,e int32
b= *_i32(a,uint32(l2)+24)
f=Fn18585(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if f!=116{goto c
}
p=Fn18581(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(p)+8)
c=r
d:d=0
if c==d{e=d
goto b
}
s= *_i32(a,uint32(l2)+32)
t= *_i32(a,uint32(s)+4)
if t!=2{e=d
goto b
}
*_i32(a,uint32(l2)+24)=c
u=Fn18495(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=u
b:return e
a:return 0
c:if f==28{goto e
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9131175,1748,8696247)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,6,224,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
e:i=Fn18583(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(i)+8)
c=k
goto d
}
func Fn18528(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,c,r,s,t,u,v,w,x,d,y,z,h,i,j,k int32
var A,l,e,f,B,C,D,n,o,g,p,E,F,G,H,b int32
q=m.G0
c=q-48
m.G0=c
r= *_i32(a,uint32(l2)+24)
s=Fn18585(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=6{goto c
}
d:x= *_i32(a,uint32(l2)+24)
d=Fn18491(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+72)
h=Fn19452(m,z)
a=m.M
i=0
if i<h{goto e
}
j=i
f:if j!=0{goto g
}
h:b=0
b:m.G0=c+48
return b
a:return 0
c:u= *_i32(a,uint32(l2)+24)
v=Fn18585(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=912{b=0
goto b
}
goto d
i:g=0
p= *_i32(a,uint32(c))
if p==g{b=g
goto b
}
E= *_i32(a,uint32(l2)+32)
F= *_i32(a,uint32(E)+4)
if F!=2{b=g
goto b
}
*_i32(a,uint32(l2)+24)=p
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
goto b
e:j=h
goto f
g:k=0
A= *_i32(a,uint32(d)+72)
l=Fn19452(m,A)
a=m.M
if l<=k{goto j
}
e=c
f=k
k:B= *_i32(a,uint32(d)+72)
C=Fn19453(m,B,f)
a=m.M
D= *_i32(a,uint32(C))
*_i32(a,uint32(e))=D
n=f+1
if l!=n{e=e+4
f=n
goto k
}
o=1
l:if o!=0{goto i
}
goto h
j:o=0
goto l
}
func Fn18562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,k,l,c,n,d,o,e,p,q,f int32
g=m.G0
b=g-16
m.G0=b
*_i64(a,uint32(b)+8)=0
h=Fn18437(m,l1,11586,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto b
}
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133819,1614,8495742)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn17930(m,6,786691,c,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=c
d:m.G0=b+16
return f
e:d= *_i32(a,uint32(b)+8)
if d!=0{goto f
}
e= -1
g:p=Fn18561(m,l0,0,d,e,l1)
a=m.M
q=m.ExcPending
if q==0{f=p
goto d
}
a:return 0
b:j= *_i32(a,uint32(b)+12)
if j==0{goto e
}
goto c
f:o=Fn37997(m,d)
a=m.M
e=o
goto g
}
func Fn18642(m*base.Module,l0 int32)int32{a:=m.M
var c,b,g,d,h,i,j,f,k,l,e,n,o int32
c=0
if l0==c{e=c
goto b
}
b=Fn18827(m,16,9133619,39)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{e=c
goto b
}
*_i32(a,uint32(b))=1
d=Fn19029(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto d
}
l= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=l+1
*_i32(a,uint32(b)+12)=l0
e=b
b:return e
c:Fn19031(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,b,9133619,60)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9133619,47,9107820)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,6,524303,f,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
goto c
}
func Fn18665(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,s,E,F,d,b,G,H,c,I,J,K,L,N,i int32
var t,O,P,Q,R,j,S,e,u,T,v,k,U,f,w,g int32
var l,n,x,y,V,W,o,p,q,z,X,Y,r,Z,aa,A int32
var B,ab,h int32
C=Fn18664(m,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto h
}
s=1
E= *_i32(a,uint32(l2))
if E!=0{h=s
goto b
}
F= *_i32(a,uint32(l0)+4)
if F==0{h=s
goto b
}
d=0
b=Fn17281(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{h=d
goto b
}
Fn17286(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=Fn17288(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{e=d
goto c
}
J= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l0))
L=Fn17298(m,c,l1,J,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{e=d
goto c
}
i=1
t=0
O= *_i32(a,uint32(c)+4)
if O!=i{j=t
goto d
}
P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P))
if Q!=1{j=t
goto d
}
R= *_i32(a,uint32(c)+12)
j=base.B2i32(R==0)
d:if j!=0{e=i
goto c
}
S= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=S|4
e=i
c:if b!=0{goto i
}
e:Fn17285(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=e
b:return h
a:return 0
h:return 0
i:u= *_i32(a,uint32(b)+36)
if u!=0{goto j
}
T= *_i32(a,uint32(b)+24)
v=T-1
*_i32(a,uint32(b)+24)=v
k= *_i32(a,uint32(b)+32)
U= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(U+v<<2))
if uint32(k)<=uint32(f){goto f
}
w= *_i32(a,uint32(b)+12)
g=k-f
*_i32(a,uint32(b)+12)=w-g
l=1
n=(w-l)&15
if g&l==0{o=g
p=n
goto g
}
x=1
y=g-x
if n!=0{o=y
p=n-x
goto g
}
V= *_i32(a,uint32(b)+4)
W= *_i32(a,uint32(V)+320)
*_i32(a,uint32(b)+4)=W
o=y
p=15
g:if k==f+l{goto f
}
q=p
z=o
k:if q==0{goto l
}
r=q-1
m:if r!=0{goto n
}
Z= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(Z)+320)
*_i32(a,uint32(b)+4)=aa
A=15
o:B=z-2
if B!=0{q=A
z=B
goto k
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=f
goto e
j: *_i32(a,uint32(b)+36)=u-1
goto e
l:X= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(X)+320)
*_i32(a,uint32(b)+4)=Y
r=15
goto m
n:A=r-1
goto o
}
func Fn18701(m*base.Module,l0 int32)int32{a:=m.M
var b,g,H,h,I,r,s,J,t,c,i,K,j,L,u,v int32
var N,w,d,k,O,l,P,x,y,Q,z,e,n,R,o,S int32
var A,B,T,C,f,p,U,q,V,D,E,W,F,X,Y,G int32
var Z int32
b=l0
g=9380530
b:H=int32(*_i8(a,uint32(b)))
h=Fn18778(m,H)
a=m.M
I=int32(*_i8(a,uint32(g)))
r=Fn18778(m,I)
a=m.M
if h!=r{t=r
goto c
}
s=1
J=int32(*_u8(a,uint32(b)))
if J!=0{b=b+s
g=g+s
goto b
}
t=h
c:if h-t==0{goto d
}
c=l0
i=9392426
e:K=int32(*_i8(a,uint32(c)))
j=Fn18778(m,K)
a=m.M
L=int32(*_i8(a,uint32(i)))
u=Fn18778(m,L)
a=m.M
if j!=u{w=u
goto f
}
v=1
N=int32(*_u8(a,uint32(c)))
if N!=0{c=c+v
i=i+v
goto e
}
w=j
f:if j-w==0{goto g
}
d=l0
k=9422879
h:O=int32(*_i8(a,uint32(d)))
l=Fn18778(m,O)
a=m.M
P=int32(*_i8(a,uint32(k)))
x=Fn18778(m,P)
a=m.M
if l!=x{z=x
goto i
}
y=1
Q=int32(*_u8(a,uint32(d)))
if Q!=0{d=d+y
k=k+y
goto h
}
z=l
i:if l-z==0{goto j
}
e=l0
n=9364157
k:R=int32(*_i8(a,uint32(e)))
o=Fn18778(m,R)
a=m.M
S=int32(*_i8(a,uint32(n)))
A=Fn18778(m,S)
a=m.M
if o!=A{C=A
goto l
}
B=1
T=int32(*_u8(a,uint32(e)))
if T!=0{e=e+B
n=n+B
goto k
}
C=o
l:if o-C==0{goto m
}
f=l0
p=9368451
n:U=int32(*_i8(a,uint32(f)))
q=Fn18778(m,U)
a=m.M
V=int32(*_i8(a,uint32(p)))
D=Fn18778(m,V)
a=m.M
if q!=D{F=D
goto o
}
E=1
W=int32(*_u8(a,uint32(f)))
if W!=0{f=f+E
p=p+E
goto n
}
F=q
o:if q-F==0{goto p
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9127827,168,8873701)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
G=0
Fn17930(m,57,176,G,G)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
d:return 24243824
g:return 24243860
j:return 24243896
m:return 24243932
p:return 24243968
a:return 0
}
func Fn18805(m*base.Module){a:=m.M
var o,A,p,B,b,d,j,k,C,D,E,F,q,r,h,f int32
var s,t,c,e,l,n,G,H,I,J,u,v,i,g,w,x int32
var y,K,L,N,O,z int32
o=Fn19029(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[159]))=o
if o==0{goto b
}
p=Fn19029(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[160]))=p
if p==0{goto b
}
b= -2048
d=3
j=0
e:k=j<<3
C=int32(*_u8(a,uint32(b)+uint32(_consts[161])))
if C==0{goto f
}
D=int32(*_u8(a,uint32(b)+uint32(_consts[162])))
if D==0{goto g
}
E=int32(*_u8(a,uint32(b)+uint32(_consts[163])))
if E==0{goto h
}
F=int32(*_u8(a,uint32(b)+uint32(_consts[164])))
if F==0{goto i
}
q=4
r=b+32
if r!=0{b=r
d=d+q
j=j+q
goto e
}
t=0
j:if t==0{goto b
}
c= -2048
e=3
l=0
k:n=l<<3
G=int32(*_u8(a,uint32(c)+uint32(_consts[161])))
if G==0{goto l
}
H=int32(*_u8(a,uint32(c)+uint32(_consts[162])))
if H==0{goto m
}
I=int32(*_u8(a,uint32(c)+uint32(_consts[163])))
if I==0{goto n
}
J=int32(*_u8(a,uint32(c)+uint32(_consts[164])))
if J==0{goto o
}
u=4
v=c+32
if v!=0{c=v
e=e+u
l=l+u
goto k
}
x=0
p:if x==0{goto b
}
y=1
*(*uint8)(unsafe.Add(a,_consts[165]))=uint8(y)
z=y
q: *(*int32)(unsafe.Add(a,_consts[166]))=z
return
a:return
b:K= *(*int32)(unsafe.Add(a,_consts[159]))
Fn19031(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[159]))=0
N= *(*int32)(unsafe.Add(a,_consts[160]))
Fn19031(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[160]))=0
z=0
goto q
c:s=1
*_u8(a,uint32(f)+4)=uint8(s)
*(*int32)(unsafe.Add(a,_consts[167]))=h
*_i32(a,uint32(f))=0
t=s
goto j
i:h=d
f=b+28164088
goto c
h:h=d-1
f=k+28162032
goto c
g:h=d-2
f=k+28162024
goto c
f:h=d-3
f=k+28162016
goto c
d:w=1
*_u8(a,uint32(g)+4)=uint8(w)
*(*int32)(unsafe.Add(a,_consts[168]))=i
*_i32(a,uint32(g))=0
x=w
goto p
o:i=e
g=c+28164088
goto d
n:i=e-1
g=n+28162032
goto d
m:i=e-2
g=n+28162024
goto d
l:i=e-3
g=n+28162016
goto d
}
func Fn18821(m*base.Module,l0 int32){a:=m.M
var t,u,v,d,w,x,i,y,j,b,h,e,z,A,B,f int32
var c,g,C,k,l,n,o,p,D,q,r,E,s int32
t=Fn19032(m,28161988,11641)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t==0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[169]))
if v==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[170]))
if d==0{goto a
}
w= *_i32(a,uint32(d)+4)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{goto a
}
i= *_i32(a,uint32(d))
if i==0{goto e
}
y= *_i32(a,uint32(i))
j=y
f:if j<=0{goto a
}
b=0
g:h= *_i32(a,uint32(d))
e=0
if h==e{f=e
goto b
}
if b<0{f=e
goto b
}
z= *_i32(a,uint32(h))
if z<=b{f=e
goto b
}
A= *_i32(a,uint32(h)+4)
B= *_i32(a,uint32(A+b<<2))
f=B
b:if f==l0{goto h
}
q=b+1
r= *_i32(a,uint32(d))
if r==0{goto i
}
E= *_i32(a,uint32(r))
s=E
j:if q<s{b=q
goto g
}
a:return
d:return
e:j= -1
goto f
h:c= *_i32(a,uint32(d))
if c==0{goto c
}
if b<0{goto c
}
g= *_i32(a,uint32(c))
if g<=b{goto c
}
C= *_i32(a,uint32(c)+4)
k=C+b<<2
if g-1!=b{goto k
}
o=g
p=b
l: *_i32(a,uint32(c))=p
D= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=base.B2i32(D!=0)|base.B2i32(o<3)
c:goto a
k:l=(g+(b^ -1))<<2
if l!=0{goto m
}
n:n= *_i32(a,uint32(c))
o=n
p=n-1
goto l
m:base.MemoryCopy(m,k,k+4,l)
goto n
i:s= -1
goto j
}
func Fn18923(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,c,i,j,d,k,l,n,e,o,f int32
b=0
if l0==b{goto b
}
*_i32(a,uint32(l0)+16)=0
if l1!=0{goto c
}
d=b
d:k= *_i32(a,uint32(l0)+4)
if k!=6{goto e
}
*_i32(a,uint32(l0)+16)=d
f= *_i32(a,uint32(l0)+8)
if f!=0{goto f
}
g:return 1
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9123201,1525,8636362)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
c:j=Fn37997(m,l1)
a=m.M
d=j
goto d
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123201,1513,8802052)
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
f: *_i32(a,uint32(f))=l1
goto g
}
func Fn18939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i,j,k,l,n int32
if l1!=0{goto c
}
b=0
d:if b==0{goto e
}
g= *_i32(a,uint32(l0))
if g==1{goto f
}
b:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+20)
Fn18831(m,k,l,9131314,29)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=2
return 1
c:b=l0
goto d
e:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9131314,55,9140140)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
f:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+8)
Fn18831(m,h,i,9131314,21)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn18940(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i,j,k,l,n int32
if l1!=0{goto c
}
b=0
d:if b==0{goto e
}
g= *_i32(a,uint32(l0))
if g==1{goto f
}
b:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+20)
Fn18831(m,k,l,9131314,29)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=3
return 1
c:b=l0
goto d
e:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9131314,69,9140091)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
f:h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+8)
Fn18831(m,h,i,9131314,21)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn19235(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,d,e,c,i,b,j,k,l,n,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
d= *_i32(a,uint32(l1)+8)
e=d<<13^d
c=int32(uint32(e)>>17)^e
*_i32(a,uint32(l1)+8)=c<<5^c
if c&1!=0{goto d
}
p= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=p+1
a:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(l1))
b=Fn18715(m,i,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if b==0{goto a
}
k= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+16)
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
Fn18829(m,b,9118368,232)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return
}
func Fn19299(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,i,d,j,k,l,n,e,o,p,q,r,s int32
var c int32
b=0
if l1==b{c=b
goto b
}
f= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+4)
if uint32(f-g)<uint32(l1){goto c
}
k= *_i32(a,uint32(l0))
if k==0{goto d
}
p=Fn19297(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{c=b
goto b
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+4)
c=r+s
b:return c
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9127656,358,8747731)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,36,125,d,d)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9127656,363,8747731)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,36,786691,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
}
func Fn19707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
_,_,_,_,_,_=d,g,j,n,q,t
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
d=Fn17237(m,l2,8605332,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l1))
if f==0{goto b
}
g=Fn17210(m,l2,9613865,12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1))
j=Fn17487(m,l2,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1)+4)
if l==0{goto b
}
n=Fn17210(m,l2,9716809,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:p= *_i32(a,uint32(l1)+4)
if p!=0{goto d
}
c:m.G0=b+16
return 1
a:return 0
d:q=Fn17210(m,l2,9612872,11)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1)+4)
t=Fn17487(m,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn19723(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,r,d,s,t,u,v,w,x,y,z,e,f,A int32
var g,c,B,h,i,j,k,C,l,D,n,E,F,G,H,I int32
var b int32
o= *_i32(a,uint32(l0)+40)
p= *_i32(a,uint32(l1)+28)
q=Fn19817(m,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{b=29
goto b
}
d=1
s=Fn19715(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{b=d
goto b
}
u=Fn19715(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=d
goto b
}
if l0!=l1{goto d
}
e:C=int32(*_u8(a,uint32(l0)+133))
if C&32!=0{goto f
}
l=7
g:return l
b:return b
a:return 0
c:D= *_i32(a,uint32(l1)+152)
n=Fn19716(m,l0,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n!=0{b=n
goto b
}
F=Fn19828(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn19717(m,F,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=H
goto b
d:w= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(l1)+28)
y=Fn19817(m,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
e=l0+4
f=l1+4
A= *_i32(a,uint32(e)+4)
g=256
c=A&g
B= *_i32(a,uint32(f)+4)
if c!=B&g{goto h
}
i=Fn17056(m,e,f)
a=m.M
if c!=0{goto i
}
j=i
j:k=j
k:if k!=0{goto c
}
goto e
h:if c!=0{goto l
}
h=1
m:k=h
goto k
l:h= -1
goto m
i:j=0-i
goto j
f:l=0
goto g
}
func Fn19787(m*base.Module,l0 int32,l1 int32,l2 int32){var a,f,b,g,c,d,h,i,e,j,k,l,n,o,p,q int32
_=o
if l1==0{goto b
}
a=Fn17003(m,l1,0)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
b=Fn19784(m,a)
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
c=524322
d=191
e:Fn17928(m)
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9127126,d,9232727)
i=m.ExcPending
if i!=0{goto a
}
e=0
Fn17930(m,34,c,e,e)
j=m.ExcPending
if j!=0{goto a
}
Fn17307(m,a)
k=m.ExcPending
if k!=0{goto a
}
return
b:return
d:Fn17307(m,a)
l=m.ExcPending
if l!=0{goto a
}
n=Fn37997(m,b)
o=Fn19781(m,l0,b,n,l2)
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,b,9127126,262)
q=m.ExcPending
if q==0{return
}
a:return
c:c=524301
d=189
goto e
}
func Fn20038(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,A,l,n,c,B,C,o,d,p,D,q,r,e int32
var E,F,s,f,t,G,u,v,g,H,I,w,h,x,J,y int32
var z,i,K,L int32
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
b=l1
k=j
i:A=Fn37990(m,8939413,k)
a=m.M
if A==0{goto j
}
l=b+20
n= *_i32(a,uint32(l))
if n!=0{b=l
k=n
goto i
}
b:c=0
k:if c==0{goto l
}
B=Fn18923(m,c,8677041)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{return 0
}
l:if l1==0{goto c
}
o= *_i32(a,uint32(l1))
if o==0{goto c
}
d=l1
p=o
m:D=Fn37990(m,8742621,p)
a=m.M
if D==0{goto n
}
q=d+20
r= *_i32(a,uint32(q))
if r!=0{d=q
p=r
goto m
}
c:e=0
o:if e==0{goto d
}
E=Fn18923(m,e,9402502)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
return 0
j:c=b
goto k
a:return 0
d:if l1==0{goto e
}
s= *_i32(a,uint32(l1))
if s==0{goto e
}
f=l1
t=s
p:G=Fn37990(m,8701694,t)
a=m.M
if G==0{goto q
}
u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
t=v
goto p
}
e:g=0
r:if g==0{goto f
}
H=Fn18923(m,g,9402502)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
return 0
n:e=d
goto o
f:if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w==0{goto g
}
h=l1
x=w
s:J=Fn37990(m,8530283,x)
a=m.M
if J==0{goto t
}
y=h+20
z= *_i32(a,uint32(y))
if z!=0{h=y
x=z
goto s
}
g:i=0
u:if i==0{goto h
}
K=Fn18897(m,i,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
return 0
q:g=f
goto r
h:return 1
t:i=h
goto u
}
func Fn20042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,A,l,n,c,B,C,o,d,p,D,q,r,e int32
var E,F,s,f,t,G,u,v,g,H,I,w,h,x,J,y int32
var z,i,K,L int32
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
b=l1
k=j
i:A=Fn37990(m,8939413,k)
a=m.M
if A==0{goto j
}
l=b+20
n= *_i32(a,uint32(l))
if n!=0{b=l
k=n
goto i
}
b:c=0
k:if c==0{goto l
}
B=Fn18923(m,c,8676994)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{return 0
}
l:if l1==0{goto c
}
o= *_i32(a,uint32(l1))
if o==0{goto c
}
d=l1
p=o
m:D=Fn37990(m,8742621,p)
a=m.M
if D==0{goto n
}
q=d+20
r= *_i32(a,uint32(q))
if r!=0{d=q
p=r
goto m
}
c:e=0
o:if e==0{goto d
}
E=Fn18923(m,e,9402502)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
return 0
j:c=b
goto k
a:return 0
d:if l1==0{goto e
}
s= *_i32(a,uint32(l1))
if s==0{goto e
}
f=l1
t=s
p:G=Fn37990(m,8701694,t)
a=m.M
if G==0{goto q
}
u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
t=v
goto p
}
e:g=0
r:if g==0{goto f
}
H=Fn18923(m,g,9402502)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
return 0
n:e=d
goto o
f:if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w==0{goto g
}
h=l1
x=w
s:J=Fn37990(m,8530283,x)
a=m.M
if J==0{goto t
}
y=h+20
z= *_i32(a,uint32(y))
if z!=0{h=y
x=z
goto s
}
g:i=0
u:if i==0{goto h
}
K=Fn18897(m,i,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
return 0
q:g=f
goto r
h:return 1
t:i=h
goto u
}
func Fn20047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,A,l,n,c,B,C,o,d,p,D,q,r,e int32
var E,F,s,f,t,G,u,v,g,H,I,w,h,x,J,y int32
var z,i,K,L int32
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
b=l1
k=j
i:A=Fn37990(m,8939413,k)
a=m.M
if A==0{goto j
}
l=b+20
n= *_i32(a,uint32(l))
if n!=0{b=l
k=n
goto i
}
b:c=0
k:if c==0{goto l
}
B=Fn18923(m,c,8676970)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{return 0
}
l:if l1==0{goto c
}
o= *_i32(a,uint32(l1))
if o==0{goto c
}
d=l1
p=o
m:D=Fn37990(m,8742621,p)
a=m.M
if D==0{goto n
}
q=d+20
r= *_i32(a,uint32(q))
if r!=0{d=q
p=r
goto m
}
c:e=0
o:if e==0{goto d
}
E=Fn18923(m,e,9402502)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
return 0
j:c=b
goto k
a:return 0
d:if l1==0{goto e
}
s= *_i32(a,uint32(l1))
if s==0{goto e
}
f=l1
t=s
p:G=Fn37990(m,8701694,t)
a=m.M
if G==0{goto q
}
u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
t=v
goto p
}
e:g=0
r:if g==0{goto f
}
H=Fn18923(m,g,9402502)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
return 0
n:e=d
goto o
f:if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w==0{goto g
}
h=l1
x=w
s:J=Fn37990(m,8530283,x)
a=m.M
if J==0{goto t
}
y=h+20
z= *_i32(a,uint32(y))
if z!=0{h=y
x=z
goto s
}
g:i=0
u:if i==0{goto h
}
K=Fn18897(m,i,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
return 0
q:g=f
goto r
h:return 1
t:i=h
goto u
}
func Fn20051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,A,l,n,c,B,C,o,d,p,D,q,r,e int32
var E,F,s,f,t,G,u,v,g,H,I,w,h,x,J,y int32
var z,i,K,L int32
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
b=l1
k=j
i:A=Fn37990(m,8939413,k)
a=m.M
if A==0{goto j
}
l=b+20
n= *_i32(a,uint32(l))
if n!=0{b=l
k=n
goto i
}
b:c=0
k:if c==0{goto l
}
B=Fn18923(m,c,8677019)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{return 0
}
l:if l1==0{goto c
}
o= *_i32(a,uint32(l1))
if o==0{goto c
}
d=l1
p=o
m:D=Fn37990(m,8742621,p)
a=m.M
if D==0{goto n
}
q=d+20
r= *_i32(a,uint32(q))
if r!=0{d=q
p=r
goto m
}
c:e=0
o:if e==0{goto d
}
E=Fn18923(m,e,9402502)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
return 0
j:c=b
goto k
a:return 0
d:if l1==0{goto e
}
s= *_i32(a,uint32(l1))
if s==0{goto e
}
f=l1
t=s
p:G=Fn37990(m,8701694,t)
a=m.M
if G==0{goto q
}
u=f+20
v= *_i32(a,uint32(u))
if v!=0{f=u
t=v
goto p
}
e:g=0
r:if g==0{goto f
}
H=Fn18923(m,g,9402502)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
return 0
n:e=d
goto o
f:if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w==0{goto g
}
h=l1
x=w
s:J=Fn37990(m,8530283,x)
a=m.M
if J==0{goto t
}
y=h+20
z= *_i32(a,uint32(y))
if z!=0{h=y
x=z
goto s
}
g:i=0
u:if i==0{goto h
}
K=Fn18897(m,i,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
return 0
q:g=f
goto r
h:return 1
t:i=h
goto u
}
func Fn20240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,b,n,o,p,q,r,s,t int32
var c,d,u int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h=int32(*_u8(a,uint32(l0)+4))
i=h|1
*_u8(a,uint32(l0)+4)=uint8(i)
if l1!=0{goto c
}
d:s=Fn20241(m,l0,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
e:d=c
f:u=m.G0
m.G0=u+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:j= *_i32(a,uint32(l0)+8)
if j!=l2{goto g
}
o= *_i32(a,uint32(l0)+80)
p= *_i32(a,uint32(o))
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=0
goto e
}
goto d
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9120612,91,8498916)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn17930(m,57,105,b,b)
a=m.M
n=m.ExcPending
if n==0{d=0
goto f
}
a:return 0
}
func Fn20242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,b,n,o,p,q,r,s,t int32
var c,d,u int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h=int32(*_u8(a,uint32(l0)+4))
i=h&254
*_u8(a,uint32(l0)+4)=uint8(i)
if l1!=0{goto c
}
d:s=Fn20241(m,l0,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
e:d=c
f:u=m.G0
m.G0=u+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:j= *_i32(a,uint32(l0)+8)
if j!=l2{goto g
}
o= *_i32(a,uint32(l0)+80)
p= *_i32(a,uint32(o))
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=0
goto e
}
goto d
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9120612,91,8498916)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn17930(m,57,105,b,b)
a=m.M
n=m.ExcPending
if n==0{d=0
goto f
}
a:return 0
}
func Fn20311(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aN,b,bD,K,w,x,h,y,L,N,O,P,Q,R,S int32
var aO,T,j,bE,u,U,bF,bG,aP,bH,bI,V,bJ,aQ,bK,aR int32
var aS,W,aT,aU,z,X,aV,A,o,aW,aX,aY,aZ,Y,k,bL int32
var Z,bM,bN,bO,bP,aa,ab,ac,ad,bQ,a0,a1,ae,a2,a3,B int32
var af,a4,C,p,a5,a6,a7,a8,ag,e,bR,ah,bS,bT,bU,bV int32
var ai,aj,ak,q,bW,bX,al,bY,bZ,b0,a9,b1,ba,b2,bb,bc int32
var b3,bd,g,d,am,D,E,i,F,an,ao,ap,aq,ar,as,at int32
var be,au,l,b4,v,av,b5,b6,bf,b7,b8,aw,b9,bg,ca,bh int32
var bi,ax,bj,bk,G,ay,bl,H,r,bm,bn,bo,bp,az,n,cb int32
var aA,cc,cd,ce,cf,aB,aC,aD,aE,cg,bq,br,aF,bs,bt,I int32
var aG,bu,J,s,bv,bw,bx,by,aH,f,ch,aI,ci,cj,ck,cl int32
var aJ,aK,aL,t,cm,cn,aM,co,cp,cq,bz,cr,bA,cs,bB,bC int32
_=b3
c=l0+128
aN=int32(uint32(l2)>>1)
b=aN<<3
bD=int32(*_u8(a,uint32(l0)+80))
if bD&2!=0{goto i
}
b3=Fn20155(m,l1,b,c)
a=m.M
bd=12492
j: *_i32(a,uint32(l0)+632)=bd
g=l1+aN
d=l0+376
if g==0{goto a
}
if d==0{goto a
}
if b==128{goto c
}
if b==256{goto c
}
if b==192{goto c
}
k: *_i32(a,uint32(l0)+640)=0
*_i32(a,uint32(l0)+628)=d
*_i32(a,uint32(l0)+624)=l0+128
*_i32(a,uint32(l0)+636)=12432
return 1
i:if l1==0{goto b
}
if c==0{goto b
}
if b==128{goto d
}
if b==256{goto d
}
if b==192{goto d
}
l:bd=12432
goto j
b:goto l
d:if b==128{goto m
}
if b==192{goto n
}
*_i32(a,uint32(c)+240)=14
e:K= *_i32(a,uint32(l1))
w=16
x= -16711936
h=8
y=int32(uint32((K^base.I32_rotr(K,w))&x)>>(uint(h)%32))^base.I32_rotr(K,h)
*_i32(a,uint32(c))=y
L= *_i32(a,uint32(l1)+4)
N=int32(uint32((L^base.I32_rotr(L,w))&x)>>(uint(h)%32))^base.I32_rotr(L,h)
*_i32(a,uint32(c)+4)=N
O= *_i32(a,uint32(l1)+8)
P=int32(uint32((O^base.I32_rotr(O,w))&x)>>(uint(h)%32))^base.I32_rotr(O,h)
*_i32(a,uint32(c)+8)=P
Q= *_i32(a,uint32(l1)+12)
R=int32(uint32((Q^base.I32_rotr(Q,w))&x)>>(uint(h)%32))^base.I32_rotr(Q,h)
*_i32(a,uint32(c)+12)=R
if b==128{goto o
}
W= *_i32(a,uint32(l1)+16)
aT=16
aU= -16711936
z=8
*_i32(a,uint32(c)+16)=int32(uint32((W^base.I32_rotr(W,aT))&aU)>>(uint(z)%32))^base.I32_rotr(W,z)
X= *_i32(a,uint32(l1)+20)
aV=int32(uint32((X^base.I32_rotr(X,aT))&aU)>>(uint(z)%32))^base.I32_rotr(X,z)
*_i32(a,uint32(c)+20)=aV
if b==192{goto p
}
ae= *_i32(a,uint32(l1)+24)
a2=16
a3= -16711936
B=8
*_i32(a,uint32(c)+24)=int32(uint32((ae^base.I32_rotr(ae,a2))&a3)>>(uint(B)%32))^base.I32_rotr(ae,B)
af= *_i32(a,uint32(l1)+28)
a4=int32(uint32((af^base.I32_rotr(af,a2))&a3)>>(uint(B)%32))^base.I32_rotr(af,B)
*_i32(a,uint32(c)+28)=a4
if b!=256{goto b
}
C= -192
p=a4
a5=R
a6=y
a7=N
a8=P
ag=24399120
q:e=C+c
bR= *_i32(a,uint32(ag))
ah=1020
bS=int32(*_u8(a,uint32(int32(uint32(p)>>22)&ah)+uint32(_consts[171])))
bT=int32(*_u8(a,uint32(int32(uint32(p)>>14)&ah)+uint32(_consts[172])))
bU=int32(*_u8(a,uint32(int32(uint32(p)>>6)&ah)+uint32(_consts[173])))
bV=int32(*_u8(a,uint32(p&255<<2)+uint32(_consts[174])))
ai=bR^(bS^(bT<<24^a6^bU<<16^bV<<8))
*_i32(a,uint32(e+224))=ai
aj=ai^a7
*_i32(a,uint32(e+228))=aj
ak=aj^a8
*_i32(a,uint32(e+232))=ak
q=a5^ak
*_i32(a,uint32(e+236))=q
if C==0{goto b
}
bW=int32(*_u8(a,uint32(q&255<<2)+uint32(_consts[171])))
bX= *_i32(a,uint32(e+208))
al=1020
bY=int32(*_u8(a,uint32(int32(uint32(q)>>22)&al)+uint32(_consts[172])))
bZ=int32(*_u8(a,uint32(int32(uint32(q)>>14)&al)+uint32(_consts[173])))
b0=int32(*_u8(a,uint32(int32(uint32(q)>>6)&al)+uint32(_consts[174])))
a9=bW^(bX^bY<<24^bZ<<16^b0<<8)
*_i32(a,uint32(e+240))=a9
b1= *_i32(a,uint32(e+212))
ba=b1^a9
*_i32(a,uint32(e+244))=ba
b2= *_i32(a,uint32(e+216))
bb=b2^ba
*_i32(a,uint32(e+248))=bb
bc=p^bb
*_i32(a,uint32(e+252))=bc
C=C+32
p=bc
a5=q
a6=ai
a7=aj
a8=ak
ag=ag+4
goto q
m: *_i32(a,uint32(c)+240)=10
goto e
n: *_i32(a,uint32(c)+240)=12
goto e
f:goto b
o:S= -160
aO=y
T=24399120
r:j=c+S
bE= *_i32(a,uint32(T))
u= *_i32(a,uint32(j+172))
U=1020
bF=int32(*_u8(a,uint32(int32(uint32(u)>>14)&U)+uint32(_consts[172])))
bG=int32(*_u8(a,uint32(int32(uint32(u)>>6)&U)+uint32(_consts[173])))
aP=16
bH=int32(*_u8(a,uint32(u&255<<2)+uint32(_consts[174])))
bI=int32(*_u8(a,uint32(int32(uint32(u)>>22)&U)+uint32(_consts[171])))
V=bE^(bF<<24^aO^bG<<(uint(aP)%32)^bH<<8^bI)
*_i32(a,uint32(j+176))=V
bJ= *_i32(a,uint32(j+164))
aQ=bJ^V
*_i32(a,uint32(j+180))=aQ
bK= *_i32(a,uint32(j+168))
aR=bK^aQ
*_i32(a,uint32(j+184))=aR
*_i32(a,uint32(j+188))=u^aR
aS=S+aP
if aS!=0{S=aS
aO=V
T=T+4
goto r
}
goto f
p:A= -168
o=aV
aW=R
aX=y
aY=N
aZ=P
Y=24399120
s:k=A+c
bL= *_i32(a,uint32(Y))
Z=1020
bM=int32(*_u8(a,uint32(int32(uint32(o)>>22)&Z)+uint32(_consts[171])))
bN=int32(*_u8(a,uint32(int32(uint32(o)>>14)&Z)+uint32(_consts[172])))
bO=int32(*_u8(a,uint32(int32(uint32(o)>>6)&Z)+uint32(_consts[173])))
bP=int32(*_u8(a,uint32(o&255<<2)+uint32(_consts[174])))
aa=bL^(bM^(bN<<24^aX^bO<<16^bP<<8))
*_i32(a,uint32(k+192))=aa
ab=aa^aY
*_i32(a,uint32(k+196))=ab
ac=ab^aZ
*_i32(a,uint32(k+200))=ac
ad=aW^ac
*_i32(a,uint32(k+204))=ad
if A==0{goto f
}
bQ= *_i32(a,uint32(k+184))
a0=bQ^ad
*_i32(a,uint32(k+208))=a0
a1=o^a0
*_i32(a,uint32(k+212))=a1
A=A+24
o=a1
aW=ad
aX=aa
aY=ab
aZ=ac
Y=Y+4
goto s
a:goto k
c:if b==128{goto t
}
if b==192{goto u
}
*_i32(a,uint32(d)+240)=14
g:am= *_i32(a,uint32(g))
D=16
E= -16711936
i=8
F=int32(uint32((am^base.I32_rotr(am,D))&E)>>(uint(i)%32))^base.I32_rotr(am,i)
*_i32(a,uint32(d))=F
an= *_i32(a,uint32(g)+4)
ao=int32(uint32((an^base.I32_rotr(an,D))&E)>>(uint(i)%32))^base.I32_rotr(an,i)
*_i32(a,uint32(d)+4)=ao
ap= *_i32(a,uint32(g)+8)
aq=int32(uint32((ap^base.I32_rotr(ap,D))&E)>>(uint(i)%32))^base.I32_rotr(ap,i)
*_i32(a,uint32(d)+8)=aq
ar= *_i32(a,uint32(g)+12)
as=int32(uint32((ar^base.I32_rotr(ar,D))&E)>>(uint(i)%32))^base.I32_rotr(ar,i)
*_i32(a,uint32(d)+12)=as
if b==128{goto v
}
ax= *_i32(a,uint32(g)+16)
bj=16
bk= -16711936
G=8
*_i32(a,uint32(d)+16)=int32(uint32((ax^base.I32_rotr(ax,bj))&bk)>>(uint(G)%32))^base.I32_rotr(ax,G)
ay= *_i32(a,uint32(g)+20)
bl=int32(uint32((ay^base.I32_rotr(ay,bj))&bk)>>(uint(G)%32))^base.I32_rotr(ay,G)
*_i32(a,uint32(d)+20)=bl
if b==192{goto w
}
aF= *_i32(a,uint32(g)+24)
bs=16
bt= -16711936
I=8
*_i32(a,uint32(d)+24)=int32(uint32((aF^base.I32_rotr(aF,bs))&bt)>>(uint(I)%32))^base.I32_rotr(aF,I)
aG= *_i32(a,uint32(g)+28)
bu=int32(uint32((aG^base.I32_rotr(aG,bs))&bt)>>(uint(I)%32))^base.I32_rotr(aG,I)
*_i32(a,uint32(d)+28)=bu
if b!=256{goto a
}
J= -192
s=bu
bv=as
bw=F
bx=ao
by=aq
aH=24399120
x:f=J+d
ch= *_i32(a,uint32(aH))
aI=1020
ci=int32(*_u8(a,uint32(int32(uint32(s)>>22)&aI)+uint32(_consts[171])))
cj=int32(*_u8(a,uint32(int32(uint32(s)>>14)&aI)+uint32(_consts[172])))
ck=int32(*_u8(a,uint32(int32(uint32(s)>>6)&aI)+uint32(_consts[173])))
cl=int32(*_u8(a,uint32(s&255<<2)+uint32(_consts[174])))
aJ=ch^(ci^(cj<<24^bw^ck<<16^cl<<8))
*_i32(a,uint32(f+224))=aJ
aK=aJ^bx
*_i32(a,uint32(f+228))=aK
aL=aK^by
*_i32(a,uint32(f+232))=aL
t=bv^aL
*_i32(a,uint32(f+236))=t
if J==0{goto a
}
cm=int32(*_u8(a,uint32(t&255<<2)+uint32(_consts[171])))
cn= *_i32(a,uint32(f+208))
aM=1020
co=int32(*_u8(a,uint32(int32(uint32(t)>>22)&aM)+uint32(_consts[172])))
cp=int32(*_u8(a,uint32(int32(uint32(t)>>14)&aM)+uint32(_consts[173])))
cq=int32(*_u8(a,uint32(int32(uint32(t)>>6)&aM)+uint32(_consts[174])))
bz=cm^(cn^co<<24^cp<<16^cq<<8)
*_i32(a,uint32(f+240))=bz
cr= *_i32(a,uint32(f+212))
bA=cr^bz
*_i32(a,uint32(f+244))=bA
cs= *_i32(a,uint32(f+216))
bB=cs^bA
*_i32(a,uint32(f+248))=bB
bC=s^bB
*_i32(a,uint32(f+252))=bC
J=J+32
s=bC
bv=t
bw=aJ
bx=aK
by=aL
aH=aH+4
goto x
t: *_i32(a,uint32(d)+240)=10
goto g
u: *_i32(a,uint32(d)+240)=12
goto g
h:goto a
v:at= -160
be=F
au=24399120
y:l=d+at
b4= *_i32(a,uint32(au))
v= *_i32(a,uint32(l+172))
av=1020
b5=int32(*_u8(a,uint32(int32(uint32(v)>>14)&av)+uint32(_consts[172])))
b6=int32(*_u8(a,uint32(int32(uint32(v)>>6)&av)+uint32(_consts[173])))
bf=16
b7=int32(*_u8(a,uint32(v&255<<2)+uint32(_consts[174])))
b8=int32(*_u8(a,uint32(int32(uint32(v)>>22)&av)+uint32(_consts[171])))
aw=b4^(b5<<24^be^b6<<(uint(bf)%32)^b7<<8^b8)
*_i32(a,uint32(l+176))=aw
b9= *_i32(a,uint32(l+164))
bg=b9^aw
*_i32(a,uint32(l+180))=bg
ca= *_i32(a,uint32(l+168))
bh=ca^bg
*_i32(a,uint32(l+184))=bh
*_i32(a,uint32(l+188))=v^bh
bi=at+bf
if bi!=0{at=bi
be=aw
au=au+4
goto y
}
goto h
w:H= -168
r=bl
bm=as
bn=F
bo=ao
bp=aq
az=24399120
z:n=H+d
cb= *_i32(a,uint32(az))
aA=1020
cc=int32(*_u8(a,uint32(int32(uint32(r)>>22)&aA)+uint32(_consts[171])))
cd=int32(*_u8(a,uint32(int32(uint32(r)>>14)&aA)+uint32(_consts[172])))
ce=int32(*_u8(a,uint32(int32(uint32(r)>>6)&aA)+uint32(_consts[173])))
cf=int32(*_u8(a,uint32(r&255<<2)+uint32(_consts[174])))
aB=cb^(cc^(cd<<24^bn^ce<<16^cf<<8))
*_i32(a,uint32(n+192))=aB
aC=aB^bo
*_i32(a,uint32(n+196))=aC
aD=aC^bp
*_i32(a,uint32(n+200))=aD
aE=bm^aD
*_i32(a,uint32(n+204))=aE
if H==0{goto h
}
cg= *_i32(a,uint32(n+184))
bq=cg^aE
*_i32(a,uint32(n+208))=bq
br=r^bq
*_i32(a,uint32(n+212))=br
H=H+24
r=br
bm=aE
bn=aB
bo=aC
bp=aD
az=az+4
goto z
}
func Fn20405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,g,h,i,j,k,c,l,n,o,p,d,b,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+696)
if h!=3{goto d
}
d=0
e:b=d
b:q=m.G0
m.G0=q+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:if l5==0{goto f
}
i= *_i32(a,uint32(l0)+112)
if uint32(l3)<uint32(l5){goto g
}
n= *_i32(a,uint32(i)+12)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l4,l5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=base.B2i32(o!=0)
goto e
f: *_i32(a,uint32(l2))=0
b=1
goto b
g:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9134896,295,8667158)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,57,106,c,c)
a=m.M
l=m.ExcPending
if l==0{b=0
goto b
}
a:return 0
}
func Fn20406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,b,o,c,p,q,r,d,e int32
var s int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+112)
j=int32(*_u8(a,uint32(l0)+80))
if j&2!=0{goto b
}
k= *_i32(a,uint32(l0)+684)
if k!=0{goto b
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134896,337,8803310)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
Fn17930(m,57,119,b,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
d:s=m.G0
m.G0=s+32
return e
c:base.Wasm_trap_unreachable()
for{}
b:c=0
p= *_i32(a,uint32(i)+12)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,c,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if 0<q{goto e
}
d=0
f:e=d
goto d
a:return 0
e: *_i32(a,uint32(l0)+696)=3
*_i32(a,uint32(l2))=0
d=1
goto f
}
func Fn20880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,j,k,d,e,l,f,g int32
b= *_i32(a,uint32(l1)+8)
if b!=0{goto c
}
j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=j
k= *_i32(a,uint32(l0)+8)
if k==0{goto d
}
e:d=216
e=Fn18826(m,d,9129270,517)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+16)=e
if e!=0{g=d
goto b
}
return 0
b: *_i32(a,uint32(l0)+20)=g
return 1
d:f=0
*_i32(a,uint32(l0)+16)=f
g=f
goto b
c:c=Fn18843(m,b,112,9129270,506)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+8)=c
if c==0{goto f
}
i= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=i
goto e
a:return 0
f:return 0
}
func Fn21368(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,c,e,h,i,j,k,l,f,n,o,d int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+144)
if e==0{goto d
}
if l1==0{goto b
}
l= *_i32(a,uint32(c)+52)
f=Fn18843(m,e,l,9123696,282)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1))=f
if f!=0{goto b
}
d=0
c:m.G0=b+16
return d
d:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9123696,277,8413130)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(c))
*_i32(a,uint32(b))=j
Fn17930(m,57,220,8954404,b)
a=m.M
k=m.ExcPending
if k==0{d=0
goto c
}
a:return 0
b:o= *_i32(a,uint32(c)+52)
d=o
goto c
}
func Fn21401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,j,f,k,c,b,l,n,o,p,d,q,r,s,t,u int32
var g,v,w,e,x,h int32
_=v
if l3!=0{goto c
}
c=0
if l4&3!=0{goto d
}
h=c
e:return h
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123217,230,8982970)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
d:b=Fn18566(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{e=c
goto b
}
n=Fn18582(m,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{e=c
goto b
}
p= *_i32(a,uint32(l0))
d=Fn20062(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{e=c
goto b
}
if l4&1==0{goto f
}
t=Fn21048(m,d,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=t
g:v=Fn17198(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=g
b:Fn18570(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=e
goto e
f:r=Fn21050(m,d,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
goto g
}
func Fn21404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,j,f,k,c,b,l,n,o,p,d,q,r,s,t,u int32
var g,v,w,e,x,h int32
_=v
if l3!=0{goto c
}
c=0
if l4&3!=0{goto d
}
h=c
e:return h
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123217,234,8982952)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
d:b=Fn18566(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{e=c
goto b
}
n=Fn18490(m,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{e=c
goto b
}
p= *_i32(a,uint32(l0))
d=Fn20062(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{e=c
goto b
}
if l4&1==0{goto f
}
t=Fn21048(m,d,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=t
g:v=Fn17198(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=g
b:Fn18570(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=e
goto e
f:r=Fn21050(m,d,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
goto g
}
func Fn21476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,b,d,k,g,l,n,o,p,q,r,s,t,u,e int32
var v,w,h,x,i,y,z,f int32
c=0
if l1==c{f=c
goto a
}
if l0==0{f=c
goto a
}
j= *_i32(a,uint32(l0)+4)
b=l1+8
d=j+8
if b==0{goto d
}
if d==0{goto d
}
k= *_i32(a,uint32(b)+4)
g=0
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(d))
o=Fn17326(m,l,n)
a=m.M
if o!=0{e=g
goto b
}
p= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(d)+8)
r=Fn17326(m,p,q)
a=m.M
if r!=0{e=g
goto b
}
if k==g{e=1
goto b
}
s= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(d)+4)
u=Fn17326(m,s,t)
a=m.M
e=base.B2i32(u==0)
b:if e!=0{goto e
}
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
Fn17929(m,9129468,168,8569737)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
h=0
Fn17930(m,57,203,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
return 0
a:return f
e:i= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=i+1
if base.B2i32(0<i)==0{f=c
goto a
}
y= *_i32(a,uint32(l0)+8)
Fn18147(m,y)
a=m.M
z=m.ExcPending
if z==0{*_i32(a,uint32(l0)+8)=l1
f=1
goto a
}
c:return 0
}
func Fn21546(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,d,k,g,b,l,c,h,n,i,o,p,q,r,f int32
e=0
j=m.G0
d=j-32
m.G0=d
if l0==e{goto c
}
k= *_i32(a,uint32(l0)+4)
g=k
d:b=Fn18827(m,68,9130851,110)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{f=e
goto b
}
*_i32(a,uint32(b))=l0
c=d+12
h=0
if l1==h{i=h
goto e
}
n=Fn37997(m,l1)
a=m.M
i=n
e: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
o=Fn20070(m,b+8,d+12,0,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto f
}
*_i32(a,uint32(b)+64)=1
f=b
b:m.G0=d+32
return f
c:g=0
goto d
a:return 0
f:Fn21534(m,b,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,b,9130851,123)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=e
goto b
}
func Fn21640(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p int32
var b int64
c= *_i32(a,uint32(l0))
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
if p==0{*_i32(a,uint32(l0)+44)=0
b=0
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,d,i,j,k,e,l,b,n,o,p,q,r,s int32
var t,c int32
f= *_i32(a,uint32(l0)+8)
g=Fn17770(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=base.I32_div_s(g+7,int32(8))
if base.B2i32(l4==d)&base.B2i32(uint32(d)<=uint32(l3))==0{goto c
}
e=0
l= *_i32(a,uint32(l1)+44)
b=Fn17281(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{c=e
goto b
}
o=Fn17736(m,l1,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17285(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if o==0{c=e
goto b
}
r= *_i32(a,uint32(l1)+12)
s=Fn17753(m,l2,l4,r,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=base.B2i32(0<s)
b:return c
a:return 0
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9126502,523,8775071)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17930(m,57,142,9017709,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
}
func Fn21808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,f,j,g,k,e,l,h,n,o,d,p,i,q,r,a int32
b=0
if l1&4==b{a=b
goto a
}
if l0==0{a=b
goto a
}
f=Fn17719(m,l0,l2)
c=m.M
j=m.ExcPending
if j!=0{goto b
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if g==0{a=b
goto a
}
k= *(*int32)(unsafe.Add(c,uint32(g)+16))
if l3!=base.B2i32(k==1172){a=b
goto a
}
e=0
l=base.B2i32(l1&3==e)
h=l&base.B2i32(f!=e)
if l1&3==e{d=h
goto c
}
if f==0{d=h
goto c
}
n=Fn17718(m,l0,l2,l1&1)
c=m.M
o=m.ExcPending
if o!=0{goto b
}
d=base.B2i32(n!=0)
c:p=base.B2i32(l1&128==0)
i=p&d
if l1&128==0{a=i
goto a
}
if d==0{a=i
goto a
}
q=Fn17720(m,l0,l2)
c=m.M
r=m.ExcPending
if r!=0{goto b
}
a=base.B2i32(q!=0)
a:return a
b:return 0
}
func Fn22077(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,e,b,i,j,k,h,c,l,n,o,p,g int32
var d int64
f=0
e=m.G0
b=e+ -64
m.G0=b
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=f
i= *_i32(a,uint32(l0)+4)
j=Fn18039(m,i,l1,e+-52)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{g=f
goto b
}
h=16
*_i32(a,uint32(b)+12)=h
c=e+ -48
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=h
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8862253
l= *_i32(a,uint32(l0)+4)
n=Fn18046(m,l,e+-48)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{g=f
goto b
}
p= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=p
g=1
b:m.G0=b- -64
return g
a:return 0
}
func Fn22242(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,b,j,c,e,k,l,n,o,p,g,q,r,f int32
var h,s,t int64
d=0
i=m.G0
b=i-80
m.G0=b
if l0==d{f=d
goto a
}
j=int32(*_u8(a,uint32(l0)+16))
if j&1!=0{f=d
goto a
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8909969
e=b+12
*_i32(a,uint32(e)+16)=0
h=0
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=k
s= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=s
t= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=t
l=Fn22235(m,l0,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{goto c
}
g=0
d:q=int32(*_u8(a,uint32(l0)+16))
r=q|2
*_u8(a,uint32(l0)+16)=uint8(r)
f=g
a:m.G0=b+80
return f
b:return 0
c:o=Fn22236(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
g=o
goto d
}
func Fn22303(m*base.Module,l0 int32)int32{a:=m.M
var c,i,b,e,j,k,l,n,f,g,h,o,p,q,d int32
c=0
i=m.G0
b=i-80
m.G0=b
*_i32(a,uint32(b)+12)=c
if l0==c{d=c
goto a
}
e= *_i32(a,uint32(l0)+336)
if e==0{d=c
goto a
}
j=Fn17994(m,e,b+16,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{d=c
goto a
}
l= *_i32(a,uint32(l0)+348)
n= *_i32(a,uint32(l0)+344)
f= *_i32(a,uint32(l0)+340)
g= *_i32(a,uint32(b)+12)
if f!=g{goto c
}
h=0
d:if h!=0{d=c
goto a
}
o= *_i32(a,uint32(l0)+8)
p=Fn17808(m,b+16,g,n,l,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
d=p
a:m.G0=b+80
return d
b:return 0
c:h=f
goto d
}
func Fn22368(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,d,i,e,f,j,k,g,l,n,o int32
b=Fn18827(m,532,9129973,794)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto b
}
f=0
c:return f
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9129973,802,8425279)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=0
Fn17930(m,57,786691,g,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18343(m,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18829(m,b,9129973,783)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
b:base.MemoryCopy(m,b,l0,int32(532))
*_i32(a,uint32(b)+4)=0
c= *_i32(a,uint32(l0)+4)
if c!=0{goto e
}
e=0
f: *_i32(a,uint32(b)+4)=e
f=b
goto c
e:d= *_i32(a,uint32(c)+80)
*_i32(a,uint32(c)+80)=d+1
if base.B2i32(0<d)==0{goto d
}
i= *_i32(a,uint32(l0)+4)
e=i
goto f
}
func Fn22371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,c,i,j,k,l,n,o,p,q,b int32
if l1==0{goto b
}
d=int32(*_u8(a,uint32(l1)))
if d==0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9129973,716,8498611)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17930(m,57,122,8563597,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
b:if l2==0{goto e
}
c:c=0
i=Fn22363(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto d
}
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+76)
if l!=2{b=c
goto d
}
*_i32(a,uint32(l0)+268)=1
n=int32(*_u8(a,uint32(l0)+272))
o=n&224
*_u8(a,uint32(l0)+272)=uint8(o)
f:p=Fn22364(m,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
d:return b
a:return 0
e:h= *_i32(a,uint32(l0)+4)
if h!=0{goto f
}
goto c
goto c
}
func Fn22389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,c,i,j,k,l,n,o,p,q,b int32
if l1==0{goto b
}
d=int32(*_u8(a,uint32(l1)))
if d==0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9129973,750,8498642)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17930(m,57,122,8563597,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
b:if l2==0{goto e
}
c:c=0
i=Fn22363(m,l0,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto d
}
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+76)
if l!=3{b=c
goto d
}
*_i32(a,uint32(l0)+268)=4
n=int32(*_u8(a,uint32(l0)+272))
o=n&228
*_u8(a,uint32(l0)+272)=uint8(o)
f:p=Fn22364(m,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
d:return b
a:return 0
e:h= *_i32(a,uint32(l0)+4)
if h!=0{goto f
}
goto c
goto c
}
func Fn22451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,b,j,c,e,k,l,n,o,p,g,q,r,f int32
var h,s,t int64
d=0
i=m.G0
b=i-80
m.G0=b
if l0==d{f=d
goto a
}
j=int32(*_u8(a,uint32(l0)+16))
if j&1!=0{f=d
goto a
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8909969
e=b+12
*_i32(a,uint32(e)+16)=0
h=0
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=k
s= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=s
t= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=t
l=Fn22441(m,l0,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{goto c
}
g=0
d:q=int32(*_u8(a,uint32(l0)+16))
r=q|2
*_u8(a,uint32(l0)+16)=uint8(r)
f=g
a:m.G0=b+80
return f
b:return 0
c:o=Fn22442(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
g=o
goto d
}
func Fn22836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,c,d,k,l,e,n,b,o,p,q,f,g,r int32
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
c= *_i32(a,uint32(l0)+68)
if uint32(c)<=uint32(l3){goto b
}
c:g=1
d:r=m.G0
m.G0=r+32
return g
a:base.Wasm_trap_unreachable()
for{}
b:d= *_i32(a,uint32(l0)+52)
if d!=0{goto e
}
b=0
f:o= *_i32(a,uint32(l0)+116)
p= *_i32(a,uint32(l0)+48)
m.T0[p].(func(*base.Module,int32,int32,int32))(m,l2+b,l1+b,o)
a=m.M
q=m.ExcPending
if q!=0{goto g
}
f=b+c
if uint32(f)<=uint32(l3-c){b=f
goto f
}
goto c
e:k= *_i32(a,uint32(l0)+116)
l=int32(*_u8(a,uint32(l0)+80))
e=1
m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32))(m,l2,l1,l3,k,int32(uint32(l)>>(uint(e)%32))&e)
a=m.M
n=m.ExcPending
if n==0{g=1
goto d
}
g:return 0
}
func Fn22903(m*base.Module,l0 int32)int32{a:=m.M
var d,b,h,e,i,c,j,k,l,n,o,f int32
var p,g int64
d=0
if l0==d{goto c
}
b= *_i32(a,uint32(l0))
p= *_i64(a,uint32(l0)+136)
if 0<p{goto d
}
e:e=Fn22911(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
*_i32(a,uint32(l0)+36)=c
j=1
*_u8(a,uint32(l0)+151)=uint8(j)
g=0
*_i64(a,uint32(l0)+40)=g
k=65282
*_u16(a,uint32(l0)+148)=uint16(k)
*_i64(a,uint32(l0)+28)= -4294967295
*_i64(a,uint32(l0)+64)=g
*_i32(a,uint32(l0)+48)=c
if e==c{goto f
}
b:n=Fn22912(m,b,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=n
g:return f
c:return 0
d:Fn22910(m,b,l0)
a=m.M
h=m.ExcPending
if h==0{goto e
}
a:return 0
f:l=int32(*_u8(a,uint32(b)+87))
if l==0{f=d
goto g
}
goto b
goto b
}
func Fn23001(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var c int64
_,_=k,n
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b=l0-8
c= *_i64(a,uint32(b))
if 2<=uint64(c){goto b
}
g= *(*int32)(unsafe.Add(a,_consts[175]))
if g!=0{goto c
}
d:p= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
f:r=m.G0
m.G0=r+32
return
a:base.Wasm_trap_unreachable()
for{}
b: *_i64(a,uint32(b))=c-1
goto f
c:h= *(*int32)(unsafe.Add(a,_consts[176]))
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j==0{k=28166848
l= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=l-i
n=28166884
o= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=o-1
goto d
}
e:return
}
func Fn23019(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,c,d,k,e,l,n,f,g,h,o,p,q,i int32
if l0==0{goto c
}
b= *_i32(a,uint32(l0)+120)
if b==0{goto a
}
j=int32(*_u16(a,uint32(l0)+144))
if uint32(j)<=uint32(l1){goto a
}
e=b+l1*40
d:l=int32(*_u16(a,uint32(e)+16))
n=int32(*_u8(a,uint32(l&63)+uint32(_consts[180])))
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+36)
if g==0{goto e
}
b:p=Fn22912(m,f,g)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
i=p
g: *_i32(a,uint32(l0)+36)=i
return n
c:return 5
a:c= *_i32(a,uint32(l0))
d=25
*_i32(a,uint32(c)+64)=d
Fn22921(m,c,d)
a=m.M
k=m.ExcPending
if k==0{e=24564760
goto d
}
f:return 0
e:h=0
o=int32(*_u8(a,uint32(f)+87))
if o==h{i=h
goto g
}
goto b
goto b
}
func Fn23183(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,c,b,d,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_=l,o
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto b
}
c:s=m.G0
m.G0=s+32
return 0
a:base.Wasm_trap_unreachable()
for{}
b:b=c
d:d= *_i32(a,uint32(b))
h= *(*int32)(unsafe.Add(a,_consts[175]))
if h!=0{goto e
}
f:q= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
if d!=0{b=d
goto d
}
goto c
e:i= *(*int32)(unsafe.Add(a,_consts[176]))
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k==0{l=28166848
n= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=n-j
o=28166884
p= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[178]))=p-1
goto f
}
g:return 0
}
func Fn23315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,f,g,t,u,v,h,l,n,b,w,x,y,c int32
var z,d,A,B,C,D,i,o,p,e,E,F,G,j,H,I int32
var k,J int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
f= *_i32(a,uint32(l0))
if f==0{goto e
}
if 2<=l1{goto f
}
I= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0))=I
*_i64(a,uint32(f)+8)=0
k=f
a:J=m.G0
m.G0=J+32
return k
d:base.Wasm_trap_unreachable()
for{}
e:k=0
goto a
f:g=l1-1
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
h= *_i32(a,uint32(l0))
if h==0{goto h
}
if 2<=g{goto i
}
y= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0))=y
*_i64(a,uint32(h)+8)=0
c=h
b:z=m.G0
m.G0=z+32
d= *_i32(a,uint32(l0))
if d==0{goto j
}
*_i32(a,uint32(d)+12)=c
A= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0))=A
B=m.G0
C=m.G4
if B-C<65536{goto k
}
D=m.G0
m.G0=D-32
i= *_i32(a,uint32(l0))
if i==0{goto l
}
if 2<=g{goto m
}
G= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0))=G
*_i64(a,uint32(i)+8)=0
j=i
c:H=m.G0
m.G0=H+32
*_i32(a,uint32(d)+8)=j
k=d
goto a
g:base.Wasm_trap_unreachable()
for{}
h:c=0
goto b
i:l=g-1
n=Fn23315(m,l0,l)
a=m.M
b= *_i32(a,uint32(l0))
if b!=0{*_i32(a,uint32(b)+12)=n
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0))=w
x=Fn23315(m,l0,l)
a=m.M
*_i32(a,uint32(b)+8)=x
c=b
goto b
}
c=n
goto b
j:k=c
goto a
k:base.Wasm_trap_unreachable()
for{}
l:j=0
goto c
m:o=g-1
p=Fn23315(m,l0,o)
a=m.M
e= *_i32(a,uint32(l0))
if e!=0{*_i32(a,uint32(e)+12)=p
E= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0))=E
F=Fn23315(m,l0,o)
a=m.M
*_i32(a,uint32(e)+8)=F
j=e
goto c
}
j=p
goto c
}
func Fn23326(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,k,l,b,n,o,p,q,d,r,s int32
var e,f,g int64
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
m.G0=j-32
c= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+4)=k
l= *_i32(a,uint32(c))
b= *_i32(a,uint32(l)+228)
*_i32(a,uint32(b)+24)=l1
n= *(*int32)(unsafe.Add(a,_consts[181]))
o= *_i32(a,uint32(b)+52)
if l1<0{e=1000000000
p= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(b)+32)
f=base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10,base.I64_extend_i32_s(p+q))
if e<=f{g=e
}else{g=f
}
d=base.I32_wrap_i64(g)
}else{d=l1
}
m.T0[n].(func(*base.Module,int32,int32))(m,o,d)
a=m.M
r=m.ExcPending
if r!=0{return
}
s=m.G0
m.G0=s+32
return
}
}
func Fn23731(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,b,d,o,p,q,f,g int32
var e,h,i,j,r int64
k=int32(*_u8(a,uint32(l1)))
if k!=168{goto a
}
c= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(l1)+28)
if l!=n{goto a
}
b=int32(*_i16(a,uint32(l1)+32))
if b<0{goto a
}
d= *_i32(a,uint32(l1)+44)
o=int32(*_u8(a,uint32(d)+28))
if o&96==0{goto b
}
p= *_i32(a,uint32(d)+4)
q=int32(*_u8(a,uint32(p+b*12)+10))
if q&96==0{goto b
}
e= -1
h=int64(*_i16(a,uint32(d)+34))
if 63<h{goto c
}
i=e<<(uint(h)%64)^e
d:j=i
e:r= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+24)=j|r
a:return 0
b:f=63
if uint32(f)<=uint32(b){goto f
}
g=b
g:j=int64(1)<<(uint(base.I64_extend_i32_u(g))%64)
goto e
c:i=e
goto d
f:g=f
goto g
}
func Fn24049(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
_,_=o,q
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
d:u=m.G0
m.G0=u+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(l0))
if g!=0{goto e
}
b=8
f:h= *_i32(a,uint32(l0+b))
m.T0[h].(func(*base.Module,int32))(m,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[175]))
if j!=0{goto g
}
h:s= *(*int32)(unsafe.Add(a,_consts[179]))
m.T0[s].(func(*base.Module,int32))(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
e:b=24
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
func Fn24328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,b,f,d,g,h,i,q,r,s,j,k,l,n,o int32
var e int32
c=0
p=m.G0
b=p-16
m.G0=b
f= *_i32(a,uint32(l1)+192)
if f==c{e=c
goto a
}
d=f
b:g= *_i32(a,uint32(d))
h= *_i32(a,uint32(g)+4)
if h&16!=0{goto c
}
if h&3!=0{e=c
goto a
}
o= *_i32(a,uint32(d)+4)
if o!=0{d=o
goto b
}
e=c
a:m.G0=b+16
return e&255
c:i=0
*_i32(a,uint32(b)+12)=i
q= *_i32(a,uint32(g)+52)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l0,9,b+12,i)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
j=0
k= *_i32(a,uint32(b)+12)
if uint32(k)<=255{goto e
}
l=j
f:if r!=0{goto g
}
n=l
h:e=n
goto a
d:return 0
e:l=k
goto f
g:n=j
goto h
}
func Fn24426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,d,t,b,u,v,w,f,g,x,h,i,j,y,z,k int32
var A,I,c,B,C,D,l,n,E,o,p,q,F,G,r,J int32
var e,K,L,N,O,s int32
H=m.G0
d=H-16
m.G0=d
t=d+4
*_i64(a,uint32(t)+4)=0
*_i32(a,uint32(t))=l1
b=d+4
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u))
if v==0{goto a
}
w= *_i32(a,uint32(b)+8)
if w!=0{goto d
}
e:g= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(u)+16)
if uint32(x)<=uint32(g){goto a
}
h=v+g<<2
i=g
f:j= *_i32(a,uint32(h))
if j!=0{goto g
}
y=i+1
if x!=y{h=h+4
i=y
goto f
}
a:z=0
h:k=z
i:if k==0{s=0
goto b
}
A=k
j:I= *_i32(a,uint32(A)+4)
c=d+4
B= *_i32(a,uint32(c))
C= *_i32(a,uint32(B))
if C==0{goto c
}
D= *_i32(a,uint32(c)+8)
if D!=0{goto k
}
l:n= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(B)+16)
if uint32(E)<=uint32(n){goto c
}
o=C+n<<2
p=n
m:q= *_i32(a,uint32(o))
if q!=0{goto n
}
F=p+1
if E!=F{o=o+4
p=F
goto m
}
c:G=0
o:r=G
p:J= *_i32(a,uint32(I))
e=J
q:if e!=0{goto r
}
if r!=0{A=r
goto j
}
s=0
b:m.G0=d+16
return s
d:f= *_i32(a,uint32(w))
*_i32(a,uint32(b)+8)=f
if f!=0{z=f
goto h
}
goto e
g: *_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=i+1
k=j
goto i
k:l= *_i32(a,uint32(D))
*_i32(a,uint32(c)+8)=l
if l!=0{G=l
goto o
}
goto l
n: *_i32(a,uint32(c)+8)=q
*_i32(a,uint32(c)+4)=p+1
r=q
goto p
r:K= *_i32(a,uint32(e)+4)
L= *_i32(a,uint32(e)+12)
N=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l0,K,l2)
a=m.M
O=m.ExcPending
if O!=0{goto s
}
if N!=1{e=L
goto q
}
s=1
goto b
s:return 0
}
func Fn24464(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:Fn24276(m,l0+8)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn24276(m,l0+40)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn24796(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+76)
Fn24599(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn24276(m,l0+80)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn24276(m,l0+112)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+144)
n= *(*int32)(unsafe.Add(a,_consts[182]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.MemoryFill(m,l0,int32(0),int32(176))
*_i32(a,uint32(l0)+4)=c
p= *(*int32)(unsafe.Add(a,_consts[182]))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
d:Fn25480(m,b)
a=m.M
d=m.ExcPending
if d==0{goto e
}
a:return
}
func Fn24466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,c,i,f,j,k,l,n,e,g,d int32
h=m.G0
b=h-16
m.G0=b
c= *_i32(a,uint32(l4)+8)
i= *_i32(a,uint32(c)+4)
f=Fn24288(m,c+40,l1,l2,16171,l4,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if f!=0{goto c
}
e= *_i32(a,uint32(b)+12)
if e==0{d= -504
goto a
}
if e<0{goto d
}
g=e
e:d=g
a:m.G0=b+16
return d
b:return 0
c:if f==81{goto f
}
Fn24486(m,i,9147739,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
d= -902
goto a
f:k=int32(*_u8(a,uint32(c)+172))
l=k|8
*_u8(a,uint32(c)+172)=uint8(l)
d= -504
goto a
d:g= -902
goto e
}
func Fn24541(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,c,j,d,e,f,k,l int32
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g))
if h==0{goto a
}
i= *_i32(a,uint32(l0)+8)
if i!=0{goto b
}
c:c= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(g)+16)
if uint32(j)<=uint32(c){goto a
}
d=h+c<<2
e=c
d:f= *_i32(a,uint32(d))
if f!=0{goto e
}
k=e+1
if j!=k{d=d+4
e=k
goto d
}
a:l=0
f:return l
b:b= *_i32(a,uint32(i))
*_i32(a,uint32(l0)+8)=b
if b!=0{l=b
goto f
}
goto c
e: *_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+4)=e+1
return f
}
func Fn24651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,d,i,j,e,k,l,p,q,n,o,f,r,s int32
var t,b int32
g=1
c= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+4)
if c!=0{d=g
}else{d=base.B2i32(c|h==0)-g
}
i=16
j=l0+i
e= *_i32(a,uint32(j)+4)
k=l1+i
l= *_i32(a,uint32(k)+4)
if c==0{b=d
}else{if h==0{b=d
}else{p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l1))
n=Fn37990(m,p,q)
a=m.M
if n!=0{b=n
}else{o=1
if e!=0{f=o
}else{f=base.B2i32(e|l==0)-o
}
if e==0{b=f
}else{if l==0{b=f
}else{r= *_i32(a,uint32(j))
s= *_i32(a,uint32(k))
t=Fn37990(m,r,s)
a=m.M
b=t
}
}
}
}
}
return b
}
func Fn24883(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,k,b,l,d,n,e,f,g,h,i,j int32
c=0
*_u16(a,uint32(l0)+12)=uint16(c)
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=l2
*_u16(a,uint32(l0)+16)=uint16(c)
k=int32(*_u16(a,uint32(l2)+32))
*_u16(a,uint32(l0)+14)=uint16(k)
b= *_i32(a,uint32(l1)+304)
l=int32(*_u8(a,uint32(l0)+18))
d=1
n=l&248|d
*_u8(a,uint32(l0)+18)=uint8(n)
if b==d{}else{e=3
f=64
g=b<<2
h=b<<(uint(e)%32)&f|((0-b&1)&e|g&8)
if b&f!=0{i=h|384
}else{i=h
}
j=i|g&16
if j==0{}else{*_u16(a,uint32(l0)+14)=uint16(j)
}
}
return
}
func Fn24908(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,c,i,d,j,f,k,l,n,o,e int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+16)
c=Fn25192(m,h,8746239)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l2)+4)
if c==0{e=2
goto b
}
if d!=0{goto c
}
*_i32(a,uint32(b))=l1
n=Fn24897(m,l0,c,8620404,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=n
b:m.G0=b+32
return e
a:return 0
c:j=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b)+16)=l1
if j!=0{goto d
}
f=9359020
e: *_i32(a,uint32(b)+20)=f
k=Fn24897(m,l0,c,8612899,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=k
goto b
d:f=d
goto e
}
func Fn24944(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,c,i,d,j,f,k,l,n,o,e int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+16)
c=Fn25192(m,h,8746280)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l2)+4)
if c==0{e=2
goto b
}
if d!=0{goto c
}
*_i32(a,uint32(b))=l1
n=Fn24833(m,l0,c,8620378,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=n
b:m.G0=b+32
return e
a:return 0
c:j=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b)+16)=l1
if j!=0{goto d
}
f=9359020
e: *_i32(a,uint32(b)+20)=f
k=Fn24833(m,l0,c,8612888,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=k
goto b
d:f=d
goto e
}
func Fn24965(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,c int32
var f,g,d,h,i,j int64
b=int32(*_u8(a,uint32(l0)+72))
if b&1!=l1{goto a
}
b:return
a:f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l0)+64)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+56)=g
e=b&254|l1
*_u8(a,uint32(l0)+72)=uint8(e)
if l1!=0{*_i64(a,uint32(l0)+40)=0
goto b
}
*_i64(a,uint32(l0)+48)=0
*_i64(a,uint32(l0)+32)=1000000
d= *_i64(a,uint32(l0))
*_i64(a,uint32(l0)+16)=d
h= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+24)=h
*_i64(a,uint32(l0)+40)=d
c=l0+56
i= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=i
j= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(c)+8)=j
return
}
func Fn24977(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,e,d,k,b,l,n,o,p,f,q,r,s,g int32
var c,t int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
e=32
m.G0=j-e
d=27
k= *(*int32)(unsafe.Add(a,_consts[183]))
b=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{c=d
goto b
}
*_i32(a,uint32(b)+12)=1000000
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
n=Fn25190(m,l1,8746218,b,16375)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=d
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[183]))
f=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{c=d
goto b
}
r=Fn24522(m,l0,8398601,f,16376)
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
func Fn25089(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,c,i,d,j,f,k,l,n,o,e int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+16)
c=Fn25192(m,h,8746156)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l2)+4)
if c==0{e=2
goto b
}
if d!=0{goto c
}
*_i32(a,uint32(b))=l1
n=Fn24833(m,l0,c,8620378,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=n
b:m.G0=b+32
return e
a:return 0
c:j=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b)+16)=l1
if j!=0{goto d
}
f=9359020
e: *_i32(a,uint32(b)+20)=f
k=Fn24833(m,l0,c,8612888,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=k
goto b
d:f=d
goto e
}
func Fn25099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,i,d,e,j,k,f,c,l,n,o,p,b,q int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
switch l2-11{case 0:goto c
default:case 4:goto d
}
e:c= *_i32(a,uint32(l0)+4)
if c==0{goto f
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+52)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
b=o
a:q=m.G0
m.G0=q+32
return b
b:base.Wasm_trap_unreachable()
for{}
d:f=0
*_i32(a,uint32(l4))=f
b=f
goto a
c:d= *_i32(a,uint32(l0)+8)
if d==0{goto e
}
e= *_i32(a,uint32(d)+36)
j=int32(*_u16(a,uint32(e)+20))
*_i32(a,uint32(l3))=j
k= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l4))=k
b=0
goto a
f:b=48
goto a
g:return 0
}
func Fn25158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,l,c,d,e,g,h,i,j int32
var k int64
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(f){goto a
}
b:h= -1
i= -1
j=0
c: *_i32(a,uint32(l1))=i
*_i32(a,uint32(l0)+8)=h
return j
a:l= *_i32(a,uint32(l0))
c=b
d=l+b<<3
e=0-b<<6
d:k= *_i64(a,uint32(d))
if k!=0{goto e
}
g=c+1
if f!=g{c=g
d=d+8
e=e+ -64
goto d
}
goto b
e:h=c
i=base.I32_wrap_i64(base.I64_ctz(k))-e
j=1
goto c
}
func Fn25193(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,e,b,g,h int32
var i,j,k,l,n int64
f= *_i32(a,uint32(l0)+4)
if f==0{goto b
}
c= *_i32(a,uint32(l0)+20)
if c!=0{e=c
goto a
}
d= *_i32(a,uint32(l0)+44)
if d!=0{e=d
goto a
}
return l0
b:return l0
a:b= *_i32(a,uint32(e)+144)
if l0!=b{goto c
}
d:return b
c:i= *_i64(a,uint32(l0)+432)
*_i64(a,uint32(b)+432)=i
j= *_i64(a,uint32(l0)+440)
*_i64(a,uint32(b)+440)=j
k= *_i64(a,uint32(l0)+1000)
*_i64(a,uint32(b)+1000)=k
l= *_i64(a,uint32(l0)+952)
*_i64(a,uint32(b)+952)=l
n= *_i64(a,uint32(l0)+976)
*_i64(a,uint32(b)+976)=n
g= *_i32(a,uint32(b)+1076)
h= *_i32(a,uint32(l0)+1076)
*_i32(a,uint32(b)+1076)=g&-3|h&2
goto d
}
func Fn25346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,b,d,e,h,i,j,k,l,c int32
f=0
g=m.G0
b=g-32
m.G0=b
if l2==f{c=f
goto a
}
d=int32(*_u8(a,uint32(l2)))
if d==0{c=d
goto a
}
if d!=47{goto c
}
d: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
i=Fn25396(m,l0,8610180,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c=i
a:m.G0=b+32
return c
e: *_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=l1
k=Fn25396(m,l0,8610180,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn38023(m,e)
a=m.M
c=k
goto a
c:e=Fn37794(m,l2,0)
a=m.M
if e!=0{goto e
}
h=1
*_u8(a,uint32(l3))=uint8(h)
goto d
b:return 0
}
func Fn25347(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,j,f,k,l,n,g,o,e,p,h,q,i,d int32
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l2)+4)
if j!=0{goto c
}
d:d=0
a:m.G0=b- -64
return d
c: *_i32(a,uint32(b)+16)=l1
f=Fn25396(m,l0,9510123,c+-48)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if f!=0{d=f
goto a
}
l= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l2)+4)
g=Fn25063(m,c+-32,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if g!=0{d=g
goto a
}
e=0
e:p=int32(*_u8(a,uint32(c+-32+e)))
*_i32(a,uint32(b))=p
h=Fn25396(m,l0,8432604,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if h!=0{d=h
goto a
}
i=e+1
if i!=32{e=i
goto e
}
goto d
b:return 0
}
func Fn25365(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,i,j,d,k,e,l,f,n,o,p,g,q,r,s int32
var t,b int32
h= *_i32(a,uint32(l0)+16)
c=Fn25192(m,h,8746260)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if l1!=0{goto c
}
if c==0{goto c
}
Fn25384(m,l0,c,52)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:d=2
k= *_i32(a,uint32(l0)+16)
e=Fn25192(m,k,8746260)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=Fn24524(m,l0,8398643)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{b=d
goto b
}
if f==0{b=d
goto b
}
if l1==0{goto d
}
g=l1
e:q=Fn24803(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{b=42
goto b
}
s=int32(*_u8(a,uint32(l0)+199))
t=s&252
*_u8(a,uint32(l0)+199)=uint8(t)
b=g
b:return b
a:return 0
d:o=Fn25366(m,l0,e,f,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=o
goto e
}
func Fn25424(m*base.Module,l0 int32){a:=m.M
var e,l,b,d,f,g,h,i,n,c,j,k int32
e= *_i32(a,uint32(l0)+4)
if e==0{goto a
}
l= *_i32(a,uint32(l0))
b=e-1
d=l
b:f=int32(*_u8(a,uint32(d)))
if base.B2i32(f!=32)&base.B2i32(f!=9)==0{goto c
}
n= *_i32(a,uint32(l0))
c=b
d:j=int32(*_u8(a,uint32(c+n)))
if base.B2i32(j!=32)&base.B2i32(j!=9)!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
k=c-1
if k!= -1{c=k
goto d
}
a:return
c: *_i32(a,uint32(l0)+4)=b
g=1
h=d+g
*_i32(a,uint32(l0))=h
i=b-g
if i!= -1{b=i
d=h
goto b
}
goto a
goto a
}
func Fn25509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c,k int32
b= *_i32(a,uint32(l0)+56)
if b==0{goto b
}
d= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(d)+1623))
if(base.B2i32(e==0)^b)&1!=0{goto b
}
f= *_i32(a,uint32(l1)+12)
if f==0{goto c
}
a:return 0
d:Fn37790(m,9260152,9125777,2447,9108566)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
c:h=int32(*_u8(a,uint32(l0)+92))
if h&2!=0{goto a
}
i= *_i32(a,uint32(l1)+8)
if b<=i{goto a
}
j= *_i32(a,uint32(l0)+40)
if j!=0{goto d
}
c= *_i32(a,uint32(l1)+4)
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+4)=l0
goto a
b:g= *_i32(a,uint32(l1)+12)
if g==0{goto a
}
goto c
f: *_i32(a,uint32(l0)+40)=c
goto g
e:return 0
}
func Fn25600(m*base.Module,l0 int32)int32{a:=m.M
var h,d,b,e,i,j,c,f,g,k,l,n,o,p,q,r int32
h= *_i32(a,uint32(l0)+76)
d= *_i32(a,uint32(h+324)+4)
if d!=0{goto c
}
d:return 0
b:q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+20)
return q-r
c:b=d
e:e= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+16)
if uint32(i)<5{goto a
}
j= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(j+1))
f=8
g=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c,f)
k= *_i32(a,uint32(b)+12)
l=int32(*_u8(a,uint32(k)))
switch l-94{case 0:goto f
case 1:goto g
default:}
a:if e!=0{b=e
goto e
}
goto d
f:p= *_i32(a,uint32(l0)+28)
if p==g{goto b
}
goto a
g:n= *_i32(a,uint32(l0)+28)
if n!=g{goto a
}
o=int32(*_u8(a,uint32(l0)+66))
if o!=2{goto a
}
goto b
goto b
}
func Fn25671(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,d,p,q,c,r int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b=Fn25725(m,l0,56)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+36)=16614
*_i32(a,uint32(b)+32)=16615
*_i32(a,uint32(b)+40)=l0
if l1!=0{goto e
}
n=Fn15007(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
f:if d!=0{goto g
}
*_i32(a,uint32(l2))=b
c=0
b:r=m.G0
m.G0=r+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:i=Fn25714(m,l0,-6,8738681)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
goto b
e:k=Fn14993(m,b,-1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
goto f
g:p= *_i32(a,uint32(l0)+12)
m.T0[p].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= -40
goto b
}
func Fn25877(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,g,h,p,i,q,r,d,s,t,e,j,k,c int32
var f,u,v,l int32
n=m.G0
b=n-16
m.G0=b
if l0!=0{goto c
}
d:d=0
s=Fn25846(m,l0,d,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
l=d
f:m.G0=b+16
return l
c:Fn25836(m,l0,b+7,9)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g= *_i32(a,uint32(l0)+220)
h=768
p=int32(*_u8(a,uint32(l0)+391))
if p&32!=0{goto g
}
i=base.B2i32(g&2048==0)
h:if i==0{goto i
}
q= *_i32(a,uint32(l0)+416)
r=Fn14991(m,q,b+7,9)
a=m.M
*_i32(a,uint32(l0)+416)=r
i:goto d
a:return 0
g:i=base.B2i32(g&h!=h)
goto h
e:e= *_i32(a,uint32(b)+7)
j=16
k= -16711936
c=8
f= *_i32(a,uint32(b)+11)
u=int32(*_u8(a,uint32(b)+15))
if l0==0{goto b
}
if l1==0{goto b
}
*_u8(a,uint32(l1)+160)=uint8(u)
*_i32(a,uint32(l1)+156)=int32(uint32((f^base.I32_rotr(f,j))&k)>>(uint(c)%32))^base.I32_rotr(f,c)
*_i32(a,uint32(l1)+152)=int32(uint32((e^base.I32_rotr(e,j))&k)>>(uint(c)%32))^base.I32_rotr(e,c)
v= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=v|128
b:l=3
goto f
}
func Fn26004(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,d,i,e,j,k,l,n,c,o,f,g int32
h=m.G0
b=h-16
m.G0=b
d= *_i32(a,uint32(l0))
i= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(l0)+4)
if uint32(i-e)<=3{goto a
}
n= *_i32(a,uint32(d))
c= *_i32(a,uint32(n+e))
*_i32(a,uint32(l1))=c
o= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=o+4
f=8
*_i32(a,uint32(l1))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c,f)
g=1
b:m.G0=b+16
return g
a:j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=k
Fn25952(m,j,9334741,b)
a=m.M
l=m.ExcPending
if l==0{g=0
goto b
}
return 0
}
func Fn26021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,n,d,b,t,o,p,i,c,u,e,j,k,v,f,g int32
var w,l,x,y,q,r,z,A,h int32
s=l1
n=26
d= *_i32(a,uint32(l0)+4)
if d== -1{h=n
goto a
}
b= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b)+4)
if uint32(t)<=uint32(d){goto c
}
q=b
r=d
d:z= *_i32(a,uint32(q))
*_u8(a,uint32(r+z))=uint8(s)
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=A+1
h=0
a:return h
c:o=d+1
p=o&1048575
if p!=0{goto e
}
i=0
f:if uint32(i^-1)<=uint32(d){h=n
goto a
}
c=i+o
u= *_i32(a,uint32(b)+4)
if c!=u{goto g
}
h:l=0
i:if l!=0{h=l
goto a
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
q=x
r=y
goto d
e:i=1048576-p
goto f
g:if c==0{goto j
}
e=Fn25953(m,c)
a=m.M
if e==0{goto k
}
j= *_i32(a,uint32(b)+4)
if j==0{f=c
g=e
goto b
}
if uint32(j)<uint32(c){goto l
}
k=c
m:if k==0{f=c
g=e
goto b
}
v= *_i32(a,uint32(b))
base.MemoryCopy(m,e,v,k)
f=c
g=e
b:w= *_i32(a,uint32(b))
Fn38023(m,w)
a=m.M
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=g
goto h
j:f=0
g=0
goto b
k:l=26
goto i
l:k=j
goto m
}
func Fn26022(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,e,c,r,p,i,b,s,d,j,k,t,f,g,u int32
var l,q,v,w,x,y,z,h int32
n=26
o= *_i32(a,uint32(l0)+4)
if 4294967293<uint32(o){h=n
goto a
}
e=o+2
c= *_i32(a,uint32(l0))
r= *_i32(a,uint32(c)+4)
if uint32(r)<uint32(e){goto c
}
d:q=8
v=(l1<<(uint(q)%32)|int32(uint32(l1)>>(uint(q)%32)))&65535
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w))
y= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(x+y))=uint16(v)
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=z+2
h=0
a:return h
c:p=e&1048575
if p!=0{goto e
}
i=0
f:if uint32(i^-1)<uint32(e){h=n
goto a
}
b=e+i
s= *_i32(a,uint32(c)+4)
if b!=s{goto g
}
h:l=0
i:if l!=0{h=l
goto a
}
goto d
e:i=1048576-p
goto f
g:if b==0{goto j
}
d=Fn25953(m,b)
a=m.M
if d==0{goto k
}
j= *_i32(a,uint32(c)+4)
if j==0{f=b
g=d
goto b
}
if uint32(j)<uint32(b){goto l
}
k=b
m:if k==0{f=b
g=d
goto b
}
t= *_i32(a,uint32(c))
base.MemoryCopy(m,d,t,k)
f=b
g=d
b:u= *_i32(a,uint32(c))
Fn38023(m,u)
a=m.M
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=g
goto h
j:f=0
g=0
goto b
k:l=26
goto i
l:k=j
goto m
}
func Fn26023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,e,c,r,p,i,b,s,d,j,k,t,f,g,u int32
var l,q,v,w,x,y,h int32
n=26
o= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(o){h=n
goto a
}
e=o+4
c= *_i32(a,uint32(l0))
r= *_i32(a,uint32(c)+4)
if uint32(r)<uint32(e){goto c
}
d:q=8
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v))
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(w+x))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(l1,q)
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=y+4
h=0
a:return h
c:p=e&1048575
if p!=0{goto e
}
i=0
f:if uint32(i^-1)<uint32(e){h=n
goto a
}
b=e+i
s= *_i32(a,uint32(c)+4)
if b!=s{goto g
}
h:l=0
i:if l!=0{h=l
goto a
}
goto d
e:i=1048576-p
goto f
g:if b==0{goto j
}
d=Fn25953(m,b)
a=m.M
if d==0{goto k
}
j= *_i32(a,uint32(c)+4)
if j==0{f=b
g=d
goto b
}
if uint32(j)<uint32(b){goto l
}
k=b
m:if k==0{f=b
g=d
goto b
}
t= *_i32(a,uint32(c))
base.MemoryCopy(m,d,t,k)
f=b
g=d
b:u= *_i32(a,uint32(c))
Fn38023(m,u)
a=m.M
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=g
goto h
j:f=0
g=0
goto b
k:l=26
goto i
l:k=j
goto m
}
func Fn26024(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var n,o,e,c,x,p,i,b,y,d,j,k,z,f,g,A int32
var l,B,C,D,E,h int32
var q,r,s,t,u,v,w int64
n=26
o= *_i32(a,uint32(l0)+4)
if 4294967287<uint32(o){h=n
goto a
}
e=o+8
c= *_i32(a,uint32(l0))
x= *_i32(a,uint32(c)+4)
if uint32(x)<uint32(e){goto c
}
d:q=56
r=65280
s=40
t=16711680
u=24
v=4278190080
w=8
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(B))
D= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(C+D))=l1<<(uint(q)%64)|l1&r<<(uint(s)%64)|(l1&t<<(uint(u)%64)|l1&v<<(uint(w)%64))|(int64(uint64(l1)>>(uint(w)%64))&v|int64(uint64(l1)>>(uint(u)%64))&t|(int64(uint64(l1)>>(uint(s)%64))&r|int64(uint64(l1)>>(uint(q)%64))))
E= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=E+8
h=0
a:return h
c:p=e&1048575
if p!=0{goto e
}
i=0
f:if uint32(i^-1)<uint32(e){h=n
goto a
}
b=e+i
y= *_i32(a,uint32(c)+4)
if b!=y{goto g
}
h:l=0
i:if l!=0{h=l
goto a
}
goto d
e:i=1048576-p
goto f
g:if b==0{goto j
}
d=Fn25953(m,b)
a=m.M
if d==0{goto k
}
j= *_i32(a,uint32(c)+4)
if j==0{f=b
g=d
goto b
}
if uint32(j)<uint32(b){goto l
}
k=b
m:if k==0{f=b
g=d
goto b
}
z= *_i32(a,uint32(c))
base.MemoryCopy(m,d,z,k)
f=b
g=d
b:A= *_i32(a,uint32(c))
Fn38023(m,A)
a=m.M
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=g
goto h
j:f=0
g=0
goto b
k:l=26
goto i
l:k=j
goto m
}
func Fn26214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,g,h,i,d,j,b,o,p,c,e,f,q,r,k,s int32
var t,l int32
n= *_i32(a,uint32(l2))
if n!=0{goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[184]))
h=0
i=19
if uint64(2147418112-base.I64_extend_i32_u(i))<uint64(base.I64_extend_i32_u(g)){b=h
goto b
}
d=Fn38022(m,g+i)
a=m.M
if d==0{b=h
goto b
}
j=(d+19)& -16
*_i32(a,uint32(j-4))=d
b=j
b: *_i32(a,uint32(l2))=b
if b!=0{goto a
}
o= *_i32(a,uint32(l0)+44)
Fn26098(m,o,2,8863582,0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
a:c=l1
e=l0+14172
f=l3
e:if f!=0{goto f
}
return
c:return
f:q= *_i32(a,uint32(c))
if q!=0{goto d
}
r= *_i32(a,uint32(e))
k=Fn26111(m,8,r)
a=m.M
*_i32(a,uint32(c))=k
if k!=0{goto d
}
s= *_i32(a,uint32(l0)+44)
Fn26098(m,s,2,9160231,0)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
d:l=4
c=c+l
e=e+l
f=f-1
goto e
}
func Fn26323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var d,e,f,a,c,h,i,g,j,k,l,n int32
d=l0
e=l2
f=0
for{if uint32(f)<uint32(l4){a=d
c=0
for{if uint32(l3)<=uint32(c){break
}
h=a+l1<<1
i=int32(*(*uint16)(unsafe.Add(b,uint32(h))))
g=2
j=int32(*(*uint16)(unsafe.Add(b,uint32(a+g))))
k=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
l=int32(*(*uint16)(unsafe.Add(b,uint32(h+g))))
n=(i+(j+k)+l)<<1
*(*uint16)(unsafe.Add(b,uint32(e+c)))=uint16(n)
a=a+4
c=c+g
continue
break
}
d=d+l1<<2
e=e- -64
f=f+2
continue
}
break
break
}
return
}
func Fn26372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){j:=m.M
var h,a,b,c,d,e,i,k,f,g,l int32
h=0
a=h
b=h
for{if l2==a{break
}
l=int32(*(*uint8)(unsafe.Add(j,uint32(l4+a))))
a=a+1
b=b+l
continue
break
}
c=l5
d=l3
e=b
for{if d!=0{i=1
k=int32(*(*uint8)(unsafe.Add(j,uint32(c))))
c=c+i
d=d-i
e=e+k
continue
}
break
break
}
f=l0
g=l3
for{if g==0{break
}
if l2!=0{base.MemoryFill(m,f,int32(uint32(int32(uint32(e+int32(uint32(l2+l3)>>1))>>(uint(l6)%32))*l7)>>16),l2)
}else{}
f=f+l1
g=g-1
continue
break
}
return
}
func Fn26519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var g,d,b,e,f,a,h,i int32
g=int32(*(*uint8)(unsafe.Add(c,uint32(l3+l5-1))))
d=l0
b=0
for{if base.B2i32(l3==b)==0{e=0
f=int32(*(*uint8)(unsafe.Add(c,uint32(b+(l3+24792236)))))
a=e
for{if base.B2i32(l2==a)==0{h=int32(*(*uint8)(unsafe.Add(c,uint32(l4+a))))
i=int32(uint32(h*f+(g*((e-f)&255)+128))>>8)
*(*uint8)(unsafe.Add(c,uint32(d+a)))=uint8(i)
a=a+1
continue
}
break
break
}
d=d+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){h:=m.M
var b,c,d,i,e,j,f,g,a int32
b=l4
c=l3
d=0
for{if c!=0{i=int32(*(*uint16)(unsafe.Add(h,uint32(b))))
b=b+2
c=c-1
d=d+i
continue
}
break
break
}
e=1
j=base.I32_div_u_s(d+int32(uint32(l3)>>(uint(e)%32)),l3)
f=l0
g=0
for{if base.B2i32(g==l3)==0{a=0
for{if base.B2i32(l2<<(uint(e)%32)==a)==0{*(*uint16)(unsafe.Add(h,uint32(f+a)))=uint16(j)
a=a+2
continue
}
break
break
}
f=f+l1<<(uint(e)%32)
g=g+1
continue
}
break
break
}
return
}
func Fn26725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){h:=m.M
var b,c,d,i,e,j,f,g,a int32
b=l4
c=l2
d=0
for{if c!=0{i=int32(*(*uint16)(unsafe.Add(h,uint32(b))))
b=b+2
c=c-1
d=d+i
continue
}
break
break
}
e=1
j=base.I32_div_u_s(d+int32(uint32(l2)>>(uint(e)%32)),l2)
f=l0
g=0
for{if base.B2i32(g==l3)==0{a=0
for{if base.B2i32(l2<<(uint(e)%32)==a)==0{*(*uint16)(unsafe.Add(h,uint32(f+a)))=uint16(j)
a=a+2
continue
}
break
break
}
f=f+l1<<(uint(e)%32)
g=g+1
continue
}
break
break
}
return
}
func Fn26818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var b,a,c,d,e,f,g,h,i,j,k,l,n,o int32
b=l2-l3
a=31
c=b>>(uint(a)%32)
d=l3-l4
e=d>>(uint(a)%32)
f=l6-l5
g=f>>(uint(a)%32)
h=l7-l6
i=h>>(uint(a)%32)
j=l3-l6
k=j>>(uint(a)%32)
l=1
n=l4-l5
o=n>>(uint(a)%32)
return 0-base.B2i32(uint32(b^c-c)<=uint32(l0))&base.B2i32(uint32(d^e-e)<=uint32(l0))&base.B2i32(uint32(f^g-g)<=uint32(l0))&base.B2i32(uint32(h^i-i)<=uint32(l0))&base.B2i32(uint32(int32(uint32(j^k-k)>>(uint(l)%32))+(n^o-o)<<(uint(l)%32))<=uint32(l1))
}
func Fn26834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,c,W,X,f,l,g,n,h,o,i,p,q,r,d,s int32
var t,u,v,w,x,y,z,A,Y,B,C,b,D,E,F,Z int32
var G,H,I,J,K,L,N,O,P,Q,R,S,e,aa,T,ab int32
var ac,U,ad,ae,af,ag,V,j,ah,ai,aj,ak int32
k=l1<<1
c=0
for{if c!=8{W=int32(*_u8(a,uint32(l3)))
X=int32(*_u8(a,uint32(l2)))
f=c+(l0-l1<<2)
l=int32(*_u16(a,uint32(f)))
g=c+(l0-k)
n=int32(*_u16(a,uint32(g)))
h=l0+c
o=int32(*_u16(a,uint32(h)))
i=c+(l0+k)
p=int32(*_u16(a,uint32(i)))
q=l5-8
r=l-p
d=31
s=r>>(uint(d)%32)
t=1
u=n-o
v=u>>(uint(d)%32)
w=l-n
x=w>>(uint(d)%32)
y=base.I32_extend16_s(W<<(uint(q)%32))
z=p-o
A=z>>(uint(d)%32)
Y=int32(*_u8(a,uint32(l4)))
B=int32(*_u16(a,uint32(f)))
C=l5-8
b=int32(128)<<(uint(C)%32)
D=base.I32_extend16_s(B-b)
E=int32(*_u16(a,uint32(i)))
F=base.I32_extend16_s(E-b)
Z=Fn26837(m,D-F,l5)
a=m.M
G=base.I32_extend16_s(Y<<(uint(C)%32))
H=int32(*_u16(a,uint32(g)))
I=B-H
J=31
K=I>>(uint(J)%32)
L=int32(*_u16(a,uint32(h)))
N=E-L
O=N>>(uint(J)%32)
P=base.B2i32(I^K-K<=G)&base.B2i32(N^O-O<=G)
if P!=0{Q=0
}else{Q=Z
}
R=base.I32_extend16_s(L-b)
S=base.I32_extend16_s(H-b)
e=3
aa=Fn26837(m,Q+(R-S)*e,l5)
a=m.M
T=aa&(0-base.B2i32(int32(uint32(r^s-s)>>(uint(t)%32))+(u^v-v)<<(uint(t)%32)<=base.I32_extend16_s(X<<(uint(q)%32)))&(base.B2i32(w^x-x<=y)&base.B2i32(z^A-A<=y)))
ab=Fn26837(m,T+4,l5)
a=m.M
ac=Fn26837(m,T+e,l5)
a=m.M
U=ab>>(uint(e)%32)
ad=Fn26837(m,R-U,l5)
a=m.M
ae=int32(int64(ad)+int64(b))
*_u16(a,uint32(h))=uint16(ae)
af=Fn26837(m,ac>>(uint(e)%32)+S,l5)
a=m.M
ag=int32(int64(af)+int64(b))
*_u16(a,uint32(g))=uint16(ag)
V=1
if P!=0{j=(U+V)>>(uint(V)%32)
}else{j=0
}
ah=Fn26837(m,F-j,l5)
a=m.M
ai=int32(int64(ah)+int64(b))
*_u16(a,uint32(i))=uint16(ai)
aj=Fn26837(m,j+D,l5)
a=m.M
ak=int32(int64(aj)+int64(b))
*_u16(a,uint32(f))=uint16(ak)
c=c+2
continue
}
break
break
}
return
}
func Fn26890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){n:=m.M
var a,h,i,j,k,b,c,d,e,f,g,o,l int32
a=0
if a<l4{h=l4
}else{h=a
}
i=0
if i<l5{j=l5
}else{j=i
}
k=1
b=l0
c=l2
d=a
for{if d==h{break
}
e=c
f=j
g=b
for{if f!=0{o=int32(*(*uint16)(unsafe.Add(n,uint32(e))))
*(*uint16)(unsafe.Add(n,uint32(g)))=uint16(o)
l=2
e=e+l
f=f-1
g=g+l
continue
}
break
break
}
b=b+l1<<(uint(k)%32)
c=c+l3<<(uint(k)%32)
d=d+1
continue
break
}
return
}
func Fn26891(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,t,k,u,v,f,l,g,n,o,c,d,h,i,w,p int32
var j,x,y,z,A,B,q,r,s,e,C,D int32
b=0
t= *_i32(a,uint32(l1)+480)
k= *_i32(a,uint32(l1)+uint32(_consts[185]))
u=int32(*_u8(a,uint32(k)+28))
v=int32(*_u8(a,uint32(k)+77))
if v!=0{goto a
}
f=3
b:l=3
if l<=f{goto c
}
g=f
d:if g<b{goto e
}
n=g
f:o=24
c=l2+o
d=b
h=l0+40
g:if d==n{goto h
}
i=4
w= *_i32(a,uint32(h))
p=0
j=base.B2i32(p<d)<<2
x= *_i32(a,uint32(l0+16+j))
y= *_i32(a,uint32(j+(l0+o)))
z= *_i32(a,uint32(j+(l0+32)))
A= *_i32(a,uint32(c-i))
B= *_i32(a,uint32(c))
Fn26793(m,c+i,u,w,x,y,z,b,b,p,A,B)
a=m.M
c=c+1336
d=d+1
h=h+i
goto g
a:f=1
goto b
h:q=base.I32_div_s(t+15,int32(16))
r=0
if r<q{goto i
}
s=r
j:e=0
k:if e==s{goto l
}
C= *_i32(a,uint32(l1)+uint32(_consts[186]))
Fn26888(m,l1,l2,l1+14156,l1+14144,C,e,17315,0)
a=m.M
D=m.ExcPending
if D!=0{goto m
}
e=e+1
goto k
c:g=l
goto d
e:n=b
goto f
i:s=q
goto j
l:return
m:return
}
func Fn27159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,b,g,r,h,i,s,t,u,j,k,c,l,n,d,o int32
var p,e,f int32
q=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
if q==0{return 0
}
b= *_i32(a,uint32(l0)+484)
g= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(l0)+480)
h= *_i32(a,uint32(l1))
i=Fn27179(m,l0,l1,l3,l4)
a=m.M
s=m.ExcPending
if s!=0{return 0
}
t= *_i32(a,uint32(l0)+216)
u= *_i32(a,uint32(t)+80)
j=b-g
k=int32(*_u8(a,uint32(l2)+uint32(_consts[188])))
if j<k{c=j
}else{c=k
}
l=r-h
n=int32(*_u8(a,uint32(l2)+uint32(_consts[189])))
if l<n{d=l
}else{d=n
}
o=0
if o<d{p=d
}else{p=o
}
e=u+(g+b*h)
f=p
for{if f!=0{if c!=0{base.MemoryFill(m,e,i&255,c)
}else{}
e=e+b
f=f-1
continue
}
break
break
}
return i
}
func Fn27181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,z,o,A,B,p,C,e,D,f,q,r,b,g,c,s int32
var t,E,F,h,i,G,u,v,j,k,H,w,x,d,I,y int32
var l int32
n= *_i32(a,uint32(l0)+uint32(_consts[185]))
z= *_i32(a,uint32(n)+32)
o=(z-1)&(l4|l5)
A=int32(*_u8(a,uint32(l3)))
B=int32(*_u8(a,uint32(n)+28))
if A==B{goto c
}
if o!=0{goto b
}
d:e=Fn27039(m,l1+8,l2,4)
a=m.M
D=int32(*_u8(a,uint32(l1)+32))
if D!=0{goto e
}
f:if 3<=e{goto g
}
d=e
h:if d==0{goto b
}
I=Fn27037(m,l1+8)
a=m.M
if I!=0{goto i
}
y=d
j:return y
a:return l
b:l=0
goto a
c:p=0
C=int32(*_u8(a,uint32(l3)+132))
if C!=0{l=p
goto a
}
if o!=0{l=p
goto a
}
goto d
e:f=l2+8
q=int32(*_u16(a,uint32(f)))
r=int32(uint32(q)>>4)+5
b=l2
g=0
k:c=int32(*_u16(a,uint32(b)))
if g<base.I32_extend8_s(e){goto l
}
s=c-int32(uint32(c)>>(uint(r)%32))
m: *_u16(a,uint32(b))=uint16(s)
t=g+1
if 3!=t{b=b+2
g=t
goto k
}
E=int32(*_u16(a,uint32(f)))
F=E+base.B2i32(uint32(q)<32)
*_u16(a,uint32(f))=uint16(F)
goto f
l:s=c+(32768-c)>>(uint(r)%32)
goto m
g:h=3
i=0
n:if 0<h{goto o
}
v=i+1
j=v
k=0
p:if 0<j{goto q
}
x=1
d=int32(int64(k)+int64(x<<(uint(v)%32)))+x
goto h
o:G=Fn27066(m,l1)
a=m.M
u=h-1
h=u
i=int32(int64(G<<(uint(u)%32))|int64(i))
goto n
q:H=Fn27066(m,l1)
a=m.M
w=j-1
j=w
k=int32(int64(H<<(uint(w)%32))|int64(k))
goto p
i:y=0-d
goto j
}
func Fn27375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,e,f,g,i,j,d,k,l,b int32
c=8
h= *_i32(a,uint32(l1))
e= *_i32(a,uint32(h))
if e<0{b=c
}else{f= *_i32(a,uint32(h)+4)
if f<0{b=c
}else{g= *_i32(a,uint32(l0)+2824)
i= *_i32(a,uint32(g)+uint32(_consts[190]))
if i<=e{b=c
}else{j= *_i32(a,uint32(g)+uint32(_consts[191]))
if j<=f{b=c
}else{d= *_i32(a,uint32(g)+228)
k= *_i32(a,uint32(d)+uint32(_consts[192]))
if k<=e{b=c
}else{l= *_i32(a,uint32(d)+uint32(_consts[193]))
if l<=f{b=c
}else{*_i32(a,uint32(d)+uint32(_consts[194]))=f
*_i32(a,uint32(d)+uint32(_consts[195]))=e
*_i32(a,uint32(d)+uint32(_consts[196]))=f
*_i32(a,uint32(d)+uint32(_consts[197]))=e
b=0
}
}
}
}
}
}
return b
}
func Fn27393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,f,c,b,af,ag,ah,ai,aj,w,ak,al,g,am,an,ao int32
var ap,aq,x,ar,as,at,o,y,z,A,B,C,p,D,E,au int32
var av,aw,h,q,F,r,G,s,t,k,ax,ay,i,u,H,az int32
var aA,l,aB,aC,I,J,aD,d int32
var j,aE,aF,K,L,aG,aH,N,aI,aJ,e,O,P,Q,R,aK int64
var S,T,aL,U,V,W,aM,X,Y,Z int64
var aa,ab,ac,v,ad,ae float64
n=0
f=8
c= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(c)+228)
af= *_i32(a,uint32(b)+uint32(_consts[198]))
if af!=0{g=n
goto b
}
ag= *_i32(a,uint32(b))
ah= *_i32(a,uint32(ag)+uint32(_consts[199]))
if ah!=0{goto d
}
e:aj= *_i32(a,uint32(b)+uint32(_consts[201]))
if aj!=0{g=n
goto b
}
w=1
ak=int32(*_u8(a,uint32(b)+uint32(_consts[200])))
if ak==w{g=w
goto b
}
al= *_i32(a,uint32(b)+uint32(_consts[192]))
g=base.B2i32(1<al)
b:if g==0{d=f
goto a
}
am= *_i32(a,uint32(b)+uint32(_consts[202]))
if am!=1{d=f
goto a
}
an= *_i32(a,uint32(b))
ao= *_i32(a,uint32(an)+uint32(_consts[203]))
if ao!=0{d=f
goto a
}
ap= *_i32(a,uint32(c)+208)
if ap!=1{d=f
goto a
}
aq= *_i32(a,uint32(c)+232)
if aq!=0{d=f
goto a
}
x= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+308)=x
*_i64(a,uint32(b)+uint32(_consts[204]))=base.I64_extend_i32_s(x*1000)
j= *_i64(a,uint32(b)+uint32(_consts[204]))
aE= *_i64(a,uint32(b)+uint32(_consts[205]))
aF=base.I64_div_s(j*aE,int64(1000))
*_i64(a,uint32(c)+uint32(_consts[206]))=aF
K= *_i64(a,uint32(b)+uint32(_consts[207]))
L= *_i64(a,uint32(b)+uint32(_consts[208]))
if L==0{goto f
}
aH=base.I64_div_s(j*L,int64(1000))
N=aH
g: *_i64(a,uint32(c)+uint32(_consts[209]))=N
if K==0{goto h
}
aJ=base.I64_div_s(j*K,int64(1000))
e=aJ
i: *_i64(a,uint32(c)+uint32(_consts[210]))=e
O= *_i64(a,uint32(c)+uint32(_consts[211]))
if O<e{goto j
}
P=e
k: *_i64(a,uint32(c)+uint32(_consts[211]))=P
Q= *_i64(a,uint32(c)+uint32(_consts[212]))
if Q<e{goto l
}
R=e
m: *_i64(a,uint32(c)+uint32(_consts[212]))=R
aa= *_f64(a,uint32(b)+uint32(_consts[213]))
if base.F64_lt(aa,float64(0.1))!=0{goto n
}
ab=aa
o: *_f64(a,uint32(b)+uint32(_consts[213]))=ab
ar= *_i32(a,uint32(b)+uint32(_consts[214]))
as= *_i32(a,uint32(b)+uint32(_consts[215]))
at=Fn26207(m,ar,as)
a=m.M
o= *_i32(a,uint32(b)+uint32(_consts[216]))
*_i32(a,uint32(b)+uint32(_consts[217]))=o
ac=float64(2.147483647e+09)
aK= *_i64(a,uint32(b)+uint32(_consts[204]))
v= *_f64(a,uint32(b)+uint32(_consts[213]))
ad=Fn37889(m,base.F64_div(base.F64_convert_i64_s(aK),v))
a=m.M
if base.F64_ge(ad,ac)!=0{goto p
}
ae=ad
q:y=base.I32_trunc_sat_f64_s(ae)
*_i32(a,uint32(b)+uint32(_consts[218]))=y
S=2147483647
T=base.I64_extend_i32_s(y)
aL=int64(*_i32(a,uint32(b)+uint32(_consts[219])))
U=base.I64_div_s(T*aL,int64(100))
if S<=U{goto r
}
V=U
s:z=base.I32_wrap_i64(V)
if z<=200{goto t
}
A=z
u: *_i32(a,uint32(b)+uint32(_consts[220]))=A
B=at*250
W=2147483647
aM=int64(*_i32(a,uint32(b)+uint32(_consts[221])))
X=base.I64_div_s(T*aM,int64(100))
if W<=X{goto v
}
Y=X
w:C=base.I32_wrap_i64(Y)
if C<B{goto x
}
p=C
y:if p<=2025000{goto z
}
D=p
A: *_i32(a,uint32(b)+uint32(_consts[222]))=D
E= *_i32(a,uint32(b)+uint32(_consts[223]))
if E==0{goto B
}
h=E
C:if o==0{goto D
}
k=o
E:ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(ax)+uint32(_consts[199]))
if ay!=0{goto F
}
i=250
G: *_i32(a,uint32(b)+uint32(_consts[224]))=i
if i<k{goto H
}
u=k
I:if h<u{goto J
}
H=u
K: *_i32(a,uint32(b)+uint32(_consts[225]))=H
az= *_i32(a,uint32(b)+uint32(_consts[226]))
aA= *_i32(a,uint32(b)+uint32(_consts[192]))
if uint32(az)<=uint32(aA){goto c
}
l= *_i32(a,uint32(b))
aB= *_i32(a,uint32(l)+uint32(_consts[203]))
if aB!=0{goto L
}
aC= *_i32(a,uint32(b)+uint32(_consts[227]))
I=aC>>1
J= *_i32(a,uint32(b)+uint32(_consts[218]))
aD=base.I32_div_s(J,int32(3))
if base.B2i32(aD<=I)&base.B2i32(I<=J)!=0{goto c
}
*_i64(a,uint32(b)+uint32(_consts[228]))=0
Z= *_i64(a,uint32(l)+uint32(_consts[209]))
*_i64(a,uint32(l)+uint32(_consts[211]))=Z
*_i64(a,uint32(l)+uint32(_consts[212]))=Z
c:d=0
a:return d
d:ai=int32(*_u8(a,uint32(b)+uint32(_consts[200])))
if ai!=1{g=n
goto b
}
goto e
f:aG=base.I64_div_s(j,int64(8))
N=aG
goto g
h:aI=base.I64_div_s(j,int64(8))
e=aI
goto i
j:P=O
goto k
l:R=Q
goto m
n:ab=float64(30)
goto o
p:ae=ac
goto q
r:V=S
goto s
t:A=200
goto u
v:Y=W
goto w
x:p=B
goto y
z:D=2025000
goto A
B:au= *_i32(a,uint32(b)+uint32(_consts[229]))
av= *_i32(a,uint32(b)+uint32(_consts[230]))
aw=Fn29488(m,au,av,v)
a=m.M
h=aw
goto C
D:q=32
F=base.I32_trunc_sat_f64_s(base.F64_mul(v,float64(0.75)))
if q<=F{goto M
}
r=F
N:G=r&1+r
if h<G{goto O
}
s=h
P:if s<=32{goto Q
}
t=s
R: *_i32(a,uint32(b)+uint32(_consts[217]))=t
k=t
goto E
M:r=q
goto N
O:s=G
goto P
Q:t=q
goto R
F:i=k+1
goto G
H: *_i32(a,uint32(b)+uint32(_consts[217]))=i
u=i
goto I
J:H=h
goto K
L:Fn29684(m,b)
a=m.M
goto c
}
func Fn27433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var c,i,j,k,d,a,l,e,f,g,h,p,n,q,o int32
c=0
if c<l3{i=l3
}else{i=c
}
j=0
if j<l4{k=l4
}else{k=j
}
d=l1
a=c
for{if a!=i{l=0
e=l0+a<<1
*(*uint16)(unsafe.Add(b,uint32(e)))=uint16(l)
f=k
g=d
h=l
for{if f!=0{p=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
n=h+p
*(*uint16)(unsafe.Add(b,uint32(e)))=uint16(n)
f=f-1
g=l2+g
h=n
continue
}
break
break
}
q=base.I32_extend16_s(h)>>(uint(l5)%32)
*(*uint16)(unsafe.Add(b,uint32(e)))=uint16(q)
o=1
d=d+o
a=a+o
continue
}
break
break
}
return
}
func Fn27596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){h:=m.M
var b,i,j,k,c,d,e,f,a,g,l,n,o int32
b=0
if b<l0{i=l0
}else{i=b
}
j=0
if j<l1{k=l1
}else{k=j
}
c=l2
d=l4
e=l6
f=b
for{if base.B2i32(f==i)==0{a=0
g=c
for{if base.B2i32(a==k)==0{l=int32(*(*uint8)(unsafe.Add(h,uint32(a+d))))
n=int32(*(*uint8)(unsafe.Add(h,uint32(a+e))))
o=l-n
*(*uint16)(unsafe.Add(h,uint32(g)))=uint16(o)
a=a+1
g=g+2
continue
}
break
break
}
c=c+l3<<1
d=d+l5
e=e+l7
f=f+1
continue
}
break
break
}
return
}
func Fn27599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var b,d,i,j,c,k,e,l,f,g,n,h int32
b=2
d=l5<<(uint(b)%32)
i= *_i32(a,uint32(d)+uint32(_consts[231]))
j= *_i32(a,uint32(d)+uint32(_consts[232]))
c=l0+l1*72
k= *_i32(a,uint32(c))
e=int32(*_u8(a,uint32(l2)+uint32(_consts[233])))
l= *_i32(a,uint32(c)+24)
f= *_i32(a,uint32(c)+40)
g=l0+l1*1336
n= *_i32(a,uint32(g+252))
h= *_i32(a,uint32(g+268))
Fn27598(m,l0,i,j,k+(l4*e+l3)<<3,e,l+(f*l4+l3)<<(uint(b)%32),f,n+(h*l4+l3)<<(uint(b)%32),h,l1,l2,l3,l4,l6,l7)
a=m.M
return
}
func Fn27634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){c:=m.M
var a,l,n,o,d,e,f,g,h,b,i,j,p,q,k int32
a=0
if a<l5{l=l5
}else{l=a
}
n=0
if n<l4{o=l4
}else{o=n
}
d=l0
e=l2
f=a
g=a
h=a
for{if base.B2i32(f==l)==0{b=0
i=g
j=h
for{if base.B2i32(b==o)==0{p=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
q=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=p-q
b=b+1
i=k+i
j=k*k+j
continue
}
break
break
}
d=d+l1
e=e+l3
f=f+1
g=i
h=j
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(l7)))=g
*(*int32)(unsafe.Add(c,uint32(l6)))=h
return
}
func Fn27639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,v,w,x,j,k,f,g,F,G,H,y,I,J,l int32
var z,A,B,n,o,d,h,K,L,N,O,P,e,p,q,r int32
var s,c,Q,R,t,S,u,T,C,i,U int32
var D int64
E=m.G0
b=E-65792
m.G0=b
v=l2<<1
w=256
x=l0
j=b+32768
k=0
for{if base.B2i32(k==129)==0{f=x
g=0
for{if base.B2i32(g==w)==0{F=int32(*_u8(a,uint32(v)+uint32(_consts[234])))
G=int32(*_u8(a,uint32(f)))
H=int32(*_u8(a,uint32(v)+uint32(_consts[235])))
y=f+1
I=int32(*_u8(a,uint32(y)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(j+g))=uint16(J)
f=y
g=g+2
continue
}
break
break
}
x=f+(l1-128)
j=j+w
k=k+1
continue
}
break
break
}
l=128
z=l3<<1
A=0
B=b+32768
n=b+16384
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(d+256)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(n+h))=uint8(P)
d=d+2
h=h+1
continue
}
break
break
}
B=d+A
n=n+l
o=o+1
continue
}
break
break
}
e=128
p=b
q=l7
r=b+16384
s=0
for{if base.B2i32(s==e)==0{c=0
for{if base.B2i32(c==e)==0{Q=int32(*_u8(a,uint32(q+c)))
R=int32(*_u8(a,uint32(c+r)))
t=1
S=int32(uint32(Q+R+t)>>(uint(t)%32))
*_u8(a,uint32(p+c))=uint8(S)
c=c+t
continue
}
break
break
}
p=p+e
q=q+e
r=r+e
s=s+1
continue
}
break
break
}
u=128
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+65792
return U-base.I32_wrap_i64(int64(uint64(D*D)>>14))
}
func Fn27643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,b,t,u,v,j,k,e,f,F,G,H,w,I,J,x int32
var y,z,A,l,n,d,g,K,L,N,O,P,h,o,p,q int32
var r,c,Q,R,s,S,B,T,C,i,U int32
var D int64
E=m.G0
b=E-33024
m.G0=b
t=l2<<1
u=256
v=l0
j=b+16384
k=0
for{if base.B2i32(k==65)==0{e=v
f=0
for{if base.B2i32(f==u)==0{F=int32(*_u8(a,uint32(t)+uint32(_consts[234])))
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[235])))
w=e+1
I=int32(*_u8(a,uint32(w)))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(j+f))=uint16(J)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-128)
j=j+u
k=k+1
continue
}
break
break
}
x=128
y=l3<<1
z=0
A=b+16384
l=b- -8192
n=z
for{if base.B2i32(64==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(d+256)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u8(a,uint32(l+g))=uint8(P)
d=d+2
g=g+1
continue
}
break
break
}
A=d+z
l=l+x
n=n+1
continue
}
break
break
}
h=128
o=b
p=l7
q=b- -8192
r=0
for{if base.B2i32(r==64)==0{c=0
for{if base.B2i32(c==h)==0{Q=int32(*_u8(a,uint32(p+c)))
R=int32(*_u8(a,uint32(c+q)))
s=1
S=int32(uint32(Q+R+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(S)
c=c+s
continue
}
break
break
}
o=o+h
p=p+h
q=q+h
r=r+1
continue
}
break
break
}
B=128
T=m.G0
C=16
i=T-C
m.G0=i
Fn27634(m,b,B,l4,l5,B,64,l6,i+12)
a=m.M
D=int64(*_i32(a,uint32(i)+12))
U= *_i32(a,uint32(l6))
m.G0=i+C
m.G0=b+33024
return U-base.I32_wrap_i64(int64(uint64(D*D)>>13))
}
func Fn27646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var F,b,t,u,v,j,k,e,f,G,H,I,w,J,K,x int32
var y,z,A,B,l,n,d,g,L,N,O,P,Q,h,o,p int32
var q,r,c,R,S,s,T,C,U,D,i,V int32
var E int64
F=m.G0
b=F-32896
m.G0=b
t=l2<<1
u=128
v=l0
j=b+16384
k=0
for{if base.B2i32(k==129)==0{e=v
f=0
for{if base.B2i32(f==u)==0{G=int32(*_u8(a,uint32(t)+uint32(_consts[234])))
H=int32(*_u8(a,uint32(e)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[235])))
w=e+1
J=int32(*_u8(a,uint32(w)))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(j+f))=uint16(K)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-64)
j=j+u
k=k+1
continue
}
break
break
}
x=64
y=128
z=l3<<1
A=0
B=b+16384
l=b- -8192
n=A
for{if base.B2i32(y==n)==0{d=B
g=0
for{if base.B2i32(g==x)==0{L=int32(*_u16(a,uint32(d)))
N=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
O=int32(*_u16(a,uint32(d+y)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u8(a,uint32(l+g))=uint8(Q)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
l=l+x
n=n+1
continue
}
break
break
}
h=64
o=b
p=l7
q=b- -8192
r=0
for{if base.B2i32(r==128)==0{c=0
for{if base.B2i32(c==h)==0{R=int32(*_u8(a,uint32(p+c)))
S=int32(*_u8(a,uint32(c+q)))
s=1
T=int32(uint32(R+S+s)>>(uint(s)%32))
*_u8(a,uint32(o+c))=uint8(T)
c=c+s
continue
}
break
break
}
o=o+h
p=p+h
q=q+h
r=r+1
continue
}
break
break
}
C=64
U=m.G0
D=16
i=U-D
m.G0=i
Fn27634(m,b,C,l4,l5,C,128,l6,i+12)
a=m.M
E=int64(*_i32(a,uint32(i)+12))
V= *_i32(a,uint32(l6))
m.G0=i+D
m.G0=b+32896
return V-base.I32_wrap_i64(int64(uint64(E*E)>>13))
}
func Fn27758(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,y,z,f,j,k,c,l,J,K,L,N,O,A int32
var B,C,g,n,o,d,p,P,Q,R,S,T,D,E,q,r int32
var s,t,u,v,e,w,U,V,x,W,F,X,G,h,Y int32
var H int64
I=m.G0
b=I-12416
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=128
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 33!=k{c=0
l=64
for{if l!=0{J=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
N=int32(*_u16(a,uint32(c+(f+2))))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+c))=uint16(O)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
n=b+4096
o=B
for{if base.B2i32(32==o)==0{d=0
p=64
for{if p!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(d+(g+C))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(n+d))=uint16(T)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=128
s=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=64
for{if w!=0{U=int32(*_u16(a,uint32(e+t)))
V=int32(*_u16(a,uint32(s+e)))
x=1
W=int32(uint32(U+V+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(W)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=64
X=m.G0
G=16
h=X-G
m.G0=h
Fn27713(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+G
m.G0=b+12416
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>11))
}
func Fn27759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-12416
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=128
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 33!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
n=b+4096
o=B
for{if base.B2i32(32==o)==0{d=0
p=64
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(d+(g+C))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=128
s=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=64
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=64
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27715(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>11)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+12416
return H
}
func Fn27760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,y,z,f,j,k,c,l,L,N,O,P,Q,A int32
var B,C,g,n,o,d,p,R,S,T,U,V,D,E,q,r int32
var s,t,u,v,e,w,W,X,x,Y,F,Z,G,h,H int32
var I,aa,J int64
K=m.G0
b=K-12416
m.G0=b
i=1
y=l2<<(uint(i)%32)
z=128
f=l0<<(uint(i)%32)
j=b- -8192
k=0
for{if 33!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-z)+c
j=j+z
k=k+1
continue
}
break
break
}
A=l3<<1
B=0
C=128
g=b- -8192
n=b+4096
o=B
for{if base.B2i32(32==o)==0{d=0
p=64
for{if p!=0{R=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(d+(g+C))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+B+d
n=n+C
o=o+1
continue
}
break
break
}
D=1
E=int32(uint32(b)>>(uint(D)%32))
q=1
r=128
s=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=E<<(uint(q)%32)
v=0
for{if base.B2i32(v==32)==0{e=0
w=64
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
F=64
Z=m.G0
G=16
h=Z-G
m.G0=h
Fn27717(m,E,F,l4,l5,F,32,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+G
J=aa-int64(uint64(I*I)>>11)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+12416
return H
}
func Fn27911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var I,b,i,z,A,f,j,k,c,l,J,K,L,N,O,B int32
var C,D,g,n,o,d,p,P,Q,R,S,T,E,F,q,r int32
var s,t,u,v,e,w,U,V,x,W,G,X,y,h,Y int32
var H int64
I=m.G0
b=I-6272
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 17!=k{c=0
l=64
for{if l!=0{J=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
K=int32(*_u16(a,uint32(f+c)))
L=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
N=int32(*_u16(a,uint32(c+(f+2))))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+c))=uint16(O)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
n=b+2048
o=C
for{if base.B2i32(16==o)==0{d=0
p=64
for{if p!=0{P=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(g+d)))
R=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(d+(g+D))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(n+d))=uint16(T)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=128
s=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=64
for{if w!=0{U=int32(*_u16(a,uint32(e+t)))
V=int32(*_u16(a,uint32(s+e)))
x=1
W=int32(uint32(U+V+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(W)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
G=64
X=m.G0
y=16
h=X-y
m.G0=h
Fn27713(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
H=int64(*_i32(a,uint32(h)+12))
Y= *_i32(a,uint32(l6))
m.G0=h+y
m.G0=b+6272
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>10))
}
func Fn27912(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-6272
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 17!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
n=b+2048
o=C
for{if base.B2i32(16==o)==0{d=0
p=64
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=128
s=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=64
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
G=64
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27715(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>10)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+6272
return H
}
func Fn27913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var K,b,i,z,A,f,j,k,c,l,L,N,O,P,Q,B int32
var C,D,g,n,o,d,p,R,S,T,U,V,E,F,q,r int32
var s,t,u,v,e,w,W,X,x,Y,G,Z,y,h,H int32
var I,aa,J int64
K=m.G0
b=K-6272
m.G0=b
i=1
z=l2<<(uint(i)%32)
A=128
f=l0<<(uint(i)%32)
j=b+4096
k=0
for{if 17!=k{c=0
l=64
for{if l!=0{L=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
N=int32(*_u16(a,uint32(f+c)))
O=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
P=int32(*_u16(a,uint32(c+(f+2))))
Q=int32(uint32(L*N+O*P- -64)>>7)
*_u16(a,uint32(j+c))=uint16(Q)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-A)+c
j=j+A
k=k+1
continue
}
break
break
}
B=l3<<1
C=0
D=128
g=b+4096
n=b+2048
o=C
for{if base.B2i32(16==o)==0{d=0
p=64
for{if p!=0{R=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+d)))
T=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(d+(g+D))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(n+d))=uint16(V)
d=d+2
p=p-1
continue
}
break
break
}
g=g+C+d
n=n+D
o=o+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
q=1
r=128
s=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(q)%32)
t=l7<<(uint(q)%32)
u=F<<(uint(q)%32)
v=0
for{if base.B2i32(v==16)==0{e=0
w=64
for{if w!=0{W=int32(*_u16(a,uint32(e+t)))
X=int32(*_u16(a,uint32(s+e)))
x=1
Y=int32(uint32(W+X+x)>>(uint(x)%32))
*_u16(a,uint32(e+u))=uint16(Y)
e=e+2
w=w-x
continue
}
break
break
}
s=s+r
t=t+r
u=u+r
v=v+1
continue
}
break
break
}
G=64
Z=m.G0
y=16
h=Z-y
m.G0=h
Fn27717(m,F,G,l4,l5,G,y,l6,h+12)
a=m.M
I=int64(*_i32(a,uint32(h)+12))
aa=int64(*_u32(a,uint32(l6)))
m.G0=h+y
J=aa-int64(uint64(I*I)>>10)
if 0<=J{H=base.I32_wrap_i64(J)
}else{H=0
}
m.G0=b+6272
return H
}
func Fn27938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,b,t,u,v,j,k,e,f,J,K,L,w,N,O,x int32
var y,z,A,l,n,d,g,P,Q,R,S,T,h,B,C,D int32
var o,p,q,r,s,c,E,U,V,W,F,X,G,i,Y int32
var H int64
I=m.G0
b=I-8320
m.G0=b
t=l2<<1
u=128
v=l0
j=b+4096
k=0
for{if base.B2i32(k==33)==0{e=v
f=0
for{if base.B2i32(f==u)==0{J=int32(*_u8(a,uint32(t)+uint32(_consts[234])))
K=int32(*_u8(a,uint32(e)))
L=int32(*_u8(a,uint32(t)+uint32(_consts[235])))
w=e+1
N=int32(*_u8(a,uint32(w)))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+f))=uint16(O)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-64)
j=j+u
k=k+1
continue
}
break
break
}
x=64
y=l3<<1
z=0
A=b+4096
l=b+2048
n=z
for{if base.B2i32(32==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{P=int32(*_u16(a,uint32(d)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(d+128)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u8(a,uint32(l+g))=uint8(T)
d=d+2
g=g+1
continue
}
break
break
}
A=d+z
l=l+x
n=n+1
continue
}
break
break
}
h=64
B=b+2048
if l9!=0{C=B
}else{C=l6
}
if l9!=0{D=l6
}else{D=B
}
o=b
p=D
q=l7
r=C
s=0
for{if base.B2i32(32==s)==0{c=0
for{if base.B2i32(h==c)==0{E=int32(*_u8(a,uint32(q+c)))
U=int32(*_u8(a,uint32(p+c)))
V=int32(*_u8(a,uint32(c+r)))
W=int32(uint32(E*U+V*(64-E)+32)>>6)
*_u8(a,uint32(o+c))=uint8(W)
c=c+1
continue
}
break
break
}
o=o+h
p=p+h
q=q+l8
r=r+h
s=s+1
continue
}
break
break
}
F=64
X=m.G0
G=16
i=X-G
m.G0=i
Fn27634(m,b,F,l4,l5,F,32,l10,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Y= *_i32(a,uint32(l10))
m.G0=i+G
m.G0=b+8320
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>11))
}
func Fn27939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,b,v,w,x,j,k,f,g,J,K,L,y,N,O,l int32
var z,A,B,n,o,d,h,P,Q,R,S,T,e,C,D,E int32
var p,q,r,s,t,c,F,U,V,W,u,X,G,i,Y int32
var H int64
I=m.G0
b=I-16512
m.G0=b
v=l2<<1
w=128
x=l0
j=b- -8192
k=0
for{if base.B2i32(k==65)==0{f=x
g=0
for{if base.B2i32(g==w)==0{J=int32(*_u8(a,uint32(v)+uint32(_consts[234])))
K=int32(*_u8(a,uint32(f)))
L=int32(*_u8(a,uint32(v)+uint32(_consts[235])))
y=f+1
N=int32(*_u8(a,uint32(y)))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+g))=uint16(O)
f=y
g=g+2
continue
}
break
break
}
x=f+(l1-64)
j=j+w
k=k+1
continue
}
break
break
}
l=64
z=l3<<1
A=0
B=b- -8192
n=b+4096
o=A
for{if base.B2i32(l==o)==0{d=B
h=0
for{if base.B2i32(h==l)==0{P=int32(*_u16(a,uint32(d)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(d+128)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u8(a,uint32(n+h))=uint8(T)
d=d+2
h=h+1
continue
}
break
break
}
B=d+A
n=n+l
o=o+1
continue
}
break
break
}
e=64
C=b+4096
if l9!=0{D=C
}else{D=l6
}
if l9!=0{E=l6
}else{E=C
}
p=b
q=E
r=l7
s=D
t=0
for{if base.B2i32(e==t)==0{c=0
for{if base.B2i32(e==c)==0{F=int32(*_u8(a,uint32(r+c)))
U=int32(*_u8(a,uint32(q+c)))
V=int32(*_u8(a,uint32(c+s)))
W=int32(uint32(F*U+V*(64-F)+32)>>6)
*_u8(a,uint32(p+c))=uint8(W)
c=c+1
continue
}
break
break
}
p=p+e
q=q+e
r=r+l8
s=s+e
t=t+1
continue
}
break
break
}
u=64
X=m.G0
G=16
i=X-G
m.G0=i
Fn27634(m,b,u,l4,l5,u,u,l10,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Y= *_i32(a,uint32(l10))
m.G0=i+G
m.G0=b+16512
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>12))
}
func Fn27940(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var J,b,t,u,v,j,k,e,f,K,L,N,w,O,P,x int32
var y,z,A,B,l,n,d,g,Q,R,S,T,U,h,C,D int32
var E,o,p,q,r,s,c,F,V,W,X,G,Y,H,i,Z int32
var I int64
J=m.G0
b=J-32896
m.G0=b
t=l2<<1
u=128
v=l0
j=b+16384
k=0
for{if base.B2i32(k==129)==0{e=v
f=0
for{if base.B2i32(f==u)==0{K=int32(*_u8(a,uint32(t)+uint32(_consts[234])))
L=int32(*_u8(a,uint32(e)))
N=int32(*_u8(a,uint32(t)+uint32(_consts[235])))
w=e+1
O=int32(*_u8(a,uint32(w)))
P=int32(uint32(K*L+N*O- -64)>>7)
*_u16(a,uint32(j+f))=uint16(P)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-64)
j=j+u
k=k+1
continue
}
break
break
}
x=64
y=128
z=l3<<1
A=0
B=b+16384
l=b- -8192
n=A
for{if base.B2i32(y==n)==0{d=B
g=0
for{if base.B2i32(g==x)==0{Q=int32(*_u16(a,uint32(d)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(d+y)))
T=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
U=int32(uint32(Q*R+S*T- -64)>>7)
*_u8(a,uint32(l+g))=uint8(U)
d=d+2
g=g+1
continue
}
break
break
}
B=d+A
l=l+x
n=n+1
continue
}
break
break
}
h=64
C=b- -8192
if l9!=0{D=C
}else{D=l6
}
if l9!=0{E=l6
}else{E=C
}
o=b
p=E
q=l7
r=D
s=0
for{if base.B2i32(128==s)==0{c=0
for{if base.B2i32(h==c)==0{F=int32(*_u8(a,uint32(q+c)))
V=int32(*_u8(a,uint32(p+c)))
W=int32(*_u8(a,uint32(c+r)))
X=int32(uint32(F*V+W*(64-F)+32)>>6)
*_u8(a,uint32(o+c))=uint8(X)
c=c+1
continue
}
break
break
}
o=o+h
p=p+h
q=q+l8
r=r+h
s=s+1
continue
}
break
break
}
G=64
Y=m.G0
H=16
i=Y-H
m.G0=i
Fn27634(m,b,G,l4,l5,G,128,l10,i+12)
a=m.M
I=int64(*_i32(a,uint32(i)+12))
Z= *_i32(a,uint32(l10))
m.G0=i+H
m.G0=b+32896
return Z-base.I32_wrap_i64(int64(uint64(I*I)>>13))
}
func Fn27941(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,b,t,u,v,j,k,e,f,J,K,L,w,N,O,x int32
var y,z,A,l,n,d,g,P,Q,R,S,T,h,B,C,D int32
var o,p,q,r,s,c,E,U,V,W,F,X,G,i,Y int32
var H int64
I=m.G0
b=I-33024
m.G0=b
t=l2<<1
u=256
v=l0
j=b+16384
k=0
for{if base.B2i32(k==65)==0{e=v
f=0
for{if base.B2i32(f==u)==0{J=int32(*_u8(a,uint32(t)+uint32(_consts[234])))
K=int32(*_u8(a,uint32(e)))
L=int32(*_u8(a,uint32(t)+uint32(_consts[235])))
w=e+1
N=int32(*_u8(a,uint32(w)))
O=int32(uint32(J*K+L*N- -64)>>7)
*_u16(a,uint32(j+f))=uint16(O)
e=w
f=f+2
continue
}
break
break
}
v=e+(l1-128)
j=j+u
k=k+1
continue
}
break
break
}
x=128
y=l3<<1
z=0
A=b+16384
l=b- -8192
n=z
for{if base.B2i32(64==n)==0{d=A
g=0
for{if base.B2i32(g==x)==0{P=int32(*_u16(a,uint32(d)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(d+256)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u8(a,uint32(l+g))=uint8(T)
d=d+2
g=g+1
continue
}
break
break
}
A=d+z
l=l+x
n=n+1
continue
}
break
break
}
h=128
B=b- -8192
if l9!=0{C=B
}else{C=l6
}
if l9!=0{D=l6
}else{D=B
}
o=b
p=D
q=l7
r=C
s=0
for{if base.B2i32(64==s)==0{c=0
for{if base.B2i32(h==c)==0{E=int32(*_u8(a,uint32(q+c)))
U=int32(*_u8(a,uint32(p+c)))
V=int32(*_u8(a,uint32(c+r)))
W=int32(uint32(E*U+V*(64-E)+32)>>6)
*_u8(a,uint32(o+c))=uint8(W)
c=c+1
continue
}
break
break
}
o=o+h
p=p+h
q=q+l8
r=r+h
s=s+1
continue
}
break
break
}
F=128
X=m.G0
G=16
i=X-G
m.G0=i
Fn27634(m,b,F,l4,l5,F,64,l10,i+12)
a=m.M
H=int64(*_i32(a,uint32(i)+12))
Y= *_i32(a,uint32(l10))
m.G0=i+G
m.G0=b+33024
return Y-base.I32_wrap_i64(int64(uint64(H*H)>>13))
}
func Fn27959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,E,g,q,r,d,s,V,W,X,Y,Z,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,aa,ab,ac int32
var y,ad,N,k,ae int32
var O int64
P=m.G0
b=P-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=16
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 9!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
q=b+128
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=8
t=1
u=16
v=l7
h=int32(uint32(b+128)>>(uint(F)%32))<<(uint(t)%32)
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
y=8
ad=m.G0
N=16
k=ad-N
m.G0=k
Fn27713(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
O=int64(*_i32(a,uint32(k)+12))
ae= *_i32(a,uint32(l10))
m.G0=k+N
m.G0=b+400
return ae-base.I32_wrap_i64(int64(uint64(O*O)>>6))
}
func Fn27960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=16
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 9!=o{c=0
p=8
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
q=b+128
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=8
t=1
u=16
v=l7
h=int32(uint32(b+128)>>(uint(F)%32))<<(uint(t)%32)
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
y=8
af=m.G0
N=16
k=af-N
m.G0=k
Fn27715(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>6)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+400
return O
}
func Fn27961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=16
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 9!=o{c=0
p=8
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=8
C=l3<<1
D=0
E=16
g=b+256
q=b+128
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=8
t=1
u=16
v=l7
h=int32(uint32(b+128)>>(uint(F)%32))<<(uint(t)%32)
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
y=8
af=m.G0
N=16
k=af-N
m.G0=k
Fn27717(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>6)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+400
return O
}
func Fn27962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,A,B,f,n,o,c,p,O,P,Q,R,S,q int32
var C,D,g,r,s,d,t,T,U,V,W,X,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Y,Z,aa,K,ab int32
var z,k,ac int32
var L int64
N=m.G0
b=N-784
m.G0=b
l=1
A=l2<<(uint(l)%32)
B=16
f=l0<<(uint(l)%32)
n=b+512
o=0
for{if 17!=o{c=0
p=8
for{if p!=0{O=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
f=f+(l1<<(uint(l)%32)-B)+c
n=n+B
o=o+1
continue
}
break
break
}
q=16
C=l3<<1
D=0
g=b+512
r=b+256
s=D
for{if base.B2i32(q==s)==0{d=0
t=8
for{if t!=0{T=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
g=g+D+d
r=r+q
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=16
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==8)==0{J=int32(*_u8(a,uint32(j+w)))
Y=int32(*_u16(a,uint32(H+e)))
Z=int32(*_u16(a,uint32(e+G)))
aa=int32(uint32(J*Y+Z*(64-J)+32)>>6)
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
K=8
ab=m.G0
z=16
k=ab-z
m.G0=k
Fn27713(m,F,K,l4,l5,K,z,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+z
m.G0=b+784
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>7))
}
func Fn27963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,A,B,f,n,o,c,p,Q,R,S,T,U,q int32
var C,D,g,r,s,d,t,V,W,X,Y,Z,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var z,k,L int32
var N,ae,O int64
P=m.G0
b=P-784
m.G0=b
l=1
A=l2<<(uint(l)%32)
B=16
f=l0<<(uint(l)%32)
n=b+512
o=0
for{if 17!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
f=f+(l1<<(uint(l)%32)-B)+c
n=n+B
o=o+1
continue
}
break
break
}
q=16
C=l3<<1
D=0
g=b+512
r=b+256
s=D
for{if base.B2i32(q==s)==0{d=0
t=8
for{if t!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
g=g+D+d
r=r+q
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=16
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==8)==0{J=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=8
ad=m.G0
z=16
k=ad-z
m.G0=k
Fn27715(m,F,K,l4,l5,K,z,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+z
O=ae-int64(uint64(N*N)>>7)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+784
return L
}
func Fn27964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,A,B,f,n,o,c,p,Q,R,S,T,U,q int32
var C,D,g,r,s,d,t,V,W,X,Y,Z,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var z,k,L int32
var N,ae,O int64
P=m.G0
b=P-784
m.G0=b
l=1
A=l2<<(uint(l)%32)
B=16
f=l0<<(uint(l)%32)
n=b+512
o=0
for{if 17!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
f=f+(l1<<(uint(l)%32)-B)+c
n=n+B
o=o+1
continue
}
break
break
}
q=16
C=l3<<1
D=0
g=b+512
r=b+256
s=D
for{if base.B2i32(q==s)==0{d=0
t=8
for{if t!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
g=g+D+d
r=r+q
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=16
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==8)==0{J=int32(*_u8(a,uint32(j+w)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=8
ad=m.G0
z=16
k=ad-z
m.G0=k
Fn27717(m,F,K,l4,l5,K,z,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+z
O=ae-int64(uint64(N*N)>>7)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+784
return L
}
func Fn27965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var L,b,n,z,A,f,o,p,c,q,N,O,P,Q,R,B int32
var C,D,g,r,s,d,t,S,T,U,V,W,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,X,Y,Z,k,aa int32
var l,ab int32
var K int64
L=m.G0
b=L-800
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+512
p=0
for{if 9!=p{c=0
q=16
for{if q!=0{N=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
O=int32(*_u16(a,uint32(f+c)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
Q=int32(*_u16(a,uint32(c+(f+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(o+c))=uint16(R)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
r=b+256
s=C
for{if base.B2i32(8==s)==0{d=0
t=16
for{if t!=0{S=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(g+d)))
U=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
V=int32(*_u16(a,uint32(d+(g+D))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(r+d))=uint16(W)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
X=int32(*_u16(a,uint32(H+e)))
Y=int32(*_u16(a,uint32(e+G)))
Z=int32(uint32(J*X+Y*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(Z)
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
k=16
aa=m.G0
l=aa-k
m.G0=l
Fn27713(m,F,k,l4,l5,k,8,l10,l+12)
a=m.M
K=int64(*_i32(a,uint32(l)+12))
ab= *_i32(a,uint32(l10))
m.G0=l+k
m.G0=b+800
return ab-base.I32_wrap_i64(int64(uint64(K*K)>>7))
}
func Fn27966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-800
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+512
p=0
for{if 9!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
r=b+256
s=C
for{if base.B2i32(8==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27715(m,F,k,l4,l5,k,8,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>7)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+800
return K
}
func Fn27967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-800
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+512
p=0
for{if 9!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+512
r=b+256
s=C
for{if base.B2i32(8==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+256)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==8)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27717(m,F,k,l4,l5,k,8,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>7)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+800
return K
}
func Fn27968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,g,o,p,c,q,P,Q,R,S,T,B int32
var C,D,E,h,r,s,d,t,U,V,W,X,Y,F,G,H int32
var u,v,w,i,j,x,y,I,J,K,e,k,L,Z,aa,ab int32
var f,ac,l,ad int32
var N int64
O=m.G0
b=O-1568
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
g=l0<<(uint(n)%32)
o=b+1024
p=0
for{if 17!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(g+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(g+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
g=g+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
r=b+512
s=D
for{if base.B2i32(B==s)==0{d=0
t=B
for{if t!=0{U=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(h+d)))
W=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(h+E))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
h=h+D+d
r=r+E
s=s+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
u=1
v=32
w=l7
i=int32(uint32(b+512)>>(uint(F)%32))<<(uint(u)%32)
j=l6<<(uint(u)%32)
x=0
y=G<<(uint(u)%32)
for{if base.B2i32(x==H)==0{if l9!=0{I=i
}else{I=j
}
if l9!=0{J=j
}else{J=i
}
K=0
e=K
k=K
for{if base.B2i32(k==H)==0{L=int32(*_u8(a,uint32(k+w)))
Z=int32(*_u16(a,uint32(J+e)))
aa=int32(*_u16(a,uint32(e+I)))
ab=int32(uint32(L*Z+aa*(64-L)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
e=e+2
k=k+1
continue
}
break
break
}
w=w+l8
i=v+i
j=j+v
x=x+1
y=y+v
continue
}
break
break
}
f=16
ac=m.G0
l=ac-f
m.G0=l
Fn27713(m,G,f,l4,l5,f,f,l10,l+12)
a=m.M
N=int64(*_i32(a,uint32(l)+12))
ad= *_i32(a,uint32(l10))
m.G0=l+f
m.G0=b+1568
return ad-base.I32_wrap_i64(int64(uint64(N*N)>>8))
}
func Fn27969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var Q,b,n,z,A,g,o,p,c,q,R,S,T,U,V,B int32
var C,D,E,h,r,s,d,t,W,X,Y,Z,aa,F,G,H int32
var u,v,w,i,j,x,y,I,J,K,e,k,L,ab,ac,ad int32
var f,ae,l,N int32
var O,af,P int64
Q=m.G0
b=Q-1568
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
g=l0<<(uint(n)%32)
o=b+1024
p=0
for{if 17!=p{c=0
q=16
for{if q!=0{R=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+c)))
T=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(c+(g+2))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(o+c))=uint16(V)
c=c+2
q=q-1
continue
}
break
break
}
g=g+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
r=b+512
s=D
for{if base.B2i32(B==s)==0{d=0
t=B
for{if t!=0{W=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
X=int32(*_u16(a,uint32(h+d)))
Y=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
Z=int32(*_u16(a,uint32(d+(h+E))))
aa=int32(uint32(W*X+Y*Z- -64)>>7)
*_u16(a,uint32(r+d))=uint16(aa)
d=d+2
t=t-1
continue
}
break
break
}
h=h+D+d
r=r+E
s=s+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
u=1
v=32
w=l7
i=int32(uint32(b+512)>>(uint(F)%32))<<(uint(u)%32)
j=l6<<(uint(u)%32)
x=0
y=G<<(uint(u)%32)
for{if base.B2i32(x==H)==0{if l9!=0{I=i
}else{I=j
}
if l9!=0{J=j
}else{J=i
}
K=0
e=K
k=K
for{if base.B2i32(k==H)==0{L=int32(*_u8(a,uint32(k+w)))
ab=int32(*_u16(a,uint32(J+e)))
ac=int32(*_u16(a,uint32(e+I)))
ad=int32(uint32(L*ab+ac*(64-L)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ad)
e=e+2
k=k+1
continue
}
break
break
}
w=w+l8
i=v+i
j=j+v
x=x+1
y=y+v
continue
}
break
break
}
f=16
ae=m.G0
l=ae-f
m.G0=l
Fn27715(m,G,f,l4,l5,f,f,l10,l+12)
a=m.M
O=int64(*_i32(a,uint32(l)+12))
af=int64(*_u32(a,uint32(l10)))
m.G0=l+f
P=af-int64(uint64(O*O)>>8)
if 0<=P{N=base.I32_wrap_i64(P)
}else{N=0
}
m.G0=b+1568
return N
}
func Fn27970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var Q,b,n,z,A,g,o,p,c,q,R,S,T,U,V,B int32
var C,D,E,h,r,s,d,t,W,X,Y,Z,aa,F,G,H int32
var u,v,w,i,j,x,y,I,J,K,e,k,L,ab,ac,ad int32
var f,ae,l,N int32
var O,af,P int64
Q=m.G0
b=Q-1568
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
g=l0<<(uint(n)%32)
o=b+1024
p=0
for{if 17!=p{c=0
q=16
for{if q!=0{R=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
S=int32(*_u16(a,uint32(g+c)))
T=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
U=int32(*_u16(a,uint32(c+(g+2))))
V=int32(uint32(R*S+T*U- -64)>>7)
*_u16(a,uint32(o+c))=uint16(V)
c=c+2
q=q-1
continue
}
break
break
}
g=g+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=16
C=l3<<1
D=0
E=32
h=b+1024
r=b+512
s=D
for{if base.B2i32(B==s)==0{d=0
t=B
for{if t!=0{W=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
X=int32(*_u16(a,uint32(h+d)))
Y=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
Z=int32(*_u16(a,uint32(d+(h+E))))
aa=int32(uint32(W*X+Y*Z- -64)>>7)
*_u16(a,uint32(r+d))=uint16(aa)
d=d+2
t=t-1
continue
}
break
break
}
h=h+D+d
r=r+E
s=s+1
continue
}
break
break
}
F=1
G=int32(uint32(b)>>(uint(F)%32))
H=16
u=1
v=32
w=l7
i=int32(uint32(b+512)>>(uint(F)%32))<<(uint(u)%32)
j=l6<<(uint(u)%32)
x=0
y=G<<(uint(u)%32)
for{if base.B2i32(x==H)==0{if l9!=0{I=i
}else{I=j
}
if l9!=0{J=j
}else{J=i
}
K=0
e=K
k=K
for{if base.B2i32(k==H)==0{L=int32(*_u8(a,uint32(k+w)))
ab=int32(*_u16(a,uint32(J+e)))
ac=int32(*_u16(a,uint32(e+I)))
ad=int32(uint32(L*ab+ac*(64-L)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ad)
e=e+2
k=k+1
continue
}
break
break
}
w=w+l8
i=v+i
j=j+v
x=x+1
y=y+v
continue
}
break
break
}
f=16
ae=m.G0
l=ae-f
m.G0=l
Fn27717(m,G,f,l4,l5,f,f,l10,l+12)
a=m.M
O=int64(*_i32(a,uint32(l)+12))
af=int64(*_u32(a,uint32(l10)))
m.G0=l+f
P=af-int64(uint64(O*O)>>8)
if 0<=P{N=base.I32_wrap_i64(P)
}else{N=0
}
m.G0=b+1568
return N
}
func Fn27971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var L,b,n,A,B,f,o,p,c,q,N,O,P,Q,R,r int32
var C,D,g,s,t,d,u,S,T,U,V,W,E,F,v,w int32
var x,h,i,y,z,G,H,I,e,j,J,X,Y,Z,k,aa int32
var l,ab int32
var K int64
L=m.G0
b=L-3104
m.G0=b
n=1
A=l2<<(uint(n)%32)
B=32
f=l0<<(uint(n)%32)
o=b+2048
p=0
for{if 33!=p{c=0
q=16
for{if q!=0{N=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
O=int32(*_u16(a,uint32(f+c)))
P=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
Q=int32(*_u16(a,uint32(c+(f+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(o+c))=uint16(R)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-B)+c
o=o+B
p=p+1
continue
}
break
break
}
r=32
C=l3<<1
D=0
g=b+2048
s=b+1024
t=D
for{if base.B2i32(r==t)==0{d=0
u=16
for{if u!=0{S=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(g+d)))
U=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
V=int32(*_u16(a,uint32(d+(g+r))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(s+d))=uint16(W)
d=d+2
u=u-1
continue
}
break
break
}
g=g+D+d
s=s+r
t=t+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
v=1
w=32
x=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(v)%32)
i=l6<<(uint(v)%32)
y=0
z=F<<(uint(v)%32)
for{if base.B2i32(y==32)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+x)))
X=int32(*_u16(a,uint32(H+e)))
Y=int32(*_u16(a,uint32(e+G)))
Z=int32(uint32(J*X+Y*(64-J)+32)>>6)
*_u16(a,uint32(e+z))=uint16(Z)
e=e+2
j=j+1
continue
}
break
break
}
x=x+l8
h=w+h
i=i+w
y=y+1
z=z+w
continue
}
break
break
}
k=16
aa=m.G0
l=aa-k
m.G0=l
Fn27713(m,F,k,l4,l5,k,32,l10,l+12)
a=m.M
K=int64(*_i32(a,uint32(l)+12))
ab= *_i32(a,uint32(l10))
m.G0=l+k
m.G0=b+3104
return ab-base.I32_wrap_i64(int64(uint64(K*K)>>9))
}
func Fn27972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,A,B,f,o,p,c,q,P,Q,R,S,T,r int32
var C,D,g,s,t,d,u,U,V,W,X,Y,E,F,v,w int32
var x,h,i,y,z,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-3104
m.G0=b
n=1
A=l2<<(uint(n)%32)
B=32
f=l0<<(uint(n)%32)
o=b+2048
p=0
for{if 33!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-B)+c
o=o+B
p=p+1
continue
}
break
break
}
r=32
C=l3<<1
D=0
g=b+2048
s=b+1024
t=D
for{if base.B2i32(r==t)==0{d=0
u=16
for{if u!=0{U=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+r))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(s+d))=uint16(Y)
d=d+2
u=u-1
continue
}
break
break
}
g=g+D+d
s=s+r
t=t+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
v=1
w=32
x=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(v)%32)
i=l6<<(uint(v)%32)
y=0
z=F<<(uint(v)%32)
for{if base.B2i32(y==32)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+x)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+z))=uint16(ab)
e=e+2
j=j+1
continue
}
break
break
}
x=x+l8
h=w+h
i=i+w
y=y+1
z=z+w
continue
}
break
break
}
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27715(m,F,k,l4,l5,k,32,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>9)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+3104
return K
}
func Fn27973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,A,B,f,o,p,c,q,P,Q,R,S,T,r int32
var C,D,g,s,t,d,u,U,V,W,X,Y,E,F,v,w int32
var x,h,i,y,z,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-3104
m.G0=b
n=1
A=l2<<(uint(n)%32)
B=32
f=l0<<(uint(n)%32)
o=b+2048
p=0
for{if 33!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-B)+c
o=o+B
p=p+1
continue
}
break
break
}
r=32
C=l3<<1
D=0
g=b+2048
s=b+1024
t=D
for{if base.B2i32(r==t)==0{d=0
u=16
for{if u!=0{U=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+r))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(s+d))=uint16(Y)
d=d+2
u=u-1
continue
}
break
break
}
g=g+D+d
s=s+r
t=t+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
v=1
w=32
x=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(v)%32)
i=l6<<(uint(v)%32)
y=0
z=F<<(uint(v)%32)
for{if base.B2i32(y==32)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+x)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+z))=uint16(ab)
e=e+2
j=j+1
continue
}
break
break
}
x=x+l8
h=w+h
i=i+w
y=y+1
z=z+w
continue
}
break
break
}
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27717(m,F,k,l4,l5,k,32,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>9)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+3104
return K
}
func Fn27974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,B int32
var C,D,g,q,r,d,s,T,U,V,W,X,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,Y,Z,aa,K,ab int32
var y,k,ac int32
var L int64
N=m.G0
b=N-3136
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+2048
o=0
for{if 17!=o{c=0
p=32
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=64
g=b+2048
q=b+1024
r=C
for{if base.B2i32(16==r)==0{d=0
s=32
for{if s!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
W=int32(*_u16(a,uint32(d+(g+D))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(q+d))=uint16(X)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=64
v=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==32)==0{J=int32(*_u8(a,uint32(j+v)))
Y=int32(*_u16(a,uint32(H+e)))
Z=int32(*_u16(a,uint32(e+G)))
aa=int32(uint32(J*Y+Z*(64-J)+32)>>6)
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
K=32
ab=m.G0
y=16
k=ab-y
m.G0=k
Fn27713(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+y
m.G0=b+3136
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>9))
}
func Fn27975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-3136
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+2048
o=0
for{if 17!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=64
g=b+2048
q=b+1024
r=C
for{if base.B2i32(16==r)==0{d=0
s=32
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=64
v=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==32)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=32
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27715(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>9)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+3136
return L
}
func Fn27976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-3136
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+2048
o=0
for{if 17!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=64
g=b+2048
q=b+1024
r=C
for{if base.B2i32(16==r)==0{d=0
s=32
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=64
v=l7
h=int32(uint32(b+1024)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==32)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=32
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27717(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>9)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+3136
return L
}
func Fn27977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,E,g,q,r,d,s,V,W,X,Y,Z,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,aa,ab,ac int32
var y,ad,N,k,ae int32
var O int64
P=m.G0
b=P-6208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 33!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
q=b+2048
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{V=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=32
t=1
u=64
v=l7
h=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(t)%32)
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
y=32
ad=m.G0
N=16
k=ad-N
m.G0=k
Fn27713(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
O=int64(*_i32(a,uint32(k)+12))
ae= *_i32(a,uint32(l10))
m.G0=k+N
m.G0=b+6208
return ae-base.I32_wrap_i64(int64(uint64(O*O)>>10))
}
func Fn27978(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-6208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 33!=o{c=0
p=32
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
q=b+2048
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=32
t=1
u=64
v=l7
h=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(t)%32)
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
y=32
af=m.G0
N=16
k=af-N
m.G0=k
Fn27715(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>10)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+6208
return O
}
func Fn27979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var R,b,l,z,A,f,n,o,c,p,S,T,U,V,W,B int32
var C,D,E,g,q,r,d,s,X,Y,Z,aa,ab,F,G,H int32
var t,u,v,h,i,w,x,I,J,K,e,j,L,ac,ad,ae int32
var y,af,N,k,O int32
var P,ag,Q int64
R=m.G0
b=R-6208
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b+4096
o=0
for{if 33!=o{c=0
p=32
for{if p!=0{S=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(f+c)))
U=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=32
C=l3<<1
D=0
E=64
g=b+4096
q=b+2048
r=D
for{if base.B2i32(B==r)==0{d=0
s=B
for{if s!=0{X=int32(*_u8(a,uint32(C)+uint32(_consts[234])))
Y=int32(*_u16(a,uint32(g+d)))
Z=int32(*_u8(a,uint32(C)+uint32(_consts[235])))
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
H=32
t=1
u=64
v=l7
h=int32(uint32(b+2048)>>(uint(F)%32))<<(uint(t)%32)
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
y=32
af=m.G0
N=16
k=af-N
m.G0=k
Fn27717(m,G,y,l4,l5,y,y,l10,k+12)
a=m.M
P=int64(*_i32(a,uint32(k)+12))
ag=int64(*_u32(a,uint32(l10)))
m.G0=k+N
Q=ag-int64(uint64(P*P)>>10)
if 0<=Q{O=base.I32_wrap_i64(Q)
}else{O=0
}
m.G0=b+6208
return O
}
func Fn27980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,q int32
var B,C,g,r,s,d,t,T,U,V,W,X,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-12352
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 65!=o{c=0
p=32
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
q=64
B=l3<<1
C=0
g=b- -8192
r=b+4096
s=C
for{if base.B2i32(q==s)==0{d=0
t=32
for{if t!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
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
v=64
w=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+w)))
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
J=32
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+12352
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>11))
}
func Fn27981(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-12352
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 65!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
q=64
B=l3<<1
C=0
g=b- -8192
r=b+4096
s=C
for{if base.B2i32(q==s)==0{d=0
t=32
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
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
v=64
w=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+w)))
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
J=32
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>11)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+12352
return L
}
func Fn27982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,q int32
var B,C,g,r,s,d,t,V,W,X,Y,Z,D,E,u,v int32
var w,h,i,x,y,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-12352
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=64
f=l0<<(uint(l)%32)
n=b- -8192
o=0
for{if 65!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
q=64
B=l3<<1
C=0
g=b- -8192
r=b+4096
s=C
for{if base.B2i32(q==s)==0{d=0
t=32
for{if t!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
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
v=64
w=l7
h=int32(uint32(b+4096)>>(uint(D)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=E<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+w)))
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
J=32
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,64,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>11)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+12352
return L
}
func Fn27998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,z,A,f,n,o,c,p,O,P,Q,R,S,B int32
var C,D,g,q,r,d,s,T,U,V,W,X,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,Y,Z,aa,K,ab int32
var y,k,ac int32
var L int64
N=m.G0
b=N-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 17!=o{c=0
p=4
for{if p!=0{O=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=8
g=b+256
q=b+128
r=C
for{if base.B2i32(16==r)==0{d=0
s=4
for{if s!=0{T=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
W=int32(*_u16(a,uint32(d+(g+D))))
X=int32(uint32(T*U+V*W- -64)>>7)
*_u16(a,uint32(q+d))=uint16(X)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=8
v=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==4)==0{J=int32(*_u8(a,uint32(j+v)))
Y=int32(*_u16(a,uint32(H+e)))
Z=int32(*_u16(a,uint32(e+G)))
aa=int32(uint32(J*Y+Z*(64-J)+32)>>6)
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
K=4
ab=m.G0
y=16
k=ab-y
m.G0=k
Fn27713(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+y
m.G0=b+400
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>6))
}
func Fn27999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 17!=o{c=0
p=4
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=8
g=b+256
q=b+128
r=C
for{if base.B2i32(16==r)==0{d=0
s=4
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=8
v=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==4)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=4
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27715(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>6)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+400
return L
}
func Fn28000(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,z,A,f,n,o,c,p,Q,R,S,T,U,B int32
var C,D,g,q,r,d,s,V,W,X,Y,Z,E,F,t,u int32
var v,h,i,w,x,G,H,I,e,j,J,aa,ab,ac,K,ad int32
var y,k,L int32
var N,ae,O int64
P=m.G0
b=P-400
m.G0=b
l=1
z=l2<<(uint(l)%32)
A=8
f=l0<<(uint(l)%32)
n=b+256
o=0
for{if 17!=o{c=0
p=4
for{if p!=0{Q=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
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
B=l3<<1
C=0
D=8
g=b+256
q=b+128
r=C
for{if base.B2i32(16==r)==0{d=0
s=4
for{if s!=0{V=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
Y=int32(*_u16(a,uint32(d+(g+D))))
Z=int32(uint32(V*W+X*Y- -64)>>7)
*_u16(a,uint32(q+d))=uint16(Z)
d=d+2
s=s-1
continue
}
break
break
}
g=g+C+d
q=q+D
r=r+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
t=1
u=8
v=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=F<<(uint(t)%32)
for{if base.B2i32(w==16)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==4)==0{J=int32(*_u8(a,uint32(j+v)))
aa=int32(*_u16(a,uint32(H+e)))
ab=int32(*_u16(a,uint32(e+G)))
ac=int32(uint32(J*aa+ab*(64-J)+32)>>6)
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
K=4
ad=m.G0
y=16
k=ad-y
m.G0=k
Fn27717(m,F,K,l4,l5,K,y,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+y
O=ae-int64(uint64(N*N)>>6)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+400
return L
}
func Fn28001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var L,b,n,z,A,f,o,p,c,q,N,O,P,Q,R,B int32
var C,D,g,r,s,d,t,S,T,U,V,W,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,X,Y,Z,k,aa int32
var l,ab int32
var K int64
L=m.G0
b=L-416
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+256
p=0
for{if 5!=p{c=0
q=16
for{if q!=0{N=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
O=int32(*_u16(a,uint32(f+c)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
Q=int32(*_u16(a,uint32(c+(f+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(o+c))=uint16(R)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
r=b+128
s=C
for{if base.B2i32(4==s)==0{d=0
t=16
for{if t!=0{S=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(g+d)))
U=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
V=int32(*_u16(a,uint32(d+(g+D))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(r+d))=uint16(W)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==4)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
X=int32(*_u16(a,uint32(H+e)))
Y=int32(*_u16(a,uint32(e+G)))
Z=int32(uint32(J*X+Y*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(Z)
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
k=16
aa=m.G0
l=aa-k
m.G0=l
Fn27713(m,F,k,l4,l5,k,4,l10,l+12)
a=m.M
K=int64(*_i32(a,uint32(l)+12))
ab= *_i32(a,uint32(l10))
m.G0=l+k
m.G0=b+416
return ab-base.I32_wrap_i64(int64(uint64(K*K)>>6))
}
func Fn28002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-416
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+256
p=0
for{if 5!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
r=b+128
s=C
for{if base.B2i32(4==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==4)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27715(m,F,k,l4,l5,k,4,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>6)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+416
return K
}
func Fn28003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-416
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+256
p=0
for{if 5!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+256
r=b+128
s=C
for{if base.B2i32(4==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+128)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==4)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27717(m,F,k,l4,l5,k,4,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>6)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+416
return K
}
func Fn28004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,y,z,f,n,o,c,p,O,P,Q,R,S,A int32
var B,C,g,q,r,d,s,T,U,V,W,X,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-1552
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 33!=o{c=0
p=8
for{if p!=0{O=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=16
g=b+1024
q=b+512
r=B
for{if base.B2i32(32==r)==0{d=0
s=8
for{if s!=0{T=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=16
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+1552
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>8))
}
func Fn28005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-1552
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 33!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=16
g=b+1024
q=b+512
r=B
for{if base.B2i32(32==r)==0{d=0
s=8
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=16
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>8)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+1552
return L
}
func Fn28006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-1552
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=16
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 33!=o{c=0
p=8
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=16
g=b+1024
q=b+512
r=B
for{if base.B2i32(32==r)==0{d=0
s=8
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=16
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==32)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==8)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=8
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,32,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>8)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+1552
return L
}
func Fn28007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var N,b,l,y,z,f,n,o,c,p,O,P,Q,R,S,A int32
var B,C,g,q,r,d,s,T,U,V,W,X,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,Y,Z,aa,J,ab int32
var K,k,ac int32
var L int64
N=m.G0
b=N-1600
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=64
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 9!=o{c=0
p=32
for{if p!=0{O=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
P=int32(*_u16(a,uint32(f+c)))
Q=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=64
g=b+1024
q=b+512
r=B
for{if base.B2i32(8==r)==0{d=0
s=32
for{if s!=0{T=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
U=int32(*_u16(a,uint32(g+d)))
V=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=64
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=32
ab=m.G0
K=16
k=ab-K
m.G0=k
Fn27713(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
L=int64(*_i32(a,uint32(k)+12))
ac= *_i32(a,uint32(l10))
m.G0=k+K
m.G0=b+1600
return ac-base.I32_wrap_i64(int64(uint64(L*L)>>8))
}
func Fn28008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-1600
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=64
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 9!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=64
g=b+1024
q=b+512
r=B
for{if base.B2i32(8==r)==0{d=0
s=32
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=64
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=32
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27715(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>8)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+1600
return L
}
func Fn28009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var P,b,l,y,z,f,n,o,c,p,Q,R,S,T,U,A int32
var B,C,g,q,r,d,s,V,W,X,Y,Z,D,E,t,u int32
var v,h,i,w,x,F,G,H,e,j,I,aa,ab,ac,J,ad int32
var K,k,L int32
var N,ae,O int64
P=m.G0
b=P-1600
m.G0=b
l=1
y=l2<<(uint(l)%32)
z=64
f=l0<<(uint(l)%32)
n=b+1024
o=0
for{if 9!=o{c=0
p=32
for{if p!=0{Q=int32(*_u8(a,uint32(y)+uint32(_consts[234])))
R=int32(*_u16(a,uint32(f+c)))
S=int32(*_u8(a,uint32(y)+uint32(_consts[235])))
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
C=64
g=b+1024
q=b+512
r=B
for{if base.B2i32(8==r)==0{d=0
s=32
for{if s!=0{V=int32(*_u8(a,uint32(A)+uint32(_consts[234])))
W=int32(*_u16(a,uint32(g+d)))
X=int32(*_u8(a,uint32(A)+uint32(_consts[235])))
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
u=64
v=l7
h=int32(uint32(b+512)>>(uint(D)%32))<<(uint(t)%32)
i=l6<<(uint(t)%32)
w=0
x=E<<(uint(t)%32)
for{if base.B2i32(w==8)==0{if l9!=0{F=h
}else{F=i
}
if l9!=0{G=i
}else{G=h
}
H=0
e=H
j=H
for{if base.B2i32(j==32)==0{I=int32(*_u8(a,uint32(j+v)))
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
J=32
ad=m.G0
K=16
k=ad-K
m.G0=k
Fn27717(m,E,J,l4,l5,J,8,l10,k+12)
a=m.M
N=int64(*_i32(a,uint32(k)+12))
ae=int64(*_u32(a,uint32(l10)))
m.G0=k+K
O=ae-int64(uint64(N*N)>>8)
if 0<=O{L=base.I32_wrap_i64(O)
}else{L=0
}
m.G0=b+1600
return L
}
func Fn28010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var L,b,n,z,A,f,o,p,c,q,N,O,P,Q,R,B int32
var C,D,g,r,s,d,t,S,T,U,V,W,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,X,Y,Z,k,aa int32
var l,ab int32
var K int64
L=m.G0
b=L-6176
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+4096
p=0
for{if 65!=p{c=0
q=16
for{if q!=0{N=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
O=int32(*_u16(a,uint32(f+c)))
P=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
Q=int32(*_u16(a,uint32(c+(f+2))))
R=int32(uint32(N*O+P*Q- -64)>>7)
*_u16(a,uint32(o+c))=uint16(R)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
r=b+2048
s=C
for{if base.B2i32(64==s)==0{d=0
t=16
for{if t!=0{S=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
T=int32(*_u16(a,uint32(g+d)))
U=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
V=int32(*_u16(a,uint32(d+(g+D))))
W=int32(uint32(S*T+U*V- -64)>>7)
*_u16(a,uint32(r+d))=uint16(W)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
X=int32(*_u16(a,uint32(H+e)))
Y=int32(*_u16(a,uint32(e+G)))
Z=int32(uint32(J*X+Y*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(Z)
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
k=16
aa=m.G0
l=aa-k
m.G0=l
Fn27713(m,F,k,l4,l5,k,64,l10,l+12)
a=m.M
K=int64(*_i32(a,uint32(l)+12))
ab= *_i32(a,uint32(l10))
m.G0=l+k
m.G0=b+6176
return ab-base.I32_wrap_i64(int64(uint64(K*K)>>10))
}
func Fn28011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-6176
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+4096
p=0
for{if 65!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
r=b+2048
s=C
for{if base.B2i32(64==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27715(m,F,k,l4,l5,k,64,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>10)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+6176
return K
}
func Fn28012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var O,b,n,z,A,f,o,p,c,q,P,Q,R,S,T,B int32
var C,D,g,r,s,d,t,U,V,W,X,Y,E,F,u,v int32
var w,h,i,x,y,G,H,I,e,j,J,Z,aa,ab,k,ac int32
var l,K int32
var L,ad,N int64
O=m.G0
b=O-6176
m.G0=b
n=1
z=l2<<(uint(n)%32)
A=32
f=l0<<(uint(n)%32)
o=b+4096
p=0
for{if 65!=p{c=0
q=16
for{if q!=0{P=int32(*_u8(a,uint32(z)+uint32(_consts[234])))
Q=int32(*_u16(a,uint32(f+c)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[235])))
S=int32(*_u16(a,uint32(c+(f+2))))
T=int32(uint32(P*Q+R*S- -64)>>7)
*_u16(a,uint32(o+c))=uint16(T)
c=c+2
q=q-1
continue
}
break
break
}
f=f+(l1<<(uint(n)%32)-A)+c
o=o+A
p=p+1
continue
}
break
break
}
B=l3<<1
C=0
D=32
g=b+4096
r=b+2048
s=C
for{if base.B2i32(64==s)==0{d=0
t=16
for{if t!=0{U=int32(*_u8(a,uint32(B)+uint32(_consts[234])))
V=int32(*_u16(a,uint32(g+d)))
W=int32(*_u8(a,uint32(B)+uint32(_consts[235])))
X=int32(*_u16(a,uint32(d+(g+D))))
Y=int32(uint32(U*V+W*X- -64)>>7)
*_u16(a,uint32(r+d))=uint16(Y)
d=d+2
t=t-1
continue
}
break
break
}
g=g+C+d
r=r+D
s=s+1
continue
}
break
break
}
E=1
F=int32(uint32(b)>>(uint(E)%32))
u=1
v=32
w=l7
h=int32(uint32(b+2048)>>(uint(E)%32))<<(uint(u)%32)
i=l6<<(uint(u)%32)
x=0
y=F<<(uint(u)%32)
for{if base.B2i32(x==64)==0{if l9!=0{G=h
}else{G=i
}
if l9!=0{H=i
}else{H=h
}
I=0
e=I
j=I
for{if base.B2i32(j==16)==0{J=int32(*_u8(a,uint32(j+w)))
Z=int32(*_u16(a,uint32(H+e)))
aa=int32(*_u16(a,uint32(e+G)))
ab=int32(uint32(J*Z+aa*(64-J)+32)>>6)
*_u16(a,uint32(e+y))=uint16(ab)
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
k=16
ac=m.G0
l=ac-k
m.G0=l
Fn27717(m,F,k,l4,l5,k,64,l10,l+12)
a=m.M
L=int64(*_i32(a,uint32(l)+12))
ad=int64(*_u32(a,uint32(l10)))
m.G0=l+k
N=ad-int64(uint64(L*L)>>10)
if 0<=N{K=base.I32_wrap_i64(N)
}else{K=0
}
m.G0=b+6176
return K
}
func Fn29114(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,h,e,i,j,k,b,f,c,l,n,o,p int32
d=1
g=l2-d
if g<=d{h=d
}else{h=g
}
e=l0+l2<<1
i=int32(*_u16(a,uint32(e)))
j=4
k=int32(uint32(i)>>(uint(j)%32))+base.B2i32(3<l2)+j
b=l0
f=0
for{c=int32(*_u16(a,uint32(b)))
if f<l1{l=c+(32768-c)>>(uint(k)%32)
}else{l=c-int32(uint32(c)>>(uint(k)%32))
}
*_u16(a,uint32(b))=uint16(l)
n=f+1
if h!=n{b=b+2
f=n
continue
}
break
break
}
o=int32(*_u16(a,uint32(e)))
p=o+base.B2i32(uint32(i)<32)
*_u16(a,uint32(e))=uint16(p)
return
}
func Fn29116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var s,i,j,d,e,a,t,f,k,g,l,h,n,b,o,p int32
var q,r int32
if l2!=0{goto b
}
r=0
c:return r&255
b:s= *(*int32)(unsafe.Add(c,uint32(l1)))
i=0
if i<l2{goto d
}
j=i
e:d=s
e=j
a=0
f:if e==0{h=a
goto a
}
t=int32(*(*int16)(unsafe.Add(c,uint32(d))))
f= *(*int32)(unsafe.Add(c,uint32(l0+t<<2)))
if f!=0{goto g
}
l=a
h:d=d+2
e=e-1
a=l
goto f
d:j=l2
goto e
i:n=7
if n<=h{goto j
}
b=h
k:o= *(*int32)(unsafe.Add(c,uint32(l0)))
if o!=0{goto l
}
p=b
m:if o<0{goto n
}
q=p
o:r=q
goto c
a:goto i
g:k=f>>31
g=a+(f^k-k)
if 7<g{h=g
goto a
}
l=g
goto h
j:b=n
goto k
l:p=b+16
goto m
n:q=b|8
goto o
}
func Fn29253(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,j,k,g,h,i,l,n,d,o,e,p,f int32
if l0==0{goto c
}
b=l0+l2<<4+8
c=0
if c<=l1{goto d
}
l=int32(*_u8(a,uint32(l0)+48))
if uint32(l)<uint32(0-l1){f=c
goto a
}
n= *_i32(a,uint32(b)+4)
d=n+l1
if 0<=d{e=d
goto b
}
o= *_i32(a,uint32(l0))
e=o+d
b:p= *_i32(a,uint32(l0)+40)
f=p+e*176
a:return f
c:return 0
d:j= *_i32(a,uint32(b))
if j<=l1{f=c
goto a
}
k= *_i32(a,uint32(b)+4)
g=k+l1
h= *_i32(a,uint32(l0))
if h<=g{goto e
}
i=0
f:e=g-i
goto b
e:i=h
goto f
}
func Fn29315(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,k,l,d,e,f,g,a,h,i,j,n int32
c=l0+l1<<1
k=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
if l1!=0{l=int32(*(*uint16)(unsafe.Add(b,uint32(c-2))))
d=(-32768-l)&65535
}else{d=0
}
e=(-32768-k)&65535-d
if e<=4{f=4
}else{f=e
}
g=f&65535
if 32767<=uint32(g){a=32767
}else{a=g
}
h=14-(base.I32_clz(a)^31)
i=255
j=int32(uint32(a<<(uint(h)%32)<<8+16384)>>15)
n=int32(*(*uint16)(unsafe.Add(b,uint32((int32(uint32(i-j)>>23)|j)&i<<1)+uint32(_consts[236]))))
return h<<9+n
}
func Fn29323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,d,s,i,t,b,aa,aK,c,ab,ac,u,v,w,aL,ad int32
var x,e,j,y,f,z,A,aM,aN,ae,B,C,D,aO,aP,E int32
var af,g,k,aQ,ag,l,F,n,ah,aR,aS,G,ai,aj,ak,H int32
var al,am,an,aT,I,J,o,K,L,N,ao,O,P,Q,aU,ap int32
var R,S,aq,T,ar,as,at,au,U,av,V,h,W,X,aw,aV int32
var aW,ax,ay,Y,az,p,aA,aB,aC,aD,Z,aE,aF,aX,aG,aH int32
var aI,aJ int32
var q int64
r=0
d=m.G0
s=d+ -64
m.G0=s
i=d+ -32
t=l0+16
b=int32(*_u8(a,uint32(l0)+49))
aa=d+ -48
aK=m.G0
c=aK-32
if l2<=r{goto c
}
if l2!=0{goto d
}
e:q=0
*_i64(a,uint32(c)+24)=q
*_i64(a,uint32(c)+16)=q
*_i64(a,uint32(c)+8)=q
*_i64(a,uint32(c))=q
ad=0
if ad<b{goto f
}
x=ad
g:e=r
j=r
h:if base.B2i32(e<l2)&base.B2i32(j<b)==0{goto i
}
B=x
C=c
D=t
j:if B!=0{goto k
}
af=j
l:e=e+1
j=af
goto h
m:k=0
aQ=m.G0
ag=aQ-32
if g<=k{goto n
}
if g==1{T=l3
goto a
}
l=k
F=g-1
n=k
o:if F!=0{goto p
}
aj=1
ak=aj+n
if 2<=ak{goto q
}
H=0
r:al=l3-3
if al<H{goto s
}
am=al
t:an=1
aT= *_i32(a,uint32(i))
J=l3+2
K=am
N=g-an
O=an<<(uint(l3)%32)-(k+aT)
Q=ag
I=J
o=K
L=N
ao=O
P=Q
u:if L==0{T=I
goto a
}
aU= *_i32(a,uint32(P))
ap=1
R=ao-aU
if 2<=R{goto v
}
S=0
w:if o<S{goto x
}
aq=S
y:J=I+o
K=aq
N=L-ap
O=R
Q=P+4
I=J
o=K
L=N
ao=O
P=Q
goto u
b:goto m
c:ab=0
if ab<b{goto z
}
ac=ab
A:u=t
v=i
w=ac
B:if w==0{g=b
goto b
}
aL=int32(*_u16(a,uint32(u)))
*_i32(a,uint32(v))=aL
u=u+2
v=v+4
w=w-1
goto B
z:ac=b
goto A
d:base.MemoryFill(m,aa,int32(0),l2)
goto e
f:x=b
goto g
i:y=t
f=0
z=c
A=x
C:if A==0{g=f
goto b
}
aM= *_i32(a,uint32(z))
if aM==0{goto D
}
ae=f
E:y=y+2
f=ae
z=z+4
A=A-1
goto C
D:aN=int32(*_u16(a,uint32(y)))
*_i32(a,uint32(i+f<<2))=aN
ae=f+1
goto E
F:B=B-1
C=C+4
D=D+2
goto j
k:aO=int32(*_u16(a,uint32(D)))
aP=int32(*_u16(a,uint32(l1+e<<1)))
if aO!=aP{goto F
}
E=1
*_i32(a,uint32(C))=E
*_u8(a,uint32(aa+e))=uint8(E)
af=j+E
goto l
G:ar=d+ -52
as=d+ -56
at=0
au=int32(*_u8(a,uint32(l0)+49))
*_i32(a,uint32(as))=l3-4
*_i32(a,uint32(ar))=at
U=1
if uint32(au)<=uint32(U){goto H
}
av=au
I:V=av-1
h=0
W=l0+32
X=at
J:if V!=0{goto K
}
aD=0
if aD<h{goto L
}
Z=aD
M:aE= *_i32(a,uint32(as))
if aE<Z{goto N
}
aF=aE
O:aX= *_i32(a,uint32(s)+12)
m.G0=s- -64
aG=1
aH=l3-aX+(aF+aG)*(b-aG)+2
aI=l3*b
if aH<aI{goto P
}
aJ=aI
Q:return(T+l2+aJ)<<9+512
a:goto G
n:T=0
goto a
p:ah=i+l
aR= *_i32(a,uint32(ah+4))
aS= *_i32(a,uint32(ah))
G=aR-aS
*_i32(a,uint32(l+ag))=G
if n<G{goto R
}
ai=n
S:l=l+4
F=F-1
n=ai
goto o
R:ai=G
goto S
q:H=32-base.I32_clz(ak-aj)
goto r
s:am=H
goto t
v:S=32-base.I32_clz(R-ap)
goto w
x:aq=o
goto y
H:av=U
goto I
K:aw=W+2
aV=int32(*_u16(a,uint32(aw)))
aW=int32(*_u16(a,uint32(W)))
ax=aV-aW
ay=ax>>31
Y=ax^ay-ay
az=U<<(uint(l3)%32)-Y
if Y<az{goto T
}
p=az
U:if p==0{goto V
}
aB=X
W:if h<p{goto X
}
aC=h
Y:V=V-1
h=aC
W=aw
X=aB
goto J
T:p=Y
goto U
V:aA=X+1
*_i32(a,uint32(ar))=aA
aB=aA
goto W
X:aC=p
goto Y
L:Z=32-base.I32_clz(h)
goto M
N:aF=Z
goto O
P:aJ=aH
goto Q
}
func Fn29366(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,i,d,j,k,l,b,e,c,n,o,p,q int32
f=0
g=l2-2
if uint32(g)<=uint32(l2){h=g
}else{h=f
}
i=1
d=l0+l2<<(uint(i)%32)
j=int32(*_u16(a,uint32(d)))
k=4
l=int32(uint32(j)>>(uint(k)%32))+base.B2i32(3<uint32(l2))+k
b=l0
e=f
for{c=int32(*_u16(a,uint32(b)))
if e<l1{n=c+(32768-c)>>(uint(l)%32)
}else{n=c-int32(uint32(c)>>(uint(l)%32))
}
*_u16(a,uint32(b))=uint16(n)
o=e+1
if h+i!=o{b=b+2
e=o
continue
}
break
break
}
p=int32(*_u16(a,uint32(d)))
q=p+base.B2i32(uint32(j)<32)
*_u16(a,uint32(d))=uint16(q)
return
}
func Fn29379(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
var e,f,g,h,i,j,k,l,n int64
b=l1+l2<<5
e= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=e
f= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=f
g= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=g
h= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=h
i= *_i64(a,uint32(l1+l2<<3)+928)
*_i64(a,uint32(l0)+32)=i
c=int32(*_u16(a,uint32(l1+l2<<1)+1224))
*_u16(a,uint32(l0)+76)=uint16(c)
d=int32(*_u8(a,uint32(l1+l2)+1160))
*_u8(a,uint32(l0)+40)=uint8(d)
j= *_i64(a,uint32(l1)+1192)
*_i64(a,uint32(l0)+44)=j
k= *_i64(a,uint32(l1)+1200)
*_i64(a,uint32(l0)+52)=k
l= *_i64(a,uint32(l1)+1208)
*_i64(a,uint32(l0)+60)=l
n= *_i64(a,uint32(l1)+1216)
*_i64(a,uint32(l0)+68)=n
return
}
func Fn29398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,i,d,e,f,g,h,k,j int32
*_i32(a,uint32(l0)+16)=l5
*_i32(a,uint32(l0)+12)=l4
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
b=0
*_i32(a,uint32(l0))=b
if b<l2{c=l2
}else{c=b
}
i=l0+20
if l1==0{d=i
e=c
for{if e==0{break
}
*_i32(a,uint32(d))=0
d=d+4
e=e-1
continue
break
}
}else{f=i
g=l1
h=c
for{if h==0{break
}
k= *_i32(a,uint32(g))
*_i32(a,uint32(f))=k
j=4
f=f+j
g=g+j
h=h-1
continue
break
}
}
return
}
func Fn29418(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,c,o,p,q,r,s,t int32
var u,v,w,x,d,y,z,A,B,C,D,E,F,G,H,e int32
var I,J,K,L,N,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int64
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
b=l0
for{R= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+44)=R
S= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+36)=S
T= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+28)=T
U= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+20)=U
base.MemoryFill(m,b+52,int32(0),int32(48))
i=int32(*_u8(a,uint32(b)))
if uint32(i)<3{break
}
j= *_i32(a,uint32(b)+4)
k=m.G0
l=m.G4
if k-l<65536{base.Wasm_trap_unreachable()
for{}
}else{n=m.G0
m.G0=n-32
c=j
for{V= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+44)=V
W= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+36)=W
X= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+28)=X
Y= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+20)=Y
base.MemoryFill(m,c+52,int32(0),int32(48))
o=int32(*_u8(a,uint32(c)))
if uint32(o)<3{break
}
p= *_i32(a,uint32(c)+4)
Fn29418(m,p,l1)
a=m.M
q= *_i32(a,uint32(c)+8)
Fn29418(m,q,l1)
a=m.M
r= *_i32(a,uint32(c)+12)
Fn29418(m,r,l1)
a=m.M
s= *_i32(a,uint32(c)+16)
c=s
continue
break
}
t=m.G0
m.G0=t+32
u= *_i32(a,uint32(b)+8)
v=m.G0
w=m.G4
if v-w<65536{base.Wasm_trap_unreachable()
for{}
}else{x=m.G0
m.G0=x-32
d=u
for{Z= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(d)+44)=Z
aa= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(d)+36)=aa
ab= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+28)=ab
ac= *_i64(a,uint32(l1))
*_i64(a,uint32(d)+20)=ac
base.MemoryFill(m,d+52,int32(0),int32(48))
y=int32(*_u8(a,uint32(d)))
if uint32(y)<3{break
}
z= *_i32(a,uint32(d)+4)
Fn29418(m,z,l1)
a=m.M
A= *_i32(a,uint32(d)+8)
Fn29418(m,A,l1)
a=m.M
B= *_i32(a,uint32(d)+12)
Fn29418(m,B,l1)
a=m.M
C= *_i32(a,uint32(d)+16)
d=C
continue
break
}
D=m.G0
m.G0=D+32
E= *_i32(a,uint32(b)+12)
F=m.G0
G=m.G4
if F-G<65536{base.Wasm_trap_unreachable()
for{}
}else{H=m.G0
m.G0=H-32
e=E
for{ad= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(e)+44)=ad
ae= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(e)+36)=ae
af= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(e)+28)=af
ag= *_i64(a,uint32(l1))
*_i64(a,uint32(e)+20)=ag
base.MemoryFill(m,e+52,int32(0),int32(48))
I=int32(*_u8(a,uint32(e)))
if uint32(I)<3{break
}
J= *_i32(a,uint32(e)+4)
Fn29418(m,J,l1)
a=m.M
K= *_i32(a,uint32(e)+8)
Fn29418(m,K,l1)
a=m.M
L= *_i32(a,uint32(e)+12)
Fn29418(m,L,l1)
a=m.M
N= *_i32(a,uint32(e)+16)
e=N
continue
break
}
O=m.G0
m.G0=O+32
P= *_i32(a,uint32(b)+16)
b=P
continue
}
}
}
}
Q=m.G0
m.G0=Q+32
return
}
}
func Fn29447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 float64,l6 float64)int32{a:=m.M
var b,i,j,k,f,c,g,h,n,o,p,q,r,s,e,l int32
var d int32
var t,u float64
b=0
if l3<=l2{d=b
goto a
}
if base.F64_ge(l5,float64(0.999))==0{d=b
goto a
}
if base.F64_lt(l6,float64(0.9))==0{d=b
goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[237]))
if l1<i{goto c
}
j=0
d:if j<l4{d=b
goto a
}
k=0
if k<l4{goto e
}
f=k
f:c=b
g:if f!=c{goto h
}
l=f
i:d=base.B2i32(l==l4)
a:return d
c:j=i-l1
goto d
e:f=l4
goto f
j:c=c+1
goto g
h:g=l1+c
h=0
n= *_i32(a,uint32(l0)+uint32(_consts[238]))
if g<h-n{e=h
goto b
}
o= *_i32(a,uint32(l0)+uint32(_consts[237]))
if o<=g{e=h
goto b
}
p= *_i32(a,uint32(l0)+uint32(_consts[239]))
q= *_i32(a,uint32(l0)+uint32(_consts[240]))
r= *_i32(a,uint32(l0)+uint32(_consts[241]))
s=base.I32_rem_s(q+g,r)
e=p+s*240
b:t= *_f64(a,uint32(e)+56)
u= *_f64(a,uint32(e)+64)
if base.F64_lt(base.F64_sub(t,u),float64(0.999))==0{goto j
}
l=c
goto i
}
func Fn29449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,G,c,f,q,j,H,I,J,k,r,s,d,t,h,l int32
var g,K,u,L,N,n,O,v,w,P,x,y,i,o,z,Q int32
var R,A,B,S,e,b,T,C,U,D,E,V,W,X,F int32
p=0
G=m.G0
c=G-16
m.G0=c
*_i32(a,uint32(c)+12)=p
f=p
a:q= *_i32(a,uint32(l1))
if q<=f{goto b
}
if q<2{goto b
}
j=l0+f*56
H= *_i32(a,uint32(j)+4)
I= *_i32(a,uint32(j))
if l3<=H-I+1{goto c
}
J= *_i32(a,uint32(j)+48)
if J!=l2{goto c
}
k=c+12
r= *_i32(a,uint32(l1))
if r==1{goto h
}
s=1
d= *_i32(a,uint32(k))
if d!=r-s{goto i
}
t=0
j:if d!=0{goto k
}
h=1
l:if h==2{goto m
}
l=s
n:g=l0+d*56
switch h-1{case 0:goto o
case 1:goto p
default:}
K= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g-52))=K
n=d
d: *_i32(a,uint32(k))=n
O= *_i32(a,uint32(l1))
v=O-l
*_i32(a,uint32(l1))=v
w=56
P= *_i32(a,uint32(k))
x=P-base.B2i32(h==1)
y=v
i=l0+x*w
o=x
q:if y<=o{goto e
}
z=56
base.MemoryCopy(m,i,i+l*w,z)
Q= *_i32(a,uint32(l1))
y=Q
i=i+z
o=o+1
goto q
r:B=0
S=m.G0
e=S-16
m.G0=e
*_i32(a,uint32(e)+12)=B
b=B
f:T= *_i32(a,uint32(l1))
if b<T{goto s
}
m.G0=e+16
m.G0=c+16
return
b:goto r
c:A=f+1
*_i32(a,uint32(c)+12)=A
f=A
goto a
t:R= *_i32(a,uint32(c)+12)
f=R
goto a
e:goto t
h: *_i32(a,uint32(l1))=0
goto e
i:t=2
goto j
k:h=t
goto l
m:l=2
goto n
p:N= *_i32(a,uint32(g+60))
*_i32(a,uint32(g-52))=N
n=d
goto d
o:u=d+1
L= *_i32(a,uint32(g))
*_i32(a,uint32(l0+u*56))=L
n=u
goto d
s:if b<=0{goto g
}
C=l0+b*56
U= *_i32(a,uint32(C-8))
D= *_i32(a,uint32(C)+48)
if U!=D{goto g
}
if D!=2{goto u
}
g:E=l0+b*56
V= *_i32(a,uint32(E)+4)
W= *_i32(a,uint32(E))
if W<=V{goto v
}
u:Fn29452(m,0,l0,l1,e+12)
a=m.M
X= *_i32(a,uint32(e)+12)
b=X
goto f
v:F=b+1
*_i32(a,uint32(e)+12)=F
b=F
goto f
}
func Fn29505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,n,o,p,q,b,r,s,t,f,c int32
var g,h,i float64
var j,k,l int64
*_i32(a,uint32(l0)+uint32(_consts[242]))=l1
d=1
e= *_i32(a,uint32(l0)+uint32(_consts[214]))
n= *_i32(a,uint32(l0)+uint32(_consts[243]))
if e!=n{b=d
}else{o= *_i32(a,uint32(l0)+uint32(_consts[244]))
if e!=o{b=d
}else{p= *_i32(a,uint32(l0)+uint32(_consts[245]))
q= *_i32(a,uint32(l0)+uint32(_consts[246]))
b=base.B2i32(p!=q)
}
}
if b==0{c=l1
}else{r= *_i32(a,uint32(l0)+uint32(_consts[202]))
if r==1{c=l1
}else{g=float64(2.147483647e+09)
s= *_i32(a,uint32(l0)+uint32(_consts[230]))
t= *_i32(a,uint32(l0)+uint32(_consts[229]))
h=base.F64_mul(base.F64_div(base.F64_convert_i32_s(s*t),base.F64_convert_i32_s(l2*l3)),base.F64_convert_i32_s(l1))
if base.F64_ge(h,g)!=0{i=g
}else{i=h
}
f=base.I32_trunc_sat_f64_s(i)
*_i32(a,uint32(l0)+uint32(_consts[242]))=f
c=f
}
}
j=2147483647
k=base.I64_div_s(base.I64_extend_i32_s(c)<<12,base.I64_extend_i32_s(l2*l3))
if j<=k{l=j
}else{l=k
}
*_u32(a,uint32(l0)+uint32(_consts[247]))=uint32(l)
return
}
func Fn29542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){j:=m.M
var d,a,b,e,f,c,g,h,i int32
if uint32(l2)<uint32(l3){d=l3
}else{d=l2
}
a=l2
for{if a!=d{b=l4
for{e=b&255
if uint32(l5)<uint32(e){break
}
f=l0+a<<2+e*676
c= *(*int32)(unsafe.Add(j,uint32(f)))
if l1!=a{g=c+1
if g<l6{h=g
}else{h=l6
}
i=h
}else{i=c-c>>4
}
*(*int32)(unsafe.Add(j,uint32(f)))=i
b=b+1
continue
break
}
a=a+1
continue
}
break
break
}
return
}
func Fn29595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,g,l,h,n,o,p,i,q,r,e int32
var s,t,b,f,c,j float32
var d float64
k=int32(*_u8(a,uint32(l1)+24))
switch k-1{case 0:goto d
case 1:goto e
default:}
g=int32(*_u8(a,uint32(l1)+2))
if base.B2i32(g!=23)&base.B2i32(g!=15)!=0{e=l2
goto b
}
b=float32(0)
f= *_f32(a,uint32(l0)+uint32(_consts[250]))
if base.F32_le(f,b)!=0{c=b
goto a
}
l=int32(*_u8(a,uint32(l0)+uint32(_consts[251])))
if l!=0{c=b
goto a
}
h=l0+258760
n=int32(*_i8(a,uint32(l1)+16))
o=int32(*_u8(a,uint32(h+n*36)+32))
p=Fn29617(m,l1,o)
a=m.M
if p!=0{goto f
}
i=int32(*_i8(a,uint32(l1)+17))
if i<=0{c=b
goto a
}
q=int32(*_u8(a,uint32(h+i*36)+32))
r=Fn29617(m,l1,q)
a=m.M
if r==0{c=b
goto a
}
c=base.F32_div(f,float32(100))
a:j=c
g:d=base.F64_promote_f32(j)
c:if base.F64_le(d,float64(0))!=0{e=l2
goto b
}
e=l2+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d,base.F64_convert_i32_s(l2)),float64(0.5)))
b:return e
d:t= *_f32(a,uint32(l0)+uint32(_consts[248]))
d=base.F64_div(base.F64_promote_f32(t),float64(100))
goto c
e:s= *_f32(a,uint32(l0)+uint32(_consts[249]))
d=base.F64_div(base.F64_promote_f32(s),float64(100))
goto c
f:j=base.F32_div(f,float32(100))
goto g
}
func Fn29685(m*base.Module,l0 int32)int32{a:=m.M
var d,j,e,k,c,b,f,l,n,o,g,h,i int32
d= *_i32(a,uint32(l0))
j= *_i32(a,uint32(d)+uint32(_consts[203]))
if j!=0{e=590000
}else{e=243760
}
k= *_i32(a,uint32(l0+e))
c=0
b=2147483647
for{if base.B2i32(c==28)==0{f=c+d
l= *_i32(a,uint32(f)+uint32(_consts[252]))
if l!=0{n= *_i32(a,uint32(f)+uint32(_consts[253]))
o= *_i32(a,uint32(d+80348+n<<2))
g=k+1-o
if g<b{h=g
}else{h=b
}
i=h
}else{i=b
}
c=c+4
b=i
continue
}
break
break
}
return b
}
func Fn29692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,g,s,h,i,t,u,v,j,k,e,l,n,f,o,w int32
var p,b int32
var x,y int64
var q,c,r float32
d=1
if l4==0{b=d
goto a
}
if l5!=0{b=d
goto a
}
x= *_i64(a,uint32(l1)+8)
y= *_i64(a,uint32(l1))
g=1
s= *_i32(a,uint32(l0)+16)
h=63
i=64
t=base.I32_div_s(s+h,i)
u= *_i32(a,uint32(l0)+24)
v=base.I32_div_s(u+h,i)
j=t*v
if j<=g{goto d
}
k=j
e:q=base.F32_convert_i32_u(k)
c=base.F32_div(base.F32_convert_i64_s(y),q)
switch l3-8{case 0:e=25074960
goto b
default:p=65535
case 2:goto f
case 4:goto g
}
h:r=base.F32_convert_i32_s(base.I32_extend16_s(p))
if base.F32_lt(c,base.F32_mul(base.F32_mul(r,float32(0.7)),r))!=0{goto i
}
c:b=0
a:return b
d:k=g
goto e
b:l=l2+0
n=0
if n<l{goto j
}
f=n
k:if 255<=f{goto l
}
o=f
m:w=int32(*_u16(a,uint32(e+o<<1)))
p=w
goto h
g:e=25075984
goto b
f:e=25075472
goto b
j:f=l
goto k
l:o=255
goto m
i:if base.F64_lt(base.F64_promote_f32(base.F32_sqrt(base.F32_sub(base.F32_div(base.F32_convert_i64_s(x),q),base.F32_mul(c,c)))),base.F64_mul(base.F64_promote_f32(c),float64(1.2)))!=0{b=d
goto a
}
goto c
goto c
}
func Fn29705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,l,n,b,d,o,g,h,p,i,j,k int32
c=0
if c<l2{goto b
}
e=c
c:f= *_i32(a,uint32(l3<<2)+uint32(_consts[254]))
l=int32(*_i16(a,uint32(l0)))
n=int32(*_i16(a,uint32(l0)+2))
b=l1
d=e
d:if d!=0{goto e
}
k=c
f:return k
b:e=l2
goto c
a:b=b+8
d=d-1
goto d
e:o=int32(*_i16(a,uint32(b+2)))
g=o-n
h=g>>31
if f<=g^h-h{goto a
}
p=int32(*_i16(a,uint32(b)))
i=p-l
j=i>>31
if uint32(f)<=uint32(i^j-j){goto a
}
k=1
goto f
}
func Fn29805(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,d,e,s,k,l,t,C,u,n,v,o,w,p,x int32
var q,f,h,c,y,D,E,F,G,H,i,r,z,I,J,K int32
var L,N,g,O,P,Q,R,S,j,T,U,V,W,X,Y,Z int32
var aa,ab,ac int32
var A int64
B=m.G0
b=B-32
m.G0=b
A=0
*_i64(a,uint32(b)+24)=A
*_i64(a,uint32(b)+16)=A
*_i32(a,uint32(b+12))=l0
d=b+16
e=l0+80
switch l1-6{case 0:goto c
case 1,2,4,5,7,8:goto b
case 3:goto d
case 6:goto e
case 9:goto f
default:}
if l1!=3{goto b
}
s=e
k=0
g:if k==16{goto a
}
*_i32(a,uint32(k+d))=s
s=s+144
k=k+4
goto g
h:f= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(b)+12)
y=c+16
D= *_i32(a,uint32(f)+8)
*_i32(a,uint32(y)+8)=D+1
E= *_i32(a,uint32(h)+4)
F= *_i32(a,uint32(f)+4)
*_i32(a,uint32(y)+4)=E+F
G= *_i32(a,uint32(h))
H= *_i32(a,uint32(f))
*_i32(a,uint32(y))=G+H
i= *_i32(a,uint32(b)+24)
r= *_i32(a,uint32(b)+28)
z=c+32
I= *_i32(a,uint32(i)+8)
*_i32(a,uint32(z)+8)=I+1
J= *_i32(a,uint32(r)+4)
K= *_i32(a,uint32(i)+4)
*_i32(a,uint32(z)+4)=J+K
L= *_i32(a,uint32(r))
N= *_i32(a,uint32(i))
*_i32(a,uint32(z))=L+N
g=c+48
O= *_i32(a,uint32(f)+8)
*_i32(a,uint32(g)+8)=O+1
P= *_i32(a,uint32(i)+4)
Q= *_i32(a,uint32(f)+4)
*_i32(a,uint32(g)+4)=P+Q
R= *_i32(a,uint32(i))
S= *_i32(a,uint32(f))
*_i32(a,uint32(g))=R+S
j=c- -64
T= *_i32(a,uint32(h)+8)
*_i32(a,uint32(j)+8)=T+1
U= *_i32(a,uint32(r)+4)
V= *_i32(a,uint32(h)+4)
*_i32(a,uint32(j)+4)=U+V
W= *_i32(a,uint32(r))
X= *_i32(a,uint32(h))
*_i32(a,uint32(j))=W+X
Y= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=Y+1
Z= *_i32(a,uint32(j)+4)
aa= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+4)=Z+aa
ab= *_i32(a,uint32(j))
ac= *_i32(a,uint32(g))
*_i32(a,uint32(c))=ab+ac
m.G0=b+32
return
a:goto h
b:x=e
q=0
i:if q==16{goto a
}
*_i32(a,uint32(q+d))=x
x=x+16
q=q+4
goto i
c:w=e
p=0
j:if p==16{goto a
}
*_i32(a,uint32(p+d))=w
w=w+656
p=p+4
goto j
d:v=e
o=0
k:if o==16{goto a
}
*_i32(a,uint32(o+d))=v
v=v+2704
o=o+4
goto k
e:u=e
n=0
l:if n==16{goto a
}
*_i32(a,uint32(n+d))=u
u=u+10896
n=n+4
goto l
f:l=0
t=d
m:if l==174656{goto a
}
C= *_i32(a,uint32(e))
*_i32(a,uint32(t))=C+l
l=l+43664
t=t+4
goto m
}
func Fn29859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,c,d,l,n,e,f,o,p,g,h,i,j,k,q,r int32
if l5<=0{goto b
}
if l5!=1{goto c
}
j=l0
k=l2
d:q= *(*int32)(unsafe.Add(a,_consts[255]))
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,j,k,l4,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:return
c:b=l0
c=l2
d=l5&2147483646
e:l= *(*int32)(unsafe.Add(a,_consts[255]))
m.T0[l].(func(*base.Module,int32,int32,int32,int32))(m,b,c,l4,l6)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=b+l1
f=c+l3
o= *(*int32)(unsafe.Add(a,_consts[255]))
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,e,f,l4,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=f+l3
h=e+l1
i=d-2
if i!=0{b=h
c=g
d=i
goto e
}
if l5&1==0{goto b
}
j=h
k=g
goto d
a:return
}
func Fn29956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,h,d,e,i,j,k,l,n,f,o,g,p int32
if 0<l2{b=l0
c=l1-4
h=l2
d=l3
for{e=4
i=c+e
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(c))
l=1
n=int32(uint32(j^k)>>(uint(l)%32))&2139062143+k&j
f= -16711936
o= *_i32(a,uint32(b))
g=16711935
*_i32(a,uint32(d))=(n&f+o&f)&f|(n&g+o&g)&g
p=h-l
if p!=0{b=b+e
c=i
h=p
d=d+e
continue
}
break
break
}
}else{}
return
}
func Fn29957(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,b,c,i,d,e,j,k,l,f,n,g,o,h,p int32
if 0<l2{q= *_i32(a,uint32(l3-4))
b=l0
c=l1
i=l2
d=l3
e=q
for{j= *_i32(a,uint32(c))
k=1
l=int32(uint32(j^e)>>(uint(k)%32))&2139062143+e&j
f= -16711936
n= *_i32(a,uint32(b))
g=16711935
o=(l&f+n&f)&f|(l&g+n&g)&g
*_i32(a,uint32(d))=o
h=4
p=i-k
if p!=0{b=b+h
c=c+h
i=p
d=d+h
e=o
continue
}
break
break
}
}else{}
return
}
func Fn30057(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
b= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(l0)+96)
d= *_i32(a,uint32(l0)+92)
e= *_i32(a,uint32(l0)+100)
f= *_i32(a,uint32(l0)+104)
g= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(l0)+116)
j= *_i32(a,uint32(l0)+120)
k= *_i32(a,uint32(l0)+124)
l= *_i32(a,uint32(l0)+128)
n= *_i32(a,uint32(l0)+132)
o= *_i32(a,uint32(l0)+136)
p= *_i32(a,uint32(l0)+144)
q= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(b))=c<<13|d<<12|e<<14|f<<15|g<<18|h<<19|i<<22|j<<23|k<<24|l<<3|n<<7|o<<11|p<<17|q<<21
return
}
func Fn30068(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,b,f,c,d,g,h,e,i int32
if 0<l2{j=int32(*_i8(a,uint32(l0)+2))
k=int32(*_i8(a,uint32(l0)+1))
l=int32(*_i8(a,uint32(l0)))
b=l1
f=l2
for{c= *_i32(a,uint32(b))
d=16
g=int32(uint32(c)>>(uint(d)%32))
h=c<<(uint(d)%32)>>24
e=5
*_i32(a,uint32(b))=(g-int32(uint32(h*l)>>(uint(e)%32)))<<(uint(d)%32)&16711680|c&-16711936|(c-(int32(uint32(k*h)>>(uint(e)%32))+int32(uint32(base.I32_extend8_s(g)*j)>>(uint(e)%32))))&255
i=f-1
if i!=0{b=b+4
f=i
continue
}
break
break
}
}else{}
return
}
func Fn30077(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var e,f,i,g,b,p,q,c,j,k,r,s int32
var l,h,t,u,n,d,o,v,w int64
e=0
l=0
if l1<=e{goto b
}
f=l0
i=l1
g=e
h=l
c:b= *_i32(a,uint32(f))
if b!=0{goto d
}
c=g
d=h
e:j=i-1
if j!=0{f=f+4
i=j
g=c
h=d
goto c
}
if 255<uint32(c){goto f
}
k=c
o=d
g:v= *_i64(a,uint32(k<<3)+uint32(_consts[256]))
return v-o
f:r= *(*int32)(unsafe.Add(a,_consts[257]))
w=m.T0[r].(func(*base.Module,int32)int64)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return w-d
b:k=e
o=l
goto g
d:if uint32(b)<=255{goto h
}
p= *(*int32)(unsafe.Add(a,_consts[257]))
u=m.T0[p].(func(*base.Module,int32)int64)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
n=u
i:c=g+b
d=n+h
goto e
h:t= *_i64(a,uint32(b<<3)+uint32(_consts[256]))
n=t
goto i
a:return 0
}
func Fn30114(m*base.Module,l0 int32)int32{b:=m.M
var e,f,g,h,j,a,k,l int32
var d,n,i,c int64
e=4432
if l0<=0{goto b
}
f=int32(int64(int32(4)<<(uint(l0)%32))+int64(e))
c:d=base.I64_extend_i32_s(f)
g=1
h=0
if d!=0{goto d
}
e:j=Fn38022(m,g*base.I32_wrap_i64(d))
b=m.M
a=j
a:if a!=0{goto f
}
g:return a
b:f=e
goto c
d:n=base.I64_div_u_s(int64(2147418112),d)
i=base.I64_extend_i32_u(g)
if 4294967295<uint64(d*i){a=h
goto a
}
if uint64(n)<uint64(i){a=h
goto a
}
goto e
f: *(*int64)(unsafe.Add(b,uint32(a)+3240))= -1
*(*int32)(unsafe.Add(b,uint32(a)+3236))=l0
k=65535
*(*uint16)(unsafe.Add(b,uint32(a)+3248))=uint16(k)
*(*int32)(unsafe.Add(b,uint32(a)+3304))=16843009
l=1
*(*uint8)(unsafe.Add(b,uint32(a)+3308))=uint8(l)
c=0
*(*int64)(unsafe.Add(b,uint32(a)+3256))=c
*(*int64)(unsafe.Add(b,uint32(a)+3264))=c
*(*int64)(unsafe.Add(b,uint32(a)+3272))=c
*(*int64)(unsafe.Add(b,uint32(a)+3280))=c
*(*int64)(unsafe.Add(b,uint32(a)+3288))=c
*(*int64)(unsafe.Add(b,uint32(a)+3296))=c
*(*int32)(unsafe.Add(b,uint32(a)))=a+3312
goto g
}
func Fn30161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,j,g int64
var h,c,i,k,b,e,l,n int32
f=0
*_i64(a,uint32(l0)+16)=f
*_i64(a,uint32(l0)+8)= -34359738368
*_i64(a,uint32(l0))=254
*_i64(a,uint32(l0)+24)=f
if l1!=0{goto c
}
d:return 1
c:d=1
h=1024
if uint32(l1)<=uint32(h){goto e
}
c=l1
f:i=0
j=base.I64_div_u_s(int64(2147418112),d)
g=base.I64_extend_i32_u(c)
if 4294967295<uint64(d*g){b=i
goto a
}
if uint64(j)<uint64(g){b=i
goto a
}
k=Fn38022(m,c*base.I32_wrap_i64(d))
a=m.M
b=k
a:if b==0{goto g
}
e= *_i32(a,uint32(l0)+20)
if e==0{goto b
}
if e==0{goto b
}
l= *_i32(a,uint32(l0+16))
base.MemoryCopy(m,b,l,e)
b:n= *_i32(a,uint32(l0)+16)
Fn38023(m,n)
a=m.M
*_i32(a,uint32(l0)+24)=c
*_i32(a,uint32(l0)+16)=b
goto d
e:c=h
goto f
g: *_i32(a,uint32(l0)+28)=1
return 0
}
func Fn30526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+424)
g= *_i32(a,uint32(b)+56)
if g==0{goto d
}
e:c= *_i32(a,uint32(l0)+316)
l= *_i32(a,uint32(l0)+432)
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b+16,b+60,c,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+60)
if uint32(p)<uint32(c){goto b
}
*_i64(a,uint32(b)+56)=0
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+428)
i= *_i32(a,uint32(h)+12)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
*_i32(a,uint32(b)+56)=1
goto e
a:return
}
func Fn30530(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+424)
g= *_i32(a,uint32(b)+56)
if g==0{goto d
}
e:c= *_i32(a,uint32(l0)+316)
l= *_i32(a,uint32(l0)+432)
n= *_i32(a,uint32(l)+8)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b+16,b+60,c,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+60)
if uint32(p)<uint32(c){goto b
}
*_i64(a,uint32(b)+56)=0
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+428)
i= *_i32(a,uint32(h)+16)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
*_i32(a,uint32(b)+56)=1
goto e
a:return
}
func Fn30534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n,o,p,q int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+424)
g= *_i32(a,uint32(b)+56)
if g==0{goto d
}
e:c= *_i32(a,uint32(l0)+316)
l= *_i32(a,uint32(l0)+432)
n= *_i32(a,uint32(l)+12)
m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b+16,b+60,c,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+60)
if uint32(p)<uint32(c){goto b
}
*_i64(a,uint32(b)+56)=0
b:q=m.G0
m.G0=q+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0)+428)
i= *_i32(a,uint32(h)+20)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
*_i32(a,uint32(b)+56)=1
goto e
a:return
}
func Fn30594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,q,h,c,i,j,k,r,b,d,l,n,o,s,e int32
var p int32
f=0
g= *_i32(a,uint32(l0)+312)
if f<g{q= *_i32(a,uint32(l3))
h=g
c=f
for{i= *_i32(a,uint32(l0)+112)
if i!=0{j=c<<2
k= *_i32(a,uint32(q+j))
r= *_i32(a,uint32(l2+j))
b=k
d=r
for{l=1
n=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b+l))=uint8(n)
*_u8(a,uint32(b))=uint8(n)
o=b+2
if uint32(o)<uint32(k+i){b=o
d=d+l
continue
}
break
break
}
s= *_i32(a,uint32(l0)+312)
e=s
}else{e=h
}
p=c+1
if p<e{h=e
c=p
continue
}
break
break
}
}else{}
return
}
func Fn30764(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,f,b,c,d,g,l,h,n,i,o,j int64
if l0==0{}else{if l1==0{}else{e=int64(*_i32(a,uint32(l0)+4))
k=int64(*_i32(a,uint32(l1)+12))
f=e*k
b=63
c=32768
d=16
g=int64(*_i32(a,uint32(l0)))
l=int64(*_i32(a,uint32(l1)+8))
h=g*l
*_i32(a,uint32(l0)+4)=base.I32_wrap_i64(int64(uint64(f+f>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(h+h>>(uint(b)%64)+c)>>(uint(d)%64)))
n=int64(*_i32(a,uint32(l1)+4))
i=e*n
o=int64(*_i32(a,uint32(l1)))
j=g*o
*_i32(a,uint32(l0))=base.I32_wrap_i64(int64(uint64(i+i>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(j+j>>(uint(b)%64)+c)>>(uint(d)%64)))
}
}
return
}
func Fn30936(m*base.Module,l0 int32){a:=m.M
var b,l,c,d int32
var e,n,i,f,g,h,o,j,p,k int64
b= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(b)+176))
if l&8!=0{e=int64(*_i32(a,uint32(l0)+56))
n=int64(*_i16(a,uint32(b)+70))
i=e*n
f=63
g=32768
h=16
c=32
d= -64
*_i32(a,uint32(l0)+60)=(base.I32_wrap_i64(int64(uint64(i+i>>(uint(f)%64)+g)>>(uint(h)%64)))+c)&d
o=int64(*_i16(a,uint32(b)+72))
j=e*o
*_i32(a,uint32(l0)+64)=(base.I32_wrap_i64(int64(uint64(j+j>>(uint(f)%64)+g)>>(uint(h)%64)))+c)&d
p=int64(*_i16(a,uint32(b)+74))
k=e*p
*_i32(a,uint32(l0)+68)=(base.I32_wrap_i64(int64(uint64(k+k>>(uint(f)%64)+g)>>(uint(h)%64)))+c)&d
}else{}
return
}
func Fn30976(m*base.Module,l0 int32){a:=m.M
var n,o,p,q,r,e,f,s,c,g,h,d,i,t,u,v int32
var j,b,k,l,w,x,y,z,A,B,C int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(q))
if r!=0{goto e
}
f:C=m.G0
m.G0=C+32
return
d:base.Wasm_trap_unreachable()
for{}
e:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+552)
s= *_i32(a,uint32(e)+96)
c= *_i32(a,uint32(s)+4)
if c==0{goto g
}
g= *_i32(a,uint32(c)+16)
if g==0{goto h
}
h=c+20
d=h
i:i= *_i32(a,uint32(d))
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(t)+8)
v=Fn37990(m,u,8657792)
a=m.M
if v==0{goto j
}
j=d+4
if uint32(j)<uint32(h+g<<2){d=j
goto i
}
b=0
b:if b==0{goto a
}
if f==0{goto a
}
k= *_i32(a,uint32(f))
if k==0{goto a
}
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if l==0{goto a
}
x= *_i32(a,uint32(l0)+40)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(l)+8)
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
a:B= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(B))=0
goto f
g:b=0
goto b
h:b=0
goto b
j:b=i
goto b
c:return
}
func Fn31101(m*base.Module,l0 int32){a:=m.M
var n,o,p,q,r,e,f,s,c,g,h,d,i,t,u,v int32
var j,b,k,l,w,x,y,z,A,B,C int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(q))
if r!=0{goto e
}
f:C=m.G0
m.G0=C+32
return
d:base.Wasm_trap_unreachable()
for{}
e:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+320)
s= *_i32(a,uint32(e)+96)
c= *_i32(a,uint32(s)+4)
if c==0{goto g
}
g= *_i32(a,uint32(c)+16)
if g==0{goto h
}
h=c+20
d=h
i:i= *_i32(a,uint32(d))
t= *_i32(a,uint32(i))
u= *_i32(a,uint32(t)+8)
v=Fn37990(m,u,8657792)
a=m.M
if v==0{goto j
}
j=d+4
if uint32(j)<uint32(h+g<<2){d=j
goto i
}
b=0
b:if b==0{goto a
}
if f==0{goto a
}
k= *_i32(a,uint32(f))
if k==0{goto a
}
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if l==0{goto a
}
x= *_i32(a,uint32(l0)+40)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(l)+8)
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
a:B= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(B))=0
goto f
g:b=0
goto b
h:b=0
goto b
j:b=i
goto b
c:return
}
func Fn31119(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var e,n,h,a,i,c,o,d,b,j,f,k,l int32
_=o
e= *(*int32)(unsafe.Add(g,uint32(l0)+16))
if e!=0{goto a
}
b:return 0
a:n= *(*int32)(unsafe.Add(g,uint32(l0)+20))
h=0
a=int32(uint32(e)>>1)
i=e
c:c= *(*int32)(unsafe.Add(g,uint32(n+a<<4)))
if c==l1{goto d
}
o=base.B2i32(uint32(c)<uint32(l1))
if uint32(c)<uint32(l1){goto e
}
d=a
f:if uint32(c)<uint32(l1){goto g
}
b=h
h:j=int32(uint32(d-b)>>1)+b
f=l1-c+a
if uint32(f)<uint32(b){goto i
}
k=f
j:if uint32(d)<=uint32(f){goto k
}
l=k
l:if uint32(b)<uint32(d){h=b
a=l
i=d
goto c
}
goto b
d:return a+1
e:d=i
goto f
g:b=a+1
goto h
i:k=j
goto j
k:l=j
goto l
}
func Fn31200(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,o,a,h,i,j,b,p,q,c,d,k,g,l,n int32
_=q
f= *(*int32)(unsafe.Add(e,uint32(l0)+16))
if f!=0{goto a
}
b:return 0
a:o= *(*int32)(unsafe.Add(e,uint32(l0)+20))
a=int32(uint32(f)>>1)
h=f
i=0
c:j=o+a<<3
b= *(*int32)(unsafe.Add(e,uint32(j)))
if b==l1{goto d
}
q=base.B2i32(uint32(l1)<uint32(b))
if uint32(l1)<uint32(b){goto e
}
c=a+1
f:if uint32(l1)<uint32(b){goto g
}
d=h
h:k=int32(uint32(c+d)>>1)
g=l1-b+a
if uint32(g)<uint32(c){goto i
}
l=g
j:if uint32(d)<=uint32(g){goto k
}
n=l
l:if uint32(c)<uint32(d){a=n
h=d
i=c
goto c
}
goto b
d:p=int32(*(*uint16)(unsafe.Add(e,uint32(j)+4)))
return(p+1)&65535
e:c=i
goto f
g:d=a
goto h
i:l=k
goto j
k:n=k
goto l
}
func Fn31600(m*base.Module,l0 int32)int32{a:=m.M
var d,b,h,e,f,q,i,c,j,k,g,l,n,r,o,p int32
d=0
b= *_i32(a,uint32(l0))
if b==d{goto b
}
h= *_i32(a,uint32(l0)+12)
if b<=0{c=d
goto a
}
e=h
f=d
c:q= *_i32(a,uint32(e))
if q!=0{c=f
goto a
}
i=f+1
if b!=i{e=e+4
f=i
goto c
}
c=b
a:j=c*28
k= *_i32(a,uint32(h+c<<2))
if k&1==0{goto d
}
p=j
e:return p
b:return 0
d:g=k
l=j
f:n=g&15
r= *_i32(a,uint32(n<<2)+uint32(_consts[258]))
o=r+l
if n==0{g=int32(uint32(g)>>4)
l=o
goto f
}
p=o
goto e
}
func Fn31621(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,o,c,g,h,p,q,i,b,r,j,d,e,k,l,s int32
var n int32
f=0
if f<l1{goto b
}
c:return
b:o= *_i32(a,uint32(l0))
if o<=l1{goto d
}
q= *_i32(a,uint32(l0)+12)
i=f
b=q
e:r= *_i32(a,uint32(b+l1<<2))
*_i32(a,uint32(b))=r
j=b+4
d=i+1
e= *_i32(a,uint32(l0))
if d<e-l1{i=d
b=j
goto e
}
k=e-d
if 0<k{goto f
}
n=e
g: *_i32(a,uint32(l0))=n-l1
goto c
d:c=0
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+8)=c
g= *_i32(a,uint32(l0)+4)
if g<=c{goto a
}
h=g<<2
if h==0{goto a
}
p= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,p,int32(0),h)
a:return
f:l=k<<2
if l!=0{goto h
}
i:s= *_i32(a,uint32(l0))
n=s
goto g
h:base.MemoryFill(m,j,int32(0),l)
goto i
}
func Fn31681(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c,f,b float64
var g,h,i,j,k,l,n,o,p,d,e,q,r,s int32
c=float64(0)
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l1))
if 0<j{b=c
goto a
}
k=int32(*_u8(a,uint32(l0)+140))
if k&1==0{goto c
}
d:f= *_f64(a,uint32(l0)+128)
b=f
a:s=m.G0
m.G0=s+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+124)
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
p= *_i32(a,uint32(l1))
if 0<p{b=c
goto a
}
d=int32(*_u8(a,uint32(l0)+140))
if d&20==4{goto f
}
e= -12
g:q=e&d|1
*_u8(a,uint32(l0)+140)=uint8(q)
r= *_i32(a,uint32(l1))
if 0<r{b=c
goto a
}
goto d
e:return float64(0)
f:e= -10
goto g
}
func Fn31806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{b:=m.M
var o,p,q,c,d,e,f,g,h,i,r,s,t,u,v int32
var j,a,k,w,l,x,n int64
o=m.G0
p=m.G4
if o-p<65536{base.Wasm_trap_unreachable()
for{}
}else{q=m.G0
m.G0=q-32
if 0<=l2{c=13
d=base.I32_div_u_s(l2,c)
i=l2-d*c
j=base.I64_extend_i32_u(d)
}else{e= -1
f=l2^e
g=13
h=base.I32_div_u_s(f,g)
i=h*g-f+12
j=base.I64_extend_i32_s(h^e)
}
a=j+base.I64_extend_i32_s(l1)
r= *(*int32)(unsafe.Add(b,uint32(l0)))
s= *(*int32)(unsafe.Add(b,uint32(r)+228))
t=m.T0[s].(func(*base.Module,int32)int32)(m,l0)
b=m.M
u=m.ExcPending
if u!=0{return 0
}
k=4
if 0<=a{w=base.I64_div_s(a,k)
n=w
}else{l=1
x=base.I64_div_s(a+l,k)
n=x-l
}
v=m.G0
m.G0=v+32
return base.I64_extend_i32_u(i*30)+a*365+base.I64_extend_i32_s(t)+n-1
}
}
func Fn31849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,f,l,n,o,p,q,d,r,s,t,u int32
var v,e,w,x,y,z,A,B,C,b,g,D int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0==l1{goto d
}
k= *_i32(a,uint32(l0))
f=4
l= *_i32(a,uint32(k-f))
n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o-f))
q= *_i32(a,uint32(p)+4)
if base.B2i32(n==q)==0{b=c
goto a
}
d= *_i32(a,uint32(l0)+76)
if d==0{b=c
goto a
}
r= *_i32(a,uint32(l1)+76)
s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s)+20)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,d,r)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+80)
if e==0{b=c
goto a
}
w= *_i32(a,uint32(l1)+80)
x= *_i32(a,uint32(e))
y= *_i32(a,uint32(x)+12)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,e,w)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{b=c
goto a
}
B= *_i32(a,uint32(l0)+88)
C= *_i32(a,uint32(l1)+88)
b=base.B2i32(B==C)
a:g=b
e:D=m.G0
m.G0=D+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:g=1
goto e
b:return 0
}
func Fn31870(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,d,j,e,f,k,l,n,o,p,q,r,s int32
var c int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
d= *_i32(a,uint32(l0)+76)
if d!=0{goto d
}
*_i32(a,uint32(b)+12)=0
e:f=0
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+112)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{c=f
goto b
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+112)
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=base.B2i32(r!=0)
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:j=int32(*_u8(a,uint32(d)+140))
e=0
*_i32(a,uint32(b)+12)=e
if int32(uint32(j)>>4)&1!=0{goto e
}
c=e
goto b
a:return 0
}
func Fn31901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,g,o,h,i,p,j,e,q,f,k,r,l,s,t int32
var n,u,d int32
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0))
g=int32(*_u16(a,uint32(c)+4))
if g&1!=0{o=int32(*_u16(a,uint32(b)+4))
d=o
}else{h=0
i=int32(*_u16(a,uint32(b)+4))
if i&1!=0{d=h
}else{p= *_i32(a,uint32(c)+8)
j=base.I32_extend16_s(g)
if j<0{e=p
}else{e=j>>5
}
q= *_i32(a,uint32(b)+8)
f=base.I32_extend16_s(i)
if f<0{k=q
}else{k=f>>5
}
if e!=k{d=h
}else{r= *_i32(a,uint32(b)+16)
if f&2!=0{l=b+6
}else{l=r
}
s= *_i32(a,uint32(c)+16)
t=int32(*_u16(a,uint32(c)+4))
if t&2!=0{n=c+6
}else{n=s
}
u=Fn37983(m,n,l,e<<1)
a=m.M
d=base.B2i32(base.B2i32(u==0)!=0)
}
}
}
return d&1
}
func Fn32007(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,e,f,c,l,n,o,g,d,p,q,r,h int32
var s int32
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
m.G0=k-32
*_i32(a,uint32(l0))=25840664
b=0
b:e=l0+b
f=e+4
c= *_i32(a,uint32(f))
if c!=0{goto c
}
d:g=e+8
d= *_i32(a,uint32(g))
if d!=0{goto e
}
f:h=b+8
if h!=208{b=h
goto b
}
s=m.G0
m.G0=s+32
return l0
a:base.Wasm_trap_unreachable()
for{}
c:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(f))=0
goto d
}
g:return 0
e:p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
*_i32(a,uint32(g))=0
goto f
}
func Fn32108(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,d,j,e,k,l,n,b,f,h,o,p,q,g,r int32
var s int32
if l1==0{}else{i= *_i32(a,uint32(l0)+16)
if 0<i{}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(c)+4)
if d<=0{}else{j= *_i32(a,uint32(c)+16)
e=d-1
k= *_i32(a,uint32(j+e<<2))
if e<0{}else{l= *_i32(a,uint32(c)+4)
if l<=e{}else{n= *_i32(a,uint32(c)+16)
*_i32(a,uint32(n+e<<2))=k+l1
}
}
b=d-2
f= *_i32(a,uint32(l0)+12)
h=0
if d==1{g=h
}else{o= *_i32(a,uint32(f)+4)
if o<=b{g=h
}else{p= *_i32(a,uint32(f)+16)
q= *_i32(a,uint32(p+b<<2))
g=q
}
}
if b<0{}else{r= *_i32(a,uint32(f)+4)
if r<=b{}else{s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(s+b<<2))=l1+g
}
}
}
}
}
return
}
func Fn32244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,o,p,q,b,r,s,t,g,u,h,e,v,i,j,w int32
var x,c,k,l,y,n,z,A,B,d int32
f=0
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l3))
if 0<r{d=f
goto a
}
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+228)
g=m.T0[t].(func(*base.Module,int32)int32)(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
h=0
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
e= *(*int32)(unsafe.Add(a,_consts[259]))
v= *_i32(a,uint32(l3))
if v<=h{goto f
}
c:y= *_i32(a,uint32(l3))
if 0<y{d=f
goto a
}
n=1
z= *_i32(a,uint32(b))
if l1!=z{d=n
goto a
}
A= *_i32(a,uint32(b)+4)
if l2!=A-1{d=n
goto a
}
B= *_i32(a,uint32(b)+8)
d=B
a:m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
e:return 0
f:i= *_i32(a,uint32(e)+8)
if g<i{goto b
}
j=g-i
w= *_i32(a,uint32(e)+4)
if w<=j{goto b
}
x= *_i32(a,uint32(e))
c= *_i32(a,uint32(x+j<<2))
if c==0{goto b
}
k=255
*_i32(a,uint32(b)+8)=c&k
*_i32(a,uint32(b)+4)=int32(uint32(c)>>8)&k
if c== -2147483391{goto g
}
l=c>>16
h: *_i32(a,uint32(b))=l
goto c
b: *_i32(a,uint32(l3))=1
goto c
g:l= -1
goto h
}
func Fn32268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,d,i,j,c,k,l,n,o,p,e,q,f,g,r int32
_,_=j,n
b=Fn34278(m,284)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b))=25842336
j=Fn32068(m,b+4)
a=m.M
c=0
*_i32(a,uint32(b)+280)=c
*_u8(a,uint32(b)+148)=uint8(c)
*_i32(a,uint32(b)+144)=8
*_i32(a,uint32(b)+140)=b+152
*_u8(a,uint32(b)+136)=uint8(c)
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b))=25849244
k= *_i32(a,uint32(l2))
if 0<k{goto b
}
l= *_i32(a,uint32(b)+132)
n=Fn32077(m,b+4,l,l1,49,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
e=0
q= *_i32(a,uint32(l1)+8)
f=int32(*_i16(a,uint32(l1)+4))
if f<e{goto d
}
g=f>>5
e:Fn32096(m,p,4099,e,-1,g,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:return l0
a:return 0
c:d=0
*_i32(a,uint32(l0))=d
i= *_i32(a,uint32(l2))
if d<i{goto b
}
*_i32(a,uint32(l2))=7
return l0
d:g=q
goto e
}
func Fn32433(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,c,h,e,f,i,j,k int32
var l int64
d=l1
g=int32(*_u8(a,uint32(l0)+56))
if g!=1{l= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=base.I64_extend_i32_s(d)|l&-16
return
}
b= *_i32(a,uint32(l0)+52)
if b<=0{goto a
}
b:j=1
*_u8(a,uint32(l0)+56)=uint8(j)
k= *_i32(a,uint32(l0)+48)
*_u8(a,uint32(k))=uint8(d)
return
a:c=Fn34278(m,2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
e= *_i32(a,uint32(l0)+48)
if b!=0{goto d
}
e:f=1-b
if f!=0{goto f
}
g:Fn34280(m,e)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+52)=2
*_i32(a,uint32(l0)+48)=c
goto b
}
c:return
d:base.MemoryCopy(m,c,e,b)
goto e
f:base.MemoryFill(m,b+c,int32(0),f)
goto g
}
func Fn32543(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,o,p,h,g,q,i,r,s,t,j,c,e,u int32
var v,w,x,y,d,f,k,z int32
_,_=o,s
l=m.G0
b=l-16
m.G0=b
n=int32(*_u8(a,uint32(l1)+84))
if n&1==0{goto f
}
h=0
*_i32(a,uint32(b)+12)=h
g=l1+16
q= *_i32(a,uint32(l1)+24)
i=Fn35199(m,g,q,h,b+12,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if i==g{goto g
}
*_i32(a,uint32(b)+8)=i
j=8
c= *_i32(a,uint32(b)+12)
*_u16(a,uint32(l0)+4)=uint16(j)
*_i32(a,uint32(l0))=26254004
e= *_i32(a,uint32(b+j))
if e==0{goto h
}
if c< -1{goto a
}
if 0&base.B2i32(c== -1)!=0{goto a
}
if c== -1{goto i
}
v=int32(*_u16(a,uint32(e+c<<1)))
if v!=0{goto a
}
d=c
f=8
c:if d<=1023{goto j
}
*_i32(a,uint32(l0)+8)=d
k=f| -32
k: *_i32(a,uint32(l0)+16)=e
*_u16(a,uint32(l0)+4)=uint16(k)
*_i32(a,uint32(l0)+12)=d+1
d:z= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=z
e:m.G0=b+16
return
f:o=Fn35514(m,l0,l1+80)
a=m.M
p=m.ExcPending
if p==0{goto e
}
b:return
g:s=Fn35508(m,l0,g,3)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto e
h:u=2
*_u16(a,uint32(l0)+4)=uint16(u)
goto d
i:if c!= -1{d=c
f=8
goto c
}
x=Fn35766(m,e)
a=m.M
y=int32(*_u16(a,uint32(l0)+4))
d=x
f=y
goto c
a:w=1
*_u16(a,uint32(l0)+4)=uint16(w)
*_i64(a,uint32(l0)+12)=0
goto d
j:k=f&31|d<<5
goto k
}
func Fn32574(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,d,p,q,r,e int32
var s,t,u,v int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25857312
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
b:v=m.G0
m.G0=v+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k==0{goto e
}
a:return 0
f:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto g
h:p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto i
j:s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn32630(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,d,b,c int32
_=f
e=0
*_u8(a,uint32(l0)+12)=uint8(e)
*_i32(a,uint32(l0)+8)=25858472
*_i32(a,uint32(l0)+4)=25858428
*_i32(a,uint32(l0))=25858376
f=Fn31830(m,l0+44)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
d=0
*_i32(a,uint32(l0)+116)=d
*_i32(a,uint32(l0)+68)=40
*_i32(a,uint32(l0)+64)=l0+73
b=2
*_u16(a,uint32(l0)+268)=uint16(b)
c=26254004
*_i32(a,uint32(l0)+264)=c
*_u16(a,uint32(l0)+188)=uint16(b)
*_i32(a,uint32(l0)+184)=c
*_u16(a,uint32(l0)+124)=uint16(b)
*_i32(a,uint32(l0)+120)=c
*_u16(a,uint32(l0)+72)=uint16(d)
return l0
}
func Fn32695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,c,j,k,b,l,n,d,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,e,D,g,E,f,F,G,H int32
var I,J,K,L,N,O int32
_,_=v,N
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+12)
c=h+i-1
j= *_i32(a,uint32(l2))
k= *_i32(a,uint32(j)+8)
b=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l2,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
d=n-16
m.G0=d
o= *_i32(a,uint32(l1)+12)
if o==0{goto c
}
p= *_i32(a,uint32(l1)+8)
q=Fn34595(m,p,b,l1+8)
a=m.M
r= *_i32(a,uint32(l1)+32)
s=Fn34595(m,r,b,l1+32)
a=m.M
if(q|s)&255!=0{goto c
}
t= *_i32(a,uint32(l1)+8)
u= *_i32(a,uint32(l1)+12)
v=Fn34595(m,t,u,d+12)
a=m.M
c:m.G0=d+16
Fn32696(m,l0,l1,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1)+12)
if x==0{goto d
}
y= *_i32(a,uint32(l3))
if 0<y{goto e
}
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+12)
if z+A-1==b+c{goto f
}
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B)+8)
e=m.T0[C].(func(*base.Module,int32,int32)int32)(m,l2,c+1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==e{goto g
}
g=e-b
E=m.G0
f=E-16
m.G0=f
F= *_i32(a,uint32(l1)+12)
if F==0{goto b
}
G= *_i32(a,uint32(l1)+8)
H=Fn34595(m,G,g,l1+8)
a=m.M
I= *_i32(a,uint32(l1)+32)
J=Fn34595(m,I,g,l1+32)
a=m.M
if(H|J)&255!=0{goto b
}
K= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(l1)+12)
N=Fn34595(m,K,L,f+12)
a=m.M
b:m.G0=f+16
Fn32696(m,l0,l1,l3)
a=m.M
O=m.ExcPending
if O==0{return e
}
a:return 0
d:return b
e:return b
f:return b
g:return b
goto b
}
func Fn32916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,b int32
c=0
if l0==l1{return 1
}
e= *_i32(a,uint32(l0))
d=4
f= *_i32(a,uint32(e-d))
g= *_i32(a,uint32(f)+4)
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h-d))
j= *_i32(a,uint32(i)+4)
if g!=j{b=c
}else{k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+4)
if k!=l{b=c
}else{n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l1)+8)
if n!=o{b=c
}else{p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l1)+12)
if p!=q{b=c
}else{r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l1)+16)
if r!=s{b=c
}else{t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l1)+20)
if t!=u{b=c
}else{v= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(l1)+24)
if v!=w{b=c
}else{x= *_i32(a,uint32(l0)+28)
y= *_i32(a,uint32(l1)+28)
b=base.B2i32(x==y)
}
}
}
}
}
}
}
return b
}
func Fn32980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,k,l,e,n,o,p,q,r,s,t,u,f,v int32
var g,d,w,x,y,z,b,h,A int32
c=0
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0))
e=4
n= *_i32(a,uint32(l-e))
o= *_i32(a,uint32(n)+4)
p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(p-e))
r= *_i32(a,uint32(q)+4)
if o!=r{b=c
goto a
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l1)+4)
if s!=t{b=c
goto a
}
u= *_i32(a,uint32(l0)+8)
f=0
v= *_i32(a,uint32(l1)+8)
if base.B2i32(u==f)==base.B2i32(v!=f){b=c
goto a
}
g= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l0)+12)
if d==0{goto c
}
w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+12)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
b=y
a:h=b
e:A=m.G0
m.G0=A+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:h=base.B2i32(g==0)
goto e
d:return 0
}
func Fn33409(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,c int32
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+28)
if d==e{c= -1
goto a
}
f=d+2
*_i32(a,uint32(l0)+24)=f
b=int32(*_u16(a,uint32(d)))
if e!=0{goto b
}
if b!=0{goto b
}
*_i32(a,uint32(l0)+24)=0
return-1
a:return c
b:if b&64512!=55296{c=b
goto a
}
if e==f{c=b
goto a
}
g=int32(*_u16(a,uint32(f)))
if g&64512!=56320{c=b
goto a
}
*_i32(a,uint32(l0)+24)=d+4
c=b<<10+g-56613888
goto a
}
func Fn33529(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o int32
c=m.G0
d=m.G4
if c-d<65536{goto e
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2))
if f<=0{goto f
}
b:g= *_i32(a,uint32(l2))
if 0<g{goto a
}
if 2<uint32(l1-258){goto a
}
h= *_i32(a,uint32(l0)+356)
if h!=0{goto a
}
*_i32(a,uint32(l2))=0
b=Fn34212(m,l0+284,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_i32(a,uint32(l0)+356)=b
j= *_i32(a,uint32(l2))
if j<=0{goto a
}
if b!=0{goto g
}
d: *_i32(a,uint32(l0)+356)=0
a:o=m.G0
m.G0=o+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if l1&-256!=256{*_i32(a,uint32(l2))=1
goto b
}
*_i32(a,uint32(l0)+88)=l1
goto b
c:return
g:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto d
goto d
}
func Fn33658(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,b,d,c,j,k,l,n,e,o,p,q int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25886316
Fn35368(m,28249056)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
d= *_i32(a,uint32(b)+4)
if d<=1{goto d
}
*_i32(a,uint32(b)+4)=d-1
b:p= *(*int32)(unsafe.Add(a,_consts[260]))
Fn37808(m,p)
a=m.M
q=m.G0
m.G0=q+32
return l0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c= *_i32(a,uint32(b))
if c!=0{goto e
}
e=b
f:Fn34280(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+4)
e=n
goto f
}
func Fn33659(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,b,d,c,j,k,l,n,e,o,p,q,r int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25886316
Fn35368(m,28249056)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
d= *_i32(a,uint32(b)+4)
if d<=1{goto d
}
*_i32(a,uint32(b)+4)=d-1
b:p= *(*int32)(unsafe.Add(a,_consts[260]))
Fn37808(m,p)
a=m.M
Fn33742(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:c= *_i32(a,uint32(b))
if c!=0{goto e
}
e=b
f:Fn34280(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+4)
e=n
goto f
}
func Fn33712(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32)int32{a:=m.M
var b,j,k,c,e,l,n,o,d,f,p,q,r,s,t,g int32
var u,h,i,v,w int32
var x,y float64
_=v
b=Fn34199(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto b
}
k= *_i32(a,uint32(b)+4)
if k<=0{goto b
}
c=0
d:e=0
if c<e{d=e
goto c
}
l= *_i32(a,uint32(b)+4)
if l<=c{d=e
goto c
}
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n+c<<2))
d=o
c:x= *_f64(a,uint32(d)+8)
if base.F64_ge(l2,x)!=0{goto e
}
f:f=c+1
p= *_i32(a,uint32(b)+4)
if f<p{c=f
goto d
}
b:Fn35503(m,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g:return l3
h:r= *_i32(a,uint32(d))
s=int32(*_u8(a,uint32(l3)+4))
if s&1!=0{goto i
}
j:g=0
u= *_i32(a,uint32(l3)+8)
h=int32(*_i16(a,uint32(l3)+4))
if h<g{goto k
}
i=h>>5
l:v=Fn35518(m,l3,g,i,r,0,-1)
a=m.M
w=m.ExcPending
if w==0{goto g
}
a:return 0
e:y= *_f64(a,uint32(d)+16)
if base.F64_gt(y,l2)!=0{goto h
}
goto f
i:t=2
*_u16(a,uint32(l3)+4)=uint16(t)
goto j
k:i=u
goto l
}
func Fn33966(m*base.Module,l0 int32){a:=m.M
var e,b,f,d,g,c,h,i,j int32
Fn33793(m,5,22007)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=Fn34278(m,56)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
*_i32(a,uint32(l0))=7
*(*int32)(unsafe.Add(a,_consts[261]))=0
return
a:return
b:d=0
*_i32(a,uint32(b))=d
g= *_i32(a,uint32(l0))
if d<g{goto c
}
c=b+4
Fn35243(m,c,20619,20620,0,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
if!(0<i){*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=20621
}
c: *(*int32)(unsafe.Add(a,_consts[261]))=b
j= *_i32(a,uint32(b))
*_i32(a,uint32(j)+20)=20621
return
}
func Fn33980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,k,l,c,b,n,o,p,q,d,g,r,h,s,t int32
var u,v,w,i,x,y,z int32
var e int64
_,_=o,y
f=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
c=l-160
m.G0=c
b=c+8
e=0
*_i64(a,uint32(b)+24)=e
n=0
*_u8(a,uint32(b)+20)=uint8(n)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=c+60
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
o=Fn35438(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+80)
if 0<q{goto d
}
b:y=Fn35414(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.G0=c+160
return l1
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d=f
g=f
e:r= *_i32(a,uint32(l0)+76)
h= *_i32(a,uint32(r+d))
s= *_i32(a,uint32(h))
t= *_i32(a,uint32(s)+64)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,h,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn35434(m,l1,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=g+1
x= *_i32(a,uint32(l0)+80)
if i<x{d=d+4
g=i
goto e
}
goto b
goto b
}
func Fn34028(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,i,b,c,f,j,k,l,n,o,d,p,q,r int32
var s,t,u int32
_=t
e=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i+ -64
m.G0=b
c= *_i32(a,uint32(l0)+84)
if c<0{d=e
goto b
}
f= *_i32(a,uint32(l0)+88)
if c==f{d=e
goto b
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+20)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,l1,c,f,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(l0)+84)
d=n-o
b:p=2
*_u16(a,uint32(b)+4)=uint16(p)
*_i32(a,uint32(b))=26254004
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+16)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2,l3,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=b- -64
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,i,b,c,f,j,k,l,n,o,d,p,q,r int32
var s,t,u int32
_=t
e=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i+ -64
m.G0=b
c= *_i32(a,uint32(l0)+76)
if c<0{d=e
goto b
}
f= *_i32(a,uint32(l0)+80)
if c==f{d=e
goto b
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+20)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,l1,c,f,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+80)
o= *_i32(a,uint32(l0)+76)
d=n-o
b:p=2
*_u16(a,uint32(b)+4)=uint16(p)
*_i32(a,uint32(b))=26254004
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+16)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2,l3,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn35521(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=b- -64
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34164(m*base.Module,l0 int32)int32{a:=m.M
var h,b,d,i,c,j,e,k,l,n,f,g,o,p int32
_=k
h=m.G0
b=h-16
m.G0=b
d=Fn34278(m,148)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto b
}
c=Fn34168(m,d,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c))=25894216
e=80
k=Fn35514(m,c+e,l0+e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(c)+144)=n
f=0
*_i32(a,uint32(b)+12)=f
g=Fn35242(m,20423,20424,f,7,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+76)=g
p= *_i32(a,uint32(b)+12)
if!(0<p){*_i32(a,uint32(g)+20)=22208
}
b:m.G0=b+16
return d
a:return 0
}
func Fn34265(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,d,c,e,j,k int32
f=int32(*_u8(a,uint32(l0)+8))
if f!=0{goto b
}
c:b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=b
i=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l0)+8)=uint8(i)
d= *_i32(a,uint32(l1))
c=l1+9
if d==c{goto d
}
*_i32(a,uint32(l0))=d
j=0
*_u8(a,uint32(l1)+8)=uint8(j)
*_i32(a,uint32(l1)+4)=40
*_i32(a,uint32(l1))=c
a:k= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=k
*_i32(a,uint32(l1)+52)=0
return
b:g= *_i32(a,uint32(l0))
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
d:e=l0+9
*_i32(a,uint32(l0))=e
if b==0{goto a
}
base.MemoryCopy(m,e,c,b)
goto a
}
func Fn34301(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,d,e,j,k,l,f,n,c,o,p,q,r int32
var s,t int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0))=25895844
b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(b)+12)
e=1
*_i32(a,uint32(b)+12)=d-e
if d<=e{goto d
}
e: *_i32(a,uint32(l0)+112)=0
f= *_i32(a,uint32(l0)+120)
if f!=0{goto f
}
g:c= *_i32(a,uint32(l0)+116)
if c!=0{goto h
}
b:r=Fn34215(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return r
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return 0
f:Fn35801(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn34302(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,d,e,j,k,l,f,n,c,o,p,q,r int32
var s,t,u int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
*_i32(a,uint32(l0))=25895844
b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(b)+12)
e=1
*_i32(a,uint32(b)+12)=d-e
if d<=e{goto d
}
e: *_i32(a,uint32(l0)+112)=0
f= *_i32(a,uint32(l0)+120)
if f!=0{goto f
}
g:c= *_i32(a,uint32(l0)+116)
if c!=0{goto h
}
b:r=Fn34215(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn33742(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l==0{goto e
}
a:return
f:Fn35801(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn34369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,l,b,n,d,o,p,e,f,g,h,q,r,s,t,u int32
var v,i,w,j,k,x,y,z int32
_=x
c=0
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
n= *_i32(a,uint32(l0))
d=l0+4
o=int32(*_u8(a,uint32(d)+4))
switch o{case 0:g=9844351
goto b
case 1:goto d
case 2:goto e
default:}
base.Wasm_trap_unreachable()
for{}
c:q=Fn34460(m,n,h,l1,l2,l3,b+8,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+12)
if s<=0{goto f
}
Fn35503(m,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g:m.G0=b+16
return
b:h=g
goto c
d:g=l0+23
goto b
e:p= *_i32(a,uint32(d)+28)
e= *_i32(a,uint32(p)+4)
if e!=0{goto h
}
f=9844351
i:h=f
goto c
h:f=e
goto i
a:return
f:t= *_i32(a,uint32(b)+8)
u=int32(*_u8(a,uint32(l4)+4))
if u&1!=0{goto j
}
k:i=0
w= *_i32(a,uint32(l4)+8)
j=int32(*_i16(a,uint32(l4)+4))
if j<i{goto l
}
k=j>>5
m:x=Fn35518(m,l4,i,k,q,0,t)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
j:v=2
*_u16(a,uint32(l4)+4)=uint16(v)
goto k
l:k=w
goto m
}
func Fn34436(m*base.Module,l0 int32){a:=m.M
var j,b,k,l,n,o,f,c,g,h,p,d,q,r,s,t int32
var e,i,u,v,w int32
Fn35245(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+52)
if b!=0{goto c
}
d:f= *_i32(a,uint32(l0)+56)
if 0<f{goto e
}
f:u=int32(*_u8(a,uint32(l0)+68))
if u!=0{goto g
}
b:return
a:return
c:k=int32(*_u8(a,uint32(b)+8))
if k!=0{goto h
}
i:Fn33742(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
h:l= *_i32(a,uint32(b))
Fn34280(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto i
e:c=0
g=f
h=0
j:p= *_i32(a,uint32(l0)+60)
d= *_i32(a,uint32(p+c))
if d!=0{goto k
}
e=g
l:i=h+1
if i<e{c=c+4
g=e
h=i
goto j
}
goto f
k:q= *_i32(a,uint32(d))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32))(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+56)
e=t
goto l
g:v= *_i32(a,uint32(l0)+60)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn34499(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,i,j,k,l,n,o,p,d,e,f,q,b int32
c=0
g= *_i32(a,uint32(l0))
if c<g{b=c
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[262]))
if h==2{goto c
}
i=Fn35370(m,28250084)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto c
}
k=Fn34495(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[264]))=k
Fn34999(m,15,22369)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[263]))=o
Fn35371(m,28250084)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d:e=0
f= *(*int32)(unsafe.Add(a,_consts[264]))
if f==e{b=e
goto b
}
q= *_i32(a,uint32(f))
b=q
b:return b
c:d= *(*int32)(unsafe.Add(a,_consts[263]))
if d<=0{goto d
}
*_i32(a,uint32(l0))=d
goto d
a:return 0
}
func Fn34607(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
_,_,_,_,_=i,k,n,p,r
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25983160
b= *_i32(a,uint32(l0)+764)
if b!=0{goto c
}
d:i=Fn35414(m,l0+612)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35414(m,l0+460)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35414(m,l0+308)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35414(m,l0+156)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=25983124
r=Fn35414(m,l0+4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn33742(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=m.G0
m.G0=u+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn34777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,c,r,d,e int32
var s,t,u int32
_=s
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-16
m.G0=b
i=int32(*_u8(a,uint32(l0)+204))
if i&1==0{goto c
}
Fn35503(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d:m.G0=b+16
return l1
b:base.Wasm_trap_unreachable()
for{}
c:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+36)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*(*uint16)(unsafe.Add(a,_consts[265])))
*_u16(a,uint32(b)+14)=uint16(o)
p=Fn35502(m,l,b+14,0,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=0
r= *_i32(a,uint32(l0)+208)
d=int32(*_i16(a,uint32(l0)+204))
if d<c{goto e
}
e=d>>5
f:s=Fn35560(m,p,l0+200,c,e)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return 0
e:e=r
goto f
}
func Fn34786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,p,c,q,r,s int32
var t,u,v,w,x,y,z,A,d int32
_,_=t,z
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+24)
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto c
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+40)
o=m.T0[n].(func(*base.Module,int32)int32)(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=Fn34399(m,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r)+48)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+28)
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,o,l2,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34397(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=x
d:m.G0=b+48
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:d=0
goto d
}
func Fn34993(m*base.Module,l0 int32)int32{a:=m.M
var d,f,g,e,h,b,i,c int32
d= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+16)
if f<=d{c=65535
}else{g=1
e=d+g
*_i32(a,uint32(l0)+8)=e
h= *_i32(a,uint32(l0)+20)
b=int32(*_u16(a,uint32(h+d<<(uint(g)%32))))
if b&64512!=55296{c=b
}else{if f==e{c=b
}else{i=int32(*_u16(a,uint32(h+e<<1)))
if i&64512!=56320{c=b
}else{*_i32(a,uint32(l0)+8)=d+2
c=b<<10+i-56613888
}
}
}
}
return c
}
func Fn35184(m*base.Module,l0 int32,l1 int32){b:=m.M
var j,d,k,e,a,q,l,f,c,g,n,h,r,o,i,s int32
var p int32
j=l1
d=l0+76
k=int32(*(*int8)(unsafe.Add(b,uint32(l0)+75)))
e=k
for{if e<=0{a=7
}else{a=e-1
}
q=int32(*(*uint8)(unsafe.Add(b,uint32(d+a))))
if q!=j&255{e=a
continue
}
break
break
}
l=a+1
if l!=8{f=l
}else{f=0
}
if k!=f{g=f
h=a
c=g
n=h
for{r=int32(*(*uint8)(unsafe.Add(b,uint32(d+c))))
*(*uint8)(unsafe.Add(b,uint32(n+d)))=uint8(r)
o=c+1
if o!=8{i=o
}else{i=0
}
s=int32(*(*int8)(unsafe.Add(b,uint32(l0)+75)))
if i!=s{g=i
h=c
c=g
n=h
continue
}
break
break
}
p=c
}else{p=a
}
*(*uint8)(unsafe.Add(b,uint32(p+d)))=uint8(j)
return
}
func Fn35205(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,n,d,o,p,e,f,g,h,i,j,k,l int32
_=n
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l1)+8)
n=base.B2i32(b<c)
if b<c{goto c
}
d=c
d:if d<=0{goto a
}
o= *_i32(a,uint32(l1)+4)
p= *_i32(a,uint32(l0)+4)
e=p
f=o
g=d
e:h=int32(*_u16(a,uint32(e)))
i=int32(*_u16(a,uint32(f)))
if uint32(h)<uint32(i){l= -1
goto b
}
if uint32(h)<=uint32(i){goto f
}
return 1
b:return l
a:if b<c{goto g
}
l=base.B2i32(c<b)
goto b
c:d=b
goto d
f:j=2
k=g-1
if k==0{goto a
}
e=e+j
f=f+j
g=k
goto e
g:return-1
}
func Fn35822(m*base.Module,l0 int32)int64{a:=m.M
var g,b,h,c,d,i int64
var j,k,p,l,e,n,o,q,f,r int32
g= *_i64(a,uint32(l0)+80)
if g<0{j= *_i32(a,uint32(l0)+60)
b= *_i64(a,uint32(l0)+16)
k=base.I32_wrap_i64(b)
p=int32(*_u16(a,uint32(j+k<<1)))
if p!=0{l=base.I32_wrap_i64(b)
h=b
e=l<<1+j+2
n=l
for{o=n+1
c=h+1
q=int32(*_u16(a,uint32(e)))
if q!=0{h=c
e=e+2
n=o
continue
}
break
break
}
*_i64(a,uint32(l0)+16)=c
d=c
f=o
}else{d=b
f=k
}
*_i32(a,uint32(l0)+44)=f
*_i64(a,uint32(l0)+80)=d
*_i32(a,uint32(l0)+28)=f
r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=r& -3
i=d
}else{i=g
}
return i
}
func Fn35884(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,p,e,f,g,b,q,h,i,r,j,k,s,l,n int32
var o,t int32
if l1<0{goto a
}
c= *_i32(a,uint32(l0)+4)
if c<=l1{goto a
}
d=l1<<2
p= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(d+p))
f=c-1
if uint32(l1)<uint32(f){goto b
}
n=f
c: *_i32(a,uint32(l0)+4)=n
if e==0{goto a
}
o= *_i32(a,uint32(l0)+16)
if o==0{goto a
}
m.T0[o].(func(*base.Module,int32))(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
a:return
b:g=l1
b=d
e:q= *_i32(a,uint32(l0)+12)
h=q+b
i=4
r= *_i32(a,uint32(h+i))
*_i32(a,uint32(h))=r
j=1
k=g+j
s= *_i32(a,uint32(l0)+4)
l=s-j
if k<l{g=k
b=b+i
goto e
}
n=l
goto c
d:return
}
func Fn35956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,b,h,d,i,j,k int32
if l0!=0{goto b
}
Fn37790(m,9260851,9118395,34,8399015)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260606,9118395,36,8399015)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560263,9118395,35,8399015)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0))
f=int32(*_u16(a,uint32(e)+48))
if f!=2{goto d
}
if l1==0{goto c
}
g= *_i32(a,uint32(l1)+4)
if g!=100{goto e
}
d=l1
f:return d
e:c=l1
g:b= *_i32(a,uint32(c)+12)
if b==0{goto h
}
h= *_i32(a,uint32(b)+4)
if h!=100{c=b
goto g
}
d=b
goto f
h:return 0
a:return 0
}
func Fn36051(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,b,c,i,d,g,h,a int32
f= -1
if l0==0{a=f
goto a
}
if l1==0{a=f
goto a
}
b=1
c=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if uint32((c-127)&255)<162{a=b
goto a
}
switch c-58{case 0,2:a=b
goto a
default:}
i=int32(*(*uint8)(unsafe.Add(e,uint32(l0+l1-1))))
if 93<uint32((i-33)&255){a=b
goto a
}
d=l0+1
g=c
b:if uint32((g-32)&255)<95{goto c
}
a=1
a:return a
c:h=int32(*(*uint8)(unsafe.Add(e,uint32(d))))
if h!=0{d=d+1
g=h
goto b
}
a=0
goto a
}
func Fn36096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,l,n,b,o,g,f,h,i,c,j,d,p,q,r,k int32
e=0
if l0==e{goto a
}
if l1==0{goto b
}
b=e
c:o=int32(*_u8(a,uint32(l0+b)))
if o==0{f=b
goto d
}
g=b+1
if l1!=g{b=g
goto c
}
f=l1
d:h=0
i=f+1
if i==h{k=h
goto e
}
c=f
j=i
f:d=Fn38022(m,j)
a=m.M
if d==0{goto g
}
if c!=0{goto h
}
i:r=0
*_u8(a,uint32(d+c))=uint8(r)
k=d
e:return k
a:l=Fn36077(m)
a=m.M
n=m.ExcPending
if n==0{*_i32(a,uint32(l))=1
return 0
}
j:return 0
b:c=e
j=1
goto f
g:p=Fn36077(m)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
*_i32(a,uint32(p))=2
return 0
h:base.MemoryCopy(m,d,l0,c)
goto i
}
func Fn36131(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var e,g,h,i,a,j,b,k,l,n,o,f,c,p int32
e=0
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
if uint32(l2)<=uint32(l1){c=e
goto a
}
a=l1
e:j= *(*int32)(unsafe.Add(d,uint32(l0)+20))
b=m.T0[j].(func(*base.Module,int32,int32)int32)(m,a,l2)
d=m.M
k=m.ExcPending
if k!=0{goto b
}
if uint32(b&-33-65)<26{goto c
}
if base.B2i32(b!=95)&base.B2i32(9<uint32(b-48))!=0{c=e
goto a
}
if l1!=a{goto c
}
if uint32(b)<58{c=e
goto a
}
c:l= *(*int32)(unsafe.Add(d,uint32(l0)))
n=m.T0[l].(func(*base.Module,int32)int32)(m,a)
d=m.M
o=m.ExcPending
if o!=0{goto b
}
f=n+a
if uint32(f)<uint32(l2){a=f
goto e
}
c=1
a:p=m.G0
m.G0=p+32
return c
d:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn36244(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var i,j,k,a,l,c,e,d,f,n,g,h,o,p,q,r int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
a=l1
c:l=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if l!=0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c!=1{goto d
}
e:r=m.G0
m.G0=r+32
return a-l1
b:base.Wasm_trap_unreachable()
for{}
a:o= *(*int32)(unsafe.Add(b,uint32(l0)))
p=m.T0[o].(func(*base.Module,int32)int32)(m,a)
b=m.M
q=m.ExcPending
if q!=0{goto f
}
a=p+a
goto c
d:if c<2{goto a
}
e=1
d=a+e
f=c+e
g:n=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if n!=0{goto a
}
g=1
h=f-g
if 2<h{d=d+g
f=h
goto g
}
goto e
f:return 0
}
func Fn36245(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var j,k,l,a,c,e,f,g,n,h,o,i,d int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
a=l-16
m.G0=a
c= -208
d:e= *(*int32)(unsafe.Add(b,uint32(c)+uint32(_consts[266])))
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
f= *(*int32)(unsafe.Add(b,uint32(c)+uint32(_consts[267])))
g=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,a+12,1,l2)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{d=g
goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=f
h=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,a+12,1,l2)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{d=h
goto b
}
i=c+8
if i!=0{c=i
goto d
}
d=0
b:m.G0=a+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn36330(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var i,j,k,l,e,n,b,c,g,h,o,f,a,p int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *(*int32)(unsafe.Add(d,_consts[268]))
e=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
d=m.M
n=m.ExcPending
if n!=0{goto c
}
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if e==1{a=b
goto a
}
if e<2{a=b
goto a
}
if uint32(l1)<=uint32(l0+1){a=b
goto a
}
c=0
g=b
d:h=l0+c
o=int32(*(*uint8)(unsafe.Add(d,uint32(h+1))))
f=o|g<<8
if e<=c+2{a=f
goto a
}
if uint32(h+2)<uint32(l1){c=c+1
g=f
goto d
}
a=f
a:p=m.G0
m.G0=p+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn36332(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,g,h,i,j,k,c,d,l,n,o,e,p int32
a=l0
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
if a&16711680!=0{i=int32(uint32(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(l1)+1))=uint8(i)
j=int32(uint32(a)>>16)
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(j)
c=l1+2
}else{if a&65280==0{c=l1
}else{k=int32(uint32(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(k)
c=l1+1
}
}
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(a)
d=c-l1+1
l= *(*int32)(unsafe.Add(b,_consts[268]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,l1)
b=m.M
o=m.ExcPending
if o!=0{return 0
}
if n!=d{e= -400
}else{e=d
}
p=m.G0
m.G0=p+32
return e
}
}
func Fn36341(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var i,j,k,l,e,n,b,c,g,h,o,f,a,p int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *(*int32)(unsafe.Add(d,_consts[269]))
e=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
d=m.M
n=m.ExcPending
if n!=0{goto c
}
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if e==1{a=b
goto a
}
if e<2{a=b
goto a
}
if uint32(l1)<=uint32(l0+1){a=b
goto a
}
c=0
g=b
d:h=l0+c
o=int32(*(*uint8)(unsafe.Add(d,uint32(h+1))))
f=o|g<<8
if e<=c+2{a=f
goto a
}
if uint32(h+2)<uint32(l1){c=c+1
g=f
goto d
}
a=f
a:p=m.G0
m.G0=p+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn36348(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,l,n,d,f,c,o,p,b,q,r,s,e,g int32
var h,t int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
if uint32(l1)<=uint32(l0){goto c
}
l=int32(*_u8(a,uint32(l1)))
n=int32(*_u8(a,uint32(l)+uint32(_consts[270])))
if n==0{b=l1
goto a
}
d=l1
d:f=1
c=d-f
o=int32(*_u8(a,uint32(c)))
p= *_i32(a,uint32(o<<2)+uint32(_consts[271]))
if p<=f{b=d
goto a
}
if uint32(l0)<uint32(c){d=c
goto d
}
b=c
a:q= *(*int32)(unsafe.Add(a,_consts[269]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
e=r+b
if uint32(e)<=uint32(l1){goto f
}
g=b
g:h=g
h:t=m.G0
m.G0=t+32
return h
b:base.Wasm_trap_unreachable()
for{}
c:h=l1
goto h
e:return 0
f:g=e+(l1-e)&-2
goto g
}
func Fn36424(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,i,j,k,l,d,c,n,a,o,p,q,e,f,g,r int32
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
if uint32(l1)<=uint32(l0){goto c
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
l=int32(*(*uint8)(unsafe.Add(b,uint32(k)+uint32(_consts[272]))))
if l==0{a=l1
goto a
}
d=l1
d:c=d-1
n=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if 94<=uint32((n+95)&255){a=d
goto a
}
if uint32(l0)<uint32(c){d=c
goto d
}
a=c
a:o= *(*int32)(unsafe.Add(b,_consts[273]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,a)
b=m.M
q=m.ExcPending
if q!=0{goto e
}
e=p+a
if uint32(e)<=uint32(l1){goto f
}
f=a
g:g=f
h:r=m.G0
m.G0=r+32
return g
b:base.Wasm_trap_unreachable()
for{}
c:g=l1
goto h
e:return 0
f:f=e+(l1-e)&-2
goto g
}
func Fn36609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,h,c int32
d=m.G0
b=d-16
m.G0=b
e=Fn37990(m,l0,8464049)
a=m.M
if e==0{goto b
}
f=Fn37990(m,l0,9433049)
a=m.M
if f==0{goto c
}
g=Fn37990(m,l0,9412165)
a=m.M
if g==0{goto d
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l3
Fn36713(m,l2,9594108,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
c=0
a:m.G0=b+16
return c
b: *_i32(a,uint32(l1))=196610
c=1
goto a
c: *_i32(a,uint32(l1))=196608
c=1
goto a
d: *_i32(a,uint32(l1))=196610
c=1
goto a
e:return 0
}
func Fn36765(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,i,j,k,c,l,n,o,p,d,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+24)
if g!=0{goto a
}
b:k= *_i32(a,uint32(l0)+16)
c=k+1
*_i32(a,uint32(l0)+16)=c
if 9<=c{goto c
}
d:o= *_i32(a,uint32(l0)+12)
if o!=0{goto e
}
e=23
f:m.G0=b+16
return e
a:h= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=h
Fn36745(m,l0+4,8850325,b)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=j
goto b
}
g:return 0
c:Fn36745(m,l0+4,9028173,0)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=n
goto d
e:p= *_i32(a,uint32(l0))
if p!=0{goto h
}
d=0
i:e=d
goto f
h:d=23
goto i
}
func Fn36840(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var f,a,c,d,j,k,e,h,i,b int32
if l1<=0{b=l0
goto a
}
f=l1
a=l0
c:c=int32(*(*int8)(unsafe.Add(g,uint32(a))))
if 0<=c{goto d
}
if c== -113{goto e
}
d=2
f:if uint32(f)<uint32(d){b=a
goto a
}
j=int32(*(*uint8)(unsafe.Add(g,uint32(a)+1)))
if 94<=uint32((j+95)&255){b=a
goto a
}
if c!= -113{e=d
goto b
}
k=int32(*(*uint8)(unsafe.Add(g,uint32(a)+2)))
if 94<=uint32((k+95)&255){b=a
goto a
}
e=d
b:h=a+e
i=f-e
if 0<i{f=i
a=h
goto c
}
b=h
a:return b-l0
d:if c!=0{e=1
goto b
}
b=a
goto a
e:d=3
goto f
}
func Fn36862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,i,a,c,d,e,j,f,k,l,n,o,g int32
h=0
i=m.G0
a=i-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
*(*uint8)(unsafe.Add(b,uint32(a)+28))=uint8(h)
if l1!=0{c=l0
}else{c=a+7
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
d=1
if uint32(l1)<=uint32(d){e=d
}else{e=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=c+e-1
Fn36863(m,a+8,l2,l3)
b=m.M
j=m.ExcPending
if j!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
k=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(k)
l= *(*int32)(unsafe.Add(b,uint32(a)+12))
n= *(*int32)(unsafe.Add(b,uint32(a)+24))
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+28)))
m.G0=a+32
if o!=0{g= -1
}else{g=n+(f-l)
}
return g
}
func Fn36955(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,H,q,I,f,J,b,r,s,c,K,g,L,N,O,j int32
var t,k,u,P,Q,v,w,x,R,h,S,d,y,z,e,T int32
var i,U,V,W,l,A,n,B,X,Y,C,D,E,Z,F,o int32
var G int32
if l1&4==0{goto a
}
p= *_i32(a,uint32(l0))
if p!=0{goto d
}
e:x= *_i32(a,uint32(l0+4))
if x==0{goto a
}
R= *_i32(a,uint32(l0+20))
h=R<<3
S=m.G0
d=S-16
*_i32(a,uint32(d)+12)=x
if h==0{goto a
}
y=h&3
z=0
if 4<=uint32(h){goto f
}
A=z
g:n=A
B=y
h:X= *_i32(a,uint32(d)+12)
Y=0
*_u8(a,uint32(X+n))=uint8(Y)
C=1
D=B-C
if D!=0{n=n+C
B=D
goto h
}
a:E=l0+4
Z= *_i32(a,uint32(E))
Fn38023(m,Z)
a=m.M
F=0
*_i32(a,uint32(E))=F
o= *_i32(a,uint32(l0))
if o==F{goto b
}
G= *_i32(a,uint32(o))
if G==0{goto b
}
Fn38023(m,G)
a=m.M
b:Fn38023(m,o)
a=m.M
*_i32(a,uint32(l0))=0
return
d:H= *_i32(a,uint32(p+4))
q=16
I= *_i32(a,uint32(l0+q))
f=I<<10
J=m.G0
b=J-q
*_i32(a,uint32(b)+12)=H
if f==0{goto c
}
r=f&3
s=0
if 4<=uint32(f){goto i
}
t=s
j:k=t
u=r
k:P= *_i32(a,uint32(b)+12)
Q=0
*_u8(a,uint32(P+k))=uint8(Q)
v=1
w=u-v
if w!=0{k=k+v
u=w
goto k
}
c:goto e
i:c=s
l:K= *_i32(a,uint32(b)+12)
g=0
*_u8(a,uint32(K+c))=uint8(g)
L= *_i32(a,uint32(b)+12)
*_u8(a,uint32(L+c+1))=uint8(g)
N= *_i32(a,uint32(b)+12)
*_u8(a,uint32(N+c+2))=uint8(g)
O= *_i32(a,uint32(b)+12)
*_u8(a,uint32(O+c+3))=uint8(g)
j=c+4
if f&-4!=j{c=j
goto l
}
if r==0{goto c
}
t=j
goto j
f:e=z
m:T= *_i32(a,uint32(d)+12)
i=0
*_u8(a,uint32(T+e))=uint8(i)
U= *_i32(a,uint32(d)+12)
*_u8(a,uint32(U+e+1))=uint8(i)
V= *_i32(a,uint32(d)+12)
*_u8(a,uint32(V+e+2))=uint8(i)
W= *_i32(a,uint32(d)+12)
*_u8(a,uint32(W+e+3))=uint8(i)
l=e+4
if h&-4!=l{e=l
goto m
}
if y==0{goto a
}
A=l
goto g
}
func Fn37066(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,e,f,d,g,h,i,j,k,l,n int32
var o,p,q,r,s,t,u,v int64
b= -1024
for{c=l0+b
e=1024
f=c+e
o= *_i64(a,uint32(f))
d=l1+b
p= *_i64(a,uint32(d+e))
*_i64(a,uint32(f))=o^p
g=1032
h=c+g
q= *_i64(a,uint32(h))
r= *_i64(a,uint32(d+g))
*_i64(a,uint32(h))=q^r
i=1040
j=c+i
s= *_i64(a,uint32(j))
t= *_i64(a,uint32(d+i))
*_i64(a,uint32(j))=s^t
k=1048
l=c+k
u= *_i64(a,uint32(l))
v= *_i64(a,uint32(d+k))
*_i64(a,uint32(l))=u^v
n=b+32
if n!=0{b=n
continue
}
break
break
}
return
}
func Fn37140(m*base.Module,l0 int32)int32{a:=m.M
var d,c,i,g,h,b,j,e,k,l,n,f int32
if l0==0{goto d
}
d= *_i32(a,uint32(l0)+236)
c= *_i32(a,uint32(d))
if c!=0{goto e
}
h=0
b=Fn15365(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{f=h
goto b
}
e= *_i32(a,uint32(l0)+204)
*_i32(a,uint32(b)+80)=e
if e==0{goto c
}
k= *_i32(a,uint32(e))
*_i32(a,uint32(e))=k+1
c:l=Fn15578(m,8497659)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+32)=b
f=b
b:return f
d:return 0
e:i= *_i32(a,uint32(c)+24)
*_i32(a,uint32(d))=i
*_i64(a,uint32(c)+24)=0
g= *_i32(a,uint32(d)+4)
if g<=0{f=c
goto b
}
*_i32(a,uint32(d)+4)=g-1
return c
a:return 0
goto c
}
func Fn37162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,g,h,n,e,o,b,p,c,q,i,r,d,s int32
var t,u,f,v int32
_,_=n,r
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
g=0
h=Fn37997(m,l1)
a=m.M
if uint32(h)<uint32(g){goto d
}
e:e=h+1
o= *(*int32)(unsafe.Add(a,_consts[274]))
b=m.T0[o].(func(*base.Module,int32)int32)(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto f
}
i=Fn37997(m,l1)
a=m.M
if uint32(i)<uint32(e){goto g
}
h:if uint32(i)<uint32(e){goto i
}
d=0
Fn37099(m,d,d,d,9767916,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
b:v=m.G0
m.G0=v+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:n=Fn37991(m,g,l1)
a=m.M
goto e
a:return 0
f:c=0
Fn37099(m,c,c,c,9742451,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
goto b
g:r=Fn37991(m,b,l1)
a=m.M
goto h
i:f=b
goto b
}
func Fn37223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,f,d,e,g,h,b,i,j,k,l,n int32
if l0==0{goto b
}
if l2==0{goto b
}
if l3==0{goto c
}
d= *_i32(a,uint32(l0)+224)
if d==0{goto d
}
h= *_i32(a,uint32(d)+4)
b=Fn37131(m,l0,l1,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto e
}
Fn37240(m,l0,l1,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:return
c:c=0
Fn37099(m,l0,c,l2,9814792,c)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
d:e=0
Fn37099(m,l0,e,l2,9811956,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
e:j= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=b
k= *_i32(a,uint32(b)+32)
Fn37241(m,l0,l1,k,b,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+224)=j
return
}
func Fn37226(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,h,e,i,j,k,c,l,n,f,o,p,q,g int32
_=p
if l3==0{goto c
}
d= *_i32(a,uint32(l2)+12)
if d==0{goto c
}
b=d
d:h= *_i32(a,uint32(b)+4)
if 2<=uint32(h-3){goto e
}
j= *_i32(a,uint32(l0)+80)
k= *_i32(a,uint32(b)+40)
c=Fn15368(m,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+4)
if n!=4{goto f
}
if c==0{goto b
}
g:f= *_i32(a,uint32(l0)+84)
if f==0{goto h
}
p=Fn15399(m,f,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:g= *_i32(a,uint32(b)+24)
if g!=0{b=g
goto d
}
c:return
e:e=0
Fn37099(m,l0,e,l2,9747777,e)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
f: *_i32(a,uint32(c)+8)=24056021
goto g
h:Fn15359(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn37376(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var R,S,T,U,w,V int64
var i,d,W,j,k,x,X,Y,e,b,y,z,A,B,l,C int32
var D,E,n,Z,aa,ab,F,G,c,o,p,q,ac,ad,ae,H int32
var r,g,s,t,I,J,u,K,f,L,af,ag,N,ah,O,P int32
var Q,v,ai,aj,ak,al,h int32
R= *_i64(a,uint32(l0)+48)
if uint64(R)<=uint64(l1){goto h
}
d=l0+8
W=int32(*_u8(a,uint32(l0)+24))
if W&2!=0{goto i
}
j= -1
k=0
x=Fn37387(m,l0,l1,k,d)
a=m.M
if x==k{goto j
}
X= *_i32(a,uint32(x)+48)
Y=Fn37517(m,X,0,k,d)
a=m.M
e=Y
k:if e==0{h=j
goto a
}
b= *_i32(a,uint32(l0)+92)
if e!=0{goto l
}
y=0
m:if y==0{goto n
}
S= *_i64(a,uint32(b)+8)
if S==0{goto b
}
A=int32(*_u8(a,uint32(e)))
if A==0{goto o
}
B=A
l=e+1
C=5381
p:D=C*33+B&255
E=int32(*_u8(a,uint32(l)))
if E!=0{B=E
l=l+1
C=D
goto p
}
n=D
q:Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(b))
ab=base.I32_rem_u_s(n,aa)
F=Z+ab<<2
G= *_i32(a,uint32(F))
if G==0{goto b
}
o=G
q=0
c=o
p=q
r:ac= *_i32(a,uint32(c)+28)
if ac!=n{goto d
}
ad= *_i32(a,uint32(c))
ae=Fn37990(m,e,ad)
a=m.M
if ae!=0{goto d
}
T= *_i64(a,uint32(c)+8)
if T== -1{goto s
}
*_i64(a,uint32(c)+16)= -1
c:v=1
e:if v==0{h=j
goto a
}
ai=Fn37522(m,l0,l1,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto t
}
if ai!=0{h=j
goto a
}
ak= *_i32(a,uint32(l0)+64)
al=1
*_u8(a,uint32(ak+base.I32_wrap_i64(l1)<<4)+12)=uint8(al)
h=0
a:return h
h:i=l0+8
if i!=0{goto u
}
v:return-1
u: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=18
goto v
i:if d!=0{goto w
}
x:return-1
w: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=25
goto x
j:e=0
goto k
l:y=b
goto m
n:z=0
Fn37398(m,d,18,z)
a=m.M
v=z
goto e
f:v=0
goto e
b:Fn37398(m,d,9,0)
a=m.M
goto f
o:n=5381
goto q
d:Q= *_i32(a,uint32(c)+24)
if Q!=0{o=Q
q=c
c=o
p=q
goto r
}
goto b
s:H= *_i32(a,uint32(c)+24)
if p!=0{goto y
}
*_i32(a,uint32(F))=H
z:Fn38023(m,c)
a=m.M
U= *_i64(a,uint32(b)+8)
w=U-1
*_i64(a,uint32(b)+8)=w
r= *_i32(a,uint32(b))
if uint32(r)<257{goto c
}
if base.F64_ge(base.F64_convert_i64_u(w),base.F64_mul(base.F64_convert_i32_u(r),float64(0.01)))!=0{goto c
}
g=int32(uint32(r)>>1)
s= *_i32(a,uint32(b))
if g!=s{goto A
}
B:P=1
C:if P!=0{goto c
}
goto f
y: *_i32(a,uint32(p)+24)=H
goto z
A:t=Fn38024(m,g,4)
a=m.M
if t==0{goto D
}
J= *_i32(a,uint32(b)+16)
V= *_i64(a,uint32(b)+8)
if V==0{goto g
}
if s==0{goto g
}
u=0
E:K= *_i32(a,uint32(J+u<<2))
if K!=0{goto F
}
G:O=u+1
if O!=s{u=O
goto E
}
g:Fn38023(m,J)
a=m.M
*_i32(a,uint32(b))=g
*_i32(a,uint32(b)+16)=t
goto B
D:I=0
Fn37398(m,d,14,I)
a=m.M
P=I
goto C
F:f=K
H:L= *_i32(a,uint32(f)+24)
af= *_i32(a,uint32(f)+28)
ag=base.I32_rem_u_s(af,g)
N=t+ag<<2
ah= *_i32(a,uint32(N))
*_i32(a,uint32(f)+24)=ah
*_i32(a,uint32(N))=f
if L!=0{f=L
goto H
}
goto G
t:return 0
}
func Fn37445(m*base.Module,l0 int32){a:=m.M
var c,g,h,i,d,j,k,l,n int32
var o,e,p,b,f float64
_=l
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
o= *_f64(a,uint32(l0)+32)
e= *_f64(a,uint32(l0)+48)
p= *_f64(a,uint32(l0)+56)
b=base.F64_add(e,base.F64_sub(p,e))
f= *_f64(a,uint32(l0)+40)
if base.F64_lt(o,base.F64_sub(b,f))==0{goto d
}
e:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+12)
m.T0[c].(func(*base.Module,int32,float64,int32))(m,g,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
*_f64(a,uint32(l0)+40)=b
a:d= *_i32(a,uint32(l0)+16)
if d==0{goto b
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+24)
l=m.T0[d].(func(*base.Module,int32,int32)int32)(m,j,k)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
b:return
d:if base.F64_lt(f,float64(1))==0{goto a
}
if base.F64_ne(b,float64(1))!=0{goto a
}
goto e
c:return
}
func Fn37678(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,d,e int32
var c,h,i,j,k,l,n,o,p int64
if l0!=0{b=l0
goto c
}
f=Fn37541(m,312,l1)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
if f!=0{b=f
goto c
}
return 0
c:c=0
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b))=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+160)=c
*_i64(a,uint32(b)+168)=c
*_i64(a,uint32(b)+288)=c
*_i64(a,uint32(b)+296)=c
*_i64(a,uint32(b)+304)=c
d=b+40
switch int32(9){case 0:goto e
default:case 3:goto f
case 9:goto g
}
a:e=b+176
switch int32(9){case 0:goto h
default:case 3:goto i
case 9:goto j
}
b:return b
d:return 0
g: *_i64(a,uint32(d)+96)=0
h= *(*int64)(unsafe.Add(a,_consts[275]))
*_i64(a,uint32(d)+88)=h
i= *(*int64)(unsafe.Add(a,_consts[276]))
*_i64(a,uint32(d)+80)=i
j= *(*int64)(unsafe.Add(a,_consts[277]))
*_i64(a,uint32(d)+72)=j
k= *(*int64)(unsafe.Add(a,_consts[278]))
*_i64(a,uint32(d)+64)=k
goto a
f: *_i64(a,uint32(d)+64)=0
goto a
e: *_i32(a,uint32(d)+64)=0
goto a
j: *_i64(a,uint32(e)+96)=0
l= *(*int64)(unsafe.Add(a,_consts[275]))
*_i64(a,uint32(e)+88)=l
n= *(*int64)(unsafe.Add(a,_consts[276]))
*_i64(a,uint32(e)+80)=n
o= *(*int64)(unsafe.Add(a,_consts[277]))
*_i64(a,uint32(e)+72)=o
p= *(*int64)(unsafe.Add(a,_consts[278]))
*_i64(a,uint32(e)+64)=p
goto b
i: *_i64(a,uint32(e)+64)=0
goto b
h: *_i32(a,uint32(e)+64)=0
goto b
}
func Fn37955(m*base.Module,l0 int32){a:=m.M
var y,z,A,B,i,C,j,n,o,f,p,q,c,r,k,s int32
var b,D,d,t,E,F,G,H,u,I,J,K,g,v,h,w int32
var L,N,O,l,P,Q,R,S,T,e,x int32
_,_,_=J,R,T
y= *(*int32)(unsafe.Add(a,_consts[279]))
if y<0{goto f
}
z= *(*int32)(unsafe.Add(a,_consts[279]))
A=28255056
B= *(*int32)(unsafe.Add(a,_consts[280]))
if B!=A{goto g
}
h:i= *(*int32)(unsafe.Add(a,_consts[281]))
if z&-1073741825==i{h=0
goto b
}
C=27963428
j= *(*int32)(unsafe.Add(a,_consts[279]))
if j!=0{goto i
}
n=i
j: *(*int32)(unsafe.Add(a,_consts[279]))=n
o=1
if j==0{h=o
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[279]))
p=i|1073741824
if f!=0{goto k
}
q=p
l: *(*int32)(unsafe.Add(a,_consts[279]))=q
if f==0{h=o
goto b
}
c=f
m:if c&1073741824==0{goto n
}
b=c
o:D=m.G0
d=D-16
m.G0=d
t= -100
p:E= *(*int32)(unsafe.Add(a,_consts[279]))
if E!=b{goto a
}
*_i32(a,uint32(d)+12)=0
F= *(*int32)(unsafe.Add(a,_consts[279]))
if F!=b{goto a
}
*_i32(a,uint32(d)+12)=0
G= *(*int32)(unsafe.Add(a,_consts[279]))
if G!=b{goto a
}
*_i32(a,uint32(d)+12)=0
H= *(*int32)(unsafe.Add(a,_consts[279]))
if H!=b{goto a
}
*_i32(a,uint32(d)+12)=0
u=t+4
if u!=0{t=u
goto p
}
I= *(*int32)(unsafe.Add(a,_consts[279]))
if I!=b{goto a
}
q:J=Fn38010(m,C,b,0)
a=m.M
K= *(*int32)(unsafe.Add(a,_consts[279]))
if K==b{goto q
}
a:m.G0=d+16
r:g= *(*int32)(unsafe.Add(a,_consts[279]))
if g!=0{goto s
}
v=p
t: *(*int32)(unsafe.Add(a,_consts[279]))=v
if g!=0{c=g
goto m
}
h=1
b:w=h
u:L=Fn37943(m,l0,27963360)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L<0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[282]))
if O==10{goto e
}
l= *(*int32)(unsafe.Add(a,_consts[283]))
P= *(*int32)(unsafe.Add(a,_consts[284]))
if l==P{goto e
}
*(*int32)(unsafe.Add(a,_consts[283]))=l+1
Q=10
*_u8(a,uint32(l))=uint8(Q)
d:if base.B2i32(w==0)==0{goto v
}
w:return
f:w=0
goto u
g:Fn37797(m)
a=m.M
goto h
i:n=j
goto j
k:q=f
goto l
n:r=c|1073741824
k= *(*int32)(unsafe.Add(a,_consts[279]))
if c==k{goto x
}
s=k
y: *(*int32)(unsafe.Add(a,_consts[279]))=s
if c!=k{goto r
}
b=r
goto o
x:s=r
goto y
s:v=g
goto t
c:return
e:R=Fn37941(m,27963360,10)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
goto d
v:T=27963428
z:e= *(*int32)(unsafe.Add(a,_consts[279]))
if e!=e{goto A
}
x=0
B: *(*int32)(unsafe.Add(a,_consts[279]))=x
if e!=e{goto z
}
goto w
A:x=e
goto B
}
func Fn37962(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,I,J,K,L,k,b,l,s,t,h,u,v,d,w,n int32
var x,c,N,e,y,O,P,Q,R,z,S,T,U,i,A,j int32
var o,p,V,B,W,X,C,q,Y,D,f,E,F,Z,G,g int32
var H int32
_,_=T,W
r=l0
if r== -1{goto b
}
I= *_i32(a,uint32(l1)+68)
if I<0{goto d
}
J= *_i32(a,uint32(l1)+68)
K=28255056
L= *(*int32)(unsafe.Add(a,_consts[280]))
if L!=K{goto e
}
f:k= *(*int32)(unsafe.Add(a,_consts[281]))
if J&-1073741825==k{j=0
goto c
}
b=l1+68
l= *_i32(a,uint32(b))
if l!=0{goto g
}
s=k
h: *_i32(a,uint32(b))=s
t=1
if l==0{j=t
goto c
}
h= *_i32(a,uint32(b))
u=k|1073741824
if h!=0{goto i
}
v=u
j: *_i32(a,uint32(b))=v
if h==0{j=t
goto c
}
d=h
k:if d&1073741824==0{goto l
}
c=d
m:N=m.G0
e=N-16
m.G0=e
y= -100
n:O= *_i32(a,uint32(b))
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
R= *_i32(a,uint32(b))
if R!=c{goto a
}
*_i32(a,uint32(e)+12)=0
z=y+4
if z!=0{y=z
goto n
}
S= *_i32(a,uint32(b))
if S!=c{goto a
}
o:T=Fn38010(m,b,c,0)
a=m.M
U= *_i32(a,uint32(b))
if U==c{goto o
}
a:m.G0=e+16
p:i= *_i32(a,uint32(b))
if i!=0{goto q
}
A=u
r: *_i32(a,uint32(b))=A
if i!=0{d=i
goto k
}
j=1
c:o=j
s:p=0
V=base.B2i32(o==p)
B= *_i32(a,uint32(l1)+4)
if B==p{goto t
}
q=B
u:Y= *_i32(a,uint32(l1)+40)
if uint32(Y-8)<uint32(q){goto v
}
w:if o==p{goto b
}
D=l1+68
x:f= *_i32(a,uint32(D))
if f!=f{goto y
}
E=0
z: *_i32(a,uint32(D))=E
if f!=f{goto x
}
return
b:return
d:o=0
goto s
e:Fn37797(m)
a=m.M
goto f
g:s=l
goto h
i:v=h
goto j
l:w=d|1073741824
n= *_i32(a,uint32(b))
if d==n{goto A
}
x=n
B: *_i32(a,uint32(b))=x
if d!=n{goto p
}
c=w
goto m
A:x=w
goto B
q:A=i
goto r
v:F=q-1
*_i32(a,uint32(l1)+4)=F
*_u8(a,uint32(F))=uint8(r)
Z= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=Z& -17
if V==0{goto C
}
D:goto b
t:W=Fn37928(m,l1)
a=m.M
X=m.ExcPending
if X!=0{goto E
}
C= *_i32(a,uint32(l1)+4)
if C==0{goto w
}
q=C
goto u
E:return
y:E=f
goto z
C:G=l1+68
F:g= *_i32(a,uint32(G))
if g!=g{goto G
}
H=0
H: *_i32(a,uint32(G))=H
if g!=g{goto F
}
goto D
G:H=g
goto H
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
