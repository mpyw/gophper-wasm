//go:build !arm64 && !amd64

package p271
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p270"
"math"
"unsafe"
)
func Fn133(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn369(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn138(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0-20))
if b==2{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:c= *_i32(a,uint32(l0-8))
Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,b,c,l,n,o int32
var p,q,r,s,t,u,v,w int64
d=0
e= *_i32(a,uint32(l1)+16)
switch e-3{case 0:goto c
default:b=d
case 2:goto d
case 4:goto e
case 5:goto f
case 8:goto g
case 13:goto h
case 15:goto i
}
a:c=b
b:if c!=0{goto j
}
n=Fn13568(m,l0,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto k
}
return n
h:v= *_i64(a,uint32(l1)+20)
w= *_i64(a,uint32(l1+28))
b=base.B2i32(v^6874010861743337065|(w^7310575178854198885)==0)
goto a
i:s= *_i64(a,uint32(l1)+20)
t= *_i64(a,uint32(l1+28))
u=int64(*_u16(a,uint32(l1+36)))
c=base.B2i32(s^6874010861743337065|(t^7017839073089909875)|(u^25972)==0)
goto b
g:q= *_i64(a,uint32(l1)+20)
r= *_i64(a,uint32(l1+23))
if q^7954890152741135730|(r^8315161612809040501)!=0{b=d
goto a
}
c=1
goto b
f:p= *_i64(a,uint32(l1)+20)
if p!=7809653462537629289{b=d
goto a
}
c=1
goto b
c:j=int32(*_u16(a,uint32(l1)+20))
k=int32(*_u8(a,uint32(l1+22)))
if j^28261|(k^100)!=0{b=d
goto a
}
c=1
goto b
e:h= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(l1+23))
if h^1920103779|(i^1953391986)!=0{b=d
goto a
}
c=1
goto b
d:f= *_i32(a,uint32(l1)+20)
g=int32(*_u8(a,uint32(l1+24)))
if f^1918989427|(g^116)!=0{b=d
goto a
}
c=1
goto b
j:Fn12053(m,9000617,l1+20)
a=m.M
l=m.ExcPending
if l==0{return 28089064
}
k:return 0
}
func Fn157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,b,c,l,n,o int32
var p,q,r,s,t,u,v,w int64
d=0
e= *_i32(a,uint32(l1)+16)
switch e-3{case 0:goto c
default:b=d
case 2:goto d
case 4:goto e
case 5:goto f
case 8:goto g
case 13:goto h
case 15:goto i
}
a:c=b
b:if c!=0{goto j
}
n=Fn13558(m,l0,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto k
}
return n
h:v= *_i64(a,uint32(l1)+20)
w= *_i64(a,uint32(l1+28))
b=base.B2i32(v^6874010861743337065|(w^7310575178854198885)==0)
goto a
i:s= *_i64(a,uint32(l1)+20)
t= *_i64(a,uint32(l1+28))
u=int64(*_u16(a,uint32(l1+36)))
c=base.B2i32(s^6874010861743337065|(t^7017839073089909875)|(u^25972)==0)
goto b
g:q= *_i64(a,uint32(l1)+20)
r= *_i64(a,uint32(l1+23))
if q^7954890152741135730|(r^8315161612809040501)!=0{b=d
goto a
}
c=1
goto b
f:p= *_i64(a,uint32(l1)+20)
if p!=7809653462537629289{b=d
goto a
}
c=1
goto b
c:j=int32(*_u16(a,uint32(l1)+20))
k=int32(*_u8(a,uint32(l1+22)))
if j^28261|(k^100)!=0{b=d
goto a
}
c=1
goto b
e:h= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(l1+23))
if h^1920103779|(i^1953391986)!=0{b=d
goto a
}
c=1
goto b
d:f= *_i32(a,uint32(l1)+20)
g=int32(*_u8(a,uint32(l1+24)))
if f^1918989427|(g^116)!=0{b=d
goto a
}
c=1
goto b
j:Fn12053(m,9000617,l1+20)
a=m.M
l=m.ExcPending
if l==0{return l2
}
k:return 0
}
func Fn160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
Fn13408(m,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[0]))
if b!=0{goto c
}
b:c=0
*(*int32)(unsafe.Add(a,_consts[1]))=c
return c
a:return 0
c:Fn378(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn295(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+88))
if b!=0{goto a
}
b:Fn13803(m,l0+48)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn13803(m,l0+80)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+88)=0
goto b
}
c:return
}
func Fn298(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=int64(*_i32(a,uint32(l0)+100))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return
}
func Fn301(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+88))
if b!=0{goto a
}
b:return
a:Fn13803(m,l0+80)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+88)=0
goto b
}
return
}
func Fn367(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=17{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[2])))
a=b
}else{a=8984268
}
return a
}
func Fn369(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+60)
if b!=0{goto a
}
b:Fn11415(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+60)=0
goto b
}
c:return
}
func Fn374(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11470(m,1,104)
b=m.ExcPending
if b!=0{return 0
}
base.MemoryCopy(m,a,l0,int32(104))
return a
}
func Fn377(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
b:Fn11415(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+12)=0
goto b
}
c:return
}
func Fn436(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
Fn15148(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[3]))
if b!=0{goto d
}
b:return
c:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
d:Fn13518(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn437(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
_=c
b=l0
c=27964176
d=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
*(*uint8)(unsafe.Add(a,_consts[4]))=uint8(b)
return d
}
func Fn446(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if d==0{b=a
goto a
}
e=Fn416(m,d)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
*(*int32)(unsafe.Add(c,uint32(l0)+4))=0
b=e
a:return b
b:return 0
}
func Fn455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{var b,a,c,d,e,f int32
b=0
a=Fn15558(m,l0,b,b)
c=m.ExcPending
if c!=0{goto a
}
if a==0{goto b
}
Fn15683(m,a,l1,l2,l3,l4)
d=m.ExcPending
if d!=0{goto a
}
e=Fn15550(m,a)
f=m.ExcPending
if f==0{return base.I64_extend_i32_s(e)
}
a:return 0
b:return-1
}
func Fn463(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)+8))
if c==8{d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+16)
f= *(*int32)(unsafe.Add(a,_consts[5]))
b=base.B2i32(e==f)
}else{b=0
}
return b
}
func Fn467(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)+8))
if c==8{d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+16)
f= *(*int32)(unsafe.Add(a,_consts[6]))
b=base.B2i32(e==f)
}else{b=0
}
return b
}
func Fn487(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn16556(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto b
}
c:return
}
func Fn530(m*base.Module,l0 int32,l1 int32){var a,b,c,d,e int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
m.T0[l0].(func(*base.Module,int32))(m,l1)
d=m.ExcPending
if d!=0{return
}
e=m.G0
m.G0=e+32
return
}
}
func Fn561(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l2)+8)
c= *_i32(a,uint32(l2))
d=Fn37997(m,l1)
a=m.M
Fn11556(m,l0,l1,d,b,c)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
if l0!=0{c= *(*int32)(unsafe.Add(b,uint32(l0-8)))
return c
}
a=0
d=Fn566(m,l1,l2,a,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn573(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,b,i,j int32
b:c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
e=d-1
*_i32(a,uint32(l0))=e
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=base.B2i32(f!=0)|base.B2i32(d<3)
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g+e<<2))
b=h
a:if b!=0{goto c
}
Fn19439(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return
c:Fn20024(m,b)
a=m.M
i=m.ExcPending
if i==0{goto b
}
d:return
}
func Fn596(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
_=d
b= *_i32(a,uint32(l0)+36)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+24)
d=Fn18059(m,b,c,311,l1)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn602(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b=0
c= *(*int32)(unsafe.Add(a,_consts[7]))
d= *(*int32)(unsafe.Add(a,_consts[8]))
e=Fn19134(m,l0,b,b,c,d,134)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn603(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[7]))
c= *(*int32)(unsafe.Add(a,_consts[8]))
d=Fn19136(m,l0,l1,l2,b,c)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn684(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if c==0{return 0
}
a=1
d=Fn37997(m,l0+a)
b=m.M
return d+a
}
func Fn692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,c,d,e int32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+24)
if g!=0{e=0
}else{h= *_i32(a,uint32(l1))
b=1
c=h-b
*_i32(a,uint32(l1))=c
if c!=0{d=b
}else{d=3
}
e=d
}
return e
}
func Fn696(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[9]))
if b!=l0{Fn673(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=0
*(*uint8)(unsafe.Add(a,_consts[10]))=uint8(d)
return
}
func Fn720(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int64(*(*uint32)(unsafe.Add(a,_consts[11])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn724(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
*(*int32)(unsafe.Add(a,_consts[11]))=0
b=Fn667(m,335,336)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*(*int32)(unsafe.Add(a,_consts[12]))=b
if b!=0{c=0
}else{c= -1
}
return c
}
func Fn729(m*base.Module,l0 int32)int32{a:=m.M
var i,j,d,b,f,g,k,l,n,o,h,p,e,c int32
if 15<uint32(l0){goto d
}
if int32(1)<<(uint(l0)%32)&62459==0{goto f
}
d=4
b:b=Fn38022(m,d+1)
a=m.M
if b==0{goto g
}
switch l0{case 0:goto h
case 1,8,13:goto i
default:e= -34
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 9:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 14:goto s
case 15:goto t
}
c:c=e
a:if c!=0{goto u
}
Fn38023(m,b)
a=m.M
return 0
d:d= -34
goto b
v:d=j+1
goto b
w:i= *(*int32)(unsafe.Add(a,_consts[13]))
j=Fn37997(m,i)
a=m.M
goto v
f:if l0==10{goto w
}
if l0!=11{goto d
}
d=17
goto b
q:p=Fn685(m,b,9373674)
a=m.M
e=p+1
goto c
o: *_i32(a,uint32(b))=1
c=0
goto a
e:c=h+1
goto a
p:n= *(*int32)(unsafe.Add(a,_consts[13]))
o=Fn685(m,b,n)
a=m.M
h=o
goto e
x:k= *(*int32)(unsafe.Add(a,_consts[13]))
l=Fn37997(m,k)
a=m.M
h=l
goto e
g:f= -34
if 15<uint32(l0){e=f
goto c
}
if int32(1)<<(uint(l0)%32)&62459!=0{c=4
goto a
}
if l0==10{goto x
}
if l0!=11{e=f
goto c
}
c=17
goto a
t: *_i32(a,uint32(b))=1088
c=0
goto a
i:g=0
*_i32(a,uint32(b))=g
c=g
goto a
m: *_i32(a,uint32(b))=250
c=0
goto a
l: *_i32(a,uint32(b))=2
c=0
goto a
k: *_i32(a,uint32(b))=10000000
c=0
goto a
j: *_i32(a,uint32(b))=2
c=0
goto a
r: *_i32(a,uint32(b))=20000000
c=0
goto a
n: *_i32(a,uint32(b))=10000000
c=0
goto a
s: *_i32(a,uint32(b))=1
c=0
goto a
h: *_i32(a,uint32(b))=1
c=0
goto a
u:return b
}
func Fn764(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+8)
e=Fn23011(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(e)+16)=0
b=0
Fn761(m,d+52,b,b,l0,1)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn843(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
b= *_i32(a,uint32(l0-32))
if b!=0{goto b
}
c:d=Fn15010(m,l0-88)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13600(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto c
}
a:return
}
func Fn846(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
Fn11233(m,9138593)
a=m.ExcPending
if a!=0{goto a
}
Fn11120(m,9511208)
b=m.ExcPending
if b!=0{goto a
}
Fn13408(m,l1,l0)
c=m.ExcPending
if c==0{return 0
}
a:return 0
}
func Fn852(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+68)
if b!=0{goto c
}
d:Fn11415(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto e
}
goto b
c:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto d
}
e:return
}
func Fn865(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+76))
if b==1{Fn38023(m,l1)
a=m.M
return
}
Fn11415(m,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn866(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+76))
if b==1{goto a
}
e=Fn11465(m,l1,l2,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return e
a:c=Fn11466(m,l1,l2,0)
a=m.M
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn876(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn37806(m,l0)
if a!=0{goto a
}
b:return base.B2i32(a==0)
a:b=0
Fn10898(m,b,2,8809800,b)
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn877(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn37806(m,l0)
if a!=0{goto a
}
b:return base.B2i32(a==0)
a:b=0
Fn10898(m,b,2,8809875,b)
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn882(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if e!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn887(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int64
c= *_i64(a,uint32(l1))
d= *_i64(a,uint32(l2))
b=c+d
*_i64(a,uint32(l1))=b
*_i64(a,uint32(l2)+8)=b
return 1
}
func Fn890(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,c,d int64
var f int32
e= *_i64(a,uint32(l2)+8)
b= *_i64(a,uint32(l1))
c= *_i64(a,uint32(l2))
f=base.B2i32(b==c)
if b==c{d=e
}else{d=b
}
*_i64(a,uint32(l1))=d
return f
}
func Fn920(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,c,g,d,e int32
if l0==0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if f!=0{goto a
}
a=0
c:c= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[15])))
if c!=0{goto d
}
b:d=a+16
if d!=256{a=d
goto c
}
e=0
e: *(*int32)(unsafe.Add(b,uint32(l0)+12))=e
a:return
f:e=a+27969728
goto e
d:g=Fn37990(m,c,l1)
b=m.M
if g==0{goto f
}
goto b
goto b
}
func Fn929(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+8)
b=c-1
*_i32(a,uint32(l0)+8)=b
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d+b<<2))
return e
}
func Fn992(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f int32
d= *_i32(a,uint32(l0))
Fn38023(m,d)
a=m.M
*_i32(a,uint32(l0))=0
b=l0+4
e= *_i32(a,uint32(b))
Fn38023(m,e)
a=m.M
*_i32(a,uint32(b))=0
c=l0+8
f= *_i32(a,uint32(c))
Fn38023(m,f)
a=m.M
*_i32(a,uint32(c))=0
*_i64(a,uint32(l0)+16)=0
return
}
func Fn1047(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(l0))=b
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=c+1
return
}
func Fn1064(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
_,_=a,c
a=Fn11232(m,9403849,10391936)
b=m.ExcPending
if b!=0{goto a
}
c=Fn11119(m,9511215,10391992)
d=m.ExcPending
if d==0{return 0
}
a:return 0
}
func Fn1082(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+64))
if b==1{Fn38023(m,l1)
a=m.M
return
}
Fn11415(m,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1083(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)+64))
if b==1{goto a
}
e=Fn11465(m,l1,l2,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return e
a:c=Fn11466(m,l1,l2,0)
a=m.M
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn1187(m*base.Module,l0 int32,l1 int64,l2 int32)int32{c:=m.M
var a,d,e,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if a==0{return 2
}
d=Fn11225(m,a,l1,l2)
c=m.M
e=m.ExcPending
if e!=0{return 0
}
if d!=0{b=2
}else{b=0
}
return b
}
func Fn1189(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return
a:c=Fn11207(m,b,3)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+4)=0
goto b
}
return
}
func Fn1238(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c=Fn37990(m,b,9139580)
a=m.M
if c==0{return 9582747
}
return 9582854
}
func Fn1262(m*base.Module,l0 int32){b:=m.M
var a,c int32
a=0
*(*int32)(unsafe.Add(b,uint32(l0)+4))=a
*(*int32)(unsafe.Add(b,uint32(l0)))=9844351
Fn13253(m,l0+8,a,a,1)
b=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1294(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b: *_i32(a,uint32(l0))=0
return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn1306(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a,f,g int32
c=0
if l0==c{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)))
a=e
a:if a==0{goto b
}
Fn1786(m,a,l1,0)
b=m.M
g=m.ExcPending
if g!=0{goto c
}
return 0
b:Fn1428(m,11,1)
b=m.M
f=m.ExcPending
if f==0{return-1
}
c:return 0
}
func Fn1308(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
e= *_i32(a,uint32(d))
b=e
a:if b==0{goto b
}
g= *_i32(a,uint32(b)+20)
Fn1768(m,g,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
return 0
b:Fn1428(m,11,1)
a=m.M
f=m.ExcPending
if f==0{return-1
}
c:return 0
}
func Fn1328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,j,b,k,f,c,l,g,n,h,i,o int32
d=0
if l0==d{b=d
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=d
goto a
}
j= *_i32(a,uint32(e))
b=j
a:if b==0{goto c
}
if b==0{goto d
}
f= *_i32(a,uint32(b)+12)
if f!=0{goto e
}
b:n= *_i32(a,uint32(b)+44)
h=n
f:i=h
g:Fn1768(m,i,l1,l0)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
return 0
c:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
h:return 0
d:i=0
goto g
e:c=f
i:l= *_i32(a,uint32(c)+4)
if l==14{h=c
goto f
}
g= *_i32(a,uint32(c)+24)
if g!=0{c=g
goto i
}
goto b
goto b
}
func Fn1330(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,i,b,j,f,c,k,g,h,l int32
d=0
if l0==d{b=d
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=d
goto a
}
i= *_i32(a,uint32(e))
b=i
a:if b==0{goto c
}
if b==0{goto b
}
f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
c=f
d:k= *_i32(a,uint32(c)+4)
if k==1{goto e
}
g= *_i32(a,uint32(c)+24)
if g!=0{c=g
goto d
}
b:h=0
f:Fn1768(m,h,l1,l0)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return 0
c:Fn1428(m,11,1)
a=m.M
j=m.ExcPending
if j==0{return-1
}
g:return 0
e:h=c
goto f
}
func Fn1335(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g int32
c=0
if l0==c{b=c
}else{d= *_i32(a,uint32(l0))
if d==0{b=c
}else{e= *_i32(a,uint32(d))
b=e
}
}
if b==0{Fn1428(m,11,1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return-1
}
g=int32(*_u8(a,uint32(l1)+8))
*_i32(a,uint32(b)+40)=base.B2i32(g==3)
return 0
}
func Fn1338(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+9))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1339(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+9)=uint8(e)
goto b
}
c:return 0
}
func Fn1340(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+4))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1341(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+4)=uint8(e)
goto b
}
c:return 0
}
func Fn1342(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+5))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1343(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+5)=uint8(e)
goto b
}
c:return 0
}
func Fn1344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+6))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1345(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+6)=uint8(e)
goto b
}
c:return 0
}
func Fn1346(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+7))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1347(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+7)=uint8(e)
goto b
}
c:return 0
}
func Fn1348(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:d=10401464
c:f=int32(*_u8(a,uint32(d)+10))
if f!=0{goto d
}
e=2
e: *_i32(a,uint32(l1)+8)=e
return 0
a:c= *_i32(a,uint32(b)+4)
if c!=0{d=c
goto c
}
goto b
d:e=3
goto e
}
func Fn1349(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+10)=uint8(e)
goto b
}
c:return 0
}
func Fn1351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:c=Fn1725(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn13668(m,l1)
a=m.M
f=m.ExcPending
if f==0{*_u8(a,uint32(c)+8)=uint8(e)
goto b
}
c:return 0
}
func Fn1427(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
_=c
if l2!=0{goto a
}
Fn420(m,l1)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:b= *(*int32)(unsafe.Add(a,_consts[17]))
c=Fn11970(m,b,l1,base.I64_extend_i32_u(l0))
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn1551(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l0)+43))
*_u8(a,uint32(l1))=uint8(b)
c=int32(*_u16(a,uint32(l0)+44))
*_u16(a,uint32(l1)+1)=uint16(c)
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+52)
*_i32(a,uint32(l1)+4)=e
return
}
func Fn1565(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+52)
d= *_i32(a,uint32(c))
f=m.T0[d].(func(*base.Module,int32)int64)(m,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return 0
}
func Fn1585(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=int32(*_u8(a,uint32(l0)+8))
if b==1{goto a
}
e= *_i32(a,uint32(l0))
f= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
a:c= *_i32(a,uint32(l0))
Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn1600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
e= *_i32(a,uint32(d))
b=e
a:if b==0{goto b
}
g= *_i32(a,uint32(b)+28)
Fn1768(m,g,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
return 0
b:Fn1428(m,11,1)
a=m.M
f=m.ExcPending
if f==0{return-1
}
c:return 0
}
func Fn1601(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
e= *_i32(a,uint32(d))
b=e
a:if b==0{goto b
}
g= *_i32(a,uint32(b)+24)
Fn1768(m,g,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
return 0
b:Fn1428(m,11,1)
a=m.M
f=m.ExcPending
if f==0{return-1
}
c:return 0
}
func Fn1665(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var c int32
b=Fn1671(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return 0
}
func Fn1673(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var b,c,d int32
if l0!=0{b= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(b)+4)
m.T0[c].(func(*base.Module,int32,int64,int32))(m,l0,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
*_i32(a,uint32(l2)+8)=1
return
}
func Fn1706(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l2)))
if c==l0{d=1
*(*uint8)(unsafe.Add(b,uint32(l2)+4))=uint8(d)
a=19
}else{a=0
}
return a
}
func Fn1726(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if l0!=0{goto b
}
a:b=10401464
c:return b
b:a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if a!=0{b=a
goto c
}
goto a
goto a
}
func Fn1727(m*base.Module,l0 int32)int32{c:=m.M
var a,b,d int32
if l0!=0{goto b
}
a:b=10401464
c:d=int32(*(*uint8)(unsafe.Add(c,uint32(b)+9)))
return d
b:a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if a!=0{b=a
goto c
}
goto a
goto a
}
func Fn1728(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)))
b=e
}
}
return b
}
func Fn1729(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+8))
b=e
}
}
return b
}
func Fn1732(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c-16))
if b==0{return 0
}
d= *_i32(a,uint32(b))
return d
}
func Fn1746(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
c=Fn1744(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn1440(m,c-16,0)
a=m.M
e=int32(*_u8(a,uint32(b)+8))
if e!=0{goto b
}
c:return c
a:return 0
b:Fn13803(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto c
}
func Fn1768(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
if l0==0{*_i32(a,uint32(l1)+8)=1
return
}
Fn1735(m,l0,l1,l2)
a=m.M
b=m.ExcPending
if b!=0{return
}
return
}
func Fn1770(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,c,d,e int32
_=d
if l1&1!=0{a=27972580
}else{a=27972576
}
c= *(*int32)(unsafe.Add(b,uint32(a)))
d=Fn11547(m,l0,c)
b=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn1784(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
b:return
a:Fn1767(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
d= *_i32(a,uint32(l0)+12)
Fn415(m,d)
a=m.M
e=m.ExcPending
if e==0{*_i64(a,uint32(l0)+12)=0
goto b
}
c:return
}
func Fn1789(m*base.Module,l0 int32)int32{c:=m.M
var b,a,d int32
b=l0
b:a= *(*int32)(unsafe.Add(c,uint32(b)+24))
if a!=0{goto c
}
a:return base.B2i32(a!=0)
c:d= *(*int32)(unsafe.Add(c,uint32(a)+4))
if d!=14{b=a
goto b
}
goto a
goto a
}
func Fn1790(m*base.Module,l0 int32)int32{c:=m.M
var b,a,d int32
b=l0
b:a= *(*int32)(unsafe.Add(c,uint32(b)+28))
if a!=0{goto c
}
a:return base.B2i32(a!=0)
c:d= *(*int32)(unsafe.Add(c,uint32(a)+4))
if d!=1{b=a
goto b
}
goto a
goto a
}
func Fn1792(m*base.Module)int32{b:=m.M
var c,a,d,e,f int32
c=0
a=Fn15635(m,c,c)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:e=Fn15095(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+80))=e
goto c
}
func Fn1815(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
var c int64
Fn1813(m,l0+-64)
a=m.M
b=m.ExcPending
if b!=0{return 0
}
c=int64(*_u32(a,uint32(l0-40)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return 0
}
func Fn1831(m*base.Module,l0 int32)int32{a:=m.M
var r,b,s,e,f,c,t,l,u,h,i,v,n,w,j,k int32
var x,o,g,p,d,q int32
r= *_i32(a,uint32(l0)+48)
b=r-80
Fn1813(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
e=0
f= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(l0+80))
t= *_i32(a,uint32(b)+8)
l=t&4
if l!=0{goto d
}
if uint32(f)<=uint32(c){d=e
goto a
}
w= *_i32(a,uint32(b)+16)
j=c
k=w+c<<5+8
e:x=int32(*_u8(a,uint32(k)))
if x!=0{g=j
goto b
}
o=j+1
if f!=o{j=o
k=k+32
goto e
}
d=e
a:q=d
f:return q
c:return 0
b:if uint32(f)<=uint32(g){d=e
goto a
}
p= *_i32(a,uint32(b)+16)
if l!=0{goto g
}
d=p+g<<5
goto a
d:if uint32(f)<=uint32(c){d=e
goto a
}
u= *_i32(a,uint32(b)+16)
h=c
i=u+c<<4+8
h:v=int32(*_u8(a,uint32(i)))
if v!=0{g=h
goto b
}
n=h+1
if f!=n{h=n
i=i+16
goto h
}
d=e
goto a
g:q=p+g<<4
goto f
}
func Fn1856(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,g,h,l,i,j,n,d,o,k int32
if l1!=0{goto b
}
c:return
b:e=l1
d:b=0
if l0==b{d=b
goto a
}
c= *_i32(a,uint32(l0)+20)
if c<=0{d=b
goto a
}
f=1
g=c-f
*_i32(a,uint32(l0)+20)=g
h= *_i32(a,uint32(l0)+28)
if c!=f{goto e
}
i=b
f: *_i32(a,uint32(l0)+16)=i
j=h+g<<2
n= *_i32(a,uint32(j))
*_i32(a,uint32(j))=0
d=n
a:Fn16142(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto g
}
k=e-1
if k!=0{e=k
goto d
}
goto c
e:l= *_i32(a,uint32(h+c<<2-8))
i=l
goto f
g:return
}
func Fn1890(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c=Fn3760(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
e= *_i32(a,uint32(l0)+8)
f=Fn3760(m,e)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+8)=f
return
}
a:return
}
func Fn1900(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l2)+12)
d= *_i32(a,uint32(c)+20)
e=int32(*_u8(a,uint32(d)+36))
if e!=0{b=1249
}else{b=1240
}
*_i32(a,uint32(l2))=b
return 0
}
func Fn1901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f int32
d= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l0)+12)=b
e=int32(*_u8(a,uint32(b)+36))
if e!=0{c=1250
}else{c=1241
}
*_i32(a,uint32(l0))=c
f= *_i32(a,uint32(b))
return f
}
func Fn1903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l2)+12)
d= *_i32(a,uint32(c)+20)
e=int32(*_u8(a,uint32(d)+36))
if e!=0{b=1250
}else{b=1241
}
*_i32(a,uint32(l2))=b
return 0
}
func Fn1904(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f int32
d= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l0)+12)=b
e=int32(*_u8(a,uint32(b)+36))
if e!=0{c=1249
}else{c=1240
}
*_i32(a,uint32(l0))=c
f= *_i32(a,uint32(b))
return f
}
func Fn1905(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l2))=1251
b= *_i32(a,uint32(l2)+12)
c= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=c+1
return 0
}
func Fn1915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
if l0==0{return 0
}
if l1==0{b=int32(*_u8(a,uint32(l0)+8))
return base.B2i32(b!=1)
}
c=Fn13668(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn1924(m*base.Module,l0 int32,l1 int64){j:=m.M
var b,a,c,d,e,f,g,h,k int32
var i,l int64
b=base.I32_wrap_i64(l1)
if 8<=uint32(b){goto a
}
h=8
b:i=base.I64_extend_i32_u(h)
l= *(*int64)(unsafe.Add(j,uint32(l0)+8))
if l<i{goto c
}
d:return
a:a=1
c=b-a
d=int32(uint32(c)>>(uint(a)%32))|c
e=int32(uint32(d)>>2)|d
f=int32(uint32(e)>>4)|e
g=int32(uint32(f)>>8)|f
h=int32(uint32(g)>>16)|g+a
goto b
c:Fn1925(m,l0,i)
j=m.M
k=m.ExcPending
if k==0{goto d
}
return
}
func Fn1940(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+24)
if b!=0{*_i32(a,uint32(l0)+24)=b-1
return
}
Fn1941(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,a,d,e,f int32
b=Fn1942(m,l1)
c=m.ExcPending
if c!=0{goto a
}
a=Fn1943(m,l0,l1,b)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
e=Fn1915(m,a+16,l2)
f=m.ExcPending
if f==0{return base.B2i32(e!=0)
}
a:return 0
b:return 0
}
func Fn1958(m*base.Module)int32{a:=m.M
var c,d,b,e int32
c=Fn1938(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn11470(m,1,4)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b))=c
return b
}
a:return 0
}
func Fn1959(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g int32
d= *_i32(a,uint32(l0))
b=Fn1939(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=Fn11470(m,1,4)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c))=b
Fn1950(m,b)
a=m.M
g=m.ExcPending
if g==0{return c
}
a:return 0
}
func Fn1960(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g int32
d= *_i32(a,uint32(l0))
b=Fn1939(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=Fn11470(m,1,4)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c))=b
Fn1947(m,b)
a=m.M
g=m.ExcPending
if g==0{return c
}
a:return 0
}
func Fn1982(m*base.Module)int32{a:=m.M
var b,c,d,e int32
b=Fn11470(m,1,16)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn1910(m,8)
a=m.M
e=m.ExcPending
if e==0{*_i64(a,uint32(b)+4)=8
*_i32(a,uint32(b))=d
return b
}
a:return 0
}
func Fn2052(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
var g int64
c=int32(*_u8(a,uint32(l1)+8))
if c==4{goto a
}
b=0
b:return b
a:d= *_i32(a,uint32(l0-8))
g= *_i64(a,uint32(l1))
e=Fn1932(m,d,g,l2)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn2059(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0-8))
c= *_i32(a,uint32(b))
Fn1940(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13600(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn2071(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-80))
c= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=c
d= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=d
return 0
}
func Fn2098(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
Fn1931(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2107(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
var g int64
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-8))
g= *_i64(a,uint32(f)+32)
if g==0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn2130(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
Fn1975(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2161(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
Fn1979(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2163(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
Fn1979(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13651(m,l1)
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
func Fn2191(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-80))
g= *_i32(a,uint32(f)+8)
if g!=0{b=2
}else{b=3
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn2193(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,c,j int32
var k,l,n,o,p,q,r,s int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=f-80
g= *_i32(a,uint32(b))
h=int32(*_u8(a,uint32(b)+76))
if h==1{goto b
}
c=1262
c:Fn1991(m,g,l1,c)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
d:return
b:k= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[19]))=k
l= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[20]))=l
n= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[21]))=n
o= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[22]))=o
p= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[23]))=p
q= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[24]))=q
r= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[25]))=r
s= *_i64(a,uint32(b)+64)
*(*int64)(unsafe.Add(a,_consts[26]))=s
i= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[27]))=i
c=1263
goto c
}
func Fn2208(m*base.Module,l0 int32){a:=m.M
var b int64
*_i32(a,uint32(l0)+24)=0
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
}
func Fn2222(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,h,q,r,i,s,j,t,k,l,c,u,n,f,d int32
var v,g,o int32
var e,w,x int64
b=Fn2210(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
e=base.I64_extend_i32_s(l0)
h=0
q=int32(*_u8(a,uint32(b)+8))
if q&4!=0{goto e
}
j= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(j+(t|base.I32_wrap_i64(e))<<2))
if k== -1{f=h
goto a
}
l=k
f:c=l+j
x= *_i64(a,uint32(c)+16)
if x!=e{goto b
}
u= *_i32(a,uint32(c)+24)
if u!=0{goto b
}
d=c
c:if d!=0{goto g
}
g=0
h:if g!=0{goto i
}
o=8862912
j:return o
d:return 0
a:d=f
goto c
e:w=int64(*_u32(a,uint32(b)+20))
if uint64(e)<uint64(w){goto k
}
l:d=0
goto c
k:r= *_i32(a,uint32(b)+16)
i=r+base.I32_wrap_i64(e)<<4
s=int32(*_u8(a,uint32(i)+8))
if s!=0{f=i
goto a
}
goto l
m:f=h
goto a
b:n= *_i32(a,uint32(c)+12)
if n!= -1{l=n
goto f
}
goto m
g:v= *_i32(a,uint32(d))
g=v
goto h
i:o=g
goto j
}
func Fn2247(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=(l0-1)&255
if uint32(a)<=59{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[28])))
b=c
}else{b= -1
}
return b
}
func Fn2254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn2255(m,l0,l1,l2,l3,224,80,9299340,9358969,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn2255(m,l0,l1,l2,l3,304,8,9301876,9335473,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn2255(m,l0,l1,l2,l3,312,120,9248553,9440851,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2262(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=0
b= *_i32(a,uint32(l0))
Fn11415(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l0))=0
return
}
func Fn2290(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return 8761856
}
b=int32(*_u8(a,uint32(l0)+44))
if b&1==0{return 0
}
c= *_i32(a,uint32(l0)+16)
return c
}
func Fn2291(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return 28
}
b=int32(*_u8(a,uint32(l0)+44))
if b&1==0{return 0
}
c= *_i32(a,uint32(l0)+36)
return c
}
func Fn2322(m*base.Module,l0 int32)int32{var a int32
a=8
return int32(uint32((l0^base.I32_rotr(l0,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l0,a)
}
func Fn2341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var b,a,d,g,h,i,w,j,k,l,n,o,e,p,q,r int32
var s,x,t,f,u int32
var v int64
if l1!=0{goto c
}
v=128
d: *(*int64)(unsafe.Add(c,_consts[29]))=v
return 0
c:b=l1+20
a:a=b+1
d=int32(*(*int8)(unsafe.Add(c,uint32(b))))
g=d&255
if g==32{b=a
goto a
}
if 4294967290<uint32(d-14){b=a
goto a
}
h=1
switch g-43{case 0:i=h
goto b
default:case 2:goto e
}
j=a-1
k=d
l=h
f:n=0
o=k-48
if uint32(o)<=9{goto g
}
f=n
h:if l!=0{goto i
}
u=f
j:v=base.I64_extend_i32_s(u)
goto d
b:w=int32(*(*int8)(unsafe.Add(c,uint32(a))))
j=a
k=w
l=i
goto f
e:i=0
goto b
g:e=j+1
p=o
q=n
k:r=10
s=q*r-p
x=int32(*(*int8)(unsafe.Add(c,uint32(e))))
t=x-48
if uint32(t)<uint32(r){e=e+1
p=t
q=s
goto k
}
f=s
goto h
i:u=0-f
goto j
}
func Fn2370(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn2410(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn2433(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn2713(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn2463(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=495
return
}
func Fn2484(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e,f int32
_=e
c=l1
d=m.G0
a=d-16
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
e=Fn10962(m,a+15,1)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn2604(m*base.Module,l0 float64,l1 float64)float64{var a,b,c float64
a=float64(1)
b=base.F64_abs(l0)
if base.F64_lt(b,a)!=0{c=base.F64_sub(a,b)
}else{c=float64(0)
}
return c
}
func Fn2611(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var f,z,A,B,n,o,p,C,D,c,g,E,F,G,H,I float64
var h,q,i,r,d,s,t,u,v,w,b float64
var j,k,J,l int64
var e,x,y int32
f=base.F64_mul(l0,base.F64_mul(l0,float64(-2)))
j=base.I64_reinterpret_f64(f)
e=base.I32_wrap_i64(int64(uint64(j)>>52))&2047
if uint32(e-969)<63{goto c
}
if uint32(e)<969{goto d
}
if uint32(e)<1033{x=0
goto b
}
if j== -4503599627370496{goto e
}
if e==2047{goto f
}
if j<0{goto g
}
A=Fn37871(m,0)
a=m.M
b=A
a:return base.F64_mul(b,float64(0.7978845834732056))
b:B= *(*float64)(unsafe.Add(a,_consts[30]))
n= *(*float64)(unsafe.Add(a,_consts[31]))
o=base.F64_add(base.F64_mul(f,B),n)
p=base.F64_sub(o,n)
C= *(*float64)(unsafe.Add(a,_consts[32]))
D= *(*float64)(unsafe.Add(a,_consts[33]))
c=base.F64_add(base.F64_mul(p,C),base.F64_add(base.F64_mul(p,D),f))
g=base.F64_mul(c,c)
E= *(*float64)(unsafe.Add(a,_consts[34]))
F= *(*float64)(unsafe.Add(a,_consts[35]))
G= *(*float64)(unsafe.Add(a,_consts[36]))
H= *(*float64)(unsafe.Add(a,_consts[37]))
k=base.I64_reinterpret_f64(o)
y=base.I32_wrap_i64(k)<<4&2032
I= *_f64(a,uint32(y)+uint32(_consts[38]))
h=base.F64_add(base.F64_mul(base.F64_mul(g,g),base.F64_add(base.F64_mul(c,E),F)),base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(c,G),H)),base.F64_add(I,c)))
J= *_i64(a,uint32(y)+uint32(_consts[39]))
l=J+k<<45
if x==0{goto h
}
w=base.F64_reinterpret_i64(l)
b=base.F64_add(base.F64_mul(w,h),w)
goto a
c:x=e
goto b
d:b=float64(1)
goto a
e:b=float64(0)
goto a
f:b=base.F64_add(f,float64(1))
goto a
g:z=Fn37870(m,0)
a=m.M
b=z
goto a
h:if k&2147483648==0{goto i
}
i=base.F64_reinterpret_i64(l+4602678819172646912)
r=base.F64_mul(i,h)
d=base.F64_add(r,i)
if base.F64_lt(d,float64(1))!=0{goto j
}
u=d
k:v=base.F64_mul(u,float64(2.2250738585072014e-308))
l:b=v
goto a
i:q=base.F64_reinterpret_i64(l-4544132024016830464)
v=base.F64_mul(base.F64_add(base.F64_mul(q,h),q),float64(5.486124068793689e+303))
goto l
j:s=float64(1)
t=base.F64_add(d,s)
u=base.F64_add(base.F64_add(t,base.F64_add(base.F64_add(r,base.F64_sub(i,d)),base.F64_add(d,base.F64_sub(s,t)))),float64(-1))
goto k
}
func Fn2615(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var c,i,e,f,j,k,l,n,b,h float64
var o,d,g,p int32
c=base.F64_mul(l0,float64(3.141592653589793))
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
h=float64(0.5)
return base.F64_add(base.F64_mul(b,h),h)
}
func Fn2617(m*base.Module,l0 float64,l1 float64)float64{var a,b float64
a=float64(1)
if base.F64_gt(base.F64_abs(l0),a)!=0{b=float64(0)
}else{b=base.F64_sub(a,base.F64_mul(l0,l0))
}
return b
}
func Fn2628(m*base.Module,l0 float64,l1 float64)float64{var a,b float64
a=float64(1)
if base.F64_lt(l0,a)!=0{b=base.F64_sub(a,base.F64_mul(l0,l0))
}else{b=float64(0)
}
return b
}
func Fn2635(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+32)
Fn2637(m,c,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0)+32)
f= *_i32(a,uint32(e)+12)
if f!=0{b=l2
}else{b= -1
}
return b
}
func Fn2649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1))
b=m.T0[c].(func(*base.Module,int32)int32)(m,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b== -1{return 0
}
*_i32(a,uint32(l0))=b
return 1
}
func Fn2680(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
Fn2709(m,4,8626051,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn2681(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+196)
b=c
c:d=Fn2655(m,l1,l2,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=l2{goto d
}
return
b:b=0
goto c
a:return
d:Fn25806(m,l0,9146938)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2742(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+uint32(_consts[40]))= -1
*_i32(a,uint32(l0)+uint32(_consts[41]))=l1
*_i32(a,uint32(l0)+uint32(_consts[42]))=1
return
}
func Fn2745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
if l1!=0{*_i32(a,uint32(l0)+uint32(_consts[43]))=l1
}else{}
if l2!=0{*_i32(a,uint32(l0)+uint32(_consts[44]))=l2
}else{}
return
}
func Fn2753(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l1)+4)
if c==d{e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
g=Fn37990(m,e,f)
a=m.M
b=base.B2i32(g==0)
}else{b=0
}
return b
}
func Fn2755(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+16)
Fn30772(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
d= *_i32(a,uint32(l0))
Fn38023(m,d)
a=m.M
e= *_i32(a,uint32(l0)+8)
Fn38023(m,e)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn2757(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn11479(m,l0,1,l1,0)
b=m.ExcPending
if b!=0{goto a
}
if l0==0{goto b
}
if a!=0{goto b
}
Fn11415(m,l0)
c=m.ExcPending
if c!=0{goto a
}
b:return a
a:return 0
}
func Fn2783(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=0
*_u8(a,uint32(l0))=uint8(b)
Fn14160(m,l0+2504)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn14160(m,l0+2520)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn14160(m,l0+2536)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn2784(m*base.Module,l0 int32){var a,b,c int32
Fn31597(m,l0+2504)
a=m.ExcPending
if a!=0{goto a
}
Fn31597(m,l0+2520)
b=m.ExcPending
if b!=0{goto a
}
Fn31597(m,l0+2536)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn2901(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return
}
func Fn3002(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c)+28)
if b==0{return-1
}
*_i64(a,uint32(l1))=2
d=Fn2999(m,l0,l2,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn3071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d int32
b=Fn3066(m,l1,l2,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto b
}
Fn13803(m,l0)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+8)=1
return 0
}
a:return 0
b:return 1
}
func Fn3082(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=15
b=Fn11470(m,16,12)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l0)+8)=b
return
}
func Fn3143(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int64
b= *_i64(a,uint32(l0))
c= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=c
*_i64(a,uint32(l1))=b
return
}
func Fn3167(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
}
func Fn3182(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+16)
b=c-56
d= *_i32(a,uint32(b))
Fn3183(m,b,d,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn3184(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-52))
Fn3183(m,b-56,c,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn3261(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,a,c int32
b=0
a:a=Fn34897(m,l0)
c=m.ExcPending
if c!=0{goto b
}
if a== -1{goto c
}
if a<=l1{b=a
goto a
}
c:return b
b:return 0
}
func Fn3272(m*base.Module){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=8639659
Fn15039(m,9593330,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn3294(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
Fn3096(m,0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e=Fn33572(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn3282(m,e,l1,1)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return
}
func Fn3295(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
Fn3096(m,0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e=Fn33563(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn3282(m,e,l1,0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return
}
func Fn3296(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
Fn3096(m,0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e=Fn33561(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn3282(m,e,l1,0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return
}
func Fn3405(m*base.Module,l0 int32){a:=m.M
var b int64
var c int32
if l0!=0{goto a
}
b:return
a:b=0
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+8)=b
Fn3096(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn3480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f int32
var b,g int64
c= *_i32(a,uint32(l0)+112)
b=base.I64_extend_i32_s(l1)
Fn35793(m,c,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+112)
g=Fn35792(m,e)
a=m.M
f=m.ExcPending
if f==0{return base.B2i32(g==b)
}
a:return 0
}
func Fn3641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=Fn13255(m)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{*_i32(a,uint32(l1)+8)=1
return-1
}
*_i32(a,uint32(l1))=b
*_i32(a,uint32(l1)+8)=775
return 0
}
func Fn3651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var c int32
b=0
*(*int64)(unsafe.Add(a,_consts[46]))=b
c=0
*(*int32)(unsafe.Add(a,_consts[47]))=c
*(*int64)(unsafe.Add(a,_consts[48]))=b
return c
}
func Fn3653(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=2199023255552
*_i64(a,uint32(l0)+24)=b
return
}
func Fn3660(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int64(*(*uint32)(unsafe.Add(a,_consts[47])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn3664(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-24
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn3669(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn3666(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn35911(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto b
}
c:return
}
func Fn3759(m*base.Module,l0 int32){a:=m.M
var c,d,b int32
if l0!=0{goto a
}
b:return
a: *_i32(a,uint32(l0)+8)=0
c= *_i32(a,uint32(l0))
Fn3774(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:goto b
c:return
d: *_i32(a,uint32(b)+8)=0
goto e
}
func Fn3762(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
if l1!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
c=Fn3749(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
if c!=0{goto d
}
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=e-1
d:goto b
c:return
}
func Fn3790(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return
a:return
b: *_i32(a,uint32(l0)+4)=0
c=Fn3782(m,l1,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0))=c
goto c
}
return
}
func Fn3791(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
a=Fn3781(m,l1,c,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(l0)))=a
}else{}
return a
}
func Fn3814(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+20)
c=1
*_u8(a,uint32(b)+51)=uint8(c)
d= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(d))
*_i32(a,uint32(b)+4)=e
return c
}
func Fn3825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,b,f,c int32
d= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(d)+28)
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(b))
*_i32(a,uint32(e)+8)=f
c=0
*_i32(a,uint32(b))=c
return c
}
func Fn3826(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(c))
b=Fn3761(m,d)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+48)=l0
}else{}
return b
}
func Fn3833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j int32
if l3==0{goto a
}
c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(c)+4)
if b==0{goto a
}
d= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b)+12)
if e!=0{goto b
}
c:if d!=0{goto d
}
e:f= *_i32(a,uint32(c))
if b==f{goto f
}
g:h= *_i32(a,uint32(c)+4)
if b==h{goto h
}
i:Fn3830(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto j
}
a:return 0
b: *_i32(a,uint32(e)+16)=d
goto c
d: *_i32(a,uint32(d)+12)=e
goto e
f:g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=g
goto g
h:i= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+4)=i
goto i
j:return 0
}
func Fn3834(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b int32
c=Fn3808(m,l0,2708,2709,l2,1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if c!=0{b=0
}else{e=0
*_u8(a,uint32(l0)+160)=uint8(e)
*_i32(a,uint32(l0)+164)=2
b=1
}
return b
}
func Fn3835(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,c int32
b=0
d=Fn3808(m,l0,2710,2711,l2,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if d!=0{c=b
}else{f=0
*_u8(a,uint32(l0)+160)=uint8(f)
*_i32(a,uint32(l0)+164)=2
c=1
}
return c
}
func Fn3840(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b int32
c=Fn3808(m,l0,2713,2714,l2,1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if c!=0{b=0
}else{e=0
*_u8(a,uint32(l0)+160)=uint8(e)
*_i32(a,uint32(l0)+164)=2
b=1
}
return b
}
func Fn3860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+56)
if b==28{c= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+4)=2682
return 1
}
d= *_i32(a,uint32(l0))
Fn3908(m,d)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return 1
}
func Fn3869(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l2))=2720
b=0
*_u8(a,uint32(l2)+49)=uint8(b)
c= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+4)=c
return l1
}
func Fn3871(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l2))=2723
b=0
*_u8(a,uint32(l2)+49)=uint8(b)
c= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+4)=c
return l1
}
func Fn3873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b int32
c=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(l1)+12)=c
*_i32(a,uint32(l1)+56)=12
b=1
*_i32(a,uint32(l1)+4)=b
return l2+b
}
func Fn3912(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c int32
if l0==0{goto a
}
a=Fn3744(m,l0)
b=m.M
c=m.ExcPending
if c!=0{goto b
}
if a==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l2
a:return
b:return
}
func Fn3913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c int32
a=Fn3934(m,l0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
}else{}
return a
}
func Fn3916(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,76)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=2
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
}else{}
return b
}
func Fn3918(m*base.Module,l0 int32)int32{var a,b int32
if l0!=37{a=l0
}else{a=0
}
if 36<uint32(l0){b=a
}else{b=l0*40+21376448
}
return b
}
func Fn3934(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,92)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=1
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
}else{}
return b
}
func Fn3938(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,e,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+64))
if c!=0{goto a
}
b:return 0
a:a=c
c:e= *(*int32)(unsafe.Add(b,uint32(a)+4))
if l1==e{goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)+68))
if d!=0{a=d
goto c
}
goto b
d:return a
}
func Fn4112(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,o,p,q,f,r,s,g,h,b,i,j,t,u,k int32
var l,d,v,e int32
c=0
if l1==c{e=c
goto a
}
n=21380656
o=int32(*_u8(a,uint32(l0+l1-1)))
p=int32(*_u8(a,uint32(o)+uint32(_consts[49])))
q=int32(*_u8(a,uint32(l0)))
f=int32(*_u8(a,uint32(q)+uint32(_consts[49])))
r= *(*int32)(unsafe.Add(a,_consts[50]))
s=base.I32_rem_u_s(p*(f*f)+l1,r)
g=s<<4
h= *_i32(a,uint32(g)+uint32(_consts[51]))
if h==0{goto b
}
b=g+21380672
i=h
c:j= *_i32(a,uint32(b)+8)
if l1==j{goto d
}
if uint32(l1)<uint32(j){goto b
}
e:u= *_i32(a,uint32(b)+12)
k=u<<4
l= *_i32(a,uint32(k)+uint32(_consts[52]))
if l!=0{b=n+k
i=l
goto c
}
b:d=0
f:if d==0{e=c
goto a
}
v= *_i32(a,uint32(d)+4)
e=v
a:return e
d:t=Fn3799(m,i,l0,l1)
a=m.M
if t==0{goto e
}
d=b
goto f
}
func Fn4113(m*base.Module,l0 int32){var a,b,c,d int32
_,_=a,c
if l0==0{goto b
}
a=Fn3743(m,l0,0)
b=m.ExcPending
if b!=0{goto a
}
c=Fn3743(m,l0+16,0)
d=m.ExcPending
if d!=0{goto a
}
return
b:return
a:return
}
func Fn4120(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,60)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=3
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
}else{}
return b
}
func Fn4123(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,60)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=8
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
}else{}
return b
}
func Fn4146(m*base.Module,l0 int32){a:=m.M
var c,d int64
var e,f,b,g,h,i,j,k,l int32
c=0
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
e= *_i32(a,uint32(l0))
Fn4158(m,e)
a=m.M
f=m.ExcPending
if f!=0{return
}
b= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(b)+16)
Fn3742(m,g)
a=m.M
h= *_i32(a,uint32(b)+20)
Fn3742(m,h)
a=m.M
i= *_i32(a,uint32(b)+24)
Fn3742(m,i)
a=m.M
j= *_i32(a,uint32(b)+28)
Fn3742(m,j)
a=m.M
k= *_i32(a,uint32(b)+36)
Fn3742(m,k)
a=m.M
d=0
*_i64(a,uint32(b)+56)=d
*_i32(a,uint32(b)+48)=3181
l=256
*_u16(a,uint32(b)+40)=uint16(l)
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=d
return
}
func Fn4172(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
d=base.B2i32(a==45)
if a==45{b=3100
}else{b=3093
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return d+l1
}
func Fn4173(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
d=base.B2i32(a==45)
if a==45{b=3101
}else{b=3096
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return d+l1
}
func Fn4195(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
d=base.B2i32(a==47)
if a==47{b=3121
}else{b=3119
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return d+l1
}
func Fn4200(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
d=base.B2i32(a==47)
if a==47{b=3128
}else{b=3125
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return d+l1
}
func Fn4219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
d=base.B2i32(a==47)
if a==47{b=3147
}else{b=3143
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return d+l1
}
func Fn4299(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c=Fn4274(m,l0,l1,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if c!=0{b=1
}else{*_i32(a,uint32(l0)+60)=2
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e)+8)=0
f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(f)+144)=3
b=1
}
return b
}
func Fn4334(m*base.Module,l0 int32)int32{var a,b int32
if l0!=198{a=l0
}else{a=0
}
if 197<uint32(l0){b=a
}else{b=l0*40+21704512
}
return b
}
func Fn4336(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+8)=b
*_u16(a,uint32(l0)+32)=uint16(b)
c= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+24)=c
*_i32(a,uint32(l0)+20)=c
return
}
func Fn4388(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l0))=b
c= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(l1))=c
return
}
func Fn4633(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+28)=0
b= *_i32(a,uint32(l0)+56)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+56)=0
return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn4750(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:Fn11415(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn4763(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if a!=0{goto b
}
a:b=0
c:return b
b:d=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if d!=0{b=a
goto c
}
goto a
goto a
}
func Fn4865(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+104)
b=c
b:d=int32(*_u8(a,uint32(b)))
if d==1{goto c
}
g=Fn11462(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return g
a:b=0
goto b
c:e=Fn11413(m,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
d:return 0
}
func Fn4866(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
if l0==0{b=0
}else{c= *_i32(a,uint32(l0)+104)
b=c
}
d=int32(*_u8(a,uint32(b)))
if d==1{Fn38023(m,l1)
a=m.M
return
}
Fn11415(m,l1)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn4867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+104)
b=c
b:d=int32(*_u8(a,uint32(b)))
if d==1{goto c
}
g=Fn11463(m,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return g
a:b=0
goto b
c:e=Fn11469(m,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
d:return 0
}
func Fn4868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+104)
b=c
b:d=int32(*_u8(a,uint32(b)))
if d==1{goto c
}
g=Fn11470(m,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return g
a:b=0
goto b
c:e=Fn11492(m,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
d:return 0
}
func Fn4882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
if l2==0{goto a
}
a=Fn4886(m,l0,l1,l2)
b=m.ExcPending
if b!=0{goto b
}
if a==0{return 1
}
a:return 0
b:return 0
}
func Fn4966(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=80600
return
}
func Fn5022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
b= *(*int64)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return 0
}
func Fn5030(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *(*int64)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn5058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
b= *(*int64)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return 0
}
func Fn5100(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b=0
Fn13876(m,b,8852225,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn5105(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if a!=0{goto a
}
b:return
a:Fn13742(m,a,3720,0)
b=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn13741(m,a)
b=m.M
d=m.ExcPending
if d==0{Fn38023(m,a)
b=m.M
goto b
}
c:return
}
func Fn5115(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn5121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
*(*int64)(unsafe.Add(a,_consts[55]))=3
*(*int64)(unsafe.Add(a,_consts[56]))=0
b=0
*(*int32)(unsafe.Add(a,_consts[57]))=b
return b
}
func Fn5134(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn5135(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn5136(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn5135(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn5161(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{d:=m.M
var e,b,a,c int32
if l1!=0{e= *(*int32)(unsafe.Add(d,uint32(l1)+16))
if e!=0{b=l1
}else{b=0
}
a=b
}else{a=0
}
if a!=0{c=a+20
}else{c=0
}
*(*int32)(unsafe.Add(d,uint32(l2+l3)))=c
return 0
}
func Fn5180(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0))
b=l2+c
*_i32(a,uint32(l0))=b
Fn5181(m,b,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn5227(m*base.Module,l0 int32)int32{a:=m.M
var l,f,n,o,g,p,h,q,i,j,b,r,k,e,c,s int32
var d,t,u int64
_=l
l=27990280
d=base.I64_rotl(base.I64_extend_i32_u(l0),int64(61))
f=0
n=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if n&4!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[59]))
q= *(*int32)(unsafe.Add(a,_consts[60]))
i= *_i32(a,uint32(h+(q|base.I32_wrap_i64(d))<<2))
if i== -1{e=f
goto a
}
j=i
e:b=j+h
u= *_i64(a,uint32(b)+16)
if u!=d{goto b
}
r= *_i32(a,uint32(b)+24)
if r!=0{goto b
}
c=b
c:if c==0{goto f
}
s= *_i32(a,uint32(c))
return s
a:c=e
goto c
d:t=int64(*(*uint32)(unsafe.Add(a,_consts[61])))
if uint64(d)<uint64(t){goto g
}
h:c=0
goto c
g:o= *(*int32)(unsafe.Add(a,_consts[59]))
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
f:return 0
}
func Fn5310(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int64(*(*int32)(unsafe.Add(a,_consts[62])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn5335(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
Fn13313(m,27991232)
a=m.ExcPending
if a!=0{goto a
}
Fn13313(m,27991288)
b=m.ExcPending
if b!=0{goto a
}
Fn13313(m,27991664)
c=m.ExcPending
if c==0{return 0
}
a:return 0
}
func Fn5372(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto a
}
b:return
a:Fn5371(m,b,1)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+20)=0
goto b
}
return
}
func Fn5425(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
Fn13803(m,l0+48)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c=int32(*_u8(a,uint32(l0)+96))
if c!=0{goto b
}
c:return
a:return
b:Fn13803(m,l0+88)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0)+96)=0
goto c
}
func Fn5428(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b= *_i64(a,uint32(l0)+80)
if b== -1{*_i32(a,uint32(l1)+8)=1
return
}
*_i64(a,uint32(l1))=b
*_i32(a,uint32(l1)+8)=4
return
}
func Fn5433(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b=Fn13251(m,27991664,l0,5)
a=m.M
if b==0{return 0
}
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+8)
return d
}
func Fn5450(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h,i int32
var j int64
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
b= *_i32(a,uint32(d))
e= *_i32(a,uint32(b)+864)
f= *_i32(a,uint32(e)+120)
j=m.T0[f].(func(*base.Module,int32)int64)(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn13718(m,j)
a=m.M
i=m.ExcPending
if i==0{return h
}
a:return 0
}
func Fn5487(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f int32
var c int64
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b)+20)
c=Fn36692(m,d,e,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i64(a,uint32(l3))=c
return base.I32_wrap_i64(c>>63)
}
func Fn5549(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
if c!=0{goto a
}
b:return
a:Fn11565(m,l2,base.I64_extend_i32_u(c))
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e= *_i32(a,uint32(b)+16)
Fn11571(m,l2,e)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn5555(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
_=d
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+4)
if c!=0{goto a
}
b:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return 1
a:d=Fn22907(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+4)=0
goto b
}
c:return 0
}
func Fn5569(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-16
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn5579(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn5571(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-12
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn36628(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto b
}
c:return
}
func Fn5703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a int32
if l1==1{goto a
}
a= -1
b:return a
a:c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
d=Fn36676(m,c,l2)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn5710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return 0
a:Fn13313(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn11459(m,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+4)=0
goto b
}
c:return 0
}
func Fn5748(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if e!=0{b=2
}else{b=3
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn5818(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+269))
if c&1==0{goto a
}
b: *_i32(a,uint32(l0))=0
return
a:Fn5828(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn5819(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(b)+269))
if c&1==0{d= *_i32(a,uint32(b)+216)
*_i32(a,uint32(b)+216)=d+1
}else{}
return
}
func Fn5830(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
Fn5829(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=int32(*_u8(a,uint32(b)+123))
if d&1!=0{goto b
}
Fn11415(m,b)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
b:Fn38023(m,b)
a=m.M
return
}
func Fn5855(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+122))
if c&4==0{goto a
}
d= *_i32(a,uint32(b)+92)
if d!=0{goto a
}
e= *_i32(a,uint32(b)+96)
if e==0{return 1
}
a:return 0
}
func Fn5899(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=Fn11445(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
d= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,d,int32(128))
*_i32(a,uint32(l0))=b
return
}
func Fn5906(m*base.Module,l0 int32)int32{e:=m.M
var d,a,b,c int32
d=int32(*(*uint16)(unsafe.Add(e,uint32(l0)+16)))
a=d&61440
if a==8192{b=8544340
}else{b=0
}
if a==4096{c=8894536
}else{c=b
}
return c
}
func Fn5914(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14000(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
}
func Fn5915(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14001(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
}
func Fn5916(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14085(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(d)
return
}
func Fn5917(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14086(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(d)
return
}
func Fn5922(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14003(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
}
func Fn5923(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=Fn14006(m)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
}
func Fn5945(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=4
d=int64(*(*int32)(unsafe.Add(a,_consts[64])))
*_i64(a,uint32(l1))=d
return
}
func Fn5950(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c int32
_=b
a=Fn37754(m,l0,l1)
if a==0{return 0
}
b=Fn11088(m,l2,l3,9516204,0)
c=m.ExcPending
if c!=0{return 0
}
return-1
}
func Fn5979(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,aI,aJ,b,aK int32
var c,aL,aM,aN,aO,d,h,l,n,o,p,q,r,s,aP,t int64
var u,v,w,ar,x,as,y,z,A,at,e,i,B,C,D,E int64
var F,G,H,aQ,I,J,K,L,au,N,av,O,P,Q,aw,f int64
var j,R,S,T,U,V,W,X,aR,Y,Z,aa,ab,ax,ac,ay int64
var ad,ae,af,az,g,k,ag,ah,ai,aj,ak,al,am,aS,an,ao int64
var ap,aq,aA,aB,aC,aD,aE,aF,aG int64
_=aK
aH= *_i32(a,uint32(l0)+28)
if aH!=0{Fn11501(m)
a=m.M
aI=m.ExcPending
if aI!=0{return
}
return
}
aJ= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(aJ-4))
aK=23313232
c=0
aL= *_i64(a,uint32(b)+24)
aM= *_i64(a,uint32(b)+16)
aN= *_i64(a,uint32(b)+8)
aO= *_i64(a,uint32(b))
d=aN
h=aO
l=c
n=c
o=aL
p=aM
q=c
r=c
s=c
for{aP= *(*int64)(unsafe.Add(a,_consts[65]))
if base.I32_wrap_i64(int64(uint64(aP)>>(uint(l)%64))&1)!=0{t=n^o
u=p^q
v=d^r
w=h^s
}else{t=n
u=q
v=r
w=s
}
ar=d^o
x=base.I64_rotl(ar,int64(45))
*_i64(a,uint32(b)+24)=x
as=h^p
y=as^d<<17
*_i64(a,uint32(b)+16)=y
z=h^ar
*_i64(a,uint32(b))=z
A=d^as
*_i64(a,uint32(b)+8)=A
at=l+1
if at!=64{d=A
h=z
l=at
n=t
o=x
p=y
q=u
r=v
s=w
continue
}
break
break
}
e=A
i=z
B=0
C=t
D=x
E=y
F=u
G=v
H=w
for{aQ= *(*int64)(unsafe.Add(a,_consts[66]))
if base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64))&1)!=0{I=C^D
J=E^F
K=e^G
L=i^H
}else{I=C
J=F
K=G
L=H
}
au=e^D
N=base.I64_rotl(au,int64(45))
*_i64(a,uint32(b)+24)=N
av=i^E
O=av^e<<17
*_i64(a,uint32(b)+16)=O
P=i^au
*_i64(a,uint32(b))=P
Q=e^av
*_i64(a,uint32(b)+8)=Q
aw=B+1
if aw!=64{e=Q
i=P
B=aw
C=I
D=N
E=O
F=J
G=K
H=L
continue
}
break
break
}
f=Q
j=P
R=0
S=I
T=N
U=O
V=J
W=K
X=L
for{aR= *(*int64)(unsafe.Add(a,_consts[67]))
if base.I32_wrap_i64(int64(uint64(aR)>>(uint(R)%64))&1)!=0{Y=S^T
Z=U^V
aa=f^W
ab=j^X
}else{Y=S
Z=V
aa=W
ab=X
}
ax=f^T
ac=base.I64_rotl(ax,int64(45))
*_i64(a,uint32(b)+24)=ac
ay=j^U
ad=ay^f<<17
*_i64(a,uint32(b)+16)=ad
ae=j^ax
*_i64(a,uint32(b))=ae
af=f^ay
*_i64(a,uint32(b)+8)=af
az=R+1
if az!=64{f=af
j=ae
R=az
S=Y
T=ac
U=ad
V=Z
W=aa
X=ab
continue
}
break
break
}
g=af
k=ae
ag=0
ah=Y
ai=ac
aj=ad
ak=Z
al=aa
am=ab
for{aS= *(*int64)(unsafe.Add(a,_consts[68]))
if base.I32_wrap_i64(int64(uint64(aS)>>(uint(ag)%64))&1)!=0{an=ah^ai
ao=aj^ak
ap=g^al
aq=k^am
}else{an=ah
ao=ak
ap=al
aq=am
}
aA=g^ai
aB=base.I64_rotl(aA,int64(45))
*_i64(a,uint32(b)+24)=aB
aC=k^aj
aD=aC^g<<17
*_i64(a,uint32(b)+16)=aD
aE=k^aA
*_i64(a,uint32(b))=aE
aF=g^aC
*_i64(a,uint32(b)+8)=aF
aG=ag+1
if aG!=64{g=aF
k=aE
ag=aG
ah=an
ai=aB
aj=aD
ak=ao
al=ap
am=aq
continue
}
break
break
}
*_i64(a,uint32(b)+24)=an
*_i64(a,uint32(b)+16)=ao
*_i64(a,uint32(b)+8)=ap
*_i64(a,uint32(b))=aq
return
}
func Fn5980(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,aI,aJ,b,aK int32
var c,aL,aM,aN,aO,d,h,l,n,o,p,q,r,s,aP,t int64
var u,v,w,ar,x,as,y,z,A,at,e,i,B,C,D,E int64
var F,G,H,aQ,I,J,K,L,au,N,av,O,P,Q,aw,f int64
var j,R,S,T,U,V,W,X,aR,Y,Z,aa,ab,ax,ac,ay int64
var ad,ae,af,az,g,k,ag,ah,ai,aj,ak,al,am,aS,an,ao int64
var ap,aq,aA,aB,aC,aD,aE,aF,aG int64
_=aK
aH= *_i32(a,uint32(l0)+28)
if aH!=0{Fn11501(m)
a=m.M
aI=m.ExcPending
if aI!=0{return
}
return
}
aJ= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(aJ-4))
aK=23313264
c=0
aL= *_i64(a,uint32(b)+24)
aM= *_i64(a,uint32(b)+16)
aN= *_i64(a,uint32(b)+8)
aO= *_i64(a,uint32(b))
d=aN
h=aO
l=c
n=c
o=aL
p=aM
q=c
r=c
s=c
for{aP= *(*int64)(unsafe.Add(a,_consts[69]))
if base.I32_wrap_i64(int64(uint64(aP)>>(uint(l)%64))&1)!=0{t=n^o
u=p^q
v=d^r
w=h^s
}else{t=n
u=q
v=r
w=s
}
ar=d^o
x=base.I64_rotl(ar,int64(45))
*_i64(a,uint32(b)+24)=x
as=h^p
y=as^d<<17
*_i64(a,uint32(b)+16)=y
z=h^ar
*_i64(a,uint32(b))=z
A=d^as
*_i64(a,uint32(b)+8)=A
at=l+1
if at!=64{d=A
h=z
l=at
n=t
o=x
p=y
q=u
r=v
s=w
continue
}
break
break
}
e=A
i=z
B=0
C=t
D=x
E=y
F=u
G=v
H=w
for{aQ= *(*int64)(unsafe.Add(a,_consts[70]))
if base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64))&1)!=0{I=C^D
J=E^F
K=e^G
L=i^H
}else{I=C
J=F
K=G
L=H
}
au=e^D
N=base.I64_rotl(au,int64(45))
*_i64(a,uint32(b)+24)=N
av=i^E
O=av^e<<17
*_i64(a,uint32(b)+16)=O
P=i^au
*_i64(a,uint32(b))=P
Q=e^av
*_i64(a,uint32(b)+8)=Q
aw=B+1
if aw!=64{e=Q
i=P
B=aw
C=I
D=N
E=O
F=J
G=K
H=L
continue
}
break
break
}
f=Q
j=P
R=0
S=I
T=N
U=O
V=J
W=K
X=L
for{aR= *(*int64)(unsafe.Add(a,_consts[71]))
if base.I32_wrap_i64(int64(uint64(aR)>>(uint(R)%64))&1)!=0{Y=S^T
Z=U^V
aa=f^W
ab=j^X
}else{Y=S
Z=V
aa=W
ab=X
}
ax=f^T
ac=base.I64_rotl(ax,int64(45))
*_i64(a,uint32(b)+24)=ac
ay=j^U
ad=ay^f<<17
*_i64(a,uint32(b)+16)=ad
ae=j^ax
*_i64(a,uint32(b))=ae
af=f^ay
*_i64(a,uint32(b)+8)=af
az=R+1
if az!=64{f=af
j=ae
R=az
S=Y
T=ac
U=ad
V=Z
W=aa
X=ab
continue
}
break
break
}
g=af
k=ae
ag=0
ah=Y
ai=ac
aj=ad
ak=Z
al=aa
am=ab
for{aS= *(*int64)(unsafe.Add(a,_consts[72]))
if base.I32_wrap_i64(int64(uint64(aS)>>(uint(ag)%64))&1)!=0{an=ah^ai
ao=aj^ak
ap=g^al
aq=k^am
}else{an=ah
ao=ak
ap=al
aq=am
}
aA=g^ai
aB=base.I64_rotl(aA,int64(45))
*_i64(a,uint32(b)+24)=aB
aC=k^aj
aD=aC^g<<17
*_i64(a,uint32(b)+16)=aD
aE=k^aA
*_i64(a,uint32(b))=aE
aF=g^aC
*_i64(a,uint32(b)+8)=aF
aG=ag+1
if aG!=64{g=aF
k=aE
ag=aG
ah=an
ai=aB
aj=aD
ak=ao
al=ap
am=aq
continue
}
break
break
}
*_i64(a,uint32(b)+24)=an
*_i64(a,uint32(b)+16)=ao
*_i64(a,uint32(b)+8)=ap
*_i64(a,uint32(b))=aq
return
}
func Fn5983(m*base.Module)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,_consts[73]))
if a==0{return 0
}
c=Fn11470(m,1,a)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn5993(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e float64
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
e=Fn5990(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=e
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn5996(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=2147483647
return
}
func Fn6005(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l0-8)))
if b==1{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:c= *_i32(a,uint32(l0-12))
Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn6006(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e int32
_,_=d,e
d=27822020
b= *(*int32)(unsafe.Add(a,_consts[74]))
c= -1
*(*int32)(unsafe.Add(a,_consts[74]))=c
if b!=c{e=Fn14042(m,b)
a=m.M
}else{}
return 0
}
func Fn6041(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
b=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(b)
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(b)
return
}
func Fn6052(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto a
}
b:return
a:Fn13518(m,b)
a=m.M
c=m.ExcPending
if c==0{d= *_i32(a,uint32(l0)+20)
Fn38023(m,d)
a=m.M
goto b
}
return
}
func Fn6349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,c int32
b=Fn6514(m,l2,l6,l4,l3,9844351,0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l5))=b
return 0
}
func Fn6541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b,c,d int32
if l4==0{goto a
}
c=Fn6498(m,l1,l2,l3,1,2)
d=m.ExcPending
if d!=0{goto b
}
return c
a:a=Fn6496(m,l3,l1,l2,l3,l3)
b=m.ExcPending
if b==0{return a
}
b:return 0
}
func Fn6591(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+152)
if b!=0{goto a
}
b:return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+160)=0
*_i64(a,uint32(l0)+152)=0
goto b
}
return
}
func Fn6602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=Fn13251(m,l0,l1,l2)
c=m.M
if a==0{return 0
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(a)+8)))
if d==7{b=a
}else{b=0
}
return b
}
func Fn6606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
b=Fn13251(m,l0,l1,l2)
a=m.M
if b!=0{goto a
}
b:return
a:c=Fn13668(m,b)
a=m.M
d=m.ExcPending
if d==0{*_u8(a,uint32(l3))=uint8(c)
goto b
}
return
}
func Fn6610(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b,c int32
_=b
a=Fn13251(m,l0,l1,l2)
if a!=0{goto a
}
b:return
a:b=Fn6482(m,a,l3,l4)
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn6625(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return 0
a:Fn6967(m,b,1)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0))=0
goto b
}
return 0
}
func Fn6862(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-83320))
d=int64(*_i16(a,uint32(c)+148))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn6867(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+16)
b=c-83320
d= *_i32(a,uint32(b))
Fn6470(m,l0,l1,d,b)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn6868(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+16)
b=c-83320
d= *_i32(a,uint32(b))
Fn6471(m,l0,l1,d,b)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn6871(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-83320))
d= *(*int32)(unsafe.Add(a,_consts[77]))
Fn6474(m,l0,l1,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn6873(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-83320))
d= *(*int32)(unsafe.Add(a,_consts[77]))
Fn6476(m,l0,l1,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn6953(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f int32
var g int64
c= *_i32(a,uint32(l0)+uint32(_consts[78]))
d= *_i32(a,uint32(l0)+uint32(_consts[79]))
if l1!=0{b=l0+82006
}else{b=0
}
g= *_i64(a,uint32(l0)+uint32(_consts[80]))
e=Fn6954(m,c,d,b,g)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn6964(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=b+1
Fn6484(m,l0+24,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn6986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
if l3==0{goto a
}
Fn6982(m,l1,l2,1,5284,0)
b=m.ExcPending
if b!=0{goto b
}
return
a:Fn6976(m,l2,l1,l2,l2)
a=m.ExcPending
if a==0{return
}
b:return
}
func Fn7033(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l1))=b
return
}
func Fn7090(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-32))
g= *_i32(a,uint32(f)+48)
if g!=0{b=2
}else{b=3
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn7387(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
e=Fn7350(m)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{goto c
}
b=3
d: *_i32(a,uint32(l1)+8)=b
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
c:b=2
goto d
}
func Fn7390(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
e=Fn7371(m)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{goto c
}
b=2
d: *_i32(a,uint32(l1)+8)=b
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
c:b=3
goto d
}
func Fn7393(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int64(*(*uint32)(unsafe.Add(a,_consts[81])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn7434(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var b,d,e,f,g int32
var c int64
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
f=Fn7435(m,d,l1,e)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
c=base.I64_extend_i32_s(f)
*_i64(a,uint32(l2))=c
return c
}
func Fn7482(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(e-32)))
if f!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn7512(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if l2!=6{goto a
}
a=Fn13564(m,l0,l1,6)
b=m.ExcPending
if b!=0{goto b
}
if a==0{return 0
}
a:c=Fn7479(m,l0,l1,l2)
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn7528(m*base.Module,l0 int32)int32{a:=m.M
var l,f,n,o,g,p,h,q,i,j,b,r,k,e,c,s int32
var t int32
var d,u,v int64
_=l
l=27997584
d=base.I64_extend_i32_s(l0)
f=0
n=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if n&4!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[83]))
q= *(*int32)(unsafe.Add(a,_consts[84]))
i= *_i32(a,uint32(h+(q|base.I32_wrap_i64(d))<<2))
if i== -1{e=f
goto a
}
j=i
e:b=j+h
v= *_i64(a,uint32(b)+16)
if v!=d{goto b
}
r= *_i32(a,uint32(b)+24)
if r!=0{goto b
}
c=b
c:if c!=0{goto f
}
Fn13870(m,1,8857045,0)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
return 0
a:c=e
goto c
d:u=int64(*(*uint32)(unsafe.Add(a,_consts[85])))
if uint64(d)<uint64(u){goto h
}
i:c=0
goto c
h:o= *(*int32)(unsafe.Add(a,_consts[83]))
g=o+base.I32_wrap_i64(d)<<4
p=int32(*_u8(a,uint32(g)+8))
if p!=0{e=g
goto a
}
goto i
j:e=f
goto a
b:k= *_i32(a,uint32(b)+12)
if k!= -1{j=k
goto e
}
goto j
f:s= *_i32(a,uint32(c))
return s
g:return 0
}
func Fn7631(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
goto b
c:Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{goto d
}
e:return
}
func Fn7632(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{c= *_i32(a,uint32(b))
if c!=0{Fn38023(m,c)
a=m.M
}else{}
Fn38023(m,b)
a=m.M
}else{}
return
}
func Fn7670(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
if c!=0{goto a
}
b:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn7679(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
if c!=0{Fn38023(m,c)
a=m.M
}else{}
Fn38023(m,b)
a=m.M
return
}
func Fn7694(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:Fn13313(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b))
Fn11459(m,e)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn7695(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn7705(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn7697(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn9589(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto b
}
c:return
}
func Fn7699(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn7666(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto b
}
c:return
}
func Fn7755(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var b,a,c int32
b=m.G0
a=b-16
m.G0=a
Fn7728(m,a,l0,l1,l2,l3,l4,l5)
c=m.ExcPending
if c!=0{return
}
m.G0=a+16
return
}
func Fn7765(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0-8))
if b!=0{goto b
}
c:d= *_i32(a,uint32(l0-12))
Fn11415(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13600(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{goto c
}
a:return
}
func Fn7766(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[86]))
if b!=0{goto a
}
b:return 0
a:Fn13313(m,27998536)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[86]))=0
goto b
}
return 0
}
func Fn7767(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[87]))
if b!=0{goto a
}
b:return 0
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[87]))=0
goto b
}
return 0
}
func Fn7831(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b=Fn13254(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
Fn7832(m,l0,l1,23386208,l2)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn7838(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b=Fn13254(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
Fn7832(m,l0,l1,23386896,l2)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn7840(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b=Fn13254(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
Fn7832(m,l0,l1,23386976,l2)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn7852(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=int32(*_u16(a,uint32(l0)))
*_i32(a,uint32(l1)+8)=4
c=8
*_i64(a,uint32(l1))=base.I64_extend_i32_u((b<<(uint(c)%32)|int32(uint32(b)>>(uint(c)%32)))&65535)
return
}
func Fn8069(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8065(m,l1,d-56,8465773,7,0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8070(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8065(m,l1,d-56,8465818,11,0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8156(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b=0
Fn13876(m,b,8892423,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn8170(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8171(m,l0+16,d-4168)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8212(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0)+96)
c= *_i64(a,uint32(b)+48)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
}
func Fn8238(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-20))
if f!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn8255(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+80))
if a==0{return 0
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(a)+16)))
if d!=0{b=a+8
}else{b=0
}
return b
}
func Fn8257(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(b-24))
d= *_i32(a,uint32(l0)+88)
Fn8236(m,l0+80,l0+84,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn8293(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-16))
g= *_i32(a,uint32(f)+16)
if g!=0{b=2
}else{b=3
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn8300(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,b int64
a= *(*int64)(unsafe.Add(c,uint32(l0)+16))
b= *(*int64)(unsafe.Add(c,uint32(l1)+16))
return base.B2i32(b<a)-base.B2i32(a<b)
}
func Fn8301(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var a,b float64
var c,d int32
a= *(*float64)(unsafe.Add(e,uint32(l0)+16))
b= *(*float64)(unsafe.Add(e,uint32(l1)+16))
if base.F64_lt(a,b)!=0{c= -1
}else{c=1
}
if base.F64_ne(a,b)!=0{d=c
}else{d=0
}
return d
}
func Fn8308(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-16))
f= *_i32(a,uint32(e)+20)
*_i32(a,uint32(l1)+8)=f&1|2
return
}
func Fn8316(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-16))
g= *_i32(a,uint32(f)+16)
if g!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn8330(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0-16))
c= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=c
d= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=d
e=Fn13540(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn8335(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0-16))
c= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=c
d= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=d<<1
e=Fn13540(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn8337(m*base.Module,l0 int32){a:=m.M
var c,b,d int32
c=int32(*_u8(a,uint32(l0)+9))
if c!=0{b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d+1
}else{}
return
}
func Fn8342(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(b-16))
d= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(d-1)
return
}
func Fn8348(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8349(m,d-88,l0+16)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8354(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8350(m,d-88,l0+16)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8435(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=e
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[88]))
e=Fn11970(m,d,8640822,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8436(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=e
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[88]))
e=Fn11970(m,d,8640860,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8505(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8506(m,d-88,1,l1)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8507(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
Fn8506(m,d-88,2,l1)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8526(m,l0,l1,0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8526(m,l0,l1,1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn13683(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn13680(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8533(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn13681(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn13682(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8654(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8538(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8656(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8539(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8655(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8540(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8658(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8541(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8657(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8542(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8659(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8543(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8660(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,P,u,Q,i,R,j,S,T,v,k,U,l,w int32
var x,n,V,y,W,o,X,p,Y,Z,z,q,aa,r,A,B int32
var ab,C,D,E,F int32
var s,d,G,H,e,I,J,t,f,K,L,g,N,O int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{P= *_i32(a,uint32(h)+16)
w=h+20
x=P
}else{u=c+ -12
s= *_i64(a,uint32(l0)+16)
if s<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
i=c+ -13
d=0-s
for{G=10
H=base.I64_div_u_s(d,G)
R=base.I32_wrap_i64(d-H*G)|48
*_u8(a,uint32(i))=uint8(R)
j=i-1
if 9<uint64(d){i=j
d=H
continue
}
break
break
}
S=45
*_u8(a,uint32(j))=uint8(S)
l=j
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
v=u
e=s
for{k=v-1
I=10
J=base.I64_div_u_s(e,I)
U=base.I32_wrap_i64(e-J*I)|48
*_u8(a,uint32(k))=uint8(U)
if 9<uint64(e){v=k
e=J
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l1)+24)
if n!=0{V= *_i32(a,uint32(n)+16)
A=n+20
B=V
}else{y=c+ -44
t= *_i64(a,uint32(l1)+16)
if t<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
f=0-t
o=c+ -45
for{K=10
L=base.I64_div_u_s(f,K)
X=base.I32_wrap_i64(f-L*K)|48
*_u8(a,uint32(o))=uint8(X)
p=o-1
if 9<uint64(f){f=L
o=p
continue
}
break
break
}
Y=45
*_u8(a,uint32(p))=uint8(Y)
r=p
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
g=t
z=y
for{q=z-1
N=10
O=base.I64_div_u_s(g,N)
aa=base.I32_wrap_i64(g-O*N)|48
*_u8(a,uint32(q))=uint8(aa)
if 9<uint64(g){g=O
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
ab=Fn13679(m,w,x,A,B)
a=m.M
m.G0=b- -64
C=0-ab
if C!=0{F=C
}else{D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l1)+12)
F=base.B2i32(uint32(E)<uint32(D))-base.B2i32(uint32(D)<uint32(E))
}
return F
}
func Fn8550(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,P,u,Q,i,R,j,S,T,v,k,U,l,w int32
var x,n,V,y,W,o,X,p,Y,Z,z,q,aa,r,A,B int32
var C,D,E,F int32
var s,d,G,H,e,I,J,t,f,K,L,g,N,O int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l1)+24)
if h!=0{P= *_i32(a,uint32(h)+16)
w=h+20
x=P
}else{u=c+ -12
s= *_i64(a,uint32(l1)+16)
if s<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
i=c+ -13
d=0-s
for{G=10
H=base.I64_div_u_s(d,G)
R=base.I32_wrap_i64(d-H*G)|48
*_u8(a,uint32(i))=uint8(R)
j=i-1
if 9<uint64(d){i=j
d=H
continue
}
break
break
}
S=45
*_u8(a,uint32(j))=uint8(S)
l=j
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
v=u
e=s
for{k=v-1
I=10
J=base.I64_div_u_s(e,I)
U=base.I32_wrap_i64(e-J*I)|48
*_u8(a,uint32(k))=uint8(U)
if 9<uint64(e){v=k
e=J
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l0)+24)
if n!=0{V= *_i32(a,uint32(n)+16)
A=n+20
B=V
}else{y=c+ -44
t= *_i64(a,uint32(l0)+16)
if t<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
f=0-t
o=c+ -45
for{K=10
L=base.I64_div_u_s(f,K)
X=base.I32_wrap_i64(f-L*K)|48
*_u8(a,uint32(o))=uint8(X)
p=o-1
if 9<uint64(f){f=L
o=p
continue
}
break
break
}
Y=45
*_u8(a,uint32(p))=uint8(Y)
r=p
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
g=t
z=y
for{q=z-1
N=10
O=base.I64_div_u_s(g,N)
aa=base.I32_wrap_i64(g-O*N)|48
*_u8(a,uint32(q))=uint8(aa)
if 9<uint64(g){g=O
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
C=Fn9360(m,w,x,A,B,0)
a=m.M
m.G0=b- -64
if C!=0{F=C
}else{D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l1)+12)
F=base.B2i32(uint32(E)<uint32(D))-base.B2i32(uint32(D)<uint32(E))
}
return F
}
func Fn8551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,P,u,Q,i,R,j,S,T,v,k,U,l,w int32
var x,n,V,y,W,o,X,p,Y,Z,z,q,aa,r,A,B int32
var C,D,E,F int32
var s,d,G,H,e,I,J,t,f,K,L,g,N,O int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l1)+24)
if h!=0{P= *_i32(a,uint32(h)+16)
w=h+20
x=P
}else{u=c+ -12
s= *_i64(a,uint32(l1)+16)
if s<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
i=c+ -13
d=0-s
for{G=10
H=base.I64_div_u_s(d,G)
R=base.I32_wrap_i64(d-H*G)|48
*_u8(a,uint32(i))=uint8(R)
j=i-1
if 9<uint64(d){i=j
d=H
continue
}
break
break
}
S=45
*_u8(a,uint32(j))=uint8(S)
l=j
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
v=u
e=s
for{k=v-1
I=10
J=base.I64_div_u_s(e,I)
U=base.I32_wrap_i64(e-J*I)|48
*_u8(a,uint32(k))=uint8(U)
if 9<uint64(e){v=k
e=J
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l0)+24)
if n!=0{V= *_i32(a,uint32(n)+16)
A=n+20
B=V
}else{y=c+ -44
t= *_i64(a,uint32(l0)+16)
if t<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
f=0-t
o=c+ -45
for{K=10
L=base.I64_div_u_s(f,K)
X=base.I32_wrap_i64(f-L*K)|48
*_u8(a,uint32(o))=uint8(X)
p=o-1
if 9<uint64(f){f=L
o=p
continue
}
break
break
}
Y=45
*_u8(a,uint32(p))=uint8(Y)
r=p
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
g=t
z=y
for{q=z-1
N=10
O=base.I64_div_u_s(g,N)
aa=base.I32_wrap_i64(g-O*N)|48
*_u8(a,uint32(q))=uint8(aa)
if 9<uint64(g){g=O
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
C=Fn9360(m,w,x,A,B,1)
a=m.M
m.G0=b- -64
if C!=0{F=C
}else{D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l1)+12)
F=base.B2i32(uint32(E)<uint32(D))-base.B2i32(uint32(D)<uint32(E))
}
return F
}
func Fn8558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,P,u,Q,i,R,j,S,T,v,k,U,l,w int32
var x,n,V,y,W,o,X,p,Y,Z,z,q,aa,r,A,B int32
var C,D,E,F int32
var s,d,G,H,e,I,J,t,f,K,L,g,N,O int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{P= *_i32(a,uint32(h)+16)
w=h+20
x=P
}else{u=c+ -12
s= *_i64(a,uint32(l0)+16)
if s<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
i=c+ -13
d=0-s
for{G=10
H=base.I64_div_u_s(d,G)
R=base.I32_wrap_i64(d-H*G)|48
*_u8(a,uint32(i))=uint8(R)
j=i-1
if 9<uint64(d){i=j
d=H
continue
}
break
break
}
S=45
*_u8(a,uint32(j))=uint8(S)
l=j
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
v=u
e=s
for{k=v-1
I=10
J=base.I64_div_u_s(e,I)
U=base.I32_wrap_i64(e-J*I)|48
*_u8(a,uint32(k))=uint8(U)
if 9<uint64(e){v=k
e=J
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l1)+24)
if n!=0{V= *_i32(a,uint32(n)+16)
A=n+20
B=V
}else{y=c+ -44
t= *_i64(a,uint32(l1)+16)
if t<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
f=0-t
o=c+ -45
for{K=10
L=base.I64_div_u_s(f,K)
X=base.I32_wrap_i64(f-L*K)|48
*_u8(a,uint32(o))=uint8(X)
p=o-1
if 9<uint64(f){f=L
o=p
continue
}
break
break
}
Y=45
*_u8(a,uint32(p))=uint8(Y)
r=p
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
g=t
z=y
for{q=z-1
N=10
O=base.I64_div_u_s(g,N)
aa=base.I32_wrap_i64(g-O*N)|48
*_u8(a,uint32(q))=uint8(aa)
if 9<uint64(g){g=O
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
C=Fn9360(m,w,x,A,B,0)
a=m.M
m.G0=b- -64
if C!=0{F=C
}else{D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l1)+12)
F=base.B2i32(uint32(E)<uint32(D))-base.B2i32(uint32(D)<uint32(E))
}
return F
}
func Fn8559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,P,u,Q,i,R,j,S,T,v,k,U,l,w int32
var x,n,V,y,W,o,X,p,Y,Z,z,q,aa,r,A,B int32
var C,D,E,F int32
var s,d,G,H,e,I,J,t,f,K,L,g,N,O int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{P= *_i32(a,uint32(h)+16)
w=h+20
x=P
}else{u=c+ -12
s= *_i64(a,uint32(l0)+16)
if s<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
i=c+ -13
d=0-s
for{G=10
H=base.I64_div_u_s(d,G)
R=base.I32_wrap_i64(d-H*G)|48
*_u8(a,uint32(i))=uint8(R)
j=i-1
if 9<uint64(d){i=j
d=H
continue
}
break
break
}
S=45
*_u8(a,uint32(j))=uint8(S)
l=j
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
v=u
e=s
for{k=v-1
I=10
J=base.I64_div_u_s(e,I)
U=base.I32_wrap_i64(e-J*I)|48
*_u8(a,uint32(k))=uint8(U)
if 9<uint64(e){v=k
e=J
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l1)+24)
if n!=0{V= *_i32(a,uint32(n)+16)
A=n+20
B=V
}else{y=c+ -44
t= *_i64(a,uint32(l1)+16)
if t<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
f=0-t
o=c+ -45
for{K=10
L=base.I64_div_u_s(f,K)
X=base.I32_wrap_i64(f-L*K)|48
*_u8(a,uint32(o))=uint8(X)
p=o-1
if 9<uint64(f){f=L
o=p
continue
}
break
break
}
Y=45
*_u8(a,uint32(p))=uint8(Y)
r=p
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
g=t
z=y
for{q=z-1
N=10
O=base.I64_div_u_s(g,N)
aa=base.I32_wrap_i64(g-O*N)|48
*_u8(a,uint32(q))=uint8(aa)
if 9<uint64(g){g=O
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
C=Fn9360(m,w,x,A,B,1)
a=m.M
m.G0=b- -64
if C!=0{F=C
}else{D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l1)+12)
F=base.B2i32(uint32(E)<uint32(D))-base.B2i32(uint32(D)<uint32(E))
}
return F
}
func Fn8563(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8565(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8568(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e int32
b=Fn8569(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{e=b
}else{c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l1)+12)
e=base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
return e
}
func Fn8724(m*base.Module){b:=m.M
var a,c,d int32
_=c
a= *(*int32)(unsafe.Add(b,_consts[89]))
if a!=0{goto a
}
b:return
a:c=Fn13311(m,a,8708152,16)
b=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn8738(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int64(*(*int16)(unsafe.Add(a,_consts[90])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn8851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,i,j,c,f,k,l,g,h,n,o,b,p,q int32
if l1==0{goto c
}
d= *_i32(a,uint32(l1)+16)
if d==4{goto d
}
c=d
e:if c==3{goto f
}
g=c
g:if g!=2{goto b
}
h=2
n=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if n!=0{goto b
}
b=1
a:if b!=0{goto h
}
i:q=Fn13417(m,l1)
a=m.M
*_u8(a,uint32(l2+l3))=uint8(q)
return 0
c:b=0
goto a
d:e=4
i=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if i!=0{j= *_i32(a,uint32(l1)+16)
c=j
goto e
}
b=1
goto a
b:o=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(o!=0)
goto a
f:f=3
k=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if k!=0{l= *_i32(a,uint32(l1)+16)
g=l
goto g
}
b=1
goto a
h:Fn13870(m,8192,9042072,0)
a=m.M
p=m.ExcPending
if p==0{goto i
}
return 0
}
func Fn8883(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *(*int64)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
}
func Fn8977(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
Fn13803(m,28000880)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[92]))=0
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var d,a,b int32
Fn8999(m,l0)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
a=1
if uint32(l2-a)<=uint32(a){*(*int32)(unsafe.Add(c,uint32(l4)+8))=15
b=l4
}else{b=28089048
}
return b
}
func Fn8998(m*base.Module,l0 int32)int32{a:=m.M
var f,O,n,g,k,P,o,Q,R,p,h,q,S,d,e,r int32
var T,l,s,t,U,u,V,v,w,x,i,y,j,z,A,B int32
var C,D,E,b,c,F,G,H,I,J,K,L,N int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af int64
f=Fn13602(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
*_i32(a,uint32(f)+20)=28010152
n=0
*_i32(a,uint32(f)+24)=n
g= *_i32(a,uint32(l0)+24)
if g==n{goto a
}
k=f+32
P=int32(*_u8(a,uint32(l0)+19))
if P&2==0{goto b
}
o= *_i32(a,uint32(l0)+216)
if o==0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[93]))
R= *_i32(a,uint32(Q+o))
p=R
d:h= *_i32(a,uint32(p))
q=h+g<<4
S=int32(*_u8(a,uint32(l0)))
if S!=1{goto e
}
x=g&3
if x!=0{goto f
}
D=k
E=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=D
c=E
h:Y= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=Y
Z= *_i64(a,uint32(c))
*_i64(a,uint32(b))=Z
F=24
aa= *_i64(a,uint32(c+F))
*_i64(a,uint32(b+F))=aa
G=16
ab= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ab
H=40
ac= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ac
I=32
ad= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ad
J=48
ae= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ae
K=56
af= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=af
L= -64
N=c-L
if N!=q{b=b-L
c=N
goto h
}
a:return f
c:return 0
b:p=l0+32
goto d
e:d=k
e=h
i:r=4
T= *_i32(a,uint32(e+r))
l= *_i32(a,uint32(e))
s=8
t= *_i32(a,uint32(e+s))
*_i32(a,uint32(d+s))=t
*_i32(a,uint32(d+r))=T
*_i32(a,uint32(d))=l
if t&65280!=0{goto j
}
k:u=12
V= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=V
v=16
w=e+v
if w!=q{d=d+v
e=w
goto i
}
goto a
j:U= *_i32(a,uint32(l))
*_i32(a,uint32(l))=U+1
goto k
f:i=k
y=x
j=h
l:W= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=W
X= *_i64(a,uint32(j))
*_i64(a,uint32(i))=X
z=16
A=i+z
B=j+z
C=y-1
if C!=0{i=A
y=C
j=B
goto l
}
D=A
E=B
goto g
}
func Fn9005(m*base.Module){a:=m.M
var b,c,d,e,f int32
_,_=c,e
b= *(*int32)(unsafe.Add(a,_consts[94]))
if b==0{goto a
}
e=Fn10962(m,9843598,1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:c=Fn10962(m,9783789,8)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn9008(m*base.Module){a:=m.M
var b,c,d int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[94]))
if b==0{goto a
}
b:return
a:c=Fn10962(m,9783798,9)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn9015(m*base.Module){a:=m.M
var b,c,d,e,f int32
_,_=c,e
b= *(*int32)(unsafe.Add(a,_consts[94]))
if b==0{goto a
}
e=Fn10962(m,9836849,76)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:c=Fn10962(m,9790392,7)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn9037(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-52))
Fn9038(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn9039(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-48))
Fn9038(m,e,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn9042(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(e-24)))
if f!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn9052(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l1)))
if b==2{Fn13872(m,1,8586985,0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{return 0
}
}
func Fn9103(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=4614256656552045848
return
}
func Fn9137(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+16)=1167088121787636990
*_i64(a,uint32(l0)+8)= -1167088121787636991
*_i64(a,uint32(l0))=0
return
}
func Fn9396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1)+16)
if b!=0{goto a
}
b:Fn9397(m,l1,1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return 0
a:Fn10898(m,8729643,8192,9043226,0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return 0
}
func Fn9402(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn9401(m,l0,l1,a+15)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn9474(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,L,N,r,s,h,O,t,P,u,v,i,Q,w,R int32
var j,x,k,S,y,T,z,U,b,c,d,g,af,A,l,n int32
var B,V,C,W,X,D,o,p,E,Y,Z,aa,F,q,G,ab int32
var H,ac,ad,I,e,f,ae int32
J=Fn37997(m,l1)
a=m.M
if(l0^l1)&3!=0{goto h
}
K=0
L=base.B2i32(l2!=K)
if l1&3==K{goto i
}
if l2==0{goto j
}
N=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0))=uint8(N)
if N==0{goto k
}
r=1
s=l0+r
h=l2-r
O=0
t=l1+r
if t&3==O{goto c
}
if h==0{goto c
}
P=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(P)
if P==0{e=h
f=s
goto a
}
u=2
v=l0+u
i=l2-u
Q=0
w=l1+u
if w&3==Q{goto d
}
if i==0{goto d
}
R=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(R)
if R==0{e=i
f=v
goto a
}
j=3
x=l0+j
k=l2-j
S=0
y=l1+j
if y&j==S{goto e
}
if k==0{goto e
}
T=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(T)
if T==0{e=k
f=x
goto a
}
z=4
U=l2-z
b=U
c=l0+z
d=l1+z
g=base.B2i32(U!=0)
b:if g==0{I=c
goto f
}
af=int32(*_u8(a,uint32(d)))
if af==0{goto l
}
if uint32(b)<4{o=b
p=c
E=d
goto g
}
A=b
l=c
n=d
m:B= *_i32(a,uint32(n))
V= -2139062144
if(16843008-B|B)&V!=V{Y=A
Z=l
aa=n
goto n
}
*_i32(a,uint32(l))=B
C=4
W=l+C
X=n+C
D=A-C
if 3<uint32(D){A=D
l=W
n=X
goto m
}
o=D
p=W
E=X
g:if o==0{I=p
goto f
}
Y=o
Z=p
aa=E
n:F=Y
q=Z
G=aa
o:ab=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(q))=uint8(ab)
if ab==0{goto p
}
H=1
ac=q+H
ad=F-H
if ad!=0{F=ad
q=ac
G=G+H
goto o
}
I=ac
f:e=0
f=I
a:if e!=0{goto q
}
r:if uint32(J)<uint32(l2){goto s
}
ae=l2
t:return l0+ae
h:o=l2
p=l0
E=l1
goto g
i:b=l2
c=l0
d=l1
g=L
goto b
j:b=l2
c=l0
d=l1
g=L
goto b
k:e=l2
f=l0
goto a
c:b=h
c=s
d=t
g=base.B2i32(h!=O)
goto b
d:b=i
c=v
d=w
g=base.B2i32(i!=Q)
goto b
e:b=k
c=x
d=y
g=base.B2i32(k!=S)
goto b
l:e=b
f=c
goto a
p:e=F
f=q
goto a
q:base.MemoryFill(m,f,int32(0),e)
goto r
s:ae=J
goto t
}
func Fn9502(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0-8))
if b!=0{Fn14136(m,b)
a=m.M
}else{}
Fn13600(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn9524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,e,f,q,g,h,r,i,b,j,k,s,t,d,l,u int32
var v,n,o,w,x,c int32
p= *(*int32)(unsafe.Add(a,_consts[95]))
e=Fn13251(m,p,8451976,17)
a=m.M
if e==0{goto c
}
f= *_i32(a,uint32(e))
q=int32(*_u8(a,uint32(f)+38))
if q!=0{g=24
goto d
}
g=20
d:h= *_i32(a,uint32(g+f))
r= *(*int32)(unsafe.Add(a,_consts[96]))
if h!=0{goto e
}
i=r
f:b=i
g:if b==0{goto h
}
j= *_i32(a,uint32(b)+16)
if j==4{goto i
}
d=j
j:if d==3{goto k
}
n=d
l:if n!=2{goto b
}
o=2
w=Fn13678(m,b+20,o,8746113,o)
a=m.M
if w!=0{goto b
}
c=1
a: *(*uint8)(unsafe.Add(a,_consts[97]))=uint8(c)
return 0
c:b=0
goto g
e:i=h
goto f
h:c=0
goto a
i:k=4
s=Fn13678(m,b+20,k,8879606,k)
a=m.M
if s!=0{t= *_i32(a,uint32(b)+16)
d=t
goto j
}
c=1
goto a
b:x=Fn37968(m,b+20)
a=m.M
c=base.B2i32(x!=0)
goto a
k:l=3
u=Fn13678(m,b+20,l,8578816,l)
a=m.M
if u!=0{v= *_i32(a,uint32(b)+16)
n=v
goto l
}
c=1
goto a
}
func Fn9586(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-260
if uint32(a)<=151{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[98])))
b=c
}else{b=0
}
return b
}
func Fn9635(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-4))
g= *_i32(a,uint32(f)+8)
if g!=1{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn9688(m*base.Module,l0 int32){var a,b,c int32
if l0!=0{goto b
}
c:return
b:Fn9780(m,l0,23633176)
a=m.ExcPending
if a!=0{goto a
}
Fn9780(m,l0+84,23633176)
b=m.ExcPending
if b!=0{goto a
}
Fn11415(m,l0)
c=m.ExcPending
if c==0{goto c
}
a:return
}
func Fn9723(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,c int32
var e int64
b=1
d=int32(*_u8(a,uint32(l0)+50))
if d==b{e=int64(*_u16(a,uint32(l0)+48))
*_i64(a,uint32(l2))=e
c=4
}else{c=b
}
*_i32(a,uint32(l2)+8)=c
return 0
}
func Fn9734(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
var c int32
b=int64(*_u16(a,uint32(l0)+16))
if b==0{c=1
}else{*_i64(a,uint32(l2))=b
c=4
}
*_i32(a,uint32(l2)+8)=c
return 0
}
func Fn9745(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=(l0-48)&255
if uint32(a)<=54{c=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[99]))))
b=c
}else{b=0
}
return b
}
func Fn9757(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=l1
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if uint32(a)<=2{d=a+1
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(d)
*(*uint8)(unsafe.Add(b,uint32(l0+a)+1))=uint8(c)
}else{}
return
}
func Fn9772(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-45
if uint32(a)<=81{c=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[100]))))
b=c
}else{b=0
}
return b
}
func Fn9817(m*base.Module)int32{a:=m.M
var e,b,j,f,g,h,k,c,l,d,i int32
e= *(*int32)(unsafe.Add(a,_consts[101]))
if e== -1{goto b
}
i=e
c:return i
b:b=1
j= *(*int32)(unsafe.Add(a,_consts[102]))
if j<=b{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[103]))
if f==0{goto e
}
g=f+20
h= *_i32(a,uint32(g))
if 0<=h{c=h
goto a
}
k=int32(*_u8(a,uint32(g)+8))
if k!=1{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[104]))=8
d=0
f: *(*int32)(unsafe.Add(a,_consts[101]))=d
i=d
goto c
g:d=l
goto f
a:l=Fn37767(m,c)
a=m.M
goto g
d:c=b
goto a
e:c=b
goto a
}
func Fn9819(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
b=28100180
c= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[106]))=c
*(*int32)(unsafe.Add(a,_consts[105]))=7588
return 0
}
func Fn9875(m*base.Module,l0 int32){b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if a&96==0{*(*int32)(unsafe.Add(b,uint32(l0)+4))=a|32
}else{}
return
}
func Fn9876(m*base.Module,l0 int32){b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if a&96==32{*(*int32)(unsafe.Add(b,uint32(l0)+4))=a& -97
}else{}
return
}
func Fn9878(m*base.Module)int32{b:=m.M
var a int32
var c int64
a=Fn38022(m,16)
b=m.M
c=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
return a
}
func Fn9879(m*base.Module,l0 int32){a:=m.M
var b int32
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
b= *_i32(a,uint32(l0)+12)
Fn38023(m,b)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn9910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+8)
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+8)
h=Fn37990(m,d,g)
a=m.M
return h
}
func Fn9911(m*base.Module,l0 int32){b:=m.M
var a int32
*(*int32)(unsafe.Add(b,_consts[107]))=l0
if l0!=0{a=l0+16
}else{a=0
}
*(*int32)(unsafe.Add(b,_consts[108]))=a
return
}
func Fn9917(m*base.Module)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,_consts[109]))
if a==0{return 0
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if d!=0{b=a
}else{b=0
}
return b
}
func Fn9921(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=Fn38022(m,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int64)(unsafe.Add(b,uint32(a)))=0
return a
}
func Fn9948(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn9947(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn9951(m*base.Module)int32{b:=m.M
var c,a int32
c=0
a=Fn38022(m,20)
b=m.M
*(*uint8)(unsafe.Add(b,uint32(a)+16))=uint8(c)
*(*int64)(unsafe.Add(b,uint32(a)+8))=4294967296
*(*int64)(unsafe.Add(b,uint32(a)))=0
return a
}
func Fn9992(m*base.Module,l0 int32)int32{b:=m.M
var a int32
var c int64
a=Fn38022(m,24)
b=m.M
c=0
*(*int64)(unsafe.Add(b,uint32(a)+4))=c
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int64)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+20))=0
return a
}
func Fn10015(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+8)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
return
}
func Fn10034(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return
}
func Fn10064(m*base.Module)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,_consts[111]))
if a!=0{d=Fn37990(m,a,8693342)
c=m.M
b=base.B2i32(d==0)
}else{b=0
}
return b
}
func Fn10079(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
Fn9927(m,8,7,9169016,8534839,0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+24)
Fn9890(m,c,0,7710)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn10095(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+8)
d=Fn37990(m,c,l2)
a=m.M
if d==0{*_i32(a,uint32(l0))=1
}else{}
return
}
func Fn10116(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,d,b,g,c,e int32
f= *_i32(a,uint32(l0))
d=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+4)=7
*_i32(a,uint32(b))=8546690
g=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=g
c=f+8
for{e= *_i32(a,uint32(c))
if e!=0{c=e+12
continue
}
break
break
}
*_i32(a,uint32(c))=b
return
}
func Fn10118(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,d,e,j,f,b,k,c,g int32
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1)+20)
d=20
e=i+d
j=Fn37997(m,e)
a=m.M
f=0
b=Fn38022(m,d)
a=m.M
*_i32(a,uint32(b)+4)=8
*_i32(a,uint32(b))=8934998
k=Fn9952(m,e,j)
a=m.M
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=k
c=h+8
for{g= *_i32(a,uint32(c))
if g!=0{c=g+12
continue
}
break
break
}
*_i32(a,uint32(c))=b
return
}
func Fn10270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+44)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+8)
m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,l1,0,l3,l2)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn10271(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+40)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+8)
m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,c,l1,0,l3,l2,l4)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn10387(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
Fn37176(m,8851011)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn37176(m,8721985)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[112]))=0
*(*int32)(unsafe.Add(a,_consts[113]))=23486
return 0
}
a:return 0
}
func Fn10447(m*base.Module,l0 int32)int64{c:=m.M
var d,g,e,a int64
var f,b int32
d=0
f= *(*int32)(unsafe.Add(c,uint32(l0)))
if f==0{a=d
}else{b= *(*int32)(unsafe.Add(c,uint32(f)))
if b==0{a=d
}else{if b==0{e= -1
}else{g= *(*int64)(unsafe.Add(c,uint32(b)+48))
e=g
}
a=e
}
}
return a
}
func Fn10448(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,e,c int32
a=0
if l0==a{c=a
}else{b= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if b==0{c=a
}else{e=Fn37997(m,b)
d=m.M
*(*int32)(unsafe.Add(d,uint32(l1)))=e
c=b
}
}
return c
}
func Fn10549(m*base.Module,l0 int32){b:=m.M
var d,a,c,e int32
d= *(*int32)(unsafe.Add(b,uint32(l0)))
a=d
a:c= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn11415(m,a)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if c!=0{a=c
goto a
}
return
b:return
}
func Fn10602(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+136))
d=int32(*(*uint8)(unsafe.Add(c,uint32(a)+513)))
if d!=0{b=a+513
}else{b=9432357
}
return b
}
func Fn10641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
if l0==0{return 0
}
b= *_i32(a,uint32(l0)+792)
*_i32(a,uint32(l0)+792)=l1
return b
}
func Fn10743(m*base.Module,l0 int32)int64{b:=m.M
var c,e,a int64
var d,f int32
c=0
if l0==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(d)+52))
e= *(*int64)(unsafe.Add(b,uint32(f)+16))
a=e
}
}
return a
}
func Fn10744(m*base.Module,l0 int32)int64{b:=m.M
var c,e,a int64
var d,f int32
c=0
if l0==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(d)+52))
e= *(*int64)(unsafe.Add(b,uint32(f)+8))
a=e
}
}
return a
}
func Fn10746(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+36))
b=e
}
}
return b
}
func Fn10747(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+32))
b=e
}
}
return b
}
func Fn10748(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(d)+52))
f= *(*int32)(unsafe.Add(c,uint32(e)))
b=f
}
}
return b
}
func Fn10749(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(d)+88))
f= *(*int32)(unsafe.Add(c,uint32(e)+520))
b=f
}
}
return b
}
func Fn10750(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+88))
b=e
}
}
return b
}
func Fn10756(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(d)+52))
f= *(*int32)(unsafe.Add(c,uint32(e)+4))
b=f
}
}
return b
}
func Fn10794(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+32)
if c==0{goto b
}
a:e= *_i32(a,uint32(l0)+40)
b=e
c:return b
b:d=int32(*_u8(a,uint32(l0)+56))
if d!=1{b=0
goto c
}
goto a
goto a
}
func Fn10797(m*base.Module,l0 int32)int32{a:=m.M
var c,d int64
var e,b int32
c= *_i64(a,uint32(l0)+32)
d= *_i64(a,uint32(l0)+624)
if uint64(d-1)<uint64(c){e= *_i32(a,uint32(l0)+40)
b=e
}else{b=0
}
return b
}
func Fn10798(m*base.Module,l0 int32,l1 int64)int32{c:=m.M
var a,b int64
a= *(*int64)(unsafe.Add(c,uint32(l0)+32))
if uint64(l1)<uint64(a){b=l1
}else{b=a
}
*(*int64)(unsafe.Add(c,uint32(l0)+624))=b
return 0
}
func Fn10828(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=27830356
return
}
func Fn10830(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=27830392
return
}
func Fn10835(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=27830440
return
}
func Fn10839(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+16)=0
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=27830488
return
}
func Fn10920(m*base.Module){a:=m.M
var b,c,d,e,f int32
_=c
b=1
*(*uint16)(unsafe.Add(a,_consts[90]))=uint16(b)
c=28086648
d= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=d&-16|2
e=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if e==0{Fn13860(m)
a=m.M
f=m.ExcPending
if f!=0{return
}
base.Wasm_trap_unreachable()
for{}
}else{return
}
}
func Fn10927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var h,i,j,d,e int64
var b,a,f,k,l,n,v,o,p,q,r,g,s,w,t,u int32
h=0
b=l1+20
a:a=b+1
f=int32(*(*int8)(unsafe.Add(c,uint32(b))))
k=f&255
if k==32{b=a
goto a
}
if 4294967290<uint32(f-14){b=a
goto a
}
l=1
switch k-43{case 0:n=l
goto b
default:case 2:goto c
}
o=a-1
p=f
q=l
d:r=p-48
if uint32(r)<=9{goto e
}
d=h
f:if q!=0{goto g
}
e=d
h:if-1<=e{goto i
}
u= -1
j:return u
b:v=int32(*(*int8)(unsafe.Add(c,uint32(a))))
o=a
p=v
q=n
goto d
c:n=0
goto b
e:g=o+1
s=r
i=h
k:j=i*10-base.I64_extend_i32_u(s)
w=int32(*(*int8)(unsafe.Add(c,uint32(g))))
t=w-48
if uint32(t)<10{g=g+1
s=t
i=j
goto k
}
d=j
goto f
g:e=0-d
goto h
i: *(*int64)(unsafe.Add(c,_consts[116]))=e
u=0
goto j
}
func Fn10930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d int32
if l1!=0{goto a
}
b=0
b: *_i32(a,uint32(l2+l3))=b
c= *(*int32)(unsafe.Add(a,_consts[117]))
if c!=0{goto c
}
d:return 0
a:b=l1+20
goto b
c:m.T0[c].(func(*base.Module))(m)
a=m.M
d=m.ExcPending
if d==0{goto d
}
return 0
}
func Fn10938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var h,i,j,d,e int64
var b,a,f,k,l,n,v,o,p,q,r,g,s,w,t,u int32
h=0
b=l1+20
a:a=b+1
f=int32(*(*int8)(unsafe.Add(c,uint32(b))))
k=f&255
if k==32{b=a
goto a
}
if 4294967290<uint32(f-14){b=a
goto a
}
l=1
switch k-43{case 0:n=l
goto b
default:case 2:goto c
}
o=a-1
p=f
q=l
d:r=p-48
if uint32(r)<=9{goto e
}
d=h
f:if q!=0{goto g
}
e=d
h:if-1<=e{goto i
}
u= -1
j:return u
b:v=int32(*(*int8)(unsafe.Add(c,uint32(a))))
o=a
p=v
q=n
goto d
c:n=0
goto b
e:g=o+1
s=r
i=h
k:j=i*10-base.I64_extend_i32_u(s)
w=int32(*(*int8)(unsafe.Add(c,uint32(g))))
t=w-48
if uint32(t)<10{g=g+1
s=t
i=j
goto k
}
d=j
goto f
g:e=0-d
goto h
i: *(*int64)(unsafe.Add(c,_consts[118]))=e
u=0
goto j
}
func Fn10948(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,b int32
d=int32(*(*uint16)(unsafe.Add(c,uint32(l0))))
a=(d-1)&65535
if uint32(a)<=2{e=int32(*(*uint8)(unsafe.Add(c,uint32(a)+uint32(_consts[119]))))
b=e
}else{b=0
}
return b
}
func Fn10959(m*base.Module,l0 int32){a:=m.M
var b,c int32
_=b
b=28086648
c= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=c&-16|l0&15
return
}
func Fn10960(m*base.Module)int32{a:=m.M
var d,e,b,f,c int32
d=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
e= *(*int32)(unsafe.Add(a,_consts[120]))
if e!=0{b=16
}else{b=0
}
f= *(*int32)(unsafe.Add(a,_consts[121]))
if f!=0{c=32
}else{c=0
}
return d|b|c
}
func Fn10968(m*base.Module){a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[120]))
if b==0{goto a
}
b:c=Fn10967(m,1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
if c==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[120]))
if e!=0{goto b
}
a:return
c:return
}
func Fn10970(m*base.Module)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[120]))
if b==0{return 0
}
c= *(*int32)(unsafe.Add(a,_consts[122]))
return c
}
func Fn11004(m*base.Module){a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[123]))
c=Fn37990(m,b,9182133)
a=m.M
if c!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[124]))
if d!=0{goto a
}
Fn11068(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn11027(m*base.Module){b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,_consts[125]))=a
*(*int32)(unsafe.Add(b,_consts[126]))=a
*(*uint8)(unsafe.Add(b,_consts[127]))=uint8(a)
return
}
func Fn11055(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
a:return
b:Fn11415(m,b)
a=m.M
d=m.ExcPending
if d==0{goto c
}
e:return
d:Fn11415(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
goto a
goto a
}
func Fn11076(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if b==1{goto b
}
a: *(*int32)(unsafe.Add(a,_consts[130]))=l0
c:return
b:c= *(*int32)(unsafe.Add(a,_consts[129]))
if c!=0{goto c
}
goto a
goto a
}
func Fn11078(m*base.Module){a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[131]))
if b==0{return
}
c= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[b].(func(*base.Module,int32))(m,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn11097(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(c))
e=Fn11110(m,d,l1)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e!=0{b=0
}else{*_i32(a,uint32(l0)+8)=5
b= -1
}
return b
}
func Fn11103(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=73{b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[133]))))
a=b
}else{a=1
}
return a
}
func Fn11116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e int64
var b,f,c,d int32
e= *_i64(a,uint32(l1))
b=Fn11225(m,l0,e,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(b)
c= -1
if b==c{d=c
}else{d=0
}
return d
}
func Fn11146(m*base.Module,l0 int32)int32{a:=m.M
var b,c,h,d,i,e,j,f,g int32
b=97
c=Fn37989(m,l0,b)
a=m.M
h=int32(*_u8(a,uint32(c)))
if h==b{d=c
}else{d=0
}
if d!=0{g=4
}else{i=Fn37992(m,l0,9510917)
a=m.M
e=i+l0
j=int32(*_u8(a,uint32(e)))
if j!=0{f=e
}else{f=0
}
g=base.B2i32(f==0)
}
return g
}
func Fn11182(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(b)+8)=0
c= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+20)=c
return 0
}
func Fn11198(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=d
b= *(*int32)(unsafe.Add(a,_consts[134]))
if b!=0{goto a
}
b:return
a:c=Fn37997(m,l0)
a=m.M
d=Fn13311(m,b,l0,c)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn11469(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn38025(m,l0,l1)
if a!=0{b=0
}else{b=l1
}
if b==0{return a
}
Fn11422(m)
c=m.ExcPending
if c!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn11483(m*base.Module,l0 int64){a:=m.M
var b,c int32
b=0
*(*uint8)(unsafe.Add(a,_consts[135]))=uint8(b)
c= *(*int32)(unsafe.Add(a,_consts[136]))
*_i64(a,uint32(c)+248)=l0
return
}
func Fn11513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,d,a,e int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=b
Fn11512(m,l0,l1,l2,l3,b)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn11549(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[137]))
c=Fn13602(m,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=c
return
}
func Fn11559(m*base.Module,l0 int32,l1 int64){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13303(m,d,l1,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11566(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13301(m,d,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11595(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=Fn11596(m,l0,0)
b=m.ExcPending
if b!=0{goto a
}
if l1!=0{goto c
}
b:return a
a:return 0
c:Fn13360(m,a,l1,0)
c=m.ExcPending
if c!=0{goto a
}
Fn13350(m,a)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn11597(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
a=Fn11596(m,l0,l2)
b=m.ExcPending
if b!=0{goto a
}
if l1!=0{goto c
}
b:return a
a:return 0
c:Fn13360(m,a,l1,0)
c=m.ExcPending
if c!=0{goto a
}
Fn13350(m,a)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn11610(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c=Fn37997(m,l0)
a=m.M
b=Fn13250(m,28088176,l0,c)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
e= *_i32(a,uint32(b)+48)
return e
}
func Fn11693(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d int32
c=int32(*(*uint16)(unsafe.Add(b,uint32(l0))))
if c!=516{a=16
}else{a=12
}
d= *(*int32)(unsafe.Add(b,uint32(a+l0)))
return d
}
func Fn11697(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[138]))
c= *(*int32)(unsafe.Add(a,_consts[139]))
d= *_i32(a,uint32(c)+92)
Fn11630(m,b,l0,d,l1)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn11700(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
}
func Fn11711(m*base.Module,l0 int32)int32{a:=m.M
var q,e,r,j,f,k,b,c,l,s,t,n,g,o,h,d int32
var u int32
var p,v,w,i,x int64
_,_=q,v
q=28088272
p= *_i64(a,uint32(l0)+8)
if p==0{goto d
}
i=p
e:e= *(*int32)(unsafe.Add(a,_consts[140]))
r= *(*int32)(unsafe.Add(a,_consts[141]))
j= *_i32(a,uint32(e+(r|base.I32_wrap_i64(i))<<2))
if j== -1{goto f
}
f=j+e
k= *_i32(a,uint32(f)+24)
if k==l0{h=f
goto b
}
b=f
c=k
g:x= *_i64(a,uint32(b)+16)
if x!=i{goto a
}
if c==0{goto a
}
l= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l0)+16)
if l!=s{goto a
}
t=Fn37983(m,c+20,l0+20,l)
a=m.M
if t==0{h=b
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
u= *_i32(a,uint32(d))
return u
d:v=Fn13772(m,l0)
a=m.M
w= *_i64(a,uint32(l0)+8)
i=w
goto e
f:d=0
goto c
h:d=0
goto c
i:return 0
}
func Fn11724(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[142])))
if e!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn11791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l2))=l0+48
b= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+204)
*_i32(a,uint32(l3))=c
return 0
}
func Fn11804(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn11448(m)
b=m.ExcPending
if b!=0{goto a
}
base.MemoryFill(m,a,int32(0),int32(216))
Fn13598(m,a,l0)
c=m.ExcPending
if c==0{return a
}
a:return 0
}
func Fn11812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l1)+4)
Fn11794(m,l0,l1,l2,l3,l4,int32(uint32(b&8388608)>>23),0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn11828(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=20
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l1)+16)
e=Fn13786(m,l0+b,c,9362338,2,l1+b,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn11843(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+80)
c= *_i32(a,uint32(b+int32(uint32(l1)>>2)&1073741820-12))
return c
}
func Fn11859(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=int32(*_u8(a,uint32(l0)+16))
if b!=6{goto b
}
d= *_i32(a,uint32(l0)+8)
e=int32(*_u16(a,uint32(l0)+2))
f=Fn11865(m,d,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return f
b:Fn13872(m,64,8937478,0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn12002(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b))
c=d-1
*_i32(a,uint32(b))=c
if c==0{goto a
}
b:return
a:Fn13596(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn12034(m*base.Module){a:=m.M
var b int64
var c int32
b= *(*int64)(unsafe.Add(a,_consts[143]))
if b!=0{m.Gophper.Set_timeout(m,int32(0))
a=m.M
}else{}
c=0
*(*uint8)(unsafe.Add(a,_consts[144]))=uint8(c)
return
}
func Fn12039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c int32
a=Fn12027(m,l0,l1,l2)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto c
}
b:return a
a:return 0
c:Fn12037(m,l0,l2)
c=m.ExcPending
if c!=0{goto a
}
goto b
goto b
}
func Fn12044(m*base.Module){b:=m.M
var c,a,d,e int32
c= *(*int32)(unsafe.Add(b,_consts[145]))
if c!=0{goto a
}
b:return
a:a=c
c:d= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn11415(m,a)
b=m.M
e=m.ExcPending
if e!=0{goto d
}
if d!=0{a=d
goto c
}
goto b
d:return
}
func Fn12055(m*base.Module,l0 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[146])))
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13878(m,8937275,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn12073(m*base.Module,l0 int64){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)))=l0
Fn13870(m,2,9011106,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn12075(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn13870(m,2,9595652,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn12130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=e
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
e=Fn13664(m,l0+b,c,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
return g+28
}
func Fn12175(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=e
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
e=Fn13662(m,l0+b,c,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
return g+28
}
func Fn12190(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=e
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
e=Fn13667(m,l0+b,c,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
return g+28
}
func Fn12439(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0+c)+8)
if d!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l0))
b=f
c:return b+28
a:b=l1
goto c
b:return 0
}
func Fn12571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12572(m,b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12574(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12572(m,b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12602(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12598(m,l0+b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
b=0
Fn12598(m,l0+c,b,b,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12623(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12619(m,l0+b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12625(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
b=0
Fn12619(m,l0+c,b,b,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12639(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12640(m,b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12642(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12640(m,b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12646(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+b)+8)=1
c= *_i32(a,uint32(l0))
return c+28
}
func Fn12667(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12668(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12670(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12575(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12671(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12577(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12672(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12578(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12675(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12668(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12600(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12678(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12580(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12603(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12680(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12581(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12605(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12583(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12683(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12584(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12684(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12585(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12685(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12586(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12686(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12587(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12665(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12690(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12588(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12609(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12691(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12589(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12610(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12590(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12611(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12693(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12591(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12612(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12694(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12592(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12613(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12593(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12614(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12703(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12700(m,l0+b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12715(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12716(m,b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12716(m,b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12719(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12716(m,l0+b,c,1,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12736(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=l1
b=0
Fn13876(m,b,8542591,b)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
d= *_i32(a,uint32(l0))
return d
}
func Fn12753(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12754(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e
}
func Fn12954(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=e
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
e=Fn13684(m,l0+b,c,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0))
return g+28
}
func Fn12963(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c int64
var d,b int32
c=int64(*_u32(a,uint32(l0)+28))
d= *_i32(a,uint32(l1)+12)
b=l0+d
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=c
return l1+28
}
func Fn12970(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+24)
if c<0{goto a
}
f=Fn12966(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn12967(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn12985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+16)
e=int32(*_u8(a,uint32(l0)+24))
if(d^base.B2i32(e!=8))&1!=0{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0)+28)
if uint32(c)<uint32(b){d=Fn12481(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
return l1+28
}
func Fn13134(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
var d int64
c= *_i32(a,uint32(l1)+4)
b=l0+c
d= *_i64(a,uint32(b))
*_i64(a,uint32(b))=d+1
return l1+28
}
func Fn13138(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
var d int64
c= *_i32(a,uint32(l1)+4)
b=l0+c
d= *_i64(a,uint32(b))
*_i64(a,uint32(b))=d-1
return l1+28
}
func Fn13195(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e)+72)
if f!=0{b=3
}else{b=2
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn13198(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
b=3
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+72)
if g==b{c=b
}else{c=2
}
*_i32(a,uint32(l1)+8)=c
return
}
func Fn13296(m*base.Module,l0 int32,l1 int64){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
d=Fn13297(m,l0,l1,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13298(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
d=Fn13284(m,l0,l1,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn13299(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
d=Fn13291(m,l0,l1,l2,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13349(m*base.Module,l0 int32)int32{var a,b int32
if l0&4!=0{a=8891405
}else{a=9037322
}
if l0&1!=0{b=9114399
}else{b=a
}
return b
}
func Fn13353(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+36)
c= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(c)+28)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(f)+4)
h= *_i32(a,uint32(l0)+8)
Fn13352(m,e,g,h)
a=m.M
i=m.ExcPending
if i!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn13430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var c,a int32
if l1==0{goto a
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+20)))
if c==0{return-1
}
a:if l1!=0{goto b
}
a=0
c: *(*int32)(unsafe.Add(b,uint32(l2+l3)))=a
return 0
b:a=l1+20
goto c
}
func Fn13432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b int32
if l1==0{goto a
}
b= *_i32(a,uint32(l1)+16)
if b==0{return-1
}
a: *_i32(a,uint32(l2+l3))=l1
return 0
}
func Fn13434(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+96))
if b!=0{goto a
}
b:return
a:Fn13803(m,l0+88)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+96)=0
goto b
}
return
}
func Fn13444(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn11440(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13598(m,a,l0)
b=m.M
e=m.ExcPending
if e==0{c=0
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(c)
*(*int32)(unsafe.Add(b,uint32(a)+48))=c
return a
}
a:return 0
}
func Fn13458(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+96))
if b!=0{goto a
}
b:Fn13803(m,l0+48)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn13803(m,l0+88)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+96)=0
goto b
}
c:return
}
func Fn13460(m*base.Module,l0 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0))
b=c-1
*_i32(a,uint32(l0))=b
if b==0{goto a
}
b:return
a:Fn13596(m,l0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn13472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[147]))
c= *(*int32)(unsafe.Add(a,_consts[148]))
d=Fn13533(m,l0,l1,l2,l3,b,c)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn13473(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[148]))
c= *(*int32)(unsafe.Add(a,_consts[147]))
d=Fn13533(m,l0,l1,l2,l3,b,c)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn13486(m*base.Module){a:=m.M
var d,b,e,f,c,g,h int32
_=d
d=28094044
b= *(*int32)(unsafe.Add(a,_consts[149]))
if b<=0{c=0
}else{e= *(*int32)(unsafe.Add(a,_consts[150]))
f= *(*int32)(unsafe.Add(a,_consts[151]))
c=e+f*(b-1)
}
g= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[152]))=g
h= *(*int32)(unsafe.Add(a,_consts[149]))
*(*int32)(unsafe.Add(a,_consts[149]))=h-1
return
}
func Fn13492(m*base.Module,l0 int32)int32{a:=m.M
var o,f,p,q,g,r,h,s,i,j,b,t,k,d,e,l int32
var u,n int32
var c,v,w int64
_=o
o=28089768
c=int64(*_u32(a,uint32(l0)+8))
f=0
p=int32(*(*uint8)(unsafe.Add(a,_consts[153])))
if p&4!=0{goto e
}
h= *(*int32)(unsafe.Add(a,_consts[154]))
s= *(*int32)(unsafe.Add(a,_consts[155]))
i= *_i32(a,uint32(h+(s|base.I32_wrap_i64(c))<<2))
if i== -1{d=f
goto a
}
j=i
f:b=j+h
w= *_i64(a,uint32(b)+16)
if w!=c{goto b
}
t= *_i32(a,uint32(b)+24)
if t!=0{goto b
}
e=b
c:l= *_i32(a,uint32(e))
u= *_i32(a,uint32(l)+44)
n=u-1
*_i32(a,uint32(l)+44)=n
return base.B2i32(n==0)
a:e=d
goto c
e:v=int64(*(*uint32)(unsafe.Add(a,_consts[156])))
if uint64(c)<uint64(v){goto g
}
h:e=0
goto c
g:q= *(*int32)(unsafe.Add(a,_consts[154]))
g=q+base.I32_wrap_i64(c)<<4
r=int32(*_u8(a,uint32(g)+8))
if r!=0{d=g
goto a
}
goto h
d:d=f
goto a
b:k= *_i32(a,uint32(b)+12)
if k!= -1{j=k
goto f
}
goto d
goto d
}
func Fn13496(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
var e int64
_=c
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=b&1073741823
e=int64(*_u32(a,uint32(l0)+8))
c=Fn13312(m,28089768,e)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn13509(m*base.Module){a:=m.M
var b int32
Fn13253(m,28089512,8,9882,0)
a=m.M
b=m.ExcPending
if b!=0{return
}
*(*int64)(unsafe.Add(a,_consts[157]))=0
return
}
func Fn13513(m*base.Module,l0 int32)int32{a:=m.M
var l,f,n,o,g,p,h,q,i,j,b,r,k,e,c,s int32
var t int32
var d,u,v int64
_=l
l=28094152
d=int64(*_i32(a,uint32(l0)+16))
f=0
n=int32(*(*uint8)(unsafe.Add(a,_consts[158])))
if n&4!=0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[159]))
q= *(*int32)(unsafe.Add(a,_consts[160]))
i= *_i32(a,uint32(h+(q|base.I32_wrap_i64(d))<<2))
if i== -1{e=f
goto a
}
j=i
e:b=j+h
v= *_i64(a,uint32(b)+16)
if v!=d{goto b
}
r= *_i32(a,uint32(b)+24)
if r!=0{goto b
}
c=b
c:if c==0{goto f
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+8)
return t
a:c=e
goto c
d:u=int64(*(*uint32)(unsafe.Add(a,_consts[161])))
if uint64(d)<uint64(u){goto g
}
h:c=0
goto c
g:o= *(*int32)(unsafe.Add(a,_consts[159]))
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
f:return 0
}
func Fn13515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
b=l3
*_u8(a,uint32(l0)+20)=uint8(b)
*_i32(a,uint32(l0)+16)=l2
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return
}
func Fn13521(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,e,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c!=0{goto a
}
b:return
a:a=c
c:m.T0[l1].(func(*base.Module,int32))(m,a+8)
b=m.M
e=m.ExcPending
if e!=0{goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)))
if d!=0{a=d
goto c
}
goto b
d:return
}
func Fn13525(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,a,c int32
if l1!=0{b=l1
}else{b=l0+24
}
a= *(*int32)(unsafe.Add(d,uint32(l0)))
*(*int32)(unsafe.Add(d,uint32(b)))=a
if a!=0{c=a+8
}else{c=0
}
return c
}
func Fn13526(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
*(*int32)(unsafe.Add(c,uint32(l0+24)))=a
if a!=0{b=a+8
}else{b=0
}
return b
}
func Fn13537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,g,b,c int32
if l4!=0{goto a
}
f=Fn11434(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
c:c=0
*_i32(a,uint32(l3))=c
*_i32(a,uint32(l2))=b
return c
a:d=Fn11413(m,0)
a=m.M
e=m.ExcPending
if e==0{b=d
goto c
}
b:return 0
}
func Fn13553(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0)+16)
d=int32(*_u8(a,uint32(b)+19))
if d&64!=0{e= *_i32(a,uint32(b)+24)
c=l0+e<<4+44
}else{c=0
}
return c
}
func Fn13573(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0==28090144{b=0
*(*int32)(unsafe.Add(a,_consts[162]))=b
*(*int32)(unsafe.Add(a,_consts[163]))=b
return
}
Fn11415(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn13583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn13582(m,l0,l1,l2,a+12)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn13589(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(c)+4)
d=int32(*_u8(a,uint32(b)+4))
if d&64==0{e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=e+1
}else{}
return b
}
func Fn13614(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
Fn13516(m,28094448,a+12)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn13615(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,d int32
c= *(*int32)(unsafe.Add(a,_consts[164]))
if c!=0{goto a
}
b:return
a:b=c
c:e= *_i32(a,uint32(b)+8)
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
d= *_i32(a,uint32(b))
if d!=0{b=d
goto c
}
goto b
d:return
}
func Fn13625(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+96)
Fn11415(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
*_i32(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+96)=b
Fn13626(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn13638(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var b,c,d int32
var e,f int64
b=int32(*_u8(a,uint32(l0)+8))
if b==4{c=0
*_u8(a,uint32(l1))=uint8(c)
e= *_i64(a,uint32(l0))
return e
}
f=Fn13639(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return f
}
func Fn13684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
b=Fn13685(m,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(b)
return 0
}
func Fn13706(m*base.Module){var a,b,c,d int32
_=c
a=Fn14212(m,0,9370347)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto c
}
b:return
a:return
c:c=Fn14212(m,0,9324597)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn13740(m*base.Module){a:=m.M
var c int32
var b int64
c=0
*(*uint8)(unsafe.Add(a,_consts[165]))=uint8(c)
b=0
*(*int64)(unsafe.Add(a,_consts[166]))=b
*(*int64)(unsafe.Add(a,_consts[167]))=b
return
}
func Fn13741(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto a
}
b:return
a:c=int32(*_u8(a,uint32(l0)+16))
if c==1{goto c
}
Fn11415(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto d
}
goto b
c:Fn38023(m,b)
a=m.M
return
d:return
}
func Fn13754(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b<=0{return 0
}
c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0))
return c+d*(b-1)
}
func Fn13757(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
b:return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+12)=0
goto b
}
return
}
func Fn13765(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
if l0==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[168]))
if l0==b{goto a
}
c=Fn37923(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn13768(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+30))
if b==1{goto a
}
Fn13770(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
return
a:Fn13517(m,28088620,l0,9938)
a=m.M
c=m.ExcPending
if c==0{*_i64(a,uint32(l0)+20)=0
return
}
b:return
}
func Fn13772(m*base.Module,l0 int32)int64{a:=m.M
var n,f,b,o,p,q,r,g,c,s,h,i,j,k,l,t int32
var u,v,F,G,H,I,J,K,L,N,e,w,d,O,x,P int64
var y,Q,z,R,A,S,B,T,C,U,D,E int64
n=l0+20
f= *_i32(a,uint32(l0)+16)
u=5381
if 8<=uint32(f){goto g
}
c=n
s=f
d=u
h:switch s-1{case 0:t=c
C=d
goto a
case 1:l=c
B=d
goto b
case 2:k=c
A=d
goto c
case 3:j=c
z=d
goto d
case 4:i=c
y=d
goto e
case 5:h=c
x=d
goto f
case 6:goto i
default:D=d
}
j:E=D|int64(-9223372036854775807-1)
*_i64(a,uint32(l0)+8)=E
return E
g:b=n
o=f
v=u
k:p=7
F=int64(*_i8(a,uint32(b+p)))
G=int64(*_i8(a,uint32(b+6)))
H=int64(*_i8(a,uint32(b+5)))
I=int64(*_i8(a,uint32(b+4)))
J=int64(*_i8(a,uint32(b+3)))
K=int64(*_i8(a,uint32(b+2)))
L=int64(*_i8(a,uint32(b+1)))
N=int64(*_i8(a,uint32(b)))
e=33
w=F+(G+(H+(I+(J+(K+(L+(N+v*e)*e)*e)*e)*e)*e)*e)*e
q=8
r=b+q
g=o-q
if uint32(p)<uint32(g){b=r
o=g
v=w
goto k
}
c=r
s=g
d=w
goto h
a:U=int64(*_i8(a,uint32(t)))
D=U+C*33
goto j
b:T=int64(*_i8(a,uint32(l)))
t=l+1
C=T+B*33
goto a
c:S=int64(*_i8(a,uint32(k)))
l=k+1
B=S+A*33
goto b
d:R=int64(*_i8(a,uint32(j)))
k=j+1
A=R+z*33
goto c
e:Q=int64(*_i8(a,uint32(i)))
j=i+1
z=Q+y*33
goto d
f:P=int64(*_i8(a,uint32(h)))
i=h+1
y=P+x*33
goto e
i:O=int64(*_i8(a,uint32(c)))
h=c+1
x=O+d*33
goto f
}
func Fn13778(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+4))
if c&128!=0{Fn38023(m,b)
a=m.M
return
}
Fn11415(m,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn13783(m*base.Module){a:=m.M
var b int32
b=3901
*(*int32)(unsafe.Add(a,_consts[169]))=b
*(*int32)(unsafe.Add(a,_consts[170]))=3900
*(*int32)(unsafe.Add(a,_consts[171]))=b
return
}
func Fn13810(m*base.Module){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[172]))
if b!=0{goto a
}
b:return
a:Fn11415(m,b)
a=m.M
c=m.ExcPending
if c==0{*(*int64)(unsafe.Add(a,_consts[172]))=0
goto b
}
return
}
func Fn13815(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 213<uint32(l0){return 0
}
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[173])))
return a
}
func Fn13837(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
a:Fn13817(m,c,b,1)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn13845(m*base.Module,l0 int32)int32{a:=m.M
var s,d,t,u,l,e,f,b,v,n,w,h,i,x,o,y int32
var j,k,z,p,g,q,c,r int32
s= *_i32(a,uint32(l0)+48)
d=s-56
t= *(*int32)(unsafe.Add(a,_consts[174]))
u= *_i32(a,uint32(l0)+80)
l=4
e=0
f= *_i32(a,uint32(d)+20)
b= *_i32(a,uint32(t+u*12+l))
v= *_i32(a,uint32(d)+8)
n=v&l
if n!=0{goto c
}
if uint32(f)<=uint32(b){c=e
goto a
}
y= *_i32(a,uint32(d)+16)
j=b
k=y+b<<5+8
d:z=int32(*_u8(a,uint32(k)))
if z!=0{g=j
goto b
}
p=j+1
if f!=p{j=p
k=k+32
goto d
}
c=e
a:r=c
e:return r
b:if uint32(f)<=uint32(g){c=e
goto a
}
q= *_i32(a,uint32(d)+16)
if n!=0{goto f
}
c=q+g<<5
goto a
c:if uint32(f)<=uint32(b){c=e
goto a
}
w= *_i32(a,uint32(d)+16)
h=b
i=w+b<<4+8
g:x=int32(*_u8(a,uint32(i)))
if x!=0{g=h
goto b
}
o=h+1
if f!=o{h=o
i=i+16
goto g
}
c=e
goto a
f:r=q+g<<4
goto e
}
func Fn13847(m*base.Module,l0 int32){a:=m.M
var x,d,y,z,p,q,b,e,A,r,B,g,h,C,s,D int32
var i,j,E,t,c,u,F,G,k,l,H,v,n,o,I,w int32
var f int32
x= *_i32(a,uint32(l0)+48)
d=x-56
y= *(*int32)(unsafe.Add(a,_consts[174]))
z= *_i32(a,uint32(l0)+80)
p=4
q=y+z*12+p
b= *_i32(a,uint32(d)+20)
e= *_i32(a,uint32(q))
A= *_i32(a,uint32(d)+8)
r=A&p
if r!=0{goto d
}
if uint32(b)<=uint32(e){goto a
}
D= *_i32(a,uint32(d)+16)
i=e
j=D+e<<5+8
e:E=int32(*_u8(a,uint32(j)))
if E!=0{c=i
goto c
}
t=i+1
if b!=t{i=t
j=j+32
goto e
}
a:return
c:if uint32(b)<=uint32(c){goto a
}
u=b-1
if r!=0{goto f
}
if c==u{f=b
goto b
}
G= *_i32(a,uint32(d)+16)
n=G+c<<5+40
o=c+1
g:I=int32(*_u8(a,uint32(n)))
if I==0{goto h
}
f=o
b: *_i32(a,uint32(q))=f
goto a
d:if uint32(b)<=uint32(e){goto a
}
B= *_i32(a,uint32(d)+16)
g=e
h=B+e<<4+8
i:C=int32(*_u8(a,uint32(h)))
if C!=0{c=g
goto c
}
s=g+1
if b!=s{g=s
h=h+16
goto i
}
goto a
j:k=F+c<<4+24
l=c+1
k:H=int32(*_u8(a,uint32(k)))
if H==0{goto l
}
f=l
goto b
f:if c==u{f=b
goto b
}
F= *_i32(a,uint32(d)+16)
goto j
l:v=l+1
if v!=b{k=k+16
l=v
goto k
}
f=b
goto b
h:w=o+1
if w!=b{n=n+32
o=w
goto g
}
f=b
goto b
}
func Fn13848(m*base.Module,l0 int32){a:=m.M
var n,c,o,p,j,d,b,q,r,e,f,s,k,t,g,h int32
var u,l,i int32
n= *_i32(a,uint32(l0)+48)
c=n-56
o= *(*int32)(unsafe.Add(a,_consts[174]))
p= *_i32(a,uint32(l0)+80)
j=4
d=o+p*12+j
b= *_i32(a,uint32(c)+20)
q=int32(*_u8(a,uint32(c)+8))
if q&j!=0{goto d
}
if b!=0{goto e
}
*_i32(a,uint32(d))=0
b:return
a: *_i32(a,uint32(d))=i
goto b
c:i=b
goto a
e:t= *_i32(a,uint32(c)+16)
g=0
h=t+8
f:u=int32(*_u8(a,uint32(h)))
if u!=0{i=g
goto a
}
l=g+1
if b!=l{g=l
h=h+32
goto f
}
goto c
g:r= *_i32(a,uint32(c)+16)
e=0
f=r+8
h:s=int32(*_u8(a,uint32(f)))
if s!=0{i=e
goto a
}
k=e+1
if b!=k{e=k
f=f+16
goto h
}
goto c
d:if b!=0{goto g
}
*_i32(a,uint32(d))=0
goto b
}
func Fn13859(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=e
b=0
*(*uint8)(unsafe.Add(a,_consts[175]))=uint8(b)
c= *(*int32)(unsafe.Add(a,_consts[176]))
if c==b{goto a
}
b:return
a:d= *(*int32)(unsafe.Add(a,_consts[177]))
e=Fn11970(m,d,l0,0)
a=m.M
f=m.ExcPending
if f==0{goto b
}
return
}
func Fn13863(m*base.Module,l0 int64,l1 int32){b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,_consts[178]))
if a!=0{goto a
}
b:return
a:m.T0[a].(func(*base.Module,int64,int32))(m,l0,l1)
b=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn13864(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a= *(*int32)(unsafe.Add(c,_consts[179]))
if a!=0{goto a
}
b=0
b:return b
a:d=m.T0[a].(func(*base.Module,int32)int32)(m,l0)
c=m.M
e=m.ExcPending
if e==0{b=d
goto b
}
return 0
}
func Fn13887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var b,a,d,g,h,i,w,j,k,l,n,o,e,p,q,r int32
var s,x,t,f,u,v int32
if l1!=0{goto c
}
v=30719
d: *(*int32)(unsafe.Add(c,_consts[180]))=v
return 0
c:b=l1+20
a:a=b+1
d=int32(*(*int8)(unsafe.Add(c,uint32(b))))
g=d&255
if g==32{b=a
goto a
}
if 4294967290<uint32(d-14){b=a
goto a
}
h=1
switch g-43{case 0:i=h
goto b
default:case 2:goto e
}
j=a-1
k=d
l=h
f:n=0
o=k-48
if uint32(o)<=9{goto g
}
f=n
h:if l!=0{goto i
}
u=f
j:v=u
goto d
b:w=int32(*(*int8)(unsafe.Add(c,uint32(a))))
j=a
k=w
l=i
goto f
e:i=0
goto b
g:e=j+1
p=o
q=n
k:r=10
s=q*r-p
x=int32(*(*int8)(unsafe.Add(c,uint32(e))))
t=x-48
if uint32(t)<uint32(r){e=e+1
p=t
q=s
goto k
}
f=s
goto h
i:u=0-f
goto j
}
func Fn13908(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *(*int32)(unsafe.Add(a,_consts[181]))
c=Fn37926(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c!= -1{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[104]))
if e==8{goto b
}
Fn10920(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:return
a:return
}
func Fn13933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=0
*(*uint16)(unsafe.Add(a,_consts[182]))=uint16(b)
Fn13406(m,23776080,l1,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return 0
}
func Fn13950(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=5{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[183])))
a=b
}else{a=8984268
}
return a
}
func Fn13955(m*base.Module,l0 int32){a:=m.M
switch l0-10{case 0,5: *(*int32)(unsafe.Add(a,_consts[184]))=1
default:}
return
}
func Fn13957(m*base.Module)int32{a:=m.M
var b,c,d,e int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[185])))
if b==0{c=Fn13954(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
return e
}
func Fn13969(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d=Fn13957(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if d!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
c: *(*int32)(unsafe.Add(a,_consts[184]))=1
goto d
}
func Fn13974(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+8)
Fn13313(m,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
e= *_i32(a,uint32(b)+8)
Fn38023(m,e)
a=m.M
Fn38023(m,b)
a=m.M
return
}
func Fn13976(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
if l0==0{goto a
}
b=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if b&1==0{goto a
}
c=Fn11074(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e=Fn13963(m,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{goto a
}
Fn10920(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
}
func Fn13998(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b= *(*int32)(unsafe.Add(a,_consts[188]))
if b<0{d=m.Gophper.Umask(m)
a=m.M
c=d
}else{c=b
}
*(*int32)(unsafe.Add(a,_consts[188]))=l0&511
return c
}
func Fn14003(m*base.Module)int32{c:=m.M
var a,b int32
a=0
b=m.Gophper.Process_id(m,int32(2),a,a)
c=m.M
if a<=b{return b
}
*(*int32)(unsafe.Add(c,_consts[104]))=0-b
return-1
}
func Fn14004(m*base.Module,l0 int32)int32{b:=m.M
var c,a int32
c=Fn14085(m)
b=m.M
if c!=l0{*(*int32)(unsafe.Add(b,_consts[104]))=63
a= -1
}else{a=0
}
return a
}
func Fn14005(m*base.Module,l0 int32)int32{b:=m.M
var c,a int32
c=Fn14086(m)
b=m.M
if c!=l0{*(*int32)(unsafe.Add(b,_consts[104]))=63
a= -1
}else{a=0
}
return a
}
func Fn14006(m*base.Module)int32{c:=m.M
var a,b int32
a=0
b=m.Gophper.Process_id(m,int32(5),a,a)
c=m.M
if a<=b{return b
}
*(*int32)(unsafe.Add(c,_consts[104]))=0-b
return-1
}
func Fn14052(m*base.Module,l0 int32){c:=m.M
var a,b int32
if l0!=0{a=l0
for{b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn38023(m,a)
c=m.M
if b!=0{a=b
continue
}
break
break
}
}else{}
return
}
func Fn14055(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
if l0!=0{a=l0
for{c= *(*int32)(unsafe.Add(b,uint32(a)+28))
d= *(*int32)(unsafe.Add(b,uint32(a)+24))
Fn38023(m,d)
b=m.M
Fn38023(m,a)
b=m.M
if c!=0{a=c
continue
}
break
break
}
}else{}
return
}
func Fn14057(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 4294967286<=uint32(l0){b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[189])))
a=b
}else{a=8646096
}
return a
}
func Fn14059(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-1
if uint32(a)<=3{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[189])))
b=c
}else{b=8646096
}
return b
}
func Fn14116(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
b=8
return int32(uint32((a^base.I32_rotr(a,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(a,b)
}
func Fn14128(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a int32
c=Fn14127(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *(*int32)(unsafe.Add(b,_consts[104]))
if c!=0{a=e
}else{a=0
}
return a
}
func Fn14131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
*(*int32)(unsafe.Add(a,_consts[190]))=9796
b=m.Gophper.Fiber_new(m,int32(10089),l0-l1,l0)
a=m.M
return b+1
}
func Fn14139(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0-12))
c=m.Gophper.Shm_read(m,b,base.I64_extend_i32_u(l1),l0+l1,l2)
a=m.M
if c!=0{base.Wasm_trap_unreachable()
for{}
}else{return
}
}
func Fn14140(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0-12))
c=m.Gophper.Shm_write(m,b,base.I64_extend_i32_u(l1),l0+l1,l2)
a=m.M
if c!=0{base.Wasm_trap_unreachable()
for{}
}else{return
}
}
func Fn14145(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=m.Gophper.Msg_get(m,l0,l1)
b=m.M
if 0<=a{return a
}
*(*int32)(unsafe.Add(b,_consts[104]))=0-a
return-1
}
func Fn14147(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
a=1
if uint32(l2)<=uint32(a){b=a
}else{b=l2
}
c=Fn38025(m,l0,b)
if c==0{Fn14149(m,9722665)
d=m.ExcPending
if d!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{return c
}
}
func Fn14148(m*base.Module,l0 int32)int32{var a,b,c,d int32
a=1
if uint32(l0)<=uint32(a){b=a
}else{b=l0
}
c=Fn38022(m,b)
if c==0{Fn14149(m,9722699)
d=m.ExcPending
if d!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{return c
}
}
func Fn14149(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_,_=c,e
b= *(*int32)(unsafe.Add(a,_consts[191]))
c=Fn37943(m,l0,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn37926(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn14160(m*base.Module,l0 int32){var a,b,c,d int32
a=Fn31610(m,l0,8)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto b
}
return
c:Fn14149(m,9722699)
d=m.ExcPending
if d!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b:if a== -2{goto c
}
Fn14151(m)
c=m.ExcPending
if c!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14164(m*base.Module,l0 int32)int32{a:=m.M
var i,b,c,d,j,e,f,g,h int32
i= *_i32(a,uint32(l0)+8)
if i!=1{b= *_i32(a,uint32(l0))
if b==0{g=0
}else{c=b-1
d=c*28
j= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(j+c<<2))
if e!=0{f=d-base.I32_clz(e)+32
}else{f=d
}
g=f
}
h=base.B2i32(g<65)
}else{h=0
}
return h
}
func Fn14166(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{return 0
}
a=1
e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if e==a{b= -1
}else{b=a
}
return b
}
func Fn14283(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,g,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
d=Fn14222(m,b,c)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if d!=0{e=d
}else{g=Fn37990(m,b,c)
a=m.M
e=g
}
return e
}
func Fn14362(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
b= *_i32(a,uint32(l0-8))
if l1!=b{*(*int32)(unsafe.Add(a,_consts[104]))=28
return-1
}
Fn38023(m,l0-24)
a=m.M
return 0
}
func Fn14363(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
if l1==0{goto a
}
if l2!=0{*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=l2
return
}
a:base.Wasm_trap_unreachable()
for{}
}
func Fn14364(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if a==0{goto a
}
if l1==0{goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==l1{goto b
}
b=0
c:return b
a:base.Wasm_trap_unreachable()
for{}
b:b=a
goto c
}
func Fn14365(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=1
if uint32(l1)<=uint32(a){b=a
}else{b=l1
}
*(*int32)(unsafe.Add(c,uint32(l0)+12))=b
*(*int32)(unsafe.Add(c,uint32(l0)+8))=l0
{m.ExcTag=uint32(int32(0))
m.ExcVals[0]=uint64(uint32(l0+8))
m.ExcPending=1
}
return
}
func Fn14377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,i,j,d,c int32
e= *_i32(a,uint32(l0)+52)
f=Fn37944(m,l1,1,l2,e)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
*_i32(a,uint32(l3))=f
b= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(b)+68)
if h<0{i= *_i32(a,uint32(b))
c=i
}else{j=Fn37920(m,b)
a=m.M
d= *_i32(a,uint32(b))
if j==0{c=d
}else{Fn37921(m,b)
a=m.M
c=d
}
}
return base.B2i32(int32(uint32(c)>>5)&1==0)
}
func Fn14433(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=27832196
return
}
func Fn14438(m*base.Module,l0 int32)int32{d:=m.M
var a,e,c,f,b int32
a=0
if l0==a{b=a
}else{e=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if e==0{b=a
}else{c=1
f=Fn37997(m,l0+c)
d=m.M
b=f+c
}
}
return b
}
func Fn14449(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
_=b
b=Fn37964(m,l0,2047,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return
}
d=0
*_u8(a,uint32(l0+2047))=uint8(d)
return
}
func Fn14460(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,i,d,c,e int32
f= *_i32(a,uint32(l0)+12)
if f!=0{e=0
}else{b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b)+68)
if g<0{h= *_i32(a,uint32(b))
c=h
}else{i=Fn37920(m,b)
a=m.M
d= *_i32(a,uint32(b))
if i==0{c=d
}else{Fn37921(m,b)
a=m.M
c=d
}
}
e=base.B2i32(int32(uint32(c)>>4)&1!=0)
}
return e
}
func Fn14580(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if l0==0{return 0
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+44))
if a==5{return 1
}
return base.B2i32(a==7)
}
func Fn14581(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+28))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+16))
b=base.B2i32(e&l1!=0)
}
}
return b
}
func Fn14582(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+28))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+16))
b=int32(uint32(e)>>4)&1
}
}
return b
}
func Fn14583(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+28))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+16))
b=e&1
}
}
return b
}
func Fn14607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l4
Fn14608(m,l0,l1,l2,l3,l4)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn14611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l2
Fn14607(m,l0,0,l1,l3,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn14615(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l2
Fn14607(m,l0,0,l1,599,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn14624(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+uint32(_consts[192]))
*_i32(a,uint32(l0)+uint32(_consts[192]))=b| -2147483648
c=Fn14780(m,l0,l2,l3,l4,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn14627(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
if l1==0{return 0
}
b= *_i32(a,uint32(l1)+20)
c=Fn14628(m,l0,l0+1644,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn14632(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d int32
a=Fn14628(m,l0,l0+1644,l1)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a==0{return 0
}
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
return base.B2i32(d==10177)
}
func Fn14634(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d int32
a=Fn14628(m,l0,l0+1644,l1)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a==0{return 0
}
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
return base.B2i32(d==10178)
}
func Fn14645(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l2==0{goto a
}
b= *_i32(a,uint32(l2)+24)
if b==0{goto a
}
Fn14633(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
a:return
b:return
}
func Fn14653(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[193])))
if c!=0{a=24026496
}else{a=24026472
}
Fn14654(m,l0,l1,l2,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn14670(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l2!=0{goto a
}
b:Fn14611(m,l0,l1,l2,598)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
d:return
a:b= *_i32(a,uint32(l2)+24)
if b!=0{goto d
}
goto b
c:return
}
func Fn14706(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
a=int32(uint32(b)>>3)&1
}else{a=0
}
return a
}
func Fn14707(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
a=int32(uint32(b)>>4)&1
}else{a=0
}
return a
}
func Fn14708(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
a=b&1
}else{a=0
}
return a
}
func Fn14709(m*base.Module,l0 int32)int32{var a int32
a=l0-9
return base.B2i32(uint32(a)<24)&int32(base.Ui32(int32(8388619))>>(uint(a)%32))|base.B2i32(l0==13)
}
func Fn14712(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
a=int32(uint32(b)>>6)&1
}else{a=0
}
return a
}
func Fn14713(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 127<uint32(l0){a=l0
}else{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
if b&64==0{a=l0
}else{a=l0+32
}
}
return a
}
func Fn14714(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 127<uint32(l0){a=l0
}else{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[194])))
if b&32==0{a=l0
}else{a=l0-32
}
}
return a
}
func Fn14753(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c int32
if l0==0{return 0
}
if l1==13{a=14
}else{a=l1
}
b=Fn14597(m,l0,a,l2)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn14770(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=b+1
c= *_i32(a,uint32(l0)+4)
d=int32(*_u8(a,uint32(b+c)))
return d
}
func Fn14804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{var a int32
a=Fn14805(m,l0,l1,l2,l3,l4,l5,0,l6,l7,l8,l9,l10)
return a
}
func Fn14807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{var a int32
a=Fn14805(m,l0,l1,l2,l3,l4,l5,1,l6,l7,l8,l9,l10)
return a
}
func Fn14937(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==1{d= *(*int32)(unsafe.Add(b,uint32(l0)+12))
e=base.I32_div_u_s(l1,d)
a=e
}else{a=0
}
return a
}
func Fn15020(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if uint32(l0-3)<4294967287{a=9
}else{a=2-l0
}
b= *(*int32)(unsafe.Add(c,uint32(a<<2)+uint32(_consts[195])))
return b
}
func Fn15039(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
_=e
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
d= *(*int32)(unsafe.Add(a,_consts[191]))
e=Fn38011(m,d,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn15077(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if d&3!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
b=e
}
}
return b
}
func Fn15078(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if d&3!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=e+f
}
}
return b
}
func Fn15080(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if d&3!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=e
}
}
return b
}
func Fn15081(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if d&3!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=e-f
}
}
return b
}
func Fn15082(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,a int32
b= -1
if l0==0{a=b
}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+20)))
if d&3!=0{a=b
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
a=base.B2i32(e==0)
}
}
return a
}
func Fn15101(m*base.Module,l0 int32,l1 int32)int32{return l0^l1+l1<<5+int32(uint32(l1)>>26)&31| -2147483648
}
func Fn15102(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,f,c int32
a=0
b=Fn15103(m,l0,a,l1,l2,1)
d=m.M
e=m.ExcPending
if e!=0{return 0
}
if b!=0{f= *(*int32)(unsafe.Add(d,uint32(b)+4))
c=f
}else{c=a
}
return c
}
func Fn15104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
var d int64
b=Fn15103(m,l1,0,l2,l3,1)
a=m.M
c=m.ExcPending
if c!=0{return
}
if b==0{*_i64(a,uint32(l0))=0
return
}
d= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=d
return
}
func Fn15105(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,f,c int32
a=0
b=Fn15103(m,l0,a,l1,l2,a)
d=m.M
e=m.ExcPending
if e!=0{return 0
}
if b!=0{f= *(*int32)(unsafe.Add(d,uint32(b)+4))
c=f
}else{c=a
}
return c
}
func Fn15106(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d int32
a=Fn15103(m,l0,l1,l2,-1,1)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a==0{return 0
}
d= *(*int32)(unsafe.Add(b,uint32(a)+4))
return d
}
func Fn15144(m*base.Module,l0 int32){b:=m.M
var a int32
*(*int32)(unsafe.Add(b,_consts[196]))=0
if l0!=0{a=l0
}else{a=10313
}
*(*int32)(unsafe.Add(b,_consts[197]))=a
return
}
func Fn15153(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn15157(m,l0,8852330,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15154(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn15157(m,l0,8644516,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15155(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn15157(m,l0,8852560,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15156(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn15157(m,l0,8649546,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15164(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=Fn15163(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+12)=l1
if l1==0{}else{d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+1
}
}else{}
return b
}
func Fn15172(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,e,c,d int32
a=0
b=Fn15168(m,l0,l1,a,a,l2,a,a)
e=m.ExcPending
if e!=0{return 0
}
if b!=1{c=b
}else{c=0
}
if b!=0{d=c
}else{d= -1
}
return d
}
func Fn15173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,e,c,d int32
a=0
b=Fn15168(m,l0,l1,l2,a,l3,a,a)
e=m.ExcPending
if e!=0{return 0
}
if b!=1{c=b
}else{c=0
}
if b!=0{d=c
}else{d= -1
}
return d
}
func Fn15174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var b,a,e,c,d int32
b=0
a=Fn15168(m,l0,l1,l2,l3,l4,b,b)
e=m.ExcPending
if e!=0{return 0
}
if a!=1{c=a
}else{c=0
}
if a!=0{d=c
}else{d= -1
}
return d
}
func Fn15175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,d,c int32
a=0
b=Fn15168(m,l0,l1,a,a,l2,l3,1)
d=m.ExcPending
if d!=0{return 0
}
if b!=1{c=b
}else{c=0
}
return c
}
func Fn15176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,c,b int32
a=Fn15168(m,l0,l1,l2,0,l3,l4,1)
c=m.ExcPending
if c!=0{return 0
}
if a!=1{b=a
}else{b=0
}
return b
}
func Fn15277(m*base.Module,l0 int32)int32{d:=m.M
var e,b,c,a int32
if l0==0{return 1
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+396))
b= *(*int32)(unsafe.Add(d,uint32(l0)+388))
if e!=3{a=0
}else{c=1
if uint32(b-c)<2{a=c
}else{if uint32(b-115)<2{a=c
}else{a=base.B2i32(uint32(b-1500)<100)
}
}
}
return a
}
func Fn15293(m*base.Module,l0 int32,l1 int32)int32{var a,c,d,b int32
a=0
if l0==a{b=a
goto a
}
if l1==0{b=a
goto a
}
c=Fn15294(m,l0,l1,0,1)
d=m.ExcPending
if d!=0{goto b
}
if c==0{b=a
goto a
}
b=c
a:return b
b:return 0
}
func Fn15309(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
b=28160008
c= *(*int32)(unsafe.Add(a,_consts[198]))
*(*int32)(unsafe.Add(a,_consts[198]))=l0
return c
}
func Fn15310(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
b=28160012
c= *(*int32)(unsafe.Add(a,_consts[199]))
*(*int32)(unsafe.Add(a,_consts[199]))=l0
return c
}
func Fn15312(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+36))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+4))
b=e
}
}
return b
}
func Fn15313(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+36))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+28))
b=e
}
}
return b
}
func Fn15314(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+36))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+32))
b=e
}
}
return b
}
func Fn15315(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+40))
b=base.B2i32(e==1)
}
}
return b
}
func Fn15316(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+44))
b=base.B2i32(e!=0)
}
}
return b
}
func Fn15317(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+48))
b=base.B2i32(e!=0)
}
}
return b
}
func Fn15355(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a int32
if l0==0{}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=1
if uint32(a)<uint32(c-a){}else{*(*int32)(unsafe.Add(b,uint32(l0)+36))=l1
}
}
return
}
func Fn15376(m*base.Module,l0 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)+24))
Fn15363(m,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn15400(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if d==18{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+16))
b=e
}
}
return b
}
func Fn15432(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15431(m,l0,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15470(m*base.Module,l0 int32)int32{b:=m.M
var f,g,e,h,i,j,o,a,k,c,l,p,n,d,q,r int32
var s,t int32
if l0==0{goto d
}
f=9439340
g=0
if l0==g{goto b
}
e=Fn37997(m,f)
b=m.M
if e<=0{goto e
}
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if h==0{goto b
}
i=0
if i<e{goto f
}
j=i
g:o=int32(*(*uint8)(unsafe.Add(b,_consts[200])))
a=l0
k=h
h:if k&255!=o{goto c
}
if a==f{goto i
}
c=0
j:l=int32(*(*uint8)(unsafe.Add(b,uint32(a+c))))
p=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[200]))))
if l!=p{goto c
}
if c==j-1{goto k
}
if l!=0{c=c+1
goto j
}
d=a
a:if d!=0{goto l
}
s=Fn15578(m,l0)
b=m.M
t=m.ExcPending
if t!=0{goto m
}
return s
d:return 0
b:d=g
goto a
e:d=l0
goto a
f:j=e
goto g
c:n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if n!=0{a=a+1
k=n
goto h
}
goto b
i:d=a
goto a
k:d=a
goto a
l:q=Fn15466(m,l0,9582413)
b=m.M
r=m.ExcPending
if r==0{return q
}
m:return 0
}
func Fn15508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,c,i,e,j,k,h,l,n,o,p,d,g int32
f=0
if l0==f{g=f
}else{b= *_i32(a,uint32(l0)+44)
if b==0{g=f
}else{c=0
i=m.G0
e=i-16
m.G0=e
if b==c{d=c
}else{if l2==0{d=c
}else{j= *_i32(a,uint32(b)+4)
if j==0{d=c
}else{k= *_i32(a,uint32(b)+16)
h=0
l=Fn15169(m,k,l2,l3,l1,h)
a=m.M
n=Fn15170(m,b,l2,l3,l1,l,e+12)
a=m.M
o= *_i32(a,uint32(e)+12)
if o==h{d=c
}else{p= *_i32(a,uint32(n)+16)
d=p
}
}
}
}
m.G0=e+16
g=d
}
}
return g
}
func Fn15516(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,d,P,e,Q,u,v,w,x,h,y,z,A,i,B int32
var C,D,E,f,j,F,k,G,H,I,l,J,K,n,o,p int32
var L,N,q,r,s,O,R,S,T,c,t int32
g=0
if l0==g{t=g
}else{b= *_i32(a,uint32(l0)+40)
if b==0{t=g
}else{d=0
P=m.G0
e=P-16
m.G0=e
if b==d{c=d
}else{if l1==0{c=d
}else{Q= *_i32(a,uint32(b)+4)
if Q==0{c=d
}else{u= *_i32(a,uint32(b)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l1)))
if x!=0{h=l1+1
y=x
z=v
A=w
for{i=(A+y&255)*9
B=base.I32_rotl(i+z,int32(7))*5
C=int32(*_u8(a,uint32(h)))
if C!=0{h=h+1
y=C
z=B
A=i
continue
}
break
break
}
D=B
E=i
}else{D=v
E=w
}
f=E*9
j=base.I32_rotl(D+f,int32(7))*5
if l2==0{n=j
o=f
}else{F=int32(*_u8(a,uint32(l2)))
if F==0{n=j
o=f
}else{k=l2+1
G=F
H=j
I=f
for{l=(I+G&255)*9
J=base.I32_rotl(l+H,int32(7))*5
K=int32(*_u8(a,uint32(k)))
if K!=0{k=k+1
G=K
H=J
I=l
continue
}
break
break
}
n=J
o=l
}
}
p=0
L=o*9
N=5
q=base.I32_rotl(n+L,int32(7))*N
r=q^L+base.I32_rotl(q,int32(14))
s=r^q+base.I32_rotl(r,int32(26))
O=s^r+base.I32_rotl(s,N)
R=Fn15170(m,b,l1,l2,p,O^s+base.I32_rotl(O,int32(24)),e+12)
a=m.M
S= *_i32(a,uint32(e)+12)
if S==p{c=p
}else{T= *_i32(a,uint32(R)+16)
c=T
}
}
}
}
m.G0=e+16
t=c
}
}
return t
}
func Fn15518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,e,c,t,u,v,w,x,y,g,z,A,h,B,C,i int32
var D,E,F,G,j,k,l,n,H,I,o,J,K,L,b,N int32
var p,O,R,S,T,U,V,W,P,q,r,Q,X,d,s int32
f=0
if l0==f{s=f
goto d
}
e= *_i32(a,uint32(l0)+36)
if e==0{s=f
goto d
}
c=0
if e==c{d=c
goto a
}
if l1==0{d=c
goto a
}
t= *_i32(a,uint32(e)+4)
if t==0{d=c
goto a
}
u= *_i32(a,uint32(e)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l1)))
if x!=0{goto f
}
i=w
D=v
g:E= *_i32(a,uint32(e))
F=i*81
G=7
j=5
k=base.I32_rotl(F+base.I32_rotl(D+i*9,G)*j,G)*j
l=k^F+base.I32_rotl(k,int32(14))
n=l^k+base.I32_rotl(l,int32(26))
H=n^l+base.I32_rotl(n,j)
I=H^n+base.I32_rotl(H,int32(24))
o=t-1
J=I&o
K=E+J*20
L= *_i32(a,uint32(K))
if L==0{d=c
goto a
}
b=K
N=L
p=0
h:if N!=I|-2147483648{goto b
}
O= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(e)+12)
if R==0{goto c
}
if l1!=O{goto c
}
S= *_i32(a,uint32(b)+8)
if S!=0{goto c
}
T= *_i32(a,uint32(b)+12)
if T==0{goto e
}
c:U=Fn37990(m,O,l1)
a=m.M
if U!=0{goto b
}
V= *_i32(a,uint32(b)+8)
if V!=0{goto b
}
W= *_i32(a,uint32(b)+12)
if W==0{goto e
}
b:P=p+(J+1)
if P&o!=0{goto i
}
q=E
j:r= *_i32(a,uint32(q))
if r==0{d=c
goto a
}
Q=p+1
if uint32(Q)<=uint32((P-r)&o){b=q
N=r
p=Q
goto h
}
d=c
a:s=d
d:return s
f:y=x
g=l1+1
z=w
A=v
k:h=(z+y&255)*9
B=base.I32_rotl(h+A,int32(7))*5
C=int32(*_u8(a,uint32(g)))
if C!=0{y=C
g=g+1
z=h
A=B
goto k
}
i=h
D=B
goto g
l:X= *_i32(a,uint32(b)+16)
d=X
goto a
e:goto l
i:q=b+20
goto j
}
func Fn15520(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+40)
if b==2{c= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=c+1
}else{}
return
}
func Fn15540(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-2
if uint32(a)<=73{c=int32(*(*uint16)(unsafe.Add(d,uint32(a<<1)+uint32(_consts[201]))))
b=c
}else{b=1500
}
return b
}
func Fn15541(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,c int32
if l0==0{return-1
}
d=Fn37926(m,l0)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if d==0{return 0
}
f= *(*int32)(unsafe.Add(a,_consts[104]))
b=f-2
if uint32(b)<=73{g=int32(*_u16(a,uint32(b<<1)+uint32(_consts[201])))
c=g
}else{c=1500
}
return c
}
func Fn15568(m*base.Module,l0 int32){b:=m.M
var a int32
if l0!=10382{a=l0
}else{a=0
}
*(*int32)(unsafe.Add(b,_consts[202]))=a
return
}
func Fn15588(m*base.Module,l0 int32)int32{var a,b,c int32
if l0==0{return 0
}
a=Fn37997(m,l0)
b=0
if b<a{c=a
}else{c=b
}
return c
}
func Fn15618(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
Fn15161(m,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn15628(m*base.Module,l0 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn15617(m,a,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn15632(m*base.Module,l0 int32)int32{var a,b int32
if l0==0{return 0
}
a=Fn37970(m,l0,24060368,100,40,10392)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,h,c int32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
b=Fn37990(m,d,e)
a=m.M
if b!=0{c=b
}else{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+4)
h=Fn37990(m,f,g)
a=m.M
c=h
}
return c
}
func Fn15667(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
if l1==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
e=Fn15668(m,l0,l1,d)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn15680(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if c==0{a=b
goto a
}
e=Fn15551(m,c)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn15779(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,g,h,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if d!=0{b=a
goto a
}
Fn15749(m,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if f!=0{b=a
goto a
}
g=Fn15750(m,l0)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn15800(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var h,d,e,i,o,j,a,k,f,g,l,p,n,b int32
if l1==0{goto c
}
h=8850815
if l1==h{goto d
}
if l1==0{goto e
}
d=l1
e=h
f:i=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
o=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
if i!=o{goto g
}
j=1
if i!=0{d=d+j
e=e+j
goto f
}
a=1
a:if a!=0{goto h
}
k=8763907
if l1==k{goto i
}
if l1==0{goto j
}
f=l1
g=k
k:l=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if l!=p{goto l
}
n=1
if l!=0{f=f+n
g=g+n
goto k
}
b=1
b:return base.B2i32(b!=0)
c:return-1
d:a=1
goto a
e:a=0
goto a
g:a=0
goto a
h:return 1
i:b=1
goto b
j:b=0
goto b
l:b=0
goto b
}
func Fn15801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var h,d,e,i,o,j,a,k,f,g,l,p,n,b int32
if l2==0{goto c
}
h=8850815
if l1==h{goto d
}
if l1==0{goto e
}
d=l1
e=h
f:i=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
o=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
if i!=o{goto g
}
j=1
if i!=0{d=d+j
e=e+j
goto f
}
a=1
a:if a!=0{goto h
}
k=8763907
if l1==k{goto i
}
if l1==0{goto j
}
f=l1
g=k
k:l=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if l!=p{goto l
}
n=1
if l!=0{f=f+n
g=g+n
goto k
}
b=1
b:return base.B2i32(b!=0)
c:return-1
d:a=1
goto a
e:a=0
goto a
g:a=0
goto a
h:return 1
i:b=1
goto b
j:b=0
goto b
l:b=0
goto b
}
func Fn15991(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+52)
b= *_i32(a,uint32(c)+76)
if b!=0{goto a
}
b:return
a:Fn15180(m,b,10456,l1)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn16053(m*base.Module){a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[203])))
if b!=0{goto a
}
b:return
a:Fn16051(m)
a=m.M
c=m.ExcPending
if c==0{d=0
*(*uint8)(unsafe.Add(a,_consts[203]))=uint8(d)
goto b
}
return
}
func Fn16132(m*base.Module,l0 float64)int32{var a,b int32
if base.F64_gt(l0,float64(0))!=0{a=1
}else{a= -1
}
if base.F64_eq(base.F64_abs(l0),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{b=a
}else{b=0
}
return b
}
func Fn16194(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{if l1!=0{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+12))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+4))
b=e
}
}
}
return b
}
func Fn16206(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
c= *_i32(a,uint32(b))
d=Fn16207(m,l0,c)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
Fn16145(m,l0,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return
b:return
}
func Fn16309(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a!=0{c= *(*int32)(unsafe.Add(b,uint32(a)+12))
*(*int32)(unsafe.Add(b,uint32(l0)))=c
}else{}
return a
}
func Fn16311(m*base.Module,l0 int32)int32{d:=m.M
var a,b,e,c int32
a=0
if l0==a{c=a
}else{b= *(*int32)(unsafe.Add(d,uint32(l0)))
if b==0{c=a
}else{e= *(*int32)(unsafe.Add(d,uint32(b)+12))
*(*int32)(unsafe.Add(d,uint32(l0)))=e
c=b
}
}
return c
}
func Fn16313(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+664)
c= *_i32(a,uint32(l0)+660)
Fn18831(m,b,c,9133198,20)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i64(a,uint32(l0)+660)=0
return
}
func Fn16315(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=c
b= *_i32(a,uint32(l0)+292)
c=Fn17198(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0)+292)=0
e= *_i32(a,uint32(l0)+296)
Fn17985(m,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+296)=0
return
}
a:return
}
func Fn16371(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
d=m.T0[l1].(func(*base.Module,int32)int32)(m,l0)
e=m.ExcPending
if e!=0{return 0
}
f=m.G0
m.G0=f+32
return d
}
}
func Fn16373(m*base.Module,l0 int32,l1 int32){var a,b,c,d,e int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
m.T0[l1].(func(*base.Module,int32))(m,l0)
d=m.ExcPending
if d!=0{return
}
e=m.G0
m.G0=e+32
return
}
}
func Fn16384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=0
c= *_i32(a,uint32(l0)+216)
d= *_i32(a,uint32(c)+84)
e= *_i32(a,uint32(c)+76)
f=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,b,l0,l1,l2,b,l3,d)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn16390(m*base.Module)int32{c:=m.M
var a,d,e,b int32
a=Fn18739(m,0,21)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{e= *(*int32)(unsafe.Add(c,uint32(a)))
b=e
}else{b=0
}
return b
}
func Fn16391(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
a=l1&255
if uint32(a)<=14{c= *(*int32)(unsafe.Add(d,uint32(l0+a<<2)+840))
b=c
}else{b=0
}
return b
}
func Fn16406(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=int32(*_u8(a,uint32(l0)+52))
if uint32(b)<=14{goto a
}
c=0
b:return c
a:d= *_i32(a,uint32(b<<3)+uint32(_consts[204]))
e=Fn19057(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g=Fn18477(m,e)
a=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
c:return 0
}
func Fn16411(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9131380,60)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9131380,61)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn16439(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+40))
b=e
}
}
return b
}
func Fn16444(m*base.Module,l0 int32)int32{c:=m.M
var a,e,d,f,b int32
a=0
if l0==a{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
if e!=0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+1896))
if d==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(d)+676))
b=f
}
}
}
return b
}
func Fn16458(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+2232))
b=e
}
}
return b
}
func Fn16464(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+12)
e= *_i32(a,uint32(l1))
c= *_i32(a,uint32(e)+12)
return base.B2i32(uint32(c)<uint32(b))-base.B2i32(uint32(b)<uint32(c))
}
func Fn16476(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+36))
b=e
}
}
return b
}
func Fn16480(m*base.Module)int32{var b,c,a,d int32
Fn17928(m)
b=m.ExcPending
if b!=0{goto a
}
Fn17929(m,9133944,5250,8720477)
c=m.ExcPending
if c!=0{goto a
}
a=0
Fn17930(m,20,786689,a,a)
d=m.ExcPending
if d==0{return 0
}
a:return 0
}
func Fn16486(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+72))
b=e
}
}
return b
}
func Fn16487(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+2036))
b=e
}
}
return b
}
func Fn16490(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+1992))
b=e
}
}
return b
}
func Fn16498(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+952))
b=e
}
}
return b
}
func Fn16499(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+1784))
f= *(*int32)(unsafe.Add(c,uint32(e)+80))
b=f
}
}
return b
}
func Fn16500(m*base.Module,l0 int32)int64{c:=m.M
var b,d,a int64
var e int32
b=0
if l0==0{a=b
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
if e!=0{a=b
}else{d= *(*int64)(unsafe.Add(c,uint32(l0)+2008))
a=d
}
}
return a
}
func Fn16506(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[205])))
b=e
}
}
return b
}
func Fn16518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+52)=9
*_i32(a,uint32(l0)+48)=24117328
b=Fn17613(m,l1,44,1,10609,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn16552(m*base.Module,l0 int32){a:=m.M
var b,e,c,d int64
b= *_i64(a,uint32(l0)+696)
e= *_i64(a,uint32(l0)+688)
c=b+e
if uint64(c)<uint64(b){d= -1
}else{d=c
}
*_i64(a,uint32(l0)+704)=d
return
}
func Fn16553(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+1896))
b=e
}
}
return b
}
func Fn16568(m*base.Module,l0 int32)int32{c:=m.M
var a,b int64
if l0==0{return 0
}
a= *(*int64)(unsafe.Add(c,uint32(l0)+688))
b=base.I64_div_u_s(a,int64(1000000000))
return base.I32_wrap_i64(b)
}
func Fn16573(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+664)
if b!=0{return 0
}
c= *_i32(a,uint32(l0)+584)
if c!=0{return 1
}
d= *_i32(a,uint32(l0)+744)
return base.B2i32(d!=0)
}
func Fn16574(m*base.Module,l0 int32,l1 int32){a:=m.M
if l0==0{return
}
*_i64(a,uint32(l0)+48)=base.I64_extend_i32_s(l1)*1000000000
return
}
func Fn16577(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn19121(m,10648,9209507,l0,l1,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn16584(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=121{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[206])))
a=b
}else{a= -1
}
return a
}
func Fn16586(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+2188)
Fn18829(m,c,9134275,124)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
Fn16323(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn16618(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2009)))
if d&64!=0{goto a
}
a=0
e=Fn16383(m,l0,10,a,a,a)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
c:return b
a:b=0
goto c
b:return 0
}
func Fn16625(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn18459(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn16656(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9134275,5032)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn16645(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l0)+4)
e=Fn16340(m,l0)
a=m.M
b=e&255
if uint32(b)<=14{f= *_i32(a,uint32(d+b<<2)+840)
c=f
}else{c=0
}
g=Fn16644(m,l0,c,l0+1016,l1,l2,l0+1080)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn16654(m*base.Module,l0 int32)int32{d:=m.M
var c,a,b int32
switch l0-109{case 0,7:b=l0
default:if uint32(l0)<=121{c= *(*int32)(unsafe.Add(d,uint32(l0<<2)+uint32(_consts[206])))
a=c
}else{a= -1
}
b=a
}
return b
}
func Fn16683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b,c,d int32
a=Fn16723(m,l0,l1,l2,l3,l4)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn16736(m,l0)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return 0
}
func Fn16697(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+2604))
if d!=0{goto b
}
a:b=23
c:return b
b:a=21
e=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
if e==a{b=a
goto c
}
goto a
goto a
}
func Fn16712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
if l1==0{goto a
}
b= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l1)+52)=b+1
if!(0<b){return 0
}
a:c= *_i32(a,uint32(l0)+40)
Fn17223(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+40)=l1
return 1
}
return 0
}
func Fn16732(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+2680)=l1
if 2<=uint32(l1){*_i32(a,uint32(l0)+2464)=1
}else{}
return
}
func Fn16744(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if a!=65536{goto b
}
a: *(*int32)(unsafe.Add(c,uint32(l0)+12))=l1
b=1
c:return b
b:if l1!=a{b=0
goto c
}
goto a
goto a
}
func Fn16747(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if a!=131071{goto b
}
a: *(*int32)(unsafe.Add(c,uint32(l0)+12))=l1
b=1
c:return b
b:if l1!=a{b=0
goto c
}
goto a
goto a
}
func Fn16759(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+2656)
Fn18829(m,b,9123030,1489)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+2656)=0
return 1
}
func Fn16760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+2152)
Fn18829(m,b,9123030,1498)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i64(a,uint32(l0)+2148)=0
return 1
}
func Fn16769(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+224))
if a&512!=0{*(*int32)(unsafe.Add(b,uint32(l0)+224))=a&-4609|4096
}else{}
return 1
}
func Fn16771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+728)
Fn18829(m,c,9123030,1479)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b=0
*_i32(a,uint32(l0)+736)=b
*_i32(a,uint32(l0)+728)=b
return 1
}
func Fn16775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+724)
Fn18829(m,c,9123030,1468)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b=0
*_i32(a,uint32(l0)+732)=b
*_i32(a,uint32(l0)+724)=b
return 1
}
func Fn16784(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+656)
Fn19451(m,b,10555)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+656)=0
return 1
}
func Fn16854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+464)
if b!=0{goto b
}
a: *_i32(a,uint32(l0)+904)=1
c:return 1
b:c= *_i32(a,uint32(l0)+596)
if c!=0{goto c
}
goto a
goto a
}
func Fn16891(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+116))
b=e
}
}
return b
}
func Fn16892(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+128))
b=e
}
}
return b
}
func Fn16893(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+128))
if e!=0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+116))
b=base.B2i32(f==1)
}
}
}
return b
}
func Fn16894(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+116))
if e!=0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+96))
b=base.B2i32(f==0)
}
}
}
return b
}
func Fn16904(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{a=b
goto a
}
e=Fn16905(m,l0,0)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn16906(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{a=b
goto a
}
e=Fn16905(m,l0,1)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn16959(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2010)))
if d&2!=0{goto a
}
a=0
e=Fn16383(m,l0,15,a,a,a)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
c:return b
a:b=0
goto c
b:return 0
}
func Fn16984(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,f,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+688))
if d==0{goto a
}
b:b=1
c:return b
a:a=0
e=Fn16317(m,l0,a)
c=m.M
f=m.ExcPending
if f!=0{goto d
}
if e==0{b=a
goto c
}
goto b
d:return 0
}
func Fn16986(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=Fn16974(m,l0,0)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn16989(m,l0,a,l1)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return 2
}
func Fn17015(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,24,9122547,352)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))=1
}else{}
return a
}
func Fn17020(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l1))
b=8
d=l0<<(uint(b)%32)|int32(uint32(l0&65280)>>(uint(b)%32))
*_u16(a,uint32(c))=uint16(d)
e= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=e+2
return 1
}
func Fn17024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c=l0
d= *_i32(a,uint32(l1))
*_u8(a,uint32(d))=uint8(c)
e= *_i32(a,uint32(l1))
b=1
*_i32(a,uint32(l1))=e+b
return b
}
func Fn17034(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+16))
if b&1!=0{goto a
}
b:return
a:Fn18829(m,l0,9132646,233)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn17045(m*base.Module,l0 int32){a:=m.M
var c,b int32
c=0
b= *_i32(a,uint32(l0))
*_u16(a,uint32(b))=uint16(c)
*_i32(a,uint32(l0))=b+2
return
}
func Fn17051(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,16,9134288,355)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=4
}else{}
return a
}
func Fn17053(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
Fn18829(m,b,9134288,341)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l0))=l2
*_i32(a,uint32(l0)+8)=l1
return
}
func Fn17054(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,16,9134288,355)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
}else{}
return a
}
func Fn17077(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=30{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[207])))
a=b
}else{a=0
}
return a
}
func Fn17094(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
Fn17095(m,a+12,l1,0)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn17132(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b+c))=l1
return
}
func Fn17144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b,g,h int32
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1))
e=Fn19055(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c&8!=0{goto b
}
b=5
c:g=Fn17141(m,l0,e,b,0)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
b:b= -1
goto c
}
func Fn17149(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c= *_i32(a,uint32(l0))
d=Fn19065(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==911{goto b
}
b=0
c:return b
a:return 0
b:f= *_i32(a,uint32(l0)+4)
g=Fn17040(m,24126696,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=g
goto c
}
func Fn17159(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,4,9135051,124)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(l0)))=a
return base.B2i32(a!=0)
}
func Fn17160(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn18829(m,b,9135051,131)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l0))=0
return
}
func Fn17165(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,8,9135051,31)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(l0)))=a
return base.B2i32(a!=0)
}
func Fn17179(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17177(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17184(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+44))
if a==0{return 0
}
c=Fn17219(m,a,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn17187(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17210(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17191(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(b))
Fn18829(m,c,9119336,71)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,b,9119336,72)
a=m.M
e=m.ExcPending
if e==0{return 1
}
a:return 0
}
func Fn17212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c int32
a=0
b=Fn17211(m,l0,l1,l2,l3)
c=m.ExcPending
if c!=0{return 0
}
return base.B2i32(l2==a)&base.B2i32(l0!=a)|base.B2i32(0<b)
}
func Fn17216(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+28)))
if d&128!=0{goto a
}
a=0
e=Fn17205(m,l0,2,a,a)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
c:return b
a:b=1
goto c
b:return 0
}
func Fn17224(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+44)
c= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+32)=c
d= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+28)=d|e&15
return
}
func Fn17227(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9129035,53)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9129035,54)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn17261(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17259(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var a,c,b int32
a=l1-1
if uint32(a)<=11{c=int32(*(*uint8)(unsafe.Add(d,uint32(a)+uint32(_consts[208]))))
b=c
}else{b=0
}
return b
}
func Fn17273(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17271(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17308(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,20,9133880,246)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+16))=1
}else{}
return a
}
func Fn17309(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,20,9133880,246)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+16))=9
}else{}
return a
}
func Fn17315(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if 1<b{return-1
}
if b!=1{return 0
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c))
return d
}
func Fn17319(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,A,c,B,C,o,D,g,E,i,h,F,p,j,q,r int32
var G,H,b,s,k,I,t,l,e,n,u,v,J,K,w,x int32
var y,z,d int32
var L,N int64
if l2<0{goto c
}
f=0
A=m.G0
c=A-32
m.G0=c
B=Fn17304(m,l0)
a=m.M
C=base.I32_div_s(B+7,int32(8))
o=C+f
if l2== -1{goto d
}
if o<=l2{b=l2
goto b
}
L= *_i64(a,uint32(l0))
*_i64(a,uint32(c)+8)=L
D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+24)=D
N= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+16)=N
g= *_i32(a,uint32(c)+12)
if 0<g{goto e
}
q=g
f:if q==0{goto g
}
h:r=8
G=Fn17304(m,c+r)
a=m.M
H=base.I32_div_s(G+7,r)
if H+f<=l2{b=l2
goto b
}
d= -1
a:m.G0=c+32
return d
c:return-1
b:s= *_i32(a,uint32(l0)+8)
if s==0{goto i
}
if b==0{goto j
}
k=0
I= *_i32(a,uint32(l0)+4)
t=2
l=l1+b-1
e=k
n=k
u=f
k:v=31
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J+e&-4))
w=255
x=(k-I<<(uint(t)%32)+n)>>(uint(v)%32)&int32(uint32(K)>>(uint(e<<3)%32))&w^f
y=x+u
*_u8(a,uint32(l))=uint8(y)
z=n+1
if b!=z{l=l+ -1
e=int32(uint32(1-s<<(uint(t)%32)+e)>>(uint(v)%32))+e
n=z
u=base.B2i32(uint32(y&w)<uint32(x))
goto k
}
d=b
goto a
d:b=o
goto b
e:E= *_i32(a,uint32(c)+8)
i=E+g<<2-4
h=g
l:F= *_i32(a,uint32(i))
if F!=0{j=h
goto m
}
p=1
if p<h{i=i-4
h=h-p
goto l
}
j=0
m: *_i32(a,uint32(c)+12)=j
q=j
goto f
g: *_i32(a,uint32(c)+20)=0
goto h
i:if b==0{goto n
}
if b==0{d=b
goto a
}
base.MemoryFill(m,l1,int32(0),b)
d=b
goto a
n:d=0
goto a
j:d=0
goto a
}
func Fn17323(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,A,b,B,C,o,D,g,E,i,h,F,p,j,q,r int32
var G,H,c,s,k,I,t,l,e,n,u,v,J,K,w,x int32
var y,z,d int32
var L,N int64
if l2<0{goto c
}
f=0
A=m.G0
b=A-32
m.G0=b
B=Fn17304(m,l0)
a=m.M
C=base.I32_div_s(B+7,int32(8))
o=C+f
if l2== -1{goto d
}
if o<=l2{c=l2
goto b
}
L= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=L
D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+24)=D
N= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=N
g= *_i32(a,uint32(b)+12)
if 0<g{goto e
}
q=g
f:if q==0{goto g
}
h:r=8
G=Fn17304(m,b+r)
a=m.M
H=base.I32_div_s(G+7,r)
if H+f<=l2{c=l2
goto b
}
d= -1
a:m.G0=b+32
return d
c:return-1
b:s= *_i32(a,uint32(l0)+8)
if s==0{goto i
}
if c==0{goto j
}
k=0
I= *_i32(a,uint32(l0)+4)
t=2
l=l1
e=k
n=k
u=f
k:v=31
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J+e&-4))
w=255
x=(k-I<<(uint(t)%32)+n)>>(uint(v)%32)&int32(uint32(K)>>(uint(e<<3)%32))&w^f
y=x+u
*_u8(a,uint32(l))=uint8(y)
z=n+1
if c!=z{l=l+1
e=int32(uint32(1-s<<(uint(t)%32)+e)>>(uint(v)%32))+e
n=z
u=base.B2i32(uint32(y&w)<uint32(x))
goto k
}
d=c
goto a
d:c=o
goto b
e:E= *_i32(a,uint32(b)+8)
i=E+g<<2-4
h=g
l:F= *_i32(a,uint32(i))
if F!=0{j=h
goto m
}
p=1
if p<h{i=i-4
h=h-p
goto l
}
j=0
m: *_i32(a,uint32(b)+12)=j
q=j
goto f
g: *_i32(a,uint32(b)+20)=0
goto h
i:if c==0{goto n
}
if c==0{d=c
goto a
}
base.MemoryFill(m,l1,int32(0),c)
d=c
goto a
n:d=0
goto a
j:d=0
goto a
}
func Fn17324(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,b,p,q,f,r,i,s,F,g,G,j,h,H,t,k int32
var u,v,I,J,c,w,l,K,x,n,e,o,y,z,L,N int32
var A,B,C,D,d int32
var O,P int64
if l2<0{goto c
}
E=m.G0
b=E-32
m.G0=b
p=Fn17304(m,l0)
a=m.M
q=base.I32_div_s(p+7,int32(8))
f= *_i32(a,uint32(l0)+12)
if f!=0{goto d
}
r=0
e:if q<<3==p{goto f
}
i=f
g:s=q+i
if l2== -1{goto h
}
if s<=l2{c=l2
goto b
}
O= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=O
F= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+24)=F
P= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=P
g= *_i32(a,uint32(b)+12)
if 0<g{goto i
}
u=g
j:if u==0{goto k
}
l:v=8
I=Fn17304(m,b+v)
a=m.M
J=base.I32_div_s(I+7,v)
if J+i<=l2{c=l2
goto b
}
d= -1
a:m.G0=b+32
return d
c:return-1
d:r=255
goto e
f:i=base.B2i32(f==0)
goto g
b:w= *_i32(a,uint32(l0)+8)
if w==0{goto m
}
if c==0{goto n
}
l=0
K= *_i32(a,uint32(l0)+4)
x=2
n=l1
e=l
o=l
y=f
o:z=31
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L+e&-4))
A=255
B=(l-K<<(uint(x)%32)+o)>>(uint(z)%32)&int32(uint32(N)>>(uint(e<<3)%32))&A^r
C=B+y
*_u8(a,uint32(n))=uint8(C)
D=o+1
if c!=D{n=n+1
e=int32(uint32(1-w<<(uint(x)%32)+e)>>(uint(z)%32))+e
o=D
y=base.B2i32(uint32(C&A)<uint32(B))
goto o
}
d=c
goto a
h:c=s
goto b
i:G= *_i32(a,uint32(b)+8)
j=G+g<<2-4
h=g
p:H= *_i32(a,uint32(j))
if H!=0{k=h
goto q
}
t=1
if t<h{j=j-4
h=h-t
goto p
}
k=0
q: *_i32(a,uint32(b)+12)=k
u=k
goto j
k: *_i32(a,uint32(b)+20)=0
goto l
m:if c==0{goto r
}
if c==0{d=c
goto a
}
base.MemoryFill(m,l1,int32(0),c)
d=c
goto a
r:d=0
goto a
n:d=0
goto a
}
func Fn17331(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a int32
if l1!=0{goto b
}
a:a=0
c: *(*int32)(unsafe.Add(b,uint32(l0)+12))=a
return
b:c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c!=0{a=1
goto c
}
goto a
goto a
}
func Fn17337(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d= *_i32(a,uint32(l0)+4)
if d!=1{b=c
}else{e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e))
if f!=1{b=c
}else{g= *_i32(a,uint32(l0)+12)
b=base.B2i32(g==0)
}
}
return b
}
func Fn17340(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b<=0{return 0
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c))
return d&1
}
func Fn17355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,i,b,j,c,d,k,g,e,h int32
f=Fn17354(m,l0,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if f!=0{goto b
}
c:return f
a:return 0
b:b= *_i32(a,uint32(l0)+4)
if 0<b{goto d
}
h=b
e:if h==0{goto f
}
g:goto c
d:j= *_i32(a,uint32(l0))
c=b
d=j+b<<2-4
h:k= *_i32(a,uint32(d))
if k!=0{e=c
goto i
}
g=1
if g<c{c=c-g
d=d-4
goto h
}
e=0
i: *_i32(a,uint32(l0)+4)=e
h=e
goto e
f: *_i32(a,uint32(l0)+12)=0
goto g
}
func Fn17360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c,d int32
a=Fn17391(m,l0,l1,l3)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn17297(m,0,l0,l0,l2,l3)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return 0
}
func Fn17366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,b,j,c,d,k,f,e,g int32
h=Fn17367(m,l0,l1,l2,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if 0<b{goto b
}
g=b
c:if g==0{goto d
}
e:return h
a:return 0
b:j= *_i32(a,uint32(l0))
c=b
d=j+b<<2-4
f:k= *_i32(a,uint32(d))
if k!=0{e=c
goto g
}
f=1
if f<c{c=c-f
d=d-4
goto f
}
e=0
g: *_i32(a,uint32(l0)+4)=e
g=e
goto c
d: *_i32(a,uint32(l0)+12)=0
goto e
}
func Fn17433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
if l0==3{goto a
}
b:return 1
a:b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(b)+20)
Fn18831(m,c,d,9135452,90)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return 0
}
func Fn17454(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17451(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17459(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
if l0==0{a=0
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+44))
a=c
}
if a==0{return 0
}
d=Fn17219(m,a,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn17478(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn19121(m,11081,9212818,l0,l1,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17485(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c==24{d=Fn17490(m,0,l0)
b=m.M
a=d
}else{a=0
}
return a
}
func Fn17487(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if c==24{goto a
}
a=0
b:return a
a:d=Fn17494(m,l0,l1)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn17501(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+8)
if c==5{d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(e)+40)
b=f
}else{b=0
}
return b
}
func Fn17506(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+8)
if c==1{d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+24)
b=e
}else{b=0
}
return b
}
func Fn17509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+20)=0
if l1!=0{goto a
}
b:return 1
a:b=Fn19055(m,21)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0))=b
goto b
}
return 0
}
func Fn17537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,h,e,i,j,f,k,l,d int32
b=Fn19726(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
if b==0{goto d
}
c= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b))
e=c-h
if e!=0{d=e
goto a
}
if c!=0{goto e
}
b:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(b)+4)
d=k-l
a:return d
c:return 0
d:return-1
e:i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(b)+8)
f=Fn37983(m,i,j,c)
a=m.M
if f!=0{d=f
goto a
}
goto b
goto b
}
func Fn17560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f int32
a=Fn19057(m,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn18474(m,a)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e=Fn17559(m,l0,l1,l2)
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 1
}
func Fn17561(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn17570(m*base.Module,l0 int32)int32{a:=m.M
var d,e,s,f,b,g,h,t,u,i,v,j,k,l,w,n int32
var c,o,p,x,y,q,z,r int32
d=0
e= *_i32(a,uint32(l0))
if e==d{j=d
}else{s=int32(*_u8(a,uint32(e)))
if s==0{j=d
}else{f=0
b=s
g=e+1
h=256
for{t=(int32(uint32(b)>>2)^b)&15
u=h|base.I32_extend8_s(b)
i=int32(int64(f<<(uint(t)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f))>>(uint(base.I64_extend_i32_u(32-t))%64)))))^u*u
v=int32(*_u8(a,uint32(g)))
if v!=0{f=i
b=v
g=g+1
h=h+256
continue
}
break
break
}
j=int32(uint32(i)>>16)^i
}
}
k= *_i32(a,uint32(l0)+4)
l=0
if k==l{r=l
}else{w=int32(*_u8(a,uint32(k)))
if w==0{r=l
}else{n=0
c=w
o=k+1
p=256
for{x=(int32(uint32(c)>>2)^c)&15
y=p|base.I32_extend8_s(c)
q=int32(int64(n<<(uint(x)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(n))>>(uint(base.I64_extend_i32_u(32-x))%64)))))^y*y
z=int32(*_u8(a,uint32(o)))
if z!=0{n=q
c=z
o=o+1
p=p+256
continue
}
break
break
}
r=int32(uint32(q)>>16)^q
}
}
return r^j<<2
}
func Fn17578(m*base.Module,l0 int32)int32{var a,b int32
if l0==0{goto b
}
Fn17572(m,l0)
a=m.ExcPending
if a!=0{goto a
}
Fn18829(m,l0,9130627,153)
b=m.ExcPending
if b!=0{goto a
}
return 1
b:return 0
a:return 0
}
func Fn17588(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,b,f,c int32
a=0
if a<=l1{e= *(*int32)(unsafe.Add(d,uint32(l0)+4))
b=1
f=int32(*(*uint16)(unsafe.Add(d,uint32(e+l1<<(uint(b)%32)))))
c=f&b
}else{c=a
}
return c
}
func Fn17606(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[209]))
if b!=0{goto a
}
b:return
a: *(*int32)(unsafe.Add(a,_consts[209]))=0
Fn19451(m,b,10929)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn17660(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+40)
Fn17307(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+68)
Fn17307(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+72)
Fn17307(m,f)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn17668(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+8)
Fn17307(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn17307(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn17307(m,f)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn17669(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+8)
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn17305(m,f)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+20)=0
return
}
a:return
}
func Fn17705(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9135555,1215)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn17708(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn17743(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=b|l1
c= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=c+1
return
}
func Fn17744(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=b&(l1^ -1)
c= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=c+1
return
}
func Fn17745(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,a int32
b= -1
if l0==0{a=b
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if c==0{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+24))
a=e
}
}
return a
}
func Fn17803(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c int32
a=0
b=Fn17802(m,l0,l1,l2,l3,a,a,a,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17810(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+80)
Fn17373(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
d= *_i32(a,uint32(l0)+84)
Fn17307(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
Fn17660(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn17811(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+80)
Fn17373(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
d= *_i32(a,uint32(l0)+84)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
Fn17826(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn17826(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+40)
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+68)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+72)
Fn17305(m,f)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn17865(m*base.Module,l0 int32)int32{e:=m.M
var a,b,f,d,c int32
a=0
if l0==a{c=a
}else{b= *(*int32)(unsafe.Add(e,uint32(l0)+12))
if b==0{c=a
}else{if b==0{d= -1
}else{f= *(*int32)(unsafe.Add(e,uint32(b)))
d=f
}
c=d
}
}
return c
}
func Fn17874(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=b+1
c=Fn19448(m,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
Fn17881(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b:return
a:return
}
func Fn17885(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f,g,h,i int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
if b==0{goto c
}
d= *_i32(a,uint32(b)+40)
c=d
d:e=Fn18764(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn18763(m,e,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
return base.B2i32(g==i)
b:return 0
c:c=0
goto d
a:return 0
}
func Fn17891(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
d=b
b:return d
a:e= *_i32(a,uint32(l0))
c=Fn19214(m,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+16)=c
d=c
goto b
}
return 0
}
func Fn17892(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,b,g,h,d int32
if l0!=0{b=l0
goto a
}
e= *_i32(a,uint32(l1))
c=Fn18739(m,e,11)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if c!=0{b=c
goto a
}
return 0
a:if b==0{goto c
}
g= *_i32(a,uint32(b)+8)
h=Fn19030(m,g)
a=m.M
d=h
d:return d
b:return 0
c:d=0
goto d
}
func Fn17912(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
a= *(*int32)(unsafe.Add(e,uint32(l0)))
if a<0{b=2
}else{b=int32(uint32(a)>>23)
}
c=b^a
d=base.I32_rem_u_s(c,int32(19))
return d*13^c
}
func Fn17916(m*base.Module,l0 int32){var a,b,c,d,e int32
_=c
a=Fn19019(m,3,1)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return
a:return
c:c=Fn19022(m,3,1,0)
d=m.ExcPending
if d!=0{goto a
}
Fn17909(m,a)
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn17960(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=Fn37997(m,l1)
if a<0{return-1
}
b=Fn17957(m,l0,l1,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17973(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=Fn17984(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
c=1
*_i32(a,uint32(l0)+20)=c
*_i32(a,uint32(l0)+40)=b
return c
}
func Fn17974(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b int32
if l0==0{return 0
}
c= *_i32(a,uint32(l0)+40)
Fn17985(m,c)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b=0
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+20)=b
return 1
}
func Fn17989(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+16)
if b==0{c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=c+1
}else{}
return 1
}
func Fn18003(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,1,l1,l2,11322,11323,11324)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18014(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=1172
if l1==a{b=a
}else{b=408
}
c=Fn18636(m,l0,b,6,4097,l1,0)
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18029(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,152,9133085,53)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+88))= -1
}else{}
return a
}
func Fn18030(m*base.Module,l0 int32){var a,b,c int32
_=a
if l0!=0{goto a
}
b:return
a:a=Fn18027(m,l0)
b=m.ExcPending
if b!=0{goto c
}
Fn18829(m,l0,9133085,66)
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn18033(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+20)
if b==0{c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=c+1
}else{}
return 1
}
func Fn18035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
e=Fn18037(m,l0,l1,l2,l3,l4)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return e
a:c=Fn18036(m,l0,l1,l2,l3,l4)
a=m.M
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn18038(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
e=Fn18040(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return e
a:c=Fn18039(m,l0,l1,l2)
a=m.M
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn18049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,2,l1,l2,11327,11328,11329)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18060(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l0)+20)
if b==0{goto a
}
d=b
b:return d
a:e= *_i32(a,uint32(l0))
c=Fn19214(m,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+20)=c
d=c
goto b
}
return 0
}
func Fn18061(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,h,b,i,j,e,f int32
c=0
if l0==c{goto a
}
b=l0
b:if b==0{goto c
}
i= *_i32(a,uint32(b)+8)
j=Fn19030(m,i)
a=m.M
e=j
d:f=e
e:return f
a:g= *_i32(a,uint32(l1))
d=Fn18739(m,g,0)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
if d==0{f=c
goto e
}
b=d
goto b
f:return 0
c:e=0
goto d
}
func Fn18074(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+4))
b=e
}
}
return b
}
func Fn18079(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0))
e=Fn19057(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
c=e
c:return c
a:c=b
goto c
b:return 0
}
func Fn18080(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *_i32(a,uint32(l0))
e=Fn19057(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
c=e
d:return c
a:return 0
b:c=b
goto d
c:return 0
}
func Fn18094(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
b=d-e
if b!=0{c=b
}else{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+4)
c=f-g
}
return c
}
func Fn18111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,b,g,h,d int32
if l0!=0{b=l0
goto a
}
e= *_i32(a,uint32(l1))
c=Fn18739(m,e,10)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if c!=0{b=c
goto a
}
return 0
a:if b==0{goto c
}
g= *_i32(a,uint32(b)+8)
h=Fn19030(m,g)
a=m.M
d=h
d:return d
b:return 0
c:d=0
goto d
}
func Fn18132(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,aa,z,ab,f,b,A,B,C,g,D,E,h,i int32
var F,G,j,k,H,l,n,I,o,p,J,K,L,N,O,P int32
var Q,R,ac,q,S,T,r,U,s,t,V,u,v,W,w,x int32
var X,Y,y,Z,ad,ae int32
c=0
d= *_i32(a,uint32(l0)+4)
e=d-1
aa=int32(*_u8(a,uint32(l0)+16))
if aa&4!=0{z= *_i32(a,uint32(l0)+8)
if 0<z{ab= *_i32(a,uint32(l0))
f=ab
b=e
A=c
B=z
C=c
for{if b!=0{g=C
}else{g= -1
}
D=0
E=16
h= *_i32(a,uint32(f))
i=int32(uint32(h)>>(uint(E)%32))
if i!=0{F=E
}else{F=D
}
G=0
if i!=0{j=i
}else{j=h
}
k=int32(uint32(j)>>8)
if k!=0{H=8
}else{H=G
}
if k!=0{l=k
}else{l=j
}
n=int32(uint32(l)>>4)
if n!=0{I=4
}else{I=0
}
if n!=0{o=n
}else{o=l
}
p=int32(uint32(o)>>2)
if p!=0{J=2
}else{J=0
}
if p!=0{K=p
}else{K=o
}
if b!=0{L=D
}else{L=F|base.B2i32(h!=G)|H|I|J+base.B2i32(1<uint32(K))
}
N=(g^-1)&32+A+L
O=1
P=B-O
if P!=0{f=f+4
b=b-O
A=N
B=P
C=g
continue
}
break
break
}
Q=N
}else{Q=c
}
if d!=0{R=Q
}else{R=0
}
y=R
}else{if d==0{y=0
}else{ac= *_i32(a,uint32(l0))
q= *_i32(a,uint32(ac+e<<2))
S=0
T=16
r=int32(uint32(q)>>(uint(T)%32))
if r!=0{U=T
}else{U=S
}
if r!=0{s=r
}else{s=q
}
t=int32(uint32(s)>>8)
if t!=0{V=8
}else{V=0
}
if t!=0{u=t
}else{u=s
}
v=int32(uint32(u)>>4)
if v!=0{W=4
}else{W=0
}
if v!=0{w=v
}else{w=u
}
x=int32(uint32(w)>>2)
if x!=0{X=2
}else{X=0
}
if x!=0{Y=x
}else{Y=w
}
y=e<<5|base.B2i32(q!=S)|U|V|W|X+base.B2i32(1<uint32(Y))
}
}
if 2048<y{Z=128
}else{Z=64
}
ad=Fn18129(m,l0,Z,l1,1,l2)
a=m.M
ae=m.ExcPending
if ae!=0{return 0
}
return ad
}
func Fn18136(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=Fn18664(m,l0+8,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return 0
}
d= *_i32(a,uint32(l2))
return base.B2i32(d==0)
}
func Fn18144(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+76)
b=1
*_i32(a,uint32(l0)+76)=c|b
d= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=d+b
return b
}
func Fn18151(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,aa,A,ab,g,c,B,C,D,h,E,F,i int32
var j,G,H,k,l,I,n,o,J,p,q,K,L,N,O,P int32
var Q,R,S,ac,r,T,U,s,V,t,u,W,v,w,X,x int32
var y,Y,Z,z,ad int32
b= *_i32(a,uint32(l0)+8)
if b==0{return-1
}
d=0
e= *_i32(a,uint32(b)+4)
f=e-1
aa=int32(*_u8(a,uint32(b)+16))
if aa&4!=0{A= *_i32(a,uint32(b)+8)
if 0<A{ab= *_i32(a,uint32(b))
g=ab
c=f
B=d
C=A
D=d
for{if c!=0{h=D
}else{h= -1
}
E=0
F=16
i= *_i32(a,uint32(g))
j=int32(uint32(i)>>(uint(F)%32))
if j!=0{G=F
}else{G=E
}
H=0
if j!=0{k=j
}else{k=i
}
l=int32(uint32(k)>>8)
if l!=0{I=8
}else{I=H
}
if l!=0{n=l
}else{n=k
}
o=int32(uint32(n)>>4)
if o!=0{J=4
}else{J=0
}
if o!=0{p=o
}else{p=n
}
q=int32(uint32(p)>>2)
if q!=0{K=2
}else{K=0
}
if q!=0{L=q
}else{L=p
}
if c!=0{N=E
}else{N=G|base.B2i32(i!=H)|I|J|K+base.B2i32(1<uint32(L))
}
O=(h^-1)&32+B+N
P=1
Q=C-P
if Q!=0{g=g+4
c=c-P
B=O
C=Q
D=h
continue
}
break
break
}
R=O
}else{R=d
}
if e!=0{S=R
}else{S=0
}
z=S
}else{if e==0{z=0
}else{ac= *_i32(a,uint32(b))
r= *_i32(a,uint32(ac+f<<2))
T=0
U=16
s=int32(uint32(r)>>(uint(U)%32))
if s!=0{V=U
}else{V=T
}
if s!=0{t=s
}else{t=r
}
u=int32(uint32(t)>>8)
if u!=0{W=8
}else{W=0
}
if u!=0{v=u
}else{v=t
}
w=int32(uint32(v)>>4)
if w!=0{X=4
}else{X=0
}
if w!=0{x=w
}else{x=v
}
y=int32(uint32(x)>>2)
if y!=0{Y=2
}else{Y=0
}
if y!=0{Z=y
}else{Z=x
}
z=f<<5|base.B2i32(r!=T)|V|W|X|Y+base.B2i32(1<uint32(Z))
}
}
ad=base.I32_div_s(z+7,int32(8))
return ad
}
func Fn18155(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn18171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
c=Fn18164(m,l0,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e=Fn17213(m,l0,9843598)
a=m.M
f=m.ExcPending
if f==0{return base.B2i32(0<e)
}
a:return 0
b:return 0
}
func Fn18191(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
_=g
b=Fn18185(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c=0
c:return c
a:return 0
b:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(e))
g=Fn18579(m,l0,f,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=1
goto c
}
func Fn18199(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,b int32
d=1
a= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if a==0{b=d
}else{e= *(*int32)(unsafe.Add(c,uint32(a)+8))
if e==0{b=d
}else{f= *(*int32)(unsafe.Add(c,uint32(a)+16))
b=base.B2i32(f==0)
}
}
return b
}
func Fn18201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,e,c,h,d,i,f,j,k,l,n,o,p,q,r,s int32
var b int32
g= *_i32(a,uint32(l0)+12)
e=8
c=g+e
h= *_i32(a,uint32(l1)+12)
d=h+e
i= *_i32(a,uint32(l0)+8)
f=0
j= *_i32(a,uint32(c))
k= *_i32(a,uint32(d))
l=Fn17326(m,j,k)
a=m.M
if l!=0{b=f
}else{n= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(d)+8)
p=Fn17326(m,n,o)
a=m.M
if p!=0{b=f
}else{if i!=24179644{b=1
}else{q= *_i32(a,uint32(c)+4)
r= *_i32(a,uint32(d)+4)
s=Fn17326(m,q,r)
a=m.M
b=base.B2i32(s==0)
}
}
}
return b
}
func Fn18214(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9125948,47)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn18221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c int32
a=0
b=Fn18219(m,l0,l1,l2,l3,a,a,a,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn18223(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+72)
b=1
*_i32(a,uint32(l0)+72)=c|b
d= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=d+b
return b
}
func Fn18228(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn18231(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=Fn18659(m,l0+8,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b!=0{d= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=d+1
}else{}
return b
}
func Fn18246(m*base.Module,l0 int32,l1 int32)int32{var a,c,d,e,b int32
_=d
a=Fn18240(m,l1)
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
b=0
c:return b
a:return 0
b:d=Fn18579(m,l0,116,a)
e=m.ExcPending
if e!=0{goto a
}
b=1
goto c
}
func Fn18259(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a int32
if l1==3{*(*int32)(unsafe.Add(b,uint32(l3)))=672
a=1
}else{a= -2
}
return a
}
func Fn18278(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,d,e,f,c int32
_=e
a=0
b=Fn17702(m,a,l1,l2)
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c=a
c:return c
a:return 0
b:e=Fn18579(m,l0,408,b)
f=m.ExcPending
if f!=0{goto a
}
c=1
goto c
}
func Fn18286(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,d,e,f,c int32
_=e
a=0
b=Fn17699(m,a,l1,l2)
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c=a
c:return c
a:return 0
b:e=Fn18579(m,l0,408,b)
f=m.ExcPending
if f!=0{goto a
}
c=1
goto c
}
func Fn18295(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c,d int32
_=c
a=Fn17724(m,l1,l2,l3)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn18579(m,l0,408,a)
d=m.ExcPending
if d==0{return 1
}
a:return 0
b:return 0
}
func Fn18344(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+72)
b=Fn18827(m,c,9118763,105)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0)+68)=b
return b
}
func Fn18360(m*base.Module,l0 int32)int32{e:=m.M
var a,f,b,c,d int32
a=128
f= *(*int32)(unsafe.Add(e,uint32(l0)+8))
b= *(*int32)(unsafe.Add(e,uint32(f)))
if b==1087{c=a
}else{c=224
}
if b==1034{d=a
}else{d=c
}
return d
}
func Fn18371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=f
b=Fn18350(m,l1,l2,l3)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto b
}
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(d))
f=Fn18579(m,l0,e,b)
a=m.M
g=m.ExcPending
if g==0{return 1
}
a:return 0
b:return 0
}
func Fn18374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a int32
if l1==3{*(*int32)(unsafe.Add(b,uint32(l3)))=0
a=2
}else{a= -2
}
return a
}
func Fn18396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,11,l1,l2,11507,11508,11509)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18405(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,4,l1,l2,11510,11511,11512)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l0==a{b=a
goto a
}
if l2==0{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+48))
e= *(*int32)(unsafe.Add(c,uint32(l0)+52))
f=Fn18445(m,d,e,l1,l2,l3)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn18422(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+60)
if b!=0{goto c
}
d:Fn19451(m,b,11517)
a=m.M
c=m.ExcPending
if c!=0{goto e
}
*_i32(a,uint32(l0)+60)=0
goto b
c: *_i32(a,uint32(b)+24)=11516
goto d
e:return
}
func Fn18425(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
Fn18439(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
Fn18433(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9133552,219)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn18430(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18053(m,l0,10,l1,l2,11518,11519,11520)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18435(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,10,l1,l2,11518,11519,11520)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18436(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
if l0==0{return 0
}
b= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(l0)+4)
d=Fn18058(m,b,c,0,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return base.B2i32(d!=0)
}
func Fn18437(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+20)
if b==0{return 1
}
c= *_i32(a,uint32(l0)+4)
d=Fn18059(m,b,c,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn18441(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,c,e,f,b int32
a=0
if l0==a{b=a
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+88))
if c==0{b=a
goto a
}
e=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l1,l2)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
a:return b
b:return 0
}
func Fn18443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+104))
if a==0{return 0
}
c=m.T0[a].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l3)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+132))
if a==0{return 0
}
c=m.T0[a].(func(*base.Module,int32,int32)int32)(m,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
if l0==0{return 0
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
d=Fn18058(m,b,c,0,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return base.B2i32(d!=0)
}
func Fn18468(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,3,l1,l2,11522,11523,11524)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,b,c int32
a=0
b=Fn18484(m,l0,l1,l2,l3,l4,l5,l6,l7,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn18628(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
f=Fn18436(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:c= *_i32(a,uint32(l0)+60)
d=Fn18586(m,l1)
a=m.M
e=m.ExcPending
if e==0{return base.B2i32(c==d)
}
b:return 0
}
func Fn18645(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,12,l1,l2,11591,11592,11593)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18654(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
if l0!=0{d= *_i32(a,uint32(l0)+12)
b=d
}else{b=0
}
if b==0{c=0
}else{e= *_i32(a,uint32(b)+108)
c=e
}
f= *_i32(a,uint32(l0)+24)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn18658(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,15,l1,l2,11594,11595,11596)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18673(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l2!=0{b= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=b|l1
return
}
c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=c&(l1^ -1)
return
}
func Fn18686(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d int32
b=Fn18684(m,l0,l1,1,l2,l3,l4,l5)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return 0
}
d= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=d|4
return 1
}
func Fn18690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if b==0{return 0
}
c= *_i32(a,uint32(l0)+4)
d=Fn17992(m,c,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn18709(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
if l0!=0{*_i32(a,uint32(l0)+24)=l4
*_i32(a,uint32(l0)+20)=l3
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+16)=l2
}else{}
return l0
}
func Fn18731(m*base.Module){a:=m.M
var d,e,b,c int32
d=Fn18734(m,28160908)
a=m.M
e=m.ExcPending
if e!=0{return
}
if d!=0{b=1
*(*uint8)(unsafe.Add(a,_consts[210]))=uint8(b)
c=b
}else{c=0
}
*(*int32)(unsafe.Add(a,_consts[211]))=c
return
}
func Fn18759(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9131873,466)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn18829(m,l0,9131873,467)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn18765(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
c= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0))
b=Fn19043(m,c,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto c
}
b:return
a:return
c:f=Fn18073(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18768(m,0,f,0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn18766(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0))
b=Fn19043(m,d,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
b:return
a:return
c:c=0
g= *_i32(a,uint32(b))
Fn18768(m,c,g,c,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn18775(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[212]))))
a=base.B2i32(l1&b!=0)
}else{a=0
}
return a
}
func Fn18809(m*base.Module){a:=m.M
var b,c,d,e int32
b=Fn17923(m,167772451)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto c
}
b:e=1
*(*uint8)(unsafe.Add(a,_consts[213]))=uint8(e)
return
a:return
c:Fn17913(m,24269440)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn18819(m*base.Module,l0 int32){var a,b,c int32
Fn18820(m,0,l0)
a=m.ExcPending
if a!=0{goto a
}
Fn18821(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn18829(m,l0,9132944,236)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn18824(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f int32
d= *(*int32)(unsafe.Add(a,_consts[214]))
if d!= -1{goto a
}
b:return
a:b= *(*int32)(unsafe.Add(a,_consts[214]))
if uint32(b)<=255{goto c
}
c=0
d:Fn18820(m,l0,c)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto b
c:e= *_i32(a,uint32(b<<3)+uint32(_consts[215]))
c=e
goto d
e:return
}
func Fn18836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn18832(m,l0,l1)
a=m.ExcPending
if a!=0{goto c
}
Fn18829(m,l0,l2,l3)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn18847(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=(l0-48)&255
if uint32(a)<=54{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[216])))
b=c
}else{b= -1
}
return b
}
func Fn18854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l1&15)+uint32(_consts[217])))
*_u8(a,uint32(l0)+1)=uint8(b)
c=int32(*_u8(a,uint32(int32(uint32(l1)>>4))+uint32(_consts[217])))
*_u8(a,uint32(l0))=uint8(c)
return 2
}
func Fn18860(m*base.Module,l0 int32)int32{d:=m.M
var a,b,e,f,g,c int32
a=0
b= *(*int32)(unsafe.Add(d,uint32(l0)+20))
if b==a{c=a
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(b)))
if e==0{c=a
goto a
}
f=Fn18858(m,l0,b,1)
d=m.M
g=m.ExcPending
if g!=0{goto b
}
c=f
a:return c
b:return 0
}
func Fn18899(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i64(a,uint32(l0)+12)= -4294967292
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0))=l1
return
}
func Fn18904(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i64(a,uint32(l0)+12)= -4294967292
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=2
*_i32(a,uint32(l0))=l1
return
}
func Fn18907(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i64(a,uint32(l0)+12)= -4294967288
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=2
*_i32(a,uint32(l0))=l1
return
}
func Fn18911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+16)= -1
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=2
*_i32(a,uint32(l0))=l1
return
}
func Fn18919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+16)= -1
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=5
*_i32(a,uint32(l0))=l1
return
}
func Fn18925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+16)= -1
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=7
*_i32(a,uint32(l0))=l1
return
}
func Fn18938(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+20)
Fn18831(m,b,c,9131314,29)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+16)=0
return
}
func Fn18959(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)))
if c&2==0{goto a
}
b=1
d=Fn18961(m,l0,b,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if d!=0{goto a
}
f=Fn18962(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:Fn18963(m,l0)
a=m.M
h=m.ExcPending
if h==0{return
}
b:return
}
func Fn18979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+76)
if b==0{return 0
}
c= *_i32(a,uint32(l0)+108)
d=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn18980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+68)
if b==0{return 1
}
c= *_i32(a,uint32(l0)+108)
d=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn18981(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+84)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+108)
m.T0[b].(func(*base.Module,int32,int32,int32))(m,c,l1,l2)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn18988(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17932(m)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18993(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,c int32
b=Fn18739(m,l0,22)
a=m.M
d=m.ExcPending
if d!=0{return
}
if l1!=0{if b!=0{e= *_i32(a,uint32(b))
c=e
}else{c=0
}
*_i32(a,uint32(l1))=c
}else{}
return
}
func Fn19010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,d,e,a int32
b=Fn19066(m,l1)
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto b
}
d=Fn19068(m,l1,l2,l3)
e=m.ExcPending
if e!=0{goto a
}
a=base.B2i32(d!=0)
c:return a
a:return 0
b:a=1
goto c
}
func Fn19027(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
*_i32(a,uint32(l1)+4)=l3
*_i32(a,uint32(l1))=l2
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(l1)+8)=b
return
}
func Fn19029(m*base.Module)int32{c:=m.M
var b,a,d int32
b=0
a=Fn18827(m,4,b,b)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=1
}else{}
return a
}
func Fn19031(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{goto a
}
b:return
a: *_i32(a,uint32(l0))=0
Fn18829(m,l0,9131575,144)
a=m.M
b=m.ExcPending
if b==0{goto b
}
return
}
func Fn19034(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(a)<=255{d= *(*int32)(unsafe.Add(c,uint32(a<<3)+uint32(_consts[215])))
b=d
}else{b=0
}
return b
}
func Fn19035(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(a)<=255{*(*int32)(unsafe.Add(c,uint32(a<<3)+uint32(_consts[215])))=l1
b=1
}else{b=0
}
return b
}
func Fn19037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b int32
c= *_i32(a,uint32(l0))
b=c+l1
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l2))=b
return 1
}
func Fn19052(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=0
c= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c|13
return
}
func Fn19062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d*24)+uint32(_consts[218]))
f=Fn37990(m,c,e)
a=m.M
return f
}
func Fn19063(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d*24)+uint32(_consts[219]))
f=Fn37990(m,c,e)
a=m.M
return f
}
func Fn19066(m*base.Module,l0 int32)int32{var b,a,d,e,f,g,c int32
b=0
a=Fn19059(m,l0,b)
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto b
}
c=b
c:return c
a:return 0
b:e=Fn19065(m,a)
f=m.ExcPending
if f!=0{goto a
}
Fn17014(m,a)
g=m.ExcPending
if g!=0{goto a
}
c=e
goto c
}
func Fn19076(m*base.Module){a:=m.M
var b,c int32
b=Fn19029(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
*(*int32)(unsafe.Add(a,_consts[220]))=b
*(*int32)(unsafe.Add(a,_consts[221]))=base.B2i32(b!=0)
return
}
func Fn19080(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn19438(m,l0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))=11754
}else{}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+24))=11755
}else{}
return a
}
func Fn19108(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn19121(m,11769,9183438,l0,l1,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19109(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn19127(m,11770,9257269,l0,a,a,9844351)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19110(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn19121(m,11771,9257269,l0,l1,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var a,b,c int32
a=0
b=Fn19120(m,l0,a,a,l1,l2,l3,l4,l5,l6,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,b,c int32
a=0
b=Fn19120(m,a,l0,l1,l2,l3,l4,l5,a,a,l6,l7)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19125(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if l1&1!=0{goto a
}
c=Fn18826(m,l0,9133923,l2)
d=m.ExcPending
if d!=0{goto b
}
return c
a:a=Fn18826(m,l0,9133923,l2)
b=m.ExcPending
if b==0{return a
}
b:return 0
}
func Fn19126(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
if l1&1!=0{goto a
}
Fn18829(m,l0,9133923,l2)
b=m.ExcPending
if b!=0{goto b
}
return
a:Fn18836(m,l0,0,9133923,l2)
a=m.ExcPending
if a==0{return
}
b:return
}
func Fn19141(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn19121(m,11785,9292999,l0,l1,a,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19175(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+28)
Fn18829(m,b,9135575,115)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn17094(m,l0,24339304)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn19206(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=0
b=Fn17467(m,l0,l1,24339304,a,a,a)
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c:Fn19203(m,b)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn19208(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f int32
a=Fn19057(m,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn18477(m,a)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e=Fn19189(m,l0,l1,-1)
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 1
}
func Fn19209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f int32
a=Fn19057(m,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn18474(m,a)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e=Fn19189(m,l0,l1,l2)
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 1
}
func Fn19216(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn19215(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn19031(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9118368,323)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn19237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d))
e= *_i32(a,uint32(l1))
c= *_i32(a,uint32(e))
return base.B2i32(c<b)-base.B2i32(b<c)
}
func Fn19250(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l1==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l1)+4))
if d!=0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l1)+16))
f=Fn19258(m,l0,e)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn19259(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18051(m,l0,5,l1,l2,11854,11855,11856)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19276(m*base.Module)int32{var a,b,c,d int32
a=Fn18739(m,0,5)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn19275(m,0,a)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return 0
}
func Fn19284(m*base.Module,l0 int32,l1 int32)int32{var a,b,d,e,c int32
a=0
if a<=l1{goto a
}
c=a
b:return c
a:b=0
d=Fn19282(m,b,l0,l1,b)
e=m.ExcPending
if e==0{c=d
goto b
}
return 0
}
func Fn19288(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,f,a int32
b=0
c=Fn19276(m)
d=m.ExcPending
if d!=0{goto a
}
if l1<=0{a=b
goto b
}
if c==0{a=b
goto b
}
e=Fn19267(m,c,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
a=e
b:return a
a:return 0
}
func Fn19290(m*base.Module,l0 int32,l1 int32,l2 float64)int32{var b,c,d,e,f,a int32
b=0
c=Fn19276(m)
d=m.ExcPending
if d!=0{goto a
}
if l1<=0{a=b
goto b
}
if c==0{a=b
goto b
}
e=Fn19267(m,c,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
a=e
b:return a
a:return 0
}
func Fn19291(m*base.Module)int32{var a,c,d,e,b int32
a=Fn19276(m)
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
b=0
c:return b
a:return 0
b:d=Fn19268(m,a)
e=m.ExcPending
if e!=0{goto a
}
b=base.B2i32(d==1)
goto c
}
func Fn19294(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+28)=b
c= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=b
return c
}
func Fn19314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
_=g
b=Fn19355(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c=0
c:return c
a:return 0
b:e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(e))
g=Fn18579(m,l0,f,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=1
goto c
}
func Fn19324(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,f,g,h,i,d int32
_=h
b=0
c=Fn19339(m,b,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
d=b
c:return d
a:return 0
b:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f))
h=Fn18579(m,l0,g,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=1
goto c
}
func Fn19375(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn19388(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=Fn18628(m,l0,9328761)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn18636(m,l0,6,1536,4105,0,l1)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return-1
}
func Fn19395(m*base.Module,l0 int32)int32{var a int32
if l0<1024{return 2
}
if uint32(l0)<4096{return 3
}
if uint32(l0)<8192{a=4
}else{a=5
}
return a
}
func Fn19426(m*base.Module,l0 int32)int32{a:=m.M
var t,u,v,i,w,j,f,c,x,b,k,l,n,y,z,g int32
var h,o,p,q,r,s,d,e int32
_=w
t= *_i32(a,uint32(l0)+4)
if t<=0{goto d
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u))
i=v&1
e:if i==0{goto f
}
w=24142280
if l0==0{goto g
}
f= *_i32(a,uint32(l0)+12)
if f!=0{goto h
}
c=1
i:x= *(*int32)(unsafe.Add(a,_consts[222]))
if f!=x{d=c
goto a
}
b= *_i32(a,uint32(l0)+4)
k= *(*int32)(unsafe.Add(a,_consts[223]))
if k<b{d=c
goto a
}
if f!=0{goto j
}
l= -1
k:if b<k{goto c
}
if b<=0{goto l
}
n=b<<2-4
y= *_i32(a,uint32(l0))
z= *(*int32)(unsafe.Add(a,_consts[224]))
g=n+y
h=z+n
o=b+1
m:p= *_i32(a,uint32(g))
q= *_i32(a,uint32(h))
if uint32(q)<uint32(p){d=c
goto a
}
if uint32(p)<uint32(q){goto c
}
r=4
s=o-1
if 2<=s{g=g-r
h=h-r
o=s
goto m
}
e=0
b:return base.B2i32(0<e)
d:i=0
goto e
f:return 0
g:if l0!=0{goto n
}
j=1
o:e=j
goto b
n:j= -1
goto o
h:c= -1
goto i
a:e=d
goto b
j:l=1
goto k
c:d=l
goto a
l:e=0
goto b
}
func Fn19435(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,28,9128290,213)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=1
*(*int32)(unsafe.Add(b,uint32(a)+16))=0
}else{}
return a
}
func Fn19438(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,28,9128290,213)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=1
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
}else{}
return a
}
func Fn19439(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9128290,478)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9128290,479)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn19463(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+4)
if b!=0{c= *_i32(a,uint32(l0)+32)
return c
}
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+32)
g=m.T0[f].(func(*base.Module,int32)int32)(m,d)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn19476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,b,g,h,d int32
if l0!=0{b=l0
goto a
}
e= *_i32(a,uint32(l1))
c=Fn18739(m,e,15)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if c!=0{b=c
goto a
}
return 0
a:if b==0{goto c
}
g= *_i32(a,uint32(b)+8)
h=Fn19030(m,g)
a=m.M
d=h
d:return d
b:return 0
c:d=0
goto d
}
func Fn19481(m*base.Module){a:=m.M
var b,c int32
b=Fn19029(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
*(*int32)(unsafe.Add(a,_consts[225]))=b
*(*int32)(unsafe.Add(a,_consts[226]))=base.B2i32(b!=0)
return
}
func Fn19508(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d))
e= *_i32(a,uint32(l1))
c= *_i32(a,uint32(e))
return base.B2i32(uint32(c)<uint32(b))-base.B2i32(uint32(b)<uint32(c))
}
func Fn19720(m*base.Module)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,_consts[227]))
if a==0{return 10
}
if a==0{b= -1
}else{d= *(*int32)(unsafe.Add(c,uint32(a)))
b=d
}
return b+10
}
func Fn19725(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b=Fn19715(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return 0
}
d=int32(*_u8(a,uint32(l0)+132))
if d&2==0{return-1
}
e= *_i32(a,uint32(l0)+136)
return e
}
func Fn19780(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e int32
if l1==0{goto a
}
c=Fn37997(m,l1)
d=Fn19781(m,l0,l1,c,l2)
e=m.ExcPending
if e!=0{goto b
}
return d
a:a=Fn19781(m,l0,l1,0,l2)
b=m.ExcPending
if b==0{return a
}
b:return 0
}
func Fn19783(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b,c,d int32
_,_=a,c
if l1!=0{goto a
}
c=Fn19781(m,l0,9294062,5,l2)
d=m.ExcPending
if d!=0{goto b
}
return
a:a=Fn19781(m,l0,9289887,4,l2)
b=m.ExcPending
if b==0{return
}
b:return
}
func Fn19839(m*base.Module,l0 int32)int32{f:=m.M
var a,g,b,c,d,e int32
a= *(*int32)(unsafe.Add(f,uint32(l0)+56))
if a!=0{if a==0{b= -1
}else{g= *(*int32)(unsafe.Add(f,uint32(a)))
b=g
}
c=0
if c<b{d=b
}else{d=c
}
e=d
}else{e=0
}
return e
}
func Fn19872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
*_i32(a,uint32(l0)+12)=l4
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
return
}
func Fn19874(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=103{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[228])))
a=b
}else{a=8646597
}
return a
}
func Fn19886(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,j,k,d,b,l,e,n,o,p,f,g int32
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h))
c= *_i32(a,uint32(i)+4)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j))
d= *_i32(a,uint32(k)+4)
b= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(d)+12)
e=b-l
if e!=0{goto a
}
if b==0{goto b
}
n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(d)+16)
p=Fn37983(m,n,o,b)
a=m.M
f=p
c:g=f
d:return g
a:f=e
goto c
b:g=0
goto d
}
func Fn19919(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,156,9118514,2914)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+148))=0
}else{}
return a
}
func Fn19937(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
Fn18829(m,b,9126223,90)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9126223,91)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn19941(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,a,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+20))
a=d|l1
if l1&1920!=0{b=a|128
}else{b=a
}
*(*int32)(unsafe.Add(c,uint32(l0)+20))=b
return
}
func Fn19947(m*base.Module,l0 int32)int32{e:=m.M
var b,f,a,c,d int32
if l0==0{return 0
}
b= *(*int32)(unsafe.Add(e,uint32(l0)))
if b==0{a= -1
}else{f= *(*int32)(unsafe.Add(e,uint32(b)))
a=f
}
c=0
if c<a{d=a
}else{d=c
}
return d
}
func Fn19955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b,e,f,g,h int32
if l0==0{b=0
}else{c= *_i32(a,uint32(l0)+44)
d= *_i32(a,uint32(c)+4)
b=d
}
if b==0{return 0
}
e= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(b))
g=Fn18001(m,e,f,l2,0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn19993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l4)+4)
e=Fn17025(m,l0,c,l2,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if 0<e{b=2
}else{b=0
}
return b
}
func Fn20009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
if l0!=0{b= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l0))=b
}else{}
if l1!=0{c= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l1))=c
}else{}
return 1
}
func Fn20029(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
if l0!=0{*_i32(a,uint32(l0))=l2+80
}else{}
if l1!=0{*_i32(a,uint32(l1))=l2+72
}else{}
return
}
func Fn20039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,c int32
a=0
*(*int32)(unsafe.Add(d,uint32(l2)))=a
b=l1-5
if uint32(b)<=17{e= *(*int32)(unsafe.Add(d,uint32(b<<2)+uint32(_consts[229])))
c=e
}else{c=a
}
return c
}
func Fn20043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,c int32
a=0
*(*int32)(unsafe.Add(d,uint32(l2)))=a
b=l1-1
if uint32(b)<=21{e= *(*int32)(unsafe.Add(d,uint32(b<<2)+uint32(_consts[230])))
c=e
}else{c=a
}
return c
}
func Fn20048(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,c int32
a=0
*(*int32)(unsafe.Add(d,uint32(l2)))=a
b=l1-1
if uint32(b)<=14{e= *(*int32)(unsafe.Add(d,uint32(b<<2)+uint32(_consts[231])))
c=e
}else{c=a
}
return c
}
func Fn20069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+4)
Fn17981(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn18003(m,l1,9399557,0)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+4)=b
return b
}
a:return 0
}
func Fn20076(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,44,9133150,97)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn20089(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn18827(m,16,9133227,53)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{if l0==0{c=0
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=e
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
}else{}
return a
}
func Fn20094(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+4)
Fn17726(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn20067(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9133227,131)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn20137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20534(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20138(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn20139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20537(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20138(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn20215(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+64)
c= *_i32(a,uint32(l0)+24)
Fn18831(m,b,c<<4,9134719,558)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
Fn18832(m,l0,152)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn20225(m*base.Module,l0 int32){var a,b,c int32
if l0!=0{goto b
}
c:return
b:Fn20215(m,l0+624)
a=m.ExcPending
if a!=0{goto a
}
Fn20533(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn18831(m,l0,848,9134324,327)
c=m.ExcPending
if c==0{goto c
}
a:return
}
func Fn20257(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
var d,e int64
if l2==16{b=l0+16
d= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=e
c=1
}else{c=0
}
return c
}
func Fn20312(m*base.Module,l0 int32,l1 int32){a:=m.M
base.MemoryCopy(m,l0,l1,int32(648))
*_i32(a,uint32(l0)+628)=l0+376
*_i32(a,uint32(l0)+624)=l0+128
return
}
func Fn20375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20534(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20376(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn20377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20537(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20376(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn20389(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn20533(m,l0)
a=m.ExcPending
if a!=0{goto c
}
Fn18831(m,l0,248,9135708,73)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn20400(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn20533(m,l0)
a=m.ExcPending
if a!=0{goto c
}
Fn18831(m,l0,704,9134896,88)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn20421(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a int32
if uint32(l0)<=2{c= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[232])))
d= *(*int32)(unsafe.Add(b,uint32(c)+4))
a=d
}else{a=0
}
return a
}
func Fn20465(m*base.Module,l0 int32,l1 int32){a:=m.M
base.MemoryCopy(m,l0,l1,int32(416))
*_i32(a,uint32(l0)+392)=l0+256
*_i32(a,uint32(l0)+388)=l0+128
return
}
func Fn20468(m*base.Module,l0 int32)int32{var a,b,c int32
a=64
b=Fn20472(m,l0,2,192,a,a,16,24436428)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn20491(m*base.Module,l0 int32)int32{var a,b,c int32
a=64
b=Fn20472(m,l0,2,128,a,a,16,24436380)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn20523(m*base.Module,l0 int32)int32{var a,b int32
a=Fn20472(m,l0,65538,192,64,0,18,24436560)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn20538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+12)
d=Fn20535(m,l0,b,c,l2,l3,l4,1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn20539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+12)
d=Fn20535(m,l0,b,c,l2,l3,l4,0)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn20570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,e,b int32
a=0
d=Fn20569(m,l0,l1,l2,a,a)
c=m.M
e=m.ExcPending
if e!=0{return 0
}
if d!=0{*(*int32)(unsafe.Add(c,uint32(l2)))=0
b=1
}else{b=0
}
return b
}
func Fn20597(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=16842784
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+28)=0
return
}
func Fn20606(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b=Fn20607(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b==0{goto b
}
d= *_i32(a,uint32(l0)+8)
e=Fn17992(m,d,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return base.B2i32(e!=0)
}
a:return 0
b:return 0
}
func Fn20627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if uint32(l3)<16{a=b
goto a
}
d=Fn20624(m,l1,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
if d==0{a=b
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=16
a=1
a:return a
b:return 0
}
func Fn20629(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,92,9120127,24)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(92))
b=a
}else{b=0
}
return b
}
func Fn20633(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,q,o,c,p,r int32
_=r
if l2==0{goto a
}
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+16)
j=i+l2<<3
if uint32(j)<uint32(i){goto b
}
k=h
c: *_i32(a,uint32(l0)+16)=j
*_i32(a,uint32(l0)+20)=k+int32(uint32(l2)>>29)
d= *_i32(a,uint32(l0)+88)
if d!=0{goto d
}
f=l1
b=l2
e:n=int32(uint32(b)>>6)
if n!=0{goto f
}
o=f
c=b
g:if c==0{goto a
}
*_i32(a,uint32(l0)+88)=c
if c==0{goto a
}
base.MemoryCopy(m,l0+24,o,c)
a:p=1
h:if p==0{goto i
}
r=Fn20515(m,l0+92,l1,l2)
a=m.M
return 1
b:k=h+1
goto c
f:Fn20622(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
j:if l2!=0{goto k
}
l:q= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=q+l2
p=1
goto h
d:g=l0+24
l=g+d
if uint32(l2+d|l2)<64{goto j
}
e=64-d
if e!=0{goto m
}
n:Fn20622(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
m:base.MemoryCopy(m,l,l1,e)
goto n
k:base.MemoryCopy(m,l,l1,l2)
goto l
i:return 0
}
func Fn20638(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,188,9120495,61)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(188))
b=a
}else{b=0
}
return b
}
func Fn20644(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-1457
if uint32(a)<=2{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[233])))
b=c
}else{b=0
}
return b
}
func Fn20681(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,360,9119672,73)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn20694(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn18826(m,1,9119767,52)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(e)
c=a
}else{c=0
}
return c
}
func Fn20702(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,96,9119907,24)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(96))
b=a
}else{b=0
}
return b
}
func Fn20721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if uint32(l3)<20{a=b
goto a
}
d=Fn20518(m,l1,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
if d==0{a=b
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=20
a=1
a:return a
b:return 0
}
func Fn20725(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
base.MemoryFill(m,l0+20,int32(0),int32(76))
*_i32(a,uint32(l0)+16)= -1009589776
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
b=Fn20726(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return base.B2i32(b!=0)
}
func Fn20729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if uint32(l3)<28{a=b
goto a
}
d=Fn20710(m,l1,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
if d==0{a=b
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=28
a=1
a:return a
b:return 0
}
func Fn20738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if uint32(l3)<32{a=b
goto a
}
d=Fn20710(m,l1,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
if d==0{a=b
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=32
a=1
a:return a
b:return 0
}
func Fn20744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if uint32(l3)<24{a=b
goto a
}
d=Fn20710(m,l1,l0)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
if d==0{a=b
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=24
a=1
a:return a
b:return 0
}
func Fn20750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,a int32
b=0
if uint32(l3)<48{a=b
}else{d=Fn20715(m,l1,l0)
c=m.M
if d==0{a=b
}else{*(*int32)(unsafe.Add(c,uint32(l2)))=48
a=1
}
}
return a
}
func Fn20759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,a int32
b=0
if uint32(l3)<64{a=b
}else{d=Fn20715(m,l1,l0)
c=m.M
if d==0{a=b
}else{*(*int32)(unsafe.Add(c,uint32(l2)))=64
a=1
}
}
return a
}
func Fn20765(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,a int32
b=0
if uint32(l3)<28{a=b
}else{d=Fn20715(m,l1,l0)
c=m.M
if d==0{a=b
}else{*(*int32)(unsafe.Add(c,uint32(l2)))=28
a=1
}
}
return a
}
func Fn20771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,d,a int32
b=0
if uint32(l3)<32{a=b
}else{d=Fn20715(m,l1,l0)
c=m.M
if d==0{a=b
}else{*(*int32)(unsafe.Add(c,uint32(l2)))=32
a=1
}
}
return a
}
func Fn20780(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
base.MemoryFill(m,l0,a,int32(200))
*(*int32)(unsafe.Add(b,uint32(l0)+396))=a
*(*int32)(unsafe.Add(b,uint32(l0)+376))=a
return
}
func Fn20851(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,108,9120264,18)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(108))
b=a
}else{b=0
}
return b
}
func Fn20854(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20857(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+20))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20859(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+24))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20860(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+28))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20861(m*base.Module,l0 int32){b:=m.M
var a int64
a=0
*(*int64)(unsafe.Add(b,uint32(l0)+24))=a
*(*int64)(unsafe.Add(b,uint32(l0)+16))=a
*(*int64)(unsafe.Add(b,uint32(l0)+8))=a
*(*int64)(unsafe.Add(b,uint32(l0)))=a
return
}
func Fn20865(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+10))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20867(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+14))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20868(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)+18))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn20870(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int64
b= *_i64(a,uint32(l1)+14)
*_i64(a,uint32(l0)+14)=b
c= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=c
d= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=d
return
}
func Fn20905(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-1454
if uint32(a)<=2{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[234])))
b=c
}else{b=0
}
return b
}
func Fn20938(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1==0{return 1
}
if l1&1!=0{return 0
}
a=1
return int32(uint32(l1)>>(uint(a)%32))&a
}
func Fn20940(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1==0{return 1
}
a=0
return base.B2i32(l1&3==a)&base.B2i32(l1&132!=a)
}
func Fn20954(m*base.Module,l0 int32,l1 int32)int32{var b,c,a int32
b=1
if l1==0{a=b
}else{if l1&1!=0{a=b
}else{c=0
a=base.B2i32(l1&2==c)&base.B2i32(l1&132!=c)
}
}
return a
}
func Fn21039(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,260,9128616,47)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21062(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,292,9124374,65)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21077(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,260,9128530,44)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21082(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,44,9118415,1131)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21089(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var c,a,b int32
c= *(*int32)(unsafe.Add(d,uint32(l0)+88))
a=c&61440
if a!=4096{goto a
}
b=base.B2i32(l1==912)
b:return b
a:if a!=0{b=0
goto b
}
return base.B2i32(l1==6)
}
func Fn21118(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+76)
if b&4096!=0{goto a
}
e=Fn18175(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return e
a:c=Fn18177(m,l0,l1)
a=m.M
d=m.ExcPending
if d==0{return c
}
b:return 0
}
func Fn21169(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=b|1
c=Fn17700(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0)+20)=b
return c
}
func Fn21389(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1==0{return 1
}
if l1&135!=0{a=(l1^ -1)&1
}else{a=0
}
return a
}
func Fn21394(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,32,9123217,77)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=2
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21468(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,b,c,d,e int32
a= *(*int32)(unsafe.Add(f,uint32(l0)+4))
b= *(*int32)(unsafe.Add(f,uint32(l1)+4))
c=b-a
if 0<b{d=a-b
}else{d=c
}
if 0<a{e=d
}else{e=c
}
return e
}
func Fn21494(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,12,9129375,56)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=32
b=a
}else{b=0
}
return b
}
func Fn21496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
e=Fn18345(m,b,c,d,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn21498(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
Fn18343(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn18343(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9129375,152)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn21501(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,12,9129375,56)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=56
b=a
}else{b=0
}
return b
}
func Fn21506(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
Fn18402(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn21863(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9129513,138)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn21524(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn21522(m,l0,l1,a+12)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn21532(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,68,9130851,110)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21535(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn21534(m,l0,1)
a=m.ExcPending
if a!=0{goto c
}
Fn18829(m,l0,9130851,123)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn21573(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,28,9130974,68)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21591(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,48,9131056,146)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21610(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,28,9130730,71)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21619(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,48,9130689,87)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21628(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,40,9130811,75)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21637(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,48,9130650,334)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21653(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,28,9130394,132)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn21673(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn21672(m,l0)
a=m.ExcPending
if a!=0{goto c
}
Fn18829(m,l0,9131015,384)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn21715(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+36)
if b!=0{goto a
}
b:Fn18829(m,l0,9126436,74)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn18832(m,b,32)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn21741(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a=0
if l1==a{b=a
}else{if l0==0{b=a
}else{*(*int32)(unsafe.Add(c,uint32(l0)+4))=l1+8
b=1
}
}
return b
}
func Fn21748(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a int32
if l1==4{c= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(l0)))=0
a=c
}else{a=0
}
return a
}
func Fn21758(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=base.B2i32(l0&132!=0)
if l0&3!=0{b=a|2
}else{b=a
}
c= *(*int32)(unsafe.Add(d,uint32(b<<2)+uint32(_consts[235])))
return c
}
func Fn21784(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=base.B2i32(l0&132!=0)
if l0&3!=0{b=a|2
}else{b=a
}
c= *(*int32)(unsafe.Add(d,uint32(b<<2)+uint32(_consts[236])))
return c
}
func Fn21813(m*base.Module,l0 int32)int32{var a,b int32
if l0==12{a=9328844
}else{a=0
}
if l0==11{b=9275818
}else{b=a
}
return b
}
func Fn21873(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,c,d,a int32
b=0
if l0==b{a=b
}else{c=1
if l1&c==0{a=c
}else{d= *(*int32)(unsafe.Add(e,uint32(l0)+8))
a=base.B2i32(d!=0)
}
}
return a
}
func Fn21894(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,b,c int32
if l0!=0{goto c
}
c=0
d:return c
c:if l1&3==0{goto e
}
a=0
if l1&3==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+144))
if e==0{b=a
goto a
}
if l1&1!=0{goto f
}
b:b=1
a:c=b
goto d
e:return 1
f:f= *(*int32)(unsafe.Add(d,uint32(l0)+148))
if f==0{b=a
goto a
}
goto b
goto b
}
func Fn21955(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9121716,734)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9121716,735)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn21980(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+16)
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9121947,750)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn21981(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c=0
if l1!=4{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(d)+88))
if e&61440!=0{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l0)))=0
a=d
}
}
return a
}
func Fn22001(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,b,c int32
if l0!=0{goto c
}
c=0
d:return c
c:if l1&3==0{goto e
}
a=0
if l1&3==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(l0)+128))
if e==0{b=a
goto a
}
if l1&1!=0{goto f
}
b:b=1
a:c=b
goto d
e:return 1
f:f= *(*int32)(unsafe.Add(d,uint32(l0)+140))
if f==0{b=a
goto a
}
goto b
goto b
}
func Fn22039(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn18832(m,l0+296,64)
a=m.ExcPending
if a!=0{goto c
}
Fn18829(m,l0,9127607,81)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn22049(m*base.Module,l0 int32){var a,b int32
if l0!=0{goto a
}
b:return
a:Fn18832(m,l0+152,32)
a=m.ExcPending
if a!=0{goto c
}
Fn18829(m,l0,9127607,81)
b=m.ExcPending
if b==0{goto b
}
c:return
}
func Fn22063(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn22058(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn20064(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9120084,84)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn22073(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18030(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn20064(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9120041,61)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn22105(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,256,9120172,55)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn22117(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,144,9119813,64)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn22139(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
Fn19031(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn18829(m,l0,9130260,875)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn22144(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22138(m,l0,l1,l2,14934,14935,14936,14937,14938,14939)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22164(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22138(m,l0,l1,l2,14955,14956,14957,14958,14959,14960)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22138(m,l0,l1,l2,14971,14972,14973,14974,14975,14976)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22189(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+140)
Fn18832(m,b+16,64)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn18832(m,b+80,64)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+136)=0
return 1
}
a:return 0
}
func Fn22219(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,a int32
b=1
if l0==0{a=b
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+40))
if c==0{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(c)))
a=base.B2i32(e==1)
}
}
return a
}
func Fn22220(m*base.Module,l0 int32){b:=m.M
var a int32
if l0==0{}else{a= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if a==0{}else{}
}
return
}
func Fn22224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1))=d
b= *_i32(a,uint32(l0)+28)
if uint32(b)<uint32(l4){c=b
}else{c=l4
}
return c
}
func Fn22239(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l0==a{b=a
goto a
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+16)))
if d&1!=0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+340))
f=Fn17992(m,e,l1,l2)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn22248(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=24507632
c:return a
b:b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+16)))
if b&2==0{a=24507600
goto c
}
goto a
goto a
}
func Fn22261(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=0
c:return a
b:b= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if b==32768{a=24507712
goto c
}
goto a
goto a
}
func Fn22328(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=0
c:return a
b:b= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if b==32768{a=24509616
goto c
}
goto a
goto a
}
func Fn22397(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,c,e,f,b int32
a=0
if l0==a{b=a
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+12))
if c==0{b=a
goto a
}
e=Fn18463(m,c,l1,l2)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
a:return b
b:return 0
}
func Fn22398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var a,c,e,f,b int32
a=0
if l0==a{b=a
goto a
}
c= *(*int32)(unsafe.Add(d,uint32(l0)+12))
if c==0{b=a
goto a
}
e=Fn18464(m,c,l1,l2,l3)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
a:return b
b:return 0
}
func Fn22423(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=24511616
c:return a
b:b= *(*int32)(unsafe.Add(c,uint32(l0)+580))
if b==32768{a=24511472
goto c
}
goto a
goto a
}
func Fn22459(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=24515152
c:return a
b:b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+16)))
if b&2==0{a=24515008
goto c
}
goto a
goto a
}
func Fn22472(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if l0!=0{goto b
}
a:a=0
c:return a
b:b= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if b==32768{a=24515344
goto c
}
goto a
goto a
}
func Fn22534(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+164)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(c)+16)
e=Fn17304(m,d)
a=m.M
f=base.I32_div_s(e+7,int32(8))
Fn18832(m,b,f)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return
}
func Fn22586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c==2{goto a
}
a=0
b:return a
a:d=Fn22590(m,l0,l1,l2,l3)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn22587(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
Fn18831(m,b,c,9133288,31)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
Fn18829(m,l0,9133288,32)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn22600(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,36,9128357,59)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn22615(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,4296,9129197,43)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(4296))
b=a
}else{b=0
}
return b
}
func Fn22634(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,264,9134741,44)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(264))
b=a
}else{b=0
}
return b
}
func Fn22674(m*base.Module,l0 int32)int32{var a,b,c int32
a=64
b=Fn20472(m,l0,2,192,a,a,16,24532984)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn22676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,h,w,i,e,x,y,z,f,j,A,B,C,D,E int32
var F,G,H,I,J,K,L,k,N,g,l,n,o,O,P,p int32
var d,Q,Z,aa,ab,q,R,S,c,ac,r,s,T,b,t,ad int32
var ae,af,U,V,W,ag,X,Y int32
var ah,ai int64
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l1)+4)
h=4
w=(u^int32(uint32(v)>>(uint(h)%32)))&252645135
i=w<<(uint(h)%32)^v
e=18
x= -859045888
y=(i<<(uint(e)%32)^i)&x
z=int32(uint32(y)>>(uint(e)%32))|y^i
f=1
j=u^w
A=(j<<(uint(e)%32)^j)&x
B=int32(uint32(A)>>(uint(e)%32))|A^j
C=1431655765
D=(int32(uint32(z)>>(uint(f)%32))^B)&C
E=D^B
F=8
G=D<<(uint(f)%32)^z
H=(int32(uint32(E)>>(uint(F)%32))^G)&16711935
I=H^G
J=H<<(uint(F)%32)^E
K=(int32(uint32(I)>>(uint(f)%32))^J)&C
L=K^J
k=K<<(uint(f)%32)^I
N=16
g=l0+128
l=int32(uint32(L)>>(uint(h)%32))&251658240|k&65280|k<<(uint(N)%32)&16711680|int32(uint32(k)>>(uint(N)%32))&255
n=L
o=0
for{O=1
P=O<<(uint(o)%32)&33027
if P!=0{p=O
}else{p=2
}
d=int32(uint32(l)>>(uint(p)%32))
Q=2
Z= *_i32(a,uint32((int32(uint32(d)>>7)&3|int32(uint32(d)>>8)&60)<<(uint(Q)%32))+uint32(_consts[237]))
aa= *_i32(a,uint32(d&63<<(uint(Q)%32))+uint32(_consts[238]))
ab= *_i32(a,uint32(int32(uint32(d)>>13)&252)+uint32(_consts[239]))
if P!=0{q=27
}else{q=26
}
R=int32(int64(d)|int64(l<<(uint(q)%32)))
S=48
c=2
ac= *_i32(a,uint32((int32(uint32(d)>>21)&15|int32(uint32(R)>>22)&S)<<(uint(c)%32))+uint32(_consts[240]))
r=Z|aa|ab|ac
s=16
T=268435455
b=int32(uint32(n&T)>>(uint(p)%32))
t=6
ad= *_i32(a,uint32((int32(uint32(b)>>(uint(t)%32))&3|int32(uint32(b)>>7)&60)<<(uint(c)%32))+uint32(_consts[241]))
ae= *_i32(a,uint32(b&63<<(uint(c)%32))+uint32(_consts[242]))
af= *_i32(a,uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&S)<<(uint(c)%32))+uint32(_consts[243]))
U=int32(int64(b)|int64(n<<(uint(q)%32)))
V=20
W=1
ag= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&224|(int32(uint32(b)>>(uint(V)%32))&W|int32(uint32(b)>>21)&t)<<(uint(c)%32))+uint32(_consts[244]))
X=ad|ae|af|ag
*_i32(a,uint32(g))=base.I32_rotl(r<<(uint(s)%32),c)|X&65535<<(uint(c)%32)
*_i32(a,uint32(g+4))=(r&67043328|int32(uint32(X)>>(uint(s)%32)))<<(uint(t)%32)|int32(uint32(r)>>26)
Y=o+W
if Y!=s{g=g+8
l=R&T
n=U
o=Y
continue
}
break
break
}
ah= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+256)=ah
ai= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+384)=ai
return 1
}
func Fn22680(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,344,9134575,42)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(344))
b=a
}else{b=0
}
return b
}
func Fn22699(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,392,9135405,52)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(392))
b=a
}else{b=0
}
return b
}
func Fn22700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20534(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn22701(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20537(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn22701(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22724(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,392,9135004,45)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(392))
b=a
}else{b=0
}
return b
}
func Fn22725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20534(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20531(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20537(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn20531(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22732(m*base.Module,l0 int32)int32{var a,b int32
if l0==0{return 0
}
a=Fn18843(m,l0,680,9134790,82)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20534(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn22734(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,c,d,e,f,b int32
a=0
c=Fn20537(m,l0,l1,l2,l3,l4,a)
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=a
c:return b
a:return 0
b:e=Fn22734(m,l0,l5)
f=m.ExcPending
if f!=0{goto a
}
b=e
goto c
}
func Fn22750(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,256,9132774,41)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(256))
b=a
}else{b=0
}
return b
}
func Fn22772(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,92,9120219,24)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(92))
b=a
}else{b=0
}
return b
}
func Fn22790(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,168,9119723,24)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(168))
b=a
}else{b=0
}
return b
}
func Fn22794(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a=Fn18827(m,40,9135620,110)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(c,uint32(a)))=l0
b=a
}else{b=0
}
return b
}
func Fn22916(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+17))
if b&144!=0{goto a
}
b:d=4
*_u16(a,uint32(l0)+16)=uint16(d)
*_i64(a,uint32(l0))=l1
return
a:Fn22918(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn22996(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=d
b=1
*_i32(a,uint32(l0)+20)=b
c= *_i32(a,uint32(l0))
d=Fn22917(m,c,8812240,0,b,-1)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn22998(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+17))
if c&144!=0{Fn22918(m,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e=1
*_u16(a,uint32(b)+16)=uint16(e)
return
}
func Fn23011(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+8)
c=int32(*_i16(a,uint32(b)+16))
if 0<=c{d=Fn23012(m,l0,24)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
f= *_i32(a,uint32(b)+8)
return f
}
func Fn23015(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+120))
if d==0{b=a
}else{e=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+144)))
b=e
}
}
return b
}
func Fn23069(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if d==0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
b=e
}
}
return b
}
func Fn23100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{l:=m.M
var b,c,d,e,g,h,i,f,j,a,k int32
if l1<l3{goto b
}
b=l3
c:c=0
if b==c{a=c
goto a
}
d=l2
e=l4
g=b
d:h=int32(*(*uint8)(unsafe.Add(l,uint32(d))))
i=int32(*(*uint8)(unsafe.Add(l,uint32(e))))
if h==i{goto e
}
a=h-i
a:if a!=0{goto f
}
k=l1-l3
g:return k
b:b=l1
goto c
e:f=1
j=g-f
if j!=0{d=d+f
e=e+f
g=j
goto d
}
a=c
goto a
f:k=a
goto g
}
func Fn23140(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
_=f
c= *_i32(a,uint32(l0)+36)
d= *_i32(a,uint32(c))
b= *_i32(a,uint32(d)+12)
e=Fn14285(m,b,0)
a=m.M
if e!=0{f=Fn14286(m,b,0)
a=m.M
}else{}
return
}
func Fn23144(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l2
d=Fn14064(m,l0,l1,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn23158(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,c int32
var d int64
b= *_i32(a,uint32(l0)+4)
d= *_i64(a,uint32(b))
if l1<=d{*_i64(a,uint32(b))=l1
c=0
}else{c=11
}
return c
}
func Fn23202(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,g,k,h,l,n,d,o,e,p,i,q,r,j,f,s int32
var t,u,v,w,x,z,y,c,A,B int32
b=l1+4
g=int32(*_u8(a,uint32(b)))
k=base.I32_extend8_s(g)
if 0<=k{*_i64(a,uint32(l2))=base.I64_extend_i32_u(g)
c=1
}else{h=int32(*_i8(a,uint32(b)+1))
if 0<=h{*_i64(a,uint32(l2))=base.I64_extend_i32_u(h)&255|base.I64_extend_i32_u(k)&127<<7
c=2
}else{l=h&255
n=int32(*_i8(a,uint32(b)+2))
d=(n&127|g<<14)&2080895
if 0<=n{*_i64(a,uint32(l2))=base.I64_extend_i32_u(d|l<<7&16256)
c=3
}else{o=int32(*_i8(a,uint32(b)+3))
e=(o&127|l<<14)&2080895
if 0<=o{*_i64(a,uint32(l2))=base.I64_extend_i32_u(e|d<<7)
c=4
}else{p=int32(*_u8(a,uint32(b)+4))
i=p|d<<14
q=base.I32_extend8_s(p)
if 0<=q{*_i64(a,uint32(l2))=base.I64_extend_i32_u(i|e<<7)|base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
c=5
}else{r=int32(*_i8(a,uint32(b)+5))
j=r&255|e<<14
f=e|d<<7
if 0<=r{*_i64(a,uint32(l2))=base.I64_extend_i32_u(j|i<<7&266354560)|base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
c=6
}else{s=int32(*_i8(a,uint32(b)+6))
t=s&255|i<<14
if 0<=s{u=7
*_i64(a,uint32(l2))=base.I64_extend_i32_u(t&-266354561|j<<(uint(u)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(f)>>11))<<32
c=u
}else{v=int32(*_i8(a,uint32(b)+7))
w=v&255|j<<14
x=t&2080895
if 0<=v{*_i64(a,uint32(l2))=base.I64_extend_i32_u(w&-266354561|x<<7)|base.I64_extend_i32_u(int32(uint32(f)>>4))<<32
c=8
}else{z=int32(*_u8(a,uint32(b)+8))
y=15
*_i64(a,uint32(l2))=base.I64_extend_i32_u(w<<8&532709120|(z|x<<(uint(y)%32)))|base.I64_extend_i32_u(int32(uint32(q)>>3)&y|f<<4)<<32
c=9
}
}
}
}
}
}
}
}
A=0
*_u16(a,uint32(l2)+16)=uint16(A)
*_i64(a,uint32(l2)+8)=0
B=c+4
*_u16(a,uint32(l2)+18)=uint16(B)
return
}
func Fn23244(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+17))
if b&144!=0{goto a
}
b:d=4
*_u16(a,uint32(l0)+16)=uint16(d)
return
a:Fn22918(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn23254(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+212)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(b)+212)=l0
return
}
func Fn23431(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
if l1!=0{goto a
}
c= *_i32(a,uint32(l0))
Fn23325(m,c,l2)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
return l1
a: *_i32(a,uint32(l1)+56)=l2
Fn23432(m,l0,l1)
a=m.M
b=m.ExcPending
if b==0{return l1
}
b:return 0
}
func Fn23683(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d int32
var c,e int64
b= *_i32(a,uint32(l0)+24)
c= *_i64(a,uint32(b)+8)
if c!=0{d= *_i32(a,uint32(l1)+24)
e=int64(*_i32(a,uint32(d)))
*_i64(a,uint32(b)+8)=c-e
}else{}
return
}
func Fn23690(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l1)))
if b==169{c=int32(*_u8(a,uint32(l1)+2))
d=int32(*_u8(a,uint32(l0)+24))
e=c+d
*_u8(a,uint32(l1)+2)=uint8(e)
}else{}
return 0
}
func Fn23708(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
d=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if d!=172{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+6)))
if e&16!=0{a=c
}else{f=0
*(*uint16)(unsafe.Add(b,uint32(l0)+20))=uint16(f)
a=2
}
}
return a
}
func Fn23735(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+7)))
if c&32!=0{d=0
*(*uint16)(unsafe.Add(b,uint32(l0)+20))=uint16(d)
a=2
}else{a=1
}
return a
}
func Fn23855(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
c=int32(*(*uint16)(unsafe.Add(b,uint32(l1)+6)))
if c&1056!=0{goto a
}
Fn23699(m,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{goto b
}
a=0
c:return a
a:a=1
goto c
b:return 0
}
func Fn23972(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l2))
Fn23002(m,l0,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
b= *_i32(a,uint32(l0))
e=73
*_u8(a,uint32(b)+19)=uint8(e)
f=int32(*_u16(a,uint32(b)+16))
g=f|2048
*_u16(a,uint32(b)+16)=uint16(g)
return
}
func Fn24036(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+160)=l0+8
c=Fn24012(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e)+160)=0
return c
}
func Fn24037(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+20)
c=Fn24038(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e)+120)=0
return c
}
func Fn24042(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
a=Fn24012(m,l0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a==0{*(*int32)(unsafe.Add(b,uint32(l0)+32))=l1+1
}else{}
return a
}
func Fn24158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b int32
if l1&1==0{b= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=b+1
}else{}
return 0
}
func Fn24244(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
b=0
*_u8(a,uint32(l0)+24)=uint8(b)
c= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=b
d=Fn23062(m,c)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return 0
}
func Fn24272(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+12)=640
*_i32(a,uint32(l0)+4)=16384
return
}
func Fn24279(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{return 1
}
c= *(*int32)(unsafe.Add(b,uint32(a)+8))
d= *(*int32)(unsafe.Add(b,uint32(a)+12))
return base.B2i32(uint32(d)<=uint32(c))
}
func Fn24312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e int32
if l0!=0{b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+32)
d=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0,l4)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
*_i32(a,uint32(l4))=0
return 55
}
func Fn24373(m*base.Module,l0 int32){b:=m.M
var a,c,d,e int32
if l0!=0{goto a
}
b:return
a:a=l0
c:c= *(*int32)(unsafe.Add(b,uint32(a)+28))
d= *(*int32)(unsafe.Add(b,_consts[245]))
m.T0[d].(func(*base.Module,int32))(m,a)
b=m.M
e=m.ExcPending
if e!=0{goto d
}
if c!=0{a=c
goto c
}
goto b
d:return
}
func Fn24376(m*base.Module,l0 int32)int32{a:=m.M
var n,bf,aI,ad,ae,bg,d,af,aJ,C,aK,ag,D,p,q,y int32
var aL,aM,E,aN,ah,ai,aj,ak,F,al,aO,bh,G,bi,aP,c int32
var am,j,e,aQ,aR,g,f,bj,an,H,aS,bk,ao,I,aT,bl int32
var ap,J,aU,bm,aV,aq,ar,aW,K,z,bn,as,L,bo,at,N int32
var bp,au,O,bq,aX,av,aY,P,Q,r,s,t,br,aZ,a0,h int32
var i,k,A,bs,aw,a1,ax,a2,u,v,R,S,T,a3,U,a4 int32
var V,ay,az,W,aA,aB,a5,bt,l,X,w,B,bu,o,x,aC int32
var a6,aD,Y,Z,aa,a7,a8,bv,ab,a9,bw,ba,bx,bb,by,aE int32
var aF,aG,bc,ac,bz,bA,aH,bd,b int32
var be,bB,bC int64
n=0
bf=m.G0
aI=16
ad=bf-aI
m.G0=ad
ae=ad+12
bg=m.G0
d=bg-aI
m.G0=d
switch n{case 0:goto q
case 1:goto r
default:b= -1
}
a:m.G0=d+16
m.G0=ad+16
return base.B2i32(0<b)
r:be=0
*_i64(a,uint32(d)+8)=be
*_i64(a,uint32(d))=be
G=int32(*_u8(a,uint32(l0)))
if G==0{b=G
goto a
}
if G==58{goto s
}
aP=l0
t:c=aP
am=G
j=n
e=n
u:aQ=255
aR=am&aQ
g=j+d
if uint32((am-48)&aQ)<10{goto k
}
f=0
switch aR-46{case 0:h=f
i=c
k=e
goto b
default:b=f
goto a
case 12:goto v
case 19,20,21,22,23,24,51,52,53,54,55,56:goto k
}
q:af=0
*_u8(a,uint32(d))=uint8(af)
aJ=int32(*_u8(a,uint32(l0)))
if aJ==af{b=af
goto a
}
C=aJ
aK=n
ag=l0+1
D=n
p=d
q=n
w:if uint32((C-48)&255)<=9{goto x
}
ah=0
if C&255!=46{b=ah
goto a
}
if D==0{b=ah
goto a
}
if q==4{b=ah
goto a
}
ai=0
*_u8(a,uint32(p)+1)=uint8(ai)
aj=ai
ak=p+1
F=q
al=ai
l:aO=int32(*_u8(a,uint32(ag)))
if aO!=0{C=aO
aK=aj
ag=ag+1
D=al
p=ak
q=F
goto w
}
if F<4{b=0
goto a
}
bh= *_i32(a,uint32(d))
*_i32(a,uint32(ae))=bh
b=1
goto a
x:y=0
aL=aK&255
if base.B2i32(aL==y)&base.B2i32(D!=y)!=0{b=y
goto a
}
aM=255
E=aL*10+C&aM-48
if uint32(aM)<uint32(E){b=y
goto a
}
*_u8(a,uint32(p))=uint8(E)
if D!=0{aj=E
ak=p
F=q
al=1
goto l
}
if 3<q{b=y
goto a
}
aN=1
aj=E
ak=p
F=q+aN
al=aN
goto l
g:bB= *_i64(a,uint32(d)+8)
*_i64(a,uint32(ae)+8)=bB
bC= *_i64(a,uint32(d))
*_i64(a,uint32(ae))=bC
b=1
goto a
d:b=0
goto a
s:bi=int32(*_u8(a,uint32(l0)+1))
if bi!=58{goto d
}
aP=l0+1
goto t
h:if x!=0{goto y
}
if o==16{goto g
}
goto d
z:o=j
x=j+d
goto h
e:if 14<uint32(j){goto d
}
bu=int32(uint32(w)>>8)
*_u8(a,uint32(g))=uint8(bu)
*_u8(a,uint32(g+1))=uint8(w)
o=j+2
x=B
goto h
i:w=X
B=g
goto e
b:if 12<uint32(j){b=h
goto a
}
A=0
bs=m.G0
aw=bs-16
*_u8(a,uint32(aw)+12)=uint8(A)
a1=int32(*_u8(a,uint32(i)))
if a1==A{l=A
goto c
}
ax=i+1
a2=A
u=A
v=aw+12
R=n
S=a1
A:if uint32((S-48)&255)<=9{goto B
}
V=0
if R==V{l=V
goto c
}
if S!=46{l=V
goto c
}
if u==4{l=V
goto c
}
ay=0
*_u8(a,uint32(v)+1)=uint8(ay)
az=ay
W=u
aA=v+1
aB=ay
m:a5=int32(*_u8(a,uint32(ax)))
if a5!=0{ax=ax+1
a2=az
u=W
v=aA
R=aB
S=a5
goto A
}
if W<4{l=0
goto c
}
bt= *_i32(a,uint32(aw)+12)
*_i32(a,uint32(g))=bt
l=1
c:if l==0{b=h
goto a
}
o=j+4
x=k
goto h
C:if aY!=46{b=f
goto a
}
h=f
i=z
k=g
goto b
f:if 14<uint32(j){goto d
}
br=int32(uint32(r)>>8)
*_u8(a,uint32(g))=uint8(br)
*_u8(a,uint32(g+1))=uint8(r)
aZ=j+2
a0=int32(*_u8(a,uint32(s)))
if a0!=0{c=s
am=a0
j=aZ
e=t
goto u
}
o=aZ
x=t
goto h
v:if e!=0{b=f
goto a
}
K=int32(*_u8(a,uint32(c)+1))
if K==0{goto z
}
z=c+1
if uint32((K-48)&255)<10{goto n
}
switch K&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto n
}
k:bj=int32(*_u8(a,uint32(aR)+uint32(_consts[246])))
an=bj&15
H=int32(*_u8(a,uint32(c)+1))
if H==0{w=an
B=e
goto e
}
if uint32((H-48)&255)<10{goto D
}
aS=0
switch H&255-46{case 0:h=aS
i=c
k=e
goto b
default:b=aS
goto a
case 12:r=an
s=c+2
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
D:bk=int32(*_u8(a,uint32(H)+uint32(_consts[246])))
ao=bk&15|an<<4
I=int32(*_u8(a,uint32(c)+2))
if I==0{w=ao
B=e
goto e
}
if uint32((I-48)&255)<10{goto E
}
aT=0
switch I&255-46{case 0:h=aT
i=c
k=e
goto b
default:b=aT
goto a
case 12:r=ao
s=c+3
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
E:bl=int32(*_u8(a,uint32(I)+uint32(_consts[246])))
ap=bl&15|ao<<4
J=int32(*_u8(a,uint32(c)+3))
if J==0{w=ap
B=e
goto e
}
if uint32((J-48)&255)<10{goto F
}
aU=0
switch J&255-46{case 0:h=aU
i=c
k=e
goto b
default:b=aU
goto a
case 12:r=ap
s=c+4
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
F:bm=int32(*_u8(a,uint32(J)+uint32(_consts[246])))
aV=bm&15|ap<<4
aq=int32(*_u8(a,uint32(c)+4))
if aq==0{w=aV
B=e
goto e
}
ar=0
if uint32((aq-48)&255)<10{b=ar
goto a
}
aW=aq&255
if aW==58{goto G
}
if aW==46{h=ar
i=c
k=e
goto b
}
b=ar
goto a
G:r=aV
s=c+5
t=e
goto f
n:bn=int32(*_u8(a,uint32(K)+uint32(_consts[246])))
as=bn&15
L=int32(*_u8(a,uint32(c)+2))
if L==0{X=as
goto i
}
if uint32((L-48)&255)<10{goto o
}
switch L&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto H
case 19,20,21,22,23,24,51,52,53,54,55,56:goto o
}
j:r=P
s=Q
t=g
goto f
H:P=as
Q=c+3
goto j
o:bo=int32(*_u8(a,uint32(L)+uint32(_consts[246])))
at=bo&15|as<<4
N=int32(*_u8(a,uint32(c)+3))
if N==0{X=at
goto i
}
if uint32((N-48)&255)<10{goto I
}
switch N&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto J
case 19,20,21,22,23,24,51,52,53,54,55,56:}
I:bp=int32(*_u8(a,uint32(N)+uint32(_consts[246])))
au=bp&15|at<<4
O=int32(*_u8(a,uint32(c)+4))
if O==0{X=au
goto i
}
if uint32((O-48)&255)<10{goto p
}
switch O&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto K
case 19,20,21,22,23,24,51,52,53,54,55,56:goto p
}
J:P=at
Q=c+4
goto j
p:bq=int32(*_u8(a,uint32(O)+uint32(_consts[246])))
aX=bq&15|au<<4
av=int32(*_u8(a,uint32(c)+5))
if av==0{X=aX
goto i
}
if uint32((av-48)&255)<10{b=f
goto a
}
aY=av&255
if aY!=58{goto C
}
P=aX
Q=c+6
goto j
K:P=au
Q=c+5
goto j
B:T=0
a3=a2&255
if R&base.B2i32(a3==T)!=0{l=T
goto c
}
U=S+a3*10-48
if 255<uint32(U){l=T
goto c
}
*_u8(a,uint32(v))=uint8(U)
if R!=0{az=U
W=u
aA=v
aB=1
goto m
}
if 3<u{l=T
goto c
}
a4=1
az=U
W=u+a4
aA=v
aB=a4
goto m
y:if o==16{goto d
}
aC=o+d-x
if aC<=0{goto g
}
a6=aC&3
aD=o+d
if uint32(x-aD)<=4294967292{goto L
}
aF=1
M:aG=d-aF+16
bc=a6
ac=aD-aF
N:bz=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(aG))=uint8(bz)
bA=0
*_u8(a,uint32(ac))=uint8(bA)
aH=1
bd=bc-aH
if bd!=0{aG=aG-aH
bc=bd
ac=ac-aH
goto N
}
goto g
L:Y= -1
O:Z=Y+d
aa=Y+(aD-4)
a7=4
a8=aa+a7
bv=int32(*_u8(a,uint32(a8)))
*_u8(a,uint32(Z+16))=uint8(bv)
ab=0
*_u8(a,uint32(a8))=uint8(ab)
a9=aa+3
bw=int32(*_u8(a,uint32(a9)))
*_u8(a,uint32(Z+15))=uint8(bw)
*_u8(a,uint32(a9))=uint8(ab)
ba=aa+2
bx=int32(*_u8(a,uint32(ba)))
*_u8(a,uint32(Z+14))=uint8(bx)
*_u8(a,uint32(ba))=uint8(ab)
bb=aa+1
by=int32(*_u8(a,uint32(bb)))
*_u8(a,uint32(Z+13))=uint8(by)
*_u8(a,uint32(bb))=uint8(ab)
aE=Y-a7
if aC&2147483644+aE!= -1{Y=aE
goto O
}
if a6==0{goto g
}
aF=0-aE
goto M
}
func Fn24408(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if l0==0{return 0
}
a= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if a!=0{b=a+340
}else{b=0
}
return b
}
func Fn24439(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:Fn24438(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[245]))
m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn24488(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+288)
if b!=0{c=0
*_u8(a,uint32(b))=uint8(c)
}else{}
d= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=d& -17
return
}
func Fn24493(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=15{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[247])))
a=b
}else{a=9335841
}
return a
}
func Fn24505(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+4)
if uint32(l1)<uint32(c){d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d+l1<<2))
b=e
}else{b=0
}
return b
}
func Fn24510(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e int32
if l1==0{goto a
}
c=Fn37997(m,l1)
d=Fn24509(m,l0,l1,c)
e=m.ExcPending
if e!=0{goto b
}
return d
a:a=Fn24509(m,l0,l1,0)
b=m.ExcPending
if b==0{return a
}
b:return 0
}
func Fn24514(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-8
if uint32(a)<=24{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[248])))
b=c
}else{b=9844351
}
return b
}
func Fn24528(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l1&15)+uint32(_consts[249])))
*_u8(a,uint32(l0)+1)=uint8(b)
c=int32(*_u8(a,uint32(int32(uint32(l1)>>4))+uint32(_consts[249])))
*_u8(a,uint32(l0))=uint8(c)
return
}
func Fn24539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{j:=m.M
var a,b,c,f,g,h,d,i,e int32
if l1!=l3{goto b
}
a=0
if l1==a{e=a
goto a
}
b=l0
c=l2
f=l1
c:g=int32(*(*uint8)(unsafe.Add(j,uint32(b))))
h=int32(*(*uint8)(unsafe.Add(j,uint32(c))))
if g==h{goto d
}
e=g-h
a:if e==0{return 1
}
b:return 0
d:d=1
i=f-d
if i!=0{b=b+d
c=c+d
f=i
goto c
}
e=a
goto a
}
func Fn24542(m*base.Module)int32{b:=m.M
var d,a,e,c int32
d= *(*int32)(unsafe.Add(b,_consts[250]))
a=m.T0[d].(func(*base.Module,int32,int32)int32)(m,1,24)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{c=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int64)(unsafe.Add(b,uint32(a)))=0
}else{}
return a
}
func Fn24564(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l1)+uint32(_consts[251]))
if b!=0{goto a
}
b:return
a:Fn25769(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l1)+uint32(_consts[251]))=0
goto b
}
return
}
func Fn24569(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2105)))
if b==4{a=4
}else{a=0
}
return a
}
func Fn24680(m*base.Module,l0 int32){a:=m.M
var b int64
base.MemoryFill(m,l0,int32(0),int32(368))
b=0
*_i64(a,uint32(l0)+72)=b
*_i32(a,uint32(l0)+360)=1
*_i64(a,uint32(l0)+80)=b
return
}
func Fn24712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
var d int64
c= *_i32(a,uint32(l1)+8)
d=0
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)= -1
b=c+44
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+24)=1024
*_i32(a,uint32(b)+28)=2
*_i32(a,uint32(b)+20)=1
return 0
}
func Fn24720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(c)+16)
if b==0{return 0
}
d= *_i32(a,uint32(b)+360)
return base.B2i32(d==268435457)
}
func Fn24729(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=Fn24728(m,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn24732(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:Fn25153(m,l0+96)
a=m.M
b=m.ExcPending
if b!=0{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[245]))
m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn24745(m*base.Module,l0 int32){a:=m.M
var e,d,b,c,g,h,f,i int32
var j int64
e= *_i32(a,uint32(l0)+20)
if e==0{}else{d= *_i32(a,uint32(l0)+4)
if d== -1{}else{b=e+48
c=int32(uint32(d)>>6)
g= *_i32(a,uint32(b)+4)
if uint32(g)<=uint32(c){}else{h= *_i32(a,uint32(b))
f=h+c<<3
j= *_i64(a,uint32(f))
*_i64(a,uint32(f))=j|int64(1)<<(uint(base.I64_extend_i32_u(d))%64)
i= *_i32(a,uint32(b)+8)
if uint32(i)<=uint32(c){}else{*_i32(a,uint32(b)+8)=c
}
}
}
}
return
}
func Fn24772(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+20)
if b==0{goto a
}
c= *_i32(a,uint32(b)+280)
if c==0{goto a
}
Fn24785(m,l0,1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn24789(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+12)=131072
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+16)=0
b=int32(*_u8(a,uint32(l0)+20))
c=b&254
*_u8(a,uint32(l0)+20)=uint8(c)
return
}
func Fn24809(m*base.Module,l0 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+1232)=b
*_i64(a,uint32(l0)+1128)=b
c=int32(*_u8(a,uint32(l0)+1564))
d=c&249
*_u8(a,uint32(l0)+1564)=uint8(d)
return
}
func Fn24810(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
if l1==0{b=0
*_i64(a,uint32(l0)+1584)=b
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1592)=b
}else{}
return
}
func Fn24813(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,z,l,A,e,f,B,C,g,n,o,D,h,p int64
var i,d,j,q,r,s,t,u,v int64
var b,E,c,F,G,H,k int32
if l1!=0{goto c
}
d:return
c:w= *_i64(a,uint32(l0)+1240)
*_i64(a,uint32(l0)+1240)=w+base.I64_extend_i32_u(l1)
b=l0+1256
E=m.G0
c=E-16
m.G0=c
F=int32(*_u8(a,uint32(b)+72))
if F&1!=0{goto b
}
x= *_i64(a,uint32(b)+16)
if x==0{goto b
}
Fn25425(m,c)
a=m.M
y= *_i64(a,uint32(b)+56)
z= *_i64(a,uint32(c))
if y==z{goto e
}
f:k=l0+1312
l=Fn25427(m,c,k)
a=m.M
if l<0{goto a
}
A= *_i64(a,uint32(b)+48)
e=A+l
f= *_i64(a,uint32(b)+32)
if e<f{goto a
}
B= *_i64(a,uint32(c)+8)
*_i64(a,uint32(k)+8)=B
C= *_i64(a,uint32(c))
*_i64(a,uint32(k))=C
g=base.I64_div_s(e,f)
*_i64(a,uint32(b)+48)=e-g*f
n=9223372036854775807
o= *_i64(a,uint32(b)+16)
D=base.I64_div_s(n,g)
if D<o{goto g
}
h=o*g
h:p= *_i64(a,uint32(b)+40)
i=h+p
if base.B2i32(p<0)^base.B2i32(i<h)!=0{goto i
}
d=i
j:j= *_i64(a,uint32(b)+24)
if d<j{goto k
}
q=j
l:if j==0{goto m
}
r=q
n: *_i64(a,uint32(b)+40)=r
a:s=int64(-9223372036854775807-1)
t= *_i64(a,uint32(b)+40)
u=base.I64_extend_i32_u(l1)
if t<=u|s{goto o
}
v=t-u
p: *_i64(a,uint32(b)+40)=v
b:m.G0=c+16
goto d
e:G= *_i32(a,uint32(b)+64)
H= *_i32(a,uint32(c)+8)
if G==H{goto a
}
goto f
g:h=n
goto h
i:d=i>>63^int64(-9223372036854775807-1)
goto j
k:q=d
goto l
m:r=d
goto n
o:v=s
goto p
}
func Fn24814(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,z,l,A,e,f,B,C,g,n,o,D,h,p int64
var i,d,j,q,r,s,t,u,v int64
var b,E,c,F,G,H,k int32
if l1!=0{goto c
}
d:return
c:w= *_i64(a,uint32(l0)+1136)
*_i64(a,uint32(l0)+1136)=w+base.I64_extend_i32_u(l1)
b=l0+1152
E=m.G0
c=E-16
m.G0=c
F=int32(*_u8(a,uint32(b)+72))
if F&1!=0{goto b
}
x= *_i64(a,uint32(b)+16)
if x==0{goto b
}
Fn25425(m,c)
a=m.M
y= *_i64(a,uint32(b)+56)
z= *_i64(a,uint32(c))
if y==z{goto e
}
f:k=l0+1208
l=Fn25427(m,c,k)
a=m.M
if l<0{goto a
}
A= *_i64(a,uint32(b)+48)
e=A+l
f= *_i64(a,uint32(b)+32)
if e<f{goto a
}
B= *_i64(a,uint32(c)+8)
*_i64(a,uint32(k)+8)=B
C= *_i64(a,uint32(c))
*_i64(a,uint32(k))=C
g=base.I64_div_s(e,f)
*_i64(a,uint32(b)+48)=e-g*f
n=9223372036854775807
o= *_i64(a,uint32(b)+16)
D=base.I64_div_s(n,g)
if D<o{goto g
}
h=o*g
h:p= *_i64(a,uint32(b)+40)
i=h+p
if base.B2i32(p<0)^base.B2i32(i<h)!=0{goto i
}
d=i
j:j= *_i64(a,uint32(b)+24)
if d<j{goto k
}
q=j
l:if j==0{goto m
}
r=q
n: *_i64(a,uint32(b)+40)=r
a:s=int64(-9223372036854775807-1)
t= *_i64(a,uint32(b)+40)
u=base.I64_extend_i32_u(l1)
if t<=u|s{goto o
}
v=t-u
p: *_i64(a,uint32(b)+40)=v
b:m.G0=c+16
goto d
e:G= *_i32(a,uint32(b)+64)
H= *_i32(a,uint32(c)+8)
if G==H{goto a
}
goto f
g:h=n
goto h
i:d=i>>63^int64(-9223372036854775807-1)
goto j
k:q=d
goto l
m:r=d
goto n
o:v=s
goto p
}
func Fn24835(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g int32
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c)+216)
e= *_i32(a,uint32(l1)+8)
if e!=0{b=2
}else{b=1
}
f=Fn24996(m,l0,l2,d,b,0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn24838(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+80))
if b&1!=0{goto a
}
b:return
a:Fn25153(m,l0+32)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn25153(m,l0+48)
a=m.M
d=m.ExcPending
if d==0{base.MemoryFill(m,l0,int32(0),int32(88))
goto b
}
c:return
}
func Fn24839(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+8)
if c!=0{b=0
}else{d= *_i32(a,uint32(l0+48)+4)
e= *_i32(a,uint32(l0)+68)
b=base.B2i32(uint32(e)<uint32(d))
}
return b
}
func Fn24859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746198)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24835(m,l0,b,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 0
}
func Fn24884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(c)+28)
if d!=0{b=1
}else{e=int32(*_u16(a,uint32(l0)+12))
f=int32(*_u16(a,uint32(l0)+14))
b=int32(uint32(e&f&32)>>5)
}
return b
}
func Fn24903(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746239)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24835(m,l0,b,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 0
}
func Fn24910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746239)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24833(m,l0,b,9511338,0)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 2
}
func Fn24917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
a=Fn24524(m,l0,8398516)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return 0
a:return 0
c:Fn25153(m,a)
c=m.ExcPending
if c!=0{goto a
}
Fn25153(m,a+16)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn24918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+16)
c=Fn24405(m,l0,0,1,l1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c!=0{goto c
}
d:return c
b:return 0
c:if b==0{goto a
}
switch int32(1){case 0:goto e
case 1:goto f
case 2:goto g
default:}
a:goto d
g:g=Fn24323(m,b)
a=m.M
if g!=0{goto a
}
h= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=h|4
goto a
f:f= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=f|4
goto a
e:e= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=e& -5
goto a
}
func Fn24939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746280)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24835(m,l0,b,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 0
}
func Fn24946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746280)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24833(m,l0,b,9511338,0)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 2
}
func Fn24959(m*base.Module,l0 int32)int32{b:=m.M
var c int64
var d,a int32
c= *(*int64)(unsafe.Add(b,uint32(l0)+16))
if c<=0{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+72)))
a=d
}else{a=1
}
return a&1
}
func Fn24967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
var e,f int64
b=l1+1096
Fn25425(m,b)
a=m.M
e= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+48)=e
f= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+40)=f
c=Fn24966(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn24985(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn24337(m,l0,l1,a+15)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c^1
}
func Fn24997(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b,c,d int32
if l4!=0{a=2
}else{a=0
}
if l4!=0{b=0
}else{b=2
}
c=Fn24996(m,l0,l1,l2,a|l3,l3^1|b)
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn25016(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+277)))
if l1!=0{a=128
}else{a=0
}
d=c&65407|a
*(*uint16)(unsafe.Add(b,uint32(l0)+277))=uint16(d)
return
}
func Fn25031(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
if l1!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+12)
m.T0[c].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[245]))
m.T0[e].(func(*base.Module,int32))(m,l1)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn25038(m*base.Module,l0 int32)int64{a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+208)
if b==0{return-1
}
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+20)
f=m.T0[d].(func(*base.Module,int32,int32)int64)(m,l0,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return f
}
func Fn25043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l1)+8)
*_i64(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)= -1
c= *_i64(a,uint32(l0)+1936)
*_i64(a,uint32(b)+16)=c
return 0
}
func Fn25060(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b,d int32
if l1==32{a=520
}else{a=616
}
b=l0+a
*(*int32)(unsafe.Add(c,uint32(b)+72))=0
d=6
*(*uint8)(unsafe.Add(c,uint32(b)+77))=uint8(d)
return
}
func Fn25083(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746156)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24835(m,l0,b,l1)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 0
}
func Fn25085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d int32
var e int64
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(c)+48)=2
b=c+16
d=1
*_i32(a,uint32(b)+16)=0
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(b)+24)=16384
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+20)=d
return 0
}
func Fn25091(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746156)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
e=Fn24833(m,l0,b,9511338,0)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 2
}
func Fn25107(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l0==0{goto a
}
if l1!=0{a=Fn37990(m,l0,l1)
return base.B2i32(a==0)
}
a:return base.B2i32(l0|l1==0)
}
func Fn25111(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=101{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[252])))
a=b
}else{a=8646096
}
return a
}
func Fn25112(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=5{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[253])))
a=b
}else{a=8707889
}
return a
}
func Fn25113(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=32{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[254])))
a=b
}else{a=8707871
}
return a
}
func Fn25125(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0+100)<=107{b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[255]))))
a=b
}else{a=42
}
return a
}
func Fn25129(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=Fn25124(m,l0,l1)
c=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*(*uint8)(unsafe.Add(c,uint32(l1))))
if e!=0{b=a
goto b
}
if a!=0{b=a
goto b
}
f=Fn24819(m,l0)
c=m.M
g=m.ExcPending
if g!=0{goto a
}
b=f
b:return b
a:return 0
}
func Fn25160(m*base.Module,l0 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+4)=16240
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)=63
return
}
func Fn25175(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+8)
if uint32(l1)<uint32(c){d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d+l1<<2))
b=e
}else{b=0
}
return b
}
func Fn25184(m*base.Module,l0 int32)int32{e:=m.M
var a,b,d,c int32
a=3
b=l0-5
if uint32(b)<=uint32(a){d=int32(*(*uint8)(unsafe.Add(e,uint32(b)+uint32(_consts[256]))))
c=d
}else{c=a
}
return c
}
func Fn25194(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
if l0!=0{goto b
}
a=0
c:if a!=0{goto a
}
if l1==81{goto a
}
if l1!=0{b=l1
goto d
}
a:b=l0
d:return b
b:a=base.B2i32(l0!=81)
goto c
}
func Fn25214(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c=257
*_u16(a,uint32(l0)+2105)=uint16(c)
d=int32(*_u8(a,uint32(l0)+2108))
e=d&243
*_u8(a,uint32(l0)+2108)=uint8(e)
f=int32(*_u8(a,uint32(l0)+2105))
if f==4{b=4
}else{b=0
}
return b
}
func Fn25232(m*base.Module,l0 int32)int32{a:=m.M
var h,b,c,e,i,j,k,d,f,g int32
h=int32(*_u8(a,uint32(l0)+1075))
if h&2!=0{g=1
}else{b= *_i32(a,uint32(l0)+1576)
c= *_i32(a,uint32(l0)+1580)
e=0
if b==c{f=1
}else{if b==0{d=e
}else{if c==0{d=e
}else{i= *_i32(a,uint32(b))
j= *_i32(a,uint32(c))
if i!=j{d=e
}else{k=Fn24799(m,b,c)
a=m.M
d=k
}
}
}
f=d
}
g=f
}
return g
}
func Fn25238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d int32
if l2!=7{goto a
}
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(b))
if c==0{goto a
}
Fn25249(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return 0
b:return 0
}
func Fn25263(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=7{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[257])))
a=b
}else{a=9335120
}
return a
}
func Fn25284(m*base.Module){a:=m.M
var b,c,d int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[258]))
if b!=0{goto a
}
b:return
a:c=Fn37923(m,b)
a=m.M
d=m.ExcPending
if d==0{*(*int32)(unsafe.Add(a,_consts[258]))=0
goto b
}
return
}
func Fn25286(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=11{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[259])))
a=b
}else{a=8707908
}
return a
}
func Fn25307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
c= *(*int32)(unsafe.Add(a,_consts[260]))
b= *_i32(a,uint32(c)+64)
if b==0{return 4
}
d=m.T0[b].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn25310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
c= *(*int32)(unsafe.Add(a,_consts[260]))
b= *_i32(a,uint32(c)+36)
if b==0{return 4
}
d=m.T0[b].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,4)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn25311(m*base.Module)int32{a:=m.M
var d,b,e,f,c int32
d= *(*int32)(unsafe.Add(a,_consts[260]))
b= *_i32(a,uint32(d)+40)
if b!=0{goto a
}
c=0
b:return c
a:e=m.T0[b].(func(*base.Module)int32)(m)
a=m.M
f=m.ExcPending
if f==0{c=e
goto b
}
return 0
}
func Fn25328(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,a,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)))
e= *(*int32)(unsafe.Add(c,uint32(d)+4))
a=10
if e&a==a{b=616
}else{b=520
}
return l1+b
}
func Fn25329(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c int32
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
b=10
if f&b==b{c=352
}else{c=272
}
return d+c
}
func Fn25392(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b!=0{c= *_i32(a,uint32(l0))
d=0
*_u8(a,uint32(c))=uint8(d)
}else{}
*_i32(a,uint32(l0)+4)=0
return
}
func Fn25397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+4)=0
return c
}
func Fn25398(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if uint32(l1)<=uint32(b){*_i32(a,uint32(l0)+4)=l1
c= *_i32(a,uint32(l0))
d=0
*_u8(a,uint32(c+l1))=uint8(d)
}else{}
return
}
func Fn25407(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=d
if l0!=0{goto a
}
b:return
a:b=Fn37997(m,l0)
a=m.M
c= *(*int32)(unsafe.Add(a,_consts[261]))
d=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn25437(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=b
return
}
func Fn25444(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(c))
if b==0{return 0
}
d= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b)+12)
return base.B2i32(d!=e)
}
func Fn25460(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)))
a=1
if uint32(d-a)<=uint32(a){e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=base.B2i32(e!=0)
}else{b=0
}
return b
}
func Fn25461(m*base.Module,l0 int32){b:=m.M
var a int64
a=0
*(*int64)(unsafe.Add(b,uint32(l0)+85))=a
*(*int64)(unsafe.Add(b,uint32(l0)+80))=a
*(*int64)(unsafe.Add(b,uint32(l0)+72))=a
*(*int64)(unsafe.Add(b,uint32(l0)+64))=a
*(*int64)(unsafe.Add(b,uint32(l0)+56))=a
return
}
func Fn25464(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+16)=16558
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=0
return
}
func Fn25476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,f,d,g,h,t int64
var u,i,j,k,v,l,w,n,b,x,y,o,p,q,z,c int32
var A,r int32
e=base.I64_extend_i32_s(l1)
u= *_i32(a,uint32(l0)+24)
if u==0{goto a
}
i= *_i32(a,uint32(l0)+4)
s= *_i64(a,uint32(l0)+16)
f=s^e
d=33
g=(int64(uint64(f)>>(uint(d)%64))^f)* -49064778989728563
h=(int64(uint64(g)>>(uint(d)%64))^g)* -4265267296055464877
j= *_i32(a,uint32(l0)+28)
k=base.I32_wrap_i64(int64(uint64(int64(uint64(h)>>(uint(d)%64))^h)>>(uint(base.I64_extend_i32_u(64-j))%64)))
v= *_i32(a,uint32(i+k<<2))
if v==0{goto a
}
l= -1
w= *_i32(a,uint32(l0))
n=1
b=k
b:t= *_i64(a,uint32(w+b<<3))
if e==t{goto c
}
o=1
p=n+o
q=(b+o)&int32(int64(l<<(uint(j)%32))^int64(l))
z= *_i32(a,uint32(i+q<<2))
if uint32(p)<=uint32(z){n=p
b=q
goto b
}
a:c=0
d:if c==0{goto e
}
A=int32(*_u8(a,uint32(c)+92))
if A&2!=0{goto f
}
r=c
g:return r
c:x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(x+b<<2))
c=y
goto d
e:return 0
f:r=0
goto g
}
func Fn25519(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,t,g,h,i,u,j,v,k,b,w,x,l,n,o,y int32
var c,z,A,e int32
var p,B,q,f,r,s,C int64
d=0
p=base.I64_extend_i32_s(l1)
t= *_i32(a,uint32(l0)+24)
if t==d{goto a
}
g= *_i32(a,uint32(l0)+4)
B= *_i64(a,uint32(l0)+16)
q=B^p
f=33
r=(int64(uint64(q)>>(uint(f)%64))^q)* -49064778989728563
s=(int64(uint64(r)>>(uint(f)%64))^r)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(s)>>(uint(f)%64))^s)>>(uint(base.I64_extend_i32_u(64-h))%64)))
u= *_i32(a,uint32(g+i<<2))
if u==0{goto a
}
j= -1
v= *_i32(a,uint32(l0))
k=1
b=i
c:C= *_i64(a,uint32(v+b<<3))
if p==C{goto d
}
l=1
n=k+l
o=(b+l)&int32(int64(j<<(uint(h)%32))^int64(j))
y= *_i32(a,uint32(g+o<<2))
if uint32(n)<=uint32(y){k=n
b=o
goto c
}
a:c=0
e:if c==0{e=d
goto b
}
z=int32(*_u8(a,uint32(c)+92))
if z&2!=0{e=d
goto b
}
A= *_i32(a,uint32(c)+44)
e=A
b:return e
d:w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(w+b<<2))
c=x
goto e
}
func Fn25527(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,f,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1624)))
if d&1!=0{goto a
}
a=0
e=Fn25474(m,l0,l1,a,8708300,9,a)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
b=e
c:return b
a:b=0
goto c
b:return 0
}
func Fn25543(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
if l2!=0{if l2!=0{base.MemoryCopy(m,l0,l1,l2)
}else{}
a=l0+l2
}else{a=l0
}
return a
}
func Fn25544(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=13{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[262])))
a=b
}else{a=8707918
}
return a
}
func Fn25559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
b=0
*_u16(a,uint32(l0)+9)=uint16(b)
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
*_u8(a,uint32(l0)+11)=uint8(b)
*_u8(a,uint32(l0)+8)=uint8(base.B2i32(l3!=b))
return
}
func Fn25561(m*base.Module,l0 int32)int32{c:=m.M
var b,a,e,d int32
b=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(136)))
a=Fn38022(m,b)
c=m.M
if a==0{}else{e=int32(*(*uint8)(unsafe.Add(c,uint32(a-4))))
if e&3==0{}else{if b==0{}else{base.MemoryFill(m,a,int32(0),b)
}
}
}
*(*int32)(unsafe.Add(c,uint32(l0)))=a
if a!=0{d=0
}else{d= -901
}
return d
}
func Fn25564(m*base.Module,l0 int32)int32{c:=m.M
var b,a,e,d int32
b=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(116)))
a=Fn38022(m,b)
c=m.M
if a==0{}else{e=int32(*(*uint8)(unsafe.Add(c,uint32(a-4))))
if e&3==0{}else{if b==0{}else{base.MemoryFill(m,a,int32(0),b)
}
}
}
*(*int32)(unsafe.Add(c,uint32(l0)))=a
if a!=0{d=0
}else{d= -901
}
return d
}
func Fn25576(m*base.Module,l0 int32){b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if a!= -1{*(*int32)(unsafe.Add(b,uint32(l0)+16))=a+1
}else{}
return
}
func Fn25581(m*base.Module,l0 int32,l1 int64,l2 int64){a:=m.M
*_i64(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=l1
*_i64(a,uint32(l0)+8)=l2
*_i64(a,uint32(l0))=l1
return
}
func Fn25583(m*base.Module,l0 int32)int32{c:=m.M
var a int64
var b int32
a= *(*int64)(unsafe.Add(c,uint32(l0)+16))
if a!=0{*(*int64)(unsafe.Add(c,uint32(l0)+16))=a-1
b=0
}else{b= -1
}
return b
}
func Fn25610(m*base.Module,l0 int32,l1 int32)int32{var b,c,a int32
if l1<0{return-1
}
b=Fn19284(m,l0,l1)
c=m.ExcPending
if c!=0{return 0
}
if b!=1{a= -1
}else{a=0
}
return a
}
func Fn25625(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c=Fn17993(m,b,l1,0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
Fn17985(m,e)
a=m.M
f=m.ExcPending
if f==0{return c
}
a:return 0
}
func Fn25634(m*base.Module){a:=m.M
var b,c,d int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[263]))
if b==0{c=28167996
d= *(*int32)(unsafe.Add(a,_consts[263]))
*(*int32)(unsafe.Add(a,_consts[263]))=d+1
}else{}
return
}
func Fn25642(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
b= *_i32(a,uint32(l1))
if b!=0{goto a
}
b:c=0
*_i32(a,uint32(l1))=c
return c
a:Fn18570(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn25656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var d,a,e,f,b int32
if 15<=uint32(l2){goto a
}
b= -1
b:return b
a:d= *(*int32)(unsafe.Add(c,uint32(l5)))
a=15
e=Fn25612(m,d,20,l1+a,l2-a,l3,l4)
c=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn25667(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l4))
c= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b))
e=Fn25615(m,b+8,c,d,l2,l3,l5)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn25697(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn25698(m,l0,l1,256,a+12)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn25699(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn25698(m,l0,l1,1,a+12)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn25725(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l1,l0)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a==0{}else{if l1==0{}else{base.MemoryFill(m,a,int32(0),l1)
}
}
return a
}
func Fn25727(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+4)
c=b+d-e
return base.B2i32(uint32(l1)<=uint32(c))&base.B2i32(uint32(c)<=uint32(b))
}
func Fn25892(m*base.Module,l0 int32){b:=m.M
var a int32
if l0!=0{a=2147483647
*(*int32)(unsafe.Add(b,uint32(l0)+784))=a
*(*int32)(unsafe.Add(b,uint32(l0)+780))=a
}else{}
return
}
func Fn25902(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+188)
if b!=0{goto a
}
Fn25806(m,l0,8721294)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:m.T0[b].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn25922(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 34<uint32(l0){return 8650082
}
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[264])))
return a
}
func Fn25923(m*base.Module,l0 int32){a:=m.M
var b int32
base.MemoryFill(m,l0,int32(0),int32(164))
b=2
*_u16(a,uint32(l0)+80)=uint16(b)
*_i32(a,uint32(l0)+76)=131074
*_i32(a,uint32(l0)+16)=1
return
}
func Fn25930(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if uint32(l1)<=2{c= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2)+24))
return c
}
if l1==3{d= *(*int32)(unsafe.Add(b,uint32(l0)+52))
a=d
}else{a=0
}
return a
}
func Fn25931(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if uint32(l1)<=2{c= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2)+36))
return c
}
if l1==3{d= *(*int32)(unsafe.Add(b,uint32(l0)+56))
a=d
}else{a=0
}
return a
}
func Fn25941(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
a:Fn38023(m,l0)
a=m.M
return
b:return
}
func Fn25943(m*base.Module,l0 int32)int32{var a int32
if uint32(l0)<=6{goto b
}
a:a=base.B2i32(l0!=7)
c:return a
b:if int32(1)<<(uint(l0)%32)&73!=0{a=0
goto c
}
goto a
goto a
}
func Fn25946(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+44)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
*_i64(a,uint32(l0)+44)=0
return
}
func Fn25957(m*base.Module,l0 int32){b:=m.M
var a,c int32
if l0==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{goto a
}
m.T0[a].(func(*base.Module,int32))(m,l0)
b=m.M
c=m.ExcPending
if c!=0{goto b
}
a:return
b:return
}
func Fn25992(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+220)
c= *_i32(a,uint32(l0)+224)
d=Fn25991(m,l0+4,l0+168,b,c)
a=m.M
*_i32(a,uint32(l0)+228)=d
return 0
}
func Fn25997(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+16)=l3
*_i32(a,uint32(l0)+12)=l2
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=l1
return
}
func Fn26031(m*base.Module,l0 int32){a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0))
if b!=0{Fn38023(m,b)
a=m.M
}else{}
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
return
}
func Fn26044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,d,l,n,c,i,f,j,k,o,p,q,g,r,s int32
var e,t int32
b=l0- -64
h=0
d= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+12)
if d==l{goto b
}
g=d
c: *_i32(a,uint32(b)+8)=g+1
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(b)+4)
e=r+s*g
a:if e==0{goto d
}
t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e))=t
return 0
b:n= *_i32(a,uint32(b)+4)
c=n*d
if c|d<0{e=h
goto a
}
i= *_i32(a,uint32(b))
f=Fn25953(m,c<<1)
a=m.M
if f==0{e=h
goto a
}
*_i32(a,uint32(b))=f
j=0
k=base.B2i32(c==j)
if k==j{goto e
}
f:if k==0{goto g
}
h:p= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=p<<1
Fn38023(m,i)
a=m.M
q= *_i32(a,uint32(b)+8)
g=q
goto c
e:base.MemoryFill(m,c+f,int32(0),c)
goto f
g:o= *_i32(a,uint32(b))
base.MemoryCopy(m,o,i,c)
goto h
d:return 26
}
func Fn26091(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=9{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[265])))
a=b
}else{a=8984287
}
return a
}
func Fn26096(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var b,d,a,e int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=b
Fn26097(m,l0,l1,l2,b)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn26106(m*base.Module,l0 int32){a:=m.M
var b,e,g,c,d,f,h,i int32
if l0==0{}else{b= *_i32(a,uint32(l0)+120)
if b==0{}else{e=0
if b!=0{g= *_i32(a,uint32(b)+4)
if g==0{}else{c=e
d=e
for{f= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b))
if uint32(h)<=uint32(c){break
}
i= *_i32(a,uint32(f+d))
Fn26109(m,i)
a=m.M
c=c+1
d=d+4
continue
break
}
Fn38023(m,f)
a=m.M
}
Fn38023(m,b)
a=m.M
}else{}
*_i32(a,uint32(l0)+120)=0
}
}
return
}
func Fn26115(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+24)=b
c= *_i32(a,uint32(l0)+4)
if c==b{*_i32(a,uint32(l0)+4)=1
}else{}
return 1
}
func Fn26119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){l:=m.M
var n,o,c,p,q,r,d,e,f,a,g,h,s,i,b,j int32
var w,x,t,u,k,v int32
n=int32(uint32(l4)>>4)&15
o=16
c=0
if c<l6{p=l6
}else{p=c
}
q=0
if q<l5{r=l5
}else{r=q
}
d=l0
e=l2
f=c
for{if f!=p{a=0
g=n
h=n
for{if a==r{break
}
s=4
i=l4&-256+g&15<<(uint(s)%32)
b= -3
j=0
for{if base.B2i32(b==5)==0{w=int32(*(*int16)(unsafe.Add(l,uint32(i))))
x=int32(*(*uint8)(unsafe.Add(l,uint32(b+(d+h>>(uint(s)%32))))))
i=i+2
b=b+1
j=w*x+j
continue
}
break
break
}
t=(j- -64)>>7
u=0
if u<t{k=t
}else{k=u
}
if 255<=k{v=255
}else{v=k
}
*(*uint8)(unsafe.Add(l,uint32(e+a)))=uint8(v)
a=a+1
g=o+g
h=o+h
continue
break
}
d=d+l1
e=e+l3
f=f+1
continue
}
break
break
}
return
}
func Fn26121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){n:=m.M
var o,p,c,q,r,s,d,e,f,a,g,h,i,t,u,j int32
var b,k,y,z,v,w,l,x int32
o=int32(uint32(l4)>>4)&15
p=16
c=0
if c<l5{q=l5
}else{q=c
}
r=0
if r<l6{s=l6
}else{s=r
}
d=l2
e=l0+l1*-3
f=c
for{if f!=q{a=0
g=o
h=o
for{if a==s{break
}
t=4
u=0
j=u
b=u
k=e+h>>(uint(t)%32)*l1
for{if base.B2i32(b==16)==0{y=int32(*(*int16)(unsafe.Add(n,uint32(b+(l4&-256+g&15<<(uint(t)%32))))))
z=int32(*(*uint8)(unsafe.Add(n,uint32(k))))
j=y*z+j
b=b+2
k=l1+k
continue
}
break
break
}
v=(j- -64)>>7
w=0
if w<v{l=v
}else{l=w
}
if 255<=l{x=255
}else{x=l
}
*(*uint8)(unsafe.Add(n,uint32(d+l3*a)))=uint8(x)
a=a+1
g=p+g
h=p+h
continue
break
}
i=1
d=d+i
e=e+i
f=f+i
continue
}
break
break
}
return
}
func Fn26147(m*base.Module,l0 int32,l1 int32)int32{var b,a int32
b= -1
for{a=b+1
if l0<<(uint(a)%32)<l1{b=a
continue
}
break
break
}
return a
}
func Fn26150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+uint32(_consts[266]))
b= *_i32(a,uint32(e)+36)
return int32(int64(c+(d^-1))+int64(int32(1)<<(uint(b)%32)))>>(uint(b)%32)
}
func Fn26151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l0)+uint32(_consts[266]))
b= *_i32(a,uint32(e)+36)
return int32(int64(c+(d^-1))+int64(int32(1)<<(uint(b)%32)))>>(uint(b)%32)
}
func Fn26161(m*base.Module,l0 int32,l1 int32)int32{var c,a,d,b,e,f,g int32
c=l0
a=0
a:d=1
b=(c+d)>>(uint(d)%32)
if l1<=b{goto b
}
g=a
c:return g
b:e=1
f=a+e
if b!=e{c=b
a=f
goto a
}
g=f
goto c
}
func Fn26177(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f int32
if l0!=0{b= *_i32(a,uint32(l0)+8)
if b!=0{d= *_i32(a,uint32(b-4))
Fn38023(m,d)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+12)
if c!=0{e= *_i32(a,uint32(c-4))
Fn38023(m,e)
a=m.M
}else{}
if l0!=0{f= *_i32(a,uint32(l0-4))
Fn38023(m,f)
a=m.M
}else{}
}else{}
return
}
func Fn26182(m*base.Module,l0 int32){a:=m.M
var b,e,g,c,d,f,h,i int32
if l0==0{}else{b= *_i32(a,uint32(l0)+144)
if b==0{}else{e=0
if b!=0{g= *_i32(a,uint32(b)+4)
if g==0{}else{c=e
d=e
for{f= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b))
if uint32(h)<=uint32(c){break
}
i= *_i32(a,uint32(f+d))
Fn26109(m,i)
a=m.M
c=c+1
d=d+4
continue
break
}
Fn38023(m,f)
a=m.M
}
Fn38023(m,b)
a=m.M
}else{}
*_i32(a,uint32(l0)+144)=0
}
}
return
}
func Fn26207(m*base.Module,l0 int32,l1 int32)int32{var b,a int32
b=7
a=2
return((l1+b)>>(uint(a)%32)+a)>>(uint(a)%32)*(((l0+b)>>(uint(a)%32)+a)>>(uint(a)%32))
}
func Fn26211(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{if b!=0{c= *_i32(a,uint32(b-4))
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(l0))=0
}else{}
return
}
func Fn26248(m*base.Module,l0 int32,l1 int32)int32{var a int32
a=l0*l1
if a<0{return 0-int32(uint32(32-a)>>6)
}
return int32(uint32(a+32)>>6)
}
func Fn26401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b,d int32
a=l0
b=4
for{if b!=0{d= *(*int32)(unsafe.Add(c,uint32(l2)))
*(*int32)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=8
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b,d int32
a=l0
b=8
for{if b!=0{d= *(*int32)(unsafe.Add(c,uint32(l2)))
*(*int32)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=4
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=16
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=32
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b,d int32
a=l0
b=16
for{if b!=0{d= *(*int32)(unsafe.Add(c,uint32(l2)))
*(*int32)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=32
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=16
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=4
for{if b!=0{*(*int32)(unsafe.Add(c,uint32(a)))= -2139062144
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=8
for{if b!=0{*(*int32)(unsafe.Add(c,uint32(a)))= -2139062144
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=32
for{if b!=0{base.MemoryFill(m,a,int32(128),int32(64))
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=16
for{if b!=0{*(*int32)(unsafe.Add(c,uint32(a)))= -2139062144
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=16
for{if b!=0{base.MemoryFill(m,a,int32(128),int32(64))
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26784(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l2<<4)+uint32(_consts[267]))
c= *_i32(a,uint32(b+l1<<6+l0<<2))
return c+24798208
}
func Fn26791(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var e,a,b,f,c int32
e= *(*int32)(unsafe.Add(d,uint32(l0)))
if e==0{return 0
}
a=l1-l2
b=1
f= *(*int32)(unsafe.Add(d,uint32(l0)+4))
c=b<<(uint(f)%32)
return a&(c-b)-c&a
}
func Fn26795(m*base.Module,l0 int32)int32{e:=m.M
var b,c,d,a int32
b=0
if base.I32_popcnt(l0)!=1{a=b
}else{c=base.I32_ctz(l0)
if 6<uint32(c){a=b
}else{d= *(*int32)(unsafe.Add(e,uint32(c<<2)+uint32(_consts[268])))
a=d
}
}
return a
}
func Fn26800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+4)
d=int32(*_u8(a,uint32(b+(l0<<2+24791040+c<<1))))
return base.B2i32(l2==0)&base.B2i32(uint32(d)<3)
}
func Fn26812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var b,n,o,e,p,f,q,g,r,h,s,t,u,d,c,v int32
var w,i,x,j,y,k,z,l,A,B,C int32
b=0
for{if b!=4{n=int32(*_u8(a,uint32(l3)))
o=int32(*_u8(a,uint32(l2)))
e=b+(l0-l1<<1)
p=int32(*_u8(a,uint32(e)))
f=b+(l0-l1)
q=int32(*_u8(a,uint32(f)))
g=l0+b
r=int32(*_u8(a,uint32(g)))
h=b+(l0+l1)
s=int32(*_u8(a,uint32(h)))
t=Fn26810(m,n,o,p,q,r,s)
a=m.M
u=int32(*_u8(a,uint32(l4)))
Fn26811(m,t,u,e,f,g,h)
a=m.M
b=b+1
continue
}
break
break
}
d=l0+4
c=0
for{if c!=4{v=int32(*_u8(a,uint32(l6)))
w=int32(*_u8(a,uint32(l5)))
i=c+(d-l1<<1)
x=int32(*_u8(a,uint32(i)))
j=c+(d-l1)
y=int32(*_u8(a,uint32(j)))
k=d+c
z=int32(*_u8(a,uint32(k)))
l=c+(d+l1)
A=int32(*_u8(a,uint32(l)))
B=Fn26810(m,v,w,x,y,z,A)
a=m.M
C=int32(*_u8(a,uint32(l7)))
Fn26811(m,B,C,i,j,k,l)
a=m.M
c=c+1
continue
}
break
break
}
return
}
func Fn26815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var b,d,o,p,f,q,g,r,h,i,s,t,u,v,c,e int32
var w,x,j,y,k,z,l,n,A,B,C,D int32
b=l0+1
d=4
for{if d!=0{o=int32(*_u8(a,uint32(l3)))
p=int32(*_u8(a,uint32(l2)))
f=b-3
q=int32(*_u8(a,uint32(f)))
g=b-2
r=int32(*_u8(a,uint32(g)))
h=1
i=b-h
s=int32(*_u8(a,uint32(i)))
t=int32(*_u8(a,uint32(b)))
u=Fn26810(m,o,p,q,r,s,t)
a=m.M
v=int32(*_u8(a,uint32(l4)))
Fn26811(m,u,v,f,g,i,b)
a=m.M
b=b+l1
d=d-h
continue
}
break
break
}
c=l0+l1<<2+1
e=4
for{if e!=0{w=int32(*_u8(a,uint32(l6)))
x=int32(*_u8(a,uint32(l5)))
j=c-3
y=int32(*_u8(a,uint32(j)))
k=c-2
z=int32(*_u8(a,uint32(k)))
l=1
n=c-l
A=int32(*_u8(a,uint32(n)))
B=int32(*_u8(a,uint32(c)))
C=Fn26810(m,w,x,y,z,A,B)
a=m.M
D=int32(*_u8(a,uint32(l7)))
Fn26811(m,C,D,j,k,n,c)
a=m.M
c=c+l1
e=e-l
continue
}
break
break
}
return
}
func Fn26821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var f,b,N,O,d,g,h,i,j,k,l,n,o,p,q,r int32
var P,Q,R,s,t,u,v,w,c,S,T,e,x,y,z,A int32
var B,C,D,E,F,G,H,U,V,W,I,J,K,L int32
f=0
b=f
for{if b!=4{N=int32(*_u8(a,uint32(l3)))
O=int32(*_u8(a,uint32(l2)))
d=b+(l0+l1*-3)
g=int32(*_u8(a,uint32(d)))
h=d+l1
i=int32(*_u8(a,uint32(h)))
j=l1+h
k=int32(*_u8(a,uint32(j)))
l=l1+j
n=int32(*_u8(a,uint32(l)))
o=l1+l
p=int32(*_u8(a,uint32(o)))
q=l1+o
r=int32(*_u8(a,uint32(q)))
P=Fn26818(m,N,O,g,i,k,n,p,r)
a=m.M
Q=int32(*_u8(a,uint32(l4)))
R=Fn26819(m,g,i,k,n,p,r)
a=m.M
s=q+(f-l1<<2)
t=l1+s
u=l1+t
v=l1+u
Fn26820(m,P,Q,R,d,s,t,u,v,l1+v)
a=m.M
b=b+1
continue
}
break
break
}
w=0
c=w
for{if c!=4{S=int32(*_u8(a,uint32(l6)))
T=int32(*_u8(a,uint32(l5)))
e=c+(l0+4+l1*-3)
x=int32(*_u8(a,uint32(e)))
y=e+l1
z=int32(*_u8(a,uint32(y)))
A=l1+y
B=int32(*_u8(a,uint32(A)))
C=l1+A
D=int32(*_u8(a,uint32(C)))
E=l1+C
F=int32(*_u8(a,uint32(E)))
G=l1+E
H=int32(*_u8(a,uint32(G)))
U=Fn26818(m,S,T,x,z,B,D,F,H)
a=m.M
V=int32(*_u8(a,uint32(l7)))
W=Fn26819(m,x,z,B,D,F,H)
a=m.M
I=G+(w-l1<<2)
J=l1+I
K=l1+J
L=l1+K
Fn26820(m,U,V,W,e,I,J,K,L,l1+L)
a=m.M
c=c+1
continue
}
break
break
}
return
}
func Fn26828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var b,d,E,F,f,g,h,i,j,k,l,n,o,p,q,r int32
var G,H,I,c,e,J,K,s,t,u,v,w,x,y,z,A int32
var B,C,D,L,N,O int32
b=l0-3
d=4
for{if d!=0{E=int32(*_u8(a,uint32(l3)))
F=int32(*_u8(a,uint32(l2)))
f=int32(*_u8(a,uint32(b)))
g=1
h=b+g
i=int32(*_u8(a,uint32(h)))
j=b+2
k=int32(*_u8(a,uint32(j)))
l=b+3
n=int32(*_u8(a,uint32(l)))
o=b+4
p=int32(*_u8(a,uint32(o)))
q=b+5
r=int32(*_u8(a,uint32(q)))
G=Fn26818(m,E,F,f,i,k,n,p,r)
a=m.M
H=int32(*_u8(a,uint32(l4)))
I=Fn26819(m,f,i,k,n,p,r)
a=m.M
Fn26820(m,G,H,I,b,h,j,l,o,q)
a=m.M
b=b+l1
d=d-g
continue
}
break
break
}
c=l0+l1<<2-3
e=4
for{if e!=0{J=int32(*_u8(a,uint32(l6)))
K=int32(*_u8(a,uint32(l5)))
s=int32(*_u8(a,uint32(c)))
t=1
u=c+t
v=int32(*_u8(a,uint32(u)))
w=c+2
x=int32(*_u8(a,uint32(w)))
y=c+3
z=int32(*_u8(a,uint32(y)))
A=c+4
B=int32(*_u8(a,uint32(A)))
C=c+5
D=int32(*_u8(a,uint32(C)))
L=Fn26818(m,J,K,s,v,x,z,B,D)
a=m.M
N=int32(*_u8(a,uint32(l7)))
O=Fn26819(m,s,v,x,z,B,D)
a=m.M
Fn26820(m,L,N,O,c,u,w,y,A,C)
a=m.M
c=c+l1
e=e-t
continue
}
break
break
}
return
}
func Fn26838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var e,b,p,q,f,r,g,s,h,t,i,u,v,w,d,j int32
var c,x,y,k,z,l,A,n,B,o,C,D,E int32
e=l1<<1
b=0
for{if b!=8{p=int32(*_u8(a,uint32(l3)))
q=int32(*_u8(a,uint32(l2)))
f=b+(l0-l1<<2)
r=int32(*_u16(a,uint32(f)))
g=b+(l0-e)
s=int32(*_u16(a,uint32(g)))
h=l0+b
t=int32(*_u16(a,uint32(h)))
i=b+(l0+e)
u=int32(*_u16(a,uint32(i)))
v=Fn26835(m,p,q,r,s,t,u,l8)
a=m.M
w=int32(*_u8(a,uint32(l4)))
Fn26836(m,v,w,f,g,h,i,l8)
a=m.M
b=b+2
continue
}
break
break
}
d=l0+8
j=l1<<1
c=0
for{if c!=8{x=int32(*_u8(a,uint32(l6)))
y=int32(*_u8(a,uint32(l5)))
k=c+(d-l1<<2)
z=int32(*_u16(a,uint32(k)))
l=c+(d-j)
A=int32(*_u16(a,uint32(l)))
n=d+c
B=int32(*_u16(a,uint32(n)))
o=c+(d+j)
C=int32(*_u16(a,uint32(o)))
D=Fn26835(m,x,y,z,A,B,C,l8)
a=m.M
E=int32(*_u8(a,uint32(l7)))
Fn26836(m,D,E,k,l,n,o,l8)
a=m.M
c=c+2
continue
}
break
break
}
return
}
func Fn26840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,b,l,n,f,o,g,p,h,q,r,s,t,e,c,u int32
var v,i,w,j,x,k,y,z,A,B int32
d=4
b=l0+2
for{if d!=0{l=int32(*_u8(a,uint32(l3)))
n=int32(*_u8(a,uint32(l2)))
f=b-6
o=int32(*_u16(a,uint32(f)))
g=b-4
p=int32(*_u16(a,uint32(g)))
h=b-2
q=int32(*_u16(a,uint32(h)))
r=int32(*_u16(a,uint32(b)))
s=Fn26835(m,l,n,o,p,q,r,l8)
a=m.M
t=int32(*_u8(a,uint32(l4)))
Fn26836(m,s,t,f,g,h,b,l8)
a=m.M
d=d-1
b=b+l1<<1
continue
}
break
break
}
e=4
c=l0+l1<<3+2
for{if e!=0{u=int32(*_u8(a,uint32(l6)))
v=int32(*_u8(a,uint32(l5)))
i=c-6
w=int32(*_u16(a,uint32(i)))
j=c-4
x=int32(*_u16(a,uint32(j)))
k=c-2
y=int32(*_u16(a,uint32(k)))
z=int32(*_u16(a,uint32(c)))
A=Fn26835(m,u,v,w,x,y,z,l8)
a=m.M
B=int32(*_u8(a,uint32(l7)))
Fn26836(m,A,B,i,j,k,c,l8)
a=m.M
e=e-1
c=c+l1<<1
continue
}
break
break
}
return
}
func Fn26849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var h,b,d,P,Q,f,i,j,k,l,n,o,p,q,r,s int32
var t,R,S,T,u,v,w,x,y,c,e,U,V,g,z,A int32
var B,C,D,E,F,G,H,I,J,W,X,Y,K,L,N,O int32
h=0
b=l1<<1
d=h
for{if d!=8{P=int32(*_u8(a,uint32(l3)))
Q=int32(*_u8(a,uint32(l2)))
f=d+(l0+l1*-6)
i=int32(*_u16(a,uint32(f)))
j=f+b
k=int32(*_u16(a,uint32(j)))
l=b+j
n=int32(*_u16(a,uint32(l)))
o=b+l
p=int32(*_u16(a,uint32(o)))
q=b+o
r=int32(*_u16(a,uint32(q)))
s=b+q
t=int32(*_u16(a,uint32(s)))
R=Fn26846(m,P,Q,i,k,n,p,r,t,l8)
a=m.M
S=int32(*_u8(a,uint32(l4)))
T=Fn26847(m,i,k,n,p,r,t,l8)
a=m.M
u=s+(h-l1<<3)
v=u+b
w=v+b
x=w+b
Fn26848(m,R,S,T,f,u,v,w,x,x+b,l8)
a=m.M
d=d+2
continue
}
break
break
}
y=0
c=l1<<1
e=y
for{if e!=8{U=int32(*_u8(a,uint32(l6)))
V=int32(*_u8(a,uint32(l5)))
g=e+(l0+8+l1*-6)
z=int32(*_u16(a,uint32(g)))
A=g+c
B=int32(*_u16(a,uint32(A)))
C=c+A
D=int32(*_u16(a,uint32(C)))
E=c+C
F=int32(*_u16(a,uint32(E)))
G=c+E
H=int32(*_u16(a,uint32(G)))
I=c+G
J=int32(*_u16(a,uint32(I)))
W=Fn26846(m,U,V,z,B,D,F,H,J,l8)
a=m.M
X=int32(*_u8(a,uint32(l7)))
Y=Fn26847(m,z,B,D,F,H,J,l8)
a=m.M
K=I+(y-l1<<3)
L=K+c
N=L+c
O=N+c
Fn26848(m,W,X,Y,g,K,L,N,O,O+c,l8)
a=m.M
e=e+2
continue
}
break
break
}
return
}
func Fn26850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,d,Z,aa,f,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,ab,ac,ad,x,y,z,A,B,C,c,e,ae int32
var af,g,D,E,F,G,H,I,J,K,L,N,O,P,Q,R int32
var S,ag,ah,ai,T,U,V,W,X,Y int32
b=l1<<1
d=0
for{if d!=8{Z=int32(*_u8(a,uint32(l3)))
aa=int32(*_u8(a,uint32(l2)))
f=d+(l0-l1<<3)
h=int32(*_u16(a,uint32(f)))
i=f+b
j=int32(*_u16(a,uint32(i)))
k=b+i
l=int32(*_u16(a,uint32(k)))
n=b+k
o=int32(*_u16(a,uint32(n)))
p=b+n
q=int32(*_u16(a,uint32(p)))
r=b+p
s=int32(*_u16(a,uint32(r)))
t=b+r
u=int32(*_u16(a,uint32(t)))
v=b+t
w=int32(*_u16(a,uint32(v)))
ab=Fn26842(m,Z,aa,h,j,l,o,q,s,u,w,l8)
a=m.M
ac=int32(*_u8(a,uint32(l4)))
ad=Fn26843(m,h,j,l,o,q,s,u,w,l8)
a=m.M
x=v+l1*-12
y=b+x
z=b+y
A=b+z
B=b+A
C=b+B
Fn26844(m,ab,ac,ad,f,x,y,z,A,B,C,b+C,l8)
a=m.M
d=d+2
continue
}
break
break
}
c=l1<<1
e=0
for{if e!=8{ae=int32(*_u8(a,uint32(l6)))
af=int32(*_u8(a,uint32(l5)))
g=e+(l0+8-l1<<3)
D=int32(*_u16(a,uint32(g)))
E=g+c
F=int32(*_u16(a,uint32(E)))
G=c+E
H=int32(*_u16(a,uint32(G)))
I=c+G
J=int32(*_u16(a,uint32(I)))
K=c+I
L=int32(*_u16(a,uint32(K)))
N=c+K
O=int32(*_u16(a,uint32(N)))
P=c+N
Q=int32(*_u16(a,uint32(P)))
R=c+P
S=int32(*_u16(a,uint32(R)))
ag=Fn26842(m,ae,af,D,F,H,J,L,O,Q,S,l8)
a=m.M
ah=int32(*_u8(a,uint32(l7)))
ai=Fn26843(m,D,F,H,J,L,O,Q,S,l8)
a=m.M
T=R+l1*-12
U=c+T
V=c+U
W=c+V
X=c+W
Y=c+X
Fn26844(m,ag,ah,ai,g,T,U,V,W,X,Y,c+Y,l8)
a=m.M
e=e+2
continue
}
break
break
}
return
}
func Fn26852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,b,C,D,f,g,h,i,j,k,l,n,o,p,q,E int32
var F,G,e,c,H,I,r,s,t,u,v,w,x,y,z,A int32
var B,J,K,L int32
d=4
b=l0-6
for{if d!=0{C=int32(*_u8(a,uint32(l3)))
D=int32(*_u8(a,uint32(l2)))
f=int32(*_u16(a,uint32(b)))
g=b+2
h=int32(*_u16(a,uint32(g)))
i=b+4
j=int32(*_u16(a,uint32(i)))
k=b+6
l=int32(*_u16(a,uint32(k)))
n=b+8
o=int32(*_u16(a,uint32(n)))
p=b+10
q=int32(*_u16(a,uint32(p)))
E=Fn26846(m,C,D,f,h,j,l,o,q,l8)
a=m.M
F=int32(*_u8(a,uint32(l4)))
G=Fn26847(m,f,h,j,l,o,q,l8)
a=m.M
Fn26848(m,E,F,G,b,g,i,k,n,p,l8)
a=m.M
d=d-1
b=b+l1<<1
continue
}
break
break
}
e=4
c=l0+l1<<3-6
for{if e!=0{H=int32(*_u8(a,uint32(l6)))
I=int32(*_u8(a,uint32(l5)))
r=int32(*_u16(a,uint32(c)))
s=c+2
t=int32(*_u16(a,uint32(s)))
u=c+4
v=int32(*_u16(a,uint32(u)))
w=c+6
x=int32(*_u16(a,uint32(w)))
y=c+8
z=int32(*_u16(a,uint32(y)))
A=c+10
B=int32(*_u16(a,uint32(A)))
J=Fn26846(m,H,I,r,t,v,x,z,B,l8)
a=m.M
K=int32(*_u8(a,uint32(l7)))
L=Fn26847(m,r,t,v,x,z,B,l8)
a=m.M
Fn26848(m,J,K,L,c,s,u,w,y,A,l8)
a=m.M
e=e-1
c=c+l1<<1
continue
}
break
break
}
return
}
func Fn26854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,b,K,L,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,N,O,P,e,c,Q,R,v,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,S,T,U int32
d=4
b=l0-8
for{if d!=0{K=int32(*_u8(a,uint32(l3)))
L=int32(*_u8(a,uint32(l2)))
f=int32(*_u16(a,uint32(b)))
g=b+2
h=int32(*_u16(a,uint32(g)))
i=b+4
j=int32(*_u16(a,uint32(i)))
k=b+6
l=int32(*_u16(a,uint32(k)))
n=b+8
o=int32(*_u16(a,uint32(n)))
p=b+10
q=int32(*_u16(a,uint32(p)))
r=b+12
s=int32(*_u16(a,uint32(r)))
t=b+14
u=int32(*_u16(a,uint32(t)))
N=Fn26842(m,K,L,f,h,j,l,o,q,s,u,l8)
a=m.M
O=int32(*_u8(a,uint32(l4)))
P=Fn26843(m,f,h,j,l,o,q,s,u,l8)
a=m.M
Fn26844(m,N,O,P,b,g,i,k,n,p,r,t,l8)
a=m.M
d=d-1
b=b+l1<<1
continue
}
break
break
}
e=4
c=l0+l1<<3-8
for{if e!=0{Q=int32(*_u8(a,uint32(l6)))
R=int32(*_u8(a,uint32(l5)))
v=int32(*_u16(a,uint32(c)))
w=c+2
x=int32(*_u16(a,uint32(w)))
y=c+4
z=int32(*_u16(a,uint32(y)))
A=c+6
B=int32(*_u16(a,uint32(A)))
C=c+8
D=int32(*_u16(a,uint32(C)))
E=c+10
F=int32(*_u16(a,uint32(E)))
G=c+12
H=int32(*_u16(a,uint32(G)))
I=c+14
J=int32(*_u16(a,uint32(I)))
S=Fn26842(m,Q,R,v,x,z,B,D,F,H,J,l8)
a=m.M
T=int32(*_u8(a,uint32(l7)))
U=Fn26843(m,v,x,z,B,D,F,H,J,l8)
a=m.M
Fn26844(m,S,T,U,c,w,y,A,C,E,G,I,l8)
a=m.M
e=e-1
c=c+l1<<1
continue
}
break
break
}
return
}
func Fn26857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,d,ax,ay,f,l,n,o,p,q,r,g,s,h,t,u int32
var v,w,x,y,az,aA,aB,z,aC,A,aD,B,aE,C,aF,D int32
var aG,E,aH,aI,F,G,H,I,J,K,L,N,O,P,Q,R int32
var c,e,aJ,aK,i,S,T,U,V,W,X,j,Y,k,Z,aa int32
var ab,ac,ad,ae,aL,aM,aN,af,aO,ag,aP,ah,aQ,ai,aR,aj int32
var aS,ak,aT,aU,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int32
b=l1<<1
d=0
for{if d!=8{ax=int32(*_u8(a,uint32(l3)))
ay=int32(*_u8(a,uint32(l2)))
f=d+(l0-l1<<3)
l=int32(*_u16(a,uint32(f)))
n=f+b
o=int32(*_u16(a,uint32(n)))
p=n+b
q=int32(*_u16(a,uint32(p)))
r=p+b
g=int32(*_u16(a,uint32(r)))
s=b+r
h=int32(*_u16(a,uint32(s)))
t=b+s
u=int32(*_u16(a,uint32(t)))
v=b+t
w=int32(*_u16(a,uint32(v)))
x=b+v
y=int32(*_u16(a,uint32(x)))
az=Fn26842(m,ax,ay,l,o,q,g,h,u,w,y,l8)
a=m.M
aA=int32(*_u8(a,uint32(l4)))
aB=Fn26843(m,l,o,q,g,h,u,w,y,l8)
a=m.M
z=x+l1*-20
aC=int32(*_u16(a,uint32(z)))
A=b+z
aD=int32(*_u16(a,uint32(A)))
B=b+A
aE=int32(*_u16(a,uint32(B)))
C=B+l1*18
aF=int32(*_u16(a,uint32(C)))
D=b+C
aG=int32(*_u16(a,uint32(D)))
E=b+D
aH=int32(*_u16(a,uint32(E)))
aI=Fn26843(m,aC,aD,aE,g,h,aF,aG,aH,l8)
a=m.M
F=E+l1*-26
G=F+b
H=G+b
I=H+l1<<2
J=I+b
K=J+b
L=K+b
N=L+b
O=N+b
P=O+b
Q=P+b
R=Q+b
Fn26856(m,az,aA,aB,aI,F,G,H,f,I,J,K,L,N,O,P,Q,R,R+b,l8)
a=m.M
d=d+2
continue
}
break
break
}
c=l1<<1
e=0
for{if e!=8{aJ=int32(*_u8(a,uint32(l6)))
aK=int32(*_u8(a,uint32(l5)))
i=e+(l0+8-l1<<3)
S=int32(*_u16(a,uint32(i)))
T=i+c
U=int32(*_u16(a,uint32(T)))
V=T+c
W=int32(*_u16(a,uint32(V)))
X=V+c
j=int32(*_u16(a,uint32(X)))
Y=c+X
k=int32(*_u16(a,uint32(Y)))
Z=c+Y
aa=int32(*_u16(a,uint32(Z)))
ab=c+Z
ac=int32(*_u16(a,uint32(ab)))
ad=c+ab
ae=int32(*_u16(a,uint32(ad)))
aL=Fn26842(m,aJ,aK,S,U,W,j,k,aa,ac,ae,l8)
a=m.M
aM=int32(*_u8(a,uint32(l7)))
aN=Fn26843(m,S,U,W,j,k,aa,ac,ae,l8)
a=m.M
af=ad+l1*-20
aO=int32(*_u16(a,uint32(af)))
ag=c+af
aP=int32(*_u16(a,uint32(ag)))
ah=c+ag
aQ=int32(*_u16(a,uint32(ah)))
ai=ah+l1*18
aR=int32(*_u16(a,uint32(ai)))
aj=c+ai
aS=int32(*_u16(a,uint32(aj)))
ak=c+aj
aT=int32(*_u16(a,uint32(ak)))
aU=Fn26843(m,aO,aP,aQ,j,k,aR,aS,aT,l8)
a=m.M
al=ak+l1*-26
am=al+c
an=am+c
ao=an+l1<<2
ap=ao+c
aq=ap+c
ar=aq+c
as=ar+c
at=as+c
au=at+c
av=au+c
aw=av+c
Fn26856(m,aL,aM,aN,aU,al,am,an,i,ao,ap,aq,ar,as,at,au,av,aw,aw+c,l8)
a=m.M
e=e+2
continue
}
break
break
}
return
}
func Fn26859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,b,X,Y,j,k,l,n,o,p,q,e,r,f,s,t int32
var u,v,w,x,Z,aa,ab,ac,y,ad,z,ae,A,af,B,ag int32
var C,ah,ai,g,c,aj,ak,D,E,F,G,H,I,J,h,K int32
var i,L,N,O,P,Q,R,al,am,an,ao,S,ap,T,aq,U int32
var ar,V,as,W,at,au int32
d=4
b=l0-14
for{if d!=0{X=int32(*_u8(a,uint32(l3)))
Y=int32(*_u8(a,uint32(l2)))
j=b+6
k=int32(*_u16(a,uint32(j)))
l=b+8
n=int32(*_u16(a,uint32(l)))
o=b+10
p=int32(*_u16(a,uint32(o)))
q=b+12
e=int32(*_u16(a,uint32(q)))
r=b+14
f=int32(*_u16(a,uint32(r)))
s=b+16
t=int32(*_u16(a,uint32(s)))
u=b+18
v=int32(*_u16(a,uint32(u)))
w=b+20
x=int32(*_u16(a,uint32(w)))
Z=Fn26842(m,X,Y,k,n,p,e,f,t,v,x,l8)
a=m.M
aa=int32(*_u8(a,uint32(l4)))
ab=Fn26843(m,k,n,p,e,f,t,v,x,l8)
a=m.M
ac=int32(*_u16(a,uint32(b)))
y=b+2
ad=int32(*_u16(a,uint32(y)))
z=b+4
ae=int32(*_u16(a,uint32(z)))
A=b+22
af=int32(*_u16(a,uint32(A)))
B=b+24
ag=int32(*_u16(a,uint32(B)))
C=b+26
ah=int32(*_u16(a,uint32(C)))
ai=Fn26843(m,ac,ad,ae,e,f,af,ag,ah,l8)
a=m.M
Fn26856(m,Z,aa,ab,ai,b,y,z,j,l,o,q,r,s,u,w,A,B,C,l8)
a=m.M
d=d-1
b=b+l1<<1
continue
}
break
break
}
g=4
c=l0+l1<<3-14
for{if g!=0{aj=int32(*_u8(a,uint32(l6)))
ak=int32(*_u8(a,uint32(l5)))
D=c+6
E=int32(*_u16(a,uint32(D)))
F=c+8
G=int32(*_u16(a,uint32(F)))
H=c+10
I=int32(*_u16(a,uint32(H)))
J=c+12
h=int32(*_u16(a,uint32(J)))
K=c+14
i=int32(*_u16(a,uint32(K)))
L=c+16
N=int32(*_u16(a,uint32(L)))
O=c+18
P=int32(*_u16(a,uint32(O)))
Q=c+20
R=int32(*_u16(a,uint32(Q)))
al=Fn26842(m,aj,ak,E,G,I,h,i,N,P,R,l8)
a=m.M
am=int32(*_u8(a,uint32(l7)))
an=Fn26843(m,E,G,I,h,i,N,P,R,l8)
a=m.M
ao=int32(*_u16(a,uint32(c)))
S=c+2
ap=int32(*_u16(a,uint32(S)))
T=c+4
aq=int32(*_u16(a,uint32(T)))
U=c+22
ar=int32(*_u16(a,uint32(U)))
V=c+24
as=int32(*_u16(a,uint32(V)))
W=c+26
at=int32(*_u16(a,uint32(W)))
au=Fn26843(m,ao,ap,aq,h,i,ar,as,at,l8)
a=m.M
Fn26856(m,al,am,an,au,c,S,T,D,F,H,J,K,L,O,Q,U,V,W,l8)
a=m.M
g=g-1
c=c+l1<<1
continue
}
break
break
}
return
}
func Fn26866(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[269])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[270])))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[271])))
return int32(int64(l1>>(uint(b)%32)<<(uint(c)%32))+int64(l2>>(uint(d)%32)))
}
func Fn26870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=1
Fn26871(m,l0,0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,a)
return
}
func Fn26873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,l0,a,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,1,a)
return
}
func Fn26874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,l0,a,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,1)
return
}
func Fn26875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,l0,a,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,a)
return
}
func Fn26876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=1
Fn26871(m,0,l0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,a)
return
}
func Fn26877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,a,l0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,1,a)
return
}
func Fn26878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,a,l0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,1)
return
}
func Fn26879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){var a int32
a=0
Fn26871(m,a,l0,l1,l2,l3,l4,l5,l6,l7,l8,l9,l10,a,a)
return
}
func Fn26906(m*base.Module,l0 int64)int32{var a,b int64
var c,d int32
a=l0
c=0
for{d=c+1
b=int64(uint64(a)>>7)
if b!=0{a=b
c=d
continue
}
break
break
}
return d
}
func Fn26910(m*base.Module,l0 int32,l1 int32)int32{var a,b,d,e,c int32
a=l1
b=0
a:if!(0<a){return b
}
d=Fn26909(m,l0)
e=m.ExcPending
if e==0{c=a-1
a=c
b=int32(int64(d<<(uint(c)%32))|int64(b))
goto a
}
return 0
}
func Fn26921(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int64
b= *_i64(a,uint32(l0)+224)
*_i64(a,uint32(l1)+16)=b
c= *_i64(a,uint32(l0)+216)
*_i64(a,uint32(l1)+8)=c
d= *_i64(a,uint32(l0)+208)
*_i64(a,uint32(l1))=d
return 0
}
func Fn27003(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l1)+8)
b=d-e
if b!=0{c=b
}else{f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
c=f-g
}
return c
}
func Fn27014(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c int32
a=l0+l1<<2+132
c= *(*int32)(unsafe.Add(b,uint32(a)))
*(*int32)(unsafe.Add(b,uint32(a)))=int32(int64(c)|int64(int32(1)<<(uint(l2)%32)))
return
}
func Fn27031(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[272]))))
if c==1{d= *(*int32)(unsafe.Add(b,uint32(l1+l2<<2)+uint32(_consts[273])))
a=base.B2i32(d==0)
}else{a=0
}
return a
}
func Fn27040(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+4)
c=int32(*_i16(a,uint32(l0)+22))
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0))
return b-c+(d-e)<<3
}
func Fn27041(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=l0+8
c= *_i32(a,uint32(b)+4)
d=int32(*_i16(a,uint32(b)+22))
e= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
return base.B2i32(g-h<int32(uint32(c-d+(e-f)<<3+7)>>3))
}
func Fn27058(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=11{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[274])))
a=b
}else{a=0
}
return a
}
func Fn27065(m*base.Module,l0 int32,l1 int32)int32{var a,b,d,c int32
a=l1
b=0
for{if 0<a{d=Fn27037(m,l0+8)
c=a-1
a=c
b=int32(int64(d<<(uint(c)%32))|int64(b))
continue
}
break
break
}
return b
}
func Fn27084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
b=Fn26910(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l3))=b+1
d=Fn26910(m,l0,l2)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l4))=d+1
return
}
a:return
}
func Fn27085(m*base.Module,l0 int32,l1 int32){a:=m.M
var c int64
var d,e,b,f int32
c= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+56)=c
d=Fn26909(m,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{goto c
}
b:return
a:return
c:b=16
Fn27084(m,l1,b,b,l0+56,l0+60)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn27112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(b))
d=int32(*_u8(a,uint32(c)+132))
if d==0{goto a
}
b:return
a:Fn27203(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn27113(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,d,i,j,c,k,e,l,n,b,o,f,p,q,r int32
g= *_i32(a,uint32(l0)+uint32(_consts[266]))
h=int32(*_u8(a,uint32(g)+77))
if h!=0{b=0
goto a
}
d=1
i=int32(*_u8(a,uint32(l1)+12))
if i!=d{b=d
goto a
}
j= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(j))
k=int32(*_u8(a,uint32(c)+155))
if k&128!=0{b=0
goto a
}
e=0
l=int32(*_i8(a,uint32(c)+16))
if e<l{b=e
goto a
}
n=int32(*_u8(a,uint32(c)+3))
b=base.B2i32(n==13)
a:if b!=0{goto b
}
c:return
b:o= *_i32(a,uint32(l1)+4048)
f= *_i32(a,uint32(o))
p=int32(*_u8(a,uint32(f)))
q=int32(*_u8(a,uint32(f)+133))
Fn26370(m,l1,p,q)
a=m.M
r=m.ExcPending
if r==0{goto c
}
return
}
func Fn27133(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var d,a,b,c int32
d=l1
a=l0
b=l2
for{if b!=0{*(*uint8)(unsafe.Add(e,uint32(a)))=uint8(d)
c=1
a=a+c
b=b-c
continue
}
break
break
}
return
}
func Fn27140(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var f,a,d,b,c int32
f=int32(*(*uint8)(unsafe.Add(e,uint32(l0<<2+24791040+l1<<1+l2))))
a=int32(*(*uint8)(unsafe.Add(e,uint32(f)+uint32(_consts[275]))))
d=3
switch a-11{case 0,1:b=d
goto a
case 2,3,4,5:goto c
case 6:goto d
case 7:goto e
default:}
if a==4{b=d
goto a
}
c:b=a
a:c=b
b:return c
d:c=9
goto b
e:c=10
goto b
}
func Fn27150(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=int32(*(*int8)(unsafe.Add(b,uint32(l0)+17)))
if a<=0{return 0
}
c=int32(*(*int8)(unsafe.Add(b,uint32(l0)+16)))
return base.B2i32(uint32(a)<5)^base.B2i32(4<c)
}
func Fn27152(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,c,d,e int32
f=int32(*_u8(a,uint32(l0)+uint32(_consts[276])))
g=int32(*_u8(a,uint32(l0)+uint32(_consts[277])))
b=f+g
c=int32(*_u8(a,uint32(l0)+uint32(_consts[278])))
if uint32(b)<=uint32(c){d=2
}else{d=0
}
if c==b{e=1
}else{e=d
}
return e
}
func Fn27153(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
a=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[277]))))
b=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[276]))))
if uint32(b)<=uint32(a){c=2
}else{c=0
}
if b==a{d=1
}else{d=c
}
return d
}
func Fn27155(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
a=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[279]))))
b=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[278]))))
if uint32(b)<=uint32(a){c=2
}else{c=0
}
if b==a{d=1
}else{d=c
}
return d
}
func Fn27156(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,c,d,e int32
f=int32(*_u8(a,uint32(l0)+uint32(_consts[280])))
g=int32(*_u8(a,uint32(l0)+uint32(_consts[281])))
b=f+g
c=int32(*_u8(a,uint32(l0)+uint32(_consts[282])))
if uint32(c)<=uint32(b){d=2
}else{d=0
}
if c==b{e=1
}else{e=d
}
return e
}
func Fn27157(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
a=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[281]))))
b=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+uint32(_consts[280]))))
if uint32(b)<=uint32(a){c=2
}else{c=0
}
if b==a{d=1
}else{d=c
}
return d
}
func Fn27170(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(l1&253!=13)&base.B2i32(2<uint32(l1))&(base.B2i32(l0!=0)&base.B2i32(l1&254!=14))
}
func Fn27174(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[283]))))
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[284]))))
if uint32(a)<uint32(b){c=a
}else{c=b
}
return base.B2i32(7<uint32(c))
}
func Fn27176(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,f,c,g,d int32
a=l0+l1<<1
b=int32(*(*uint16)(unsafe.Add(e,uint32(a)+2)))
f=base.B2i32(uint32(b)<640)
if uint32(b)<640{c=2
}else{c=0
}
g=int32(*(*uint16)(unsafe.Add(e,uint32(a))))
if 639<uint32(g){d=f
}else{d=c
}
return d
}
func Fn27194(m*base.Module,l0 int32){a:=m.M
var b,d int32
var c int64
if l0!=0{b= *_i32(a,uint32(l0))
if b!=0{d= *_i32(a,uint32(b-4))
Fn38023(m,d)
a=m.M
}else{}
*_i32(a,uint32(l0)+16)=0
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
}else{}
return
}
func Fn27201(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+uint32(_consts[285]))
*_i32(a,uint32(b)+1364)=1
c= *_i32(a,uint32(l0)+uint32(_consts[286]))
Fn27079(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+uint32(_consts[285]))=0
return
}
func Fn27217(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+40)=8
*_i64(a,uint32(l0)+32)=4294967296
*_i64(a,uint32(l0)+24)=193273528365000
*_i32(a,uint32(l0))=1
return
}
func Fn27218(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+40)=8
*_i64(a,uint32(l0)+32)=4294967296
*_i64(a,uint32(l0)+24)=85899345990000
*_i32(a,uint32(l0))=0
return
}
func Fn27231(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c,f int32
Fn29061(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l1))
if b!=0{goto b
}
c:return
a:return
b:Fn26208(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c= *_i32(a,uint32(l1))
if c!=0{goto d
}
e: *_i32(a,uint32(l1))=0
goto c
d:f= *_i32(a,uint32(c-4))
Fn38023(m,f)
a=m.M
goto e
}
func Fn27235(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l1))
if l0!=b{if b!=0{c= *_i32(a,uint32(b-4))
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(l1))=0
}else{}
return
}
func Fn27241(m*base.Module,l0 int32,l1 int64)int64{b:=m.M
var a,c,d,e int64
a= *(*int64)(unsafe.Add(b,uint32(l0)))
c=base.I64_div_s(a,int64(2))
d=int64(*(*int32)(unsafe.Add(b,uint32(l0)+8)))
e=base.I64_div_s(c-base.I64_extend_i32_u(base.B2i32(1<a))+l1*d,a)
return e
}
func Fn27395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+2824)
e= *_i32(a,uint32(d)+228)
b= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+uint32(_consts[287]))=b
if 2<=uint32(b){c=8
}else{c=0
}
return c
}
func Fn27404(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+228)
e= *_i32(a,uint32(d)+uint32(_consts[288]))
*_i32(a,uint32(b))=e
return 0
}
func Fn27406(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+228)
e= *_i32(a,uint32(d)+uint32(_consts[289]))
*_i32(a,uint32(b))=e
return 0
}
func Fn27414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+uint32(_consts[290]))
*_i32(a,uint32(b))=d
return 0
}
func Fn27416(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+uint32(_consts[291]))
*_i32(a,uint32(b))=d+1
return 0
}
func Fn27418(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+228)
e= *_i32(a,uint32(d)+uint32(_consts[292]))
*_i32(a,uint32(b))=e
return 0
}
func Fn27451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var c,f,n,g,h,o,y,z,d,e,i,j,k,p,b,q int32
var r,s,t int32
var u,A,v,l,w,x int64
c=0
f=l1<<2
n=base.B2i32(f==c)
if n==c{goto a
}
b:if n==0{goto c
}
d:g=0
h=l1<<2
o=base.B2i32(h==g)
if o==g{goto e
}
f:if o==0{goto g
}
h:y=int32(*_u16(a,uint32(l2)+2))
z=int32(*_u16(a,uint32(l2)))
d=g
i:e=d
i=l8+d<<1
j:if e<l1{goto k
}
*_u16(a,uint32(l7))=uint16(d)
return
a:base.MemoryFill(m,l4,int32(0),f)
goto b
c:base.MemoryFill(m,l5,int32(0),f)
goto d
e:base.MemoryFill(m,l4,int32(0),h)
goto f
g:base.MemoryFill(m,l5,int32(0),h)
goto h
k:j=int32(*_u16(a,uint32(i)))
k=base.I32_extend16_s(j)<<2
p= *_i32(a,uint32(l0+k))
b=p>>31
u=base.I64_extend_i32_s(p^b-b)
q=base.B2i32(j!=0)<<1
r=int32(*_i16(a,uint32(l6+q)))
if u<<(uint(base.I64_extend_i32_u(int32(1)))%64)<base.I64_extend_i32_s(r){goto l
}
A=int64(*_i16(a,uint32(l3+q)))
if j!=0{goto m
}
s=z
n:v=u+base.I64_extend_i32_s((0+base.I32_extend16_s(s))>>(uint(c)%32))
if v<= -32768{goto o
}
l=v
p:if 32767<=l{goto q
}
w=l
r:x=A*w>>(uint(base.I64_extend_i32_u(int32(16)))%64)
if x!=0{t=base.I32_wrap_i64(x)
*_i32(a,uint32(l4+k))=b^t-b
*_i32(a,uint32(l5+k))=r*t>>(uint(c)%32)^b-b
d=e+1
goto i
}
l:e=e+1
i=i+2
goto j
m:s=y
goto n
o:l= -32768
goto p
q:w=32767
goto r
}
func Fn27476(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,g,h,c,d,l,e,i,n,o,j,p,q,k,r int32
var s int32
b=l2
for{if 0<b{f=1
g=b-f
h=int32(uint32(l1)>>(uint(g)%32))&f
c= *_i32(a,uint32(l0)+4)
d=base.I32_div_s(c,int32(8))
l= *_i32(a,uint32(l0))
e=d+l
i=c-d<<3
if i==0{n=h<<7
*_u8(a,uint32(e))=uint8(n)
}else{o=int32(*_u8(a,uint32(e)))
j=7-i
p=o&base.I32_rotl(int32(-2),j)
*_u8(a,uint32(e))=uint8(p)
q= *_i32(a,uint32(l0))
k=q+d
r=int32(*_u8(a,uint32(k)))
s=int32(int64(r)|int64(h<<(uint(j)%32)))
*_u8(a,uint32(k))=uint8(s)
}
*_i32(a,uint32(l0)+4)=c+1
b=g
continue
}
break
break
}
return
}
func Fn27486(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var a,b,e,f,c,g,h,i,j,k int32
var l int64
a=l2
for{if 0<a{b=1
e=a-b
f=int32(uint32(l1)>>(uint(e)%32))&b
c=l0+16
l= *(*int64)(unsafe.Add(d,uint32(c)+16))
g=int32(*(*uint16)(unsafe.Add(d,uint32(c)+24)))
h=int32(uint32(g&-256)>>(uint(b)%32))+4
i=g-h
if f!=0{j=i
}else{j=0
}
if f!=0{k=h
}else{k=i
}
Fn27470(m,c,l+base.I64_extend_i32_u(j),k)
d=m.M
a=e
continue
}
break
break
}
return
}
func Fn27496(m*base.Module,l0 int32){a:=m.M
var k,b,f,g,c,d,l,e,h,n,o,i,p,q,j,r int32
var s int32
k=int32(*_u8(a,uint32(l0)+4))
if k&7==0{b=8
for{if 0<b{f=1
g=b-f
Fn27475(m,l0,int32(base.Ui32(int32(128))>>(uint(g)%32))&f)
a=m.M
b=g
continue
}
break
break
}
return
}
c= *_i32(a,uint32(l0)+4)
d=base.I32_div_s(c,int32(8))
l= *_i32(a,uint32(l0))
e=d+l
h=c-d<<3
if h==0{n=128
*_u8(a,uint32(e))=uint8(n)
}else{o=int32(*_u8(a,uint32(e)))
i=7-h
p=o&base.I32_rotl(int32(-2),i)
*_u8(a,uint32(e))=uint8(p)
q= *_i32(a,uint32(l0))
j=q+d
r=int32(*_u8(a,uint32(j)))
s=int32(int64(r)|int64(int32(1)<<(uint(i)%32)))
*_u8(a,uint32(j))=uint8(s)
}
*_i32(a,uint32(l0)+4)=c+1
return
}
func Fn27504(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,p,d,h,q,r,i,s,t,j,u,v,k,e,f int32
var w,g,l,x,y,n,z,A,o,B,C int32
if l1!=0{b= *_i32(a,uint32(l0)+4)
c=base.I32_div_s(b,int32(8))
p= *_i32(a,uint32(l0))
d=c+p
h=b-c<<3
if h==0{q=128
*_u8(a,uint32(d))=uint8(q)
}else{r=int32(*_u8(a,uint32(d)))
i=7-h
s=r&base.I32_rotl(int32(-2),i)
*_u8(a,uint32(d))=uint8(s)
t= *_i32(a,uint32(l0))
j=t+c
u=int32(*_u8(a,uint32(j)))
v=int32(int64(u)|int64(int32(1)<<(uint(i)%32)))
*_u8(a,uint32(j))=uint8(v)
}
*_i32(a,uint32(l0)+4)=b+1
Fn27476(m,l0,l1,7)
a=m.M
return
}
k=0
e= *_i32(a,uint32(l0)+4)
f=base.I32_div_s(e,int32(8))
w= *_i32(a,uint32(l0))
g=f+w
l=e-f<<3
if l==k{x=0
*_u8(a,uint32(g))=uint8(x)
}else{y=int32(*_u8(a,uint32(g)))
n=7-l
z=y&base.I32_rotl(int32(-2),n)
*_u8(a,uint32(g))=uint8(z)
A= *_i32(a,uint32(l0))
o=A+f
B=int32(*_u8(a,uint32(o)))
C=int32(int64(B)|int64(k<<(uint(n)%32)))
*_u8(a,uint32(o))=uint8(C)
}
*_i32(a,uint32(l0)+4)=e+1
return
}
func Fn27509(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c int64
var d,a,e int32
b=base.I64_extend_i32_u(l1)
d=0
for{a=d+1
c=int64(uint64(b)>>7)
if c!=0{b=c
d=a
continue
}
break
break
}
if l1!=0{e=l0+l2
base.MemoryCopy(m,e+a,e,l1)
}else{}
return a
}
func Fn27526(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[293]))))
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[294]))))
if uint32(a)<uint32(b){c=a
}else{c=b
}
return base.B2i32(7<uint32(c))
}
func Fn27536(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[295])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[296])))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[297])))
return int32(int64(l1>>(uint(b)%32)<<(uint(c)%32))+int64(l2>>(uint(d)%32)))
}
func Fn27548(m*base.Module,l0 int32)int32{c:=m.M
var e,f,d,b,a,g int32
e=l0
f=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(f)<124{goto a
}
d=124
b=Fn26112(m,d)
c=m.M
if b==0{goto a
}
base.MemoryFill(m,b,int32(0),d)
a=b
b:if a!=0{goto c
}
d:return a
a:a=0
goto b
c: *(*uint8)(unsafe.Add(c,uint32(a)+1))=uint8(e)
g=0
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(g)
goto d
}
func Fn27554(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+uint32(_consts[298]))=b
*_i64(a,uint32(l0)+uint32(_consts[299]))=b
*_i32(a,uint32(l0)+uint32(_consts[300]))=0
return
}
func Fn27557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1)+uint32(_consts[205]))
c= *_i32(a,uint32(b)+140)
d=Fn27556(m,l0,l1,l2,l3,l4,int32(uint32(c)>>3)&1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn27573(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
a=0
for{if a==8{break
}
c= *(*int32)(unsafe.Add(b,uint32(l0+a)))
if c!=0{d= *(*int32)(unsafe.Add(b,uint32(c-4)))
Fn38023(m,d)
b=m.M
}else{}
a=a+4
continue
break
}
return
}
func Fn27603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){var a,b int32
Fn27604(m,l0,l1,l2,l3,l4,l5,l6)
a=m.ExcPending
if a!=0{goto a
}
Fn27605(m,l0,l1,l2,l6,l7)
b=m.ExcPending
if b==0{return
}
a:return
}
func Fn27609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,c,l,n int32
if uint32(l4)<=8{d= *_i32(a,uint32(l1)+4048)
e= *_i32(a,uint32(d))
f=int32(*_u16(a,uint32(e)+155))
b=l1+l2*1336+f&7*76+744
}else{b=l0+7192
}
g=Fn27033(m,l3)
a=m.M
h= *_i32(a,uint32(b+g<<2))
*_i32(a,uint32(l5)+8)=h
if uint32(l4)<=8{i= *_i32(a,uint32(l1)+4048)
j= *_i32(a,uint32(i))
k=int32(*_u16(a,uint32(j)+155))
c=l1+l2*1336+k&7*76+136
}else{c=l0+3544
}
l=Fn27033(m,l3)
a=m.M
n= *_i32(a,uint32(c+l<<2))
*_i32(a,uint32(l5)+12)=n
return
}
func Fn27623(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,a,c int32
b=l0>>3
if b!=0{a=base.I32_clz(b)^31
}else{a=0
}
if a!=0{c=int32(-2)<<(uint(a+2)%32)
}else{c=0
}
*(*int32)(unsafe.Add(d,uint32(l1)))=l0+c
return a
}
func Fn27626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,A,e,j,k,f,g,l,n,o,p,q,r,B,s,h int32
var t,u,v,b,i,c,w,x,C,D int32
var y,z int64
d=l0+16
if l1<=0{e=32768
}else{A=int32(*_u16(a,uint32(l2+l1<<1-2)))
e=A
}
j=1
k=l3-j
f=int32(*_u16(a,uint32(d)+24))
g=int32(uint32(f)>>8)
l=int32(*_u16(a,uint32(l2+l1<<(uint(j)%32))))
y= *_i64(a,uint32(d)+16)
if uint32(e)<=32767{n=2
o=6
p=1
q=(l3-l1)<<(uint(n)%32)+int32(uint32(g*int32(uint32(e)>>(uint(o)%32)))>>(uint(p)%32))
r=(l1-k)<<(uint(n)%32)-int32(uint32(g*int32(uint32(l)>>(uint(o)%32)))>>(uint(p)%32))+q
z=y+base.I64_extend_i32_u(f-q)
}else{r=(l1-k)<<2+f-int32(uint32(g*int32(uint32(l)>>6))>>1)
z=y
}
Fn27470(m,d,z,r)
a=m.M
B=int32(*_u8(a,uint32(l0)+48))
if B!=0{s=1
h=l2+l3<<(uint(s)%32)
t=int32(*_u16(a,uint32(h)))
u=4
v=int32(uint32(t)>>(uint(u)%32))+base.B2i32(3<uint32(l3))+u
b=l2
i=0
for{c=int32(*_u16(a,uint32(b)))
if i<base.I32_extend8_s(l1){w=c+(32768-c)>>(uint(v)%32)
}else{w=c-int32(uint32(c)>>(uint(v)%32))
}
*_u16(a,uint32(b))=uint16(w)
x=i+1
if l3-s!=x{b=b+2
i=x
continue
}
break
break
}
C=int32(*_u16(a,uint32(h)))
D=C+base.B2i32(uint32(t)<32)
*_u16(a,uint32(h))=uint16(D)
}else{}
return
}
func Fn28203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(64==e)==0{f=d
a=0
for{if base.B2i32(128==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(32==e)==0{f=d
a=0
for{if base.B2i32(128==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28215(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var g,h,i,b,c,d,e,f,a,n,o,j,k int32
g=1
h=64
i=0
b=l0
c=l2
d=i
e=i
for{if base.B2i32(h==e)==0{f=d
a=0
for{if base.B2i32(h==a)==0{n=int32(*(*uint8)(unsafe.Add(l,uint32(b+a))))
o=int32(*(*uint8)(unsafe.Add(l,uint32(c+a))))
j=n-o
k=j>>31
f=f+(j^k-k)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(32==e)==0{f=d
a=0
for{if base.B2i32(64==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28227(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(16==e)==0{f=d
a=0
for{if base.B2i32(64==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var g,h,i,b,c,d,e,f,a,n,o,j,k int32
g=1
h=32
i=0
b=l0
c=l2
d=i
e=i
for{if base.B2i32(h==e)==0{f=d
a=0
for{if base.B2i32(h==a)==0{n=int32(*(*uint8)(unsafe.Add(l,uint32(b+a))))
o=int32(*(*uint8)(unsafe.Add(l,uint32(c+a))))
j=n-o
k=j>>31
f=f+(j^k-k)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(16==e)==0{f=d
a=0
for{if base.B2i32(32==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(8==e)==0{f=d
a=0
for{if base.B2i32(32==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var g,h,i,b,c,d,e,f,a,n,o,j,k int32
g=1
h=16
i=0
b=l0
c=l2
d=i
e=i
for{if base.B2i32(h==e)==0{f=d
a=0
for{if base.B2i32(h==a)==0{n=int32(*(*uint8)(unsafe.Add(l,uint32(b+a))))
o=int32(*(*uint8)(unsafe.Add(l,uint32(c+a))))
j=n-o
k=j>>31
f=f+(j^k-k)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(8==e)==0{f=d
a=0
for{if base.B2i32(16==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var g,h,i,b,c,d,e,f,a,n,o,j,k int32
g=1
h=8
i=0
b=l0
c=l2
d=i
e=i
for{if base.B2i32(h==e)==0{f=d
a=0
for{if base.B2i32(h==a)==0{n=int32(*(*uint8)(unsafe.Add(l,uint32(b+a))))
o=int32(*(*uint8)(unsafe.Add(l,uint32(c+a))))
j=n-o
k=j>>31
f=f+(j^k-k)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(8==e)==0{f=d
a=0
for{if base.B2i32(4==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(16==e)==0{f=d
a=0
for{if base.B2i32(8==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(32==e)==0{f=d
a=0
for{if base.B2i32(16==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var g,h,b,c,d,e,f,a,l,n,i,j int32
g=1
h=0
b=l0
c=l2
d=h
e=h
for{if base.B2i32(8==e)==0{f=d
a=0
for{if base.B2i32(64==a)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(b+a))))
n=int32(*(*uint8)(unsafe.Add(k,uint32(c+a))))
i=l-n
j=i>>31
f=f+(i^j-j)
a=a+1
continue
}
break
break
}
b=b+l1<<(uint(g)%32)
c=c+l3<<(uint(g)%32)
d=f
e=e+1
continue
}
break
break
}
return d<<1
}
func Fn28317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(64==f)==0{g=e
b=0
for{if base.B2i32(b==256)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(32==f)==0{g=e
b=0
for{if base.B2i32(b==256)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28329(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(64==f)==0{g=e
b=0
for{if base.B2i32(b==128)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(32==f)==0{g=e
b=0
for{if base.B2i32(b==128)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(16==f)==0{g=e
b=0
for{if base.B2i32(b==128)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(32==f)==0{g=e
b=0
for{if base.B2i32(b==64)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(16==f)==0{g=e
b=0
for{if base.B2i32(b==64)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(8==f)==0{g=e
b=0
for{if base.B2i32(b==64)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(16==f)==0{g=e
b=0
for{if base.B2i32(b==32)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(8==f)==0{g=e
b=0
for{if base.B2i32(b==32)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28381(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(8==f)==0{g=e
b=0
for{if base.B2i32(b==16)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var a,h,i,c,d,e,f,g,b,n,o,j,k int32
a=1
h=8
i=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=i
f=i
for{if base.B2i32(h==f)==0{g=e
b=0
for{if base.B2i32(b==h)==0{n=int32(*(*uint16)(unsafe.Add(l,uint32(c+b))))
o=int32(*(*uint16)(unsafe.Add(l,uint32(d+b))))
j=n-o
k=j>>31
g=j^k-k+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var a,h,i,c,d,e,f,g,b,n,o,j,k int32
a=1
h=16
i=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=i
f=i
for{if base.B2i32(h==f)==0{g=e
b=0
for{if base.B2i32(b==h)==0{n=int32(*(*uint16)(unsafe.Add(l,uint32(c+b))))
o=int32(*(*uint16)(unsafe.Add(l,uint32(d+b))))
j=n-o
k=j>>31
g=j^k-k+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var a,h,i,c,d,e,f,g,b,n,o,j,k int32
a=1
h=32
i=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=i
f=i
for{if base.B2i32(h==f)==0{g=e
b=0
for{if base.B2i32(b==h)==0{n=int32(*(*uint16)(unsafe.Add(l,uint32(c+b))))
o=int32(*(*uint16)(unsafe.Add(l,uint32(d+b))))
j=n-o
k=j>>31
g=j^k-k+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{k:=m.M
var a,h,c,d,e,f,g,b,l,n,i,j int32
a=1
h=0
c=l0<<(uint(a)%32)
d=l2<<(uint(a)%32)
e=h
f=h
for{if base.B2i32(8==f)==0{g=e
b=0
for{if base.B2i32(b==128)==0{l=int32(*(*uint16)(unsafe.Add(k,uint32(c+b))))
n=int32(*(*uint16)(unsafe.Add(k,uint32(d+b))))
i=l-n
j=i>>31
g=i^j-j+g
b=b+2
continue
}
break
break
}
c=c+l1<<(uint(a)%32)<<(uint(a)%32)
d=d+l3<<(uint(a)%32)<<(uint(a)%32)
e=g
f=f+1
continue
}
break
break
}
return e<<1
}
func Fn28534(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=17527
Fn28533(m,l0,l1,l2,2,a,a,17534)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn28535(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=17530
Fn28533(m,l0,l1,l2,4,a,a,17535)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn28537(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=17531
Fn28533(m,l0,l1,l2,8,a,a,17536)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn28539(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=17532
Fn28533(m,l0,l1,l2,16,a,a,17537)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn28541(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=17533
Fn28533(m,l0,l1,l2,32,a,a,17538)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn28543(m*base.Module,l0 int32,l1 float32)float32{var a float32
a=base.F32_convert_i32_s(l0)
return base.F32_mul(base.F32_mul(base.F32_mul(base.F32_div(base.F32_mul(l1,l1),float32(10000)),a),a),float32(0.125))
}
func Fn28545(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f int32
if l0!=0{b= *_i32(a,uint32(l0))
if b!=0{d= *_i32(a,uint32(b-4))
Fn38023(m,d)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+4)
if c!=0{e= *_i32(a,uint32(c-4))
Fn38023(m,e)
a=m.M
}else{}
if l0!=0{f= *_i32(a,uint32(l0-4))
Fn38023(m,f)
a=m.M
}else{}
}else{}
return
}
func Fn28552(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c int32
var d,b float64
c= *_i32(a,uint32(l0)+32)
d= *_f64(a,uint32(l0)+24)
b= *_f64(a,uint32(l0)+16)
return base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l1),base.F64_convert_i32_s(c-1)),base.F64_sub(d,b)),b)
}
func Fn28559(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,b float32
var c int32
a=float32(0)
e= *(*float32)(unsafe.Add(d,uint32(l0)+4))
f= *(*float32)(unsafe.Add(d,uint32(l1)+4))
b=base.F32_sub(e,f)
if base.F32_lt(b,a)!=0{c= -1
}else{c=base.F32_gt(b,a)
}
return c
}
func Fn28576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{j:=m.M
var q,k,c,l,n,o,d,e,a,f int32
var p,b,g,h,i,r,s int64
q= *(*int32)(unsafe.Add(j,uint32(l0)+40))
k= *(*int32)(unsafe.Add(j,uint32(l0)+32))
p=0
c=0
if c<l4{l=l4
}else{l=c
}
n=0
if n<l2{o=l2
}else{o=n
}
d=q+k*l3+l1
b=p
e=c
g=p
for{if base.B2i32(e==l)==0{h=b
a=0
i=g
for{if base.B2i32(a==o)==0{f=int32(*(*uint8)(unsafe.Add(j,uint32(d+a))))
h=h+base.I64_extend_i32_u(f)
a=a+1
i=i+base.I64_extend_i32_u(f*f)
continue
}
break
break
}
d=d+k
b=h
e=e+1
g=i
continue
}
break
break
}
r=base.I64_div_u_s(b*b,base.I64_extend_i32_s(l2*l4))
s=base.I64_div_u_s(g-r,base.I64_extend_i32_s(l2*l4))
return s
}
func Fn28577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{j:=m.M
var q,k,c,l,n,o,d,e,a,f int32
var p,b,g,h,i,r,s int64
q= *(*int32)(unsafe.Add(j,uint32(l0)+44))
k= *(*int32)(unsafe.Add(j,uint32(l0)+36))
p=0
c=0
if c<l4{l=l4
}else{l=c
}
n=0
if n<l2{o=l2
}else{o=n
}
d=q+k*l3+l1
b=p
e=c
g=p
for{if base.B2i32(e==l)==0{h=b
a=0
i=g
for{if base.B2i32(a==o)==0{f=int32(*(*uint8)(unsafe.Add(j,uint32(d+a))))
h=h+base.I64_extend_i32_u(f)
a=a+1
i=i+base.I64_extend_i32_u(f*f)
continue
}
break
break
}
d=d+k
b=h
e=e+1
g=i
continue
}
break
break
}
r=base.I64_div_u_s(b*b,base.I64_extend_i32_s(l2*l4))
s=base.I64_div_u_s(g-r,base.I64_extend_i32_s(l2*l4))
return s
}
func Fn28578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{j:=m.M
var q,k,c,l,n,o,d,e,a,f int32
var p,b,g,h,i,r,s int64
q= *(*int32)(unsafe.Add(j,uint32(l0)+48))
k= *(*int32)(unsafe.Add(j,uint32(l0)+36))
p=0
c=0
if c<l4{l=l4
}else{l=c
}
n=0
if n<l2{o=l2
}else{o=n
}
d=q+k*l3+l1
b=p
e=c
g=p
for{if base.B2i32(e==l)==0{h=b
a=0
i=g
for{if base.B2i32(a==o)==0{f=int32(*(*uint8)(unsafe.Add(j,uint32(d+a))))
h=h+base.I64_extend_i32_u(f)
a=a+1
i=i+base.I64_extend_i32_u(f*f)
continue
}
break
break
}
d=d+k
b=h
e=e+1
g=i
continue
}
break
break
}
r=base.I64_div_u_s(b*b,base.I64_extend_i32_s(l2*l4))
s=base.I64_div_u_s(g-r,base.I64_extend_i32_s(l2*l4))
return s
}
func Fn28581(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var h,b,i,c,e,f,v,j,w,k,l,g,x,y,n,z int32
var A,B,C,o,p,q,d,r int32
var E,s,F,D,t,u,G int64
h= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+32)
i= *_i32(a,uint32(l1)+40)
c= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+24)
v=16
j=base.I32_div_s(f,v)
w=4
k=f-j<<(uint(w)%32)
l=base.I32_div_s(e,v)
g=e-l<<(uint(w)%32)
if g<=0{s=0
}else{x=e-g
E=Fn28574(m,h+x,b,i+x,c,g,f)
a=m.M
s=E
}
if 0<k{y=f-k
F=Fn28574(m,h+y*b,b,i+c*y,c,e-g,k)
a=m.M
D=F+s
}else{D=s
}
n=0
if n<j{z=j
}else{z=n
}
A=4
B=0
if B<l{C=l
}else{C=B
}
o=h
p=i
q=n
t=D
for{if q!=z{d=0
u=t
for{if C<<4!=d{r=16
G=Fn28574(m,o+d,b,p+d,c,r,r)
a=m.M
d=d+r
u=G+u
continue
}
break
break
}
o=o+b<<(uint(A)%32)
p=p+c<<(uint(A)%32)
q=q+1
t=u
continue
}
break
break
}
return t
}
func Fn28584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{k:=m.M
var s,l,b,n,o,p,q,c,d,e,f,g int32
var r,a,h,i,j,t,u int64
s= *(*int32)(unsafe.Add(k,uint32(l0)+40))
l= *(*int32)(unsafe.Add(k,uint32(l0)+32))
r=0
b=0
if b<l4{n=l4
}else{n=b
}
o=0
if o<l2{p=l2
}else{p=o
}
q=1
a=r
c=b
d=(s+l*l3+l1)<<(uint(q)%32)
h=r
for{if base.B2i32(c==n)==0{e=d
f=p
i=a
j=h
for{if f!=0{g=int32(*(*uint16)(unsafe.Add(k,uint32(e))))
e=e+2
f=f-1
i=i+base.I64_extend_i32_u(g)
j=j+base.I64_extend_i32_u(g*g)
continue
}
break
break
}
a=i
c=c+1
d=d+l<<(uint(q)%32)
h=j
continue
}
break
break
}
t=base.I64_div_u_s(a*a,base.I64_extend_i32_s(l2*l4))
u=base.I64_div_u_s(h-t,base.I64_extend_i32_s(l2*l4))
return u
}
func Fn28585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{k:=m.M
var s,l,b,n,o,p,q,c,d,e,f,g int32
var r,a,h,i,j,t,u int64
s= *(*int32)(unsafe.Add(k,uint32(l0)+44))
l= *(*int32)(unsafe.Add(k,uint32(l0)+36))
r=0
b=0
if b<l4{n=l4
}else{n=b
}
o=0
if o<l2{p=l2
}else{p=o
}
q=1
a=r
c=b
d=(s+l*l3+l1)<<(uint(q)%32)
h=r
for{if base.B2i32(c==n)==0{e=d
f=p
i=a
j=h
for{if f!=0{g=int32(*(*uint16)(unsafe.Add(k,uint32(e))))
e=e+2
f=f-1
i=i+base.I64_extend_i32_u(g)
j=j+base.I64_extend_i32_u(g*g)
continue
}
break
break
}
a=i
c=c+1
d=d+l<<(uint(q)%32)
h=j
continue
}
break
break
}
t=base.I64_div_u_s(a*a,base.I64_extend_i32_s(l2*l4))
u=base.I64_div_u_s(h-t,base.I64_extend_i32_s(l2*l4))
return u
}
func Fn28586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{k:=m.M
var s,l,b,n,o,p,q,c,d,e,f,g int32
var r,a,h,i,j,t,u int64
s= *(*int32)(unsafe.Add(k,uint32(l0)+48))
l= *(*int32)(unsafe.Add(k,uint32(l0)+36))
r=0
b=0
if b<l4{n=l4
}else{n=b
}
o=0
if o<l2{p=l2
}else{p=o
}
q=1
a=r
c=b
d=(s+l*l3+l1)<<(uint(q)%32)
h=r
for{if base.B2i32(c==n)==0{e=d
f=p
i=a
j=h
for{if f!=0{g=int32(*(*uint16)(unsafe.Add(k,uint32(e))))
e=e+2
f=f-1
i=i+base.I64_extend_i32_u(g)
j=j+base.I64_extend_i32_u(g*g)
continue
}
break
break
}
a=i
c=c+1
d=d+l<<(uint(q)%32)
h=j
continue
}
break
break
}
t=base.I64_div_u_s(a*a,base.I64_extend_i32_s(l2*l4))
u=base.I64_div_u_s(h-t,base.I64_extend_i32_s(l2*l4))
return u
}
func Fn28590(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var h,b,i,c,e,f,v,j,w,k,l,g,x,y,n,z int32
var A,B,C,o,p,q,d,r int32
var E,s,F,D,t,u,G int64
h= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+32)
i= *_i32(a,uint32(l1)+40)
c= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+24)
v=16
j=base.I32_div_s(f,v)
w=4
k=f-j<<(uint(w)%32)
l=base.I32_div_s(e,v)
g=e-l<<(uint(w)%32)
if g<=0{s=0
}else{x=e-g
E=Fn28589(m,h+x,b,i+x,c,g,f)
a=m.M
s=E
}
if 0<k{y=f-k
F=Fn28589(m,h+y*b,b,i+c*y,c,e-g,k)
a=m.M
D=F+s
}else{D=s
}
n=0
if n<j{z=j
}else{z=n
}
A=4
B=0
if B<l{C=l
}else{C=B
}
o=h
p=i
q=n
t=D
for{if q!=z{d=0
u=t
for{if C<<4!=d{r=16
G=Fn28575(m,o+d,b,p+d,c,r,r)
a=m.M
d=d+r
u=G+u
continue
}
break
break
}
o=o+b<<(uint(A)%32)
p=p+c<<(uint(A)%32)
q=q+1
t=u
continue
}
break
break
}
return t
}
func Fn29057(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0)+56)
if b!=0{d= *_i32(a,uint32(b-4))
Fn38023(m,d)
a=m.M
}else{}
*_i32(a,uint32(l0)+56)=0
c= *_i32(a,uint32(l0)+48)
if c!=0{e= *_i32(a,uint32(c-4))
Fn38023(m,e)
a=m.M
}else{}
*_i32(a,uint32(l0)+48)=0
return
}
func Fn29070(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=0
d= *_i32(a,uint32(l0)+uint32(_consts[266]))
e=int32(*_u8(a,uint32(d)+68))
if e==b{c=b
}else{f=int32(*_u8(a,uint32(l0)+448))
if f!=0{c=b
}else{g= *_i32(a,uint32(l0)+uint32(_consts[301]))
c=base.B2i32(g==0)
}
}
return c
}
func Fn29081(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[302])))
*_i32(a,uint32(l1))=b
c=int32(*_u8(a,uint32(l0)+uint32(_consts[303])))
*_i32(a,uint32(l2))=c
return
}
func Fn29090(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==a{b=a
}else{e=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+16)))
if e&1==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+32))
b=base.B2i32(f!=0)
}
}
return b
}
func Fn29093(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=0
d= *_i32(a,uint32(l0)+uint32(_consts[266]))
e=int32(*_u8(a,uint32(d)+67))
if e==b{c=b
}else{f=int32(*_u8(a,uint32(l0)+447))
if f!=0{c=b
}else{g= *_i32(a,uint32(l0)+uint32(_consts[301]))
c=base.B2i32(g==0)
}
}
return c
}
func Fn29100(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a,f int32
c=0
if 7<uint32((l1-1)&255){a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2+216)))
if d== -1{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0+d<<2+396)))
a=e
}
}
if a==0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a+l2<<2)+1388))
return f
}
func Fn29111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
func Fn29123(m*base.Module,l0 int32){a:=m.M
var c,d int32
var b int64
if l0!=0{c= *_i32(a,uint32(l0))
if c!=0{d= *_i32(a,uint32(c-4))
Fn38023(m,d)
a=m.M
}else{}
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
}else{}
return
}
func Fn29164(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0)+4)
if b!=0{d= *_i32(a,uint32(b-4))
Fn38023(m,d)
a=m.M
}else{}
*_i32(a,uint32(l0)+4)=0
c= *_i32(a,uint32(l0))
if c!=0{e= *_i32(a,uint32(c-4))
Fn38023(m,e)
a=m.M
}else{}
*_i32(a,uint32(l0))=0
return
}
func Fn29165(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
b=int32(*_u8(a,uint32(l1)+uint32(_consts[304])))
return int32(int64(c+(d^-1))+int64(int32(1)<<(uint(b)%32)))>>(uint(b)%32)
}
func Fn29166(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+8)
b=int32(*_u8(a,uint32(l1)+uint32(_consts[305])))
return int32(int64(c+(d^-1))+int64(int32(1)<<(uint(b)%32)))>>(uint(b)%32)
}
func Fn29172(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[304]))))
b=2
if int32(1)<<(uint(l0)%32)&1375872!=0{c=l1>>(uint(a-b)%32)
}else{c=l1<<(uint(b-a)%32)
}
return c
}
func Fn29173(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[305]))))
b=2
if int32(1)<<(uint(l0)%32)&2686720!=0{c=l1>>(uint(a-b)%32)
}else{c=l1<<(uint(b-a)%32)
}
return c
}
func Fn29216(m*base.Module,l0 int32){a:=m.M
var I,c,b,f,g,d,J,e,h,K,q,r,s,i,t,u int32
var j,v,w,k,x,y,l,z,A,n,B,C,o,D,E,p int32
var F,G,H int32
I= *_i32(a,uint32(l0)+uint32(_consts[306]))
if I==0{c=l0+12
b=0
f=c
for{if b==256{break
}
r=1
s=int32(uint32(b)>>(uint(r)%32))
if b&r!=0{i=s^ -2097792136
}else{i=s
}
t=1
u=int32(uint32(i)>>(uint(t)%32))
if i&t!=0{j=u^ -2097792136
}else{j=u
}
v=1
w=int32(uint32(j)>>(uint(v)%32))
if j&v!=0{k=w^ -2097792136
}else{k=w
}
x=1
y=int32(uint32(k)>>(uint(x)%32))
if k&x!=0{l=y^ -2097792136
}else{l=y
}
z=1
A=int32(uint32(l)>>(uint(z)%32))
if l&z!=0{n=A^ -2097792136
}else{n=A
}
B=1
C=int32(uint32(n)>>(uint(B)%32))
if n&B!=0{o=C^ -2097792136
}else{o=C
}
D=1
E=int32(uint32(o)>>(uint(D)%32))
if o&D!=0{p=E^ -2097792136
}else{p=E
}
F=1
G=int32(uint32(p)>>(uint(F)%32))
if p&F!=0{H=G^ -2097792136
}else{H=G
}
*_i32(a,uint32(f))=H
b=b+1
f=f+4
continue
break
}
g=c
d=0
for{if d==256{break
}
J= *_i32(a,uint32(c+d<<2))
e=1024
h=J
for{if e==8192{break
}
K= *_i32(a,uint32(c+h&255<<2))
q=K^int32(uint32(h)>>8)
*_i32(a,uint32(g+e))=q
e=e+1024
h=q
continue
break
}
g=g+4
d=d+1
continue
break
}
*_i32(a,uint32(l0)+uint32(_consts[306]))=1
}else{}
*_i32(a,uint32(l0)+8)=0
return
}
func Fn29236(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=11{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[307])))
a=b
}else{a=0
}
return a
}
func Fn29260(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+112)=l1
b= *_i32(a,uint32(l1)+uint32(_consts[308]))
*_i32(a,uint32(l0)+116)=b
*_i32(a,uint32(l0)+92)=1
c= *_i32(a,uint32(l1)+uint32(_consts[309]))
*_i32(a,uint32(l0)+120)=c
return
}
func Fn29289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,o,p,b,g,q,r,h,s,d,i,j,k,t,u,e int32
var l,n,v,c int32
var w int64
f=Fn29291(m,l0,l1,l2,l3,l5)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
*_i32(a,uint32(l6))=f
p=m.G0
b=p-16
m.G0=b
g=int32(*_u8(a,uint32(l4)+8))
if g==4{c=0
}else{w=int64(*_i32(a,uint32(l4)+24))
q= *_i32(a,uint32(l4)+12)
r=int32(*_u16(a,uint32(l2)+2))
h= *_i32(a,uint32(l4))
s=int32(*_u16(a,uint32(h)+2))
d=r-s
*_u16(a,uint32(b)+14)=uint16(d)
i=15
j=base.I32_extend16_s(d)>>(uint(i)%32)
k=d^j-j
t=int32(*_u16(a,uint32(l2)))
u=int32(*_u16(a,uint32(h)))
e=t-u
*_u16(a,uint32(b)+12)=uint16(e)
l=base.I32_extend16_s(e)>>(uint(i)%32)
n=e^l-l
switch g{case 0:v=Fn29264(m,b+12,q,l4+16)
a=m.M
c=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(v)*w- -8192)>>14))
case 1:c=(base.I32_extend16_s(k)+base.I32_extend16_s(n))>>2
default:c=0
case 3:c=(base.I32_extend16_s(k)+base.I32_extend16_s(n))>>3
}
}
m.G0=b+16
return c+f
}
func Fn29292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+16)
e=int32(*_i16(a,uint32(l1)))
b=3
f=int32(*_i16(a,uint32(l1)+2))
return c+d*(e>>(uint(b)%32))+f>>(uint(b)%32)
}
func Fn29318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c int32
d=int32(*_i16(a,uint32(l0)+2))
e=int32(*_i16(a,uint32(l1)+2))
b=d-e
f=int32(*_i16(a,uint32(l0)))
g=int32(*_i16(a,uint32(l1)))
c=f-g
return b*b+c*c
}
func Fn29342(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=int32(*_u16(a,uint32(l0)))
c=int32(*_u16(a,uint32(l0)+2))
*_i32(a,uint32(l0))=b<<3&65528|c<<19
return
}
func Fn29381(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[310]))))
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[311]))))
if uint32(a)<uint32(b){c=a
}else{c=b
}
return base.B2i32(7<uint32(c))
}
func Fn29391(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[312])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[313])))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[314])))
return int32(int64(l1>>(uint(b)%32)<<(uint(c)%32))+int64(l2>>(uint(d)%32)))
}
func Fn29400(m*base.Module,l0 int32){a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
if d!=0{b= *_i32(a,uint32(l0)+20)
if b!=0{e= *_i32(a,uint32(b-4))
Fn38023(m,e)
a=m.M
}else{}
c=0
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+20)=c
}else{}
return
}
func Fn29431(m*base.Module,l0 int32)int32{a:=m.M
var h,d,e,i,b,c,f,j,g int32
h= *_i32(a,uint32(l0))
d= *_i32(a,uint32(h)+236)
e= *_i32(a,uint32(d))
i=int32(*_u8(a,uint32(l0)+uint32(_consts[315])))
b= -1
b:if b==e|e>>31{goto a
}
c=b+1
f=Fn29253(m,d,c,i)
a=m.M
if f==0{goto a
}
j= *_i32(a,uint32(f)+172)
if j!=1{b=c
goto b
}
g=c
c:return g
a:g= -1
goto c
}
func Fn29438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)float64{a:=m.M
var o,b,p int32
var e,f,q,r,g,c,h,i,s,t,j,u,d,k,l,n float64
o= *_i32(a,uint32(l1)+204)
b= *_i32(a,uint32(o)+12)
p= *_i32(a,uint32(l2)+200)
e= *_f64(a,uint32(l1)+uint32(_consts[316]))
f= *_f64(a,uint32(l1)+uint32(_consts[317]))
if b==0{n=float64(0)
}else{q= *_f64(a,uint32(b)+32)
r= *_f64(a,uint32(b)+8)
g= *_f64(a,uint32(b)+184)
c=base.F64_div(base.F64_mul(q,base.F64_div(r,g)),g)
h=Fn29426(m,l0,l3)
a=m.M
if base.F64_eq(h,math.Float64frombits(uint64(0xfff0000000000000)))!=0{i=math.Float64frombits(uint64(0x7ff0000000000000))
}else{i=base.F64_abs(base.F64_sqrt(h))
}
s= *_f64(a,uint32(l3)+32)
t= *_f64(a,uint32(l3)+8)
if base.F64_lt(c,float64(0))!=0{j=float64(-1e-06)
}else{j=float64(1e-06)
}
u=Fn37887(m,base.F64_div(base.F64_mul(s,t),base.F64_add(c,j)),base.F64_div(base.F64_convert_i32_s(p),float64(100)))
a=m.M
d=base.F64_mul(i,base.F64_mul(c,u))
if base.F64_lt(f,d)!=0{k=f
}else{k=d
}
if base.F64_gt(e,d)!=0{l=e
}else{l=k
}
n=l
}
return n
}
func Fn29457(m*base.Module,l0 int32)float64{a:=m.M
var l,b,g,c,n,o,d,h,p,e,i,f,q,r,j,k float64
l= *_f64(a,uint32(l0)+40)
b= *_f64(a,uint32(l0)+32)
g=base.F64_sub(l,b)
c= *_f64(a,uint32(l0)+56)
if base.F64_gt(b,float64(0.01))==0{d=c
}else{n= *_f64(a,uint32(l0)+16)
if base.F64_lt(base.F64_div(n,base.F64_add(b,float64(1e-06))),float64(5))==0{d=c
}else{o= *_f64(a,uint32(l0)+80)
d=base.F64_sub(c,o)
}
}
if base.F64_gt(g,float64(0.01))!=0{h=float64(1)
p= *_f64(a,uint32(l0)+16)
e=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(h,d),float64(100)),float64(-0.005)),base.F64_add(base.F64_div(base.F64_mul(g,float64(-0.25)),p),h))
}else{e=float64(1)
}
i=float64(0.75)
if base.F64_gt(e,i)!=0{f=e
}else{f=i
}
q= *_f64(a,uint32(l0)+56)
r= *_f64(a,uint32(l0)+64)
j=base.F64_sub(q,r)
if base.F64_lt(f,j)!=0{k=f
}else{k=j
}
return k
}
func Fn29501(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[318])))
c= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[319])))
e=int32(*_u8(a,uint32(c+d)+256))
return base.B2i32(b&253==0)|base.B2i32(e&254==2)
}
func Fn29578(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[320]))))
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[321]))))
if uint32(a)<uint32(b){c=a
}else{c=b
}
return base.B2i32(7<uint32(c))
}
func Fn29608(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int64
a= *(*int64)(unsafe.Add(c,uint32(l0)))
b= *(*int64)(unsafe.Add(c,uint32(l1)))
return base.B2i32(b<a)-base.B2i32(a<b)
}
func Fn29629(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[322]))))
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[323]))))
if uint32(a)<uint32(b){c=a
}else{c=b
}
return base.B2i32(7<uint32(c))
}
func Fn29665(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
a=l0-1
if uint32(a)<=2{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[324])))
b=c
}else{b=0
}
return b
}
func Fn29668(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c int32
a=l0+l1<<2+132
c= *(*int32)(unsafe.Add(b,uint32(a)))
*(*int32)(unsafe.Add(b,uint32(a)))=c&base.I32_rotl(int32(-2),l2)
return
}
func Fn29670(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[325])))=uint8(a)
*(*uint16)(unsafe.Add(b,uint32(l0)+uint32(_consts[326])))=uint16(a)
base.MemoryFill(m,l0+9796,a,int32(160))
return
}
func Fn29694(m*base.Module,l0 int32){b:=m.M
var a int64
a=0
*(*int64)(unsafe.Add(b,uint32(l0)+496))=a
*(*int64)(unsafe.Add(b,uint32(l0)+488))=a
*(*int64)(unsafe.Add(b,uint32(l0)+480))=a
return
}
func Fn29749(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+uint32(_consts[327])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[328])))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[329])))
return int32(int64(l1>>(uint(b)%32)<<(uint(c)%32))+int64(l2>>(uint(d)%32)))
}
func Fn29806(m*base.Module,l0 int32){a:=m.M
var d int32
var b,c,e int64
d= *_i32(a,uint32(l0))
b=int64(*_i32(a,uint32(l0)+4))
c=int64(*_u32(a,uint32(l0)+8))
e=int64(uint64(base.I64_extend_i32_u(d-base.I32_wrap_i64(int64(uint64(b*b)>>(uint(c)%64))))<<8)>>(uint(c)%64))
*_u32(a,uint32(l0)+12)=uint32(e)
return
}
func Fn29823(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l1)+52)=18810
*_i32(a,uint32(l1)+48)=18811
*_i32(a,uint32(l1)+44)=18812
*_i32(a,uint32(l1)+40)=l0
return
}
func Fn29845(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int32
b= *_i32(a,uint32(l0))
if b==0{*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(l0)+4)=0
}else{}
return 0
}
func Fn29851(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{b= *_i32(a,uint32(l0)+12)
if b<=0{c= *_i32(a,uint32(l0)+80)
Fn38023(m,c)
a=m.M
}else{}
*_i32(a,uint32(l0)+80)=0
}else{}
return
}
func Fn29872(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bE,b,W,X,Y,p,g,d,q,h,Z,aa,ab,ac,ad,ae int32
var r,s,af,ag,ah,ai,aj,ak,t,u,al,am,an,ao,ap,aq int32
var v,w,ar,as,at,k,x,bF,n,y,z,A,au,bG,av,aw int32
var ax,ay,az,B,aA,aB,bH,aC,aD,aE,aF,aG,C,aH,aI,bI int32
var aJ,aK,D,aL,aM,aN,bJ,aO,aP,E,aQ,aR,e,bK,c,aS int32
var aT,aU,F,i,f,G,j,aV,aW,aX,aY,aZ,a0,H,I,a1 int32
var a2,a3,a4,a5,a6,J,K,a7,a8,a9,ba,bb,bc,L,N,bd int32
var be,bf,l,O,bL,o,P,Q,R,bg,bM,bh,bi,bj,bk,bl int32
var S,bm,bn,bN,bo,bp,bq,br,bs,T,bt,bu,bO,bv,bw,U int32
var bx,by,bz,bP,bA,bB,V,bC,bD int32
bE=m.G0
b=bE+ -64
W=int32(*_i16(a,uint32(l0)+16))
X=int32(*_i16(a,uint32(l0)))
Y=W+X
p=int32(*_i16(a,uint32(l0)+8))
g=20091
d=16
q=int32(*_i16(a,uint32(l0)+24))
h=35468
Z=p*g>>(uint(d)%32)+p+q*h>>(uint(d)%32)
*_i32(a,uint32(b)+12)=Y-Z
aa=X-W
ab=p*h>>(uint(d)%32)-(q+q*g>>(uint(d)%32))
*_i32(a,uint32(b)+8)=aa-ab
*_i32(a,uint32(b)+4)=aa+ab
*_i32(a,uint32(b))=Y+Z
ac=int32(*_i16(a,uint32(l0)+18))
ad=int32(*_i16(a,uint32(l0)+2))
ae=ac+ad
r=int32(*_i16(a,uint32(l0)+10))
s=int32(*_i16(a,uint32(l0)+26))
af=r*g>>(uint(d)%32)+r+s*h>>(uint(d)%32)
*_i32(a,uint32(b)+28)=ae-af
ag=ad-ac
ah=r*h>>(uint(d)%32)-(s+s*g>>(uint(d)%32))
*_i32(a,uint32(b)+24)=ag-ah
*_i32(a,uint32(b)+20)=ag+ah
*_i32(a,uint32(b)+16)=ae+af
ai=int32(*_i16(a,uint32(l0)+20))
aj=int32(*_i16(a,uint32(l0)+4))
ak=ai+aj
t=int32(*_i16(a,uint32(l0)+12))
u=int32(*_i16(a,uint32(l0)+28))
al=t*g>>(uint(d)%32)+t+u*h>>(uint(d)%32)
*_i32(a,uint32(b)+44)=ak-al
am=aj-ai
an=t*h>>(uint(d)%32)-(u+u*g>>(uint(d)%32))
*_i32(a,uint32(b)+40)=am-an
*_i32(a,uint32(b)+36)=am+an
*_i32(a,uint32(b)+32)=ak+al
ao=int32(*_i16(a,uint32(l0)+6))
ap=int32(*_i16(a,uint32(l0)+22))
aq=ao-ap
v=int32(*_i16(a,uint32(l0)+14))
w=int32(*_i16(a,uint32(l0)+30))
ar=v*h>>(uint(d)%32)-(w*g>>(uint(d)%32)+w)
*_i32(a,uint32(b)+56)=aq-ar
*_i32(a,uint32(b)+52)=aq+ar
as=ap+ao
at=v+v*g>>(uint(d)%32)+w*h>>(uint(d)%32)
*_i32(a,uint32(b)+60)=as-at
*_i32(a,uint32(b)+48)=at+as
k=l1
x=0
for{bF=int32(*_u8(a,uint32(k)))
n=x+b
y=16
z= *_i32(a,uint32(n+y))
A= *_i32(a,uint32(n+48))
au=z*20091>>(uint(y)%32)+z+A*35468>>(uint(y)%32)
bG= *_i32(a,uint32(n))
av=bG+4
aw= *_i32(a,uint32(n+32))
ax=av+aw
ay=bF+(au+ax)>>3
az=0
if az<ay{B=ay
}else{B=az
}
if 255<=B{aA=255
}else{aA=B
}
*_u8(a,uint32(k))=uint8(aA)
aB=k+1
bH=int32(*_u8(a,uint32(aB)))
aC=16
aD=z*35468>>(uint(aC)%32)-(A+A*20091>>(uint(aC)%32))
aE=av-aw
aF=bH+(aD+aE)>>3
aG=0
if aG<aF{C=aF
}else{C=aG
}
if 255<=C{aH=255
}else{aH=C
}
*_u8(a,uint32(aB))=uint8(aH)
aI=k+2
bI=int32(*_u8(a,uint32(aI)))
aJ=bI+(aE-aD)>>3
aK=0
if aK<aJ{D=aJ
}else{D=aK
}
if 255<=D{aL=255
}else{aL=D
}
*_u8(a,uint32(aI))=uint8(aL)
aM=3
aN=k+aM
bJ=int32(*_u8(a,uint32(aN)))
aO=bJ+(ax-au)>>(uint(aM)%32)
aP=0
if aP<aO{E=aO
}else{E=aP
}
if 255<=E{aQ=255
}else{aQ=E
}
*_u8(a,uint32(aN))=uint8(aQ)
aR=x+4
if aR!=16{k=k+32
x=aR
continue
}
break
break
}
if l2!=0{e=l0+32
bK=m.G0
c=bK+ -64
aS=int32(*_i16(a,uint32(e)+16))
aT=int32(*_i16(a,uint32(e)))
aU=aS+aT
F=int32(*_i16(a,uint32(e)+8))
i=20091
f=16
G=int32(*_i16(a,uint32(e)+24))
j=35468
aV=F*i>>(uint(f)%32)+F+G*j>>(uint(f)%32)
*_i32(a,uint32(c)+12)=aU-aV
aW=aT-aS
aX=F*j>>(uint(f)%32)-(G+G*i>>(uint(f)%32))
*_i32(a,uint32(c)+8)=aW-aX
*_i32(a,uint32(c)+4)=aW+aX
*_i32(a,uint32(c))=aU+aV
aY=int32(*_i16(a,uint32(e)+18))
aZ=int32(*_i16(a,uint32(e)+2))
a0=aY+aZ
H=int32(*_i16(a,uint32(e)+10))
I=int32(*_i16(a,uint32(e)+26))
a1=H*i>>(uint(f)%32)+H+I*j>>(uint(f)%32)
*_i32(a,uint32(c)+28)=a0-a1
a2=aZ-aY
a3=H*j>>(uint(f)%32)-(I+I*i>>(uint(f)%32))
*_i32(a,uint32(c)+24)=a2-a3
*_i32(a,uint32(c)+20)=a2+a3
*_i32(a,uint32(c)+16)=a0+a1
a4=int32(*_i16(a,uint32(e)+20))
a5=int32(*_i16(a,uint32(e)+4))
a6=a4+a5
J=int32(*_i16(a,uint32(e)+12))
K=int32(*_i16(a,uint32(e)+28))
a7=J*i>>(uint(f)%32)+J+K*j>>(uint(f)%32)
*_i32(a,uint32(c)+44)=a6-a7
a8=a5-a4
a9=J*j>>(uint(f)%32)-(K+K*i>>(uint(f)%32))
*_i32(a,uint32(c)+40)=a8-a9
*_i32(a,uint32(c)+36)=a8+a9
*_i32(a,uint32(c)+32)=a6+a7
ba=int32(*_i16(a,uint32(e)+6))
bb=int32(*_i16(a,uint32(e)+22))
bc=ba-bb
L=int32(*_i16(a,uint32(e)+14))
N=int32(*_i16(a,uint32(e)+30))
bd=L*j>>(uint(f)%32)-(N*i>>(uint(f)%32)+N)
*_i32(a,uint32(c)+56)=bc-bd
*_i32(a,uint32(c)+52)=bc+bd
be=bb+ba
bf=L+L*i>>(uint(f)%32)+N*j>>(uint(f)%32)
*_i32(a,uint32(c)+60)=be-bf
*_i32(a,uint32(c)+48)=bf+be
l=l1+4
O=0
for{bL=int32(*_u8(a,uint32(l)))
o=O+c
P=16
Q= *_i32(a,uint32(o+P))
R= *_i32(a,uint32(o+48))
bg=Q*20091>>(uint(P)%32)+Q+R*35468>>(uint(P)%32)
bM= *_i32(a,uint32(o))
bh=bM+4
bi= *_i32(a,uint32(o+32))
bj=bh+bi
bk=bL+(bg+bj)>>3
bl=0
if bl<bk{S=bk
}else{S=bl
}
if 255<=S{bm=255
}else{bm=S
}
*_u8(a,uint32(l))=uint8(bm)
bn=l+1
bN=int32(*_u8(a,uint32(bn)))
bo=16
bp=Q*35468>>(uint(bo)%32)-(R+R*20091>>(uint(bo)%32))
bq=bh-bi
br=bN+(bp+bq)>>3
bs=0
if bs<br{T=br
}else{T=bs
}
if 255<=T{bt=255
}else{bt=T
}
*_u8(a,uint32(bn))=uint8(bt)
bu=l+2
bO=int32(*_u8(a,uint32(bu)))
bv=bO+(bq-bp)>>3
bw=0
if bw<bv{U=bv
}else{U=bw
}
if 255<=U{bx=255
}else{bx=U
}
*_u8(a,uint32(bu))=uint8(bx)
by=3
bz=l+by
bP=int32(*_u8(a,uint32(bz)))
bA=bP+(bj-bg)>>(uint(by)%32)
bB=0
if bB<bA{V=bA
}else{V=bB
}
if 255<=V{bC=255
}else{bC=V
}
*_u8(a,uint32(bz))=uint8(bC)
bD=O+4
if bD!=16{l=l+32
O=bD
continue
}
break
break
}
}else{}
return
}
func Fn29881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,s,G,H,d,I,e,b,J,K,n,L,o,N,av,t int32
var h,i,aw,ax,O,u,ay,az,P,aA,Q,v,aB,aC,R,S int32
var T,U,w,aD,aE,aF,aG,x,V,y,W,aH,X,aI,Y,aJ int32
var aK,aL,aM,Z,aa,p,z,ab,ac,f,ad,g,c,ae,af,q int32
var ag,r,ah,aN,A,j,k,aO,aP,ai,B,aQ,aR,aj,aS,ak int32
var C,aT,aU,al,am,an,ao,D,aV,aW,aX,aY,E,ap,F,aq int32
var aZ,ar,a0,as,a1,a2,a3,a4,at,au int32
l=1
s=0
G=l2<<(uint(l)%32)
H= *(*int32)(unsafe.Add(a,_consts[330]))
d= *(*int32)(unsafe.Add(a,_consts[331]))
I= *(*int32)(unsafe.Add(a,_consts[332]))
e= *(*int32)(unsafe.Add(a,_consts[333]))
b=l0
J=9
for{K=b+(s-G)
n=int32(*_u8(a,uint32(K)))
L=b+l2
o=int32(*_u8(a,uint32(L)))
N=n-o
av=int32(*_u8(a,uint32(e+N)))
t=b+(s-l2)
h=int32(*_u8(a,uint32(t)))
i=int32(*_u8(a,uint32(b)))
aw=int32(*_u8(a,uint32(e+(h-i))))
if l3<<(uint(l)%32)|l<av+aw<<2{}else{ax=int32(*_u8(a,uint32(b+(s-l2<<2))))
O=b+l2*-3
u=int32(*_u8(a,uint32(O)))
ay=int32(*_u8(a,uint32(e+(ax-u))))
if l4<ay{}else{az=int32(*_u8(a,uint32(e+(u-n))))
if uint32(l4)<uint32(az){}else{P=int32(*_u8(a,uint32(e+(n-h))))
if uint32(l4)<uint32(P){}else{aA=int32(*_u8(a,uint32(b+l2*3)))
Q=b+G
v=int32(*_u8(a,uint32(Q)))
aB=int32(*_u8(a,uint32(e+(aA-v))))
if uint32(l4)<uint32(aB){}else{aC=int32(*_u8(a,uint32(e+(v-o))))
if uint32(l4)<uint32(aC){}else{R=int32(*_u8(a,uint32(e+(o-i))))
if uint32(l4)<uint32(R){}else{S=(i-h)*3
T=int32(*_i8(a,uint32(N+I)))
if base.B2i32(P<=l5)&base.B2i32(uint32(R)<=uint32(l5))==0{U=T+S
w=3
aD=int32(*_i8(a,uint32(H+(U+4)>>(uint(w)%32))))
aE=int32(*_i8(a,uint32(H+(U+w)>>(uint(w)%32))))
aF=int32(*_u8(a,uint32(aE+(d+h))))
*_u8(a,uint32(t))=uint8(aF)
aG=int32(*_u8(a,uint32(d+(i-aD))))
*_u8(a,uint32(b))=uint8(aG)
}else{x=int32(*_i8(a,uint32(I+S+T)))
V=63
y=7
W=(x*9+V)>>(uint(y)%32)
aH=int32(*_u8(a,uint32(d+W+u)))
*_u8(a,uint32(O))=uint8(aH)
X=(x*18+62)>>(uint(y)%32)
aI=int32(*_u8(a,uint32(d+X+n)))
*_u8(a,uint32(K))=uint8(aI)
Y=(x*27+V)>>(uint(y)%32)
aJ=int32(*_u8(a,uint32(d+Y+h)))
*_u8(a,uint32(t))=uint8(aJ)
aK=int32(*_u8(a,uint32(d+(i-Y))))
*_u8(a,uint32(b))=uint8(aK)
aL=int32(*_u8(a,uint32(d+(o-X))))
*_u8(a,uint32(L))=uint8(aL)
aM=int32(*_u8(a,uint32(d+(v-W))))
*_u8(a,uint32(Q))=uint8(aM)
}
}
}
}
}
}
}
}
Z=1
aa=J-Z
if uint32(Z)<uint32(aa){b=b+l
J=aa
continue
}
break
break
}
p=1
z=0
ab=l2<<(uint(p)%32)
ac= *(*int32)(unsafe.Add(a,_consts[330]))
f= *(*int32)(unsafe.Add(a,_consts[331]))
ad= *(*int32)(unsafe.Add(a,_consts[332]))
g= *(*int32)(unsafe.Add(a,_consts[333]))
c=l1
ae=9
for{af=c+(z-ab)
q=int32(*_u8(a,uint32(af)))
ag=c+l2
r=int32(*_u8(a,uint32(ag)))
ah=q-r
aN=int32(*_u8(a,uint32(g+ah)))
A=c+(z-l2)
j=int32(*_u8(a,uint32(A)))
k=int32(*_u8(a,uint32(c)))
aO=int32(*_u8(a,uint32(g+(j-k))))
if l3<<(uint(p)%32)|p<aN+aO<<2{}else{aP=int32(*_u8(a,uint32(c+(z-l2<<2))))
ai=c+l2*-3
B=int32(*_u8(a,uint32(ai)))
aQ=int32(*_u8(a,uint32(g+(aP-B))))
if l4<aQ{}else{aR=int32(*_u8(a,uint32(g+(B-q))))
if uint32(l4)<uint32(aR){}else{aj=int32(*_u8(a,uint32(g+(q-j))))
if uint32(l4)<uint32(aj){}else{aS=int32(*_u8(a,uint32(c+l2*3)))
ak=c+ab
C=int32(*_u8(a,uint32(ak)))
aT=int32(*_u8(a,uint32(g+(aS-C))))
if uint32(l4)<uint32(aT){}else{aU=int32(*_u8(a,uint32(g+(C-r))))
if uint32(l4)<uint32(aU){}else{al=int32(*_u8(a,uint32(g+(r-k))))
if uint32(l4)<uint32(al){}else{am=(k-j)*3
an=int32(*_i8(a,uint32(ah+ad)))
if base.B2i32(aj<=l5)&base.B2i32(uint32(al)<=uint32(l5))==0{ao=an+am
D=3
aV=int32(*_i8(a,uint32(ac+(ao+4)>>(uint(D)%32))))
aW=int32(*_i8(a,uint32(ac+(ao+D)>>(uint(D)%32))))
aX=int32(*_u8(a,uint32(aW+(f+j))))
*_u8(a,uint32(A))=uint8(aX)
aY=int32(*_u8(a,uint32(f+(k-aV))))
*_u8(a,uint32(c))=uint8(aY)
}else{E=int32(*_i8(a,uint32(ad+am+an)))
ap=63
F=7
aq=(E*9+ap)>>(uint(F)%32)
aZ=int32(*_u8(a,uint32(f+aq+B)))
*_u8(a,uint32(ai))=uint8(aZ)
ar=(E*18+62)>>(uint(F)%32)
a0=int32(*_u8(a,uint32(f+ar+q)))
*_u8(a,uint32(af))=uint8(a0)
as=(E*27+ap)>>(uint(F)%32)
a1=int32(*_u8(a,uint32(f+as+j)))
*_u8(a,uint32(A))=uint8(a1)
a2=int32(*_u8(a,uint32(f+(k-as))))
*_u8(a,uint32(c))=uint8(a2)
a3=int32(*_u8(a,uint32(f+(r-ar))))
*_u8(a,uint32(ag))=uint8(a3)
a4=int32(*_u8(a,uint32(f+(C-aq))))
*_u8(a,uint32(ak))=uint8(a4)
}
}
}
}
}
}
}
}
at=1
au=ae-at
if uint32(at)<uint32(au){c=c+p
ae=au
continue
}
break
break
}
return
}
func Fn29888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var q,E,d,F,e,b,G,H,l,I,n,J,ar,r,h,i int32
var as,at,K,s,au,av,L,aw,N,t,ax,ay,O,P,Q,R int32
var u,az,aA,aB,aC,v,S,w,T,aD,U,aE,V,aF,aG,aH int32
var aI,W,X,x,Y,f,Z,g,c,aa,ab,o,ac,p,ad,aJ int32
var y,j,k,aK,aL,ae,z,aM,aN,af,aO,ag,A,aP,aQ,ah int32
var ai,aj,ak,B,aR,aS,aT,aU,C,al,D,am,aV,an,aW,ao int32
var aX,aY,aZ,a0,ap,aq int32
q=1
E= *(*int32)(unsafe.Add(a,_consts[330]))
d= *(*int32)(unsafe.Add(a,_consts[331]))
F= *(*int32)(unsafe.Add(a,_consts[332]))
e= *(*int32)(unsafe.Add(a,_consts[333]))
b=l0
G=9
for{H=b+ -2
l=int32(*_u8(a,uint32(H)))
I=b+q
n=int32(*_u8(a,uint32(I)))
J=l-n
ar=int32(*_u8(a,uint32(e+J)))
r=b+ -1
h=int32(*_u8(a,uint32(r)))
i=int32(*_u8(a,uint32(b)))
as=int32(*_u8(a,uint32(e+(h-i))))
if l3<<(uint(q)%32)|q<ar+as<<2{}else{at=int32(*_u8(a,uint32(b+-4)))
K=b+ -3
s=int32(*_u8(a,uint32(K)))
au=int32(*_u8(a,uint32(e+(at-s))))
if l4<au{}else{av=int32(*_u8(a,uint32(e+(s-l))))
if uint32(l4)<uint32(av){}else{L=int32(*_u8(a,uint32(e+(l-h))))
if uint32(l4)<uint32(L){}else{aw=int32(*_u8(a,uint32(b+3)))
N=b+2
t=int32(*_u8(a,uint32(N)))
ax=int32(*_u8(a,uint32(e+(aw-t))))
if uint32(l4)<uint32(ax){}else{ay=int32(*_u8(a,uint32(e+(t-n))))
if uint32(l4)<uint32(ay){}else{O=int32(*_u8(a,uint32(e+(n-i))))
if uint32(l4)<uint32(O){}else{P=(i-h)*3
Q=int32(*_i8(a,uint32(J+F)))
if base.B2i32(L<=l5)&base.B2i32(uint32(O)<=uint32(l5))==0{R=Q+P
u=3
az=int32(*_i8(a,uint32(E+(R+4)>>(uint(u)%32))))
aA=int32(*_i8(a,uint32(E+(R+u)>>(uint(u)%32))))
aB=int32(*_u8(a,uint32(aA+(d+h))))
*_u8(a,uint32(r))=uint8(aB)
aC=int32(*_u8(a,uint32(d+(i-az))))
*_u8(a,uint32(b))=uint8(aC)
}else{v=int32(*_i8(a,uint32(F+P+Q)))
S=63
w=7
T=(v*9+S)>>(uint(w)%32)
aD=int32(*_u8(a,uint32(d+T+s)))
*_u8(a,uint32(K))=uint8(aD)
U=(v*18+62)>>(uint(w)%32)
aE=int32(*_u8(a,uint32(d+U+l)))
*_u8(a,uint32(H))=uint8(aE)
V=(v*27+S)>>(uint(w)%32)
aF=int32(*_u8(a,uint32(d+V+h)))
*_u8(a,uint32(r))=uint8(aF)
aG=int32(*_u8(a,uint32(d+(i-V))))
*_u8(a,uint32(b))=uint8(aG)
aH=int32(*_u8(a,uint32(d+(n-U))))
*_u8(a,uint32(I))=uint8(aH)
aI=int32(*_u8(a,uint32(d+(t-T))))
*_u8(a,uint32(N))=uint8(aI)
}
}
}
}
}
}
}
}
W=1
X=G-W
if uint32(W)<uint32(X){b=b+l2
G=X
continue
}
break
break
}
x=1
Y= *(*int32)(unsafe.Add(a,_consts[330]))
f= *(*int32)(unsafe.Add(a,_consts[331]))
Z= *(*int32)(unsafe.Add(a,_consts[332]))
g= *(*int32)(unsafe.Add(a,_consts[333]))
c=l1
aa=9
for{ab=c+ -2
o=int32(*_u8(a,uint32(ab)))
ac=c+x
p=int32(*_u8(a,uint32(ac)))
ad=o-p
aJ=int32(*_u8(a,uint32(g+ad)))
y=c+ -1
j=int32(*_u8(a,uint32(y)))
k=int32(*_u8(a,uint32(c)))
aK=int32(*_u8(a,uint32(g+(j-k))))
if l3<<(uint(x)%32)|x<aJ+aK<<2{}else{aL=int32(*_u8(a,uint32(c+-4)))
ae=c+ -3
z=int32(*_u8(a,uint32(ae)))
aM=int32(*_u8(a,uint32(g+(aL-z))))
if l4<aM{}else{aN=int32(*_u8(a,uint32(g+(z-o))))
if uint32(l4)<uint32(aN){}else{af=int32(*_u8(a,uint32(g+(o-j))))
if uint32(l4)<uint32(af){}else{aO=int32(*_u8(a,uint32(c+3)))
ag=c+2
A=int32(*_u8(a,uint32(ag)))
aP=int32(*_u8(a,uint32(g+(aO-A))))
if uint32(l4)<uint32(aP){}else{aQ=int32(*_u8(a,uint32(g+(A-p))))
if uint32(l4)<uint32(aQ){}else{ah=int32(*_u8(a,uint32(g+(p-k))))
if uint32(l4)<uint32(ah){}else{ai=(k-j)*3
aj=int32(*_i8(a,uint32(ad+Z)))
if base.B2i32(af<=l5)&base.B2i32(uint32(ah)<=uint32(l5))==0{ak=aj+ai
B=3
aR=int32(*_i8(a,uint32(Y+(ak+4)>>(uint(B)%32))))
aS=int32(*_i8(a,uint32(Y+(ak+B)>>(uint(B)%32))))
aT=int32(*_u8(a,uint32(aS+(f+j))))
*_u8(a,uint32(y))=uint8(aT)
aU=int32(*_u8(a,uint32(f+(k-aR))))
*_u8(a,uint32(c))=uint8(aU)
}else{C=int32(*_i8(a,uint32(Z+ai+aj)))
al=63
D=7
am=(C*9+al)>>(uint(D)%32)
aV=int32(*_u8(a,uint32(f+am+z)))
*_u8(a,uint32(ae))=uint8(aV)
an=(C*18+62)>>(uint(D)%32)
aW=int32(*_u8(a,uint32(f+an+o)))
*_u8(a,uint32(ab))=uint8(aW)
ao=(C*27+al)>>(uint(D)%32)
aX=int32(*_u8(a,uint32(f+ao+j)))
*_u8(a,uint32(y))=uint8(aX)
aY=int32(*_u8(a,uint32(f+(k-ao))))
*_u8(a,uint32(c))=uint8(aY)
aZ=int32(*_u8(a,uint32(f+(p-an))))
*_u8(a,uint32(ac))=uint8(aZ)
a0=int32(*_u8(a,uint32(f+(A-am))))
*_u8(a,uint32(ag))=uint8(a0)
}
}
}
}
}
}
}
}
ap=1
aq=aa-ap
if uint32(ap)<uint32(aq){c=c+l2
aa=aq
continue
}
break
break
}
return
}
func Fn29922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){if l1==l2{}else{if l3==0{}else{base.MemoryCopy(m,l2,l1,l3)
}
}
return
}
func Fn29929(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l1-4)))
b= *(*int32)(unsafe.Add(c,uint32(l0)))
return int32(uint32(a^b)>>1)&2139062143+b&a
}
func Fn29930(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l1)))
b= *(*int32)(unsafe.Add(c,uint32(l0)))
return int32(uint32(a^b)>>1)&2139062143+b&a
}
func Fn29931(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l1)))
b= *(*int32)(unsafe.Add(c,uint32(l1-4)))
return int32(uint32(a^b)>>1)&2139062143+a&b
}
func Fn29932(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l1)+4))
b= *(*int32)(unsafe.Add(c,uint32(l1)))
return int32(uint32(a^b)>>1)&2139062143+a&b
}
func Fn30015(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c int32
a=63
if a<=l1{b=a
}else{b=l1
}
c=int32(*(*uint8)(unsafe.Add(d,uint32(l0<<6+b)+uint32(_consts[334]))))
return c
}
func Fn30020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bF,b,aa,ab,ac,t,g,d,u,h,ad,ae,af,ag,ah,ai int32
var v,w,aj,ak,al,am,an,ao,x,y,ap,aq,ar,as,at,au int32
var z,A,av,aw,ax,k,n,o,p,bG,B,C,D,ay,bH,az int32
var aA,aB,aC,aD,E,aE,aF,bI,aG,aH,aI,aJ,aK,F,aL,aM int32
var bJ,aN,aO,G,aP,H,bK,aQ,aR,I,aS,aT,aU,e,bL,c int32
var aV,aW,aX,J,i,f,K,j,aY,aZ,a0,a1,a2,a3,L,N int32
var a4,a5,a6,a7,a8,a9,O,P,ba,bb,bc,bd,be,bf,Q,R int32
var bg,bh,bi,l,q,r,s,bM,S,T,U,bj,bN,bk,bl,bm int32
var bn,bo,V,bp,bq,bO,br,bs,bt,bu,bv,W,bw,bx,bP,by int32
var bz,X,bA,Y,bQ,bB,bC,Z,bD,bE int32
bF=m.G0
b=bF+ -64
aa=int32(*_i16(a,uint32(l1)+16))
ab=int32(*_i16(a,uint32(l1)))
ac=aa+ab
t=int32(*_i16(a,uint32(l1)+8))
g=20091
d=16
u=int32(*_i16(a,uint32(l1)+24))
h=35468
ad=t*g>>(uint(d)%32)+t+u*h>>(uint(d)%32)
*_i32(a,uint32(b)+12)=ac-ad
ae=ab-aa
af=t*h>>(uint(d)%32)-(u+u*g>>(uint(d)%32))
*_i32(a,uint32(b)+8)=ae-af
*_i32(a,uint32(b)+4)=af+ae
*_i32(a,uint32(b))=ad+ac
ag=int32(*_i16(a,uint32(l1)+18))
ah=int32(*_i16(a,uint32(l1)+2))
ai=ag+ah
v=int32(*_i16(a,uint32(l1)+10))
w=int32(*_i16(a,uint32(l1)+26))
aj=v*g>>(uint(d)%32)+v+w*h>>(uint(d)%32)
*_i32(a,uint32(b)+28)=ai-aj
ak=ah-ag
al=v*h>>(uint(d)%32)-(w+w*g>>(uint(d)%32))
*_i32(a,uint32(b)+24)=ak-al
*_i32(a,uint32(b)+20)=al+ak
*_i32(a,uint32(b)+16)=aj+ai
am=int32(*_i16(a,uint32(l1)+20))
an=int32(*_i16(a,uint32(l1)+4))
ao=am+an
x=int32(*_i16(a,uint32(l1)+12))
y=int32(*_i16(a,uint32(l1)+28))
ap=x*g>>(uint(d)%32)+x+y*h>>(uint(d)%32)
*_i32(a,uint32(b)+44)=ao-ap
aq=an-am
ar=x*h>>(uint(d)%32)-(y+y*g>>(uint(d)%32))
*_i32(a,uint32(b)+40)=aq-ar
*_i32(a,uint32(b)+36)=ar+aq
*_i32(a,uint32(b)+32)=ap+ao
as=int32(*_i16(a,uint32(l1)+6))
at=int32(*_i16(a,uint32(l1)+22))
au=as-at
z=int32(*_i16(a,uint32(l1)+14))
A=int32(*_i16(a,uint32(l1)+30))
av=z*h>>(uint(d)%32)-(A*g>>(uint(d)%32)+A)
*_i32(a,uint32(b)+56)=au-av
*_i32(a,uint32(b)+52)=au+av
aw=at+as
ax=z+z*g>>(uint(d)%32)+A*h>>(uint(d)%32)
*_i32(a,uint32(b)+60)=aw-ax
*_i32(a,uint32(b)+48)=ax+aw
k=b
n=0
for{o=l2+n
p=l0+n
bG=int32(*_u8(a,uint32(p)))
B=16
C= *_i32(a,uint32(k+B))
D= *_i32(a,uint32(k+48))
ay=C*20091>>(uint(B)%32)+C+D*35468>>(uint(B)%32)
bH= *_i32(a,uint32(k))
az=bH+4
aA= *_i32(a,uint32(k+32))
aB=az+aA
aC=bG+(ay+aB)>>3
aD=0
if aD<aC{E=aC
}else{E=aD
}
if 255<=E{aE=255
}else{aE=E
}
*_u8(a,uint32(o))=uint8(aE)
aF=1
bI=int32(*_u8(a,uint32(p+aF)))
aG=16
aH=C*35468>>(uint(aG)%32)-(D+D*20091>>(uint(aG)%32))
aI=az-aA
aJ=bI+(aH+aI)>>3
aK=0
if aK<aJ{F=aJ
}else{F=aK
}
if 255<=F{aL=255
}else{aL=F
}
*_u8(a,uint32(o+aF))=uint8(aL)
aM=2
bJ=int32(*_u8(a,uint32(p+aM)))
aN=bJ+(aI-aH)>>3
aO=0
if aO<aN{G=aN
}else{G=aO
}
if 255<=G{aP=255
}else{aP=G
}
*_u8(a,uint32(o+aM))=uint8(aP)
H=3
bK=int32(*_u8(a,uint32(p+H)))
aQ=bK+(aB-ay)>>(uint(H)%32)
aR=0
if aR<aQ{I=aQ
}else{I=aR
}
if 255<=I{aS=255
}else{aS=I
}
*_u8(a,uint32(o+H))=uint8(aS)
aT=n+32
if aT!=128{k=k+4
n=aT
continue
}
break
break
}
if l3!=0{aU=4
e=l1+32
bL=m.G0
c=bL+ -64
aV=int32(*_i16(a,uint32(e)+16))
aW=int32(*_i16(a,uint32(e)))
aX=aV+aW
J=int32(*_i16(a,uint32(e)+8))
i=20091
f=16
K=int32(*_i16(a,uint32(e)+24))
j=35468
aY=J*i>>(uint(f)%32)+J+K*j>>(uint(f)%32)
*_i32(a,uint32(c)+12)=aX-aY
aZ=aW-aV
a0=J*j>>(uint(f)%32)-(K+K*i>>(uint(f)%32))
*_i32(a,uint32(c)+8)=aZ-a0
*_i32(a,uint32(c)+4)=a0+aZ
*_i32(a,uint32(c))=aY+aX
a1=int32(*_i16(a,uint32(e)+18))
a2=int32(*_i16(a,uint32(e)+2))
a3=a1+a2
L=int32(*_i16(a,uint32(e)+10))
N=int32(*_i16(a,uint32(e)+26))
a4=L*i>>(uint(f)%32)+L+N*j>>(uint(f)%32)
*_i32(a,uint32(c)+28)=a3-a4
a5=a2-a1
a6=L*j>>(uint(f)%32)-(N+N*i>>(uint(f)%32))
*_i32(a,uint32(c)+24)=a5-a6
*_i32(a,uint32(c)+20)=a6+a5
*_i32(a,uint32(c)+16)=a4+a3
a7=int32(*_i16(a,uint32(e)+20))
a8=int32(*_i16(a,uint32(e)+4))
a9=a7+a8
O=int32(*_i16(a,uint32(e)+12))
P=int32(*_i16(a,uint32(e)+28))
ba=O*i>>(uint(f)%32)+O+P*j>>(uint(f)%32)
*_i32(a,uint32(c)+44)=a9-ba
bb=a8-a7
bc=O*j>>(uint(f)%32)-(P+P*i>>(uint(f)%32))
*_i32(a,uint32(c)+40)=bb-bc
*_i32(a,uint32(c)+36)=bc+bb
*_i32(a,uint32(c)+32)=ba+a9
bd=int32(*_i16(a,uint32(e)+6))
be=int32(*_i16(a,uint32(e)+22))
bf=bd-be
Q=int32(*_i16(a,uint32(e)+14))
R=int32(*_i16(a,uint32(e)+30))
bg=Q*j>>(uint(f)%32)-(R*i>>(uint(f)%32)+R)
*_i32(a,uint32(c)+56)=bf-bg
*_i32(a,uint32(c)+52)=bf+bg
bh=be+bd
bi=Q+Q*i>>(uint(f)%32)+R*j>>(uint(f)%32)
*_i32(a,uint32(c)+60)=bh-bi
*_i32(a,uint32(c)+48)=bi+bh
l=c
q=0
for{r=l2+aU+q
s=l0+aU+q
bM=int32(*_u8(a,uint32(s)))
S=16
T= *_i32(a,uint32(l+S))
U= *_i32(a,uint32(l+48))
bj=T*20091>>(uint(S)%32)+T+U*35468>>(uint(S)%32)
bN= *_i32(a,uint32(l))
bk=bN+4
bl= *_i32(a,uint32(l+32))
bm=bk+bl
bn=bM+(bj+bm)>>3
bo=0
if bo<bn{V=bn
}else{V=bo
}
if 255<=V{bp=255
}else{bp=V
}
*_u8(a,uint32(r))=uint8(bp)
bq=1
bO=int32(*_u8(a,uint32(s+bq)))
br=16
bs=T*35468>>(uint(br)%32)-(U+U*20091>>(uint(br)%32))
bt=bk-bl
bu=bO+(bs+bt)>>3
bv=0
if bv<bu{W=bu
}else{W=bv
}
if 255<=W{bw=255
}else{bw=W
}
*_u8(a,uint32(r+bq))=uint8(bw)
bx=2
bP=int32(*_u8(a,uint32(s+bx)))
by=bP+(bt-bs)>>3
bz=0
if bz<by{X=by
}else{X=bz
}
if 255<=X{bA=255
}else{bA=X
}
*_u8(a,uint32(r+bx))=uint8(bA)
Y=3
bQ=int32(*_u8(a,uint32(s+Y)))
bB=bQ+(bm-bj)>>(uint(Y)%32)
bC=0
if bC<bB{Z=bB
}else{Z=bC
}
if 255<=Z{bD=255
}else{bD=Z
}
*_u8(a,uint32(r+Y))=uint8(bD)
bE=q+32
if bE!=128{l=l+4
q=bE
continue
}
break
break
}
}else{}
return
}
func Fn30022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ct,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var b,J,cu,K,L,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,cv,ab,ac,ad,ae,af,ag,ah,ai,cw,aj,ak,al int32
var am,an,ao,cx,ap,aq,ar,as,cy,at,au,cz,av,aw,cA,ax int32
var ay,az,aA,cB,aB,aC,cC,aD,aE,cD,aF,aG,aH,aI,cE,aJ int32
var aK,cF,aL,aM,cG,aN,aO,aP,aQ,cH,aR,aS,cI,aT,aU,cJ int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,c int32
var bq,cK,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,cL,bH,bI,bJ,bK,bL,bM,bN,bO,cM,bP,bQ,bR,bS int32
var bT,bU,cN,bV,bW,bX,bY,cO,bZ,b0,cP,b1,b2,cQ,b3,b4 int32
var b5,b6,cR,b7,b8,cS,b9,ca,cT,cb,cc,cd,ce,cU,cf,cg int32
var cV,ch,ci,cW,cj,ck,cl,cm,cX,cn,co,cY,cp,cq,cr,cs int32
ct=int32(*_u16(a,uint32(l2)+6))
d=int32(*_u8(a,uint32(l0)+98))
e=int32(*_u8(a,uint32(l0)+96))
f=d+e
g=int32(*_u8(a,uint32(l0)+99))
h=int32(*_u8(a,uint32(l0)+97))
i=g+h
j=f-i
k=int32(*_u8(a,uint32(l0)+34))
l=int32(*_u8(a,uint32(l0)+32))
n=k+l
o=int32(*_u8(a,uint32(l0)+35))
p=int32(*_u8(a,uint32(l0)+33))
q=o+p
r=n-q
s=j+r
t=int32(*_u8(a,uint32(l0)+66))
u=int32(*_u8(a,uint32(l0)+64))
v=t+u
w=int32(*_u8(a,uint32(l0)+67))
x=int32(*_u8(a,uint32(l0)+65))
y=w+x
z=v-y
A=int32(*_u8(a,uint32(l0)+2))
B=int32(*_u8(a,uint32(l0)))
C=A+B
D=int32(*_u8(a,uint32(l0)+3))
E=int32(*_u8(a,uint32(l0)+1))
F=D+E
G=C-F
H=z+G
I=s+H
b=31
J=I>>(uint(b)%32)
cu=int32(*_u16(a,uint32(l2)+4))
K=e-d
L=h-g
N=K-L
O=l-k
P=p-o
Q=O-P
R=N+Q
S=u-t
T=x-w
U=S-T
V=B-A
W=E-D
X=V-W
Y=U+X
Z=R+Y
aa=Z>>(uint(b)%32)
cv=int32(*_u16(a,uint32(l2)+2))
ab=L+K
ac=O+P
ad=ab+ac
ae=T+S
af=W+V
ag=ae+af
ah=ad+ag
ai=ah>>(uint(b)%32)
cw=int32(*_u16(a,uint32(l2)))
aj=f+i
ak=q+n
al=aj+ak
am=v+y
an=C+F
ao=am+an
cx=int32(*_u16(a,uint32(l2)+8))
ap=ak-aj
aq=an-am
ar=ap+aq
as=ar>>(uint(b)%32)
cy=int32(*_u16(a,uint32(l2)+16))
at=aq-ap
au=at>>(uint(b)%32)
cz=int32(*_u16(a,uint32(l2)+24))
av=ao-al
aw=av>>(uint(b)%32)
cA=int32(*_u16(a,uint32(l2)+10))
ax=ac-ab
ay=af-ae
az=ax+ay
aA=az>>(uint(b)%32)
cB=int32(*_u16(a,uint32(l2)+18))
aB=ay-ax
aC=aB>>(uint(b)%32)
cC=int32(*_u16(a,uint32(l2)+26))
aD=ag-ad
aE=aD>>(uint(b)%32)
cD=int32(*_u16(a,uint32(l2)+12))
aF=Q-N
aG=X-U
aH=aF+aG
aI=aH>>(uint(b)%32)
cE=int32(*_u16(a,uint32(l2)+20))
aJ=aG-aF
aK=aJ>>(uint(b)%32)
cF=int32(*_u16(a,uint32(l2)+28))
aL=Y-R
aM=aL>>(uint(b)%32)
cG=int32(*_u16(a,uint32(l2)+14))
aN=r-j
aO=G-z
aP=aN+aO
aQ=aP>>(uint(b)%32)
cH=int32(*_u16(a,uint32(l2)+22))
aR=aO-aN
aS=aR>>(uint(b)%32)
cI=int32(*_u16(a,uint32(l2)+30))
aT=H-s
aU=aT>>(uint(b)%32)
cJ=int32(*_u16(a,uint32(l2)+6))
aV=int32(*_u8(a,uint32(l1)+98))
aW=int32(*_u8(a,uint32(l1)+96))
aX=aV+aW
aY=int32(*_u8(a,uint32(l1)+99))
aZ=int32(*_u8(a,uint32(l1)+97))
a0=aY+aZ
a1=aX-a0
a2=int32(*_u8(a,uint32(l1)+34))
a3=int32(*_u8(a,uint32(l1)+32))
a4=a2+a3
a5=int32(*_u8(a,uint32(l1)+35))
a6=int32(*_u8(a,uint32(l1)+33))
a7=a5+a6
a8=a4-a7
a9=a1+a8
ba=int32(*_u8(a,uint32(l1)+66))
bb=int32(*_u8(a,uint32(l1)+64))
bc=ba+bb
bd=int32(*_u8(a,uint32(l1)+67))
be=int32(*_u8(a,uint32(l1)+65))
bf=bd+be
bg=bc-bf
bh=int32(*_u8(a,uint32(l1)+2))
bi=int32(*_u8(a,uint32(l1)))
bj=bh+bi
bk=int32(*_u8(a,uint32(l1)+3))
bl=int32(*_u8(a,uint32(l1)+1))
bm=bk+bl
bn=bj-bm
bo=bg+bn
bp=a9+bo
c=31
bq=bp>>(uint(c)%32)
cK=int32(*_u16(a,uint32(l2)+4))
br=aW-aV
bs=aZ-aY
bt=br-bs
bu=a3-a2
bv=a6-a5
bw=bu-bv
bx=bt+bw
by=bb-ba
bz=be-bd
bA=by-bz
bB=bi-bh
bC=bl-bk
bD=bB-bC
bE=bA+bD
bF=bx+bE
bG=bF>>(uint(c)%32)
cL=int32(*_u16(a,uint32(l2)+2))
bH=bs+br
bI=bu+bv
bJ=bH+bI
bK=bz+by
bL=bC+bB
bM=bK+bL
bN=bJ+bM
bO=bN>>(uint(c)%32)
cM=int32(*_u16(a,uint32(l2)))
bP=aX+a0
bQ=a7+a4
bR=bP+bQ
bS=bc+bf
bT=bj+bm
bU=bS+bT
cN=int32(*_u16(a,uint32(l2)+8))
bV=bQ-bP
bW=bT-bS
bX=bV+bW
bY=bX>>(uint(c)%32)
cO=int32(*_u16(a,uint32(l2)+16))
bZ=bW-bV
b0=bZ>>(uint(c)%32)
cP=int32(*_u16(a,uint32(l2)+24))
b1=bU-bR
b2=b1>>(uint(c)%32)
cQ=int32(*_u16(a,uint32(l2)+10))
b3=bI-bH
b4=bL-bK
b5=b3+b4
b6=b5>>(uint(c)%32)
cR=int32(*_u16(a,uint32(l2)+18))
b7=b4-b3
b8=b7>>(uint(c)%32)
cS=int32(*_u16(a,uint32(l2)+26))
b9=bM-bJ
ca=b9>>(uint(c)%32)
cT=int32(*_u16(a,uint32(l2)+12))
cb=bw-bt
cc=bD-bA
cd=cb+cc
ce=cd>>(uint(c)%32)
cU=int32(*_u16(a,uint32(l2)+20))
cf=cc-cb
cg=cf>>(uint(c)%32)
cV=int32(*_u16(a,uint32(l2)+28))
ch=bE-bx
ci=ch>>(uint(c)%32)
cW=int32(*_u16(a,uint32(l2)+14))
cj=a8-a1
ck=bn-bg
cl=cj+ck
cm=cl>>(uint(c)%32)
cX=int32(*_u16(a,uint32(l2)+22))
cn=ck-cj
co=cn>>(uint(c)%32)
cY=int32(*_u16(a,uint32(l2)+30))
cp=bo-a9
cq=cp>>(uint(c)%32)
cr=cJ*(bp^bq-bq)+(cK*(bF^bG-bG)+(cL*(bN^bO-bO)+(cM*(bR+bU)+cN*(bX^bY-bY)+cO*(bZ^b0-b0)+cP*(b1^b2-b2))+cQ*(b5^b6-b6)+cR*(b7^b8-b8)+cS*(b9^ca-ca))+cT*(cd^ce-ce)+cU*(cf^cg-cg)+cV*(ch^ci-ci))+cW*(cl^cm-cm)+cX*(cn^co-co)+cY*(cp^cq-cq)-(ct*(I^J-J)+(cu*(Z^aa-aa)+(cv*(ah^ai-ai)+(cw*(al+ao)+cx*(ar^as-as)+cy*(at^au-au)+cz*(av^aw-aw))+cA*(az^aA-aA)+cB*(aB^aC-aC)+cC*(aD^aE-aE))+cD*(aH^aI-aI)+cE*(aJ^aK-aK)+cF*(aL^aM-aM))+cG*(aP^aQ-aQ)+cH*(aR^aS-aS)+cI*(aT^aU-aU))
cs=cr>>31
return int32(uint32(cr^cs-cs)>>5)
}
func Fn30062(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
c=int32(*_u8(a,uint32(b)))
d=c&243|l1<<2&12
*_u8(a,uint32(b))=uint8(d)
return
}
func Fn30063(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
c=int32(*_u8(a,uint32(b)))
d=c&239|l1<<4&16
*_u8(a,uint32(b))=uint8(d)
return
}
func Fn30106(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,g,a int32
var b,h,f int64
d=0
b=base.I64_extend_i32_s(l1)
e=4
if b!=0{goto b
}
c:g=Fn38022(m,e*base.I32_wrap_i64(b))
c=m.M
a=g
a: *(*int32)(unsafe.Add(c,uint32(l0)))=a
if a==0{goto d
}
*(*int32)(unsafe.Add(c,uint32(l0)+4))=l1
return 1
b:h=base.I64_div_u_s(int64(2147418112),b)
f=base.I64_extend_i32_u(e)
if 4294967295<uint64(b*f){a=d
goto a
}
if uint64(h)<uint64(f){a=d
goto a
}
goto c
d:return 0
}
func Fn30152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,ao,ap,j,r,s,E,d,aq,ar,as,k,l,F,t,G int32
var H,I,u,J,K,v,at,au,n,w,x,L,e,av,aw,ax int32
var o,p,N,y,O,P,Q,z,R,S,T int32
var ay,f,U,b,V,W,X,Y,Z,A,aa,az,B,g,ab,ac int64
var ad,aA,h,ae,c,af,ag,ah,ai,aj,C,ak,aB,D,i,al int64
var am,an int64
q=0
if l1<=q{goto c
}
ay= *_i64(a,uint32(l0))
ao= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(l0)+8)
j=ao
f=ay
r=ap
s=l1+1
E=q
d:if 0<=j{k=j
g=f
goto a
}
d= *_i32(a,uint32(l0)+16)
aq= *_i32(a,uint32(l0)+24)
if uint32(d)<uint32(aq){goto e
}
ar= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(ar){goto f
}
as= *_i32(a,uint32(l0)+28)
if as!=0{goto g
}
*_i32(a,uint32(l0)+28)=1
B=f<<8
h: *_i64(a,uint32(l0))=B
k=j+8
g=B
a:l=int32(uint32(r)>>1)&16777215
ab=base.I64_extend_i32_u(k)
F=base.I32_wrap_i64(int64(uint64(g)>>(uint(ab)%64)))
if uint32(l)<uint32(F){goto i
}
ad=g
t=l+1
j:G=int32(int64(base.B2i32(uint32(l)<uint32(F))<<(uint(s-2)%32))|int64(E))
H=base.I32_clz(t)^24
I=k-H
u=1
J=t<<(uint(H)%32)-u
K=s-u
if uint32(u)<uint32(K){j=I
f=ad
r=J
s=K
E=G
goto d
}
*_i32(a,uint32(l0)+12)=I
*_i32(a,uint32(l0)+8)=J
v=G
k:aA= *_i64(a,uint32(l0))
at= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(l0)+8)
n=at
h=aA
w=au
x=2
L=0
l:if 0<=n{o=n
i=h
goto b
}
e= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+24)
if uint32(e)<uint32(av){goto m
}
aw= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(aw){goto n
}
ax= *_i32(a,uint32(l0)+28)
if ax!=0{goto o
}
*_i32(a,uint32(l0)+28)=1
D=h<<8
p: *_i64(a,uint32(l0))=D
o=n+8
i=D
b:p=int32(uint32(w)>>1)&16777215
al=base.I64_extend_i32_u(o)
N=base.I32_wrap_i64(int64(uint64(i)>>(uint(al)%64)))
if uint32(p)<uint32(N){goto q
}
an=i
y=p+1
r:O=int32(int64(base.B2i32(uint32(p)<uint32(N))<<(uint(x-2)%32))|int64(L))
P=base.I32_clz(y)^24
Q=o-P
z=1
R=y<<(uint(P)%32)-z
S=x-z
if uint32(z)<uint32(S){n=Q
h=an
w=R
x=S
L=O
goto l
}
*_i32(a,uint32(l0)+12)=Q
*_i32(a,uint32(l0)+8)=R
if O!=0{goto s
}
T=v
t:return T
c:v=0
goto k
e: *_i32(a,uint32(l0)+16)=d+7
U=56
b= *_i64(a,uint32(d))
V=65280
W=40
X=16711680
Y=24
Z=4278190080
A=8
aa=f<<(uint(U)%64)|int64(uint64(b<<(uint(U)%64)|b&V<<(uint(W)%64)|(b&X<<(uint(Y)%64)|b&Z<<(uint(A)%64))|(int64(uint64(b)>>(uint(W)%64))&V|(int64(uint64(b)>>(uint(A)%64))&Z|int64(uint64(b)>>(uint(Y)%64))&X)))>>(uint(A)%64))
*_i64(a,uint32(l0))=aa
k=j+56
g=aa
goto a
f: *_i32(a,uint32(l0)+16)=d+1
az=int64(*_u8(a,uint32(d)))
B=az|f<<8
goto h
g:k=0
g=f
goto a
i:ac=g-base.I64_extend_i32_u(l+1)<<(uint(ab)%64)
*_i64(a,uint32(l0))=ac
ad=ac
t=r-l
goto j
m: *_i32(a,uint32(l0)+16)=e+7
ae=56
c= *_i64(a,uint32(e))
af=65280
ag=40
ah=16711680
ai=24
aj=4278190080
C=8
ak=h<<(uint(ae)%64)|int64(uint64(c<<(uint(ae)%64)|c&af<<(uint(ag)%64)|(c&ah<<(uint(ai)%64)|c&aj<<(uint(C)%64))|(int64(uint64(c)>>(uint(ag)%64))&af|(int64(uint64(c)>>(uint(C)%64))&aj|int64(uint64(c)>>(uint(ai)%64))&ah)))>>(uint(C)%64))
*_i64(a,uint32(l0))=ak
o=n+56
i=ak
goto b
n: *_i32(a,uint32(l0)+16)=e+1
aB=int64(*_u8(a,uint32(e)))
D=aB|h<<8
goto p
o:o=0
i=h
goto b
q:am=i-base.I64_extend_i32_u(p+1)<<(uint(al)%64)
*_i64(a,uint32(l0))=am
an=am
y=w-p
goto r
s:T=q-v
goto t
}
func Fn30167(m*base.Module,l0 int32){a:=m.M
var c int32
var b int64
if l0!=0{c= *_i32(a,uint32(l0)+8)
Fn38023(m,c)
a=m.M
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
}else{}
return
}
func Fn30174(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l1)+8)
b=int32(4)<<(uint(c)%32)
if b!=0{d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0))
base.MemoryCopy(m,d,e,b)
}else{}
return
}
func Fn30186(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,a,b,c int32
e= *(*int32)(unsafe.Add(d,uint32(l0)+24))
a= *(*int32)(unsafe.Add(d,uint32(l0)+32))
b=base.I32_div_s(e+a-1,a)
if b<l1{c=b
}else{c=l1
}
return c
}
func Fn30190(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+20)=b
c= *_i32(a,uint32(l0)+4)
if c==b{*_i32(a,uint32(l0)+4)=1
}else{}
return 1
}
func Fn30196(m*base.Module){a:=m.M
*(*int32)(unsafe.Add(a,_consts[335]))=19024
*(*int32)(unsafe.Add(a,_consts[336]))=19025
*(*int32)(unsafe.Add(a,_consts[337]))=19026
return
}
func Fn30210(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
a=0
if l0==a{b=a
}else{if 5<uint32(l1){b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0+l1<<2)+28))
b=c
}
}
return b
}
func Fn30352(m*base.Module,l0 int32){a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:c=0
*_i32(a,uint32(l0)+20)=c
*_i32(a,uint32(l0)+4)=c
return
a:d= *_i32(a,uint32(b)+40)
m.T0[d].(func(*base.Module,int32))(m,l0)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn30353(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
b=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,132)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(b)+128)=0
return b
}
func Fn30539(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+452)
*_i32(a,uint32(b)+60)=0
c= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+68)=c
return
}
func Fn30590(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+452)
c= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(b)+116)=c
d= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+120)=d
return
}
func Fn30657(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
Fn30658(m,l0,1)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn30658(m,l0,0)
a=m.M
c=m.ExcPending
if c==0{d= *_i32(a,uint32(l0)+4)
Fn38023(m,d)
a=m.M
*_i32(a,uint32(l0)+4)=0
return
}
a:return
}
func Fn30669(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=49
c= *_i32(a,uint32(b))
m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn30723(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
b= *_i32(a,uint32(l0)+12)
c=Fn37923(m,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0))=0
return
}
func Fn30748(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+32)=b
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
*_i64(a,uint32(l0)+20)=0
return
}
func Fn30789(m*base.Module,l0 int32){b:=m.M
var a,c int32
if l0==0{return
}
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{}else{c= *(*int32)(unsafe.Add(b,uint32(a)+96))
if c==0{}else{*(*int32)(unsafe.Add(b,uint32(a)+88))=l0
}
}
return
}
func Fn30807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,c,d int32
a=0
*(*int32)(unsafe.Add(b,uint32(l3)))=a
if l1==a{return 81
}
c=Fn30846(m,l1,333319,l4)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn30808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,c,d int32
a=0
*(*int32)(unsafe.Add(b,uint32(l3)))=a
if l1==a{return 81
}
c=Fn30846(m,l1,333312,l4)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn30818(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
b=Fn30819(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{d= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l2))=d
*_i64(a,uint32(l0)+32)=0
}else{}
return b
}
func Fn30822(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l0)+36)
if uint32(b)<uint32(d){*_i32(a,uint32(l0)+32)=b+1
e=int32(*_u8(a,uint32(b)))
c=e
}else{c=0
}
return c
}
func Fn30848(m*base.Module,l0 int32){b:=m.M
var a int64
if l0!=0{a=0
*(*int64)(unsafe.Add(b,uint32(l0)+16))=a
*(*int64)(unsafe.Add(b,uint32(l0)+8))=a
*(*int64)(unsafe.Add(b,uint32(l0)))=a
}else{}
return
}
func Fn30853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c int64
var d,b,e,f int32
c= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l1)+20)=c
d= *_i32(a,uint32(l0))
b=28
e=Fn30849(m,d,l0+b,l1+b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn30862(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(l0)+20)
Fn30730(m,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
*_i32(a,uint32(l0)+20)=0
return
}
func Fn30904(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if 0<=l1{a=l1+l2
b=0
if b<a{c=a
}else{c=b
}
return c
}
d=l1-l2
return d&(d>>31)
}
func Fn30939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,k,f,ab,g,D,ac,ad,c,l,ae,af,ag,E int32
var n,F,ah,G,o,p,t,q,u,H,I,ai,h,aj,J,K int32
var L,r,ak,al,am,N,s,O,an,v,P,w,x,y,d,Q int32
var R,S,ao,ap,T,U,aq,ar,z,V,W,as,A,B,C,X int32
var Y,at,Z,e,aa int32
_=aj
i= *_i32(a,uint32(l0)+936)
if i==0{goto c
}
j= -1
b= *_i32(a,uint32(i)+24)
if b==0{e=j
goto b
}
k= *_i32(a,uint32(i)+48)
if uint32(b)<uint32(k){e=j
goto b
}
f=b+4
ab= *_i32(a,uint32(i)+52)
g=k+ab
if uint32(g)<uint32(f){e=j
goto b
}
D=b+2
ac=int32(*_u8(a,uint32(b)+1))
ad=int32(*_u8(a,uint32(b)))
c=ac|ad<<8
switch c-1{case 0,2:goto d
default:}
switch c-2{case 0,2:goto e
default:e=j
}
b:aa=e
f:return int32(uint32(aa^-1)>>31)
c:return 0
g:C=d+r<<1
X=int32(*_u8(a,uint32(C)+1))
Y=int32(*_u8(a,uint32(C)))
if c==2{goto h
}
at=int32(*_u8(a,uint32(C)+2))
Z=at|(X<<8|Y<<16)
i:e=Z+(l1-z)
goto b
a:aa= -1
goto f
d:if c==1{goto j
}
l=3
k:if uint32(g)<uint32(D+l){goto a
}
if c==1{goto l
}
af=int32(*_u8(a,uint32(b)+3))
ag=int32(*_u8(a,uint32(b)+2))
E=f
n=b+5
F=af<<8|ag<<16
m:if uint32(n)<uint32(k){goto a
}
ah=int32(*_u8(a,uint32(E)))
G=F|ah
if uint32(g)<uint32(n+G*l){goto a
}
o=G
p=0
n:if uint32(o)<=uint32(p){goto a
}
t=1
q=int32(uint32(o+p)>>(uint(t)%32))
u=n+q*l
H=int32(*_u8(a,uint32(u)+1))
I=int32(*_u8(a,uint32(u)))
if c==t{goto o
}
ai=int32(*_u8(a,uint32(u)+2))
h=ai|(H<<8|I<<16)
p:aj=base.B2i32(uint32(h)<uint32(l1))
if uint32(h)<uint32(l1){goto q
}
J=p
r:if uint32(h)<uint32(l1){goto s
}
K=q
t:if l1!=h{o=K
p=J
goto n
}
e=q
goto b
j:l=2
goto k
l:ae=int32(*_u8(a,uint32(b)+2))
E=b+3
n=f
F=ae<<8
goto m
o:h=I<<8|H
goto p
q:J=q+t
goto r
s:K=o
goto t
e:L=2
if c==L{goto u
}
r=3
v:if uint32(g)<uint32(D+r){goto a
}
if c==2{goto w
}
al=int32(*_u8(a,uint32(b)+3))
am=int32(*_u8(a,uint32(b)+2))
N=f
s=b+5
O=al<<8|am<<16
x:if uint32(s)<uint32(k){goto a
}
an=int32(*_u8(a,uint32(N)))
v=O|an
P=r*3
if uint32(g)<uint32(s+v*P){goto a
}
if v==0{goto a
}
w=0
x=v
y:y=int32(uint32(w+x)>>1)
d=s+y*P
Q=int32(*_u8(a,uint32(d)+1))
R=int32(*_u8(a,uint32(d)))
if base.B2i32(c!=2)==0{goto z
}
ap=int32(*_u8(a,uint32(d)+2))
T=8
U=16
aq=int32(*_u8(a,uint32(d)+4))
ar=int32(*_u8(a,uint32(d)+3))
z=ap|(Q<<(uint(T)%32)|R<<(uint(U)%32))
V=5
W=aq<<(uint(T)%32)|ar<<(uint(U)%32)
A:if uint32(l1)<uint32(z){goto B
}
as=int32(*_u8(a,uint32(d+V)))
if uint32(l1)<=uint32(W|as){goto g
}
A=y+1
B=x
C:if uint32(A)<uint32(B){w=A
x=B
goto y
}
goto a
u:r=L
goto v
w:ak=int32(*_u8(a,uint32(b)+2))
N=b+3
s=f
O=ak<<8
goto x
z:S=8
ao=int32(*_u8(a,uint32(d)+2))
z=R<<(uint(S)%32)|Q
V=3
W=ao<<(uint(S)%32)
goto A
B:A=w
B=y
goto C
h:Z=Y<<8|X
goto i
}
func Fn30945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b int32
c=Fn37990(m,l1,8740818)
a=m.M
if c!=0{b=12
}else{d= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l2))=d
b=0
}
return b
}
func Fn30955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1)+4)
b=c+l2<<3
d= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d+l3
return
}
func Fn30957(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1)+4)
b=c+l2<<3
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=d+l3
return
}
func Fn30961(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,a int64
c=int64(*(*int16)(unsafe.Add(b,uint32(l0)+250)))
d=int64(*(*int16)(unsafe.Add(b,uint32(l0)+248)))
a=c*base.I64_extend_i32_s(l2)+d*base.I64_extend_i32_s(l1)
return base.I32_wrap_i64(int64(uint64(a+a>>63- -8192)>>14))
}
func Fn30962(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,a int64
c=int64(*(*int16)(unsafe.Add(b,uint32(l0)+246)))
d=int64(*(*int16)(unsafe.Add(b,uint32(l0)+244)))
a=c*base.I64_extend_i32_s(l2)+d*base.I64_extend_i32_s(l1)
return base.I32_wrap_i64(int64(uint64(a+a>>63- -8192)>>14))
}
func Fn30986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,f,l,b,d,g,h,c,i,j,e,n int32
k= *_i32(a,uint32(l0)+424)
f=2
l= *_i32(a,uint32(k+l1<<(uint(f)%32)))
if uint32(l3)<uint32(f){e=l2
goto a
}
b=l2
d=l
g=l3
b:h=int32(*_u8(a,uint32(d)))
if h==0{e=b
goto a
}
*_u8(a,uint32(b))=uint8(h)
c=1
i=b+c
j=g-c
if uint32(c)<uint32(j){b=i
d=d+c
g=j
goto b
}
e=i
a:n=0
*_u8(a,uint32(e))=uint8(n)
return 0
}
func Fn31004(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,c,g,h,d int32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
b=16
c=e|f<<(uint(b)%32)
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1))
d=g|h<<(uint(b)%32)
return base.B2i32(uint32(d)<uint32(c))-base.B2i32(uint32(c)<uint32(d))
}
func Fn31018(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if uint32(l1)<=255{c= *(*int32)(unsafe.Add(b,uint32(l0)+16))
d=int32(*(*uint16)(unsafe.Add(b,uint32(c+l1<<1))))
a=d
}else{a=0
}
return a
}
func Fn31022(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+100)
d= *_i32(a,uint32(l0)+20)
Fn30730(m,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
*_i64(a,uint32(l0)+16)=0
return
}
func Fn31077(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=255{b=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[338]))))
a=b
}else{a=0
}
return a
}
func Fn31091(m*base.Module,l0 int32)int32{a:=m.M
var f,i,b,d,j,g,k,e,c,h int32
_=k
f= *_i32(a,uint32(l0)+32)
if f==0{goto c
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i))
d=int32(*_u8(a,uint32(b)))
if d!=255{goto d
}
a: *_i32(a,uint32(f)+180)=513
return 0
c:return 3
e:e=b+1
c= *_i32(a,uint32(l0)+8)
switch d-28{case 0:goto f
case 1:goto g
default:}
if uint32(d)<=246{goto a
}
h=base.B2i32(uint32(c)<uint32(e))|base.B2i32(uint32(b+2)<=uint32(c))
if uint32(d)<=250{goto h
}
if h==0{goto a
}
goto a
d:if d!=30{goto e
}
j= *_i32(a,uint32(l0)+8)
g=0
k=Fn31085(m,b,j,g,g)
a=m.M
goto a
g:if uint32(b+5)<=uint32(c){goto b
}
if uint32(c)<uint32(e){goto b
}
goto a
f:if uint32(b+3)<=uint32(c){goto i
}
if!(uint32(c)<uint32(e)){goto a
}
i:goto a
b:goto a
h:if h==0{goto a
}
goto a
goto a
}
func Fn31106(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+140))
if a==0{return 0
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
return a+base.B2i32(c==47)
}
func Fn31111(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,e,c int32
a=0
b=Fn31112(m,l0,l1,a,a,a)
d=m.M
e=m.ExcPending
if e!=0{return 0
}
if b!=0{c=a
}else{c=l1
}
*(*int32)(unsafe.Add(d,uint32(l2)))=c
return b
}
func Fn31137(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,d,g,i,j,k,h,b,l int32
c= *_i32(a,uint32(l0)+4)
if c==0{goto b
}
e= *_i32(a,uint32(c)+16)
if e==0{goto c
}
f=c+20
d=f
d:g= *_i32(a,uint32(d))
i= *_i32(a,uint32(g))
j= *_i32(a,uint32(i)+8)
k=Fn37990(m,j,8914679)
a=m.M
if k==0{goto e
}
h=d+4
if uint32(h)<uint32(f+e<<2){d=h
goto d
}
b=0
a:if b==0{goto f
}
l= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+28)=l
return 0
b:b=0
goto a
c:b=0
goto a
e:b=g
goto a
f:return 11
}
func Fn31162(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,b int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+16))
a=l1-d
e= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if uint32(a)<uint32(e){b=a+1
}else{b=0
}
return b
}
func Fn31171(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+180)
*_i32(a,uint32(l2))=c
return 0
}
func Fn31190(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l2))=c
return 0
}
func Fn31199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0)+20)=c
d= *_i32(a,uint32(b)+140)
e= *_i32(a,uint32(d)+48)
*_i32(a,uint32(l0)+16)=e
return 0
}
func Fn31204(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if uint32(l1)<=255{c= *(*int32)(unsafe.Add(b,uint32(l0)+16))
d=int32(*(*uint8)(unsafe.Add(b,uint32(c+l1)+6)))
a=d
}else{a=0
}
return a
}
func Fn31207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b=0
*_i32(a,uint32(l1)+4)=b
c= *_i32(a,uint32(l0)+16)
d=int32(*_u8(a,uint32(c)+4))
e=int32(*_u8(a,uint32(c)+5))
*_i32(a,uint32(l1))=d<<8|e
return b
}
func Fn31211(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l1)+4)=2
b= *_i32(a,uint32(l0)+16)
c=int32(*_u8(a,uint32(b)+4))
d=int32(*_u8(a,uint32(b)+5))
*_i32(a,uint32(l1))=c<<8|d
return 0
}
func Fn31219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l1)+4)=4
b= *_i32(a,uint32(l0)+16)
c=int32(*_u8(a,uint32(b)+4))
d=int32(*_u8(a,uint32(b)+5))
*_i32(a,uint32(l1))=c<<8|d
return 0
}
func Fn31223(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l1)+4)=6
b= *_i32(a,uint32(l0)+16)
c=int32(*_u8(a,uint32(b)+4))
d=int32(*_u8(a,uint32(b)+5))
*_i32(a,uint32(l1))=c<<8|d
return 0
}
func Fn31256(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0)+24)
if b==0{d= *_i32(a,uint32(l0)+12)
c=d
}else{c=b
}
*_i32(a,uint32(l1))= -1
e= *_i32(a,uint32(c)+40)
*_i32(a,uint32(l1)+4)=e
return 0
}
func Fn31274(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(l1))
c= *_i32(a,uint32(e)+4)
return base.B2i32(uint32(c)<uint32(b))-base.B2i32(uint32(b)<uint32(c))
}
func Fn31275(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0))
Fn30730(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{return
}
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0))=0
return
}
func Fn31304(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+104)
Fn30820(m,b,l0+844)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l0)+856)=0
*_i64(a,uint32(l0)+848)=0
return
}
func Fn31337(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+184)
b=c
c: *_i32(a,uint32(b))=64
d=Fn25818(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn14365(m,d,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b=0
goto c
a:return
}
func Fn31347(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=127{b=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(l0)>>3))+uint32(_consts[339]))))
a=b&(int32(1)<<(uint(l0&7)%32))
}else{a=0
}
return a
}
func Fn31359(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+708)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+256)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn31381(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l1!=0{b= *_i32(a,uint32(l0)+772)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+256)
*_i32(a,uint32(l2))=c
}else{}
return
}
func Fn31434(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bb,am,z,bc,A,N,an,l,q,b,c,ao,B,ap,r,O int32
var n,d,bd,be,bf,bg,aq,ar,as,at,C,au,P,av,aw,aa int32
var h,bh,bi,ax,ab,bj,D,Q,ac,bk,bl,ad,bm,bn,bo,ay int32
var az,aA,aB,E,R,aC,aD,aE,ae,i,bp,bq,s,aF,aG,aH int32
var t,o,u,v,S,aI,aJ,br,bs,T,aK,bt,bu,aL,U,aM int32
var aN,bv,bw,V,bx,by,aO,e,f,w,x,bz,bA,bB,aP,aQ int32
var aR,aS,F,W,aT,aU,aV,af,j,bC,bD,G,bE,H,ag,aW int32
var bF,bG,I,bH,bI,bJ,aX,aY,aZ,a0,J,X,a1,a2,a3,ah int32
var k,bK,bL,y,p,Y,Z,a4,a5,bM,bN,bO int32
var a6,a7,a8,bP,ai,bQ,aj,ak,a9,g,K,ba,al,L int64
bb= *_i32(a,uint32(l0))
am=2
z=bb<<(uint(am)%32)
bc= *_i32(a,uint32(l0)+4)
A=bc<<(uint(am)%32)
a6=0
N= *_i32(a,uint32(l1)+44)
an=8
l=N>>(uint(an)%32)
q= *_i32(a,uint32(l1)+12)
b=A>>(uint(an)%32)
if base.B2i32(q<=l)&base.B2i32(q<=b)!=0{goto a
}
c= *_i32(a,uint32(l1)+4)
if base.B2i32(l<c)&base.B2i32(b<c)!=0{goto a
}
ao=255
B=N&ao
ap=8
r=z>>(uint(ap)%32)
O= *_i32(a,uint32(l1)+40)
n=O&ao
d=O>>(uint(ap)%32)
if l!=b{goto g
}
if d!=r{goto g
}
bd= *_i32(a,uint32(l1)+28)
p=bd
Y=B
Z=n
b:a4=255
a5=A&a4-Y
bM= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=a5+bM
bN= *_i32(a,uint32(p)+8)
*_i32(a,uint32(p)+8)=bN+(Z+z&a4)*a5
a: *_i32(a,uint32(l1)+44)=A
*_i32(a,uint32(l1)+40)=z
bO= *_i32(a,uint32(l1)+16)
return bO
g:if A==N{goto n
}
ab=A-N
if z==O{goto o
}
a7=base.I64_extend_i32_s(ab)
aG=z-O
a8=base.I64_extend_i32_s(aG)
if d!=r{goto p
}
ai=a6
q:if l!=b{goto r
}
aj=a6
s:aH=8
ak=base.I64_extend_i32_s(ab<<(uint(aH)%32))
a9=base.I64_extend_i32_s(aG<<(uint(aH)%32))
t=l
o=B
u=d
g=a8*base.I64_extend_i32_u(B)-a7*base.I64_extend_i32_u(n)
v=n
h:K=g-a9
if 0<g{goto i
}
if K<=0{goto i
}
S= *_i32(a,uint32(l1)+28)
aI=base.I32_wrap_i64(int64(uint64(g*ai)>>32))
aJ=aI-o
br= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=aJ+br
bs= *_i32(a,uint32(S)+8)
*_i32(a,uint32(S)+8)=bs+aJ*v
e=t
f=u-1
L=g-ak
w=256
x=aI
c:if e<c{goto j
}
if q<=e{goto j
}
bz= *_i32(a,uint32(l1)+8)
if f<bz{goto t
}
j:bA= *_i32(a,uint32(l1)+24)
G=bA
d: *_i32(a,uint32(l1)+28)=G
if f!=r{t=e
o=x
u=f
g=L
v=w
goto h
}
if e!=b{t=e
o=x
u=f
g=L
v=w
goto h
}
p=G
Y=x
Z=w
goto b
n:if b<c{goto k
}
if q<=b{goto k
}
be= *_i32(a,uint32(l1)+8)
if r<be{goto u
}
k:bf= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+28)=bf
goto a
u:bg= *_i32(a,uint32(l1)+36)
aq=bg+(b-c)<<2
ar= *_i32(a,uint32(aq))
as= *_i32(a,uint32(ar))
at= *_i32(a,uint32(l1))
if r<at{goto v
}
C=r
w:if as<=C{goto x
}
aa=aq
y:h= *_i32(a,uint32(l1)+32)
bh= *_i32(a,uint32(l1)+24)
if h==bh{goto z
}
*_i32(a,uint32(l1)+32)=h+16
bi= *_i32(a,uint32(aa))
*_i32(a,uint32(h)+12)=bi
*_i32(a,uint32(h))=C
*_i64(a,uint32(h)+4)=0
*_i32(a,uint32(aa))=h
ax=h
A: *_i32(a,uint32(l1)+28)=ax
goto a
v:C=at-1
goto w
x:au=as
P=ar
B:if au==C{ax=P
goto A
}
av= *_i32(a,uint32(P)+12)
aw= *_i32(a,uint32(av))
if aw<=C{au=aw
P=av
goto B
}
aa=P+12
goto y
z: *_i32(a,uint32(l1)+16)=98
*_i32(a,uint32(l1)+28)=h
goto a
C:bE= *_i32(a,uint32(l1)+28)
H=bE
ag=256-B
aW=l
D:bF= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=bF+ag
bG= *_i32(a,uint32(H)+8)
*_i32(a,uint32(H)+8)=bG+ag*(n<<1)
I=aW+1
if I<c{goto l
}
if q<=I{goto l
}
bH= *_i32(a,uint32(l1)+8)
if d<bH{goto E
}
l:bI= *_i32(a,uint32(l1)+24)
y=bI
e: *_i32(a,uint32(l1)+28)=y
if I!=b{H=y
ag=256
aW=I
goto D
}
p=y
Y=0
Z=n
goto b
o:if 0<ab{goto C
}
bj= *_i32(a,uint32(l1)+28)
D=bj
Q=l
ac=B
F:bk= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=bk-ac
bl= *_i32(a,uint32(D)+8)
*_i32(a,uint32(D)+8)=bl+ac*(0-n<<1)
ad=Q-1
if Q<=c{goto m
}
if q<Q{goto m
}
bm= *_i32(a,uint32(l1)+8)
if d<bm{goto G
}
m:bn= *_i32(a,uint32(l1)+24)
s=bn
f: *_i32(a,uint32(l1)+28)=s
aF=256
if ad!=b{D=s
Q=ad
ac=aF
goto F
}
p=s
Y=aF
Z=n
goto b
G:bo= *_i32(a,uint32(l1)+36)
ay=bo+(ad-c)<<2
az= *_i32(a,uint32(ay))
aA= *_i32(a,uint32(az))
aB= *_i32(a,uint32(l1))
if d<aB{goto H
}
E=d
I:if aA<=E{goto J
}
ae=ay
K:i= *_i32(a,uint32(l1)+32)
bp= *_i32(a,uint32(l1)+24)
if i==bp{goto L
}
*_i32(a,uint32(l1)+32)=i+16
bq= *_i32(a,uint32(ae))
*_i32(a,uint32(i)+12)=bq
*_i32(a,uint32(i))=E
*_i64(a,uint32(i)+4)=0
*_i32(a,uint32(ae))=i
s=i
goto f
H:E=aB-1
goto I
J:R=az
aC=aA
M:if E==aC{s=R
goto f
}
aD= *_i32(a,uint32(R)+12)
aE= *_i32(a,uint32(aD))
if aE<=E{R=aD
aC=aE
goto M
}
ae=R+12
goto K
L: *_i32(a,uint32(l1)+16)=98
s=i
goto f
p:bP=base.I64_div_s(int64(4294967295),a8)
ai=bP
goto q
r:bQ=base.I64_div_s(int64(4294967295),a7)
aj=bQ
goto s
i:ba=K+ak
if 0<K{goto N
}
if!(ba<=0){T= *_i32(a,uint32(l1)+28)
aK=256-o
bt= *_i32(a,uint32(T)+4)
*_i32(a,uint32(T)+4)=aK+bt
bu= *_i32(a,uint32(T)+8)
aL=base.I32_wrap_i64(int64(uint64(0-K*aj)>>32))
*_i32(a,uint32(T)+8)=bu+(v+aL)*aK
e=t+1
f=u
L=K
w=aL
x=0
goto c
}
N:al=g+ak
if al<0{goto O
}
if!(0<ba){U= *_i32(a,uint32(l1)+28)
aM=base.I32_wrap_i64(int64(uint64(al*ai)>>32))
aN=aM-o
bv= *_i32(a,uint32(U)+4)
*_i32(a,uint32(U)+4)=aN+bv
bw= *_i32(a,uint32(U)+8)
*_i32(a,uint32(U)+8)=bw+aN*(v+256)
e=t
f=u+1
L=al
w=0
x=aM
goto c
}
O:V= *_i32(a,uint32(l1)+28)
bx= *_i32(a,uint32(V)+4)
*_i32(a,uint32(V)+4)=bx-o
by= *_i32(a,uint32(V)+8)
aO=base.I32_wrap_i64(int64(uint64(0-g*aj)>>32))
*_i32(a,uint32(V)+8)=by-(v+aO)*o
e=t-1
f=u
L=g+a9
w=aO
x=256
goto c
t:bB= *_i32(a,uint32(l1)+36)
aP=bB+(e-c)<<2
aQ= *_i32(a,uint32(aP))
aR= *_i32(a,uint32(aQ))
aS= *_i32(a,uint32(l1))
if f<aS{goto P
}
F=f
Q:if aR<=F{goto R
}
af=aP
S:j= *_i32(a,uint32(l1)+32)
bC= *_i32(a,uint32(l1)+24)
if j==bC{goto T
}
*_i32(a,uint32(l1)+32)=j+16
bD= *_i32(a,uint32(af))
*_i32(a,uint32(j)+12)=bD
*_i32(a,uint32(j))=F
*_i64(a,uint32(j)+4)=0
*_i32(a,uint32(af))=j
G=j
goto d
P:F=aS-1
goto Q
R:W=aQ
aT=aR
U:if F==aT{G=W
goto d
}
aU= *_i32(a,uint32(W)+12)
aV= *_i32(a,uint32(aU))
if aV<=F{W=aU
aT=aV
goto U
}
af=W+12
goto S
T: *_i32(a,uint32(l1)+16)=98
G=j
goto d
E:bJ= *_i32(a,uint32(l1)+36)
aX=bJ+(I-c)<<2
aY= *_i32(a,uint32(aX))
aZ= *_i32(a,uint32(aY))
a0= *_i32(a,uint32(l1))
if d<a0{goto V
}
J=d
W:if aZ<=J{goto X
}
ah=aX
Y:k= *_i32(a,uint32(l1)+32)
bK= *_i32(a,uint32(l1)+24)
if k==bK{goto Z
}
*_i32(a,uint32(l1)+32)=k+16
bL= *_i32(a,uint32(ah))
*_i32(a,uint32(k)+12)=bL
*_i32(a,uint32(k))=J
*_i64(a,uint32(k)+4)=0
*_i32(a,uint32(ah))=k
y=k
goto e
V:J=a0-1
goto W
X:X=aY
a1=aZ
aa:if J==a1{y=X
goto e
}
a2= *_i32(a,uint32(X)+12)
a3= *_i32(a,uint32(a2))
if a3<=J{X=a2
a1=a3
goto aa
}
ah=X+12
goto Y
Z: *_i32(a,uint32(l1)+16)=98
y=k
goto e
}
func Fn31484(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,d int32
b=m.G0
a=b-16
m.G0=a
c=Fn30728(m,l0,l1*l2,a+12)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+16
return c
}
func Fn31507(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,j,c,i,k,f,g,h,l,n int32
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0))
if uint32(d)<=uint32(e){h=e
goto b
}
b=e
c:j=int32(*_u8(a,uint32(b)))
switch j{case 0,9,10,12,13,32:f=b
goto a
default:h=b
case 37:goto d
}
b: *_i32(a,uint32(l0))=h
l= *_i32(a,uint32(l0)+8)
n=Fn31508(m,l0,l,l1)
a=m.M
return n
e:h=g
goto b
a:g=f+1
if uint32(g)<uint32(d){b=g
goto c
}
goto e
d:c=b+1
i=37
f:switch i-10{case 0,3:goto g
default:}
if d!=c{goto h
}
f=d
goto a
g:f=c-1
goto a
h:k=int32(*_u8(a,uint32(c)))
c=c+1
i=k
goto f
}
func Fn31549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
var d,e int64
b= *_i32(a,uint32(l0))
d= *_i64(a,uint32(b)+420)
*_i64(a,uint32(l0)+24)=d
c= *_i32(a,uint32(b)+488)
e= *_i64(a,uint32(c)+20)
*_i64(a,uint32(l0)+16)=base.I64_rotl(e,int64(32))
return 0
}
func Fn31563(m*base.Module,l0 int32)int32{var a,b int32
a=l0<<13^l0
b=int32(uint32(a)>>17)^a
return b<<5^b
}
func Fn31593(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if uint32(l0)<=257{a=l0
}else{a=0
}
b=int32(*(*int16)(unsafe.Add(c,uint32(a<<1)+uint32(_consts[340]))))
return b+25766768
}
func Fn31594(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=390{b=int32(*(*int16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[341]))))
a=b+25766768
}else{a=0
}
return a
}
func Fn31643(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,256)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn32116(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25829096
goto c
}
func Fn31646(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,f,y,z,A,B,C,D,l,g,n,E,c,h,o,p int32
var q,r,s,i,F,b,j,t,d,G,H,k,e,u,I,v int32
var J,K int32
var L float64
var w,N,O int64
x=m.G0
f=x-16
m.G0=f
y= *_i32(a,uint32(l2))
if y<=0{z= *_i32(a,uint32(l0)+240)
if z<=l1{A= *_i32(a,uint32(l0)+152)
B=int32(*_i8(a,uint32(l0)+157))
C=int32(*_i8(a,uint32(l0)+156))
D=int32(*_i16(a,uint32(l0)+158))
b=A
j=C
t=B
d=D
}else{l=l1-1721424
L=Fn32142(m,base.F64_add(base.F64_mul(base.F64_convert_i32_s(l),float64(4)),float64(1464)),1461,f+12)
a=m.M
g=base.I32_trunc_sat_f64_s(L)
n=g-1
E=Fn32139(m,n,4)
a=m.M
c=l-E+n*-365
h=g&3
if h!=0{o=25842960
}else{o=25842928
}
if h!=0{p=2
}else{p=1
}
if h!=0{q=59
}else{q=60
}
if q<=c{r=p
}else{r=0
}
s=base.I32_div_s((c+r)*12+6,int32(367))
i=1
F=int32(*_i16(a,uint32(o+s<<(uint(i)%32))))
b=g
j=s
t=c-F+i
d=c+i
}
G= *_i32(a,uint32(l0)+244)
if b!=G{k=d
}else{H= *_i32(a,uint32(l0)+240)
if l1<H{k=d
}else{w=base.I64_extend_i32_s(b)-1
N=Fn32140(m,w,400)
a=m.M
O=Fn32140(m,w,100)
a=m.M
k=d+base.I32_wrap_i64(N-O)+2
}
}
e=1
*_u8(a,uint32(l0)+102)=uint8(e)
*_i32(a,uint32(l0)+12)=j
*_u8(a,uint32(l0)+123)=uint8(e)
*_i32(a,uint32(l0)+96)=j
*_i32(a,uint32(l0)+24)=t
u=257
*_u16(a,uint32(l0)+105)=uint16(u)
*_i32(a,uint32(l0)+28)=k
*_u8(a,uint32(l0)+119)=uint8(e)
*_i32(a,uint32(l0)+80)=b
*_u16(a,uint32(l0)+100)=uint16(u)
I=base.B2i32(0<b)
*_i32(a,uint32(l0)+4)=I
if 0<b{v=b
}else{v=e-b
}
*_i32(a,uint32(l0)+8)=v
}else{}
m.G0=f+16
*_i32(a,uint32(l0)+4)=0
J=257
*_u16(a,uint32(l0)+100)=uint16(J)
K= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+8)=K+543
return
}
func Fn31665(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
base.MemoryFill(m,l0+4,int32(0),int32(120))
b=2
*_u8(a,uint32(l0)+124)=uint8(b)
c=int32(*_u8(a,uint32(l0)+140))
d=c&240
*_u8(a,uint32(l0)+140)=uint8(d)
return
}
func Fn31695(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if 23<uint32(l1){a=0
}else{c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+140)))
if c&8!=0{a=1
}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0+l1)+100)))
a=base.B2i32(d!=0)
}
}
return a
}
func Fn31705(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+140)))
if l1!=0{a=16
}else{a=0
}
d=c&239|a
*(*uint8)(unsafe.Add(b,uint32(l0)+140))=uint8(d)
return
}
func Fn31724(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,b int32
a=l0+100
d=int32(*(*int8)(unsafe.Add(c,uint32(a+l2))))
e=int32(*(*int8)(unsafe.Add(c,uint32(a+l1))))
if e<d{b=l2
}else{b=l1
}
return b
}
func Fn31735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b,c,d int32
_=c
a=Fn34359(m,l1+160,l1+196,l2,l3)
b=m.ExcPending
if b!=0{goto a
}
c=Fn34402(m,l0,a)
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn31745(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25833332
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn31746(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,k,e,f,g,l,n,h,i,b,o,p int32
j=base.I32_div_s(int32(-7),int32(32))
c=25832840
d=0
b:k=int32(*_u8(a,uint32(c)))
e=k+d*37
f=c+j+1
if uint32(f)<25832865{c=f
d=e
goto b
}
g=l0+12
l=int32(*_u8(a,uint32(g)+4))
switch l{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:return e*37+p
a:o=Fn37997(m,b)
a=m.M
p=Fn35783(m,b,o)
a=m.M
goto e
d:n= *_i32(a,uint32(g)+28)
h= *_i32(a,uint32(n)+4)
if h!=0{goto f
}
i=9844351
g:b=i
goto a
c:b=l0+31
goto a
f:i=h
goto g
}
func Fn31748(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,ai,aj,L,N,O,b,P,Q,R,s,t,i,S,u,T int32
var v,w,j,U,x,V,k,y,l,W,z,X,A,Y,c,d int32
var e,h,ak,B,n,o,C,Z,D,aa,ab,E,p,q,F,ac int32
var ad,ae,G,r,H,af,I,ag,ah,J,f,g,al int32
K=l0+12
ai=int32(*_u8(a,uint32(K)+4))
switch ai{case 0:O=9844351
goto c
case 1:goto j
case 2:goto k
default:}
base.Wasm_trap_unreachable()
for{}
d:if(l1^b)&3!=0{goto l
}
P=0
Q=base.B2i32(l2!=P)
if b&3==P{goto m
}
if l2==0{goto n
}
R=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1))=uint8(R)
if R==0{goto o
}
s=1
t=l1+s
i=l2-s
S=0
u=b+s
if u&3==S{goto e
}
if i==0{goto e
}
T=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(T)
if T==0{f=i
g=t
goto a
}
v=2
w=l1+v
j=l2-v
U=0
x=b+v
if x&3==U{goto f
}
if j==0{goto f
}
V=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(w))=uint8(V)
if V==0{f=j
g=w
goto a
}
k=3
y=l1+k
l=l2-k
W=0
z=b+k
if z&k==W{goto g
}
if l==0{goto g
}
X=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(X)
if X==0{f=l
g=y
goto a
}
A=4
Y=l2-A
c=Y
d=l1+A
e=b+A
h=base.B2i32(Y!=0)
b:if h==0{J=d
goto h
}
ak=int32(*_u8(a,uint32(e)))
if ak==0{goto p
}
if uint32(c)<4{p=c
q=d
F=e
goto i
}
B=c
n=d
o=e
q:C= *_i32(a,uint32(o))
Z= -2139062144
if(16843008-C|C)&Z!=Z{ac=B
ad=n
ae=o
goto r
}
*_i32(a,uint32(n))=C
D=4
aa=n+D
ab=o+D
E=B-D
if 3<uint32(E){B=E
n=aa
o=ab
goto q
}
p=E
q=aa
F=ab
i:if p==0{J=q
goto h
}
ac=p
ad=q
ae=F
r:G=ac
r=ad
H=ae
s:af=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(r))=uint8(af)
if af==0{goto t
}
I=1
ag=r+I
ah=G-I
if ah!=0{G=ah
r=ag
H=H+I
goto s
}
J=ag
h:f=0
g=J
a:if f!=0{goto u
}
v:al=0
*_u8(a,uint32(l1+l2-1))=uint8(al)
return l1
c:b=O
goto d
j:O=l0+31
goto c
k:aj= *_i32(a,uint32(K)+28)
L= *_i32(a,uint32(aj)+4)
if L!=0{goto w
}
N=9844351
x:b=N
goto d
w:N=L
goto x
l:p=l2
q=l1
F=b
goto i
m:c=l2
d=l1
e=b
h=Q
goto b
n:c=l2
d=l1
e=b
h=Q
goto b
o:f=l2
g=l1
goto a
e:c=i
d=t
e=u
h=base.B2i32(i!=S)
goto b
f:c=j
d=w
e=x
h=base.B2i32(j!=U)
goto b
g:c=l
d=y
e=z
h=base.B2i32(l!=W)
goto b
p:f=c
g=d
goto a
t:f=G
g=r
goto a
u:base.MemoryFill(m,g,int32(0),f)
goto v
}
func Fn31758(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25833504
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return l0
a:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn31759(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25833504
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn31762(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,240)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn31764(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn31763(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b,e,f int32
c=Fn33573(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn31666(m,l0,c,l1,l2)
a=m.M
e=m.ExcPending
if e==0{f=0
*_u8(a,uint32(b)+232)=uint8(f)
*_i32(a,uint32(b))=25833764
return b
}
a:return 0
}
func Fn31764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=Fn31669(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(b))=25833764
d=int32(*_u8(a,uint32(l1)+232))
*_u8(a,uint32(b)+232)=uint8(d)
return b
}
func Fn31775(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{b:=m.M
var a,c,d int32
var e int64
a=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+92))
e=Fn31770(m,l0,l1,l2,base.B2i32(l3!=a)&base.B2i32(c!=a),l4)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return e
}
func Fn31801(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,116)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31919(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25835660
goto c
}
func Fn31804(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b,e int32
c=Fn33573(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn31666(m,l0,c,l1,l2)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b))=25836012
return b
}
a:return 0
}
func Fn31809(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,a int32
b=Fn31686(m,l0,2,l1)
c=m.ExcPending
if c!=0{goto a
}
if b!=12{goto b
}
a=9401236
c:return a
a:return 0
b:d=Fn31720(m,l0,l1)
e=m.ExcPending
if e!=0{goto a
}
a=d
goto c
}
func Fn31812(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31805(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25836684
goto c
}
func Fn31823(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,112)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn32306(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25836972
goto c
}
func Fn31828(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,f,d,a,e int32
c=Fn32289(m,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(c)))=25837036
d=12
a=0
for{e=int32(*(*uint16)(unsafe.Add(b,uint32(l1+d+a))))
*(*uint16)(unsafe.Add(b,uint32(c+d+a)))=uint16(e)
if e!=0{a=a+2
continue
}
break
break
}
return c
}
func Fn31832(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,20)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn31828(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn31836(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,240)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31764(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25837108
goto c
}
func Fn31842(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25837508
b=Fn35521(m,l0+16)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn31846(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn32060(m,l0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int64)(unsafe.Add(b,uint32(a)+84))=1099511627776
*(*int64)(unsafe.Add(b,uint32(a)+76))=0
*(*int32)(unsafe.Add(b,uint32(a)))=25837568
return a
}
func Fn31873(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l2))
if b<=0{goto a
}
b:return
a:if l1&-256!=256{*_i32(a,uint32(l2))=1
goto b
}
*_i32(a,uint32(l0)+88)=l1
return
}
func Fn31874(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c int32
b=0
d= *_i32(a,uint32(l2))
if d<=b{goto a
}
c=b
b:return c
a:if l1==1{e= *_i32(a,uint32(l0)+88)
c=e
goto b
}
*_i32(a,uint32(l2))=1
return 0
}
func Fn31877(m*base.Module,l0 int32)int32{a:=m.M
var q,c,f,r,g,h,i,s,t,j,k,b,u,v,d,w int32
var e,l,x,n,o,p int32
q=base.I32_div_s(int32(-3),int32(32))
c=25837696
f=0
b:r=int32(*_u8(a,uint32(c)))
g=r+f*37
h=c+q+1
if uint32(h)<25837725{c=h
f=g
goto b
}
i=l0+12
s=int32(*_u8(a,uint32(i)+4))
switch s{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:d=l0+48
w= *_i32(a,uint32(d)+16)
e=int32(*_i16(a,uint32(d)+4))
if e&2!=0{goto f
}
l=w
g:x= *_i32(a,uint32(d)+8)
if e<0{goto h
}
n=e>>5
i:o=Fn35782(m,l,n)
a=m.M
if uint32(o)<=1{goto j
}
p=o
k:return(g*37+v)*37+p
a:u=Fn37997(m,b)
a=m.M
v=Fn35783(m,b,u)
a=m.M
goto e
d:t= *_i32(a,uint32(i)+28)
j= *_i32(a,uint32(t)+4)
if j!=0{goto l
}
k=9844351
m:b=k
goto a
c:b=l0+31
goto a
l:k=j
goto m
f:l=l0+54
goto g
h:n=x
goto i
j:p=1
goto k
}
func Fn31882(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25837944
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn31883(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,k,e,f,g,l,n,h,i,b,o,p int32
j=base.I32_div_s(int32(-3),int32(32))
c=25837696
d=0
b:k=int32(*_u8(a,uint32(c)))
e=k+d*37
f=c+j+1
if uint32(f)<25837725{c=f
d=e
goto b
}
g=l0+12
l=int32(*_u8(a,uint32(g)+4))
switch l{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:return e*37+p
a:o=Fn37997(m,b)
a=m.M
p=Fn35783(m,b,o)
a=m.M
goto e
d:n= *_i32(a,uint32(g)+28)
h= *_i32(a,uint32(n)+4)
if h!=0{goto f
}
i=9844351
g:b=i
goto a
c:b=l0+31
goto a
f:i=h
goto g
}
func Fn31898(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0)+4)=b
*_i64(a,uint32(l0)+12)=b
*_i32(a,uint32(l0))=25838504
Fn31899(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn31939(m*base.Module,l0 int32)int32{b:=m.M
var a,c,e,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+112))
if a==0{return 0
}
c= *(*int32)(unsafe.Add(b,uint32(a)+744))
if c!=0{d=c
}else{e= *(*int32)(unsafe.Add(b,uint32(a+864)+4))
d=e
}
return d
}
func Fn31952(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d int32
var e,f float64
b= *_i32(a,uint32(l0)+112)
if b==0{c=Fn32441(m)
a=m.M
d=m.ExcPending
if d!=0{return float64(0)
}
e= *_f64(a,uint32(c+712))
return e
}
f= *_f64(a,uint32(b)+uint32(_consts[205]))
return f
}
func Fn31954(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+112)
if b==0{c=Fn32441(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(c+724))
return e
}
f= *_i32(a,uint32(b)+uint32(_consts[342]))
return f
}
func Fn31956(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+112)
if b==0{c=Fn32441(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(c+52))
return e
}
f= *_i32(a,uint32(b+60))
return f
}
func Fn31960(m*base.Module,l0 int32)int32{d:=m.M
var a,b,e,f,c int32
a=0
b= *(*int32)(unsafe.Add(d,uint32(l0)+112))
if b==a{c=a
}else{e=int32(*(*uint8)(unsafe.Add(d,uint32(b)+372)))
if e!=0{c=a
}else{f= *(*int32)(unsafe.Add(d,uint32(b)+376))
c=f
}
}
return c
}
func Fn31962(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f int32
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
c=b+88
b:f= *_i32(a,uint32(c))
return base.B2i32(f!= -1)
a:d=Fn32441(m)
a=m.M
e=m.ExcPending
if e==0{c=d+80
goto b
}
return 0
}
func Fn31964(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+112)
if b==0{c=Fn32441(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e=int32(*_i8(a,uint32(c+80)))
return e
}
f=int32(*_i8(a,uint32(b+88)))
return f
}
func Fn31966(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+112)
if b==0{c=Fn32441(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e=int32(*_i8(a,uint32(c+46)))
return e
}
f=int32(*_i8(a,uint32(b+54)))
return f
}
func Fn32001(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25839108
b=Fn35521(m,l0+8)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn32021(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31805(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25841560
goto c
}
func Fn32030(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31805(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25841808
goto c
}
func Fn32046(m*base.Module,l0 int32)int32{c:=m.M
var a int64
var b int32
a=int64(*(*uint32)(unsafe.Add(c,uint32(l0)+24)))
if uint64(a)<6{b=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(a<<3)%64)))
}else{b=0
}
return b&1
}
func Fn32061(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_,_=b,d
*_i32(a,uint32(l0))=25842204
b=Fn34397(m,l0+40)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34397(m,l0+4)
a=m.M
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn32063(m*base.Module,l0 int32,l1 int32){var a,c,b,d int32
if l0!=l1{goto a
}
b:return
a:a=4
Fn34404(m,l0+a,l1+a)
c=m.ExcPending
if c!=0{goto c
}
b=40
Fn34404(m,l0+b,l1+b)
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn32065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l0))
b=4
d= *_i32(a,uint32(c-b))
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f-b))
h= *_i32(a,uint32(g)+4)
return base.B2i32(e==h)
}
func Fn32069(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l0)))
if b==1{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+4)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e= *_i32(a,uint32(l0)+84)
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn32072(m*base.Module,l0 int32)int32{a:=m.M
var x,y,z,j,d,e,b,k,f,l,n,o,p,A,q,h int32
var r,g,i,s,B,C,t,u,v,w,c int32
x= *_i32(a,uint32(l0)+124)
y= *_i32(a,uint32(l0)+4)
z=int32(*_u8(a,uint32(l0)))
if z!=0{goto c
}
j=l0+4
d:d=x<<1+j
e= *_i32(a,uint32(l0)+128)
b=0
if d==b{c=b
goto a
}
if e< -1{c=b
goto a
}
if e<0{goto e
}
if e==0{c=b
goto a
}
g=d
i=e
s=b
f:if i==1{goto b
}
B=int32(*_u16(a,uint32(g)))
if B&-1024!=55296{goto b
}
C=int32(*_u16(a,uint32(g)+2))
if C&64512!=56320{goto b
}
t=4
u= -2
g:v=s+1
w=i+u
if w!=0{g=g+t
i=w
s=v
goto f
}
c=v
a:return c
c:j=y
goto d
e:k=int32(*_u16(a,uint32(d)))
if k==0{c=b
goto a
}
f=d
l=k
n=b
h:o=f+2
p=n+1
if l&64512!=55296{goto i
}
A=int32(*_u16(a,uint32(f)+2))
if A&64512==56320{goto j
}
q=o
k:h=q
l:r=int32(*_u16(a,uint32(h)))
if r!=0{f=h
l=r
n=p
goto h
}
c=p
goto a
i:h=o
goto l
j:q=f+4
goto k
b:t=2
u= -1
goto g
}
func Fn32082(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
_=g
c= *_i32(a,uint32(l1)+124)
d= *_i32(a,uint32(l1)+4)
e=int32(*_u8(a,uint32(l1)))
if e!=0{b=d
}else{b=l1+4
}
f= *_i32(a,uint32(l1)+128)
g=Fn35508(m,l0,c<<1+b,f)
a=m.M
h=m.ExcPending
if h!=0{return
}
return
}
func Fn32097(m*base.Module,l0 int32)int32{a:=m.M
var c int32
var b int64
c=0
*_u8(a,uint32(l0)+24)=uint8(c)
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return l0
}
func Fn32099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
*_i32(a,uint32(l0)+16)=l4
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+20)=l1
return
}
func Fn32100(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
b=0
*_u16(a,uint32(l0)+12)=uint16(b)
*_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=25842484
*_i32(a,uint32(l0)+4)=b
return l0
}
func Fn32115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,b,c int32
a=Fn32114(m,l0,l1,l2,l3,l4,l5,l7)
b=m.ExcPending
if b!=0{goto a
}
Fn31688(m,a,13,l6)
c=m.ExcPending
if c==0{return a
}
a:return 0
}
func Fn32117(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,256)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn32116(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn32118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
var d,e float64
b=Fn31682(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return 0
}
d= *_f64(a,uint32(l0)+232)
e= *_f64(a,uint32(l1)+232)
return base.F64_eq(d,e)
}
func Fn32139(m*base.Module,l0 int32,l1 int32)int32{var b,a,c int32
if 0<=l0{b=base.I32_div_s(l0,l1)
return b
}
a=1
c=base.I32_div_s(l0+a,l1)
return c-a
}
func Fn32140(m*base.Module,l0 int64,l1 int64)int64{var b,a,c int64
if 0<=l0{b=base.I64_div_s(l0,l1)
return b
}
a=1
c=base.I64_div_s(l0+a,l1)
return c-a
}
func Fn32142(m*base.Module,l0 float64,l1 int32,l2 int32)float64{c:=m.M
var a,b float64
a=base.F64_convert_i32_s(l1)
b=base.F64_floor(base.F64_div(l0,a))
if l2!=0{*(*int32)(unsafe.Add(c,uint32(l2)))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l0),base.F64_mul(b,a)))
}else{}
return b
}
func Fn32149(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
b=Fn33573(m,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn31666(m,l0,b,l1,l2)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(d))=25843520
return
}
a:return
}
func Fn32151(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25843520
goto c
}
func Fn32153(m*base.Module,l0 int32)int32{var a,b,c int64
a=12
b=base.I64_rem_s(base.I64_extend_i32_s(l0)*a+17,int64(19))
if b<0{c= -7
}else{c=a
}
return base.B2i32(c<=b)
}
func Fn32158(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
d= *_i32(a,uint32(l2))
if d<=b{goto a
}
c=b
b:return c
a:e=Fn32157(m,l1+1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g=Fn32157(m,l1,l2)
a=m.M
h=m.ExcPending
if h==0{c=e-g
goto b
}
c:return 0
}
func Fn32172(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25844488
goto c
}
func Fn32173(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
b=Fn33573(m,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn31666(m,l0,b,l1,l2)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(d))=25844488
return
}
a:return
}
func Fn32186(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25845152
goto c
}
func Fn32187(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
b=Fn33573(m,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn31666(m,l0,b,l1,l2)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(d))=25845152
return
}
a:return
}
func Fn32194(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,g,h,c,i,d int32
b=l1*12
e=Fn32190(m,b,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn32190(m,b-12,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
i= *_i32(a,uint32(l2))
if i<=c{goto b
}
d=c
c:return d
a:return 0
b:d=e-g
goto c
}
func Fn32206(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25845784
goto c
}
func Fn32207(m*base.Module,l0 int32,l1 int32,l2 int32)int64{var b,a,c,f,d,g,e int64
b=base.I64_extend_i32_s(l1)
a=b*11+3
c=30
if 0<=a{f=base.I64_div_s(a,c)
e=f
}else{d=1
g=base.I64_div_s(a+d,c)
e=g-d
}
return b*354+e-354
}
func Fn32210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var a,e,b,f,c,d int32
a=0
e= *(*int32)(unsafe.Add(g,uint32(l2)))
if e<=a{b=11
f=base.I32_rem_s(l1*b+14,int32(30))
if f<b{c=355
}else{c=354
}
d=c
}else{d=a
}
return d
}
func Fn32213(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25846032
goto c
}
func Fn32216(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25846280
goto c
}
func Fn32224(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25848044
goto c
}
func Fn32231(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,256)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn32116(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25848512
goto c
}
func Fn32280(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_,_=b,d
*_i32(a,uint32(l0))=25849596
b=Fn34827(m,l0+72)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34827(m,l0+4)
a=m.M
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn32281(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_,_=b,d
*_i32(a,uint32(l0))=25849596
b=Fn34827(m,l0+72)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34827(m,l0+4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn32287(m*base.Module,l0 int32)int32{a:=m.M
var c,b int32
c=17
*_u8(a,uint32(l0)+10)=uint8(c)
b=0
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=25849780
return l0
}
func Fn32288(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=l1
c=l2
*_u8(a,uint32(l0)+10)=uint8(b)
*_u16(a,uint32(l0)+8)=uint16(c)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25849780
return
}
func Fn32289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25849780
b=Fn32290(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn32297(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,12)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn32289(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn32299(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=int32(*(*int8)(unsafe.Add(b,uint32(l0)+10)))
if a== -1{return 9844351
}
c= *(*int32)(unsafe.Add(b,uint32(a<<2)+uint32(_consts[343])))
return c
}
func Fn32307(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,112)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn32306(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn32342(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,76)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:base.MemoryFill(m,a,int32(0),int32(76))
d=Fn32060(m,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25852716
goto c
}
func Fn32349(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i32(a,uint32(l0)+12)=l2
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25852656
return
}
func Fn32363(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
_=b
*_i32(a,uint32(l0))=25853212
b=Fn34397(m,l0+320)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn32448(m,l0+80)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn32061(m,l0)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn32421(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,d int32
b= *_i32(a,uint32(l0)+36)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
c=e+f
if c<b{d=b
}else{d=c
}
return d-1
}
func Fn32487(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,c,f,d int32
a=0
if a<=l1{b=int32(*(*int8)(unsafe.Add(e,uint32(l0)+697)))
if l1<b{c=l1
}else{c=b
}
f=int32(*(*int8)(unsafe.Add(e,uint32(l0+c+676))))
d=f
}else{d=a
}
return d
}
func Fn32502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b=l1
c=l2
d=l3
*_u8(a,uint32(l0)+4)=uint8(d)
*_u16(a,uint32(l0)+2)=uint16(c)
*_u16(a,uint32(l0))=uint16(b)
e=0
*_u8(a,uint32(l0)+8)=uint8(e)
return l0
}
func Fn32521(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=int32(*_u8(a,uint32(l0)+72))
if b!=0{goto b
}
c:e=int32(*_u8(a,uint32(l0)+16))
if e!=0{goto d
}
a:return
b:c= *_i32(a,uint32(l0)+64)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
e:return
d:f= *_i32(a,uint32(l0)+8)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto a
goto a
}
func Fn32589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,t,u,v,i,d,e,j,w,k,l,c,n,x,y int32
var z,o,f,g,p,A,q,r,s int32
b=l0+4
h= *_i32(a,uint32(b)+128)
if h<=0{goto a
}
t= *_i32(a,uint32(b)+124)
u= *_i32(a,uint32(b)+84)
v=int32(*_u8(a,uint32(b)))
if v!=0{goto b
}
i=l0+88
c:d=t+i
e=h-1
d:j=int32(*_u8(a,uint32(d)))
w=base.B2i32(l1&255==j)
if l1&255==j{goto e
}
k=1
if e!=0{d=d+k
e=e-k
goto d
}
e:l=w
f:if l!=0{goto g
}
c=l0+136
n= *_i32(a,uint32(c)+128)
if n<=0{goto h
}
x= *_i32(a,uint32(c)+124)
y= *_i32(a,uint32(c)+84)
z=int32(*_u8(a,uint32(c)))
if z!=0{goto i
}
o=l0+220
j:f=x+o
g=n-1
k:p=int32(*_u8(a,uint32(f)))
A=base.B2i32(l1&255==p)
if l1&255==p{goto l
}
q=1
if g!=0{f=f+q
g=g-q
goto k
}
l:r=A
m:s=r
n:return s
a:l=0
goto f
b:i=u
goto c
g:s=1
goto n
h:r=0
goto m
i:o=y
goto j
}
func Fn32596(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25857664
Fn32069(m,l0+136)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn32069(m,l0+4)
a=m.M
c=m.ExcPending
if c==0{return l0
}
a:return 0
}
func Fn32597(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25857664
Fn32069(m,l0+136)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn32069(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn32599(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25857368
b=Fn35521(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn32605(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c int32
b= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=b
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l1)+4)=0
return
}
func Fn32607(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return
a:c=int32(*_u8(a,uint32(b)+8))
if c!=0{goto c
}
d:Fn33742(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto b
c:d= *_i32(a,uint32(b))
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto d
}
e:return
}
func Fn32614(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25857888
Fn32607(m,l0+4)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,l0)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32620(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int64
*_i32(a,uint32(l0))=0
b=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(l0)+4)=b|base.I64_extend_i32_u(l2)<<32
return
}
func Fn32623(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_,_=b,d
*_i32(a,uint32(l0))=25858020
b=Fn32298(m,l0+352)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32393(m,l0+288)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn32087(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
}
func Fn32627(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_,_=b,d
*_i32(a,uint32(l0))=25858084
b=Fn32393(m,l0+352)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32393(m,l0+288)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn32087(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
}
func Fn32637(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25858528
return
}
func Fn32673(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+202)))
if c!=0{a=1
}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+404)))
if d!=1{a=0
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+362)))
a=e
}
}
return a&1
}
func Fn32687(m*base.Module,l0 int32){a:=m.M
var b int64
*_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0))=1
b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+13)=b
return
}
func Fn32688(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)= -4294967296
*_i32(a,uint32(l0))=2
return
}
func Fn32692(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=8
return
}
func Fn32700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,g,d int32
b=0
c=Fn15043(m,l1,25857320,25859188,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if c!=0{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(c)+4)
d=base.B2i32(f==g)
}else{d=b
}
return d
}
func Fn32709(m*base.Module)int32{a:=m.M
var c,d,b int32
c= *(*int32)(unsafe.Add(a,_consts[344]))
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b=0
*(*int32)(unsafe.Add(a,_consts[345]))=b
*(*int32)(unsafe.Add(a,_consts[344]))=b
return 1
}
func Fn32722(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b
c=int32(*_u16(a,uint32(l1)+4))
*_u16(a,uint32(l0)+4)=uint16(c)
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l1))=0
return
}
func Fn32734(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
_=c
*_i32(a,uint32(l0))=25861596
Fn32735(m,l0+16)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c=Fn32298(m,l0+4)
a=m.M
d=m.ExcPending
if d==0{return l0
}
a:return 0
}
func Fn32736(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
_=c
*_i32(a,uint32(l0))=25861596
Fn32735(m,l0+16)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c=Fn32298(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn33742(m,l0)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn32763(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l4))
if c<=0{goto a
}
b=l2
b:return b
a:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+32)
f=m.T0[e].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g==0{b=f
goto b
}
return 0
}
func Fn32765(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l4))
if c<=0{goto a
}
b=l2
b:return b
a:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+56)
f=m.T0[e].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g==0{b=f
goto b
}
return 0
}
func Fn32767(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g int32
var h float64
_=f
b= *_i32(a,uint32(l4))
if b<=0{goto a
}
b:return l2
a:h=Fn32416(m,l1)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+40)
f=m.T0[e].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,l0,h,l2,l3,l4)
a=m.M
g=m.ExcPending
if g==0{goto b
}
c:return 0
}
func Fn32768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g int32
var h float64
_=f
b= *_i32(a,uint32(l4))
if b<=0{goto a
}
b:return l2
a:h=Fn32416(m,l1)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+36)
f=m.T0[e].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,l0,h,l2,l3,l4)
a=m.M
g=m.ExcPending
if g==0{goto b
}
c:return 0
}
func Fn32791(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l2))
if b<=0{goto a
}
b:return
a:if l1&-256!=256{*_i32(a,uint32(l2))=1
goto b
}
*_i32(a,uint32(l0)+108)=l1
return
}
func Fn32792(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c int32
b=0
d= *_i32(a,uint32(l2))
if d<=b{goto a
}
c=b
b:return c
a:if l1==1{e= *_i32(a,uint32(l0)+108)
c=e
goto b
}
*_i32(a,uint32(l2))=1
return 0
}
func Fn32803(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25862596
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn32804(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,k,e,f,g,l,n,h,i,b,o,p int32
j=base.I32_div_s(int32(-3),int32(32))
c=25862248
d=0
b:k=int32(*_u8(a,uint32(c)))
e=k+d*37
f=c+j+1
if uint32(f)<25862277{c=f
d=e
goto b
}
g=l0+12
l=int32(*_u8(a,uint32(g)+4))
switch l{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:return e*37+p
a:o=Fn37997(m,b)
a=m.M
p=Fn35783(m,b,o)
a=m.M
goto e
d:n= *_i32(a,uint32(g)+28)
h= *_i32(a,uint32(n)+4)
if h!=0{goto f
}
i=9844351
g:b=i
goto a
c:b=l0+31
goto a
f:i=h
goto g
}
func Fn32816(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25862932
b=int32(*_u8(a,uint32(l0)+12))
if b!=0{goto a
}
b:return l0
a:c= *_i32(a,uint32(l0)+4)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn32817(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25862932
b=int32(*_u8(a,uint32(l0)+12))
if b!=0{goto a
}
b:Fn38023(m,l0)
a=m.M
return
a:c= *_i32(a,uint32(l0)+4)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn32821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,e,b,A,j,p,B,q,k,C,D,f,r,g,s,E int32
var t,F,G,l,c,d,H,n,u,I,v,o,J,K,L,h int32
var w,x,y,z,N int32
i= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1))
A= *_i32(a,uint32(b)+8)
j=int32(*_i16(a,uint32(b)+4))
if j<0{goto d
}
p=j>>5
e:if uint32(p)<=uint32(e){f=65535
goto a
}
B= *_i32(a,uint32(b)+16)
if j&2!=0{goto f
}
q=B
g:k=int32(*_u16(a,uint32(e<<1+q)))
if k&64512!=55296{f=k
goto a
}
C= *_i32(a,uint32(l1)+8)
if C<=e+1{f=k
goto a
}
D=Fn35538(m,b,e)
a=m.M
g=D
h:s=base.B2i32(g==i)
if g==i{l=s
goto c
}
E=int32(*_u8(a,uint32(l1)+12))
if E&1==0{l=s
goto c
}
t=1
F=Fn34913(m,g,t)
a=m.M
G=Fn34913(m,i,t)
a=m.M
l=base.B2i32(F==G)
c:if l!=0{goto i
}
j:return 0
a:if f&63488==55296{goto k
}
r=f
l:g=r
goto h
d:p=A
goto e
f:q=b+6
goto g
k:r= -1
goto l
i:c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1))
H= *_i32(a,uint32(d)+8)
n=int32(*_i16(a,uint32(d)+4))
if n<0{goto m
}
u=n>>5
n:if uint32(u)<=uint32(c){h=65535
goto b
}
I= *_i32(a,uint32(d)+16)
if n&2!=0{goto o
}
v=I
p:o=int32(*_u16(a,uint32(c<<1+v)))
if o&64512!=55296{h=o
goto b
}
J= *_i32(a,uint32(l1)+8)
if J<=c+1{h=o
goto b
}
K=Fn35538(m,d,c)
a=m.M
L= *_i32(a,uint32(l1)+4)
x=K
y=L
q:if uint32(x)<65536{goto r
}
z=2
s: *_i32(a,uint32(l1)+4)=z+y
N= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=N
goto j
b:if h&63488==55296{goto t
}
w=h
u:x=w
y=c
goto q
m:u=H
goto n
o:v=d+6
goto p
t:w= -1
goto u
r:z=1
goto s
}
func Fn32825(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l0)+4)=25863196
*_i32(a,uint32(l0))=25863172
b=int32(*_u8(a,uint32(l0)+16))
if b!=0{goto a
}
b:return l0
a:c= *_i32(a,uint32(l0)+8)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn32864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,g,h,l,z,n,o,p,c,d,A,i,q,B int32
var r,j,C,e,s,f,k,t,D,u,E,F,b,v int32
w= *_i32(a,uint32(l0)+68)
x=Fn33548(m,l1,w)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x!=0{goto d
}
g=l0+4
h=0
l=int32(*_u16(a,uint32(g)+4))
if l&1!=0{b=h
goto a
}
z= *_i32(a,uint32(g)+8)
n=base.I32_extend16_s(l)
if n<0{goto e
}
o=n>>5
f:if o==0{b=h
goto a
}
p= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+4)
if p==c{b=h
goto a
}
d= *_i32(a,uint32(l1))
A= *_i32(a,uint32(d)+8)
i=int32(*_i16(a,uint32(d)+4))
if i<0{goto g
}
q=i>>5
h:if uint32(q)<=uint32(c){e=65535
goto b
}
B= *_i32(a,uint32(d)+16)
if i&2!=0{goto i
}
r=B
j:j=int32(*_u16(a,uint32(c<<1+r)))
if j&64512!=55296{e=j
goto b
}
if p<=c+1{e=j
goto b
}
C=Fn35538(m,d,c)
a=m.M
f=C
k:k=Fn35538(m,g,0)
a=m.M
t=base.B2i32(f==k)
if f==k{b=t
goto a
}
D=int32(*_u8(a,uint32(l1)+12))
if D&1==0{b=t
goto a
}
u=1
E=Fn34913(m,f,u)
a=m.M
F=Fn34913(m,k,u)
a=m.M
b=base.B2i32(E==F)
a:v=b
l:return v
c:return 0
d:v=1
goto l
e:o=z
goto f
b:if e&63488==55296{goto m
}
s=e
n:f=s
goto k
g:q=A
goto h
i:r=d+6
goto j
m:s= -1
goto n
}
func Fn32884(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25864188
b=Fn35521(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn32888(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b=int32(*_u16(a,uint32(l1)+200))
if b==0{c= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l1)+68)=c|256
}else{}
return
}
func Fn32892(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,d,c,f int32
b=1
e=int32(*_u8(a,uint32(l1)+4))
if e!=b{c=b
}else{d= *_i32(a,uint32(l1)+68)
if d&64!=0{c=b
}else{c=int32(uint32(d&128)>>7)
}
}
if c==0{f= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l1)+68)=f|256
}else{}
return
}
func Fn32897(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25865380
Fn32607(m,l0+4)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,l0)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0))=25885200
b=Fn35514(m,l0+4,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0))=25866316
return l0
}
func Fn32918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
_=c
*_i32(a,uint32(l0))=25885200
b=4
c=Fn35514(m,l0+b,l1+b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0))=25866316
return l0
}
func Fn32946(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,232)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn31669(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25866612
goto c
}
func Fn32978(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+164)
m.T0[d].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn33008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){o:=m.M
var e,f,a,g int32
var h,b,c,i,j,k,l,n,d int64
e=l2&65535
if l1==0{d=0
}else{h=base.I64_extend_i32_u(l1)
if e&1!=0{b=h
}else{b=1
}
f=int32(uint32(e)>>1)
if f!=0{a=f
c=h
i=b
for{j=c*c
if a&1!=0{k=j
}else{k=1
}
l=k*i
g=int32(uint32(a)>>1)&32767
if g!=0{a=g
c=j
i=l
continue
}
break
break
}
n=l
}else{n=b
}
d=n
}
*(*int64)(unsafe.Add(o,uint32(l0)+16))=d
if d==0{*(*int32)(unsafe.Add(o,uint32(l3)))=9
}else{}
return
}
func Fn33069(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,F,p,e,h,q,G,i,f,j,r,s,t,b,H,u int32
var v,I,c,J,k,l,w,x,n,y,o,z,A,B,C,D int32
var d,E int32
g=0
F= *_i32(a,uint32(l0)+8)
p=int32(*_i16(a,uint32(l0)+4))
if p<g{goto b
}
e=p>>5
c:h= *_i32(a,uint32(l1))
q=int32(*_u16(a,uint32(l0)+4))
if q&1!=0{d=255
goto a
}
G= *_i32(a,uint32(l0)+8)
i=base.I32_extend16_s(q)
if i<0{goto d
}
f=i>>5
e:if g<f{goto f
}
j=f
g:r=f-j
if e<r{goto h
}
s=r
i:t=0
if t<=e{goto j
}
b=t
k:if h==0{goto l
}
H= *_i32(a,uint32(l0)+16)
u=0
v=h+u
if l2<u{goto m
}
c=l2
n:J=base.B2i32(b<c)
k=base.B2i32(c<b)-J
if b<c{goto o
}
l=c
p:if l<=0{d=k
goto a
}
if i&2!=0{goto q
}
w=H
r:x=j<<1+w
if x==v{d=k
goto a
}
n=x
y=l+1
o=v
s:z=int32(*_u16(a,uint32(n)))
A=int32(*_u16(a,uint32(o)))
if z==A{goto t
}
d=int32(uint32(z-A)>>15)|1
a:E=base.I32_extend8_s(d)
u:return E
b:e=F
goto c
d:f=G
goto e
f:j=g
goto g
h:s=e
goto i
j:b=s
goto k
l:E=base.I32_extend8_s(base.B2i32(b!=0))
goto u
m:I=Fn35766(m,h+0)
a=m.M
c=I
goto n
o:l=b
goto p
q:w=l0+6
goto r
t:B=2
C=1
D=y-C
if C<D{n=n+B
y=D
o=o+B
goto s
}
d=k
goto a
}
func Fn33086(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0)+80)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+84)
if c!=0{goto d
}
a:return
b:Fn32978(m,b,l1)
a=m.M
d=m.ExcPending
if d==0{goto c
}
e:return
d:Fn32978(m,c,l1)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
goto a
goto a
}
func Fn33131(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25874376
b=Fn35521(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33134(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25874520
b=Fn35874(m,l0+112)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn33135(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=b
*_i32(a,uint32(l0))=25874520
b=Fn35874(m,l0+112)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn33141(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25874956
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33142(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,k,e,f,g,l,n,h,i,b,o,p int32
j=base.I32_div_s(int32(-4),int32(32))
c=25874628
d=0
b:k=int32(*_u8(a,uint32(c)))
e=k+d*37
f=c+j+1
if uint32(f)<25874656{c=f
d=e
goto b
}
g=l0+12
l=int32(*_u8(a,uint32(g)+4))
switch l{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:return e*37+p
a:o=Fn37997(m,b)
a=m.M
p=Fn35783(m,b,o)
a=m.M
goto e
d:n= *_i32(a,uint32(g)+28)
h= *_i32(a,uint32(n)+4)
if h!=0{goto f
}
i=9844351
g:b=i
goto a
c:b=l0+31
goto a
f:i=h
goto g
}
func Fn33146(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25875116
b= *_i32(a,uint32(l0)+48)
if b!=0{goto a
}
b:return l0
a:c= *_i32(a,uint32(l0)+40)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn33219(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,n,B,q,r,d,o,s,g,C,e,b,t,D,u,v int32
var h,E,w,k,x,y,p,i,z,l,F,G,A,f,c int32
j= *_i32(a,uint32(l0)+732)
n= *_i32(a,uint32(l0)+736)
B= *_i32(a,uint32(j)+8)
q=int32(*_u16(a,uint32(j)+4))
r=base.I32_extend16_s(q)
if r<0{goto d
}
d=r>>5
e:if n<d{goto f
}
o=d
g:s=0
if s<=n{goto h
}
g=s
i:C= *_i32(a,uint32(j)+16)
if q&2!=0{goto j
}
e=C
k:if 0<l1{goto l
}
if l1==0{c=g
goto a
}
if g<=0{c=g
goto a
}
p=0-l1
i=o
m:z=1
l=i-z
F=int32(*_u16(a,uint32(e+l<<(uint(z)%32))))
if F&64512!=56320{goto n
}
if uint32(i)<2{f=l
goto b
}
G=int32(*_u16(a,uint32(e+i<<1-4)))
if G&64512==55296{goto o
}
A=l
p:f=A
b:if p<2{c=f
goto a
}
if 0<f{p=p-1
i=f
goto m
}
c=f
a: *_i32(a,uint32(l0)+736)=c
return
d:d=B
goto e
f:o=n
goto g
h:g=o
goto i
j:e=j+6
goto k
l:b=g
t=l1+1
q:if b<d{goto r
}
if 0<=d{c=b
goto a
}
u=int32(*_u16(a,uint32(e+b<<1)))
if u==0{c=b
goto a
}
v=u
s:h=b+1
if v&64512!=55296{k=h
goto c
}
if h==d{k=h
goto c
}
E=int32(*_u16(a,uint32(e+h<<1)))
if E&64512==56320{goto t
}
w=h
u:k=w
c:x=1
y=t-x
if x<y{b=k
t=y
goto q
}
c=k
goto a
r:D=int32(*_u16(a,uint32(e+b<<1)))
v=D
goto s
t:w=b+2
goto u
n:f=l
goto b
o:A=i-2
goto p
}
func Fn33220(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,o,r,k,D,s,t,d,p,u,g,E,e,b,v,F int32
var w,x,h,G,y,l,z,A,q,i,B,n,H,I,C,f int32
var c int32
j= *_i32(a,uint32(l0)+732)
o= *_i32(a,uint32(l0)+736)
r=0
k=r-l1
D= *_i32(a,uint32(j)+8)
s=int32(*_u16(a,uint32(j)+4))
t=base.I32_extend16_s(s)
if t<r{goto d
}
d=t>>5
e:if o<d{goto f
}
p=d
g:u=0
if u<=o{goto h
}
g=u
i:E= *_i32(a,uint32(j)+16)
if s&2!=0{goto j
}
e=E
k:if 0<k{goto l
}
if k==0{c=g
goto a
}
if g<=0{c=g
goto a
}
q=0-k
i=p
m:B=1
n=i-B
H=int32(*_u16(a,uint32(e+n<<(uint(B)%32))))
if H&64512!=56320{goto n
}
if uint32(i)<2{f=n
goto b
}
I=int32(*_u16(a,uint32(e+i<<1-4)))
if I&64512==55296{goto o
}
C=n
p:f=C
b:if q<2{c=f
goto a
}
if 0<f{q=q-1
i=f
goto m
}
c=f
a: *_i32(a,uint32(l0)+736)=c
return
d:d=D
goto e
f:p=o
goto g
h:g=p
goto i
j:e=j+6
goto k
l:b=g
v=k+1
q:if b<d{goto r
}
if 0<=d{c=b
goto a
}
w=int32(*_u16(a,uint32(e+b<<1)))
if w==0{c=b
goto a
}
x=w
s:h=b+1
if x&64512!=55296{l=h
goto c
}
if h==d{l=h
goto c
}
G=int32(*_u16(a,uint32(e+h<<1)))
if G&64512==56320{goto t
}
y=h
u:l=y
c:z=1
A=v-z
if z<A{b=l
v=A
goto q
}
c=l
goto a
r:F=int32(*_u16(a,uint32(e+b<<1)))
x=F
goto s
t:y=b+2
goto u
n:f=n
goto b
o:C=i-2
goto p
}
func Fn33294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+180)
d=m.T0[c].(func(*base.Module,int32,int64,int32,int32,int32,int32)int32)(m,l0,base.I64_extend_i32_s(l1),l2,l3,l4,l5)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn33373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,k,l,g,h,b,n,o,i,j,c,p,q,r int32
d= *_i32(a,uint32(l0)+12)
e=d+88
f=9844351
k=int32(*_u8(a,uint32(e)+4))
switch k{case 0:b=f
goto a
case 1:goto c
case 2:goto d
default:}
e:base.Wasm_trap_unreachable()
for{}
f:q=base.B2i32(p==0)^1
*_u8(a,uint32(l0)+60)=uint8(q)
Fn34404(m,l0+20,l2)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
return
b:p=Fn37990(m,b,c)
a=m.M
goto f
h:c=l3+19
goto b
a:n=int32(*_u8(a,uint32(l3)+4))
switch n{case 0:c=f
goto b
case 1:goto h
case 2:goto i
default:goto e
}
c:b=d+107
goto a
d:l= *_i32(a,uint32(e)+28)
g= *_i32(a,uint32(l)+4)
if g!=0{goto j
}
h=9844351
k:b=h
goto a
j:h=g
goto k
i:o= *_i32(a,uint32(l3)+28)
i= *_i32(a,uint32(o)+4)
if i!=0{goto l
}
j=9844351
m:c=j
goto b
l:j=i
goto m
g:return
}
func Fn33375(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(c)+124)
*_i32(a,uint32(l1))=b
d=b-112
*_u8(a,uint32(l1))=uint8(d)
return
}
func Fn33407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g int32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
e=int32(*_u8(a,uint32(d)+16))
b=1
f=Fn33043(m,c,l1,int32(uint32(e)>>(uint(b)%32))&b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn33410(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25881312
b=Fn35521(m,l0+32)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33412(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25881476
b=Fn33949(m,l0+24)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33415(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25881636
b=Fn33831(m,l0+24)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+8))
a=c-l3
if a<=0{}else{if a==0{}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
base.MemoryCopy(m,d+l3,l1,a)
}
}
return
}
func Fn33464(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
if uint32(l0)<=127{a=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+uint32(_consts[346]))))
if a==255{b=38
}else{b=a
}
c=base.I32_extend8_s(b)
}else{c=38
}
return c
}
func Fn33473(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25883376
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33474(m*base.Module,l0 int32)int32{a:=m.M
var j,c,d,k,e,f,g,l,n,h,i,b,o,p int32
j=base.I32_div_s(int32(2),int32(32))
c=25882972
d=0
b:k=int32(*_u8(a,uint32(c)))
e=k+d*37
f=c+j+1
if uint32(f)<25883006{c=f
d=e
goto b
}
g=l0+12
l=int32(*_u8(a,uint32(g)+4))
switch l{case 0:b=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
e:return e*37+p
a:o=Fn37997(m,b)
a=m.M
p=Fn35783(m,b,o)
a=m.M
goto e
d:n= *_i32(a,uint32(g)+28)
h= *_i32(a,uint32(n)+4)
if h!=0{goto f
}
i=9844351
g:b=i
goto a
c:b=l0+31
goto a
f:i=h
goto g
}
func Fn33476(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b: *_i32(a,uint32(l0))=0
return
a:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn33523(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+320)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+320)=l1
return
a:c=Fn33454(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
Fn33742(m,c)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn33531(m*base.Module,l0 int32)int32{a:=m.M
var b int32
*_i32(a,uint32(l0)+8)=2
b= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b& -2147483648
return l0
}
func Fn33542(m*base.Module,l0 int32){a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{d=e
}else{d=c>>5
}
*_i32(a,uint32(l0)+8)=d
return
}
func Fn33553(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,256)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn32116(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25884908
goto c
}
func Fn33575(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25885296
b= *_i32(a,uint32(l0)+112)
if b!=0{goto a
}
b:d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return d
a:Fn34280(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return 0
}
func Fn33576(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=25885296
b= *_i32(a,uint32(l0)+112)
if b!=0{goto b
}
c:d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn34280(m,b)
a=m.M
c=m.ExcPending
if c==0{goto c
}
a:return
}
func Fn33594(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25885436
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return l0
a:Fn34280(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn33595(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25885436
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn34280(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn33607(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn34278(m,840)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:Fn33603(m,a,l0)
c=m.ExcPending
if c!=0{goto a
}
goto b
goto b
}
func Fn33616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+676)
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+36)
e=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,b,l4)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn33680(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
d= *_i32(a,uint32(l0)+4)
c=0
if l1<c{b=c
}else{e= *_i32(a,uint32(d)+4)
if e<=l1{b=c
}else{f= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(f+l1<<2))
b=g
}
}
if b==0{return 0
}
h= *_i32(a,uint32(b))
return h
}
func Fn33681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
d= *_i32(a,uint32(l0)+4)
c=0
if l1<c{b=c
}else{e= *_i32(a,uint32(d)+4)
if e<=l1{b=c
}else{f= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(f+l1<<2))
b=g
}
}
if b==0{return 0
}
h= *_i32(a,uint32(b)+68)
return h
}
func Fn33725(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0))=25886740
b= *_i32(a,uint32(l0)+8)
Fn35245(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33726(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
if b<=0{goto a
}
b:return
a:Fn35368(m,28249164)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn33721(m,l0,l1)
a=m.M
d=m.ExcPending
if d==0{e= *(*int32)(unsafe.Add(a,_consts[347]))
Fn37808(m,e)
a=m.M
goto b
}
c:return
}
func Fn33733(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25886844
b= *_i32(a,uint32(l0)+40)
Fn33742(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34397(m,l0+4)
a=m.M
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn33734(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
*_i32(a,uint32(l0))=25886844
b= *_i32(a,uint32(l0)+40)
Fn33742(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34397(m,l0+4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn33735(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,44)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn33732(m,a,l0+4)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn33766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,p,G,H,d,i,I,J,K,j,L,q,r,N,O,s int32
var P,Q,t,k,R,u,S,e,T,U,v,c,f,V,W,l int32
var w,X,Y,x,y,z,n,A,o,B,C,Z,aa,ab,ac,D int32
var ad,ae,g,E int32
var af,ag,ah,ai int64
var h,F,aj,ak float64
b= *_i32(a,uint32(l0)+84)
if b!=2147483647{goto e
}
E=0
f:return E
e:p=0
G= *_i32(a,uint32(l0)+80)
if b<G{g=p
goto b
}
H= *_i32(a,uint32(l0)+84)
if H<b{g=p
goto b
}
d= *_i32(a,uint32(l0)+76)
i= *_i32(a,uint32(d)+24)
switch i{case 0:goto g
case 1:goto h
default:}
u= *_i32(a,uint32(d)+4)
S= *_i32(a,uint32(l0)+76)
e= *_i32(a,uint32(S)+8)
if i!=3{c=e
goto a
}
if u!=1{c=e
goto a
}
if e!=29{c=e
goto a
}
if b&3!=0{goto i
}
T=base.I32_rem_s(b,int32(100))
if T!=0{goto j
}
U=base.I32_rem_s(b,int32(400))
if U!=0{goto k
}
v=29
l:c=v
a:ai=Fn32143(m,b,u,c)
a=m.M
f=base.B2i32(i==3)
h=base.F64_convert_i64_s(ai)
c:V= *_i32(a,uint32(l0)+76)
W= *_i32(a,uint32(V)+12)
l=base.I32_trunc_sat_f64_s(h)
w=l+5
if-5<=l{goto m
}
Y=base.I32_div_u_s(-6-l,int32(7))
x=Y^ -1
n:y=w+x*-7
if y!=0{goto o
}
z=7
p:n=W-z
if f!=0{goto q
}
A=7
r:o=0
if f!=0{goto s
}
B=base.B2i32(n<o)
t:if B!=0{goto u
}
C=o
v:F=base.F64_add(h,base.F64_convert_i32_s(n+C))
w:Z= *_i32(a,uint32(l0)+76)
aa= *_i32(a,uint32(Z)+20)
*_f64(a,uint32(l3))=base.F64_add(base.F64_mul(F,float64(8.64e+07)),base.F64_convert_i32_s(aa))
ab= *_i32(a,uint32(l0)+76)
ac= *_i32(a,uint32(ab)+28)
if ac!=2{goto x
}
y:D=1
ad= *_i32(a,uint32(l0)+76)
ae= *_i32(a,uint32(ad)+28)
if ae!=0{g=D
goto b
}
ak= *_f64(a,uint32(l3))
*_f64(a,uint32(l3))=base.F64_sub(ak,base.F64_convert_i32_s(l2))
g=D
b:E=g
goto f
h:j= *_i32(a,uint32(d)+16)
L= *_i32(a,uint32(l0)+76)
q= *_i32(a,uint32(L)+4)
if 0<j{goto z
}
N= *_i32(a,uint32(l0)+76)
O= *_i32(a,uint32(N)+4)
s=7
if b&3!=0{k=0
goto d
}
P=base.I32_rem_s(b,int32(100))
if P!=0{k=12
goto d
}
Q=base.I32_rem_s(b,int32(400))
if Q!=0{goto A
}
t=12
B:k=t
d:R=int32(*_i8(a,uint32(k+(O+25843488))))
ah=Fn32143(m,b,q,R)
a=m.M
f=1
h=base.F64_add(base.F64_convert_i32_s(j*s+s),base.F64_convert_i64_s(ah))
goto c
g:I= *_i32(a,uint32(d)+4)
J= *_i32(a,uint32(l0)+76)
K= *_i32(a,uint32(J)+8)
af=Fn32143(m,b,I,K)
a=m.M
F=base.F64_convert_i64_s(af)
goto w
z:r=7
ag=Fn32143(m,b,q,1)
a=m.M
f=0
h=base.F64_add(base.F64_convert_i32_u(j*r-r),base.F64_convert_i64_s(ag))
goto c
A:t=0
goto B
i:c=28
goto a
j:c=29
goto a
k:v=28
goto l
m:X=base.I32_div_u_s(w,int32(7))
x=X
goto n
o:z=y
goto p
q:A= -7
goto r
s:B=base.B2i32(o<n)
goto t
u:C=A
goto v
x:aj= *_f64(a,uint32(l3))
*_f64(a,uint32(l3))=base.F64_sub(aj,base.F64_convert_i32_s(l1))
goto y
}
func Fn33772(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b float64
var c int32
a= *(*float64)(unsafe.Add(d,uint32(l1)))
b= *(*float64)(unsafe.Add(d,uint32(l2)))
if base.F64_lt(a,b)!=0{c= -1
}else{c=base.F64_ne(a,b)
}
return c
}
func Fn33784(m*base.Module,l0 int32)int32{a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+16)=b
*_i32(a,uint32(l0))=25887940
return l0
}
func Fn33790(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=l1
return
a:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn33791(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+20)=l1
return
a:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn33792(m*base.Module,l0 int32,l1 int32)float64{b:=m.M
var c,d int32
var e,a float64
c= *(*int32)(unsafe.Add(b,uint32(l1)))
if c<=0{goto a
}
a=float64(0)
b:return a
a:e=Fn31681(m,l0,l1)
b=m.M
d=m.ExcPending
if d==0{a=e
goto b
}
return float64(0)
}
func Fn33797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l3))
if 0<b{goto a
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+92)
m.T0[d].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn33810(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25888124
b=Fn34397(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33811(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,h,p,f,i,q,j,k,g,l,r,s,n,o int32
var d,t,u int32
b=0
c= *(*int32)(unsafe.Add(a,_consts[348]))
e=Fn37997(m,c)
a=m.M
if c==b{g=b
goto b
}
if e<=0{g=b
goto b
}
h=32
p=base.I32_div_s(e-h,h)
f=c
i=b
c:q=int32(*_u8(a,uint32(f)))
j=q+i*37
k=f+p+1
if uint32(k)<uint32(c+e){f=k
i=j
goto c
}
g=j
b:l=l0+12
r=int32(*_u8(a,uint32(l)+4))
switch r{case 0:d=9844351
goto a
case 1:goto d
case 2:goto e
default:}
base.Wasm_trap_unreachable()
for{}
f:return g*37+u
a:t=Fn37997(m,d)
a=m.M
u=Fn35783(m,d,t)
a=m.M
goto f
e:s= *_i32(a,uint32(l)+28)
n= *_i32(a,uint32(s)+4)
if n!=0{goto g
}
o=9844351
h:d=o
goto a
d:d=l0+31
goto a
g:o=n
goto h
}
func Fn33831(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25888292
b=Fn35521(m,l0+400)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn33034(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn33872(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+256))
if l0!=a{goto a
}
b:return l0
a:Fn34280(m,a)
b=m.M
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn33875(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c= *(*int32)(unsafe.Add(b,uint32(l1)))
if c<=0{goto a
}
a= -1
b:return a
a:d=Fn33061(m,l0,l1)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn33892(m*base.Module,l0 int32)int32{a:=m.M
var b int64
*_i32(a,uint32(l0)+24)=0
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return l0
}
func Fn33896(m*base.Module,l0 int32){a:=m.M
var b int64
*_i32(a,uint32(l0)+24)= -1
b= -1
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
}
func Fn33918(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25889192
b=Fn35414(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33920(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c=0
*_i32(a,uint32(l0)+360)=c
*_i32(a,uint32(l0)+16)=c
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
d=int32(*_u16(a,uint32(b)+8))
if d&1!=0{e=2
}else{e=d&30
}
*_u16(a,uint32(b)+8)=uint16(e)
}else{}
f= *_i32(a,uint32(l0)+376)
*_i32(a,uint32(l0)+380)=f+l1<<1
return
}
func Fn33929(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25889552
b=Fn35521(m,l0+408)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn33034(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn33949(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25889740
b=Fn35521(m,l0+404)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn33034(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn33951(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
c=0
*_i32(a,uint32(l0)+360)=c
*_i32(a,uint32(l0)+16)=c
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
d=int32(*_u16(a,uint32(b)+8))
if d&1!=0{e=2
}else{e=d&30
}
*_u16(a,uint32(b)+8)=uint16(e)
}else{}
*_i32(a,uint32(l0)+392)=l1
*_i32(a,uint32(l0)+380)=l1
*_i32(a,uint32(l0)+388)=0
return
}
func Fn33999(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0)+4)=25890396
*_i32(a,uint32(l0))=25890348
b=Fn35521(m,l0+8)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return l0
}
func Fn34000(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25890396
b=4
c=l0-b
*_i32(a,uint32(c))=25890348
d=Fn35521(m,l0+b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
return c
}
func Fn34001(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0)+4)=25890396
*_i32(a,uint32(l0))=25890348
b=Fn35521(m,l0+8)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn34103(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c int32
a=Fn34166(m,l0,l1,0)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(a)+76))=l2
*(*int32)(unsafe.Add(b,uint32(a)))=25891808
return a
}
func Fn34104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=Fn34168(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(b))=25891808
d= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+76)=d
return b
}
func Fn34107(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,80)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn34104(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25891952
goto c
}
func Fn34109(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,80)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn34104(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25892096
goto c
}
func Fn34111(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,80)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn34104(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25892240
goto c
}
func Fn34114(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e int32
a=Fn34278(m,76)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto b
}
c:return a
a:return 0
b:d=Fn34168(m,a,l0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(d)))=25892384
goto c
}
func Fn34118(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25892536
b=Fn35414(m,l0+76)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34167(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn34119(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=b
*_i32(a,uint32(l0))=25892536
b=Fn35414(m,l0+76)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34167(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34143(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,220)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn34140(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn34153(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25893512
b= *_i32(a,uint32(l0)+76)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34167(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn34154(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=25893512
b= *_i32(a,uint32(l0)+76)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34167(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34162(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=d
*_i32(a,uint32(l0))=25894216
b= *_i32(a,uint32(l0)+76)
Fn35245(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+80)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34167(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
}
func Fn34169(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+68)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+68)=l1
return
a:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn34180(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d int32
b=m.G0
a=b-80
m.G0=a
c=Fn34179(m,l0,0,l1)
d=m.ExcPending
if d!=0{return 0
}
m.G0=a+80
return c
}
func Fn34191(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l1==a{return 0
}
d= *(*int32)(unsafe.Add(c,uint32(l1)))
if d<=0{e= *(*int32)(unsafe.Add(c,uint32(l0)+32))
b=e
}else{b=a
}
return b
}
func Fn34193(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l1==0{goto a
}
b= *_i32(a,uint32(l1))
if 0<b{goto a
}
*_i32(a,uint32(l0)+28)=0
c=Fn34189(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*_i32(a,uint32(l0)+32)=c
a:return
b:return
}
func Fn34260(m*base.Module,l0 int32)int32{var a,b,c,d,e int32
_,_=b,d
Fn34259(m,l0)
a=m.ExcPending
if a!=0{goto a
}
b=Fn35521(m,l0+92)
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+4)
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn34291(m*base.Module,l0 int32){b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a!=l0+24{goto a
}
b:return
a:Fn34280(m,a)
b=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn34294(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b int32
c= *_i32(a,uint32(l1))
if 0<c{}else{b= *_i32(a,uint32(l0)+20)
if b<=0{}else{*_i32(a,uint32(l1))=b
}
}
return
}
func Fn34314(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0))=25895944
b=Fn35874(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn34317(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
d= *(*int32)(unsafe.Add(c,uint32(l2)))
if d<=a{goto a
}
b=a
b:return b
a:e=Fn35886(m,l0+4,l1)
c=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn34329(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
*_i32(a,uint32(l0))=25896260
b= *_i32(a,uint32(l0)+56)
Fn35230(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+60)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34551(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
}
func Fn34330(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
*_i32(a,uint32(l0))=25896260
b= *_i32(a,uint32(l0)+56)
Fn35230(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+60)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34551(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,f)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn34352(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,c,d int32
e= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l2)+8)
b= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l1)+4)
if c==b{d=e-f
}else{d=b-c
}
return d
}
func Fn34372(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
if uint32(l1)<=3{c=int32(*(*uint16)(unsafe.Add(b,uint32(l1<<1)+uint32(_consts[349]))))
d= *(*int32)(unsafe.Add(b,uint32(l0+c)))
a=d
}else{a=0
}
return a
}
func Fn34406(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,36)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn34402(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn34413(m*base.Module,l0 int32,l1 int32){var a,b,c,d,e int32
_,_=b,d
a=0
b=Fn34401(m,l0,9844351,a,a,a)
c=m.ExcPending
if c!=0{goto a
}
d=Fn34390(m,l0,l1,1)
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn34417(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25897764
b= *_i32(a,uint32(l0)+108)
Fn33742(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn34418(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=25897764
b= *_i32(a,uint32(l0)+108)
Fn33742(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34433(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l1))
if d<=0{b= *_i32(a,uint32(l0)+108)
if b!=0{c=b
}else{c=9844351
}
*_i32(a,uint32(l0)+116)=c
}else{}
return
}
func Fn34437(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto a
}
b:return
a:b=int32(*_u8(a,uint32(l0)+8))
if b!=0{goto c
}
d:Fn33742(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
goto b
c:c= *_i32(a,uint32(l0))
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto d
}
e:return
}
func Fn34440(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return
a:c=int32(*_u8(a,uint32(b)+8))
if c!=0{goto c
}
d:Fn33742(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto b
c:d= *_i32(a,uint32(b))
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto d
}
e:return
}
func Fn34441(m*base.Module)int32{a:=m.M
var b,c int32
*(*int32)(unsafe.Add(a,_consts[350]))=0
b= *(*int32)(unsafe.Add(a,_consts[351]))
if b!=0{goto a
}
b:return 1
a:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return 0
}
func Fn34530(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
_=d
b= *_i32(a,uint32(l0)+4)
c=int32(*_i8(a,uint32(l0)+8))
d=Fn34569(m,b,l1,l2,c,1,l3,l4)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn34592(m*base.Module,l0 float64)int32{return base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(l0)&9223372036854775807))
}
func Fn34595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a=l0+l1
*(*int32)(unsafe.Add(b,uint32(l2)))=a
return base.B2i32(l1<0)^base.B2i32(a<l0)
}
func Fn34596(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int64
a=base.I64_extend_i32_s(l1)*base.I64_extend_i32_s(l0)
*(*uint32)(unsafe.Add(b,uint32(l2)))=uint32(a)
return base.B2i32(uint64(a-2147483648)<18446744069414584320)
}
func Fn34622(m*base.Module,l0 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25984444
b= *_i32(a,uint32(l0)+4)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
Fn38023(m,l0)
a=m.M
return
}
func Fn34631(m*base.Module,l0 int32,l1 int32,l2 int32)float32{a:=m.M
var c,d,b int32
var e float32
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
b=2
e= *_f32(a,uint32(c+d*l1<<(uint(b)%32)+l2<<(uint(b)%32)))
return e
}
func Fn34642(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if a==0{return 0
}
c=Fn35425(m,a,l1)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return base.B2i32(c!=0)
}
func Fn34660(m*base.Module,l0 int32)int32{var a,b,c,d,e int32
a=Fn34278(m,304)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn34656(m,a,0)
d=m.ExcPending
if d!=0{goto a
}
Fn34657(m,c,l0)
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn34680(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c,g,h int32
d= *_i32(a,uint32(l0)+224)
e= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(l0)+236)
b=2
c=e+f<<(uint(b)%32)
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(c+g<<(uint(b)%32)))
return h
}
func Fn34682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,e int32
b=0
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+224)
if c!=0{d= *_i32(a,uint32(c))
f= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1))=f
e=d
}else{e=b
}
return e
}
func Fn34687(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+24)= -1
*_i64(a,uint32(l0)+36)=b
*_i32(a,uint32(l0+4)+4)=0
return
}
func Fn34689(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
b=l2
*_u16(a,uint32(l0)+536)=uint16(b)
*_i32(a,uint32(l0)+24)=l1
*_i32(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+16)=l1
*_i64(a,uint32(l0)+8)=0
return
}
func Fn34719(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25987240
b= *_i32(a,uint32(l0)+8)
Fn35245(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+16)
a=m.M
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn34720(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
*_i32(a,uint32(l0))=25987240
b= *_i32(a,uint32(l0)+8)
Fn35245(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34722(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a int32
if l1==65535{c= *(*int32)(unsafe.Add(b,uint32(l0)+80))
*(*int32)(unsafe.Add(b,uint32(l0)+80))=0
a=c
}else{a=0
}
return a
}
func Fn34723(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+8)
b=Fn35250(m,c,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
e= *_i32(a,uint32(b)+68)
return e
}
func Fn34736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,b,c,d,e,h,i int32
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0))=25987336
f=int32(*_u8(a,uint32(l2)+4))
switch f{case 0:d=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
b:h=Fn35658(m,l1,e,l3)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
*_i32(a,uint32(l0)+4)=h
return l0
a:e=d
goto b
c:d=l2+19
goto a
d:g= *_i32(a,uint32(l2)+28)
b= *_i32(a,uint32(g)+4)
if b!=0{goto f
}
c=9844351
g:e=c
goto b
f:c=b
goto g
e:return 0
}
func Fn34740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0))=25987476
b=Fn35514(m,l0+4,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return l0
}
func Fn34743(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d,f,g int32
b=0
e= *_i32(a,uint32(l0)+12)
c=int32(*_i16(a,uint32(l0)+8))
if c<b{d=e
}else{d=c>>5
}
f=Fn35560(m,l1,l0+4,b,d)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn34775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d,f,g int32
b=0
e= *_i32(a,uint32(l0)+80)
c=int32(*_i16(a,uint32(l0)+76))
if c<b{d=e
}else{d=c>>5
}
f=Fn35560(m,l1,l0+72,b,d)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn34783(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
*_i32(a,uint32(l0)+68)=l1
b=2
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25987932
return l0
}
func Fn34792(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_,_=b,d
*_i32(a,uint32(l0))=25988016
b=Fn35521(m,l0+128)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34397(m,l0+92)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34755(m,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
}
func Fn34798(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25988120
b=Fn35874(m,l0+116)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn34799(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=b
*_i32(a,uint32(l0))=25988120
b=Fn35874(m,l0+116)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35751(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34813(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+68)=0
b=2
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=25987932
c=2
*_u16(a,uint32(l0)+76)=uint16(c)
*_i32(a,uint32(l0)+72)=26254004
*_i32(a,uint32(l0))=25988368
return l0
}
func Fn34814(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=b
*_i32(a,uint32(l0))=25988368
b=Fn35521(m,l0+72)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34784(m,l0)
a=m.M
e=m.ExcPending
if e==0{return d
}
a:return 0
}
func Fn34826(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c!=0{goto a
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+4)
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return
b:return
}
func Fn34840(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c,d,e int32
_=d
a=Fn34278(m,152)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto c
}
b: *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[352])))=a
return
a:return
c:d=Fn35481(m,a,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn34841(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
*_i32(a,uint32(l0))=l1
if l1==0{*_i32(a,uint32(l0)+4)=0
return l0
}
b=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(l0)+4)=b
return l0
}
func Fn34843(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l0))=l1
if l1==0{*_i32(a,uint32(l0)+4)=0
return
}
b=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(l0)+4)=b
return
}
func Fn34847(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=25989008
b= *_i32(a,uint32(l0)+4)
Fn35245(m,b)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+4)=0
return l0
}
func Fn34902(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l1))
if b<=0{goto a
}
b:return
a:Fn35848(m,26019936,0,22634,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn34930(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=12{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[353])))
a=b
}else{a=0
}
return a
}
func Fn34934(m*base.Module,l0 int32)int32{a:=m.M
var v,b,i,j,w,x,y,z,d,k,A,l,n,e,o,p int32
var B,f,q,r,C,s,D,t,E,c,g,F,G,H,I,u int32
var h int32
_=v
v=26081620
if uint32(l0)<1114112{goto c
}
b=l0
d:if uint32(b)<128{c=b
goto a
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[354])))
if i!=0{goto e
}
j=65535
f:if uint32(b)<=uint32(j){goto g
}
if uint32(b)<=1114111{goto h
}
E= *(*int32)(unsafe.Add(a,_consts[357]))
c=E-1
a:g= *(*int32)(unsafe.Add(a,_consts[358]))
F=int32(*(*uint8)(unsafe.Add(a,_consts[359])))
switch F{case 0:goto i
case 1:goto j
case 2:goto k
default:u= -1
}
l:h=u
b:return h
c:b=int32(uint32(l0)>>4)
goto d
e:j=4095
goto f
g:w= *(*int32)(unsafe.Add(a,_consts[355]))
x=int32(*_u16(a,uint32(w+int32(uint32(b)>>5)&134217726)))
c=x+b&63
goto a
h:y= *(*int32)(unsafe.Add(a,_consts[356]))
if y<=b{goto m
}
d= *(*int32)(unsafe.Add(a,_consts[355]))
if i!=0{goto n
}
k=2040
o:A=int32(*_u16(a,uint32(d+int32(uint32(b)>>13)&524286+k)))
l=int32(*_i16(a,uint32(d+int32(uint32(b)>>8)&62+A<<1)))
n=l&65535
e=int32(uint32(b)>>4)
o=e&31
if 0<=l{goto p
}
f=1
q=2
r=d+n&32767<<(uint(f)%32)+e&24<<(uint(f)%32)+int32(uint32(o)>>(uint(q)%32))&6
C=int32(*_u16(a,uint32(r)))
s=e&7<<(uint(f)%32)
D=int32(*_u16(a,uint32(r+s)+2))
t=C<<(uint(s+q)%32)&196608|D
q:c=t+b&15
goto a
m:z= *(*int32)(unsafe.Add(a,_consts[357]))
c=z-2
goto a
n:k=128
goto o
p:p=1
B=int32(*_u16(a,uint32(d+o<<(uint(p)%32)+n<<(uint(p)%32))))
t=B
goto q
k:I=int32(*_u8(a,uint32(c+g)))
u=I
goto l
j:H= *_i32(a,uint32(g+c<<2))
h=H
goto b
i:G=int32(*_u16(a,uint32(g+c<<1)))
h=G
goto b
}
func Fn34936(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l1))
if b<=0{goto a
}
b:return
a:Fn35848(m,26053168,0,22637,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn34975(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,g,l,h,e,i,n,j,k,f,o,p,q int32
c= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0)+4)
b=0
if c==b{f=b
}else{g=32
l=base.I32_div_s(d-g,g)
if d<=0{f=b
}else{h=1
e=c
i=b
for{n=int32(*_u16(a,uint32(e)))
j=n+i*37
k=e+(l<<(uint(h)%32)+2)
if uint32(k)<uint32(c+d<<(uint(h)%32)){e=k
i=j
continue
}
break
break
}
f=j
}
}
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+16)
return f^o^p^q
}
func Fn35099(m*base.Module,l0 int32,l1 int32){a:=m.M
if l1<=1{goto b
}
a: *_i32(a,uint32(l0)+52)=1
c:return
b: *_i32(a,uint32(l0)+48)=0
if l1==1{goto c
}
goto a
goto a
}
func Fn35101(m*base.Module,l0 int32)int32{e:=m.M
var d,a,b,c int32
d= *(*int32)(unsafe.Add(e,uint32(l0)+28))
a=d&15
if a==1{b=9420891
}else{b=9405563
}
if a!=0{c=b
}else{c=9383275
}
return c
}
func Fn35119(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b= *(*int32)(unsafe.Add(c,uint32(l0)+52))
if b&-268435456==268435456{a=9420875
}else{a=9374018
}
return a
}
func Fn35142(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto a
}
b:return
a:c=int32(*_u8(a,uint32(l0)+34))
if c==0{goto c
}
d: *_i32(a,uint32(l0)+8)=0
goto b
c:Fn34280(m,b)
a=m.M
d=m.ExcPending
if d==0{goto d
}
return
}
func Fn35225(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
Fn35230(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0))
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn34280(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn35227(m*base.Module,l0 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+24)= -1
return
}
func Fn35231(m*base.Module,l0 int32)int32{f:=m.M
var b,a,g,c,i,h,d,e int32
b=0
if l0==b{e=b
}else{a= *(*int32)(unsafe.Add(f,uint32(l0)+4))
if a==0{e=b
}else{g=0
if a==g{d=g
}else{c=int32(*(*uint16)(unsafe.Add(f,uint32(a))))
i=int32(*(*uint8)(unsafe.Add(f,uint32(a)+8)))
if i==0{d=c
}else{h=8
d=c<<(uint(h)%32)|int32(uint32(c&65280)>>(uint(h)%32))
}
}
e=d&65535+a
}
}
return e
}
func Fn35264(m*base.Module,l0 int32)int32{g:=m.M
var a,c,h,o,d,b,i,p,j,e,k,q,l,n,f int32
a= *(*int32)(unsafe.Add(g,uint32(l0)))
if a==0{return 0
}
c=0
for{h=c+2
o=int32(*(*uint16)(unsafe.Add(g,uint32(a+c))))
if o!=0{c=h
continue
}
break
break
}
d=(h-2)>>1
b=0
if a==b{f=b
}else{i=32
p=base.I32_div_s(d-i,i)
if d<=0{f=b
}else{j=1
e=a
k=b
for{q=int32(*(*uint16)(unsafe.Add(g,uint32(e))))
l=q+k*37
n=e+(p<<(uint(j)%32)+2)
if uint32(n)<uint32(a+d<<(uint(j)%32)){e=n
k=l
continue
}
break
break
}
f=l
}
}
return f
}
func Fn35265(m*base.Module,l0 int32)int32{f:=m.M
var a,c,b,g,k,d,h,l,i,j,e int32
a= *(*int32)(unsafe.Add(f,uint32(l0)))
if a==0{return 0
}
c=Fn37997(m,a)
f=m.M
b=0
if a==b{e=b
}else{if c<=0{e=b
}else{g=32
k=base.I32_div_s(c-g,g)
d=a
h=b
for{l=int32(*(*uint8)(unsafe.Add(f,uint32(d))))
i=l+h*37
j=d+k+1
if uint32(j)<uint32(a+c){d=j
h=i
continue
}
break
break
}
e=i
}
}
return e
}
func Fn35270(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:Fn33742(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto e
}
goto b
c:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{goto d
}
e:return
}
func Fn35281(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+16)
if d<=c{e= *_i32(a,uint32(l0)+20)
b=base.B2i32(e!=0)
}else{b=1
}
return b
}
func Fn35291(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,d,f,a int32
c= -1
e= *(*int32)(unsafe.Add(b,uint32(l1)))
if 0<e{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if d==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(d)+12))
a=f
}
}
return a
}
func Fn35293(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1))
if 0<c{}else{b= *_i32(a,uint32(l0)+4)
if b==0{}else{d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=d
}
}
return
}
func Fn35324(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn34280(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn35353(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0))
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+48)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn35361(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn15039(m,9593396,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn35411(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=e
b=Fn34278(m,64)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto c
}
b: *_i32(a,uint32(l0))=b
return
a:return
c:d= *_i32(a,uint32(l1))
e=Fn35514(m,b,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn35424(m*base.Module,l0 int32)int32{b:=m.M
var d,c,e,a int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if d!=1{a=0
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+44))
if c==0{a=1
}else{e= *(*int32)(unsafe.Add(b,uint32(c)+4))
a=base.B2i32(e==0)
}
}
return a
}
func Fn35459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l3
*_i32(a,uint32(l0))=l1
return l0
}
func Fn35462(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+8)=c
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l1)+4)=e
return
}
func Fn35463(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+12)=b
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+4)=d
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+16)=e
return
}
func Fn35506(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=l1
*_u16(a,uint32(l0)+6)=uint16(b)
c=34
*_u16(a,uint32(l0)+4)=uint16(c)
*_i32(a,uint32(l0))=26254004
return l0
}
func Fn35514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=2
*_u16(a,uint32(l0)+4)=uint16(b)
*_i32(a,uint32(l0))=26254004
c=Fn35515(m,l0,l1,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn35531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e,f int32
d= *_i32(a,uint32(l0)+8)
b=int32(*_i16(a,uint32(l0)+4))
if b<0{c=d
}else{c=b>>5
}
e=Fn35778(m,22913,l1,c,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn35578(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,e,f,g,b,l,h,c,i,n,o,j,p,q int32
_=p
k=int32(*_u8(a,uint32(l1)+4))
switch k{case 0:c=9844351
goto a
case 1:goto d
case 2:goto e
default:}
base.Wasm_trap_unreachable()
for{}
b:n=Fn35748(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
j=0
p=Fn35574(m,l0,n,j,j,22933)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
return
a:i=c
goto b
d:c=l1+19
goto a
e:d= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(d)+8)
if e!=0{c=e
goto a
}
f=9844351
g= *_i32(a,uint32(d)+4)
if g!=0{goto f
}
b=f
g:l=int32(*_u8(a,uint32(b)))
if l==64{goto h
}
h=b
i:i=h
goto b
f:b=g
goto g
h:h=f
goto i
c:return
}
func Fn35579(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,e,f,g,b,l,h,c,i,n,o,j,p,q int32
k=int32(*_u8(a,uint32(l1)+4))
switch k{case 0:c=9844351
goto a
case 1:goto d
case 2:goto e
default:}
base.Wasm_trap_unreachable()
for{}
b:n=Fn35748(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
j=0
p=Fn35574(m,l0,n,j,j,22934)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
return p
a:i=c
goto b
d:c=l1+19
goto a
e:d= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(d)+8)
if e!=0{c=e
goto a
}
f=9844351
g= *_i32(a,uint32(d)+4)
if g!=0{goto f
}
b=f
g:l=int32(*_u8(a,uint32(b)))
if l==64{goto h
}
h=b
i:i=h
goto b
f:b=g
goto g
h:h=f
goto i
c:return 0
}
func Fn35593(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,d,h int32
e=int32(*_u8(a,uint32(l0)+4))
if e&1!=0{f=2
*_u16(a,uint32(l0)+4)=uint16(f)
}else{}
b=0
g= *_i32(a,uint32(l0)+8)
c=int32(*_i16(a,uint32(l0)+4))
if c<b{d=g
}else{d=c>>5
}
Fn35557(m,l0,b,d,l1)
a=m.M
h=m.ExcPending
if h!=0{return
}
return
}
func Fn35616(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
a=l1-4096
if uint32(a)<=21{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[360])))
b=c
}else{b= -1
}
return b
}
func Fn35627(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,h,e,i,o,j,p,f,q,r,k,l,g,s,c int32
var d int32
n=m.G0
b=n-16
m.G0=b
h=0
*_i32(a,uint32(b)+12)=h
e=b+12
i= -1
if e==h{c=i
goto a
}
o= *_i32(a,uint32(e))
if 0<o{c=i
goto a
}
if 1114112<=uint32(l1){goto d
}
if uint32(l1)<=55295{f=int32(uint32(l1)>>4)&268435454+26129888
goto c
}
if uint32(l1)<56320{goto e
}
j=0
f:if uint32(l1)<=65535{f=int32(uint32(l1)>>4)&268435454+j+26129888
goto c
}
p=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[361])))
f=int32(uint32(l1)>>4)&126+p<<1+26129888
c:q=int32(*_u16(a,uint32(f)))
r=int32(*_u16(a,uint32(q<<3+l1&31<<1)+uint32(_consts[362])))
k= *_i32(a,uint32(r<<2)+uint32(_consts[363]))
l=k&1023
g=k&4095
if uint32(g)<1024{c=l
goto a
}
if uint32(g)<2048{goto g
}
if uint32(g)<3072{goto h
}
s=int32(*_u16(a,uint32(l<<1)+uint32(_consts[364])))
c=s
a:d=c
b:m.G0=b+16
return d
d: *_i32(a,uint32(e))=1
d= -1
goto b
e:j=640
goto f
g:d=0
goto b
h:d=1
goto b
}
func Fn35648(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return-1
}
b= *_i32(a,uint32(l0)+88)
c=int32(*_i8(a,uint32(int32(uint32(b)>>28))+uint32(_consts[365])))
return c
}
func Fn35688(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
Fn35641(m,b+112)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn35641(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn34280(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn34280(m,l0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn35693(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return
a:Fn35230(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0))=0
goto b
}
return
}
func Fn35729(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c int32
a=Fn35873(m,l0,l1,0,l2)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(a)))=26273432
return a
}
func Fn35736(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l1)+8)
b=int32(*_i16(a,uint32(l1)+4))
if b<0{c=d
}else{c=b>>5
}
*_i32(a,uint32(l0)+112)=c
return
}
func Fn35748(m*base.Module,l0 int32)int32{b:=m.M
var ag,ah,a,ai,d,aj,e,D,ak,E,f,F,al,G,H,g int32
var h,am,i,I,an,J,j,K,ao,L,N,k,l,ap,n,O int32
var aq,P,o,ar,p,Q,as,R,q,S,at,T,U,r,s,au int32
var t,V,av,W,u,X,aw,Y,Z,v,w,ax,x,aa,ay,ab int32
var y,az,z,ac,aA,ad,A,aB,B,ae,aC,af,C,c int32
if l0==0{goto c
}
a=l0
d:ai=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if ai==0{goto e
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if d==122{c=1
goto a
}
if d==101{goto f
}
if 97<=base.I32_extend8_s(d){goto g
}
switch d-65{case 0:goto h
default:case 4:goto i
case 7:goto j
case 11:goto k
case 13:goto l
case 19:goto m
}
b:c=1
a:return c
c:ag=Fn34392(m)
b=m.M
ah=m.ExcPending
if ah==0{a=ag
goto d
}
return 0
e:return 1
f:aj=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if aj&223!=76{goto b
}
e=4
D=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if D&223==76{goto n
}
E=D
o:f=E&255
if f==0{c=e
goto a
}
if f==45{c=e
goto a
}
if f!=95{goto b
}
c=e
goto a
n:ak=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
E=ak
goto o
g:switch d-97{case 0:goto p
default:goto b
case 7:case 11:goto q
case 13:goto r
case 19:goto s
}
ar=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if ar&223!=89{goto b
}
p=6
Q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if Q&223==69{goto t
}
R=Q
u:q=R&255
if q==0{c=p
goto a
}
if q==45{c=p
goto a
}
if q!=95{goto b
}
c=p
goto a
r:ap=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if ap&223!=76{goto b
}
n=5
O=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if O&223==68{goto v
}
P=O
w:o=P&255
if o==0{c=n
goto a
}
if o==45{c=n
goto a
}
if o!=95{goto b
}
c=n
goto a
q:K=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if K&223!=73{goto x
}
ao=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
L=ao
N=a+3
y:if L&223!=84{goto b
}
k=3
l=int32(*(*uint8)(unsafe.Add(b,uint32(N))))
if l==0{c=k
goto a
}
if l==45{c=k
goto a
}
if l!=95{goto b
}
c=k
goto a
p:am=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if am&223!=90{goto b
}
i=2
I=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if I&223==69{goto z
}
J=I
A:j=J&255
if j==0{c=i
goto a
}
if j==45{c=i
goto a
}
if j!=95{goto b
}
c=i
goto a
s:F=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if F&223!=85{goto B
}
al=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
G=al
H=a+3
C:if G&223!=82{goto b
}
g=2
h=int32(*(*uint8)(unsafe.Add(b,uint32(H))))
if h==0{c=g
goto a
}
if h==45{c=g
goto a
}
if h!=95{goto b
}
c=g
goto a
B:G=F
H=a+2
goto C
z:an=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
J=an
goto A
x:L=K
N=a+2
goto y
v:aq=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
P=aq
goto w
t:as=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
R=as
goto u
j:aB=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if aB&223!=89{goto b
}
B=6
ae=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if ae&223==69{goto D
}
af=ae
E:C=af&255
if C==0{c=B
goto a
}
if C==45{c=B
goto a
}
if C==95{c=B
goto a
}
goto b
l:az=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if az&223!=76{goto b
}
z=5
ac=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if ac&223==68{goto F
}
ad=ac
G:A=ad&255
if A==0{c=z
goto a
}
if A==45{c=z
goto a
}
if A!=95{goto b
}
c=z
goto a
i:ax=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if ax&223!=76{goto b
}
x=4
aa=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if aa&223==76{goto H
}
ab=aa
I:y=ab&255
if y==0{c=x
goto a
}
if y==45{c=x
goto a
}
if y!=95{goto b
}
c=x
goto a
k:X=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if X&223!=73{goto J
}
aw=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
Y=aw
Z=a+3
K:if Y&223!=84{goto b
}
v=3
w=int32(*(*uint8)(unsafe.Add(b,uint32(Z))))
if w==0{c=v
goto a
}
if w==45{c=v
goto a
}
if w!=95{goto b
}
c=v
goto a
h:au=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if au&223!=90{goto b
}
t=2
V=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if V&223==69{goto L
}
W=V
M:u=W&255
if u==0{c=t
goto a
}
if u==45{c=t
goto a
}
if u!=95{goto b
}
c=t
goto a
m:S=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if S&223!=85{goto N
}
at=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
T=at
U=a+3
O:if T&223!=82{goto b
}
r=2
s=int32(*(*uint8)(unsafe.Add(b,uint32(U))))
if s==0{c=r
goto a
}
if s==45{c=r
goto a
}
if s!=95{goto b
}
c=r
goto a
N:T=S
U=a+2
goto O
L:av=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
W=av
goto M
J:Y=X
Z=a+2
goto K
H:ay=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
ab=ay
goto I
F:aA=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
ad=aA
goto G
D:aC=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
af=aC
goto E
}
func Fn35766(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=0
for{b=a+2
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0+a))))
if c!=0{a=b
continue
}
break
break
}
return(b-2)>>1
}
func Fn35773(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=0
for{b=int32(*(*uint16)(unsafe.Add(c,uint32(l1+a))))
*(*uint16)(unsafe.Add(c,uint32(l0+a)))=uint16(b)
if b!=0{a=a+2
continue
}
break
break
}
return
}
func Fn35776(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
if l2<=0{}else{a=l2<<1
if a==0{}else{base.MemoryCopy(m,l0,l1,a)
}
}
return
}
func Fn35779(m*base.Module,l0 int32)int32{var a int32
if uint32((l0-97)&65535)<26{a=l0-32
}else{a=l0
}
return a&65535
}
func Fn35797(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
_=d
b= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(b)+28)
d=m.T0[c].(func(*base.Module,int32,int64,int64,int32,int32,int32)int32)(m,l0,l1,l2,l3,10,l4)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn35811(m*base.Module,l0 int32)int64{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+64)
c= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(l0)+40)
f=int32(*_u8(a,uint32(d+(b+e)+96)))
return base.I64_extend_i32_s(c+f)
}
func Fn35812(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+64)
c= *_i32(a,uint32(b)+20)
d=int32(*_u8(a,uint32(b+(base.I32_wrap_i64(l1)-c)+132)))
e= *_i32(a,uint32(b)+8)
return d-e
}
func Fn35813(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l0)+8))
if b&32!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+60)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+60)=0
goto b
}
return
}
func Fn35815(m*base.Module,l0 int32)int64{a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l0)+60)
e= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{d=e
}else{d=c>>5
}
return base.I64_extend_i32_s(d)
}
func Fn35896(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=26276456
b= *_i32(a,uint32(l0)+16)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+16)=0
return l0
}
func Fn35899(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
if l2<0{}else{b= *_i32(a,uint32(l0)+4)
if b<=l2{}else{c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c+l2<<2))=l1
}
}
return
}
func Fn35905(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0))=26276508
b= *_i32(a,uint32(l0)+16)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+16)=0
return l0
}
func Fn35907(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var b,c int32
if l2<0{}else{b= *_i32(a,uint32(l0)+4)
if b<=l2{}else{c= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(c+l2<<3))=l1
}
}
return
}
func Fn35964(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0))
d=int32(*_u16(a,uint32(c)+4))
b=Fn36072(m,d)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b==0{*_i32(a,uint32(l0)+4)= -10
}else{}
return b
}
func Fn35991(m*base.Module,l0 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn35987(m,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn36019(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+20)=1
b=0
*_i32(a,uint32(l0)+40)=b
c= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=c&b
return 1
}
func Fn36020(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return 0
}
b=0
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+20)=b
c= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=c&b
return 1
}
func Fn36031(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e int32
if l2==0{goto b
}
a=Fn16434(m,l1,55,0,l2)
b=m.ExcPending
if b!=0{goto a
}
if a==0{return-1
}
b:Fn17914(m)
c=m.ExcPending
if c!=0{goto a
}
d=Fn16451(m,l1)
e=m.ExcPending
if e==0{return d-1
}
a:return 0
}
func Fn36077(m*base.Module)int32{b:=m.M
var a,c,d int32
a= *(*int32)(unsafe.Add(b,_consts[366]))
if a==0{return 28252984
}
c=m.T0[a].(func(*base.Module)int32)(m)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn36086(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
if l0==c{a=c
goto a
}
d=Fn38022(m,l0)
b=m.M
if d!=0{a=d
goto a
}
e=Fn36077(m)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)))=2
a=0
a:return a
b:return 0
}
func Fn36088(m*base.Module,l0 int32)int32{c:=m.M
var e,f,g,h,b,a,j,k,l,d int32
var i int64
e=0
if l0==e{d=e
goto b
}
f=1
i=base.I64_extend_i32_u(f)*base.I64_extend_i32_u(l0)
g=base.I32_wrap_i64(i)
if uint32(f|l0)<65536{b=g
goto c
}
if base.I32_wrap_i64(int64(uint64(i)>>32))!=0{goto d
}
h=g
e:b=h
c:a=Fn38022(m,b)
c=m.M
if a==0{goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(a-4))))
if j&3==0{goto a
}
if b==0{goto a
}
base.MemoryFill(m,a,int32(0),b)
a:if a!=0{d=a
goto b
}
k=Fn36077(m)
c=m.M
l=m.ExcPending
if l!=0{goto f
}
*(*int32)(unsafe.Add(c,uint32(k)))=2
d=0
b:return d
d:h= -1
goto e
f:return 0
}
func Fn36091(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{b= *_i32(a,uint32(l0)+4)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36123(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b int32
c= *_i32(a,uint32(l1))
Fn38023(m,c)
a=m.M
b= *_i32(a,uint32(l1)+20)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
Fn38023(m,l1)
a=m.M
return 2
}
func Fn36133(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int32
if l1!=0{b= *_i32(a,uint32(l1))
Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
Fn38023(m,l1)
a=m.M
return 2
}
func Fn36139(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
a=Fn38022(m,c)
b=m.M
if a==0{}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if d&3==0{}else{if c==0{}else{base.MemoryFill(m,a,int32(0),c)
}
}
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+16))=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=7
}else{}
return a
}
func Fn36140(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d int32
c=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
a=Fn38022(m,c)
b=m.M
if a==0{}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(a-4))))
if d&3==0{}else{if c==0{}else{base.MemoryFill(m,a,int32(0),c)
}
}
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+16))=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=8
}else{}
return a
}
func Fn36147(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,c,e int32
d= *_i32(a,uint32(l2)+20)
b=92
c=d+l1*b-b
e= *_i32(a,uint32(c))
*_i32(a,uint32(c))=e|1
return 0
}
func Fn36222(m*base.Module)int32{b:=m.M
var a int32
var c int64
a=Fn38022(m,20)
b=m.M
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+16))=0
c=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
}else{}
return a
}
func Fn36226(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{b= *_i32(a,uint32(l0)+28)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(c)+56)
if uint32(d)<uint32(b){*_i32(a,uint32(c)+56)=b
}else{}
return 0
}
func Fn36241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,e,f,g,h,c int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+56))
a=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if uint32(a)<uint32(l2){goto b
}
c=a
c:return c
a:return 0
b:f= *(*int32)(unsafe.Add(b,uint32(l0)))
g=m.T0[f].(func(*base.Module,int32)int32)(m,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g+a
goto c
}
func Fn36242(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a int32
if uint32(l1)<uint32(l2){goto a
}
a=0
b:return a
a:c= *(*int32)(unsafe.Add(b,uint32(l0)+56))
d=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l1,l2-1)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn36250(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<uint32(l1){goto b
}
a:a=0
c:return a
b:b=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if b==10{a=1
goto c
}
goto a
goto a
}
func Fn36251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(c)))
e=int32(*_u8(a,uint32(d)+uint32(_consts[367])))
*_u8(a,uint32(l3))=uint8(e)
f= *_i32(a,uint32(l1))
b=1
*_i32(a,uint32(l1))=f+b
return b
}
func Fn36255(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,e,f,g,b,c int32
if uint32(l1)<uint32(l2){goto a
}
c=l1
b:return base.B2i32(c==l2)
a:a=l1
c:e= *(*int32)(unsafe.Add(d,uint32(l0)))
f=m.T0[e].(func(*base.Module,int32)int32)(m,a)
d=m.M
g=m.ExcPending
if g!=0{goto d
}
b=f+a
if uint32(b)<uint32(l2){a=b
goto c
}
c=b
goto b
d:return 0
}
func Fn36264(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,c int32
a=3
b=base.I32_div_s(l1,a)
c= *(*int32)(unsafe.Add(d,uint32(l0+b<<2)))
return int32(uint32(c)>>(uint(16-(l1-b*a)<<(uint(a)%32))%32))&255
}
func Fn36265(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 4294966796<=uint32(l0){b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[368])))
a=b
}else{a=8984311
}
return a
}
func Fn36285(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=127{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[369]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36297(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d int32
a=l0+1
if uint32(l1)<=uint32(a){goto a
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if c!=10{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if d==0{return 1
}
a:return 0
}
func Fn36299(m*base.Module,l0 int32)int32{var a,b int32
if 1114111<uint32(l0){a= -400
}else{a=4
}
if uint32(l0)<=65535{b=2
}else{b=a
}
return b
}
func Fn36307(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d int32
a=l0+1
if uint32(l1)<=uint32(a){goto a
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if c!=10{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if d==0{return 1
}
a:return 0
}
func Fn36317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)+3))
d=int32(*_u8(a,uint32(l0)+2))
e=int32(*_u8(a,uint32(l0)))
f=int32(*_u8(a,uint32(l0)+1))
b=8
return c|(d|(e&127<<16|f<<(uint(b)%32)))<<(uint(b)%32)
}
func Fn36318(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l1)))=int32(uint32((l0^base.I32_rotr(l0,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l0,a)
return 4
}
func Fn36324(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(l0)+1))
e=int32(*_u8(a,uint32(l0)+3))
f=int32(*_u8(a,uint32(l0)+2))
b=8
return c|(d|(e&127<<16|f<<(uint(b)%32)))<<(uint(b)%32)
}
func Fn36354(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[370]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36358(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[371]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36362(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[372]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36366(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[373]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36370(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[374]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36371(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[375]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36375(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[376]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36376(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[377]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36380(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[378]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36384(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[379]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36385(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[380]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36389(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[381]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36393(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[382]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36397(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[383]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36401(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[384]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36430(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
if uint32(l0)<=255{a=1
c=int32(*(*uint16)(unsafe.Add(d,uint32(l0<<(uint(a)%32))+uint32(_consts[385]))))
b=int32(uint32(c)>>(uint(l1)%32))&a
}else{b=0
}
return b
}
func Fn36434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var p,f,g,h,i,c,d,q,j,k,l,a,e,r int32
var n,o int64
p= *(*int32)(unsafe.Add(b,uint32(l0)+500))
if p!=23344{f=1
g=l1*l2
n=base.I64_extend_i32_u(f)*base.I64_extend_i32_u(g)
h=base.I32_wrap_i64(n)
if uint32(f|g)<65536{c=h
}else{if base.I32_wrap_i64(int64(uint64(n)>>32))!=0{i= -1
}else{i=h
}
c=i
}
d=Fn38022(m,c)
b=m.M
if d==0{}else{q=int32(*(*uint8)(unsafe.Add(b,uint32(d-4))))
if q&3==0{}else{if c==0{}else{base.MemoryFill(m,d,int32(0),c)
}
}
}
return d
}
j=0
if l1==j{a=j
}else{o=base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l2)
k=base.I32_wrap_i64(o)
if uint32(l1|l2)<65536{a=k
}else{if base.I32_wrap_i64(int64(uint64(o)>>32))!=0{l= -1
}else{l=k
}
a=l
}
}
e=Fn38022(m,a)
b=m.M
if e==0{}else{r=int32(*(*uint8)(unsafe.Add(b,uint32(e-4))))
if r&3==0{}else{if a==0{}else{base.MemoryFill(m,e,int32(0),a)
}
}
}
return e
}
func Fn36472(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
if l0==0{return 38
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+540))
if a==0{return 0
}
c= *(*int32)(unsafe.Add(b,uint32(a)+20))
return c
}
func Fn36473(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+540))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+24))
b=e
}
}
return b
}
func Fn36474(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
if l0==0{return 38
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+144))
if a==0{return 0
}
c= *(*int32)(unsafe.Add(b,uint32(a)+20))
return c
}
func Fn36482(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
b=16540
c=Fn37990(m,l0+b,l1+b)
a=m.M
if c!=0{d=c
}else{e=int32(*_u16(a,uint32(l0)+16))
f=int32(*_u16(a,uint32(l1)+16))
d=e-f
}
return d
}
func Fn36489(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+6)))
b=a|l1
if b&65535!=a{*(*uint16)(unsafe.Add(c,uint32(l0)+6))=uint16(b)
}else{}
return
}
func Fn36494(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=d+1
e=128
*_u8(a,uint32(l1))=uint8(e)
b=int32(*_u16(a,uint32(l0)+28))
c=8
*_i32(a,uint32(l1)+12)=(b<<(uint(c)%32)|int32(uint32(b)>>(uint(c)%32)))&65535
return
}
func Fn36496(m*base.Module,l0 int32){a:=m.M
var b,c int32
_=c
b= *_i32(a,uint32(l0)+20)
if b!= -1{c=Fn14042(m,b)
a=m.M
*_i32(a,uint32(l0)+20)= -1
}else{}
return
}
func Fn36534(m*base.Module,l0 int32,l1 int32)int32{var c,b,a,d,e int32
c=m.G0
b=1024
a=c-b
m.G0=a
d=Fn36535(m,l0,a,b,l1)
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+1024
return d
}
func Fn36551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int32)int32{var a,b int32
a=Fn36552(m,l0,l1,l2,l1,l2,l3,l4,l5,l6,0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int32)int32{var a,b int32
a=Fn36552(m,l0,l1,l2,l1,l2,l3,l4,l5,l6,0,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36554(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 48<uint32(l0){return 8527166
}
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[386])))
return a
}
func Fn36577(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var d,b,a,e int32
d=m.G0
b=16
a=d-b
m.G0=a
Fn36575(m,l0,l1,a)
c=m.M
e= *(*int32)(unsafe.Add(c,uint32(a)))
m.G0=a+b
return e
}
func Fn36583(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{b= *_i32(a,uint32(l0)+8)
if b!=0{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36592(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=3{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
f=Fn37990(m,e,9205723)
c=m.M
b=base.B2i32(f==0)
}
}
return b
}
func Fn36602(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e,f int32
_=e
a=Fn36603(m,l0)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a==0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(a)+256))
if d==1{goto b
}
e=Fn36595(m,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
b:return a
a:return 0
}
func Fn36620(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+256))
if d==1{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+628))
b=e
}
}
return b
}
func Fn36622(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
if l0==0{return-1
}
a= *(*int32)(unsafe.Add(c,uint32(l0)+672))
if a== -1{d= *(*int32)(unsafe.Add(c,uint32(l0)+332))
b=d
}else{b=a
}
return b
}
func Fn36623(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+256))
if d!=0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+728))
b=e
}
}
return b
}
func Fn36629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,e,j,k,p,l,d,q,n,i,r,o,g,s,t int32
var f,c,u int32
_=u
h=Fn37997(m,l1)
a=m.M
b=h+1
e=0
if l0==e{f=e
goto a
}
if b==0{goto d
}
j= *_i32(a,uint32(l0)+152)
if uint32(b)<=uint32(j){goto e
}
if 1024<=uint32(b){goto f
}
g=Fn38022(m,2048)
a=m.M
if g==0{f=e
goto a
}
s= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=g
*_i32(a,uint32(g))=s
t= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=t+2048
*_i32(a,uint32(l0)+152)=2044-b
*_i32(a,uint32(l0)+148)=h+5
f=4+g
a:c=f
b:if c!=0{goto g
}
c:return c
d:c=l0+140
goto b
e: *_i32(a,uint32(l0)+152)=j-b
k= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=k+b
p= *_i32(a,uint32(l0)+144)
c=k+p
goto b
f:if 4294967287<uint32(b){f=e
goto a
}
l=h+9
d=Fn38022(m,l)
a=m.M
if d==0{f=e
goto a
}
q= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=q+l
n=d+8
i= *_i32(a,uint32(l0)+144)
if i==0{o=0
*_i32(a,uint32(l0)+152)=o
*_i32(a,uint32(l0)+144)=d
*_i32(a,uint32(d))=o
c=n
goto b
}
r= *_i32(a,uint32(i))
*_i32(a,uint32(d))=r
*_i32(a,uint32(i))=d
c=n
goto b
g:u=Fn37985(m,c,l1)
a=m.M
goto c
goto c
}
func Fn36664(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if l0==0{return 9844351
}
a= *(*int32)(unsafe.Add(c,uint32(l0)+128))
if a!=0{b=a
}else{b=9844351
}
return b
}
func Fn36677(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+256))
if d==1{b=a
}else{e=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+275)))
b=e
}
}
return b
}
func Fn36678(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,f,a int32
b= -1
if l0==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+256))
if d==1{a=b
goto a
}
e=Fn36714(m,l0)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
a=e
a:return a
b:return 0
}
func Fn36707(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+220)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+800)=l1
return
a:c= *_i32(a,uint32(l0)+792)
d= *_i32(a,uint32(l0)+800)
Fn36734(m,l0,c+d,0)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn36725(m*base.Module,l0 int32){a:=m.M
var b,c int32
Fn36633(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+256)=1
return
}
a:return
}
func Fn36740(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{b= *_i32(a,uint32(l0))
if b!=26626304{Fn38023(m,b)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36754(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,d,g,h,c,i int32
e=1
*_u8(a,uint32(l1)+869)=uint8(e)
b=0
if l0==b{c=b
}else{f= *_i32(a,uint32(l0))
if f!=0{c=b
}else{d= *_i32(a,uint32(l0)+1784)
if d==0{c=b
}else{g= *_i32(a,uint32(d))
h= *_i32(a,uint32(g))
c=h
}
}
}
if c!=0{i=1
*_u8(a,uint32(l1)+870)=uint8(i)
}else{}
return 1
}
func Fn36775(m*base.Module,l0 int32)int32{b:=m.M
var a int32
if 41<uint32(l0){return 9844351
}
a= *(*int32)(unsafe.Add(b,uint32(l0<<3)+uint32(_consts[387])))
return a
}
func Fn36789(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
if uint32(d)<=uint32(b){e= *_i32(a,uint32(l1)+4)
c=base.B2i32(uint32(e)<uint32(b))
}else{c= -1
}
return c
}
func Fn36802(m*base.Module,l0 int32)int32{f:=m.M
var b,a,c,d,e int32
b= -1
a=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if a==127{c=b
}else{c=1
}
if uint32(a)<32{d=b
}else{d=c
}
if a!=0{e=d
}else{e=0
}
return e
}
func Fn36811(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
if 0<=a{b=1
}else{b=2
}
if a&254==142{c=3
}else{c=b
}
return c
}
func Fn36829(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
a=1
b=int32(*(*int8)(unsafe.Add(e,uint32(l0))))
if uint32((b+95)&255)<63{c=a
}else{c=2
}
if 0<=b{d=a
}else{d=c
}
return d
}
func Fn36841(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
if uint32(l0)<=41{goto a
}
a=1
b:return a
a:c= *(*int32)(unsafe.Add(b,uint32(l0*28)+uint32(_consts[388])))
d=m.T0[c].(func(*base.Module,int32)int32)(m,l1)
b=m.M
e=m.ExcPending
if e==0{a=d
goto b
}
return 0
}
func Fn36849(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+12)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c==0{base.MemoryFill(m,l0,int32(0),int32(16))
Fn38023(m,l0)
a=m.M
goto b
}
return
}
func Fn36855(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
Fn18694(m,b)
a=m.M
c=m.ExcPending
if c==0{base.MemoryFill(m,l0,int32(0),int32(16))
Fn38023(m,l0)
a=m.M
goto b
}
return
}
func Fn37002(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
if 4294967296<=uint64(l1){goto b
}
c= *(*int32)(unsafe.Add(a,_consts[389]))
d=m.T0[c].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return d
b:Fn37036(m)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn37007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[390]))
c=m.T0[b].(func(*base.Module,int32,int32,int64,int32,int32,int32)int32)(m,l0,l1,40,l2,0,l3)
a=m.M
return
}
func Fn37015(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var b,c int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[391]))
c=m.T0[b].(func(*base.Module,int32,int32,int64,int32,int64,int32)int32)(m,l0,l1,l2,l3,0,l4)
a=m.M
return
}
func Fn37020(m*base.Module,l0 int32)int32{b:=m.M
var c,a int32
base.MemoryFill(m,l0,int32(0),int32(200))
c=7936
*(*uint16)(unsafe.Add(b,uint32(l0+228)))=uint16(c)
a=0
*(*int32)(unsafe.Add(b,uint32(l0+224)))=a
return a
}
func Fn37046(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
if b!=0{Fn38023(m,b)
a=m.M
}else{}
*_i64(a,uint32(l0))=0
c=0
*_i32(a,uint32(l0+8))=c
return c
}
func Fn37068(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
if l0==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[392]))
if b==0{goto a
}
Fn37067(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
a:return
b:return
}
func Fn37102(m*base.Module,l0 int32){b:=m.M
var a int32
*(*int32)(unsafe.Add(b,_consts[112]))=0
if l0!=0{a=l0
}else{a=23486
}
*(*int32)(unsafe.Add(b,_consts[113]))=a
return
}
func Fn37118(m*base.Module,l0 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn37119(m,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn37132(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn37119(m,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn37144(m*base.Module,l0 int32){c:=m.M
var a,b,d int32
if l0!=0{goto a
}
b:return
a:a=l0
c:b= *(*int32)(unsafe.Add(c,uint32(a)))
Fn37145(m,a)
c=m.M
d=m.ExcPending
if d!=0{goto d
}
if b!=0{a=b
goto c
}
goto b
d:return
}
func Fn37174(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+12))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+100))
b=e
}
}
return b
}
func Fn37180(m*base.Module){a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[393]))
if b==0{c=Fn38022(m,4)
a=m.M
*(*int32)(unsafe.Add(a,_consts[393]))=c
}else{}
return
}
func Fn37235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
if l3!=0{a=9769113
}else{a=9767671
}
Fn37099(m,l0,0,l2,a,0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn37353(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{b=int32(*_u8(a,uint32(l0)+1))
if b==1{c= *_i32(a,uint32(l0)+4)
Fn38023(m,c)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn37354(m*base.Module,l0 int32)int32{a:=m.M
var c,b int32
var d,e int64
c=int32(*_u8(a,uint32(l0)))
if c==1{d= *_i64(a,uint32(l0)+16)
e= *_i64(a,uint32(l0)+8)
b=base.B2i32(d==e)
}else{b=0
}
return b
}
func Fn37360(m*base.Module,l0 int32)int64{a:=m.M
var c int32
var d,e,b int64
c=int32(*_u8(a,uint32(l0)))
if c==1{d= *_i64(a,uint32(l0)+8)
e= *_i64(a,uint32(l0)+16)
b=d-e
}else{b=0
}
return b
}
func Fn37370(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b int64
var c,d int32
b= *_i64(a,uint32(l0)+8)
if uint64(b)<uint64(l1){c=0
*_u8(a,uint32(l0))=uint8(c)
return-1
}
*_i64(a,uint32(l0)+16)=l1
d=1
*_u8(a,uint32(l0))=uint8(d)
return 0
}
func Fn37392(m*base.Module,l0 int32){a:=m.M
var d,b,c int32
Fn37524(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return
}
b= *_i32(a,uint32(l0))
if b!=0{Fn37382(m,b)
a=m.M
Fn38023(m,b)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+4)
if c!=0{Fn37382(m,c)
a=m.M
Fn38023(m,c)
a=m.M
}else{}
return
}
func Fn37404(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
if l0!=0{a=l0
for{c= *(*int32)(unsafe.Add(b,uint32(a)))
d= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn38023(m,d)
b=m.M
Fn38023(m,a)
b=m.M
if c!=0{a=c
continue
}
break
break
}
}else{}
return
}
func Fn37422(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
var c,d,e,f int32
b=Fn37439(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b<0{goto b
}
d= *_i32(a,uint32(l0)+28)
e=Fn37424(m,l0,b,l2,d)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
b:return 0
}
func Fn37426(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
if l0==0{return-1
}
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+24)
return int32(uint32(d)>>6)&1
}
func Fn37430(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,j,c,l,d,k,b,n,o int32
var p int64
e=18
p= *_i64(a,uint32(l0)+48)
if uint64(p)<=uint64(l1){d=e
goto b
}
f=base.I32_wrap_i64(l1)
g= *_i32(a,uint32(l0)+64)
h=l2&8
if h==0{goto c
}
d:j=g+f<<4
c= *_i32(a,uint32(j))
if c==0{d=e
goto b
}
if h!=0{b=c
goto a
}
l=int32(*_u8(a,uint32(j)+12))
if l&1==0{b=c
goto a
}
d=23
b:if l3!=0{goto e
}
k=l0+8
f:Fn37398(m,k,d,0)
a=m.M
b=0
a:if b==0{goto g
}
n= *_i32(a,uint32(b)+48)
o=Fn37517(m,n,0,l2,l3)
a=m.M
return o
c:i= *_i32(a,uint32(g+f<<4)+4)
if i!=0{b=i
goto a
}
goto d
e:k=l3
goto f
g:return 0
}
func Fn37457(m*base.Module,l0 int64)int64{var a,b int64
a=l0+int64(uint64(l0+16383)>>14)*5+6
if uint64(a)<uint64(l0){b= -1
}else{b=a
}
return b
}
func Fn37478(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var b,c,d int32
b=Fn37949(m,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b<0{d= *(*int32)(unsafe.Add(a,_consts[104]))
if l0!=0{*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=4
}else{}
}else{}
return base.I64_extend_i32_s(b)
}
func Fn37490(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+8)=878082192
*_i64(a,uint32(l0))=2541551403134113400
return
}
func Fn37509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int64
var b,c,d int32
a=Fn37439(m,l0,l1,l2)
b=m.ExcPending
if b!=0{goto a
}
if a<0{goto b
}
c=Fn37510(m,l0,a,l2,l3)
d=m.ExcPending
if d==0{return c
}
a:return 0
b:return-1
}
func Fn37514(m*base.Module,l0 int32)int32{a:=m.M
var f,p,i,H,a8,a9,I,Y,Z,aa,ba,J,bb,K,ab,ac int32
var bc,bd,L,ad,ae,af,be,bf,ag,q,t,u,N,ah,ai,r int32
var aj,ak,al,am,an,bg,A,v,e,bh,w,bi,x,bj,y,z int32
var bk,ao,bl,B,bm,bn,bo,bp,ap,bq,C,br,bs,bt,bu,aq int32
var bv,D,bw,bx,by,bz,ar,bA,E,bB,bC,bD,bE,as,at,au int32
var s,av,aw,ax,ay,az,bF,bG,bH,bI,bJ,aA,b,c,d,bK int32
var aB,bL,aC,bM,aD,bN,aE,bO,aF,bP,aG,bQ,aH,bR,aI,bS int32
var aJ,bT,aK,bU,aL,bV,aM,bW,aN,bX,aO,bY,aP,bZ,aQ,b0 int32
var aR,b1,aS,b2,aT,b3,O,F,P,g,aU,Q,b4,k,j,b5 int32
var h,aV,b6,b7,aW,b8,b9,aX,ca,cb,aY,cc,cd,aZ,ce,cf int32
var a0,cg,ch,a1,a2,ci,cj,a3,a4,R,l,n,G,ck,cl,S int32
var cm,a5,cn,T,co,cp,U,cq,cr,V,cs,ct,W,cu,cv,X int32
var cw,cx,o,a6,a7 int32
if l0!=0{goto f
}
a7=0
g:return a7
f:f= *_i32(a,uint32(l0))
p=int32(*_u16(a,uint32(l0)+4))
i=0
if f==i{goto h
}
H= -1
if 23<=uint32(p){goto i
}
O=f
F=p
P=H
j:if 8<=uint32(F){goto k
}
l=O
n=F
G=P
l:if n==0{o=G
goto a
}
ck=int32(*_u8(a,uint32(l)))
cl= *_i32(a,uint32((ck^G)&255<<2)+uint32(_consts[394]))
S=cl^int32(uint32(G)>>8)
if n==1{o=S
goto a
}
cm=int32(*_u8(a,uint32(l)+1))
a5=2
cn= *_i32(a,uint32((cm^S)&255<<(uint(a5)%32))+uint32(_consts[394]))
T=cn^int32(uint32(S)>>8)
if n==a5{o=T
goto a
}
co=int32(*_u8(a,uint32(l)+2))
cp= *_i32(a,uint32((co^T)&255<<2)+uint32(_consts[394]))
U=cp^int32(uint32(T)>>8)
if n==3{o=U
goto a
}
cq=int32(*_u8(a,uint32(l)+3))
cr= *_i32(a,uint32((cq^U)&255<<2)+uint32(_consts[394]))
V=cr^int32(uint32(U)>>8)
if n==4{o=V
goto a
}
cs=int32(*_u8(a,uint32(l)+4))
ct= *_i32(a,uint32((cs^V)&255<<2)+uint32(_consts[394]))
W=ct^int32(uint32(V)>>8)
if n==5{o=W
goto a
}
cu=int32(*_u8(a,uint32(l)+5))
cv= *_i32(a,uint32((cu^W)&255<<2)+uint32(_consts[394]))
X=cv^int32(uint32(W)>>8)
if n==6{o=X
goto a
}
cw=int32(*_u8(a,uint32(l)+6))
cx= *_i32(a,uint32((cw^X)&255<<2)+uint32(_consts[394]))
o=cx^int32(uint32(X)>>8)
a:a6=o^ -1
m:a7=a6
goto g
h:a6=0
goto m
i:if f&3==0{q=f
t=p
u=H
goto b
}
a8=int32(*_u8(a,uint32(f)))
a9= *_i32(a,uint32((a8^H)&255<<2)+uint32(_consts[394]))
I=a9^16777215
Y=1
Z=f+Y
aa=p-Y
if aa==0{goto c
}
if Z&3==0{goto c
}
ba=int32(*_u8(a,uint32(f)+1))
J=2
bb= *_i32(a,uint32((ba^I)&255<<(uint(J)%32))+uint32(_consts[394]))
K=bb^int32(uint32(I)>>8)
ab=f+J
ac=p-J
if ac==0{goto d
}
if ab&3==0{goto d
}
bc=int32(*_u8(a,uint32(f)+2))
bd= *_i32(a,uint32((bc^K)&255<<2)+uint32(_consts[394]))
L=bd^int32(uint32(K)>>8)
ad=3
ae=f+ad
af=p-ad
if af==0{goto e
}
if ae&3==0{goto e
}
be=int32(*_u8(a,uint32(f)+3))
bf= *_i32(a,uint32((be^L)&255<<2)+uint32(_consts[394]))
ag=4
q=f+ag
t=p-ag
u=bf^int32(uint32(L)>>8)
b:N=base.I32_div_u_s(t,int32(20))
ah=N-1
if ah==0{goto n
}
ai=u
r=q
aj=i
ak=i
al=i
am=i
an=ah
o:bg= *_i32(a,uint32(r))
A=bg^ai
v=22
e=1020
bh= *_i32(a,uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[395]))
w=14
bi= *_i32(a,uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[396]))
x=6
bj= *_i32(a,uint32(int32(uint32(A)>>(uint(x)%32))&e)+uint32(_consts[397]))
y=255
z=2
bk= *_i32(a,uint32(A&y<<(uint(z)%32))+uint32(_consts[398]))
ao=bh^(bi^(bj^bk))
bl= *_i32(a,uint32(r+16))
B=bl^am
bm= *_i32(a,uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[395]))
bn= *_i32(a,uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[396]))
bo= *_i32(a,uint32(int32(uint32(B)>>(uint(x)%32))&e)+uint32(_consts[397]))
bp= *_i32(a,uint32(B&y<<(uint(z)%32))+uint32(_consts[398]))
ap=bm^(bn^(bo^bp))
bq= *_i32(a,uint32(r+12))
C=bq^al
br= *_i32(a,uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[395]))
bs= *_i32(a,uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[396]))
bt= *_i32(a,uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[397]))
bu= *_i32(a,uint32(C&y<<(uint(z)%32))+uint32(_consts[398]))
aq=br^(bs^(bt^bu))
bv= *_i32(a,uint32(r+8))
D=bv^aj
bw= *_i32(a,uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[395]))
bx= *_i32(a,uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[396]))
by= *_i32(a,uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[397]))
bz= *_i32(a,uint32(D&y<<(uint(z)%32))+uint32(_consts[398]))
ar=bw^(bx^(by^bz))
bA= *_i32(a,uint32(r+4))
E=bA^ak
bB= *_i32(a,uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[395]))
bC= *_i32(a,uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[396]))
bD= *_i32(a,uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[397]))
bE= *_i32(a,uint32(E&y<<(uint(z)%32))+uint32(_consts[398]))
as=bB^(bC^(bD^bE))
at=an-1
if at!=0{ai=ao
r=r+20
aj=ar
ak=as
al=aq
am=ap
an=at
goto o
}
au=20
s=q+N*au-au
av=ao
aw=ar
ax=as
ay=aq
az=ap
p:bF= *_i32(a,uint32(s)+16)
bG= *_i32(a,uint32(s)+12)
bH= *_i32(a,uint32(s)+8)
bI= *_i32(a,uint32(s)+4)
bJ= *_i32(a,uint32(s))
aA=bJ^av
b=8
c=255
d=2
bK= *_i32(a,uint32(aA&c<<(uint(d)%32))+uint32(_consts[394]))
aB=int32(uint32(aA)>>(uint(b)%32))^bK
bL= *_i32(a,uint32(aB&c<<(uint(d)%32))+uint32(_consts[394]))
aC=int32(uint32(aB)>>(uint(b)%32))^bL
bM= *_i32(a,uint32(aC&c<<(uint(d)%32))+uint32(_consts[394]))
aD=int32(uint32(aC)>>(uint(b)%32))^bM
bN= *_i32(a,uint32(aD&c<<(uint(d)%32))+uint32(_consts[394]))
aE=bI^(bN^ax)^int32(uint32(aD)>>(uint(b)%32))
bO= *_i32(a,uint32(aE&c<<(uint(d)%32))+uint32(_consts[394]))
aF=int32(uint32(aE)>>(uint(b)%32))^bO
bP= *_i32(a,uint32(aF&c<<(uint(d)%32))+uint32(_consts[394]))
aG=int32(uint32(aF)>>(uint(b)%32))^bP
bQ= *_i32(a,uint32(aG&c<<(uint(d)%32))+uint32(_consts[394]))
aH=int32(uint32(aG)>>(uint(b)%32))^bQ
bR= *_i32(a,uint32(aH&c<<(uint(d)%32))+uint32(_consts[394]))
aI=bH^(bR^aw)^int32(uint32(aH)>>(uint(b)%32))
bS= *_i32(a,uint32(aI&c<<(uint(d)%32))+uint32(_consts[394]))
aJ=int32(uint32(aI)>>(uint(b)%32))^bS
bT= *_i32(a,uint32(aJ&c<<(uint(d)%32))+uint32(_consts[394]))
aK=int32(uint32(aJ)>>(uint(b)%32))^bT
bU= *_i32(a,uint32(aK&c<<(uint(d)%32))+uint32(_consts[394]))
aL=int32(uint32(aK)>>(uint(b)%32))^bU
bV= *_i32(a,uint32(aL&c<<(uint(d)%32))+uint32(_consts[394]))
aM=bG^(bV^ay)^int32(uint32(aL)>>(uint(b)%32))
bW= *_i32(a,uint32(aM&c<<(uint(d)%32))+uint32(_consts[394]))
aN=int32(uint32(aM)>>(uint(b)%32))^bW
bX= *_i32(a,uint32(aN&c<<(uint(d)%32))+uint32(_consts[394]))
aO=int32(uint32(aN)>>(uint(b)%32))^bX
bY= *_i32(a,uint32(aO&c<<(uint(d)%32))+uint32(_consts[394]))
aP=int32(uint32(aO)>>(uint(b)%32))^bY
bZ= *_i32(a,uint32(aP&c<<(uint(d)%32))+uint32(_consts[394]))
aQ=bF^(bZ^az)^int32(uint32(aP)>>(uint(b)%32))
b0= *_i32(a,uint32(aQ&c<<(uint(d)%32))+uint32(_consts[394]))
aR=int32(uint32(aQ)>>(uint(b)%32))^b0
b1= *_i32(a,uint32(aR&c<<(uint(d)%32))+uint32(_consts[394]))
aS=int32(uint32(aR)>>(uint(b)%32))^b1
b2= *_i32(a,uint32(aS&c<<(uint(d)%32))+uint32(_consts[394]))
aT=int32(uint32(aS)>>(uint(b)%32))^b2
b3= *_i32(a,uint32(aT&c<<(uint(d)%32))+uint32(_consts[394]))
O=s+20
F=t+N*-20
P=int32(uint32(aT)>>(uint(b)%32))^b3
goto j
c:q=Z
t=aa
u=I
goto b
d:q=ab
t=ac
u=K
goto b
e:q=ae
t=af
u=L
goto b
n:s=q
av=u
aw=i
ax=i
ay=i
az=i
goto p
k:g=O
aU=F
Q=P
q:b4=int32(*_u8(a,uint32(g)))
k=255
j=2
b5= *_i32(a,uint32((b4^Q)&k<<(uint(j)%32))+uint32(_consts[394]))
h=8
aV=b5^int32(uint32(Q)>>(uint(h)%32))
b6=int32(*_u8(a,uint32(g+1)))
b7= *_i32(a,uint32((b6^aV)&k<<(uint(j)%32))+uint32(_consts[394]))
aW=int32(uint32(aV)>>(uint(h)%32))^b7
b8=int32(*_u8(a,uint32(g+j)))
b9= *_i32(a,uint32((b8^aW)&k<<(uint(j)%32))+uint32(_consts[394]))
aX=int32(uint32(aW)>>(uint(h)%32))^b9
ca=int32(*_u8(a,uint32(g+3)))
cb= *_i32(a,uint32((ca^aX)&k<<(uint(j)%32))+uint32(_consts[394]))
aY=int32(uint32(aX)>>(uint(h)%32))^cb
cc=int32(*_u8(a,uint32(g+4)))
cd= *_i32(a,uint32((cc^aY)&k<<(uint(j)%32))+uint32(_consts[394]))
aZ=int32(uint32(aY)>>(uint(h)%32))^cd
ce=int32(*_u8(a,uint32(g+5)))
cf= *_i32(a,uint32((ce^aZ)&k<<(uint(j)%32))+uint32(_consts[394]))
a0=int32(uint32(aZ)>>(uint(h)%32))^cf
cg=int32(*_u8(a,uint32(g+6)))
ch= *_i32(a,uint32((cg^a0)&k<<(uint(j)%32))+uint32(_consts[394]))
a1=int32(uint32(a0)>>(uint(h)%32))^ch
a2=7
ci=int32(*_u8(a,uint32(g+a2)))
cj= *_i32(a,uint32((ci^a1)&k<<(uint(j)%32))+uint32(_consts[394]))
a3=int32(uint32(a1)>>(uint(h)%32))^cj
a4=g+h
R=aU-h
if uint32(a2)<uint32(R){g=a4
aU=R
Q=a3
goto q
}
l=a4
n=R
G=a3
goto l
}
func Fn37516(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0!=0{b= *_i32(a,uint32(l0))
Fn38023(m,b)
a=m.M
c= *_i32(a,uint32(l0)+12)
Fn38023(m,c)
a=m.M
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn37520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
var e int64
if l1==0{return 0
}
b= *_i32(a,uint32(l1))
e=int64(*_u16(a,uint32(l1)+4))
c=Fn37437(m,l0,b,e)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn37529(m*base.Module,l0 int32)int64{a:=m.M
var o,p,c,d,g,h,i,e,f,j,q,r,k,l,b,s int32
var n int64
o= *_i32(a,uint32(l0)+24)
p=m.G0
c=p-16
m.G0=c
d=Fn14097(m,o,c+12,28254700,28254704,1)
a=m.M
g= -1
if d==g{goto c
}
h=0
i= *(*int32)(unsafe.Add(a,_consts[399]))
e=Fn37760(m,d,i)
a=m.M
if e==h{b=h
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[104]))
switch f-44{case 0,19:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:b=e
goto a
default:}
if f==31{goto b
}
if f!=2{b=e
goto a
}
b:j=Fn37761(m,d,i)
a=m.M
q=28254668
r= *(*int32)(unsafe.Add(a,_consts[104]))
if r!=54{b=j
goto a
}
k=j
l=q
d: *_i32(a,uint32(l))=44
b=k
a:m.G0=c+16
if b<0{goto e
}
n=0
f:return n
c:k=g
l=28254668
goto d
e:s= *(*int32)(unsafe.Add(a,_consts[104]))
if l0!=0{goto g
}
h:n= -1
goto f
g: *_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0))=22
goto h
}
func Fn37530(m*base.Module,l0 int32){a:=m.M
var e,h,i,j,k,b,c,f,l,d,n,o,p,g int32
_,_=h,n
e= *_i32(a,uint32(l0)+164)
if e!=0{goto c
}
d:j= *_i32(a,uint32(l0)+160)
k=m.G0
b=k-16
m.G0=b
c=Fn14097(m,j,b+12,28254700,28254704,1)
a=m.M
if c== -1{goto e
}
f= *(*int32)(unsafe.Add(a,_consts[399]))
l=Fn37760(m,c,f)
a=m.M
if l==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[104]))
switch d-44{case 0,19:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto a
default:}
if d==31{goto b
}
if d!=2{goto a
}
b:n=Fn37761(m,c,f)
a=m.M
o=28254668
p= *(*int32)(unsafe.Add(a,_consts[104]))
if p!=54{goto a
}
g=o
f: *_i32(a,uint32(g))=44
a:m.G0=b+16
return
c:h=Fn37923(m,e)
a=m.M
i=m.ExcPending
if i==0{goto d
}
return
e:g=28254668
goto f
}
func Fn37533(m*base.Module,l0 int64)int64{var a,b int64
a=base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i64_u(l0),float64(1.006)))
if uint64(a)<uint64(l0){b= -1
}else{b=a
}
return b
}
func Fn37580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1)+80)
if b==1{return 8
}
c=Fn37570(m,l0,l1,l2,l3,l4,-1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn37587(m*base.Module,l0 int64)int32{var a,b,c,d int32
var e,f int64
a=0
if 0<=l0{e=l0
b=a
for{c=b+1
f=int64(uint64(e)>>7)
if f!=0{e=f
b=c
continue
}
break
break
}
d=c
}else{d=a
}
return d
}
func Fn37588(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:Fn37542(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto e
}
goto b
c:Fn37590(m,b,l1,23685)
a=m.M
c=m.ExcPending
if c==0{goto d
}
e:return
}
func Fn37589(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+48)
if b!=0{goto a
}
b:Fn37542(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
return
a:Fn37590(m,b,l1,23686)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return
}
func Fn37608(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
Fn37545(m,l0,l1)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+56)
Fn37542(m,c,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn37613(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,b int32
if l1!=0{d= *(*int32)(unsafe.Add(c,uint32(l1)))
if d!=0{a=4
}else{a=0
}
b=a
}else{b=0
}
*(*int32)(unsafe.Add(c,uint32(l0)))=b
return 0
}
func Fn37614(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
if l0==0{}else{a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{}else{*(*int32)(unsafe.Add(b,uint32(l1)))=a
}
}
return 0
}
func Fn37639(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+40)=23707
*_i32(a,uint32(l0)+20)=23708
b=Fn37637(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn37641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int64
var e,f,g,h int32
c= -1
if l0==0{b=c
}else{e= *_i32(a,uint32(l0))
if e!=0{b=c
}else{f= *_i32(a,uint32(l0)+4)
if uint32(f-257)<4294967040{d= -1
}else{d=312
}
b=d
}
}
if b== -1{return 11
}
g=int32(*_u8(a,uint32(l0)+4))
h=g-1
*_u8(a,uint32(l1))=uint8(h)
return 0
}
func Fn37648(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=15{b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[400]))))
a=b
}else{a= -1
}
return a
}
func Fn37655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+52))
if c!=0{goto a
}
d=Fn37546(m,l0,l1,l3)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
a=d
c:return a
a:a=11
goto c
b:return 0
}
func Fn37665(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var b int32
b=l2
*_u8(a,uint32(l0)+uint32(_consts[401]))=uint8(b)
*_i64(a,uint32(l0)+uint32(_consts[402]))=l1
*_u8(a,uint32(l0)+uint32(_consts[403]))=uint8(base.B2i32(l1== -1))
return
}
func Fn37696(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
Fn37545(m,l0+8,l1)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+304)
Fn37542(m,c,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn37542(m,l0,l1)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn37698(m*base.Module,l0 int64)int64{var a,b int64
a=base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i64_u(l0),float64(1.1)))+65549
if uint64(a)<uint64(l0){b= -1
}else{b=a
}
return b
}
func Fn37700(m*base.Module,l0 int32)int32{c:=m.M
var d,e,a,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
if d==1{e=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+104)))
if e==14{a=2
}else{a=0
}
b=a
}else{b=0
}
return b
}
func Fn37709(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0)<=64{b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+uint32(_consts[404]))))
a=b
}else{a=20
}
return a
}
func Fn37725(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+16)
Fn38023(m,c)
a=m.M
d= *_i32(a,uint32(l0)+32)
Fn38023(m,d)
a=m.M
Fn38023(m,l0)
a=m.M
e=Fn14042(m,b)
a=m.M
return e
}
func Fn37729(m*base.Module){b:=m.M
var c,a int32
c=m.Wasi_snapshot_preview1.Sched_yield(m)
b=m.M
a=c&65535
if a==0{return
}
*(*int32)(unsafe.Add(b,_consts[104]))=a
return
}
func Fn37736(m*base.Module,l0 int32)int32{b:=m.M
var w,x,a,y,g,z,A,B,h,e,i int32
var c,j,k,l,n,f,o,p,q,r,s,t,u,v,d int64
w=0
c=0
x=m.G0
a=x-112
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+104))=c
*(*int64)(unsafe.Add(b,uint32(a)+80))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=c
*(*int64)(unsafe.Add(b,uint32(a)+88))=c
*(*int64)(unsafe.Add(b,uint32(a)+72))=c
*(*int64)(unsafe.Add(b,uint32(a)+64))=c
*(*uint16)(unsafe.Add(b,uint32(a)+104))=uint16(w)
y= *(*int32)(unsafe.Add(b,_consts[405]))
*(*int32)(unsafe.Add(b,uint32(a)+80))=y
g= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if 999999999<uint32(g){e=28
}else{j= *(*int64)(unsafe.Add(b,uint32(l0)))
if j<0{d=c
}else{*(*int32)(unsafe.Add(b,uint32(a)+20))=0
Fn37734(m,a,j,a+20)
b=m.M
k= -1
z= *(*int32)(unsafe.Add(b,uint32(a)+20))
l=0
n= *(*int64)(unsafe.Add(b,uint32(a)+8))
f=l-n&1
if z|base.B2i32(f^n!=l)!=0{d=k
}else{if f<0{d=k
}else{o= -1
p= *(*int64)(unsafe.Add(b,uint32(a)))
q=p+base.I64_extend_i32_u(g)
r=0
s=base.I64_extend_i32_u(base.B2i32(uint64(q)<uint64(p)))+f
t=r-s&1
if t<r{u=o
}else{u=q
}
if t^s!=0{v=o
}else{v=u
}
d=v
}
}
}
*(*int64)(unsafe.Add(b,uint32(a)+88))=d
A=Fn37752(m,a- -64,a+24,1,a+60)
b=m.M
B=int32(*(*uint16)(unsafe.Add(b,uint32(a)+32)))
if(A|B)&65535!=0{h=58
}else{h=0
}
e=h
}
m.G0=a+112
if e!=0{*(*int32)(unsafe.Add(b,_consts[104]))=e
i= -1
}else{i=0
}
return i
}
func Fn37744(m*base.Module,l0 int32)int32{a:=m.M
var c,b int32
Fn37780(m)
a=m.M
c=m.Wasi_snapshot_preview1.Fd_close(m,l0)
a=m.M
b=c&65535
if b==0{return 0
}
*(*int32)(unsafe.Add(a,_consts[104]))=b
return-1
}
func Fn37760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c=Fn37997(m,l1)
a=m.M
d=m.Wasi_snapshot_preview1.Path_unlink_file(m,l0,l1,c)
a=m.M
b=d&65535
if b==0{return 0
}
*(*int32)(unsafe.Add(a,_consts[104]))=b
return-1
}
func Fn37761(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c=Fn37997(m,l1)
a=m.M
d=m.Wasi_snapshot_preview1.Path_remove_directory(m,l0,l1,c)
a=m.M
b=d&65535
if b==0{return 0
}
*(*int32)(unsafe.Add(a,_consts[104]))=b
return-1
}
func Fn37800(m*base.Module)int32{a:=m.M
var d,e,b,c,f int32
d=28255056
e= *(*int32)(unsafe.Add(a,_consts[406]))
if e!=d{b=28255056
*(*int32)(unsafe.Add(a,_consts[406]))=b
*(*int32)(unsafe.Add(a,_consts[407]))=0
c=8388608
*(*int32)(unsafe.Add(a,_consts[408]))=c
*(*int32)(unsafe.Add(a,_consts[409]))=c
f= *(*int32)(unsafe.Add(a,_consts[410]))
*(*int32)(unsafe.Add(a,_consts[411]))=f
*(*int32)(unsafe.Add(a,_consts[412]))=c
*(*int32)(unsafe.Add(a,_consts[413]))=b
*(*int32)(unsafe.Add(a,_consts[414]))=b
}else{}
return 28255056
}
func Fn37804(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var b,g,c,h,a,d,e,f int32
b=0
g=m.G0
c=g-16
m.G0=c
if b|l0&3!=0{a= -28
goto a
}
h= *(*int32)(unsafe.Add(i,uint32(l0)))
if l1!=h{goto b
}
base.Wasm_trap_unreachable()
for{}
c:d=b-a
if a&-17== -27{goto d
}
e=0
e:if a!= -73{goto f
}
f=d
g:return f
a:m.G0=c+16
goto c
b:a= -6
goto a
d:e=d
goto e
f:f=e
goto g
}
func Fn37825(m*base.Module,l0 int32)int32{a:=m.M
var b int32
if 21<=uint32(l0){*(*int32)(unsafe.Add(a,_consts[104]))=28
return-1
}
b=int32(*_i16(a,uint32(l0<<1)+uint32(_consts[415])))
return b
}
func Fn37833(m*base.Module,l0 int32)int32{var a int32
if uint32(l0-33)<=93{a=base.B2i32(base.B2i32(uint32(l0-48)<10)|base.B2i32(uint32(l0|32-97)<26)==0)
}else{a=0
}
return a
}
func Fn37835(m*base.Module,l0 int32)int32{c:=m.M
var d,e,a,b int32
if 10<=uint32(l0-48){if uint32(l0)<=131071{d=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(l0)>>8))+uint32(_consts[416]))))
e=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(l0)>>3)&31|d<<5)+uint32(_consts[416]))))
a=int32(uint32(e)>>(uint(l0&7)%32))&1
}else{a=base.B2i32(uint32(l0)<196606)
}
b=base.B2i32(a!=0)
}else{b=1
}
return b
}
func Fn37855(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
_=b
a=Fn37997(m,l1)
if uint32(a)<uint32(l2){b=Fn37985(m,l0,l1)
}else{}
return a
}
func Fn37867(m*base.Module,l0 float64)float64{a:=m.M
var f,A,B,C,n,o,p,D,E,c,g,F,G,H,I,J float64
var h,q,i,r,d,s,t,u,v,w,b,x float64
var j,k,K,l int64
var e,y,z int32
f=base.F64_add(l0,float64(-1416.0996898839683))
j=base.I64_reinterpret_f64(f)
e=base.I32_wrap_i64(int64(uint64(j)>>52))&2047
if uint32(e-969)<63{goto c
}
if uint32(e)<969{goto d
}
if uint32(e)<1033{y=0
goto b
}
if j== -4503599627370496{goto e
}
if e==2047{goto f
}
if j<0{goto g
}
B=Fn37871(m,0)
a=m.M
b=B
a:x=float64(2.247116418577895e+307)
return base.F64_mul(base.F64_mul(b,x),x)
b:C= *(*float64)(unsafe.Add(a,_consts[30]))
n= *(*float64)(unsafe.Add(a,_consts[31]))
o=base.F64_add(base.F64_mul(f,C),n)
p=base.F64_sub(o,n)
D= *(*float64)(unsafe.Add(a,_consts[32]))
E= *(*float64)(unsafe.Add(a,_consts[33]))
c=base.F64_add(base.F64_mul(p,D),base.F64_add(base.F64_mul(p,E),f))
g=base.F64_mul(c,c)
F= *(*float64)(unsafe.Add(a,_consts[34]))
G= *(*float64)(unsafe.Add(a,_consts[35]))
H= *(*float64)(unsafe.Add(a,_consts[36]))
I= *(*float64)(unsafe.Add(a,_consts[37]))
k=base.I64_reinterpret_f64(o)
z=base.I32_wrap_i64(k)<<4&2032
J= *_f64(a,uint32(z)+uint32(_consts[38]))
h=base.F64_add(base.F64_mul(base.F64_mul(g,g),base.F64_add(base.F64_mul(c,F),G)),base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(c,H),I)),base.F64_add(J,c)))
K= *_i64(a,uint32(z)+uint32(_consts[39]))
l=K+k<<45
if y==0{goto h
}
w=base.F64_reinterpret_i64(l)
b=base.F64_add(base.F64_mul(w,h),w)
goto a
c:y=e
goto b
d:b=float64(1)
goto a
e:b=float64(0)
goto a
f:b=base.F64_add(f,float64(1))
goto a
g:A=Fn37870(m,0)
a=m.M
b=A
goto a
h:if k&2147483648==0{goto i
}
i=base.F64_reinterpret_i64(l+4602678819172646912)
r=base.F64_mul(i,h)
d=base.F64_add(r,i)
if base.F64_lt(d,float64(1))!=0{goto j
}
u=d
k:v=base.F64_mul(u,float64(2.2250738585072014e-308))
l:b=v
goto a
i:q=base.F64_reinterpret_i64(l-4544132024016830464)
v=base.F64_mul(base.F64_add(base.F64_mul(q,h),q),float64(5.486124068793689e+303))
goto l
j:s=float64(1)
t=base.F64_add(d,s)
u=base.F64_add(base.F64_add(t,base.F64_add(base.F64_add(r,base.F64_sub(i,d)),base.F64_add(d,base.F64_sub(s,t)))),float64(-1))
goto k
}
func Fn37945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn38018(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn37971(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=10
b=base.I32_div_s(l1,a)
*(*int32)(unsafe.Add(c,uint32(l0)))=b
*(*int32)(unsafe.Add(c,uint32(l0)+4))=l1-b*a
return
}
func Fn38009(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=0
for{b=a+4
c= *(*int32)(unsafe.Add(d,uint32(l0+a)))
if c!=0{a=b
continue
}
break
break
}
return(b-4)>>2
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
