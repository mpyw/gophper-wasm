//go:build !arm64 && !amd64

package p251
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p250"
"math"
"unsafe"
)
func Fn131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,f,v,w,g,x,y,z,A,h,c,d,i,B,C int32
var D,E,F,G,b,H,I,J,K,e,j,k,l,n,o int32
var p,q,r,s int64
t=int32(*_u8(a,uint32(l0)+8))
if t!=8{goto b
}
u=int32(*_u8(a,uint32(l1)+8))
if u!=8{goto b
}
f= *_i32(a,uint32(l0))
v= *_i32(a,uint32(f)+20)
w= *_i32(a,uint32(v)+96)
g= *_i32(a,uint32(l1))
x= *_i32(a,uint32(g)+20)
y= *_i32(a,uint32(x)+96)
if w==y{goto c
}
b:z=Fn13586(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return z
c:h=f-8
c= *_i32(a,uint32(h))
if c!=0{goto d
}
e:B= *(*int32)(unsafe.Add(a,_consts[0]))
Fn13876(m,B,8522176,0)
a=m.M
C=m.ExcPending
if C==0{return 1
}
a:return 0
f:D= *_i32(a,uint32(c)+204)
if D==0{goto g
}
b=i
h:H= *_i32(a,uint32(b)+204)
if H==0{goto i
}
e=b
j:j= *_i32(a,uint32(h))
p= *_i64(a,uint32(j)+176)
q= *_i64(a,uint32(e)+176)
if p==q{goto k
}
if p<q{goto l
}
l=1
m:n=l
n:o=n
o:return o
d:d=g-8
i= *_i32(a,uint32(d))
if i!=0{goto f
}
goto e
g:E= *_i32(a,uint32(c)+64)
Fn387(m,c,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(d))
b=G
goto h
i:I= *_i32(a,uint32(b)+64)
Fn387(m,b,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(d))
e=K
goto j
k:r= *_i64(a,uint32(j)+48)
s= *_i64(a,uint32(e)+48)
if r==s{n=0
goto n
}
if r<s{goto p
}
k=1
q:o=k
goto o
p:k= -1
goto q
l:l= -1
goto m
}
func Fn195(m*base.Module,l0 int32){a:=m.M
var h,b,i,c,d,e,f,g,j,k,l,n,o,p int32
h=m.G0
b=h-48
m.G0=b
i=int32(*_u8(a,uint32(l0)))
if i!=1{goto c
}
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=n
o= *(*int32)(unsafe.Add(a,_consts[0]))
Fn13876(m,o,8638581,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+48
return
c:c=l0
d:d=int32(*_u8(a,uint32(c)))
e= *_i32(a,uint32(c)+8)
if e==0{goto e
}
if d==2{c=e
goto d
}
e:f= *_i32(a,uint32(l0)+4)
g= *(*int32)(unsafe.Add(a,_consts[0]))
if d!=1{goto f
}
k= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=f
Fn13876(m,g,8638687,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+32)=f
Fn13876(m,g,8638810,b+32)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
}
func Fn250(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,b,n,o,f,p,c,d,q,r,e,s int32
var t,u,v,g,w,x int32
var y int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(n)+56)
f=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c=Fn13251(m,f,8916319,13)
a=m.M
if c==0{goto a
}
d=Fn13251(m,f,8926112,8)
a=m.M
if d==0{goto a
}
q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto a
}
y= *_i64(a,uint32(c))
if uint64(y-4)<18446744073709551613{goto a
}
r=int32(*_u8(a,uint32(d)+8))
if r!=6{goto a
}
e= *_i32(a,uint32(d))
s= *_i32(a,uint32(e)+16)
t=Fn37997(m,e+20)
a=m.M
if s!=t{goto a
}
u=Fn247(m,b-24,e,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto c
}
a:g=0
Fn13876(m,g,8521981,g)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto c
}
b:return
}
func Fn297(m*base.Module,l0 int32)int32{a:=m.M
var f,d,c,k,l,n,o,b,g,p,q,r,e,h,s,i int32
var t,u,v,j,w int32
_=p
f= *_i32(a,uint32(l0)+48)
d= *_i32(a,uint32(f-24))
c=l0+80
Fn13803(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(f-28))
n= *(*int32)(unsafe.Add(a,_consts[1]))
o= *(*int32)(unsafe.Add(a,_consts[2]))
b=l
c:if b==o{goto b
}
if b==n{goto b
}
g= *_i32(a,uint32(b)+8)
if g!=0{b=g
goto c
}
b:p=Fn11547(m,c,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c))
e=r-8
h=Fn368(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(e))=h
base.MemoryCopy(m,h,d,int32(224))
i= *_i32(a,uint32(d)+60)
if i!=0{goto d
}
e:j= *_i32(a,uint32(d)+64)
if j!=0{goto f
}
g:return c
a:return 0
d:t=Fn11471(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(e))
*_i32(a,uint32(v)+60)=t
goto e
f:w= *_i32(a,uint32(e))
*_i32(a,uint32(w)+64)=j
goto g
}
func Fn428(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,n,e,o,f,g,p,h,i,j,k,q,r,s,t int32
var u,v,l,w,b,x int32
c=0
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto d
}
f=l0+48
g=9
p=int32(*_u8(a,uint32(l0)+56))
if p==g{goto e
}
h=g
i=f
j=14
k=1
f:Fn11503(m,h,k,0,j,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:r= *(*int32)(unsafe.Add(a,_consts[3]))
s=Fn13505(m,f,8450230,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if u!=0{goto g
}
c:l= *_i32(a,uint32(l0)+56)
*(*int32)(unsafe.Add(a,_consts[4]))=l
w= *_i32(a,uint32(l0)+52)
*(*int32)(unsafe.Add(a,_consts[5]))=w
b= *_i32(a,uint32(l0)+48)
*(*int32)(unsafe.Add(a,_consts[6]))=b
if l&65280==0{goto b
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x+1
b:return
d:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{h=d
i=c
j=c
k=0
goto f
}
a:return
g:Fn13803(m,27964128)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn443(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,e,f,g,i,c,j,k,d,l int32
if l0==0{goto a
}
if l1==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
h= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b))
if e==l1{goto a
}
f=h-1
*_i32(a,uint32(b)+4)=f
if f!=0{goto b
}
if e!=0{goto d
}
e:g= *_i32(a,uint32(b)+8)
if g!=0{goto f
}
g:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b:c= *_i32(a,uint32(l1))
if c!=0{goto h
}
d=Fn11435(m)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=l1
*_i32(a,uint32(l0))=d
*_i32(a,uint32(l1))=d
a:return
d: *_i32(a,uint32(e))=0
goto e
f: *_i32(a,uint32(g))=0
goto g
c:return
h: *_i32(a,uint32(l0))=c
j= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=j+1
k= *_i32(a,uint32(c)+8)
if k!=0{goto a
}
*_i32(a,uint32(c)+8)=l2
return
}
func Fn546(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64)int32{a:=m.M
var d,l,n,o,p,q,r,f,s,g,h,t,b,i,u,e int32
var v,w,j,x,k,y,c int32
d=0
if l2!=6{c=d
goto b
}
if l3== -2{c=d
goto b
}
l=Fn18585(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=6{goto c
}
d:q=Fn19391(m,l0,base.I32_wrap_i64(l3))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if 0<q{c=d
goto b
}
f=Fn17917(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f!=0{goto e
}
f:k=0
Fn10898(m,k,2,8824757,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -1
b:return c
a:return 0
c:o=Fn18585(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=912{c=d
goto b
}
goto d
e:g= *(*int32)(unsafe.Add(a,_consts[7]))
if g==0{goto g
}
b=g
h:i=f
i:u= *_i32(a,uint32(b)+64)
e=base.I32_rem_s(u+1,int32(16))
*_i32(a,uint32(b)+64)=e
v= *_i32(a,uint32(b)+68)
if v==e{goto j
}
k: *_i32(a,uint32(b+e<<2))=i
j=Fn17917(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j!=0{i=j
goto i
}
goto f
g:h=Fn11492(m,1,72)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=h
b=h
goto h
j:w=base.I32_rem_s(base.I32_extend8_s(e+1),int32(16))
*_i32(a,uint32(b)+68)=w
goto k
}
func Fn559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,b,h,i,j,k,l,d,e,n,f,o,c int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l1)+16)
switch h-6{case 0:goto d
case 1:goto e
default:}
a:d= -1
if l5==8{c=d
goto b
}
*_i32(a,uint32(b))=l1+20
if l5==16{goto f
}
e=1
g:Fn10898(m,0,e,9004039,b)
a=m.M
n=m.ExcPending
if n!=0{goto h
}
c=d
b:m.G0=b+16
return c
c:o= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[8]))=o
c=0
goto b
d:k= *_i32(a,uint32(l1)+20)
l=int32(*_u16(a,uint32(l1+24)))
if k^1953723747|(l^28015)!=0{goto a
}
f=27964300
goto c
e:i= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(l1+23))
if i^1634100580|(j^1953264993)!=0{goto a
}
f=27964296
goto c
f:e=2
goto g
h:return 0
}
func Fn745(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,c,i,j,k,d,l,e,n,o,p,f,g,q,r int32
var s,t,u int32
h=m.G0
b=h-32
m.G0=b
*_i32(a,uint32(b)+24)=0
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
j=Fn11538(m,i,9223099,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
d=c-72
l=int32(*_u8(a,uint32(d)))
if l==0{goto c
}
o= *_i32(a,uint32(c-68))
p= *_i32(a,uint32(b)+28)
f=0
g=Fn22904(m,o,p+20,f,f,b+24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g!=0{goto d
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:e=0
Fn13876(m,e,9048417,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:r= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b))=r
Fn743(m,d,g,8635152,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+24)
Fn22860(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn751(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,d,e,f,k,l,g,n,b,c,o,h,p,q int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-68))
if e==0{goto c
}
l=int32(*_u8(a,uint32(d-72)))
if l==1{goto d
}
*_i32(a,uint32(l1)+8)=6
q= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=q
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f=0
Fn13876(m,f,9048417,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
d:g=Fn22924(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=Fn37997(m,g)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
p=0
*_u8(a,uint32(b+h))=uint8(p)
return
e:base.MemoryCopy(m,h,g,b)
goto f
}
func Fn819(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,b,l,n,o,p,d,q,e,f,r,g,h,c,s int32
var t,u,v,w,i int32
_=v
j=0
k=m.G0
b=k-32
m.G0=b
*_u8(a,uint32(b)+23)=uint8(j)
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b)+8)=b+23
n=Fn11538(m,l,9136247,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto b
}
c:m.G0=b+32
return
a:return
b:p=int32(*_u8(a,uint32(b)+23))
if p!=0{goto d
}
d=8
e:q= *_i32(a,uint32(b)+28)
e= *(*int32)(unsafe.Add(a,_consts[10]))
if e==0{goto f
}
g=e
g:h=0
c=Fn863(m,h,q,9137603,d,h,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto h
}
i=2
i: *_i32(a,uint32(l1)+8)=i
goto c
d:d=9
goto e
f:f=Fn11243(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[10]))=f
g=f
goto g
h:t=Fn11228(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn11207(m,c,3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(l1))=base.I64_extend_i32_u(t)
i=4
goto i
}
func Fn1112(m*base.Module,l0 int64,l1 int64,l2 int64)int64{var a,c,d,b int64
var h,e,f,g,i int32
a=0
if l0==a{b=a
goto a
}
if uint64(l0-2147478848)<18446744071562068054{b=a
goto a
}
if uint64(l1-13)<18446744073709551604{b=a
goto a
}
if uint64(l2-32)<18446744073709551585{b=a
goto a
}
if l0!= -4714{goto b
}
if uint64(l1)<11{b=a
goto a
}
if l1!=11{goto b
}
if uint64(l2)<25{b=a
goto a
}
b:if l0<0{goto c
}
c=4800
d:h=base.B2i32(uint64(l1)<3)
e=base.I32_wrap_i64(c+l0-base.I64_extend_i32_u(h))
f=100
g=base.I32_div_u_s(e,f)
if uint64(l1)<3{goto e
}
d=65533
f:i=base.I32_div_u_s((base.I32_wrap_i64(d+l1)*153+2)&65535,int32(5))
b=l2+base.I64_extend_i32_u(int32(uint32((e-g*f)*1461)>>2))+int64(uint64(base.I64_extend_i32_u(g)*146097)>>2)+base.I64_extend_i32_u(i)-32045
a:return b
c:c=4801
goto d
e:d=9
goto f
}
func Fn1125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,q,d,e,f,r,g,h,s,t,u,i,b,v,w int32
var x,y,j,z,A,k,l,n int32
var c int64
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
d=q-16
m.G0=d
e=int32(*_u8(a,uint32(l0)+8))
if e==10{goto e
}
g=l0
h=e
f:switch h&255-2{case 0,1,16:goto g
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
case 17:goto s
default:i=8793884
}
t:b=i
a: *_i32(a,uint32(d))=b
Fn10898(m,0,8192,8908262,d)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
w=int32(*_u8(a,uint32(l0)+8))
if w==4{goto u
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
d:base.Wasm_trap_unreachable()
for{}
g:i=8787396
goto t
n:base.Wasm_trap_unreachable()
for{}
s:b=8524527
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
l:s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+16)
u= *_i32(a,uint32(t)+4)
b=u+20
goto a
e:f= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(f)+16))
g=f+8
h=r
goto f
c:return
u:c= *_i64(a,uint32(l0))
if uint64(c)<=255{goto v
}
if 18446744073709551488<=uint64(c){goto w
}
if 0<=c{goto x
}
if l4!=0{goto y
}
n=2
z: *_i32(a,uint32(l1)+8)=n
goto b
v:x=m.T0[l2].(func(*base.Module,int32)int32)(m,base.I32_wrap_i64(c))
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x!=0{goto A
}
j=2
B: *_i32(a,uint32(l1)+8)=j
goto b
A:j=3
goto B
w:z=m.T0[l2].(func(*base.Module,int32)int32)(m,base.I32_wrap_i64(c)+256)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z!=0{goto C
}
k=2
D: *_i32(a,uint32(l1)+8)=k
goto b
C:k=3
goto D
x:if l3!=0{goto E
}
l=2
F: *_i32(a,uint32(l1)+8)=l
goto b
E:l=3
goto F
y:n=3
goto z
}
func Fn1281(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,o,c,d,p,q,e,r int32
var s,t,u,v int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
j= *(*int32)(unsafe.Add(a,_consts[11]))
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
o= *_i32(a,uint32(n))
c= *_i32(a,uint32(o-8))
if c==0{goto d
}
q= *_i32(a,uint32(c)+8)
if 3<=uint32(q-2){goto e
}
s= *_i32(a,uint32(c)+44)
t= *_i32(a,uint32(s)+40)
u=m.T0[t].(func(*base.Module,int32)int32)(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto f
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
p=m.ExcPending
if p!=0{goto a
}
goto b
e:e=0
Fn10898(m,e,2,8907307,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn1303(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,n,b,o,g,p,h,q,r,i,j,c,d,s,k int32
var l int32
e=0
if l0==e{b=e
goto a
}
f= *_i32(a,uint32(l0))
if f==0{b=e
goto a
}
n= *_i32(a,uint32(f))
b=n
a:if b==0{goto d
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto b
}
p=int32(*_u8(a,uint32(g)+24))
if p!=2{goto b
}
h=Fn1589(m,b,0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(l1))=h
r= *_i32(a,uint32(h)+4)
if r&64!=0{goto e
}
i=262
f: *_i32(a,uint32(l1)+8)=i
return 0
d:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o==0{return-1
}
c:return 0
b:j= *_i32(a,uint32(b)+8)
c=Fn37997(m,j)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
l=0
*_u8(a,uint32(c+k))=uint8(l)
return l
e:i=6
goto f
g:base.MemoryCopy(m,k,j,c)
goto h
}
func Fn1375(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,e,p,q,r,f,b,g,s,h,t,u,i,c,j int32
var v,k,w,x,l,n int32
_,_,_=p,t,w
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:r= *_i32(a,uint32(l0)+4)
if r!=1{goto a
}
f= *_i32(a,uint32(l0)+44)
if f==0{goto a
}
b=f
e:g= *_i32(a,uint32(b))
if g!=0{goto f
}
g:i= *_i32(a,uint32(b)+12)
if i!=0{goto h
}
i:n= *_i32(a,uint32(b)+24)
if n!=0{b=n
goto e
}
a:return
c:o= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=o+1
e= *_i32(a,uint32(d)+8)
p=Fn446(m,e)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(e)+4)=l1
goto d
}
b:return
f:s= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=s+1
h= *_i32(a,uint32(g)+8)
t=Fn446(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(h)+4)=l1
goto g
h:c=i
j:j= *_i32(a,uint32(c))
if j!=0{goto k
}
l:l= *_i32(a,uint32(c)+24)
if l!=0{c=l
goto j
}
goto i
k:v= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=v+1
k= *_i32(a,uint32(j)+8)
w=Fn446(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(k)+4)=l1
goto l
}
func Fn1500(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,f,h,n,d,o,e,p,q,b,c,r,i,s int32
var t,u,g,v int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
f=0
if l0==f{d=f
goto b
}
h= *_i32(a,uint32(l0))
if h==0{d=f
goto b
}
n= *_i32(a,uint32(h))
d=n
b:if d==0{goto e
}
e=Fn15408(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto f
}
b=Fn37997(m,e)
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
if b!=0{goto g
}
h: *_i32(a,uint32(l1))=c
s=0
*_u8(a,uint32(b+i))=uint8(s)
*_i32(a,uint32(l1)+8)=262
t= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
c:v=m.G0
m.G0=v+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o==0{g= -1
goto c
}
a:return 0
f:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= -1
goto c
g:base.MemoryCopy(m,i,e,b)
goto h
}
func Fn1570(m*base.Module,l0 int32)int32{a:=m.M
var e,h,b,i,f,j,c,k,l,n,g,o,p,d int32
var q,r,s int64
e= *_i32(a,uint32(l0))
if e!=0{d=e
goto a
}
h= *(*int32)(unsafe.Add(a,_consts[13]))
b=Fn11440(m)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(b)+16)=28
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=0
*_u8(a,uint32(b)+48)=uint8(f)
q= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(b)+20)=q
r= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(b)+28)=r
s= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(b)+36)=s
j= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+44)=j
c=Fn1571(m,l0,f,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(c)+16)=h
*_i32(a,uint32(l0))=c
l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{d=c
goto a
}
n= *_i32(a,uint32(b))
g=n-1
*_i32(a,uint32(b))=g
if g!=0{d=c
goto a
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0))
d=p
a:return d
b:return 0
}
func Fn1730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,y,z,l,b,A,n,g,B,o,h,p,c,d,q,C int32
var D,r,i,s,j,e,E,f,F,t,G,H,I,u,J,K int32
var v,L int32
var w,N,O,k,P int64
_=N
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
l=l0-8
b= *_i32(a,uint32(l))
if b==0{goto b
}
if l3==0{goto c
}
A= *_i32(a,uint32(l3))
if A!=b{goto c
}
n= *_i32(a,uint32(l3)+4)
if n!=0{t=n
goto h
}
c:w= *_i64(a,uint32(l1)+8)
if w==0{goto i
}
k=w
j:g= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(g+(B|base.I32_wrap_i64(k))<<2))
if o== -1{goto k
}
h=o+g
p= *_i32(a,uint32(h)+24)
if p==l1{j=h
goto d
}
c=h
d=p
l:P= *_i64(a,uint32(c)+16)
if P!=k{goto a
}
if d==0{goto a
}
q= *_i32(a,uint32(d)+16)
C= *_i32(a,uint32(l1)+16)
if q!=C{goto a
}
D=Fn37983(m,d+20,l1+20,q)
a=m.M
if D==0{j=c
goto d
}
a:r= *_i32(a,uint32(c)+12)
if r== -1{goto m
}
i=r+g
s= *_i32(a,uint32(i)+24)
if s!=l1{c=i
d=s
goto l
}
j=i
d:e=j
e:if e!=0{goto n
}
f=0
o:if l3!=0{goto p
}
q:if f==0{goto b
}
t=f
h:G= *_i32(a,uint32(t))
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l0-16,l4)
a=m.M
I=m.ExcPending
if I!=0{goto f
}
if H!=0{goto r
}
u=l4
s:v=u
t:L=m.G0
m.G0=L+32
return v
g:base.Wasm_trap_unreachable()
for{}
b:J=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
v=J
goto t
i:N=Fn13772(m,l1)
a=m.M
O= *_i64(a,uint32(l1)+8)
k=O
goto j
k:e=0
goto e
m:e=0
goto e
n:E= *_i32(a,uint32(e))
f=E
goto o
p:F= *_i32(a,uint32(l))
*_i32(a,uint32(l3)+8)=0
*_i32(a,uint32(l3)+4)=f
*_i32(a,uint32(l3))=F
goto q
f:return 0
r:u=28089048
goto s
}
func Fn1737(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,d,h,b,i,f,k,l,c,n,o,p,q,j,r,g int32
var s,t,u,v,w,x int32
var y int64
e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
d= *_i32(a,uint32(l1)+4)
if d==0{goto b
}
h= *_i32(a,uint32(e)+4)
if h!=0{goto d
}
b=10401464
e:i= *_i32(a,uint32(d)+4)
if i==0{goto f
}
c=i
g:n=int32(*_u16(a,uint32(b)+4))
*_u16(a,uint32(c)+4)=uint16(n)
o=int32(*_u8(a,uint32(b)+6))
*_u8(a,uint32(c)+6)=uint8(o)
p= *_i32(a,uint32(b)+7)
*_i32(a,uint32(c)+7)=p
q= *_i32(a,uint32(b))
if q!=0{goto h
}
c:w=int32(*_u8(a,uint32(e)+24))
*_u8(a,uint32(d)+24)=uint8(w)
x= *_i32(a,uint32(e)+16)
*_i32(a,uint32(d)+16)=x
b:return
d:b=h
goto e
f:f=Fn11435(m)
a=m.M
k=m.ExcPending
if k==0{l= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(f)+8)=l
y= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(f))=y
*_i32(a,uint32(d)+4)=f
c=f
goto g
}
a:return
h:j=Fn11440(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=j
g=0
Fn13253(m,j,g,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c))
u= *_i32(a,uint32(b))
Fn13322(m,t,u,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn1748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,i,j,e,k,l,n,d,o,p,q,r,s,t,f int32
var u,v,w,c int32
var g int64
h=m.G0
b=h-32
m.G0=b
if l1==0{goto c
}
l=int32(*_u8(a,uint32(l1)+8))
if l==10{goto d
}
d=l1
e:o=Fn1766(m,d,b+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto f
}
g= *_i64(a,uint32(b)+24)
if 2147483648<=uint64(g){goto g
}
f= *_i32(a,uint32(l0-16))
u= *_i32(a,uint32(f)+52)
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32,int64,int32))(m,f,g,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=l3
b:m.G0=b+32
return c
c:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=j
e=0
Fn13876(m,e,8506863,b)
a=m.M
k=m.ExcPending
if k==0{c=e
goto b
}
a:return 0
d:n= *_i32(a,uint32(l1))
d=n+8
goto e
f:q= *_i32(a,uint32(l0-16))
r= *_i32(a,uint32(d))
Fn1674(m,q,r,0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=l3
goto b
g: *_i32(a,uint32(b)+16)=2147483647
Fn13880(m,9102204,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
goto b
}
func Fn1983(m*base.Module,l0 int32)int32{a:=m.M
var b,n,h,o,p,i,c,j,q,e,d,f,r,g,k,s int32
var l,t int32
var u int64
b=Fn11470(m,1,16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
u=int64(*_u32(a,uint32(l0)+4))
h=Fn1910(m,u)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=h
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=p
i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=i
if i!=0{goto b
}
c:return b
a:return 0
b:c=4
j=0
d:q= *_i32(a,uint32(l0))
e=q+c
d=4
f= *_i32(a,uint32(e-d))
r= *_i32(a,uint32(e))
g=c+h
k= *_i32(a,uint32(e+d))
*_i32(a,uint32(g+d))=k
*_i32(a,uint32(g))=r
*_i32(a,uint32(g-d))=f
if k&65280!=0{goto e
}
f:l=j+1
t= *_i32(a,uint32(l0)+8)
if uint32(l)<uint32(t){c=c+16
j=l
goto d
}
goto c
e:s= *_i32(a,uint32(f))
*_i32(a,uint32(f))=s+1
goto f
}
func Fn2069(m*base.Module,l0 int32)int32{a:=m.M
var Q,h,R,S,T,U,V,W,d,X,Y,e,Z,aa,p,i int32
var n,ab,q,ac,ad,r,j,s,ae,f,g,t,af,o,u,v int32
var ag,w,ah,x,y,z,k,A,l,B,C,D,E,F,G,b int32
var c,H,I,J,K,L,N,O,P,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av int64
Q=m.G0
h=Q-16
m.G0=h
R= *(*int32)(unsafe.Add(a,_consts[20]))
S=Fn11640(m,R,l0,8418371,3,0,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[20]))
V=Fn11640(m,U,l0,8884994,5,0,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[20]))
X= *_i32(a,uint32(d)+24)
Y= *_i32(a,uint32(d)+16)
e=Fn11462(m,(X-int32(uint32(Y^-1)>>30)&1)<<4+48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn13598(m,e,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=0
*_i32(a,uint32(e)+24)=p
i= *_i32(a,uint32(d)+24)
if i==p{goto b
}
n=e+32
ab=int32(*_u8(a,uint32(d)+19))
if ab&2==0{goto c
}
q= *_i32(a,uint32(d)+216)
if q==0{goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[21]))
ad= *_i32(a,uint32(ac+q))
r=ad
d:j= *_i32(a,uint32(r))
s=j+i<<4
ae=int32(*_u8(a,uint32(d)))
if ae!=1{goto e
}
z=i&3
if z!=0{goto f
}
F=n
G=j
g:if uint32((i-1)&268435455)<3{goto b
}
b=F
c=G
h:ao= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ao
ap= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ap
H=24
aq= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=aq
I=16
ar= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ar
J=40
as= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=as
K=32
at= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=at
L=48
au= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=au
N=56
av= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=av
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
b: *_i32(a,uint32(e)+20)=27974944
ai= *(*int32)(unsafe.Add(a,_consts[20]))
Fn11631(m,ai,e,8418371,3,S)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[20]))
Fn11631(m,ak,e,8884994,5,V)
a=m.M
al=m.ExcPending
if al==0{m.G0=h+16
return e
}
a:return 0
c:r=d+32
goto d
e:f=n
g=j
i:t=4
af= *_i32(a,uint32(g+t))
o= *_i32(a,uint32(g))
u=8
v= *_i32(a,uint32(g+u))
*_i32(a,uint32(f+u))=v
*_i32(a,uint32(f+t))=af
*_i32(a,uint32(f))=o
if v&65280!=0{goto j
}
k:w=12
ah= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=ah
x=16
y=g+x
if y!=s{f=f+x
g=y
goto i
}
goto b
j:ag= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ag+1
goto k
f:k=n
A=z
l=j
l:am= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=am
an= *_i64(a,uint32(l))
*_i64(a,uint32(k))=an
B=16
C=k+B
D=l+B
E=A-1
if E!=0{k=C
A=E
l=D
goto l
}
F=C
G=D
goto g
}
func Fn2095(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,p,q,b,r,s,c,t,u,v int32
var f,g,w,d,h,i,j,x,k,e int64
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
o= *_i32(a,uint32(l0)+16)
Fn1922(m,o-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(q-8))
f= *_i64(a,uint32(b)+8)
g= *_i64(a,uint32(b)+32)
if 0<g{goto c
}
k=f
d:c=b+16
t= *_i32(a,uint32(b))
u=Fn1912(m,t,8,k,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
*_i64(a,uint32(c))=e
*_i32(a,uint32(b))=u
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(b)+8)=8
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
c:w= *_i64(a,uint32(b)+16)
d=w
h=g
e:r= *_i32(a,uint32(b))
Fn13803(m,r+base.I32_wrap_i64(d&(f+4294967295))<<4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=1
j=h-i
if j!=0{d=d+i
h=j
goto e
}
x= *_i64(a,uint32(b)+8)
k=x
goto d
}
func Fn2120(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,b,l,n,o,p,q,r,s,f,c,t,u,v,w int32
var d,g int32
var h,i,j int64
e=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
n=Fn11538(m,l,9511338,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:p= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q-8))
s= *_i32(a,uint32(r))
f=1
h=int64(*_i32(a,uint32(b)+8))
if h<=0{d=f
goto b
}
c=p
i=h+1
e:t=Fn1942(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn1943(m,s,c,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto f
}
d=0
b:if d!=0{goto g
}
g=2
h: *_i32(a,uint32(l1)+8)=g
goto d
f:j=i-1
if 2<=j{c=c+16
i=j
goto e
}
d=f
goto b
g:g=3
goto h
}
func Fn2159(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,c,q,r,s,g,h,t,d,u int32
var v,w,e,x,y,z,A,f,B,C,i int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,8391991,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o-8))
c= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(c)+8))
if base.B2i32(q==7)==0{goto e
}
f:u= *_i32(a,uint32(p))
v=Fn1939(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=Fn11470(m,1,4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e))=v
Fn1980(m,e,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=e
g:if f!=0{goto h
}
i=1
i: *_i32(a,uint32(l1)+8)=i
goto d
j:z= *(*int32)(unsafe.Add(a,_consts[23]))
Fn1920(m,z,8522245,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
goto g
e:r=int32(*_u8(a,uint32(c)+8))
if r!=8{goto k
}
s= *_i32(a,uint32(c))
g= *_i32(a,uint32(s)+16)
h= *(*int32)(unsafe.Add(a,_consts[22]))
if g==h{goto l
}
t=Fn13700(m,g,h)
a=m.M
d=t
b:if d==0{goto j
}
goto f
k:d=0
goto b
l:d=1
goto b
h:B=Fn1997(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=B
i=776
goto i
}
func Fn2184(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,t,u,v,c,f,e,g,h,i int32
var j,k,d,w,x,y,z int32
var l int64
n=m.G0
b=n-32
m.G0=b
*_i64(a,uint32(b)+24)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
p=Fn11538(m,o,8805266,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
l= *_i64(a,uint32(b)+24)
if l<0{goto c
}
t= *_i32(a,uint32(l0)+16)
Fn1984(m,t-80)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(v-80))
f= *_i32(a,uint32(b)+24)
if 8<=uint32(f){goto d
}
d=8
e:w= *_i32(a,uint32(c)+4)
if uint32(w)<uint32(d){goto f
}
b:m.G0=b+32
return
a:return
c: *_u32(a,uint32(b))=uint32(l)
r= *(*int32)(unsafe.Add(a,_consts[24]))
Fn1920(m,r,8758513,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:e=1
g=f-e
h=int32(uint32(g)>>(uint(e)%32))|g
i=int32(uint32(h)>>2)|h
j=int32(uint32(i)>>4)|i
k=int32(uint32(j)>>8)|j
d=int32(uint32(k)>>16)|k+e
goto e
f:x= *_i32(a,uint32(c))
y=Fn11463(m,x,d<<4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+4)=d
*_i32(a,uint32(c))=y
goto b
}
func Fn2361(m*base.Module,l0 int32)int32{c:=m.M
var i,g,j,a,k,h,d,p,e,q,l,f,n,o,b int32
i=0
g= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if g==i{goto c
}
j=l0+20
a=j
k=i
d:h=1
d=int32(*(*int8)(unsafe.Add(c,uint32(a))))
if uint32((d-48)&255)<10{f=h
goto b
}
if uint32((d|32-97)&255)<26{f=h
goto b
}
p=Fn37982(m,9362297,d,17)
c=m.M
if p!=0{f=h
goto b
}
e=0
if uint32(g-3)<uint32(k){b=e
goto a
}
if d!=37{b=e
goto a
}
q=int32(*(*uint8)(unsafe.Add(c,uint32(a)+1)))
if 9<uint32((q-48)&255){b=e
goto a
}
l=int32(*(*uint8)(unsafe.Add(c,uint32(a)+2)))
if base.B2i32(uint32(l-48)<10)|base.B2i32(uint32(l|32-97)<6)==0{b=e
goto a
}
f=3
b:n=a+f
o=n-j
if uint32(o)<uint32(g){a=n
k=o
goto d
}
b=1
a:return b
c:return 1
}
func Fn2444(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,n,w,c,x,d,b,y,h,e,z,o,A,i,j,p int32
var q,r,f,s,g,t,B,k,C,D,u,E,l,F,G,H int32
v= *_i32(a,uint32(l0)+28)
if v!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[25]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto e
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
w=m.ExcPending
if w!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
B= *_i32(a,uint32(d))
k=B
c:C= *_i32(a,uint32(k-8))
D= *_i32(a,uint32(C)+uint32(_consts[26]))
if D!=0{goto l
}
u=2
m: *_i32(a,uint32(l1)+8)=u
return
k:E= *(*int32)(unsafe.Add(a,_consts[25]))
l=E
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
A= *_i32(a,uint32(e)+328)
i=A
j=o-1
o:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=q
goto b
n:t=0
goto j
l:u=3
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
}
func Fn2446(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,n,w,c,x,d,b,y,h,e,z,o,A,i,j,p int32
var q,r,f,s,g,t,B,k,C,D,E,u,F,l,G,H int32
var I int32
v= *_i32(a,uint32(l0)+28)
if v!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[25]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto e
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
w=m.ExcPending
if w!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
B= *_i32(a,uint32(d))
k=B
c:C= *_i32(a,uint32(k-8))
D=Fn2746(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto l
}
u=2
m: *_i32(a,uint32(l1)+8)=u
return
k:F= *(*int32)(unsafe.Add(a,_consts[25]))
l=F
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
A= *_i32(a,uint32(e)+328)
i=A
j=o-1
o:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=q
goto b
n:t=0
goto j
l:u=3
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
}
func Fn2629(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,d,e,h,i,j int32
c=Fn11474(m,36)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
d:return 0
b: *_i32(a,uint32(b)+20)=l2
*_i64(a,uint32(b)+12)=1
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(c)+32)=b
*_i32(a,uint32(c)+8)=1778
*_i32(a,uint32(c))=1779
*_i32(a,uint32(c)+24)=1780
*_i32(a,uint32(c)+20)=1781
*_i32(a,uint32(c)+16)=1782
*_i32(a,uint32(c)+12)=1783
*_i32(a,uint32(c)+4)=1784
return c
a:return 0
c:b=Fn11474(m,24)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto e
}
f:Fn11415(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto d
e:if l1!=0{goto g
}
d=0
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+4)=d
e=Fn11474(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b))=e
if e!=0{goto b
}
*_i32(a,uint32(b)+8)=0
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto f
g: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=l0
goto b
}
func Fn2716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,j,b,d,e,k,h,f,c,i int32
g=0
j= *_i32(a,uint32(l0)+uint32(_consts[26]))
if j!=g{return l2<<8+l1<<16+l3+l4<<24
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
*_i32(a,uint32(c)+uint32(_consts[27]))=l4
*_i32(a,uint32(c+3088))=0
i=f
d:return i
a:d=l0+3088
e=g
e:k= *_i32(a,uint32(d))
if k!=0{goto f
}
h=e+1
if b!=h{d=d+4
e=h
goto e
}
if b==256{i= -1
goto d
}
goto b
f:f=e
goto c
}
func Fn2833(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,f,g,h,i,j,k,l,n,e,o,p,q int32
var d int64
c=m.G0
b=c+ -64
m.G0=b
f=1
*_u8(a,uint32(b)+47)=uint8(f)
g= *_i32(a,uint32(l0)+28)
h= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+28)=c+ -17
*_i32(a,uint32(b)+24)=c+ -16
*_i32(a,uint32(b)+16)=c+ -4
i=Fn11538(m,g,9136251,c+-48)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
d= *_i64(a,uint32(b)+48)
if 137438953408<=uint64(d){goto c
}
l= *_i32(a,uint32(b)+60)
n= *_i32(a,uint32(l))
e=n-16
o=int32(*_u8(a,uint32(b)+47))
if o==1{goto d
}
Fn14184(m,e,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b- -64
return
a:return
c: *_i64(a,uint32(b))=277025390591
Fn11511(m,2,9106312,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:Fn14183(m,e,d,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn2914(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,n,f,g,c,h,o int32
var i,j,k,l int64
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
d=int32(*_u8(a,uint32(b)+8))
if d==10{goto c
}
f=b
g=d
d:if g&255==4{goto e
}
h=0
Fn10898(m,h,8192,9435162,h)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
i=0
*_i64(a,uint32(l0)+8)=i
*_i64(a,uint32(l0))=i
goto a
c:e= *_i32(a,uint32(b))
n=int32(*_u8(a,uint32(e)+16))
f=e+8
g=n
goto d
e:c= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+12)=c
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=c
goto a
f:return
}
func Fn3024(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,e,c,d,o,f,p,q,r int32
var s int32
_=r
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j= *_i32(a,uint32(l0)+16)
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
n= *_i32(a,uint32(j-24))
e= *_i32(a,uint32(n))
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto c
}
d:p=0
*_u8(a,uint32(c+f))=uint8(p)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
q= *_i32(a,uint32(l1))
r=Fn13293(m,q,8701213,4,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e:m.G0=b+16
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return
c:base.MemoryCopy(m,f,e,c)
goto d
}
func Fn3059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,c,i,j,b,f,k,g,l,d,n,o,s,t,u,v int32
var w,x,y,z,p,h,A,B,C,q,D,e int32
r=m.G0
c=r-16
m.G0=c
*_i32(a,uint32(c)+12)=0
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l2))
if j!=0{goto f
}
g:if l5!=0{goto h
}
c:q=2
if l4==0{e=q
goto b
}
D= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l4))=D
e=q
b:m.G0=c+16
return e
f:b=j
i:f= *_i32(a,uint32(b)+4)
if f!=0{goto j
}
g= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+8)
if l==0{d=g
goto d
}
*_i32(a,uint32(l))=g
d=g
d:if d==0{goto k
}
o=d
l: *_i32(a,uint32(o)+4)=f
m: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
s= *(*int32)(unsafe.Add(a,_consts[29]))
if s!=0{goto e
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(b)+16)
v=int32(*_u16(a,uint32(l0)+80))
w=Fn3060(m,i,l0,l3,t,u,c+12,v&1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto e
}
Fn11124(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=0
goto b
j:k= *_i32(a,uint32(b))
*_i32(a,uint32(f))=k
d=k
goto d
k:n= *_i32(a,uint32(b)+8)
if n==0{goto m
}
o=n
goto l
e:Fn11124(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p= *_i32(a,uint32(l2))
if p!=0{b=p
goto i
}
goto g
a:return 0
h:h=0
A=int32(*_u16(a,uint32(l0)+80))
B=Fn3060(m,i,l0,l3,h,h,c+12,A&1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{e=h
goto b
}
goto c
goto c
}
func Fn3220(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,b,i,j,k,l,e,n,o,p,c,q,r,f,s int32
var g int32
d=0
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+12
if k==8{goto c
}
e=0
d:n=Fn11539(m,j,e,9242667,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(p))
Fn3096(m,c-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c-24))
if r==0{goto e
}
g= *_i32(a,uint32(c-12))
if g== -1{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:f=0
Fn13876(m,f,8656298,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32){a:=m.M
var d,b,g,h,i,e,f,j,k,l,n,o,p,q,r,s int32
var t,u int32
var c int64
d=base.I32_wrap_i64(l3)
b=l0+4
g= *_i32(a,uint32(b))
if g<=0{goto b
}
e= -1
c:f=e
d:j= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[31]))=j
k= *_i32(a,uint32(l0)+4)
if 0<k{goto e
}
c=base.I64_extend_i32_s(f)
n=Fn37990(m,l4,8683834)
a=m.M
if n==0{goto f
}
q=Fn37990(m,l4,8424339)
a=m.M
if q==0{goto g
}
t=Fn37997(m,l4)
a=m.M
Fn11550(m,l1,l4,t,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:if 24<=uint32(d){goto h
}
h=Fn31686(m,l2,d,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=h
goto c
h: *_i32(a,uint32(b))=1
f= -1
goto d
a:return
e:Fn3104(m,l0,8684371)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
f:o=Fn37997(m,l4)
a=m.M
Fn11550(m,l1,l4,o,c-1900)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
g:r=Fn37997(m,l4)
a=m.M
Fn11550(m,l1,l4,r,c-1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
}
func Fn3306(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,d,l,n,o,p,e,q,r,s,f,t,c int32
var g,u,v,w,x,y,h int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+12
if o==8{goto d
}
e=0
e:q=Fn11539(m,n,e,9242667,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(s))
Fn3096(m,f-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto f
}
v= *_i32(a,uint32(c))
w= *_i32(a,uint32(v)+36)
x=m.T0[w].(func(*base.Module,int32)int32)(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto g
}
h=2
h: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=l0+16
goto e
f:g=0
Fn13876(m,g,8927173,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:h=3
goto h
}
func Fn3410(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,b,i,j,k,l,d,n,o,p,e,f,q,r,g int32
var s,t,u,v int32
c=0
h=m.G0
b=h-32
m.G0=b
*_i32(a,uint32(b)+20)=c
Fn3096(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if k==8{goto c
}
d=0
d:n=Fn11539(m,j,d,8603560,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(p))
f=e-32
Fn3096(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(e-24))
if r==0{goto e
}
t= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(b)+24)
Fn3411(m,f,t,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=l0+16
goto d
e:g=0
Fn13876(m,g,8656438,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3475(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,b,d,q,f,g,h,r,i,j,s,e,c,t int32
var u,v,w,k,x int32
var y,z,l int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(b)+40)
if d<=0{goto a
}
q= *_i32(a,uint32(b)+48)
f=int32(*_u16(a,uint32(q+d<<1-2)))
if 55295<uint32(f){goto a
}
*_i32(a,uint32(l0)+116)=f
g=d-1
*_i32(a,uint32(b)+40)=g
e=g
c=b
d:t= *_i32(a,uint32(c)+28)
if e<=t{goto e
}
u= *_i32(a,uint32(c)+52)
v= *_i32(a,uint32(u)+40)
z=m.T0[v].(func(*base.Module,int32)int64)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
l=z
f:k=base.I32_wrap_i64(l)
g:x=m.G0
m.G0=x+32
return k
c:base.Wasm_trap_unreachable()
for{}
a:h=Fn35790(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0)+116)=h
i= -1
if h==i{k=i
goto g
}
j= *_i32(a,uint32(l0)+112)
s= *_i32(a,uint32(j)+40)
e=s
c=j
goto d
b:return 0
e:y= *_i64(a,uint32(c)+32)
l=y+base.I64_extend_i32_u(e)
goto f
}
func Fn3476(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,b,d,q,r,f,g,h,s,i,j,t,e,c int32
var u,v,w,x,k,y int32
var z,A,l int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(b)+40)
q= *_i32(a,uint32(b)+44)
if q<=d{goto a
}
r= *_i32(a,uint32(b)+48)
f=int32(*_u16(a,uint32(r+d<<1)))
if 55295<uint32(f){goto a
}
*_i32(a,uint32(l0)+116)=f
g=d+1
*_i32(a,uint32(b)+40)=g
e=g
c=b
d:u= *_i32(a,uint32(c)+28)
if e<=u{goto e
}
v= *_i32(a,uint32(c)+52)
w= *_i32(a,uint32(v)+40)
A=m.T0[w].(func(*base.Module,int32)int64)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
l=A
f:k=base.I32_wrap_i64(l)
g:y=m.G0
m.G0=y+32
return k
c:base.Wasm_trap_unreachable()
for{}
a:h=Fn35789(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0)+116)=h
i= -1
if h==i{k=i
goto g
}
j= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(j)+40)
e=t
c=j
goto d
b:return 0
e:z= *_i64(a,uint32(c)+32)
l=z+base.I64_extend_i32_u(e)
goto f
}
func Fn3682(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,c,d,p,q,r,e,f int32
var s,t,u int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
i= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=i
j= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
k=Fn11538(m,h,9241041,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
n= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(n))
c= *_i32(a,uint32(o-24))
if c==0{goto c
}
q= *_i32(a,uint32(b)+24)
r= *_i32(a,uint32(q))
e= *_i32(a,uint32(r-8))
if e==0{goto d
}
t=Fn35958(m,c,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
b:m.G0=b+32
return
a:return
c:d=0
Fn13876(m,d,9048938,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
d:f=0
Fn13876(m,f,9048812,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3843(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,e,l,n,o,c,p,q,f,r,s,d,b,t,u int32
var v,w,x,g,y,h,i,z,A,B int32
j= *_i32(a,uint32(l1)+56)
if j!=10{c=l1
goto b
}
Fn3865(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=Fn3864(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e!=0{c=e
goto b
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+52)
return base.B2i32(o!=0)
b:p= *_i32(a,uint32(l0)+20)
q=int32(*_u8(a,uint32(p)+51))
if q!=1{d=c
goto c
}
f=Fn3844(m,l0,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f!=0{d=f
goto c
}
s=0
*_u8(a,uint32(l0)+160)=uint8(s)
*_i32(a,uint32(l0)+164)=2
return 1
a:return 0
c:b= *_i32(a,uint32(l0)+32)
t=int32(*_u8(a,uint32(b)+8))
if t==1{goto d
}
h=b-12
*_i32(a,uint32(l0)+32)=h
i= *_i32(a,uint32(l0)+20)
z= *_i32(a,uint32(h))
*_i32(a,uint32(i)+4)=z
A= *_i32(a,uint32(b-8))
*_i32(a,uint32(i)+16)=A
return 1
e:B=0
*_u8(a,uint32(l0)+160)=uint8(B)
*_i32(a,uint32(l0)+164)=2
return 1
d:u= *_i32(a,uint32(d)+56)
if u!=28{goto f
}
g=b
g: *_i32(a,uint32(l0)+32)=g-12
y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(y)+4)=2682
return 1
f:v=Fn3844(m,l0,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto e
}
x= *_i32(a,uint32(l0)+32)
g=x
goto g
}
func Fn3884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,e,f,g,d,h,i,j,k int32
b=l2+1
if uint32(l3)<=uint32(b){goto b
}
c=int32(*_u8(a,uint32(b)))
if uint32((c-48)&255)<=9{goto c
}
if c!=46{goto a
}
d=l2+2
if uint32(l3)<=uint32(d){goto d
}
h=int32(*_u8(a,uint32(d)))
if 9<uint32((h-48)&255){goto a
}
i=1
*_u8(a,uint32(l1)+25)=uint8(i)
j=Fn3885(m,l0,l1,b,l3)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return j
b: *_i32(a,uint32(l1)+12)=43
*_i32(a,uint32(l1)+56)=12
*_i32(a,uint32(l1)+4)=1
return b
c:e=1
*_u8(a,uint32(l1)+25)=uint8(e)
f=Fn3885(m,l0,l1,b,l3)
a=m.M
g=m.ExcPending
if g==0{return f
}
e:return 0
a: *_i32(a,uint32(l1)+12)=43
*_i32(a,uint32(l1)+56)=12
*_i32(a,uint32(l1)+4)=1
return b
d: *_i32(a,uint32(l1)+12)=43
*_i32(a,uint32(l1)+56)=12
*_i32(a,uint32(l1)+4)=1
return b
}
func Fn3935(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,i,j,c,k,l,n,o,d,p,e,q,r int32
_,_,_=i,l,q
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l1)+4)
switch g-5{case 0:goto d
default:case 13:goto e
}
b:o= *_i32(a,uint32(l0)+64)
if o==0{goto f
}
d= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1)+72)=d
*_i32(a,uint32(d)+68)=l1
*_i32(a,uint32(l0)+68)=l1
g: *_i32(a,uint32(l1)+64)=l0
p= *_i32(a,uint32(f)+80)
e= *_i32(a,uint32(p))
if e!=0{goto h
}
c:return
d:c= *_i32(a,uint32(l0)+76)
if c!=0{goto i
}
j: *_i32(a,uint32(l0)+76)=l1
goto b
e:b= *_i32(a,uint32(l0)+72)
if b!=0{goto k
}
l: *_i32(a,uint32(l0)+72)=l1
goto b
k:Fn3922(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn3920(m,b)
a=m.M
j=m.ExcPending
if j==0{goto l
}
a:return
i:Fn3922(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn3920(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto j
f: *_i32(a,uint32(l0)+68)=l1
*_i32(a,uint32(l0)+64)=l1
goto g
h:q=m.T0[e].(func(*base.Module,int32)int32)(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn4161(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,n,o,p,q,i,b,j,r,s,k,t,e,l int32
var d int32
var c int64
*_i32(a,uint32(l0)+124)=0
f=1
*_u8(a,uint32(l0)+128)=uint8(f)
g= *(*int32)(unsafe.Add(a,_consts[36]))
h=g+f
c:n= *_i32(a,uint32(l0))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if uint32(o)<uint32(h){goto c
}
q=0
*_u8(a,uint32(l0)+128)=uint8(q)
i= *_i32(a,uint32(l0)+124)
if i!=0{d=i
goto a
}
b= *_i32(a,uint32(l0)+32)
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
j= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(j)+40)=1
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+8)
k=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,l0,j,r)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+32)=k
e= *_i32(a,uint32(l0)+124)
if k!=0{d=e
goto a
}
if e!=0{d=e
goto a
}
l=1
*_i32(a,uint32(l0)+124)=l
d=l
a:return d
b:return 0
}
func Fn4179(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,e,c,h,i,p,q,r,f,j,k,b,l,s,t int32
var u,v,w,n,x,y,z,A,B,o,C,D int32
g= *_i32(a,uint32(l0)+52)
d=l2-l1
if d!=0{goto a
}
b:k=g+d
c:b=k
d:if b==0{goto e
}
y=int32(*_u8(a,uint32(b)))
if y==0{goto f
}
*_i32(a,uint32(l0)+52)=b
return l2
a:e=l1
c=g
h=d
g:i=int32(*_u8(a,uint32(c)))
if i==0{k=c
goto c
}
p=int32(*_u8(a,uint32(i)+uint32(_consts[37])))
q=int32(*_u8(a,uint32(e)))
r=int32(*_u8(a,uint32(q)+uint32(_consts[37])))
if p!=r{goto h
}
f=1
j=h-f
if j!=0{e=e+f
c=c+f
h=j
goto g
}
goto b
h:b=0
goto d
e:l= *_i32(a,uint32(l0)+32)
s= *_i32(a,uint32(l)+28)
t= *_i32(a,uint32(l0)+40)
Fn4151(m,l,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto i
}
v= *_i32(a,uint32(l0)+44)
Fn3912(m,v,l1,19)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0))=3109
n= *_i32(a,uint32(l0)+32)
x= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=x|4
return l1
}
i:return 0
f:z= *_i32(a,uint32(l0)+32)
A= *_i32(a,uint32(z)+28)
B= *_i32(a,uint32(l0)+52)
o=l1+(b-B)
*_i32(a,uint32(A)+4)=o
*_i32(a,uint32(l0))=3107
C= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(C)+28)
*_i32(a,uint32(D)+16)=21377408
return o+1
}
func Fn4180(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,e,c,h,i,p,q,r,f,j,k,b,l,s,t int32
var u,v,w,n,x,y,z,A,B,o,C,D int32
g= *_i32(a,uint32(l0)+52)
d=l2-l1
if d!=0{goto a
}
b:k=g+d
c:b=k
d:if b==0{goto e
}
y=int32(*_u8(a,uint32(b)))
if y==0{goto f
}
*_i32(a,uint32(l0)+52)=b
return l2
a:e=l1
c=g
h=d
g:i=int32(*_u8(a,uint32(c)))
if i==0{k=c
goto c
}
p=int32(*_u8(a,uint32(i)+uint32(_consts[37])))
q=int32(*_u8(a,uint32(e)))
r=int32(*_u8(a,uint32(q)+uint32(_consts[37])))
if p!=r{goto h
}
f=1
j=h-f
if j!=0{e=e+f
c=c+f
h=j
goto g
}
goto b
h:b=0
goto d
e:l= *_i32(a,uint32(l0)+32)
s= *_i32(a,uint32(l)+28)
t= *_i32(a,uint32(l0)+40)
Fn4151(m,l,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto i
}
v= *_i32(a,uint32(l0)+44)
Fn3912(m,v,l1,19)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0))=3109
n= *_i32(a,uint32(l0)+32)
x= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=x|4
return l1
}
i:return 0
f:z= *_i32(a,uint32(l0)+32)
A= *_i32(a,uint32(z)+28)
B= *_i32(a,uint32(l0)+52)
o=l1+(b-B)
*_i32(a,uint32(A)+4)=o
*_i32(a,uint32(l0))=3108
C= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(C)+28)
*_i32(a,uint32(D)+16)=21377768
return o+1
}
func Fn4379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var j,k,l,n,o,p,a,e,q,c,d,f,g,r,s,h int32
var i,t,u int32
_=t
j= *(*int32)(unsafe.Add(b,uint32(l1)))
if 2<=uint32(j-1){goto c
}
n= *(*int32)(unsafe.Add(b,uint32(l1)+4))
o= *(*int32)(unsafe.Add(b,uint32(l1)+8))
p=m.G0
a=p-4112
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[38])))=24
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[39])))=a+4096
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[40])))=a
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[41])))=a
e=Fn4338(m,l0,n,o,3214,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{goto d
}
h=e
e:i= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[40])))
if a!=i{goto f
}
b:m.G0=a+4112
return h
c:k=Fn4380(m,l1,l2)
b=m.M
l=m.ExcPending
if l==0{return k
}
a:return 0
d:c= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[41])))
d= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[40])))
if uint32(d)<uint32(c){goto g
}
g=c
h:r=Fn9718(m,d,g-d,l2)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
h=r
goto e
g:f=c-1
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[41])))=f
g=f
goto h
f:t=Fn4330(m,i)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn4607(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,c,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,d,b,w,x,y,z,e,A,B,C,D int32
_,_,_,_,_=k,p,t,y,B
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0)+28)
if c&65280!=0{goto e
}
d=c
f:if d&255!=1{goto b
}
b= *_i32(a,uint32(l0)+32)
if base.B2i32(b!=35)&base.B2i32(9<uint32(b-48))!=0{goto b
}
w= *_i32(a,uint32(l0)+24)
x= *_i32(a,uint32(l0)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,b,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b: *_i64(a,uint32(l0)+28)=0
e= *_i32(a,uint32(l0)+20)
if e!=0{goto g
}
c:D=m.G0
m.G0=D+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:i= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(l0)+16)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,27,i)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+16)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,40,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+16)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,66,r)
a=m.M
u=m.ExcPending
if u==0{v=int32(*_u8(a,uint32(l0)+28))
d=v
goto f
}
a:return 0
g:A= *_i32(a,uint32(l0)+24)
B=m.T0[e].(func(*base.Module,int32)int32)(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn4617(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,k,e,l,n,o,p,d,q,r,s,t,u,v int32
var w,x,y,z,A,B,c,f,C,D,E,b,g,F int32
_=D
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l0)+29))
e=k<<8
if e==0{goto c
}
if e==1280{goto e
}
d= -1
q= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(l0)+16)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,27,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<0{b=d
goto b
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(l0)+16)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,40,u)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<0{b=d
goto b
}
y= *_i32(a,uint32(l0)+24)
z= *_i32(a,uint32(l0)+16)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,66,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{b=d
goto b
}
c:c=0
*_i32(a,uint32(l0)+28)=c
f= *_i32(a,uint32(l0)+20)
if f==c{b=c
goto b
}
C= *_i32(a,uint32(l0)+24)
D=m.T0[f].(func(*base.Module,int32)int32)(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=c
b:g=b
f:F=m.G0
m.G0=F+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,15,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto c
}
g= -1
goto f
a:return 0
}
func Fn5205(m*base.Module,l0 int32){a:=m.M
var n,o,p,c,q,r,s,d,e,t,H,u,I,v,f,w int32
var g,J,K,b,x,y,L,z,A,B,h,i,C,N,D,O int32
var E,j,F,k,P,Q,l,R,S,G,T int32
n= *_i32(a,uint32(l0)+16)
o= *(*int32)(unsafe.Add(a,_consts[42]))
p= *_i32(a,uint32(o)+260)
c= *_i32(a,uint32(p)+16)
if n==c{goto g
}
b=n
x=o
h:y= *_i32(a,uint32(x)+264)
L= *_i32(a,uint32(y)+16)
if L==b{goto i
}
j:P= *_i32(a,uint32(l0)+4)
if P&352!=320{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[43]))
l=Fn13305(m,Q,base.I64_extend_i32_u(l0))
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S=int32(*_u8(a,uint32(l)+8))
if S!=1{goto a
}
k:G=Fn13884(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if uint32(G)<3{goto k
}
*_i32(a,uint32(l)+8)=4
*_i64(a,uint32(l))=base.I64_extend_i32_u(G)
a:return
g:q=20
r=l0+q
s=p+q
if r==s{goto l
}
if c==0{goto c
}
d=r
e=s
t=c
m:H=int32(*_u8(a,uint32(d)))
u=int32(*_u8(a,uint32(H)+uint32(_consts[44])))
I=int32(*_u8(a,uint32(e)))
v=int32(*_u8(a,uint32(I)+uint32(_consts[44])))
if u==v{goto n
}
g=u-v
d:if g==0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[42]))
K= *_i32(a,uint32(l0)+16)
b=K
x=J
goto h
l:g=0
goto d
c:g=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto d
n:f=1
w=t-f
if w!=0{d=d+f
e=e+f
t=w
goto m
}
goto c
i:z=20
A=l0+z
B=y+z
if A==B{goto o
}
if b==0{goto e
}
h=A
i=B
C=b
p:N=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(N)+uint32(_consts[44])))
O=int32(*_u8(a,uint32(i)))
E=int32(*_u8(a,uint32(O)+uint32(_consts[44])))
if D==E{goto q
}
k=D-E
f:if k==0{goto a
}
goto j
o:k=0
goto f
e:k=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto f
q:j=1
F=C-j
if F!=0{h=h+j
i=i+j
C=F
goto p
}
goto e
b:return
}
func Fn5423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,i,j,g,k,l,n,o,b,p,d,q,r,s,h,t int32
var c int32
var e,u int64
if l1==0{goto c
}
j=int32(*_u8(a,uint32(l1)+8))
switch j-4{case 0:goto d
default:case 2:goto e
}
b=Fn13649(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto f
}
d=Fn5418(m,l0,b,l2,0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{c=d
goto b
}
s= *_i32(a,uint32(b))
h=s-1
*_i32(a,uint32(b))=h
if h!=0{c=d
goto b
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=d
b:return c
c:f=0
Fn13876(m,f,8506832,f)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
e:l= *_i32(a,uint32(l1))
n=Fn5418(m,l0,l,l2,0,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
d:g= *_i32(a,uint32(l0-8))
*_i32(a,uint32(l3)+8)=1
e= *_i64(a,uint32(l1))
if e<0{c=l3
goto b
}
u=int64(*_i32(a,uint32(g)+32))
if u<=e{c=l3
goto b
}
Fn5384(m,g,l3,base.I32_wrap_i64(e),0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return l3
f:return 0
}
func Fn5459(m*base.Module,l0 int32)int32{a:=m.M
var b,d,k,e,l,n,o,p,f,q,r,g,s,c,t,u int32
var v,w,x,h,y,z,A,B,i,C,D,E int32
var j,F int64
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b))
k= *_i32(a,uint32(d))
e= *_i32(a,uint32(k))
l= *_i32(a,uint32(e)+864)
n= *_i32(a,uint32(l)+124)
j=m.T0[n].(func(*base.Module,int32)int64)(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if j== -1{goto b
}
*_i64(a,uint32(l0)+72)=j
return 1
a:return 0
b:p= *_i32(a,uint32(d))
f= *_i32(a,uint32(p))
q= *_i32(a,uint32(f)+864)
r=int32(*_u8(a,uint32(d)+4))
if r&4!=0{goto c
}
g=24
d:s= *_i32(a,uint32(q+g))
c=m.T0[s].(func(*base.Module,int32)int32)(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{goto e
}
w= *_i32(a,uint32(c)+56)
F=m.T0[w].(func(*base.Module,int32)int64)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(l0)+72)=F
h= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(h)+60)
z=m.T0[y].(func(*base.Module,int32)int32)(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn5374(m,l0,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(i)+88)
D=m.T0[C].(func(*base.Module,int32)int32)(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+8)=D
return 1
c:g=28
goto d
e:u= *_i32(a,uint32(l0)+64)
Fn5440(m,u,l0,9121488,142)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
}
func Fn5498(m*base.Module,l0 int32)int32{a:=m.M
var h,q,i,b,f,r,g,s,j,c,k,t,l,u,v,n int32
var d,o,w,x,y,e,z,p,A int32
h=Fn5497(m,9192587,l0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
i= *_i32(a,uint32(l0)+4)
if h!=0{goto e
}
d= *_i32(a,uint32(i))
o=4
if d==0{e=o
goto a
}
w= *_i32(a,uint32(d)+256)
if w!=0{e=o
goto a
}
x= *_i32(a,uint32(d)+260)
if x!=0{e=1
goto a
}
y= *_i32(a,uint32(d)+264)
e=y
a:z=int32(*_u8(a,uint32(l0)+16))
if e!=0{goto f
}
p=0
g:A=z&239|p
*_u8(a,uint32(l0)+16)=uint8(A)
b:return h
c:return 0
e:b= *_i32(a,uint32(i)+36)
if b==0{goto b
}
f= *_i32(a,uint32(b)+20)
if f==0{goto b
}
r= *_i32(a,uint32(b)+8)
g=r<<2&16
s= *_i32(a,uint32(b)+16)
j=32
c=s+((j-g)*f+g)-j
k=f
h:t=int32(*_u8(a,uint32(c+8)))
if t==0{goto d
}
l= *_i32(a,uint32(c))
u= *_i32(a,uint32(l)+16)
if u<0{goto d
}
Fn13501(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
d:n=k-1
if n!=0{c=c+(g| -32)
k=n
goto h
}
goto b
f:p=16
goto g
}
func Fn5847(m*base.Module,l0 int32){a:=m.M
var S,g,T,j,k,u,v,l,w,f,h,x,n,b,y,z int32
var A,B,o,c,C,p,q,r,s,t,D,i,U int32
var E,F,V,W,X,Y,Z,aa,ab,ac,e,G,d,ad,H,ae int64
var I,af,J,ag,K,ah,L,ai,N,aj,O,ak,P,Q,R int64
S=m.G0
g=S-4096
m.G0=g
T= *_i32(a,uint32(l0)+104)
j= *_i32(a,uint32(T))
if j!=0{goto g
}
i= *_i32(a,uint32(l0)+48)
P= *_i64(a,uint32(i)+8)
if P==0{goto h
}
R=P
i: *_u16(a,uint32(l0)+120)=uint16(R)
j:m.G0=g+4096
return
g:k= *_i32(a,uint32(j)+16)
u=4096
v= *_i32(a,uint32(l0)+48)
l= *_i32(a,uint32(v)+16)
w=k+l
if uint32(u)<=uint32(w){goto k
}
f=w
l:if uint32(k)<uint32(f){goto m
}
h=f
n:if h!=0{goto o
}
p:x=f-h
if uint32(x)<uint32(l){goto q
}
n=l
r:if n!=0{goto s
}
t:E=5381
if 8<=uint32(f){goto u
}
c=g
C=f
d=E
v:switch C-1{case 0:D=c
N=d
goto a
case 1:t=c
L=d
goto b
case 2:s=c
K=d
goto c
case 3:r=c
J=d
goto d
case 4:q=c
I=d
goto e
case 5:p=c
H=d
goto f
case 6:goto w
default:O=d
}
x:ak=O|int64(-9223372036854775807-1)
*_u16(a,uint32(l0)+120)=uint16(ak)
goto j
k:f=u
goto l
m:h=k
goto n
o:base.MemoryCopy(m,g,j+20,h)
goto p
q:n=x
goto r
s:base.MemoryCopy(m,h+g,v,n)
goto t
u:b=g
y=f
F=E
y:z=7
V=int64(*_i8(a,uint32(b+z)))
W=int64(*_i8(a,uint32(b+6)))
X=int64(*_i8(a,uint32(b+5)))
Y=int64(*_i8(a,uint32(b+4)))
Z=int64(*_i8(a,uint32(b+3)))
aa=int64(*_i8(a,uint32(b+2)))
ab=int64(*_i8(a,uint32(b+1)))
ac=int64(*_i8(a,uint32(b)))
e=33
G=V+(W+(X+(Y+(Z+(aa+(ab+(ac+F*e)*e)*e)*e)*e)*e)*e)*e
A=8
B=b+A
o=y-A
if uint32(z)<uint32(o){b=B
y=o
F=G
goto y
}
c=B
C=o
d=G
goto v
a:aj=int64(*_i8(a,uint32(D)))
O=aj+N*33
goto x
b:ai=int64(*_i8(a,uint32(t)))
D=t+1
N=ai+L*33
goto a
c:ah=int64(*_i8(a,uint32(s)))
t=s+1
L=ah+K*33
goto b
d:ag=int64(*_i8(a,uint32(r)))
s=r+1
K=ag+J*33
goto c
e:af=int64(*_i8(a,uint32(q)))
r=q+1
J=af+I*33
goto d
f:ae=int64(*_i8(a,uint32(p)))
q=p+1
I=ae+H*33
goto e
w:ad=int64(*_i8(a,uint32(c)))
p=c+1
H=ad+d*33
goto f
h:U= *_i32(a,uint32(i)+16)
Q=Fn13773(m,i+20,U)
a=m.M
*_i64(a,uint32(i)+8)=Q
R=Q
goto i
}
func Fn5871(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,i,j,d,k,e,f,g,l int32
var n,b,h,o int64
c=0
base.MemoryFill(m,l2,c,int32(144))
i=int32(*_u8(a,uint32(l1)+122))
if i&8==c{n=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(l2)+48)=n
j= *_i32(a,uint32(l1)+16)
d=j&511|32768
*_i32(a,uint32(l2)+24)=d
f=d
g=l1+4
}else{k= *_i32(a,uint32(l1)+16)
e=k&511|16384
*_i32(a,uint32(l2)+24)=e
f=e
g=l1+4
}
b=int64(*_u32(a,uint32(g)))
*_i64(a,uint32(l2)+88)=b
*_i64(a,uint32(l2)+104)=b
*_i64(a,uint32(l2)+72)=b
l=int32(*_u8(a,uint32(l0)+268))
if l&4==0{*_i32(a,uint32(l2)+24)=f&65389
}else{}
h= -1
*_i64(a,uint32(l2)+40)=h
*_i64(a,uint32(l2)+16)=1
*_i64(a,uint32(l2))=12
o=int64(*_u16(a,uint32(l1)+120))
*_i64(a,uint32(l2)+8)=o
*_i64(a,uint32(l2)+64)=h
*_i32(a,uint32(l2)+56)= -1
return
}
func Fn5918(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,p,e,q,c,r,f,s,t,g,h,i,j,u int32
var v,k,w int32
var l,x,n int64
o=m.G0
b=o-16
m.G0=b
d=1
p= *_i32(a,uint32(l0)+28)
if p!=d{goto d
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto e
}
f=1
s=Fn11526(m,c,b+8,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
g=f
h=c
i=9
g:j=0
Fn11503(m,i,g,j,j,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
c:v=Fn14085(m)
a=m.M
if v!=base.I32_wrap_i64(n){goto h
}
k=0
i:if k<0{goto j
}
*_i32(a,uint32(l1)+8)=3
goto b
f:x= *_i64(a,uint32(b)+8)
n=x
goto c
d:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{g=0
h=0
i=d
goto g
}
a:return
e:l= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=l
n=l
goto c
h: *(*int32)(unsafe.Add(a,_consts[45]))=63
k= -1
goto i
j: *_i32(a,uint32(l1)+8)=2
w= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[46]))=w
goto b
}
func Fn5919(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,p,e,q,c,r,f,s,t,g,h,i,j,u int32
var v,k,w int32
var l,x,n int64
o=m.G0
b=o-16
m.G0=b
d=1
p= *_i32(a,uint32(l0)+28)
if p!=d{goto d
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto e
}
f=1
s=Fn11526(m,c,b+8,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
g=f
h=c
i=9
g:j=0
Fn11503(m,i,g,j,j,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
c:v=Fn14086(m)
a=m.M
if v!=base.I32_wrap_i64(n){goto h
}
k=0
i:if k<0{goto j
}
*_i32(a,uint32(l1)+8)=3
goto b
f:x= *_i64(a,uint32(b)+8)
n=x
goto c
d:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{g=0
h=0
i=d
goto g
}
a:return
e:l= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=l
n=l
goto c
h: *(*int32)(unsafe.Add(a,_consts[45]))=63
k= -1
goto i
j: *_i32(a,uint32(l1)+8)=2
w= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[46]))=w
goto b
}
func Fn5931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,c,n,e,f,o,p,g,h,q,r,s,t int32
var u,i,v,w,d int32
var x int64
_=v
j=m.G0
b=j-16
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[47]))
l= *(*int32)(unsafe.Add(a,_consts[48]))
c=Fn13506(m,l0,8783558,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto d
}
*_i32(a,uint32(b)+12)= -1
e=536870915
f=0
o=Fn11115(m,c,e,f,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{i=e
goto b
}
g=536870913
h=0
q=Fn11115(m,c,g,h,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{i=g
goto b
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+16)
*_i32(a,uint32(b))=t
Fn10898(m,0,2,9568498,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= -1
c:m.G0=b+16
return d
a:return 0
d:d= -1
goto c
b:v=Fn11115(m,c,i,b+12,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int64(*_i32(a,uint32(b)+12))
*_i64(a,uint32(l1))=x
d=0
goto c
}
func Fn5957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,ah,y,z,ai,aj,A,ak,B,al,C,D,h,am,E,p int32
var e,an,q,ao,F,G,ap,H,i,r,I,s,t,J,K,L int32
var N,u,O,P,Q,aq,v,R,j,S,ar,as,T,at,U,au int32
var V,W,k,av,X,w,f,aw,Y,Z,ax,ay,aa,az,ab,aA int32
var ac,ad,l,aB,ae,x,g,aC,af,b int32
var d,aD,aE,ag,n,aF,aG,o,aH,aI int64
c=0
ah= *_i32(a,uint32(l1)+24)
if ah!=626{b=c
goto a
}
d=0
y=l0+4
m:z=0
ai=int32(*_u8(a,uint32(l1)+8))
if ai&4!=0{goto n
}
B= *_i32(a,uint32(l1)+16)
al= *_i32(a,uint32(l1)+12)
C= *_i32(a,uint32(B+(al|base.I32_wrap_i64(d))<<2))
if C== -1{p=z
goto b
}
D=C
o:h=D+B
aE= *_i64(a,uint32(h)+16)
if aE!=d{goto f
}
am= *_i32(a,uint32(h)+24)
if am!=0{goto f
}
e=h
g:if e==0{b=c
goto a
}
an=int32(*_u8(a,uint32(e)+8))
if an!=6{b=c
goto a
}
q= *_i32(a,uint32(e))
ao= *_i32(a,uint32(q)+16)
if ao!=8{b=c
goto a
}
F=y+4
G=1
ap= *_i32(a,uint32(q)+16)
H=int32(uint32(ap)>>(uint(G)%32))
if H==0{j=G
goto c
}
i=q+21
r=F
I=H
p:s=0
t=int32(*_u8(a,uint32(i-1)))
J=t&223
K=J-65^(J-71)
L=31
if int32(uint32(K)>>(uint(L)%32))|(t^48-10)>>(uint(L)%32)==s{j=s
goto c
}
N=int32(*_u8(a,uint32(i)))
u=N&223
O=u-65^(u-71)
P=31
if int32(uint32(O)>>(uint(P)%32))|(N^48-10)>>(uint(P)%32)==0{j=s
goto c
}
Q=31
aq=u+O>>(uint(Q)%32)&217-16|(K>>(uint(Q)%32)&9+t)<<4
*_u8(a,uint32(r))=uint8(aq)
v=1
R=I-v
if R!=0{i=i+2
r=r+v
I=R
goto p
}
j=v
c:if j==0{b=c
goto a
}
ag=d+1
if ag!=624{d=ag
y=F
goto m
}
n=624
S=0
ar=int32(*_u8(a,uint32(l1)+8))
if ar&4!=0{goto q
}
U= *_i32(a,uint32(l1)+16)
au= *_i32(a,uint32(l1)+12)
V= *_i32(a,uint32(U+(au|base.I32_wrap_i64(n))<<2))
if V== -1{w=S
goto d
}
W=V
r:k=W+U
aG= *_i64(a,uint32(k)+16)
if aG!=n{goto h
}
av= *_i32(a,uint32(k)+24)
if av!=0{goto h
}
f=k
i:if f==0{b=c
goto a
}
aw=int32(*_u8(a,uint32(f)+8))
if aw!=4{b=c
goto a
}
Y= *_i32(a,uint32(f))
*_i32(a,uint32(l0))=Y
if 624<uint32(Y){b=c
goto a
}
o=625
Z=0
ax=int32(*_u8(a,uint32(l1)+8))
if ax&4!=0{goto s
}
ab= *_i32(a,uint32(l1)+16)
aA= *_i32(a,uint32(l1)+12)
ac= *_i32(a,uint32(ab+(aA|base.I32_wrap_i64(o))<<2))
if ac== -1{x=Z
goto e
}
ad=ac
t:l=ad+ab
aI= *_i64(a,uint32(l)+16)
if aI!=o{goto j
}
aB= *_i32(a,uint32(l)+24)
if aB!=0{goto j
}
g=l
k:if g==0{b=c
goto a
}
aC=int32(*_u8(a,uint32(g)+8))
if aC!=4{b=c
goto a
}
af= *_i32(a,uint32(g))
*_i32(a,uint32(l0)+4)=af
b=base.B2i32(uint32(af)<2)
a:return b
b:e=p
goto g
n:aD=int64(*_u32(a,uint32(l1)+20))
if uint64(d)<uint64(aD){goto u
}
v:e=0
goto g
u:aj= *_i32(a,uint32(l1)+16)
A=aj+base.I32_wrap_i64(d)<<4
ak=int32(*_u8(a,uint32(A)+8))
if ak!=0{p=A
goto b
}
goto v
w:p=z
goto b
f:E= *_i32(a,uint32(h)+12)
if E!= -1{D=E
goto o
}
goto w
d:f=w
goto i
q:aF=int64(*_u32(a,uint32(l1)+20))
if uint64(n)<uint64(aF){goto x
}
y:f=0
goto i
x:as= *_i32(a,uint32(l1)+16)
T=as+base.I32_wrap_i64(n)<<4
at=int32(*_u8(a,uint32(T)+8))
if at!=0{w=T
goto d
}
goto y
z:w=S
goto d
h:X= *_i32(a,uint32(k)+12)
if X!= -1{W=X
goto r
}
goto z
e:g=x
goto k
s:aH=int64(*_u32(a,uint32(l1)+20))
if uint64(o)<uint64(aH){goto A
}
B:g=0
goto k
A:ay= *_i32(a,uint32(l1)+16)
aa=ay+base.I32_wrap_i64(o)<<4
az=int32(*_u8(a,uint32(aa)+8))
if az!=0{x=aa
goto e
}
goto B
l:x=Z
goto e
j:ae= *_i32(a,uint32(l)+12)
if ae!= -1{ad=ae
goto t
}
goto l
goto l
}
func Fn6593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,e,g,h,i,j,k,l,n,o,d,p,q,r,s int32
var t,u,v,b int32
f=m.G0
c=f-16
m.G0=c
*_i32(a,uint32(c)+12)=l1
e= *_i32(a,uint32(l0)+112)
switch e-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:b=e
}
a:m.G0=c+16
return b
f:u=Fn3655(m,l3,l1,l2,1,512)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=base.B2i32(u==0)
goto a
d:d=0
if l2<5{b=d
goto a
}
p=int32(*_u16(a,uint32(l1)))
q=int32(*_u8(a,uint32(l1+2)))
if p|q!=0{b=d
goto a
}
r=int32(*_u8(a,uint32(l1)+3))
if uint32((r-5)&255)<252{b=d
goto a
}
s=Fn3066(m,l1,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=base.B2i32(s==0)
goto a
e:n=Fn4886(m,l3,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=base.B2i32(n==0)
goto a
c:g=Fn9432(m)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(c)+8)=g
i=Fn9440(m,l3,c+12,l1+l2,c+8)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(c)+8)
Fn9433(m,k)
a=m.M
l=m.ExcPending
if l==0{b=i
goto a
}
b:return 0
}
func Fn6880(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,d,b,e,g,i,j,k,l,n,o,p,q,r,s int32
var h,t,u,v int32
c= *_i32(a,uint32(l0)+16)
f=c-1360
d=c-83320
b=c-83296
e=0
c:g= *_i32(a,uint32(b))
if g==0{goto a
}
i= *_i32(a,uint32(g))
j=int32(*_u8(a,uint32(i)+93))
if j!=1{goto a
}
k=Fn6956(m,d,e,9835855,17,43)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto d
}
e:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q))
s=0
*_u8(a,uint32(r)+93)=uint8(s)
a:h=e+1
if h!=16384{b=b+4
e=h
goto c
}
t= *_i32(a,uint32(d))
u=int32(*_u16(a,uint32(t)+148))
if u!=1{goto f
}
Fn11567(m,f,1)
a=m.M
v=m.ExcPending
if v==0{return
}
b:return
d:n= *_i32(a,uint32(d))
o=int32(*_u16(a,uint32(n)+148))
if o!=1{goto g
}
Fn11567(m,f,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto e
g: *_i32(a,uint32(l1)+8)=2
return
f: *_i32(a,uint32(l1)+8)=3
return
}
func Fn7028(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var k,b,e,l,n,c,f,g,o,d,p,q,r,s,t,h int32
var i,j int32
var u int64
k=m.G0
b=k-32
m.G0=b
e= *_i32(a,uint32(l3)+20)
if e!=0{goto b
}
c: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l3
m.G0=b+32
return 0
b:l= *_i32(a,uint32(l3)+8)
n= *_i32(a,uint32(l3)+16)
c=n
f=e
d:g=c+8
o=int32(*_u8(a,uint32(g)))
if o!=0{goto e
}
f:j=f-1
if j!=0{c=c+(32-l<<2&16)
f=j
goto d
}
goto c
e:d=Fn6501(m,l0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d!=0{goto g
}
h=2
*_i32(a,uint32(b)+24)=h
i=h
h:u= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c))=u
*_i32(a,uint32(g))=i
goto f
a:return 0
g:q= *_i32(a,uint32(b)+12)
Fn6502(m,l0,d,q,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+24)
i=t
goto h
}
func Fn7050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var E,b,g,h,F,G,H,n,I,J,o,K,d,c,i,p int32
var q,r,L,s,t,u,v,w,j,x,y,z,A,N,B,k int32
var l,C,O,P,Q,R,D,e,f int32
_,_=O,Q
E=m.G0
b=E-4112
m.G0=b
g= -1
h=2
F=Fn6487(m,l2,b+16,4095,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{e=g
f=h
goto b
}
H=int32(*_u8(a,uint32(b)+16))
switch H-42{case 0:goto f
default:e=g
f=h
case 3:goto g
}
b: *_i32(a,uint32(l1)+8)=f
m.G0=b+4112
return e
a:return 0
f:o=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=b+16|1
c:c=d+1
i=int32(*_i8(a,uint32(d)))
p=i&255
if p==32{d=c
goto c
}
if 4294967290<uint32(i-14){d=c
goto c
}
q=1
switch p-43{case 0:r=q
goto d
default:case 2:goto h
}
s=c-1
t=i
u=q
i:v=0
w=t-48
if uint32(w)<=9{goto j
}
k=v
k:if u!=0{goto l
}
l=k
m:if 0<l{goto n
}
e: *_i32(a,uint32(l1))=o
e=0
f=775
goto b
g:n=1
I= *_i32(a,uint32(b)+12)
Fn6488(m,l2,b+16|n,I-n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=g
f=h
goto b
d:L=int32(*_i8(a,uint32(c)))
s=c
t=L
u=r
goto i
h:r=0
goto d
j:j=s+1
x=w
y=v
o:z=10
A=y*z-x
N=int32(*_i8(a,uint32(j)))
B=N-48
if uint32(B)<uint32(z){j=j+1
x=B
y=A
goto o
}
k=A
goto k
l:l=0-k
goto m
n:C=l
p:O=Fn6532(m,l0,l1,l2,l3,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn13301(m,o,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
D=C-1
if D!=0{C=D
goto p
}
goto e
goto e
}
func Fn7280(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,e,f,l,n,g,o,d,b,c,p,h,q int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto c
}
d= *_i32(a,uint32(e)+48)
if d==0{goto d
}
b=Fn37997(m,d)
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
if b!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
g:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[49]))
if f!=0{goto h
}
i:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
h:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[50]))
if l==n{goto g
}
goto i
d: *_i32(a,uint32(l1)+8)=1
return
e:base.MemoryCopy(m,h,d,b)
goto f
}
func Fn7323(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,f,o,p,q,g,h,d,e,r,i,c int32
var s,t int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-32))
if b==0{goto a
}
n= *_i32(a,uint32(b)+72)
switch n{case 0,3:goto a
default:}
p= *(*int32)(unsafe.Add(a,_consts[51]))
if b!=p{goto c
}
g=l0
d:h= *_i32(a,uint32(g)+32)
if h!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
g:return
a:f=0
Fn13876(m,f,9039604,f)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
return
h:c= *_i32(a,uint32(e)+104)
*_i32(a,uint32(l1))=c
s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{goto i
}
t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=t+1
*_i32(a,uint32(l1)+8)=262
return
c:q= *_i32(a,uint32(b)+188)
g=q
goto d
e:d=h
j:e= *_i32(a,uint32(d)+12)
if e!=0{goto k
}
l:i= *_i32(a,uint32(d)+32)
if i!=0{d=i
goto j
}
goto f
k:r=int32(*_u8(a,uint32(e)))
if r!=1{goto h
}
goto l
i: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7346(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,o,c,p,d,e,q,r,f,s int32
var t,u,v,w,g int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,9223099,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[52]))
if o!=2{goto d
}
d= *(*int32)(unsafe.Add(a,_consts[53]))
if d==0{goto e
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if r==0{goto f
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(d)+20)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,27996956,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
g=3
h: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:c=0
Fn13876(m,c,8875370,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:e=0
Fn13876(m,e,8664051,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:f=0
Fn10898(m,f,2,8761821,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:g=2
goto h
}
func Fn7349(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,o,c,p,d,e,q,r,f,s int32
var t,u,v,w,g int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,9223099,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[52]))
if o!=2{goto d
}
d= *(*int32)(unsafe.Add(a,_consts[53]))
if d==0{goto e
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if r==0{goto f
}
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(d)+32)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,27996956,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
g=3
h: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:c=0
Fn13876(m,c,8875370,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:e=0
Fn13876(m,e,8664051,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:f=0
Fn10898(m,f,2,8734155,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
g:g=2
goto h
}
func Fn7467(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,c,d,e,o,f,g,p,h,q,i,r int32
var s,t,u int32
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+20
l=Fn11538(m,k,8549570,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-68))
if d==0{goto c
}
f=c-60
g= *_i32(a,uint32(f))
if g==0{goto d
}
i=g
e:r= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(b)+16)
t=Fn16171(m,i,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:e=0
Fn13876(m,e,9022258,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:p= *_i32(a,uint32(d))
h=Fn16179(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(f))=h
i=h
goto e
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,f,n,o,g,p,q,r,b,s,h,t,u,d,i,v int32
var w,c,j,x,k,y,z,l int32
if l0==0{goto a
}
e=8688729
f=8678763
n= *_i32(a,uint32(l0)+8)
o=Fn37997(m,e)
a=m.M
g=Fn13251(m,n,e,o)
a=m.M
if g==0{goto c
}
p= *_i32(a,uint32(g))
q=Fn37997(m,f)
a=m.M
r=Fn13251(m,p,f,q)
a=m.M
b=r
d:if b==0{goto a
}
s=int32(*_u8(a,uint32(b)+8))
switch s-6{case 0:goto e
case 1:goto f
default:}
a:return
c:b=0
goto d
f:d= *_i32(a,uint32(b))
i= *_i32(a,uint32(d)+20)
if i==0{goto a
}
v= *_i32(a,uint32(d)+8)
w= *_i32(a,uint32(d)+16)
c=w
j=i
g:x=int32(*_u8(a,uint32(c+8)))
if x!=6{goto b
}
k= *_i32(a,uint32(c))
y= *_i32(a,uint32(k)+16)
if y==0{goto b
}
Fn7595(m,k+20,l1,l2,l3,l4)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
b:l=j-1
if l!=0{c=c+(32-v<<2&16)
j=l
goto g
}
goto a
e:h= *_i32(a,uint32(b))
t= *_i32(a,uint32(h)+16)
if t==0{goto a
}
Fn7595(m,h+20,l1,l2,l3,l4)
a=m.M
u=m.ExcPending
if u==0{return
}
h:return
}
func Fn7728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,C,r,d,b,D,s,E,i,j,t,u,v,e,w,f int32
var x,k,y,g,h,F,z,G,l,n,H,A,o,I,p,B int32
var J,K,c,L,N int32
var O int64
*_i32(a,uint32(l0)+8)=1
q=0
Fn7710(m,l0,q,l2,l3,l4,l5,q,l6)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
r= *_i32(a,uint32(l1))
d= *_i32(a,uint32(r)+16)
b= *(*int32)(unsafe.Add(a,_consts[55]))
if d!=b{goto e
}
y=r
f:c=y+512
c:Fn13803(m,c)
a=m.M
L=m.ExcPending
if L==0{O= *_i64(a,uint32(l0))
N= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+8)=N
*_i64(a,uint32(c))=O
return
}
d:return
g:g= *_i32(a,uint32(k)+16)
h= *(*int32)(unsafe.Add(a,_consts[56]))
if g!=h{goto h
}
p=k
i:B=p+32
J=int32(*_u8(a,uint32(p)+40))
if J!=10{c=B
goto c
}
K= *_i32(a,uint32(B))
c=K+8
goto c
e:D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto j
}
v=d
k:e= *_i32(a,uint32(v)+8)
w=base.B2i32(e==b)
if e==b{f=w
goto b
}
if e!=0{v=e
goto k
}
f=w
b:x=f
l:k= *_i32(a,uint32(l1))
if x==0{goto g
}
y=k
goto f
j:s= *_i32(a,uint32(d)+312)
if s==0{goto m
}
E= *_i32(a,uint32(d)+328)
i=E
j=s-1
n:t= *_i32(a,uint32(i))
u=base.B2i32(t==b)
if t==b{f=u
goto b
}
if j!=0{i=i+4
j=j-1
goto n
}
f=u
goto b
m:x=0
goto l
h:F=int32(*_u8(a,uint32(h)+16))
if F&1!=0{goto o
}
A=g
p:o= *_i32(a,uint32(A)+8)
if o==h{goto a
}
if o!=0{A=o
goto p
}
a:I= *_i32(a,uint32(l1))
p=I
goto i
o:z= *_i32(a,uint32(g)+312)
if z==0{goto a
}
G= *_i32(a,uint32(g)+328)
l=G
n=z-1
q:H= *_i32(a,uint32(l))
if H==h{goto a
}
if n!=0{l=l+4
n=n-1
goto q
}
goto a
goto a
}
func Fn7825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,c,k,l,n,f,o,b,d,p,q,r,s,t,g,h int32
var e,u,v,i,w int32
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l2))
l=int32(*_u8(a,uint32(l0)+8))
if l==6{goto c
}
f=Fn13655(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=f
d=f
d:p= *_i32(a,uint32(d)+16)
q=Fn11462(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+12)=q
Fn13516(m,l3+100,c+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(k)+8)
g=t+l1<<3
h= *_i32(a,uint32(c)+12)
*_i32(a,uint32(g-8))=h
e= *_i32(a,uint32(d)+16)
*_i32(a,uint32(g-4))=e
if e!=0{goto e
}
f:if b==0{goto b
}
u=int32(*_u8(a,uint32(b)+4))
if u&64!=0{goto b
}
v= *_i32(a,uint32(b))
i=v-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
Fn11415(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=c+16
return
c:n= *_i32(a,uint32(l0))
b=0
d=n
goto d
a:return
e:base.MemoryCopy(m,h,d+20,e)
goto f
}
func Fn7853(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,f,k,c,e,l,n,o,p,q,r,g,s int32
var d,t,u int64
h=m.G0
b=h-48
m.G0=b
d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
i=int32(*_u8(a,uint32(l0)+8))
if i==6{goto c
}
f=Fn13655(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=f
e=f
d:l= *_i32(a,uint32(l2)+128)
n=Fn7863(m,b+16,e,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
*_i32(a,uint32(b))=e+20
Fn7818(m,l2,8545550,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f:if c==0{goto b
}
q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(c))
g=r-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+48
return
c:j= *_i32(a,uint32(l0))
c=0
e=j
goto d
a:return
e:t= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+8)=t
u= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1))=u
goto f
}
func Fn7880(m*base.Module,l0 int32){a:=m.M
var D,g,q,h,E,r,F,s,G,H,i,I,J,j,t,K int32
var L,d,u,N,v,O,b,k,P,w,l,x,e,f,y,Q int32
var R,z,n,A,o,c,S,B int32
var C,T,U,p,V int64
_=T
D=m.G0
g=D-16
m.G0=g
q= *_i32(a,uint32(l0)+16)
h= *(*int32)(unsafe.Add(a,_consts[57]))
if q!=h{goto g
}
s=h
h:G= *(*int32)(unsafe.Add(a,_consts[42]))
H= *_i32(a,uint32(G)+124)
i=Fn11639(m,s,l0,H,0,g)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if i==0{goto a
}
J=int32(*_u8(a,uint32(i)+8))
if J!=7{goto a
}
j= *_i32(a,uint32(i))
t= *_i32(a,uint32(j)+20)
if t==0{goto a
}
K= *_i32(a,uint32(j)+8)
L= *_i32(a,uint32(j)+16)
d=L
u=t
i:N=int32(*_u8(a,uint32(d+8)))
if N!=7{goto d
}
v= *_i32(a,uint32(d))
O= *(*int32)(unsafe.Add(a,_consts[42]))
b= *_i32(a,uint32(O)+32)
C= *_i64(a,uint32(b)+8)
if C==0{goto j
}
p=C
k:k= *_i32(a,uint32(v)+16)
P= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(k+(P|base.I32_wrap_i64(p))<<2))
if w== -1{goto l
}
l=w+k
x= *_i32(a,uint32(l)+24)
if x==b{o=l
goto e
}
e=l
f=x
m:V= *_i64(a,uint32(e)+16)
if V!=p{goto b
}
if f==0{goto b
}
y= *_i32(a,uint32(f)+16)
Q= *_i32(a,uint32(b)+16)
if y!=Q{goto b
}
R=Fn37983(m,f+20,b+20,y)
a=m.M
if R==0{o=e
goto e
}
b:z= *_i32(a,uint32(e)+12)
if z== -1{goto n
}
n=z+k
A= *_i32(a,uint32(n)+24)
if A!=b{e=n
f=A
goto m
}
o=n
e:c=o
f:if c==0{goto d
}
Fn13803(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
*_i32(a,uint32(c)+8)=7
*_i32(a,uint32(c))=23707240
d:B=u-1
if B!=0{d=d+(32-K<<2&16)
u=B
goto i
}
a:m.G0=g+16
return
g:E=Fn13700(m,q,h)
a=m.M
if E&1!=0{goto o
}
r=28091152
p:F= *_i32(a,uint32(r))
s=F
goto h
o:r=28091028
goto p
c:return
j:T=Fn13772(m,b)
a=m.M
U= *_i64(a,uint32(b)+8)
p=U
goto k
l:c=0
goto f
n:c=0
goto f
}
func Fn8041(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,f,p,q,r,c,s,g,h,i,t,e int32
var j,u,d,v int32
var w int64
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
n=Fn11538(m,l,8391991,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
f= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(f)+16)
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(b)+12)
c=Fn8042(m,f-56,q,r,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==l1{goto b
}
g= *_i32(a,uint32(c)+8)
if g&65280==0{d=c
goto c
}
if g&255==10{goto d
}
e=c
e:j= *_i32(a,uint32(e))
u= *_i32(a,uint32(j))
*_i32(a,uint32(j))=u+1
d=e
c:w= *_i64(a,uint32(d))
v= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=v
*_i64(a,uint32(l1))=w
b:m.G0=b+16
return
a:return
d:h= *_i32(a,uint32(c))
i=h+8
t=int32(*_u8(a,uint32(h)+17))
if t==0{d=i
goto c
}
e=i
goto e
}
func Fn8047(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,c,e,f,d,g,h,i,o,p,q,r int32
var s,t int32
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
l=Fn11538(m,k,8391991,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(c-32))
if e&33554432!=0{goto d
}
h=c
i=e
e:if i&16777216==0{goto f
}
c:p= *_i32(a,uint32(c)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=q
Fn13876(m,0,9085711,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+32
return
a:return
d:f=c
g:d= *_i32(a,uint32(f-56))
g= *_i32(a,uint32(d-32))
if g&33554432!=0{f=d
goto g
}
h=d
i=g
goto e
h:s= *_i32(a,uint32(b)+28)
Fn8044(m,1,c,0,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:o=int32(*_u8(a,uint32(h-48)))
if o!=8{goto h
}
goto c
goto c
}
func Fn8053(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,c,j,k,d,e,l,n,f,o,p int32
var g int64
h=m.G0
b=h-32
m.G0=b
*_i64(a,uint32(b)+16)=0
i= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(l0)+28)
if c==0{goto a
}
*_i32(a,uint32(b)+8)=b+12
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+28
j=Fn11538(m,c,9320316,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l0)+28)
if 3<=uint32(e){goto c
}
f=e
d:g=int64(*_u16(a,uint32(b)+16))
*_i64(a,uint32(b)+16)=g
o= *_i32(a,uint32(b)+28)
Fn8054(m,l0+16,d-56,o,g,base.B2i32(f==1))
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:m.G0=b+32
return
b:return
c:l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d-4))=l
n= *_i32(a,uint32(l0)+28)
f=n
goto d
}
func Fn8190(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,c,j,k,l,d,n,e,o,f,p,q,r int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
l=int32(*_u8(a,uint32(c-4060)))
d=0
*_u8(a,uint32(b)+15)=uint8(d)
*_u8(a,uint32(b)+14)=uint8(l)
n=int32(*_u8(a,uint32(c-4059)))
*_u8(a,uint32(b)+13)=uint8(d)
*_u8(a,uint32(b)+12)=uint8(n)
e= *_i32(a,uint32(c-4056))
if e!= -1{goto c
}
f=d
d: *_u8(a,uint32(b)+10)=uint8(f)
Fn11571(m,l1,b+14)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11571(m,l1,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11571(m,l1,b+10)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e:m.G0=b+16
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return
c:o=0
*_u8(a,uint32(b)+11)=uint8(o)
f=e
goto d
}
func Fn8216(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,b,c,i,g,j,k,l,e,n,o,h int32
var p int64
d= *_i32(a,uint32(l0)+96)
p= *_i64(a,uint32(d)+24)
if p&3840==256{goto b
}
k=Fn8125(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
e= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1))=e
n=int32(*_u8(a,uint32(e)+4))
if n&64!=0{h=6
goto d
}
o= *_i32(a,uint32(e))
*_i32(a,uint32(e))=o+1
e:h=262
d: *_i32(a,uint32(l1)+8)=h
c:return
b:f=d+68
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1))=c
j=0
*_u8(a,uint32(b+g))=uint8(j)
goto e
a:return
f:base.MemoryCopy(m,g,f,b)
goto g
}
func Fn8629(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q int64
var r,b int32
c= *_i64(a,uint32(l0)+32)
d= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=d
e= *_i64(a,uint32(l0)+24)
f= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=f
g= *_i64(a,uint32(l0)+16)
h= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=h
i= *_i64(a,uint32(l0)+8)
j= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=j
k= *_i64(a,uint32(l0))
l= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=l
r=m.G0
b=r-48
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=k
*_i64(a,uint32(l1)+32)=c
n= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+24)=n
o= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1)+16)=o
p= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+8)=p
q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=q
return
}
func Fn8748(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,f,n,c,o,g,p,q,e,h,i,r,j,s int32
var t int32
var d int64
k=m.G0
b=k-96
m.G0=b
d=0
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=0
if l!=1{goto d
}
g=l0+48
p=Fn11608(m,g,b+16,b- -64,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
j= *(*int32)(unsafe.Add(a,_consts[59]))
if j!=0{goto f
}
b:Fn11603(m,b- -64)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:m.G0=b+96
return
d:f=1
Fn11502(m,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
e:e= *_i32(a,uint32(b)+12)
if e!=0{goto g
}
h=9
h:if e!=0{goto i
}
i=12
j:Fn11503(m,h,1,e,i,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
g:h=2
goto h
i:i=0
goto j
f:Fn13517(m,j,b- -64,6653)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn8775(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,i,A,j,B,C,k,D,c,d,e,l,n int32
var E,F,G,o,H,f,p,q,r,s,I,g,t,J,u,K int32
var v,L,h,N,w,O int32
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
if y!=0{goto f
}
i= *_i32(a,uint32(l0)+16)
A=int32(*_u8(a,uint32(i)+56))
if A!=9{goto g
}
C= *(*int32)(unsafe.Add(a,_consts[47]))
k= *_i32(a,uint32(i)+48)
D= *_i32(a,uint32(k)+16)
if C!=D{goto h
}
u= *_i32(a,uint32(k)+20)
K=int32(*_u8(a,uint32(u)+100))
if K&64==0{goto i
}
h= *_i32(a,uint32(u)+104)
Fn13501(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[60]))
if h!=w{goto b
}
if h!=0{goto j
}
c: *(*int32)(unsafe.Add(a,_consts[60]))=0
b:m.G0=b+16
return
f:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
g:j=0
Fn13876(m,j,9052618,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:c=0
d= *(*int32)(unsafe.Add(a,_consts[61]))
if d==c{g=c
goto d
}
e= *_i32(a,uint32(d)+12)
l=int32(*_u8(a,uint32(e)))
if l==1{s=e
goto e
}
n= *_i32(a,uint32(d))
E=int32(*_u8(a,uint32(n)+24))
if E&252==204{goto k
}
f=e
p=l
l:switch p-1{case 0:s=f
goto e
case 1:goto m
default:g=c
}
d:t=g
n: *_i32(a,uint32(b))=t
Fn13878(m,9049063,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
e:I= *_i32(a,uint32(s)+8)
g=I+20
goto d
m:q= *_i32(a,uint32(f)+8)
if q!=0{goto o
}
r=8749315
p:t=r
goto n
k:F= *(*int32)(unsafe.Add(a,_consts[62]))
G= *_i32(a,uint32(n)+16)
o= *_i32(a,uint32(F+G<<2))
H=int32(*_u8(a,uint32(o)))
f=o
p=H
goto l
o:r=q+20
goto p
i:v=0
Fn13876(m,v,9052618,v)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
j:Fn13499(m,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
goto c
}
func Fn8801(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,r,f,s,c,t,g,h,u,v,b,i,w,j,k int32
var l,n,o,x,p,y,z,q,A int32
d=0
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto b
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=6{goto c
}
v= *_i32(a,uint32(c))
b=v
d:i= *_i32(a,uint32(b)+16)
w=Fn37997(m,b+20)
a=m.M
if i==w{goto e
}
j=1
f:k=9
l=c
n=j
o=16
g:Fn11503(m,k,n,0,o,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:if i!=0{goto h
}
*_i32(a,uint32(l1)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=A
return
b:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{k=e
l=d
n=d
o=0
goto g
}
a:return
c:g=1
h=Fn11520(m,c,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{b=h
goto d
}
j=g
goto f
h:p=Fn8800(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1))=p
z= *_i32(a,uint32(p)+4)
if z&64!=0{goto i
}
q=262
j: *_i32(a,uint32(l1)+8)=q
return
i:q=6
goto j
}
func Fn8804(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,d,l,e,n,c,o,f,p,q,g,h,i,j,r int32
var s int64
k=m.G0
b=k-16
m.G0=b
d=1
l= *_i32(a,uint32(l0)+28)
if l!=d{goto c
}
c=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==4{goto d
}
f=1
p=Fn11526(m,c,b+8,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
g=f
h=c
i=9
e:j=0
Fn11503(m,i,g,j,j,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f:m.G0=b+16
return
b: *(*int32)(unsafe.Add(a,_consts[45]))=0
*_i32(a,uint32(l1)+8)=3
goto f
c:e=1
Fn11502(m,e,e)
a=m.M
n=m.ExcPending
if n==0{g=0
h=0
i=d
goto e
}
a:return
d:s= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=s
goto b
}
func Fn8823(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,d,r,e,f,s,t,b,u,v,w,x,g,h,i int32
var j,k,l,n,y,o,z,A,B,C,p int32
c=1
q= *_i32(a,uint32(l0)+28)
if q!=c{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[49]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=f
l=h
n=1
j:Fn11503(m,l,n,0,j,k)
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
A=Fn11223(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11188(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if A!=0{goto k
}
p=3
l: *_i32(a,uint32(l1)+8)=p
return
c:d=1
Fn11502(m,d,d)
a=m.M
r=m.ExcPending
if r==0{e=0
j=e
k=0
l=c
n=e
goto j
}
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[47]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[48]))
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
k:p=2
goto l
}
func Fn8831(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,p,d,q,e,f,r,s,b,t,u,v,w,g,h,i int32
var j,k,l,n,x,o,y,z,A,B int32
c=1
p= *_i32(a,uint32(l0)+28)
if p!=c{goto c
}
f=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[49]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=f
l=h
n=1
j:Fn11503(m,l,n,0,j,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
b:o= *_i32(a,uint32(b)+20)
Fn11185(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11228(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11188(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(z)
return
c:d=1
Fn11502(m,d,d)
a=m.M
q=m.ExcPending
if q==0{e=0
j=e
k=0
l=c
n=e
goto j
}
a:return
d:s= *(*int32)(unsafe.Add(a,_consts[47]))
b= *_i32(a,uint32(f))
t= *_i32(a,uint32(b)+16)
if s==t{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[48]))
v= *_i32(a,uint32(b)+16)
if u==v{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:h=1
goto g
h:i=0
goto i
}
func Fn9240(m*base.Module,l0 int32,l1 int32){a:=m.M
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
e:g= *(*int32)(unsafe.Add(a,_consts[49]))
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
A=Fn11214(m,o,6,0,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto k
}
p=3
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
d:t= *(*int32)(unsafe.Add(a,_consts[47]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[48]))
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
k:p=2
goto l
}
func Fn9345(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,t,g,u,b,v,w,h,i,x,c,d,y,z,j,k int32
var A,l,n,o,p,q,r,B,e,s,C,D,E int32
f=0
t= *_i32(a,uint32(l0)+28)
if t!=2{goto c
}
b=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto d
}
h=1
i=Fn11520(m,b,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i==0{l=b
n=h
goto e
}
c=i
f:d=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==6{goto g
}
j=2
k=Fn11520(m,d,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{e=k
goto b
}
l=d
n=j
e:o=4
p=l
q=n
r=9
h:Fn11503(m,r,q,0,o,p)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
b:s=20
C= *_i32(a,uint32(c)+16)
D= *_i32(a,uint32(e)+16)
E=Fn9360(m,c+s,C,e+s,D,l2)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(E)
return
c:g=2
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{o=0
p=f
q=f
r=1
goto h
}
a:return
d:w= *_i32(a,uint32(b))
c=w
goto f
g:z= *_i32(a,uint32(d))
e=z
goto b
}
func Fn9423(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,e,b,n,f,o,p,g,q,d,h,r,c,s,t int32
var u,i,j int32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[63]))
if e!=0{goto f
}
b=28087776
g:if b==0{goto b
}
n=int32(*_u8(a,uint32(b)+8))
if n&4!=0{goto b
}
f=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn13263(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(b)+20)
if g==0{goto c
}
q= *_i32(a,uint32(b)+16)
d=q+24
h=g<<5
h:r=int32(*_u8(a,uint32(d-16)))
if r==0{goto d
}
c= *_i32(a,uint32(d))
if c==0{goto d
}
s=int32(*_u8(a,uint32(c)+4))
if s&64==0{goto i
}
j:Fn11570(m,l1,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d:i=32
j=h-i
if j!=0{d=d+i
h=j
goto h
}
c:return
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
b: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto c
f:b=e
goto g
i:t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=t+1
goto j
}
func Fn9429(m*base.Module,l0 int32){a:=m.M
var h,c,i,b,j,d,k,l,e,n,o,p,f,q,g,r int32
var s,t int32
_=o
h=m.G0
c=h-16
m.G0=c
i=int32(*_u8(a,uint32(l0)+16))
if i!=0{goto c
}
d:m.G0=c+16
return
c:b=Fn11437(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=7
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=0
*_u8(a,uint32(b)+27)=uint8(d)
k= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+20)=k
l= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(b)+23)=l
e=l0+8
n= *_i32(a,uint32(e))
o=Fn12025(m,n,b,c,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
q= *_i32(a,uint32(b))
g=q-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto e
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:Fn13803(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13803(m,e)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return
e:Fn38023(m,b)
a=m.M
goto b
}
func Fn9462(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,s,c,t,u,g,h,v,d,w,i,x,j,k int32
var l,n,o,p,q,y,z,r,A int32
b=0
e= *_i32(a,uint32(l0)+28)
if uint32(e-3)<=4294967293{goto d
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==6{goto e
}
g=1
h=Fn11520(m,c,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h!=0{d=h
goto b
}
j=c
k=g
l=4
f:n=9
o=l
p=j
q=k
g:Fn11503(m,n,q,0,o,p)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn9461(m,l1,d+20,w,r,8872586)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
h:z= *_i32(a,uint32(i))
r=z
goto c
d:f=1
Fn11502(m,f,2)
a=m.M
s=m.ExcPending
if s==0{n=f
o=b
p=b
q=b
goto g
}
a:return
b:w= *_i32(a,uint32(d)+16)
if e==1{r=0
goto c
}
i=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x==7{goto h
}
j=i
k=2
l=6
goto f
e:u= *_i32(a,uint32(c))
d=u
goto b
}
func Fn9676(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,s,b,h,t,i,u,c,j,d,k,v,l,n,o,p int32
var w,q,e,x,r,f,y int32
g=0
s=m.G0
b=s-16
m.G0=b
h=1
t= *_i32(a,uint32(l0)+28)
if t!=h{goto d
}
c=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j==6{goto e
}
d=1
if j==d{f=d
goto a
}
k=Fn11520(m,c,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if k!=0{e=k
goto c
}
l=9
n=c
o=d
p=5
f:Fn11503(m,l,o,0,p,n)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
g:m.G0=b+16
return
a: *_i32(a,uint32(b)+8)=f
Fn9675(m,l0,l1,l2,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto g
c: *_i32(a,uint32(b))=e
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{goto h
}
r=262
i:f=r
goto a
e:q= *_i32(a,uint32(c))
if q!=0{e=q
goto c
}
f=1
goto a
d:i=1
Fn11502(m,i,i)
a=m.M
u=m.ExcPending
if u==0{l=h
n=g
o=g
p=0
goto f
}
b:return
h:r=6
goto i
}
func Fn9778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,p,h,i,b,q,j,r,k,l,s,d,n,o int32
var c int32
if uint32(l2)<=uint32(l1){goto c
}
e=int32(*_u8(a,uint32(l1)))
if e!=63{goto d
}
h=l1+1
i=0
b=Fn9786(m,l0,h,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{c=i
goto b
}
j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+60)=b
*_i32(a,uint32(j)+56)=h
if uint32(l2)<=uint32(b){goto e
}
r=int32(*_u8(a,uint32(b)))
if r!=35{goto f
}
k=b+1
l=Fn9786(m,l0,k,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l==0{c=i
goto b
}
d=l
n=k
g:o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+68)=d
*_i32(a,uint32(o)+64)=n
c=d
b:return c
c:return l2
d:if e!=35{c=l1
goto b
}
f=l1+1
g=Fn9786(m,l0,f,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g!=0{d=g
n=f
goto g
}
return 0
a:return 0
e:return l2
f:return b
}
func Fn9941(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,k,l,h,c,n,i,j,f,g,o,p,q,r int32
b=Fn37997(m,l1)
a=m.M
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
if uint32(d-1)<uint32(b+e){goto a
}
k= *_i32(a,uint32(l0)+8)
f=k
g=e
b:if b!=0{goto c
}
d:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0))
q=0
*_u8(a,uint32(o+p+b))=uint8(q)
r= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=r+b
if l2!=0{goto e
}
f:return
a:l= *_i32(a,uint32(l0)+8)
h=b+1024
c=Fn38025(m,l,d+h)
a=m.M
*_i32(a,uint32(l0)+8)=c
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=n+h
i= *_i32(a,uint32(l0))
if i!=0{f=c
g=i
goto b
}
j=0
*_u8(a,uint32(c))=uint8(j)
f=c
g=j
goto b
c:base.MemoryCopy(m,f+g,l1,b)
goto d
e:Fn38023(m,l1)
a=m.M
goto f
}
func Fn10004(m*base.Module,l0 int32){a:=m.M
var n,o,p,e,f,c,q,g,h,b,r,i,j,s,t,u int32
var v,w,d,x,y,k,l,z int32
n=m.G0
o=m.G4
if n-o<65536{goto b
}
p=m.G0
m.G0=p-32
e= *_i32(a,uint32(l0)+4)
f=1
*_i32(a,uint32(l0)+4)=e-f
if e<=f{goto c
}
d:z=m.G0
m.G0=z+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
f:b= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0))
if r==3{goto g
}
if b==0{goto a
}
y= *_i32(a,uint32(b)+12)
k=y-1
*_i32(a,uint32(b)+12)=k
if k==0{goto h
}
a:Fn38023(m,l0)
a=m.M
goto d
e:q= *_i32(a,uint32(c)+12)
g=q-1
*_i32(a,uint32(c)+12)=g
if g==0{goto i
}
j:goto f
i:h= *_i32(a,uint32(c)+8)
if h!=0{goto k
}
l:Fn38023(m,c)
a=m.M
goto j
k:Fn38023(m,h)
a=m.M
goto l
g:if b==0{goto a
}
i= *_i32(a,uint32(b)+4)
if i!=0{goto m
}
n:x= *_i32(a,uint32(b)+12)
Fn38023(m,x)
a=m.M
Fn38023(m,b)
a=m.M
goto a
m:j=i
o:s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+16)
m.T0[u].(func(*base.Module,int32))(m,s+t*(j-1))
a=m.M
v=m.ExcPending
if v!=0{goto p
}
w= *_i32(a,uint32(b)+4)
d=w-1
*_i32(a,uint32(b)+4)=d
if d!=0{j=d
goto o
}
goto n
p:return
h:l= *_i32(a,uint32(b)+8)
if l!=0{goto q
}
r:Fn38023(m,b)
a=m.M
goto a
q:Fn38023(m,l)
a=m.M
goto r
}
func Fn10014(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,f,l,c,n,o,e,g,h,p,i,j,d,q int32
b= *_i32(a,uint32(l0)+4)
if uint32(l1)<uint32(b){k= *_i32(a,uint32(l0)+8)
d=k
}else{f=l1+32
*_i32(a,uint32(l0)+4)=f
l= *_i32(a,uint32(l0)+8)
c=Fn38025(m,l,f<<2)
a=m.M
*_i32(a,uint32(l0)+8)=c
n= *(*int32)(unsafe.Add(a,_consts[66]))
if uint32(b)<uint32(n){o= *(*int32)(unsafe.Add(a,_consts[67]))
e=o+b<<2
g=b
for{*_i32(a,uint32(e))= -1
h=g+1
p= *(*int32)(unsafe.Add(a,_consts[66]))
if uint32(h)<uint32(p){e=e+4
g=h
continue
}
break
break
}
}else{}
i= *_i32(a,uint32(l0)+4)
if uint32(i)<=uint32(b){d=c
}else{j=(i-b)<<2
if j==0{d=c
}else{base.MemoryFill(m,c+b<<2,int32(0),j)
d=c
}
}
}
q= *_i32(a,uint32(d+l1<<2))
return q
}
func Fn10046(m*base.Module)int32{a:=m.M
var d,g,b,c,f,h,i,j,k,l,n,o,e int32
d=0
g=m.G0
b=g-32
m.G0=b
c=Fn9905(m,9295396,b+28)
a=m.M
if c==d{e=d
goto b
}
f=int32(*_u8(a,uint32(c)))
if f!=48{goto d
}
j=int32(*_u8(a,uint32(c)+1))
if j!=0{goto a
}
e:k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+20)=c
Fn9927(m,2,7,9250026,9509105,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
e=d
b:m.G0=b+32
return e
a:n= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=n
*_i32(a,uint32(b)+4)=c
Fn9927(m,2,10,9250026,9509204,b)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
e=1
goto b
d:if f!=110{goto a
}
h=int32(*_u8(a,uint32(c)+1))
if h!=111{goto a
}
i=int32(*_u8(a,uint32(c)+2))
if i==0{goto e
}
goto a
c:return 0
}
func Fn10107(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,F,c,G,i,r,H,s,d,I,j,t,h,b,u,J int32
var v,e,K,k,w,x,L,y,f,N,l,z,n,O,A,g int32
var P,o,B,Q,p,C,D int32
var E int64
q=0
F= *_i32(a,uint32(l0))
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+4)=9
*_i32(a,uint32(c))=8814188
G=Fn9952(m,8991167,41)
a=m.M
*_i32(a,uint32(c)+16)=q
*_i32(a,uint32(c)+12)=q
*_i32(a,uint32(c)+8)=G
i=F+8
for{r= *_i32(a,uint32(i))
if r!=0{i=r+12
continue
}
break
break
}
*_i32(a,uint32(i))=c
H= *_i32(a,uint32(l0))
s=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=9
*_i32(a,uint32(d))=8997760
I=Fn9952(m,9151943,32)
a=m.M
*_i32(a,uint32(d)+16)=s
*_i32(a,uint32(d)+12)=s
*_i32(a,uint32(d)+8)=I
j=H+8
for{t= *_i32(a,uint32(j))
if t!=0{j=t+12
continue
}
break
break
}
*_i32(a,uint32(j))=d
h= -96
for{b=Fn38022(m,24)
a=m.M
E=0
*_i64(a,uint32(b)+4)=E
*_i32(a,uint32(b))=8695529
*_i64(a,uint32(b)+12)=E
*_i32(a,uint32(b)+20)=0
u= *_i32(a,uint32(h)+uint32(_consts[68]))
J=Fn37997(m,u)
a=m.M
v=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8939413
K=Fn9952(m,u,J)
a=m.M
*_i32(a,uint32(e)+16)=v
*_i32(a,uint32(e)+12)=v
*_i32(a,uint32(e)+8)=K
k=b+8
for{w= *_i32(a,uint32(k))
if w!=0{k=w+12
continue
}
break
break
}
*_i32(a,uint32(k))=e
x= *_i32(a,uint32(h)+uint32(_consts[69]))
L=Fn37997(m,x)
a=m.M
y=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8922776
N=Fn9952(m,x,L)
a=m.M
*_i32(a,uint32(f)+16)=y
*_i32(a,uint32(f)+12)=y
*_i32(a,uint32(f)+8)=N
l=b+8
for{z= *_i32(a,uint32(l))
if z!=0{l=z+12
continue
}
break
break
}
*_i32(a,uint32(l))=f
n= *_i32(a,uint32(h)+uint32(_consts[70]))
if n!=0{O=Fn37997(m,n)
a=m.M
A=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=8
*_i32(a,uint32(g))=8916569
P=Fn9952(m,n,O)
a=m.M
*_i32(a,uint32(g)+16)=A
*_i32(a,uint32(g)+12)=A
*_i32(a,uint32(g)+8)=P
o=b+8
for{B= *_i32(a,uint32(o))
if B!=0{o=B+12
continue
}
break
break
}
*_i32(a,uint32(o))=g
}else{}
Q= *_i32(a,uint32(l0))
p=Q+12
for{C= *_i32(a,uint32(p))
if C!=0{p=C+16
continue
}
break
break
}
*_i32(a,uint32(p))=b
D=h+12
if D!=0{h=D
continue
}
break
break
}
return
}
func Fn10147(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,g,d,f,h,i,q,r,c,e int32
var s,t int32
j=m.G0
b=j-32
m.G0=b
*_i64(a,uint32(b)+24)=2
k=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if k&1==0{goto c
}
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
o=Fn11538(m,n,8784403,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
if o== -1{goto a
}
g= *_i32(a,uint32(b)+24)
d=0
if g<d{c=d
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[72]))
if f==0{c=d
goto b
}
h= *_i32(a,uint32(f)+4)
if uint32(h)<=uint32(g){c=d
goto b
}
i=h+(g^ -1)
if uint32(h)<=uint32(i){c=d
goto b
}
q= *_i32(a,uint32(f)+12)
r= *_i32(a,uint32(f)+8)
c=q+r*i
b:if c==0{goto a
}
e= *_i32(a,uint32(c))
if e==0{goto e
}
*_i32(a,uint32(l1))=e
s=int32(*_u8(a,uint32(e)+4))
if s&64!=0{goto f
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
*_i32(a,uint32(l1)+8)=262
a:m.G0=b+32
return
c: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
l=m.ExcPending
if l==0{goto a
}
d:return
e: *_i32(a,uint32(l1)+8)=2
goto a
f: *_i32(a,uint32(l1)+8)=6
goto a
}
func Fn10148(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,g,d,f,h,i,q,r,c,e int32
var s,t int32
j=m.G0
b=j-32
m.G0=b
*_i64(a,uint32(b)+24)=2
k=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if k&1==0{goto c
}
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
o=Fn11538(m,n,8784403,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
if o== -1{goto a
}
g= *_i32(a,uint32(b)+24)
d=0
if g<d{c=d
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[72]))
if f==0{c=d
goto b
}
h= *_i32(a,uint32(f)+4)
if uint32(h)<=uint32(g){c=d
goto b
}
i=h+(g^ -1)
if uint32(h)<=uint32(i){c=d
goto b
}
q= *_i32(a,uint32(f)+12)
r= *_i32(a,uint32(f)+8)
c=q+r*i
b:if c==0{goto a
}
e= *_i32(a,uint32(c)+8)
if e==0{goto e
}
*_i32(a,uint32(l1))=e
s=int32(*_u8(a,uint32(e)+4))
if s&64!=0{goto f
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
*_i32(a,uint32(l1)+8)=262
a:m.G0=b+32
return
c: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
l=m.ExcPending
if l==0{goto a
}
d:return
e: *_i32(a,uint32(l1)+8)=2
goto a
f: *_i32(a,uint32(l1)+8)=6
goto a
}
func Fn10187(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,c,r int32
var s,t,u,v int32
var w,x,y int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
b=f-48
m.G0=b
w=Fn9959(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
x= *(*int64)(unsafe.Add(a,_consts[73]))
*_f64(a,uint32(b)+32)=base.F64_div(base.F64_convert_i64_u(w-x),float64(1e+09))
Fn9881(m,h,9844158,b+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *(*int32)(unsafe.Add(a,_consts[74]))
l= *_i32(a,uint32(k+8))
*_i32(a,uint32(b)+16)=l
Fn9881(m,j,8441389,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0))
Fn9881(m,o,9843598,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
y=Fn9959(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=Fn9960(m,y)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=c
Fn9881(m,s,9836926,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn38023(m,c)
a=m.M
u= *_i32(a,uint32(l0))
Fn9882(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=b+48
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10213(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,e,g,h,i,f,o,b,c,p,j,q,d,r int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
e=2
g= *(*int32)(unsafe.Add(a,_consts[75]))
if g==0{d=e
goto a
}
h= *(*int32)(unsafe.Add(a,_consts[76]))
if h==0{d=e
goto a
}
i= *_i32(a,uint32(h)+16)
if i==0{d=e
goto a
}
f=m.T0[i].(func(*base.Module,int32)int32)(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if f==0{d=e
goto a
}
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto d
}
e: *_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+j))=uint8(q)
d=262
a: *_i32(a,uint32(l1)+8)=d
r=m.G0
m.G0=r+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:base.MemoryCopy(m,j,f,b)
goto e
}
func Fn10258(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,f,l,e,c,d,n,g,o int32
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
f= *_i32(a,uint32(b)+8)
if uint32(f)<=101{goto c
}
e=8707961
d:if e==0{goto b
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
g=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
o=0
*_u8(a,uint32(c+g))=uint8(o)
b:m.G0=b+16
return
a:return
c:l= *_i32(a,uint32(f<<2)+uint32(_consts[77]))
e=l
goto d
e:base.MemoryCopy(m,g,e,c)
goto f
}
func Fn10279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,n,c,o,p,q,r,s int32
var t,d,u,v,w,x,y int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+20)
if h==0{goto d
}
d=Fn10278(m,l0,l1,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+20)
m.T0[w].(func(*base.Module,int32,int32))(m,v,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn11415(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(l0)+36)
if i==0{goto b
}
if l2!=0{goto e
}
*_i32(a,uint32(b))=l1
l=Fn13850(m,b+28,0,9337663,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
f:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(l0)+36)
m.T0[q].(func(*base.Module,int32,int32,int32))(m,o,p,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+28)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
e: *_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l2
j=Fn13850(m,b+28,0,9337226,b+16)
a=m.M
k=m.ExcPending
if k==0{c=j
goto f
}
a:return
}
func Fn10329(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,d,l,n,o,p,c,e,q,r,f,g int32
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+31
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9140414,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(o))
c= *_i32(a,uint32(p-8))
if c==0{goto e
}
r=int32(*_u8(a,uint32(b)+31))
if c==0{f= -1
goto f
}
*_i32(a,uint32(c)+20)=1
*_i32(a,uint32(c)+16)=r
f=0
f:if f!=0{goto g
}
g=3
h: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+32
return
c:d=l0+16
goto d
a:return
e:e=0
Fn13876(m,e,8520852,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g:g=2
goto h
}
func Fn10383(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,c,i int32
var j,k,l,n int64
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l1)+16)
switch e-15{case 0:goto d
case 1:goto e
default:}
a:Fn13569(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
f:m.G0=b+16
return
c:g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+4)
c=20
*_i32(a,uint32(b)+4)=l1+c
*_i32(a,uint32(b))=h+c
Fn13876(m,0,8610698,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto f
e:l= *_i64(a,uint32(l1)+20)
n= *_i64(a,uint32(l1+28))
if l^7813865635464110445|(n^7526764457484448865)==0{goto c
}
goto a
d:j= *_i64(a,uint32(l1)+20)
k= *_i64(a,uint32(l1+27))
if j^7813865635464110445|(k^8318818485403935084)!=0{goto a
}
goto c
b:return
}
func Fn10486(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,c,d,l,e,n,o,p int32
var f int64
g=m.G0
b=g-32
m.G0=b
*_i64(a,uint32(b)+24)=0
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+20
i=Fn11538(m,h,8784385,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i== -1{goto a
}
k= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(k-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:m.G0=b+32
return
b:return
e:e= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(e)+16)
if n==0{goto f
}
o= *_i32(a,uint32(b)+24)
f=Fn37439(m,d,e+20,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if 0<=f{goto g
}
*_i32(a,uint32(l1)+8)=2
goto a
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f: *_i32(a,uint32(l1)+8)=2
goto a
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto a
}
func Fn10586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,c,o,p,f,q,d,g,r,s,t,u,v int32
var h,w,x,y,i,z,A,B,e,C,D,j int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
if l1!=0{goto d
}
e:d=0
f:if d==0{goto g
}
*_i32(a,uint32(b))=l1
u=Fn13850(m,b+12,0,8620138,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=1
w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(l0)+864)
y= *_i32(a,uint32(x)+12)
i=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,w,u)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i==1{e=h
goto b
}
A= *_i32(a,uint32(l0)+136)
B= *_i32(a,uint32(A)+520)
if B!=0{e=h
goto b
}
*_i32(a,uint32(l0)+48)=d
e=i
b:C= *_i32(a,uint32(b)+12)
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=e
h:m.G0=b+16
return j
c:base.Wasm_trap_unreachable()
for{}
d:c=23656528
i:o= *_i32(a,uint32(c+4))
p=Fn37986(m,o,l1)
a=m.M
if p==0{goto j
}
f=c+28
q= *_i32(a,uint32(f))
if q!=0{c=f
goto i
}
goto e
j:d=c
goto f
g:g= *_i32(a,uint32(l0)+136)
r= *_i32(a,uint32(g)+556)
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32,int32,int32,int32))(m,g,2019,9431854,9073792)
a=m.M
t=m.ExcPending
if t==0{j=1
goto h
}
a:return 0
}
func Fn10634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,d,j,k,l,n,o,e,f,p,q,r,s int32
var t,u,v,w,x,c int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
if l1==0{goto d
}
*_i32(a,uint32(b))=l1
n=Fn13850(m,b+12,0,9154961,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto e
}
s= *_i32(a,uint32(l0)+864)
t= *_i32(a,uint32(s)+12)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
Fn11415(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=u
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+136)
j= *_i32(a,uint32(d)+556)
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,d,2000,9431854,9073558)
a=m.M
l=m.ExcPending
if l==0{c=1
goto b
}
a:return 0
e:f= *_i32(a,uint32(l0)+136)
p= *_i32(a,uint32(f)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,f,2008,9431854,8402354)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=1
goto b
}
func Fn10635(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,d,j,k,l,n,o,e,f,p,q,r,s int32
var t,u,v,w,x,c int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
if l1==0{goto d
}
*_i32(a,uint32(b))=l1
n=Fn13850(m,b+12,0,9154953,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto e
}
s= *_i32(a,uint32(l0)+864)
t= *_i32(a,uint32(s)+12)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
Fn11415(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=u
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+136)
j= *_i32(a,uint32(d)+556)
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,d,2000,9431854,9073558)
a=m.M
l=m.ExcPending
if l==0{c=1
goto b
}
a:return 0
e:f= *_i32(a,uint32(l0)+136)
p= *_i32(a,uint32(f)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,f,2008,9431854,8402354)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=1
goto b
}
func Fn10710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,c,h,d,e,i,j,k,l,n int32
var o float32
var f,p float64
_,_=i,k
g=m.G0
b=g-272
m.G0=b
if uint32(l2-1)<=2{goto c
}
d= *_i32(a,uint32(l3))
o= *_f32(a,uint32(d))
*_i32(a,uint32(l3))=d+4
f=base.F64_promote_f32(o)
e= *_i32(a,uint32(l1)+88)
if 31<=uint32(e){goto d
}
*_f64(a,uint32(b)+8)=f
*_i32(a,uint32(b))=e
k=Fn11088(m,b+16,255,9286859,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:p=Fn13787(m,b+16,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=p
e:m.G0=b+272
return
c:c=0
Fn10898(m,c,2,8513877,c)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l3))=0
goto e
}
a:return
d:i=Fn13800(m,f,6,46,101,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn10790(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,e,c,l,f,g,d,n,h,o,p,q,r int32
var s int32
var t,u int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l1!=0{goto e
}
b=61
f:e=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if e!=1{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[80]))
if c==0{goto b
}
l= *_i32(a,uint32(c))
if b==l{goto b
}
f=c+b<<3
t= *_i64(a,uint32(f)+8)
*_i64(a,uint32(f)+8)=t+1
b:g= *_i32(a,uint32(l0))
if g==0{goto a
}
if e==0{goto a
}
d= *_i32(a,uint32(g)+788)
if d==0{goto a
}
n= *_i32(a,uint32(d))
if b==n{goto a
}
h=d+b<<3
u= *_i64(a,uint32(h)+8)
*_i64(a,uint32(h)+8)=u+1
a:o= *_i32(a,uint32(l0)+64)
m.T0[o].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
q= *_i32(a,uint32(l0)+112)
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
s=m.G0
m.G0=s+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:b=62
goto f
c:return 0
}
func Fn11134(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,c,k,l,e,d,f,n,o,g,p,q,r int32
var s int32
var t int64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
k= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(k))=b
d:if b!=0{goto e
}
e= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(e)+4)=c
d=e
f:t= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d)+8)=t-1
f= *_i32(a,uint32(l0)+56)
if f!=0{goto g
}
h:o= *_i32(a,uint32(l0))
g= *_i32(a,uint32(o)+8)
if g!=0{goto i
}
j:q=int32(*_u8(a,uint32(l0)+40))
if q==1{goto k
}
Fn11415(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
l:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(c)+24)=b
goto d
e: *_i32(a,uint32(b)+28)=c
l= *_i32(a,uint32(l0)+44)
d=l
goto f
g:Fn13499(m,f)
a=m.M
n=m.ExcPending
if n==0{goto h
}
a:return
i:m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto j
k:Fn38023(m,l0)
a=m.M
goto l
}
func Fn11264(m*base.Module,l0 int32)int32{a:=m.M
var h,c,i,b,j,d,k,l,n,o,p,q,f,r,g,s int32
var t,u,e,v int32
var w int64
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+4)
b=Fn11438(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=12
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=0
*_u8(a,uint32(b)+32)=uint8(d)
w= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(b)+20)=w
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+28)=k
l= *_i32(a,uint32(i)+8)
n=Fn12025(m,l,b,c,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto b
}
q= *_i32(a,uint32(b))
f=q-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:g= -1
if n!=0{e=g
goto c
}
s=int32(*_u8(a,uint32(c)+8))
if s==0{e=g
goto c
}
t=Fn13668(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t-1
c:Fn13803(m,c)
a=m.M
v=m.ExcPending
if v==0{m.G0=c+16
return e
}
a:return 0
}
func Fn11373(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,k,l,n,f,d,g,o,p,q,b,h,r,s,t,u int32
var v,i,c,w int32
var j float64
e=0
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l1==14{goto f
}
f=0
g:if l1==13{goto h
}
d=f
i:if d!=0{goto j
}
t=int32(*_u8(a,uint32(l2)+8))
if t!=5{goto c
}
j= *_f64(a,uint32(l2))
if base.F64_eq(j,j)!=0{goto c
}
c= -1
a:w=m.G0
m.G0=w+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:f=9919
goto g
h:d=9918
goto i
j:switch l1-13{case 0:goto k
case 1:goto l
default:}
if l1!=52{b=e
goto b
}
l:q=int32(*_u8(a,uint32(l2)+8))
b=base.B2i32(q==5)
b:h=b
m:if h!=0{goto n
}
r=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
c=r
goto a
k:g=int32(*_u8(a,uint32(l2)+8))
if g==6{b=e
goto b
}
if uint32(g)<4{b=1
goto b
}
o=Fn11850(m,l2)
a=m.M
p=m.ExcPending
if p==0{h=o^1
goto m
}
d:return 0
n:c= -1
goto a
c:u=Fn13668(m,l2)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if u!=0{goto o
}
i=2
p: *_i32(a,uint32(l0)+8)=i
c=0
goto a
o:i=3
goto p
}
func Fn11394(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,w,f,g,x,y,z,h,A,B,i,C,D,j int32
var E,F,k,l,n,b,G,o,p,H,I,J,q,K,L,r int32
var s,t,N,O,P,Q,R,S,T,U,u,v,V,W,X int32
d= *_i32(a,uint32(l0)+64)
if d!=0{goto e
}
f:E= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=E& -33554433
Fn11393(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
k= *_i32(a,uint32(l0)+64)
if k!=0{goto g
}
h:V= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=V|33554432
W= *_i32(a,uint32(l0)+96)
if W!=0{goto i
}
c:return
e:e= *_i32(a,uint32(l0)+68)
c=e
j:w=int32(*_u8(a,uint32(c+25)))
if w==1{goto k
}
l:z=int32(*_u8(a,uint32(c+26)))
if z==1{goto m
}
n:i=c+27
C=int32(*_u8(a,uint32(i)))
D=C&15
*_u8(a,uint32(i))=uint8(D)
j=c+28
if uint32(j)<uint32(e+d*28){c=j
goto j
}
goto f
k:f=4
g=c+f
x= *_i32(a,uint32(g))
y= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(g))=(x-y)>>(uint(f)%32)
goto l
m:h=c+8
A= *_i32(a,uint32(h))
B= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(h))=(A-B)>>4
goto n
b:return
g:l= *_i32(a,uint32(l0)+68)
n=l+k*28
b=l
o:G=int32(*_u8(a,uint32(b+25)))
if G==1{goto p
}
q:J=int32(*_u8(a,uint32(b+26)))
if J==1{goto r
}
s:r=int32(*_u8(a,uint32(b+24)))
switch r-16{case 0,1,2,3,4,5,32,98,99,106,107,122,132,138:goto t
case 6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,100,101,102,103,104,105,108,109,110,111,112,113,114,115,116,117,118,119,120,121,123,124,125,126,127,128,129,130,131,133,134,135,136,137:goto a
default:}
s=r-180
if 16<uint32(s){goto a
}
if int32(1)<<(uint(s)%32)&82433==0{goto a
}
t:t=b+27
N=int32(*_u8(a,uint32(t)))
if N&2==0{goto a
}
if uint32(n)<=uint32(b+28){goto a
}
O=int32(*_u8(a,uint32(b+52)))
switch O-43{case 0:goto u
case 1:goto v
default:}
a:Fn13163(m,b)
a=m.M
v=b+28
if uint32(v)<uint32(n){b=v
goto o
}
goto h
p:o=4
p=b+o
H= *_i32(a,uint32(l0)+124)
I= *_i32(a,uint32(p))
*_i32(a,uint32(p))=H+I<<(uint(o)%32)
goto q
r:q=b+8
K= *_i32(a,uint32(l0)+124)
L= *_i32(a,uint32(q))
*_i32(a,uint32(q))=K+L<<4
goto s
d: *_u8(a,uint32(t))=uint8(u)
goto a
v:S=int32(*_u8(a,uint32(b+53)))
if S!=2{goto a
}
T= *_i32(a,uint32(b+32))
U= *_i32(a,uint32(b+12))
if T!=U{goto a
}
u=34
goto d
u:P=int32(*_u8(a,uint32(b+53)))
if P!=2{goto a
}
Q= *_i32(a,uint32(b+32))
R= *_i32(a,uint32(b+12))
if Q!=R{goto a
}
u=18
goto d
i:Fn13625(m,l0,0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto c
goto c
}
func Fn11402(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,k,e,au,D,E,o,f,av,F,r,aw,ax,G,H,ay int32
var az,I,s,aA,aB,J,K,aC,L,t,aD,aE,N,O,aF,u int32
var aG,aH,P,Q,aI,R,b,aJ,l,g,aK,S,T,p,h,aL int32
var U,v,aM,aN,V,W,aO,aP,X,w,aQ,aR,Y,Z,aS,aa int32
var x,aT,aU,ab,ac,aV,y,aW,aX,ad,ae,aY,aZ,af,d,n int32
var i,a0,ag,ah,q,j,a1,ai,z,a2,a3,aj,ak,a4,a5,al int32
var A,a6,a7,am,an,a8,ao,B,a9,ba,ap,aq,bb,C,bc,bd int32
var ar,as,be,at int32
c= *_i32(a,uint32(l2)+8)
if 0<=c{goto g
}
h:b= *_i32(a,uint32(l2))
if 0<=b{goto i
}
j:d= *_i32(a,uint32(l2)+4)
if 0<=d{goto k
}
l: *_i32(a,uint32(l1)+4)= -1
*_i32(a,uint32(l1)+24)=0
*_i64(a,uint32(l1)+8)= -1
return
g:k= *_i32(a,uint32(l0)+36)
e=base.I32_div_s(l2-k,int32(36))
au= *_i32(a,uint32(l0)+40)
D=au+c<<5
E= *_i32(a,uint32(D)+12)
if e!=E{goto m
}
u=k+e*36
aG= *_i32(a,uint32(u))
if c!=aG{goto n
}
Q=24
o:aI= *_i32(a,uint32(u+Q))
*_i32(a,uint32(D)+12)=aI
a:R= -1
*_i32(a,uint32(l2)+32)=R
*_i32(a,uint32(l2)+8)=R
goto h
m:o=E
b:f=k+o*36
av= *_i32(a,uint32(f)+8)
if c==av{goto p
}
az= *_i32(a,uint32(f))
if c==az{goto q
}
L= *_i32(a,uint32(f)+28)
if L!=e{o=L
goto b
}
t=k+e*36
aD= *_i32(a,uint32(t))
if c!=aD{goto r
}
O=24
s:aF= *_i32(a,uint32(t+O))
*_i32(a,uint32(f)+28)=aF
goto a
p:F= *_i32(a,uint32(f)+32)
if F!=e{o=F
goto b
}
r=k+e*36
aw= *_i32(a,uint32(r))
if c!=aw{goto t
}
H=24
u:ay= *_i32(a,uint32(r+H))
*_i32(a,uint32(f)+32)=ay
goto a
t:ax= *_i32(a,uint32(r)+4)
if ax==c{goto v
}
G=32
w:H=G
goto u
v:G=28
goto w
q:I= *_i32(a,uint32(f)+24)
if I!=e{o=I
goto b
}
s=k+e*36
aA= *_i32(a,uint32(s))
if c!=aA{goto x
}
K=24
y:aC= *_i32(a,uint32(s+K))
*_i32(a,uint32(f)+24)=aC
goto a
x:aB= *_i32(a,uint32(s)+4)
if aB==c{goto z
}
J=32
A:K=J
goto y
z:J=28
goto A
r:aE= *_i32(a,uint32(t)+4)
if aE==c{goto B
}
N=32
C:O=N
goto s
B:N=28
goto C
n:aH= *_i32(a,uint32(u)+4)
if aH==c{goto D
}
P=32
E:Q=P
goto o
D:P=28
goto E
i:aJ= *_i32(a,uint32(l2)+4)
if aJ!=b{goto F
}
aZ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+28)=aZ
G:af= -1
*_i32(a,uint32(l2)+24)=af
*_i32(a,uint32(l2))=af
goto j
F:l= *_i32(a,uint32(l0)+36)
g=base.I32_div_s(l2-l,int32(36))
aK= *_i32(a,uint32(l0)+40)
S=aK+b<<5
T= *_i32(a,uint32(S)+12)
if g!=T{goto H
}
y=l+g*36
aW= *_i32(a,uint32(y))
if b!=aW{goto I
}
ae=24
J:aY= *_i32(a,uint32(y+ae))
*_i32(a,uint32(S)+12)=aY
c:goto G
H:p=T
d:h=l+p*36
aL= *_i32(a,uint32(h)+8)
if b==aL{goto K
}
aP= *_i32(a,uint32(h))
if b==aP{goto L
}
aa= *_i32(a,uint32(h)+28)
if aa!=g{p=aa
goto d
}
x=l+g*36
aT= *_i32(a,uint32(x))
if b!=aT{goto M
}
ac=24
N:aV= *_i32(a,uint32(x+ac))
*_i32(a,uint32(h)+28)=aV
goto c
K:U= *_i32(a,uint32(h)+32)
if U!=g{p=U
goto d
}
v=l+g*36
aM= *_i32(a,uint32(v))
if b!=aM{goto O
}
W=24
P:aO= *_i32(a,uint32(v+W))
*_i32(a,uint32(h)+32)=aO
goto c
O:aN= *_i32(a,uint32(v)+4)
if aN==b{goto Q
}
V=32
R:W=V
goto P
Q:V=28
goto R
L:X= *_i32(a,uint32(h)+24)
if X!=g{p=X
goto d
}
w=l+g*36
aQ= *_i32(a,uint32(w))
if b!=aQ{goto S
}
Z=24
T:aS= *_i32(a,uint32(w+Z))
*_i32(a,uint32(h)+24)=aS
goto c
S:aR= *_i32(a,uint32(w)+4)
if aR==b{goto U
}
Y=32
V:Z=Y
goto T
U:Y=28
goto V
M:aU= *_i32(a,uint32(x)+4)
if aU==b{goto W
}
ab=32
X:ac=ab
goto N
W:ab=28
goto X
I:aX= *_i32(a,uint32(y)+4)
if aX==b{goto Y
}
ad=32
Z:ae=ad
goto J
Y:ad=28
goto Z
k:n= *_i32(a,uint32(l0)+36)
i=base.I32_div_s(l2-n,int32(36))
a0= *_i32(a,uint32(l0)+40)
ag=a0+d<<5
ah= *_i32(a,uint32(ag)+12)
if i!=ah{goto aa
}
C=n+i*36
bc= *_i32(a,uint32(C))
if d!=bc{goto ab
}
as=24
ac:be= *_i32(a,uint32(C+as))
*_i32(a,uint32(ag)+12)=be
e:at= -1
*_i32(a,uint32(l2)+28)=at
*_i32(a,uint32(l2)+4)=at
goto l
aa:q=ah
f:j=n+q*36
a1= *_i32(a,uint32(j)+8)
if d==a1{goto ad
}
a5= *_i32(a,uint32(j))
if d==a5{goto ae
}
ao= *_i32(a,uint32(j)+28)
if ao!=i{q=ao
goto f
}
B=n+i*36
a9= *_i32(a,uint32(B))
if d!=a9{goto af
}
aq=24
ag:bb= *_i32(a,uint32(B+aq))
*_i32(a,uint32(j)+28)=bb
goto e
ad:ai= *_i32(a,uint32(j)+32)
if ai!=i{q=ai
goto f
}
z=n+i*36
a2= *_i32(a,uint32(z))
if d!=a2{goto ah
}
ak=24
ai:a4= *_i32(a,uint32(z+ak))
*_i32(a,uint32(j)+32)=a4
goto e
ah:a3= *_i32(a,uint32(z)+4)
if a3==d{goto aj
}
aj=32
ak:ak=aj
goto ai
aj:aj=28
goto ak
ae:al= *_i32(a,uint32(j)+24)
if al!=i{q=al
goto f
}
A=n+i*36
a6= *_i32(a,uint32(A))
if d!=a6{goto al
}
an=24
am:a8= *_i32(a,uint32(A+an))
*_i32(a,uint32(j)+24)=a8
goto e
al:a7= *_i32(a,uint32(A)+4)
if a7==d{goto an
}
am=32
ao:an=am
goto am
an:am=28
goto ao
af:ba= *_i32(a,uint32(B)+4)
if ba==d{goto ap
}
ap=32
aq:aq=ap
goto ag
ap:ap=28
goto aq
ab:bd= *_i32(a,uint32(C)+4)
if bd==d{goto ar
}
ar=32
as:as=ar
goto ac
ar:ar=28
goto as
}
func Fn11457(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,c,n,d,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
h= *_i32(a,uint32(b))
if h!=0{goto d
}
k= *_i32(a,uint32(l0&-2097152))
if b==k{goto e
}
Fn11412(m,9034478)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
b:q=m.G0
m.G0=q+32
return
d:i= *_i32(a,uint32(b)+220)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
f:Fn11412(m,9530259)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=l-8
c= *_i32(a,uint32(b)+20)
if l0==c{goto f
}
*_i32(a,uint32(l0))=c
n= *_i32(a,uint32(b)+16)
d=8
*_i32(a,uint32(l0)+4)=n^(l0+4^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(c,d)))
*_i32(a,uint32(b)+20)=l0
goto b
}
func Fn11458(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,c,n,d,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
h= *_i32(a,uint32(b))
if h!=0{goto d
}
k= *_i32(a,uint32(l0&-2097152))
if b==k{goto e
}
Fn11412(m,9034478)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
b:q=m.G0
m.G0=q+32
return
d:i= *_i32(a,uint32(b)+220)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
f:Fn11412(m,9530259)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=l-32
c= *_i32(a,uint32(b)+32)
if l0==c{goto f
}
*_i32(a,uint32(l0))=c
n= *_i32(a,uint32(b)+16)
d=8
*_i32(a,uint32(l0)+28)=n^(l0+28^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(c,d)))
*_i32(a,uint32(b)+32)=l0
goto b
}
func Fn11459(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,c,n,d,o,p,q int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
h= *_i32(a,uint32(b))
if h!=0{goto d
}
k= *_i32(a,uint32(l0&-2097152))
if b==k{goto e
}
Fn11412(m,9034478)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
b:q=m.G0
m.G0=q+32
return
d:i= *_i32(a,uint32(b)+220)
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
f:Fn11412(m,9530259)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=l-56
c= *_i32(a,uint32(b)+44)
if l0==c{goto f
}
*_i32(a,uint32(l0))=c
n= *_i32(a,uint32(b)+16)
d=8
*_i32(a,uint32(l0)+52)=n^(l0+52^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(c,d)))
*_i32(a,uint32(b)+44)=l0
goto b
}
func Fn11576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,c,j,d,b,k,e,f,g,l,n,o,p,q,r,h int32
var s,t int32
_=o
i=m.G0
c=i-16
m.G0=c
*_i32(a,uint32(c))=l3
j= *_i32(a,uint32(l3)+4)
if j&64!=0{goto c
}
d=262
d: *_i32(a,uint32(c)+8)=d
b=Fn11462(m,(l2+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
if l2!=0{goto e
}
f:f=0
*_u8(a,uint32(l2+e))=uint8(f)
g= *_i32(a,uint32(l0))
l= *_i32(a,uint32(g)+20)
n= *_i32(a,uint32(l)+24)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,b,c,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(b))
h=r-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:Fn13803(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=c+16
return
c:d=6
goto d
a:return
e:base.MemoryCopy(m,e,l1,l2)
goto f
}
func Fn11732(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,B,i,C,d,D,E,j,k,F,e,f,G,H,l,n int32
var I,o,p,q,r,s,t,J,g,u,v,b,w,c,K,x int32
var y,z,A int32
h=0
B= *_i32(a,uint32(l0)+28)
if B!=2{goto c
}
d=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto d
}
j=1
k=Fn11520(m,d,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if k==0{o=d
p=j
goto e
}
e=k
f:f=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==6{goto g
}
l=2
n=Fn11520(m,f,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if n!=0{g=n
goto b
}
o=f
p=l
e:q=4
r=o
s=p
t=9
h:Fn11503(m,t,s,0,q,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:u=20
v=e+u
b= *_i32(a,uint32(e)+16)
w=g+u
c= *_i32(a,uint32(g)+16)
if v==w{goto i
}
K=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto j
}
x=c
k:y=Fn37983(m,v,w,x)
a=m.M
if y!=0{goto l
}
z=base.B2i32(uint32(c)<uint32(b))-K
m:A=z
n: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(A)
return
c:i=2
Fn11502(m,i,i)
a=m.M
C=m.ExcPending
if C==0{q=0
r=h
s=h
t=1
goto h
}
a:return
d:E= *_i32(a,uint32(d))
e=E
goto f
g:H= *_i32(a,uint32(f))
g=H
goto b
i:A=0
goto n
j:x=b
goto k
l:z=y
goto m
}
func Fn11734(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,G,o,H,d,I,J,p,q,K,e,f,L,N,r,s int32
var O,t,u,v,w,x,y,P,g,z,A,b,B,c,Q,h int32
var i,j,C,R,D,S,E,k,F,l int32
n=0
G= *_i32(a,uint32(l0)+28)
if G!=2{goto e
}
d=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto f
}
p=1
q=Fn11520(m,d,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if q==0{t=d
u=p
goto g
}
e=q
h:f=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto i
}
r=2
s=Fn11520(m,f,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s!=0{g=s
goto c
}
t=f
u=r
g:v=4
w=t
x=u
y=9
j:Fn11503(m,y,x,0,v,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
c:z=20
A=e+z
b= *_i32(a,uint32(e)+16)
B=g+z
c= *_i32(a,uint32(g)+16)
if A==B{goto k
}
Q=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto l
}
h=c
m:if h==0{goto b
}
i=A
j=B
C=h
n:R=int32(*_u8(a,uint32(i)))
D=int32(*_u8(a,uint32(R)+uint32(_consts[44])))
S=int32(*_u8(a,uint32(j)))
E=int32(*_u8(a,uint32(S)+uint32(_consts[44])))
if D==E{goto o
}
l=D-E
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
return
e:o=2
Fn11502(m,o,o)
a=m.M
H=m.ExcPending
if H==0{v=0
w=n
x=n
y=1
goto j
}
a:return
f:J= *_i32(a,uint32(d))
e=J
goto h
i:N= *_i32(a,uint32(f))
g=N
goto c
k:l=0
goto d
b:l=base.B2i32(uint32(c)<uint32(b))-Q
goto d
l:h=b
goto m
o:k=1
F=C-k
if F!=0{i=i+k
j=j+k
C=F
goto n
}
goto b
goto b
}
func Fn11779(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,f,q,r,e,c,d,s,g,t int32
var u,v,h,i int32
var w int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,8685424,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(o))
w=int64(*_i32(a,uint32(p)+16))
f=Fn13327(m,28094152,w)
a=m.M
if f==0{goto d
}
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q)+8)
e=r
e:if e!=0{goto f
}
u= *(*int32)(unsafe.Add(a,_consts[42]))
v= *_i32(a,uint32(u)+44)
h=v
i=6
g: *_i32(a,uint32(l1)+8)=i
*_i32(a,uint32(l1))=h
goto c
d:e=0
goto e
f:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto h
}
i:t=0
*_u8(a,uint32(c+g))=uint8(t)
h=d
i=262
goto g
h:base.MemoryCopy(m,g,e,c)
goto i
}
func Fn11782(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,j,k,l,n,o,p,q,d,r,c,e,s,t int32
var u,v,f,g int32
h=0
i=m.G0
b=i-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(h)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
k=Fn11538(m,j,9136266,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
p=int32(*_u8(a,uint32(b)+15))
if p==1{goto d
}
d= *(*int32)(unsafe.Add(a,_consts[83]))
if d==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[84]))
c=r
e=d<<5
e:s=int32(*_u8(a,uint32(c+8)))
if s!=0{goto f
}
c:f=32
g=e-f
if g!=0{c=c+f
e=g
goto e
}
b:m.G0=b+16
return
a:return
d:Fn13523(m,28093036,8672,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+20)
Fn11571(m,l1,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn11809(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,n,e,o,p,q,c,r,f,s,g,h,i,t int32
var u,d,v,w,b int32
j= *_i32(a,uint32(l0)+204)
if j!=0{goto b
}
g=0
*_i32(a,uint32(l1))=g
h=g
c: *_i32(a,uint32(l2))=h
i=0
t=int32(*_u8(a,uint32(l0)+48))
if t!=2{b=i
goto a
}
u=int32(*_u8(a,uint32(l0)+54))
if u&128!=0{b=i
goto a
}
d= *_i32(a,uint32(l0)+120)
if d&1==0{b=d
goto a
}
v= *(*int32)(unsafe.Add(a,_consts[21]))
w= *_i32(a,uint32(v+d))
b=w
a:return b
b:k=28090392
l= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[86]))=l
n= *_i32(a,uint32(l0)+204)
e= *(*int32)(unsafe.Add(a,_consts[86]))
o= *(*int32)(unsafe.Add(a,_consts[87]))
if e==o{goto d
}
c=e
e: *_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=n
r= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[86]))=r+16
f= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(l1))=f
s= *(*int32)(unsafe.Add(a,_consts[86]))
h=(s-f)>>4
goto c
d:Fn13218(m,k)
a=m.M
p=m.ExcPending
if p==0{q= *(*int32)(unsafe.Add(a,_consts[86]))
c=q
goto e
}
return 0
}
func Fn11994(m*base.Module,l0 int32){a:=m.M
var r,h,c,b,s,i,t,f,g,j,k,l,d,n,e,o int32
var u,p,v,w,q,x,y int32
if l0==0{goto c
}
r=int32(*_u8(a,uint32(l0)+8))
if r!=8{goto c
}
h= *_i32(a,uint32(l0))
c= *_i32(a,uint32(h)+16)
if c==0{goto d
}
b= *(*int32)(unsafe.Add(a,_consts[88]))
if b!=c{goto e
}
p=h
f:Fn11965(m,p)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
d:q=0
Fn13876(m,q,8950598,q)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13803(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:Fn13872(m,16,8715551,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:s=int32(*_u8(a,uint32(b)+16))
if s&1!=0{goto g
}
l=c
h:d= *_i32(a,uint32(l)+8)
n=base.B2i32(d==b)
if d==b{e=n
goto b
}
if d!=0{l=d
goto h
}
e=n
b:o=e
i:if o==0{goto d
}
u= *_i32(a,uint32(l0))
p=u
goto f
g:i= *_i32(a,uint32(c)+312)
if i==0{goto j
}
t= *_i32(a,uint32(c)+328)
f=t
g=i-1
k:j= *_i32(a,uint32(f))
k=base.B2i32(j==b)
if j==b{e=k
goto b
}
if g!=0{f=f+4
g=g-1
goto k
}
e=k
goto b
j:o=0
goto i
a:return
}
func Fn12059(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,n,d,o,e,f,p,g,h,q,r,s,i,b,t int32
var u,v,w,x,y,z,j,A,k,B int32
var C int64
_=w
l=m.G0
c=l-32
m.G0=c
n= *(*int32)(unsafe.Add(a,_consts[49]))
if n!=0{goto b
}
C= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(c)+16)=C
d=Fn11835(m,c+16)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
e=int32(*_u8(a,uint32(l1)+8))
if e==10{goto d
}
g=l1
h=e
e:switch h&255-2{case 0:goto f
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
default:i=8793884
}
u:b=i
a:t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(t)+4)
v= *_i32(a,uint32(l0)+8)
w=Fn11837(m,v,c+28,c+24,0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c)+12)=d
y= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+8)=y
Fn13878(m,9203525,c)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
j= *_i32(a,uint32(d)+4)
if j&64!=0{goto b
}
A= *_i32(a,uint32(d))
k=A-1
*_i32(a,uint32(d))=k
if k!=0{goto b
}
if j&128!=0{goto v
}
Fn11415(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b:m.G0=c+32
return
c:return
s:i=8787396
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
l:q= *_i32(a,uint32(g))
r= *_i32(a,uint32(q)+16)
s= *_i32(a,uint32(r)+4)
b=s+20
goto a
d:f= *_i32(a,uint32(l1))
p=int32(*_u8(a,uint32(f)+16))
g=f+8
h=p
goto e
v:Fn38023(m,d)
a=m.M
goto b
}
func Fn12078(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,b,o,p,e,q,c,f,g,r,h,i,s,j,k int32
var l,t int32
d=0
n=m.G0
b=n-32
m.G0=b
if l0==d{c=d
}else{if l1==0{c=d
}else{o= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(l1){c=d
}else{p= *_i32(a,uint32(l0)+28)
e=20
q= *_i32(a,uint32(p+l1*e-e))
c=q+e
}
}
}
f=9844351
g= *_i32(a,uint32(l0)+12)
if g!=0{r= *_i32(a,uint32(g)+4)
h=9362338
i=r+20
}else{h=f
i=f
}
s= *_i32(a,uint32(l0)+8)
if c!=0{j=9560404
}else{j=9844351
}
*_i32(a,uint32(b+24))=j
if c!=0{k=c
}else{k=9844351
}
*_i32(a,uint32(b+20))=k
if c!=0{l=9582593
}else{l=9844351
}
*_i32(a,uint32(b+16))=l
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=i
Fn13870(m,2,8758191,b)
a=m.M
t=m.ExcPending
if t!=0{return
}
m.G0=b+32
return
}
func Fn12116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13656(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13660(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13661(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13666(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12146(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13675(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13676(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13672(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13673(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,j,k,c,l,n,o,p,q,d,r,e,s,t int32
var u,v,f,w,g,x,y,z int32
_=n
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l2)+8)
if h==0{goto d
}
b=l2
e:j= *_i32(a,uint32(l3)+8)
if j==0{goto f
}
c=l3
g:l= *_i32(a,uint32(l1)+12)
n=Fn13674(m,l0+l,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l1)+25))
if p&6==0{goto b
}
q=int32(*_u8(a,uint32(b)+9))
if q==0{goto b
}
d= *_i32(a,uint32(b))
r= *_i32(a,uint32(d))
e=r-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
s= *_i32(a,uint32(b))
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto c
}
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
f= *_i32(a,uint32(c))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
d:Fn12084(m,l0)
a=m.M
i=m.ExcPending
if i==0{b=28089048
goto e
}
a:return 0
f:Fn12086(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28089048
goto g
}
func Fn12378(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,o,f,p,q,c,r,s,g,t,u,d,v,h int32
var w,i,x,y,z,e,A,j,B,k,C,D,E int32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n==12{goto d
}
f=b
e:p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+32)
c=l0+q
r=int32(*_u8(a,uint32(c)+8))
if r==12{goto f
}
g=c
g:Fn12379(m,f,p,g,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+4)
d=l0+u
v=int32(*_u8(a,uint32(d)+9))
if v==0{goto b
}
h= *_i32(a,uint32(d))
w= *_i32(a,uint32(h))
i=w-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
x= *_i32(a,uint32(d))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:z= *_i32(a,uint32(l1)+32)
e=l0+z
A=int32(*_u8(a,uint32(e)+9))
if A==0{goto c
}
j= *_i32(a,uint32(e))
B= *_i32(a,uint32(j))
k=B-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
C= *_i32(a,uint32(e))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:E= *_i32(a,uint32(l0))
return E+56
d:o= *_i32(a,uint32(b))
f=o
goto e
f:s= *_i32(a,uint32(c))
g=s
goto g
a:return 0
}
func Fn12951(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,j,k,d,e,l,n,o,f,g,p,q,r,h int32
_=n
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(b)+8))
if 2<=uint32(i){goto a
}
h=l1+28
b:return h
a:c= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(l1)+12)
d=l0+k
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=j
*_i32(a,uint32(d))=c
if e&65280!=0{goto c
}
d:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[89]))
f=o-1
*(*int32)(unsafe.Add(a,_consts[89]))=f
g= *_i32(a,uint32(l1)+8)
if f==0{goto e
}
f:p=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if p!=1{h=g
goto b
}
q=Fn12112(m,l0,g)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
return q
c:l= *_i32(a,uint32(c))
*_i32(a,uint32(c))=l+1
goto d
e: *(*int32)(unsafe.Add(a,_consts[89]))=65536
m.Gophper.Yield(m)
a=m.M
goto f
g:return 0
}
func Fn13821(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,d,n,b,e,f,o,p,g,q,r,s,c,t,u int32
var h,i,j,v int32
var w int64
k=28090392
l= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[86]))=l
d= *_i32(a,uint32(l0-36))
if d!=0{goto b
}
c:j= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(l1))=j
v= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(l2))=(v-j)>>4
return 0
b:n= *_i32(a,uint32(l0-40))
b=n
e=d<<5
d:f=b+8
o=int32(*_u8(a,uint32(f)))
if o==0{goto a
}
p=int32(*_u8(a,uint32(b+9)))
if p==0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[86]))
q= *(*int32)(unsafe.Add(a,_consts[87]))
if g==q{goto e
}
c=g
f:w= *_i64(a,uint32(b))
t= *_i32(a,uint32(f))
*_i32(a,uint32(c)+8)=t
*_i64(a,uint32(c))=w
u= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[86]))=u+16
a:h=32
i=e-h
if i!=0{b=b+h
e=i
goto d
}
goto c
e:Fn13218(m,k)
a=m.M
r=m.ExcPending
if r==0{s= *(*int32)(unsafe.Add(a,_consts[86]))
c=s
goto f
}
return 0
}
func Fn14018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,d,o,h,i,j,p,f,b,q,r,g,s,t,k,l int32
var u,v,e,w,x,c int32
_=w
n=m.G0
d=n-512
m.G0=d
if l0<0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[91]))
if o<=l0{goto h
}
h= *(*int32)(unsafe.Add(a,_consts[92]))
if h==0{goto i
}
i=h+l0*20
j= *_i32(a,uint32(i))
if 0<=j{f=j
goto c
}
p=int32(*_u8(a,uint32(i)+8))
if p!=1{f=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
f= -1
c:b=f
b:if b<0{goto j
}
q= *(*int32)(unsafe.Add(a,_consts[93]))
if q<=b{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[94]))
g=r+b*12
s=int32(*_u8(a,uint32(g)))
if s!=1{goto d
}
t=int32(*_u8(a,uint32(g)+2))
if t!=1{goto k
}
d: *(*int32)(unsafe.Add(a,_consts[45]))=57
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
v=int32(*_u8(a,uint32(g)+1))
e=m.Gophper.Sock_connect(m,b,d,l,v)
a=m.M
if e==0{goto l
}
if e==27{goto m
}
f: *(*int32)(unsafe.Add(a,_consts[45]))=e
c=k
goto a
e:return 0
l:c=e
goto a
m:w=Fn14117(m)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
goto f
goto f
}
func Fn14022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,e,f,g,n,d,b,o,p,q,r,c,h,i,j,s int32
var t,k,u,v int32
if l0<0{goto d
}
l= *(*int32)(unsafe.Add(a,_consts[91]))
if l<=l0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[92]))
if e==0{goto f
}
f=e+l0*20
g= *_i32(a,uint32(f))
if 0<=g{d=g
goto b
}
n=int32(*_u8(a,uint32(f)+8))
if n!=1{d=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
d= -1
b:b=d
a:if b<0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[93]))
if b<o{goto h
}
i:r=m.G0
c=r-16
m.G0=c
h= -1
*_i32(a,uint32(c)+12)=h
i=Fn37755(m,b,0,c+12)
a=m.M
if i!=0{goto j
}
if l1==0{goto c
}
if l2==0{goto c
}
j= *_i32(a,uint32(l2))
if j!=0{goto k
}
l: *_i32(a,uint32(l2))=16
s=0
*_u16(a,uint32(l1))=uint16(s)
c:t= *_i32(a,uint32(c)+12)
k=t
m:m.G0=c+16
return k
d:b=l0
goto a
e:b=l0
goto a
f:b=l0
goto a
g:return-1
n:u=Fn14023(m,b,l1,l2,0)
a=m.M
v=m.ExcPending
if v!=0{goto o
}
return u
h:p= *(*int32)(unsafe.Add(a,_consts[94]))
q=int32(*_u8(a,uint32(p+b*12)))
if q!=0{goto n
}
goto i
j: *(*int32)(unsafe.Add(a,_consts[45]))=i
k=h
goto m
k:base.MemoryFill(m,l1,int32(0),j)
goto l
o:return 0
}
func Fn14041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,e,f,g,q,d,b,r,s,h,t,u,i,j,k,v int32
var l,n,o,c,w,x int32
_=w
if l0<0{goto d
}
p= *(*int32)(unsafe.Add(a,_consts[91]))
if p<=l0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[92]))
if e==0{goto f
}
f=e+l0*20
g= *_i32(a,uint32(f))
if 0<=g{d=g
goto b
}
q=int32(*_u8(a,uint32(f)+8))
if q!=1{d=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
d= -1
b:b=d
a:if 0<=b{goto g
}
h:return-1
d:b=l0
goto a
e:b=l0
goto a
f:b=l0
goto a
g:r= *(*int32)(unsafe.Add(a,_consts[93]))
if b<r{goto i
}
j:if uint32(l1-4)<4294967293{j=28
goto c
}
u=m.Wasi_snapshot_preview1.Sock_shutdown(m,b,l1)
a=m.M
i=u&65535
if i!=0{j=i
goto c
}
k=0
k:return k
l:v=int32(*_u8(a,uint32(h)+2))
if v==1{goto m
}
l=2
if l1==l{goto n
}
n=3
o:if l1==1{goto p
}
o=n
q:c=m.Gophper.Sock_shutdown(m,b,o)
a=m.M
if c==0{goto r
}
if c==27{goto s
}
t: *(*int32)(unsafe.Add(a,_consts[45]))=c
goto h
i:s= *(*int32)(unsafe.Add(a,_consts[94]))
h=s+b*12
t=int32(*_u8(a,uint32(h)))
if t!=0{goto l
}
goto j
c: *(*int32)(unsafe.Add(a,_consts[45]))=j
k= -1
goto k
m: *(*int32)(unsafe.Add(a,_consts[45]))=57
return-1
n:n=l
goto o
p:o=1
goto q
r:return c
s:w=Fn14117(m)
a=m.M
x=m.ExcPending
if x==0{goto t
}
return 0
}
func Fn14188(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,a,h,i,d,j,k,l,n,e,o,p,q,r,c,s int32
var t,u,f,v int32
g=m.G0
a=g-48
m.G0=a
h= *(*int32)(unsafe.Add(b,uint32(l2)))
if h==0{goto c
}
Fn14153(m,a+32,a+16)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
d=Fn31610(m,a,8)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto d
}
Fn14159(m,a,l1,l2)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn14191(m,a+32,a+16,a,l2)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
o= *(*int32)(unsafe.Add(b,uint32(a)+32))
if o!=1{c=e
goto b
}
p= *(*int32)(unsafe.Add(b,uint32(a)+44))
q= *(*int32)(unsafe.Add(b,uint32(p)))
if q!=1{c=e
goto b
}
Fn14159(m,l0,a+16,l2)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
c=1
b:Fn31597(m,a+32)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn31597(m,a+16)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn31597(m,a)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
f=c
e:m.G0=a+48
return f
f:Fn14149(m,9722699)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:f=0
goto e
a:return 0
d:if d== -2{goto f
}
Fn14151(m)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14332(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,c,n,d,o,p,q,e,j,r,s,t,u,f,v int32
var g,w,h,x,y,z,i,k,A,B,C int32
var D int64
_,_=o,x
b= *_i32(a,uint32(l0))
if b==0{goto b
}
l= *_i32(a,uint32(b)+16)
c=l+1
n= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(n){e=c
j=b
goto c
}
d=c
d:o=Fn13743(m,l0,d,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0))
e=d
j=q
c:r=112
*_u8(a,uint32(e+j+19))=uint8(r)
s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+16)=e
D=Fn14333(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn14317(m,l0,D)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f= *_i32(a,uint32(l0))
if f==0{goto e
}
v= *_i32(a,uint32(f)+16)
g=v+1
w= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(w){i=g
k=f
goto f
}
h=g
g:x=Fn13743(m,l0,h,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0))
i=h
k=z
f:A=111
*_u8(a,uint32(i+k+19))=uint8(A)
B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+16)=i
Fn14334(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
b:d=1
goto d
a:return
e:h=1
goto g
}
func Fn14389(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,n,o,f,i,c,p,q,j,b,k,d,r,l,s,t int32
var g,h,u,v,z,w,x,A,y int32
e=Fn37997(m,l1)
a=m.M
if e==0{goto b
}
n= *_i32(a,uint32(l0)+128)
o= *_i32(a,uint32(l0)+136)
if n!=o{goto c
}
d: *_i32(a,uint32(l0)+208)=e
*_i32(a,uint32(l0)+204)=l1
return 1
b: *_i32(a,uint32(l0)+4)=8395441
*_i32(a,uint32(l0))=7
return 0
c:f=n
e:i= *_i32(a,uint32(f+4))
c=Fn37997(m,i)
a=m.M
if uint32(e)<=uint32(c){goto f
}
if c==0{goto g
}
p=int32(*_u8(a,uint32(i)))
if p==0{goto h
}
q=1
j=i+q
b=l1
k=c-q
d=p
i:r=int32(*_u8(a,uint32(b)))
if d!=r{g=b
h=d
goto a
}
if r==0{g=b
h=d
goto a
}
if k==0{g=b
h=d
goto a
}
l=1
s=b+l
t=int32(*_u8(a,uint32(j)))
if t!=0{j=j+l
b=s
k=k-l
d=t
goto i
}
g=s
h=0
a:u=g
v=h
j:z=int32(*_u8(a,uint32(u)))
w=v-z
k:if w==0{x= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+196)=x
A=Fn37997(m,x)
a=m.M
*_i32(a,uint32(l0)+208)=e-c
*_i32(a,uint32(l0)+204)=l1+c
*_i32(a,uint32(l0)+200)=A
return 1
}
f:y=f+8
if y!=o{f=y
goto e
}
goto d
g:w=0
goto k
h:u=l1
v=0
goto j
}
func Fn14641(m*base.Module,l0 int32)int32{b:=m.M
var g,L,c,k,l,N,O,P,p,a,d,n,q,r,s,o int32
var t,u,v,w,h,x,y,z,A,B,C,D,E,F,G,e int32
var H,I,f,i,Q,R,S,J,K,T,j int32
g=0
L=m.G0
c=L-16
m.G0=c
if l0==g{j=g
goto c
}
k=int32(*(*int8)(unsafe.Add(b,uint32(l0))))
*(*int32)(unsafe.Add(b,uint32(c)+12))=k
l=l0+1
if k<0{goto e
}
p=l
a=k
f:if uint32(a-592)<89{goto a
}
if uint32(a-506)<30{goto a
}
d=a& -2
if d==500{goto a
}
if uint32(a-461)<36{goto a
}
if uint32(a-384)<68{goto a
}
if uint32(a-330)<53{goto a
}
if uint32(a-321)<8{goto a
}
if uint32(a-308)<11{goto a
}
if uint32(a-256)<50{goto a
}
n=a& -8
if n==248{goto a
}
if uint32(a-216)<31{goto a
}
if uint32(a-192)<23{goto a
}
if uint32(a&-33-65)<26{goto a
}
if uint32(a-699)<7{goto a
}
q=a-902
if int32(1)<<(uint(q)%32)&93!=0{goto g
}
r=0
h:if r!=0{goto a
}
if uint32(a-910)<20{goto a
}
if uint32(a-931)<44{goto a
}
s=a-976
if base.B2i32(uint32(s)<=16)&(int32(base.Ui32(int32(87167))>>(uint(s)%32))&1)!=0{goto a
}
if d==1272{goto a
}
if uint32(a-1262)<8{goto a
}
if uint32(a-1232)<28{goto a
}
if uint32(a-1227)<2{goto a
}
if uint32(a-1223)<2{goto a
}
if uint32(a-1168)<53{goto a
}
if uint32(a-1118)<36{goto a
}
if uint32(a-1105)<12{goto a
}
if uint32(a-1038)<66{goto a
}
if uint32(a-994)<18{goto a
}
if uint32(a-1025)<12{goto a
}
o=a& -4
if o==1744{goto a
}
if uint32(a-1728)<15{goto a
}
if uint32(a-1722)<5{goto a
}
if uint32(a-1649)<71{goto a
}
if uint32(a-1601)<10{goto a
}
if uint32(a-1569)<26{goto a
}
if uint32(a-1520)<3{goto a
}
if uint32(a-1488)<27{goto a
}
if uint32(a-1377)<38{goto a
}
if a==1369{goto a
}
if uint32(a-1329)<38{goto a
}
t=a-1749
if int32(1)<<(uint(t)%32)&196609!=0{goto i
}
u=0
j:if u!=0{goto a
}
if uint32(a-2451)<22{goto a
}
if uint32(a-2447)<2{goto a
}
if uint32(a-2437)<8{goto a
}
if uint32(a-2392)<10{goto a
}
if a==2365{goto a
}
if uint32(a-2309)<53{goto a
}
v=a-2474
if base.B2i32(uint32(v)<9)&int32(base.Ui32(int32(383))>>(uint(v)%32))!=0{goto a
}
if uint32(a-2579)<22{goto a
}
switch a-2486{case 0,1,2,3,38,39,41,42,43,58,59,79,80,81,82,83,84,89,90,116,117,118,119,120,121,122,124,125,127,128,130,131,163,164,165,166,168:e=1
goto b
default:}
if uint32(a-2674)<3{goto a
}
w=a-2693
if base.B2i32(uint32(w)<9)&int32(base.Ui32(int32(383))>>(uint(w)%32))!=0{goto a
}
if uint32(a-2707)<22{goto a
}
h=1
switch a-2703{case 0,1,2,27,28,29,30,31,32,33,35,36,38,39,40,41,42,46,81:e=h
goto b
default:}
if uint32(a-2835)<22{goto a
}
switch a-2821{case 0,1,2,3,4,5,6,7,10,11,37,38,39,40,41,42,43,45,46,49,50,51,52,56,87,88,90,91,92,128,129,130,131,132,133,137,138,139,141,142,143,144,148,149,151:e=h
goto b
default:}
if uint32(a-3242)<10{goto a
}
if uint32(a-3218)<23{goto a
}
if uint32(a-3214)<3{goto a
}
if uint32(a-3205)<8{goto a
}
if d==3168{goto a
}
if uint32(a-3125)<5{goto a
}
if uint32(a-3114)<10{goto a
}
if uint32(a-3090)<23{goto a
}
if uint32(a-3086)<3{goto a
}
if uint32(a-3077)<8{goto a
}
if uint32(a-2999)<3{goto a
}
if uint32(a-2990)<8{goto a
}
if uint32(a-2984)<3{goto a
}
if d==2974{goto a
}
if uint32(a-2979)<2{goto a
}
x=a-3253
if uint32(x)<42{goto k
}
l:if uint32(a-3585)<46{goto a
}
if d==3424{goto a
}
if uint32(a-3370)<16{goto a
}
if uint32(a-3346)<23{goto a
}
if uint32(a-3342)<3{goto a
}
if d==3296{goto a
}
if uint32(a-3333)<8{goto a
}
switch a-3632{case 0,2,3,16,17,18,19,20,21,81,82,84,87,88,90,93:e=h
goto b
default:}
if o==3732{goto a
}
if uint32(a-3737)<7{goto a
}
y=a-3745
if base.B2i32(uint32(y)<7)&int32(base.Ui32(int32(87))>>(uint(y)%32))!=0{goto a
}
if d==3754{goto a
}
z=a-3757
if base.B2i32(uint32(z)<=16)&(int32(base.Ui32(int32(65643))>>(uint(z)%32))&1)!=0{goto a
}
if uint32(a-4304)<39{goto a
}
if uint32(a-4256)<38{goto a
}
if uint32(a-3913)<33{goto a
}
if uint32(a-3776)<5{goto a
}
if n==3904{goto a
}
A=a-4352
if base.B2i32(uint32(A)<10)&int32(base.Ui32(int32(749))>>(uint(A)%32))!=0{goto a
}
if uint32(a-4363)<2{goto a
}
switch a-4366{case 0,1,2,3,4,46,48,50,62,64,66,70,71,75,81,82,83,85,87,89,91:e=1
goto b
default:}
if uint32(a-4461)<2{goto a
}
B=a-4466
if 58<=uint32(B){goto m
}
if d==4526{goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(162147178771382283))>>(uint(base.I64_extend_i32_u(B))%64)))&1!=0{goto a
}
n:switch a-4535{case 0,1,3,5,6,7,8,9,10,11,52,57,66:e=1
goto b
default:}
if n==8016{goto a
}
if uint32(a-8008)<6{goto a
}
if uint32(a-7968)<38{goto a
}
if uint32(a-7960)<6{goto a
}
if uint32(a-7936)<22{goto a
}
if uint32(a-7680)<156{goto a
}
if uint32(a-7840)<90{goto a
}
C=a-8025
if int32(1)<<(uint(C)%32)&21!=0{goto o
}
D=0
p:if D!=0{goto a
}
if uint32(a-8031)<31{goto a
}
if uint32(a-8064)<53{goto a
}
E=a-8118
if base.B2i32(uint32(E)<=8)&(int32(base.Ui32(int32(383))>>(uint(E)%32))&1)!=0{goto a
}
if uint32(a-8178)<3{goto a
}
if uint32(a-8160)<13{goto a
}
if uint32(a-8150)<6{goto a
}
if o==8144{goto a
}
if uint32(a-8130)<3{goto a
}
if uint32(a-8134)<7{goto a
}
if uint32(a-8182)<7{goto a
}
F=a-8486
if int32(1)<<(uint(F)%32)&305!=0{goto q
}
G=0
r:if G!=0{goto a
}
if uint32(a-44032)<11172{goto a
}
if uint32(a-12549)<40{goto a
}
if uint32(a-12449)<90{goto a
}
if uint32(a-8576)<3{goto a
}
if uint32(a-12353)<84{e=1
goto b
}
H=base.B2i32(uint32(a-19968)<20902)|base.B2i32(uint32(a-12321)<9)|base.B2i32(a==12295)
s:if H!=0{goto d
}
I= *(*int32)(unsafe.Add(b,uint32(c)+12))
if I==95{goto d
}
if I!=58{j=g
goto c
}
d:f=p
t:i=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if i==0{goto u
}
*(*int32)(unsafe.Add(b,uint32(c)+12))=i
if base.I32_extend8_s(i)<0{goto v
}
J=i
K=f
w:T=Fn14711(m,J)
b=m.M
if T!=0{f=K+1
goto t
}
j=g
c:m.G0=c+16
return j
e:N=Fn14453(m,l,c+12)
b=m.M
O=m.ExcPending
if O==0{P= *(*int32)(unsafe.Add(b,uint32(c)+12))
p=N+l
a=P
goto f
}
x:return 0
b:H=e
goto s
a:e=1
goto b
g:r=base.B2i32(uint32(q)<=6)
goto h
i:u=base.B2i32(uint32(t)<=17)
goto j
k:if base.I32_wrap_i64(int64(base.Ui64(int64(2199023255583))>>(uint(base.I64_extend_i32_u(x))%64)))&1!=0{e=h
goto b
}
goto l
m:if d==4526{goto a
}
goto n
o:D=base.B2i32(uint32(C)<=4)
goto p
q:G=base.B2i32(uint32(F)<=8)
goto r
u:j=1
goto c
v:Q=Fn14453(m,f,c+12)
b=m.M
R=m.ExcPending
if R!=0{goto x
}
S= *(*int32)(unsafe.Add(b,uint32(c)+12))
J=S
K=Q+f
goto w
}
func Fn14656(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,h,b,c,e,i,j,k,l,f,n,o,g,p,q,r int32
var s,t,u,v int32
if l2==0{goto b
}
d= *_i32(a,uint32(l2)+24)
if d==0{goto b
}
h= *_i32(a,uint32(l0)+68)
b=d
d:c=int32(*_i8(a,uint32(b)))
if c==0{goto e
}
e=c-9
if base.B2i32(uint32(e)<24)&int32(base.Ui32(int32(8388619))>>(uint(e)%32))|base.B2i32(c==13)==0{b=b+1
goto d
}
i= *_i32(a,uint32(h)+28)
if i!=0{goto f
}
g:f=555
h:Fn14611(m,l0,l1,l2,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e:o= *_i32(a,uint32(l2)+24)
g=Fn14657(m,l0,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g==0{goto c
}
if l1==g{goto c
}
q= *_i32(a,uint32(l1)+60)
if q!=0{goto i
}
Fn14611(m,l0,l1,l2,547)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn14611(m,l0,l1,l2,598)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
f:j= *_i32(a,uint32(l2)+24)
k=Fn14641(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{f=658
goto h
}
goto g
a:return
c:t= *_i32(a,uint32(l2)+24)
Fn14658(m,l0,t,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
i:Fn14611(m,l0,l1,l2,548)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
}
func Fn14720(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,o,f,g,c,h,p,i,q,d,r,s,t,u,v int32
var w,x,j,y,z,A,B,k,C,D,E,F,l,G,H,I int32
var n int32
e= *_i32(a,uint32(l1)+20)
if e!=0{goto d
}
e:return
d:b=e
f:o= *_i32(a,uint32(b)+20)
if o==0{goto b
}
f= *_i32(a,uint32(b)+4)
if f==0{goto b
}
g= *_i32(a,uint32(f))
if base.B2i32(g!=87)&base.B2i32(g!=64)!=0{goto b
}
c=0
if l1==c{d=c
goto c
}
h= *_i32(a,uint32(l1)+28)
if h==0{d=c
goto c
}
p= *_i32(a,uint32(h))
i=p-1
if 63<uint32(i){d=c
goto c
}
q=int32(*_u8(a,uint32(i)+uint32(_consts[95])))
d=q
c:if d==0{goto b
}
r= *_i32(a,uint32(b)+24)
Fn14636(m,l0,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+20)=t
u= *_i32(a,uint32(b)+8)
Fn14716(m,l0,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
Fn14716(m,l0,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[96]))
y= *_i32(a,uint32(b)+20)
z= *_i32(a,uint32(j))
A= *_i32(a,uint32(z)+8)
m.T0[A].(func(*base.Module,int32,int32))(m,j,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k= *_i32(a,uint32(l0)+uint32(_consts[96]))
C= *_i32(a,uint32(b)+24)
D= *_i32(a,uint32(k))
E= *_i32(a,uint32(D)+8)
m.T0[E].(func(*base.Module,int32,int32))(m,k,C)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[96]))
G= *_i32(a,uint32(l))
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32))(m,l,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n= *_i32(a,uint32(l1)+20)
if n!=0{b=n
goto f
}
goto e
a:return
}
func Fn14836(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var r,a,b,h,d,e,i,f,j,k,l,n,o,g,p,q int32
r=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+2)))
if uint32(l2)<=uint32(r){goto a
}
q= -1
b:return q
a:a=1
b=int32(*(*uint16)(unsafe.Add(c,uint32(l0))))
if b!=0{goto c
}
h=a
d:d=h<<2+l0+8
e=l1
i=l2+a
f=0
e:j= *(*int32)(unsafe.Add(c,uint32(e)))
if j!=0{goto f
}
g=f
g:p=i-1
if p!=0{d=d+8
e=e+4
i=p
f=g
goto e
}
q=int32(uint32(g)>>8)
goto b
c:h=a<<(uint(b-a)%32)
goto d
f:k= *(*int32)(unsafe.Add(c,uint32(d)))
l=int32(uint32(k)>>16)+1
n=8
o=l<<(uint(n)%32)-int32(uint32(l<<24-int32(int64(k)+int64(a<<(uint(b)%32)))<<(uint(n)%32))>>(uint(b)%32))
if!(uint32(b<<8+256)<=uint32(o)){g=j*o+f
goto g
}
return-1
}
func Fn14980(m*base.Module)int32{b:=m.M
var a,c int32
var d int64
a=Fn38022(m,95808)
b=m.M
if a!=0{c=0
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[97])))=c
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[98])))=c
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[99])))=c
d=0
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[100])))=d
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[101])))=c
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[102])))=c
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[103])))=d
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[104])))=d
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[105])))=c
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[106])))=c
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[107])))=d
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[108])))=d
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[109])))=c
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[110])))=1
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[111])))=d
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[112])))=134217729
*(*int64)(unsafe.Add(b,uint32(a)+uint32(_consts[113])))=d
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[114])))=c
}else{}
return a
}
func Fn15215(m*base.Module,l0 int32)int32{a:=m.M
var i,d,b,j,k,l,n,o,p,f,q,r,s,g,t,c int32
var u,v,w,x,h,y,z,e int32
_=n
i=m.G0
d=i-16
m.G0=d
b= *_i32(a,uint32(l0)+36)
j=int32(*_u8(a,uint32(b)+52))
if j&64!=0{f=b
goto c
}
k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+16)
if 249<k-l{f=b
goto c
}
n=Fn15280(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+36)
f=p
c:q= *_i32(a,uint32(f)+16)
r=int32(*_u8(a,uint32(q)))
if r!=38{e=0
goto b
}
Fn15283(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=Fn15199(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g==0{goto d
}
v= *_i32(a,uint32(l0)+36)
w= *_i32(a,uint32(v)+16)
x=int32(*_u8(a,uint32(w)))
if x!=59{goto e
}
Fn15283(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=g
b:m.G0=d+16
return e
a:return 0
d: *_i32(a,uint32(d))=9761112
c=0
Fn15275(m,l0,1,68,3,c,c,c,c,8635152,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=c
goto b
e:h=0
Fn15278(m,l0,23,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=h
goto b
}
func Fn15300(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var t,u,v,d,e,w,c,x,n,g,h,i,y,z,o,A int32
var p,j,q,r,s,a,f,B,C,D,k,E,F,l int32
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
d=v-16
m.G0=d
if l0==0{goto h
}
e=Fn15295(m,l2,l0,l1)
b=m.M
w=m.ExcPending
if w!=0{goto b
}
if e!=0{goto i
}
c=l0
j:if l2==0{goto c
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+361)))
if x&8==0{goto c
}
n=9439210
if c==n{goto d
}
if c==0{goto k
}
g=c
h=n
i=6
l:y=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
z=int32(*(*uint8)(unsafe.Add(b,uint32(y)+uint32(_consts[115]))))
o=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
A=int32(*(*uint8)(unsafe.Add(b,uint32(o)+uint32(_consts[115]))))
p=z-A
if p!=0{q=p
goto m
}
if i==0{goto d
}
j=1
if o!=0{g=g+j
h=h+j
i=i-j
goto l
}
d:q=0
m:r=q
n:if r!=0{goto c
}
switch int32(1542){case 0:goto o
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto p
case 3:goto q
case 4:goto r
case 5:s=8883099
goto s
case 6:goto t
case 7:goto u
case 8:goto v
case 17:goto w
case 18:goto x
case 19:goto y
case 20:goto z
case 22:goto A
case 23:goto B
case 24:goto C
case 31:goto D
case 32:goto E
case 33:goto F
case 35,36:goto G
case 37:goto H
case 38:goto I
case 42:goto J
case 43:goto K
case 45:goto L
case 47:goto M
case 48:goto N
case 49:goto O
case 50:goto P
case 51:goto Q
case 53:goto R
case 54:goto S
case 55:goto T
case 56:goto U
case 58:goto V
case 59:goto W
case 60:goto X
case 61:goto Y
case 63:goto Z
case 66:goto aa
case 68:goto ab
case 69:goto ac
case 70:goto ad
case 72:goto ae
case 73:goto af
case 74:goto ag
case 77:goto ah
case 78:goto ai
case 79:goto aj
case 80:goto ak
case 81:goto al
case 82:goto am
case 83:goto an
case 84:goto ao
case 85:goto ap
case 87:goto aq
case 88:goto ar
case 91:goto as
case 94:goto at
case 95:goto au
case 109:goto av
case 113:goto aw
case 114:goto e
case 115:goto ax
case 116:goto ay
case 117:goto az
default:}
switch int32(43){case 0:goto aA
case 1:goto aB
case 2:goto aC
case 3:goto aD
case 4:goto aE
case 5:goto aF
case 6:goto aG
case 7:goto aH
case 8:goto aI
case 9:goto aJ
case 10:goto aK
case 11:goto aL
case 12:goto aM
case 13:goto aN
case 14:goto aO
case 15:goto e
case 16:goto aP
case 17:goto aQ
case 18:goto aR
case 19:goto aS
case 20:goto aT
case 21:goto aU
case 22:goto aV
case 23:goto aW
case 24:goto aX
case 25:goto aY
case 26:goto aZ
case 27:goto a0
case 28:goto a1
case 29:goto a2
case 30:goto a3
case 31:goto a4
case 32:goto a5
case 33:goto a6
case 34:goto a7
case 35:goto a8
case 36:goto a9
case 37:goto ba
case 38:goto bb
case 39:goto bc
case 40:goto bd
case 41:goto be
case 42:goto bf
case 43:goto bg
case 44:goto bh
case 45:goto bi
case 46:goto bj
case 47:goto bk
case 48:goto bl
case 49:goto bm
case 50:goto bn
case 51:goto bo
case 52:goto bp
case 53:goto bq
case 54:goto br
case 55:goto bs
case 56:goto bt
case 57:goto bu
default:}
p:s=8965022
s:a=s
a: *(*int32)(unsafe.Add(b,uint32(d)+4))=a
*(*int32)(unsafe.Add(b,uint32(d)))=c
f=0
Fn15275(m,l2,8,1543,2,c,f,f,f,9741345,d)
b=m.M
B=m.ExcPending
if B!=0{goto b
}
k=f
bv:if e==0{l=k
goto f
}
E= *(*int32)(unsafe.Add(b,_consts[12]))
m.T0[E].(func(*base.Module,int32))(m,e)
b=m.M
F=m.ExcPending
if F!=0{goto b
}
l=k
f:m.G0=d+16
return l
g:base.Wasm_trap_unreachable()
for{}
h:l=0
goto f
b:return 0
i:c=e
goto j
c:C=Fn15299(m,l2,c)
b=m.M
D=m.ExcPending
if D!=0{goto b
}
k=C
goto bv
k:r= -1
goto n
bu:a=8787806
goto a
bt:a=8409473
goto a
bs:a=8901728
goto a
br:a=8901802
goto a
bq:a=8806164
goto a
bp:a=9045684
goto a
bo:a=9039155
goto a
bn:a=8512433
goto a
bm:a=8647886
goto a
bl:a=8794115
goto a
bk:a=8452425
goto a
bj:a=8647964
goto a
bi:a=8647644
goto a
bh:a=8645848
goto a
bg:a=8396465
goto a
bf:a=8807967
goto a
be:a=8453898
goto a
bd:a=8546509
goto a
bc:a=8808976
goto a
bb:a=8778283
goto a
ba:a=8959337
goto a
a9:a=8925436
goto a
a8:a=9027454
goto a
a7:a=8545182
goto a
a6:a=8730351
goto a
a5:a=9032687
goto a
a4:a=8394202
goto a
a3:a=8400999
goto a
a2:a=9035292
goto a
a1:a=8992767
goto a
a0:a=8994910
goto a
aZ:a=8954023
goto a
aY:a=8645244
goto a
aX:a=8400506
goto a
aW:a=8992791
goto a
aV:a=8778210
goto a
aU:a=8842196
goto a
aT:a=8825046
goto a
aS:a=8572677
goto a
aR:a=8592207
goto a
aQ:a=8401125
goto a
aP:a=8644837
goto a
aO:a=8796114
goto a
aN:a=8544986
goto a
aM:a=8959873
goto a
aL:a=8545393
goto a
aK:a=8533453
goto a
aJ:a=8646801
goto a
aI:a=9074315
goto a
aH:a=8586881
goto a
aG:a=9065352
goto a
aF:a=8398486
goto a
aE:a=8965354
goto a
aD:a=8638062
goto a
aC:a=8953029
goto a
aB:a=9067831
goto a
aA:a=8649245
goto a
v:a=8661031
goto a
D:a=8857146
goto a
ay:a=8396496
goto a
ax:a=8597662
goto a
e:a=8487519
goto a
aw:a=9074777
goto a
ak:a=8856671
goto a
av:a=8842295
goto a
au:a=8741849
goto a
ap:a=8807405
goto a
ao:a=9076110
goto a
r:a=8488001
goto a
q:a=8394469
goto a
ah:a=9572346
goto a
ai:a=8938641
goto a
E:a=9599145
goto a
F:a=9581444
goto a
ag:a=9576886
goto a
af:a=9002826
goto a
X:a=9039574
goto a
A:a=9577189
goto a
al:a=8926623
goto a
U:a=9038780
goto a
T:a=9051539
goto a
V:a=9048598
goto a
at:a=9038396
goto a
W:a=8507841
goto a
az:a=8507981
goto a
am:a=9038705
goto a
ae:a=9576873
goto a
z:a=8507920
goto a
S:a=9038859
goto a
R:a=9038897
goto a
ab:a=9038742
goto a
Q:a=9038819
goto a
P:a=8730860
goto a
aa:a=8730820
goto a
O:a=8730778
goto a
as:a=9023870
goto a
an:a=9051353
goto a
N:a=8731552
goto a
M:a=8913724
goto a
Z:a=8939402
goto a
L:a=8937370
goto a
aj:a=9525911
goto a
ad:a=8845089
goto a
ac:a=8845402
goto a
Y:a=8482982
goto a
K:a=9038962
goto a
J:a=9038932
goto a
H:a=8580054
goto a
I:a=9039038
goto a
aq:a=8507878
goto a
G:a=9039009
goto a
ar:a=8690002
goto a
C:a=9577214
goto a
B:a=8938179
goto a
y:a=8836639
goto a
x:a=8836601
goto a
w:a=8487946
goto a
o:a=8647430
goto a
u:a=8884539
goto a
t:a=8883134
goto a
}
func Fn15346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,l,n,o,b,c,h,i,p,j,q,f,g,r,s,d int32
var k,t int32
e=0
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
m.G0=o-32
if l0==0{d=e
goto a
}
if l3<0{d=e
goto a
}
if l1==0{goto c
}
b=Fn37997(m,l0)
a=m.M
c=Fn37997(m,l1)
a=m.M
if uint32(-2-c)<=uint32(b){d=e
goto a
}
h=b+c+2
if uint32(h)<=uint32(l3){goto d
}
i=0
e:if i==0{goto f
}
f=l2
g:if c!=0{goto h
}
i:g=f+c
r=58
*_u8(a,uint32(g))=uint8(r)
if b!=0{goto j
}
k:s=0
*_u8(a,uint32(g+b+1))=uint8(s)
d=f
a:k=d
l:t=m.G0
m.G0=t+32
return k
b:base.Wasm_trap_unreachable()
for{}
c:k=l0
goto l
d:i=l2
goto e
f:p= *(*int32)(unsafe.Add(a,_consts[116]))
j=m.T0[p].(func(*base.Module,int32)int32)(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto m
}
if j==0{d=e
goto a
}
f=j
goto g
m:return 0
h:base.MemoryCopy(m,f,l1,c)
goto i
j:base.MemoryCopy(m,g+1,l0,b)
goto k
}
func Fn15365(m*base.Module,l0 int32)int32{b:=m.M
var d,j,k,l,n,a,o,e,f,p,q,r,g,h,s,t int32
var i,c,u int32
d=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *(*int32)(unsafe.Add(b,_consts[116]))
a=m.T0[n].(func(*base.Module,int32)int32)(m,96)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if a!=0{goto d
}
i=d
e:c=i
b:u=m.G0
m.G0=u+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:base.MemoryFill(m,a,int32(0),int32(96))
*(*int32)(unsafe.Add(b,uint32(a)+4))=9
if l0!=0{goto f
}
e=9433393
g:f=Fn15578(m,e)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+56))=f
if f!=0{goto h
}
g=d
h=27899024
i:s= *(*int32)(unsafe.Add(b,uint32(h)))
m.T0[s].(func(*base.Module,int32))(m,a)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
i=g
goto e
f:e=l0
goto g
h: *(*int64)(unsafe.Add(b,uint32(a)+36))= -1
*(*int64)(unsafe.Add(b,uint32(a)+88))=137438953472
*(*int32)(unsafe.Add(b,uint32(a)+76))=1
*(*int32)(unsafe.Add(b,uint32(a)+32))=a
q= *(*int32)(unsafe.Add(b,_consts[117]))
if q==0{goto j
}
r= *(*int32)(unsafe.Add(b,_consts[118]))
if r==0{goto k
}
g=a
h=28160044
goto i
j:c=a
goto b
k:c=a
goto b
}
func Fn15408(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,i,j,k,l,f,n,o,p,q,g,r,s,t int32
var u,v,w,x,d,y,z,A,B,C,e int32
b=0
if l0==b{e=b
goto b
}
h= *_i32(a,uint32(l0)+4)
switch h-1{case 0,1,10,16:goto d
case 2,3,6,7:goto e
case 4,8,12:goto c
default:e=b
case 17:goto f
}
b:return e
c:d=Fn15070(m,50)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{e=b
goto b
}
Fn15369(m,d,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn15072(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn15073(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=A
goto b
f:v= *_i32(a,uint32(l0)+8)
w=Fn15578(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return w
e:g= *_i32(a,uint32(l0)+40)
if g!=0{goto g
}
t=Fn15578(m,9844351)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
d:c= *_i32(a,uint32(l0)+12)
if c==0{goto h
}
k= *_i32(a,uint32(c)+4)
if 1<uint32(k-3){goto c
}
l= *_i32(a,uint32(c)+24)
if l!=0{goto c
}
f= *_i32(a,uint32(c)+40)
if f==0{goto i
}
p=Fn15578(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
h:i=Fn15578(m,9844351)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
i:n=Fn15578(m,9844351)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return n
g:r=Fn15578(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
}
func Fn15515(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,s,f,p,A,B,t,C,g,h,q,u,i,D,l,E int32
var F,v,G,H,I,J,d,n,w,j,r,x,k,K,o,L int32
var N,y,O,P,Q,R,e,z,S,b int32
c=0
if l2==c{b=c
goto a
}
if l0==0{goto e
}
f=l0
f:p= *_i32(a,uint32(f)+44)
if p==0{goto g
}
h:if l1==0{b=c
goto a
}
B= *_i32(a,uint32(f)+4)
if B==13{b=c
goto a
}
t= *_i32(a,uint32(l2)+36)
if t!=0{goto i
}
g=0
j:if p==0{goto d
}
h= *_i32(a,uint32(p)+44)
if h==0{goto d
}
q= *_i32(a,uint32(l2)+8)
u= *_i32(a,uint32(l1)+8)
i=0
D=m.G0
l=D-16
m.G0=l
if h==i{d=i
goto b
}
if q==0{d=i
goto b
}
E= *_i32(a,uint32(h)+4)
if E==0{d=i
goto b
}
F= *_i32(a,uint32(h)+16)
v=0
G=Fn15169(m,F,q,g,u,v)
a=m.M
H=Fn15170(m,h,q,g,u,G,l+12)
a=m.M
I= *_i32(a,uint32(l)+12)
if I==v{d=i
goto b
}
J= *_i32(a,uint32(H)+16)
d=J
b:m.G0=l+16
if d!=0{z=d
goto k
}
d:n=0
w= *_i32(a,uint32(f)+48)
if w==n{b=n
goto a
}
j= *_i32(a,uint32(w)+44)
if j==0{b=n
goto a
}
r= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l1)+8)
k=0
K=m.G0
o=K-16
m.G0=o
if j==k{e=k
goto c
}
if r==0{e=k
goto c
}
L= *_i32(a,uint32(j)+4)
if L==0{e=k
goto c
}
N= *_i32(a,uint32(j)+16)
y=0
O=Fn15169(m,N,r,g,x,y)
a=m.M
P=Fn15170(m,j,r,g,x,O,o+12)
a=m.M
Q= *_i32(a,uint32(o)+12)
if Q==y{e=k
goto c
}
R= *_i32(a,uint32(P)+16)
e=R
c:m.G0=o+16
if e==0{b=n
goto a
}
z=e
k:S= *_i32(a,uint32(z)+40)
b=base.B2i32(uint32(S-3)<2)
a:return b
e:s= *_i32(a,uint32(l2)+32)
if s==0{b=c
goto a
}
f=s
goto f
g:A= *_i32(a,uint32(f)+48)
if A==0{b=c
goto a
}
goto h
i:C= *_i32(a,uint32(t)+12)
g=C
goto j
}
func Fn15594(m*base.Module,l0 int32)int32{e:=m.M
var h,i,a,b,j,k,f,s,l,n,t,o,u,c,g,p int32
var q,r,d int32
h=0
if l0==h{goto c
}
i=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if i==0{goto d
}
a=l0
b=i
j=h
e:k=a+1
if 0<=base.I32_extend8_s(b){c=k
goto b
}
f= -1
s=int32(*(*int8)(unsafe.Add(e,uint32(k))))
if-65<s{d=f
goto a
}
l=a+2
n=224
if b&n!=n{c=l
goto b
}
t=int32(*(*int8)(unsafe.Add(e,uint32(l))))
if-65<t{d=f
goto a
}
o=240
if b&o==o{goto f
}
c=a+3
b:g=j+1
p=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if p!=0{a=c
b=p
j=g
goto e
}
q=0
if q<g{goto g
}
r=q
h:d=r
a:return d
c:return-1
d:return 0
f:if b&248!=240{d=f
goto a
}
u=int32(*(*int8)(unsafe.Add(e,uint32(a)+3)))
if-65<u{d=f
goto a
}
c=a+4
goto b
g:r=g
goto h
}
func Fn15636(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,h,a,i,d,j,k,l,n,e,f,o,p,q,r,g int32
if l0|l1==0{goto b
}
q=Fn15635(m,l0,l1)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
g=q
c:return g
b:c=0
h= *(*int32)(unsafe.Add(b,_consts[116]))
a=m.T0[h].(func(*base.Module,int32)int32)(m,96)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if a==0{g=c
goto c
}
base.MemoryFill(m,a+16,int32(0),int32(76))
*(*int64)(unsafe.Add(b,uint32(a)))=55834574848
d=1
*(*int32)(unsafe.Add(b,uint32(a)+40))=d
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+92))=160
*(*int32)(unsafe.Add(b,uint32(a)+76))=d
*(*int32)(unsafe.Add(b,uint32(a)+32))=a
j=Fn15361(m,a,8792282,9251110,8997520)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto d
}
e=c
f=27899024
e:o= *(*int32)(unsafe.Add(b,uint32(f)))
m.T0[o].(func(*base.Module,int32))(m,a)
b=m.M
p=m.ExcPending
if p==0{return e
}
a:return 0
d:l= *(*int32)(unsafe.Add(b,_consts[117]))
if l==0{goto f
}
n= *(*int32)(unsafe.Add(b,_consts[118]))
if n==0{goto g
}
e=a
f=28160044
goto e
f:return a
g:return a
}
func Fn15696(m*base.Module,l0 int32)int32{a:=m.M
var e,i,f,j,b,g,k,l,h,d,n,o,p,q,r,s int32
var t,u,c int32
if l0==0{goto b
}
e= *_i32(a,uint32(l0)+64)
if e==0{goto b
}
i= *_i32(a,uint32(l0)+4)
if i!=0{c=e
goto a
}
f=0
j= *_i32(a,uint32(l0)+20)
if j==f{c=f
goto a
}
d:b= *_i32(a,uint32(l0)+64)
g= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(g)+212)
if 1<k{c=b
goto a
}
if b==0{goto c
}
l= *_i32(a,uint32(b)+24)
if l!=0{c=b
goto a
}
h=b
e:d= *_i32(a,uint32(h)+20)
if d==0{goto c
}
n= *_i32(a,uint32(d)+24)
if n==0{h=d
goto e
}
c=b
a:return c
b:c=0
goto a
f: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto b
g:u= *_i32(a,uint32(l0)+64)
return u
c:o= *_i32(a,uint32(g)+56)
p= *_i32(a,uint32(l0)+72)
if o<p{c=b
goto a
}
q= *_i32(a,uint32(l0))
if q==3{c=b
goto a
}
r=Fn15695(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto h
}
if r<0{goto f
}
t= *_i32(a,uint32(l0))
if t!=3{goto d
}
goto g
h:return 0
}
func Fn15845(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,o,b,h,p,i,j,q,r,k,s,t,l int32
var u,d,n int32
e= *_i32(a,uint32(l0)+48)
if l1<e{goto a
}
b: *_i32(a,uint32(l0)+48)=l1
if l1<=0{goto c
}
d:return
a:f=e
c=l1*24+20
g=l1
e:o= *_i32(a,uint32(l0)+56)
b=o+c
h=b-16
p=int32(*_u8(a,uint32(h)))
if p&1!=0{goto f
}
d=f
g:n=g+1
if n<d{f=d
c=c+24
g=n
goto e
}
goto b
f:i=b-4
j= *_i32(a,uint32(i))
if j!=0{goto h
}
i: *_i32(a,uint32(i))=0
k= *_i32(a,uint32(b))
if k!=0{goto j
}
k:l=0
*_i32(a,uint32(h))=l
*_i32(a,uint32(b))=l
u= *_i32(a,uint32(l0)+48)
d=u
goto g
h:q= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[q].(func(*base.Module,int32))(m,j)
a=m.M
r=m.ExcPending
if r==0{goto i
}
l:return
j:s= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[s].(func(*base.Module,int32))(m,k)
a=m.M
t=m.ExcPending
if t!=0{goto l
}
goto k
c: *_i32(a,uint32(l0)+44)=0
goto d
}
func Fn15893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var n,b,o,e,f,c,p,d,q,r,s,g,t,u,v,h int32
var i,j,w,k,x,y,l,z,A int32
_=q
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=0
if l2!=0{goto c
}
if l3==0{goto c
}
o= *_i32(a,uint32(l0))
if o!=1{goto c
}
e=0
f= *_i32(a,uint32(l3))
switch f-2{case 0,19,20,21,22:goto f
case 1,7,8,9,10,11,16,17,18:d=e
goto d
case 2,3,12:c=36
goto b
case 4,5,6:goto g
case 13:goto h
case 14:goto i
case 15,23:goto j
case 24:goto k
default:}
if f!=2000{d=e
goto d
}
k:c=20
b:p= *_i32(a,uint32(l3+c))
d=p
d:q=Fn15902(m,b+12,l3,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+12)
g=Fn15592(m,s,9614983)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=g
h=d
i=g
l:j=Fn15592(m,i,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+12)=j
k=Fn15592(m,j,9822789)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+12)=k
Fn15894(m,l0,2,l1,h,0,k,l5,l6,l7,l8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l= *_i32(a,uint32(b)+12)
if l!=0{goto m
}
e:m.G0=b+16
return
c:Fn15903(m,b+12,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
h=l2
i=v
goto l
i:c=32
goto b
g:c=16
goto b
j:c=24
goto b
f:c=12
goto b
h:c=52
goto b
a:return
m:z= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[z].(func(*base.Module,int32))(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn16011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
c= *(*int32)(unsafe.Add(a,_consts[116]))
b=m.T0[c].(func(*base.Module,int32)int32)(m,24)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b))=2000
j= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(j)+16)
l=Fn15932(m,k+48,10,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=l{goto c
}
*_i32(a,uint32(l0)+16)=2
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+1
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+4)
Fn15147(m,p,q,r,16,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
b: *_i32(a,uint32(l0)+16)=2
e= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=e+1
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+4)
Fn15147(m,f,g,h,16,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:return b
}
func Fn16025(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,f,h,x,l,b,y,z,A,B,C,D,g,i int32
var E,n,c,F,G,H,I,j,o,p,d,q,J,k,r,s int32
var e,t,K int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
f=1
h= *_i32(a,uint32(l0)+12)
if h==0{e=f
goto a
}
x= *_i32(a,uint32(l0)+16)
if x==0{e=f
goto a
}
l= *_i32(a,uint32(h)+12)
if l==0{e=f
goto a
}
b=l
f:y= *_i32(a,uint32(b)+12)
z= *_i32(a,uint32(y))
switch z-2{case 0,12:goto g
default:}
B=m.G0
C=m.G4
if B-C<65536{goto h
}
D=m.G0
m.G0=D-32
g=1
i= *_i32(a,uint32(b)+12)
if i==0{d=g
goto b
}
E= *_i32(a,uint32(b)+16)
if E==0{d=g
goto b
}
n= *_i32(a,uint32(i)+12)
if n==0{d=g
goto b
}
c=n
i:F= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(F))
switch G-2{case 0,12:goto j
default:}
I=Fn16025(m,c)
a=m.M
j=base.B2i32(I==0)
k:o= *_i32(a,uint32(i))
if o==7{goto l
}
if j==0{goto d
}
d=0
b:q=d
m:J=m.G0
m.G0=J+32
k=base.B2i32(q==0)
n:r= *_i32(a,uint32(h))
if r==7{goto o
}
if k==0{goto c
}
e=0
a:t=e
p:K=m.G0
m.G0=K+32
return t
e:base.Wasm_trap_unreachable()
for{}
q:t=base.B2i32(r!=7)
goto p
g:A= *_i32(a,uint32(b)+16)
k=base.B2i32(A!=0)
goto n
h:base.Wasm_trap_unreachable()
for{}
r:q=base.B2i32(o!=7)
goto m
j:H= *_i32(a,uint32(c)+16)
j=base.B2i32(H!=0)
goto k
d:p= *_i32(a,uint32(c)+8)
if p!=0{c=p
goto i
}
goto r
l:if j==0{d=g
goto b
}
goto d
c:s= *_i32(a,uint32(b)+8)
if s!=0{b=s
goto f
}
goto q
o:if k==0{e=f
goto a
}
goto c
goto c
}
func Fn16068(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,l,n,g,h,o,p,e,i,f,j,k,q,c int32
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b))=l1
l=Fn37958(m,d+-48,43,9432401,b)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
g= *_i32(a,uint32(l0))
h=g+1
o=Fn37990(m,h,9433450)
a=m.M
if o!=0{goto b
}
p= *_i32(a,uint32(b)+17)
if p!=3157552{goto b
}
c=0
a:m.G0=b- -64
return c
c:return 0
b:e=int32(*_u8(a,uint32(g)))
i=int32(*_u8(a,uint32(b)+16))
if e!=i{goto d
}
if e==45{goto e
}
f=1
f:j= *_i32(a,uint32(l0)+4)
k=l-3
if j!=k{goto g
}
q=Fn37990(m,h,d+-48|1)
a=m.M
c=q*f
goto a
d:c=i-e
goto a
e:f= -1
goto f
g:c=(j-k)*f
goto a
}
func Fn16088(m*base.Module,l0 int32){a:=m.M
var k,l,n,d,o,p,e,q,f,r,b,g,s,t,h,c int32
var u,i,v,j,w,x,y,z,A int32
_=o
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l0!=0{goto e
}
f:A=m.G0
m.G0=A+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0))
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+4)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+8)
if f!=0{goto k
}
l:b= *_i32(a,uint32(l0)+32)
if b!=0{goto m
}
n:i= *_i32(a,uint32(l0)+40)
if i!=0{goto o
}
p:j= *_i32(a,uint32(l0)+24)
if j!=0{goto q
}
b:y= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto f
g:o=Fn15550(m,d)
a=m.M
p=m.ExcPending
if p==0{goto h
}
a:return
i:Fn15476(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto j
k:Fn15476(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto l
m:g= *_i32(a,uint32(b)+8)
if g==0{c=b
goto c
}
s= *_i32(a,uint32(l0)+36)
if s!=0{c=b
goto c
}
Fn15366(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(h)+8)=0
c=h
c:Fn15304(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto n
o:Fn15366(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto p
q:w= *(*int32)(unsafe.Add(a,_consts[12]))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn16198(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,d,e,j,q,f,r,s,g,t,n,k,l,o,u int32
var p,h,v,w,x,y,b int32
c=0
if l0==c{b=c
goto a
}
if l1!=0{b=c
goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{b=c
goto a
}
d= *_i32(a,uint32(i)+4)
if d==0{b=c
goto a
}
e= *_i32(a,uint32(d)+4)
if 20<uint32(e){b=c
goto a
}
if int32(1)<<(uint(e)%32)&1823226==0{goto c
}
f= *_i32(a,uint32(d)+20)
if f==0{goto d
}
s= *_i32(a,uint32(f)+4)
if s!=1{goto e
}
g= *_i32(a,uint32(f)+8)
t=int32(*_u8(a,uint32(g)))
if t==32{b=c
goto a
}
n=8497660
if g==n{goto f
}
if g==0{goto g
}
k=g
l=n
h:o=int32(*_u8(a,uint32(k)))
u=int32(*_u8(a,uint32(l)))
if o!=u{goto i
}
p=1
if o!=0{k=k+p
l=l+p
goto h
}
h=1
b:if h!=0{b=c
goto a
}
v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(w)+20)
return x
a:return b
j:y= *_i32(a,uint32(d)+20)
b=y
goto a
c:if e==2{goto j
}
if e!=18{b=c
goto a
}
j= *_i32(a,uint32(d))
if j!=0{goto k
}
l:return 0
k:q= *_i32(a,uint32(j)+4)
if q!=18{b=j
goto a
}
goto l
d:r= *_i32(a,uint32(i))
return r
e:return f
f:h=1
goto b
g:h=0
goto b
i:h=0
goto b
}
func Fn16200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,q,i,r,d,j,s,e,t,f,u,n,k,l,o int32
var v,p,g,w,b int32
c=0
if l0==c{b=c
goto a
}
h= *_i32(a,uint32(l0)+12)
if h==0{b=c
goto a
}
if l1==0{goto c
}
i= *_i32(a,uint32(h))
r= *_i32(a,uint32(i)+12)
if r==l1{goto d
}
if i==l1{b=c
goto a
}
d= *_i32(a,uint32(l1)+4)
if 20<uint32(d){b=c
goto a
}
if int32(1)<<(uint(d)%32)&1823226==0{goto e
}
e= *_i32(a,uint32(l1)+20)
if e==0{b=c
goto a
}
t= *_i32(a,uint32(e)+4)
if t!=1{goto f
}
f= *_i32(a,uint32(e)+8)
u=int32(*_u8(a,uint32(f)))
if u==32{b=c
goto a
}
n=8497660
if f==n{goto g
}
if f==0{goto h
}
k=f
l=n
i:o=int32(*_u8(a,uint32(k)))
v=int32(*_u8(a,uint32(l)))
if o!=v{goto j
}
p=1
if o!=0{k=k+p
l=l+p
goto i
}
g=1
b:if g!=0{b=c
goto a
}
k:w= *_i32(a,uint32(l1)+20)
b=w
a:return b
c:q= *_i32(a,uint32(h)+4)
return q
d:return i
e:if d==2{goto k
}
if d!=18{b=c
goto a
}
j= *_i32(a,uint32(l1))
if j!=0{goto l
}
m:return 0
l:s= *_i32(a,uint32(j)+4)
if s!=18{b=j
goto a
}
goto m
f:return e
g:g=1
goto b
h:g=0
goto b
j:g=0
goto b
}
func Fn16467(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,r,i,s,t,b,u,j,v,w,x,y,z,k,l,d int32
var n,f,A,B,C,g,D,o,p,E,q,F,G,h,H,c int32
e=0
if l0==e{c=e
goto a
}
r= *_i32(a,uint32(l0))
if r!=0{c=e
goto a
}
i= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+1008)
t= *_i32(a,uint32(l0)+1784)
b=Fn16398(m,i,s,l0+1000,l0+1004,l1,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if b==0{c=e
goto a
}
j=1
v= *_i32(a,uint32(i)+4)
w= *_i32(a,uint32(v)+104)
x=m.T0[w].(func(*base.Module)int32)(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x<=0{c=j
goto a
}
if b==0{goto d
}
z= *_i32(a,uint32(b))
k=z
e:if 0<k{goto f
}
g:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
Fn17929(m,9133944,3587,8459100)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
h=0
Fn17930(m,20,185,h,h)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=h
a:return c
b:return 0
d:k= -1
goto e
f:l=0
d=l
n=l
h:f=0
if b==f{g=f
goto c
}
if d<0{g=f
goto c
}
A= *_i32(a,uint32(b))
if A<=d{g=f
goto c
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+d<<2))
g=C
c:D= *_i32(a,uint32(g)+32)
o=n+base.B2i32(D<772)
p=d+1
if b==0{goto i
}
E= *_i32(a,uint32(b))
q=E
j:if p<q{d=p
n=o
goto h
}
if o!=0{c=j
goto a
}
goto g
i:q= -1
goto j
}
func Fn16695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,b,o,p,q int32
c= *_i32(a,uint32(l1)+4)
switch c-20{case 0:goto d
case 1:goto e
default:case 3:goto b
}
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9129127,263,8677749)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn16699(m,l0,10,443)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
b:f= *_i32(a,uint32(l1))
if f!=771{goto f
}
j= *_i32(a,uint32(l1)+8)
if 16641<=uint32(j){goto g
}
b=1
h:return b
d:e= *_i32(a,uint32(l0)+2496)
if e==0{goto c
}
goto b
e:d= *_i32(a,uint32(l0)+2604)
if d!=0{goto b
}
goto c
f:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9129127,268,8677749)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn16699(m,l0,50,267)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9129127,274,8677749)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn16699(m,l0,22,150)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
goto h
}
func Fn16830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,c,i,j,b,f,k,l,g,n,o,p,d,q,h int32
e= *_i32(a,uint32(l1)+8)
if uint32(e)<2{goto b
}
c= *_i32(a,uint32(l1))
i=int32(*_u8(a,uint32(c)))
j=int32(*_u8(a,uint32(c)+1))
b=i<<8|j
if e-2!=b{goto b
}
f=c+2
*_i32(a,uint32(l1))=f+b
*_i32(a,uint32(l1)+8)=0
k= *_i32(a,uint32(l0)+2240)
Fn18829(m,k,8835380,487)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i64(a,uint32(l0)+2240)=0
if b==0{h=1
goto c
}
g=Fn18843(m,f,b,8835380,496)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+2240)=g
if g==0{goto b
}
*_i32(a,uint32(l0)+2244)=b
return 1
c:return h
b:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121362,2331,8957521)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn16899(m,l0,50,159,d,d)
a=m.M
q=m.ExcPending
if q==0{h=d
goto c
}
a:return 0
}
func Fn16840(m*base.Module,l0 int32){a:=m.M
var c,f,g,b,h,i,s,d,j,t,k,u,l,v,n,o int32
var p,e,q,w,r int32
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
f=c&3
g= *_i32(a,uint32(l0))
if 4<=uint32(c){goto b
}
p=g
c:e=p+12
q=f
d:w= *_i32(a,uint32(e))
*_i32(a,uint32(e))=w& -4
r=q-1
if r!=0{e=e+36
q=r
goto d
}
a:return
b:b=g
h=c& -4
e:i=b+12
s= *_i32(a,uint32(i))
d= -4
*_i32(a,uint32(i))=s&d
j=b+48
t= *_i32(a,uint32(j))
*_i32(a,uint32(j))=t&d
k=b+84
u= *_i32(a,uint32(k))
*_i32(a,uint32(k))=u&d
l=b+120
v= *_i32(a,uint32(l))
*_i32(a,uint32(l))=v&d
n=b+144
o=h-4
if o!=0{b=n
h=o
goto e
}
if f==0{goto a
}
p=n
goto c
}
func Fn16870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,g,n,o,p,c,d,h,q,r,i,s,t,j,u int32
var v,w,x,k,y,z,A,B,C,D,E,F,e,G,f int32
l=m.G0
b=l-16
m.G0=b
g= *_i32(a,uint32(l0)+608)
n=int32(*_u8(a,uint32(g)+16))
if n&4==0{goto e
}
f:p= *_i32(a,uint32(l0)+2152)
if p!=0{goto g
}
h:f=2
c:m.G0=b+16
return f
g:c=b+12
d=b+8
h= *_i32(a,uint32(l0)+2144)
if h!=0{goto i
}
r=int32(*_u8(a,uint32(l0)+2012))
if r&16!=0{goto j
}
*_i32(a,uint32(c))=24119631
*_i32(a,uint32(d))=1
d:u=Fn18870(m,l1,11,2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
w=Fn18859(m,l1,2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
k=1
y= *_i32(a,uint32(b)+12)
z= *_i32(a,uint32(b)+8)
A=Fn18873(m,l1,y,z,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
C=Fn18860(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{f=k
goto c
}
b:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9123752,1670,8543335)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=e
goto c
e:o=int32(*_u8(a,uint32(g)+20))
if o&8==0{goto h
}
goto f
i: *_i32(a,uint32(c))=h
q= *_i32(a,uint32(l0)+2140)
*_i32(a,uint32(d))=q
goto d
j: *_i32(a,uint32(c))=24119628
i=3
s= *_i32(a,uint32(l0)+1784)
t=int32(*_u8(a,uint32(s)+18))
if t&i!=0{goto k
}
j=i
l: *_i32(a,uint32(d))=j
goto d
k:j=2
goto l
a:return 0
}
func Fn16873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,f,k,g,l,n,o,p,h,q,r,i,s,t,u int32
var v,d,w,x,e,y,b int32
c=2
if l2==16384{b=c
goto b
}
j= *_i32(a,uint32(l0)+2108)
if j==0{b=c
goto b
}
f=Fn16974(m,l0,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{b=c
goto b
}
g=1778
l=Fn18870(m,l1,5,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{d=g
goto d
}
o=Fn18859(m,l1,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=g
goto d
}
h= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(h)+116)
r=int32(*_u8(a,uint32(q)+40))
if r&8!=0{goto c
}
i= *_i32(a,uint32(h))
if i<772{goto c
}
if i==65536{goto c
}
s=Fn16989(m,l0,f,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
return 0
b:return b
a:return 0
d:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,d,8461578)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=e
goto b
c:u=Fn18860(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{d=1793
goto d
}
return 1
}
func Fn16882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,i,f,j,k,l,n,o,p,q,d,r,c int32
var s,t,u,v,g,w,e int64
h=m.G0
b=h-48
m.G0=b
i= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(b)+32)=i
s= *(*int64)(unsafe.Add(a,_consts[120]))
*_i64(a,uint32(b)+24)=s
t= *(*int64)(unsafe.Add(a,_consts[121]))
*_i64(a,uint32(b)+16)=t
u= *(*int64)(unsafe.Add(a,_consts[122]))
*_i64(a,uint32(b)+8)=u
v= *(*int64)(unsafe.Add(a,_consts[123]))
*_i64(a,uint32(b))=v
f=2
j= *_i32(a,uint32(l0)+608)
k= *_i32(a,uint32(j)+12)
if k&65534!=128{c=f
goto b
}
g=0
if l0==0{e=g
goto c
}
l= *_i32(a,uint32(l0))
if l!=0{e=g
goto c
}
w= *_i64(a,uint32(l0)+2008)
e=w
c:if e&2147483648==0{c=f
goto b
}
n=Fn18872(m,l1,b,36)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{c=1
goto b
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123752,2232,8835730)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=d
b:m.G0=b+48
return c
a:return 0
}
func Fn16883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,c,i,j,k,l,n,o,p,q,f,r,d,s,t,u int32
var v,w,x,b,y,z,e,A,g int32
var B int64
if l2==8192{goto d
}
f=2
r= *_i32(a,uint32(l0)+2232)
if r!=f{g=f
goto c
}
d=2264
s=Fn18870(m,l1,42,2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{b=d
goto b
}
u=Fn18859(m,l1,2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=d
goto b
}
w=Fn18860(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{b=d
goto b
}
return 1
c:return g
b:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9123752,b,9143073)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=e
goto c
d:h= *_i32(a,uint32(l0)+uint32(_consts[39]))
if h==0{goto e
}
c=2251
i=Fn18870(m,l1,42,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{b=c
goto b
}
k=Fn18859(m,l1,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=c
goto b
}
B=int64(*_u32(a,uint32(l0)+uint32(_consts[39])))
n=Fn18870(m,l1,B,4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=c
goto b
}
p=Fn18860(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{b=c
goto b
}
return 1
e:return 2
a:return 0
}
func Fn16970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,e,f,g,d,h int32
var i,j,k,l,n,o,p,q int64
c=l3- -64
b=Fn18826(m,c,9133899,2795)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
i= *_i64(a,uint32(l0)+284)
*_i64(a,uint32(b)+24)=i
j= *_i64(a,uint32(l0)+276)
*_i64(a,uint32(b)+16)=j
k= *_i64(a,uint32(l0)+268)
*_i64(a,uint32(b)+8)=k
l= *_i64(a,uint32(l0)+260)
*_i64(a,uint32(b))=l
n= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(b)+32)=n
o= *_i64(a,uint32(l0)+236)
*_i64(a,uint32(b)+40)=o
p= *_i64(a,uint32(l0)+244)
*_i64(a,uint32(b)+48)=p
q= *_i64(a,uint32(l0)+252)
*_i64(a,uint32(b)+56)=q
if l3!=0{goto c
}
d: *_i32(a,uint32(l1))=b
return c
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9133899,2798,8602214)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn16899(m,l0,80,524303,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
c:base.MemoryCopy(m,b- -64,l2,l3)
goto d
}
func Fn17039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,l,c,e,n,i,f,o,j,p,b,q,r,k,s,t int32
var d,u,g int32
h=0
l=m.G0
c=l-16
m.G0=c
e=Fn17060(m,l1,l0,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{g=h
goto b
}
if l2!=0{goto f
}
j=Fn17099(m,24126376)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if j==0{goto c
}
b=j
d: *_i32(a,uint32(c)+12)=b
q= *_i32(a,uint32(b))
switch q-1{case 0,4:d=b
goto e
default:}
r= *_i32(a,uint32(b)+4)
if r==0{d=b
goto e
}
k=0
Fn17097(m,c+12,k,k)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c)+12)
d=t
e: *_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=16
g=b
b:m.G0=c+16
return g
a:return 0
c:Fn17052(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
goto b
f:i= *_i32(a,uint32(l2))
if i!=0{b=i
goto d
}
f=Fn17099(m,24126376)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto c
}
*_i32(a,uint32(l2))=f
b=f
goto d
}
func Fn17532(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,d,q,r,e,s,f,t,c,u,v,g,w,h,x int32
var i,y,j,z,A,B,C,D,k,l,E,F,G,n,H,o int32
_=u
p=m.G0
b=p-16
m.G0=b
d=b+12
if d!=0{goto b
}
c:r= *_i32(a,uint32(b)+12)
e=Fn19065(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=Fn17222(m,l1,520)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f!=0{goto d
}
e:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133598,472,8425530)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=0
Fn17930(m,46,131,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
f:m.G0=b+16
return o
b:q= *_i32(a,uint32(l2))
*_i32(a,uint32(d))=q
goto c
a:return 0
d:c=f
g:u=Fn17205(m,c,120,0,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(b)+8)
if g==0{goto h
}
w= *_i32(a,uint32(g))
h=w
i:x= *_i32(a,uint32(h))
if e!=x{goto j
}
k:A= *_i32(a,uint32(b)+8)
B=Fn17999(m,l0,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=B
goto f
l:if c==0{goto m
}
D= *_i32(a,uint32(c)+44)
k=D
n:l=Fn17222(m,k,520)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{c=l
goto g
}
goto e
h:h=0
goto i
j:i= *_i32(a,uint32(b)+8)
if i==0{goto o
}
y= *_i32(a,uint32(i))
j=y
p:z= *_i32(a,uint32(j)+4)
if e!=z{goto l
}
goto k
o:j=0
goto p
m:k=0
goto n
}
func Fn17662(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,q,r,s,t,u,v,w,x,y,z,A,j,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,d,f,Q,R int32
var k,g,l,S,e,h,T,U,n,i,o,V,b int32
c=0
p= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(l1)+40)
r=Fn17312(m,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{b=c
goto b
}
t= *_i32(a,uint32(l0)+68)
u= *_i32(a,uint32(l1)+68)
v=Fn17312(m,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=c
goto b
}
x= *_i32(a,uint32(l0)+72)
y= *_i32(a,uint32(l1)+72)
z=Fn17312(m,x,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=c
goto b
}
j= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+44)=j
B= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=B
C= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=C
D= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=D
E= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+60)=E
F= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=F
G= *_i32(a,uint32(l0)+68)
H=base.I32_div_s(j+31,int32(32))
I=Fn17313(m,G,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{b=c
goto b
}
K= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l0)+44)
N=base.I32_div_s(L+31,int32(32))
O=Fn17313(m,K,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{b=c
goto b
}
d= *_i32(a,uint32(l0)+68)
f= *_i32(a,uint32(d)+4)
Q= *_i32(a,uint32(d)+8)
if f<Q{goto d
}
e:e= *_i32(a,uint32(l0)+72)
h= *_i32(a,uint32(e)+4)
T= *_i32(a,uint32(e)+8)
if h<T{goto f
}
c:b=1
b:return b
a:return 0
d:R= *_i32(a,uint32(d))
k=f
g=R+f<<2
g: *_i32(a,uint32(g))=0
l=k+1
S= *_i32(a,uint32(d)+8)
if l<S{k=l
g=g+4
goto g
}
goto e
f:U= *_i32(a,uint32(e))
n=h
i=U+h<<2
h: *_i32(a,uint32(i))=0
o=n+1
V= *_i32(a,uint32(e)+8)
if o<V{n=o
i=i+4
goto h
}
goto c
goto c
}
func Fn17822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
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
if l2==0{goto b
}
if l3!=0{goto f
}
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9120988,135,8784639)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,16,786690,f,f)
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
f:if l4!=0{c=l4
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
d:t=Fn17381(m,l1,l2,l3,c)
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
func Fn17840(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,D,E,F,f,G,g,H,b,t,I,u,J,h,K,L int32
var N,O,P,Q,R,S,i,T,c,v,U,w,j,V,d,x int32
var e,k,l,y,z,W,X,n,o,p,A,Y,Z,q,aa,ab int32
var B,C,ac,r int32
s=1
D= *_i32(a,uint32(l1)+20)
if D!=0{r=s
goto c
}
E=Fn17777(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{r=s
goto c
}
f=0
if l2!=0{b=l2
t=0
goto d
}
G= *_i32(a,uint32(l0)+104)
g=Fn17281(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g!=0{b=g
t=g
goto d
}
return 0
c:return r
a:return 0
d:Fn17286(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
u=Fn17288(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=Fn17288(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if h==0{c=f
goto b
}
L=Fn17776(m,l0,l1,u,h,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{c=f
goto b
}
O=Fn17774(m,l0,l1,u,h,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{c=f
goto b
}
Q= *_i32(a,uint32(l1)+20)
if Q!=0{c=1
goto b
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9127565,1193,8928785)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=0
Fn17930(m,16,786691,i,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=i
b:if b!=0{goto h
}
e:Fn17285(m,t)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
r=c
goto c
h:v= *_i32(a,uint32(b)+36)
if v!=0{goto i
}
U= *_i32(a,uint32(b)+24)
w=U-1
*_i32(a,uint32(b)+24)=w
j= *_i32(a,uint32(b)+32)
V= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(V+w<<2))
if uint32(j)<=uint32(d){goto f
}
x= *_i32(a,uint32(b)+12)
e=j-d
*_i32(a,uint32(b)+12)=x-e
k=1
l=(x-k)&15
if e&k==0{n=e
o=l
goto g
}
y=1
z=e-y
if l!=0{n=z
o=l-y
goto g
}
W= *_i32(a,uint32(b)+4)
X= *_i32(a,uint32(W)+320)
*_i32(a,uint32(b)+4)=X
n=z
o=15
g:if j==d+k{goto f
}
p=o
A=n
j:if p==0{goto k
}
q=p-1
l:if q!=0{goto m
}
aa= *_i32(a,uint32(b)+4)
ab= *_i32(a,uint32(aa)+320)
*_i32(a,uint32(b)+4)=ab
B=15
n:C=A-2
if C!=0{p=B
A=C
goto j
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=d
goto e
i: *_i32(a,uint32(b)+36)=v-1
goto e
k:Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(Y)+320)
*_i32(a,uint32(b)+4)=Z
q=15
goto l
m:B=q-1
goto n
}
func Fn17893(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,r,c,g,s,t,h,u,e,i,j,v,f,w,k,l int32
var x,n,y,o,z,p,A,B,C,D,q,d int32
b=0
r=m.G0
c=r-16
m.G0=c
*_i32(a,uint32(c)+12)=b
g= *_i32(a,uint32(l2)+4)
if g==b{goto d
}
n=g
e:if l0!=0{p=l0
goto c
}
y= *_i32(a,uint32(l2))
o=Fn18739(m,y,11)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if o!=0{p=o
goto c
}
d=b
b:m.G0=c+16
return d
d:s= *_i32(a,uint32(l2)+8)
if s==0{d=b
goto b
}
t= *_i32(a,uint32(l2))
h=Fn18764(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e= *_i32(a,uint32(l2)+8)
i=58
j=Fn37989(m,e,i)
a=m.M
v=int32(*_u8(a,uint32(j)))
if v==i{goto f
}
f=0
g:if f==0{goto h
}
k=f-e
i:if h==0{d=b
goto b
}
l=Fn18769(m,h,e,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l==0{d=b
goto b
}
n=l
goto e
a:return 0
f:f=j
goto g
h:w=Fn37997(m,e)
a=m.M
k=w
goto i
c:A= *_i32(a,uint32(l2)+12)
B=Fn19229(m,p,n,A,l1,c+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+12)
if B!=0{goto j
}
q=0
k:d=q
goto b
j:q=D
goto k
}
func Fn17904(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,c,l,d,n,o,p,q,r,e,f int32
var s,t,u,v,w,x,y int32
g= *_i32(a,uint32(l1)+8)
if g==0{goto c
}
h=int32(*_u8(a,uint32(l1)+25))
if h==0{goto f
}
g:e= *_i32(a,uint32(l1)+12)
if e==0{goto b
}
f= *_i32(a,uint32(l0)+4)
if f==e{goto c
}
s= *_i32(a,uint32(l1)+16)
if f!=s{goto b
}
c:t= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=t+1
u= *_i32(a,uint32(l1)+32)
v=Fn19448(m,u,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<v{goto b
}
Fn18433(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=1
*_u8(a,uint32(l1)+24)=uint8(y)
b:return
f:i= *_i32(a,uint32(l1))
b=Fn18764(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+8)
c=Fn18763(m,b,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+12)=c
if c==0{goto d
}
d= *_i32(a,uint32(l1)+8)
n=Fn37990(m,d,8418947)
a=m.M
if n!=0{goto h
}
e:p=Fn18763(m,b,9405206)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+16)=p
d:r=1
*_u8(a,uint32(l1)+25)=uint8(r)
goto g
a:return
h:o=Fn37990(m,d,9425102)
a=m.M
if o!=0{goto d
}
goto e
goto e
}
func Fn18112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,r,c,g,s,t,h,u,e,i,j,v,f,w,k,l int32
var x,n,y,o,z,p,A,B,C,D,q,d int32
b=0
r=m.G0
c=r-16
m.G0=c
*_i32(a,uint32(c)+12)=b
g= *_i32(a,uint32(l2)+4)
if g==b{goto d
}
n=g
e:if l0!=0{p=l0
goto c
}
y= *_i32(a,uint32(l2))
o=Fn18739(m,y,10)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if o!=0{p=o
goto c
}
d=b
b:m.G0=c+16
return d
d:s= *_i32(a,uint32(l2)+8)
if s==0{d=b
goto b
}
t= *_i32(a,uint32(l2))
h=Fn18764(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e= *_i32(a,uint32(l2)+8)
i=58
j=Fn37989(m,e,i)
a=m.M
v=int32(*_u8(a,uint32(j)))
if v==i{goto f
}
f=0
g:if f==0{goto h
}
k=f-e
i:if h==0{d=b
goto b
}
l=Fn18769(m,h,e,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l==0{d=b
goto b
}
n=l
goto e
a:return 0
f:f=j
goto g
h:w=Fn37997(m,e)
a=m.M
k=w
goto i
c:A= *_i32(a,uint32(l2)+12)
B=Fn19229(m,p,n,A,l1,c+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+12)
if B!=0{goto j
}
q=0
k:d=q
goto b
j:q=D
goto k
}
func Fn18299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,d,f,b,g,h,i,j,k,l,n,o,p,c int32
var q,r,s,t int64
e=l5
d=0
f=m.G0
b=f+ -64
m.G0=b
g=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
*_u8(a,uint32(b)+48)=uint8(g)
q= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(b)+40)=q
r= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(b)+32)=r
s= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(b)+24)=s
t= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(b)+16)=t
h=Fn17991(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{c=d
goto a
}
if l2==0{goto c
}
if 255<uint32(e){c=d
goto a
}
*_u8(a,uint32(b)+15)=uint8(e)
*_u8(a,uint32(b)+14)=uint8(base.B2i32(l3!=0))
j=Fn17992(m,l0,f+-48,32)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{c=d
goto a
}
l=Fn17992(m,l0,f+-50,2)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{c=d
goto a
}
o=Fn17992(m,l0,l4,e)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
c=base.B2i32(o!=0)
a:m.G0=b- -64
return c
b:return 0
c:c=1
goto a
}
func Fn18416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,h,i,j,k,l,n,e,o,f,p,q,g,r,s,t int32
var u,v,b,d,w int32
c=0
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{b=c
goto b
}
if l3==0{b=c
goto b
}
if l4==0{b=c
goto b
}
if l1|l2==0{b=c
goto b
}
k= *_i32(a,uint32(l0))
if k!=8192{goto e
}
f= *_i32(a,uint32(l0)+24)
if f==0{goto f
}
s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(s)+36)
u=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,l1,l2,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
b:d=b
c:w=m.G0
m.G0=w+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9126581,273,8893376)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,6,151,e,e)
a=m.M
o=m.ExcPending
if o==0{d= -1
goto c
}
a:return 0
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9126581,278,8893376)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn17930(m,6,150,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= -2
goto c
}
func Fn18503(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,g,h,e,i,j,k,b,l,n,o,p,q,r,c int32
_=j
d=Fn18496(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if d<=0{c=d
goto a
}
switch l0-1{case 0:goto f
default:case 7:goto g
}
c:b=Fn18495(m,l0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if b<=0{c=b
goto a
}
switch l0-2{case 0:goto h
default:c=b
case 5:goto i
}
a:return c
b:return 0
d:e=l2+40
i= *_i32(a,uint32(l2)+24)
j=Fn19064(m,e,50,i,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l2)+20)=0
*_i32(a,uint32(l2)+24)=e
goto c
g:h= *_i32(a,uint32(l2)+4)
if h!=1{goto c
}
goto d
f:g= *_i32(a,uint32(l2)+4)
if g==2{goto d
}
goto c
e:p= *_i32(a,uint32(l2)+24)
q=Fn19059(m,p,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l2)+24)=q
c=b
goto a
h:o= *_i32(a,uint32(l2)+4)
if o!=1{c=b
goto a
}
goto e
i:n= *_i32(a,uint32(l2)+4)
if n==2{goto e
}
c=b
goto a
}
func Fn18664(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,ah,b,ai,aj,c,ak,al,am,D,E,q,h,an,e,F int32
var G,H,ao,ap,r,s,I,J,K,L,N,i,j,aq,ar,as int32
var at,au,av,O,P,t,k,aw,f,Q,R,S,ax,ay,u,v int32
var T,U,V,W,X,l,n,az,g,Y,aA,Z,w,aB,o,aa int32
var p,x,y,ab,ac,aC,aD,z,A,B,ad,aE,aF,C,aG,aH int32
var ae,af,aI,ag int32
d=0
*_i32(a,uint32(l2))=d
if l0==d{goto g
}
if l1==0{goto g
}
ah= *_i32(a,uint32(l0))
if ah!=0{goto m
}
g: *_i32(a,uint32(l2))=64
return 1
m:b=Fn17281(m,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if b!=0{goto n
}
ag=d
o:return ag
a:return 0
n:Fn17286(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=Fn17288(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c==0{g=d
goto b
}
al=Fn17316(m,c,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{g=d
goto b
}
if c!=0{goto p
}
D=0
q:if D==0{goto r
}
q= *_i32(a,uint32(l1)+12)
if q!=0{goto s
}
h=1
t:an= *_i32(a,uint32(c)+12)
if q!=an{i=h
goto c
}
e= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(c)+4)
if F<e{i=h
goto c
}
if q!=0{goto u
}
G= -1
v:if e<F{goto h
}
if e<=0{goto w
}
H=e<<2-4
ao= *_i32(a,uint32(l1))
ap= *_i32(a,uint32(c))
r=H+ao
s=ap+H
I=e+1
x:J= *_i32(a,uint32(r))
K= *_i32(a,uint32(s))
if uint32(K)<uint32(J){i=h
goto c
}
if uint32(J)<uint32(K){goto h
}
L=4
N=I-1
if 2<=N{r=r-L
s=s-L
I=N
goto x
}
j=0
e:if j<=0{goto y
}
z:ar= *_i32(a,uint32(l0))
as=Fn17312(m,c,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{g=d
goto b
}
au=Fn17398(m,c,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{g=d
goto b
}
if c!=0{goto A
}
O=0
B:if O==0{goto C
}
t= *_i32(a,uint32(l1)+12)
if t!=0{goto D
}
k=1
E:aw= *_i32(a,uint32(c)+12)
if t!=aw{l=k
goto d
}
f= *_i32(a,uint32(l1)+4)
Q= *_i32(a,uint32(c)+4)
if Q<f{l=k
goto d
}
if t!=0{goto F
}
R= -1
G:if f<Q{goto i
}
if f<=0{goto H
}
S=f<<2-4
ax= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(c))
u=S+ax
v=ay+S
T=f+1
I:U= *_i32(a,uint32(u))
V= *_i32(a,uint32(v))
if uint32(V)<uint32(U){l=k
goto d
}
if uint32(U)<uint32(V){goto i
}
W=4
X=T-1
if 2<=X{u=u-W
v=v-W
T=X
goto I
}
n=0
f:if 0<=n{goto J
}
K:g=1
b:if b!=0{goto L
}
j:Fn17285(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ag=g
goto o
p:D=l1
goto q
r:if l1!=0{goto M
}
E=base.B2i32(c!=0)
N:j=E
goto e
M:E= -1
goto N
s:h= -1
goto t
c:j=i
goto e
u:G=1
goto v
h:i=G
goto c
w:j=0
goto e
y:aq= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aq|1
goto z
A:O=l1
goto B
C:if l1!=0{goto O
}
P=base.B2i32(c!=0)
P:n=P
goto f
O:P= -1
goto P
D:k= -1
goto E
d:n=l
goto f
F:R=1
goto G
i:l=R
goto d
H:n=0
goto f
J:az= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=az|2
goto K
L:Y= *_i32(a,uint32(b)+36)
if Y!=0{goto Q
}
aA= *_i32(a,uint32(b)+24)
Z=aA-1
*_i32(a,uint32(b)+24)=Z
w= *_i32(a,uint32(b)+32)
aB= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(aB+Z<<2))
if uint32(w)<=uint32(o){goto k
}
aa= *_i32(a,uint32(b)+12)
p=w-o
*_i32(a,uint32(b)+12)=aa-p
x=1
y=(aa-x)&15
if p&x==0{z=p
A=y
goto l
}
ab=1
ac=p-ab
if y!=0{z=ac
A=y-ab
goto l
}
aC= *_i32(a,uint32(b)+4)
aD= *_i32(a,uint32(aC)+320)
*_i32(a,uint32(b)+4)=aD
z=ac
A=15
l:if w==o+x{goto k
}
B=A
ad=z
R:if B==0{goto S
}
C=B-1
T:if C!=0{goto U
}
aG= *_i32(a,uint32(b)+4)
aH= *_i32(a,uint32(aG)+320)
*_i32(a,uint32(b)+4)=aH
ae=15
V:af=ad-2
if af!=0{B=ae
ad=af
goto R
}
k: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=o
goto j
Q: *_i32(a,uint32(b)+36)=Y-1
goto j
S:aE= *_i32(a,uint32(b)+4)
aF= *_i32(a,uint32(aE)+320)
*_i32(a,uint32(b)+4)=aF
C=15
goto T
U:ae=C-1
goto V
}
func Fn18695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,c,i,j,d,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,e int32
_,_,_=A,D,G
f= *_i32(a,uint32(l0)+8)
if f==0{goto d
}
e:h= *_i32(a,uint32(l0)+12)
if h==0{goto f
}
g:j= *_i32(a,uint32(l0)+4)
if j==0{goto h
}
c:l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l1)+8)
o=Fn17999(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l1)+12)
s=Fn17999(m,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l1)+4)
w=Fn17999(m,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{y= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=y
return 1
}
b:z= *_i32(a,uint32(l0)+8)
A=Fn17982(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+12)
D=Fn17982(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+4)
G=Fn17982(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
*_i32(a,uint32(l0))=e
return e
d:b=Fn17984(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b==0{goto b
}
goto e
a:return 0
f:c=Fn17984(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+12)=c
if c==0{goto b
}
goto g
h:d=Fn17984(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+4)=d
if d==0{goto b
}
goto c
goto c
}
func Fn18762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,q,r,s,t,u,j,k,g,v,w,x,c,b,y,z int32
var l,d,h,A,B,C,i,D,n,E,o,F,e,p,G int32
f=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
if l0==0{e=f
goto a
}
if l1<=0{e=f
goto a
}
t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(t))
if base.B2i32(u==1)==0{e=f
goto a
}
j= *_i32(a,uint32(l0)+12)
k=l1-1
g=0
if j==g{c=g
goto b
}
if k<0{c=g
goto b
}
v= *_i32(a,uint32(j))
if v<=k{c=g
goto b
}
w= *_i32(a,uint32(j)+4)
x= *_i32(a,uint32(w+k<<2))
c=x
b:if c==0{goto f
}
b=Fn19434(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if b==0{e=f
goto a
}
if b==0{goto g
}
z= *_i32(a,uint32(b))
l=z
h:if 0<l{goto i
}
j:Fn19439(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
e=base.B2i32(0<l)
a:p=e
k:G=m.G0
m.G0=G+32
return p
e:base.Wasm_trap_unreachable()
for{}
f:p=0
goto k
c:return 0
g:l= -1
goto h
i:d=0
l:h=0
if b==h{i=h
goto d
}
if d<0{i=h
goto d
}
A= *_i32(a,uint32(b))
if A<=d{i=h
goto d
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+d<<2))
i=C
d:m.T0[l2].(func(*base.Module,int32,int32))(m,i,l3)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
n=d+1
if b==0{goto m
}
E= *_i32(a,uint32(b))
o=E
n:if n<o{d=n
goto l
}
goto j
m:o= -1
goto n
}
func Fn18788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,k,c,l,d,h,n,o,p,i,q,r,s,e,f int32
var t,u,j,v int32
g= *_i32(a,uint32(l0)+4)
if g!=0{c=g
goto c
}
b=Fn19435(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto e
}
f: *_i32(a,uint32(l0)+4)=b
if b!=0{c=b
goto c
}
e=524303
f=474
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9134398,f,9143129)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
Fn17930(m,15,e,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
g:return 1
c:if c==0{goto h
}
l= *_i32(a,uint32(c))
d=l
i:if l1<d{goto b
}
h=l1-d+1
j:n= *_i32(a,uint32(l0)+4)
o=Fn19448(m,n,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto k
}
e=524303
f=481
goto d
a:return 0
e: *_i32(a,uint32(b)+24)=11623
goto f
b:q= *_i32(a,uint32(l0)+4)
r=Fn19454(m,q,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==l2{goto g
}
e=524550
f=487
goto d
h:d= -1
goto i
k:i=h-1
if i!=0{h=i
goto j
}
goto b
goto b
}
func Fn18845(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var b,a,l,t,n,o,p,c,q,r,s,e,f,g,h,u int32
var i,j,k,v int32
b=0
if l2==b{goto c
}
a=b
d:l=l0+a
t=int32(*(*uint8)(unsafe.Add(d,uint32(l))))
if t==0{goto e
}
n=a+1
if l2!=n{a=n
goto d
}
i=l1
j=l2
k=b
a:v=Fn37997(m,i)
d=m.M
return v+(j+k)
c:i=l1
j=b
k=b
goto a
e:if a==l2-1{goto f
}
o=l0+a
p=a^ -1+l2
c=0
g:q=c+o
r=l1+c
s=int32(*(*uint8)(unsafe.Add(d,uint32(r))))
if s==0{goto h
}
*(*uint8)(unsafe.Add(d,uint32(q)))=uint8(s)
e=c+1
if p!=e{c=e
goto g
}
f=l1+e
g=p
h=e+o
b:u=0
*(*uint8)(unsafe.Add(d,uint32(h)))=uint8(u)
i=f
j=a
k=g
goto a
f:f=l1
g=b
h=l
goto b
h:f=r
g=c
h=q
goto b
}
func Fn19071(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,w,l,b,c,e,x,n,y,z,f,g,h,o,p,q int32
var i,r,j,s,t,A,u,v,B,C,D,d int32
k= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
l=k-w
if l!=0{d=l
goto a
}
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0)+4)
switch k{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:d=0
}
a:return d
f:C= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(b)+8)
d=C-D
goto a
e:u= *_i32(a,uint32(c)+4)
if u==0{goto g
}
v= *_i32(a,uint32(b)+4)
if v==0{goto h
}
B=Fn37990(m,u,v)
a=m.M
return B
d:s= *_i32(a,uint32(c))
if s==0{goto i
}
t= *_i32(a,uint32(b))
if t==0{goto j
}
A=Fn37990(m,s,t)
a=m.M
return A
c:e= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(b)+12)
n=e-x
if n!=0{d=n
goto a
}
y= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(b)+16)
f=0
if e==f{j=f
goto b
}
g=y
h=z
o=e
k:p=int32(*_u8(a,uint32(g)))
q=int32(*_u8(a,uint32(h)))
if p==q{goto l
}
j=p-q
b:return j
l:i=1
r=o-i
if r!=0{g=g+i
h=h+i
o=r
goto k
}
j=f
goto b
i:return-1
j:return 1
g:return-1
h:return 1
}
func Fn19576(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,e,f,g,h,i,j,k,l,n,d,o,p,q,r int32
var s,t int32
_,_,_,_,_,_=f,i,k,o,q,s
c=m.G0
b=c+ -64
m.G0=b
e= *_i32(a,uint32(l1))
if e==0{goto b
}
n= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+44)=n
d=9844351
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+24)=l2+2
o=Fn17237(m,l0,8605314,c+-48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn17025(m,l0,c+-20,0,8520479)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn17213(m,l0,9843598)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:m.G0=b- -64
return
b: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l2
f=Fn17237(m,l0,9792513,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+4)
i=Fn19803(m,l0,h,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn17213(m,l0,9843598)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return
}
func Fn19603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,f,b,n,g,h,d,o,i,p,q,r,s,j,t int32
var u,k,l,v,w int32
e=8
c=base.I32_rem_s(l2,e)
f=base.I32_div_s(l2+7,e)
if l2<0{goto a
}
if uint32(l3<<3)<uint32(l2){goto a
}
b=Fn17099(m,24352008)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if b==0{goto a
}
g=0
*_i32(a,uint32(b))=g
h= *_i32(a,uint32(b)+4)
if h==g{goto d
}
i=h
e:p=Fn17049(m,i,l1,f)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto c
}
if 0<c{goto f
}
g:k= *_i32(a,uint32(b)+4)
l=8
v= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=(l-c)&7|v&-16|l
*_i32(a,uint32(l0))=b
return 1
a:return 0
b:return 0
c:Fn17094(m,b,24352008)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
d:d=Fn17054(m,3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+4)=d
if d==0{goto c
}
i=d
goto e
f:r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(r)+8)
j=s+f-1
t=int32(*_u8(a,uint32(j)))
u=t&(int32(-256)>>(uint(c)%32))
*_u8(a,uint32(j))=uint8(u)
goto g
}
func Fn19880(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,k,l,i,n,o,b,p,q,r,s,f,d,t,u int32
var v,e,g,w,x,y,h int32
j=m.G0
c=j-32
m.G0=c
if l1==0{goto e
}
if 9<=uint32(l1){goto f
}
g=l1*24+27911944
g:w= *_i32(a,uint32(g)+8)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,g,l0,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=x
c:m.G0=c+32
return h
e:k=Fn19881(m,910,l0,l2|8)
a=m.M
l=m.ExcPending
if l==0{h=k
goto c
}
a:return 0
h:f= *(*int32)(unsafe.Add(a,_consts[129]))
d=0
if f==d{e=d
goto b
}
if b<0{e=d
goto b
}
t= *_i32(a,uint32(f))
if t<=b{e=d
goto b
}
u= *_i32(a,uint32(f)+4)
v= *_i32(a,uint32(u+b<<2))
e=v
b:g=e
goto g
f:i= *(*int32)(unsafe.Add(a,_consts[129]))
if i==0{goto d
}
*_i32(a,uint32(c)+8)=l1
Fn19455(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[129]))
b=Fn19446(m,o,c+8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b<0{goto d
}
if uint32(b)<2147483640{goto h
}
d:q= *(*int32)(unsafe.Add(a,_consts[130]))
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=r
goto c
}
func Fn19925(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,d,b,l,n,o,p,q,r,e,s,f,t,u int32
var v,g,w,x,h,y,z,A,c int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
d=16
b=k-d
m.G0=b
l= *_i32(a,uint32(l0)+20)
n=int32(*_u8(a,uint32(l)+20))
if n&d!=0{goto c
}
o=int32(*_u8(a,uint32(l1)+73))
if o&2==0{goto c
}
*_i32(a,uint32(l0)+100)=36
p= *_i32(a,uint32(l0)+32)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=0
goto b
}
c:e=0
s= *_i32(a,uint32(l1)+124)
f= *_i32(a,uint32(s)+12)
if f==e{g=e
goto f
}
t= *_i32(a,uint32(l2)+28)
u=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b+12,l2+4,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=u
f:if g!=0{goto g
}
d:c=1
b:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
a:return 0
g:w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(w)+28)
if x==8{c=2
goto b
}
*_i32(a,uint32(l0)+100)=23
h=0
y= *_i32(a,uint32(l0)+32)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,h,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{c=h
goto b
}
goto d
goto d
}
func Fn19951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,h,c,d,i,j,k,l,b,n,o,p,g,q,r,s int32
var t,u,v,w,x,y,e int32
f=0
h=m.G0
c=h-16
m.G0=c
d=Fn19059(m,l1,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto d
}
b=Fn17099(m,24362828)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto e
}
f:Fn17014(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
b:m.G0=c+16
return e
a:return 0
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9131783,257,8447779)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c))=l1
Fn17930(m,11,119,8607885,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=f
goto b
g:Fn17014(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn19949(m,l0,b,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn19978(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=w
goto b
e:o= *_i32(a,uint32(b))
Fn17014(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=Fn19072(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b))=g
if g!=0{goto h
}
c:Fn19978(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
h:r=Fn19950(m,b,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto g
}
goto c
goto c
}
func Fn20558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,i,b,e,f,g,j,k,l,n,h,o,p,q,d int32
c=0
i=m.G0
b=i-16
m.G0=b
if l4==c{goto d
}
if uint32(l3)<uint32(l5){goto e
}
p=Fn20556(m,l0,l1,l2,l4,l5)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{d=c
goto b
}
*_i32(a,uint32(l2))=l5
f:d=1
b:m.G0=b+16
return d
d:e=0
*_u8(a,uint32(b)+15)=uint8(e)
*_u8(a,uint32(b)+14)=uint8(e)
f=int32(*_u8(a,uint32(l0)))
if f&2==e{d=c
goto b
}
if f&4==0{goto c
}
g=9
if f&g==g{goto c
}
j=Fn20556(m,l0,b+14,l2,b+15,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
c: *_i32(a,uint32(l2))=0
goto f
a:return 0
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9126856,320,8667085)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h=0
Fn17930(m,57,106,h,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=c
goto b
}
func Fn20624(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,cA,cX,cB,cH,cY,cZ,c0,c1,b,cI,cC,f,i,aq,ar int32
var bC,bD,bE,bF,bG,bH,as,bI,at,bJ,bK,j,au,bL,bM,k int32
var bN,l,bO,n,o,bP,bQ,p,q,r,s,bR,bS,t,u,v int32
var w,bT,bU,av,x,y,bV,z,bW,A,bX,B,C,D,E,F int32
var G,H,I,J,K,L,aw,bY,cJ,ax,ay,bZ,az,aA,b0,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,d,b1,aO,b2 int32
var aP,b3,aQ,b4,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,cK,b5 int32
var cL,cD,cM,cN,cO,cE,cP,c2,c3,c4,c5,c,cQ,cF,g,N int32
var a1,a2,b6,b7,b8,b9,ca,cb,a3,cc,a4,cd,ce,O,a5,cf int32
var cg,P,ch,Q,ci,R,S,cj,ck,T,U,V,W,cl,cm,X int32
var Y,Z,aa,cn,co,a6,ab,ac,cp,ad,cq,ae,cr,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,a7,cs,cR,a8,a9,ct,ba,bb int32
var cu,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,e,cv int32
var bp,cw,bq,cx,br,cy,bs,bt,bu,bv,bw,bx,by,bz,bA,bB int32
var cS,cz,cT,cG,cU,cV,cW,c6,c7,c8,c9,da int32
var db int64
h=l1+24
cA= *_i32(a,uint32(l1)+88)
cX=128
*_u8(a,uint32(h+cA))=uint8(cX)
cB=cA+1
if uint32(cB)<57{cE=cB
}else{cH=63-cA
if cH!=0{base.MemoryFill(m,h+cB,int32(0),cH)
}else{}
cY= *_i32(a,uint32(l1))
cZ= *_i32(a,uint32(l1)+4)
c0= *_i32(a,uint32(l1)+8)
c1= *_i32(a,uint32(l1)+12)
b=h
cI=1
cC=cY
f=cZ
i=c0
aq=c1
for{ar=16
bC= *_i32(a,uint32(b+ar))
bD= *_i32(a,uint32(b+32))
bE= *_i32(a,uint32(b+48))
bF= *_i32(a,uint32(b))
bG= *_i32(a,uint32(b+36))
bH= *_i32(a,uint32(b+52))
as=4
bI= *_i32(a,uint32(b+as))
at=20
bJ= *_i32(a,uint32(b+at))
bK=7
j=base.I32_rotl(bF+(cC+((i^aq)&f^aq))-680876936,bK)+f
au=12
bL= *_i32(a,uint32(b+au))
bM= *_i32(a,uint32(b+8))
k=base.I32_rotl(aq+bI+(j&(f^i)^i)-389564586,au)+j
bN=17
l=base.I32_rotl(i+bM+(k&(j^f)^f)+606105819,bN)+k
bO=22
n=base.I32_rotl(f+bL+(l&(j^k)^j)-1044525330,bO)+l
o=base.I32_rotl(bC+j+(n&(k^l)^k)-176418897,bK)+n
bP= *_i32(a,uint32(b+28))
bQ= *_i32(a,uint32(b+24))
p=base.I32_rotl(k+bJ+(o&(n^l)^l)+1200080426,au)+o
q=base.I32_rotl(bQ+l+(p&(n^o)^n)-1473231341,bN)+p
r=base.I32_rotl(bP+n+(q&(p^o)^o)-45705983,bO)+q
s=base.I32_rotl(bD+o+(r&(q^p)^p)+1770035416,bK)+r
bR= *_i32(a,uint32(b+44))
bS= *_i32(a,uint32(b+40))
t=base.I32_rotl(p+bG+(s&(q^r)^q)-1958414417,au)+s
u=base.I32_rotl(bS+q+(t&(r^s)^r)-42063,bN)+t
v=base.I32_rotl(bR+r+(u&(t^s)^s)-1990404162,bO)+u
w=base.I32_rotl(bE+s+(v&(t^u)^t)+1804603682,bK)+v
bT= *_i32(a,uint32(b+60))
bU= *_i32(a,uint32(b+56))
av=base.I32_rotl(t+bH+(w&(u^v)^u)-40341101,au)+w
x=base.I32_rotl(bU+u+(av&(v^w)^v)-1502002290,bN)+av
y=base.I32_rotl(bT+v+(x&(w^av)^w)+1236535329,bO)+x
bV=5
z=base.I32_rotl(bI+w+((y^x)&av^x)-165796510,bV)+y
bW=9
A=base.I32_rotl(av+bQ+((y^z)&x^y)-1069501632,bW)+z
bX=14
B=base.I32_rotl(x+bR+((A^z)&y^z)+643717713,bX)+A
C=base.I32_rotl(y+bF+((B^A)&z^A)-373897302,at)+B
D=base.I32_rotl(bJ+z+((C^B)&A^B)-701558691,bV)+C
E=base.I32_rotl(A+bS+((C^D)&B^C)+38016083,bW)+D
F=base.I32_rotl(B+bT+((E^D)&C^D)-660478335,bX)+E
G=base.I32_rotl(C+bC+((F^E)&D^E)-405537848,at)+F
H=base.I32_rotl(bG+D+((G^F)&E^F)+568446438,bV)+G
I=base.I32_rotl(E+bU+((G^H)&F^G)-1019803690,bW)+H
J=base.I32_rotl(F+bL+((I^H)&G^H)-187363961,bX)+I
K=base.I32_rotl(G+bD+((J^I)&H^I)+1163531501,at)+J
L=base.I32_rotl(bH+H+((K^J)&I^J)-1444681467,bV)+K
aw=base.I32_rotl(I+bM+((K^L)&J^K)-51403784,bW)+L
bY=base.I32_rotl(J+bP+((aw^L)&K^L)+1735328473,bX)+aw
cJ=bY^aw
ax=base.I32_rotl(K+bE+(cJ&L^aw)-1926607734,at)+bY
ay=base.I32_rotl(bJ+L+(cJ^ax)-378558,as)+ax
bZ=11
az=base.I32_rotl(aw+bD+(ax^bY^ay)-2022574463,bZ)+ay
aA=base.I32_rotl(bY+bR+(az^(ax^ay))+1839030562,ar)+az
b0=23
aB=base.I32_rotl(ax+bU+(az^ay^aA)-35309556,b0)+aA
aC=base.I32_rotl(bI+ay+(aA^az^aB)-1530992060,as)+aB
aD=base.I32_rotl(az+bC+(aB^aA^aC)+1272893353,bZ)+aC
aE=base.I32_rotl(aA+bP+(aD^(aB^aC))-155497632,ar)+aD
aF=base.I32_rotl(aB+bS+(aD^aC^aE)-1094730640,b0)+aE
aG=base.I32_rotl(bH+aC+(aE^aD^aF)+681279174,as)+aF
aH=base.I32_rotl(aD+bF+(aF^aE^aG)-358537222,bZ)+aG
aI=base.I32_rotl(aE+bL+(aH^(aF^aG))-722521979,ar)+aH
aJ=base.I32_rotl(aF+bQ+(aH^aG^aI)+76029189,b0)+aI
aK=base.I32_rotl(bG+aG+(aI^aH^aJ)-640364487,as)+aJ
aL=base.I32_rotl(aH+bE+(aJ^aI^aK)-421815835,bZ)+aK
aM=base.I32_rotl(aI+bT+(aJ^aK^aL)+530742520,ar)+aL
aN=base.I32_rotl(aJ+bM+(aL^aK^aM)-995338651,b0)+aM
d= -1
b1=6
aO=base.I32_rotl(bF+aK+(aN|(aL^d)^aM)-198630844,b1)+aN
b2=10
aP=base.I32_rotl(aL+bP+(aO|(aM^d)^aN)+1126891415,b2)+aO
b3=15
aQ=base.I32_rotl(aM+bU+(aP|(aN^d)^aO)-1416354905,b3)+aP
b4=21
aR=base.I32_rotl(aN+bJ+(aQ|(aO^d)^aP)-57434055,b4)+aQ
aS=base.I32_rotl(bE+aO+(aR|(aP^d)^aQ)+1700485571,b1)+aR
aT=base.I32_rotl(aP+bL+(aS|(aQ^d)^aR)-1894986606,b2)+aS
aU=base.I32_rotl(aQ+bS+(aT|(aR^d)^aS)-1051523,b3)+aT
aV=base.I32_rotl(aR+bI+(aU|(aS^d)^aT)-2054922799,b4)+aU
aW=base.I32_rotl(bD+aS+(aV|(aT^d)^aU)+1873313359,b1)+aV
aX=base.I32_rotl(aT+bT+(aW|(aU^d)^aV)-30611744,b2)+aW
aY=base.I32_rotl(aU+bQ+(aX|(aV^d)^aW)-1560198380,b3)+aX
aZ=base.I32_rotl(aV+bH+(aY|(aW^d)^aX)+1309151649,b4)+aY
a0=base.I32_rotl(bC+aW+(aZ|(aX^d)^aY)-145523070,b1)+aZ
cK=cC+a0
*_i32(a,uint32(l1))=cK
b5=base.I32_rotl(aX+bR+(a0|(aY^d)^aZ)-1120210379,b2)+a0
cL=b5+aq
*_i32(a,uint32(l1)+12)=cL
cD=base.I32_rotl(aY+bM+(b5|(aZ^d)^a0)+718787259,b3)+b5
cM=cD+i
*_i32(a,uint32(l1)+8)=cM
cN=cD+f+base.I32_rotl(aZ+bG+(cD|(a0^d)^b5)-343485551,b4)
*_i32(a,uint32(l1)+4)=cN
cO=cI-1
if cO!=0{b=b- -64
cI=cO
cC=cK
f=cN
i=cM
aq=cL
continue
}
break
break
}
cE=0
}
cP=56-cE
if cP!=0{base.MemoryFill(m,h+cE,int32(0),cP)
}else{}
db= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+80)=db
c2= *_i32(a,uint32(l1))
c3= *_i32(a,uint32(l1)+4)
c4= *_i32(a,uint32(l1)+8)
c5= *_i32(a,uint32(l1)+12)
c=h
cQ=1
cF=c2
g=c3
N=c4
a1=c5
for{a2=16
b6= *_i32(a,uint32(c+a2))
b7= *_i32(a,uint32(c+32))
b8= *_i32(a,uint32(c+48))
b9= *_i32(a,uint32(c))
ca= *_i32(a,uint32(c+36))
cb= *_i32(a,uint32(c+52))
a3=4
cc= *_i32(a,uint32(c+a3))
a4=20
cd= *_i32(a,uint32(c+a4))
ce=7
O=base.I32_rotl(b9+(cF+((N^a1)&g^a1))-680876936,ce)+g
a5=12
cf= *_i32(a,uint32(c+a5))
cg= *_i32(a,uint32(c+8))
P=base.I32_rotl(a1+cc+(O&(g^N)^N)-389564586,a5)+O
ch=17
Q=base.I32_rotl(N+cg+(P&(O^g)^g)+606105819,ch)+P
ci=22
R=base.I32_rotl(g+cf+(Q&(O^P)^O)-1044525330,ci)+Q
S=base.I32_rotl(b6+O+(R&(P^Q)^P)-176418897,ce)+R
cj= *_i32(a,uint32(c+28))
ck= *_i32(a,uint32(c+24))
T=base.I32_rotl(P+cd+(S&(R^Q)^Q)+1200080426,a5)+S
U=base.I32_rotl(ck+Q+(T&(R^S)^R)-1473231341,ch)+T
V=base.I32_rotl(cj+R+(U&(T^S)^S)-45705983,ci)+U
W=base.I32_rotl(b7+S+(V&(U^T)^T)+1770035416,ce)+V
cl= *_i32(a,uint32(c+44))
cm= *_i32(a,uint32(c+40))
X=base.I32_rotl(T+ca+(W&(U^V)^U)-1958414417,a5)+W
Y=base.I32_rotl(cm+U+(X&(V^W)^V)-42063,ch)+X
Z=base.I32_rotl(cl+V+(Y&(X^W)^W)-1990404162,ci)+Y
aa=base.I32_rotl(b8+W+(Z&(X^Y)^X)+1804603682,ce)+Z
cn= *_i32(a,uint32(c+60))
co= *_i32(a,uint32(c+56))
a6=base.I32_rotl(X+cb+(aa&(Y^Z)^Y)-40341101,a5)+aa
ab=base.I32_rotl(co+Y+(a6&(Z^aa)^Z)-1502002290,ch)+a6
ac=base.I32_rotl(cn+Z+(ab&(aa^a6)^aa)+1236535329,ci)+ab
cp=5
ad=base.I32_rotl(cc+aa+((ac^ab)&a6^ab)-165796510,cp)+ac
cq=9
ae=base.I32_rotl(a6+ck+((ac^ad)&ab^ac)-1069501632,cq)+ad
cr=14
af=base.I32_rotl(ab+cl+((ae^ad)&ac^ad)+643717713,cr)+ae
ag=base.I32_rotl(ac+b9+((af^ae)&ad^ae)-373897302,a4)+af
ah=base.I32_rotl(cd+ad+((ag^af)&ae^af)-701558691,cp)+ag
ai=base.I32_rotl(ae+cm+((ag^ah)&af^ag)+38016083,cq)+ah
aj=base.I32_rotl(af+cn+((ai^ah)&ag^ah)-660478335,cr)+ai
ak=base.I32_rotl(ag+b6+((aj^ai)&ah^ai)-405537848,a4)+aj
al=base.I32_rotl(ca+ah+((ak^aj)&ai^aj)+568446438,cp)+ak
am=base.I32_rotl(ai+co+((ak^al)&aj^ak)-1019803690,cq)+al
an=base.I32_rotl(aj+cf+((am^al)&ak^al)-187363961,cr)+am
ao=base.I32_rotl(ak+b7+((an^am)&al^am)+1163531501,a4)+an
ap=base.I32_rotl(cb+al+((ao^an)&am^an)-1444681467,cp)+ao
a7=base.I32_rotl(am+cg+((ao^ap)&an^ao)-51403784,cq)+ap
cs=base.I32_rotl(an+cj+((a7^ap)&ao^ap)+1735328473,cr)+a7
cR=cs^a7
a8=base.I32_rotl(ao+b8+(cR&ap^a7)-1926607734,a4)+cs
a9=base.I32_rotl(cd+ap+(cR^a8)-378558,a3)+a8
ct=11
ba=base.I32_rotl(a7+b7+(a8^cs^a9)-2022574463,ct)+a9
bb=base.I32_rotl(cs+cl+(ba^(a8^a9))+1839030562,a2)+ba
cu=23
bc=base.I32_rotl(a8+co+(ba^a9^bb)-35309556,cu)+bb
bd=base.I32_rotl(cc+a9+(bb^ba^bc)-1530992060,a3)+bc
be=base.I32_rotl(ba+b6+(bc^bb^bd)+1272893353,ct)+bd
bf=base.I32_rotl(bb+cj+(be^(bc^bd))-155497632,a2)+be
bg=base.I32_rotl(bc+cm+(be^bd^bf)-1094730640,cu)+bf
bh=base.I32_rotl(cb+bd+(bf^be^bg)+681279174,a3)+bg
bi=base.I32_rotl(be+b9+(bg^bf^bh)-358537222,ct)+bh
bj=base.I32_rotl(bf+cf+(bi^(bg^bh))-722521979,a2)+bi
bk=base.I32_rotl(bg+ck+(bi^bh^bj)+76029189,cu)+bj
bl=base.I32_rotl(ca+bh+(bj^bi^bk)-640364487,a3)+bk
bm=base.I32_rotl(bi+b8+(bk^bj^bl)-421815835,ct)+bl
bn=base.I32_rotl(bj+cn+(bk^bl^bm)+530742520,a2)+bm
bo=base.I32_rotl(bk+cg+(bm^bl^bn)-995338651,cu)+bn
e= -1
cv=6
bp=base.I32_rotl(b9+bl+(bo|(bm^e)^bn)-198630844,cv)+bo
cw=10
bq=base.I32_rotl(bm+cj+(bp|(bn^e)^bo)+1126891415,cw)+bp
cx=15
br=base.I32_rotl(bn+co+(bq|(bo^e)^bp)-1416354905,cx)+bq
cy=21
bs=base.I32_rotl(bo+cd+(br|(bp^e)^bq)-57434055,cy)+br
bt=base.I32_rotl(b8+bp+(bs|(bq^e)^br)+1700485571,cv)+bs
bu=base.I32_rotl(bq+cf+(bt|(br^e)^bs)-1894986606,cw)+bt
bv=base.I32_rotl(br+cm+(bu|(bs^e)^bt)-1051523,cx)+bu
bw=base.I32_rotl(bs+cc+(bv|(bt^e)^bu)-2054922799,cy)+bv
bx=base.I32_rotl(b7+bt+(bw|(bu^e)^bv)+1873313359,cv)+bw
by=base.I32_rotl(bu+cn+(bx|(bv^e)^bw)-30611744,cw)+bx
bz=base.I32_rotl(bv+ck+(by|(bw^e)^bx)-1560198380,cx)+by
bA=base.I32_rotl(bw+cb+(bz|(bx^e)^by)+1309151649,cy)+bz
bB=base.I32_rotl(b6+bx+(bA|(by^e)^bz)-145523070,cv)+bA
cS=cF+bB
*_i32(a,uint32(l1))=cS
cz=base.I32_rotl(by+cl+(bB|(bz^e)^bA)-1120210379,cw)+bB
cT=cz+a1
*_i32(a,uint32(l1)+12)=cT
cG=base.I32_rotl(bz+cg+(cz|(bA^e)^bB)+718787259,cx)+cz
cU=cG+N
*_i32(a,uint32(l1)+8)=cU
cV=cG+g+base.I32_rotl(bA+ca+(cG|(bB^e)^cz)-343485551,cy)
*_i32(a,uint32(l1)+4)=cV
cW=cQ-1
if cW!=0{c=c- -64
cQ=cW
cF=cS
g=cV
N=cU
a1=cT
continue
}
break
break
}
*_i32(a,uint32(l1)+88)=0
Fn18832(m,h,64)
a=m.M
c6=m.ExcPending
if c6!=0{return 0
}
c7= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c7
c8= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=c8
c9= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=c9
da= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=da
return 1
}
func Fn21397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,d,g,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
h=b
j=b
d:p=Fn37990(m,8798103,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18895(m,e,l0+4)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9110302,38,8672972)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn21526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,g,d,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
g=i
d=l1
h=b
j=b
d:p=Fn37990(m,8872313,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{g=n
d=l
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18902(m,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9112688,233,8675488)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f= -2
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn21572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,c,i,d,h,e,n,o,b,j,k,p,q,r,s int32
var t,f int32
g=0
l=m.G0
c=l-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=i
h=l1
e=g
e:n=int32(*_u8(a,uint32(d)))
if n!=115{b=e
goto d
}
o=Fn37990(m,8873217,d+1)
a=m.M
if o!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:j=h+20
k= *_i32(a,uint32(j))
if k!=0{d=k
h=j
e=b
goto e
}
if b==0{goto a
}
p=Fn18902(m,b,-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn17929(m,9111962,312,8674888)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
goto c
a:f=1
goto c
b:return 0
}
func Fn21590(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,c,i,d,h,e,n,o,b,j,k,p,q,r,s int32
var t,f int32
g=0
l=m.G0
c=l-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=i
h=l1
e=g
e:n=int32(*_u8(a,uint32(d)))
if n!=115{b=e
goto d
}
o=Fn37990(m,8873217,d+1)
a=m.M
if o!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:j=h+20
k= *_i32(a,uint32(j))
if k!=0{d=k
h=j
e=b
goto e
}
if b==0{goto a
}
p=Fn18902(m,b,-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn17929(m,9112730,173,8675545)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
goto c
a:f=1
goto c
b:return 0
}
func Fn21599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,g,d,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
g=i
d=l1
h=b
j=b
d:p=Fn37990(m,8872313,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{g=n
d=l
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18902(m,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9112180,157,8675575)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn21609(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,g,d,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
g=i
d=l1
h=b
j=b
d:p=Fn37990(m,8872313,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{g=n
d=l
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18902(m,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9109586,164,8674393)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn21636(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,c,i,d,h,e,n,o,b,j,k,p,q,r,s int32
var t,f int32
g=0
l=m.G0
c=l-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=i
h=l1
e=g
e:n=int32(*_u8(a,uint32(d)))
if n!=115{b=e
goto d
}
o=Fn37990(m,8873217,d+1)
a=m.M
if o!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:j=h+20
k= *_i32(a,uint32(j))
if k!=0{d=k
h=j
e=b
goto e
}
if b==0{goto a
}
p=Fn18902(m,b,-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn17929(m,9111880,245,8674858)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
goto c
a:f=1
goto c
b:return 0
}
func Fn21662(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,c,i,d,h,e,n,o,b,j,k,p,q,r,s int32
var t,f int32
g=0
l=m.G0
c=l-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=i
h=l1
e=g
e:n=int32(*_u8(a,uint32(d)))
if n!=115{b=e
goto d
}
o=Fn37990(m,8873217,d+1)
a=m.M
if o!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:j=h+20
k= *_i32(a,uint32(j))
if k!=0{d=k
h=j
e=b
goto e
}
if b==0{goto a
}
p=Fn18902(m,b,-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn17929(m,9111667,237,8674798)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
goto c
a:f=1
goto c
b:return 0
}
func Fn21770(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k,l,n,o,p,q,r int32
_=f
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+4)
c=d
c:if l1&7!=0{goto d
}
e:return 0
b:c=0
goto c
d:b=Fn18827(m,60,9122092,458)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto f
}
*_i64(a,uint32(b)+12)=962072676352
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b)+36)=4294967295
*_i64(a,uint32(b)+28)=12884901887
h=Fn21771(m,b,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto g
}
j= *_i32(a,uint32(b)+44)
Fn18829(m,j,9122092,713)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+48)
Fn18829(m,l,9122092,714)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(b)+24)
Fn18831(m,o,p,9122092,715)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn18829(m,b,9122092,716)
a=m.M
r=m.ExcPending
if r==0{goto e
}
a:return 0
f:f=Fn21771(m,0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
g:return b
}
func Fn21788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,r,b,s,g,k,h,l,t,n,o,i,u,v,c,d int32
var w,x,y,z,A,B,C,D,E,p,q,F,e,G,H,f int32
j=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=j
if l0==j{goto f
}
s= *_i32(a,uint32(l0)+4)
g=s
g:if l1==0{goto b
}
if l1==0{goto d
}
k= *_i32(a,uint32(l1))
if k==0{goto d
}
h=l1
l=k
h:t=Fn37990(m,8520368,l)
a=m.M
if t==0{goto i
}
n=h+20
o= *_i32(a,uint32(n))
if o!=0{h=n
l=o
goto h
}
d:i=0
j:if i==0{goto b
}
u=Fn18922(m,i,b+12,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if u==0{e=c
goto e
}
if c==0{e=c
goto e
}
d=0
w= *_i32(a,uint32(c)+8)
x=Fn17632(m,w,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{f=d
goto c
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(z)+44)
B=Fn18732(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn18732(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if B!=D{goto k
}
p= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(p)+28)
*_i32(a,uint32(p)+28)=q+1
if base.B2i32(0<q)==0{f=d
goto c
}
F= *_i32(a,uint32(b)+12)
e=F
e:if e!=0{f=e
goto c
}
b:G=Fn17752(m,g,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=G
c:m.G0=b+16
return f
f:g=0
goto g
i:i=h
goto j
a:return 0
k: *_i32(a,uint32(b)+12)=0
goto b
}
func Fn21862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,j,k,e,l,n,f,o,p,g,h,q,r,s,c,t int32
var u,v,w,i,x,y,z,b int32
d= *_i32(a,uint32(l1))
if d==0{goto e
}
j=Fn18897(m,d,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{return 0
}
e:e= *_i32(a,uint32(l1)+4)
if e==0{goto c
}
l=Fn18897(m,e,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto c
}
return 0
a:return 0
c:f= *_i32(a,uint32(l1)+8)
if f==0{goto f
}
o=Fn18897(m,f,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{return 0
}
f:g= *_i32(a,uint32(l1)+12)
if g!=0{goto g
}
h:s= *_i32(a,uint32(l1)+20)
c=0
t= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l0)+72)
v=Fn18890(m,c,t,9137268,l0+9,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=c
goto b
}
i= *_i32(a,uint32(l0)+68)
if i!=0{goto i
}
d:b=1
b:return b
g:h=0
q=Fn18897(m,g,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{b=h
goto b
}
goto h
i:x= *_i32(a,uint32(l0)+72)
y=Fn18890(m,0,s,8438167,i,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{b=c
goto b
}
goto d
goto d
}
func Fn21874(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,d,k,e,C,l,q,f,g,r,s,D,t,E int32
var u,F,G,n,o,p,v,H,I,w,x,b,y,z,J,A int32
var B,K,L,N,O,h int32
c=0
i=1
if l2&i==c{h=i
goto b
}
j= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(l0)+8)
if d==0{goto e
}
if j!=0{k=j
goto c
}
b=c
a:y= *_i32(a,uint32(l0)+16)
if y==0{goto f
}
z=0
if b==z{h=z
goto b
}
J= *_i32(a,uint32(l1)+16)
A=J
B=y
g:K=Fn18079(m,A)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
N=Fn18072(m,B,K)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
h=base.B2i32(N!=0)
b:return h
c:e= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l1)+12)
if e!=C{b=c
goto a
}
l= *_i32(a,uint32(l1)+16)
q= *_i32(a,uint32(l0)+16)
if q==0{goto h
}
if l==0{b=c
goto a
}
if d==0{A=l
B=q
goto g
}
i:f=0
if e==f{goto j
}
if e!=1{goto k
}
p=f
v=f
l:H=int32(*_u8(a,uint32(d+p)))
I=int32(*_u8(a,uint32(k+p)))
w=v|(H^I)
m:x=w
n:b=base.B2i32(x==0)
goto a
e:if j!=0{b=c
goto a
}
k=0
goto c
h:if l!=0{b=c
goto a
}
if d!=0{goto i
}
h=i
goto b
j:x=0
goto n
k:g=f
r=f
o:s=d+g
D=int32(*_u8(a,uint32(s)))
t=k+g
E=int32(*_u8(a,uint32(t)))
u=1
F=int32(*_u8(a,uint32(s+u)))
G=int32(*_u8(a,uint32(t+u)))
n=r|(D^E)|(F^G)
o=g+2
if e&-2!=o{g=o
r=n
goto o
}
if e&1==0{w=n
goto m
}
p=o
v=n
goto l
f:return b
d:return 0
}
func Fn21990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,l,n,o,g,c,p,i,q,r,j,s,t,d,u,v int32
var k,h,w,x,y,z,e,A,f,B int32
var C,D,E,F int64
b=0
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
g=l0+48
if l1&131==0{f=b
goto b
}
if l0==0{f=b
goto b
}
c=Fn18877(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{f=b
goto b
}
i=1
if l1&128==0{d=i
goto d
}
if g==0{goto f
}
q= *_i32(a,uint32(l0+64))
r= *(*int32)(unsafe.Add(a,_consts[131]))
C= *_i64(a,uint32(g))
D= *(*int64)(unsafe.Add(a,_consts[132]))
E= *_i64(a,uint32(l0+56))
F= *(*int64)(unsafe.Add(a,_consts[133]))
j=base.B2i32(base.I64_extend_i32_u(q^r)|(C^D|(E^F))==0)
g:if j!=0{d=i
goto d
}
s=Fn19349(m,g,c,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=base.B2i32(s!=0)
d:if l1&3!=0{goto h
}
k=d
i:if k==0{e=b
goto c
}
h=Fn18887(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h==0{e=b
goto c
}
x=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,h,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18936(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=x
c:Fn18878(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=e
b:B=m.G0
m.G0=B+32
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:j=1
goto g
h:if d==0{e=b
goto c
}
u=Fn19348(m,l0,c,0,l1&1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=base.B2i32(u!=0)
goto i
}
func Fn22396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,k,l,f,n,o,p,q,c,g,r,s,t,h,i int32
var u,v,w,x,y,j,z,A,B,C,d int32
b=0
if l0==b{d=b
goto b
}
e= *_i32(a,uint32(l0)+8)
if l2|e==0{goto c
}
if l2!=0{goto d
}
c=e
e:g= *_i32(a,uint32(c)+16)
if g!=0{goto f
}
h=0
i=c
g:u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(i)+24)
w=Fn20072(m,u,h,l1,v,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{d=b
goto b
}
y= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(j)+8)
A= *_i32(a,uint32(j)+12)
B=Fn18462(m,y,z,A,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=base.B2i32(B!=0)
b:return d
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9129874,140,8499146)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
Fn17930(m,57,114,f,f)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:o= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=o+1
p= *_i32(a,uint32(l0)+8)
Fn21866(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+8)=l2
c=l2
goto e
f:r=Fn18079(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+8)
h=r
i=t
goto g
}
func Fn22415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,h,b,i,j,k,l,n,c,o,p,q,r,g,s,t int32
var f int32
var d int64
e=0
h=m.G0
b=h-32
m.G0=b
if l1==e{c=e
goto b
}
i= *_i32(a,uint32(l0)+300)
if i!=0{c=l0+268
goto b
}
j= *_i32(a,uint32(l0)+308)
if j==1{goto d
}
k= *_i32(a,uint32(l0)+4)
l=Fn19278(m,k,b,32,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{f=e
goto c
}
e:c=b
b:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+576)
q= *_i32(a,uint32(l0)+264)
r= *_i32(a,uint32(l0)+304)
g=Fn20679(m,o,p,l4,l5,l0+8,q,c,r,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==l0+268{f=g
goto c
}
Fn18832(m,b,32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=g
c:m.G0=b+32
return f
d:d=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
goto e
a:return 0
}
func Fn22465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,o,p,f,q,r,s,c,t,u,g,d,v int32
var h,w,x,y,z,i,A,j,b int32
e=0
k=Fn22435(m,l0,l1,15208,l2,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=e
goto b
}
n= *_i32(a,uint32(l0)+84)
if n==6{goto d
}
r=Fn22457(m,l0,l3,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{b=e
goto b
}
c=1
*_i32(a,uint32(l0)+84)=c
t=int32(*_u8(a,uint32(l0)+16))
u=t&252|c
*_u8(a,uint32(l0)+16)=uint8(u)
g= *_i32(a,uint32(l0)+24)
if g!=0{h=g
goto c
}
d=Fn17984(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+24)=d
if d!=0{h=d
goto c
}
i=0
e:Fn17985(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
*_i32(a,uint32(l0)+24)=j
b=j
b:return b
a:return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9129927,1913,8498671)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,57,178,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
c:w= *_i32(a,uint32(l0)+20)
x=Fn17987(m,h,w,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{b=c
goto b
}
z= *_i32(a,uint32(l0)+24)
i=z
goto e
}
func Fn22677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a,o,g,h,i,j,k,l,f,p,n int32
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
o=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
g=1
Fn22675(m,d,c,a,l0+128,l0+32,l0+256,l0+384,int32(uint32(o)>>(uint(g)%32))&g)
b=m.M
h=c+a
i=d+a
j=e-a
if e<a{c=h
d=i
e=j
continue
}
break
break
}
k=h
l=i
f=j
}else{k=l1
l=l2
f=l3
}
if f!=0{p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
n=1
Fn22675(m,l,k,f,l0+128,l0+32,l0+256,l0+384,int32(uint32(p)>>(uint(n)%32))&n)
b=m.M
}else{}
return 1
}
func Fn22802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,g,d,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
g=i
d=l1
h=b
j=b
d:p=Fn37990(m,8872313,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{g=n
d=l
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18902(m,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9112772,137,8675605)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn22813(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,i,g,d,h,j,p,k,e,l,n,q,r,s int32
var t,u,f int32
b=0
o=m.G0
c=o-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
g=i
d=l1
h=b
j=b
d:p=Fn37990(m,8872313,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{g=n
d=l
h=k
j=e
goto d
}
if e==0{goto a
}
q=Fn18902(m,e,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9111838,124,8674617)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
b:return 0
}
func Fn22884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,i,j,k,e,l,c,n,o,d,p,f,q int32
if l0==0{goto a
}
if l1==0{goto a
}
b=l0+1
c:g=int32(*_u8(a,uint32(b-2)))
if g!=0{goto b
}
h=int32(*_u8(a,uint32(b-3)))
if h!=0{goto b
}
i=int32(*_u8(a,uint32(b-4)))
if i!=0{goto b
}
j=int32(*_u8(a,uint32(b-5)))
if j==0{goto d
}
b:b=b-1
goto c
a:return 0
d:k=Fn37997(m,b-1)
a=m.M
e=b+k&1073741823
l=int32(*_u8(a,uint32(e)))
if l==0{goto a
}
c=e
e:n=Fn37990(m,c,l1)
a=m.M
o=Fn37997(m,c)
a=m.M
d=c+o&1073741823+1
if n==0{goto f
}
p=Fn37997(m,d)
a=m.M
f=d+p&1073741823
q=int32(*_u8(a,uint32(f)+1))
if q!=0{c=f+1
goto e
}
goto a
f:return d
}
func Fn22923(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,o,f,g,p,b,h,i,q,r,s,t,c,j,k int32
var l,u,v,w,n int32
d=24564760
if l0==0{b=d
goto a
}
e= *_i32(a,uint32(l0)+120)
if e==0{goto b
}
o=int32(*_u16(a,uint32(l0)+144))
if uint32(o)<=uint32(l1){goto b
}
b=e+l1*40
a:h=int32(*_u16(a,uint32(b)+16))
i=514
if h&i!=i{goto c
}
q=int32(*_u8(a,uint32(b)+18))
if q!=1{goto c
}
r= *_i32(a,uint32(b)+8)
c=r
d:if l0!=0{goto g
}
h:return c
b:f= *_i32(a,uint32(l0))
g=25
*_i32(a,uint32(f)+64)=g
Fn22921(m,f,g)
a=m.M
p=m.ExcPending
if p==0{b=d
goto a
}
e:return 0
c:if h&1!=0{c=0
goto d
}
s=Fn22866(m,b,1)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
c=s
goto d
g:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+36)
if k==0{goto i
}
f:v=Fn22912(m,j,k)
a=m.M
w=m.ExcPending
if w!=0{goto e
}
n=v
j: *_i32(a,uint32(l0)+36)=n
goto h
i:l=0
u=int32(*_u8(a,uint32(j)+87))
if u==l{n=l
goto j
}
goto f
goto f
}
func Fn22970(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,c,h,i,j,d,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_=k,u
e=int32(*_u8(a,uint32(l0)+17))
switch e{case 0:goto b
case 1:goto c
default:case 6:goto d
}
b= *(*int32)(unsafe.Add(a,_consts[134]))
if b!=0{goto e
}
f:Fn22966(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[135]))
if c==0{goto b
}
m.T0[c].(func(*base.Module))(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn23174(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:Fn23174(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:o=int32(*_u8(a,uint32(l0)+5))
if o!=4{goto b
}
p= *_i32(a,uint32(l0)+68)
q= *_i32(a,uint32(p))
if q==0{goto b
}
r= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=0
s=int32(*_u8(a,uint32(l0)+18))
t=1024
*_u16(a,uint32(l0)+17)=uint16(t)
u=Fn23172(m,l0,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_u8(a,uint32(l0)+18)=uint8(s)
*_i32(a,uint32(l0)+44)=r
goto b
c:j=int32(*_u8(a,uint32(l0)+4))
if j!=0{goto b
}
d=0
k=Fn22959(m,l0,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn23174(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
e:m.T0[b].(func(*base.Module))(m)
a=m.M
f=m.ExcPending
if f==0{goto f
}
a:return
}
func Fn23119(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_=n,p
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+356)
if uint32(b)<=uint32(l1){goto c
}
c= *_i32(a,uint32(l0)+348)
if uint32(c)<=uint32(l1){goto d
}
e= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(e){goto c
}
f= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=f
*_i32(a,uint32(l0)+336)=l1
return
b:if l1!=0{goto e
}
f:return
c:g= *_i32(a,uint32(l0)+528)
if g==0{goto b
}
Fn22852(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
d:d= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=d
*_i32(a,uint32(l0)+344)=l1
return
a:return
e:i= *(*int32)(unsafe.Add(a,_consts[136]))
if i!=0{goto g
}
h:r= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[r].(func(*base.Module,int32))(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:j= *(*int32)(unsafe.Add(a,_consts[137]))
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=28166848
o= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=o-k
p=28166884
q= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=q-1
goto h
}
func Fn23265(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,e,c,o,f,g,p,h,q,i,r,j,b,s,t int32
var u,v,k,w,x,l int32
d= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+4)=n
e= *_i32(a,uint32(d)+8)
if e==0{goto a
}
c=e
e:if l1!=0{goto f
}
f=e
g:g=Fn22964(m,f,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if g!=0{l=g
goto h
}
a:q=int32(*_u8(a,uint32(l0)+11))
if q==0{goto c
}
i=0
*_u8(a,uint32(l0)+11)=uint8(i)
r= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(r)+8)
if j==i{goto c
}
b=j
i:s=int32(*_u8(a,uint32(b)+1))
if s&16==0{goto d
}
t=1
*_u8(a,uint32(l0)+11)=uint8(t)
u= *_i32(a,uint32(b)+64)
if u!=l1{goto d
}
v=1
*_u8(a,uint32(b))=uint8(v)
d:k= *_i32(a,uint32(b)+24)
if k!=0{b=k
goto i
}
c:w=Fn23292(m,d,l1,0,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
l=w
h:return l
j:h= *_i32(a,uint32(c)+24)
if h!=0{c=h
goto e
}
goto a
f:o= *_i32(a,uint32(c)+64)
if o!=l1{goto j
}
f=c
goto g
b:return 0
}
func Fn23280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,i,j,k,c,l,e,f,n,o,p,q,r,s int32
var t,g int32
d=Fn23274(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
switch d{case 0:goto c
default:g=d
case 16:goto d
}
e:return g
b:g=0
goto e
f:q=int32(*_u16(a,uint32(b)+24))
r=q-1
*_u16(a,uint32(l0)+70)=uint16(r)
s=int32(*_u8(a,uint32(l0)+1))
t=s|8
*_u8(a,uint32(l0)+1)=uint8(t)
goto b
d: *_i32(a,uint32(l1))=1
goto b
c: *_i32(a,uint32(l1))=0
g:b= *_i32(a,uint32(l0)+116)
i=int32(*_u8(a,uint32(b)+8))
if i!=0{goto f
}
j= *_i32(a,uint32(b)+56)
k=int32(*_u8(a,uint32(b)+9))
c= *_i32(a,uint32(j+k)+8)
l=int32(*_u16(a,uint32(b)+24))
*_u16(a,uint32(l0)+70)=uint16(l)
e=8
f=Fn23290(m,l0,int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(c,e))
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{goto g
}
o=int32(*_u8(a,uint32(l0)+1))
p=o&247
*_u8(a,uint32(l0)+1)=uint8(p)
return f
a:return 0
}
func Fn23453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,d,b,f,g,h,i,j,k,l,n,o,p,q,r int32
e=m.G0
c=e-16
m.G0=c
d= *_i32(a,uint32(l0))
b=Fn23452(m,d,172,l2,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto d
}
h= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(b)+36)=h-i
if l1==0{goto c
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+144)
if j<=l{goto c
}
n=int32(*_u8(a,uint32(l0)+18))
if n!=0{goto c
}
*_i32(a,uint32(c))=l2
Fn22913(m,l0,9198186,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c: *_i32(a,uint32(b)+20)=l1
p= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=p|8
Fn23459(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l3!=1{goto b
}
r= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=r|4
b:m.G0=c+16
return b
a:return 0
d:if l1==0{goto b
}
Fn23061(m,d,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn23600(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,f,d,g,r,s,e int32
var c,t,u,v int32
_,_=k,p
h=m.G0
b=h-32
m.G0=b
i=int32(*_u8(a,uint32(l0)+27))
if i&128!=0{goto e
}
f= *_i32(a,uint32(l0))
if l1!=0{d=f
goto b
}
e=f
c=0
f:t=int32(*_u8(a,uint32(e)+87))
if t==0{goto g
}
c:if c==0{goto d
}
Fn22853(m,e,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d:m.G0=b+32
return
b:g=0
r=Fn23499(m,d,l1,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=d
c=r
goto f
e: *_i32(a,uint32(b)+12)=15580
*_i32(a,uint32(b)+8)=15581
*_i32(a,uint32(b)+4)=l0
j=2
*_u16(a,uint32(b)+24)=uint16(j)
if l1==0{goto h
}
k=Fn23462(m,b+4,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u16(a,uint32(b)+24))
if n==0{o= *_i32(a,uint32(l0))
d=o
goto b
}
h:p=Fn23647(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q==0{goto d
}
a:return
g:Fn23480(m,l0,c,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn23664(m*base.Module,l0 int32)int32{a:=m.M
var h,c,e,n,i,j,k,o,f,d,g,l,p,q,b,r int32
h=0
c=l0
b:e=int32(*_u8(a,uint32(c)))
if 2<=uint32(e-173){goto c
}
r= *_i32(a,uint32(c)+12)
c=r
goto b
d:return b
c:if e==176{goto e
}
i=e
f:j=i&255
switch j-154{case 0,1,2:b=h
goto a
case 3,4,5,6,7,8,9,10,11,12,13:goto g
case 14:goto h
default:}
if j==118{b=h
goto a
}
g:b=1
a:goto d
h:k=1
o=int32(*_u8(a,uint32(c)+6))
if o&32!=0{b=k
goto a
}
f= *_i32(a,uint32(c)+44)
if f==0{b=k
goto a
}
d=0
g=int32(*_i16(a,uint32(c)+32))
if g<d{b=d
goto a
}
l= *_i32(a,uint32(f)+4)
if l==0{b=d
goto a
}
p=int32(*_i16(a,uint32(f)+34))
if p<=g{b=d
goto a
}
q=int32(*_u8(a,uint32(l+g*12)+4))
return base.B2i32(q&15==0)
e:n=int32(*_u8(a,uint32(c)+2))
i=n
goto f
}
func Fn23691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,d,g,b,h,i,j,e,k int32
var c int64
if l2==0{return l1
}
f=Fn37997(m,l2)
a=m.M
d=f&1073741823
if d==0{return l1
}
g= *_i32(a,uint32(l0))
b=Fn22872(m,g,base.I64_extend_i32_u(d+53))
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if b==0{return l1
}
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
i=65535
*_u16(a,uint32(b)+34)=uint16(i)
j=114
*_u8(a,uint32(b))=uint8(j)
e=b+52
*_i32(a,uint32(b)+8)=e
if d!=0{base.MemoryCopy(m,e,l2,d)
}else{}
*_i32(a,uint32(b)+24)=1
k=0
*_u8(a,uint32(d+e))=uint8(k)
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+4)=8704
return b
}
func Fn23994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,k,c,l,f,n,g,o,p,q,r,s,d int32
var e int32
h=m.G0
b=h-112
m.G0=b
i= *_i32(a,uint32(l0))
if i!=0{e=0
goto c
}
*_i32(a,uint32(b)+4)=l2
j=Fn22857(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto d
}
e: *_i32(a,uint32(l0))=7
e=0
c:m.G0=b+112
return e
a:return 0
d:c=0
*_u16(a,uint32(b)+28)=uint16(c)
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
n= *_i32(a,uint32(b)+24)
g=0
*_u8(a,uint32(f+n))=uint8(g)
o= *_i32(a,uint32(b)+20)
if o==g{goto b
}
p=int32(*_u8(a,uint32(b)+29))
if p&4!=0{goto b
}
q=Fn22875(m,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
f:if d!=0{e=d
goto c
}
goto e
b:s= *_i32(a,uint32(b)+12)
d=s
goto f
}
func Fn24225(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,c,w,x,y,z,A int32
_,_,_,_=i,p,r,y
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0))
Fn24226(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+36)
i=Fn22907(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[136]))
if k!=0{goto d
}
e:t= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+56)
c=v-1
*_i32(a,uint32(b)+56)=c
if c!=0{goto b
}
w=int32(*_u8(a,uint32(b)+24))
if w!=0{goto b
}
x= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=0
y=Fn23062(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A=m.G0
m.G0=A+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:l= *(*int32)(unsafe.Add(a,_consts[137]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=s-1
goto e
}
func Fn24281(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,e,c,s,k,t,u,l,v,i,d,n,o,b,w int32
var p,f,x,q,r,j int32
g=0
*_i32(a,uint32(l3))=g
if l2==g{f=g
goto a
}
h=l1
e=l2
c:c=Fn24282(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
if c==0{goto e
}
i= *_i32(a,uint32(c)+4)
d= *_i32(a,uint32(c)+12)
n=base.B2i32(i==d)
if i==d{f=n
goto a
}
o=i-d
if uint32(o)<uint32(e){goto f
}
b=e
g:if b!=0{goto h
}
i: *_i32(a,uint32(c)+12)=b+d
w= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=w+b
p=e-b
if p!=0{h=h+b
e=p
goto c
}
f=n
a:x= *_i32(a,uint32(l3))
if x!=0{goto j
}
q=81
k:if f!=0{goto l
}
r=0
m:j=r
b:return j
d:return 0
e:k=27
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+20)
if uint32(t)<uint32(u){j=k
goto b
}
l=1
v=int32(*_u8(a,uint32(l0)+28))
if v&l==0{f=l
goto a
}
j=k
goto b
f:b=o
goto g
h:base.MemoryCopy(m,c+d+16,h,b)
goto i
j:q=0
goto k
l:r=q
goto m
}
func Fn24470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,c,i,d,j,e,k,l,n,o,f,p,g,q,r int32
h=m.G0
b=h-16
m.G0=b
c= *_i32(a,uint32(l3)+8)
i= *_i32(a,uint32(c)+148)
if l1!=i{goto b
}
d= *_i32(a,uint32(c)+4)
if d==0{goto a
}
j=int32(*_u8(a,uint32(d)+1075))
if j&64==0{goto a
}
e= *_i32(a,uint32(d)+2064)
if e!=0{goto c
}
d:l= *_i32(a,uint32(l3))
n= *_i32(a,uint32(l)+8)
if n<=0{goto a
}
if uint32(l2)<=13{goto e
}
f=8707918
f: *_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=l1
Fn24491(m,d,l3,9514882,b)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
a: *_i32(a,uint32(c)+152)=l2
g=int32(*_u8(a,uint32(c)+160))
q=g|2
*_u8(a,uint32(c)+160)=uint8(q)
if l2==0{goto b
}
r=g|6
*_u8(a,uint32(c)+160)=uint8(r)
b:m.G0=b+16
return 0
c:k= *_i32(a,uint32(e)+4)
if k<=0{goto a
}
goto d
e:o= *_i32(a,uint32(l2<<2)+uint32(_consts[141]))
f=o
goto f
g:return 0
}
func Fn24509(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,l,n,o,f,c,g,p,q,r,a,h,i,s,u int32
var j,t,v,w,k int32
d=0
if l1==d{k=d
goto a
}
if l2==0{k=d
goto a
}
e=Fn37982(m,l1,58,l2)
b=m.M
if e==0{goto c
}
l=1
n=e+l
o=e-l1
f=o+l
if uint32(l2)<=uint32(f){a=n
h=f
goto b
}
c=n
g=f
d:p=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if base.B2i32(p!=32)&base.B2i32(p!=9)!=0{a=c
h=g
goto b
}
q=1
r=g+q
if l2!=r{c=c+q
g=r
goto d
}
a=l1+l2
h=l2
b:i=l2-h
s=Fn37982(m,a,13,i)
b=m.M
if s==0{goto e
}
j=s
f:if j!=0{goto g
}
t=i
h:v=Fn24507(m,l0,l1,o,a,t)
b=m.M
w=m.ExcPending
if w!=0{goto i
}
k=v
a:return k
c:return 43
e:u=Fn37982(m,a,10,i)
b=m.M
j=u
goto f
g:t=j-a
goto h
i:return 0
}
func Fn24537(m*base.Module,l0 int32){a:=m.M
var g,o,h,i,c,p,d,j,b,q,r,e,k,s,t,u int32
var v,w,x,l,y,f,n int32
g=0
if l0==g{goto a
}
o= *_i32(a,uint32(l0))
if o==0{goto a
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto a
}
i=h
c=g
c:p= *_i32(a,uint32(l0))
d=p+c<<2
j= *_i32(a,uint32(d))
if j!=0{goto d
}
f=i
e:n=c+1
if uint32(n)<uint32(f){i=f
c=n
goto c
}
a:return
d:b=j
f:q= *_i32(a,uint32(b))
*_i32(a,uint32(d))=q
r= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=r-1
e= *_i32(a,uint32(b)+4)
if e!=0{goto g
}
h:w= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
l= *_i32(a,uint32(d))
if l!=0{b=l
goto f
}
y= *_i32(a,uint32(l0)+16)
f=y
goto e
g:k= *_i32(a,uint32(b)+8)
if k!=0{goto i
}
u= *_i32(a,uint32(l0)+12)
m.T0[u].(func(*base.Module,int32))(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
j: *_i32(a,uint32(b)+4)=0
goto h
i:s= *_i32(a,uint32(b)+12)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,b+16,s,e)
a=m.M
t=m.ExcPending
if t==0{goto j
}
b:return
}
func Fn24589(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,l,c,n,d,o,h,i,p,j,e,f,q,g int32
k=m.G0
b=k-16
m.G0=b
if uint32(l1)<=307199{goto c
}
p= *_i32(a,uint32(l0)+180)
j=p+l1
if j!=0{e=307200
f=j
goto a
}
g=0
b:m.G0=b+16
return g
a: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=f
Fn24486(m,l0,8447213,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
g=56
goto b
c:l= *_i32(a,uint32(l0)+2364)
c=l+l1
*_i32(a,uint32(l0)+2364)=c
n= *_i32(a,uint32(l0)+180)
d=n+l1
*_i32(a,uint32(l0)+180)=d
if l2==0{goto e
}
f:h=307200
if uint32(h)<uint32(d){e=h
f=d
goto a
}
i=6144000
if uint32(i)<uint32(c){e=i
f=c
goto a
}
g=0
goto b
e:o= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=o+l1
goto f
d:return 0
}
func Fn24674(m*base.Module,l0 int32)int32{a:=m.M
var c,g,e,f,d,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,b int32
c=0
g=int32(*_u16(a,uint32(l0)))
if g!=2{b=c
goto a
}
e=int32(*_u8(a,uint32(l0)+8))
if e&254==252{goto b
}
f=int32(*_u8(a,uint32(l0)+9))
d=f&192|e<<8
if d!=0{goto c
}
h=int32(*_u8(a,uint32(l0)+22))
i=int32(*_u8(a,uint32(l0)+21))
j=int32(*_u8(a,uint32(l0)+20))
k=int32(*_u8(a,uint32(l0)+19))
l=int32(*_u8(a,uint32(l0)+18))
n=int32(*_u8(a,uint32(l0)+17))
o=int32(*_u8(a,uint32(l0)+16))
p=int32(*_u8(a,uint32(l0)+15))
q=int32(*_u8(a,uint32(l0)+14))
r=int32(*_u8(a,uint32(l0)+13))
s=int32(*_u8(a,uint32(l0)+12))
t=int32(*_u8(a,uint32(l0)+10))
u=int32(*_u8(a,uint32(l0)+11))
if h|(i|(j|(k|(l|(n|(o|(p|(q|(r|(s|(t|u)))))))))))|f!=0{b=c
goto a
}
v=int32(*_u8(a,uint32(l0)+23))
if v!=1{b=c
goto a
}
b=4
a:return b
b:return 3
c:if d==65152{goto d
}
if d!=65216{b=c
goto a
}
return 2
d:return 1
}
func Fn24718(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,l,f,n,g,o,p,q,h,r,c,s,t,u,v int32
var w,i,j,e,k,x,y,z int32
d= *_i32(a,uint32(l1)+8)
switch l2{case 0:goto d
case 1:goto e
case 2:goto f
default:}
g:return 0
f:y=int32(*_u8(a,uint32(d)+76))
z=y&254
*_u8(a,uint32(d)+76)=uint8(z)
goto g
e:c= *_i32(a,uint32(d)+16)
s=m.G0
t=m.G4
if s-t<65536{goto h
}
u=m.G0
m.G0=u-32
if c==0{goto a
}
v= *_i32(a,uint32(c)+360)
if v==268435457{goto i
}
j:w= *_i32(a,uint32(c)+8)
if w!=4{goto a
}
i= *_i32(a,uint32(c)+32)
if i==0{goto a
}
j= *_i32(a,uint32(i)+4)
if j==0{goto a
}
e=j
k:Fn24719(m,e)
a=m.M
k= *_i32(a,uint32(e)+4)
if k!=0{e=k
goto k
}
a:x=m.G0
m.G0=x+32
return 0
d:b= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+100)=0
*_i64(a,uint32(b)+92)=0
l= *_i32(a,uint32(b)+12)
f=l<<1&4
n= *_i32(a,uint32(b)+72)
if uint32(f)<uint32(n){goto l
}
m: *_i32(a,uint32(b)+360)=1
*_i64(a,uint32(b)+80)=0
h=0
*_i32(a,uint32(b)+76)=h
*_i32(a,uint32(b)+72)=f
return h
b: *_i32(a,uint32(b)+360)=1
Fn24486(m,l0,9145279,0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
return 65
l:g= *_i32(a,uint32(b)+24)
if g==0{goto b
}
o= *_i32(a,uint32(b)+32)
p=m.T0[g].(func(*base.Module,int32,int64,int32)int32)(m,o,0,0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if p!=0{goto b
}
goto m
c:return 0
h:base.Wasm_trap_unreachable()
for{}
i: *_i32(a,uint32(c)+360)=1
goto j
}
func Fn25059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,d,e,o,f,g,p,h,q,b,r,s,t,i int32
var j,u,c int32
var v int64
k= *_i32(a,uint32(l0))
l= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
d=0
*_i32(a,uint32(l0))=d
if l1==d{c=0
goto a
}
e=43
o= *_i32(a,uint32(l1))
if o==0{c=e
goto a
}
f= *_i32(a,uint32(l1)+4)
if uint32(f-8000001)<4286967296{c=e
goto a
}
g=12
p= *_i32(a,uint32(l1)+8)
if p&1!=0{goto d
}
h=g
e:q= *(*int32)(unsafe.Add(a,_consts[143]))
b=m.T0[q].(func(*base.Module,int32)int32)(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{goto f
}
s= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=s
v= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=v
t=int32(*_u8(a,uint32(l1)+8))
if t&1==0{goto c
}
i=b+12
*_i32(a,uint32(b))=i
j= *_i32(a,uint32(l1)+4)
if j==0{goto c
}
u= *_i32(a,uint32(l1))
base.MemoryCopy(m,i,u,j)
c: *_i32(a,uint32(l0))=b
c=0
a:return c
b:return 0
d:h=f+g
goto e
f:return 27
}
func Fn25174(m*base.Module,l0 int32){a:=m.M
var d,l,n,o,e,b,c,f,g,h,p,q,i,r,j,s int32
var t,u,v int32
var k int64
d=0
l=m.G0
n=m.G4
if l-n<65536{goto a
}
o=m.G0
m.G0=o-32
e= *_i32(a,uint32(l0)+8)
if e!=0{goto b
}
c: *_i32(a,uint32(l0)+16)= -1
s= *_i32(a,uint32(l0))
t= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
*_i32(a,uint32(l0)+16)=0
k=0
*_i64(a,uint32(l0)+8)=k
*_i64(a,uint32(l0))=k
v=m.G0
m.G0=v+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=d
c=d
e:f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f+b))
if g!=0{goto f
}
g:j=c+1
if e!=j{b=b+4
c=j
goto e
}
goto c
f:h= *_i32(a,uint32(l0)+4)
if h!=0{goto h
}
i=f
i: *_i32(a,uint32(i+b))=0
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=r-1
goto g
h:m.T0[h].(func(*base.Module,int32,int32))(m,c,g)
a=m.M
p=m.ExcPending
if p==0{q= *_i32(a,uint32(l0))
i=q
goto i
}
d:return
}
func Fn25245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,f,g,i,j,k,l,n,c,o,d,p,q,e,r int32
var s int32
var t,u int64
h=m.G0
b=h-16
m.G0=b
f=b+4
g= *_i32(a,uint32(l3)+4)
i=Fn37997(m,g)
a=m.M
*_i32(a,uint32(f)+4)=i
*_i32(a,uint32(f))=g
j=65
*_u8(a,uint32(b)+14)=uint8(j)
k=int32(*_u16(a,uint32(l3)+20))
*_u16(a,uint32(b)+12)=uint16(k)
l= *_i32(a,uint32(b)+8)
n= *(*int32)(unsafe.Add(a,_consts[144]))
c=m.T0[n].(func(*base.Module,int32,int32)int32)(m,1,l+40)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if c!=0{goto c
}
d:r=Fn25246(m,l0,c,l1,l2,0)
a=m.M
s=m.ExcPending
if s==0{m.G0=b+16
return r
}
b:return 0
c: *_i32(a,uint32(c)+28)=1
d= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=d
p=int32(*_u16(a,uint32(b)+12))
*_u16(a,uint32(c)+32)=uint16(p)
if d==0{goto a
}
if d==0{goto a
}
q= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,c+37,q,d)
a:e=l0+1096
Fn25425(m,e)
a=m.M
t= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+16)=t
u= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=u
goto d
}
func Fn25372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,c,o,f,e,p,d,q,g,r,h,s,i,t,j,b int32
var u,v,k,w int32
var l,x,y int64
_=q
n= *_i32(a,uint32(l0)+16)
c=Fn25192(m,n,8746260)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
*_i32(a,uint32(l5))=f
if c==f{goto c
}
e= *_i32(a,uint32(c)+56)
if e==0{b= -39
goto b
}
p=m.G0
d=p-16
m.G0=d
*_i64(a,uint32(d)+8)=0
l=1000000000
q=Fn37745(m,0,l,d+8)
a=m.M
x= *_i64(a,uint32(d)+8)
y=base.I64_div_u_s(x,l)
m.G0=d+16
d:g=Fn25601(m,e,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g== -37{goto e
}
j=g
f:b=j
b:if b== -37{goto g
}
k=0
*_i32(a,uint32(c)+44)=k
if b<k{goto h
}
*_i32(a,uint32(l5))=b
return 0
a:return 0
c:return 2
e:h= *_i32(a,uint32(e)+76)
s= *_i32(a,uint32(h)+96)
if s==0{b= -37
goto b
}
i=Fn25744(m,h,y)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i==0{goto d
}
j=i
goto f
g:u= *_i32(a,uint32(c)+52)
v= *_i32(a,uint32(u)+360)
*_i32(a,uint32(c)+44)=v&3
return 81
i:w=int32(*_u8(a,uint32(b)+uint32(_consts[145])))
return w
h:if 4294967265<uint32(b){goto i
}
return 79
}
func Fn25443(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,p,h,i,j,c,k,l,n,q,r,s int32
var o,t int32
d= *_i32(a,uint32(l0)+24)
e=l0
f=d
a:b= *_i32(a,uint32(e))
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+20)=g
p= *_i32(a,uint32(l0)+28)
h=g+p
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=h
i=f-1
if i!=0{e=b
f=i
goto a
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=0
if j!=0{goto c
}
o=d
d: *_i32(a,uint32(l0)+20)=o
b:t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+4)=t
return
c:c=j
e:k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(c)+4)
if n!=24610599{goto f
}
g:Fn25566(m,k,c)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
if l!=0{c=l
goto e
}
s= *_i32(a,uint32(l0)+24)
o=s
goto d
f:Fn25566(m,k,n)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(c)+4)=0
goto g
}
h:return
}
func Fn25462(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:b=int32(*_u8(a,uint32(l0)+8))
switch b{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
default:}
g=int32(*_u8(a,uint32(l0)+56))
if g==0{goto m
}
switch b-10{case 0:goto n
default:case 2:goto o
case 6:goto p
}
Fn37790(m,9436744,9126270,138,8967675)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:goto c
l:return
k:Fn25450(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
j:return
i:Fn25449(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
h:Fn25449(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return
g:return
f:return
e:Fn25447(m,l0,l1)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
m:return
p:Fn25454(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
o:Fn25454(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
n:Fn25453(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
}
func Fn25507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,d,f,e,g,h,i,c int32
switch l3+533{case 0:goto e
case 1,2,28:goto f
case 3,4,5,6,7,8,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27:goto g
case 9:goto h
case 10:goto i
case 11:goto j
case 23:a=5
goto a
default:}
if l3== -107{goto k
}
g:a=2
a:d=Fn25485(m,l0,l1,a,1)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
if d!=0{c=d
goto c
}
if l2==0{goto d
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+1236))
if e==0{goto d
}
g= *(*int32)(unsafe.Add(b,uint32(l0)+1352))
h=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l3,g)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{c= -902
goto c
}
d:c=0
c:return c
k:a=8
goto a
f:a=1
goto a
e:a=7
goto a
h:a=3
goto a
j:a=6
goto a
i:a=9
goto a
b:return 0
}
func Fn25572(m*base.Module,l0 int32)int32{a:=m.M
var b,c,f,e,d int32
b= *_i32(a,uint32(l0)+88)
if b&32==0{d= -1
goto a
}
c= *_i32(a,uint32(l0)+84)
if uint32(c-100)<=99{goto f
}
*_i32(a,uint32(l0)+88)=b& -16385
if b&256!=0{goto b
}
if c==304{goto b
}
f=b&128
if f!=0{goto c
}
if c!=204{goto c
}
b: *_i64(a,uint32(l0)+8)=0
d:d=0
a:return d
f: *_i32(a,uint32(l0)+84)= -1
*_i64(a,uint32(l0)+8)= -1
*_i32(a,uint32(l0)+88)=b&1920|16384
goto d
c:if b&1024==0{goto g
}
e: *_i64(a,uint32(l0)+8)= -1
goto d
g:e=0
if f==e{d=e
goto a
}
if 99<uint32(c-200){d=e
goto a
}
goto e
goto e
}
func Fn25590(m*base.Module,l0 int32)int32{a:=m.M
var ar,i,S,l,n,T,u,as,v,U,w,x,at,V,au,W int32
var j,y,av,aw,ax,b,z,ay,az,aA,aB,X,c,A,Y,Z int32
var B,aa,C,ab,ac,D,ad,E,ae,F,G,af,H,ag,ah,d int32
var e,g,k,aC,I,o,p,J,ai,K,aj,ak,L,q,r,N int32
var al,am,an,O,s,P,ao,Q,ap,aq,R,f,h,aD,aE,aF int32
var aG,aH,aI,aJ,aK,t int32
_=aH
ar=m.G0
i=ar-112
m.G0=i
S= *_i32(a,uint32(l0)+48)
if S!=0{b=S
goto f
}
l=9268233
n=0
Fn37763(m)
a=m.M
T=Fn37989(m,l,61)
a=m.M
if l==T{goto i
}
u=T-l
as=int32(*_u8(a,uint32(u)+uint32(_consts[146])))
if as!=0{j=n
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[147]))
if v==0{j=n
goto c
}
U= *_i32(a,uint32(v))
if U==0{j=n
goto c
}
w=U
x=v+4
j:at=Fn38000(m,l,w,u)
a=m.M
if at==0{goto k
}
l:W= *_i32(a,uint32(x))
if W!=0{w=W
x=x+4
goto j
}
j=n
c:y=j
m:if y!=0{b=y
goto f
}
av= *_i32(a,uint32(l0))
aw=Fn25714(m,av,-39,8955283)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
t=aw
e:m.G0=i+112
return t
f:z=Fn14016(m,3,6,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l0)+4)=z
if z<0{goto n
}
X=3
*_u16(a,uint32(i))=uint16(X)
c=i|2
A=108
if(c^b)&X!=0{goto o
}
if b&3==0{goto p
}
Y=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(Y)
if Y==0{goto q
}
Z=1
B=c+Z
aa=107
C=b+Z
if C&3==0{goto r
}
ab=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(ab)
if ab==0{f=aa
h=B
goto a
}
ac=2
D=c+ac
ad=106
E=b+ac
if E&3==0{goto s
}
ae=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(ae)
if ae==0{f=ad
h=D
goto a
}
F=3
G=c+F
af=105
H=b+F
if H&F==0{goto t
}
ag=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(ag)
if ag==0{f=af
h=G
goto a
}
ah=4
d=104
e=c+ah
g=b+ah
k=1
d:if k==0{R=e
goto g
}
aC=int32(*_u8(a,uint32(g)))
if aC==0{goto u
}
if uint32(d)<4{q=d
r=e
N=g
goto h
}
I=d
o=e
p=g
v:J= *_i32(a,uint32(p))
ai= -2139062144
if(16843008-J|J)&ai!=ai{al=I
am=o
an=p
goto w
}
*_i32(a,uint32(o))=J
K=4
aj=o+K
ak=p+K
L=I-K
if 3<uint32(L){I=L
o=aj
p=ak
goto v
}
q=L
r=aj
N=ak
h:if q==0{R=r
goto g
}
al=q
am=r
an=N
w:O=al
s=am
P=an
x:ao=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(s))=uint8(ao)
if ao==0{goto y
}
Q=1
ap=s+Q
aq=O-Q
if aq!=0{O=aq
s=ap
P=P+Q
goto x
}
R=ap
g:f=0
h=R
a:if f!=0{goto z
}
A:aD=0
*_u8(a,uint32(i)+109)=uint8(aD)
aE=Fn14018(m,z,i,112)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{t=0
goto e
}
aG= *_i32(a,uint32(l0)+4)
aH=Fn14042(m,aG)
a=m.M
aI= *_i32(a,uint32(l0))
aJ=Fn25714(m,aI,-42,8493966)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
t=aJ
goto e
i:y=0
goto m
B:j=V+1
goto c
k:V=w+u
au=int32(*_u8(a,uint32(V)))
if au==61{goto B
}
goto l
b:return 0
n:az= *_i32(a,uint32(l0))
aA=Fn25714(m,az,-45,8512073)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
t=aA
goto e
o:q=A
r=c
N=b
goto h
p:d=A
e=c
g=b
k=1
goto d
q:f=A
h=c
goto a
r:d=aa
e=B
g=C
k=1
goto d
s:d=ad
e=D
g=E
k=1
goto d
t:d=af
e=G
g=H
k=1
goto d
u:f=d
h=e
goto a
y:f=O
h=s
goto a
z:base.MemoryFill(m,h,int32(0),f)
goto A
}
func Fn25639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,j,b,i,k,c,l,n,o,e,p,q,r,s,t,u int32
var v,w,f,g,x,h int32
_,_=n,s
d=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=d
if l4==d{goto b
}
i= *_i32(a,uint32(l4))
if i==0{goto b
}
Fn18570(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l4))=0
b:c=b+12
l= *(*int32)(unsafe.Add(a,_consts[148]))
if l==0{goto d
}
e: *_i32(a,uint32(c))=0
e=Fn17258(m,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e!=0{goto f
}
g:v=Fn25617(m,l0,c,9149759,l1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=v
h:if f!=0{goto i
}
g=0
j:if l4==0{h=g
goto c
}
if f!=0{h=g
goto c
}
x= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=x
h=0
c:m.G0=b+16
return h
a:return 0
d:n=28167996
o= *(*int32)(unsafe.Add(a,_consts[148]))
*(*int32)(unsafe.Add(a,_consts[148]))=o+1
goto e
f:q=Fn19137(m,e,16573,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=q
s=Fn17198(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c))
if u!=0{f=d
goto h
}
goto g
i:g= -1
goto j
}
func Fn25707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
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
j=Fn25605(m,a+12,i,64,9409957)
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
func Fn25743(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
switch l1{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
case 8:goto i
case 9:goto j
default:}
k:return
j: *_i32(a,uint32(l0)+44)=l2
goto k
i: *_i32(a,uint32(l0)+40)=l2
return
h: *_i32(a,uint32(l0)+36)=l2
return
g: *_i32(a,uint32(l0)+52)=l2
return
f: *_i32(a,uint32(l0)+48)=l2
return
e: *_i32(a,uint32(l0)+32)=l2
return
d: *_i32(a,uint32(l0)+28)=l2
return
c: *_i32(a,uint32(l0)+24)=l2
return
b: *_i32(a,uint32(l0)+20)=l2
return
a: *_i32(a,uint32(l0)+16)=l2
return
}
func Fn25777(m*base.Module,l0 int32)int32{a:=m.M
var e,h,b,i,j,c,k,l,f,n,o,g,p,q,r,s int32
var d,t int32
e= *_i32(a,uint32(l0)+584)
h= *_i32(a,uint32(l0)+64)
if e!=h{goto b
}
c:return 1
b:b= *_i32(a,uint32(l0)+100)
i= *_i32(a,uint32(l0)+36)
j= *_i32(a,uint32(l0)+28)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,i,e+542)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+100)=c
if c==0{goto d
}
l= *_i32(a,uint32(l0)+584)
f=0
*_u8(a,uint32(c+l-2))=uint8(f)
n= *_i32(a,uint32(l0)+100)
o= *_i32(a,uint32(l0)+584)
*_u8(a,uint32(n+o-1))=uint8(f)
if b!=0{goto e
}
f:d= *_i32(a,uint32(l0)+584)
*_i32(a,uint32(l0)+64)=d
*_i32(a,uint32(l0)+68)=d-1
t= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+104)=d+t
goto c
a:return 0
d: *_i32(a,uint32(l0)+100)=b
return 0
e:g= *_i32(a,uint32(l0)+52)
if g!=0{goto g
}
h:q= *_i32(a,uint32(l0)+36)
r= *_i32(a,uint32(l0)+32)
m.T0[r].(func(*base.Module,int32,int32))(m,q,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:p= *_i32(a,uint32(l0)+100)
base.MemoryCopy(m,p,b,g)
goto h
}
func Fn25810(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,K,b,L,u,N,O,c,i,P,Q,R,v,f,o int32
var w,j,S,T,x,U,V,g,p,y,k,W,X,z,Y,Z int32
var h,A,l,aa,ab,B,ac,C,ad,e,q,ae,af,d,r,D int32
var s,E,F,t,n,ag,G,ah,H,ai,aj,ak,al,am,an int32
I=m.G0
J=m.G4
if I-J<65536{goto i
}
K=m.G0
b=K-224
m.G0=b
L= *_i32(a,uint32(l0)+216)
u=L&32768
N=int32(*_u8(a,uint32(l0)+222))
if N&16!=0{goto j
}
if u!=0{goto k
}
d:Fn25806(m,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
l:Fn25812(m,l0,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+224
return
m:Fn25809(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
j:if u==0{goto e
}
O= *_i32(a,uint32(l0)+388)
if O==0{goto e
}
c= *_i32(a,uint32(l0)+388)
i=int32(uint32(c)>>24)
if base.B2i32(4294967238<=uint32(i-123))&base.B2i32(5<uint32(i-91))==0{goto n
}
v=i
f=1
o: *_u8(a,uint32(b))=uint8(v)
o=int32(uint32(c)>>16)
w=o&255
if uint32(w-123)<4294967238{goto f
}
if uint32(w-91)<6{goto f
}
*_u8(a,uint32(b+f))=uint8(o)
g=f+1
p:p=int32(uint32(c)>>8)
y=p&255
if uint32(y-123)<4294967238{goto g
}
if uint32(y-91)<6{goto g
}
*_u8(a,uint32(b+g))=uint8(p)
h=g+1
q:A=c&255
if uint32(A-123)<4294967238{goto h
}
if uint32(A-91)<6{goto h
}
*_u8(a,uint32(b+h))=uint8(c)
e=h+1
r:q=e+b
if l1==0{goto s
}
af=8250
*_u16(a,uint32(q))=uint16(af)
d= -195
t:r=d+l1
D=int32(*_u8(a,uint32(r+195)))
if D==0{goto u
}
s=d+q
*_u8(a,uint32(s+197))=uint8(D)
E=int32(*_u8(a,uint32(r+196)))
if E==0{goto v
}
*_u8(a,uint32(s+198))=uint8(E)
F=int32(*_u8(a,uint32(r+197)))
if F==0{goto w
}
*_u8(a,uint32(s+199))=uint8(F)
t=d+3
if t!=0{d=t
goto t
}
n=t+e+197
c:ag=0
*_u8(a,uint32(n+b))=uint8(ag)
x:G= *_i32(a,uint32(l0)+180)
if G==0{goto m
}
m.T0[G].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
e:H= *_i32(a,uint32(l0)+180)
if H!=0{goto y
}
Fn25809(m,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
n:P=93
*_u8(a,uint32(b+3))=uint8(P)
Q=int32(*_u8(a,uint32(i&15)+uint32(_consts[149])))
*_u8(a,uint32(b+2))=uint8(Q)
R=int32(*_u8(a,uint32(int32(uint32(c)>>28))+uint32(_consts[149])))
*_u8(a,uint32(b+1))=uint8(R)
v=91
f=4
goto o
f:j=b+f
S=91
*_u8(a,uint32(j))=uint8(S)
T=93
*_u8(a,uint32(j+3))=uint8(T)
x=15
U=int32(*_u8(a,uint32(o&x)+uint32(_consts[149])))
*_u8(a,uint32(j+2))=uint8(U)
V=int32(*_u8(a,uint32(int32(uint32(c)>>20)&x)+uint32(_consts[149])))
*_u8(a,uint32(j+1))=uint8(V)
g=f+4
goto p
g:k=b+g
W=91
*_u8(a,uint32(k))=uint8(W)
X=93
*_u8(a,uint32(k+3))=uint8(X)
z=15
Y=int32(*_u8(a,uint32(p&z)+uint32(_consts[149])))
*_u8(a,uint32(k+2))=uint8(Y)
Z=int32(*_u8(a,uint32(int32(uint32(c)>>12)&z)+uint32(_consts[149])))
*_u8(a,uint32(k+1))=uint8(Z)
h=g+4
goto q
h:l=b+h
aa=91
*_u8(a,uint32(l))=uint8(aa)
ab=93
*_u8(a,uint32(l+3))=uint8(ab)
B=15
ac=int32(*_u8(a,uint32(c&B)+uint32(_consts[149])))
*_u8(a,uint32(l+2))=uint8(ac)
C=4
ad=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(C)%32))&B)+uint32(_consts[149])))
*_u8(a,uint32(l+1))=uint8(ad)
e=h+C
goto r
s:ae=0
*_u8(a,uint32(q))=uint8(ae)
goto x
u:n=d+e+197
goto c
w:n=d+e+199
goto c
v:n=d+e+198
goto c
a:return
y:m.T0[H].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
k:ak= *_i32(a,uint32(l0)+388)
if ak!=0{goto l
}
goto d
goto d
}
func Fn25818(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,d,e,f,j,k,l,c,n int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0!=0{goto d
}
e:c=0
a:n=m.G0
m.G0=n+32
return c
c:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l0)+164)=16655
c=b
goto a
g:Fn25806(m,l0,9040562)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+168)
if b==0{goto h
}
d= *_i32(a,uint32(l0)+172)
if d==0{goto i
}
e=d
j:if e==164{goto f
}
f= *_i32(a,uint32(l0)+180)
if f!=0{goto k
}
Fn25809(m,9071803)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l:goto e
h: *_i32(a,uint32(l0)+172)=0
*_i32(a,uint32(l0)+168)=l0
*_i32(a,uint32(l0)+164)=16655
c=l0
goto a
i:if l0!=b{goto g
}
e=164
goto j
k:m.T0[f].(func(*base.Module,int32,int32))(m,l0,9071803)
a=m.M
j=m.ExcPending
if j==0{goto l
}
b:return 0
}
func Fn26232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){j:=m.M
var c,d,e,f,b,l,g,h,i,a,k,n,o int32
c=l4
d=l0
e=0
for{if l3!=e{f=c
b=0
for{if b==l2<<1{break
}
l=int32(*(*uint16)(unsafe.Add(j,uint32(b+d))))
f=f+l
b=b+2
continue
break
}
c=f
d=d- -64
e=e+1
continue
}
break
break
}
g=l0
h=l1
i=0
for{if l3!=i{a=0
for{if a==l2<<1{break
}
n=int32(*(*uint16)(unsafe.Add(j,uint32(g+a))))
o=n-c>>(uint(l5)%32)
*(*uint16)(unsafe.Add(j,uint32(h+a)))=uint16(o)
a=a+2
continue
break
}
k= -64
g=g-k
h=h-k
i=i+1
continue
}
break
break
}
return
}
func Fn26387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){k:=m.M
var b,c,d,l,e,f,g,n,h,o,i,j,a int32
b=l4
c=0
d=l2
for{if d!=0{l=int32(*(*uint16)(unsafe.Add(k,uint32(b))))
b=b+2
c=c+l
d=d-1
continue
}
break
break
}
e=l5
f=c
g=l3
for{if g!=0{n=int32(*(*uint16)(unsafe.Add(k,uint32(e))))
e=e+2
f=f+n
g=g-1
continue
}
break
break
}
h=1
o=int32(uint32(int32(uint32(f+int32(uint32(l2+l3)>>(uint(h)%32)))>>(uint(l6)%32))*l7)>>17)
i=l0
j=0
for{if l3==j{break
}
a=0
for{if base.B2i32(a==l2<<(uint(h)%32))==0{*(*uint16)(unsafe.Add(k,uint32(i+a)))=uint16(o)
a=a+2
continue
}
break
break
}
i=i+l1<<(uint(h)%32)
j=j+1
continue
break
}
return
}
func Fn26820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var q,r,s,t,c,u,v,w,f,x,b,ak,g,al,y,am int32
var an,h,d,z,i,A,B,C,D,E,F,j,G,H,I,J int32
var K,L,N,O,P,Q,R,k,S,e,T,U,V,l,W,ao int32
var X,Y,Z,aa,n,ab,ap,ac,ad,ae,af,o,ag,aq,ah,ai int32
var p,aj,ar int32
if l0==0{goto a
}
if l2!=0{q=int32(*_u8(a,uint32(l8)))
r=int32(*_u8(a,uint32(l7)))
s=int32(*_u8(a,uint32(l6)))
t=int32(*_u8(a,uint32(l4)))
c=1
u=t<<(uint(c)%32)
v=int32(*_u8(a,uint32(l5)))
w=4
f=v<<(uint(c)%32)+w
x=int32(*_u8(a,uint32(l3)))
b=3
ak=int32(uint32(s+(u+(f+x*b)))>>(uint(b)%32))
*_u8(a,uint32(l4))=uint8(ak)
g=s<<(uint(c)%32)
al=int32(uint32(r+(g+(x+f+u)))>>(uint(b)%32))
*_u8(a,uint32(l5))=uint8(al)
y=r<<(uint(c)%32)
am=int32(uint32(q+(y+(f+t+g)))>>(uint(b)%32))
*_u8(a,uint32(l6))=uint8(am)
an=int32(uint32(v+g+y+q*b+w)>>(uint(b)%32))
*_u8(a,uint32(l7))=uint8(an)
return
}
a:h= -128
d=127
z=int32(*_u8(a,uint32(l6)))
i=128
A=base.I32_extend8_s(z^i)
B=int32(*_u8(a,uint32(l4)))
C=base.I32_extend8_s(B^i)
D=int32(*_u8(a,uint32(l7)))
E=base.I32_extend8_s(D^i)
F=C-E
if d<=F{goto b
}
j=F
c:if j<= -128{goto d
}
G=j
e:H=int32(*_u8(a,uint32(l5)))
I=B-H
J=31
K=I>>(uint(J)%32)
L=D-z
N=L>>(uint(J)%32)
O=base.B2i32(uint32(I^K-K)<=uint32(l1))&base.B2i32(uint32(L^N-N)<=uint32(l1))
if O!=0{goto f
}
P=G
g:Q=base.I32_extend8_s(H^128)
R=P+(A-Q)*3
if R<= -128{goto h
}
k=R
i:if 127<=k{goto j
}
S=k
k:e=l0&S
if 123<=e{goto l
}
T=e
m:U=base.I32_extend8_s(T+4)>>3
V=A-U
if 127<=V{goto n
}
l=V
o:if l<= -128{goto p
}
W=l
q:ao=W^128
*_u8(a,uint32(l6))=uint8(ao)
X=124
if X<=e{goto r
}
Y=e
s:Z=3
aa=Q+base.I32_extend8_s(Y+Z)>>(uint(Z)%32)
if 127<=aa{goto t
}
n=aa
u:if n<= -128{goto v
}
ab=n
w:ap=ab^128
*_u8(a,uint32(l5))=uint8(ap)
ac=1
if O!=0{goto x
}
ad=0
y:ae=base.I32_extend8_s(ad)
af=E-ae
if 127<=af{goto z
}
o=af
A:if o<= -128{goto B
}
ag=o
C:aq=ag^128
*_u8(a,uint32(l7))=uint8(aq)
ah=127
ai=ae+C
if ah<=ai{goto D
}
p=ai
E:if p<= -128{goto F
}
aj=p
G:ar=aj^128
*_u8(a,uint32(l4))=uint8(ar)
return
b:j=d
goto c
d:G=h
goto e
f:P=0
goto g
h:k=h
goto i
j:S=d
goto k
l:T=123
goto m
n:l=d
goto o
p:W=h
goto q
r:Y=X
goto s
t:n=127
goto u
v:ab= -128
goto w
x:ad=int32(uint32(U+ac)>>(uint(ac)%32))
goto y
z:o=127
goto A
B:ag= -128
goto C
D:p=ah
goto E
F:aj= -128
goto G
}
func Fn26848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var i,j,k,l,d,n,o,p,f,q,c,N,g,O,r,P int32
var Q,s,t,b,u,v,w,R,x,y,z,A,B,C,D,E int32
var F,G,H,I,e,S,J,T,U,K,V,W,X,Y,L,h int32
var Z,aa,ab,ac int32
if l0==0{goto a
}
if l2!=0{i=int32(*_u16(a,uint32(l8)))
j=int32(*_u16(a,uint32(l7)))
k=int32(*_u16(a,uint32(l6)))
l=int32(*_u16(a,uint32(l4)))
d=1
n=l<<(uint(d)%32)
o=int32(*_u16(a,uint32(l5)))
p=4
f=o<<(uint(d)%32)+p
q=int32(*_u16(a,uint32(l3)))
c=3
N=int32(uint32(k+(n+(f+q*c)))>>(uint(c)%32))
*_u16(a,uint32(l4))=uint16(N)
g=k<<(uint(d)%32)
O=int32(uint32(j+(g+(q+f+n)))>>(uint(c)%32))
*_u16(a,uint32(l5))=uint16(O)
r=j<<(uint(d)%32)
P=int32(uint32(i+(r+(l+f+g)))>>(uint(c)%32))
*_u16(a,uint32(l6))=uint16(P)
Q=int32(uint32(g+o+r+i*c+p)>>(uint(c)%32))
*_u16(a,uint32(l7))=uint16(Q)
return
}
a:s=int32(*_u16(a,uint32(l4)))
t=l9-8
b=int32(128)<<(uint(t)%32)
u=base.I32_extend16_s(s-b)
v=int32(*_u16(a,uint32(l7)))
w=base.I32_extend16_s(v-b)
R=Fn26837(m,u-w,l9)
a=m.M
x=base.I32_extend16_s(l1<<(uint(t)%32))
y=int32(*_u16(a,uint32(l5)))
z=s-y
A=31
B=z>>(uint(A)%32)
C=int32(*_u16(a,uint32(l6)))
D=v-C
E=D>>(uint(A)%32)
F=base.B2i32(z^B-B<=x)&base.B2i32(D^E-E<=x)
if F!=0{goto b
}
G=R
c:H=base.I32_extend16_s(C-b)
I=base.I32_extend16_s(y-b)
e=3
S=Fn26837(m,G+(H-I)*e,l9)
a=m.M
J=S&l0
T=Fn26837(m,J+4,l9)
a=m.M
U=Fn26837(m,J+e,l9)
a=m.M
K=T>>(uint(e)%32)
V=Fn26837(m,H-K,l9)
a=m.M
W=int32(int64(V)+int64(b))
*_u16(a,uint32(l6))=uint16(W)
X=Fn26837(m,U>>(uint(e)%32)+I,l9)
a=m.M
Y=int32(int64(X)+int64(b))
*_u16(a,uint32(l5))=uint16(Y)
L=1
if F!=0{goto d
}
h=0
e:Z=Fn26837(m,w-h,l9)
a=m.M
aa=int32(int64(Z)+int64(b))
*_u16(a,uint32(l7))=uint16(aa)
ab=Fn26837(m,h+u,l9)
a=m.M
ac=int32(int64(ab)+int64(b))
*_u16(a,uint32(l4))=uint16(ac)
return
b:G=0
goto c
d:h=(K+L)>>(uint(L)%32)
goto e
}
func Fn26956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ap,d,c,B,C,D,E,F,aq,G,r,b,H,I,J,K int32
var L,N,O,P,Q,R,S,s,T,ar,as,at,i,U,V,W int32
var au,av,X,Y,Z,t,e,f,h,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,g,aM,aN,aO,aP,aQ,aR int32
var l,n,u,aa,ab,ac,ad,ae,aS,j,af,ag,o,ah,aT,aU int32
var v,w,x,aV,aW,ai,aj,aX,aY,k,ak,al,p,am,aZ,a0 int32
var y,z,A,a1,an,a2,a3,ao,q int32
var a4,a5,a6,a7 int64
ap=m.G0
d=ap-304
m.G0=d
c= *_i32(a,uint32(l1))
if c==0{goto e
}
B=1
C= *_i32(a,uint32(l0)+uint32(_consts[150]))
if C==0{q=B
goto b
}
D= *_i32(a,uint32(C)+16)
E= *_i32(a,uint32(D))
F= *_i32(a,uint32(E)+uint32(_consts[151]))
if F==0{goto f
}
aq= *_i32(a,uint32(E+F<<2)+uint32(_consts[152]))
base.MemoryCopy(m,d+156,aq+1228,int32(148))
G=0
g:if G!=0{q=B
goto b
}
r=8
b=d+r
H= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=H
I= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=I
J= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=J
K= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=K
L= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=L
a4= *_i64(a,uint32(c)+48)
N= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=N
O= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=O
P= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(N+P)>>(uint(P)%32))
Q= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(O+Q)>>(uint(Q)%32))
R= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(K+R)>>(uint(R)%32))
*_i64(a,uint32(b)+128)=a4
S= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(L+S)>>(uint(S)%32))
s= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=s
T= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=T
ar= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=ar
a5= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=a5
a6= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=a6
as= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(as)
at=int32(*_u8(a,uint32(c)+1))
if at&r==0{goto h
}
i=1
*_i32(a,uint32(b)+48)=int32(uint32(J)>>(uint(i)%32))
*_i32(a,uint32(b)+44)=int32(uint32(I)>>(uint(i)%32))
*_i32(a,uint32(b)+40)=int32(uint32(H)>>(uint(i)%32))
*_i32(a,uint32(b)+36)=T>>(uint(i)%32)
U=s>>(uint(i)%32)
*_i32(a,uint32(b)+32)=U
V=U
W=r
i: *_i32(a,uint32(b)+140)=W
a7= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=a7
au= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=au
av= *_i32(a,uint32(c)+28)
X=base.I32_div_s(V-(av+31)&-32,int32(2))
Y=0
if Y<X{goto j
}
Z=Y
k: *_i32(a,uint32(b)+84)=Z
t= *_i32(a,uint32(D))
e=d+156
f=d+8
h=0
aw= *_i32(a,uint32(e)+8)
ax= *_i32(a,uint32(f)+8)
if aw!=ax{g=h
goto a
}
ay= *_i32(a,uint32(e))
az= *_i32(a,uint32(f))
if ay!=az{g=h
goto a
}
aA= *_i32(a,uint32(e)+12)
aB= *_i32(a,uint32(f)+12)
if aA!=aB{g=h
goto a
}
aC= *_i32(a,uint32(e)+4)
aD= *_i32(a,uint32(f)+4)
if aC!=aD{g=h
goto a
}
aE= *_i32(a,uint32(e)+32)
aF= *_i32(a,uint32(f)+32)
if aE!=aF{g=h
goto a
}
aG= *_i32(a,uint32(e)+36)
aH= *_i32(a,uint32(f)+36)
if aG!=aH{g=h
goto a
}
aI= *_i32(a,uint32(e)+84)
aJ= *_i32(a,uint32(f)+84)
if aI!=aJ{g=h
goto a
}
aK= *_i32(a,uint32(f)+140)
aL= *_i32(a,uint32(e)+140)
g=int32(uint32(aK^aL^-1)>>3)&1
a:if g==0{goto l
}
aQ= *_i32(a,uint32(t)+uint32(_consts[153]))
aR=int32(*_u8(a,uint32(aQ)+77))
if aR!=0{goto m
}
l=3
n:n=0
if n<l{goto o
}
u=n
p:aa=d+40
ab=d+188
ac=d+164
ad=d+48
ae=d+196
aS=int32(*_u8(a,uint32(e)+140))
if aS&8!=0{goto q
}
k=n
r:if k==u{goto c
}
ak=0
al=2
p=base.B2i32(k!=ak)<<(uint(al)%32)
am=k<<(uint(al)%32)
aZ= *_i32(a,uint32(ad+am))
a0= *_i32(a,uint32(am+ae))
y=aZ
z=a0
A=ak
s:a1= *_i32(a,uint32(p+ac))
if a1<=A{goto t
}
an= *_i32(a,uint32(e+p))
if an!=0{goto u
}
v:a2= *_i32(a,uint32(aa+p))
a3= *_i32(a,uint32(p+ab))
y=y+a2
z=z+a3
A=A+1
goto s
b:m.G0=d+304
return q
e:q=8
goto b
f:G= -1
goto g
h:V=s
W=0
goto i
j:Z=X
goto k
d:q=ao
goto b
l:aM= *_i32(a,uint32(t)+uint32(_consts[154]))
Fn26096(m,aM,1,8565110)
a=m.M
aN=m.ExcPending
if aN==0{aO= *_i32(a,uint32(t)+uint32(_consts[154]))
aP= *_i32(a,uint32(aO))
ao=aP
goto d
}
return 0
m:l=1
goto n
w:ao=0
goto d
o:u=l
goto p
c:Fn26132(m,f,l)
a=m.M
goto w
q:j=n
x:if j==u{goto c
}
af=0
ag=2
o=base.B2i32(j!=af)<<(uint(ag)%32)
ah=j<<(uint(ag)%32)
aT= *_i32(a,uint32(ad+ah))
aU= *_i32(a,uint32(ah+ae))
v=aT
w=aU
x=af
y:aV= *_i32(a,uint32(o+ac))
if aV<=x{goto z
}
aW= *_i32(a,uint32(e+o))
ai=aW<<1
if ai!=0{goto A
}
B:aX= *_i32(a,uint32(aa+o))
aY= *_i32(a,uint32(o+ab))
v=v+aX
w=w+aY
x=x+1
goto y
z:j=j+1
goto x
A:aj=1
base.MemoryCopy(m,v<<(uint(aj)%32),w<<(uint(aj)%32),ai)
goto B
t:k=k+1
goto r
u:base.MemoryCopy(m,y,z,an)
goto v
}
func Fn27042(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var g,h,a,d,i,j,b,e int32
var k,o,l,f,n,p,q int64
if l2==0{}else{if l2<=0{g=0
if g<l1{h=l1
}else{h=g
}
a=l0
d=h
for{if d==0{break
}
k= -2147483648
o=int64(*(*int32)(unsafe.Add(c,uint32(a))))
l=o<<(uint(base.I64_extend_i32_u(0-l2))%64)
if l<=k{f=k
}else{f=l
}
if 2147483647<=f{n=2147483647
}else{n=f
}
*(*uint32)(unsafe.Add(c,uint32(a)))=uint32(n)
a=a+4
d=d-1
continue
break
}
}else{i=0
if i<l1{j=l1
}else{j=i
}
b=l0
e=j
for{if e==0{break
}
p=int64(*(*int32)(unsafe.Add(c,uint32(b))))
q=(int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)+p)>>(uint(base.I64_extend_i32_u(l2))%64)
*(*uint32)(unsafe.Add(c,uint32(b)))=uint32(q)
b=b+4
e=e-1
continue
break
}
}
}
return
}
func Fn27144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,s,e,j,t,f,k,u,v,l,w,n,b,o,x int32
var y,g,p,z,A,q,B,r,c,h int32
d= *_i32(a,uint32(l0)+4048)
i= *_i32(a,uint32(d))
s=int32(*_i8(a,uint32(i)+17))
e=3
j=int32(*_i8(a,uint32(i)+16))
t=int32(*_u8(a,uint32(l0)+4053))
if t==1{goto b
}
b=e
c:if 0<s{goto d
}
o=0
e:x=int32(*_u8(a,uint32(l0)+4052))
if x==1{goto f
}
c=e
g:h=o|l1<<(uint(e)%32)&8
if b==c{goto a
}
if b==3{goto h
}
if c==3{goto a
}
return h|3
b:f= *_i32(a,uint32(d-4))
k=j&255
u=int32(*_u8(a,uint32(f)+16))
if k!=u{goto i
}
j:if l1&1!=0{goto k
}
l=20
l:w=int32(*_u16(a,uint32(f+l)))
n=w
m:b=n&255
goto c
i:v=int32(*_u8(a,uint32(f)+17))
if v!=k{n=3
goto m
}
goto j
k:l=22
goto l
d:o=4
goto e
f:y= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(d-y<<2))
p=j&255
z=int32(*_u8(a,uint32(g)+16))
if p!=z{goto n
}
o:if l1&1!=0{goto p
}
q=20
q:B=int32(*_u16(a,uint32(g+q)))
r=B
r:c=r&255
goto g
n:A=int32(*_u8(a,uint32(g)+17))
if A!=p{r=3
goto r
}
goto o
p:q=22
goto q
a:return h+b
h:return h+c
}
func Fn27472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,f,o,p,g,h,q,r,s,t,u,i,T,c,v,j int32
var w,x,d,y,k,l,z,A,n,B,C,U int32
var D,e,E,F,G,H,b,I,J,K,L,N,O,P,Q,R int64
if l1<=0{goto b
}
S=int32(*_u16(a,uint32(l2+l1<<1-2)))
f=S
c:o=1
p=l3-o
g=int32(*_u16(a,uint32(l0)+24))
h=int32(uint32(g)>>8)
q=int32(*_u16(a,uint32(l2+l1<<(uint(o)%32))))
D= *_i64(a,uint32(l0)+16)
if uint32(f)<=32767{goto d
}
i=(l1-p)<<2+g-int32(uint32(h*int32(uint32(q)>>6))>>1)
e=D
e:T= *_i32(a,uint32(l0)+28)
if T==0{goto f
}
a:return
b:f=32768
goto c
d:r=2
s=6
t=1
u=(l3-l1)<<(uint(r)%32)+int32(uint32(h*int32(uint32(f)>>(uint(s)%32)))>>(uint(t)%32))
i=(l1-p)<<(uint(r)%32)-int32(uint32(h*int32(uint32(q)>>(uint(s)%32)))>>(uint(t)%32))+u
e=D+base.I64_extend_i32_u(g-u)
goto e
f:c=15-(base.I32_clz(i)^31)
v=int32(*_i16(a,uint32(l0)+26))
j=c+v
if 40<=j{goto g
}
R=e
C=j
h: *_u16(a,uint32(l0)+26)=uint16(C)
U=i<<(uint(c)%32)
*_u16(a,uint32(l0)+24)=uint16(U)
*_i64(a,uint32(l0)+16)=R<<(uint(base.I64_extend_i32_u(c))%64)
goto a
g:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
if uint32(x)<uint32(d+8){goto i
}
l=w
j:z=3
A=(int32(uint32(j)>>(uint(z)%32))+1)&255
n=A<<(uint(z)%32)
B=v-n
E=base.I64_extend_i32_u(B+24)
F=int64(uint64(e)>>(uint(E)%64))
G=1
H=G<<(uint(base.I64_extend_i32_u(n))%64)
b=F&(H-G)
I=56
J=65280
K=40
L=16711680
N=24
O=4278190080
P=8
*_i64(a,uint32(l+d))=int64(uint64(b<<(uint(I)%64)|b&J<<(uint(K)%64)|(b&L<<(uint(N)%64)|b&O<<(uint(P)%64))|(int64(uint64(b)>>(uint(P)%64))&O|int64(uint64(b)>>(uint(N)%64))&L|(int64(uint64(b)>>(uint(K)%64))&J|int64(uint64(b)>>(uint(I)%64)))))>>(uint(base.I64_extend_i32_u(64-n))%64))
Q= -1
if F&H!=0{goto k
}
l: *_i32(a,uint32(l0)+8)=A+d
R=e&(Q<<(uint(E)%64)^Q)
C=c+B
goto h
i:y=x<<1+8
k=Fn38025(m,w,y)
a=m.M
if k!=0{*_i32(a,uint32(l0)+4)=y
*_i32(a,uint32(l0))=k
l=k
goto j
}
*_i32(a,uint32(l0)+28)= -1
goto a
k:Fn27471(m,l,d-1)
a=m.M
goto l
}
func Fn27620(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var g,c,h,d,e,i,j,k,l,a,n,f,o,p,q,t int32
var u,r,s int32
g=0
c=l1
h=g
d=l2
e=g
for{i=4
j=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
k= -32768-j
l=(k-h)&65535
if uint32(l)<=uint32(i){a=i
}else{a=l
}
if 32767<=uint32(a){n=32767
}else{n=a
}
if a!=0{f=n
}else{f=1
}
o=14-(base.I32_clz(f)^31)
p=255
q=int32(uint32(f<<(uint(o)%32)<<8+16384)>>15)
t=int32(*(*uint16)(unsafe.Add(b,uint32((int32(uint32(p-q)>>23)|q)&p<<1)+uint32(_consts[155]))))
if l2!=0{u= *(*int32)(unsafe.Add(b,uint32(d)))
r=u
}else{r=e
}
s=2
*(*int32)(unsafe.Add(b,uint32(l0+r<<(uint(s)%32))))=o<<9+t
if j!=0{c=c+s
h=k
d=d+4
e=e+1
continue
}
break
break
}
return
}
func Fn28017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){b:=m.M
var d,e,f,g,h,i,j,k,a,l,n,o,q,r,s,p int32
var c int32
d=0
e=l4<<2
f=l0
g=l2
h=l3
i=d
j=d
k=d
for{if base.B2i32(l5==i)==0{a=0
l=j
n=k
o=f
for{if base.B2i32(a==e)==0{q= *(*int32)(unsafe.Add(b,uint32(g+a)))
r= *(*int32)(unsafe.Add(b,uint32(h+a)))
s=int32(*(*uint8)(unsafe.Add(b,uint32(o))))
p=q-r*s
if p<0{c=0-int32(uint32(2048-p)>>12)
}else{c=int32(uint32(p+2048)>>12)
}
a=a+4
l=c*c+l
n=c+n
o=o+1
continue
}
break
break
}
f=f+l1
g=g+e
h=h+e
i=i+1
j=l
k=n
continue
}
break
break
}
*(*int32)(unsafe.Add(b,uint32(l6)))=j
*(*int32)(unsafe.Add(b,uint32(l7)))=k
return
}
func Fn28549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,d,q,r,e,s,t,u,v,w,f,x,g,y,h int32
var z,i,c,j,A,k,l,B,C,n int32
var o int64
_=v
p=m.G0
b=p-16
m.G0=b
d=l1<<3
q=Fn26111(m,8,d*l1)
a=m.M
*_i32(a,uint32(l0))=q
r=Fn26111(m,8,d)
a=m.M
*_i32(a,uint32(l0)+4)=r
e=Fn26111(m,8,d)
a=m.M
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+8)=e
s= *_i32(a,uint32(l0))
if s==0{goto a
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto a
}
if e!=0{goto b
}
a: *_i32(a,uint32(b))=l1
u= *(*int32)(unsafe.Add(a,_consts[156]))
v=Fn37939(m,u,9771237,b)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:g= *_i32(a,uint32(l0)+4)
if g!=0{goto f
}
g:h= *_i32(a,uint32(l0)+8)
if h!=0{goto h
}
i:o=0
*_i64(a,uint32(l0)+8)=o
*_i64(a,uint32(l0))=o
n=0
j:m.G0=b+16
return n
b:i= *_i32(a,uint32(l0)+12)
c=i<<3
j=c*i
if j!=0{goto k
}
l:k=0
l=base.B2i32(c==k)
if l==k{goto m
}
n:if l==0{goto o
}
p:n=1
goto j
c:return 0
d:x= *_i32(a,uint32(f-4))
Fn38023(m,x)
a=m.M
goto e
f:y= *_i32(a,uint32(g-4))
Fn38023(m,y)
a=m.M
goto g
h:z= *_i32(a,uint32(h-4))
Fn38023(m,z)
a=m.M
goto i
k:A= *_i32(a,uint32(l0))
base.MemoryFill(m,A,int32(0),j)
goto l
m:B= *_i32(a,uint32(l0)+8)
base.MemoryFill(m,B,int32(0),c)
goto n
o:C= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,C,int32(0),c)
goto p
}
func Fn29089(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
var h,i,j int64
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+uint32(_consts[157]))
if c!=0{base.MemoryCopy(m,b+70352,int32(25358976),int32(8512))
}else{}
d= *_i32(a,uint32(l0)+uint32(_consts[158]))
if 2147483650<=uint32(d-2147483647){base.MemoryCopy(m,b+69708,int32(25367488),int32(616))
}else{}
e= *_i32(a,uint32(l0)+uint32(_consts[159]))
if 0<e{f= *(*int32)(unsafe.Add(a,_consts[160]))
*_i32(a,uint32(b)+uint32(_consts[161]))=f
h= *(*int64)(unsafe.Add(a,_consts[162]))
*_i64(a,uint32(b)+uint32(_consts[163]))=h
i= *(*int64)(unsafe.Add(a,_consts[164]))
*_i64(a,uint32(b)+uint32(_consts[165]))=i
j= *(*int64)(unsafe.Add(a,_consts[166]))
*_i64(a,uint32(b)+uint32(_consts[167]))=j
}else{}
g= *_i32(a,uint32(l0)+uint32(_consts[168]))
if g==2{base.MemoryCopy(m,b+78864,int32(25368144),int32(1344))
}else{}
return
}
func Fn29169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,d,g,h,e,i,j,k,s,l,n,o,p,q int32
var t,r int32
f=int32(*_u8(a,uint32(l1)+uint32(_consts[169])))
c=1
b=int32(*_u8(a,uint32(l1)+uint32(_consts[170])))
d= *_i32(a,uint32(l0)+16)
g=int32(*_u8(a,uint32(l1)+uint32(_consts[171])))
h=int32(*_u8(a,uint32(l1)+uint32(_consts[172])))
if uint32(h)<uint32(g){e=g
}else{e=h
}
if base.I32_popcnt(e)==1{i=base.I32_ctz(e)
if uint32(i-3)<5{j=i-2
}else{j=0
}
k=j
}else{k=0
}
s=base.B2i32(d<=l3*b+int32(uint32(b)>>(uint(c)%32)))
l= *_i32(a,uint32(l0)+12)
n=l2*f+int32(uint32(f)>>(uint(c)%32))
if base.B2i32(s==0)&base.B2i32(n<l)!=0{r=l1
}else{if l<=n{o=25382578
}else{o=25382572
}
if d<=l3*b+int32(uint32(b)>>(uint(c)%32)){p=o
}else{p=25382572
}
if d<=l3*b+int32(uint32(b)>>(uint(c)%32)){q=p
}else{q=25382566
}
t=int32(*_u8(a,uint32(q+k)))
r=t
}
return r&255
}
func Fn29213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,l,n,f,o,p,q,b,r,c,s,t,g,d,e,h int32
var u,i,v,w,j,x int32
k= *_i32(a,uint32(l2))
l=5
*_u8(a,uint32(l0+k))=uint8(l)
n= *_i32(a,uint32(l2))
f=0
*_u8(a,uint32(l0+n+250))=uint8(f)
o= *_i32(a,uint32(l2))
p= *_i32(a,uint32(l1))
*_u8(a,uint32(l0+o+500))=uint8(p)
q= *_i32(a,uint32(l2))
b=2
*_i32(a,uint32(l0+q<<(uint(b)%32)+752))=l5
r= *_i32(a,uint32(l2))
c=1
*_u8(a,uint32(l0+r)+uint32(_consts[173]))=uint8(c)
s= *_i32(a,uint32(l2))
*_u8(a,uint32(l0+s)+uint32(_consts[174]))=uint8(c)
t= *_i32(a,uint32(l2))
g= *_i32(a,uint32(l4))
*_i32(a,uint32(l0+t<<(uint(b)%32))+uint32(_consts[175]))=g
*_i32(a,uint32(l4))=g+c
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l2))
h= *_i32(a,uint32(l0+e<<(uint(b)%32))+uint32(_consts[176]))
if f<h{if h!=1{u= *_i32(a,uint32(l3))
i=u
}else{*_i32(a,uint32(l3))=d
i=d
}
v=int32(*_u8(a,uint32(l0+e+250)))
*_i32(a,uint32(l0+e<<2)+uint32(_consts[177]))=d+v-i
}else{}
w= *_i32(a,uint32(l2))
j=1
*_i32(a,uint32(l2))=w+j
x= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=x+j
return
}
func Fn29393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,s,d,f,t,u,g,h,i,j,k,l,n,v,w,x int32
var o,p,q,r,e,c int32
b=0
s=int32(*_u8(a,uint32(l2)+26))
if s==b{c=b
goto a
}
d=int32(*_u8(a,uint32(l2)))
f= *_i32(a,uint32(l1)+uint32(_consts[178]))
if f!=0{goto c
}
t=int32(*_i8(a,uint32(l2)+16))
u=int32(*_u8(a,uint32(l0+t*36)+32))
if uint32(u)<2{goto c
}
g=int32(*_u8(a,uint32(l2)+2))
if base.B2i32(g!=15)&base.B2i32(g!=23)!=0{goto c
}
h=int32(*_u8(a,uint32(d)+uint32(_consts[179])))
i=int32(*_u8(a,uint32(d)+uint32(_consts[180])))
if uint32(h)<uint32(i){goto e
}
j=i
f:if 7<uint32(j){c=b
goto a
}
c:k=int32(*_u8(a,uint32(d)+uint32(_consts[179])))
l=int32(*_u8(a,uint32(d)+uint32(_consts[180])))
if uint32(k)<uint32(l){goto g
}
n=l
h:if base.B2i32(7<uint32(n))==0{c=b
goto a
}
v=int32(*_u8(a,uint32(l2)+2))
if uint32((v-25)&255)<244{c=b
goto a
}
w=int32(*_i8(a,uint32(l2)+17))
if 0<=w{c=b
goto a
}
if f!=0{goto b
}
if l3==0{goto b
}
x=int32(*_u8(a,uint32(l2)+25))
if x==0{goto b
}
o= *_i32(a,uint32(l1)+uint32(_consts[41]))
p=0
q= *_i32(a,uint32(o))
if q== -1{e=p
goto d
}
r= *_i32(a,uint32(o)+4)
if r== -1{e=p
goto d
}
if q!=16384{e=1
goto d
}
e=base.B2i32(r!=16384)
d:if e!=0{goto b
}
return 2
a:return c
e:j=h
goto f
g:n=k
goto h
b:c=1
goto a
}
func Fn29489(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var j,k,c,l,d,e,b,h,n,o,i,p,f,g int32
var q,r,s,t,u int64
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+uint32(_consts[181]))
if k==0{goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[182]))
if c==1{goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[183]))
if l!=0{goto d
}
a:g=base.B2i32(l1<=base.I64_extend_i32_s(l2))
b:return g
d:d= *_i32(a,uint32(l0)+uint32(_consts[184]))
if c<d{goto e
}
e=c
f:b=d
g:h=base.B2i32(b!=e)
if b==e{g=h
goto b
}
n= *_i32(a,uint32(l0)+uint32(_consts[185]))
o= *_i32(a,uint32(l0)+uint32(_consts[186]))
i=13568
p= *_i32(a,uint32(l0)+uint32(_consts[187]))
f=n+o*b*i+p*i
q= *_i64(a,uint32(f)+uint32(_consts[188]))
if 0<q{goto h
}
c:b=b+1
goto g
e:e=d
goto f
h:r= *_i64(a,uint32(f)+uint32(_consts[189]))
s= *_i64(a,uint32(f)+uint32(_consts[190]))
t=int64(*_i32(a,uint32(l0)+uint32(_consts[191])))
u=base.I64_div_s(s*t,int64(100))
if r<=base.I64_extend32_s(u){g=h
goto b
}
goto c
goto c
}
func Fn29594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var z,A,B,C,i,D,j,E,F,G,k,H,I,l,n,o int32
var p,q,r int32
var J,K,c,h,d,s float32
var b,e,f,g float64
var t,u,v,w,x,y int64
z= *_i32(a,uint32(l2))
if z==2147483647{goto a
}
if l3!=0{goto d
}
e:if l4!=0{goto f
}
g:C=int32(*_u8(a,uint32(l1)+24))
switch C-1{case 0:goto h
case 1:goto i
default:}
i=int32(*_u8(a,uint32(l1)+2))
if base.B2i32(i!=23)&base.B2i32(i!=15)!=0{goto a
}
c=float32(0)
h= *_f32(a,uint32(l0)+uint32(_consts[194]))
if base.F32_le(h,c)!=0{d=c
goto b
}
D=int32(*_u8(a,uint32(l0)+uint32(_consts[195])))
if D!=0{d=c
goto b
}
j=l0+258760
E=int32(*_i8(a,uint32(l1)+16))
F=int32(*_u8(a,uint32(j+E*36)+32))
G=Fn29617(m,l1,F)
a=m.M
if G!=0{goto j
}
k=int32(*_i8(a,uint32(l1)+17))
if k<=0{d=c
goto b
}
H=int32(*_u8(a,uint32(j+k*36)+32))
I=Fn29617(m,l1,H)
a=m.M
if I==0{d=c
goto b
}
d=base.F32_div(h,float32(100))
b:s=d
k:b=base.F64_promote_f32(s)
c:if base.F64_le(b,float64(0))!=0{goto a
}
if l2!=0{goto l
}
m:if l3!=0{goto n
}
o:if l4!=0{goto p
}
a:return
d:A= *_i32(a,uint32(l3))
if A==2147483647{goto a
}
goto e
f:B= *_i32(a,uint32(l4))
if B==2147483647{goto a
}
goto g
h:K= *_f32(a,uint32(l0)+uint32(_consts[192]))
b=base.F64_div(base.F64_promote_f32(K),float64(100))
goto c
i:J= *_f32(a,uint32(l0)+uint32(_consts[193]))
b=base.F64_div(base.F64_promote_f32(J),float64(100))
goto c
j:s=base.F32_div(h,float32(100))
goto k
l:l= *_i32(a,uint32(l2))
e=float64(0.5)
*_i32(a,uint32(l2))=l+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(l)),e))
t= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l2)+8)=t+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(t)),e))
u= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(l2)+24)=u+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(u)),e))
n= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=n+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(n)),e))
goto m
n:o= *_i32(a,uint32(l3))
f=float64(0.5)
*_i32(a,uint32(l3))=o+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(o)),f))
v= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(l3)+8)=v+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(v)),f))
w= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(l3)+24)=w+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(w)),f))
p= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=p+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(p)),f))
goto o
p:q= *_i32(a,uint32(l4))
g=float64(0.5)
*_i32(a,uint32(l4))=q+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(q)),g))
x= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(l4)+8)=x+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(x)),g))
y= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(l4)+24)=y+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i64_s(y)),g))
r= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=r+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b,base.F64_convert_i32_s(r)),g))
goto a
}
func Fn29636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,s,d,f,t,u,g,h,i,j,k,l,n,v,w,x int32
var o,p,q,r,e,c int32
b=0
s=int32(*_u8(a,uint32(l2)+26))
if s==b{c=b
goto a
}
d=int32(*_u8(a,uint32(l2)))
f= *_i32(a,uint32(l1)+uint32(_consts[178]))
if f!=0{goto c
}
t=int32(*_i8(a,uint32(l2)+16))
u=int32(*_u8(a,uint32(l0+t*36)+32))
if uint32(u)<2{goto c
}
g=int32(*_u8(a,uint32(l2)+2))
if base.B2i32(g!=15)&base.B2i32(g!=23)!=0{goto c
}
h=int32(*_u8(a,uint32(d)+uint32(_consts[196])))
i=int32(*_u8(a,uint32(d)+uint32(_consts[197])))
if uint32(h)<uint32(i){goto e
}
j=i
f:if 7<uint32(j){c=b
goto a
}
c:k=int32(*_u8(a,uint32(d)+uint32(_consts[196])))
l=int32(*_u8(a,uint32(d)+uint32(_consts[197])))
if uint32(k)<uint32(l){goto g
}
n=l
h:if base.B2i32(7<uint32(n))==0{c=b
goto a
}
v=int32(*_u8(a,uint32(l2)+2))
if uint32((v-25)&255)<244{c=b
goto a
}
w=int32(*_i8(a,uint32(l2)+17))
if 0<=w{c=b
goto a
}
if f!=0{goto b
}
if l3==0{goto b
}
x=int32(*_u8(a,uint32(l2)+25))
if x==0{goto b
}
o= *_i32(a,uint32(l1)+uint32(_consts[41]))
p=0
q= *_i32(a,uint32(o))
if q== -1{e=p
goto d
}
r= *_i32(a,uint32(o)+4)
if r== -1{e=p
goto d
}
if q!=16384{e=1
goto d
}
e=base.B2i32(r!=16384)
d:if e!=0{goto b
}
return 2
a:return c
e:j=h
goto f
g:n=k
goto h
b:c=1
goto a
}
func Fn29771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,j,k,l,d,e,n,f,g,p,o,q,h,c,i,r int32
b=0
base.MemoryFill(m,l4,b,int32(1024))
if b<l2{j=l2
}else{j=b
}
k=0
if k<l3{l=l3
}else{l=k
}
d=l0
e=b
for{if e==j{break
}
f=l
g=d
for{if f!=0{p=int32(*_u8(a,uint32(g)))
o=l4+p<<2
q= *_i32(a,uint32(o))
h=1
*_i32(a,uint32(o))=q+h
f=f-h
g=g+h
continue
}
break
break
}
d=d+l1
e=e+1
continue
break
}
n=0
c=n
i=n
for{if base.B2i32(c==1024)==0{r= *_i32(a,uint32(c+l4))
c=c+4
i=i+base.B2i32(r!=0)
continue
}
break
break
}
*_i32(a,uint32(l5))=i
return
}
func Fn29779(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f int32
var c,g,e,d int64
b= *_i32(a,uint32(l1))
if b==2147483647{goto a
}
c= *_i64(a,uint32(l1)+8)
if c==9223372036854775807{goto a
}
g= *_i64(a,uint32(l1)+16)
if g==9223372036854775807{goto a
}
if 0<=b{goto b
}
e=c<<7-(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(0-b)+256)>>9
c: *_i64(a,uint32(l1)+16)=e
return
a:f=0
*_u8(a,uint32(l1)+32)=uint8(f)
d=9223372036854775807
*_i64(a,uint32(l1)+24)=d
*_i64(a,uint32(l1)+16)=d
*_i64(a,uint32(l1)+8)=d
*_i64(a,uint32(l1))=2147483647
return
b:e=c<<7+(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(b)+256)>>9
goto c
}
func Fn29818(m*base.Module,l0 int32){a:=m.M
var j,q,b,k,r,f,c,l,s,n,g,t,h,u,i,v int32
var w,d,o,x,p,y,e,z int32
j=0
q= *_i32(a,uint32(l0)+160)
Fn38023(m,q)
a=m.M
b=l0+172
if b==j{}else{k= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(b))
Fn38023(m,r)
a=m.M
f=0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b))=f
if k==f{}else{c=k
for{l= *_i32(a,uint32(c)+8)
s= *_i32(a,uint32(c))
Fn38023(m,s)
a=m.M
Fn38023(m,c)
a=m.M
if l!=0{c=l
continue
}
break
break
}
}
}
n= *_i32(a,uint32(l0)+168)
if n!=0{Fn38023(m,n)
a=m.M
}else{}
g=l0+124
if g!=0{t= *_i32(a,uint32(g))
Fn38023(m,t)
a=m.M
*_i32(a,uint32(g))=0
}else{}
h=l0+136
if h!=0{u= *_i32(a,uint32(h))
Fn38023(m,u)
a=m.M
*_i32(a,uint32(h))=0
}else{}
i=0
base.MemoryFill(m,l0+120,i,int32(72))
v= *_i32(a,uint32(l0)+16)
Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+16)=i
w= *_i32(a,uint32(l0)+192)
if i<w{d=l0+212
o=j
for{x= *_i32(a,uint32(d))
Fn38023(m,x)
a=m.M
*_i32(a,uint32(d))=0
p=o+1
y= *_i32(a,uint32(l0)+192)
if p<y{d=d+20
o=p
continue
}
break
break
}
}else{}
e=0
*_i32(a,uint32(l0)+276)=e
*_i32(a,uint32(l0)+192)=e
z= *_i32(a,uint32(l0)+280)
Fn38023(m,z)
a=m.M
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l0)+280)=e
return
}
func Fn29835(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,aP,aQ,aR,aS,D,h,aT,f,E,F,e,g,G,q,r int32
var H,I,J,K,L,N,O,s,t,P,Q,n,R,S,T,U int32
var V,W,X,Y,Z,i,u,aa,ab,j,ac,b,c,ad,v,w int32
var ae,af,ag,ah,ai,aj,ak,x,y,al,am,o,an,ao,ap,aq int32
var ar,as,at,au,av,k,aw,l,ax,z,A,ay,az,aA,aB,aC int32
var aD,aE,B,C,aF,aG,p,aH,aI,aJ,aK,aL,aM,aN,aO,aU int32
d= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(d)+24)
aQ= *_i32(a,uint32(d)+40)
aR= *_i32(a,uint32(d)+20)
aS= *_i32(a,uint32(d)+36)
D= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+32)
aT= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(d)+32)
E= *_i32(a,uint32(l0)+8)
F=aT+f*E
e= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
if g<=0{}else{G=g&3
if G==0{L=D
N=F
O=g
}else{q=D
r=F
H=G
for{if e!=0{base.MemoryCopy(m,r,q,e)
}else{}
I=r+f
J=q+h
K=H-1
if K!=0{q=J
r=I
H=K
continue
}
break
break
}
L=J
N=I
O=g& -4
}
if uint32(g)<4{}else{s=L
t=N
P=O+4
for{Q=0
n=base.B2i32(e==Q)
if n==Q{base.MemoryCopy(m,t,s,e)
}else{}
R=s+h
S=t+f
if n==0{base.MemoryCopy(m,S,R,e)
}else{}
T=R+h
U=S+f
if n==0{base.MemoryCopy(m,U,T,e)
}else{}
V=T+h
W=U+f
if n==0{base.MemoryCopy(m,W,V,e)
}else{}
X=4
Y=P-X
if X<Y{s=V+h
t=W+f
P=Y
continue
}
break
break
}
}
}
Z= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+36)
u=1
aa=E>>(uint(u)%32)
ab=aR+aS*aa
j= *_i32(a,uint32(d)+36)
ac=2
b=base.I32_div_s(e+u,ac)
c=base.I32_div_s(g+u,ac)
if c<=0{}else{ad=c&3
if ad==0{ai=Z
aj=ab
ak=c
}else{v=Z
w=ab
ae=ad
for{if b!=0{base.MemoryCopy(m,w,v,b)
}else{}
af=w+j
ag=v+i
ah=ae-1
if ah!=0{v=ag
w=af
ae=ah
continue
}
break
break
}
ai=ag
aj=af
ak=c& -4
}
if uint32(c)<4{}else{x=ai
y=aj
al=ak+4
for{am=0
o=base.B2i32(b==am)
if o==am{base.MemoryCopy(m,y,x,b)
}else{}
an=x+i
ao=y+j
if o==0{base.MemoryCopy(m,ao,an,b)
}else{}
ap=an+i
aq=ao+j
if o==0{base.MemoryCopy(m,aq,ap,b)
}else{}
ar=ap+i
as=aq+j
if o==0{base.MemoryCopy(m,as,ar,b)
}else{}
at=4
au=al-at
if at<au{x=ar+i
y=as+j
al=au
continue
}
break
break
}
}
}
av= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+36)
aw=aP+aa*aQ
l= *_i32(a,uint32(d)+40)
if c<=0{}else{ax=c&3
if ax==0{aC=av
aD=aw
aE=c
}else{z=av
A=aw
ay=ax
for{if b!=0{base.MemoryCopy(m,A,z,b)
}else{}
az=A+l
aA=z+k
aB=ay-1
if aB!=0{z=aA
A=az
ay=aB
continue
}
break
break
}
aC=aA
aD=az
aE=c& -4
}
if uint32(c)<4{}else{B=aC
C=aD
aF=aE+4
for{aG=0
p=base.B2i32(b==aG)
if p==aG{base.MemoryCopy(m,C,B,b)
}else{}
aH=B+k
aI=C+l
if p==0{base.MemoryCopy(m,aI,aH,b)
}else{}
aJ=aH+k
aK=aI+l
if p==0{base.MemoryCopy(m,aK,aJ,b)
}else{}
aL=aJ+k
aM=aK+l
if p==0{base.MemoryCopy(m,aM,aL,b)
}else{}
aN=4
aO=aF-aN
if aN<aO{B=aL+k
C=aM+l
aF=aO
continue
}
break
break
}
}
}
aU= *_i32(a,uint32(l0)+16)
return aU
}
func Fn29856(m*base.Module,l0 int32,l1 int32,l2 int32){l:=m.M
var b,f,a,g,n,c,h,d,e,i,j,k int32
if 0<l1{b=l0
f=l1
for{a= *(*int32)(unsafe.Add(l,uint32(b)))
if uint32(a)<=4278190079{if 16777216<=uint32(a){g=int32(uint32(a)>>24)
if l2!=0{n=base.I32_div_u_s(int32(-16777216),g)
c=n
}else{c=g*65793
}
h=16
d=255
e=8388608
i=8
j=int32(uint32(c*(int32(uint32(a)>>(uint(h)%32))&d)+e)>>(uint(i)%32))&16711680|(int32(uint32(c*(int32(uint32(a)>>(uint(i)%32))&d)+e)>>(uint(h)%32))&65280|(a&-16777216|int32(uint32(c*(a&d)+e)>>24)))
}else{j=0
}
*(*int32)(unsafe.Add(l,uint32(b)))=j
}else{}
k=f-1
if k!=0{b=b+4
f=k
continue
}
break
break
}
}else{}
return
}
func Fn29861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var e,f,a,j,k,l,g,n,o,h,b,i,p,s,c,t int32
var q,r int32
if l1<=0{}else{if l2<=0{}else{e=l0
f=l2
for{a=e
j=l1
for{k=1
l=a+k
g=int32(*(*uint8)(unsafe.Add(d,uint32(l))))
n=15
o=g&n
h=o*4369
b=240
i=4
p=16
s=int32(uint32(h*(g&b|int32(uint32(g)>>(uint(i)%32))))>>(uint(p)%32))&b|o
*(*uint8)(unsafe.Add(d,uint32(l)))=uint8(s)
c=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
t=int32(uint32(h*(c&b|int32(uint32(c)>>(uint(i)%32))))>>(uint(p)%32))&b|int32(uint32(h*((c&n|c<<(uint(i)%32))&255))>>20)
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(t)
q=j-k
if q!=0{a=a+2
j=q
continue
}
break
break
}
r=1
if r<f{e=e+l3
f=f-r
continue
}
break
break
}
}
}
return
}
func Fn29994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c,d,h,i,j,k,l,n,e,o,p,q,f,r,g int32
var s int32
if 0<l3{a=l0
c=l1
d=l2
h=l3
for{i=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
j=int32(*(*uint16)(unsafe.Add(b,uint32(a+2))))
k=int32(*(*uint16)(unsafe.Add(b,uint32(a+4))))
l=(i*-9719+j*-19081+k*28800+33685504)>>18
n=0
if n<l{e=l
}else{e=n
}
if 255<=e{o=255
}else{o=e
}
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(o)
p=(i*28800+j*-24116+k*-4684+33685504)>>18
q=0
if q<p{f=p
}else{f=q
}
if 255<=f{r=255
}else{r=f
}
*(*uint8)(unsafe.Add(b,uint32(d)))=uint8(r)
g=1
s=h-g
if s!=0{a=a+8
c=c+g
d=d+g
h=s
continue
}
break
break
}
}else{}
return
}
func Fn30011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,i,n,d,e,o,p,q,r,s int32
var t,f,j,k,g,c,u,l int64
b= *_i32(a,uint32(l2)+76)
if b==0{goto a
}
t=int64(*_u32(a,uint32(b)+4))
f=t+base.I64_extend_i32_u(l1)
j=int64(*_u32(a,uint32(b)+8))
if uint64(j)<uint64(f){goto d
}
e:if l1==0{goto a
}
if l1!=0{goto f
}
g:s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=s+l1
a:return 1
d:k=j<<1
if uint64(f)<uint64(k){goto h
}
g=f
i:if uint64(g)<=8192{goto j
}
c=g
k:h=1
i=0
if c!=0{goto l
}
m:n=Fn38022(m,h*base.I32_wrap_i64(c))
a=m.M
d=n
b:if d==0{goto n
}
e= *_i32(a,uint32(b)+4)
if e==0{goto c
}
if e==0{goto c
}
o= *_i32(a,uint32(b))
base.MemoryCopy(m,d,o,e)
c:p= *_i32(a,uint32(b))
Fn38023(m,p)
a=m.M
*_u32(a,uint32(b)+8)=uint32(c)
*_i32(a,uint32(b))=d
goto e
h:g=k
goto i
j:c=8192
goto k
l:u=base.I64_div_u_s(int64(2147418112),c)
l=base.I64_extend_i32_u(h)
if 4294967295<uint64(c*l){d=i
goto b
}
if uint64(u)<uint64(l){d=i
goto b
}
goto m
n:return 0
f:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,q+r,l0,l1)
goto g
}
func Fn30040(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b int32
*_i32(a,uint32(l1)+4)= -1
c=int32(*_u16(a,uint32(l0)+30))
if c!=0{b=15
goto a
}
d=int32(*_u16(a,uint32(l0)+28))
if d!=0{b=14
goto a
}
e=int32(*_u16(a,uint32(l0)+26))
if e!=0{b=13
goto a
}
f=int32(*_u16(a,uint32(l0)+24))
if f!=0{b=12
goto a
}
g=int32(*_u16(a,uint32(l0)+22))
if g!=0{b=11
goto a
}
h=int32(*_u16(a,uint32(l0)+20))
if h!=0{b=10
goto a
}
i=int32(*_u16(a,uint32(l0)+18))
if i!=0{b=9
goto a
}
j=int32(*_u16(a,uint32(l0)+16))
if j!=0{b=8
goto a
}
k=int32(*_u16(a,uint32(l0)+14))
if k!=0{b=7
goto a
}
l=int32(*_u16(a,uint32(l0)+12))
if l!=0{b=6
goto a
}
n=int32(*_u16(a,uint32(l0)+10))
if n!=0{b=5
goto a
}
o=int32(*_u16(a,uint32(l0)+8))
if o!=0{b=4
goto a
}
p=int32(*_u16(a,uint32(l0)+6))
if p!=0{b=3
goto a
}
q=int32(*_u16(a,uint32(l0)+4))
if q!=0{b=2
goto a
}
r=int32(*_u16(a,uint32(l0)+2))
if r!=0{b=1
goto a
}
s=int32(*_u16(a,uint32(l0)))
if s==0{goto b
}
b=0
a: *_i32(a,uint32(l1)+4)=b
b: *_i32(a,uint32(l1)+8)=l0
return
}
func Fn30075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,d,i,j,b,c,k,q,r,e,s,t,f,g,l int32
var n,u,v,h int32
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+16)
d=o+p
if l1<8{h=d
goto a
}
i=int32(uint32(l1)>>1)
if i!=4{goto b
}
g=2
l=d
c:n=l0+g<<3
u= *_i32(a,uint32(n)+12)
v= *_i32(a,uint32(n)+8)
h=(u+v)*g+l
a:return h
b:j=i-3
b=l0+36
c=0
k=d
d:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b-4))
e=c+2
s= *_i32(a,uint32(b-8))
t= *_i32(a,uint32(b-12))
f=(q+r)*(c+3)+(e*(s+t)+k)
if e!=j&-2{b=b+16
c=e
k=f
goto d
}
if j&1==0{h=f
goto a
}
g=c+4
l=f
goto c
}
func Fn30215(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,c,s,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(l2))
q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
b=r
k=j
for{c=2
s=int32(*_u8(a,uint32(b+c)))
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b+i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+3
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,c,s,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(l2))
q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
b=r
k=j
for{c=2
s=int32(*_u8(a,uint32(b+c)))
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b+i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+4
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,s,c,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(l2))
q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
b=r
k=j
for{s=int32(*_u8(a,uint32(b)))
c=2
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b+i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b+c)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+3
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,s,c,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(l2))
q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
b=r
k=j
for{s=int32(*_u8(a,uint32(b)))
c=2
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b+i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b+c)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+4
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30362(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,j,k,l,n,o,p,q,c,e,r,s,t,f,u int32
var v,g,h,w,i int32
var x,y int64
d=0
b= *_i32(a,uint32(l0)+364)
j= *_i32(a,uint32(l0)+24)
x= *_i64(a,uint32(j))
*_i64(a,uint32(b)+32)=x
k= *_i32(a,uint32(l0)+328)
l= *_i32(a,uint32(l0)+200)
if l==d{goto a
}
n= *_i32(a,uint32(b)+84)
if n!=0{goto a
}
o= *_i32(a,uint32(b)+88)
Fn30367(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
a:q= *_i32(a,uint32(l0)+272)
if 0<q{goto c
}
d:v= *_i32(a,uint32(l0)+24)
y= *_i64(a,uint32(b)+32)
*_i64(a,uint32(v))=y
g= *_i32(a,uint32(l0)+200)
if g!=0{goto e
}
f:return 1
b:return 0
c:c=l1
e=d
g:r= *_i32(a,uint32(c))
s=int32(*_i16(a,uint32(r)))
Fn30368(m,b,s>>(uint(k)%32),1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=e+1
u= *_i32(a,uint32(l0)+272)
if f<u{c=c+4
e=f
goto g
}
goto d
e:h= *_i32(a,uint32(b)+84)
if h!=0{goto h
}
w= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=(w+1)&7
i=g
i: *_i32(a,uint32(b)+84)=i-1
goto f
h:i=h
goto i
}
func Fn30758(m*base.Module,l0 int32){a:=m.M
var k,l,n,d,b,o,g,e,c,h,f,i,j,p,q,r int32
var s,t int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(d)+84)
if b==0{goto a
}
o= *_i32(a,uint32(d)+96)
g= *_i32(a,uint32(o)+8)
if l0==b{goto d
}
e=b
e:c= *_i32(a,uint32(e)+8)
if c==0{goto a
}
if l0!=c{e=c
goto e
}
h=c
f=e
f:i= *_i32(a,uint32(h)+8)
if f==0{goto g
}
*_i32(a,uint32(f)+8)=i
h:j= *_i32(a,uint32(l0)+20)
if j!=0{goto i
}
j:Fn30757(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(g)+8)
m.T0[r].(func(*base.Module,int32,int32))(m,g,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h=b
f=0
goto f
g: *_i32(a,uint32(d)+84)=i
goto h
i:m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
p=m.ExcPending
if p==0{goto j
}
b:return
}
func Fn30802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,r,s,c,g,t,b,h,u,v,w,i,j,k,l int32
var n,o,p,d,e int32
f=0
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
c=s-16
m.G0=c
g=85
t= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(b+1){d=f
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
e:l=int32(*_u16(a,uint32(k)))
n=8
o=j
p=l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32))
f: *_i32(a,uint32(l0)+8)=o+2
d=p
e=0
a: *_i32(a,uint32(l1))=e
m.G0=c+16
return d&65535
b:base.Wasm_trap_unreachable()
for{}
d:o=b
p=0
goto f
c:u=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+14,2)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
if u!=2{d=f
e=g
goto a
}
w= *_i32(a,uint32(l0)+8)
j=w
k=c+14
goto e
g:return 0
}
func Fn30856(m*base.Module,l0 int32){a:=m.M
var j,k,l,b,d,c,n,e,o,p,f,q,r,g,h,s int32
var t,u int32
var i int64
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
b=l0+20
d= *_i32(a,uint32(l0))
if d==0{goto a
}
if b==0{goto a
}
c= *_i32(a,uint32(d))
if c==0{goto a
}
n=int32(*_u8(a,uint32(b)+16))
if n&1==0{goto b
}
e= *_i32(a,uint32(b)+4)
if e!=0{goto f
}
g: *_i32(a,uint32(b)+4)=0
f= *_i32(a,uint32(b)+8)
if f!=0{goto h
}
c:g=0
*_i32(a,uint32(b)+8)=g
h= *_i32(a,uint32(b)+12)
if h==g{goto b
}
s= *_i32(a,uint32(c)+8)
m.T0[s].(func(*base.Module,int32,int32))(m,c,h)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
b: *_i32(a,uint32(b)+16)=0
i=0
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
a:u=m.G0
m.G0=u+32
return
e:base.Wasm_trap_unreachable()
for{}
f:o= *_i32(a,uint32(c)+8)
m.T0[o].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
p=m.ExcPending
if p==0{goto g
}
d:return
h:q= *_i32(a,uint32(c)+8)
m.T0[q].(func(*base.Module,int32,int32))(m,c,f)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
goto c
goto c
}
func Fn31158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,c,S,f,u,T,v,w,U,V,W,x,b,X,n,d int32
var y,z,Y,e,Z,aa,A,B,g,ab,C,D,o,p,E,q int32
var h,F,ac,G,r,ad,ae,H int32
var i,I,J,K,af,L,N,ag,s,ah,O,j,k,l,ai,P int64
var aj,Q,ak,R int64
_=ab
t= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l0))
S= *_i32(a,uint32(c)+32)
f= *_i32(a,uint32(c)+132)
u= *_i32(a,uint32(l1)+16)
if u!=0{goto b
}
v=t
c:w=(v+32)>>6
U= *_i32(a,uint32(l1))
switch U{case 0:goto d
case 1:goto e
default:H=7
}
f:return H
b:T=base.I32_div_s(t*u+36,int32(72))
v=T
goto c
a:x=0
b= *_i32(a,uint32(c)+88)
X= *_i32(a,uint32(c)+32)
n=X+x
d= *_i32(a,uint32(n)+8)
y=32
z=6
Y=int32(uint32(d+y)>>(uint(z)%32))
*_u16(a,uint32(b)+12)=uint16(Y)
e= *_i32(a,uint32(n)+12)
Z=int32(uint32(e+y)>>(uint(z)%32))
*_u16(a,uint32(b)+14)=uint16(Z)
aa=int32(*_u8(a,uint32(c)+8))
if aa&1!=0{goto g
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
ac=int32(*_i16(a,uint32(n)))
*_i32(a,uint32(b)+32)=ac<<6
*_i32(a,uint32(b)+36)=d
h:G=int32(*_u16(a,uint32(f)+80))
r=6
*_i32(a,uint32(l0)+24)=G<<(uint(r)%32)
ad=int32(*_u16(a,uint32(f)+102))
*_i32(a,uint32(l0)+36)=ad<<(uint(r)%32)
ae=int32(*_u16(a,uint32(f)+96))
*_i32(a,uint32(l0)+28)=(G-ae)<<(uint(r)%32)
H=x
goto f
e:W=int32(*_u16(a,uint32(f)+96))
if w==W{goto a
}
return 23
d:V= *_i32(a,uint32(S)+12)
if w==(V+32)>>6{goto a
}
return 23
g:i=int64(*_u16(a,uint32(c)+68))
if i==0{goto i
}
g=0
I=int64(uint64(i)>>1)
J=base.I64_extend_i32_s(d)
ab=base.B2i32(d<g)
if d<g{goto j
}
K=J
k:af=base.I64_div_u_s(I|K<<16,i)
C=base.I32_wrap_i64(af)
if d<g{goto l
}
D=C
m:L=base.I64_extend_i32_s(e)
if e<0{goto n
}
N=L
o:ag=base.I64_div_u_s(I|N<<16,i)
o=D
p=base.I32_wrap_i64(ag)
E=int32(uint32(e)>>31)
p: *_i32(a,uint32(b)+16)=o
if E!=0{goto q
}
q=p
r: *_i32(a,uint32(b)+20)=q
s=base.I64_extend_i32_s(q)
ah=int64(*_i16(a,uint32(c)+72))
O=s*ah
j=63
k=32768
l=16
h= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64)))&h
ai=int64(*_i16(a,uint32(c)+70))
P=ai*s
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64)))+63)&h
aj=int64(*_i16(a,uint32(c)+74))
Q=aj*s
F=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64)))+F)&h
ak=int64(*_i16(a,uint32(c)+76))
R=ak*base.I64_extend_i32_s(o)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(R+R>>(uint(j)%64)+k)>>(uint(l)%64)))+F)&h
goto h
i:A=2147483647
if d<0{goto s
}
B=A
t:o=B
p=A
E=int32(uint32(e)>>31)
goto p
s:B= -2147483647
goto t
j:K=0-J
goto k
l:D=g-C
goto m
n:N=0-L
goto o
q:q=0-p
goto r
}
func Fn31169(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,Q,t,R,u,v,S,T,U,V,w,c,W,l,d int32
var x,y,X,e,Y,Z,z,A,f,aa,B,C,n,o,D,p int32
var g,E,ab,ac,q,ad,ae,F int32
var h,G,H,I,af,J,K,ag,r,ah,L,i,j,k,ai,N int64
var aj,O,ak,P int64
_=aa
s= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(b)+32)
t= *_i32(a,uint32(l1)+16)
if t!=0{goto b
}
u=s
c:v=(u+32)>>6
S= *_i32(a,uint32(l1))
switch S{case 0:goto d
case 1:goto e
default:F=7
}
f:return F
b:R=base.I32_div_s(s*t+36,int32(72))
u=R
goto c
a:w=0
c= *_i32(a,uint32(b)+88)
W= *_i32(a,uint32(b)+32)
l=W+w
d= *_i32(a,uint32(l)+8)
x=32
y=6
X=int32(uint32(d+x)>>(uint(y)%32))
*_u16(a,uint32(c)+12)=uint16(X)
e= *_i32(a,uint32(l)+12)
Y=int32(uint32(e+x)>>(uint(y)%32))
*_u16(a,uint32(c)+14)=uint16(Y)
Z=int32(*_u8(a,uint32(b)+8))
if Z&1!=0{goto g
}
*_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=281474976776192
ab=int32(*_i16(a,uint32(l)))
*_i32(a,uint32(c)+32)=ab<<6
*_i32(a,uint32(c)+36)=d
h:ac= *_i32(a,uint32(b)+204)
q=6
*_i32(a,uint32(l0)+24)=ac<<(uint(q)%32)
ad=int32(*_i16(a,uint32(b)+236))
*_i32(a,uint32(l0)+36)=ad<<(uint(q)%32)
ae= *_i32(a,uint32(b)+208)
*_i32(a,uint32(l0)+28)=0-ae<<(uint(q)%32)
F=w
goto f
e:U= *_i32(a,uint32(b)+208)
V= *_i32(a,uint32(b)+204)
if v==U+V{goto a
}
return 23
d:T= *_i32(a,uint32(Q)+12)
if v==(T+32)>>6{goto a
}
return 23
g:h=int64(*_u16(a,uint32(b)+68))
if h==0{goto i
}
f=0
G=int64(uint64(h)>>1)
H=base.I64_extend_i32_s(d)
aa=base.B2i32(d<f)
if d<f{goto j
}
I=H
k:af=base.I64_div_u_s(G|I<<16,h)
B=base.I32_wrap_i64(af)
if d<f{goto l
}
C=B
m:J=base.I64_extend_i32_s(e)
if e<0{goto n
}
K=J
o:ag=base.I64_div_u_s(G|K<<16,h)
n=C
o=base.I32_wrap_i64(ag)
D=int32(uint32(e)>>31)
p: *_i32(a,uint32(c)+16)=n
if D!=0{goto q
}
p=o
r: *_i32(a,uint32(c)+20)=p
r=base.I64_extend_i32_s(p)
ah=int64(*_i16(a,uint32(b)+72))
L=r*ah
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(c)+28)=base.I32_wrap_i64(int64(uint64(L+L>>(uint(i)%64)+j)>>(uint(k)%64)))&g
ai=int64(*_i16(a,uint32(b)+70))
N=ai*r
*_i32(a,uint32(c)+24)=(base.I32_wrap_i64(int64(uint64(N+N>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
aj=int64(*_i16(a,uint32(b)+74))
O=aj*r
E=32
*_i32(a,uint32(c)+32)=(base.I32_wrap_i64(int64(uint64(O+O>>(uint(i)%64)+j)>>(uint(k)%64)))+E)&g
ak=int64(*_i16(a,uint32(b)+76))
P=ak*base.I64_extend_i32_s(n)
*_i32(a,uint32(c)+36)=(base.I32_wrap_i64(int64(uint64(P+P>>(uint(i)%64)+j)>>(uint(k)%64)))+E)&g
goto h
i:z=2147483647
if d<0{goto s
}
A=z
t:n=A
o=z
D=int32(uint32(e)>>31)
goto p
s:A= -2147483647
goto t
j:I=0-H
goto k
l:C=f-B
goto m
n:K=0-J
goto o
q:p=0-o
goto r
}
func Fn31265(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,c,d,e,n,o,p,q,r,s,t,u,v,w int32
var f,g,x,y,h,z,A,i,b,B int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
c= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(d)+24)
if e!=0{goto e
}
f= *_i32(a,uint32(d)+20)
if f==0{goto c
}
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l1,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g!=0{i=g
goto f
}
c:y= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(y)+20)
if h==0{goto g
}
z=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=z
f:b=i
b:B=m.G0
m.G0=B+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:n=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,c,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
switch n{case 0:case 1:goto h
default:goto c
}
t= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(d)+20)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,t,l1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
goto b
h:p= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(p)+12)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
s=m.ExcPending
if s==0{b=r
goto b
}
a:return 0
g:b=0
goto b
}
func Fn31677(m*base.Module,l0 int32,l1 float64,l2 int32){a:=m.M
var h,d,e,i,b,j,k int32
var f,g,c float64
h= *_i32(a,uint32(l2))
if h<=0{goto b
}
c:return
d: *_i32(a,uint32(l2))=1
return
b:f=float64(1.838821689216e+17)
if base.F64_gt(l1,f)!=0{goto e
}
g=float64(-1.84303902528e+17)
if base.F64_lt(l1,g)!=0{goto f
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l1)&9223372036854775807){goto d
}
i=int32(*_u8(a,uint32(l0)+140))
c=l1
b=i
a: *_f64(a,uint32(l0)+128)=c
j=b&240|9
*_u8(a,uint32(l0)+140)=uint8(j)
base.MemoryFill(m,l0+4,int32(0),int32(120))
k=2
*_u8(a,uint32(l0)+124)=uint8(k)
goto c
e:d=int32(*_u8(a,uint32(l0)+140))
if d&16!=0{c=f
b=d
goto a
}
*_i32(a,uint32(l2))=1
return
f:e=int32(*_u8(a,uint32(l0)+140))
if e&16!=0{c=g
b=e
goto a
}
*_i32(a,uint32(l2))=1
return
}
func Fn31785(m*base.Module){a:=m.M
var e,r,b,j,s,t,u,v,w,x,c,y,k,d,z,f int32
var A,l,n,B,C,h,D,E,F,G,H,I,J,K int32
var L,N,o,O int64
var g,p,q,i,P float64
_,_,_,_=t,v,z,J
e=0
r=m.G0
b=r-288
m.G0=b
*_i32(a,uint32(b)+284)=e
j=Fn34401(m,b+4,8905922,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn31763(m,b+40,j,b+284)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34397(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+284)
if x<=0{goto d
}
e:J=Fn31667(m,b+40)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+288
return
}
a:return
d:c=b+40
y=m.G0
k=16
d=y-k
m.G0=d
z=Fn37732(m,d)
a=m.M
L= *_i64(a,uint32(d))
N= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
O=base.I64_div_s(N,o)
g=base.F64_convert_i64_s(L*o+O)
f=b+284
A= *_i32(a,uint32(f))
if A<=0{goto f
}
b:Fn31703(m,b+40,1,-80,b+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
P=Fn31681(m,b+40,b+284)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[198]))=P
H=Fn31686(m,b+40,1,b+284)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[199]))=H
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
B=Fn34592(m,g)
a=m.M
if B!=0{goto g
}
C=int32(*_u8(a,uint32(c)+140))
i=g
h=C
c: *_f64(a,uint32(c)+128)=i
D=h&240|9
*_u8(a,uint32(c)+140)=uint8(D)
base.MemoryFill(m,b+44,int32(0),int32(120))
E=2
*_u8(a,uint32(c)+124)=uint8(E)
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
func Fn31880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,y,h,z,A,B,C,D,i,j,k,l,E,F,n,o int32
var d,G,H,p,q,e,I,r,J,s,K,t,f,L,g,u int32
var v,N,w,O,P,x,Q,b int32
c=0
if l0==l1{goto d
}
y= *_i32(a,uint32(l0))
h=4
z= *_i32(a,uint32(y-h))
A= *_i32(a,uint32(z)+4)
B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(B-h))
D= *_i32(a,uint32(C)+4)
if A==D{goto d
}
b=c
a:return b&1
d:i=12
j=l0+i
k=l1+i
l=9844351
E=int32(*_u8(a,uint32(k)+4))
switch E{case 0:d=l
goto b
case 1:goto e
case 2:goto f
default:}
g:base.Wasm_trap_unreachable()
for{}
h:if base.B2i32(I==0)==0{goto i
}
r=int32(*_u16(a,uint32(l0)+52))
if r&1!=0{goto j
}
s=int32(*_u16(a,uint32(l1)+52))
if s&1!=0{b=c
goto a
}
K= *_i32(a,uint32(l0)+56)
t=base.I32_extend16_s(r)
if t<0{goto k
}
f=t>>5
l:L= *_i32(a,uint32(l1)+56)
g=base.I32_extend16_s(s)
if g<0{goto m
}
u=g>>5
n:if f!=u{b=c
goto a
}
v=l0+48
N= *_i32(a,uint32(l1)+64)
if g&2!=0{goto o
}
w=N
p:O= *_i32(a,uint32(v)+16)
P=int32(*_u16(a,uint32(v)+4))
if P&2!=0{goto q
}
x=O
r:Q=Fn37983(m,x,w,f<<1)
a=m.M
b=base.B2i32(base.B2i32(Q==0)!=0)
goto a
c:I=Fn37990(m,d,e)
a=m.M
goto h
s:e=l0+31
goto c
b:G=int32(*_u8(a,uint32(j)+4))
switch G{case 0:e=l
goto c
case 1:goto s
case 2:goto t
default:goto g
}
e:d=l1+31
goto b
f:F= *_i32(a,uint32(k)+28)
n= *_i32(a,uint32(F)+4)
if n!=0{goto u
}
o=9844351
v:d=o
goto b
u:o=n
goto v
t:H= *_i32(a,uint32(j)+28)
p= *_i32(a,uint32(H)+4)
if p!=0{goto w
}
q=9844351
x:e=q
goto c
w:q=p
goto x
i:b=c
goto a
j:J=int32(*_u16(a,uint32(l1)+52))
b=J
goto a
k:f=K
goto l
m:u=L
goto n
o:w=l1+54
goto p
q:x=l0+54
goto r
}
func Fn31946(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,g,o,h,p,i,e,q,f,j,r,k,s,t int32
var l,u,v,d,w,x,y int32
_=w
n=m.G0
c=n-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
g=int32(*_u16(a,uint32(l1)+4))
if g&1!=0{goto d
}
h=int32(*_u16(a,uint32(b)+120))
if h&1!=0{d=b
goto b
}
p= *_i32(a,uint32(l1)+8)
i=base.I32_extend16_s(g)
if i<0{goto e
}
e=i>>5
f:q= *_i32(a,uint32(b)+124)
f=base.I32_extend16_s(h)
if f<0{goto g
}
j=f>>5
h:if e!=j{d=b
goto b
}
r= *_i32(a,uint32(b)+132)
if f&2!=0{goto i
}
k=r
j:s= *_i32(a,uint32(l1)+16)
t=int32(*_u16(a,uint32(l1)+4))
if t&2!=0{goto k
}
l=s
l:u=Fn37983(m,l,k,e<<1)
a=m.M
if u==0{goto a
}
v= *_i32(a,uint32(l0)+112)
d=v
b:w=Fn35527(m,d+116,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
a:m.G0=c+16
return
d:o=int32(*_u16(a,uint32(b)+120))
if o&1==0{d=b
goto b
}
goto a
e:e=p
goto f
g:j=q
goto h
i:k=b+122
goto j
k:l=l1+6
goto l
c:return
}
func Fn32137(m*base.Module){a:=m.M
var e,r,b,j,s,t,u,v,w,x,c,y,k,d,z,f int32
var A,l,n,B,C,h,D,E,F,G,H,I,J,K int32
var L,N,o,O int64
var g,p,q,i,P float64
_,_,_,_=t,v,z,J
e=0
r=m.G0
b=r-304
m.G0=b
*_i32(a,uint32(b)+300)=e
j=Fn34401(m,b+4,8404109,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn32112(m,b+40,j,b+300)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34397(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+300)
if x<=0{goto d
}
e:J=Fn31667(m,b+40)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+304
return
}
a:return
d:c=b+40
y=m.G0
k=16
d=y-k
m.G0=d
z=Fn37732(m,d)
a=m.M
L= *_i64(a,uint32(d))
N= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
O=base.I64_div_s(N,o)
g=base.F64_convert_i64_s(L*o+O)
f=b+300
A= *_i32(a,uint32(f))
if A<=0{goto f
}
b:Fn31703(m,b+40,1,-80,b+300)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
P=Fn31681(m,b+40,b+300)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[200]))=P
H=Fn31686(m,b+40,1,b+300)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[201]))=H
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
B=Fn34592(m,g)
a=m.M
if B!=0{goto g
}
C=int32(*_u8(a,uint32(c)+140))
i=g
h=C
c: *_f64(a,uint32(c)+128)=i
D=h&240|9
*_u8(a,uint32(c)+140)=uint8(D)
base.MemoryFill(m,b+44,int32(0),int32(120))
E=2
*_u8(a,uint32(c)+124)=uint8(E)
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
func Fn32143(m*base.Module,l0 int32,l1 int32,l2 int32)int64{r:=m.M
var a,d,e,f,j int64
var g,k,l,b,n,h,o,p,q,i,c int32
a=base.I64_extend_i32_s(l0)-1
d=a*365
if 0<l0{g=base.I32_wrap_i64(a)
k=base.I32_div_u_s(g,int32(400))
l=base.I32_div_u_s(g,int32(100))
e=base.I64_extend_i32_u(k)+(d+int64(uint64(a)>>2)&1073741823)+1721423
f=base.I64_extend_i32_u(l)
}else{b=0-l0
n=base.I32_div_u_s(b,int32(400))
h= -1
o=base.I32_div_u_s(b,int32(100))
e=base.I64_extend_i32_s(1721422-int32(uint32(b)>>2))+base.I64_extend_i32_s(n^h)+d
f=base.I64_extend_i32_s(o^h)
}
if l0&3!=0{c=0
}else{p=base.I32_rem_s(l0,int32(100))
if p!=0{c=12
}else{q=base.I32_rem_s(l0,int32(400))
if q!=0{i=0
}else{i=12
}
c=i
}
}
j=int64(*(*int16)(unsafe.Add(r,uint32(l1<<1+c<<1)+uint32(_consts[202]))))
return j+(base.I64_extend_i32_s(l2)+e-f)-2440586
}
func Fn32169(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ab,ac,ad,c,v,ae,af,w,ag,ah,x,i,j,y,z,b int32
var h,k,l,d,A,B,n,C,o,p,q,D,r,s,E,F int32
var G,H,t,I,e,u,J,K,L,N,O,f,ai,aj,ak,al int32
var P,am,Q,an,R,ao,S,T,U,V,W,ap,X,g int32
var Y,Z,aa int64
ab=m.G0
ac=m.G4
if ab-ac<65536{goto d
}
ad=m.G0
c=ad-16
m.G0=c
v=0
ae= *_i32(a,uint32(l1))
if v<ae{g=v
goto a
}
af=25831280
w= *(*int32)(unsafe.Add(a,_consts[203]))
if w== -1{goto e
}
ag=int32(*_i8(a,uint32(l0)+104))
ah=int32(*_i8(a,uint32(l0)+105))
x=w
i=25831284
j=0
f:y=af+j*384
z=0
b=x
h=24
k=i
l=z
d=z
g:A=base.B2i32(31<b)<<2
B= *_i32(a,uint32(A+(y+l<<5)))
if B== -1{goto h
}
n=0
C=B
o=A+k
i:p=int32(*_i8(a,uint32(C+(l0+100))))
if p==0{e=h
u=d
goto b
}
if p<n{goto j
}
q=p
k:D= *_i32(a,uint32(o))
if D!= -1{n=q
C=D
o=o+4
goto i
}
r=q
l:if r<=d{e=h
u=d
goto b
}
if b<32{goto m
}
s=b&31
E=base.B2i32(s!=5)|base.B2i32(base.I32_extend8_s(ag)<base.I32_extend8_s(ah))
if E!=0{goto n
}
F=h
o:if E!=0{goto p
}
G=5
q:H=G
t=F
r:if H==t{goto s
}
I=d
t:e=t
u=I
b:J=l+1
K= *_i32(a,uint32(y+J<<5))
if K!= -1{b=K
h=e
k=k+32
l=J
d=u
goto g
}
L=j+1
N= *_i32(a,uint32(L*384)+uint32(_consts[203]))
if N!= -1{goto u
}
v:O=e
w:if O!=23{goto c
}
f= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(c)+12)=f
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+172)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto x
}
P=0
am= *_i32(a,uint32(l1))
if P<am{g=P
goto a
}
Y=12
Z=base.I64_rem_s(base.I64_extend_i32_s(ak)*Y+17,int64(19))
if Z<0{goto y
}
aa=Y
z:if base.B2i32(5<f)&base.B2i32(Z<aa)==0{g=f
goto a
}
Q=f+1
*_i32(a,uint32(c+12))=Q
if 0^base.B2i32(Q<f)!=0{goto c
}
an= *_i32(a,uint32(c)+12)
g=an
a:m.G0=c+16
return g
d:base.Wasm_trap_unreachable()
for{}
c:R=0
ao= *_i32(a,uint32(l1))
if ao<=R{goto A
}
X=R
B:g=X
goto a
e:O=24
goto w
h:r=0
goto l
j:q=n
goto k
m:H=b
t=b
goto r
n:F=s
goto o
p:G=s
goto q
s:I=r
goto t
u:if e==24{x=N
i=i+384
j=L
goto f
}
goto v
x:return 0
y:aa= -7
goto z
A:S=int32(*_i8(a,uint32(l0)+123))
if S!=0{goto C
}
D:W=12
E:ap= *_i32(a,uint32(l0+W))
X=ap
goto B
C:T=int32(*_i8(a,uint32(l0)+102))
U=0
if U<T{goto F
}
V=U
G:if V<S{W=96
goto E
}
goto D
F:V=T
goto G
}
func Fn32247(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,ab,ac,B,g,ad,k,ae,af,ag,ah,ai,aj,C,l,D int32
var ak,h,n,E,F,G,H,I,o,al,c,p,J,i,am,an int32
var q,j,K,ao,L,b,d,ap,aq,ar,as,r,s,at,e,au int32
var N,av,O,t,u,v,P,aw,w,x,y,ax,Q,R,ay,S int32
var az,f,z,aA,T,U,aB,aC,A,V,W,aD,X,Y,aE,aF int32
var aG float64
var Z,aH,aI int64
aa=m.G0
ab=m.G4
if aa-ab<65536{goto k
}
ac=m.G0
B=16
g=ac-B
m.G0=g
ad=m.G0
k=ad-B
m.G0=k
ae= *_i32(a,uint32(l2))
if ae<=0{goto l
}
m:m.G0=k+16
b= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(g)+12)=b
d= *(*int32)(unsafe.Add(a,_consts[204]))
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+140)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
as=m.ExcPending
if as!=0{goto n
}
r=ar+1
s= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(l2))
if 0<at{S= -1
goto f
}
if base.B2i32(4294967264<uint32(s-32))&base.B2i32(4294967284<=uint32(r-13))==0{goto o
}
e= *_i32(a,uint32(d)+4)
au= *_i32(a,uint32(d)+12)
if au<2{goto a
}
N= *_i32(a,uint32(d))
av= *_i32(a,uint32(N+e<<2-4))
if av!= -2147483391{goto a
}
if e<=0{goto a
}
O=0
t=N
u=O
p:v= *_i32(a,uint32(t))
if v==0{goto g
}
if base.B2i32(-32769<b)==0{goto q
}
if 32767<b{goto b
}
if v<=r<<8|b<<16|s{goto b
}
g:P=u-1
if O-e!=P{t=t+4
u=P
goto p
}
a:if 0<e{goto r
}
s:ay= *_i32(a,uint32(d)+8)
f=ay
c:z= *(*int32)(unsafe.Add(a,_consts[204]))
aA= *_i32(a,uint32(l2))
if aA<=0{goto t
}
u:W=2147483647
v:aD= *_i32(a,uint32(l2))
if 0<aD{goto h
}
X=1-W
Y=b+X
*_i32(a,uint32(g+12))=Y
if base.B2i32(X<0)^base.B2i32(Y<b)!=0{goto w
}
*_i32(a,uint32(l0)+4)=f
aE=257
*_u16(a,uint32(l0)+100)=uint16(aE)
aF= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+8)=aF
h:m.G0=g+16
return
k:base.Wasm_trap_unreachable()
for{}
l:af= *_i32(a,uint32(l0)+240)
if af<=l1{goto x
}
C=l1-1721424
aG=Fn32142(m,base.F64_add(base.F64_mul(base.F64_convert_i32_s(C),float64(4)),float64(1464)),1461,k+12)
a=m.M
l=base.I32_trunc_sat_f64_s(aG)
D=l-1
ak=Fn32139(m,D,4)
a=m.M
h=C-ak+D*-365
n=l&3
if n!=0{goto y
}
E=25842928
z:if n!=0{goto A
}
F=1
B:if n!=0{goto C
}
G=60
D:if G<=h{goto E
}
H=0
F:I=base.I32_div_s((h+H)*12+6,int32(367))
o=1
al=int32(*_i16(a,uint32(E+I<<(uint(o)%32))))
c=l
p=I
J=h-al+o
i=h+o
G:am= *_i32(a,uint32(l0)+244)
if c!=am{q=i
goto i
}
an= *_i32(a,uint32(l0)+240)
if l1<an{q=i
goto i
}
Z=base.I64_extend_i32_s(c)-1
aH=Fn32140(m,Z,400)
a=m.M
aI=Fn32140(m,Z,100)
a=m.M
q=i+base.I32_wrap_i64(aH-aI)+2
i:j=1
*_u8(a,uint32(l0)+102)=uint8(j)
*_i32(a,uint32(l0)+12)=p
*_u8(a,uint32(l0)+123)=uint8(j)
*_i32(a,uint32(l0)+96)=p
*_i32(a,uint32(l0)+24)=J
K=257
*_u16(a,uint32(l0)+105)=uint16(K)
*_i32(a,uint32(l0)+28)=q
*_u8(a,uint32(l0)+119)=uint8(j)
*_i32(a,uint32(l0)+80)=c
*_u16(a,uint32(l0)+100)=uint16(K)
ao=base.B2i32(0<c)
*_i32(a,uint32(l0)+4)=ao
if 0<c{goto H
}
L=j-c
I: *_i32(a,uint32(l0)+8)=L
goto m
x:ag= *_i32(a,uint32(l0)+152)
ah=int32(*_i8(a,uint32(l0)+157))
ai=int32(*_i8(a,uint32(l0)+156))
aj=int32(*_i16(a,uint32(l0)+158))
c=ag
p=ai
J=ah
i=aj
goto G
y:E=25842960
goto z
A:F=2
goto B
C:G=59
goto D
E:H=F
goto F
H:L=c
goto I
n:return
b:az= *_i32(a,uint32(d)+8)
f=az-u
goto c
f:f=S
goto c
o: *_i32(a,uint32(l2))=1
f= -1
goto c
q:if v!= -2147483391{goto g
}
goto b
r:aw= *_i32(a,uint32(d))
w=aw+e<<2-4
x=e+1
J:y= *_i32(a,uint32(w))
if y==0{goto d
}
if base.B2i32(-32769<b)==0{goto K
}
if 32767<b{goto j
}
if r<<8|b<<16|s<y{goto d
}
j:ax= *_i32(a,uint32(d)+8)
S=ax+x-2
goto f
d:Q=1
R=x-Q
if uint32(Q)<uint32(R){w=w-4
x=R
goto J
}
goto s
K:if y!= -2147483391{goto d
}
goto j
t:T= *_i32(a,uint32(z)+8)
if f<T{goto e
}
U=f-T
aB= *_i32(a,uint32(z)+4)
if aB<=U{goto e
}
aC= *_i32(a,uint32(z))
A= *_i32(a,uint32(aC+U<<2))
if A==0{goto e
}
if A== -2147483391{goto L
}
V=A>>16
M:W=V
goto v
e: *_i32(a,uint32(l2))=1
goto u
L:V= -1
goto M
w: *_i32(a,uint32(l2))=1
goto h
}
func Fn32336(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,l,n,o,f,p,g,c,h,q,d,r,i,s,t int32
var u,v,w,x,j,k,y,z int32
_,_,_=n,u,y
e=m.G0
b=e+ -64
m.G0=b
l=2
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b))=26254004
n=Fn32064(m,l1,l2,b,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
p= *_i32(a,uint32(l3))
if p<=f{goto c
}
d:y=Fn35521(m,b)
a=m.M
z=m.ExcPending
if z==0{m.G0=b- -64
return
}
a:return
c:g=int32(*_u16(a,uint32(b)+4))
c=base.I32_extend16_s(g)
h= *_i32(a,uint32(l0))
if g&17!=0{d=f
goto b
}
if c&2!=0{goto e
}
q= *_i32(a,uint32(b)+16)
d=q
b:r= *_i32(a,uint32(b)+8)
if c<0{goto f
}
i=c>>5
g:s= *_i32(a,uint32(h))
t= *_i32(a,uint32(s)+20)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,h,d,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(b)+8)
j=int32(*_i16(a,uint32(b)+4))
if j<0{goto h
}
k=j>>5
i: *_i32(a,uint32(l0)+4)=w+k
goto d
e:d=e+ -58
goto b
f:i=r
goto g
h:k=x
goto i
}
func Fn32468(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,f,b,n,o,p,q,r,s,g,h,i,d,t,j,u int32
var v,e,k,w,x,y int32
var l int64
_=n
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
n=Fn32463(m,b,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn32458(m,b,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn32294(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+52)
Fn33742(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if 0<g{goto c
}
d:w=int32(*_u8(a,uint32(b)+16))
if w!=0{goto e
}
b:m.G0=b- -64
return
a:return
c:h=g
i=0
d=c
f:t= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(t+d))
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
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+4)
e=v
goto h
e:x= *_i32(a,uint32(b)+8)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn32484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var L,N,O,b,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var c,w,x,y,z,e,A,g,h,B,i,ab,ac,C,j,D int32
var k,l,E,ad,n,o,p,f,q,ae,af,F,G,r,s,t int32
var u,H,v,I,ag,J,ah,ai,K,d,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
_=U
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
b=O-32
m.G0=b
P= *_i32(a,uint32(l4))
if 0<P{goto b
}
Q=Fn37997(m,l1)
a=m.M
R= *_i32(a,uint32(l0)+4)
S=Fn32485(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn34270(m,S,l1,Q,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l4))
if 0<W{goto b
}
X= *_i32(a,uint32(l2))
Y= *_i32(a,uint32(X)+44)
m.T0[Y].(func(*base.Module,int32,int32,int32))(m,b+8,l2,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l4))
if 0<aa{goto b
}
c=b+8
w=8493277
x=0
y= *_i32(a,uint32(c))
if y!=0{goto f
}
E= *_i32(a,uint32(c)+16)
if E<=0{goto g
}
ad= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(l2)+4)
o=E
p=x
h:f=int32(uint32(o+p)>>1)
q= *_i32(a,uint32(ad+f<<2))
if 0<=q{goto i
}
af= *_i32(a,uint32(n)+12)
F=af+q&2147483647
j:G=Fn37990(m,w,F)
a=m.M
if G<0{goto k
}
if G==0{t=f
u=n
goto d
}
r=o
s=f+1
l:if s<r{o=r
p=s
goto h
}
d=0
c:if d==0{goto m
}
aj= *_i32(a,uint32(l2))
ak= *_i32(a,uint32(aj)+16)
al=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+4,l4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+8)
ao=Fn32485(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+4)
Fn34277(m,ao,al,aq,l4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
d:H= *_i32(a,uint32(c)+8)
if H!=0{goto n
}
ah= *_i32(a,uint32(c)+12)
ai= *_i32(a,uint32(ah+t<<2))
K=ai
o: *_i32(a,uint32(l2)+12)=K
d=1
goto c
f:z= *_i32(a,uint32(c)+16)
if z<=0{goto p
}
e= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(e)+20)
g=z
h=x
q:B=g+h
i=int32(*_u16(a,uint32(y+B&-2)))
if i<A{goto r
}
ac= *_i32(a,uint32(e)+12)
C=ac+i+(0-A)
s:j=int32(uint32(B)>>1)
D=Fn37990(m,w,C)
a=m.M
if D<0{goto t
}
if D==0{t=j
u=e
goto d
}
k=g
l=j+1
u:if l<k{g=k
h=l
goto q
}
d=0
goto c
p:d=0
goto c
r:ab= *_i32(a,uint32(e)+4)
C=ab+i
goto s
t:k=j
l=h
goto u
g:d=0
goto c
i:ae= *_i32(a,uint32(n)+4)
F=ae+q
goto j
k:r=f
s=p
goto l
n:v=int32(*_u16(a,uint32(H+t<<1)))
I= *_i32(a,uint32(u)+32)
if I<=v{goto v
}
J=v
w:K=J|1610612736
goto o
v:ag= *_i32(a,uint32(u)+28)
J=ag+(v-I)
goto w
m: *_i32(a,uint32(l4))=2
goto b
}
func Fn32728(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,r,b,s,t,j,k,d,l,n,u,o,v int32
var w,e,p,x,y,z,A,B,f,q,C,D,E int32
g=0
h= *_i32(a,uint32(l0))
if g<h{goto c
}
d:C=int32(*_u8(a,uint32(l0)+12))
if C!=0{goto e
}
b:return
c:i=h
c=g
f:r= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(r+c<<2))
if b!=0{goto g
}
f=i
h:q=c+1
if q<f{i=f
c=q
goto f
}
goto d
g:s= *_i32(a,uint32(b)+60)
Fn33742(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j= *_i32(a,uint32(b)+12)
if 0<j{goto i
}
j:x=int32(*_u8(a,uint32(b)+24))
if x!=0{goto k
}
l:Fn33742(m,b)
a=m.M
A=m.ExcPending
if A==0{B= *_i32(a,uint32(l0))
f=B
goto h
}
a:return
i:k=0
d=k
l=j
n=k
m:u= *_i32(a,uint32(b)+16)
o= *_i32(a,uint32(u+d))
if o!=0{goto n
}
e=l
o:p=n+1
if p<e{d=d+4
l=e
n=p
goto m
}
goto j
n:Fn33742(m,o)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
e=w
goto o
k:y= *_i32(a,uint32(b)+16)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto l
e:D= *_i32(a,uint32(l0)+4)
Fn34280(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn32899(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,e,f,L,l,i,n,o,N,O,p,g,h,P,q,j int32
var r,s,Q,R,S,b,T,c,U,V,W,X,Y,Z,aa,ab int32
var t,ac,d,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int64
_,_,_,_=ag,ai,ak,am
k=8
e=l0+k
f=l1+k
L= *_i32(a,uint32(f)+12)
*_i32(a,uint32(e)+12)=L
ap= *_i64(a,uint32(f)+4)
*_i64(a,uint32(e)+4)=ap
u=24
Fn32293(m,l0+u,l1+u)
a=m.M
v=36
Fn32293(m,l0+v,l1+v)
a=m.M
w=48
base.MemoryCopy(m,l0+w,l1+w,int32(69))
x=120
l=l0+x
i=l1+x
n= *_i32(a,uint32(i))
*_i32(a,uint32(l))=n
o=1
if uint32(n-o)<=uint32(o){goto c
}
d:aq= *_i64(a,uint32(f)+128)
*_i64(a,uint32(e)+128)=aq
ar= *_i64(a,uint32(f)+120)
*_i64(a,uint32(e)+120)=ar
C=144
Fn32605(m,l0+C,l1+C)
a=m.M
D=156
Fn32722(m,l0+D,l1+D)
a=m.M
E=168
Fn32722(m,l0+E,l1+E)
a=m.M
O= *_i32(a,uint32(f)+180)
*_i32(a,uint32(e)+180)=O
as= *_i64(a,uint32(f)+172)
*_i64(a,uint32(e)+172)=as
J=192
Fn34403(m,l0+J,l1+J)
a=m.M
p=240
g=l0+p
h=l1+p
P= *_i32(a,uint32(h)+12)
*_i32(a,uint32(g)+12)=P
at= *_i64(a,uint32(h)+4)
*_i64(a,uint32(g)+4)=at
y=256
Fn32293(m,l0+y,l1+y)
a=m.M
z=268
Fn32293(m,l0+z,l1+z)
a=m.M
A=280
base.MemoryCopy(m,l0+A,l1+A,int32(69))
B=352
q=l0+B
j=l1+B
r= *_i32(a,uint32(j))
*_i32(a,uint32(q))=r
s=1
if uint32(r-s)<=uint32(s){goto e
}
f:au= *_i64(a,uint32(h)+128)
*_i64(a,uint32(g)+128)=au
av= *_i64(a,uint32(h)+120)
*_i64(a,uint32(g)+120)=av
G=376
Fn32605(m,l0+G,l1+G)
a=m.M
H=388
Fn32722(m,l0+H,l1+H)
a=m.M
I=400
Fn32722(m,l0+I,l1+I)
a=m.M
R= *_i32(a,uint32(h)+180)
*_i32(a,uint32(g)+180)=R
aw= *_i64(a,uint32(h)+172)
*_i64(a,uint32(g)+172)=aw
K=424
Fn34403(m,l0+K,l1+K)
a=m.M
S= *_i32(a,uint32(l1)+480)
*_i32(a,uint32(l0)+480)=S
ax= *_i64(a,uint32(l1)+472)
*_i64(a,uint32(l0)+472)=ax
*_i32(a,uint32(l0+484))=25897020
F=488
b=l0+F
T=0
*_u8(a,uint32(b))=uint8(T)
c=l1+F
U=int32(*_u8(a,uint32(c)))
switch U{case 0:goto b
case 1:goto g
case 2:goto h
default:}
base.Wasm_trap_unreachable()
for{}
c:N= *_i32(a,uint32(i)+4)
*_i32(a,uint32(l)+4)=N
*_i32(a,uint32(i)+4)=0
goto d
e:Q= *_i32(a,uint32(j)+4)
*_i32(a,uint32(q)+4)=Q
*_i32(a,uint32(j)+4)=0
goto f
i:t=0
*_i32(a,uint32(l0)+520)=t
ac= *_i32(a,uint32(l1)+520)
*_i32(a,uint32(l1)+520)=t
d= *_i32(a,uint32(l0)+520)
*_i32(a,uint32(l0)+520)=ac
if d!=0{goto j
}
k:return
b:goto i
g:az= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=az
aA= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=aA
aB= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aB
aC= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aC
goto b
h:V=2
*_u8(a,uint32(b))=uint8(V)
W= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+24)=W
X=0
*_u8(a,uint32(c))=uint8(X)
Y= *_i32(a,uint32(c)+9)
*_i32(a,uint32(b)+9)=Y
ay= *_i64(a,uint32(c)+1)
*_i64(a,uint32(b)+1)=ay
Z=int32(*_u16(a,uint32(c)+17))
*_u16(a,uint32(b)+17)=uint16(Z)
aa= *_i32(a,uint32(c)+13)
*_i32(a,uint32(b)+13)=aa
ab= *_i32(a,uint32(c)+19)
*_i32(a,uint32(b)+19)=ab
goto b
j:ad=int32(*_u8(a,uint32(d)+1488))
if ad!=0{goto l
}
m:ag=Fn32446(m,d+1016)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn34827(m,d+948)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn32446(m,d+472)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn32446(m,d+8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn33742(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto k
l:ae= *_i32(a,uint32(d)+1480)
Fn34280(m,ae)
a=m.M
af=m.ExcPending
if af==0{goto m
}
a:return
}
func Fn32950(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,d,g,n,h,o,e,c,p,i,q,r,s,t,u int32
var v,j,w,x,y,z,A,B,k,f,C int32
var D int64
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
if 12<=uint32(l2){goto d
}
c=l1
e:p=int32(*(*uint8)(unsafe.Add(a,_consts[205])))
if p!=0{goto f
}
i=0
g:if c<i{goto b
}
q=Fn32948(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35425(m,q,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto h
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[205])))
if v!=0{goto i
}
j=0
j:if c<=j{goto b
}
w=Fn32948(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn35425(m,w,c-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A= *_i32(a,uint32(b)+12)
f=A+25867232
c:C=int32(*_i8(a,uint32(f)))
m.G0=b+16
return C
d:d=12
g=b+d
if 0<=l2{goto k
}
h=1
o=base.I32_div_s(l2+h,d)
e=o-h
l:if g!=0{goto m
}
n:c=e+l1
goto e
k:n=base.I32_div_s(l2,d)
e=n
goto l
m: *_i32(a,uint32(g))=l2-d*e
goto n
b:B= *_i32(a,uint32(b)+12)
D=base.I64_rem_s(base.I64_extend_i32_s(c)*25+11,int64(33))
if 7<D{goto o
}
k=25867232
p:f=B+k
goto c
f:i=1502
goto g
a:return 0
h:u= *_i32(a,uint32(b)+12)
f=u+25867244
goto c
i:j=1502
goto j
o:k=25867244
goto p
}
func Fn32955(m*base.Module){a:=m.M
var e,r,c,h,s,t,u,b,v,w,x,y,z,k,d,A int32
var f,B,l,n,C,D,i,E,F,G,H,I,J,K,L int32
var N,O,o,P int64
var g,p,q,j,Q float64
_,_,_=w,A,K
e=0
r=m.G0
c=r-288
m.G0=c
*_i32(a,uint32(c)+284)=e
h=Fn34401(m,c+12,8766375,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn33573(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=Fn31666(m,c+48,t,h,c+284)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=25866612
w=Fn34397(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+284)
if y<=0{goto d
}
e:K=Fn31667(m,b)
a=m.M
L=m.ExcPending
if L==0{m.G0=c+288
return
}
a:return
d:z=m.G0
k=16
d=z-k
m.G0=d
A=Fn37732(m,d)
a=m.M
N= *_i64(a,uint32(d))
O= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
P=base.I64_div_s(O,o)
g=base.F64_convert_i64_s(N*o+P)
f=c+284
B= *_i32(a,uint32(f))
if B<=0{goto f
}
b:Fn31703(m,b,1,-80,c+284)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Q=Fn31681(m,b,c+284)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[206]))=Q
I=Fn31686(m,b,1,c+284)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[207]))=I
goto e
g: *_i32(a,uint32(f))=1
goto b
f:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto h
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto i
}
C=Fn34592(m,g)
a=m.M
if C!=0{goto g
}
D=int32(*_u8(a,uint32(b)+140))
j=g
i=D
c: *_f64(a,uint32(b)+128)=j
E=i&240|9
*_u8(a,uint32(b)+140)=uint8(E)
base.MemoryFill(m,b+4,int32(0),int32(120))
F=2
*_u8(a,uint32(b)+124)=uint8(F)
goto b
h:l=int32(*_u8(a,uint32(b)+140))
if l&16!=0{j=p
i=l
goto c
}
*_i32(a,uint32(f))=1
goto b
i:n=int32(*_u8(a,uint32(b)+140))
if n&16!=0{j=q
i=n
goto c
}
*_i32(a,uint32(f))=1
goto b
}
func Fn32970(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var s,t,f,u,v,g,h,w,x,i,j,k,y,l,z,A int32
var b int32
var c,e,n,d,o float64
var p,q,r int64
s=int32(*_u8(a,uint32(l0)+120))
if s!=0{goto c
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l1)&9223372036854775807){goto d
}
if base.F64_lt(l1,float64(0))!=0{goto e
}
c=l1
f:if base.F64_eq(base.F64_abs(c),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto g
}
if base.F64_ne(c,base.F64_floor(c))!=0{goto h
}
i:k= *_i32(a,uint32(l0)+92)
if k!=0{b=k
goto a
}
e=base.F64_add(c,float64(0.5))
y=Fn34592(m,e)
a=m.M
if y!=0{goto j
}
n=float64(-1.8014398509481984e+16)
if base.F64_lt(e,n)!=0{d=n
goto b
}
if base.F64_gt(e,float64(1.8014398509481984e+16))==0{d=e
goto b
}
d=float64(1.8014398509481984e+16)
b:l=base.F64_lt(d,float64(0))
if l!=0{goto k
}
o=d
l:p=base.I64_trunc_sat_f64_s(base.F64_floor(o))
if l!=0{goto m
}
q=p
n:r=q
o:z=Fn32967(m,l0,r)
a=m.M
A=m.ExcPending
if A!=0{goto p
}
b=z
a:return b
c:t=Fn32968(m,l0,l1)
a=m.M
return t
d:f= *_i32(a,uint32(l0)+100)
if f!=0{b=f
goto a
}
u= *_i32(a,uint32(l0)+104)
v= *_i32(a,uint32(u)+176)
return v
e:g= *_i32(a,uint32(l0)+80)
if g!=0{b=g
goto a
}
c=base.F64_neg(l1)
goto f
g:h= *_i32(a,uint32(l0)+96)
if h!=0{b=h
goto a
}
w= *_i32(a,uint32(l0)+104)
x= *_i32(a,uint32(w)+172)
return x
h:if base.F64_lt(c,float64(1))!=0{goto q
}
r:j= *_i32(a,uint32(l0)+84)
if j!=0{b=j
goto a
}
goto i
q:i= *_i32(a,uint32(l0)+88)
if i!=0{b=i
goto a
}
goto r
j:r=0
goto o
k:o=base.F64_neg(d)
goto l
m:q=0-p
goto n
p:return 0
}
func Fn33174(m*base.Module)int32{a:=m.M
var i,j,k,c,l,n,o,b,e,f,g,d,p,q,r,h int32
var s int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
c= *(*int32)(unsafe.Add(a,_consts[208]))
if c!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[209]))=0
b= *(*int32)(unsafe.Add(a,_consts[210]))
if b!=0{goto f
}
g:h=0
*(*int32)(unsafe.Add(a,_consts[211]))=h
*(*int32)(unsafe.Add(a,_consts[212]))=h
s=m.G0
m.G0=s+32
return 1
c:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o==0{*(*int32)(unsafe.Add(a,_consts[208]))=0
goto e
}
a:return 0
f:e=b-4
f= *_i32(a,uint32(e))
if f!=0{goto h
}
b:Fn33742(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[210]))=0
goto g
h:g=36
d=f*g+b-g
i:p=Fn34397(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=p{d=d-36
goto i
}
goto b
goto b
}
func Fn33291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,r,s,t,u,i,v,w,j,k,l,x,f,g,y,h int32
var c,n,d,b,z,o,A,B,C,e,D,E,p,F,G,H int32
var I int32
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+132)
i=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,l3)
a=m.M
v=m.ExcPending
if v!=0{goto e
}
if l1!=0{goto a
}
if i==256{goto a
}
w= *_i32(a,uint32(l2)+8)
j=int32(*_i16(a,uint32(l2)+4))
if j<0{goto g
}
k=j>>5
h:if k<=0{goto a
}
l=0
x= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<l{goto i
}
g=f>>5
j:if uint32(g)<=uint32(l){d=65535
goto b
}
y= *_i32(a,uint32(l2)+16)
if f&2!=0{goto k
}
h=y
l:c=int32(*_u16(a,uint32(h+0)))
if c&63488!=55296{d=c
goto b
}
if c&1024==0{goto m
}
d=c
b:b=d
n:if uint32(b)<=55295{goto o
}
if uint32(b)<=65535{goto p
}
if 1114111<uint32(b){e=4756
goto c
}
B=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[213])))
C=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+B<<1)+uint32(_consts[214])))
e=b&31+C<<2
c:D=int32(*_u16(a,uint32(e<<1)+uint32(_consts[214])))
if base.B2i32(D&31==2)==0{goto a
}
E= *_i32(a,uint32(l3))
if 0<E{goto a
}
p= *_i32(a,uint32(l0)+264)
if p==0{goto a
}
switch i-258{case 0:goto d
case 1:goto q
case 2:goto r
default:}
a:I=m.G0
m.G0=I+32
return
f:base.Wasm_trap_unreachable()
for{}
e:return
g:k=w
goto h
i:g=x
goto j
k:h=l2+6
goto l
m:if 1==g{d=c
goto b
}
n=int32(*_u16(a,uint32(h+2)))
if n&64512!=56320{d=c
goto b
}
b=c<<10+n-56613888
goto n
o:z=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[214])))
e=b&31+z<<2
goto c
p:if uint32(b)<56320{goto s
}
o=0
t:A=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+o)+uint32(_consts[214])))
e=b&31+A<<2
goto c
s:o=640
goto t
d:Fn35582(m,l2,p,l0+128,768)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
goto a
r:G=int32(*_u8(a,uint32(l0)+262))
if G==0{goto a
}
goto d
q:F=int32(*_u8(a,uint32(l0)+261))
if F!=0{goto d
}
goto a
goto a
}
func Fn33356(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,f,c,g,h,d,b,e,n,i,o,p,q,r int32
var s int32
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
if l1==0{goto a
}
if l2<=0{goto a
}
f= *_i32(a,uint32(l0)+16)
if 0<f{goto c
}
d=l1
b=l2
d:e= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=e+b
n= *_i32(a,uint32(l0)+4)
i=e+n
if i==d{goto a
}
o= *_i32(a,uint32(l0)+8)
if b<=o-e{goto e
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+20)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,l0,d,b,e)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
a:s=m.G0
m.G0=s+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=f-l2
g=0
if g<c{goto g
}
h=g
h: *_i32(a,uint32(l0)+16)=h
if 0<=c{goto a
}
d=l1+f
b=0-c
goto d
g:h=c
goto h
e:if b==0{goto a
}
base.MemoryCopy(m,i,d,b)
goto a
f:return
}
func Fn33426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var k,l,f,g,h,i,n,j,d,e,o,b,c,p,q,r int32
var s int32
if 12<=uint32(l3){goto c
}
if l2&3==0{goto d
}
i=int32(*_i8(a,uint32(l3)+uint32(_consts[217])))
if l3!=0{d=i
e=0
goto a
}
b=i
c=31
b:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+84)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,b,c,l8)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
return r
c: *_i32(a,uint32(l8))=1
return-1
a:o=int32(*_i8(a,uint32(e+l3)+uint32(_consts[215])))
b=d
c=o
goto b
f:n=base.I32_rem_s(l2,int32(400))
if n!=0{goto g
}
j=12
h:d=g
e=j
goto a
d:k=base.I32_rem_s(l2,int32(100))
if k==0{goto i
}
h=int32(*_i8(a,uint32(l3)+uint32(_consts[216])))
if l3!=0{d=h
e=12
goto a
}
b=h
c=31
goto b
i:l=base.I32_rem_s(l2,int32(400))
if l!=0{goto j
}
f=12
k:g=int32(*_i8(a,uint32(l3+25843488+f)))
if l3!=0{goto f
}
b=g
c=31
goto b
j:f=0
goto k
g:j=0
goto h
e:return 0
}
func Fn33579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,ad,d,ae,s,af,B,i,j,C,ag,t,k,u,D,E int32
var F,e,ah,G,ai,v,w,H,I,x,J,y,K,L,N,O int32
var P,f,g,aj,z,Q,ak,b,c,l,al,R,S,T,U,V int32
var n,o,W,p,am,X,q,an,Y,A,Z,ao,aa,ap,ab,ac int32
var r int32
h=0
ad=m.G0
d=ad-16
m.G0=d
*_u8(a,uint32(l1))=uint8(h)
ae= *_i32(a,uint32(l3))
if h<ae{r=h
goto c
}
s=0
af= *_i32(a,uint32(l0)+8)
B=int32(*_i16(a,uint32(l0)+4))
if B<s{goto e
}
i=B>>5
f:j=11
C=int32(*_u16(a,uint32(l0)+4))
if C&1!=0{f=255
goto a
}
ag= *_i32(a,uint32(l0)+8)
t=base.I32_extend16_s(C)
if t<0{goto g
}
k=t>>5
h:if s<k{goto i
}
u=k
j:D=k-u
if i<D{goto k
}
E=D
l:F=0
if F<=i{goto m
}
e=F
n:ah= *_i32(a,uint32(l0)+16)
G=25885264
ai=base.B2i32(e<j)
v=base.B2i32(j<e)-ai
if e<j{goto o
}
w=j
p:if w<=0{f=v
goto a
}
if t&2!=0{goto q
}
H=ah
r:I=u<<1+H
if I==G{f=v
goto a
}
x=I
J=w+1
y=G
s:K=int32(*_u16(a,uint32(x)))
L=int32(*_u16(a,uint32(y)))
if K==L{goto t
}
f=int32(uint32(K-L)>>15)|1
a: *_i32(a,uint32(d)+8)=25885264
if base.I32_extend8_s(f)!=0{goto u
}
v: *_i32(a,uint32(l3))=1
r=h
c:m.G0=d+16
return r
e:i=af
goto f
g:k=ag
goto h
i:u=s
goto j
k:E=i
goto l
m:e=E
goto n
o:w=e
goto p
q:H=l0+6
goto r
t:N=2
O=1
P=J-O
if O<P{x=x+N
J=P
y=y+N
goto s
}
f=v
goto a
w:z=0
x:Q=z+2
ak=int32(*_u16(a,uint32(g+z)))
if ak!=0{z=Q
goto x
}
b=(Q-2)>>1
if b<l2{goto y
}
c=l2
z:if c<=0{goto d
}
if c&1!=0{goto A
}
T=g
U=l1
V=c
B:if c==1{goto d
}
n=T
o=U
W=V+2
C:p=int32(*_u16(a,uint32(n)))
if uint32(p)<=127{goto D
}
E:X=0
F: *_u8(a,uint32(o))=uint8(X)
q=int32(*_u16(a,uint32(n+2)))
if uint32(q)<=127{goto G
}
H:Y=0
I: *_u8(a,uint32(o+1))=uint8(Y)
A=2
Z=W-A
if A<Z{n=n+4
o=o+A
W=Z
goto C
}
d:if l2<b{goto J
}
if l3==0{goto b
}
if b<0{goto b
}
ao= *_i32(a,uint32(l3))
if 0<ao{goto b
}
if b<l2{goto K
}
if l2==b{goto L
}
ab=15
M:ac=ab
N: *_i32(a,uint32(l3))=ac
b:r=b
goto c
u: *_i32(a,uint32(d)+12)=0
g=Fn33585(m,l0,d+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto O
}
if g!=0{goto w
}
goto v
O:return 0
y:c=b
goto z
A:l=int32(*_u16(a,uint32(g)))
if uint32(l)<=127{goto P
}
Q:R=0
R: *_u8(a,uint32(l1))=uint8(R)
S=1
T=g+2
U=l1+S
V=c-S
goto B
P:al= *_i32(a,uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[218]))
if int32(uint32(al)>>(uint(l)%32))&1!=0{R=l
goto R
}
goto Q
D:am= *_i32(a,uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[218]))
if int32(uint32(am)>>(uint(p)%32))&1!=0{X=p
goto F
}
goto E
G:an= *_i32(a,uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[218]))
if int32(uint32(an)>>(uint(q)%32))&1!=0{Y=q
goto I
}
goto H
J: *_i32(a,uint32(l3))=15
r=b
goto c
K:aa=0
*_u8(a,uint32(l1+b))=uint8(aa)
ap= *_i32(a,uint32(l3))
if ap== -124{ac=aa
goto N
}
goto b
L:ab= -124
goto M
}
func Fn33776(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,y,l,z,A,B,C,D,d,E,n,F,G,H,I,J int32
var o,K,p,L,q,f,N,g,r,O,s,P,Q,R,S,T int32
var b,t,U,V,h,W,X,Y,i,j,k,u,v,c int32
var w,x float64
e=0
if l0==l1{goto c
}
y= *_i32(a,uint32(l0))
l=4
z= *_i32(a,uint32(y-l))
A= *_i32(a,uint32(z)+4)
B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(B-l))
D= *_i32(a,uint32(C)+4)
if A!=D{c=e
goto a
}
d=0
if l0==l1{goto d
}
E= *_i32(a,uint32(l0))
n=4
F= *_i32(a,uint32(E-n))
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(H-n))
J= *_i32(a,uint32(I)+4)
if G!=J{b=d
goto b
}
o=int32(*_u16(a,uint32(l0)+8))
if o&1!=0{goto e
}
p=int32(*_u16(a,uint32(l1)+8))
if p&1!=0{b=d
goto b
}
L= *_i32(a,uint32(l0)+12)
q=base.I32_extend16_s(o)
if q<0{goto f
}
f=q>>5
g:N= *_i32(a,uint32(l1)+12)
g=base.I32_extend16_s(p)
if g<0{goto h
}
r=g>>5
i:if f!=r{b=d
goto b
}
O= *_i32(a,uint32(l1)+20)
if g&2!=0{goto j
}
s=O
k:P=Fn35533(m,l0+4,s,f)
a=m.M
if P==0{b=d
goto b
}
l:Q= *_i32(a,uint32(l0)+68)
R= *_i32(a,uint32(l1)+68)
if Q!=R{b=d
goto b
}
S= *_i32(a,uint32(l0)+72)
T= *_i32(a,uint32(l1)+72)
b=base.B2i32(S==T)
b:t=b
m:if t==0{c=e
goto a
}
U= *_i32(a,uint32(l0)+76)
V= *_i32(a,uint32(l1)+76)
if U!=V{c=e
goto a
}
h= *_i32(a,uint32(l0)+80)
W= *_i32(a,uint32(l1)+80)
if h!=W{c=e
goto a
}
if h<=0{c=1
goto a
}
X= *_i32(a,uint32(l1)+84)
Y= *_i32(a,uint32(l0)+84)
i=Y
j=X
k=h-1
n:w= *_f64(a,uint32(i))
x= *_f64(a,uint32(j))
u=base.F64_eq(w,x)
if base.F64_ne(w,x)!=0{c=u
goto a
}
v=8
if k!=0{i=i+v
j=j+v
k=k-1
goto n
}
c=u
a:return c
c:return 1
d:t=1
goto m
e:K=int32(*_u16(a,uint32(l1)+8))
if K&1!=0{goto l
}
b=d
goto b
f:f=L
goto g
h:r=N
goto i
j:s=l1+10
goto k
}
func Fn33815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,b,l,c,g,n,e,o,p,q,r,s,d,f,h,t int32
var u,i,v,w,x,j,y,z,A int32
_=z
k=m.G0
b=k-96
m.G0=b
l= *_i32(a,uint32(l5))
if l<=0{goto g
}
h:m.G0=b+96
return
g: *_i32(a,uint32(b)+28)=l2
c=b+32
g=base.B2i32(l3== -1)
n=8
*_u16(a,uint32(c)+4)=uint16(n)
*_i32(a,uint32(c))=26254004
e= *_i32(a,uint32(b+28))
if e==0{goto i
}
if l3< -1{goto a
}
if base.B2i32(g==0)&base.B2i32(l3== -1)!=0{goto a
}
if g==0{goto b
}
if l3== -1{goto b
}
p=int32(*_u16(a,uint32(e+l3<<1)))
if p!=0{goto a
}
d=l3
f=8
c:if d<=1023{goto j
}
*_i32(a,uint32(c)+8)=d
h=f| -32
k: *_i32(a,uint32(c)+16)=e
*_u16(a,uint32(c)+4)=uint16(h)
*_i32(a,uint32(c)+12)=d+base.B2i32(g!=0)
d:t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+12)=t
*_i32(a,uint32(b)+24)= -1
*_i32(a,uint32(b)+16)=25935596
if l4!=0{goto l
}
i=0
m: *_i32(a,uint32(b)+20)=i
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+44)
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,l0,c,l1,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
j= *_i32(a,uint32(b)+24)
if j== -1{goto n
}
if l4!=0{goto o
}
p: *_i32(a,uint32(l5))=9
f:z=Fn35521(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto e
}
goto h
i:o=2
*_u16(a,uint32(c)+4)=uint16(o)
goto d
b:if l3!= -1{d=l3
f=8
goto c
}
r=Fn35766(m,e)
a=m.M
s=int32(*_u16(a,uint32(c)+4))
d=r
f=s
goto c
a:q=1
*_u16(a,uint32(c)+4)=uint16(q)
*_i64(a,uint32(c)+12)=0
goto d
j:h=f&31|d<<5
goto k
l:u= *_i32(a,uint32(l4))
i=u
goto m
e:return
n:if l4==0{goto f
}
y= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=y
goto f
o: *_i32(a,uint32(l4))=j
goto p
}
func Fn34166(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,e,i,f,j,k,l,b,d,g,n,o,p,q int32
_=j
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(l0))=25894384
e=Fn35514(m,l0+4,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
f=0
*_i32(a,uint32(l0)+72)=f
*_i32(a,uint32(l0)+68)=l2
*_u16(a,uint32(c)+14)=uint16(f)
j=Fn35502(m,e,c+14,f,1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l0)+12)
b=int32(*_i16(a,uint32(l0)+8))
if b<0{goto d
}
d=b>>5
e:g=d-1
if g!=0{goto c
}
if b&1==0{goto c
}
n=int32(*_u8(a,uint32(e)+4))
if n&1!=0{goto f
}
a:m.G0=c+16
return l0
b:return 0
c:if d==0{goto a
}
if d<=1024{goto g
}
*_i32(a,uint32(l0)+12)=g
q=b|65504
*_u16(a,uint32(l0)+8)=uint16(q)
goto a
d:d=l
goto e
f:o=2
*_u16(a,uint32(e)+4)=uint16(o)
goto a
g:p=b&31|g<<5
*_u16(a,uint32(l0)+8)=uint16(p)
goto a
}
func Fn34250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,g,h,e,f,i,b,c,o,p,q,r,j,d,s,t int32
var k,l,u int32
n=l1
g= *_i32(a,uint32(l0)+24)
if g!=0{goto b
}
c:u= *_i32(a,uint32(l0)+32)
return u
b:h= *_i32(a,uint32(l0)+32)
e=h+1
f= *_i32(a,uint32(l0)+28)
if f<=h{goto d
}
k=f
l=g
e: *_i32(a,uint32(l0)+32)=e
*_u8(a,uint32(l+(k-e)))=uint8(n)
goto c
d:i=f
f:b=i<<1
if b<=e{i=b
goto f
}
c=Fn34278(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto g
}
j= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+32)
if d!=0{goto h
}
i:Fn34280(m,j)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+24)=c
k=b
l=c
goto e
}
a:return 0
g:p= *_i32(a,uint32(l0)+24)
Fn34280(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
*_i32(a,uint32(l0)+24)=c
r= *_i32(a,uint32(l0)+32)
return r
h:s= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,c+(b-d),j+(s-d),d)
goto i
}
func Fn34456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,b,f,c,g,h,i,j int32
var d,k,l,n int64
e=m.G0
b=e-48
m.G0=b
f= *_i32(a,uint32(l5))
if 0<f{goto a
}
g=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(b)+44)=g
*_i32(a,uint32(b)+40)=l2
h=Fn37997(m,l3)
a=m.M
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=l3
i=Fn37997(m,l4)
a=m.M
*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=l4
k= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+16)=k
l= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+8)=l
n= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=n
Fn34455(m,l0,l1,b+16,b+8,b,1,l5)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+48
return
a:d=0
*_i64(a,uint32(l0)+12)=d
c=9844351
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=9005765
*_i64(a,uint32(l0)+20)=d
goto c
b:return
}
func Fn34501(m*base.Module,l0 int32)int32{a:=m.M
var d,h,i,j,b,k,l,n,o,p,q,e,r,s,t,f int32
var g,u,v,w,x,c int32
d=0
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=0
k= *(*int32)(unsafe.Add(a,_consts[219]))
if k==2{goto b
}
l=Fn35370(m,28250084)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn34495(m,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[221]))=o
Fn34999(m,15,22369)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[220]))=e
Fn35371(m,28250084)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=e
e:if 0<f{c=d
goto c
}
g= *(*int32)(unsafe.Add(a,_consts[221]))
u= *_i32(a,uint32(g)+16)
v= *_i32(a,uint32(u)+40)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,g+16,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
c:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
b:s= *(*int32)(unsafe.Add(a,_consts[220]))
if 0<s{c=d
goto c
}
t= *_i32(a,uint32(b)+12)
f=t
goto e
a:return 0
}
func Fn34666(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,e,k,l,n,c,d,f,o,p,q,r,s int32
var t,u,v,w int32
var g int64
_,_,_=p,r,v
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-16
m.G0=b
e= *_i32(a,uint32(l0)+260)
if e==l0+264{goto b
}
if e==0{goto b
}
k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b: *_i32(a,uint32(l0)+260)=l1
c=0
*_i32(a,uint32(b)+12)=c
d= *_i32(a,uint32(l0)+240)
*_u16(a,uint32(d)+536)=uint16(c)
*_i32(a,uint32(d)+24)=c
*_i32(a,uint32(d)+20)=c
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
f= *_i32(a,uint32(l0)+244)
g=0
*_i64(a,uint32(f)+28)=g
*_i32(a,uint32(f)+24)= -1
*_i64(a,uint32(f)+36)=g
Fn24989(m,f+4)
a=m.M
if l1!=0{goto e
}
c:p=Fn35804(m,l0+112,0,0,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+40)
v=m.T0[u].(func(*base.Module,int32)int32)(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
g:r=Fn35805(m,l0+112,l1,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
e:o= *_i32(a,uint32(l1)+12)
if o==0{goto g
}
goto c
goto c
}
func Fn34958(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,o,c,f,g,b,d,p,e,i,q,r,j,s,t,k int32
var l,n,u,v,w,x int32
h= *_i32(a,uint32(l0)+84)
if h!=0{goto d
}
e:x= *_i32(a,uint32(l0)+92)
return x
d:o= *_i32(a,uint32(l0)+92)
c=o+l2
f= *_i32(a,uint32(l0)+88)
if f<c{goto f
}
k=h
l=f
g: *_i32(a,uint32(l0)+92)=c
if l2<=0{goto a
}
n=l2<<1
if n==0{goto a
}
base.MemoryCopy(m,k+(l-c)<<1,l1,n)
a:u= *_i32(a,uint32(l0)+92)
return u
h:v= *_i32(a,uint32(l0)+84)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i64(a,uint32(l0)+84)=0
goto e
f:g=f
i:b=g<<1
if b<=c{g=b
goto i
}
d=Fn34278(m,g<<2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if d==0{goto h
}
e= *_i32(a,uint32(l0)+92)
i=1
q= *_i32(a,uint32(l0)+84)
r= *_i32(a,uint32(l0)+88)
if e<=0{goto c
}
j=e<<1
if j==0{goto c
}
base.MemoryCopy(m,d+(b-e)<<(uint(i)%32),q+(r-e)<<(uint(i)%32),j)
c:s= *_i32(a,uint32(l0)+84)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+84)=d
k=d
l=b
goto g
}
b:return 0
}
func Fn34991(m*base.Module,l0 int32)int32{c:=m.M
var e,d,f,g,h,i,a,j,k,l,b int32
e=65535
d= *(*int32)(unsafe.Add(c,uint32(l0)+8))
f= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if d<f{b=e
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if g<=d{b=e
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(l0)+20))
i=h+d<<1
a=int32(*(*uint16)(unsafe.Add(c,uint32(i))))
if a&63488!=55296{b=a
goto a
}
if a&1024==0{goto b
}
if d<=f{b=a
goto a
}
l=int32(*(*uint16)(unsafe.Add(c,uint32(i-2))))
if l&64512!=55296{b=a
goto a
}
b=a+l<<10-56613888
a:return b
b:j=d+1
if j==g{b=a
goto a
}
k=int32(*(*uint16)(unsafe.Add(c,uint32(h+j<<1))))
if k&64512!=56320{b=a
goto a
}
return a<<10+k-56613888
}
func Fn35334(m*base.Module,l0 int32)int32{h:=m.M
var i,j,o,b,a,k,c,l,d,e,n,f,g int32
i=0
j= *(*int32)(unsafe.Add(h,uint32(l0)+4))
if j==i{goto b
}
o= *(*int32)(unsafe.Add(h,uint32(l0)))
b=o
a=i
k=j
c:c=int32(*(*uint8)(unsafe.Add(h,uint32(b))))
if c!=45{goto d
}
l=0
if 2<uint32(a-4){f=a
g=l
goto a
}
d=l
e:e=1
n=k-e
if n!=0{b=b+e
a=d
k=n
goto c
}
f=d
g=e
a:return g&base.B2i32(uint32(f-4)<3)
b:return 0
d:if uint32((c-48)&255)<10{goto f
}
switch c&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:f=a
g=0
goto a
}
f:d=a+1
goto e
}
func Fn35448(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,j,k,c,l,n,o,p,q,d,e,r,s int32
var f,t int32
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+48)
if g|h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)+20))
if i&1!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(b))
if j==0{goto c
}
n= *_i32(a,uint32(l0)+16)
o=Fn35405(m,l0,n+1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto a
}
q= *_i32(a,uint32(l0)+16)
d=q<<2
if d!=0{goto d
}
e:r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(r))=0
s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=s+1
f:f= *_i32(a,uint32(l0)+36)
if f==0{goto a
}
Fn34280(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i64(a,uint32(l0)+36)=0
a:return l0
c:k= *_i32(a,uint32(l0)+16)
c=k<<2-4
if c!=0{goto g
}
h:l= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=l-1
goto f
g:base.MemoryCopy(m,b,b+4,c)
goto h
b:return 0
d:e= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,e+4,e,d)
goto e
}
func Fn35482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,b,f,g,h,i,c,j,k,l,n,o,p int32
var d int64
_=o
e=m.G0
b=e-112
m.G0=b
f= *_i32(a,uint32(l4))
if 0<f{goto b
}
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+48)
if g|h!=0{goto d
}
i=2
*_u16(a,uint32(b)+52)=uint16(i)
*_i32(a,uint32(b)+48)=26254004
c=b+28
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=l1
d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b)+20)=d
Fn35484(m,l0,c,l3,b+48,1,b+8,0,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l4))
if 0<k{goto c
}
l= *_i32(a,uint32(c)+12)
if l!=0{goto e
}
Fn35478(m,l0,b+48)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c:o=Fn35521(m,b+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+112
return
d: *_i32(a,uint32(l4))=30
goto b
a:return
e: *_i32(a,uint32(l4))=65538
goto c
}
func Fn35526(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,l,i,b,n,c,e,o,g,h,j,f,k,p int32
if l1< -1{goto a
}
d=int32(*_u16(a,uint32(l0)+4))
if d&16==0{goto a
}
l= *_i32(a,uint32(l0)+12)
i=d&2
if i!=0{goto c
}
b=l
d:if l1== -1{goto e
}
if l1<b{goto f
}
j=b
g:f=j
h:if f<=1023{goto i
}
*_i32(a,uint32(l0)+8)=f
k=d| -32
j:p=k&65519
*_u16(a,uint32(l0)+4)=uint16(p)
a:return
c:b=29
goto d
e:n= *_i32(a,uint32(l0)+16)
if i!=0{goto k
}
c=n
l:if b<=0{h=c
goto b
}
e=c
m:o=int32(*_u16(a,uint32(e)))
if o==0{h=e
goto b
}
g=e+2
if uint32(g)<uint32(c+b<<1){e=g
goto m
}
h=g
b:f=(h-c)>>1
goto h
k:c=l0+6
goto l
f:j=l1
goto g
i:k=d&31|f<<5
goto j
}
func Fn35587(m*base.Module,l0 int32)int32{a:=m.M
var b,d,h,i,e,j,k,f,l,c,g int32
b=0
if l0<b{c=b
goto a
}
if uint32(l0)<=75{goto b
}
if uint32(l0)<4096{c=b
goto a
}
if uint32(l0)<=4122{goto c
}
if uint32(l0)<=16383{goto d
}
if 16397<uint32(l0){goto e
}
f=l0-16384
if 13<=uint32(f){c=b
goto a
}
l=int32(*_u8(a,uint32(f)+uint32(_consts[224])))
c=l
a:return c
e:if l0&2147483646==28672{goto f
}
g=0
g:return g
b:d=l0*12
h= *_i32(a,uint32(d)+uint32(_consts[222]))
if h==0{i= *_i32(a,uint32(d)+uint32(_consts[223]))
return i
}
return 2
c:e=l0*20
j= *_i32(a,uint32(e)+uint32(_consts[225]))
if j==0{k= *_i32(a,uint32(e)+uint32(_consts[226]))
return k
}
return 2
d:return base.B2i32(l0&12287==8192)
f:g=2
goto g
}
func Fn35614(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a int32
if l1<1620{goto b
}
b=1
if uint32(l1)<=1621{a=b
goto a
}
if uint32(l1)<1624{goto c
}
if l1==1624{a=b
goto a
}
if uint32(l1)<1756{goto d
}
if l1==1756{a=b
goto a
}
if uint32(l1)<1763{goto e
}
if l1==1763{a=b
goto a
}
if uint32(l1)<1767{goto f
}
if uint32(l1)<1769{a=b
goto a
}
if uint32(l1)<2250{goto g
}
if uint32(l1)<2252{a=b
goto a
}
if l1==2252{goto h
}
if uint32(l1)<2256{a=b
goto a
}
if uint32(l1)<2259{goto i
}
if l1==2259{a=b
goto a
}
if uint32(l1)<2291{a=0
goto a
}
return base.B2i32(l1==2291)
b:return 0
a:return a
c:return 0
d:return 0
e:return 0
f:return 0
g:return 0
h:return 0
i:return 0
}
func Fn35804(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var f,k,g,c,b,l,n,h,i,d int32
var j,e int64
f=0
k= *_i32(a,uint32(l3))
if f<k{d=f
goto a
}
if 18446744071562067967<=uint64(l2-2147483648){goto b
}
c: *_i32(a,uint32(l3))=1
return 0
a:return d
d:b=Fn35800(m,l0,0,l3)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
n= *_i32(a,uint32(l3))
if 0<n{d=b
goto a
}
*_i32(a,uint32(b)+60)=c
*_i32(a,uint32(b)+52)=26275192
*_i64(a,uint32(b)+80)=l2
*_i32(a,uint32(b)+48)=c
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+40)=0
if l2== -1{goto f
}
h=4
g: *_i32(a,uint32(b)+8)=h
j=0
if j<l2{goto h
}
e=j
i: *_i64(a,uint32(b)+16)=e
i=base.I32_wrap_i64(e)
*_i32(a,uint32(b)+44)=i
*_i32(a,uint32(b)+28)=i
d=b
goto a
b:if l2==0{goto j
}
g=l1
k:if l1!=0{goto l
}
c=g
m:if c!=0{goto d
}
goto c
j:g=26275188
goto k
l:c=l1
goto m
e:return 0
f:h=6
goto g
h:e=l2
goto i
}
func Fn35932(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,r,i,j,s,d,e,k,b,l,n,o,f,g,p int32
var q,t int32
c=0
if c<=l2{goto a
}
Fn37790(m,9436163,9125825,343,9006079)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:if l1==0{goto c
}
r= *_i32(a,uint32(l0))
if l2<r{goto d
}
j=l1-1
s= *_i32(a,uint32(l0+j<<2))
if l2<=s{goto e
}
p=l1
q=c
f: *_i32(a,uint32(l3))=p
return q
c:h=0
*_i32(a,uint32(l3))=h
return h
d:i=0
*_i32(a,uint32(l3))=i
return i
e:d=c
e=j
g:k=2
b=base.I32_div_s(d+e,k)
l= *_i32(a,uint32(l0+b<<(uint(k)%32)))
if l2<l{goto h
}
if l2<=l{goto i
}
n=b+1
o=n
f=n
g=e
j:if f<=g{d=f
e=g
goto g
}
p=o
q=0
goto f
h:o=b
f=d
g=b-1
goto j
i: *_i32(a,uint32(l3))=b
return 1
b:return 0
}
func Fn36195(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,b,f,s,g,Q,o,R,S,T,U,c,h,t int32
var i,V,p,W,w,X,Y,x,Z,y,z,aa,A,ab,ac,B int32
var ad,ae,af,d,j,u,k,ag,q,ah,C,ai,aj,D,ak,E int32
var F,al,am,G,an,ao,ap,e,l,v,n,aq,r,ar,H,as int32
var at,I,au,J,K,av,L,aw int32
N=m.G0
O=m.G4
if N-O<65536{goto m
}
P=m.G0
m.G0=P-32
f=l0
g=l1
b=f
s=g
e: *_i32(a,uint32(b)+8)=s
Q= *_i32(a,uint32(b))
switch Q-4{case 0:goto f
case 1:goto n
case 2:goto o
case 3,4:goto p
default:}
a:aw=m.G0
m.G0=aw+32
return
m:base.Wasm_trap_unreachable()
for{}
n:B= *_i32(a,uint32(b)+12)
if B!=0{goto q
}
r:am= *_i32(a,uint32(b)+16)
if am!=3{goto a
}
G= *_i32(a,uint32(b)+20)
if G!=0{goto s
}
t:L= *_i32(a,uint32(b)+24)
if L!=0{f=L
g=b
b=f
s=g
goto e
}
goto a
f:ac= *_i32(a,uint32(b)+12)
f=ac
g=b
b=f
s=g
goto e
o:ab= *_i32(a,uint32(b)+16)
if 15<ab{goto a
}
goto f
p:o=b
u:R= *_i32(a,uint32(o)+12)
S=m.G0
T=m.G4
if S-T<65536{goto v
}
U=m.G0
m.G0=U-32
h=R
i=o
c=h
t=i
g: *_i32(a,uint32(c)+8)=t
V= *_i32(a,uint32(c))
switch V-4{case 0:goto h
case 1:goto w
case 2:goto x
case 3,4:goto y
default:}
b:aa=m.G0
m.G0=aa+32
A= *_i32(a,uint32(o)+16)
if A!=0{o=A
goto u
}
goto a
v:base.Wasm_trap_unreachable()
for{}
w:x= *_i32(a,uint32(c)+12)
if x!=0{goto z
}
A:Z= *_i32(a,uint32(c)+16)
if Z!=3{goto b
}
y= *_i32(a,uint32(c)+20)
if y!=0{goto B
}
C:z= *_i32(a,uint32(c)+24)
if z!=0{h=z
i=c
c=h
t=i
goto g
}
goto b
h:Y= *_i32(a,uint32(c)+12)
h=Y
i=c
c=h
t=i
goto g
x:X= *_i32(a,uint32(c)+16)
if 15<X{goto b
}
goto h
y:p=c
D:W= *_i32(a,uint32(p)+12)
Fn36195(m,W,p)
a=m.M
w= *_i32(a,uint32(p)+16)
if w!=0{p=w
goto D
}
goto b
z:Fn36195(m,x,c)
a=m.M
goto A
B:Fn36195(m,y,c)
a=m.M
goto C
q:ad=m.G0
ae=m.G4
if ad-ae<65536{goto E
}
af=m.G0
m.G0=af-32
j=B
k=b
d=j
u=k
i: *_i32(a,uint32(d)+8)=u
ag= *_i32(a,uint32(d))
switch ag-4{case 0:goto j
case 1:goto F
case 2:goto G
case 3,4:goto H
default:}
c:al=m.G0
m.G0=al+32
goto r
E:base.Wasm_trap_unreachable()
for{}
F:D= *_i32(a,uint32(d)+12)
if D!=0{goto I
}
J:ak= *_i32(a,uint32(d)+16)
if ak!=3{goto c
}
E= *_i32(a,uint32(d)+20)
if E!=0{goto K
}
L:F= *_i32(a,uint32(d)+24)
if F!=0{j=F
k=d
d=j
u=k
goto i
}
goto c
j:aj= *_i32(a,uint32(d)+12)
j=aj
k=d
d=j
u=k
goto i
G:ai= *_i32(a,uint32(d)+16)
if 15<ai{goto c
}
goto j
H:q=d
M:ah= *_i32(a,uint32(q)+12)
Fn36195(m,ah,q)
a=m.M
C= *_i32(a,uint32(q)+16)
if C!=0{q=C
goto M
}
goto c
I:Fn36195(m,D,d)
a=m.M
goto J
K:Fn36195(m,E,d)
a=m.M
goto L
s:an=m.G0
ao=m.G4
if an-ao<65536{goto N
}
ap=m.G0
m.G0=ap-32
l=G
n=b
e=l
v=n
k: *_i32(a,uint32(e)+8)=v
aq= *_i32(a,uint32(e))
switch aq-4{case 0:goto l
case 1:goto O
case 2:goto P
case 3,4:goto Q
default:}
d:av=m.G0
m.G0=av+32
goto t
N:base.Wasm_trap_unreachable()
for{}
O:I= *_i32(a,uint32(e)+12)
if I!=0{goto R
}
S:au= *_i32(a,uint32(e)+16)
if au!=3{goto d
}
J= *_i32(a,uint32(e)+20)
if J!=0{goto T
}
U:K= *_i32(a,uint32(e)+24)
if K!=0{l=K
n=e
e=l
v=n
goto k
}
goto d
l:at= *_i32(a,uint32(e)+12)
l=at
n=e
e=l
v=n
goto k
P:as= *_i32(a,uint32(e)+16)
if 15<as{goto d
}
goto l
Q:r=e
V:ar= *_i32(a,uint32(r)+12)
Fn36195(m,ar,r)
a=m.M
H= *_i32(a,uint32(r)+16)
if H!=0{r=H
goto V
}
goto d
R:Fn36195(m,I,e)
a=m.M
goto S
T:Fn36195(m,J,e)
a=m.M
goto U
}
func Fn36210(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,f,g,h,i,j,k,l,e,n,o,c,p int32
a=l0
d:d=0
f= *(*int32)(unsafe.Add(b,uint32(a)))
switch f{case 0:goto e
case 1:goto f
case 2:goto g
default:c=d
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto b
}
a:return c
b:p= *(*int32)(unsafe.Add(b,uint32(a)+12))
a=p
goto d
j:o= *(*int32)(unsafe.Add(b,uint32(a)+16))
if o==1{goto b
}
c=d
goto a
i:n= *(*int32)(unsafe.Add(b,uint32(a)+16))
if 3<=uint32(n){c=d
goto a
}
goto b
h:l= *(*int32)(unsafe.Add(b,uint32(a)+16))
if l<=0{c=d
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(a)+32))
if e==0{goto b
}
c=e
goto a
c:return a
e:h= *(*int32)(unsafe.Add(b,uint32(a)+16))
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
if uint32(h)<=uint32(i){c=d
goto a
}
if l1==0{goto k
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+6)))
if j&32==0{goto l
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+20)))
if k&1==0{c=d
goto a
}
goto c
f:if l1==0{goto c
}
c=d
goto a
g:if l1!=0{c=d
goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g!= -1{goto c
}
c=d
goto a
k:return a
l:return a
}
func Fn36335(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,v,l,n,w,o,p,d,q,e,f,g,r,s,t,h int32
var x,b,i,j,y,u,c int32
_=x
if uint32(l1)<=14{goto d
}
o=l1-15
if 1<uint32(o){c= -6
goto a
}
p= *_i32(a,uint32(o<<2)+uint32(_consts[229]))
d=0
q=p+4
e= *_i32(a,uint32(p))
if e!=0{goto e
}
j=d
f:if uint32(j)<uint32(e){goto g
}
u=d
h:c=u
a:return c
d:if uint32(l0)<=127{goto i
}
if l1==12{goto b
}
if l1&13==5{goto b
}
return 0
i:k=1
v=int32(*_u16(a,uint32(l0<<(uint(k)%32))+uint32(_consts[227])))
return int32(uint32(v)>>(uint(l1)%32))&k
b:l=1
n=l0&16711680
if n==9371648{c=l
goto a
}
if n!=0{goto c
}
if l0&65280!=0{goto j
}
if!(255<uint32(l0)){}
c:return 0
j:w= *_i32(a,uint32(int32(uint32(l0)>>6)&1020)+uint32(_consts[228]))
if w!=2{goto c
}
c=l
goto a
e:f=e
g=d
k:r=f+g
s=1
t=int32(uint32(r)>>(uint(s)%32))
h= *_i32(a,uint32(q+(r<<2|4)))
x=base.B2i32(uint32(h)<uint32(l0))
if uint32(h)<uint32(l0){goto l
}
b=g
m:if uint32(h)<uint32(l0){goto n
}
i=t
o:if uint32(b)<uint32(i){f=i
g=b
goto k
}
j=b
goto f
l:b=t+s
goto m
n:i=f
goto o
g:y= *_i32(a,uint32(q+j<<3))
u=base.B2i32(uint32(y)<=uint32(l0))
goto h
}
func Fn36492(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,o,g,c,p,h,d,e,q,i,r,s,t,f,j,u int32
var k,l,n int32
b=0
if l0==b{goto a
}
o=Fn18126(m,l0)
a=m.M
if o!=0{goto b
}
g=20
c:c=g
d:switch c{case 0,15,21,22,23,24,25,32,42:goto e
default:n=c
}
f:return n
e:if l0==0{goto g
}
p= *_i32(a,uint32(l0)+36)
h=p
h:if h==0{goto i
}
d=b
e=b
j:if l0==0{goto k
}
q= *_i32(a,uint32(l0)+40)
i=q+d*16800
l:r= *_i32(a,uint32(l1))
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,l2)
a=m.M
t=m.ExcPending
if t!=0{goto m
}
switch s{case 0,15,21,22,23,24,25,32,42:f=e
goto n
default:}
f=e+1
n:j=d+1
if l0==0{goto o
}
u= *_i32(a,uint32(l0)+36)
k=u
p:if uint32(j)<uint32(k){d=j
e=f
goto j
}
if f!=0{goto q
}
l=0
r:n=l
goto f
a:c=38
goto d
b:g=0
goto c
g:h=0
goto h
i:return 0
k:i=0
goto l
m:return 0
o:k=0
goto p
q:l=19
goto r
}
func Fn36650(m*base.Module,l0 int32)int32{a:=m.M
var n,b,g,h,i,e,o,j,p,c,q,f,r,s,t,u int32
var v,k,l,w,d int32
if l0==0{goto e
}
n= *_i32(a,uint32(l0)+320)
if n==0{goto f
}
g:p= *_i32(a,uint32(l0)+276)
if p!=0{goto h
}
i:c=Fn36648(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=base.B2i32(c==0)
if c==0{d=f
goto b
}
r= *_i32(a,uint32(c)+28)
Fn36628(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
switch r-3{case 0:goto j
case 1:goto k
default:case 5:goto l
}
c:v= *_i32(a,uint32(l0)+256)
if v!=1{goto i
}
d=f
b:return d
e:return 0
f:b=l0+884
if b!=0{goto m
}
d: *_i32(a,uint32(l0)+896)=0
goto g
m:g= *_i32(a,uint32(b))
if g!=26626304{goto n
}
i=256
e=Fn38022(m,i)
a=m.M
*_i32(a,uint32(b))=e
if e==0{goto o
}
o=0
*_u8(a,uint32(e))=uint8(o)
j=i
p: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=j
goto d
n:h=0
*_i32(a,uint32(b)+4)=h
*_u8(a,uint32(g))=uint8(h)
goto d
o: *_i32(a,uint32(b))=26626304
j=0
goto p
h:k=8971723
q:l=0
Fn36713(m,l0,k,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=l
goto b
l:k=9273239
goto q
a:return 0
j: *_i32(a,uint32(l0)+260)=1
goto c
k:t=Fn36651(m,l0,9115761)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<=t{goto c
}
d=f
goto b
}
func Fn36729(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,i,c,j,d,k,b,l,h,n,o,p,e,f int32
g=0
i=m.G0
c=i-272
m.G0=c
*(*int32)(unsafe.Add(a,_consts[45]))=g
j= *_i32(a,uint32(l0)+332)
d=Fn14031(m,j,l1,l2,g)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<=d{e=d
f=g
goto b
}
b= *(*int32)(unsafe.Add(a,_consts[45]))
switch b{case 0:goto d
case 1,2,3,4,5,7,8,9,10,11,12,13,14,16,17,18,19,20,21,22,23,24,25,26:goto c
case 6,27:e=d
f=b
goto b
case 15:goto e
default:}
if b!=64{goto c
}
e:Fn36713(m,l0,9444252,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=d
f=b
b: *(*int32)(unsafe.Add(a,_consts[45]))=f
m.G0=c+272
return e
a:return 0
c:n=Fn36871(m,b,c+16,256)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c))=n
Fn36713(m,l0,8623937,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=d
f=b
goto b
d:h=0
e=h
f=h
goto b
}
func Fn36758(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v int32
_,_,_,_=j,r,t,v
e=m.G0
b=e-48
m.G0=b
c=Fn18785(m,l0+24,0)
a=m.M
if c==0{goto b
}
f= *_i32(a,uint32(c)+180)
*_i32(a,uint32(b)+32)=384
d=Fn14064(m,f,268439553,b+32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d== -1{goto d
}
l=Fn37997(m,l1)
a=m.M
n=Fn14037(m,d,l1,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<0{goto e
}
t=Fn14037(m,d,9843598,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:v=Fn14042(m,d)
a=m.M
b:m.G0=b+48
return
a:return
d:h= *_i32(a,uint32(c)+180)
*_i32(a,uint32(b))=h
i= *(*int32)(unsafe.Add(a,_consts[156]))
j=Fn36870(m,i,9748070,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:p= *_i32(a,uint32(c)+180)
*_i32(a,uint32(b)+16)=p
q= *(*int32)(unsafe.Add(a,_consts[156]))
r=Fn36870(m,q,9748011,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn36818(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,f,g,j,k,l,n,e,h,i,b int32
if l1<=0{b=l0
goto a
}
d=l1
a=l0
c:f=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
g=base.I32_extend8_s(f)
if 0<=g{goto d
}
switch f-142{case 0:goto e
case 1:b=a
goto a
default:}
if d==1{b=a
goto a
}
n=int32(*(*uint8)(unsafe.Add(c,uint32(a)+1)))
if 93<uint32((n+95)&255){b=a
goto a
}
e=2
b:h=e+a
i=d-e
if 0<i{d=i
a=h
goto c
}
b=h
a:return b-l0
d:if g==0{b=a
goto a
}
e=1
goto b
e:if uint32(d)<4{b=a
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(a)+1)))
if uint32((j+88)&255)<249{b=a
goto a
}
k=int32(*(*uint8)(unsafe.Add(c,uint32(a)+2)))
if 93<uint32((k+95)&255){b=a
goto a
}
l=int32(*(*uint8)(unsafe.Add(c,uint32(a)+3)))
if 94<=uint32((l+95)&255){b=a
goto a
}
e=4
goto b
}
func Fn36828(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var g,a,e,h,b,k,l,n,d,i,j,c int32
if l1<=0{c=l0
goto a
}
g=l1
a=l0
d:e=int32(*(*int8)(unsafe.Add(f,uint32(a))))
if 0<=e{goto e
}
if uint32((e+127)&255)<13{b=2
goto c
}
if uint32((e+112)&255)<12{b=3
goto c
}
if e&-2== -100{goto f
}
h=1
g:b=h
c:if uint32(g)<uint32(b){c=a
goto a
}
if uint32(b)<=1{d=b
goto b
}
k=int32(*(*int8)(unsafe.Add(f,uint32(a)+1)))
if 0<=k{c=a
goto a
}
if b==2{d=b
goto b
}
l=int32(*(*int8)(unsafe.Add(f,uint32(a)+2)))
if 0<=l{c=a
goto a
}
if uint32(b)<4{d=b
goto b
}
n=int32(*(*int8)(unsafe.Add(f,uint32(a)+3)))
if 0<=n{c=a
goto a
}
d=b
b:i=a+d
j=g-d
if 0<j{g=j
a=i
goto d
}
c=i
a:return c-l0
e:if e!=0{d=1
goto b
}
c=a
goto a
f:h=4
goto g
}
func Fn36837(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,h,i,j,e,f,g,c int32
d=int32(*_i8(a,uint32(l0)))
if 0<=d{goto d
}
b=d&255
if 4<=l1{goto e
}
if 2<=l1{goto b
}
return-1
d:return 1
b:e= -1
if b==128{c=e
goto c
}
if b==255{c=e
goto c
}
f=int32(*_i8(a,uint32(l0)+1))
if uint32((f+-64)&255)<63{goto f
}
if-2<f{goto g
}
g=2
h:c=g
c:return c
e:h=int32(*_u8(a,uint32(l0)+1))
if 9<uint32((h-48)&255){goto b
}
if b==128{goto a
}
if b==255{goto a
}
i=int32(*_u8(a,uint32(l0)+2))
if uint32((i+1)&255)<130{goto a
}
j=int32(*_u8(a,uint32(l0)+3))
if!(10<=uint32((j-48)&255)){return 4
}
a:return-1
f:return 2
g:g= -1
goto h
}
func Fn36927(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var r,L,s,j,d,N,t,k,e,u,v,O,f,w,x,y int32
var z,b,l,A,g,c,P,h,Q,R,B,C,S,T,U,D int32
var E,V,W,X,F,G,Y,Z,aa,n,o,i,p,H,ab,ac int32
var ad,q,I,ae,J,K int32
r=l0+236
L=int32(*_u8(a,uint32(r)))
if L!=0{goto b
}
c:j=base.I32_wrap_i64(l2)
if j!=0{goto d
}
e:return
b:Fn36922(m,l0)
a=m.M
s=0
*_i32(a,uint32(l0+224))=s
*_u8(a,uint32(r))=uint8(s)
goto c
d:d=l0+224
N= *_i32(a,uint32(d))
t=l0+228
k=N
e=0
f:u= *_i32(a,uint32(t))
if u==k{goto g
}
f=k
w=u
h:x=l1+e
y=w-f
z=j-e
if uint32(y)<uint32(z){goto i
}
b=z
j:l=0
if b==l{goto a
}
A=b&3
if 4<=uint32(b){goto k
}
o=l
l:i=l0+(f+o)
p=x+o
H=A
m:ab=int32(*_u8(a,uint32(i)))
ac=int32(*_u8(a,uint32(p)))
ad=ab^ac
*_u8(a,uint32(i))=uint8(ad)
q=1
I=H-q
if I!=0{i=i+q
p=p+q
H=I
goto m
}
a:ae= *_i32(a,uint32(d))
J=ae+b
*_i32(a,uint32(d))=J
K=b+e
if uint32(K)<uint32(j){k=J
e=K
goto f
}
goto e
g:Fn36922(m,l0)
a=m.M
v=0
*_i32(a,uint32(d))=v
O= *_i32(a,uint32(t))
f=v
w=O
goto h
i:b=y
goto j
k:g=l
n:c=g+(l0+f)
P=int32(*_u8(a,uint32(c)))
h=x+g
Q=int32(*_u8(a,uint32(h)))
R=P^Q
*_u8(a,uint32(c))=uint8(R)
B=1
C=c+B
S=int32(*_u8(a,uint32(C)))
T=int32(*_u8(a,uint32(h+B)))
U=S^T
*_u8(a,uint32(C))=uint8(U)
D=2
E=c+D
V=int32(*_u8(a,uint32(E)))
W=int32(*_u8(a,uint32(h+D)))
X=V^W
*_u8(a,uint32(E))=uint8(X)
F=3
G=c+F
Y=int32(*_u8(a,uint32(G)))
Z=int32(*_u8(a,uint32(h+F)))
aa=Y^Z
*_u8(a,uint32(G))=uint8(aa)
n=g+4
if b&-4!=n{g=n
goto n
}
if A==0{goto a
}
o=n
goto l
}
func Fn36929(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,Y,b,Z,q,h,w,x,aa,y,i,z,A,B,c,r int32
var C,j,f,ab,k,ac,ad,D,E,ae,af,ag,F,G,ah,ai int32
var aj,H,I,ak,al,am,s,t,l,u,J,an,ao,ap,v,K int32
var aq,L,N,ar,d,as,O,P,Q,R,S,at,n,T,au,av int32
var U,aw,ax,V,W,ay,az,aA,g,e,aB,o,aC,aD,aE,X int32
p=0
Y=m.G0
b=Y-256
m.G0=b
base.MemoryFill(m,b,p,int32(200))
Z=0
*_u8(a,uint32(b)+236)=uint8(Z)
*_i32(a,uint32(b)+232)=32
*_i64(a,uint32(b)+224)=584115552256
q=p
h=p
b:w= *_i32(a,uint32(b)+228)
if w==q{goto c
}
y=w
i=q
d:z=l1+h
A=y-i
B=1184-h
if uint32(A)<uint32(B){goto e
}
c=B
f:r=0
if c==r{goto a
}
C=c&3
if 4<=uint32(c){goto g
}
t=r
h:l=b+(i+t)
u=z+t
J=C
i:an=int32(*_u8(a,uint32(l)))
ao=int32(*_u8(a,uint32(u)))
ap=an^ao
*_u8(a,uint32(l))=uint8(ap)
v=1
K=J-v
if K!=0{l=l+v
u=u+v
J=K
goto i
}
a:aq= *_i32(a,uint32(b)+224)
L=aq+c
*_i32(a,uint32(b)+224)=L
N=c+h
if uint32(N)<1184{q=L
h=N
goto b
}
ar=m.G0
d=ar-16
m.G0=d
as=int32(*_u8(a,uint32(b+236)))
if as!=0{goto j
}
O=b+224
P= *_i32(a,uint32(O))
Q=b+228
R= *_i32(a,uint32(Q))
if P==R{goto k
}
n=P
T=R
l:if T-1==n{goto m
}
av=6
*_u8(a,uint32(d)+15)=uint8(av)
U=1
Fn36923(m,b,d+15,n,U)
a=m.M
aw=128
*_u8(a,uint32(d)+15)=uint8(aw)
ax= *_i32(a,uint32(b+228))
V=ax-U
n:Fn36923(m,b,d+15,V,1)
a=m.M
Fn36922(m,b)
a=m.M
o:W=0
ay= *_i32(a,uint32(b+232))
Fn36924(m,b,l0,W,ay)
a=m.M
az=1
*_u8(a,uint32(b+236))=uint8(az)
*_i32(a,uint32(b+224))=W
m.G0=d+16
aA=m.G0
g=aA-16
*_i32(a,uint32(g)+12)=b
e=0
p:aB= *_i32(a,uint32(g)+12)
o=0
*_u8(a,uint32(aB+e))=uint8(o)
aC= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aC+e+1))=uint8(o)
aD= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aD+e+2))=uint8(o)
aE= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aE+e+3))=uint8(o)
X=e+4
if 256!=X{e=X
goto p
}
m.G0=b+256
return
c:Fn36922(m,b)
a=m.M
x=0
*_i32(a,uint32(b)+224)=x
aa= *_i32(a,uint32(b)+228)
y=aa
i=x
goto d
e:c=A
goto f
g:j=r
q:f=j+(b+i)
ab=int32(*_u8(a,uint32(f)))
k=z+j
ac=int32(*_u8(a,uint32(k)))
ad=ab^ac
*_u8(a,uint32(f))=uint8(ad)
D=1
E=f+D
ae=int32(*_u8(a,uint32(E)))
af=int32(*_u8(a,uint32(k+D)))
ag=ae^af
*_u8(a,uint32(E))=uint8(ag)
F=2
G=f+F
ah=int32(*_u8(a,uint32(G)))
ai=int32(*_u8(a,uint32(k+F)))
aj=ah^ai
*_u8(a,uint32(G))=uint8(aj)
H=3
I=f+H
ak=int32(*_u8(a,uint32(I)))
al=int32(*_u8(a,uint32(k+H)))
am=ak^al
*_u8(a,uint32(I))=uint8(am)
s=j+4
if c&-4!=s{j=s
goto q
}
if C==0{goto a
}
t=s
goto h
j:Fn36922(m,b)
a=m.M
goto o
k:Fn36922(m,b)
a=m.M
S=0
*_i32(a,uint32(O))=S
at= *_i32(a,uint32(Q))
n=S
T=at
goto l
m:au=134
*_u8(a,uint32(d)+15)=uint8(au)
V=n
goto n
}
func Fn37010(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,e,bD,bE,bF,P,bG,f,Q,R,bH,bI,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,u,v,p,q,ae,r,bJ,af int32
var d,b,w,x,y,z,A,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,g,au,av,h,aw,ax,i,ay,az,j,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,B,C,D,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,E,F,G,a5,a6,a7,a8,a9,ba,bb,H,I,J,bc,bd int32
var be,bf,bg,bh,K,L,N,bi,bj,bk,bK,bl,bL,bm,bM,bn int32
var bN,bo,bO,bp,bP,bq,bQ,br,bR,bs,bS,bt,bT,bu,bU,bv int32
var bV,bw,bW,bx,bX,by,bY,bZ,O,bz,s,b0,bA,bB,b1,o int32
var n,b2,t,b3,b4,b5,bC int32
var b6,b7,b8,b9,l,k int64
c=m.G0
e=c+ -64
m.G0=e
if l1!=0{*_i64(a,uint32(e)+8)=7719281312240119090
*_i64(a,uint32(e))=3684054920433006693
*_i32(a,uint32(e)+48)=0
bD= *_i32(a,uint32(l3))
*_i32(a,uint32(e)+16)=bD
b6= *_i64(a,uint32(l2))
*_i64(a,uint32(e)+52)=b6
b7= *_i64(a,uint32(l3+4))
*_i64(a,uint32(e)+20)=b7
b8= *_i64(a,uint32(l3+12))
*_i64(a,uint32(e)+28)=b8
b9= *_i64(a,uint32(l3+20))
*_i64(a,uint32(e)+36)=b9
bE= *_i32(a,uint32(l3+28))
*_i32(a,uint32(e)+44)=bE
bF= *_i32(a,uint32(l2+8))
*_i32(a,uint32(e)+60)=bF
P=base.I32_wrap_i64(l1)
if P!=0{base.MemoryFill(m,l0,int32(0),P)
}else{}
bG=m.G0
f=bG+ -64
Q= *_i32(a,uint32(c+-4))
R= *_i32(a,uint32(c+-8))
bH= *_i32(a,uint32(c+-12))
bI= *_i32(a,uint32(c+-16))
S= *_i32(a,uint32(c+-20))
T= *_i32(a,uint32(c+-24))
U= *_i32(a,uint32(c+-28))
V= *_i32(a,uint32(c+-32))
W= *_i32(a,uint32(c+-36))
X= *_i32(a,uint32(c+-40))
Y= *_i32(a,uint32(c+-44))
Z= *_i32(a,uint32(c+-48))
aa= *_i32(a,uint32(c+-52))
ab= *_i32(a,uint32(c+-56))
ac= *_i32(a,uint32(c+-60))
ad= *_i32(a,uint32(e))
u=l0
v=l0
l=l1
p=bH
q=bI
ae=0
for{if 63<uint64(l){d=u
b=v
w=ae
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
for{bJ=int32(*_u8(a,uint32(u+r)))
*_u8(a,uint32(r+f))=uint8(bJ)
af=r+1
if uint64(base.I64_extend_i32_u(af))<uint64(l){r=af
continue
}
break
break
}
d=f
b=f
w=v
}
x=Y
y=Z
z=X
A=W
ag=ad
ah=ac
ai=ab
aj=V
ak=T
al=Q
am=p
an=q
ao=S
ap=aa
aq=U
ar=R
as= -20
for{at=y+ag
g=16
au=base.I32_rotl(at^an,g)
av=au+aj
h=12
aw=base.I32_rotl(av^y,h)
ax=aw+at
i=8
ay=base.I32_rotl(ax^au,i)
az=ay+av
j=7
aA=base.I32_rotl(az^aw,j)
aB=A+ap
aC=base.I32_rotl(aB^al,g)
aD=aC+ao
aE=base.I32_rotl(aD^A,h)
aF=aE+aB
aG=aA+aF
aH=z+ai
aI=base.I32_rotl(aH^ar,g)
aJ=aI+ak
aK=base.I32_rotl(aJ^z,h)
aL=aK+aH
aM=base.I32_rotl(aL^aI,i)
aN=base.I32_rotl(aG^aM,g)
aO=x+ah
aP=base.I32_rotl(aO^am,g)
aQ=aP+aq
aR=base.I32_rotl(aQ^x,h)
aS=aR+aO
aT=base.I32_rotl(aS^aP,i)
aU=aT+aQ
aV=aN+aU
aW=base.I32_rotl(aV^aA,h)
B=aW+aG
C=base.I32_rotl(B^aN,i)
D=C+aV
aX=base.I32_rotl(D^aW,j)
aY=base.I32_rotl(aC^aF,i)
aZ=aY+aD
a0=base.I32_rotl(aZ^aE,j)
a1=a0+aL
a2=base.I32_rotl(a1^aT,g)
a3=a2+az
a4=base.I32_rotl(a3^a0,h)
E=a4+a1
F=base.I32_rotl(E^a2,i)
G=F+a3
a5=base.I32_rotl(G^a4,j)
a6=aJ+aM
a7=base.I32_rotl(a6^aK,j)
a8=a7+aS
a9=base.I32_rotl(a8^ay,g)
ba=a9+aZ
bb=base.I32_rotl(ba^a7,h)
H=bb+a8
I=base.I32_rotl(H^a9,i)
J=I+ba
bc=base.I32_rotl(J^bb,j)
bd=base.I32_rotl(aR^aU,j)
be=bd+ax
bf=base.I32_rotl(be^aY,g)
bg=bf+a6
bh=base.I32_rotl(bg^bd,h)
K=bh+be
L=base.I32_rotl(K^bf,i)
N=L+bg
bi=base.I32_rotl(N^bh,j)
bj=as+2
if bj!=0{x=bi
y=aX
z=bc
A=a5
ag=K
ah=H
ai=E
aj=G
ak=N
al=L
am=F
an=I
ao=J
ap=B
aq=D
ar=C
as=bj
continue
}
break
break
}
bk=4
bK= *_i32(a,uint32(d+bk))
bl=8
bL= *_i32(a,uint32(d+bl))
bm=12
bM= *_i32(a,uint32(d+bm))
bn=16
bN= *_i32(a,uint32(d+bn))
bo=20
bO= *_i32(a,uint32(d+bo))
bp=24
bP= *_i32(a,uint32(d+bp))
bq=28
bQ= *_i32(a,uint32(d+bq))
br=32
bR= *_i32(a,uint32(d+br))
bs=36
bS= *_i32(a,uint32(d+bs))
bt=40
bT= *_i32(a,uint32(d+bt))
bu=44
bU= *_i32(a,uint32(d+bu))
bv=48
bV= *_i32(a,uint32(d+bv))
bw=52
bW= *_i32(a,uint32(d+bw))
bx=56
bX= *_i32(a,uint32(d+bx))
by=60
bY= *_i32(a,uint32(d+by))
bZ= *_i32(a,uint32(d))
*_i32(a,uint32(b))=bZ^(K+ad)
*_i32(a,uint32(b+by))=bY^(L+Q)
*_i32(a,uint32(b+bx))=bX^(C+R)
*_i32(a,uint32(b+bw))=bW^(F+p)
*_i32(a,uint32(b+bv))=bV^(I+q)
*_i32(a,uint32(b+bu))=bU^(J+S)
*_i32(a,uint32(b+bt))=bT^(N+T)
*_i32(a,uint32(b+bs))=bS^(D+U)
*_i32(a,uint32(b+br))=bR^(G+V)
*_i32(a,uint32(b+bq))=bQ^(a5+W)
*_i32(a,uint32(b+bp))=bP^(bc+X)
*_i32(a,uint32(b+bo))=bO^(bi+Y)
*_i32(a,uint32(b+bn))=bN^(aX+Z)
*_i32(a,uint32(b+bm))=bM^(B+aa)
*_i32(a,uint32(b+bl))=bL^(E+ab)
*_i32(a,uint32(b+bk))=bK^(H+ac)
O=q+1
bz=p+base.B2i32(O==0)
if uint64(l)<=64{break
}
bB= -64
u=d-bB
v=b-bB
l=l+ -64
p=bz
q=O
ae=w
continue
break
}
if uint64(l)<=63{s=0
for{b0=int32(*_u8(a,uint32(s+b)))
*_u8(a,uint32(s+w))=uint8(b0)
bA=s+1
if uint32(bA)<uint32(base.I32_wrap_i64(l)){s=bA
continue
}
break
break
}
}else{}
*_i32(a,uint32(c+-12))=bz
*_i32(a,uint32(c+-16))=O
b1=m.G0
o=b1-16
*_i32(a,uint32(o)+12)=e
n=0
for{b2= *_i32(a,uint32(o)+12)
t=0
*_u8(a,uint32(b2+n))=uint8(t)
b3= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b3+n+1))=uint8(t)
b4= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b4+n+2))=uint8(t)
b5= *_i32(a,uint32(o)+12)
*_u8(a,uint32(b5+n+3))=uint8(t)
bC=n+4
if 64!=bC{n=bC
continue
}
break
break
}
}else{}
m.G0=e- -64
return 0
}
func Fn37173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var S,t,T,f,d,u,v,w,x,y,z,h,A,B,i,C int32
var D,j,E,F,G,H,k,l,n,o,I,J,p,K,L,N int32
var b,O,q,P,U,V,W,X,Y,Z,Q,r,s,R,aa,c int32
var ab,ac,e,ad,g,ae,af,ag,ah int32
_=ag
if l0==0{goto a
}
if l1==0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[230]))
if S==0{goto g
}
h:f= *(*int32)(unsafe.Add(a,_consts[230]))
d=0
if f==d{c=d
goto b
}
if l0==0{c=d
goto b
}
u= *_i32(a,uint32(f)+4)
if u==0{c=d
goto b
}
v= *_i32(a,uint32(f)+16)
w=base.I32_rotl(v,int32(15))
x=v^15104
y=int32(*_u8(a,uint32(l0)))
if y!=0{goto i
}
j=x
E=w
j:F= *_i32(a,uint32(f))
G=j*81
H=7
k=5
l=base.I32_rotl(G+base.I32_rotl(E+j*9,H)*k,H)*k
n=l^G+base.I32_rotl(l,int32(14))
o=n^l+base.I32_rotl(n,int32(26))
I=o^n+base.I32_rotl(o,k)
J=I^o+base.I32_rotl(I,int32(24))
p=u-1
K=J&p
L=F+K*20
N= *_i32(a,uint32(L))
if N==0{c=d
goto b
}
b=L
O=N
q=0
k:if O!=J|-2147483648{goto d
}
P= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(f)+12)
if U==0{goto e
}
if l0!=P{goto e
}
V= *_i32(a,uint32(b)+8)
if V!=0{goto e
}
W= *_i32(a,uint32(b)+12)
if W==0{goto f
}
e:X=Fn37990(m,P,l0)
a=m.M
if X!=0{goto d
}
Y= *_i32(a,uint32(b)+8)
if Y!=0{goto d
}
Z= *_i32(a,uint32(b)+12)
if Z==0{goto f
}
d:Q=q+(K+1)
if Q&p!=0{goto l
}
r=F
m:s= *_i32(a,uint32(r))
if s==0{c=d
goto b
}
R=q+1
if uint32(R)<=uint32((Q-s)&p){b=r
O=s
q=R
goto k
}
c=d
b:if c!=0{goto n
}
ac= *(*int32)(unsafe.Add(a,_consts[116]))
e=m.T0[ac].(func(*base.Module,int32)int32)(m,16)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
if e==0{goto o
}
*_i32(a,uint32(e)+12)=l4
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=l1
af= *(*int32)(unsafe.Add(a,_consts[230]))
ag=Fn15172(m,af,l0,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
a:return
g:t=Fn15163(m,10)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*(*int32)(unsafe.Add(a,_consts[230]))=t
if t==0{goto a
}
goto h
c:return
i:z=y
h=l0+1
A=x
B=w
p:i=(A+z&255)*9
C=base.I32_rotl(i+B,int32(7))*5
D=int32(*_u8(a,uint32(h)))
if D!=0{z=D
h=h+1
A=i
B=C
goto p
}
j=i
E=C
goto j
q:aa= *_i32(a,uint32(b)+16)
c=aa
goto b
f:goto q
l:r=b+20
goto m
n:ab= *_i32(a,uint32(c))
if ab!=l1{goto a
}
goto a
o:g=0
Fn37099(m,g,g,g,9768709,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
goto a
goto a
}
func Fn37390(m*base.Module,l0 int32)int64{a:=m.M
var u,b,v,f,g,i,j,d,c,k,l,n,w,o,p,x int32
var y,z int32
var A,e,B,q,r,s,C,D,E,F,G,H,I,h,t int64
u=m.G0
b=u-48
m.G0=b
v=int32(*_u8(a,uint32(l0)+7))
if v==1{A= *_i64(a,uint32(l0)+96)
t=A
}else{e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+24)=e
f=int32(*_u16(a,uint32(l0)+22))
*_i32(a,uint32(b)+12)=f&31
g=int32(*_u16(a,uint32(l0)+20))
*_i32(a,uint32(b)+8)=int32(uint32(g)>>11)
*_i32(a,uint32(b)+20)=int32(uint32(f)>>9)+80
i=5
*_i32(a,uint32(b)+4)=int32(uint32(g)>>(uint(i)%32))&63
j=1
*_i32(a,uint32(b))=g<<(uint(j)%32)&62
*_i32(a,uint32(b)+32)= -1
*_i32(a,uint32(b)+16)=int32(uint32(f)>>(uint(i)%32))&15-j
d=m.G0
c=d+ -64
m.G0=c
B=Fn37818(m,b)
a=m.M
k=d+ -16
l=d+ -12
n=d+ -8
Fn37816(m,k,l,d+-52,n)
a=m.M
w= *_i32(a,uint32(c)+12)
o= *_i32(a,uint32(c)+52)
p= *_i32(a,uint32(b)+32)
x= *_i32(a,uint32(c)+48)
if p!=x{q=base.I64_extend_i32_s(w-o)
}else{q=e
}
if 0<=p{r=q
}else{r=0
}
s=B-(r+base.I64_extend_i32_s(o))
Fn37816(m,k,l,d+-52,n)
a=m.M
C=int64(*_i32(a,uint32(c)+52))
y=Fn37813(m,s+C,d+-48)
a=m.M
if 0<=y{D= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+40)=D
E= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+32)=E
F= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+24)=F
G= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+16)=G
H= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+8)=H
I= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b))=I
h=s
}else{*(*int32)(unsafe.Add(a,_consts[45]))=61
h= -1
}
m.G0=c- -64
z=1
*_u8(a,uint32(l0)+7)=uint8(z)
*_i64(a,uint32(l0)+96)=h
t=h
}
m.G0=b+48
return t
}
func Fn37965(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,e,q,i,j,c,r,k,s,l,f,g,d,t,n int32
var u,o,v,p int32
b= *_i32(a,uint32(l0)+76)
h= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+24)
j=q-i
if uint32(e)<uint32(j){c=e
}else{c=j
}
if c!=0{if c!=0{base.MemoryCopy(m,h,i,c)
}else{}
r= *_i32(a,uint32(b))
k=r+c
*_i32(a,uint32(b))=k
s= *_i32(a,uint32(b)+4)
l=s-c
*_i32(a,uint32(b)+4)=l
f=l
g=k
}else{f=e
g=h
}
if uint32(f)<uint32(l2){d=f
}else{d=l2
}
if d!=0{if d!=0{base.MemoryCopy(m,g,l1,d)
}else{}
t= *_i32(a,uint32(b))
n=t+d
*_i32(a,uint32(b))=n
u= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=u-d
o=n
}else{o=g
}
v=0
*_u8(a,uint32(o))=uint8(v)
p= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+24)=p
*_i32(a,uint32(l0)+20)=p
return l2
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
